// Teste v1.2 "Infinity": painel Infinity, seletor com Infinity no topo,
// assistente de chaves em Configurações → API Keys, mobile 390px.
// Uso: node tests/uitest-v12.mjs <url> [pasta-screenshots]
// Padrão dos uitest anteriores: Chrome headless via CDP em 127.0.0.1:19222
// apontando pra um servidor FreeCode já de pé.
//
// MOCK DECLARADO: se GET /api/v12/infinity/state responder 404 (backend
// v1.2 ainda não neste build), o teste injeta um mock de /api/v12/* na
// página (fetch interceptado antes de qualquer script do app) com dados
// de exemplo fiéis ao contrato — painel, seletor e assistente são os de
// verdade, só as respostas /api/v12/* são simuladas. Com o backend v1.2
// de pé, nada é mockado e o teste roda contra as rotas reais.
//
// FALLBACK DE TRANSPORTE (também declarado): se não houver Chrome na
// porta 19222, o teste sobe o Chromium sandbox do Hatch via
// --remote-debugging-pipe (ele não tem rede) e intercepta as
// requisições via CDP Fetch: serve os arquivos reais de web/ e responde
// /api/state + /api/select-model com um mock mínimo (catálogo com tier);
// /api/v12/* segue 404 pra cair no mock declarado acima.
import { writeFileSync, mkdirSync, readFileSync, existsSync } from "node:fs";
import { spawn } from "node:child_process";
import { join, normalize, extname } from "node:path";
import { fileURLToPath } from "node:url";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 600)); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

/* ---- backend v1.2 presente? ---- */
let backendReal = false;
try {
  const r = await fetch(new URL("/api/v12/infinity/state", URL_APP));
  backendReal = r.ok;
} catch { backendReal = false; }
console.log(backendReal
  ? "  · backend v1.2 real detectado (/api/v12/infinity/state respondeu 200)"
  : "  · MOCK DECLARADO: /api/v12/* simulado na página (backend v1.2 ausente neste build)");

/* Fixture do mock: mesmo formato do contrato. Cooldown volta daqui a
   ~40min pra hora HH:MM aparecer; Cerebras é trial com cartão. */
const MOCK_SCRIPT = `
(() => {
  const back = new Date(Date.now() + 40 * 60000).toISOString();
  const state = {
    version: "v1.2.1-beta", totalSources: 9, activeSources: 6,
    readyModels: 25, connectedKeyProviders: 2,
    honest: "",
    providers: [
      { id: "pollinations", name: "Pollinations", connected: true, needKey: false, status: "active",
        model: "openai", quotaLabel: "100/dia por rede", resetLabel: "meia-noite", requests: 42, successes: 40, failures: 2, lastError: "", cooldownUntil: "", lastUsed: new Date().toISOString() },
      { id: "kilo", name: "Kilo Gateway", connected: true, needKey: false, status: "active",
        model: "kilo-auto/free", quotaLabel: "200/h por IP", resetLabel: "janela de 1h", requests: 18, successes: 18, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
      { id: "ovh", name: "OVHcloud AI Endpoints", connected: true, needKey: false, status: "cooldown",
        model: "Qwen3.8-27B", quotaLabel: "2 pedidos/min por IP e modelo", resetLabel: "por minuto", requests: 9, successes: 7, failures: 2,
        lastError: "429 rate limit", cooldownUntil: back, lastUsed: "" },
      { id: "groq", name: "Groq", connected: true, needKey: true, status: "active",
        model: "llama-3.3-70b-versatile", quotaLabel: "limite free por minuto/dia", resetLabel: "diário (UTC)", requests: 12, successes: 12, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
      { id: "cloudflare", name: "Cloudflare Workers AI", connected: true, needKey: true, status: "active",
        model: "@cf/meta/llama-3.3-70b-instruct-fp8-fast", quotaLabel: "10.000 Neurons/dia", resetLabel: "00:00 UTC", requests: 5, successes: 5, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
      { id: "openrouter", name: "OpenRouter", connected: false, needKey: true, status: "need-key",
        model: "openrouter/free", quotaLabel: "20/min e 50/dia (rotas :free)", resetLabel: "diário (UTC)", requests: 0, successes: 0, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
      { id: "gemini", name: "Google Gemini", connected: false, needKey: true, status: "need-key",
        model: "gemini-2.5-flash", quotaLabel: "cota free do AI Studio", resetLabel: "diário", requests: 0, successes: 0, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
      { id: "cerebras", name: "Cerebras", connected: false, needKey: true, status: "need-key",
        model: "llama-3.3-70b", quotaLabel: "trial com cartão", resetLabel: "—", requests: 0, successes: 0, failures: 0, lastError: "", cooldownUntil: "", lastUsed: "" },
    ],
    cloudflare: { connected: true, accountMasked: "a1b2…9f0e", gatewayId: "", neuronsPerDay: 10000,
      resetUTC: "00:00 UTC", gatewayNote: "" },
    assistant: [
      { id: "groq", name: "Groq", url: "https://console.groq.com/keys", limit: "plano free sem cartão, limite por minuto/dia",
        steps: ["Entre em console.groq.com com sua conta (grátis, sem cartão).", "Abra API Keys no menu.", "Clique em Create API Key e copie a chave.", "Cole a chave aqui embaixo e aperte Testar e conectar."],
        needsAccountId: false, needsGateway: false, trial: false },
      { id: "openrouter", name: "OpenRouter", url: "https://openrouter.ai/keys", limit: "rotas :free — 20 pedidos/min e 50/dia",
        steps: ["Entre em openrouter.ai e crie sua conta grátis.", "Abra Keys e clique em Create Key.", "Copie a chave (começa com sk-or-).", "Cole aqui embaixo e aperte Testar e conectar."],
        needsAccountId: false, needsGateway: false, trial: false },
      { id: "gemini", name: "Google Gemini (AI Studio)", url: "https://aistudio.google.com/apikey", limit: "cota free do AI Studio, sem cartão",
        steps: ["Entre em aistudio.google.com com sua conta Google.", "Clique em Get API key.", "Crie a chave num projeto e copie.", "Cole aqui embaixo e aperte Testar e conectar."],
        needsAccountId: false, needsGateway: false, trial: false },
      { id: "cloudflare", name: "Cloudflare Workers AI", url: "https://dash.cloudflare.com/profile/api-tokens",
        limit: "10.000 Neurons/dia no Free, reset 00:00 UTC",
        steps: ["Entre em dash.cloudflare.com (conta grátis).", "Copie seu Account ID na página inicial da conta.", "Em My Profile → API Tokens, crie um token com permissão Workers AI.", "Cole Account ID e token aqui embaixo (Gateway ID é opcional) e aperte Testar e conectar."],
        needsAccountId: true, needsGateway: true, trial: false },
      { id: "cerebras", name: "Cerebras", url: "https://cloud.cerebras.ai", limit: "trial — pede cartão, não é free permanente",
        steps: ["Entre em cloud.cerebras.ai.", "O trial pede cartão de crédito pra ativar.", "Gere a chave em API Keys e copie.", "Cole aqui embaixo se quiser usar o trial."],
        needsAccountId: false, needsGateway: false, trial: true },
    ],
  };
  const json = (obj, status = 200) => new Response(JSON.stringify(obj),
    { status, headers: { "Content-Type": "application/json" } });
  const realFetch = window.fetch.bind(window);
  window.fetch = async (input, init = {}) => {
    const url = String(typeof input === "string" ? input : input.url);
    if (!url.includes("/api/v12/infinity/")) return realFetch(input, init);
    if (url.endsWith("/state")) return json(state);
    const body = JSON.parse(init.body || "{}");
    if (url.endsWith("/connect")) {
      if (String(body.key || "").includes("errada") && !body.saveAnyway)
        return json({ ok: false, tested: true, message: "Teste falhou: o provedor recusou a chave (401). Confira se copiou inteira.", state });
      const p = state.providers.find((x) => x.id === body.provider);
      if (p) { p.connected = true; p.status = "active"; }
      if (body.provider === "cloudflare") { state.cloudflare.connected = true; state.cloudflare.gatewayId = body.gatewayId || ""; }
      state.connectedKeyProviders = state.providers.filter((x) => x.needKey && x.connected).length;
      state.activeSources = state.providers.filter((x) => x.status === "active").length + 1;
      return json({ ok: true, tested: !body.saveAnyway,
        message: body.saveAnyway ? "Chave salva mesmo sem passar no teste. Se falhar no uso, o Infinity pula pra próxima fonte."
          : "Chave testada e conectada. Já entra na rotação do Infinity.", state });
    }
    if (url.endsWith("/disconnect")) {
      const p = state.providers.find((x) => x.id === body.provider);
      if (p) { p.connected = false; p.status = p.needKey ? "need-key" : "active"; }
      if (body.provider === "cloudflare") state.cloudflare.connected = false;
      state.connectedKeyProviders = state.providers.filter((x) => x.needKey && x.connected).length;
      return json({ ok: true, state });
    }
    return json({ error: "rota mock desconhecida" }, 404);
  };
})();`;

/* ---- transporte CDP: porta 19222 (padrão) ou pipe sandbox (fallback) ---- */
let id = 0; const pending = new Map(); const jsErrors = [];
let sendRaw = null; let chromeProc = null;
function onCdpMessage(msg) {
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.exception?.description || msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
  if (msg.method === "Runtime.consoleAPICalled" && msg.params.type === "error")
    console.log("  · console.error da página:", (msg.params.args || []).map((a) => a.description || a.value || "").join(" ").slice(0, 500));
  if (msg.method === "Fetch.requestPaused") fulfillMock(msg.params).catch(() => {});
}
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); sendRaw(mid, method, params); });
}
let portTargets = null;
try { portTargets = await (await fetch("http://127.0.0.1:19222/json")).json(); } catch { portTargets = null; }
if (Array.isArray(portTargets) && portTargets.find((t) => t.type === "page")) {
  const page = portTargets.find((t) => t.type === "page");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r) => ws.addEventListener("open", r, { once: true }));
  ws.addEventListener("message", (ev) => onCdpMessage(JSON.parse(ev.data)));
  sendRaw = (mid, method, params) => ws.send(JSON.stringify({ id: mid, method, params }));
  console.log("  · transporte: Chrome headless na porta 19222 (padrão dos uitests)");
} else {
  console.log("  · transporte: FALLBACK pipe sandbox + interceptação Fetch (web/ real, /api/state e /api/select-model mock declarados)");
  const profile = fileURLToPath(new URL("../../.fc-v12-chrome-test", import.meta.url));
  mkdirSync(profile, { recursive: true });
  chromeProc = spawn("/opt/hatch/bin/hatch-chromium-sandbox",
    ["--headless=new", "--disable-gpu", "--no-sandbox",
     "--hatch-webgl-allowed-domains=127.0.0.1,localhost",
     "--remote-debugging-pipe", `--user-data-dir=${profile}`, "about:blank"],
    { stdio: ["ignore", "ignore", "ignore", "pipe", "pipe"] });
  let buf = Buffer.alloc(0);
  chromeProc.stdio[4].on("data", (chunk) => {
    buf = Buffer.concat([buf, chunk]);
    let i;
    while ((i = buf.indexOf(0)) >= 0) {
      const raw = buf.subarray(0, i).toString(); buf = buf.subarray(i + 1);
      if (raw.trim()) onCdpMessage(JSON.parse(raw));
    }
  });
  let sessionId = null;
  sendRaw = (mid, method, params) => chromeProc.stdio[3].write(
    JSON.stringify({ id: mid, method, params, ...(sessionId ? { sessionId } : {}) }) + "\0");
  const targets = await send("Target.getTargets");
  const page = targets.result.targetInfos.find((t) => t.type === "page");
  const att = await send("Target.attachToTarget", { targetId: page.targetId, flatten: true });
  sessionId = att.result.sessionId;
  await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
}
/* mock mínimo do fallback pipe: /api/state com catálogo com tier */
const MOCK_READY = (mid, name, provider, providerName, tier) => ({ id: mid, name, provider, providerName,
  free: true, needKey: false, ready: true, local: false, vision: false, tier, note: "Modelo sem chave (mock do teste)." });
const mockAppState = {
  version: "v1.2.1-beta", mode: "build", recents: [], configured: true, fastSetup: true,
  setupDone: true, mcpSetupDone: true, lang: "pt", provider: "pollinations",
  providers: { pollinations: { baseURL: "https://text.pollinations.ai/openai", model: "openai", hasKey: false, connected: true },
               infinity: { baseURL: "", model: "infinity-auto", hasKey: false, connected: true } },
  presets: [
    { id: "pollinations", name: "Pollinations", baseURL: "https://text.pollinations.ai/openai", model: "openai", needKey: false, desc: "Sem chave.", keyURL: "", keyLabel: "" },
    { id: "groq", name: "Groq", baseURL: "https://api.groq.com/openai/v1", model: "llama-3.3-70b-versatile", needKey: true, desc: "Chave grátis do Groq.", keyURL: "https://console.groq.com/keys", keyLabel: "Pegar chave no Groq" },
    { id: "cloudflare", name: "Cloudflare Workers AI", baseURL: "https://api.cloudflare.com/client/v4/accounts/{account_id}/ai/v1", model: "@cf/meta/llama-3.3-70b-instruct-fp8-fast", needKey: true, desc: "10.000 Neurons/dia.", keyURL: "https://dash.cloudflare.com/profile/api-tokens", keyLabel: "Criar token na Cloudflare" },
  ],
  catalog: [
    { ...MOCK_READY("openai", "Nemotron Lightning", "pollinations", "Pollinations", "rapido"), default: true },
    MOCK_READY("kilo-auto/free", "Kilo Auto Free", "kilo", "Kilo Gateway", "codigo"),
    MOCK_READY("qwen/qwen3-coder:free", "Qwen3 Coder Free", "kilo", "Kilo Gateway", "codigo"),
    MOCK_READY("Qwen3.8-27B", "Qwen3.8 27B", "ovh", "OVHcloud", "contexto"),
    MOCK_READY("llama-3.3-70b", "Llama 3.3 70B", "ovh", "OVHcloud", "geral"),
    MOCK_READY("deepseek-r1", "DeepSeek R1", "kilo", "Kilo Gateway", "contexto"),
    MOCK_READY("gemma-4-31b", "Gemma 4 31B", "ovh", "OVHcloud", "rapido"),
  ],
  effort: "medium",
  efforts: [{ id: "low", label: "low", desc: "Rápido" }, { id: "medium", label: "medium", desc: "Equilíbrio" },
            { id: "high", label: "high", desc: "Capricho" }, { id: "max", label: "max", desc: "Máximo" }],
  voiceOut: false, voiceRate: 1, animations: true,
  defaultProvider: "pollinations", defaultModel: "openai", defaultEffort: "medium",
  permissions: { write: "ask", edit: "ask", command: "ask", mcp: "ask", web: "ask", "read-outside": "ask" },
  projectDir: "/home/nick/projeto", mcpServers: [], alwaysAllow: false,
  fallbackEnabled: true, fallbackOrder: ["pollinations", "groq", "cloudflare"],
  activeSkill: "", updateURL: "", remoteEnabled: false, agentParallel: 3,
  github: { connected: false, user: "" }, rules: { exists: false, path: "", content: "" },
  usage: { totalRequests: 0, totalTokens: 0, promptTokens: 0, completionTokens: 0, estimated: false, freeToday: 0, freeLimit: 100, freeRemaining: 100 },
  skills: [], testCommand: "", user: { name: "Nick" },
};
const WEB_DIR = fileURLToPath(new URL("../web/", import.meta.url));
const MIME = { ".html": "text/html", ".js": "text/javascript", ".css": "text/css",
  ".png": "image/png", ".woff2": "font/woff2", ".json": "application/json" };
async function fulfillMock(params) {
  const { requestId, request } = params;
  const url = new URL(request.url);
  const fulfill = (code, type, body) => send("Fetch.fulfillRequest", { requestId, responseCode: code,
    responseHeaders: [{ name: "Content-Type", value: type }],
    body: Buffer.from(body).toString("base64") });
  if (backendReal && url.pathname.startsWith("/api/")) {
    // integração real: repassa pro servidor de verdade (sem mock)
    try {
      const r = await fetch(new URL(url.pathname + url.search, URL_APP), {
        method: request.method || "GET",
        headers: { "Content-Type": "application/json" },
        body: request.postData || undefined,
      });
      return fulfill(r.status, r.headers.get("content-type") || "application/json", await r.text());
    } catch (e) { return fulfill(502, "application/json", JSON.stringify({ error: String(e) })); }
  }
  if (url.pathname === "/api/state") return fulfill(200, "application/json", JSON.stringify(mockAppState));
  if (url.pathname === "/api/select-model") {
    let body = {}; try { body = JSON.parse(request.postData || "{}"); } catch {}
    mockAppState.provider = body.provider;
    mockAppState.providers[body.provider] = { ...(mockAppState.providers[body.provider] || {}), model: body.model, connected: true };
    return fulfill(200, "application/json", JSON.stringify(mockAppState));
  }
  if (url.pathname === "/api/config" || url.pathname === "/api/setup")
    return fulfill(200, "application/json", JSON.stringify(mockAppState));
  if (url.pathname === "/api/events") return fulfill(200, "text/event-stream", "retry: 60000\n\n");
  if (url.pathname === "/api/remote/state")
    return fulfill(200, "application/json", JSON.stringify({ enabled: false, address: "", sessions: [] }));
  if (url.pathname.startsWith("/api/v12/"))
    return fulfill(404, "application/json", JSON.stringify({ error: "mock do teste: backend v1.2 ausente" }));
  if (url.pathname.startsWith("/api/"))
    return fulfill(200, "application/json", "{}"); // outras camadas: resposta vazia, sem toast de erro
  const rel = url.pathname === "/" ? "index.html" : decodeURIComponent(url.pathname.slice(1));
  const path = normalize(join(WEB_DIR, rel));
  if (!path.startsWith(WEB_DIR) || !existsSync(path)) return fulfill(404, "text/plain", "not found");
  return fulfill(200, MIME[extname(path)] || "application/octet-stream", readFileSync(path));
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
if (!backendReal)
  await send("Page.addScriptToEvaluateOnNewDocument", { source: MOCK_SCRIPT });
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
/* boot: setup de primeira abertura (servidor real novo) ou direto no app */
await waitFor(`!document.getElementById('app').classList.contains('hidden') ||
  !document.getElementById('setup').classList.contains('hidden')`, "boot", 60000);
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
  await sleep(1200);
  if (await evalJs(`document.body.innerText.includes('Quer já vir com algum MCP')`)) {
    await evalJs(`document.querySelector('[data-choice="none"]')?.click()`);
    await sleep(300);
    await evalJs(`document.querySelector('[data-setup-continue]')?.click()`);
    await waitFor(`document.body.innerText.includes('Continuar pro FreeCode')`, "setup MCPs", 60000);
    await evalJs(`document.querySelector('[data-setup-continue]')?.click()`);
    await sleep(800);
  }
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 90000);
await sleep(1500);
check("fcV12 exposto", await evalJs(`!!window.fcV12 && typeof window.fcV12.open === 'function'`));
const nav = await evalJs(`[...document.querySelectorAll('#sidebar button')].map(b => b.textContent.trim()).filter(Boolean)`);
check("sidebar tem Infinity", nav.some((s) => s.includes("Infinity")), JSON.stringify(nav));
check("sidebar Infinity tem ícone SVG (sem emoji)",
  await evalJs(`!!document.querySelector('#side-v12-infinity svg.ic path')`));

/* ---- painel Infinity ---- */
await evalJs(`document.getElementById('side-v12-infinity').click()`);
await waitFor(`document.querySelector('.v12-meter')`, "medidor Infinity");
await sleep(600);
const panelText = await evalJs(`document.querySelector('.v12-panel').innerText`);
check("medidor mostra fontes ativas de total", /fontes ativas agora/.test(panelText) && /\d+\s*\/\d+/.test(panelText), panelText.slice(0, 500));
check("medidor mostra modelos sem chave", /modelos sem chave/.test(panelText));
check("medidor mostra provedores com chave conectados", /provedores com chave conectados/.test(panelText));
check("honestidade: não é infinito literal", /não é infinito literal/i.test(panelText));
check("honestidade: soma de limites grátis", /soma de limites grátis/i.test(panelText));
check("honestidade: rotação só entre chaves do próprio usuário", /só entre as chaves do próprio/i.test(panelText));
check("honestidade: Cloudflare 10.000 Neurons/dia reset 00:00 UTC",
  /10\.000 Neurons\/dia/.test(panelText) && /00:00 UTC/.test(panelText));
check("honestidade: AI Gateway opcional, não ilimitado",
  /AI Gateway/.test(panelText) && /não torna nada ilimitado/i.test(panelText));
check("painel sem campo de chave (chaves só em API Keys)",
  await evalJs(`!document.querySelector('.v12-panel input[type="password"]')`));
check("lista provedores com status ativo", /Ativo/.test(panelText));
check("lista provedor sem chave", /Sem chave/.test(panelText));
if (!backendReal) {
  check("cooldown mostra volta às HH:MM", /Cooldown — volta às \d{2}:\d{2}/.test(panelText), panelText.slice(0, 800));
  check("cota e reset por provedor", /Cota:/.test(panelText) && /Reset:/.test(panelText));
  check("pedidos/sucessos/falhas", /Pedidos/.test(panelText) && /Sucessos/.test(panelText) && /Falhas/.test(panelText));
}
check("botões Usar Infinity + Adicionar chaves grátis",
  /Usar Infinity \(automático\)|já está em uso/.test(panelText) && /Adicionar chaves grátis/.test(panelText));
check("painel sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await shot("240-infinity.png");

/* ---- seletor de modelos ---- */
await evalJs(`window.fcV12.close(); document.getElementById('model-btn').click()`);
await waitFor(`document.querySelector('.v12-inf-row')`, "linha Infinity no seletor");
await sleep(500);
const picker = await evalJs(`(() => {
  const list = document.getElementById('model-list');
  const row = list.querySelector('.v12-inf-row');
  const rows = [...list.querySelectorAll('.model-row')];
  return {
    firstRowIsInfinity: rows[0] === row,
    name: row.querySelector('.mname').textContent,
    sub: row.querySelector('.v12-inf-sub').textContent,
    chips: [...document.querySelectorAll('.v12-tier-chip')].map(c => c.textContent),
    chipsVisible: document.querySelector('.v12-tier-chips')?.style.display !== 'none',
  };
})()`);
check("Infinity no topo do seletor", picker.firstRowIsInfinity, JSON.stringify(picker));
check("nome Infinity (automático) no seletor", picker.name === "Infinity (automático)", picker.name);
check("subtítulo com fontes ativas", /fontes ativas/.test(picker.sub), picker.sub);
if (picker.chipsVisible) {
  check("chips de tier (Código/Rápido/Contexto grande)",
    ["Código", "Rápido", "Contexto grande"].every((c) => picker.chips.includes(c)), JSON.stringify(picker.chips));
  const filtered = await evalJs(`(() => {
    document.querySelector('.v12-tier-chip[data-tier="codigo"]').click();
    const rows = [...document.querySelectorAll('#model-list .model-row:not(.v12-inf-row)')];
    const visible = rows.filter(r => r.style.display !== 'none');
    const ok = visible.length > 0 && visible.every(r => r.dataset.tier === 'codigo');
    document.querySelector('.v12-tier-chip[data-tier=""]').click();
    return ok;
  })()`);
  check("filtro Código só mostra tier codigo", filtered);
} else {
  console.log("  · chips de tier escondidos (catálogo sem campo tier neste build) — opcional, ok");
}
await shot("242-seletor-infinity.png");
/* selecionar pelo seletor: chip mostra o nome inteiro */
await evalJs(`document.querySelector('.v12-inf-row').click()`);
await waitFor(`document.getElementById('model-label').textContent === 'Infinity (automático)'`, "chip Infinity", 20000);
check("chip mostra Infinity (automático) inteiro", true);
check("chip mostra provedor Infinity",
  await evalJs(`document.getElementById('model-provider').textContent.includes('Infinity')`));
await sleep(400);

/* ---- assistente em Configurações → API Keys ---- */
await evalJs(`window.fcV12.openAssistant()`);
await waitFor(`document.querySelector('[data-v12-assistant="cloudflare"]')`, "assistente Cloudflare");
await sleep(700);
const assistant = await evalJs(`(() => {
  const sec = document.getElementById('v12-assistant');
  const cf = sec.querySelector('[data-v12-assistant="cloudflare"]');
  const cerebras = sec.querySelector('[data-v12-assistant="cerebras"]');
  return {
    inApiPanel: !!sec.closest('section[data-panel="api"]'),
    title: sec.querySelector('.v12-assistant-title').textContent.trim(),
    cards: sec.querySelectorAll('.v12-card').length,
    cfText: cf ? cf.innerText : "",
    cfHasAccount: !!cf?.querySelector('.v12-account'),
    cfHasGateway: !!cf?.querySelector('.v12-gateway'),
    cfKeyType: cf?.querySelector('.v12-key')?.type,
    cfSteps: cf?.querySelectorAll('.v12-steps li').length || 0,
    cfLink: cf?.querySelector('.v12-official a')?.href || "",
    cerebrasText: cerebras ? cerebras.innerText : "",
    anyKeyPrefilled: [...sec.querySelectorAll('.v12-key')].some(i => i.value !== ""),
  };
})()`);
check("assistente dentro de API Keys", assistant.inApiPanel);
check("título Assistente Infinity — chaves grátis", /Assistente Infinity — chaves grátis/.test(assistant.title), assistant.title);
check("cartões por provedor", assistant.cards >= 3, String(assistant.cards));
check("Cloudflare com Account ID + token password + Gateway opcional",
  assistant.cfHasAccount && assistant.cfHasGateway && assistant.cfKeyType === "password", JSON.stringify(assistant).slice(0, 400));
check("Cloudflare já vem embutida, sem instalar programa extra",
  /já vem embutida no FreeCode/.test(assistant.cfText) &&
  /não instala nenhum programa extra/.test(assistant.cfText) &&
  /cloudflared\/Wrangler/.test(assistant.cfText), assistant.cfText.slice(0, 400));
check("Cloudflare explica Neurons/reset/AI Gateway",
  /10\.000 Neurons\/dia/.test(assistant.cfText) && /00:00 UTC/.test(assistant.cfText) && /não torna nada ilimitado/i.test(assistant.cfText));
check("passos PT numerados + link oficial", assistant.cfSteps >= 3 && /^https:\/\//.test(assistant.cfLink), assistant.cfLink);
check("Cerebras rotulado trial com cartão", /trial/i.test(assistant.cerebrasText) && /cartão/i.test(assistant.cerebrasText), assistant.cerebrasText.slice(0, 300));
check("nenhuma chave salva reexibida (campos vazios)", !assistant.anyKeyPrefilled);
/* toasts de outras camadas (artefato do mock de APIs alheias) fora do print */
const strayToasts = await evalJs(`[...document.querySelectorAll('[class*="toast"]')]
  .filter(el => el.children.length && !el.className.includes('toasts'))
  .map(el => el.className + ': ' + el.textContent.trim().slice(0, 80))`);
if (strayToasts.length) console.log("  · toasts fechados antes do print:", JSON.stringify(strayToasts));
check("sem toast de erro da v12 ao selecionar o Infinity",
  !strayToasts.some((t) => t.startsWith("v12-toast err")), JSON.stringify(strayToasts));
await evalJs(`document.querySelectorAll('[class*="toast"] button').forEach(b => b.click())`);
/* rola o cartão da Cloudflare pra vista pro print */
await evalJs(`document.querySelector('[data-v12-assistant="cloudflare"]').scrollIntoView({block:'start'})`);
await sleep(600);
await shot("241-assistente-cloudflare.png");

if (!backendReal) {
  /* fluxo de conexão no mock: chave errada -> Salvar mesmo assim aparece */
  await evalJs(`(() => {
    const card = document.querySelector('[data-v12-assistant="openrouter"]');
    card.scrollIntoView({block:'center'});
    card.querySelector('.v12-key').value = 'chave-errada-de-teste';
    card.querySelector('[data-v12-connect]').click();
  })()`);
  await waitFor(`!document.querySelector('[data-v12-assistant="openrouter"] [data-v12-save-anyway]').hidden`,
    "salvar mesmo assim aparece", 15000);
  check("teste falhou -> Salvar mesmo assim aparece", true);
  check("resultado do teste em PT",
    await evalJs(`/recusou a chave/.test(document.querySelector('[data-v12-assistant="openrouter"] .v12-result').textContent)`));
  await evalJs(`document.querySelector('[data-v12-assistant="openrouter"] [data-v12-save-anyway]').click()`);
  await waitFor(`document.querySelector('[data-v12-assistant="openrouter"] .v12-result.ok')`, "salvou mesmo assim", 15000);
  check("salvar mesmo assim conecta e limpa o campo da chave",
    await evalJs(`document.querySelector('[data-v12-assistant="openrouter"] .v12-key').value === ''`));
  check("placeholder já conectado depois de conectar",
    await evalJs(`/já conectado/.test(document.querySelector('[data-v12-assistant="openrouter"] .v12-key').placeholder)`));
}

/* ---- mobile 390px ---- */
await evalJs(`document.getElementById('settings-close').click(); window.fcV12.open()`);
await waitFor(`document.querySelector('.v12-meter')`, "painel no mobile");
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await sleep(800);
check("mobile 390px sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`),
  await evalJs(`document.documentElement.scrollWidth + 'x' + innerWidth`));
await evalJs(`window.fcV12.close()`);
await sleep(400);
check("mobile chip Infinity sem overflow",
  await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1 &&
    document.getElementById('model-label').textContent === 'Infinity (automático)'`));

check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv1.2 UI: ${passed} passaram, ${failed} falharam${backendReal ? "" : " (com mock declarado de /api/v12/*)"}`);
chromeProc?.kill();
process.exit(failed ? 1 : 0);
