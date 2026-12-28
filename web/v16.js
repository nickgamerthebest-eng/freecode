"use strict";
/* FreeCode v1.6 — Memória, Pesquisa, Seguro, Agente 24h e Game.
   PRETO E BRANCO (regra do Nick: só Empresa e a árvore do celular
   são coloridos). Overlay próprio no padrão v13/v14/v15: IIFE,
   esc(), api() com X-FC-Session, sidebar injetada, window.fcV16.
   Contrato: /api/v16/*. Se o backend ainda não estiver neste build
   (404), a tela avisa "atualize o FreeCode" e não quebra. */
(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const arr = (v) => (Array.isArray(v) ? v : []);
  const IC = {
    database: '<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>',
    search: '<circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    gamepad: '<line x1="6" x2="10" y1="12" y2="12"/><line x1="8" x2="8" y1="10" y2="14"/><line x1="15" x2="15.01" y1="13" y2="13"/><line x1="18" x2="18.01" y1="11" y2="11"/><path d="M17.32 5H6.68a4 4 0 0 0-3.978 3.59c-.006.052-.01.101-.017.152C2.604 9.416 2 14.456 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.414-1.414A2 2 0 0 1 9.828 16h4.344a2 2 0 0 1 1.414.586L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.545-.604-6.584-.685-7.258-.007-.05-.011-.1-.017-.151A4 4 0 0 0 17.32 5z"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    pencil: '<path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497Z"/><path d="m15 5 4 4"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    play: '<polygon points="6 3 20 12 6 21 6 3"/>',
    pause: '<rect x="14" y="4" width="4" height="16" rx="1"/><rect x="6" y="4" width="4" height="16" rx="1"/>',
    ban: '<circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/>',
    copy: '<rect x="8" y="8" width="14" height="14" rx="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/>',
    alert: '<path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M10 9H8"/><path d="M16 13H8"/><path d="M16 17H8"/>',
    wifi: '<path d="M12 20h.01"/><path d="M2 8.82a15 15 0 0 1 4.17-2.65"/><path d="M10.66 5c4.01-.36 8.14.9 11.34 3.76"/><path d="M16.85 11.25a10 10 0 0 1 2.22 1.68"/><path d="M5 13a10 10 0 0 1 5.24-2.76"/><path d="M8.5 16.5a5 5 0 0 1 7 0"/>',
    terminal: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m6 9 4 3-4 3M12 15h6"/>',
    sparkles: '<path d="M12 3l1.9 5.6L19.5 10l-5.6 1.9L12 17.5l-1.9-5.6L4.5 10l5.6-1.4Z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8Z"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  };
  const ic = (n, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n] || IC.sparkles}</svg>`;

  const TABS = [
    ["memoria", "Memória", "database"],
    ["pesquisa", "Pesquisa", "search"],
    ["seguro", "Seguro", "shield"],
    ["agente24", "Agente 24h", "bot"],
    ["game", "Game", "gamepad"],
  ];
  const TIPOS = {
    decisao: "Decisão", erro: "Erro", preferencia: "Preferência",
    arquivo: "Arquivo", tentativa: "Tentativa", nota: "Nota",
  };
  const S = {
    open: false, tab: "memoria", msg: null, poll: null, lastFocus: null, busy: "",
    saude: null, saudeErro: "",
    mem: {
      q: "", escopo: "tudo", tipo: "todos", notas: null, editId: null,
      form: { titulo: "", corpo: "", tipo: "nota", tags: "", escopo: "geral" },
      confirmarApagar: null, importTexto: "",
    },
    pesq: { pergunta: "", profundidade: "normal", jobs: null, sel: null, detalhe: null },
    seg: { comando: "", nome: "", conteudo: "", rede: false, timeoutSeg: 30, resultado: null, historico: null },
    ag: { titulo: "", missao: "", missoes: null, daemon: null, relId: null, relatorio: null },
    game: { caminho: "", jobs: null, sel: null, detalhe: null, prompt: "", arquivo: null, arrastando: false },
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };
  const headers = (json) => ({
    ...(json ? { "Content-Type": "application/json" } : {}),
    ...(session() ? { "X-FC-Session": session() } : {}),
  });

  function erroHttp(status, data) {
    const doServidor = data && (data.erro || data.error);
    const e = new Error(status === 404
      ? "Este recurso da v1.6 ainda não está neste build (404). Atualize o FreeCode e tente de novo."
      : (doServidor || `O servidor respondeu ${status}. Tente de novo.`));
    e.status = status; e.data = data; return e;
  }
  async function api(path, body) {
    let res;
    try {
      res = await fetch(path, {
        method: body === undefined ? "GET" : "POST",
        headers: headers(true),
        body: body === undefined ? undefined : JSON.stringify(body),
      });
    } catch { const e = new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?"); e.status = 0; throw e; }
    const text = await res.text().catch(() => "");
    let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    if (!res.ok) throw erroHttp(res.status, data);
    return data ?? {};
  }
  async function apiForm(path, formData) {
    let res;
    try { res = await fetch(path, { method: "POST", headers: headers(false), body: formData }); }
    catch { const e = new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?"); e.status = 0; throw e; }
    const text = await res.text().catch(() => "");
    let data = null; try { data = text ? JSON.parse(text) : null; } catch { data = text; }
    if (!res.ok) throw erroHttp(res.status, data);
    return data ?? {};
  }

  /* ---------- utilidades de exibição ---------- */
  const norm = (s) => String(s ?? "").toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").trim();
  const TERMINAIS = ["pronto", "concluido", "concluida", "terminado", "finalizado", "erro", "falhou", "cancelado", "cancelada"];
  const ativo = (status) => !!status && !TERMINAIS.includes(norm(status));
  const pausado = (status) => norm(status).startsWith("pausad");
  function fmtData(v) {
    if (!v) return "";
    const d = new Date(v);
    return Number.isNaN(d.getTime()) ? String(v) : d.toLocaleString("pt-BR", { day: "2-digit", month: "2-digit", hour: "2-digit", minute: "2-digit" });
  }
  const safeUrl = (u) => (/^https?:\/\//i.test(String(u || "")) ? String(u) : "");
  function textoDe(v) {
    if (v === null || v === undefined) return "";
    if (typeof v === "string") return v;
    if (typeof v === "number" || typeof v === "boolean") return String(v);
    try { return JSON.stringify(v, null, 2); } catch { return String(v); }
  }
  function inlineMd(linha) {
    const links = [];
    let s = esc(linha).replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, (m, txt, url) => {
      links.push(`<a href="${url}" target="_blank" rel="noopener">${txt}</a>`);
      return "\u0001" + (links.length - 1) + "\u0002";
    });
    s = s.replace(/\*\*([^*]+)\*\*/g, "<b>$1</b>")
      .replace(/`([^`]+)`/g, "<code>$1</code>")
      .replace(/(https?:\/\/[^\s<]+)/g, '<a href="$1" target="_blank" rel="noopener">$1</a>');
    return s.replace(/\u0001(\d+)\u0002/g, (m, i) => links[Number(i)] || m);
  }
  /* Markdown simples e seguro: escapa tudo antes, só http/https vira link. */
  function md(texto) {
    const linhas = String(texto ?? "").split(/\r?\n/);
    let html = "", emCodigo = false, codigo = [], emLista = false;
    const fechaLista = () => { if (emLista) { html += "</ul>"; emLista = false; } };
    for (const linha of linhas) {
      if (/^```/.test(linha.trim())) {
        if (emCodigo) { html += `<pre class="v16-pre">${esc(codigo.join("\n"))}</pre>`; codigo = []; emCodigo = false; }
        else { fechaLista(); emCodigo = true; }
        continue;
      }
      if (emCodigo) { codigo.push(linha); continue; }
      const h = linha.match(/^(#{1,4})\s+(.*)$/);
      const li = linha.match(/^\s*(?:[-*]|\d+[.)])\s+(.*)$/);
      if (h) { fechaLista(); const n = Math.min(h[1].length + 2, 5); html += `<h${n} class="v16-mdh">${inlineMd(h[2])}</h${n}>`; }
      else if (li) { if (!emLista) { html += '<ul class="v16-mdlist">'; emLista = true; } html += `<li>${inlineMd(li[1])}</li>`; }
      else if (/^\s*(---+|\*\*\*+)\s*$/.test(linha)) { fechaLista(); html += '<hr class="v16-hr">'; }
      else if (/^\s*>\s?/.test(linha)) { fechaLista(); html += `<blockquote class="v16-quote">${inlineMd(linha.replace(/^\s*>\s?/, ""))}</blockquote>`; }
      else if (!linha.trim()) fechaLista();
      else { fechaLista(); html += `<p>${inlineMd(linha)}</p>`; }
    }
    if (emCodigo) html += `<pre class="v16-pre">${esc(codigo.join("\n"))}</pre>`;
    fechaLista();
    return html || '<p class="v16-muted">Sem texto.</p>';
  }
  const barra = (pct) => {
    const n = Math.max(0, Math.min(100, Number(pct) || 0));
    return `<div class="v16-barra" role="progressbar" aria-valuenow="${Math.round(n)}" aria-valuemin="0" aria-valuemax="100"><i style="width:${n}%"></i></div>`;
  };
  const selo = (status) => `<span class="v16-selo ${ativo(status) ? "ativo" : ""} ${norm(status) === "erro" || norm(status) === "falhou" ? "erro" : ""}">${esc(status || "—")}</span>`;
  const aviso = (texto, forte) => `<div class="v16-aviso ${forte ? "forte" : ""}">${ic("alert", "sm")}<div>${texto}</div></div>`;

  /* ---------- carregamentos ---------- */
  async function loadSaude() {
    try { S.saude = await api("/api/v16/saude"); S.saudeErro = ""; }
    catch (e) { S.saude = null; S.saudeErro = e.message; }
    render();
  }
  async function loadMemoria() {
    try {
      const q = new URLSearchParams({ q: S.mem.q.trim(), escopo: S.mem.escopo });
      const data = await api("/api/v16/memoria?" + q.toString());
      S.mem.notas = arr(Array.isArray(data) ? data : data.notas);
    } catch (e) { S.msg = { ok: false, text: e.message }; if (!S.mem.notas) S.mem.notas = []; }
    render();
  }
  async function loadPesquisa() {
    try {
      const data = await api("/api/v16/pesquisa/jobs");
      S.pesq.jobs = arr(Array.isArray(data) ? data : data.jobs);
      if (S.pesq.sel) {
        const d = await api("/api/v16/pesquisa/job?id=" + encodeURIComponent(S.pesq.sel));
        S.pesq.detalhe = d.job || d;
      }
    } catch (e) { S.msg = { ok: false, text: e.message }; if (!S.pesq.jobs) S.pesq.jobs = []; }
    render(); schedulePoll();
  }
  async function loadSeguro() {
    try {
      const data = await api("/api/v16/seguro/historico");
      S.seg.historico = arr(Array.isArray(data) ? data : data.itens);
    } catch (e) { S.msg = { ok: false, text: e.message }; if (!S.seg.historico) S.seg.historico = []; }
    render();
  }
  async function loadAgente() {
    try {
      const data = await api("/api/v16/agente24");
      S.ag.missoes = arr(Array.isArray(data) ? data : data.missoes);
      S.ag.daemon = (data && data.daemon) || null;
    } catch (e) { S.msg = { ok: false, text: e.message }; if (!S.ag.missoes) S.ag.missoes = []; }
    render(); schedulePoll();
  }
  async function loadGame() {
    try {
      const data = await api("/api/v16/game/jobs");
      S.game.jobs = arr(Array.isArray(data) ? data : data.jobs);
      if (S.game.sel) {
        const d = await api("/api/v16/game/job?id=" + encodeURIComponent(S.game.sel));
        S.game.detalhe = d.job || d;
      }
    } catch (e) { S.msg = { ok: false, text: e.message }; if (!S.game.jobs) S.game.jobs = []; }
    render(); schedulePoll();
  }
  function loadTab() {
    if (S.tab === "memoria") loadMemoria();
    else if (S.tab === "pesquisa") loadPesquisa();
    else if (S.tab === "seguro") loadSeguro();
    else if (S.tab === "agente24") loadAgente();
    else if (S.tab === "game") loadGame();
  }
  /* Poll só com o overlay aberto, na aba certa e com job ativo. */
  function schedulePoll() {
    clearTimeout(S.poll);
    if (!S.open) return;
    let temAtivo = false, fn = null;
    if (S.tab === "pesquisa") { temAtivo = arr(S.pesq.jobs).some((j) => ativo(j.status)); fn = loadPesquisa; }
    else if (S.tab === "agente24") { temAtivo = arr(S.ag.missoes).some((m) => ativo(m.status) && !pausado(m.status)); fn = loadAgente; }
    else if (S.tab === "game") { temAtivo = arr(S.game.jobs).some((j) => ativo(j.status)); fn = loadGame; }
    if (temAtivo && fn) S.poll = setTimeout(() => { if (S.open) fn(); }, 2500);
  }

  /* ---------- Memória ---------- */
  function secMemoria() {
    const m = S.mem;
    const notas = arr(m.notas).filter((n) => m.tipo === "todos" || n.tipo === m.tipo);
    const lista = !m.notas ? '<p class="v16-loading">Lendo suas notas…</p>'
      : !notas.length ? '<p class="v16-muted">Nenhuma nota aqui ainda. Guarde a primeira decisão, erro ou preferência no formulário abaixo — a IA consulta isso depois em vez de repetir o mesmo erro.</p>'
      : `<div class="v16-grid">${notas.map((n, i) => `
        <article class="v16-card-item" style="animation-delay:${Math.min(i, 8) * 40}ms">
          <div class="v16-card-top"><b>${esc(n.titulo || "Sem título")}</b>${selo(TIPOS[n.tipo] || n.tipo || "nota")}</div>
          <p class="v16-corpo">${esc(n.corpo || "")}</p>
          ${arr(n.tags).length ? `<div class="v16-tags">${arr(n.tags).map((t) => `<span>${esc(t)}</span>`).join("")}</div>` : ""}
          <p class="v16-muted">${esc(n.escopo === "projeto" ? "deste projeto" : "geral")}${n.fonte ? " · " + esc(n.fonte) : ""}${n.criadoEm ? " · " + esc(fmtData(n.criadoEm)) : ""}</p>
          ${m.confirmarApagar === n.id
            ? `<div class="v16-row"><span class="v16-muted">Apagar esta nota de vez?</span>
                 <button type="button" class="v16-btn perigo" data-act="mem-apagar-confirmar" data-id="${esc(n.id)}" data-escopo="${esc(n.escopo || "geral")}">${ic("trash", "sm")} Apagar</button>
                 <button type="button" class="v16-btn" data-act="mem-apagar-cancelar">Cancelar</button></div>`
            : `<div class="v16-row">
                 <button type="button" class="v16-mini" data-act="mem-editar" data-id="${esc(n.id)}">${ic("pencil", "sm")} Editar</button>
                 <button type="button" class="v16-mini" data-act="mem-apagar" data-id="${esc(n.id)}">${ic("trash", "sm")} Apagar</button>
               </div>`}
        </article>`).join("")}</div>`;
    return `
      <p class="v16-sub">A memória de longo prazo do FreeCode: decisões, erros, preferências e tentativas que a IA consulta antes de trabalhar — pra não repetir erro nem esquecer o que você já decidiu.</p>
      ${aviso("<b>Nunca guarde chave, senha ou token aqui.</b> O FreeCode bloqueia segredo na memória, mas o lugar de chave continua sendo só Configurações → API Keys.")}
      <div class="v16-panel">
        <div class="v16-row">
          <label class="v16-grow">Buscar nas notas
            <input type="text" id="v16-mem-q" data-bind="mem.q" placeholder="Ex.: erro do build, cor do botão…" value="${esc(m.q)}"></label>
          <label>Onde
            <select id="v16-mem-escopo" data-bind="mem.escopo" data-reload="memoria">
              <option value="tudo" ${m.escopo === "tudo" ? "selected" : ""}>Tudo</option>
              <option value="projeto" ${m.escopo === "projeto" ? "selected" : ""}>Deste projeto</option>
              <option value="geral" ${m.escopo === "geral" ? "selected" : ""}>Geral</option>
            </select></label>
          <label>Tipo
            <select id="v16-mem-tipo" data-bind="mem.tipo" data-rerender="1">
              <option value="todos" ${m.tipo === "todos" ? "selected" : ""}>Todos</option>
              ${Object.entries(TIPOS).map(([v, nome]) => `<option value="${v}" ${m.tipo === v ? "selected" : ""}>${nome}</option>`).join("")}
            </select></label>
          <button type="button" class="v16-btn primary" data-act="mem-buscar">${ic("search", "sm")} Buscar</button>
        </div>
      </div>
      ${lista}
      <div class="v16-panel">
        <h3>${m.editId ? "Editar nota" : "Nova nota"}</h3>
        <label class="v16-label">Título
          <input type="text" id="v16-mem-titulo" data-bind="mem.form.titulo" placeholder="Ex.: Não usar a biblioteca X" value="${esc(m.form.titulo)}"></label>
        <label class="v16-label">Nota
          <textarea id="v16-mem-corpo" data-bind="mem.form.corpo" rows="4" placeholder="O que a IA precisa lembrar? Sem chave, sem senha.">${esc(m.form.corpo)}</textarea></label>
        <div class="v16-row">
          <label>Tipo
            <select id="v16-mem-form-tipo" data-bind="mem.form.tipo">
              ${Object.entries(TIPOS).map(([v, nome]) => `<option value="${v}" ${m.form.tipo === v ? "selected" : ""}>${nome}</option>`).join("")}
            </select></label>
          <label>Onde vale
            <select id="v16-mem-form-escopo" data-bind="mem.form.escopo">
              <option value="geral" ${m.form.escopo === "geral" ? "selected" : ""}>Geral (todos os projetos)</option>
              <option value="projeto" ${m.form.escopo === "projeto" ? "selected" : ""}>Só deste projeto</option>
            </select></label>
          <label class="v16-grow">Etiquetas (separadas por vírgula)
            <input type="text" id="v16-mem-tags" data-bind="mem.form.tags" placeholder="build, roblox, visual" value="${esc(m.form.tags)}"></label>
        </div>
        <div class="v16-row" style="margin-top:14px">
          <button type="button" class="v16-btn primary" data-act="mem-salvar" ${S.busy ? "disabled" : ""}>${ic(m.editId ? "check" : "plus", "sm")} ${m.editId ? "Salvar alterações" : "Guardar nota"}</button>
          ${m.editId ? '<button type="button" class="v16-btn" data-act="mem-cancelar-edicao">Cancelar edição</button>' : ""}
        </div>
      </div>
      <div class="v16-panel">
        <h3>Levar a memória com você</h3>
        <p class="v16-muted">Exporte tudo num arquivo JSON (backup ou pra outro PC) e importe de volta quando quiser.</p>
        <div class="v16-row" style="margin-top:10px">
          <button type="button" class="v16-btn" data-act="mem-exportar">${ic("download", "sm")} Exportar JSON</button>
          <label class="v16-file">${ic("upload", "sm")} Importar arquivo JSON
            <input type="file" id="v16-mem-import-file" accept=".json,application/json"></label>
        </div>
        <label class="v16-label">Ou cole o JSON exportado aqui
          <textarea id="v16-mem-import" data-bind="mem.importTexto" rows="3" placeholder='{"notas":[…]}'>${esc(m.importTexto)}</textarea></label>
        <div class="v16-row" style="margin-top:10px">
          <button type="button" class="v16-btn" data-act="mem-importar" ${S.busy ? "disabled" : ""}>${ic("upload", "sm")} Importar texto colado</button>
        </div>
      </div>`;
  }

  /* ---------- Pesquisa ---------- */
  function secPesquisa() {
    const p = S.pesq;
    const niveis = [
      ["rapido", "Rápido", "resposta curta, poucas fontes"],
      ["normal", "Normal", "equilíbrio de fontes e detalhe"],
      ["profundo", "Profundo", "mais fontes, relatório longo"],
    ];
    const jobs = arr(p.jobs);
    const lista = !p.jobs ? '<p class="v16-loading">Olhando suas pesquisas…</p>'
      : !jobs.length ? '<p class="v16-muted">Nenhuma pesquisa ainda. Faça a primeira pergunta acima.</p>'
      : jobs.map((j) => `
        <article class="v16-job ${p.sel === j.id ? "sel" : ""}">
          <div class="v16-job-main">
            <div class="v16-card-top"><b>${esc(j.pergunta || "Pesquisa")}</b>${selo(j.status)}</div>
            ${ativo(j.status) ? barra(j.progresso) : ""}
            <p class="v16-muted">${esc(j.profundidade || "")}${j.etapa ? " · " + esc(j.etapa) : ""}${j.criadoEm ? " · " + esc(fmtData(j.criadoEm)) : ""}</p>
            <div class="v16-row">
              <button type="button" class="v16-mini" data-act="pesq-ver" data-id="${esc(j.id)}">${ic("file", "sm")} Ver relatório</button>
              ${ativo(j.status) ? `<button type="button" class="v16-mini" data-act="pesq-cancelar" data-id="${esc(j.id)}">${ic("ban", "sm")} Cancelar</button>` : ""}
            </div>
          </div>
        </article>`).join("");
    let detalhe = "";
    if (p.sel && p.detalhe) {
      const j = p.detalhe;
      const fontes = arr(j.fontes);
      detalhe = `<div class="v16-panel">
        <div class="v16-card-top"><h3>${esc(j.pergunta || "Relatório")}</h3>${selo(j.status)}</div>
        ${ativo(j.status) ? barra(j.progresso) + `<p class="v16-muted">${esc(j.etapa || "Pesquisando…")} — esta tela atualiza sozinha.</p>` : ""}
        ${j.erro ? `<div class="v16-erro">${esc(j.erro)}</div>` : ""}
        ${arr(j.pesquisadores).length ? `<p class="v16-muted"><b>Pesquisadores em paralelo (2.0):</b> ${arr(j.pesquisadores).map((x) => esc(x.nome) + " (" + esc(x.status) + ", " + (x.fontes || 0) + " fontes)").join(" · ")}</p>` : ""}
        ${arr(j.divergencias).length ? `<div class="v16-aviso"><div><b>Fontes que discordam:</b><ul>${arr(j.divergencias).map((d) => `<li>${md(d)}</li>`).join("")}</ul></div></div>` : ""}
        ${j.relatorio ? `<div class="v16-md">${md(j.relatorio)}</div>` : ativo(j.status) ? "" : '<p class="v16-muted">Sem relatório ainda.</p>'}
        ${fontes.length ? `<h4 class="v16-mdh">Fontes</h4><ul class="v16-fontes">${fontes.map((f) => {
          const url = safeUrl(f && f.url);
          const titulo = esc((f && f.titulo) || url || "Fonte");
          return `<li>${url ? `<a href="${esc(url)}" target="_blank" rel="noopener">${titulo}</a>` : titulo}${url ? `<span class="v16-muted"> — ${esc(url)}</span>` : ""}</li>`;
        }).join("")}</ul>`
        : (j.relatorio ? aviso("<b>Esta pesquisa voltou sem fontes.</b> Trate o relatório como rascunho da IA e confira os fatos importantes antes de usar — sem fonte, não dá pra verificar.") : "")}
      </div>`;
    }
    return `
      <p class="v16-sub">Pesquisa profunda 2.0: subagentes pesquisadores em paralelo buscam e leem mais fontes, comparam as que discordam e montam o relatório com citações clicáveis.</p>
      <div class="v16-panel" style="margin-top:0">
        <label class="v16-label" style="margin-top:0">Sua pergunta
          <textarea id="v16-pesq-pergunta" data-bind="pesq.pergunta" rows="3" placeholder="Ex.: qual a melhor forma grátis de publicar um jogo Roblox em 2026?">${esc(p.pergunta)}</textarea></label>
        <div class="v16-row" role="group" aria-label="Profundidade da pesquisa" style="margin-top:12px">
          ${niveis.map(([v, nome, desc]) => `<button type="button" class="v16-chip ${p.profundidade === v ? "on" : ""}" data-act="pesq-profundidade" data-id="${v}" title="${esc(desc)}">${nome}</button>`).join("")}
          <span class="v16-muted">${esc((niveis.find((n) => n[0] === p.profundidade) || niveis[1])[2])}</span>
        </div>
        <div class="v16-row" style="margin-top:14px">
          <button type="button" class="v16-btn primary big" data-act="pesq-iniciar" ${S.busy ? "disabled" : ""}>${ic("search", "sm")} Pesquisar</button>
          <button type="button" class="v16-btn" data-act="pesq-recarregar">${ic("refresh", "sm")} Atualizar</button>
        </div>
        <p class="v16-honest">Profundo demora mais e gasta mais do limite free. Se a busca não achar fontes boas, o relatório avisa — ele não inventa link.</p>
      </div>
      ${detalhe}
      <h3 class="v16-secao">Suas pesquisas</h3>
      ${lista}`;
  }

  /* ---------- Seguro ---------- */
  function secSeguro() {
    const s = S.seg;
    const r = s.resultado;
    const tentativas = r ? arr(r.tentativas) : [];
    const resultado = !r ? "" : `<div class="v16-panel">
        <div class="v16-card-top"><h3>Resultado</h3>${selo(Number(r.codigoSaida) === 0 ? "terminou bem" : "código " + esc(r.codigoSaida ?? "?"))}</div>
        <p class="v16-muted">Tempo: ${esc(r.tempoMs ?? "?")} ms · Rede: ${r.redeLigada ? "ligada nesta rodada" : "desligada"}</p>
        ${r.relatorio ? `<div class="v16-md">${md(textoDe(r.relatorio))}</div>` : ""}
        ${tentativas.length ? `<h4 class="v16-mdh">O que ele tentou</h4><ul class="v16-mdlist">${tentativas.map((t) => `<li>${esc(typeof t === "string" ? t : textoDe(t))}</li>`).join("")}</ul>` : ""}
        ${r.saida ? `<h4 class="v16-mdh">Saída</h4><pre class="v16-pre">${esc(r.saida)}</pre>` : ""}
        ${r.erro ? `<h4 class="v16-mdh">Erro</h4><pre class="v16-pre">${esc(r.erro)}</pre>` : ""}
        ${!r.saida && !r.erro ? '<p class="v16-muted">O comando não imprimiu nada.</p>' : ""}
      </div>`;
    const historico = !s.historico ? '<p class="v16-loading">Olhando o histórico…</p>'
      : !s.historico.length ? '<p class="v16-muted">Nada rodado no Seguro ainda.</p>'
      : s.historico.map((h) => {
          const item = h && typeof h === "object" ? h : { comando: String(h ?? "") };
          const res = item.resultado && typeof item.resultado === "object" ? item.resultado : item;
          return `<article class="v16-job"><div class="v16-job-main">
            <div class="v16-card-top"><code class="v16-cmd">${esc(item.comando || item.titulo || "comando")}</code>${res.codigoSaida !== undefined ? selo("código " + res.codigoSaida) : ""}</div>
            <p class="v16-muted">${item.criadoEm ? esc(fmtData(item.criadoEm)) + " · " : ""}${res.tempoMs !== undefined ? esc(res.tempoMs) + " ms · " : ""}rede ${res.redeLigada ? "ligada" : "desligada"}</p>
            ${res.relatorio ? `<p class="v16-muted">${esc(textoDe(res.relatorio))}</p>` : ""}
          </div></article>`;
        }).join("");
    return `
      <p class="v16-sub">Rode um comando ou código numa pasta isolada, com tempo limite e rede desligada por padrão — pra testar algo sem bagunçar seu projeto.</p>
      ${aviso("<b>Isolamento por pasta/processo, não é máquina virtual</b> — não rode o que você não rodaria de jeito nenhum. Código malicioso de verdade pode tentar sair da pasta; na dúvida, não rode.", true)}
      <div class="v16-panel">
        <label class="v16-label" style="margin-top:0">Comando
          <input type="text" id="v16-seg-comando" data-bind="seg.comando" class="v16-mono" placeholder="Ex.: node teste.js" value="${esc(s.comando)}" autocomplete="off"></label>
        <div class="v16-row" style="margin-top:12px">
          <label class="v16-grow">Arquivo de código (opcional) — nome
            <input type="text" id="v16-seg-nome" data-bind="seg.nome" class="v16-mono" placeholder="teste.js" value="${esc(s.nome)}" autocomplete="off"></label>
          <label>Tempo limite (segundos)
            <input type="number" id="v16-seg-timeout" data-bind="seg.timeoutSeg" min="1" max="600" value="${esc(s.timeoutSeg)}"></label>
        </div>
        <label class="v16-label">Conteúdo do arquivo (opcional)
          <textarea id="v16-seg-conteudo" data-bind="seg.conteudo" rows="6" class="v16-mono" placeholder="Cole o código aqui. Ele é criado só dentro da pasta isolada.">${esc(s.conteudo)}</textarea></label>
        <label class="v16-check" style="margin-top:12px">
          <input type="checkbox" id="v16-seg-rede" data-bind="seg.rede" data-rerender="1" ${s.rede ? "checked" : ""}>
          ${ic("wifi", "sm")} Permitir internet nesta rodada
        </label>
        ${s.rede ? aviso("<b>Rede LIGADA:</b> o código vai poder baixar coisas e mandar dados pra fora do PC. Só ligue se você confia no código e ele realmente precisa de internet. Desligue de novo depois.", true) : ""}
        <div class="v16-row" style="margin-top:14px">
          <button type="button" class="v16-btn primary big" data-act="seg-rodar" ${S.busy ? "disabled" : ""}>${ic("shield", "sm")} ${S.busy === "seguro" ? "Rodando isolado…" : "Rodar no Seguro"}</button>
          <button type="button" class="v16-btn" data-act="seg-recarregar">${ic("refresh", "sm")} Atualizar histórico</button>
        </div>
      </div>
      ${resultado}
      <h3 class="v16-secao">Histórico</h3>
      ${historico}`;
  }

  /* ---------- Agente 24h ---------- */
  function diffHtml(diff) {
    if (!diff) return "";
    const linhas = String(diff).split(/\r?\n/).map((l) => {
      const cls = l.startsWith("+") && !l.startsWith("+++") ? "mais"
        : l.startsWith("-") && !l.startsWith("---") ? "menos" : "";
      return `<span class="v16-diff-linha ${cls}">${esc(l) || " "}</span>`;
    }).join("");
    return `<h4 class="v16-mdh">O que mudou (diff)</h4><pre class="v16-pre v16-diff">${linhas}</pre>`;
  }
  function secAgente() {
    const a = S.ag;
    const daemon = !a.missoes && !a.daemon ? "conferindo o daemon…"
      : a.daemon && a.daemon.rodando ? "daemon rodando — as missões continuam com o app fechado"
      : "daemon parado — as missões só andam com o FreeCode aberto";
    const lista = !a.missoes ? '<p class="v16-loading">Olhando a fila…</p>'
      : !a.missoes.length ? '<p class="v16-muted">Nenhuma missão ainda. Deixe a primeira acima e vá viver — ela trabalha em segundo plano.</p>'
      : a.missoes.map((m) => `
        <article class="v16-job ${a.relId === m.id ? "sel" : ""}">
          <div class="v16-job-main">
            <div class="v16-card-top"><b>${esc(m.titulo || "Missão")}</b>${selo(m.status)}</div>
            <p class="v16-corpo">${esc(m.missao || "")}</p>
            <p class="v16-muted">${m.criadoEm ? esc(fmtData(m.criadoEm)) : ""}</p>
            ${m.resultado ? `<p class="v16-muted">${esc(textoDe(m.resultado))}</p>` : ""}
            ${m.erro ? `<div class="v16-erro">${esc(textoDe(m.erro))}</div>` : ""}
            <div class="v16-row">
              ${ativo(m.status) && !pausado(m.status) ? `<button type="button" class="v16-mini" data-act="ag-pausar" data-id="${esc(m.id)}">${ic("pause", "sm")} Pausar</button>` : ""}
              ${pausado(m.status) ? `<button type="button" class="v16-mini" data-act="ag-retomar" data-id="${esc(m.id)}">${ic("play", "sm")} Retomar</button>` : ""}
              ${ativo(m.status) ? `<button type="button" class="v16-mini" data-act="ag-cancelar" data-id="${esc(m.id)}">${ic("ban", "sm")} Cancelar</button>` : ""}
              <button type="button" class="v16-mini" data-act="ag-relatorio" data-id="${esc(m.id)}">${ic("file", "sm")} Relatório e diff</button>
            </div>
          </div>
        </article>`).join("");
    const rel = a.relId && a.relatorio ? `<div class="v16-panel">
        <h3>Relatório da missão</h3>
        ${a.relatorio.relatorio ? `<div class="v16-md">${md(textoDe(a.relatorio.relatorio))}</div>` : '<p class="v16-muted">Sem relatório ainda — a missão talvez não tenha terminado.</p>'}
        ${diffHtml(a.relatorio.diff)}
      </div>` : "";
    return `
      <p class="v16-sub">Deixe uma missão e o agente trabalha nela em segundo plano, na fila, mesmo com o app fechado (pelo daemon). <span class="v16-selo ${a.daemon && a.daemon.rodando ? "ativo" : ""}">${ic("clock", "sm")} ${esc(daemon)}</span></p>
      ${aviso("<b>Aprovações nunca são puladas:</b> quando a missão precisar escrever ou rodar algo, ela espera você na caixa <b>Precisa de você</b>. E o limite dos modelos free pode pausar a missão até liberar — ela retoma sozinha, sem perder o que já fez.")}
      <div class="v16-panel">
        <label class="v16-label" style="margin-top:0">Título da missão
          <input type="text" id="v16-ag-titulo" data-bind="ag.titulo" placeholder="Ex.: Arrumar os erros do site" value="${esc(a.titulo)}"></label>
        <label class="v16-label">Missão (o que fazer, com detalhes)
          <textarea id="v16-ag-missao" data-bind="ag.missao" rows="4" placeholder="Ex.: Rode os testes do projeto, corrija o que falhar e me deixe um relatório do que mudou.">${esc(a.missao)}</textarea></label>
        <div class="v16-row" style="margin-top:14px">
          <button type="button" class="v16-btn primary big" data-act="ag-criar" ${S.busy ? "disabled" : ""}>${ic("bot", "sm")} Deixar missão na fila</button>
          <button type="button" class="v16-btn" data-act="ag-recarregar">${ic("refresh", "sm")} Atualizar fila</button>
        </div>
      </div>
      ${rel}
      <h3 class="v16-secao">Fila de missões</h3>
      ${lista}`;
  }

  /* ---------- Game ---------- */
  function secGame() {
    const g = S.game;
    const jobs = arr(g.jobs);
    const lista = !g.jobs ? '<p class="v16-loading">Olhando seus testes de jogo…</p>'
      : !jobs.length ? '<p class="v16-muted">Nenhum jogo testado ainda. Solte o arquivo do seu jogo acima.</p>'
      : jobs.map((j) => `
        <article class="v16-job ${g.sel === j.id ? "sel" : ""}">
          <div class="v16-job-main">
            <div class="v16-card-top"><b>${esc(j.nome || "Jogo")}</b>${selo(j.status)}</div>
            ${ativo(j.status) ? barra(j.progresso) : ""}
            <p class="v16-muted">${esc(j.formato || "")}${j.etapa ? " · " + esc(j.etapa) : ""}${j.criadoEm ? " · " + esc(fmtData(j.criadoEm)) : ""}</p>
            <div class="v16-row">
              <button type="button" class="v16-mini" data-act="game-ver" data-id="${esc(j.id)}">${ic("file", "sm")} Ver relatório</button>
            </div>
          </div>
        </article>`).join("");
    let detalhe = "";
    if (g.sel && g.detalhe) {
      const j = g.detalhe;
      const r = j.relatorio && typeof j.relatorio === "object" ? j.relatorio : null;
      const erros = r ? arr(r.erros) : [];
      detalhe = `<div class="v16-panel">
        <div class="v16-card-top"><h3>${esc(j.nome || "Relatório do jogo")}</h3>${selo(j.status)}</div>
        ${ativo(j.status) ? barra(j.progresso) + `<p class="v16-muted">${esc(j.etapa || "Testando…")} — esta tela atualiza sozinha.</p>` : ""}
        ${j.erro ? `<div class="v16-erro">${esc(textoDe(j.erro))}</div>` : ""}
        ${r ? `
          ${r.veredito ? `<div class="v16-veredito">${esc(r.veredito)}</div>` : ""}
          ${r.resumo ? `<div class="v16-md">${md(textoDe(r.resumo))}</div>` : ""}
          <p class="v16-muted">${r.engineDetectada ? "Engine detectada: <b>" + esc(r.engineDetectada) + "</b> · " : ""}Testado jogando de verdade: <b>${r.testadoJogando ? "sim" : "não"}</b></p>
          ${r.testadoJogando ? "" : aviso("<b>Não foi testado jogando:</b> a análise leu os arquivos e o código, mas ninguém abriu o jogo e jogou. Erro que só aparece jogando pode ter passado.")}
          ${arr(r.oQueFoiTestado).length ? `<h4 class="v16-mdh">O que foi testado</h4><ul class="v16-mdlist">${arr(r.oQueFoiTestado).map((t) => `<li>${esc(textoDe(t))}</li>`).join("")}</ul>` : ""}
          ${arr(r.oQueNaoFoiTestado).length ? `<h4 class="v16-mdh">O que NÃO foi testado</h4><ul class="v16-mdlist">${arr(r.oQueNaoFoiTestado).map((t) => `<li>${esc(textoDe(t))}</li>`).join("")}</ul>` : ""}
          ${erros.length ? `<h4 class="v16-mdh">Erros encontrados (${erros.length})</h4>
            <div class="v16-erros">${erros.map((e) => {
              const item = e && typeof e === "object" ? e : { mensagem: String(e ?? "") };
              const onde = [item.arquivo, item.linha].filter((v) => v !== undefined && v !== null && v !== "").join(":");
              return `<article class="v16-erro-item">
                <div class="v16-card-top">${onde ? `<code class="v16-cmd">${esc(onde)}</code>` : "<b>Erro</b>"}${item.severidade ? selo(item.severidade) : ""}</div>
                <p>${esc(item.mensagem || "")}</p>
                ${item.sugestao ? `<p class="v16-muted">Sugestão: ${esc(item.sugestao)}</p>` : ""}
              </article>`;
            }).join("")}</div>`
          : '<p class="v16-muted">Nenhum erro encontrado na análise.</p>'}
          <div class="v16-row" style="margin-top:14px">
            <button type="button" class="v16-btn primary" data-act="game-corrigir" data-id="${esc(j.id)}" ${S.busy ? "disabled" : ""}>${ic("sparkles", "sm")} Corrigir com IA</button>
          </div>
          ${g.prompt ? `
            <label class="v16-label">Prompt de correção (nada foi aplicado sozinho — você revisa e manda quando quiser)
              <textarea id="v16-game-prompt" rows="6" readonly>${esc(g.prompt)}</textarea></label>
            <div class="v16-row" style="margin-top:10px">
              <button type="button" class="v16-btn" data-act="game-copiar-prompt">${ic("copy", "sm")} Copiar prompt</button>
              <button type="button" class="v16-btn primary" data-act="game-preencher-chat">${ic("send", "sm")} Preencher o chat (sem enviar)</button>
            </div>` : ""}
        ` : ativo(j.status) ? "" : '<p class="v16-muted">Sem relatório ainda.</p>'}
      </div>`;
    }
    return `
      <p class="v16-sub">Teste seu jogo antes de publicar: solte o arquivo e o FreeCode analisa o código e a estrutura, listando erros com arquivo e linha.</p>
      <div class="v16-panel" style="margin-top:0">
        <div id="v16-game-drop" class="v16-drop ${g.arrastando ? "over" : ""}">
          ${ic("gamepad")}
          <b>Arraste o jogo pra cá</b>
          <span class="v16-muted">Qualquer formato: .rbxl/.rbxlx do Roblox, .zip, .html, .exe, .apk…</span>
          <label class="v16-file">${ic("upload", "sm")} Escolher arquivo
            <input type="file" id="v16-game-file"></label>
          ${g.arquivo ? `<span class="v16-selo ativo">${esc(g.arquivo.name)} · ${Math.max(1, Math.round(g.arquivo.size / 1024))} KB</span>` : ""}
        </div>
        <div class="v16-row" style="margin-top:14px">
          <button type="button" class="v16-btn primary big" data-act="game-testar-arquivo" ${S.busy || !g.arquivo ? "disabled" : ""}>${ic("play", "sm")} Testar arquivo escolhido</button>
        </div>
        <label class="v16-label">Ou caminho no seu PC (arquivo ou pasta do jogo)
          <input type="text" id="v16-game-caminho" data-bind="game.caminho" class="v16-mono" placeholder="Ex.: C:\\Jogos\\meu-jogo ou /home/voce/jogo" value="${esc(g.caminho)}" autocomplete="off"></label>
        <div class="v16-row" style="margin-top:10px">
          <button type="button" class="v16-btn" data-act="game-testar-caminho" ${S.busy ? "disabled" : ""}>${ic("play", "sm")} Testar caminho</button>
          <button type="button" class="v16-btn" data-act="game-recarregar">${ic("refresh", "sm")} Atualizar</button>
        </div>
        <p class="v16-honest">O relatório diz com honestidade o que foi e o que não foi testado — inclusive quando o jogo não foi aberto e jogado de verdade.</p>
      </div>
      ${detalhe}
      <h3 class="v16-secao">Testes anteriores</h3>
      ${lista}`;
  }

  const SECOES = { memoria: secMemoria, pesquisa: secPesquisa, seguro: secSeguro, agente24: secAgente, game: secGame };

  /* ---------- render ---------- */
  function setPath(path, value) {
    const partes = path.split(".");
    let alvo = S;
    for (let i = 0; i < partes.length - 1; i++) alvo = alvo[partes[i]];
    alvo[partes[partes.length - 1]] = value;
  }
  function render(resetScroll) {
    if (!S.open) return;
    let root = $("v16-root");
    if (!root) { root = document.createElement("div"); root.id = "v16-root"; document.body.appendChild(root); }
    /* preserva foco, seleção e rolagem entre renders (poll não rouba o teclado) */
    const ae = document.activeElement;
    const foco = ae && root.contains(ae) && ae.id
      ? { id: ae.id, ini: ae.selectionStart, fim: ae.selectionEnd } : null;
    const corpoAntigo = root.querySelector(".v16-body");
    const scroll = !resetScroll && corpoAntigo ? corpoAntigo.scrollTop : 0;
    const titulo = (TABS.find((t) => t[0] === S.tab) || TABS[0])[1];
    root.innerHTML = `<div class="v16-back" role="dialog" aria-modal="true" aria-label="FreeCode v1.6 — ${esc(titulo)}">
      <div class="v16-card">
        <div class="v16-head">
          <div class="v16-title">${ic((TABS.find((t) => t[0] === S.tab) || TABS[0])[2])} ${esc(titulo)}
            <span class="v16-ver">v1.6${S.saude && S.saude.versao ? " · " + esc(S.saude.versao) : ""} · preto e branco</span></div>
          <button type="button" class="v16-close" data-act="close" title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
        </div>
        <nav class="v16-tabs" aria-label="Novidades da v1.6">
          ${TABS.map(([id, nome, icon]) => `<button type="button" class="v16-tab ${S.tab === id ? "on" : ""}" data-tab="${id}">${ic(icon)}${nome}</button>`).join("")}
        </nav>
        <div class="v16-body">
          ${S.saudeErro ? `<div class="v16-msg">${esc(S.saudeErro)}</div>` : ""}
          ${S.msg ? `<div class="v16-msg ${S.msg.ok ? "ok" : ""}">${esc(S.msg.text)}</div>` : ""}
          ${(SECOES[S.tab] || secMemoria)()}
        </div>
      </div>
    </div>`;
    const corpo = root.querySelector(".v16-body");
    if (corpo && scroll) corpo.scrollTop = scroll;
    root.querySelectorAll("[data-tab]").forEach((b) => b.addEventListener("click", () => {
      if (S.tab === b.dataset.tab) return;
      S.tab = b.dataset.tab; S.msg = null; clearTimeout(S.poll);
      render(true); loadTab();
    }));
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => act(b.dataset.act, b)));
    root.querySelectorAll("[data-bind]").forEach((el) => {
      const ev = el.tagName === "SELECT" || el.type === "checkbox" ? "change" : "input";
      el.addEventListener(ev, () => {
        setPath(el.dataset.bind, el.type === "checkbox" ? el.checked
          : el.type === "number" ? Number(el.value) : el.value);
        if (el.dataset.reload) loadTab();
        else if (el.dataset.rerender) render();
      });
      if (el.id === "v16-mem-q") el.addEventListener("keydown", (e) => { if (e.key === "Enter") loadMemoria(); });
    });
    const importFile = $("v16-mem-import-file");
    if (importFile) importFile.addEventListener("change", async () => {
      const f = importFile.files && importFile.files[0];
      if (!f) return;
      try { await importarMemoria(await f.text()); }
      catch (e) { S.msg = { ok: false, text: "Não consegui ler o arquivo: " + e.message }; render(); }
    });
    const gameFile = $("v16-game-file");
    if (gameFile) gameFile.addEventListener("change", () => {
      S.game.arquivo = (gameFile.files && gameFile.files[0]) || null;
      render();
    });
    const drop = $("v16-game-drop");
    if (drop) {
      drop.addEventListener("dragover", (e) => { e.preventDefault(); if (!S.game.arrastando) { S.game.arrastando = true; drop.classList.add("over"); } });
      drop.addEventListener("dragleave", () => { S.game.arrastando = false; drop.classList.remove("over"); });
      drop.addEventListener("drop", (e) => {
        e.preventDefault(); S.game.arrastando = false;
        const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
        if (f) S.game.arquivo = f;
        render();
      });
    }
    if (foco) {
      const el = $(foco.id);
      if (el) {
        el.focus();
        try { if (foco.ini !== null && el.setSelectionRange) el.setSelectionRange(foco.ini, foco.fim); } catch { /* select/number */ }
      }
    }
  }

  /* ---------- ações ---------- */
  async function importarMemoria(json) {
    if (!String(json || "").trim()) { S.msg = { ok: false, text: "Cole ou escolha o JSON exportado antes de importar." }; return render(); }
    S.busy = "memoria"; render();
    try {
      const r = await api("/api/v16/memoria/importar", { json: String(json) });
      S.msg = { ok: true, text: `Importadas ${Number(r.importadas) || 0} nota(s).` };
      S.mem.importTexto = "";
    } catch (e) { S.msg = { ok: false, text: e.message }; }
    S.busy = ""; render(); loadMemoria();
  }
  async function exportarMemoria() {
    try {
      const res = await fetch("/api/v16/memoria/exportar", { headers: headers(false) });
      if (!res.ok) {
        const text = await res.text().catch(() => "");
        let data = null; try { data = JSON.parse(text); } catch { /* texto puro */ }
        throw erroHttp(res.status, data);
      }
      const blob = await res.blob();
      const url = URL.createObjectURL(blob);
      const a = document.createElement("a");
      a.href = url; a.download = "freecode-memoria.json";
      document.body.appendChild(a); a.click(); a.remove();
      setTimeout(() => URL.revokeObjectURL(url), 4000);
      S.msg = { ok: true, text: "Memória exportada em freecode-memoria.json." };
    } catch (e) { S.msg = { ok: false, text: e.message }; }
    render();
  }
  function limparFormMemoria() {
    S.mem.editId = null;
    S.mem.form = { titulo: "", corpo: "", tipo: "nota", tags: "", escopo: "geral" };
  }

  async function act(action, btn) {
    const id = btn && btn.dataset ? btn.dataset.id : "";
    try {
      if (action === "close") return close();
      /* memória */
      if (action === "mem-buscar") return loadMemoria();
      if (action === "mem-salvar") {
        const f = S.mem.form;
        if (!f.titulo.trim() && !f.corpo.trim()) { S.msg = { ok: false, text: "Escreva pelo menos o título ou a nota." }; return render(); }
        const corpo = {
          titulo: f.titulo.trim(), corpo: f.corpo.trim(), tipo: f.tipo,
          tags: f.tags.split(",").map((t) => t.trim()).filter(Boolean), escopo: f.escopo,
        };
        S.busy = "memoria"; render();
        if (S.mem.editId) await api("/api/v16/memoria/editar", { id: S.mem.editId, ...corpo });
        else await api("/api/v16/memoria", corpo);
        S.msg = { ok: true, text: S.mem.editId ? "Nota atualizada." : "Nota guardada na memória." };
        limparFormMemoria(); S.busy = ""; render(); return loadMemoria();
      }
      if (action === "mem-editar") {
        const n = arr(S.mem.notas).find((x) => String(x.id) === String(id));
        if (n) {
          S.mem.editId = n.id;
          S.mem.form = {
            titulo: n.titulo || "", corpo: n.corpo || "", tipo: TIPOS[n.tipo] ? n.tipo : "nota",
            tags: arr(n.tags).join(", "), escopo: n.escopo === "projeto" ? "projeto" : "geral",
          };
          S.msg = null; render();
          const el = $("v16-mem-titulo"); if (el) { el.focus(); el.scrollIntoView({ block: "center" }); }
        }
        return;
      }
      if (action === "mem-cancelar-edicao") { limparFormMemoria(); return render(); }
      if (action === "mem-apagar") { S.mem.confirmarApagar = arr(S.mem.notas).find((x) => String(x.id) === String(id))?.id ?? id; return render(); }
      if (action === "mem-apagar-cancelar") { S.mem.confirmarApagar = null; return render(); }
      if (action === "mem-apagar-confirmar") {
        const nota = arr(S.mem.notas).find((x) => String(x.id) === String(id));
        await api("/api/v16/memoria/apagar", { id: nota ? nota.id : id, escopo: btn.dataset.escopo || "geral" });
        S.mem.confirmarApagar = null;
        if (String(S.mem.editId) === String(id)) limparFormMemoria();
        S.msg = { ok: true, text: "Nota apagada." };
        render(); return loadMemoria();
      }
      if (action === "mem-exportar") return exportarMemoria();
      if (action === "mem-importar") return importarMemoria(S.mem.importTexto);
      /* pesquisa */
      if (action === "pesq-profundidade") { S.pesq.profundidade = id; return render(); }
      if (action === "pesq-recarregar") return loadPesquisa();
      if (action === "pesq-iniciar") {
        if (!S.pesq.pergunta.trim()) { S.msg = { ok: false, text: "Escreva a pergunta da pesquisa." }; return render(); }
        S.busy = "pesquisa"; render();
        const r = await api("/api/v16/pesquisa", { pergunta: S.pesq.pergunta.trim(), profundidade: S.pesq.profundidade });
        if (r.id !== undefined && r.id !== null) S.pesq.sel = r.id;
        S.pesq.detalhe = null;
        S.msg = { ok: true, text: "Pesquisa na fila — o progresso aparece aqui sozinho." };
        S.busy = ""; render(); return loadPesquisa();
      }
      if (action === "pesq-ver") { S.pesq.sel = arr(S.pesq.jobs).find((j) => String(j.id) === String(id))?.id ?? id; S.pesq.detalhe = null; render(); return loadPesquisa(); }
      if (action === "pesq-cancelar") {
        const job = arr(S.pesq.jobs).find((j) => String(j.id) === String(id));
        await api("/api/v16/pesquisa/cancelar", { id: job ? job.id : id });
        S.msg = { ok: true, text: "Pesquisa cancelada." };
        render(); return loadPesquisa();
      }
      /* seguro */
      if (action === "seg-recarregar") return loadSeguro();
      if (action === "seg-rodar") {
        const s = S.seg;
        if (!s.comando.trim()) { S.msg = { ok: false, text: "Escreva o comando pra rodar no Seguro." }; return render(); }
        const timeoutSeg = Math.max(1, Math.min(600, Number(s.timeoutSeg) || 30));
        const arquivos = (s.nome.trim() || s.conteudo.trim())
          ? [{ nome: s.nome.trim() || "codigo.txt", conteudo: s.conteudo }] : [];
        S.busy = "seguro"; S.msg = null; render();
        const r = await api("/api/v16/seguro/rodar", {
          comando: s.comando.trim(), arquivos, rede: !!s.rede, timeoutSeg,
        });
        S.seg.resultado = r.resultado || r;
        S.busy = ""; render(); return loadSeguro();
      }
      /* agente 24h */
      if (action === "ag-recarregar") return loadAgente();
      if (action === "ag-criar") {
        if (!S.ag.titulo.trim() || !S.ag.missao.trim()) { S.msg = { ok: false, text: "Dê um título e descreva a missão." }; return render(); }
        S.busy = "agente"; render();
        await api("/api/v16/agente24", { titulo: S.ag.titulo.trim(), missao: S.ag.missao.trim() });
        S.ag.titulo = ""; S.ag.missao = "";
        S.msg = { ok: true, text: "Missão na fila. Aprovações vão esperar você na caixa Precisa de você." };
        S.busy = ""; render(); return loadAgente();
      }
      if (action === "ag-pausar" || action === "ag-retomar" || action === "ag-cancelar") {
        const missao = arr(S.ag.missoes).find((m) => String(m.id) === String(id));
        const rota = action.replace("ag-", "");
        await api("/api/v16/agente24/" + rota, { id: missao ? missao.id : id });
        S.msg = { ok: true, text: rota === "pausar" ? "Missão pausada." : rota === "retomar" ? "Missão retomada." : "Missão cancelada." };
        render(); return loadAgente();
      }
      if (action === "ag-relatorio") {
        const missao = arr(S.ag.missoes).find((m) => String(m.id) === String(id));
        S.ag.relId = missao ? missao.id : id; S.ag.relatorio = null; render();
        const r = await api("/api/v16/agente24/relatorio?id=" + encodeURIComponent(S.ag.relId));
        S.ag.relatorio = { relatorio: r.relatorio ?? r.texto ?? "", diff: r.diff ?? "" };
        return render();
      }
      /* game */
      if (action === "game-recarregar") return loadGame();
      if (action === "game-testar-arquivo") {
        if (!S.game.arquivo) { S.msg = { ok: false, text: "Escolha ou arraste o arquivo do jogo antes." }; return render(); }
        S.busy = "game"; render();
        const fd = new FormData();
        fd.append("arquivo", S.game.arquivo, S.game.arquivo.name);
        const r = await apiForm("/api/v16/game/testar", fd);
        if (r.id !== undefined && r.id !== null) S.game.sel = r.id;
        S.game.detalhe = null; S.game.prompt = "";
        S.msg = { ok: true, text: "Jogo na fila de teste — o progresso aparece aqui sozinho." };
        S.busy = ""; render(); return loadGame();
      }
      if (action === "game-testar-caminho") {
        if (!S.game.caminho.trim()) { S.msg = { ok: false, text: "Cole o caminho do arquivo ou da pasta do jogo." }; return render(); }
        S.busy = "game"; render();
        const r = await api("/api/v16/game/testar", { caminho: S.game.caminho.trim() });
        if (r.id !== undefined && r.id !== null) S.game.sel = r.id;
        S.game.detalhe = null; S.game.prompt = "";
        S.msg = { ok: true, text: "Jogo na fila de teste — o progresso aparece aqui sozinho." };
        S.busy = ""; render(); return loadGame();
      }
      if (action === "game-ver") {
        S.game.sel = arr(S.game.jobs).find((j) => String(j.id) === String(id))?.id ?? id;
        S.game.detalhe = null; S.game.prompt = "";
        render(); return loadGame();
      }
      if (action === "game-corrigir") {
        const job = arr(S.game.jobs).find((j) => String(j.id) === String(id))
          || (S.game.detalhe && String(S.game.detalhe.id) === String(id) ? S.game.detalhe : null);
        S.busy = "game"; render();
        const r = await api("/api/v16/game/corrigir", { id: job ? job.id : id });
        S.game.prompt = textoDe(r.prompt || "");
        S.msg = S.game.prompt
          ? { ok: true, text: "Prompt pronto. Nada foi aplicado — copie ou preencha o chat e revise antes de enviar." }
          : { ok: false, text: "O servidor não devolveu o prompt de correção." };
        S.busy = ""; return render();
      }
      if (action === "game-copiar-prompt") {
        const ta = $("v16-game-prompt");
        let copiou = false;
        try { await navigator.clipboard.writeText(S.game.prompt); copiou = true; } catch { /* tenta o caminho antigo */ }
        if (!copiou && ta) {
          ta.focus(); ta.select();
          try { copiou = document.execCommand("copy"); } catch { copiou = false; }
        }
        S.msg = copiou
          ? { ok: true, text: "Prompt copiado." }
          : { ok: false, text: "Não consegui copiar sozinho — selecione o texto do prompt e copie na mão." };
        return render();
      }
      if (action === "game-preencher-chat") {
        const input = $("input");
        if (!input) { S.msg = { ok: false, text: "Não achei a caixa do chat. Copie o prompt e cole lá." }; return render(); }
        input.value = S.game.prompt;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        close();
        input.focus();
        return;
      }
    } catch (e) {
      S.busy = "";
      S.msg = { ok: false, text: e.message || "Algo deu errado. Tente de novo." };
      render();
      schedulePoll();
    }
  }

  /* ---------- abrir/fechar + sidebar ---------- */
  function open(tab, opts) {
    if (!$("v16-root")) { const r = document.createElement("div"); r.id = "v16-root"; document.body.appendChild(r); }
    if (tab && SECOES[tab]) S.tab = tab;
    if (typeof opts === "string" && opts.trim()) {
      if (S.tab === "game") S.game.caminho = opts.trim();
      else if (S.tab === "pesquisa") S.pesq.pergunta = opts.trim();
    } else if (opts && typeof opts === "object") {
      if (opts.caminho) S.game.caminho = String(opts.caminho);
      if (opts.pergunta) S.pesq.pergunta = String(opts.pergunta);
    }
    if (!S.open) S.lastFocus = document.activeElement;
    S.open = true;
    render(true);
    if (!S.saude || S.saudeErro) loadSaude();
    loadTab();
  }
  function close() {
    S.open = false; clearTimeout(S.poll);
    const root = $("v16-root"); if (root) root.innerHTML = "";
    if (S.lastFocus && S.lastFocus.focus) S.lastFocus.focus();
  }
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && S.open) close(); });

  function paintSidebar() {
    if ($("v16-nav")) return true;
    const anchor = $("v15-nav") || $("v14-nav") || $("v13-nav") || $("v12-nav") || $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v16-nav"; nav.setAttribute("aria-label", "FreeCode v1.6");
    for (const [id, nome, icon] of TABS) {
      const btn = document.createElement("button");
      btn.type = "button"; btn.id = "side-v16-" + id; btn.className = "side-btn v16-nav";
      btn.title = nome + " (v1.6, preto e branco)";
      btn.innerHTML = `${ic(icon)}<span>${esc(nome)}</span>`;
      btn.onclick = () => (S.open && S.tab === id ? close() : open(id));
      nav.appendChild(btn);
    }
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    const hero = $("hero");
    if (hero && !$("hero-v16-btn")) {
      const hb = document.createElement("button");
      hb.type = "button"; hb.id = "hero-v16-btn"; hb.className = "v16-hero-btn";
      hb.innerHTML = `${ic("sparkles", "sm")} Novidades v1.6: Memória · Pesquisa · Seguro · Agente 24h · Game`;
      hb.onclick = () => open("memoria");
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
  window.fcV16 = { open, close, refresh: loadTab };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
