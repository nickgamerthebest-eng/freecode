/* FreeCode v0.9.4 — pontinhos animados com patinha discreta ao lado,
   entrada suave de telas. Os 3 pontinhos são os protagonistas. */
(function () {
  "use strict";
  var PAW = '<svg class="fc-paw" viewBox="0 0 24 24" aria-hidden="true">' +
    '<ellipse cx="12" cy="15.5" rx="5.2" ry="4.4"/>' +
    '<circle cx="4.6" cy="10.5" r="2.1"/><circle cx="8.6" cy="6.8" r="2.3"/>' +
    '<circle cx="13.4" cy="6.2" r="2.3"/><circle cx="17.8" cy="9" r="2.1"/></svg>';
  window.fcDotsHTML = function (label) {
    return PAW + (label ? '<span class="fc-thinking-label"></span>' : "") +
      '<span class="dots fc-dots" aria-hidden="true"><i></i><i></i><i></i></span>';
  };
  window.fcThinkingEl = function (label) {
    var el = document.createElement("div");
    el.className = "thinking fc-thinking";
    el.setAttribute("role", "status");
    el.innerHTML = window.fcDotsHTML(label);
    if (label) el.querySelector(".fc-thinking-label").textContent = label;
    return el;
  };
  function enhance(root) {
    (root || document).querySelectorAll(".thinking:not(.fc-thinking)").forEach(function (el) {
      el.classList.add("fc-thinking");
      var dots = el.querySelector(".dots");
      if (dots) dots.classList.add("fc-dots");
      if (!el.querySelector(".fc-paw")) el.insertAdjacentHTML("afterbegin", PAW);
      var label = el.querySelector("span:not(.dots)");
      if (label) label.classList.add("fc-thinking-label");
    });
    /* IDE: "Pensando…" vira pontinhos animados */
    (root || document).querySelectorAll(".ide-chat-msg.info").forEach(function (el) {
      if (el.dataset.fcDots || !/Pensando/.test(el.textContent)) return;
      el.dataset.fcDots = "1";
      var label = el.textContent.trim();
      el.textContent = "";
      el.appendChild(window.fcThinkingEl(label));
    });
  }
  var queued = false;
  var obs = new MutationObserver(function (muts) {
    /* entrada uma vez só: sem a trava, remover fc-enter disparava o
       observer de novo e a animação reiniciava pra sempre (CPU/GPU). */
    function enterOnce(el) {
      if (el.dataset.fcEntering) return;
      el.dataset.fcEntering = "1";
      el.classList.add("fc-enter");
      setTimeout(function () {
        el.classList.remove("fc-enter");
        setTimeout(function () { delete el.dataset.fcEntering; }, 80);
      }, 420);
    }
    muts.forEach(function (m) {
      m.addedNodes.forEach(function (n) {
        if (n.nodeType !== 1) return;
        if (n.classList && (n.classList.contains("studio-view") || n.classList.contains("msg")))
          enterOnce(n);
      });
      if (m.type === "attributes" && m.target.classList &&
          m.target.classList.contains("studio-view") &&
          !m.target.classList.contains("hidden") &&
          (m.oldValue || "").split(/\s+/).includes("hidden"))
        enterOnce(m.target);
    });
    if (queued) return;
    queued = true;
    requestAnimationFrame(function () { queued = false; enhance(document); });
  });
  function start() {
    enhance(document);
    obs.observe(document.body, { childList: true, subtree: true,
      attributes: true, attributeFilter: ["class"], attributeOldValue: true });
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
