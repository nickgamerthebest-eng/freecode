/* FreeCode v0.9.7 — arvorezinha PIXELADA em cima da textbox (pedido do Nick).
   Pixel art de verdade: grade 20x17 de rects, shape-rendering crispEdges,
   sentada na borda superior da caixa. Ao digitar some; vazia, volta. */
(function () {
  "use strict";
  var TREE =
    '<svg class="fc-pixel-tree" viewBox="0 0 20 17" shape-rendering="crispEdges" aria-hidden="true" focusable="false">' +
    '<rect x="6" y="0" width="2" height="1" fill="#67cc7a"/><rect x="8" y="0" width="2" height="1" fill="#35a854"/><rect x="4" y="1" width="2" height="1" fill="#67cc7a"/><rect x="6" y="1" width="4" height="1" fill="#35a854"/><rect x="10" y="1" width="2" height="1" fill="#1f7a3d"/><rect x="3" y="2" width="1" height="1" fill="#67cc7a"/><rect x="4" y="2" width="2" height="1" fill="#35a854"/><rect x="6" y="2" width="1" height="1" fill="#e5484d"/><rect x="7" y="2" width="4" height="1" fill="#35a854"/><rect x="11" y="2" width="2" height="1" fill="#1f7a3d"/><rect x="2" y="3" width="1" height="1" fill="#67cc7a"/><rect x="3" y="3" width="6" height="1" fill="#35a854"/><rect x="9" y="3" width="1" height="1" fill="#facc15"/><rect x="10" y="3" width="2" height="1" fill="#35a854"/><rect x="12" y="3" width="2" height="1" fill="#1f7a3d"/><rect x="2" y="4" width="2" height="1" fill="#35a854"/><rect x="4" y="4" width="1" height="1" fill="#f59e0b"/><rect x="5" y="4" width="8" height="1" fill="#35a854"/><rect x="13" y="4" width="2" height="1" fill="#1f7a3d"/><rect x="1" y="5" width="8" height="1" fill="#35a854"/><rect x="9" y="5" width="1" height="1" fill="#ec4899"/><rect x="10" y="5" width="3" height="1" fill="#35a854"/><rect x="13" y="5" width="2" height="1" fill="#1f7a3d"/><rect x="1" y="6" width="1" height="1" fill="#1f7a3d"/><rect x="2" y="6" width="2" height="1" fill="#35a854"/><rect x="4" y="6" width="1" height="1" fill="#facc15"/><rect x="5" y="6" width="8" height="1" fill="#35a854"/><rect x="13" y="6" width="1" height="1" fill="#1f7a3d"/><rect x="2" y="7" width="1" height="1" fill="#1f7a3d"/><rect x="3" y="7" width="5" height="1" fill="#35a854"/><rect x="8" y="7" width="1" height="1" fill="#e5484d"/><rect x="9" y="7" width="3" height="1" fill="#35a854"/><rect x="12" y="7" width="2" height="1" fill="#1f7a3d"/><rect x="3" y="8" width="2" height="1" fill="#1f7a3d"/><rect x="5" y="8" width="6" height="1" fill="#35a854"/><rect x="11" y="8" width="2" height="1" fill="#1f7a3d"/><rect x="4" y="9" width="3" height="1" fill="#1f7a3d"/><rect x="7" y="9" width="2" height="1" fill="#35a854"/><rect x="9" y="9" width="2" height="1" fill="#1f7a3d"/><rect x="2" y="10" width="1" height="1" fill="#8a5a33"/><rect x="6" y="10" width="2" height="1" fill="#8a5a33"/><rect x="12" y="10" width="1" height="1" fill="#8a5a33"/><rect x="4" y="11" width="6" height="1" fill="#8a5a33"/><rect x="6" y="12" width="2" height="1" fill="#8a5a33"/><rect x="6" y="13" width="1" height="1" fill="#8a5a33"/><rect x="7" y="13" width="1" height="1" fill="#6b4226"/><rect x="5" y="14" width="3" height="1" fill="#8a5a33"/><rect x="8" y="14" width="1" height="1" fill="#6b4226"/><rect x="3" y="15" width="8" height="1" fill="#35a854"/><rect x="2" y="16" width="1" height="1" fill="#35a854"/><rect x="3" y="16" width="1" height="1" fill="#43b75d"/><rect x="4" y="16" width="2" height="1" fill="#35a854"/><rect x="6" y="16" width="1" height="1" fill="#43b75d"/><rect x="7" y="16" width="2" height="1" fill="#35a854"/><rect x="9" y="16" width="1" height="1" fill="#43b75d"/><rect x="10" y="16" width="1" height="1" fill="#35a854"/>' +
    '<g class="fc-bird">BIRD <rect x="15" y="1" width="2" height="1" fill="#38bdf8"/><rect x="14" y="2" width="1" height="1" fill="#38bdf8"/><rect x="15" y="2" width="1" height="1" fill="#10233b"/><rect x="16" y="2" width="2" height="1" fill="#38bdf8"/><rect x="18" y="2" width="1" height="1" fill="#f59e0b"/><rect x="15" y="3" width="3" height="1" fill="#38bdf8"/></g>' +
    '<rect class="fc-fall-leaf" x="3" y="7" width="1" height="1" fill="#7ed491"/>' +
    "</svg>" +
    '<span class="fc-burst" aria-hidden="true"><i></i><i></i><i></i><i></i></span>';
  function start() {
    var composer = document.getElementById("composer");
    var input = document.getElementById("input");
    if (!composer || !input || composer.querySelector(".fc-tree")) return;
    var tree = document.createElement("div");
    tree.className = "fc-tree fc-tree-pixel";
    tree.setAttribute("aria-hidden", "true");
    tree.innerHTML = TREE;
    composer.appendChild(tree);
    var visible = null;
    function sync() {
      var show = input.value.length === 0;
      if (show === visible) return;
      var first = visible === null;
      visible = show;
      composer.classList.toggle("fc-tree-on", show);
      if (first) { tree.classList.toggle("fc-tree-hide", !show); return; }
      /* despedida animada: balança, encolhe em passinhos e desce pra caixa;
         volta crescendo com elástico. Classes removidas no fim. */
      tree.classList.remove("fc-tree-leaving", "fc-tree-returning");
      void tree.offsetWidth;
      if (!show) {
        tree.classList.remove("fc-tree-hide");
        tree.classList.add("fc-tree-leaving");
        setTimeout(function () {
          if (!visible) tree.classList.add("fc-tree-hide");
          tree.classList.remove("fc-tree-leaving");
        }, 900);
      } else {
        tree.classList.remove("fc-tree-hide");
        tree.classList.add("fc-tree-returning");
        setTimeout(function () { tree.classList.remove("fc-tree-returning"); }, 850);
      }
    }
    input.addEventListener("input", sync);
    input.addEventListener("paste", function () { setTimeout(sync, 0); });
    setInterval(sync, 150);
    window.fcTreeSync = sync;
    sync();
  }
  if (document.readyState === "loading") document.addEventListener("DOMContentLoaded", start);
  else start();
})();
