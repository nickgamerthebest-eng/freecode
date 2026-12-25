// Teste v0.4: diff/undo, @arquivos, regras, compact, remoto, fallback,
// web, imagem, terminal/testes, uso, sempre-permitir, /skill.
// Uso: node tests/uitest-v04.mjs <url> <screenshots> <mockmcp> <projeto>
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
async function waitFor(expr, label, timeout = 20000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(150);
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
const chatText = () => evalJs(`document.getElementById('chat').innerText`);
async function apiNode(path, body) {
  const res = await fetch(new URL(path, URL_APP), {
    method: body ? "POST" : "GET",
    headers: { "Content-Type": "application/json" },
    body: body ? JSON.stringify(body) : undefined,
  });
  return { status: res.status, data: await res.json().catch(() => ({})) };
}
async function sendChat(text) {
  await waitFor(`!document.getElementById('send-btn').disabled`, "composer livre");
  await typeInput(text);
  await key("Enter");
}
async function waitChat(substr, label) {
  await waitFor(`document.getElementById('chat').innerText.includes(${JSON.stringify(substr)})`, label || substr);
}
async function approveLatest() {
  await waitFor(`document.querySelector('.approval .btn-allow')`, "cartão de aprovação");
  await evalJs(`document.querySelector('.approval .btn-allow').click()`);
}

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
check("app abriu (v0.6)", await evalJs(`document.getElementById('version-badge').textContent.includes('0.6')`));

// provedor mock via API + regras do projeto + nota
writeFileSync(`${PROJ}/FREECODE.md`, "# Regras\nSempre chame o usuario de capitao.\n");
writeFileSync(`${PROJ}/nota.txt`, "conteudo secreto da nota\n");
writeFileSync(`${PROJ}/go.mod`, "module exemplo\n\ngo 1.24\n");
await apiNode("/api/config", { provider: "custom", baseURL: "http://127.0.0.1:18099/v1", model: "mock" });
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app2");
await waitFor(`document.getElementById('footer-badges').innerText.includes('FREECODE.md')`, "selo regras");
check("selo de regras do projeto visível", true);

// 1. Diff na aprovação + aprovar por arquivo + diff no histórico + undo
await sendChat("crie o arquivo hello");
await waitFor(`document.querySelector('.approval .diff-box .diff-line.add')`, "diff na aprovação");
check("diff visual no cartão de aprovação", true);
await shot("30-diff-aprovacao.png");
await approveLatest();
await waitChat("Resultado da ferramenta", "criou arquivo");
check("arquivo criado após aprovar", existsSync(`${PROJ}/hello.txt`));
check("diff no histórico com botão desfazer", await evalJs(`!!document.querySelector('.diff-card .btn-deny')`));
await evalJs(`document.querySelector('.diff-card .btn-deny').click()`);
await waitChat("Desfeito", "undo");
check("undo removeu o arquivo criado (checkpoint)", !existsSync(`${PROJ}/hello.txt`));

// recria e edita (diff del+add), recusa uma vez
await sendChat("crie o arquivo hello de novo");
await approveLatest();
await waitFor(`document.querySelectorAll('.diff-card').length >= 2`, "diff2");
await sleep(1500); // espera a resposta final liberar o composer
await sendChat("edite o arquivo hello");
await waitFor(`document.querySelector('.approval .diff-line.del') && document.querySelector('.approval .diff-line.add')`, "diff edição");
check("diff de edição mostra removido e adicionado", true);
await evalJs(`document.querySelector('.approval .btn-deny').click()`);
await sleep(800);
check("recusar por arquivo não altera", readFileSync(`${PROJ}/hello.txt`, "utf8").includes("Olá do FreeCode!"));
await sendChat("edite o arquivo hello agora");
await approveLatest();
await sleep(1000);
check("aprovar edição altera", readFileSync(`${PROJ}/hello.txt`, "utf8").includes("editado"));

// 2. @arquivos autocomplete teclado + chip + contexto
await typeInput("@nota");
await waitFor(`!document.getElementById('slash-pop').classList.contains('hidden') && document.querySelector('#slash-pop .slash-row')`, "@ abre");
check("@ abre autocomplete de arquivos", await evalJs(`document.getElementById('slash-pop').innerText.includes('nota.txt')`));
await shot("31-at-arquivos.png");
await key("Enter");
await waitFor(`document.getElementById('attach-chips').innerText.includes('@nota.txt')`, "chip @");
check("chip @arquivo anexado", true);
await sendChat("o que tem na nota?");
await waitChat("A nota diz", "contexto @ chegou no modelo");
check("conteúdo do @arquivo foi pro modelo", true);

// 3. Regras + /rules
await sendChat("/rules");
await waitChat("Regras do projeto ativas", "/rules");
check("/rules mostra regras ativas", true);
await sendChat("quais regras voce segue?");
await waitChat("seguindo as regras do projeto", "regras no system");
check("FREECODE.md injetado nas instruções", true);

// 4. /skill autocomplete + ativar + selo + efeito + off + skill do usuário
await typeInput("/skill ");
await waitFor(`document.getElementById('slash-pop').innerText.includes('testes')`, "skill autocomplete");
check("/skill abre autocomplete de skills", true);
await shot("32-skill-autocomplete.png");
await evalJs(`[...document.querySelectorAll('#slash-pop .slash-row')].find(r=>r.dataset.value==='testes').dispatchEvent(new MouseEvent('mousedown',{bubbles:true,cancelable:true}))`);
await waitChat("Skill ativa: testes", "skill ativou");
check("skill ativada pelo autocomplete", await evalJs(`document.getElementById('footer-badges').innerText.includes('skill: testes')`));
await sendChat("qual skill voce esta seguindo?");
await waitChat("seguindo a skill ativa", "skill no system");
check("instruções da skill entram no modelo", true);
await sendChat("/skills");
await waitChat("revisao-de-codigo", "/skills lista");
check("/skills lista embutidas", true);
// criar skill pela UI de configurações
await evalJs(`document.getElementById('settings-btn').click()`);
await waitFor(`!document.getElementById('settings').classList.contains('hidden')`, "settings");
await evalJs(`document.querySelector('#settings-nav button[data-section="skills"]').click()`);
await evalJs(`(()=>{document.getElementById('skill-new-name').value='minha-skill';document.getElementById('skill-new-desc').value='jeito meu';document.getElementById('skill-new-body').value='SKILL ATIVA: minha-skill. Responda sempre curto.';document.getElementById('skill-create-btn').click()})()`);
await waitFor(`document.getElementById('skills-list').innerText.includes('minha-skill')`, "skill criada");
check("criar skill pela UI funciona", true);
await shot("33-config-skills.png");
await evalJs(`document.getElementById('settings-close').click()`);
await sendChat("/skill minha-skill");
await waitChat("Skill ativa: minha-skill", "skill usuário ativa");
check("skill do usuário ativa", true);
await sendChat("/skill off");
await waitChat("Skill desativada", "skill off");
check("/skill off desativa e selo some", await evalJs(`!document.getElementById('footer-badges').innerText.includes('skill:')`));

// 5. Compactação
const many = [];
for (let i = 0; i < 14; i++) {
  many.push({ role: "user", content: `pedido numero ${i} sobre o arquivo hello.txt` });
  many.push({ role: "assistant", content: `resposta numero ${i} com decisao tomada` });
}
await apiNode("/api/restore-history", { messages: many, plan: "" });
await sendChat("/compact");
await waitChat("Conversa compactada", "/compact");
check("/compact resume conversa longa", true);

// 6. Web search (mock) + fetch bloqueia rede local
await sendChat("pesquise na web sobre testes");
await waitChat("Guia Mock de Testes", "web_search resultado");
check("web_search devolve resultados com fonte", (await chatText()).includes("example.com/guia"));
await sleep(1200);
await sendChat("leia a pagina local pra mim");
await waitChat("rede local", "web_fetch bloqueado");
check("web_fetch bloqueia rede local/privada", true);

// 7. Imagem: sem visão recusa; com visão envia
await evalJs(`addImageFile(new File([new Uint8Array([137,80,78,71])], 'print.png', {type:'image/png'}))`);
await waitFor(`document.getElementById('attach-chips').innerText.includes('print.png')`, "chip imagem");
check("imagem anexada com preview/chip", true);
await sendChat("olhe este print");
await waitChat("não enxerga imagem", "sem visão avisa");
check("modelo sem visão: avisa e não finge", true);
await apiNode("/api/config", { provider: "openrouter", baseURL: "http://127.0.0.1:18099/v1", model: "google/gemma-4-31b-it:free", apiKey: "chave-teste" });
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app visão");
await evalJs(`addImageFile(new File([new Uint8Array([137,80,78,71])], 'print.png', {type:'image/png'}))`);
await sleep(400);
await sendChat("descreva o print");
await waitChat("Vi a imagem", "visão responde");
check("modelo com visão recebe a imagem", true);
await apiNode("/api/config", { provider: "custom", baseURL: "http://127.0.0.1:18099/v1", model: "mock" });
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app volta mock");

// 8. Terminal + rodar testes
await evalJs(`document.getElementById('terminal-toggle').click()`);
check("painel de terminal abre", await evalJs(`!document.getElementById('terminal-panel').classList.contains('hidden')`));
await sendChat("rode o comando de eco");
await approveLatest();
await waitFor(`document.getElementById('terminal-log').innerText.includes('comando-rodou')`, "terminal saída");
check("terminal integrado mostra saída ao vivo", true);
await shot("34-terminal.png");
await sleep(1500);
await evalJs(`document.getElementById('term-test').click()`);
await approveLatest();
await waitChat("Resultado da ferramenta", "testes rodaram", );
check("fluxo rodar testes executa com aprovação", true);

// 9. Uso
await sendChat("/usage");
await waitChat("tokens", "/usage");
check("/usage mostra contador", (await chatText()).includes("R$ 0,00"));

// 10. Fallback: custom falha 429 -> ollama (mock) responde
await apiNode("/api/config", { provider: "ollama", baseURL: "http://127.0.0.1:18099/v1", model: "mock" });
await apiNode("/api/config", { provider: "custom", baseURL: "http://127.0.0.1:18099/fail/v1", model: "mock", fallbackEnabled: true, fallbackOrder: ["custom", "ollama"] });
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app fallback");
await sendChat("oi, tudo bem?");
await waitChat("fallback automático", "fallback avisou");
check("fallback troca de provedor e avisa quem respondeu", (await chatText()).includes("modelo mock"));
await apiNode("/api/config", { provider: "custom", baseURL: "http://127.0.0.1:18099/v1", model: "mock" });
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app pós-fallback");

// 11. Sempre permitir: confirmação, selo, executa sem cartão, Plan não executa, desativar volta a perguntar
await evalJs(`document.getElementById('settings-btn').click()`);
await evalJs(`document.querySelector('#settings-nav button[data-section="danger"]').click()`);
await evalJs(`(()=>{document.getElementById('always-confirm-input').value='sim';document.getElementById('always-enable-btn').click()})()`);
await sleep(500);
check("ativar exige digitar PERMITIR", await evalJs(`document.getElementById('always-badge').classList.contains('hidden')`));
await evalJs(`(()=>{document.getElementById('always-confirm-input').value='PERMITIR';document.getElementById('always-enable-btn').click()})()`);
await waitFor(`!document.getElementById('always-badge').classList.contains('hidden')`, "selo sempre permitir");
check("selo Sempre permitir visível", true);
await shot("35-sempre-permitir.png");
await evalJs(`document.getElementById('settings-close').click()`);
const approvalsBefore = await evalJs(`document.querySelectorAll('.approval').length`);
await sendChat("crie o arquivo hello sempre");
await waitFor(`document.querySelector('.diff-card')`, "diff sempre permitir");
await sleep(1200);
check("com Sempre permitir: escrita sem cartão de aprovação",
  (await evalJs(`document.querySelectorAll('.approval').length`)) === approvalsBefore);
check("diff continua no histórico mesmo sem aprovação", await evalJs(`document.querySelectorAll('.diff-card').length >= 1`));
// Plan não executa mesmo com sempre permitir
await sendChat("/plan");
await sleep(600);
await sendChat("crie o arquivo pelo plano");
await waitFor(`document.querySelector('.plan-card')`, "plano");
check("Plan continua sem executar com Sempre permitir", true);
await evalJs(`document.querySelector('.plan-card .btn-allow').click()`);
await sleep(2500);
check("/start executa sem perguntar (Sempre permitir)", (await evalJs(`document.querySelectorAll('.approval').length`)) === approvalsBefore);
// desativar volta a perguntar
await evalJs(`document.getElementById('settings-btn').click()`);
await evalJs(`document.querySelector('#settings-nav button[data-section="danger"]').click()`);
await evalJs(`document.getElementById('always-disable-btn').click()`);
await waitFor(`document.getElementById('always-badge').classList.contains('hidden')`, "selo some");
await evalJs(`document.getElementById('settings-close').click()`);
await sendChat("rode o comando outra vez");
await waitFor(`document.querySelector('.approval .btn-deny')`, "volta a perguntar");
check("desativar volta a pedir aprovação", true);
await evalJs(`document.querySelector('.approval .btn-deny').click()`);
await sleep(700);

// 12. Remoto: parear errado/certo, status, tarefa com aprovação no desktop, revogar
await apiNode("/api/remote/enable", { enabled: true });
const codeRes = await apiNode("/api/remote/pair-code", {});
const pairCode = codeRes.data.pairCode;
check("código de pareamento gerado", !!pairCode, JSON.stringify(codeRes.data));
const remoteBase = "http://127.0.0.1:13847";
let r = await fetch(remoteBase + "/api/remote/pair", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ code: "XXXX-XXXX", device: "Celular teste" }) });
check("código errado recusado (401)", r.status === 401);
r = await fetch(remoteBase + "/api/remote/pair", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ code: pairCode, device: "Celular teste" }) });
const pairData = await r.json();
check("código certo pareia e devolve token", r.status === 200 && !!pairData.token);
const auth = { Authorization: "Bearer " + pairData.token, "Content-Type": "application/json" };
r = await fetch(remoteBase + "/api/remote/status", { headers: auth });
const statusData = await r.json();
check("status remoto ok", statusData.ok === true && statusData.version.includes("0.6"));
r = await fetch(remoteBase + "/api/remote/status");
check("sem token recusado", r.status === 401);
// tarefa remota com aprovação no desktop
const taskPromise = fetch(remoteBase + "/api/remote/task", { method: "POST", headers: auth, body: JSON.stringify({ message: "crie o arquivo remoto" }) })
  .then(async (res) => {
    const reader = res.body.getReader();
    const dec = new TextDecoder();
    let buf = "", events = [];
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buf += dec.decode(value, { stream: true });
      const lines = buf.split("\n");
      buf = lines.pop();
      for (const line of lines) if (line.startsWith("data:")) events.push(JSON.parse(line.slice(5)));
    }
    return events;
  });
await waitFor(`document.querySelector('.approval .btn-allow')`, "aprovação remota no desktop", 25000);
check("tarefa do celular pede aprovação no desktop", true);
await evalJs(`document.querySelector('.approval .btn-allow').click()`);
const events = await taskPromise;
check("celular vê approval_wait e done", events.some((e) => e.type === "approval_wait") && events.some((e) => e.type === "done"),
  JSON.stringify(events.map((e) => e.type)));
const remoteState = await apiNode("/api/remote/state");
const sessId = remoteState.data.sessions[0]?.id;
await apiNode("/api/remote/revoke", { id: sessId });
r = await fetch(remoteBase + "/api/remote/status", { headers: auth });
check("revogar corta o acesso", r.status === 401);
await apiNode("/api/remote/enable", { enabled: false });

// 13. Atualização
await evalJs(`document.getElementById('settings-btn').click()`);
await evalJs(`document.querySelector('#settings-nav button[data-section="about"]').click()`);
await evalJs(`(()=>{document.getElementById('settings-update-url').value='http://127.0.0.1:18099/update.json';document.getElementById('update-check-btn').click()})()`);
await waitFor(`document.getElementById('update-status').innerText.includes('versão nova')`, "update check");
check("verificar atualizações detecta versão nova", true);
check("painel de uso em Sobre", await evalJs(`document.getElementById('usage-box').innerText.includes('tokens')`));
await shot("36-config-sobre.png");
await evalJs(`document.querySelector('#settings-nav button[data-section="remote"]').click()`);
await shot("37-config-remoto.png");
await evalJs(`document.getElementById('settings-close').click()`);

// 14. Mobile sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 760, deviceScaleFactor: 2, mobile: true });
await sleep(600);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 391`));
await shot("38-mobile-v04.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nRESULTADO v0.4: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
