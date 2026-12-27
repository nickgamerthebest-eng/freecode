"use strict";
/* FreeCode v0.6 — Studio (frontend desktop das telas novas).
   Projetos, IDE, Assistentes/Skills, Equipes, Canvas, Memória, Tarefas e
   Navegador. Identidade e código próprios do FreeCode; só a categoria de
   "IDE com IA" é compartilhada com outras ferramentas do gênero.
   Rótulos em PT-BR (i18n completo das telas novas é fase 2).
   Expõe window.FCStudio = { open(view), close() } e se inicializa sozinho. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

  /* Ícones SVG inline no mesmo traço do app.js (sem emoji na UI) */
  const IC = {
    back: '<path d="m15 18-6-6 6-6"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9L9.2 3.9A2 2 0 0 0 7.5 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
    folderOpen: '<path d="m6 14 1.5-2.9A2 2 0 0 1 9.3 10H20a2 2 0 0 1 2 2v6a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.7.9L11 5.6a2 2 0 0 0 1.7.9H20a2 2 0 0 1 2 2V10"/><path d="M2 10h20"/>',
    code: '<path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5c.8-3.7 3.4-5.5 6.5-5.5s5.7 1.8 6.5 5.5"/><path d="M16 5.2a3.5 3.5 0 0 1 0 5.6"/><path d="M18.8 15.3c1.6.9 2.5 2.6 2.8 5.2"/>',
    canvas: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><rect x="15" y="2.5" width="6.5" height="6.5" rx="1.5"/><path d="M10 6.5h5"/><path d="M6.5 10v6a2 2 0 0 0 2 2H14"/>',
    brain: '<path d="M12 5a3 3 0 1 0-5.9.8A4 4 0 0 0 5 13.6 4 4 0 0 0 8.5 19.5c1.9 0 3.5-1.4 3.5-3.2V6.6A3 3 0 0 0 12 5Z"/><path d="M12 5a3 3 0 1 1 5.9.8A4 4 0 0 1 19 13.6a4 4 0 0 1-3.5 5.9c-1.9 0-3.5-1.4-3.5-3.2V6.6A3 3 0 0 1 12 5Z"/>',
    memory: '<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>',
    tasks: '<path d="M9 6h12"/><path d="M9 12h12"/><path d="M9 18h12"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
    globe: '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    save: '<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2Z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>',
    eye: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
    monitor: '<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8"/><path d="M12 17v4"/>',
    tablet: '<rect x="5" y="2" width="14" height="20" rx="2.5"/><path d="M11 18.5h2"/>',
    phone: '<rect x="7" y="2" width="10" height="20" rx="2.5"/><path d="M11 18.5h2"/>',
    git: '<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="8" r="3"/><path d="M6 9v6"/><path d="M18 11a9 9 0 0 1-9 9"/>',
    terminal: '<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>',
    spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
    wand: '<path d="m15 4 5 5L8.5 20.5a2.1 2.1 0 0 1-3-3Z"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M3 8h4"/><path d="M19 14v4"/><path d="M17 16h4"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    chevR: '<path d="m9 18 6-6-6-6"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    pen: '<path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
    link: '<path d="M10 13a5 5 0 0 0 7.5.5l3-3a5 5 0 0 0-7-7l-1.7 1.7"/><path d="M14 11a5 5 0 0 0-7.5-.5l-3 3a5 5 0 0 0 7 7l1.7-1.7"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    building: '<path d="M6 22V4a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v18Z"/><path d="M2 22h20"/><path d="M18 9h2a2 2 0 0 1 2 2v11"/><path d="M9 6h1"/><path d="M14 6h1"/><path d="M9 10h1"/><path d="M14 10h1"/><path d="M9 14h1"/><path d="M14 14h1"/><path d="M10 22v-3h4v3"/>',
    book: '<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    message: '<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>',
    layers: '<path d="m12.8 2.9 8.9 4.4a1 1 0 0 1 0 1.8l-8.9 4.4a2 2 0 0 1-1.8 0L2.2 9.1a1 1 0 0 1 0-1.8l8.9-4.4a2 2 0 0 1 1.8 0Z"/><path d="m22 12.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 12.5"/><path d="m22 17.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 17.5"/>',
  };
  const icon = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || ""}</svg>`;

  /* v0.9.1: papéis distinguíveis por tom de cinza + padrão + nome */
  const ROLES = [
    { id: "lider", name: "Líder", color: "#ffffff" },
    { id: "programador", name: "Programador", color: "#a8a8a8" },
    { id: "designer", name: "Designer", color: "#d9d9d9" },
    { id: "pesquisador", name: "Pesquisador", color: "#737373" },
    { id: "testador", name: "Testador", color: "#c4c4c4" },
  ];
  const roleName = (id) => (ROLES.find((r) => r.id === id) || {}).name || id || "";
  const roleColor = (id) => (ROLES.find((r) => r.id === id) || {}).color || "#a8a8a8";
  const rolePattern = (id) => Math.max(0, ROLES.findIndex((r) => r.id === id)) % 5;
  /* cor vinda do backend/catálogo vira tom de cinza (luma) */
  const grayColor = (c) => {
    const m = String(c || "").trim().toLowerCase().match(/^#([0-9a-f]{3,8})$/) ||
      String(c || "").trim().toLowerCase().match(/^rgba?\((\d+)[,\s]+(\d+)[,\s]+(\d+)/);
    if (!m) return null;
    let r, g, b;
    if (m[2] !== undefined) { r = +m[1]; g = +m[2]; b = +m[3]; }
    else if (m[1].length <= 4) { [r, g, b] = [0, 1, 2].map((i) => parseInt(m[1][i] + m[1][i], 16)); }
    else if (m[1].length >= 6) { [r, g, b] = [0, 2, 4].map((i) => parseInt(m[1].slice(i, i + 2), 16)); }
    else return null;
    const y = Math.round(0.299 * r + 0.587 * g + 0.114 * b).toString(16).padStart(2, "0");
    return "#" + y + y + y;
  };
  const safeColor = (c, fallback = "#a8a8a8") => grayColor(c) || grayColor(fallback) || "#a8a8a8";

  /* ---------- rede ---------- */
  async function api(path, body) {
    let res;
    try {
      res = await fetch(path, {
        method: body === undefined ? "GET" : "POST",
        headers: { "Content-Type": "application/json" },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch (e) {
      throw new Error("Não consegui falar com o FreeCode local (" + e.message + "). Feche e abra o app de novo.");
    }
    let data = null;
    try { data = await res.json(); } catch { /* resposta sem JSON */ }
    if (!res.ok) throw new Error((data && (data.error || data.message)) || ("O servidor respondeu " + res.status + " em " + path + "."));
    return data || {};
  }
  /* POST que responde SSE (data: {...} por linha); JSON vira um evento só. */
  async function sse(path, body, onEvent) {
    let res;
    try {
      res = await fetch(path, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body || {}),
      });
    } catch (e) {
      throw new Error("Não consegui falar com o FreeCode local (" + e.message + ").");
    }
    const ctype = res.headers.get("content-type") || "";
    if (ctype.includes("application/json") || !res.body) {
      let data = {};
      try { data = await res.json(); } catch { /* vazio */ }
      if (!res.ok || data.error) onEvent({ type: "error", text: data.error || data.message || ("O servidor respondeu " + res.status + ".") });
      else onEvent({ type: "done", text: data.text || data.message || "", ...data });
      return;
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop();
      for (const line of lines) {
        const trimmed = line.trim();
        if (!trimmed.startsWith("data:")) continue;
        let ev;
        try { ev = JSON.parse(trimmed.slice(5)); } catch { continue; }
        onEvent(ev);
      }
    }
    if (buffer.trim().startsWith("data:")) {
      try { onEvent(JSON.parse(buffer.trim().slice(5))); } catch { /* resto parcial */ }
    }
  }
  let stateCache = null;
  async function appState(force) {
    if (stateCache && !force) return stateCache;
    try { stateCache = await api("/api/state"); } catch { stateCache = {}; }
    return stateCache;
  }

  /* ---------- utilidades de tela ---------- */
  function toast(text, isError) {
    document.querySelectorAll(".st-toast").forEach((n) => n.remove());
    const el = document.createElement("div");
    el.className = "st-toast" + (isError ? " err" : "");
    el.textContent = text;
    document.body.appendChild(el);
    setTimeout(() => el.remove(), isError ? 5200 : 3200);
  }
  function loadingHtml(text) {
    return `<div class="st-loading"><span class="st-spinner"></span><span>${esc(text || "Carregando…")}</span></div>`;
  }
  function errorBox(container, err, retry) {
    container.innerHTML = "";
    const box = document.createElement("div");
    box.className = "st-error";
    box.innerHTML = `${icon("alert")}<span class="st-grow"></span>`;
    box.querySelector("span").textContent = err?.message || String(err || "Algo deu errado.");
    if (retry) {
      const btn = document.createElement("button");
      btn.className = "st-btn small";
      btn.innerHTML = icon("refresh", "sm") + "<span>Tentar de novo</span>";
      btn.onclick = retry;
      box.appendChild(btn);
    }
    container.appendChild(box);
  }
  function emptyBox(iconName, html) {
    return `<div class="st-empty">${icon(iconName)}<div>${html}</div></div>`;
  }
  function fmtDate(v) {
    if (!v) return "—";
    const d = new Date(v);
    if (isNaN(d)) return String(v);
    const diff = Date.now() - d.getTime();
    const min = Math.round(diff / 60000);
    if (min >= 0 && min < 2) return "agora há pouco";
    if (min >= 2 && min < 60) return `há ${min} min`;
    const h = Math.round(min / 60);
    if (h >= 1 && h < 24) return `há ${h}h`;
    return d.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", year: "numeric", hour: "2-digit", minute: "2-digit" });
  }
  function fmtSize(n) {
    if (n === undefined || n === null || isNaN(n)) return "";
    if (n < 1024) return n + " B";
    if (n < 1024 * 1024) return (n / 1024).toFixed(1).replace(".", ",") + " KB";
    return (n / 1024 / 1024).toFixed(1).replace(".", ",") + " MB";
  }
  const normPath = (p) => String(p || "").replace(/\\/g, "/").replace(/\/+$/, "").toLowerCase();
  const baseName = (p) => String(p || "").split(/[\\/]/).filter(Boolean).pop() || String(p || "");

  /* Modal genérico: devolve o elemento; quem chama monta e fecha. */
  function modal({ title, iconName, wide, bodyHtml }) {
    const back = document.createElement("div");
    back.className = "st-modal-back";
    back.innerHTML = `<div class="st-modal${wide ? " wide" : ""}" role="dialog" aria-modal="true">
      <h3>${icon(iconName || "info")}<span></span></h3>
      <div class="st-modal-body">${bodyHtml || ""}</div>
      <div class="st-modal-actions"></div></div>`;
    back.querySelector("h3 span").textContent = title;
    const close = () => { back.remove(); document.removeEventListener("keydown", onKey); };
    const onKey = (e) => { if (e.key === "Escape") { e.stopPropagation(); close(); } };
    document.addEventListener("keydown", onKey, true);
    back.addEventListener("mousedown", (e) => { if (e.target === back) close(); });
    document.body.appendChild(back);
    return { back, body: back.querySelector(".st-modal-body"), actions: back.querySelector(".st-modal-actions"), close };
  }
  function confirmDialog({ title, bodyHtml, confirmLabel, danger, iconName }) {
    return new Promise((resolve) => {
      const m = modal({ title, iconName: iconName || "alert", bodyHtml });
      const cancel = document.createElement("button");
      cancel.className = "st-btn";
      cancel.textContent = "Cancelar";
      cancel.onclick = () => { m.close(); resolve(false); };
      const ok = document.createElement("button");
      ok.className = "st-btn " + (danger ? "danger" : "primary");
      ok.innerHTML = icon("check", "sm") + `<span>${esc(confirmLabel || "Confirmar")}</span>`;
      ok.onclick = () => { m.close(); resolve(true); };
      m.actions.append(cancel, ok);
      ok.focus();
    });
  }
  /* Diff vindo do backend: array {kind,text}, array de strings ou texto. */
  function diffLines(diff) {
    if (!diff) return [];
    if (typeof diff === "string") {
      return diff.split("\n").map((line) => ({
        kind: line.startsWith("+") && !line.startsWith("+++") ? "add" : line.startsWith("-") && !line.startsWith("---") ? "del" : "ctx",
        text: line.replace(/^[+-] ?/, ""),
      }));
    }
    if (Array.isArray(diff)) {
      return diff.map((d) => typeof d === "string"
        ? { kind: d.startsWith("+") ? "add" : d.startsWith("-") ? "del" : "ctx", text: d.replace(/^[+-] ?/, "") }
        : { kind: d.kind || "ctx", text: d.text ?? "" });
    }
    return [];
  }
  /* Diff simples por linhas (LCS) quando o backend não manda diff. */
  function computeDiff(oldText, newText) {
    const a = String(oldText || "").split("\n"), b = String(newText || "").split("\n");
    if (a.length * b.length > 400000) {
      return [...a.map((text) => ({ kind: "del", text })), ...b.map((text) => ({ kind: "add", text }))];
    }
    const dp = Array.from({ length: a.length + 1 }, () => new Uint32Array(b.length + 1));
    for (let i = a.length - 1; i >= 0; i--)
      for (let j = b.length - 1; j >= 0; j--)
        dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1]);
    const out = [];
    let i = 0, j = 0;
    while (i < a.length && j < b.length) {
      if (a[i] === b[j]) { out.push({ kind: "ctx", text: a[i] }); i++; j++; }
      else if (dp[i + 1][j] >= dp[i][j + 1]) out.push({ kind: "del", text: a[i++] });
      else out.push({ kind: "add", text: b[j++] });
    }
    while (i < a.length) out.push({ kind: "del", text: a[i++] });
    while (j < b.length) out.push({ kind: "add", text: b[j++] });
    return out;
  }
  function diffHtmlEl(lines) {
    const box = document.createElement("div");
    box.className = "diff-box";
    box.style.maxHeight = "46dvh";
    (lines || []).forEach((d) => {
      const line = document.createElement("div");
      line.className = "diff-line " + (d.kind === "add" ? "add" : d.kind === "del" ? "del" : "ctx");
      line.textContent = (d.kind === "add" ? "+ " : d.kind === "del" ? "− " : "  ") + d.text;
      box.appendChild(line);
    });
    if (!lines || !lines.length) box.innerHTML = '<div class="diff-line ctx">Sem diferenças.</div>';
    return box;
  }
  /* Modal de diff: Aprovar resolve true, Recusar resolve false. */
  function diffDialog({ title, diff, oldText, newText, approveLabel }) {
    return new Promise((resolve) => {
      const lines = diffLines(diff).length ? diffLines(diff) : computeDiff(oldText, newText);
      const m = modal({ title, iconName: "code", wide: true, bodyHtml: "<p>Confira a mudança proposta. Nada é gravado antes de você aprovar.</p>" });
      m.body.appendChild(diffHtmlEl(lines));
      const deny = document.createElement("button");
      deny.className = "st-btn";
      deny.innerHTML = icon("x", "sm") + "<span>Recusar</span>";
      deny.onclick = () => { m.close(); resolve(false); };
      const ok = document.createElement("button");
      ok.className = "st-btn primary";
      ok.innerHTML = icon("check", "sm") + `<span>${esc(approveLabel || "Aprovar e aplicar")}</span>`;
      ok.onclick = () => { m.close(); resolve(true); };
      m.actions.append(deny, ok);
      ok.focus();
    });
  }
  /* Cartão de aprovação (Permitir/Negar) reusado em IDE/Equipes/Canvas. */
  function approvalCard(ev, onDecide) {
    const card = document.createElement("div");
    card.className = "st-approval";
    card.innerHTML = `<h5>${icon("alert", "sm")}<span></span></h5><div class="st-approval-detail"></div>
      <div class="st-actions">
        <button class="st-btn small st-deny">${icon("x", "sm")}<span>Negar</span></button>
        <button class="st-btn small primary st-allow">${icon("check", "sm")}<span>Permitir</span></button>
      </div>`;
    card.querySelector("h5 span").textContent = "Aprovação necessária: " + (ev.title || ev.kind || "ação do agente") + (ev.agentName ? " · " + ev.agentName : "");
    const detail = card.querySelector(".st-approval-detail");
    if (ev.diff && diffLines(ev.diff).length) detail.appendChild(diffHtmlEl(diffLines(ev.diff)));
    else if (ev.detail || ev.path) {
      const pre = document.createElement("pre");
      pre.textContent = [ev.path, ev.detail].filter(Boolean).join("\n");
      detail.appendChild(pre);
    }
    const decide = async (allow) => {
      card.querySelector(".st-actions").outerHTML =
        `<p class="st-verdict">${icon(allow ? "check" : "x", "sm")}<span>${allow ? "Permitido" : "Negado"}</span></p>`;
      try { await api("/api/approve", { id: ev.id, allow }); }
      catch (e) { toast(e.message, true); }
      if (onDecide) onDecide(allow);
    };
    card.querySelector(".st-allow").onclick = () => decide(true);
    card.querySelector(".st-deny").onclick = () => decide(false);
    return card;
  }
  function openEmpresaFromStudio(task) {
    if (!window.openEmpresa) { toast("A Empresa não está disponível nesta versão.", true); return; }
    closeStudio();
    window.openEmpresa(task || "");
  }

  /* ---------- gerenciador de telas ---------- */
  const VIEWS = {
    projetos: { label: "Projetos", icon: "folder", sub: "Seus projetos recentes. Trocar de projeto recarrega o app pra tudo apontar pra pasta nova.", render: renderProjetos },
    ide: { label: "IDE", icon: "code", sub: "Editor, agente, preview e Git lado a lado, dentro da pasta do projeto.", render: renderIde },
    assistentes: { label: "Assistentes", icon: "bot", sub: "Assistentes especializados e skills: ative um e o agente passa a trabalhar do jeito dele.", render: renderAssistentes },
    equipes: { label: "Equipes", icon: "users", sub: "Equipes de agentes com papéis e memória própria. Monte a sua e rode uma tarefa.", render: renderEquipes },
    canvas: { label: "Canvas", icon: "canvas", sub: "Monte o fluxo visual dos agentes, ligue os nós e execute com status ao vivo.", render: renderCanvas },
    memoria: { label: "Memória", icon: "memory", sub: "Notas que o FreeCode guarda e consulta: busca, importação e o grafo de ligações.", render: renderMemoria },
    tarefas: { label: "Tarefas", icon: "tasks", sub: "Rotinas agendadas. Elas rodam com o app aberto — se fechar, esperam você voltar.", render: renderTarefas },
    navegador: { label: "Navegador", icon: "globe", sub: "Leitura de páginas públicas pelo agente. Sem cofre de senhas nesta versão.", render: renderNavegador },
  };
  let currentView = null;
  const built = {}; // view -> {mount, body, refresh}

  function buildShell(view) {
    if (built[view]) return built[view];
    const mount = $("mount-" + view);
    const meta = VIEWS[view];
    mount.innerHTML = `
      <div class="st-head">
        <button class="icon-btn st-back" title="Voltar ao chat">${icon("back")}</button>
        <span class="st-title">${icon(meta.icon)}<span>${esc(meta.label)}</span></span>
        <span class="st-sub">${esc(meta.sub)}</span>
        <span class="st-actions"></span>
        <button class="icon-btn st-close" title="Fechar e voltar ao chat">${icon("x")}</button>
      </div>
      <div class="st-body"></div>`;
    mount.querySelector(".st-back").onclick = closeStudio;
    mount.querySelector(".st-close").onclick = closeStudio;
    built[view] = { mount, body: mount.querySelector(".st-body"), actions: mount.querySelector(".st-actions"), refresh: null };
    return built[view];
  }
  function openStudio(view) {
    if (!VIEWS[view]) return;
    currentView = view;
    $("stage")?.classList.add("hidden");
    $("empresa")?.classList.add("hidden");
    $("empresa-toggle")?.classList.remove("active");
    Object.keys(VIEWS).forEach((v) => $("view-" + v)?.classList.toggle("hidden", v !== view));
    document.querySelectorAll("#studio-nav .studio-nav").forEach((b) =>
      b.classList.toggle("active", b.dataset.studioView === view));
    const shell = buildShell(view);
    try {
      const r = VIEWS[view].render(shell);
      if (r && r.catch) r.catch((e) => errorBox(shell.body, e, () => openStudio(view)));
    } catch (e) {
      errorBox(shell.body, e, () => openStudio(view));
    }
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
  }
  function closeStudio() {
    currentView = null;
    Object.keys(VIEWS).forEach((v) => $("view-" + v)?.classList.add("hidden"));
    document.querySelectorAll("#studio-nav .studio-nav").forEach((b) => b.classList.remove("active"));
    if ($("empresa")?.classList.contains("hidden")) $("stage")?.classList.remove("hidden");
  }
  window.FCStudio = { open: openStudio, close: closeStudio };

  function initStudio() {
    document.querySelectorAll("#studio-nav .studio-nav").forEach((btn) => {
      const meta = VIEWS[btn.dataset.studioView];
      if (meta) btn.innerHTML = icon(meta.icon) + `<span>${esc(meta.label)}</span>`;
      btn.onclick = () => (currentView === btn.dataset.studioView ? closeStudio() : openStudio(btn.dataset.studioView));
    });
    /* Empresa/chat assumem a tela: esconde o Studio sem brigar com eles. */
    $("side-empresa")?.addEventListener("click", () => { if (currentView) closeStudio(); });
    $("empresa-toggle")?.addEventListener("click", () => { if (currentView) closeStudio(); });
    $("side-new")?.addEventListener("click", () => { if (currentView) closeStudio(); });
    $("session-list")?.addEventListener("click", () => { if (currentView) closeStudio(); });
    const empresa = $("empresa");
    if (empresa && window.MutationObserver) {
      new MutationObserver(() => {
        if (currentView && !empresa.classList.contains("hidden")) {
          Object.keys(VIEWS).forEach((v) => $("view-" + v)?.classList.add("hidden"));
          document.querySelectorAll("#studio-nav .studio-nav").forEach((b) => b.classList.remove("active"));
          currentView = null;
        }
      }).observe(empresa, { attributes: true, attributeFilter: ["class"] });
    }
    document.addEventListener("keydown", (e) => {
      if (e.key === "Escape" && currentView && !document.querySelector(".st-modal-back")) closeStudio();
    });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", initStudio);
  else initStudio();

  /* ================= 1. Projetos ================= */
  async function renderProjetos(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    const refreshBtn = document.createElement("button");
    refreshBtn.className = "st-btn small";
    refreshBtn.innerHTML = icon("refresh", "sm") + "<span>Atualizar</span>";
    refreshBtn.onclick = () => renderProjetos(shell);
    actions.appendChild(refreshBtn);

    body.innerHTML = `
      <div class="st-form-grid">
        <div class="st-panel">
          <h3>${icon("plus", "sm")} Criar projeto novo</h3>
          <p class="hint">Cria a pasta do projeto e já abre nela.</p>
          <div class="st-field" style="margin-top:12px"><label for="proj-new-name">Nome do projeto</label>
            <input id="proj-new-name" type="text" placeholder="ex.: meu-site" autocomplete="off"></div>
          <div class="st-field" style="margin-top:10px"><label for="proj-new-parent">Pasta pai (opcional)</label>
            <input id="proj-new-parent" type="text" placeholder="vazio = pasta padrão de projetos" autocomplete="off"></div>
          <button class="st-btn primary" id="proj-create" style="margin-top:14px">${icon("folder", "sm")}<span>Criar e abrir</span></button>
        </div>
        <div class="st-panel">
          <h3>${icon("folderOpen", "sm")} Abrir pasta existente</h3>
          <p class="hint">Cole o caminho completo da pasta do projeto.</p>
          <div class="st-field" style="margin-top:12px"><label for="proj-open-path">Caminho da pasta</label>
            <input id="proj-open-path" type="text" placeholder="ex.: C:\\Users\\voce\\projetos\\meu-site" autocomplete="off"></div>
          <button class="st-btn" id="proj-open" style="margin-top:14px">${icon("folderOpen", "sm")}<span>Abrir pasta</span></button>
        </div>
        <div class="st-panel">
          <h3>${icon("git", "sm")} Clonar do GitHub</h3>
          <p class="hint">Baixa um repositório público (ou seu, se o Git já estiver autenticado) e abre como projeto.</p>
          <div class="st-field" style="margin-top:12px"><label for="proj-clone-url">URL do repositório</label>
            <input id="proj-clone-url" type="url" placeholder="https://github.com/usuario/repositorio" autocomplete="off"></div>
          <div class="st-field" style="margin-top:10px"><label for="proj-clone-name">Nome da pasta (opcional)</label>
            <input id="proj-clone-name" type="text" placeholder="vazio = nome do repositório" autocomplete="off"></div>
          <button class="st-btn" id="proj-clone" style="margin-top:14px">${icon("download", "sm")}<span>Clonar e abrir</span></button>
        </div>
      </div>
      <h3 style="margin:4px 0 12px;font-size:15px">Projetos recentes</h3>
      <div id="proj-list">${loadingHtml("Buscando seus projetos…")}</div>
      <p class="st-status" id="proj-status"></p>`;
    const status = body.querySelector("#proj-status");
    const setStatus = (text, cls) => { status.textContent = text || ""; status.className = "st-status" + (cls ? " " + cls : ""); };
    const switchProject = async (btn, label, fn) => {
      btn.disabled = true;
      setStatus(label);
      try {
        const r = await fn();
        if (r && r.ok === false) throw new Error(r.error || "Não deu pra trocar de projeto.");
        setStatus("Projeto aberto. Recarregando o app pra apontar tudo pra pasta nova…", "ok");
        setTimeout(() => location.reload(), 450);
      } catch (e) {
        btn.disabled = false;
        setStatus(e.message, "err");
      }
    };
    body.querySelector("#proj-create").onclick = (e) => {
      const name = body.querySelector("#proj-new-name").value.trim();
      const parent = body.querySelector("#proj-new-parent").value.trim();
      if (!name) { setStatus("Dê um nome pro projeto novo.", "err"); body.querySelector("#proj-new-name").focus(); return; }
      switchProject(e.currentTarget, "Criando o projeto " + name + "…",
        () => api("/api/projects/create", parent ? { name, parent } : { name }));
    };
    body.querySelector("#proj-open").onclick = (e) => {
      const path = body.querySelector("#proj-open-path").value.trim();
      if (!path) { setStatus("Cole o caminho da pasta que você quer abrir.", "err"); return; }
      switchProject(e.currentTarget, "Abrindo " + path + "…", () => api("/api/projects/open", { path }));
    };
    body.querySelector("#proj-clone").onclick = async (e) => {
      const url = body.querySelector("#proj-clone-url").value.trim();
      const name = body.querySelector("#proj-clone-name").value.trim();
      if (!url) { setStatus("Cole a URL do repositório do GitHub.", "err"); return; }
      const ok = await confirmDialog({
        title: "Clonar repositório?",
        iconName: "git",
        confirmLabel: "Clonar agora",
        bodyHtml: `<p>Isso roda <code>git clone</code> de:</p><p><code>${esc(url)}</code></p>
          <p>O código baixado vira o projeto aberto no FreeCode. Só clone repositórios em que você confia — código de terceiros pode conter scripts maliciosos.</p>`,
      });
      if (!ok) return;
      switchProject(e.currentTarget, "Clonando " + url + " (pode demorar um pouco)…",
        () => api("/api/projects/clone", name ? { url, name } : { url }));
    };

    const list = body.querySelector("#proj-list");
    try {
      const [data, st] = await Promise.all([api("/api/projects"), appState()]);
      const projects = data.projects || [];
      const current = data.current || st.projectDir || "";
      if (!projects.length) {
        list.innerHTML = emptyBox("folder", "Nenhum projeto recente ainda.<br>Crie um novo, abra uma pasta ou clone do GitHub aqui em cima.");
        return;
      }
      list.innerHTML = '<div class="st-grid"></div>';
      const grid = list.querySelector(".st-grid");
      projects.forEach((p) => {
        const isCurrent = normPath(p.path) === normPath(current) || (p.id && p.id === current);
        const card = document.createElement("div");
        card.className = "st-card" + (isCurrent ? " current" : "");
        card.innerHTML = `
          <h4>${icon("folder")}<span class="st-grow"></span>
            ${isCurrent ? '<span class="st-badge solid">atual</span>' : ""}
            ${p.exists === false ? '<span class="st-badge err">pasta não encontrada</span>' : ""}</h4>
          <p class="st-path"></p>
          <p>${icon("clock", "sm")} Último acesso: ${esc(fmtDate(p.lastOpened))}</p>
          <div class="st-foot">
            <button class="st-btn small ${isCurrent ? "" : "primary"}" data-act="open" ${isCurrent || p.exists === false ? "disabled" : ""}>${icon("folderOpen", "sm")}<span>${isCurrent ? "Você está aqui" : "Abrir"}</span></button>
            <button class="st-btn small danger" data-act="remove" title="Tirar da lista de recentes (não apaga a pasta)">${icon("trash", "sm")}<span>Remover</span></button>
          </div>`;
        card.querySelector("h4 .st-grow").textContent = p.name || baseName(p.path) || "Projeto";
        card.querySelector(".st-path").textContent = p.path || "";
        card.querySelector('[data-act="open"]').onclick = (e) =>
          switchProject(e.currentTarget, "Abrindo " + (p.name || p.path) + "…", () => api("/api/projects/open", { path: p.path }));
        card.querySelector('[data-act="remove"]').onclick = async () => {
          const ok = await confirmDialog({
            title: "Remover dos recentes?",
            iconName: "trash", danger: true, confirmLabel: "Remover da lista",
            bodyHtml: `<p><b>${esc(p.name || baseName(p.path))}</b> sai da lista de projetos recentes.</p><p>A pasta e os arquivos <b>não</b> são apagados.</p>`,
          });
          if (!ok) return;
          try {
            const r = await api("/api/projects/remove", { id: p.id });
            if (r.ok === false) throw new Error(r.error || "Não consegui remover.");
            toast("Projeto removido da lista.");
            renderProjetos(shell);
          } catch (err) { setStatus(err.message, "err"); }
        };
        grid.appendChild(card);
      });
    } catch (e) {
      errorBox(list, e, () => renderProjetos(shell));
    }
  }

  /* ================= 2. IDE ================= */
  const ide = {
    built: false, tabs: new Map(), activePath: null, treeLoaded: false,
    previewPath: "index.html", previewLoaded: false, designOn: false, designPick: null,
    panel: "agente", chatBusy: false, termLog: "",
  };
  const LANG_KEYWORDS = {
    javascript: "const let var function return if else for while do switch case break continue new class extends import from export default async await try catch throw typeof instanceof in of null undefined true false this delete void yield static get set",
    typescript: "const let var function return if else for while switch case break continue new class extends import from export default async await try catch throw typeof instanceof in of null undefined true false this interface type enum implements public private protected readonly abstract as keyof",
    go: "package import func var const type struct interface map chan go defer return if else for range switch case break continue fallthrough select nil true false iota",
    python: "def class return if elif else for while import from as with try except finally raise lambda None True False and or not in is pass break continue yield async await global nonlocal assert del print",
    css: "important media keyframes from to and or not only screen print hover root",
    json: "true false null",
    markdown: "",
    html: "",
  };
  function langOf(path, backendLang) {
    const l = String(backendLang || "").toLowerCase();
    const map = { js: "javascript", jsx: "javascript", mjs: "javascript", ts: "typescript", tsx: "typescript", py: "python", md: "markdown", htm: "html", golang: "go" };
    if (LANG_KEYWORDS[l] !== undefined) return l;
    if (map[l]) return map[l];
    const ext = String(path || "").split(".").pop().toLowerCase();
    return map[ext] || (LANG_KEYWORDS[ext] !== undefined ? ext : "text");
  }
  function highlightCode(code, lang) {
    if (code.length > 220000) return esc(code);
    const keywords = new Set((LANG_KEYWORDS[lang] || "").split(/\s+/).filter(Boolean));
    let re;
    if (lang === "html") {
      re = /(<!--[\s\S]*?-->)|(<\/?[a-zA-Z][^>\s]*|\/?>)|([a-zA-Z-]+)(?==)|("(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*')/g;
      let out = "", last = 0, m;
      while ((m = re.exec(code))) {
        out += esc(code.slice(last, m.index));
        const cls = m[1] ? "tok-com" : m[2] ? "tok-tag" : m[3] ? "tok-attr" : "tok-str";
        out += `<span class="${cls}">${esc(m[0])}</span>`;
        last = m.index + m[0].length;
      }
      return out + esc(code.slice(last));
    }
    const hashComment = lang === "python" || lang === "markdown" || lang === "text";
    re = new RegExp(
      "(\\/\\*[\\s\\S]*?\\*\\/|\\/\\/[^\\n]*" + (hashComment ? "|#[^\\n]*" : "") + ")" + // 1 comentário
      "|(\"(?:[^\"\\\\\\n]|\\\\.)*\"|'(?:[^'\\\\\\n]|\\\\.)*'|`(?:[^`\\\\]|\\\\.)*`)" + // 2 string
      "|(\\b\\d[\\d_]*(?:\\.\\d+)?(?:[eE][+-]?\\d+)?\\b|#[0-9a-fA-F]{3,8}\\b)" + // 3 número/cor
      "|([A-Za-z_$][\\w$]*)" + // 4 palavra
      "|([{}()\\[\\];,.<>=+\\-*\\/%!&|?:]+)", "g"); // 5 pontuação
    let out = "", last = 0, m;
    while ((m = re.exec(code))) {
      out += esc(code.slice(last, m.index));
      let cls = "tok-punc";
      if (m[1]) cls = "tok-com";
      else if (m[2]) cls = "tok-str";
      else if (m[3]) cls = "tok-num";
      else if (m[4]) {
        const after = code.slice(m.index + m[0].length);
        if (keywords.has(m[4])) cls = "tok-kw";
        else if (/^\s*\(/.test(after)) cls = "tok-fn";
        else if (/^\s*:/.test(after) && (lang === "css" || lang === "json" || lang === "javascript" || lang === "typescript")) cls = "tok-prop";
        else cls = "";
      }
      out += cls ? `<span class="${cls}">${esc(m[0])}</span>` : esc(m[0]);
      last = m.index + m[0].length;
      if (m[0] === "") re.lastIndex++;
    }
    return out + esc(code.slice(last));
  }

  async function renderIde(shell) {
    const { body, actions } = shell;
    body.classList.add("no-scroll");
    if (ide.built) { if (!ide.treeLoaded) loadIdeTree(); return; }
    ide.built = true;
    actions.innerHTML = `<span class="hint" style="margin:0"><span class="st-kbd">Ctrl+S</span> salvar · <span class="st-kbd">Ctrl+I</span> editar seleção com IA</span>`;
    body.innerHTML = `
      <div class="ide-mobile-toggles">
        <button class="st-btn small" id="ide-toggle-files">${icon("folder", "sm")}<span>Arquivos</span></button>
        <button class="st-btn small" id="ide-toggle-panel">${icon("layers", "sm")}<span>Agente / Preview</span></button>
      </div>
      <div class="ide-wrap" id="ide-wrap">
        <div class="ide-col ide-col-files" id="ide-col-files">
          <div class="ide-search-box">
            <div class="st-search" style="max-width:none">${icon("search")}
              <input id="ide-search-input" type="text" placeholder="Buscar no projeto…" autocomplete="off"></div>
          </div>
          <div class="ide-search-results" id="ide-search-results"></div>
          <div class="ide-side-head"><b>Arquivos</b>
            <button class="icon-btn" id="ide-tree-refresh" title="Recarregar árvore" style="width:30px;height:30px">${icon("refresh", "sm")}</button></div>
          <div class="ide-tree" id="ide-tree">${loadingHtml("Lendo a pasta do projeto…")}</div>
        </div>
        <div class="ide-divider" id="ide-div-left" title="Arraste pra redimensionar"></div>
        <div class="ide-col ide-col-editor">
          <div class="ide-tabs" id="ide-tabs"></div>
          <div class="ide-editor-bar">
            <span class="ide-path" id="ide-current-path">Nenhum arquivo aberto</span>
            <span class="st-badge warn hidden" id="ide-dirty-badge">alterado</span>
            <button class="st-btn small" id="ide-ai-btn" title="Editar o trecho selecionado com IA (Ctrl+I)">${icon("wand", "sm")}<span>IA na seleção</span></button>
            <button class="st-btn small primary" id="ide-save-btn">${icon("save", "sm")}<span>Salvar</span></button>
          </div>
          <div class="ide-editor" id="ide-editor">
            <div class="ide-empty-editor" id="ide-empty">
              ${icon("code")}
              <div>Abra um arquivo na árvore do lado pra editar.<br>
              Selecione um trecho e aperte <span class="st-kbd">Ctrl+I</span> pra pedir uma edição pra IA — você aprova o diff antes de gravar.</div>
            </div>
            <div class="ide-gutter hidden" id="ide-gutter"></div>
            <div class="ide-code-wrap hidden" id="ide-code-wrap">
              <pre class="ide-highlight" id="ide-highlight" aria-hidden="true"></pre>
              <textarea class="ide-textarea" id="ide-textarea" spellcheck="false" autocomplete="off" autocapitalize="off" aria-label="Editor de código"></textarea>
            </div>
          </div>
          <p class="st-status" id="ide-status" style="padding:0 12px 8px;margin:0"></p>
        </div>
        <div class="ide-divider" id="ide-div-right" title="Arraste pra redimensionar"></div>
        <div class="ide-col ide-col-panel" id="ide-col-panel">
          <div class="ide-panel-tabs" id="ide-panel-tabs">
            <button class="st-tab active" data-panel="agente">${icon("bot", "sm")}<span>Agente</span></button>
            <button class="st-tab" data-panel="preview">${icon("eye", "sm")}<span>Preview</span></button>
            <button class="st-tab" data-panel="git">${icon("git", "sm")}<span>Git</span></button>
            <button class="st-tab" data-panel="terminal">${icon("terminal", "sm")}<span>Terminal</span></button>
          </div>
          <div class="ide-panel-body" id="ide-panel-agente">
            <div class="ide-chat-log" id="ide-chat-log">
              <div class="ide-chat-msg info">Peça pro agente mexer no projeto sem sair da IDE. Escrita e comandos pedem sua aprovação aqui.</div>
            </div>
            <div class="ide-chat-composer">
              <textarea id="ide-chat-input" rows="2" placeholder="Ex.: cria um botão de tema escuro no index.html"></textarea>
              <button class="send" id="ide-chat-send" title="Enviar">${icon("send")}</button>
            </div>
          </div>
          <div class="ide-panel-body hidden" id="ide-panel-preview">
            <div class="ide-preview-bar">
              <input class="st-input" id="ide-preview-path" type="text" value="index.html" autocomplete="off" aria-label="Arquivo da prévia">
              <button class="st-btn small" id="ide-preview-load">${icon("play", "sm")}<span>Abrir</span></button>
              <button class="icon-btn" id="ide-preview-reload" title="Recarregar prévia" style="width:32px;height:32px">${icon("refresh", "sm")}</button>
            </div>
            <div class="ide-device-row" id="ide-device-row">
              <button class="st-tab active" data-device="desktop">${icon("monitor", "sm")}<span>Desktop</span></button>
              <button class="st-tab" data-device="tablet">${icon("tablet", "sm")}<span>Tablet</span></button>
              <button class="st-tab" data-device="celular">${icon("phone", "sm")}<span>Celular</span></button>
              <span class="st-grow"></span>
              <button class="st-tab" id="ide-design-toggle" title="Clique num elemento da prévia e peça o ajuste pra IA">${icon("wand", "sm")}<span>Modo Design</span></button>
            </div>
            <div class="ide-preview-stage">
              <div class="ide-preview-frame" id="ide-preview-frame">
                <iframe id="ide-preview-iframe" title="Prévia do projeto"></iframe>
              </div>
            </div>
            <div class="ide-design-box hidden" id="ide-design-box"></div>
          </div>
          <div class="ide-panel-body hidden" id="ide-panel-git">
            <div class="ide-git" id="ide-git">${loadingHtml("Consultando o Git…")}</div>
          </div>
          <div class="ide-panel-body hidden" id="ide-panel-terminal">
            <pre class="ide-term-log" id="ide-term-log">Saída dos comandos do agente aparece aqui.</pre>
            <div style="padding:11px 12px;border-top:1px solid var(--border)">
              <p class="hint" style="margin:0 0 10px">O terminal integrado completo fica na tela do chat (rodar testes, limpar, fechar).</p>
              <button class="st-btn small" id="ide-open-terminal">${icon("terminal", "sm")}<span>Voltar ao chat e abrir o terminal</span></button>
            </div>
          </div>
        </div>
      </div>`;

    const wrap = $("ide-wrap");
    const makeDraggable = (divider, varName, fromRight) => {
      divider.addEventListener("pointerdown", (e) => {
        e.preventDefault();
        divider.classList.add("dragging");
        const startX = e.clientX;
        const startVal = parseInt(getComputedStyle(wrap).getPropertyValue(varName)) || (fromRight ? 350 : 238);
        const move = (ev) => {
          const delta = fromRight ? startX - ev.clientX : ev.clientX - startX;
          wrap.style.setProperty(varName, Math.max(170, Math.min(560, startVal + delta)) + "px");
        };
        const up = () => {
          divider.classList.remove("dragging");
          window.removeEventListener("pointermove", move);
          window.removeEventListener("pointerup", up);
        };
        window.addEventListener("pointermove", move);
        window.addEventListener("pointerup", up);
      });
    };
    makeDraggable($("ide-div-left"), "--ide-left", false);
    makeDraggable($("ide-div-right"), "--ide-right", true);
    $("ide-toggle-files").onclick = () => $("ide-col-files").classList.toggle("ide-collapsed");
    $("ide-toggle-panel").onclick = () => $("ide-col-panel").classList.toggle("ide-collapsed");
    $("ide-tree-refresh").onclick = () => loadIdeTree();
    $("ide-save-btn").onclick = () => saveIdeFile();
    $("ide-ai-btn").onclick = () => openIdeAiBox();
    $("ide-panel-tabs").querySelectorAll("[data-panel]").forEach((btn) => {
      btn.onclick = () => setIdePanel(btn.dataset.panel);
    });
    $("ide-open-terminal").onclick = () => {
      closeStudio();
      const panel = $("terminal-panel");
      if (panel && panel.classList.contains("hidden")) $("terminal-toggle")?.click();
    };

    /* busca no projeto */
    const searchInput = $("ide-search-input");
    let searchTimer = null;
    const runSearch = async () => {
      const q = searchInput.value.trim();
      const box = $("ide-search-results");
      if (!q) { box.innerHTML = ""; return; }
      box.innerHTML = loadingHtml("Buscando…");
      try {
        const r = await api("/api/ide/search?q=" + encodeURIComponent(q));
        const results = r.results || [];
        if (!results.length) { box.innerHTML = '<p class="hint" style="padding:6px">Nada encontrado pra essa busca.</p>'; return; }
        box.innerHTML = "";
        results.slice(0, 200).forEach((hit) => {
          const btn = document.createElement("button");
          btn.className = "ide-hit";
          btn.innerHTML = "<b></b><span></span>";
          btn.querySelector("b").textContent = `${hit.path}:${hit.line}`;
          btn.querySelector("span").textContent = (hit.text || "").trim();
          btn.onclick = async () => { await openIdeFile(hit.path); gotoIdeLine(hit.line); };
          box.appendChild(btn);
        });
        if (results.length > 200) box.insertAdjacentHTML("beforeend", '<p class="hint" style="padding:6px">Mostrando os 200 primeiros resultados.</p>');
      } catch (e) { errorBox(box, e, runSearch); }
    };
    searchInput.addEventListener("input", () => { clearTimeout(searchTimer); searchTimer = setTimeout(runSearch, 450); });
    searchInput.addEventListener("keydown", (e) => { if (e.key === "Enter") { clearTimeout(searchTimer); runSearch(); } });

    /* editor */
    const ta = $("ide-textarea");
    let highlightTimer = null;
    ta.addEventListener("input", () => {
      const tab = ide.tabs.get(ide.activePath);
      if (!tab) return;
      tab.content = ta.value;
      tab.dirty = tab.content !== tab.savedContent;
      renderIdeTabs();
      clearTimeout(highlightTimer);
      highlightTimer = setTimeout(paintIdeEditor, 90);
    });
    ta.addEventListener("scroll", syncIdeScroll);
    ta.addEventListener("keydown", (e) => {
      if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") { e.preventDefault(); saveIdeFile(); }
      else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "i") { e.preventDefault(); openIdeAiBox(); }
      else if (e.key === "Tab") {
        e.preventDefault();
        const { selectionStart: s, selectionEnd: en } = ta;
        ta.setRangeText("  ", s, en, "end");
        ta.dispatchEvent(new Event("input"));
      }
    });

    /* preview + modo design */
    $("ide-preview-load").onclick = () => loadIdePreview(true);
    $("ide-preview-reload").onclick = () => loadIdePreview(true);
    $("ide-preview-path").addEventListener("keydown", (e) => { if (e.key === "Enter") loadIdePreview(true); });
    $("ide-device-row").querySelectorAll("[data-device]").forEach((btn) => {
      btn.onclick = () => {
        $("ide-device-row").querySelectorAll("[data-device]").forEach((b) => b.classList.toggle("active", b === btn));
        const widths = { desktop: "100%", tablet: "768px", celular: "390px" };
        $("ide-preview-frame").style.maxWidth = widths[btn.dataset.device];
      };
    });
    $("ide-design-toggle").onclick = () => setDesignMode(!ide.designOn);
    $("ide-preview-iframe").addEventListener("load", () => {
      if (ide.designOn) postDesignMode();
    });
    window.addEventListener("message", onDesignPick);

    /* mini chat do agente */
    $("ide-chat-send").onclick = sendIdeChat;
    $("ide-chat-input").addEventListener("keydown", (e) => {
      if (e.key === "Enter" && !e.shiftKey) { e.preventDefault(); sendIdeChat(); }
    });

    loadIdeTree();
    renderIdeTabs();
  }
  function setIdePanel(panel) {
    ide.panel = panel;
    document.querySelectorAll("#ide-panel-tabs [data-panel]").forEach((b) =>
      b.classList.toggle("active", b.dataset.panel === panel));
    ["agente", "preview", "git", "terminal"].forEach((p) =>
      $("ide-panel-" + p)?.classList.toggle("hidden", p !== panel));
    if (panel === "git") loadIdeGit();
    if (panel === "preview" && !ide.previewLoaded) loadIdePreview(false);
  }
  function ideStatus(text, cls) {
    const el = $("ide-status");
    if (el) { el.textContent = text || ""; el.className = "st-status" + (cls ? " " + cls : ""); }
  }

  /* árvore de arquivos */
  async function loadIdeTree() {
    const tree = $("ide-tree");
    if (!tree) return;
    tree.innerHTML = loadingHtml("Lendo a pasta do projeto…");
    try {
      const r = await api("/api/ide/tree?path=" + encodeURIComponent(""));
      ide.treeLoaded = true;
      tree.innerHTML = "";
      const entries = sortEntries(r.entries || []);
      if (!entries.length) {
        tree.innerHTML = emptyBox("folder", "A pasta do projeto está vazia.<br>Peça pro agente criar o primeiro arquivo.");
        return;
      }
      entries.forEach((entry) => tree.appendChild(ideTreeNode(entry)));
    } catch (e) {
      ide.treeLoaded = false;
      errorBox(tree, e, loadIdeTree);
    }
  }
  const sortEntries = (entries) => [...entries].sort((a, b) =>
    (b.dir ? 1 : 0) - (a.dir ? 1 : 0) || String(a.name).localeCompare(String(b.name), "pt-BR"));
  function ideTreeNode(entry) {
    const wrap = document.createElement("div");
    const row = document.createElement("button");
    row.className = "ide-node-row";
    row.title = entry.path;
    if (entry.dir) {
      row.innerHTML = `<span class="ide-chev">${icon("chevR", "sm")}</span>${icon("folder", "sm")}<span class="ide-name"></span>`;
      row.querySelector(".ide-name").textContent = entry.name;
      const children = document.createElement("div");
      children.className = "ide-children hidden";
      let loaded = false;
      row.onclick = async () => {
        const open = children.classList.toggle("hidden") === false;
        row.classList.toggle("open", open);
        if (open && !loaded) {
          loaded = true;
          children.innerHTML = loadingHtml("Abrindo pasta…");
          try {
            const r = await api("/api/ide/tree?path=" + encodeURIComponent(entry.path));
            children.innerHTML = "";
            const kids = sortEntries(r.entries || []);
            if (!kids.length) children.innerHTML = '<p class="hint" style="padding:4px 8px">Pasta vazia.</p>';
            kids.forEach((kid) => children.appendChild(ideTreeNode(kid)));
          } catch (e) { loaded = false; errorBox(children, e, () => row.click()); }
        }
      };
      wrap.append(row, children);
    } else {
      row.innerHTML = `<span style="width:15px;flex:none"></span>${icon("file", "sm")}<span class="ide-name"></span>`;
      row.querySelector(".ide-name").textContent = entry.name;
      if (entry.path === ide.activePath) row.classList.add("active");
      row.onclick = () => openIdeFile(entry.path);
      wrap.appendChild(row);
    }
    return wrap;
  }

  /* abas + editor */
  async function openIdeFile(path) {
    if (!path) return;
    if (ide.tabs.has(path)) { activateIdeTab(path); return; }
    ideStatus("Abrindo " + path + "…");
    try {
      const r = await api("/api/ide/file?path=" + encodeURIComponent(path));
      if (r.ok === false) throw new Error(r.error || "Não consegui abrir o arquivo.");
      ide.tabs.set(path, {
        path, name: baseName(path), content: r.content ?? "", savedContent: r.content ?? "",
        lang: langOf(path, r.lang), dirty: false,
      });
      activateIdeTab(path);
      ideStatus("");
    } catch (e) { ideStatus(e.message, "err"); toast(e.message, true); }
  }
  function activateIdeTab(path) {
    ide.activePath = path;
    renderIdeTabs();
    paintIdeEditor(true);
    document.querySelectorAll("#ide-tree .ide-node-row").forEach((row) =>
      row.classList.toggle("active", row.title === path));
  }
  function renderIdeTabs() {
    const bar = $("ide-tabs");
    if (!bar) return;
    bar.innerHTML = "";
    ide.tabs.forEach((tab) => {
      const el = document.createElement("span");
      el.className = "ide-tab" + (tab.path === ide.activePath ? " active" : "");
      el.title = tab.path;
      el.innerHTML = `${tab.dirty ? '<span class="ide-dirty" title="Alterações não salvas"></span>' : ""}<span class="ide-tab-name"></span><button class="ide-tab-x" title="Fechar aba">${icon("x", "sm")}</button>`;
      el.querySelector(".ide-tab-name").textContent = tab.name;
      el.onclick = () => activateIdeTab(tab.path);
      el.querySelector(".ide-tab-x").onclick = async (e) => {
        e.stopPropagation();
        if (tab.dirty) {
          const ok = await confirmDialog({
            title: "Fechar sem salvar?", iconName: "alert", danger: true, confirmLabel: "Fechar e descartar",
            bodyHtml: `<p><b>${esc(tab.name)}</b> tem alterações não salvas. Fechar a aba descarta essas alterações.</p>`,
          });
          if (!ok) return;
        }
        ide.tabs.delete(tab.path);
        if (ide.activePath === tab.path) {
          const next = [...ide.tabs.keys()].pop() || null;
          ide.activePath = next;
          if (next) activateIdeTab(next); else { renderIdeTabs(); paintIdeEditor(true); }
        } else renderIdeTabs();
      };
      bar.appendChild(el);
    });
    const tab = ide.tabs.get(ide.activePath);
    $("ide-current-path").textContent = tab ? tab.path : "Nenhum arquivo aberto";
    $("ide-dirty-badge").classList.toggle("hidden", !(tab && tab.dirty));
    $("ide-save-btn").disabled = !tab;
    $("ide-ai-btn").disabled = !tab;
  }
  function paintIdeEditor(resetScroll) {
    const tab = ide.tabs.get(ide.activePath);
    const empty = $("ide-empty"), gutter = $("ide-gutter"), wrap = $("ide-code-wrap");
    if (!empty) return;
    if (!tab) {
      empty.classList.remove("hidden"); gutter.classList.add("hidden"); wrap.classList.add("hidden");
      return;
    }
    empty.classList.add("hidden"); gutter.classList.remove("hidden"); wrap.classList.remove("hidden");
    const ta = $("ide-textarea");
    if (ta.value !== tab.content) ta.value = tab.content;
    const lines = tab.content.split("\n").length;
    gutter.innerHTML = Array.from({ length: lines }, (_, i) => `<div>${i + 1}</div>`).join("");
    $("ide-highlight").innerHTML = highlightCode(tab.content, tab.lang) + "\n";
    if (resetScroll) { ta.scrollTop = 0; ta.scrollLeft = 0; }
    syncIdeScroll();
  }
  function syncIdeScroll() {
    const ta = $("ide-textarea"), hl = $("ide-highlight"), gutter = $("ide-gutter");
    if (!ta || !hl) return;
    hl.scrollTop = ta.scrollTop;
    hl.scrollLeft = ta.scrollLeft;
    if (gutter) gutter.scrollTop = ta.scrollTop;
  }
  function gotoIdeLine(line) {
    const ta = $("ide-textarea");
    const tab = ide.tabs.get(ide.activePath);
    if (!ta || !tab || !line) return;
    const lines = tab.content.split("\n");
    const idx = Math.max(0, Math.min(lines.length - 1, line - 1));
    let pos = 0;
    for (let i = 0; i < idx; i++) pos += lines[i].length + 1;
    ta.focus();
    ta.setSelectionRange(pos, pos + (lines[idx] || "").length);
    ta.scrollTop = Math.max(0, idx * 20 - 80);
    syncIdeScroll();
  }
  async function saveIdeFile(tabArg) {
    const tab = tabArg || ide.tabs.get(ide.activePath);
    if (!tab) { ideStatus("Abra um arquivo antes de salvar.", "err"); return false; }
    ideStatus("Salvando " + tab.name + "…");
    try {
      const r = await api("/api/ide/write", { path: tab.path, content: tab.content });
      if (r.ok === false) throw new Error(r.error || "Não consegui salvar.");
      tab.savedContent = tab.content;
      tab.dirty = false;
      renderIdeTabs();
      ideStatus(tab.name + " salvo.", "ok");
      if (/\.(html?|css|m?js)$/i.test(tab.path) && ide.previewLoaded) loadIdePreview(true);
      return true;
    } catch (e) {
      ideStatus(e.message, "err");
      toast(e.message, true);
      return false;
    }
  }

  /* Ctrl+I: edição com IA na seleção */
  function openIdeAiBox() {
    const tab = ide.tabs.get(ide.activePath);
    if (!tab) { ideStatus("Abra um arquivo pra usar a IA na seleção.", "err"); return; }
    document.querySelector(".ide-ai-box")?.remove();
    const ta = $("ide-textarea");
    const selStart = ta.selectionStart, selEnd = ta.selectionEnd;
    const selection = tab.content.slice(selStart, selEnd);
    const box = document.createElement("div");
    box.className = "ide-ai-box";
    box.innerHTML = `
      <div class="st-field"><label>${selection ? `Editar o trecho selecionado (${selection.length} caracteres)` : "Editar o arquivo inteiro com IA"}</label>
        <input type="text" id="ide-ai-instruction" placeholder="Ex.: deixa esse botão maior e com sombra" autocomplete="off"></div>
      <p class="hint">${selection ? "A IA propõe a troca só desse trecho." : "Nada selecionado: a IA propõe o arquivo inteiro. Selecione um trecho pra uma edição menor."} Você aprova o diff antes de gravar.</p>
      <div class="st-row" style="justify-content:flex-end;margin-top:10px">
        <button class="st-btn small" data-act="cancel">Cancelar</button>
        <button class="st-btn small primary" data-act="send">${icon("wand", "sm")}<span>Pedir pra IA</span></button>
      </div>
      <p class="st-status" data-role="status"></p>`;
    $("ide-editor").appendChild(box);
    const input = box.querySelector("#ide-ai-instruction");
    input.focus();
    box.querySelector('[data-act="cancel"]').onclick = () => box.remove();
    const send = async () => {
      const instruction = input.value.trim();
      const status = box.querySelector('[data-role="status"]');
      if (!instruction) { status.textContent = "Escreva o que você quer ajustar."; status.className = "st-status err"; return; }
      const btn = box.querySelector('[data-act="send"]');
      btn.disabled = true;
      status.textContent = "A IA está preparando a edição…";
      status.className = "st-status";
      try {
        const r = await api("/api/ide/ai-edit", { path: tab.path, selection, instruction, full: !selection });
        if (r.ok === false) throw new Error(r.error || "A IA não conseguiu propor a edição.");
        const proposed = r.proposed ?? "";
        box.remove();
        const oldText = selection || tab.content;
        const approved = await diffDialog({
          title: "Edição proposta em " + tab.name, diff: r.diff, oldText, newText: proposed,
          approveLabel: "Aprovar, aplicar e salvar",
        });
        if (!approved) { ideStatus("Edição da IA recusada. Nada foi gravado."); return; }
        tab.content = selection
          ? tab.content.slice(0, selStart) + proposed + tab.content.slice(selEnd)
          : proposed;
        tab.dirty = tab.content !== tab.savedContent;
        paintIdeEditor();
        renderIdeTabs();
        await saveIdeFile(tab);
      } catch (e) {
        btn.disabled = false;
        status.textContent = e.message;
        status.className = "st-status err";
      }
    };
    box.querySelector('[data-act="send"]').onclick = send;
    input.addEventListener("keydown", (e) => {
      if (e.key === "Enter") send();
      if (e.key === "Escape") box.remove();
    });
  }

  /* preview + modo design */
  function loadIdePreview(bustCache) {
    const input = $("ide-preview-path");
    const path = (input?.value || "index.html").trim().replace(/^\/+/, "") || "index.html";
    ide.previewPath = path;
    ide.previewLoaded = true;
    const src = "/preview/" + path.split("/").map(encodeURIComponent).join("/") + (bustCache ? "?t=" + Date.now() : "");
    $("ide-preview-iframe").src = src;
  }
  function postDesignMode() {
    const frame = $("ide-preview-iframe");
    try { frame.contentWindow?.postMessage({ type: ide.designOn ? "fc-design-on" : "fc-design-off" }, location.origin); } catch { /* prévia ainda carregando */ }
  }
  function setDesignMode(on) {
    ide.designOn = on;
    $("ide-design-toggle")?.classList.toggle("active", on);
    if (on && !ide.previewLoaded) loadIdePreview(false);
    postDesignMode();
    const box = $("ide-design-box");
    if (on) {
      box.classList.remove("hidden");
      box.innerHTML = `<p class="hint" style="margin:0">${icon("wand", "sm")} Modo Design ligado: clique num elemento da prévia e diga o que ajustar.</p>`;
    } else {
      box.classList.add("hidden");
      box.innerHTML = "";
      ide.designPick = null;
    }
  }
  function onDesignPick(e) {
    if (e.origin !== location.origin) return;
    if (!e.data || e.data.type !== "fc-design-pick" || !ide.designOn) return;
    ide.designPick = e.data;
    const box = $("ide-design-box");
    box.classList.remove("hidden");
    const label = [e.data.tag, e.data.classes ? "." + String(e.data.classes).trim().split(/\s+/).join(".") : ""].join("");
    box.innerHTML = `
      <p style="margin:0 0 4px;font-size:13px">Elemento escolhido: <code></code></p>
      <p class="hint" style="margin:0 0 10px"></p>
      <div class="st-row">
        <input class="st-input st-grow" id="ide-design-instruction" type="text" placeholder="O que ajustar? Ex.: título maior e centralizado" autocomplete="off">
        <button class="st-btn small primary" id="ide-design-apply">${icon("wand", "sm")}<span>Ajustar com IA</span></button>
      </div>
      <p class="st-status" id="ide-design-status"></p>`;
    box.querySelector("code").textContent = e.data.selector || label || "elemento";
    box.querySelector(".hint").textContent = e.data.text ? "Texto: “" + String(e.data.text).slice(0, 140) + "”" : "";
    const input = box.querySelector("#ide-design-instruction");
    input.focus();
    const apply = async () => {
      const instruction = input.value.trim();
      const status = box.querySelector("#ide-design-status");
      if (!instruction) { status.textContent = "Escreva o que você quer ajustar nesse elemento."; status.className = "st-status err"; return; }
      const btn = box.querySelector("#ide-design-apply");
      btn.disabled = true;
      status.textContent = "A IA está preparando o ajuste…";
      status.className = "st-status";
      try {
        const pick = ide.designPick || {};
        const r = await api("/api/ide/design-edit", {
          path: ide.previewPath, element: pick.selector || label, instruction,
          selector: pick.selector || "", tag: pick.tag || "", text: pick.text || "", classes: pick.classes || "",
        });
        if (r.ok === false) throw new Error(r.error || "A IA não conseguiu propor o ajuste.");
        const proposed = r.proposed ?? "";
        const tab = ide.tabs.get(ide.previewPath);
        const approved = await diffDialog({
          title: "Ajuste de design em " + ide.previewPath, diff: r.diff,
          oldText: tab ? tab.content : "", newText: proposed, approveLabel: "Aprovar, gravar e recarregar",
        });
        if (!approved) { status.textContent = "Ajuste recusado. Nada foi gravado."; btn.disabled = false; return; }
        const w = await api("/api/ide/write", { path: ide.previewPath, content: proposed });
        if (w.ok === false) throw new Error(w.error || "Não consegui gravar o ajuste.");
        if (tab) { tab.content = proposed; tab.savedContent = proposed; tab.dirty = false; paintIdeEditor(); renderIdeTabs(); }
        status.textContent = "Ajuste gravado. Recarregando a prévia…";
        status.className = "st-status ok";
        loadIdePreview(true);
      } catch (err) {
        btn.disabled = false;
        status.textContent = err.message;
        status.className = "st-status err";
      }
    };
    box.querySelector("#ide-design-apply").onclick = apply;
    input.addEventListener("keydown", (e) => { if (e.key === "Enter") apply(); });
  }

  /* painel Git (status; ações ficam em Configurações → GitHub) */
  async function loadIdeGit() {
    const box = $("ide-git");
    if (!box) return;
    box.innerHTML = loadingHtml("Consultando o Git…");
    try {
      const st = await api("/api/github/state");
      const changed = st.changed || [];
      const commits = st.commits || [];
      box.innerHTML = `
        <h4>Conta GitHub</h4>
        <p>${st.connected ? `${icon("check", "sm")} Conectado como <b></b>` : "Não conectado ainda."}</p>
        <h4>Projeto</h4>
        <p><code class="git-project"></code></p>
        ${!st.git ? '<p class="hint">Git não encontrado neste computador. Instale o Git pra usar branch, commit e push.</p>'
          : !st.isRepo ? '<p class="hint">Esta pasta ainda não é um repositório git.</p>'
          : `<h4>Repositório</h4>
             <p>Branch: <code class="git-branch"></code></p>
             ${st.remote ? '<p>Remoto: <code class="git-remote"></code></p>' : '<p class="hint">Sem remoto configurado.</p>'}
             <h4>Arquivos alterados (${changed.length})</h4>
             ${changed.length ? '<ul class="git-changed"></ul>' : '<p class="hint">Nada alterado. Tudo commitado.</p>'}
             <h4>Commits recentes</h4>
             ${commits.length ? '<ul class="git-commits"></ul>' : '<p class="hint">Nenhum commit ainda.</p>'}`}
        <div class="st-note" style="margin-top:16px">${icon("info", "sm")}<span>Criar repositório, commitar, branch, push e pull request ficam em <b>Configurações → GitHub</b>, sempre com a sua confirmação.</span></div>
        <div class="st-row" style="margin-top:12px">
          <button class="st-btn small" id="ide-git-settings">${icon("git", "sm")}<span>Abrir Configurações</span></button>
          <button class="st-btn small" id="ide-git-refresh">${icon("refresh", "sm")}<span>Atualizar status</span></button>
        </div>`;
      if (st.connected && box.querySelector("b")) box.querySelector("b").textContent = st.user || "";
      box.querySelector(".git-project").textContent = st.project || "";
      if (st.isRepo) {
        box.querySelector(".git-branch").textContent = st.branch || "—";
        const remote = box.querySelector(".git-remote");
        if (remote) remote.textContent = st.remote;
        const changedUl = box.querySelector(".git-changed");
        if (changedUl) changed.forEach((f) => { const li = document.createElement("li"); li.textContent = f; changedUl.appendChild(li); });
        const commitsUl = box.querySelector(".git-commits");
        if (commitsUl) commits.forEach((c) => { const li = document.createElement("li"); li.textContent = c; commitsUl.appendChild(li); });
      }
      box.querySelector("#ide-git-settings").onclick = () => $("settings-btn")?.click();
      box.querySelector("#ide-git-refresh").onclick = loadIdeGit;
    } catch (e) { errorBox(box, e, loadIdeGit); }
  }

  /* mini chat do agente dentro da IDE */
  function ideChatAdd(cls, text) {
    const log = $("ide-chat-log");
    const div = document.createElement("div");
    div.className = "ide-chat-msg " + cls;
    if (cls === "tool") div.innerHTML = icon("terminal", "sm") + "<span></span>", div.querySelector("span").textContent = text;
    else div.textContent = text;
    log.appendChild(div);
    log.scrollTop = log.scrollHeight;
    return div;
  }
  async function sendIdeChat() {
    if (ide.chatBusy) return;
    const input = $("ide-chat-input");
    const text = input.value.trim();
    if (!text) return;
    input.value = "";
    ide.chatBusy = true;
    $("ide-chat-send").disabled = true;
    ideChatAdd("user", text);
    const thinking = ideChatAdd("info", "Pensando…");
    let assistantDiv = null, fullText = "";
    const ensureAssistant = () => {
      thinking.remove();
      if (!assistantDiv) assistantDiv = ideChatAdd("assistant", "");
      return assistantDiv;
    };
    try {
      const st = await appState();
      const provider = st.provider || "";
      await sse("/api/chat", {
        message: text, effort: st.effort, mode: st.mode, provider,
        model: ((st.providers || {})[provider] || {}).model,
      }, (ev) => {
        if (ev.type === "token") { fullText += ev.text || ""; ensureAssistant().textContent = fullText; }
        else if (ev.type === "tool") { thinking.remove(); ideChatAdd("tool", ev.text || ""); assistantDiv = null; fullText = ""; }
        else if (ev.type === "approval") { thinking.remove(); $("ide-chat-log").appendChild(approvalCard(ev)); }
        else if (ev.type === "diff") {
          thinking.remove();
          const card = document.createElement("div");
          card.className = "ide-chat-msg info";
          card.innerHTML = `<b></b>`;
          card.querySelector("b").textContent = (ev.title || "Arquivo") + " alterado (" + (ev.detail || "") + ")";
          card.appendChild(diffHtmlEl(diffLines(ev.diff)));
          $("ide-chat-log").appendChild(card);
          loadIdeTree();
        }
        else if (ev.type === "terminal") {
          ide.termLog += (ide.termLog ? "\n" : "") + (ev.text || "");
          const term = $("ide-term-log");
          if (term) { term.textContent = ide.termLog.slice(-40000); term.scrollTop = term.scrollHeight; }
        }
        else if (ev.type === "done") {
          thinking.remove();
          const finalText = fullText || ev.text || "";
          if (finalText) ensureAssistant().textContent = finalText;
          loadIdeTree();
        }
        else if (ev.type === "error" || ev.type === "needs_api" || ev.type === "info" || ev.type === "plan") {
          thinking.remove();
          ideChatAdd("info", ev.text || "");
        }
        const log = $("ide-chat-log");
        if (log) log.scrollTop = log.scrollHeight;
      });
    } catch (e) {
      thinking.remove();
      ideChatAdd("info", e.message);
    }
    ide.chatBusy = false;
    const sendBtn = $("ide-chat-send");
    if (sendBtn) sendBtn.disabled = false;
    input.focus();
  }

  /* ================= 3. Assistentes + Skills ================= */
  const assistState = { tab: "assistentes", assistants: [], activeAssistant: null, category: "Todas", query: "",
    skills: [], activeSkill: "", skillQuery: "", discovered: null };
  async function renderAssistentes(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    if (window.openEmpresa) {
      const btn = document.createElement("button");
      btn.className = "st-btn small";
      btn.innerHTML = icon("building", "sm") + "<span>Usar na Empresa</span>";
      btn.title = "Abrir a Empresa 3D com a equipe trabalhando";
      btn.onclick = () => openEmpresaFromStudio("");
      actions.appendChild(btn);
    }
    body.innerHTML = `
      <div class="st-toolbar">
        <div class="st-tabs" id="assist-tabs">
          <button class="st-tab ${assistState.tab === "assistentes" ? "active" : ""}" data-tab="assistentes">${icon("bot", "sm")}<span>Assistentes</span></button>
          <button class="st-tab ${assistState.tab === "skills" ? "active" : ""}" data-tab="skills">${icon("book", "sm")}<span>Skills</span></button>
        </div>
        <span class="st-grow"></span>
        <div class="st-search">${icon("search")}<input id="assist-search" type="text" placeholder="Buscar…" autocomplete="off"></div>
      </div>
      <div id="assist-content">${loadingHtml("Carregando…")}</div>`;
    body.querySelectorAll("#assist-tabs [data-tab]").forEach((btn) => {
      btn.onclick = () => { assistState.tab = btn.dataset.tab; renderAssistentes(shell); };
    });
    const search = body.querySelector("#assist-search");
    search.value = assistState.tab === "assistentes" ? assistState.query : assistState.skillQuery;
    search.placeholder = assistState.tab === "assistentes" ? "Buscar assistente…" : "Buscar skill…";
    search.addEventListener("input", () => {
      if (assistState.tab === "assistentes") { assistState.query = search.value; paintAssistants(body); }
      else { assistState.skillQuery = search.value; paintSkills(body); }
    });
    if (assistState.tab === "assistentes") await loadAssistants(shell);
    else await loadSkills(shell);
  }
  async function loadAssistants(shell) {
    const content = shell.body.querySelector("#assist-content");
    content.innerHTML = loadingHtml("Buscando assistentes…");
    try {
      const r = await api("/api/assistants");
      assistState.assistants = r.assistants || [];
      assistState.activeAssistant = r.active || null;
      paintAssistants(shell.body);
    } catch (e) { errorBox(content, e, () => loadAssistants(shell)); }
  }
  function paintAssistants(body) {
    const content = body.querySelector("#assist-content");
    if (!content) return;
    const categories = ["Todas", ...new Set(assistState.assistants.map((a) => a.category).filter(Boolean))];
    if (!categories.includes(assistState.category)) assistState.category = "Todas";
    const q = assistState.query.trim().toLowerCase();
    const visible = assistState.assistants.filter((a) =>
      (assistState.category === "Todas" || a.category === assistState.category) &&
      (!q || `${a.name} ${a.category} ${a.desc} ${a.role}`.toLowerCase().includes(q)));
    content.innerHTML = `
      <div class="st-toolbar" id="assist-categories" style="margin-bottom:12px"></div>
      <p class="hint" style="margin:0 0 12px">${visible.length} de ${assistState.assistants.length} assistentes${assistState.activeAssistant ? " · um ativo agora" : " · nenhum ativo"}.</p>
      <div class="st-grid" id="assist-grid"></div>`;
    const catBox = content.querySelector("#assist-categories");
    categories.forEach((cat) => {
      const btn = document.createElement("button");
      btn.className = "st-tab" + (assistState.category === cat ? " active" : "");
      btn.textContent = cat;
      btn.onclick = () => { assistState.category = cat; paintAssistants(body); };
      catBox.appendChild(btn);
    });
    const grid = content.querySelector("#assist-grid");
    if (!visible.length) {
      grid.outerHTML = emptyBox("bot", "Nenhum assistente bate com essa busca/categoria.");
      return;
    }
    visible.forEach((a) => {
      const isActive = assistState.activeAssistant === a.id;
      const card = document.createElement("div");
      card.className = "st-card st-assistant" + (isActive ? " current" : "");
      card.style.setProperty("--st-color", safeColor(a.color));
      card.innerHTML = `
        <span class="st-cat"></span>
        <h4><span class="st-dot" data-pattern="${rolePattern(a.role)}" style="background-color:${safeColor(a.color)}"></span><span class="st-grow"></span>
          ${isActive ? '<span class="st-badge solid">ativo</span>' : ""}</h4>
        <p class="assist-desc"></p>
        ${a.role ? `<p>${icon("users", "sm")} Papel na equipe: <b class="assist-role"></b></p>` : ""}
        <div class="st-foot">
          <button class="st-btn small ${isActive ? "" : "primary"}" data-act="toggle">${icon(isActive ? "x" : "check", "sm")}<span>${isActive ? "Desativar" : "Ativar"}</span></button>
          ${window.openEmpresa ? `<button class="st-btn small" data-act="empresa">${icon("building", "sm")}<span>Usar na Empresa</span></button>` : ""}
        </div>`;
      card.querySelector(".st-cat").textContent = a.category || "Geral";
      card.querySelector("h4 .st-grow").textContent = a.name || a.id;
      card.querySelector(".assist-desc").textContent = a.desc || "";
      const roleEl = card.querySelector(".assist-role");
      if (roleEl) roleEl.textContent = roleName(a.role);
      const activate = async (id) => {
        const r = await api("/api/assistant", { id });
        if (r.ok === false) throw new Error(r.error || "Não consegui trocar o assistente.");
        assistState.activeAssistant = id || null;
      };
      card.querySelector('[data-act="toggle"]').onclick = async (e) => {
        e.currentTarget.disabled = true;
        try {
          await activate(isActive ? "" : a.id);
          toast(isActive ? "Assistente desativado." : a.name + " ativado.");
          paintAssistants(body);
        } catch (err) { e.currentTarget.disabled = false; toast(err.message, true); }
      };
      const empresaBtn = card.querySelector('[data-act="empresa"]');
      if (empresaBtn) empresaBtn.onclick = async () => {
        try { if (!isActive) await activate(a.id); } catch (err) { toast(err.message, true); return; }
        openEmpresaFromStudio("");
      };
      grid.appendChild(card);
    });
  }
  async function loadSkills(shell) {
    const content = shell.body.querySelector("#assist-content");
    content.innerHTML = loadingHtml("Buscando skills…");
    try {
      const r = await api("/api/skills");
      assistState.skills = r.skills || [];
      assistState.activeSkill = r.active || "";
      paintSkills(shell.body);
    } catch (e) { errorBox(content, e, () => loadSkills(shell)); }
  }
  function paintSkills(body) {
    const content = body.querySelector("#assist-content");
    if (!content) return;
    const q = assistState.skillQuery.trim().toLowerCase();
    const visible = assistState.skills.filter((s) =>
      !q || `${s.name} ${s.desc} ${s.source}`.toLowerCase().includes(q));
    content.innerHTML = `
      <div class="st-note" style="margin-bottom:14px">${icon("info", "sm")}<span>Skill ativa vale pra conversa do agente (o mesmo de <span class="st-kbd">/skill nome</span> no chat). Você também pode <b>descobrir skills de outras CLIs</b> instaladas neste computador e importar com a sua confirmação.</span></div>
      <div class="st-toolbar">
        <button class="st-btn small" id="skills-discover">${icon("search", "sm")}<span>Descobrir em outras CLIs</span></button>
        <span class="hint" style="margin:0">${assistState.skills.length} skill(s) na biblioteca${assistState.activeSkill ? " · ativa: " + esc(assistState.activeSkill) : ""}.</span>
      </div>
      <div id="skills-discovered"></div>
      <div class="st-grid" id="skills-grid" style="margin-top:6px"></div>`;
    content.querySelector("#skills-discover").onclick = async (e) => {
      const btn = e.currentTarget;
      btn.disabled = true;
      const box = content.querySelector("#skills-discovered");
      box.innerHTML = loadingHtml("Procurando skills em outras CLIs…");
      try {
        const r = await api("/api/skills/discover");
        assistState.discovered = r.found || [];
        paintDiscovered(body);
      } catch (err) { errorBox(box, err, () => btn.click()); }
      btn.disabled = false;
    };
    if (assistState.discovered) paintDiscovered(body);
    const grid = content.querySelector("#skills-grid");
    if (!visible.length) {
      grid.outerHTML = emptyBox("book", assistState.skills.length
        ? "Nenhuma skill bate com essa busca."
        : "Nenhuma skill na biblioteca ainda.<br>Descubra em outras CLIs aqui em cima ou crie a sua em Configurações → Skills.");
      return;
    }
    visible.forEach((s) => {
      const isActive = assistState.activeSkill === s.name;
      const card = document.createElement("div");
      card.className = "st-card" + (isActive ? " current" : "");
      card.innerHTML = `
        <h4>${icon("book")}<span class="st-grow"></span>${isActive ? '<span class="st-badge solid">ativa</span>' : ""}</h4>
        <p class="skill-desc"></p>
        <p class="st-skill-path"></p>
        <div class="st-foot">
          <button class="st-btn small ${isActive ? "" : "primary"}">${icon(isActive ? "x" : "check", "sm")}<span>${isActive ? "Desativar" : "Ativar"}</span></button>
        </div>`;
      card.querySelector("h4 .st-grow").textContent = s.name;
      card.querySelector(".skill-desc").textContent = s.desc || "";
      card.querySelector(".st-skill-path").textContent = s.source ? "Fonte: " + s.source : "";
      card.querySelector("button").onclick = async (e) => {
        e.currentTarget.disabled = true;
        try {
          const r = await api("/api/skill", { name: isActive ? "off" : s.name });
          if (r.ok === false) throw new Error(r.error || "Não consegui trocar a skill.");
          assistState.activeSkill = r.activeSkill ?? (isActive ? "" : s.name);
          toast(isActive ? "Skill desativada." : "Skill " + s.name + " ativada.");
          paintSkills(body);
        } catch (err) { e.currentTarget.disabled = false; toast(err.message, true); }
      };
      grid.appendChild(card);
    });
  }
  function paintDiscovered(body) {
    const box = body.querySelector("#skills-discovered");
    if (!box) return;
    const found = assistState.discovered || [];
    if (!found.length) {
      box.innerHTML = '<p class="hint" style="margin:4px 0 12px">Nenhuma skill encontrada em outras CLIs neste computador.</p>';
      return;
    }
    box.innerHTML = `<h3 style="font-size:14px;margin:6px 0 10px">Encontradas em outras CLIs (${found.length})</h3><div class="st-grid"></div>`;
    const grid = box.querySelector(".st-grid");
    found.forEach((s) => {
      const already = assistState.skills.some((x) => x.name === s.name);
      const card = document.createElement("div");
      card.className = "st-card";
      card.innerHTML = `
        <h4>${icon("book")}<span class="st-grow"></span>${already ? '<span class="st-badge ok">já na biblioteca</span>' : ""}</h4>
        <p class="skill-desc"></p>
        <p class="st-skill-path"></p>
        <div class="st-foot">
          <button class="st-btn small primary" ${already ? "disabled" : ""}>${icon("download", "sm")}<span>Importar</span></button>
        </div>
        <p class="st-status" style="margin:0"></p>`;
      card.querySelector("h4 .st-grow").textContent = s.name || baseName(s.path);
      card.querySelector(".skill-desc").textContent = s.desc || "";
      card.querySelector(".st-skill-path").textContent = [s.source, s.path].filter(Boolean).join(" · ");
      const status = card.querySelector(".st-status");
      card.querySelector("button").onclick = async (e) => {
        const ok = await confirmDialog({
          title: "Importar skill?", iconName: "download", confirmLabel: "Importar skill",
          bodyHtml: `<p>Importar <b>${esc(s.name || "")}</b> de:</p><p><code>${esc(s.path || "")}</code></p>
            <p>Skill é instrução pro agente: ela passa a valer quando você ativá-la. Só importe de fontes em que você confia.</p>`,
        });
        if (!ok) return;
        e.currentTarget.disabled = true;
        status.textContent = "Importando…";
        try {
          const r = await api("/api/skills/import", { path: s.path });
          const warnings = (r.warnings || []).filter(Boolean);
          if (r.ok === false) throw new Error([r.error || "Não consegui importar.", ...warnings].join(" "));
          status.textContent = warnings.length ? "Importada com avisos: " + warnings.join(" · ") : "Skill importada pra biblioteca.";
          status.className = "st-status " + (warnings.length ? "" : "ok");
          toast("Skill " + (s.name || "") + " importada.");
          const fresh = await api("/api/skills");
          assistState.skills = fresh.skills || assistState.skills;
          assistState.activeSkill = fresh.active || assistState.activeSkill;
          paintSkills(body);
        } catch (err) {
          e.currentTarget.disabled = false;
          status.textContent = err.message;
          status.className = "st-status err";
        }
      };
      grid.appendChild(card);
    });
  }

  /* ================= 4. Equipes ================= */
  const teamsState = { teams: [], editingId: null, running: false };
  async function renderEquipes(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    const newBtn = document.createElement("button");
    newBtn.className = "st-btn small primary";
    newBtn.innerHTML = icon("plus", "sm") + "<span>Nova equipe</span>";
    newBtn.onclick = () => openTeamForm(shell, null);
    actions.appendChild(newBtn);
    if (window.openEmpresa) {
      const btn = document.createElement("button");
      btn.className = "st-btn small";
      btn.innerHTML = icon("building", "sm") + "<span>Ver a Empresa 3D</span>";
      btn.onclick = () => openEmpresaFromStudio("");
      actions.appendChild(btn);
    }
    body.innerHTML = `<div id="teams-content">${loadingHtml("Buscando equipes…")}</div>
      <div id="teams-run"></div>`;
    try {
      const r = await api("/api/teams");
      teamsState.teams = r.teams || [];
      paintTeams(shell);
    } catch (e) {
      errorBox(body.querySelector("#teams-content"), e, () => renderEquipes(shell));
    }
  }
  function memoryNoteText(note) {
    if (typeof note === "string") return note;
    return note?.text || note?.note || note?.body || note?.title || JSON.stringify(note);
  }
  function paintTeams(shell) {
    const content = shell.body.querySelector("#teams-content");
    if (!teamsState.teams.length) {
      content.innerHTML = emptyBox("users", "Nenhuma equipe ainda.<br>Clique em <b>Nova equipe</b> e escolha os papéis.");
      return;
    }
    content.innerHTML = '<div class="st-grid"></div>';
    const grid = content.querySelector(".st-grid");
    teamsState.teams.forEach((team) => {
      const roles = team.roles || [];
      const memory = team.memory || [];
      const card = document.createElement("div");
      card.className = "st-card";
      card.innerHTML = `
        <h4>${icon("users")}<span class="st-grow"></span>${team.builtin ? '<span class="st-badge">do FreeCode</span>' : '<span class="st-badge ok">sua equipe</span>'}</h4>
        <p class="team-desc"></p>
        <div class="st-row team-roles"></div>
        ${memory.length ? `<div><p class="hint" style="margin:0 0 5px">Memória da equipe (${memory.length})</p><ul class="st-memory-list"></ul></div>` : '<p class="hint" style="margin:0">Sem memória guardada ainda.</p>'}
        <div class="st-row">
          <input class="st-input st-grow team-note" type="text" placeholder="Adicionar nota de memória…" autocomplete="off">
          <button class="st-btn small" data-act="note">${icon("plus", "sm")}<span>Nota</span></button>
        </div>
        <div class="st-row">
          <input class="st-input st-grow team-task" type="text" placeholder="Tarefa pra essa equipe…" autocomplete="off">
          <button class="st-btn small primary" data-act="run">${icon("play", "sm")}<span>Rodar</span></button>
        </div>
        <div class="st-foot">
          ${team.builtin ? "" : `<button class="st-btn small" data-act="edit">${icon("pen", "sm")}<span>Editar</span></button>
          <button class="st-btn small danger" data-act="delete">${icon("trash", "sm")}<span>Apagar</span></button>`}
        </div>`;
      card.querySelector("h4 .st-grow").textContent = team.name || "Equipe";
      card.querySelector(".team-desc").textContent = team.desc || "";
      const rolesBox = card.querySelector(".team-roles");
      roles.forEach((role) => {
        const selo = document.createElement("span");
        selo.className = "st-tag";
        selo.innerHTML = `<span class="st-dot" data-pattern="${rolePattern(role)}" style="background-color:${roleColor(role)};width:8px;height:8px"></span><span></span>`;
        selo.querySelector("span:last-child").textContent = roleName(role);
        rolesBox.appendChild(selo);
      });
      const memList = card.querySelector(".st-memory-list");
      if (memList) memory.slice(-4).forEach((note) => {
        const li = document.createElement("li");
        li.textContent = memoryNoteText(note);
        memList.appendChild(li);
      });
      const noteInput = card.querySelector(".team-note");
      const addNote = async () => {
        const note = noteInput.value.trim();
        if (!note) { noteInput.focus(); return; }
        try {
          const r = await api("/api/teams/memory", { id: team.id, note });
          if (r.ok === false) throw new Error(r.error || "Não consegui guardar a nota.");
          toast("Nota guardada na memória da equipe.");
          renderEquipes(shell);
        } catch (e) { toast(e.message, true); }
      };
      card.querySelector('[data-act="note"]').onclick = addNote;
      noteInput.addEventListener("keydown", (e) => { if (e.key === "Enter") addNote(); });
      const taskInput = card.querySelector(".team-task");
      const run = () => {
        const task = taskInput.value.trim();
        if (!task) { taskInput.focus(); toast("Escreva a tarefa pra equipe.", true); return; }
        runTeamFromStudio(shell, team, task);
      };
      card.querySelector('[data-act="run"]').onclick = run;
      taskInput.addEventListener("keydown", (e) => { if (e.key === "Enter") run(); });
      const editBtn = card.querySelector('[data-act="edit"]');
      if (editBtn) editBtn.onclick = () => openTeamForm(shell, team);
      const delBtn = card.querySelector('[data-act="delete"]');
      if (delBtn) delBtn.onclick = async () => {
        const ok = await confirmDialog({
          title: "Apagar equipe?", iconName: "trash", danger: true, confirmLabel: "Apagar equipe",
          bodyHtml: `<p>A equipe <b>${esc(team.name || "")}</b> e a memória dela serão apagadas.</p>`,
        });
        if (!ok) return;
        try {
          const r = await api("/api/teams/delete", { id: team.id });
          if (r.ok === false) throw new Error(r.error || "Não consegui apagar.");
          toast("Equipe apagada.");
          renderEquipes(shell);
        } catch (e) { toast(e.message, true); }
      };
      grid.appendChild(card);
    });
  }
  function openTeamForm(shell, team) {
    const isEdit = !!team;
    const m = modal({
      title: isEdit ? "Editar equipe" : "Nova equipe", iconName: "users",
      bodyHtml: `
        <div class="st-field"><label for="team-form-name">Nome</label>
          <input id="team-form-name" type="text" placeholder="ex.: Time do site" autocomplete="off"></div>
        <div class="st-field" style="margin-top:12px"><label for="team-form-desc">Descrição</label>
          <input id="team-form-desc" type="text" placeholder="pra que essa equipe serve" autocomplete="off"></div>
        <div class="st-field" style="margin-top:12px"><label>Papéis da equipe</label>
          <div class="st-row" id="team-form-roles"></div></div>
        <p class="st-status" id="team-form-status"></p>`,
    });
    m.body.querySelector("#team-form-name").value = team?.name || "";
    m.body.querySelector("#team-form-desc").value = team?.desc || "";
    const rolesBox = m.body.querySelector("#team-form-roles");
    ROLES.forEach((role) => {
      const label = document.createElement("label");
      label.className = "st-role-sel";
      label.innerHTML = `<input type="checkbox" value="${role.id}" ${(team?.roles || []).includes(role.id) ? "checked" : ""}>
        <span class="st-dot" data-pattern="${rolePattern(role.id)}" style="background-color:${role.color};width:9px;height:9px"></span><span>${role.name}</span>`;
      rolesBox.appendChild(label);
    });
    const cancel = document.createElement("button");
    cancel.className = "st-btn";
    cancel.textContent = "Cancelar";
    cancel.onclick = m.close;
    const save = document.createElement("button");
    save.className = "st-btn primary";
    save.innerHTML = icon("check", "sm") + `<span>${isEdit ? "Salvar equipe" : "Criar equipe"}</span>`;
    save.onclick = async () => {
      const name = m.body.querySelector("#team-form-name").value.trim();
      const desc = m.body.querySelector("#team-form-desc").value.trim();
      const roles = [...rolesBox.querySelectorAll("input:checked")].map((i) => i.value);
      const status = m.body.querySelector("#team-form-status");
      if (!name) { status.textContent = "Dê um nome pra equipe."; status.className = "st-status err"; return; }
      if (!roles.length) { status.textContent = "Escolha pelo menos um papel."; status.className = "st-status err"; return; }
      save.disabled = true;
      try {
        const payload = { name, desc, roles };
        if (isEdit) payload.id = team.id;
        const r = await api("/api/teams/save", payload);
        if (r.ok === false) throw new Error(r.error || "Não consegui salvar a equipe.");
        m.close();
        toast(isEdit ? "Equipe salva." : "Equipe criada.");
        renderEquipes(shell);
      } catch (e) {
        save.disabled = false;
        status.textContent = e.message;
        status.className = "st-status err";
      }
    };
    m.actions.append(cancel, save);
    m.body.querySelector("#team-form-name").focus();
  }
  async function runTeamFromStudio(shell, team, task) {
    if (teamsState.running) { toast("Uma equipe já está trabalhando. Espera terminar.", true); return; }
    teamsState.running = true;
    const box = shell.body.querySelector("#teams-run");
    box.innerHTML = `
      <div class="st-run-log">
        <h4>${icon("users", "sm")}<span></span><span class="st-badge warn" data-role="status">trabalhando</span></h4>
        <p class="hint" style="margin:0 0 8px" data-role="task"></p>
        <div data-role="agents"></div>
        <div class="st-approvals" data-role="approvals" style="margin-top:12px"></div>
        <div class="st-result" data-role="result"></div>
      </div>`;
    box.querySelector("h4 span").textContent = team.name || "Equipe";
    box.querySelector('[data-role="task"]').textContent = "Tarefa: " + task;
    box.scrollIntoView({ behavior: "smooth", block: "nearest" });
    const agentsBox = box.querySelector('[data-role="agents"]');
    const statusBadge = box.querySelector('[data-role="status"]');
    const resultBox = box.querySelector('[data-role="result"]');
    const agentLines = new Map();
    const STATUS_LABEL = { fila: "na fila", trabalhando: "trabalhando", aguardando: "aguardando aprovação", pronto: "pronto", erro: "falhou", cancelado: "cancelado", pausado: "pausado" };
    const paintAgent = (a) => {
      if (!a || !a.id) return;
      let line = agentLines.get(a.id);
      if (!line) {
        line = document.createElement("div");
        line.className = "st-agent-line";
        line.innerHTML = `<span class="st-dot"></span><b></b><small></small><span class="st-badge"></span>`;
        agentsBox.appendChild(line);
        agentLines.set(a.id, line);
      }
      const dot = line.querySelector(".st-dot"); dot.style.backgroundColor = safeColor(a.color, roleColor(a.role)); dot.dataset.pattern = rolePattern(a.role);
      line.querySelector("b").textContent = a.name || roleName(a.role) || a.id;
      line.querySelector("small").textContent = [a.modelName, a.detail].filter(Boolean).join(" · ");
      const badge = line.querySelector(".st-badge");
      badge.textContent = STATUS_LABEL[a.status] || a.status || "";
      badge.className = "st-badge" + (a.status === "pronto" ? " ok" : a.status === "erro" ? " err" : a.status === "trabalhando" ? " solid" : "");
    };
    try {
      await sse("/api/team/run", { task, roles: team.roles || [] }, (ev) => {
        if (ev.type === "team" && ev.team) (ev.team.agents || []).forEach(paintAgent);
        else if ((ev.type === "agent" || ev.type === "agent_status") && ev.agent) paintAgent(ev.agent);
        else if (ev.type === "approval") box.querySelector('[data-role="approvals"]').appendChild(approvalCard(ev));
        else if (ev.type === "diff") {
          const p = document.createElement("p");
          p.className = "hint";
          p.textContent = (ev.agentName || "Equipe") + " alterou " + (ev.title || "arquivo") + " (" + (ev.detail || "") + ")";
          resultBox.appendChild(p);
        }
        else if (ev.type === "info" && ev.text) {
          const p = document.createElement("p");
          p.className = "hint";
          p.textContent = ev.text;
          resultBox.appendChild(p);
        }
        else if (ev.type === "done") {
          if (ev.team) (ev.team.agents || []).forEach(paintAgent);
          statusBadge.textContent = "terminou";
          statusBadge.className = "st-badge ok";
          if (ev.text) {
            const div = document.createElement("div");
            div.textContent = ev.text;
            resultBox.appendChild(div);
          }
        }
        else if (ev.type === "error") {
          statusBadge.textContent = "falhou";
          statusBadge.className = "st-badge err";
          const div = document.createElement("div");
          div.textContent = ev.text || "A equipe tropeçou.";
          resultBox.appendChild(div);
        }
      });
      if (statusBadge.textContent === "trabalhando") { statusBadge.textContent = "terminou"; statusBadge.className = "st-badge ok"; }
    } catch (e) {
      statusBadge.textContent = "falhou";
      statusBadge.className = "st-badge err";
      resultBox.textContent = e.message;
    }
    teamsState.running = false;
  }

  /* ================= 5. Canvas ================= */
  const NODE_TYPES = [
    { id: "agente", label: "Agente", color: "#f5f5f5", icon: "bot" },
    { id: "tarefa", label: "Tarefa", color: "#a8a8a8", icon: "tasks" },
    { id: "revisao", label: "Revisão", color: "#d9d9d9", icon: "eye" },
    { id: "condicao", label: "Condição", color: "#737373", icon: "git" },
    { id: "aprovacao", label: "Aprovação", color: "#ffffff", icon: "check" },
  ];
  const nodeType = (t) => NODE_TYPES.find((n) => n.id === String(t || "").normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase()) || NODE_TYPES[1];
  const canvasState = {
    flows: [], flow: null, selectedNode: null, selectedEdge: null,
    linkMode: false, linkFrom: null, nodeStatus: {}, running: false, built: false,
  };
  let nodeSeq = 0;
  const newNodeId = () => "no-" + Date.now().toString(36) + "-" + (++nodeSeq);
  function blankFlow() {
    return { id: "", name: "Fluxo novo", nodes: [
      { id: newNodeId(), type: "agente", label: "Líder planeja", role: "lider", x: 70, y: 90, prompt: "Planeje a tarefa em passos." },
      { id: newNodeId(), type: "agente", label: "Programador constrói", role: "programador", x: 340, y: 90, prompt: "Execute o plano." },
      { id: newNodeId(), type: "revisao", label: "Revisar resultado", role: "testador", x: 610, y: 90, prompt: "Confira se ficou certo." },
    ], edges: [] };
  }
  async function renderCanvas(shell) {
    const { body, actions } = shell;
    body.classList.add("no-scroll");
    actions.innerHTML = "";
    if (window.openEmpresa) {
      const btn = document.createElement("button");
      btn.className = "st-btn small";
      btn.innerHTML = icon("building", "sm") + "<span>Empresa 3D</span>";
      btn.title = "Ver a equipe trabalhando na vista prédio";
      btn.onclick = () => openEmpresaFromStudio("");
      actions.appendChild(btn);
    }
    if (canvasState.built) { loadCanvasFlows().then(paintCanvas); paintCanvas(); return; }
    canvasState.built = true;
    body.innerHTML = `
      <div class="st-toolbar" style="margin-bottom:10px">
        <select class="st-input" id="canvas-flow-select" style="width:auto;max-width:230px" aria-label="Fluxo salvo"></select>
        <input class="st-input" id="canvas-flow-name" type="text" placeholder="Nome do fluxo" style="width:190px" autocomplete="off">
        <button class="st-btn small" id="canvas-new">${icon("plus", "sm")}<span>Novo</span></button>
        <button class="st-btn small primary" id="canvas-save">${icon("save", "sm")}<span>Salvar fluxo</span></button>
        <button class="st-btn small danger" id="canvas-delete">${icon("trash", "sm")}<span>Apagar</span></button>
        <span class="st-grow"></span>
        <select class="st-input" id="canvas-node-type" style="width:auto" aria-label="Tipo do nó">
          ${NODE_TYPES.map((t) => `<option value="${t.id}">${t.label}</option>`).join("")}
        </select>
        <select class="st-input" id="canvas-node-role" style="width:auto" aria-label="Papel do agente">
          ${ROLES.map((r) => `<option value="${r.id}">${r.name}</option>`).join("")}
        </select>
        <button class="st-btn small" id="canvas-add-node">${icon("plus", "sm")}<span>Adicionar nó</span></button>
        <button class="st-btn small" id="canvas-link-mode">${icon("link", "sm")}<span>Ligar nós</span></button>
      </div>
      <div class="st-toolbar" style="margin-bottom:10px">
        <input class="st-input st-grow" id="canvas-ai-prompt" type="text" placeholder="Montar com IA: descreva o fluxo… ex.: pesquisar, escrever o site e testar" autocomplete="off">
        <button class="st-btn small" id="canvas-generate">${icon("wand", "sm")}<span>Montar com IA</span></button>
        <input class="st-input st-grow" id="canvas-task" type="text" placeholder="Tarefa pra executar o fluxo…" autocomplete="off">
        <button class="st-btn small primary" id="canvas-run">${icon("play", "sm")}<span>Executar</span></button>
      </div>
      <p class="st-status" id="canvas-status" style="margin:0 0 8px"></p>
      <div class="canvas-layout">
        <div class="canvas-board-wrap" id="canvas-board-wrap">
          <div class="canvas-board" id="canvas-board">
            <svg class="canvas-edges" id="canvas-edges" viewBox="0 0 1680 1040" preserveAspectRatio="none" aria-hidden="true">
              <defs><marker id="canvas-arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse">
                <path d="M0 0L10 5L0 10z" fill="#777"></path></marker></defs>
              <g id="canvas-edges-g"></g>
            </svg>
            <div id="canvas-nodes"></div>
          </div>
        </div>
        <aside class="st-panel canvas-inspector" id="canvas-inspector"></aside>
      </div>
      <div id="canvas-run-box"></div>`;
    canvasState.flow = blankFlow();
    canvasState.flow.edges = [
      { from: canvasState.flow.nodes[0].id, to: canvasState.flow.nodes[1].id, label: "" },
      { from: canvasState.flow.nodes[1].id, to: canvasState.flow.nodes[2].id, label: "" },
    ];
    $("canvas-new").onclick = () => {
      canvasState.flow = blankFlow();
      canvasState.flow.edges = [
        { from: canvasState.flow.nodes[0].id, to: canvasState.flow.nodes[1].id, label: "" },
        { from: canvasState.flow.nodes[1].id, to: canvasState.flow.nodes[2].id, label: "" },
      ];
      canvasState.selectedNode = null; canvasState.selectedEdge = null; canvasState.nodeStatus = {};
      paintCanvas();
      canvasStatus("Fluxo novo no quadro. Salve pra guardar.");
    };
    $("canvas-flow-name").addEventListener("input", (e) => { canvasState.flow.name = e.target.value; });
    $("canvas-flow-select").onchange = (e) => {
      const flow = canvasState.flows.find((f) => f.id === e.target.value);
      if (flow) {
        canvasState.flow = JSON.parse(JSON.stringify(flow));
        canvasState.selectedNode = null; canvasState.selectedEdge = null; canvasState.nodeStatus = {};
        paintCanvas();
      }
    };
    $("canvas-save").onclick = saveCanvasFlow;
    $("canvas-delete").onclick = deleteCanvasFlow;
    $("canvas-add-node").onclick = () => {
      const type = $("canvas-node-type").value;
      const count = canvasState.flow.nodes.length;
      const node = {
        id: newNodeId(), type,
        label: nodeType(type).label + " " + (count + 1),
        role: type === "agente" ? $("canvas-node-role").value : "",
        x: 80 + (count % 5) * 230, y: 90 + Math.floor(count / 5) * 190,
        prompt: "",
      };
      canvasState.flow.nodes.push(node);
      canvasState.selectedNode = node.id;
      canvasState.selectedEdge = null;
      paintCanvas();
    };
    $("canvas-link-mode").onclick = () => setLinkMode(!canvasState.linkMode);
    $("canvas-generate").onclick = generateCanvasFlow;
    $("canvas-ai-prompt").addEventListener("keydown", (e) => { if (e.key === "Enter") generateCanvasFlow(); });
    $("canvas-run").onclick = runCanvasFlow;
    $("canvas-task").addEventListener("keydown", (e) => { if (e.key === "Enter") runCanvasFlow(); });
    $("canvas-board").addEventListener("pointerdown", (e) => {
      if (e.target === $("canvas-board") || e.target === $("canvas-edges")) {
        canvasState.selectedNode = null; canvasState.selectedEdge = null;
        paintCanvas();
      }
    });
    await loadCanvasFlows();
    paintCanvas();
  }
  function canvasStatus(text, cls) {
    const el = $("canvas-status");
    if (el) { el.textContent = text || ""; el.className = "st-status" + (cls ? " " + cls : ""); }
  }
  async function loadCanvasFlows() {
    try {
      const r = await api("/api/canvas/flows");
      canvasState.flows = r.flows || [];
      const select = $("canvas-flow-select");
      select.innerHTML = '<option value="">Fluxos salvos…</option>';
      canvasState.flows.forEach((f) => {
        const opt = document.createElement("option");
        opt.value = f.id;
        opt.textContent = (f.name || "Fluxo") + (f.builtin ? " (do FreeCode)" : "");
        select.appendChild(opt);
      });
      if (canvasState.flow?.id) select.value = canvasState.flow.id;
    } catch (e) { canvasStatus(e.message, "err"); }
  }
  function setLinkMode(on) {
    canvasState.linkMode = on;
    canvasState.linkFrom = null;
    $("canvas-link-mode")?.classList.toggle("active", on);
    canvasStatus(on ? "Modo ligar: clique no nó de origem e depois no nó de destino." : "");
    paintCanvas();
  }
  function paintCanvas() {
    const flow = canvasState.flow;
    if (!flow || !$("canvas-nodes")) return;
    const nameInput = $("canvas-flow-name");
    if (nameInput && nameInput.value !== (flow.name || "")) nameInput.value = flow.name || "";
    const nodesBox = $("canvas-nodes");
    nodesBox.innerHTML = "";
    const byId = new Map(flow.nodes.map((n) => [n.id, n]));
    flow.nodes.forEach((node) => {
      const type = nodeType(node.type);
      const el = document.createElement("div");
      const status = canvasState.nodeStatus[node.id];
      el.className = "canvas-node" +
        (canvasState.selectedNode === node.id ? " sel" : "") +
        (canvasState.linkFrom === node.id ? " link-from" : "") +
        (status ? " st-" + status.kind : "");
      el.style.left = (node.x || 0) + "px";
      el.style.top = (node.y || 0) + "px";
      el.style.setProperty("--node-color", type.color);
      el.dataset.pattern = NODE_TYPES.indexOf(type) % 5;
      el.innerHTML = `
        <span class="canvas-node-type">${icon(type.icon, "sm")}<span>${type.label}${node.role ? " · " + esc(roleName(node.role)) : ""}</span></span>
        <b></b><small></small>
        ${status ? `<span class="st-badge canvas-node-status ${status.kind === "done" ? "ok" : status.kind === "error" ? "err" : status.kind === "waiting" ? "warn" : "solid"}">${esc(status.label)}</span>` : ""}`;
      el.querySelector("b").textContent = node.label || type.label;
      el.querySelector("small").textContent = node.prompt || "";
      el.addEventListener("pointerdown", (e) => startNodeDrag(e, node, el));
      el.addEventListener("click", () => {
        if (canvasState.linkMode) {
          if (!canvasState.linkFrom) {
            canvasState.linkFrom = node.id;
            canvasStatus("Origem: " + (node.label || node.id) + ". Agora clique no destino.");
            paintCanvas();
          } else if (canvasState.linkFrom === node.id) {
            canvasState.linkFrom = null;
            paintCanvas();
          } else {
            const exists = flow.edges.some((ed) => ed.from === canvasState.linkFrom && ed.to === node.id);
            if (!exists) flow.edges.push({ from: canvasState.linkFrom, to: node.id, label: "" });
            canvasStatus(exists ? "Esses nós já estão ligados." : "Nós ligados.");
            canvasState.linkFrom = null;
            paintCanvas();
          }
          return;
        }
        canvasState.selectedNode = node.id;
        canvasState.selectedEdge = null;
        paintCanvas();
      });
      nodesBox.appendChild(el);
    });
    drawCanvasEdges();
    paintCanvasInspector();
  }
  function startNodeDrag(e, node, el) {
    if (canvasState.linkMode || e.button !== 0) return;
    const startX = e.clientX - (node.x || 0);
    const startY = e.clientY - (node.y || 0);
    let moved = false;
    const move = (ev) => {
      const nx = Math.max(0, Math.min(1490, ev.clientX - startX));
      const ny = Math.max(0, Math.min(940, ev.clientY - startY));
      if (Math.abs(nx - node.x) + Math.abs(ny - node.y) > 2) moved = true;
      node.x = nx; node.y = ny;
      el.style.left = nx + "px";
      el.style.top = ny + "px";
      drawCanvasEdges();
    };
    const up = () => {
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      if (moved) paintCanvas();
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
  }
  function drawCanvasEdges() {
    const flow = canvasState.flow;
    if (!flow || !$("canvas-edges-g")) return;
    const byId = new Map(flow.nodes.map((n) => [n.id, n]));
    $("canvas-edges-g").innerHTML = "";
    flow.edges.forEach((edge, idx) => {
      const a = byId.get(edge.from), b = byId.get(edge.to);
      if (!a || !b) return;
      const x1 = (a.x || 0) + 178, y1 = (a.y || 0) + 42;
      const x2 = b.x || 0, y2 = (b.y || 0) + 42;
      const mid = Math.max(40, Math.abs(x2 - x1) / 2);
      const d = `M ${x1} ${y1} C ${x1 + mid} ${y1}, ${x2 - mid} ${y2}, ${x2} ${y2}`;
      const group = document.createElementNS("http://www.w3.org/2000/svg", "g");
      group.setAttribute("class", "canvas-edge" + (canvasState.selectedEdge === idx ? " sel" : ""));
      group.innerHTML = `<path class="canvas-edge-hit" d="${d}"></path>
        <path class="canvas-edge-line" d="${d}" marker-end="url(#canvas-arrow)"></path>
        ${edge.label ? `<text class="canvas-edge-label" x="${(x1 + x2) / 2}" y="${(y1 + y2) / 2 - 8}"></text>` : ""}`;
      const text = group.querySelector("text");
      if (text) text.textContent = edge.label;
      group.querySelector(".canvas-edge-hit").addEventListener("click", () => {
        canvasState.selectedEdge = idx;
        canvasState.selectedNode = null;
        paintCanvas();
      });
      $("canvas-edges-g").appendChild(group);
    });
  }
  function paintCanvasInspector() {
    const box = $("canvas-inspector");
    if (!box) return;
    const flow = canvasState.flow;
    const node = flow.nodes.find((n) => n.id === canvasState.selectedNode);
    const edge = canvasState.selectedEdge !== null ? flow.edges[canvasState.selectedEdge] : null;
    if (edge) {
      const from = flow.nodes.find((n) => n.id === edge.from);
      const to = flow.nodes.find((n) => n.id === edge.to);
      box.innerHTML = `
        <h3>${icon("link", "sm")} Ligação</h3>
        <p class="hint">${esc(from?.label || edge.from)} → ${esc(to?.label || edge.to)}</p>
        <div class="st-field" style="margin-top:12px"><label for="canvas-edge-label">Rótulo da ligação</label>
          <input id="canvas-edge-label" type="text" placeholder="ex.: se aprovado" autocomplete="off"></div>
        <button class="st-btn small danger" id="canvas-edge-delete">${icon("trash", "sm")}<span>Apagar ligação</span></button>`;
      const input = box.querySelector("#canvas-edge-label");
      input.value = edge.label || "";
      input.addEventListener("input", () => { edge.label = input.value; drawCanvasEdges(); });
      box.querySelector("#canvas-edge-delete").onclick = () => {
        flow.edges.splice(canvasState.selectedEdge, 1);
        canvasState.selectedEdge = null;
        paintCanvas();
      };
      return;
    }
    if (!node) {
      box.innerHTML = `
        <h3>${icon("canvas", "sm")} Inspetor</h3>
        <p class="hint">Clique num nó pra editar rótulo, tipo, papel e prompt. Arraste pra mover. Use <b>Ligar nós</b> pra criar ligações e clique numa ligação pra editar/apagar.</p>
        <p class="hint">${flow.nodes.length} nó(s) · ${flow.edges.length} ligação(ões)${flow.builtin ? " · fluxo do FreeCode (salvar cria a sua cópia)" : ""}</p>`;
      return;
    }
    const status = canvasState.nodeStatus[node.id];
    box.innerHTML = `
      <h3>${icon(nodeType(node.type).icon, "sm")} Nó selecionado</h3>
      ${status?.text ? `<p class="hint" style="white-space:pre-wrap;word-break:break-word"></p>` : ""}
      <div class="st-field" style="margin-top:12px"><label for="canvas-node-label">Rótulo</label>
        <input id="canvas-node-label" type="text" autocomplete="off"></div>
      <div class="st-field"><label for="canvas-node-type-edit">Tipo</label>
        <select id="canvas-node-type-edit">${NODE_TYPES.map((t) => `<option value="${t.id}">${t.label}</option>`).join("")}</select></div>
      <div class="st-field"><label for="canvas-node-role-edit">Papel (quando agente)</label>
        <select id="canvas-node-role-edit"><option value="">— sem papel —</option>
        ${ROLES.map((r) => `<option value="${r.id}">${r.name}</option>`).join("")}</select></div>
      <div class="st-field"><label for="canvas-node-prompt">Prompt / instrução do nó</label>
        <textarea id="canvas-node-prompt" rows="4" placeholder="O que esse nó deve fazer…"></textarea></div>
      <button class="st-btn small danger" id="canvas-node-delete">${icon("trash", "sm")}<span>Apagar nó</span></button>`;
    if (status?.text) box.querySelector(".hint").textContent = status.text;
    const label = box.querySelector("#canvas-node-label");
    label.value = node.label || "";
    label.addEventListener("input", () => { node.label = label.value; paintCanvasNodesOnly(); });
    const typeSel = box.querySelector("#canvas-node-type-edit");
    typeSel.value = nodeType(node.type).id;
    typeSel.onchange = () => { node.type = typeSel.value; paintCanvas(); };
    const roleSel = box.querySelector("#canvas-node-role-edit");
    roleSel.value = node.role || "";
    roleSel.onchange = () => { node.role = roleSel.value; paintCanvas(); };
    const prompt = box.querySelector("#canvas-node-prompt");
    prompt.value = node.prompt || "";
    prompt.addEventListener("input", () => { node.prompt = prompt.value; paintCanvasNodesOnly(); });
    box.querySelector("#canvas-node-delete").onclick = () => {
      flow.nodes = flow.nodes.filter((n) => n.id !== node.id);
      flow.edges = flow.edges.filter((e) => e.from !== node.id && e.to !== node.id);
      canvasState.selectedNode = null;
      paintCanvas();
    };
  }
  function paintCanvasNodesOnly() {
    /* atualiza só os cartões, sem perder o foco do inspetor */
    const flow = canvasState.flow;
    [...$("canvas-nodes").children].forEach((el, i) => {
      const node = flow.nodes[i];
      if (!node) return;
      el.querySelector("b").textContent = node.label || nodeType(node.type).label;
      el.querySelector("small").textContent = node.prompt || "";
    });
  }
  async function saveCanvasFlow() {
    const flow = canvasState.flow;
    flow.name = ($("canvas-flow-name").value || "").trim() || "Fluxo sem nome";
    if (!flow.nodes.length) { canvasStatus("Adicione pelo menos um nó antes de salvar.", "err"); return; }
    const btn = $("canvas-save");
    btn.disabled = true;
    canvasStatus("Salvando fluxo…");
    try {
      const payload = JSON.parse(JSON.stringify(flow));
      if (payload.builtin) { delete payload.id; delete payload.builtin; }
      const r = await api("/api/canvas/save", { flow: payload });
      if (r.ok === false) throw new Error(r.error || "Não consegui salvar o fluxo.");
      if (r.flow) canvasState.flow = r.flow;
      else if (r.id) canvasState.flow.id = r.id;
      canvasState.flow.builtin = false;
      await loadCanvasFlows();
      paintCanvas();
      canvasStatus("Fluxo salvo.", "ok");
      toast("Fluxo salvo.");
    } catch (e) { canvasStatus(e.message, "err"); }
    btn.disabled = false;
  }
  async function deleteCanvasFlow() {
    const flow = canvasState.flow;
    if (!flow.id || flow.builtin) { canvasStatus("Esse fluxo ainda não foi salvo como seu — nada pra apagar.", "err"); return; }
    const ok = await confirmDialog({
      title: "Apagar fluxo?", iconName: "trash", danger: true, confirmLabel: "Apagar fluxo",
      bodyHtml: `<p>O fluxo <b>${esc(flow.name || "")}</b> será apagado.</p>`,
    });
    if (!ok) return;
    try {
      const r = await api("/api/canvas/delete", { id: flow.id });
      if (r.ok === false) throw new Error(r.error || "Não consegui apagar.");
      canvasState.flow = blankFlow();
      canvasState.selectedNode = null; canvasState.selectedEdge = null;
      await loadCanvasFlows();
      paintCanvas();
      canvasStatus("Fluxo apagado.", "ok");
    } catch (e) { canvasStatus(e.message, "err"); }
  }
  async function generateCanvasFlow() {
    const prompt = $("canvas-ai-prompt").value.trim();
    if (!prompt) { canvasStatus("Descreva o fluxo que a IA deve montar.", "err"); $("canvas-ai-prompt").focus(); return; }
    const btn = $("canvas-generate");
    btn.disabled = true;
    canvasStatus("A IA está montando o fluxo…");
    try {
      const r = await api("/api/canvas/generate", { prompt });
      if (r.ok === false || !r.flow) throw new Error(r.error || "A IA não conseguiu montar o fluxo.");
      canvasState.flow = r.flow;
      canvasState.flow.nodes = (r.flow.nodes || []).map((n, i) => ({
        id: n.id || newNodeId(), type: nodeType(n.type).id, label: n.label || "Nó " + (i + 1),
        role: n.role || "", x: typeof n.x === "number" ? n.x : 80 + (i % 4) * 260,
        y: typeof n.y === "number" ? n.y : 90 + Math.floor(i / 4) * 200, prompt: n.prompt || "",
      }));
      canvasState.flow.edges = r.flow.edges || [];
      canvasState.selectedNode = null; canvasState.selectedEdge = null; canvasState.nodeStatus = {};
      paintCanvas();
      canvasStatus("Fluxo montado pela IA. Ajuste os nós e salve se quiser guardar.", "ok");
    } catch (e) { canvasStatus(e.message, "err"); }
    btn.disabled = false;
  }
  async function runCanvasFlow() {
    if (canvasState.running) { toast("O fluxo já está executando.", true); return; }
    const task = $("canvas-task").value.trim();
    if (!task) { canvasStatus("Escreva a tarefa pra executar o fluxo.", "err"); $("canvas-task").focus(); return; }
    if (!canvasState.flow.nodes.length) { canvasStatus("O fluxo está vazio.", "err"); return; }
    canvasState.running = true;
    canvasState.nodeStatus = {};
    window.__fcCanvasBuilding = { flow: canvasState.flow, task, nodeStatus: canvasState.nodeStatus, running: true };
    paintCanvas();
    const box = $("canvas-run-box");
    box.innerHTML = `
      <div class="st-run-log">
        <h4>${icon("play", "sm")}<span>Execução do fluxo</span><span class="st-badge warn" data-role="status">executando</span></h4>
        <div class="st-approvals" data-role="approvals"></div>
        <div class="st-result" data-role="result"></div>
      </div>`;
    const statusBadge = box.querySelector('[data-role="status"]');
    const resultBox = box.querySelector('[data-role="result"]');
    const STATUS_MAP = {
      running: ["running", "rodando"], trabalhando: ["running", "rodando"], started: ["running", "rodando"],
      done: ["done", "pronto"], pronto: ["done", "pronto"], ok: ["done", "pronto"],
      error: ["error", "falhou"], erro: ["error", "falhou"],
      waiting: ["waiting", "aguardando"], aguardando: ["waiting", "aguardando aprovação"],
      skipped: ["waiting", "pulado"], pulado: ["waiting", "pulado"],
    };
    try {
      await sse("/api/canvas/run", { flow: canvasState.flow, task }, (ev) => {
        if (ev.type === "canvas-node") {
          const mapped = STATUS_MAP[String(ev.status || "").toLowerCase()] || ["running", ev.status || "rodando"];
          canvasState.nodeStatus[ev.nodeId] = { kind: mapped[0], label: mapped[1], text: ev.text || "" };
          if (window.__fcCanvasBuilding) window.__fcCanvasBuilding.nodeStatus = canvasState.nodeStatus;
          paintCanvas();
        } else if (ev.type === "approval") {
          box.querySelector('[data-role="approvals"]').appendChild(approvalCard(ev));
        } else if (ev.type === "done") {
          statusBadge.textContent = "terminou";
          statusBadge.className = "st-badge ok";
          if (ev.text) resultBox.textContent = ev.text;
        } else if (ev.type === "error") {
          statusBadge.textContent = "falhou";
          statusBadge.className = "st-badge err";
          resultBox.textContent = ev.text || "O fluxo tropeçou.";
        } else if (ev.type === "info" && ev.text) {
          const p = document.createElement("p");
          p.className = "hint";
          p.textContent = ev.text;
          resultBox.appendChild(p);
        }
      });
      if (statusBadge.textContent === "executando") { statusBadge.textContent = "terminou"; statusBadge.className = "st-badge ok"; }
    } catch (e) {
      statusBadge.textContent = "falhou";
      statusBadge.className = "st-badge err";
      resultBox.textContent = e.message;
    }
    canvasState.running = false;
    if (window.__fcCanvasBuilding) window.__fcCanvasBuilding.running = false;
  }

  /* ================= 6. Memória ================= */
  const memState = { notes: [], graph: { nodes: [], edges: [] }, query: "", selectedId: null };
  async function renderMemoria(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    const refreshBtn = document.createElement("button");
    refreshBtn.className = "st-btn small";
    refreshBtn.innerHTML = icon("refresh", "sm") + "<span>Atualizar</span>";
    refreshBtn.onclick = () => renderMemoria(shell);
    actions.appendChild(refreshBtn);
    body.innerHTML = `
      <div class="st-form-grid">
        <div class="st-panel">
          <h3>${icon("plus", "sm")} Adicionar nota</h3>
          <div class="st-field" style="margin-top:12px"><label for="mem-title">Título</label>
            <input id="mem-title" type="text" placeholder="ex.: Como o site é publicado" autocomplete="off"></div>
          <div class="st-field" style="margin-top:10px"><label for="mem-body">Nota</label>
            <textarea id="mem-body" rows="3" placeholder="O que o FreeCode deve lembrar…"></textarea></div>
          <div class="st-field" style="margin-top:10px"><label for="mem-tags">Tags (separadas por vírgula)</label>
            <input id="mem-tags" type="text" placeholder="site, deploy, cliente" autocomplete="off"></div>
          <button class="st-btn primary" id="mem-add" style="margin-top:14px">${icon("check", "sm")}<span>Guardar na memória</span></button>
        </div>
        <div class="st-panel">
          <h3>${icon("download", "sm")} Importar pra memória</h3>
          <p class="hint">Cole um texto ou o link de uma página pública. A nota guarda a fonte (proveniência).</p>
          <div class="st-field" style="margin-top:12px"><label for="mem-import-url">Link (opcional)</label>
            <input id="mem-import-url" type="url" placeholder="https://…" autocomplete="off"></div>
          <div class="st-field" style="margin-top:10px"><label for="mem-import-text">Texto (opcional)</label>
            <textarea id="mem-import-text" rows="3" placeholder="Cole aqui o texto pra importar…"></textarea></div>
          <button class="st-btn" id="mem-import" style="margin-top:14px">${icon("download", "sm")}<span>Importar</span></button>
        </div>
      </div>
      <div class="st-toolbar">
        <div class="st-search">${icon("search")}<input id="mem-search" type="text" placeholder="Buscar na memória…" autocomplete="off"></div>
        <span class="hint" style="margin:0" id="mem-count"></span>
      </div>
      <p class="st-status" id="mem-status" style="margin:0 0 10px"></p>
      <div class="mem-layout">
        <div id="mem-list">${loadingHtml("Buscando notas…")}</div>
        <div class="mem-graph-wrap">
          <h3 style="margin:4px 6px 2px;font-size:14px">${icon("canvas", "sm")} Grafo da memória</h3>
          <p class="hint" style="margin:0 6px 6px">Cada círculo é uma nota; as linhas são ligações. Clique numa nota pra ver.</p>
          <div id="mem-graph">${loadingHtml("Desenhando o grafo…")}</div>
          <div id="mem-detail" style="padding:4px 6px 8px"></div>
        </div>
      </div>`;
    const status = body.querySelector("#mem-status");
    const setStatus = (text, cls) => { status.textContent = text || ""; status.className = "st-status" + (cls ? " " + cls : ""); };
    body.querySelector("#mem-add").onclick = async (e) => {
      const title = body.querySelector("#mem-title").value.trim();
      const noteBody = body.querySelector("#mem-body").value.trim();
      const tags = body.querySelector("#mem-tags").value.split(",").map((t) => t.trim()).filter(Boolean);
      if (!title && !noteBody) { setStatus("Escreva pelo menos o título ou a nota.", "err"); return; }
      e.currentTarget.disabled = true;
      try {
        const r = await api("/api/memory/add", { title, body: noteBody, tags, source: "manual" });
        if (r.ok === false) throw new Error(r.error || "Não consegui guardar a nota.");
        toast("Nota guardada na memória.");
        renderMemoria(shell);
      } catch (err) { e.currentTarget.disabled = false; setStatus(err.message, "err"); }
    };
    body.querySelector("#mem-import").onclick = async (e) => {
      const url = body.querySelector("#mem-import-url").value.trim();
      const text = body.querySelector("#mem-import-text").value.trim();
      if (!url && !text) { setStatus("Cole um texto ou um link pra importar.", "err"); return; }
      e.currentTarget.disabled = true;
      setStatus(url ? "Lendo a página e guardando na memória…" : "Importando o texto…");
      try {
        const payload = {};
        if (text) payload.text = text;
        if (url) payload.url = url;
        const r = await api("/api/memory/import", payload);
        if (r.ok === false) throw new Error(r.error || "Não consegui importar.");
        toast("Importado pra memória.");
        renderMemoria(shell);
      } catch (err) { e.currentTarget.disabled = false; setStatus(err.message, "err"); }
    };
    const search = body.querySelector("#mem-search");
    search.value = memState.query;
    let timer = null;
    search.addEventListener("input", () => {
      clearTimeout(timer);
      timer = setTimeout(() => { memState.query = search.value.trim(); loadMemoryNotes(shell); }, 400);
    });
    await Promise.all([loadMemoryNotes(shell), loadMemoryGraph(shell)]);
  }
  async function loadMemoryNotes(shell) {
    const list = shell.body.querySelector("#mem-list");
    if (!list) return;
    list.innerHTML = loadingHtml("Buscando notas…");
    try {
      const r = await api("/api/memory?q=" + encodeURIComponent(memState.query));
      memState.notes = r.notes || [];
      paintMemoryNotes(shell);
    } catch (e) { errorBox(list, e, () => loadMemoryNotes(shell)); }
  }
  function paintMemoryNotes(shell) {
    const list = shell.body.querySelector("#mem-list");
    const count = shell.body.querySelector("#mem-count");
    if (count) count.textContent = memState.notes.length + " nota(s)" + (memState.query ? " pra essa busca" : " na memória");
    if (!memState.notes.length) {
      list.innerHTML = emptyBox("memory", memState.query
        ? "Nenhuma nota bate com essa busca."
        : "A memória está vazia.<br>Adicione uma nota ou importe um texto/link aqui em cima.");
      return;
    }
    list.innerHTML = "";
    memState.notes.forEach((note) => {
      const el = document.createElement("article");
      el.className = "mem-note" + (memState.selectedId === note.id ? " sel" : "");
      el.id = "mem-note-" + note.id;
      const tags = Array.isArray(note.tags) ? note.tags : String(note.tags || "").split(",").map((t) => t.trim()).filter(Boolean);
      const links = note.links || [];
      el.innerHTML = `
        <h4><span class="st-grow"></span>
          <button class="icon-btn" data-act="delete" title="Apagar nota" style="width:30px;height:30px">${icon("trash", "sm")}</button></h4>
        <div class="mem-body"></div>
        <div class="mem-meta">
          ${tags.map((t) => `<span class="st-tag">${esc(t)}</span>`).join("")}
          ${links.length ? `<span class="st-tag">${icon("link", "sm")} ${links.length} ligação(ões)</span>` : ""}
          <span>Fonte: ${esc(note.source || "manual")}</span>
          <span>· ${esc(fmtDate(note.created))}</span>
        </div>`;
      el.querySelector("h4 .st-grow").textContent = note.title || "Nota sem título";
      el.querySelector(".mem-body").textContent = note.body || "";
      el.querySelector('[data-act="delete"]').onclick = async () => {
        const ok = await confirmDialog({
          title: "Apagar nota?", iconName: "trash", danger: true, confirmLabel: "Apagar nota",
          bodyHtml: `<p>A nota <b>${esc(note.title || "sem título")}</b> sai da memória.</p>`,
        });
        if (!ok) return;
        try {
          const r = await api("/api/memory/delete", { id: note.id });
          if (r.ok === false) throw new Error(r.error || "Não consegui apagar.");
          toast("Nota apagada.");
          renderMemoria(shell);
        } catch (e) { toast(e.message, true); }
      };
      list.appendChild(el);
    });
  }
  async function loadMemoryGraph(shell) {
    const box = shell.body.querySelector("#mem-graph");
    if (!box) return;
    try {
      const r = await api("/api/memory/graph");
      memState.graph = { nodes: r.nodes || [], edges: r.edges || [] };
      paintMemoryGraph(shell);
    } catch (e) { errorBox(box, e, () => loadMemoryGraph(shell)); }
  }
  function paintMemoryGraph(shell) {
    const box = shell.body.querySelector("#mem-graph");
    if (!box) return;
    const { nodes, edges } = memState.graph;
    if (!nodes.length) {
      box.innerHTML = emptyBox("canvas", "Sem notas, sem grafo.<br>Adicione a primeira nota.");
      return;
    }
    const W = 520, H = 400, cx = W / 2, cy = H / 2;
    const degree = new Map(nodes.map((n) => [n.id, 0]));
    edges.forEach((e) => {
      if (degree.has(e.from)) degree.set(e.from, degree.get(e.from) + 1);
      if (degree.has(e.to)) degree.set(e.to, degree.get(e.to) + 1);
    });
    const pos = new Map();
    nodes.forEach((node, i) => {
      if (nodes.length === 1) { pos.set(node.id, { x: cx, y: cy }); return; }
      const angle = (i / nodes.length) * Math.PI * 2 - Math.PI / 2;
      const shrink = degree.get(node.id) ? 0 : 30;
      pos.set(node.id, {
        x: cx + Math.cos(angle) * (cx - 78 - shrink),
        y: cy + Math.sin(angle) * (cy - 64 - shrink),
      });
    });
    const edgeSvg = edges.map((e) => {
      const a = pos.get(e.from), b = pos.get(e.to);
      if (!a || !b) return "";
      return `<line class="mem-edge" x1="${a.x.toFixed(1)}" y1="${a.y.toFixed(1)}" x2="${b.x.toFixed(1)}" y2="${b.y.toFixed(1)}"></line>`;
    }).join("");
    box.innerHTML = `<svg class="mem-graph" viewBox="0 0 ${W} ${H}" role="img" aria-label="Grafo das notas da memória">
      ${edgeSvg}
      ${nodes.map((node) => {
        const p = pos.get(node.id);
        const r = 13 + Math.min(12, (degree.get(node.id) || 0) * 3);
        const label = String(node.title || "Nota").slice(0, 22);
        return `<g class="mem-node${memState.selectedId === node.id ? " sel" : ""}" data-id="${esc(node.id)}" tabindex="0">
          <circle cx="${p.x.toFixed(1)}" cy="${p.y.toFixed(1)}" r="${r}"></circle>
          <text x="${p.x.toFixed(1)}" y="${(p.y + r + 15).toFixed(1)}">${esc(label)}</text></g>`;
      }).join("")}
    </svg>`;
    box.querySelectorAll(".mem-node").forEach((g) => {
      const pick = () => selectMemoryNote(shell, g.dataset.id);
      g.addEventListener("click", pick);
      g.addEventListener("keydown", (e) => { if (e.key === "Enter") pick(); });
    });
  }
  function selectMemoryNote(shell, id) {
    memState.selectedId = id;
    paintMemoryGraph(shell);
    paintMemoryNotes(shell);
    const note = memState.notes.find((n) => String(n.id) === String(id));
    const detail = shell.body.querySelector("#mem-detail");
    if (note) {
      detail.innerHTML = `<div class="st-note">${icon("memory", "sm")}<span><b></b><br><span class="mem-detail-body"></span></span></div>`;
      detail.querySelector("b").textContent = note.title || "Nota sem título";
      detail.querySelector(".mem-detail-body").textContent = String(note.body || "").slice(0, 420);
      document.getElementById("mem-note-" + id)?.scrollIntoView({ behavior: "smooth", block: "nearest" });
    } else {
      detail.innerHTML = '<p class="hint">Essa nota não está na lista atual (talvez por causa da busca). Limpe a busca pra ver todas.</p>';
    }
  }

  /* ================= 7. Tarefas ================= */
  const tasksState = { tasks: [], editingId: null };
  const SCHEDULE_LABEL = { once: "uma vez", daily: "todo dia", interval: "a cada intervalo" };
  async function renderTarefas(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    const refreshBtn = document.createElement("button");
    refreshBtn.className = "st-btn small";
    refreshBtn.innerHTML = icon("refresh", "sm") + "<span>Atualizar</span>";
    refreshBtn.onclick = () => renderTarefas(shell);
    actions.appendChild(refreshBtn);
    body.innerHTML = `
      <div class="st-note" style="margin-bottom:14px">${icon("info", "sm")}<span>As rotinas rodam <b>com o app aberto</b>. Se o FreeCode estiver fechado no horário, a tarefa espera e roda quando você voltar (ou você roda na hora pelo botão).</span></div>
      <div class="st-panel" style="margin-bottom:14px">
        <h3 id="task-form-title">${icon("plus", "sm")} Nova tarefa</h3>
        <div class="st-form-grid" style="margin:12px 0 0">
          <div class="st-field"><label for="task-title">Título</label>
            <input id="task-title" type="text" placeholder="ex.: Resumo da manhã" autocomplete="off"></div>
          <div class="st-field"><label for="task-kind">Quando roda</label>
            <select id="task-kind">
              <option value="once">Uma vez</option>
              <option value="daily">Todo dia</option>
              <option value="interval">A cada intervalo</option>
            </select></div>
          <div class="st-field" id="task-at-field"><label for="task-at" id="task-at-label">Data e hora</label>
            <input id="task-at" type="datetime-local"></div>
          <div class="st-field hidden" id="task-minutes-field"><label for="task-minutes">A cada quantos minutos</label>
            <input id="task-minutes" type="number" min="1" step="1" value="60"></div>
        </div>
        <div class="st-field" style="margin-top:12px"><label for="task-prompt">O que o agente deve fazer</label>
          <textarea id="task-prompt" rows="3" placeholder="Ex.: lê os arquivos alterados hoje e escreve um resumo em resumo.md"></textarea></div>
        <div class="st-row" style="margin-top:14px">
          <button class="st-btn primary" id="task-save">${icon("check", "sm")}<span>Salvar tarefa</span></button>
          <button class="st-btn hidden" id="task-cancel-edit">Cancelar edição</button>
        </div>
        <p class="st-status" id="task-status"></p>
      </div>
      <div id="tasks-list">${loadingHtml("Buscando tarefas…")}</div>`;
    const kindSel = body.querySelector("#task-kind");
    const syncKind = () => {
      const kind = kindSel.value;
      body.querySelector("#task-at-field").classList.toggle("hidden", kind === "interval");
      body.querySelector("#task-minutes-field").classList.toggle("hidden", kind !== "interval");
      const at = body.querySelector("#task-at");
      if (kind === "daily") { at.type = "time"; body.querySelector("#task-at-label").textContent = "Horário de todo dia"; }
      else { at.type = "datetime-local"; body.querySelector("#task-at-label").textContent = "Data e hora"; }
    };
    kindSel.onchange = syncKind;
    syncKind();
    const status = body.querySelector("#task-status");
    const setStatus = (text, cls) => { status.textContent = text || ""; status.className = "st-status" + (cls ? " " + cls : ""); };
    body.querySelector("#task-cancel-edit").onclick = () => { tasksState.editingId = null; renderTarefas(shell); };
    body.querySelector("#task-save").onclick = async (e) => {
      const title = body.querySelector("#task-title").value.trim();
      const prompt = body.querySelector("#task-prompt").value.trim();
      const kind = kindSel.value;
      const at = body.querySelector("#task-at").value;
      const minutes = Number(body.querySelector("#task-minutes").value || 0);
      if (!title) { setStatus("Dê um título pra tarefa.", "err"); return; }
      if (!prompt) { setStatus("Escreva o que o agente deve fazer.", "err"); return; }
      if (kind !== "interval" && !at) { setStatus(kind === "daily" ? "Escolha o horário." : "Escolha a data e a hora.", "err"); return; }
      if (kind === "interval" && (!minutes || minutes < 1)) { setStatus("Intervalo precisa ser de pelo menos 1 minuto.", "err"); return; }
      const existing = tasksState.tasks.find((t) => t.id === tasksState.editingId);
      const task = {
        ...(existing || {}),
        title, prompt,
        schedule: { kind, at: kind === "interval" ? "" : at, minutes: kind === "interval" ? minutes : 0 },
        enabled: existing ? existing.enabled !== false : true,
      };
      if (tasksState.editingId) task.id = tasksState.editingId;
      e.currentTarget.disabled = true;
      try {
        const r = await api("/api/tasks/save", { task });
        if (r.ok === false) throw new Error(r.error || "Não consegui salvar a tarefa.");
        tasksState.editingId = null;
        toast("Tarefa salva.");
        renderTarefas(shell);
      } catch (err) { e.currentTarget.disabled = false; setStatus(err.message, "err"); }
    };
    try {
      const r = await api("/api/tasks");
      tasksState.tasks = r.tasks || [];
      paintTasks(shell);
      if (tasksState.editingId) fillTaskForm(shell);
    } catch (e) {
      errorBox(body.querySelector("#tasks-list"), e, () => renderTarefas(shell));
    }
  }
  function fillTaskForm(shell) {
    const task = tasksState.tasks.find((t) => t.id === tasksState.editingId);
    if (!task) { tasksState.editingId = null; return; }
    const body = shell.body;
    body.querySelector("#task-form-title").innerHTML = icon("pen", "sm") + " Editando tarefa";
    body.querySelector("#task-title").value = task.title || "";
    body.querySelector("#task-prompt").value = task.prompt || "";
    const kind = task.schedule?.kind || "once";
    body.querySelector("#task-kind").value = kind;
    body.querySelector("#task-kind").dispatchEvent(new Event("change"));
    if (task.schedule?.at) body.querySelector("#task-at").value = task.schedule.at;
    if (task.schedule?.minutes) body.querySelector("#task-minutes").value = task.schedule.minutes;
    body.querySelector("#task-cancel-edit").classList.remove("hidden");
    body.querySelector("#task-title").focus();
  }
  function paintTasks(shell) {
    const list = shell.body.querySelector("#tasks-list");
    if (!tasksState.tasks.length) {
      list.innerHTML = emptyBox("tasks", "Nenhuma tarefa agendada ainda.<br>Crie a primeira aqui em cima.");
      return;
    }
    list.innerHTML = '<div class="st-grid"></div>';
    const grid = list.querySelector(".st-grid");
    tasksState.tasks.forEach((task) => {
      const schedule = task.schedule || {};
      const when = schedule.kind === "interval"
        ? `a cada ${schedule.minutes || "?"} min`
        : schedule.kind === "daily" ? `todo dia às ${schedule.at || "?"}`
        : `uma vez em ${fmtDate(schedule.at)}`;
      const statusText = task.status || (task.enabled === false ? "desligada" : "aguardando");
      const card = document.createElement("div");
      card.className = "st-card task-card";
      card.innerHTML = `
        <h4>${icon("clock")}<span class="st-grow"></span>
          <span class="st-badge ${task.enabled === false ? "" : "ok"}">${task.enabled === false ? "desligada" : "ligada"}</span></h4>
        <p class="task-prompt"></p>
        <p>${icon("refresh", "sm")} ${esc(SCHEDULE_LABEL[schedule.kind] || schedule.kind || "")} · ${esc(when)}</p>
        <p>Status: <b class="task-status"></b></p>
        <p>Próxima execução: ${esc(task.nextRun ? fmtDate(task.nextRun) : "—")} · Última: ${esc(task.lastRun ? fmtDate(task.lastRun) : "nunca")}</p>
        ${task.result ? '<div class="task-result"></div>' : ""}
        <div class="st-foot">
          <label class="st-switch"><input type="checkbox" data-act="toggle" ${task.enabled === false ? "" : "checked"}><span>Ligada</span></label>
          <span class="st-grow"></span>
          <button class="st-btn small primary" data-act="run">${icon("play", "sm")}<span>Rodar agora</span></button>
          <button class="st-btn small" data-act="edit">${icon("pen", "sm")}<span>Editar</span></button>
          <button class="st-btn small danger" data-act="delete">${icon("trash", "sm")}<span>Apagar</span></button>
        </div>`;
      card.querySelector("h4 .st-grow").textContent = task.title || "Tarefa";
      card.querySelector(".task-prompt").textContent = task.prompt || "";
      card.querySelector(".task-status").textContent = statusText;
      const result = card.querySelector(".task-result");
      if (result) result.textContent = task.result;
      card.querySelector('[data-act="toggle"]').onchange = async (e) => {
        try {
          const r = await api("/api/tasks/save", { task: { ...task, enabled: e.target.checked } });
          if (r.ok === false) throw new Error(r.error || "Não consegui " + (e.target.checked ? "ligar" : "desligar") + " a tarefa.");
          toast(e.target.checked ? "Tarefa ligada." : "Tarefa desligada.");
          renderTarefas(shell);
        } catch (err) { e.target.checked = !e.target.checked; toast(err.message, true); }
      };
      card.querySelector('[data-act="run"]').onclick = async (e) => {
        const btn = e.currentTarget;
        btn.disabled = true;
        btn.innerHTML = '<span class="st-spinner"></span><span>Rodando…</span>';
        try {
          const r = await api("/api/tasks/run", { id: task.id });
          if (r.ok === false) throw new Error(r.error || "A tarefa não rodou.");
          toast("Tarefa executada.");
          renderTarefas(shell);
        } catch (err) {
          btn.disabled = false;
          btn.innerHTML = icon("play", "sm") + "<span>Rodar agora</span>";
          toast(err.message, true);
        }
      };
      card.querySelector('[data-act="edit"]').onclick = () => {
        tasksState.editingId = task.id;
        fillTaskForm(shell);
        shell.body.scrollTo({ top: 0, behavior: "smooth" });
      };
      card.querySelector('[data-act="delete"]').onclick = async () => {
        const ok = await confirmDialog({
          title: "Apagar tarefa?", iconName: "trash", danger: true, confirmLabel: "Apagar tarefa",
          bodyHtml: `<p>A rotina <b>${esc(task.title || "")}</b> será apagada e não roda mais.</p>`,
        });
        if (!ok) return;
        try {
          const r = await api("/api/tasks/delete", { id: task.id });
          if (r.ok === false) throw new Error(r.error || "Não consegui apagar.");
          toast("Tarefa apagada.");
          renderTarefas(shell);
        } catch (e) { toast(e.message, true); }
      };
      grid.appendChild(card);
    });
  }

  /* ================= 8. Navegador ================= */
  const browserState = { history: [], current: null, built: false };
  async function renderNavegador(shell) {
    const { body, actions } = shell;
    actions.innerHTML = "";
    if (browserState.built) return;
    browserState.built = true;
    body.innerHTML = `
      <div class="st-note" style="margin-bottom:14px">${icon("info", "sm")}<span>Este navegador <b>lê páginas públicas</b> e mostra o texto e os links — é a mesma leitura que o agente usa. Páginas que pedem login não abrem aqui, e <b>não há cofre de senhas nesta versão</b>.</span></div>
      <div class="st-toolbar">
        <button class="st-btn small" id="browser-back" disabled>${icon("back", "sm")}<span>Voltar</span></button>
        <div class="st-search" style="max-width:none">${icon("globe")}
          <input id="browser-url" type="url" placeholder="https://exemplo.com/pagina" autocomplete="off"></div>
        <button class="st-btn small primary" id="browser-open">${icon("globe", "sm")}<span>Abrir</span></button>
      </div>
      <p class="st-status" id="browser-status" style="margin:0 0 10px"></p>
      <div id="browser-content">${emptyBox("globe", "Cole o endereço de uma página pública aqui em cima e aperte <b>Abrir</b>.")}</div>`;
    $("browser-open").onclick = () => openBrowserPage($("browser-url").value);
    $("browser-url").addEventListener("keydown", (e) => { if (e.key === "Enter") openBrowserPage(e.target.value); });
    $("browser-back").onclick = () => {
      browserState.history.pop();
      const prev = browserState.history[browserState.history.length - 1];
      if (prev) paintBrowserPage(prev, false);
      syncBrowserBack();
    };
    try {
      const r = await api("/api/browser/state");
      const last = r.page || r.current || (r.url ? r : null);
      if (last && (last.text || last.title)) {
        browserState.history = [last];
        paintBrowserPage(last, false);
        syncBrowserBack();
      }
    } catch { /* sem página anterior: tela inicial já está de pé */ }
  }
  function syncBrowserBack() {
    const btn = $("browser-back");
    if (btn) btn.disabled = browserState.history.length < 2;
  }
  function browserStatus(text, cls) {
    const el = $("browser-status");
    if (el) { el.textContent = text || ""; el.className = "st-status" + (cls ? " " + cls : ""); }
  }
  async function openBrowserPage(rawUrl) {
    let url = String(rawUrl || "").trim();
    if (!url) { browserStatus("Cole o endereço da página.", "err"); return; }
    if (!/^https?:\/\//i.test(url)) url = "https://" + url;
    const btn = $("browser-open");
    btn.disabled = true;
    browserStatus("Lendo " + url + "…");
    $("browser-content").innerHTML = loadingHtml("Lendo a página…");
    try {
      const r = await api("/api/browser/open", { url });
      if (r.ok === false) throw new Error(r.error || "Não consegui ler essa página.");
      const page = { url: r.url || url, title: r.title || "", text: r.text || "", links: r.links || [] };
      browserState.history.push(page);
      paintBrowserPage(page, true);
      browserStatus("");
    } catch (e) {
      browserStatus(e.message, "err");
      errorBox($("browser-content"), e, () => openBrowserPage(url));
    }
    btn.disabled = false;
    syncBrowserBack();
  }
  function paintBrowserPage(page, updateInput) {
    browserState.current = page;
    if (updateInput !== false) $("browser-url").value = page.url || "";
    else $("browser-url").value = page.url || "";
    const links = page.links || [];
    const content = $("browser-content");
    content.innerHTML = `
      <article class="browser-page">
        <h3></h3>
        <p class="browser-url"></p>
        <div class="browser-text"></div>
      </article>
      ${links.length ? `<h3 style="font-size:15px;margin:18px 0 8px">${icon("link", "sm")} Links da página (${links.length})</h3>
      <div class="browser-links" id="browser-links"></div>` : '<p class="hint" style="margin-top:14px">Nenhum link encontrado nessa página.</p>'}`;
    content.querySelector("h3").textContent = page.title || "Página sem título";
    content.querySelector(".browser-url").textContent = page.url || "";
    content.querySelector(".browser-text").textContent = page.text || "(A página não devolveu texto legível.)";
    const linksBox = content.querySelector("#browser-links");
    if (linksBox) links.slice(0, 300).forEach((link) => {
      let href = link.href || "";
      try { href = new URL(href, page.url).href; } catch { /* mantém como veio */ }
      const btn = document.createElement("button");
      btn.className = "browser-link";
      btn.innerHTML = `${icon("link", "sm")}<span></span><small></small>`;
      btn.querySelector("span").textContent = link.text || href;
      btn.querySelector("small").textContent = href;
      btn.title = href;
      btn.onclick = () => openBrowserPage(href);
      linksBox.appendChild(btn);
    });
  }
})();
