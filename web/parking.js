// Onglet Parking : plan animé, chiffres en direct et fiche du véhicule choisi.

const cv = $('lot');
const ctx = cv.getContext('2d');
const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
const W = 900, BLOCK = 420; // un bloc = une allée avec 8 places de chaque côté

let now = 0;          // tick affiché
let timer = null;     // lecture en cours
let selected = null;  // ID du véhicule choisi
let lotHeight = 0;    // hauteur des allées (les files sont en dessous)
const cars = new Map(); // ID -> { x, y, tx, ty, up, v }

const specOf = (id) => S.run.vehicles.find(v => v.ID === id);
const color = (v) => PROFILE_COLORS[specOf(v.ID).Profile];
const bay = (i) => ({ x: 20 + (i % 8) * 108, y: Math.floor(i / 16) * BLOCK + (i % 16 < 8 ? 20 : 260) });
const slot = (k, left) => ({ x: left + 18 + (k % 13) * 33, y: lotHeight + 48 + Math.floor(k / 13) * 33 }); // files sous les allées

// ---------- lecture ----------
function pause() { clearInterval(timer); timer = null; $('play').textContent = 'Lecture'; }
function play() {
  if (now >= 143) setTick(0, true);
  clearInterval(timer);
  timer = setInterval(() => { setTick(now + 1); if (now >= 143) pause(); }, 1000 / $('speed').value);
  $('play').textContent = 'Pause';
}
$('play').onclick = () => timer ? pause() : play();
$('speed').onchange = () => timer && play();
$('slider').oninput = (e) => { pause(); setTick(+e.target.value, true); };

// prépare l'onglet pour une nouvelle simulation
function loadParking() {
  pause();
  selected = null;
  cars.clear();
  const { res, params, vehicles } = S.run;
  const outside = (state) => Math.max(...res.Ticks.map(t => t.Vehicles.filter(v => v.State === state && v.ChargerID < 0).length));
  const rows = Math.ceil(Math.max(1, outside('en attente'), outside('chargé')) / 13);
  const last = params.Chargers % 16;
  lotHeight = Math.ceil(params.Chargers / 16) * BLOCK - (last > 0 && last <= 8 ? 170 : 0); // pas de côté bas si la dernière allée est à moitié vide
  const height = lotHeight + 40 + rows * 33, dpr = devicePixelRatio || 1;
  cv.width = W * dpr; cv.height = height * dpr;
  cv.style.aspectRatio = `${W} / ${height}`;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

  const onClick = (_, __, chart) => { const t = chart.tooltip?.dataPoints?.[0]?.dataIndex; if (t != null) { pause(); setTick(t, true); } };
  dayChart('livePower', powerSeries(S.run), { cursor: true, onClick });
  dayChart('liveCars', carSeries(S.run), { cursor: true, onClick });

  const sorted = [...vehicles].sort((a, b) => a.ArrivalTick - b.ArrivalTick || a.ID - b.ID);
  $('carList').innerHTML = sorted.map(v => `<button data-id="${v.ID}" aria-pressed="false"><i class="dot" style="background:${PROFILE_COLORS[v.Profile]}"></i><b>${v.ID}</b><span></span><span></span></button>`).join('');
  renderLegend();
  setTick(0, true);
}

function setTick(t, jump = false) {
  now = Math.min(143, t);
  const tick = S.run.res.Ticks[now];
  placeCars(tick, jump || calm);
  $('slider').value = now;
  $('clock').textContent = clock(now);
  renderLive(tick);
  renderDetail(tick);
  charts.livePower.draw(); charts.liveCars.draw();

  const byId = new Map(tick.Vehicles.map(v => [v.ID, v]));
  for (const b of $('carList').children) {
    const v = byId.get(+b.dataset.id);
    b.children[2].textContent = STATE_LABELS[v.State];
    b.children[3].textContent = pct(v.Soc);
  }
}

// ---------- chiffres en direct ----------
function renderLive(tick) {
  const { params, vehicles, res } = S.run;
  const power = res.DeliveredKW[now];
  const list = tick.Vehicles;
  const count = (state) => list.filter(v => v.State === state).length;
  const gone = list.filter(hasLeft);
  const happy = gone.filter(v => v.EnergyNeeded <= 0.02).length;
  const delivered = sum(list, v => v.ReceivedKWh);
  const rows = [
    ['Puissance', `${nf(power, 1)} sur ${nf(params.PSite)} kW${power > params.PSite + 1e-6 ? ' (dépassement)' : ''}`],
    ['Prix', nf(tick.Price, 3) + ' €/kWh'],
    ['Bornes occupées', `${list.filter(v => v.ChargerID >= 0).length} sur ${params.Chargers}`],
    ['En attente d\'une borne', count('en attente')],
    ['Ont abandonné l\'attente', count('a abandonné')],
    ['Reste à livrer aux présents', nf(sum(list.filter(v => v.State !== 'absent' && !hasLeft(v)), v => v.EnergyNeeded)) + ' kWh'],
    ['Énergie livrée', `${nf(delivered)} sur ${nf(sum(vehicles, needKWh))} kWh`],
    ['Recette', nf(sum(list, v => v.PaidEur), 2) + ' €'],
    ['Repartis avec leur objectif', gone.length ? `${happy} sur ${gone.length}` : 'aucun départ'],
  ];
  $('live').innerHTML = rows.map(([a, b]) => `<dt>${a}</dt><dd>${b}</dd>`).join('');
}

function renderLegend() {
  $('legend').innerHTML = PROFILES.map((name, i) => `<span><i class="dot" style="background:${PROFILE_COLORS[i]}"></i>${name}</span>`).join('');
}

// ---------- fiche d'un véhicule ----------
function select(id) {
  selected = id;
  const box = $('detail');
  box.hidden = id === null;
  for (const b of $('carList').children) b.setAttribute('aria-pressed', +b.dataset.id === id);
  if (id === null) return;
  const s = specOf(id);
  box.innerHTML = `<h2>Véhicule ${id}, ${PROFILES[s.Profile].toLowerCase()}</h2>
    <p class="hint">Présent de ${clock(s.ArrivalTick)} à ${clock(s.DepartTick)}, batterie de ${nf(s.CapacityKWh)} kWh</p>
    <dl id="detailNow"></dl>
    <h3>Niveau de charge (%)</h3><div class="chart"><canvas id="socChart"></canvas></div>
    <p class="inline"><button data-go="${s.ArrivalTick}">Voir l'arrivée</button><button data-go="${s.DepartTick - 1}">Voir le départ</button></p>`;
  const k = S.run.vehicles.indexOf(s);
  const present = (t, x) => t >= s.ArrivalTick && t <= s.DepartTick ? x : null;
  dayChart('socChart', [
    { label: 'Charge', borderColor: 'steelblue', data: S.run.res.Ticks.map((t, i) => present(i, t.Vehicles[k].Soc * 100)) },
    { ...limitLine('Voulue', 0), data: DAY.map((_, i) => present(i, s.SoCTarget * 100)) },
  ], { cursor: true, plugins: { legend: { display: false } } });
  renderDetail(S.run.res.Ticks[now]);
}

function renderDetail(tick) {
  if (selected === null) return;
  const k = S.run.vehicles.findIndex(v => v.ID === selected);
  const s = S.run.vehicles[k], v = tick.Vehicles[k], end = S.run.res.Vehicles[k];
  $('detailNow').innerHTML = [
    ['État', STATE_LABELS[v.State] + (v.ChargerID >= 0 ? `, borne ${v.ChargerID + 1}` : '')],
    ['Charge', `${pct(v.Soc)} pour ${pct(v.TargetSoc)} voulus`],
    ['Puissance attribuée', nf(v.AllocatedKW, 1) + ' kW'],
    ['Énergie reçue', `${nf(v.ReceivedKWh, 1)} sur ${nf(needKWh(s), 1)} kWh`],
    ['Payé', nf(v.PaidEur, 2) + ' €'],
    ['Satisfaction en fin de journée', nf(end.Score, 2)],
  ].map(([a, b]) => `<dt>${a}</dt><dd>${b}</dd>`).join('');
  charts.socChart.draw();
}

$('detail').onclick = (e) => { if (e.target.dataset.go) { pause(); setTick(+e.target.dataset.go, true); } };
$('carList').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  const id = +b.dataset.id, v = S.run.res.Ticks[now].Vehicles.find(v => v.ID === id);
  if (!timer && (v.State === 'absent' || hasLeft(v))) setTick(specOf(id).ArrivalTick, true); // on va le chercher là où il est visible
  select(id);
};

// ---------- plan ----------
function placeCars(tick, jump) {
  let waiting = 0, full = 0;
  for (const v of tick.Vehicles) {
    let c = cars.get(v.ID);
    if (v.State === 'absent' || (hasLeft(v) && (jump || !c))) { cars.delete(v.ID); continue; }
    if (!c) { c = { x: -40, y: BLOCK / 2, up: true }; cars.set(v.ID, c); }
    c.v = v;
    c.parked = v.ChargerID >= 0;
    if (hasLeft(v)) { c.tx = W + 60; c.ty = Math.floor(Math.min(c.y, lotHeight - 1) / BLOCK) * BLOCK + BLOCK / 2; c.parked = true; }
    else if (c.parked) { const b = bay(v.ChargerID); c.tx = b.x + 48; c.ty = b.y + 73; c.up = v.ChargerID % 16 < 8; }
    else { const s = v.State === 'chargé' ? slot(full++, W / 2) : slot(waiting++, 0); c.tx = s.x; c.ty = s.y; }
    if (jump) { c.x = c.tx; c.y = c.ty; }
  }
}

function drawCar({ x, y, v, up }) {
  const box = (color, dx, dy, w, h, r) => { ctx.fillStyle = color; ctx.beginPath(); ctx.roundRect(x + dx, y + dy, w, h, r); ctx.fill(); };
  for (const [dx, dy] of [[-33, -32], [27, -32], [-33, 18], [27, 18]]) box('#222', dx, dy, 6, 16, 2); // roues
  box(color(v), -30, -46, 60, 92, 12); // carrosserie
  if (v.ID === selected) { ctx.strokeStyle = 'black'; ctx.lineWidth = 3; ctx.stroke(); }
  box('#333', -24, up ? -30 : 12, 48, 18, 5); // pare-brise
  box('#333', -24, up ? 22 : -34, 48, 12, 4); // lunette arrière
  for (const dx of [-24, 12]) box('white', dx, up ? -44 : 40, 12, 4, 2); // phares
  box('white', -15, -9, 30, 18, 5); // numéro
  ctx.fillStyle = 'black'; ctx.font = 'bold 13px system-ui'; ctx.fillText(v.ID, x, y + 5);
}

function drawToken({ x, y, v }) { // véhicule sans borne : carré numéroté
  ctx.fillStyle = color(v); ctx.fillRect(x - 14, y - 14, 28, 28);
  if (v.ID === selected) { ctx.strokeStyle = 'black'; ctx.lineWidth = 3; ctx.strokeRect(x - 14, y - 14, 28, 28); }
  ctx.fillStyle = 'white'; ctx.font = '13px system-ui'; ctx.fillText(v.ID, x, y + 5);
}

function drawLot() {
  const tick = S.run.res.Ticks[now], n = S.run.params.Chargers;
  const occupant = new Map(tick.Vehicles.filter(v => v.ChargerID >= 0).map(v => [v.ChargerID, v]));
  ctx.clearRect(0, 0, W, cv.height);
  ctx.textAlign = 'center'; ctx.strokeStyle = '#999'; ctx.lineWidth = 1; ctx.font = '13px system-ui';
  ctx.fillStyle = '#444';
  for (let i = 0; i < n; i++) { // une borne par place
    const { x, y } = bay(i), v = occupant.get(i);
    ctx.strokeRect(x, y, 96, 142);
    ctx.fillText(`Borne ${i + 1}`, x + 48, y + 18);
    if (v) ctx.fillText(`${pct(v.Soc)}, ${nf(v.AllocatedKW, 1)} kW`, x + 48, y + 136);
  }
  for (let mid = BLOCK / 2; mid < lotHeight; mid += BLOCK) {
    ctx.setLineDash([16, 12]); ctx.beginPath(); ctx.moveTo(0, mid); ctx.lineTo(W, mid); ctx.stroke(); ctx.setLineDash([]);
    ctx.fillText('Entrée', 40, mid - 12); ctx.fillText('Sortie', W - 40, mid - 12);
  }
  ctx.textAlign = 'left';
  ctx.fillText('En attente d\'une borne', 6, lotHeight + 22);
  ctx.fillText('Chargés, borne rendue', W / 2 + 6, lotHeight + 22);
  ctx.textAlign = 'center';
}

function frame() {
  requestAnimationFrame(frame);
  if (!S.run || $('parking').hidden) return;
  drawLot();
  for (const [id, c] of cars) {
    c.x += (c.tx - c.x) * 0.15; c.y += (c.ty - c.y) * 0.15; // déplacement fluide
    if (hasLeft(c.v) && c.x > W) { cars.delete(id); continue; }
    c.parked ? drawCar(c) : drawToken(c);
  }
}
requestAnimationFrame(frame);

cv.onclick = (e) => {
  const r = cv.getBoundingClientRect();
  const x = (e.clientX - r.left) * W / r.width, y = (e.clientY - r.top) * W / r.width;
  let hit = null;
  for (const c of cars.values()) if (Math.abs(c.x - x) < (c.parked ? 34 : 16) && Math.abs(c.y - y) < (c.parked ? 66 : 16)) hit = c.v.ID;
  select(hit);
};
