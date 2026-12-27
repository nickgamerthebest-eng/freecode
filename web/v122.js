/* FreeCode v1.2.2-beta — sidebar redimensionável (arrastar a borda
   direita, duplo clique volta ao padrão; largura lembrada). A rolagem
   e o colapsar são CSS/botão existentes, corrigidos em v122.css. */
(() => {
  "use strict";
  const KEY = "freecode-sidebar-w";
  const MIN = 200, MAX = 380, DEFAULT = 248;
  const clamp = (w) => Math.max(MIN, Math.min(MAX, Math.round(w)));
  function apply(w, save) {
    const v = clamp(w);
    document.documentElement.style.setProperty("--sidebar-w", v + "px");
    if (save) { try { localStorage.setItem(KEY, String(v)); } catch {} }
    return v;
  }
  try {
    const saved = parseInt(localStorage.getItem(KEY) || "", 10);
    if (saved) apply(saved, false);
  } catch {}
  function ensure() {
    const sb = document.getElementById("sidebar");
    if (!sb || document.getElementById("sidebar-resizer")) return;
    const handle = document.createElement("div");
    handle.id = "sidebar-resizer";
    handle.title = "Arrastar pra redimensionar a barra lateral (duplo clique: padrão)";
    handle.setAttribute("role", "separator");
    handle.setAttribute("aria-orientation", "vertical");
    handle.setAttribute("aria-label", "Redimensionar barra lateral");
    sb.appendChild(handle);
    let startX = 0, startW = DEFAULT;
    handle.addEventListener("pointerdown", (e) => {
      if (window.innerWidth <= 820) return;
      startX = e.clientX;
      startW = sb.getBoundingClientRect().width;
      handle.classList.add("dragging");
      document.body.classList.add("sidebar-resizing");
      try { handle.setPointerCapture(e.pointerId); } catch {}
      e.preventDefault();
    });
    handle.addEventListener("pointermove", (e) => {
      if (!handle.classList.contains("dragging")) return;
      apply(startW + (e.clientX - startX), false);
    });
    const end = (e) => {
      if (!handle.classList.contains("dragging")) return;
      handle.classList.remove("dragging");
      document.body.classList.remove("sidebar-resizing");
      apply(sb.getBoundingClientRect().width, true);
    };
    handle.addEventListener("pointerup", end);
    handle.addEventListener("pointercancel", end);
    handle.addEventListener("dblclick", () => apply(DEFAULT, true));
  }
  if (document.readyState === "loading")
    document.addEventListener("DOMContentLoaded", ensure);
  else ensure();
  window.fcV122 = { applySidebarWidth: apply };
})();
