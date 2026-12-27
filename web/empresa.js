"use strict";
/* Empresa + equipe de subagentes + GitHub (v0.5).
   A cena 3D (Three.js embutido, sem CDN) mostra personagens que são os
   agentes de verdade: andam pelo escritório, sentam nos PCs e mexem
   neles enquanto trabalham. Se o 3D não rodar, cai pra lista 2D. */

let teamRun = null;        // último snapshot da equipe
let teamRunning = false;
let teamPaused = false;
let empresaOpen = false;
let empresaSelected = null;
let chatTeamCard = null;

const TEAM_STATUS_LABEL = {
  fila: "na fila", trabalhando: "trabalhando", aguardando: "aguardando aprovação",
  pronto: "pronto", erro: "falhou", cancelado: "cancelado", pausado: "pausado",
};

/* v0.9.3: o prédio da Empresa e o entorno têm cor normal (pedido do
   Nick); o resto da interface continua branco/preto/cinza. Agente é
   distinguível por cor do papel + padrão + etiqueta (nome/status),
   nunca só pela cor. Fora da Empresa (cartão da equipe no chat) o
   pontinho segue cinza. */
const AGENT_COLORS = { lider: "#8b5cf6", programador: "#3b82f6", designer: "#ec4899", pesquisador: "#14b8a6", testador: "#f59e0b" };
const AGENT_COLOR_LIST = ["#8b5cf6", "#3b82f6", "#ec4899", "#14b8a6", "#f59e0b", "#22c55e", "#ef4444", "#06b6d4"];
const AGENT_GRAYS = { lider: "#ffffff", programador: "#a8a8a8", designer: "#d9d9d9", pesquisador: "#737373", testador: "#c4c4c4" };
const AGENT_GRAY_LIST = ["#ffffff", "#a8a8a8", "#d9d9d9", "#737373", "#c4c4c4", "#8a8a8a", "#f5f5f5", "#595959"];
function agentColor(a, idx = 0) {
  return AGENT_COLORS[a && a.role] || AGENT_COLOR_LIST[Math.abs(idx) % AGENT_COLOR_LIST.length];
}
function agentGray(a, idx = 0) {
  return AGENT_GRAYS[a && a.role] || AGENT_GRAY_LIST[Math.abs(idx) % AGENT_GRAY_LIST.length];
}
const agentPattern = (idx = 0) => Math.abs(idx) % 5;
function agentIndex(a) {
  const i = (teamRun?.agents || []).findIndex((x) => x.id === (a && a.id));
  return i >= 0 ? i : 0;
}

/* ---------------- Cliente da equipe (chat + Empresa) ---------------- */

function teamAgentRow(a, idx = 0, colorful = false) {
  const row = document.createElement("button");
  row.type = "button";
  row.className = "team-agent-row";
  row.dataset.agentId = a.id;
  row.innerHTML = `<span class="team-dot" data-pattern="${agentPattern(idx)}" style="background-color:${colorful ? agentColor(a, idx) : agentGray(a, idx)}"></span>
    <span class="team-agent-main"><b></b><small></small></span>
    <span class="team-status st-${a.status}"></span>`;
  row.querySelector("b").textContent = a.name;
  row.querySelector("small").textContent = `${a.modelName} · ${a.detail || ""}`;
  row.querySelector(".team-status").textContent = TEAM_STATUS_LABEL[a.status] || a.status;
  row.onclick = () => selectEmpresaAgent(a.id, true);
  return row;
}

function renderTeamAgents(container, agents, colorful = false) {
  if (!container) return;
  container.innerHTML = "";
  (agents || []).forEach((a, i) => container.appendChild(teamAgentRow(a, i, colorful)));
}

function updateTeamUI() {
  if (!teamRun) return;
  renderTeamAgents($("empresa-agents"), teamRun.agents, true); // painel da Empresa: colorido
  if (chatTeamCard) {
    renderTeamAgents(chatTeamCard.querySelector(".team-agents"), teamRun.agents);
    const st = chatTeamCard.querySelector(".team-card-status");
    if (st) st.textContent = TEAM_STATUS_LABEL[teamRun.status] || teamRun.status;
  }
  const statusEl = $("empresa-status");
  if (statusEl) {
    const working = teamRun.agents.filter((a) => a.status === "trabalhando").length;
    const done = teamRun.agents.filter((a) => a.status === "pronto").length;
    statusEl.textContent = teamRun.id === "vitrine"
      ? "Equipe pronta. Digite uma tarefa do lado e aperte Começar."
      : teamRun.status === "pronto"
      ? `Equipe terminou: ${done}/${teamRun.agents.length} entregaram.`
      : teamRun.status === "cancelado" ? "Equipe cancelada."
      : teamPaused ? "Equipe pausada (o que já está no modelo termina; o resto espera)."
      : `${working} agente(s) trabalhando em paralelo · ${done}/${teamRun.agents.length} prontos`;
  }
  // arquivos alterados
  const filesBox = $("empresa-files");
  if (filesBox) {
    filesBox.innerHTML = "";
    (teamRun.files || []).forEach((f) => {
      const b = document.createElement("button");
      b.className = "btn-secondary empresa-file";
      b.innerHTML = icon("file", "sm") + "<span></span>";
      b.querySelector("span").textContent = f.split(/[\\/]/).pop();
      b.title = "Abrir " + f;
      b.onclick = async () => {
        const r = await api("/api/open-file", { path: f });
        empresaLog(r.ok ? "Abri " + f : "Não consegui abrir: " + (r.error || ""));
      };
      filesBox.appendChild(b);
    });
  }
  if (empresaSelected) selectEmpresaAgent(empresaSelected, false);
  empresaSyncCharacters();
}

function empresaLog(line) {
  const log = $("empresa-log");
  if (!log) return;
  log.textContent += (log.textContent ? "\n" : "") + line;
  if (log.textContent.length > 30000) log.textContent = log.textContent.slice(-24000);
  log.scrollTop = log.scrollHeight;
}

function selectEmpresaAgent(id, scroll) {
  empresaSelected = id;
  const box = $("empresa-detail");
  const a = (teamRun?.agents || []).find((x) => x.id === id);
  if (!box) return;
  if (!a) { box.classList.add("hidden"); return; }
  box.classList.remove("hidden");
  box.innerHTML = `<h4><span class="team-dot" data-pattern="${agentPattern(agentIndex(a))}" style="background-color:${agentGray(a, agentIndex(a))}"></span><span></span></h4>
    <p class="hint"></p><div class="empresa-detail-body"></div>`;
  box.querySelector("h4 span:last-child").textContent = `${a.name} — ${TEAM_STATUS_LABEL[a.status] || a.status}`;
  box.querySelector(".hint").textContent = `Modelo: ${a.modelName} (${a.provider}/${a.model}) · ${a.detail || ""}`;
  const body = box.querySelector(".empresa-detail-body");
  body.innerHTML = renderMarkdown(a.error ? "Erro: " + a.error : (a.result || "Ainda trabalhando na parte dele…"));
  document.querySelectorAll("#empresa-agents .team-agent-row").forEach((r) =>
    r.classList.toggle("sel", r.dataset.agentId === id));
  if (scroll && empresaOpen) box.scrollIntoView({ block: "nearest", behavior: "smooth" });
}

async function runTeamUI(task, source, agentsCount) {
  if (teamRunning) { addInfoMsg("A equipe já está trabalhando — espera terminar ou cancela na aba Empresa."); return null; }
  if (state.mode === "plan") {
    addInfoMsg("Modo Plan ativo: a equipe não executa nada. Troque pro Build pra empresa trabalhar.");
    return null;
  }
  teamRunning = true;
  teamPaused = false;
  updateEmpresaButtons();
  let synthesis = "";
  try {
    const res = await fetch("/api/team/run", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ task, source, agents: agentsCount || 4 }),
    });
    if ((res.headers.get("content-type") || "").includes("application/json")) {
      const data = await res.json();
      if (data.error) addInfoMsg(data.error);
      return null;
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop();
      for (const line of lines) {
        if (!line.startsWith("data:")) continue;
        let ev;
        try { ev = JSON.parse(line.slice(5)); } catch { continue; }
        handleTeamEvent(ev, source);
        if (ev.type === "done") synthesis = ev.text || "";
      }
    }
  } catch (e) {
    addInfoMsg("A equipe tropeçou na conexão local: " + e.message);
  }
  teamRunning = false;
  teamPaused = false;
  updateEmpresaButtons();
  updateTeamUI();
  return synthesis;
}

function handleTeamEvent(ev, source) {
  if (ev.type === "team" && ev.team) {
    teamRun = ev.team;
    updateTeamUI();
  } else if (ev.type === "agent_status" && ev.agent) {
    if (teamRun) {
      const i = teamRun.agents.findIndex((a) => a.id === ev.agent.id);
      if (i >= 0) teamRun.agents[i] = ev.agent;
    }
    empresaLog(`${ev.agentName}: ${TEAM_STATUS_LABEL[ev.status] || ev.status} — ${ev.detail || ""}`);
    updateTeamUI();
  } else if (ev.type === "approval") {
    if (empresaOpen) showApproval(ev, $("empresa-approvals"));
    else { showApproval(ev); scrollChat(); }
  } else if (ev.type === "diff") {
    if (empresaOpen) addDiffCard(ev, $("empresa-approvals"));
    else addDiffCard(ev);
    empresaLog(`${ev.agentName || "Equipe"} alterou ${ev.title} (${ev.detail})`);
  } else if (ev.type === "terminal") {
    appendTerminal(ev.text);
    empresaLog(ev.text);
  } else if (ev.type === "info") {
    empresaLog(ev.text);
    if (!empresaOpen) addInfoMsg(ev.text);
  } else if (ev.type === "usage" && ev.summary) {
    state.usage = ev.summary;
    renderBadges();
  } else if (ev.type === "done") {
    if (ev.team) teamRun = ev.team;
    const result = $("empresa-result");
    if (result && ev.text) result.innerHTML = renderMarkdown(ev.text);
    updateTeamUI();
  }
}
window.onTeamEvent = (ev) => {
  if (teamRunning) return; // o stream da própria chamada já cuida
  if (ev.type === "team" && ev.team) { teamRun = ev.team; updateTeamUI(); }
};

/* Equipe a partir do chat: painel de agentes + síntese */
window.runTeamInChat = async (task) => {
  $("app").classList.add("chatting");
  chatTeamCard = document.createElement("div");
  chatTeamCard.className = "team-card";
  chatTeamCard.innerHTML = `<h4>${icon("users")}<span>Equipe de subagentes</span><span class="team-card-status">montando…</span></h4>
    <p class="team-card-task"></p><div class="team-agents"></div>`;
  chatTeamCard.querySelector(".team-card-task").textContent = task;
  $("chat").appendChild(chatTeamCard);
  scrollChat();
  const synthesis = await runTeamUI(task, "chat", 4);
  if (synthesis) {
    addAssistantMsg(synthesis);
    recordMsg("assistant", synthesis);
    speak(synthesis);
  }
  scrollChat();
};

window.showAgentsPanel = async () => {
  const r = await api("/api/team/state");
  if (r.team) {
    teamRun = r.team;
    $("app").classList.add("chatting");
    chatTeamCard = document.createElement("div");
    chatTeamCard.className = "team-card";
    chatTeamCard.innerHTML = `<h4>${icon("users")}<span>Equipe de subagentes</span><span class="team-card-status"></span></h4>
      <p class="team-card-task"></p><div class="team-agents"></div>`;
    chatTeamCard.querySelector(".team-card-task").textContent = teamRun.task;
    $("chat").appendChild(chatTeamCard);
    updateTeamUI();
    if (teamRun.synthesis) addAssistantMsg(teamRun.synthesis);
    scrollChat();
  } else {
    addInfoMsg("Nenhuma equipe rodou ainda. Digite /agents <tarefa>, peça \"usa subagentes pra…\" ou abra a aba Empresa.");
  }
};

/* ---------------- Aba Empresa ---------------- */

function updateEmpresaButtons() {
  const start = $("empresa-start"), pause = $("empresa-pause"), cancel = $("empresa-cancel");
  if (!start) return;
  start.disabled = teamRunning;
  start.innerHTML = icon("play", "sm") + `<span>${teamRunning ? "Equipe trabalhando…" : "Começar"}</span>`;
  pause.classList.toggle("hidden", !teamRunning);
  pause.innerHTML = icon(teamPaused ? "play" : "pause", "sm") + `<span>${teamPaused ? "Continuar" : "Pausar"}</span>`;
  cancel.classList.toggle("hidden", !teamRunning);
  cancel.innerHTML = icon("stop", "sm") + "<span>Cancelar</span>";
}

window.openEmpresa = (task) => {
  empresaOpen = true;
  $("stage").classList.add("hidden");
  $("empresa").classList.remove("hidden");
  $("empresa-toggle").classList.add("active");
  document.querySelector(".empresa-title").innerHTML = icon("building", "sm") + "<span>Empresa FreeCode</span>";
  if (task) $("empresa-task").value = task;
  updateEmpresaButtons();
  initEmpresaScene();
  if (!teamRun) {
    // equipe de vitrine até a primeira tarefa
    teamRun = {
      id: "vitrine", task: "", status: "pronto", files: [],
      agents: [
        { id: "lider-1", name: "Líder", role: "lider", modelName: "—", provider: "", model: "", status: "fila", detail: "pronto pra planejar", color: "#ffffff" },
        { id: "programador-2", name: "Programador", role: "programador", modelName: "—", provider: "", model: "", status: "fila", detail: "pronto pra construir", color: "#a8a8a8" },
        { id: "designer-3", name: "Designer", role: "designer", modelName: "—", provider: "", model: "", status: "fila", detail: "pronto pro visual", color: "#d9d9d9" },
        { id: "testador-4", name: "Testador", role: "testador", modelName: "—", provider: "", model: "", status: "fila", detail: "pronto pra testar", color: "#c4c4c4" },
      ],
    };
  }
  updateTeamUI();
  empresaResize();
};

function closeEmpresa() {
  empresaOpen = false;
  $("empresa").classList.add("hidden");
  $("stage").classList.remove("hidden");
  $("empresa-toggle").classList.remove("active");
}

$("empresa-toggle").onclick = () => (empresaOpen ? closeEmpresa() : window.openEmpresa(""));
$("side-empresa").onclick = () => window.openEmpresa("");
$("empresa-start").onclick = async () => {
  const task = $("empresa-task").value.trim();
  if (!task) { $("empresa-task").focus(); return; }
  $("empresa-approvals").innerHTML = "";
  $("empresa-log").textContent = "";
  $("empresa-result").innerHTML = `<p class="hint">Equipe trabalhando… o resultado aparece aqui.</p>`;
  empresaLog("Tarefa: " + task);
  await runTeamUI(task, "empresa", Number($("empresa-count").value || 4));
};
$("empresa-pause").onclick = async () => {
  teamPaused = !teamPaused;
  updateEmpresaButtons();
  await api("/api/team/pause", { paused: teamPaused });
  updateTeamUI();
};
$("empresa-cancel").onclick = async () => {
  await api("/api/team/cancel", {});
  empresaLog("Cancelamento pedido…");
};

/* ---------------- Cena 3D do escritório ---------------- */

let emp3d = null; // {renderer, scene, camera, chars:Map, raf, desks:[]}
const EMP_DESKS = [
  { x: -6.4, z: -1.1 }, { x: -3.2, z: -1.1 }, { x: 0, z: -1.1 },
  { x: 3.2, z: -1.1 }, { x: 6.4, z: -1.1 },
];
const SKIN = [0xe8e8e8, 0xa8a8a8, 0x737373, 0xf5f5f5, 0x8a8a8a];
const HAIR = [0x171717, 0x000000, 0x404040, 0xd9d9d9, 0x262626];

function animationsOn() {
  return state && state.animations !== false &&
    !document.body.classList.contains("no-anim") &&
    !window.matchMedia("(prefers-reduced-motion: reduce)").matches;
}

function initEmpresaScene() {
  if (emp3d) { empresaResize(); return; }
  const wrap = $("empresa-canvas-wrap");
  if (!window.THREE || new URLSearchParams(location.search).has("empresa2d")) {
    empresaFallback("3D indisponível neste aparelho — equipe em lista:");
    return;
  }
  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ antialias: true });
  } catch (e) {
    empresaFallback("3D indisponível neste aparelho — equipe em lista:");
    return;
  }
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 2));
  renderer.domElement.id = "empresa-canvas";
  wrap.insertBefore(renderer.domElement, wrap.firstChild);

  const scene = new THREE.Scene();
  scene.background = new THREE.Color(0x0f0f0f);
  scene.fog = new THREE.Fog(0x0f0f0f, 22, 40);
  const camera = new THREE.PerspectiveCamera(42, 1.6, 0.1, 100);
  camera.position.set(0, 8.2, 12.6);
  camera.lookAt(0, 0.7, -0.6);

  scene.add(new THREE.AmbientLight(0xffffff, 0.75));
  const sun = new THREE.DirectionalLight(0xffffff, 0.85);
  sun.position.set(6, 12, 8);
  scene.add(sun);
  const fill = new THREE.PointLight(0xaaaaaa, 0.5, 30);
  fill.position.set(-8, 6, 6);
  scene.add(fill);

  const mat = (color, rough = 0.85) => new THREE.MeshStandardMaterial({ color, roughness: rough, metalness: 0.05 });
  const box = (w, h, d, color, x, y, z, parent = scene) => {
    const m = new THREE.Mesh(new THREE.BoxGeometry(w, h, d), mat(color));
    m.position.set(x, y, z);
    parent.add(m);
    return m;
  };

  // Chão, tapete, parede e quadro
  const floor = new THREE.Mesh(new THREE.PlaneGeometry(30, 20), mat(0x181818, 0.95));
  floor.rotation.x = -Math.PI / 2;
  scene.add(floor);
  const rug = new THREE.Mesh(new THREE.CircleGeometry(5.4, 40), mat(0x242424, 1));
  rug.rotation.x = -Math.PI / 2;
  rug.position.set(0, 0.02, 2.6);
  scene.add(rug);
  box(30, 9, 0.4, 0x131313, 0, 4.5, -6.4);
  // Quadro branco com a marca
  const boardCanvas = document.createElement("canvas");
  boardCanvas.width = 1024; boardCanvas.height = 384;
  const bc = boardCanvas.getContext("2d");
  bc.fillStyle = "#f6f6f6"; bc.fillRect(0, 0, 1024, 384);
  bc.fillStyle = "#131313";
  bc.font = "italic 800 92px system-ui, sans-serif";
  bc.fillText("FreeCode", 56, 140);
  bc.font = "600 52px system-ui, sans-serif";
  bc.fillStyle = "#545454";
  bc.fillText("EMPRESA · equipe de agentes", 60, 230);
  bc.strokeStyle = "#262626"; bc.lineWidth = 10;
  bc.beginPath(); bc.moveTo(60, 290); bc.lineTo(760, 290); bc.stroke();
  const board = new THREE.Mesh(
    new THREE.PlaneGeometry(8.6, 3.2),
    new THREE.MeshBasicMaterial({ map: new THREE.CanvasTexture(boardCanvas) })
  );
  board.position.set(0, 4.4, -6.15);
  scene.add(board);
  box(8.9, 3.5, 0.12, 0x2e2e2e, 0, 4.4, -6.24);

  // Mesas com PC e cadeira
  EMP_DESKS.forEach((d, i) => {
    box(2.3, 0.14, 1.15, 0x2f2f2f, d.x, 1.02, d.z);            // tampo
    box(0.12, 1.0, 1.0, 0x202020, d.x - 1.02, 0.5, d.z);
    box(0.12, 1.0, 1.0, 0x202020, d.x + 1.02, 0.5, d.z);
    const screen = box(1.25, 0.78, 0.07, 0x0c0c0c, d.x, 1.62, d.z - 0.28);
    const glow = new THREE.Mesh(
      new THREE.PlaneGeometry(1.12, 0.65),
      new THREE.MeshBasicMaterial({ color: 0x2c2c2c })
    );
    glow.position.set(d.x, 1.62, d.z - 0.235);
    scene.add(glow);
    screen.userData.glow = glow;
    d.screen = glow;
    box(0.16, 0.34, 0.16, 0x202020, d.x, 1.2, d.z - 0.28);    // suporte
    box(0.95, 0.06, 0.34, 0x262626, d.x, 1.12, d.z + 0.18);   // teclado
    // cadeira
    box(0.78, 0.12, 0.78, 0x262626, d.x, 0.62, d.z + 1.05);
    box(0.78, 0.95, 0.12, 0x262626, d.x, 1.18, d.z + 1.42);
    const leg = new THREE.Mesh(new THREE.CylinderGeometry(0.06, 0.06, 0.6), mat(0x383838));
    leg.position.set(d.x, 0.3, d.z + 1.05);
    scene.add(leg);
    d.chair = { x: d.x, z: d.z + 1.05 };
    void i;
  });

  // Plantas e prateleira pra dar vida
  [[-8.6, -4.6], [8.6, -4.6], [-8.8, 3.4], [8.8, 3.4]].forEach(([x, z]) => {
    const pot = new THREE.Mesh(new THREE.CylinderGeometry(0.42, 0.34, 0.7), mat(0x2f2f2f));
    pot.position.set(x, 0.35, z);
    scene.add(pot);
    for (let i = 0; i < 5; i++) {
      const leaf = new THREE.Mesh(new THREE.ConeGeometry(0.34, 1.5, 7), mat([0x595959, 0x737373, 0x404040, 0x8a8a8a, 0x666666][i % 5]));
      leaf.position.set(x + Math.sin(i * 1.26) * 0.3, 1.35, z + Math.cos(i * 1.26) * 0.3);
      leaf.rotation.z = Math.sin(i * 1.26) * 0.35;
      scene.add(leaf);
    }
  });
  box(3.4, 0.14, 0.8, 0x2f2f2f, -8.4, 2.6, -6.0);
  [0xf5f5f5, 0x737373, 0xd9d9d9, 0x404040].forEach((c, i) =>
    box(0.34, 0.7 + i * 0.12, 0.55, c, -9.6 + i * 0.75, 2.67 + (0.7 + i * 0.12) / 2, -6.0));

  emp3d = { renderer, scene, camera, chars: new Map(), raf: 0, last: performance.now(), t: 0 };

  // Clique num personagem mostra os detalhes
  renderer.domElement.addEventListener("pointerdown", (e) => {
    const rect = renderer.domElement.getBoundingClientRect();
    const mouse = new THREE.Vector2(
      ((e.clientX - rect.left) / rect.width) * 2 - 1,
      -((e.clientY - rect.top) / rect.height) * 2 + 1
    );
    const ray = new THREE.Raycaster();
    ray.setFromCamera(mouse, camera);
    const hits = ray.intersectObjects([...emp3d.chars.values()].map((c) => c.group), true);
    if (hits.length) {
      let obj = hits[0].object;
      while (obj && !obj.userData.agentId) obj = obj.parent;
      if (obj) selectEmpresaAgent(obj.userData.agentId, true);
    }
  });

  empresaResize();
  empresaSyncCharacters();
  empresaLoop();
}

function empresaFallback(msg) {
  const fb = $("empresa-fallback");
  fb.classList.remove("hidden");
  fb.innerHTML = `<p class="hint"></p><div class="empresa-fallback-list"></div>`;
  fb.querySelector(".hint").textContent = msg;
  emp3d = { fallback: true, chars: new Map() };
  empresaSyncCharacters();
}

function makeCharacter(agent, idx) {
  const group = new THREE.Group();
  group.userData.agentId = agent.id;
  const gray = agentGray(agent, idx);
  const color = new THREE.Color(gray);
  const mat = (c) => new THREE.MeshStandardMaterial({ color: c, roughness: 0.8 });
  /* textura do tronco: padrão em preto/branco por agente (listras,
     pontos, xadrez...) além do tom — dá pra distinguir de longe */
  const torsoMat = (() => {
    const cv = document.createElement("canvas"); cv.width = cv.height = 128;
    const cx = cv.getContext("2d");
    cx.fillStyle = gray; cx.fillRect(0, 0, 128, 128);
    const pat = agentPattern(idx);
    cx.fillStyle = "rgba(0,0,0,.45)"; cx.strokeStyle = "rgba(0,0,0,.5)"; cx.lineWidth = 7;
    if (pat === 1) { for (let x = -128; x < 128; x += 28) { cx.beginPath(); cx.moveTo(x, 128); cx.lineTo(x + 128, 0); cx.stroke(); } }
    else if (pat === 2) { for (let y = 14; y < 128; y += 30) for (let x = 14; x < 128; x += 30) { cx.beginPath(); cx.arc(x, y, 6, 0, 7); cx.fill(); } }
    else if (pat === 3) { for (let x = 0; x < 128; x += 32) cx.fillRect(x, 0, 14, 128); }
    else if (pat === 4) { for (let y = 0; y < 128; y += 32) for (let x = 0; x < 128; x += 32) if ((x + y) / 32 % 2 === 0) cx.fillRect(x, y, 32, 32); }
    const tex = new THREE.CanvasTexture(cv);
    tex.wrapS = tex.wrapT = THREE.RepeatWrapping;
    return new THREE.MeshStandardMaterial({ map: tex, roughness: 0.8 });
  })();
  // pernas (pivô no quadril)
  const legs = [];
  [-0.16, 0.16].forEach((x) => {
    const pivot = new THREE.Group();
    pivot.position.set(x, 0.78, 0);
    const leg = new THREE.Mesh(new THREE.CylinderGeometry(0.11, 0.09, 0.78), mat(0x262626));
    leg.position.y = -0.39;
    pivot.add(leg);
    const shoe = new THREE.Mesh(new THREE.BoxGeometry(0.2, 0.1, 0.34), mat(0xf2f2f2));
    shoe.position.set(0, -0.76, 0.06);
    pivot.add(shoe);
    group.add(pivot);
    legs.push(pivot);
  });
  // tronco
  const torso = new THREE.Mesh(new THREE.CylinderGeometry(0.34, 0.42, 0.85, 14), torsoMat);
  torso.position.y = 1.2;
  group.add(torso);
  // braços (pivô no ombro)
  const arms = [];
  [-0.46, 0.46].forEach((x) => {
    const pivot = new THREE.Group();
    pivot.position.set(x, 1.52, 0);
    const arm = new THREE.Mesh(new THREE.CylinderGeometry(0.09, 0.08, 0.72), mat(color));
    arm.position.y = -0.34;
    pivot.add(arm);
    const hand = new THREE.Mesh(new THREE.SphereGeometry(0.1, 10, 10), mat(SKIN[idx % SKIN.length]));
    hand.position.y = -0.72;
    pivot.add(hand);
    group.add(pivot);
    arms.push(pivot);
  });
  // cabeça + cabelo + olhos
  const head = new THREE.Group();
  head.position.y = 1.92;
  const skull = new THREE.Mesh(new THREE.SphereGeometry(0.34, 20, 16), mat(SKIN[idx % SKIN.length]));
  head.add(skull);
  const hair = new THREE.Mesh(
    new THREE.SphereGeometry(0.36, 20, 12, 0, Math.PI * 2, 0, Math.PI * 0.52),
    mat(HAIR[idx % HAIR.length])
  );
  hair.position.y = 0.05;
  head.add(hair);
  [-0.12, 0.12].forEach((x) => {
    const eye = new THREE.Mesh(new THREE.SphereGeometry(0.045, 8, 8),
      new THREE.MeshBasicMaterial({ color: 0x111111 }));
    eye.position.set(x, 0.02, 0.31);
    head.add(eye);
  });
  group.add(head);
  // etiqueta HTML (nome + status)
  const label = document.createElement("div");
  label.className = "empresa-label";
  label.innerHTML = `<b></b><small></small>`;
  label.querySelector("b").textContent = agent.name;
  label.style.setProperty("--agent-color", gray);
  label.dataset.pattern = agentPattern(idx);
  label.onclick = () => selectEmpresaAgent(agent.id, true);
  $("empresa-labels").appendChild(label);

  const desk = EMP_DESKS[idx % EMP_DESKS.length];
  group.position.set(desk.x + (idx % 2 ? 1.9 : -1.9), 0, 2.4 + (idx % 3) * 0.7);
  emp3d.scene.add(group);
  return {
    group, legs, arms, head, torso, label, desk, idx,
    mode: "idle", target: null, waitUntil: 0, phase: Math.random() * 10,
    status: agent.status, agentId: agent.id,
  };
}

function empresaSyncCharacters() {
  if (!emp3d || !teamRun) return;
  if (emp3d.fallback) {
    const list = document.querySelector(".empresa-fallback-list");
    if (list) {
      list.innerHTML = "";
      teamRun.agents.forEach((a, i) => {
        const d = document.createElement("div");
        d.className = "empresa-fallback-agent st-" + a.status;
        d.innerHTML = `<span class="team-dot" data-pattern="${agentPattern(i)}" style="background-color:${agentGray(a, i)}"></span><b></b><small></small>`;
        d.querySelector("b").textContent = a.name;
        d.querySelector("small").textContent = `${TEAM_STATUS_LABEL[a.status] || a.status} · ${a.detail || ""}`;
        list.appendChild(d);
      });
    }
    return;
  }
  const seen = new Set();
  teamRun.agents.forEach((a, idx) => {
    seen.add(a.id);
    let ch = emp3d.chars.get(a.id);
    if (!ch) {
      ch = makeCharacter(a, idx);
      emp3d.chars.set(a.id, ch);
    }
    ch.status = a.status;
    ch.label.querySelector("small").textContent =
      (TEAM_STATUS_LABEL[a.status] || a.status) + (a.detail ? " · " + a.detail : "");
    ch.label.classList.toggle("sel", empresaSelected === a.id);
    // tela do PC acende no tom de cinza do agente quando ele trabalha
    if (ch.desk.screen) {
      ch.desk.screen.material.color.set(
        a.status === "trabalhando" || a.status === "aguardando" ? agentGray(a, idx) : "#2c2c2c"
      );
    }
  });
  // remove quem saiu da equipe
  [...emp3d.chars.entries()].forEach(([id, ch]) => {
    if (!seen.has(id)) {
      emp3d.scene.remove(ch.group);
      ch.label.remove();
      emp3d.chars.delete(id);
    }
  });
}

function empresaResize() {
  if (!emp3d || emp3d.fallback) return;
  const wrap = $("empresa-canvas-wrap");
  const w = Math.max(320, wrap.clientWidth), h = Math.max(300, wrap.clientHeight);
  emp3d.renderer.setSize(w, h);
  emp3d.camera.aspect = w / h;
  emp3d.camera.updateProjectionMatrix();
}
window.addEventListener("resize", () => { if (empresaOpen) empresaResize(); });

function empresaLoop() {
  if (!emp3d || emp3d.fallback) return;
  cancelAnimationFrame(emp3d.raf);
  const step = (now) => {
    if (!empresaOpen) { emp3d.raf = requestAnimationFrame(step); return; }
    const dt = Math.min(0.05, (now - emp3d.last) / 1000);
    emp3d.last = now;
    emp3d.t += dt;
    const anim = animationsOn();
    emp3d.chars.forEach((ch) => empresaAnimateChar(ch, dt, anim));
    emp3d.renderer.render(emp3d.scene, emp3d.camera);
    // etiquetas acompanham os personagens
    const wrap = $("empresa-canvas-wrap");
    const rect = wrap.getBoundingClientRect();
    emp3d.chars.forEach((ch) => {
      const v = new THREE.Vector3();
      ch.group.getWorldPosition(v);
      v.y += 2.65;
      v.project(emp3d.camera);
      ch.label.style.left = ((v.x * 0.5 + 0.5) * rect.width) + "px";
      ch.label.style.top = ((-v.y * 0.5 + 0.5) * rect.height) + "px";
      ch.label.style.display = v.z < 1 ? "" : "none";
    });
    emp3d.raf = requestAnimationFrame(step);
  };
  emp3d.raf = requestAnimationFrame(step);
}

function empresaAnimateChar(ch, dt, anim) {
  const g = ch.group;
  const t = emp3d.t + ch.phase;
  let target = null;
  let sit = false;
  if (ch.status === "trabalhando" || ch.status === "aguardando") {
    target = { x: ch.desk.chair.x, z: ch.desk.chair.z };
    sit = true;
  } else if (ch.status === "pronto") {
    target = { x: ch.desk.x * 0.55, z: 0.6 }; // vem pro meio comemorar
  } else if (ch.status === "erro" || ch.status === "cancelado") {
    target = { x: ch.desk.chair.x, z: ch.desk.chair.z };
    sit = true;
  } else if (anim && emp3d.t > ch.waitUntil) {
    // passeia pelo escritório enquanto espera
    if (!ch.target) {
      ch.target = { x: (Math.random() * 13 - 6.5), z: 1.6 + Math.random() * 3.6 };
    }
    target = ch.target;
  }
  let walking = false;
  if (target) {
    const dx = target.x - g.position.x, dz = target.z - g.position.z;
    const dist = Math.hypot(dx, dz);
    if (dist > 0.12) {
      walking = true;
      const speed = anim ? 3.4 : 60; // sem animação: chega direto
      const stepLen = Math.min(dist, speed * dt);
      g.position.x += (dx / dist) * stepLen;
      g.position.z += (dz / dist) * stepLen;
      g.rotation.y = Math.atan2(dx, dz);
    } else if (ch.target === target) {
      ch.target = null;
      ch.waitUntil = emp3d.t + 1.2 + Math.random() * 2.4;
    }
  }
  const seated = sit && !walking;
  if (seated) g.rotation.y = Math.PI; // de frente pro PC (parede)
  // pose
  const swing = anim && walking ? Math.sin(t * 9) * 0.65 : 0;
  ch.legs[0].rotation.x = seated ? -1.35 : swing;
  ch.legs[1].rotation.x = seated ? -1.35 : -swing;
  if (seated && ch.status === "trabalhando" && anim) {
    // mexendo no PC: braços pra frente digitando
    ch.arms[0].rotation.x = -1.15 + Math.sin(t * 11) * 0.16;
    ch.arms[1].rotation.x = -1.15 + Math.cos(t * 12.3) * 0.16;
    ch.head.rotation.x = 0.12 + Math.sin(t * 2.2) * 0.04;
  } else if (ch.status === "pronto" && !walking && anim) {
    ch.arms[0].rotation.x = -2.7 + Math.sin(t * 6) * 0.3; // comemora
    ch.arms[1].rotation.x = -2.7 + Math.cos(t * 6) * 0.3;
    ch.head.rotation.x = -0.1;
  } else {
    ch.arms[0].rotation.x = anim && walking ? -swing * 0.8 : 0;
    ch.arms[1].rotation.x = anim && walking ? swing * 0.8 : 0;
    ch.head.rotation.x = ch.status === "erro" ? 0.4 : 0;
  }
  const baseY = seated ? -0.42 : 0;
  const bob = anim && walking ? Math.abs(Math.sin(t * 9)) * 0.07
    : anim && ch.status === "pronto" && !walking ? Math.abs(Math.sin(t * 6)) * 0.16 : 0;
  g.position.y = baseY + bob;
}

/* ---------------- GitHub nas configurações ---------------- */

function githubStatus(msg, isError) {
  const el = $("github-status");
  el.textContent = msg || "";
  el.style.color = isError ? "var(--danger)" : "";
}

window.renderGithubSettings = async () => {
  const st = await api("/api/github/state");
  const box = $("github-box");
  if (st.connected) {
    box.innerHTML = `<p class="hint" style="color:var(--ok)"></p>`;
    box.querySelector("p").textContent = `Conectado como ${st.user}. Token guardado só neste computador.`;
  } else {
    box.innerHTML = `<p class="hint">Não conectado ainda. Cole o token abaixo pra liberar criar repositório, push e pull request.</p>`;
  }
  $("github-connect-box").classList.toggle("hidden", !!st.connected);
  $("github-actions").classList.toggle("hidden", !st.connected);
  const stateEl = $("github-state");
  if (!st.git) {
    stateEl.textContent = "Git não encontrado neste computador — instale o Git (git-scm.com) pra usar commit/push.";
  } else if (!st.isRepo) {
    stateEl.textContent = `Pasta do projeto: ${st.project} — ainda não é um repositório git.`;
  } else {
    const changed = (st.changed || []).length;
    stateEl.innerHTML = "";
    const lines = [
      `Branch: ${st.branch || "—"} · ${changed} arquivo(s) alterado(s)`,
      `Remoto: ${st.remote || "nenhum (crie o repositório pra ligar)"}`,
      ...(st.commits || []).map((c) => "· " + c),
    ];
    stateEl.textContent = lines.join("\n");
    stateEl.style.whiteSpace = "pre-line";
  }
  if (state.github) state.github = { connected: !!st.connected, user: st.user || "" };
};

async function githubDo(action, payload, confirmText) {
  if (confirmText && !confirm(confirmText)) return;
  githubStatus("Trabalhando…");
  const r = await api("/api/github/action", { action, ...(payload || {}) });
  if (!r.ok) {
    githubStatus(r.error || "Não deu certo.", true);
  } else {
    githubStatus(r.text || "Pronto.");
    if (r.data?.url) {
      const a = document.createElement("a");
      a.href = r.data.url;
      a.target = "_blank";
      a.rel = "noreferrer";
      a.textContent = "Abrir no GitHub: " + r.data.url;
      a.style.display = "block";
      a.style.marginTop = "6px";
      $("github-status").appendChild(a);
    }
  }
  window.renderGithubSettings();
}

$("github-connect-btn").onclick = async () => {
  const token = $("github-token").value.trim();
  if (!token) { githubStatus("Cole o token primeiro.", true); return; }
  githubStatus("Conferindo o token no GitHub…");
  const r = await api("/api/github/connect", { token });
  $("github-token").value = "";
  if (!r.ok) { githubStatus(r.error || "Token recusado.", true); return; }
  githubStatus(`Conectado como ${r.user}. Agora dá pra criar repositório, commitar, push e PR daqui.`);
  window.renderGithubSettings();
};
$("github-disconnect-btn").onclick = async () => {
  if (!confirm("Desconectar o GitHub e apagar o token salvo neste computador?")) return;
  await api("/api/github/disconnect", {});
  githubStatus("Desconectado. Token apagado.");
  window.renderGithubSettings();
};
$("github-create-btn").onclick = () => {
  const name = $("github-repo-name").value.trim();
  githubDo("create-repo",
    { name, private: $("github-repo-private").checked },
    `Criar o repositório "${name || "(nome da pasta)"}" na sua conta do GitHub${$("github-repo-private").checked ? " (privado)" : " (público)"}?`);
};
$("github-init-btn").onclick = () =>
  githubDo("init", {}, "Inicializar o git nesta pasta do projeto?");
$("github-commit-btn").onclick = () =>
  githubDo("commit", { message: $("github-commit-msg").value.trim() },
    "Commitar todas as alterações desta pasta?");
$("github-push-btn").onclick = () =>
  githubDo("push", {}, "Dar push da branch atual pro GitHub?");
$("github-branch-btn").onclick = () => {
  const name = $("github-branch-name").value.trim();
  if (!name) { githubStatus("Digite o nome da nova branch.", true); return; }
  githubDo("branch", { name }, `Criar e trocar pra branch "${name}"?`);
};
$("github-pr-btn").onclick = () =>
  githubDo("pr", { title: $("github-pr-title").value.trim(), base: "main" },
    "Abrir pull request da branch atual pra main no GitHub?");
$("agents-open-empresa").onclick = () => {
  $("settings").classList.add("hidden");
  window.openEmpresa("");
};
