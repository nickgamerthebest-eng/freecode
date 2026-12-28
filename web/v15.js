"use strict";
/* FreeCode v1.5 "Fábrica de Shorts" — PRETO E BRANCO (pedido do Nick:
   "queria a fabrica de shorts no freecode e preto e branco").
   Overlay próprio (padrão v13/v14), sidebar + hero + /fabrica.
   Seções: Criar (5 modos + skills importadas, tema, fila/variações),
   Meus Shorts (progresso, prévia, pacote manual, compilar), Skills
   (importar pasta/zip, ativar/desativar, testar), YouTube (conectar
   OAuth oficial/publicar/agendar ou pacote manual), Painel Minhas
   coisas (canais/Discord/GitHub/Vê Aí, fonte/hora, honesto).
   Contrato: /api/fabrica/*. O Modo Vídeo antigo (/video, editar
   existente) continua acessível pelo botão no topo da Fábrica. */
(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const arr = (v) => (Array.isArray(v) ? v : []);
  const IC = {
    clapper: '<path d="M20.2 6 3 11l-.9-2.4c-.3-1.1.3-2.2 1.3-2.5l13.5-4c1.1-.3 2.2.3 2.5 1.3Z"/><path d="m6.2 5.3 3.1 3.9"/><path d="m12.4 3.4 3.1 4"/><path d="M3 11h18v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>',
    ghost: '<path d="M12 2a8 8 0 0 0-8 8v12l3-3 2.5 2.5L12 19l2.5 2.5L17 19l3 3V10a8 8 0 0 0-8-8Z"/><circle cx="9" cy="10" r="1"/><circle cx="15" cy="10" r="1"/>',
    smile: '<circle cx="12" cy="12" r="10"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><circle cx="9" cy="9" r="1"/><circle cx="15" cy="9" r="1"/>',
    blocks: '<rect x="3" y="3" width="8" height="8" rx="1"/><rect x="13" y="3" width="8" height="8" rx="1"/><rect x="3" y="13" width="8" height="8" rx="1"/><rect x="13" y="13" width="8" height="8" rx="1"/>',
    terminal: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m6 9 4 3-4 3M12 15h6"/>',
    sparkles: '<path d="M12 3l1.9 5.6L19.5 10l-5.6 1.9L12 17.5l-1.9-5.6L4.5 10l5.6-1.4Z"/><path d="M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8Z"/>',
    play: '<polygon points="6 3 20 12 6 21 6 3"/>',
    film: '<rect x="2" y="2" width="20" height="20" rx="2"/><path d="M7 2v20M17 2v20M2 12h20M2 7h5M2 17h5M17 17h5M17 7h5"/>',
    puzzle: '<path d="M14 3a2 2 0 0 1 4 0v3h3v4a2 2 0 0 1 0 4h-3v7H9v-3a2 2 0 0 0-4 0H2V9h3V5a2 2 0 0 1 4 0h5Z" transform="scale(.92)"/>',
    youtube: '<path d="M2.5 17a24 24 0 0 1 0-10 2 2 0 0 1 1.4-1.4 49 49 0 0 1 16.2 0A2 2 0 0 1 21.5 7a24 24 0 0 1 0 10 2 2 0 0 1-1.4 1.4 49 49 0 0 1-16.2 0A2 2 0 0 1 2.5 17"/><polygon points="10 15 15 12 10 9"/>',
    chart: '<path d="M3 3v18h18"/><path d="M7 15v3M12 10v8M17 6v12"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    scissors: '<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><path d="M20 4 8.1 15.9M14.5 14.5 20 20M8.1 8.1 12 12"/>',
    plug: '<path d="M9 2v6M15 2v6M6 8h12v3a6 6 0 0 1-12 0Z"/><path d="M12 17v5"/>',
    bot: '<rect x="4" y="8" width="16" height="12" rx="2"/><path d="M12 8V4M8 4h8"/><circle cx="9" cy="14" r="1"/><circle cx="15" cy="14" r="1"/><path d="M9 18h6"/>',
  };
  const ic = (n, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n] || IC.clapper}</svg>`;

  const S = {
    open: false, tab: "criar", err: null, msg: null, poll: null, lastFocus: null,
    modos: null, modoSel: "historinha", tema: "", roteiro: "", usarIA: true,
    previa: null, busy: "",
    jobs: null, compilar: new Set(), avisoCompilar: "",
    skills: null, avisoSkill: "",
    yt: null, ytClientId: "", ytClientSecret: "", avisoYT: "", agendarPara: "",
    painel: null, conexoes: null, avisoConexoes: "",
    agentes: null, agenteRuns: null, avisoAgentes: "", pollAgentes: null,
    customNome: "", customComando: "", customArgumentos: "run {prompt}",
    ffmpeg: null, ffmpegCaminho: "", avisoFFmpeg: "",
  };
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
      const e = new Error((data && (data.erro || data.error)) || (res.status === 404
        ? "A Fábrica de Shorts da v1.5 ainda não está neste build (404). Atualize o FreeCode e tente de novo."
        : `O servidor respondeu ${res.status}. Tente de novo.`));
      e.status = res.status; e.data = data; throw e;
    }
    return data ?? {};
  }

  /* ---------- carregamentos ---------- */
  async function loadFFmpeg() {
    try { S.ffmpeg = await api("/api/ffmpeg/status"); } catch { S.ffmpeg = null; }
    render();
  }
  async function loadModos() {
    try { S.modos = arr(await api("/api/fabrica/modos")); S.err = null; }
    catch (e) { S.err = e.message; }
    render();
  }
  async function loadJobs() {
    try { S.jobs = arr(await api("/api/fabrica/jobs")); } catch (e) { S.msg = { ok: false, text: e.message }; }
    render(); schedulePoll();
  }
  function schedulePoll() {
    clearTimeout(S.poll);
    if (S.open && S.tab === "shorts" && arr(S.jobs).some((j) => j.status === "na fila" || j.status === "fazendo")) {
      S.poll = setTimeout(loadJobs, 2500);
    }
  }
  async function loadSkills() {
    try { S.skills = arr(await api("/api/fabrica/skills")); } catch (e) { S.avisoSkill = e.message; }
    render();
  }
  async function loadYT() {
    try { S.yt = await api("/api/fabrica/youtube/status"); } catch (e) { S.avisoYT = e.message; }
    render();
  }
  async function loadPainel() {
    try {
      if (!S.conexoes) S.conexoes = await api("/api/fabrica/conexoes");
      S.painel = await api("/api/fabrica/painel");
    } catch (e) { S.msg = { ok: false, text: e.message }; }
    render();
  }
  async function loadAgentes() {
    try { S.agentes = await api("/api/fabrica/agentes"); }
    catch (e) { S.avisoAgentes = e.message; }
    render();
  }
  async function loadAgenteRuns() {
    try {
      const r = await api("/api/fabrica/agentes/runs");
      S.agenteRuns = arr(r.runs);
    } catch (e) { S.avisoAgentes = e.message; }
    render();
    clearTimeout(S.pollAgentes);
    if (S.open && S.tab === "agentes" && arr(S.agenteRuns).some((r) => r.status === "rodando")) {
      S.pollAgentes = setTimeout(loadAgenteRuns, 2000);
    }
  }
  function loadTab() {
    if (S.tab === "criar") { if (!S.modos) loadModos(); if (!S.ffmpeg) loadFFmpeg(); }
    if (S.tab === "shorts") loadJobs();
    if (S.tab === "skills") loadSkills();
    if (S.tab === "youtube") loadYT();
    if (S.tab === "painel") loadPainel();
    if (S.tab === "agentes") { loadAgentes(); loadAgenteRuns(); }
  }

  /* ---------- seções ---------- */
  function secCriar() {
    if (S.err) return `<div class="v15-problem"><b>Ops</b><p>${esc(S.err)}</p></div>`;
    if (!S.modos) return `<p class="v15-loading">Abrindo a fábrica…</p>`;
    const sel = S.modos.find((m) => m.id === S.modoSel) || S.modos[0];
    const cards = S.modos.map((m, i) => `
      <button type="button" class="v15-mode ${m.id === S.modoSel ? "sel" : ""}" data-modo="${esc(m.id)}" style="animation-delay:${i * 50}ms">
        <span class="v15-mode-ic">${ic(m.icone)}</span>
        <span class="v15-tag">${esc(m.skill)} · ${esc(m.canal)}</span>
        <h3>${esc(m.nome)}</h3><p>${esc(m.descricao)}</p>
      </button>`).join("");
    return `
      <p class="v15-sub">Escolha o formato: as 5 skills embutidas e as suas skills importadas viram modos aqui. A interface é preto e branco — <b>o vídeo gerado sai colorido</b>.</p>
      <div class="v15-grid">${cards}</div>
      <div class="v15-panel">
        <label class="v15-label">Tema do Short
          <input type="text" id="v15-tema" placeholder="Ex.: ${esc(sel ? sel.exemplo : "")}" value="${esc(S.tema)}"></label>
        <label class="v15-label">Roteiro seu (opcional — se deixar vazio, a fábrica escreve)
          <textarea id="v15-roteiro" rows="4" placeholder="Cole seu roteiro ou deixe vazio">${esc(S.roteiro)}</textarea></label>
        <div class="v15-row wrap" style="margin-top:14px">
          <label class="v15-check"><input type="checkbox" id="v15-usar-ia" ${S.usarIA ? "checked" : ""}> Usar IA nas etapas (agente conectado ou Infinity/free — agente pede aprovação do comando)</label>
        </div>
        <div class="v15-row wrap" style="margin-top:14px">
          <button type="button" class="v15-btn" data-act="previa" ${S.busy ? "disabled" : ""}>Ver roteiro antes</button>
          <button type="button" class="v15-btn primary big" data-act="criar" ${S.busy ? "disabled" : ""}>${ic("play", "sm")} Criar Short</button>
          <button type="button" class="v15-btn" data-act="variacoes" ${S.busy ? "disabled" : ""}>Adicionar 3 variações na fila</button>
        </div>
        ${S.busy ? `<p class="v15-muted">${esc(S.busy)}</p>` : ""}
        ${S.previa ? `<div class="v15-previa"><b>${esc(S.previa.titulo)}</b>
          <p>${esc(S.previa.roteiro)}</p>
          <p class="v15-fonte">Cenas: ${arr(S.previa.cenas).map(esc).join(" → ")} · Fonte do roteiro: ${esc(S.previa.fonte)}</p>
          ${S.previa.fonteEtapas ? `<p class="v15-fonte">${Object.entries(S.previa.fonteEtapas).map(([k, v]) => esc(k) + ": " + esc(v)).join(" · ")}</p>` : ""}
          ${arr(S.previa.logAgentes).length ? `<pre class="v15-log">${arr(S.previa.logAgentes).map(esc).join("\n")}</pre>` : ""}</div>` : ""}
        ${S.ffmpeg && !S.ffmpeg.ffmpeg ? `<div class="v15-problem"><b>Falta o ffmpeg (o motor do vídeo)</b>
          <p>${esc(S.ffmpeg.guia || "")}</p>
          <p>Instalar: <code>${esc((S.ffmpeg.install && S.ffmpeg.install.commandLine) || "")}</code></p>
          <div class="v15-row wrap" style="margin-top:10px">
            <button type="button" class="v15-btn primary" data-act="ffmpeg-procurar">Procurar ffmpeg.exe</button>
            <button type="button" class="v15-btn" data-act="ffmpeg-rever">Já instalei, procurar de novo</button>
          </div>
          <label class="v15-label" style="margin-top:10px">Ou cole o caminho do ffmpeg.exe
            <input type="text" id="v15-ffmpeg-caminho" placeholder="C:\\ffmpeg\\bin\\ffmpeg.exe" value="${esc(S.ffmpegCaminho)}"></label>
          <div class="v15-row wrap"><button type="button" class="v15-btn" data-act="ffmpeg-apontar">Usar este caminho</button></div>
          ${S.avisoFFmpeg ? `<p class="v15-muted">${esc(S.avisoFFmpeg)}</p>` : ""}
        </div>` : ""}
        ${S.ffmpeg && S.ffmpeg.ffmpeg && S.avisoFFmpeg ? `<p class="v15-muted">${esc(S.avisoFFmpeg)}</p>` : ""}
        <p class="v15-honest">Sem IA disponível, o roteiro sai do template offline do modo (a fonte é sempre declarada). Renderizar precisa do ffmpeg neste PC; ele é procurado de novo a cada uso, sem reabrir o FreeCode.</p>
      </div>`;
  }

  function secShorts() {
    const jobs = arr(S.jobs);
    const head = `<div class="v15-row wrap" style="margin-bottom:16px">
        <button type="button" class="v15-btn primary" data-act="compilar" ${S.busy ? "disabled" : ""}>${ic("film", "sm")} Compilar selecionados em vídeo longo</button>
        <button type="button" class="v15-btn" data-act="recarregar-jobs">${ic("refresh", "sm")} Atualizar</button>
        <span class="v15-muted">Sua técnica: juntar Shorts pra somar horas de exibição.</span>
        ${S.avisoCompilar ? `<span class="v15-muted">${esc(S.avisoCompilar)}</span>` : ""}
      </div>`;
    if (!S.jobs) return head + `<p class="v15-loading">Olhando a fila…</p>`;
    if (!jobs.length) return head + `<p class="v15-muted">Nenhum Short ainda. Crie o primeiro na aba Criar.</p>`;
    const list = jobs.map((j) => {
      const titulo = (j.pacote && j.pacote.titulo) || j.tema || "Short";
      const arq = (nome) => `/api/fabrica/arquivo/${encodeURIComponent(j.id)}/${nome}`;
      return `<article class="v15-job">
        ${j.status === "pronto"
          ? `<video src="${arq("short-preview.mp4")}" controls muted playsinline preload="metadata" poster="${arq("thumbnail.jpg")}"></video>`
          : `<img alt="">`}
        <div class="v15-job-main">
          <b>${esc(titulo)}</b><span class="v15-selo ${esc(j.status)}">${esc(j.status)}</span>
          <div class="v15-barra"><i style="width:${Number(j.progresso) || 0}%"></i></div>
          <div class="v15-muted">${esc(j.etapa || "")}${j.resultado ? ` · ${Math.round(Number(j.resultado.duracao) || 0)}s · ${esc(j.resultado.voz || "")}` : ""}${j.criadoEm ? ` · ${esc(j.criadoEm)}` : ""}</div>
          ${j.pacote && j.pacote.fonte ? `<div class="v15-muted">Fonte do roteiro: ${esc(j.pacote.fonte)}</div>` : ""}
          ${j.pacote && j.pacote.fonteEtapas ? `<div class="v15-muted">${Object.entries(j.pacote.fonteEtapas).map(([k, v]) => esc(k) + ": " + esc(v)).join(" · ")}</div>` : ""}
          ${j.pacote && arr(j.pacote.logAgentes).length ? `<details><summary class="v15-muted">Log dos agentes</summary><pre class="v15-log">${arr(j.pacote.logAgentes).map(esc).join("\n")}</pre></details>` : ""}
          ${j.erro ? `<div class="v15-erro">${esc(j.erro)}${j.erroDetalhe ? `<details style="margin-top:6px"><summary>ver detalhe</summary><pre class="v15-log">${esc(j.erroDetalhe)}</pre></details>` : ""}</div>` : ""}
          ${j.youtube ? `<div><a href="${esc(j.youtube)}" target="_blank" rel="noopener">${esc(j.youtube)}</a></div>` : ""}
          ${j.status === "pronto" ? `<div class="v15-row wrap" style="margin-top:12px">
            <label class="v15-check"><input type="checkbox" class="v15-compilar" value="${esc(j.id)}" ${S.compilar.has(j.id) ? "checked" : ""}> compilar</label>
            <a class="v15-btn" href="${arq("short.mp4")}" download>${ic("download", "sm")} Baixar MP4</a>
            <a class="v15-btn" href="/api/fabrica/pacote/${encodeURIComponent(j.id)}" download>${ic("download", "sm")} Baixar pacote manual</a>
            <button type="button" class="v15-btn primary" data-act="publicar" data-id="${esc(j.id)}" ${S.busy ? "disabled" : ""}>${ic("youtube", "sm")} Publicar no YouTube</button>
          </div>` : ""}
        </div>
      </article>`;
    }).join("");
    return head + list +
      `<p class="v15-honest">Publicar usa o canal conectado na aba YouTube${S.agendarPara ? " (agendado pra " + esc(S.agendarPara.replace("T", " ")) + ")" : ""}. Sem conectar, o pacote manual (MP4 + thumbnail + título/descrição/tags) sobe na mão igual. Nada publica sozinho.</p>`;
  }

  function secSkills() {
    const skills = arr(S.skills);
    const list = !S.skills ? `<p class="v15-loading">Olhando suas skills…</p>`
      : !skills.length ? `<p class="v15-muted">Nenhuma skill importada ainda. As embutidas já estão na aba Criar.</p>`
      : `<div class="v15-grid" style="margin-top:16px">${skills.map((sk) => `
        <article class="v15-skill">
          <span class="v15-tag">skill importada · ${Number(sk.duracaoSegundos) || 45}s · ${esc(sk.formato || "")}</span>
          <h3>${esc(sk.nome)}</h3><p>${esc(sk.descricao)}</p>
          <p class="v15-muted">Estilo: ${arr(sk.estilo).map(esc).join(", ") || "geral"}<br>Cenas: ${arr(sk.cenas).map(esc).join(" → ")}</p>
          ${arr(sk.regras).length ? `<p class="v15-muted">Regras lidas: ${arr(sk.regras).length}</p>` : ""}
          <div class="v15-row wrap">
            <button type="button" class="v15-btn" data-act="alternar-skill" data-id="${esc(sk.id)}" data-ativa="${sk.ativa ? "" : "1"}">${sk.ativa ? "Desativar" : "Ativar"}</button>
            <button type="button" class="v15-btn primary" data-act="testar-skill" data-id="${esc(sk.id)}">Testar com prévia</button>
          </div>
        </article>`).join("")}</div>`;
    return `
      <p class="v15-sub">Importe qualquer skill de vídeo (pasta ou zip com <code>SKILL.md</code>). O app lê formato, duração, estilo e regras e cria um modo novo na aba Criar, sem programar nada. Skill desativada some dos modos, mas continua guardada aqui.</p>
      <div class="v15-panel" style="margin-top:0">
        <div class="v15-row wrap">
          <label class="v15-file">${ic("download", "sm")} Importar zip da skill
            <input type="file" id="v15-zip-skill" accept=".zip,.md"></label>
          <label class="v15-file">${ic("download", "sm")} Importar pasta da skill
            <input type="file" id="v15-pasta-skill" webkitdirectory></label>
        </div>
        ${S.avisoSkill ? `<p class="v15-muted">${esc(S.avisoSkill)}</p>` : ""}
      </div>${list}`;
  }


  function secAgentes() {
    const dados = S.agentes;
    if (!dados) return `<p class="v15-loading">Procurando agentes neste PC…</p>${S.avisoAgentes ? `<p class="v15-erro">${esc(S.avisoAgentes)}</p>` : ""}`;
    const agentes = arr(dados.agentes);
    const opcoes = (atual) => [
      `<option value="auto" ${atual === "auto" ? "selected" : ""}>Automático (primeiro agente conectado)</option>`,
      `<option value="freecode" ${atual === "freecode" ? "selected" : ""}>IA do FreeCode (Infinity/free)</option>`,
      ...agentes.map((a) => `<option value="${esc(a.id)}" ${atual === a.id ? "selected" : ""}>${esc(a.nome)}${a.instalado ? "" : " (não instalado)"}${a.conectado ? "" : " (não conectado)"}</option>`),
    ].join("");
    const cards = agentes.map((a) => `
      <article class="v15-agente ${a.conectado ? "on" : ""}">
        <div class="v15-row wrap" style="justify-content:space-between">
          <h3>${ic(a.icone || "bot", "sm")} ${esc(a.nome)}</h3>
          <span class="v15-selo ${a.conectado && a.instalado ? "pronto" : ""}">${a.conectado && a.instalado ? "conectado" : a.instalado ? "instalado" : "não instalado"}</span>
        </div>
        <p class="v15-muted">${a.instalado
          ? `Comando <code>${esc(a.comando)}</code>${a.versao ? " · " + esc(a.versao) : ""}`
          : esc(a.guia)}</p>
        <p class="v15-muted">${esc(a.login)}</p>
        <p class="v15-muted">A Fábrica chama assim: <code>${esc(a.comandoExemplo)}</code></p>
        <div class="v15-row wrap">
          <button type="button" class="v15-btn ${a.conectado ? "" : "primary"}" data-act="agente-conectar" data-id="${esc(a.id)}" data-conectado="${a.conectado ? "" : "1"}" ${!a.instalado && !a.conectado ? "disabled" : ""}>${a.conectado ? "Desconectar" : "Conectar"}</button>
          <button type="button" class="v15-btn" data-act="agente-testar" data-id="${esc(a.id)}" data-nome="${esc(a.nome)}" data-comando="${esc(a.comandoExemplo)}" ${a.instalado ? "" : "disabled"}>Testar agente</button>
          ${a.personalizado ? `<button type="button" class="v15-btn" data-act="agente-remover" data-id="${esc(a.id)}">Remover</button>` : ""}
        </div>
      </article>`).join("");
    const etapas = arr(dados.etapas).map((e) => `
      <label class="v15-label">${esc(e.nome)} <span class="v15-muted">— ${esc(e.descricao)}</span>
        <select class="v15-etapa-agente" data-etapa="${esc(e.id)}">${opcoes((dados.escolhas || {})[e.id] || "auto")}</select></label>`).join("");
    const runs = arr(S.agenteRuns).map((r) => `
      <article class="v15-run">
        <div class="v15-row wrap"><b>${esc(r.nome)}</b><span class="v15-selo ${r.status === "pronto" ? "pronto" : ""}">${esc(r.status)}</span>
          <span class="v15-muted">etapa ${esc(r.etapa)} · ${esc(r.inicio)}${r.fim ? " → " + esc(r.fim) : ""}</span>
          ${r.status === "rodando" ? `<button type="button" class="v15-btn" data-act="agente-cancelar" data-id="${esc(r.id)}">Cancelar</button>` : ""}
        </div>
        <p class="v15-muted"><code>${esc(r.comando)}</code></p>
        ${arr(r.log).length ? `<pre class="v15-log">${arr(r.log).map(esc).join("\n")}</pre>` : ""}
        ${r.saida ? `<p class="v15-muted"><b>Resposta:</b> ${esc(r.saida)}</p>` : ""}
        ${r.erro ? `<p class="v15-erro">${esc(r.erro)}</p>` : ""}
      </article>`).join("");
    return `
      <p class="v15-sub">Conecte <b>Claude Code, Codex, OpenCode, Gemini CLI, Aider, Muse Code</b> ou outro agente: ele vira o motor da Fábrica. <b>Login, senha e chave são na ferramenta de cada agente</b> — o FreeCode nunca pede nem guarda isso. Rodar agente pede sua aprovação vendo o comando exato; se ele falhar ou não estiver instalado, a Fábrica cai pra IA Infinity/free e declara a troca, sem travar a fila.</p>
      <div class="v15-row wrap" style="margin-bottom:14px">
        <button type="button" class="v15-btn" data-act="agentes-atualizar">${ic("refresh", "sm")} Procurar de novo</button>
        ${S.avisoAgentes ? `<span class="v15-muted">${esc(S.avisoAgentes)}</span>` : ""}
      </div>
      <div class="v15-grid">${cards}</div>
      <div class="v15-panel">
        <h3>Quem faz cada etapa</h3>
        <p class="v15-muted">Automático usa o primeiro agente conectado e instalado. Sem agente, entra a IA do FreeCode (Infinity/free) e, por último, o template offline — a fonte de cada etapa aparece no Short.</p>
        ${etapas}
        <label class="v15-label">Tempo limite por chamada do agente (segundos)
          <input type="text" id="v15-agente-timeout" inputmode="numeric" value="${esc(dados.timeoutSeg || 180)}"></label>
        <div class="v15-row wrap" style="margin-top:14px">
          <button type="button" class="v15-btn primary" data-act="agentes-salvar-etapas">Salvar etapas</button>
        </div>
      </div>
      <div class="v15-panel">
        <h3>Outro agente (personalizado)</h3>
        <p class="v15-muted">Qualquer CLI que responda um pedido e termine. Use <code>{prompt}</code> onde o pedido entra; sem ele, o pedido vai no final. O comando roda direto, sem shell.</p>
        <label class="v15-label">Nome<input type="text" id="v15-custom-nome" placeholder="Ex.: Meu Agente" value="${esc(S.customNome)}"></label>
        <label class="v15-label">Comando<input type="text" id="v15-custom-comando" placeholder="Ex.: meu-agente" value="${esc(S.customComando)}"></label>
        <label class="v15-label">Argumentos<input type="text" id="v15-custom-argumentos" placeholder="run {prompt}" value="${esc(S.customArgumentos)}"></label>
        <div class="v15-row wrap" style="margin-top:14px">
          <button type="button" class="v15-btn primary" data-act="agente-personalizado">Adicionar agente</button>
        </div>
      </div>
      <div class="v15-panel">
        <h3>Execuções e log</h3>
        ${runs || `<p class="v15-muted">Nenhuma execução ainda. Conecte um agente e toque em Testar agente.</p>`}
      </div>`;
  }

  function secYouTube() {
    const yt = S.yt;
    const status = !yt ? "Conferindo conexão…"
      : yt.conectado ? `Conectado${yt.canal ? " ao canal " + yt.canal : ""}. Publicar já funciona em Meus Shorts.`
      : yt.credenciais ? "Credenciais salvas neste PC. Falta clicar em Conectar com Google."
      : "Ainda não conectado. Sem conectar, o pacote manual funciona igual.";
    return `
      <div class="v15-panel" style="margin-top:0">
        <p class="v15-muted"><b>${esc(status)}</b></p>
        <h3>Conectar seu canal (OAuth oficial do Google)</h3>
        <ol>
          <li>Abra <a href="https://console.cloud.google.com" target="_blank" rel="noopener">console.cloud.google.com</a> e crie um projeto (ex.: Fabrica de Shorts).</li>
          <li>Ative a <b>YouTube Data API v3</b> no projeto.</li>
          <li>Em <b>Credenciais</b>, crie um <b>ID do cliente OAuth</b> do tipo <b>Aplicativo da Web</b>.</li>
          <li>Em URIs de redirecionamento, cole: <code>${esc(yt ? yt.redirect : "…")}</code></li>
          <li>Cole abaixo o Client ID e o Client Secret. Ficam guardados <b>só neste PC</b> (arquivo 0600) e nunca voltam pra tela. Nunca mande senha ou código pra ninguém.</li>
        </ol>
        <label class="v15-label">Client ID
          <input type="text" id="v15-yt-client-id" autocomplete="off" value="${esc(S.ytClientId)}"></label>
        <label class="v15-label">Client Secret
          <input type="password" id="v15-yt-client-secret" autocomplete="off" value="${esc(S.ytClientSecret)}"></label>
        <div class="v15-row wrap" style="margin-top:14px">
          <button type="button" class="v15-btn" data-act="yt-credenciais">Salvar credenciais neste PC</button>
          <button type="button" class="v15-btn primary" data-act="yt-conectar">${ic("youtube", "sm")} Conectar com Google</button>
        </div>
        ${S.avisoYT ? `<p class="v15-muted">${esc(S.avisoYT)}</p>` : ""}
        <p class="v15-honest">O login acontece só na tela oficial do Google. Como a porta do FreeCode é automática, o redirect acima é o endereço desta abertura — se a porta mudar, atualize o URI no Google Cloud.</p>
      </div>
      <div class="v15-panel">
        <h3>Publicar e agendar</h3>
        <p class="v15-muted">Em <b>Meus Shorts</b>, cada Short pronto tem <b>Publicar no YouTube</b> e <b>Baixar pacote manual</b>. Pra agendar, escolha a data/hora aqui antes de publicar (o vídeo sobe privado e o YouTube libera no horário).</p>
        <label class="v15-label">Agendar publicação para (opcional — vazio publica na hora)
          <input type="datetime-local" id="v15-agendar" value="${esc(S.agendarPara)}"></label>
        ${S.agendarPara ? `<div class="v15-row" style="margin-top:10px"><button type="button" class="v15-mini" data-act="limpar-agenda">Limpar agendamento (publicar na hora)</button></div>` : ""}
      </div>`;
  }

  function secPainel() {
    const p = S.painel, c = S.conexoes || {};
    const cartoes = !p ? `<p class="v15-loading">Conferindo suas coisas…</p>`
      : `<div class="v15-pgrid">${arr(p.cartoes).map((card, i) => `
        <article class="v15-pcard" style="animation-delay:${i * 60}ms">
          <h3>${esc(card.titulo)}</h3>
          <div class="v15-valor">${esc(card.valor)}</div>
          ${card.detalhe ? `<p class="v15-muted">${esc(card.detalhe)}</p>` : ""}
          ${arr(card.videos).map((v) => `<div class="v15-muted">• <a href="${esc(v.link)}" target="_blank" rel="noopener">${esc(v.titulo)}</a> (${esc(v.data)})</div>`).join("")}
          <p class="v15-muted">Fonte: ${esc(card.fonte)}${card.link ? ` · <a href="${esc(card.link)}" target="_blank" rel="noopener">abrir</a>` : ""}</p>
        </article>`).join("")}</div>
        <div class="v15-panel"><h3>Próximos passos sugeridos</h3>
          <ul class="v15-sugestoes">${arr(p.sugestoes).map((s) => `<li>${esc(s)}</li>`).join("")}</ul>
          <p class="v15-muted">${esc(p.sugestaoIA || "")}</p></div>`;
    return `
      <p class="v15-sub">Suas coisas com dados públicos reais, fonte e hora da conferência${p ? " — conferido em <b>" + esc(p.conferidoEm) + "</b>" : ""}. O que não der pra ler vira <b>"não consegui conferir"</b>, sem número inventado.</p>
      <div class="v15-row wrap" style="margin-bottom:16px">
        <button type="button" class="v15-btn primary" data-act="atualizar-painel">${ic("refresh", "sm")} Atualizar painel</button>
      </div>
      ${cartoes}
      <div class="v15-panel">
        <h3>Suas conexões (guardadas só neste PC)</h3>
        <label class="v15-label">ID do canal Instala Aí<input type="text" id="v15-c-instala" value="${esc(c.instalaAiId || "")}"></label>
        <label class="v15-label">ID do canal Historias Paranormais<input type="text" id="v15-c-historias" value="${esc(c.historiasId || "")}"></label>
        <label class="v15-label">Código do convite Discord<input type="text" id="v15-c-discord" value="${esc(c.discordConvite || "")}"></label>
        <label class="v15-label">Usuário GitHub<input type="text" id="v15-c-github" value="${esc(c.githubUsuario || "")}"></label>
        <label class="v15-label">URL do Vê Aí<input type="text" id="v15-c-veai" value="${esc(c.veAiUrl || "")}"></label>
        <div class="v15-row wrap" style="margin-top:14px">
          <button type="button" class="v15-btn primary" data-act="salvar-conexoes">Salvar conexões</button>
          ${S.avisoConexoes ? `<span class="v15-muted">${esc(S.avisoConexoes)}</span>` : ""}
        </div>
      </div>`;
  }

  const TABS = [
    ["criar", "Criar", "play"], ["shorts", "Meus Shorts", "film"],
    ["skills", "Skills", "puzzle"], ["agentes", "Agentes conectados", "plug"],
    ["youtube", "YouTube", "youtube"],
    ["painel", "Painel — Minhas coisas", "chart"],
  ];

  function body() {
    if (S.tab === "shorts") return secShorts();
    if (S.tab === "skills") return secSkills();
    if (S.tab === "agentes") return secAgentes();
    if (S.tab === "youtube") return secYouTube();
    if (S.tab === "painel") return secPainel();
    return secCriar();
  }

  function render() {
    if (!S.open) return;
    let root = $("v15-root");
    if (!root) { root = document.createElement("div"); root.id = "v15-root"; document.body.appendChild(root); }
    root.innerHTML = `<div class="v15-back" role="dialog" aria-modal="true" aria-label="Fábrica de Shorts">
      <div class="v15-card">
        <div class="v15-head">
          <div class="v15-title">${ic("clapper")} Fábrica de Shorts <span class="v15-ver">v1.7 · preto e branco</span></div>
          <button type="button" class="v15-btn" data-act="modo-video" title="Editar vídeo existente e os outros tipos do Modo Vídeo antigo">${ic("scissors", "sm")} Modo Vídeo (editar existente)</button>
          <button type="button" class="v15-close" data-act="close" title="Fechar">${ic("x")}</button>
        </div>
        <nav class="v15-tabs" aria-label="Fábrica de Shorts">
          ${TABS.map(([id, nome, icon]) => `<button type="button" class="v15-tab ${S.tab === id ? "on" : ""}" data-tab="${id}">${ic(icon)}${nome}</button>`).join("")}
        </nav>
        <div class="v15-body">
          ${S.msg ? `<div class="v15-msg ${S.msg.ok ? "ok" : ""}">${esc(S.msg.text)}</div>` : ""}
          ${body()}
        </div>
      </div>
    </div>`;
    root.querySelectorAll("[data-tab]").forEach((b) => b.addEventListener("click", () => {
      S.tab = b.dataset.tab; S.msg = null; render(); loadTab();
    }));
    root.querySelectorAll("[data-modo]").forEach((b) => b.addEventListener("click", () => {
      S.modoSel = b.dataset.modo; S.previa = null; render();
    }));
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => act(b.dataset.act, b)));
    const bind = (id, key, ev = "input") => {
      const el = $(id);
      if (el) el.addEventListener(ev, () => { S[key] = el.type === "checkbox" ? el.checked : el.value; });
    };
    bind("v15-tema", "tema"); bind("v15-roteiro", "roteiro"); bind("v15-ffmpeg-caminho", "ffmpegCaminho");
    bind("v15-usar-ia", "usarIA", "change");
    bind("v15-yt-client-id", "ytClientId"); bind("v15-yt-client-secret", "ytClientSecret");
    bind("v15-agendar", "agendarPara", "change");
    bind("v15-custom-nome", "customNome"); bind("v15-custom-comando", "customComando");
    bind("v15-custom-argumentos", "customArgumentos");
    root.querySelectorAll(".v15-compilar").forEach((cb) => cb.addEventListener("change", () => {
      if (cb.checked) S.compilar.add(cb.value); else S.compilar.delete(cb.value);
    }));
    const zip = $("v15-zip-skill"), pasta = $("v15-pasta-skill");
    if (zip) zip.addEventListener("change", () => importarArquivos(zip.files));
    if (pasta) pasta.addEventListener("change", () => importarArquivos(pasta.files));
  }

  function pedido(aprovadoAgentes) {
    return { modo: S.modoSel, tema: S.tema.trim(), roteiro: S.roteiro.trim(), usarIA: S.usarIA, aprovadoAgentes: !!aprovadoAgentes };
  }
  async function comAprovacaoAgente(fn) {
    try { return await fn(false); }
    catch (e) {
      if (e.status !== 428) throw e;
      const ok = window.confirm("A Fábrica vai rodar o agente conectado neste PC.\n\n" + e.message + "\n\nAprovar e rodar?");
      if (!ok) throw new Error("Você não aprovou rodar o agente. Nada foi executado; desligue a IA ou escolha a IA do FreeCode nas etapas.");
      return fn(true);
    }
  }

  async function enfileirar(lista) {
    S.busy = "Colocando na fila…"; render();
    try {
      await comAprovacaoAgente((aprovado) => api("/api/fabrica/fila",
        lista.map((item) => ({ ...item, aprovadoAgentes: aprovado }))));
      S.msg = { ok: true, text: "Na fila! Acompanhe em Meus Shorts." };
      S.tab = "shorts";
    } catch (e) { S.msg = { ok: false, text: e.message }; }
    S.busy = ""; render(); loadTab();
  }

  async function importarArquivos(arquivos) {
    if (!arquivos || !arquivos.length) return;
    const fd = new FormData();
    for (const f of arquivos) fd.append("arquivos", f, f.webkitRelativePath || f.name);
    S.avisoSkill = "Lendo a skill…"; render();
    try {
      const res = await fetch("/api/fabrica/skills/importar", {
        method: "POST",
        headers: session() ? { "X-FC-Session": session() } : {},
        body: fd,
      });
      const data = await res.json().catch(() => ({}));
      if (!res.ok) throw new Error(data.erro || data.error || ("erro " + res.status));
      S.avisoSkill = `Skill "${data.skill.nome}" virou modo novo na aba Criar!`;
      S.modos = null;
    } catch (e) { S.avisoSkill = e.message; }
    render(); loadSkills();
  }

  async function act(action, btn) {
    if (action === "close") return close();
    if (action === "modo-video") {
      close();
      if (window.fcV13 && window.fcV13.openVideo) window.fcV13.openVideo();
      return;
    }
    if (action === "previa") {
      S.busy = "Escrevendo roteiro…"; S.previa = null; render();
      try { S.previa = await api("/api/fabrica/roteiro", pedido()); }
      catch (e) { S.msg = { ok: false, text: e.message }; }
      S.busy = ""; return render();
    }
    if (action === "criar") return enfileirar([pedido()]);
    if (action === "variacoes") {
      const base = pedido();
      const temas = [base.tema, base.tema + " — parte 2", base.tema + " — o final"];
      return enfileirar(temas.map((t) => ({ ...base, tema: t, roteiro: "" })));
    }
    if (action === "recarregar-jobs") return loadJobs();
    if (action === "ffmpeg-rever") { S.ffmpeg = null; S.avisoFFmpeg = "Procurando de novo…"; render(); return loadFFmpeg(); }
    if (action === "ffmpeg-procurar" || action === "ffmpeg-apontar") {
      S.avisoFFmpeg = action === "ffmpeg-procurar" ? "Abrindo o seletor de arquivo…" : "Conferindo o caminho…"; render();
      try {
        const r = await api("/api/ffmpeg/procurar", { caminho: action === "ffmpeg-apontar" ? S.ffmpegCaminho.trim() : "" });
        S.avisoFFmpeg = r.message || "ffmpeg pronto!";
        S.ffmpeg = null; await loadFFmpeg();
      } catch (e) { S.avisoFFmpeg = e.message; render(); }
      return;
    }
    if (action === "compilar") {
      const ids = [...S.compilar];
      if (ids.length < 2) { S.avisoCompilar = "Marque pelo menos 2 Shorts prontos."; return render(); }
      S.busy = "compilando"; S.avisoCompilar = "Compilando…"; render();
      try {
        const r = await api("/api/fabrica/compilar", { ids });
        S.avisoCompilar = `Compilado pronto: ${r.arquivo} (${Math.round(Number(r.duracao) || 0)}s) na pasta ${r.pasta}`;
      } catch (e) { S.avisoCompilar = e.message; }
      S.busy = ""; return render();
    }
    if (action === "publicar") {
      S.busy = "publicando"; render();
      try {
        const corpo = { id: btn.dataset.id };
        if (S.agendarPara) corpo.agendarPara = new Date(S.agendarPara).toISOString();
        const r = await api("/api/fabrica/youtube/publicar", corpo);
        S.msg = { ok: true, text: (S.agendarPara ? "Agendado! " : "Publicado! ") + r.link };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      S.busy = ""; render(); return loadJobs();
    }
    if (action === "agentes-atualizar") { S.agentes = null; render(); return loadAgentes(); }
    if (action === "agente-conectar") {
      try {
        const r = await api("/api/fabrica/agentes/conectar",
          { id: btn.dataset.id, conectado: !!btn.dataset.conectado });
        if (S.agentes) S.agentes.agentes = r.agentes;
        S.avisoAgentes = btn.dataset.conectado
          ? "Conectado! Ele já pode fazer as etapas no automático."
          : "Desconectado. As etapas voltam pra IA do FreeCode.";
      } catch (e) { S.avisoAgentes = e.message; }
      return render();
    }
    if (action === "agente-testar") {
      const ok = window.confirm("Testar o " + btn.dataset.nome + " rodando este comando neste PC?\n\n" + btn.dataset.comando);
      if (!ok) return;
      try {
        await api("/api/fabrica/agentes/testar", { id: btn.dataset.id, aprovado: true });
        S.avisoAgentes = "Testando " + btn.dataset.nome + "… acompanhe no log abaixo.";
      } catch (e) { S.avisoAgentes = e.message; }
      render(); return loadAgenteRuns();
    }
    if (action === "agente-cancelar") {
      try { const r = await api("/api/fabrica/agentes/cancelar", { id: btn.dataset.id }); S.avisoAgentes = r.aviso; }
      catch (e) { S.avisoAgentes = e.message; }
      render(); return loadAgenteRuns();
    }
    if (action === "agente-remover") {
      try {
        const r = await api("/api/fabrica/agentes/remover", { id: btn.dataset.id });
        if (S.agentes) { S.agentes.agentes = r.agentes; S.agentes.escolhas = r.escolhas; }
        S.avisoAgentes = "Agente personalizado removido.";
      } catch (e) { S.avisoAgentes = e.message; }
      return render();
    }
    if (action === "agente-personalizado") {
      try {
        const r = await api("/api/fabrica/agentes/personalizado", {
          nome: S.customNome.trim(), comando: S.customComando.trim(),
          argumentos: S.customArgumentos.trim(),
        });
        if (S.agentes) S.agentes.agentes = r.agentes;
        S.customNome = ""; S.customComando = "";
        S.avisoAgentes = "Agente adicionado! Se estiver instalado, toque em Conectar.";
      } catch (e) { S.avisoAgentes = e.message; }
      return render();
    }
    if (action === "agentes-salvar-etapas") {
      const escolhas = {};
      document.querySelectorAll(".v15-etapa-agente").forEach((sel) => { escolhas[sel.dataset.etapa] = sel.value; });
      const timeoutSeg = parseInt(($("v15-agente-timeout") || {}).value, 10) || 180;
      try {
        const r = await api("/api/fabrica/agentes/etapas", { escolhas, timeoutSeg });
        if (S.agentes) { S.agentes.escolhas = r.escolhas; S.agentes.timeoutSeg = r.timeoutSeg; }
        S.avisoAgentes = "Etapas salvas neste PC.";
      } catch (e) { S.avisoAgentes = e.message; }
      return render();
    }
    if (action === "alternar-skill") {
      try {
        await api("/api/fabrica/skills/alternar", { id: btn.dataset.id, ativa: !!btn.dataset.ativa });
        S.modos = null;
      } catch (e) { S.avisoSkill = e.message; }
      return loadSkills();
    }
    if (action === "testar-skill") {
      S.avisoSkill = "Gerando prévia com a skill…"; render();
      try {
        const r = await api("/api/fabrica/skills/testar", { id: btn.dataset.id, tema: "" });
        S.avisoSkill = r.aviso + " Roteiro: " + (r.pacote ? r.pacote.roteiro : "");
      } catch (e) { S.avisoSkill = e.message; }
      return render();
    }
    if (action === "yt-credenciais") {
      try {
        const r = await api("/api/fabrica/youtube/credenciais",
          { clientId: S.ytClientId.trim(), clientSecret: S.ytClientSecret.trim() });
        S.avisoYT = r.aviso || "Salvo neste PC."; S.ytClientSecret = "";
      } catch (e) { S.avisoYT = e.message; }
      return loadYT();
    }
    if (action === "yt-conectar") {
      try {
        const r = await api("/api/fabrica/youtube/conectar");
        window.open(r.url, "_blank");
        S.avisoYT = "Autorize na tela oficial do Google e volte aqui. Depois toque em YouTube de novo pra conferir.";
      } catch (e) { S.avisoYT = e.message; }
      return render();
    }
    if (action === "limpar-agenda") { S.agendarPara = ""; return render(); }
    if (action === "atualizar-painel") { S.painel = null; render(); return loadPainel(); }
    if (action === "salvar-conexoes") {
      const val = (id) => ($(id) ? $(id).value.trim() : "");
      try {
        await api("/api/fabrica/conexoes", {
          instalaAiId: val("v15-c-instala"), historiasId: val("v15-c-historias"),
          discordConvite: val("v15-c-discord"), githubUsuario: val("v15-c-github"),
          veAiUrl: val("v15-c-veai"),
        });
        S.conexoes = null; S.avisoConexoes = "Salvo neste PC."; S.painel = null;
      } catch (e) { S.avisoConexoes = e.message; }
      render(); return loadPainel();
    }
  }

  function open(tab) {
    if (!$("v15-root")) { const r = document.createElement("div"); r.id = "v15-root"; document.body.appendChild(r); }
    if (tab) S.tab = tab;
    S.open = true; S.lastFocus = document.activeElement;
    render(); loadTab();
    if (!S.modos) loadModos();
  }
  function close() {
    S.open = false; clearTimeout(S.poll); clearTimeout(S.pollAgentes);
    const root = $("v15-root"); if (root) root.innerHTML = "";
    if (S.lastFocus && S.lastFocus.focus) S.lastFocus.focus();
  }
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && S.open) close(); });

  function paintSidebar() {
    if ($("v15-nav")) return true;
    const anchor = $("v14-nav") || $("v13-nav") || $("v12-nav") || $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v15-nav"; nav.setAttribute("aria-label", "FreeCode v1.5 Fábrica de Shorts");
    const btn = document.createElement("button");
    btn.type = "button"; btn.id = "side-v15-fabrica"; btn.className = "side-btn v15-nav";
    btn.title = "Fábrica de Shorts: criar Shorts, skills, YouTube e painel — preto e branco";
    btn.innerHTML = `${ic("clapper")}<span>Fábrica de Shorts</span>`;
    btn.onclick = () => (S.open ? close() : open());
    nav.appendChild(btn);
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    const hero = $("hero");
    if (hero && !$("hero-fabrica-btn")) {
      const hb = document.createElement("button");
      hb.type = "button"; hb.id = "hero-fabrica-btn"; hb.className = "v15-hero-btn";
      hb.innerHTML = `${ic("clapper", "sm")} Fábrica de Shorts — criar Shorts preto e branco`;
      hb.onclick = () => open();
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
  window.fcV15 = { open, close, refresh: loadTab };
  window.fcFabrica = window.fcV15;
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
