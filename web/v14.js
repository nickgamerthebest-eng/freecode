"use strict";
/* FreeCode v1.4 "Show de Agentes": palco 2D (NÃO é 3D — correção do
   Nick) onde todas as IAs conectadas trabalham juntas. Personagens 2D
   nas mesas, balão com o que cada IA está fazendo agora, animações
   suaves (digitando, pensando com pontinhos, comemoração, erro),
   setas 2D de quem passa tarefa pra quem, progresso da missão.
   Modos: Equipe, Debate, Corrida. Overlay próprio (padrão v13),
   sidebar + hero + /show. Contrato: /api/v14/show/*. */
(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const arr = (v) => (Array.isArray(v) ? v : []);
  const IC = {
    show: '<path d="M12 3v3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><circle cx="12" cy="13" r="4"/><path d="M4 21h16"/><path d="M7 21v-2.5A5 5 0 0 1 12 16a5 5 0 0 1 5 2.5V21"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    pause: '<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>',
    trophy: '<path d="M8 21h8"/><path d="M12 17v4"/><path d="M7 4h10v6a5 5 0 0 1-10 0Z"/><path d="M7 6H4a1 1 0 0 0-1 1c0 2.2 1.8 4 4 4"/><path d="M17 6h3a1 1 0 0 1 1 1c0 2.2-1.8 4-4 4"/>',
    users: '<path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M22 21v-2a4 4 0 0 0-3-3.9"/><path d="M16 3.1a4 4 0 0 1 0 7.8"/>',
    debate: '<path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2Z"/>',
    race: '<path d="M4 15s1-1 4-1 5 2 8 2 4-1 4-1V3s-1 1-4 1-5-2-8-2-4 1-4 1Z"/><path d="M4 22v-7"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    infinity: '<path d="M12 12c-2-2.7-4-4-6-4a4 4 0 1 0 0 8c2 0 4-1.3 6-4Zm0 0c2 2.7 4 4 6 4a4 4 0 0 0 0-8c-2 0-4 1.3-6 4Z"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m11 12 9.5-9.5"/><path d="m16 7 3 3"/>',
    cloud: '<path d="M17.5 19a4.5 4.5 0 0 0 .4-9A7 7 0 0 0 4.3 12 3.5 3.5 0 0 0 6 19Z"/>',
    heart: '<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3.4 1-4.5 2.5C10.9 4 9.3 3 7.5 3A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7Z"/>',
    cpu: '<rect x="5" y="5" width="14" height="14" rx="2"/><rect x="9.5" y="9.5" width="5" height="5" rx="1"/><path d="M9 2v3M15 2v3M9 19v3M15 19v3M2 9h3M2 15h3M19 9h3M19 15h3"/>',
  };
  const ic = (n, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[n] || IC.show}</svg>`;
  const kindIcon = (k) => k === "cloudflare" ? "cloud" : k === "chave" ? "key" : k === "local" ? "cpu" : "infinity";
  const kindLabel = (k) => k === "cloudflare" ? "Cloudflare" : k === "chave" ? "com sua chave" : k === "local" ? "local" : "free sem chave";
  const statusLabel = { pronto: "pronto", pensando: "pensando", trabalhando: "trabalhando", pausado: "pausado", terminou: "terminou", erro: "erro", cancelado: "cancelado" };

  /* Personagem 2D na mesa: cabeça, fone, corpo, monitor com código.
     O status muda a pose: digitando / pensando / comemorando / erro. */
  function character(status, seed) {
    const tones = ["#e8e8e8", "#cfcfcf", "#bdbdbd", "#dcdcdc", "#c4c4c4", "#e2e2e2", "#d4d4d4", "#cacaca"];
    const skin = tones[seed % tones.length];
    const arms = status === "terminou"
      ? '<path d="M38 62 L24 44" class="v14-arm"/><path d="M62 62 L76 44" class="v14-arm"/>'
      : status === "erro" || status === "cancelado"
        ? '<path d="M38 62 L30 76" class="v14-arm"/><path d="M62 62 L70 76" class="v14-arm"/>'
        : '<path d="M38 62 L46 74" class="v14-arm typing"/><path d="M62 62 L54 74" class="v14-arm typing d2"/>';
    const face = status === "terminou"
      ? '<path d="M44 40 q6 5 12 0" class="v14-face"/><circle cx="44" cy="34" r="1.8" class="v14-eye"/><circle cx="56" cy="34" r="1.8" class="v14-eye"/>'
      : status === "erro"
        ? '<path d="M44 43 q6-4 12 0" class="v14-face"/><path d="m42 32 4 4m0-4-4 4M54 32l4 4m0-4-4 4" class="v14-face"/>'
        : '<path d="M45 41 h10" class="v14-face"/><circle cx="44" cy="34" r="1.8" class="v14-eye"/><circle cx="56" cy="34" r="1.8" class="v14-eye"/>';
    const screen = status === "erro"
      ? '<path d="m44 82 12 10m0-10-12 10" class="v14-screen-x"/>'
      : status === "terminou"
        ? '<path d="m42 87 6 6 12-12" class="v14-screen-ok"/>'
        : '<path d="M40 82h14M40 87h20M40 92h11" class="v14-code-lines"/>';
    return `<svg class="v14-char st-${esc(status)}" viewBox="0 0 100 104" aria-hidden="true">
      <circle cx="50" cy="36" r="17" fill="${skin}" class="v14-head"/>
      <path d="M33 36a17 17 0 0 1 34 0" class="v14-phones"/><rect x="29" y="34" width="7" height="13" rx="3" class="v14-phone"/><rect x="64" y="34" width="7" height="13" rx="3" class="v14-phone"/>
      ${face}
      <path d="M36 78v-8a14 10 0 0 1 28 0v8Z" class="v14-body"/>
      ${arms}
      <rect x="8" y="98" width="84" height="5" rx="2" class="v14-desk"/>
      <rect x="34" y="76" width="32" height="22" rx="3" class="v14-monitor"/>${screen}
      <rect x="46" y="98" width="8" height="3" class="v14-monitor-stand"/>
    </svg>`;
  }

  const S = { open: false, roster: null, mission: null, mode: "equipe", agents: 4, parallel: 3,
    text: "", err: null, msg: null, poll: null, confirmApply: null, lastFocus: null, showAll: false };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };

  async function api(path, body) {
    let res;
    try {
      res = await fetch(path, {
        method: body === undefined ? "GET" : "POST",
        headers: { "Content-Type": "application/json", ...(session() ? { "X-FC-Session": session() } : {}) },
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch { const e = new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?"); e.status = 0; throw e; }
    const text = await res.text().catch(() => "");
    let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    if (!res.ok) {
      const e = new Error((data && data.error) || (res.status === 404
        ? "O Show de Agentes da v1.4 ainda não está neste build (404). Atualize o FreeCode e tente de novo."
        : `O servidor respondeu ${res.status}. Tente de novo.`));
      e.status = res.status; e.data = data; throw e;
    }
    return data ?? {};
  }

  async function load() {
    try {
      const st = await api("/api/v14/show/state");
      if (st.mission) S.mission = st.mission;
      if (st.roster) S.roster = st.roster;
      if (!S.roster) S.roster = await api("/api/v14/show/roster");
      S.err = null;
    } catch (e) { S.err = e.message; }
    render();
    schedulePoll();
  }
  function schedulePoll() {
    clearTimeout(S.poll);
    if (S.open && S.mission && S.mission.status === "rodando") {
      S.poll = setTimeout(async () => {
        try { const st = await api("/api/v14/show/state?id=" + encodeURIComponent(S.mission.id)); if (st.mission) S.mission = st.mission; } catch {}
        render(); schedulePoll();
      }, 900);
    }
  }

  function agentCard(a, i, live) {
    const st = a.status || "pronto";
    const dots = st === "pensando" ? '<span class="v14-dots"><i></i><i></i><i></i></span>' : "";
    const badge = a.votes ? `<span class="v14-badge">${a.votes} voto(s)</span>` : a.score ? `<span class="v14-badge">nota ${a.score}</span>` : "";
    const winner = live && S.mission && S.mission.winner === i && S.mission.status !== "rodando";
    return `<article class="v14-agent st-${esc(st)} ${winner ? "winner" : ""}" data-agent-card="${esc(a.id)}">
      <div class="v14-bubble">${esc(a.bubble || "pronto pra missão!")}${dots}</div>
      ${character(st, i)}
      <div class="v14-agent-name">${winner ? ic("trophy", "sm") : ""}${esc(a.name)}</div>
      <div class="v14-agent-meta">${ic(kindIcon(a.kind), "sm")} ${esc(a.providerName)} · ${esc(kindLabel(a.kind))}</div>
      ${a.role ? `<div class="v14-role">${esc(a.role)}${a.task ? " — " + esc(a.task) : ""}</div>` : ""}
      <div class="v14-agent-foot">
        <span class="v14-status st-${esc(st)}"><i></i>${esc(statusLabel[st] || st)}</span>${badge}
        ${live && S.mission && S.mission.status === "rodando" ? `<button type="button" class="v14-mini" data-act="pause" data-agent="${esc(a.id)}" data-paused="${a.paused ? "1" : ""}">${ic(a.paused ? "play" : "pause", "sm")}${a.paused ? "Retomar" : "Pausar"}</button>` : ""}
        ${live && S.mission && S.mission.mode === "corrida" && S.mission.status === "pronto" && a.output ? `<button type="button" class="v14-mini" data-act="winner" data-index="${i}">${ic("trophy", "sm")}Escolher vencedora</button>` : ""}
      </div>
      ${a.error ? `<p class="v14-agent-err">${esc(a.error)}</p>` : ""}
      ${live && a.output ? `<details class="v14-out"><summary>Ver o que ele fez</summary><pre>${esc(a.output)}</pre></details>` : ""}
    </article>`;
  }

  /* Setas 2D: liga quem passou tarefa pra quem (últimas ligações da
     linha do tempo), desenhadas sobre o palco. */
  function drawArrows() {
    const stage = $("v14-stage"), svg = $("v14-arrows");
    if (!stage || !svg || !S.mission) return;
    const links = arr(S.mission.timeline).filter((e) => e.from && e.to).slice(-8);
    const sr = stage.getBoundingClientRect();
    svg.setAttribute("viewBox", `0 0 ${sr.width} ${sr.height}`);
    let paths = "";
    for (const e of links) {
      const from = stage.querySelector(`[data-agent-card="${CSS.escape(e.from)}"]`);
      const to = stage.querySelector(`[data-agent-card="${CSS.escape(e.to)}"]`);
      if (!from || !to || from === to) continue;
      const fr = from.getBoundingClientRect(), tr = to.getBoundingClientRect();
      const x1 = fr.left - sr.left + fr.width / 2, y1 = fr.top - sr.top + 26;
      const x2 = tr.left - sr.left + tr.width / 2, y2 = tr.top - sr.top + 26;
      const mx = (x1 + x2) / 2, my = Math.min(y1, y2) - 34;
      paths += `<path d="M${x1} ${y1} Q${mx} ${my} ${x2} ${y2}" class="v14-arrow" marker-end="url(#v14-arrowhead)"/>`;
    }
    svg.innerHTML = `<defs><marker id="v14-arrowhead" markerWidth="8" markerHeight="8" refX="6" refY="3" orient="auto"><path d="M0 0 7 3 0 6Z" class="v14-arrowhead"/></marker></defs>` + paths;
  }

  function body() {
    if (S.err) return `<div class="v14-problem"><b>Ops</b><p>${esc(S.err)}</p></div>`;
    if (!S.roster) return `<p class="v14-loading">Chamando as IAs pro palco…</p>`;
    const r = S.roster, m = S.mission;
    const running = m && m.status === "rodando";
    const modes = arr(r.modes).map((md) => `
      <button type="button" class="v14-mode ${S.mode === md.id ? "on" : ""}" data-mode="${esc(md.id)}" ${running ? "disabled" : ""}>
        ${ic(md.id === "equipe" ? "users" : md.id === "debate" ? "debate" : "race")}
        <b>${esc(md.title)}</b><span>${esc(md.desc)}</span>
      </button>`).join("");
    const rosterAgents = arr(r.agents);
    const shown = S.showAll ? rosterAgents : rosterAgents.slice(0, 8);
    const stageAgents = m ? arr(m.agents) : shown.map((a) => ({ ...a, bubble: "pronto pra missão!" }));
    const stage = `<div class="v14-stage-wrap">
      <div class="v14-stage" id="v14-stage">
        <svg id="v14-arrows" class="v14-arrows" aria-hidden="true"></svg>
        ${stageAgents.map((a, i) => agentCard(a, i, !!m)).join("")}
      </div>
      ${!m && rosterAgents.length > 8 ? `<button type="button" class="v14-mini" data-act="show-all">${S.showAll ? "Mostrar menos" : `Ver todas as ${rosterAgents.length} IAs no palco`}</button>` : ""}
    </div>`;
    const missionBox = m ? `
      <div class="v14-mission">
        <div class="v14-row"><b>${esc(m.phase || "")}</b>
          <span class="v14-pill ${m.status === "pronto" ? "ok" : ""}">${esc(m.status)}</span>
          ${running ? `<button type="button" class="v14-btn danger" data-act="cancel">Cancelar tudo</button>` : ""}
        </div>
        <div class="v14-bar" role="progressbar" aria-valuenow="${Number(m.progress) || 0}"><div style="width:${Number(m.progress) || 0}%"></div></div>
        <p class="v14-honest">${esc(m.honest || "")}</p>
        <details class="v14-timeline" ${running ? "open" : ""}><summary>Linha do tempo do show</summary>
          <ul>${arr(m.timeline).slice(-30).map((e) => `<li><span>${esc(e.at)}</span> ${esc(e.text)}</li>`).join("")}</ul>
        </details>
        ${m.final ? `<div class="v14-final"><h3>Resultado final</h3>
          ${arr(m.credits).length ? `<p class="v14-credits">${arr(m.credits).map(esc).join("<br>")}</p>` : ""}
          <pre>${esc(m.final)}</pre>
          <div class="v14-row wrap">
            ${arr(m.finalFiles).length ? `<button type="button" class="v14-btn primary" data-act="apply" ${m.applied ? "disabled" : ""}>${m.applied ? "Já aplicado no projeto" : "Aplicar arquivos no projeto (" + arr(m.finalFiles).join(", ") + ")"}</button>` : ""}
            <button type="button" class="v14-btn" data-act="report">${ic("download", "sm")} Exportar relatório da missão</button>
            <button type="button" class="v14-btn" data-act="copy-final">Copiar resultado</button>
          </div>
          ${S.confirmApply ? `<div class="v14-confirm"><b>Aplicar no projeto?</b>
            <p>Arquivos: ${arr(S.confirmApply).map(esc).join(", ")}. Grava com checkpoint — dá pra desfazer com /undo.</p>
            <div class="v14-row"><button type="button" class="v14-btn primary" data-act="apply-yes">Aprovar e aplicar</button>
            <button type="button" class="v14-btn" data-act="apply-no">Cancelar</button></div></div>` : ""}
        </div>` : ""}
      </div>` : "";
    return `${S.msg ? `<div class="v14-msg ${S.msg.ok ? "ok" : "err"}">${esc(S.msg.text)}</div>` : ""}
      <p class="v14-sub"><b>${r.total} IAs no palco</b> — ${r.freeCount} free sem chave${r.connectedCount ? ` + ${r.connectedCount} com suas chaves conectadas` : ""}. Conecte mais chaves grátis em Configurações → API Keys e elas entram no show sozinhas.</p>
      ${stage}
      <div class="v14-modes">${modes}</div>
      <label class="v14-label">Missão pra equipe
        <textarea id="v14-mission" rows="3" placeholder="Ex.: cria um jogo de obby / faz um site de loja / resolve esse bug…" ${running ? "disabled" : ""}>${esc(S.text)}</textarea></label>
      <div class="v14-row wrap">
        <label class="v14-label inline">Agentes no show
          <select id="v14-agents" ${running ? "disabled" : ""}>${[2, 3, 4, 5, 6, 8].map((n) => `<option value="${n}" ${S.agents === n ? "selected" : ""}>${n}</option>`).join("")}</select></label>
        <label class="v14-label inline">Ao mesmo tempo (segura o limite free)
          <select id="v14-parallel" ${running ? "disabled" : ""}>${[1, 2, 3, 4, 6].map((n) => `<option value="${n}" ${S.parallel === n ? "selected" : ""}>${n}</option>`).join("")}</select></label>
        <button type="button" class="v14-btn primary big" data-act="start" ${running ? "disabled" : ""}>${ic("play", "sm")} ${running ? "Show rolando…" : "Começar o show"}</button>
      </div>
      ${missionBox}
      <p class="v14-honest">${esc(r.honest || "")}</p>`;
  }

  function render() {
    if (!S.open) return;
    let root = $("v14-root");
    if (!root) { root = document.createElement("div"); root.id = "v14-root"; document.body.appendChild(root); }
    const prevText = $("v14-mission") ? $("v14-mission").value : null;
    if (prevText !== null && document.activeElement === $("v14-mission")) S.text = prevText;
    root.innerHTML = `<div class="v14-back" role="dialog" aria-modal="true" aria-label="Show de Agentes">
      <div class="v14-card">
        <div class="v14-head">
          <div class="v14-title">${ic("show")} Show de Agentes <span class="v14-ver">v1.4 · palco 2D</span></div>
          <button type="button" class="v14-close" data-act="close" title="Fechar">${ic("x")}</button>
        </div>
        <div class="v14-body">${body()}</div>
      </div>
    </div>`;
    root.querySelectorAll("[data-mode]").forEach((b) => b.addEventListener("click", () => { S.mode = b.dataset.mode; render(); }));
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => act(b.dataset.act, b)));
    const ta = $("v14-mission");
    if (ta) ta.addEventListener("input", () => { S.text = ta.value; });
    requestAnimationFrame(drawArrows);
  }

  async function act(action, btn) {
    if (action === "close") return close();
    if (action === "show-all") { S.showAll = !S.showAll; return render(); }
    if (action === "start") {
      const text = ($("v14-mission")?.value || S.text || "").trim();
      if (!text) { S.msg = { ok: false, text: "Escreva a missão primeiro — ex.: cria um jogo de obby." }; return render(); }
      S.text = text; S.msg = null; S.confirmApply = null;
      S.agents = Number($("v14-agents")?.value || S.agents);
      S.parallel = Number($("v14-parallel")?.value || S.parallel);
      try {
        const r = await api("/api/v14/show/start", { mission: text, mode: S.mode, agents: S.agents, parallel: S.parallel });
        if (r.mission) S.mission = r.mission;
        S.msg = { ok: true, text: "Show começou! Olha as IAs trabalhando no palco." };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      render(); schedulePoll(); return;
    }
    if (!S.mission) return;
    if (action === "cancel") {
      try { const r = await api("/api/v14/show/cancel", { id: S.mission.id }); if (r.mission) S.mission = r.mission; } catch (e) { S.msg = { ok: false, text: e.message }; }
      return render();
    }
    if (action === "pause") {
      try {
        const r = await api("/api/v14/show/pause", { id: S.mission.id, agent: btn.dataset.agent, paused: !btn.dataset.paused });
        if (r.mission) S.mission = r.mission;
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      return render();
    }
    if (action === "winner") {
      try {
        const r = await api("/api/v14/show/winner", { id: S.mission.id, index: Number(btn.dataset.index) });
        if (r.mission) S.mission = r.mission;
        S.msg = { ok: true, text: "Vencedora escolhida! O resultado final agora é o dela." };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      return render();
    }
    if (action === "apply") {
      try { await api("/api/v14/show/apply", { id: S.mission.id, approved: false }); }
      catch (e) {
        if (e.data && e.data.needsApproval) { S.confirmApply = e.data.files || []; return render(); }
        S.msg = { ok: false, text: e.message }; return render();
      }
      return;
    }
    if (action === "apply-no") { S.confirmApply = null; return render(); }
    if (action === "apply-yes") {
      S.confirmApply = null;
      try {
        const r = await api("/api/v14/show/apply", { id: S.mission.id, approved: true });
        if (r.mission) S.mission = r.mission;
        S.msg = { ok: true, text: r.message || "Aplicado!" };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      return render();
    }
    if (action === "report") {
      try {
        const r = await api("/api/v14/show/report?id=" + encodeURIComponent(S.mission.id));
        const blob = new Blob([r.report || ""], { type: "text/markdown" });
        const a = document.createElement("a");
        a.href = URL.createObjectURL(blob); a.download = r.filename || "show-de-agentes.md"; a.click();
        setTimeout(() => URL.revokeObjectURL(a.href), 4000);
      } catch (e) { S.msg = { ok: false, text: e.message }; render(); }
      return;
    }
    if (action === "copy-final") {
      try { await navigator.clipboard.writeText(S.mission.final || ""); S.msg = { ok: true, text: "Resultado copiado!" }; }
      catch { S.msg = { ok: false, text: "Não consegui copiar — selecione o texto e copie na mão." }; }
      return render();
    }
  }

  function open() {
    if (!$("v14-root")) { const r = document.createElement("div"); r.id = "v14-root"; document.body.appendChild(r); }
    S.open = true; S.lastFocus = document.activeElement;
    render(); load();
  }
  function close() {
    S.open = false; clearTimeout(S.poll);
    const root = $("v14-root"); if (root) root.innerHTML = "";
    if (S.lastFocus && S.lastFocus.focus) S.lastFocus.focus();
  }
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && S.open) close(); });
  window.addEventListener("resize", () => { if (S.open) drawArrows(); });


  /* ---- Apoiadores (v1.4): quem dá dica aparece aqui. Dados em
     web/apoiadores.json (fácil de atualizar nas próximas versões),
     avatar embutido no app, sem depender de link externo. ---- */
  const AP = { open: false, data: null, err: null };
  async function loadApoiadores() {
    try {
      const res = await fetch("apoiadores.json");
      if (!res.ok) throw new Error("não achei a lista de apoiadores (" + res.status + ")");
      AP.data = await res.json(); AP.err = null;
    } catch (e) { AP.err = e.message; }
    renderApoiadores();
  }
  function apoiadorCard(a) {
    const contribs = arr(a.contribuicoes).map((c) => `
      <li><b>${esc(c.titulo)}</b>
        <span class="v14-ap-status">${esc(c.status || "")}${c.versao ? " · " + esc(c.versao) : ""}</span>
        <p>${esc(c.descricao || "")}</p></li>`).join("");
    const avatar = a.avatar
      ? `<img class="v14-ap-avatar" src="${esc(a.avatar)}" alt="Foto de perfil de ${esc(a.nome)}">`
      : `<span class="v14-ap-avatar fallback">${esc(String(a.nome || "?").slice(0, 1).toUpperCase())}</span>`;
    return `<article class="v14-ap-card ${a.destaque ? "destaque" : ""}">
      <div class="v14-ap-head">${avatar}
        <div class="v14-ap-id">
          <div class="v14-ap-name">${esc(a.nome)} ${a.tag ? `<span class="v14-ap-tag">${esc(a.tag)}</span>` : ""}</div>
          <div class="v14-ap-user">@${esc(a.username || "")}${a.cargo ? " · " + esc(a.cargo) : ""}</div>
          ${a.selo ? `<div class="v14-ap-selo">${ic("trophy", "sm")} ${esc(a.selo)}</div>` : ""}
        </div>
      </div>
      <ul class="v14-ap-list">${contribs}</ul>
    </article>`;
  }
  function renderApoiadores() {
    if (!AP.open) return;
    let root = $("v14-ap-root");
    if (!root) { root = document.createElement("div"); root.id = "v14-ap-root"; document.body.appendChild(root); }
    const d = AP.data;
    const inner = AP.err
      ? `<div class="v14-problem"><b>Ops</b><p>${esc(AP.err)}</p></div>`
      : !d ? `<p class="v14-loading">Chamando os apoiadores…</p>`
      : `<p class="v14-sub">${esc(d.subtitulo || "")}</p>
         <div class="v14-ap-grid">${arr(d.apoiadores).map(apoiadorCard).join("")}</div>
         <div class="v14-ap-cta">${ic("heart")}
           <div><b>Quer aparecer aqui?</b>
           <p>Manda sua dica, ideia ou relato de bug no Discord Best Code. Se virar recurso, seu nome entra nesta aba.</p></div>
           <a class="v14-btn primary" href="${esc(d.conviteDiscord || "https://discord.gg/EV8SCNb4aD")}" target="_blank" rel="noopener">Entrar no Discord</a>
         </div>`;
    root.innerHTML = `<div class="v14-back" role="dialog" aria-modal="true" aria-label="Apoiadores">
      <div class="v14-card">
        <div class="v14-head">
          <div class="v14-title">${ic("heart")} Apoiadores <span class="v14-ver">quem ajuda o FreeCode</span></div>
          <button type="button" class="v14-close" id="v14-ap-close" title="Fechar">${ic("x")}</button>
        </div>
        <div class="v14-body">${inner}</div>
      </div>
    </div>`;
    const c = $("v14-ap-close");
    if (c) c.addEventListener("click", closeApoiadores);
  }
  function openApoiadores() {
    if (!$("v14-ap-root")) { const r = document.createElement("div"); r.id = "v14-ap-root"; document.body.appendChild(r); }
    AP.open = true; renderApoiadores(); loadApoiadores();
  }
  function closeApoiadores() {
    AP.open = false;
    const root = $("v14-ap-root"); if (root) root.innerHTML = "";
  }
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && AP.open) closeApoiadores(); });

  function paintSidebar() {
    if ($("v14-nav")) return true;
    const anchor = $("v13-nav") || $("v12-nav") || $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v14-nav"; nav.setAttribute("aria-label", "FreeCode v1.4 Show de Agentes");
    const btn = document.createElement("button");
    btn.type = "button"; btn.id = "side-v14-show"; btn.className = "side-btn v14-nav";
    btn.title = "Show de Agentes: todas as IAs trabalhando juntas num palco 2D";
    btn.innerHTML = `${ic("show")}<span>Show de Agentes</span>`;
    btn.onclick = () => (S.open ? close() : open());
    nav.appendChild(btn);
    const apBtn = document.createElement("button");
    apBtn.type = "button"; apBtn.id = "side-v14-apoiadores"; apBtn.className = "side-btn v14-nav";
    apBtn.title = "Apoiadores: quem dá dica e ajuda o FreeCode";
    apBtn.innerHTML = `${ic("heart")}<span>Apoiadores</span>`;
    apBtn.onclick = () => (AP.open ? closeApoiadores() : openApoiadores());
    nav.appendChild(apBtn);
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    const hero = $("hero");
    if (hero && !$("hero-show-btn")) {
      const hb = document.createElement("button");
      hb.type = "button"; hb.id = "hero-show-btn"; hb.className = "v14-hero-btn";
      hb.innerHTML = `${ic("show", "sm")} Show de Agentes — IAs trabalhando juntas`;
      hb.onclick = open;
      hero.appendChild(hb);
    }
    return true;
  }
  function init() {
    if (!paintSidebar()) {
      const mo = new MutationObserver(() => { if (paintSidebar()) mo.disconnect(); });
      mo.observe(document.body, { childList: true, subtree: true });
      setTimeout(() => mo.disconnect(), 15000);
    }
  }
  window.fcV14 = { open, close, refresh: load };
  window.fcApoiadores = { open: openApoiadores, close: closeApoiadores };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
