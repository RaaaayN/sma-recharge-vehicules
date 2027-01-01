// Onglet Scénario : réglages, tirage de la flotte et édition des véhicules à la main.

const PRESETS = {
  'Journée type': () => {},
  'Sessions réelles ACN': () => { S.Fleet.Source = 'acn'; },
  'Site saturé': () => { S.Sim.PSite = 20; S.Fleet.N = 60; },
  'Manque de bornes': () => { S.Sim.Chargers = 6; S.Fleet.N = 40; },
  'Usagers pressés': () => { [0.6, 0.25, 0.15].forEach((p, i) => { S.Fleet.Profiles[i].Share = p; S.Fleet.Hyp.Weights[i] = p; }); },
};

const MODE_HINTS = {
  market: 'Le prix monte tant que la demande dépasse la puissance du site. Chacun décide selon ce qu\'il accepte de payer.',
  fixed: 'Tout le monde paie le même prix. Une stratégie répartit la puissance disponible.',
  hybrid: 'Le marché fixe le prix. Si le prix maximum ne suffit pas, une stratégie répartit la puissance.',
};

// colonnes de la flotte : champ de simu.VehicleSpec, titre, type, échelle d'affichage, pas, colonne avancée ?
const COLUMNS = [
  ['Profile', 'Profil', 'profile'],
  ['ArrivalTick', 'Arrivée', 'time'],
  ['DepartTick', 'Départ', 'time'],
  ['CapacityKWh', 'Batterie (kWh)', 'number', 1, 1],
  ['MaxPowerKW', 'Puissance max (kW)', 'number', 1, 0.1],
  ['SoCArrival', 'Charge à l\'arrivée (%)', 'number', 100, 1],
  ['SoCTarget', 'Charge voulue (%)', 'number', 100, 1],
  ['MinKWh', 'Énergie min. (kWh)', 'number', 1, 0.1, true],
  ['BudgetEurKWh', 'Budget (€/kWh)', 'number', 1, 0.01, true],
  ['Alpha', 'α panne', 'number', 1, 0.1, true],
  ['Beta', 'β temps', 'number', 1, 0.1, true],
  ['Gamma', 'γ bon prix', 'number', 1, 0.05, true],
  ['WWait', 'Poids attente', 'number', 1, 0.05, true],
  ['WCost', 'Poids coût', 'number', 1, 0.05, true],
  ['WDepart', 'Poids départ', 'number', 1, 0.05, true],
];

// intervalles réglables : champ, titre, échelle
const RANGES = [
  ['ArrivalHour', 'Arrivée (h)', 1], ['StayHours', 'Séjour (h)', 1],
  ['ArrivalSoC', 'Charge à l\'arrivée (%)', 100], ['TargetSoC', 'Charge voulue (%)', 100],
  ['TripKm', 'Prochain trajet (km)', 1], ['ReserveKWh', 'Réserve (kWh)', 1],
  ['BudgetEurKWh', 'Budget (€/kWh)', 1],
  ['Alpha', 'α peur de la panne', 1], ['Beta', 'β pression du temps', 1], ['Gamma', 'γ seuil de bon prix', 1],
];

const shown = (x, scale = 1) => +(x * scale).toFixed(scale > 1 ? 1 : 3);
const at = (path) => path.split('.').reduce((o, k) => o[k], S);
const numberInput = (path, scale, label) => `<input type="number" step="any" data-path="${path}" data-scale="${scale}" aria-label="${label}">`;

function initScenario() {
  $('presets').innerHTML = Object.keys(PRESETS).map(name => `<button>${name}</button>`).join('');
  $('presets').onclick = (e) => {
    if (e.target.tagName !== 'BUTTON') return;
    resetSettings();
    PRESETS[e.target.textContent]();
    renderSettings();
    busy(() => generate(false));
  };
  resetSettings();
  renderSettings();
  renderFleet();
}

function resetSettings() {
  S.Sim = structuredClone(S.defaults.Sim);
  S.Fleet = structuredClone(S.defaults.Fleet);
}

// ---------- réglages ----------
function renderSettings() {
  const p = S.Sim.Policy;
  const mode = p === 'market' ? 'market' : p.startsWith('hybrid-') ? 'hybrid' : 'fixed';
  document.querySelector(`[name=mode][value=${mode}]`).checked = true;
  if (mode !== 'market') $('strategy').value = p.replace('hybrid-', '');
  $('strategyField').hidden = mode === 'market';
  $('modeHint').textContent = MODE_HINTS[mode];
  document.querySelectorAll('[data-modes]').forEach(el => el.hidden = !el.dataset.modes.includes(mode));

  const acn = S.Fleet.Source === 'acn';
  document.querySelectorAll('[name=source]').forEach(r => r.checked = r.value === S.Fleet.Source);
  $('shares').innerHTML = PROFILES.map((name, i) =>
    `<label>${name}s (%)${numberInput(acn ? `Fleet.Hyp.Weights.${i}` : `Fleet.Profiles.${i}.Share`, 100, name + 's, part en %')}</label>`).join('');
  $('advanced').innerHTML = acn ? acnTable() : rangesTable();

  document.querySelectorAll('[data-path]').forEach(el => el.value = shown(at(el.dataset.path), el.dataset.scale));
  renderLaunch();
}

function rangesTable() {
  const head = PROFILES.map(n => `<th colspan="2">${n}</th>`).join('');
  return `<table><tr><th>De, à</th>${head}</tr>` + RANGES.map(([key, label, scale]) =>
    `<tr><td>${label}</td>` + PROFILES.map((n, i) => ['Min', 'Max'].map(m =>
      `<td>${numberInput(`Fleet.Profiles.${i}.${key}.${m}`, scale, `${label}, ${n}, ${m}`)}</td>`).join('')).join('') + '</tr>').join('') + '</table>';
}

function acnTable() {
  const ranges = [['TargetSoC', 'Charge voulue (%)', 100], ['Alpha', 'α peur de la panne', 1], ['Beta', 'β pression du temps', 1], ['Gamma', 'γ seuil de bon prix', 1]];
  return '<p class="hint">Arrivée, séjour et énergie viennent des vraies sessions. Le reste se règle ici.</p>' +
    '<table><tr><th></th><th>De</th><th>À</th></tr>' + ranges.map(([key, label, scale]) =>
      `<tr><td>${label}</td>${[0, 1].map(i => `<td>${numberInput(`Fleet.Hyp.${key}.${i}`, scale, `${label}, ${i ? 'max' : 'min'}`)}</td>`).join('')}</tr>`).join('') + '</table>' +
    `<table><tr><th>Énergie minimale (% du besoin)</th>${PROFILES.map(n => `<th>${n}</th>`).join('')}</tr><tr><td></td>` +
    PROFILES.map((n, i) => `<td>${numberInput(`Fleet.Hyp.MinShare.${i}`, 100, 'Énergie minimale, ' + n)}</td>`).join('') + '</tr></table>' +
    '<table><tr><th>Batteries (kWh)</th><th>Puissance (kW)</th><th>Part (%)</th></tr>' + S.Fleet.Hyp.Batteries.map((_, i) =>
      `<tr><td>${numberInput(`Fleet.Hyp.Batteries.${i}.CapacityKWh`, 1, 'Capacité')}</td><td>${numberInput(`Fleet.Hyp.Batteries.${i}.MaxPowerKW`, 1, 'Puissance')}</td><td>${numberInput(`Fleet.Hyp.Batteries.${i}.Weight`, 100, 'Part')}</td></tr>`).join('') + '</table>';
}

$('settings').onsubmit = (e) => e.preventDefault();
$('settings').onchange = (e) => {
  const el = e.target;
  if (el.dataset.path) {
    const keys = el.dataset.path.split('.');
    const last = keys.pop();
    const integer = ['Chargers', 'N', 'Seed'].includes(last);
    if (el.value !== '') at(keys.join('.'))[last] = integer ? Math.max(0, Math.round(el.value)) : el.value / (el.dataset.scale || 1);
  } else if (el.name === 'source') {
    S.Fleet.Source = el.value;
  } else {
    const mode = document.querySelector('[name=mode]:checked').value;
    S.Sim.Policy = mode === 'market' ? 'market' : (mode === 'hybrid' ? 'hybrid-' : '') + $('strategy').value;
  }
  renderSettings();
  renderFleetStats();
};

// ---------- flotte ----------
async function generate(append) {
  const drawn = await api('fleet', S.Fleet);
  const offset = append ? Math.max(0, ...S.vehicles.map(v => v.ID)) : 0;
  drawn.forEach(v => v.ID += offset);
  S.vehicles = append ? [...S.vehicles, ...drawn] : drawn;
  renderFleet();
}

function renderFleet() {
  const cell = (v, i, [key, label, type, scale, step, adv]) => {
    const attrs = `data-i="${i}" data-k="${key}" aria-label="${label}, véhicule ${v.ID}"`;
    let input = `<input type="number" ${attrs} step="any" value="${shown(v[key], scale)}">`;
    if (type === 'time') input = `<input type="time" ${attrs} step="600" value="${hhmm(v[key])}">`;
    if (type === 'profile') input = `<select ${attrs}>${PROFILES.map((n, p) => `<option value="${p}" ${p === v[key] ? 'selected' : ''}>${n}</option>`).join('')}</select>`;
    return `<td class="${adv ? 'adv' : ''}">${input}</td>`;
  };
  $('fleetTable').innerHTML = `<thead><tr><th>N°</th>${COLUMNS.map(c => `<th class="${c[5] ? 'adv' : ''}">${c[1]}</th>`).join('')}<th></th></tr></thead><tbody>` +
    S.vehicles.map((v, i) => `<tr><td>${v.ID}</td>${COLUMNS.map(c => cell(v, i, c)).join('')}<td><button data-del="${i}" aria-label="Retirer le véhicule ${v.ID}">Retirer</button></td></tr>`).join('') + '</tbody>';
  $('fleetTable').hidden = !S.vehicles.length;
  $('fleetEmpty').hidden = S.vehicles.length > 0;
  renderFleetStats();
}

function renderFleetStats() {
  const list = S.vehicles;
  const present = DAY.map((_, t) => list.filter(v => t >= v.ArrivalTick && t < v.DepartTick).length);
  $('fleetStats').hidden = $('presenceChart').parentElement.hidden = !list.length;
  renderLaunch();
  if (!list.length) return;
  $('fleetStats').innerHTML = figures([
    ...PROFILES.map((n, p) => [n + 's', list.filter(v => v.Profile === p).length]),
    ['Énergie demandée', nf(sum(list, needKWh)) + ' kWh'],
    ['Séjour moyen', nf(sum(list, v => v.DepartTick - v.ArrivalTick) / list.length / 6, 1) + ' h'],
    ['Charge à l\'arrivée', pct(sum(list, v => v.SoCArrival) / list.length)],
    ['Affluence maximale', Math.max(...present) + ' véhicules'],
  ]);
  dayChart('presenceChart', [{ label: 'Véhicules présents', data: present, borderColor: 'steelblue' }, limitLine('Bornes', S.Sim.Chargers)]);
}

function renderLaunch() {
  $('launchText').textContent = S.vehicles.length
    ? `${S.vehicles.length} véhicules, ${nf(sum(S.vehicles, needKWh))} kWh demandés, ${S.Sim.Chargers} bornes, ${nf(S.Sim.PSite)} kW`
    : 'Flotte vide : elle sera générée avec les réglages actuels au lancement.';
}

$('fleetTable').onchange = (e) => {
  const { i, k } = e.target.dataset;
  const [, , type, scale] = COLUMNS.find(c => c[0] === k);
  const v = S.vehicles[i], raw = e.target.value;
  if (raw !== '') {
    if (type === 'time') { const [h, m] = raw.split(':'); v[k] = h * 6 + Math.floor(m / 10); }
    else v[k] = raw / (scale || 1);
  }
  e.target.value = type === 'time' ? hhmm(v[k]) : type === 'profile' ? v[k] : shown(v[k], scale);
  renderFleetStats();
};
$('fleetTable').onclick = (e) => {
  if (!e.target.dataset.del) return;
  S.vehicles.splice(e.target.dataset.del, 1);
  renderFleet();
};

$('generate').onclick = () => busy(() => generate(false));
$('append').onclick = () => busy(() => generate(true));
$('dice').onclick = () => { S.Fleet.Seed = Math.floor(Math.random() * 1e6); renderSettings(); busy(() => generate(false)); };
$('clearFleet').onclick = () => { S.vehicles = []; renderFleet(); };
$('showAdvanced').onchange = (e) => $('fleetTable').classList.toggle('all', e.target.checked);
$('addVehicle').onclick = () => {
  S.vehicles.push({ // un navetteur moyen, à modifier ensuite
    ID: Math.max(0, ...S.vehicles.map(v => v.ID)) + 1, Profile: 1, ArrivalTick: 48, DepartTick: 102,
    CapacityKWh: 52, MaxPowerKW: 7.4, SoCArrival: 0.35, SoCTarget: 0.85, Alpha: 1, Beta: 0.75, Gamma: 0.5,
    MinKWh: 5, BudgetEurKWh: 0.25, WWait: 0.25, WCost: 0.3, WDepart: 0.2,
  });
  renderFleet();
  $('fleetTable').querySelector('tbody tr:last-child select').focus();
};

// ---------- lancement ----------
$('runBtn').onclick = () => busy(async () => {
  if (!S.vehicles.length) await generate(false);
  openRun(await simulate(S.Sim.Policy), 'parking');
  play();
});
$('compareBtn').onclick = () => busy(async () => {
  if (!S.vehicles.length) await generate(false);
  const runs = [];
  for (const policy of POLICIES) {
    $('launchText').textContent = `Simulation ${runs.length + 1} sur ${POLICIES.length}…`;
    runs.push(await simulate(policy));
  }
  S.runs = runs;
  renderCompare();
  renderLaunch();
  location.hash = 'compare';
});

// ---------- enregistrer / ouvrir ----------
$('exportBtn').onclick = () => {
  const a = document.createElement('a');
  a.href = URL.createObjectURL(new Blob([JSON.stringify({ Sim: S.Sim, Fleet: S.Fleet, vehicles: S.vehicles }, null, 1)], { type: 'application/json' }));
  a.download = 'scenario.json';
  a.click();
  URL.revokeObjectURL(a.href);
};
$('importBtn').onclick = () => $('importFile').click();
$('importFile').onchange = (e) => busy(async () => {
  const file = e.target.files[0];
  if (!file) return;
  let data;
  try { data = JSON.parse(await file.text()); } catch { throw new Error('Ce fichier n\'est pas un scénario enregistré (JSON illisible).'); }
  e.target.value = ''; // pour pouvoir rouvrir le même fichier
  const sim = keepShape(S.defaults.Sim, data?.Sim), fleet = keepShape(S.defaults.Fleet, data?.Fleet);
  const vehicles = (Array.isArray(data?.vehicles) ? data.vehicles : []).map(v =>
    Object.fromEntries(['ID', ...COLUMNS.map(c => c[0])].map(k => [k, Number(v?.[k]) || 0])));
  Object.assign(S, { Sim: sim, Fleet: fleet, vehicles });
  renderSettings();
  renderFleet();
});

// recopie val en gardant la forme et les types de def : un fichier modifié à la main ne casse pas la page
function keepShape(def, val) {
  if (Array.isArray(def)) return def.map((d, i) => keepShape(d, val?.[i]));
  if (def && typeof def === 'object') return Object.fromEntries(Object.keys(def).map(k => [k, keepShape(def[k], val?.[k])]));
  return typeof val === typeof def ? val : def;
}
