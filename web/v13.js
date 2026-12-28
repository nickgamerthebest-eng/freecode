"use strict";
/* FreeCode v1.3 "Modo Jogo": tela Fazer jogo com assistente guiado de
   1 clique pro Roblox Studio e pro Blender. Overlay próprio (padrão
   v10/v11/v12), botão na sidebar + hero + /jogo. Contrato:
   GET /api/v13/game/status, POST /api/v13/game/connect {target,approved},
   POST /api/v13/game/blender-addon {approved}. Aprovação sempre vendo
   o comando exato. Ícones SVG, sem emoji, branco/preto/cinza (verde só
   no selo Conectado, como o --ok do resto do app). */
(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const arr = (v) => (Array.isArray(v) ? v : []);
  const obj = (v) => (v && typeof v === "object" && !Array.isArray(v) ? v : {});
  const IC = {
    video: '<path d="M20.2 6 3 11l-.9-2.4c-.3-1.1.3-2.2 1.3-2.5l13.5-4c1.1-.3 2.2.3 2.5 1.3Z"/><path d="m6.2 5.3 3.1 3.9"/><path d="m12.4 3.4 3.1 4"/><path d="M3 11h18v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>',
    game: '<path d="M6 12h4"/><path d="M8 10v4"/><path d="M15 13h.01"/><path d="M18 11h.01"/><path d="M17.3 5H6.7a4 4 0 0 0-4 3.6c0 .1 0 .2 0 .3C2.6 9.4 2 14.5 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.4-1.4a2 2 0 0 1 1.4-.6h4.4a2 2 0 0 1 1.4.6L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.5-.6-6.6-.7-7.3 0-.1 0-.2 0-.3a4 4 0 0 0-4-3.6Z"/>',
    cube: '<path d="M21 8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73l7 4a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16Z"/><path d="m3.3 7 8.7 5 8.7-5"/><path d="M12 22V12"/>',
    blocks: '<rect x="3" y="3" width="8" height="8" rx="1.5"/><rect x="13" y="3" width="8" height="8" rx="1.5"/><rect x="3" y="13" width="8" height="8" rx="1.5"/><rect x="13" y="13" width="8" height="8" rx="4"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    plug: '<path d="M9 2v6"/><path d="M15 2v6"/><path d="M5 8h14v3a7 7 0 0 1-14 0Z"/><path d="M12 18v4"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    wrench: '<path d="M14.7 6.3a4.5 4.5 0 0 0-6 6L3 18a2.1 2.1 0 0 0 3 3l5.7-5.7a4.5 4.5 0 0 0 6-6L14 13l-3-3Z"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
  };
  const ic = (n, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[n] || IC.game}</svg>`;
  const S = { open: false, data: null, err: null, busy: "", confirm: null, msg: null, lastFocus: null,
    tab: "jogo", vdata: null, verr: null, vkind: "short", job: null, poll: null, vconfirm: null };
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
        ? "O Modo Jogo da v1.3 ainda não está neste build (404). Atualize o FreeCode e tente de novo."
        : `O servidor respondeu ${res.status}. Tente de novo.`));
      e.status = res.status; e.data = data; throw e;
    }
    return data ?? {};
  }

  async function load() {
    try { S.data = await api("/api/v13/game/status"); S.err = null; }
    catch (e) { S.err = e.message; }
    try { S.vdata = await api("/api/v13/video/status"); S.verr = null; }
    catch (e) { S.verr = e.message; }
    render();
  }

  function videoBody() {
    if (S.verr) return `<div class="v13-problem">${ic("alert", "sm")}<div><b>Ops</b><p>${esc(S.verr)}</p></div></div>`;
    if (!S.vdata) return `<p class="v13-loading">Procurando o ffmpeg neste PC…</p>`;
    const v = obj(S.vdata);
    const kinds = arr(v.kinds).map((k) => `
      <button type="button" class="v13-kind ${S.vkind === k.id ? "on" : ""}" data-kind="${esc(k.id)}">
        <b>${esc(k.title)}</b><span>${esc(k.desc)}</span>
      </button>`).join("");
    const ffmpegBox = v.ffmpeg
      ? `<p class="v13-detect"><span>✅ ffmpeg pronto</span><span>Voz: ${esc(v.voice)}</span><span>Saída: ${esc(v.outputDir)}</span></p>`
      : `<div class="v13-problem">${ic("alert", "sm")}<div><b>Falta o ffmpeg (o motor do vídeo)</b>
         <p>${esc(obj(v.install).guide || "")}</p><code class="v13-code">${esc(obj(v.install).commandLine || "")}</code>
         ${S.vconfirm ? `<div class="v13-row" style="margin-top:10px">
           <button type="button" class="v13-btn primary" data-vact="install-yes">Aprovar e instalar</button>
           <button type="button" class="v13-btn" data-vact="install-no">Cancelar</button></div>`
         : `<div class="v13-row" style="margin-top:10px"><button type="button" class="v13-btn primary" data-vact="install">Instalar o ffmpeg guiado</button>
           <button type="button" class="v13-btn" data-vact="ffmpeg-procurar">Procurar ffmpeg.exe</button>
           <button type="button" class="v13-btn" data-vact="ffmpeg-rever">Já instalei, procurar de novo</button></div>
           <p>Não precisa fechar e reabrir o FreeCode: ele procura de novo a cada uso.</p>`}
         </div></div>`;
    const editFields = S.vkind === "editar" ? `
      <label class="v13-label">Caminho do vídeo (um por linha pra juntar vários)
        <textarea id="v13-files" rows="3" placeholder="C:\\Videos\\meu-video.mp4"></textarea></label>
      <div class="v13-row">
        <label class="v13-label grow">Cortar do segundo<input id="v13-start" type="number" min="0" step="0.5" value="0"></label>
        <label class="v13-label grow">Até o segundo (0 = fim)<input id="v13-end" type="number" min="0" step="0.5" value="0"></label>
        <label class="v13-label grow">Resolução
          <select id="v13-res"><option value="">Original</option><option value="1080x1920">Vertical 1080x1920</option>
          <option value="1920x1080">Horizontal 1920x1080</option><option value="1280x720">720p</option></select></label>
        <label class="v13-label grow">Formato
          <select id="v13-format"><option value="mp4">MP4</option><option value="webm">WebM</option><option value="mov">MOV</option></select></label>
      </div>
      <label class="v13-label">Legenda palavra por palavra (opcional)
        <textarea id="v13-caption" rows="2" placeholder="Texto que aparece como legenda no vídeo"></textarea></label>`
    : `
      <label class="v13-label">Tema do vídeo
        <input id="v13-theme" type="text" placeholder="Ex.: 3 truques do Roblox que ninguém conhece"></label>
      <label class="v13-label">Roteiro (pode deixar vazio: monto um modelo pelo tema; ou peça um roteiro melhor no chat)
        <textarea id="v13-script" rows="5" placeholder="Uma frase por linha. A narração e a legenda palavra por palavra saem daqui."></textarea></label>`;
    const job = S.job;
    const jobBox = job ? `
      <div class="v13-job">
        <div class="v13-row"><b>${esc(job.title)}</b><span class="v13-pill ${job.status === "pronto" ? "ok" : ""}">${esc(job.status)}</span>
        ${job.status === "rodando" ? `<button type="button" class="v13-btn" data-vact="cancel">Cancelar</button>` : ""}</div>
        <div class="v13-bar"><div style="width:${Number(job.progress) || 0}%"></div></div>
        <p class="v13-tools">${esc(job.step || "")}${job.voice ? " · Voz: " + esc(job.voice) : ""}${job.duration ? " · " + Number(job.duration).toFixed(1) + "s" : ""}</p>
        ${job.error ? `<div class="v13-problem">${ic("alert", "sm")}<div><b>Deu erro</b><p>${esc(job.error)}</p>${job.errorDetail ? `<details><summary>ver detalhe</summary><pre>${esc(job.errorDetail)}</pre></details>` : ""}</div></div>` : ""}
        ${job.status === "pronto" && job.output ? `
          <video class="v13-preview" controls preload="metadata" src="/api/v13/video/file?name=${encodeURIComponent(String(job.output).split(/[\\/]/).pop())}"></video>
          <p class="v13-tools">Arquivo: <code>${esc(job.output)}</code>${job.thumb ? `<br>Thumbnail: <code>${esc(job.thumb)}</code>` : ""}${job.srt ? `<br>Legenda .srt: <code>${esc(job.srt)}</code>` : ""}</p>` : ""}
      </div>` : "";
    const prompts = arr(v.prompts).map((p) =>
      `<button type="button" class="v13-prompt" data-prompt="${esc(p.text)}">${ic("play", "sm")}${esc(p.title)}</button>`).join("");
    return `${S.msg ? `<div class="v13-msg ${S.msg.ok ? "ok" : "err"}">${esc(S.msg.text)}</div>` : ""}
      ${ffmpegBox}
      <div class="v13-kinds">${kinds}</div>
      <label class="v13-label">Título do vídeo<input id="v13-title" type="text" placeholder="Ex.: Meu primeiro Short"></label>
      ${editFields}
      <div class="v13-row" style="margin-top:14px">
        <button type="button" class="v13-btn primary big" data-vact="generate" ${job && job.status === "rodando" ? "disabled" : ""}>
          ${ic("play", "sm")} ${job && job.status === "rodando" ? "Gerando…" : "Gerar vídeo"}</button>
      </div>
      ${jobBox}
      <div class="v13-prompts"><span>Quer um roteiro melhor? Peça pra IA no chat:</span>
      <div class="v13-row wrap">${prompts}</div></div>
      <p class="v13-tools" style="margin-top:14px">Parte honesta: é um gerador guiado por código, não um editor visual completo. A legenda usa os tempos do roteiro (aproximação), e a qualidade da voz depende do TTS disponível.</p>`;
  }

  async function vact(action) {
    if (action === "install") {
      try { await api("/api/v13/video/install-ffmpeg", { approved: false }); }
      catch (e) { if (e.data && e.data.needsApproval) { S.vconfirm = true; return render(); } S.msg = { ok: false, text: e.message }; return render(); }
      return;
    }
    if (action === "install-no") { S.vconfirm = null; return render(); }
    if (action === "install-yes") {
      S.vconfirm = null; S.msg = { ok: true, text: "Instalando o ffmpeg… pode demorar um pouco." }; render();
      try {
        const r = await api("/api/v13/video/install-ffmpeg", { approved: true });
        S.msg = { ok: !!r.ok, text: r.message || r.error || "Pronto." };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      return load();
    }
    if (action === "ffmpeg-rever") return load();
    if (action === "ffmpeg-procurar") {
      S.msg = { ok: true, text: "Abrindo o seletor de arquivo…" }; render();
      try {
        const r = await api("/api/ffmpeg/procurar", { caminho: "" });
        S.msg = { ok: true, text: r.message || "ffmpeg pronto!" };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      return load();
    }
    if (action === "cancel" && S.job) {
      try { await api("/api/v13/video/cancel", { id: S.job.id }); } catch {}
      return;
    }
    if (action === "generate") {
      const val = (id) => { const el = $(id); return el ? el.value.trim() : ""; };
      const res = val("v13-res").split("x");
      const body = {
        kind: S.vkind, title: val("v13-title"), theme: val("v13-theme"), script: val("v13-script"),
        files: val("v13-files").split("\n").map((x) => x.trim()).filter(Boolean),
        start: Number(val("v13-start")) || 0, end: Number(val("v13-end")) || 0,
        caption: val("v13-caption"), format: val("v13-format") || "mp4",
        width: Number(res[0]) || 0, height: Number(res[1]) || 0,
      };
      try {
        const r = await api("/api/v13/video/generate", body);
        S.job = r.job; S.msg = null; render();
        clearInterval(S.poll);
        S.poll = setInterval(async () => {
          try {
            const jr = await api("/api/v13/video/job?id=" + encodeURIComponent(S.job.id));
            S.job = jr.job;
            if (S.job.status !== "rodando") clearInterval(S.poll);
            if (S.open && S.tab === "video") render();
          } catch { clearInterval(S.poll); }
        }, 900);
      } catch (e) { S.msg = { ok: false, text: e.message }; render(); }
    }
  }

  function statusPill(t) {
    if (t.connected) return `<span class="v13-pill ok">${ic("check", "sm")} Conectado!</span>`;
    if (t.configured) return `<span class="v13-pill warn">Configurado, não conectado</span>`;
    if (!t.installed) return `<span class="v13-pill">Não instalado</span>`;
    if (!t.open) return `<span class="v13-pill warn">Instalado, fechado</span>`;
    return `<span class="v13-pill warn">Aberto, falta conectar</span>`;
  }

  function card(key, t, prompts) {
    const isRoblox = key === "roblox";
    const title = isRoblox ? "Roblox Studio" : "Blender";
    const sub = isRoblox
      ? "A IA mexe direto no seu jogo aberto: cria blocos, scripts, moedas, obby."
      : "A IA cria modelos 3D dentro do Blender: espada, personagem, casinha.";
    const steps = arr(t.steps).map((s, i) => `<li><span class="v13-step-n">${i + 1}</span><span>${esc(s)}</span></li>`).join("");
    const problems = arr(t.problems).map((p) => `
      <div class="v13-problem">${ic("alert", "sm")}<div><b>${esc(p.title)}</b><p>${esc(p.fix)}</p></div></div>`).join("");
    const tools = arr(t.tools);
    const promptBtns = arr(prompts).map((p) =>
      `<button type="button" class="v13-prompt" data-prompt="${esc(p.text)}">${ic("play", "sm")}${esc(p.title)}</button>`).join("");
    const confirm = S.confirm && S.confirm.key === key ? `
      <div class="v13-confirm">
        <b>${ic("shield", "sm")} Antes de rodar, confira o comando</b>
        <p>É este comando exato que vai rodar no seu PC. Só continua se você aprovar.</p>
        <code>${esc(S.confirm.commandLine)}</code>
        ${S.confirm.source ? `<a href="${esc(S.confirm.source)}" target="_blank" rel="noreferrer">Fonte oficial ${ic("ext", "sm")}</a>` : ""}
        <div class="v13-row">
          <button type="button" class="v13-btn primary" data-act="confirm-yes" data-key="${key}">Aprovar e conectar</button>
          <button type="button" class="v13-btn" data-act="confirm-no">Cancelar</button>
        </div>
      </div>` : "";
    const addonConfirm = !isRoblox && S.confirm && S.confirm.key === "addon" ? `
      <div class="v13-confirm">
        <b>${ic("shield", "sm")} Instalar a ponte (addon) do Blender</b>
        <p>Comando oficial do projeto MCP for Blender. Ele só copia o addon pra pasta do Blender.</p>
        <code>${esc(S.confirm.commandLine)}</code>
        <a href="https://github.com/ahujasid/mcp-for-blender" target="_blank" rel="noreferrer">Fonte do projeto ${ic("ext", "sm")}</a>
        <div class="v13-row">
          <button type="button" class="v13-btn primary" data-act="addon-yes">Aprovar e instalar addon</button>
          <button type="button" class="v13-btn" data-act="confirm-no">Cancelar</button>
        </div>
      </div>` : "";
    return `<section class="v13-card" data-card="${key}">
      <div class="v13-card-head">
        <span class="v13-card-ic">${ic(isRoblox ? "blocks" : "cube")}</span>
        <div class="v13-card-title"><h3>${title}</h3><p>${sub}</p></div>
        ${statusPill(t)}
      </div>
      <div class="v13-detect">
        <span>${t.installed ? "✅ Instalado" : "⬜ Não instalado"}</span>
        <span>${t.open ? "✅ Aberto agora" : "⬜ Fechado"}</span>
        ${isRoblox ? "" : `<span>${t.addonListening ? "✅ Ponte ligada" : "⬜ Ponte desligada"}</span>`}
        <span>${t.configured ? "✅ Configurado no FreeCode" : "⬜ Não configurado"}</span>
      </div>
      ${problems}
      <ol class="v13-steps">${steps}</ol>
      ${confirm}${addonConfirm}
      <div class="v13-row">
        <button type="button" class="v13-btn primary big" data-act="connect" data-key="${key}" ${S.busy ? "disabled" : ""}>
          ${ic("plug", "sm")} ${S.busy === key ? "Conectando…" : t.connected ? "Testar conexão de novo" : `Conectar ao ${title}`}
        </button>
        ${isRoblox ? "" : `<button type="button" class="v13-btn" data-act="addon" ${S.busy ? "disabled" : ""}>${ic("wrench", "sm")} ${S.busy === "addon" ? "Instalando…" : "Instalar o addon do Blender"}</button>`}
      </div>
      ${t.connected && tools.length ? `<p class="v13-tools"><b>Ferramentas prontas (${tools.length}):</b> ${esc(tools.slice(0, 14).join(", "))}${tools.length > 14 ? "…" : ""}</p>` : ""}
      <div class="v13-prompts"><span>Comece com 1 clique:</span><div class="v13-row wrap">${promptBtns}</div></div>
    </section>`;
  }

  function render() {
    const root = $("v13-root");
    if (!root || !S.open) return;
    const d = obj(S.data);
    const tabs = `<div class="v13-tabs" role="tablist">
      <button type="button" role="tab" class="v13-tab ${S.tab === "jogo" ? "on" : ""}" data-tab="jogo">${ic("game", "sm")} Fazer jogo</button>
      <button type="button" role="tab" class="v13-tab ${S.tab === "video" ? "on" : ""}" data-tab="video">${ic("video", "sm")} Fazer vídeo</button>
    </div>`;
    const gameBody = S.err
      ? `<div class="v13-problem">${ic("alert", "sm")}<div><b>Ops</b><p>${esc(S.err)}</p></div></div>`
      : !S.data
        ? `<p class="v13-loading">Procurando o Roblox Studio e o Blender neste PC…</p>`
        : `${S.msg ? `<div class="v13-msg ${S.msg.ok ? "ok" : "err"}">${esc(S.msg.text)}</div>` : ""}
           <div class="v13-grid">
             ${card("roblox", obj(d.roblox), obj(d.prompts).roblox)}
             ${card("blender", obj(d.blender), obj(d.prompts).blender)}
           </div>
           <section class="v13-flow">
             <h3>Como os dois trabalham juntos</h3>
             <p><b>Blender</b> cria o modelo → exporta <b>FBX</b> → importa no <b>Roblox Studio</b> → a IA escreve o <b>script</b> do jogo → você aperta <b>Play</b> pra testar.</p>
             <ol class="v13-steps">${arr(d.checklist).map((c) => `<li><span>${esc(c)}</span></li>`).join("")}</ol>
           </section>`;
    root.innerHTML = `<div class="v13-back" role="dialog" aria-modal="true" aria-label="Fazer jogo">
      <div class="v13-panel">
        <div class="v13-head">
          <div class="v13-head-main">
            <div class="v13-title">${ic("game")} Fazer jogo <span class="v13-ver">v1.3 Modo Jogo</span></div>
            <p class="v13-sub">Conecte o Roblox Studio e o Blender em 1 clique, com passo a passo bem simples. A IA passa a mexer direto no seu jogo e nos seus modelos.</p>
          </div>
          <button type="button" class="v13-btn" data-act="refresh" title="Procurar de novo">${ic("refresh", "sm")} Atualizar</button>
          <button type="button" class="v13-icon-btn" data-act="close" aria-label="Fechar">${ic("x")}</button>
        </div>
        <div class="v13-body">${tabs}${S.tab === "video" ? videoBody() : gameBody}</div>
      </div>
    </div>`;
    root.querySelector(".v13-back").addEventListener("mousedown", (e) => { if (e.target.classList.contains("v13-back")) close(); });
    root.querySelectorAll("[data-act]").forEach((b) => b.addEventListener("click", () => act(b.dataset.act, b.dataset.key)));
    root.querySelectorAll("[data-tab]").forEach((b) => b.addEventListener("click", () => { S.tab = b.dataset.tab; S.msg = null; render(); }));
    root.querySelectorAll("[data-kind]").forEach((b) => b.addEventListener("click", () => { S.vkind = b.dataset.kind; render(); }));
    root.querySelectorAll("[data-vact]").forEach((b) => b.addEventListener("click", () => vact(b.dataset.vact)));
    root.querySelectorAll("[data-prompt]").forEach((b) => b.addEventListener("click", () => {
      close();
      if (window.fcSendMessage) window.fcSendMessage(b.dataset.prompt);
    }));
  }

  async function act(action, key) {
    if (action === "close") return close();
    if (action === "refresh") { S.msg = null; return load(); }
    if (action === "confirm-no") { S.confirm = null; return render(); }
    if (action === "connect") {
      const target = key === "roblox" ? "roblox-studio" : "blender";
      try {
        await api("/api/v13/game/connect", { target, approved: false });
      } catch (e) {
        if (e.data && e.data.needsApproval) {
          S.confirm = { key, commandLine: e.data.commandLine, source: e.data.source };
          return render();
        }
        S.msg = { ok: false, text: e.message }; return render();
      }
      return;
    }
    if (action === "confirm-yes") {
      const target = key === "roblox" ? "roblox-studio" : "blender";
      S.busy = key; S.confirm = null; render();
      try {
        const r = await api("/api/v13/game/connect", { target, approved: true });
        if (r.status) S.data = r.status;
        S.msg = r.ok
          ? { ok: true, text: "Conectado! Agora é só pedir no chat — ou clicar num começo pronto aqui embaixo." }
          : { ok: false, text: "Ainda não conectou: " + (r.error || "confira os avisos do cartão e tente de novo.") };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      S.busy = ""; return render();
    }
    if (action === "addon") {
      try { await api("/api/v13/game/blender-addon", { approved: false }); }
      catch (e) {
        if (e.data && e.data.needsApproval) { S.confirm = { key: "addon", commandLine: e.data.commandLine }; return render(); }
        S.msg = { ok: false, text: e.message }; return render();
      }
      return;
    }
    if (action === "addon-yes") {
      S.busy = "addon"; S.confirm = null; render();
      try {
        const r = await api("/api/v13/game/blender-addon", { approved: true });
        if (r.status) S.data = r.status;
        S.msg = { ok: !!r.ok, text: r.message || r.error || "Pronto." };
      } catch (e) { S.msg = { ok: false, text: e.message }; }
      S.busy = ""; return render();
    }
  }

  function open() {
    if (!$("v13-root")) { const r = document.createElement("div"); r.id = "v13-root"; document.body.appendChild(r); }
    S.open = true; S.lastFocus = document.activeElement;
    render(); load();
  }
  function close() {
    S.open = false;
    const root = $("v13-root"); if (root) root.innerHTML = "";
    if (S.lastFocus && S.lastFocus.focus) S.lastFocus.focus();
  }
  document.addEventListener("keydown", (e) => { if (e.key === "Escape" && S.open) close(); });

  function paintSidebar() {
    if ($("v13-nav")) return true;
    const anchor = $("v12-nav") || $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v13-nav"; nav.setAttribute("aria-label", "FreeCode v1.3 Modo Jogo");
    const btn = document.createElement("button");
    btn.type = "button"; btn.id = "side-v13-jogo"; btn.className = "side-btn v13-nav";
    btn.title = "Fazer jogo: conectar Roblox Studio e Blender fácil";
    btn.innerHTML = `${ic("game")}<span>Fazer jogo</span>`;
    btn.onclick = () => (S.open ? close() : open());
    nav.appendChild(btn);
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    /* botão grande também na tela inicial (hero) */
    const hero = $("hero");
    if (hero && !$("hero-jogo-btn")) {
      const hb = document.createElement("button");
      hb.type = "button"; hb.id = "hero-jogo-btn"; hb.className = "v13-hero-btn";
      hb.innerHTML = `${ic("game", "sm")} Fazer jogo no Roblox + Blender`;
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
  window.fcV13 = { open, close, refresh: load, openVideo: () => { S.tab = "video"; open(); } };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
