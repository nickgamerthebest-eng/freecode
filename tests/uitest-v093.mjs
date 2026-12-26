// Teste v0.9.3-beta: prédio e entorno com cor normal + modelos do
// Blender (boneco articulado e peças do prédio em GLB embutido).
// O resto da interface segue branco/preto/cinza (suíte v091).
// Uso: node tests/uitest-v092.mjs <url> [pasta-screenshots]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 600)); }
}

const P2_FAKE = { runs: [{
  id: "run-teste", name: "Site da equipe", task: "fazer o site", status: "trabalhando",
  createdAt: Date.now(), leaderSlotId: "s1",
  slots: [
    { id: "s1", name: "Site", role: "frontend", dir: "/tmp/site", provider: "ovh", model: "gemma",
      modelName: "Gemma 4", status: "trabalhando", assignment: "montar a página", lastMessage: "comecei a página" },
    { id: "s2", name: "Site", role: "designer", dir: "/tmp/site", provider: "kilo", model: "qwen",
      modelName: "Qwen3", status: "trabalhando", assignment: "cuidar do visual", lastMessage: "ajustando o layout" },
    { id: "s3", name: "Servidor", role: "backend", dir: "/tmp/servidor", provider: "ovh", model: "gptoss",
      modelName: "GPT-OSS", status: "pausado", assignment: "API", lastMessage: "pausado" },
  ],
  messages: [{ id: "m1", at: Date.now(), fromId: "s1", fromName: "Site", toId: "s2",
    kind: "ajuda", text: "me ajuda no layout?" }],
}] };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const targets = await (await fetch("http://127.0.0.1:19222/json")).json();
const page = targets.find((t) => t.type === "page");
const ws = new WebSocket(page.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let id = 0; const pending = new Map(); const jsErrors = [];
ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Fetch.requestPaused") {
    const { requestId, request } = msg.params;
    try {
      if (request.url.includes("/api/projeto2/state")) {
        await send("Fetch.fulfillRequest", { requestId, responseCode: 200,
          responseHeaders: [{ name: "Content-Type", value: "application/json" }],
          body: Buffer.from(JSON.stringify(P2_FAKE)).toString("base64") });
        return;
      }
      if (request.url.includes("/api/events")) {
        await send("Fetch.fulfillRequest", { requestId, responseCode: 200,
          responseHeaders: [{ name: "Content-Type", value: "text/event-stream" }], body: "" });
        return;
      }
      const res = await fetch(request.url, { method: request.method, headers: request.headers, body: request.postData });
      const buf = Buffer.from(await res.arrayBuffer());
      const headers = [];
      res.headers.forEach((value, name) => { if (!/content-length|content-encoding|transfer-encoding/i.test(name)) headers.push({ name, value }); });
      await send("Fetch.fulfillRequest", { requestId, responseCode: res.status, responseHeaders: headers, body: buf.toString("base64") });
    } catch {
      await send("Fetch.failRequest", { requestId, errorReason: "Failed" }).catch(() => {});
    }
  }
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.text + " " + (msg.params.exceptionDetails.exception?.description || ""));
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
const state = () => evalJs(`window.fcEmpresa3D.state()`);

await send("Page.enable"); await send("Runtime.enable");
await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`))
  await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.3", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.3')`));

/* abre a Empresa e injeta status reais variados + Projeto v2 + Canvas */
await evalJs(`window.openEmpresa("")`);
await waitFor(`window.fcEmpresa3D && window.fcEmpresa3D.state().ready && !window.fcEmpresa3D.state().fallback`, "predio 3d");
await evalJs(`(() => {
  teamRun.agents[0].status = "trabalhando"; teamRun.agents[0].detail = "planejando a tarefa";
  teamRun.agents[0].modelName = "Nemotron Lightning";
  teamRun.agents[1].status = "aguardando"; teamRun.agents[1].detail = "esperando aprovação pra escrever";
  teamRun.agents[1].modelName = "Gemma 4";
  teamRun.agents[2].status = "pronto"; teamRun.agents[2].detail = "entregou o visual";
  teamRun.agents[2].modelName = "Qwen3";
  teamRun.agents[3].status = "erro"; teamRun.agents[3].detail = "teste falhou";
  teamRun.agents[3].error = "1 teste falhou"; teamRun.agents[3].modelName = "GPT-OSS";
  window.__fcCanvasBuilding = {
    flow: { id: "fluxo1", name: "Entrega", nodes: [
      { id: "n1", type: "agente", label: "Revisor", role: "testador", prompt: "revisar" },
      { id: "n2", type: "agente", label: "Escritor", role: "pesquisador", prompt: "documentar" },
    ] },
    task: "entregar", running: true,
    nodeStatus: { n1: { kind: "running", text: "revisando" }, n2: { kind: "waiting", text: "aguardando aprovação" } },
  };
  updateTeamUI();
  empresaSyncCharacters();
})()`);
await waitFor(`window.fcEmpresa3D.state().blender && window.fcEmpresa3D.state().blender.boneco`, "modelos do Blender", 30000);
await sleep(2600);
let st = await state();
console.log("  · estado:", JSON.stringify({ floors: st.floors?.length, chars: st.chars?.length,
  meshes: st.meshes, drawCalls: st.drawCalls, triangles: st.triangles, buildMs: st.buildMs, fps: st.fps }));
check("prédio monta com recepção + equipe + Projeto v2 + Canvas + reunião (5 andares)",
  st.floors.length === 5 && st.floors[0].kind === "recepcao" &&
  st.floors.some((f) => f.label.includes("Projeto v2")) &&
  st.floors.some((f) => f.label.includes("Canvas")) &&
  st.floors[st.floors.length - 1].kind === "reuniao", JSON.stringify(st.floors));
check("salas do Projeto v2 por pasta (Site compartilhada + Servidor)",
  st.floors.some((f) => f.rooms.includes("Site") && f.rooms.includes("Servidor")), JSON.stringify(st.floors));
check("9 bonecos reais (4 equipe + 3 Projeto v2 + 2 Canvas)", st.chars.length === 9, st.chars.length);
check("modelos do Blender carregados (boneco + peças, GLB < 3MB)",
  st.blender?.boneco === true && st.blender.pecas.includes("Desk") && st.blender.pecas.includes("Cabin") &&
  st.blender.pecas.includes("Tree") && st.blender.pecas.includes("Car") && st.blender.bytes < 3 * 1024 * 1024,
  JSON.stringify(st.blender));
check("bonecos vieram do Blender e têm cor por papel",
  st.chars.every((c) => c.blender === true) &&
  new Set(st.chars.map((c) => c.color)).size >= 4 &&
  st.chars.every((c) => !/^#([0-9a-f]{2})\1\1$/i.test(c.color)),
  JSON.stringify(st.chars.map((c) => c.name + ":" + c.color)));
check("céu colorido (não é cinza)", st.colorful === true && !/^#([0-9a-f]{2})\1\1$/i.test(st.sky), st.sky);
check("bonecos articulados: 2 braços, 2 pernas, 2 olhos, boquinhas e partículas",
  st.chars.every((c) => c.parts.arms === 2 && c.parts.legs === 2 && c.parts.eyes === 2 &&
    c.parts.mouths >= 5 && c.parts.particles >= 5), JSON.stringify(st.chars[0]));
check("status reais refletidos nos bonecos",
  ["trabalhando", "aguardando", "pronto", "erro", "pausado"].every((s) => st.chars.some((c) => c.status === s)),
  JSON.stringify(st.chars.map((c) => c.status)));
check("etiquetas com nome/modelo/status visíveis",
  await evalJs(`document.querySelectorAll('.empresa-label').length >= 9 &&
    document.body.innerText.includes('Gemma 4')`));
check("barra de vistas do prédio (Prédio/Recepção/Equipe/Reunião/Sala)",
  await evalJs(`[...document.querySelectorAll('.empresa-view-btn')].map(b=>b.textContent).join('|')`)
    .then((t) => /Prédio/.test(t) && /Recepção/.test(t) && /Equipe/.test(t) && /Reunião/.test(t) && /Dentro da sala/.test(t)));
await shot("140-predio-colorido.png");

/* andar da equipe de perto: bonecos fofos trabalhando/acenando */
await evalJs(`window.fcEmpresa3D.setView("floor:1")`);
await sleep(2200);
st = await state();
check("vista do andar da equipe", st.view === "floor:1");
check("poses por status (pensando/acenando/erro sentado)",
  st.chars.some((c) => c.pose === "pensando") || st.chars.some((c) => c.pose === "digitando"),
  JSON.stringify(st.chars.map((c) => c.name + ":" + c.pose)));
await shot("141-andar-equipe-colorido.png");

/* clicar num boneco (etiqueta) foca e abre detalhe */
await evalJs(`[...document.querySelectorAll('.empresa-label')].find(l => l.innerText.includes('Programador'))?.click()`);
await sleep(1800);
check("clique no boneco abre detalhe e foca a sala",
  await evalJs(`!document.getElementById('empresa-detail').classList.contains('hidden') &&
    document.getElementById('empresa-detail').innerText.includes('Programador')`) &&
  (await state()).view === "sala");
await shot("142-bonecos-coloridos-perto.png");

/* comemoração na reunião (Designer pronto subiu de elevador) */
await evalJs(`window.fcEmpresa3D.setView("reuniao")`);
await sleep(12000);
st = await state();
const designer = st.chars.find((c) => c.name === "Designer");
check("boneco pronto foi pra reunião e comemora",
  designer && designer.floor === st.floors.length - 1 && designer.pose === "comemorando",
  JSON.stringify(designer));
await shot("143-comemorando-colorido.png");

/* tema claro: prédio acompanha e segue colorido (v0.9.3) */
await evalJs(`window.fcV08.applyTheme({ id: "branco-preto-claro", name: "Branco e Preto Claro", mode: "light", colors: {} });
  window.fcEmpresa3D.setView("predio")`);
await sleep(2200);
st = await state();
check("tema claro aplicado no prédio", st.light === true);
const scan = await evalJs(`(() => {
  const offenders = []; let checked = 0;
  const parse = (v) => { const out = []; const re = /rgba?\\(([^)]+)\\)/g; let m;
    while ((m = re.exec(String(v || "")))) { const n = m[1].split(/[,/\\s]+/).filter(Boolean).map(Number);
      if (n.length >= 3) out.push(n); } return out; };
  for (const el of document.querySelectorAll("#empresa *")) {
    const cs = getComputedStyle(el);
    for (const p of ["color","backgroundColor","borderTopColor","fill","stroke"]) {
      for (const [r,g,b] of parse(cs[p])) { checked++;
        if (!(r===g && g===b) && offenders.length < 8) offenders.push(el.tagName + " " + p + "=" + cs[p]); }
    }
  }
  return { checked, offenders };
})()`);
check("Empresa colorida no tema claro (cores com matiz presentes)", scan.offenders.length > 0 && st.colorful === true, scan.offenders.join(" | "));
await shot("144-predio-colorido-claro.png");
await evalJs(`window.fcV08.applyTheme({ id: "branco-preto", name: "Branco e Preto", mode: "dark", colors: {} })`);
await sleep(700);

/* performance em headless */
await sleep(2200);
st = await state();
console.log(`  · performance: fps=${st.fps} buildMs=${st.buildMs} meshes=${st.meshes} drawCalls=${st.drawCalls} triangles=${st.triangles}`);
check("performance medida (fps > 0 e montagem registrada)", st.fps > 0 && st.buildMs >= 0,
  JSON.stringify({ fps: st.fps, buildMs: st.buildMs }));

/* mobile sem overflow */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await evalJs(`window.fcEmpresa3D.setView("predio")`);
await sleep(1200);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 392`),
  await evalJs(`document.documentElement.scrollWidth`));
await shot("145-predio-colorido-mobile.png");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });

/* fallback 2D por andar */
await send("Page.navigate", { url: URL_APP + "?empresa2d" });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app fallback", 30000);
await evalJs(`window.openEmpresa("")`);
await sleep(900);
const fb = await state();
check("fallback 2D lista o prédio por andar com bonecos coloridos",
  fb.fallback === true && fb.floors >= 3 &&
  await evalJs(`document.querySelectorAll('.empresa-fallback-floor').length >= 3 &&
    document.querySelectorAll('.empresa-mini-boneco').length >= 4 &&
    [...document.querySelectorAll('.empresa-mini-boneco')].some(el =>
      !/^#([0-9a-f]{2})\\1\\1$/i.test(el.style.getPropertyValue('--agent-color').trim()))`),
  JSON.stringify(fb));
await shot("146-fallback-colorido.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 500));
console.log(`\nv0.9.3 UI: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
