// État commun, appels au serveur, onglets et graphiques.
// Le serveur calcule toute la journée d'un coup ; le navigateur la rejoue ensuite librement.

const $ = (id) => document.getElementById(id);

const PROFILES = ['Urgent', 'Navetteur', 'Flexible']; // même ordre que simu.ProfileID
const PROFILE_COLORS = ['#eb6834', '#4682b4', '#1baf7a'];
const STATE_LABELS = { 'en charge': 'En charge', 'branché': 'Branché sans courant', 'en attente': 'En attente d\'une borne', 'chargé': 'Chargé', 'absent': 'Pas encore arrivé', 'parti': 'Parti', 'a abandonné': 'A abandonné' };
const hasLeft = (v) => v.State === 'parti' || v.State === 'a abandonné';
const POLICIES = ['market', ...['fcfs', 'edf', 'llf', 'lowsoc', 'equal'].flatMap(s => [s, 'hybrid-' + s])];

const S = {
  Sim: null, Fleet: null, defaults: null, // réglages, mêmes champs que SimParams et FleetParams en Go
  vehicles: [],                           // flotte en cours d'édition
  run: null,                              // simulation affichée : { params, vehicles, res, totals }
  runs: [],                               // simulations de l'onglet Comparaison
};

// ---------- petits outils ----------
const nf = (x, d = 0) => x.toLocaleString('fr-FR', { minimumFractionDigits: d, maximumFractionDigits: d });
const pct = (x) => nf(x * 100) + ' %';
const sum = (list, f = (x) => x) => list.reduce((t, x) => t + f(x), 0);
const hhmm = (tick) => `${String(Math.floor(tick / 6)).padStart(2, '0')}:${String(tick % 6 * 10).padStart(2, '0')}`; // 1 tick = 10 min
const clock = (tick) => hhmm(tick).replace(':', 'h').replace(/^0/, '');
const needKWh = (v) => (v.SoCTarget - v.SoCArrival) * v.CapacityKWh;
const figures = (list) => list.map(([label, value, help = '']) => `<div title="${help}">${label}<strong>${value}</strong></div>`).join('');

function showError(text) {
  $('error').textContent = text || '';
  $('error').hidden = !text;
}

async function api(path, body) {
  let r;
  try {
    r = await fetch('/api/' + path, body && { method: 'POST', body: JSON.stringify(body) });
  } catch {
    throw new Error('Le serveur ne répond pas. Relance « go run ./cmd/gui » puis recharge la page.');
  }
  if (!r.ok) throw new Error((await r.text()).trim());
  return r.json();
}

// bloque les boutons de lancement pendant f, et affiche l'erreur s'il y en a une
async function busy(f) {
  const buttons = document.querySelectorAll('#scenario button');
  showError();
  buttons.forEach(b => b.disabled = true);
  try { await f(); } catch (e) { showError(e.message); scrollTo(0, 0); }
  buttons.forEach(b => b.disabled = false);
}

// ---------- simulation ----------
async function simulate(policy) {
  const params = { ...S.Sim, Policy: policy };
  const vehicles = structuredClone(S.vehicles);
  const res = await api('simulate', { ...params, Vehicles: vehicles });
  return { params, vehicles, res, totals: totals(params, vehicles, res) };
}

// totaux de la journée, affichés dans Statistiques et Comparaison
function totals(params, vehicles, res) {
  const hours = res.MinutesPerTick / 60;
  const energy = sum(res.DeliveredKW) * hours;
  const revenue = sum(res.Vehicles, v => v.Paid);
  const plugged = sum(res.Ticks, t => t.Vehicles.filter(v => v.ChargerID >= 0).length);
  return {
    energy, revenue,
    wanted: sum(vehicles, needKWh),
    avgPrice: energy ? revenue / energy : 0,
    peak: Math.max(...res.DeliveredKW),
    overloads: res.DeliveredKW.filter(p => p > params.PSite + 1e-6).length,
    chargerUse: plugged / (res.Ticks.length * params.Chargers),
    wait: sum(res.Vehicles, v => v.WaitTicks) / vehicles.length * res.MinutesPerTick,
  };
}

function openRun(run, tab) {
  S.run = run;
  $('runLabel').textContent = `${run.res.Name}, ${nf(run.params.PSite)} kW, ${run.params.Chargers} bornes, ${run.vehicles.length} véhicules`;
  loadParking();
  renderStats();
  location.hash = tab;
  showTab();
}

// ---------- onglets ----------
function showTab() {
  const tab = ['parking', 'stats', 'compare'].find(t => '#' + t === location.hash) || 'scenario';
  const ready = tab === 'scenario' || (tab === 'compare' ? S.runs.length > 0 : S.run);
  for (const id of ['scenario', 'parking', 'stats', 'compare']) $(id).hidden = id !== tab || !ready;
  $('noRun').hidden = !!ready;
  document.querySelectorAll('nav a').forEach(a => {
    a.hash === '#' + tab ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current');
  });
  if (tab !== 'parking') pause();
  scrollTo(0, 0); // sinon le navigateur saute sous l'en-tête
}
addEventListener('hashchange', showTab);

// ---------- graphiques ----------
const charts = {};

// trait vertical à l'heure affichée dans le parking
const cursor = {
  id: 'cursor',
  afterDatasetsDraw(chart) {
    if (!chart.options.cursor) return;
    const x = chart.scales.x.getPixelForValue(now), { top, bottom } = chart.chartArea;
    chart.ctx.save();
    chart.ctx.strokeStyle = '#444'; chart.ctx.lineWidth = 1.5;
    chart.ctx.beginPath(); chart.ctx.moveTo(x, top); chart.ctx.lineTo(x, bottom); chart.ctx.stroke();
    chart.ctx.restore();
  },
};

function drawChart(id, type, labels, datasets, options = {}) {
  charts[id]?.destroy();
  charts[id] = new Chart($(id), {
    type, plugins: [cursor],
    data: { labels, datasets: datasets.map(d => ({ pointRadius: 0, borderWidth: 2, backgroundColor: d.borderColor, ...d })) },
    options: {
      animation: false, maintainAspectRatio: false, interaction: { mode: 'index', intersect: false },
      plugins: { legend: { display: datasets.length > 1, labels: { boxWidth: 14, boxHeight: 2 } } },
      scales: {
        x: { grid: { display: false }, ticks: { maxTicksLimit: 9, maxRotation: 0 } },
        y: { beginAtZero: true, border: { display: false }, grid: { color: '#eee' }, ticks: { maxTicksLimit: 6 } },
      },
      ...options,
    },
  });
}

const DAY = Array.from({ length: 144 }, (_, t) => clock(t));
function dayChart(id, datasets, options) {
  drawChart(id, 'line', DAY, datasets, options);
  const step = id === 'socChart' ? 36 : 24; // une graduation toutes les 4 h (6 h pour le petit graphique)
  Object.assign(charts[id].options.scales.x.ticks, { autoSkip: false, maxTicksLimit: 145, callback: (_, t) => t % step ? null : clock(t) });
  charts[id].update();
}
const limitLine = (label, value) => ({ label, data: DAY.map(() => value), borderColor: '#444', borderDash: [6, 4], borderWidth: 1.5 });

// courbes partagées entre Parking et Statistiques
const powerSeries = (run) => [
  { label: 'Délivrée', data: run.res.DeliveredKW, borderColor: 'steelblue' },
  limitLine('Limite du site', run.params.PSite),
];
const carSeries = (run) => [
  ...[['en charge', 'steelblue'], ['en attente', 'crimson']].map(([state, color]) => ({
    label: STATE_LABELS[state], borderColor: color,
    data: run.res.Ticks.map(t => t.Vehicles.filter(v => v.State === state).length),
  })),
  limitLine('Bornes', run.params.Chargers),
];

async function start() {
  if (window.Chart) {
    Chart.defaults.font.family = 'system-ui, sans-serif';
  } else {
    showError('Chart.js n\'a pas pu être chargé : il faut une connexion internet pour voir les graphiques.');
    window.Chart = class { options = { scales: { x: { ticks: {} } } }; destroy() {} draw() {} update() {} };
  }
  try {
    S.defaults = await api('defaults');
    initScenario();
  } catch (e) { showError(e.message); }
  showTab();
}
