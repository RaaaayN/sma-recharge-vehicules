const $ = (id) => document.getElementById(id);
const cv = $('parking');
const ctx = cv.getContext('2d');

const STATES = {
  'en attente': '#ef5350',
  'branché': '#9aa3b2',
  'en charge': '#ffb02e',
  'chargé': '#4cd07d',
};

// légende + effectifs
const counts = {};
for (const [name, color] of Object.entries(STATES)) {
  $('legend').insertAdjacentHTML('beforeend', `<div><i style="background:${color}"></i>${name}<b></b></div>`);
  counts[name] = $('legend').lastChild.querySelector('b');
}

const cars = new Map(); // id -> { x, y, tx, ty, v } (v = dernier état reçu)
let selected = null;
let paused = false;
const queue = []; // snapshots reçus mais pas encore affichés (pour pouvoir faire pause)

const bay = (i) => ({ x: 20 + (i % 8) * 108, y: i < 8 ? 20 : 260 });
const rr = (x, y, w, h, r) => { ctx.beginPath(); ctx.roundRect(x, y, w, h, r); };

function apply(s) {
  const n = {};
  let wait = 0;
  for (const v of s.Vehicles || []) {
    if (v.State === 'absent') continue;
    let c = cars.get(v.ID);
    if (v.State === 'parti') { if (c) { c.tx = 960; c.ty = 210; c.v = v; } continue; }
    if (!c) { c = { x: -40, y: 210 }; cars.set(v.ID, c); }
    c.v = v;
    if (v.State === 'en attente') { c.tx = 34 + wait++ * 34; c.ty = 232; }
    else { const b = bay(v.ChargerID); c.tx = b.x + 48; c.ty = b.y + 76; }
    n[v.State] = (n[v.State] || 0) + 1;
  }
  for (const k in counts) counts[k].textContent = n[k] || 0;
  const m = s.T * 10; // TickMinutes
  $('clock').textContent = `${Math.floor(m / 60)}h${String(m % 60).padStart(2, '0')} · ${s.TotalAllocated.toFixed(1)} / ${s.PSite} kW`;
}

function drawCar(c, t) {
  const { x, y, v } = c;
  const top = c.ty < 210; // voiture garée en haut : le nez est vers le haut
  const color = `hsl(${(v.ID * 47) % 360} 65% 55%)`;
  ctx.fillStyle = '#0d0f12'; // roues
  for (const [dx, dy] of [[-33, -32], [27, -32], [-33, 18], [27, 18]]) { rr(x + dx, y + dy, 6, 16, 2); ctx.fill(); }
  ctx.fillStyle = color; rr(x - 30, y - 46, 60, 92, 12); ctx.fill();
  ctx.fillStyle = '#1b2733'; // pare-brise et lunette arrière
  rr(x - 24, top ? y - 30 : y + 12, 48, 18, 5); ctx.fill();
  rr(x - 24, top ? y + 22 : y - 34, 48, 12, 4); ctx.fill();
  ctx.fillStyle = '#fff6c9'; // phares
  rr(x - 24, top ? y - 45 : y + 41, 12, 4, 2); ctx.fill(); rr(x + 12, top ? y - 45 : y + 41, 12, 4, 2); ctx.fill();
  if (v.ID === selected) { ctx.strokeStyle = '#fff'; ctx.lineWidth = 3; rr(x - 36, y - 52, 72, 104, 14); ctx.stroke(); }

  ctx.fillStyle = '#fff'; rr(x - 15, y - 9, 30, 18, 5); ctx.fill(); // numéro
  ctx.fillStyle = '#000'; ctx.font = 'bold 13px system-ui'; ctx.fillText(v.ID, x, y + 4);

  // pile au-dessus de la voiture
  const bx = x - 22, by = y - 66;
  ctx.fillStyle = '#12151a'; rr(bx, by, 44, 16, 4); ctx.fill();
  ctx.strokeStyle = '#cfd5df'; ctx.lineWidth = 1.5; rr(bx, by, 44, 16, 4); ctx.stroke();
  ctx.fillStyle = '#cfd5df'; ctx.fillRect(bx + 44, by + 5, 3, 6);
  ctx.globalAlpha = v.State === 'en charge' ? 0.65 + 0.35 * Math.sin(t * 6) : 1; // la pile clignote en charge
  ctx.fillStyle = STATES[v.State] || '#9aa3b2'; rr(bx + 2, by + 2, 40 * v.Soc, 12, 3); ctx.fill();
  ctx.globalAlpha = 1;
  ctx.fillStyle = '#fff'; ctx.font = 'bold 10px system-ui'; ctx.fillText(`${(v.Soc * 100).toFixed(0)}%`, x, by + 12);
  if (v.State === 'en charge') ctx.fillText('⚡', bx + 58, by + 12);
}

function drawWaiting(c) { // petit carré rouge numéroté
  ctx.fillStyle = STATES['en attente']; rr(c.x - 14, c.y - 14, 28, 28, 6); ctx.fill();
  if (c.v.ID === selected) { ctx.strokeStyle = '#fff'; ctx.lineWidth = 3; rr(c.x - 14, c.y - 14, 28, 28, 6); ctx.stroke(); }
  ctx.fillStyle = '#fff'; ctx.font = 'bold 13px system-ui'; ctx.fillText(c.v.ID, c.x, c.y + 4);
}

function draw(t) {
  ctx.fillStyle = '#3b3f45'; ctx.fillRect(0, 0, cv.width, cv.height);
  ctx.font = '13px system-ui'; ctx.textAlign = 'center'; ctx.strokeStyle = '#fff'; ctx.lineWidth = 2; ctx.setLineDash([]);
  for (let i = 0; i < 15; i++) { // 15 places, une borne par place
    const { x, y } = bay(i);
    ctx.strokeRect(x, y, 96, 140);
    ctx.fillStyle = '#5ccf7f'; ctx.fillRect(x + 4, i < 8 ? y + 4 : y + 122, 14, 14);
    ctx.fillStyle = 'rgba(255,255,255,.35)'; ctx.fillText(i + 1, x + 48, y + 134);
  }
  ctx.setLineDash([16, 12]); ctx.beginPath(); ctx.moveTo(0, 210); ctx.lineTo(cv.width, 210); ctx.stroke(); ctx.setLineDash([]);
  ctx.fillStyle = '#fff'; ctx.fillText('→ Entrée', 45, 198); ctx.fillText('Sortie →', 855, 198);

  for (const [id, c] of cars) {
    c.x += (c.tx - c.x) * 0.12; c.y += (c.ty - c.y) * 0.12; // déplacement fluide
    if (c.v.State === 'parti' && c.x > 900) { cars.delete(id); continue; }
    c.v.State === 'en attente' ? drawWaiting(c) : drawCar(c, t);
  }
  requestAnimationFrame((ts) => draw(ts / 1000));
}

cv.onclick = (e) => {
  const r = cv.getBoundingClientRect();
  const x = (e.clientX - r.left) * cv.width / r.width, y = (e.clientY - r.top) * cv.height / r.height;
  selected = null;
  for (const c of cars.values()) if (Math.abs(c.x - x) < 30 && Math.abs(c.y - y) < 46) selected = c.v.ID;
  showInfo();
};

function showInfo() {
  const c = cars.get(selected);
  $('info').textContent = c
    ? `Véhicule ${c.v.ID} · ${c.v.State} · borne ${c.v.ChargerID < 0 ? '–' : c.v.ChargerID + 1} · SoC ${(c.v.Soc * 100).toFixed(0)} % → ${(c.v.TargetSoc * 100).toFixed(0)} % · ${c.v.AllocatedKW.toFixed(1)} kW · reste ${c.v.EnergyNeeded.toFixed(1)} kWh`
    : 'Clique sur une voiture.';
}

$('pause').onclick = () => { paused = !paused; $('pause').textContent = paused ? 'Reprendre' : 'Pause'; };

new EventSource('/events').onmessage = (e) => queue.push(JSON.parse(e.data));
setInterval(() => { if (!paused && queue.length) { apply(queue.shift()); showInfo(); } }, 200);
requestAnimationFrame((ts) => draw(ts / 1000));