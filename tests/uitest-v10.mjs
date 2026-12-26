// Teste v1.0: publicar, celular, Modo Spec, backup, teste visual.
// Uso: node tests/uitest-v097.mjs <url> [pasta-screenshots]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 600)); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const targets = await (await fetch("http://127.0.0.1:19222/json")).json();
const page = targets.find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let id = 0; const pending = new Map(); const jsErrors = [];
ws.addEventListener("message", (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.exception?.description || msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
});
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); ws.send(JSON.stringify({ id: mid, method, params })); });
}
async function evalJs(expr) {
  const res = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 700));
  return res.result?.result?.value;
}
async function waitFor(expr, label, timeout = 30000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(180);
  }
  throw new Error("timeout: " + label);
}
async function shot(name) {
  if (!SHOTS) return;
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
  console.log("  · print", name);
}
await send("Page.enable"); await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`))
  await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 90000);
await sleep(1500);
check("app abriu na v1.0.0", await evalJs(`document.getElementById('version-badge').textContent.includes('1.0.0')`));
check("fcV10 exposto", await evalJs(`!!window.fcV10 && typeof window.fcV10.open === 'function'`));
const nav = await evalJs(`[...document.querySelectorAll('#sidebar button')].map(b => b.textContent.trim()).filter(Boolean)`);
console.log("  · sidebar:", JSON.stringify(nav));
for (const label of ["Publicar", "Celular", "Modo Spec", "Backup", "Teste visual"])
  check("sidebar tem " + label, nav.some(s => s.includes(label)), JSON.stringify(nav));

async function openView(view, shotName) {
  await evalJs(`window.fcV10.open(${JSON.stringify(view)})`);
  await sleep(1400);
  const info = await evalJs(`(() => { const r = document.getElementById('v10-root');
    return { text: (r?.innerText || '').slice(0, 4000), overflow: document.documentElement.scrollWidth <= innerWidth + 1 }; })()`);
  console.log("  · view", view, JSON.stringify(info.text.slice(0, 160)));
  check("view " + view + " abriu com conteúdo", info.text.length > 40, info.text);
  check("view " + view + " sem overflow", info.overflow);
  if (shotName) await shot(shotName);
  return info;
}

/* Publicar: prévia com index.html e aviso de público */
const pub = await openView("publicar", "200-publicar.png");
check("publicar mostra prévia/arquivos", /index\.html|arquivo/i.test(pub.text), pub.text);
check("publicar avisa que fica público", /públic/i.test(pub.text), pub.text);

/* Celular: status + aviso de teste */
const cel = await openView("celular", "201-celular.png");
check("celular explica limite sem push", /push|mesma rede|sincroniza/i.test(cel.text), cel.text);
await evalJs(`fetch('/api/v10/phone/test', {method:'POST', headers:{'Content-Type':'application/json'}, body:'{}'}).then(r=>r.json())`);
await sleep(600);
const pendingCount = await evalJs(`fetch('/api/v10/state').then(r=>r.json()).then(d=>d.phone.pendingCount)`);
check("aviso de teste virou pendência", pendingCount >= 1, pendingCount);

/* Spec: gerar, aprovar tudo, executar libera */
await openView("spec", null);
await evalJs(`(() => { const ta = document.querySelector('#v10-root textarea');
  if (ta) { ta.value = 'site de receitas da vovó'; ta.dispatchEvent(new Event('input', {bubbles:true})); } })()`);
await evalJs(`(() => { const btns=[...document.querySelectorAll('#v10-root button')];
  const b = btns.find(x => /gerar/i.test(x.textContent)); if (b) b.click(); })()`);
await sleep(2500);
const specInfo = await evalJs(`fetch('/api/v10/state').then(r=>r.json()).then(d=>({exists:d.spec.exists, sections:(d.spec.sections||[]).length, approved:d.spec.approved}))`);
console.log("  · spec:", JSON.stringify(specInfo));
check("spec gerada com 6 seções", specInfo.exists && specInfo.sections === 6, JSON.stringify(specInfo));
await shot("202-modo-spec.png");
await evalJs(`(async () => { const d = await (await fetch('/api/v10/state')).json();
  for (const sec of d.spec.sections)
    await fetch('/api/v10/spec/approve', {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify({sectionId: sec.id, approved: true})});
})()`);
await sleep(600);
const specApproved = await evalJs(`fetch('/api/v10/state').then(r=>r.json()).then(d=>d.spec.approved)`);
check("spec aprovada seção por seção", specApproved === true);

/* Backup: exportar sem segredos */
await openView("backup", "203-backup.png");
const bk = await evalJs(`fetch('/api/v10/backup/export', {method:'POST', headers:{'Content-Type':'application/json'},
  body: JSON.stringify({include:{account:true,projects:true,memory:true,config:true,skills:true,conversations:true}})}).then(r=>r.json())`);
console.log("  · backup:", JSON.stringify(bk).slice(0, 220));
check("backup exportou arquivo", bk.ok && bk.filename && bk.size > 0, JSON.stringify(bk));

/* Visual: antes/depois + comparar */
await openView("visual", null);
const vis = await evalJs(`(async () => {
  const post = (p, b) => fetch(p, {method:'POST', headers:{'Content-Type':'application/json'}, body: JSON.stringify(b)}).then(r=>r.json());
  const before = await post('/api/v10/visual/capture', {title:'Página', phase:'before', html:'<h1>Oi</h1>'});
  const after = await post('/api/v10/visual/capture', {title:'Página', phase:'after', html:'<h1>Oi</h1><p>Novo</p><p>Mais</p>'});
  const cmp = await post('/api/v10/visual/compare', {beforeId: before.id, afterId: after.id});
  return { before: before.id, after: after.id, score: cmp.diffScore, summary: cmp.summary };
})()`);
console.log("  · visual:", JSON.stringify(vis));
check("visual comparou antes/depois", vis.score > 0 && vis.score <= 1, JSON.stringify(vis));
await evalJs(`window.fcV10.open("visual")`);
await sleep(1400);
await shot("204-teste-visual.png");

/* mobile sem overflow nas views novas */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(700);
for (const view of ["publicar", "spec", "backup"]) {
  await evalJs(`window.fcV10.open(${JSON.stringify(view)})`);
  await sleep(900);
  check("mobile " + view + " sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
}
await shot("205-v10-mobile.png");

check("zero erros JS na rodada toda", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv1.0: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
