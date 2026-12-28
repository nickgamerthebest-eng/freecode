"use strict";
/* FreeCode v1.7 — Melhorar prompt (/melhorar), Subagentes de verdade,
   Projeto (pasta/regras/repo map), Hooks, Automações, Revisão de diff,
   Sessões paralelas e Modo Code. PRETO E BRANCO, ícones SVG, PT simples.
   Contrato: /api/v17/* (+ /api/ide/* no Modo Code). */
(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>\"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const arr = (v) => (Array.isArray(v) ? v : []);
  const IC = {
    sparkles: '<path d="M12 3l1.9 5.6L19.5 10l-5.6 1.9L12 17.5l-1.9-5.6L4.5 10l5.6-1.4Z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8Z"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
    code: '<path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    save: '<path d="M15.2 3a2 2 0 0 1 1.4.6l3.8 3.8a2 2 0 0 1 .6 1.4V19a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><path d="M17 21v-7a1 1 0 0 0-1-1H8a1 1 0 0 0-1 1v7"/><path d="M7 3v4a1 1 0 0 0 1 1h7"/>',
    play: '<polygon points="6 3 20 12 6 21 6 3"/>',
    ban: '<circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    hook: '<path d="M12 2v10"/><path d="M12 12a5 5 0 1 1-5 5"/><circle cx="12" cy="4" r="2"/>',
    review: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/><path d="m8.5 11 2 2 3.5-4"/>',
    layers: '<path d="m12 2 9 5-9 5-9-5 9-5Z"/><path d="m3 12 9 5 9-5"/><path d="m3 17 9 5 9-5"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    chevR: '<path d="m9 18 6-6-6-6"/>',
    chevD: '<path d="m6 9 6 6 6-6"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    map: '<path d="M14.1 5.6 9 3 3.7 5.3a1 1 0 0 0-.7 1v13.4a.5.5 0 0 0 .7.5L9 18l6 3 5.3-2.3a1 1 0 0 0 .7-1V4.3a.5.5 0 0 0-.7-.5Z"/><path d="M9 3v15"/><path d="M15 6v15"/>',
  };
  const ic = (n, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n] || IC.sparkles}</svg>`;
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };
  async function api(path, body) {
    let res;
    try {
      res = await fetch(path, { method: body === undefined ? "GET" : "POST",
        headers: { "Content-Type": "application/json", ...(session() ? { "X-FC-Session": session() } : {}) },
        body: body === undefined ? undefined : JSON.stringify(body) });
    } catch { throw new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?"); }
    const text = await res.text().catch(() => "");
    let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    if (!res.ok) throw new Error((data && (data.erro || data.error)) ||
      (res.status === 404 ? "Recurso da v1.7 não está neste build (404). Atualize o FreeCode." : "O servidor respondeu " + res.status));
    return data ?? {};
  }
  const ativo = (st) => ["trabalhando", "fila", "aguardando", "buscando", "lendo"].includes(String(st || "").toLowerCase());
  const selo = (st) => `<span class="v17-selo ${ativo(st) ? "ativo" : ""}">${esc(st || "—")}</span>`;

  /* ================= Melhorar prompt ================= */
  const M = { open: false, antes: "", depois: "", nivel: "detalhado", contexto: "chat", fonte: "", busy: false, onUse: null };
  function renderMelhorar() {
    let root = $("v17-melhorar-root");
    if (!M.open) { root?.remove(); return; }
    if (!root) { root = document.createElement("div"); root.id = "v17-melhorar-root"; document.body.appendChild(root); }
    root.className = "v17-root";
    root.innerHTML = `<div class="v17-panel" role="dialog" aria-modal="true" aria-label="Melhorar prompt">
      <div class="v17-head"><span class="v17-title">${ic("sparkles")} Melhorar prompt <span class="v17-ver">v1.7</span></span>
      <button class="v17-close" id="v17-m-close" title="Fechar">${ic("x")}</button></div>
      <div class="v17-body">
        <div class="v17-aviso">Sua ideia simples vira um prompt completo (objetivo, contexto do projeto, requisitos, restrições, formato de saída e critérios de pronto). <b>Você edita e aprova antes de enviar</b> — nada é enviado sozinho.${M.contexto === "fabrica" ? " Contexto: <b>Fábrica de Shorts</b>." : ""}</div>
        <div class="v17-row" role="group" aria-label="Nível">
          <button class="v17-tab ${M.nivel === "rapido" ? "on" : ""}" data-nivel="rapido">Rápido</button>
          <button class="v17-tab ${M.nivel === "detalhado" ? "on" : ""}" data-nivel="detalhado">Detalhado</button>
          <button class="v17-btn ghost" id="v17-m-gerar" ${M.busy ? "disabled" : ""}>${ic("refresh", "sm")} ${M.busy ? "Melhorando…" : "Melhorar de novo"}</button>
          ${M.fonte ? `<span class="v17-muted">Fonte: ${esc(M.fonte)}</span>` : ""}
        </div>
        <div class="v17-antesdepois">
          <div><label class="v17-label" for="v17-m-antes">Antes (sua ideia)</label>
          <textarea class="v17-textarea" id="v17-m-antes">${esc(M.antes)}</textarea></div>
          <div><label class="v17-label" for="v17-m-depois">Depois (edite à vontade)</label>
          <textarea class="v17-textarea" id="v17-m-depois" placeholder="Clique em Melhorar de novo pra gerar">${esc(M.depois)}</textarea></div>
        </div>
        <div class="v17-row">
          <button class="v17-btn" id="v17-m-usar" ${M.depois ? "" : "disabled"}>${ic("check", "sm")} Usar este prompt</button>
          <button class="v17-btn ghost" id="v17-m-cancelar">Cancelar</button>
          <span class="v17-muted">Modelo free/Infinity quando responde; senão template offline declarado na fonte.</span>
        </div>
      </div></div>`;
    const fechar = () => { M.open = false; renderMelhorar(); };
    $("v17-m-close").onclick = fechar;
    $("v17-m-cancelar").onclick = fechar;
    root.querySelectorAll("[data-nivel]").forEach((b) => b.onclick = () => { M.nivel = b.dataset.nivel; gerarMelhorar(); });
    $("v17-m-gerar").onclick = gerarMelhorar;
    $("v17-m-usar").onclick = () => {
      const texto = $("v17-m-depois").value.trim();
      if (!texto) return;
      const cb = M.onUse; fechar();
      if (cb) cb(texto);
      else { const input = $("input"); if (input) { input.value = texto; input.dispatchEvent(new Event("input", { bubbles: true })); input.focus(); } }
    };
  }
  async function gerarMelhorar() {
    const antesEl = $("v17-m-antes");
    if (antesEl) M.antes = antesEl.value;
    if (!M.antes.trim()) { M.depois = ""; renderMelhorar(); return; }
    M.busy = true; renderMelhorar();
    try {
      const r = await api("/api/v17/melhorar", { texto: M.antes, nivel: M.nivel, contexto: M.contexto });
      M.depois = r.depois || ""; M.fonte = r.fonte || "";
    } catch (e) { M.depois = ""; M.fonte = "erro: " + e.message; }
    M.busy = false; renderMelhorar();
  }
  function melhorar(texto, contexto, onUse) {
    M.open = true; M.antes = texto || ""; M.depois = ""; M.fonte = "";
    M.contexto = contexto || "chat"; M.onUse = onUse || null;
    renderMelhorar();
    if (M.antes.trim()) gerarMelhorar();
    else setTimeout(() => $("v17-m-antes")?.focus(), 60);
  }

  /* ================= Painel v1.7 (abas) ================= */
  const TABS = [
    ["subagentes", "Subagentes", "bot"],
    ["projeto", "Projeto", "folder"],
    ["hooks", "Hooks e automações", "hook"],
    ["revisao", "Revisão", "review"],
    ["sessoes", "Sessões", "layers"],
  ];
  const S = { open: false, tab: "subagentes", msg: "", poll: null,
    sub: null, proj: null, regras: null, repomap: null,
    hooks: null, autos: null, review: null, sessoes: null,
    delegTarefa: "", delegSel: new Set(["pesquisar", "programador", "testar"]) };

  function shell(bodyHtml) {
    return `<div class="v17-panel" role="dialog" aria-modal="true" aria-label="FreeCode v1.7">
      <div class="v17-head"><span class="v17-title">${ic("sparkles")} FreeCode <span class="v17-ver">v1.7</span></span>
      <nav class="v17-tabs">${TABS.map(([id, label, icon]) =>
        `<button class="v17-tab ${S.tab === id ? "on" : ""}" data-v17tab="${id}">${ic(icon, "sm")} ${label}</button>`).join("")}
      <button class="v17-tab" id="v17-open-code">${ic("code", "sm")} Modo Code</button></nav>
      <button class="v17-close" id="v17-close" title="Fechar">${ic("x")}</button></div>
      <div class="v17-body">${S.msg ? `<div class="v17-aviso">${esc(S.msg)}</div>` : ""}${bodyHtml}</div></div>`;
  }
  function render() {
    let root = $("v17-root");
    if (!S.open) { root?.remove(); clearTimeout(S.poll); return; }
    if (!root) { root = document.createElement("div"); root.id = "v17-root"; document.body.appendChild(root); }
    root.className = "v17-root";
    const views = { subagentes: viewSub, projeto: viewProjeto, hooks: viewHooks, revisao: viewReview, sessoes: viewSessoes };
    root.innerHTML = shell((views[S.tab] || viewSub)());
    $("v17-close").onclick = close;
    root.querySelectorAll("[data-v17tab]").forEach((b) => b.onclick = () => { S.tab = b.dataset.v17tab; S.msg = ""; render(); loadTab(); });
    $("v17-open-code").onclick = () => { close(); openCode(); };
    bindTab();
  }
  function open(tab) { S.open = true; if (tab) S.tab = tab; render(); loadTab(); }
  function close() { S.open = false; render(); }
  async function loadTab() {
    try {
      if (S.tab === "subagentes") S.sub = await api("/api/v17/subagentes");
      if (S.tab === "projeto") {
        S.proj = await api("/api/v17/projeto");
        S.regras = await api("/api/v17/regras");
      }
      if (S.tab === "hooks") {
        S.hooks = await api("/api/v17/hooks");
        S.autos = await api("/api/v17/automacoes");
      }
      if (S.tab === "sessoes") S.sessoes = await api("/api/v17/sessoes");
    } catch (e) { S.msg = e.message; }
    if (S.open) render();
    schedulePoll();
  }
  function schedulePoll() {
    clearTimeout(S.poll);
    if (!S.open || S.tab !== "subagentes") return;
    const temAtivo = arr(S.sub?.delegacoes).some((d) => d.status === "trabalhando");
    if (temAtivo) S.poll = setTimeout(loadTab, 2500);
  }

  /* ---------- Subagentes ---------- */
  function viewSub() {
    const d = S.sub;
    if (!d) return `<div class="v17-card">Carregando subagentes…</div>`;
    const papeis = arr(d.papeis);
    const delegacoes = arr(d.delegacoes);
    return `
    <div class="v17-aviso">${esc(d.aviso || "")} Aparecem também no <b>Show de Agentes</b>.</div>
    <div class="v17-card"><h3>Delegar pra subagentes em paralelo</h3>
      <label class="v17-label" for="v17-deleg-tarefa">Tarefa geral</label>
      <textarea class="v17-textarea" id="v17-deleg-tarefa" placeholder="Ex.: pesquisar como fazer X, implementar e testar">${esc(S.delegTarefa)}</textarea>
      <div class="v17-row" style="margin:10px 0">${papeis.map((p) =>
        `<label class="v17-check"><input type="checkbox" data-papel="${esc(p.papel)}" ${S.delegSel.has(p.papel) ? "checked" : ""}> ${esc(p.nome)}${p.soLeitura ? " (só leitura)" : ""}</label>`).join("")}
        ${arr(d.personalizados).map((a) =>
        `<label class="v17-check"><input type="checkbox" data-custom="${esc(a.id)}" ${S.delegSel.has("custom:" + a.id) ? "checked" : ""}> ${esc(a.nome)} (personalizado)</label>`).join("")}
      </div>
      <div class="v17-row">
        <button class="v17-btn" id="v17-delegar">${ic("send", "sm")} Delegar agora</button>
        <label class="v17-muted">Ao mesmo tempo:
          <select class="v17-select" id="v17-limite" style="width:auto;display:inline-block">
          ${[1, 2, 3, 4, 5].map((n) => `<option value="${n}" ${d.limiteParalelo === n ? "selected" : ""}>${n}</option>`).join("")}
          </select></label>
        <button class="v17-btn ghost" id="v17-ver-show">${ic("bot", "sm")} Ver no Show</button>
      </div>
    </div>
    <div class="v17-card"><h3>Subagente personalizado</h3>
      <div class="v17-grid">
        <div><label class="v17-label">Nome</label><input class="v17-input" id="v17-custom-nome" placeholder="Ex.: Caçador de bugs"></div>
        <div><label class="v17-label">Papel base (ferramentas)</label>
          <select class="v17-select" id="v17-custom-papel">${papeis.map((p) => `<option value="${esc(p.papel)}">${esc(p.nome)}</option>`).join("")}</select></div>
        <div><label class="v17-label">Provedor (vazio = automático free/Infinity)</label><input class="v17-input" id="v17-custom-provider" placeholder="ex.: groq"></div>
        <div><label class="v17-label">Modelo</label><input class="v17-input" id="v17-custom-model" placeholder="ex.: openai/gpt-oss-120b"></div>
      </div>
      <label class="v17-label" style="margin-top:10px">Instrução própria</label>
      <textarea class="v17-textarea" id="v17-custom-instrucao" placeholder="Ex.: você só procura bug de segurança e aponta arquivo:linha"></textarea>
      <div class="v17-row" style="margin-top:10px"><button class="v17-btn ghost" id="v17-custom-salvar">${ic("plus", "sm")} Salvar personalizado</button></div>
      ${arr(d.personalizados).map((a) => `<div class="v17-item" style="margin-top:8px"><div class="v17-row"><b>${esc(a.nome)}</b>
        <span class="v17-muted">${esc(a.provider || "automático")}${a.model ? " · " + esc(a.model) : ""} · base ${esc(a.papelBase || "programador")}</span>
        <button class="v17-btn ghost small" data-custom-del="${esc(a.id)}" style="margin-left:auto">${ic("trash", "sm")} Apagar</button></div>
        <div class="v17-muted">${esc(a.instrucao)}</div></div>`).join("")}
    </div>
    ${delegacoes.length ? `<div class="v17-card"><h3>Delegações</h3>${delegacoes.map((run) => `
      <div class="v17-item" style="margin-top:10px">
        <div class="v17-row"><b>${esc(run.tarefa)}</b> ${selo(run.status)}
        ${run.status === "trabalhando" ? `<button class="v17-btn ghost small" data-cancel-run="${esc(run.id)}" style="margin-left:auto">${ic("ban", "sm")} Cancelar delegação</button>` : ""}</div>
        ${arr(run.agentes).map((a) => `<div class="v17-item">
          <div class="v17-row"><b>${esc(a.nome)}</b><span class="v17-muted">${esc(a.papel)} · ${esc(a.model)}</span>${selo(a.status)}
          ${ativo(a.status) || a.status === "fila" ? `<button class="v17-btn ghost small" data-cancel-agent="${esc(run.id)}|${esc(a.id)}" style="margin-left:auto">Cancelar este</button>` : ""}</div>
          <div class="v17-muted">${esc(a.detalhe || "")}</div>
          ${a.erro ? `<div class="v17-muted">Erro: ${esc(a.erro)}</div>` : ""}
          ${a.resumo ? `<pre class="v17-pre">${esc(a.resumo)}</pre>` : ""}
        </div>`).join("")}
        ${run.sintese ? `<label class="v17-label">Síntese (o que volta pro principal)</label><pre class="v17-pre">${esc(run.sintese)}</pre>` : ""}
      </div>`).join("")}</div>` : ""}`;
  }

  /* ---------- Projeto ---------- */
  function viewProjeto() {
    const p = S.proj, r = S.regras;
    if (!p) return `<div class="v17-card">Carregando projeto…</div>`;
    return `
    <div class="v17-card"><h3>Pasta do projeto</h3>
      <p class="v17-muted">Atual: <b>${esc(p.projeto)}</b><br>
      Trocar aqui vale pra tudo sem fechar o app: chat, memória, Fábrica e subagentes.</p>
      <div class="v17-row">
        <button class="v17-btn" id="v17-proj-seletor">${ic("folder", "sm")} Escolher pasta…</button>
        <span class="v17-muted">abre o seletor do sistema quando der</span>
      </div>
      <label class="v17-label" style="margin-top:12px">Ou digite o caminho da pasta</label>
      <div class="v17-row"><input class="v17-input" id="v17-proj-caminho" placeholder="/home/voce/meu-projeto" style="flex:1;min-width:220px">
      <label class="v17-check"><input type="checkbox" id="v17-proj-criar"> criar se não existir</label>
      <button class="v17-btn ghost" id="v17-proj-trocar">Trocar de projeto</button></div>
      ${arr(p.recentes).length ? `<label class="v17-label" style="margin-top:12px">Projetos recentes</label>
      <div class="v17-row">${arr(p.recentes).map((x) =>
        `<button class="v17-tab" data-recente="${esc(x)}">${ic("folder", "sm")} ${esc(x)}</button>`).join("")}</div>` : ""}
      <div class="v17-row" style="margin-top:12px"><button class="v17-btn ghost" id="v17-proj-code">${ic("code", "sm")} Abrir no Modo Code</button></div>
    </div>
    <div class="v17-card"><h3>Regras do projeto (FREECODE.md)</h3>
      <p class="v17-muted">${esc(r?.aviso || "")} Ativas agora: <b>${esc(arr(r?.ativas).join(", ") || "nenhuma")}</b></p>
      <textarea class="v17-textarea" id="v17-regras-texto" style="min-height:180px" placeholder="# Regras deste projeto&#10;- Sempre responder em português simples&#10;- Testar antes de dizer que terminou">${esc(r?.conteudo || "")}</textarea>
      <div class="v17-row" style="margin-top:10px"><button class="v17-btn" id="v17-regras-salvar">${ic("save", "sm")} Salvar FREECODE.md</button></div>
    </div>
    <div class="v17-card"><h3>Mapa do projeto (repo map)</h3>
      <p class="v17-muted">Árvore, linguagens, arquivos principais e símbolos — bom pra colar num prompt ou entender o projeto rápido.</p>
      <div class="v17-row"><button class="v17-btn ghost" id="v17-repomap-gerar">${ic("map", "sm")} Gerar mapa</button>
      ${S.repomap ? `<button class="v17-btn ghost" id="v17-repomap-copiar">Copiar markdown</button>
      <span class="v17-muted">${S.repomap.arquivos} arquivos · ${S.repomap.pastas} pastas</span>` : ""}</div>
      ${S.repomap ? `<pre class="v17-pre" id="v17-repomap-md">${esc(S.repomap.markdown)}</pre>` : ""}
    </div>`;
  }

  /* ---------- Hooks e automações ---------- */
  function viewHooks() {
    const h = S.hooks, a = S.autos;
    if (!h || !a) return `<div class="v17-card">Carregando hooks e automações…</div>`;
    return `
    <div class="v17-card"><h3>Hooks do projeto</h3>
      <p class="v17-muted">${esc(h.aviso || "")} Arquivo: <code>${esc(h.arquivo)}</code></p>
      <div class="v17-grid">
        <div><label class="v17-label">Quando</label><select class="v17-select" id="v17-hook-evento">
          ${arr(h.eventos).map((e) => `<option value="${esc(e)}">${esc(e)}</option>`).join("")}</select></div>
        <div><label class="v17-label">Nome</label><input class="v17-input" id="v17-hook-nome" placeholder="Ex.: rodar testes"></div>
      </div>
      <label class="v17-label" style="margin-top:10px">Comando</label>
      <input class="v17-input" id="v17-hook-comando" placeholder="Ex.: go test ./...">
      <div class="v17-row" style="margin-top:10px"><button class="v17-btn" id="v17-hook-salvar">${ic("plus", "sm")} Adicionar hook</button></div>
      ${arr(h.hooks).map((x) => `<div class="v17-item" style="margin-top:8px">
        <div class="v17-row"><b>${esc(x.nome)}</b>${selo(x.evento)}<span class="v17-muted">${x.ativo ? "ativo" : "desligado"}</span>
        <button class="v17-btn ghost small" data-hook-run="${esc(x.id)}" style="margin-left:auto">${ic("play", "sm")} Rodar (com aprovação)</button>
        <button class="v17-btn ghost small" data-hook-del="${esc(x.id)}">${ic("trash", "sm")}</button></div>
        <code class="v17-muted">${esc(x.comando)}</code></div>`).join("")}
    </div>
    <div class="v17-card"><h3>Automações locais</h3>
      <p class="v17-muted">${esc(a.aviso || "")}</p>
      <div class="v17-grid">
        <div><label class="v17-label">Nome</label><input class="v17-input" id="v17-auto-nome" placeholder="Ex.: resumo da manhã"></div>
        <div><label class="v17-label">Gatilho</label><select class="v17-select" id="v17-auto-gatilho">
          <option value="horario">Horário</option><option value="arquivo">Arquivo mudou</option>
          <option value="build-falhou">Build/teste falhou</option></select></div>
        <div><label class="v17-label">Horário (HH:MM)</label><input class="v17-input" id="v17-auto-horario" placeholder="09:30"></div>
        <div><label class="v17-label">Arquivo vigiado (relativo ao projeto)</label><input class="v17-input" id="v17-auto-caminho" placeholder="README.md"></div>
        <div><label class="v17-label">Ação</label><select class="v17-select" id="v17-auto-tipo">
          <option value="prompt">Prompt (missão Agente 24h)</option>
          <option value="comando">Comando (aprovação na caixa)</option></select></div>
      </div>
      <label class="v17-label" style="margin-top:10px">Prompt ou comando</label>
      <textarea class="v17-textarea" id="v17-auto-acao" placeholder="Ex.: revise o que mudou no projeto e resuma"></textarea>
      <div class="v17-row" style="margin-top:10px"><button class="v17-btn" id="v17-auto-salvar">${ic("clock", "sm")} Criar automação</button></div>
      ${arr(a.automacoes).map((x) => `<div class="v17-item" style="margin-top:8px">
        <div class="v17-row"><b>${esc(x.nome)}</b>${selo(x.gatilho)}<span class="v17-muted">${x.ativa ? "ativa" : "desligada"} · ${esc(x.acaoTipo)}</span>
        <button class="v17-btn ghost small" data-auto-test="${esc(x.id)}" style="margin-left:auto">Testar agora</button>
        <button class="v17-btn ghost small" data-auto-del="${esc(x.id)}">${ic("trash", "sm")}</button></div>
        <div class="v17-muted">${esc(x.acao)}${x.ultimoResultado ? `<br>Último disparo: ${esc(x.ultimoResultado)}` : ""}</div></div>`).join("")}
    </div>`;
  }

  /* ---------- Revisão ---------- */
  function viewReview() {
    const r = S.review;
    return `<div class="v17-card"><h3>Revisão de código (diff)</h3>
      <p class="v17-muted">Sem colar nada, revisa o <code>git diff</code> do projeto. Achados com <b>arquivo:linha</b>: checagem local declarada + IA free se você pedir.</p>
      <textarea class="v17-textarea" id="v17-review-diff" placeholder="Cole um diff aqui (opcional)"></textarea>
      <div class="v17-row" style="margin-top:10px">
        <button class="v17-btn" id="v17-review-git">${ic("review", "sm")} Revisar diff do projeto</button>
        <label class="v17-check"><input type="checkbox" id="v17-review-ia" checked> também com IA free</label>
      </div>
      ${r ? `<p class="v17-muted" style="margin-top:12px">${esc(r.fonteDiff)} · ${r.arquivos} arquivo(s) · ${r.linhas} linha(s) novas<br>${esc(r.aviso || "")}</p>
      ${arr(r.achados).length ? arr(r.achados).map((x) => `<div class="v17-item" style="margin-top:8px">
        <div class="v17-row"><b>${esc(x.arquivo)}${x.linha ? ":" + x.linha : ""}</b>${selo(x.gravidade)}<span>${esc(x.titulo)}</span></div>
        <div class="v17-muted">${esc(x.detalhe)}</div></div>`).join("")
        : `<div class="v17-aviso" style="margin-top:10px">Nenhum achado na checagem local. Isso não garante que está perfeito — confira o diff também.</div>`}
      ${r.iaTexto ? `<label class="v17-label" style="margin-top:12px">Revisão da IA (${esc(r.iaFonte)})</label><pre class="v17-pre">${esc(r.iaTexto)}</pre>` : ""}` : ""}
    </div>`;
  }

  /* ---------- Sessões ---------- */
  function viewSessoes() {
    const d = S.sessoes;
    if (!d) return `<div class="v17-card">Carregando sessões…</div>`;
    return `<div class="v17-aviso">${esc(d.aviso || "")} Exportar gera um arquivo .json da conversa (sem chave/senha) pra compartilhar; importar cria uma conversa nova.</div>
    <div class="v17-card"><h3>Sessões paralelas salvas</h3>
      <div class="v17-row">
        <button class="v17-btn" id="v17-sessao-nova">${ic("plus", "sm")} Nova sessão paralela</button>
        <label class="v17-btn ghost" style="cursor:pointer">${ic("upload", "sm")} Importar arquivo
          <input type="file" id="v17-sessao-import" accept=".json,application/json" hidden></label>
      </div>
      ${arr(d.sessoes).map((x) => `<div class="v17-item" style="margin-top:8px">
        <div class="v17-row"><b>${esc(x.titulo)}</b><span class="v17-muted">${x.mensagens} mensagens · ${esc(x.projeto || "")}</span>
        <button class="v17-btn ghost small" data-sessao-export="${esc(x.id)}" style="margin-left:auto">${ic("download", "sm")} Exportar</button>
        <button class="v17-btn ghost small" data-sessao-del="${esc(x.id)}">${ic("trash", "sm")}</button></div></div>`).join("")}
      ${!arr(d.sessoes).length ? `<p class="v17-muted">Nenhuma sessão paralela ainda. Crie uma e converse nela sem misturar com a principal.</p>` : ""}
    </div>`;
  }

  function bindTab() {
    const root = $("v17-root"); if (!root) return;
    const on = (id, fn) => { const el = $(id); if (el) el.onclick = fn; };
    /* subagentes */
    root.querySelectorAll("[data-papel]").forEach((c) => c.onchange = () =>
      c.checked ? S.delegSel.add(c.dataset.papel) : S.delegSel.delete(c.dataset.papel));
    root.querySelectorAll("[data-custom]").forEach((c) => c.onchange = () =>
      c.checked ? S.delegSel.add("custom:" + c.dataset.custom) : S.delegSel.delete("custom:" + c.dataset.custom));
    on("v17-delegar", async () => {
      S.delegTarefa = $("v17-deleg-tarefa").value.trim();
      if (!S.delegTarefa) { S.msg = "Escreva a tarefa geral da delegação."; render(); return; }
      const agentes = [...S.delegSel].map((x) => x.startsWith("custom:")
        ? { customId: x.slice(7) } : { papel: x });
      if (!agentes.length) { S.msg = "Escolha pelo menos um subagente."; render(); return; }
      try {
        await api("/api/v17/subagentes/delegar", { tarefa: S.delegTarefa, agentes });
        S.msg = "Delegação disparada: subagentes trabalhando em paralelo (aprovações caem no cartão/caixa).";
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    const limite = $("v17-limite");
    if (limite) limite.onchange = async () => {
      try { await api("/api/v17/subagentes/limite", { limite: Number(limite.value) }); S.msg = "Limite de paralelismo salvo: " + limite.value + " ao mesmo tempo."; }
      catch (e) { S.msg = e.message; }
      loadTab();
    };
    on("v17-ver-show", () => { close(); window.fcV14?.open(); });
    on("v17-custom-salvar", async () => {
      try {
        await api("/api/v17/subagentes/personalizado", {
          nome: $("v17-custom-nome").value, instrucao: $("v17-custom-instrucao").value,
          papelBase: $("v17-custom-papel").value, provider: $("v17-custom-provider").value.trim(),
          model: $("v17-custom-model").value.trim() });
        S.msg = "Subagente personalizado salvo. Marque ele na delegação pra usar.";
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    root.querySelectorAll("[data-custom-del]").forEach((b) => b.onclick = async () => {
      await api("/api/v17/subagentes/personalizado/apagar", { id: b.dataset.customDel }).catch(() => {});
      loadTab();
    });
    root.querySelectorAll("[data-cancel-run]").forEach((b) => b.onclick = async () => {
      await api("/api/v17/subagentes/cancelar", { id: b.dataset.cancelRun }).catch(() => {});
      loadTab();
    });
    root.querySelectorAll("[data-cancel-agent]").forEach((b) => b.onclick = async () => {
      const [id, agenteId] = b.dataset.cancelAgent.split("|");
      await api("/api/v17/subagentes/cancelar", { id, agenteId }).catch(() => {});
      loadTab();
    });
    /* projeto */
    on("v17-proj-seletor", async () => {
      S.msg = "Abrindo o seletor de pasta do sistema…"; render();
      try {
        const r = await api("/api/v17/projeto/seletor", {});
        S.msg = r.ok ? "Projeto trocado pra " + r.projeto : r.motivo;
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    const trocar = async (caminho, criar) => {
      try {
        const r = await api("/api/v17/projeto/escolher", { caminho, criar: !!criar });
        S.msg = r.aviso + " Pasta: " + r.projeto;
        S.repomap = null;
      } catch (e) { S.msg = e.message; }
      loadTab();
    };
    on("v17-proj-trocar", () => trocar($("v17-proj-caminho").value, $("v17-proj-criar").checked));
    root.querySelectorAll("[data-recente]").forEach((b) => b.onclick = () => trocar(b.dataset.recente, false));
    on("v17-proj-code", () => { close(); openCode(); });
    on("v17-regras-salvar", async () => {
      try {
        const r = await api("/api/v17/regras", { conteudo: $("v17-regras-texto").value });
        S.msg = r.aviso;
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    on("v17-repomap-gerar", async () => {
      try { const r = await api("/api/v17/repomap"); S.repomap = r.mapa; S.msg = ""; }
      catch (e) { S.msg = e.message; }
      render();
    });
    on("v17-repomap-copiar", async () => {
      try { await navigator.clipboard.writeText(S.repomap.markdown); S.msg = "Mapa copiado (markdown)."; }
      catch { S.msg = "Não consegui copiar automaticamente; selecione o texto do mapa e copie."; }
      render();
    });
    /* hooks/automações */
    on("v17-hook-salvar", async () => {
      try {
        await api("/api/v17/hooks", { evento: $("v17-hook-evento").value,
          nome: $("v17-hook-nome").value, comando: $("v17-hook-comando").value, ativo: true });
        S.msg = "Hook salvo. Ele pede sua aprovação antes de rodar.";
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    root.querySelectorAll("[data-hook-del]").forEach((b) => b.onclick = async () => {
      await api("/api/v17/hooks/apagar", { id: b.dataset.hookDel }).catch(() => {}); loadTab();
    });
    root.querySelectorAll("[data-hook-run]").forEach((b) => b.onclick = async () => {
      if (!confirm("Rodar este hook agora? Você está aprovando o comando dele.")) return;
      try {
        const r = await api("/api/v17/hooks/rodar", { id: b.dataset.hookRun, aprovado: true });
        S.msg = (r.ok ? "Hook passou. " : "Hook falhou: " + r.erro + " ") + (r.saida || "").slice(0, 400);
      } catch (e) { S.msg = e.message; }
      render();
    });
    on("v17-auto-salvar", async () => {
      try {
        await api("/api/v17/automacoes", { nome: $("v17-auto-nome").value,
          gatilho: $("v17-auto-gatilho").value, horario: $("v17-auto-horario").value.trim(),
          caminho: $("v17-auto-caminho").value.trim(), acaoTipo: $("v17-auto-tipo").value,
          acao: $("v17-auto-acao").value, ativa: true });
        S.msg = "Automação criada e ativa.";
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    root.querySelectorAll("[data-auto-del]").forEach((b) => b.onclick = async () => {
      await api("/api/v17/automacoes/apagar", { id: b.dataset.autoDel }).catch(() => {}); loadTab();
    });
    root.querySelectorAll("[data-auto-test]").forEach((b) => b.onclick = async () => {
      try { const r = await api("/api/v17/automacoes/testar", { id: b.dataset.autoTest }); S.msg = "Teste: " + r.resultado; }
      catch (e) { S.msg = e.message; }
      loadTab();
    });
    /* revisão */
    on("v17-review-git", async () => {
      S.msg = "Revisando o diff…"; render();
      try {
        S.review = await api("/api/v17/review", {
          diff: $("v17-review-diff")?.value || "", comIA: !!$("v17-review-ia")?.checked });
        S.msg = "";
      } catch (e) { S.msg = e.message; }
      render();
    });
    /* sessões */
    on("v17-sessao-nova", async () => {
      try {
        const r = await api("/api/v17/sessoes/salvar", { titulo: "Sessão paralela " + new Date().toLocaleTimeString("pt-BR"), mensagens: [] });
        S.msg = "Sessão paralela criada (" + r.sessao.id + "). Ela tem histórico próprio; exporte pra compartilhar.";
      } catch (e) { S.msg = e.message; }
      loadTab();
    });
    root.querySelectorAll("[data-sessao-export]").forEach((b) => b.onclick = () => {
      const a = document.createElement("a");
      a.href = "/api/v17/sessoes/exportar?id=" + encodeURIComponent(b.dataset.sessaoExport);
      a.download = ""; document.body.appendChild(a); a.click(); a.remove();
    });
    root.querySelectorAll("[data-sessao-del]").forEach((b) => b.onclick = async () => {
      await api("/api/v17/sessoes/apagar", { id: b.dataset.sessaoDel }).catch(() => {}); loadTab();
    });
    const imp = $("v17-sessao-import");
    if (imp) imp.onchange = async () => {
      const file = imp.files?.[0]; if (!file) return;
      try {
        const data = JSON.parse(await file.text());
        const r = await api("/api/v17/sessoes/importar", data);
        S.msg = r.aviso;
      } catch (e) { S.msg = "Não consegui importar: " + e.message; }
      loadTab();
    };
  }

  /* ================= Modo Code ================= */
  const C = { open: false, projeto: "", recentes: [], tree: {}, expanded: new Set([""]),
    tabs: [], active: "", msg: "", search: "", hits: null,
    ia: null, diags: null, ac: null, acTimer: null, saving: false };
  const tabAtual = () => C.tabs.find((t) => t.path === C.active);

  function highlight(code, path) {
    let s = esc(code);
    // comentários e strings primeiro (protegidos por marcadores)
    const guard = [];
    const keep = (html) => { guard.push(html); return "\u0001" + (guard.length - 1) + "\u0002"; };
    s = s.replace(/(\/\/[^\n]*|#[^\n]*|\/\*[\s\S]*?\*\/|&lt;!--[\s\S]*?--&gt;)/g,
      (m) => keep(`<span class="tk-com">${m}</span>`));
    s = s.replace(/(&quot;(?:[^&]|&(?!quot;))*?&quot;|'(?:[^'\\\n]|\\.)*'|`(?:[^`\\]|\\.)*`)/g,
      (m) => keep(`<span class="tk-str">${m}</span>`));
    s = s.replace(/\b(func|function|return|if|else|for|while|var|let|const|type|struct|interface|package|import|from|class|def|async|await|new|switch|case|break|continue|go|defer|select|range|try|catch|throw|public|private|static|void|int|string|bool|true|false|null|nil|None|True|False)\b/g,
      '<span class="tk-kw">$1</span>');
    s = s.replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="tk-num">$1</span>');
    s = s.replace(/\b([A-Za-z_][A-Za-z0-9_]*)(?=\s*\()/g, '<span class="tk-fn">$1</span>');
    return s.replace(/\u0001(\d+)\u0002/g, (m, i) => guard[Number(i)] || m) + "\n";
  }

  async function codeLoadProjeto() {
    try {
      const r = await api("/api/v17/projeto");
      C.projeto = r.projeto; C.recentes = arr(r.recentes);
    } catch (e) { C.msg = e.message; }
  }
  async function codeLoadTree(path) {
    try {
      const r = await api("/api/ide/tree?path=" + encodeURIComponent(path || ""));
      C.tree[path || ""] = arr(r.entries);
    } catch (e) { C.msg = e.message; }
  }
  function treeHtml(path, depth) {
    const entries = C.tree[path || ""];
    if (!entries) return `<div class="v17-muted" style="padding:6px">carregando…</div>`;
    return entries.map((e) => {
      if (e.dir) {
        const openDir = C.expanded.has(e.path);
        return `<button class="v17-tree-item" data-dir="${esc(e.path)}">${ic(openDir ? "chevD" : "chevR", "sm")}${ic("folder", "sm")} ${esc(e.name)}</button>
          ${openDir ? `<div class="v17-tree-kids">${treeHtml(e.path, depth + 1)}</div>` : ""}`;
      }
      return `<button class="v17-tree-item ${C.active === e.path ? "on" : ""}" data-file="${esc(e.path)}">${ic("file", "sm")} ${esc(e.name)}</button>`;
    }).join("");
  }
  async function codeOpenFile(path, line) {
    let tab = C.tabs.find((t) => t.path === path);
    if (!tab) {
      try {
        const r = await api("/api/ide/file?path=" + encodeURIComponent(path));
        tab = { path: r.path, content: r.content, saved: r.content, lang: r.lang };
        C.tabs.push(tab);
      } catch (e) { C.msg = e.message; renderCode(); return; }
    }
    C.active = path; C.diags = null; C.ia = null;
    renderCode();
    if (line) {
      const ta = $("v17-codearea");
      if (ta) {
        const lines = ta.value.split("\n");
        let pos = 0;
        for (let i = 0; i < Math.min(line - 1, lines.length); i++) pos += lines[i].length + 1;
        ta.focus(); ta.setSelectionRange(pos, pos);
        ta.scrollTop = Math.max(0, (line - 4) * 20);
        syncEditorScroll();
      }
    }
  }
  async function codeSave() {
    const tab = tabAtual(); if (!tab || C.saving) return;
    C.saving = true;
    try {
      await api("/api/ide/write", { path: tab.path, content: tab.content });
      tab.saved = tab.content;
      C.msg = "Salvo: " + tab.path + " (checkpoint guardado, /undo desfaz).";
      codeDiagnosticos();
    } catch (e) { C.msg = "Não salvou: " + e.message; }
    C.saving = false; renderCode();
  }
  async function codeDiagnosticos() {
    const tab = tabAtual(); if (!tab) return;
    try {
      C.diags = await api("/api/v17/code/diagnosticos", { path: tab.path, content: tab.content });
    } catch (e) { C.diags = { diagnosticos: [], modo: "basico", nota: e.message }; }
    renderCodeIA();
  }
  function renderCode() {
    let root = $("v17-code-root");
    if (!C.open) { root?.remove(); return; }
    if (!root) { root = document.createElement("div"); root.id = "v17-code-root"; document.body.appendChild(root); }
    root.className = "v17-root";
    const tab = tabAtual();
    root.innerHTML = `<div class="v17-panel code" role="dialog" aria-modal="true" aria-label="Modo Code">
      <div class="v17-head"><span class="v17-title">${ic("code")} Modo Code <span class="v17-ver">v1.7 · preto e branco</span></span>
      <span class="v17-muted">Ctrl+S salva · Tab aceita sugestão · selecione e peça pra IA do lado</span>
      <button class="v17-close" id="v17-code-close" title="Fechar">${ic("x")}</button></div>
      <div class="v17-body code"><div class="v17-code-wrap">
        <aside class="v17-code-side">
          <div class="v17-code-sidehead">
            <div class="v17-row"><button class="v17-btn small" id="v17-code-pasta">${ic("folder", "sm")} Escolher pasta…</button>
            <button class="v17-btn ghost small" id="v17-code-refresh" title="Recarregar árvore">${ic("refresh", "sm")}</button></div>
            <div class="v17-proj-path" id="v17-code-projeto">${esc(C.projeto)}</div>
            ${C.recentes.length > 1 ? `<select class="v17-select" id="v17-code-recentes" aria-label="Projetos recentes">
              ${C.recentes.map((x) => `<option value="${esc(x)}" ${x === C.projeto ? "selected" : ""}>${esc(x)}</option>`).join("")}</select>` : ""}
            <div class="v17-row"><input class="v17-input" id="v17-code-caminho" placeholder="caminho da pasta (se o seletor não abrir)" style="flex:1;min-width:0">
            <button class="v17-btn ghost small" id="v17-code-trocar">Trocar</button></div>
            <div class="v17-row"><input class="v17-input" id="v17-code-busca" placeholder="Buscar no projeto…" value="${esc(C.search)}" style="flex:1;min-width:0">
            <button class="v17-btn ghost small" id="v17-code-buscar">${ic("search", "sm")}</button></div>
            <div id="v17-code-hits">${C.hits ? (C.hits.length
              ? C.hits.map((h) => `<button class="v17-search-hit" data-hit="${esc(h.path)}|${h.line}"><b>${esc(h.path)}:${h.line}</b><br>${esc(h.text)}</button>`).join("")
              : `<div class="v17-muted">Nada encontrado pra essa busca.</div>`) : ""}</div>
          </div>
          <nav class="v17-tree" id="v17-code-tree" aria-label="Arquivos do projeto">${treeHtml("", 0)}</nav>
        </aside>
        <section class="v17-code-main">
          <div class="v17-code-tabs">${C.tabs.map((t) =>
            `<button class="v17-code-tab ${t.path === C.active ? "on" : ""}" data-tab="${esc(t.path)}">${esc(t.path.split("/").pop())}${t.content !== t.saved ? " ●" : ""}<span class="x" data-tab-close="${esc(t.path)}" title="Fechar aba">×</span></button>`).join("")}
            ${!C.tabs.length ? `<span class="v17-muted" style="padding:6px">Abra um arquivo na árvore</span>` : ""}</div>
          <div class="v17-code-bar">
            <span class="v17-muted" id="v17-code-path">${tab ? esc(tab.path) : "Nenhum arquivo aberto"}</span>
            <span class="v17-selo ativo" id="v17-code-dirty" ${tab && tab.content !== tab.saved ? "" : "hidden"}>alterado</span>
            <span style="margin-left:auto" class="v17-row">
              <button class="v17-btn ghost small" id="v17-code-diag" ${tab ? "" : "disabled"}>Diagnósticos</button>
              <button class="v17-btn small" id="v17-code-save" ${tab ? "" : "disabled"}>${ic("save", "sm")} Salvar</button>
            </span>
          </div>
          ${C.msg ? `<div class="v17-aviso" style="margin:8px 10px 0">${esc(C.msg)}</div>` : ""}
          <div class="v17-editor" id="v17-editor">
            ${tab ? `<div class="v17-gutter" id="v17-gutter"></div>
            <div class="v17-code-scroll">
              <pre class="v17-highlight" id="v17-highlight" aria-hidden="true"></pre>
              <textarea class="v17-codearea" id="v17-codearea" spellcheck="false" autocomplete="off" autocapitalize="off" aria-label="Editor de código">${esc(tab.content)}</textarea>
              <div id="v17-ac-host"></div>
            </div>` : `<div class="v17-muted" style="padding:22px">Escolha a pasta do projeto e abra um arquivo pra ver e editar o código aqui, com destaque de sintaxe, números de linha, abas e busca no projeto.</div>`}
          </div>
        </section>
        <aside class="v17-code-ia" id="v17-code-ia">${codeIAHtml()}</aside>
      </div></div></div>`;
    bindCode();
    paintEditor();
  }
  function codeIAHtml() {
    const tab = tabAtual();
    let html = `<h3 style="margin:0">IA do lado</h3>
      <p class="v17-muted">Selecione um trecho no editor e peça. Corrigir/melhorar mostra o <b>diff antes</b> e só aplica com a sua aprovação.</p>
      <div class="v17-row">
        <button class="v17-btn ghost small" data-ia="explicar" ${tab ? "" : "disabled"}>Explicar seleção</button>
        <button class="v17-btn ghost small" data-ia="corrigir" ${tab ? "" : "disabled"}>Corrigir</button>
        <button class="v17-btn ghost small" data-ia="melhorar" ${tab ? "" : "disabled"}>Melhorar</button>
      </div>
      <div class="v17-aviso">Autocomplete: sugestões do seu código na hora + próxima edição por IA free quando responde (limite de ritmo declarado). <b>Tab aceita</b>, Esc dispensa.</div>`;
    if (C.ia) {
      html += `<div class="v17-card" style="padding:11px"><b>${esc(C.ia.titulo)}</b>
        ${C.ia.erro ? `<p class="v17-muted">${esc(C.ia.erro)}</p>` : ""}
        ${C.ia.resposta && C.ia.acao === "explicar" ? `<pre class="v17-pre">${esc(C.ia.resposta)}</pre>` : ""}
        ${C.ia.diff ? `<div class="v17-diff">${arr(C.ia.diff).map((d) =>
          `<div class="${d.kind === "add" ? "v17-diff-add" : d.kind === "del" ? "v17-diff-del" : ""}">${esc((d.kind === "add" ? "+ " : d.kind === "del" ? "- " : "  ") + (d.text ?? d.Text ?? ""))}</div>`).join("")}</div>
          <div class="v17-row" style="margin-top:9px">
            <button class="v17-btn small" id="v17-ia-aplicar">${ic("check", "sm")} Aprovar e aplicar</button>
            <button class="v17-btn ghost small" id="v17-ia-recusar">Recusar</button></div>
          <p class="v17-muted">${esc(C.ia.aviso || "")}</p>` : ""}
      </div>`;
    }
    if (C.diags) {
      html += `<div class="v17-card" style="padding:11px"><b>Diagnósticos (${esc(C.diags.modo === "lsp" ? "LSP" : "básico declarado")})</b>
        <p class="v17-muted">${esc(C.diags.nota || "")}</p>
        ${arr(C.diags.diagnosticos).length
          ? arr(C.diags.diagnosticos).map((d) => `<div class="v17-diag" style="margin-top:6px"><b>${esc(tab?.path || "")}:${d.line}${d.col ? ":" + d.col : ""}</b> [${esc(d.severity)}] ${esc(d.message)} <span class="v17-muted">(${esc(d.source)})</span></div>`).join("")
          : `<p class="v17-muted">Nenhum problema encontrado nesta checagem.</p>`}
      </div>`;
    }
    return html;
  }
  function renderCodeIA() {
    const host = $("v17-code-ia");
    if (host) { host.innerHTML = codeIAHtml(); bindCodeIA(); }
  }
  function paintEditor() {
    const tab = tabAtual(), ta = $("v17-codearea");
    if (!tab || !ta) return;
    const hl = $("v17-highlight"), gut = $("v17-gutter");
    if (hl) hl.innerHTML = highlight(ta.value, tab.path);
    if (gut) {
      const n = ta.value.split("\n").length;
      gut.innerHTML = Array.from({ length: n }, (_, i) => i + 1).join("<br>");
    }
    syncEditorScroll();
  }
  function syncEditorScroll() {
    const ta = $("v17-codearea"); if (!ta) return;
    const hl = $("v17-highlight"), gut = $("v17-gutter");
    if (hl) { hl.scrollTop = ta.scrollTop; hl.scrollLeft = ta.scrollLeft; }
    if (gut) gut.scrollTop = ta.scrollTop;
  }
  function fecharAC() { C.ac = null; const h = $("v17-ac-host"); if (h) h.innerHTML = ""; }
  function mostrarAC(sugestoes, iaTexto, prefixo) {
    const host = $("v17-ac-host"), ta = $("v17-codearea");
    if (!host || !ta) return;
    const itens = [];
    if (iaTexto) itens.push({ label: iaTexto.split("\n")[0].slice(0, 60), insert: iaTexto, detail: "IA free · Tab aceita", ia: true });
    for (const s of arr(sugestoes)) itens.push({ label: s.label, insert: s.insert || s.label, detail: s.detail || s.kind || "" });
    if (!itens.length) { fecharAC(); return; }
    C.ac = { itens, sel: 0, prefixo };
    // posição aproximada do cursor
    const antes = ta.value.slice(0, ta.selectionStart);
    const linhas = antes.split("\n");
    const top = 12 + linhas.length * 20 - ta.scrollTop;
    const left = 12 + Math.min(linhas[linhas.length - 1].length, 60) * 7.8 - ta.scrollLeft;
    host.innerHTML = `<div class="v17-ac" style="top:${Math.max(8, top)}px;left:${Math.max(8, left)}px" role="listbox">
      ${itens.map((it, i) => `<button class="v17-ac-item ${i === 0 ? "on" : ""}" data-ac="${i}">${esc(it.label)}<small>${esc(it.detail)}</small></button>`).join("")}</div>`;
    host.querySelectorAll("[data-ac]").forEach((b) => b.onmousedown = (e) => {
      e.preventDefault(); aceitarAC(Number(b.dataset.ac));
    });
  }
  function aceitarAC(idx) {
    const ta = $("v17-codearea"), tab = tabAtual();
    if (!ta || !tab || !C.ac) return;
    const item = C.ac.itens[idx ?? C.ac.sel];
    if (!item) return;
    const pos = ta.selectionStart;
    const inicio = item.ia ? pos : pos - (C.ac.prefixo || "").length;
    ta.value = ta.value.slice(0, inicio) + item.insert + ta.value.slice(pos);
    const novoPos = inicio + item.insert.length;
    ta.setSelectionRange(novoPos, novoPos);
    tab.content = ta.value;
    fecharAC(); paintEditor(); ta.focus();
  }
  async function pedirAutocomplete(comIA) {
    const ta = $("v17-codearea"), tab = tabAtual();
    if (!ta || !tab) return;
    try {
      const r = await api("/api/v17/code/autocomplete", {
        path: tab.path, content: ta.value, cursor: ta.selectionStart, comIA: !!comIA });
      if (document.activeElement === ta) mostrarAC(r.sugestoes, r.iaTexto, r.prefixo);
    } catch { fecharAC(); }
  }
  async function codeIA(acao) {
    const ta = $("v17-codearea"), tab = tabAtual();
    if (!ta || !tab) return;
    const trecho = ta.value.slice(ta.selectionStart, ta.selectionEnd);
    if (!trecho.trim()) {
      C.ia = { acao, titulo: "Selecione um trecho primeiro", erro: "Marque o código no editor e clique de novo." };
      renderCodeIA(); return;
    }
    C.ia = { acao, titulo: "IA pensando… (" + acao + ")" };
    renderCodeIA();
    try {
      const r = await api("/api/v17/code/ia", { acao, path: tab.path, trecho,
        contexto: ta.value.slice(Math.max(0, ta.selectionStart - 800), ta.selectionEnd + 800) });
      C.ia = { acao, titulo: acao === "explicar" ? "Explicação da seleção" : "Proposta: " + acao,
        resposta: r.resposta, diff: r.diff, proposto: r.proposto, aviso: r.aviso,
        trecho, inicio: ta.selectionStart, fim: ta.selectionEnd };
    } catch (e) {
      C.ia = { acao, titulo: "IA não respondeu", erro: e.message };
    }
    renderCodeIA();
  }
  function bindCodeIA() {
    const host = $("v17-code-ia"); if (!host) return;
    host.querySelectorAll("[data-ia]").forEach((b) => b.onclick = () => codeIA(b.dataset.ia));
    const aplicar = $("v17-ia-aplicar");
    if (aplicar) aplicar.onclick = async () => {
      const tab = tabAtual(); if (!tab || !C.ia?.proposto) return;
      // aplica no editor e salva com checkpoint (aprovação = este clique)
      tab.content = tab.content.slice(0, C.ia.inicio) + C.ia.proposto + tab.content.slice(C.ia.fim);
      C.ia = null;
      renderCode();
      await codeSave();
    };
    const recusar = $("v17-ia-recusar");
    if (recusar) recusar.onclick = () => { C.ia = null; renderCodeIA(); };
  }
  function bindCode() {
    const root = $("v17-code-root"); if (!root) return;
    $("v17-code-close").onclick = () => { C.open = false; renderCode(); };
    root.querySelectorAll("[data-dir]").forEach((b) => b.onclick = async () => {
      const p = b.dataset.dir;
      if (C.expanded.has(p)) C.expanded.delete(p);
      else { C.expanded.add(p); if (!C.tree[p]) await codeLoadTree(p); }
      renderCode();
    });
    root.querySelectorAll("[data-file]").forEach((b) => b.onclick = () => codeOpenFile(b.dataset.file));
    root.querySelectorAll("[data-tab]").forEach((b) => b.onclick = (e) => {
      if (e.target.dataset.tabClose) return;
      C.active = b.dataset.tab; renderCode();
    });
    root.querySelectorAll("[data-tab-close]").forEach((b) => b.onclick = (e) => {
      e.stopPropagation();
      const p = b.dataset.tabClose;
      C.tabs = C.tabs.filter((t) => t.path !== p);
      if (C.active === p) C.active = C.tabs[C.tabs.length - 1]?.path || "";
      renderCode();
    });
    root.querySelectorAll("[data-hit]").forEach((b) => b.onclick = () => {
      const [p, line] = b.dataset.hit.split("|");
      codeOpenFile(p, Number(line));
    });
    const trocarPasta = async (caminho) => {
      try {
        const r = await api("/api/v17/projeto/escolher", { caminho });
        C.msg = r.aviso; C.tabs = []; C.active = ""; C.tree = {}; C.expanded = new Set([""]);
        await codeLoadProjeto(); await codeLoadTree("");
      } catch (e) { C.msg = e.message; }
      renderCode();
    };
    $("v17-code-pasta").onclick = async () => {
      C.msg = "Abrindo o seletor de pasta do sistema…"; renderCode();
      try {
        const r = await api("/api/v17/projeto/seletor", {});
        if (r.ok) {
          C.msg = "Projeto trocado pra " + r.projeto + " (chat, memória, Fábrica e subagentes já usam a pasta nova).";
          C.tabs = []; C.active = ""; C.tree = {}; C.expanded = new Set([""]);
          await codeLoadProjeto(); await codeLoadTree("");
        } else C.msg = r.motivo;
      } catch (e) { C.msg = e.message; }
      renderCode();
    };
    $("v17-code-trocar").onclick = () => trocarPasta($("v17-code-caminho").value);
    const rec = $("v17-code-recentes");
    if (rec) rec.onchange = () => trocarPasta(rec.value);
    $("v17-code-refresh").onclick = async () => { C.tree = {}; await codeLoadTree(""); renderCode(); };
    const buscar = async () => {
      C.search = $("v17-code-busca").value.trim();
      if (!C.search) { C.hits = null; renderCode(); return; }
      try {
        const r = await api("/api/ide/search?q=" + encodeURIComponent(C.search));
        C.hits = arr(r.results);
      } catch (e) { C.msg = e.message; C.hits = []; }
      renderCode();
    };
    $("v17-code-buscar").onclick = buscar;
    $("v17-code-busca").onkeydown = (e) => { if (e.key === "Enter") buscar(); };
    const save = $("v17-code-save"); if (save) save.onclick = codeSave;
    const diag = $("v17-code-diag"); if (diag) diag.onclick = codeDiagnosticos;
    const ta = $("v17-codearea");
    if (ta) {
      ta.addEventListener("input", () => {
        const tab = tabAtual(); if (tab) tab.content = ta.value;
        const dirty = $("v17-code-dirty");
        if (dirty && tab) dirty.hidden = tab.content === tab.saved;
        paintEditor();
        clearTimeout(C.acTimer);
        C.acTimer = setTimeout(() => pedirAutocomplete(false), 250);
      });
      ta.addEventListener("scroll", syncEditorScroll);
      ta.addEventListener("keydown", (e) => {
        if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "s") { e.preventDefault(); codeSave(); return; }
        if (e.key === "Tab" && C.ac) { e.preventDefault(); aceitarAC(); return; }
        if (e.key === "Escape" && C.ac) { e.preventDefault(); fecharAC(); return; }
        if (C.ac && (e.key === "ArrowDown" || e.key === "ArrowUp")) {
          e.preventDefault();
          C.ac.sel = (C.ac.sel + (e.key === "ArrowDown" ? 1 : -1) + C.ac.itens.length) % C.ac.itens.length;
          document.querySelectorAll(".v17-ac-item").forEach((el, i) => el.classList.toggle("on", i === C.ac.sel));
          return;
        }
        if (e.key === "Tab") {
          e.preventDefault();
          const pos = ta.selectionStart;
          ta.value = ta.value.slice(0, pos) + "  " + ta.value.slice(ta.selectionEnd);
          ta.setSelectionRange(pos + 2, pos + 2);
          const tab = tabAtual(); if (tab) tab.content = ta.value;
          paintEditor();
          pedirAutocomplete(true); // Tab sem sugestão aberta pede a próxima edição da IA
        }
      });
      ta.addEventListener("blur", () => setTimeout(fecharAC, 180));
    }
    bindCodeIA();
  }
  async function openCode(path) {
    C.open = true;
    renderCode();
    await codeLoadProjeto();
    if (!C.tree[""]) await codeLoadTree("");
    renderCode();
    if (path) codeOpenFile(path);
  }

  /* ================= integrações (composer, Fábrica, sidebar) ================= */
  function injectComposerBtn() {
    const bar = document.querySelector(".composer-bar");
    if (!bar || $("v17-melhorar-btn")) return;
    const btn = document.createElement("button");
    btn.id = "v17-melhorar-btn";
    btn.className = "chip icon v17-melhorar-btn";
    btn.title = "Melhorar prompt (/melhorar): ideia simples vira prompt completo";
    btn.innerHTML = ic("sparkles");
    btn.onclick = () => melhorar($("input")?.value || "", "chat", null);
    const mic = $("mic-btn");
    if (mic) bar.insertBefore(btn, mic); else bar.appendChild(btn);
  }
  function injectFabricaBtn() {
    const tema = $("v15-tema");
    if (!tema || $("v17-fabrica-melhorar")) return;
    const btn = document.createElement("button");
    btn.id = "v17-fabrica-melhorar";
    btn.type = "button";
    btn.className = "v15-btn ghost";
    btn.innerHTML = ic("sparkles", "sm") + " Melhorar ideia";
    btn.title = "Melhorar prompt da ideia do Short (antes/depois, você aprova)";
    btn.onclick = () => melhorar(tema.value || "", "fabrica", (texto) => {
      tema.value = texto;
      tema.dispatchEvent(new Event("input", { bubbles: true }));
      tema.focus();
    });
    tema.insertAdjacentElement("afterend", btn);
  }
  function injectSidebar() {
    const nav = $("sidebar");
    if (!nav || $("side-v17-code")) return;
    const mk = (id, label, icon, fn) => {
      const b = document.createElement("button");
      b.id = id; b.className = "side-btn v17-nav";
      b.innerHTML = ic(icon, "sm") + `<span>${label}</span>`;
      b.onclick = fn;
      return b;
    };
    const anchor = $("side-v16-game") || nav.querySelector(".side-btn:last-of-type");
    const code = mk("side-v17-code", "Modo Code", "code", () => openCode());
    const sub = mk("side-v17-subagentes", "Subagentes", "bot", () => open("subagentes"));
    if (anchor && anchor.parentNode) {
      anchor.insertAdjacentElement("afterend", sub);
      anchor.insertAdjacentElement("afterend", code);
    } else { nav.appendChild(code); nav.appendChild(sub); }
  }
  const observer = new MutationObserver(() => { injectComposerBtn(); injectFabricaBtn(); injectSidebar(); });
  observer.observe(document.body, { childList: true, subtree: true });
  injectComposerBtn(); injectFabricaBtn(); injectSidebar();
  document.addEventListener("keydown", (e) => {
    if (e.key !== "Escape") return;
    if (M.open) { M.open = false; renderMelhorar(); }
    else if (C.open) { C.open = false; renderCode(); }
    else if (S.open) close();
  });

  window.fcV17 = { open, close, melhorar, openCode,
    closeCode: () => { C.open = false; renderCode(); } };
})();
