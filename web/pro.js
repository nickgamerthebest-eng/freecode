/* FreeCode v1.1 — camada profissional do desktop (sem a arvorezinha).
   Entrada escalonada discreta de cartões/mensagens e transição de tela.
   Respeita o interruptor de animações (body.no-anim) e o
   prefers-reduced-motion do sistema: nesses casos, nada anima. */
(function () {
  "use strict";
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  function animationsOff() {
    return reduced.matches || document.body.classList.contains("no-anim");
  }
  var SELECTOR = ".v11-card,.v10-card,.v11-choice,.msg,.tool-line," +
    ".approval,.plan-card,.session,.v08-card,.studio-card,.p2-card";
  var seen = new WeakSet();
  function enter(el, index) {
    if (seen.has(el)) return;
    seen.add(el);
    if (animationsOff()) return;
    el.style.setProperty("--pro-delay", Math.min(index, 11) * 45 + "ms");
    el.classList.add("pro-enter");
    el.addEventListener("animationend", function () {
      el.classList.remove("pro-enter");
      el.style.removeProperty("--pro-delay");
    }, { once: true });
  }
  function scan(root) {
    var list = (root || document).querySelectorAll(SELECTOR);
    var fresh = 0;
    list.forEach(function (el) {
      if (!seen.has(el)) enter(el, fresh++);
    });
  }
  var pending = false;
  function schedule(records) {
    if (pending) return;
    /* só interessa nó novo que pode ser cartão/mensagem; ignora o
       resto (canvas da Empresa, relógios, etc.) pra não pesar */
    var relevant = records.some(function (r) {
      return [...r.addedNodes].some(function (n) {
        return n.nodeType === 1 && (n.matches(SELECTOR) ||
          n.querySelector && n.querySelector(SELECTOR));
      });
    });
    if (!relevant) return;
    pending = true;
    setTimeout(function () { pending = false; scan(document); }, 90);
  }
  function start() {
    scan(document);
    new MutationObserver(schedule).observe(document.body,
      { childList: true, subtree: true });
    /* transição suave ao trocar de tela/aba (classe do #app muda) */
    var app = document.getElementById("app");
    if (app) {
      var last = app.className;
      new MutationObserver(function () {
        if (app.className === last) return;
        last = app.className;
        if (animationsOff()) return;
        var stage = document.getElementById("stage");
        if (!stage) return;
        stage.classList.remove("pro-view-in");
        void stage.offsetWidth;
        stage.classList.add("pro-view-in");
      }).observe(app, { attributes: true, attributeFilter: ["class"] });
    }
    window.fcPro = { scan: scan, animationsOff: animationsOff, version: "1.1" };
  }
  if (document.readyState === "loading")
    document.addEventListener("DOMContentLoaded", start);
  else start();
})();
