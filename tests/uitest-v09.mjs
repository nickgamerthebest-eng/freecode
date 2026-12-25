// Teste v0.9: Modo Projeto v2 (montar, execução com chat, integração)
// contra o servidor real semeado com uma execução pronta.
// Uso: node tests/uitest-v09.mjs <url> <screenshots>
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
ws.addEventListener("message", async (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  // O Chromium desta VM bloqueia página -> rede local; o teste busca
  // no servidor local pelo Node e entrega a resposta ao navegador.
  if (msg.method === "Fetch.requestPaused") {
    const { requestId, request } = msg.params;
    try {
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
const api = (path, body) => evalJs(`fetch(${JSON.stringify(path)}, ${body ? `{method:"POST",headers:{"Content-Type":"application/json"},body:${JSON.stringify(JSON.stringify(body))}}` : `{}`}).then(r=>r.json())`);

await send("Page.enable"); await send("Runtime.enable");
await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`location.href.startsWith("http") && document.readyState !== "loading"`, "origem");
await evalJs(`try { localStorage.clear(); } catch {}`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.1", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.1')`));
check("sidebar tem Projeto v2", await evalJs(`!!document.getElementById('side-projeto2')`));

const state = await api("/api/projeto2/state");
check("state traz modelos e execução semeada", (state.models?.length || 0) >= 20 && (state.runs?.length || 0) >= 1,
  JSON.stringify({ models: state.models?.length, runs: state.runs?.length }));

await evalJs(`window.fcProjeto2.open()`);
await waitFor(`document.body.innerText.includes('Projeto v2') && document.querySelectorAll('[data-p2-slot-card]').length >= 2`, "montar");
check("montar com 2+ pastas e modelo por pasta", await evalJs(`document.querySelectorAll('[data-p2-slot-card]').length >= 2 && document.querySelectorAll('select[data-p2-field="model"]').length >= 2`));
await evalJs(`document.querySelector('[data-p2-load-config]')?.click()`);
await sleep(400);
await shot("110-projeto2-montar.png");

await evalJs(`window.fcV07.close(); window.fcProjeto2.open()`);
await waitFor(`document.querySelector('[data-p2-tab="execucao"]')`, "reabrir projeto2");
await evalJs(`document.querySelector('[data-p2-tab="execucao"]').click()`);
await waitFor(`document.body.innerText.includes('Pasta 1') && document.body.innerText.includes('ajuda')`, "execução/chat");
check("execução mostra cartões e chat da equipe", await evalJs(`document.body.innerText.includes('Gemma') || document.body.innerText.includes('Pasta 2')`));
await evalJs(`document.querySelector('.p2-body').scrollTop = 520`);
await sleep(500);
await shot("111-projeto2-execucao.png");

await evalJs(`document.querySelector('[data-p2-tab="integracao"]').click()`);
await waitFor(`document.querySelector('[data-p2-preview]')`, "integração");
await evalJs(`document.querySelector('[data-p2-preview]').click()`);
await waitFor(`document.body.innerText.includes('site.txt')`, "prévia integração");
check("prévia de integração lista arquivos com diff", await evalJs(`document.body.innerText.includes('servidor.txt')`));
await sleep(500);
await shot("112-projeto2-integracao.png");

// login com Google: sem Client ID explica os 3 passos
await evalJs(`window.fcProjeto2.close(); window.fcV07.open('account')`);
await waitFor(`document.body.innerText.includes('Entrar com Google') && document.body.innerText.includes('Google Cloud Console')`, "google");
check("tela Google explica ativação em 3 passos sem Client ID", await evalJs(`document.body.innerText.includes('Desktop app') && !!document.querySelector('#v07-google-client')`));
await evalJs(`document.querySelector('[data-google-host]').scrollIntoView()`);
await sleep(500);
await shot("114-login-google.png");

// mobile sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await evalJs(`window.fcV07.close(); window.fcProjeto2.open()`);
await waitFor(`document.querySelector('[data-p2-tab="execucao"]')`, "reabrir projeto2");
await evalJs(`document.querySelector('[data-p2-tab="execucao"]').click()`);
await sleep(700);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 392`));
await shot("113-projeto2-mobile.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 300));
console.log(`\nv0.9 UI: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
