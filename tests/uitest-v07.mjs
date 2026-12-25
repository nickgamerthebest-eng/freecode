// Teste v0.7: conta local, caixa, daemon, conectores, banco, apps,
// paleta, varinha, /goal /grill-me /modo, semântica, codemap.
// Uso: node tests/uitest-v07.mjs <url> <screenshots>
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "preview";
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
let id = 0; const pending = new Map(); const jsErrors = [];
ws.addEventListener("message", (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown") jsErrors.push(msg.params.exceptionDetails.text + ' ' + (msg.params.exceptionDetails.exception?.description || ''));
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
});
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); ws.send(JSON.stringify({ id: mid, method, params })); });
}
async function evalJs(expr) {
  const res = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 600));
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
const api = (path, body, session) => evalJs(`fetch(${JSON.stringify(path)}, ${body ? `{method:"POST",headers:{"Content-Type":"application/json"${session ? `,"X-FC-Session":${JSON.stringify(session)}` : ""}},body:${JSON.stringify(JSON.stringify(body))}}` : `{headers:{${session ? `"X-FC-Session":${JSON.stringify(session)}` : ""}}}`}).then(r=>r.json())`);

await send("Page.enable"); await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.1", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.1')`));
check("sidebar v0.7 com 5 telas novas", await evalJs(`document.querySelectorAll('#v07-nav button').length===5`));

// slash novos
await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value='/';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(500);
check("slash tem comandos v0.7", await evalJs(
  `(()=>{const v=[...document.querySelectorAll('.slash-row')].map(r=>r.dataset.value);
    return ['/goal','/grill-me','/modo','/inbox','/conectores','/banco','/apps','/conta','/paleta'].every(c=>v.includes(c))})()`));
await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}))`);

// conta local via API + tela
const created = await api("/api/account/create", { name: "Nick Teste", email: "nick@teste.local", password: "senha-teste-123", remember: true });
check("criar conta local devolve sessão", !!(created.session || created.ok), JSON.stringify(created).slice(0, 200));
const session = created.session || "";
const accState = await api("/api/account/state", null, session);
check("estado da conta com current + nota honesta", !!(accState.current && (accState.cloudNote || "").length > 5), JSON.stringify(accState).slice(0, 200));
const badLogin = await api("/api/account/login", { email: "nick@teste.local", password: "errada" });
check("login com senha errada é recusado", badLogin.ok === false || !!badLogin.error);
await evalJs(`window.fcV07.open('account')`);
await sleep(900);
check("tela Conta mostra perfil/segundo plano/cofre", await evalJs(
  `(()=>{const t=document.body.textContent;return t.includes('Segundo plano') && t.includes('Cofre')})()`));
await shot("90-conta-segundo-plano.png");

// cofre sem vazar
await api("/api/vault/save", { label: "teste-segredo", kind: "token", username: "nick", secret: "SEGREDO-NAO-VAZAR-123", notes: "" }, session);
const vault = await api("/api/vault", null, session);
check("cofre lista sem mostrar segredo", !JSON.stringify(vault).includes("SEGREDO-NAO-VAZAR-123") && JSON.stringify(vault).includes("teste-segredo"));

// conectores
const conns = await api("/api/connectors");
const list = conns.connectors || conns.items || [];
check("catálogo de conectores >= 24", list.length >= 24, String(list.length));
check("conectores sem segredo na resposta", !JSON.stringify(conns).includes("SEGREDO-NAO-VAZAR"));
await evalJs(`window.fcV07.open('connectors')`);
await sleep(1000);
check("tela Conectores mostra Gmail", await evalJs(`document.body.textContent.includes('Gmail')`));
await shot("91-conectores.png");

// caixa precisa de você
await api("/api/inbox/add", { kind: "info", title: "Teste v0.7 terminou", detail: "resultado de teste", source: "teste" });
const inbox = await api("/api/inbox");
check("caixa lista itens", (inbox.items || []).length >= 1);
await evalJs(`window.fcV07.open('inbox')`);
await sleep(800);
check("tela Precisa de você abre", await evalJs(`document.body.textContent.includes('Precisa de você')`));
await shot("92-precisa-de-voce.png");

// banco
const db = await api("/api/db/state");
check("banco responde com engines/nota", !!(db.engines || db.engineNote || db.files), JSON.stringify(db).slice(0, 160));
await evalJs(`window.fcV07.open('db')`);
await sleep(800);
await shot("93-banco.png");

// aplicativos + conversor + monitor
const conv = await api("/api/apps/convert", { kind: "json-csv", content: '[{"nome":"Nick","idade":15}]' });
check("conversor json→csv", JSON.stringify(conv).includes("Nick"), JSON.stringify(conv).slice(0, 160));
const mon = await api("/api/apps/monitor");
check("monitor responde", !!(mon && (mon.memory || mon.mem || mon.cpu !== undefined || mon.uptime !== undefined || mon.ok)), JSON.stringify(mon).slice(0, 160));
await evalJs(`window.fcV07.open('apps')`);
await sleep(900);
await shot("94-aplicativos.png");

// paleta + varinha + @ + modo + grill + semântica + codemap
const pal = await api("/api/palette?q=" + encodeURIComponent("conect"));
check("paleta acha comando", (pal.items || []).length >= 1, JSON.stringify(pal).slice(0, 160));
await evalJs(`window.fcV07.close(); window.fcV07.palette()`);
await sleep(700);
await shot("95-paleta.png");
await evalJs(`document.dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true}))`);
const wand = await api("/api/prompt/improve", { text: "faz um site de ia" });
check("varinha devolve prompt melhorado", !!(wand.improved && wand.improved.length > 10), JSON.stringify(wand).slice(0, 160));
const at = await api("/api/at/expand", { text: "olha isso @terminal" });
check("@terminal expande (ou avisa vazio)", !!(at.expanded && at.expanded.length > 10), JSON.stringify(at).slice(0, 160));
const modo = await api("/api/mode", { modo: "pesquisa" });
check("/modo persiste", modo.ok !== false);
await api("/api/mode", { modo: "dev" });
const grill = await api("/api/grill", { idea: "site de receitas" });
check("/grill-me gera perguntas clicáveis", (grill.questions || []).length >= 3 && grill.questions[0].options.length >= 2);
await api("/api/memory/add", { title: "Login e autenticação", body: "Usuário entra com senha e sessão persistente", tags: ["conta"] });
const sem = await api("/api/memory/semantic?q=" + encodeURIComponent("entrar na conta"));
check("memória semântica acha por significado", JSON.stringify(sem).toLowerCase().includes("login"), JSON.stringify(sem).slice(0, 200));
const cm = await api("/api/codemap");
check("codemap responde", !!(cm.nodes || cm.summary), JSON.stringify(cm).slice(0, 160));

// daemon estado (sem ligar de verdade aqui; Go test cobre o ciclo)
const daemon = await api("/api/daemon/state");
check("daemon estado responde", daemon && ("running" in daemon || "enabled" in daemon), JSON.stringify(daemon).slice(0, 160));

// mobile sem overflow
await evalJs(`window.fcV07.open('connectors')`);
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 1, mobile: true });
await sleep(700);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 391`));
await shot("96-conectores-mobile.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 300));
console.log(`\n${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
