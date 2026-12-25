// Teste de UI do FreeCode via Chrome DevTools Protocol (sem dependências).
// Uso: node tests/uitest.mjs <url-do-freecode> <pasta-screenshots> <comando-mockmcp>
import { writeFileSync, mkdirSync, existsSync } from "node:fs";

const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "preview";
const MOCKMCP = process.argv[4] || "";
const PROJ = process.argv[5] || "";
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
    await sleep(150);
  }
  throw new Error("timeout esperando: " + label);
}
async function shot(name) {
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
const typeInput = async (text) => {
  await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value=${JSON.stringify(text)};i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
};
const key = async (k) => {
  await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:${JSON.stringify(k)},bubbles:true,cancelable:true}))`);
};

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`location.href.startsWith("http") && document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });

// 1. Setup: sem login, SEM campo de chave, com logo
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
check("setup de primeira abertura visível", true);
check("setup sem campo de chave (chaves só em API Keys)", await evalJs(
  `!document.querySelector('#setup input[type=password]') && !document.getElementById('setup').innerHTML.includes('settings-key')`));
check("logo oficial nova no setup", await evalJs(`document.querySelector('#setup .logo-full')?.src.includes('logo-full.png')`));
await shot("01-setup.png");

// 2. Setup -> download -> loading -> app pronto pra usar (sem banner de API)
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('download').classList.contains('hidden')`, "download", 4000);
check("download simulado aparece", true);
await shot("02-download.png");
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 20000);
check("app abre depois de download+loading", true);
check("hero com logo oficial nova + versão", await evalJs(
  `document.querySelector('#hero .logo-full')?.src.includes('logo-full.png') && document.querySelector('#hero-version').textContent.includes('beta')`));
check("SEM banner de API (modelo grátis pronto pra usar)", await evalJs(
  `document.getElementById('api-banner').classList.contains('hidden')`));
check("modelo padrão é o Pollinations pronto pra usar", await evalJs(
  `document.getElementById('model-label').textContent.includes('Nemotron Lightning')`));
check("ícones SVG na interface (sem emoji de UI)", await evalJs(
  `document.querySelectorAll('svg.ic').length >= 12`));
check("sidebar de conversas presente", await evalJs(`!!document.getElementById('session-list')`));
check("fundo animado presente", await evalJs(`!!document.querySelector('.bg-grid')`));
await shot("03-app.png");

// 3. Seletor de modelos: sem chave, SÓ Free-Models (regra do Nick v0.4.3)
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(400);
check("seção Free-Models presente", await evalJs(
  `document.getElementById('model-list').textContent.includes('Free-Models')`));
check("selo Grátis · pronto nos Free-Models", await evalJs(
  `document.getElementById('model-list').textContent.includes('Grátis · pronto')`));
check("20 Free-Models sem chave", await evalJs(
  `document.querySelectorAll('#model-list .model-row').length >= 20`));
check("provedor sem chave NÃO aparece (sem OpenRouter/Groq)", await evalJs(
  `(()=>{const t=document.getElementById('model-list').textContent;return document.querySelectorAll('#model-list .picker-section').length===1 && !!document.querySelector('#model-list .picker-section.free-models')})()`),
  await evalJs(`[...document.querySelectorAll('#model-list .picker-section')].map(e=>e.className+'|'+e.textContent).join(' ;; ')`));
await shot("04-modelos.png");
// busca dentro do visível encontra Free-Model
await evalJs(`(()=>{const i=document.getElementById('model-search');i.value='qwen3.8';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(250);
check("busca encontra Free-Model Qwen3.8", await evalJs(
  `document.getElementById('model-list').textContent.includes('Qwen3.8')`));
await evalJs(`(()=>{const i=document.getElementById('model-search');i.value='';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(250);

// 4. Conectar mock em Configurações -> API Keys (único lugar de chave)
await evalJs(`document.querySelector('.picker-foot').click()`);
await sleep(450);
check("configurações abrem na seção API Keys", await evalJs(
  `!document.getElementById('settings').classList.contains('hidden') && !document.querySelector('[data-panel=api]').classList.contains('hidden')`));
check("seções de configurações presentes", await evalJs(
  `document.querySelectorAll('#settings-nav button').length >= 8`));
await evalJs(`(()=>{const sel=document.getElementById('settings-provider');sel.value='openrouter';sel.dispatchEvent(new Event('change',{bubbles:true}))})()`);
await sleep(300);
await evalJs(`(()=>{document.getElementById('settings-baseurl').value='http://127.0.0.1:18099/v1';
  document.getElementById('settings-key').value='chave-de-teste';
  document.getElementById('settings-model').value='openrouter/free';})()`);
await shot("06-config-api-keys.png");
// passeia pelas seções (auditoria visual)
for (const sec of ["general", "defaults", "voice", "appearance", "permissions", "mcp", "danger"]) {
  await evalJs(`document.querySelector('[data-section="${sec}"]').click()`);
  await sleep(220);
  check("seção " + sec + " abre", await evalJs(`!document.querySelector('[data-panel="${sec}"]').classList.contains('hidden')`));
  await shot(`06-config-${sec}.png`);
}
// permissões: lembrar escrita dentro do projeto + animações desligadas/ligadas + voz
await evalJs(`document.querySelector('[data-section="permissions"]').click()`);
await sleep(200);
await evalJs(`document.querySelector('[data-perm="write"]').value='remember'`);
await evalJs(`document.querySelector('[data-section="defaults"]').click()`);
await sleep(200);
await evalJs(`document.getElementById('settings-default-model').value='openrouter/openrouter/free'`);
await evalJs(`document.querySelector('[data-section="appearance"]').click()`);
await sleep(200);
await evalJs(`document.getElementById('settings-animations').click()`);
check("desligar animações aplica na hora", await evalJs(`document.body.classList.contains('no-anim')`));
await evalJs(`document.getElementById('settings-animations').click()`);
await evalJs(`document.getElementById('settings-save').click()`);
await sleep(900);
check("configurações salvam e fecham", await evalJs(`document.getElementById('settings').classList.contains('hidden')`));

// 5. Autocomplete de comandos slash + /help
await evalJs(`document.getElementById('new-chat-btn').click()`);
await sleep(400);
await typeInput("/");
await sleep(300);
check("autocomplete slash abre com comandos", await evalJs(
  `!document.getElementById('slash-pop').classList.contains('hidden') && document.querySelectorAll('.slash-row').length >= 10`));
await shot("07-slash.png");
await key("ArrowDown");
await sleep(150);
check("seta navega no autocomplete", await evalJs(`document.querySelectorAll('.slash-row')[1].classList.contains('sel')`));
await typeInput("/help");
await evalJs(`document.getElementById('send-btn').click()`);
await waitFor(`[...document.querySelectorAll('.msg.assistant')].some(m=>m.textContent.includes('/start'))`, "/help");
check("/help lista comandos incluindo /start", true);

// 6. Tab alterna Build/Plan
await evalJs(`document.getElementById('input').focus()`);
await key("Tab");
await sleep(450);
check("Tab alterna pra Plan", await evalJs(`document.getElementById('mode-label').textContent==='Plan'`));
await key("Tab");
await sleep(450);
check("Tab volta pra Build", await evalJs(`document.getElementById('mode-label').textContent==='Build'`));

// 7. Modo Plan: planeja sem executar; /start executa com aprovação lembrada
await typeInput("/plan");
await evalJs(`document.getElementById('send-btn').click()`);
await sleep(400);
check("/plan entra no modo Plan", await evalJs(`document.getElementById('mode-label').textContent==='Plan'`));
await typeInput("crie o arquivo teste.txt");
await evalJs(`document.getElementById('send-btn').click()`);
await waitFor(`document.querySelector('.plan-card')`, "card do plano", 20000);
check("plano destacado com botão Começar", await evalJs(
  `document.querySelector('.plan-card').textContent.includes('Começar')`));
check("Plan NÃO executou (sem aprovação, sem arquivo ainda)", await evalJs(
  `!document.querySelector('.approval')`));
if (PROJ) check("arquivo não criado durante o Plan", !existsSync(PROJ + "/hello.txt"));
await shot("08-plano.png");
await evalJs(`document.querySelector('.plan-card .btn-allow').click()`);
await waitFor(`[...document.querySelectorAll('.msg.assistant')].some(m=>m.textContent.includes('Pronto'))`, "/start executa", 20000);
check("/start executou o plano até o fim", true);
check("modo voltou pra Build depois do /start", await evalJs(`document.getElementById('mode-label').textContent==='Build'`));
if (PROJ) check("arquivo criado depois do /start", existsSync(PROJ + "/hello.txt"));
await shot("09-chat.png");

// 8. /start sem plano -> mensagem clara
await evalJs(`document.getElementById('new-chat-btn').click()`);
await sleep(400);
await typeInput("/start");
await evalJs(`document.getElementById('send-btn').click()`);
await waitFor(`[...document.querySelectorAll('.msg.info')].some(m=>m.textContent.includes('Ainda não há plano'))`, "/start sem plano");
check("/start sem plano mostra mensagem clara", true);

// 9. Sessões na lateral
check("sessões listadas na lateral", await evalJs(`document.querySelectorAll('.session').length >= 2`));
await shot("10-sessoes.png");

// 10. MCP pela UI
if (MOCKMCP) {
  await evalJs(`document.getElementById('settings-btn').click()`);
  await sleep(400);
  await evalJs(`document.querySelector('[data-section="mcp"]').click()`);
  await sleep(250);
  await evalJs(`(()=>{document.getElementById('mcp-name').value='mock';
    document.getElementById('mcp-command').value=${JSON.stringify(MOCKMCP)};
    document.getElementById('mcp-args').value='';
    document.getElementById('mcp-add-btn').click();})()`);
  await sleep(600);
  await evalJs(`document.querySelector('[data-act="test"]').click()`);
  await waitFor(`document.getElementById('mcp-status').textContent.includes('echo')`, "MCP echo");
  check("MCP mock lista ferramenta echo", true);
  await evalJs(`document.getElementById('settings-close').click()`);
}

// 11. Mobile: sem overflow, composer sem quebra feia
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(500);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 392`));
check("mobile: enviar na mesma linha dos seletores", await evalJs(
  `(()=>{const b=document.querySelector('.composer-bar').getBoundingClientRect();const s=document.getElementById('send-btn').getBoundingClientRect();return s.top < b.bottom && s.bottom > b.top})()`));
await shot("11-mobile.png");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 800, deviceScaleFactor: 1, mobile: false });

// 12. Reset de fábrica
await evalJs(`document.getElementById('settings-btn').click()`);
await sleep(400);
await evalJs(`document.querySelector('[data-section="danger"]').click()`);
await sleep(250);
await evalJs(`document.getElementById('factory-reset-btn').click()`);
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup após reset", 10000);
check("reset de fábrica volta ao zero", true);
await shot("12-apos-reset.png");

check("sem erros de JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nResultado UI: ${passed} passaram, ${failed} falharam`);
ws.close();
process.exit(failed ? 1 : 0);
