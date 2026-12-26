// Teste v0.9.4-beta: pontinhos animados + fontes + organização.
// Uso: node tests/uitest-v094.mjs <url> [pasta-screenshots]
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
check("app abriu na v0.9.4", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.4')`));

/* fontes por papel */
const fonts = await evalJs(`(() => {
  const h = document.querySelector('h1,h2,.brand');
  return { body: getComputedStyle(document.body).fontFamily,
    display: h ? getComputedStyle(h).fontFamily : '',
    loaded: [...document.fonts].filter(f => f.status === 'loaded').map(f => f.family) };
})()`);
console.log("  · fontes:", JSON.stringify(fonts));
check("fonte de texto aplicada", /FC Texto/.test(fonts.body), fonts.body);
check("fonte display nos títulos", /FC Display/.test(fonts.display), fonts.display);
check("fontes embutidas carregaram", fonts.loaded.length >= 2, fonts.loaded.join(","));

/* pontinhos animados no chat */
await evalJs(`(() => {
  const chat = document.getElementById('chat');
  const el = window.fcThinkingEl('pensando');
  el.id = 'fc-test-thinking';
  chat.appendChild(el);
})()`);
await sleep(700);
const dots = await evalJs(`(() => {
  const el = document.getElementById('fc-test-thinking');
  const is = [...el.querySelectorAll('.fc-dots i')];
  return { n: is.length, paw: !!el.querySelector('.fc-paw'),
    anims: is.map(i => getComputedStyle(i).animationName),
    delays: is.map(i => getComputedStyle(i).animationDelay),
    bubble: getComputedStyle(is[0], '::after').animationName,
    label: el.textContent.includes('pensando') };
})()`);
console.log("  · pontinhos:", JSON.stringify(dots));
check("3 pontinhos protagonistas", dots.n === 3);
check("patinha discreta ao lado", dots.paw);
check("onda animada nos pontinhos", dots.anims.every(a => a === 'fcDotWave'), dots.anims.join(","));
check("onda um depois do outro (delays)", dots.delays[0] !== dots.delays[1] && dots.delays[1] !== dots.delays[2], dots.delays.join(","));
check("bolhinhas subindo", dots.bubble === 'fcBubble', dots.bubble);
await evalJs(`(() => { const el = document.getElementById('fc-test-thinking');
  el.style.cssText = 'position:fixed;left:50%;top:46%;transform:translateX(-50%);z-index:99;font-size:17px;background:#141414;border:1px solid #363636;border-radius:999px;padding:12px 22px';
})()`);
await sleep(450);
await shot("150-pontinhos-pensando.png");

/* animações desligáveis */
await evalJs(`document.body.classList.add('no-anim')`);
await sleep(150);
check("interruptor desliga a animação dos pontinhos",
  await evalJs(`getComputedStyle(document.querySelector('#fc-test-thinking .fc-dots i')).animationName === 'none'`));
await evalJs(`document.body.classList.remove('no-anim'); document.getElementById('fc-test-thinking').remove()`);

/* organização: sem overflow, monocromático fora da Empresa */
check("sem overflow horizontal desktop",
  await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
const mono = await evalJs(`(() => {
  let bad = 0, total = 0;
  document.querySelectorAll('#app *').forEach(el => {
    if (el.closest('#empresa-view,.empresa-view,canvas')) return;
    const c = getComputedStyle(el).color.match(/\\d+/g);
    if (!c) return; total++;
    if (!(c[0] === c[1] && c[1] === c[2])) bad++;
  });
  return { bad, total };
})()`);
console.log("  · monocromático:", JSON.stringify(mono));
check("UI fora da Empresa só cinza", mono.bad === 0, JSON.stringify(mono));
await shot("151-principal-tipografia.png");

/* configurações organizadas */
await evalJs(`document.getElementById('open-settings')?.click()`);
await sleep(900);
await shot("152-configuracoes-organizadas.png");
check("configurações abrem sem overflow",
  await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await evalJs(`document.querySelector('#settings .close-btn, #settings [data-close]')?.click()`);

/* mobile */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(700);
check("mobile sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await shot("153-mobile-v094.png");

check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv0.9.4: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
