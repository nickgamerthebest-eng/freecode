// Teste v0.9.6-beta: arvorezinha colorida na textbox.
// Uso: node tests/uitest-v095.mjs <url> [pasta-screenshots]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 500)); }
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
    jsErrors.push(msg.params.exceptionDetails.text);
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
await sleep(1200);
check("app abriu na v0.9.6", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.6')`));

/* árvore visível com a caixa vazia */
const tree0 = await evalJs(`(() => {
  const t = document.querySelector('#composer .fc-tree');
  const input = document.getElementById('input');
  if (!t) return { exists: false };
  const cs = getComputedStyle(t);
  const fills = [...t.querySelectorAll('svg [fill]')].map(e => e.getAttribute('fill'));
  return { exists: true, opacity: cs.opacity, pointer: cs.pointerEvents,
    aria: t.getAttribute('aria-hidden'), sway: getComputedStyle(t.querySelector('svg')).animationName,
    bird: !!t.querySelector('.fc-bird'), fruits: fills.filter(f => ['#e5484d','#f59e0b','#facc15','#ec4899'].includes(f)).length,
    greens: fills.filter(f => ['#35a854','#43b75d','#67cc7a','#1f7a3d'].includes(f)).length,
    trunk: fills.includes('#8a5a33'), empty: input.value === '',
    padRight: getComputedStyle(input).paddingRight,
    rects: t.querySelectorAll('svg rect').length,
    circles: t.querySelectorAll('svg circle').length,
    crisp: t.querySelector('svg').getAttribute('shape-rendering'),
    pixelated: getComputedStyle(t.querySelector('svg')).imageRendering,
    treeBottom: t.getBoundingClientRect().bottom,
    composerTop: document.getElementById('composer').getBoundingClientRect().top,
    treeTop: t.getBoundingClientRect().top,
    onClass: document.getElementById('composer').classList.contains('fc-tree-on') };
})()`);
console.log("  · árvore vazia:", JSON.stringify(tree0));
check("árvore existe na textbox", tree0.exists);
check("árvore visível com caixa vazia", tree0.opacity === "1" && tree0.empty && tree0.onClass);
check("árvore colorida (copa verde, tronco, frutinhas)", tree0.greens >= 3 && tree0.trunk && tree0.fruits >= 4);
check("passarinho no galho", tree0.bird);
check("balançando no vento", tree0.sway === "fcTreeSway", tree0.sway);
check("decorativa: aria-hidden + sem clique", tree0.aria === "true" && tree0.pointer === "none");
check("pixel art: grade de rects, sem vetor liso", tree0.rects >= 40 && tree0.circles === 0, JSON.stringify(tree0));
check("renderização pixelada nítida", tree0.crisp === 'crispEdges' && tree0.pixelated === 'pixelated', JSON.stringify(tree0));
check("árvore EM CIMA da textbox (base na borda superior)", Math.abs(tree0.treeBottom - tree0.composerTop) <= 4 && tree0.treeTop < tree0.composerTop, JSON.stringify(tree0));
await sleep(600);
await shot("180-arvore-pixel-em-cima.png");
await evalJs(`(() => { const t=document.querySelector('#composer .fc-tree'); t.style.width='220px'; t.style.height='187px'; t.style.top='-190px'; })()`);
await sleep(400); await shot("183-arvore-pixel-closeup.png");
await evalJs(`(() => { const t=document.querySelector('#composer .fc-tree'); t.style.width=''; t.style.height=''; t.style.top=''; })()`);
await sleep(400);

/* some ao digitar */
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = 'faz um site de IA bem bonito'; i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(700);
const tree1 = await evalJs(`(() => { const t = document.querySelector('#composer .fc-tree');
  return { opacity: getComputedStyle(t).opacity, hide: t.classList.contains('fc-tree-hide'),
    burst: getComputedStyle(t.querySelector('.fc-burst i')).animationName,
    padRight: getComputedStyle(document.getElementById('input')).paddingRight }; })()`);
console.log("  · digitando:", JSON.stringify(tree1));
check("some ao digitar", tree1.hide && tree1.opacity === "0");
check("folhinhas voam ao sumir", tree1.burst === "fcLeafBurst", tree1.burst);
await shot("181-digitando-sem-arvore-pixel.png");

/* volta ao apagar tudo */
await evalJs(`(() => { const i = document.getElementById('input'); i.value = '';
  i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(800);
check("volta crescendo ao apagar tudo", await evalJs(
  `!document.querySelector('#composer .fc-tree').classList.contains('fc-tree-hide') &&
   getComputedStyle(document.querySelector('#composer .fc-tree')).opacity === '1'`));

/* some ao colar (valor muda sem digitar) */
await evalJs(`(() => { const i = document.getElementById('input');
  i.value = 'texto colado de outro lugar'; i.dispatchEvent(new Event('paste', { bubbles: true })); })()`);
await sleep(700);
check("some ao colar texto", await evalJs(
  `document.querySelector('#composer .fc-tree').classList.contains('fc-tree-hide')`));

/* slash/@ e voz preenchem por código: some; enviar limpa: volta */
await evalJs(`document.getElementById('input').value = '/skill testes'`);
await sleep(600);
check("some com slash preenchido por código", await evalJs(
  `document.querySelector('#composer .fc-tree').classList.contains('fc-tree-hide')`));
await evalJs(`document.getElementById('input').value = ''`);
await sleep(800);
check("volta quando a caixa é limpa (enviar)", await evalJs(
  `!document.querySelector('#composer .fc-tree').classList.contains('fc-tree-hide')`));

/* texto longo: some e rola dentro da caixa, sem overflow */
await evalJs(`(() => { const i = document.getElementById('input');
  i.value = 'linha bem longa '.repeat(60); i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(600);
check("texto longo sem overflow horizontal",
  await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await evalJs(`(() => { const i = document.getElementById('input'); i.value = '';
  i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(700);

/* animações desligadas: árvore parada, some/aparece sem movimento */
await evalJs(`document.body.classList.add('no-anim')`);
await sleep(150);
const noAnim = await evalJs(`(() => { const t = document.querySelector('#composer .fc-tree');
  return { sway: getComputedStyle(t.querySelector('svg')).animationName,
    trans: getComputedStyle(t).transitionDuration }; })()`);
check("interruptor para o balanço", noAnim.sway === "none", noAnim.sway);
await evalJs(`(() => { const i = document.getElementById('input'); i.value = 'oi';
  i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(250);
check("sem animação, some na hora", await evalJs(
  `getComputedStyle(document.querySelector('#composer .fc-tree')).opacity === '0'`));
await evalJs(`(() => { document.body.classList.remove('no-anim');
  const i = document.getElementById('input'); i.value = '';
  i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
await sleep(700);

/* mobile */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(700);
check("mobile sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
check("árvore visível no mobile (caixa vazia)", await evalJs(
  `getComputedStyle(document.querySelector('#composer .fc-tree')).opacity === '1'`));
await shot("182-arvore-pixel-mobile.png");

check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv0.9.6: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
