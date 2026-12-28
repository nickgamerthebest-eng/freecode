// Auditoria v1.7.2 — GUI inicial (v1.7.1) + Fábrica/ffmpeg: tela abre,
// sem caixa de erro gigante, zero erros JS.
// Uso: node tests/audit-v172.mjs <url> [pasta-prints]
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
  try {
    const r = await fetch(request.url, { method: request.method || "GET",
      headers: { "Content-Type": "application/json" }, body: request.postData || undefined });
    return fulfill(r.status, r.headers.get("content-type") || "application/octet-stream",
      Buffer.from(await r.arrayBuffer()));
  } catch (e) { return fulfill(502, "text/plain", String(e)); }
}
const profile = fileURLToPath(new URL("../../.fc-v172-chrome-audit", import.meta.url));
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
function send(method, params = {}) {
  return new Promise((resolve) => { const mid = ++id; pending.set(mid, resolve); sendRaw(mid, method, params); });
}
const targets = await send("Target.getTargets");
const page = targets.result.targetInfos.find((t) => t.type === "page");
const att = await send("Target.attachToTarget", { targetId: page.targetId, flatten: true });
sessionId = att.result.sessionId;
await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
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
  let diag = "";
  try { diag = await evalJs(`document.body ? document.body.innerText.slice(0,600) : "sem body"`); } catch (e) { diag = String(e); }
  throw new Error("timeout: " + label + " | erros JS: " + jsErrors.slice(0,3).join(" | ") + " | tela: " + diag);
}
async function shot(name) {
  if (!SHOTS) return;
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
async function setSize(w, h) {
  await send("Emulation.setDeviceMetricsOverride",
    { width: w, height: h, deviceScaleFactor: 1, mobile: w < 600 });
  await sleep(450);
}
await send("Page.enable"); await send("Runtime.enable"); await send("Log.enable");
await setSize(1366, 768);
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
  await sleep(1500);
  if (await evalJs(`!!document.querySelector('[data-setup-skip]')`))
    await evalJs(`document.querySelector('[data-setup-skip]').click()`);
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app");
await sleep(2500); // hero buttons v13-v16 + v171 organizador

const probe = `(() => {
  const r = (el) => { if (!el) return null; const b = el.getBoundingClientRect();
    return {x:b.x,y:b.y,w:b.width,h:b.height,right:b.right,bottom:b.bottom,
      visible: b.width>0 && b.height>0 && getComputedStyle(el).display!=='none'}; };
  const heroBtns = [...document.querySelectorAll('#hero button')].filter(b=>b.offsetParent);
  return {
    hero: r(document.getElementById('hero')),
    logo: r(document.querySelector('#hero .logo-full')),
    heroBtns: heroBtns.map(b=>({id:b.id,text:b.textContent.trim().slice(0,60),...r(b)})),
    actions: r(document.querySelector('.hero-actions')),
    fab: r(document.querySelector('.v08-mic-fab')),
    send: r(document.getElementById('send-btn')),
    mic: r(document.getElementById('mic-btn')),
    composer: r(document.getElementById('composer')),
    bar: r(document.querySelector('.composer-bar')),
    barScrollW: document.querySelector('.composer-bar')?.scrollWidth,
    barClientW: document.querySelector('.composer-bar')?.clientWidth,
    footer: r(document.getElementById('footer-row')),
    footerScrollW: document.getElementById('footer-row')?.scrollWidth,
    footerClientW: document.getElementById('footer-row')?.clientWidth,
    sidebar: r(document.getElementById('sidebar')),
    sideHead: r(document.querySelector('.side-head')),
    docOverflow: document.documentElement.scrollWidth > innerWidth + 1,
    version: document.getElementById('hero-version')?.textContent || "",
  };
})()`;
const overlap = (a, b) => a && b && a.visible && b.visible &&
  a.x < b.right && b.x < a.right && a.y < b.bottom && b.y < a.bottom;

for (const [w, h, tag] of [[1366, 768, "1366"], [1920, 1080, "1920"], [390, 844, "390"]]) {
  await setSize(w, h);
  const p = await evalJs(probe);
  await shot(`v171-inicial-${tag}.png`);
  console.log(`\n— ${tag}px —`, JSON.stringify(p.heroBtns.map(b=>[b.id,Math.round(b.x),Math.round(b.y),Math.round(b.w)])));
  check(`${tag}: sem overflow horizontal`, !p.docOverflow);
  check(`${tag}: logo tamanho certo (<=260px)`, p.logo && p.logo.w <= 262, p.logo?.w);
  check(`${tag}: botões do hero em grade (.hero-actions)`, !!p.actions && p.actions.visible);
  if (p.heroBtns.length >= 2) {
    const widths = p.heroBtns.map(b => b.w);
    check(`${tag}: botões do hero mesma largura`, Math.max(...widths) - Math.min(...widths) <= 2, widths.join(","));
    const lefts = [...new Set(p.heroBtns.map(b => Math.round(b.x)))];
    check(`${tag}: botões alinhados em colunas`, lefts.length <= 2, lefts.join(","));
  }
  check(`${tag}: novidades da versão atual (v1.7)`,
    p.heroBtns.some(b => /v1\.7/.test(b.text)) && !p.heroBtns.some(b => /v1\.6/.test(b.text)),
    p.heroBtns.map(b=>b.text).join(" | "));
  check(`${tag}: microfone flutuante não sobrepõe enviar`, !overlap(p.fab, p.send),
    JSON.stringify({fab:p.fab, send:p.send}));
  check(`${tag}: microfone flutuante pequeno ou ausente`, !p.fab || !p.fab.visible || p.fab.w <= 46, p.fab?.w);
  check(`${tag}: barra do composer sem corte`, p.barScrollW <= p.barClientW + 1,
    `${p.barScrollW} > ${p.barClientW}`);
  check(`${tag}: rodapé sem corte`, p.footerScrollW <= p.footerClientW + 1,
    `${p.footerScrollW} > ${p.footerClientW}`);
  if (w > 820) check(`${tag}: topo da sidebar visível`, p.sideHead && p.sideHead.y >= -1 && p.sideHead.visible, p.sideHead?.y);
  // preto e branco no hero/composer
  const colorido = await evalJs(`(() => {
    const els = [...document.querySelectorAll('#hero, #hero *, #composer, #composer *')];
    const bad = [];
    for (const el of els) { const c = getComputedStyle(el).color;
      const m = c.match(/rgba?\\((\\d+),\\s*(\\d+),\\s*(\\d+)/);
      if (m && !(m[1]===m[2] && m[2]===m[3])) bad.push(el.id||el.className+':'+c); }
    return bad.slice(0,5); })()`);
  check(`${tag}: hero/composer preto e branco`, colorido.length === 0, colorido.join(";"));
}
// clicar num botão do hero abre a tela (Fábrica) e fecha
await setSize(1366, 768);
await evalJs(`document.getElementById('hero-fabrica-btn')?.click()`);
await sleep(900);
check("botão Fábrica do hero abre a tela", await evalJs(
  `!!document.querySelector('[class*=v15-root], #v15-root') && document.body.textContent.includes('Fábrica')`));
await sleep(1200);
check("Fábrica: modos carregaram", await evalJs(
  `document.body.textContent.includes('Historinha') || document.body.textContent.includes('Criar Short')`));
check("Fábrica: sem erro gigante de ffmpeg na tela", await evalJs(
  `!document.body.textContent.includes('drawtext=') && !document.body.textContent.includes('h0.78')`));
await shot("v172-fabrica.png");
await evalJs(`document.querySelectorAll('.v15-close').forEach(b=>b.offsetParent&&b.click())`);
await sleep(400);
// digitar mostra enviar e não quebra layout
await evalJs(`(() => { const i=document.getElementById('input'); i.focus();
  i.value='faz um jogo de moedas'; i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(400);
const p2 = await evalJs(probe);
check("digitando: microfone não sobrepõe enviar", !overlap(p2.fab, p2.send));
await shot("v171-inicial-digitando.png");
check("zero erros JS", jsErrors.length === 0, jsErrors.slice(0, 3).join(" | "));
console.log(`\n${passed} passaram, ${failed} falharam`);
if (bugs.length) console.log(bugs.join("\n"));
chromeProc.kill();
process.exit(failed ? 1 : 0);
