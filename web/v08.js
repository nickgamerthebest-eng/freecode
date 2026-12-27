"use strict";
/* FreeCode v0.8 — camada nova do frontend (arquivo próprio, sem editar
   app.js/studio.js/empresa.js/v07.js):
   - Loja (skills, assistentes e equipes: instalar, favoritar, avaliar,
     exportar/importar pacote, catálogo por URL)
   - Call (ligação por voz com a IA: voz escolhida, escuta contínua,
     interrupção, transcrição, memória e tarefas)
   - Temas (grade com prévia, editor personalizado, importar/exportar)
   - Pro (Best-of-N, gateway local, atualização e depurador)
   - Editor nível VS Code sobre a IDE existente (autocomplete, F12,
     referências, renomear, formatar, diagnósticos, minimapa, breadcrumbs,
     busca/substituição no projeto)
   - Comando de voz fora da call (botão flutuante de microfone)
   Tudo em overlays próprios via window.fcV08.open(view). Se o backend da
   v0.8 ainda não existir neste build (404), cada tela avisa com clareza e
   nada trava o resto do app. Ícones SVG no mesmo traço do app, sem emoji.
   Hooks de teste da call: window.__fcCallMock = {voices, speak, recognition}. */

(() => {
  const $ = (id) => document.getElementById(id);
  const esc = (s) => String(s ?? "").replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" }[c]));
  const UNAVAILABLE = "Recurso da v0.8 indisponível neste build (o servidor ainda não tem essa rota). Atualize o FreeCode e tente de novo.";
  const norm = (s) => String(s || "").toLowerCase().normalize("NFD").replace(/[\u0300-\u036f]/g, "").trim();

  /* Ícones SVG inline, mesmo traço do app.js/studio.js/v07.js (24x24) */
  const IC = {
    store: '<path d="m2 7 4.4-4.4A2 2 0 0 1 7.8 2h8.4a2 2 0 0 1 1.4.6L22 7"/><path d="M2 7v1a3 3 0 0 0 6 0 3 3 0 0 0 6 0 3 3 0 0 0 6 0V7"/><path d="M2 7h20"/><path d="M4 12v8a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-8"/><path d="M9 22v-5h6v5"/>',
    phoneCall: '<path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1 1 .4 2 .7 2.9a2 2 0 0 1-.5 2.1L8.1 10a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.4c.9.3 1.9.5 2.9.7a2 2 0 0 1 1.6 2Z"/><path d="M15 3a6 6 0 0 1 6 6"/><path d="M15 6a3 3 0 0 1 3 3"/>',
    palette: '<circle cx="13.5" cy="6.5" r="1.2"/><circle cx="17.5" cy="10.5" r="1.2"/><circle cx="8.5" cy="7.5" r="1.2"/><circle cx="6.5" cy="12.5" r="1.2"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.9 0 1.6-.7 1.6-1.6 0-.4-.2-.8-.4-1.1-.3-.4-.4-.8-.4-1.2 0-.9.7-1.6 1.6-1.6h2c3 0 5.6-2.4 5.6-5.5C22 6 17.5 2 12 2Z"/>',
    pro: '<path d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21 7 14.2 2 9.3l6.9-1Z"/>',
    x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
    check: '<path d="M20 6 9 17l-5-5"/>',
    refresh: '<path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>',
    search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
    download: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/><path d="M12 15V3"/>',
    upload: '<path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m17 8-5-5-5 5"/><path d="M12 3v12"/>',
    trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
    plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
    copy: '<rect x="9" y="9" width="12" height="12" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>',
    play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
    alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
    info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
    heart: '<path d="M19 14c1.5-1.5 3-3.2 3-5.5A5.5 5.5 0 0 0 16.5 3c-1.8 0-3.4 1-4.5 2.5C10.9 4 9.3 3 7.5 3A5.5 5.5 0 0 0 2 8.5c0 2.3 1.5 4 3 5.5l7 7Z"/>',
    star: '<path d="m12 2 3.1 6.3 6.9 1-5 4.9 1.2 6.8L12 17.8 5.8 21 7 14.2 2 9.3l6.9-1Z"/>',
    spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
    bot: '<path d="M12 8V4H8"/><rect x="4" y="8" width="16" height="12" rx="2"/><path d="M2 14h2"/><path d="M20 14h2"/><path d="M15 13v2"/><path d="M9 13v2"/>',
    users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5c.8-3.7 3.4-5.5 6.5-5.5s5.7 1.8 6.5 5.5"/><path d="M16 5.2a3.5 3.5 0 0 1 0 5.6"/><path d="M18.8 15.3c1.6.9 2.5 2.6 2.8 5.2"/>',
    layers: '<path d="m12.8 2.9 8.9 4.4a1 1 0 0 1 0 1.8l-8.9 4.4a2 2 0 0 1-1.8 0L2.2 9.1a1 1 0 0 1 0-1.8l8.9-4.4a2 2 0 0 1 1.8 0Z"/><path d="m22 12.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 12.5"/><path d="m22 17.5-8.9 4.4a2 2 0 0 1-1.8 0L2.4 17.5"/>',
    mic: '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><path d="M12 19v3"/>',
    micOff: '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><path d="M12 19v3"/><path d="m2 2 20 20"/>',
    phoneDown: '<path d="M22 16.9v3a2 2 0 0 1-2.2 2 19.8 19.8 0 0 1-8.6-3.1 19.5 19.5 0 0 1-6-6A19.8 19.8 0 0 1 2.1 4.2 2 2 0 0 1 4.1 2h3a2 2 0 0 1 2 1.7c.1 1 .4 2 .7 2.9a2 2 0 0 1-.5 2.1L8.1 10a16 16 0 0 0 6 6l1.3-1.3a2 2 0 0 1 2.1-.4c.9.3 1.9.5 2.9.7a2 2 0 0 1 1.6 2Z"/><path d="m16 3 5 5"/><path d="m21 3-5 5"/>',
    volume: '<path d="M11 4.7 6.7 8.2A2 2 0 0 1 5.5 8.6H3v6.8h2.5c.4 0 .8.1 1.2.4L11 19.3Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>',
    brain: '<path d="M12 5a3 3 0 1 0-5.9.8A4 4 0 0 0 5 13.6 4 4 0 0 0 8.5 19.5c1.9 0 3.5-1.4 3.5-3.2V6.6A3 3 0 0 0 12 5Z"/><path d="M12 5a3 3 0 1 1 5.9.8A4 4 0 0 1 19 13.6a4 4 0 0 1-3.5 5.9c-1.9 0-3.5-1.4-3.5-3.2V6.6A3 3 0 0 1 12 5Z"/>',
    list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
    ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
    shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
    key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
    server: '<rect x="2" y="2" width="20" height="8" rx="2"/><rect x="2" y="14" width="20" height="8" rx="2"/><path d="M6 6h.01"/><path d="M6 18h.01"/>',
    trophy: '<path d="M6 9a6 6 0 0 0 12 0V3H6Z"/><path d="M6 5H4a2 2 0 0 0-2 2c0 2.2 1.8 4 4 4"/><path d="M18 5h2a2 2 0 0 1 2 2c0 2.2-1.8 4-4 4"/><path d="M12 15v3"/><path d="M8 21h8"/><path d="M10 18h4l.7 3H9.3Z"/>',
    bug: '<path d="m8 2 1.9 1.9"/><path d="M14.1 3.9 16 2"/><path d="M9 7.1V6a3 3 0 0 1 6 0v1.1"/><path d="M9 7H7a4 4 0 0 0-4 4v3a6 6 0 0 0 12 0v-3a4 4 0 0 0-4-4h-2Z"/><path d="M12 20v-9"/><path d="M6.5 13H2"/><path d="M22 13h-4.5"/><path d="M3.8 9.5 7 11"/><path d="M20.2 9.5 17 11"/><path d="M4.5 19.5 8 17"/><path d="M19.5 19.5 16 17"/>',
    wand: '<path d="m15 4 5 5L8.5 20.5a2.1 2.1 0 0 1-3-3Z"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M3 8h4"/><path d="M19 14v4"/><path d="M17 16h4"/>',
    pen: '<path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
    target: '<circle cx="12" cy="12" r="10"/><circle cx="12" cy="12" r="6"/><circle cx="12" cy="12" r="2"/>',
    swap: '<path d="m17 3 4 4-4 4"/><path d="M21 7H8"/><path d="m7 21-4-4 4-4"/><path d="M3 17h13"/>',
    map: '<path d="M14.1 5.6 9 3 3.7 5.3a1 1 0 0 0-.7.9v13.5a.5.5 0 0 0 .7.5L9 18l6 3 5.3-2.3a1 1 0 0 0 .7-.9V4.3a.5.5 0 0 0-.7-.5L15 6"/><path d="M9 3v15"/><path d="M15 6v15"/>',
    chevR: '<path d="m9 18 6-6-6-6"/>',
    file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
    clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
    send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
    code: '<path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/>',
    settings: '<circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.51 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9c.24.6.86 1 1.51 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1z"/>',
    sun: '<circle cx="12" cy="12" r="4"/><path d="M12 2v2"/><path d="M12 20v2"/><path d="m4.9 4.9 1.4 1.4"/><path d="m17.7 17.7 1.4 1.4"/><path d="M2 12h2"/><path d="M20 12h2"/><path d="m6.3 17.7-1.4 1.4"/><path d="m19.1 4.9-1.4 1.4"/>',
    moon: '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z"/>',
  };
  const ic = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${IC[name] || IC.info}</svg>`;

  /* ---------------- estado ---------------- */
  const S = {
    view: null,          // tela aberta no overlay principal
    state: null,         // GET /api/v08/state (cache)
    stateOk: false,
    activeTheme: null,   // tema aplicado agora
    proTab: "best",
    lastFocus: null,
    timers: [],
  };
  const session = () => { try { return localStorage.getItem("fc-session") || ""; } catch { return ""; } };
  const lsGet = (k) => { try { return localStorage.getItem(k); } catch { return null; } };
  const lsSet = (k, v) => { try { v == null ? localStorage.removeItem(k) : localStorage.setItem(k, v); } catch { /* sem storage */ } };

  /* ---------------- API (contrato v0.8; 404 = build sem a rota) ---------------- */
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

  async function refreshState() {
    const data = await api("/api/v08/state");
    S.state = data; S.stateOk = true;
    return data;
  }

  /* ---------------- utilidades de tela ---------------- */
  function toast(msg, isErr = false) {
    let box = document.querySelector(".v08-toasts");
    if (!box) { box = document.createElement("div"); box.className = "v08-toasts"; box.setAttribute("aria-live", "polite"); document.body.appendChild(box); }
    const el = document.createElement("div");
    el.className = "v08-toast" + (isErr ? " err" : "");
    el.innerHTML = `${ic(isErr ? "alert" : "check", "sm")}<span class="v08-grow"></span><button type="button" aria-label="Fechar aviso">${ic("x", "sm")}</button>`;
    el.querySelector("span").textContent = msg;
    const kill = () => el.remove();
    el.querySelector("button").onclick = kill;
    box.appendChild(el);
    setTimeout(kill, isErr ? 7000 : 4200);
  }
  const loadingHtml = (label = "Carregando…") => `<div class="v08-loading"><span class="spin">${ic("refresh")}</span><span>${esc(label)}</span></div>`;
  function errorHtml(e) {
    return `<div class="v08-error" role="alert"><b>${ic("alert", "sm")}<span>Não deu pra carregar</span></b>
      <p>${esc(errMsg(e))}</p><button type="button" class="v08-btn small" data-v08-retry>${ic("refresh", "sm")}<span>Tentar de novo</span></button></div>`;
  }
  function emptyHtml(iconName, title, text) {
    return `<div class="v08-empty">${ic(iconName)}<b>${esc(title)}</b><p>${esc(text)}</p></div>`;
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
  function base64ToBlob(b64, mime = "application/zip") {
    const clean = String(b64 || "").replace(/^data:[^,]*,/, "").replace(/\s/g, "");
    const bin = atob(clean);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    return new Blob([bytes], { type: mime });
  }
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
    if (on) { btn.dataset.v08Html = btn.innerHTML; btn.disabled = true; btn.innerHTML = `<span class="spin">${ic("refresh", "sm")}</span><span>${esc(label || "Aguarde…")}</span>`; }
    else { btn.disabled = false; if (btn.dataset.v08Html) btn.innerHTML = btn.dataset.v08Html; }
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
  function modal({ title, iconName = "info", sub = "", bodyHtml = "", actions = [{ id: "ok", label: "Fechar", primary: true }], onMount = null, wide = false }) {
    return new Promise((resolve) => {
      const back = document.createElement("div");
      back.className = "v08-modal-back";
      back.innerHTML = `<div class="v08-modal" role="dialog" aria-modal="true" aria-label="${esc(title)}" ${wide ? 'style="width:min(760px,100%)"' : ""}>
        <h3>${ic(iconName)}<span>${esc(title)}</span></h3>
        ${sub ? `<p class="v08-modal-sub">${esc(sub)}</p>` : ""}
        <div class="v08-modal-body">${bodyHtml}</div>
        <div class="v08-modal-foot"></div></div>`;
      const foot = back.querySelector(".v08-modal-foot");
      const prevFocus = document.activeElement;
      let done = false;
      const close = (val) => { if (done) return; done = true; back.remove(); document.removeEventListener("keydown", onKey, true); prevFocus?.focus?.(); resolve(val); };
      actions.forEach((a) => {
        const b = document.createElement("button");
        b.type = "button"; b.className = "v08-btn" + (a.primary ? " primary" : "") + (a.danger ? " danger" : "");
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

  /* ---------------- temas: aplicar / persistir ----------------
     v0.9.1: interface só branco, preto e tons de cinza. Só dois temas
     embutidos (Branco e Preto / Branco e Preto Claro); personalizado,
     importado e salvo local convertem qualquer cor pra cinza
     preservando a luminosidade. danger/success/warn são fixos do
     sistema por modo — status usa ícone/texto/padrão, nunca só cor. */
  const COLOR_KEYS = [
    ["bg", "Fundo", "--bg"], ["panel", "Painel", "--panel"], ["panel2", "Painel 2", "--panel2"],
    ["border", "Borda", "--border"], ["border2", "Borda forte", "--border2"],
    ["text", "Texto", "--text"], ["muted", "Texto suave", "--muted"], ["faint", "Texto fraco", "--faint"],
    ["accent", "Destaque", "--accent"], ["onAccent", "Texto no destaque", "--on-accent"],
    ["danger", "Perigo", "--danger"], ["success", "Sucesso", "--ok"], ["warn", "Aviso", "--warn"],
  ];
  const DEFAULT_DARK = { bg: "#0a0a0a", panel: "#141414", panel2: "#1c1c1c", border: "#262626", border2: "#3d3d3d",
    text: "#f5f5f5", muted: "#a8a8a8", faint: "#737373", accent: "#ffffff", onAccent: "#000000",
    danger: "#ffffff", success: "#d9d9d9", warn: "#a3a3a3" };
  const DEFAULT_LIGHT = { bg: "#f5f5f5", panel: "#ffffff", panel2: "#e8e8e8", border: "#d4d4d4", border2: "#a3a3a3",
    text: "#0a0a0a", muted: "#525252", faint: "#737373", accent: "#0a0a0a", onAccent: "#ffffff",
    danger: "#000000", success: "#262626", warn: "#595959" };
  const BUILTIN_THEMES = [
    { id: "branco-preto", name: "Branco e Preto", mode: "dark", colors: DEFAULT_DARK },
    { id: "branco-preto-claro", name: "Branco e Preto Claro", mode: "light", colors: DEFAULT_LIGHT },
  ];
  /* temas coloridos antigos -> monocromático equivalente pelo modo */
  const LEGACY_THEMES = {
    "freecode-escuro": "branco-preto", "oceano": "branco-preto", "floresta": "branco-preto",
    "por-do-sol": "branco-preto", "roxo-neon": "branco-preto",
    "freecode-claro": "branco-preto-claro", "areia": "branco-preto-claro", "ceu-claro": "branco-preto-claro",
  };
  const grayHex = (y) => "#" + [y, y, y].map((v) => Math.max(0, Math.min(255, Math.round(v))).toString(16).padStart(2, "0")).join("");
  const luma = (r, g, b) => 0.299 * r + 0.587 * g + 0.114 * b;
  /* qualquer cor (hex/rgb/hsl) -> tom de cinza de mesma luminosidade */
  function grayscaleColor(v) {
    if (typeof v !== "string") return null;
    const s = v.trim().toLowerCase();
    let m = s.match(/^#([0-9a-f]{3,8})$/);
    if (m) {
      const h = m[1];
      if (h.length === 3 || h.length === 4) {
        const [r, g, b] = [0, 1, 2].map((i) => parseInt(h[i] + h[i], 16));
        return grayHex(luma(r, g, b));
      }
      if (h.length === 6 || h.length === 8) {
        const [r, g, b] = [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16));
        return grayHex(luma(r, g, b));
      }
      return null;
    }
    m = s.match(/^(rgb|rgba|hsl|hsla)\(([^)]*)\)$/);
    if (!m) return null;
    const parts = m[2].split(/[\s,/]+/).filter(Boolean);
    if (parts.length < 3) return null;
    const num = (x) => parseFloat(String(x).replace(/%|deg/g, ""));
    if (m[1].startsWith("rgb")) {
      const rgb = parts.slice(0, 3).map((x, i) => String(x).endsWith("%") ? num(x) * 255 / 100 : num(x));
      if (rgb.some((x) => !isFinite(x))) return null;
      return grayHex(luma(rgb[0], rgb[1], rgb[2]));
    }
    let h = ((num(parts[0]) % 360) + 360) % 360 / 60;
    const sat = num(parts[1]) / 100, lig = num(parts[2]) / 100;
    if (![h, sat, lig].every(isFinite)) return null;
    const c = (1 - Math.abs(2 * lig - 1)) * sat;
    const x = c * (1 - Math.abs((h % 2) - 1));
    const mm = lig - c / 2;
    const seg = [[c, x, 0], [x, c, 0], [0, c, x], [0, x, c], [x, 0, c], [c, 0, x]][Math.min(5, Math.floor(h))];
    return grayHex(luma((seg[0] + mm) * 255, (seg[1] + mm) * 255, (seg[2] + mm) * 255));
  }
  const validColor = (v) => grayscaleColor(v) !== null;
  function normalizeTheme(t) {
    if (!t || typeof t !== "object") return null;
    const rawId = String(t.id || "");
    if (LEGACY_THEMES[rawId]) {
      const eq = BUILTIN_THEMES.find((b) => b.id === LEGACY_THEMES[rawId]);
      return { id: eq.id, name: eq.name, mode: eq.mode, colors: { ...eq.colors } };
    }
    const mode = t.mode === "light" ? "light" : "dark";
    const base = mode === "light" ? DEFAULT_LIGHT : DEFAULT_DARK;
    const colors = {};
    COLOR_KEYS.forEach(([key]) => {
      colors[key] = grayscaleColor(t.colors && t.colors[key]) || base[key];
    });
    /* status fixo do sistema: branco/preto/cinza por modo */
    colors.danger = base.danger; colors.success = base.success; colors.warn = base.warn;
    return { id: rawId, name: String(t.name || "Tema sem nome"), mode, colors };
  }
  function applyTheme(theme, opts = {}) {
    const t = normalizeTheme(theme);
    if (!t) return null;
    const root = document.documentElement;
    COLOR_KEYS.forEach(([key, , cssVar]) => root.style.setProperty(cssVar, t.colors[key]));
    root.classList.toggle("theme-light", t.mode === "light");
    root.classList.toggle("theme-dark", t.mode !== "light");
    root.dataset.theme = t.mode;
    root.style.colorScheme = t.mode;
    S.activeTheme = t;
    if (opts.persist !== false) {
      lsSet("fc-v08-theme", JSON.stringify(t));
      if (t.id) lsSet("fc-v08-theme-id", t.id);
    }
    document.querySelectorAll(".v08-theme-card").forEach((card) =>
      card.classList.toggle("active", !!t.id && card.dataset.themeId === t.id));
    return t;
  }
  function localTheme() {
    try { const raw = lsGet("fc-v08-theme"); return raw ? normalizeTheme(JSON.parse(raw)) : null; }
    catch { return null; }
  }
  function allThemesFromState() {
    const st = S.state || {};
    const list = [...(Array.isArray(st.themes) ? st.themes : []), ...(Array.isArray(st.customThemes) ? st.customThemes : [])];
    const seen = new Set(); const out = [];
    list.forEach((t) => { const n = normalizeTheme(t); if (n && !(n.id && seen.has(n.id))) { if (n.id) seen.add(n.id); out.push(n); } });
    return out;
  }
  async function chooseTheme(theme, btn) {
    const t = applyTheme(theme);
    if (!t) return;
    toast(`Tema "${t.name}" aplicado.`);
    if (t.id) {
      try { await api("/api/v08/theme", { id: t.id }); if (S.state) S.state.activeTheme = t.id; }
      catch (e) { toast("Tema aplicado aqui, mas não consegui salvar no servidor: " + errMsg(e), true); }
    }
    if (btn) busy(btn, false);
  }
  /* aplica o tema salvo local na hora (sem piscar; já migra o colorido
     antigo pra cinza e regrava) e confirma com o servidor */
  async function initTheme() {
    const local = localTheme();
    if (local) applyTheme(local);
    try {
      const st = await refreshState();
      const themes = allThemesFromState();
      const wanted = LEGACY_THEMES[st.activeTheme] || st.activeTheme;
      const active = themes.find((t) => t.id && t.id === wanted);
      if (active) applyTheme(active);
      else if (!local && themes.length) applyTheme(themes[0]);
    } catch { /* sem backend: fica o tema local migrado (ou o padrão) */ }
  }


  /* diff legível sem cor: sinal +/−, fundo claro (add) vs escuro
     listrado (del) — ver .v08-diff-* no v08.css */
  function paintDiff(pre, diff) {
    if (!pre) return;
    pre.classList.add("v08-diff");
    const lines = Array.isArray(diff)
      ? diff.map((l) => typeof l === "string" ? { kind: l.startsWith("+") ? "add" : l.startsWith("-") ? "del" : "ctx", text: l }
          : { kind: l.kind || "ctx", text: (l.kind === "add" ? "+ " : l.kind === "del" ? "− " : "  ") + (l.text ?? "") })
      : String(diff || "").split("\n").map((line) => ({
          kind: line.startsWith("+") && !line.startsWith("+++") ? "add"
            : line.startsWith("-") && !line.startsWith("---") ? "del" : "ctx",
          text: line.startsWith("-") && !line.startsWith("---") ? "−" + line.slice(1) : line,
        }));
    pre.innerHTML = lines.map((l) =>
      `<span class="v08-diff-${l.kind === "add" ? "add" : l.kind === "del" ? "del" : "ctx"}">${esc(l.text) || " "}</span>`).join("\n");
  }

  /* ---------------- overlay principal das telas ---------------- */
  const VIEWS = {
    store: { label: "Loja", icon: "store", sub: "Skills, assistentes e equipes prontos pra instalar com um clique — e pacotes pra exportar e compartilhar." },
    call: { label: "Call", icon: "phoneCall", sub: "Ligue pra IA e converse por voz: ela escuta, responde falando, guarda o que importa na memória e anota tarefas." },
    themes: { label: "Temas", icon: "palette", sub: "Branco, preto e tons de cinza: os dois temas embutidos, editor de tema seu (só cinza) e importar/exportar em JSON." },
    pro: { label: "Pro", icon: "pro", sub: "Best-of-N, gateway local pra outros apps, atualização do FreeCode e depurador." },
  };
  const RENDER = {}; // view -> async (body) => void
  function rootEl() {
    let r = $("v08-root");
    if (!r) { r = document.createElement("div"); r.id = "v08-root"; document.body.appendChild(r); }
    return r;
  }
  function open(view) {
    if (!VIEWS[view]) return;
    if (window.innerWidth <= 820) $("app")?.classList.add("sidebar-hidden");
    if (S.view === view && rootEl().querySelector(".v08-back")) { requestClose(); return; }
    if (call.active && view !== "call") { toast("Você está numa ligação. Encerre a call antes de abrir outra tela.", true); return; }
    S.view = view;
    S.lastFocus = document.activeElement;
    const meta = VIEWS[view];
    rootEl().innerHTML = `
      <div class="v08-back">
        <section class="v08-panel" role="dialog" aria-modal="true" aria-label="${esc(meta.label)}">
          <div class="v08-head">
            <div class="v08-head-main">
              <div class="v08-title">${ic(meta.icon)}<span>${esc(meta.label)}</span></div>
              <div class="v08-sub">${esc(meta.sub)}</div>
            </div>
            <button type="button" class="icon-btn" data-v08-close title="Fechar (Esc)" aria-label="Fechar">${ic("x")}</button>
          </div>
          <div class="v08-body"></div>
        </section>
      </div>`;
    const back = rootEl().querySelector(".v08-back");
    const body = rootEl().querySelector(".v08-body");
    back.querySelector("[data-v08-close]").onclick = requestClose;
    back.addEventListener("mousedown", (e) => { if (e.target === back) requestClose(); });
    back.addEventListener("keydown", (e) => trapFocus(back, e));
    document.querySelectorAll(".v08-nav").forEach((b) => b.classList.toggle("active", b.dataset.v08View === view));
    body.innerHTML = loadingHtml();
    Promise.resolve().then(() => RENDER[view](body)).catch((e) => { if (S.view === view) mountError(body, e, view); });
    setTimeout(() => back.querySelector("[data-v08-close]")?.focus(), 40);
  }
  function mountError(body, e, view) {
    body.innerHTML = errorHtml(e);
    body.querySelector("[data-v08-retry]")?.addEventListener("click", () => {
      body.innerHTML = loadingHtml();
      RENDER[view](body).catch((e2) => mountError(body, e2, view));
    });
  }
  function requestClose() {
    if (call.active) { endCall(); return; } // fechar durante a ligação encerra e mostra o resumo
    close();
  }
  function close() {
    S.timers.forEach(clearInterval); S.timers = [];
    S.view = null;
    rootEl().innerHTML = "";
    document.querySelectorAll(".v08-nav").forEach((b) => b.classList.remove("active"));
    S.lastFocus?.focus?.();
  }
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && S.view && !document.querySelector(".v08-modal-back")) requestClose();
  });

  function paintSidebar() {
    document.querySelectorAll(".v08-nav").forEach((btn) => {
      const meta = VIEWS[btn.dataset.v08View];
      if (!meta) return;
      btn.innerHTML = `${ic(meta.icon)}<span class="v08-nav-label">${esc(meta.label)}</span>` +
        (btn.dataset.v08View === "call" ? `<span class="v08-live-dot hidden" id="v08-call-live" title="Ligação em andamento"></span>` : "");
      btn.title = meta.label;
      btn.onclick = () => open(btn.dataset.v08View);
    });
  }
  function paintCallLive() {
    $("v08-call-live")?.classList.toggle("hidden", !call.active);
  }

  /* ---------------- TEMAS ---------------- */
  function themePreviewHtml(t) {
    const c = t.colors;
    return `<div class="v08-theme-preview" style="background:${esc(c.bg)};border-color:${esc(c.border2)}">
      <div class="tp-bar" style="background:${esc(c.text)}"></div>
      <div class="tp-line" style="background:${esc(c.muted)}"></div>
      <div class="tp-line short" style="background:${esc(c.faint)}"></div>
      <span class="tp-btn" style="background:${esc(c.accent)};color:${esc(c.onAccent)}">Botão</span>
    </div>
    <div class="v08-swatches">${COLOR_KEYS.map(([k, label]) =>
      `<span class="v08-swatch" title="${esc(label)}: ${esc(c[k])}" style="background:${esc(c[k])}"></span>`).join("")}</div>`;
  }
  const toHex = (v, fallback) => {
    if (/^#[0-9a-fA-F]{6}$/.test(v || "")) return v;
    if (/^#[0-9a-fA-F]{3}$/.test(v || "")) return "#" + v.slice(1).split("").map((ch) => ch + ch).join("");
    return fallback;
  };

  RENDER.themes = async (body) => {
    let backendErr = null;
    try { await refreshState(); } catch (e) { backendErr = e; }
    let themes = allThemesFromState();
    if (!themes.length) {
      themes = BUILTIN_THEMES.map((t) => normalizeTheme(t));
    }
    const activeId = LEGACY_THEMES[(S.state && S.state.activeTheme) || ""] || (S.state && S.state.activeTheme) || (S.activeTheme && S.activeTheme.id) || "";
    const draft = normalizeTheme(S.activeTheme) || themes[0];
    const beforeEdit = normalizeTheme(S.activeTheme);

    body.innerHTML = `
      ${backendErr ? `<div class="v08-note warn" style="margin-bottom:16px">${ic("alert")}<span><b>Servidor da v0.8 não respondeu.</b>
        ${esc(errMsg(backendErr))} Você ainda pode aplicar temas aqui — a escolha fica salva neste aparelho.</span></div>` : ""}
      <div class="v08-grid" data-role="grid"></div>
      <div class="v08-section">
        <h3 class="v08-section-title">${ic("palette", "sm")}<span>Criar tema seu</span></h3>
        <p class="v08-hint" style="margin:0 0 12px"><b>Só tons de cinza:</b> o FreeCode é branco e preto — qualquer cor que você escolher no seletor vira o tom de cinza de mesma luminosidade na hora. Mexa e veja o app inteiro mudar ao vivo; se não gostar, desfaça a prévia antes de salvar. A única exceção é o prédio da Empresa 3D e o entorno dele, que têm cores próprias.</p>
        <div class="v08-form-grid">
          <div><label class="v08-label" for="v08-theme-name">Nome do tema</label>
            <input class="v08-input" id="v08-theme-name" type="text" placeholder="Ex.: meu tema cinza" autocomplete="off"></div>
          <div><label class="v08-label" for="v08-theme-mode">Modo</label>
            <select class="v08-select" id="v08-theme-mode">
              <option value="dark">Escuro</option><option value="light">Claro</option>
            </select></div>
        </div>
        <label class="v08-label">Tons de cinza</label>
        <div class="v08-color-grid" data-role="colors"></div>
        <div class="v08-row" style="margin-top:16px">
          <button type="button" class="v08-btn primary" data-act="save-custom">${ic("check", "sm")}<span>Salvar tema</span></button>
          <button type="button" class="v08-btn" data-act="undo-preview">${ic("refresh", "sm")}<span>Desfazer prévia</span></button>
          <span class="v08-hint" data-role="custom-status" style="margin:0"></span>
        </div>
      </div>
      <div class="v08-section">
        <h3 class="v08-section-title">${ic("swap", "sm")}<span>Importar tema</span></h3>
        <p class="v08-hint" style="margin:0 0 12px">Cole o JSON de um tema ou escolha o arquivo .json que alguém te mandou. Tema colorido é convertido pra tons de cinza ao importar.</p>
        <textarea class="v08-textarea" data-role="import-text" rows="4" placeholder='{"name":"Meu tema","mode":"dark","colors":{"bg":"#0a0a0a", "...":"..."}}'></textarea>
        <div class="v08-row" style="margin-top:12px">
          <button type="button" class="v08-btn" data-act="import-text">${ic("upload", "sm")}<span>Importar do texto</span></button>
          <label class="v08-btn" style="cursor:pointer">${ic("file", "sm")}<span>Importar de arquivo</span>
            <input type="file" accept=".json,application/json" data-role="import-file" class="hidden"></label>
        </div>
      </div>`;

    const grid = body.querySelector('[data-role="grid"]');
    const paintGrid = () => {
      grid.innerHTML = "";
      themes.forEach((t) => {
        const card = document.createElement("div");
        card.className = "v08-card v08-theme-card" + (t.id && t.id === activeId ? " active" : "");
        card.dataset.themeId = t.id || "";
        card.innerHTML = `
          <div class="v08-row" style="flex-wrap:nowrap">
            <b class="v08-grow" style="min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap"></b>
            <span class="v08-chip">${ic(t.mode === "light" ? "sun" : "moon", "sm")}<span>${t.mode === "light" ? "Claro" : "Escuro"}</span></span>
            ${t.id && t.id === activeId ? `<span class="v08-chip ok">${ic("check", "sm")}<span>Em uso</span></span>` : ""}
          </div>
          ${themePreviewHtml(t)}
          <div class="v08-row">
            <button type="button" class="v08-btn small primary" data-act="apply">${ic("check", "sm")}<span>Usar este</span></button>
            <button type="button" class="v08-btn small" data-act="export">${ic("download", "sm")}<span>Exportar</span></button>
          </div>`;
        card.querySelector("b").textContent = t.name;
        card.querySelector('[data-act="apply"]').onclick = async (e) => {
          busy(e.currentTarget, true, "Aplicando…");
          await chooseTheme(t, e.currentTarget);
          RENDER.themes(body).catch((err) => mountError(body, err, "themes"));
        };
        card.querySelector('[data-act="export"]').onclick = async (e) => {
          const btn = e.currentTarget; busy(btn, true, "Exportando…");
          try {
            let theme = t;
            if (t.id && !backendErr) {
              const r = await api("/api/v08/theme/export?id=" + encodeURIComponent(t.id));
              if (r && r.theme) theme = normalizeTheme(r.theme) || t;
            }
            downloadBlob(JSON.stringify({ theme }, null, 2),
              "tema-" + norm(theme.name).replace(/[^a-z0-9]+/g, "-").replace(/^-|-$/g, "") + ".json",
              "application/json;charset=utf-8");
            toast("Tema exportado em JSON.");
          } catch (err) { toast(errMsg(err), true); }
          busy(btn, false);
        };
        grid.appendChild(card);
      });
    };
    paintGrid();

    /* editor de tema personalizado com prévia ao vivo */
    const modeSel = body.querySelector("#v08-theme-mode");
    modeSel.value = draft.mode;
    const colorsBox = body.querySelector('[data-role="colors"]');
    const currentDraft = () => {
      const colors = {};
      colorsBox.querySelectorAll("input[type=color]").forEach((inp) => { colors[inp.dataset.key] = inp.value; });
      return normalizeTheme({ name: body.querySelector("#v08-theme-name").value.trim() || "Meu tema",
        mode: modeSel.value, colors });
    };
    const paintColorFields = (base) => {
      colorsBox.innerHTML = "";
      COLOR_KEYS.filter(([key]) => !["danger", "success", "warn"].includes(key)).forEach(([key, label]) => {
        const hex = toHex(base.colors[key], base.mode === "light" ? DEFAULT_LIGHT[key] : DEFAULT_DARK[key]);
        const field = document.createElement("label");
        field.className = "v08-color-field";
        field.innerHTML = `<input type="color" data-key="${key}" value="${hex}"><span>${esc(label)}</span><code>${esc(hex)}</code>`;
        const inp = field.querySelector("input");
        inp.addEventListener("input", () => {
          inp.value = grayscaleColor(inp.value) || inp.value; // força cinza ao escolher
          field.querySelector("code").textContent = inp.value;
          applyTheme(currentDraft(), { persist: false }); // prévia ao vivo no app inteiro
        });
        colorsBox.appendChild(field);
      });
    };
    paintColorFields(draft);
    modeSel.onchange = () => {
      const base = normalizeTheme({ mode: modeSel.value, colors: modeSel.value === "light" ? DEFAULT_LIGHT : DEFAULT_DARK });
      paintColorFields(base);
      applyTheme(currentDraft(), { persist: false });
    };
    body.querySelector('[data-act="undo-preview"]').onclick = () => {
      if (beforeEdit) { applyTheme(beforeEdit); toast("Prévia desfeita. Voltou o tema de antes."); }
      else toast("Nenhum tema anterior pra voltar.", true);
    };
    body.querySelector('[data-act="save-custom"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const name = body.querySelector("#v08-theme-name").value.trim();
      const status = body.querySelector('[data-role="custom-status"]');
      if (!name) { status.textContent = "Dê um nome pro tema antes de salvar."; body.querySelector("#v08-theme-name").focus(); return; }
      const theme = currentDraft();
      busy(btn, true, "Salvando…");
      try {
        const saved = await api("/api/v08/theme/custom", { name: theme.name, mode: theme.mode, colors: theme.colors });
        const savedTheme = normalizeTheme(saved && (saved.theme || saved)) || theme;
        applyTheme(savedTheme);
        if (savedTheme.id) { try { await api("/api/v08/theme", { id: savedTheme.id }); } catch { /* já aplicado local */ } }
        toast(`Tema "${savedTheme.name}" salvo e aplicado.`);
        RENDER.themes(body).catch((err) => mountError(body, err, "themes"));
      } catch (err) {
        applyTheme(theme); // fica salvo neste aparelho mesmo sem backend
        status.textContent = "Salvo neste aparelho. Servidor: " + errMsg(err);
        toast("Tema aplicado e salvo neste aparelho (servidor não confirmou).", true);
      }
      busy(btn, false);
    };

    /* importar */
    const doImport = async (raw) => {
      let parsed;
      try { parsed = JSON.parse(raw); } catch { toast("Isso não é um JSON válido de tema.", true); return; }
      const theme = normalizeTheme(parsed && (parsed.theme || parsed));
      if (!theme) { toast("Não achei um tema nesse JSON.", true); return; }
      try {
        const r = await api("/api/v08/theme/import", { theme });
        const imported = normalizeTheme(r && (r.theme || r)) || theme;
        await chooseTheme(imported);
        RENDER.themes(body).catch((err) => mountError(body, err, "themes"));
      } catch (err) {
        applyTheme(theme);
        toast("Tema importado e aplicado neste aparelho. Servidor: " + errMsg(err), true);
      }
    };
    body.querySelector('[data-act="import-text"]').onclick = () => {
      const raw = body.querySelector('[data-role="import-text"]').value.trim();
      if (!raw) { toast("Cole o JSON do tema primeiro.", true); return; }
      doImport(raw);
    };
    body.querySelector('[data-role="import-file"]').onchange = async (e) => {
      const file = e.target.files && e.target.files[0];
      if (!file) return;
      try { doImport(await file.text()); } catch { toast("Não consegui ler esse arquivo.", true); }
      e.target.value = "";
    };
  };

  /* ---------------- LOJA ---------------- */
  const KIND_LABEL = { skill: "Skill", assistant: "Assistente", team: "Equipe" };
  const KIND_ICON = { skill: "spark", assistant: "bot", team: "users" };
  RENDER.store = async (body) => {
    let stateErr = null;
    try { await refreshState(); } catch (e) { stateErr = e; }
    const catalogURL = (S.state && S.state.store && S.state.store.catalogURL) || "";
    body.innerHTML = `
      <div class="v08-note" style="margin-bottom:16px">${ic("info")}<span>
        <b>Como a loja funciona, sem enrolação:</b> o catálogo que vem embutido no FreeCode funciona offline.
        Não existe um servidor central da loja — pacotes novos vêm de uma URL de catálogo que você colar aqui,
        de arquivos .zip que alguém te mandar, ou da comunidade no Discord. Nada é instalado sem você clicar.</span></div>
      <div class="v08-row">
        <div class="v08-search">${ic("search")}<input class="v08-input" data-role="q" type="text" placeholder="Buscar skill, assistente ou equipe…" autocomplete="off"></div>
        <select class="v08-select" data-role="kind" style="width:auto;flex:none" aria-label="Tipo">
          <option value="">Tudo</option><option value="skill">Skills</option>
          <option value="assistant">Assistentes</option><option value="team">Equipes</option>
        </select>
        <select class="v08-select" data-role="category" style="width:auto;flex:none" aria-label="Categoria">
          <option value="">Todas as categorias</option>
        </select>
      </div>
      <div data-role="results" style="margin-top:16px">${loadingHtml("Abrindo a loja…")}</div>
      <div class="v08-section">
        <h3 class="v08-section-title">${ic("layers", "sm")}<span>Catálogo e pacotes</span></h3>
        <label class="v08-label" for="v08-catalog-url">URL do catálogo (opcional)</label>
        <div class="v08-row">
          <input class="v08-input v08-grow" id="v08-catalog-url" type="text" placeholder="https://…/catalogo.json" autocomplete="off">
          <button type="button" class="v08-btn" data-act="save-catalog">${ic("check", "sm")}<span>Salvar URL</span></button>
          <button type="button" class="v08-btn" data-act="refresh-catalog">${ic("refresh", "sm")}<span>Atualizar catálogo</span></button>
          <label class="v08-btn" style="cursor:pointer">${ic("upload", "sm")}<span>Importar pacote .zip</span>
            <input type="file" accept=".zip,application/zip" data-role="import-file" class="hidden"></label>
        </div>
        <p class="v08-hint">Importar pacote instala o que veio no .zip (skill, assistente ou equipe). Só importe pacote de quem você confia.</p>
      </div>`;
    body.querySelector("#v08-catalog-url").value = catalogURL;
    if (stateErr) toast(errMsg(stateErr), true);

    const results = body.querySelector('[data-role="results"]');
    const qInput = body.querySelector('[data-role="q"]');
    const kindSel = body.querySelector('[data-role="kind"]');
    const catSel = body.querySelector('[data-role="category"]');
    let categoriesLoaded = false;

    const starsHtml = (item) => {
      const rating = Math.round(Number(item.rating) || 0);
      return `<span class="v08-stars" role="group" aria-label="Avaliar ${esc(item.name)}">${[1, 2, 3, 4, 5].map((n) =>
        `<button type="button" class="v08-star${n <= rating ? " on" : ""}" data-star="${n}" title="Avaliar com ${n} estrela${n > 1 ? "s" : ""}" aria-label="${n} estrela${n > 1 ? "s" : ""}">${ic("star")}</button>`).join("")}</span>`;
    };

    const load = async () => {
      results.innerHTML = loadingHtml("Buscando na loja…");
      const params = new URLSearchParams();
      if (qInput.value.trim()) params.set("q", qInput.value.trim());
      if (kindSel.value) params.set("kind", kindSel.value);
      if (catSel.value) params.set("category", catSel.value);
      let data;
      try { data = await api("/api/v08/store" + (params.toString() ? "?" + params.toString() : "")); }
      catch (e) {
        results.innerHTML = errorHtml(e);
        results.querySelector("[data-v08-retry]")?.addEventListener("click", load);
        return;
      }
      if (!categoriesLoaded && Array.isArray(data.categories)) {
        categoriesLoaded = true;
        data.categories.forEach((cat) => {
          const opt = document.createElement("option");
          opt.value = String(cat); opt.textContent = String(cat);
          catSel.appendChild(opt);
        });
      }
      const items = Array.isArray(data.items) ? data.items : [];
      results.innerHTML = (data.note ? `<div class="v08-note" style="margin-bottom:14px">${ic("info")}<span>${esc(data.note)}</span></div>` : "") +
        (items.length ? `<div class="v08-grid" data-role="grid"></div>`
          : emptyHtml("store", "Nada por aqui", "Nenhum item bate com essa busca/filtro. Limpe a busca ou atualize o catálogo."));
      const grid = results.querySelector('[data-role="grid"]');
      if (!grid) return;
      items.forEach((item) => {
        const kind = KIND_LABEL[item.kind] ? item.kind : "skill";
        const card = document.createElement("div");
        card.className = "v08-card v08-store-card";
        card.innerHTML = `
          <div class="v08-store-head">
            <span class="v08-store-ic">${ic(KIND_ICON[kind])}</span>
            <div class="v08-grow" style="min-width:0">
              <b></b>
              <span class="v08-store-meta">${esc(KIND_LABEL[kind])}${item.category ? " · " + esc(item.category) : ""}${item.author ? " · por " + esc(item.author) : ""}${item.version ? " · v" + esc(item.version) : ""}</span>
            </div>
            <button type="button" class="v08-fav${item.favorite ? " on" : ""}" data-act="fav" title="${item.favorite ? "Tirar dos favoritos" : "Favoritar"}" aria-label="Favoritar">${ic("heart")}</button>
          </div>
          <p></p>
          <div class="v08-store-foot">
            ${starsHtml(item)}
            <span class="v08-grow"></span>
            <button type="button" class="v08-btn small" data-act="export">${ic("download", "sm")}<span>Exportar</span></button>
            ${item.installed
              ? `<span class="v08-chip ok">${ic("check", "sm")}<span>Instalado</span></span>`
              : `<button type="button" class="v08-btn small primary" data-act="install">${ic("download", "sm")}<span>Instalar</span></button>`}
          </div>`;
        card.querySelector("b").textContent = item.name || item.id;
        card.querySelector("p").textContent = item.desc || "Sem descrição.";
        card.querySelector('[data-act="fav"]').onclick = async (e) => {
          const btn = e.currentTarget;
          const next = !item.favorite;
          try {
            await api("/api/v08/store/favorite", { kind: item.kind, id: item.id, favorite: next });
            item.favorite = next;
            btn.classList.toggle("on", next);
            btn.title = next ? "Tirar dos favoritos" : "Favoritar";
          } catch (err) { toast(errMsg(err), true); }
        };
        card.querySelectorAll("[data-star]").forEach((starBtn) => {
          starBtn.onclick = async () => {
            const stars = Number(starBtn.dataset.star);
            try {
              await api("/api/v08/store/rate", { kind: item.kind, id: item.id, stars });
              item.rating = stars;
              card.querySelectorAll("[data-star]").forEach((b) =>
                b.classList.toggle("on", Number(b.dataset.star) <= stars));
              toast(`Você avaliou "${item.name}" com ${stars} estrela${stars > 1 ? "s" : ""}.`);
            } catch (err) { toast(errMsg(err), true); }
          };
        });
        const installBtn = card.querySelector('[data-act="install"]');
        if (installBtn) installBtn.onclick = async () => {
          busy(installBtn, true, "Instalando…");
          try {
            await api("/api/v08/store/install", { kind: item.kind, id: item.id });
            toast(`"${item.name}" instalado.`);
            load();
          } catch (err) { toast(errMsg(err), true); busy(installBtn, false); }
        };
        card.querySelector('[data-act="export"]').onclick = async (e) => {
          const btn = e.currentTarget; busy(btn, true, "Exportando…");
          try {
            const r = await api("/api/v08/store/export", { kind: item.kind, id: item.id });
            if (!r || !r.base64) throw new Error("O servidor não devolveu o pacote.");
            downloadBlob(base64ToBlob(r.base64), r.filename || `${item.kind}-${item.id}.zip`, "application/zip");
            toast("Pacote exportado. É só mandar o .zip pra quem quiser.");
          } catch (err) { toast(errMsg(err), true); }
          busy(btn, false);
        };
        grid.appendChild(card);
      });
    };

    let searchTimer = null;
    qInput.addEventListener("input", () => { clearTimeout(searchTimer); searchTimer = setTimeout(load, 400); });
    kindSel.onchange = load;
    catSel.onchange = load;

    body.querySelector('[data-act="save-catalog"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Salvando…");
      try {
        await api("/api/v08/store/catalog", { url: body.querySelector("#v08-catalog-url").value.trim() });
        toast("URL do catálogo salva. Aperte Atualizar catálogo pra buscar os itens.");
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    body.querySelector('[data-act="refresh-catalog"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Atualizando…");
      try {
        await api("/api/v08/store/refresh", {});
        categoriesLoaded = false;
        catSel.innerHTML = '<option value="">Todas as categorias</option>';
        toast("Catálogo atualizado.");
        load();
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    body.querySelector('[data-role="import-file"]').onchange = async (e) => {
      const file = e.target.files && e.target.files[0];
      e.target.value = "";
      if (!file) return;
      const ok = await confirmModal("Importar pacote?", `Instalar o conteúdo de "${file.name}"? Só continue se você confia em quem te mandou esse pacote.`, "Importar e instalar");
      if (!ok) return;
      try {
        const base64 = await fileToBase64(file);
        await api("/api/v08/store/import", { filename: file.name, base64 });
        toast("Pacote importado e instalado.");
        load();
      } catch (err) { toast(errMsg(err), true); }
    };

    load();
  };

  /* ---------------- PRO (Best-of-N + Gateway + Atualização + Depurador) ---------------- */
  RENDER.pro = async (body) => {
    body.innerHTML = `
      <div class="v08-tabs" role="tablist">
        <button type="button" class="v08-tab" data-tab="best">${ic("trophy", "sm")}<span>Best-of-N</span></button>
        <button type="button" class="v08-tab" data-tab="gateway">${ic("server", "sm")}<span>Gateway</span></button>
        <button type="button" class="v08-tab" data-tab="update">${ic("download", "sm")}<span>Atualização</span></button>
        <button type="button" class="v08-tab" data-tab="debug">${ic("bug", "sm")}<span>Depurador</span></button>
      </div>
      <div data-role="tab-body"></div>`;
    const tabBody = body.querySelector('[data-role="tab-body"]');
    const paint = () => {
      body.querySelectorAll("[data-tab]").forEach((b) => b.classList.toggle("active", b.dataset.tab === S.proTab));
      tabBody.innerHTML = loadingHtml();
      const renderers = { best: renderBest, gateway: renderGateway, update: renderUpdate, debug: renderDebug };
      Promise.resolve().then(() => renderers[S.proTab](tabBody))
        .catch((e) => {
          tabBody.innerHTML = errorHtml(e);
          tabBody.querySelector("[data-v08-retry]")?.addEventListener("click", paint);
        });
    };
    body.querySelectorAll("[data-tab]").forEach((b) => { b.onclick = () => { S.proTab = b.dataset.tab; paint(); }; });
    paint();
  };

  async function renderBest(el) {
    el.innerHTML = `
      <div class="v08-note warn" style="margin-bottom:16px">${ic("alert")}<span>
        <b>Custa mais que o normal:</b> o Best-of-N roda a mesma tarefa em vários modelos ao mesmo tempo e compara.
        Isso gasta o limite dos modelos grátis bem mais rápido (e, se você usa chave paga, gasta crédito de cada um).
        Nada é aplicado no projeto sem você confirmar o vencedor.</span></div>
      <label class="v08-label" for="v08-best-task">Tarefa pra competir</label>
      <textarea class="v08-textarea" id="v08-best-task" rows="4" placeholder="Ex.: refatora a função de login pra ficar mais simples e segura"></textarea>
      <div class="v08-form-grid">
        <div><label class="v08-label" for="v08-best-n">Quantos modelos (N)</label>
          <select class="v08-select" id="v08-best-n">
            <option value="2">2 modelos</option><option value="3" selected>3 modelos</option>
            <option value="4">4 modelos</option><option value="5">5 modelos</option>
          </select></div>
        <div style="display:flex;align-items:flex-end;padding-bottom:2px">
          <button type="button" class="v08-btn primary" data-act="run" style="width:100%">${ic("trophy", "sm")}<span>Rodar competição</span></button>
        </div>
      </div>
      <div data-role="results" style="margin-top:18px"></div>`;
    const results = el.querySelector('[data-role="results"]');
    el.querySelector('[data-act="run"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const task = el.querySelector("#v08-best-task").value.trim();
      const n = Number(el.querySelector("#v08-best-n").value) || 3;
      if (!task) { toast("Escreva a tarefa primeiro.", true); el.querySelector("#v08-best-task").focus(); return; }
      const ok = await confirmModal("Rodar o Best-of-N?",
        `${n} modelos vão fazer essa tarefa ao mesmo tempo. Isso consome o limite grátis ${n} vezes mais rápido. Continuar?`,
        "Rodar mesmo assim");
      if (!ok) return;
      busy(btn, true, "Competindo…");
      results.innerHTML = loadingHtml(`Rodando a tarefa em ${n} modelos… pode demorar um pouco.`);
      try {
        const data = await api("/api/v08/best/run", { task, n });
        const list = (Array.isArray(data.results) ? data.results : []).slice()
          .sort((a, b) => (Number(b.score) || 0) - (Number(a.score) || 0));
        if (!list.length) {
          results.innerHTML = emptyHtml("trophy", "Nenhum resultado", "Nenhum modelo devolveu resposta. Confira os modelos configurados e tente de novo.");
          return;
        }
        results.innerHTML = `
          ${data.winnerReason ? `<div class="v08-note" style="margin-bottom:14px">${ic("trophy")}<span><b>Por que o vencedor ganhou:</b> ${esc(data.winnerReason)}</span></div>` : ""}
          <div class="v08-grid" data-role="grid" style="grid-template-columns:1fr"></div>`;
        const grid = results.querySelector('[data-role="grid"]');
        list.forEach((r, pos) => {
          const isWinner = data.winner != null && Number(r.index) === Number(data.winner);
          const card = document.createElement("div");
          card.className = "v08-card v08-best-card" + (isWinner ? " winner" : "");
          card.innerHTML = `
            <div class="v08-row">
              <span class="v08-score">${esc(r.score ?? "—")}</span>
              <div class="v08-grow" style="min-width:0">
                <b style="display:block;word-break:break-word"></b>
                <span class="v08-hint" style="margin:0">${pos + 1}º lugar${isWinner ? " · vencedor" : ""}</span>
              </div>
              ${isWinner ? `<span class="v08-chip ok">${ic("trophy", "sm")}<span>Vencedor</span></span>` : ""}
            </div>
            ${r.error ? `<div class="v08-note danger">${ic("alert")}<span>${esc(r.error)}</span></div>` : ""}
            ${r.summary ? `<p style="margin:0;color:var(--muted);font-size:13.5px;line-height:1.6;word-break:break-word">${esc(r.summary)}</p>` : ""}
            ${r.diff ? `<details><summary style="cursor:pointer;color:var(--muted);font-size:13px">Ver o diff proposto</summary><pre class="v08-pre"></pre></details>` : ""}
            <div class="v08-row">
              <button type="button" class="v08-btn small ${isWinner ? "primary" : ""}" data-act="apply" ${r.error ? "disabled" : ""}>
                ${ic("check", "sm")}<span>${isWinner ? "Aplicar vencedor" : "Aplicar este"}</span></button>
            </div>`;
          card.querySelector("b").textContent = r.model || ("Modelo " + (Number(r.index) + 1));
          if (r.diff) paintDiff(card.querySelector("pre"), r.diff);
          card.querySelector('[data-act="apply"]').onclick = async (ev) => {
            const applyBtn = ev.currentTarget;
            const confirmed = await confirmModal("Aplicar esta versão?",
              `As mudanças de "${r.model || "este modelo"}" vão ser aplicadas no projeto. Confira o diff antes — dá pra desfazer pelo checkpoint, mas melhor ter certeza.`,
              "Aplicar no projeto");
            if (!confirmed) return;
            busy(applyBtn, true, "Aplicando…");
            try {
              await api("/api/v08/best/apply", { id: data.id, index: r.index, confirm: true });
              toast("Versão aplicada no projeto.");
            } catch (err) { toast(errMsg(err), true); }
            busy(applyBtn, false);
          };
          grid.appendChild(card);
        });
      } catch (err) {
        results.innerHTML = errorHtml(err);
        results.querySelector("[data-v08-retry]")?.addEventListener("click", () => btn.click());
      }
      busy(btn, false);
    };
  }

  async function renderGateway(el) {
    await refreshState();
    const gw = (S.state && S.state.gateway) || {};
    el.innerHTML = `
      <div class="v08-note" style="margin-bottom:16px">${ic("server")}<span>
        O gateway deixa outros programas deste computador usarem os modelos do FreeCode por uma API local
        (endereço abaixo, com token). Desligado, ninguém de fora fala com ele.</span></div>
      <div class="v08-card">
        <div class="v08-switch-row">
          <div><b>Gateway ligado</b><p>${gw.enabled ? "Aceitando pedidos locais com token." : "Desligado. Ligue só quando for usar."}</p></div>
          <button type="button" class="v08-switch" data-role="enabled" role="switch" aria-checked="${!!gw.enabled}" aria-label="Gateway ligado"></button>
        </div>
        <label class="v08-label">Endereço local</label>
        <div class="v08-row">
          <code class="v08-grow" style="font-family:ui-monospace,Consolas,monospace;font-size:13.5px;word-break:break-all" data-role="url">${esc(gw.url || (gw.port ? "http://127.0.0.1:" + gw.port : "—"))}</code>
          <button type="button" class="v08-btn small" data-act="copy-url">${ic("copy", "sm")}<span>Copiar</span></button>
        </div>
        <div class="v08-form-grid">
          <div><label class="v08-label" for="v08-gw-limit">Limite de pedidos por minuto</label>
            <input class="v08-input" id="v08-gw-limit" type="number" min="1" max="10000" value="${esc(gw.limitPerMin ?? 60)}"></div>
          <div><label class="v08-label">Token</label>
            <p class="v08-hint" style="margin:0">${gw.hasToken ? "Já existe um token gerado (ele não aparece de novo por segurança)." : "Nenhum token ainda. Gere um pra usar o gateway."}</p></div>
        </div>
        <label class="v08-check" style="margin-top:10px"><input type="checkbox" data-role="lan" ${gw.exposeLan ? "checked" : ""}>
          <span>Expor na rede local (outros aparelhos do Wi-Fi)</span></label>
        <div class="v08-note danger" style="margin-top:8px">${ic("alert")}<span>
          <b>Cuidado de verdade:</b> expor na rede deixa qualquer aparelho do seu Wi-Fi tentar usar seus modelos —
          e quem tiver o token usa sua cota/chaves. Nunca exponha na internet. Se não sabe se precisa, deixe desligado.</span></div>
        <div class="v08-row" style="margin-top:16px">
          <button type="button" class="v08-btn primary" data-act="save">${ic("check", "sm")}<span>Salvar gateway</span></button>
          <button type="button" class="v08-btn" data-act="regen">${ic("key", "sm")}<span>${gw.hasToken ? "Gerar token novo" : "Gerar token"}</span></button>
        </div>
      </div>
      <div class="v08-section">
        <h3 class="v08-section-title">${ic("list", "sm")}<span>Últimos pedidos</span></h3>
        <div data-role="logs" style="margin-top:10px"></div>
      </div>`;
    const logsBox = el.querySelector('[data-role="logs"]');
    const logs = Array.isArray(gw.logs) ? gw.logs : [];
    logsBox.innerHTML = logs.length
      ? `<div class="v08-table-wrap"><table class="v08-table"><thead><tr><th>Hora</th><th>Modelo</th><th>Status</th></tr></thead>
         <tbody>${logs.slice(-50).reverse().map((l) =>
           `<tr><td>${esc(fmtWhen(l.time) || l.time || "")}</td><td>${esc(l.model || "")}</td><td>${esc(l.status ?? "")}</td></tr>`).join("")}</tbody></table></div>`
      : emptyHtml("list", "Nenhum pedido ainda", "Quando outro programa usar o gateway, os pedidos aparecem aqui.");

    const enabledSwitch = el.querySelector('[data-role="enabled"]');
    enabledSwitch.onclick = () => enabledSwitch.setAttribute("aria-checked",
      enabledSwitch.getAttribute("aria-checked") !== "true" ? "true" : "false");
    el.querySelector('[data-act="copy-url"]').onclick = () =>
      copyText(el.querySelector('[data-role="url"]').textContent.trim(), "Endereço copiado.");

    const sendGateway = async (regenToken, btn) => {
      const payload = {
        enabled: enabledSwitch.getAttribute("aria-checked") === "true",
        exposeLan: el.querySelector('[data-role="lan"]').checked,
        limitPerMin: Math.max(1, Number(el.querySelector("#v08-gw-limit").value) || 60),
        regenToken: !!regenToken,
      };
      if (payload.exposeLan && payload.enabled) {
        const ok = await confirmModal("Expor o gateway na rede local?",
          "Outros aparelhos do seu Wi-Fi vão conseguir alcançar o gateway. Quem tiver o token usa seus modelos e sua cota. Tem certeza?",
          "Expor mesmo assim", true);
        if (!ok) return;
      }
      busy(btn, true, "Salvando…");
      try {
        const r = await api("/api/v08/gateway", payload);
        if (r && r.gateway && S.state) S.state.gateway = r.gateway;
        if (r && r.token) {
          await modal({
            title: "Seu token do gateway", iconName: "key",
            sub: "Guarde agora: ele aparece só desta vez e não dá pra ver de novo depois. Se perder, gere outro (o antigo para de valer).",
            bodyHtml: `<div class="v08-token-box"></div>
              <div class="v08-row" style="margin-top:14px;justify-content:center">
                <button type="button" class="v08-btn" data-act="copy-token">${ic("copy", "sm")}<span>Copiar token</span></button></div>`,
            actions: [{ id: "ok", label: "Guardei, fechar", primary: true }],
            onMount: (back) => {
              back.querySelector(".v08-token-box").textContent = r.token;
              back.querySelector('[data-act="copy-token"]').onclick = () => copyText(r.token, "Token copiado.");
            },
          });
        } else {
          toast(payload.enabled ? "Gateway ligado e salvo." : "Gateway salvo (desligado).");
        }
        renderGateway(el).catch((e) => { el.innerHTML = errorHtml(e); });
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    el.querySelector('[data-act="save"]').onclick = (e) => sendGateway(false, e.currentTarget);
    el.querySelector('[data-act="regen"]').onclick = async (e) => {
      if (gw.hasToken) {
        const ok = await confirmModal("Gerar token novo?",
          "O token atual para de funcionar na hora. Programas usando o antigo vão precisar do novo.", "Gerar token novo", true);
        if (!ok) return;
      }
      sendGateway(true, e.currentTarget);
    };
  }

  async function renderUpdate(el) {
    await refreshState();
    const up = (S.state && S.state.update) || {};
    const savedUrl = lsGet("fc-v08-update-url") || up.url || "";
    const progress = Math.max(0, Math.min(100, Number(up.progress) || 0));
    el.innerHTML = `
      <div class="v08-card">
        <div class="v08-row">
          <div class="v08-grow" style="min-width:0">
            <b style="font-size:15px">FreeCode ${esc(up.current || S.state.version || "")}</b>
            <span class="v08-hint" style="display:block;margin-top:2px">
              ${up.latest ? "Versão mais nova encontrada: " + esc(up.latest) : "Nenhuma versão mais nova confirmada ainda."}
              ${up.state ? " · Estado: " + esc(up.state) : ""}</span>
          </div>
          ${up.latest && up.latest !== up.current ? `<span class="v08-chip warn">${ic("download", "sm")}<span>Atualização disponível</span></span>` : ""}
        </div>
        ${up.message ? `<p class="v08-hint" style="margin-top:10px">${esc(up.message)}</p>` : ""}
        ${progress > 0 && progress < 100 ? `<div class="v08-bar" style="margin-top:14px"><div style="width:${progress}%"></div></div>
          <p class="v08-hint">${progress}%</p>` : ""}
        <label class="v08-label" for="v08-update-url">Fonte de atualização (endereço do JSON de releases)</label>
        <input class="v08-input" id="v08-update-url" type="text" placeholder="https://…/releases.json" autocomplete="off">
        <div class="v08-form-grid">
          <div><label class="v08-label" for="v08-update-channel">Canal</label>
            <select class="v08-select" id="v08-update-channel">
              <option value="stable">Estável (recomendado)</option>
              <option value="beta">Beta (testa antes, pode ter bug)</option>
            </select></div>
          <div><label class="v08-label" for="v08-update-auto">Quando atualizar</label>
            <select class="v08-select" id="v08-update-auto">
              <option value="manual">Manual (eu decido)</option>
              <option value="auto">Automática</option>
            </select></div>
        </div>
        <div class="v08-row" style="margin-top:18px">
          <button type="button" class="v08-btn" data-act="check">${ic("refresh", "sm")}<span>Verificar atualizações</span></button>
          <button type="button" class="v08-btn primary" data-act="install">${ic("download", "sm")}<span>Instalar atualização</span></button>
          <button type="button" class="v08-btn danger" data-act="rollback">${ic("refresh", "sm")}<span>Voltar pra versão anterior</span></button>
        </div>
        <p class="v08-hint">Instalar e voltar de versão sempre pedem sua confirmação. Sem fonte de atualização configurada, a verificação só confirma a versão atual.</p>
      </div>`;
    el.querySelector("#v08-update-url").value = savedUrl;
    el.querySelector("#v08-update-channel").value = up.channel === "beta" ? "beta" : "stable";
    el.querySelector("#v08-update-auto").value = up.auto ? "auto" : "manual";

    el.querySelector('[data-act="check"]').onclick = async (e) => {
      const btn = e.currentTarget; busy(btn, true, "Verificando…");
      const url = el.querySelector("#v08-update-url").value.trim();
      lsSet("fc-v08-update-url", url || null);
      try {
        await api("/api/v08/update/check", {
          url,
          channel: el.querySelector("#v08-update-channel").value,
          auto: el.querySelector("#v08-update-auto").value === "auto",
        });
        toast("Verificação feita.");
        renderUpdate(el).catch((err) => { el.innerHTML = errorHtml(err); });
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    el.querySelector('[data-act="install"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const ok = await confirmModal("Instalar a atualização?",
        "O FreeCode vai baixar e instalar a versão nova e pode reiniciar. Salve o que estiver aberto na IDE antes.", "Instalar agora");
      if (!ok) return;
      busy(btn, true, "Instalando…");
      try {
        await api("/api/v08/update/install", { confirm: true });
        toast("Atualização iniciada. Acompanhe o progresso aqui.");
        renderUpdate(el).catch((err) => { el.innerHTML = errorHtml(err); });
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    el.querySelector('[data-act="rollback"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const ok = await confirmModal("Voltar pra versão anterior?",
        "Isso desfaz a última atualização do FreeCode. Suas conversas e configurações ficam, mas recursos novos podem sumir.", "Voltar de versão", true);
      if (!ok) return;
      busy(btn, true, "Voltando…");
      try {
        await api("/api/v08/update/rollback", { confirm: true });
        toast("Voltando pra versão anterior.");
        renderUpdate(el).catch((err) => { el.innerHTML = errorHtml(err); });
      } catch (err) { toast(errMsg(err), true); }
      busy(btn, false);
    };
    /* progresso ao vivo enquanto a aba estiver aberta */
    if (progress > 0 && progress < 100) {
      const timer = setInterval(() => {
        if (!document.body.contains(el)) { clearInterval(timer); return; }
        renderUpdate(el).catch(() => clearInterval(timer));
      }, 2500);
      S.timers.push(timer);
    }
  }

  async function renderDebug(el) {
    await refreshState();
    const tools = (S.state && S.state.debug && Array.isArray(S.state.debug.tools)) ? S.state.debug.tools : [];
    el.innerHTML = `
      <div class="v08-note" style="margin-bottom:16px">${ic("bug")}<span>
        Estas são as ferramentas de diagnóstico que o FreeCode achou neste computador.
        Na IDE, o botão <b>Diagnósticos</b> analisa o arquivo aberto; rodar a ferramenta de verdade
        (compilador/linter) só acontece quando você clica e confirma.</span></div>
      <div class="v08-card">
        ${tools.length ? tools.map((t) => `
          <div class="v08-tool-row">
            <span class="v08-dot ${t.available ? "ok" : "bad"}" style="margin-top:6px"></span>
            <div class="v08-grow" style="min-width:0"><b>${esc(t.name || "Ferramenta")}</b>
              ${t.note ? `<span>${esc(t.note)}</span>` : ""}</div>
            <span class="v08-chip ${t.available ? "ok" : "bad"}">${t.available ? "Disponível" : "Não encontrada"}</span>
          </div>`).join("")
        : emptyHtml("bug", "Nenhuma ferramenta listada", "O servidor não informou ferramentas de diagnóstico neste build.")}
      </div>
      <div class="v08-row" style="margin-top:16px">
        <button type="button" class="v08-btn" data-act="open-ide">${ic("code", "sm")}<span>Abrir a IDE pra diagnosticar</span></button>
      </div>`;
    el.querySelector('[data-act="open-ide"]').onclick = () => {
      close();
      if (window.FCStudio) window.FCStudio.open("ide");
      else toast("A IDE não está disponível nesta versão.", true);
    };
  }

  /* ---------------- voz: TTS + reconhecimento (com hooks de teste) ---------------- */
  const callMock = () => (window.__fcCallMock && typeof window.__fcCallMock === "object") ? window.__fcCallMock : null;
  function listVoices() {
    const mock = callMock();
    if (mock && Array.isArray(mock.voices)) return mock.voices;
    try { return ("speechSynthesis" in window) ? speechSynthesis.getVoices() : []; } catch { return []; }
  }
  function recognitionClass() {
    const mock = callMock();
    if (mock && mock.recognition) return mock.recognition;
    return window.SpeechRecognition || window.webkitSpeechRecognition || null;
  }
  function makeRecognition(continuous) {
    const Cls = recognitionClass();
    if (!Cls) return null;
    let rec;
    try { rec = new Cls(); } catch { return null; }
    try {
      rec.lang = "pt-BR";
      rec.interimResults = true;
      rec.continuous = !!continuous;
      rec.maxAlternatives = 1;
    } catch { /* fake de teste pode não aceitar tudo */ }
    return rec;
  }
  let speechToken = 0;
  function cancelSpeech() {
    speechToken++;
    const mock = callMock();
    if (mock) { try { mock.cancelSpeech?.(); mock.cancel?.(); } catch { /* ok */ } return; }
    try { if ("speechSynthesis" in window) speechSynthesis.cancel(); } catch { /* ok */ }
  }
  function speakText(text, opts = {}) {
    const clean = String(text || "").trim();
    if (!clean) { opts.onend?.(); return; }
    const token = ++speechToken;
    const done = () => { if (token === speechToken) opts.onend?.(); };
    const mock = callMock();
    if (mock && typeof mock.speak === "function") {
      try {
        const r = mock.speak(clean, { voice: opts.voice || "", rate: opts.rate || 1, pitch: opts.pitch || 1 });
        if (r && typeof r.then === "function") r.then(done, done);
        else setTimeout(done, Math.min(6000, 500 + clean.length * 45));
      } catch { done(); }
      return;
    }
    if (!("speechSynthesis" in window)) { done(); return; }
    try {
      speechSynthesis.cancel();
      const utter = new SpeechSynthesisUtterance(clean);
      utter.lang = "pt-BR";
      utter.rate = opts.rate || 1;
      utter.pitch = opts.pitch || 1;
      const voices = listVoices();
      const chosen = voices.find((v) => v.name === opts.voice) ||
        voices.find((v) => /^pt/i.test(v.lang || ""));
      if (chosen) { utter.voice = chosen; utter.lang = chosen.lang || "pt-BR"; }
      utter.onend = done;
      utter.onerror = done;
      speechSynthesis.speak(utter);
    } catch { done(); }
  }

  /* ---------------- CALL (ligação por voz) ---------------- */
  const call = {
    active: false, ending: false, id: null, body: null, els: {},
    muted: false, speaking: false, thinking: false,
    rec: null, recRunning: false, restartTimer: null,
    timer: null, startedAt: 0, queue: [], busyTurn: false,
    voice: "", rate: 1, pitch: 1, lastReply: "", interimEl: null,
    memory: [], tasks: [],
  };
  const listItemText = (v) => {
    if (v == null) return "";
    if (typeof v === "string") return v;
    return String(v.title || v.text || v.name || v.summary || JSON.stringify(v));
  };
  function setCallStage(mode, label) {
    const stage = call.els.stage;
    if (stage) {
      stage.classList.remove("speaking-ai", "speaking-user", "thinking");
      if (mode) stage.classList.add(mode);
    }
    if (label != null && call.els.status) call.els.status.textContent = label;
  }
  function callScrollTranscript() {
    const box = call.els.transcript;
    if (box) box.scrollTop = box.scrollHeight;
  }
  function addCallMsg(who, text, extraHtml = "") {
    const box = call.els.transcript;
    if (!box) return null;
    const el = document.createElement("div");
    el.className = "v08-call-msg " + (who === "user" ? "user" : "ai");
    el.innerHTML = `<span class="who">${who === "user" ? "Você" : "FreeCode"}</span><span data-role="text"></span>${extraHtml}`;
    el.querySelector('[data-role="text"]').textContent = text;
    box.appendChild(el);
    callScrollTranscript();
    return el;
  }
  function setInterim(text) {
    const box = call.els.transcript;
    if (!box) return;
    if (!text) { call.interimEl?.remove(); call.interimEl = null; return; }
    if (!call.interimEl) {
      call.interimEl = document.createElement("div");
      call.interimEl.className = "v08-call-msg user interim";
      call.interimEl.innerHTML = `<span class="who">Você (ouvindo…)</span><span data-role="text"></span>`;
      box.appendChild(call.interimEl);
    }
    call.interimEl.querySelector('[data-role="text"]').textContent = text;
    callScrollTranscript();
  }
  function paintCallSide() {
    const memBox = call.els.memoryList, taskBox = call.els.taskList;
    if (memBox) memBox.innerHTML = call.memory.length
      ? `<ul>${call.memory.map((m) => `<li>${esc(m)}</li>`).join("")}</ul>`
      : `<p class="v08-hint" style="margin:0">Nada guardado ainda. Quando algo importante aparecer na conversa, entra aqui com um selo.</p>`;
    if (taskBox) taskBox.innerHTML = call.tasks.length
      ? `<ul>${call.tasks.map((t) => `<li>${esc(t)}</li>`).join("")}</ul>`
      : `<p class="v08-hint" style="margin:0">Nenhuma tarefa anotada. Peça coisas do tipo "quando desligar, faz tal coisa".</p>`;
  }

  function startRecognition() {
    if (!call.active || call.muted || call.ending || call.recRunning) return;
    if (!call.rec) {
      call.rec = makeRecognition(true);
      if (!call.rec) return;
      call.rec.onresult = (event) => {
        if (!call.active || call.muted) return;
        let interim = "", finalText = "";
        const results = event.results || [];
        for (let i = event.resultIndex || 0; i < results.length; i++) {
          const r = results[i];
          const transcript = (r && r[0] && r[0].transcript) || "";
          if (r && r.isFinal) finalText += transcript;
          else interim += transcript;
        }
        const heard = (finalText || interim).trim();
        if (heard && call.speaking) {
          /* interrupção: falar por cima cancela a voz da IA (ignorando o eco dela mesma) */
          const echo = call.lastReply && norm(call.lastReply).includes(norm(heard)) && norm(heard).length >= 4;
          if (!echo && heard.length >= 3) {
            cancelSpeech();
            call.speaking = false;
            setCallStage("speaking-user", "Ouvindo você…");
          }
        }
        if (interim.trim()) {
          setInterim(interim.trim());
          if (!call.speaking && !call.thinking) setCallStage("speaking-user", "Ouvindo você…");
        }
        if (finalText.trim()) {
          setInterim("");
          queueCallTurn(finalText.trim());
        }
      };
      call.rec.onerror = (event) => {
        const err = event && event.error;
        if (err === "not-allowed" || err === "service-not-allowed") {
          call.muted = true;
          paintMuteBtn();
          setCallStage("", "Microfone bloqueado. Libere o microfone ou fale digitando abaixo.");
          toast("O microfone foi bloqueado. Você ainda pode falar digitando na call.", true);
        }
        /* no-speech/aborted: o onend reinicia sozinho */
      };
      call.rec.onend = () => {
        call.recRunning = false;
        if (call.active && !call.muted && !call.ending) {
          clearTimeout(call.restartTimer);
          call.restartTimer = setTimeout(startRecognition, 300); // escuta contínua
        }
      };
    }
    try { call.rec.start(); call.recRunning = true; }
    catch { /* já rodando */ }
  }
  function stopRecognition() {
    clearTimeout(call.restartTimer);
    if (call.rec && call.recRunning) { try { call.rec.stop(); } catch { /* ok */ } }
    call.recRunning = false;
  }
  function paintMuteBtn() {
    const btn = call.els.muteBtn;
    if (!btn) return;
    btn.classList.toggle("muted", call.muted);
    btn.innerHTML = ic(call.muted ? "micOff" : "mic");
    btn.title = call.muted ? "Desmutar o microfone" : "Mutar o microfone";
    const label = call.els.muteLabel;
    if (label) label.textContent = call.muted ? "Desmutar" : "Mudo";
  }

  function queueCallTurn(text) {
    if (!call.active || !text) return;
    addCallMsg("user", text);
    call.queue.push(text);
    processCallQueue();
  }
  async function processCallQueue() {
    if (call.busyTurn || !call.queue.length || !call.active) return;
    call.busyTurn = true;
    const text = call.queue.shift();
    call.thinking = true;
    setCallStage("thinking", "Pensando…");
    try {
      const r = await api("/api/v08/call/turn", { id: call.id, text });
      if (!call.active) return;
      const reply = String(r.reply || "").trim() || "Entendi.";
      call.lastReply = reply;
      const sources = Array.isArray(r.sources) ? r.sources : [];
      const memoryAdded = (Array.isArray(r.memoryAdded) ? r.memoryAdded : []).map(listItemText).filter(Boolean);
      const newTasks = (Array.isArray(r.tasks) ? r.tasks : []).map(listItemText).filter(Boolean);
      let extra = "";
      if (memoryAdded.length) {
        extra += `<div>${memoryAdded.map((m) =>
          `<span class="v08-call-seal">${ic("brain", "sm")}<span>Guardado na memória: ${esc(m)}</span></span>`).join("")}</div>`;
        call.memory.push(...memoryAdded);
      }
      if (newTasks.length) call.tasks.push(...newTasks);
      if (sources.length) {
        extra += `<div class="v08-call-sources">${sources.map((s) => {
          const url = String(s.url || "");
          const safe = /^https?:\/\//i.test(url) ? url : "";
          return safe
            ? `<a href="${esc(safe)}" target="_blank" rel="noopener noreferrer">${ic("ext", "sm")}<span>${esc(s.title || safe)}</span></a>`
            : `<span class="v08-hint" style="margin:0">${esc(s.title || url)}</span>`;
        }).join("")}</div>`;
      }
      addCallMsg("ai", reply, extra);
      paintCallSide();
      call.thinking = false;
      call.speaking = true;
      setCallStage("speaking-ai", "Falando… pode interromper falando por cima.");
      speakText(reply, {
        voice: call.voice, rate: call.rate, pitch: call.pitch,
        onend: () => {
          if (!call.active) return;
          call.speaking = false;
          if (!call.busyTurn || !call.queue.length) {
            setCallStage("", call.muted ? "Microfone mudo. Fale digitando ou desmute." : "Pode falar, estou ouvindo.");
          }
        },
      });
    } catch (e) {
      if (call.active) {
        addCallMsg("ai", "Ops, não consegui responder agora: " + errMsg(e));
        setCallStage("", "Pode tentar falar de novo.");
      }
    } finally {
      call.thinking = false;
      call.busyTurn = false;
      if (call.active && call.queue.length) processCallQueue();
    }
  }

  async function endCall() {
    if (!call.active || call.ending) return;
    call.ending = true;
    stopRecognition();
    cancelSpeech();
    clearInterval(call.timer);
    setCallStage("thinking", "Encerrando e resumindo a conversa…");
    let summaryData = null, endErr = null;
    try { summaryData = await api("/api/v08/call/end", { id: call.id }); }
    catch (e) { endErr = e; }
    const body = call.body;
    call.active = false; call.ending = false; call.id = null;
    call.speaking = false; call.thinking = false; call.queue = []; call.rec = null;
    paintCallLive();
    if (!body || S.view !== "call") return;
    const memory = (summaryData && Array.isArray(summaryData.memory) ? summaryData.memory : call.memory).map(listItemText).filter(Boolean);
    const tasks = (summaryData && Array.isArray(summaryData.tasks) ? summaryData.tasks : call.tasks).map(listItemText).filter(Boolean);
    const started = (summaryData && Array.isArray(summaryData.started) ? summaryData.started : []).map(listItemText).filter(Boolean);
    body.innerHTML = `
      <div class="v08-call-stage">
        <div class="v08-call-avatar-wrap"><span class="v08-call-ring"></span>
          <div class="v08-call-avatar"><img src="logo.png" alt=""></div></div>
        <div class="v08-call-name">Ligação encerrada</div>
        <div class="v08-call-status">${endErr ? "O servidor não confirmou o encerramento: " + esc(errMsg(endErr)) : "Resumo do que rolou na conversa:"}</div>
      </div>
      ${summaryData && summaryData.summary ? `<div class="v08-card" style="margin-top:16px">
        <h3>${ic("list", "sm")}<span>Resumo</span></h3>
        <p style="margin:0;color:var(--muted);font-size:14px;line-height:1.65;word-break:break-word">${esc(summaryData.summary)}</p></div>` : ""}
      <div class="v08-grid" style="margin-top:14px">
        <div class="v08-card"><h3>${ic("brain", "sm")}<span>Entrou na memória</span></h3>
          ${memory.length ? `<ul style="margin:8px 0 0;padding-left:18px;color:var(--muted);font-size:13.5px;line-height:1.65">${memory.map((m) => `<li>${esc(m)}</li>`).join("")}</ul>`
            : `<p class="v08-hint" style="margin:0">Nada novo foi guardado.</p>`}</div>
        <div class="v08-card"><h3>${ic("list", "sm")}<span>Pra fazer</span></h3>
          ${tasks.length ? `<ul style="margin:8px 0 0;padding-left:18px;color:var(--muted);font-size:13.5px;line-height:1.65">${tasks.map((t) => `<li>${esc(t)}</li>`).join("")}</ul>`
            : `<p class="v08-hint" style="margin:0">Nenhuma tarefa anotada.</p>`}</div>
        <div class="v08-card"><h3>${ic("play", "sm")}<span>Já comecei</span></h3>
          ${started.length ? `<ul style="margin:8px 0 0;padding-left:18px;color:var(--muted);font-size:13.5px;line-height:1.65">${started.map((t) => `<li>${esc(t)}</li>`).join("")}</ul>`
            : `<p class="v08-hint" style="margin:0">Nada foi iniciado automaticamente.</p>`}</div>
      </div>
      <div class="v08-row" style="margin-top:18px;justify-content:center">
        <button type="button" class="v08-btn primary" data-act="again">${ic("phoneCall", "sm")}<span>Ligar de novo</span></button>
        <button type="button" class="v08-btn" data-act="close">Fechar</button>
      </div>`;
    body.querySelector('[data-act="again"]').onclick = () => RENDER.call(body).catch((e) => mountError(body, e, "call"));
    body.querySelector('[data-act="close"]').onclick = close;
  }

  function renderActiveCall(body) {
    const hasRec = !!recognitionClass();
    body.innerHTML = `
      <div class="v08-call-layout">
        <div>
          <div class="v08-call-stage" data-role="stage">
            <div class="v08-call-avatar-wrap">
              <span class="v08-call-ring"></span><span class="v08-call-ring r2"></span>
              <div class="v08-call-avatar"><img src="logo.png" alt="FreeCode"></div>
            </div>
            <div class="v08-call-waves" aria-hidden="true"><i></i><i></i><i></i><i></i><i></i><i></i><i></i></div>
            <div class="v08-call-name">FreeCode</div>
            <div class="v08-call-status" data-role="status" aria-live="polite">Conectando…</div>
            <div class="v08-call-timer" data-role="timer">00:00</div>
            <div class="v08-call-controls">
              <span><button type="button" class="v08-call-btn" data-act="mute" aria-label="Mutar o microfone"></button>
                <span class="v08-call-btn-label" data-role="mute-label">Mudo</span></span>
              <span><button type="button" class="v08-call-btn" data-act="stop-voice" title="Parar a voz da IA" aria-label="Parar a voz da IA">${ic("volume")}</button>
                <span class="v08-call-btn-label">Parar voz</span></span>
              <span><button type="button" class="v08-call-btn end" data-act="end" title="Encerrar ligação" aria-label="Encerrar ligação">${ic("phoneDown")}</button>
                <span class="v08-call-btn-label">Encerrar</span></span>
            </div>
          </div>
          ${hasRec ? "" : `<div class="v08-note warn" style="margin-top:14px">${ic("alert")}<span>
            <b>Sem reconhecimento de voz neste navegador/app.</b> A ligação funciona falando digitando no campo abaixo —
            a IA responde falando do mesmo jeito.</span></div>`}
          <div class="v08-call-transcript" data-role="transcript" aria-label="Transcrição da ligação"></div>
          <div class="v08-row" style="margin-top:12px;flex-wrap:nowrap">
            <input class="v08-input v08-grow" data-role="text-input" type="text"
              placeholder="Falar digitando… (Enter envia)" autocomplete="off" aria-label="Falar digitando">
            <button type="button" class="v08-btn primary" data-act="send-text" style="flex:none">${ic("send", "sm")}<span>Enviar</span></button>
          </div>
          <p class="v08-hint">Privacidade: só a transcrição do que você fala é enviada e guardada — nenhum áudio é gravado.</p>
        </div>
        <aside class="v08-call-side">
          <div class="v08-card"><h3>${ic("brain", "sm")}<span>Memória</span></h3><div data-role="memory-list"></div></div>
          <div class="v08-card"><h3>${ic("list", "sm")}<span>Pra fazer quando desligar</span></h3><div data-role="task-list"></div></div>
        </aside>
      </div>`;
    call.els = {
      stage: body.querySelector('[data-role="stage"]'),
      status: body.querySelector('[data-role="status"]'),
      timer: body.querySelector('[data-role="timer"]'),
      transcript: body.querySelector('[data-role="transcript"]'),
      memoryList: body.querySelector('[data-role="memory-list"]'),
      taskList: body.querySelector('[data-role="task-list"]'),
      muteBtn: body.querySelector('[data-act="mute"]'),
      muteLabel: body.querySelector('[data-role="mute-label"]'),
    };
    call.interimEl = null;
    paintCallSide();
    paintMuteBtn();
    call.els.muteBtn.onclick = () => {
      call.muted = !call.muted;
      paintMuteBtn();
      if (call.muted) { stopRecognition(); setInterim(""); setCallStage("", "Microfone mudo. Fale digitando ou desmute."); }
      else { setCallStage("", "Pode falar, estou ouvindo."); startRecognition(); }
    };
    body.querySelector('[data-act="stop-voice"]').onclick = () => {
      cancelSpeech(); call.speaking = false;
      setCallStage("", call.muted ? "Microfone mudo." : "Pode falar, estou ouvindo.");
    };
    body.querySelector('[data-act="end"]').onclick = endCall;
    const textInput = body.querySelector('[data-role="text-input"]');
    const sendText = () => {
      const text = textInput.value.trim();
      if (!text) return;
      textInput.value = "";
      if (call.speaking) { cancelSpeech(); call.speaking = false; }
      queueCallTurn(text);
    };
    body.querySelector('[data-act="send-text"]').onclick = sendText;
    textInput.addEventListener("keydown", (e) => { if (e.key === "Enter") { e.preventDefault(); sendText(); } });
    if (!hasRec) setTimeout(() => textInput.focus(), 60);
  }

  RENDER.call = async (body) => {
    call.body = body;
    if (call.active) { renderActiveCall(body); setCallStage("", "Ligação em andamento."); return; }
    const hasRec = !!recognitionClass();
    const savedVoice = lsGet("fc-v08-call-voice") || "";
    const savedRate = Number(lsGet("fc-v08-call-rate")) || 1;
    const savedPitch = Number(lsGet("fc-v08-call-pitch")) || 1;
    body.innerHTML = `
      <div class="v08-call-layout">
        <div>
          <div class="v08-call-stage">
            <div class="v08-call-avatar-wrap"><span class="v08-call-ring"></span>
              <div class="v08-call-avatar"><img src="logo.png" alt="FreeCode"></div></div>
            <div class="v08-call-name">FreeCode</div>
            <div class="v08-call-status">Pronto pra ligar. Escolha a voz e aperte o botão de ligar.</div>
            <div class="v08-call-controls">
              <span><button type="button" class="v08-call-btn end" data-act="start" style="background:var(--ok);border-color:var(--ok);color:var(--on-accent)"
                title="Começar a ligação" aria-label="Começar a ligação">${ic("phoneCall")}</button>
                <span class="v08-call-btn-label">Ligar</span></span>
            </div>
          </div>
          <div class="v08-note" style="margin-top:16px">${ic("shield")}<span>
            <b>Privacidade:</b> só a transcrição local do que você fala é enviada e guardada — sem gravar áudio.
            Você pode apagar qualquer ligação da lista ao lado quando quiser.</span></div>
          ${hasRec ? "" : `<div class="v08-note warn" style="margin-top:12px">${ic("alert")}<span>
            <b>Este navegador/app não tem reconhecimento de voz.</b> Sem problema: na ligação você fala digitando
            e a IA responde falando. Num navegador com reconhecimento (ex.: Chrome), ela escuta seu microfone.</span></div>`}
          <p class="v08-hint" data-role="start-status" style="text-align:center"></p>
        </div>
        <aside class="v08-call-side">
          <div class="v08-card">
            <h3>${ic("volume", "sm")}<span>Voz da IA</span></h3>
            <label class="v08-label" for="v08-call-voice">Voz</label>
            <div class="v08-voice-row">
              <select class="v08-select" id="v08-call-voice"></select>
              <button type="button" class="v08-btn" data-act="preview-voice">${ic("play", "sm")}<span>Ouvir</span></button>
            </div>
            <label class="v08-label" for="v08-call-rate">Velocidade · <span data-role="rate-val"></span></label>
            <input class="v08-range" id="v08-call-rate" type="range" min="0.6" max="1.6" step="0.1">
            <label class="v08-label" for="v08-call-pitch">Tom · <span data-role="pitch-val"></span></label>
            <input class="v08-range" id="v08-call-pitch" type="range" min="0.5" max="1.8" step="0.1">
            <p class="v08-hint">As vozes são as do seu aparelho/navegador. Vozes em português aparecem primeiro.</p>
          </div>
          <div class="v08-card">
            <h3>${ic("clock", "sm")}<span>Ligações anteriores</span></h3>
            <div data-role="history">${loadingHtml("Buscando ligações…")}</div>
          </div>
        </aside>
      </div>`;

    const voiceSel = body.querySelector("#v08-call-voice");
    const rateInput = body.querySelector("#v08-call-rate");
    const pitchInput = body.querySelector("#v08-call-pitch");
    rateInput.value = savedRate; pitchInput.value = savedPitch;
    const paintVals = () => {
      body.querySelector('[data-role="rate-val"]').textContent = Number(rateInput.value).toFixed(1) + "x";
      body.querySelector('[data-role="pitch-val"]').textContent = Number(pitchInput.value).toFixed(1);
    };
    paintVals();
    rateInput.oninput = paintVals; pitchInput.oninput = paintVals;
    const paintVoices = () => {
      const voices = listVoices().slice().sort((a, b) => {
        const pa = /^pt/i.test(a.lang || "") ? 0 : 1, pb = /^pt/i.test(b.lang || "") ? 0 : 1;
        return pa - pb || String(a.name).localeCompare(String(b.name));
      });
      voiceSel.innerHTML = "";
      if (!voices.length) {
        const opt = document.createElement("option");
        opt.value = ""; opt.textContent = "Voz padrão do aparelho";
        voiceSel.appendChild(opt);
        return;
      }
      voices.forEach((v) => {
        const opt = document.createElement("option");
        opt.value = v.name;
        opt.textContent = v.name + (v.lang ? ` (${v.lang})` : "");
        voiceSel.appendChild(opt);
      });
      if (savedVoice && voices.some((v) => v.name === savedVoice)) voiceSel.value = savedVoice;
    };
    paintVoices();
    if (!callMock() && "speechSynthesis" in window) {
      speechSynthesis.onvoiceschanged = () => { if (document.body.contains(voiceSel)) paintVoices(); };
    }
    body.querySelector('[data-act="preview-voice"]').onclick = () => {
      speakText("Oi! Eu sou o FreeCode. É assim que eu vou falar na ligação.", {
        voice: voiceSel.value, rate: Number(rateInput.value) || 1, pitch: Number(pitchInput.value) || 1,
      });
    };

    /* histórico */
    const historyBox = body.querySelector('[data-role="history"]');
    const loadHistory = async () => {
      try {
        const data = await api("/api/v08/call/list");
        const calls = Array.isArray(data.calls) ? data.calls : [];
        if (!calls.length) {
          historyBox.innerHTML = `<p class="v08-hint" style="margin:0">Nenhuma ligação ainda. A primeira pode ser agora.</p>`;
          return;
        }
        historyBox.innerHTML = "";
        calls.slice().reverse().forEach((c) => {
          const row = document.createElement("div");
          row.className = "v08-call-history-row";
          row.innerHTML = `<div class="v08-grow" style="min-width:0"><b></b><span></span></div>
            <button type="button" class="v08-btn small danger" data-act="del">${ic("trash", "sm")}<span>Apagar</span></button>`;
          row.querySelector("b").textContent = fmtWhen(c.startedAt) || "Ligação";
          row.querySelector("span").textContent = c.summary || "Sem resumo.";
          row.querySelector('[data-act="del"]').onclick = async (e) => {
            const ok = await confirmModal("Apagar esta ligação?", "O resumo e a transcrição dela somem pra sempre.", "Apagar", true);
            if (!ok) return;
            busy(e.currentTarget, true, "Apagando…");
            try { await api("/api/v08/call/delete", { id: c.id }); toast("Ligação apagada."); loadHistory(); }
            catch (err) { toast(errMsg(err), true); busy(e.currentTarget, false); }
          };
          historyBox.appendChild(row);
        });
      } catch (e) {
        historyBox.innerHTML = `<p class="v08-hint" style="margin:0">${esc(errMsg(e))}</p>`;
      }
    };
    loadHistory();

    body.querySelector('[data-act="start"]').onclick = async (e) => {
      const btn = e.currentTarget;
      const status = body.querySelector('[data-role="start-status"]');
      call.voice = voiceSel.value || "";
      call.rate = Number(rateInput.value) || 1;
      call.pitch = Number(pitchInput.value) || 1;
      lsSet("fc-v08-call-voice", call.voice || null);
      lsSet("fc-v08-call-rate", String(call.rate));
      lsSet("fc-v08-call-pitch", String(call.pitch));
      busy(btn, true, "");
      status.textContent = "Conectando a ligação…";
      try {
        const r = await api("/api/v08/call/start", { voice: call.voice, rate: call.rate, pitch: call.pitch });
        call.id = r.id;
        call.active = true; call.ending = false; call.muted = false;
        call.memory = []; call.tasks = []; call.queue = []; call.lastReply = "";
        call.startedAt = Date.now();
        paintCallLive();
        renderActiveCall(body);
        call.timer = setInterval(() => {
          if (!call.els.timer) return;
          const secs = Math.floor((Date.now() - call.startedAt) / 1000);
          call.els.timer.textContent =
            String(Math.floor(secs / 60)).padStart(2, "0") + ":" + String(secs % 60).padStart(2, "0");
        }, 500);
        const greeting = "Oi! Pode falar, estou ouvindo. Pode me interromper quando quiser.";
        call.lastReply = greeting;
        addCallMsg("ai", greeting);
        call.speaking = true;
        setCallStage("speaking-ai", "Falando…");
        speakText(greeting, { voice: call.voice, rate: call.rate, pitch: call.pitch, onend: () => {
          if (!call.active) return;
          call.speaking = false;
          setCallStage("", call.muted ? "Microfone mudo." : "Pode falar, estou ouvindo.");
        }});
        startRecognition();
      } catch (err) {
        status.textContent = errMsg(err);
        toast(errMsg(err), true);
        busy(btn, false);
      }
    };
  };

  /* ---------------- comando de voz fora da call ---------------- */
  let voicePillTimer = null;
  function showVoicePill(title, text, autoHideMs = 4500) {
    document.querySelector(".v08-voice-pill")?.remove();
    clearTimeout(voicePillTimer);
    const pill = document.createElement("div");
    pill.className = "v08-voice-pill";
    pill.setAttribute("aria-live", "polite");
    pill.innerHTML = `${ic("mic")}<div class="v08-grow" style="min-width:0"><b></b><span></span></div>
      <button type="button" aria-label="Fechar">${ic("x", "sm")}</button>`;
    pill.querySelector("b").textContent = title;
    pill.querySelector("span").textContent = text;
    pill.querySelector("button").onclick = () => pill.remove();
    document.body.appendChild(pill);
    if (autoHideMs) voicePillTimer = setTimeout(() => pill.remove(), autoHideMs);
    return pill;
  }
  function dictateToComposer(text) {
    const input = $("input");
    if (!input) { toast("Não achei a caixa de mensagem do chat.", true); return false; }
    close();
    if (window.FCStudio) window.FCStudio.close();
    input.value = input.value ? input.value.replace(/\s*$/, "") + " " + text : text;
    input.dispatchEvent(new Event("input", { bubbles: true }));
    input.focus();
    return true;
  }
  function runVoiceCommand(rawText) {
    const original = String(rawText || "").trim();
    const text = norm(original);
    if (!text) return;
    const understood = (what) => showVoicePill("Entendi: " + what, "Você disse: “" + original + "”");
    const openMatch = text.match(/^(?:abrir|abre|vai pra|vai para|mostrar|mostra|ir pra|ir para)\s+(?:a\s+|o\s+)?(loja|call|ligacao|temas?|pro|ide|editor|empresa|configuracoes|chat|conversa)\b/);
    if (openMatch) {
      const target = openMatch[1];
      if (target === "loja") { understood("abrir a Loja"); open("store"); }
      else if (target === "call" || target === "ligacao") { understood("abrir a Call"); open("call"); }
      else if (target.startsWith("tema")) { understood("abrir Temas"); open("themes"); }
      else if (target === "pro") { understood("abrir o Pro"); open("pro"); }
      else if (target === "ide" || target === "editor") {
        understood("abrir a IDE"); close();
        if (window.FCStudio) window.FCStudio.open("ide"); else toast("A IDE não está disponível nesta versão.", true);
      } else if (target === "empresa") {
        understood("abrir a Empresa"); close();
        if (window.openEmpresa) window.openEmpresa(""); else toast("A Empresa não está disponível nesta versão.", true);
      } else if (target === "configuracoes") {
        understood("abrir Configurações"); close(); $("settings-btn")?.click();
      } else { understood("voltar pro chat"); close(); if (window.FCStudio) window.FCStudio.close(); $("input")?.focus(); }
      return;
    }
    if (/^nova conversa\b/.test(text)) {
      understood("começar uma conversa nova"); close(); $("side-new")?.click();
      return;
    }
    if (/^(fechar|fecha)\b/.test(text)) { understood("fechar"); requestClose(); return; }
    const dictateMatch = original.match(/^(?:ditar|escrever|digitar|anotar)\s*[:,-]?\s+(.+)$/i);
    if (dictateMatch) {
      if (dictateToComposer(dictateMatch[1].trim())) understood("ditar no chat: “" + dictateMatch[1].trim() + "”");
      return;
    }
    /* sem comando conhecido: trata como ditado pro composer */
    if (dictateToComposer(original)) {
      showVoicePill("Não era um comando, ditei no chat", "“" + original + "” — confira e aperte enviar quando quiser.");
    }
  }
  let voiceCmdRec = null;
  function startVoiceCommand() {
    if (call.active) { toast("Você já está numa ligação — é só falar.", true); return; }
    if (voiceCmdRec) { try { voiceCmdRec.stop(); } catch { /* ok */ } voiceCmdRec = null; return; }
    const fab = $("v08-mic-fab");
    const rec = makeRecognition(false);
    if (!rec) {
      modal({
        title: "Comando de voz", iconName: "mic",
        sub: "Este navegador/app não tem reconhecimento de voz. Digite o comando aqui que funciona igual: “abrir loja”, “abrir call”, “abrir temas”, “abrir ide”, “abrir empresa”, “abrir configurações” ou “ditar …” pra escrever no chat.",
        bodyHtml: `<label class="v08-label" for="v08-voice-cmd-text">Comando</label>
          <input class="v08-input" id="v08-voice-cmd-text" type="text" placeholder="abrir loja" autocomplete="off">`,
        actions: [{ id: "cancel", label: "Cancelar" }, { id: "ok", label: "Executar", primary: true,
          onClick: (back, closeModal) => {
            const value = back.querySelector("#v08-voice-cmd-text").value.trim();
            if (!value) return false;
            closeModal("ok");
            runVoiceCommand(value);
          } }],
      });
      return;
    }
    voiceCmdRec = rec;
    fab?.classList.add("listening");
    showVoicePill("Ouvindo…", "Fale um comando: “abrir loja”, “abrir call”, “abrir temas”, “abrir ide” ou “ditar …”.", 0);
    let finalText = "";
    rec.onresult = (event) => {
      let interim = "";
      const results = event.results || [];
      for (let i = event.resultIndex || 0; i < results.length; i++) {
        const transcript = (results[i] && results[i][0] && results[i][0].transcript) || "";
        if (results[i] && results[i].isFinal) finalText += transcript;
        else interim += transcript;
      }
      const heard = (finalText || interim).trim();
      if (heard) showVoicePill(finalText ? "Entendi" : "Ouvindo…", "“" + heard + "”", finalText ? 4500 : 0);
    };
    rec.onerror = (event) => {
      if (event && (event.error === "not-allowed" || event.error === "service-not-allowed")) {
        showVoicePill("Microfone bloqueado", "Libere o microfone pro FreeCode ou use o campo de texto do chat.");
      }
    };
    rec.onend = () => {
      fab?.classList.remove("listening");
      voiceCmdRec = null;
      if (finalText.trim()) runVoiceCommand(finalText.trim());
      else if (document.querySelector(".v08-voice-pill")) {
        showVoicePill("Não ouvi nada", "Aperte o microfone e fale um comando, tipo “abrir loja”.", 3500);
      }
    };
    try { rec.start(); }
    catch { fab?.classList.remove("listening"); voiceCmdRec = null; toast("Não consegui ligar o microfone agora.", true); }
  }
  function paintMicFab() {
    if ($("v08-mic-fab")) return;
    const fab = document.createElement("button");
    fab.id = "v08-mic-fab";
    fab.className = "v08-mic-fab";
    fab.type = "button";
    fab.innerHTML = ic("mic");
    fab.title = "Comando de voz (abrir loja, call, temas, ide… ou ditar no chat)";
    fab.setAttribute("aria-label", "Comando de voz");
    fab.onclick = startVoiceCommand;
    document.body.appendChild(fab);
  }

  /* ---------------- editor nível VS Code (augment sobre a IDE) ---------------- */
  function augmentEditor(ta) {
    if (!ta || ta.dataset.v08Editor) return;
    const editorBox = $("ide-editor");
    const col = ta.closest(".ide-col-editor") || (editorBox && editorBox.parentElement);
    if (!editorBox || !col) return;
    ta.dataset.v08Editor = "1";

    const tools = document.createElement("div");
    tools.className = "v08-editor-tools";
    tools.innerHTML = `
      <nav class="v08-crumbs" data-role="crumbs" aria-label="Caminho do arquivo"></nav>
      <button type="button" class="v08-tool-btn" data-tool="format" title="Formatar o arquivo">${ic("wand")}<span class="v08-tool-label">Formatar</span></button>
      <button type="button" class="v08-tool-btn" data-tool="definition" title="Ir pra definição (F12)">${ic("target")}<span class="v08-tool-label">Definição</span><span class="v08-kbd">F12</span></button>
      <button type="button" class="v08-tool-btn" data-tool="references" title="Ver referências (Shift+F12)">${ic("list")}<span class="v08-tool-label">Referências</span></button>
      <button type="button" class="v08-tool-btn" data-tool="rename" title="Renomear símbolo (F2)">${ic("pen")}<span class="v08-tool-label">Renomear</span><span class="v08-kbd">F2</span></button>
      <button type="button" class="v08-tool-btn" data-tool="diagnostics" title="Diagnósticos do arquivo">${ic("bug")}<span class="v08-tool-label">Diagnósticos</span></button>
      <button type="button" class="v08-tool-btn" data-tool="search-replace" title="Buscar e substituir no projeto">${ic("swap")}<span class="v08-tool-label">Buscar/substituir</span></button>
      <button type="button" class="v08-tool-btn active" data-tool="minimap" title="Mostrar/esconder o minimapa">${ic("map")}<span class="v08-tool-label">Minimapa</span></button>`;
    const bar = col.querySelector(".ide-editor-bar");
    if (bar) bar.after(tools); else col.prepend(tools);
    const panel = document.createElement("div");
    panel.className = "v08-editor-panel hidden";
    tools.after(panel);

    const E = { ta, panel, crumbs: tools.querySelector('[data-role="crumbs"]'),
      completeBox: null, items: [], sel: 0, prefixStart: 0, completeTimer: null, diagItems: [] };
    const currentPath = () => {
      const label = $("ide-current-path");
      const text = label ? label.textContent.trim() : "";
      return (text && text !== "Nenhum arquivo aberto") ? text : "";
    };
    const paintCrumbs = () => {
      const path = currentPath();
      if (!path) { E.crumbs.innerHTML = `<span>Nenhum arquivo aberto</span>`; return; }
      const parts = path.split(/[\\/]/).filter(Boolean);
      E.crumbs.innerHTML = parts.map((part, i) =>
        `${i ? `<span class="sep">${ic("chevR")}</span>` : ""}${i === parts.length - 1 ? `<b>${esc(part)}</b>` : `<span>${esc(part)}</span>`}`).join("");
      E.crumbs.title = path;
    };
    paintCrumbs();
    const pathLabel = $("ide-current-path");
    if (pathLabel && window.MutationObserver) {
      new MutationObserver(paintCrumbs).observe(pathLabel, { childList: true, characterData: true, subtree: true });
    }
    ta.addEventListener("click", paintCrumbs);

    function showPanel(title, iconName, html, onMount) {
      panel.classList.remove("hidden");
      panel.innerHTML = `<div class="v08-row" style="flex-wrap:nowrap">
          <h4 class="v08-grow" style="margin:0">${ic(iconName, "sm")}<span>${esc(title)}</span></h4>
          <button type="button" class="icon-btn" data-act="close-panel" title="Fechar painel" aria-label="Fechar painel" style="width:30px;height:30px">${ic("x", "sm")}</button>
        </div><div data-role="panel-body" style="margin-top:10px">${html}</div>`;
      panel.querySelector('[data-act="close-panel"]').onclick = () => panel.classList.add("hidden");
      if (onMount) onMount(panel.querySelector('[data-role="panel-body"]'));
    }
    function gotoLine(line, colNum) {
      const lines = ta.value.split("\n");
      const idx = Math.max(0, Math.min(lines.length - 1, (Number(line) || 1) - 1));
      let pos = 0;
      for (let i = 0; i < idx; i++) pos += lines[i].length + 1;
      pos += Math.max(0, Math.min((lines[idx] || "").length, (Number(colNum) || 1) - 1));
      ta.focus();
      ta.setSelectionRange(pos, pos + Math.max(0, (lines[idx] || "").length - ((Number(colNum) || 1) - 1)));
      ta.scrollTop = Math.max(0, idx * 20 - 80);
      ta.dispatchEvent(new Event("scroll"));
    }
    function openLocation(loc) {
      const path = String(loc.path || "");
      if (!path || path === currentPath()) { gotoLine(loc.line, loc.col); return; }
      const rows = [...document.querySelectorAll("#ide-tree .ide-node-row")];
      const row = rows.find((r) => r.title === path) ||
        rows.find((r) => r.title && (r.title.endsWith("/" + path) || path.endsWith("/" + r.title)));
      if (row) {
        row.click();
        setTimeout(() => {
          if (currentPath() === path || currentPath().endsWith(path)) gotoLine(loc.line, loc.col);
          else toast(`Abri ${path}. Vá pra linha ${loc.line || 1}.`);
        }, 450);
      } else {
        toast(`Localização: ${path}:${loc.line || 1} — abra esse arquivo na árvore pra pular pra lá.`, true);
        copyText(`${path}:${loc.line || 1}`, "Localização copiada: " + path + ":" + (loc.line || 1));
      }
    }
    function locationsPanel(title, iconName, locations, emptyText) {
      const list = Array.isArray(locations) ? locations : [];
      showPanel(title, iconName,
        list.length ? list.map((loc, i) =>
          `<button type="button" class="v08-loc" data-loc="${i}"><b>${esc(loc.path || currentPath())}:${esc(loc.line || 1)}</b><span>${esc((loc.text || "").trim())}</span></button>`).join("")
        : `<p class="v08-hint" style="margin:0">${esc(emptyText)}</p>`,
        (bodyEl) => bodyEl.querySelectorAll("[data-loc]").forEach((btn) => {
          btn.onclick = () => openLocation(list[Number(btn.dataset.loc)]);
        }));
    }
    const symbolAtCursor = () => {
      const pos = ta.selectionStart || 0;
      const before = ta.value.slice(0, pos).match(/[A-Za-z_$][\w$]*$/);
      const after = ta.value.slice(pos).match(/^[\w$]*/);
      return ((before && before[0]) || "") + ((after && after[0]) || "");
    };
    const needSymbol = () => {
      const symbol = symbolAtCursor();
      if (!symbol) toast("Clique em cima de um nome (função, variável…) no código primeiro.", true);
      return symbol;
    };

    async function goDefinition() {
      const symbol = needSymbol(); if (!symbol) return;
      showPanel(`Definição de ${symbol}`, "target", loadingHtml("Procurando a definição…"));
      try {
        const r = await api("/api/v08/editor/definition", { symbol });
        locationsPanel(`Definição de ${symbol}`, "target", r.locations,
          `Não achei onde "${symbol}" é definido neste projeto.`);
      } catch (e) { showPanel("Definição", "target", errorHtml(e)); }
    }
    async function goReferences() {
      const symbol = needSymbol(); if (!symbol) return;
      showPanel(`Referências de ${symbol}`, "list", loadingHtml("Procurando referências…"));
      try {
        const r = await api("/api/v08/editor/references", { symbol });
        locationsPanel(`Referências de ${symbol}`, "list", r.locations,
          `Nenhuma referência a "${symbol}" encontrada.`);
      } catch (e) { showPanel("Referências", "list", errorHtml(e)); }
    }
    async function renameSymbol() {
      const symbol = needSymbol(); if (!symbol) return;
      let newName = "";
      const answer = await modal({
        title: `Renomear ${symbol}`, iconName: "pen",
        sub: "O FreeCode mostra a prévia de tudo que muda antes de aplicar. Nada é alterado sem sua confirmação.",
        bodyHtml: `<label class="v08-label" for="v08-rename-input">Nome novo</label>
          <input class="v08-input" id="v08-rename-input" type="text" autocomplete="off">`,
        actions: [{ id: "cancel", label: "Cancelar" }, { id: "ok", label: "Ver prévia", primary: true,
          onClick: (back, closeModal) => {
            newName = back.querySelector("#v08-rename-input").value.trim();
            if (!/^[A-Za-z_$][\w$]*$/.test(newName)) { toast("Use um nome válido (letra, _ ou $, sem espaços).", true); return false; }
            closeModal("ok");
          } }],
        onMount: (back) => { back.querySelector("#v08-rename-input").value = symbol; },
      });
      if (answer !== "ok" || !newName || newName === symbol) return;
      showPanel(`Renomear ${symbol} para ${newName}`, "pen", loadingHtml("Montando a prévia…"));
      try {
        const r = await api("/api/v08/editor/rename/preview", { symbol, newName });
        const files = Array.isArray(r.files) ? r.files : [];
        if (!files.length) {
          showPanel(`Renomear ${symbol}`, "pen", `<p class="v08-hint" style="margin:0">Nada pra renomear: "${esc(symbol)}" não aparece no projeto.</p>`);
          return;
        }
        showPanel(`Renomear ${symbol} para ${newName}`, "pen", `
          <p class="v08-hint" style="margin:0">${files.length} arquivo(s) seriam alterados. Confira e confirme:</p>
          ${files.map((f) => `<details style="margin-top:8px"><summary style="cursor:pointer;color:var(--muted);font-size:13px">
            <b style="color:var(--text)">${esc(f.path)}</b> · ${esc(f.count ?? "?")} ocorrência(s)</summary>
            ${f.diff ? `<pre class="v08-pre"></pre>` : ""}</details>`).join("")}
          <div class="v08-row" style="margin-top:14px">
            <button type="button" class="v08-btn primary small" data-act="apply-rename">${ic("check", "sm")}<span>Aplicar renomeação</span></button>
            <button type="button" class="v08-btn small" data-act="cancel-rename">Cancelar</button>
          </div>`,
          (bodyEl) => {
            bodyEl.querySelectorAll("pre").forEach((pre, i) => {
              const withDiff = files.filter((f) => f.diff);
              if (withDiff[i]) paintDiff(pre, withDiff[i].diff);
            });
            bodyEl.querySelector('[data-act="cancel-rename"]').onclick = () => panel.classList.add("hidden");
            bodyEl.querySelector('[data-act="apply-rename"]').onclick = async (e) => {
              const btn = e.currentTarget;
              const ok = await confirmModal("Aplicar a renomeação?",
                `"${symbol}" vira "${newName}" em ${files.length} arquivo(s).`, "Renomear de verdade");
              if (!ok) return;
              busy(btn, true, "Renomeando…");
              try {
                await api("/api/v08/editor/rename/apply", { symbol, newName, confirm: true });
                toast(`Renomeado: ${symbol} virou ${newName}. Recarregue os arquivos abertos pra ver.`);
                panel.classList.add("hidden");
              } catch (err) { toast(errMsg(err), true); }
              busy(btn, false);
            };
          });
      } catch (e) { showPanel("Renomear", "pen", errorHtml(e)); }
    }
    async function formatFile(btn) {
      const path = currentPath();
      if (!path) { toast("Abra um arquivo pra formatar.", true); return; }
      busy(btn, true, "Formatando…");
      try {
        const r = await api("/api/v08/editor/format", { path, content: ta.value });
        if (typeof r.content === "string" && r.content !== ta.value) {
          const pos = ta.selectionStart || 0;
          ta.value = r.content;
          ta.setSelectionRange(Math.min(pos, ta.value.length), Math.min(pos, ta.value.length));
          ta.dispatchEvent(new Event("input", { bubbles: true }));
          toast(`Formatado${r.formatter ? " com " + r.formatter : ""}. Confira e salve com Ctrl+S.`);
        } else {
          toast("Já estava formatado" + (r.formatter ? " (" + r.formatter + ")" : "") + ".");
        }
      } catch (e) { toast(errMsg(e), true); }
      busy(btn, false);
    }
    function applyDiagMarkers() {
      const gutter = $("ide-gutter");
      if (!gutter) return;
      [...gutter.children].forEach((lineEl) => lineEl.classList.remove("v08-diag-line-error", "v08-diag-line-warning"));
      E.diagItems.forEach((item) => {
        const lineEl = gutter.children[(Number(item.line) || 1) - 1];
        if (!lineEl) return;
        const sev = String(item.severity || "").toLowerCase();
        lineEl.classList.add(sev === "error" ? "v08-diag-line-error" : "v08-diag-line-warning");
        lineEl.title = item.message || "";
      });
    }
    async function runDiagnostics(runTools) {
      const path = currentPath();
      if (!path) { toast("Abra um arquivo pra diagnosticar.", true); return; }
      if (runTools) {
        const ok = await confirmModal("Rodar as ferramentas de diagnóstico?",
          "Isso executa o compilador/linter do projeto neste computador pra analisar o arquivo. Continuar?",
          "Rodar ferramentas");
        if (!ok) return;
      }
      showPanel("Diagnósticos", "bug", loadingHtml(runTools ? "Rodando as ferramentas…" : "Analisando o arquivo…"));
      try {
        const r = await api("/api/v08/editor/diagnostics", { path, content: ta.value, runTools: !!runTools });
        E.diagItems = Array.isArray(r.items) ? r.items : [];
        applyDiagMarkers();
        const listHtml = E.diagItems.length ? E.diagItems.map((item, i) => `
          <button type="button" class="v08-diag" data-diag="${i}">
            <span class="sev ${esc(String(item.severity || "info").toLowerCase())}">${esc(item.severity || "info")}</span>
            <span class="msg"><b style="color:var(--text)">${esc(item.line || 1)}:${esc(item.col || 1)}</b> ${esc(item.message || "")}</span>
            ${item.source ? `<span class="src">${esc(item.source)}</span>` : ""}
          </button>`).join("")
          : `<p class="v08-hint" style="margin:0">Nenhum problema encontrado neste arquivo.</p>`;
        showPanel("Diagnósticos", "bug", `
          ${r.note ? `<div class="v08-note" style="margin-bottom:12px">${ic("info")}<span>${esc(r.note)}</span></div>` : ""}
          ${listHtml}
          <div class="v08-row" style="margin-top:14px">
            <button type="button" class="v08-btn small" data-act="diag-again">${ic("refresh", "sm")}<span>Analisar de novo</span></button>
            <button type="button" class="v08-btn small" data-act="diag-tools">${ic("bug", "sm")}<span>Rodar ferramentas (compilador/linter)</span></button>
          </div>
          <p class="v08-hint">Clique num problema pra pular pra linha. A linha também fica sublinhada no número dela, do lado esquerdo.</p>`,
          (bodyEl) => {
            bodyEl.querySelectorAll("[data-diag]").forEach((btn) => {
              btn.onclick = () => {
                const item = E.diagItems[Number(btn.dataset.diag)];
                if (item) gotoLine(item.line, item.col);
              };
            });
            bodyEl.querySelector('[data-act="diag-again"]').onclick = () => runDiagnostics(false);
            bodyEl.querySelector('[data-act="diag-tools"]').onclick = () => runDiagnostics(true);
          });
      } catch (e) { showPanel("Diagnósticos", "bug", errorHtml(e)); }
    }
    function searchReplacePanel() {
      showPanel("Buscar e substituir no projeto", "swap", `
        <div class="v08-form-grid">
          <div><label class="v08-label" for="v08-sr-query">Buscar</label>
            <input class="v08-input" id="v08-sr-query" type="text" autocomplete="off" placeholder="texto ou nome"></div>
          <div><label class="v08-label" for="v08-sr-replacement">Substituir por</label>
            <input class="v08-input" id="v08-sr-replacement" type="text" autocomplete="off" placeholder="texto novo"></div>
        </div>
        <div class="v08-row" style="margin-top:14px">
          <button type="button" class="v08-btn small primary" data-act="sr-preview">${ic("search", "sm")}<span>Ver prévia</span></button>
        </div>
        <div data-role="sr-results" style="margin-top:12px"></div>`,
        (bodyEl) => {
          const queryInput = bodyEl.querySelector("#v08-sr-query");
          const replInput = bodyEl.querySelector("#v08-sr-replacement");
          const resultsBox = bodyEl.querySelector('[data-role="sr-results"]');
          const selected = ta.value.slice(ta.selectionStart || 0, ta.selectionEnd || 0).trim();
          if (selected && selected.length <= 80 && !selected.includes("\n")) queryInput.value = selected;
          queryInput.focus();
          bodyEl.querySelector('[data-act="sr-preview"]').onclick = async (e) => {
            const query = queryInput.value;
            const replacement = replInput.value;
            if (!query) { toast("Escreva o que buscar.", true); queryInput.focus(); return; }
            busy(e.currentTarget, true, "Buscando…");
            resultsBox.innerHTML = loadingHtml("Procurando no projeto…");
            try {
              const r = await api("/api/v08/editor/search-replace/preview", { query, replacement });
              const files = Array.isArray(r.files) ? r.files : [];
              if (!files.length) {
                resultsBox.innerHTML = `<p class="v08-hint" style="margin:0">Nada encontrado pra “${esc(query)}” no projeto.</p>`;
                return;
              }
              const total = files.reduce((sum, f) => sum + (Number(f.count) || 0), 0);
              resultsBox.innerHTML = `
                <p class="v08-hint" style="margin:0">${total} ocorrência(s) em ${files.length} arquivo(s):</p>
                ${files.map((f) => `<div class="v08-loc" style="cursor:default"><b>${esc(f.path)}</b><span>${esc(f.count ?? "?")} ocorrência(s)</span></div>`).join("")}
                <div class="v08-row" style="margin-top:12px">
                  <button type="button" class="v08-btn small primary" data-act="sr-apply">${ic("swap", "sm")}<span>Substituir em tudo</span></button>
                </div>`;
              resultsBox.querySelector('[data-act="sr-apply"]').onclick = async (ev) => {
                const ok = await confirmModal("Substituir no projeto inteiro?",
                  `“${query}” vira “${replacement}” em ${files.length} arquivo(s), ${total} ocorrência(s).`, "Substituir de verdade");
                if (!ok) return;
                busy(ev.currentTarget, true, "Substituindo…");
                try {
                  await api("/api/v08/editor/search-replace/apply", { query, replacement, confirm: true });
                  toast("Substituição feita no projeto. Recarregue os arquivos abertos pra ver.");
                  panel.classList.add("hidden");
                } catch (err) { toast(errMsg(err), true); }
                busy(ev.currentTarget, false);
              };
            } catch (err) { resultsBox.innerHTML = errorHtml(err); }
            busy(e.currentTarget, false);
          };
        });
    }

    /* minimapa simples e clicável */
    const minimap = document.createElement("canvas");
    minimap.className = "v08-minimap";
    minimap.title = "Minimapa — clique pra pular no arquivo";
    minimap.setAttribute("aria-hidden", "true");
    editorBox.appendChild(minimap);
    let minimapOn = true;
    const drawMinimap = () => {
      if (!minimapOn || minimap.offsetParent === null && window.innerWidth <= 820) return;
      const rect = editorBox.getBoundingClientRect();
      const w = 66, h = Math.max(60, rect.height);
      const dpr = Math.min(2, window.devicePixelRatio || 1);
      minimap.width = w * dpr; minimap.height = h * dpr;
      minimap.style.height = h + "px";
      const ctx = minimap.getContext("2d");
      if (!ctx) return;
      ctx.scale(dpr, dpr);
      const styles = getComputedStyle(document.documentElement);
      ctx.fillStyle = styles.getPropertyValue("--panel").trim() || "#141414";
      ctx.fillRect(0, 0, w, h);
      const lines = ta.value.split("\n");
      const lineH = Math.max(1.4, Math.min(4, h / Math.max(1, lines.length)));
      ctx.fillStyle = styles.getPropertyValue("--muted").trim() || "#9a9a9a";
      lines.forEach((line, i) => {
        const trimmed = line.trim();
        if (!trimmed) return;
        const indent = Math.min(18, (line.length - line.trimStart().length) * 1.6);
        const width = Math.max(4, Math.min(w - indent - 6, trimmed.length * 1.1));
        ctx.globalAlpha = 0.55;
        ctx.fillRect(4 + indent, i * lineH, width, Math.max(1, lineH - 0.7));
      });
      ctx.globalAlpha = 1;
      const totalH = Math.max(ta.scrollHeight, 1);
      const viewTop = (ta.scrollTop / totalH) * h;
      const viewH = Math.max(14, (ta.clientHeight / totalH) * h);
      ctx.strokeStyle = styles.getPropertyValue("--accent").trim() || "#fff";
      ctx.globalAlpha = 0.75;
      ctx.strokeRect(1.5, viewTop + 0.5, w - 3, viewH);
      ctx.globalAlpha = 1;
    };
    let minimapTimer = null;
    const scheduleMinimap = () => { clearTimeout(minimapTimer); minimapTimer = setTimeout(drawMinimap, 120); };
    minimap.addEventListener("pointerdown", (e) => {
      const rect = minimap.getBoundingClientRect();
      const ratio = Math.max(0, Math.min(1, (e.clientY - rect.top) / Math.max(1, rect.height)));
      ta.scrollTop = ratio * ta.scrollHeight - ta.clientHeight / 2;
      ta.dispatchEvent(new Event("scroll"));
      drawMinimap();
    });
    ta.addEventListener("input", scheduleMinimap);
    ta.addEventListener("scroll", scheduleMinimap);
    window.addEventListener("resize", scheduleMinimap);
    scheduleMinimap();

    /* autocomplete */
    const closeComplete = () => { E.completeBox?.remove(); E.completeBox = null; E.items = []; };
    const paintComplete = () => {
      if (!E.completeBox) return;
      E.completeBox.querySelectorAll(".v08-complete-item").forEach((item, i) => {
        item.classList.toggle("sel", i === E.sel);
        if (i === E.sel) item.scrollIntoView({ block: "nearest" });
      });
    };
    const acceptComplete = () => {
      const item = E.items[E.sel];
      if (!item) return false;
      const insert = String(item.insert || item.label || "");
      const pos = ta.selectionStart || 0;
      ta.setRangeText(insert, E.prefixStart, pos, "end");
      closeComplete();
      ta.dispatchEvent(new Event("input", { bubbles: true }));
      ta.focus();
      return true;
    };
    const showComplete = (items, prefixStart) => {
      closeComplete();
      if (!items.length) return;
      E.items = items.slice(0, 30); E.sel = 0; E.prefixStart = prefixStart;
      const box = document.createElement("div");
      box.className = "v08-complete";
      box.setAttribute("role", "listbox");
      box.setAttribute("aria-label", "Sugestões de código");
      box.innerHTML = E.items.map((item, i) => `
        <button type="button" class="v08-complete-item${i === 0 ? " sel" : ""}" data-idx="${i}" role="option">
          <b>${esc(item.label || "")}</b><span>${esc(item.detail || "")}</span>
          ${item.kind ? `<span class="kind">${esc(item.kind)}</span>` : ""}
        </button>`).join("");
      const before = ta.value.slice(0, ta.selectionStart || 0);
      const lineIdx = before.split("\n").length - 1;
      const colIdx = before.length - (before.lastIndexOf("\n") + 1);
      const editorRect = editorBox.getBoundingClientRect();
      const top = 14 + (lineIdx + 1) * 20 - ta.scrollTop;
      const left = 52 + 16 + colIdx * 7.8 - ta.scrollLeft;
      box.style.top = Math.max(6, Math.min(top, Math.max(6, editorRect.height - 180))) + "px";
      box.style.left = Math.max(6, Math.min(left, Math.max(6, editorRect.width - 396))) + "px";
      box.querySelectorAll("[data-idx]").forEach((btn) => {
        btn.addEventListener("mousedown", (e) => {
          e.preventDefault();
          E.sel = Number(btn.dataset.idx);
          acceptComplete();
        });
      });
      editorBox.appendChild(box);
      E.completeBox = box;
    };
    const requestComplete = async (force) => {
      const pos = ta.selectionStart || 0;
      const before = ta.value.slice(0, pos);
      const match = before.match(/[A-Za-z_$][\w$]*$/);
      const prefix = match ? match[0] : "";
      if (!force && prefix.length < 2 && !before.endsWith(".")) { closeComplete(); return; }
      try {
        const r = await api("/api/v08/editor/complete", { path: currentPath(), content: ta.value, prefix });
        if ((ta.selectionStart || 0) !== pos) return; // cursor já andou
        showComplete(Array.isArray(r.suggestions) ? r.suggestions : [], pos - prefix.length);
      } catch { closeComplete(); /* autocomplete é bônus: 404 não pode travar a digitação */ }
    };
    ta.addEventListener("input", () => {
      paintCrumbs();
      clearTimeout(E.completeTimer);
      E.completeTimer = setTimeout(() => requestComplete(false), 350);
    });
    ta.addEventListener("blur", () => setTimeout(closeComplete, 180));
    ta.addEventListener("keydown", (e) => {
      if (E.completeBox) {
        if (e.key === "ArrowDown") { e.preventDefault(); e.stopPropagation(); E.sel = Math.min(E.items.length - 1, E.sel + 1); paintComplete(); return; }
        if (e.key === "ArrowUp") { e.preventDefault(); e.stopPropagation(); E.sel = Math.max(0, E.sel - 1); paintComplete(); return; }
        if (e.key === "Enter" || e.key === "Tab") { e.preventDefault(); e.stopPropagation(); acceptComplete(); return; }
        if (e.key === "Escape") { e.preventDefault(); e.stopPropagation(); closeComplete(); return; }
      }
      if ((e.ctrlKey || e.metaKey) && e.code === "Space") { e.preventDefault(); e.stopPropagation(); requestComplete(true); return; }
      if (e.key === "F12" && e.shiftKey) { e.preventDefault(); e.stopPropagation(); goReferences(); return; }
      if (e.key === "F12") { e.preventDefault(); e.stopPropagation(); goDefinition(); return; }
      if (e.key === "F2") { e.preventDefault(); e.stopPropagation(); renameSymbol(); }
    }, true);

    tools.querySelectorAll("[data-tool]").forEach((btn) => {
      btn.onclick = () => {
        const tool = btn.dataset.tool;
        if (tool === "format") formatFile(btn);
        else if (tool === "definition") goDefinition();
        else if (tool === "references") goReferences();
        else if (tool === "rename") renameSymbol();
        else if (tool === "diagnostics") runDiagnostics(false);
        else if (tool === "search-replace") searchReplacePanel();
        else if (tool === "minimap") {
          minimapOn = !minimapOn;
          minimap.classList.toggle("hidden", !minimapOn);
          btn.classList.toggle("active", minimapOn);
          if (minimapOn) drawMinimap();
        }
      };
    });
  }
  function watchIde() {
    const check = () => { const ta = $("ide-textarea"); if (ta) augmentEditor(ta); };
    check();
    if (window.MutationObserver) {
      let scheduled = false;
      new MutationObserver(() => {
        if (scheduled) return;
        scheduled = true;
        requestAnimationFrame(() => { scheduled = false; check(); });
      }).observe(document.body, { childList: true, subtree: true });
    }
  }

  /* ---------------- início ---------------- */
  function init() {
    paintSidebar();
    paintMicFab();
    initTheme();
    watchIde();
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", init);
  else init();

  window.fcV08 = {
    open, close, applyTheme, normalizeTheme, grayscaleColor,
    refreshState,
    voiceCommand: startVoiceCommand,
    runVoiceCommand,
    get activeTheme() { return S.activeTheme; },
    get callActive() { return call.active; },
  };
})();
