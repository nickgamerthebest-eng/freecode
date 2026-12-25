// Teste dos bugs relatados na v0.3.0: animações, autocomplete slash, seletor de effort.
// Uso: node tests/uitest-bugs.mjs <url-do-freecode> <pasta-screenshots>
import { writeFileSync, mkdirSync } from "node:fs";

const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "preview";
mkdirSync(SHOTS, { recursive: true });

let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, extra); }
}
const targets = await (await fetch("http://127.0.0.1:19222/json")).json();
const page = targets.find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let id = 0;
const pending = new Map();
const jsErrors = [];
ws.addEventListener("message", (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown") jsErrors.push(msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
});
function send(method, params = {}) {
  return new Promise((resolve) => {
    const mid = ++id;
    pending.set(mid, resolve);
    ws.send(JSON.stringify({ id: mid, method, params }));
  });
}
async function evalJs(expr) {
  const res = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 400));
  return res.result?.result?.value;
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
async function waitFor(expr, label, timeout = 15000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(120);
  }
  throw new Error("timeout esperando: " + label);
}
async function shot(name) {
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
// eventos reais de entrada (mouse/teclado de verdade, não dispatch sintético)
async function mouse(x, y, type = "mouseMoved") {
  await send("Input.dispatchMouseEvent", { type, x, y, button: type === "mouseMoved" ? "none" : "left", clickCount: type === "mouseMoved" ? 0 : 1 });
}
async function clickAt(x, y) { await mouse(x, y, "mousePressed"); await sleep(40); await mouse(x, y, "mouseReleased"); }
async function centerOf(sel, idx = 0) {
  return evalJs(`(()=>{const el=document.querySelectorAll(${JSON.stringify(sel)})[${idx}];
    const r=el.getBoundingClientRect();return {x:r.left+r.width/2,y:r.top+r.height/2,left:r.left,top:r.top,right:r.right,bottom:r.bottom,width:r.width,height:r.height}})()`);
}
async function clickSel(sel, idx = 0) { const c = await centerOf(sel, idx); await clickAt(c.x, c.y); }
async function pressKey(key, code = key) {
  await send("Input.dispatchKeyEvent", { type: "keyDown", key, code, windowsVirtualKeyCode: { Enter: 13, Tab: 9, Escape: 27, ArrowDown: 40, ArrowUp: 38 }[key] || 0 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key, code });
}
async function typeText(text) { await send("Input.insertText", { text }); }
const inputVal = () => evalJs(`document.getElementById('input').value`);
async function clearInput() {
  await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value='';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
}

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`location.href.startsWith("http") && document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await clickSel("#setup-finish");
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 20000);
await sleep(600);
check("app abriu (v0.6)", await evalJs(`document.querySelector('.hero-title').textContent.includes('v0.6')`));

/* ---------- animações ---------- */
check("glow do fundo sem filter blur animado", await evalJs(
  `getComputedStyle(document.querySelector('.bg-glow')).filter === 'none'`));
check("sessões não têm animação (não re-animam a cada render)", await evalJs(
  `getComputedStyle(document.querySelector('.session')).animationName === 'none'`));
const logoY1 = await evalJs(`document.querySelector('#hero .logo-full').getBoundingClientRect().top`);
await sleep(700);
const logoY2 = await evalJs(`document.querySelector('#hero .logo-full').getBoundingClientRect().top`);
check("logo flutua suave (deslocamento pequeno, sem pulo)", Math.abs(logoY2 - logoY1) <= 4, `dy=${Math.abs(logoY2 - logoY1)}`);
await send("Emulation.setEmulatedMedia", { features: [{ name: "prefers-reduced-motion", value: "reduce" }] });
await sleep(150);
check("prefers-reduced-motion desliga animações de verdade", await evalJs(
  `getComputedStyle(document.querySelector('#hero .logo-full')).animationName === 'none'`));
await send("Emulation.setEmulatedMedia", { features: [] });

/* ---------- autocomplete slash ---------- */
await evalJs(`document.getElementById('input').focus()`);
await typeText("/");
await sleep(350);
check("slash abre com 43 comandos", await evalJs(
  `!document.getElementById('slash-pop').classList.contains('hidden') && document.querySelectorAll('.slash-row').length === 43`));
check("lista slash rola (não estoura/espreme)", await evalJs(
  `(()=>{const p=document.getElementById('slash-pop');const r=document.querySelector('.slash-row').getBoundingClientRect();
    return p.scrollHeight > p.clientHeight && getComputedStyle(p).overflowY === 'auto' && r.height >= 34})()`));
await shot("20-slash-aberto.png");
// hover real: seleção acompanha SEM reconstruir a lista (identidade do elemento preservada)
await evalJs(`document.querySelectorAll('.slash-row')[3].dataset.marker='vivo'`);
const row3 = await centerOf(".slash-row", 3);
await mouse(row3.x, row3.y);
await sleep(350);
check("hover seleciona a linha", await evalJs(`document.querySelectorAll('.slash-row')[3].classList.contains('sel')`));
check("hover NÃO reconstrói a lista (sem loop/piscada)", await evalJs(
  `document.querySelectorAll('.slash-row')[3].dataset.marker === 'vivo'`));
const row3b = await centerOf(".slash-row", 3);
await mouse(row3b.x + 30, row3b.y);
await sleep(300);
check("lista estável sob o mouse parado", await evalJs(
  `document.querySelectorAll('.slash-row')[3].dataset.marker === 'vivo' && document.querySelectorAll('.slash-row')[3].classList.contains('sel')`));
// setas: navega, rola junto e dá a volta (seleção estava na linha 3 pelo hover)
for (let i = 0; i < 29; i++) await pressKey("ArrowDown");
await sleep(300);
check("seta pra baixo chega no último e rola junto", await evalJs(
  `(()=>{const rows=document.querySelectorAll('.slash-row');const sel=rows[32];
    const p=document.getElementById('slash-pop').getBoundingClientRect();const r=sel.getBoundingClientRect();
    return sel.classList.contains('sel') && r.top >= p.top - 2 && r.bottom <= p.bottom + 2})()`));
await pressKey("ArrowDown");
await sleep(200);
check("seta dá a volta pro primeiro", await evalJs(`document.querySelectorAll('.slash-row')[0].classList.contains('sel')`));
await pressKey("ArrowUp");
await sleep(200);
check("seta pra cima dá a volta pro último", await evalJs(`document.querySelectorAll('.slash-row')[32].classList.contains('sel')`));
// Esc fecha
await pressKey("Escape");
await sleep(200);
check("Esc fecha o autocomplete", await evalJs(`document.getElementById('slash-pop').classList.contains('hidden')`));
// filtrar + Enter em comando com argumento: completa e espera o valor
await clearInput();
await typeText("/ef");
await sleep(300);
check("filtro reduz pra /effort", await evalJs(
  `document.querySelectorAll('.slash-row').length === 1 && document.querySelector('.slash-row').dataset.value === '/effort'`));
await pressKey("Enter");
await sleep(250);
check("Enter em /effort completa e espera argumento (não executa)", (await inputVal()) === "/effort ");
await typeText("max");
await pressKey("Enter");
await sleep(600);
check("/effort max aplicou no seletor", await evalJs(`document.getElementById('effort-label').textContent === 'max'`));
// Tab completa comando sem argumento; Enter executa
await clearInput();
await typeText("/pl");
await sleep(250);
await pressKey("Tab");
await sleep(200);
check("Tab completa /plan", (await inputVal()) === "/plan");
await pressKey("Enter");
await sleep(600);
check("Enter executa /plan (modo Plan)", await evalJs(`document.getElementById('mode-label').textContent === 'Plan'`));
// clique real do mouse num comando executa
await clearInput();
await typeText("/bu");
await sleep(300);
await clickSel(".slash-row", 0);
await sleep(600);
check("clique do mouse executa /build", await evalJs(`document.getElementById('mode-label').textContent === 'Build'`));
check("foco volta pro prompt depois do comando", await evalJs(`document.activeElement.id === 'input'`));

/* ---------- seletor de effort ---------- */
await clickSel("#effort-btn");
await sleep(400);
check("effort abre com 5 opções", await evalJs(
  `!document.getElementById('effort-picker').classList.contains('hidden') && document.querySelectorAll('#effort-picker .opt-row').length === 5`));
check("effort atual (max) destacado", await evalJs(
  `document.querySelector('#effort-picker .opt-row.sel')?.dataset.effort === 'max'`));
check("popover ancorado perto do botão de effort", await evalJs(
  `(()=>{const b=document.getElementById('effort-btn').getBoundingClientRect();
    const p=document.getElementById('effort-picker').getBoundingClientRect();
    const c=document.getElementById('composer').getBoundingClientRect();
    return Math.abs(p.left - b.left) < 260 && p.bottom <= c.top + 4 && p.left >= 0 && p.right <= innerWidth})()`));
await shot("21-effort-aberto.png");
// cada esforço: clica, confere label, reabre e confere destaque + persistência no servidor
for (const [idx, idEff] of [[0, "low"], [1, "medium"], [2, "high"], [3, "xhigh"], [4, "max"]]) {
  if (await evalJs(`document.getElementById('effort-picker').classList.contains('hidden')`)) {
    await clickSel("#effort-btn"); await sleep(350);
  }
  await clickSel("#effort-picker .opt-row", idx);
  await sleep(450);
  const label = await evalJs(`document.getElementById('effort-label').textContent`);
  const persisted = await evalJs(`fetch('/api/state').then(r=>r.json()).then(s=>s.effort)`);
  check(`effort ${idEff}: aplica e persiste`, label === idEff && persisted === idEff, `label=${label} server=${persisted}`);
  check(`effort ${idEff}: popover fecha ao escolher`, await evalJs(
    `document.getElementById('effort-picker').classList.contains('hidden')`));
}
await clickSel("#effort-btn");
await sleep(350);
check("reabrir mostra max selecionado", await evalJs(
  `document.querySelector('#effort-picker .opt-row.sel')?.dataset.effort === 'max'`));
await pressKey("Escape");
await sleep(200);
check("Esc fecha o effort", await evalJs(`document.getElementById('effort-picker').classList.contains('hidden')`));
await clickSel("#effort-btn");
await sleep(350);
await clickAt(640, 120); // clique fora
await sleep(250);
check("clique fora fecha o effort", await evalJs(`document.getElementById('effort-picker').classList.contains('hidden')`));
await clickSel("#effort-btn");
await sleep(350);
await clickSel("#effort-btn"); // toggle
await sleep(250);
check("clicar de novo no botão fecha (toggle)", await evalJs(
  `document.getElementById('effort-picker').classList.contains('hidden')`));

/* ---------- outros seletores do composer ---------- */
await clickSel("#mode-btn");
await sleep(350);
check("mode abre ancorado com Build selecionado", await evalJs(
  `!document.getElementById('mode-picker').classList.contains('hidden') &&
   document.querySelectorAll('#mode-picker .opt-row').length === 2 &&
   document.querySelector('#mode-picker .opt-row.sel b').textContent.includes('Build')`));
await clickSel("#mode-picker .opt-row", 1);
await sleep(500);
check("mode Plan pelo seletor", await evalJs(`document.getElementById('mode-label').textContent === 'Plan'`));
await clickSel("#mode-btn");
await sleep(350);
await clickSel("#mode-picker .opt-row", 0);
await sleep(500);
check("mode Build pelo seletor", await evalJs(`document.getElementById('mode-label').textContent === 'Build'`));
await clickSel("#model-btn");
await sleep(400);
check("modelos abre com busca focada e selecionado destacado", await evalJs(
  `!document.getElementById('model-picker').classList.contains('hidden') &&
   document.activeElement.id === 'model-search' &&
   !!document.querySelector('.model-row.sel')`));
await typeText("pollinations");
await sleep(300);
check("busca de modelos filtra", await evalJs(`document.querySelectorAll('.model-row').length >= 1`));
await pressKey("Escape");
await sleep(200);
check("Esc fecha modelos", await evalJs(`document.getElementById('model-picker').classList.contains('hidden')`));

/* ---------- mobile ---------- */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(500);
await evalJs(`document.getElementById('input').focus()`);
await typeText("/");
await sleep(350);
check("mobile: slash dentro da tela", await evalJs(
  `(()=>{const p=document.getElementById('slash-pop').getBoundingClientRect();
    return p.left >= 0 && p.right <= innerWidth + 1 && document.documentElement.scrollWidth <= 392})()`));
await shot("22-slash-mobile.png");
await pressKey("Escape");
await clickSel("#effort-btn");
await sleep(400);
check("mobile: effort dentro da tela", await evalJs(
  `(()=>{const p=document.getElementById('effort-picker').getBoundingClientRect();
    return !document.getElementById('effort-picker').classList.contains('hidden') && p.left >= 0 && p.right <= innerWidth + 1})()`));
await shot("23-effort-mobile.png");

check("sem erros de JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nResultado bugs: ${passed} passaram, ${failed} falharam`);
ws.close();
process.exit(failed ? 1 : 0);
