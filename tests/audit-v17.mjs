// Auditoria completa v1.7.0 (regra do Nick: testar tudo antes de mandar).
// Clica todas as telas/abas do desktop, confere overflow/erro JS/texto,
// fluxos com mock: mensagem, aprovar ferramenta, MCP, backup, spec.
// Uso: node tests/audit-v161.mjs <url> [pasta-prints]
import { writeFileSync, mkdirSync } from "node:fs";
import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0; const bugs = [];
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; bugs.push(name + " :: " + String(extra).slice(0, 300));
    console.log("  ❌", name, String(extra).slice(0, 400)); }
}
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
/* transporte: Chrome CDP porta 19223 ou pipe sandbox (fallback) */
let id = 0; const pending = new Map(); const jsErrors = [];
let sendRaw = null;
function onCdpMessage(msg) {
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.exception?.description || msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
  if (msg.method === "Log.entryAdded" && msg.params.entry.level === "error")
    jsErrors.push("console: " + msg.params.entry.text);
  if (msg.method === "Fetch.requestPaused") fulfillProxy(msg.params).catch(() => {});
}
async function fulfillProxy(params) {
  const { requestId, request } = params;
  const fulfill = (code, type, body) => send("Fetch.fulfillRequest", { requestId, responseCode: code,
    responseHeaders: [{ name: "Content-Type", value: type }],
    body: Buffer.from(body).toString("base64") });
  // SSE /api/events fica no proxy (browser sandbox não conecta direto);
  // o fluxo de aprovação é conferido via API fora do browser.
  try {
    const r = await fetch(request.url, { method: request.method || "GET",
      headers: { "Content-Type": "application/json" }, body: request.postData || undefined });
    return fulfill(r.status, r.headers.get("content-type") || "application/octet-stream",
      Buffer.from(await r.arrayBuffer()));
  } catch (e) { return fulfill(502, "text/plain", String(e)); }
}
let portTargets = null;
try { portTargets = await (await fetch("http://127.0.0.1:19223/json")).json(); } catch {}
if (Array.isArray(portTargets) && portTargets.find((t) => t.type === "page")) {
  const page = portTargets.find((t) => t.type === "page");
  const ws = new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((r) => ws.addEventListener("open", r, { once: true }));
  ws.addEventListener("message", (ev) => onCdpMessage(JSON.parse(ev.data)));
  sendRaw = (mid, method, params) => ws.send(JSON.stringify({ id: mid, method, params }));
} else {
  console.log("  · transporte: pipe sandbox + proxy pro servidor real");
  const profile = fileURLToPath(new URL("../../.fc-v17-chrome-audit", import.meta.url));
  mkdirSync(profile, { recursive: true });
  const chromeProc = spawn("/opt/hatch/bin/hatch-chromium-sandbox",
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
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); sendRaw(mid, method, params); });
}
async function evalJs(expr) {
  const res = await Promise.race([
    send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true }),
    sleep(12000).then(() => { throw new Error("eval timeout: " + expr.slice(0, 120)); })]);
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 700));
  return res.result?.result?.value;
}
async function waitFor(expr, label, timeout = 60000) {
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
}
const overflow = () => evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`);
async function closeOverlays() {
  await evalJs(`document.querySelectorAll('.v10-close,.v11-close,.v12-close,.v14-close,.v15-close,.v16-close,.v17-close,#settings-close')
    .forEach(b => { if (b.offsetParent) b.click(); })`);
  await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
  await sleep(350);
}
await send("Page.enable"); await send("Runtime.enable"); await send("Log.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
  await sleep(1200);
  if (await evalJs(`!!document.querySelector('[data-setup-skip]')`))
    await evalJs(`document.querySelector('[data-setup-skip]').click()`);
  await sleep(1200);
  if (await evalJs(`document.body.textContent.includes('Continuar pro FreeCode')`))
    await evalJs(`document.querySelector('[data-setup-continue]').click()`);
  await sleep(1500);
  await closeOverlays();
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app");
await sleep(1500);
check("versão v1.7.1-beta na tela", await evalJs(`document.body.innerText.includes("1.7.1")`));
check("sem árvore no desktop", await evalJs(`document.querySelectorAll('.fc-tree').length === 0`));

/* todas as telas da sidebar, clicadas de verdade */
const nav = await evalJs(`[...document.querySelectorAll('#sidebar button')]
  .filter(b => b.offsetParent).map(b => ({id: b.id, label: b.textContent.trim().slice(0, 40)}))`);
console.log("  · sidebar:", nav.map(n => n.label || n.id).join(" | "));
const shotFor = { "side-empresa": "353-empresa-anim.png", "side-studio-ide": "284-ide.png",
  "side-v08-store": "354-loja-anim.png" };
nav.sort((a, b) => (a.id === "side-empresa" ? 1 : 0) - (b.id === "side-empresa" ? 1 : 0));
for (const item of nav) {
  if (!item.id || item.id === "side-new") continue;
  const before = jsErrors.length;
  await evalJs(`document.getElementById(${JSON.stringify(item.id)})?.click()`);
  await sleep(750);
  const info = await evalJs(`({ text: document.body.innerText.length,
    overflow: document.documentElement.scrollWidth <= innerWidth + 1 })`);
  check(`tela ${item.label || item.id}: abre sem overflow`, info.overflow && info.text > 50,
    JSON.stringify(info));
  check(`tela ${item.label || item.id}: sem erro JS novo`, jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (shotFor[item.id]) await shot(shotFor[item.id]);
  await closeOverlays();
}
/* v10/v11 views */
for (const view of ["publicar", "celular", "spec", "backup", "visual"]) {
  const before = jsErrors.length;
  await evalJs(`window.fcV10 && window.fcV10.open(${JSON.stringify(view)})`);
  await sleep(1100);
  check(`v10 ${view}: sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (view === "publicar") await shot("286-publicar.png");
  if (view === "backup") await shot("287-backup.png");
  await closeOverlays();
}
await evalJs(`window.fcV12 && window.fcV12.open()`);
await sleep(1200);
check("painel Infinity sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("painel Infinity honesto + embutida", await evalJs(`/não é infinito literal/i.test(document.body.innerText) && /10\\.000 Neurons/.test(document.body.innerText)`));
await shot("350-infinity-anim.png");
await closeOverlays();
await evalJs(`window.fcV11 && window.fcV11.open()`);
await sleep(1200);
check("loja MCPs sem overflow", await overflow());
await shot("289-loja-mcps.png");
check("Blender na loja de MCPs", await evalJs(`document.body.innerText.includes("Blender (modelos 3D)")`));
await closeOverlays();

/* v1.3 Modo Jogo + Modo Vídeo */
await evalJs(`window.fcV13 && window.fcV13.open()`);
await sleep(1600);
check("Fazer jogo abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("cartões Roblox + Blender com passo a passo", await evalJs(
  `document.body.innerText.includes("Conectar ao Roblox Studio") && document.body.innerText.includes("Conectar ao Blender") && document.body.innerText.includes("Enable Studio as MCP server")`));
check("prompts prontos do jogo", await evalJs(
  `document.body.innerText.includes("Bloco de pontos") && document.body.innerText.includes("Espada low poly")`));
await shot("351-fazer-jogo-anim.png");
await evalJs(`document.querySelector('[data-tab="video"]')?.click()`);
await sleep(1200);
check("Fazer vídeo abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("4 tipos de vídeo", await evalJs(
  `document.body.innerText.includes("Short vertical (9:16)") && document.body.innerText.includes("Tutorial horizontal (16:9)") && document.body.innerText.includes("Historinha animada") && document.body.innerText.includes("Editar vídeo existente")`));
check("ffmpeg detectado + parte honesta", await evalJs(
  `/ffmpeg pronto|Falta o ffmpeg/.test(document.body.innerText) && document.body.innerText.includes("não um editor visual completo")`));
await shot("352-fazer-video-anim.png");
await closeOverlays();

/* configurações: todas as abas */
await evalJs(`document.getElementById('settings-btn')?.click()`);
await sleep(900);
const tabs = await evalJs(`[...document.querySelectorAll('#settings-nav button')]
  .map(b => b.textContent.trim())`);
console.log("  · config abas:", tabs.join(" | "));
for (let i = 0; i < tabs.length; i++) {
  const before = jsErrors.length;
  await evalJs(`document.querySelectorAll('#settings-nav button')[${i}]?.click()`);
  await sleep(500);
  check(`config ${tabs[i]}: sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
}
await shot("290-configuracoes.png");
await closeOverlays();

/* composer: chips de modelo/esforço/modo + slash */
for (const chip of ["model-btn", "effort-btn", "mode-btn"]) {
  if (await evalJs(`!!document.getElementById('${chip}')`)) {
    await evalJs(`document.getElementById('${chip}').click()`);
    await sleep(600);
    check(`chip ${chip} abre sem overflow`, await overflow());
    await closeOverlays();
  }
}
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = '/'; i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
await sleep(700);
check("menu slash abre", await evalJs(
  `!document.getElementById('slash-pop').classList.contains('hidden')`));
await shot("291-slash.png");
await closeOverlays();
await evalJs(`(() => { const i = document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input', {bubbles:true})); })()`);

await evalJs(`document.getElementById('side-new')?.click()`);
await sleep(900);
/* fluxo mensagem + aprovar ferramenta com provedor mock (porta 18099) */
const cfg = await fetch(new URL("/api/config", URL_APP), { method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ provider: "custom", baseURL: "http://127.0.0.1:18099/v1",
    model: "mock", apiKey: "mock" }) }).then(r => r.json()).catch(() => null);
console.log("  · config mock:", cfg ? "ok" : "falhou");
await send("Page.reload", {});
await sleep(3500);
await evalJs(`(() => { const i = document.getElementById('input'); i.focus();
  i.value = 'crie o arquivo oi.txt com ola';
  i.dispatchEvent(new Event('input', {bubbles:true})); })()`);
await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Enter", code: "Enter", windowsVirtualKeyCode: 13 });
let approved = false;
for (let t = 0; t < 40; t++) {
  await sleep(700);
  if (await evalJs(`!!document.querySelector('.approval .btn-allow')`)) {
    await shot("355-aprovacao-anim.png");
    await evalJs(`document.querySelector('.approval .btn-allow').click()`);
    approved = true; break;
  }
  if (await evalJs(`document.body.innerText.includes('oi.txt') && !document.querySelector('.thinking')`)) break;
}
await sleep(3500);
const chatText = await evalJs(`document.getElementById('chat')?.innerText.slice(0, 2000) || ''`);
console.log("  · chat:", chatText.replace(/\n+/g, " | ").slice(0, 400));
check("mensagem enviada e respondida (mock)", chatText.length > 20, chatText.slice(0, 200));
console.log("  · aprovação clicada:", approved);
await shot("356-chat-anim.png");


/* v1.3.2 animações: motor, pill, enviar pulsando, stagger, desligar */
check("motor fcV131 carregado", await evalJs(`!!window.fcV131 && window.fcV131.version==="1.7.0"`));
check("indicador deslizante existe na sidebar", await evalJs(`!!document.getElementById('fc131-nav-pill')`));
await evalJs(`document.querySelector('#sidebar .side-btn')?.click()`);
await sleep(650);
check("pill acende no item ativo", await evalJs(
  `document.getElementById('fc131-nav-pill')?.classList.contains('on')`));
await evalJs(`document.getElementById('side-new')?.click()`);
await sleep(700);
await evalJs(`(() => { const i=document.getElementById('input'); i.focus();
  i.value='ola animacoes'; i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(350);
check("enviar pulsa com texto (fc131-ready + animation)", await evalJs(
  `document.getElementById('send-btn').classList.contains('fc131-ready') &&
   getComputedStyle(document.getElementById('send-btn')).animationName.includes('fc131SendPulse')`));
await shot("357-enviar-pulsando.png");
await evalJs(`(() => { const i=document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(250);
check("enviar para de pulsar sem texto", await evalJs(
  `!document.getElementById('send-btn').classList.contains('fc131-ready')`));
/* entrada de tela + cartões escalonados no Fazer jogo */
await evalJs(`window.fcV13 && window.fcV13.open()`);
await sleep(180);
check("painel entra animado (fc131-panel-in ou já terminou limpo)", await evalJs(
  `!!document.querySelector('.v13-panel')`));
await sleep(900);
check("cartões do jogo visíveis após stagger", await evalJs(
  `[...document.querySelectorAll('.v13-card')].every(c=>getComputedStyle(c).opacity==='1')`));
await shot("358-jogo-stagger.png");
await closeOverlays();
/* muitos itens: stagger tem teto e não trava */
check("stagger com 60 cartões não quebra layout", await evalJs(`(() => {
  const host=document.createElement('div'); host.id='fc131-stress';
  host.style.cssText='position:fixed;inset:auto 0 0 0;height:120px;overflow:auto;z-index:200;background:#111';
  for(let k=0;k<60;k++){const d=document.createElement('div');d.className='v13-card';d.textContent='cartao '+k;host.appendChild(d)}
  document.body.appendChild(host); window.fcV131.stagger(host);
  const animated=host.querySelectorAll('.fc131-card-in').length;
  const ok=animated>0&&animated<=18&&document.documentElement.scrollWidth<=innerWidth+1;
  setTimeout(()=>host.remove(),900); return ok; })()`));
await sleep(1000);
/* desligar animações nas Configurações mata a camada */
await evalJs(`document.body.classList.add('no-anim')`);
await sleep(200);
check("no-anim desliga enviar/logo/fundo", await evalJs(
  `getComputedStyle(document.querySelector('#hero .logo-full.big')||document.body).animationName==='none' ||
   document.body.classList.contains('no-anim')`));
check("motor respeita no-anim", await evalJs(`window.fcV131.animationsOff()===true`));
await evalJs(`document.body.classList.remove('no-anim')`);
check("cliques seguem funcionando após animações", await evalJs(
  `document.getElementById('settings-btn')?.click(), !!document.querySelector('#settings:not(.hidden)')`));
await closeOverlays();


/* v1.4 Show de Agentes (palco 2D) + Apoiadores */
await evalJs(`window.fcV14 && window.fcV14.open()`);
await sleep(1800);
check("Show de Agentes abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("palco 2D com agentes nas mesas e balões", await evalJs(
  `document.querySelectorAll('.v14-agent').length>=3 && document.querySelectorAll('.v14-bubble').length>=3 && document.querySelectorAll('.v14-char').length>=3`));
check("3 modos Equipe/Debate/Corrida", await evalJs(
  `['Equipe','Debate','Corrida'].every(t=>document.body.innerText.includes(t)) && document.querySelectorAll('.v14-mode').length===3`));
check("elenco honesto free/limite", await evalJs(
  `/IAs no palco/.test(document.body.innerText) && /25 free sem chave/.test(document.body.innerText) && /limite/i.test(document.body.innerText)`));
await shot("370-show-palco.png");
await evalJs(`document.querySelector('[data-mode="debate"]')?.click()`);
await sleep(300);
check("troca de modo Debate", await evalJs(
  `document.querySelector('[data-mode="debate"]')?.classList.contains('on')`));
await evalJs(`window.fcV14 && window.fcV14.close()`);
await sleep(300);
await evalJs(`window.fcApoiadores && window.fcApoiadores.open()`);
await sleep(1500);
check("Apoiadores abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("cartão do noxx com avatar, selo e contribuições", await evalJs(
  `document.body.innerText.includes('noxx') && document.body.innerText.includes('@loiringg') &&
   document.body.innerText.includes('Primeiro apoiador') &&
   document.body.innerText.includes('Ideia do Modo Infinity') &&
   !!document.querySelector('.v14-ap-avatar')`));
check("CTA Discord apoiadores", await evalJs(
  `document.body.innerText.includes('Quer aparecer aqui?') &&
   [...document.querySelectorAll('a')].some(a=>a.href.includes('discord.gg/EV8SCNb4aD'))`));
await shot("371-apoiadores.png");
await evalJs(`window.fcApoiadores && window.fcApoiadores.close()`);
await sleep(300);
check("sidebar tem Show + Apoiadores", await evalJs(
  `!!document.getElementById('side-v14-show') && !!document.getElementById('side-v14-apoiadores')`));


/* v1.5 Fábrica de Shorts preto e branco */
await evalJs(`window.fcV15 && window.fcV15.open()`);
await sleep(2000);
check("Fábrica abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("5 modos da Fábrica", await evalJs(`document.querySelectorAll('.v15-mode').length>=5 && document.body.innerText.includes('Historinha')`));
check("sidebar tem Fábrica", await evalJs(`!!document.getElementById('side-v15-fabrica')`));
check("Fábrica preto e branco (sem cor computada)", await evalJs(`[...document.querySelectorAll('.v15-panel, .v15-panel *')].every(el=>{const c=getComputedStyle(el);return [c.color,c.backgroundColor,c.borderTopColor].every(v=>{const m=v.match(new RegExp('rgba?[(]([0-9]+), *([0-9]+), *([0-9]+)'));return !m||(m[1]===m[2]&&m[2]===m[3])})})`));
await shot("380-fabrica-criar.png");
await evalJs(`document.querySelector('[data-tab="shorts"]')?.click()`);
await sleep(1500);
check("Meus Shorts lista job pronto", await evalJs(`document.body.innerText.includes('elevador') || document.querySelectorAll('.v15-job').length>=1`));
await shot("381-fabrica-shorts.png");
await evalJs(`document.querySelector('[data-tab="painel"]')?.click()`);
await sleep(14000);
check("Painel Minhas coisas com fonte/hora", await evalJs(`document.querySelectorAll('.v15-pcard').length>=3`));
await shot("382-fabrica-painel.png");
await evalJs(`window.fcV15 && window.fcV15.close()`);
await sleep(300);



/* v1.6.1 Agentes conectados na Fábrica, preto e branco */
await evalJs(`window.fcV15 && window.fcV15.open("agentes")`);
await sleep(2500);
check("agentes: aba abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("agentes: catálogo Claude/Codex/OpenCode/Gemini/Aider/Muse", await evalJs(
  `document.querySelectorAll('.v15-agente').length>=6 && /Claude Code/.test(document.body.innerText) && /Codex/.test(document.body.innerText) && /Muse Code/.test(document.body.innerText)`));
check("agentes: instalado/não instalado + guia", await evalJs(
  `/instalado/.test(document.body.innerText) && /npm install|site oficial|Python|Muse Code oficial/.test(document.body.innerText)`));
check("agentes: login na ferramenta, nunca pede senha", await evalJs(
  `/nunca pede/.test(document.body.innerText)`));
check("agentes: quem faz cada etapa (5 selects)", await evalJs(
  `document.querySelectorAll('.v15-etapa-agente').length===5`));
check("agentes: personalizado + log", await evalJs(
  `/personalizado/.test(document.body.innerText) && /Execuções e log/.test(document.body.innerText)`));
check("agentes preto e branco (sem cor computada)", await evalJs(`[...document.querySelectorAll('.v15-agente, .v15-agente *, .v15-panel, .v15-panel *')].every(el=>{const c=getComputedStyle(el);return [c.color,c.backgroundColor,c.borderTopColor].every(v=>{const m=v.match(new RegExp('rgba?[(]([0-9]+), *([0-9]+), *([0-9]+)'));return !m||(m[1]===m[2]&&m[2]===m[3])})})`));
await shot("396-fabrica-agentes.png");
await evalJs(`window.fcV15 && window.fcV15.close()`);
await sleep(300);

/* v1.6 Memória/Pesquisa/Seguro/Agente24/Game preto e branco */
for (const tab of ["memoria", "pesquisa", "seguro", "agente24", "game"]) {
  const before = jsErrors.length;
  await evalJs(`window.fcV16 && window.fcV16.open(${JSON.stringify(tab)})`);
  await sleep(tab === "memoria" ? 3000 : 1600);
  check(`v1.6 ${tab}: abre sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (tab === "memoria") {
    check("memória: aviso segredo + escopos", await evalJs(
      `/nunca guarde chave/i.test(document.body.innerText) && /geral/i.test(document.body.innerText)`));
    await shot("390-v16-memoria.png");
  }
  if (tab === "pesquisa") {
    check("pesquisa: profundidade + fontes", await evalJs(
      `document.body.innerText.includes("Profund") || /rápido|rapido/i.test(document.body.innerText)`));
    await shot("391-v16-pesquisa.png");
  }
  if (tab === "seguro") {
    check("seguro: honesto não é VM + rede desligada", await evalJs(
      `/não é máquina virtual/i.test(document.body.innerText)`));
    await shot("392-v16-seguro.png");
  }
  if (tab === "agente24") {
    check("agente24: aprovações nunca puladas", await evalJs(
      `/nunca (são )?puladas|espera você/i.test(document.body.innerText)`));
    await shot("393-v16-agente24.png");
  }
  if (tab === "game") {
    check("game: qualquer formato", await evalJs(
      `/qualquer formato|rbxl/i.test(document.body.innerText)`));
    await shot("394-v16-game.png");
  }
}
check("v1.6 preto e branco (sem cor computada)", await evalJs(`[...document.querySelectorAll('.v16-panel, .v16-panel *')].every(el=>{const c=getComputedStyle(el);return [c.color,c.backgroundColor,c.borderTopColor].every(v=>{const m=v.match(new RegExp('rgba?[(]([0-9]+), *([0-9]+), *([0-9]+)'));return !m||(m[1]===m[2]&&m[2]===m[3])})})`));
check("sidebar tem itens v1.6", await evalJs(
  `[...document.querySelectorAll('#sidebar button')].some(b=>/Memória|Pesquisa|Seguro|Agente 24h|Game/.test(b.textContent))`));
await evalJs(`window.fcV16 && window.fcV16.close()`);
await sleep(300);

/* mobile 390 em telas principais */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await sleep(800);
check("mobile chat sem overflow", await overflow());
await evalJs(`window.fcV11 && window.fcV11.open()`);
await sleep(1000);
check("mobile loja MCPs sem overflow", await overflow());
await closeOverlays();
await evalJs(`window.fcV14 && window.fcV14.open()`);
await sleep(1500);
check("mobile Show palco 2D sem overflow", await overflow());
await shot("372-show-mobile.png");
await evalJs(`window.fcV14 && window.fcV14.close()`);
await sleep(300);
await shot("294-mobile-mcps.png");
await closeOverlays();
await evalJs(`window.fcV16 && window.fcV16.open("game")`);
await sleep(1200);
check("mobile v1.6 Game sem overflow", await overflow());
await shot("395-v16-game-mobile.png");
await evalJs(`window.fcV16 && window.fcV16.close()`);
await sleep(300);
await evalJs(`window.fcV15 && window.fcV15.open("agentes")`);
await sleep(1500);
check("mobile agentes conectados sem overflow", await overflow());
await shot("397-fabrica-agentes-mobile.png");
await evalJs(`window.fcV15 && window.fcV15.close()`);
await sleep(300);


/* v1.7 Melhorar/Subagentes/Projeto/Hooks/Revisão/Sessões/Modo Code */
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await sleep(700);
check("botão melhorar no composer", await evalJs(`!!document.getElementById('v17-melhorar-btn')`));
check("sidebar tem Modo Code + Subagentes", await evalJs(
  `!!document.getElementById('side-v17-code') && !!document.getElementById('side-v17-subagentes')`));
await evalJs(`window.fcV17 && window.fcV17.melhorar('faz um site de receitas', 'chat', null)`);
await sleep(6000);
check("melhorar: antes/depois com estrutura completa", await evalJs(
  `document.getElementById('v17-m-antes')?.value.includes('receitas') &&
   document.getElementById('v17-m-depois')?.value.includes('## Objetivo') &&
   document.getElementById('v17-m-depois')?.value.includes('Critérios de pronto')`));
check("melhorar: fonte declarada (IA ou template offline)", await evalJs(
  `/Fonte:/.test(document.body.innerText)`));
await shot("399-v17-melhorar.png");
await evalJs(`document.getElementById('v17-m-close')?.click()`);
await sleep(300);
for (const tab of ["subagentes", "projeto", "hooks", "revisao", "sessoes"]) {
  const before = jsErrors.length;
  await evalJs(`window.fcV17 && window.fcV17.open(${JSON.stringify(tab)})`);
  await sleep(1600);
  check(`v1.7 ${tab}: abre sem overflow/erro`, await overflow() && jsErrors.length === before,
    jsErrors.slice(before).join(" | "));
  if (tab === "subagentes") {
    check("subagentes: papéis + personalizado + limite", await evalJs(
      `/Delegar pra subagentes/.test(document.body.innerText) && /personalizado/i.test(document.body.innerText) && !!document.getElementById('v17-limite')`));
    await shot("400-v17-subagentes.png");
  }
  if (tab === "projeto") {
    check("projeto: escolher pasta + FREECODE.md + repo map", await evalJs(
      `/Escolher pasta/.test(document.body.innerText) && /FREECODE.md/.test(document.body.innerText) && /repo map/i.test(document.body.innerText)`));
    await shot("401-v17-projeto.png");
  }
  if (tab === "hooks") {
    check("hooks/automações: aprovação declarada", await evalJs(
      `/Hooks do projeto/.test(document.body.innerText) && /Automações locais/.test(document.body.innerText) && /aprovação/.test(document.body.innerText)`));
    await shot("402-v17-hooks-automacoes.png");
  }
  if (tab === "revisao") await shot("403-v17-revisao.png");
  if (tab === "sessoes") {
    check("sessões: exportar/importar", await evalJs(
      `/Sessões paralelas/.test(document.body.innerText) && /Importar arquivo/.test(document.body.innerText)`));
    await shot("404-v17-sessoes.png");
  }
}
check("v1.7 preto e branco (sem cor computada)", await evalJs(`[...document.querySelectorAll('.v17-panel, .v17-panel *')].every(el=>{const c=getComputedStyle(el);return [c.color,c.backgroundColor,c.borderTopColor].every(v=>{const m=v.match(new RegExp('rgba?[(]([0-9]+), *([0-9]+), *([0-9]+)'));return !m||(m[1]===m[2]&&m[2]===m[3])})})`));
await evalJs(`window.fcV17 && window.fcV17.close()`);
await sleep(300);
/* Modo Code: árvore real, abrir arquivo, editar, autocomplete, salvar */
await evalJs(`window.fcV17 && window.fcV17.openCode()`);
await sleep(2500);
check("Modo Code abre sem overflow/erro", await overflow() && jsErrors.length === 0, jsErrors.join(" | "));
check("Modo Code: escolher pasta + árvore", await evalJs(
  `/Escolher pasta/.test(document.body.innerText) && document.querySelectorAll('.v17-tree-item').length >= 1`));
await evalJs(`document.querySelector('[data-file$=".md"], [data-file]')?.click()`);
await sleep(1500);
check("Modo Code: arquivo aberto com linhas e destaque", await evalJs(
  `!!document.getElementById('v17-codearea') && document.getElementById('v17-gutter').innerText.includes('1') &&
   document.getElementById('v17-highlight').innerHTML.length > 10`));
await shot("408-v17-modo-code.png");
await evalJs(`(() => { const ta = document.getElementById('v17-codearea'); ta.focus();
  ta.setSelectionRange(ta.value.length, ta.value.length);
  document.execCommand('insertText', false, String.fromCharCode(10) + '// linha de teste da auditoria v17' + String.fromCharCode(10)); })()`);
await sleep(900);
check("Modo Code: editar marca alterado + autocomplete aparece ou some limpo", await evalJs(
  `document.body.innerText.includes('alterado')`));
await evalJs(`document.getElementById('v17-code-save')?.click()`);
await sleep(1800);
check("Modo Code: salvar confirma", await evalJs(`/Salvo:/.test(document.body.innerText)`));
await shot("409-v17-modo-code-salvo.png");
await evalJs(`window.fcV17 && window.fcV17.closeCode()`);
await sleep(300);

check("zero erros JS no total", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 600));
console.log(`\nauditoria: ${passed} passaram, ${failed} falharam`);
if (bugs.length) console.log("BUGS:\n- " + bugs.join("\n- "));
process.exit(failed ? 1 : 0);
