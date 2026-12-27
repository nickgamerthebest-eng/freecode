/* FreeCode v1.3.1-beta — motor das animações novas.
   Entrada de telas, cartões escalonados, indicador deslizante da
   sidebar, enviar pulsando, ripple nos botões e números contando
   (medidor Infinity). Tudo leve: transform/opacity, observadores com
   teto, e nada anima com body.no-anim ou prefers-reduced-motion. */
(function () {
  "use strict";
  var reduced = window.matchMedia("(prefers-reduced-motion: reduce)");
  function off() {
    return reduced.matches || document.body.classList.contains("no-anim");
  }

  /* ---------- entrada de telas/abas ---------- */
  var VIEW_SEL = "#stage,#empresa,.studio-view,.overlay,.v12-back,.v13-back," +
    ".p2-back,#terminal-panel";
  function viewIn(el) {
    if (off() || !el || el.classList.contains("hidden")) return;
    var panel = el.querySelector(
      ".v12-panel,.v13-panel,.setup-card,.settings-card,.p2-panel");
    var target = panel || el;
    target.classList.remove("fc131-view-in", "fc131-panel-in");
    void target.offsetWidth;
    target.classList.add(panel ? "fc131-panel-in" : "fc131-view-in");
    target.addEventListener("animationend", function () {
      target.classList.remove("fc131-view-in", "fc131-panel-in");
    }, { once: true });
  }
  function watchViews() {
    document.querySelectorAll(VIEW_SEL).forEach(function (el) {
      var wasHidden = el.classList.contains("hidden");
      new MutationObserver(function () {
        var hidden = el.classList.contains("hidden");
        if (wasHidden && !hidden) { viewIn(el); stagger(el); countUps(el); }
        wasHidden = hidden;
      }).observe(el, { attributes: true, attributeFilter: ["class"] });
    });
    /* painéis criados na hora (Infinity/Jogo/Vídeo/loja) */
    new MutationObserver(function (records) {
      records.forEach(function (r) {
        r.addedNodes.forEach(function (n) {
          if (n.nodeType !== 1) return;
          if (n.matches && n.matches(".v12-back,.v13-back,.p2-back,.overlay")) {
            viewIn(n); stagger(n); countUps(n);
          }
        });
      });
    }).observe(document.body, { childList: true });
  }

  /* ---------- cartões escalonados (teto: 18, atraso máx 420ms) ---------- */
  var CARD_SEL = ".v13-card,.v13-kind,.v12-card,.v12-meter,.st-card," +
    ".v10-card,.v11-card,.v11-choice,.v08-card,.studio-card,.p2-card," +
    ".mem-note,.v13-flow,.v13-job";
  var seenCards = new WeakSet();
  function stagger(root) {
    if (off() || !root || !root.querySelectorAll) return;
    var list = root.querySelectorAll(CARD_SEL);
    var fresh = 0;
    list.forEach(function (el) {
      if (seenCards.has(el) || fresh >= 18) return;
      seenCards.add(el);
      el.style.setProperty("--fc131-delay", Math.min(fresh, 10) * 42 + "ms");
      fresh++;
      el.classList.add("fc131-card-in");
      el.addEventListener("animationend", function () {
        el.classList.remove("fc131-card-in");
        el.style.removeProperty("--fc131-delay");
      }, { once: true });
    });
  }

  /* ---------- indicador ativo deslizando na sidebar ---------- */
  var pill = null;
  function movePill() {
    var sb = document.getElementById("sidebar");
    if (!sb) return;
    if (!pill) {
      pill = document.createElement("div");
      pill.id = "fc131-nav-pill";
      pill.setAttribute("aria-hidden", "true");
      sb.appendChild(pill);
    }
    var active = sb.querySelector(".side-btn.active,.session.active");
    if (!active || document.getElementById("app") &&
        document.getElementById("app").classList.contains("sidebar-hidden")) {
      pill.classList.remove("on");
      return;
    }
    var h = Math.max(18, active.offsetHeight * 0.6);
    var y = active.offsetTop + (active.offsetHeight - h) / 2;
    pill.style.height = h + "px";
    pill.style.transform = "translateY(" + y + "px)";
    pill.classList.add("on");
  }
  function watchSidebar() {
    var sb = document.getElementById("sidebar");
    if (!sb) return;
    var queued = false;
    function queue() {
      if (queued) return;
      queued = true;
      requestAnimationFrame(function () { queued = false; movePill(); });
    }
    new MutationObserver(queue).observe(sb, {
      attributes: true, attributeFilter: ["class"], subtree: true,
      childList: true
    });
    sb.addEventListener("click", function () { setTimeout(queue, 30); });
    window.addEventListener("resize", queue);
    var app = document.getElementById("app");
    if (app) new MutationObserver(queue).observe(app,
      { attributes: true, attributeFilter: ["class"] });
    queue();
    setTimeout(queue, 600);
  }

  /* ---------- enviar pulsando quando tem texto ---------- */
  function watchComposer() {
    var input = document.getElementById("input");
    var send = document.getElementById("send-btn");
    if (!input || !send) return;
    function sync() {
      send.classList.toggle("fc131-ready",
        !off() && input.value.trim().length > 0);
    }
    input.addEventListener("input", sync);
    input.addEventListener("keyup", sync);
    new MutationObserver(sync).observe(document.body,
      { attributes: true, attributeFilter: ["class"] });
    sync();
  }

  /* ---------- ripple discreto nos botões ---------- */
  function watchRipple() {
    document.addEventListener("pointerdown", function (e) {
      if (off()) return;
      var btn = e.target.closest && e.target.closest(
        ".btn-primary,.btn-allow,.v13-btn,.chip,.pill,.side-btn,.session," +
        ".st-btn,.icon-btn,#send-btn");
      if (!btn || btn.disabled) return;
      var rect = btn.getBoundingClientRect();
      if (!rect.width) return;
      var size = Math.max(rect.width, rect.height) * 1.6;
      var r = document.createElement("span");
      r.className = "fc131-ripple";
      r.style.width = r.style.height = size + "px";
      r.style.left = (e.clientX - rect.left - size / 2) + "px";
      r.style.top = (e.clientY - rect.top - size / 2) + "px";
      var prevOverflow = btn.style.overflow;
      btn.style.overflow = "hidden";
      btn.appendChild(r);
      setTimeout(function () {
        r.remove();
        btn.style.overflow = prevOverflow;
      }, 600);
    }, { passive: true });
  }

  /* ---------- números contando (medidor Infinity e contagens) ---------- */
  var counted = new WeakSet();
  function countUps(root) {
    if (off() || !root || !root.querySelectorAll) return;
    root.querySelectorAll(".v12-meter-main b,.v12-counts b,.v12-stats b")
      .forEach(function (el) {
        if (counted.has(el)) return;
        var node = null;
        el.childNodes.forEach(function (n) {
          if (!node && n.nodeType === 3 && /\d/.test(n.textContent)) node = n;
        });
        if (!node) return;
        var m = node.textContent.match(/^(\D*)(\d[\d.]*)(.*)$/);
        if (!m) return;
        var target = parseInt(m[2].replace(/\./g, ""), 10);
        if (!isFinite(target) || target <= 0 || target > 100000) return;
        counted.add(el);
        var prefix = m[1], suffix = m[3], original = node.textContent;
        var start = null, dur = 750;
        function frame(ts) {
          if (!start) start = ts;
          var p = Math.min(1, (ts - start) / dur);
          var eased = 1 - Math.pow(1 - p, 3);
          var val = Math.round(target * eased);
          node.textContent = prefix +
            val.toLocaleString("pt-BR") + suffix;
          if (p < 1 && document.contains(el)) requestAnimationFrame(frame);
          else node.textContent = original;
        }
        requestAnimationFrame(frame);
      });
  }

  function start() {
    watchViews();
    watchSidebar();
    watchComposer();
    watchRipple();
    stagger(document);
    window.fcV131 = {
      version: "1.4.0", animationsOff: off, movePill: movePill,
      stagger: stagger, countUps: countUps, viewIn: viewIn
    };
  }
  if (document.readyState === "loading")
    document.addEventListener("DOMContentLoaded", start);
  else start();
})();
