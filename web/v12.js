"use strict";
/* FreeCode v1.2.3-beta "Infinity" — interface desktop (arquivo próprio,
   no padrão do v10.js/v11.js: overlay próprio, navegação injetada na
   sidebar, sem reescrever o resto do app):
   - Sidebar: item "Infinity" (ícone SVG de infinito desenhado) abre o
     painel Infinity: medidor de fontes, lista de provedores com status
     (ativo / cooldown com hora de volta / sem chave), cota e reset por
     provedor, pedidos/sucessos/falhas, botão "Usar Infinity
     (automático)" e "Adicionar chaves grátis". O painel só mostra
     status: NENHUM campo de chave aqui (regra do Nick — chaves só em
     Configurações → API Keys).
   - Seletor de modelos: opção "Infinity (automático)" injetada no topo
     do #model-list (com subtítulo de fontes ativas) + chips de tier
     (Código/Rápido/Contexto grande/Geral) quando o catálogo traz o
     campo tier. A injeção usa MutationObserver que DESCONECTA durante
     a própria mutação e só observa childList do #model-list: sem loop
     de CPU (bug da v1.1) e sem tocar no render do app.js.
   - Assistente de chaves dentro de Configurações → API Keys: cartão
     por provedor do assistant[] com limite, passos PT numerados, link
     oficial, campo password (chave salva nunca é reexibida), Cloudflare
     com Account ID + token + Gateway ID opcional, "Testar e conectar",
     "Salvar mesmo assim" se o teste falhar e desconectar.
   Contrato com o backend v1.2 (404 = build sem a rota: aviso claro,
   nada trava): GET /api/v12/infinity/state,
   POST /api/v12/infinity/connect {provider,key,accountId,gatewayId,
   testOnly,saveAnyway} -> {ok,tested,message,state},
   POST /api/v12/infinity/disconnect {provider} -> {ok,state}.
   Infinity é selecionável como provider "infinity", model
   "infinity-auto" via POST /api/select-model {provider,model} (mesmo
   formato do app.js). O estado devolvido é aplicado no app pelo gancho
   window.fcApplyState (ajuste mínimo no app.js) pra o chip do modelo
   mostrar "Infinity (automático)" inteiro.
   Ícones SVG traço 1.7, sem emoji, branco/preto/cinza. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>\"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "O Infinity da v1.2 ainda não está neste build (o servidor respondeu 404 nessa rota). Atualize o FreeCode e tente de novo — o resto do app segue normal.";
  const arr = (v) => (Array.isArray(v) ? v : []);
  const obj = (v) => (v && typeof v === "object" && !Array.isArray(v) ? v : {});
  const num = (v) => (Number.isFinite(Number(v)) ? Number(v) : 0);

  /* Ícones SVG inline, traço 1.7 (ver .v12-* svg.ic no v12.css).
     O infinito é desenhado à mão (lemniscata), não é emoji nem fonte. */
  const IC = {
    infinity: '<path d="M12 12c-2-2.7-4-4-6-4a4 4 0 1 0 0 8c2 0 4-1.3 6-4Zm0 0c2 2.7 4 4 6 4a4 4 0 0 0 0-8c-2 0-4 1.3-6 4Z"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    zap: '<path d="M13 2 3 14h7l-1 8 10-12h-7Z"/>',
    gauge: '<path d="m12 14 4-4"/><path d="M3.3 19a10 10 0 1 1 17.4 0"/><circle cx="12" cy="14" r="1.6"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    cpu: '<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v2"/><path d="M15 2v2"/><path d="M9 20v2"/><path d="M15 20v2"/><path d="M2 9h2"/><path d="M2 15h2"/><path d="M20 9h2"/><path d="M20 15h2"/>',
    cloud: '<path d="M17.5 19H9a7 7 0 1 1 6.7-9h1.8a4.5 4.5 0 1 1 0 9Z"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado ---------------- */
  const S = {
    open: false,          // painel Infinity aberto
    data: null,           // GET /api/v12/infinity/state
    loadErr: null,        // erro da última carga (404 etc.)
    loading: false,
    lastFocus: null,
    tier: "",             // filtro de tier ativo no seletor ("" = todos)
    lastResult: {},       // providerId -> {ok, text} (sobrevive ao re-render)
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };

  /* ---------------- API (contrato v1.2; 404 = build sem a rota) ---------------- */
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

  /* ---------------- utilidades de tela ---------------- */
  function toast(msg, isErr = false) {
    let box = document.querySelector(".v12-toasts");
    if (!box) { box = document.createElement("div"); box.className = "v12-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "v12-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 8000 : 4500);
  }
  function busy(btn, on, label) {
    if (!btn) return;
    if (on) { btn.dataset.v12Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="v12-spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.v12Html) { btn.innerHTML = btn.dataset.v12Html; delete btn.dataset.v12Html; } }
  }
  const loadingHtml = (label = "Carregando o Infinity…") =>
    `<div class="v12-loading"><span class="v12-spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;

  /* hora HH:MM local a partir de ISO/epoch/"HH:MM" (cooldownUntil) */
  function hhmm(v) {
    if (v === null || v === undefined || v === "") return "";
    const s = String(v).trim();
    if (/^\d{1,2}:\d{2}$/.test(s)) return s.padStart(5, "0");
    const d = typeof v === "number" ? new Date(v < 1e12 ? v * 1000 : v) : new Date(s);
    if (Number.isNaN(d.getTime())) return "";
    return String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
  }
  function cooldownActive(p) {
    const v = p.cooldownUntil;
    if (v === null || v === undefined || v === "") return false;
    if (typeof v === "number") return (v < 1e12 ? v * 1000 : v) > Date.now();
    const t = Date.parse(String(v));
    return Number.isFinite(t) ? t > Date.now() : /cooldown/i.test(String(p.status || ""));
  }

  /* ---------------- dados derivados ---------------- */
  const providers = () => arr(obj(S.data).providers).map((p) => obj(p));
  const assistant = () => arr(obj(S.data).assistant).map((a) => obj(a));
  const cloudflare = () => obj(obj(S.data).cloudflare);
  function providerById(id) { return providers().find((p) => p.id === id) || null; }
  function isConnected(entry) {
    const p = providerById(entry.id);
    if (p) return !!p.connected;
    if (entry.id === "cloudflare") return !!cloudflare().connected;
    return false;
  }
  const isInfinitySelected = () => {
    try { if (window.fcState && window.fcState()) return window.fcState().provider === "infinity"; } catch { /* segue pro DOM */ }
    return ($("model-label")?.textContent || "").startsWith("Infinity");
  };
  const sourcesLabel = () => {
    const d = obj(S.data);
    if (!S.data) return S.loadErr ? "indisponível neste build" : "carregando fontes…";
    return `${num(d.activeSources)} de ${num(d.totalSources)} fontes ativas`;
  };

  /* status do provedor: ícone + texto + padrão, nunca só cor */
  function statusFor(p) {
    const st = String(p.status || "").toLowerCase();
    const back = hhmm(p.cooldownUntil);
    if (cooldownActive(p) || /cooldown|cooling|rate|limit/.test(st))
      return { key: "cooldown", cls: "warn", icon: "clock",
        label: back ? `Cooldown — volta às ${back}` : "Cooldown — esperando o limite resetar" };
    if (/error|erro|fail|falha/.test(st))
      return { key: "error", cls: "bad", icon: "alert", label: "Erro na última tentativa" };
    if (/need|no-key|sem|missing|disconnect|desconect/.test(st) || (p.needKey && !p.connected))
      return { key: "need-key", cls: "need", icon: "key", label: "Sem chave" };
    return { key: "active", cls: "ok", icon: "check", label: "Ativo" };
  }

  /* texto honesto: sempre visível no painel, mesmo se o backend
     mandar um "honest" próprio (o dele entra como complemento). */
  function honestHtml() {
    const extra = String(obj(S.data).honest || "").trim();
    return `<div class="v12-honest" role="note">
      <span class="v12-honest-ic">${ic("shield")}</span>
      <div>
        <b>Parte honesta: não é infinito literal.</b>
        <p>É a soma de limites grátis de vários provedores: quando uma fonte bate no limite,
        o Infinity tenta a próxima automaticamente. A rotação é só entre as chaves do próprio
        usuário (as que você conectar em Configurações → API Keys) e os modelos que já funcionam
        sem chave — nada de chave de outra pessoa.</p>
        <p>Cloudflare Workers AI: <b>10.000 Neurons/dia</b> no plano Free, com reset às
        <b>00:00 UTC</b>; acima disso, no Free, o pedido falha até o reset. O AI Gateway é
        opcional (cache, logs e fallback) e <b>não torna nada ilimitado</b>.</p>
        ${extra ? `<p>${esc(extra)}</p>` : ""}
      </div>
    </div>`;
  }

  /* ---------------- carga do estado ---------------- */
  async function loadState() {
    if (S.loading) return S.data;
    S.loading = true;
    try {
      S.data = obj(await api("/api/v12/infinity/state"));
      S.loadErr = null;
    } catch (e) {
      S.loadErr = e;
    } finally {
      S.loading = false;
    }
    paintBadge();
    if (S.open) renderPanelBody();
    renderAssistant();
    pickerPass();
    return S.data;
  }
  function applyInfinityState(state) {
    if (state && typeof state === "object") { S.data = obj(state); S.loadErr = null; }
    paintBadge();
    if (S.open) renderPanelBody();
    renderAssistant();
    pickerPass();
  }
  /* depois de conectar/desconectar/selecionar, o catálogo do app muda
     (provedor conectado entra no seletor): recarrega /api/state e
     aplica pelo gancho do app.js, sem recarregar a página. */
  async function refreshAppState(returned) {
    if (returned && typeof returned === "object" && Array.isArray(returned.catalog)) {
      window.fcApplyState?.(returned);
      return;
    }
    try {
      const st = await api("/api/state");
      if (st && Array.isArray(st.catalog)) window.fcApplyState?.(st);
    } catch { /* o próximo abrir do seletor mostra o estado do servidor */ }
  }

  /* ---------------- selecionar o Infinity ---------------- */
  async function selectInfinity(btn) {
    /* na linha do seletor não troca o innerHTML (busy): o pickerPass
       precisa da estrutura dela (subtítulo/check) durante a seleção */
    const isRow = !!btn?.classList?.contains("v12-inf-row");
    if (isRow) btn.disabled = true; else busy(btn, true, "Selecionando…");
    try {
      const st = await api("/api/select-model", { provider: "infinity", model: "infinity-auto" });
      await refreshAppState(st);
      $("model-picker")?.classList.add("hidden");
      close();
      pickerPass();
      toast("Infinity (automático) selecionado — ele escolhe a melhor fonte grátis a cada pedido.");
      $("input")?.focus();
    } catch (e) {
      console.error("FreeCode Infinity: falha ao selecionar", e);
      toast(errMsg(e), true);
    } finally {
      if (isRow) btn.disabled = false; else busy(btn, false);
    }
  }

  /* ---------------- painel Infinity (overlay próprio) ---------------- */
  let backEl = null;
  function providerCard(p) {
    const st = statusFor(p);
    const stats = [
      ["Pedidos", num(p.requests)], ["Sucessos", num(p.successes)], ["Falhas", num(p.failures)],
    ];
    const meta = [];
    if (p.quotaLabel) meta.push(`<span>${ic("gauge", "sm")} Cota: <b>${esc(p.quotaLabel)}</b></span>`);
    if (p.resetLabel) meta.push(`<span>${ic("clock", "sm")} Reset: <b>${esc(p.resetLabel)}</b></span>`);
    if (p.lastUsed) meta.push(`<span>Último uso: <b>${esc(hhmm(p.lastUsed) || p.lastUsed)}</b></span>`);
    return `<article class="v12-provider ${st.cls}" data-v12-provider="${esc(p.id)}">
      <div class="v12-provider-head">
        <h3>${esc(p.name || p.id)}</h3>
        <span class="v12-status ${st.cls}">${ic(st.icon, "sm")}${esc(st.label)}</span>
      </div>
      ${p.model ? `<p class="v12-model">${esc(p.model)}</p>` : ""}
      ${meta.length ? `<div class="v12-meta">${meta.join("")}</div>` : ""}
      <div class="v12-counts">${stats.map(([k, v]) =>
        `<span><b>${v}</b><small>${k}</small></span>`).join("")}</div>
      ${p.lastError ? `<p class="v12-lasterror">${ic("alert", "sm")}<span>Último erro: ${esc(p.lastError)}</span></p>` : ""}
      ${st.key === "need-key" ? `<div class="v12-provider-actions">
        <button type="button" class="v10-btn small" data-v12-add-key="${esc(p.id)}">${ic("key", "sm")}<span>Adicionar chave grátis</span></button>
      </div>` : ""}
    </article>`;
  }
  function cloudflareHtml() {
    const cf = cloudflare();
    if (!Object.keys(cf).length) return "";
    const neurons = num(cf.neuronsPerDay) || 10000;
    return `<section class="v12-cf">
      <h3>${ic("cloud")} Cloudflare Workers AI
        <span class="v12-status ${cf.connected ? "ok" : "need"}">${ic(cf.connected ? "check" : "key", "sm")}${cf.connected ? "Conectado" : "Sem token"}</span>
      </h3>
      <div class="v12-meta">
        <span>${ic("gauge", "sm")} Cota: <b>${neurons.toLocaleString("pt-BR")} Neurons/dia</b></span>
        <span>${ic("clock", "sm")} Reset: <b>${esc(cf.resetUTC || "00:00 UTC")}</b></span>
        ${cf.accountMasked ? `<span>Conta: <b>${esc(cf.accountMasked)}</b></span>` : ""}
        ${cf.gatewayId ? `<span>AI Gateway: <b>${esc(cf.gatewayId)}</b></span>` : ""}
      </div>
      <p class="v12-note-text">Acima dos ${neurons.toLocaleString("pt-BR")} Neurons/dia, no plano Free o pedido
      falha até o reset das 00:00 UTC. O AI Gateway é opcional — serve pra cache, logs e fallback —
      e não torna nada ilimitado.${cf.gatewayNote ? " " + esc(cf.gatewayNote) : ""}</p>
    </section>`;
  }
  function renderPanelBody() {
    const body = backEl?.querySelector(".v12-body");
    if (!body) return;
    if (!S.data && S.loading) { body.innerHTML = loadingHtml(); return; }
    if (!S.data && S.loadErr) {
      body.innerHTML = `<div class="v12-error">${ic("alert")}<div>
        <b>Não consegui carregar o Infinity.</b><p>${esc(errMsg(S.loadErr))}</p>
        <button type="button" class="v10-btn" data-v12-retry>${ic("refresh", "sm")}<span>Tentar de novo</span></button>
      </div></div>${honestHtml()}`;
      body.querySelector("[data-v12-retry]").onclick = () => { body.innerHTML = loadingHtml(); loadState(); };
      return;
    }
    const d = obj(S.data);
    const total = num(d.totalSources), active = num(d.activeSources);
    const pct = total > 0 ? Math.max(0, Math.min(100, Math.round((active / total) * 100))) : 0;
    const selected = isInfinitySelected();
    body.innerHTML = `
      <section class="v12-meter" aria-label="Medidor de fontes do Infinity">
        <div class="v12-meter-main">
          <b>${active}<span>/${total}</span></b>
          <p>fontes ativas agora</p>
        </div>
        <div class="v12-meter-side">
          <div class="v12-bar" role="progressbar" aria-valuemin="0" aria-valuemax="${total}" aria-valuenow="${active}"
               aria-label="${active} de ${total} fontes ativas"><span style="width:${pct}%"></span></div>
          <div class="v12-stats">
            <span>${ic("zap", "sm")}<b>${num(d.readyModels)}</b> modelos sem chave</span>
            <span>${ic("key", "sm")}<b>${num(d.connectedKeyProviders)}</b> provedores com chave conectados</span>
          </div>
        </div>
      </section>
      <div class="v12-actions">
        <button type="button" class="v10-btn primary" data-v12-use ${selected ? "disabled" : ""}>
          ${ic("infinity", "sm")}<span>${selected ? "Infinity (automático) já está em uso" : "Usar Infinity (automático)"}</span>
        </button>
        <button type="button" class="v10-btn" data-v12-add-keys>
          ${ic("key", "sm")}<span>Adicionar chaves grátis</span>
        </button>
        <button type="button" class="v10-btn" data-v12-refresh aria-label="Atualizar estado do Infinity">
          ${ic("refresh", "sm")}<span>Atualizar</span>
        </button>
      </div>
      <p class="v12-keys-note">${ic("info", "sm")}<span>Este painel só mostra status. Chaves você cola em
        <b>Configurações → API Keys</b>, no Assistente Infinity — é o único lugar de chaves do FreeCode.</span></p>
      ${honestHtml()}
      ${cloudflareHtml()}
      <h3 class="v12-section-title">${ic("cpu")} Fontes e provedores</h3>
      ${providers().length
        ? `<div class="v12-providers">${providers().map(providerCard).join("")}</div>`
        : `<p class="v12-note-text">Nenhuma fonte listada ainda. Conecte uma chave grátis em Configurações → API Keys pra somar fontes.</p>`}
    `;
    body.querySelector("[data-v12-use]")?.addEventListener("click", (e) => selectInfinity(e.currentTarget));
    body.querySelector("[data-v12-add-keys]")?.addEventListener("click", () => openAssistant());
    body.querySelector("[data-v12-refresh]")?.addEventListener("click", async (e) => {
      busy(e.currentTarget, true, "Atualizando…");
      await loadState();
    });
    body.querySelectorAll("[data-v12-add-key]").forEach((b) =>
      b.addEventListener("click", () => openAssistant(b.dataset.v12AddKey)));
  }
  function open() {
    if (S.open) return;
    S.open = true;
    S.lastFocus = document.activeElement;
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    backEl = document.createElement("div");
    backEl.className = "v12-back";
    const ver = String(obj(S.data).version || "v1.2.3-beta");
    backEl.innerHTML = `<div class="v12-panel" role="dialog" aria-modal="true" aria-label="Infinity">
      <div class="v12-head">
        <div class="v12-head-main">
          <div class="v12-title">${ic("infinity")}<span>Infinity</span><span class="v12-ver">${esc(ver)}</span></div>
          <p class="v12-sub">Um modelo só, várias fontes grátis: o Infinity escolhe a melhor fonte
          disponível a cada pedido e troca sozinho quando uma bate no limite.</p>
        </div>
        <button type="button" class="icon-btn" data-v12-close aria-label="Fechar o Infinity">${ic("x")}</button>
      </div>
      <div class="v12-body">${loadingHtml()}</div>
    </div>`;
    document.body.appendChild(backEl);
    document.querySelector(".v12-nav")?.classList.add("active");
    backEl.querySelector("[data-v12-close]").onclick = close;
    backEl.addEventListener("mousedown", (e) => { if (e.target === backEl) close(); });
    document.addEventListener("keydown", onPanelKey, true);
    renderPanelBody();
    loadState();
    setTimeout(() => backEl?.querySelector("[data-v12-close]")?.focus(), 30);
  }
  function onPanelKey(e) {
    if (!S.open) return;
    if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); close(); return; }
    if (e.key !== "Tab" || !backEl) return;
    const els = [...backEl.querySelectorAll('button:not([disabled]), input:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])')]
      .filter((el) => el.offsetParent !== null || el === document.activeElement);
    if (!els.length) return;
    const first = els[0], last = els[els.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }
  function close() {
    if (!S.open) return;
    S.open = false;
    document.removeEventListener("keydown", onPanelKey, true);
    backEl?.remove();
    backEl = null;
    document.querySelector(".v12-nav")?.classList.remove("active");
    S.lastFocus?.focus?.();
  }

  /* ---------------- assistente de chaves (Configurações → API Keys) ---------------- */
  function assistantCard(a) {
    const connected = isConnected(a);
    const isCf = a.id === "cloudflare" || a.needsAccountId || a.needsGateway;
    const trial = !!a.trial || /cerebras/i.test(String(a.id) + " " + String(a.name));
    const url = safeUrl(a.url);
    const last = S.lastResult[a.id];
    return `<article class="v12-card" data-v12-assistant="${esc(a.id)}">
      <div class="v12-card-head">
        <h4>${esc(a.name || a.id)}</h4>
        ${trial ? `<span class="v12-status warn">${ic("alert", "sm")}Trial — pede cartão, não é free permanente</span>` : ""}
        ${connected ? `<span class="v12-status ok">${ic("check", "sm")}Conectado</span>` : ""}
      </div>
      ${a.limit ? `<p class="v12-limit">${ic("gauge", "sm")}<span>Limite grátis: <b>${esc(a.limit)}</b></span></p>` : ""}
      ${isCf ? `<p class="v12-note-text"><b>A Cloudflare já vem embutida no FreeCode — você não instala
        nenhum programa extra</b> (nada de cloudflared/Wrangler). Só criar a conta grátis e colar
        seu Account ID + token aqui.</p>` : ""}
      ${arr(a.steps).length ? `<ol class="v12-steps">${arr(a.steps).map((s) => `<li>${esc(s)}</li>`).join("")}</ol>` : ""}
      ${url ? `<p class="v12-official"><a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${ic("ext", "sm")}<span>Abrir o site oficial pra pegar a chave</span></a></p>` : ""}
      ${isCf ? `<p class="v12-note-text">Cloudflare: são <b>10.000 Neurons/dia</b> no Free, reset às <b>00:00 UTC</b> —
        acima disso o pedido falha até o reset. O <b>Gateway ID</b> (AI Gateway) é opcional: ele adiciona
        cache, logs e fallback, mas <b>não torna nada ilimitado</b>. Sem gateway, funciona igual.</p>` : ""}
      ${a.needsAccountId || a.id === "cloudflare" ? `
        <label class="v10-label" for="v12-account-${esc(a.id)}">Account ID da Cloudflare</label>
        <input class="v10-input v12-account" id="v12-account-${esc(a.id)}" type="text" autocomplete="off"
               placeholder="${connected ? "já conectado — cole outro pra trocar" : "cole seu Account ID"}">` : ""}
      <label class="v10-label" for="v12-key-${esc(a.id)}">${a.id === "cloudflare" ? "Token da Cloudflare" : "Chave de API"}</label>
      <input class="v10-input v12-key" id="v12-key-${esc(a.id)}" type="password" autocomplete="off"
             placeholder="${connected ? "já conectado — cole outra chave pra trocar" : "cole sua chave aqui"}">
      ${a.needsGateway || a.id === "cloudflare" ? `
        <label class="v10-label" for="v12-gateway-${esc(a.id)}">Gateway ID do AI Gateway (opcional)</label>
        <input class="v10-input v12-gateway" id="v12-gateway-${esc(a.id)}" type="text" autocomplete="off"
               placeholder="opcional — cache, logs e fallback">` : ""}
      <p class="v12-key-note">A chave fica salva só neste computador, nunca é mostrada de novo aqui
        e só é enviada pro provedor dela.</p>
      <div class="v12-card-actions">
        <button type="button" class="v10-btn primary" data-v12-connect>${ic("check", "sm")}<span>Testar e conectar</span></button>
        <button type="button" class="v10-btn" data-v12-save-anyway hidden>${ic("shield", "sm")}<span>Salvar mesmo assim</span></button>
        ${connected ? `<button type="button" class="v10-btn danger" data-v12-disconnect>${ic("trash", "sm")}<span>Desconectar</span></button>` : ""}
      </div>
      <p class="v12-result ${last ? (last.ok ? "ok" : "err") : ""}" role="status" ${last ? "" : "hidden"}>${last ? esc(last.text) : ""}</p>
    </article>`;
  }
  function renderAssistant() {
    const box = $("v12-assistant");
    if (!box) return;
    const list = box.querySelector(".v12-assistant-list");
    if (!list) return;
    if (!S.data && S.loading) { list.innerHTML = loadingHtml("Carregando o assistente…"); return; }
    if (!S.data && S.loadErr) {
      list.innerHTML = `<div class="v12-error">${ic("alert")}<div>
        <b>Assistente indisponível.</b><p>${esc(errMsg(S.loadErr))}</p>
        <button type="button" class="v10-btn" data-v12-assistant-retry>${ic("refresh", "sm")}<span>Tentar de novo</span></button>
      </div></div>`;
      list.querySelector("[data-v12-assistant-retry]").onclick = () => { list.innerHTML = loadingHtml("Carregando o assistente…"); loadState(); };
      return;
    }
    const entries = assistant();
    list.innerHTML = entries.length
      ? entries.map(assistantCard).join("")
      : `<p class="v12-note-text">Nenhum provedor no assistente ainda.</p>`;
    entries.forEach((a) => {
      const card = list.querySelector(`[data-v12-assistant="${CSS.escape(String(a.id))}"]`);
      if (card) wireAssistantCard(card, a);
    });
  }
  function wireAssistantCard(card, a) {
    const result = card.querySelector(".v12-result");
    const saveAnywayBtn = card.querySelector("[data-v12-save-anyway]");
    const showResult = (ok, text) => {
      result.hidden = false;
      result.className = "v12-result " + (ok ? "ok" : "err");
      result.textContent = text;
    };
    const payload = (saveAnyway) => ({
      provider: a.id,
      key: card.querySelector(".v12-key")?.value.trim() || "",
      accountId: card.querySelector(".v12-account")?.value.trim() || "",
      gatewayId: card.querySelector(".v12-gateway")?.value.trim() || "",
      testOnly: false,
      saveAnyway: !!saveAnyway,
    });
    async function connect(saveAnyway, btn) {
      const body = payload(saveAnyway);
      if (!body.key) { showResult(false, "Cole a chave primeiro — o campo está vazio."); card.querySelector(".v12-key")?.focus(); return; }
      if ((a.needsAccountId || a.id === "cloudflare") && !body.accountId) {
        showResult(false, "Falta o Account ID da Cloudflare (fica na página da sua conta, do lado direito).");
        card.querySelector(".v12-account")?.focus(); return;
      }
      busy(btn, true, saveAnyway ? "Salvando…" : "Testando a chave…");
      let res = null, failure = null;
      try { res = obj(await api("/api/v12/infinity/connect", body)); }
      catch (e) { failure = e; res = obj(e.data); }
      busy(btn, false);
      if (res && res.ok) {
        const keyInput = card.querySelector(".v12-key");
        if (keyInput) keyInput.value = ""; // chave nunca fica/reaparece na tela
        S.lastResult[a.id] = { ok: true, text: res.message || `${a.name || a.id} conectado e testado. Já entra na rotação do Infinity.` };
        if (res.state) applyInfinityState(res.state); else { renderAssistant(); loadState(); }
        refreshAppState();
        toast(`${a.name || a.id} conectado ao Infinity.`);
        return;
      }
      const msg = (res && res.message) || (failure ? errMsg(failure) : "O teste da chave falhou.");
      S.lastResult[a.id] = { ok: false, text: msg };
      showResult(false, msg + (saveAnyway ? "" : " Se você tem certeza de que a chave está certa, dá pra salvar mesmo assim."));
      if (saveAnywayBtn && !saveAnyway) saveAnywayBtn.hidden = false;
      if (res && res.state) { S.data = obj(res.state); paintBadge(); pickerPass(); }
    }
    card.querySelector("[data-v12-connect]")?.addEventListener("click", (e) => connect(false, e.currentTarget));
    saveAnywayBtn?.addEventListener("click", (e) => connect(true, e.currentTarget));
    const disc = card.querySelector("[data-v12-disconnect]");
    if (disc) {
      let armed = false;
      disc.addEventListener("click", async () => {
        if (!armed) { // confirmação em dois cliques, sem modal
          armed = true;
          disc.innerHTML = `${ic("alert", "sm")}<span>Confirmar? Apaga a chave salva</span>`;
          setTimeout(() => { if (armed && disc.isConnected) { armed = false; disc.innerHTML = `${ic("trash", "sm")}<span>Desconectar</span>`; } }, 4000);
          return;
        }
        busy(disc, true, "Desconectando…");
        try {
          const res = obj(await api("/api/v12/infinity/disconnect", { provider: a.id }));
          delete S.lastResult[a.id];
          if (res.state) applyInfinityState(res.state); else loadState();
          refreshAppState();
          toast(`${a.name || a.id} desconectado — a chave salva foi apagada.`);
        } catch (e) {
          busy(disc, false);
          showResult(false, errMsg(e));
        }
      });
    }
  }
  function injectAssistant() {
    if ($("v12-assistant")) return true;
    const panel = document.querySelector('#settings-panels section[data-panel="api"]');
    if (!panel) return false;
    const sec = document.createElement("div");
    sec.id = "v12-assistant";
    sec.className = "v12-assistant";
    sec.innerHTML = `
      <h3 class="v12-assistant-title" tabindex="-1">${ic("infinity")} Assistente Infinity — chaves grátis</h3>
      <p class="v12-note-text">Cada chave grátis que você conecta aqui soma uma fonte ao Infinity:
      quando uma bate no limite, ele tenta a próxima sozinho. A rotação é só entre as suas chaves
      e os modelos sem chave — não é infinito literal, é a soma dos limites grátis.
      Cerebras aparece como <b>trial com cartão</b>, não como free permanente.</p>
      <div class="v12-assistant-list">${loadingHtml("Carregando o assistente…")}</div>`;
    panel.appendChild(sec);
    return true;
  }
  function openAssistant(providerId) {
    close();
    if (typeof window.openSettings === "function") window.openSettings("api");
    else { $("settings-btn")?.click(); document.querySelector('#settings-nav button[data-section="api"]')?.click(); }
    if (!S.data) loadState();
    setTimeout(() => {
      const target = providerId
        ? document.querySelector(`[data-v12-assistant="${CSS.escape(String(providerId))}"]`)
        : $("v12-assistant");
      if (!target) return;
      target.scrollIntoView({ block: "start", behavior: "smooth" });
      if (providerId) {
        target.classList.remove("v12-flash");
        void target.offsetWidth; // reinicia a animação de destaque
        target.classList.add("v12-flash");
        target.querySelector(".v12-key, .v12-account")?.focus({ preventScroll: true });
      } else {
        target.querySelector(".v12-assistant-title")?.focus({ preventScroll: true });
      }
    }, 80);
  }

  /* ---------------- seletor de modelos: Infinity no topo + tiers ---------------- */
  const TIERS = [["", "Todos"], ["codigo", "Código"], ["rapido", "Rápido"], ["contexto", "Contexto grande"], ["geral", "Geral"]];
  let infHead = null, infRow = null, tierChips = null, pickerObserver = null;

  function catalogTiers() {
    const map = new Map();
    try {
      arr(window.fcState?.()?.catalog).forEach((m) => {
        if (m && m.tier) map.set(`${m.name}||${m.providerName}`, String(m.tier));
      });
    } catch { /* sem estado do app ainda: chips ficam escondidos */ }
    return map;
  }
  function ensureTierChips() {
    const picker = $("model-picker"), list = $("model-list");
    if (!picker || !list) return;
    if (!tierChips) {
      tierChips = document.createElement("div");
      tierChips.className = "v12-tier-chips";
      tierChips.setAttribute("role", "group");
      tierChips.setAttribute("aria-label", "Filtrar modelos por tipo");
      TIERS.forEach(([id, label]) => {
        const b = document.createElement("button");
        b.type = "button";
        b.className = "v12-tier-chip";
        b.dataset.tier = id;
        b.textContent = label;
        b.setAttribute("aria-pressed", id === S.tier ? "true" : "false");
        b.onclick = () => {
          S.tier = id;
          tierChips.querySelectorAll(".v12-tier-chip").forEach((c) =>
            c.setAttribute("aria-pressed", c.dataset.tier === id ? "true" : "false"));
          pickerPass();
        };
        tierChips.appendChild(b);
      });
    }
    if (tierChips.parentNode !== picker) picker.insertBefore(tierChips, list);
    /* só mostra os chips se o catálogo realmente traz tier (senão o
       filtro seria mentira) — backend v1.2 traz codigo|rapido|contexto|geral */
    const hasTiers = catalogTiers().size > 0;
    const display = hasTiers ? "" : "none";
    if (tierChips.style.display !== display) tierChips.style.display = display;
    if (!hasTiers && S.tier) S.tier = "";
  }
  function ensureInfinityRow() {
    const list = $("model-list");
    if (!list) return;
    if (!infHead) {
      infHead = document.createElement("div");
      infHead.className = "picker-section v12-inf-head";
      infHead.innerHTML = `${ic("infinity", "sm")}<span>Infinity</span><span class="picker-count">automático</span>`;
    }
    if (!infRow) {
      infRow = document.createElement("button");
      infRow.type = "button";
      infRow.className = "model-row v12-inf-row";
      infRow.title = "Soma de limites grátis com rotação automática entre as suas fontes — não é infinito literal.";
      infRow.innerHTML = `<span class="check"></span>
        <span class="v12-inf-ic">${ic("infinity")}</span>
        <span class="v12-inf-main"><span class="mname">Infinity (automático)</span>
        <span class="v12-inf-sub"></span></span>
        <span class="badge ready">${ic("zap", "sm")}automático</span>`;
      infRow.onclick = () => selectInfinity(infRow);
    }
    /* subtítulo + selecionado, só mexendo no DOM se mudou */
    const sub = infRow.querySelector(".v12-inf-sub");
    if (!sub) return; // linha ocupada (busy): próximo passe acerta
    const label = sourcesLabel() + " · troca sozinho no limite";
    if (sub.textContent !== label) sub.textContent = label;
    const selected = isInfinitySelected();
    if (infRow.classList.contains("sel") !== selected) infRow.classList.toggle("sel", selected);
    const check = infRow.querySelector(".check");
    const checkHtml = selected ? ic("check", "sm") : "";
    if (check.innerHTML !== checkHtml) check.innerHTML = checkHtml;
    /* busca ativa que não combina com "infinity" esconde a linha */
    const q = ($("model-search")?.value || "").trim().toLowerCase();
    const match = !q || "infinity (automático) automatico fontes grátis".includes(q);
    const display = match ? "" : "none";
    if (infHead.style.display !== display) infHead.style.display = display;
    if (infRow.style.display !== display) infRow.style.display = display;
    /* topo da lista, sempre (o app re-renderiza o #model-list inteiro) */
    if (list.firstChild !== infHead) list.insertBefore(infHead, list.firstChild);
    if (infHead.nextSibling !== infRow) list.insertBefore(infRow, infHead.nextSibling);
    /* se o catálogo do backend também trouxer o Infinity como modelo,
       esconde a duplicata: a linha do topo é a oficial */
    list.querySelectorAll(".model-row:not(.v12-inf-row)").forEach((row) => {
      const name = row.querySelector(".mname")?.textContent || "";
      if (/^infinity/i.test(name.trim()) && row.style.display !== "none") row.style.display = "none";
    });
  }
  function applyTierFilter() {
    const list = $("model-list");
    if (!list) return;
    const tiers = catalogTiers();
    list.querySelectorAll(".model-row:not(.v12-inf-row)").forEach((row) => {
      if (row.style.display === "none" && /^infinity/i.test((row.querySelector(".mname")?.textContent || "").trim())) return;
      const name = row.querySelector(".mname")?.textContent || "";
      const prov = row.querySelector(".mprov")?.textContent || "";
      const tier = tiers.get(`${name}||${prov}`) || "";
      if (row.dataset.tier !== tier) row.dataset.tier = tier;
      const show = !S.tier || tier === S.tier;
      const display = show ? "" : "none";
      if (row.style.display !== display) row.style.display = display;
    });
    /* cabeçalho de seção sem nenhuma linha visível some junto */
    let head = null, headHasVisible = false;
    const flush = () => {
      if (!head || head.classList.contains("v12-inf-head")) return;
      const display = headHasVisible ? "" : "none";
      if (head.style.display !== display) head.style.display = display;
    };
    [...list.children].forEach((el) => {
      if (el.classList.contains("picker-section")) { flush(); head = el; headHasVisible = false; }
      else if (el.classList.contains("model-row") && el.style.display !== "none") headHasVisible = true;
    });
    flush();
  }
  /* Passe único e idempotente. O observer DESCONECTA antes de mutar e
     reconecta depois: a nossa própria injeção nunca dispara outro
     passe (sem loop de CPU). Só observa childList do #model-list. */
  function pickerPass() {
    const list = $("model-list");
    if (!list) return;
    if (pickerObserver) pickerObserver.disconnect();
    try {
      ensureTierChips();
      ensureInfinityRow();
      applyTierFilter();
    } finally {
      if (pickerObserver) pickerObserver.observe(list, { childList: true });
    }
  }
  function setupPicker() {
    const list = $("model-list");
    if (!list || pickerObserver) return !!list;
    pickerObserver = new MutationObserver(() => pickerPass());
    pickerObserver.observe(list, { childList: true });
    pickerPass();
    return true;
  }

  /* ---------------- sidebar ---------------- */
  function paintBadge() {
    const badge = document.querySelector(".v12-nav-badge");
    if (!badge) return;
    const d = obj(S.data);
    const text = S.data ? `${num(d.activeSources)}/${num(d.totalSources)}` : "";
    if (badge.textContent !== text) badge.textContent = text;
    const display = text ? "" : "none";
    if (badge.style.display !== display) badge.style.display = display;
  }
  function paintSidebar() {
    if ($("v12-nav")) return true;
    /* logo depois do Modo Projeto: Infinity é o destaque da v1.2, não
       pode ficar enterrado embaixo das camadas v1.0/v1.1 na sidebar */
    const anchor = $("projeto2-nav") || $("v11-nav") || $("v10-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v12-nav";
    nav.setAttribute("aria-label", "FreeCode v1.2 Infinity");
    const btn = document.createElement("button");
    btn.type = "button";
    btn.id = "side-v12-infinity";
    btn.className = "side-btn v12-nav";
    btn.title = "Infinity: soma de limites grátis com rotação automática";
    btn.innerHTML = `${ic("infinity")}<span class="v12-nav-label">Infinity</span><span class="v12-nav-badge" style="display:none"></span>`;
    btn.onclick = () => (S.open ? close() : open());
    nav.appendChild(btn);
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    paintBadge();
    return true;
  }

  /* ---------------- início ---------------- */
  function init() {
    injectAssistant();
    setupPicker();
    if (!paintSidebar()) {
      const mo = new MutationObserver(() => {
        const done = paintSidebar();
        injectAssistant();
        setupPicker();
        if (done) mo.disconnect();
      });
      mo.observe(document.body, { childList: true, subtree: true });
      setTimeout(() => mo.disconnect(), 15000);
    }
    loadState();
  }

  window.fcV12 = { open, close, openAssistant, select: selectInfinity, refresh: loadState };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
