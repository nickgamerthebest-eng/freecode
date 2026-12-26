// Auditoria completa v1.1 (regra do Nick: testar tudo antes de mandar).
// Clica todas as telas/abas do desktop, confere overflow/erro JS/texto,
// fluxos com mock: mensagem, aprovar ferramenta, MCP, backup, spec.
// Uso: node tests/audit-v11.mjs <url> [pasta-prints]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0; const bugs = [];
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; bugs.push(name + " :: " + String(extra).slice(0, 300));
    console.log("  ❌", name, String(extra).slice(0, 400)); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const targets = await (await fetch("http://127.0.0.1:19223/json")).json();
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
  if (msg.method === "Log.entryAdded" && msg.params.entry.level === "error")
    jsErrors.push("console: " + msg.params.entry.text);
});
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); ws.send(JSON.stringify({ id: mid, method, params })); });
}
async function evalJs(expr) {
  const res = await Promise.race([
    send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true }),
    sleep(12000).then(() => { throw new Error("eval timeout: " + expr.slice(0, 120)); })]);
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 700));
  return res.result?.result?.value;
}
async function waitFor(expr, label, timeout = 60000) {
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
}
const overflow = () => evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`);
async function closeOverlays() {
  await evalJs(`document.querySelectorAll('.v10-close,.v11-close,#settings-close')
    .forEach(b => { if (b.offsetParent) b.click(); })`);
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await sleep(350);
}
await send("Page.enable"); await send("Runtime.enable"); await send("Log.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
  await sleep(1200);
  if (await evalJs(`!!document.querySelector('[data-setup-skip]')`))
    await evalJs(`document.querySelector('[data-setup-skip]').click()`);
  await sleep(1200);
  if (await evalJs(`document.body.textContent.includes('Continuar pro FreeCode')`))
    await evalJs(`document.querySelector('[data-setup-continue]').click()`);
  await sleep(1500);
  await closeOverlays();
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app");
await sleep(1500);
check("sem árvore no desktop", await evalJs(`document.querySelectorAll('.fc-tree').length === 0`));

/* todas as telas da sidebar, clicadas de verdade */
const nav = await evalJs(`[...document.querySelectorAll('#sidebar button')]
  .filter(b => b.offsetParent).map(b => ({id: b.id, label: b.textContent.trim().slice(0, 40)}))`);
console.log("  · sidebar:", nav.map(n => n.label || n.id).join(" | "));
const shotFor = { "side-empresa": "220-empresa.png", "side-studio-ide": "221-ide.png",
  "side-v08-store": "222-loja.png" };
nav.sort((a, b) => (a.id === "side-empresa" ? 1 : 0) - (b.id === "side-empresa" ? 1 : 0));
for (const item of nav) {
  if (!item.id || item.id === "side-new") continue;
  const before = jsErrors.length;
  await evalJs(`document.getElementById(${JSON.stringify(item.id)})?.click()`);
  await sleep(750);
  const info = await evalJs(`({ text: document.body.innerText.length,
    overflow: document.documentElement.scrollWidth <= innerWidth + 1 })`);
  check(`tela ${item.label || item.id}: abre sem overflow`, info.overflow && info.text > 50,
    JSON.stringify(info));
  check(`tela ${item.label || item.id}: sem erro JS novo`, jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (shotFor[item.id]) await shot(shotFor[item.id]);
  await closeOverlays();
}
/* v10/v11 views */
for (const view of ["publicar", "celular", "spec", "backup", "visual"]) {
  const before = jsErrors.length;
  await evalJs(`window.fcV10 && window.fcV10.open(${JSON.stringify(view)})`);
  await sleep(1100);
  check(`v10 ${view}: sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (view === "publicar") await shot("223-publicar.png");
  if (view === "backup") await shot("224-backup.png");
  await closeOverlays();
}
await evalJs(`window.fcV11 && window.fcV11.open()`);
await sleep(1200);
check("loja MCPs sem overflow", await overflow());
await shot("225-loja-mcps.png");
await closeOverlays();

/* configurações: todas as abas */
await evalJs(`document.getElementById('settings-btn')?.click()`);
await sleep(900);
const tabs = await evalJs(`[...document.querySelectorAll('#settings-nav button')]
  .map(b => b.textContent.trim())`);
console.log("  · config abas:", tabs.join(" | "));
for (let i = 0; i < tabs.length; i++) {
  const before = jsErrors.length;
  await evalJs(`document.querySelectorAll('#settings-nav button')[${i}]?.click()`);
  await sleep(500);
  check(`config ${tabs[i]}: sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
}
await shot("226-configuracoes.png");
await closeOverlays();

/* composer: chips de modelo/esforço/modo + slash */
for (const chip of ["model-btn", "effort-btn", "mode-btn"]) {
  if (await evalJs(`!!document.getElementById('${chip}')`)) {
    await evalJs(`document.getElementById('${chip}').click()`);
    await sleep(600);
    check(`chip ${chip} abre sem overflow`, await overflow());
    await closeOverlays();
  }
}
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = '/'; i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
await sleep(700);
check("menu slash abre", await evalJs(
  `!document.getElementById('slash-pop').classList.contains('hidden')`));
await shot("227-slash.png");
await closeOverlays();
await evalJs(`(() => { const i = document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input', {bubbles:true})); })()`);

await evalJs(`document.getElementById('side-new')?.click()`);
await sleep(900);
/* fluxo mensagem + aprovar ferramenta com provedor mock (porta 18099) */
const cfg = await fetch(new URL("/api/config", URL_APP), { method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ provider: "custom", baseURL: "http://127.0.0.1:18099/v1",
    model: "mock", apiKey: "mock" }) }).then(r => r.json()).catch(() => null);
console.log("  · config mock:", cfg ? "ok" : "falhou");
await send("Page.reload", {});
await sleep(3500);
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = 'crie o arquivo oi.txt com ola';
  i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
let approved = false;
for (let t = 0; t < 40; t++) {
  await sleep(700);
  if (await evalJs(`!!document.querySelector('.approval .btn-allow')`)) {
    await shot("228-aprovacao.png");
    await evalJs(`document.querySelector('.approval .btn-allow').click()`);
    approved = true; break;
  }
  if (await evalJs(`document.body.innerText.includes('oi.txt') && !document.querySelector('.thinking')`)) break;
}
await sleep(3500);
const chatText = await evalJs(`document.getElementById('chat')?.innerText.slice(0, 2000) || ''`);
console.log("  · chat:", chatText.replace(/\n+/g, " | ").slice(0, 400));
check("mensagem enviada e respondida (mock)", chatText.length > 20, chatText.slice(0, 200));
console.log("  · aprovação clicada:", approved);
await shot("229-chat.png");

/* mobile 390 em telas principais */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await sleep(800);
check("mobile chat sem overflow", await overflow());
await evalJs(`window.fcV11 && window.fcV11.open()`);
await sleep(1000);
check("mobile loja MCPs sem overflow", await overflow());
await shot("230-mobile-mcps.png");
await closeOverlays();

check("zero erros JS no total", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 600));
console.log(`\nauditoria: ${passed} passaram, ${failed} falharam`);
if (bugs.length) console.log("BUGS:\n- " + bugs.join("\n- "));
process.exit(failed ? 1 : 0);
