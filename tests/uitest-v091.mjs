// Teste v0.9.1-beta (adaptado na v0.9.3): interface só branco, preto
// e tons de cinza FORA da Empresa — o prédio e o entorno têm cor
// normal desde a v0.9.3, então a subárvore #empresa fica fora da
// varredura. Varre as cores COMPUTADAS (color/background/bordas/fill/
// stroke/gradientes/sombras) das telas principais nos dois modos e
// comprova R=G=B em tudo; temas embutidos/migração/personalizado/
// importado; diff com +/− e padrão; status com ícone/texto/padrão;
// mobile sem overflow; zero erros de JS.
// Preview do site do usuário (iframe) e imagens do usuário não são
// varridos por dentro — só a moldura da interface.
// Uso: node tests/uitest-v091.mjs <url> [screenshots]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
if (SHOTS) mkdirSync(SHOTS, { recursive: true });
let passed = 0, failed = 0;
function check(name, ok, extra = "") {
  if (ok) { passed++; console.log("  ✅", name); }
  else { failed++; console.log("  ❌", name, String(extra).slice(0, 500)); }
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
  // Chromium desta VM bloqueia página -> rede local; busca pelo Node.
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
  if (msg.method === "Runtime.exceptionThrown") jsErrors.push(msg.params.exceptionDetails.text + " " + (msg.params.exceptionDetails.exception?.description || ""));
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
  if (!SHOTS) return;
  const res = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
const api = (path, body) => evalJs(`fetch(${JSON.stringify(path)}, ${body ? `{method:"POST",headers:{"Content-Type":"application/json"},body:${JSON.stringify(JSON.stringify(body))}}` : `{}`}).then(r=>r.json())`);

/* varredura: toda cor computada da tela precisa ter R=G=B */
const SCAN = `(() => {
  const props = ["color","backgroundColor","borderTopColor","borderRightColor","borderBottomColor",
    "borderLeftColor","outlineColor","fill","stroke","caretColor","textDecorationColor","columnRuleColor"];
  const offenders = []; let checked = 0, elements = 0;
  const parse = (v) => {
    const out = [];
    const re = /rgba?\\(([^)]+)\\)/g; let m;
    while ((m = re.exec(String(v || "")))) {
      const n = m[1].split(/[,/\\s]+/).filter(Boolean).map(Number);
      if (n.length >= 3) out.push(n);
    }
    return out;
  };
  const scanStyle = (cs, el, pseudo) => {
    for (const p of props) {
      for (const [r, g, b] of parse(cs[p])) {
        checked++;
        if (!(r === g && g === b) && offenders.length < 12)
          offenders.push(el.tagName + "." + String(el.className || "").slice(0, 40) + pseudo + " " + p + "=" + cs[p]);
      }
    }
    for (const p of ["backgroundImage", "boxShadow"]) {
      for (const [r, g, b] of parse(cs[p])) {
        checked++;
        if (!(r === g && g === b) && offenders.length < 12)
          offenders.push(el.tagName + "." + String(el.className || "").slice(0, 40) + pseudo + " " + p + "=" + String(cs[p]).slice(0, 90));
      }
    }
  };
  for (const el of document.querySelectorAll("body *")) {
    if (el.closest("#empresa")) continue; // v0.9.3: Empresa colorida
    elements++;
    scanStyle(getComputedStyle(el), el, "");
    for (const pseudo of ["::before", "::after"]) {
      const cs = getComputedStyle(el, pseudo);
      if (cs.content && cs.content !== "none" && cs.content !== "normal") scanStyle(cs, el, pseudo);
    }
  }
  const root = getComputedStyle(document.documentElement);
  const vars = {};
  for (const v of ["--bg","--panel","--panel2","--border","--border2","--text","--muted","--faint","--accent","--on-accent","--danger","--ok","--warn"])
    vars[v] = root.getPropertyValue(v).trim();
  return { elements, checked, offenders, vars };
})()`;
async function scanScreen(label) {
  await sleep(450);
  const r = await evalJs(SCAN);
  console.log(`  · varredura ${label}: ${r.elements} elementos, ${r.checked} cores computadas, ${r.offenders.length} fora do cinza`);
  check(`só cinza (R=G=B) em ${label}`, r.offenders.length === 0, r.offenders.join(" | "));
  return r;
}
const isGray = (v) => {
  const m = String(v || "").trim().toLowerCase().match(/^#([0-9a-f]{6})$/);
  return !!m && m[1].slice(0, 2) === m[1].slice(2, 4) && m[1].slice(2, 4) === m[1].slice(4, 6);
};

await send("Page.enable"); await send("Runtime.enable");
await send("Fetch.enable", { patterns: [{ urlPattern: "*" }] });
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`location.href.startsWith("http") && document.readyState !== "loading"`, "origem");
/* migração local: tema colorido salvo (Oceano) vira Branco e Preto */
await evalJs(`localStorage.clear(); localStorage.setItem("fc-v08-theme", JSON.stringify({
  id: "oceano", name: "Oceano", mode: "dark",
  colors: { bg: "#071521", panel: "#0c2233", accent: "#38bdf8", danger: "#ff0000", success: "#00ff00" } }))`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`)) {
  await evalJs(`document.getElementById('setup-finish').click()`);
}
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
await waitFor(`window.fcV08 && window.fcV08.activeTheme`, "tema aplicado");
check("app abriu na v0.9.3", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.3')`));
check("tema local colorido (oceano) migrou pra Branco e Preto",
  await evalJs(`window.fcV08.activeTheme.id === "branco-preto" && window.fcV08.activeTheme.name === "Branco e Preto"`),
  await evalJs(`JSON.stringify(window.fcV08.activeTheme)`));
check("localStorage regravado já em cinza",
  await evalJs(`(() => { const t = JSON.parse(localStorage.getItem("fc-v08-theme"));
    return t.id === "branco-preto" && Object.values(t.colors).every(c => /^#([0-9a-f]{2})\\1\\1$/.test(c)); })()`));

/* backend: só dois temas, importado/personalizado/legado convertem */
const state = await api("/api/v08/state");
check("backend: só Branco e Preto + Branco e Preto Claro",
  state.themes?.length === 2 && state.themes[0].name === "Branco e Preto" && state.themes[1].name === "Branco e Preto Claro",
  JSON.stringify(state.themes?.map((t) => t.name)));
check("backend: todas as cores dos embutidos são cinza",
  state.themes.every((t) => Object.values(t.colors).every(isGray)));
const imported = await api("/api/v08/theme/import", { theme: { name: "Sol colorido", mode: "dark",
  colors: { bg: "#1a0f14", panel: "#28141d", panel2: "#381c29", border: "#4d2839",
    text: "#fdf0f3", muted: "#c4a3ae", accent: "#fb7185", onAccent: "#2b0a12", danger: "#ff0000", success: "#00ff00" } } });
check("importado colorido vira cinza no backend",
  imported.ok === true && Object.values(imported.theme.colors).every(isGray) &&
  imported.theme.colors.danger === "#ffffff" && imported.theme.colors.success === "#d9d9d9",
  JSON.stringify(imported.theme?.colors));
const legacy = await api("/api/v08/theme", { id: "floresta" });
check("escolher tema legado (floresta) aplica o monocromático escuro",
  legacy.ok === true && legacy.theme.id === "branco-preto", JSON.stringify(legacy.theme?.id));
await api("/api/v08/theme", { id: "branco-preto" });
await evalJs(`window.fcV08.applyTheme({ id: "branco-preto", name: "Branco e Preto", mode: "dark", colors: {} })`);

/* normalizeTheme JS: qualquer formato vira cinza, status do sistema */
check("normalizeTheme JS converte hex/rgb/hsl pra cinza",
  await evalJs(`(() => { const t = window.fcV08.normalizeTheme({ name: "x", mode: "light", colors: {
      bg: "#eef6fd", panel: "rgb(255, 253, 248)", panel2: "hsl(210, 80%, 90%)", border: "#bcd8f0",
      text: "#10222f", muted: "#55707f", accent: "#0284c7", onAccent: "#ffffff",
      danger: "#ff0000", success: "#00ff00", warn: "#ffaa00" } });
    return Object.values(t.colors).every(c => /^#([0-9a-f]{2})\\1\\1$/.test(c)) &&
      t.colors.danger === "#000000" && t.colors.success === "#262626" && t.colors.warn === "#595959"; })()`));

/* ---- modo escuro: varredura das telas principais ---- */
await scanScreen("principal (escuro)");
await evalJs(`window.fcV08.open('themes')`);
await waitFor(`document.body.innerText.includes('Branco e Preto Claro')`, "temas");
check("tela de temas avisa que é só tons de cinza",
  await evalJs(`document.body.innerText.includes("Só tons de cinza")`));
check("grade de temas sem temas coloridos antigos",
  await evalJs(`!/(Oceano|Floresta|Pôr do Sol|Roxo Neon|Areia Clara|Céu Claro)/.test(document.querySelector('.v08-panel').innerText)`));
/* seletor do editor força cinza ao escolher */
check("seletor de cor do editor força cinza",
  await evalJs(`(() => { const inp = document.querySelector('.v08-color-field input[type=color]');
    inp.value = "#ff0000"; inp.dispatchEvent(new Event("input", { bubbles: true }));
    return /^#([0-9a-f]{2})\\1\\1$/.test(inp.value); })()`));
await evalJs(`document.querySelector('[data-act="undo-preview"]')?.click()`); // desfaz a prévia do teste acima
await sleep(500);
await evalJs(`[...document.querySelectorAll('.v08-theme-card')].find(c=>c.innerText.includes('Branco e Preto') && !c.innerText.includes('Claro'))?.querySelector('button')?.click()`);
await sleep(500);
await scanScreen("temas (escuro)");
await shot("v091-temas-escuro.png");
for (const view of ["store", "call", "pro"]) {
  await evalJs(`window.fcV08.open('${view}')`);
  await sleep(700);
  await scanScreen(`${view} (escuro)`);
}
await evalJs(`window.fcV08.close()`);
for (const view of ["inbox", "connectors", "db", "apps", "account"]) {
  await evalJs(`window.fcV07.open('${view}')`);
  await sleep(800);
  await scanScreen(`v07/${view} (escuro)`);
}
await evalJs(`window.fcV07.close()`);
for (const view of ["projetos", "ide", "assistentes", "equipes", "canvas", "memoria", "tarefas", "navegador"]) {
  await evalJs(`window.FCStudio.open('${view}')`);
  await sleep(800);
  await scanScreen(`studio/${view} (escuro)`);
}
await evalJs(`window.FCStudio.close()`);
await evalJs(`window.openEmpresa("")`);
await sleep(1200);
await scanScreen("fora da empresa, com empresa aberta (escuro)");
check("empresa: etiquetas com nome/status e padrão por agente",
  await evalJs(`document.querySelectorAll('.empresa-label').length >= 4 &&
    [...document.querySelectorAll('.empresa-label')].every(l => l.dataset.pattern !== undefined && l.innerText.trim().length > 0) ||
    document.querySelectorAll('.empresa-fallback-agent').length >= 4`));
await shot("v091-empresa-escuro.png");
await evalJs(`document.getElementById('empresa-toggle').click()`);
await evalJs(`window.fcProjeto2.open()`);
await sleep(900);
await scanScreen("projeto2/montar (escuro)");
check("projeto2: pastas com tom de cinza + padrão + nome",
  await evalJs(`[...document.querySelectorAll('[data-p2-slot-card]')].every(c =>
    c.dataset.p2Pattern !== undefined && /^#([0-9a-f]{2})\\1\\1$/.test(c.style.getPropertyValue('--p2-slot-color').trim()))`));
check("projeto2: seletor da pasta força cinza",
  await evalJs(`(() => { const inp = document.querySelector('input[data-p2-field="color"]');
    inp.value = "#00ccff"; inp.dispatchEvent(new Event("input", { bubbles: true }));
    return /^#([0-9a-f]{2})\\1\\1$/.test(inp.value); })()`));
for (const tab of ["execucao", "integracao"]) {
  await evalJs(`document.querySelector('[data-p2-tab="${tab}"]')?.click()`);
  await sleep(700);
  await scanScreen(`projeto2/${tab} (escuro)`);
}
await evalJs(`window.fcProjeto2.close()`);

/* diff + status + highlight: fixtures com as classes reais */
const fixture = await evalJs(`(() => {
  const box = document.createElement("div"); box.id = "v091-fixture";
  box.innerHTML = \`
    <div class="diff-box">
      <div class="diff-line add">+ linha adicionada</div>
      <div class="diff-line del">− linha removida</div>
      <div class="diff-line ctx">  contexto</div>
    </div>
    <pre class="v07-pre v07-diff"><span class="v07-diff-add">+ add</span>
<span class="v07-diff-del">- del</span></pre>
    <pre class="v08-pre v08-diff"><span class="v08-diff-add">+ add</span>
<span class="v08-diff-del">− del</span></pre>
    <div class="p2-diff">
      <div class="p2-diff-line add"><span class="p2-diff-sign">+</span><span>add</span></div>
      <div class="p2-diff-line del"><span class="p2-diff-sign">-</span><span>del</span></div>
    </div>
    <span class="v08-chip ok">✓ pronto</span><span class="v08-chip warn">! atenção</span><span class="v08-chip bad">✕ erro</span>
    <span class="st-badge ok">pronto</span><span class="st-badge warn">atenção</span><span class="st-badge err">falhou</span>
    <span class="p2-chip ok">+ Novo</span><span class="p2-chip warn">± Alterado</span><span class="p2-chip bad">− Removido</span>
    <code><span class="tok-kw">func</span> <span class="tok-str">"texto"</span> <span class="tok-num">42</span> <span class="tok-com">// nota</span></code>\`;
  document.body.appendChild(box);
  const cs = (sel) => getComputedStyle(box.querySelector(sel));
  const out = {
    diffAddBg: cs(".diff-line.add").backgroundImage, diffDelBg: cs(".diff-line.del").backgroundImage,
    v07DelBg: cs(".v07-diff-del").backgroundImage, v08DelBg: cs(".v08-diff-del").backgroundImage,
    p2DelBg: cs(".p2-diff-line.del").backgroundImage, p2AddBg: cs(".p2-diff-line.add").backgroundImage,
    chipOkBorder: cs(".v08-chip.ok").borderTopStyle, chipWarnBorder: cs(".v08-chip.warn").borderTopStyle,
    chipBadBg: cs(".v08-chip.bad").backgroundImage,
    kwWeight: cs(".tok-kw").fontWeight, comStyle: cs(".tok-com").fontStyle,
    strDeco: cs(".tok-str").textDecorationLine,
  };
  return out;
})()`);
check("diff: removido tem padrão listrado em todas as telas (app/v07/v08/projeto2)",
  [fixture.diffDelBg, fixture.v07DelBg, fixture.v08DelBg, fixture.p2DelBg]
    .every((v) => String(v).includes("repeating-linear-gradient")), JSON.stringify(fixture));
check("diff: adicionado é fundo sólido (sem listra), distinto do removido",
  !String(fixture.diffAddBg).includes("repeating") && !String(fixture.p2AddBg).includes("repeating"));
check("status: ok sólido / aviso tracejado / erro listrado (não é só cor)",
  fixture.chipOkBorder === "solid" && fixture.chipWarnBorder === "dashed" &&
  String(fixture.chipBadBg).includes("repeating-linear-gradient"), JSON.stringify(fixture));
check("highlight: keyword negrito, comentário itálico, string sublinhada",
  Number(fixture.kwWeight) >= 700 && fixture.comStyle === "italic" && String(fixture.strDeco).includes("underline"),
  JSON.stringify(fixture));
await scanScreen("fixtures diff/status/highlight (escuro)");
await evalJs(`document.getElementById("v091-fixture").remove()`);

/* ---- modo claro ---- */
await evalJs(`window.fcV08.open('themes')`);
await waitFor(`document.body.innerText.includes('Branco e Preto Claro')`, "temas claro");
await evalJs(`[...document.querySelectorAll('.v08-theme-card')].find(c=>c.innerText.includes('Branco e Preto Claro'))?.querySelector('button')?.click()`);
await sleep(600);
check("tema claro aplicado", await evalJs(`document.documentElement.classList.contains('theme-light') &&
  window.fcV08.activeTheme.id === "branco-preto-claro"`));
const lightScan = await scanScreen("temas (claro)");
check("variáveis do tema claro são cinza", Object.values(lightScan.vars).every(isGray), JSON.stringify(lightScan.vars));
await shot("v091-temas-claro.png");
await evalJs(`window.fcV08.close()`);
await scanScreen("principal (claro)");
await evalJs(`window.fcV08.open('store')`); await sleep(700);
await scanScreen("loja (claro)");
await evalJs(`window.fcV08.close(); window.FCStudio.open('canvas')`); await sleep(800);
await scanScreen("studio/canvas (claro)");
await evalJs(`window.FCStudio.close(); window.fcProjeto2.open()`); await sleep(900);
await scanScreen("projeto2/montar (claro)");
await evalJs(`window.fcProjeto2.close()`);

/* mobile sem overflow + varredura */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 844, deviceScaleFactor: 2, mobile: true });
await evalJs(`window.fcV08.open('themes')`);
await sleep(700);
check("mobile sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 392`),
  await evalJs(`document.documentElement.scrollWidth`));
await scanScreen("temas (claro, mobile)");
await shot("v091-temas-mobile.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 400));
console.log(`\nv0.9.1 UI: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
