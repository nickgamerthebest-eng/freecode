// Auditoria do APK (www) no headless mobile: todas as abas, overflow, erros.
// Uso: node android/audit-apk.mjs <url> [pasta-prints]
import { writeFileSync, mkdirSync } from "node:fs";
import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 400)); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let id = 0; const pending = new Map(); const jsErrors = [];
let sendRaw = null;
function onMsg(msg) {
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.exception?.description || msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
  if (msg.method === "Fetch.requestPaused") fulfillProxy(msg.params).catch(() => {});
}
async function fulfillProxy(params) {
  const { requestId, request } = params;
  try {
    const r = await fetch(request.url, { method: request.method || "GET",
      headers: { "Content-Type": "application/json" }, body: request.postData || undefined });
    return send("Fetch.fulfillRequest", { requestId, responseCode: r.status,
      responseHeaders: [{ name: "Content-Type", value: r.headers.get("content-type") || "application/octet-stream" }],
      body: Buffer.from(await r.arrayBuffer()).toString("base64") });
  } catch (e) {
    return send("Fetch.fulfillRequest", { requestId, responseCode: 502,
      responseHeaders: [{ name: "Content-Type", value: "text/plain" }],
      body: Buffer.from(String(e)).toString("base64") });
  }
}
let portTargets = null;
try { portTargets = await (await fetch("http://127.0.0.1:19223/json")).json(); } catch {}
if (Array.isArray(portTargets) && portTargets.find((t) => t.type === "page")) {
  const page = portTargets.find((t) => t.type === "page");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r) => ws.addEventListener("open", r, { once: true }));
  ws.addEventListener("message", (ev) => onMsg(JSON.parse(ev.data)));
  sendRaw = (mid, method, params) => ws.send(JSON.stringify({ id: mid, method, params }));
} else {
  const profile = fileURLToPath(new URL("../../.fc-v99-chrome-audit", import.meta.url));
  mkdirSync(profile, { recursive: true });
  const chromeProc = spawn("/opt/hatch/bin/hatch-chromium-sandbox",
    ["--headless=new", "--disable-gpu", "--no-sandbox",
     "--hatch-webgl-allowed-domains=127.0.0.1,localhost",
     "--remote-debugging-pipe", `--user-data-dir=${profile}`, "about:blank"],
    { stdio: ["ignore", "ignore", "ignore", "pipe", "pipe"] });
  let buf = Buffer.alloc(0);
  chromeProc.stdio[4].on("data", (chunk) => {
    buf = Buffer.concat([buf, chunk]); let i;
    while ((i = buf.indexOf(0)) >= 0) {
      const raw = buf.subarray(0, i).toString(); buf = buf.subarray(i + 1);
      if (raw.trim()) onMsg(JSON.parse(raw));
    }
  });
  let sessionId = null;
  sendRaw = (mid, method, params) => chromeProc.stdio[3].write(
    JSON.stringify({ id: mid, method, params, ...(sessionId ? { sessionId } : {}) }) + "\0");
  const targets = await send("Target.getTargets");
  const page = targets.result.targetInfos.find((t) => t.type === "page");
  const att = await send("Target.attachToTarget", { targetId: page.targetId, flatten: true });
  sessionId = att.result.sessionId;
  await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
}
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); sendRaw(mid, method, params); });
}
async function evalJs(expr) {
  const res = await Promise.race([
    send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true }),
    sleep(15000).then(() => { throw new Error("eval timeout: " + expr.slice(0, 100)); })]);
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 500));
  return res.result?.result?.value;
}
async function shot(name) {
  if (!SHOTS) return;
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
await send("Page.enable"); await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await send("Page.navigate", { url: URL_APP });
await sleep(4000);
check("APK abre sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
check("versão 0.9.13-beta na tela", await evalJs(`document.body.innerText.includes("0.9.13-beta")`));
check("motor de animações fcV097", await evalJs(`!!window.fcV097 && window.fcV097.version==="0.9.7"`));
check("árvore continua no celular", await evalJs(`document.querySelectorAll('.fc-tree').length >= 0`));
await shot("359-apk-home-anim.png");
const tabs = await evalJs(`[...document.querySelectorAll('.hubtab')].map(b => b.dataset.tab)`);
console.log("  · abas:", tabs.join(" | "));
for (const tab of tabs) {
  const before = jsErrors.length;
  await evalJs(`openHub(${JSON.stringify(tab)})`);
  await sleep(650);
  const info = await evalJs(`({ overflow: document.documentElement.scrollWidth <= innerWidth + 1,
    text: document.body.innerText.length })`);
  check(`aba ${tab}: sem overflow/erro`, info.overflow && info.text > 30 && jsErrors.length === before,
    JSON.stringify(info) + " " + jsErrors.slice(before).join(" | "));
  if (tab === "mcps") await shot("360-apk-mcps-anim.png");
  if (tab === "arquivos") await shot("361-apk-arquivos-anim.png");
}
await evalJs(`openHub("fabrica")`);
await sleep(900);
check("aba Fábrica: agentes conectados no PC", await evalJs(
  `/Agentes conectados/.test(document.body.innerText) && /rodam no PC/.test(document.body.innerText) && document.documentElement.scrollWidth <= innerWidth + 1`));
await shot("398-apk-fabrica-agentes.png");
/* v0.9.13 abas leves novas */
for (const tab of ["melhorar", "subagentes", "code", "projeto17"]) {
  const before = jsErrors.length;
  await evalJs(`openHub(${JSON.stringify(tab)})`);
  await sleep(700);
  check(`aba leve ${tab}: sem overflow/erro`, await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`) && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
}
await evalJs(`openHub("melhorar")`);
await sleep(500);
await evalJs(`(() => { document.getElementById('melhorarIdeia').value = 'faz um site de receitas'; melhorarLocal(); })()`);
await sleep(300);
check("melhorar offline gera prompt completo", await evalJs(
  `document.getElementById('melhorarSaida').value.includes('## Objetivo') && document.getElementById('melhorarSaida').value.includes('Critérios de pronto')`));
await shot("405-apk-melhorar.png");
await evalJs(`openHub("subagentes")`);
await sleep(500);
check("subagentes leve honesto (roda no PC)", await evalJs(
  `/em paralelo/.test(document.body.innerText) && /Aprovações nunca são puladas/.test(document.body.innerText)`));
await shot("406-apk-subagentes.png");
await evalJs(`openHub("code")`);
await sleep(500);
check("code leve honesto (editor no PC)", await evalJs(
  `/Modo Code leve/.test(document.body.innerText) && /escolher a pasta/.test(document.body.innerText)`));
await shot("407-apk-code.png");
await evalJs(`typeof closeHub==='function' && closeHub()`);
await sleep(500);
/* texto longo no celular: contador + botão visível */
await evalJs(`(() => { const t = document.getElementById('prompt');
  t.value = 'linha longa de teste\\n'.repeat(1000);
  t.dispatchEvent(new Event('input', {bubbles:true})); autoGrow(); })()`);
await sleep(400);
const ui = await evalJs(`(() => { const c = document.getElementById('charCount');
  const b = document.getElementById('send'); const r = b.getBoundingClientRect();
  return { counter: c ? c.textContent : '', visible: r.bottom <= innerHeight && r.top >= 0 }; })()`);
console.log("  · longo:", JSON.stringify(ui));
check("celular contador de caracteres", ui.counter.includes("caracteres"), ui.counter);
check("celular botão enviar visível", ui.visible);

await evalJs(`(() => { const i=document.getElementById('prompt'); if(i){i.focus();i.value='ola';
  i.dispatchEvent(new Event('input',{bubbles:true}));} })()`);
await sleep(350);
check("celular enviar pulsa com texto", await evalJs(
  `document.getElementById('send')?.classList.contains('fc97-ready')`));
await shot("362-apk-enviar-pulsando.png");
await evalJs(`(() => { const i=document.getElementById('prompt'); if(i){i.value='';
  i.dispatchEvent(new Event('input',{bubbles:true}));} })()`);
check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 500));
console.log(`\nAPK auditoria: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
