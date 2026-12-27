"use strict";
/* FreeCode v0.7 — camada nova do frontend (arquivo próprio, sem editar
   app.js/studio.js/empresa.js):
   - Precisa de você (inbox de aprovações + resumo "enquanto você estava fora")
   - Conectores (grade por categoria, conectar com passo a passo, permissão)
   - Banco de dados (tabelas, grade paginada/ordenável, SQL com confirmação)
   - Aplicativos (conversor, monitor, SSH, correio, transfer, avançadas)
   - Conta local (login/bloqueio, cofre, segundo plano/daemon)
   - Paleta Ctrl+P, varinha de melhorar prompt, indicador de segundo plano
   Tudo em overlays próprios via window.fcV07.open(view). Se o backend da
   v0.7 ainda não existir neste build (404), cada tela avisa com clareza e
   nada trava o resto do app. Ícones SVG no mesmo traço do app.js, sem emoji. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "Recurso da v0.7 indisponível neste build (o servidor ainda não tem essa rota). Atualize o FreeCode e tente de novo.";

  /* Ícones SVG inline, mesmo traço do app.js/studio.js (24x24, stroke) */
  const IC = {
    inbox: '<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.7 4H7.3a2 2 0 0 0-1.8 1.1Z"/>',
    plug: '<path d="M9 2v6"/><path d="M15 2v6"/><path d="M5 8h14v3a7 7 0 0 1-14 0Z"/><path d="M12 18v4"/>',
    db: '<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>',
    apps: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/>',
    user: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.6-6.5 8-6.5s8 2.5 8 6.5"/>',
    lock: '<rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
    unlock: '<rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 9.9-1"/>',
    wand: '<path d="m15 4 5 5L8.5 20.5a2.1 2.1 0 0 1-3-3Z"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M3 8h4"/><path d="M19 14v4"/><path d="M17 16h4"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    copy: '<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    stop: '<rect x="5" y="5" width="14" height="14" rx="2"/>',
    mail: '<rect x="2" y="4" width="20" height="16" rx="2"/><path d="m22 7-8.9 5.7a2 2 0 0 1-2.2 0L2 7"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    monitor: '<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8"/><path d="M12 17v4"/>',
    terminal: '<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9L9.2 3.9A2 2 0 0 0 7.5 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
    chevR: '<path d="m9 18 6-6-6-6"/>',
    chevL: '<path d="m15 18-6-6 6-6"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    eye: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
    table: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/><path d="M3 15h18"/><path d="M9 3v18"/><path d="M15 3v18"/>',
    history: '<path d="M3 12a9 9 0 1 0 9-9 9.7 9.7 0 0 0-6.7 2.7L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    swap: '<path d="m17 3 4 4-4 4"/><path d="M21 7H8"/><path d="m7 21-4-4 4-4"/><path d="M3 17h13"/>',
    server: '<rect x="2" y="2" width="20" height="8" rx="2"/><rect x="2" y="14" width="20" height="8" rx="2"/><path d="M6 6h.01"/><path d="M6 18h.01"/>',
    cpu: '<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v2"/><path d="M15 2v2"/><path d="M9 20v2"/><path d="M15 20v2"/><path d="M2 9h2"/><path d="M2 15h2"/><path d="M20 9h2"/><path d="M20 15h2"/>',
    drive: '<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.7 4H7.3a2 2 0 0 0-1.8 1.1Z"/>',
    activity: '<path d="M22 12h-2.5l-2.5 7-5-14-2.5 7H2"/>',
    share: '<circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="m8.6 10.7 6.8-4.4"/><path d="m8.6 13.3 6.8 4.4"/>',
    bell: '<path d="M10.3 21a1.9 1.9 0 0 0 3.4 0"/><path d="M3.6 15.7c1.4-1.6 2-2.7 2-6.2a6.4 6.4 0 0 1 12.8 0c0 3.5.6 4.6 2 6.2.5.5.1 1.3-.7 1.3H4.3c-.8 0-1.2-.8-.7-1.3Z"/>',
    logout: '<path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/>',
    pen: '<path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
    spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
    moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
    code: '<path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/>',
    qr: '<rect x="3" y="3" width="7" height="7" rx="1"/><rect x="14" y="3" width="7" height="7" rx="1"/><rect x="3" y="14" width="7" height="7" rx="1"/><path d="M14 14h3v3h-3z"/><path d="M21 14v.01"/><path d="M14 21v.01"/><path d="M18 18h3v3h-3z"/>',
    archive: '<rect x="2" y="3" width="20" height="5" rx="1"/><path d="M4 8v11a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>',
    image: '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21"/>',
    hash: '<path d="M4 9h16"/><path d="M4 15h16"/><path d="M10 3 8 21"/><path d="M16 3l-2 18"/>',
    phone: '<rect x="7" y="2" width="10" height="20" rx="2.5"/><path d="M11 18.5h2"/>',
    brain: '<path d="M12 5a3 3 0 1 0-5.9.8A4 4 0 0 0 5 13.6 4 4 0 0 0 8.5 19.5c1.9 0 3.5-1.4 3.5-3.2V6.6A3 3 0 0 0 12 5Z"/><path d="M12 5a3 3 0 1 1 5.9.8A4 4 0 0 1 19 13.6a4 4 0 0 1-3.5 5.9c-1.9 0-3.5-1.4-3.5-3.2V6.6A3 3 0 0 1 12 5Z"/>',
    record: '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="3"/>',
    layers: '<path d="m12.8 2.9 8.9 4.4a1 1 0 0 1 0 1.8l-8.9 4.4a2 2 0 0 1-1.8 0L2.2 9.1a1 1 0 0 1 0-1.8l8.9-4.4a2 2 0 0 1 1.8 0Z"/><path d="m22 12.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 12.5"/><path d="m22 17.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 17.5"/>',
    settings: '<circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.51 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9c.24.6.86 1 1.51 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1z"/>',
    message: '<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5c.8-3.7 3.4-5.5 6.5-5.5s5.7 1.8 6.5 5.5"/><path d="M16 5.2a3.5 3.5 0 0 1 0 5.6"/><path d="M18.8 15.3c1.6.9 2.5 2.6 2.8 5.2"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado ---------------- */
  const S = {
    view: null,            // tela aberta no overlay principal
    account: null,         // GET /api/account/state
    accountOk: false,      // backend de conta respondeu
    pending: 0,
    daemon: null,
    lastFocus: null,
    timers: [],
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };
  const setSession = (v) => { try { v ? localStorage.setItem("fc-session", v) : localStorage.removeItem("fc-session"); } catch { /* sem storage */ } };

  /* ---------------- API (contrato v0.7; 404 = build sem a rota) ---------------- */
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

  /* ---------------- utilidades de tela ---------------- */
  function toast(msg, isErr = false) {
    let box = document.querySelector(".v07-toasts");
    if (!box) { box = document.createElement("div"); box.className = "v07-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "v07-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span class="v07-grow"></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 7000 : 4200);
  }
  const loadingHtml = (label = "Carregando…") => `<div class="v07-loading"><span class="spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;
  function errorHtml(e, retryLabel = "Tentar de novo") {
    return `<div class="v07-error" role="alert"><b>${ic("alert", "sm")}<span>Não deu pra carregar</span></b>
      <p>${esc(errMsg(e))}</p><button type="button" class="v07-btn small" data-v07-retry>${ic("refresh", "sm")}<span>${esc(retryLabel)}</span></button></div>`;
  }
  function emptyHtml(iconName, title, text) {
    return `<div class="v07-empty">${ic(iconName)}<b>${esc(title)}</b><p>${esc(text)}</p></div>`;
  }
  function fmtWhen(v) {
    if (!v) return "";
    const d = new Date(typeof v === "number" && v < 1e12 ? v * 1000 : v);
    if (isNaN(d)) return String(v);
    const hoje = new Date(); const mesmoDia = d.toDateString() === hoje.toDateString();
    const hora = d.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
    return mesmoDia ? `hoje às ${hora}` : `${d.toLocaleDateString("pt-BR")} às ${hora}`;
  }
  function downloadBlob(content, filename, mime = "text/plain;charset=utf-8") {
    const blob = content instanceof Blob ? content : new Blob([content], { type: mime });
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob); a.download = filename || "download";
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 4000);
  }
  async function copyText(text, okMsg = "Copiado.") {
    try { await navigator.clipboard.writeText(text); toast(okMsg); return true; }
    catch { toast("Não consegui copiar automaticamente. Copie manualmente: " + text, true); return false; }
  }
  function busy(btn, on, label) {
    if (!btn) return;
    if (on) { btn.dataset.v07Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.v07Html) btn.innerHTML = btn.dataset.v07Html; }
  }
  const pretty = (v) => { try { return JSON.stringify(v, null, 2); } catch { return String(v); } };
  const initials = (name, email) => {
    const base = (name || email || "?").trim();
    const parts = base.split(/\s+/).filter(Boolean);
    return ((parts[0]?.[0] || "?") + (parts.length > 1 ? parts[parts.length - 1][0] : "")).toUpperCase();
  };
  function avatarHtml(acc, cls = "v07-acct-ava") {
    if (acc && acc.avatar && /^(https?:|data:image\/)/.test(acc.avatar)) return `<span class="${cls}"><img src="${esc(acc.avatar)}" alt=""></span>`;
    return `<span class="${cls}">${esc(initials(acc?.name, acc?.email))}</span>`;
  }

  /* foco preso dentro de overlays (Tab circula, Esc fecha) */
  function trapFocus(container, e) {
    if (e.key !== "Tab") return;
    const els = [...container.querySelectorAll('button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), a[href], [tabindex]:not([tabindex="-1"])')]
      .filter((el) => el.offsetParent !== null || el === document.activeElement);
    if (!els.length) return;
    const first = els[0], last = els[els.length - 1];
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); }
    else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); }
  }

  /* modal genérico: resolve com o valor do botão ou null (Esc/fundo) */
  function modal({ title, iconName = "info", sub = "", bodyHtml = "", actions = [{ id: "ok", label: "Fechar", primary: true }], onMount = null, wide = false }) {
    return new Promise((resolve) => {
      const back = document.createElement("div");
      back.className = "v07-modal-back";
      back.innerHTML = `<div class="v07-modal" role="dialog" aria-modal="true" aria-label="${esc(title)}" ${wide ? 'style="width:min(760px,100%)"' : ""}>
        <h3>${ic(iconName)}<span>${esc(title)}</span></h3>
        ${sub ? `<p class="v07-modal-sub">${esc(sub)}</p>` : ""}
        <div class="v07-modal-body">${bodyHtml}</div>
        <div class="v07-modal-foot"></div></div>`;
      const foot = back.querySelector(".v07-modal-foot");
      const prevFocus = document.activeElement;
      let done = false;
      const close = (val) => { if (done) return; done = true; back.remove(); document.removeEventListener("keydown", onKey, true); prevFocus?.focus?.(); resolve(val); };
      actions.forEach((a) => {
        const b = document.createElement("button");
        b.type = "button"; b.className = "v07-btn" + (a.primary ? " primary" : "") + (a.danger ? " danger" : "");
        b.innerHTML = `${a.icon ? ic(a.icon, "sm") : ""}<span>${esc(a.label)}</span>`;
        b.dataset.act = a.id;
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
      const first = back.querySelector("input, textarea, select") || foot.querySelector(".primary") || foot.querySelector("button");
      setTimeout(() => first?.focus(), 30);
    });
  }
  const confirmModal = (title, sub, confirmLabel, danger = false, extraHtml = "") =>
    modal({ title, iconName: danger ? "alert" : "info", sub, bodyHtml: extraHtml,
      actions: [{ id: "cancel", label: "Cancelar" }, { id: "ok", label: confirmLabel, primary: !danger, danger }] })
      .then((v) => v === "ok");

  /* ---------------- overlay principal das telas ---------------- */
  const VIEWS = {
    inbox: { label: "Precisa de você", icon: "inbox", sub: "Aprovações e avisos dos agentes. Nada roda sem o seu sim quando pede aprovação." },
    connectors: { label: "Conectores", icon: "plug", sub: "Conecte suas contas e serviços. Você escolhe se o FreeCode só lê ou também pode agir." },
    db: { label: "Banco de dados", icon: "db", sub: "Abra bancos SQLite do projeto, veja as tabelas, rode SQL com confirmação e exporte." },
    apps: { label: "Aplicativos", icon: "apps", sub: "Ferramentas rápidas: conversor, monitor, SSH, correio, transferência e avançadas." },
    account: { label: "Conta", icon: "user", sub: "Conta local neste computador; nuvem é fase 2. Aqui também ficam o cofre e o segundo plano." },
  };
  const RENDER = {}; // preenchido abaixo: view -> async (body) => void

  function rootEl() {
    let r = $("v07-root");
    if (!r) { r = document.createElement("div"); r.id = "v07-root"; document.body.appendChild(r); }
    return r;
  }
  function open(view) {
    if (!VIEWS[view]) return;
    closeMenu();
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    if (S.view === view && rootEl().querySelector(".v07-back")) { close(); return; } // segundo clique fecha
    S.view = view;
    S.lastFocus = document.activeElement;
    const meta = VIEWS[view];
    rootEl().innerHTML = `
      <div class="v07-back">
        <section class="v07-panel" role="dialog" aria-modal="true" aria-label="${esc(meta.label)}">
          <div class="v07-head">
            <div class="v07-head-main">
              <div class="v07-title">${ic(meta.icon)}<span>${esc(meta.label)}</span></div>
              <div class="v07-sub">${esc(meta.sub)}</div>
            </div>
            <button type="button" class="icon-btn" data-v07-close title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
          </div>
          <div class="v07-body"></div>
        </section>
      </div>`;
    const back = rootEl().querySelector(".v07-back");
    const body = rootEl().querySelector(".v07-body");
    back.querySelector("[data-v07-close]").onclick = close;
    back.addEventListener("mousedown", (e) => { if (e.target === back) close(); });
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    document.querySelectorAll(".v07-nav").forEach((b) => b.classList.toggle("active", b.dataset.v07View === view));
    body.innerHTML = loadingHtml();
    Promise.resolve().then(() => RENDER[view](body)).catch((e) => { if (S.view === view) mountError(body, e, view); });
    setTimeout(() => back.querySelector("[data-v07-close]")?.focus(), 40);
  }
  function mountError(body, e, view) {
    body.innerHTML = errorHtml(e);
    body.querySelector("[data-v07-retry]")?.addEventListener("click", () => { body.innerHTML = loadingHtml(); RENDER[view](body).catch((e2) => mountError(body, e2, view)); });
  }
  function close() {
    S.timers.forEach(clearInterval); S.timers = [];
    S.view = null;
    rootEl().innerHTML = "";
    document.querySelectorAll(".v07-nav").forEach((b) => b.classList.remove("active"));
    S.lastFocus?.focus?.();
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && S.view && !document.querySelector(".v07-modal-back, .v07-palette-back, .v07-lock")) close();
  });

  /* ---------------- sidebar, topbar, composer ---------------- */
  function paintSidebar() {
    document.querySelectorAll(".v07-nav").forEach((btn) => {
      const meta = VIEWS[btn.dataset.v07View];
      if (!meta) return;
      btn.innerHTML = `${ic(meta.icon)}<span class="v07-nav-label">${esc(meta.label)}</span>` +
        (btn.dataset.v07View === "inbox" ? `<span class="v07-badge hidden" id="v07-inbox-badge" aria-label="pendências"></span>` : "");
      btn.title = meta.label;
      btn.onclick = () => open(btn.dataset.v07View);
    });
    paintBadge();
  }
  function paintBadge() {
    const b = $("v07-inbox-badge");
    if (!b) return;
    b.textContent = S.pending > 99 ? "99+" : String(S.pending);
    b.classList.toggle("hidden", !S.pending);
  }
  function paintTopbar() {
    const actions = document.querySelector("#topbar .top-actions");
    if (!actions || $("v07-daemon-btn")) return;
    const daemonBtn = document.createElement("button");
    daemonBtn.id = "v07-daemon-btn"; daemonBtn.className = "icon-btn v07-daemon-btn"; daemonBtn.type = "button";
    daemonBtn.innerHTML = `<span class="v07-daemon-dot"></span>`;
    daemonBtn.title = "Segundo plano: verificando…";
    daemonBtn.setAttribute("aria-label", "Segundo plano");
    daemonBtn.onclick = () => open("account");
    const avatarBtn = document.createElement("button");
    avatarBtn.id = "v07-avatar-btn"; avatarBtn.className = "v07-avatar-btn"; avatarBtn.type = "button";
    avatarBtn.title = "Conta"; avatarBtn.setAttribute("aria-label", "Conta");
    avatarBtn.innerHTML = ic("user");
    avatarBtn.onclick = (e) => { e.stopPropagation(); toggleMenu(avatarBtn); };
    actions.prepend(daemonBtn, avatarBtn);
    paintAvatar(); paintDaemonBtn();
  }
  function paintAvatar() {
    const btn = $("v07-avatar-btn");
    if (!btn) return;
    const cur = currentAccount();
    if (cur && cur.avatar && /^(https?:|data:image\/)/.test(cur.avatar)) btn.innerHTML = `<img src="${esc(cur.avatar)}" alt="">`;
    else if (cur) btn.textContent = initials(cur.name, cur.email);
    else btn.innerHTML = ic("user");
    btn.title = cur ? `Conta: ${cur.name || cur.email || ""}` : "Conta — criar conta local";
  }
  function paintDaemonBtn() {
    const btn = $("v07-daemon-btn");
    if (!btn) return;
    const d = S.daemon;
    const running = !!(d && d.running);
    const jobs = d && Array.isArray(d.jobs) ? d.jobs.filter((j) => ["running", "queued", "rodando", "na-fila"].includes(String(j.status || "").toLowerCase())).length : 0;
    btn.classList.toggle("on", running);
    btn.classList.toggle("busy", running && jobs > 0);
    btn.setAttribute("aria-label", !d ? "Segundo plano indisponível" : running ? "Segundo plano ligado" : "Segundo plano desligado");
    btn.title = !d ? "Segundo plano: indisponível neste build (clique pra ver a Conta)"
      : running ? `Segundo plano ligado${jobs ? ` · ${jobs} tarefa(s) na fila/rodando` : ""} (clique pra gerenciar)`
      : "Segundo plano desligado (clique pra ligar na Conta)";
  }
  function paintWand() {
    const bar = document.querySelector("#composer .composer-bar");
    if (!bar || $("v07-wand-btn")) return;
    const btn = document.createElement("button");
    btn.id = "v07-wand-btn"; btn.className = "chip icon v07-wand"; btn.type = "button";
    btn.title = "Melhorar meu pedido com IA (varinha)";
    btn.setAttribute("aria-label", "Melhorar meu pedido com IA");
    btn.innerHTML = ic("wand");
    btn.onclick = improvePrompt;
    const mic = $("mic-btn");
    if (mic && mic.parentNode === bar) bar.insertBefore(btn, mic); else bar.appendChild(btn);
  }

  /* Configurações → Conectores: a nav de configurações é remontada pelo
     app.js a cada abertura; um observer recoloca o botão sem editar app.js. */
  function watchSettingsNav() {
    const nav = $("settings-nav");
    if (!nav || nav.dataset.v07Watched) return;
    nav.dataset.v07Watched = "1";
    const inject = () => {
      if (!nav.children.length || (nav.querySelector("[data-v07-settings-connectors]") && nav.querySelector("[data-v07-settings-account]"))) return;
      if (nav.querySelector("[data-v07-settings-connectors]")) {
        const danger0 = [...nav.children].find((b) => b.dataset.section === "danger");
        if (!nav.querySelector("[data-v07-settings-account]")) {
          const acctBtn0 = document.createElement("button");
          acctBtn0.type = "button"; acctBtn0.dataset.v07SettingsAccount = "1";
          acctBtn0.innerHTML = `${ic("user", "sm")}<span>Conta e Google</span>`;
          acctBtn0.onclick = () => { $("settings")?.classList.add("hidden"); open("account"); };
          if (danger0) nav.insertBefore(acctBtn0, danger0); else nav.appendChild(acctBtn0);
        }
        return;
      }
      const btn = document.createElement("button");
      btn.type = "button"; btn.dataset.v07SettingsConnectors = "1";
      btn.innerHTML = `${ic("plug", "sm")}<span>Conectores</span>`;
      btn.onclick = () => { $("settings")?.classList.add("hidden"); open("connectors"); };
      const danger = [...nav.children].find((b) => b.dataset.section === "danger");
      if (danger) nav.insertBefore(btn, danger); else nav.appendChild(btn);
      if (!nav.querySelector("[data-v07-settings-account]")) {
        const acctBtn = document.createElement("button");
        acctBtn.type = "button"; acctBtn.dataset.v07SettingsAccount = "1";
        acctBtn.innerHTML = `${ic("user", "sm")}<span>Conta e Google</span>`;
        acctBtn.onclick = () => { $("settings")?.classList.add("hidden"); open("account"); };
        if (danger) nav.insertBefore(acctBtn, danger); else nav.appendChild(acctBtn);
      }
    };
    new MutationObserver(inject).observe(nav, { childList: true });
    inject();
  }

  /* ---------------- conta: estado, menu, bloqueio ---------------- */
  function currentAccount() {
    const a = S.account;
    if (!a || !a.current) return null;
    if (typeof a.current === "object") return a.current;
    return (a.accounts || []).find((x) => x.id === a.current) || null;
  }
  async function loadAccount(showLock = true) {
    try {
      S.account = await api("/api/account/state");
      S.accountOk = true;
    } catch { S.account = null; S.accountOk = false; }
    paintAvatar();
    if (showLock && S.account && S.account.current && S.account.locked) showLockScreen();
    return S.account;
  }
  function closeMenu() { document.querySelector(".v07-menu")?.remove(); }
  document.addEventListener("mousedown", (e) => { if (!e.target.closest(".v07-menu, #v07-avatar-btn")) closeMenu(); });
  function toggleMenu(anchor) {
    if (document.querySelector(".v07-menu")) { closeMenu(); return; }
    const cur = currentAccount();
    const menu = document.createElement("div");
    menu.className = "v07-menu"; menu.setAttribute("role", "menu");
    const head = cur
      ? `<div class="v07-menu-head"><b>${esc(cur.name || "Sua conta")}</b><span>${esc(cur.email || "conta local")}</span></div>`
      : `<div class="v07-menu-head"><b>Sem conta ainda</b><span>Você pode usar sem conta, numa boa.</span></div>`;
    const items = cur
      ? [["account", "user", "Minha conta"], ["lock", "lock", "Bloquear agora"], ["logout", "logout", "Sair da conta"]]
      : [["google", "user", "Entrar com Google"], ["create", "plus", "Criar conta local"], ["login", "user", "Entrar numa conta"], ["account", "settings", "Conta, cofre e segundo plano"]];
    menu.innerHTML = head + items.map(([id, iconName, label]) =>
      `<button type="button" role="menuitem" data-menu="${id}">${ic(iconName, "sm")}<span>${esc(label)}</span></button>`).join("") +
      `<div class="v07-menu-note">Conta local neste computador; nuvem é fase 2.</div>`;
    document.body.appendChild(menu);
    const r = anchor.getBoundingClientRect();
    menu.style.top = `${r.bottom + 8}px`;
    menu.style.left = `${Math.max(12, Math.min(r.left, window.innerWidth - menu.offsetWidth - 12))}px`;
    menu.querySelectorAll("[data-menu]").forEach((b) => {
      b.onclick = async () => {
        closeMenu();
        const act = b.dataset.menu;
        if (act === "account" || act === "create" || act === "login" || act === "google") open("account");
        else if (act === "lock") {
          try { await api("/api/account/lock", {}); await loadAccount(false); showLockScreen(); }
          catch (e) { toast(errMsg(e), true); }
        } else if (act === "logout") {
          try { await api("/api/account/logout", {}); setSession(""); await loadAccount(false); toast("Você saiu da conta. O FreeCode continua utilizável sem conta."); }
          catch (e) { toast(errMsg(e), true); }
        }
      };
    });
    menu.querySelector("button")?.focus();
  }
  function showLockScreen() {
    if (document.querySelector(".v07-lock")) return;
    const cur = currentAccount();
    const googleOnly = cur && cur.hasPassword === false;
    const lock = document.createElement("div");
    lock.className = "v07-lock";
    lock.innerHTML = `<div class="v07-lock-card" role="dialog" aria-modal="true" aria-label="FreeCode bloqueado">
      ${avatarHtml(cur, "v07-account-ava")}
      <h2>${esc(cur?.name || "Bem-vindo de volta")}</h2>
      <p>${googleOnly ? "Esta conta entra pelo Google e não tem senha local. Saia e entre de novo pelo Google pra continuar." : "O FreeCode está bloqueado nesta conta local. Digite sua senha pra continuar."}</p>
      ${googleOnly ? "" : `<input class="v07-input" type="password" autocomplete="current-password" placeholder="Sua senha" aria-label="Sua senha">`}
      <div class="v07-lock-error" role="alert"></div>
      <button type="button" class="v07-btn primary" style="width:100%;padding:13px;margin-top:4px">${ic("unlock", "sm")}<span>${googleOnly ? "Sair e entrar pelo Google" : "Desbloquear"}</span></button>
      <p class="v07-hint" style="text-align:center">Conta local neste computador; nuvem é fase 2.</p>
    </div>`;
    document.body.appendChild(lock);
    const input = lock.querySelector("input");
    const btn = lock.querySelector("button");
    const err = lock.querySelector(".v07-lock-error");
    const tryUnlock = async () => {
      if (googleOnly) {
        busy(btn, true, "Saindo…");
        try { await api("/api/account/logout", {}); } catch { /* sessão já caiu */ }
        setSession(""); lock.remove(); await loadAccount(false); open("account");
        return;
      }
      if (!input.value) { err.textContent = "Digite a senha pra desbloquear."; input.focus(); return; }
      busy(btn, true, "Conferindo…"); err.textContent = "";
      try {
        const r = await api("/api/account/unlock", { password: input.value });
        if (r && r.session) setSession(r.session);
        lock.remove();
        await loadAccount(false);
        toast("Desbloqueado. Bom trabalho!");
        $("input")?.focus();
      } catch (e) {
        busy(btn, false);
        err.textContent = e.status === 404 ? UNAVAILABLE : "Senha incorreta. Tente de novo.";
        lock.querySelector(".v07-lock-card").classList.remove("v07-shake");
        void lock.offsetWidth;
        lock.querySelector(".v07-lock-card").classList.add("v07-shake");
        input.select();
      }
    };
    btn.onclick = tryUnlock;
    input?.addEventListener("keydown", (e) => { if (e.key === "Enter") tryUnlock(); e.stopPropagation(); });
    lock.addEventListener("keydown", (e) => trapFocus(lock, e));
    setTimeout(() => (input || btn).focus(), 60);
  }

  /* ---------------- polls leves: selo da inbox + daemon ---------------- */
  async function pollInbox() {
    try {
      const d = await api("/api/inbox?peek=1");
      S.pending = Number(d.pendingCount ?? (d.items || []).filter((i) => i.status === "pending").length) || 0;
    } catch { S.pending = 0; }
    paintBadge();
  }
  async function pollDaemon() {
    try { S.daemon = await api("/api/daemon/state"); } catch { S.daemon = null; }
    paintDaemonBtn();
  }

  /* ================= Precisa de você (inbox) ================= */
  const INBOX_KIND = {
    approval: ["Aprovação", "shield"], question: ["Pergunta", "message"], info: ["Aviso", "info"],
    error: ["Erro", "alert"], done: ["Concluído", "check"], task: ["Tarefa", "clock"],
    plan: ["Plano", "layers"], result: ["Resultado", "check"],
  };
  function diffHtml(diff) {
    if (Array.isArray(diff)) {
      return diff.map((l) => {
        const text = esc((l.kind === "add" ? "+ " : l.kind === "del" ? "- " : "  ") + (l.text ?? ""));
        return l.kind === "add" ? `<span class="v07-diff-add">${text}</span>`
          : l.kind === "del" ? `<span class="v07-diff-del">${text}</span>` : text;
      }).join("\n");
    }
    return esc(diff).split("\n").map((line) =>
      line.startsWith("+") && !line.startsWith("+++") ? `<span class="v07-diff-add">${line}</span>`
      : line.startsWith("-") && !line.startsWith("---") ? `<span class="v07-diff-del">${line}</span>` : line
    ).join("\n");
  }
  RENDER.inbox = async (body) => {
    const data = await api("/api/inbox");
    const items = Array.isArray(data.items) ? data.items : [];
    S.pending = Number(data.pendingCount ?? items.filter((i) => i.status === "pending").length) || 0;
    paintBadge();
    const summaryRaw = data.summarySinceAway || data.summary;
    const summaryItems = Array.isArray(summaryRaw)
      ? summaryRaw.map((x) => typeof x === "string" ? x : (x.title || x.detail || x.text || "")).filter(Boolean)
      : (summaryRaw && summaryRaw.total > 0)
        ? [`${summaryRaw.total} novidade(s) chegaram${summaryRaw.pending ? `, ${summaryRaw.pending} esperando sua decisão` : ""}.`,
           ...(summaryRaw.highlights || []).map((h) => h.title).filter(Boolean)]
        : [];
    const pending = items.filter((i) => i.status === "pending" || i.status === "unread");
    const rest = items.filter((i) => !pending.includes(i));

    const itemHtml = (it) => {
      const [kindLabel, kindIcon] = INBOX_KIND[it.kind] || [it.kind || "Aviso", "bell"];
      const isPending = it.status === "pending";
      const statusChip = isPending ? `<span class="v07-chip warn">${ic("clock", "sm")}aguardando você</span>`
        : it.status === "approved" ? `<span class="v07-chip ok">${ic("check", "sm")}aprovado</span>`
        : it.status === "denied" || it.status === "rejected" ? `<span class="v07-chip bad">${ic("x", "sm")}recusado</span>`
        : it.status === "unread" ? `<span class="v07-chip warn">${ic("eye", "sm")}não lido</span>`
        : it.status === "done" ? `<span class="v07-chip ok">${ic("check", "sm")}concluído</span>`
        : it.status === "read" ? `<span class="v07-chip">lido</span>`
        : `<span class="v07-chip">${esc(it.status || "lido")}</span>`;
      return `<article class="v07-card v07-inbox-item ${isPending ? "" : "done"}" data-inbox="${esc(it.id)}">
        <div class="v07-inbox-head"><b>${esc(it.title || "Sem título")}</b>
          <span class="v07-chip">${ic(kindIcon, "sm")}${esc(kindLabel)}</span>${statusChip}</div>
        <div class="v07-inbox-meta">
          ${it.agentName ? `<span>${ic("bot", "sm")} ${esc(it.agentName)}</span>` : ""}
          ${it.source ? `<span>${esc(it.source)}</span>` : ""}
          ${it.created ? `<span>${esc(fmtWhen(it.created))}</span>` : ""}
          ${it.path ? `<span class="v07-mono">${esc(it.path)}</span>` : ""}
        </div>
        ${it.detail ? `<p class="v07-inbox-detail">${esc(it.detail)}</p>` : ""}
        ${it.result ? `<p class="v07-inbox-detail">${esc(it.result)}</p>` : ""}
        ${it.diff ? `<pre class="v07-pre v07-diff">${diffHtml(it.diff)}</pre>` : ""}
        <div class="v07-row" style="margin-top:14px">
          ${isPending ? `<button type="button" class="v07-btn primary small" data-resolve="1">${ic("check", "sm")}<span>Aprovar</span></button>
            <button type="button" class="v07-btn danger small" data-resolve="0">${ic("x", "sm")}<span>Recusar</span></button>` : ""}
          ${it.status === "unread" || it.status === "done" ? `<button type="button" class="v07-btn small" data-read>${ic("eye", "sm")}<span>Marcar como lido</span></button>` : ""}
        </div></article>`;
    };

    body.innerHTML = `
      ${summaryItems.length ? `<div class="v07-summary"><h3>${ic("moon", "sm")}<span>Enquanto você estava fora</span></h3>
        <ul>${summaryItems.map((s) => `<li>${esc(s)}</li>`).join("")}</ul></div>` : ""}
      <div class="v07-row" style="margin-bottom:16px">
        <span class="v07-grow" style="color:var(--muted);font-size:14px">${S.pending
          ? `<b style="color:var(--text)">${S.pending}</b> ${S.pending === 1 ? "item esperando" : "itens esperando"} sua decisão.`
          : "Nada esperando você agora."}</span>
        <button type="button" class="v07-btn small" data-inbox-refresh>${ic("refresh", "sm")}<span>Atualizar</span></button>
        ${rest.length ? `<button type="button" class="v07-btn small" data-inbox-clear>${ic("trash", "sm")}<span>Limpar concluídos</span></button>` : ""}
      </div>
      ${items.length ? pending.map(itemHtml).join("") + rest.map(itemHtml).join("")
        : emptyHtml("inbox", "Caixa vazia, tudo em dia", "Quando um agente precisar da sua aprovação ou terminar algo em segundo plano, aparece aqui.")}`;

    body.querySelector("[data-inbox-refresh]").onclick = () => { body.innerHTML = loadingHtml(); RENDER.inbox(body).catch((e) => mountError(body, e, "inbox")); };
    body.querySelector("[data-inbox-clear]")?.addEventListener("click", async (e) => {
      busy(e.currentTarget, true);
      try { await api("/api/inbox/clear-done", {}); toast("Concluídos limpos."); RENDER.inbox(body); }
      catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    });
    body.querySelectorAll("[data-inbox]").forEach((card) => {
      const id = card.dataset.inbox;
      card.querySelectorAll("[data-resolve]").forEach((btn) => {
        btn.onclick = async () => {
          const approved = btn.dataset.resolve === "1";
          card.querySelectorAll("button").forEach((b) => (b.disabled = true));
          busy(btn, true, approved ? "Aprovando…" : "Recusando…");
          try {
            await api("/api/inbox/resolve", { id, approved });
            toast(approved ? "Aprovado. O agente segue daí." : "Recusado. Nada foi executado.");
            RENDER.inbox(body); pollInbox();
          } catch (err) { toast(errMsg(err), true); RENDER.inbox(body); }
        };
      });
      card.querySelector("[data-read]")?.addEventListener("click", async (e) => {
        busy(e.currentTarget, true);
        try { await api("/api/inbox/read", { id }); RENDER.inbox(body); pollInbox(); }
        catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
      });
    });
  };

  /* ================= Conectores ================= */
  const permIsAct = (p) => /act|write|full|agir/i.test(String(p || ""));
  const healthChip = (c) => {
    if (!c.connected) return `<span class="v07-chip"><span class="v07-dot"></span>não conectado</span>`;
    const h = String(c.health || "unknown").toLowerCase();
    if (h === "ok") return `<span class="v07-chip ok"><span class="v07-dot ok"></span>conectado</span>`;
    if (h === "unknown" || h === "missing") return `<span class="v07-chip"><span class="v07-dot ok"></span>conectado</span>`;
    if (/warn|degrad|slow|lento/.test(h)) return `<span class="v07-chip warn"><span class="v07-dot warn"></span>instável</span>`;
    return `<span class="v07-chip bad"><span class="v07-dot bad"></span>com problema</span>`;
  };
  RENDER.connectors = async (body) => {
    const data = await api("/api/connectors");
    const list = Array.isArray(data.connectors) ? data.connectors : [];
    body.innerHTML = `
      <div class="v07-row">
        <div class="v07-search">${ic("search", "sm")}<input class="v07-input" type="search" placeholder="Buscar conector… (ex.: gmail, github, notion)" aria-label="Buscar conector"></div>
        <button type="button" class="v07-btn" data-conn-refresh>${ic("refresh", "sm")}<span>Atualizar</span></button>
      </div>
      <p class="v07-hint">Suas chaves e senhas ficam salvas só neste computador. Em cada conector você escolhe: <b>só ler</b> ou <b>ler e agir</b> (agir sempre pede sua confirmação nas ações importantes).</p>
      <div data-conn-list></div>`;
    const listEl = body.querySelector("[data-conn-list]");
    const search = body.querySelector("input[type=search]");

    const paint = () => {
      const q = search.value.trim().toLowerCase();
      const filtered = list.filter((c) => !q || `${c.name} ${c.category} ${c.desc}`.toLowerCase().includes(q));
      if (!filtered.length) {
        listEl.innerHTML = emptyHtml("plug", list.length ? "Nenhum conector com esse nome" : "Nenhum conector neste build",
          list.length ? "Tente outra palavra na busca." : "Quando o servidor da v0.7 estiver ativo, os conectores aparecem aqui.");
        return;
      }
      const cats = [...new Set(filtered.map((c) => c.category || "Outros"))];
      listEl.innerHTML = cats.map((cat) => `
        <div class="v07-cat"><h3>${esc(cat)}</h3><div class="v07-grid">
        ${filtered.filter((c) => (c.category || "Outros") === cat).map((c) => `
          <article class="v07-card v07-conn" data-conn="${esc(c.id)}">
            <div class="v07-conn-head">
              <span class="v07-conn-ic">${ic(c.connected ? "check" : "plug")}</span>
              <div class="v07-grow"><b>${esc(c.name)}</b>
              ${c.connected && c.accountLabel ? `<span class="v07-conn-acct">${esc(c.accountLabel)}</span>` : ""}</div>
              ${healthChip(c)}
            </div>
            <p>${esc(c.desc || "")}</p>
            <div class="v07-row" style="gap:6px">
              ${c.canRead ? `<span class="v07-chip">${ic("eye", "sm")}lê</span>` : ""}
              ${c.canAct ? `<span class="v07-chip">${ic("send", "sm")}age</span>` : ""}
              ${c.authKind ? `<span class="v07-chip">${ic("key", "sm")}${esc(c.authKind)}</span>` : ""}
            </div>
            <div class="v07-conn-foot">
              ${c.connected ? `
                <select class="v07-select" data-perm aria-label="Permissão de ${esc(c.name)}">
                  <option value="read" ${permIsAct(c.permission) ? "" : "selected"}>Só ler</option>
                  <option value="act" ${permIsAct(c.permission) ? "selected" : ""} ${c.canAct ? "" : "disabled"}>Ler e agir</option>
                </select>
                <button type="button" class="v07-btn small" data-check>${ic("activity", "sm")}<span>Testar</span></button>
                <button type="button" class="v07-btn small danger" data-disconnect>Desconectar</button>`
              : `<button type="button" class="v07-btn primary small" data-connect>${ic("plug", "sm")}<span>Conectar</span></button>`}
            </div>
          </article>`).join("")}
        </div></div>`).join("");

      listEl.querySelectorAll("[data-conn]").forEach((card) => {
        const c = list.find((x) => String(x.id) === card.dataset.conn);
        card.querySelector("[data-connect]")?.addEventListener("click", () => connectModal(c, () => RENDER.connectors(body)));
        card.querySelector("[data-disconnect]")?.addEventListener("click", async () => {
          if (!(await confirmModal(`Desconectar ${c.name}?`, "A chave/senha salva neste computador será apagada. Você pode conectar de novo quando quiser.", "Desconectar", true))) return;
          try { await api("/api/connectors/disconnect", { id: c.id }); toast(`${c.name} desconectado.`); RENDER.connectors(body); }
          catch (e) { toast(errMsg(e), true); }
        });
        card.querySelector("[data-check]")?.addEventListener("click", async (e) => {
          busy(e.currentTarget, true, "Testando…");
          try {
            const r = await api("/api/connectors/check", { id: c.id });
            toast(r.message || (r.ok === false ? `${c.name} respondeu com problema.` : `${c.name} está respondendo bem.`), r.ok === false);
            RENDER.connectors(body);
          } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
        });
        card.querySelector("[data-perm]")?.addEventListener("change", async (e) => {
          const permission = e.target.value;
          e.target.disabled = true;
          try {
            await api("/api/connectors/permission", { id: c.id, permission });
            c.permission = permission;
            toast(permission === "act" ? `${c.name}: agora pode ler e agir (com confirmação).` : `${c.name}: agora só lê.`);
          } catch (err) { toast(errMsg(err), true); RENDER.connectors(body); }
          finally { e.target.disabled = false; }
        });
      });
    };
    search.addEventListener("input", paint);
    body.querySelector("[data-conn-refresh]").onclick = () => { body.innerHTML = loadingHtml(); RENDER.connectors(body).catch((e) => mountError(body, e, "connectors")); };
    paint();
  };

  function connectModal(c, onDone) {
    const fields = Array.isArray(c.fields) ? c.fields : [];
    const steps = Array.isArray(c.helpSteps) ? c.helpSteps : [];
    modal({
      title: `Conectar ${c.name}`, iconName: "plug",
      sub: c.desc || "Preencha os dados abaixo. Eles ficam salvos só neste computador.",
      bodyHtml: `
        ${steps.length ? `<label class="v07-label">Passo a passo</label><ol class="v07-steps">${steps.map((s) => `<li>${esc(s)}</li>`).join("")}</ol>` : ""}
        ${c.helpURL ? `<p class="v07-hint"><a href="${esc(c.helpURL)}" target="_blank" rel="noopener" style="color:var(--text)">${ic("ext", "sm")} Abrir a página oficial pra pegar a chave</a></p>` : ""}
        ${fields.map((f) => `
          <label class="v07-label" for="v07-conn-${esc(f.key)}">${esc(f.label || f.key)}</label>
          <input class="v07-input" id="v07-conn-${esc(f.key)}" data-field="${esc(f.key)}"
            type="${f.secret ? "password" : "text"}" placeholder="${esc(f.placeholder || "")}" autocomplete="off">`).join("")}
        <label class="v07-label">O que o FreeCode pode fazer aqui?</label>
        <div class="v07-radio-row" role="radiogroup" aria-label="Permissão">
          <label class="v07-radio sel"><input type="radio" name="v07-conn-perm" value="read" checked>
            <span><b>Só ler</b><span>Consulta informações, não muda nada na sua conta.</span></span></label>
          <label class="v07-radio"><input type="radio" name="v07-conn-perm" value="act" ${c.canAct ? "" : "disabled"}>
            <span><b>Ler e agir</b><span>${c.canAct ? "Também executa ações, sempre com sua confirmação." : "Este conector não oferece ações."}</span></span></label>
        </div>
        <p class="v07-hint" data-conn-error style="color:var(--danger)"></p>`,
      actions: [
        { id: "cancel", label: "Cancelar" },
        { id: "connect", label: "Conectar", primary: true, icon: "plug", onClick: (back, close) => {
            const btn = back.querySelector('[data-act="connect"]');
            const errEl = back.querySelector("[data-conn-error]");
            const values = {};
            let missing = null;
            back.querySelectorAll("[data-field]").forEach((inp) => {
              values[inp.dataset.field] = inp.value.trim();
              if (!inp.value.trim() && !missing) missing = inp;
            });
            if (missing) { errEl.textContent = "Preencha todos os campos pra conectar."; missing.focus(); return false; }
            const permission = back.querySelector('input[name="v07-conn-perm"]:checked')?.value || "read";
            busy(btn, true, "Conectando…"); errEl.textContent = "";
            api("/api/connectors/connect", { id: c.id, fields: values, permission })
              .then(() => { close("ok"); toast(`${c.name} conectado (${permission === "act" ? "ler e agir" : "só ler"}).`); onDone(); })
              .catch((e) => { busy(btn, false); errEl.textContent = errMsg(e); });
            return false; // fecha só quando o servidor confirma
          } },
      ],
      onMount: (back) => {
        back.querySelectorAll(".v07-radio input").forEach((r) => r.addEventListener("change", () => {
          back.querySelectorAll(".v07-radio").forEach((l) => l.classList.toggle("sel", l.querySelector("input").checked));
        }));
      },
    });
  }

  /* ================= Banco de dados ================= */
  const dbState = { path: "", table: "", page: 1, sort: "", dir: "asc" };
  const isWriteSql = (sql) => /^\s*(insert|update|delete|drop|alter|create|replace|truncate|vacuum|reindex|attach|detach|pragma\s+\w+\s*=)/i.test(sql.replace(/^(--[^\n]*\n|\s)+/, ""));
  function gridHtml(columns, rows) {
    if (!columns.length) return emptyHtml("table", "Sem colunas pra mostrar", "A consulta não retornou colunas.");
    if (!rows.length) return `<div class="v07-table-wrap"><table class="v07-table"><thead><tr>${columns.map((c) => `<th>${esc(c)}</th>`).join("")}</tr></thead></table></div>
      <p class="v07-hint">Nenhuma linha aqui.</p>`;
    return `<div class="v07-table-wrap"><table class="v07-table"><thead><tr>${columns.map((c) => `<th>${esc(c)}</th>`).join("")}</tr></thead>
      <tbody>${rows.map((r) => `<tr>${columns.map((c, i) => {
        const v = Array.isArray(r) ? r[i] : r[c];
        return v === null || v === undefined ? `<td><span class="v07-null">nulo</span></td>` : `<td title="${esc(typeof v === "object" ? pretty(v) : v)}">${esc(typeof v === "object" ? pretty(v) : v)}</td>`;
      }).join("")}</tr>`).join("")}</tbody></table></div>`;
  }
  const normRows = (d) => {
    const rows = d.rows || d.data || d.results || [];
    let columns = d.columns || d.fields || [];
    if (!columns.length && rows.length && !Array.isArray(rows[0])) columns = Object.keys(rows[0]);
    return { columns, rows, total: d.total ?? d.count ?? rows.length, page: d.page ?? dbState.page, pageSize: d.pageSize ?? d.perPage ?? (rows.length || 50) };
  };

  RENDER.db = async (body) => {
    const state = await api("/api/db/state");
    const files = (Array.isArray(state.files) ? state.files : []).map((f) =>
      typeof f === "string" ? { path: f, name: f.split(/[\\/]/).pop() } : { path: f.path || f.file || "", name: f.name || String(f.path || "").split(/[\\/]/).pop(), size: f.size });
    if (!dbState.path && files.length) dbState.path = files[0].path;

    body.innerHTML = `
      ${state.engineNote ? `<div class="v07-note" style="margin-bottom:16px">${ic("info", "sm")}<span>${esc(state.engineNote)}</span></div>` : ""}
      <div class="v07-db-layout">
        <div class="v07-db-side">
          <div class="v07-card">
            <h3>${ic("db", "sm")}<span>Arquivo do banco</span></h3>
            ${files.length ? `<div class="v07-list" data-db-files>${files.map((f) =>
              `<button type="button" data-file="${esc(f.path)}" class="${f.path === dbState.path ? "active" : ""}" title="${esc(f.path)}">${ic("file", "sm")}<span>${esc(f.name)}</span></button>`).join("")}</div>`
              : `<p class="v07-hint">Nenhum banco encontrado no projeto ainda. Cole o caminho abaixo.</p>`}
            <label class="v07-label" for="v07-db-path">Ou caminho manual</label>
            <input class="v07-input v07-mono" id="v07-db-path" type="text" placeholder="ex.: dados/app.db" value="${esc(dbState.path)}" autocomplete="off">
            <button type="button" class="v07-btn primary small" data-db-open style="margin-top:11px;width:100%">${ic("folder", "sm")}<span>Abrir banco</span></button>
            <div class="v07-row" style="margin-top:10px">
              <button type="button" class="v07-btn small v07-grow" data-db-backup>${ic("archive", "sm")}<span>Backup</span></button>
            </div>
            ${Array.isArray(state.engines) && state.engines.length ? `<p class="v07-hint">Motores: ${esc(state.engines.join(", "))}</p>` : ""}
          </div>
          <div class="v07-card">
            <h3>${ic("table", "sm")}<span>Tabelas</span></h3>
            <div data-db-tables>${loadingHtml("Lendo tabelas…")}</div>
          </div>
        </div>
        <div style="min-width:0">
          <div class="v07-card">
            <div class="v07-row"><h3 class="v07-grow" style="margin:0">${ic("table", "sm")} <span data-db-table-title>Escolha uma tabela</span></h3>
              <button type="button" class="v07-btn small" data-db-export="csv">${ic("download", "sm")}<span>CSV</span></button>
              <button type="button" class="v07-btn small" data-db-export="json">${ic("download", "sm")}<span>JSON</span></button>
            </div>
            <div data-db-grid style="margin-top:14px">${emptyHtml("db", "Nada aberto ainda", "Abra um arquivo de banco e escolha uma tabela ao lado pra ver as linhas.")}</div>
            <div class="v07-pager" data-db-pager></div>
          </div>
          <div class="v07-card" style="margin-top:16px">
            <h3>${ic("code", "sm")}<span>Consulta SQL</span></h3>
            <p class="v07-hint" style="margin-top:0">Leitura roda direto. Escrita (INSERT, UPDATE, DELETE, DROP…) mostra o SQL e pede sua confirmação antes.</p>
            <label class="v07-label" for="v07-db-ask">Pedir SQL à IA</label>
            <div class="v07-row">
              <input class="v07-input v07-grow" id="v07-db-ask" type="text" placeholder="ex.: clientes que compraram mais de 3 vezes" autocomplete="off">
              <button type="button" class="v07-btn" data-db-ai>${ic("wand", "sm")}<span>Gerar SQL</span></button>
            </div>
            <label class="v07-label" for="v07-db-sql">SQL</label>
            <textarea class="v07-textarea mono" id="v07-db-sql" rows="4" spellcheck="false" placeholder="SELECT * FROM tabela LIMIT 50;"></textarea>
            <div class="v07-row" style="margin-top:12px">
              <button type="button" class="v07-btn primary" data-db-run>${ic("play", "sm")}<span>Executar</span></button>
              <select class="v07-select" data-db-history style="width:auto;flex:1;min-width:160px" aria-label="Histórico de consultas">
                <option value="">Histórico de consultas…</option>
              </select>
            </div>
            <div data-db-result style="margin-top:14px"></div>
          </div>
        </div>
      </div>`;

    const tablesEl = body.querySelector("[data-db-tables]");
    const gridEl = body.querySelector("[data-db-grid]");
    const pagerEl = body.querySelector("[data-db-pager]");
    const pathInput = body.querySelector("#v07-db-path");
    const sqlEl = body.querySelector("#v07-db-sql");
    const resultEl = body.querySelector("[data-db-result]");

    /* histórico local de SQL */
    const HIST_KEY = "fc-db-sql-history";
    const loadHist = () => { try { return JSON.parse(localStorage.getItem(HIST_KEY) || "[]"); } catch { return []; } };
    const paintHist = () => {
      const sel = body.querySelector("[data-db-history]");
      sel.innerHTML = `<option value="">Histórico de consultas…</option>` +
        loadHist().map((h, i) => `<option value="${i}">${esc(h.replace(/\s+/g, " ").slice(0, 80))}</option>`).join("");
    };
    paintHist();
    body.querySelector("[data-db-history]").onchange = (e) => {
      const h = loadHist()[Number(e.target.value)];
      if (h) { sqlEl.value = h; sqlEl.focus(); }
      e.target.value = "";
    };
    const saveHist = (sql) => {
      try {
        const hist = [sql, ...loadHist().filter((h) => h !== sql)].slice(0, 20);
        localStorage.setItem(HIST_KEY, JSON.stringify(hist)); paintHist();
      } catch { /* sem storage */ }
    };

    async function loadRows() {
      if (!dbState.path || !dbState.table) return;
      gridEl.innerHTML = loadingHtml("Lendo linhas…"); pagerEl.innerHTML = "";
      try {
        const d = normRows(await api("/api/db/rows", { path: dbState.path, table: dbState.table, page: dbState.page, sort: dbState.sort, dir: dbState.dir }));
        const pages = Math.max(1, Math.ceil(d.total / Math.max(1, d.pageSize)));
        gridEl.innerHTML = `<div class="v07-table-wrap"><table class="v07-table"><thead><tr>${d.columns.map((c) =>
          `<th><button type="button" data-sort="${esc(c)}" title="Ordenar por ${esc(c)}">${esc(c)}${dbState.sort === c ? (dbState.dir === "asc" ? " ↑" : " ↓") : ""}</button></th>`).join("")}</tr></thead>
          <tbody>${d.rows.map((r) => `<tr>${d.columns.map((c, i) => {
            const v = Array.isArray(r) ? r[i] : r[c];
            return v === null || v === undefined ? `<td><span class="v07-null">nulo</span></td>` : `<td title="${esc(typeof v === "object" ? pretty(v) : v)}">${esc(typeof v === "object" ? pretty(v) : v)}</td>`;
          }).join("")}</tr>`).join("") || `<tr><td colspan="${Math.max(1, d.columns.length)}"><span class="v07-null">tabela vazia</span></td></tr>`}</tbody></table></div>`;
        gridEl.querySelectorAll("[data-sort]").forEach((b) => b.onclick = () => {
          if (dbState.sort === b.dataset.sort) dbState.dir = dbState.dir === "asc" ? "desc" : "asc";
          else { dbState.sort = b.dataset.sort; dbState.dir = "asc"; }
          loadRows();
        });
        pagerEl.innerHTML = `<span>${d.total} linha(s) · página ${d.page} de ${pages}</span>
          <span class="v07-row">
            <button type="button" class="v07-btn small" data-page="-1" ${d.page <= 1 ? "disabled" : ""}>${ic("chevL", "sm")}<span>Anterior</span></button>
            <button type="button" class="v07-btn small" data-page="1" ${d.page >= pages ? "disabled" : ""}><span>Próxima</span>${ic("chevR", "sm")}</button>
          </span>`;
        pagerEl.querySelectorAll("[data-page]").forEach((b) => b.onclick = () => { dbState.page += Number(b.dataset.page); loadRows(); });
      } catch (e) { gridEl.innerHTML = errorHtml(e); gridEl.querySelector("[data-v07-retry]")?.addEventListener("click", loadRows); }
    }

    async function loadTables() {
      if (!dbState.path) { tablesEl.innerHTML = `<p class="v07-hint">Abra um banco primeiro.</p>`; return; }
      tablesEl.innerHTML = loadingHtml("Lendo tabelas…");
      try {
        const d = await api("/api/db/tables", { path: dbState.path });
        const tables = (d.tables || []).map((t) => typeof t === "string" ? { name: t } : t);
        if (!tables.length) { tablesEl.innerHTML = `<p class="v07-hint">Este banco não tem tabelas ainda.</p>`; return; }
        tablesEl.innerHTML = `<div class="v07-list">${tables.map((t) =>
          `<button type="button" data-table="${esc(t.name)}" class="${t.name === dbState.table ? "active" : ""}">${ic("table", "sm")}<span>${esc(t.name)}</span>${t.rows !== undefined ? `<span class="v07-chip">${esc(t.rows)}</span>` : ""}</button>`).join("")}</div>`;
        tablesEl.querySelectorAll("[data-table]").forEach((b) => b.onclick = () => {
          dbState.table = b.dataset.table; dbState.page = 1; dbState.sort = "";
          tablesEl.querySelectorAll("[data-table]").forEach((x) => x.classList.toggle("active", x === b));
          body.querySelector("[data-db-table-title]").textContent = dbState.table;
          loadRows();
        });
        if (dbState.table && tables.some((t) => t.name === dbState.table)) {
          body.querySelector("[data-db-table-title]").textContent = dbState.table; loadRows();
        }
      } catch (e) { tablesEl.innerHTML = errorHtml(e); tablesEl.querySelector("[data-v07-retry]")?.addEventListener("click", loadTables); }
    }

    const openDb = () => {
      dbState.path = pathInput.value.trim(); dbState.table = ""; dbState.page = 1;
      body.querySelectorAll("[data-file]").forEach((b) => b.classList.toggle("active", b.dataset.file === dbState.path));
      body.querySelector("[data-db-table-title]").textContent = "Escolha uma tabela";
      gridEl.innerHTML = emptyHtml("table", "Banco aberto", "Agora escolha uma tabela ao lado.");
      pagerEl.innerHTML = "";
      loadTables();
    };
    body.querySelector("[data-db-open]").onclick = openDb;
    pathInput.addEventListener("keydown", (e) => { if (e.key === "Enter") openDb(); });
    body.querySelectorAll("[data-file]").forEach((b) => b.onclick = () => { pathInput.value = b.dataset.file; openDb(); });

    body.querySelector("[data-db-backup]").onclick = async (e) => {
      if (!dbState.path) { toast("Abra um banco primeiro.", true); return; }
      busy(e.currentTarget, true, "Copiando…");
      try {
        const r = await api("/api/db/backup", { path: dbState.path });
        toast(r.message || `Backup criado${r.backup || r.path ? ": " + (r.backup || r.path) : ""}.`);
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(e.currentTarget, false); }
    };
    body.querySelectorAll("[data-db-export]").forEach((btn) => btn.onclick = async () => {
      if (!dbState.path || !dbState.table) { toast("Escolha uma tabela pra exportar.", true); return; }
      const format = btn.dataset.dbExport;
      busy(btn, true, "Exportando…");
      try {
        const r = await api("/api/db/export", { path: dbState.path, table: dbState.table, format });
        const content = typeof r === "string" ? r : (r.content ?? r.data ?? pretty(r.rows ?? r));
        downloadBlob(content, r.filename || `${dbState.table}.${format}`, format === "json" ? "application/json" : "text/csv;charset=utf-8");
        toast(`Exportado: ${dbState.table}.${format}`);
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(btn, false); }
    });

    body.querySelector("[data-db-ai]").onclick = async (e) => {
      const q = body.querySelector("#v07-db-ask").value.trim();
      if (!q) { toast("Descreva o que você quer buscar.", true); body.querySelector("#v07-db-ask").focus(); return; }
      if (!dbState.path) { toast("Abra um banco primeiro, pra IA conhecer as tabelas.", true); return; }
      busy(e.currentTarget, true, "Pensando…");
      try {
        const r = await api("/api/db/ai-sql", { path: dbState.path, question: q });
        const sql = r.sql || r.query || r.result || "";
        if (!sql) throw new Error("A IA não devolveu SQL. Tente descrever de outro jeito.");
        sqlEl.value = sql; sqlEl.focus();
        toast("SQL gerado. Confira antes de executar.");
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(e.currentTarget, false); }
    };

    body.querySelector("[data-db-run]").onclick = async (e) => {
      const sql = sqlEl.value.trim();
      if (!sql) { toast("Escreva uma consulta SQL primeiro.", true); sqlEl.focus(); return; }
      if (!dbState.path) { toast("Abra um banco primeiro.", true); return; }
      const write = isWriteSql(sql);
      if (write) {
        const ok = await confirmModal("Confirmar escrita no banco",
          "Esta consulta altera dados. Confira o SQL abaixo — depois de executar, só dá pra voltar com backup.",
          "Executar mesmo assim", true, `<pre class="v07-pre">${esc(sql)}</pre>`);
        if (!ok) return;
      }
      busy(e.currentTarget, true, "Executando…");
      resultEl.innerHTML = loadingHtml("Executando consulta…");
      try {
        const r = await api("/api/db/query", { path: dbState.path, sql, confirm: write });
        saveHist(sql);
        if (r && (r.rows || r.columns)) {
          const d = normRows(r);
          resultEl.innerHTML = gridHtml(d.columns, d.rows) + `<p class="v07-hint">${d.rows.length} linha(s) retornada(s).</p>`;
        } else {
          resultEl.innerHTML = `<div class="v07-note">${ic("check", "sm")}<span>${esc(r.message || `Pronto.${r.changes !== undefined ? ` ${r.changes} linha(s) alterada(s).` : ""}`)}</span></div>`;
          if (write) { loadTables(); if (dbState.table) loadRows(); }
        }
      } catch (err) { resultEl.innerHTML = errorHtml(err, "Tentar de novo"); resultEl.querySelector("[data-v07-retry]")?.addEventListener("click", () => body.querySelector("[data-db-run]").click()); }
      finally { busy(e.currentTarget, false); }
    };

    if (dbState.path) loadTables();
    else tablesEl.innerHTML = `<p class="v07-hint">Abra um banco primeiro.</p>`;
  };

  /* ================= Aplicativos ================= */
  const APP_TABS = [
    ["conversor", "Conversor", "swap"], ["monitor", "Monitor", "activity"], ["ssh", "SSH", "server"],
    ["correio", "Correio", "mail"], ["transfer", "Transferência", "share"], ["avancadas", "Avançadas", "spark"],
  ];
  let appTab = "conversor";
  RENDER.apps = async (body) => {
    body.innerHTML = `
      <div class="v07-tabs" role="tablist" aria-label="Aplicativos">
        ${APP_TABS.map(([id, label, iconName]) => `<button type="button" role="tab" class="v07-tab ${id === appTab ? "active" : ""}" data-app-tab="${id}">${ic(iconName, "sm")}<span>${esc(label)}</span></button>`).join("")}
      </div>
      <div data-app-body></div>`;
    const host = body.querySelector("[data-app-body]");
    const paint = () => {
      S.timers.forEach(clearInterval); S.timers = [];
      body.querySelectorAll("[data-app-tab]").forEach((b) => b.classList.toggle("active", b.dataset.appTab === appTab));
      host.innerHTML = loadingHtml();
      Promise.resolve().then(() => APP_RENDER[appTab](host)).catch((e) => {
        host.innerHTML = errorHtml(e);
        host.querySelector("[data-v07-retry]")?.addEventListener("click", paint);
      });
    };
    body.querySelectorAll("[data-app-tab]").forEach((b) => b.onclick = () => { appTab = b.dataset.appTab; paint(); });
    paint();
  };
  const APP_RENDER = {};

  /* lê arquivo como texto ou base64 (sem o prefixo data:) */
  function readFile(file, asBase64) {
    return new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(asBase64 ? String(r.result).split(",")[1] || "" : String(r.result));
      r.onerror = () => reject(new Error("Não consegui ler esse arquivo."));
      if (asBase64) r.readAsDataURL(file); else r.readAsText(file);
    });
  }
  function dropZoneHtml(id, hint) {
    return `<label class="v07-drop" data-drop="${id}">${ic("upload")}<b data-drop-name>Solte um arquivo aqui ou clique pra escolher</b>
      <span>${esc(hint)}</span><input type="file" class="hidden" data-drop-input></label>`;
  }
  function bindDrop(host, id, onFile) {
    const zone = host.querySelector(`[data-drop="${id}"]`);
    if (!zone) return;
    const input = zone.querySelector("[data-drop-input]");
    input.onchange = () => { if (input.files[0]) onFile(input.files[0], zone); };
    ["dragover", "dragenter"].forEach((ev) => zone.addEventListener(ev, (e) => { e.preventDefault(); zone.classList.add("over"); }));
    ["dragleave", "drop"].forEach((ev) => zone.addEventListener(ev, (e) => { e.preventDefault(); zone.classList.remove("over"); }));
    zone.addEventListener("drop", (e) => { const f = e.dataTransfer.files[0]; if (f) onFile(f, zone); });
  }

  /* ---- Conversor ---- */
  const CONVERT_KINDS = [
    ["pdf-texto", "PDF para texto", "Extrai o texto de um PDF.", true],
    ["imagem", "Converter imagem", "Troca o formato da imagem (png, jpg, webp…).", true],
    ["json-csv", "JSON para CSV", "Transforma uma lista JSON em planilha CSV.", false],
    ["csv-json", "CSV para JSON", "Transforma CSV em JSON.", false],
    ["qr", "Texto para QR Code", "Gera um QR Code do texto ou link.", false],
    ["zip", "Compactar (ZIP)", "Compacta o conteúdo enviado.", true],
    ["base64", "Base64", "Codifica ou decodifica em Base64.", false],
    ["hash", "Hash", "Calcula hash (SHA-256 e amigos) do conteúdo.", false],
  ];
  APP_RENDER.conversor = async (host) => {
    let fileData = null; // {name, content}
    host.innerHTML = `
      <div class="v07-app-grid">
        <div class="v07-card">
          <h3>${ic("swap", "sm")}<span>Converter</span></h3>
          <label class="v07-label" for="v07-conv-kind">Tipo de conversão</label>
          <select class="v07-select" id="v07-conv-kind">
            ${CONVERT_KINDS.map(([id, label]) => `<option value="${id}">${esc(label)}</option>`).join("")}
          </select>
          <p class="v07-hint" data-conv-desc></p>
          <label class="v07-label">Arquivo</label>
          ${dropZoneHtml("conv", "ou cole o conteúdo no campo abaixo")}
          <label class="v07-label" for="v07-conv-text">Ou cole o conteúdo</label>
          <textarea class="v07-textarea mono" id="v07-conv-text" rows="6" placeholder="Cole aqui o texto, JSON, CSV, link…"></textarea>
          <label class="v07-label" for="v07-conv-opt">Opção (formato de destino, algoritmo…)</label>
          <input class="v07-input" id="v07-conv-opt" type="text" placeholder="ex.: png · jpg · sha256 · decode — vazio usa o padrão" autocomplete="off">
          <button type="button" class="v07-btn primary" data-conv-run style="margin-top:16px;width:100%;padding:12px">${ic("swap", "sm")}<span>Converter</span></button>
        </div>
        <div class="v07-card">
          <h3>${ic("check", "sm")}<span>Resultado</span></h3>
          <div data-conv-result>${emptyHtml("swap", "Nada convertido ainda", "Escolha o tipo, envie um arquivo ou cole o conteúdo e aperte Converter.")}</div>
        </div>
      </div>`;
    const kindSel = host.querySelector("#v07-conv-kind");
    const descEl = host.querySelector("[data-conv-desc]");
    const textEl = host.querySelector("#v07-conv-text");
    const resultEl = host.querySelector("[data-conv-result]");
    const kindInfo = () => CONVERT_KINDS.find((k) => k[0] === kindSel.value);
    const paintDesc = () => { descEl.textContent = kindInfo()[2]; };
    kindSel.onchange = () => { paintDesc(); fileData = null; host.querySelector("[data-drop-name]").textContent = "Solte um arquivo aqui ou clique pra escolher"; };
    paintDesc();
    bindDrop(host, "conv", async (file, zone) => {
      try {
        const binary = kindInfo()[3];
        fileData = { name: file.name, content: await readFile(file, binary) };
        zone.querySelector("[data-drop-name]").textContent = file.name;
        if (!binary) textEl.value = fileData.content;
        toast(`Arquivo pronto: ${file.name}`);
      } catch (e) { toast(errMsg(e), true); }
    });
    host.querySelector("[data-conv-run]").onclick = async (e) => {
      const content = fileData ? fileData.content : textEl.value;
      if (!content || !String(content).trim()) { toast("Envie um arquivo ou cole um conteúdo primeiro.", true); textEl.focus(); return; }
      const opt = host.querySelector("#v07-conv-opt").value.trim();
      busy(e.currentTarget, true, "Convertendo…");
      resultEl.innerHTML = loadingHtml("Convertendo…");
      try {
        const r = await api("/api/apps/convert", {
          kind: kindSel.value, content,
          options: { ...(opt ? { format: opt, option: opt } : {}), ...(fileData ? { filename: fileData.name } : {}) },
        });
        const out = typeof r === "string" ? r : (r.result ?? r.output ?? r.text ?? r.content ?? r.data ?? "");
        const dataUrl = r.dataUrl || r.dataURL || (typeof out === "string" && out.startsWith("data:") ? out : "");
        const filename = r.filename || `convertido-${kindSel.value}.txt`;
        resultEl.innerHTML = `
          ${r.message ? `<p class="v07-hint" style="margin-top:0">${esc(r.message)}</p>` : ""}
          ${dataUrl ? `<img src="${esc(dataUrl)}" alt="Resultado da conversão" style="max-width:100%;border-radius:12px;border:1px solid var(--border)">`
            : `<pre class="v07-pre tall">${esc(typeof out === "string" ? out : pretty(out))}</pre>`}
          <div class="v07-row" style="margin-top:13px">
            <button type="button" class="v07-btn small primary" data-conv-download>${ic("download", "sm")}<span>Baixar resultado</span></button>
            ${!dataUrl ? `<button type="button" class="v07-btn small" data-conv-copy>${ic("copy", "sm")}<span>Copiar</span></button>` : ""}
          </div>`;
        resultEl.querySelector("[data-conv-download]").onclick = () => {
          if (dataUrl) { const a = document.createElement("a"); a.href = dataUrl; a.download = filename; a.click(); }
          else if (r.base64) {
            const bytes = Uint8Array.from(atob(r.base64), (ch) => ch.charCodeAt(0));
            downloadBlob(new Blob([bytes], { type: r.mime || "application/octet-stream" }), filename);
          } else downloadBlob(typeof out === "string" ? out : pretty(out), filename, r.mime || "text/plain;charset=utf-8");
        };
        resultEl.querySelector("[data-conv-copy]")?.addEventListener("click", () => copyText(typeof out === "string" ? out : pretty(out), "Resultado copiado."));
      } catch (err) { resultEl.innerHTML = errorHtml(err); resultEl.querySelector("[data-v07-retry]")?.addEventListener("click", () => host.querySelector("[data-conv-run]").click()); }
      finally { busy(e.currentTarget, false); }
    };
  };

  /* ---- Monitor ---- */
  const pct = (v) => {
    const n = Number(v);
    if (!isFinite(n)) return null;
    return Math.max(0, Math.min(100, n <= 1 ? n * 100 : n));
  };
  const meterHtml = (label, value, detail) => {
    const p = pct(value);
    if (p === null) return "";
    return `<div class="v07-meter"><div class="v07-meter-head"><span>${esc(label)}${detail ? ` · ${esc(detail)}` : ""}${p > 90 ? " · crítico" : p > 75 ? " · atenção" : ""}</span><b>${p.toFixed(0)}%</b></div>
      <div class="v07-meter-bar"><div class="v07-meter-fill ${p > 90 ? "bad" : p > 75 ? "warn" : ""}" style="width:${p}%"></div></div></div>`;
  };
  APP_RENDER.monitor = async (host) => {
    host.innerHTML = `<div class="v07-row" style="margin-bottom:14px">
        <span class="v07-grow" style="color:var(--muted);font-size:14px">Como este computador está agora. Atualiza sozinho a cada 5 segundos.</span>
        <button type="button" class="v07-btn small" data-mon-refresh>${ic("refresh", "sm")}<span>Atualizar agora</span></button>
      </div><div data-mon-body>${loadingHtml("Medindo…")}</div>`;
    const bodyEl = host.querySelector("[data-mon-body]");
    const load = async () => {
      try {
        const d = await api("/api/apps/monitor");
        const cpu = d.cpu?.percent ?? d.cpuPercent ?? d.cpu;
        const mem = d.memory || d.mem || {};
        const memPct = mem.percent ?? d.memoryPercent ?? (mem.used && mem.total ? (mem.used / mem.total) * 100 : null);
        const disk = d.disk || {};
        const diskPct = disk.percent ?? d.diskPercent ?? (disk.used && disk.total ? (disk.used / disk.total) * 100 : null);
        const procs = d.processes || d.topProcesses || [];
        const meters = meterHtml("Processador (CPU)", cpu, d.cpu?.cores ? `${d.cpu.cores} núcleos` : "")
          + meterHtml("Memória", memPct, mem.usedLabel || "")
          + meterHtml("Disco", diskPct, disk.freeLabel || "");
        bodyEl.innerHTML = `
          <div class="v07-app-grid">
            <div class="v07-card"><h3>${ic("cpu", "sm")}<span>Uso agora</span></h3>
              ${meters || `<pre class="v07-pre">${esc(pretty(d))}</pre>`}
              ${d.uptime ? `<p class="v07-hint">Ligado há ${esc(d.uptime)}.</p>` : ""}
            </div>
            <div class="v07-card"><h3>${ic("activity", "sm")}<span>Processos que mais usam</span></h3>
              ${Array.isArray(procs) && procs.length ? `<div class="v07-table-wrap" style="max-height:360px"><table class="v07-table">
                <thead><tr><th>Processo</th><th>CPU</th><th>Memória</th></tr></thead><tbody>
                ${procs.slice(0, 20).map((p) => `<tr><td title="${esc(p.name || p.command || "")}">${esc(p.name || p.command || p.pid || "—")}</td>
                  <td>${esc(p.cpu ?? p.cpuPercent ?? "—")}${p.cpu !== undefined || p.cpuPercent !== undefined ? "%" : ""}</td>
                  <td>${esc(p.memory ?? p.mem ?? p.memoryPercent ?? "—")}</td></tr>`).join("")}
                </tbody></table></div>`
              : `<p class="v07-hint">Sem lista de processos neste build.</p>`}
            </div>
          </div>`;
      } catch (e) {
        bodyEl.innerHTML = errorHtml(e);
        bodyEl.querySelector("[data-v07-retry]")?.addEventListener("click", load);
        S.timers.forEach(clearInterval); S.timers = [];
      }
    };
    host.querySelector("[data-mon-refresh]").onclick = load;
    await load();
    if (S.view === "apps" && appTab === "monitor") S.timers.push(setInterval(() => { if (!document.hidden) load(); }, 5000));
  };

  /* ---- SSH ---- */
  APP_RENDER.ssh = async (host) => {
    let servers = [];
    try { const d = await api("/api/apps/ssh"); servers = d.servers || d.items || []; } catch { servers = []; }
    host.innerHTML = `
      <div class="v07-card">
        <h3>${ic("server", "sm")}<span>Rodar comando num servidor SSH</span></h3>
        <p class="v07-hint" style="margin-top:0">Servidores cadastrados aparecem na lista. O comando só roda depois da sua confirmação, e a saída aparece aqui.</p>
        <label class="v07-label" for="v07-ssh-server">Servidor</label>
        ${servers.length ? `<select class="v07-select" id="v07-ssh-server">${servers.map((s) =>
            `<option value="${esc(s.id)}">${esc(s.name || s.host || s.id)}${s.host && s.name ? ` · ${esc(s.host)}` : ""}</option>`).join("")}</select>`
          : `<input class="v07-input" id="v07-ssh-server" type="text" placeholder="ID do servidor cadastrado (nenhum listado neste build)" autocomplete="off">`}
        <label class="v07-label" for="v07-ssh-cmd">Comando</label>
        <textarea class="v07-textarea mono" id="v07-ssh-cmd" rows="3" spellcheck="false" placeholder="ex.: uptime && df -h"></textarea>
        <button type="button" class="v07-btn primary" data-ssh-run style="margin-top:14px">${ic("terminal", "sm")}<span>Rodar comando</span></button>
        <div data-ssh-out style="margin-top:14px"></div>
      </div>`;
    const outEl = host.querySelector("[data-ssh-out]");
    host.querySelector("[data-ssh-run]").onclick = async (e) => {
      const serverId = host.querySelector("#v07-ssh-server").value.trim();
      const command = host.querySelector("#v07-ssh-cmd").value.trim();
      if (!serverId) { toast("Escolha ou informe o servidor.", true); return; }
      if (!command) { toast("Escreva o comando primeiro.", true); host.querySelector("#v07-ssh-cmd").focus(); return; }
      const ok = await confirmModal("Rodar este comando no servidor?",
        "Confira antes: ele executa de verdade no servidor escolhido.", "Rodar", false,
        `<pre class="v07-pre">${esc(command)}</pre>`);
      if (!ok) return;
      busy(e.currentTarget, true, "Rodando…");
      outEl.innerHTML = loadingHtml("Esperando o servidor responder…");
      try {
        const r = await api("/api/apps/ssh/run", { serverId, command });
        const out = typeof r === "string" ? r : (r.output ?? r.stdout ?? r.result ?? "");
        outEl.innerHTML = `${r.exitCode !== undefined ? `<span class="v07-chip ${r.exitCode === 0 ? "ok" : "bad"}">${ic(r.exitCode === 0 ? "check" : "x", "sm")}código de saída ${esc(r.exitCode)}</span>` : ""}
          <pre class="v07-pre tall">${esc(out || "(sem saída)")}${r.stderr ? "\n" + esc(r.stderr) : ""}</pre>`;
      } catch (err) { outEl.innerHTML = errorHtml(err); outEl.querySelector("[data-v07-retry]")?.addEventListener("click", () => host.querySelector("[data-ssh-run]").click()); }
      finally { busy(e.currentTarget, false); }
    };
  };

  /* ---- Correio ---- */
  APP_RENDER.correio = async (host) => {
    host.innerHTML = `
      <div class="v07-app-grid">
        <div class="v07-card">
          <div class="v07-row"><h3 class="v07-grow" style="margin:0">${ic("mail", "sm")} <span>Caixa de entrada</span></h3>
            <button type="button" class="v07-btn small" data-mail-refresh>${ic("refresh", "sm")}<span>Atualizar</span></button></div>
          <p class="v07-hint">Via conector de e-mail conectado em Conectores.</p>
          <div data-mail-list style="margin-top:12px">${loadingHtml("Buscando e-mails…")}</div>
        </div>
        <div class="v07-card">
          <h3>${ic("send", "sm")}<span>Escrever e-mail</span></h3>
          <label class="v07-label" for="v07-mail-to">Para</label>
          <input class="v07-input" id="v07-mail-to" type="email" placeholder="nome@exemplo.com" autocomplete="off">
          <label class="v07-label" for="v07-mail-subject">Assunto</label>
          <input class="v07-input" id="v07-mail-subject" type="text" placeholder="Assunto do e-mail" autocomplete="off">
          <label class="v07-label" for="v07-mail-body">Mensagem</label>
          <textarea class="v07-textarea" id="v07-mail-body" rows="7" placeholder="Escreva sua mensagem…"></textarea>
          <button type="button" class="v07-btn primary" data-mail-send style="margin-top:14px;width:100%;padding:12px">${ic("send", "sm")}<span>Enviar</span></button>
        </div>
      </div>`;
    const listEl = host.querySelector("[data-mail-list]");
    const load = async () => {
      listEl.innerHTML = loadingHtml("Buscando e-mails…");
      try {
        const d = await api("/api/apps/mail/inbox");
        const mails = d.messages || d.items || d.emails || [];
        if (!mails.length) { listEl.innerHTML = emptyHtml("mail", "Nenhum e-mail por aqui", "Se o conector de e-mail estiver conectado, as mensagens recentes aparecem nesta lista."); return; }
        listEl.innerHTML = `<div class="v07-list" style="max-height:460px">${mails.map((m, i) =>
          `<button type="button" class="v07-mail-item" data-mail="${i}"><b>${esc(m.subject || "(sem assunto)")}</b>
           <span>${esc(m.from || m.sender || "")}${m.date || m.created ? " · " + esc(fmtWhen(m.date || m.created)) : ""}</span>
           ${m.snippet || m.preview ? `<span>${esc(m.snippet || m.preview)}</span>` : ""}</button>`).join("")}</div>`;
        listEl.querySelectorAll("[data-mail]").forEach((b) => b.onclick = () => {
          const m = mails[Number(b.dataset.mail)];
          modal({ title: m.subject || "(sem assunto)", iconName: "mail",
            sub: `${m.from || m.sender || ""}${m.date || m.created ? " · " + fmtWhen(m.date || m.created) : ""}`,
            bodyHtml: `<pre class="v07-pre tall" style="white-space:pre-wrap">${esc(m.body || m.text || m.snippet || m.preview || "(sem conteúdo)")}</pre>`,
            actions: [{ id: "reply", label: "Responder" }, { id: "ok", label: "Fechar", primary: true }] })
            .then((v) => {
              if (v === "reply") {
                host.querySelector("#v07-mail-to").value = m.fromEmail || m.from || "";
                host.querySelector("#v07-mail-subject").value = "Re: " + (m.subject || "");
                host.querySelector("#v07-mail-body").focus();
              }
            });
        });
      } catch (e) { listEl.innerHTML = errorHtml(e); listEl.querySelector("[data-v07-retry]")?.addEventListener("click", load); }
    };
    host.querySelector("[data-mail-refresh]").onclick = load;
    host.querySelector("[data-mail-send]").onclick = async (e) => {
      const to = host.querySelector("#v07-mail-to").value.trim();
      const subject = host.querySelector("#v07-mail-subject").value.trim();
      const bodyText = host.querySelector("#v07-mail-body").value;
      if (!to || !subject || !bodyText.trim()) { toast("Preencha para, assunto e mensagem.", true); return; }
      const ok = await confirmModal("Enviar este e-mail?", `Para ${to} — “${subject}”.`, "Enviar");
      if (!ok) return;
      busy(e.currentTarget, true, "Enviando…");
      try {
        await api("/api/apps/mail/send", { to, subject, body: bodyText });
        toast("E-mail enviado.");
        host.querySelector("#v07-mail-body").value = "";
        host.querySelector("#v07-mail-subject").value = "";
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(e.currentTarget, false); }
    };
    load();
  };

  /* ---- Transferência ---- */
  APP_RENDER.transfer = async (host) => {
    host.innerHTML = `
      <div class="v07-app-grid">
        <div class="v07-card">
          <h3>${ic("share", "sm")}<span>Enviar</span></h3>
          <p class="v07-hint" style="margin-top:0">Gere um código, mande o texto ou arquivo, e a outra pessoa recebe com o mesmo código.</p>
          <button type="button" class="v07-btn" data-tr-start>${ic("qr", "sm")}<span>Gerar código de transferência</span></button>
          <div data-tr-code style="margin-top:14px"></div>
          <label class="v07-label" for="v07-tr-text">Texto pra enviar</label>
          <textarea class="v07-textarea" id="v07-tr-text" rows="4" placeholder="Cole o texto aqui…"></textarea>
          <label class="v07-label">Ou arquivo</label>
          ${dropZoneHtml("transfer", "o arquivo vai junto com o código")}
          <button type="button" class="v07-btn primary" data-tr-push style="margin-top:14px;width:100%;padding:12px">${ic("upload", "sm")}<span>Enviar com o código</span></button>
        </div>
        <div class="v07-card">
          <h3>${ic("download", "sm")}<span>Receber</span></h3>
          <label class="v07-label" for="v07-tr-pull-code">Código que você recebeu</label>
          <input class="v07-input v07-mono" id="v07-tr-pull-code" type="text" placeholder="ex.: 482 913" autocomplete="off" style="text-transform:uppercase">
          <button type="button" class="v07-btn primary" data-tr-pull style="margin-top:14px;width:100%;padding:12px">${ic("download", "sm")}<span>Receber</span></button>
          <div data-tr-result style="margin-top:14px"></div>
        </div>
      </div>`;
    let code = "";
    let fileData = null;
    const codeEl = host.querySelector("[data-tr-code]");
    host.querySelector("[data-tr-start]").onclick = async (e) => {
      busy(e.currentTarget, true, "Gerando…");
      try {
        const r = await api("/api/apps/transfer/start", {});
        code = String(r.code || r.id || "");
        if (!code) throw new Error("O servidor não devolveu um código. Tente de novo.");
        codeEl.innerHTML = `<div class="v07-code-big">${esc(code)}</div>
          <div class="v07-row" style="margin-top:11px;justify-content:center">
            <button type="button" class="v07-btn small" data-tr-copy>${ic("copy", "sm")}<span>Copiar código</span></button>
          </div>
          <p class="v07-hint" style="text-align:center">Passe esse código pra quem vai receber.${r.expiresAt ? ` Vale até ${esc(fmtWhen(r.expiresAt))}.` : ""}</p>`;
        codeEl.querySelector("[data-tr-copy]").onclick = () => copyText(code, "Código copiado.");
      } catch (err) { codeEl.innerHTML = errorHtml(err); }
      finally { busy(e.currentTarget, false); }
    };
    bindDrop(host, "transfer", async (file, zone) => {
      try {
        fileData = { name: file.name, content: await readFile(file, true) };
        zone.querySelector("[data-drop-name]").textContent = file.name;
      } catch (e) { toast(errMsg(e), true); }
    });
    host.querySelector("[data-tr-push]").onclick = async (e) => {
      const text = host.querySelector("#v07-tr-text").value;
      if (!code) { toast("Gere o código primeiro.", true); return; }
      if (!text.trim() && !fileData) { toast("Escreva um texto ou escolha um arquivo.", true); return; }
      busy(e.currentTarget, true, "Enviando…");
      try {
        await api("/api/apps/transfer/push", {
          code, text: text || undefined, content: fileData ? fileData.content : text,
          filename: fileData?.name, encoding: fileData ? "base64" : "text",
        });
        toast("Enviado. Quem tiver o código já pode receber.");
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(e.currentTarget, false); }
    };
    host.querySelector("[data-tr-pull]").onclick = async (e) => {
      const pullCode = host.querySelector("#v07-tr-pull-code").value.trim();
      const resultEl = host.querySelector("[data-tr-result]");
      if (!pullCode) { toast("Digite o código que você recebeu.", true); return; }
      busy(e.currentTarget, true, "Recebendo…");
      resultEl.innerHTML = loadingHtml("Buscando a transferência…");
      try {
        const r = await api("/api/apps/transfer/pull", { code: pullCode });
        const text = r.text || (r.encoding !== "base64" ? r.content : "") || "";
        resultEl.innerHTML = `
          ${r.filename ? `<p class="v07-hint" style="margin-top:0">${ic("file", "sm")} ${esc(r.filename)}</p>` : ""}
          ${text ? `<pre class="v07-pre tall">${esc(text)}</pre>` : ""}
          <div class="v07-row" style="margin-top:12px">
            ${text ? `<button type="button" class="v07-btn small" data-tr-copy-text>${ic("copy", "sm")}<span>Copiar texto</span></button>` : ""}
            <button type="button" class="v07-btn small primary" data-tr-download>${ic("download", "sm")}<span>Baixar</span></button>
          </div>`;
        resultEl.querySelector("[data-tr-copy-text]")?.addEventListener("click", () => copyText(text, "Texto copiado."));
        resultEl.querySelector("[data-tr-download]").onclick = () => {
          if (r.encoding === "base64" && r.content) {
            const bytes = Uint8Array.from(atob(r.content), (ch) => ch.charCodeAt(0));
            downloadBlob(new Blob([bytes]), r.filename || "transferencia.bin");
          } else downloadBlob(text || pretty(r), r.filename || "transferencia.txt");
        };
      } catch (err) { resultEl.innerHTML = errorHtml(err); }
      finally { busy(e.currentTarget, false); }
    };
  };

  /* ---- Ferramentas avançadas ---- */
  APP_RENDER.avancadas = async (host) => {
    host.innerHTML = `
      <p class="v07-hint" style="margin:0 0 16px">Ferramentas de bastidor. Cada botão chama o servidor e mostra a resposta aqui embaixo, sem esconder nada.</p>
      <div class="v07-adv-grid">
        <div class="v07-card"><h3>${ic("layers", "sm")}<span>Mapa do código</span></h3>
          <p>Resumo da estrutura do projeto (arquivos, funções e ligações).</p>
          <button type="button" class="v07-btn small" data-adv="codemap">${ic("play", "sm")}<span>Gerar mapa</span></button></div>
        <div class="v07-card"><h3>${ic("brain", "sm")}<span>Memória semântica</span></h3>
          <p>Busca nas memórias do projeto pelo significado, não só pela palavra.</p>
          <input class="v07-input" data-adv-q type="text" placeholder="o que você procura?" autocomplete="off" style="margin-bottom:10px">
          <button type="button" class="v07-btn small" data-adv="semantic">${ic("search", "sm")}<span>Buscar na memória</span></button></div>
        <div class="v07-card"><h3>${ic("phone", "sm")}<span>Android</span></h3>
          <p>Aparelhos Android conectados (USB/depuração) que o FreeCode enxerga.</p>
          <button type="button" class="v07-btn small" data-adv="android">${ic("refresh", "sm")}<span>Listar aparelhos</span></button></div>
        <div class="v07-card"><h3>${ic("shield", "sm")}<span>Cópia isolada</span></h3>
          <p>Cópia separada do projeto pra experimentar sem tocar no original. Depois você integra ou descarta.</p>
          <input class="v07-input" data-adv-workdir type="text" placeholder="pasta da cópia (preenche ao iniciar)" autocomplete="off" style="margin-bottom:10px">
          <div class="v07-row">
            <button type="button" class="v07-btn small" data-adv="isolated-start">${ic("play", "sm")}<span>Iniciar cópia</span></button>
            <button type="button" class="v07-btn small" data-adv="isolated-diff">${ic("eye", "sm")}<span>Ver diff</span></button>
            <button type="button" class="v07-btn small" data-adv="isolated-integrate">${ic("check", "sm")}<span>Integrar</span></button>
            <button type="button" class="v07-btn small danger" data-adv="isolated-discard">${ic("trash", "sm")}<span>Descartar</span></button>
          </div></div>
        <div class="v07-card"><h3>${ic("server", "sm")}<span>Publicar em VPS</span></h3>
          <p>Envia o projeto pra sua VPS via SSH com chave (sem senha). Primeiro simula e mostra o plano; só envia com sua confirmação.</p>
          <input class="v07-input" data-adv-vps-host type="text" placeholder="host (ex.: 203.0.113.10 ou servidor.exemplo.com)" autocomplete="off" style="margin-bottom:8px">
          <input class="v07-input" data-adv-vps-user type="text" placeholder="usuário SSH (ex.: ubuntu)" autocomplete="off" style="margin-bottom:8px">
          <input class="v07-input" data-adv-vps-dir type="text" placeholder="pasta remota (ex.: /var/www/app)" autocomplete="off" style="margin-bottom:10px">
          <button type="button" class="v07-btn small" data-adv="vps">${ic("upload", "sm")}<span>Simular e publicar…</span></button></div>
        <div class="v07-card"><h3>${ic("record", "sm")}<span>Gravar passos e virar skill</span></h3>
          <p>Descreva os passos (um por linha) e salve como rascunho de skill pra automatizar depois.</p>
          <input class="v07-input" data-adv-rec type="text" placeholder="nome da skill (ex.: publicar no blog)" autocomplete="off" style="margin-bottom:8px">
          <textarea class="v07-textarea" data-adv-rec-steps rows="3" placeholder="um passo por linha: abrir a página, clicar em novo post, colar o texto…"></textarea>
          <div class="v07-row" style="margin-top:10px">
            <button type="button" class="v07-btn small" data-adv="recorder">${ic("check", "sm")}<span>Salvar rascunho</span></button>
            <button type="button" class="v07-btn small" data-adv="recorder-list">${ic("layers", "sm")}<span>Ver rascunhos</span></button>
          </div></div>
      </div>
      <div data-adv-out style="margin-top:18px"></div>`;
    const outEl = host.querySelector("[data-adv-out]");
    const show = (title, data) => {
      outEl.innerHTML = `<div class="v07-card"><div class="v07-row"><h3 class="v07-grow" style="margin:0">${ic("terminal", "sm")} <span>${esc(title)}</span></h3>
        <button type="button" class="v07-btn small" data-adv-copy>${ic("copy", "sm")}<span>Copiar</span></button></div>
        <pre class="v07-pre tall">${esc(typeof data === "string" ? data : pretty(data))}</pre></div>`;
      outEl.querySelector("[data-adv-copy]").onclick = () => copyText(typeof data === "string" ? data : pretty(data), "Resposta copiada.");
      outEl.scrollIntoView({ behavior: "smooth", block: "nearest" });
    };
    const run = async (btn, title, fn) => {
      busy(btn, true, "Chamando…"); outEl.innerHTML = loadingHtml("Chamando o servidor…");
      try { show(title, await fn()); }
      catch (e) { outEl.innerHTML = errorHtml(e); outEl.querySelector("[data-v07-retry]")?.addEventListener("click", () => run(btn, title, fn)); }
      finally { busy(btn, false); }
    };
    host.querySelectorAll("[data-adv]").forEach((btn) => btn.onclick = async () => {
      const kind = btn.dataset.adv;
      if (kind === "codemap") run(btn, "Mapa do código", () => api("/api/codemap"));
      else if (kind === "semantic") {
        const q = host.querySelector("[data-adv-q]").value.trim();
        if (!q) { toast("Escreva o que você procura na memória.", true); host.querySelector("[data-adv-q]").focus(); return; }
        run(btn, `Memória: “${q}”`, () => api("/api/memory/semantic?q=" + encodeURIComponent(q)));
      } else if (kind === "android") run(btn, "Aparelhos Android", () => api("/api/android/devices"));
      else if (kind.startsWith("isolated-")) {
        const workDirInput = host.querySelector("[data-adv-workdir]");
        const workDir = workDirInput.value.trim();
        if (kind === "isolated-start") {
          run(btn, "Cópia isolada iniciada", async () => {
            const r = await api("/api/isolated/start", {});
            const dir = r.workDir || r.dir || r.path || "";
            if (dir) workDirInput.value = dir;
            return r;
          });
        } else {
          if (!workDir) { toast("Inicie a cópia isolada primeiro (ou cole a pasta dela).", true); workDirInput.focus(); return; }
          if (kind === "isolated-diff") run(btn, "Diff da cópia isolada", () => api("/api/isolated/diff", { workDir }));
          else if (kind === "isolated-integrate") {
            const ok = await confirmModal("Integrar a cópia isolada?", "As mudanças da cópia entram no projeto de verdade. Confira o diff antes.", "Integrar");
            if (ok) run(btn, "Cópia integrada", () => api("/api/isolated/integrate", { workDir }));
          } else if (kind === "isolated-discard") {
            const ok = await confirmModal("Descartar a cópia isolada?", "A cópia e tudo que mudou nela são apagados. O projeto original não é tocado.", "Descartar", true);
            if (ok) run(btn, "Cópia descartada", () => api("/api/isolated/discard", { workDir }));
          }
        }
      } else if (kind === "vps") {
        const hostVps = host.querySelector("[data-adv-vps-host]").value.trim();
        const user = host.querySelector("[data-adv-vps-user]").value.trim();
        const remoteDir = host.querySelector("[data-adv-vps-dir]").value.trim();
        if (!hostVps || !user || !remoteDir) { toast("Preencha host, usuário SSH e pasta remota.", true); return; }
        run(btn, "Plano de publicação (simulação)", async () => {
          const plan = await api("/api/vps/deploy", { host: hostVps, user, remoteDir, dryRun: true });
          const ok = await confirmModal("Publicar de verdade?",
            `Simulação pronta (veja o plano no painel). Enviar o projeto para ${user}@${hostVps}:${remoteDir}?`,
            "Publicar agora");
          if (!ok) return plan;
          return api("/api/vps/deploy", { host: hostVps, user, remoteDir, confirm: true });
        });
      } else if (kind === "recorder") {
        const name = host.querySelector("[data-adv-rec]").value.trim();
        const steps = host.querySelector("[data-adv-rec-steps]").value.split("\n").map((t) => t.trim()).filter(Boolean)
          .map((text) => ({ type: "click", text }));
        if (!name || !steps.length) { toast("Dê um nome e escreva pelo menos um passo.", true); return; }
        run(btn, "Rascunho de skill salvo", () => api("/api/recorder/save", { name, steps }));
      } else if (kind === "recorder-list") {
        run(btn, "Rascunhos do gravador", () => api("/api/recorder/list"));
      }
    });
  };

  /* ================= Conta + cofre + segundo plano ================= */
  RENDER.account = async (body) => {
    await loadAccount(false);
    if (!S.accountOk) {
      body.innerHTML = errorHtml(new Error(UNAVAILABLE));
      body.querySelector("[data-v07-retry]")?.addEventListener("click", () => { body.innerHTML = loadingHtml(); RENDER.account(body); });
      return;
    }
    const a = S.account || {};
    const cur = currentAccount();
    const accounts = Array.isArray(a.accounts) ? a.accounts : [];
    body.innerHTML = `
      <div class="v07-note" style="margin-bottom:18px">${ic("info", "sm")}<span>
        <b>Conta local neste computador; nuvem é fase 2.</b> ${esc(a.cloudNote || "Sua conta, senha e cofre ficam só nesta máquina.")}
        ${a.githubUser ? ` GitHub conectado: <b>${esc(a.githubUser)}</b>.` : ""}
        ${a.guestAllowed === false ? "" : " Usar sem conta continua liberado."}</span></div>

      ${cur ? `
      <div class="v07-card">
        <div class="v07-account-head">
          ${avatarHtml(cur, "v07-account-ava")}
          <div class="v07-grow"><b>${esc(cur.name || "Sua conta")}</b><span>${esc(cur.email || "sem e-mail")}</span>
            ${cur.lastLogin ? `<span>Último acesso: ${esc(fmtWhen(cur.lastLogin))}</span>` : ""}</div>
          <span class="v07-chip ok"><span class="v07-dot ok"></span>conectado</span>
          ${cur.googleLinked ? `<span class="v07-chip ok">Google vinculado</span>` : ""}
        </div>
        <div class="v07-row" style="margin-top:16px">
          <button type="button" class="v07-btn small" data-acct-lock>${ic("lock", "sm")}<span>Bloquear agora</span></button>
          <button type="button" class="v07-btn small" data-acct-logout>${ic("logout", "sm")}<span>Sair da conta</span></button>
        </div>
        <div class="v07-form-grid">
          <div><label class="v07-label" for="v07-prof-name">Nome</label>
            <input class="v07-input" id="v07-prof-name" type="text" value="${esc(cur.name || "")}" autocomplete="name"></div>
          <div><label class="v07-label" for="v07-prof-email">E-mail</label>
            <input class="v07-input" id="v07-prof-email" type="email" value="${esc(cur.email || "")}" autocomplete="email"></div>
        </div>
        <label class="v07-label" for="v07-prof-avatar">Foto (endereço da imagem, opcional)</label>
        <input class="v07-input" id="v07-prof-avatar" type="url" value="${esc(cur.avatar || "")}" placeholder="https://… ou deixe vazio pras iniciais" autocomplete="off">
        <button type="button" class="v07-btn small primary" data-acct-profile style="margin-top:14px">${ic("check", "sm")}<span>Salvar perfil</span></button>
        ${cur.hasPassword === false ? `<p class="v07-hint">Esta conta entra pelo Google, sem senha local. Pra criar uma senha, desvincule o Google abaixo — ele pede uma senha nova pra você não ficar trancado fora.</p>` : `
        <div class="v07-form-grid">
          <div><label class="v07-label" for="v07-pass-cur">Senha atual</label>
            <input class="v07-input" id="v07-pass-cur" type="password" autocomplete="current-password"></div>
          <div><label class="v07-label" for="v07-pass-next">Nova senha</label>
            <input class="v07-input" id="v07-pass-next" type="password" autocomplete="new-password"></div>
        </div>
        <button type="button" class="v07-btn small" data-acct-password style="margin-top:14px">${ic("key", "sm")}<span>Trocar senha</span></button>`}
      </div>`
      : `
      <div class="v07-card">
        <h3>${ic("user", "sm")}<span>Criar conta local ou entrar</span></h3>
        <p class="v07-hint" style="margin-top:0">Com conta, você pode bloquear o FreeCode com senha e guardar segredos no cofre. Sem conta, tudo continua funcionando.</p>
        <div class="v07-tabs" style="margin-top:14px">
          <button type="button" class="v07-tab active" data-acct-tab="create">${ic("plus", "sm")}<span>Criar conta local</span></button>
          <button type="button" class="v07-tab" data-acct-tab="login">${ic("user", "sm")}<span>Entrar</span></button>
        </div>
        <div data-acct-form></div>
      </div>`}

      ${accounts.length > (cur ? 1 : 0) ? `
      <div class="v07-section"><div class="v07-card">
        <h3>${ic("users", "sm")}<span>Contas neste computador</span></h3>
        ${accounts.map((acc) => `
          <div class="v07-acct-row">${avatarHtml(acc)}
            <div class="v07-grow"><b style="display:block;font-size:14.5px">${esc(acc.name || "Conta")}</b>
              <span style="color:var(--faint);font-size:12.5px">${esc(acc.email || "")}${acc.lastLogin ? " · último acesso " + esc(fmtWhen(acc.lastLogin)) : ""}</span></div>
            ${cur && String(acc.id) === String(cur.id) ? `<span class="v07-chip ok">atual</span>`
              : `<button type="button" class="v07-btn small" data-acct-switch="${esc(acc.id)}" data-acct-name="${esc(acc.name || acc.email || "conta")}">Entrar</button>`}
          </div>`).join("")}
      </div></div>` : ""}

      <div class="v07-section" data-google-host>${loadingHtml("Lendo o login com Google…")}</div>
      <div class="v07-section" data-daemon-host>${loadingHtml("Lendo o segundo plano…")}</div>
      <div class="v07-section" data-vault-host>${loadingHtml("Lendo o cofre…")}</div>`;

    /* entrar / criar */
    const formHost = body.querySelector("[data-acct-form]");
    if (formHost) {
      const paintForm = (mode) => {
        body.querySelectorAll("[data-acct-tab]").forEach((b) => b.classList.toggle("active", b.dataset.acctTab === mode));
        formHost.innerHTML = `
          ${mode === "create" ? `<label class="v07-label" for="v07-acct-name">Seu nome</label>
            <input class="v07-input" id="v07-acct-name" type="text" placeholder="Como o FreeCode te chama" autocomplete="name">` : ""}
          <label class="v07-label" for="v07-acct-email">E-mail</label>
          <input class="v07-input" id="v07-acct-email" type="email" placeholder="voce@exemplo.com" autocomplete="email">
          <label class="v07-label" for="v07-acct-pass">Senha</label>
          <input class="v07-input" id="v07-acct-pass" type="password" placeholder="${mode === "create" ? "Crie uma senha pra bloquear o app" : "Sua senha"}" autocomplete="${mode === "create" ? "new-password" : "current-password"}">
          <label class="v07-check"><input type="checkbox" id="v07-acct-remember" checked><span>Lembrar de mim neste computador</span></label>
          <p class="v07-hint" data-acct-error style="color:var(--danger)"></p>
          <button type="button" class="v07-btn primary" data-acct-submit style="width:100%;padding:13px;margin-top:10px">
            ${ic(mode === "create" ? "plus" : "user", "sm")}<span>${mode === "create" ? "Criar conta local" : "Entrar"}</span></button>`;
        const submit = async (e) => {
          const email = formHost.querySelector("#v07-acct-email").value.trim();
          const password = formHost.querySelector("#v07-acct-pass").value;
          const name = formHost.querySelector("#v07-acct-name")?.value.trim() || "";
          const remember = formHost.querySelector("#v07-acct-remember").checked;
          const errEl = formHost.querySelector("[data-acct-error]");
          if (!email || !password || (mode === "create" && !name)) { errEl.textContent = "Preencha todos os campos."; return; }
          busy(e.currentTarget, true, mode === "create" ? "Criando…" : "Entrando…"); errEl.textContent = "";
          try {
            const r = await api(`/api/account/${mode === "create" ? "create" : "login"}`, { name, email, password, remember });
            if (r.session) setSession(r.session);
            await loadAccount(false);
            toast(mode === "create" ? "Conta local criada. Bem-vindo!" : "Você entrou. Bom trabalho!");
            RENDER.account(body);
          } catch (err) { busy(e.currentTarget, false); errEl.textContent = errMsg(err); }
        };
        formHost.querySelector("[data-acct-submit]").onclick = submit;
        formHost.querySelectorAll("input").forEach((inp) => inp.addEventListener("keydown", (e) => {
          if (e.key === "Enter") formHost.querySelector("[data-acct-submit]").click();
        }));
      };
      body.querySelectorAll("[data-acct-tab]").forEach((b) => b.onclick = () => paintForm(b.dataset.acctTab));
      paintForm("create");
    }

    body.querySelectorAll("[data-acct-switch]").forEach((btn) => btn.onclick = () => {
      modal({ title: `Entrar como ${btn.dataset.acctName}`, iconName: "lock", sub: "Digite a senha dessa conta pra trocar.",
        bodyHtml: `<label class="v07-label" for="v07-switch-pass">Senha</label>
          <input class="v07-input" id="v07-switch-pass" type="password" autocomplete="current-password">
          <p class="v07-hint" data-switch-error style="color:var(--danger)"></p>`,
        actions: [{ id: "cancel", label: "Cancelar" },
          { id: "ok", label: "Entrar", primary: true, onClick: (back, close) => {
              const password = back.querySelector("#v07-switch-pass").value;
              const errEl = back.querySelector("[data-switch-error]");
              if (!password) { errEl.textContent = "Digite a senha."; return false; }
              const b = back.querySelector('[data-act="ok"]'); busy(b, true, "Entrando…");
              api("/api/account/login", { id: btn.dataset.acctSwitch, password, remember: true })
                .then(async (r) => { if (r.session) setSession(r.session); close("ok"); await loadAccount(false); toast("Conta trocada."); RENDER.account(body); })
                .catch((e) => { busy(b, false); errEl.textContent = errMsg(e); });
              return false;
            } }] });
    });

    body.querySelector("[data-acct-lock]")?.addEventListener("click", async () => {
      try { await api("/api/account/lock", {}); close(); await loadAccount(false); showLockScreen(); }
      catch (e) { toast(errMsg(e), true); }
    });
    body.querySelector("[data-acct-logout]")?.addEventListener("click", async () => {
      try { await api("/api/account/logout", {}); setSession(""); await loadAccount(false); toast("Você saiu da conta."); RENDER.account(body); }
      catch (e) { toast(errMsg(e), true); }
    });
    body.querySelector("[data-acct-profile]")?.addEventListener("click", async (e) => {
      busy(e.currentTarget, true, "Salvando…");
      try {
        await api("/api/account/profile", {
          name: body.querySelector("#v07-prof-name").value.trim(),
          email: body.querySelector("#v07-prof-email").value.trim(),
          avatar: body.querySelector("#v07-prof-avatar").value.trim(),
        });
        await loadAccount(false); toast("Perfil salvo."); RENDER.account(body);
      } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    });
    body.querySelector("[data-acct-password]")?.addEventListener("click", async (e) => {
      const current = body.querySelector("#v07-pass-cur").value;
      const next = body.querySelector("#v07-pass-next").value;
      if (!current || !next) { toast("Preencha a senha atual e a nova.", true); return; }
      busy(e.currentTarget, true, "Trocando…");
      try {
        await api("/api/account/password", { current, next });
        body.querySelector("#v07-pass-cur").value = ""; body.querySelector("#v07-pass-next").value = "";
        toast("Senha trocada.");
      } catch (err) { toast(errMsg(err), true); }
      finally { busy(e.currentTarget, false); }
    });

    renderGoogle(body.querySelector("[data-google-host]"), body, cur);
    renderDaemon(body.querySelector("[data-daemon-host]"));
    renderVault(body.querySelector("[data-vault-host]"));
  };


  /* ---- login com Google (OAuth + PKCE, loopback) ---- */
  async function renderGoogle(host, body, cur) {
    if (!host) return;
    let g;
    try { g = await api("/api/account/google/state"); }
    catch (e) {
      host.innerHTML = `<div class="v07-card"><h3>${ic("user", "sm")}<span>Entrar com Google</span></h3>${errorHtml(e)}</div>`;
      host.querySelector("[data-v07-retry]")?.addEventListener("click", () => renderGoogle(host, body, cur));
      return;
    }
    const linked = !!(cur && cur.googleLinked);
    host.innerHTML = `<div class="v07-card">
      <div class="v07-row"><h3 class="v07-grow" style="margin:0">${ic("user", "sm")} <span>Entrar com Google</span></h3>
        <span class="v07-chip ${g.configured ? "ok" : ""}">${g.configured ? "ativado" : "não ativado ainda"}</span></div>
      <p class="v07-hint" style="margin-top:8px">Abre o navegador do sistema, você entra na sua conta Google e volta pro FreeCode já logado — nome, e-mail e foto viram seu perfil aqui, com dados separados por conta. A conta continua <b>local neste computador</b>, com identidade do Google; nuvem e sincronização são fase 2. Sair ou desvincular apaga os tokens do Google guardados aqui.</p>
      ${linked ? `
        <p class="v07-hint">Sua conta atual está <b>vinculada ao Google</b>${cur.email ? ` (${esc(cur.email)})` : ""}.</p>
        <div class="v07-row">
          <button type="button" class="v07-btn small danger" data-google-unlink>${ic("x", "sm")}<span>Desvincular Google</span></button>
        </div>`
      : `
        <div class="v07-row" style="margin-top:10px">
          <button type="button" class="v07-btn primary" data-google-start ${g.configured ? "" : "disabled"}>${ic("user", "sm")}<span>${cur ? "Vincular minha conta ao Google" : "Entrar com Google"}</span></button>
        </div>
        ${g.configured ? "" : `<p class="v07-hint">Sem um Client ID registrado não tem botão mágico — o login local continua funcionando normalmente enquanto isso. Ative em 3 passos:</p>
        <ol class="v07-hint" style="line-height:1.7;padding-left:20px">
          <li>No <a href="https://console.cloud.google.com/" target="_blank" rel="noopener">Google Cloud Console</a> (grátis), crie um projeto e configure a tela de consentimento OAuth (externo; adicione seu e-mail como usuário de teste).</li>
          <li>Em <b>APIs e serviços → Credenciais → Criar credenciais → ID do cliente OAuth</b>, escolha o tipo <b>App para computador (Desktop app)</b>.</li>
          <li>Copie o <b>Client ID</b> (e o Client Secret, se aparecer) e cole aqui embaixo. Depois o botão acende.</li>
        </ol>`}
        <p class="v07-hint" data-google-status aria-live="polite"></p>`}
      <h3 style="margin-top:22px">${ic("settings", "sm")}<span>Configurações do login com Google</span></h3>
      <label class="v07-label" for="v07-google-client">Client ID (do seu projeto no Google Cloud)</label>
      <input class="v07-input" id="v07-google-client" type="text" value="${esc(g.clientId || "")}" placeholder="123456789-abc.apps.googleusercontent.com" autocomplete="off" spellcheck="false">
      <label class="v07-label" for="v07-google-secret">Client Secret (se o Google mostrou um; fica só neste computador e nunca é mostrado de volta)</label>
      <input class="v07-input" id="v07-google-secret" type="password" placeholder="${g.hasSecret ? "guardado — deixe vazio pra manter" : "opcional, cole se tiver"}" autocomplete="new-password">
      <div class="v07-row" style="margin-top:14px">
        <button type="button" class="v07-btn small primary" data-google-save>${ic("check", "sm")}<span>Salvar Client ID</span></button>
        ${g.hasSecret ? `<button type="button" class="v07-btn small danger" data-google-clear-secret>${ic("trash", "sm")}<span>Apagar Client Secret guardado</span></button>` : ""}
      </div>
    </div>`;

    host.querySelector("[data-google-save]")?.addEventListener("click", async (e) => {
      busy(e.currentTarget, true, "Salvando…");
      try {
        await api("/api/account/google/config", {
          clientId: host.querySelector("#v07-google-client").value.trim(),
          clientSecret: host.querySelector("#v07-google-secret").value.trim(),
        });
        toast("Client ID salvo. Agora o botão Entrar com Google funciona.");
        await loadAccount(false); RENDER.account(body);
      } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    });
    host.querySelector("[data-google-clear-secret]")?.addEventListener("click", async (e) => {
      busy(e.currentTarget, true, "Apagando…");
      try {
        await api("/api/account/google/config", { clientId: host.querySelector("#v07-google-client").value.trim(), clearSecret: true });
        toast("Client Secret apagado deste computador.");
        RENDER.account(body);
      } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    });

    host.querySelector("[data-google-start]")?.addEventListener("click", async (e) => {
      const btn = e.currentTarget;
      const status = host.querySelector("[data-google-status]");
      busy(btn, true, "Abrindo o navegador…");
      try {
        const started = await api("/api/account/google/start", { remember: true, linkCurrent: !!cur });
        if (status) status.innerHTML = `Entre no Google na janela do navegador que abriu. Se não abriu, <a href="${esc(started.authUrl || "#")}" target="_blank" rel="noopener">clique aqui pra abrir</a>. Depois volte — a conta entra sozinha.`;
        const deadline = Date.now() + 5 * 60 * 1000;
        const poll = async () => {
          if (!document.body.contains(host)) return;
          try {
            const st = await api("/api/account/google/status", { flowId: started.flowId });
            if (st.status === "pronto" && st.session) {
              setSession(st.session);
              await loadAccount(false);
              toast(cur ? "Conta vinculada ao Google!" : "Você entrou com o Google. Bem-vindo!");
              RENDER.account(body);
              return;
            }
            if (st.status === "erro") {
              busy(btn, false);
              if (status) status.textContent = st.error || "O login com Google não deu certo. Tente de novo.";
              return;
            }
          } catch { /* servidor local respirando; continua tentando */ }
          if (Date.now() > deadline) {
            busy(btn, false);
            if (status) status.textContent = "Demorou demais e o pedido expirou. Aperte o botão de novo.";
            return;
          }
          setTimeout(poll, 1500);
        };
        setTimeout(poll, 1200);
      } catch (err) {
        busy(btn, false);
        if (status) status.textContent = errMsg(err);
        else toast(errMsg(err), true);
      }
    });

    host.querySelector("[data-google-unlink]")?.addEventListener("click", async () => {
      const needsPassword = cur && cur.hasPassword === false;
      let newPassword = "";
      const ok = await modal({ title: "Desvincular o Google?", iconName: "alert",
        sub: needsPassword
          ? "Os tokens do Google são apagados deste computador. Como sua conta só entra pelo Google, crie uma senha local pra continuar entrando."
          : "Os tokens do Google são apagados deste computador. Sua conta local e sua senha continuam como estão.",
        bodyHtml: needsPassword ? `<label class="v07-label" for="v07-google-newpass">Nova senha local</label>
          <input class="v07-input" id="v07-google-newpass" type="password" autocomplete="new-password" placeholder="pelo menos 6 caracteres">
          <p class="v07-hint" data-google-unlink-error style="color:var(--danger)"></p>` : "",
        actions: [{ id: "cancel", label: "Cancelar" },
          { id: "ok", label: "Desvincular", danger: true, onClick: (back, close) => {
              newPassword = back.querySelector("#v07-google-newpass")?.value || "";
              if (needsPassword && newPassword.length < 6) {
                back.querySelector("[data-google-unlink-error]").textContent = "Crie uma senha de pelo menos 6 caracteres.";
                return false;
              }
              close("ok");
            } }] }).then((v) => v === "ok");
      if (!ok) return;
      try {
        await api("/api/account/google/unlink", { newPassword });
        await loadAccount(false);
        toast("Google desvinculado e tokens apagados.");
        RENDER.account(body);
      } catch (err) { toast(errMsg(err), true); }
    });
  }

  /* ---- segundo plano (daemon) ---- */
  async function renderDaemon(host) {
    if (!host) return;
    let d;
    try { d = await api("/api/daemon/state"); S.daemon = d; paintDaemonBtn(); }
    catch (e) {
      host.innerHTML = `<div class="v07-card"><h3>${ic("moon", "sm")}<span>Segundo plano</span></h3>${errorHtml(e)}</div>`;
      host.querySelector("[data-v07-retry]")?.addEventListener("click", () => renderDaemon(host));
      return;
    }
    const jobs = Array.isArray(d.jobs) ? d.jobs : [];
    const switchRow = (id, title, desc, on) => `
      <div class="v07-switch-row"><div class="v07-grow"><b>${esc(title)}</b><p>${esc(desc)}</p></div>
        <button type="button" class="v07-switch" role="switch" aria-checked="${!!on}" aria-label="${esc(title)}" data-daemon-switch="${id}"></button></div>`;
    host.innerHTML = `<div class="v07-card">
      <div class="v07-row"><h3 class="v07-grow" style="margin:0">${ic("moon", "sm")} <span>Segundo plano</span></h3>
        <span class="v07-chip ${d.running ? "ok" : ""}"><span class="v07-dot ${d.running ? "ok" : ""}"></span>${d.running ? `rodando${d.pid ? " · processo " + esc(d.pid) : ""}` : "parado"}</span>
        <button type="button" class="v07-btn small" data-daemon-refresh>${ic("refresh", "sm")}<span>Atualizar</span></button>
      </div>
      <p class="v07-hint">Com o segundo plano ligado, tarefas continuam mesmo com a janela fechada — e o que precisar de você cai em “Precisa de você”.</p>
      ${switchRow("enabled", "Trabalhar em segundo plano", "Permite ao FreeCode continuar tarefas com a janela fechada.", d.enabled)}
      ${switchRow("autostart", "Iniciar com o sistema", "Liga o segundo plano sozinho quando o computador inicia.", d.autostart)}
      <div class="v07-row" style="margin-top:14px">
        ${d.running
          ? `<button type="button" class="v07-btn small" data-daemon-stop>${ic("stop", "sm")}<span>Parar segundo plano</span></button>`
          : `<button type="button" class="v07-btn small primary" data-daemon-start>${ic("play", "sm")}<span>Iniciar agora</span></button>`}
        <button type="button" class="v07-btn small danger" data-daemon-stopall>${ic("alert", "sm")}<span>Parar tudo</span></button>
      </div>
      <label class="v07-label" for="v07-job-title">Nova tarefa em segundo plano</label>
      <input class="v07-input" id="v07-job-title" type="text" placeholder="Título curto (ex.: revisar o projeto)" autocomplete="off">
      <label class="v07-label" for="v07-job-prompt">O que fazer</label>
      <textarea class="v07-textarea" id="v07-job-prompt" rows="3" placeholder="Descreva a tarefa como pediria no chat…"></textarea>
      <button type="button" class="v07-btn small primary" data-daemon-enqueue style="margin-top:12px">${ic("plus", "sm")}<span>Colocar na fila</span></button>
      <h3 style="margin-top:22px">${ic("clock", "sm")}<span>Fila e tarefas</span></h3>
      ${jobs.length ? jobs.map((j) => `<div class="v07-job">
          <span class="v07-dot ${/run|rodando/i.test(j.status || "") ? "ok" : /fail|erro/i.test(j.status || "") ? "bad" : /queue|fila|wait/i.test(j.status || "") ? "warn" : ""}" style="margin-top:6px"></span>
          <div class="v07-grow"><b>${esc(j.title || j.prompt || "Tarefa")}</b>
          <span>${esc(j.status || "")}${j.created ? " · " + esc(fmtWhen(j.created)) : ""}${j.detail ? " · " + esc(j.detail) : ""}</span></div>
        </div>`).join("")
        : `<p class="v07-hint">Nenhuma tarefa na fila agora.</p>`}
      ${d.logTail ? `<label class="v07-label">Registro recente</label><pre class="v07-pre">${esc(Array.isArray(d.logTail) ? d.logTail.join("\n") : d.logTail)}</pre>` : ""}
    </div>`;

    host.querySelector("[data-daemon-refresh]").onclick = () => { host.innerHTML = loadingHtml("Lendo o segundo plano…"); renderDaemon(host); };
    host.querySelectorAll("[data-daemon-switch]").forEach((sw) => sw.onclick = async () => {
      const key = sw.dataset.daemonSwitch;
      const next = sw.getAttribute("aria-checked") !== "true";
      sw.setAttribute("aria-checked", String(next)); sw.disabled = true;
      try {
        await api("/api/daemon/config", { [key]: next });
        toast(key === "enabled" ? (next ? "Segundo plano ligado." : "Segundo plano desligado.")
          : (next ? "Vai iniciar com o sistema." : "Não inicia mais com o sistema."));
        renderDaemon(host); pollDaemon();
      } catch (e) { sw.setAttribute("aria-checked", String(!next)); sw.disabled = false; toast(errMsg(e), true); }
    });
    const act = (selector, path, okMsg, confirm) => host.querySelector(selector)?.addEventListener("click", async (e) => {
      if (confirm && !(await confirmModal(confirm[0], confirm[1], confirm[2], true))) return;
      busy(e.currentTarget, true);
      try { await api(path, {}); toast(okMsg); renderDaemon(host); pollDaemon(); }
      catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    });
    act("[data-daemon-start]", "/api/daemon/start", "Segundo plano iniciado.");
    act("[data-daemon-stop]", "/api/daemon/stop", "Segundo plano parado.");
    act("[data-daemon-stopall]", "/api/daemon/stop-all", "Tudo parado.",
      ["Parar tudo agora?", "Todas as tarefas em segundo plano são interrompidas na hora.", "Parar tudo"]);
    host.querySelector("[data-daemon-enqueue]").onclick = async (e) => {
      const title = host.querySelector("#v07-job-title").value.trim();
      const prompt = host.querySelector("#v07-job-prompt").value.trim();
      if (!prompt) { toast("Descreva a tarefa primeiro.", true); host.querySelector("#v07-job-prompt").focus(); return; }
      busy(e.currentTarget, true, "Enfileirando…");
      try {
        await api("/api/daemon/enqueue", { title: title || prompt.slice(0, 60), prompt });
        toast("Tarefa na fila. Se precisar de você, aparece em “Precisa de você”.");
        renderDaemon(host); pollDaemon(); pollInbox();
      } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    };
  }

  /* ---- cofre ---- */
  async function renderVault(host) {
    if (!host) return;
    let items = [];
    try { const d = await api("/api/vault"); items = Array.isArray(d.items) ? d.items : []; }
    catch (e) {
      host.innerHTML = `<div class="v07-card"><h3>${ic("shield", "sm")}<span>Cofre</span></h3>${errorHtml(e)}</div>`;
      host.querySelector("[data-v07-retry]")?.addEventListener("click", () => renderVault(host));
      return;
    }
    host.innerHTML = `<div class="v07-card">
      <h3>${ic("shield", "sm")}<span>Cofre de segredos</span></h3>
      <p class="v07-hint" style="margin-top:0">Senhas e chaves guardadas só neste computador. O segredo nunca é mostrado de volta nesta tela.</p>
      ${items.length ? items.map((it) => `<div class="v07-acct-row">
          <span class="v07-conn-ic">${ic("key")}</span>
          <div class="v07-grow"><b style="display:block;font-size:14.5px">${esc(it.label || "Segredo")}</b>
            <span style="color:var(--faint);font-size:12.5px">${esc([it.kind, it.username, it.notes].filter(Boolean).join(" · "))}</span></div>
          <span class="v07-chip">${ic("lock", "sm")}guardado</span>
          <button type="button" class="v07-btn small danger" data-vault-del="${esc(it.id)}" data-vault-label="${esc(it.label || "segredo")}">${ic("trash", "sm")}<span>Apagar</span></button>
        </div>`).join("")
        : `<p class="v07-hint">Cofre vazio por enquanto.</p>`}
      <div class="v07-form-grid">
        <div><label class="v07-label" for="v07-vault-label">Nome</label>
          <input class="v07-input" id="v07-vault-label" type="text" placeholder="ex.: GitHub pessoal" autocomplete="off"></div>
        <div><label class="v07-label" for="v07-vault-kind">Tipo</label>
          <select class="v07-select" id="v07-vault-kind">
            <option value="password">Senha</option><option value="token">Token / chave de API</option>
            <option value="username">Usuário</option><option value="note">Nota secreta</option>
          </select></div>
        <div><label class="v07-label" for="v07-vault-user">Usuário (opcional)</label>
          <input class="v07-input" id="v07-vault-user" type="text" autocomplete="off"></div>
        <div><label class="v07-label" for="v07-vault-secret">Segredo</label>
          <input class="v07-input" id="v07-vault-secret" type="password" placeholder="não será mostrado de novo" autocomplete="new-password"></div>
      </div>
      <label class="v07-label" for="v07-vault-notes">Notas (opcional)</label>
      <input class="v07-input" id="v07-vault-notes" type="text" placeholder="pra que serve, onde usa…" autocomplete="off">
      <button type="button" class="v07-btn small primary" data-vault-save style="margin-top:14px">${ic("lock", "sm")}<span>Guardar no cofre</span></button>
    </div>`;
    host.querySelector("[data-vault-save]").onclick = async (e) => {
      const label = host.querySelector("#v07-vault-label").value.trim();
      const secret = host.querySelector("#v07-vault-secret").value;
      if (!label || !secret) { toast("Dê um nome e informe o segredo.", true); return; }
      busy(e.currentTarget, true, "Guardando…");
      try {
        await api("/api/vault/save", {
          label, kind: host.querySelector("#v07-vault-kind").value,
          username: host.querySelector("#v07-vault-user").value.trim(),
          secret, notes: host.querySelector("#v07-vault-notes").value.trim(),
        });
        toast("Guardado no cofre.");
        renderVault(host);
      } catch (err) { busy(e.currentTarget, false); toast(errMsg(err), true); }
    };
    host.querySelectorAll("[data-vault-del]").forEach((btn) => btn.onclick = async () => {
      if (!(await confirmModal(`Apagar “${btn.dataset.vaultLabel}” do cofre?`, "O segredo é apagado deste computador e não tem como recuperar por aqui.", "Apagar", true))) return;
      try { await api("/api/vault/delete", { id: btn.dataset.vaultDel }); toast("Apagado do cofre."); renderVault(host); }
      catch (e) { toast(errMsg(e), true); }
    });
  }

  /* ================= Paleta Ctrl+P ================= */
  const PALETTE_LOCAL = [
    { kind: "command", label: "Precisa de você", detail: "inbox de aprovações", action: "open:inbox", icon: "inbox" },
    { kind: "command", label: "Conectores", detail: "contas e serviços conectados", action: "open:connectors", icon: "plug" },
    { kind: "command", label: "Banco de dados", detail: "tabelas e SQL", action: "open:db", icon: "db" },
    { kind: "command", label: "Aplicativos", detail: "conversor, monitor, SSH, correio…", action: "open:apps", icon: "apps" },
    { kind: "command", label: "Conta", detail: "conta local, cofre e segundo plano", action: "open:account", icon: "user" },
    { kind: "command", label: "Nova conversa", detail: "começar do zero (Ctrl+K)", action: "new-chat", icon: "pen" },
    { kind: "command", label: "Configurações", detail: "geral, API Keys, permissões…", action: "settings", icon: "settings" },
    { kind: "command", label: "Projetos", detail: "Studio: criar, abrir e clonar", action: "studio:projetos", icon: "folder" },
    { kind: "command", label: "IDE", detail: "Studio: editor e preview", action: "studio:ide", icon: "code" },
    { kind: "command", label: "Assistentes", detail: "Studio: assistentes e skills", action: "studio:assistentes", icon: "bot" },
    { kind: "command", label: "Equipes", detail: "Studio: equipes de agentes", action: "studio:equipes", icon: "user" },
    { kind: "command", label: "Memória", detail: "Studio: notas e grafo", action: "studio:memoria", icon: "brain" },
    { kind: "command", label: "Tarefas", detail: "Studio: rotinas agendadas", action: "studio:tarefas", icon: "clock" },
    { kind: "command", label: "Navegador", detail: "Studio: ler páginas públicas", action: "studio:navegador", icon: "search" },
    { kind: "command", label: "Melhorar meu pedido (varinha)", detail: "reescreve o texto do composer", action: "wand", icon: "wand" },
  ];
  function paletteAction(item) {
    const action = String(item.action || "");
    if (item.kind === "file" || item.path) {
      const path = item.path || item.label;
      copyText(path, `Caminho copiado: ${path}`);
      if (window.FCStudio) window.FCStudio.open("ide");
      return;
    }
    if (action.startsWith("open:")) { open(action.slice(5)); return; }
    if (action.startsWith("studio:")) { close(); window.FCStudio?.open(action.slice(7)); return; }
    const typeInComposer = (text) => {
      close();
      const input = $("input");
      if (input) { input.value = text; input.dispatchEvent(new Event("input", { bubbles: true })); input.focus(); }
    };
    /* ações que o backend da paleta devolve (power.go) */
    switch (action) {
      case "new-chat": case "chat.new":
        close(); ($("side-new") || $("new-chat-btn"))?.click(); $("input")?.focus(); return;
      case "settings": case "settings.open":
        close(); $("settings-btn")?.click(); return;
      case "wand": case "prompt.improve":
        close(); improvePrompt(); return;
      case "model.pick":
        close(); $("model-btn")?.click(); return;
      case "mode.plan": typeInComposer("/plan"); return;
      case "mode.build": typeInComposer("/build"); return;
      case "goal.start": typeInComposer("/goal "); return;
      case "grill.start": typeInComposer("/grill-me "); return;
      case "modo.dev": typeInComposer("/modo dev"); return;
      case "modo.pesquisa": typeInComposer("/modo pesquisa"); return;
      case "modo.revisao": typeInComposer("/modo revisao"); return;
      case "checkpoint.undo": typeInComposer("/undo"); return;
      case "terminal.open":
        close(); $("terminal-toggle")?.click(); return;
      case "browser.open": close(); window.FCStudio?.open("navegador"); return;
      case "memory.open": close(); window.FCStudio?.open("memoria"); return;
      case "skills.open": close(); window.FCStudio?.open("assistentes"); return;
      case "project.open": close(); window.FCStudio?.open("projetos"); return;
      case "preview.open": close(); window.FCStudio?.open("ide"); return;
      case "git.status": case "git.commit": case "git.push":
        close(); window.FCStudio?.open("ide");
        toast("Git fica na aba Git da IDE e em Configurações → GitHub, sempre com sua confirmação.");
        return;
      case "codemap.open": case "android.devices": case "vps.deploy":
      case "recorder.start": case "isolated.start":
        appTab = "avancadas"; open("apps"); return;
      case "chat.export":
        toast("Exportar a conversa ainda não tem botão nesta versão — copie o texto do chat por enquanto.");
        return;
    }
    if (action.startsWith("/")) {
      close();
      const input = $("input");
      if (input) { input.value = action; input.dispatchEvent(new Event("input", { bubbles: true })); input.focus(); }
      return;
    }
    toast(item.detail || item.label || "Comando sem ação conhecida nesta versão.");
  }
  function openPalette() {
    if (document.querySelector(".v07-palette-back")) return;
    closeMenu();
    const back = document.createElement("div");
    back.className = "v07-palette-back";
    back.innerHTML = `<div class="v07-palette" role="dialog" aria-modal="true" aria-label="Paleta de comandos">
      <div class="v07-palette-head">${ic("search")}
        <input type="text" placeholder="Buscar arquivo ou comando…" aria-label="Buscar arquivo ou comando" autocomplete="off">
        <span class="v07-kbd">esc</span></div>
      <div class="v07-palette-list" role="listbox"></div>
      <div class="v07-palette-foot"><span><span class="v07-kbd">↑</span> <span class="v07-kbd">↓</span> navegar</span>
        <span><span class="v07-kbd">enter</span> abrir</span><span><span class="v07-kbd">esc</span> fechar</span></div>
    </div>`;
    document.body.appendChild(back);
    const input = back.querySelector("input");
    const listEl = back.querySelector(".v07-palette-list");
    const prevFocus = document.activeElement;
    let items = [], sel = 0, seq = 0, debounce = null;
    const closePalette = () => { back.remove(); prevFocus?.focus?.(); };
    const paint = () => {
      if (!items.length) { listEl.innerHTML = `<div class="v07-palette-empty">Nada encontrado. Tente outra palavra.</div>`; return; }
      listEl.innerHTML = items.map((it, i) => `
        <button type="button" class="v07-palette-row ${i === sel ? "sel" : ""}" role="option" aria-selected="${i === sel}" data-pal="${i}">
          ${ic(it.icon || (it.kind === "file" ? "file" : "terminal"))}
          <span class="v07-grow"><b>${esc(it.label)}</b>${it.detail || it.path ? `<span>${esc(it.detail || it.path)}</span>` : ""}</span>
          <span class="v07-chip">${it.kind === "file" ? "arquivo" : "comando"}</span>
        </button>`).join("");
      listEl.querySelectorAll("[data-pal]").forEach((row) => {
        row.onmouseenter = () => { sel = Number(row.dataset.pal); paintSel(); };
        row.onclick = () => { const it = items[Number(row.dataset.pal)]; closePalette(); paletteAction(it); };
      });
    };
    const paintSel = () => {
      listEl.querySelectorAll("[data-pal]").forEach((row, i) => {
        row.classList.toggle("sel", i === sel);
        row.setAttribute("aria-selected", String(i === sel));
        if (i === sel) row.scrollIntoView({ block: "nearest" });
      });
    };
    const search = async () => {
      const q = input.value.trim();
      const mySeq = ++seq;
      const local = PALETTE_LOCAL.filter((it) => !q || `${it.label} ${it.detail}`.toLowerCase().includes(q.toLowerCase()));
      items = local; sel = 0; paint();
      try {
        const d = await api("/api/palette?q=" + encodeURIComponent(q));
        if (mySeq !== seq) return;
        const seen = new Set(local.map((l) => l.label.toLowerCase()));
        const remote = (Array.isArray(d.items) ? d.items : []).filter((it) => {
          const key = String(it.label || "").toLowerCase();
          if (seen.has(key)) return false;
          seen.add(key); return true;
        });
        items = [...local, ...remote].slice(0, 40);
        sel = Math.min(sel, Math.max(0, items.length - 1));
        paint();
      } catch { /* sem backend da paleta: ficam os comandos locais */ }
    };
    input.addEventListener("input", () => { clearTimeout(debounce); debounce = setTimeout(search, 160); });
    back.addEventListener("keydown", (e) => {
      if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); closePalette(); }
      else if (e.key === "ArrowDown" || e.key === "ArrowUp") {
        e.preventDefault();
        if (items.length) { sel = (sel + (e.key === "ArrowDown" ? 1 : -1) + items.length) % items.length; paintSel(); }
      } else if (e.key === "Enter") {
        e.preventDefault();
        const it = items[sel];
        if (it) { closePalette(); paletteAction(it); }
      } else trapFocus(back, e);
    });
    back.addEventListener("mousedown", (e) => { if (e.target === back) closePalette(); });
    search();
    setTimeout(() => input.focus(), 30);
  }
  document.addEventListener("keydown", (e) => {
    if ((e.ctrlKey || e.metaKey) && !e.altKey && e.key.toLowerCase() === "p") {
      e.preventDefault(); e.stopPropagation();
      openPalette();
    }
  }, true);

  /* ================= Varinha: melhorar o pedido ================= */
  async function improvePrompt() {
    const input = $("input");
    const btn = $("v07-wand-btn");
    if (!input) return;
    const original = input.value.trim();
    if (!original) { toast("Escreva seu pedido primeiro, aí a varinha melhora ele.", true); input.focus(); return; }
    if (btn) { btn.classList.add("busy"); btn.disabled = true; }
    try {
      const r = await api("/api/prompt/improve", { text: original });
      const improved = String(r.improved || r.text || r.result || r.prompt || "").trim();
      if (!improved) throw new Error("A IA não devolveu uma versão melhorada. Tente de novo.");
      if (improved === original) { toast("Seu pedido já está claro — a varinha não mudaria nada."); return; }
      const choice = await modal({
        title: "Pedido melhorado", iconName: "wand",
        sub: "Confira o antes e depois. Usar troca o texto do composer; desfazer mantém o seu.",
        wide: true,
        bodyHtml: `<div class="v07-compare">
          <div><h4>Antes (o seu)</h4><pre class="v07-pre">${esc(original)}</pre></div>
          <div><h4>Depois (melhorado)</h4><pre class="v07-pre">${esc(improved)}</pre></div>
        </div>`,
        actions: [{ id: "undo", label: "Desfazer (manter o meu)", icon: "x" },
                  { id: "use", label: "Usar o melhorado", primary: true, icon: "check" }],
      });
      if (choice === "use") {
        input.value = improved;
        input.dispatchEvent(new Event("input", { bubbles: true }));
        toast("Pedido atualizado no composer.");
      }
      input.focus();
    } catch (e) { toast(errMsg(e), true); }
    finally { if (btn) { btn.classList.remove("busy"); btn.disabled = false; } }
  }

  /* ================= comandos slash novos (sem editar app.js) =================
     SLASH e I18N são globais léxicos do app.js: registrar em tempo de
     execução e interceptar a escolha antes do handler do app. */
  const SLASH_V07 = {
    "/inbox": ["abrir Precisa de você (aprovações)", () => open("inbox")],
    "/conectores": ["abrir Conectores", () => open("connectors")],
    "/banco": ["abrir Banco de dados", () => open("db")],
    "/apps": ["abrir Aplicativos", () => open("apps")],
    "/conta": ["abrir Conta, cofre e segundo plano", () => open("account")],
    "/paleta": ["abrir a paleta de comandos (Ctrl+P)", () => openPalette()],
  };
  function registerSlash() {
    try {
      if (typeof SLASH !== "undefined" && Array.isArray(SLASH)) {
        Object.keys(SLASH_V07).forEach((cmd) => { if (!SLASH.includes(cmd)) SLASH.push(cmd); });
      }
      if (typeof I18N !== "undefined" && I18N.pt?.cmdDesc) {
        Object.entries(SLASH_V07).forEach(([cmd, [desc]]) => { I18N.pt.cmdDesc[cmd] = desc; });
      }
    } catch { /* app.js mudou: slash novo é opcional, o resto segue */ }
    const runSlash = (cmd) => {
      const input = $("input");
      if (input) { input.value = ""; input.dispatchEvent(new Event("input", { bubbles: true })); }
      $("slash-pop")?.classList.add("hidden");
      SLASH_V07[cmd][1]();
    };
    /* clique numa linha do autocomplete */
    document.addEventListener("mousedown", (e) => {
      const row = e.target.closest?.("#slash-pop .slash-row");
      if (row && SLASH_V07[row.dataset.value]) { e.preventDefault(); e.stopPropagation(); runSlash(row.dataset.value); }
    }, true);
    /* Enter com o comando digitado ou selecionado no autocomplete */
    document.addEventListener("keydown", (e) => {
      if (e.key !== "Enter" || e.shiftKey || e.isComposing) return;
      const input = $("input");
      if (!input || document.activeElement !== input) return;
      const typed = input.value.trim().toLowerCase();
      const pop = $("slash-pop");
      const selected = pop && !pop.classList.contains("hidden") ? pop.querySelector(".slash-row.sel")?.dataset.value : null;
      const cmd = SLASH_V07[typed] ? typed : (selected && SLASH_V07[selected] ? selected : null);
      if (cmd) { e.preventDefault(); e.stopPropagation(); runSlash(cmd); }
    }, true);
  }

  /* ================= inicialização ================= */
  function init() {
    try { paintSidebar(); } catch { /* sidebar ausente neste build */ }
    try { paintTopbar(); } catch { /* topbar ausente */ }
    try { paintWand(); } catch { /* composer ausente */ }
    try { watchSettingsNav(); } catch { /* configurações ausentes */ }
    try { registerSlash(); } catch { /* slash opcional */ }
    loadAccount(true);
    pollInbox(); pollDaemon();
    setInterval(() => { if (!document.hidden) { pollInbox(); pollDaemon(); } }, 15000);
  }
  window.fcV07 = { open, close, palette: openPalette, improvePrompt, refreshBadge: pollInbox };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();
})();
