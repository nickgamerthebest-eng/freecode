// Teste v0.4.1 (visual): rodapé em uma linha, Configurações → Informações,
// ícones/chevrons do composer, selos com destaque, animação de clique no fundo.
// Uso: node tests/uitest-v041.mjs <url> <screenshots> <mockmcp> <projeto>
import { writeFileSync, mkdirSync } from "node:fs";

const URL_APP = process.argv[2];
const SHOTS = process.argv[3] || "preview";
const PROJ = process.argv[5] || "";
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
let id = 0;
const pending = new Map();
const jsErrors = [];
ws.addEventListener("message", (ev) => {
  const msg = JSON.parse(ev.data);
  if (msg.id && pending.has(msg.id)) { pending.get(msg.id)(msg); pending.delete(msg.id); }
  if (msg.method === "Runtime.exceptionThrown") jsErrors.push(msg.params.exceptionDetails.text);
  if (msg.method === "Page.javascriptDialogOpening") send("Page.handleJavaScriptDialog", { accept: true });
});
function send(method, params = {}) {
  return new Promise((resolve) => {
    const mid = ++id;
    pending.set(mid, resolve);
    ws.send(JSON.stringify({ id: mid, method, params }));
  });
}
async function evalJs(expr) {
  const res = await send("Runtime.evaluate", { expression: expr, awaitPromise: true, returnByValue: true });
  if (res.result?.exceptionDetails) throw new Error(JSON.stringify(res.result.exceptionDetails).slice(0, 500));
  return res.result?.result?.value;
}
async function waitFor(expr, label, timeout = 20000) {
  const start = Date.now();
  while (Date.now() - start < timeout) {
    try { if (await evalJs(`!!(${expr})`)) return true; } catch {}
    await sleep(150);
  }
  throw new Error("timeout: " + label);
}
async function shot(name, clip) {
  const params = { format: "png" };
  if (clip) params.clip = { ...clip, scale: 1 };
  const res = await send("Page.captureScreenshot", params);
  writeFileSync(`${SHOTS}/${name}`, Buffer.from(res.result.data, "base64"));
}
const typeInput = async (text) => {
  await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value=${JSON.stringify(text)};i.setSelectionRange(i.value.length,i.value.length);i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
};
const key = async (k) => {
  await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:${JSON.stringify(k)},bubbles:true,cancelable:true}))`);
};
const sendChat = async (text) => { await typeInput(text); await sleep(250); await key("Enter"); };
const rect = (sel) => evalJs(`(()=>{const r=document.querySelector(${JSON.stringify(sel)}).getBoundingClientRect();return{x:r.x,y:r.y,width:r.width,height:r.height,right:r.right,bottom:r.bottom,top:r.top,left:r.left}})()`);
const pointerDown = (sel, x, y) => evalJs(`(()=>{const el=document.querySelector(${JSON.stringify(sel)});el.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true,button:0,clientX:${x},clientY:${y}}))})()`);

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 850, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.1", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.1')`));

// regras do projeto pra ter selo no rodapé
if (PROJ) writeFileSync(`${PROJ}/FREECODE.md`, "# Regras\nSempre chame o usuario de capitao.\n");
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app2");
await waitFor(`document.getElementById('footer-badges').innerText.includes('FREECODE.md')`, "selo regras");

// 1. Rodapé em uma linha só, sem os elementos espalhados
check("rodapé sem usuário/caminho/dicas espalhados", await evalJs(
  `!document.getElementById('footer-user') && !document.getElementById('footer-path') && !document.getElementById('footer-hints')`));
const foot = await rect("#footer-row");
check("rodapé é uma linha só (altura <= 30px)", foot.height <= 30, JSON.stringify(foot));
check("selos e botão de informações na mesma linha", await evalJs(`(()=>{
  const b=document.getElementById('footer-badges').getBoundingClientRect();
  const i=document.getElementById('footer-info-btn').getBoundingClientRect();
  return Math.abs((b.top+b.height/2)-(i.top+i.height/2))<8 && i.right<=document.getElementById('footer-row').getBoundingClientRect().right+1})()`));
check("uso resumido e discreto no rodapé", await evalJs(
  `/tok · grátis \\d+\\/100/.test(document.getElementById('footer-badges').innerText)`));
check("sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth<=window.innerWidth+1`));
await shot("40-tela-principal-v041.png");
const comp = await rect("#composer-wrap");
await shot("41-composer-v041.png", { x: Math.max(0, comp.x - 6), y: Math.max(0, comp.y - 6), width: comp.width + 12, height: comp.height + 40 });

// 2. Chevrons dentro dos campos (chips + selects)
check("chevrons dos chips dentro do campo, com respiro", await evalJs(`(()=>{
  return [...document.querySelectorAll('.composer-bar .chip .chev')].every(c=>{
    const chip=c.closest('.chip').getBoundingClientRect(), r=c.getBoundingClientRect();
    return r.right<=chip.right-5 && r.left>=chip.left+10})})()`));
await evalJs(`document.getElementById('settings-btn').click()`);
await waitFor(`!document.getElementById('settings').classList.contains('hidden')`, "settings");
await evalJs(`document.querySelector('#settings-nav button[data-section="api"]').click()`);
check("select com chevron próprio e respiro à direita", await evalJs(`(()=>{
  const s=document.getElementById('settings-provider'), cs=getComputedStyle(s);
  return cs.appearance==='none' && parseFloat(cs.paddingRight)>=34 && cs.backgroundImage.includes('svg')})()`));

// 3. Configurações → Informações com tudo que saiu do rodapé
await evalJs(`document.querySelector('#settings-nav button[data-section="info"]').click()`);
await waitFor(`document.getElementById('info-box').innerText.includes('Pasta do projeto')`, "info");
const infoText = await evalJs(`document.getElementById('info-box').innerText`);
check("Informações: pasta, uso, atalhos, skill, regras, modo, esforço",
  ["Pasta do projeto", "Uso", "Atalhos", "/ comandos", "@ arquivos", "Skill ativa", "Regras do projeto", "FREECODE.md", "Modo", "Esforço", "Sempre permitir"].every((s) => infoText.includes(s)),
  infoText.slice(0, 300));
await sleep(600);
await shot("42-config-informacoes.png");
await evalJs(`document.getElementById('settings-close').click()`);
await sleep(300);
// botão (i) do rodapé abre direto em Informações
await evalJs(`document.getElementById('footer-info-btn').click()`);
await waitFor(`!document.querySelector('[data-panel="info"]').classList.contains('hidden')`, "info via rodapé");
check("botão de informações do rodapé abre a seção", true);
await evalJs(`document.getElementById('settings-close').click()`);
await sleep(300);

// 4. Selos importantes com fonte/cor de destaque
await sendChat("/skill testes");
await waitFor(`document.querySelector('.footer-badge.skill')`, "selo skill");
check("selo de skill com fonte mono e destaque", await evalJs(`(()=>{
  const b=document.querySelector('.footer-badge.skill'), cs=getComputedStyle(b);
  return b.innerText.includes('skill: testes') && /monospace|Consolas/.test(cs.fontFamily) && Number(cs.fontWeight)>=700})()`));
check("selo de regras com fonte mono", await evalJs(
  `/monospace|Consolas/.test(getComputedStyle(document.querySelector('.footer-badge.rules')).fontFamily)`));
await shot("43-selo-skill.png", { x: Math.max(0, comp.x - 6), y: Math.max(0, comp.y - 6), width: comp.width + 12, height: comp.height + 40 });
await sendChat("/plan");
await waitFor(`document.querySelector('.footer-badge.plan')`, "selo plan");
check("selo Plan + chip Plan destacado", await evalJs(
  `!!document.querySelector('.footer-badge.plan') && document.getElementById('mode-btn').classList.contains('plan-active')`));
await sendChat("/build");
await sleep(400);
check("voltar pro Build tira o selo Plan", await evalJs(`!document.querySelector('.footer-badge.plan')`));

// Sempre permitir: selo no topo com destaque
await evalJs(`document.getElementById('settings-btn').click()`);
await sleep(300);
await evalJs(`document.querySelector('#settings-nav button[data-section="danger"]').click()`);
await evalJs(`(()=>{document.getElementById('always-confirm-input').value='PERMITIR';document.getElementById('always-enable-btn').click()})()`);
await waitFor(`!document.getElementById('always-badge').classList.contains('hidden')`, "selo sempre permitir");
check("selo Sempre permitir mono/maiúsculas", await evalJs(`(()=>{
  const cs=getComputedStyle(document.getElementById('always-badge'));
  return /monospace|Consolas/.test(cs.fontFamily) && cs.textTransform==='uppercase'})()`));
await evalJs(`document.getElementById('always-disable-btn').click()`);
await sleep(300);
await evalJs(`document.getElementById('settings-close').click()`);
await sleep(300);

// 5. Animação ao clicar no fundo, no ponto clicado; botão não dispara
const hero = await rect("#stage");
const cx = Math.round(hero.x + hero.width / 2), cy = Math.round(hero.y + 120);
await pointerDown("#stage", cx, cy);
await sleep(120);
check("clique no fundo dispara animação no ponto certo", await evalJs(`(()=>{
  const r=document.querySelector('.click-ripple');
  return !!r && r.style.left==='${cx}px' && r.style.top==='${cy}px' && !!r.querySelector('.ring')})()`));
await shot("44-clique-fundo.png");
await sleep(800);
check("animação some sozinha", await evalJs(`!document.querySelector('.click-ripple')`));
await pointerDown("#settings-btn", 1200, 40);
await sleep(150);
check("clique em botão não dispara a animação", await evalJs(`!document.querySelector('.click-ripple')`));
await pointerDown("#composer", cx, 700);
await sleep(150);
check("clique no composer não dispara a animação", await evalJs(`!document.querySelector('.click-ripple')`));
// animações desligadas não animam
await evalJs(`document.getElementById('settings-btn').click()`);
await sleep(300);
await evalJs(`document.querySelector('#settings-nav button[data-section="appearance"]').click()`);
await evalJs(`(()=>{const c=document.getElementById('settings-animations');c.checked=false;c.dispatchEvent(new Event('change',{bubbles:true}))})()`);
await evalJs(`document.getElementById('settings-close').click()`);
await sleep(300);
await pointerDown("#stage", cx, cy);
await sleep(150);
check("animações desligadas: clique no fundo não anima", await evalJs(`!document.querySelector('.click-ripple')`));
// religa (salvando de verdade)
await evalJs(`document.getElementById('settings-btn').click()`);
await sleep(300);
await evalJs(`document.querySelector('#settings-nav button[data-section="appearance"]').click()`);
await evalJs(`(()=>{const c=document.getElementById('settings-animations');c.checked=true;c.dispatchEvent(new Event('change',{bubbles:true}))})()`);
await evalJs(`document.getElementById('settings-save').click()`);
await sleep(900);

// 6. Janela estreita: rodapé continua uma linha, sem overflow
await send("Emulation.setDeviceMetricsOverride", { width: 430, height: 800, deviceScaleFactor: 1, mobile: true });
await sleep(500);
const footN = await rect("#footer-row");
check("janela estreita: rodapé em uma linha, sem overflow",
  footN.height <= 30 && await evalJs(`document.documentElement.scrollWidth<=window.innerWidth+1`),
  JSON.stringify(footN));
check("janela estreita: selo de skill continua visível", await evalJs(`(()=>{
  const b=document.querySelector('.footer-badge.skill'); if(!b) return false;
  const r=b.getBoundingClientRect(); return r.width>40 && r.right<=window.innerWidth+1})()`));
await shot("45-estreita-v041.png");
await send("Emulation.setDeviceMetricsOverride", { width: 1280, height: 850, deviceScaleFactor: 1, mobile: false });

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 300));
console.log(`\nv0.4.1: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
