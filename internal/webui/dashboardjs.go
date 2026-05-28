package webui

const dashboardJS = `const logC=document.getElementById('log-container');
const MAX_LOGS=500;
const TYPE={0:'REQ',1:'OK',2:'FAIL',3:'FALL',4:'SKIP',5:'HEALTH'};
const maxDataPoints = 30;
const requestHistory = [];

// Sparkline data per endpoint (keyed by endpoint ID)
const sparklineData = {};
const SPARK_MAX = 15;

// 24h Heatmap data (24 buckets for current day)
const heatmapBuckets = new Array(24).fill(0);

function fmtTime(t){return new Date(t).toLocaleTimeString('en',{hour12:false})}
function fmtLat(ms){return ms<1000?ms+'ms':(ms/1000).toFixed(2)+'s'}
function fmtUp(s){const h=Math.floor(s/3600),m=Math.floor(s%3600/60);return h>0?h+'h '+m+'m':m+'m '+s%60+'s';}
function esc(s){const d=document.createElement('span');d.textContent=s;return d.innerHTML}

/* ================= TAB SYSTEM LOGIC ================= */
window.switchTab = function(tabId) {
  document.getElementById('tab-dashboard').classList.remove('active');
  document.getElementById('tab-docs').classList.remove('active');
  
  const insp = document.getElementById('tab-inspector');
  if(insp) insp.classList.remove('active');
  
  const tabEl = document.getElementById('tab-' + tabId);
  if(tabEl) tabEl.classList.add('active');

  document.getElementById('tab-btn-dashboard').classList.remove('active');
  document.getElementById('tab-btn-docs').classList.remove('active');
  
  const inspBtn = document.getElementById('tab-btn-inspector');
  if(inspBtn) inspBtn.classList.remove('active');
  
  const btnEl = document.getElementById('tab-btn-' + tabId);
  if(btnEl) btnEl.classList.add('active');
  
  if (tabId === 'dashboard') {
    setTimeout(drawChart, 50);
  } else if (tabId === 'docs') {
    pollDiagnostics();
    loadServerConfig();
  }
}

/* ================= UTILS: COPY TEXT ================= */
window.copyText = function(elementId) {
  const el = document.getElementById(elementId);
  if (!el) return;
  const text = el.innerText || el.textContent;
  
  navigator.clipboard.writeText(text).then(() => {
    let btn = event.currentTarget;
    if (btn) {
      const originalHTML = btn.innerHTML;
      btn.innerHTML = '<iconify-icon icon="tabler:check"></iconify-icon> Copied!';
      btn.style.background = 'var(--green)';
      btn.style.color = '#030712';
      btn.style.borderColor = 'var(--green)';
      
      setTimeout(() => {
        btn.innerHTML = originalHTML;
        btn.style.background = '';
        btn.style.color = '';
        btn.style.borderColor = '';
      }, 2000);
    }
  }).catch(err => {
    console.error('Could not copy text: ', err);
  });
}

/* ================= DIAGNOSTICS & SYSTEM CONTROL ================= */
window.pollDiagnostics = async function() {
  const osEl = document.getElementById('diag-os');
  const baseEl = document.getElementById('diag-base-url');
  const keyEl = document.getElementById('diag-api-key');
  const statusEl = document.getElementById('diag-status');
  
  if(!osEl) return;
  
  try {
    const response = await fetch('/ui/diagnostics');
    if (!response.ok) throw new Error("API error");
    const data = await response.json();
    
    osEl.textContent = String(data.os).toUpperCase();
    
    if (data.anthropic_base_url) {
      baseEl.textContent = data.anthropic_base_url;
      baseEl.className = "diag-value active";
    } else {
      baseEl.textContent = "Not Configured / Empty";
      baseEl.className = "diag-value";
    }
    
    if (data.maxplus_api_key_set) {
      keyEl.textContent = data.maxplus_api_key_val || "Configured (Masked)";
      keyEl.className = "diag-value active";
    } else {
      keyEl.textContent = "Not Configured / Empty";
      keyEl.className = "diag-value";
    }
    
    if (data.relay_active) {
      statusEl.textContent = "🟢 Connected (ชี้มาที่ Relay แล้ว)";
      statusEl.className = "diag-value active";
    } else {
      statusEl.textContent = "🔴 Disconnected (ยังไม่ได้เชื่อมแอป)";
      statusEl.className = "diag-value inactive";
    }
  } catch (err) {
    console.error("Failed to poll diagnostics:", err);
  }
}

window.triggerEnvAction = async function(action) {
  const statusMsg = document.getElementById('control-status-msg');
  if (!statusMsg) return;
  
  statusMsg.className = "control-status visible";
  statusMsg.style.color = "var(--cyan)";
  statusMsg.textContent = "⏳ กำลังรันสคริปต์สลับสภาพแวดล้อมระบบใน Windows Registry (User Scope) กรุณารอสักครู่...";
  
  try {
    const response = await fetch('/ui/set-env', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ action: action })
    });
    
    const data = await response.json();
    if (data.success) {
      statusMsg.style.color = "var(--green)";
      statusMsg.textContent = "✅ สลับสัญญาณระบบสำเร็จเรียบร้อย! กรุณาปิดแล้วเปิดแอปพัฒนาโค้ดของคุณใหม่อีกครั้งเพื่อให้จำค่าใหม่";
      pollDiagnostics();
    } else {
      throw new Error(data.error || "Failed to trigger env");
    }
  } catch (err) {
    statusMsg.style.color = "var(--red)";
    statusMsg.textContent = "❌ ข้อผิดพลาดในการรัน: " + err.message;
  }
}

/* ================= CONFIG BUILDER SYSTEM ================= */
const DEFAULT_EPS = [
  { n: 'main', u: 'https://api.maxplus-ai.cc', w: 100, f: 'anthropic', prefix: '', key: '' },
  { n: 'aws', u: 'https://api.maxplus-ai.cc/claude-aws', w: 85, f: 'anthropic', prefix: 'aws/', key: '' },
  { n: 'backup', u: 'https://api.maxplus-ai.cc/mirrorpools', w: 70, f: 'anthropic', prefix: '', key: '' }
];
const DEFAULT_MODS = [
  { n: 'claude-opus-4-7', e: ['main', 'aws', 'backup'], fb: '' },
  { n: 'claude-sonnet-4-6', e: ['main', 'aws', 'backup'], fb: '' },
  { n: 'claude-haiku-4-5', e: ['main', 'aws', 'backup'], fb: '' }
];
const DEFAULT_ALS = [
  { n: 'opus', t: 'claude-opus-4-7' },
  { n: 'sonnet', t: 'claude-sonnet-4-6' },
  { n: 'haiku', t: 'claude-haiku-4-5' }
];

let eps = [];
let mods = [];
let als = [];

function fmtDuration(ns) {
  if (!ns) return '30s';
  if (ns >= 1e9) return (ns / 1e9) + 's';
  if (ns >= 1e6) return (ns / 1e6) + 'ms';
  return ns + 'ns';
}

window.loadServerConfig = async function() {
  try {
    const response = await fetch('/ui/get-config');
    if (!response.ok) throw new Error('Failed to load server config');
    const data = await response.json();
    if (data.success && data.config) {
      const cfg = data.config;
      
      // Parse Server Settings
      if (cfg.server) {
        document.getElementById('cfg-listen').value = cfg.server.listen || '127.0.0.1:8080';
        if (cfg.server.username) document.getElementById('cfg-user').value = cfg.server.username;
        if (cfg.server.password) document.getElementById('cfg-pass').value = cfg.server.password;
      }
      if (cfg.logging) {
        document.getElementById('cfg-loglevel').value = cfg.logging.level || 'info';
      }

      // Parse Endpoints List
      const rawEps = cfg.endpoints || {};
      eps = Object.keys(rawEps).map(name => {
        const ep = rawEps[name];
        return {
          n: name,
          u: ep.base_url || 'https://',
          w: ep.weight || 50,
          f: ep.format || 'anthropic',
          prefix: ep.model_prefix || '',
          key: ep.api_key || ''
        };
      });

      // Parse Models & Groups
      const rawGroups = cfg.model_groups || {};
      mods = Object.keys(rawGroups).map(name => {
        const group = rawGroups[name];
        const endpointsSet = new Set();
        if (group.models) {
          group.models.forEach(m => {
            if (m.endpoints) m.endpoints.forEach(e => endpointsSet.add(e));
          });
        }
        return {
          n: name,
          e: Array.from(endpointsSet),
          fb: group.fallback_to || ''
        };
      });

      // Fallback to old models format if model_groups is empty
      if (mods.length === 0 && cfg.models) {
        mods = Object.keys(cfg.models).map(name => {
          return {
            n: name,
            e: cfg.models[name] || [],
            fb: ''
          };
        });
      }

      // Parse Aliases
      const rawAls = cfg.aliases || {};
      als = Object.keys(rawAls).map(name => {
        return {
          n: name,
          t: rawAls[name] || ''
        };
      });

      // Parse Failover & Breaker & Health
      if (cfg.failover) {
        document.getElementById('cfg-retries').value = cfg.failover.max_retries || 3;
        document.getElementById('cfg-delay').value = fmtDuration(cfg.failover.retry_delay);
      }
      if (cfg.circuit_breaker) {
        document.getElementById('cfg-cb-fail').value = cfg.circuit_breaker.failure_threshold || 3;
        document.getElementById('cfg-cb-timeout').value = fmtDuration(cfg.circuit_breaker.timeout);
      }
      if (cfg.health_check) {
        document.getElementById('cfg-hc-enabled').value = String(cfg.health_check.enabled);
        document.getElementById('cfg-hc-interval').value = fmtDuration(cfg.health_check.interval);
      }
    } else {
      throw new Error(data.error || 'Server returned unsuccessful');
    }
  } catch (err) {
    console.warn('Could not load existing config.yaml (using default presets):', err.message);
    eps = JSON.parse(JSON.stringify(DEFAULT_EPS));
    mods = JSON.parse(JSON.stringify(DEFAULT_MODS));
    als = JSON.parse(JSON.stringify(DEFAULT_ALS));
  }

  // Initial visual render
  renderEndpoints();
  if (window.updateRoutingTelemetry) window.updateRoutingTelemetry();
  renderModels();
  renderAliases();
  generateConfigYaml();
  if (window.populatePlaygroundModels) window.populatePlaygroundModels();
  if (window.renderBackupList) window.renderBackupList();
  if (window.detectOSAndSync) window.detectOSAndSync();
  if (window.initAudioBtnState) window.initAudioBtnState();
}

window.renderEndpoints = function() {
  const container = document.getElementById('endpoints-list');
  if (!container) return;
  
  let html = '';
  eps.forEach((e, i) => {
    html += '<div class="ep-card" data-index="' + i + '">';
    html += '  <div class="ep-card-head">';
    html += '    <span class="ep-card-num">#' + (i + 1) + '</span>';
    html += '    <input type="text" class="ep-card-name" value="' + esc(e.n) + '" oninput="updateEpField(' + i + ', \'n\', this.value)" placeholder="ชื่อ Endpoint">';
    html += '    <button type="button" class="ep-card-del" onclick="deleteEndpoint(' + i + ')" title="ลบคู่สาย"><iconify-icon icon="tabler:trash"></iconify-icon></button>';
    html += '  </div>';
    html += '  <div class="ep-card-body">';
    html += '    <div class="ep-field">';
    html += '      <label>Base URL</label>';
    html += '      <input type="text" value="' + esc(e.u) + '" oninput="updateEpField(' + i + ', \'u\', this.value)" placeholder="https://api.example.com">';
    html += '    </div>';
    html += '    <div class="ep-field-row">';
    html += '      <div class="ep-field">';
    html += '        <label>Weight (1-100)</label>';
    html += '        <input type="number" value="' + e.w + '" min="1" max="100" oninput="updateEpField(' + i + ', \'w\', parseInt(this.value) || 50)">';
    html += '      </div>';
    html += '      <div class="ep-field">';
    html += '        <label>Format</label>';
    html += '        <select onchange="updateEpField(' + i + ', \'f\', this.value)">';
    html += '          <option value="anthropic"' + (e.f === 'anthropic' ? ' selected' : '') + '>Anthropic</option>';
    html += '          <option value="openai"' + (e.f === 'openai' ? ' selected' : '') + '>OpenAI</option>';
    html += '        </select>';
    html += '      </div>';
    html += '      <div class="ep-field">';
    html += '        <label>Model Prefix</label>';
    html += '        <input type="text" value="' + esc(e.prefix) + '" oninput="updateEpField(' + i + ', \'prefix\', this.value)" placeholder="เช่น aws/">';
    html += '      </div>';
    html += '    </div>';
    html += '    <div class="ep-field">';
    html += '      <label>API Key</label>';
    html += '      <input type="password" value="' + esc(e.key) + '" oninput="updateEpField(' + i + ', \'key\', this.value)" placeholder="ปล่อยว่างเพื่อโหลดอัตโนมัติจาก ${MAXPLUS_API_KEY}">';
    html += '    </div>';
    html += '  </div>';
    html += '</div>';
  });
  
  container.innerHTML = html;
  if (window.buildNetworkTopologySVG) window.buildNetworkTopologySVG();
}

window.updateEpField = function(index, field, value) {
  if (!eps[index]) return;
  const oldName = eps[index].n;
  eps[index][field] = value;
  
  // Keep chip lists synced if endpoint name is modified
  if (field === 'n' && oldName !== value) {
    mods.forEach(m => {
      const pos = m.e.indexOf(oldName);
      if (pos >= 0) m.e[pos] = value;
    });
    renderModels();
  }
  generateConfigYaml();
}

window.addNewEndpoint = function() {
  eps.push({ n: 'custom-ep-' + (eps.length + 1), u: 'https://api.example.com', w: 80, f: 'anthropic', prefix: '', key: '' });
  renderEndpoints();
  renderModels();
  generateConfigYaml();
}

window.deleteEndpoint = function(index) {
  const name = eps[index].n;
  eps.splice(index, 1);
  // Clear deleted endpoint references from model group mappings
  mods.forEach(m => {
    m.e = m.e.filter(ep => ep !== name);
  });
  renderEndpoints();
  renderModels();
  generateConfigYaml();
}

window.renderModels = function() {
  const container = document.getElementById('models-list');
  if (!container) return;
  
  let html = '';
  mods.forEach((m, mi) => {
    html += '<div class="mr" data-index="' + mi + '">';
    html += '  <div class="mr-name">' + esc(m.n) + '</div>';
    html += '  <div class="mr-chips">';
    eps.forEach(ep => {
      const isLinked = m.e.includes(ep.n);
      html += '    <span class="chip' + (isLinked ? ' on' : '') + '" onclick="toggleModelEp(' + mi + ', \'' + esc(ep.n) + '\')">' + esc(ep.n) + '</span>';
    });
    html += '  </div>';
    html += '  <input type="text" class="mr-fb" value="' + esc(m.fb) + '" oninput="updateModelFb(' + mi + ', this.value)" placeholder="fallback -> model" title="ชื่อโมเดลสำรอง">';
    html += '  <button type="button" class="mr-del" onclick="deleteModel(' + mi + ')" title="ลบโมเดล"><iconify-icon icon="tabler:x"></iconify-icon></button>';
    html += '</div>';
  });
  
  container.innerHTML = html;
}

window.toggleModelEp = function(modelIndex, epName) {
  if (!mods[modelIndex]) return;
  const list = mods[modelIndex].e;
  const pos = list.indexOf(epName);
  if (pos >= 0) {
    list.splice(pos, 1);
  } else {
    list.push(epName);
  }
  renderModels();
  generateConfigYaml();
}

window.updateModelFb = function(modelIndex, val) {
  if (mods[modelIndex]) {
    mods[modelIndex].fb = val.trim();
    generateConfigYaml();
  }
}

window.addNewModel = function() {
  const input = document.getElementById('new-model-name');
  if (!input) return;
  const name = input.value.trim();
  if (!name) return;
  
  if (mods.some(m => m.n === name)) {
    input.focus();
    return;
  }
  
  const initialEps = eps.length > 0 ? [eps[0].n] : [];
  mods.push({ n: name, e: initialEps, fb: '' });
  input.value = '';
  renderModels();
  generateConfigYaml();
}

window.deleteModel = function(index) {
  mods.splice(index, 1);
  renderModels();
  generateConfigYaml();
}

window.renderAliases = function() {
  const container = document.getElementById('aliases-list');
  if (!container) return;
  
  let html = '';
  als.forEach((a, ai) => {
    html += '<div class="ar" data-index="' + ai + '">';
    html += '  <input type="text" value="' + esc(a.n) + '" oninput="updateAliasField(' + ai + ', \'n\', this.value)" placeholder="ชื่อย่อ" style="max-width:120px">';
    html += '  <span style="color: var(--dim); margin: 0 4px;">&rarr;</span>';
    html += '  <input type="text" value="' + esc(a.t) + '" oninput="updateAliasField(' + ai + ', \'t\', this.value)" placeholder="โมเดลหลัก">';
    html += '  <button type="button" class="ar-del" onclick="deleteAlias(' + ai + ')" title="ลบ Alias"><iconify-icon icon="tabler:x"></iconify-icon></button>';
    html += '</div>';
  });
  
  container.innerHTML = html;
}

window.updateAliasField = function(index, field, val) {
  if (als[index]) {
    als[index][field] = val.trim();
    generateConfigYaml();
  }
}

window.addNewAlias = function() {
  const nameInput = document.getElementById('new-alias-name');
  const targetInput = document.getElementById('new-alias-target');
  if (!nameInput || !targetInput) return;
  const name = nameInput.value.trim();
  const target = targetInput.value.trim();
  if (!name || !target) return;
  
  als.push({ n: name, t: target });
  nameInput.value = '';
  targetInput.value = '';
  renderAliases();
  generateConfigYaml();
}

window.deleteAlias = function(index) {
  als.splice(index, 1);
  renderAliases();
  generateConfigYaml();
}

window.generateConfigYaml = function() {
  const listen = document.getElementById('cfg-listen').value.trim() || '127.0.0.1:8080';
  const loglevel = document.getElementById('cfg-loglevel').value || 'info';
  const user = document.getElementById('cfg-user').value.trim() || 'admin';
  const pass = document.getElementById('cfg-pass').value.trim() || 'adminpassword';
  
  const retries = document.getElementById('cfg-retries').value || '3';
  const delay = document.getElementById('cfg-delay').value.trim() || '100ms';
  const cbFail = document.getElementById('cfg-cb-fail').value || '3';
  const cbTimeout = document.getElementById('cfg-cb-timeout').value.trim() || '30s';
  const hcEnabled = document.getElementById('cfg-hc-enabled').value === 'true';
  const hcInterval = document.getElementById('cfg-hc-interval').value.trim() || '30s';
  
  const lines = [
    '# ──────────────────────────────────────────────',
    '# MaxPlus Relay — config.yaml (Visual Generated)',
    '# ──────────────────────────────────────────────',
    '',
    'server:',
    '  listen: "' + listen + '"',
    '  username: "' + user + '"',
    '  password: "' + pass + '"',
    '',
    'logging:',
    '  level: "' + loglevel + '"',
    '  file: "logs/relay.log"',
    '',
    'endpoints:'
  ];

  eps.forEach(e => {
    lines.push('  ' + e.n + ':');
    lines.push('    base_url: "' + e.u + '"');
    lines.push('    weight: ' + e.w);
    if (e.prefix) lines.push('    model_prefix: "' + e.prefix + '"');
    if (e.key) {
      lines.push('    api_key: "' + e.key + '"');
    } else {
      lines.push('    api_key: "${MAXPLUS_API_KEY}"');
    }
    if (e.f !== 'anthropic') lines.push('    format: "' + e.f + '"');
  });

  const hasFallback = mods.some(m => m.fb);
  if (hasFallback) {
    lines.push('');
    lines.push('model_groups:');
    mods.forEach(m => {
      lines.push('  ' + m.n + ':');
      lines.push('    models:');
      m.e.forEach(epName => {
        const epObj = eps.find(ep => ep.n === epName);
        const prefix = epObj ? epObj.prefix : '';
        const nameWithPrefix = prefix ? prefix + m.n : m.n;
        lines.push('      - name: "' + nameWithPrefix + '"');
        lines.push('        endpoints: [' + epName + ']');
      });
      if (m.fb) lines.push('    fallback_to: "' + m.fb + '"');
    });
  } else {
    lines.push('');
    lines.push('models:');
    mods.forEach(m => {
      lines.push('  ' + m.n + ': [' + m.e.join(', ') + ']');
    });
  }

  if (als.length > 0) {
    lines.push('');
    lines.push('aliases:');
    als.forEach(a => {
      lines.push('  ' + a.n + ': ' + a.t);
    });
  }

  lines.push('');
  lines.push('failover:');
  lines.push('  max_retries: ' + retries);
  lines.push('  retry_delay: ' + delay);
  lines.push('');
  lines.push('circuit_breaker:');
  lines.push('  failure_threshold: ' + cbFail);
  lines.push('  timeout: ' + cbTimeout);
  lines.push('');
  lines.push('health_check:');
  lines.push('  enabled: ' + hcEnabled);
  lines.push('  interval: ' + hcInterval);

  const yaml = lines.join('\n') + '\n';
  const out = document.getElementById('config-yaml-output');
  if (out) out.textContent = yaml;
}

window.saveServerConfig = async function() {
  const yamlContent = document.getElementById('config-yaml-output').textContent;
  if (!yamlContent) return;
  
  const applyBtn = document.querySelector('.save-apply-btn');
  const origHTML = applyBtn.innerHTML;
  applyBtn.disabled = true;
  applyBtn.innerHTML = '<iconify-icon icon="tabler:loader" class="tab-icon spin"></iconify-icon> Saving...';
  
  try {
    const response = await fetch('/ui/save-config', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ config: yamlContent })
    });
    const data = await response.json();
    
    if (data.success) {
      if (window.playAudioSynth) window.playAudioSynth('chime');
      applyBtn.style.background = 'var(--green)';
      applyBtn.innerHTML = '<iconify-icon icon="tabler:check"></iconify-icon> Applied Successfully!';
      setTimeout(() => {
        applyBtn.disabled = false;
        applyBtn.style.background = '';
        applyBtn.innerHTML = origHTML;
      }, 2500);
    } else {
      throw new Error(data.error || "Failed to save");
    }
  } catch (err) {
    applyBtn.style.background = 'var(--red)';
    applyBtn.innerHTML = '❌ Error: ' + err.message;
    setTimeout(() => {
      applyBtn.disabled = false;
      applyBtn.style.background = '';
      applyBtn.innerHTML = origHTML;
    }, 3000);
  }
}

/* ================= METRICS PLOTTING CHART ================= */
function drawChart(){
  const canvas=document.getElementById('metrics-chart');
  if(!canvas) return;
  const ctx=canvas.getContext('2d');
  const dpr=window.devicePixelRatio||1;
  const rect=canvas.getBoundingClientRect();
  canvas.width=rect.width*dpr; canvas.height=rect.height*dpr; ctx.scale(dpr,dpr);
  const width=rect.width, height=rect.height;
  ctx.clearRect(0,0,width,height);
  if(requestHistory.length===0){ctx.fillStyle='rgba(255,255,255,0.15)';ctx.font='12px var(--font)';ctx.textAlign='center';ctx.fillText('Waiting for traffic to plot latency...', width/2, height/2);return;}
  let maxLat=Math.max(...requestHistory.map(d=>d.latency)); if(maxLat<500) maxLat=500;
  const paddingLeft=45,paddingRight=15,paddingTop=15,paddingBottom=20;
  const chartWidth=width-paddingLeft-paddingRight, chartHeight=height-paddingTop-paddingBottom;
  ctx.strokeStyle='rgba(255,255,255,0.05)'; ctx.lineWidth=1;
  for(let i=0;i<=3;i++){const y=paddingTop+(chartHeight*i/3); ctx.beginPath(); ctx.moveTo(paddingLeft,y); ctx.lineTo(width-paddingRight,y); ctx.stroke(); ctx.fillStyle='var(--dim)'; ctx.font='10px var(--font-mono)'; ctx.textAlign='right'; const val=Math.round(maxLat-(maxLat*i/3)); ctx.fillText(val+' ms', paddingLeft-8, y+4);}
  ctx.strokeStyle='rgba(255,255,255,0.1)'; ctx.beginPath(); ctx.moveTo(paddingLeft,height-paddingBottom); ctx.lineTo(width-paddingRight,height-paddingBottom); ctx.stroke();
  const points=[]; const barWidth=Math.max(2,(chartWidth/maxDataPoints)-4);
  for(let i=0;i<requestHistory.length;i++){const d=requestHistory[i]; const x=paddingLeft+(chartWidth*i/(maxDataPoints-1)); const y=height-paddingBottom-(chartHeight*d.latency/maxLat); points.push({x,y,success:d.success}); ctx.fillStyle=d.success?'rgba(16, 185, 129, 0.15)':'rgba(239, 68, 68, 0.25)'; ctx.fillRect(x-barWidth/2,y,barWidth,height-paddingBottom-y);}
  
  if(points.length>1){
    ctx.beginPath();
    ctx.moveTo(points[0].x, height - paddingBottom);
    ctx.lineTo(points[0].x, points[0].y);
    for(let i=1;i<points.length;i++){
      const xc=(points[i].x+points[i-1].x)/2;
      const yc=(points[i].y+points[i-1].y)/2;
      ctx.quadraticCurveTo(points[i-1].x,points[i-1].y,xc,yc);
    }
    ctx.lineTo(points[points.length-1].x, height - paddingBottom);
    ctx.closePath();
    const areaGrad = ctx.createLinearGradient(0, paddingTop, 0, height - paddingBottom);
    areaGrad.addColorStop(0, 'rgba(6, 182, 212, 0.25)');
    areaGrad.addColorStop(1, 'rgba(6, 182, 212, 0.0)');
    ctx.fillStyle = areaGrad;
    ctx.fill();

    ctx.beginPath();
    ctx.moveTo(points[0].x,points[0].y);
    for(let i=1;i<points.length;i++){
      const xc=(points[i].x+points[i-1].x)/2;
      const yc=(points[i].y+points[i-1].y)/2;
      ctx.quadraticCurveTo(points[i-1].x,points[i-1].y,xc,yc);
    }
    ctx.strokeStyle='var(--cyan)';
    ctx.lineWidth=2.5;
    ctx.shadowColor='var(--cyan)';
    ctx.shadowBlur=8;
    ctx.stroke();
    ctx.shadowBlur=0;
  }
  
  points.forEach(p=>{ctx.beginPath(); ctx.arc(p.x,p.y,4,0,2*Math.PI); ctx.fillStyle=p.success?'var(--green)':'var(--red)'; ctx.strokeStyle='rgba(255,255,255,0.8)'; ctx.lineWidth=1; ctx.fill(); ctx.stroke();});
}

function addLog(e){
  if(e.type===6){
    const insp = document.getElementById('inspector-feed');
    if(insp){
      const d = document.createElement('div');
      d.className = 'inspector-card';
      d.style.background = 'rgba(0,0,0,0.3)';
      d.style.border = '1px solid rgba(217,70,239,0.3)';
      d.style.borderRadius = '8px';
      d.style.padding = '12px';
      
      let payloadHTML = '<div style="color:var(--dim); font-size:11px; margin-top:8px;">[Empty Payload]</div>';
      if(e.payload) {
        try {
          const pjson = JSON.parse(e.payload);
          payloadHTML = '<pre style="background:rgba(0,0,0,0.5); padding:8px; border-radius:4px; overflow-x:auto; font-size:11px; color:#a5b4fc; margin-top:8px; border:1px solid rgba(255,255,255,0.05);">' + esc(JSON.stringify(pjson, null, 2)) + '</pre>';
        } catch(err) {
          payloadHTML = '<pre style="background:rgba(0,0,0,0.5); padding:8px; border-radius:4px; overflow-x:auto; font-size:11px; color:#a5b4fc; margin-top:8px; border:1px solid rgba(255,255,255,0.05);">' + esc(e.payload) + '</pre>';
        }
      }
      
      d.innerHTML = '<div style="display:flex; justify-content:space-between; align-items:center;"><span style="color:var(--magenta); font-weight:700; font-size:12px; font-family:var(--font-mono);"><iconify-icon icon="tabler:radar" style="vertical-align:middle;"></iconify-icon> INTERCEPTED REQUEST</span><span style="font-size:11px; color:var(--dim);">ID: ' + esc(e.request_id) + '</span></div><div style="font-size:12px; margin-top:6px; color:#fff;">' + esc(e.message) + '</div>' + payloadHTML;
      
      if(insp.children.length === 1 && insp.children[0].textContent.includes('Listening for incoming')) {
        insp.innerHTML = '';
      }
      insp.prepend(d);
      if(insp.children.length > 50) insp.lastChild.remove();
    }
    return;
  }
  if(e.type===1||e.type===2){requestHistory.push({time:new Date(e.time), latency:e.latency_ms||0, success:e.type===1}); if(requestHistory.length>maxDataPoints) requestHistory.shift(); setTimeout(drawChart,10);}
  // Feed heatmap
  if(e.type===0){
    var hr=new Date(e.time).getHours(); heatmapBuckets[hr]++; renderHeatmap();
    const inTok = e.message ? Math.round(e.message.length / 4) + 15 : 350;
    totalInputTokens += inTok;
    window.updateTelemetryUI(inTok, 0, 0, 0);
  }
  if(e.type===1){
    if (window.playAudioSynth) window.playAudioSynth('success');
    const outTok = e.message ? Math.round(e.message.length / 4) : 250;
    totalOutputTokens += outTok;
    let inRate = 3.0;
    let outRate = 15.0;
    const mName = (e.model || '').toLowerCase();
    if (mName.includes('opus')) { inRate = 15.0; outRate = 75.0; }
    else if (mName.includes('haiku')) { inRate = 0.25; outRate = 1.25; }
    else if (mName.includes('gpt-4') || mName.includes('gpt-3.5')) { inRate = 10.0; outRate = 30.0; }
    const inTok = e.message ? Math.round(e.message.length / 4) + 15 : 350;
    const reqCost = (inTok * inRate / 1e6) + (outTok * outRate / 1e6);
    totalEstimatedSpend += reqCost;
    window.updateTelemetryUI(0, outTok, reqCost, 0);
  }
  if(e.type===2){
    if (window.playAudioSynth) window.playAudioSynth('failure');
  }
  if(e.type===3 || e.type===4){
    totalBudgetSaved += 0.015;
    window.updateTelemetryUI(0, 0, 0, 0.015);
  }
  if(e.endpoint){
    if(!endpointRequestCounts[e.endpoint]) endpointRequestCounts[e.endpoint]=0;
    endpointRequestCounts[e.endpoint]++;
    window.updateRoutingTelemetry();
  }
  // Feed sparkline data per endpoint
  if((e.type===1||e.type===2) && e.endpoint){ if(!sparklineData[e.endpoint]) sparklineData[e.endpoint]=[]; sparklineData[e.endpoint].push({lat:e.latency_ms||0, ok:e.type===1}); if(sparklineData[e.endpoint].length>SPARK_MAX) sparklineData[e.endpoint].shift(); drawSparkline(e.endpoint); }
  const d=document.createElement('div'); d.className='log-entry'; const tag=TYPE[e.type]||'?'; let parts='<span class="time">'+fmtTime(e.time)+'</span>'; parts+='<span class="tag '+tag+'">'+tag+'</span>'; parts+='<span class="rid">['+esc((e.request_id||'').slice(0,6))+']</span>';
  if(e.type===0){parts+='<span class="model">'+esc(e.model||'')+'</span>'; if(e.streaming)parts+='<span class="detail">(streaming)</span>';} else if(e.type===1){parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>'; parts+='<span class="status-ok">'+esc(e.status||'')+'</span>'; if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>'; if(e.streaming)parts+='<span class="detail">(streamed)</span>';} else if(e.type===2){parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>'; if(e.status)parts+='<span class="status-err">'+esc(e.status)+'</span>'; if(e.message)parts+='<span class="detail">'+esc(e.message.slice(0,80))+'</span>'; if(e.latency_ms)parts+='<span class="latency">'+fmtLat(e.latency_ms)+'</span>';} else if(e.type===3){parts+='<span class="model">'+esc(e.message||'')+'</span>';} else if(e.type===4){parts+='<span class="ep-name">'+esc(e.endpoint||'')+'</span>'; parts+='<span class="detail">'+esc(e.message||'')+'</span>';} d.innerHTML=parts; logC.appendChild(d); while(logC.children.length>MAX_LOGS)logC.removeChild(logC.firstChild); 
  
  // Attach Drawer Open Handler
  d.onclick = () => { if (window.openLogDrawer) window.openLogDrawer(e); };
  
  // Apply filtering rules
  if (window.applySingleLogFilter) window.applySingleLogFilter(d);
  
  // Auto scroll
  const scrollChk = document.getElementById('log-autoscroll');
  if (!scrollChk || scrollChk.checked) {
    logC.scrollTop=logC.scrollHeight;
  }
}

window.clearInspector = function() {
  const insp = document.getElementById('inspector-feed');
  if(insp){
    insp.innerHTML = '<div style="text-align:center; padding:40px; color:var(--dim); font-size:12px; background:rgba(0,0,0,0.2); border:1px dashed rgba(255,255,255,0.05); border-radius:8px;"><iconify-icon icon="tabler:radar" style="font-size:32px; color:var(--magenta); opacity:0.5; margin-bottom:12px; animation:spin 4s linear infinite;"></iconify-icon><div>รอรับสัญญาณจราจรเข้า... (Listening for incoming API requests)</div></div>';
  }
}

function connectSSE(){const es=new EventSource('/ui/events'); const conn=document.getElementById('conn'); es.onopen=()=>{conn.className='connected';conn.textContent='● LIVE'}; es.onerror=()=>{conn.className='disconnected';conn.textContent='● DISCONNECTED'; es.close(); setTimeout(connectSSE,2000)}; es.onmessage=(ev)=>{try{addLog(JSON.parse(ev.data))}catch(e){}};}
let statsCache = null;
function pollStats(){fetch('/ui/stats').then(r=>r.json()).then(s=>{statsCache=s; document.getElementById('s-req').textContent=s.total_requests; document.getElementById('s-ok').textContent=s.total_success; document.getElementById('s-fail').textContent=s.total_failures; document.getElementById('s-lat').textContent=s.avg_latency_ms?fmtLat(s.avg_latency_ms):'-'; document.getElementById('s-up').textContent=fmtUp(s.uptime_seconds); document.getElementById('s-streams').textContent=s.active_streams ?? 0; renderBreakdown(s.event_breakdown || {}); drawDonutChart(s); updateCommandBar(s);}).catch(()=>{});}
function renderBreakdown(breakdown){const el=document.getElementById('event-breakdown'); if(!el) return; const order=['request','success','failure','fallback','skip','health_change']; el.innerHTML=order.map(k=>'<div class="break-item"><span>'+k.replace('_',' ')+'</span><strong>'+(breakdown[k]||0)+'</strong></div>').join('');}
function pollHealth(){fetch('/ui/health').then(r=>r.json()).then(eps=>{const c=document.getElementById('ep-list'); var healthyCount=0; c.innerHTML=eps.map(e=>{ if(e.status==='HEALTHY' && !simulatedOutages.includes(e.id)) healthyCount++; const isSimulated = simulatedOutages.includes(e.id); const cardClass = 'ep' + (isSimulated ? ' simulated-outage-active' : ''); const statusLabel = isSimulated ? 'OUTAGE SIM' : esc(e.status); return '<div class="'+cardClass+'"><div><div class="name">'+esc(e.id)+'</div><div class="meta">'+(e.latency_ms>0?e.latency_ms+' ms':'--')+' · '+esc(e.circuit)+' · '+esc(e.format)+' · w'+esc(String(e.weight))+'</div><div class="meta">'+esc(e.base_url)+' / '+esc(e.prefix||'-')+' · '+(e.available ? 'available' : 'unavailable')+'</div><div style="margin-top:6px;"><label style="display:inline-flex; align-items:center; gap:6px; font-size:10.5px; color:var(--dim); cursor:pointer; font-family:var(--font-mono);"><input type="checkbox" '+(isSimulated ? 'checked' : '')+' onchange="toggleSimulateOutage(\''+esc(e.id)+'\', this.checked)" style="accent-color:var(--magenta)"> 🔌 ปิดสายจำลอง (Outage Sim)</label></div></div><canvas class="ep-sparkline" id="spark-'+esc(e.id)+'" width="80" height="28"></canvas><div class="status '+ (isSimulated ? 'DEGRADED' : esc(e.status)) +'">'+statusLabel+'</div></div>';}).join(''); var cmdEps=document.getElementById('cmd-eps'); if(cmdEps) cmdEps.textContent=healthyCount+'/'+eps.length; Object.keys(sparklineData).forEach(function(epId){ drawSparkline(epId); });}).catch(()=>{});}

// Dynamic Model Loading from Relay Config / Upstream
async function loadAssistantModels() {
  try {
    const response = await fetch('/v1/models');
    if (!response.ok) return;
    const res = await response.json();
    if (res.data && res.data.length > 0) {
      const select = document.getElementById('assistant-model');
      if (select) {
        const uniqueModels = [];
        res.data.forEach(m => {
          if (!uniqueModels.some(um => um.id === m.id)) {
            uniqueModels.push(m);
          }
        });
        select.innerHTML = uniqueModels.map(m => '<option value="'+esc(m.id)+'">'+esc(m.display_name || m.id)+'</option>').join('');
      }
    }
  } catch (err) {
    console.error("Failed to load models for assistant:", err);
  }
}

connectSSE(); pollStats(); pollHealth(); loadAssistantModels(); setInterval(pollStats,3000); setInterval(pollHealth,5000); setTimeout(drawChart,200); initHeatmap();

/* ================= DONUT CHART ================= */
function drawDonutChart(stats) {
  var canvas = document.getElementById('donut-chart');
  if (!canvas) return;
  var ctx = canvas.getContext('2d');
  var dpr = window.devicePixelRatio || 1;
  var size = 180;
  canvas.width = size * dpr; canvas.height = size * dpr;
  canvas.style.width = size + 'px'; canvas.style.height = size + 'px';
  ctx.scale(dpr, dpr);
  ctx.clearRect(0, 0, size, size);

  var bd = stats.event_breakdown || {};
  var success = bd.success || 0;
  var failure = bd.failure || 0;
  var fallback = bd.fallback || 0;
  var skip = bd.skip || 0;
  var total = success + failure + fallback + skip;
  if (total === 0) { total = 1; success = 1; }

  var segments = [
    { val: success, color: 'var(--green)', raw: '#10b981', label: 'Success' },
    { val: failure, color: 'var(--red)', raw: '#ef4444', label: 'Failure' },
    { val: fallback, color: 'var(--yellow)', raw: '#f59e0b', label: 'Fallback' },
    { val: skip, color: 'var(--dim)', raw: '#6b7280', label: 'Skip' }
  ];

  var cx = size/2, cy = size/2, r = 68, lineW = 14;
  var startAngle = -Math.PI/2;

  segments.forEach(function(seg) {
    if (seg.val <= 0) return;
    var sliceAngle = (seg.val / total) * 2 * Math.PI;
    ctx.beginPath();
    ctx.arc(cx, cy, r, startAngle, startAngle + sliceAngle);
    ctx.strokeStyle = seg.raw;
    ctx.lineWidth = lineW;
    ctx.lineCap = 'round';
    ctx.shadowColor = seg.raw;
    ctx.shadowBlur = 10;
    ctx.stroke();
    ctx.shadowBlur = 0;
    startAngle += sliceAngle;
  });

  // Track ring background
  ctx.beginPath();
  ctx.arc(cx, cy, r, 0, 2 * Math.PI);
  ctx.strokeStyle = 'rgba(255,255,255,0.04)';
  ctx.lineWidth = lineW;
  ctx.lineCap = 'butt';
  ctx.stroke();

  // Center text
  var pct = Math.round((success / total) * 100);
  var centerEl = document.getElementById('donut-center');
  if (centerEl) { centerEl.textContent = pct + '%'; if(pct >= 90) centerEl.style.color='var(--green)'; else if(pct >= 70) centerEl.style.color='var(--yellow)'; else centerEl.style.color='var(--red)'; }

  // Legend
  var legendEl = document.getElementById('donut-legend');
  if (legendEl) {
    legendEl.innerHTML = segments.filter(function(s){return s.val>0;}).map(function(s) {
      return '<div class="donut-legend-item"><span class="donut-legend-dot" style="background:'+s.raw+';"></span>'+s.label+': '+s.val+'</div>';
    }).join('');
  }
}

/* ================= SPARKLINE DRAWER ================= */
function drawSparkline(epId) {
  var canvas = document.getElementById('spark-' + epId);
  if (!canvas || !sparklineData[epId] || sparklineData[epId].length < 2) return;
  var ctx = canvas.getContext('2d');
  var dpr = window.devicePixelRatio || 1;
  var w = 80, h = 28;
  canvas.width = w * dpr; canvas.height = h * dpr;
  canvas.style.width = w + 'px'; canvas.style.height = h + 'px';
  ctx.scale(dpr, dpr);
  ctx.clearRect(0, 0, w, h);

  var data = sparklineData[epId];
  var maxLat = Math.max.apply(null, data.map(function(d){return d.lat;}));
  if (maxLat < 100) maxLat = 100;

  var points = data.map(function(d, i) {
    return { x: (i / (SPARK_MAX - 1)) * w, y: h - (d.lat / maxLat) * (h - 4) - 2, ok: d.ok };
  });

  // Area fill
  ctx.beginPath();
  ctx.moveTo(points[0].x, h);
  points.forEach(function(p) { ctx.lineTo(p.x, p.y); });
  ctx.lineTo(points[points.length-1].x, h);
  ctx.closePath();
  var grad = ctx.createLinearGradient(0, 0, 0, h);
  grad.addColorStop(0, 'rgba(6,182,212,0.2)');
  grad.addColorStop(1, 'rgba(6,182,212,0)');
  ctx.fillStyle = grad;
  ctx.fill();

  // Line
  ctx.beginPath();
  ctx.moveTo(points[0].x, points[0].y);
  for (var i = 1; i < points.length; i++) {
    var xc = (points[i].x + points[i-1].x) / 2;
    var yc = (points[i].y + points[i-1].y) / 2;
    ctx.quadraticCurveTo(points[i-1].x, points[i-1].y, xc, yc);
  }
  ctx.strokeStyle = '#06b6d4';
  ctx.lineWidth = 1.5;
  ctx.stroke();

  // Last point dot
  var last = points[points.length-1];
  ctx.beginPath();
  ctx.arc(last.x, last.y, 2.5, 0, 2 * Math.PI);
  ctx.fillStyle = last.ok ? '#10b981' : '#ef4444';
  ctx.fill();
}

/* ================= 24H HEATMAP ================= */
function initHeatmap() {
  var container = document.getElementById('heatmap-container');
  if (!container) return;
  var html = '';
  for (var i = 0; i < 24; i++) {
    html += '<div class="heatmap-cell" id="hm-' + i + '"><div class="heatmap-tooltip">' + String(i).padStart(2,'0') + ':00 — 0 reqs</div></div>';
  }
  container.innerHTML = html;
}

function renderHeatmap() {
  var maxVal = Math.max.apply(null, heatmapBuckets);
  if (maxVal < 1) maxVal = 1;
  for (var i = 0; i < 24; i++) {
    var cell = document.getElementById('hm-' + i);
    if (!cell) continue;
    var intensity = heatmapBuckets[i] / maxVal;
    var r, g, b;
    if (intensity < 0.33) {
      r = Math.round(6 + intensity * 3 * (6-6));
      g = Math.round(182 * intensity * 3);
      b = Math.round(212 * intensity * 3);
    } else if (intensity < 0.66) {
      var t = (intensity - 0.33) / 0.33;
      r = Math.round(6 + t * (217-6));
      g = Math.round(182 - t * (182-70));
      b = Math.round(212 - t * (212-239));
    } else {
      var t2 = (intensity - 0.66) / 0.34;
      r = Math.round(217 + t2 * (239-217));
      g = Math.round(70 - t2 * (70-68));
      b = Math.round(239 - t2 * (239-68));
    }
    cell.style.background = 'rgba(' + r + ',' + g + ',' + b + ',' + (0.15 + intensity * 0.7) + ')';
    if (intensity > 0.5) cell.style.boxShadow = '0 0 8px rgba(' + r + ',' + g + ',' + b + ',0.3)';
    else cell.style.boxShadow = 'none';
    var tooltip = cell.querySelector('.heatmap-tooltip');
    if (tooltip) tooltip.textContent = String(i).padStart(2,'0') + ':00 — ' + heatmapBuckets[i] + ' reqs';
  }
}

/* ================= COMMAND BAR UPDATE ================= */
function updateCommandBar(stats) {
  var latEl = document.getElementById('cmd-latency');
  var succEl = document.getElementById('cmd-success');
  var reqsEl = document.getElementById('cmd-reqs');
  var upEl = document.getElementById('cmd-uptime');
  if (latEl) latEl.textContent = stats.avg_latency_ms ? fmtLat(stats.avg_latency_ms) : '--';
  if (reqsEl) reqsEl.textContent = stats.total_requests || 0;
  if (upEl) upEl.textContent = fmtUp(stats.uptime_seconds);
  if (succEl && stats.total_requests > 0) {
    var pct = Math.round((stats.total_success / stats.total_requests) * 100);
    succEl.textContent = pct + '%';
    if (pct >= 90) { succEl.className = 'cmd-val green'; }
    else if (pct >= 70) { succEl.className = 'cmd-val'; succEl.style.color = 'var(--yellow)'; }
    else { succEl.className = 'cmd-val red'; }
  }
}

window.runBenchmark = async function() {
  const btn = document.getElementById('btn-benchmark');
  const origHTML = btn.innerHTML;
  btn.disabled = true;
  btn.innerHTML = '<iconify-icon icon="tabler:loader" class="tab-icon spin"></iconify-icon> Benchmarking...';
  
  // Set all cards to pulsing state
  const cards = document.querySelectorAll('.ep');
  cards.forEach(c => c.classList.add('pulsing'));
  
  try {
    const response = await fetch('/ui/health/check', { method: 'POST' });
    if (!response.ok) throw new Error('Benchmark server error');
    const data = await response.json();
    
    if (data.success && data.results) {
      pollHealth(); // Refresh stats in pool
      
      // Delay slightly for smooth transitions
      setTimeout(() => {
        cards.forEach(c => {
          c.classList.remove('pulsing');
          const nameEl = c.querySelector('.name');
          if (!nameEl) return;
          const name = nameEl.textContent.trim();
          
          const result = data.results.find(r => r.id === name);
          if (result) {
            if (result.status === 'HEALTHY') {
              c.classList.add('flashing-healthy');
            } else {
              c.classList.add('flashing-down');
            }
            // Remove flash animation class after animation runs
            setTimeout(() => {
              c.classList.remove('flashing-healthy', 'flashing-down');
            }, 2000);
          }
        });
      }, 300);
    }
  } catch (err) {
    console.error('Benchmarking failed:', err);
  } finally {
    btn.disabled = false;
    btn.innerHTML = origHTML;
  }
}

window.toggleTraceView = function() {
  const container = document.getElementById('assistant-trace-container');
  if (container) {
    container.classList.toggle('collapsed');
  }
}

window.pollRequestTrace = async function(reqId) {
  const stepsContainer = document.getElementById('assistant-trace-steps');
  const traceBox = document.getElementById('assistant-trace-container');
  if (!stepsContainer) return;
  
  // Start loading indicator
  stepsContainer.innerHTML = '<div style="color:var(--dim);font-size:11px;text-align:center;padding:8px 0;"><iconify-icon icon="tabler:loader" class="spin" style="margin-right:4px;vertical-align:middle;"></iconify-icon> กำลังดึงรหัส Failover Hops Trace [' + reqId + ']...</div>';
  traceBox.classList.remove('collapsed');
  
  try {
    // Poll the backend 3 times with a short gap since SSE events may take a brief moment to write
    let data = null;
    for (let attempts = 0; attempts < 3; attempts++) {
      const response = await fetch('/ui/request-trace?id=' + reqId);
      if (!response.ok) break;
      data = await response.json();
      if (data.success && data.events && data.events.length > 1) {
        break;
      }
      await new Promise(r => setTimeout(r, 400));
    }
    
    if (data && data.success && data.events && data.events.length > 0) {
      let html = '';
      data.events.forEach(ev => {
        let stepClass = 'step-req';
        let label = 'REQ';
        let detail = '';
        
        if (ev.type === 0) {
          stepClass = 'step-req';
          label = 'REQ';
          detail = 'โมเดลที่เรียก: <span style="color:var(--magenta)">' + esc(ev.model) + '</span> ' + (ev.streaming ? '(streaming)' : '');
        } else if (ev.type === 1) {
          stepClass = 'step-ok';
          label = 'OK';
          detail = 'เชื่อมต่อสำเร็จที่คู่สาย <span style="color:var(--blue)">' + esc(ev.endpoint) + '</span> ความเร็ว: <span style="color:var(--yellow)">' + ev.latency_ms + 'ms</span>';
        } else if (ev.type === 2) {
          stepClass = 'step-fail';
          label = 'FAIL';
          detail = 'คู่สายหลักล้มเหลว <span style="color:var(--red)">' + esc(ev.endpoint) + '</span> โค้ด: ' + (ev.status || 'timeout') + ' - ' + esc(ev.message);
        } else if (ev.type === 3) {
          stepClass = 'step-fallback';
          label = 'FALLBACK';
          detail = 'สลับสายล้มเหลวข้ามไปเรียกโมเดลสำรอง: <span style="color:var(--yellow)">' + esc(ev.message) + '</span>';
        } else if (ev.type === 4) {
          stepClass = 'step-fail';
          label = 'SKIP';
          detail = 'ข้ามคู่สาย <span style="color:var(--dim)">' + esc(ev.endpoint) + '</span> เนื่องจาก Circuit Breaker เปิดล็อกสายชั่วคราว';
        }
        
        html += '<div class="trace-step ' + stepClass + '">';
        html += '  <span class="t-time">' + fmtTime(ev.time) + '</span>';
        html += '  <span class="t-label ' + label.toLowerCase() + '">' + label + '</span>';
        html += '  <span>' + detail + '</span>';
        html += '</div>';
      });
      stepsContainer.innerHTML = html;
    } else {
      stepsContainer.innerHTML = '<div style="color:var(--dim);font-size:11px;text-align:center;padding:8px 0;">ไม่พบข้อมูล Failover Hops ในคลังเหตุการณ์ของ Request [' + reqId + ']</div>';
    }
  } catch (err) {
    stepsContainer.innerHTML = '<div style="color:var(--red);font-size:11px;text-align:center;padding:8px 0;">ล้มเหลวในการเชื่อมโยง trace: ' + esc(err.message) + '</div>';
  }
}

window.runQuickTest = async function() {
  var btn = document.getElementById('btn-quicktest');
  var card = document.getElementById('test-card');
  var resultEl = document.getElementById('quicktest-result');
  var origHTML = btn.innerHTML;
  
  btn.disabled = true;
  btn.innerHTML = '<iconify-icon icon="tabler:loader" class="tab-icon spin"></iconify-icon> กำลังทดสอบ...';
  card.classList.add('testing');
  
  resultEl.innerHTML = '<div class="test-steps">' +
    '<div class="test-step active" id="ts-1"><span class="ts-dot"></span> กำลังส่งคำขอผ่าน Relay...</div>' +
    '<div class="test-step" id="ts-2"><span class="ts-dot"></span> รอคำตอบจาก AI...</div>' +
    '<div class="test-step" id="ts-3"><span class="ts-dot"></span> ตรวจสอบผลลัพธ์...</div>' +
    '</div>';
  
  var startTime = performance.now();
  var activeReqID = null;
  
  try {
    var hdrs = {
      'Content-Type': 'application/json',
      'anthropic-version': '2023-06-01'
    };
    if (apiKey) hdrs['x-api-key'] = apiKey;
    
    // Pick cheapest available model (prefer haiku)
    var testModel = 'claude-haiku-4-5';
    var modelSel = document.getElementById('assistant-model');
    if (modelSel && modelSel.options.length > 0) {
      var found = false;
      for (var i = 0; i < modelSel.options.length; i++) {
        if (modelSel.options[i].value.indexOf('haiku') >= 0) {
          testModel = modelSel.options[i].value;
          found = true;
          break;
        }
      }
      if (!found) testModel = modelSel.options[modelSel.options.length - 1].value;
    }
    
    var resp = await fetch('/v1/messages', {
      method: 'POST',
      headers: hdrs,
      body: JSON.stringify({
        model: testModel,
        max_tokens: 16,
        messages: [{role: 'user', content: 'Reply with only the word OK'}]
      })
    });
    
    activeReqID = resp.headers.get('X-Request-ID');
    
    document.getElementById('ts-1').classList.add('done');
    document.getElementById('ts-2').classList.add('active');
    
    var latency = Math.round(performance.now() - startTime);
    
    if (!resp.ok) {
      var errBody = await resp.text();
      throw new Error('HTTP ' + resp.status + ': ' + errBody.slice(0, 150));
    }
    
    var data = await resp.json();
    document.getElementById('ts-2').classList.add('done');
    document.getElementById('ts-3').classList.add('active');
    
    await new Promise(function(r) { setTimeout(r, 300); });
    document.getElementById('ts-3').classList.add('done');
    
    var content = (data.content && data.content[0] && data.content[0].text) || (data.choices && data.choices[0] && data.choices[0].message && data.choices[0].message.content) || 'No response body';
    var usedModel = data.model || testModel;
    
    card.classList.remove('testing');
    card.classList.add('test-success');
    
    var html = '<div class="test-result success">';
    html += '  <div class="test-result-banner"><iconify-icon icon="tabler:circle-check-filled" style="font-size:28px;"></iconify-icon> ระบบทำงานปกติ! Relay ส่งสัญญาณสำเร็จ</div>';
    html += '  <div class="test-result-grid">';
    html += '    <div class="test-metric"><span class="tm-label">⚡ Latency</span><span class="tm-value">' + fmtLat(latency) + '</span></div>';
    html += '    <div class="test-metric"><span class="tm-label">🤖 Model</span><span class="tm-value">' + esc(usedModel) + '</span></div>';
    html += '    <div class="test-metric"><span class="tm-label">📡 Request ID</span><span class="tm-value">' + esc((activeReqID || '').slice(0,12)) + '</span></div>';
    html += '    <div class="test-metric"><span class="tm-label">💬 AI Response</span><span class="tm-value">' + esc(content.slice(0, 60)) + '</span></div>';
    html += '  </div>';
    html += '</div>';
    
    if (activeReqID) {
      html += '<div class="test-trace" id="quicktest-trace"><div style="color:var(--dim);font-size:11px;text-align:center;padding:6px 0;"><iconify-icon icon="tabler:loader" class="spin" style="vertical-align:middle;margin-right:4px;"></iconify-icon> กำลังดึง Failover Hops...</div></div>';
    }
    
    resultEl.innerHTML = html;
    if (activeReqID) setTimeout(function() { loadQuickTestTrace(activeReqID); }, 500);
    setTimeout(function() { card.classList.remove('test-success'); }, 5000);
    
  } catch (err) {
    var latencyErr = Math.round(performance.now() - startTime);
    card.classList.remove('testing');
    card.classList.add('test-fail');
    
    var htmlErr = '<div class="test-result fail">';
    htmlErr += '  <div class="test-result-banner fail"><iconify-icon icon="tabler:circle-x-filled" style="font-size:28px;"></iconify-icon> ระบบขัดข้อง! ไม่สามารถส่งสัญญาณผ่าน Relay ได้</div>';
    htmlErr += '  <div class="test-result-grid">';
    htmlErr += '    <div class="test-metric"><span class="tm-label">⏱️ เวลาที่ใช้</span><span class="tm-value">' + fmtLat(latencyErr) + '</span></div>';
    htmlErr += '    <div class="test-metric fail"><span class="tm-label">❌ สาเหตุ</span><span class="tm-value">' + esc(err.message.slice(0, 150)) + '</span></div>';
    htmlErr += '  </div>';
    htmlErr += '  <div class="test-hint">💡 ตรวจสอบ: คีย์ API ถูกต้องหรือไม่? / Endpoint ปลายทางทำงานอยู่? / ลอง Run Latency Benchmark ก่อน</div>';
    htmlErr += '</div>';
    
    if (activeReqID) {
      htmlErr += '<div class="test-trace" id="quicktest-trace"><div style="color:var(--dim);font-size:11px;text-align:center;padding:6px 0;"><iconify-icon icon="tabler:loader" class="spin" style="vertical-align:middle;margin-right:4px;"></iconify-icon> กำลังดึง Failover Hops...</div></div>';
    }
    
    resultEl.innerHTML = htmlErr;
    if (activeReqID) setTimeout(function() { loadQuickTestTrace(activeReqID); }, 500);
    setTimeout(function() { card.classList.remove('test-fail'); }, 5000);
  } finally {
    btn.disabled = false;
    btn.innerHTML = origHTML;
  }
}

window.loadQuickTestTrace = async function(reqId) {
  var traceEl = document.getElementById('quicktest-trace');
  if (!traceEl) return;
  try {
    var traceData = null;
    for (var i = 0; i < 3; i++) {
      var tResp = await fetch('/ui/request-trace?id=' + reqId);
      if (!tResp.ok) break;
      traceData = await tResp.json();
      if (traceData.success && traceData.events && traceData.events.length > 1) break;
      await new Promise(function(r) { setTimeout(r, 400); });
    }
    if (traceData && traceData.success && traceData.events && traceData.events.length > 0) {
      var tHtml = '<div class="test-trace-title"><iconify-icon icon="tabler:route" style="color:var(--cyan);vertical-align:middle;margin-right:4px;"></iconify-icon> เส้นทางสัญญาณ (Failover Hops)</div>';
      traceData.events.forEach(function(ev) {
        var cls = 'step-req', lbl = 'REQ', dtl = '';
        if (ev.type === 0) { cls='step-req'; lbl='REQ'; dtl=esc(ev.model||''); }
        else if (ev.type === 1) { cls='step-ok'; lbl='OK'; dtl=esc(ev.endpoint||'') + ' — ' + (ev.latency_ms||0) + 'ms'; }
        else if (ev.type === 2) { cls='step-fail'; lbl='FAIL'; dtl=esc(ev.endpoint||'') + ' ' + esc(ev.message||''); }
        else if (ev.type === 3) { cls='step-fallback'; lbl='FALLBACK'; dtl=esc(ev.message||''); }
        else if (ev.type === 4) { cls='step-fail'; lbl='SKIP'; dtl=esc(ev.endpoint||''); }
        tHtml += '<div class="trace-step ' + cls + '"><span class="t-time">' + fmtTime(ev.time) + '</span><span class="t-label ' + lbl.toLowerCase() + '">' + lbl + '</span><span>' + dtl + '</span></div>';
      });
      traceEl.innerHTML = tHtml;
    } else {
      traceEl.innerHTML = '<div style="color:var(--dim);font-size:11px;text-align:center;padding:6px 0;">ไม่พบข้อมูล Trace</div>';
    }
  } catch (e) {
    traceEl.innerHTML = '';
  }
}

// Initialize trace container collapsed
var traceBox = document.getElementById('assistant-trace-container');
if (traceBox) traceBox.classList.add('collapsed');

const apiKey = "{{API_KEY}}";
const assistantToggle=document.getElementById('assistant-toggle');
const assistantBox=document.getElementById('assistant-box');
const assistantMsgs=document.getElementById('assistant-msgs');
const assistantInput=document.getElementById('assistant-input');
const assistantSend=document.getElementById('assistant-send');
const assistantModel=document.getElementById('assistant-model');
assistantToggle.onclick=()=>{assistantBox.classList.toggle('open'); if(assistantBox.classList.contains('open')) { assistantInput.focus(); loadAssistantModels(); }};
let history=[];

async function sendMessage(){
  const text=assistantInput.value.trim();
  if(!text) return;
  
  const userMsgDiv=document.createElement('div');
  userMsgDiv.className='msg user';
  userMsgDiv.textContent=text;
  assistantMsgs.appendChild(userMsgDiv);
  assistantInput.value='';
  assistantMsgs.scrollTop=assistantMsgs.scrollHeight;
  assistantInput.disabled=true;
  assistantSend.disabled=true;
  
  const aiMsgDiv=document.createElement('div');
  aiMsgDiv.className='msg ai';
  aiMsgDiv.textContent='กำลังพิมพ์...';
  assistantMsgs.appendChild(aiMsgDiv);
  assistantMsgs.scrollTop=assistantMsgs.scrollHeight;
  history.push({role:'user',content:text});
  
  const selectedModel=assistantModel.value;
  const isAnthropic=selectedModel.includes('claude');
  const endpointUrl=isAnthropic?'/v1/messages':'/v1/chat/completions';
  const headers={'Content-Type':'application/json'};
  if(isAnthropic){
    if(apiKey){headers['x-api-key']=apiKey;}
    headers['anthropic-version']='2023-06-01';
  } else {
    if(apiKey){headers['Authorization']='Bearer '+apiKey;}
  }
  
  let activeReqID = null;
  try{
    const response=await fetch(endpointUrl,{
      method:'POST',
      headers:headers,
      body:JSON.stringify({model:selectedModel,max_tokens:1024,messages:history,stream:true})
    });
    
    // Retrieve unique Request Trace ID from headers
    activeReqID = response.headers.get("X-Request-ID");
    
    if(!response.ok){
      const errText=await response.text();
      throw new Error(errText||'API error');
    }
    
    aiMsgDiv.textContent='';
    let fullResponse='';
    const reader=response.body.getReader();
    const decoder=new TextDecoder('utf-8');
    let buffer='';
    while(true){
      const {done,value}=await reader.read();
      if(done) break;
      buffer+=decoder.decode(value,{stream:true});
      const lines=buffer.split('\n');
      buffer=lines.pop();
      for(const line of lines){
        if(line.startsWith('data: ')){
          const dataStr=line.slice(6).trim();
          if(dataStr==='[DONE]') continue;
          try{
            const dataObj=JSON.parse(dataStr);
            if(dataObj.type==='content_block_delta' && dataObj.delta && dataObj.delta.text){
              fullResponse+=dataObj.delta.text;
            } else if(dataObj.choices && dataObj.choices[0] && dataObj.choices[0].delta && dataObj.choices[0].delta.content){
              fullResponse+=dataObj.choices[0].delta.content;
            }
            aiMsgDiv.textContent=fullResponse;
            assistantMsgs.scrollTop=assistantMsgs.scrollHeight;
          }catch(e){}
        }
      }
    }
    history.push({role:'assistant',content:fullResponse});
  } catch(err){
    console.error(err);
    aiMsgDiv.textContent='❌ เกิดข้อผิดพลาด: '+err.message;
    aiMsgDiv.style.color='var(--red)';
  } finally{
    assistantInput.disabled=false;
    assistantSend.disabled=false;
    assistantInput.focus();
    
    // Query visual failover pathway dynamic trace once stream completes
    if (activeReqID) {
      setTimeout(() => pollRequestTrace(activeReqID), 450);
    }
  }
}

assistantInput.onkeydown=(e)=>{if(e.key==='Enter') sendMessage();};

/* ================= UPGRADES V4.0 JS LOGIC ================= */

// 1. OS Detection & Command instructions tab controller
let activeOS = 'windows';

window.detectOSAndSync = function() {
  const ua = navigator.userAgent.toLowerCase();
  if (ua.includes('mac') || ua.includes('linux') || ua.includes('unix')) {
    activeOS = 'unix';
  } else {
    activeOS = 'windows';
  }
  switchOSTab(activeOS);
};

window.switchOSTab = function(os) {
  activeOS = os;
  const winBtn = document.getElementById('os-tab-windows');
  const unixBtn = document.getElementById('os-tab-unix');
  
  if (os === 'windows') {
    if (winBtn) winBtn.classList.add('active');
    if (unixBtn) unixBtn.classList.remove('active');
  } else {
    if (winBtn) winBtn.classList.remove('active');
    if (unixBtn) winBtn ? winBtn.classList.remove('active') : null;
    if (unixBtn) unixBtn.classList.add('active');
  }

  // Surgical display toggle for platform specific instruction blocks
  const winCards = [];
  const nixCards = [];
  document.querySelectorAll('.cfg-card').forEach(c => {
    if (c.innerHTML.includes('win-') || c.innerHTML.includes('PowerShell') || c.innerHTML.includes('Windows')) {
      winCards.push(c);
    } else if (c.innerHTML.includes('nix-') || c.innerHTML.includes('macOS') || c.innerHTML.includes('Linux') || c.innerHTML.includes('Zsh')) {
      nixCards.push(c);
    }
  });

  winCards.forEach(c => c.style.display = (os === 'windows' ? 'block' : 'none'));
  nixCards.forEach(c => c.style.display = (os === 'unix' ? 'block' : 'none'));
};

// 2. Sandbox Outage Simulator Array & Toggle handlers
const simulatedOutages = [];

window.toggleSimulateOutage = function(epId, checked) {
  if (window.playAudioSynth) window.playAudioSynth('spark');
  const index = simulatedOutages.indexOf(epId);
  if (checked && index === -1) {
    simulatedOutages.push(epId);
  } else if (!checked && index !== -1) {
    simulatedOutages.splice(index, 1);
  }
  
  // Update endpoint cards visual class immediately
  const epCards = document.querySelectorAll('.ep');
  epCards.forEach(c => {
    const nameEl = c.querySelector('.name');
    if (nameEl && nameEl.textContent.trim() === epId) {
      if (checked) {
        c.classList.add('simulated-outage-active');
        const statusEl = c.querySelector('.status');
        if (statusEl) {
          statusEl.textContent = 'OUTAGE SIM';
          statusEl.className = 'status DEGRADED';
        }
      } else {
        c.classList.remove('simulated-outage-active');
        const statusEl = c.querySelector('.status');
        if (statusEl) {
          statusEl.textContent = 'HEALTHY';
          statusEl.className = 'status HEALTHY';
        }
      }
    }
  });
  
  // Toggle playground sandbox warning label
  const badge = document.getElementById('play-sandbox-badge');
  if (badge) {
    badge.style.display = simulatedOutages.length > 0 ? 'inline-flex' : 'none';
  }
  
  if (window.syncOutagesToTopology) window.syncOutagesToTopology();
};

// 3. Diagnostic Doctor systems checks
window.runDoctorDiagnostic = async function() {
  const btn = document.getElementById('btn-run-doctor');
  const checklist = document.getElementById('doctor-checklist');
  const recBox = document.getElementById('doctor-recommendation');
  
  if (!checklist) return;
  const origHTML = btn.innerHTML;
  btn.disabled = true;
  btn.innerHTML = '<iconify-icon icon="tabler:loader" class="spin" style="vertical-align:middle; margin-right:4px;"></iconify-icon> Checking...';
  
  recBox.style.display = 'none';
  
  const checks = [
    { id: 'host', name: 'Web Server Loopback Access', desc: 'ตรวจสอบความหน่วงและประสิทธิภาพของระบบพอร์ตโลคอล (:8080)' },
    { id: 'upstream', name: 'Upstream Network Gateway Check', desc: 'ทดสอบเชื่อมโยงโครงข่ายไปยังคลาวด์เกตเวย์หลัก' },
    { id: 'credentials', name: 'Credential Authorization Keys', desc: 'ตรวจสอบสิทธิ์และความถูกต้องของ API Key ท่อหลัก' },
    { id: 'registry', name: 'Registry Env Settings Validation', desc: 'เช็คความถูกต้องของ ANTHROPIC_BASE_URL' }
  ];
  
  checklist.innerHTML = checks.map(c => {
    return '<div class="doctor-check-card checking" id="doc-card-' + c.id + '"><div class="status-dot-cyan"></div><div><div class="doctor-check-name">' + esc(c.name) + '</div><div class="doctor-check-desc">' + esc(c.desc) + '</div></div></div>';
  }).join('');
  
  const results = {};
  
  // Test 1: Local server response check
  try {
    const t0 = performance.now();
    const resp = await fetch('/ui/stats');
    if (!resp.ok) throw new Error('Non-200 response');
    const elapsed = Math.round(performance.now() - t0);
    results.host = { ok: true, msg: 'ปกติ (Latency: ' + elapsed + 'ms)' };
  } catch(e) {
    results.host = { ok: false, msg: 'ไม่ตอบสนอง หรือพอร์ต 8080 ถูกบล็อก' };
  }
  
  await new Promise(r => setTimeout(r, 500));
  updateDoctorCard('host', results.host);
  
  // Test 2: Network latency test to endpoints
  try {
    const resp = await fetch('/ui/health');
    if (!resp.ok) throw new Error('Endpoints fetch failed');
    const epsData = await resp.json();
    const active = epsData.filter(e => e.available);
    if (active.length > 0) {
      results.upstream = { ok: true, msg: 'เชื่อมโยงสำเร็จ ' + active.length + ' คู่สายพร้อมบริการ' };
    } else {
      throw new Error('No active endpoints available');
    }
  } catch(e) {
    results.upstream = { ok: false, msg: 'ไม่สามารถติดต่อ Upstream ปลายทางได้ (เน็ตเวิร์กขาด)' };
  }
  
  await new Promise(r => setTimeout(r, 500));
  updateDoctorCard('upstream', results.upstream);
  
  // Test 3: Key check
  try {
    const resp = await fetch('/ui/diagnostics');
    const diag = await resp.json();
    if (diag.maxplus_api_key_set) {
      results.credentials = { ok: true, msg: 'คีย์ผ่านการอนุญาต (มีรหัสในระบบเรียบร้อย)' };
    } else {
      results.credentials = { ok: false, msg: 'ไม่พบคีย์ MAXPLUS_API_KEY ถูกโหลดว่าง' };
    }
  } catch(e) {
    results.credentials = { ok: false, msg: 'ล้มเหลวในการตรวจสอบสิทธิ์คีย์' };
  }
  
  await new Promise(r => setTimeout(r, 500));
  updateDoctorCard('credentials', results.credentials);
  
  // Test 4: Registry Environment sync checks
  try {
    const resp = await fetch('/ui/diagnostics');
    const diag = await resp.json();
    if (diag.relay_active) {
      results.registry = { ok: true, msg: 'ท่อชี้มาที่ Relay ถูกต้อง (' + diag.anthropic_base_url + ')' };
    } else {
      results.registry = { ok: false, msg: 'Registry ยังไม่ถูกเปลี่ยนเป็นพอร์ต Relay' };
    }
  } catch(e) {
    results.registry = { ok: false, msg: 'ล้มเหลวในการตรวจสอบ Registry' };
  }
  
  await new Promise(r => setTimeout(r, 500));
  updateDoctorCard('registry', results.registry);
  
  // Show Doctor Recommendations based on checklist result
  let finalHTML = '';
  let hasFailure = false;
  
  if (!results.host.ok) {
    hasFailure = true;
    finalHTML += '<div style="margin-bottom:8px;"><b style="color:var(--red);">🚨 บริการโลคอลไม่ตอบสนอง:</b> แนะนำให้ตรวจสอบว่าไฟล์ไบนารีรันอยู่หรือไม่ หรือมีแอปอื่นแย่งพอร์ต 8080</div>';
  }
  if (!results.upstream.ok) {
    hasFailure = true;
    finalHTML += '<div style="margin-bottom:8px;"><b style="color:var(--red);">🚨 โครงข่าย Upstream ล่ม:</b> ตรวจสอบสายอินเทอร์เน็ตของคุณ หรือกดรัน Latency Benchmark เพื่อประเมินสาย</div>';
  }
  if (!results.credentials.ok) {
    hasFailure = true;
    finalHTML += '<div style="margin-bottom:8px;"><b style="color:var(--yellow);">⚠️ พบคีย์ว่าง:</b> หากเรียก Anthropic API ตรงจากโค้ด อาจไม่ได้ผลหากขาด MAXPLUS_API_KEY กรุณาตั้งค่าใน config.yaml หรือ System variables</div>';
  }
  if (!results.registry.ok) {
    hasFailure = true;
    finalHTML += '<div style="margin-bottom:8px;"><b style="color:var(--red);">🚨 Registry ผิดเส้นทาง:</b> ตัวแก้ไขโค้ดของคุณจะยังไม่ผ่านระบบ Relay! แนะนำให้คลิกปุ่ม <b>"เปิดใช้ระบบ Relay"</b> ด้านล่างในหัวข้อ Env Controller เพื่อให้แอปชี้มาพอร์ต 8080 อัตโนมัติ</div>';
  }
  
  if (hasFailure) {
    recBox.className = 'doctor-recommendation fail';
    recBox.style.background = 'rgba(239, 68, 68, 0.04)';
    recBox.style.border = '1px solid rgba(239, 68, 68, 0.15)';
    recBox.style.color = '#fff';
    recBox.innerHTML = '<h4 style="color:var(--red);margin-bottom:6px;font-size:13px;"><iconify-icon icon="tabler:shield-alert"></iconify-icon> ตรวจพบปัญหาระบบ (Action Needed):</h4>' + finalHTML;
  } else {
    recBox.className = 'doctor-recommendation success';
    recBox.style.background = 'rgba(16, 185, 129, 0.04)';
    recBox.style.border = '1px solid rgba(16, 185, 129, 0.15)';
    recBox.style.color = 'var(--green)';
    recBox.innerHTML = '<h4 style="margin-bottom:4px;font-size:13px;"><iconify-icon icon="tabler:shield-check"></iconify-icon> สุขภาพท่อส่งสัญญาณสมบูรณ์แบบ 100%!</h4>ทุกระบบทำงานร่วมกันได้อย่างสมบูรณ์แบบ ท่อต่อตรงจากแอปของคุณผ่านระบบ Relay เรียบร้อยแล้ว';
  }
  recBox.style.display = 'block';
  
  btn.disabled = false;
  btn.innerHTML = origHTML;
};

function updateDoctorCard(id, res) {
  const card = document.getElementById('doc-card-' + id);
  if (!card) return;
  card.className = 'doctor-check-card ' + (res.ok ? 'success' : 'fail');
  const dot = card.querySelector('div:first-child');
  if (dot) dot.className = res.ok ? 'status-dot-green' : 'status-dot-red';
  const descEl = card.querySelector('.doctor-check-desc');
  if (descEl) descEl.innerHTML = '<span style="color:' + (res.ok ? 'var(--green)' : 'var(--red)') + '; font-weight:600;">' + esc(res.msg) + '</span>';
}

// 4. Config Backup and Diff engine
const BACKUP_KEY = 'maxplus_config_backups';

window.saveConfigBackupManual = function() {
  const yamlContent = document.getElementById('config-yaml-output').textContent;
  if (!yamlContent) return;
  
  let backups = JSON.parse(localStorage.getItem(BACKUP_KEY) || '[]');
  const timestamp = new Date().toISOString();
  const label = 'Backup #' + (backups.length + 1);
  
  backups.push({ label, timestamp, code: yamlContent });
  if (backups.length > 5) backups.shift();
  
  localStorage.setItem(BACKUP_KEY, JSON.stringify(backups));
  renderBackupList();
  
  const saveBtn = document.getElementById('btn-save-backup');
  const orig = saveBtn.innerHTML;
  saveBtn.innerHTML = 'Saved!';
  saveBtn.style.color = 'var(--green)';
  setTimeout(() => {
    saveBtn.innerHTML = orig;
    saveBtn.style.color = '';
  }, 1500);
};

window.renderBackupList = function() {
  const container = document.getElementById('config-backup-list');
  if (!container) return;
  
  const backups = JSON.parse(localStorage.getItem(BACKUP_KEY) || '[]');
  if (backups.length === 0) {
    container.innerHTML = '<div style="font-size:11.5px; color:var(--dim); text-align:center; padding:8px 0;">No backups saved yet</div>';
    return;
  }
  
  container.innerHTML = backups.map((b, i) => {
    const dStr = new Date(b.timestamp).toLocaleString();
    return '<div class="backup-item">' +
      '  <div>' +
      '    <div class="backup-label">' + esc(b.label) + '</div>' +
      '    <div class="backup-date">' + dStr + '</div>' +
      '  </div>' +
      '  <div class="backup-actions">' +
      '    <button class="copy-btn" onclick="previewConfigDiff(' + i + ')" style="font-size:10px; padding:2px 6px; color:var(--cyan);"><iconify-icon icon="tabler:git-compare"></iconify-icon> Diff</button>' +
      '    <button class="copy-btn" onclick="restoreConfigFromBackup(' + i + ')" style="font-size:10px; padding:2px 6px; color:var(--green);"><iconify-icon icon="tabler:restore"></iconify-icon> Restore</button>' +
      '    <button class="copy-btn" onclick="deleteConfigBackup(' + i + ')" style="font-size:10px; padding:2px 4px; color:var(--red);"><iconify-icon icon="tabler:trash"></iconify-icon></button>' +
      '  </div>' +
      '</div>';
  }).reverse().join('');
};

window.deleteConfigBackup = function(index) {
  let backups = JSON.parse(localStorage.getItem(BACKUP_KEY) || '[]');
  backups.splice(index, 1);
  localStorage.setItem(BACKUP_KEY, JSON.stringify(backups));
  renderBackupList();
};

window.restoreConfigFromBackup = function(index) {
  const backups = JSON.parse(localStorage.getItem(BACKUP_KEY) || '[]');
  if (!backups[index]) return;
  
  if (confirm('คุณต้องการโหลดโครงสร้างตั้งค่า ' + backups[index].label + ' กลับมาแสดงใน Editor ใช่หรือไม่?')) {
    const codeOutput = document.getElementById('config-yaml-output');
    if (codeOutput) {
      codeOutput.textContent = backups[index].code;
      alert('คืนค่าสำเร็จแล้ว! รหัสการตั้งค่าจะปรากฏใน Preview กรุณากด "Save & Apply Config" ด้านบนเพื่อบันทึกเข้าหลังบ้านจริง');
    }
  }
};

window.previewConfigDiff = function(index) {
  const backups = JSON.parse(localStorage.getItem(BACKUP_KEY) || '[]');
  if (!backups[index]) return;
  
  const current = document.getElementById('config-yaml-output').textContent || '';
  const backup = backups[index].code;
  
  const diffOutput = document.getElementById('config-diff-output');
  const diffView = document.getElementById('config-diff-view');
  
  if (!diffOutput || !diffView) return;
  
  const currentLines = current.split('\n');
  const backupLines = backup.split('\n');
  
  let diffHTML = '';
  const maxLines = Math.max(currentLines.length, backupLines.length);
  for (let i = 0; i < maxLines; i++) {
    const cur = currentLines[i];
    const bkp = backupLines[i];
    
    if (cur === bkp) {
      if (cur !== undefined) diffHTML += '  ' + esc(cur) + '\n';
    } else {
      if (bkp !== undefined) {
        diffHTML += '<span class="diff-removed">- ' + esc(bkp) + '</span>';
      }
      if (cur !== undefined) {
        diffHTML += '<span class="diff-added">+ ' + esc(cur) + '</span>';
      }
    }
  }
  
  diffOutput.innerHTML = diffHTML;
  diffView.style.display = 'block';
  diffView.scrollTop = 0;
};

// 5. Playground API client Console
window.populatePlaygroundModels = function() {
  const select = document.getElementById('play-model');
  if (!select) return;
  
  const options = [];
  als.forEach(a => {
    options.push({ val: a.n, label: 'Alias: ' + a.n + ' (➔ ' + a.t + ')' });
  });
  mods.forEach(m => {
    if (!options.some(o => o.val === m.n)) {
      options.push({ val: m.n, label: 'Model: ' + m.n });
    }
  });
  
  if (options.length === 0) {
    options.push({ val: 'claude-haiku-4-5', label: 'Default: claude-haiku-4-5' });
    options.push({ val: 'claude-sonnet-4-6', label: 'Default: claude-sonnet-4-6' });
  }
  
  select.innerHTML = options.map(o => '<option value="' + esc(o.val) + '">' + esc(o.label) + '</option>').join('');

  // Populate specific endpoints list for forced routing
  const epSelect = document.getElementById('play-force-ep');
  if (epSelect) {
    const epOptions = eps.map(e => '<option value="' + esc(e.n) + '">' + esc(e.n) + ' (' + esc(e.u) + ')</option>').join('');
    epSelect.innerHTML = epOptions || '<option value="">ไม่มีคู่สาย</option>';
  }
};

window.togglePlaygroundRoutingFields = function() {
  const mode = document.getElementById('play-routing-mode').value;
  const epRow = document.getElementById('play-force-ep-row');
  const customRow = document.getElementById('play-custom-row');
  
  if (epRow) epRow.style.display = (mode === 'endpoint') ? 'block' : 'none';
  if (customRow) customRow.style.display = (mode === 'custom') ? 'block' : 'none';
  
  if (window.playAudioSynth) {
    window.playAudioSynth('spark');
  }
};

window.togglePlaygroundTraceView = function() {
  const container = document.getElementById('play-trace-container');
  if (container) {
    container.classList.toggle('collapsed');
  }
};

window.runPlaygroundRequest = async function() {
  const btn = document.getElementById('btn-play-send');
  const feed = document.getElementById('play-feed');
  const statusPill = document.getElementById('play-status-pill');
  const statsBar = document.getElementById('play-stats');
  
  const playModel = document.getElementById('play-model').value;
  const playStream = document.getElementById('play-stream').value === 'true';
  const playTemp = parseFloat(document.getElementById('play-temp').value);
  const playMaxTok = parseInt(document.getElementById('play-tokens').value);
  const playSys = document.getElementById('play-system').value.trim();
  const playUser = document.getElementById('play-user').value.trim();
  
  if (!playUser) {
    alert('กรุณากรอกข้อความทดสอบลงในช่อง User Message');
    return;
  }
  
  const origHTML = btn.innerHTML;
  btn.disabled = true;
  btn.innerHTML = '<iconify-icon icon="tabler:loader" class="spin" style="vertical-align:middle; margin-right:4px;"></iconify-icon> Sending...';
  
  feed.innerHTML = '';
  feed.style.color = '#e2e8f0';
  statsBar.style.display = 'none';
  statusPill.style.display = 'inline-flex';
  statusPill.textContent = 'CONNECTING';
  statusPill.className = 'connected';
  
  const stepsContainer = document.getElementById('play-trace-steps');
  const traceBox = document.getElementById('play-trace-container');
  stepsContainer.innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center;"><iconify-icon icon="tabler:loader" class="spin" style="margin-right:4px; vertical-align:middle;"></iconify-icon> รอคำขอเปิดท่อ...</div>';
  traceBox.classList.remove('collapsed');
  
  const routingMode = document.getElementById('play-routing-mode').value;
  const customFmt = document.getElementById('play-custom-fmt').value;
  
  const isAnthropic = (routingMode === 'custom' && customFmt === 'anthropic') || 
                      (routingMode !== 'custom' && (playModel.includes('claude') || playModel.includes('opus') || playModel.includes('sonnet') || playModel.includes('haiku')));
  const endpointUrl = isAnthropic ? '/v1/messages' : '/v1/chat/completions';
  
  const headers = { 'Content-Type': 'application/json' };
  if (apiKey) {
    if (isAnthropic) headers['x-api-key'] = apiKey;
    else headers['Authorization'] = 'Bearer ' + apiKey;
  }
  if (isAnthropic) {
    headers['anthropic-version'] = '2023-06-01';
  }
  
  // Custom sandbox simulated outages header passed to back-end
  if (simulatedOutages.length > 0) {
    headers['X-Simulate-Outage'] = simulatedOutages.join(',');
  }

  // Force specific relay endpoint or dynamic custom base URL
  if (routingMode === 'endpoint') {
    const forceEp = document.getElementById('play-force-ep').value;
    if (forceEp) {
      headers['X-Force-Endpoint'] = forceEp;
    }
  } else if (routingMode === 'custom') {
    const customUrl = document.getElementById('play-custom-url').value.trim();
    const customKey = document.getElementById('play-custom-key').value.trim();
    
    if (!customUrl) {
      alert('กรุณากรอก Base URL ปลายทางสำหรับยิง API อิสระ');
      btn.disabled = false;
      btn.innerHTML = origHTML;
      return;
    }
    
    headers['X-Custom-Base-URL'] = customUrl;
    if (customKey) {
      headers['X-Custom-API-Key'] = customKey;
    }
    headers['X-Custom-Format'] = customFmt;
  }
  
  const payload = {
    model: playModel,
    max_tokens: playMaxTok,
    temperature: playTemp,
    stream: playStream
  };
  
  if (isAnthropic) {
    if (playSys) payload.system = playSys;
    payload.messages = [{ role: 'user', content: playUser }];
  } else {
    payload.messages = [];
    if (playSys) payload.messages.push({ role: 'system', content: playSys });
    payload.messages.push({ role: 'user', content: playUser });
  }
  
  const t0 = performance.now();
  let activeReqID = null;
  
  try {
    const response = await fetch(endpointUrl, {
      method: 'POST',
      headers: headers,
      body: JSON.stringify(payload)
    });
    
    activeReqID = response.headers.get("X-Request-ID");
    
    if (!response.ok) {
      const errText = await response.text();
      throw new Error(errText || 'API server failure');
    }
    
    statusPill.textContent = playStream ? 'STREAMING' : 'RECEIVED';
    let fullResponse = '';
    
    if (playStream) {
      const reader = response.body.getReader();
      const decoder = new TextDecoder('utf-8');
      let buffer = '';
      
      while (true) {
        const { done, value } = await reader.read();
        if (done) break;
        
        buffer += decoder.decode(value, { stream: true });
        const lines = buffer.split('\n');
        buffer = lines.pop();
        
        for (const line of lines) {
          if (line.startsWith('data: ')) {
            const dataStr = line.slice(6).trim();
            if (dataStr === '[DONE]') continue;
            try {
              const dataObj = JSON.parse(dataStr);
              if (dataObj.type === 'content_block_delta' && dataObj.delta && dataObj.delta.text) {
                fullResponse += dataObj.delta.text;
              } else if (dataObj.choices && dataObj.choices[0] && dataObj.choices[0].delta && dataObj.choices[0].delta.content) {
                fullResponse += dataObj.choices[0].delta.content;
              }
              feed.textContent = fullResponse;
              feed.scrollTop = feed.scrollHeight;
            } catch(e) {}
          }
        }
      }
    } else {
      const dataObj = await response.json();
      if (dataObj.content && dataObj.content[0] && dataObj.content[0].text) {
        fullResponse = dataObj.content[0].text;
      } else if (dataObj.choices && dataObj.choices[0] && dataObj.choices[0].message && dataObj.choices[0].message.content) {
        fullResponse = dataObj.choices[0].message.content;
      }
      feed.textContent = fullResponse;
    }
    
    const elapsed = Math.round(performance.now() - t0);
    statusPill.style.display = 'none';
    
    // Estimate tokens roughly
    const inTokens = Math.round(playUser.length / 4) + (playSys ? Math.round(playSys.length / 4) : 0) + 15;
    const outTokens = Math.round(fullResponse.length / 4);
    
    // Cost estimation per 1k tokens
    let costPerMIn = 3.0, costPerMOut = 15.0;
    if (playModel.includes('opus')) { costPerMIn = 15.0; costPerMOut = 75.0; }
    else if (playModel.includes('haiku')) { costPerMIn = 0.25; costPerMOut = 1.25; }
    const cost = ((inTokens * costPerMIn / 1e6) + (outTokens * costPerMOut / 1e6)).toFixed(5);
    
    document.getElementById('play-stat-lat').textContent = fmtLat(elapsed);
    document.getElementById('play-stat-in-tok').textContent = inTokens;
    document.getElementById('play-stat-out-tok').textContent = outTokens;
    document.getElementById('play-stat-cost').textContent = '$' + cost;
    statsBar.style.display = 'flex';
    
  } catch(err) {
    statusPill.style.display = 'none';
    feed.textContent = '❌ Connection Error:\n' + err.message;
    feed.style.color = 'var(--red)';
    stepsContainer.innerHTML = '<div style="color:var(--red); font-size:11px; text-align:center;">คำขอล้มเหลว: ' + esc(err.message) + '</div>';
  } finally {
    btn.disabled = false;
    btn.innerHTML = origHTML;
    
    if (activeReqID) {
      pollPlaygroundRequestTrace(activeReqID);
    }
  }
};

window.pollPlaygroundRequestTrace = async function(reqId) {
  const stepsContainer = document.getElementById('play-trace-steps');
  if (!stepsContainer) return;
  
  stepsContainer.innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center;"><iconify-icon icon="tabler:loader" class="spin" style="margin-right:4px; vertical-align:middle;"></iconify-icon> กำลังดึง Failover Hops...</div>';
  
  try {
    let data = null;
    for (let i = 0; i < 3; i++) {
      const response = await fetch('/ui/request-trace?id=' + reqId);
      if (!response.ok) break;
      data = await response.json();
      if (data.success && data.events && data.events.length > 1) break;
      await new Promise(r => setTimeout(r, 400));
    }
    
    if (data && data.success && data.events && data.events.length > 0) {
      let html = '';
      data.events.forEach(ev => {
        let cls = 'step-req', lbl = 'REQ', dtl = '';
        if (ev.type === 0) { cls='step-req'; lbl='REQ'; dtl='โมเดล: <span style="color:var(--magenta)">' + esc(ev.model) + '</span> ' + (ev.streaming ? '(stream)' : ''); }
        else if (ev.type === 1) { cls='step-ok'; lbl='OK'; dtl='สำเร็จผ่านคู่สาย <span style="color:var(--blue)">' + esc(ev.endpoint) + '</span> — <span style="color:var(--yellow)">' + ev.latency_ms + 'ms</span>'; }
        else if (ev.type === 2) { cls='step-fail'; lbl='FAIL'; dtl='คู่สายหลัก <span style="color:var(--red)">' + esc(ev.endpoint) + '</span> ล่ม: ' + esc(ev.message); }
        else if (ev.type === 3) { cls='step-fallback'; lbl='FALLBACK'; dtl='สลับลงไปโมเดลสำรอง: <span style="color:var(--yellow)">' + esc(ev.message) + '</span>'; }
        else if (ev.type === 4) { cls='step-fail'; lbl='SKIP'; dtl='ข้ามคู่สาย <span style="color:var(--dim)">' + esc(ev.endpoint) + '</span> ' + esc(ev.message || 'เนื่องจากเปิด Outage Sim'); }
        
        html += '<div class="trace-step ' + cls + '">';
        html += '  <span class="t-time">' + fmtTime(ev.time) + '</span>';
        html += '  <span class="t-label ' + lbl.toLowerCase() + '">' + lbl + '</span>';
        html += '  <span>' + dtl + '</span>';
        html += '</div>';
      });
      stepsContainer.innerHTML = html;
      if (window.animateTopologyFlow) window.animateTopologyFlow(data.events);
    } else {
      stepsContainer.innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center;">ไม่พบเส้นทางดึงกู้สัญญาณ (No Failover)</div>';
    }
  } catch(e) {
    stepsContainer.innerHTML = '<div style="color:var(--red); font-size:11px; text-align:center;">เกิดข้อผิดพลาด: ' + esc(e.message) + '</div>';
  }
};

// Cyberpunk HSL Accent Theme Database
const themeColors = {
  cyan: {
    cyan: '#06b6d4',
    cyanGlow: 'rgba(6, 182, 212, 0.25)',
    borderHover: 'rgba(6, 182, 212, 0.35)',
    gradient: 'radial-gradient(circle at top right, rgba(6, 182, 212, 0.08) 0%, transparent 40%)'
  },
  purple: {
    cyan: '#d946ef',
    cyanGlow: 'rgba(217, 70, 239, 0.25)',
    borderHover: 'rgba(217, 70, 239, 0.35)',
    gradient: 'radial-gradient(circle at top right, rgba(217, 70, 239, 0.08) 0%, transparent 40%)'
  },
  emerald: {
    cyan: '#10b981',
    cyanGlow: 'rgba(16, 185, 129, 0.25)',
    borderHover: 'rgba(16, 185, 129, 0.35)',
    gradient: 'radial-gradient(circle at top right, rgba(16, 185, 129, 0.08) 0%, transparent 40%)'
  },
  amber: {
    cyan: '#f59e0b',
    cyanGlow: 'rgba(245, 158, 11, 0.25)',
    borderHover: 'rgba(245, 158, 11, 0.35)',
    gradient: 'radial-gradient(circle at top right, rgba(245, 158, 11, 0.08) 0%, transparent 40%)'
  }
};

window.setAccentTheme = function(theme) {
  const colors = themeColors[theme];
  if (!colors) return;
  
  const root = document.documentElement;
  root.style.setProperty('--cyan', colors.cyan);
  root.style.setProperty('--cyan-glow', colors.cyanGlow);
  root.style.setProperty('--border-hover', colors.borderHover);
  
  // Custom synced gradient background transition
  const bodyGrad = colors.gradient + ', radial-gradient(circle at top left, rgba(217, 70, 239, 0.03) 0%, transparent 35%), radial-gradient(circle at bottom center, rgba(59, 130, 246, 0.06) 0%, transparent 50%), #030712';
  document.body.style.background = bodyGrad;
  
  // Highlight active dot icon
  document.querySelectorAll('.accent-dot').forEach(dot => {
    if (dot.getAttribute('data-accent') === theme) {
      dot.classList.add('active');
      dot.style.transform = 'scale(1.25)';
      dot.style.boxShadow = '0 0 8px ' + colors.cyan;
    } else {
      dot.classList.remove('active');
      dot.style.transform = '';
      dot.style.boxShadow = '';
    }
  });
  
  localStorage.setItem('maxplus_accent_theme', theme);
  
  // Repaint charts to adapt new colors
  setTimeout(() => {
    if (typeof drawChart === 'function') drawChart();
    if (typeof drawDonutChart === 'function' && statsCache) drawDonutChart(statsCache);
  }, 50);
};

// 7. Dynamic live traffic logs filtering logic
let activeLogFilters = ['REQ', 'OK', 'FAIL', 'FALL', 'SKIP'];

window.toggleLogFilter = function(type) {
  const btn = document.querySelector('.log-filter-btn[data-type="' + type + '"]');
  const idx = activeLogFilters.indexOf(type);
  
  if (idx !== -1) {
    activeLogFilters.splice(idx, 1);
    if (btn) {
      btn.classList.remove('active');
      btn.style.background = 'transparent';
      btn.style.color = 'var(--dim)';
      btn.style.borderColor = 'rgba(255,255,255,0.06)';
    }
  } else {
    activeLogFilters.push(type);
    if (btn) {
      btn.classList.add('active');
      let borderColor = 'rgba(156,163,175,0.2)';
      let color = 'var(--dim)';
      let bg = 'rgba(156,163,175,0.04)';
      
      if (type === 'REQ') { borderColor='rgba(6,182,212,0.25)'; color='var(--cyan)'; bg='rgba(6,182,212,0.04)'; }
      else if (type === 'OK') { borderColor='rgba(16,185,129,0.25)'; color='var(--green)'; bg='rgba(16,185,129,0.04)'; }
      else if (type === 'FAIL') { borderColor='rgba(239,68,68,0.25)'; color='var(--red)'; bg='rgba(239,68,68,0.04)'; }
      else if (type === 'FALL') { borderColor='rgba(245,158,11,0.25)'; color='var(--yellow)'; bg='rgba(245,158,11,0.04)'; }
      
      btn.style.borderColor = borderColor;
      btn.style.color = color;
      btn.style.background = bg;
    }
  }
  filterLogs();
};

window.clearLiveLogs = function() {
  if (confirm('คุณต้องการล้างประวัติ Log ทั้งหมดบนหน้าจอใช่หรือไม่?')) {
    logC.innerHTML = '';
  }
};

window.filterLogs = function() {
  const searchInput = document.getElementById('log-search');
  const query = searchInput ? searchInput.value.toLowerCase().trim() : '';
  const entries = logC.querySelectorAll('.log-entry');
  
  entries.forEach(entry => {
    const tagEl = entry.querySelector('.tag');
    if (!tagEl) return;
    const tag = tagEl.textContent.trim();
    
    const matchesFilter = activeLogFilters.includes(tag);
    const text = entry.textContent.toLowerCase();
    const matchesSearch = text.includes(query);
    
    if (matchesFilter && matchesSearch) {
      entry.style.display = 'flex';
    } else {
      entry.style.display = 'none';
    }
  });
};

window.applySingleLogFilter = function(entry) {
  const tagEl = entry.querySelector('.tag');
  if (!tagEl) return;
  const tag = tagEl.textContent.trim();
  
  const matchesFilter = activeLogFilters.includes(tag);
  
  const searchInput = document.getElementById('log-search');
  const query = searchInput ? searchInput.value.toLowerCase().trim() : '';
  const text = entry.textContent.toLowerCase();
  const matchesSearch = text.includes(query);
  
  if (matchesFilter && matchesSearch) {
    entry.style.display = 'flex';
  } else {
    entry.style.display = 'none';
  }
};

// Initial Theme Bootstrap Trigger
setTimeout(() => {
  const savedTheme = localStorage.getItem('maxplus_accent_theme') || 'cyan';
  setAccentTheme(savedTheme);
}, 100);

/* ================= PREMIUM UPGRADES V5.0 JS LOGIC ================= */

// 1. Sliding Drawer Controls
window.openLogDrawer = function(e) {
  const drawer = document.getElementById('log-drawer');
  if (!drawer) return;
  
  // Close any open ones first
  drawer.classList.remove('open');
  
  // Populate Metadata
  document.getElementById('dr-id').textContent = e.request_id || '-';
  document.getElementById('dr-time').textContent = e.time ? new Date(e.time).toLocaleString() : '-';
  
  const tag = TYPE[e.type] || '?';
  const tagEl = document.getElementById('dr-tag');
  tagEl.textContent = tag;
  tagEl.className = 'd-val ' + tag;
  tagEl.style.display = 'inline-block';
  tagEl.style.padding = '2px 8px';
  tagEl.style.borderRadius = '4px';
  tagEl.style.fontSize = '10px';
  tagEl.style.fontFamily = 'var(--font-mono)';
  tagEl.style.fontWeight = 'bold';
  
  // Styles for tag backgrounds in drawer
  if (tag === 'REQ') { tagEl.style.background = 'rgba(6,182,212,0.15)'; tagEl.style.color = 'var(--cyan)'; tagEl.style.border = '1px solid rgba(6,182,212,0.3)'; }
  else if (tag === 'OK') { tagEl.style.background = 'rgba(16,185,129,0.15)'; tagEl.style.color = 'var(--green)'; tagEl.style.border = '1px solid rgba(16,185,129,0.3)'; }
  else if (tag === 'FAIL') { tagEl.style.background = 'rgba(239,68,68,0.15)'; tagEl.style.color = 'var(--red)'; tagEl.style.border = '1px solid rgba(239,68,68,0.3)'; }
  else if (tag === 'FALL') { tagEl.style.background = 'rgba(245,158,11,0.15)'; tagEl.style.color = 'var(--yellow)'; tagEl.style.border = '1px solid rgba(245,158,11,0.3)'; }
  else { tagEl.style.background = 'rgba(156,163,175,0.15)'; tagEl.style.color = 'var(--dim)'; tagEl.style.border = '1px solid rgba(156,163,175,0.3)'; }
  
  document.getElementById('dr-model').textContent = e.model || '-';
  document.getElementById('dr-ep').textContent = e.endpoint || '-';
  document.getElementById('dr-lat').textContent = e.latency_ms ? fmtLat(e.latency_ms) : '-';
  
  // Render JSON payload
  document.getElementById('dr-json').textContent = JSON.stringify(e, null, 2);
  
  // Set open class after a tick for transition effect
  setTimeout(() => { drawer.classList.add('open'); }, 50);
  
  // Poll dynamic failover trace hops
  if (e.request_id) {
    pollDrawerRequestTrace(e.request_id);
  } else {
    document.getElementById('drawer-trace-steps').innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center; padding:12px 0;">ไม่พบรหัส Request ID สำหรับดึง Trace</div>';
  }
};

window.closeLogDrawer = function() {
  const drawer = document.getElementById('log-drawer');
  if (drawer) drawer.classList.remove('open');
};

window.pollDrawerRequestTrace = async function(reqId) {
  const stepsContainer = document.getElementById('drawer-trace-steps');
  if (!stepsContainer) return;
  
  stepsContainer.innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center; padding:12px 0;"><iconify-icon icon="tabler:loader" class="spin" style="margin-right:4px; vertical-align:middle;"></iconify-icon> กำลังดึงเส้นทาง (Trace Hops)...</div>';
  
  try {
    let data = null;
    for (let attempts = 0; attempts < 3; attempts++) {
      const response = await fetch('/ui/request-trace?id=' + reqId);
      if (!response.ok) break;
      data = await response.json();
      if (data.success && data.events && data.events.length > 1) {
        break;
      }
      await new Promise(r => setTimeout(r, 350));
    }
    
    if (data && data.success && data.events && data.events.length > 0) {
      let html = '';
      data.events.forEach(ev => {
        let cls = 'step-req', lbl = 'REQ', dtl = '';
        if (ev.type === 0) { cls='step-req'; lbl='REQ'; dtl='โมเดลที่เรียก: <span style="color:var(--magenta)">' + esc(ev.model) + '</span> ' + (ev.streaming ? '(stream)' : ''); }
        else if (ev.type === 1) { cls='step-ok'; lbl='OK'; dtl='คู่สายที่สำเร็จ: <span style="color:var(--blue)">' + esc(ev.endpoint) + '</span> — <span style="color:var(--yellow)">' + ev.latency_ms + 'ms</span>'; }
        else if (ev.type === 2) { cls='step-fail'; lbl='FAIL'; dtl='คู่สาย <span style="color:var(--red)">' + esc(ev.endpoint) + '</span> ล่ม: ' + esc(ev.message); }
        else if (ev.type === 3) { cls='step-fallback'; lbl='FALLBACK'; dtl='ปรับโมเดลสำรอง: <span style="color:var(--yellow)">' + esc(ev.message) + '</span>'; }
        else if (ev.type === 4) { cls='step-fail'; lbl='SKIP'; dtl='ข้ามคู่สาย <span style="color:var(--dim)">' + esc(ev.endpoint) + '</span> (Outage Sim / Breaker)'; }
        
        html += '<div class="trace-step ' + cls + '">';
        html += '  <span class="t-time">' + fmtTime(ev.time) + '</span>';
        html += '  <span class="t-label ' + lbl.toLowerCase() + '">' + lbl + '</span>';
        html += '  <span>' + dtl + '</span>';
        html += '</div>';
      });
      stepsContainer.innerHTML = html;
    } else {
      stepsContainer.innerHTML = '<div style="color:var(--dim); font-size:11px; text-align:center; padding:12px 0;">ไม่พบข้อมูล Failover Hops Trace</div>';
    }
  } catch (err) {
    stepsContainer.innerHTML = '<div style="color:var(--red); font-size:11px; text-align:center; padding:12px 0;">ล้มเหลวในการโหลดเส้นทาง: ' + esc(err.message) + '</div>';
  }
};

// 2. Interactive Config Validator & Dry-Run
window.closeValModal = function() {
  const overlay = document.getElementById('val-modal-overlay');
  if (overlay) overlay.classList.remove('open');
};

function updateValCard(id, res) {
  const card = document.getElementById('val-card-' + id);
  if (!card) return;
  card.className = 'val-step ' + (res.ok ? 'success' : 'fail');
  const dot = card.querySelector('div:first-child');
  if (dot) dot.className = res.ok ? 'status-dot-green' : 'status-dot-red';
  const descEl = card.querySelector('.val-step-desc');
  if (descEl) descEl.innerHTML = '<span style="color:' + (res.ok ? 'var(--green)' : 'var(--red)') + '; font-weight:600;">' + esc(res.msg) + '</span>';
}

window.validateConfigDryRun = async function() {
  // Check if overlay div is built
  let valOverlay = document.getElementById('val-modal-overlay');
  if (!valOverlay) {
    valOverlay = document.createElement('div');
    valOverlay.id = 'val-modal-overlay';
    valOverlay.className = 'val-modal-overlay';
    valOverlay.innerHTML = '<div class="val-modal">' +
      '<div class="val-modal-head">' +
        '<div class="val-modal-title">' +
          '<iconify-icon icon="tabler:shield-bolt" style="color:var(--magenta); font-size:20px; vertical-align:middle;"></iconify-icon> 🛡️ YAML Config Validator & Dry-Run' +
        '</div>' +
        '<button class="drawer-close" onclick="closeValModal()">' +
          '<iconify-icon icon="tabler:x"></iconify-icon>' +
        '</button>' +
      '</div>' +
      '<div class="val-modal-body">' +
        '<p class="docs-desc" style="font-size:12px; margin-bottom:14px; color:var(--dim);">กำลังประเมินและทดสอบโครงสร้างตั้งค่า (Static analysis dry-run checks) ก่อนทำส่งเข้าหลังบ้านจริง...</p>' +
        '<div class="val-checklist" id="val-checklist"></div>' +
        '<div class="val-recommendation" id="val-recommendation" style="display:none; font-size:12px; padding:12px 14px; border-radius:10px; line-height:1.5;"></div>' +
      '</div>' +
      '<div class="val-footer">' +
        '<button class="copy-btn" onclick="closeValModal()" style="font-weight:600; padding:8px 20px;">ปิดหน้าต่าง</button>' +
      '</div>' +
    '</div>';
    document.body.appendChild(valOverlay);
  }
  
  const steps = [
    { id: 'yaml', name: 'YAML Document Syntax', desc: 'ตรวจสอบไวยากรณ์และการจัดฟอร์แมตเอกสารเบื้องต้น' },
    { id: 'listen', name: 'Server Listen Port Format', desc: 'ตรวจสอบรูปแบบพอร์ตไอพีที่จะเปิดบริการ (host:port)' },
    { id: 'weights', name: 'Endpoint Weights Range', desc: 'ตรวจสอบขอบเขตค่าน้ำหนักคู่สายปลายทาง (1-100)' },
    { id: 'endpoints', name: 'Identifier & Reference Sync', desc: 'คัดกรองชื่อคู่สายปลายทางที่ซ้ำกันหรืออักขระต้องห้าม' },
    { id: 'aliases', name: 'Aliases & Fallbacks Safety', desc: 'ตรวจเช็คโมเดลกลุ่มชื่อย่อและพารามิเตอร์สำรองหลีกเลี่ยง Loop' }
  ];
  
  const checklist = document.getElementById('val-checklist');
  checklist.innerHTML = steps.map(s => {
    return '<div class="val-step checking" id="val-card-' + s.id + '">' +
      '<div class="status-dot-cyan"></div>' +
      '<div class="val-step-info">' +
        '<div class="val-step-name">' + esc(s.name) + '</div>' +
        '<div class="val-step-desc">' + esc(s.desc) + '</div>' +
      '</div>' +
    '</div>';
  }).join('');
  
  const recBox = document.getElementById('val-recommendation');
  recBox.style.display = 'none';
  
  // Show modal
  setTimeout(() => { valOverlay.classList.add('open'); }, 20);
  
  // Perform step 1: YAML Document Syntax
  await new Promise(r => setTimeout(r, 400));
  let yamlOk = true;
  let yamlMsg = 'ปกติ (ไวยากรณ์และโครงสร้างถูกต้อง)';
  const yamlText = document.getElementById('config-yaml-output').textContent || '';
  const lines = yamlText.split('\n');

  for (let i = 0; i < lines.length; i++) {
    if (lines[i].includes('\t')) {
      yamlOk = false;
      yamlMsg = 'พบบั๊ก Tab ย่อหน้าที่บรรทัด ' + (i + 1) + ' (YAML ต้องเขียนย่อหน้าด้วยเคาะวรรค Space เท่านั้น)';
      break;
    }
  }

  if (yamlOk) {
    for (let i = 0; i < lines.length; i++) {
      const line = lines[i].trim();
      if (line.startsWith('#') || line === '') continue;
      if (line.includes(':')) {
        const idx = line.indexOf(':');
        const after = line.substring(idx + 1);
        if (after.length > 0 && !after.startsWith(' ') && !after.startsWith('"') && !after.startsWith('[') && !after.startsWith('{')) {
          if (!line.includes('http://') && !line.includes('https://')) {
            yamlOk = false;
            yamlMsg = 'พบเครื่องหมายโคลอน (:) ขาดวรรค Space บรรทัดที่ ' + (i + 1) + ' (เช่น key: value)';
            break;
          }
        }
      }
    }
  }

  if (yamlOk) {
    let openBrackets = (yamlText.match(/\[/g) || []).length;
    let closeBrackets = (yamlText.match(/\]/g) || []).length;
    let openBraces = (yamlText.match(/\{/g) || []).length;
    let closeBraces = (yamlText.match(/\}/g) || []).length;
    if (openBrackets !== closeBrackets) {
      yamlOk = false;
      yamlMsg = 'วงเล็บเหลี่ยมเปิด/ปิด [ ] ไม่เท่ากันในเอกสาร (' + openBrackets + ' vs ' + closeBrackets + ')';
    } else if (openBraces !== closeBraces) {
      yamlOk = false;
      yamlMsg = 'วงเล็บปีกกาเปิด/ปิด { } ไม่เท่ากันในเอกสาร (' + openBraces + ' vs ' + closeBraces + ')';
    }
  }
  updateValCard('yaml', { ok: yamlOk, msg: yamlMsg });

  // Perform step 2: Server Listen Port Format
  await new Promise(r => setTimeout(r, 400));
  let listenOk = true;
  let listenMsg = 'ปกติ (พอร์ตบริการถูกต้อง)';
  const listenVal = document.getElementById('cfg-listen').value.trim();
  if (!listenVal) {
    listenOk = false;
    listenMsg = 'ช่อง Listen Address ห้ามปล่อยว่าง';
  } else {
    const parts = listenVal.split(':');
    if (parts.length !== 2) {
      listenOk = false;
      listenMsg = 'ไอพีพอร์ต \'' + listenVal + '\' ไม่ถูกต้อง (ต้องเป็น host:port หรือ :port)';
    } else {
      const port = parseInt(parts[1]);
      if (isNaN(port) || port < 1 || port > 65535) {
        listenOk = false;
        listenMsg = 'พอร์ตหมายเลข \'' + parts[1] + '\' ไม่ถูกต้อง (ต้องอยู่ระหว่าง 1 ถึง 65535)';
      }
    }
  }
  updateValCard('listen', { ok: listenOk, msg: listenMsg });

  // Perform step 3: Endpoint Weights Range
  await new Promise(r => setTimeout(r, 400));
  let weightsOk = true;
  let weightsMsg = 'ปกติ (ค่าน้ำหนักคู่สายอยู่ในช่วงที่ปลอดภัย)';
  if (eps.length === 0) {
    weightsOk = false;
    weightsMsg = 'ไม่พบคู่สายปลายทางในคอนฟิก กรุณาเพิ่มอย่างน้อย 1 คู่สาย';
  } else {
    let activeWeightCount = 0;
    for (let i = 0; i < eps.length; i++) {
      const e = eps[i];
      const w = parseInt(e.w);
      if (isNaN(w) || w < 1 || w > 100) {
        weightsOk = false;
        weightsMsg = 'คู่สาย #' + (i + 1) + ' (' + e.n + ') มีระดับน้ำหนัก ' + e.w + ' เกินขอบเขต (ต้องเป็น 1 ถึง 100)';
        break;
      }
      if (w > 0) activeWeightCount++;
    }
    if (weightsOk && activeWeightCount === 0) {
      weightsOk = false;
      weightsMsg = 'น้ำหนักของคู่สายเป็นศูนย์ทั้งหมด ท่อสัญญาณจะไม่ส่งข้อมูล';
    }
  }
  updateValCard('weights', { ok: weightsOk, msg: weightsMsg });

  // Perform step 4: Identifier & Reference Sync
  await new Promise(r => setTimeout(r, 400));
  let endpointsOk = true;
  let endpointsMsg = 'ปกติ (ไม่มีข้อมูลชื่อคู่สายซ้ำซ้อนและเชื่อมโยงปกติ)';
  const epNames = eps.map(e => e.n);
  const duplicateNames = epNames.filter((item, index) => epNames.indexOf(item) !== index);

  if (duplicateNames.length > 0) {
    endpointsOk = false;
    endpointsMsg = 'พบชื่อคู่สายปลายทางซ้ำซ้อนกัน: ' + duplicateNames.join(', ');
  } else {
    const regex = /^[a-zA-Z0-9_-]+$/;
    for (let i = 0; i < eps.length; i++) {
      if (!regex.test(eps[i].n)) {
        endpointsOk = false;
        endpointsMsg = 'ชื่อคู่สาย "' + eps[i].n + '" มีอักษรพิเศษที่ไม่ได้รับอนุญาต (ให้ใช้เฉพาะ a-z, A-Z, 0-9, _, -)';
        break;
      }
      if (!eps[i].u.startsWith('http://') && !eps[i].u.startsWith('https://')) {
        endpointsOk = false;
        endpointsMsg = 'คู่สาย "' + eps[i].n + '" มีรูปแบบ URL ไม่ถูกต้อง (ต้องขึ้นต้นด้วย http:// หรือ https://)';
        break;
      }
    }
  }

  if (endpointsOk) {
    for (let i = 0; i < mods.length; i++) {
      const m = mods[i];
      if (m.e.length === 0) {
        endpointsOk = false;
        endpointsMsg = 'โมเดลกลุ่ม "' + m.n + '" ไม่ได้จับคู่เชื่อมต่อสายบริการใดๆ ไว้เลย (จะส่งผลให้ยิงไม่ติด)';
        break;
      }
      for (let j = 0; j < m.e.length; j++) {
        if (!epNames.includes(m.e[j])) {
          endpointsOk = false;
          endpointsMsg = 'โมเดล "' + m.n + '" เชื่อมต่อไปยังคู่สายไม่มีตัวตนจริง: "' + m.e[j] + '"';
          break;
        }
      }
      if (!endpointsOk) break;
    }
  }
  updateValCard('endpoints', { ok: endpointsOk, msg: endpointsMsg });

  // Perform step 5: Aliases & Fallbacks Safety
  await new Promise(r => setTimeout(r, 400));
  let aliasesOk = true;
  let aliasesMsg = 'ปกติ (Aliases และ Fallbacks ปลอดภัยไม่เกิด Loop)';
  const modelNames = mods.map(m => m.n);

  for (let i = 0; i < als.length; i++) {
    const a = als[i];
    if (!a.n) {
      aliasesOk = false;
      aliasesMsg = 'พบชื่อช่องเรียก Alias ว่างเปล่า';
      break;
    }
    if (!modelNames.includes(a.t)) {
      aliasesOk = false;
      aliasesMsg = 'Alias "' + a.n + '" ชี้ไปยังโมเดลที่ยังไม่ได้กำหนดในจับคู่: "' + a.t + '"';
      break;
    }
  }

  if (aliasesOk) {
    for (let i = 0; i < mods.length; i++) {
      const m = mods[i];
      if (m.fb) {
        if (!modelNames.includes(m.fb)) {
          aliasesOk = false;
          aliasesMsg = 'โมเดล "' + m.n + '" อ้างอิงโมเดลสำรอง (Fallback) ที่ไม่มีตัวตนจริง: "' + m.fb + '"';
          break;
        }
        if (m.fb === m.n) {
          aliasesOk = false;
          aliasesMsg = 'โมเดล "' + m.n + '" ชี้ Fallback หาตนเองในการสลับสาย (ห้ามกำหนดวน Loop)';
          break;
        }
      }
    }
  }
  updateValCard('aliases', { ok: aliasesOk, msg: aliasesMsg });

  // Render Final Recommendation Summary
  const hasError = !yamlOk || !listenOk || !weightsOk || !endpointsOk || !aliasesOk;
  if (hasError) {
    recBox.style.display = 'block';
    recBox.className = 'val-recommendation fail';
    recBox.style.background = 'rgba(239, 68, 68, 0.04)';
    recBox.style.border = '1px solid rgba(239, 68, 68, 0.15)';
    recBox.style.color = '#fff';
    recBox.innerHTML = '<h4 style="color:var(--red); font-size:12px; margin-bottom:4px; font-weight:700; display:flex; align-items:center; gap:4px;"><iconify-icon icon="tabler:shield-alert"></iconify-icon> ตรวจพบข้อผิดพลาด (Dry-Run Blocked)</h4>' +
      '<div>กรุณาแก้ไขรายละเอียดหัวข้อสีแดงด้านบน ก่อนทำการกดยืนยันบันทึกไฟล์ตั้งค่าจริงเข้าหลังบ้านเพื่อความปลอดภัย</div>';
  } else {
    recBox.style.display = 'block';
    recBox.className = 'val-recommendation success';
    recBox.style.background = 'rgba(16, 185, 129, 0.04)';
    recBox.style.border = '1px solid rgba(16, 185, 129, 0.15)';
    recBox.style.color = 'var(--green)';
    recBox.innerHTML = '<h4 style="font-size:12px; margin-bottom:4px; font-weight:700; display:flex; align-items:center; gap:4px;"><iconify-icon icon="tabler:shield-check"></iconify-icon> โครงสร้างคอนฟิกสมบูรณ์แบบ 100%!</h4>' +
      '<div>พร้อมบันทึกและเริ่มใช้บนเซิร์ฟเวอร์ Relay ได้อย่างมั่นใจและปลอดภัย ไร้จุดสะดุดบกพร่อง</div>';
  }
};

/* ================= PREMIUM UPGRADES V6.0 SVG TOPOLOGY JS LOGIC ================= */

window.buildNetworkTopologySVG = function() {
  const svg = document.getElementById('play-topology-svg');
  if (!svg) return;
  
  // Clear existing content
  svg.innerHTML = '';
  
  const N = eps.length;
  if (N === 0) {
    svg.innerHTML = '<text x="230" y="65" class="topo-text" style="font-size:11px;">กรุณาเพิ่มคู่สายใน Config Builder เพื่อเริ่มต้นแผนผังโครงข่าย</text>';
    return;
  }
  
  let html = '';
  
  // 1. Draw connections (paths) first so they render under node circles
  // IDE Client -> Relay Server path
  html += '<path d="M 40,55 L 150,55" class="pipeline-path"></path>';
  html += '<path id="pipe-flow-ide-relay" d="M 40,55 L 150,55" class="pipeline-flow"></path>';
  
  // Relay Server -> Endpoint Nodes bezier paths
  eps.forEach((e, i) => {
    let y = 55;
    if (N > 1) {
      y = 15 + i * (80 / (N - 1));
    }
    const pathD = 'M 150,55 C 240,55 240,' + y + ' 350,' + y;
    html += '<path d="' + pathD + '" class="pipeline-path"></path>';
    html += '<path id="pipe-flow-relay-' + esc(e.n) + '" d="' + pathD + '" class="pipeline-flow"></path>';
  });
  
  // 2. Draw static nodes (IDE Client, Relay Server)
  html += '<g>';
  html += '  <circle id="node-ide" cx="40" cy="55" class="topo-node"></circle>';
  html += '  <text x="40" y="80" class="topo-node-name">IDE CLIENT</text>';
  html += '  <text x="40" y="92" class="topo-text">Local Host</text>';
  html += '</g>';
  
  html += '<g>';
  html += '  <circle id="node-relay" cx="150" cy="55" class="topo-node"></circle>';
  html += '  <text x="150" y="80" class="topo-node-name">RELAY SERVER</text>';
  const portLabel = document.getElementById('cfg-listen').value.trim() || '127.0.0.1:8080';
  html += '  <text x="150" y="92" class="topo-text">' + esc(portLabel) + '</text>';
  html += '</g>';
  
  // 3. Draw dynamic endpoint nodes
  eps.forEach((e, i) => {
    let y = 55;
    if (N > 1) {
      y = 15 + i * (80 / (N - 1));
    }
    html += '<g id="group-node-' + esc(e.n) + '">';
    html += '  <circle id="node-ep-' + esc(e.n) + '" cx="350" cy="' + y + '" class="topo-node" onclick="showEpDetailsInPlayground(\'' + esc(e.n) + '\')" title="น้ำหนัก: ' + e.w + '"></circle>';
    html += '  <text x="370" y="' + (y + 3) + '" class="topo-node-name" style="text-anchor: start;">' + esc(e.n.toUpperCase()) + '</text>';
    html += '  <text x="370" y="' + (y + 11) + '" class="topo-text" style="text-anchor: start;">w:' + e.w + ' (' + esc(e.f) + ')</text>';
    html += '</g>';
  });
  
  svg.innerHTML = html;
  
  // Sync simulated outages states immediately
  window.syncOutagesToTopology();
};

window.syncOutagesToTopology = function() {
  eps.forEach(e => {
    const pipe = document.getElementById('pipe-flow-relay-' + e.n);
    const node = document.getElementById('node-ep-' + e.n);
    if (!pipe || !node) return;
    
    // Reset topology flow & node states
    pipe.classList.remove('pipeline-broken', 'flow-fail', 'flow-success', 'active');
    node.classList.remove('failed', 'success', 'active');
    
    // Flag if in simulated outages array
    if (simulatedOutages.includes(e.n)) {
      pipe.classList.add('pipeline-broken');
      node.classList.add('failed');
    }
  });
};

window.animateTopologyFlow = async function(events) {
  // Reset and sync with simulated outages first
  window.syncOutagesToTopology();
  
  const pipeIdeRelay = document.getElementById('pipe-flow-ide-relay');
  const nodeIde = document.getElementById('node-ide');
  const nodeRelay = document.getElementById('node-relay');
  
  if (pipeIdeRelay) pipeIdeRelay.classList.add('active');
  if (nodeIde) nodeIde.classList.add('active');
  if (nodeRelay) nodeRelay.classList.add('active');
  
  let delay = 350;
  
  // Loop through events sequentially
  for (let i = 0; i < events.length; i++) {
    const ev = events[i];
    
    // Skip or Fail events
    if ((ev.type === 2 || ev.type === 4) && ev.endpoint) {
      await new Promise(r => setTimeout(r, delay));
      const pipe = document.getElementById('pipe-flow-relay-' + ev.endpoint);
      const node = document.getElementById('node-ep-' + ev.endpoint);
      if (pipe) {
        pipe.classList.add('flow-fail', 'active');
        setTimeout(() => { pipe.classList.add('pipeline-broken'); }, 150);
      }
      if (node) {
        node.classList.remove('active', 'success');
        node.classList.add('failed');
      }
    }
    
    // Success events
    if (ev.type === 1 && ev.endpoint) {
      await new Promise(r => setTimeout(r, delay));
      const pipe = document.getElementById('pipe-flow-relay-' + ev.endpoint);
      const node = document.getElementById('node-ep-' + ev.endpoint);
      if (pipe) {
        pipe.classList.add('flow-success', 'active');
      }
      if (node) {
        node.classList.remove('active', 'failed');
        node.classList.add('success');
      }
    }
  }
};

window.showEpDetailsInPlayground = function(epName) {
  const ep = eps.find(e => e.n === epName);
  if (!ep) return;
  alert('คู่สายปลายทาง: ' + ep.n.toUpperCase() + '\nBase URL: ' + ep.u + '\nระดับน้ำหนัก (Weight): ' + ep.w + '\nรูปแบบฟอร์แมต: ' + ep.f.toUpperCase());
};

// Global variable to cache the proposed weights for applying
let proposedWeightsMap = {};

window.closeOptModal = function() {
  const overlay = document.getElementById('opt-modal-overlay');
  if (overlay) overlay.classList.remove('open');
};

window.calculateOptimalWeights = async function() {
  const overlay = document.getElementById('opt-modal-overlay');
  const tableContainer = document.getElementById('opt-modal-table-container');
  if (!overlay || !tableContainer) return;

  try {
    const response = await fetch('/ui/health');
    if (!response.ok) throw new Error('Failed to fetch health check data');
    const healthEps = await response.json();

    if (!healthEps || healthEps.length === 0) {
      alert('ไม่พบคู่สายที่จะประมวลผล กรุณาตั้งค่าคู่สายในระบบก่อน');
      return;
    }

    // Find the fastest latency (minimum positive latency ms) of healthy endpoints
    let minLat = Infinity;
    healthEps.forEach(ep => {
      if (ep.latency_ms > 0 && ep.status !== 'DOWN' && ep.available) {
        if (ep.latency_ms < minLat) {
          minLat = ep.latency_ms;
        }
      }
    });

    // If no active healthy latency found, use a default fallback (e.g. 50ms)
    const referenceLat = minLat === Infinity ? 50 : minLat;

    // Reset proposed weights map
    proposedWeightsMap = {};

    let html = '<table class="opt-table">';
    html += '  <thead>';
    html += '    <tr>';
    html += '      <th>Endpoint</th>';
    html += '      <th>Latency</th>';
    html += '      <th>Current</th>';
    html += '      <th>Optimal</th>';
    html += '      <th>Status</th>';
    html += '    </tr>';
    html += '  </thead>';
    html += '  <tbody>';

    let currentWeightedSum = 0;
    let currentWeightSum = 0;
    let optimalWeightedSum = 0;
    let optimalWeightSum = 0;
    let activeCount = 0;

    healthEps.forEach(ep => {
      const epName = ep.id;
      // Find current weight from global eps array or fallback to model state
      const currentEp = eps.find(e => e.n === epName) || { w: ep.weight || 50 };
      const currentW = currentEp.w;
      const lat = ep.latency_ms;
      const isDown = ep.status === 'DOWN' || !ep.available;

      let proposedW = 10; // minimum weight fallback
      if (!isDown && lat > 0) {
        proposedW = Math.max(10, Math.round(100 * (referenceLat / lat)));
      }

      proposedWeightsMap[epName] = proposedW;

      const latLabel = isDown ? 'OUTAGE' : (lat > 0 ? lat + ' ms' : 'WAITING');
      const statusClass = isDown ? 'opt-weight-badge current' : 'opt-weight-badge suggested';
      const statusText = isDown ? 'OFFLINE' : (proposedW >= 90 ? 'FASTEST' : 'ADAPTIVE');

      html += '    <tr class="opt-row">';
      html += '      <td style="color:#fff; font-weight:600;">' + esc(epName.toUpperCase()) + '</td>';
      html += '      <td style="color:' + (isDown ? 'var(--red)' : 'var(--cyan)') + ';">' + latLabel + '</td>';
      html += '      <td><span class="opt-weight-badge current">' + currentW + '</span></td>';
      html += '      <td><span class="opt-weight-badge suggested">' + proposedW + '</span></td>';
      html += '      <td><span class="' + statusClass + '">' + statusText + '</span></td>';
      html += '    </tr>';

      if (!isDown && lat > 0) {
        currentWeightedSum += lat * currentW;
        currentWeightSum += currentW;
        optimalWeightedSum += lat * proposedW;
        optimalWeightSum += proposedW;
        activeCount++;
      }
    });

    html += '  </tbody>';
    html += '</table>';
    tableContainer.innerHTML = html;

    // Calculate Projected Speed Gains
    let gainPct = 0;
    if (currentWeightSum > 0 && optimalWeightSum > 0) {
      const currentAvg = currentWeightedSum / currentWeightSum;
      const optimalAvg = optimalWeightedSum / optimalWeightSum;
      if (currentAvg > optimalAvg) {
        gainPct = Math.round(((currentAvg - optimalAvg) / currentAvg) * 100);
      }
    }

    const titleEl = document.getElementById('opt-gain-title');
    const descEl = document.getElementById('opt-gain-desc');
    const gainCard = document.getElementById('opt-gain-card');

    if (gainPct > 0) {
      titleEl.innerHTML = 'Projected Speed Improvement: <strong style="color:var(--green); font-size:16px;">+' + gainPct + '%</strong>';
      descEl.textContent = 'คำนวณค่าน้ำหนักผันแปรตามความเร็วเครือข่ายล่าสุด ทำให้การจราจรไหลลื่นขึ้น';
      gainCard.style.borderColor = 'rgba(16, 185, 129, 0.3)';
      gainCard.style.background = 'linear-gradient(135deg, rgba(16, 185, 129, 0.08) 0%, rgba(10, 15, 30, 0.4) 100%)';
    } else {
      titleEl.innerHTML = 'Latency Balance Status: <strong style="color:var(--cyan); font-size:14px;">Already Optimized</strong>';
      descEl.textContent = 'น้ำหนักคู่สายปัจจุบันเหมาะสมและสมดุลกับความหน่วงเครือข่ายเรียบร้อยแล้ว';
      gainCard.style.borderColor = 'rgba(6, 182, 212, 0.2)';
      gainCard.style.background = 'linear-gradient(135deg, rgba(6, 182, 212, 0.04) 0%, rgba(10, 15, 30, 0.4) 100%)';
    }

    overlay.classList.add('open');
  } catch (err) {
    console.error('Error running Latency Weight Optimizer calculation:', err);
    alert('ไม่สามารถดึงข้อมูล Latency ล่าสุดได้: ' + err.message);
  }
};

window.applyOptimalWeights = function() {
  let appliedCount = 0;
  eps.forEach(ep => {
    const name = ep.n;
    if (proposedWeightsMap[name] !== undefined) {
      ep.w = proposedWeightsMap[name];
      appliedCount++;
    }
  });

  if (appliedCount > 0) {
    if (window.playAudioSynth) window.playAudioSynth('chime');
    // Re-render and rebuild
    renderEndpoints();
    renderModels();
    generateConfigYaml();
    closeOptModal();

    // Show beautiful success notification next to save config button
    const applyBtn = document.querySelector('.save-apply-btn');
    if (applyBtn) {
      const origHTML = applyBtn.innerHTML;
      applyBtn.style.background = 'var(--magenta)';
      applyBtn.innerHTML = '<iconify-icon icon="tabler:cpu" class="spin"></iconify-icon> Optimal Weights Applied!';
      setTimeout(() => {
        applyBtn.style.background = '';
        applyBtn.innerHTML = origHTML;
      }, 3000);
    }
  } else {
    alert('ไม่มีค่าน้ำหนักที่จะเปลี่ยนรูป');
  }
};

// Global variables for Real-time Telemetry (v8.0)
let totalInputTokens = 0;
let totalOutputTokens = 0;
let totalEstimatedSpend = 0.0;
let totalBudgetSaved = 0.0;
const endpointRequestCounts = {};

window.updateRoutingTelemetry = function() {
  const container = document.getElementById('routing-ratio-list');
  if (!container) return;

  const uniqueNames = new Set();
  eps.forEach(e => { if (e.n) uniqueNames.add(e.n); });
  Object.keys(endpointRequestCounts).forEach(k => uniqueNames.add(k));

  const endpointList = Array.from(uniqueNames);
  if (endpointList.length === 0) {
    container.innerHTML = '<div style="color: var(--dim); font-size: 11.5px; text-align: center; padding: 12px 0;">ระบบกำลังประมวลผลข้อมูลเส้นทางการจราจร...</div>';
    return;
  }

  let totalRequests = 0;
  endpointList.forEach(name => {
    totalRequests += (endpointRequestCounts[name] || 0);
  });

  let html = '';
  endpointList.forEach((name, index) => {
    const count = endpointRequestCounts[name] || 0;
    const pct = totalRequests > 0 ? Math.round((count / totalRequests) * 100) : 0;

    let variantClass = '';
    if (index === 1) variantClass = ' purple';
    else if (index === 2) variantClass = ' emerald';

    html += '<div class="route-row">';
    html += '  <div class="route-info">';
    html += '    <span class="route-name">' + esc(name.toUpperCase()) + '</span>';
    html += '    <span class="route-stat">' + count + ' reqs (' + pct + '%)</span>';
    html += '  </div>';
    html += '  <div class="route-bar-container">';
    html += '    <div class="route-bar-fill' + variantClass + '" style="width: ' + pct + '%;"></div>';
    html += '  </div>';
    html += '</div>';
  });

  container.innerHTML = html;
};

window.updateTelemetryUI = function(inTokens, outTokens, spend, saved) {
  const inEl = document.getElementById('stat-total-in-tokens');
  const outEl = document.getElementById('stat-total-out-tokens');
  const spendEl = document.getElementById('stat-total-spend');
  const savedEl = document.getElementById('stat-total-saved');

  if (inEl && inTokens > 0) {
    inEl.textContent = totalInputTokens;
    inEl.classList.remove('increment-pulse');
    void inEl.offsetWidth;
    inEl.classList.add('increment-pulse');
  }
  if (outEl && outTokens > 0) {
    outEl.textContent = totalOutputTokens;
    outEl.classList.remove('increment-pulse');
    void outEl.offsetWidth;
    outEl.classList.add('increment-pulse');
  }
  if (spendEl && spend > 0) {
    spendEl.textContent = '$' + totalEstimatedSpend.toFixed(5);
    spendEl.classList.remove('increment-pulse');
    void spendEl.offsetWidth;
    spendEl.classList.add('increment-pulse');
  }
  if (savedEl && saved > 0) {
    savedEl.textContent = '$' + totalBudgetSaved.toFixed(5);
    savedEl.classList.remove('increment-pulse');
    void savedEl.offsetWidth;
    savedEl.classList.add('increment-pulse');
  }
};

let audioSynthEnabled = localStorage.getItem('audio_synth_enabled') !== 'false';
let audioCtx = null;

window.initAudioContext = function() {
  if (!audioCtx) {
    audioCtx = new (window.AudioContext || window.webkitAudioContext)();
  }
};

window.toggleAudioSynth = function() {
  audioSynthEnabled = !audioSynthEnabled;
  localStorage.setItem('audio_synth_enabled', audioSynthEnabled);
  
  const btn = document.getElementById('audio-toggle');
  if (btn) {
    btn.classList.remove('active', 'muted', 'play-pulse');
    const icon = btn.querySelector('iconify-icon');
    if (audioSynthEnabled) {
      btn.classList.add('active', 'play-pulse');
      if (icon) icon.setAttribute('icon', 'tabler:volume');
      // Play brief test sound when turned ON
      setTimeout(function() { window.playAudioSynth('chime'); }, 50);
    } else {
      btn.classList.add('muted');
      if (icon) icon.setAttribute('icon', 'tabler:volume-off');
    }
  }
};

window.initAudioBtnState = function() {
  const btn = document.getElementById('audio-toggle');
  if (btn) {
    btn.classList.remove('active', 'muted');
    const icon = btn.querySelector('iconify-icon');
    if (audioSynthEnabled) {
      btn.classList.add('active');
      if (icon) icon.setAttribute('icon', 'tabler:volume');
    } else {
      btn.classList.add('muted');
      if (icon) icon.setAttribute('icon', 'tabler:volume-off');
    }
  }
};

window.playAudioSynth = function(type) {
  if (!audioSynthEnabled) return;
  
  try {
    window.initAudioContext();
    if (audioCtx.state === 'suspended') {
      audioCtx.resume();
    }
    
    const now = audioCtx.currentTime;
    
    if (type === 'success') {
      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      
      osc.type = 'sine';
      osc.frequency.setValueAtTime(450, now);
      osc.frequency.exponentialRampToValueAtTime(1100, now + 0.12);
      
      gain.gain.setValueAtTime(0.12, now);
      gain.gain.exponentialRampToValueAtTime(0.01, now + 0.12);
      
      osc.connect(gain);
      gain.connect(audioCtx.destination);
      
      osc.start(now);
      osc.stop(now + 0.12);
    } 
    else if (type === 'failure') {
      const osc = audioCtx.createOscillator();
      const gain = audioCtx.createGain();
      const filter = audioCtx.createBiquadFilter();
      
      osc.type = 'sawtooth';
      osc.frequency.setValueAtTime(160, now);
      osc.frequency.linearRampToValueAtTime(55, now + 0.25);
      
      filter.type = 'lowpass';
      filter.frequency.setValueAtTime(350, now);
      
      gain.gain.setValueAtTime(0.18, now);
      gain.gain.exponentialRampToValueAtTime(0.01, now + 0.25);
      
      osc.connect(filter);
      filter.connect(gain);
      gain.connect(audioCtx.destination);
      
      osc.start(now);
      osc.stop(now + 0.25);
    } 
    else if (type === 'chime') {
      const notes = [261.63, 329.63, 392.00, 523.25];
      notes.forEach(function(freq, i) {
        const timeOffset = i * 0.06;
        const osc = audioCtx.createOscillator();
        const gain = audioCtx.createGain();
        
        osc.type = 'sine';
        osc.frequency.setValueAtTime(freq, now + timeOffset);
        
        gain.gain.setValueAtTime(0.0, now + timeOffset);
        gain.gain.linearRampToValueAtTime(0.08, now + timeOffset + 0.02);
        gain.gain.exponentialRampToValueAtTime(0.005, now + timeOffset + 0.3);
        
        osc.connect(gain);
        gain.connect(audioCtx.destination);
        
        osc.start(now + timeOffset);
        osc.stop(now + timeOffset + 0.35);
      });
    } 
    else if (type === 'spark') {
      for (let i = 0; i < 3; i++) {
        const timeOffset = i * 0.05 + Math.random() * 0.02;
        const osc = audioCtx.createOscillator();
        const gain = audioCtx.createGain();
        
        osc.type = 'triangle';
        osc.frequency.setValueAtTime(1200 + Math.random() * 800, now + timeOffset);
        
        gain.gain.setValueAtTime(0.06, now + timeOffset);
        gain.gain.exponentialRampToValueAtTime(0.005, now + timeOffset + 0.02);
        
        osc.connect(gain);
        gain.connect(audioCtx.destination);
        
        osc.start(now + timeOffset);
        osc.stop(now + timeOffset + 0.03);
      }
    }
  } catch (err) {
    console.warn('Audio synthesis failed:', err);
  }
};
`