/* FreeCode v1.7.1 — organiza a tela inicial: junta os botões que cada
   versão pendurou no hero numa grade alinhada, atualiza as novidades
   pra versão atual e põe tooltip no chip do modelo. */
(() => {
  const $ = (id) => document.getElementById(id);
  const LABELS = {
    "hero-jogo-btn": "Fazer jogo: Roblox + Blender",
    "hero-show-btn": "Show de Agentes — IAs juntas",
    "hero-fabrica-btn": "Fábrica de Shorts",
    "hero-v16-btn": "Novidades v1.7: Modo Code · Subagentes · Melhorar",
  };
  function relabel(btn) {
    const label = LABELS[btn.id];
    if (!label || btn.dataset.v171) return;
    btn.dataset.v171 = "1";
    const icon = btn.querySelector("svg");
    btn.textContent = "";
    if (icon) btn.appendChild(icon);
    btn.appendChild(document.createTextNode(" " + label));
    btn.title = label;
    if (btn.id === "hero-v16-btn") {
      btn.onclick = () => {
        if (window.fcV17 && window.fcV17.open) window.fcV17.open("subagentes");
      };
    }
  }
  function organize() {
    const hero = $("hero");
    if (!hero) return false;
    let actions = hero.querySelector(".hero-actions");
    if (!actions) {
      actions = document.createElement("div");
      actions.className = "hero-actions";
      hero.appendChild(actions);
    }
    let moved = false;
    for (const btn of [...hero.querySelectorAll(":scope > button")]) {
      relabel(btn);
      actions.appendChild(btn);
      moved = true;
    }
    return actions.children.length >= 4 && !moved;
  }
  function modelTitle() {
    const btn = $("model-btn");
    if (!btn) return;
    const name = $("model-label")?.textContent?.trim() || "";
    const prov = $("model-provider")?.textContent?.trim() || "";
    btn.title = prov ? `${name} · ${prov}` : name;
  }
  function init() {
    organize();
    modelTitle();
    const mo = new MutationObserver(() => {
      if (organize()) { /* grade pronta; segue observando o modelo */ }
      modelTitle();
    });
    mo.observe(document.body, { childList: true, subtree: true, characterData: true });
    setTimeout(() => mo.disconnect(), 30000);
  }
  if (document.readyState === "loading")
    document.addEventListener("DOMContentLoaded", init);
  else init();
})();
