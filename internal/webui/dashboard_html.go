package webui

const dashboardHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>MaxPlus Relay — Control Center</title>
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Outfit:wght@300;400;500;600;700&family=JetBrains+Mono:wght@400;500;600&display=swap" rel="stylesheet">
<script src="https://cdn.jsdelivr.net/npm/iconify-icon@2/dist/iconify-icon.min.js"></script>
<style>
{{CSS}}
</style>
</head>
<body>
<div class="header">
  <div>
    <h1><span class="logo-bolt">⚡</span> MaxPlus Relay</h1>
    <p class="subtitle">High-performance AI API Failover Proxy</p>
  </div>
  <div style="display: flex; align-items: center; gap: 16px;">
    <!-- Cyberpunk Theme Selector -->
    <div class="theme-selector" style="display:flex; align-items:center; gap:8px; background:rgba(255,255,255,0.02); border:1px solid rgba(255,255,255,0.05); padding:4px 8px; border-radius:30px;">
      <span style="font-size:9.5px; color:var(--dim); font-weight:600; text-transform:uppercase; letter-spacing:0.5px; padding-left:4px; font-family:var(--font-mono); user-select:none;">Accent</span>
      <div style="display:flex; gap:6px; align-items:center;">
        <button class="accent-dot active" data-accent="cyan" onclick="setAccentTheme('cyan')" title="Neon Cyan" style="width:12px; height:12px; border-radius:50%; background:#06b6d4; border:none; cursor:pointer; box-shadow:0 0 6px #06b6d4; transition:all 0.2s ease;"></button>
        <button class="accent-dot" data-accent="purple" onclick="setAccentTheme('purple')" title="Deep Purple" style="width:12px; height:12px; border-radius:50%; background:#d946ef; border:none; cursor:pointer; transition:all 0.2s ease;"></button>
        <button class="accent-dot" data-accent="emerald" onclick="setAccentTheme('emerald')" title="Matrix Emerald" style="width:12px; height:12px; border-radius:50%; background:#10b981; border:none; cursor:pointer; transition:all 0.2s ease;"></button>
        <button class="accent-dot" data-accent="amber" onclick="setAccentTheme('amber')" title="Carbon Amber" style="width:12px; height:12px; border-radius:50%; background:#f59e0b; border:none; cursor:pointer; transition:all 0.2s ease;"></button>
      </div>
    </div>
    
    <!-- Cyberpunk Web Audio Controller -->
    <button id="audio-toggle" class="audio-btn active" onclick="toggleAudioSynth()" title="สลับเสียงเอฟเฟกต์ (Audio Feedback)">
      <iconify-icon icon="tabler:volume" class="audio-icon"></iconify-icon>
    </button>
    
    <div id="conn" class="connected">● LIVE</div>
  </div>
</div>

<div class="tabs">
  <button id="tab-btn-dashboard" class="tab-btn active" onclick="switchTab('dashboard')">
    <iconify-icon icon="tabler:dashboard" class="tab-icon"></iconify-icon> Dashboard
  </button>
  <button id="tab-btn-docs" class="tab-btn" onclick="switchTab('docs')">
    <iconify-icon icon="tabler:book" class="tab-icon"></iconify-icon> Setup & Docs
  </button>
  <button id="tab-btn-inspector" class="tab-btn" onclick="switchTab('inspector')">
    <iconify-icon icon="tabler:eye-check" class="tab-icon"></iconify-icon> Traffic Inspector
  </button>
</div>

<!-- ================= DASHBOARD TAB ================= -->
<div id="tab-dashboard" class="tab-content active">
  <div class="grid">
    <div class="card"><div class="label">Requests</div><div class="value cyan" id="s-req">0</div></div>
    <div class="card"><div class="label">Success</div><div class="value green" id="s-ok">0</div></div>
    <div class="card"><div class="label">Failures</div><div class="value red" id="s-fail">0</div></div>
    <div class="card"><div class="label">Avg Latency</div><div class="value" id="s-lat">-</div></div>
    <div class="card"><div class="label">Uptime</div><div class="value" id="s-up">-</div></div>
    <div class="card"><div class="label">Active Streams</div><div class="value cyan" id="s-streams">0</div></div>
  </div>

  <!-- Quick Connection Test Card -->
  <div class="card test-card" id="test-card" style="margin-bottom: 28px;">
    <div class="test-card-header">
      <span class="label" style="margin:0;">🧪 ทดลองระบบ — Quick Connection Test</span>
      <button id="btn-quicktest" class="test-fire-btn" onclick="runQuickTest()">
        <iconify-icon icon="tabler:flask-2" class="tab-icon"></iconify-icon> ทดลองยิงสัญญาณ
      </button>
    </div>
    <div id="quicktest-result" class="quicktest-body">
      <div class="quicktest-idle">
        <iconify-icon icon="tabler:test-pipe" style="font-size:28px; color:var(--cyan); opacity:0.6;"></iconify-icon>
        <div>กดปุ่มเพื่อส่ง API Request จริงผ่าน Relay และตรวจสอบว่าท่อสัญญาณทำงานได้ปกติ</div>
        <div style="font-size:11px; color:var(--dim); opacity:0.5; margin-top:2px;">ใช้โมเดลถูกที่สุดที่มี ส่งข้อความสั้น 1 รอบ พร้อมแสดงเส้นทาง Failover</div>
      </div>
    </div>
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

  <!-- Donut Chart + Event Breakdown Row -->
  <div class="analytics-row" style="margin-bottom: 28px;">
    <div class="card donut-card">
      <div class="label" style="margin-bottom: 12px;">🔥 Success Rate</div>
      <div style="position:relative; width:100%; display:flex; align-items:center; justify-content:center;">
        <canvas id="donut-chart" width="180" height="180" style="display:block;"></canvas>
        <div id="donut-center" class="donut-center-text">--%</div>
      </div>
      <div id="donut-legend" class="donut-legend"></div>
    </div>
    <div class="card" style="flex:1.5;">
      <div class="label" style="margin-bottom: 12px;">Event Breakdown</div>
      <div id="event-breakdown" class="break-grid"></div>
    </div>
  </div>

  <!-- 📊 Real-time Routing & Telemetry Widget Row -->
  <div class="telemetry-row" style="margin-bottom: 28px; display: flex; gap: 20px; flex-wrap: wrap;">
    <!-- Left: Routing Ratios -->
    <div class="card telemetry-card" style="flex: 1.5; min-width: 300px;">
      <div class="label" style="margin-bottom: 16px; display: flex; justify-content: space-between; align-items: center;">
        <span>📊 Dynamic Routing Ratio Telemetry</span>
        <span style="color: var(--cyan); text-transform: none; font-size: 10px; font-family: var(--font-mono);">Live distribution</span>
      </div>
      <div id="routing-ratio-list" style="display: flex; flex-direction: column; gap: 14px;">
        <div style="color: var(--dim); font-size: 11.5px; text-align: center; padding: 12px 0;">ระบบกำลังประมวลผลข้อมูลเส้นทางการจราจร...</div>
      </div>
    </div>
    
    <!-- Right: Expenditure Counter -->
    <div class="card telemetry-card" style="flex: 1; min-width: 250px; background: linear-gradient(135deg, rgba(217,70,239,0.02) 0%, rgba(10,15,30,0.4) 100%);">
      <div class="label" style="margin-bottom: 16px;">💎 Model expenditure saved tracker</div>
      <div class="telemetry-grid" style="display: grid; grid-template-columns: 1fr 1fr; gap: 14px;">
        <div class="tele-item" style="background: rgba(0,0,0,0.15); border: 1px solid rgba(255,255,255,0.03); padding: 10px 14px; border-radius: 10px;">
          <div class="tele-label" style="font-size: 9px; color: var(--dim); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 4px;">📥 Input Tokens</div>
          <div class="tele-val" id="stat-total-in-tokens" style="font-size: 16px; font-weight: 700; color: #fff; font-family: var(--font-mono);">0</div>
        </div>
        <div class="tele-item" style="background: rgba(0,0,0,0.15); border: 1px solid rgba(255,255,255,0.03); padding: 10px 14px; border-radius: 10px;">
          <div class="tele-label" style="font-size: 9px; color: var(--dim); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 4px;">📤 Output Tokens</div>
          <div class="tele-val" id="stat-total-out-tokens" style="font-size: 16px; font-weight: 700; color: #fff; font-family: var(--font-mono);">0</div>
        </div>
        <div class="tele-item" style="background: rgba(0,0,0,0.15); border: 1px solid rgba(255,255,255,0.03); padding: 10px 14px; border-radius: 10px;">
          <div class="tele-label" style="font-size: 9px; color: var(--dim); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 4px;">💰 Est. API Spend</div>
          <div class="tele-val" id="stat-total-spend" style="font-size: 16px; font-weight: 700; color: var(--cyan); font-family: var(--font-mono); text-shadow: 0 0 10px var(--cyan-glow);">$0.00000</div>
        </div>
        <div class="tele-item" style="background: rgba(217,70,239,0.04); border: 1px solid rgba(217,70,239,0.15); padding: 10px 14px; border-radius: 10px;">
          <div class="tele-label" style="font-size: 9px; color: var(--magenta); text-transform: uppercase; letter-spacing: 0.5px; margin-bottom: 4px; font-weight: 600;">🛡️ Budget Saved</div>
          <div class="tele-val" id="stat-total-saved" style="font-size: 16px; font-weight: 700; color: var(--magenta); font-family: var(--font-mono); text-shadow: 0 0 10px rgba(217,70,239,0.35);">$0.00000</div>
        </div>
      </div>
    </div>
  </div>

  <!-- 24h Traffic Heatmap -->
  <div class="card" style="margin-bottom: 28px;">
    <div class="label" style="margin-bottom: 12px; display:flex; justify-content:space-between; align-items:center;">
      <span>🌊 24-Hour Traffic Heatmap</span>
      <span style="color:var(--dim); text-transform:none; font-size:10px; font-family:var(--font-mono);">Live — Each column = 1 hour</span>
    </div>
    <div id="heatmap-container" class="heatmap-grid"></div>
    <div class="heatmap-labels">
      <span>00:00</span><span>06:00</span><span>12:00</span><span>18:00</span><span>23:00</span>
    </div>
  </div>

  <div class="endpoints">
    <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:16px; flex-wrap:wrap; gap:12px;">
      <h2>Relay Endpoints</h2>
      <button id="btn-benchmark" class="copy-btn" onclick="runBenchmark()" style="background:rgba(6,182,212,0.08); border-color:var(--cyan); color:var(--cyan); font-weight:600; padding:6px 14px; font-size:12px;"><iconify-icon icon="tabler:bolt" style="vertical-align:middle;margin-right:4px;"></iconify-icon> ⚡ Run Latency Benchmark</button>
    </div>
    <div class="ep-grid" id="ep-list"></div>
  </div>

  <div class="logs">
    <div class="logs-header" style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:12px;">
      <div style="display:flex; align-items:center; gap:10px;">
        <h2>Real-time Traffic logs</h2>
        <span class="live">● STREAMING</span>
      </div>
      
      <!-- Logs Quick Toolbox -->
      <div style="display:flex; align-items:center; gap:12px; flex-wrap:wrap;">
        <!-- Search bar -->
        <div style="position:relative; display:inline-block;">
          <input type="text" id="log-search" placeholder="ค้นหา Log..." oninput="filterLogs()" style="background:rgba(0,0,0,0.35); border:1px solid rgba(255,255,255,0.08); border-radius:6px; color:#fff; padding:4px 8px 4px 28px; font-size:11.5px; width:150px; outline:none; font-family:var(--font); transition:all 0.2s;">
          <iconify-icon icon="tabler:search" style="position:absolute; left:8px; top:50%; transform:translateY(-50%); color:var(--dim); font-size:13px;"></iconify-icon>
        </div>
        
        <!-- Auto-scroll checkbox -->
        <label style="display:inline-flex; align-items:center; gap:4px; font-size:11px; color:var(--dim); cursor:pointer; font-family:var(--font-mono); user-select:none;">
          <input type="checkbox" id="log-autoscroll" checked style="accent-color:var(--cyan)"> Auto-Scroll
        </label>
        
        <!-- Clear logs button -->
        <button class="copy-btn" onclick="clearLiveLogs()" style="padding:4px 8px; font-size:11px; background:rgba(239,68,68,0.06); border-color:rgba(239,68,68,0.15); color:var(--red);"><iconify-icon icon="tabler:trash" style="vertical-align:middle;"></iconify-icon> Clear</button>
      </div>
    </div>
    
    <!-- Logs Filter Buttons Group -->
    <div class="logs-filter-group" style="background:rgba(255,255,255,0.01); border-bottom:1px solid var(--border); padding:8px 22px; display:flex; gap:8px; align-items:center; flex-wrap:wrap;">
      <span style="font-size:10px; font-weight:600; color:var(--dim); text-transform:uppercase; letter-spacing:1px; margin-right:8px; font-family:var(--font-mono); user-select:none;">Filter Tags:</span>
      <button class="copy-btn log-filter-btn active" data-type="REQ" onclick="toggleLogFilter('REQ')" style="border-color:rgba(6,182,212,0.25); color:var(--cyan); background:rgba(6,182,212,0.04);">REQ</button>
      <button class="copy-btn log-filter-btn active" data-type="OK" onclick="toggleLogFilter('OK')" style="border-color:rgba(16,185,129,0.25); color:var(--green); background:rgba(16,185,129,0.04);">OK</button>
      <button class="copy-btn log-filter-btn active" data-type="FAIL" onclick="toggleLogFilter('FAIL')" style="border-color:rgba(239,68,68,0.25); color:var(--red); background:rgba(239,68,68,0.04);">FAIL</button>
      <button class="copy-btn log-filter-btn active" data-type="FALL" onclick="toggleLogFilter('FALL')" style="border-color:rgba(245,158,11,0.25); color:var(--yellow); background:rgba(245,158,11,0.04);">FALLBACK</button>
      <button class="copy-btn log-filter-btn active" data-type="SKIP" onclick="toggleLogFilter('SKIP')" style="border-color:rgba(156,163,175,0.2); color:var(--dim); background:rgba(156,163,175,0.04);">SKIP</button>
    </div>
    
    <div id="log-container"></div>
  </div>
</div>

<!-- ================= DOCUMENTATION TAB ================= -->
<div id="tab-docs" class="tab-content">
  <div class="docs-container">
    
    <!-- Platform OS Tabs for automatic shell/docs sync -->
    <div style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:16px; margin-bottom:-12px;">
      <span style="font-size:11px; font-weight:700; color:var(--cyan); text-transform:uppercase; letter-spacing:1.5px; font-family:var(--font-mono);">💻 Platform Guide Sync</span>
      <div class="os-tabs" style="display:flex; gap:8px;">
        <button id="os-tab-windows" class="copy-btn active" onclick="switchOSTab('windows')">
          <iconify-icon icon="tabler:brand-windows" style="vertical-align:middle;"></iconify-icon> Windows
        </button>
        <button id="os-tab-unix" class="copy-btn" onclick="switchOSTab('unix')">
          <iconify-icon icon="tabler:brand-apple" style="vertical-align:middle;"></iconify-icon> macOS / Linux
        </button>
      </div>
    </div>

    <!-- Advanced API Playground (ห้องทดลองยิงสด) -->
    <div class="docs-section playground-section" style="background: linear-gradient(135deg, rgba(6,182,212,0.03) 0%, rgba(10,15,30,0.4) 100%);">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:flask-2" class="sec-icon" style="color: var(--cyan)"></iconify-icon>
        <h2>ห้องทดลองยิง API อัจฉริยะ (Advanced API Playground Console)</h2>
      </div>
      <p class="docs-desc">ส่งคำขอทดสอบระบบผ่าน Relay จริง คัดกรองและสตรีมคำตอบของ AI สด พร้อมดูสัดส่วนการลัดเลาะท่อส่งสัญญาณ (Dynamic Failover Routing Hops) และอัตราใช้โทเค็น</p>
      
      <div class="playground-grid">
        <div class="play-form">
          <div class="form-group" style="margin-bottom:12px;">
            <label>เส้นทางการส่งสัญญาณ (Target Routing Mode)</label>
            <select id="play-routing-mode" class="play-input" onchange="togglePlaygroundRoutingFields()">
              <option value="pool" selected>🌐 อัจฉริยะแบบกลุ่ม (Failover Pool - Default)</option>
              <option value="endpoint">🔌 คู่สายเดี่ยวในระบบ (Specific Endpoint)</option>
              <option value="custom">🧪 คู่สายอิสระภายนอก (Custom Sandbox URL)</option>
              <option value="internal-mock">🤖 AI ศูนย์บัญชาการ (Built-in Mock Sandbox)</option>
            </select>
          </div>
          
          <div id="play-force-ep-row" class="form-group" style="display:none; margin-bottom:12px;">
            <label>เลือกคู่สายเดี่ยวที่ต้องการเจาะจง (Target Specific Endpoint)</label>
            <select id="play-force-ep" class="play-input"></select>
          </div>

          <div id="play-custom-row" style="display:none; margin-bottom:12px; border:1px dashed var(--border-hover); padding:10px; border-radius:8px; background:rgba(255,255,255,0.01);">
            <div class="form-row">
              <div class="form-group">
                <label>Base URL ปลายทาง (เช่น http://127.0.0.1:11434 หรือ https://api.openai.com)</label>
                <input type="text" id="play-custom-url" class="play-input" placeholder="เช่น http://127.0.0.1:11434 หรือ https://api.openai.com" value="">
              </div>
              <div class="form-group">
                <label>ฟอร์แมตข้อมูล (Format)</label>
                <select id="play-custom-fmt" class="play-input">
                  <option value="openai" selected>OpenAI (Standard)</option>
                  <option value="anthropic">Anthropic (Claude)</option>
                </select>
              </div>
            </div>
            <div class="form-group" style="margin-top:8px;">
              <label>API Key ปลายทาง (ถ้ามี)</label>
              <input type="password" id="play-custom-key" class="play-input" placeholder="ใส่รหัสคีย์เพื่อทดสอบยิง API ตรงนี้..." value="">
            </div>
          </div>

          <div class="form-row">
            <div class="form-group">
              <label>กลุ่มโมเดลหรือ Alias (Model/Alias)</label>
              <select id="play-model" class="play-input" onchange="updatePlaygroundPresets()"></select>
            </div>
            <div class="form-group">
              <label>สตรีมมิ่งคำตอบ (Stream Response)</label>
              <select id="play-stream" class="play-input">
                <option value="true" selected>เปิด (Enabled - Stream)</option>
                <option value="false">ปิด (Disabled - Normal)</option>
              </select>
            </div>
          </div>
          
          <div class="form-row" style="margin-top:12px;">
            <div class="form-group">
              <label>อุณหภูมิสร้างสรรค์ (Temperature: <span id="play-temp-val">0.5</span>)</label>
              <input type="range" id="play-temp" min="0" max="1" step="0.1" value="0.5" class="play-slider" oninput="document.getElementById('play-temp-val').textContent=this.value">
            </div>
            <div class="form-group">
              <label>โทเค็นสูงสุด (Max Tokens: <span id="play-tokens-val">256</span>)</label>
              <input type="range" id="play-tokens" min="16" max="2048" step="16" value="256" class="play-slider" oninput="document.getElementById('play-tokens-val').textContent=this.value">
            </div>
          </div>

          <div class="form-group" style="margin-top:12px;">
            <label>บทบาทระบบ (System Prompt - Optional)</label>
            <input type="text" id="play-system" class="play-input" placeholder="เช่น You are a helpful assistant..." value="You are a helpful, professional AI assistant inside the MaxPlus Relay framework.">
          </div>

          <div class="form-group" style="margin-top:12px;">
            <label>ป้อนคำขอส่งสัญญาณ (User Message Prompt)</label>
            <textarea id="play-user" class="play-input" rows="3" placeholder="เขียนข้อความทดสอบที่นี่... ตัวอย่าง: เขียนโค้ดสั้น 3 บรรทัด หรือทักทายเป็นภาษาไทย"></textarea>
          </div>
          
          <div style="display:flex; justify-content:space-between; align-items:center; margin-top:16px;">
            <div class="sandbox-badge" id="play-sandbox-badge" style="font-size:11px; color:var(--magenta); display:none; align-items:center; gap:4px; font-family:var(--font-mono); font-weight:600;">
              <iconify-icon icon="tabler:shield-bolt" style="animation:pulse 1s infinite;"></iconify-icon> Sandbox Outage Mode Active
            </div>
            <button id="btn-play-send" class="test-fire-btn" onclick="runPlaygroundRequest()" style="padding:10px 24px; font-size:13px; margin-left:auto;">
              <iconify-icon icon="tabler:bolt" class="tab-icon"></iconify-icon> ยิง API ทดสอบ
            </button>
          </div>
        </div>

        <div class="play-result">
          <div class="play-result-header">
            <span>💻 AI Terminal Live Feed</span>
            <span id="play-status-pill" class="connected" style="display:none; font-size:10px; padding:2px 8px; font-family:var(--font-mono);">STREAMING</span>
          </div>
          <div id="play-feed" class="play-feed-output">ป้อนคำสั่งแล้วกดปุ่ม "ยิง API ทดสอบ" เพื่อดูคำตอบของ AI แบบสดๆ ที่นี่...</div>
          
          <!-- Cyberpunk Dynamic SVG Topology Node Map -->
          <div id="play-topology-container" class="play-topology-card" style="margin-top: 10px; background: rgba(0,0,0,0.35); border: 1px solid var(--border); border-radius: 12px; padding: 14px; position: relative; overflow: hidden; transition: border-color 0.2s;">
            <div style="font-size: 11px; font-weight: 700; color: var(--magenta); text-transform: uppercase; letter-spacing: 1px; font-family: var(--font-mono); margin-bottom: 8px; display: flex; align-items: center; gap: 6px;">
              <iconify-icon icon="tabler:network" style="font-size: 15px; color: var(--cyan);"></iconify-icon> Real-time Network Hops Topology
            </div>
            <div style="width: 100%; height: 130px; display: flex; align-items: center; justify-content: center;">
              <svg id="play-topology-svg" width="100%" height="100%" viewBox="0 0 460 130" style="display: block; overflow: visible;"></svg>
            </div>
          </div>
          
          <!-- Visual Hop Trace Widget -->
          <div id="play-trace-container" class="trace-collapsible collapsed" style="margin-top: 10px; border-top: none; border-radius: 12px; background: rgba(0,0,0,0.3);">
            <div class="trace-header" onclick="togglePlaygroundTraceView()">
              <span><iconify-icon icon="tabler:route" class="box-icon" style="color:var(--cyan)"></iconify-icon> ลำดับขั้นตอน Failover Hops Trace</span>
              <iconify-icon icon="tabler:chevron-down" id="play-trace-chevron"></iconify-icon>
            </div>
            <div class="trace-body" id="play-trace-steps">
              <div style="color:var(--dim); font-size:11px; text-align:center;">ยังไม่ได้ยิงทดสอบระบบ</div>
            </div>
          </div>

          <div id="play-stats" class="play-stats-bar" style="display:none;">
            <div class="play-stat-item"><span>⏱️ Latency:</span> <strong id="play-stat-lat">-</strong></div>
            <div class="play-stat-item"><span>📥 Input Tokens:</span> <strong id="play-stat-in-tok">-</strong></div>
            <div class="play-stat-item"><span>📤 Output Tokens:</span> <strong id="play-stat-out-tok">-</strong></div>
            <div class="play-stat-item"><span>💰 Cost Est:</span> <strong id="play-stat-cost">-</strong></div>
          </div>
        </div>
      </div>
    </div>

    <!-- Section: Diagnostics Panel (ตรวจสอบสถานะสด) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:pulse" class="sec-icon" style="color: var(--green)"></iconify-icon>
        <h2>ตรวจสอบสถานะการเชื่อมต่อสด (Live Diagnostics)</h2>
        <button class="copy-btn" onclick="pollDiagnostics()" style="margin-left:auto;"><iconify-icon icon="tabler:refresh"></iconify-icon> Refresh Status</button>
      </div>
      <p class="docs-desc">ส่องดูสถานะ Environment Variables ภายในเครื่องคอมพิวเตอร์ของคุณแบบเรียลไทม์ เพื่อดูความเชื่อมโยงกับแอปพัฒนาโค้ด (เช่น Claude Code, Cursor, opencode)</p>
      
      <div class="diagnostics-grid">
        <div class="diag-card">
          <div class="diag-label">ระบบปฏิบัติการ (Host OS)</div>
          <div class="diag-value" id="diag-os">-</div>
        </div>
        <div class="diag-card">
          <div class="diag-label">ANTHROPIC_BASE_URL (Registry)</div>
          <div class="diag-value" id="diag-base-url">-</div>
        </div>
        <div class="diag-card">
          <div class="diag-label">MAXPLUS_API_KEY</div>
          <div class="diag-value" id="diag-api-key">-</div>
        </div>
        <div class="diag-card">
          <div class="diag-label">สถานะการเชื่อมโยงระบบ</div>
          <div class="diag-value" id="diag-status">-</div>
        </div>
      </div>

      <!-- Diagnostic Doctor Checklist Widget -->
      <div class="doctor-widget" style="margin-top: 24px; border-top: 1px dashed rgba(255,255,255,0.06); padding-top: 20px;">
        <div class="doctor-header" style="display:flex; justify-content:space-between; align-items:center; margin-bottom:14px; flex-wrap:wrap; gap:10px;">
          <div style="display:flex; align-items:center; gap:8px;">
            <iconify-icon icon="tabler:stethoscope" style="font-size:20px; color:var(--green);"></iconify-icon>
            <span style="font-weight:600; font-size:13.5px; color:#fff;">ระบบคุณหมอตรวจวิเคราะห์จุดเสี่ยง (Diagnostic Doctor)</span>
          </div>
          <button class="copy-btn" id="btn-run-doctor" onclick="runDoctorDiagnostic()" style="background:rgba(16,185,129,0.08); border-color:var(--green); color:var(--green); font-weight:600; padding:6px 14px; font-size:12px;">
            <iconify-icon icon="tabler:activity" style="vertical-align:middle; margin-right:4px;"></iconify-icon> Run Systems Check
          </button>
        </div>
        <div class="doctor-checklist" id="doctor-checklist" style="display:grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap:12px;">
          <div class="doctor-check-card" style="background:rgba(0,0,0,0.15); border:1px solid rgba(255,255,255,0.03); border-radius:10px; padding:12px; display:flex; align-items:center; gap:12px;">
            <div class="status-dot-dim" style="width:10px; height:10px; border-radius:50%; background:rgba(255,255,255,0.15);"></div>
            <div style="font-size:12px; color:var(--dim);">ยังไม่ได้เริ่มการวิเคราะห์ กดปุ่มเพื่อเริ่มต้น</div>
          </div>
        </div>
        <div class="doctor-recommendation" id="doctor-recommendation" style="display:none; margin-top:14px; padding:12px 16px; border-radius:10px; font-size:12.5px; line-height:1.5;"></div>
      </div>
    </div>

    <!-- Section: Active Env Controller (สวิตช์ปรับสลับสด) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:adjustments-bolt" class="sec-icon" style="color: var(--cyan)"></iconify-icon>
        <h2>แผงควบคุมสวิตช์ระบบถาวร (Active OS Env Controller)</h2>
      </div>
      <p class="docs-desc">ปรับแต่ง Environment Variables บนเครื่อง Windows ของคุณผ่านหน้าเว็บทันทีในคลิกเดียว ไม่จำเป็นต้องพิมพ์ PowerShell ในฐานะแอดมินเอง</p>
      
      <div class="control-actions">
        <button class="action-trigger-btn on-btn" onclick="triggerEnvAction('on')">
          <iconify-icon icon="tabler:plug" class="btn-icon"></iconify-icon> เปิดใช้ระบบ Relay (ชี้ BASE_URL มาหาตัวแอป)
        </button>
        <button class="action-trigger-btn off-btn" onclick="triggerEnvAction('off')">
          <iconify-icon icon="tabler:plug-off" class="btn-icon"></iconify-icon> ปิดระบบชั่วคราว (กลับไปใช้เซิร์ฟเวอร์หลักโดยตรง)
        </button>
        <button class="action-trigger-btn reset-btn" onclick="triggerEnvAction('reset')">
          <iconify-icon icon="tabler:trash" class="btn-icon"></iconify-icon> ถอดถอนและล้างคีย์ความจำทั้งหมด
        </button>
      </div>
      <div id="control-status-msg" class="control-status"></div>
    </div>

    <!-- Section: Interactive Config Builder (ตัวเจนไฟล์ตั้งค่าอัจฉริยะ) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:settings-automation" class="sec-icon" style="color: var(--magenta)"></iconify-icon>
        <h2>ตัวเจนและบันทึกไฟล์คอนฟิก (Interactive Config Builder)</h2>
      </div>
      <p class="docs-desc">เลือกตัวเลือกตั้งค่าของคุณทางซ้าย หน้าจอจะเขียนไฟล์ตั้งค่า YAML อัตโนมัติทางขวา และคุณสามารถสั่งบันทึกทับเข้าหลังบ้านเพื่อทำงานทันทีได้ในปุ่มเดียว</p>
      
      <div class="builder-layout">
        <!-- Form Options -->
        <!-- Form Options -->
        <div class="builder-form">
          
          <!-- 1. เซิร์ฟเวอร์ (Server Config) -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:server" class="sub-ic"></iconify-icon> 1. ตั้งค่าเซิร์ฟเวอร์ (Server Configuration)</h3>
            <div class="form-row">
              <div class="form-group">
                <label>พอร์ตบริการ (Listen Address)</label>
                <input type="text" id="cfg-listen" value="127.0.0.1:8080" oninput="generateConfigYaml()">
              </div>
              <div class="form-group">
                <label>ระดับ Log (LogLevel)</label>
                <select id="cfg-loglevel" onchange="generateConfigYaml()">
                  <option value="info">info (ปกติ)</option>
                  <option value="debug">debug (ละเอียด)</option>
                  <option value="warn">warn</option>
                  <option value="error">error</option>
                </select>
              </div>
            </div>
            <div class="form-row" style="margin-top:10px">
              <div class="form-group">
                <label>Username แดชบอร์ด (Basic Auth User)</label>
                <input type="text" id="cfg-user" value="admin" oninput="generateConfigYaml()">
              </div>
              <div class="form-group">
                <label>Password แดชบอร์ด (Basic Auth Password)</label>
                <input type="password" id="cfg-pass" value="adminpassword" oninput="generateConfigYaml()">
              </div>
            </div>
          </div>

          <!-- 2. คู่สายบริการ (Endpoints Config) -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:cloud" class="sub-ic"></iconify-icon> 2. คู่สายบริการปลายทาง (Endpoints List)</h3>
            <p class="docs-desc" style="font-size:12px; margin-bottom:12px">กำหนดคู่สายความเร็วต่าง ๆ โดย weight สูงสุดระบบจะเลือกส่งความพยายามหาก่อนคู่สายอื่น ๆ</p>
            <div id="endpoints-list" class="advanced-list"></div>
            <div style="display: flex; gap: 8px; flex-wrap: wrap; margin-top: 8px;">
              <button type="button" class="copy-btn add-row-btn" onclick="addNewEndpoint()" style="margin: 0;">
                <iconify-icon icon="tabler:plus"></iconify-icon> เพิ่มคู่สายปลายทาง (Add Endpoint)
              </button>
              <button type="button" class="copy-btn opt-trigger-btn" onclick="calculateOptimalWeights()" style="background:rgba(217,70,239,0.08); border-color:var(--magenta); color:var(--magenta); font-weight:600; margin: 0; display:inline-flex; align-items:center; gap:4px;">
                <iconify-icon icon="tabler:cpu" style="vertical-align:middle;"></iconify-icon> 🧬 Latency Weight Optimizer
              </button>
            </div>
          </div>

          <!-- 3. จัดการเชื่อมโยงโมเดล (Models Config) -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:cpu" class="sub-ic"></iconify-icon> 3. ผังเชื่อมโยงโมเดล (Model Group Map)</h3>
            <p class="docs-desc" style="font-size:12px; margin-bottom:12px">คลิกที่ชิปชื่อคู่สายเพื่อเปิด/ปิดสิทธิ์เชื่อมต่อ (สีฟ้า = ยิงเข้าสายนี้ได้) และระบุชื่อโมเดลสำรอง Fallback เมื่อพังทั้งหมด</p>
            <div id="models-list" class="advanced-list"></div>
            <div class="add-row-form">
              <input type="text" id="new-model-name" placeholder="เพิ่มโมเดล เช่น claude-opus-4-7" onkeydown="if(event.key==='Enter'){event.preventDefault();addNewModel()}">
              <button type="button" class="copy-btn" onclick="addNewModel()">
                <iconify-icon icon="tabler:plus"></iconify-icon> เพิ่มโมเดล
              </button>
            </div>
          </div>

          <!-- 4. ชื่อย่อความจำ (Aliases Config) -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:tag" class="sub-ic"></iconify-icon> 4. ชื่อย่อเรียกโมเดล (Model Aliases)</h3>
            <p class="docs-desc" style="font-size:12px; margin-bottom:12px">ตั้งชื่อโมเดลแบบย่อให้โค้ดเรียกหาได้สะดวกรวดเร็ว เช่น <code>opus</code> จะชี้ไป <code>claude-opus-4-7</code> โดยอัตโนมัติ</p>
            <div id="aliases-list" class="advanced-list"></div>
            <div class="add-row-form">
              <input type="text" id="new-alias-name" placeholder="ชื่อย่อ เช่น opus">
              <span style="color: var(--dim);">&rarr;</span>
              <input type="text" id="new-alias-target" placeholder="โมเดลหลัก เช่น claude-opus-4-7" onkeydown="if(event.key==='Enter'){event.preventDefault();addNewAlias()}">
              <button type="button" class="copy-btn" onclick="addNewAlias()">
                <iconify-icon icon="tabler:plus"></iconify-icon> เพิ่ม Alias
              </button>
            </div>
          </div>

          <!-- 5. ระบบ Circuit Breaker & Failover -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:shield-bolt" class="sub-ic"></iconify-icon> 5. ระบบตัดต่อสลับสาย (Failover & Breaker)</h3>
            <div class="form-row">
              <div class="form-group">
                <label>ลองเปลี่ยนสายสูงสุด (Max Retries)</label>
                <input type="number" id="cfg-retries" value="3" min="1" max="10" oninput="generateConfigYaml()">
              </div>
              <div class="form-group">
                <label>ระยะเวลาหยุดรอสลับ (Retry Delay)</label>
                <input type="text" id="cfg-delay" value="100ms" oninput="generateConfigYaml()">
              </div>
            </div>
            <div class="form-row" style="margin-top:10px">
              <div class="form-group">
                <label>พังต่อเนื่องเพื่อล็อกสาย (CB Fail Threshold)</label>
                <input type="number" id="cfg-cb-fail" value="3" min="1" max="20" oninput="generateConfigYaml()">
              </div>
              <div class="form-group">
                <label>เวลางดเว้นชั่วคราว (CB Timeout)</label>
                <input type="text" id="cfg-cb-timeout" value="30s" oninput="generateConfigYaml()">
              </div>
            </div>
          </div>

          <!-- 6. สัญญาณวัดผลลัพธ์ (Health Check Config) -->
          <div class="cfg-sub-section">
            <h3 class="cfg-sub-title"><iconify-icon icon="tabler:heartbeat" class="sub-ic"></iconify-icon> 6. บริการตรวจวัดสุขภาพคู่สาย (Health Check)</h3>
            <div class="form-row">
              <div class="form-group">
                <label>เปิดระบบคัดกรองคู่สาย</label>
                <select id="cfg-hc-enabled" onchange="generateConfigYaml()">
                  <option value="true">เปิดการตรวจวัดอัตโนมัติ (Enabled)</option>
                  <option value="false">ปิดระบบตรวจวัดชั่วคราว (Disabled)</option>
                </select>
              </div>
              <div class="form-group">
                <label>ระยะเวลาส่งสัญญาณตรวจ (Interval)</label>
                <input type="text" id="cfg-hc-interval" value="30s" oninput="generateConfigYaml()">
              </div>
            </div>
          </div>

        </div>
        
        <!-- Live Code Editor Preview -->
        <div class="builder-preview">
          <div class="cfg-head" style="display:flex; justify-content:space-between; align-items:center; flex-wrap:wrap; gap:8px;">
            <span>📄 config.yaml Preview (Auto Generates)</span>
            <div style="display:flex; gap:8px; align-items:center;">
              <button class="copy-btn" onclick="validateConfigDryRun()" style="border-color:var(--magenta); color:var(--magenta); background:rgba(217,70,239,0.05); font-weight:600; padding:8px 14px; font-size:12px; display:inline-flex; align-items:center; gap:4px;"><iconify-icon icon="tabler:shield-bolt"></iconify-icon> Validate & Dry-Run</button>
              <button class="save-apply-btn" onclick="saveServerConfig()">
                <iconify-icon icon="tabler:device-floppy"></iconify-icon> Save & Apply Config
              </button>
            </div>
          </div>
          <pre><code id="config-yaml-output"></code></pre>
          
          <!-- Config Backup & Code Diff History Panel -->
          <div class="config-history-panel" style="border-top:1px solid rgba(255,255,255,0.06); padding:16px; background:rgba(0,0,0,0.15);">
            <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:12px;">
              <span style="font-size:11px; font-weight:700; color:var(--magenta); text-transform:uppercase; letter-spacing:1px; font-family:var(--font-mono);"><iconify-icon icon="tabler:history" style="vertical-align:middle; margin-right:4px;"></iconify-icon> Config Backups & Diff</span>
              <button class="copy-btn" id="btn-save-backup" onclick="saveConfigBackupManual()" style="font-size:10.5px; padding:3px 8px;"><iconify-icon icon="tabler:plus"></iconify-icon> Backup Current</button>
            </div>
            <div id="config-backup-list" style="display:flex; flex-direction:column; gap:8px; max-height:120px; overflow-y:auto; padding-right:4px;">
              <div style="font-size:11.5px; color:var(--dim); text-align:center; padding:8px 0;">No backups saved yet</div>
            </div>
            <div id="config-diff-view" style="display:none; margin-top:12px; background:rgba(0,0,0,0.4); border:1px solid rgba(255,255,255,0.05); border-radius:8px; padding:12px; max-height:180px; overflow-y:auto;">
              <div style="display:flex; justify-content:space-between; align-items:center; margin-bottom:8px; border-bottom:1px dashed rgba(255,255,255,0.06); padding-bottom:6px;">
                <span style="font-size:11px; font-weight:600; color:var(--cyan); font-family:var(--font-mono);">Visual Diff Preview (- deleted, + added)</span>
                <button class="copy-btn" onclick="document.getElementById('config-diff-view').style.display='none'" style="font-size:9.5px; padding:2px 6px;">Close</button>
              </div>
              <pre style="margin:0; padding:0; background:transparent; border:none;"><code id="config-diff-output" style="font-size:11.5px; line-height:1.5; white-space:pre-wrap;"></code></pre>
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- Section: Quickstart (เริ่มใช้งาน) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:download" class="sec-icon"></iconify-icon>
        <h2>วิธีติดตั้งและคอมไพล์ระบบ (Manual Installation)</h2>
      </div>
      <p class="docs-desc">สำหรับสถาปัตยกรรมต่าง ๆ หากคุณต้องการคอมไพล์ซอร์สโค้ดภาษา Go ด้วยตนเอง</p>
      
      <div class="cfg-card">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:terminal-2" class="box-icon"></iconify-icon> ขั้นตอนเทอร์มินัล (Clone, Build, Run)</span>
          <button class="copy-btn" onclick="copyText('sh-install-steps')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <pre><code id="sh-install-steps"># 1. Clone โค้ดต้นฉบับแล้วทำการคอมไพล์ไบนารี
git clone https://github.com/botnick/maxplus-relay.git
cd maxplus-relay
go build -o maxplus-relay ./cmd/maxplus-relay

# 2. สร้างไฟล์ตั้งค่าโดยอิงจากตัวอย่าง
cp config.example.yaml config.yaml

# 3. สั่งรันเซิร์ฟเวอร์โดยกำหนดพาธไฟล์คอนฟิก
./maxplus-relay -config config.yaml

# 4. ชี้เบสยูอาร์แอลของแอปพัฒนาโค้ดมาหา Relay ของเรา
#    ANTHROPIC_BASE_URL=http://127.0.0.1:8080</code></pre>
        </div>
      </div>
    </div>

    <!-- Section: App Integration (ตั้งค่าแอป) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:settings" class="sec-icon"></iconify-icon>
        <h2>การเชื่อมต่อกับแอปต่าง ๆ (App Settings)</h2>
      </div>
      <p class="docs-desc">แก้ไขไฟล์ตั้งค่าแอปพลิเคชันหรือตัวแก้ไขโค้ดของคุณเพื่อยิงผ่าน Relay</p>

      <div class="grid" style="grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 20px; margin-bottom: 20px;">
        <!-- IDE Settings -->
        <div class="card doc-cfg-card" style="padding: 16px;">
          <div class="cfg-head">
            <span><iconify-icon icon="tabler:brand-vscode" class="box-icon"></iconify-icon> Claude Code / opencode / OpenClaw</span>
            <button class="copy-btn" onclick="copyText('json-claude-code-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
          </div>
          <div class="cfg-body" style="padding-top: 10px;">
            <p class="box-sub">เพิ่มค่าสภาพแวดล้อมลงในไฟล์ <code>settings.json</code>:</p>
            <pre><code id="json-claude-code-full">{
  "env": {
    "ANTHROPIC_BASE_URL": "http://127.0.0.1:8080",
    "ANTHROPIC_API_KEY": "your-api-key"
  }
}</code></pre>
          </div>
        </div>

        <!-- Codex CLI -->
        <div class="card doc-cfg-card" style="padding: 16px;">
          <div class="cfg-head">
            <span><iconify-icon icon="tabler:terminal" class="box-icon"></iconify-icon> Codex CLI</span>
            <button class="copy-btn" onclick="copyText('json-codex-cli-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
          </div>
          <div class="cfg-body" style="padding-top: 10px;">
            <p class="box-sub">แก้ไขไฟล์คอนฟิกขของ Codex <code>~/.codex/config.toml</code>:</p>
            <pre><code id="json-codex-cli-full">[provider]
name = "maxplus"
base_url = "http://127.0.0.1:8080"
model = "claude-opus-4-7"</code></pre>
          </div>
        </div>
      </div>

      <!-- Models & Aliases -->
      <div class="cfg-card">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:cpu" class="box-icon"></iconify-icon> วิธีใช้โมเดลและชื่อย่อโมเดล (Model Aliases)</span>
          <button class="copy-btn" onclick="copyText('model-alias-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <p class="box-sub">คุณสามารถเปลี่ยนใช้โมเดลได้ตามปกติผ่านแอปพัฒนาโค้ด โดย Relay รองรับการอ้างอิง Alias ดังตัวอย่าง:</p>
          <pre><code id="model-alias-full"># ใช้ชื่อเต็มของโมเดล
model: "claude-opus-4-7"

# หรือใช้ชื่อย่อ (Alias) ที่กำหนดไว้ใน config.yaml
model: "opus"      ➔ จะสลับไปรัน claude-opus-4-7 อัตโนมัติ
model: "sonnet"    ➔ จะสลับไปรัน claude-sonnet-4-6 อัตโนมัติ
model: "haiku"     ➔ จะสลับไปรัน claude-haiku-4-5 อัตโนมัติ</code></pre>
        </div>
      </div>
    </div>

    <!-- Section: Config Reference (Config อ้างอิง) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:file-code" class="sec-icon"></iconify-icon>
        <h2>การตั้งค่าไฟล์ Config (config.yaml Reference)</h2>
      </div>
      <p class="docs-desc">โครงสร้างตัวอย่างคำสั่งและการอธิบายของทุกฟิลด์ใน <code>config.yaml</code></p>

      <!-- Endpoints -->
      <div class="cfg-card">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:cloud" class="box-icon"></iconify-icon> 1. endpoints (การตั้งค่าคู่สายปลายทาง)</span>
          <button class="copy-btn" onclick="copyText('yaml-endpoints-ref')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <p class="box-sub">กำหนดรายละเอียดโฮสต์และน้ำหนักลำดับความสำคัญ (weight สูง = ส่งหาก่อน):</p>
          <pre><code id="yaml-endpoints-ref">endpoints:
  native:
    base_url: "https://api.maxplus-ai.cc"  # URL ของ endpoint ปลายทาง
    weight: 100                             # ลำดับความสำคัญความพยายาม ( weight สูงจะลองก่อน)

  aws:
    base_url: "https://api.maxplus-ai.cc/claude-aws"
    weight: 90
    model_prefix: "aws/"   # เติมคำนำหน้าโมเดลอัตโนมัติ

  deepseek:                # หรือต่อคีย์ส่วนตัวค่ายอื่นตรงๆ
    base_url: "https://api.deepseek.com"
    api_key: "${DEEPSEEK_API_KEY}"   # โหลดคีย์ส่วนตัวจากตัวแปรระบบ
    format: "openai"                  # รูปแบบฟอร์แมตข้อมูล (anthropic หรือ openai)
    weight: 60</code></pre>
        </div>
      </div>

      <!-- Models & Aliases -->
      <div class="cfg-card" style="margin-top: 20px;">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:git-branch" class="box-icon"></iconify-icon> 2. models + aliases + fallback (การจับคู่โมเดล)</span>
          <button class="copy-btn" onclick="copyText('yaml-models-ref')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <pre><code id="yaml-models-ref"># จับคู่โมเดลกับรายชื่อ Endpoint ปลายทางที่เปิดรองรับ
models:
  claude-opus-4-7:    [native, aws, backup]
  claude-sonnet-4-6:  [native, aws, backup]
  gpt-5.5:            [native]

# ตั้งชื่อย่อเพื่อความรวดเร็วในการเขียนฝั่งโค้ดพัฒนา
aliases:
  opus: claude-opus-4-7
  sonnet: claude-sonnet-4-6</code></pre>
          <div style="margin-top:12px;padding:12px 14px;background:rgba(6, 182, 212, 0.08);border:1px solid rgba(6, 182, 212, 0.2);border-radius:10px;font-size:13px;color:var(--dim);line-height:1.7">
            <b style="color:var(--cyan)">💡 ฟีเจอร์เด่น: Fallback Model</b> — หากมีการกำหนด <code>fallback_to</code> ในกลุ่มโมเดลย่อย เมื่อทุก Endpoint ของโมเดลหลักล่มทั้งหมด (เช่น Opus พังหมด) ระบบจะปรับสลับดาวน์เกรดไปเรียกใช้โมเดลสำรอง (เช่น Sonnet) ให้อัตโนมัติทันที เพื่อป้องกันการขัดข้องทางฝั่งตัวแอปของคุณ
          </div>
        </div>
      </div>

      <!-- Circuit Breaker -->
      <div class="cfg-card" style="margin-top: 20px;">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:shield-bolt" class="box-icon"></iconify-icon> 3. failover + circuit_breaker + health_check (ระบบสลับสายอัตโนมัติ)</span>
          <button class="copy-btn" onclick="copyText('yaml-cb-ref')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <pre><code id="yaml-cb-ref">failover:
  max_retries: 3       # จำนวนครั้งสูงสุดที่จะทดลองย้ายสายก่อนยกเลิกคำขอ
  retry_delay: 100ms   # เวลารอเว้นระยะก่อนจะส่งคำขอไปยังสายถัดไป

circuit_breaker:
  failure_threshold: 3  # หากคู่สายพังติดต่อกัน 3 ครั้ง ระบบจะเปิด Circuit ทันที
  timeout: 30s          # ล็อกไม่ให้ยิงไปคู่สายนั้นชั่วคราวเป็นเวลา 30 วินาที

health_check:
  enabled: true    # ระบบตรวจวัดสุขภาพคู่สายอัตโนมัติ
  interval: 30s    # ส่งคำขอขนาดเล็กเพื่อเช็คสถานะคู่สายทุกๆ 30 วินาที</code></pre>
        </div>
      </div>
    </div>

    <!-- Section: MaxPlus Users Troubleshoot (ใช้ MaxPlus อยู่แล้ว?) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:alert-triangle" class="sec-icon" style="color: var(--yellow)"></iconify-icon>
        <h2>สำหรับผู้ใช้งาน MaxPlus AI (Troubleshooting Guide)</h2>
      </div>
      <p class="docs-desc">ในกรณีที่คุณเคยใช้สคริปต์ติดตั้งแบบออโต้ของ MaxPlus AI มาก่อน ระบบอาจมีการจำค่าเก่าไว้ใน Registry หรือ Shell RC ซึ่งมีลำดับความสำคัญสูงกว่าไฟล์ JSON ดังนั้นต้องใช้คำสั่งถัดไปเพื่อจัดการ:</p>

      <!-- Windows Command Registry -->
      <div class="cfg-card">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:brand-windows" class="box-icon" style="color: #3b82f6"></iconify-icon> Windows (รันผ่าน PowerShell ในฐานะ Admin)</span>
        </div>
        <div class="cfg-body">
          <div class="action-box">
            <div class="action-item">
              <div class="action-label">🚀 คำสั่งเปิดใช้งาน Relay (ชี้คู่สาย BASE_URL มาหาตัวแอป)</div>
              <div class="code-box">
                <code id="win-on-full">[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "http://127.0.0.1:8080", "User")</code>
                <button class="copy-btn" onclick="copyText('win-on-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
              </div>
            </div>
            
            <div class="action-item" style="margin-top: 16px;">
              <div class="action-label">🔄 คำสั่งปิด Relay (หันกลับไปยิง API ของทาง MaxPlus ตรงๆ)</div>
              <div class="code-box">
                <code id="win-off-full">[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", "https://api.maxplus-ai.cc", "User")</code>
                <button class="copy-btn" onclick="copyText('win-off-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
              </div>
            </div>

            <div class="action-item" style="margin-top: 16px;">
              <div class="action-label">🧹 รีเซ็ตระบบสะอาดหมดจด (ถอดถอนและล้างคีย์ของ MaxPlus/Relay เกลี้ยงระบบ)</div>
              <div class="code-box">
                <code id="win-reset-full">[Environment]::SetEnvironmentVariable("MAXPLUS_API_KEY", $null, "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_BASE_URL", $null, "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_API_KEY", $null, "User")
[Environment]::SetEnvironmentVariable("ANTHROPIC_AUTH_TOKEN", $null, "User")</code>
                <button class="copy-btn" onclick="copyText('win-reset-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Nix Environment Reset -->
      <div class="cfg-card" style="margin-top: 20px;">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:brand-apple" class="box-icon" style="color: #fff"></iconify-icon> Linux / macOS (Zsh หรือ Bash)</span>
        </div>
        <div class="cfg-body">
          <div class="action-box">
            <div class="action-item">
              <div class="action-label">🚀 คำสั่งเปิดใช้งาน Relay (แก้ไขตัวแปรระบบใน shell config)</div>
              <div class="code-box">
                <code id="nix-on-full">export ANTHROPIC_BASE_URL="http://127.0.0.1:8080"
source ~/.zshrc # หรือ source ~/.bashrc</code>
                <button class="copy-btn" onclick="copyText('nix-on-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
              </div>
            </div>

            <div class="action-item" style="margin-top: 16px;">
              <div class="action-label">🧹 ถอดถอนตัวแปรสภาพแวดล้อมและล้างประวัติจำรหัสผ่าน</div>
              <p class="box-sub">ลบบรรทัดที่มีตัวแปร <code>MAXPLUS_API_KEY</code>, <code>ANTHROPIC_BASE_URL</code>, <code>ANTHROPIC_API_KEY</code> ใน <code>~/.zshrc</code> แล้วสั่งรัน:</p>
              <div class="code-box">
                <code id="nix-reset-full">rm -f ~/.claude/.credentials.json ~/.claude/auth.json
source ~/.zshrc</code>
                <button class="copy-btn" onclick="copyText('nix-reset-full')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Section: Error classification & Flow (จัดการข้อผิดพลาด) -->
    <div class="docs-section">
      <div class="docs-sec-header">
        <iconify-icon icon="tabler:ban" class="sec-icon" style="color: var(--red)"></iconify-icon>
        <h2>การจัดการข้อผิดพลาดและตรรกะระบบ (Error & Flow Classifier)</h2>
      </div>
      <p class="docs-desc">ตรรกะอัจฉริยะในการแยกแยะโค้ดของข้อผิดพลาด เพื่อตัดสินใจสลับคู่สายในเสี้ยววินาที:</p>

      <div class="grid" style="grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 20px; margin-bottom: 24px;">
        <!-- STOP -->
        <div class="card doc-cfg-card" style="border-left: 3px solid var(--red);">
          <h4 style="color: var(--red); font-size: 13.5px; display: flex; align-items: center; gap: 6px; margin-bottom: 8px;">
            <iconify-icon icon="tabler:hand-stop"></iconify-icon> 🚫 หยุดทันที (No Retry)
          </h4>
          <p style="font-size: 12.5px; color: var(--dim); line-height: 1.5;">ข้อผิดพลาดแบบถาวร ยิงต่อก็พังเหมือนเดิม:</p>
          <ul style="padding-left: 16px; margin-top: 6px; font-size: 12px; color: var(--dim); display: grid; gap: 4px;">
            <li><code>401</code> - รหัสคีย์ส่วนตัวไม่ถูกต้องหรือโดนแบน</li>
            <li><code>402</code> - ยอดเครดิตหรือโควตาหลังบ้านหมดลง</li>
            <li><code>429</code> - ยอดใช้จ่ายถึงเพดานจำกัด (Spend Cap Limit)</li>
          </ul>
        </div>

        <!-- WAIT -->
        <div class="card doc-cfg-card" style="border-left: 3px solid var(--yellow);">
          <h4 style="color: var(--yellow); font-size: 13.5px; display: flex; align-items: center; gap: 6px; margin-bottom: 8px;">
            <iconify-icon icon="tabler:clock-pause"></iconify-icon> ⏳ รอแล้วยิงใหม่ (Wait & Retry)
          </h4>
          <p style="font-size: 12.5px; color: var(--dim); line-height: 1.5;">ขัดข้องชั่วขณะเนื่องจากการจราจรหนาแน่น:</p>
          <ul style="padding-left: 16px; margin-top: 6px; font-size: 12px; color: var(--dim); display: grid; gap: 4px;">
            <li><code>429</code> - คู่สายสตรีมทำงานเต็มกำลัง (Concurrent Stream)</li>
            <li>➔ *การตัดสินใจ:* <b>รอ 1 วินาทีแล้วสั่งยิงใหม่ที่สายเดิม</b></li>
          </ul>
        </div>

        <!-- RETRY NEXT -->
        <div class="card doc-cfg-card" style="border-left: 3px solid var(--green);">
          <h4 style="color: var(--green); font-size: 13.5px; display: flex; align-items: center; gap: 6px; margin-bottom: 8px;">
            <iconify-icon icon="tabler:refresh"></iconify-icon> 🔄 สลับสายถัดไป (Retry Next Endpoint)
          </h4>
          <p style="font-size: 12.5px; color: var(--dim); line-height: 1.5;">ปัญหาเกิดขึ้นที่โฮสต์ของคู่สายนั้นๆ:</p>
          <ul style="padding-left: 16px; margin-top: 6px; font-size: 12px; color: var(--dim); display: grid; gap: 4px;">
            <li><code>429</code> - โดนจำกัดโควตา Request ทั่วไป</li>
            <li><code>503</code> - เครื่องบริการปลายทางปิดปรับปรุงชั่วคราว</li>
            <li><code>504</code> - เกิดการไทม์เอาท์หมดเวลารอคอยข้อมูล</li>
          </ul>
        </div>
      </div>

      <!-- Classifier details -->
      <div class="cfg-card" style="margin-bottom: 20px;">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:brain" class="box-icon"></iconify-icon> ระบบจำแนกโค้ด 429 แบบไดนามิก (429 Body Analyzer)</span>
        </div>
        <div class="cfg-body" style="font-size: 13px; color: var(--dim); line-height: 1.6;">
          ตัว Relay ของเราไม่ได้ดูแค่โค้ดดิ้ง 429 เท่านั้น แต่จะทำการเปิดอ่านตัวอักษรของข้อผิดพลาดใน Response Body เพื่อพิจารณาสถานการณ์แบบอัจฉริยะ:
          <div style="margin-top: 12px; display: grid; gap: 8px;">
            <div style="display:flex; justify-content:space-between; padding: 6px 12px; background: rgba(255,255,255,0.02); border-radius: 8px;">
              <span>ตัวอักษรเจอคำว่า <code>"spend"</code>, <code>"limit_usd"</code>, <code>"cap"</code></span>
              <b style="color: var(--red);">➔ จัดกลุ่มเป็น: Spend Cap (หยุดยิง)</b>
            </div>
            <div style="display:flex; justify-content:space-between; padding: 6px 12px; background: rgba(255,255,255,0.02); border-radius: 8px;">
              <span>ตัวอักษรเจอคำว่า <code>"concurrent"</code>, <code>"stream"</code></span>
              <b style="color: var(--yellow);">➔ จัดกลุ่มเป็น: Concurrent (รอ 1s ยิงใหม่)</b>
            </div>
            <div style="display:flex; justify-content:space-between; padding: 6px 12px; background: rgba(255,255,255,0.02); border-radius: 8px;">
              <span>กรณีข้อความอื่นๆ ทั้งหมด</span>
              <b style="color: var(--green);">➔ จัดกลุ่มเป็น: Rate Limit (สลับสายถัดไป)</b>
            </div>
          </div>
        </div>
      </div>

      <!-- Logic Step -->
      <div class="cfg-card">
        <div class="cfg-head">
          <span><iconify-icon icon="tabler:arrow-bar-right" class="box-icon"></iconify-icon> สรุปลำดับขั้นการประมวลผล (Step-by-Step Logic Flow)</span>
          <button class="copy-btn" onclick="copyText('logic-flow-txt')"><iconify-icon icon="tabler:copy"></iconify-icon> Copy</button>
        </div>
        <div class="cfg-body">
          <pre><code id="logic-flow-txt">คำขอ (Request) ถูกส่งเข้ามาที่ Relay
  ➔ แปลงชื่อโมเดลแบบ Alias (เช่น opus ➔ claude-opus-4-7)
  ➔ ตรวจสอบ Model Group ➔ จัดเรียงรายชื่อ Endpoints ตาม Weight ลำดับความสำคัญ
  ➔ เริ่มต้นกระบวนการ Loop ตามลำดับคู่สาย:
      * หากสถานะ Circuit Breaker ของสายเป็น OPEN ➔ ข้ามคู่สายนี้ทันที
      * ส่ง Request ไปปลายทาง:
          ✓ ยิงสำเร็จ (200 OK) ➔ ส่งข้อมูล Stream ส่งกลับไปหาแอปของคุณ
          ✗ ล้มเหลวด้วยโค้ด 401/402 ➔ ยกเลิกคำขอทันที แจ้งเตือนคีย์หมดโควตา
          ✗ ล้มเหลวด้วยโค้ด 429 ➔ ส่งเข้าเครื่องจำแนกเพื่อตัดสินใจ (หยุด/รอ/ย้าย)
          ✗ ล้มเหลวด้วยโค้ด 503/504 ➔ ข้ามและลองย้ายสายถัดไปในลำดับถัดไป
  ➔ ล้มเหลวหมดทุกคู่สาย ➔ ดาวน์เกรดสลับโมเดลสำรอง (Fallback Model)
  ➔ หากพังหมดทุกความพยายาม ➔ คืนผลลัพธ์ข้อผิดพลาด 502 Bad Gateway กลับไปที่แอป</code></pre>
        </div>
      </div>

    </div>

  </div>
</div>

<!-- Smart Status Command Bar -->
<div id="cmd-bar" class="cmd-bar">
  <div class="cmd-item"><span class="cmd-dot green"></span><span class="cmd-label">Relay</span><span class="cmd-val" id="cmd-relay">ONLINE</span></div>
  <div class="cmd-sep"></div>
  <div class="cmd-item"><span class="cmd-label">⚡ Latency</span><span class="cmd-val" id="cmd-latency">—</span></div>
  <div class="cmd-sep"></div>
  <div class="cmd-item"><span class="cmd-label">📊 Success</span><span class="cmd-val green" id="cmd-success">—</span></div>
  <div class="cmd-sep"></div>
  <div class="cmd-item"><span class="cmd-label">📡 Requests</span><span class="cmd-val cyan" id="cmd-reqs">0</span></div>
  <div class="cmd-sep"></div>
  <div class="cmd-item"><span class="cmd-label">🕐 Uptime</span><span class="cmd-val" id="cmd-uptime">—</span></div>
  <div class="cmd-sep"></div>
  <div class="cmd-item"><span class="cmd-label">🟢 Endpoints</span><span class="cmd-val" id="cmd-eps">—</span></div>
</div>

<!-- Glassmorphic Log Details Drawer -->
<div id="log-drawer" class="log-drawer">
  <div class="drawer-header">
    <div class="drawer-title">
      <iconify-icon icon="tabler:terminal-2" style="color:var(--cyan); font-size:18px; vertical-align:middle; margin-right:4px;"></iconify-icon> Log Explorer Details
    </div>
    <button class="drawer-close" onclick="closeLogDrawer()">
      <iconify-icon icon="tabler:x"></iconify-icon>
    </button>
  </div>
  <div class="drawer-content">
    <!-- Overview Grid -->
    <div class="drawer-grid">
      <div class="d-card"><div class="d-lbl">Request ID</div><div class="d-val var-mono" id="dr-id">-</div></div>
      <div class="d-card"><div class="d-lbl">Time</div><div class="d-val var-mono" id="dr-time">-</div></div>
      <div class="d-card"><div class="d-lbl">Status Tag</div><div class="d-val" id="dr-tag">-</div></div>
      <div class="d-card"><div class="d-lbl">Model</div><div class="d-val var-mono" id="dr-model">-</div></div>
      <div class="d-card"><div class="d-lbl">Endpoint</div><div class="d-val var-mono" id="dr-ep">-</div></div>
      <div class="d-card"><div class="d-lbl">Latency</div><div class="d-val var-mono" id="dr-lat">-</div></div>
    </div>

    <!-- Dynamic Failover Trace -->
    <div class="drawer-sec">
      <div class="drawer-sec-title">
        <iconify-icon icon="tabler:route" style="color:var(--cyan); vertical-align:middle; margin-right:6px;"></iconify-icon> Failover Hops Pathway
      </div>
      <div id="drawer-trace-steps" class="trace-steps-container">
        <div style="color:var(--dim); font-size:11px; text-align:center; padding:12px 0;">No hops trace available.</div>
      </div>
    </div>

    <!-- Raw Payload -->
    <div class="drawer-sec">
      <div class="drawer-sec-title" style="display:flex; justify-content:space-between; align-items:center;">
        <span><iconify-icon icon="tabler:braces" style="color:var(--magenta); vertical-align:middle; margin-right:6px;"></iconify-icon> Raw SSE Event Payload</span>
        <button class="copy-btn" onclick="copyText('dr-json')" style="font-size:10px; padding:3px 8px; font-weight:600;"><iconify-icon icon="tabler:copy" style="vertical-align:middle; margin-right:2px;"></iconify-icon> Copy JSON</button>
      </div>
      <pre class="drawer-json-container"><code id="dr-json">-</code></pre>
    </div>
  </div>
</div>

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
    </select>
  </div>
  <div class="assistant-messages" id="assistant-msgs">
    <div class="msg ai">สวัสดีครับ! ผมคือผู้ช่วย AI ของคุณ ยินดีต้อนรับสู่แดชบอร์ด MaxPlus Relay ครับ 🤖<br><br>คุณสามารถสลับเลือกโมเดลด้านบนเพื่อแชททดสอบส่งข้อมูลผ่านพอร์ต Relay ได้จากที่นี่ทันทีครับ!</div>
  </div>
  <!-- Collapsible Visual Failover Tracer -->
  <div id="assistant-trace-container" class="trace-collapsible">
    <div class="trace-header" onclick="toggleTraceView()">
      <span><iconify-icon icon="tabler:shield-bolt" style="color:var(--cyan);vertical-align:middle;margin-right:4px;"></iconify-icon> 🛡️ Visual Failover Hops Tracer</span>
      <iconify-icon icon="tabler:chevron-down" id="trace-chevron"></iconify-icon>
    </div>
    <div id="assistant-trace-steps" class="trace-body">
      <div style="color:var(--dim);font-size:11.5px;text-align:center;padding:8px 0;font-family:var(--font);">แชทคุยกับ AI เพื่อวาดผังการวิ่งของสายสัญญาณ (Failover hops trace)</div>
    </div>
  </div>
  <div class="assistant-input-area">
    <input type="text" id="assistant-input" placeholder="พิมพ์ข้อความคุยกับ AI..." autocomplete="off">
    <button id="assistant-send">ส่ง</button>
  </div>
</div>

<!-- ================= TRAFFIC INSPECTOR TAB ================= -->
<div id="tab-inspector" class="tab-content">
  <div class="docs-section" style="background: linear-gradient(135deg, rgba(217,70,239,0.03) 0%, rgba(10,15,30,0.4) 100%); min-height: 500px;">
    <div class="docs-sec-header">
      <iconify-icon icon="tabler:eye-check" class="sec-icon" style="color: var(--magenta)"></iconify-icon>
      <h2>Traffic Inspector (Wiretap Mode)</h2>
      <button class="copy-btn" onclick="clearInspector()" style="margin-left:auto; background:rgba(239,68,68,0.06); color:var(--red); border-color:rgba(239,68,68,0.15);"><iconify-icon icon="tabler:trash" style="vertical-align:middle;"></iconify-icon> Clear</button>
    </div>
    <p class="docs-desc">ดักจับและตรวจสอบ Payload ขอข้อมูล (Request Body) แบบเรียลไทม์ พร้อมเช็คสถานะการเซ็นเซอร์ข้อมูลส่วนตัว (Privacy Masking)</p>
    
    <div id="inspector-feed" style="display:flex; flex-direction:column; gap:12px; margin-top:16px;">
      <div style="text-align:center; padding:40px; color:var(--dim); font-size:12px; background:rgba(0,0,0,0.2); border:1px dashed rgba(255,255,255,0.05); border-radius:8px;">
        <iconify-icon icon="tabler:radar" style="font-size:32px; color:var(--magenta); opacity:0.5; margin-bottom:12px; animation:spin 4s linear infinite;"></iconify-icon>
        <div>รอรับสัญญาณจราจรเข้า... (Listening for incoming API requests)</div>
      </div>
    </div>
  </div>
</div>

<!-- Cyberpunk Latency Weight Auto-Optimizer Modal -->
<div id="opt-modal-overlay" class="opt-modal-overlay">
  <div class="opt-modal">
    <div class="opt-modal-header">
      <div class="opt-modal-title">
        <iconify-icon icon="tabler:cpu" style="color:var(--magenta); font-size:20px; vertical-align:middle; margin-right:6px;"></iconify-icon> 🧬 AI-Driven Latency Weight Auto-Optimizer
      </div>
      <button class="opt-modal-close" onclick="closeOptModal()">
        <iconify-icon icon="tabler:x"></iconify-icon>
      </button>
    </div>
    <div class="opt-modal-body">
      <p style="font-size:12.5px; color:var(--dim); margin-bottom:16px; line-height:1.5;">
        ระบบทำการวิเคราะห์ประสิทธิภาพและความหน่วง (Latency) จริงของแต่ละคู่สายตามผลลัพธ์การวัดผลล่าสุด
        และใช้อัลกอริทึม **Inverse-Latency Weighting** ปรับค่าน้ำหนักเพื่อรีดประสิทธิภาพการทำงานสูงสุด
      </p>
      
      <div id="opt-modal-table-container">
        <!-- Will be dynamically populated by Javascript -->
      </div>
      
      <div class="opt-gain-card" id="opt-gain-card">
        <iconify-icon icon="tabler:trending-up" style="font-size:24px; color:var(--green);"></iconify-icon>
        <div>
          <div style="font-weight:600; color:#fff; font-size:13px;" id="opt-gain-title">Projected Speed Improvement: +0%</div>
          <div style="font-size:11.5px; color:var(--dim);" id="opt-gain-desc">คำนวณสัดส่วนจากความต่างของ Latency และการกระจายโหลดงาน</div>
        </div>
      </div>
    </div>
    <div class="opt-modal-footer">
      <button class="copy-btn" onclick="closeOptModal()">ยกเลิก (Cancel)</button>
      <button class="opt-apply-btn" onclick="applyOptimalWeights()">
        <iconify-icon icon="tabler:check" style="vertical-align:middle; margin-right:4px;"></iconify-icon> Apply suggested weights
      </button>
    </div>
  </div>
</div>

<script>
{{JS}}
</script>
</body>
</html>`