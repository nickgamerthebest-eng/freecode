"use strict";
/* FreeCode v0.9 — Modo Projeto v2 (frontend desktop, arquivo próprio,
   sem editar app.js/studio.js/empresa.js/v07.js/v08.js):
   - Montar: pasta principal + 2..teto MODELOS (slots). Cada slot é um
     modelo atribuído a uma pasta, com papel/assistente/esforço próprios;
     mais de um modelo pode dividir a MESMA pasta (mesmo nome/caminho) e
     o mesmo modelo pode estar em várias pastas. Um líder; salvar/
     carregar/apagar configurações.
   - Divisão: tarefa geral, o líder divide (plan), assignments editáveis
     por modelo, começar (run) em primeiro ou segundo plano — ou direto.
   - Execução: cartão por modelo (modelo + pasta, colegas da mesma pasta
     identificados) + chat da equipe em tempo real (polling de ~1,5s com
     o overlay aberto), mensagem do usuário pra todos ou pra um modelo,
     pausar/continuar, cancelar e trocar o modelo de um slot.
   - Integração: prévia com diff por arquivo, checkbox, aviso de
     sobrescrita com confirmação, aplicar selecionados e desfazer.
   Contrato: /api/projeto2/* (404 = recurso indisponível neste build).
   Ícones SVG no mesmo traço do app, sem emoji na interface.
   Hooks de teste: window.fcProjeto2 = {open, close, refresh}. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "Recurso do Modo Projeto v2 indisponível neste build (o servidor ainda não tem essa rota). Atualize o FreeCode e tente de novo.";
  /* v0.9.1: pastas em tons de cinza bem espalhados + padrão + nome */
  const PALETTE = ["#ffffff", "#737373", "#d9d9d9", "#404040", "#a8a8a8", "#262626", "#c4c4c4", "#595959"];
  const OLD_PALETTE = ["#7ee2a0", "#6cb8ff", "#ffb86b", "#ff8fb2", "#c4a6ff", "#6be0d4", "#ffd166", "#ff9d7b"];
  const POLL_MS = 1500;

  /* Ícones SVG inline, mesmo traço do app.js/studio.js/v07.js/v08.js (24x24) */
  const IC = {
    folders: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9L9.2 3.9A2 2 0 0 0 7.5 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/><path d="M2 10h20"/>',
    folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9L9.2 3.9A2 2 0 0 0 7.5 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    pause: '<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>',
    stop: '<rect x="5" y="5" width="14" height="14" rx="2"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    star: '<path d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21 7 14.2 2 9.3l6.9-1Z"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5c.8-3.7 3.4-5.5 6.5-5.5s5.7 1.8 6.5 5.5"/><path d="M16 5.2a3.5 3.5 0 0 1 0 5.6"/><path d="M18.8 15.3c1.6.9 2.5 2.6 2.8 5.2"/>',
    layers: '<path d="m12.8 2.9 8.9 4.4a1 1 0 0 1 0 1.8l-8.9 4.4a2 2 0 0 1-1.8 0L2.2 9.1a1 1 0 0 1 0-1.8l8.9-4.4a2 2 0 0 1 1.8 0Z"/><path d="m22 12.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 12.5"/><path d="m22 17.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 17.5"/>',
    swap: '<path d="m17 3 4 4-4 4"/><path d="M21 7H8"/><path d="m7 21-4-4 4-4"/><path d="M3 17h13"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    eye: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
    undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>',
    save: '<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2Z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>',
    message: '<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>',
    help: '<circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3"/><path d="M12 17h.01"/>',
    share: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 10.7 6.8-4.4"/><path d="m8.6 13.3 6.8 4.4"/>',
    review: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/><path d="m8.5 11.5 2 2 4-4.5"/>',
    decision: '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
    merge: '<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="8" r="3"/><path d="M6 9v6"/><path d="M18 11a9 9 0 0 1-9 9"/>',
    building: '<path d="M6 22V4a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v18Z"/><path d="M2 22h20"/><path d="M18 9h2a2 2 0 0 1 2 2v11"/><path d="M9 6h1"/><path d="M14 6h1"/><path d="M9 10h1"/><path d="M14 10h1"/><path d="M9 14h1"/><path d="M14 14h1"/><path d="M10 22v-3h4v3"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado local ---------------- */
  let slotSeq = 0;
  const newSlotId = () => `pasta-${Date.now().toString(36)}-${(++slotSeq).toString(36)}`;
  function blankSlot(i) {
    return {
      id: newSlotId(), name: `Pasta ${i + 1}`, role: "", dir: "", create: false,
      provider: "", model: "", assistant: "", effort: "medium", color: PALETTE[i % PALETTE.length],
    };
  }
  function blankDraft() {
    const a = blankSlot(0); a.name = "Principal"; a.role = "líder: coordena a equipe e integra o resultado";
    const b = blankSlot(1); b.name = "Apoio";
    return { id: "", name: "", mainDir: "", leaderSlotId: a.id, maxFolders: 0, slots: [a, b] };
  }
  const S = {
    open: false,
    tab: "montar",            // montar | divisao | execucao | integracao
    data: null,               // GET /api/projeto2/state
    stateErr: null,
    loading: false,
    draft: blankDraft(),
    draftTouched: false,
    task: "",
    background: false,
    planRun: null,            // run aguardando-inicio vindo do plan
    activeRunId: "",
    runSnapshot: null,        // último run conhecido (plan/run/state)
    preview: null,            // {runId, files:[...]} da integração
    previewChecked: new Set(),
    previewLoading: false,
    appliedNote: "",
    swapChoice: {},           // slotId -> "provider\u0001model" escolhido no cartão
    chatTo: "",               // destinatário do composer ("" = todos)
    chatDraft: "",
    busy: {},                 // ação -> true (botões desabilitados)
    pollTimer: null,
    polling: false,
    lastFocus: null,
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };

  /* ---------------- API (contrato v0.9; 404 = build sem a rota) ---------------- */
  async function api(path, body) {
    let res;
    try {
      res = await fetch(path, {
        method: body === undefined ? "GET" : "POST",
        headers: { "Content-Type": "application/json", ...(session() ? { "X-FC-Session": session() } : {}) },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch {
      const e = new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?");
      e.status = 0; throw e;
    }
    const text = await res.text().catch(() => "");
    let data = null;
    try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    if (!res.ok) {
      const msg = (data && (data.error || data.message)) || "";
      const e = new Error(res.status === 404 ? UNAVAILABLE : (msg || `O servidor respondeu ${res.status}. Tente de novo.`));
      e.status = res.status; e.data = data; throw e;
    }
    if (data && data.ok === false) {
      const e = new Error(data.error || data.message || "O servidor recusou a ação. Tente de novo.");
      e.status = res.status; e.data = data; throw e;
    }
    return data ?? {};
  }
  const errMsg = (e) => (e && e.message) || "Algo deu errado. Tente de novo.";

  /* ---------------- utilidades ---------------- */
  const models = () => (S.data && Array.isArray(S.data.models) ? S.data.models : []);
  const assistants = () => (S.data && Array.isArray(S.data.assistants) ? S.data.assistants : []);
  const efforts = () => {
    const list = (S.data && Array.isArray(S.data.efforts) ? S.data.efforts : [])
      .map((e) => (typeof e === "string" ? e : e && e.id)).filter(Boolean);
    return list.length ? list : ["medium"];
  };
  const configs = () => (S.data && Array.isArray(S.data.configs) ? S.data.configs : []);
  const runs = () => (S.data && Array.isArray(S.data.runs) ? S.data.runs : []);
  /* Teto é de MODELOS (slots), não de pastas: vários modelos podem
     dividir a mesma pasta. Aceita maxSlots/maxModels (contrato novo) e
     maxFolders (nome antigo, mesmo significado agora). */
  const maxModels = () => {
    const n = Number((S.data && (S.data.maxSlots || S.data.maxModels || S.data.maxFolders)) ||
      S.draft.maxSlots || S.draft.maxModels || S.draft.maxFolders || 0);
    return n >= 2 ? n : 8;
  };
  const maxFolders = maxModels;
  /* Identidade da pasta: caminho normalizado (caixa/separadores). Pasta
     vazia não agrupa com ninguém (cada slot é a sua, até preencher). */
  const dirKey = (dir) => {
    const raw = String(dir || "").trim();
    if (!raw) return "";
    const k = raw.replace(/\\/g, "/").replace(/\/{2,}/g, "/").replace(/\/+$/, "").toLowerCase();
    return k || "/";
  };
  /* Agrupa slots pela pasta: tom/padrão vêm do 1º slot da pasta e todos
     os colegas compartilham; a etiqueta do modelo distingue cada um. */
  function folderGroups(slots) {
    const list = Array.isArray(slots) ? slots : [];
    const byKey = new Map();
    const bySlotId = new Map();
    list.forEach((slot, i) => {
      const key = dirKey(slot.dir) || `\u0000slot-${slot.id || i}`;
      if (!byKey.has(key)) byKey.set(key, { key, first: slot, firstIndex: i, members: [] });
      const g = byKey.get(key);
      g.members.push(slot);
      bySlotId.set(slot.id, { ...g, count: 0, ordinal: g.members.length });
    });
    for (const info of bySlotId.values()) info.count = byKey.get(info.key).members.length;
    return { bySlotId, folderCount: byKey.size };
  }
  const countsLabel = (slots) => {
    const list = Array.isArray(slots) ? slots : [];
    const folders = folderGroups(list).folderCount;
    return `${list.length} modelo${list.length === 1 ? "" : "s"} · ${folders} pasta${folders === 1 ? "" : "s"}`;
  };
  const modelNameOf = (slot) => {
    if (!slot) return "modelo";
    if (slot.modelName) return slot.modelName;
    const found = models().find((m) => m.provider === slot.provider && m.id === slot.model);
    return (found && (found.name || found.id)) || slot.model || "modelo";
  };
  const colleagueLabel = (slot) => `${modelNameOf(slot)}${slot.role ? ` (${slot.role})` : ""}`;
  function sharedBadgeHtml(info) {
    if (!info || info.count < 2) return "";
    return `<span class="p2-chip p2-shared-badge" data-p2-shared-badge title="Estes modelos trabalham na mesma pasta: coordenam pelo chat e a trava de arquivo evita pisar no mesmo arquivo">${ic("users", "sm")}mesma pasta · ${info.count} modelos</span>`;
  }
  function colleaguesHtml(info, slot) {
    if (!info || info.count < 2) return "";
    const others = info.members.filter((m) => m.id !== slot.id);
    return `<p class="p2-hint p2-colleagues">${ic("users", "sm")}<span>Divide esta pasta com: ${others.map((m) => esc(colleagueLabel(m))).join(" · ")}. Coordenam pelo chat; a trava de arquivo evita pisar no mesmo arquivo.</span></p>`;
  }
  const grayColor = (c) => {
    const m = String(c || "").trim().toLowerCase().match(/^#([0-9a-f]{3,8})$/) ||
      String(c || "").trim().toLowerCase().match(/^rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)/);
    if (!m) return null;
    let r, g, b;
    if (m[2] !== undefined) { r = +m[1]; g = +m[2]; b = +m[3]; }
    else if (m[1].length <= 4) { [r, g, b] = [0, 1, 2].map((k) => parseInt(m[1][k] + m[1][k], 16)); }
    else if (m[1].length >= 6) { [r, g, b] = [0, 2, 4].map((k) => parseInt(m[1].slice(k, k + 2), 16)); }
    else return null;
    const y = Math.round(0.299 * r + 0.587 * g + 0.114 * b).toString(16).padStart(2, "0");
    return "#" + y + y + y;
  };
  /* cor salva antiga (paleta colorida) migra pro tom equivalente da
     mesma posição; qualquer outra cor vira cinza pela luminosidade */
  const safeColor = (c, i = 0) => {
    const old = OLD_PALETTE.indexOf(String(c || "").trim().toLowerCase());
    if (old >= 0) return PALETTE[old];
    return grayColor(c) || PALETTE[Math.abs(i) % PALETTE.length];
  };
  const slotPattern = (i = 0) => Math.abs(i) % 8;
  const avatarText = (color) => {
    const g = grayColor(color);
    const y = g ? parseInt(g.slice(1, 3), 16) : 255;
    return y < 140 ? "#ffffff" : "#0a0a0a";
  };
  const avatarStyle = (color) => `--p2-slot-color:${color};color:${avatarText(color)}`;
  const initials = (name) => {
    const parts = String(name || "?").trim().split(/\s+/).filter(Boolean);
    if (!parts.length) return "?";
    return (parts[0][0] + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
  };
  function fmtWhen(v) {
    if (!v) return "";
    const d = new Date(typeof v === "number" && v < 1e12 ? v * 1000 : v);
    if (isNaN(d)) return String(v);
    const hora = d.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
    return d.toDateString() === new Date().toDateString()
      ? hora : `${d.toLocaleDateString("pt-BR")} ${hora}`;
  }
  const STATUS_LABEL = {
    "aguardando-inicio": "Aguardando início", aguardando: "Aguardando", pendente: "Pendente",
    planejando: "Planejando", rodando: "Trabalhando", executando: "Trabalhando",
    trabalhando: "Trabalhando", pausado: "Pausado", pausada: "Pausado",
    concluido: "Concluído", concluida: "Concluído", finalizado: "Concluído", pronto: "Pronto",
    erro: "Erro", falhou: "Falhou", cancelado: "Cancelado", cancelada: "Cancelado",
    revisando: "Revisando", integrando: "Integrando", integrado: "Integrado",
  };
  const normStatus = (s) => String(s || "").toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").trim();
  function statusLabel(s) {
    const n = normStatus(s);
    if (!n) return "—";
    return STATUS_LABEL[n] || n.replace(/[-_]+/g, " ").replace(/^./, (c) => c.toUpperCase());
  }
  const isTerminal = (s) => /conclu|finaliz|pronto|erro|falh|cancel|integrado|done|finished|failed/.test(normStatus(s));
  const isPaused = (s) => /paus/.test(normStatus(s));
  const isRunning = (s) => !!s && !isTerminal(s) && normStatus(s) !== "aguardando-inicio";
  function statusChip(s) {
    const n = normStatus(s);
    const cls = isTerminal(s) ? (/erro|falh|cancel/.test(n) ? "bad" : "ok")
      : isPaused(s) || n === "aguardando-inicio" ? "warn" : "";
    const dot = isTerminal(s) ? (/erro|falh|cancel/.test(n) ? "bad" : "ok")
      : isRunning(s) && !isPaused(s) ? "running" : "";
    return `<span class="p2-chip ${cls}"><span class="p2-status-dot ${dot}"></span>${cls === "ok" ? ic("check", "sm") : cls === "bad" ? ic("alert", "sm") : cls === "warn" ? ic("clock", "sm") : ""}${esc(statusLabel(s))}</span>`;
  }
  function sortedRuns() {
    return [...runs()].sort((a, b) => String(b.createdAt || "").localeCompare(String(a.createdAt || "")));
  }
  function currentRun() {
    const fromState = runs().find((r) => r.id === S.activeRunId);
    if (fromState) { S.runSnapshot = fromState; return fromState; }
    if (S.runSnapshot && S.runSnapshot.id === S.activeRunId) return S.runSnapshot;
    return null;
  }
  function toast(msg, isErr = false) {
    let box = document.querySelector(".p2-toasts");
    if (!box) { box = document.createElement("div"); box.className = "p2-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "p2-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span class="p2-grow"></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 7000 : 4200);
  }
  const loadingHtml = (label = "Carregando…") => `<div class="p2-loading"><span class="spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;
  function errorHtml(e) {
    return `<div class="p2-error" role="alert"><b>${ic("alert", "sm")}<span>Não deu pra carregar</span></b>
      <p>${esc(errMsg(e))}</p><button type="button" class="p2-btn small" data-p2-retry>${ic("refresh", "sm")}<span>Tentar de novo</span></button></div>`;
  }
  function emptyHtml(iconName, title, text) {
    return `<div class="p2-empty">${ic(iconName)}<b>${esc(title)}</b><p>${esc(text)}</p></div>`;
  }
  /* Confirmação própria (Promise<boolean>) — sem confirm() nativo. */
  function confirmModal({ title, text, confirmLabel = "Confirmar", danger = false, icon = "alert" }) {
    return new Promise((resolve) => {
      const back = document.createElement("div");
      back.className = "p2-modal-back";
      back.innerHTML = `<div class="p2-modal" role="alertdialog" aria-modal="true" aria-label="${esc(title)}">
        <h3>${ic(icon)}<span>${esc(title)}</span></h3>
        <p class="p2-modal-sub">${esc(text)}</p>
        <div class="p2-modal-foot">
          <button type="button" class="p2-btn" data-p2-cancel>Voltar</button>
          <button type="button" class="p2-btn ${danger ? "danger" : "primary"}" data-p2-ok>${esc(confirmLabel)}</button>
        </div></div>`;
      document.body.appendChild(back);
      const done = (v) => { back.remove(); document.removeEventListener("keydown", onKey, true); resolve(v); };
      const onKey = (e) => {
        if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); done(false); }
        if (e.key === "Enter" && document.activeElement === back.querySelector("[data-p2-ok]")) { e.preventDefault(); done(true); }
      };
      document.addEventListener("keydown", onKey, true);
      back.addEventListener("mousedown", (e) => { if (e.target === back) done(false); });
      back.querySelector("[data-p2-cancel]").onclick = () => done(false);
      back.querySelector("[data-p2-ok]").onclick = () => done(true);
      setTimeout(() => back.querySelector("[data-p2-cancel]")?.focus(), 30);
    });
  }
  async function withBusy(key, fn) {
    if (S.busy[key]) return;
    S.busy[key] = true;
    try { return await fn(); }
    finally { S.busy[key] = false; }
  }

  /* ---------------- selects (modelo / assistente / esforço) ---------------- */
  const modelValue = (provider, model) => `${provider || ""}\u0001${model || ""}`;
  function parseModelValue(v) {
    const i = String(v || "").indexOf("\u0001");
    return i < 0 ? { provider: "", model: String(v || "") }
      : { provider: v.slice(0, i), model: v.slice(i + 1) };
  }
  /* Agrupado por provedor, só com os models do state (Free-Models/conectados). */
  function modelSelectHtml(provider, model, attrs = "") {
    const list = models();
    const groups = new Map();
    for (const m of list) {
      const g = m.providerName || m.provider || "Modelos";
      if (!groups.has(g)) groups.set(g, []);
      groups.get(g).push(m);
    }
    let found = false;
    let html = `<select class="p2-select" ${attrs}>`;
    if (!list.length) html += `<option value="">Nenhum modelo disponível</option>`;
    for (const [g, items] of groups) {
      html += `<optgroup label="${esc(g)}">`;
      for (const m of items) {
        const sel = m.provider === provider && m.id === model;
        if (sel) found = true;
        const suffix = [m.local ? "local" : "", m.ready === false ? "precisa de chave" : ""].filter(Boolean).join(" · ");
        html += `<option value="${esc(modelValue(m.provider, m.id))}"${sel ? " selected" : ""}${m.ready === false ? " disabled" : ""}>${esc(m.name || m.id)}${suffix ? ` (${esc(suffix)})` : ""}</option>`;
      }
      html += `</optgroup>`;
    }
    if (!found && model) {
      html += `<optgroup label="Atual"><option value="${esc(modelValue(provider, model))}" selected>${esc(model)} (não está na lista atual)</option></optgroup>`;
    }
    return html + `</select>`;
  }
  function assistantSelectHtml(selected, attrs = "") {
    const groups = new Map();
    for (const a of assistants()) {
      const g = a.category || "Assistentes";
      if (!groups.has(g)) groups.set(g, []);
      groups.get(g).push(a);
    }
    let html = `<select class="p2-select" ${attrs}><option value=""${!selected ? " selected" : ""}>Nenhum</option>`;
    for (const [g, items] of groups) {
      html += `<optgroup label="${esc(g)}">` + items.map((a) =>
        `<option value="${esc(a.id)}"${a.id === selected ? " selected" : ""}>${esc(a.name || a.id)}</option>`).join("") + `</optgroup>`;
    }
    if (selected && !assistants().some((a) => a.id === selected)) {
      html += `<option value="${esc(selected)}" selected>${esc(selected)} (não está na lista atual)</option>`;
    }
    return html + `</select>`;
  }
  function effortSelectHtml(selected, attrs = "") {
    const list = efforts();
    const cur = list.includes(selected) ? selected : (list.includes("medium") ? "medium" : list[0]);
    return `<select class="p2-select" ${attrs}>` + list.map((e) =>
      `<option value="${esc(e)}"${e === cur ? " selected" : ""}>${esc(e)}</option>`).join("") + `</select>`;
  }

  /* ---------------- rascunho da configuração ---------------- */
  function applyStateDefaults() {
    if (!S.data) return;
    if (!S.draftTouched) {
      if (!S.draft.mainDir && S.data.mainDir) S.draft.mainDir = S.data.mainDir;
      const ready = models().filter((m) => m.ready !== false);
      const pick = ready[0] || models()[0];
      if (pick) for (const s of S.draft.slots) if (!s.model) { s.provider = pick.provider; s.model = pick.id; }
    }
    if (!S.activeRunId) {
      const latest = sortedRuns()[0];
      if (latest) { S.activeRunId = latest.id; S.runSnapshot = latest; }
    }
  }
  function draftConfig() {
    const d = S.draft;
    const groups = folderGroups(d.slots);
    return {
      id: d.id || "", name: d.name.trim(), mainDir: d.mainDir.trim(),
      leaderSlotId: d.leaderSlotId, maxFolders: maxModels(), maxSlots: maxModels(), maxModels: maxModels(),
      slots: d.slots.map((s, i) => ({
        id: s.id, name: s.name.trim(), role: s.role.trim(), dir: s.dir.trim(),
        create: !!s.create, provider: s.provider || "", model: s.model || "",
        assistant: s.assistant || "", effort: s.effort || "medium",
        /* tom é da pasta: colegas na mesma pasta salvam o mesmo tom */
        color: safeColor((groups.bySlotId.get(s.id) || {}).first?.color ?? s.color,
          (groups.bySlotId.get(s.id) || {}).firstIndex ?? i),
      })),
    };
  }
  function validateDraft({ needTask = false } = {}) {
    const errs = [];
    const d = S.draft;
    if (!d.mainDir.trim()) errs.push("Informe a pasta principal do projeto.");
    if (d.slots.length < 2) errs.push("O Modo Projeto v2 precisa de pelo menos 2 modelos (eles podem dividir a mesma pasta).");
    if (d.slots.length > maxModels()) errs.push(`Máximo de ${maxModels()} modelos por projeto (o teto é de modelos, não de pastas).`);
    /* Pastas iguais NÃO são erro: vários modelos podem dividir a mesma
       pasta (coordenam pelo chat + trava de arquivo no servidor). */
    d.slots.forEach((s, i) => {
      const label = `${s.name.trim() || `Pasta ${i + 1}`} · ${modelNameOf(s)}`;
      if (!s.name.trim()) errs.push(`O modelo ${i + 1} precisa do nome da pasta onde ele trabalha.`);
      if (!s.dir.trim()) errs.push(`"${label}": informe o caminho da pasta.`);
      if (!s.model) errs.push(`"${label}": escolha um modelo.`);
    });
    if (!d.slots.some((s) => s.id === d.leaderSlotId)) errs.push("Escolha qual modelo é o líder.");
    if (needTask && !S.task.trim()) errs.push("Escreva a tarefa geral pra equipe.");
    return errs;
  }
  function loadConfigIntoDraft(cfg) {
    const slots = (Array.isArray(cfg.slots) ? cfg.slots : []).map((s, i) => ({
      id: s.id || newSlotId(), name: s.name || `Pasta ${i + 1}`, role: s.role || "",
      dir: s.dir || "", create: !!s.create, provider: s.provider || "", model: s.model || "",
      assistant: s.assistant || "", effort: s.effort || "medium", color: safeColor(s.color, i),
    }));
    while (slots.length < 2) slots.push(blankSlot(slots.length));
    S.draft = {
      id: cfg.id || "", name: cfg.name || "", mainDir: cfg.mainDir || "",
      leaderSlotId: slots.some((s) => s.id === cfg.leaderSlotId) ? cfg.leaderSlotId : slots[0].id,
      maxFolders: cfg.maxSlots || cfg.maxModels || cfg.maxFolders || 0,
      maxSlots: cfg.maxSlots || cfg.maxModels || cfg.maxFolders || 0, slots,
    };
    S.draftTouched = true;
    S.planRun = null;
  }

  /* ---------------- aba Montar ---------------- */
  function slotFormHtml(s, i, groups) {
    const isLeader = S.draft.leaderSlotId === s.id;
    const info = groups ? groups.bySlotId.get(s.id) : null;
    const shared = !!(info && info.count > 1);
    /* Tom/padrão são da PASTA: colegas na mesma pasta compartilham os do
       primeiro slot dela; quem distingue cada cartão é a etiqueta do modelo. */
    const color = safeColor(info ? info.first.color : s.color, info ? info.firstIndex : i);
    const pattern = slotPattern(info ? info.firstIndex : i);
    const atCap = S.draft.slots.length >= maxModels();
    return `<div class="p2-card p2-slot${shared ? " p2-shared" : ""}" data-p2-slot-card="${esc(s.id)}" data-p2-pattern="${pattern}" data-p2-shared="${shared ? "1" : "0"}" style="--p2-slot-color:${esc(color)}">
      <div class="p2-slot-head">
        <span class="p2-avatar" data-p2-avatar style="${avatarStyle(color)}">${esc(initials(s.name))}</span>
        <span class="p2-slot-name" data-p2-slot-title>${esc(s.name || `Pasta ${i + 1}`)}</span>
        ${sharedBadgeHtml(info)}
        ${isLeader ? `<span class="p2-leader-badge">${ic("star")}Líder</span>` : ""}
      </div>
      <div class="p2-model-tag-row">
        <span class="p2-chip p2-model-tag" data-p2-model-tag>${ic("bot", "sm")}modelo: ${esc(modelNameOf(s))}</span>
        ${shared ? `<span class="p2-chip">modelo ${info.ordinal} de ${info.count} nesta pasta</span>` : ""}
      </div>
      ${colleaguesHtml(info, s)}
      <div class="p2-form-grid">
        <div><label class="p2-label">Nome da pasta</label>
          <input class="p2-input" type="text" autocomplete="off" placeholder="Ex.: Frontend"
            data-p2-field="name" data-p2-slot="${esc(s.id)}" value="${esc(s.name)}"></div>
        <div><label class="p2-label">Papel deste modelo</label>
          <input class="p2-input" type="text" autocomplete="off" placeholder="Ex.: cuida da interface"
            data-p2-field="role" data-p2-slot="${esc(s.id)}" value="${esc(s.role)}"></div>
      </div>
      <label class="p2-label">Caminho da pasta${shared ? " (compartilhada — editar aqui atualiza os colegas)" : ""}</label>
      <div class="p2-dir-row">
        <input class="p2-input p2-mono" type="text" autocomplete="off" spellcheck="false"
          placeholder="Ex.: C:\\projetos\\meu-app\\frontend"
          data-p2-field="dir" data-p2-slot="${esc(s.id)}" value="${esc(s.dir)}">
        <label class="p2-check"><input type="checkbox" data-p2-field="create" data-p2-slot="${esc(s.id)}"${s.create ? " checked" : ""}><span>Criar nova</span></label>
      </div>
      <label class="p2-label">Modelo</label>
      ${modelSelectHtml(s.provider, s.model, `data-p2-field="model" data-p2-slot="${esc(s.id)}"`)}
      <div class="p2-form-grid">
        <div><label class="p2-label">Assistente (opcional)</label>
          ${assistantSelectHtml(s.assistant, `data-p2-field="assistant" data-p2-slot="${esc(s.id)}"`)}</div>
        <div><label class="p2-label">Esforço</label>
          ${effortSelectHtml(s.effort, `data-p2-field="effort" data-p2-slot="${esc(s.id)}"`)}</div>
      </div>
      <div class="p2-slot-foot">
        <button type="button" class="p2-btn small" data-p2-add-model-here="${esc(s.id)}"
          ${atCap ? `disabled title="Teto de ${maxModels()} modelos atingido"` : `title="Outro modelo trabalhando nesta mesma pasta, com papel e esforço próprios"`}>${ic("plus", "sm")}<span>Adicionar modelo nesta pasta</span></button>
        <label class="p2-color-field" title="Tom da pasta — só tons de cinza: qualquer cor escolhida vira o cinza de mesma luminosidade"><input type="color" data-p2-field="color" data-p2-slot="${esc(s.id)}" value="${esc(color)}"><span>Tom da pasta</span></label>
        <label class="p2-radio"><input type="radio" name="p2-leader" data-p2-leader="${esc(s.id)}"${isLeader ? " checked" : ""}><span>É o líder</span></label>
        <span class="p2-spacer"></span>
        <button type="button" class="p2-btn small danger" data-p2-remove-slot="${esc(s.id)}"
          ${S.draft.slots.length <= 2 ? "disabled title=\"Mínimo de 2 modelos\"" : ""}>${ic("trash", "sm")}<span>Remover modelo</span></button>
      </div>
    </div>`;
  }
  function savedConfigsHtml() {
    const list = configs();
    if (!list.length) return `<p class="p2-hint">Nenhuma configuração salva ainda. Monte os modelos e as pastas acima e aperte "Salvar configuração".</p>`;
    return `<div class="p2-saved">` + list.map((c) => {
      const slots = Array.isArray(c.slots) ? c.slots : [];
      const leader = slots.find((s) => s.id === c.leaderSlotId);
      const groups = folderGroups(slots);
      const folderChips = [];
      const seenKeys = new Set();
      slots.forEach((s, i) => {
        const info = groups.bySlotId.get(s.id);
        if (!info || seenKeys.has(info.key)) return;
        seenKeys.add(info.key);
        const label = info.count > 1
          ? `${s.name || `Pasta ${i + 1}`} — mesma pasta · ${info.count} modelos (${info.members.map((m) => modelNameOf(m)).join(" + ")})`
          : `${s.name || `Pasta ${i + 1}`} · ${modelNameOf(s)}`;
        folderChips.push(`<span class="p2-chip${info.count > 1 ? " p2-shared-badge" : ""}"><span class="p2-chip-dot" data-p2-pattern="${slotPattern(info.firstIndex)}" style="background-color:${esc(safeColor(info.first.color, info.firstIndex))}"></span>${esc(label)}</span>`);
      });
      return `<div class="p2-card p2-saved-card">
        <b>${esc(c.name || "Sem nome")}</b>
        <span class="p2-saved-meta">${esc(c.mainDir || "sem pasta principal")}<br>
        ${esc(countsLabel(slots))}${leader ? ` · líder: ${esc(leader.name || "")} · ${esc(modelNameOf(leader))}` : ""}</span>
        <span class="p2-files">${folderChips.join("")}</span>
        <div class="p2-row">
          <button type="button" class="p2-btn small" data-p2-load-config="${esc(c.id)}">${ic("folder", "sm")}<span>Carregar</span></button>
          <button type="button" class="p2-btn small danger" data-p2-delete-config="${esc(c.id)}">${ic("trash", "sm")}<span>Apagar</span></button>
        </div>
      </div>`;
    }).join("") + `</div>`;
  }
  function renderMontar(body) {
    const d = S.draft;
    const noModels = S.data && !models().length;
    body.innerHTML = `
      ${S.stateErr ? `<div class="p2-note danger" style="margin-bottom:16px">${ic("alert")}<span><b>Servidor do Projeto v2 não respondeu.</b> ${esc(errMsg(S.stateErr))}</span></div>` : ""}
      ${noModels ? `<div class="p2-note warn" style="margin-bottom:16px">${ic("alert")}<span>Nenhum modelo disponível agora. Os Free-Models aparecem aqui sozinhos; outros provedores entram depois de conectar em <b>Configurações → API Keys</b>.</span></div>` : ""}
      <div class="p2-form-grid">
        <div><label class="p2-label" for="p2-config-name">Nome da configuração</label>
          <input class="p2-input" id="p2-config-name" type="text" autocomplete="off" placeholder="Ex.: Meu app — front + back" value="${esc(d.name)}"></div>
        <div><label class="p2-label" for="p2-main-dir">Pasta principal do projeto</label>
          <input class="p2-input p2-mono" id="p2-main-dir" type="text" autocomplete="off" spellcheck="false"
            placeholder="Ex.: C:\\projetos\\meu-app" value="${esc(d.mainDir)}"></div>
      </div>
      <p class="p2-hint">Cada cartão abaixo é um <b>modelo</b> trabalhando numa pasta. A pasta principal é onde o resultado integrado entra no fim.</p>
      <div class="p2-section">
        <h3 class="p2-section-title">${ic("folders", "sm")}<span>Modelos e pastas da equipe (${esc(countsLabel(d.slots))} · teto de ${maxModels()} modelos)</span></h3>
        <p class="p2-hint">Mínimo <b>2 modelos</b> — eles podem dividir a mesma pasta — e no máximo <b>${maxModels()} modelos</b> (o teto é de modelos, não de pastas). Use <b>"Adicionar modelo nesta pasta"</b> num cartão pra outro modelo trabalhar na mesma pasta, com papel, assistente e esforço próprios; o mesmo modelo também pode estar em várias pastas. Modelos na mesma pasta <b>coordenam pelo chat</b> e a <b>trava de arquivo</b> evita que pisem no mesmo arquivo. O líder divide a tarefa, coordena pelo chat e revisa o trabalho dos outros. Cada pasta se distingue por <b>tom de cinza + padrão + nome</b> (compartilhados pelos colegas dela) e cada modelo pela sua etiqueta.</p>
        <div class="p2-slots" data-p2-slots>${(() => { const groups = folderGroups(d.slots); return d.slots.map((s, i) => slotFormHtml(s, i, groups)).join(""); })()}</div>
        <div class="p2-row" style="margin-top:14px">
          <button type="button" class="p2-btn" data-p2-add-slot ${d.slots.length >= maxModels() ? `disabled title="Teto de ${maxModels()} modelos atingido"` : ""}>${ic("plus", "sm")}<span>Adicionar pasta (novo modelo)</span></button>
          <button type="button" class="p2-btn" data-p2-save-config>${ic("save", "sm")}<span>Salvar configuração</span></button>
          <button type="button" class="p2-btn" data-p2-new-config>${ic("refresh", "sm")}<span>Começar do zero</span></button>
        </div>
        <div data-p2-form-error></div>
      </div>
      <div class="p2-section">
        <h3 class="p2-section-title">${ic("list", "sm")}<span>Configurações salvas</span></h3>
        <div data-p2-saved>${savedConfigsHtml()}</div>
      </div>
      <div class="p2-section">
        <h3 class="p2-section-title">${ic("spark", "sm")}<span>Tarefa geral</span></h3>
        <p class="p2-hint" style="margin:0 0 10px">Descreva o objetivo inteiro. Você pode pedir pro líder dividir entre os modelos (quem divide a pasta combina pelo chat quem faz o quê) e revisar a divisão antes de começar, ou começar direto.</p>
        <textarea class="p2-textarea" id="p2-task" rows="4" placeholder="Ex.: criar um site completo de lista de tarefas, com visual bonito, salvando no navegador e com testes">${esc(S.task)}</textarea>
        <label class="p2-check"><input type="checkbox" id="p2-background"${S.background ? " checked" : ""}><span>Rodar em segundo plano (posso fechar esta tela e voltar depois)</span></label>
        <div class="p2-row" style="margin-top:10px">
          <button type="button" class="p2-btn primary" data-p2-plan>${ic("users", "sm")}<span>Pedir divisão ao líder</span></button>
          <button type="button" class="p2-btn" data-p2-run-direct>${ic("play", "sm")}<span>Começar direto</span></button>
        </div>
        <div data-p2-task-error></div>
      </div>`;
    bindMontar(body);
  }
  function formError(body, errs) {
    const box = body.querySelector("[data-p2-task-error]") || body.querySelector("[data-p2-form-error]");
    if (box) box.innerHTML = errs.length
      ? `<div class="p2-note danger" style="margin-top:14px" role="alert">${ic("alert")}<span>${errs.map(esc).join("<br>")}</span></div>` : "";
    return !errs.length;
  }
  function bindMontar(body) {
    body.querySelector("#p2-config-name").addEventListener("input", (e) => { S.draft.name = e.target.value; S.draftTouched = true; });
    body.querySelector("#p2-main-dir").addEventListener("input", (e) => { S.draft.mainDir = e.target.value; S.draftTouched = true; });
    body.querySelector("#p2-task").addEventListener("input", (e) => { S.task = e.target.value; });
    body.querySelector("#p2-background").addEventListener("change", (e) => { S.background = e.target.checked; });

    const slotsBox = body.querySelector("[data-p2-slots]");
    const onField = (e) => {
      const el = e.target.closest("[data-p2-field]");
      if (!el) return;
      const slot = S.draft.slots.find((s) => s.id === el.dataset.p2Slot);
      if (!slot) return;
      S.draftTouched = true;
      const field = el.dataset.p2Field;
      /* Colegas da mesma pasta ANTES da edição: nome/caminho/criar/tom
         são da pasta, então editar num cartão atualiza os colegas (senão
         o grupo se desfaz sem querer). Papel/modelo/assistente/esforço
         são de cada modelo e não sincronizam. */
      const prevKey = dirKey(slot.dir);
      const colleagues = prevKey
        ? S.draft.slots.filter((x) => x.id !== slot.id && dirKey(x.dir) === prevKey) : [];
      if (field === "create") slot.create = el.checked;
      else if (field === "model") { const p = parseModelValue(el.value); slot.provider = p.provider; slot.model = p.model; }
      else slot[field] = el.value;
      if (["name", "dir", "create"].includes(field)) {
        for (const other of colleagues) {
          other.name = slot.name; other.dir = slot.dir; other.create = slot.create;
          const card = slotsBox.querySelector(`[data-p2-slot-card="${CSS.escape(other.id)}"]`);
          if (!card) continue;
          const set = (f, v) => { const input = card.querySelector(`[data-p2-field="${f}"]`); if (input) { if (f === "create") input.checked = !!v; else input.value = v; } };
          set("name", other.name); set("dir", other.dir); set("create", other.create);
          const t = card.querySelector("[data-p2-slot-title]");
          const av = card.querySelector("[data-p2-avatar]");
          if (t) t.textContent = other.name || "Pasta";
          if (av) av.textContent = initials(other.name);
        }
      }
      if (field === "name") {
        const card = el.closest("[data-p2-slot-card]");
        const title = card && card.querySelector("[data-p2-slot-title]");
        const avatar = card && card.querySelector("[data-p2-avatar]");
        if (title) title.textContent = slot.name || "Pasta";
        if (avatar) avatar.textContent = initials(slot.name);
      }
      if (field === "model") {
        const card = el.closest("[data-p2-slot-card]");
        const tag = card && card.querySelector("[data-p2-model-tag]");
        if (tag) tag.innerHTML = `${ic("bot", "sm")}modelo: ${esc(modelNameOf(slot))}`;
      }
      if (field === "color") {
        const idx = S.draft.slots.findIndex((x) => x.id === slot.id);
        el.value = safeColor(el.value, idx); // força tom de cinza ao escolher
        slot.color = el.value;
        for (const member of [slot, ...colleagues]) {
          member.color = el.value;
          const card = slotsBox.querySelector(`[data-p2-slot-card="${CSS.escape(member.id)}"]`);
          if (!card) continue;
          card.style.setProperty("--p2-slot-color", el.value);
          const av = card.querySelector("[data-p2-avatar]");
          if (av) { av.style.setProperty("--p2-slot-color", el.value); av.style.color = avatarText(el.value); }
          const picker = card.querySelector('[data-p2-field="color"]');
          if (picker && picker !== el) picker.value = el.value;
        }
      }
    };
    slotsBox.addEventListener("input", onField);
    slotsBox.addEventListener("change", (e) => {
      const radio = e.target.closest("[data-p2-leader]");
      if (radio) {
        S.draft.leaderSlotId = radio.dataset.p2Leader;
        S.draftTouched = true;
        render(); // atualiza o selo de líder sem perder o rascunho
        return;
      }
      onField(e);
    });
    slotsBox.addEventListener("click", (e) => {
      const addHere = e.target.closest("[data-p2-add-model-here]");
      if (addHere && !addHere.disabled) {
        if (S.draft.slots.length >= maxModels()) return;
        const source = S.draft.slots.find((s) => s.id === addHere.dataset.p2AddModelHere);
        if (!source) return;
        /* Novo slot na MESMA pasta: mesmo nome/caminho/tom, papel,
           assistente e esforço próprios (removível como qualquer slot).
           Modelo sugerido: outro pronto, se houver; senão o mesmo. */
        const slot = blankSlot(S.draft.slots.length);
        slot.name = source.name; slot.dir = source.dir; slot.create = !!source.create;
        slot.color = source.color; slot.role = ""; slot.assistant = "";
        slot.effort = source.effort || "medium";
        const other = models().find((m) => m.ready !== false &&
          !(m.provider === source.provider && m.id === source.model));
        const pick = other || models().find((m) => m.provider === source.provider && m.id === source.model) ||
          models().find((m) => m.ready !== false) || models()[0];
        if (pick) { slot.provider = pick.provider; slot.model = pick.id; }
        else { slot.provider = source.provider; slot.model = source.model; }
        const key = dirKey(source.dir);
        let insertAt = S.draft.slots.indexOf(source) + 1;
        if (key) S.draft.slots.forEach((x, i) => { if (dirKey(x.dir) === key) insertAt = i + 1; });
        S.draft.slots.splice(insertAt, 0, slot);
        S.draftTouched = true;
        render();
        toast(`Modelo adicionado na pasta "${source.name || "sem nome"}": agora são ${countsLabel(S.draft.slots)}. Dê um papel pra ele.`);
        return;
      }
      const btn = e.target.closest("[data-p2-remove-slot]");
      if (!btn || btn.disabled) return;
      const id = btn.dataset.p2RemoveSlot;
      S.draft.slots = S.draft.slots.filter((s) => s.id !== id);
      if (S.draft.leaderSlotId === id && S.draft.slots.length) S.draft.leaderSlotId = S.draft.slots[0].id;
      S.draftTouched = true;
      render();
    });

    body.querySelector("[data-p2-add-slot]").onclick = () => {
      if (S.draft.slots.length >= maxModels()) return;
      const slot = blankSlot(S.draft.slots.length);
      slot.name = `Pasta ${folderGroups(S.draft.slots).folderCount + 1}`;
      const ready = models().find((m) => m.ready !== false) || models()[0];
      if (ready) { slot.provider = ready.provider; slot.model = ready.id; }
      if (S.draft.mainDir.trim()) slot.dir = S.draft.mainDir.trim().replace(/[\\/]+$/, "") + "\\" + slot.name.toLowerCase().replace(/\s+/g, "-");
      S.draft.slots.push(slot);
      S.draftTouched = true;
      render();
    };
    body.querySelector("[data-p2-new-config]").onclick = async () => {
      if (S.draftTouched && !(await confirmModal({
        title: "Começar do zero?", icon: "refresh", confirmLabel: "Limpar",
        text: "O rascunho atual da tela será limpo. Configurações já salvas continuam guardadas.",
      }))) return;
      S.draft = blankDraft(); S.draftTouched = false; S.task = ""; S.planRun = null;
      applyStateDefaults();
      render();
    };
    body.querySelector("[data-p2-save-config]").onclick = (e) => saveConfig(body, e.currentTarget);
    body.querySelector("[data-p2-plan]").onclick = (e) => requestPlan(body, e.currentTarget);
    body.querySelector("[data-p2-run-direct]").onclick = (e) => startDirect(body, e.currentTarget);
    body.querySelector("[data-p2-saved]").addEventListener("click", async (e) => {
      const load = e.target.closest("[data-p2-load-config]");
      const del = e.target.closest("[data-p2-delete-config]");
      if (load) {
        const cfg = configs().find((c) => c.id === load.dataset.p2LoadConfig);
        if (cfg) { loadConfigIntoDraft(cfg); render(); toast(`Configuração "${cfg.name || "sem nome"}" carregada.`); }
      }
      if (del) {
        const cfg = configs().find((c) => c.id === del.dataset.p2DeleteConfig);
        if (!(await confirmModal({
          title: "Apagar configuração?", icon: "trash", danger: true, confirmLabel: "Apagar",
          text: `"${(cfg && cfg.name) || "Sem nome"}" sai da lista de salvas. Os modelos, as pastas e os arquivos do projeto não são tocados.`,
        }))) return;
        await withBusy("config-delete", async () => {
          try {
            await api("/api/projeto2/config/delete", { id: del.dataset.p2DeleteConfig });
            if (S.draft.id === del.dataset.p2DeleteConfig) S.draft.id = "";
            toast("Configuração apagada.");
            await refresh({ silent: true });
            render();
          } catch (err) { toast(errMsg(err), true); }
        });
      }
    });
  }
  function setBtnBusy(btn, busy, label) {
    if (!btn) return;
    if (busy) { btn.dataset.p2Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.p2Html) btn.innerHTML = btn.dataset.p2Html; }
  }
  async function saveConfig(body, btn) {
    if (!formError(body, validateDraft())) return;
    await withBusy("config-save", async () => {
      setBtnBusy(btn, true, "Salvando…");
      try {
        const data = await api("/api/projeto2/config/save", { config: draftConfig() });
        if (data.config) loadConfigIntoDraft(data.config);
        toast("Configuração salva.");
        await refresh({ silent: true });
        render();
      } catch (err) { toast(errMsg(err), true); }
      finally { setBtnBusy(btn, false); }
    });
  }
  async function requestPlan(body, btn) {
    if (!formError(body, validateDraft({ needTask: true }))) return;
    await withBusy("plan", async () => {
      setBtnBusy(btn, true, "Líder dividindo…");
      try {
        const data = await api("/api/projeto2/plan", { config: draftConfig(), task: S.task.trim() });
        if (!data.run) throw new Error("O servidor não devolveu a divisão da líder. Tente de novo.");
        S.planRun = data.run;
        S.activeRunId = data.run.id;
        S.runSnapshot = data.run;
        S.tab = "divisao";
        toast(`Divisão pronta (${countsLabel(S.draft.slots)}). Revise a parte de cada modelo e aperte Começar.`);
        render();
        refresh({ silent: true }).catch(() => {});
      } catch (err) { toast(errMsg(err), true); }
      finally { setBtnBusy(btn, false); }
    });
  }
  async function startDirect(body, btn) {
    if (!formError(body, validateDraft({ needTask: true }))) return;
    await withBusy("run-direct", async () => {
      setBtnBusy(btn, true, "Começando…");
      try {
        const data = await api("/api/projeto2/run", { config: draftConfig(), task: S.task.trim(), background: S.background });
        if (data.run) { S.activeRunId = data.run.id; S.runSnapshot = data.run; }
        S.planRun = null;
        S.tab = "execucao";
        toast(S.background ? "Equipe trabalhando em segundo plano." : "Equipe trabalhando.");
        render();
        refresh({ silent: true }).catch(() => {});
      } catch (err) { toast(errMsg(err), true); }
      finally { setBtnBusy(btn, false); }
    });
  }

  /* ---------------- aba Divisão (assignments editáveis) ---------------- */
  function renderDivisao(body) {
    const run = S.planRun;
    if (!run) {
      body.innerHTML = emptyHtml("users", "Nenhuma divisão ainda",
        "Na aba Montar, escreva a tarefa geral e aperte \"Pedir divisão ao líder\". A parte de cada modelo aparece aqui pra você revisar e editar antes de começar.")
        + `<div class="p2-row" style="justify-content:center;margin-top:16px"><button type="button" class="p2-btn primary" data-p2-goto-montar>${ic("folders", "sm")}<span>Ir pra Montar</span></button></div>`;
      body.querySelector("[data-p2-goto-montar]").onclick = () => { S.tab = "montar"; render(); };
      return;
    }
    const slots = Array.isArray(run.slots) ? run.slots : [];
    const groups = folderGroups(slots);
    body.innerHTML = `
      <div class="p2-row" style="align-items:flex-start">
        <div class="p2-grow">
          <h3 class="p2-section-title">${ic("users", "sm")}<span>${esc(run.name || "Divisão do líder")}</span></h3>
          <p class="p2-hint" style="margin:0">${esc(run.task || S.task)}</p>
          <p class="p2-hint" style="margin-top:6px">${esc(countsLabel(slots))}</p>
        </div>
        ${statusChip(run.status)}
      </div>
      <p class="p2-hint" style="margin-top:12px">Edite a parte de cada modelo se quiser. Ao apertar Começar, cada modelo trabalha na pasta dele — quem divide a pasta coordena pelo chat, com a trava de arquivo evitando pisar no mesmo arquivo — e a equipe conversa na aba Execução.</p>
      <div class="p2-assign">
        ${slots.map((s, i) => {
          const info = groups.bySlotId.get(s.id);
          const shared = !!(info && info.count > 1);
          const color = safeColor(info ? info.first.color : s.color, info ? info.firstIndex : i);
          const isLeader = run.leaderSlotId === s.id;
          return `<div class="p2-card p2-assign-card${shared ? " p2-shared" : ""}" data-p2-pattern="${slotPattern(info ? info.firstIndex : i)}" data-p2-shared="${shared ? "1" : "0"}" style="--p2-slot-color:${esc(color)}">
            <div class="p2-slot-head">
              <span class="p2-avatar" style="${avatarStyle(color)}">${esc(initials(s.name))}</span>
              <span class="p2-slot-name">${esc(s.name || `Pasta ${i + 1}`)}</span>
              ${sharedBadgeHtml(info)}
              ${isLeader ? `<span class="p2-leader-badge">${ic("star")}Líder</span>` : ""}
              <span class="p2-chip p2-model-tag">${ic("bot", "sm")}modelo: ${esc(modelNameOf(s))}</span>
            </div>
            ${s.role ? `<p class="p2-hint" style="margin:2px 0 0">${esc(s.role)}</p>` : ""}
            ${colleaguesHtml(info, s)}
            <label class="p2-label">Parte deste modelo</label>
            <textarea class="p2-textarea" rows="4" data-p2-assignment="${esc(s.id)}"
              placeholder="O que este modelo deve fazer na pasta dele">${esc(s.assignment || "")}</textarea>
            ${s.dir ? `<p class="p2-hint p2-mono">${esc(s.dir)}</p>` : ""}
          </div>`;
        }).join("")}
      </div>
      <label class="p2-check" style="margin-top:14px"><input type="checkbox" id="p2-plan-background"${S.background ? " checked" : ""}><span>Rodar em segundo plano (posso fechar esta tela e voltar depois)</span></label>
      <div class="p2-row" style="margin-top:10px">
        <button type="button" class="p2-btn primary" data-p2-start-plan>${ic("play", "sm")}<span>Começar</span></button>
        <button type="button" class="p2-btn" data-p2-discard-plan>${ic("x", "sm")}<span>Descartar divisão</span></button>
      </div>
      <div data-p2-plan-error></div>`;
    body.querySelector("#p2-plan-background").addEventListener("change", (e) => { S.background = e.target.checked; });
    body.querySelector("[data-p2-discard-plan]").onclick = () => {
      S.planRun = null; S.tab = "montar"; render();
      toast("Divisão descartada. Nada foi executado.");
    };
    body.querySelector("[data-p2-start-plan]").onclick = (e) => startPlanned(body, e.currentTarget);
  }
  async function startPlanned(body, btn) {
    const run = S.planRun;
    if (!run) return;
    const assignments = {};
    body.querySelectorAll("[data-p2-assignment]").forEach((ta) => { assignments[ta.dataset.p2Assignment] = ta.value; });
    await withBusy("run-plan", async () => {
      setBtnBusy(btn, true, "Começando…");
      try {
        const data = await api("/api/projeto2/run", { runId: run.id, assignments, background: S.background });
        if (data.run) { S.activeRunId = data.run.id; S.runSnapshot = data.run; }
        S.planRun = null;
        S.tab = "execucao";
        toast(S.background ? "Equipe trabalhando em segundo plano." : "Equipe trabalhando.");
        render();
        refresh({ silent: true }).catch(() => {});
      } catch (err) {
        const box = body.querySelector("[data-p2-plan-error]");
        if (box) box.innerHTML = `<div class="p2-note danger" style="margin-top:14px" role="alert">${ic("alert")}<span>${esc(errMsg(err))}</span></div>`;
        toast(errMsg(err), true);
      } finally { setBtnBusy(btn, false); }
    });
  }

  /* ---------------- aba Execução (cartões + chat) ---------------- */
  function runPickerHtml() {
    const list = sortedRuns();
    if (!list.length) return "";
    return `<div class="p2-run-picker">
      <div><label class="p2-label" for="p2-run-select">Execução</label>
        <select class="p2-select" id="p2-run-select">${list.map((r) =>
          `<option value="${esc(r.id)}"${r.id === S.activeRunId ? " selected" : ""}>${esc(r.name || r.task || "Execução")} — ${esc(statusLabel(r.status))}${r.createdAt ? ` · ${esc(fmtWhen(r.createdAt))}` : ""}</option>`).join("")}
        </select></div>
      <button type="button" class="p2-btn" data-p2-refresh>${ic("refresh", "sm")}<span>Atualizar</span></button>
    </div>`;
  }
  function execCardHtml(run, s, i, groups) {
    const info = groups ? groups.bySlotId.get(s.id) : null;
    const shared = !!(info && info.count > 1);
    const color = safeColor(info ? info.first.color : s.color, info ? info.firstIndex : i);
    const isLeader = run.leaderSlotId === s.id;
    const changed = Array.isArray(s.changedFiles) ? s.changedFiles : [];
    const touched = Array.isArray(s.touchedFiles) ? s.touchedFiles : [];
    const actual = (s.actualModel && (s.actualModel !== s.model || (s.actualProvider && s.actualProvider !== s.provider)))
      ? `${s.actualProvider ? s.actualProvider + " · " : ""}${s.actualModel}` : "";
    const swapVal = S.swapChoice[s.id];
    const swapParsed = swapVal ? parseModelValue(swapVal) : { provider: s.provider, model: s.model };
    const terminal = isTerminal(run.status);
    return `<div class="p2-card p2-exec-card${shared ? " p2-shared" : ""}" data-p2-pattern="${slotPattern(info ? info.firstIndex : i)}" data-p2-shared="${shared ? "1" : "0"}" style="--p2-slot-color:${esc(color)}">
      <div class="p2-exec-head">
        <span class="p2-avatar" style="${avatarStyle(color)}">${esc(initials(s.name))}</span>
        <span class="p2-exec-name"><b>${esc(s.name || `Pasta ${i + 1}`)} · ${esc(modelNameOf(s))}</b>
          <span>${esc(s.role || "sem papel definido")}</span></span>
        ${sharedBadgeHtml(info)}
        ${isLeader ? `<span class="p2-leader-badge">${ic("star")}Líder</span>` : ""}
        ${statusChip(s.status)}
      </div>
      <div class="p2-exec-meta">
        <span class="p2-chip p2-model-tag">${ic("bot", "sm")}modelo: ${esc(modelNameOf(s))}</span>
        <span class="p2-chip">${ic("folder", "sm")}pasta: ${esc(s.name || `Pasta ${i + 1}`)}</span>
        ${actual ? `<span class="p2-chip warn" title="Modelo que respondeu de fato (fallback)">${ic("swap", "sm")}respondeu: ${esc(actual)}</span>` : ""}
        ${s.assistant ? `<span class="p2-chip">${esc(s.assistant)}</span>` : ""}
        ${s.effort ? `<span class="p2-chip">esforço ${esc(s.effort)}</span>` : ""}
      </div>
      ${s.dir ? `<div class="p2-exec-dir p2-mono">${esc(s.dir)}</div>` : ""}
      ${colleaguesHtml(info, s)}
      ${s.assignment ? `<details><summary>Parte deste modelo</summary><pre class="p2-pre">${esc(s.assignment)}</pre></details>` : ""}
      ${s.lastMessage ? `<p class="p2-exec-last"><b>Última mensagem:</b> ${esc(s.lastMessage)}</p>` : ""}
      ${touched.length ? `<div><p class="p2-hint" style="margin:0 0 7px">Arquivos que este modelo escreveu (${touched.length})</p>
        <span class="p2-files">${touched.map((f) => `<span class="p2-chip">${esc(typeof f === "string" ? f : (f.path || f.name || JSON.stringify(f)))}</span>`).join("")}</span></div>` : ""}
      ${changed.length ? `<div><p class="p2-hint" style="margin:0 0 7px">Arquivos alterados na pasta (${changed.length})</p>
        <span class="p2-files">${changed.map((f) => `<span class="p2-chip">${esc(typeof f === "string" ? f : (f.path || f.name || JSON.stringify(f)))}</span>`).join("")}</span></div>` : ""}
      ${s.result ? `<details${isTerminal(s.status) && !s.error ? " open" : ""}><summary>Resultado</summary><pre class="p2-pre">${esc(s.result)}</pre></details>` : ""}
      ${s.error ? `<div class="p2-exec-error"><b>Erro neste modelo</b>${esc(s.error)}</div>` : ""}
      <div class="p2-swap">
        ${modelSelectHtml(swapParsed.provider, swapParsed.model, `data-p2-swap-select="${esc(s.id)}" aria-label="Novo modelo do slot ${esc(s.name || "pasta")} · ${esc(modelNameOf(s))}"`)}
        <button type="button" class="p2-btn small" data-p2-swap="${esc(s.id)}" ${terminal ? "disabled title=\"Execução encerrada\"" : ""}>${ic("swap", "sm")}<span>Trocar modelo</span></button>
      </div>
    </div>`;
  }
  const KIND_META = {
    mensagem: { label: "Mensagem", icon: "message" },
    ajuda: { label: "Pedido de ajuda", icon: "help" },
    compartilhou: { label: "Compartilhou", icon: "share" },
    revisao: { label: "Revisão", icon: "review" },
    decisao: { label: "Decisão", icon: "decision" },
    sistema: { label: "Sistema", icon: "info" },
    usuario: { label: "Você", icon: "users" },
  };
  function attachmentHtml(att) {
    if (!att) return "";
    const label = typeof att === "string" ? att : (att.name || att.path || att.file || "");
    if (!label) return "";
    return `<span class="p2-msg-attach">${ic("file", "sm")}<span class="p2-mono">${esc(label)}</span></span>`;
  }
  function chatHtml(run) {
    const slots = Array.isArray(run.slots) ? run.slots : [];
    const groups = folderGroups(slots);
    const byId = new Map(slots.map((s, i) => [s.id, { ...s, _i: i, _info: groups.bySlotId.get(s.id) }]));
    const msgs = Array.isArray(run.messages) ? run.messages : [];
    if (!msgs.length) {
      return `<div class="p2-chat-empty">O chat da equipe aparece aqui em tempo real:<br>pedidos de ajuda, arquivos compartilhados, revisões e decisões da líder.</div>`;
    }
    return msgs.map((m) => {
      const kind = normStatus(m.kind) || "mensagem";
      const meta = KIND_META[kind] || { label: statusLabel(m.kind || "mensagem"), icon: "message" };
      const from = byId.get(m.fromId);
      const isUser = kind === "usuario" || m.fromId === "usuario";
      const isSystem = kind === "sistema" || m.fromId === "sistema";
      const color = from ? safeColor(from._info ? from._info.first.color : from.color, from._info ? from._info.firstIndex : from._i) : (isUser ? "var(--accent)" : "var(--panel2)");
      const name = m.fromName || (from && from.name) || (isUser ? "Você" : isSystem ? "Sistema" : "Equipe");
      const fromLabel = from ? `${name} · ${modelNameOf(from)}` : name;
      const toSlot = m.toId ? byId.get(m.toId) : null;
      const to = m.toId ? (toSlot ? `para ${toSlot.name} · ${modelNameOf(toSlot)}` : `para ${m.toId}`) : "para todos";
      const avatar = isSystem ? "" :
        `<span class="p2-avatar small" data-p2-pattern="${slotPattern(from && from._info ? from._info.firstIndex : from ? from._i : 0)}" style="${isUser ? "--p2-slot-color:var(--accent);color:var(--on-accent)" : avatarStyle(color)}">${esc(initials(name))}</span>`;
      return `<div class="p2-msg${isUser ? " user" : ""}${isSystem ? " system" : ""}">
        ${avatar}
        <div class="p2-msg-main">
          <div class="p2-msg-meta"><b>${esc(fromLabel)}</b>
            ${from && from._info && from._info.count > 1 ? `<span class="p2-chip p2-shared-badge" data-p2-shared-badge>mesma pasta · ${from._info.count} modelos</span>` : ""}
            <span class="p2-msg-kind ${esc(kind)}">${ic(meta.icon)}${esc(meta.label)}</span>
            <span>${esc(to)}</span>${m.at ? `<span>${esc(fmtWhen(m.at))}</span>` : ""}</div>
          <div class="p2-msg-text">${esc(m.text || "")}</div>
          ${attachmentHtml(m.attachment)}
        </div>
      </div>`;
    }).join("");
  }
  function renderExecucao(body, { keepChatScroll = false } = {}) {
    const prevList = body.querySelector("[data-p2-chat-list]");
    const prevScroll = prevList ? prevList.scrollTop : 0;
    const wasNearBottom = prevList ? (prevList.scrollHeight - prevList.scrollTop - prevList.clientHeight < 90) : true;
    const activeEl = document.activeElement;
    const chatHadFocus = activeEl && activeEl.id === "p2-chat-input";
    const run = currentRun();
    if (!run) {
      body.innerHTML = runPickerHtml() + emptyHtml("users", "Nenhuma execução ainda",
        "Monte os modelos e as pastas na aba Montar, escreva a tarefa e comece. Os cartões de cada modelo e o chat da equipe aparecem aqui.")
        + `<div class="p2-row" style="justify-content:center;margin-top:16px"><button type="button" class="p2-btn primary" data-p2-goto-montar>${ic("folders", "sm")}<span>Ir pra Montar</span></button></div>`;
      bindRunPicker(body);
      body.querySelector("[data-p2-goto-montar]").onclick = () => { S.tab = "montar"; render(); };
      return;
    }
    const slots = Array.isArray(run.slots) ? run.slots : [];
    const terminal = isTerminal(run.status);
    const paused = isPaused(run.status);
    const waiting = normStatus(run.status) === "aguardando-inicio";
    body.innerHTML = `
      ${runPickerHtml()}
      <div class="p2-row" style="align-items:flex-start">
        <div class="p2-grow">
          <h3 class="p2-section-title">${ic("users", "sm")}<span>${esc(run.name || "Execução da equipe")}</span></h3>
          <p class="p2-hint" style="margin:0">${esc(run.task || "")}</p>
          <p class="p2-hint" style="margin-top:6px">${esc(countsLabel(slots))}</p>
          ${run.mainDir ? `<p class="p2-hint p2-mono" style="margin-top:6px">${esc(run.mainDir)}</p>` : ""}
        </div>
        ${statusChip(run.status)}
      </div>
      <div class="p2-row" style="margin:14px 0 16px">
        ${waiting ? `<button type="button" class="p2-btn primary" data-p2-goto-divisao>${ic("list", "sm")}<span>Revisar divisão e começar</span></button>` : ""}
        ${!terminal && !waiting ? `<button type="button" class="p2-btn" data-p2-pause>${ic(paused ? "play" : "pause", "sm")}<span>${paused ? "Continuar" : "Pausar"}</span></button>` : ""}
        ${!terminal ? `<button type="button" class="p2-btn danger" data-p2-cancel>${ic("stop", "sm")}<span>Cancelar</span></button>` : ""}
        ${terminal ? `<button type="button" class="p2-btn primary" data-p2-goto-integracao>${ic("merge", "sm")}<span>Ver integração</span></button>` : ""}
        ${window.openEmpresa ? `<button type="button" class="p2-btn" data-p2-empresa title="Abrir a Empresa 3D (visão da equipe; a execução do Projeto v2 continua aqui)">${ic("building", "sm")}<span>Empresa 3D</span></button>` : ""}
        <span class="p2-hint" style="margin:0">${terminal
          ? (run.finishedAt ? `Encerrada ${esc(fmtWhen(run.finishedAt))}.` : "Execução encerrada.")
          : "Atualiza sozinho a cada poucos segundos."}</span>
      </div>
      ${run.synthesis ? `<div class="p2-note ok" style="margin-bottom:16px">${ic("check")}<span><b>Síntese do líder.</b><br>${esc(run.synthesis)}</span></div>` : ""}
      <div class="p2-exec-layout">
        <div class="p2-exec-cards">${(() => { const groups = folderGroups(slots); return slots.map((s, i) => execCardHtml(run, s, i, groups)).join(""); })() ||
          emptyHtml("folders", "Sem modelos nesta execução", "Esta execução não tem modelos registrados.")}</div>
        <aside class="p2-chat" aria-label="Chat da equipe">
          <div class="p2-chat-head">${ic("message", "sm")}<span>Chat da equipe</span>
            <span class="p2-hint">${(run.messages || []).length} mensagen${(run.messages || []).length === 1 ? "" : "s"}</span></div>
          <div class="p2-chat-list" data-p2-chat-list>${chatHtml(run)}</div>
          <div class="p2-chat-composer">
            <div class="p2-chat-composer-row">
              <select class="p2-select" id="p2-chat-to" aria-label="Destinatário da mensagem">
                <option value=""${!S.chatTo ? " selected" : ""}>Para todos</option>
                ${slots.map((s) => { const info = folderGroups(slots).bySlotId.get(s.id); return `<option value="${esc(s.id)}"${S.chatTo === s.id ? " selected" : ""}>Só para ${esc(s.name || s.id)} · ${esc(modelNameOf(s))}${info && info.count > 1 ? " (mesma pasta)" : ""}</option>`; }).join("")}
              </select>
              <button type="button" class="p2-btn primary" data-p2-send>${ic("send", "sm")}<span>Enviar</span></button>
            </div>
            <textarea class="p2-textarea" id="p2-chat-input" rows="2"
              placeholder="${terminal ? "Mandar uma nova rodada pra equipe… (Enter envia)" : "Mensagem pra equipe… (Enter envia, Shift+Enter quebra linha)"}">${esc(S.chatDraft)}</textarea>
          </div>
        </aside>
      </div>`;
    bindRunPicker(body);
    const list = body.querySelector("[data-p2-chat-list]");
    if (list) list.scrollTop = (keepChatScroll && !wasNearBottom) ? prevScroll : list.scrollHeight;
    if (chatHadFocus) {
      const input = body.querySelector("#p2-chat-input");
      if (input && !input.disabled) { input.focus(); input.setSelectionRange(input.value.length, input.value.length); }
    }
    body.querySelector("[data-p2-goto-divisao]")?.addEventListener("click", () => {
      S.planRun = run; S.tab = "divisao"; render();
    });
    body.querySelector("[data-p2-goto-integracao]")?.addEventListener("click", () => { S.tab = "integracao"; render(); });
    body.querySelector("[data-p2-empresa]")?.addEventListener("click", () => { close(); window.openEmpresa(""); });
    body.querySelector("[data-p2-pause]")?.addEventListener("click", (e) => pauseRun(run, !paused, e.currentTarget));
    body.querySelector("[data-p2-cancel]")?.addEventListener("click", (e) => cancelRun(run, e.currentTarget));
    body.querySelectorAll("[data-p2-swap-select]").forEach((sel) => {
      sel.addEventListener("change", () => { S.swapChoice[sel.dataset.p2SwapSelect] = sel.value; });
    });
    body.querySelectorAll("[data-p2-swap]").forEach((btn) => {
      btn.addEventListener("click", () => swapModel(run, btn.dataset.p2Swap, btn));
    });
    const toSel = body.querySelector("#p2-chat-to");
    const input = body.querySelector("#p2-chat-input");
    toSel.addEventListener("change", () => { S.chatTo = toSel.value; });
    input.addEventListener("input", () => { S.chatDraft = input.value; });
    input.addEventListener("keydown", (e) => {
      if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); sendMessage(run, body); }
    });
    body.querySelector("[data-p2-send]").addEventListener("click", () => sendMessage(run, body));
  }
  function bindRunPicker(body) {
    body.querySelector("#p2-run-select")?.addEventListener("change", (e) => {
      S.activeRunId = e.target.value;
      S.runSnapshot = runs().find((r) => r.id === S.activeRunId) || null;
      S.preview = null; S.appliedNote = "";
      render();
    });
    body.querySelector("[data-p2-refresh]")?.addEventListener("click", () => refresh());
  }
  async function pauseRun(run, paused, btn) {
    await withBusy("pause", async () => {
      setBtnBusy(btn, true, paused ? "Pausando…" : "Continuando…");
      try {
        await api("/api/projeto2/pause", { runId: run.id, paused });
        toast(paused ? "Equipe pausada." : "Equipe trabalhando de novo.");
        await refresh({ silent: true });
      } catch (err) { toast(errMsg(err), true); setBtnBusy(btn, false); }
    });
  }
  async function cancelRun(run, btn) {
    if (!(await confirmModal({
      title: "Cancelar a execução?", icon: "stop", danger: true, confirmLabel: "Cancelar execução",
      text: "A equipe para onde está. O que já foi feito nas pastas continua lá e o chat fica como registro.",
    }))) return;
    await withBusy("cancel", async () => {
      setBtnBusy(btn, true, "Cancelando…");
      try {
        await api("/api/projeto2/cancel", { runId: run.id });
        toast("Execução cancelada.");
        await refresh({ silent: true });
      } catch (err) { toast(errMsg(err), true); setBtnBusy(btn, false); }
    });
  }
  async function swapModel(run, slotId, btn) {
    const slot = (run.slots || []).find((s) => s.id === slotId);
    const choice = S.swapChoice[slotId];
    if (!choice) { toast("Escolha o novo modelo no seletor do cartão primeiro.", true); return; }
    const { provider, model } = parseModelValue(choice);
    if (slot && provider === slot.provider && model === slot.model) {
      toast("Esse já é o modelo atual deste slot.", true); return;
    }
    await withBusy(`swap-${slotId}`, async () => {
      setBtnBusy(btn, true, "Trocando…");
      try {
        await api("/api/projeto2/swap", { runId: run.id, slotId, provider, model });
        delete S.swapChoice[slotId];
        toast(`Modelo do slot "${(slot && slot.name) || "pasta"}" trocado (os colegas da mesma pasta não mudam).`);
        await refresh({ silent: true });
      } catch (err) { toast(errMsg(err), true); setBtnBusy(btn, false); }
    });
  }
  async function sendMessage(run, body) {
    const text = S.chatDraft.trim();
    if (!text) { toast("Escreva a mensagem primeiro.", true); return; }
    await withBusy("message", async () => {
      const btn = body.querySelector("[data-p2-send]");
      setBtnBusy(btn, true, "Enviando…");
      try {
        await api("/api/projeto2/message", { runId: run.id, toId: S.chatTo || "", text });
        S.chatDraft = "";
        await refresh({ silent: true });
      } catch (err) { toast(errMsg(err), true); setBtnBusy(btn, false); }
    });
  }

  /* ---------------- aba Integração ---------------- */
  const FILE_STATUS = {
    novo: { label: "+ Novo", cls: "ok" }, alterado: { label: "± Alterado", cls: "warn" },
    removido: { label: "− Removido", cls: "bad" },
  };
  function diffLineHtml(line) {
    const kind = normStatus(line && line.kind);
    const text = String((line && line.text) ?? "");
    let cls = "", sign = " ";
    if (["add", "added", "novo", "+", "inserido"].includes(kind)) { cls = "add"; sign = "+"; }
    else if (["del", "delete", "deleted", "removed", "removido", "-", "excluido"].includes(kind)) { cls = "del"; sign = "-"; }
    else if (["hunk", "header", "cabecalho"].includes(kind) || text.startsWith("@@")) { cls = "hunk"; sign = "@"; }
    return `<div class="p2-diff-line ${cls}"><span class="p2-diff-sign">${sign}</span><span>${esc(text)}</span></div>`;
  }
  const previewKey = (f) => JSON.stringify([f.slotId || "", f.path || ""]);
  function renderIntegracao(body) {
    const run = currentRun();
    if (!run) {
      body.innerHTML = runPickerHtml() + emptyHtml("merge", "Nenhuma execução pra integrar",
        "Quando a equipe terminar, a prévia do que entra na pasta principal aparece aqui, arquivo por arquivo, com diff.");
      bindRunPicker(body);
      return;
    }
    const slots = Array.isArray(run.slots) ? run.slots : [];
    const groups = folderGroups(slots);
    const slotInfo = (id) => groups.bySlotId.get(id) || null;
    const slotColor = (id) => {
      const info = slotInfo(id);
      const i = slots.findIndex((s) => s.id === id);
      return safeColor(info ? info.first.color : i >= 0 ? slots[i].color : "",
        info ? info.firstIndex : Math.max(i, 0));
    };
    const slotPat = (id) => {
      const info = slotInfo(id);
      return slotPattern(info ? info.firstIndex : Math.max(0, slots.findIndex((s) => s.id === id)));
    };
    const integration = run.integration || {};
    const applied = Array.isArray(integration.applied) ? integration.applied : [];
    const canUndo = !!(integration.checkpointId || applied.length);
    const preview = S.preview && S.preview.runId === run.id ? S.preview : null;
    const files = preview ? preview.files : [];
    const checkedCount = files.filter((f) => S.previewChecked.has(previewKey(f))).length;
    const overwriteChecked = files.filter((f) => f.overwrite && S.previewChecked.has(previewKey(f)));
    body.innerHTML = `
      ${runPickerHtml()}
      <div class="p2-row" style="align-items:flex-start">
        <div class="p2-grow">
          <h3 class="p2-section-title">${ic("merge", "sm")}<span>Integração na pasta principal</span></h3>
          <p class="p2-hint" style="margin:0">Confira o diff de cada arquivo antes de aplicar. Nada entra na pasta principal sem você marcar e confirmar. Arquivo igual entregue por colegas da mesma pasta aparece uma vez só.</p>
          <p class="p2-hint" style="margin-top:6px">${esc(countsLabel(slots))}</p>
          ${run.mainDir ? `<p class="p2-hint p2-mono" style="margin-top:6px">${esc(run.mainDir)}</p>` : ""}
        </div>
        ${statusChip(run.status)}
      </div>
      ${!isTerminal(run.status) ? `<div class="p2-note warn" style="margin-top:14px">${ic("clock")}<span>A equipe ainda está trabalhando. Você pode ver a prévia do que já existe, mas o ideal é integrar quando a execução terminar.</span></div>` : ""}
      ${S.appliedNote ? `<div class="p2-note ok" style="margin-top:14px">${ic("check")}<span>${esc(S.appliedNote)}</span></div>` : ""}
      ${applied.length ? `<div class="p2-note" style="margin-top:14px">${ic("merge")}<span><b>Já integrado nesta execução:</b>
        ${applied.map((f) => esc(typeof f === "string" ? f : (f.path || f.name || JSON.stringify(f)))).join(", ")}
        ${integration.checkpointId ? `<br>Checkpoint guardado pra desfazer se precisar.` : ""}</span></div>` : ""}
      <div class="p2-row" style="margin-top:16px">
        <button type="button" class="p2-btn primary" data-p2-preview ${S.previewLoading ? "disabled" : ""}>
          ${S.previewLoading ? `<span class="spin">${ic("refresh", "sm")}</span>` : ic("eye", "sm")}<span>${preview ? "Atualizar prévia" : "Ver prévia"}</span></button>
        ${canUndo ? `<button type="button" class="p2-btn danger" data-p2-undo>${ic("undo", "sm")}<span>Desfazer integração</span></button>` : ""}
      </div>
      <div data-p2-int-error></div>
      ${preview ? (files.length ? `
        <div class="p2-row" style="margin-top:18px">
          <span class="p2-hint" style="margin:0">${checkedCount} de ${files.length} arquivo${files.length === 1 ? "" : "s"} selecionado${checkedCount === 1 ? "" : "s"}</span>
          <button type="button" class="p2-btn small" data-p2-check-all>Marcar todos</button>
          <button type="button" class="p2-btn small" data-p2-check-none>Desmarcar todos</button>
        </div>
        ${overwriteChecked.length ? `<div class="p2-note warn" style="margin-top:12px">${ic("alert")}<span><b>Atenção:</b> ${overwriteChecked.length} arquivo${overwriteChecked.length === 1 ? "" : "s"} selecionado${overwriteChecked.length === 1 ? "" : "s"} vai sobrescrever o que já existe na pasta principal. Vou pedir sua confirmação antes de aplicar.</span></div>` : ""}
        <div class="p2-int-files">
          ${files.map((f) => {
            const st = FILE_STATUS[normStatus(f.status)] || { label: statusLabel(f.status), cls: "" };
            const diff = Array.isArray(f.diff) ? f.diff : [];
            return `<div class="p2-card p2-int-file" data-p2-pattern="${slotPat(f.slotId)}" style="--p2-slot-color:${esc(slotColor(f.slotId))}">
              <div class="p2-int-head">
                <input type="checkbox" data-p2-int-check="${esc(previewKey(f))}" ${S.previewChecked.has(previewKey(f)) ? "checked" : ""}
                  aria-label="Integrar ${esc(f.path)}">
                <span class="p2-int-path p2-mono">${esc(f.path)}</span>
                <span class="p2-chip ${st.cls}">${esc(st.label)}</span>
                ${(() => { const slot = slots.find((x) => x.id === f.slotId); const info = slotInfo(f.slotId);
                  const label = slot ? `${slot.name || f.slotName || "pasta"} · ${modelNameOf(slot)}` : (f.slotName || "");
                  return label ? `<span class="p2-chip"><span class="p2-chip-dot" data-p2-pattern="${slotPat(f.slotId)}" style="background-color:${esc(slotColor(f.slotId))}"></span>${esc(label)}</span>` +
                    (info && info.count > 1 ? sharedBadgeHtml(info) : "") +
                    (Array.isArray(f.sharedFrom) && f.sharedFrom.length > 1 ? `<span class="p2-chip" title="Colegas da mesma pasta entregaram este arquivo igual; ele entra uma vez só">entregue igual por ${f.sharedFrom.length} modelos</span>` : "") : ""; })()}
                ${f.overwrite ? `<span class="p2-chip warn">${ic("alert", "sm")}sobrescreve existente</span>` : ""}
              </div>
              <div class="p2-diff">${diff.length ? diff.map(diffLineHtml).join("") :
                `<div class="p2-diff-empty">Sem diff pra mostrar${normStatus(f.status) === "removido" ? " — o arquivo sai da pasta principal" : ""}.</div>`}</div>
            </div>`;
          }).join("")}
        </div>
        <div class="p2-row" style="margin-top:18px">
          <button type="button" class="p2-btn primary" data-p2-apply ${checkedCount ? "" : "disabled"}>${ic("merge", "sm")}<span>Aplicar selecionados (${checkedCount})</span></button>
        </div>`
        : `<div style="margin-top:16px">${emptyHtml("check", "Nada pra integrar",
            "Nenhum arquivo novo, alterado ou removido nas pastas da equipe em relação à pasta principal.")}</div>`)
      : `<p class="p2-hint" style="margin-top:14px">Aperte "Ver prévia" pra listar os arquivos de cada modelo/pasta com o diff completo.</p>`}`;
    bindRunPicker(body);
    body.querySelector("[data-p2-preview]").onclick = (e) => loadPreview(run, e.currentTarget);
    body.querySelector("[data-p2-undo]")?.addEventListener("click", (e) => undoIntegration(run, body, e.currentTarget));
    body.querySelectorAll("[data-p2-int-check]").forEach((box) => {
      box.addEventListener("change", () => {
        if (box.checked) S.previewChecked.add(box.dataset.p2IntCheck);
        else S.previewChecked.delete(box.dataset.p2IntCheck);
        render();
      });
    });
    body.querySelector("[data-p2-check-all]")?.addEventListener("click", () => {
      files.forEach((f) => S.previewChecked.add(previewKey(f))); render();
    });
    body.querySelector("[data-p2-check-none]")?.addEventListener("click", () => {
      S.previewChecked.clear(); render();
    });
    body.querySelector("[data-p2-apply]")?.addEventListener("click", (e) => applyIntegration(run, body, e.currentTarget));
  }
  function intError(body, err) {
    const box = body && body.querySelector("[data-p2-int-error]");
    if (box) box.innerHTML = `<div class="p2-note danger" style="margin-top:14px" role="alert">${ic("alert")}<span>${esc(errMsg(err))}</span></div>`;
    toast(errMsg(err), true);
  }
  async function loadPreview(run) {
    await withBusy("preview", async () => {
      S.previewLoading = true; render();
      try {
        const data = await api("/api/projeto2/integration/preview", { runId: run.id });
        const rawFiles = Array.isArray(data.files) ? data.files : [];
        /* Colegas da mesma pasta entregando o MESMO arquivo igual (mesmo
           caminho/status/diff) entram uma vez só na prévia/aplicação. */
        const runGroups = folderGroups(Array.isArray(run.slots) ? run.slots : []);
        const seenShared = new Map();
        const files = [];
        for (const f of rawFiles) {
          const info = runGroups.bySlotId.get(f.slotId);
          if (info && info.count > 1) {
            const key = JSON.stringify([info.key, f.path || "", normStatus(f.status),
              !!f.overwrite, Array.isArray(f.diff) ? f.diff : []]);
            const prev = seenShared.get(key);
            if (prev) {
              prev.sharedFrom = [...(prev.sharedFrom || [prev.slotId]), f.slotId];
              continue;
            }
            seenShared.set(key, f);
          }
          files.push(f);
        }
        S.preview = { runId: run.id, files };
        /* Padrão seguro: marca tudo, menos o que sobrescreve arquivo existente. */
        S.previewChecked = new Set(files.filter((f) => !f.overwrite).map(previewKey));
        S.appliedNote = "";
      } catch (err) {
        S.preview = null;
        S.previewLoading = false;
        render();
        intError(bodyEl(), err);
        return;
      }
      S.previewLoading = false;
      render();
    });
  }
  async function applyIntegration(run, body, btn) {
    const files = (S.preview && S.preview.runId === run.id ? S.preview.files : [])
      .filter((f) => S.previewChecked.has(previewKey(f)));
    if (!files.length) { toast("Marque pelo menos um arquivo pra aplicar.", true); return; }
    const overwrites = files.filter((f) => f.overwrite);
    let confirm = false;
    if (overwrites.length) {
      const ok = await confirmModal({
        title: "Sobrescrever arquivos existentes?", icon: "alert", danger: true, confirmLabel: "Sobrescrever e aplicar",
        text: `${overwrites.length} arquivo${overwrites.length === 1 ? "" : "s"} da pasta principal ${overwrites.length === 1 ? "será substituído" : "serão substituídos"}: ${overwrites.map((f) => f.path).join(", ")}. Um checkpoint é guardado e dá pra desfazer a integração depois.`,
      });
      if (!ok) return;
      confirm = true;
    }
    await withBusy("apply", async () => {
      setBtnBusy(btn, true, "Aplicando…");
      try {
        const data = await api("/api/projeto2/integration/apply", {
          runId: run.id,
          files: files.map((f) => ({ slotId: f.slotId, path: f.path })),
          confirm,
        });
        const applied = Array.isArray(data.applied) ? data.applied : files.map((f) => f.path);
        S.appliedNote = `${applied.length} arquivo${applied.length === 1 ? "" : "s"} aplicado${applied.length === 1 ? "" : "s"} na pasta principal${data.checkpointId ? " — checkpoint guardado, dá pra desfazer" : ""}.`;
        S.preview = null; S.previewChecked.clear();
        toast("Integração aplicada.");
        await refresh({ silent: true });
        render();
      } catch (err) { intError(body, err); setBtnBusy(btn, false); }
    });
  }
  async function undoIntegration(run, body, btn) {
    if (!(await confirmModal({
      title: "Desfazer a integração?", icon: "undo", danger: true, confirmLabel: "Desfazer",
      text: "A pasta principal volta ao estado do checkpoint, antes da integração desta execução. As pastas da equipe (inclusive as divididas entre modelos) não são tocadas.",
    }))) return;
    await withBusy("undo", async () => {
      setBtnBusy(btn, true, "Desfazendo…");
      try {
        await api("/api/projeto2/integration/undo", { runId: run.id });
        S.appliedNote = "Integração desfeita — a pasta principal voltou ao checkpoint.";
        S.preview = null; S.previewChecked.clear();
        toast("Integração desfeita.");
        await refresh({ silent: true });
        render();
      } catch (err) { intError(body, err); setBtnBusy(btn, false); }
    });
  }

  /* ---------------- casca do overlay / abas ---------------- */
  const TABS = [
    { id: "montar", label: "Montar", icon: "folders" },
    { id: "divisao", label: "Divisão", icon: "list" },
    { id: "execucao", label: "Execução", icon: "users" },
    { id: "integracao", label: "Integração", icon: "merge" },
  ];
  function rootEl() {
    let r = $("projeto2-root");
    if (!r) { r = document.createElement("div"); r.id = "projeto2-root"; document.body.appendChild(r); }
    return r;
  }
  const bodyEl = () => rootEl().querySelector(".p2-body");
  function tabsHtml() {
    const run = currentRun();
    const live = run && isRunning(run.status) && !isPaused(run.status);
    return `<div class="p2-tabs" role="tablist" aria-label="Etapas do Modo Projeto v2">${TABS.map((t) =>
      `<button type="button" role="tab" aria-selected="${S.tab === t.id}" class="p2-tab${S.tab === t.id ? " active" : ""}" data-p2-tab="${t.id}">
        ${ic(t.icon, "sm")}<span>${esc(t.label)}</span>${t.id === "execucao" && live ? `<span class="p2-tab-dot" title="Equipe trabalhando"></span>` : ""}
      </button>`).join("")}</div>`;
  }
  function render() {
    if (!S.open) return;
    const body = bodyEl();
    if (!body) return;
    const scrollTop = body.scrollTop;
    if (S.loading && !S.data) {
      body.innerHTML = tabsHtml() + loadingHtml("Carregando o Modo Projeto v2…");
    } else {
      body.innerHTML = tabsHtml() + `<div data-p2-tab-body></div>`;
      const mount = body.querySelector("[data-p2-tab-body]");
      if (S.tab === "montar") renderMontar(mount);
      else if (S.tab === "divisao") renderDivisao(mount);
      else if (S.tab === "execucao") renderExecucao(mount, { keepChatScroll: true });
      else renderIntegracao(mount);
    }
    body.querySelectorAll("[data-p2-tab]").forEach((btn) => {
      btn.onclick = () => { if (S.tab !== btn.dataset.p2Tab) { S.tab = btn.dataset.p2Tab; render(); } };
    });
    body.scrollTop = scrollTop;
    paintSidebar();
  }
  function trapFocus(back, e) {
    if (e.key !== "Tab") return;
    const focusables = [...back.querySelectorAll("button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]")]
      .filter((el) => el.offsetParent !== null);
    if (!focusables.length) return;
    const first = focusables[0], last = focusables[focusables.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }
  function open() {
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    if (S.open) { refresh(); return; }
    S.open = true;
    S.lastFocus = document.activeElement;
    const run = currentRun();
    if (run && isRunning(run.status)) S.tab = "execucao";
    rootEl().innerHTML = `
      <div class="p2-back">
        <section class="p2-panel" role="dialog" aria-modal="true" aria-label="Modo Projeto v2">
          <div class="p2-head">
            <div class="p2-head-main">
              <div class="p2-title">${ic("folders")}<span>Modo Projeto v2</span></div>
              <div class="p2-sub">Vários modelos, cada um numa pasta — ou dividindo a mesma pasta, coordenando pelo chat —, um líder coordenando e a integração na pasta principal só com a sua confirmação.</div>
            </div>
            <button type="button" class="icon-btn" data-p2-close title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
          </div>
          <div class="p2-body"></div>
        </section>
      </div>`;
    const back = rootEl().querySelector(".p2-back");
    back.querySelector("[data-p2-close]").onclick = close;
    back.addEventListener("mousedown", (e) => { if (e.target === back) close(); });
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    render();
    refresh();
    startPolling();
    setTimeout(() => back.querySelector("[data-p2-close]")?.focus(), 40);
  }
  function close() {
    S.open = false;
    stopPolling();
    rootEl().innerHTML = "";
    paintSidebar();
    S.lastFocus?.focus?.();
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && S.open && !document.querySelector(".p2-modal-back")) close();
  });

  /* ---------------- state + polling ---------------- */
  async function refresh({ silent = false } = {}) {
    if (!silent && !S.data) { S.loading = true; render(); }
    try {
      const data = await api("/api/projeto2/state");
      S.data = data; S.stateErr = null;
      applyStateDefaults();
      const run = currentRun();
      if (S.planRun && run && run.id === S.planRun.id && normStatus(run.status) !== "aguardando-inicio") {
        S.planRun = null; // começou por outro caminho
      }
    } catch (err) {
      S.stateErr = err;
      if (!silent) toast(errMsg(err), true);
    } finally {
      S.loading = false;
    }
    /* Polling silencioso não pode apagar o que a pessoa está digitando:
       Montar/Divisão/Integração só re-renderizam fora do polling. */
    if (!silent || S.tab === "execucao") render();
    else paintSidebar();
    return S.data;
  }
  function startPolling() {
    stopPolling();
    S.pollTimer = setInterval(async () => {
      if (!S.open || S.polling || document.hidden) return;
      const run = currentRun();
      const shouldPoll = S.tab === "execucao" || (run && isRunning(run.status)) || !S.data;
      if (!shouldPoll) return;
      S.polling = true;
      try { await refresh({ silent: true }); }
      finally { S.polling = false; }
    }, POLL_MS);
  }
  function stopPolling() {
    if (S.pollTimer) clearInterval(S.pollTimer);
    S.pollTimer = null;
  }

  /* ---------------- sidebar ---------------- */
  function paintSidebar() {
    const btn = $("side-projeto2");
    if (!btn) return;
    const run = currentRun();
    const live = !!(run && isRunning(run.status) && !isPaused(run.status));
    btn.innerHTML = `${ic("folders")}<span class="p2-nav-label">Projeto v2</span>` +
      (live ? `<span class="p2-live-dot" title="Equipe trabalhando"></span>` : "");
    btn.title = "Modo Projeto v2 — vários modelos, um por pasta ou dividindo a mesma pasta";
    btn.classList.toggle("active", S.open);
    btn.onclick = () => (S.open ? close() : open());
  }
  function init() { paintSidebar(); }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();

  window.fcProjeto2 = { open, close, refresh: () => refresh() };
})();
