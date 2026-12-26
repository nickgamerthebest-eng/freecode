// Teste v1.1: loja de MCPs, setup REA/Ghidra, importar JSON, mobile.
// Uso: node tests/uitest-v11.mjs <url> [pasta-screenshots] [caminho-mockmcp]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
const MOCK = process.argv[4] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 600)); }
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
  if (msg.method === "Runtime.exceptionThrown")
    jsErrors.push(msg.params.exceptionDetails.exception?.description || msg.params.exceptionDetails.text);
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
await send("Page.enable"); await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1500, height: 950, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`document.body.innerText.includes('Quer já vir com algum MCP')`, "setup MCPs");
await waitFor(`document.querySelector('[data-choice="rea+ghidra"]')`, "catálogo setup", 60000);
await sleep(500);
const setupText = await evalJs(`document.body.innerText.slice(0, 6000)`);
check("setup pergunta MCPs", /Quer já vir com algum MCP/.test(setupText));
for (const label of ["Nenhum", "REA", "Ghidra", "REA + Ghidra"])
  check("setup tem opção " + label, setupText.includes(label), setupText.slice(0, 400));
check("setup parte honesta RE", /engenharia reversa só de software/i.test(setupText));
check("setup mostra comando REA", setupText.includes("rea-agents@latest"), setupText.slice(0, 800));
await evalJs(`document.querySelector('[data-choice="rea+ghidra"]').click()`);
await sleep(400);
check("escolheu REA + Ghidra", await evalJs(
  `document.querySelector('[data-choice="rea+ghidra"]').getAttribute('aria-checked') === 'true'`));
await shot("211-setup-rea-ghidra.png");
/* volta pra Nenhum pra não baixar nada no teste; fluxo segue pro app */
await evalJs(`document.querySelector('[data-choice="none"]').click()`);
await sleep(300);
await evalJs(`document.querySelector('[data-setup-continue]').click()`);
await waitFor(`document.body.innerText.includes('Continuar pro FreeCode')`, "setup concluído", 60000);
await evalJs(`document.querySelector('[data-setup-continue]').click()`);
await sleep(2500);
/* download simulado da primeira abertura: Esc pula */
await send("Input.dispatchKeyEvent", { type: "keyDown", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
await send("Input.dispatchKeyEvent", { type: "keyUp", key: "Escape", code: "Escape", windowsVirtualKeyCode: 27 });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 90000);
await sleep(1500);
check("app abriu na v1.1.0", await evalJs(`document.getElementById('version-badge').textContent.includes('1.1.0')`));
check("fcV11 exposto", await evalJs(`!!window.fcV11 && typeof window.fcV11.open === 'function'`));
const nav = await evalJs(`[...document.querySelectorAll('#sidebar button')].map(b => b.textContent.trim()).filter(Boolean)`);
check("sidebar tem MCPs", nav.some(s => s.includes("MCPs")), JSON.stringify(nav));

await evalJs(`window.fcV11.open()`);
await waitFor(`document.body.innerText.includes('rea-agents@latest')`, "loja carregou");
await sleep(600);
const storeText = await evalJs(`document.body.textContent.slice(0, 60000)`);
for (const label of ["REA", "Ghidra", "Playwright", "Roblox Studio", "Brave Search"])
  check("loja tem " + label, storeText.includes(label));
check("loja mostra comando exato", storeText.includes("npx -y rea-agents@latest mcp"), storeText.slice(0, 600));
check("loja mostra requisitos", /Requisitos/.test(storeText) && /faltando neste PC|ok neste PC/.test(storeText));
check("loja sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await shot("210-loja-mcps.png");

/* instalar sem aprovação pela API recusa; com aprovação via UI mock import */
const noApprove = await evalJs(`fetch('/api/v11/mcp/install', {method:'POST', headers:{'Content-Type':'application/json'},
  body: JSON.stringify({id:'memory'})}).then(async r => ({status: r.status, body: await r.json()}))`);
check("install sem aprovação recusa (400)", noApprove.status === 400 && noApprove.body.needsApproval === true,
  JSON.stringify(noApprove));

if (MOCK) {
  const apiPost = async (path, body) => {
    const r = await fetch(new URL(path, URL_APP), { method: "POST",
      headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    return { status: r.status, body: await r.json() };
  };
  const mockText = JSON.stringify({ mcpServers: { mock: { command: MOCK, args: [], env: { SEGREDO: "nao-vaza" } } } });
  const imp = (await apiPost("/api/v11/mcp/import", { text: mockText })).body;
  check("import JSON prévia ok", imp.ok && imp.servers?.[0]?.name === "mock", JSON.stringify(imp));
  check("import prévia não vaza env", !JSON.stringify(imp).includes("nao-vaza"));
  const applied = (await apiPost("/api/v11/mcp/import/apply", { text: mockText, approved: true })).body;
  check("import apply instala e testa (echo)", applied.ok && JSON.stringify(applied).includes("echo"),
    JSON.stringify(applied).slice(0, 500));
  const cat = await (await fetch(new URL("/api/v11/mcp/catalog", URL_APP))).json();
  check("catálogo não vaza env", !JSON.stringify(cat).includes("nao-vaza"));
  check("mock instalado rodando", (cat.installed || []).some(s2 => s2.name === "mock" && s2.running),
    JSON.stringify(cat.installed));
  const off = (await apiPost("/api/v11/mcp/toggle", { name: "mock", enabled: false })).body;
  check("desativar mata processo", off.ok && off.disabled === true && !off.running, JSON.stringify(off));
  const removed = (await apiPost("/api/v11/mcp/remove", { name: "mock" })).body;
  check("remover limpa", removed.ok === true, JSON.stringify(removed));
}
const bad = await evalJs(`fetch('/api/v11/mcp/import', {method:'POST', headers:{'Content-Type':'application/json'},
  body: JSON.stringify({text:'npx -y pacote; rm -rf /'})}).then(async r => ({status:r.status, body: await r.json()}))`);
check("import comando perigoso recusa", bad.status === 400, JSON.stringify(bad));

/* mobile */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await sleep(800);
check("mobile sem overflow", await evalJs(`document.documentElement.scrollWidth <= innerWidth + 1`));
await shot("212-loja-mcps-mobile.png");

check("zero erros JS", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv1.1 UI: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
