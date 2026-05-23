package webui

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>MaxPlus Relay</title>
<style>
*{margin:0;padding:0;box-sizing:border-box}
:root{--bg:#0a0e17;--surface:#111827;--border:#1e293b;--text:#e2e8f0;--dim:#64748b;
--green:#22c55e;--red:#ef4444;--yellow:#eab308;--cyan:#06b6d4;--blue:#3b82f6;--magenta:#a855f7;
--font:'SF Mono',Consolas,'Liberation Mono',monospace}
body{background:var(--bg);color:var(--text);font:13px/1.5 var(--font);padding:16px}
h1{font-size:18px;color:var(--cyan);margin-bottom:4px}
.subtitle{color:var(--dim);font-size:11px;margin-bottom:16px}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:12px;margin-bottom:16px}
.card{background:var(--surface);border:1px solid var(--border);border-radius:8px;padding:14px}
.card .label{font-size:10px;text-transform:uppercase;color:var(--dim);letter-spacing:1px}
.card .value{font-size:26px;font-weight:700;margin-top:2px}
.card .value.green{color:var(--green)}.card .value.red{color:var(--red)}.card .value.cyan{color:var(--cyan)}
.endpoints{margin-bottom:16px}
.endpoints h2{font-size:13px;color:var(--dim);margin-bottom:8px;text-transform:uppercase;letter-spacing:1px}
.ep-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:8px}
.ep{background:var(--surface);border:1px solid var(--border);border-radius:6px;padding:10px 14px;display:flex;justify-content:space-between;align-items:center}
.ep .name{font-weight:600;color:var(--blue)}
.ep .status{font-size:11px;padding:2px 8px;border-radius:10px;font-weight:600}
.ep .status.HEALTHY{background:#052e16;color:var(--green)}
.ep .status.DEGRADED{background:#422006;color:var(--yellow)}
.ep .status.DOWN{background:#450a0a;color:var(--red)}
.ep .meta{color:var(--dim);font-size:11px}
.logs{background:var(--surface);border:1px solid var(--border);border-radius:8px;overflow:hidden}
.logs-header{padding:10px 14px;border-bottom:1px solid var(--border);display:flex;justify-content:space-between;align-items:center}
.logs-header h2{font-size:13px;color:var(--dim);text-transform:uppercase;letter-spacing:1px}
.logs-header .live{color:var(--green);font-size:11px;animation:pulse 2s infinite}
@keyframes pulse{0%,100%{opacity:1}50%{opacity:.4}}
#log-container{height:420px;overflow-y:auto;padding:4px 0;scroll-behavior:smooth}
.log-entry{padding:3px 14px;font-size:12px;border-bottom:1px solid #0d1117;display:flex;gap:8px;align-items:baseline}
.log-entry:hover{background:#1a1f2e}
.log-entry .time{color:var(--dim);min-width:60px}
.log-entry .tag{min-width:40px;font-weight:700;text-align:center}
.log-entry .tag.REQ{color:var(--cyan)}.log-entry .tag.TRY{color:var(--dim)}
.log-entry .tag.OK{color:var(--green)}.log-entry .tag.FAIL{color:var(--red)}
.log-entry .tag.FALL{color:var(--yellow)}.log-entry .tag.SKIP{color:var(--dim)}
.log-entry .rid{color:var(--dim);min-width:50px}
.log-entry .model{color:var(--magenta);font-weight:600}
.log-entry .ep-name{color:var(--blue)}
.log-entry .detail{color:var(--dim)}
.log-entry .latency{color:var(--yellow)}
.log-entry .status-ok{color:var(--green);font-weight:700}
.log-entry .status-err{color:var(--red);font-weight:700}
.connected{position:fixed;top:8px;right:16px;font-size:11px;color:var(--green)}
.disconnected{position:fixed;top:8px;right:16px;font-size:11px;color:var(--red)}
</style>
</head>
<body>
<h1>⚡ MaxPlus Relay</h1>
<p class="subtitle">Real-time streaming dashboard</p>
<div id="conn" class="connected">● LIVE</div>

<div class="grid">
 <div class="card"><div class="label">Requests</div><div class="value cyan" id="s-req">0</div></div>
 <div class="card"><div class="label">Success</div><div class="value green" id="s-ok">0</div></div>
 <div class="card"><div class="label">Failures</div><div class="value red" id="s-fail">0</div></div>
 <div class="card"><div class="label">Avg Latency</div><div class="value" id="s-lat">-</div></div>
 <div class="card"><div class="label">Uptime</div><div class="value" id="s-up">-</div></div>
</div>

<div class="endpoints">
 <h2>Endpoints</h2>
 <div class="ep-grid" id="ep-list"></div>
</div>

<div class="logs">
 <div class="logs-header">
  <h2>Live Logs</h2>
  <span class="live">● STREAMING</span>
 </div>
 <div id="log-container"></div>
</div>

<script>
const logC=document.getElementById('log-container');
const MAX_LOGS=500;
const TYPE={0:'REQ',1:'OK',2:'FAIL',3:'FALL',4:'SKIP',5:'HEALTH'};

function fmtTime(t){return new Date(t).toLocaleTimeString('en',{hour12:false})}
function fmtLat(ms){return ms<1000?ms+'ms':(ms/1000).toFixed(1)+'s'}
function fmtUp(s){const h=Math.floor(s/3600),m=Math.floor(s%3600/60);return h>0?h+'h '+m+'m':m+'m '+s%60+'s'}

function addLog(e){
 const d=document.createElement('div');
 d.className='log-entry';
 const tag=TYPE[e.type]||'?';
 let parts='<span class="time">'+fmtTime(e.time)+'</span>';
 parts+='<span class="tag '+tag+'">'+tag+'</span>';
 parts+='<span class="rid">'+((e.request_id||'').slice(0,6))+'</span>';

 if(e.type===0){
  parts+='<span class="model">'+e.model+'</span>';
  if(e.streaming)parts+='<span class="detail">stream</span>';
 }else if(e.type===1){
  parts+='<span class="ep-name">'+e.endpoint+'</span>';
  parts+='<span class="status-ok">'+e.status+'</span>';
  if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>';
  if(e.streaming)parts+='<span class="detail">streamed</span>';
 }else if(e.type===2){
  parts+='<span class="ep-name">'+(e.endpoint||'')+'</span>';
  if(e.status)parts+='<span class="status-err">'+e.status+'</span>';
  if(e.message)parts+='<span class="detail">'+esc(e.message.slice(0,80))+'</span>';
  if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>';
 }else if(e.type===3){
  parts+='<span class="model">'+e.message+'</span>';
 }else if(e.type===4){
  parts+='<span class="ep-name">'+e.endpoint+'</span>';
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
   '<div class="meta">'+(e.latency_ms>0?e.latency_ms+'ms':'--')+' · '+e.circuit+'</div></div>'+
   '<div class="status '+e.status+'">'+e.status+'</div></div>'
  ).join('');
 }).catch(()=>{});
}

connectSSE();
pollStats();pollHealth();
setInterval(pollStats,3000);
setInterval(pollHealth,5000);
</script>
</body>
</html>`
