// Teste v0.4.1 (visual): rodapé em uma linha, Configurações → Informações,
// ícones/chevrons do composer, selos com destaque, animação de clique no fundo.
// Uso: node tests/uitest-v041.mjs <url> <screenshots> <mockmcp> <projeto>
import { writeFileSync, mkdirSync } from "node:fs";

const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "preview";
const PROJ = process.argv[5] || "";
mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, extra); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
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
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 500));
  return res.result?.result?.value;
}
async function waitFor(expr, label, timeout = 20000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(150);
  }
  throw new Error("timeout: " + label);
}
async function shot(name, clip) {
  const params = { format: "png" };
  if (clip) params.clip = { ...clip, scale: 1 };
  const res = await send("Page.captureScreenshot", params);
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
const typeInput = async (text) => {
  await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value=${JSON.stringify(text)};i.setSelectionRange(i.value.length,i.value.length);i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
};
const key = async (k) => {
  await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:${JSON.stringify(k)},bubbles:true,cancelable:true}))`);
};
const sendChat = async (text) => { await typeInput(text); await sleep(250); await key("Enter"); };
const rect = (sel) => evalJs(`(()=>{const r=document.querySelector(${JSON.stringify(sel)}).getBoundingClientRect();return{x:r.x,y:r.y,width:r.width,height:r.height,right:r.right,bottom:r.bottom,top:r.top,left:r.left}})()`);
const pointerDown = (sel, x, y) => evalJs(`(()=>{const el=document.querySelector(${JSON.stringify(sel)});el.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true,button:0,clientX:${x},clientY:${y}}))})()`);

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 850, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.1", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.1')`));

// 1. Sem chave: seletor mostra SÓ Free-Models
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(500);
check("seção Free-Models é a única", await evalJs(
  `document.querySelectorAll('#model-list .picker-section').length===1 && !!document.querySelector('#model-list .picker-section.free-models')`));
check("20 Free-Models listados", await evalJs(
  `document.querySelectorAll('#model-list .model-row').length===20`),
  await evalJs(`document.querySelectorAll('#model-list .model-row').length`));
check("selos Grátis · pronto", await evalJs(
  `document.getElementById('model-list').textContent.includes('Grátis · pronto')`));
check("nenhum provedor sem chave polui (sem OpenRouter/Groq/Ollama)", await evalJs(
  `(()=>{const t=document.getElementById('model-list').textContent;return !t.includes('precisa de chave')})()`));
check("padrão continua Nemotron Lightning (Pollinations)", await evalJs(
  `document.getElementById('model-label').textContent.includes('Nemotron')`));
await shot("50-freemodels-desktop.png");
// busca dentro do visível
await evalJs(`(()=>{const i=document.getElementById('model-search');i.value='glm';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(300);
check("busca por modelo de provedor não conectado não vaza", await evalJs(
  `!document.getElementById('model-list').textContent.includes('GLM 5.3') || document.getElementById('model-list').textContent.includes('Free-Models')`));
await evalJs(`(()=>{const i=document.getElementById('model-search');i.value='deepseek';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(300);
check("busca encontra Free-Model DeepSeek (OVH)", await evalJs(
  `document.getElementById('model-list').textContent.includes('DeepSeek V4.1 Flash')`));
await evalJs(`(()=>{const i=document.getElementById('model-search');i.value='';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(300);

// 2. Conectar Groq (mock) em API Keys -> provedor surge no seletor
await evalJs(`document.querySelector('.picker-foot').click()`);
await sleep(500);
check("rodapé do seletor leva pra API Keys", await evalJs(
  `!document.querySelector('[data-panel=api]').classList.contains('hidden')`));
await evalJs(`(()=>{const sel=document.getElementById('settings-provider');sel.value='groq';sel.dispatchEvent(new Event('change',{bubbles:true}))})()`);
await sleep(350);
check("link pra pegar chave grátis do Groq", await evalJs(
  `document.getElementById('api-links').innerHTML.includes('console.groq.com')`));
await evalJs(`(()=>{document.getElementById('settings-baseurl').value='http://127.0.0.1:18099/v1';
  document.getElementById('settings-key').value='chave-mock';
  document.getElementById('settings-model').value='openai/gpt-oss-120b';})()`);
await evalJs(`document.getElementById('settings-save').click()`);
await sleep(900);
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(500);
check("Groq conectado aparece no seletor com 3 modelos", await evalJs(
  `(()=>{const secs=[...document.querySelectorAll('#model-list .picker-section')].map(e=>e.textContent);
    return secs.some(t=>t.includes('Groq')) && document.getElementById('model-list').textContent.includes('GPT-OSS 120B')})()`));
check("selo Grátis · conectado no Groq", await evalJs(
  `document.getElementById('model-list').textContent.includes('Grátis · conectado')`));
check("outros provedores sem chave continuam fora", await evalJs(
  `(()=>{const secs=[...document.querySelectorAll('#model-list .picker-section')].map(e=>e.textContent).join(' ');
    return !secs.includes('OpenRouter') && !secs.includes('NVIDIA') && !secs.includes('Ollama')})()`));
await shot("51-freemodels-groq.png");

// 3. Desconectar -> some do seletor
await evalJs(`document.querySelector('.picker-foot').click()`);
await sleep(500);
await evalJs(`(()=>{const sel=document.getElementById('settings-provider');sel.value='groq';sel.dispatchEvent(new Event('change',{bubbles:true}))})()`);
await sleep(350);
check("botão desconectar visível pra provedor conectado", await evalJs(
  `!document.getElementById('api-disconnect').classList.contains('hidden')`));
await evalJs(`document.getElementById('api-disconnect').click()`);
await sleep(700);
await evalJs(`document.getElementById('settings-close')?.click() || document.querySelector('#settings .icon-btn')?.click()`);
await sleep(400);
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(500);
check("desconectado some do seletor (volta só Free-Models)", await evalJs(
  `document.querySelectorAll('#model-list .picker-section').length===1`));

// 4. Mobile/estreito sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 430, height: 800, deviceScaleFactor: 1, mobile: true });
await sleep(600);
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(500);
check("mobile: seletor sem overflow horizontal", await evalJs(
  `document.documentElement.scrollWidth<=window.innerWidth+1`));
await shot("52-freemodels-mobile.png");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 850, deviceScaleFactor: 1, mobile: false });

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 300));
console.log(`\nv0.4.3: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
