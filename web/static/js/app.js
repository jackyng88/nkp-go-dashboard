const samples = [];
const MAX = 30;

async function refresh() {
  try {
    const res = await fetch('/api/status', { cache: 'no-store' });
    const d = await res.json();
    document.getElementById('uptime').textContent = d.uptime;
    document.getElementById('requests').textContent = d.requests;
    document.getElementById('goroutines').textContent = d.goroutines;
    document.getElementById('memory').textContent = d.memory_mb.toFixed(1) + ' MB';
    document.getElementById('goversion').textContent = d.go_version;
    document.getElementById('hostname').textContent = d.hostname;
    document.getElementById('timestamp').textContent = new Date(d.timestamp).toLocaleTimeString();

    samples.push(d.requests);
    if (samples.length > MAX) samples.shift();
    draw();
  } catch (e) {
    console.error('status fetch failed', e);
  }
}

function draw() {
  const c = document.getElementById('chart');
  const ctx = c.getContext('2d');
  const w = c.width, h = c.height;
  ctx.clearRect(0, 0, w, h);

  // grid
  ctx.strokeStyle = 'rgba(255,255,255,0.08)';
  ctx.lineWidth = 1;
  for (let i = 1; i < 4; i++) {
    const y = (h / 4) * i;
    ctx.beginPath(); ctx.moveTo(0, y); ctx.lineTo(w, y); ctx.stroke();
  }

  if (samples.length < 2) return;
  const min = Math.min(...samples);
  const max = Math.max(...samples);
  const range = Math.max(1, max - min);
  const step = w / (MAX - 1);

  // gradient fill
  const grad = ctx.createLinearGradient(0, 0, 0, h);
  grad.addColorStop(0, 'rgba(124,92,255,0.35)');
  grad.addColorStop(1, 'rgba(34,211,238,0.05)');
  ctx.beginPath();
  samples.forEach((v, i) => {
    const x = i * step + (MAX - samples.length) * step;
    const y = h - ((v - min) / range) * (h - 20) - 10;
    if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  });
  const lastX = (samples.length - 1) * step + (MAX - samples.length) * step;
  ctx.lineTo(lastX, h);
  ctx.lineTo((MAX - samples.length) * step, h);
  ctx.closePath();
  ctx.fillStyle = grad;
  ctx.fill();

  // line
  ctx.beginPath();
  samples.forEach((v, i) => {
    const x = i * step + (MAX - samples.length) * step;
    const y = h - ((v - min) / range) * (h - 20) - 10;
    if (i === 0) ctx.moveTo(x, y); else ctx.lineTo(x, y);
  });
  ctx.strokeStyle = '#7c5cff';
  ctx.lineWidth = 2;
  ctx.stroke();
}

setInterval(refresh, 2000);
refresh();
draw();
