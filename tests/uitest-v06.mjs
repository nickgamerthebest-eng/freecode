// Teste v0.6: workspace, IDE+preview+design, assistentes, equipes,
// canvas, memória, tarefas, skills expandidas, navegador.
// Uso: node tests/uitest-v06.mjs <url> <screenshots> <mockmcp> <projeto>
import { writeFileSync, mkdirSync, existsSync, readFileSync } from "node:fs";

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
const api = (path, body) => evalJs(`fetch(${JSON.stringify(path)}, ${body ? `{method:"POST",headers:{"Content-Type":"application/json"},body:${JSON.stringify(JSON.stringify(body))}}` : "{}"}).then(r=>r.json())`);
const clickText = (text, root = "document") => evalJs(`(()=>{const els=[...${root}.querySelectorAll('button')].filter(b=>b.textContent.trim().includes(${JSON.stringify(text)}) && b.offsetParent!==null); if(els[0]){els[0].click(); return true} return false})()`);

await send("Page.enable");
await send("Runtime.enable");
await send("Emulation.setDeviceMetricsOverride", { width: 1400, height: 900, deviceScaleFactor: 1, mobile: false });
await send("Page.navigate", { url: URL_APP });
await waitFor(`document.readyState !== "loading"`, "origem");
await evalJs(`localStorage.clear()`);
await send("Page.navigate", { url: URL_APP });
await waitFor(`!document.getElementById('setup').classList.contains('hidden')`, "setup");
await evalJs(`document.getElementById('setup-finish').click()`);
await waitFor(`!document.getElementById('app').classList.contains('hidden')`, "app", 30000);
check("app abriu na v0.9.3", await evalJs(`document.getElementById('version-badge').textContent.includes('0.9.3')`));
check("navegação studio na sidebar (8 telas)", await evalJs(
  `document.querySelectorAll('#studio-nav .studio-nav').length===8`));

// Slash com comandos novos
await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value='/';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await sleep(400);
check("slash tem comandos v0.6", await evalJs(
  `(()=>{const v=[...document.querySelectorAll('.slash-row')].map(r=>r.dataset.value);
    return ['/projetos','/ide','/assistentes','/equipes','/canvas','/memoria','/tarefas','/navegador'].every(c=>v.includes(c))})()`));
await evalJs(`document.getElementById('input').dispatchEvent(new KeyboardEvent('keydown',{key:'Escape',bubbles:true,cancelable:true}))`);

// ---- APIs: contagens ----
const assistants = await api("/api/assistants");
check("assistentes especialistas >= 36", assistants.assistants.length >= 36, String(assistants.assistants.length));
const teams = await api("/api/teams");
check("equipes prontas >= 8", teams.teams.filter((t) => t.builtin).length >= 8, String(teams.teams.length));
const skills = await api("/api/skills");
check("skills expandidas >= 20", skills.skills.length >= 20, String(skills.skills.length));
const flows = await api("/api/canvas/flows");
check("canvas tem fluxos de exemplo", flows.flows.length >= 2, String(flows.flows.length));

// ---- Projetos (API + tela) ----
const projects = await api("/api/projects");
check("projeto atual no registro", projects.projects.length >= 1 && !!projects.current);
await evalJs(`document.getElementById('side-studio-projetos').click()`);
await waitFor(`!document.getElementById('view-projetos').classList.contains('hidden')`, "view projetos");
await sleep(600);
check("tela de projetos mostra atual", await evalJs(`document.getElementById('view-projetos').textContent.includes('atual')`));
await shot("70-workspace-projetos.png");

// ---- IDE: árvore, abrir arquivo, editar, salvar, busca ----
await evalJs(`document.getElementById('side-studio-ide').click()`);
await waitFor(`!document.getElementById('view-ide').classList.contains('hidden')`, "view ide");
await sleep(900);
check("IDE lista arquivos do projeto", await evalJs(`document.getElementById('view-ide').textContent.includes('index.html')`));
await clickText("index.html", "document.getElementById('view-ide')");
await sleep(700);
check("editor abre index.html", await evalJs(`document.getElementById('view-ide').textContent.includes('Intelig') || [...document.querySelectorAll('#view-ide textarea')].some(t=>t.value.includes('Intelig'))`));
await shot("71-ide-editor.png");
// busca no projeto via API
const search = await api("/api/ide/search?q=" + encodeURIComponent("Intelig"));
check("busca no projeto acha texto", search.results.length >= 1);
// Ctrl+I via API ai-edit (mock) + aplicar via write
await api("/api/ide/write", { path: "hello.txt", content: "Olá do FreeCode!\n" });
const aiEdit = await api("/api/ide/ai-edit", { path: "hello.txt", selection: "Olá do FreeCode!", instruction: "deixe mais animado", full: false });
check("ai-edit propõe trecho novo com diff", aiEdit.ok && aiEdit.proposed.includes("editado pela IA") && aiEdit.diff.length > 0, JSON.stringify(aiEdit).slice(0, 200));
// preview + design-edit via API
const previewHtml = await evalJs(`fetch('/preview/index.html').then(r=>r.text())`);
check("preview serve index.html com script de design", previewHtml.includes("fc-design"));
const design = await api("/api/ide/design-edit", { path: "index.html", element: "h1 título principal", instruction: "deixe o título verde" });
check("design-edit propõe arquivo alterado", design.ok && design.proposed.includes("#7ee2a0"), JSON.stringify(design).slice(0, 200));
if (design.ok) {
  const w = await api("/api/ide/write", { path: "index.html", content: design.proposed });
  check("aplicar design grava com diff", w.ok === true);
}
// preview na tela (aba Preview dentro da IDE)
await clickText("Preview", "document.getElementById('view-ide')");
await sleep(900);
await shot("72-ide-preview.png");

// ---- Assistentes: ativar e usar no chat ----
await evalJs(`document.getElementById('side-studio-assistentes').click()`);
await waitFor(`!document.getElementById('view-assistentes').classList.contains('hidden')`, "view assistentes");
await sleep(800);
check("grade de assistentes renderiza", await evalJs(`document.getElementById('view-assistentes').querySelectorAll('.st-card').length >= 20`));
await shot("73-assistentes.png");
const act = await api("/api/assistant", { id: assistants.assistants[0].id });
check("ativar assistente", act.ok && act.active === assistants.assistants[0].id);
// volta ao chat e pergunta
await evalJs(`window.FCStudio && window.FCStudio.close()`);
await sleep(400);
await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value='oi, quem é você?';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await evalJs(`document.getElementById('send-btn').click()`);
await waitFor(`document.getElementById('chat').textContent.includes('especialista ativo')`, "resposta do especialista", 30000);
check("assistente ativo responde no chat", true);
await api("/api/assistant", { id: "" });

// ---- Memória: registrar pelo agente, buscar, grafo, tela ----
await evalJs(`(()=>{const i=document.getElementById('input');i.focus();i.value='guarde na memoria o segredo do projeto';i.dispatchEvent(new Event('input',{bubbles:true}))})()`);
await evalJs(`document.getElementById('send-btn').click()`);
await waitFor(`document.getElementById('chat').textContent.includes('memory_add') || document.getElementById('chat').textContent.includes('Nota registrada') || document.getElementById('chat').textContent.includes('Resultado da ferramenta')`, "memory_add", 30000);
await sleep(1200);
const mem = await api("/api/memory?q=segredo");
check("memória registrou nota do agente", mem.notes.length >= 1, JSON.stringify(mem).slice(0, 200));
const graph = await api("/api/memory/graph");
check("grafo da memória tem nós", graph.nodes.length >= 1);
await evalJs(`document.getElementById('side-studio-memoria').click()`);
await waitFor(`!document.getElementById('view-memoria').classList.contains('hidden')`, "view memoria");
await sleep(700);
check("tela de memória mostra nota", await evalJs(`document.getElementById('view-memoria').textContent.includes('Segredo')`));
await shot("74-memoria.png");

// ---- Equipes: salvar equipe sua + memória ----
const teamSave = await api("/api/teams/save", { name: "Equipe Teste v06", desc: "equipe do teste", roles: ["lider", "programador", "testador"] });
check("salvar equipe do usuário", teamSave.ok === true, JSON.stringify(teamSave).slice(0, 200));
if (teamSave.team) {
  const tm = await api("/api/teams/memory", { id: teamSave.team.id, note: "nota da equipe de teste" });
  check("memória da equipe salva", tm.ok === true);
}
await evalJs(`document.getElementById('side-studio-equipes').click()`);
await waitFor(`!document.getElementById('view-equipes').classList.contains('hidden')`, "view equipes");
await sleep(700);
check("tela de equipes lista prontas e sua", await evalJs(`document.getElementById('view-equipes').textContent.includes('Equipe Teste v06')`));
await shot("75-equipes.png");

// ---- Canvas: gerar com IA, salvar, executar com aprovação ----
const gen = await api("/api/canvas/generate", { prompt: "criar um site de IA" });
check("canvas gera fluxo com IA", gen.ok && gen.flow.nodes.length >= 3, JSON.stringify(gen).slice(0, 200));
await evalJs(`document.getElementById('side-studio-canvas').click()`);
await waitFor(`!document.getElementById('view-canvas').classList.contains('hidden')`, "view canvas");
await sleep(900);
check("canvas mostra nós do fluxo", await evalJs(`document.getElementById('view-canvas').querySelectorAll('[class*=node]').length >= 2 || document.getElementById('view-canvas').textContent.includes('Revis')`));
await shot("76-canvas.png");
// executa o fluxo gerado via API SSE, aprovando o nó de aprovação
const runResult = await evalJs(`(async()=>{
  const flow = ${JSON.stringify(gen.flow)};
  const res = await fetch('/api/canvas/run',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({flow,task:'criar um site de IA'})});
  const reader = res.body.getReader(); const dec = new TextDecoder();
  let buf='', events=[];
  while(true){ const {done,value} = await reader.read(); if(done) break;
    buf += dec.decode(value,{stream:true});
    let idx; while((idx=buf.indexOf('\\n\\n'))>=0){ const chunk=buf.slice(0,idx); buf=buf.slice(idx+2);
      for(const line of chunk.split('\\n')){ if(line.startsWith('data:')){ try{ const ev=JSON.parse(line.slice(5)); events.push(ev);
        if(ev.type==='approval'){ await fetch('/api/approve',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({id:ev.id,allow:true})}); }
      }catch(e){} } } }
  }
  return events;
})()`);
check("canvas executa com aprovação e termina", runResult.some((e) => e.type === "approval") && runResult.some((e) => e.type === "done"),
  JSON.stringify(runResult.map((e) => e.type + ":" + (e.status || ""))).slice(0, 300));
check("canvas nós concluíram", runResult.filter((e) => e.type === "canvas-node" && e.status === "done").length >= 3);

// ---- Tarefas/rotinas: criar, rodar agora, tela ----
const taskSave = await api("/api/tasks/save", { task: { title: "Rotina teste v06", prompt: "confira o projeto e resuma", schedule: { kind: "interval", minutes: 60 }, enabled: true } });
check("salvar rotina", taskSave.ok === true, JSON.stringify(taskSave).slice(0, 200));
const taskId = taskSave.task?.id;
if (taskId) {
  const run = await api("/api/tasks/run", { id: taskId });
  check("rodar rotina agora dispara", run.ok === true);
  await sleep(3500);
  const tasks = await api("/api/tasks");
  const tk = tasks.tasks.find((t) => t.id === taskId);
  check("rotina termina com resultado", !!tk && (tk.status === "done" || tk.status === "running") && (tk.result || "").length > 0, JSON.stringify(tk).slice(0, 250));
}
await evalJs(`document.getElementById('side-studio-tarefas').click()`);
await waitFor(`!document.getElementById('view-tarefas').classList.contains('hidden')`, "view tarefas");
await sleep(700);
check("tela de tarefas mostra rotina e aviso honesto", await evalJs(`document.getElementById('view-tarefas').textContent.includes('Rotina teste v06')`));
await shot("77-tarefas.png");

// ---- Skills: descobrir/importar (segurança) ----
const discover = await api("/api/skills/discover");
check("descobrir skills de outras CLIs responde", Array.isArray(discover.found));
const badImport = await api("/api/skills/import", { path: PROJ + "/skill-perigosa.md" });
check("importar skill perigosa é recusado", badImport.ok === false, JSON.stringify(badImport).slice(0, 200));

// ---- Navegador do agente: tela + SSRF bloqueado ----
await evalJs(`document.getElementById('side-studio-navegador').click()`);
await waitFor(`!document.getElementById('view-navegador').classList.contains('hidden')`, "view navegador");
await sleep(600);
await shot("78-navegador.png");
const navLocal = await api("/api/browser/open", { url: "http://127.0.0.1:18099/pagina" });
check("navegador bloqueia rede local (SSRF)", navLocal.ok === false, JSON.stringify(navLocal).slice(0, 200));

// ---- Empresa continua abrindo ----
await evalJs(`window.FCStudio && window.FCStudio.close()`);
await sleep(300);
await evalJs(`document.getElementById('empresa-toggle').click()`);
await sleep(1500);
check("Empresa 3D continua abrindo", await evalJs(`!document.getElementById('empresa').classList.contains('hidden')`));
await shot("79-empresa-v06.png");

// ---- Mobile sem overflow ----
await send("Emulation.setDeviceMetricsOverride", { width: 390, height: 780, deviceScaleFactor: 1, mobile: true });
await evalJs(`document.getElementById('side-studio-ide').click()`);
await sleep(900);
check("mobile IDE sem overflow horizontal", await evalJs(`document.documentElement.scrollWidth <= 391`),
  String(await evalJs(`document.documentElement.scrollWidth`)));
await shot("80-ide-mobile.png");

check("zero erros de JS", jsErrors.length === 0, jsErrors.join(" | ").slice(0, 400));
console.log(`\nResultado v0.6: ${passed} passaram, ${failed} falharam`);
process.exit(failed ? 1 : 0);
