// Teste v0.9.7: nome do modelo visível, despedida animada da árvore,
// Empresa sem crash clicando em todas as vistas/bonecos, auditoria DOM.
// Uso: node tests/uitest-v097.mjs <url> [pasta-screenshots]
import { writeFileSync, mkdirSync } from "node:fs";
const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "";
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
await waitFor(`!document.getElementById('setup').classList.contains('hidden') || !document.getElementById('app').classList.contains('hidden')`, "setup/app");
if (await evalJs(`!document.getElementById('setup').classList.contains('hidden')`))
  await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 90000);
await sleep(1500);
check("app abriu na v0.9.7", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.7')`));

/* ---- nome do modelo visível e inteiro ---- */
const model0 = await evalJs(`(() => {
  const lbl = document.getElementById('model-label');
  const btn = document.getElementById('model-btn');
  const badge = document.querySelector('.footer-badge.model-badge');
  return { text: lbl.textContent, prov: document.getElementById('model-provider')?.textContent,
    scrollW: lbl.scrollWidth, clientW: lbl.clientWidth,
    overflow: getComputedStyle(lbl).textOverflow,
    title: btn.title, badge: badge?.textContent || '',
    btnVisible: btn.getBoundingClientRect().width > 40 };
})()`);
console.log("  · modelo:", JSON.stringify(model0));
check("nome do modelo aparece inteiro (sem corte)", model0.text.length > 2 && model0.scrollW <= model0.clientW + 1, JSON.stringify(model0));
check("provedor ao lado do modelo", (model0.prov || "").length > 2, model0.prov);
check("rodapé mostra o modelo", model0.badge.includes(model0.text), model0.badge);
await shot("190-modelo-visivel.png");

/* trocar de modelo pelo seletor e conferir o nome */
await evalJs(`document.getElementById('model-btn').click()`);
await sleep(600);
const picker = await evalJs(`(() => {
  const rows = [...document.querySelectorAll('#model-list .model-row')];
  const sections = [...document.querySelectorAll('#model-list .picker-section')].map(e => e.textContent.trim());
  return { rows: rows.length, sections,
    names: rows.slice(0, 25).map(r => r.querySelector('.mname')?.textContent) };
})()`);
console.log("  · seletor:", JSON.stringify(picker));
check("sem chave: só Free-Models no seletor", picker.sections.length >= 1 && picker.sections.every(s => /Free-Models/i.test(s)), JSON.stringify(picker.sections));
check("20 Free-Models listados", picker.rows === 20, picker.rows);
await evalJs(`(() => { const rows=[...document.querySelectorAll('#model-list .model-row')];
  const t = rows.find(r => !r.classList.contains('sel')); if (t) t.click(); })()`);
await sleep(900);
const model1 = await evalJs(`document.getElementById('model-label').textContent`);
check("trocou de modelo e o nome atualizou", model1 && model1 !== model0.text, model0.text + " -> " + model1);
console.log("  · modelo após troca:", model1);

/* ---- árvore: despedida animada e volta ---- */
await evalJs(`(() => { const i=document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(1000);
check("árvore visível com caixa vazia", await evalJs(
  `getComputedStyle(document.querySelector('#composer .fc-tree')).opacity === '1'`));
await evalJs(`(() => { const i=document.getElementById('input'); i.focus();
  i.value='oi'; i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(350); // meio da despedida
const leaving = await evalJs(`(() => { const t=document.querySelector('#composer .fc-tree');
  return { cls: t.className, anim: getComputedStyle(t).animationName,
    bird: getComputedStyle(t.querySelector('.fc-bird')).animationName,
    opacity: getComputedStyle(t).opacity }; })()`);
console.log("  · árvore saindo:", JSON.stringify(leaving));
check("despedida animada (fcTreeLeave)", leaving.anim === "fcTreeLeave", JSON.stringify(leaving));
check("passarinho voa embora", leaving.bird === "fcBirdFly", leaving.bird);
check("não some de repente (ainda visível no meio)", Number(leaving.opacity) > 0, leaving.opacity);
await shot("191-arvore-saindo.png");
await sleep(900);
check("árvore sumiu depois da despedida", await evalJs(
  `document.querySelector('#composer .fc-tree').classList.contains('fc-tree-hide')`));
await evalJs(`(() => { const i=document.getElementById('input'); i.value='';
  i.dispatchEvent(new Event('input',{bubbles:true})); })()`);
await sleep(350);
const returning = await evalJs(`(() => { const t=document.querySelector('#composer .fc-tree');
  return { anim: getComputedStyle(t).animationName, opacity: getComputedStyle(t).opacity }; })()`);
check("volta crescendo animada (fcTreeReturn)", returning.anim === "fcTreeReturn", JSON.stringify(returning));
await shot("192-arvore-voltando.png");
await sleep(900);

/* ---- Empresa: clicar em TODAS as vistas, bonecos e agentes ---- */
await evalJs(`document.getElementById('side-empresa').click()`);
await sleep(3500);
const emp0 = await evalJs(`window.fcEmpresa3D ? window.fcEmpresa3D.state() : null`);
console.log("  · empresa:", JSON.stringify(emp0).slice(0, 500));
check("Empresa abriu (3D ou fallback)", !!emp0 && emp0.ready);
const views = await evalJs(`[...document.querySelectorAll('.empresa-view-btn')].map(b => b.dataset.view)`);
console.log("  · vistas:", JSON.stringify(views));
for (const v of views) {
  await evalJs(`document.querySelector('.empresa-view-btn[data-view="${v}"]')?.click()`);
  await sleep(700);
  const alive = await evalJs(`!document.getElementById('empresa').classList.contains('hidden') &&
    !!document.getElementById('empresa-canvas-wrap')`);
  check("vista " + v + " sem crash", alive && jsErrors.length === 0, jsErrors.join(" | "));
}
await shot("193-empresa-vistas.png");
/* bonecos (etiquetas) e agentes do painel, em sequência, 2 voltas */
for (let round = 0; round < 2; round++) {
  const nLabels = await evalJs(`document.querySelectorAll('.empresa-label').length`);
  for (let i = 0; i < nLabels; i++) {
    await evalJs(`document.querySelectorAll('.empresa-label')[${i}]?.click()`);
    await sleep(350);
  }
  const nRows = await evalJs(`document.querySelectorAll('#empresa-agents .team-agent-row').length`);
  for (let i = 0; i < nRows; i++) {
    await evalJs(`document.querySelectorAll('#empresa-agents .team-agent-row')[${i}]?.click()`);
    await sleep(350);
  }
  check("volta " + (round + 1) + ": bonecos+agentes clicados sem crash",
    jsErrors.length === 0, jsErrors.join(" | "));
}
/* tema claro/escuro com Empresa aberta */
await evalJs(`document.documentElement.classList.add('theme-light')`);
await sleep(800);
for (const v of views) {
  await evalJs(`document.querySelector('.empresa-view-btn[data-view="${v}"]')?.click()`);
  await sleep(400);
}
check("tema claro: vistas sem crash", jsErrors.length === 0, jsErrors.join(" | "));
await shot("194-empresa-claro.png");
await evalJs(`document.documentElement.classList.remove('theme-light')`);
await sleep(600);
/* voltar pro chat e reabrir Empresa */
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(600);
check("voltou pro chat", await evalJs(`!document.getElementById('stage').classList.contains('hidden')`));
await evalJs(`document.getElementById('side-empresa').click()`);
await sleep(1500);
check("reabriu Empresa sem crash", jsErrors.length === 0, jsErrors.join(" | "));
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(500);

/* ---- auditoria DOM rápida ---- */
const audit = await evalJs(`(() => {
  const txt = document.body.innerText;
  const has = (re) => re.test(txt);
  return {
    sidebar: [...document.querySelectorAll('#sidebar .side-btn, #sidebar button')].map(b => b.textContent.trim()).filter(Boolean),
    plan: !!document.getElementById('mode-btn'),
    effort: document.getElementById('effort-label')?.textContent,
    tree: !!document.querySelector('#composer .fc-tree'),
    model: document.getElementById('model-label')?.textContent,
  };
})()`);
console.log("  · auditoria:", JSON.stringify(audit).slice(0, 800));
check("sidebar tem Empresa/Projetos/IDE/Canvas/Memória/Tarefas/Navegador",
  ["Empresa","Projetos","IDE","Canvas","Memória","Tarefas","Navegador"].every(x =>
    audit.sidebar.some(s => s.includes(x))), JSON.stringify(audit.sidebar));
check("esforço visível no composer", !!audit.effort, audit.effort);

/* mobile: modelo inteiro + sem overflow + Empresa */
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 2, mobile: true });
await sleep(800);
const mob = await evalJs(`(() => { const lbl=document.getElementById('model-label');
  return { text: lbl.textContent, scrollW: lbl.scrollWidth, clientW: lbl.clientWidth,
    overflow: document.documentElement.scrollWidth <= innerWidth + 1 }; })()`);
console.log("  · mobile:", JSON.stringify(mob));
check("mobile sem overflow", mob.overflow);
check("mobile: nome do modelo inteiro", mob.scrollW <= mob.clientW + 1, JSON.stringify(mob));
await shot("195-mobile-modelo.png");
await evalJs(`window.openEmpresa("")`);
await sleep(2000);
for (const v of views) {
  await evalJs(`document.querySelector('.empresa-view-btn[data-view="${v}"]')?.click()`);
  await sleep(400);
}
check("mobile: Empresa vistas sem crash", jsErrors.length === 0, jsErrors.join(" | "));
await shot("196-empresa-mobile.png");

check("zero erros JS na rodada toda", jsErrors.length === 0, jsErrors.join(" | "));
console.log(`\nv0.9.7: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
