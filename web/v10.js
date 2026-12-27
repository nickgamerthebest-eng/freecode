"use strict";
/* FreeCode v1.0 — camada nova do frontend desktop (arquivo próprio, sem
   editar app.js/studio.js/v07.js/v08.js/projeto2.js):
   - Publicar (GitHub Pages / Vercel / Netlify, prévia do que fica
     público, token guiado, histórico, exportar .zip)
   - Celular (pareamento/sessões, pendências da caixa com diff resumido,
     aviso de teste, limite honesto sem push)
   - Modo Spec (ideia -> SPEC.md em seções aprovadas uma a uma,
     checklist, codificar seguindo a spec aprovada)
   - Backup (exportar/importar com prévia, segredos fora por padrão e
     só com senha explícita)
   - Teste visual (capturar antes/depois, comparar lado a lado com
     diffScore, histórico)
   Tudo em overlay próprio via window.fcV10.open(view), com views
   "publicar" | "celular" | "spec" | "backup" | "visual" — os comandos
   /publicar, /spec, /backup e /visual (de outro arquivo) chamam daqui.
   Se o backend da v1.0 ainda não existir neste build (404), cada tela
   avisa com clareza e nada trava o resto do app. Ícones SVG traço 1.7,
   sem emoji, monocromático (branco/preto/cinza). */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "Recurso da v1.0 indisponível neste build (o servidor ainda não tem essa rota). Atualize o FreeCode e tente de novo.";
  const arr = (v) => (Array.isArray(v) ? v : []);
  const obj = (v) => (v && typeof v === "object" && !Array.isArray(v) ? v : {});

  /* Ícones SVG inline, traço 1.7 (ver .v10-* svg.ic no v10.css) */
  const IC = {
    rocket: '<path d="M4.5 16.5c-1.5 1.3-2 5-2 5s3.7-.5 5-2c.7-.8.7-2.1-.1-2.9a2 2 0 0 0-2.9-.1Z"/><path d="m12 15-3-3a22 22 0 0 1 2-3.9A12.8 12.8 0 0 1 22 2c0 2.7-.9 7.5-6 11a22.4 22.4 0 0 1-4 2Z"/><path d="M9 12H4s.6-3 2-4c1.6-1.1 5 0 5 0"/><path d="M12 15v5s3-.6 4-2c1.1-1.6 0-5 0-5"/>',
    phone: '<rect x="7" y="2" width="10" height="20" rx="2.5"/><path d="M11 18.5h2"/>',
    spec: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="m9 15 2 2 4-4"/>',
    backup: '<ellipse cx="12" cy="5" rx="9" ry="3"/><path d="M3 5v14a9 3 0 0 0 18 0V5"/><path d="M3 12a9 3 0 0 0 18 0"/>',
    visual: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
    lock: '<rect x="3" y="11" width="18" height="11" rx="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/>',
    globe: '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>',
    bell: '<path d="M10.3 21a1.9 1.9 0 0 0 3.4 0"/><path d="M3.6 15.7c1.4-1.6 2-2.7 2-6.2a6.4 6.4 0 0 1 12.8 0c0 3.5.6 4.6 2 6.2.5.5.1 1.3-.7 1.3H4.3c-.8 0-1.2-.8-.7-1.3Z"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    camera: '<path d="M14.5 4h-5L7 7H4a2 2 0 0 0-2 2v9a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2V9a2 2 0 0 0-2-2h-3l-2.5-3Z"/><circle cx="12" cy="13" r="3.5"/>',
    compare: '<rect x="3" y="4" width="8" height="16" rx="2"/><rect x="13" y="4" width="8" height="16" rx="2"/><path d="M7 9v6"/><path d="M17 9v6"/>',
    code: '<path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/>',
    wifi: '<path d="M12 20h.01"/><path d="M2 8.8a15 15 0 0 1 20 0"/><path d="M5 12.9a10 10 0 0 1 14 0"/><path d="M8.5 16.4a5 5 0 0 1 7 0"/>',
    inbox: '<path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="M5.5 5.1 2 12v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3.5-6.9A2 2 0 0 0 16.7 4H7.3a2 2 0 0 0-1.8 1.1Z"/>',
    copy: '<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    pen: '<path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado ---------------- */
  const S = {
    view: null,        // tela aberta no overlay
    state: null,       // GET /api/v10/state (cache da última abertura)
    lastFocus: null,
    provider: "github", // publicar: provedor escolhido
    specDraft: null,    // spec em edição (cópia local das seções)
    specDirty: false,
    backupFile: null,   // {name, size, base64} escolhido pra importar
    backupPreview: null,
    visualCaptures: [], // capturas desta sessão [{id,title,phase,image,at}]
    visualCompare: null,
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };

  /* ---------------- API (contrato v1.0; 404 = build sem a rota) ---------------- */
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

  /* download autenticado (zip do publicar / arquivo de backup):
     busca como blob pra levar o header de sessão; 404 vira aviso claro */
  async function downloadFrom(path, fallbackName) {
    let res;
    try {
      res = await fetch(path, { headers: { ...(session() ? { "X-FC-Session": session() } : {}) } });
    } catch {
      throw new Error("Não consegui falar com o servidor local do FreeCode. Ele ainda está aberto?");
    }
    if (!res.ok) {
      let msg = "";
      try { const d = await res.json(); msg = d.error || d.message || ""; } catch { /* corpo não-JSON */ }
      throw new Error(res.status === 404 ? UNAVAILABLE : (msg || `O servidor respondeu ${res.status}. Tente de novo.`));
    }
    const blob = await res.blob();
    let name = fallbackName || "download";
    const cd = res.headers.get("Content-Disposition") || "";
    const m = cd.match(/filename\*?=(?:UTF-8'')?"?([^";]+)"?/i);
    if (m) { try { name = decodeURIComponent(m[1]); } catch { name = m[1]; } }
    const a = document.createElement("a");
    a.href = URL.createObjectURL(blob); a.download = name;
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 4000);
    return name;
  }

  async function loadState() {
    const data = await api("/api/v10/state");
    S.state = obj(data);
    return S.state;
  }
  /* busca o estado sem travar a tela: erro vira banner + dados vazios */
  async function stateOrWarn() {
    try { return { state: await loadState(), err: null }; }
    catch (e) { return { state: {}, err: e }; }
  }
  const warnBanner = (err) => err
    ? `<div class="v10-note warn" style="margin-bottom:16px" role="alert">${ic("alert")}<span>
        <b>Servidor da v1.0 não respondeu.</b> ${esc(errMsg(err))}
        A tela abre mesmo assim, mas as ações vão falhar até o backend responder.</span></div>`
    : "";

  /* ---------------- utilidades de tela ---------------- */
  function toast(msg, isErr = false) {
    let box = document.querySelector(".v10-toasts");
    if (!box) { box = document.createElement("div"); box.className = "v10-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "v10-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 7000 : 4200);
  }
  const loadingHtml = (label = "Carregando…") => `<div class="v10-loading"><span class="spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;
  function errorHtml(e) {
    return `<div class="v10-error" role="alert"><b>${ic("alert", "sm")}<span>Não deu pra carregar</span></b>
      <p>${esc(errMsg(e))}</p><button type="button" class="v10-btn small" data-v10-retry>${ic("refresh", "sm")}<span>Tentar de novo</span></button></div>`;
  }
  function emptyHtml(iconName, title, text) {
    return `<div class="v10-empty">${ic(iconName)}<b>${esc(title)}</b><p>${esc(text)}</p></div>`;
  }
  function fmtWhen(v) {
    if (!v) return "";
    const d = new Date(typeof v === "number" && v < 1e12 ? v * 1000 : v);
    if (isNaN(d)) return String(v);
    const hoje = new Date(); const mesmoDia = d.toDateString() === hoje.toDateString();
    const hora = d.toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
    return mesmoDia ? `hoje às ${hora}` : `${d.toLocaleDateString("pt-BR")} às ${hora}`;
  }
  function fmtBytes(n) {
    const v = Number(n);
    if (!isFinite(v) || v < 0) return "—";
    if (v < 1024) return `${Math.round(v)} B`;
    const units = ["KB", "MB", "GB", "TB"];
    let x = v / 1024, i = 0;
    while (x >= 1024 && i < units.length - 1) { x /= 1024; i++; }
    return `${x >= 100 ? Math.round(x) : x.toFixed(1).replace(".", ",")} ${units[i]}`;
  }
  /* só link http(s) vira clicável; o resto aparece como texto */
  const safeUrl = (u) => (/^https?:\/\/[^\s"'<>]+$/i.test(String(u || "").trim()) ? String(u).trim() : "");
  /* imagem só de data:image, http(s) ou caminho local do servidor */
  const safeImg = (u) => {
    const s = String(u || "").trim();
    return (/^data:image\//i.test(s) || /^https?:\/\//i.test(s) || /^\/(?!\/)/.test(s)) ? s : "";
  };
  function fileToBase64(file) {
    return new Promise((resolve, reject) => {
      const r = new FileReader();
      r.onload = () => resolve(String(r.result || "").replace(/^data:[^,]*,/, ""));
      r.onerror = () => reject(new Error("Não consegui ler esse arquivo."));
      r.readAsDataURL(file);
    });
  }
  async function copyText(text, okMsg = "Copiado.") {
    try { await navigator.clipboard.writeText(text); toast(okMsg); return true; }
    catch { toast("Não consegui copiar automaticamente. Copie manualmente: " + text, true); return false; }
  }
  function busy(btn, on, label) {
    if (!btn) return;
    if (on) { btn.dataset.v10Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.v10Html) btn.innerHTML = btn.dataset.v10Html; }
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
      back.className = "v10-modal-back";
      back.innerHTML = `<div class="v10-modal" role="dialog" aria-modal="true" aria-label="${esc(title)}">
        <h3>${ic(iconName)}<span>${esc(title)}</span></h3>
        ${sub ? `<p class="v10-modal-sub">${esc(sub)}</p>` : ""}
        <div class="v10-modal-body">${bodyHtml}</div>
        <div class="v10-modal-foot"></div></div>`;
      const foot = back.querySelector(".v10-modal-foot");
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
  /* diff legível sem cor: sinal +/−, fundo claro (add) vs listrado (del).
     resumido=true corta em 14 linhas e conta +/− pro resumo da caixa. */
  function diffSummary(diff) {
    const lines = Array.isArray(diff)
      ? diff.map((l) => typeof l === "string" ? l : ((l && l.kind === "add" ? "+" : l && l.kind === "del" ? "-" : " ") + ((l && l.text) ?? "")))
      : String(diff || "").split("\n");
    let add = 0, del = 0;
    lines.forEach((l) => {
      if (l.startsWith("+") && !l.startsWith("+++")) add++;
      else if (l.startsWith("-") && !l.startsWith("---")) del++;
    });
    return { lines, add, del };
  }
  function diffHtml(diff, maxLines = 14) {
    const { lines, add, del } = diffSummary(diff);
    const shown = lines.slice(0, maxLines);
    const rest = lines.length - shown.length;
    const body = shown.map((line) => {
      const kind = line.startsWith("+") && !line.startsWith("+++") ? "add"
        : line.startsWith("-") && !line.startsWith("---") ? "del" : "ctx";
      const text = kind === "del" ? "−" + line.slice(1) : line;
      return `<span class="v10-diff-${kind}">${esc(text) || " "}</span>`;
    }).join("\n");
    return `<div class="v10-row" style="margin-top:10px">
        <span class="v10-chip ok">${ic("check", "sm")}<span>+${add} linha${add === 1 ? "" : "s"}</span></span>
        <span class="v10-chip bad">${ic("x", "sm")}<span>−${del} linha${del === 1 ? "" : "s"}</span></span>
        ${rest > 0 ? `<span class="v10-chip">${ic("list", "sm")}<span>e mais ${rest} linha${rest === 1 ? "" : "s"} no diff completo</span></span>` : ""}
      </div><pre class="v10-pre v10-diff">${body}</pre>`;
  }

  /* ---------------- overlay principal das telas ---------------- */
  const VIEWS = {
    publicar: { label: "Publicar", icon: "rocket", sub: "Coloque o site do projeto no ar com um clique: GitHub Pages, Vercel ou Netlify — vendo antes exatamente o que fica público." },
    celular: { label: "Celular", icon: "phone", sub: "Aparelhos pareados, pendências da caixa esperando você e aviso de teste pro celular." },
    spec: { label: "Modo Spec", icon: "spec", sub: "Descreva a ideia, aprove o plano seção por seção e só então a IA codifica — seguindo a spec aprovada, sem inventar escopo." },
    backup: { label: "Backup", icon: "backup", sub: "Exporte e importe tudo do FreeCode num arquivo só. Segredos ficam fora, a menos que você peça com senha." },
    visual: { label: "Teste visual", icon: "visual", sub: "Capture o antes e o depois da tela, compare lado a lado e veja quanto o visual mudou." },
  };
  const RENDER = {}; // view -> async (body) => void
  function rootEl() {
    let r = $("v10-root");
    if (!r) { r = document.createElement("div"); r.id = "v10-root"; document.body.appendChild(r); }
    return r;
  }
  function open(view) {
    if (!VIEWS[view]) return;
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    if (S.view === view && rootEl().querySelector(".v10-back")) { close(); return; }
    S.view = view;
    S.lastFocus = document.activeElement;
    const meta = VIEWS[view];
    rootEl().innerHTML = `
      <div class="v10-back">
        <section class="v10-panel" role="dialog" aria-modal="true" aria-label="${esc(meta.label)}">
          <div class="v10-head">
            <div class="v10-head-main">
              <div class="v10-title">${ic(meta.icon)}<span>${esc(meta.label)}</span><span class="v10-ver">v1.0</span></div>
              <div class="v10-sub">${esc(meta.sub)}</div>
            </div>
            <button type="button" class="icon-btn" data-v10-close title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
          </div>
          <div class="v10-body"></div>
        </section>
      </div>`;
    const back = rootEl().querySelector(".v10-back");
    const body = rootEl().querySelector(".v10-body");
    back.querySelector("[data-v10-close]").onclick = close;
    back.addEventListener("mousedown", (e) => { if (e.target === back) close(); });
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    document.querySelectorAll(".v10-nav").forEach((b) => {
      const on = b.dataset.v10View === view;
      b.classList.toggle("active", on);
      if (on) b.setAttribute("aria-current", "page"); else b.removeAttribute("aria-current");
    });
    body.innerHTML = loadingHtml();
    Promise.resolve().then(() => RENDER[view](body)).catch((e) => { if (S.view === view) mountError(body, e, view); });
    setTimeout(() => back.querySelector("[data-v10-close]")?.focus(), 40);
  }
  function mountError(body, e, view) {
    body.innerHTML = errorHtml(e);
    body.querySelector("[data-v10-retry]")?.addEventListener("click", () => {
      body.innerHTML = loadingHtml();
      RENDER[view](body).catch((e2) => mountError(body, e2, view));
    });
  }
  function rerender(body, view) {
    body.innerHTML = loadingHtml();
    return RENDER[view](body).catch((e) => mountError(body, e, view));
  }
  function close() {
    S.view = null;
    rootEl().innerHTML = "";
    document.querySelectorAll(".v10-nav").forEach((b) => { b.classList.remove("active"); b.removeAttribute("aria-current"); });
    S.lastFocus?.focus?.();
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && S.view && !document.querySelector(".v10-modal-back")) close();
  });

  /* botões na sidebar, injetados depois do #projeto2-nav (sem editar o
     HTML além de incluir v10.css/v10.js) */
  function paintSidebar() {
    if ($("v10-nav")) return true;
    const anchor = $("projeto2-nav");
    if (!anchor || !anchor.parentNode) return false;
    const nav = document.createElement("nav");
    nav.id = "v10-nav";
    nav.setAttribute("aria-label", "FreeCode v1.0");
    Object.entries(VIEWS).forEach(([view, meta]) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.id = "side-v10-" + view;
      btn.className = "side-btn v10-nav";
      btn.dataset.v10View = view;
      btn.title = meta.label;
      btn.innerHTML = `${ic(meta.icon)}<span class="v10-nav-label">${esc(meta.label)}</span>`;
      btn.onclick = () => open(view);
      nav.appendChild(btn);
    });
    anchor.parentNode.insertBefore(nav, anchor.nextSibling);
    return true;
  }
  function initSidebar() {
    if (paintSidebar()) return;
    /* sidebar ainda não montada: espera ela aparecer, sem travar nada */
    const mo = new MutationObserver(() => { if (paintSidebar()) mo.disconnect(); });
    mo.observe(document.body, { childList: true, subtree: true });
    setTimeout(() => mo.disconnect(), 15000);
  }

  /* ================= 1. PUBLICAR ================= */
  const PROVIDERS = {
    github: {
      label: "GitHub Pages", icon: "globe",
      desc: "Cria (ou atualiza) um repositório público e liga o GitHub Pages. Usa a conta já conectada em Configurações → GitHub.",
      repoLabel: "Nome do repositório",
      repoHint: "Só letras, números, hífen e sublinhado. O endereço fica usuario.github.io/nome-do-repositorio.",
    },
    vercel: {
      label: "Vercel", icon: "rocket",
      desc: "Publica direto na Vercel com o seu token. Bom pra site estático e pra quem já usa a Vercel.",
      repoLabel: "Nome do projeto na Vercel",
      repoHint: "Vira parte do endereço: nome-do-projeto.vercel.app.",
      tokenUrl: "https://vercel.com/account/tokens",
      tokenHost: "vercel.com/account/tokens",
      tokenSteps: [
        "Entre na sua conta da Vercel e abra vercel.com/account/tokens.",
        "Clique em Create Token, dê um nome (ex.: FreeCode) e escolha o escopo da sua conta.",
        "Copie o token gerado — ele só aparece uma vez — e cole aqui embaixo.",
      ],
    },
    netlify: {
      label: "Netlify", icon: "globe",
      desc: "Publica direto na Netlify com o seu token. Bom pra site estático, sem precisar de repositório.",
      repoLabel: "Nome do site na Netlify",
      repoHint: "Vira parte do endereço: nome-do-site.netlify.app.",
      tokenUrl: "https://app.netlify.com/user/applications",
      tokenHost: "app.netlify.com/user/applications",
      tokenSteps: [
        "Entre na sua conta da Netlify e abra app.netlify.com/user/applications.",
        "Na parte de Personal access tokens, clique em New access token e dê um nome (ex.: FreeCode).",
        "Copie o token gerado — ele só aparece uma vez — e cole aqui embaixo.",
      ],
    },
  };

  function publishPreviewHtml(preview) {
    const p = obj(preview);
    const files = arr(p.files);
    const warnings = arr(p.warnings).map(String).filter(Boolean);
    const fileCount = Number(p.fileCount ?? files.length) || 0;
    if (!files.length && !fileCount) {
      return emptyHtml("file", "Nada pra publicar ainda",
        "Não achei arquivos publicáveis na pasta do projeto. Crie um index.html (peça pra IA) e volte aqui.");
    }
    const shown = files.slice(0, 200);
    return `
      <div class="v10-stat-row">
        <div class="v10-stat"><b>${fileCount}</b><span>arquivo${fileCount === 1 ? "" : "s"} vão pro ar</span></div>
        <div class="v10-stat"><b>${esc(fmtBytes(p.totalSize))}</b><span>tamanho total</span></div>
        <div class="v10-stat"><b>${p.hasIndex ? "Sim" : "Não"}</b><span>tem index.html na raiz${p.hasIndex ? "" : " — sem ele a página inicial pode dar 404"}</span></div>
      </div>
      ${warnings.length ? `<div class="v10-note warn" style="margin-top:14px">${ic("alert")}<span>
        <b>Confira antes de publicar:</b><ul>${warnings.map((w) => `<li>${esc(w)}</li>`).join("")}</ul></span></div>` : ""}
      <div class="v10-table-wrap" style="margin-top:14px" tabindex="0" aria-label="Arquivos que serão publicados">
        <table class="v10-table"><thead><tr><th>Arquivo</th><th class="num">Tamanho</th></tr></thead>
        <tbody>${shown.map((f) => `<tr><td class="v10-mono">${esc(obj(f).path || f)}</td>
          <td class="num">${esc(fmtBytes(obj(f).size))}</td></tr>`).join("")}
          ${files.length > shown.length ? `<tr><td colspan="2">… e mais ${files.length - shown.length} arquivo(s).</td></tr>` : ""}
        </tbody></table>
      </div>`;
  }

  RENDER.publicar = async (body) => {
    const { state, err } = await stateOrWarn();
    const pub = obj(state.publish);
    const providers = obj(pub.providers);
    let preview = obj(pub.preview);
    let history = arr(pub.history);
    if (!PROVIDERS[S.provider]) S.provider = "github";

    body.innerHTML = `
      ${warnBanner(err)}
      <div class="v10-note danger">${ic("globe")}<span>
        <b>Publicar deixa o site público de verdade.</b> Qualquer pessoa com o link abre a página e baixa
        os arquivos listados abaixo — inclusive o código. Não publique chave de API, senha, arquivo pessoal
        nem nada que você não mostraria pra um estranho. O FreeCode não esconde nada por você aqui.</span></div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("file", "sm")}<span>O que vai pro ar</span></h3>
        <div data-role="preview">${publishPreviewHtml(preview)}</div>
        <div class="v10-row" style="margin-top:14px">
          <button type="button" class="v10-btn" data-act="refresh-preview">${ic("refresh", "sm")}<span>Atualizar prévia</span></button>
          <button type="button" class="v10-btn" data-act="export-zip">${ic("download", "sm")}<span>Exportar .zip do site</span></button>
          <span class="v10-hint" style="margin:0">O .zip é o mesmo pacote, pra você subir manualmente onde quiser.</span>
        </div>
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("rocket", "sm")}<span>Onde publicar</span></h3>
        <fieldset class="v10-fieldset">
          <legend class="v10-label">Provedor</legend>
          <div class="v10-seg" role="radiogroup" aria-label="Provedor de publicação" data-role="providers"></div>
        </fieldset>
        <div data-role="provider-box"></div>
        <div data-role="publish-result" style="margin-top:16px"></div>
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("clock", "sm")}<span>Histórico de publicações</span></h3>
        <div data-role="history"></div>
      </div>`;

    function paintHistory() {
      const box = body.querySelector('[data-role="history"]');
      box.innerHTML = history.length ? `<div class="v10-list">${history.map((h) => {
          const it = obj(h); const url = safeUrl(it.url);
          const prov = PROVIDERS[it.provider] ? PROVIDERS[it.provider].label : (it.provider || "Publicação");
          return `<div class="v10-list-row">
            <div class="v10-grow"><b>${esc(prov)}${it.repo ? " · " + esc(it.repo) : ""}</b>
              <span class="v10-meta">${url ? `<a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${esc(url)}</a>` : esc(it.url || "")}
              ${it.at ? " · " + esc(fmtWhen(it.at)) : ""}</span></div>
            ${url ? `<button type="button" class="v10-btn small" data-copy="${esc(url)}">${ic("copy", "sm")}<span>Copiar link</span></button>` : ""}
          </div>`;
        }).join("")}</div>`
        : emptyHtml("rocket", "Nenhuma publicação ainda", "Quando você publicar, o link e a data ficam guardados aqui.");
      box.querySelectorAll("[data-copy]").forEach((b) => { b.onclick = () => copyText(b.dataset.copy, "Link copiado."); });
    }
    paintHistory();

    body.querySelector('[data-act="refresh-preview"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Conferindo…");
      try {
        preview = obj(await api("/api/v10/publish/preview", {}));
        body.querySelector('[data-role="preview"]').innerHTML = publishPreviewHtml(preview);
        toast("Prévia atualizada.");
      } catch (e2) { toast(errMsg(e2), true); }
      busy(btn, false);
    };
    body.querySelector('[data-act="export-zip"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Gerando .zip…");
      try {
        const name = await downloadFrom("/api/v10/publish/export.zip", "site-freecode.zip");
        toast(`Download começou: ${name}`);
      } catch (e2) { toast(errMsg(e2), true); }
      busy(btn, false);
    };

    const segBox = body.querySelector('[data-role="providers"]');
    const providerBox = body.querySelector('[data-role="provider-box"]');
    const resultBox = body.querySelector('[data-role="publish-result"]');

    const connectedOf = (id) => !!obj(providers[id]).connected;

    function paintProviders() {
      segBox.innerHTML = "";
      Object.entries(PROVIDERS).forEach(([id, meta]) => {
        const on = S.provider === id;
        const conn = connectedOf(id);
        const user = obj(providers[id]).user;
        const btn = document.createElement("button");
        btn.type = "button";
        btn.className = "v10-seg-btn";
        btn.setAttribute("role", "radio");
        btn.setAttribute("aria-checked", on ? "true" : "false");
        btn.innerHTML = `<b>${ic(meta.icon)}<span>${esc(meta.label)}</span>
            ${conn ? `<span class="v10-chip ok">${ic("check", "sm")}<span>conectado${user ? ": " + esc(user) : ""}</span></span>`
                   : `<span class="v10-chip warn">${ic("alert", "sm")}<span>não conectado</span></span>`}</b>
          <small>${esc(meta.desc)}</small>`;
        btn.onclick = () => { S.provider = id; paintProviders(); paintProviderBox(); };
        segBox.appendChild(btn);
      });
    }

    function paintProviderBox() {
      const id = S.provider;
      const meta = PROVIDERS[id];
      const conn = connectedOf(id);
      const user = obj(providers[id]).user;
      let connectHtml = "";
      if (id === "github" && !conn) {
        connectHtml = `<div class="v10-note warn" style="margin-top:14px">${ic("key")}<span>
          <b>GitHub ainda não conectado.</b> Conecte sua conta em <b>Configurações → GitHub</b> (token pessoal)
          e volte aqui — o Publicar usa essa mesma conexão, sem pedir token de novo.</span></div>`;
      } else if (id !== "github" && !conn) {
        connectHtml = `<div class="v10-token-box">
          <h4>${ic("key", "sm")}<span>Conectar a ${esc(meta.label)} com token</span></h4>
          <ol>${meta.tokenSteps.map((s) => `<li>${esc(s)}</li>`).join("")}</ol>
          <p class="v10-hint"><a href="${esc(meta.tokenUrl)}" target="_blank" rel="noopener noreferrer">
            Abrir ${esc(meta.tokenHost)} ${ic("ext", "sm")}</a> · O token fica salvo só neste computador,
            nunca aparece na tela de novo e só é enviado pra ${esc(meta.label)}.</p>
          <label class="v10-label" for="v10-token-${id}">Token da ${esc(meta.label)}</label>
          <div class="v10-row">
            <input class="v10-input v10-grow" id="v10-token-${id}" type="password" autocomplete="off"
              placeholder="cole o token aqui" aria-label="Token da ${esc(meta.label)}">
            <button type="button" class="v10-btn" data-act="connect">${ic("check", "sm")}<span>Conectar</span></button>
          </div>
        </div>`;
      } else if (id !== "github" && conn) {
        connectHtml = `<div class="v10-row" style="margin-top:14px">
          <span class="v10-chip ok">${ic("check", "sm")}<span>${esc(meta.label)} conectada${user ? " como " + esc(user) : ""}</span></span>
          <button type="button" class="v10-btn small danger" data-act="disconnect">${ic("x", "sm")}<span>Desconectar (apaga o token)</span></button>
        </div>`;
      } else if (id === "github" && conn) {
        connectHtml = `<div class="v10-row" style="margin-top:14px">
          <span class="v10-chip ok">${ic("check", "sm")}<span>GitHub conectado${user ? " como " + esc(user) : ""}</span></span>
          <span class="v10-hint" style="margin:0">Pra desconectar, use Configurações → GitHub.</span>
        </div>`;
      }

      providerBox.innerHTML = `
        ${connectHtml}
        <label class="v10-label" for="v10-repo-name">${esc(meta.repoLabel)}</label>
        <input class="v10-input" id="v10-repo-name" type="text" autocomplete="off"
          placeholder="ex.: meu-site" aria-describedby="v10-repo-hint">
        <p class="v10-hint" id="v10-repo-hint">${esc(meta.repoHint)}</p>
        <div class="v10-row" style="margin-top:18px">
          <button type="button" class="v10-btn primary" data-act="publish" ${conn ? "" : "disabled"}>
            ${ic("rocket", "sm")}<span>Publicar na ${esc(meta.label)}</span></button>
          ${conn ? "" : `<span class="v10-hint" style="margin:0">Conecte a conta acima pra liberar o botão.</span>`}
        </div>`;

      const connectBtn = providerBox.querySelector('[data-act="connect"]');
      if (connectBtn) connectBtn.onclick = async () => {
        const input = providerBox.querySelector(`#v10-token-${id}`);
        const token = input.value.trim();
        if (!token) { toast("Cole o token primeiro.", true); input.focus(); return; }
        busy(connectBtn, true, "Conectando…");
        try {
          await api("/api/v10/publish/token", { provider: id, token });
          input.value = "";
          providers[id] = { ...obj(providers[id]), connected: true };
          toast(`${meta.label} conectada. Token salvo só neste computador.`);
          paintProviders(); paintProviderBox();
        } catch (e) { toast(errMsg(e), true); busy(connectBtn, false); }
      };
      const disconnectBtn = providerBox.querySelector('[data-act="disconnect"]');
      if (disconnectBtn) disconnectBtn.onclick = async () => {
        const ok = await modal({
          title: `Desconectar a ${meta.label}?`, iconName: "alert",
          sub: "O token salvo neste computador é apagado. O site já publicado continua no ar — só o FreeCode perde o acesso pra publicar de novo até você colar outro token.",
          actions: [{ id: "cancel", label: "Cancelar" }, { id: "ok", label: "Desconectar", danger: true, icon: "x" }],
        });
        if (ok !== "ok") return;
        busy(disconnectBtn, true, "Desconectando…");
        try {
          await api("/api/v10/publish/disconnect", { provider: id });
          providers[id] = { ...obj(providers[id]), connected: false, user: "" };
          toast(`${meta.label} desconectada. Token apagado.`);
          paintProviders(); paintProviderBox();
        } catch (e) { toast(errMsg(e), true); busy(disconnectBtn, false); }
      };

      providerBox.querySelector('[data-act="publish"]').onclick = async (e) => {
        const btn = e.currentTarget;
        const repoName = providerBox.querySelector("#v10-repo-name").value.trim();
        if (id === "github" && !repoName) {
          toast("Dê um nome pro repositório antes de publicar.", true);
          providerBox.querySelector("#v10-repo-name").focus();
          return;
        }
        if (repoName && !/^[A-Za-z0-9._-]+$/.test(repoName)) {
          toast("Nome só com letras, números, hífen, ponto e sublinhado — sem espaço nem acento.", true);
          providerBox.querySelector("#v10-repo-name").focus();
          return;
        }
        const fileCount = Number(preview.fileCount ?? arr(preview.files).length) || 0;
        const confirmed = await modal({
          title: "Publicar e deixar público?", iconName: "globe",
          sub: `Isso envia ${fileCount} arquivo(s) (${fmtBytes(preview.totalSize)}) pra ${meta.label}` +
            (repoName ? ` como "${repoName}"` : "") +
            ". Qualquer pessoa com o link vai poder abrir o site e baixar esses arquivos, inclusive o código.",
          bodyHtml: `<label class="v10-check"><input type="checkbox" data-role="understand">
            <span>Entendo que fica público e conferi a lista de arquivos (sem chave, senha ou arquivo pessoal).</span></label>`,
          actions: [
            { id: "cancel", label: "Cancelar" },
            { id: "ok", label: "Publicar agora", primary: true, icon: "rocket", disabled: true },
          ],
          onMount: (back) => {
            const check = back.querySelector('[data-role="understand"]');
            const okBtn = back.querySelector('[data-act="ok"]');
            check.addEventListener("change", () => { okBtn.disabled = !check.checked; });
          },
        });
        if (confirmed !== "ok") return;
        busy(btn, true, "Publicando…");
        resultBox.innerHTML = loadingHtml(`Enviando pra ${meta.label}… pode levar um tempinho.`);
        try {
          const r = obj(await api("/api/v10/publish", { provider: id, repoName, confirm: true }));
          const url = safeUrl(r.url);
          resultBox.innerHTML = `<div class="v10-result" role="status">
            <b>${ic("check", "sm")}<span>Site no ar${url ? "" : "!"}</span></b>
            ${r.message ? `<p class="v10-hint" style="margin-top:6px">${esc(r.message)}</p>` : ""}
            ${url ? `<p style="margin:10px 0 0"><a href="${esc(url)}" target="_blank" rel="noopener noreferrer">${esc(url)}</a></p>
              <div class="v10-row" style="margin-top:12px">
                <button type="button" class="v10-btn small" data-act="copy-url">${ic("copy", "sm")}<span>Copiar link</span></button>
                <a class="v10-btn small" href="${esc(url)}" target="_blank" rel="noopener noreferrer">${ic("ext", "sm")}<span>Abrir o site</span></a>
              </div>` : (r.url ? `<p class="v10-mono" style="margin:10px 0 0">${esc(r.url)}</p>` : "")}
            ${id === "github" ? `<p class="v10-hint">GitHub Pages às vezes leva 1–2 minutos pra primeira página responder. Se der 404, espere e recarregue.</p>` : ""}
          </div>`;
          resultBox.querySelector('[data-act="copy-url"]')?.addEventListener("click", () => copyText(url, "Link do site copiado."));
          toast("Publicado! Link na tela.");
          /* histórico atualizado sem fechar a tela */
          try {
            const fresh = await loadState();
            const freshHist = arr(obj(fresh.publish).history);
            if (freshHist.length !== history.length) { history = freshHist; paintHistory(); }
          } catch { /* histórico recarrega na próxima abertura */ }
        } catch (e2) {
          resultBox.innerHTML = errorHtml(e2);
          resultBox.querySelector("[data-v10-retry]")?.addEventListener("click", () => { resultBox.innerHTML = ""; });
          toast(errMsg(e2), true);
        }
        busy(btn, false);
      };
    }

    paintProviders();
    paintProviderBox();
  };

  /* ================= 2. CELULAR ================= */
  RENDER.celular = async (body) => {
    const { state, err } = await stateOrWarn();
    const phone = obj(state.phone);
    const sessions = arr(phone.sessions);
    const pending = arr(phone.pending);
    const connectedCount = sessions.filter((s) => obj(s).connected).length;

    const statusChip = !phone.enabled
      ? `<span class="v10-chip warn">${ic("alert", "sm")}<span>controle remoto desligado</span></span>`
      : phone.running
        ? `<span class="v10-chip ok">${ic("check", "sm")}<span>servidor do celular ligado</span></span>`
        : `<span class="v10-chip warn">${ic("alert", "sm")}<span>ligado nas configurações, mas o servidor não está rodando</span></span>`;

    body.innerHTML = `
      ${warnBanner(err)}
      <div class="v10-stat-row">
        <div class="v10-stat"><b>${sessions.length}</b><span>aparelho${sessions.length === 1 ? "" : "s"} pareado${sessions.length === 1 ? "" : "s"}</span></div>
        <div class="v10-stat"><b>${connectedCount}</b><span>conectado${connectedCount === 1 ? "" : "s"} agora</span></div>
        <div class="v10-stat"><b>${pending.length}</b><span>pendência${pending.length === 1 ? "" : "s"} na caixa</span></div>
      </div>
      <div class="v10-row" style="margin-top:14px">
        ${statusChip}
        ${phone.address ? `<span class="v10-chip">${ic("wifi", "sm")}<span class="v10-mono">${esc(phone.address)}</span></span>
          <button type="button" class="v10-btn small" data-act="copy-address">${ic("copy", "sm")}<span>Copiar endereço</span></button>` : ""}
        <span class="v10-grow"></span>
        <button type="button" class="v10-btn" data-act="refresh">${ic("refresh", "sm")}<span>Atualizar</span></button>
        <button type="button" class="v10-btn primary" data-act="test">${ic("bell", "sm")}<span>Mandar aviso de teste</span></button>
      </div>
      ${!phone.enabled ? `<div class="v10-note warn" style="margin-top:14px">${ic("phone")}<span>
        <b>O controle pelo celular está desligado.</b> Ligue em <b>Configurações → Remoto</b>, gere o código de
        pareamento lá e digite o endereço + código no app do celular (mesma Wi-Fi). As aprovações continuam aqui no PC.</span></div>` : ""}

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("phone", "sm")}<span>Aparelhos pareados</span></h3>
        ${sessions.length ? `<div class="v10-grid">${sessions.map((s) => {
          const it = obj(s);
          return `<div class="v10-session">
            <span class="v10-dot ${it.connected ? "ok" : "bad"}" aria-hidden="true"></span>
            <div class="v10-grow"><b>${esc(it.device || "Aparelho sem nome")}</b>
              <span class="v10-meta">${it.connected ? "Conectado agora" : "Desconectado"}${
                it.lastSeen ? " · visto " + esc(fmtWhen(it.lastSeen)) : ""}</span></div>
            <span class="v10-chip ${it.connected ? "ok" : ""}">${ic(it.connected ? "check" : "clock", "sm")}<span>${it.connected ? "online" : "offline"}</span></span>
          </div>`;
        }).join("")}</div>`
        : emptyHtml("phone", "Nenhum celular pareado",
            "Ligue o controle remoto em Configurações → Remoto e pareie o app do celular com o código de lá.")}
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("inbox", "sm")}<span>Pendências da caixa</span></h3>
        <p class="v10-hint" style="margin:0 0 12px">O que está esperando a sua decisão. Pra aprovar ou recusar,
          use a tela <b>Precisa de você</b> na barra lateral — aqui é o resumo, com o diff resumido.</p>
        ${pending.length ? `<div style="display:flex;flex-direction:column;gap:12px">${pending.map((raw) => {
          const it = obj(raw);
          const title = it.title || it.text || it.detail || "Pendência sem título";
          const detail = it.title && it.detail ? it.detail : (it.result || "");
          return `<article class="v10-pending-card">
            <div class="v10-row">
              <b class="v10-grow">${esc(title)}</b>
              ${it.kind ? `<span class="v10-chip">${esc(it.kind)}</span>` : ""}
              <span class="v10-chip warn">${ic("clock", "sm")}<span>aguardando você</span></span>
            </div>
            ${it.created || it.at ? `<span class="v10-meta" style="color:var(--faint);font-size:12.5px">${esc(fmtWhen(it.created || it.at))}${it.path ? " · " + esc(it.path) : ""}</span>` : ""}
            ${detail ? `<p>${esc(detail)}</p>` : ""}
            ${it.diff ? diffHtml(it.diff) : ""}
          </article>`;
        }).join("")}</div>`
        : emptyHtml("check", "Caixa vazia, tudo em dia",
            "Quando um agente precisar da sua aprovação ou terminar algo em segundo plano, aparece aqui e no celular.")}
      </div>

      <div class="v10-section">
        <div class="v10-note">${ic("info")}<span>
          <b>O limite honesto, sem enrolação:</b> o FreeCode não tem servidor de push (tipo WhatsApp/Telegram).
          O aviso só chega no celular se o app estiver aberto ou conectado a este PC na mesma Wi-Fi —
          se o app estiver fechado, a pendência fica guardada na caixa e aparece quando você abrir o app.
          E se este PC estiver desligado ou dormindo, nada roda nem avisa. O botão de teste acima manda um
          aviso pra caixa/celular pra você conferir esse caminho de verdade.</span></div>
      </div>`;

    body.querySelector('[data-act="copy-address"]')?.addEventListener("click", () =>
      copyText(String(phone.address), "Endereço copiado."));
    body.querySelector('[data-act="refresh"]').onclick = () => rerender(body, "celular");
    body.querySelector('[data-act="test"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Mandando…");
      try {
        const r = obj(await api("/api/v10/phone/test", {}));
        toast(r.message || "Aviso de teste mandado. Confira a caixa aqui e o app no celular (precisa estar aberto/conectado).");
        setTimeout(() => { if (S.view === "celular") rerender(body, "celular"); }, 600);
      } catch (e2) { toast(errMsg(e2), true); busy(btn, false); }
    };
  };

  /* ================= 3. MODO SPEC ================= */
  function normalizeSpec(raw) {
    const s = obj(raw && raw.spec ? raw.spec : raw);
    return {
      exists: !!s.exists || arr(s.sections).length > 0,
      approved: !!s.approved,
      idea: String(s.idea || ""),
      path: String(s.path || ""),
      sections: arr(s.sections).map((sec, i) => {
        const it = obj(sec);
        return {
          id: String(it.id || "secao-" + (i + 1)),
          title: String(it.title || "Seção " + (i + 1)),
          body: String(it.body || ""),
          approved: !!it.approved,
        };
      }),
      warning: String(s.warning || ""),
      checklist: arr(s.checklist).map((c) => {
        const it = obj(c);
        return { text: String(typeof c === "string" ? c : it.text || ""), done: !!it.done };
      }).filter((c) => c.text),
    };
  }

  RENDER.spec = async (body) => {
    const { state, err } = await stateOrWarn();
    let spec = normalizeSpec(state.spec);
    S.specDraft = spec.sections.map((s) => ({ ...s }));
    S.specDirty = false;

    body.innerHTML = `
      ${warnBanner(err)}
      <div class="v10-note">${ic("spec")}<span>
        <b>Como funciona:</b> você escreve a ideia, a IA monta a spec (o plano) em seções, você edita e
        <b>aprova seção por seção</b>. Só com tudo aprovado o botão de codificar libera — e a IA segue a
        spec aprovada, marcando o checklist conforme avança.</span></div>

      <div class="v10-section">
        <label class="v10-label" for="v10-spec-idea">Sua ideia</label>
        <textarea class="v10-textarea" id="v10-spec-idea" rows="4"
          placeholder="Ex.: um site de lista de tarefas com login simples, tema escuro e exportar em CSV…"></textarea>
        <div class="v10-row" style="margin-top:12px">
          <button type="button" class="v10-btn primary" data-act="generate">${ic("spark", "sm")}<span>${spec.exists ? "Gerar nova spec" : "Gerar spec"}</span></button>
          <button type="button" class="v10-btn" data-act="mode">${ic("spec", "sm")}<span>Ativar Modo Spec no chat</span></button>
          ${spec.path ? `<span class="v10-chip">${ic("file", "sm")}<span class="v10-mono">${esc(spec.path)}</span></span>` : ""}
        </div>
        <p class="v10-hint">Ativar o Modo Spec faz o chat planejar antes de codificar. Gerar de novo substitui a spec atual${spec.exists ? " (a aprovada também)" : ""}.</p>
      </div>
      <div data-role="spec-area"></div>`;

    const ideaInput = body.querySelector("#v10-spec-idea");
    ideaInput.value = spec.idea || "";
    const area = body.querySelector('[data-role="spec-area"]');

    const allApproved = () => S.specDraft.length > 0 && S.specDraft.every((s) => s.approved);
    const approvedCount = () => S.specDraft.filter((s) => s.approved).length;

    function paintSpec() {
      if (!spec.exists && !S.specDraft.length) {
        area.innerHTML = `<div class="v10-section">${emptyHtml("spec", "Nenhuma spec ainda",
          "Escreva a ideia acima e aperte Gerar spec. O plano aparece aqui em seções pra você aprovar uma a uma.")}</div>`;
        return;
      }
      const total = S.specDraft.length;
      const okCount = approvedCount();
      const pct = total ? Math.round((okCount / total) * 100) : 0;
      area.innerHTML = `
        ${spec.warning ? `<div class="v10-note warn" data-role="spec-warning">${ic("alert")}<span>${esc(spec.warning)}</span></div>` : ""}
        <div class="v10-section">
          <div class="v10-row">
            <h3 class="v10-section-title" style="margin:0">${ic("list", "sm")}<span>Seções da spec</span></h3>
            <span class="v10-chip ${allApproved() ? "ok" : "warn"}">${ic(allApproved() ? "check" : "clock", "sm")}
              <span>${okCount} de ${total} aprovada${total === 1 ? "" : "s"}</span></span>
            <span class="v10-chip warn ${S.specDirty ? "" : "hidden"}" data-role="dirty-chip">${ic("pen", "sm")}<span>edições não salvas</span></span>
            <span class="v10-grow"></span>
            <button type="button" class="v10-btn small" data-act="save" ${S.specDirty ? "" : "disabled"}>${ic("check", "sm")}<span>Salvar edições</span></button>
          </div>
          <div class="v10-progress" style="margin:12px 0 16px" role="progressbar" aria-valuemin="0" aria-valuemax="100"
            aria-valuenow="${pct}" aria-label="Seções aprovadas"><div style="width:${pct}%"></div></div>
          <div style="display:flex;flex-direction:column;gap:12px" data-role="sections"></div>
        </div>
        <div class="v10-section">
          <h3 class="v10-section-title">${ic("list", "sm")}<span>Checklist de execução</span></h3>
          ${spec.checklist.length ? `<div class="v10-checklist">${spec.checklist.map((c, i) => `
            <label class="v10-check ${c.done ? "done" : ""}">
              <input type="checkbox" data-check="${i}" ${c.done ? "checked" : ""}>
              <span>${esc(c.text)}</span>
            </label>`).join("")}</div>`
          : `<p class="v10-hint" style="margin:0">Sem itens de checklist nesta spec. Eles aparecem quando a spec é gerada com etapas.</p>`}
        </div>
        <div class="v10-section">
          <div class="v10-row">
            <button type="button" class="v10-btn primary" data-act="execute" ${allApproved() && !S.specDirty ? "" : "disabled"}>
              ${ic("play", "sm")}<span>Codificar seguindo a spec</span></button>
            <span class="v10-hint" style="margin:0">${allApproved()
              ? (S.specDirty ? "Salve as edições antes de codificar, pra IA seguir o texto que está na tela."
                             : "Tudo aprovado. A IA codifica seguindo esta spec e marca o checklist.")
              : `Faltam ${total - okCount} seção(ões) pra aprovar. O botão libera com tudo aprovado — é a trava do Modo Spec.`}</span>
          </div>
          ${spec.path ? `<p class="v10-hint">Arquivo da spec: <code>${esc(spec.path)}</code> — dá pra abrir e editar no editor também.</p>` : ""}
        </div>`;

      const sectionsBox = area.querySelector('[data-role="sections"]');
      S.specDraft.forEach((sec, idx) => {
        const card = document.createElement("article");
        card.className = "v10-spec-section" + (sec.approved ? " approved" : "");
        card.innerHTML = `
          <div class="v10-spec-head">
            <input class="v10-input v10-spec-title" type="text" autocomplete="off"
              aria-label="Título da seção ${idx + 1}">
            <span class="v10-chip ${sec.approved ? "ok" : "warn"}">${ic(sec.approved ? "check" : "clock", "sm")}
              <span>${sec.approved ? "aprovada" : "aguardando aprovação"}</span></span>
            <button type="button" class="v10-btn small ${sec.approved ? "" : "primary"}" data-act="approve">
              ${ic(sec.approved ? "x" : "check", "sm")}<span>${sec.approved ? "Desaprovar" : "Aprovar seção"}</span></button>
          </div>
          <label class="v10-label" for="v10-sec-body-${idx}">Conteúdo</label>
          <textarea class="v10-textarea" id="v10-sec-body-${idx}" rows="5"></textarea>`;
        const titleInput = card.querySelector(".v10-spec-title");
        const bodyInput = card.querySelector("textarea");
        titleInput.value = sec.title;
        bodyInput.value = sec.body;
        const markDirty = () => {
          sec.title = titleInput.value;
          sec.body = bodyInput.value;
          if (S.specDirty) return;
          S.specDirty = true;
          /* só mexe nos botões/chip: repintar aqui roubaria o foco de quem digita */
          area.querySelector('[data-role="dirty-chip"]')?.classList.remove("hidden");
          const saveBtn = area.querySelector('[data-act="save"]');
          if (saveBtn) saveBtn.disabled = false;
          const execBtn = area.querySelector('[data-act="execute"]');
          if (execBtn) execBtn.disabled = true;
        };
        titleInput.addEventListener("input", markDirty);
        bodyInput.addEventListener("input", markDirty);
        card.querySelector('[data-act="approve"]').onclick = async (e) => {
          const btn = e.currentTarget;
          const next = !sec.approved;
          busy(btn, true, next ? "Aprovando…" : "Desaprovando…");
          try {
            /* salva edições pendentes antes, pra aprovação valer pro texto da tela */
            if (S.specDirty) {
              spec = normalizeSpec(await api("/api/v10/spec/save", { sections: S.specDraft }));
              S.specDraft = spec.sections.map((s) => ({ ...s }));
              S.specDirty = false;
            }
            const r = await api("/api/v10/spec/approve", { sectionId: sec.id, approved: next });
            if (r && (r.sections || (r.spec && r.spec.sections))) {
              spec = normalizeSpec(r);
              S.specDraft = spec.sections.map((s) => ({ ...s }));
            } else {
              const target = S.specDraft.find((s) => s.id === sec.id);
              if (target) target.approved = next;
            }
            toast(next ? `Seção "${sec.title}" aprovada.` : `Seção "${sec.title}" voltou pra aguardando aprovação.`);
            paintSpec();
          } catch (e2) { toast(errMsg(e2), true); busy(btn, false); }
        };
        sectionsBox.appendChild(card);
      });

      area.querySelector('[data-act="save"]')?.addEventListener("click", async (e) => {
        const btn = e.currentTarget; busy(btn, true, "Salvando…");
        try {
          spec = normalizeSpec(await api("/api/v10/spec/save", { sections: S.specDraft }));
          S.specDraft = spec.sections.map((s) => ({ ...s }));
          S.specDirty = false;
          toast("Spec salva" + (spec.path ? ` em ${spec.path}` : "") + ".");
          paintSpec();
        } catch (e2) { toast(errMsg(e2), true); busy(btn, false); }
      });

      area.querySelectorAll("[data-check]").forEach((input) => {
        input.onchange = async () => {
          const index = Number(input.dataset.check);
          const done = input.checked;
          input.disabled = true;
          try {
            const r = await api("/api/v10/spec/check", { index, done });
            if (r && (r.checklist || (r.spec && r.spec.checklist))) spec = normalizeSpec(r);
            else if (spec.checklist[index]) spec.checklist[index].done = done;
            paintSpec();
          } catch (e2) {
            input.checked = !done;
            input.disabled = false;
            toast(errMsg(e2), true);
          }
        };
      });

      area.querySelector('[data-act="execute"]')?.addEventListener("click", async (e) => {
        const btn = e.currentTarget;
        const ok = await modal({
          title: "Codificar seguindo a spec?", iconName: "play",
          sub: "A IA começa a executar a spec aprovada agora, seção por seção, marcando o checklist. Escrita e comandos continuam pedindo sua aprovação no chat (a menos que o Sempre permitir esteja ligado).",
          actions: [{ id: "cancel", label: "Ainda não" }, { id: "ok", label: "Começar a codificar", primary: true, icon: "play" }],
        });
        if (ok !== "ok") return;
        busy(btn, true, "Começando…");
        try {
          const r = obj(await api("/api/v10/spec/execute", {}));
          toast(r.message || "Execução da spec começou. Acompanhe no chat.");
          close();
        } catch (e2) { toast(errMsg(e2), true); busy(btn, false); }
      });
    }

    body.querySelector('[data-act="generate"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const idea = ideaInput.value.trim();
      if (!idea) { toast("Escreva a ideia primeiro — uma ou duas frases já bastam.", true); ideaInput.focus(); return; }
      if (spec.exists) {
        const ok = await modal({
          title: "Gerar nova spec por cima?", iconName: "alert",
          sub: "A spec atual (inclusive as aprovações e o checklist) é substituída pela nova. Isso não apaga código já feito.",
          actions: [{ id: "cancel", label: "Cancelar" }, { id: "ok", label: "Gerar nova spec", danger: true, icon: "spark" }],
        });
        if (ok !== "ok") return;
      }
      busy(btn, true, "Gerando spec…");
      area.innerHTML = `<div class="v10-section">${loadingHtml("A IA está montando o plano em seções…")}</div>`;
      try {
        spec = normalizeSpec(await api("/api/v10/spec/generate", { idea }));
        S.specDraft = spec.sections.map((s) => ({ ...s }));
        S.specDirty = false;
        toast("Spec gerada. Revise e aprove seção por seção.");
        rerender(body, "spec");
      } catch (e2) {
        toast(errMsg(e2), true);
        busy(btn, false);
        paintSpec();
      }
    };
    body.querySelector('[data-act="mode"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Ativando…");
      try {
        const r = obj(await api("/api/v10/spec/mode", {}));
        toast(r.message || "Modo Spec ativado no chat: planejar e aprovar antes de codificar.");
      } catch (e2) { toast(errMsg(e2), true); }
      busy(btn, false);
    };

    paintSpec();
  };

  /* ================= 4. BACKUP ================= */
  const BACKUP_ITEMS = [
    ["account", "Conta local", "Perfil e dados da conta deste aparelho."],
    ["config", "Configurações", "Preferências, modelos padrão, permissões e MCP."],
    ["memory", "Memória", "O que a IA guardou sobre você e os projetos."],
    ["skills", "Skills", "Suas skills criadas e instaladas."],
    ["conversations", "Conversas", "Histórico de conversas do chat."],
    ["projects", "Projetos", "Arquivos das pastas de projeto — pode deixar o backup bem grande."],
  ];

  RENDER.backup = async (body) => {
    const { state, err } = await stateOrWarn();
    const backup = obj(state.backup);
    S.backupFile = null;
    S.backupPreview = null;

    body.innerHTML = `
      ${warnBanner(err)}
      <div class="v10-row">
        ${backup.lastExport
          ? `<span class="v10-chip ok">${ic("check", "sm")}<span>último backup exportado ${esc(fmtWhen(backup.lastExport))}</span></span>`
          : `<span class="v10-chip warn">${ic("alert", "sm")}<span>nenhum backup exportado ainda neste aparelho</span></span>`}
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("download", "sm")}<span>Exportar backup</span></h3>
        <p class="v10-hint" style="margin:0 0 8px">Escolha o que entra no arquivo. Guarde o backup num lugar seguro
          (pendrive, nuvem sua) — ele é a cópia pra restaurar em outro PC ou depois de um problema.</p>
        <div class="v10-backup-grid" data-role="include">
          ${BACKUP_ITEMS.map(([key, label, desc]) => `
            <label class="v10-check"><input type="checkbox" data-include="${key}" ${key === "projects" ? "" : "checked"}>
              <span>${esc(label)}<small>${esc(desc)}</small></span></label>`).join("")}
        </div>

        <div class="v10-token-box">
          <h4>${ic("shield", "sm")}<span>Segredos (chaves de API e tokens)</span></h4>
          <p class="v10-hint" style="margin:0">Por padrão os segredos <b>ficam fora</b> do backup — é o jeito seguro de
            guardar e compartilhar o arquivo. Só inclua se for restaurar no seu próprio aparelho, e aí o arquivo
            sai <b>criptografado com senha</b>: sem a senha, ninguém abre (nem você — guarde bem).</p>
          <label class="v10-check"><input type="checkbox" data-role="include-secrets">
            <span>Incluir segredos neste backup (criptografado com senha)</span></label>
          <div data-role="export-password-box" class="hidden">
            <label class="v10-label" for="v10-backup-password">Senha do backup</label>
            <input class="v10-input" id="v10-backup-password" type="password" autocomplete="new-password"
              placeholder="crie uma senha forte e guarde fora do arquivo">
            <p class="v10-hint">A senha não fica salva no FreeCode. Perdeu a senha, perdeu o acesso aos segredos do backup.</p>
          </div>
        </div>

        <div class="v10-row" style="margin-top:16px">
          <button type="button" class="v10-btn primary" data-act="export">${ic("download", "sm")}<span>Exportar e baixar backup</span></button>
          <span class="v10-hint" style="margin:0" data-role="export-status"></span>
        </div>
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("upload", "sm")}<span>Importar backup</span></h3>
        <p class="v10-hint" style="margin:0 0 12px">Escolha um arquivo de backup do FreeCode. Primeiro você vê a prévia
          do que tem dentro — nada é restaurado sem a sua confirmação, e um ponto de restauração (checkpoint) é
          criado antes pra desfazer se precisar.</p>
        <div class="v10-file-drop">
          <label class="v10-btn" style="cursor:pointer">${ic("file", "sm")}<span>Escolher arquivo de backup</span>
            <input type="file" data-role="import-file" class="hidden"
              accept=".zip,.fcbackup,.json,application/zip,application/json"></label>
          <span class="v10-file-name" data-role="import-name">Nenhum arquivo escolhido.</span>
        </div>
        <label class="v10-label" for="v10-import-password">Senha do backup (só se ele foi exportado com segredos)</label>
        <input class="v10-input" id="v10-import-password" type="password" autocomplete="off"
          placeholder="deixe vazio se o backup não tem senha">
        <div class="v10-row" style="margin-top:14px">
          <button type="button" class="v10-btn" data-act="preview" disabled>${ic("visual", "sm")}<span>Ver prévia do backup</span></button>
          <button type="button" class="v10-btn primary" data-act="import" disabled>${ic("upload", "sm")}<span>Importar e restaurar</span></button>
        </div>
        <div data-role="import-preview" style="margin-top:16px"></div>
      </div>`;

    const secretsCheck = body.querySelector('[data-role="include-secrets"]');
    const passwordBox = body.querySelector('[data-role="export-password-box"]');
    const passwordInput = body.querySelector("#v10-backup-password");
    secretsCheck.onchange = () => {
      passwordBox.classList.toggle("hidden", !secretsCheck.checked);
      if (secretsCheck.checked) passwordInput.focus();
      else passwordInput.value = "";
    };

    body.querySelector('[data-act="export"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const status = body.querySelector('[data-role="export-status"]');
      const include = {};
      body.querySelectorAll("[data-include]").forEach((c) => { include[c.dataset.include] = c.checked; });
      if (!Object.values(include).some(Boolean)) {
        toast("Marque pelo menos uma coisa pra entrar no backup.", true);
        return;
      }
      const includeSecrets = secretsCheck.checked;
      const password = includeSecrets ? passwordInput.value : "";
      if (includeSecrets && password.length < 6) {
        toast("Com segredos, a senha precisa de pelo menos 6 caracteres.", true);
        passwordInput.focus();
        return;
      }
      busy(btn, true, "Gerando backup…");
      status.textContent = "";
      try {
        let conversations = null;
        try { conversations = JSON.parse(localStorage.getItem("freecode.sessions") || "null"); } catch (e3) { conversations = null; }
        const r = obj(await api("/api/v10/backup/export", { include, includeSecrets, password, conversations }));
        passwordInput.value = "";
        if (r.download) {
          const name = await downloadFrom(String(r.download), r.filename || "freecode-backup.zip");
          status.textContent = `Backup baixado: ${name}${r.size ? " (" + fmtBytes(r.size) + ")" : ""}${r.encrypted ? " · criptografado com senha" : " · sem segredos"}.`;
          toast("Backup exportado e baixado.");
        } else {
          status.textContent = r.message || "Backup gerado no servidor, mas ele não devolveu o link de download.";
          toast(status.textContent, !r.ok);
        }
      } catch (e2) { toast(errMsg(e2), true); }
      busy(btn, false);
    };

    const fileInput = body.querySelector('[data-role="import-file"]');
    const fileName = body.querySelector('[data-role="import-name"]');
    const previewBtn = body.querySelector('[data-act="preview"]');
    const importBtn = body.querySelector('[data-act="import"]');
    const previewBox = body.querySelector('[data-role="import-preview"]');
    const importPassword = body.querySelector("#v10-import-password");

    fileInput.onchange = async () => {
      const file = fileInput.files && fileInput.files[0];
      fileInput.value = "";
      S.backupFile = null; S.backupPreview = null;
      previewBtn.disabled = true; importBtn.disabled = true;
      previewBox.innerHTML = "";
      if (!file) { fileName.textContent = "Nenhum arquivo escolhido."; return; }
      fileName.textContent = `Lendo ${file.name} (${fmtBytes(file.size)})…`;
      try {
        const base64 = await fileToBase64(file);
        S.backupFile = { name: file.name, size: file.size, base64 };
        fileName.textContent = `${file.name} · ${fmtBytes(file.size)}`;
        previewBtn.disabled = false;
        toast("Arquivo lido. Aperte Ver prévia pra conferir o conteúdo antes de restaurar.");
      } catch (e2) {
        fileName.textContent = "Não consegui ler esse arquivo.";
        toast(errMsg(e2), true);
      }
    };

    previewBtn.onclick = async () => {
      if (!S.backupFile) return;
      busy(previewBtn, true, "Lendo prévia…");
      previewBox.innerHTML = loadingHtml("Conferindo o que tem dentro do backup…");
      try {
        const r = obj(await api("/api/v10/backup/preview", {
          dataBase64: S.backupFile.base64, password: importPassword.value,
        }));
        S.backupPreview = r;
        const manifest = obj(r.manifest);
        const items = arr(manifest.items);
        previewBox.innerHTML = `<div class="v10-card">
          <h3>${ic("file", "sm")}<span>Prévia de ${esc(S.backupFile.name)}</span>
            ${manifest.encrypted ? `<span class="v10-chip warn">${ic("lock", "sm")}<span>criptografado (tem segredos)</span></span>`
                                 : `<span class="v10-chip ok">${ic("shield", "sm")}<span>sem segredos</span></span>`}</h3>
          ${manifest.created ? `<p class="v10-hint" style="margin-top:0">Backup criado ${esc(fmtWhen(manifest.created))}.</p>` : ""}
          ${items.length ? `<div class="v10-list">${items.map((raw) => {
            const it = obj(raw);
            const label = typeof raw === "string" ? raw : (it.label || it.name || it.key || it.path || "item");
            const extra = [it.count != null ? `${it.count} item(ns)` : "", it.size != null ? fmtBytes(it.size) : ""]
              .filter(Boolean).join(" · ");
            return `<div class="v10-list-row"><div class="v10-grow"><b>${esc(label)}</b>
              ${extra ? `<span class="v10-meta">${esc(extra)}</span>` : ""}</div>
              <span class="v10-chip ok">${ic("check", "sm")}<span>no backup</span></span></div>`;
          }).join("")}</div>`
          : `<p class="v10-hint">O servidor não detalhou os itens deste backup. Confira a data e o arquivo antes de restaurar.</p>`}
          <p class="v10-hint">Nada foi restaurado ainda. Se estiver certo, aperte <b>Importar e restaurar</b>.</p>
        </div>`;
        importBtn.disabled = false;
      } catch (e2) {
        S.backupPreview = null;
        importBtn.disabled = true;
        previewBox.innerHTML = errorHtml(e2);
        previewBox.querySelector("[data-v10-retry]")?.addEventListener("click", () => previewBtn.click());
        toast(errMsg(e2), true);
      }
      busy(previewBtn, false);
    };

    importBtn.onclick = async () => {
      if (!S.backupFile || !S.backupPreview) {
        toast("Veja a prévia primeiro, pra saber o que vai ser restaurado.", true);
        return;
      }
      const manifest = obj(S.backupPreview.manifest);
      const ok = await modal({
        title: "Restaurar este backup?", iconName: "alert",
        sub: `Isso restaura ${S.backupFile.name}${manifest.created ? " (criado " + fmtWhen(manifest.created) + ")" : ""} ` +
          "por cima dos dados atuais deste aparelho. Um checkpoint é criado antes, pra desfazer se algo der errado." +
          (manifest.encrypted ? " Como o backup tem segredos, as chaves e tokens dele também voltam." : ""),
        bodyHtml: `<label class="v10-check"><input type="checkbox" data-role="understand">
          <span>Entendo que os dados atuais serão substituídos pelos do backup.</span></label>`,
        actions: [
          { id: "cancel", label: "Cancelar" },
          { id: "ok", label: "Importar e restaurar", danger: true, icon: "upload", disabled: true },
        ],
        onMount: (back) => {
          const check = back.querySelector('[data-role="understand"]');
          const okBtn = back.querySelector('[data-act="ok"]');
          check.addEventListener("change", () => { okBtn.disabled = !check.checked; });
        },
      });
      if (ok !== "ok") return;
      busy(importBtn, true, "Restaurando…");
      try {
        const r = obj(await api("/api/v10/backup/import", {
          dataBase64: S.backupFile.base64, password: importPassword.value, confirm: true,
        }));
        importPassword.value = "";
        previewBox.innerHTML = `<div class="v10-result" role="status">
          <b>${ic("check", "sm")}<span>Backup restaurado</span></b>
          <p class="v10-hint" style="margin-top:6px">${esc(r.message || "Pronto. Se algo parecer fora do lugar, feche e abra o FreeCode de novo.")}
          ${r.checkpoint ? ` Checkpoint de segurança: <code>${esc(r.checkpoint)}</code>.` : ""}</p></div>`;
        toast("Backup restaurado.");
        importBtn.disabled = true;
      } catch (e2) { toast(errMsg(e2), true); busy(importBtn, false); }
    };
  };

  /* ================= 5. TESTE VISUAL ================= */
  function diffScoreLabel(v) {
    const n = Number(v);
    if (!isFinite(n)) return "";
    const pct = n <= 1 ? n * 100 : n;
    return `${pct >= 10 ? Math.round(pct) : pct.toFixed(1).replace(".", ",")}%`;
  }
  function shotHtml(label, image, meta) {
    const src = safeImg(image);
    return `<div class="v10-shot">
      <div class="v10-shot-head">${ic("camera", "sm")}<span>${esc(label)}</span>
        ${meta ? `<span class="v10-meta">${esc(meta)}</span>` : ""}</div>
      ${src ? `<img src="${esc(src)}" alt="Captura ${esc(label)}">`
            : `<div class="v10-shot-empty">${ic("visual")}<div>Sem imagem pra mostrar aqui ainda.</div></div>`}
    </div>`;
  }

  RENDER.visual = async (body) => {
    const { state, err } = await stateOrWarn();
    let history = arr(obj(state.visual).history);
    /* histórico pode vir de rota própria se o state vier vazio */
    if (!history.length && !err) {
      try {
        const r = obj(await api("/api/v10/visual/history"));
        history = arr(r.history || r.items);
      } catch { /* fica o do state; capturar continua funcionando */ }
    }

    body.innerHTML = `
      ${warnBanner(err)}
      <div class="v10-note">${ic("visual")}<span>
        <b>Como funciona:</b> capture o <b>antes</b>, mexa no visual (ou peça pra IA mexer), capture o
        <b>depois</b> e compare. Sem HTML colado, a captura usa a página do projeto; colando HTML, captura
        exatamente esse código — bom pra testar um trecho isolado.</span></div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("camera", "sm")}<span>Capturar</span></h3>
        <div class="v10-form-grid">
          <div><label class="v10-label" for="v10-visual-title">Título da captura</label>
            <input class="v10-input" id="v10-visual-title" type="text" autocomplete="off"
              placeholder="Ex.: tela inicial do site"></div>
          <div><label class="v10-label" for="v10-visual-phase">Momento</label>
            <select class="v10-select" id="v10-visual-phase">
              <option value="before">Antes da mudança</option>
              <option value="after">Depois da mudança</option>
            </select></div>
        </div>
        <label class="v10-label" for="v10-visual-html">HTML pra capturar (opcional)</label>
        <textarea class="v10-textarea mono" id="v10-visual-html" rows="5"
          placeholder="Deixe vazio pra capturar a página do projeto, ou cole um HTML aqui…"></textarea>
        <div class="v10-row" style="margin-top:14px">
          <button type="button" class="v10-btn primary" data-act="capture">${ic("camera", "sm")}<span>Capturar agora</span></button>
          <span class="v10-hint" style="margin:0" data-role="capture-status"></span>
        </div>
        <div data-role="last-capture" style="margin-top:16px"></div>
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("compare", "sm")}<span>Comparar antes × depois</span></h3>
        <div class="v10-form-grid">
          <div><label class="v10-label" for="v10-visual-before">Antes</label>
            <select class="v10-select" id="v10-visual-before"></select></div>
          <div><label class="v10-label" for="v10-visual-after">Depois</label>
            <select class="v10-select" id="v10-visual-after"></select></div>
        </div>
        <div class="v10-row" style="margin-top:14px">
          <button type="button" class="v10-btn primary" data-act="compare">${ic("compare", "sm")}<span>Comparar</span></button>
          <span class="v10-hint" style="margin:0">O diffScore diz quanto da tela mudou: perto de 0% é quase igual, perto de 100% mudou tudo.</span>
        </div>
        <div data-role="compare-result" style="margin-top:16px"></div>
      </div>

      <div class="v10-section">
        <h3 class="v10-section-title">${ic("clock", "sm")}<span>Histórico de testes visuais</span></h3>
        <div data-role="history"></div>
      </div>`;

    const titleInput = body.querySelector("#v10-visual-title");
    const phaseSel = body.querySelector("#v10-visual-phase");
    const htmlInput = body.querySelector("#v10-visual-html");
    const beforeSel = body.querySelector("#v10-visual-before");
    const afterSel = body.querySelector("#v10-visual-after");
    const compareBox = body.querySelector('[data-role="compare-result"]');

    /* opções de comparação: capturas da sessão + ids do histórico */
    function captureOptions() {
      const opts = [];
      const seen = new Set();
      S.visualCaptures.forEach((c) => {
        if (c.id && !seen.has(String(c.id))) {
          seen.add(String(c.id));
          opts.push({ id: String(c.id), label: `${c.phase === "after" ? "Depois" : "Antes"} · ${c.title || "captura"}${c.at ? " · " + fmtWhen(c.at) : ""}`, phase: c.phase });
        }
      });
      history.forEach((raw) => {
        const it = obj(raw);
        if (it.id && !seen.has(String(it.id))) {
          seen.add(String(it.id));
          opts.push({ id: String(it.id), label: `${it.title || "teste visual"}${it.at ? " · " + fmtWhen(it.at) : ""}`, phase: "" });
        }
      });
      return opts;
    }
    function paintCompareSelects() {
      const opts = captureOptions();
      const fill = (sel, preferPhase, avoidId) => {
        const current = sel.value;
        sel.innerHTML = opts.length
          ? opts.map((o) => `<option value="${esc(o.id)}">${esc(o.label)}</option>`).join("")
          : `<option value="">Nenhuma captura ainda</option>`;
        if (sel.dataset.touched && current && opts.some((o) => o.id === current)) {
          sel.value = current; // escolha manual do usuário fica
        } else {
          /* automático: captura mais recente daquele momento; sem ela,
             a primeira opção que não repete o outro lado */
          const pref = [...opts].reverse().find((o) => o.phase === preferPhase)
            || opts.find((o) => o.id !== avoidId) || opts[0];
          if (pref) sel.value = pref.id;
        }
        sel.disabled = !opts.length;
      };
      fill(beforeSel, "before", "");
      fill(afterSel, "after", beforeSel.value);
      body.querySelector('[data-act="compare"]').disabled = opts.length < 2;
    }
    [beforeSel, afterSel].forEach((sel) =>
      sel.addEventListener("change", () => { sel.dataset.touched = "1"; }));
    function paintHistory() {
      const box = body.querySelector('[data-role="history"]');
      if (!history.length) {
        box.innerHTML = emptyHtml("visual", "Nenhum teste visual ainda",
          "Capture o antes e o depois e compare — o resultado fica guardado aqui.");
        return;
      }
      box.innerHTML = `<div class="v10-list">${history.map((raw) => {
        const it = obj(raw);
        const before = safeImg(it.before);
        const after = safeImg(it.after);
        const score = diffScoreLabel(it.diffScore);
        return `<div class="v10-list-row">
          ${before ? `<img class="v10-visual-thumb" src="${esc(before)}" alt="Antes: ${esc(it.title || "teste visual")}">` : ""}
          ${after ? `<img class="v10-visual-thumb" src="${esc(after)}" alt="Depois: ${esc(it.title || "teste visual")}">` : ""}
          <div class="v10-grow"><b>${esc(it.title || "Teste visual")}</b>
            <span class="v10-meta">${it.at ? esc(fmtWhen(it.at)) : ""}${score ? ` · mudou ${score} da tela` : ""}</span></div>
          ${score ? `<span class="v10-chip ${(Number(it.diffScore) <= 1 ? Number(it.diffScore) * 100 : Number(it.diffScore)) <= 1 ? "ok" : "warn"}">
            ${ic("compare", "sm")}<span>diff ${esc(score)}</span></span>` : ""}
        </div>`;
      }).join("")}</div>`;
    }
    async function refreshHistory() {
      try {
        const r = obj(await api("/api/v10/visual/history"));
        const fresh = arr(r.history || r.items);
        if (fresh.length) history = fresh;
      } catch { /* mantém o que já está na tela */ }
      paintHistory();
      paintCompareSelects();
    }

    body.querySelector('[data-act="capture"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const status = body.querySelector('[data-role="capture-status"]');
      const title = titleInput.value.trim() || "Captura do projeto";
      const phase = phaseSel.value === "after" ? "after" : "before";
      busy(btn, true, "Capturando…");
      status.textContent = "";
      try {
        const r = obj(await api("/api/v10/visual/capture", { title, phase, html: htmlInput.value }));
        const capture = { id: r.id, title, phase, image: r.image || r.url || "", at: r.at || Date.now() };
        if (capture.id) S.visualCaptures.push(capture);
        body.querySelector('[data-role="last-capture"]').innerHTML =
          `<div class="v10-visual-pair" style="grid-template-columns:1fr">${shotHtml(
            (phase === "after" ? "Depois" : "Antes") + " · " + title, capture.image, fmtWhen(capture.at))}</div>` +
          (r.note ? `<p class="v10-hint">${esc(r.note)}</p>` : "");
        status.textContent = phase === "before"
          ? "Antes capturado. Agora mexa no visual e capture o depois."
          : "Depois capturado. Compare aqui embaixo.";
        toast("Captura feita: " + title);
        if (phase === "before") phaseSel.value = "after";
        paintCompareSelects();
        refreshHistory();
      } catch (e2) { toast(errMsg(e2), true); }
      busy(btn, false);
    };

    body.querySelector('[data-act="compare"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const beforeId = beforeSel.value;
      const afterId = afterSel.value;
      if (!beforeId || !afterId) { toast("Capture o antes e o depois primeiro.", true); return; }
      if (beforeId === afterId) { toast("Escolha duas capturas diferentes pra comparar.", true); return; }
      busy(btn, true, "Comparando…");
      compareBox.innerHTML = loadingHtml("Comparando as duas capturas…");
      try {
        const r = obj(await api("/api/v10/visual/compare", { beforeId, afterId }));
        S.visualCompare = r;
        const score = diffScoreLabel(r.diffScore);
        const localBefore = S.visualCaptures.find((c) => String(c.id) === beforeId);
        const localAfter = S.visualCaptures.find((c) => String(c.id) === afterId);
        compareBox.innerHTML = `
          <div class="v10-row" style="align-items:flex-end;margin-bottom:14px">
            <div><div class="v10-diff-score">${esc(score || "—")}</div>
              <span class="v10-hint" style="margin:0">da tela mudou (diffScore)</span></div>
            ${score ? `<span class="v10-chip ${Number(r.diffScore) === 0 ? "ok" : "warn"}">
              ${ic(Number(r.diffScore) === 0 ? "check" : "alert", "sm")}
              <span>${Number(r.diffScore) === 0 ? "idêntico" : "houve mudança visual"}</span></span>` : ""}
            ${r.summary ? `<span class="v10-hint" style="margin:0">${esc(r.summary)}</span>` : ""}
          </div>
          <div class="v10-visual-pair">
            ${shotHtml("Antes", r.before || (localBefore && localBefore.image), localBefore ? localBefore.title : "")}
            ${shotHtml("Depois", r.after || (localAfter && localAfter.image), localAfter ? localAfter.title : "")}
          </div>`;
        refreshHistory();
      } catch (e2) {
        compareBox.innerHTML = errorHtml(e2);
        compareBox.querySelector("[data-v10-retry]")?.addEventListener("click", () => btn.click());
        toast(errMsg(e2), true);
      }
      busy(btn, false);
    };

    paintHistory();
    paintCompareSelects();
  };

  /* ---------------- API pública + início ---------------- */
  window.fcV10 = { open, close };
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", initSidebar);
  else initSidebar();
})();
