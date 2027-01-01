// Onglets Statistiques et Comparaison.

let sort = { key: 0, dir: 1 };

// colonnes du tableau des véhicules : titre, valeur (pour trier), affichage
const RESULT_COLUMNS = [
  ['N°', r => r.s.ID, r => `<button data-id="${r.s.ID}" aria-label="Voir le véhicule ${r.s.ID} dans le parking">${r.s.ID}</button>`],
  ['Profil', r => r.s.Profile, r => PROFILES[r.s.Profile]],
  ['Arrivée', r => r.s.ArrivalTick, r => clock(r.s.ArrivalTick)],
  ['Départ', r => r.s.DepartTick, r => clock(r.s.DepartTick)],
  ['Attente avant charge', r => r.d.WaitTicks, r => r.d.ReceivedKWh > 0 ? r.d.WaitTicks * 10 + ' min' : r.d.GaveUp ? 'a abandonné' : 'jamais chargé'],
  ['Énergie voulue', r => r.d.TargetKWh, r => nf(r.d.TargetKWh, 1) + ' kWh'],
  ['Énergie reçue', r => r.d.ReceivedKWh, r => nf(r.d.ReceivedKWh, 1) + ' kWh'],
  ['Part reçue', r => r.share, r => pct(r.share), r => r.d.ReceivedKWh < r.d.MinKWh],
  ['Payé', r => r.d.Paid, r => nf(r.d.Paid, 2) + ' €'],
  ['Satisfaction', r => r.d.Score, r => nf(r.d.Score, 2)],
];

const rowsOf = (run) => run.vehicles.map((s, i) => {
  const d = run.res.Vehicles[i];
  return { s, d, share: d.TargetKWh > 0 ? Math.min(1, d.ReceivedKWh / d.TargetKWh) : 1 };
});

function renderStats() {
  const { res, totals: t, params } = S.run, m = res.Summary;
  $('kpis').innerHTML = figures([
    ['Objectif atteint', pct(m.TargetRate), 'Part des véhicules repartis avec toute l\'énergie voulue'],
    ['Échec critique', pct(m.CriticalRate), 'Part des véhicules repartis sous leur énergie minimale'],
    ['Abandons', pct(m.AbandonRate), 'Part des véhicules qui ont renoncé à attendre une borne'],
    ['Satisfaction moyenne', nf(m.MeanScore, 2), 'Entre 0 et 1 : énergie reçue, moins les pénalités d\'attente et de coût'],
    ['10e centile', nf(m.P10Score, 2), 'Satisfaction des 10 % les moins bien servis'],
    ['Indice de Jain', nf(m.Jain, 2), 'Équité : 1 si tous reçoivent la même part de leur besoin'],
    ['Énergie livrée', `${nf(t.energy)} kWh`, `Sur ${nf(t.wanted)} kWh demandés`],
    ['Recette', nf(t.revenue, 2) + ' €'],
    ['Prix moyen payé', nf(t.avgPrice, 3) + ' €/kWh'],
    ['Pic de puissance', nf(t.peak, 1) + ' kW', `Limite du site : ${nf(params.PSite)} kW`],
    ['Dépassements', t.overloads * res.MinutesPerTick + ' min', 'Temps passé au-dessus de la limite du site'],
    ['Bornes occupées', pct(t.chargerUse), 'En moyenne sur 24 heures'],
    ['Attente moyenne', nf(t.wait) + ' min', 'Entre l\'arrivée et le premier kWh. Un véhicule jamais chargé compte tout son séjour'],
  ]);

  dayChart('powerChart', powerSeries(S.run));
  dayChart('priceChart', [{ label: 'Prix', data: res.Ticks.map(t => t.Price), borderColor: 'steelblue' }]);
  dayChart('carsChart', carSeries(S.run));
  const bins = Array(10).fill(0);
  res.Vehicles.forEach(v => bins[Math.min(9, Math.floor(v.Score * 10))]++);
  drawChart('scoreChart', 'bar', bins.map((_, i) => `${nf(i / 10, 1)} à ${nf((i + 1) / 10, 1)}`),
    [{ label: 'Véhicules', data: bins, backgroundColor: 'steelblue', borderWidth: 0 }]);

  const rows = rowsOf(S.run);
  $('profileTable').innerHTML = '<thead><tr><th>Profil</th><th>Véhicules</th><th>Satisfaction moyenne</th><th>Énergie reçue</th><th>Part du besoin</th><th>Sous le minimum</th><th>Attente moyenne</th><th>Prix moyen</th></tr></thead><tbody>' +
    PROFILES.map((name, p) => {
      const g = rows.filter(r => r.s.Profile === p), n = g.length;
      if (!n) return `<tr><td>${name}</td><td>0</td>${'<td>–</td>'.repeat(6)}</tr>`;
      const got = sum(g, r => r.d.ReceivedKWh), want = sum(g, r => r.d.TargetKWh);
      return `<tr><td>${name}</td><td>${n}</td><td>${nf(sum(g, r => r.d.Score) / n, 2)}</td><td>${nf(got)} kWh</td><td>${want ? pct(got / want) : '–'}</td>` +
        `<td>${g.filter(r => r.d.ReceivedKWh < r.d.MinKWh).length}</td><td>${nf(sum(g, r => r.d.WaitTicks) / n * 10)} min</td><td>${got ? nf(sum(g, r => r.d.Paid) / got, 3) + ' €/kWh' : '–'}</td></tr>`;
    }).join('') + '</tbody>';
  renderResults();
}

function renderResults() {
  const value = RESULT_COLUMNS[sort.key][1];
  const rows = rowsOf(S.run).sort((a, b) => (value(a) - value(b)) * sort.dir || a.s.ID - b.s.ID);
  $('resultTable').innerHTML = '<thead><tr>' + RESULT_COLUMNS.map(([label], i) =>
    `<th ${i === sort.key ? `aria-sort="${sort.dir > 0 ? 'ascending' : 'descending'}"` : ''}><button data-sort="${i}">${label}${i === sort.key ? (sort.dir > 0 ? ' ▲' : ' ▼') : ''}</button></th>`).join('') + '</tr></thead><tbody>' +
    rows.map(r => `<tr>${RESULT_COLUMNS.map(([, , show, bad]) => `<td class="${bad?.(r) ? 'bad' : ''}" ${bad?.(r) ? 'title="Sous l\'énergie minimale"' : ''}>${show(r)}</td>`).join('')}</tr>`).join('') + '</tbody>';
}

$('resultTable').onclick = (e) => {
  const b = e.target.closest('button');
  if (!b) return;
  if (b.dataset.sort) {
    const key = +b.dataset.sort;
    sort = { key, dir: key === sort.key ? -sort.dir : 1 };
    renderResults();
    $('resultTable').querySelector(`[data-sort="${key}"]`).focus();
  } else {
    const id = +b.dataset.id;
    location.hash = 'parking';
    showTab();
    setTick(specOf(id).ArrivalTick, true);
    select(id);
  }
};

// ---------- comparaison ----------
// titre, valeur, affichage, sens du meilleur (1 : plus haut, -1 : plus bas, 0 : neutre)
const COMPARE_COLUMNS = [
  ['Objectif atteint', r => r.res.Summary.TargetRate, pct, 1],
  ['Échec critique', r => r.res.Summary.CriticalRate, pct, -1],
  ['Abandons', r => r.res.Summary.AbandonRate, pct, -1],
  ['Satisfaction moyenne', r => r.res.Summary.MeanScore, x => nf(x, 2), 1],
  ['10e centile', r => r.res.Summary.P10Score, x => nf(x, 2), 1],
  ['Jain', r => r.res.Summary.Jain, x => nf(x, 2), 1],
  ['Énergie livrée', r => r.totals.energy, x => nf(x) + ' kWh', 1],
  ['Attente moyenne', r => r.totals.wait, x => nf(x) + ' min', -1],
  ['Prix moyen', r => r.totals.avgPrice, x => nf(x, 3) + ' €', 0],
  ['Recette', r => r.totals.revenue, x => nf(x, 2) + ' €', 0],
  ['Pic', r => r.totals.peak, x => nf(x, 1) + ' kW', 0],
  ['Dépassements', r => r.totals.overloads * 10, x => x + ' min', -1],
];

function renderCompare() {
  const { params, vehicles } = S.runs[0];
  $('compareText').textContent = `Les 11 politiques sur la même flotte : ${vehicles.length} véhicules, ${params.Chargers} bornes, ${nf(params.PSite)} kW. Le meilleur résultat de chaque colonne est en gras, sauf si toutes les politiques sont à égalité.`;
  const best = COMPARE_COLUMNS.map(([, value, show, way]) => {
    const all = S.runs.map(value), top = way > 0 ? Math.max(...all) : Math.min(...all);
    return way && new Set(all.map(show)).size > 1 ? show(top) : null;
  });
  $('compareTable').innerHTML = `<thead><tr><th>Politique</th>${COMPARE_COLUMNS.map(c => `<th>${c[0]}</th>`).join('')}<th></th></tr></thead><tbody>` +
    S.runs.map((r, i) => `<tr><td>${r.res.Name}</td>${COMPARE_COLUMNS.map(([, value, show], c) =>
      `<td class="${show(value(r)) === best[c] ? 'best' : ''}">${show(value(r))}</td>`).join('')}<td><button data-run="${i}">Ouvrir</button></td></tr>`).join('') + '</tbody>';
}
$('compareTable').onclick = (e) => { if (e.target.dataset.run) openRun(S.runs[e.target.dataset.run], 'stats'); };
