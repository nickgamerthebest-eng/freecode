// Teste v0.8: temas, loja, editor inteligente, Best-of-N, Modo Call,
// gateway e atualização — contra o servidor real.
// Uso: node tests/uitest-v08.mjs <url> <screenshots>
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
  // Chromium desta VM bloqueia página -> rede local; busca pelo Node
  // (mesmo harness do uitest-v09).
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
check("app abriu na v0.9.3", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.3')`));
check("sidebar v0.8 com 4 telas novas", await evalJs(`document.querySelectorAll('#v08-nav button').length===4`));

// estado backend
const state = await api("/api/v08/state");
check("state traz só os 2 temas branco e preto", state.themes?.length === 2 && state.themes.every(t=>/^Branco e Preto/.test(t.name)), JSON.stringify(state.themes?.map(t=>t.name)));
check("state traz gateway e atualização", !!state.gateway && !!state.update);

// temas: aplicar claro pela UI
await evalJs(`window.fcV08.open('themes')`);
await waitFor(`document.body.innerText.includes('Branco e Preto Claro')`, "grade de temas");
await evalJs(`[...document.querySelectorAll('.v08-theme-card')].find(c=>c.innerText.includes('Branco e Preto Claro'))?.querySelector('button')?.click()`);
await sleep(600);
check("tema claro aplicado (classe + var)", await evalJs(`document.documentElement.classList.contains('theme-light') && getComputedStyle(document.documentElement).getPropertyValue('--bg').trim() !== '#0a0a0a'`));
await shot("100-tema-claro.png");
await evalJs(`if(!document.querySelector('.v08-theme-card')) window.fcV08.open('themes')`);
await waitFor(`document.querySelectorAll('.v08-theme-card').length>=2`, 'cards de tema');
await sleep(400);
await evalJs(`[...document.querySelectorAll('.v08-theme-card')].find(c=>c.innerText.includes('Branco e Preto') && !c.innerText.includes('Claro'))?.querySelector('button')?.click()`);
await sleep(500);
check("voltou pro tema escuro", await evalJs(`!document.documentElement.classList.contains('theme-light')`));

// loja
await evalJs(`window.fcV08.open('store')`);
await waitFor(`document.body.innerText.includes('Loja') && document.body.innerText.length > 500`, "loja");
const store = await api("/api/v08/store");
check("loja com 80+ itens (skills+assistentes+equipes)", (store.items?.length || 0) >= 80, String(store.items?.length));
await shot("101-loja.png");
const inst = await api("/api/v08/store/install", { kind: "skill", id: "testes" });
check("instalar skill da loja", inst.ok === true, JSON.stringify(inst));

// editor inteligente via API (UI augment conferida no harness do frontend)
const comp = await api("/api/v08/editor/complete", { path: "main.go", content: "package main\nfunc saudacao() {}\nfunc main(){ saud", prefix: "saud" });
check("autocomplete sugere símbolo/keyword", (comp.suggestions?.length || 0) > 0);
const fmt = await api("/api/v08/editor/format", { path: "dados.json", content: '{"a":1}' });
check("formatar JSON", fmt.content?.includes("\n"));

// pro: gateway + atualização + best-of-n
await evalJs(`window.fcV08.open('pro')`);
await waitFor(`document.body.innerText.includes('Gateway') || document.body.innerText.includes('Best-of-N')`, "pro");
await shot("102-pro-gateway.png");
const gw = await api("/api/v08/gateway", { enabled: true, exposeLan: false, limitPerMin: 60, regenToken: true });
check("gateway ligou e gerou token uma vez", gw.ok === true && typeof gw.token === "string" && gw.token.startsWith("fcgw-"));
const gwModels = await evalJs(`fetch('http://127.0.0.1:3848/v1/models',{headers:{Authorization:'Bearer ${gw.token}'}}).then(r=>r.json()).then(j=>j.data?.length||0).catch(()=>0)`);
check("gateway /v1/models responde com token", gwModels > 0, String(gwModels));
await api("/api/v08/gateway", { enabled: false, exposeLan: false, limitPerMin: 60, regenToken: false });
const upd = await api("/api/v08/update/check", { url: "", channel: "beta", auto: false });
check("atualização sem fonte avisa honesto", upd.ok === true && upd.updateAvailable === false);

// call com mock de voz/reconhecimento
await evalJs(`window.__fcCallMock = {
  voices: [{name:'Voz Teste PT', lang:'pt-BR'}, {name:'Voz Teste 2', lang:'pt-BR'}],
  speak: (t) => { window.__spoken = (window.__spoken||[]); window.__spoken.push(t); },
  recognition: class { constructor(){ window.__rec = this; } start(){ this.onstart && this.onstart(); } stop(){ this.onend && this.onend(); } }
}`);
await evalJs(`window.fcV08.open('call')`);
await waitFor(`document.body.innerText.includes('Voz Teste PT') || document.body.innerText.includes('Call')`, "call pré-ligação");
await shot("103-call.png");
const callStart = await api("/api/v08/call/start", { voice: "Voz Teste PT" });
check("call começou", !!callStart.id);
const turn = await api("/api/v08/call/turn", { id: callStart.id, text: "adiciona na memória: teste da call v0.8" });
check("call registrou na memória", (turn.memoryAdded?.length || 0) > 0, JSON.stringify(turn).slice(0, 200));
const end = await api("/api/v08/call/end", { id: callStart.id });
check("call encerrou com resumo", typeof end.summary === "string" && end.summary.length > 0);

// mobile sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await evalJs(`window.fcV08.open('store')`);
await sleep(700);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 392`));
await shot("104-loja-mobile.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 300));
console.log(`\nv0.8 UI: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
