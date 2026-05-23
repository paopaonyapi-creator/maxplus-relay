// ─── Theme toggle ───
const toggle = document.getElementById('theme-toggle');
const html = document.documentElement;
const saved = localStorage.getItem('theme');
if (saved) html.className = saved;
if (toggle) {
  toggle.addEventListener('click', () => {
    html.classList.toggle('dark');
    html.classList.toggle('light');
    localStorage.setItem('theme', html.classList.contains('light') ? 'light' : 'dark');
  });
}

// ─── Config state ───
let endpoints = [
  { name: 'native', url: 'https://api.maxplus-ai.cc', weight: 100, prefix: '', key: '', format: 'anthropic' },
  { name: 'aws', url: 'https://api.maxplus-ai.cc/claude-aws', weight: 90, prefix: 'aws/', key: '', format: 'anthropic' },
  { name: 'mirror', url: 'https://api.maxplus-ai.cc/mirrorpools', weight: 70, prefix: '', key: '', format: 'anthropic' }
];
let models = [
  { name: 'claude-opus-4-7', eps: ['native', 'aws', 'mirror'] },
  { name: 'claude-opus-4-6', eps: ['native', 'aws', 'mirror'] },
  { name: 'claude-sonnet-4-6', eps: ['native', 'aws', 'mirror'] },
  { name: 'claude-sonnet-4-5', eps: ['native', 'aws', 'mirror'] },
  { name: 'claude-haiku-4-5', eps: ['native', 'aws', 'mirror'] },
  { name: 'gpt-5.5', eps: ['native'] },
  { name: 'gpt-5.4', eps: ['native'] },
  { name: 'gpt-5.4-mini', eps: ['native'] }
];
let aliases = [
  { name: 'opus', target: 'claude-opus-4-7' },
  { name: 'sonnet', target: 'claude-sonnet-4-6' },
  { name: 'haiku', target: 'claude-haiku-4-5' }
];

// ─── Renderers ───
function renderEndpoints() {
  const c = document.getElementById('endpoints-list');
  if (!c) return;
  c.innerHTML = endpoints.map((e, i) => `<div class="ep">
    <div class="ep-top">
      <input class="ep-name" value="${e.name}" onchange="endpoints[${i}].name=this.value;renderModels();renderEndpoints()" placeholder="name">
      <input class="ep-url" value="${e.url}" onchange="endpoints[${i}].url=this.value" placeholder="https://...">
      <input class="ep-w" value="${e.weight}" type="number" onchange="endpoints[${i}].weight=+this.value" title="weight">
      <select class="ep-fmt" onchange="endpoints[${i}].format=this.value" title="format">
        <option value="anthropic" ${e.format === 'anthropic' ? 'selected' : ''}>Anthropic</option>
        <option value="openai" ${e.format === 'openai' ? 'selected' : ''}>OpenAI</option>
      </select>
      <button class="ep-del" onclick="removeEndpoint(${i})" title="remove"><iconify-icon icon="tabler:x"></iconify-icon></button>
    </div>
    ${e.prefix || e.key ? `<div class="ep-extra">
      ${e.prefix ? `<span class="ep-tag">prefix: ${e.prefix}</span>` : ''}
      ${e.key ? `<span class="ep-tag">key: ****</span>` : ''}
    </div>` : ''}
  </div>`).join('');
}

function renderModels() {
  const c = document.getElementById('models-list');
  if (!c) return;
  const epNames = endpoints.map(e => e.name);
  c.innerHTML = models.map((m, i) => `<div class="mr">
    <span class="mr-name">${m.name}</span>
    <div class="mr-chips">${epNames.map(ep =>
    `<span class="chip ${m.eps.includes(ep) ? 'on' : ''}" onclick="toggleModelEp(${i},'${ep}')">${ep}</span>`
  ).join('')}</div>
    <button class="mr-del" onclick="removeModel(${i})"><iconify-icon icon="tabler:x"></iconify-icon></button>
  </div>`).join('');
}

function renderAliases() {
  const c = document.getElementById('aliases-list');
  if (!c) return;
  c.innerHTML = aliases.map((a, i) => `<div class="ar">
    <input value="${a.name}" onchange="aliases[${i}].name=this.value" style="max-width:100px">
    <span class="ar-arrow">&rarr;</span>
    <input value="${a.target}" onchange="aliases[${i}].target=this.value">
    <button class="ar-del" onclick="aliases.splice(${i},1);renderAliases()"><iconify-icon icon="tabler:x"></iconify-icon></button>
  </div>`).join('');
}

// ─── Actions ───
function addEndpoint() {
  endpoints.push({ name: 'new', url: 'https://', weight: 50, prefix: '', key: '', format: 'anthropic' });
  renderEndpoints();
}
function removeEndpoint(i) { endpoints.splice(i, 1); renderEndpoints(); renderModels(); }
function addModel() {
  const n = document.getElementById('new-model-name');
  if (n && n.value) { models.push({ name: n.value, eps: [endpoints[0]?.name || ''] }); n.value = ''; renderModels(); }
}
function removeModel(i) { models.splice(i, 1); renderModels(); }
function toggleModelEp(mi, ep) {
  const m = models[mi]; const idx = m.eps.indexOf(ep);
  if (idx >= 0) m.eps.splice(idx, 1); else m.eps.push(ep);
  renderModels();
}
function addAlias() {
  const n = document.getElementById('new-alias-name'), t = document.getElementById('new-alias-target');
  if (n?.value && t?.value) { aliases.push({ name: n.value, target: t.value }); n.value = ''; t.value = ''; renderAliases(); }
}

// ─── YAML generator ───
function generateYAML() {
  const v = id => document.getElementById(id)?.value || '';
  let y = `# MaxPlus Relay — config.yaml\n# แก้ไฟล์นี้ได้เลย relay จะ reload อัตโนมัติ\n\nserver:\n  listen: "${v('cfg-listen')}"\n\nendpoints:\n`;
  endpoints.forEach(e => {
    y += `  ${e.name}:\n    base_url: "${e.url}"\n    weight: ${e.weight}\n`;
    if (e.prefix) y += `    model_prefix: "${e.prefix}"\n`;
    if (e.key) y += `    api_key: "${e.key}"\n`;
    if (e.format !== 'anthropic') y += `    format: "${e.format}"\n`;
  });
  y += '\nmodels:\n';
  models.forEach(m => { y += `  ${m.name}: [${m.eps.join(', ')}]\n`; });
  if (aliases.length) { y += '\naliases:\n'; aliases.forEach(a => { y += `  ${a.name}: ${a.target}\n`; }); }
  y += `\nfailover:\n  max_retries: ${v('cfg-retries')}\n  retry_delay: ${v('cfg-delay')}\n`;
  y += `\ncircuit_breaker:\n  failure_threshold: ${v('cfg-cb-fail')}\n  timeout: ${v('cfg-cb-timeout')}\n`;
  y += '\nhealth_check:\n  enabled: true\n  interval: 30s\n';
  return y;
}

function previewYAML() {
  const p = document.getElementById('yaml-preview');
  if (!p) return;
  const visible = p.style.display === 'block';
  p.style.display = visible ? 'none' : 'block';
  if (!visible) p.innerHTML = '<pre>' + escHtml(generateYAML()) + '</pre>';
}

function downloadConfig() {
  const blob = new Blob([generateYAML()], { type: 'text/yaml' });
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'config.yaml';
  a.click();
  URL.revokeObjectURL(a.href);
}

function resetAll() {
  endpoints = [
    { name: 'native', url: 'https://api.maxplus-ai.cc', weight: 100, prefix: '', key: '', format: 'anthropic' },
    { name: 'aws', url: 'https://api.maxplus-ai.cc/claude-aws', weight: 90, prefix: 'aws/', key: '', format: 'anthropic' },
    { name: 'mirror', url: 'https://api.maxplus-ai.cc/mirrorpools', weight: 70, prefix: '', key: '', format: 'anthropic' }
  ];
  models = [
    { name: 'claude-opus-4-7', eps: ['native', 'aws', 'mirror'] },
    { name: 'claude-opus-4-6', eps: ['native', 'aws', 'mirror'] },
    { name: 'claude-sonnet-4-6', eps: ['native', 'aws', 'mirror'] },
    { name: 'claude-sonnet-4-5', eps: ['native', 'aws', 'mirror'] },
    { name: 'claude-haiku-4-5', eps: ['native', 'aws', 'mirror'] },
    { name: 'gpt-5.5', eps: ['native'] },
    { name: 'gpt-5.4', eps: ['native'] },
    { name: 'gpt-5.4-mini', eps: ['native'] }
  ];
  aliases = [
    { name: 'opus', target: 'claude-opus-4-7' },
    { name: 'sonnet', target: 'claude-sonnet-4-6' },
    { name: 'haiku', target: 'claude-haiku-4-5' }
  ];
  const s = (id, v) => { const el = document.getElementById(id); if (el) el.value = v; };
  s('cfg-listen', '127.0.0.1:8080'); s('cfg-retries', '3'); s('cfg-delay', '100ms');
  s('cfg-cb-fail', '3'); s('cfg-cb-timeout', '30s');
  renderAll();
}

function escHtml(s) { return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;'); }
function renderAll() { renderEndpoints(); renderModels(); renderAliases(); }

document.addEventListener('DOMContentLoaded', renderAll);
