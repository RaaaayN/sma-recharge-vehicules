const cv = document.getElementById('parking');
const ctx = cv.getContext('2d');
const N = 15;

// coin haut-gauche de la place i : 8 en haut, 7 en bas
function bay(i) {
  return { x: 20 + (i % 8) * 108, y: i < 8 ? 20 : 260 };
}

function drawLayout() {
  ctx.fillStyle = '#3b3f45';
  ctx.fillRect(0, 0, cv.width, cv.height);
  ctx.font = '13px system-ui';
  ctx.textAlign = 'center';
  ctx.strokeStyle = '#fff';
  ctx.lineWidth = 2;
  ctx.setLineDash([]);

  for (let i = 0; i < N; i++) {
    const { x, y } = bay(i);
    ctx.strokeRect(x, y, 96, 140);
    ctx.fillStyle = '#5ccf7f';
    ctx.fillRect(x + 36, i < 8 ? y + 6 : y + 112, 24, 22); // borne
  }

  // allée centrale
  ctx.setLineDash([16, 12]);
  ctx.beginPath();
  ctx.moveTo(0, 210);
  ctx.lineTo(cv.width, 210);
  ctx.stroke();
  ctx.setLineDash([]);
  ctx.fillStyle = '#fff';
  ctx.fillText('→ Entrée', 45, 198);
  ctx.fillText('Sortie →', 855, 198);
}

const COLORS = { 'en charge': '#f5a623', 'chargé': '#4a90e2', 'branché': '#9b9b9b' };

function drawCar(v) {
  const i = v.ChargerID;
  const { x, y } = bay(i);
  const cy = i < 8 ? y + 34 : y + 10; // la voiture évite le dessin de la borne
  ctx.fillStyle = COLORS[v.State] || '#9b9b9b';
  ctx.fillRect(x + 14, cy, 68, 96);

  ctx.fillStyle = '#5ccf7f'; // jauge de batterie
  ctx.fillRect(x + 14, cy + 90, 68 * v.Soc, 6);

  ctx.fillStyle = '#000';
  ctx.fillText(`V${v.ID}`, x + 48, cy + 30);
  ctx.fillText(`${(v.Soc * 100).toFixed(0)} %`, x + 48, cy + 50);
  ctx.fillText(`${v.AllocatedKW.toFixed(1)} kW`, x + 48, cy + 70);
}

async function main() {
  const cfg = await (await fetch('/config')).json();
  drawLayout();

  const es = new EventSource('/events');
  es.onmessage = (e) => {
    const s = JSON.parse(e.data);
    const vehicles = s.Vehicles || [];

    drawLayout();
    vehicles.filter(v => v.ChargerID >= 0 && v.State !== 'parti').forEach(drawCar);

    const waiting = vehicles.filter(v => v.State === 'en attente').length;
    const minutes = s.T * cfg.MinutesPerTick;
    const time = `${Math.floor(minutes / 60)}h${String(minutes % 60).padStart(2, '0')}`;
    ctx.fillStyle = '#fff';
    ctx.fillText(`${time} · ${waiting} en attente · ${s.TotalAllocated.toFixed(1)} / ${s.PSite} kW`, 450, 240);

    if (s.T >= cfg.Ticks - 1) es.close();
  };
}

main();