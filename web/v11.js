"use strict";
/* FreeCode v1.1 — Loja de MCPs + setup de MCPs da primeira abertura
   (arquivo próprio, no padrão do v10.js: overlay próprio, navegação
   injetada na sidebar, sem editar o resto do app além do /mcps):
   - Loja de MCPs: busca, categorias, cartões com comando exato, fonte,
     requisitos (ok/faltando + guia), status e ferramentas testadas;
     Instalar/Ativar/Desativar/Remover/Testar, sempre confirmando o
     COMANDO EXATO que vai rodar no PC antes de instalar/ativar.
   - Adicionar personalizado: colar comando ou JSON, importar de
     arquivo, prévia validada pelo backend e confirmação.
   - Setup da primeira abertura: depois da tela de língua, "Quer já vir
     com algum MCP?" (Nenhum / REA / Ghidra / REA + Ghidra + outros do
     catálogo marcáveis), sem travar — Pular/Continuar mesmo faltando
     requisito. Com FREECODE_FAST_SETUP (fastSetup) não bloqueia nada.
   Contrato com o backend v1.1 (404 = build sem a rota: aviso claro,
   nada trava): GET /api/v11/mcp/catalog, POST /api/v11/mcp/install,
   /toggle, /remove, /test, /import, /import/apply,
   POST /api/v11/setup/mcps; /api/state traz setupDone/mcpSetupDone.
   Ícones SVG traço 1.7, sem emoji, branco/preto/cinza. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "A Loja de MCPs da v1.1 ainda não está neste build (o servidor respondeu 404 nessa rota). Atualize o FreeCode e tente de novo — o resto do app segue normal.";
  const arr = (v) => (Array.isArray(v) ? v : []);
  const obj = (v) => (v && typeof v === "object" && !Array.isArray(v) ? v : {});

  /* Ícones SVG inline, traço 1.7 (ver .v11-* svg.ic no v11.css) */
  const IC = {
    plug: '<path d="M9 2v6"/><path d="M15 2v6"/><path d="M5 8h14v3a7 7 0 0 1-14 0Z"/><path d="M12 18v4"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    pause: '<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    terminal: '<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>',
    wrench: '<path d="M14.7 6.3a4.5 4.5 0 0 0-6 6L3 18a2.1 2.1 0 0 0 3 3l5.7-5.7a4.5 4.5 0 0 0 6-6L14 13l-3-3Z"/>',
    cpu: '<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v2"/><path d="M15 2v2"/><path d="M9 20v2"/><path d="M15 20v2"/><path d="M2 9h2"/><path d="M2 15h2"/><path d="M20 9h2"/><path d="M20 15h2"/>',
    eye: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
    ban: '<circle cx="12" cy="12" r="10"/><path d="m4.9 4.9 14.2 14.2"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado ---------------- */
  const S = {
    open: false,          // loja aberta no overlay
    entries: [],          // catálogo (GET /api/v11/mcp/catalog)
    installed: [],        // instalados do mesmo GET
    catalogErr: null,     // erro da última carga (404 etc.)
    query: "",
    category: "",
    lastFocus: null,
    importPreview: null,  // {servers:[...]} da prévia validada
    setupState: null,     // {setupDone, mcpSetupDone, fastSetup} do /api/state
    setupAnswered: false, // já respondeu o setup de MCPs nesta sessão
    setupOpen: false,
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };

  /* ---------------- API (contrato v1.1; 404 = build sem a rota) ---------------- */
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
    return data ?? {};
  }
  const errMsg = (e) => (e && e.message) || "Algo deu errado. Tente de novo.";
  const safeUrl = (u) => (/^https?:\/\/[^\s"'<>]+$/i.test(String(u || "").trim()) ? String(u).trim() : "");

  /* comando exato como vai rodar: command + args (arg com espaço entre aspas) */
  function cmdLine(command, args) {
    const parts = [String(command || "").trim()].filter(Boolean);
    arr(args).forEach((a) => {
      const s = String(a);
      parts.push(/[\s"]/.test(s) ? '"' + s.replace(/"/g, '\\"') + '"' : s);
    });
    return parts.join(" ");
  }
  const toolLabel = (t) => (typeof t === "string" ? t : String(obj(t).name || obj(t).id || "")).trim();
  const toolLabels = (tools) => arr(tools).map(toolLabel).filter(Boolean);

  /* ---------------- utilidades de tela ---------------- */
  function toast(msg, isErr = false) {
    let box = document.querySelector(".v11-toasts");
    if (!box) { box = document.createElement("div"); box.className = "v11-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "v11-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 8000 : 4500);
  }
  const loadingHtml = (label = "Carregando…") =>
    `<div class="v10-loading"><span class="spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;
  function busy(btn, on, label) {
    if (!btn) return;
    if (on) { btn.dataset.v11Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.v11Html) btn.innerHTML = btn.dataset.v11Html; }
  }
  function trapFocus(container, e) {
    if (e.key !== "Tab") return;
    const els = [...container.querySelectorAll('button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])')]
      .filter((el) => el.offsetParent !== null || el === document.activeElement);
    if (!els.length) return;
    const first = els[0], last = els[els.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }
  /* modal genérico: resolve com o id do botão ou null (Esc/fundo) */
  function modal({ title, iconName = "info", sub = "", bodyHtml = "", actions = [{ id: "ok", label: "Fechar", primary: true }], onMount = null }) {
    return new Promise((resolve) => {
      const back = document.createElement("div");
      back.className = "v11-modal-back";
      back.innerHTML = `<div class="v11-modal" role="dialog" aria-modal="true" aria-label="${esc(title)}">
        <h3>${ic(iconName)}<span>${esc(title)}</span></h3>
        ${sub ? `<p class="v11-modal-sub">${esc(sub)}</p>` : ""}
        <div class="v11-modal-body">${bodyHtml}</div>
        <div class="v11-modal-foot"></div></div>`;
      const foot = back.querySelector(".v11-modal-foot");
      const prevFocus = document.activeElement;
      let done = false;
      const close = (val) => { if (done) return; done = true; back.remove(); document.removeEventListener("keydown", onKey, true); prevFocus?.focus?.(); resolve(val); };
      actions.forEach((a) => {
        const b = document.createElement("button");
        b.type = "button"; b.className = "v10-btn" + (a.primary ? " primary" : "") + (a.danger ? " danger" : "");
        b.innerHTML = `${a.icon ? ic(a.icon, "sm") : ""}<span>${esc(a.label)}</span>`;
        b.dataset.act = a.id;
        if (a.disabled) b.disabled = true;
        b.onclick = () => { if (a.onClick) { const r = a.onClick(back, close); if (r === false) return; } else close(a.id); };
        foot.appendChild(b);
      });
      const onKey = (e) => {
        if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); close(null); }
        else trapFocus(back, e);
      };
      document.addEventListener("keydown", onKey, true);
      back.addEventListener("mousedown", (e) => { if (e.target === back) close(null); });
      document.body.appendChild(back);
      if (onMount) onMount(back, close);
      const first = back.querySelector("input, textarea, select") || foot.querySelector(".primary:not([disabled])") || foot.querySelector("button:not([disabled])");
      setTimeout(() => first?.focus(), 30);
    });
  }

  /* ---------------- catálogo: dados e status ---------------- */
  async function loadCatalog() {
    const data = obj(await api("/api/v11/mcp/catalog"));
    S.entries = arr(data.entries).map((e) => obj(e));
    S.installed = arr(data.installed).map((e) => obj(e));
    S.catalogErr = null;
    paintNavBadge();
    return data;
  }
  async function catalogOrWarn() {
    try { await loadCatalog(); return null; }
    catch (e) { S.catalogErr = e; return e; }
  }
  const installedFor = (entry) =>
    S.installed.find((i) => (i.catalogId && i.catalogId === entry.id) || i.name === entry.id) || null;
  const missingReqs = (entry) => arr(entry.requirements).filter((r) => !obj(r).ok);
  const isSetupEntry = (entry) =>
    entry.id === "rea" || entry.id === "ghidra" || !!entry.setupChoice;

  /* status do cartão: ícone + texto + padrão, nunca só cor */
  function statusFor(entry, inst) {
    if (!inst) return { key: "not-installed", label: "Não instalado", cls: "", icon: "download" };
    if (inst.disabled) return { key: "disabled", label: "Desativado", cls: "warn", icon: "pause" };
    if (inst.error) return { key: "error", label: "Erro", cls: "bad", icon: "alert" };
    if (entry && missingReqs(entry).length)
      return { key: "missing", label: "Faltando requisito", cls: "warn", icon: "alert" };
    if (inst.running) return { key: "running", label: "Rodando", cls: "ok", icon: "check" };
    return { key: "installed", label: "Instalado", cls: "ok", icon: "check" };
  }
  function requirementsHtml(entry) {
    const reqs = arr(entry.requirements).map((r) => obj(r));
    if (!reqs.length) return "";
    return `<div>
      <span class="v11-cmd-label">Requisitos</span>
      <div class="v11-reqs" style="margin-top:7px">${reqs.map((r) => {
        const url = safeUrl(r.url);
        return `<div class="v11-req ${r.ok ? "ok" : "missing"}">${ic(r.ok ? "check" : "alert", "sm")}<span>
          <b>${esc(r.label || r.id || "Requisito")}</b> — ${r.ok ? "ok neste PC" : "faltando neste PC"}
          ${r.detail ? `<small>${esc(r.detail)}</small>` : ""}
          ${!r.ok && r.guide ? `<small>${esc(r.guide)}</small>` : ""}
          ${url ? `<small><a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${esc(url)}</a></small>` : ""}
        </span></div>`;
      }).join("")}</div></div>`;
  }
  function toolsHtml(tools) {
    const labels = toolLabels(tools);
    if (!labels.length) return "";
    return `<div><span class="v11-cmd-label">Ferramentas (${labels.length})</span>
      <div class="v11-tools" style="margin-top:7px">${labels.map((t) =>
        `<span class="v10-chip">${ic("wrench", "sm")}<span>${esc(t)}</span></span>`).join("")}</div></div>`;
  }
  function sourceHtml(source, note) {
    const url = safeUrl(source);
    const parts = [];
    if (source) parts.push(`<b>Fonte:</b> ${url
      ? `<a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${esc(source)}</a>`
      : esc(source)}`);
    if (note) parts.push(esc(note));
    return parts.length ? `<p class="v11-meta">${parts.join("<br>")}</p>` : "";
  }
  function envKeysHtml(envKeys) {
    const keys = arr(envKeys).map(String).filter(Boolean);
    if (!keys.length) return "";
    return `<p class="v11-meta">${ic("key", "sm")} Precisa de chave: ${keys.map((k) => `<b>${esc(k)}</b>`).join(", ")}
      — você coloca na hora de instalar; depois de salva ela não aparece mais na tela.</p>`;
  }

  function cardHtml(entry) {
    const inst = installedFor(entry);
    const st = statusFor(entry, inst);
    const cmd = cmdLine(entry.command, entry.args);
    const tools = inst ? inst.tools : [];
    return `<article class="v11-card ${st.key}" data-card="${esc(entry.id)}">
      <div class="v11-card-head">
        <h3>${ic("plug")}<span>${esc(entry.name || entry.id)}</span></h3>
        <span class="v10-chip ${st.cls}">${ic(st.icon, "sm")}<span>${esc(st.label)}</span></span>
      </div>
      ${entry.category ? `<p class="v11-meta"><b>Categoria:</b> ${esc(entry.category)}</p>` : ""}
      ${entry.desc ? `<p class="v11-desc">${esc(entry.desc)}</p>` : ""}
      <div><span class="v11-cmd-label">Comando exato que roda no PC</span>
        <pre class="v11-cmd" style="margin-top:6px">${esc(cmd || "(sem comando no catálogo)")}</pre></div>
      ${sourceHtml(entry.source, entry.note)}
      ${envKeysHtml(entry.envKeys)}
      ${requirementsHtml(entry)}
      ${inst && inst.error ? `<div class="v11-error-line">${ic("alert", "sm")}<span><b>Erro:</b> ${esc(inst.error)}</span></div>` : ""}
      ${toolsHtml(tools)}
      <div class="v11-actions">
        ${!inst ? `<button type="button" class="v10-btn primary small" data-act="install" data-id="${esc(entry.id)}">${ic("download", "sm")}<span>Instalar</span></button>` : ""}
        ${inst && inst.disabled ? `<button type="button" class="v10-btn primary small" data-act="enable" data-id="${esc(entry.id)}" data-name="${esc(inst.name)}">${ic("play", "sm")}<span>Ativar</span></button>` : ""}
        ${inst && !inst.disabled ? `<button type="button" class="v10-btn small" data-act="disable" data-name="${esc(inst.name)}">${ic("pause", "sm")}<span>Desativar</span></button>` : ""}
        ${inst ? `<button type="button" class="v10-btn small" data-act="test" data-name="${esc(inst.name)}">${ic("eye", "sm")}<span>Testar</span></button>` : ""}
        ${inst && missingReqs(entry).length ? `<button type="button" class="v10-btn small" data-act="recheck">${ic("refresh", "sm")}<span>Verificar de novo</span></button>` : ""}
        ${inst ? `<button type="button" class="v10-btn small danger" data-act="remove" data-name="${esc(inst.name)}">${ic("trash", "sm")}<span>Remover</span></button>` : ""}
      </div>
    </article>`;
  }
  /* instalado que não está no catálogo (personalizado/importado) */
  function customCardHtml(inst) {
    const st = statusFor(null, inst);
    const cmd = cmdLine(inst.command, inst.args);
    return `<article class="v11-card ${st.key}" data-card="custom:${esc(inst.name)}">
      <div class="v11-card-head">
        <h3>${ic("terminal")}<span>${esc(inst.name)}</span></h3>
        <span class="v10-chip ${st.cls}">${ic(st.icon, "sm")}<span>${esc(st.label)}</span></span>
        <span class="v10-chip">${ic("plus", "sm")}<span>personalizado</span></span>
      </div>
      <div><span class="v11-cmd-label">Comando exato que roda no PC</span>
        <pre class="v11-cmd" style="margin-top:6px">${esc(cmd || "(sem comando)")}</pre></div>
      ${envKeysHtml(inst.envKeys)}
      ${inst.error ? `<div class="v11-error-line">${ic("alert", "sm")}<span><b>Erro:</b> ${esc(inst.error)}</span></div>` : ""}
      ${toolsHtml(inst.tools)}
      <div class="v11-actions">
        ${inst.disabled ? `<button type="button" class="v10-btn primary small" data-act="enable" data-name="${esc(inst.name)}">${ic("play", "sm")}<span>Ativar</span></button>`
          : `<button type="button" class="v10-btn small" data-act="disable" data-name="${esc(inst.name)}">${ic("pause", "sm")}<span>Desativar</span></button>`}
        <button type="button" class="v10-btn small" data-act="test" data-name="${esc(inst.name)}">${ic("eye", "sm")}<span>Testar</span></button>
        <button type="button" class="v10-btn small danger" data-act="remove" data-name="${esc(inst.name)}">${ic("trash", "sm")}<span>Remover</span></button>
      </div>
    </article>`;
  }
  const customInstalled = () =>
    S.installed.filter((i) => !S.entries.some((e) => installedFor(e) === i));

  /* ---------------- overlay da loja ---------------- */
  function rootEl() {
    let r = $("v11-root");
    if (!r) { r = document.createElement("div"); r.id = "v11-root"; document.body.appendChild(r); }
    return r;
  }
  function open() {
    if (S.open) { const b = rootEl().querySelector(".v11-body"); if (b) renderStore(b); return; }
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    S.open = true;
    S.lastFocus = document.activeElement;
    rootEl().innerHTML = `
      <div class="v11-back">
        <section class="v11-panel" role="dialog" aria-modal="true" aria-label="Loja de MCPs">
          <div class="v11-head">
            <div class="v11-head-main">
              <div class="v11-title">${ic("plug")}<span>Loja de MCPs</span><span class="v11-ver">v1.1</span></div>
              <div class="v11-sub">MCPs dão ferramentas novas pra IA (arquivos, web, engenharia reversa…).
                Cada um roda um <b>comando local no seu PC</b> — por isso instalar/ativar sempre mostra o
                comando exato e pede sua confirmação, e cada ferramenta pede aprovação antes de rodar.</div>
            </div>
            <button type="button" class="icon-btn" data-v11-close title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
          </div>
          <div class="v11-body">${loadingHtml("Carregando o catálogo de MCPs…")}</div>
        </section>
      </div>`;
    const back = rootEl().querySelector(".v11-back");
    const body = rootEl().querySelector(".v11-body");
    back.querySelector("[data-v11-close]").onclick = close;
    back.addEventListener("mousedown", (e) => { if (e.target === back) close(); });
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    paintNavActive();
    renderStore(body);
    setTimeout(() => back.querySelector("[data-v11-close]")?.focus(), 40);
  }
  function close() {
    S.open = false;
    rootEl().innerHTML = "";
    paintNavActive();
    S.lastFocus?.focus?.();
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && S.open && !document.querySelector(".v11-modal-back") && !S.setupOpen) close();
  });

  async function renderStore(body) {
    const err = await catalogOrWarn();
    if (!S.open) return;
    const cats = [...new Set(S.entries.map((e) => String(e.category || "")).filter(Boolean))];
    if (S.category && !cats.includes(S.category)) S.category = "";
    body.innerHTML = `
      ${err ? `<div class="v10-note warn" style="margin-bottom:16px" role="alert">${ic("alert")}<span>
        <b>Catálogo não carregou.</b> ${esc(errMsg(err))}
        A tela abre mesmo assim; as ações vão falhar até o backend responder.</span></div>` : ""}
      <div class="v11-toolbar">
        <div class="v11-search">${ic("search", "sm")}
          <input class="v10-input" type="search" data-role="search" autocomplete="off"
            placeholder="Buscar MCP por nome, categoria ou comando…" value="${esc(S.query)}"
            aria-label="Buscar MCP"></div>
        <button type="button" class="v10-btn" data-act="recheck">${ic("refresh", "sm")}<span>Verificar de novo</span></button>
      </div>
      ${cats.length ? `<div class="v11-cats" role="group" aria-label="Categorias">
        <button type="button" class="v11-cat" data-cat="" aria-pressed="${S.category === ""}">Todas</button>
        ${cats.map((c) => `<button type="button" class="v11-cat" data-cat="${esc(c)}"
          aria-pressed="${S.category === c}">${esc(c)}</button>`).join("")}
      </div>` : ""}
      <div data-role="grid"></div>
      <div class="v11-import">
        <h3>${ic("plus")}<span>Adicionar MCP personalizado</span></h3>
        <p class="v10-hint">Cole um <b>comando</b> (ex.: <code>npx -y @modelcontextprotocol/server-memory</code>)
          ou um <b>JSON</b> no formato que outros apps usam
          (<code>{"mcpServers":{"nome":{"command":"npx","args":["-y","pacote"]}}}</code>),
          ou importe de um arquivo. O FreeCode confere e mostra a prévia antes de instalar qualquer coisa.</p>
        <label class="v10-label" for="v11-import-text">Comando ou JSON</label>
        <textarea class="v10-textarea mono" id="v11-import-text" rows="5" spellcheck="false"
          placeholder="npx -y @modelcontextprotocol/server-memory&#10;— ou —&#10;{&quot;mcpServers&quot;:{&quot;memoria&quot;:{&quot;command&quot;:&quot;npx&quot;,&quot;args&quot;:[&quot;-y&quot;,&quot;@modelcontextprotocol/server-memory&quot;]}}}"></textarea>
        <div class="v11-file-row">
          <button type="button" class="v10-btn primary" data-act="import-preview">${ic("eye", "sm")}<span>Conferir prévia</span></button>
          <label class="v10-btn" for="v11-import-file" style="cursor:pointer">${ic("upload", "sm")}<span>Importar de arquivo</span></label>
          <input type="file" id="v11-import-file" accept=".json,.txt,.md,application/json,text/plain" class="hidden">
          <span class="v10-hint" style="margin:0" data-role="import-file-name"></span>
        </div>
        <div data-role="import-result"></div>
      </div>`;
    paintGrid(body);
    const search = body.querySelector('[data-role="search"]');
    search.addEventListener("input", () => { S.query = search.value; paintGrid(body); });
    body.querySelectorAll("[data-cat]").forEach((b) => {
      b.onclick = () => {
        S.category = b.dataset.cat;
        body.querySelectorAll("[data-cat]").forEach((x) =>
          x.setAttribute("aria-pressed", String(x.dataset.cat === S.category)));
        paintGrid(body);
      };
    });
    body.querySelector('[data-act="recheck"]').onclick = async (e) => {
      busy(e.currentTarget, true, "Verificando…");
      await renderStore(body);
      if (!S.catalogErr) toast("Catálogo e requisitos conferidos de novo.");
    };
    body.querySelector('[data-act="import-preview"]').onclick = (e) => importPreview(body, e.currentTarget);
    const fileInput = body.querySelector("#v11-import-file");
    fileInput.addEventListener("change", async () => {
      const file = fileInput.files && fileInput.files[0];
      if (!file) return;
      try {
        const text = await file.text();
        body.querySelector("#v11-import-text").value = text;
        body.querySelector('[data-role="import-file-name"]').textContent =
          `Arquivo lido: ${file.name} — confira a prévia antes de instalar.`;
        S.importPreview = null;
        body.querySelector('[data-role="import-result"]').innerHTML = "";
      } catch {
        toast("Não consegui ler esse arquivo. Tente um .json ou .txt.", true);
      }
      fileInput.value = "";
    });
  }
  function paintGrid(body) {
    const grid = body.querySelector('[data-role="grid"]');
    if (!grid) return;
    const q = S.query.trim().toLowerCase();
    const shown = S.entries.filter((e) => {
      if (S.category && String(e.category || "") !== S.category) return false;
      if (!q) return true;
      const hay = [e.id, e.name, e.desc, e.category, cmdLine(e.command, e.args)]
        .join(" ").toLowerCase();
      return hay.includes(q);
    });
    const customs = customInstalled().filter((i) =>
      !q || [i.name, cmdLine(i.command, i.args)].join(" ").toLowerCase().includes(q));
    let html = "";
    if (shown.length) html += `<div class="v11-grid">${shown.map(cardHtml).join("")}</div>`;
    else if (!S.catalogErr) html += `<div class="v10-empty" style="margin-top:16px">${ic("search")}
      <b>Nenhum MCP encontrado</b><p>Troque a busca ou a categoria — ou adicione um personalizado aqui embaixo.</p></div>`;
    if (customs.length) html += `
      <h3 class="v10-section-title" style="margin-top:26px">${ic("terminal", "sm")}<span>Seus MCPs personalizados</span></h3>
      <div class="v11-grid">${customs.map(customCardHtml).join("")}</div>`;
    grid.innerHTML = html;
    grid.querySelectorAll("[data-act]").forEach((btn) => {
      btn.onclick = () => storeAction(body, btn);
    });
  }
  async function refreshStore(body) {
    const err = await catalogOrWarn();
    if (err) toast(errMsg(err), true);
    paintGrid(body);
    const warn = body.querySelector(".v10-note.warn");
    if (!err && warn) renderStore(body);
  }

  /* ---------------- ações da loja ---------------- */
  const SECURITY_NOTE = `Um MCP roda um <b>comando local no seu PC</b>, com as suas permissões de usuário.
    Só instale de fonte que você reconhece. Depois de instalado, <b>cada ferramenta dele pede
    a sua aprovação</b> antes de rodar (a menos que o modo Sempre permitir esteja ligado).`;
  function confirmCommandHtml({ name, command, args, source, note, envKeys, extra = "" }) {
    const keys = arr(envKeys).map(String).filter(Boolean);
    return `
      <p class="v11-meta"><b>MCP:</b> ${esc(name)}</p>
      <div style="margin-top:10px"><span class="v11-cmd-label">Comando exato que vai rodar no seu PC</span>
        <pre class="v11-cmd" style="margin-top:6px">${esc(cmdLine(command, args) || "(sem comando)")}</pre></div>
      ${sourceHtml(source, note)}
      <div class="v10-note warn" style="margin-top:14px">${ic("shield")}<span>${SECURITY_NOTE}</span></div>
      ${keys.length ? `<div style="margin-top:6px">${keys.map((k) => `
        <label class="v10-label" for="v11-env-${esc(k)}">${esc(k)}</label>
        <input class="v10-input" type="password" id="v11-env-${esc(k)}" data-env-key="${esc(k)}"
          autocomplete="off" placeholder="Cole a chave aqui (fica só neste PC)">`).join("")}
        <p class="v10-hint">A chave fica salva só neste computador e <b>não aparece de novo na tela</b>
          depois de salva. Deixe vazio pra instalar sem chave (pode faltar requisito).</p></div>` : ""}
      ${extra}`;
  }
  function collectEnv(back) {
    const env = {};
    back.querySelectorAll("[data-env-key]").forEach((input) => {
      const v = input.value.trim();
      if (v) env[input.dataset.envKey] = v;
      input.value = "";
    });
    return env;
  }
  async function showMissing(entry, missing, tools) {
    const labels = arr(missing).map(String).filter(Boolean);
    const reqs = entry ? missingReqs(entry) : [];
    await modal({
      title: "Instalado, mas falta requisito",
      iconName: "alert",
      sub: "O MCP ficou configurado, mas ainda não roda direito neste PC. Resolva o que falta e toque em Verificar de novo na loja.",
      bodyHtml: `
        ${labels.length ? `<p class="v11-meta"><b>Faltando:</b> ${labels.map(esc).join(", ")}</p>` : ""}
        ${entry ? requirementsHtml(entry) : ""}
        ${!labels.length && !reqs.length ? `<p class="v11-meta">O servidor avisou que falta algo, sem detalhar. Veja o cartão na loja.</p>` : ""}
        ${toolsHtml(tools)}`,
      actions: [{ id: "ok", label: "Entendi", primary: true }],
    });
  }

  async function storeAction(body, btn) {
    const act = btn.dataset.act;
    const entry = S.entries.find((e) => e.id === btn.dataset.id) || null;
    const inst = btn.dataset.name
      ? S.installed.find((i) => i.name === btn.dataset.name) || null : null;
    try {
      if (act === "recheck") {
        busy(btn, true, "Verificando…");
        await refreshStore(body);
        if (!S.catalogErr) toast("Requisitos conferidos de novo.");
        return;
      }
      if (act === "install" && entry) {
        const choice = await modal({
          title: `Instalar ${entry.name || entry.id}?`,
          iconName: "download",
          sub: "Confira o comando exato antes de confirmar. Nada roda sem o seu OK aqui.",
          bodyHtml: confirmCommandHtml(entry),
          actions: [
            { id: "cancel", label: "Cancelar" },
            { id: "ok", label: "Instalar", primary: true, icon: "download",
              onClick: (back, close) => close({ env: collectEnv(back) }) },
          ],
        });
        if (!choice || choice === "cancel") return;
        busy(btn, true, "Instalando…");
        const r = obj(await api("/api/v11/mcp/install",
          { id: entry.id, approved: true, env: choice.env || {} }));
        await refreshStore(body);
        const fresh = S.entries.find((e) => e.id === entry.id) || entry;
        if (arr(r.missing).length) await showMissing(fresh, r.missing, r.tools);
        else if (r.ok === false || r.error) toast(r.error || "Não deu pra instalar esse MCP.", true);
        else toast(`${entry.name || entry.id} instalado${toolLabels(r.tools).length ? ` — ${toolLabels(r.tools).length} ferramenta(s)` : ""}.`);
        return;
      }
      if (act === "enable" && inst) {
        const src = entry || inst;
        const choice = await modal({
          title: `Ativar ${inst.name}?`,
          iconName: "play",
          sub: "Ativar faz esse comando voltar a rodar no seu PC quando a IA usar o MCP.",
          bodyHtml: confirmCommandHtml({
            name: inst.name, command: inst.command, args: inst.args,
            source: src.source, note: src.note, envKeys: [],
            extra: arr(inst.envKeys).length
              ? `<p class="v10-hint">Chave(s) já salva(s) neste PC (${arr(inst.envKeys).map(esc).join(", ")}) — o valor não é mostrado.</p>` : "",
          }),
          actions: [
            { id: "cancel", label: "Cancelar" },
            { id: "ok", label: "Ativar", primary: true, icon: "play" },
          ],
        });
        if (choice !== "ok") return;
        busy(btn, true, "Ativando…");
        const r = obj(await api("/api/v11/mcp/toggle",
          { name: inst.name, enabled: true, approved: true }));
        await refreshStore(body);
        if (r.ok === false || r.error) toast(r.error || "Não deu pra ativar esse MCP.", true);
        else toast(`${inst.name} ativado.`);
        return;
      }
      if (act === "disable" && inst) {
        busy(btn, true, "Desativando…");
        const r = obj(await api("/api/v11/mcp/toggle",
          { name: inst.name, enabled: false, approved: true }));
        await refreshStore(body);
        if (r.ok === false || r.error) toast(r.error || "Não deu pra desativar esse MCP.", true);
        else toast(`${inst.name} desativado. Ele continua instalado, só não roda.`);
        return;
      }
      if (act === "test" && inst) {
        busy(btn, true, "Testando…");
        const r = obj(await api("/api/v11/mcp/test", { name: inst.name }));
        const labels = toolLabels(r.tools);
        /* ferramentas do teste entram no cartão mesmo se o catálogo não trouxer */
        const target = S.installed.find((i) => i.name === inst.name);
        if (target && labels.length) target.tools = r.tools;
        if (target) target.error = r.error || "";
        paintGrid(body);
        if (r.ok === false || r.error) toast(`Teste de ${inst.name}: ${r.error || "falhou sem detalhar."}`, true);
        else toast(labels.length
          ? `${inst.name} respondeu: ${labels.length} ferramenta(s) — ${labels.slice(0, 6).join(", ")}${labels.length > 6 ? "…" : ""}`
          : `${inst.name} respondeu, mas não listou ferramentas.`);
        return;
      }
      if (act === "remove" && inst) {
        const choice = await modal({
          title: `Remover ${inst.name}?`,
          iconName: "trash",
          sub: "Isso apaga a configuração desse MCP (e a chave salva dele) deste PC. Dá pra instalar de novo depois pela loja.",
          bodyHtml: `<div><span class="v11-cmd-label">Comando que deixa de rodar</span>
            <pre class="v11-cmd" style="margin-top:6px">${esc(cmdLine(inst.command, inst.args) || "(sem comando)")}</pre></div>`,
          actions: [
            { id: "cancel", label: "Cancelar" },
            { id: "ok", label: "Remover", danger: true, icon: "trash" },
          ],
        });
        if (choice !== "ok") return;
        busy(btn, true, "Removendo…");
        const r = obj(await api("/api/v11/mcp/remove", { name: inst.name }));
        await refreshStore(body);
        if (r.ok === false || r.error) toast(r.error || "Não deu pra remover esse MCP.", true);
        else toast(`${inst.name} removido.`);
        return;
      }
    } catch (e) {
      toast(errMsg(e), true);
      busy(btn, false);
    }
  }

  /* ---------------- importar personalizado ---------------- */
  async function importPreview(body, btn) {
    const text = body.querySelector("#v11-import-text").value.trim();
    const result = body.querySelector('[data-role="import-result"]');
    if (!text) {
      result.innerHTML = `<div class="v10-note warn" style="margin-top:14px" role="alert">${ic("alert")}<span>
        <b>Cole alguma coisa primeiro:</b> um comando (ex.: <code>npx -y pacote-do-mcp</code>) ou um JSON
        com <code>mcpServers</code>. Ou importe de um arquivo.</span></div>`;
      return;
    }
    busy(btn, true, "Conferindo…");
    try {
      const r = obj(await api("/api/v11/mcp/import", { text }));
      const servers = arr(r.servers).map((s) => obj(s));
      if (!servers.length) throw new Error("Não achei nenhum MCP válido nesse texto.");
      S.importPreview = { servers };
      result.innerHTML = `
        <div class="v10-note" style="margin-top:14px">${ic("eye")}<span>
          <b>Prévia conferida:</b> ${servers.length} MCP(s) encontrado(s). Nada foi instalado ainda —
          confira o comando exato de cada um e confirme.</span></div>
        ${servers.map((s) => `<div class="v11-preview-server">
          <b>${ic("terminal", "sm")}<span>${esc(s.name || "sem nome")}</span></b>
          <div style="margin-top:8px"><span class="v11-cmd-label">Comando exato que vai rodar no PC</span>
            <pre class="v11-cmd" style="margin-top:6px">${esc(cmdLine(s.command, s.args) || "(sem comando)")}</pre></div>
          ${envKeysHtml(s.envKeys)}
        </div>`).join("")}
        <div class="v11-file-row">
          <button type="button" class="v10-btn primary" data-act="import-apply">${ic("download", "sm")}<span>Instalar ${servers.length === 1 ? "esse MCP" : "esses MCPs"}</span></button>
          <button type="button" class="v10-btn" data-act="import-cancel">${ic("x", "sm")}<span>Descartar prévia</span></button>
        </div>`;
      result.querySelector('[data-act="import-cancel"]').onclick = () => {
        S.importPreview = null; result.innerHTML = "";
      };
      result.querySelector('[data-act="import-apply"]').onclick = (e) => importApply(body, e.currentTarget);
    } catch (e) {
      S.importPreview = null;
      result.innerHTML = `<div class="v10-note warn" style="margin-top:14px" role="alert">${ic("alert")}<span>
        <b>Não consegui entender esse texto.</b> ${esc(errMsg(e))}<br>
        Formatos aceitos: um comando por linha (ex.: <code>npx -y @modelcontextprotocol/server-memory</code>)
        ou JSON assim: <code>{"mcpServers":{"nome":{"command":"npx","args":["-y","pacote"]}}}</code>.
        Confira aspas e vírgulas e tente de novo.</span></div>`;
    }
    busy(btn, false);
  }
  async function importApply(body, btn) {
    const servers = (S.importPreview && S.importPreview.servers) || [];
    if (!servers.length) return;
    const choice = await modal({
      title: servers.length === 1 ? `Instalar ${servers[0].name || "esse MCP"}?` : `Instalar ${servers.length} MCPs?`,
      iconName: "download",
      sub: "Confira o comando exato de cada um. Nada roda sem o seu OK aqui.",
      bodyHtml: `
        ${servers.map((s) => `<div style="margin-top:10px">
          <span class="v11-cmd-label">${esc(s.name || "MCP")} — comando exato que vai rodar no PC</span>
          <pre class="v11-cmd" style="margin-top:6px">${esc(cmdLine(s.command, s.args) || "(sem comando)")}</pre>
          ${arr(s.envKeys).length ? `<p class="v10-hint">Usa a(s) chave(s): ${arr(s.envKeys).map(esc).join(", ")}.</p>` : ""}
        </div>`).join("")}
        <div class="v10-note warn" style="margin-top:14px">${ic("shield")}<span>${SECURITY_NOTE}</span></div>`,
      actions: [
        { id: "cancel", label: "Cancelar" },
        { id: "ok", label: "Instalar", primary: true, icon: "download" },
      ],
    });
    if (choice !== "ok") return;
    busy(btn, true, "Instalando…");
    try {
      const r = obj(await api("/api/v11/mcp/import/apply", { servers, approved: true }));
      if (r.ok === false || r.error) throw new Error(r.error || "Não deu pra instalar.");
      S.importPreview = null;
      body.querySelector("#v11-import-text").value = "";
      body.querySelector('[data-role="import-result"]').innerHTML = "";
      await refreshStore(body);
      toast(servers.length === 1 ? "MCP personalizado instalado." : `${servers.length} MCPs personalizados instalados.`);
    } catch (e) {
      toast(errMsg(e), true);
      busy(btn, false);
    }
  }

  /* ---------------- setup de MCPs (primeira abertura) ---------------- */
  const SETUP_CHOICES = [
    { value: "none", label: "Nenhum por enquanto", icon: "ban",
      desc: "Começa leve. Você instala depois na Loja de MCPs (botão MCPs na lateral ou /mcps), quando quiser." },
    { value: "rea", label: "REA", icon: "eye",
      desc: "Engenharia reversa com IA: investiga binários, lista funções e explica o que o programa faz." },
    { value: "ghidra", label: "Ghidra", icon: "cpu",
      desc: "O descompilador da NSA via MCP: abre o binário no Ghidra e a IA lê funções e código descompilado." },
    { value: "rea+ghidra", label: "REA + Ghidra", icon: "shield",
      desc: "Os dois juntos: o REA como cérebro da investigação e o Ghidra como motor de descompilação." },
  ];
  const setupEntryFor = (id) => S.entries.find((e) => e.id === id) || null;
  function setupCmdHtml(id) {
    const e = setupEntryFor(id);
    if (!e) return "";
    return `<pre class="v11-cmd">${esc(cmdLine(e.command, e.args))}</pre>
      ${e.source ? `<small>Fonte: ${esc(e.source)}</small>` : ""}`;
  }

  /* openSetup({firstOpen:true}) vem do clique em "Terminar configurações";
     sem firstOpen é abertura manual (não mexe no fluxo de setup). */
  async function openSetup(opts = {}) {
    if (S.setupOpen) return;
    S.setupOpen = true;
    const firstOpen = !!opts.firstOpen;
    const back = document.createElement("div");
    back.className = "v11-setup-back";
    back.innerHTML = `
      <section class="v11-setup-panel" role="dialog" aria-modal="true" aria-label="MCPs na primeira abertura">
        <div class="v11-head">
          <div class="v11-head-main">
            <div class="v11-title">${ic("plug")}<span>Quer já vir com algum MCP?</span><span class="v11-ver">v1.1</span></div>
            <div class="v11-sub">MCPs dão ferramentas novas pra IA. Escolha agora ou pule — dá pra instalar
              e remover depois na Loja de MCPs, sem pressa.</div>
          </div>
        </div>
        <div class="v11-setup-body">${loadingHtml("Carregando o catálogo de MCPs…")}</div>
        <div class="v11-setup-foot">
          <button type="button" class="v10-btn" data-setup-skip>${ic("x", "sm")}<span>Pular</span></button>
          <button type="button" class="v10-btn primary" data-setup-continue>${ic("check", "sm")}<span>Continuar</span></button>
        </div>
      </section>`;
    document.body.appendChild(back);
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    const bodyEl = back.querySelector(".v11-setup-body");
    const skipBtn = back.querySelector("[data-setup-skip]");
    const contBtn = back.querySelector("[data-setup-continue]");
    let choice = "none";
    let phase = "loading"; // loading -> choose -> progress -> done
    let finished = false;
    skipBtn.disabled = true; contBtn.disabled = true;

    const finish = () => {
      if (finished) return;
      finished = true;
      S.setupAnswered = true;
      S.setupOpen = false;
      back.remove();
      if (firstOpen) {
        /* segue o fluxo que já existia: download -> loading -> app */
        $("setup-finish")?.click();
      }
    };
    const setFoot = (skipLabel, contLabel) => {
      skipBtn.innerHTML = `${ic("x", "sm")}<span>${esc(skipLabel)}</span>`;
      contBtn.innerHTML = `${ic("check", "sm")}<span>${esc(contLabel)}</span>`;
    };

    const err = await catalogOrWarn();
    const others = S.entries.filter((e) => !isSetupEntry(e));
    bodyEl.innerHTML = `
      ${err ? `<div class="v10-note warn" style="margin-bottom:14px" role="alert">${ic("alert")}<span>
        <b>Catálogo não carregou.</b> ${esc(errMsg(err))}
        Você pode pular e instalar depois na Loja de MCPs.</span></div>` : ""}
      <div class="v10-note warn">${ic("shield")}<span>
        <b>Parte honesta:</b> REA e Ghidra são pra <b>engenharia reversa só de software seu,
        open-source ou autorizado</b> — nada de crackear programa dos outros. Eles podem
        <b>demorar pra baixar na primeira vez e usar bastante RAM</b> (o Ghidra pede Java/JDK e o
        próprio Ghidra instalados; se faltar, o FreeCode mostra o guia e segue sem travar).
        Baixe só da <b>fonte oficial</b> mostrada em cada opção. Cada ferramenta de MCP pede sua
        aprovação antes de rodar.</span></div>
      <div class="v11-choices" role="radiogroup" aria-label="MCPs de engenharia reversa">
        ${SETUP_CHOICES.map((c) => `
          <button type="button" class="v11-choice" role="radio" data-choice="${c.value}"
            aria-checked="${c.value === choice}">
            <b>${ic(c.icon)}<span>${esc(c.label)}</span><span class="v11-choice-check">${ic("check", "sm")}</span></b>
            <small>${esc(c.desc)}</small>
            ${c.value === "rea" || c.value === "rea+ghidra" ? setupCmdHtml("rea") : ""}
            ${c.value === "ghidra" || c.value === "rea+ghidra" ? setupCmdHtml("ghidra") : ""}
          </button>`).join("")}
      </div>
      ${others.length ? `<div class="v11-others">
        <h3>${ic("list", "sm")}<span>Outros MCPs do catálogo (opcional)</span></h3>
        <p class="v10-hint">Marque os que já quer deixar instalados. Quem pede chave de API pode ficar
          faltando requisito — você coloca a chave depois na Loja de MCPs.</p>
        ${others.map((e) => `<label class="v11-other" data-other="${esc(e.id)}">
          <input type="checkbox" value="${esc(e.id)}">
          <span><b>${esc(e.name || e.id)}${e.category ? ` <span class="v10-chip">${esc(e.category)}</span>` : ""}</b>
            ${e.desc ? `<small>${esc(e.desc)}</small>` : ""}
            <span class="v11-cmd" style="display:block">${esc(cmdLine(e.command, e.args))}</span>
            ${arr(e.envKeys).length ? `<small>Precisa de chave: ${arr(e.envKeys).map(esc).join(", ")} (coloca depois na loja).</small>` : ""}
            ${e.source ? `<small>Fonte: ${esc(e.source)}</small>` : ""}
          </span></label>`).join("")}
      </div>` : ""}`;
    bodyEl.querySelectorAll("[data-choice]").forEach((b) => {
      b.onclick = () => {
        choice = b.dataset.choice;
        bodyEl.querySelectorAll("[data-choice]").forEach((x) =>
          x.setAttribute("aria-checked", String(x.dataset.choice === choice)));
      };
    });
    bodyEl.querySelectorAll(".v11-other input").forEach((input) => {
      input.addEventListener("change", () =>
        input.closest(".v11-other").classList.toggle("checked", input.checked));
    });
    phase = "choose";
    skipBtn.disabled = false; contBtn.disabled = false;
    setTimeout(() => bodyEl.querySelector('[data-choice="none"]')?.focus(), 40);

    async function submit(selectedChoice, ids) {
      phase = "progress";
      const wanted = [];
      if (selectedChoice === "rea" || selectedChoice === "rea+ghidra") wanted.push("rea");
      if (selectedChoice === "ghidra" || selectedChoice === "rea+ghidra") wanted.push("ghidra");
      ids.forEach((id) => { if (!wanted.includes(id)) wanted.push(id); });
      const nameOf = (id) => (setupEntryFor(id) || {}).name || id;
      skipBtn.disabled = true; contBtn.disabled = true;
      setFoot("Pular", "Instalando…");
      bodyEl.innerHTML = `
        <p class="v11-meta">${wanted.length
          ? "Instalando o que você escolheu. Se faltar requisito (Java, Ghidra, chave…), o MCP fica configurado e a gente mostra o guia — sem travar a abertura."
          : "Sem MCP por enquanto. Você instala depois na Loja de MCPs."}</p>
        <div class="v11-progress-list">
          ${wanted.length ? wanted.map((id) => `
            <div class="v11-progress-item" data-progress="${esc(id)}">
              <span class="spin">${ic("refresh", "sm")}</span>
              <span><b>${esc(nameOf(id))}</b><small>instalando…</small></span>
            </div>`).join("")
          : `<div class="v11-progress-item ok">${ic("check", "sm")}
              <span><b>Nenhum MCP escolhido</b><small>registrando sua escolha…</small></span></div>`}
        </div>
        <div data-role="setup-error"></div>`;
      let results = [];
      let submitErr = null;
      try {
        const r = obj(await api("/api/v11/setup/mcps",
          { choice: selectedChoice, ids, approved: true }));
        results = arr(r.results).map((x) => obj(x));
      } catch (e) { submitErr = e; }
      /* progresso por item: ok / faltando (com guia) / erro */
      wanted.forEach((id) => {
        const row = bodyEl.querySelector(`[data-progress="${CSS.escape(id)}"]`);
        if (!row) return;
        const r = results.find((x) => x.id === id) || {};
        const entry = setupEntryFor(id);
        const missing = arr(r.missing).map(String).filter(Boolean);
        const reqs = entry ? missingReqs(entry) : [];
        const labels = toolLabels(r.tools);
        if (submitErr) {
          row.className = "v11-progress-item error";
          row.innerHTML = `${ic("alert", "sm")}<span><b>${esc(nameOf(id))}</b>
            <small>Não deu pra instalar agora: ${esc(errMsg(submitErr))} Você tenta de novo na Loja de MCPs.</small></span>`;
        } else if (r.ok === false || r.error) {
          row.className = "v11-progress-item error";
          row.innerHTML = `${ic("alert", "sm")}<span><b>${esc(nameOf(id))}</b>
            <small>${esc(r.error || "Falhou sem detalhar.")} Dá pra tentar de novo na Loja de MCPs.</small></span>`;
        } else if (missing.length || reqs.length) {
          row.className = "v11-progress-item missing";
          row.innerHTML = `${ic("alert", "sm")}<span><b>${esc(nameOf(id))} — configurado, faltando requisito</b>
            ${missing.length ? `<small>Faltando: ${missing.map(esc).join(", ")}</small>` : ""}
            ${reqs.map((q) => {
              const url = safeUrl(q.url);
              return `<small><b>${esc(q.label || q.id || "Requisito")}:</b> ${esc(q.guide || q.detail || "veja o guia na loja")}
                ${url ? ` — <a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${esc(url)}</a>` : ""}</small>`;
            }).join("")}
            <small>Resolva e toque em Verificar de novo na Loja de MCPs. Não trava a abertura.</small></span>`;
        } else {
          row.className = "v11-progress-item ok";
          row.innerHTML = `${ic("check", "sm")}<span><b>${esc(nameOf(id))} — pronto</b>
            <small>${labels.length ? `${labels.length} ferramenta(s): ${labels.slice(0, 6).map(esc).join(", ")}${labels.length > 6 ? "…" : ""}` : "Instalado e configurado."}</small></span>`;
        }
      });
      if (!wanted.length) {
        const row = bodyEl.querySelector(".v11-progress-item");
        if (row) row.innerHTML = submitErr
          ? `${ic("alert", "sm")}<span><b>Escolha não registrada</b><small>${esc(errMsg(submitErr))} Sem problema: você instala depois na Loja de MCPs.</small></span>`
          : `${ic("check", "sm")}<span><b>Nenhum MCP por enquanto</b><small>Quando quiser: botão MCPs na lateral ou /mcps.</small></span>`;
        if (submitErr) row.className = "v11-progress-item error";
      }
      if (submitErr && wanted.length) {
        bodyEl.querySelector('[data-role="setup-error"]').innerHTML =
          `<div class="v10-note warn" style="margin-top:14px" role="alert">${ic("alert")}<span>
            <b>Não travou nada.</b> Continue pro FreeCode e instale depois na Loja de MCPs.</span></div>`;
      }
      phase = "done";
      skipBtn.disabled = false; contBtn.disabled = false;
      setFoot("Abrir a Loja de MCPs", firstOpen ? "Continuar pro FreeCode" : "Fechar");
      contBtn.focus();
    }

    skipBtn.onclick = () => {
      if (phase === "choose") submit("none", []);
      else if (phase === "done") { finish(); open(); }
    };
    contBtn.onclick = () => {
      if (phase === "choose") {
        const ids = [...bodyEl.querySelectorAll(".v11-other input:checked")].map((i) => i.value);
        submit(choice, ids);
      } else if (phase === "done") finish();
    };
  }

  /* primeira abertura: intercepta o "Terminar configurações" (depois da
     língua) e mostra o setup de MCPs antes do download/loading que já
     existiam. fastSetup (FREECODE_FAST_SETUP) nunca bloqueia; quem já
     respondeu (mcpSetupDone) ou já terminou o setup não vê de novo.
     Reset de fábrica apaga a config no backend e volta a perguntar. */
  function shouldAskSetup() {
    const st = S.setupState;
    if (!st || S.setupAnswered || S.setupOpen) return false;
    if (st.fastSetup) return false;
    return !st.setupDone && !st.mcpSetupDone;
  }
  document.addEventListener("click", (e) => {
    const btn = e.target.closest && e.target.closest("#setup-finish");
    if (!btn || S.setupAnswered || S.setupOpen) return;
    if (S.setupState && !shouldAskSetup()) return;
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();
    if (shouldAskSetup()) { openSetup({ firstOpen: true }); return; }
    /* estado ainda não chegou: confere antes de deixar passar, pra
       primeira abertura não pular a pergunta por corrida de rede.
       fastSetup/setup já feito libera o clique original na hora. */
    loadSetupState().then(() => {
      if (shouldAskSetup()) openSetup({ firstOpen: true });
      else { S.setupAnswered = true; btn.click(); }
    });
  }, true);
  async function loadSetupState() {
    try {
      const st = obj(await api("/api/state"));
      S.setupState = {
        setupDone: !!st.setupDone,
        mcpSetupDone: !!st.mcpSetupDone,
        fastSetup: !!st.fastSetup,
      };
    } catch { S.setupState = null; /* sem estado, não bloqueia o setup antigo */ }
  }

  /* ---------------- navegação na sidebar ---------------- */
  function paintNavActive() {
    document.querySelectorAll(".v11-nav").forEach((b) => {
      b.classList.toggle("active", S.open);
      if (S.open) b.setAttribute("aria-current", "page"); else b.removeAttribute("aria-current");
    });
  }
  function paintNavBadge() {
    const badge = document.querySelector(".v11-nav-badge");
    if (!badge) return;
    const running = S.installed.filter((i) => i.running && !i.disabled).length;
    badge.textContent = running ? `${running} rodando` : "";
    badge.style.display = running ? "" : "none";
  }
  function paintSidebar() {
    if ($("v11-nav")) return true;
    const anchor = $("v10-nav") || $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v11-nav";
    nav.setAttribute("aria-label", "FreeCode v1.1");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.id = "side-v11-mcps";
    btn.className = "side-btn v11-nav";
    btn.title = "Loja de MCPs (/mcps)";
    btn.innerHTML = `${ic("plug")}<span class="v11-nav-label">MCPs</span><span class="v11-nav-badge" style="display:none"></span>`;
    btn.onclick = () => (S.open ? close() : open());
    nav.appendChild(btn);
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    paintNavBadge();
    return true;
  }
  function init() {
    loadSetupState();
    if (paintSidebar()) return;
    const mo = new MutationObserver(() => { if (paintSidebar()) mo.disconnect(); });
    mo.observe(document.body, { childList: true, subtree: true });
    setTimeout(() => mo.disconnect(), 15000);
  }

  /* ---------------- API pública + início ---------------- */
  window.fcV11 = { open, openSetup, close };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
