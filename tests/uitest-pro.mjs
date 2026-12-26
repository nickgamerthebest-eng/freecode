// Teste visual profissional v1.1: sem árvore no desktop, animações, polimento.
// Uso: node tests/uitest-pro.mjs <url> [pasta] [prefixo] [antes|depois]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
const PREFIX = process.argv[4] || "215";
const MODE = process.argv[5] || "depois";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 500)); }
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
});
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); ws.send(JSON.stringify({ id: mid, method, params })); });
}
async function evalJs(expr) {
  const res = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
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
  console.log("  · print", name);
}
await send("Page.enable"); await send("Runtime.enable");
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
  if (await evalJs(`!!document.querySelector('[data-setup-continue]') && document.body.textContent.includes('Continuar pro FreeCode')`))
    await evalJs(`document.querySelector('[data-setup-continue]').click()`);
  await sleep(1500);
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app");
await sleep(1800);
const treeCount = await evalJs(`document.querySelectorAll('.fc-tree,.fc-pixel-tree').length`);
if (MODE === "antes") check("antes: árvore presente (referência)", treeCount >= 1, treeCount);
else {
  check("desktop sem árvore pixelada", treeCount === 0, treeCount);
  check("sem script/estilo da árvore carregado", await evalJs(
    `![...document.querySelectorAll('script,link')].some(e => /v097/.test(e.src || e.href || ''))`));
  check("camada profissional carregada", await evalJs(`!!window.fcPro`));
  const anim = await evalJs(`(() => {
    const b = document.querySelector('#sidebar .side-btn');
    const cs = getComputedStyle(b);
    return { transition: cs.transitionProperty + ' ' + cs.transitionDuration,
             composerShadow: getComputedStyle(document.getElementById('composer')).boxShadow,
             focusRule: [...document.styleSheets].some(s => { try {
               return [...s.cssRules].some(r => (r.selectorText || '').includes(':focus-visible'));
             } catch { return false; } }) };
  })()`);
  console.log("  · animação sidebar:", JSON.stringify(anim));
  check("transições suaves ativas", /transform|background/.test(anim.transition), anim.transition);
  check("foco de teclado visível (focus-visible)", anim.focusRule === true);
  /* reduz animações: interruptor existente (body.no-anim) zera transições */
  const reduced = await evalJs(`(() => { document.body.classList.add('no-anim');
    const d = getComputedStyle(document.querySelector('#sidebar .side-btn')).transitionDuration;
    document.body.classList.remove('no-anim'); return d; })()`);
  check("no-anim zera transições", reduced === "0s", reduced);
}
await shot(`${PREFIX}-home.png`);
/* digitar não traz árvore de volta */
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = 'oi'; i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
await sleep(500);
if (MODE !== "antes") check("digitar não traz árvore", await evalJs(
  `document.querySelectorAll('.fc-tree').length === 0`));
await evalJs(`(() => { const i = document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
/* loja de MCPs continua + entrada escalonada dos cartões */
await evalJs(`window.fcV11 && window.fcV11.open()`);
await waitFor(`document.body.textContent.includes('Loja de MCPs')`, "loja");
await sleep(900);
check("loja abre sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
if (MODE !== "antes") check("cartões com entrada escalonada", await evalJs(
  `document.querySelectorAll('.pro-enter').length >= 3`),
  await evalJs(`document.querySelectorAll('.pro-enter').length`));
await shot(`${PREFIX}-loja-mcps.png`);
await evalJs(`document.querySelector('.v11-close, .v10-close')?.click()`);
await sleep(500);
/* mobile estreito sem overflow */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await sleep(700);
check("mobile sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\npro (${MODE}): ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
