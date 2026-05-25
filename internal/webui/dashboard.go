package webui

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>MaxPlus Relay — Dashboard</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;500;600;700&family=JetBrains+Mono:wght@400;500;600&display=swap" rel="stylesheet">
<style>
*{margin:0;padding:0;box-sizing:border-box}
:root{
  --bg:#030712;
  --surface:rgba(17, 24, 39, 0.7);
  --border:rgba(255, 255, 255, 0.06);
  --border-hover:rgba(6, 182, 212, 0.3);
  --text:#f3f4f6;
  --dim:#9ca3af;
  --green:#10b981;
  --green-glow:rgba(16, 185, 129, 0.15);
  --red:#ef4444;
  --red-glow:rgba(239, 68, 68, 0.15);
  --yellow:#f59e0b;
  --yellow-glow:rgba(245, 158, 11, 0.15);
  --cyan:#06b6d4;
  --cyan-glow:rgba(6, 182, 212, 0.2);
  --blue:#3b82f6;
  --magenta:#d946ef;
  --font:'Outfit',sans-serif;
  --font-mono:'JetBrains Mono',monospace;
}
body{
  background:radial-gradient(circle at top, #0f172a 0%, #030712 100%);
  color:var(--text);
  font-family:var(--font);
  font-size:14px;
  line-height:1.6;
  padding:24px;
  min-height:100vh;
  padding-bottom:100px;
}
.header{
  display:flex;
  justify-content:space-between;
  align-items:center;
  margin-bottom:28px;
  border-bottom:1px solid var(--border);
  padding-bottom:16px;
}
h1{
  font-size:24px;
  font-weight:700;
  color:var(--text);
  display:flex;
  align-items:center;
  gap:8px;
  background:linear-gradient(to right, #ffffff, var(--cyan));
  -webkit-background-clip:text;
  -webkit-text-fill-color:transparent;
}
h1 span.logo-bolt {
  background:linear-gradient(135deg, #f59e0b, #ef4444);
  -webkit-background-clip:text;
  -webkit-text-fill-color:transparent;
}
.subtitle{
  color:var(--dim);
  font-size:13px;
  margin-top:2px;
}
.grid{
  display:grid;
  grid-template-columns:repeat(auto-fit,minmax(200px,1fr));
  gap:16px;
  margin-bottom:28px;
}
.card{
  background:var(--surface);
  backdrop-filter:blur(16px);
  -webkit-backdrop-filter:blur(16px);
  border:1px solid var(--border);
  border-radius:12px;
  padding:18px;
  box-shadow:0 8px 32px 0 rgba(0,0,0,0.37);
  transition:all 0.3s cubic-bezier(0.4,0,0.2,1);
}
.card:hover{
  transform:translateY(-2px);
  border-color:var(--border-hover);
  box-shadow:0 10px 25px 0 var(--cyan-glow);
}
.card .label{
  font-size:11px;
  font-weight:600;
  text-transform:uppercase;
  color:var(--dim);
  letter-spacing:1.5px;
}
.card .value{
  font-size:28px;
  font-weight:700;
  margin-top:6px;
}
.card .value.cyan{color:var(--cyan);text-shadow:0 0 15px var(--cyan-glow)}
.card .value.green{color:var(--green);text-shadow:0 0 15px var(--green-glow)}
.card .value.red{color:var(--red);text-shadow:0 0 15px var(--red-glow)}
.endpoints{
  margin-bottom:28px;
}
.endpoints h2{
  font-size:14px;
  font-weight:600;
  color:var(--dim);
  margin-bottom:12px;
  text-transform:uppercase;
  letter-spacing:1.5px;
}
.ep-grid{
  display:grid;
  grid-template-columns:repeat(auto-fit,minmax(280px,1fr));
  gap:12px;
}
.ep{
  background:var(--surface);
  backdrop-filter:blur(16px);
  -webkit-backdrop-filter:blur(16px);
  border:1px solid var(--border);
  border-radius:10px;
  padding:14px 18px;
  display:flex;
  justify-content:space-between;
  align-items:center;
  box-shadow:0 4px 20px 0 rgba(0,0,0,0.2);
  transition:all 0.3s ease;
}
.ep:hover{
  border-color:var(--border-hover);
  box-shadow:0 6px 20px 0 var(--cyan-glow);
}
.ep .name{
  font-weight:600;
  font-size:15px;
  color:#fff;
}
.ep .status{
  font-size:11px;
  padding:4px 12px;
  border-radius:20px;
  font-weight:700;
  letter-spacing:0.5px;
  text-transform:uppercase;
}
.ep .status.HEALTHY{
  background:rgba(16,185,129,0.1);
  color:var(--green);
  border:1px solid rgba(16,185,129,0.2);
  box-shadow:0 0 10px rgba(16,185,129,0.1);
}
.ep .status.DEGRADED{
  background:rgba(245,158,11,0.1);
  color:var(--yellow);
  border:1px solid rgba(245,158,11,0.2);
  box-shadow:0 0 10px rgba(245,158,11,0.1);
}
.ep .status.DOWN{
  background:rgba(239,68,68,0.1);
  color:var(--red);
  border:1px solid rgba(239,68,68,0.2);
  box-shadow:0 0 10px rgba(239,68,68,0.1);
}
.ep .meta{
  color:var(--dim);
  font-size:12px;
  margin-top:4px;
  font-family:var(--font-mono);
}
.logs{
  background:var(--surface);
  backdrop-filter:blur(16px);
  -webkit-backdrop-filter:blur(16px);
  border:1px solid var(--border);
  border-radius:12px;
  overflow:hidden;
  box-shadow:0 8px 32px 0 rgba(0,0,0,0.37);
}
.logs-header{
  padding:14px 18px;
  border-bottom:1px solid var(--border);
  display:flex;
  justify-content:space-between;
  align-items:center;
  background:rgba(15,23,42,0.3);
}
.logs-header h2{
  font-size:14px;
  font-weight:600;
  color:var(--dim);
  text-transform:uppercase;
  letter-spacing:1.5px;
}
.logs-header .live{
  color:var(--green);
  font-size:12px;
  font-weight:600;
  display:flex;
  align-items:center;
  gap:6px;
  animation:pulse 2s infinite;
}
@keyframes pulse{
  0%,100%{opacity:1}
  50%{opacity:.4}
}
#log-container{
  height:450px;
  overflow-y:auto;
  padding:8px 0;
  scroll-behavior:smooth;
  font-family:var(--font-mono);
}
#log-container::-webkit-scrollbar{
  width:8px;
}
#log-container::-webkit-scrollbar-track{
  background:transparent;
}
#log-container::-webkit-scrollbar-thumb{
  background:rgba(255,255,255,0.1);
  border-radius:4px;
}
#log-container::-webkit-scrollbar-thumb:hover{
  background:rgba(255,255,255,0.2);
}
.log-entry{
  padding:6px 18px;
  font-size:12.5px;
  border-bottom:1px solid rgba(255,255,255,0.02);
  display:flex;
  gap:12px;
  align-items:baseline;
  transition:background 0.2s ease;
}
.log-entry:hover{
  background:rgba(255,255,255,0.03);
}
.log-entry .time{
  color:var(--dim);
  min-width:70px;
}
.log-entry .tag{
  min-width:55px;
  font-weight:700;
  text-align:center;
  border-radius:3px;
  font-size:10px;
  padding:1px 4px;
}
.log-entry .tag.REQ{background:rgba(6,182,212,0.15);color:var(--cyan)}
.log-entry .tag.TRY{background:rgba(156,163,175,0.15);color:var(--dim)}
.log-entry .tag.OK{background:rgba(16,185,129,0.15);color:var(--green)}
.log-entry .tag.FAIL{background:rgba(239,68,68,0.15);color:var(--red)}
.log-entry .tag.FALL{background:rgba(245,158,11,0.15);color:var(--yellow)}
.log-entry .tag.SKIP{background:rgba(156,163,175,0.1);color:var(--dim)}
.log-entry .rid{
  color:var(--dim);
  min-width:60px;
}
.log-entry .model{
  color:var(--magenta);
  font-weight:600;
}
.log-entry .ep-name{
  color:var(--blue);
  font-weight:500;
}
.log-entry .detail{
  color:var(--dim);
}
.log-entry .latency{
  color:var(--yellow);
  font-weight:500;
}
.log-entry .status-ok{
  color:var(--green);
  font-weight:700;
}
.log-entry .status-err{
  color:var(--red);
  font-weight:700;
}
.connected{
  display:inline-flex;
  align-items:center;
  gap:6px;
  font-size:12px;
  color:var(--green);
  background:rgba(16,185,129,0.1);
  padding:4px 12px;
  border-radius:20px;
  border:1px solid rgba(16,185,129,0.2);
  font-weight:600;
}
.disconnected{
  display:inline-flex;
  align-items:center;
  gap:6px;
  font-size:12px;
  color:var(--red);
  background:rgba(239,68,68,0.1);
  padding:4px 12px;
  border-radius:20px;
  border:1px solid rgba(239,68,68,0.2);
  font-weight:600;
}

/* ──────────────────────────────────────────────
   ASSISTANT WIDGET (RENAME TO BYPASS ADBLOCK)
   ────────────────────────────────────────────── */
#assistant-toggle{
  position:fixed;
  right:30px;
  bottom:30px;
  width:60px;
  height:60px;
  border-radius:50%;
  background:linear-gradient(135deg, var(--cyan), var(--blue));
  border:none;
  color:white;
  cursor:pointer;
  box-shadow:0 8px 32px 0 rgba(6,182,212,0.3);
  display:flex;
  align-items:center;
  justify-content:center;
  z-index:999;
  transition:all 0.3s cubic-bezier(0.175, 0.885, 0.32, 1.275);
}
#assistant-toggle:hover{
  transform:scale(1.1);
  box-shadow:0 12px 40px 0 rgba(6,182,212,0.5);
}
#assistant-toggle svg{
  width:26px;
  height:26px;
  fill:currentColor;
}
#assistant-box{
  position:fixed;
  right:30px;
  bottom:105px;
  width:380px;
  height:520px;
  background:rgba(15,23,42,0.95);
  backdrop-filter:blur(24px);
  -webkit-backdrop-filter:blur(24px);
  border:1px solid rgba(255,255,255,0.08);
  border-radius:16px;
  box-shadow:0 12px 40px rgba(0,0,0,0.5);
  display:flex;
  flex-direction:column;
  z-index:998;
  overflow:hidden;
  transform:scale(0.8) translateY(20px);
  opacity:0;
  pointer-events:none;
  transition:all 0.3s cubic-bezier(0.175, 0.885, 0.32, 1.1);
}
#assistant-box.open{
  transform:scale(1) translateY(0);
  opacity:1;
  pointer-events:auto;
}
.assistant-header{
  padding:14px 18px;
  background:rgba(30,41,59,0.5);
  border-bottom:1px solid rgba(255,255,255,0.06);
  display:flex;
  justify-content:space-between;
  align-items:center;
}
.assistant-title{
  font-weight:600;
  font-size:15px;
  display:flex;
  align-items:center;
  gap:8px;
}
.assistant-title .dot{
  width:8px;
  height:8px;
  border-radius:50%;
  background:var(--green);
  box-shadow:0 0 8px var(--green);
}
.assistant-header select{
  background:rgba(0,0,0,0.3);
  border:1px solid rgba(255,255,255,0.1);
  color:white;
  padding:4px 8px;
  border-radius:6px;
  font-family:var(--font);
  font-size:12px;
  cursor:pointer;
  outline:none;
}
.assistant-messages{
  flex:1;
  padding:16px;
  overflow-y:auto;
  display:flex;
  flex-direction:column;
  gap:12px;
}
.assistant-messages::-webkit-scrollbar{
  width:5px;
}
.assistant-messages::-webkit-scrollbar-thumb{
  background:rgba(255,255,255,0.1);
  border-radius:10px;
}
.msg{
  max-width:85%;
  padding:10px 14px;
  border-radius:12px;
  font-size:13.5px;
  line-height:1.4;
  word-break:break-word;
}
.msg.user{
  background:var(--cyan);
  color:#030712;
  align-self:flex-end;
  border-bottom-right-radius:2px;
  font-weight:500;
}
.msg.ai{
  background:rgba(255,255,255,0.06);
  color:#fff;
  align-self:flex-start;
  border-bottom-left-radius:2px;
  border:1px solid rgba(255,255,255,0.03);
}
.msg.ai pre, .msg.ai code{
  font-family:var(--font-mono);
  font-size:11px;
  background:rgba(0,0,0,0.2);
  padding:2px 4px;
  border-radius:3px;
  white-space:pre-wrap;
}
.assistant-input-area{
  padding:12px;
  border-top:1px solid rgba(255,255,255,0.06);
  display:flex;
  gap:8px;
  background:rgba(15,23,42,0.5);
}
.assistant-input-area input{
  flex:1;
  background:rgba(0,0,0,0.2);
  border:1px solid rgba(255,255,255,0.1);
  border-radius:8px;
  color:white;
  padding:10px 14px;
  font-family:var(--font);
  font-size:13.5px;
  outline:none;
  transition:border-color 0.2s;
}
.assistant-input-area input:focus{
  border-color:var(--cyan);
}
.assistant-input-area button{
  background:var(--cyan);
  border:none;
  color:#030712;
  font-weight:700;
  border-radius:8px;
  padding:0 16px;
  cursor:pointer;
  transition:all 0.2s;
}
.assistant-input-area button:hover{
  background:#22d3ee;
  transform:scale(1.02);
}
.assistant-input-area button:disabled{
  background:var(--dim);
  cursor:not-allowed;
}
</style>
</head>
<body>
<div class="header">
  <div>
    <h1><span class="logo-bolt">⚡</span> MaxPlus Relay</h1>
    <p class="subtitle">High-performance AI API Failover Proxy</p>
  </div>
  <div id="conn" class="connected">● LIVE</div>
</div>

<div class="grid">
  <div class="card"><div class="label">Requests</div><div class="value cyan" id="s-req">0</div></div>
  <div class="card"><div class="label">Success</div><div class="value green" id="s-ok">0</div></div>
  <div class="card"><div class="label">Failures</div><div class="value red" id="s-fail">0</div></div>
  <div class="card"><div class="label">Avg Latency</div><div class="value" id="s-lat">-</div></div>
  <div class="card"><div class="label">Uptime</div><div class="value" id="s-up">-</div></div>
</div>

<div class="card chart-card" style="margin-bottom: 28px;">
  <div class="label" style="margin-bottom: 12px; display: flex; justify-content: space-between; align-items: center;">
    <span>⚡ Live Performance Monitor</span>
    <span style="color: var(--cyan); text-transform: none; font-size: 10px; font-family: var(--font-mono);">Rolling 30 Requests</span>
  </div>
  <div style="position: relative; height: 180px; width: 100%;">
    <canvas id="metrics-chart" style="width: 100%; height: 100%; display: block;"></canvas>
  </div>
</div>

<div class="endpoints">
  <h2>Relay Endpoints</h2>
  <div class="ep-grid" id="ep-list"></div>
</div>

<div class="logs">
  <div class="logs-header">
    <h2>Real-time Traffic logs</h2>
    <span class="live">● STREAMING</span>
  </div>
  <div id="log-container"></div>
</div>

<!-- 💬 ASSISTANT BUTTON & WINDOW -->
<button id="assistant-toggle" title="Open AI Assistant">
  <svg viewBox="0 0 24 24">
    <path d="M20 2H4c-1.1 0-1.99.9-1.99 2L2 22l4-4h14c1.1 0 2-.9 2-2V4c0-1.1-.9-2-2-2zM6 9h12v2H6V9zm8 5H6v-2h8v2zm4-6H6V6h12v2z"/>
  </svg>
</button>

<div id="assistant-box">
  <div class="assistant-header">
    <div class="assistant-title"><div class="dot"></div> Chat Assistant</div>
    <select id="assistant-model">
      <option value="claude-opus-4-7">Claude (AWS/Main)</option>
      <option value="gemini-2.5-pro">Gemini Pro</option>
      <option value="gemini-2.5-flash">Gemini Flash</option>
    </select>
  </div>
  <div class="assistant-messages" id="assistant-msgs">
    <div class="msg ai">สวัสดีครับ! ผมคือผู้ช่วย AI ของคุณ ยินดีต้อนรับสู่แดชบอร์ด MaxPlus Relay ครับ 🤖<br><br>คุณสามารถสลับเลือกโมเดลด้านบนเพื่อแชททดสอบส่งข้อมูลผ่านพอร์ต Relay ได้จากที่นี่ทันทีครับ!</div>
  </div>
  <div class="assistant-input-area">
    <input type="text" id="assistant-input" placeholder="พิมพ์ข้อความคุยกับ AI..." autocomplete="off">
    <button id="assistant-send">ส่ง</button>
  </div>
</div>

<script>
const logC=document.getElementById('log-container');
const MAX_LOGS=500;
const TYPE={0:'REQ',1:'OK',2:'FAIL',3:'FALL',4:'SKIP',5:'HEALTH'};

const maxDataPoints = 30;
const requestHistory = [];

function fmtTime(t){return new Date(t).toLocaleTimeString('en',{hour12:false})}
function fmtLat(ms){return ms<1000?ms+'ms':(ms/1000).toFixed(2)+'s'}
function fmtUp(s){
  const h=Math.floor(s/3600),m=Math.floor(s%3600/60);
  return h>0?h+'h '+m+'m':m+'m '+s%60+'s';
}

function drawChart() {
  const canvas = document.getElementById('metrics-chart');
  if(!canvas) return;
  const ctx = canvas.getContext('2d');
  
  const dpr = window.devicePixelRatio || 1;
  const rect = canvas.getBoundingClientRect();
  canvas.width = rect.width * dpr;
  canvas.height = rect.height * dpr;
  ctx.scale(dpr, dpr);
  
  const width = rect.width;
  const height = rect.height;
  
  ctx.clearRect(0, 0, width, height);
  
  if(requestHistory.length === 0) {
    ctx.fillStyle = 'rgba(255, 255, 255, 0.15)';
    ctx.font = '12px var(--font)';
    ctx.textAlign = 'center';
    ctx.fillText('Waiting for traffic to plot latency...', width / 2, height / 2);
    return;
  }
  
  let maxLat = Math.max(...requestHistory.map(d => d.latency));
  if(maxLat < 500) maxLat = 500;
  
  const paddingLeft = 45;
  const paddingRight = 15;
  const paddingTop = 15;
  const paddingBottom = 20;
  
  const chartWidth = width - paddingLeft - paddingRight;
  const chartHeight = height - paddingTop - paddingBottom;
  
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.05)';
  ctx.lineWidth = 1;
  for(let i = 0; i <= 3; i++) {
    const y = paddingTop + (chartHeight * i / 3);
    ctx.beginPath();
    ctx.moveTo(paddingLeft, y);
    ctx.lineTo(width - paddingRight, y);
    ctx.stroke();
    
    ctx.fillStyle = 'var(--dim)';
    ctx.font = '10px var(--font-mono)';
    ctx.textAlign = 'right';
    const val = Math.round(maxLat - (maxLat * i / 3));
    ctx.fillText(val + ' ms', paddingLeft - 8, y + 4);
  }
  
  ctx.strokeStyle = 'rgba(255, 255, 255, 0.1)';
  ctx.beginPath();
  ctx.moveTo(paddingLeft, height - paddingBottom);
  ctx.lineTo(width - paddingRight, height - paddingBottom);
  ctx.stroke();
  
  const points = [];
  const barWidth = Math.max(2, (chartWidth / maxDataPoints) - 4);
  
  for(let i = 0; i < requestHistory.length; i++) {
    const d = requestHistory[i];
    const x = paddingLeft + (chartWidth * i / (maxDataPoints - 1));
    const y = height - paddingBottom - (chartHeight * d.latency / maxLat);
    points.push({x, y, success: d.success});
    
    ctx.fillStyle = d.success ? 'rgba(16, 185, 129, 0.15)' : 'rgba(239, 68, 68, 0.25)';
    ctx.fillRect(x - barWidth/2, y, barWidth, height - paddingBottom - y);
  }
  
  if(points.length > 1) {
    ctx.beginPath();
    ctx.moveTo(points[0].x, points[0].y);
    for(let i = 1; i < points.length; i++) {
      const xc = (points[i].x + points[i-1].x) / 2;
      const yc = (points[i].y + points[i-1].y) / 2;
      ctx.quadraticCurveTo(points[i-1].x, points[i-1].y, xc, yc);
    }
    ctx.strokeStyle = 'var(--cyan)';
    ctx.lineWidth = 2.5;
    ctx.shadowColor = 'var(--cyan)';
    ctx.shadowBlur = 10;
    ctx.stroke();
    ctx.shadowBlur = 0;
  }
  
  points.forEach(p => {
    ctx.beginPath();
    ctx.arc(p.x, p.y, 4, 0, 2 * Math.PI);
    ctx.fillStyle = p.success ? 'var(--green)' : 'var(--red)';
    ctx.strokeStyle = 'rgba(255, 255, 255, 0.8)';
    ctx.lineWidth = 1;
    ctx.fill();
    ctx.stroke();
  });
}
 
window.addEventListener('resize', drawChart);
 
function addLog(e){
  if(e.type === 1 || e.type === 2) {
    const isSuccess = e.type === 1;
    const latency = e.latency_ms || 0;
    requestHistory.push({
      time: new Date(e.time),
      latency: latency,
      success: isSuccess
    });
    if(requestHistory.length > maxDataPoints) {
      requestHistory.shift();
    }
    setTimeout(drawChart, 10);
  }

  const d=document.createElement('div');
  d.className='log-entry';
  const tag=TYPE[e.type]||'?';
  let parts='<span class="time">'+fmtTime(e.time)+'</span>';
  parts+='<span class="tag '+tag+'">'+tag+'</span>';
  parts+='<span class="rid">['+esc((e.request_id||'').slice(0,6))+']</span>';
  
  if(e.type===0){
    parts+='<span class="model">'+esc(e.model||'')+'</span>';
    if(e.streaming)parts+='<span class="detail">(streaming)</span>';
  }else if(e.type===1){
    parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>';
    parts+='<span class="status-ok">'+esc(e.status||'')+'</span>';
    if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>';
    if(e.streaming)parts+='<span class="detail">(streamed)</span>';
  }else if(e.type===2){
    parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>';
    if(e.status)parts+='<span class="status-err">'+esc(e.status)+'</span>';
    if(e.message)parts+='<span class="detail">'+esc(e.message.slice(0,80))+'</span>';
    if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>';
  }else if(e.type===3){
    parts+='<span class="model">'+esc(e.message||'')+'</span>';
  }else if(e.type===4){
    parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>';
    parts+='<span class="detail">'+esc(e.message||'')+'</span>';
  }
  d.innerHTML=parts;
  logC.appendChild(d);
  while(logC.children.length>MAX_LOGS)logC.removeChild(logC.firstChild);
  logC.scrollTop=logC.scrollHeight;
}

function esc(s){const d=document.createElement('span');d.textContent=s;return d.innerHTML}

function connectSSE(){
  const es=new EventSource('/ui/events');
  const conn=document.getElementById('conn');
  es.onopen=()=>{conn.className='connected';conn.textContent='● LIVE'};
  es.onerror=()=>{conn.className='disconnected';conn.textContent='● DISCONNECTED';
    es.close();setTimeout(connectSSE,2000)};
  es.onmessage=(ev)=>{try{addLog(JSON.parse(ev.data))}catch(e){}};
}

function pollStats(){
  fetch('/ui/stats').then(r=>r.json()).then(s=>{
    document.getElementById('s-req').textContent=s.total_requests;
    document.getElementById('s-ok').textContent=s.total_success;
    document.getElementById('s-fail').textContent=s.total_failures;
    document.getElementById('s-lat').textContent=s.avg_latency_ms?fmtLat(s.avg_latency_ms):'-';
    document.getElementById('s-up').textContent=fmtUp(s.uptime_seconds);
  }).catch(()=>{});
}

function pollHealth(){
  fetch('/ui/health').then(r=>r.json()).then(eps=>{
    const c=document.getElementById('ep-list');
    c.innerHTML=eps.map(e=>
      '<div class="ep"><div><div class="name">'+esc(e.id)+'</div>'+
      '<div class="meta">'+(e.latency_ms>0?e.latency_ms+' ms':'--')+' · '+esc(e.circuit)+'</div></div>'+
      '<div class="status '+esc(e.status)+'">'+esc(e.status)+'</div></div>'
    ).join('');
  }).catch(()=>{});
}

connectSSE();
pollStats();pollHealth();
setInterval(pollStats,3000);
setInterval(pollHealth,5000);

setTimeout(drawChart, 200);

/* ──────────────────────────────────────────────
   ASSISTANT FUNCTIONALITY
   ────────────────────────────────────────────── */
const apiKey = "{{API_KEY}}";
const assistantToggle = document.getElementById('assistant-toggle');
const assistantBox = document.getElementById('assistant-box');
const assistantMsgs = document.getElementById('assistant-msgs');
const assistantInput = document.getElementById('assistant-input');
const assistantSend = document.getElementById('assistant-send');
const assistantModel = document.getElementById('assistant-model');

// Toggle chat box visibility
assistantToggle.onclick = () => {
  assistantBox.classList.toggle('open');
  if(assistantBox.classList.contains('open')){
    assistantInput.focus();
  }
};

let history = [];

async function sendMessage() {
  const text = assistantInput.value.trim();
  if(!text) return;
  
  // Add user message
  const userMsgDiv = document.createElement('div');
  userMsgDiv.className = 'msg user';
  userMsgDiv.textContent = text;
  assistantMsgs.appendChild(userMsgDiv);
  
  assistantInput.value = '';
  assistantMsgs.scrollTop = assistantMsgs.scrollHeight;
  
  // Disable inputs while typing
  assistantInput.disabled = true;
  assistantSend.disabled = true;
  
  // Create AI message container (placeholder for streaming)
  const aiMsgDiv = document.createElement('div');
  aiMsgDiv.className = 'msg ai';
  aiMsgDiv.textContent = 'กำลังพิมพ์...';
  assistantMsgs.appendChild(aiMsgDiv);
  assistantMsgs.scrollTop = assistantMsgs.scrollHeight;
  
  history.push({role: 'user', content: text});
  
  const selectedModel = assistantModel.value;
  const isAnthropic = selectedModel.includes('claude');
  const endpointUrl = isAnthropic ? '/v1/messages' : '/v1/chat/completions';
  
  const headers = { 'Content-Type': 'application/json' };
  if(isAnthropic) {
    headers['x-api-key'] = apiKey;
    headers['anthropic-version'] = '2023-06-01';
  } else {
    headers['Authorization'] = 'Bearer ' + apiKey;
  }
  
  try {
    const response = await fetch(endpointUrl, {
      method: 'POST',
      headers: headers,
      body: JSON.stringify({
        model: selectedModel,
        max_tokens: 1024,
        messages: history,
        stream: true
      })
    });
    
    if(!response.ok) {
      const errText = await response.text();
      throw new Error(errText || 'API error');
    }
    
    aiMsgDiv.textContent = ''; // Clear typing placeholder
    let fullResponse = '';
    
    const reader = response.body.getReader();
    const decoder = new TextDecoder('utf-8');
    let buffer = '';
    
    while(true) {
      const {done, value} = await reader.read();
      if(done) break;
      
      buffer += decoder.decode(value, {stream: true});
      const lines = buffer.split('\n');
      buffer = lines.pop(); // Keep last incomplete line in buffer
      
      for(const line of lines) {
        if(line.startsWith('data: ')) {
          const dataStr = line.slice(6).trim();
          if(dataStr === '[DONE]') continue;
          
          try {
            const dataObj = JSON.parse(dataStr);
            // Parse Anthropic format
            if(dataObj.type === 'content_block_delta' && dataObj.delta && dataObj.delta.text) {
              fullResponse += dataObj.delta.text;
            } 
            // Parse OpenAI / Gemini format
            else if(dataObj.choices && dataObj.choices[0] && dataObj.choices[0].delta && dataObj.choices[0].delta.content) {
              fullResponse += dataObj.choices[0].delta.content;
            }
            
            aiMsgDiv.textContent = fullResponse;
            assistantMsgs.scrollTop = assistantMsgs.scrollHeight;
          } catch(e) {
            // Ignore incomplete JSON chunks
          }
        }
      }
    }
    
    // Final save to history
    history.push({role: 'assistant', content: fullResponse});
    
  } catch(err) {
    console.error(err);
    aiMsgDiv.textContent = '❌ เกิดข้อผิดพลาด: ' + err.message;
    aiMsgDiv.style.color = 'var(--red)';
  } finally {
    assistantInput.disabled = false;
    assistantSend.disabled = false;
    assistantInput.focus();
  }
}

assistantSend.onclick = sendMessage;
assistantInput.onkeydown = (e) => {
  if(e.key === 'Enter') {
    sendMessage();
  }
};
</script>
</body>
</html>`
