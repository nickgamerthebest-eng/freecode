// Teste v0.5: subagentes em paralelo, aba Empresa 3D, GitHub integrado.
// Uso: node tests/uitest-v05.mjs <url> <screenshots> <mockmcp> <projeto>
import { writeFileSync, mkdirSync, existsSync, readFileSync } from "node:fs";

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
async function waitFor(expr, label, timeout = 30000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(180);
  }
  throw new Error("timeout: " + label);
}
async function shot(name) {
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
const typeInput = async (text) => {
  await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value=${JSON.stringify(text)};i.setSelectionRange(i.value.length,i.value.length);i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
};
const key = async (k) => {
  await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:${JSON.stringify(k)},bubbles:true,cancelable:true}))`);
};

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.3", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.3')`));

// 1. Slash com comandos novos
await typeInput("/");
await sleep(400);
check("slash tem /agents, /empresa e /github", await evalJs(
  `(()=>{const v=[...document.querySelectorAll('.slash-row')].map(r=>r.dataset.value);
    return v.includes('/agents') && v.includes('/empresa') && v.includes('/github') && v.length===33})()`));
await key("Escape");

// 2. Aba Empresa: cena 3D monta, personagens com etiqueta
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(1600);
check("empresa abriu", await evalJs(`!document.getElementById('empresa').classList.contains('hidden')`));
check("canvas 3D montou (Three.js embutido)", await evalJs(
  `!!document.getElementById('empresa-canvas') && !!window.THREE`));
check("4 personagens com etiqueta", await evalJs(
  `document.querySelectorAll('.empresa-label').length===4`),
  await evalJs(`document.querySelectorAll('.empresa-label').length`));
check("painel com textbox da tarefa", await evalJs(
  `!!document.getElementById('empresa-task') && !!document.getElementById('empresa-start')`));
await shot("60-empresa.png");

// 3. Digitar tarefa e começar: equipe trabalha, aprovação, resultado
await evalJs(`(()=>{const t=document.getElementById('empresa-task');
  t.value='faz um index.html de um site de IA, bonito e completo';
  document.getElementById('empresa-start').click()})()`);
await waitFor(`document.querySelector('#empresa-approvals .approval .btn-allow')`, "aprovação na empresa", 20000);
check("aprovação do subagente aparece na Empresa", await evalJs(
  `document.querySelector('#empresa-approvals .approval').textContent.includes('Programador')`));
await sleep(700);
await shot("61-empresa-trabalhando.png");
await evalJs(`document.querySelector('#empresa-approvals .approval .btn-allow').click()`);
await waitFor(`document.getElementById('empresa-result').textContent.includes('Síntese da equipe')`, "síntese", 30000);
check("síntese da equipe no painel", true);
check("agentes prontos na lista", await evalJs(
  `[...document.querySelectorAll('#empresa-agents .team-status')].every(s=>s.textContent==='pronto')`),
  await evalJs(`[...document.querySelectorAll('#empresa-agents .team-status')].map(s=>s.textContent).join(',')`));
check("arquivo alterado listado pra abrir", await evalJs(
  `document.getElementById('empresa-files').textContent.includes('index.html')`));
if (PROJ) check("index.html existe no projeto", existsSync(PROJ + "/index.html") &&
  readFileSync(PROJ + "/index.html", "utf8").includes("Inteligência Artificial"));
await sleep(900);
await shot("62-empresa-pronta.png");

// clicar num agente mostra detalhe
await evalJs(`document.querySelector('#empresa-agents .team-agent-row').click()`);
await sleep(350);
check("detalhe do agente ao clicar", await evalJs(
  `!document.getElementById('empresa-detail').classList.contains('hidden') &&
   document.getElementById('empresa-detail').textContent.includes('Modelo:')`));

// 4. Pausar e cancelar
await evalJs(`(()=>{document.getElementById('empresa-task').value='outra tarefa pra cancelar';
  document.getElementById('empresa-start').click()})()`);
await sleep(450);
check("botões pausar/cancelar visíveis trabalhando", await evalJs(
  `!document.getElementById('empresa-pause').classList.contains('hidden') &&
   !document.getElementById('empresa-cancel').classList.contains('hidden')`));
await evalJs(`document.getElementById('empresa-pause').click()`);
await sleep(350);
check("pausou", await evalJs(`document.getElementById('empresa-pause').textContent.includes('Continuar')`));
await evalJs(`document.getElementById('empresa-cancel').click()`);
await waitFor(`document.getElementById('empresa-status').textContent.includes('cancelada') ||
  document.getElementById('empresa-result').textContent.includes('cancelada')`, "cancelamento", 20000);
check("cancelar funciona", true);
await sleep(600);

// 5. Fallback 2D (?empresa2d)
await send("Page.navigate", { url: URL_APP + "?empresa2d=1" });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app 2d", 30000);
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(900);
check("fallback 2D lista a equipe sem 3D", await evalJs(
  `!document.getElementById('empresa-fallback').classList.contains('hidden') &&
   document.querySelectorAll('.empresa-fallback-agent').length>=4`));
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app de volta", 30000);

// 6. Equipe pelo chat: "usa subagentes pra…"
await typeInput("usa subagentes pra revisar o site que a equipe fez");
await sleep(250);
await key("Enter");
await waitFor(`document.querySelector('.team-card .team-agents .team-agent-row')`, "painel no chat", 20000);
check("painel de agentes no chat", true);
// aprova o que aparecer (Programador pode escrever de novo)
for (let i = 0; i < 40; i++) {
  const has = await evalJs(`!!document.querySelector('#chat .approval .btn-allow')`);
  if (has) await evalJs(`document.querySelector('#chat .approval .btn-allow').click()`);
  const done = await evalJs(`document.getElementById('chat').textContent.includes('Síntese da equipe')`);
  if (done) break;
  await sleep(500);
}
check("síntese no chat", await evalJs(`document.getElementById('chat').textContent.includes('Síntese da equipe')`));
await shot("63-agentes-chat.png");

// 7. GitHub nas configurações (mock)
await evalJs(`document.getElementById('settings-btn').click()`);
await sleep(500);
await evalJs(`document.querySelector('#settings-nav button[data-section=github]').click()`);
await sleep(700);
check("seção GitHub com instruções de token", await evalJs(
  `document.querySelector('[data-panel=github]').textContent.includes('Personal access tokens') &&
   document.querySelector('[data-panel=github]').textContent.includes('repo')`));
await evalJs(`(()=>{document.getElementById('github-token').value='token-mock-123';
  document.getElementById('github-connect-btn').click()})()`);
await waitFor(`document.getElementById('github-box').textContent.includes('nick-mock')`, "github conectado", 15000);
check("conectou no GitHub (mock)", true);
check("token não aparece na tela", await evalJs(
  `!document.body.textContent.includes('token-mock') && document.getElementById('github-token').value==='' `));
await shot("64-github-config.png");
await evalJs(`(()=>{document.getElementById('github-repo-name').value='site-ia';
  document.getElementById('github-create-btn').click()})()`);
await waitFor(`document.getElementById('github-status').textContent.includes('Repositório criado')`, "repo criado", 15000);
check("criou repositório pela UI", true);
await evalJs(`document.getElementById('github-init-btn').click()`);
await sleep(900);
await evalJs(`document.getElementById('github-commit-btn').click()`);
await waitFor(`document.getElementById('github-status').textContent.includes('Commit') ||
  document.getElementById('github-status').textContent.includes('Nada pra commitar')`, "commit", 15000);
check("commit pela UI", true);

// 8. Agentes: limite de paralelismo
await evalJs(`document.querySelector('#settings-nav button[data-section=agents]').click()`);
await sleep(400);
check("seção Agentes com limite configurável", await evalJs(
  `!!document.getElementById('settings-agent-parallel')`));
await evalJs(`(()=>{document.getElementById('settings-agent-parallel').value='2';
  document.getElementById('settings-save').click()})()`);
await sleep(900);
check("paralelismo salvo", await evalJs(
  `fetch('/api/state').then(r=>r.json()).then(s=>s.agentParallel===2)`));

// 9. Mobile: empresa sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 430, height: 820, deviceScaleFactor: 1, mobile: true });
await sleep(500);
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(1200);
check("mobile: empresa sem overflow horizontal", await evalJs(
  `document.documentElement.scrollWidth<=window.innerWidth+1`),
  await evalJs(`document.documentElement.scrollWidth + 'x' + window.innerWidth`));
await shot("65-empresa-mobile.png");
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 400));
console.log(`\nv0.5: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
