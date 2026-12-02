const cv = document.getElementById('parking');
const ctx = cv.getContext('2d');

// sol
ctx.fillStyle = '#3b3f45';
ctx.fillRect(0, 0, cv.width, cv.height);

ctx.font = '13px system-ui';
ctx.textAlign = 'center';
ctx.strokeStyle = '#fff';
ctx.lineWidth = 2;

// 15 places : 8 en haut, 7 en bas, une borne par place
for (let i = 0; i < 15; i++) {
  const x = 20 + (i % 8) * 108;
  const y = i < 8 ? 20 : 260;
  ctx.strokeRect(x, y, 96, 140);
  ctx.fillStyle = '#5ccf7f';
  ctx.fillRect(x + 36, i < 8 ? y + 6 : y + 112, 24, 22); // borne
  ctx.fillStyle = '#fff';
  ctx.fillText(`Place ${i + 1}`, x + 48, y + 75);
}

// allée centrale
ctx.setLineDash([16, 12]);
ctx.beginPath();
ctx.moveTo(0, 210);
ctx.lineTo(cv.width, 210);
ctx.stroke();
ctx.fillText('→ Entrée', 45, 198);
ctx.fillText('Sortie →', 855, 198);