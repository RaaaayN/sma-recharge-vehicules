const $ = (id) => document.getElementById(id);

function lineChart(id, title, datasets) {
  return new Chart($(id), {
    type: 'line',
    data: { labels: [], datasets: datasets.map(d => ({ data: [], pointRadius: 0, ...d })) },
    options: { animation: false, scales: { y: { beginAtZero: true, title: { display: true, text: title } } } },
  });
}

function push(chart, label, ...values) {
  chart.data.labels.push(label);
  values.forEach((v, i) => chart.data.datasets[i].data.push(v));
  chart.update();
}

const powerChart = lineChart('powerChart', 'kW', [
  { label: 'Limite du site (kW)', borderColor: 'crimson', borderDash: [6, 4] },
  { label: 'Puissance allouée (kW)', borderColor: 'steelblue' },
]);
const priceChart = lineChart('priceChart', '€/kWh', [{ label: 'Prix (€/kWh)', borderColor: 'seagreen' }]);

let peak = 0;
let overloads = 0;


async function showSummary() {
  const m = await (await fetch('/summary')).json();
  $('targetRate').textContent = `${(m.TargetRate * 100).toFixed(0)} %`;
  $('criticalRate').textContent = `${(m.CriticalRate * 100).toFixed(0)} %`;
  $('meanScore').textContent = m.MeanScore.toFixed(2);
  $('p10Score').textContent = m.P10Score.toFixed(2);
  $('jain').textContent = m.Jain.toFixed(2);
  $('satSection').hidden = false;
}






async function main() {
  const cfg = await (await fetch('/config')).json();
  $('status').textContent = `${cfg.Strategy} · ${cfg.Ticks} ticks de ${cfg.MinutesPerTick} min`;

  const es = new EventSource('/events');
  es.onmessage = (e) => {
    const s = JSON.parse(e.data);
    const minutes = s.T * cfg.MinutesPerTick;
    const time = `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, '0')}`;

    push(powerChart, time, s.PSite, s.TotalAllocated);
    push(priceChart, time, s.Price);

    const vehicles = s.Vehicles || [];
    peak = Math.max(peak, s.TotalAllocated);
    if (s.TotalAllocated > s.PSite + 1e-6) overloads++;
    $('plugged').textContent = vehicles.filter(v => v.ChargerID >= 0).length;
    $('power').textContent = `${s.TotalAllocated.toFixed(1)} kW`;
    $('peak').textContent = `${peak.toFixed(1)} kW`;
    $('overloads').textContent = overloads;

    $('rows').innerHTML = vehicles.map(v =>
      `<tr><td>${v.ID}</td><td>${v.State}</td><td>${v.ChargerID >= 0 ? v.ChargerID : '–'}</td>` +
      `<td>${(v.Soc * 100).toFixed(0)} / ${(v.TargetSoc * 100).toFixed(0)} %</td>` +
      `<td>${v.AllocatedKW.toFixed(1)}</td><td>${v.EnergyNeeded.toFixed(1)}</td></tr>`
    ).join('');

    if (s.T >= cfg.Ticks - 1) {
      es.close();
      $('status').textContent += ' · terminé';
      showSummary();
    }
  };
  es.onerror = () => { es.close(); $('status').textContent = 'Connexion perdue, recharge la page'; };
}





main();