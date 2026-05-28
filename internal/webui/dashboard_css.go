package webui

const dashboardCSS = `*{margin:0;padding:0;box-sizing:border-box}
:root{
  --bg:#030712;
  --surface:rgba(10, 15, 30, 0.45);
  --border:rgba(255, 255, 255, 0.06);
  --border-hover:rgba(6, 182, 212, 0.35);
  --text:#f3f4f6;
  --dim:#9ca3af;
  --green:#10b981;
  --green-glow:rgba(16, 185, 129, 0.2);
  --red:#ef4444;
  --red-glow:rgba(239, 68, 68, 0.2);
  --yellow:#f59e0b;
  --yellow-glow:rgba(245, 158, 11, 0.2);
  --cyan:#06b6d4;
  --cyan-glow:rgba(6, 182, 212, 0.25);
  --blue:#3b82f6;
  --magenta:#d946ef;
  --font:'Outfit',sans-serif;
  --font-mono:'JetBrains Mono',monospace;
}
body{
  background: radial-gradient(circle at top right, rgba(6, 182, 212, 0.08) 0%, transparent 40%),
              radial-gradient(circle at top left, rgba(217, 70, 239, 0.05) 0%, transparent 35%),
              radial-gradient(circle at bottom center, rgba(59, 130, 246, 0.06) 0%, transparent 50%),
              #030712;
  color:var(--text);
  font-family:var(--font);
  font-size:14px;
  line-height:1.6;
  padding:32px 24px;
  min-height:100vh;
  padding-bottom:100px;
}
.header{
  display:flex;
  justify-content:space-between;
  align-items:center;
  margin-bottom:24px;
  border-bottom:1px solid var(--border);
  padding-bottom:16px;
}
h1{
  font-size:26px;
  font-weight:700;
  color:var(--text);
  display:flex;
  align-items:center;
  gap:10px;
  background:linear-gradient(135deg, #ffffff 30%, var(--cyan) 100%);
  -webkit-background-clip:text;
  -webkit-text-fill-color:transparent;
}
h1 span.logo-bolt{
  background:linear-gradient(135deg, #f59e0b, #ef4444);
  -webkit-background-clip:text;
  -webkit-text-fill-color:transparent;
  display: inline-block;
  animation: pulse-bolt 2.5s infinite;
}
@keyframes pulse-bolt{
  0%, 100%{ transform: scale(1); filter: drop-shadow(0 0 2px rgba(245,158,11,0.4)); }
  50%{ transform: scale(1.1); filter: drop-shadow(0 0 10px rgba(245,158,11,0.8)); }
}
.subtitle{color:var(--dim);font-size:13px;margin-top:4px;letter-spacing:0.5px}

/* ================= TABS SYSTEM ================= */
.tabs{
  display:flex;
  gap:12px;
  margin-bottom:28px;
  border-bottom:1px solid rgba(255, 255, 255, 0.05);
  padding-bottom:12px;
}
.tab-btn{
  background:rgba(255, 255, 255, 0.02);
  border:1px solid rgba(255, 255, 255, 0.05);
  border-radius:10px;
  color:var(--dim);
  padding:10px 18px;
  font-family:var(--font);
  font-size:13.5px;
  font-weight:600;
  cursor:pointer;
  display:flex;
  align-items:center;
  gap:8px;
  transition:all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}
.tab-btn:hover{
  color:#fff;
  background:rgba(255, 255, 255, 0.06);
  border-color:rgba(255,255,255,0.12);
}
.tab-btn.active{
  background:rgba(6, 182, 212, 0.08);
  border-color:var(--cyan);
  color:var(--cyan);
  box-shadow:0 0 16px 0 rgba(6, 182, 212, 0.15);
}
.tab-icon{
  font-size:16px;
}
.tab-content{
  display:none;
}
.tab-content.active{
  display:block;
  animation: fade-in 0.35s cubic-bezier(0.4, 0, 0.2, 1);
}
@keyframes fade-in{
  from{opacity:0; transform: translateY(10px);}
  to{opacity:1; transform: translateY(0);}
}

/* ================= GRID & CARDS ================= */
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));gap:20px;margin-bottom:32px}
.card{
  background:var(--surface);
  backdrop-filter:blur(24px);
  -webkit-backdrop-filter:blur(24px);
  border:1px solid var(--border);
  border-radius:16px;
  padding:22px;
  box-shadow:0 12px 40px 0 rgba(0,0,0,0.45);
  transition:all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}
.card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: linear-gradient(135deg, rgba(255,255,255,0.03) 0%, transparent 100%);
  pointer-events: none;
}
.card:hover{
  transform:translateY(-3px);
  border-color:var(--border-hover);
  box-shadow:0 16px 36px 0 rgba(6, 182, 212, 0.15);
}
.card .label{
  font-size:10.5px;
  font-weight:600;
  text-transform:uppercase;
  color:var(--dim);
  letter-spacing:1.8px;
}
.card .value{font-size:32px;font-weight:700;margin-top:8px;font-family:var(--font-mono)}
.card .value.cyan{color:var(--cyan);text-shadow:0 0 20px var(--cyan-glow)}
.card .value.green{color:var(--green);text-shadow:0 0 20px var(--green-glow)}
.card .value.red{color:var(--red);text-shadow:0 0 20px var(--red-glow)}
.endpoints{margin-bottom:32px}
.endpoints h2{font-size:13px;font-weight:600;color:var(--dim);margin-bottom:16px;text-transform:uppercase;letter-spacing:1.8px}
.ep-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(300px,1fr));gap:16px}
.ep{
  background:var(--surface);
  backdrop-filter:blur(24px);
  -webkit-backdrop-filter:blur(24px);
  border:1px solid var(--border);
  border-radius:14px;
  padding:16px 20px;
  display:flex;
  justify-content:space-between;
  align-items:center;
  box-shadow:0 8px 30px 0 rgba(0,0,0,0.3);
  transition:all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.ep:hover{
  transform: translateY(-2px);
  border-color:var(--border-hover);
  box-shadow:0 12px 30px 0 rgba(6, 182, 212, 0.15);
}
.ep .name{font-weight:600;font-size:16px;color:#fff;letter-spacing:0.5px}
.ep .status{
  font-size:10px;
  padding:5px 14px;
  border-radius:20px;
  font-weight:700;
  letter-spacing:0.8px;
  text-transform:uppercase;
}
.ep .status.HEALTHY{
  background:rgba(16,185,129,0.08);
  color:var(--green);
  border:1px solid rgba(16,185,129,0.25);
  box-shadow:0 0 12px rgba(16,185,129,0.1);
}
.ep .status.DEGRADED{
  background:rgba(245,158,11,0.08);
  color:var(--yellow);
  border:1px solid rgba(245,158,11,0.25);
  box-shadow:0 0 12px rgba(245,158,11,0.1);
}
.ep .status.DOWN{
  background:rgba(239,68,68,0.08);
  color:var(--red);
  border:1px solid rgba(239,68,68,0.25);
  box-shadow:0 0 12px rgba(239,68,68,0.1);
}
.ep .meta{color:var(--dim);font-size:12px;margin-top:6px;font-family:var(--font-mono);opacity:0.85}

/* ================= TRAFFIC LOGS ================= */
.logs{
  background:var(--surface);
  backdrop-filter:blur(24px);
  -webkit-backdrop-filter:blur(24px);
  border:1px solid var(--border);
  border-radius:16px;
  overflow:hidden;
  box-shadow:0 16px 40px 0 rgba(0,0,0,0.45);
}
.break-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(180px,1fr));gap:14px}
.break-item{
  background:rgba(255,255,255,0.02);
  border:1px solid rgba(255,255,255,0.04);
  border-radius:12px;
  padding:14px 16px;
  display:flex;
  justify-content:space-between;
  align-items:center;
  font-family:var(--font-mono);
  font-size:12px;
  transition: all 0.2s;
}
.break-item:hover{
  background:rgba(255,255,255,0.04);
  border-color:rgba(255,255,255,0.08);
}
.break-item span{color:var(--dim);text-transform:capitalize}
.break-item strong{color:#fff;font-size:15px}
.logs-header{
  padding:18px 22px;
  border-bottom:1px solid var(--border);
  display:flex;
  justify-content:space-between;
  align-items:center;
  background:rgba(15,23,42,0.4);
}
.logs-header h2{font-size:13px;font-weight:600;color:var(--dim);text-transform:uppercase;letter-spacing:1.8px}
.logs-header .live{
  color:var(--green);
  font-size:12px;
  font-weight:600;
  display:flex;
  align-items:center;
  gap:6px;
  animation:pulse 2s infinite;
}
@keyframes pulse{0%,100%{opacity:1}50%{opacity:.3}}
#log-container{
  height:480px;
  overflow-y:auto;
  padding:12px 0;
  scroll-behavior:smooth;
  font-family:var(--font-mono);
}
#log-container::-webkit-scrollbar{width:8px}
#log-container::-webkit-scrollbar-track{background:transparent}
#log-container::-webkit-scrollbar-thumb{background:rgba(255,255,255,0.08);border-radius:4px}
#log-container::-webkit-scrollbar-thumb:hover{background:rgba(255,255,255,0.18)}
.log-entry{
  padding:8px 22px;
  font-size:12.5px;
  border-bottom:1px solid rgba(255,255,255,0.02);
  display:flex;
  gap:14px;
  align-items:baseline;
  transition:background 0.2s ease;
}
.log-entry:hover{background:rgba(255,255,255,0.03)}
.log-entry .time{color:var(--dim);min-width:70px}
.log-entry .tag{
  min-width:58px;
  font-weight:700;
  text-align:center;
  border-radius:4px;
  font-size:9.5px;
  padding:2px 6px;
  text-transform:uppercase;
  letter-spacing:0.5px;
}
.log-entry .tag.REQ{background:rgba(6,182,212,0.12);color:var(--cyan);border:1px solid rgba(6,182,212,0.2)}
.log-entry .tag.TRY{background:rgba(156,163,175,0.12);color:var(--dim);border:1px solid rgba(156,163,175,0.2)}
.log-entry .tag.OK{background:rgba(16,185,129,0.12);color:var(--green);border:1px solid rgba(16,185,129,0.2)}
.log-entry .tag.FAIL{background:rgba(239,68,68,0.12);color:var(--red);border:1px solid rgba(239,68,68,0.2)}
.log-entry .tag.FALL{background:rgba(245,158,11,0.12);color:var(--yellow);border:1px solid rgba(245,158,11,0.2)}
.log-entry .tag.SKIP{background:rgba(156,163,175,0.08);color:var(--dim);border:1px solid rgba(156,163,175,0.12)}
.log-entry .rid{color:var(--dim);opacity:0.7;min-width:60px}
.log-entry .model{color:var(--magenta);font-weight:600}
.log-entry .ep-name{color:var(--blue);font-weight:500}
.log-entry .detail{color:var(--dim);opacity:0.85}
.log-entry .latency{color:var(--yellow);font-weight:600}
.log-entry .status-ok{color:var(--green);font-weight:700}
.log-entry .status-err{color:var(--red);font-weight:700}
.connected,.disconnected{
  display:inline-flex;
  align-items:center;
  gap:8px;
  font-size:11.5px;
  padding:5px 14px;
  border-radius:20px;
  border:1px solid transparent;
  font-weight:600;
  letter-spacing:0.5px;
}
.connected{color:var(--green);background:rgba(16,185,129,0.08);border-color:rgba(16,185,129,0.25)}
.disconnected{color:var(--red);background:rgba(239,68,68,0.08);border-color:rgba(239,68,68,0.25)}

/* ================= DOCUMENTATION & UPGRADES ================= */
.docs-container{
  max-width:1100px;
  margin:0 auto;
  display:flex;
  flex-direction:column;
  gap:32px;
}
.docs-section{
  background:rgba(255, 255, 255, 0.01);
  border:1px solid rgba(255, 255, 255, 0.03);
  border-radius:20px;
  padding:28px;
  box-shadow:0 8px 30px rgba(0,0,0,0.2);
}
.docs-sec-header{
  display:flex;
  align-items:center;
  gap:12px;
  margin-bottom:12px;
  border-bottom:1px solid rgba(255, 255, 255, 0.04);
  padding-bottom:12px;
}
.docs-sec-header h2{
  font-size:18px;
  font-weight:600;
  color:#fff;
}
.sec-icon{
  font-size:22px;
  color:var(--cyan);
}
.docs-desc{
  color:var(--dim);
  font-size:14px;
  margin-bottom:20px;
}

/* Diagnostics Panel */
.diagnostics-grid{
  display:grid;
  grid-template-columns:repeat(auto-fit, minmax(200px, 1fr));
  gap:16px;
}
.diag-card{
  background:rgba(0,0,0,0.2);
  border:1px solid rgba(255,255,255,0.04);
  border-radius:12px;
  padding:16px;
  display:flex;
  flex-direction:column;
  gap:8px;
}
.diag-label{
  font-size:10.5px;
  font-weight:600;
  text-transform:uppercase;
  color:var(--dim);
  letter-spacing:1px;
}
.diag-value{
  font-family:var(--font-mono);
  font-size:13.5px;
  font-weight:600;
  word-break:break-all;
}
.diag-value.active{
  color:var(--green);
  text-shadow:0 0 10px var(--green-glow);
}
.diag-value.inactive{
  color:var(--red);
  text-shadow:0 0 10px var(--red-glow);
}

/* Env Controller */
.control-actions{
  display:flex;
  flex-wrap:wrap;
  gap:14px;
  margin-bottom:12px;
}
.action-trigger-btn{
  flex:1;
  min-width:240px;
  background:rgba(255, 255, 255, 0.02);
  border:1px solid rgba(255, 255, 255, 0.08);
  color:var(--text);
  border-radius:12px;
  padding:14px 20px;
  font-family:var(--font);
  font-size:13px;
  font-weight:600;
  cursor:pointer;
  display:flex;
  align-items:center;
  justify-content:center;
  gap:8px;
  transition:all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}
.action-trigger-btn .btn-icon{
  font-size:16px;
}
.action-trigger-btn.on-btn:hover{
  background:rgba(16, 185, 129, 0.1);
  border-color:var(--green);
  color:var(--green);
  box-shadow:0 6px 20px 0 var(--green-glow);
}
.action-trigger-btn.off-btn:hover{
  background:rgba(245, 158, 11, 0.1);
  border-color:var(--yellow);
  color:var(--yellow);
  box-shadow:0 6px 20px 0 var(--yellow-glow);
}
.action-trigger-btn.reset-btn:hover{
  background:rgba(239, 68, 68, 0.1);
  border-color:var(--red);
  color:var(--red);
  box-shadow:0 6px 20px 0 var(--red-glow);
}
.action-trigger-btn:active{
  transform:scale(0.98);
}
.control-status{
  font-family:var(--font-mono);
  font-size:12px;
  color:var(--dim);
  padding:8px 12px;
  background:rgba(0,0,0,0.25);
  border-radius:8px;
  display:none;
}
.control-status.visible{
  display:block;
  animation:fade-in 0.2s;
}

/* Config Builder Form Layout */
.builder-layout{
  display:flex;
  gap:24px;
  flex-wrap:wrap;
}
.builder-form{
  flex:1;
  min-width:300px;
  display:flex;
  flex-direction:column;
  gap:16px;
  background:rgba(0,0,0,0.15);
  border:1px solid rgba(255,255,255,0.04);
  border-radius:16px;
  padding:20px;
}
.builder-preview{
  flex:1.2;
  min-width:320px;
  display:flex;
  flex-direction:column;
  background:rgba(0, 0, 0, 0.25);
  border:1px solid rgba(255,255,255,0.06);
  border-radius:16px;
  overflow:hidden;
}
.builder-preview pre{
  margin:0;
  border:none;
  background:transparent;
  flex:1;
  border-radius:0;
}
.form-group{
  display:flex;
  flex-direction:column;
  gap:6px;
}
.form-group label{
  font-size:11px;
  font-weight:600;
  color:var(--dim);
  text-transform:uppercase;
  letter-spacing:1px;
}
.form-group input, .form-group select{
  background:rgba(0,0,0,0.35);
  border:1px solid rgba(255,255,255,0.1);
  border-radius:8px;
  color:white;
  padding:10px 14px;
  font-family:var(--font);
  font-size:13.5px;
  outline:none;
  transition:all 0.2s;
}
.form-group input:focus, .form-group select:focus{
  border-color:var(--cyan);
  background:rgba(0,0,0,0.5);
  box-shadow:0 0 10px 0 var(--cyan-glow);
}
.form-row{
  display:flex;
  gap:16px;
}
.form-row .form-group{
  flex:1;
}
.save-apply-btn{
  background:linear-gradient(135deg, var(--magenta), #8b5cf6);
  border:none;
  color:#fff;
  font-weight:700;
  border-radius:8px;
  padding:6px 14px;
  cursor:pointer;
  display:inline-flex;
  align-items:center;
  gap:6px;
  font-family:var(--font);
  font-size:11.5px;
  box-shadow:0 4px 15px rgba(217, 70, 239, 0.2);
  transition:all 0.2s;
}
.save-apply-btn:hover{
  background:linear-gradient(135deg, #ec4899, #a78bfa);
  transform:scale(1.02);
  box-shadow:0 6px 20px rgba(217, 70, 239, 0.35);
}
.save-apply-btn:active{
  transform:scale(0.96);
}

/* Code Snippets */
.cfg-card{
  background:rgba(0, 0, 0, 0.25);
  border:1px solid rgba(255,255,255,0.06);
  border-radius:14px;
  overflow:hidden;
  margin-bottom:16px;
}
.cfg-head{
  background:rgba(255,255,255,0.02);
  border-bottom:1px solid rgba(255,255,255,0.05);
  padding:12px 18px;
  display:flex;
  justify-content:space-between;
  align-items:center;
  font-weight:600;
  font-size:13.5px;
  color:#fff;
}
.cfg-body{
  padding:18px;
}
.box-icon{
  font-size:16px;
  vertical-align:middle;
  margin-right:6px;
  color:var(--cyan);
}
.box-sub{
  font-size:12.5px;
  color:var(--dim);
  margin-bottom:10px;
}
pre{
  background:rgba(0, 0, 0, 0.4);
  border:1px solid rgba(255,255,255,0.04);
  border-radius:10px;
  padding:14px 16px;
  overflow-x:auto;
}
code{
  font-family:var(--font-mono);
  font-size:12.5px;
  color:#e2e8f0;
}
.code-preview{
  font-family:var(--font-mono);
  font-size:15px;
  color:var(--cyan);
  background:rgba(0, 0, 0, 0.35);
  border:1px dashed rgba(6, 182, 212, 0.3);
  padding:14px 18px;
  border-radius:10px;
  font-weight:600;
}
.copy-btn{
  background:rgba(255, 255, 255, 0.05);
  border:1px solid rgba(255, 255, 255, 0.08);
  border-radius:6px;
  color:var(--dim);
  padding:4px 10px;
  font-family:var(--font);
  font-size:11.5px;
  font-weight:600;
  cursor:pointer;
  display:inline-flex;
  align-items:center;
  gap:4px;
  transition:all 0.15s ease;
}
.copy-btn:hover{
  background:var(--cyan);
  border-color:var(--cyan);
  color:#030712;
}
.copy-btn:active{
  transform:scale(0.95);
}
.doc-cfg-card{
  box-shadow:none !important;
  background:rgba(0,0,0,0.15) !important;
}
.doc-cfg-card:hover{
  transform:none !important;
  border-color:rgba(255,255,255,0.08) !important;
  box-shadow:none !important;
}

/* Troubleshoot Action Box */
.action-box{
  display:flex;
  flex-direction:column;
  gap:16px;
}
.action-item{
  background:rgba(255, 255, 255, 0.01);
  border-left:3px solid var(--cyan);
  padding-left:16px;
}
.action-label{
  font-weight:600;
  font-size:13.5px;
  color:#fff;
  margin-bottom:8px;
}
.code-box{
  display:flex;
  justify-content:space-between;
  align-items:center;
  background:rgba(0,0,0,0.3);
  border:1px solid rgba(255,255,255,0.05);
  border-radius:8px;
  padding:8px 14px;
  gap:16px;
}
.code-box code{
  word-break:break-all;
  white-space:pre-wrap;
}

/* Flow steps grid */
.flow-steps-grid{
  display:grid;
  grid-template-columns:repeat(auto-fit, minmax(220px, 1fr));
  gap:20px;
  margin-top:20px;
}
.flow-step-card{
  background:rgba(0, 0, 0, 0.2);
  border:1px solid rgba(255, 255, 255, 0.04);
  border-radius:16px;
  padding:20px;
  position:relative;
}
.step-num{
  position:absolute;
  top:12px;
  right:16px;
  font-family:var(--font-mono);
  font-size:24px;
  font-weight:700;
  color:var(--cyan);
  opacity:0.18;
}
.flow-step-card h4{
  font-size:14.5px;
  font-weight:600;
  color:#fff;
  margin-bottom:8px;
  border-bottom:1px dashed rgba(255,255,255,0.08);
  padding-bottom:6px;
}
.flow-step-card p{
  font-size:12.5px;
  color:var(--dim);
  line-height:1.55;
}

/* ================= CHAT ASSISTANT ================= */
#assistant-toggle{
  position:fixed;
  right:32px;
  bottom:32px;
  width:64px;
  height:64px;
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
  transform:scale(1.08) rotate(5deg);
  box-shadow:0 12px 40px 0 rgba(6,182,212,0.55);
}
#assistant-toggle svg{width:28px;height:28px;fill:currentColor}
#assistant-box{
  position:fixed;
  right:32px;
  bottom:112px;
  width:400px;
  height:560px;
  background:rgba(10, 15, 30, 0.85);
  backdrop-filter:blur(30px);
  -webkit-backdrop-filter:blur(30px);
  border:1px solid rgba(255,255,255,0.08);
  border-radius:20px;
  box-shadow:0 24px 60px rgba(0,0,0,0.6);
  display:flex;
  flex-direction:column;
  z-index:998;
  overflow:hidden;
  transform:scale(0.85) translateY(20px);
  opacity:0;
  pointer-events:none;
  transition:all 0.3s cubic-bezier(0.175, 0.885, 0.32, 1.15);
}
#assistant-box.open{transform:scale(1) translateY(0);opacity:1;pointer-events:auto}
.assistant-header{
  padding:16px 20px;
  background:rgba(20, 30, 50, 0.6);
  border-bottom:1px solid rgba(255, 255, 255, 0.08);
  display:flex;
  justify-content:space-between;
  align-items:center;
}
.assistant-title{font-weight:600;font-size:15px;display:flex;align-items:center;gap:8px}
.assistant-title .dot{
  width:8px;
  height:8px;
  border-radius:50%;
  background:var(--green);
  box-shadow:0 0 10px var(--green);
  animation: pulse-dot 2s infinite;
}
@keyframes pulse-dot{0%,100%{opacity:1;transform:scale(1)}50%{opacity:.5;transform:scale(1.2)}}
.assistant-header select{
  background:rgba(0,0,0,0.45);
  border:1px solid rgba(255,255,255,0.12);
  color:white;
  padding:6px 12px;
  border-radius:8px;
  font-family:var(--font);
  font-size:12.5px;
  cursor:pointer;
  outline:none;
  transition: border-color 0.2s;
}
.assistant-header select:focus{border-color:var(--cyan)}
.assistant-messages{flex:1;padding:20px;overflow-y:auto;display:flex;flex-direction:column;gap:14px}
.assistant-messages::-webkit-scrollbar{width:6px}
.assistant-messages::-webkit-scrollbar-thumb{background:rgba(255,255,255,0.08);border-radius:10px}
.msg{
  max-width:85%;
  padding:12px 16px;
  border-radius:14px;
  font-size:13.5px;
  line-height:1.45;
  word-break:break-word;
}
.msg.user{
  background:linear-gradient(135deg, var(--cyan), var(--blue));
  color:#030712;
  align-self:flex-end;
  border-bottom-right-radius:2px;
  font-weight:500;
  box-shadow: 0 4px 15px rgba(6, 182, 212, 0.2);
}
.msg.ai{
  background:rgba(255,255,255,0.04);
  color:#fff;
  align-self:flex-start;
  border-bottom-left-radius:2px;
  border:1px solid rgba(255,255,255,0.03);
}
.msg.ai pre,.msg.ai code{font-family:var(--font-mono);font-size:11px;background:rgba(0,0,0,0.35);padding:3px 6px;border-radius:4px;white-space:pre-wrap}
.assistant-input-area{
  padding:14px;
  border-top:1px solid rgba(255,255,255,0.08);
  display:flex;
  gap:10px;
  background:rgba(10, 15, 30, 0.4);
}
.assistant-input-area input{
  flex:1;
  background:rgba(0,0,0,0.3);
  border:1px solid rgba(255,255,255,0.1);
  border-radius:10px;
  color:white;
  padding:12px 16px;
  font-family:var(--font);
  font-size:13.5px;
  outline:none;
  transition:all 0.2s;
}
.assistant-input-area input:focus{border-color:var(--cyan);background:rgba(0,0,0,0.45)}
.assistant-input-area button{
  background:linear-gradient(135deg, var(--cyan), var(--blue));
  border:none;
  color:#030712;
  font-weight:700;
  border-radius:10px;
  padding:0 20px;
  cursor:pointer;
  transition:all 0.2s;
  box-shadow: 0 4px 12px rgba(6,182,212,0.15);
}
.assistant-input-area button:hover{
  background:linear-gradient(135deg, #22d3ee, #60a5fa);
  transform:scale(1.02);
  box-shadow: 0 6px 18px rgba(6,182,212,0.3);
}
.assistant-input-area button:disabled{background:var(--dim);cursor:not-allowed;box-shadow:none}

/* Advanced Visual Config Builder Styles */
.cfg-sub-section {
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
  padding-bottom: 24px;
  margin-bottom: 24px;
}
.cfg-sub-section:last-child {
  border-bottom: none;
  padding-bottom: 0;
  margin-bottom: 0;
}
.cfg-sub-title {
  font-size: 14.5px;
  font-weight: 600;
  color: #fff;
  margin-bottom: 12px;
  display: flex;
  align-items: center;
  gap: 8px;
}
.sub-ic {
  font-size: 18px;
  color: var(--cyan);
}
.advanced-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-bottom: 14px;
}
.ep-card {
  background: rgba(0, 0, 0, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 15px rgba(0,0,0,0.25);
  transition: border-color 0.2s;
}
.ep-card:hover {
  border-color: rgba(6, 182, 212, 0.2);
}
.ep-card-head {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  background: rgba(255, 255, 255, 0.02);
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
}
.ep-card-num {
  color: var(--dim);
  font-size: 11px;
  font-weight: 700;
  opacity: 0.6;
}
.ep-card-name {
  flex: 1;
  background: transparent !important;
  border: none !important;
  font-weight: 600 !important;
  color: #fff !important;
  padding: 0 !important;
  font-size: 14px !important;
  box-shadow: none !important;
}
.ep-card-del, .mr-del, .ar-del {
  background: none;
  border: none;
  color: var(--dim);
  cursor: pointer;
  padding: 4px 6px;
  font-size: 16px;
  border-radius: 6px;
  transition: all 0.2s;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.ep-card-del:hover, .mr-del:hover, .ar-del:hover {
  color: var(--red);
  background: var(--red-glow);
}
.ep-card-body {
  padding: 14px 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.ep-field {
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.ep-field label {
  font-size: 10.5px;
  font-weight: 600;
  text-transform: uppercase;
  color: var(--dim);
  letter-spacing: 0.5px;
}
.ep-field-row {
  display: grid;
  grid-template-columns: 1fr 1fr 1fr;
  gap: 10px;
}
.add-row-btn {
  width: 100%;
  padding: 12px;
  background: rgba(255, 255, 255, 0.02);
  border: 1px dashed rgba(255, 255, 255, 0.1);
  color: var(--dim);
  border-radius: 10px;
  font-weight: 600;
  font-size: 12.5px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  transition: all 0.2s;
}
.add-row-btn:hover {
  background: rgba(6, 182, 212, 0.04);
  border-color: var(--cyan);
  color: var(--cyan);
}
.mr, .ar {
  background: rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.04);
  border-radius: 10px;
  padding: 10px 14px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.mr-name, .ar-name {
  font-family: var(--font-mono);
  font-weight: 600;
  color: #fff;
  font-size: 12.5px;
  min-width: 120px;
}
.mr-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  flex: 1;
}
.chip {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 20px;
  color: var(--dim);
  padding: 3px 12px;
  font-size: 11.5px;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.2s;
  user-select: none;
}
.chip:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
}
.chip.on {
  background: rgba(6, 182, 212, 0.08);
  border-color: var(--cyan);
  color: var(--cyan);
  box-shadow: 0 0 10px var(--cyan-glow);
}
.mr-fb, .ar input {
  background: rgba(0,0,0,0.3) !important;
  border: 1px solid rgba(255,255,255,0.08) !important;
  border-radius: 6px !important;
  padding: 4px 8px !important;
  color: #fff !important;
  font-family: var(--font-mono) !important;
  font-size: 11px !important;
  width: 140px !important;
  outline: none !important;
  transition: all 0.2s !important;
}
.mr-fb:focus, .ar input:focus {
  border-color: var(--cyan) !important;
  background: rgba(0,0,0,0.45) !important;
}
.add-row-form {
  display: flex;
  gap: 10px;
  margin-top: 10px;
  align-items: center;
}
.add-row-form input {
  flex: 1;
  background: rgba(0,0,0,0.3) !important;
  border: 1px solid rgba(255,255,255,0.08) !important;
  border-radius: 8px !important;
  padding: 8px 12px !important;
  color: white !important;
  font-family: var(--font) !important;
  font-size: 13px !important;
  outline: none !important;
  transition: all 0.2s !important;
}
.add-row-form input:focus {
  border-color: var(--cyan) !important;
  background: rgba(0,0,0,0.45) !important;
}
.ar {
  justify-content: flex-start;
}
.ar input {
  width: 100% !important;
  max-width: 200px !important;
  font-size: 12px !important;
  padding: 6px 10px !important;
}

/* Failover Hops Tracer Styles */
.trace-collapsible {
  background: rgba(10, 15, 30, 0.6);
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  flex-direction: column;
  max-height: 220px;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.trace-header {
  padding: 10px 18px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 12.5px;
  font-weight: 600;
  cursor: pointer;
  background: rgba(255, 255, 255, 0.01);
  user-select: none;
  transition: background 0.2s;
}
.trace-header:hover {
  background: rgba(255, 255, 255, 0.04);
}
.trace-header span {
  display: flex;
  align-items: center;
}
#trace-chevron {
  font-size: 14px;
  transition: transform 0.3s;
  color: var(--dim);
}
.trace-collapsible.collapsed .trace-body {
  display: none;
}
.trace-collapsible.collapsed #trace-chevron {
  transform: rotate(-90deg);
}
.trace-body {
  padding: 12px 18px;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 8px;
  max-height: 170px;
}
.trace-body::-webkit-scrollbar {
  width: 4px;
}
.trace-body::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.06);
  border-radius: 4px;
}
.trace-step {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  font-family: var(--font-mono);
  font-size: 11.5px;
  line-height: 1.5;
  padding-left: 10px;
  border-left: 2px solid rgba(255, 255, 255, 0.05);
  position: relative;
}
.trace-step::before {
  content: '';
  position: absolute;
  left: -5px;
  top: 5px;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.15);
}
.trace-step.step-req::before {
  background: var(--cyan);
  box-shadow: 0 0 6px var(--cyan);
}
.trace-step.step-ok::before {
  background: var(--green);
  box-shadow: 0 0 6px var(--green);
}
.trace-step.step-fail::before {
  background: var(--red);
  box-shadow: 0 0 6px var(--red);
}
.trace-step.step-fallback::before {
  background: var(--yellow);
  box-shadow: 0 0 6px var(--yellow);
}
.trace-step .t-time {
  color: var(--dim);
  font-size: 10.5px;
  min-width: 60px;
}
.trace-step .t-label {
  font-weight: 600;
}
.trace-step .t-label.req { color: var(--cyan); }
.trace-step .t-label.ok { color: var(--green); }
.trace-step .t-label.fail { color: var(--red); }
.trace-step .t-label.fallback { color: var(--yellow); }

/* Latency Benchmarker Micro-animations */
@keyframes flash-green {
  0% { border-color: var(--border); box-shadow: none; }
  30% { border-color: var(--green); box-shadow: 0 0 25px var(--green-glow); }
  100% { border-color: var(--border); box-shadow: none; }
}
@keyframes flash-red {
  0% { border-color: var(--border); box-shadow: none; }
  30% { border-color: var(--red); box-shadow: 0 0 25px var(--red-glow); }
  100% { border-color: var(--border); box-shadow: none; }
}
@keyframes pulse-skeleton {
  0%, 100% { opacity: 1; border-color: var(--border); }
  50% { opacity: 0.5; border-color: var(--cyan); box-shadow: 0 0 10px rgba(6, 182, 212, 0.1); }
}
.ep.pulsing {
  animation: pulse-skeleton 1.2s infinite ease-in-out;
}
.ep.flashing-healthy {
  animation: flash-green 1.8s cubic-bezier(0.1, 0.8, 0.3, 1);
}
.ep.flashing-down {
  animation: flash-red 1.8s cubic-bezier(0.1, 0.8, 0.3, 1);
}

/* ================= SPIN ANIMATION ================= */
@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}
.spin {
  animation: spin 1s linear infinite;
  display: inline-block;
}

/* ================= QUICK CONNECTION TEST ================= */
.test-card {
  position: relative;
  overflow: hidden;
}
.test-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 2px;
  background: linear-gradient(90deg, transparent 0%, var(--cyan) 30%, var(--magenta) 70%, transparent 100%);
  opacity: 0.5;
  z-index: 1;
}
.test-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 14px;
  position: relative;
  z-index: 2;
}
.test-fire-btn {
  background: linear-gradient(135deg, rgba(6,182,212,0.12), rgba(59,130,246,0.12));
  border: 1px solid rgba(6,182,212,0.35);
  color: var(--cyan);
  font-weight: 700;
  border-radius: 10px;
  padding: 8px 18px;
  font-family: var(--font);
  font-size: 12.5px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 4px 15px rgba(6, 182, 212, 0.1);
}
.test-fire-btn:hover {
  background: linear-gradient(135deg, rgba(6,182,212,0.22), rgba(59,130,246,0.22));
  box-shadow: 0 6px 20px rgba(6, 182, 212, 0.25);
  transform: translateY(-1px);
}
.test-fire-btn:active {
  transform: scale(0.97);
}
.test-fire-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
  transform: none !important;
  box-shadow: none;
}
.quicktest-body {
  min-height: 60px;
  position: relative;
  z-index: 2;
}
.quicktest-idle {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  color: var(--dim);
  font-size: 12.5px;
  text-align: center;
  padding: 14px 0;
}
@keyframes test-pulse-border {
  0%, 100% { border-color: var(--border); box-shadow: 0 12px 40px 0 rgba(0,0,0,0.45); }
  50% { border-color: var(--cyan); box-shadow: 0 0 30px var(--cyan-glow), 0 12px 40px 0 rgba(0,0,0,0.45); }
}
.test-card.testing {
  animation: test-pulse-border 1.5s infinite ease-in-out;
}
.test-card.test-success {
  border-color: var(--green) !important;
  box-shadow: 0 0 35px var(--green-glow), 0 12px 40px 0 rgba(0,0,0,0.45) !important;
  transition: all 1.5s ease;
}
.test-card.test-fail {
  border-color: var(--red) !important;
  box-shadow: 0 0 35px var(--red-glow), 0 12px 40px 0 rgba(0,0,0,0.45) !important;
  transition: all 1.5s ease;
}
.test-steps {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 8px 0;
}
.test-step {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 12.5px;
  color: var(--dim);
  font-family: var(--font-mono);
  opacity: 0.35;
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}
.test-step.active {
  opacity: 1;
  color: var(--cyan);
}
.test-step.done {
  opacity: 1;
  color: var(--green);
}
.ts-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: rgba(255,255,255,0.1);
  flex-shrink: 0;
  transition: all 0.3s;
}
.test-step.active .ts-dot {
  background: var(--cyan);
  box-shadow: 0 0 8px var(--cyan);
  animation: pulse-dot 1.2s infinite;
}
.test-step.done .ts-dot {
  background: var(--green);
  box-shadow: 0 0 8px var(--green);
  animation: none;
}
.test-result {
  padding: 16px;
  border-radius: 12px;
  animation: fade-in 0.4s cubic-bezier(0.4, 0, 0.2, 1);
}
.test-result.success {
  background: rgba(16, 185, 129, 0.04);
  border: 1px solid rgba(16, 185, 129, 0.15);
}
.test-result.fail {
  background: rgba(239, 68, 68, 0.04);
  border: 1px solid rgba(239, 68, 68, 0.15);
}
.test-result-banner {
  display: flex;
  align-items: center;
  gap: 10px;
  font-weight: 700;
  font-size: 15px;
  color: var(--green);
  margin-bottom: 14px;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(255,255,255,0.05);
}
.test-result-banner.fail {
  color: var(--red);
}
.test-result-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(155px, 1fr));
  gap: 10px;
}
.test-metric {
  background: rgba(0,0,0,0.2);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 10px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
  transition: border-color 0.2s;
}
.test-metric:hover {
  border-color: rgba(255,255,255,0.1);
}
.test-metric.fail {
  border-color: rgba(239, 68, 68, 0.15);
}
.tm-label {
  font-size: 10.5px;
  color: var(--dim);
  font-weight: 500;
}
.tm-value {
  font-family: var(--font-mono);
  font-weight: 600;
  font-size: 13px;
  color: #fff;
  word-break: break-all;
}
.test-hint {
  margin-top: 12px;
  padding: 10px 14px;
  background: rgba(245, 158, 11, 0.06);
  border: 1px solid rgba(245, 158, 11, 0.15);
  border-radius: 8px;
  font-size: 12px;
  color: var(--yellow);
  line-height: 1.5;
}
.test-trace {
  margin-top: 14px;
  padding: 12px 14px;
  background: rgba(0,0,0,0.15);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 10px;
}
.test-trace-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--dim);
  margin-bottom: 10px;
  padding-bottom: 8px;
  border-bottom: 1px solid rgba(255,255,255,0.04);
}

/* ================= ANALYTICS ROW: DONUT + BREAKDOWN ================= */
.analytics-row {
  display: flex;
  gap: 20px;
  flex-wrap: wrap;
}
.donut-card {
  flex: 1;
  min-width: 220px;
  display: flex;
  flex-direction: column;
  align-items: center;
}
.donut-center-text {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  font-family: var(--font-mono);
  font-size: 26px;
  font-weight: 700;
  color: var(--green);
  text-shadow: 0 0 20px var(--green-glow);
  pointer-events: none;
  transition: all 0.5s;
}
.donut-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 14px;
  justify-content: center;
}
.donut-legend-item {
  display: flex;
  align-items: center;
  gap: 5px;
  font-size: 11px;
  font-family: var(--font-mono);
  color: var(--dim);
}
.donut-legend-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

/* ================= SPARKLINE IN EP CARDS ================= */
.ep-sparkline {
  width: 80px;
  height: 28px;
  flex-shrink: 0;
  margin-left: 12px;
}

/* ================= 24H TRAFFIC HEATMAP ================= */
.heatmap-grid {
  display: grid;
  grid-template-columns: repeat(24, 1fr);
  gap: 3px;
  height: 50px;
}
.heatmap-cell {
  border-radius: 4px;
  background: rgba(255,255,255,0.03);
  transition: all 0.4s ease;
  cursor: pointer;
  position: relative;
  min-height: 100%;
}
.heatmap-cell:hover {
  transform: scaleY(1.15);
  box-shadow: 0 0 8px rgba(6,182,212,0.25);
}
.heatmap-labels {
  display: flex;
  justify-content: space-between;
  margin-top: 6px;
  font-size: 9.5px;
  font-family: var(--font-mono);
  color: var(--dim);
  opacity: 0.5;
  padding: 0 4px;
}
.heatmap-tooltip {
  position: absolute;
  bottom: calc(100% + 6px);
  left: 50%;
  transform: translateX(-50%);
  background: rgba(10, 15, 30, 0.95);
  border: 1px solid rgba(255,255,255,0.12);
  border-radius: 6px;
  padding: 4px 8px;
  font-size: 10px;
  font-family: var(--font-mono);
  color: #fff;
  white-space: nowrap;
  pointer-events: none;
  opacity: 0;
  transition: opacity 0.15s;
  z-index: 10;
}
.heatmap-cell:hover .heatmap-tooltip {
  opacity: 1;
}

/* ================= SMART STATUS COMMAND BAR ================= */
.cmd-bar {
  position: fixed;
  bottom: 0;
  left: 0;
  right: 0;
  height: 36px;
  background: rgba(10, 15, 30, 0.75);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border-top: 1px solid rgba(255,255,255,0.06);
  display: flex;
  align-items: center;
  padding: 0 20px;
  z-index: 990;
  font-family: var(--font-mono);
  font-size: 11px;
  gap: 0;
  box-shadow: 0 -4px 20px rgba(0,0,0,0.3);
}
.cmd-bar::before {
  content: '';
  position: absolute;
  top: -1px;
  left: 0;
  right: 0;
  height: 1px;
  background: linear-gradient(90deg, transparent, var(--cyan), var(--magenta), var(--blue), transparent);
  opacity: 0.4;
}
.cmd-item {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 0 12px;
}
.cmd-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  animation: pulse-dot 2s infinite;
}
.cmd-dot.green {
  background: var(--green);
  box-shadow: 0 0 6px var(--green);
}
.cmd-label {
  color: var(--dim);
  font-size: 10.5px;
}
.cmd-val {
  font-weight: 600;
  color: #fff;
  transition: all 0.3s;
}
.cmd-val.green { color: var(--green); }
.cmd-val.cyan { color: var(--cyan); }
.cmd-val.red { color: var(--red); }
.cmd-sep {
  width: 1px;
  height: 16px;
  background: rgba(255,255,255,0.08);
}
@media (max-width: 768px) {
  .cmd-bar {
    font-size: 9.5px;
    padding: 0 8px;
  }
  .cmd-item:nth-child(n+9) { display: none; }
}

/* ================= UPGRADES V4.0 STYLES ================= */
.playground-grid {
  display: flex;
  gap: 20px;
  flex-wrap: wrap;
  margin-top: 16px;
}
.play-form {
  flex: 1.2;
  min-width: 320px;
  background: rgba(0, 0, 0, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.04);
  border-radius: 16px;
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 12px;
  box-shadow: 0 4px 20px rgba(0,0,0,0.25);
}
.play-result {
  flex: 1;
  min-width: 300px;
  background: #010409;
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 16px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  box-shadow: inset 0 0 25px rgba(0,0,0,0.85);
}
.play-result-header {
  background: rgba(255,255,255,0.02);
  border-bottom: 1px solid rgba(255,255,255,0.06);
  padding: 10px 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--dim);
  font-family: var(--font-mono);
}
.play-feed-output {
  flex: 1;
  padding: 16px;
  font-family: var(--font-mono);
  font-size: 12.5px;
  color: #e2e8f0;
  min-height: 200px;
  max-height: 350px;
  overflow-y: auto;
  white-space: pre-wrap;
  word-break: break-all;
  line-height: 1.55;
}
.play-feed-output::-webkit-scrollbar {
  width: 6px;
}
.play-feed-output::-webkit-scrollbar-thumb {
  background: rgba(255,255,255,0.08);
  border-radius: 3px;
}
.play-input {
  background: rgba(0,0,0,0.4) !important;
  border: 1px solid rgba(255,255,255,0.08) !important;
  border-radius: 8px !important;
  color: white !important;
  padding: 8px 12px !important;
  font-family: var(--font) !important;
  font-size: 13px !important;
  outline: none !important;
  transition: all 0.2s !important;
  width: 100%;
}
.play-input:focus {
  border-color: var(--cyan) !important;
  box-shadow: 0 0 8px var(--cyan-glow) !important;
  background: rgba(0,0,0,0.5) !important;
}
.play-slider {
  -webkit-appearance: none;
  width: 100%;
  height: 6px;
  border-radius: 3px;
  background: rgba(255,255,255,0.1);
  outline: none;
  margin: 8px 0;
}
.play-slider::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--cyan);
  cursor: pointer;
  box-shadow: 0 0 10px var(--cyan-glow);
  transition: transform 0.1s;
}
.play-slider::-webkit-slider-thumb:hover {
  transform: scale(1.25);
}
.play-stats-bar {
  display: flex;
  justify-content: space-around;
  padding: 10px 16px;
  background: rgba(255,255,255,0.02);
  border-top: 1px solid rgba(255,255,255,0.06);
  font-size: 11px;
  font-family: var(--font-mono);
  flex-wrap: wrap;
  gap: 8px;
}
.play-stat-item span {
  color: var(--dim);
}
.play-stat-item strong {
  color: var(--yellow);
}

/* OS Tabs instructions styling */
.os-tabs .copy-btn {
  background: rgba(255, 255, 255, 0.02);
  border-color: rgba(255, 255, 255, 0.06);
}
.os-tabs .copy-btn.active {
  background: rgba(6, 182, 212, 0.08);
  border-color: var(--cyan);
  color: var(--cyan);
  box-shadow: 0 0 10px var(--cyan-glow);
}

/* Diagnostic Doctor styling */
.doctor-check-card {
  background: rgba(10,15,30,0.4);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 12px;
  padding: 12px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}
.doctor-check-card:hover {
  border-color: rgba(255,255,255,0.1);
  background: rgba(255,255,255,0.01);
}
.doctor-check-card.success {
  border-color: rgba(16,185,129,0.25);
  background: rgba(16,185,129,0.02);
}
.doctor-check-card.fail {
  border-color: rgba(239,68,68,0.25);
  background: rgba(239,68,68,0.02);
}
.doctor-check-card.checking {
  border-color: rgba(6,182,212,0.25);
  background: rgba(6,182,212,0.02);
  animation: pulse-skeleton 1.2s infinite ease-in-out;
}
.doctor-check-name {
  font-size: 12.5px;
  font-weight: 500;
  color: #fff;
}
.doctor-check-desc {
  font-size: 11px;
  color: var(--dim);
  margin-top: 2px;
}
.status-dot-green {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--green);
  box-shadow: 0 0 6px var(--green);
}
.status-dot-red {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--red);
  box-shadow: 0 0 6px var(--red);
}
.status-dot-cyan {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--cyan);
  box-shadow: 0 0 6px var(--cyan);
}
.status-dot-dim {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: rgba(255,255,255,0.15);
}

/* Endpoint simulated outage glow active */
.ep.simulated-outage-active {
  border-color: var(--magenta) !important;
  background: linear-gradient(135deg, rgba(217,70,239,0.05) 0%, rgba(10,15,30,0.6) 100%) !important;
  box-shadow: 0 0 20px rgba(217,70,239,0.12) !important;
}
.ep.simulated-outage-active .status {
  background: rgba(217,70,239,0.08) !important;
  color: var(--magenta) !important;
  border: 1px solid rgba(217,70,239,0.25) !important;
  box-shadow: 0 0 10px rgba(217,70,239,0.15);
}

/* Diff output coloring */
.diff-added {
  color: var(--green);
  background: rgba(16,185,129,0.06);
  display: block;
  padding: 0 4px;
}
.diff-removed {
  color: var(--red);
  background: rgba(239,68,68,0.06);
  display: block;
  padding: 0 4px;
}
.diff-info {
  color: var(--cyan);
  display: block;
  opacity: 0.6;
}
.backup-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: rgba(255,255,255,0.01);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 8px;
  padding: 6px 12px;
  transition: all 0.2s;
}
.backup-item:hover {
  background: rgba(255,255,255,0.03);
  border-color: rgba(255,255,255,0.08);
}
.backup-label {
  font-family: var(--font-mono);
  font-size: 11.5px;
  color: #fff;
}
.backup-date {
  font-size: 9.5px;
  color: var(--dim);
  margin-top: 1px;
}
.backup-actions {
  display: flex;
  gap: 6px;
}

/* ================= PREMIUM UPGRADES V5.0 STYLE ================= */

/* Glassmorphic Log details Slide Drawer */
.log-drawer {
  position: fixed;
  top: 0;
  right: -460px;
  width: 440px;
  max-width: 100vw;
  height: 100%;
  background: rgba(8, 12, 24, 0.78);
  backdrop-filter: blur(25px);
  -webkit-backdrop-filter: blur(25px);
  border-left: 1px solid rgba(255, 255, 255, 0.08);
  box-shadow: -15px 0 35px rgba(0, 0, 0, 0.6);
  z-index: 9999;
  transition: right 0.35s cubic-bezier(0.4, 0, 0.2, 1);
  display: flex;
  flex-direction: column;
}
.log-drawer.open {
  right: 0;
}
.drawer-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 18px 24px;
  border-bottom: 1px solid rgba(255,255,255,0.06);
  background: rgba(255,255,255,0.01);
}
.drawer-title {
  font-size: 14px;
  font-weight: 700;
  color: #fff;
  letter-spacing: 0.5px;
  text-transform: uppercase;
  display: flex;
  align-items: center;
}
.pulse-indicator {
  color: var(--cyan);
  margin-right: 6px;
  animation: pulse-glow 1.5s infinite;
}
@keyframes pulse-glow {
  0%, 100% { opacity: 0.5; filter: drop-shadow(0 0 1px var(--cyan)); }
  50% { opacity: 1; filter: drop-shadow(0 0 6px var(--cyan)); }
}
.drawer-close {
  background: transparent;
  border: none;
  color: var(--dim);
  cursor: pointer;
  font-size: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.2s;
  padding: 4px;
  border-radius: 50%;
}
.drawer-close:hover {
  color: #fff;
  background: rgba(255,255,255,0.06);
}
.drawer-content {
  flex: 1;
  padding: 24px;
  overflow-y: auto;
}
.drawer-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin-bottom: 24px;
}
.d-card {
  background: rgba(255,255,255,0.02);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 8px;
  padding: 10px 12px;
}
.d-lbl {
  font-size: 9px;
  font-weight: 600;
  color: var(--dim);
  text-transform: uppercase;
  letter-spacing: 1px;
  font-family: var(--font-mono);
}
.d-val {
  font-size: 12.5px;
  font-weight: 500;
  color: #fff;
  margin-top: 3px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.d-val.var-mono {
  font-family: var(--font-mono);
  font-size: 11.5px;
}
.drawer-sec {
  margin-top: 24px;
  border-top: 1px dashed rgba(255,255,255,0.06);
  padding-top: 18px;
}
.drawer-sec-title {
  font-size: 12.5px;
  font-weight: 600;
  color: #fff;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 12px;
}
.drawer-json-container {
  background: rgba(0, 0, 0, 0.45);
  border: 1px solid rgba(255,255,255,0.05);
  border-radius: 8px;
  padding: 12px;
  max-height: 250px;
  overflow-y: auto;
  font-family: var(--font-mono);
  font-size: 11px;
  color: #e2e8f0;
  line-height: 1.5;
  white-space: pre-wrap;
}
.trace-steps-container {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

/* Modal Overlay for Interactive Config Validator Dry-Run */
.val-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background: rgba(3, 7, 18, 0.7);
  backdrop-filter: blur(10px);
  -webkit-backdrop-filter: blur(10px);
  z-index: 10000;
  display: flex;
  justify-content: center;
  align-items: center;
  opacity: 0;
  pointer-events: none;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}
.val-modal-overlay.open {
  opacity: 1;
  pointer-events: auto;
}
.val-modal {
  background: rgba(10, 15, 30, 0.88);
  backdrop-filter: blur(30px);
  -webkit-backdrop-filter: blur(30px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  box-shadow: 0 0 45px rgba(217, 70, 239, 0.15);
  border-radius: 16px;
  width: 480px;
  max-width: 90vw;
  padding: 24px;
  transform: scale(0.92);
  transition: all 0.25s cubic-bezier(0.34, 1.56, 0.64, 1);
}
.val-modal-overlay.open .val-modal {
  transform: scale(1);
}
.val-modal-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 18px;
  border-bottom: 1px solid rgba(255,255,255,0.06);
  padding-bottom: 12px;
}
.val-modal-title {
  font-size: 15px;
  font-weight: 700;
  color: #fff;
  display: flex;
  align-items: center;
  gap: 8px;
}
.val-checklist {
  display: flex;
  flex-direction: column;
  gap: 10px;
  margin-bottom: 18px;
}
.val-step {
  display: flex;
  align-items: center;
  gap: 12px;
  background: rgba(255,255,255,0.02);
  border: 1px solid rgba(255,255,255,0.04);
  border-radius: 10px;
  padding: 10px 14px;
  transition: all 0.2s;
}
.val-step.success {
  border-color: rgba(16, 185, 129, 0.25);
  background: rgba(16, 185, 129, 0.03);
}
.val-step.fail {
  border-color: rgba(239, 68, 68, 0.25);
  background: rgba(239, 68, 68, 0.03);
}
.val-step.checking {
  border-color: rgba(6, 182, 212, 0.25);
  background: rgba(6, 182, 212, 0.03);
  animation: pulse-skeleton 1.2s infinite ease-in-out;
}
.val-step-info {
  flex: 1;
}
.val-step-name {
  font-size: 12.5px;
  font-weight: 600;
  color: #fff;
}
.val-step-desc {
  font-size: 11px;
  color: var(--dim);
  margin-top: 1px;
}
.val-footer {
  display: flex;
  justify-content: flex-end;
  margin-top: 18px;
  border-top: 1px solid rgba(255,255,255,0.06);
  padding-top: 14px;
}
.log-entry {
  cursor: pointer;
  transition: background 0.2s;
}
.log-entry:hover {
  background: rgba(255,255,255,0.03) !important;
}

/* ================= PREMIUM UPGRADES V6.0 SVG TOPOLOGY STYLE ================= */
.play-topology-card:hover {
  border-color: var(--cyan-glow) !important;
  box-shadow: 0 0 15px rgba(6,182,212,0.06);
}
.pipeline-path {
  stroke: rgba(255, 255, 255, 0.05);
  stroke-width: 2px;
  fill: none;
  transition: all 0.3s ease;
}
.pipeline-flow {
  stroke: var(--cyan);
  stroke-width: 2.5px;
  fill: none;
  stroke-dasharray: 6 6;
  stroke-dashoffset: 0;
  animation: pipeline-glow-flow 1.2s linear infinite;
  filter: drop-shadow(0 0 3px var(--cyan));
  opacity: 0;
  transition: opacity 0.3s ease, stroke 0.3s ease, filter 0.3s ease;
}
.pipeline-flow.active {
  opacity: 1;
}
.pipeline-flow.flow-success {
  stroke: var(--green) !important;
  filter: drop-shadow(0 0 3px var(--green)) !important;
}
.pipeline-flow.flow-fail {
  stroke: var(--red) !important;
  filter: drop-shadow(0 0 3px var(--red)) !important;
}
.pipeline-flow.pipeline-broken {
  stroke: var(--red) !important;
  stroke-dasharray: 4 4 !important;
  opacity: 0.65 !important;
  animation: pipeline-break-jitter 0.15s infinite !important;
  filter: drop-shadow(0 0 4px var(--red)) !important;
}
.topo-node {
  r: 9;
  fill: rgba(8, 12, 24, 0.95);
  stroke: rgba(255, 255, 255, 0.12);
  stroke-width: 1.5px;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.topo-node:hover {
  stroke: var(--cyan);
  fill: rgba(6, 182, 212, 0.05);
  filter: drop-shadow(0 0 5px var(--cyan));
  r: 10.5;
}
.topo-node.active {
  stroke: var(--cyan) !important;
  fill: rgba(6, 182, 212, 0.15) !important;
  filter: drop-shadow(0 0 6px var(--cyan)) !important;
}
.topo-node.success {
  stroke: var(--green) !important;
  fill: rgba(16, 185, 129, 0.15) !important;
  filter: drop-shadow(0 0 6px var(--green)) !important;
}
.topo-node.failed {
  stroke: var(--red) !important;
  fill: rgba(239, 68, 68, 0.15) !important;
  filter: drop-shadow(0 0 6px var(--red)) !important;
  animation: pulse-fail-glow 1s infinite alternate;
}
.topo-node.degraded {
  stroke: var(--magenta) !important;
  fill: rgba(217, 70, 239, 0.15) !important;
  filter: drop-shadow(0 0 6px var(--magenta)) !important;
}
.topo-text {
  font-family: var(--font-mono);
  font-size: 8px;
  fill: var(--dim);
  font-weight: 500;
  text-anchor: middle;
  transition: fill 0.3s ease;
  user-select: none;
  pointer-events: none;
}
.topo-text.active {
  fill: #fff;
}
.topo-node-name {
  font-family: var(--font);
  font-size: 9.5px;
  font-weight: 600;
  fill: #fff;
  text-anchor: middle;
  user-select: none;
  pointer-events: none;
  transition: fill 0.3s ease;
}
.topo-node-name.active {
  fill: var(--cyan);
}
.topo-node-name.success {
  fill: var(--green);
}
.topo-node-name.failed {
  fill: var(--red);
}

@keyframes pipeline-glow-flow {
  to {
    stroke-dashoffset: -24;
  }
}
@keyframes pipeline-break-jitter {
  0%, 100% { transform: translate(0, 0); }
  33% { transform: translate(0.5px, -0.5px); }
  66% { transform: translate(-0.5px, 0.5px); }
}
@keyframes pulse-fail-glow {
  0% { filter: drop-shadow(0 0 2px var(--red)); }
  100% { filter: drop-shadow(0 0 8px var(--red)); }
}

/* ================= LATENCY OPTIMIZER MODAL ================= */
.opt-modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(3, 7, 18, 0.7);
  backdrop-filter: blur(8px);
  -webkit-backdrop-filter: blur(8px);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 10000;
  opacity: 0;
  pointer-events: none;
  transition: opacity 0.3s ease;
}
.opt-modal-overlay.open {
  opacity: 1;
  pointer-events: auto;
}
.opt-modal {
  background: rgba(10, 15, 30, 0.85);
  backdrop-filter: blur(30px);
  -webkit-backdrop-filter: blur(30px);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 20px;
  width: 90%;
  max-width: 580px;
  box-shadow: 0 24px 60px rgba(0, 0, 0, 0.6), 0 0 40px rgba(217, 70, 239, 0.1);
  overflow: hidden;
  transform: translateY(20px) scale(0.95);
  transition: all 0.3s cubic-bezier(0.175, 0.885, 0.32, 1.15);
}
.opt-modal-overlay.open .opt-modal {
  transform: translateY(0) scale(1);
}
.opt-modal-header {
  padding: 18px 24px;
  background: rgba(20, 30, 50, 0.6);
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.opt-modal-title {
  font-weight: 600;
  font-size: 15.5px;
  color: #fff;
  display: flex;
  align-items: center;
  gap: 8px;
}
.opt-modal-close {
  background: transparent;
  border: none;
  color: var(--dim);
  cursor: pointer;
  font-size: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  transition: color 0.2s;
}
.opt-modal-close:hover {
  color: #fff;
}
.opt-modal-body {
  padding: 24px;
}
.opt-table {
  width: 100%;
  border-collapse: collapse;
  margin-bottom: 20px;
}
.opt-table th {
  text-align: left;
  font-size: 11px;
  text-transform: uppercase;
  color: var(--dim);
  letter-spacing: 1px;
  padding: 8px 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}
.opt-table td {
  padding: 12px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.03);
  font-size: 13px;
  font-family: var(--font-mono);
}
.opt-row:hover {
  background: rgba(255, 255, 255, 0.02);
}
.opt-weight-badge {
  padding: 2px 8px;
  border-radius: 4px;
  font-weight: 600;
  font-size: 12px;
  display: inline-block;
}
.opt-weight-badge.current {
  background: rgba(255, 255, 255, 0.05);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: var(--dim);
}
.opt-weight-badge.suggested {
  background: rgba(217, 70, 239, 0.12);
  border: 1px solid rgba(217, 70, 239, 0.3);
  color: var(--magenta);
  text-shadow: 0 0 10px rgba(217, 70, 239, 0.3);
  animation: opt-pulse-glow 1.5s infinite alternate;
}
@keyframes opt-pulse-glow {
  0% { box-shadow: 0 0 2px rgba(217, 70, 239, 0.2); }
  100% { box-shadow: 0 0 8px rgba(217, 70, 239, 0.5); }
}
.opt-gain-card {
  display: flex;
  align-items: center;
  gap: 16px;
  background: linear-gradient(135deg, rgba(16, 185, 129, 0.06) 0%, rgba(10, 15, 30, 0.4) 100%);
  border: 1px solid rgba(16, 185, 129, 0.15);
  border-radius: 12px;
  padding: 16px;
  margin-top: 16px;
}
.opt-modal-footer {
  padding: 16px 24px;
  background: rgba(10, 15, 30, 0.5);
  border-top: 1px solid rgba(255, 255, 255, 0.08);
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.opt-apply-btn {
  background: linear-gradient(135deg, var(--magenta), #8b5cf6);
  border: none;
  color: #fff;
  font-weight: 700;
  border-radius: 8px;
  padding: 10px 20px;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-family: var(--font);
  font-size: 13px;
  box-shadow: 0 4px 15px rgba(217, 70, 239, 0.2);
  transition: all 0.2s;
}
.opt-apply-btn:hover {
  background: linear-gradient(135deg, #ec4899, #a78bfa);
  transform: scale(1.02);
  box-shadow: 0 6px 20px rgba(217, 70, 239, 0.35);
}
.opt-apply-btn:active {
  transform: scale(0.96);
}

/* ================= REAL-TIME TELEMETRY & ROUTING WIDGET ================= */
.telemetry-card {
  box-shadow: 0 12px 40px 0 rgba(0, 0, 0, 0.45);
}
.route-row {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.route-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-family: var(--font-mono);
  font-size: 11.5px;
}
.route-name {
  color: #fff;
  font-weight: 600;
}
.route-stat {
  color: var(--dim);
}
.route-bar-container {
  width: 100%;
  height: 8px;
  background: rgba(255, 255, 255, 0.04);
  border-radius: 4px;
  overflow: hidden;
  position: relative;
  border: 1px solid rgba(255, 255, 255, 0.02);
}
.route-bar-fill {
  height: 100%;
  border-radius: 4px;
  background: linear-gradient(90deg, var(--cyan), var(--blue));
  width: 0%;
  transition: width 0.6s cubic-bezier(0.4, 0, 0.2, 1);
  box-shadow: 0 0 10px rgba(6, 182, 212, 0.4);
  position: relative;
}
.route-bar-fill.purple {
  background: linear-gradient(90deg, var(--magenta), var(--blue));
  box-shadow: 0 0 10px rgba(217, 70, 239, 0.4);
}
.route-bar-fill.emerald {
  background: linear-gradient(90deg, var(--green), var(--cyan));
  box-shadow: 0 0 10px rgba(16, 185, 129, 0.4);
}
.tele-val {
  transition: color 0.15s ease, text-shadow 0.15s ease;
}
.tele-val.increment-pulse {
  animation: num-pulse 0.3s ease-out;
}
@keyframes num-pulse {
  0% { transform: scale(1); filter: brightness(1.4); }
  50% { transform: scale(1.05); filter: brightness(1.8); }
  100% { transform: scale(1); filter: brightness(1); }
}

/* ================= CYBERPUNK WEB AUDIO BUTTON ================= */
.audio-btn {
  background: rgba(255, 255, 255, 0.02);
  border: 1px solid rgba(255, 255, 255, 0.05);
  border-radius: 50%;
  width: 32px;
  height: 32px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--dim);
  cursor: pointer;
  outline: none;
  transition: all 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}
.audio-btn:hover {
  color: #fff;
  background: rgba(255, 255, 255, 0.06);
  border-color: rgba(255,255,255,0.12);
}
.audio-btn.active {
  background: rgba(6, 182, 212, 0.08);
  border-color: var(--cyan);
  color: var(--cyan);
  box-shadow: 0 0 10px rgba(6, 182, 212, 0.2);
}
.audio-btn.muted {
  background: rgba(239, 68, 68, 0.06);
  border-color: rgba(239, 68, 68, 0.2);
  color: var(--red);
}
.audio-icon {
  font-size: 15px;
}
.audio-btn.play-pulse {
  animation: audio-pulse 0.3s ease-out;
}
@keyframes audio-pulse {
  0% { transform: scale(1); }
  50% { transform: scale(1.15); box-shadow: 0 0 15px var(--cyan); }
  100% { transform: scale(1); }
}
`