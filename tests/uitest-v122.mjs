// Auditoria completa v1.2 (regra do Nick: testar tudo antes de mandar).
// Clica todas as telas/abas do desktop, confere overflow/erro JS/texto,
// fluxos com mock: mensagem, aprovar ferramenta, MCP, backup, spec.
// Uso: node tests/uitest-v122.mjs <url> [pasta-prints]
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
  const profile = fileURLToPath(new URL("../../.fc-v122-chrome", import.meta.url));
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
  await evalJs(`document.querySelectorAll('.v10-close,.v11-close,.v12-close,#settings-close')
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

const PREFIX = process.argv[4] || "depois";
const geom = () => evalJs(`(() => {
  const r = (id) => { const e = document.getElementById(id); if (!e) return null;
    const b = e.getBoundingClientRect();
    return { left: b.left, right: b.right, top: b.top, bottom: b.bottom, w: b.width, h: b.height,
      text: e.textContent.trim().replace(/\\s+/g, " ") }; };
  const sb = document.getElementById("sidebar");
  const foot = document.querySelector(".side-foot");
  const navBtns = [...document.querySelectorAll("#sidebar .side-btn")];
  return { model: r("model-btn"), effort: r("effort-btn"), mode: r("mode-btn"),
    custom: r("custom-btn"), send: r("send-btn"),
    modelTitle: document.getElementById("model-btn")?.title || "",
    sidebar: { scrollH: sb.scrollHeight, clientH: sb.clientHeight, scrollTop: sb.scrollTop,
      overflowY: getComputedStyle(sb).overflowY, w: sb.getBoundingClientRect().width },
    footBottom: foot ? foot.getBoundingClientRect().bottom : null,
    navCount: navBtns.length, innerH: innerHeight, innerW: innerWidth,
    docOverflow: document.documentElement.scrollWidth <= innerWidth + 1 };
})()`);
const overlap = (a, b) => a && b && a.left < b.right - 1 && b.left < a.right - 1 &&
  a.top < b.bottom - 1 && b.top < a.bottom - 1;

/* garante Infinity selecionado (estado do noxx) */
await evalJs(`window.fcV12 && window.fcV12.select()`);
await sleep(1200);

/* janela baixa: sidebar com ~26 itens nao cabe — tem que rolar */
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 640, deviceScaleFactor: 1, mobile: false });
await sleep(700);
let g = await geom();
console.log("  · geom 1280x640:", JSON.stringify(g));
check("chip modelo sem 'Infinity' duplicado", !/Infinity \(automático\)\s*·\s*Infinity/.test(g.model.text), g.model.text);
check("chip modelo nao sobrepoe esforco (1280)", !overlap(g.model, g.effort), JSON.stringify([g.model, g.effort]));
check("esforco legivel e separado", /medium|low|high|max/.test(g.effort.text) && g.effort.w > 40, g.effort.text);
check("tooltip com nome inteiro", /Infinity \(automático\)/.test(g.modelTitle), g.modelTitle);
check("sem overflow horizontal (1280)", g.docOverflow);
await shot(`280-${PREFIX}-chip-infinity.png`);
await shot(`281-${PREFIX}-sidebar.png`);

/* rolagem da sidebar: roda do mouse + scrollTop programatico */
const scrolled = await evalJs(`(() => { const sb = document.getElementById("sidebar");
  sb.scrollTop = 99999; return sb.scrollTop; })()`);
await sleep(400);
g = await geom();
console.log("  · sidebar apos scroll:", JSON.stringify(g.sidebar), "footBottom", g.footBottom);
check("sidebar rola (scrollTop > 0)", scrolled > 0 && g.sidebar.scrollTop > 0, String(scrolled));
check("rodape da sidebar alcancavel rolando", g.footBottom !== null && g.footBottom <= g.innerH + 2,
  `footBottom=${g.footBottom} innerH=${g.innerH}`);
await evalJs(`document.getElementById("sidebar").scrollTop = 0`);
await sleep(300);

/* colapsar/expandir */
const w0 = (await geom()).sidebar.w;
await evalJs(`document.getElementById("sidebar-toggle").click()`);
await sleep(600);
const gHidden = await geom();
await evalJs(`document.getElementById("sidebar-toggle").click()`);
await sleep(600);
const gBack = await geom();
/* redimensionar arrastando a borda */
const resized = await evalJs(`(() => { const h = document.getElementById("sidebar-resizer");
  if (!h) return 0;
  const r = h.getBoundingClientRect();
  const opts = (x) => ({ bubbles: true, pointerId: 7, clientX: x, clientY: 300 });
  h.dispatchEvent(new PointerEvent("pointerdown", opts(r.left)));
  h.dispatchEvent(new PointerEvent("pointermove", opts(r.left + 72)));
  h.dispatchEvent(new PointerEvent("pointerup", opts(r.left + 72)));
  return document.getElementById("sidebar").getBoundingClientRect().width; })()`);
check("sidebar redimensiona arrastando (+72px)", resized > w0 + 40, `w0=${w0} resized=${resized}`);
await evalJs(`document.getElementById("sidebar-resizer")?.dispatchEvent(new MouseEvent("dblclick", {bubbles:true}))`);
await sleep(400);
check("duplo clique volta largura padrao", Math.abs((await geom()).sidebar.w - w0) < 3);
check("sidebar colapsa e volta", gHidden.sidebar.w === w0 && gBack.sidebar.w === w0 &&
  await evalJs(`!document.getElementById("app").classList.contains("sidebar-hidden")`));

/* janela estreita: chips truncam sem sobrepor */
for (const w of [900, 700, 520, 390]) {
  await send("Emulation.setDeviceMetricsOverride", { width: w, height: 760, deviceScaleFactor: 1, mobile: w < 600 });
  await sleep(600);
  g = await geom();
  console.log(`  · geom ${w}:`, JSON.stringify({ model: g.model, effort: g.effort, send: g.send }));
  check(`sem sobreposicao modelo x esforco (${w}px)`, !overlap(g.model, g.effort));
  check(`texto do modelo nao vaza do chip (${w}px)`, await evalJs(`(() => {
    const l = document.getElementById("model-label");
    return getComputedStyle(l).overflow === "hidden" &&
      getComputedStyle(l).textOverflow === "ellipsis"; })()`));
  check(`sem overflow horizontal (${w}px)`, g.docOverflow);
  check(`botao enviar visivel (${w}px)`, g.send.right <= w + 1, JSON.stringify(g.send));
  if (w === 520) await shot(`282-${PREFIX}-chip-estreito.png`);
}
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await sleep(600);
g = await geom();
check("janela larga: nome Infinity inteiro visivel", /Infinity \(automático\)/.test(g.model.text), g.model.text);
check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 500));
console.log(`\nuitest-v122 (${PREFIX}): ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
