// Texto longo (bug do Nick): 5k/20k/100k/150k caracteres na GUI real.
// Uso: node tests/longtext-v11.mjs <url> [pasta-prints]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 400)); }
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
  const res = await Promise.race([
    send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true }),
    sleep(20000).then(() => { throw new Error("eval timeout"); })]);
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 500));
  return res.result?.result?.value;
}
async function shot(name) {
  if (!SHOTS) return;
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
await send("Page.enable"); await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await sleep(2500);
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
  await sleep(1200);
  if (await evalJs(`!!document.querySelector('[data-setup-skip]')`))
    await evalJs(`document.querySelector('[data-setup-skip]').click()`);
  await sleep(1200);
  if (await evalJs(`document.body.textContent.includes('Continuar pro FreeCode')`))
    await evalJs(`document.querySelector('[data-setup-continue]').click()`);
  await sleep(2000);
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await sleep(1000);
}
for (const n of [5000, 20000, 100000, 150000]) {
  const before = await evalJs(`document.querySelectorAll('#chat .msg.assistant').length`);
  await evalJs(`(() => { const i = document.getElementById('input');
    i.value = ('linha de teste com código e emoji 🔥\\n'.repeat(${Math.ceil(n / 38)})).slice(0, ${n});
    i.dispatchEvent(new Event('input', {bubbles:true})); i.focus(); })()`);
  await sleep(400);
  const ui = await evalJs(`(() => { const b = document.getElementById('send-btn');
    const r = b.getBoundingClientRect(); const c = document.getElementById('char-counter');
    return { counter: c && !c.classList.contains('hidden') ? c.textContent : '',
      sendVisible: r.bottom <= innerHeight && r.top >= 0 && !b.disabled,
      inputH: document.getElementById('input').getBoundingClientRect().height }; })()`);
  console.log(`  · ${n}:`, JSON.stringify(ui));
  check(`${n} contador aparece`, ui.counter.includes("caracteres"), ui.counter);
  check(`${n} botão enviar visível e ativo`, ui.sendVisible, JSON.stringify(ui));
  if (n === 20000) await shot("231-texto-longo.png");
  await evalJs(`document.getElementById('send-btn').click()`);
  let answered = false;
  for (let t = 0; t < 30; t++) {
    await sleep(700);
    const now = await evalJs(`({ a: document.querySelectorAll('#chat .msg.assistant').length,
      info: [...document.querySelectorAll('#chat .msg.info')].map(e => e.textContent).join(' | ').slice(0,300),
      sending: document.getElementById('send-btn').disabled })`);
    if (now.a > before && !now.sending) { answered = true; break; }
    if (now.info && !now.sending) { console.log("  · info:", now.info); break; }
  }
  check(`${n} enviou e respondeu (mock)`, answered);
  check(`${n} caixa limpa depois de enviar`, await evalJs(
    `document.getElementById('input').value.length === 0`));
}
check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\ntexto longo: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
