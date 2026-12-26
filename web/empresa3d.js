"use strict";
/* Empresa v0.9.3 — Prédio FreeCode colorido + bonecos chibi.
   Cena própria em Three.js embutido (sem CDN): prédio de escritório
   em corte lateral (recepção, andar da equipe, andares do Projeto v2
   e do Canvas, sala de reunião), elevador funcional, câmera orbitável
   e personagens articulados que são os agentes de verdade.
   O prédio e o entorno têm cor normal (pedido do Nick); o resto da
   interface continua branco/preto/cinza. Sem WebGL cai pra lista. */

const EMP2 = {
  W: 18, D: 7.4, FH: 3.55, maxChars: 24, maxFloors: 7,
  statusIcon: { fila: "○", trabalhando: "●", aguardando: "!", pronto: "✓", erro: "×", cancelado: "×", pausado: "Ⅱ" },
};
let B = null; // estado do prédio
const empOldSelect = selectEmpresaAgent;

function empHash(s) {
  let h = 2166136261;
  for (const c of String(s || "")) { h ^= c.codePointAt(0); h = Math.imul(h, 16777619); }
  return Math.abs(h >>> 0);
}
const empClamp = (v, a, b) => Math.max(a, Math.min(b, v));
const empLerp = (a, b, t) => a + (b - a) * t;
function empAngleLerp(a, b, t) {
  let d = (b - a) % (Math.PI * 2);
  if (d > Math.PI) d -= Math.PI * 2;
  if (d < -Math.PI) d += Math.PI * 2;
  return a + d * t;
}
const empIsLight = () => document.documentElement.classList.contains("theme-light");

/* ---------- fontes de agentes reais ---------- */
function empTeamAgents() {
  return (teamRun?.agents || []).map((a, i) => ({
    id: "team:" + a.id, rawId: a.id, source: "equipe", name: a.name, role: a.role || "",
    modelName: a.modelName || a.model || "—", provider: a.provider || "", model: a.model || "",
    status: a.status || "fila", detail: a.detail || "", result: a.result || "", error: a.error || "",
    room: "Equipe", idx: i,
  }));
}
function empP2Groups() {
  const runs = (B?.p2Runs || []).slice();
  const rank = (r) => (["trabalhando", "pausado", "aguardando-inicio"].includes(r.status) ? 0 : 1);
  runs.sort((a, b) => rank(a) - rank(b) || (b.createdAt || 0) - (a.createdAt || 0));
  return runs.slice(0, 3).map((run) => ({
    id: "p2:" + run.id, kind: "projeto2", title: "Projeto v2 · " + (run.name || "sem nome"),
    subtitle: run.task || "", run,
    agents: (run.slots || []).map((s, i) => ({
      id: "p2:" + run.id + ":" + s.id, rawId: s.id, source: "projeto2", runId: run.id,
      name: s.name || ("Modelo " + (i + 1)), role: s.role || s.assistant || "modelo",
      modelName: s.modelName || s.model || "—", provider: s.actualProvider || s.provider || "",
      model: s.actualModel || s.model || "", status: s.status || "fila",
      detail: s.lastMessage || s.assignment || "", result: s.result || "", error: s.error || "",
      room: s.name || "Pasta", folder: s.dir || "", idx: i,
    })),
  })).filter((g) => g.agents.length);
}
function empCanvasGroup() {
  const c = window.__fcCanvasBuilding;
  if (!c || !c.flow || !(c.flow.nodes || []).length) return null;
  const nodes = c.flow.nodes.filter((n) => !["condition", "condicao", "approval", "aprovacao"].includes(String(n.type || "").toLowerCase()));
  if (!nodes.length) return null;
  return {
    id: "canvas:" + (c.flow.id || c.flow.name || "fluxo"), kind: "canvas",
    title: "Canvas · " + (c.flow.name || "Fluxo"), subtitle: c.task || "",
    agents: nodes.map((n, i) => {
      const st = (c.nodeStatus || {})[n.id] || {};
      const status = st.kind === "done" ? "pronto" : st.kind === "error" ? "erro"
        : st.kind === "waiting" ? "aguardando" : st.kind === "running" ? "trabalhando" : "fila";
      return {
        id: "canvas:" + n.id, rawId: n.id, source: "canvas", name: n.label || ("Nó " + (i + 1)),
        role: n.role || n.type || "agente", modelName: "Canvas", provider: "", model: "",
        status, detail: st.text || n.prompt || "", result: st.kind === "done" ? (st.text || "") : "",
        error: st.kind === "error" ? (st.text || "") : "", room: "Fluxo", idx: i,
      };
    }),
  };
}
function empGroups() {
  const groups = [];
  const team = empTeamAgents();
  if (team.length) groups.push({ id: "equipe", kind: "equipe", title: "Equipe FreeCode", subtitle: teamRun?.task || "", agents: team });
  groups.push(...empP2Groups());
  const canvas = empCanvasGroup();
  if (canvas) groups.push(canvas);
  // teto de personagens: ativos primeiro, sem perder a ordem dos grupos
  let budget = EMP2.maxChars;
  for (const g of groups) {
    const sorted = g.agents.slice().sort((a, b) =>
      (a.status === "trabalhando" || a.status === "aguardando" ? 0 : 1) -
      (b.status === "trabalhando" || b.status === "aguardando" ? 0 : 1));
    const keep = new Set(sorted.slice(0, Math.max(0, budget)).map((a) => a.id));
    g.agents = g.agents.filter((a) => keep.has(a.id));
    budget -= g.agents.length;
  }
  return groups.filter((g) => g.agents.length);
}
async function empPollProjeto2() {
  if (!empresaOpen || !B || B.polling) return;
  B.polling = true;
  try {
    const r = await fetch("/api/projeto2/state", { headers: { "Content-Type": "application/json" } });
    if (r.ok) {
      const data = await r.json();
      B.p2Runs = Array.isArray(data.runs) ? data.runs : [];
      empresaSyncCharacters();
    }
  } catch { /* prédio segue com a equipe */ }
  B.polling = false;
}

/* ---------- materiais/geometrias compartilhados ---------- */
const EMP_PALETTES = {
  dark: { bg: 0x1d2b52, fog: 0x24365f, wall: 0xf6e3c5, wall2: 0xedd3ac, slab: 0xb5654d, floor: 0x9a6b4f,
    rug: 0x2a9d8f, glass: 0x8ecae6, frame: 0x264653, furn: 0x8a5a44, furn2: 0x2a9d8f, top: 0xfff3e0,
    paper: 0xffffff, ink: 0x1d3557, lamp: 0xffd166, plant: 0x2e7d32, plant2: 0x66bb6a, screen: 0x0f2a3d,
    roof: 0xa44a3f, road: 0x3a4152, grass: 0x2f6b3a, trunk: 0x6d4c41, accent: 0xe76f51, cloud: 0xdfe9f5 },
  light: { bg: 0x87ceeb, fog: 0xbfe3f5, wall: 0xfff6e9, wall2: 0xfdebd0, slab: 0xd97757, floor: 0xc08a5e,
    rug: 0x38b2a6, glass: 0xa8dadc, frame: 0x1d3557, furn: 0xa47148, furn2: 0x2a9d8f, top: 0xffffff,
    paper: 0xffffff, ink: 0x1d3557, lamp: 0xffe29a, plant: 0x43a047, plant2: 0x81c784, screen: 0x123a52,
    roof: 0xc1543c, road: 0x4a5164, grass: 0x58a05c, trunk: 0x795548, accent: 0xe76f51, cloud: 0xffffff },
};
function empMat(tone, opts = {}) {
  const key = tone + JSON.stringify(opts);
  if (!B.matCache.has(key)) {
    const m = new THREE.MeshStandardMaterial({
      color: EMP_PALETTES[B.light ? "light" : "dark"][tone] ?? tone,
      roughness: opts.rough ?? 0.85, metalness: opts.metal ?? 0.04,
      transparent: !!opts.transparent, opacity: opts.opacity ?? 1,
      emissive: opts.emissive ? new THREE.Color(opts.emissive) : new THREE.Color(0x000000),
      emissiveIntensity: opts.emissiveIntensity ?? 0,
      side: opts.double ? THREE.DoubleSide : THREE.FrontSide,
    });
    m.userData.tone = tone;
    B.matCache.set(key, m);
    B.themeMats.push(m);
  }
  return B.matCache.get(key);
}
function empGrayMat(hex, opts = {}) {
  const key = "g" + hex + JSON.stringify(opts);
  if (!B.matCache.has(key)) {
    B.matCache.set(key, new THREE.MeshStandardMaterial({
      color: hex, roughness: opts.rough ?? 0.8, metalness: 0.03,
      transparent: !!opts.transparent, opacity: opts.opacity ?? 1,
      emissive: opts.emissive ? new THREE.Color(opts.emissive) : new THREE.Color(0x000000),
      emissiveIntensity: opts.emissiveIntensity ?? 0,
      side: opts.double ? THREE.DoubleSide : THREE.FrontSide,
    }));
  }
  return B.matCache.get(key);
}
function empGeo(kind, ...args) {
  const key = kind + args.join(",");
  if (!B.geoCache.has(key)) {
    let g;
    if (kind === "box") g = new THREE.BoxGeometry(...args);
    else if (kind === "sphere") g = new THREE.SphereGeometry(args[0], args[1] || 18, args[2] || 14);
    else if (kind === "cyl") g = new THREE.CylinderGeometry(args[0], args[1], args[2], args[3] || 16);
    else if (kind === "cone") g = new THREE.ConeGeometry(args[0], args[1], args[2] || 14);
    else if (kind === "torus") g = new THREE.TorusGeometry(args[0], args[1], 10, 24, args[2] || Math.PI * 2);
    else if (kind === "plane") g = new THREE.PlaneGeometry(args[0], args[1]);
    else if (kind === "circle") g = new THREE.CircleGeometry(args[0], 28);
    B.geoCache.set(key, g);
  }
  return B.geoCache.get(key);
}
function empMesh(parent, geo, mat, x = 0, y = 0, z = 0, opts = {}) {
  const m = new THREE.Mesh(geo, mat);
  m.position.set(x, y, z);
  if (opts.rx) m.rotation.x = opts.rx;
  if (opts.ry) m.rotation.y = opts.ry;
  if (opts.rz) m.rotation.z = opts.rz;
  if (opts.scale) m.scale.set(...opts.scale);
  m.castShadow = opts.cast === true;
  m.receiveShadow = opts.receive !== false;
  if (opts.userData) Object.assign(m.userData, opts.userData);
  parent.add(m);
  return m;
}
const empBox = (p, w, h, d, tone, x, y, z, o = {}) =>
  empMesh(p, empGeo("box", w, h, d), typeof tone === "string" ? empMat(tone, o.matOpts) : empGrayMat(tone, o.matOpts), x, y, z, o);
function empTextTexture(lines, opts = {}) {
  const cv = document.createElement("canvas");
  cv.width = opts.w || 1024; cv.height = opts.h || 256;
  const draw = () => {
    const cx = cv.getContext("2d");
    cx.fillStyle = B.light ? (opts.lightBg || "#fff8ec") : (opts.darkBg || "#fff3e0");
    cx.fillRect(0, 0, cv.width, cv.height);
    cx.strokeStyle = "#1d3557"; cx.lineWidth = 10;
    cx.strokeRect(8, 8, cv.width - 16, cv.height - 16);
    cx.fillStyle = "#1d3557"; cx.textAlign = opts.align || "center";
    const x = opts.align === "left" ? 48 : cv.width / 2;
    lines.forEach((ln, i) => {
      cx.font = `${ln.weight || 800} ${ln.size || 72}px system-ui, sans-serif`;
      cx.fillStyle = ln.color || ln.gray || "#1d3557";
      cx.fillText(String(ln.text || "").slice(0, 42), x, ln.y || (110 + i * 82), cv.width - 90);
    });
  };
  draw();
  const tex = new THREE.CanvasTexture(cv);
  tex.anisotropy = 4;
  B.signRedraws.push(() => { draw(); tex.needsUpdate = true; });
  return tex;
}
function empSign(parent, lines, w, h, x, y, z, opts = {}) {
  const tex = empTextTexture(lines, opts);
  const m = new THREE.Mesh(empGeo("plane", w, h), new THREE.MeshBasicMaterial({ map: tex }));
  m.userData.noMerge = true;
  m.position.set(x, y, z);
  if (opts.ry) m.rotation.y = opts.ry;
  if (opts.userData) Object.assign(m.userData, opts.userData);
  parent.add(m);
  return m;
}
function empPatternTexture(baseGray, pattern, darkMark = true, alpha = 0.42) {
  const cv = document.createElement("canvas"); cv.width = cv.height = 128;
  const cx = cv.getContext("2d");
  cx.fillStyle = baseGray; cx.fillRect(0, 0, 128, 128);
  cx.fillStyle = darkMark ? `rgba(0,0,0,${alpha})` : `rgba(255,255,255,${alpha + 0.13})`;
  cx.strokeStyle = cx.fillStyle; cx.lineWidth = 7;
  if (pattern === 1) for (let x = -128; x < 128; x += 28) { cx.beginPath(); cx.moveTo(x, 128); cx.lineTo(x + 128, 0); cx.stroke(); }
  else if (pattern === 2) for (let y = 16; y < 128; y += 30) for (let x = 16; x < 128; x += 30) { cx.beginPath(); cx.arc(x, y, 6, 0, 7); cx.fill(); }
  else if (pattern === 3) for (let x = 0; x < 128; x += 32) cx.fillRect(x, 0, 13, 128);
  else if (pattern === 4) for (let y = 0; y < 128; y += 32) for (let x = 0; x < 128; x += 32) if (((x + y) / 32) % 2 === 0) cx.fillRect(x, y, 32, 32);
  else if (pattern === 5) { cx.fillRect(0, 52, 128, 24); cx.fillRect(52, 0, 24, 128); }
  const tex = new THREE.CanvasTexture(cv);
  tex.wrapS = tex.wrapT = THREE.RepeatWrapping;
  return tex;
}


/* ---------- modelos do Blender (GLB embutido, carregador mínimo) ----------
   boneco.glb + predio-pecas.glb foram modelados no Blender
   (blender/criar-modelos.py) e vêm dentro do app. Se algo falhar,
   a cena segue com os modelos por código. */
function empParseGLB(buf) {
  const dv = new DataView(buf);
  if (dv.getUint32(0, true) !== 0x46546c67) throw new Error("GLB inválido");
  const jsonLen = dv.getUint32(12, true);
  const gltf = JSON.parse(new TextDecoder().decode(new Uint8Array(buf, 20, jsonLen)));
  let bin = null;
  const binOff = 20 + jsonLen;
  if (binOff + 8 <= buf.byteLength) {
    const binLen = dv.getUint32(binOff, true);
    bin = new Uint8Array(buf, binOff + 8, binLen);
  }
  const compSize = { 5120: 1, 5121: 1, 5122: 2, 5123: 2, 5125: 4, 5126: 4 };
  const compType = { 5120: Int8Array, 5121: Uint8Array, 5122: Int16Array, 5123: Uint16Array, 5125: Uint32Array, 5126: Float32Array };
  const typeCount = { SCALAR: 1, VEC2: 2, VEC3: 3, VEC4: 4, MAT4: 16 };
  const accessor = (idx) => {
    const acc = gltf.accessors[idx];
    const view = gltf.bufferViews[acc.bufferView];
    const n = typeCount[acc.type];
    const stride = view.byteStride || compSize[acc.componentType] * n;
    const base = (view.byteOffset || 0) + (acc.byteOffset || 0);
    const out = new compType[acc.componentType](acc.count * n);
    const src = new compType[acc.componentType](bin.buffer, bin.byteOffset, Math.floor(bin.byteLength / compSize[acc.componentType]));
    const elemStride = stride / compSize[acc.componentType];
    const elemBase = base / compSize[acc.componentType];
    for (let i = 0; i < acc.count; i++)
      for (let k = 0; k < n; k++) out[i * n + k] = src[elemBase + i * elemStride + k];
    return out;
  };
  const materials = (gltf.materials || []).map((m) => {
    const pbr = m.pbrMetallicRoughness || {};
    const c = pbr.baseColorFactor || [1, 1, 1, 1];
    const mat = new THREE.MeshStandardMaterial({
      color: new THREE.Color(c[0], c[1], c[2]),
      roughness: pbr.roughnessFactor ?? 0.85, metalness: pbr.metallicFactor ?? 0.03,
      transparent: c[3] < 1, opacity: c[3],
    });
    mat.name = m.name || "";
    return mat;
  });
  const meshes = (gltf.meshes || []).map((mesh) => mesh.primitives.map((prim) => {
    const geo = new THREE.BufferGeometry();
    geo.setAttribute("position", new THREE.BufferAttribute(accessor(prim.attributes.POSITION), 3));
    if (prim.attributes.NORMAL !== undefined)
      geo.setAttribute("normal", new THREE.BufferAttribute(accessor(prim.attributes.NORMAL), 3));
    else geo.computeVertexNormals();
    if (prim.attributes.TEXCOORD_0 !== undefined)
      geo.setAttribute("uv", new THREE.BufferAttribute(accessor(prim.attributes.TEXCOORD_0), 2));
    if (prim.indices !== undefined) geo.setIndex(new THREE.BufferAttribute(accessor(prim.indices), 1));
    const m = new THREE.Mesh(geo, materials[prim.material] || new THREE.MeshStandardMaterial());
    m.castShadow = true; m.receiveShadow = true;
    return m;
  }));
  const nodes = (gltf.nodes || []).map((n) => {
    const obj = new THREE.Group();
    obj.name = n.name || "";
    if (n.translation) obj.position.fromArray(n.translation);
    if (n.rotation) obj.quaternion.fromArray(n.rotation);
    if (n.scale) obj.scale.fromArray(n.scale);
    if (n.mesh !== undefined) meshes[n.mesh].forEach((m) => obj.add(m.clone()));
    return obj;
  });
  (gltf.nodes || []).forEach((n, i) => (n.children || []).forEach((c) => nodes[i].add(nodes[c])));
  const roots = {};
  (gltf.scenes[gltf.scene || 0].nodes || []).forEach((i) => { roots[nodes[i].name] = nodes[i]; });
  return roots;
}
async function empLoadBlender() {
  if (!B || B.fallback || B.blenderLoading) return;
  B.blenderLoading = true;
  try {
    const [bonecoBuf, pecasBuf] = await Promise.all([
      fetch("models/boneco.glb").then((r) => { if (!r.ok) throw new Error(r.status); return r.arrayBuffer(); }),
      fetch("models/predio-pecas.glb").then((r) => { if (!r.ok) throw new Error(r.status); return r.arrayBuffer(); }),
    ]);
    const boneco = empParseGLB(bonecoBuf).Boneco;
    const pecas = empParseGLB(pecasBuf);
    if (!boneco || !pecas.Desk) throw new Error("modelos incompletos");
    B.blender = { boneco, pecas };
    B.blenderInfo = { boneco: true, pecas: Object.keys(pecas),
      bytes: bonecoBuf.byteLength + pecasBuf.byteLength };
    if (B.building) { B.signature = ""; empRebuildBuilding(true); }
  } catch (e) {
    B.blenderInfo = { boneco: false, erro: String(e && e.message || e) };
  }
  B.blenderLoading = false;
}
function empClonePeca(name) {
  const tpl = B.blender?.pecas?.[name];
  return tpl ? tpl.clone(true) : null;
}

/* ---------- prédio ---------- */
function empPlant(parent, x, y, z, s = 1) {
  const bl = empClonePeca("Plant");
  if (bl) { bl.position.set(x, y, z); bl.scale.setScalar(s); parent.add(bl); return bl; }
  const g = new THREE.Group(); g.position.set(x, y, z); g.scale.setScalar(s); parent.add(g);
  empMesh(g, empGeo("cyl", 0.3, 0.24, 0.5, 14), empMat("furn2"), 0, 0.25, 0);
  for (let i = 0; i < 5; i++) {
    const a = (i / 5) * Math.PI * 2;
    const leaf = empMesh(g, empGeo("cone", 0.2, 0.95, 8), empMat(i % 2 ? "plant" : "plant2"),
      Math.sin(a) * 0.2, 0.9, Math.cos(a) * 0.2);
    leaf.rotation.set(Math.cos(a) * 0.38, 0, Math.sin(a) * 0.38);
  }
  return g;
}
function empSofa(parent, x, y, z, ry = 0) {
  const bl = empClonePeca("Sofa");
  if (bl) { bl.position.set(x, y, z); bl.rotation.y = ry; parent.add(bl); return bl; }
  const g = new THREE.Group(); g.position.set(x, y, z); g.rotation.y = ry; parent.add(g);
  empBox(g, 2.2, 0.42, 0.9, "furn2", 0, 0.42, 0);
  empBox(g, 2.2, 0.85, 0.24, "furn", 0, 0.85, -0.36);
  empBox(g, 0.28, 0.62, 0.9, "furn", -1.05, 0.68, 0);
  empBox(g, 0.28, 0.62, 0.9, "furn", 1.05, 0.68, 0);
  [-0.52, 0.52].forEach((cx) => empBox(g, 0.92, 0.18, 0.72, "top", cx, 0.68, 0.04));
  return g;
}
function empDesk(parent, x, y, z, agent) {
  const bl = empClonePeca("Desk");
  if (bl) {
    bl.position.set(x, y, z); parent.add(bl);
    const screen = bl.getObjectByName("Tela");
    if (screen) screen.userData.noMerge = true;
    bl.userData.agentId = agent.id;
    return { group: bl, screen, chairPos: { x: x - 0.12, y, z: z - 0.82 }, deskPos: { x, y, z } };
  }
  const g = new THREE.Group(); g.position.set(x, y, z); parent.add(g);
  empBox(g, 1.9, 0.13, 0.95, "top", 0, 0.8, 0);
  [-0.82, 0.82].forEach((lx) => empBox(g, 0.12, 0.78, 0.78, "furn", lx, 0.39, 0));
  empBox(g, 1.55, 0.1, 0.08, "furn2", 0, 0.68, -0.4);
  // monitor deslocado pra não esconder o rostinho
  const mon = new THREE.Group(); mon.position.set(0.42, 0.87, 0.22); mon.rotation.y = Math.PI + 0.16; g.add(mon);
  empBox(mon, 0.95, 0.62, 0.06, "frame", 0, 0.38, 0);
  const codeTex = empPatternTexture("#0f2a3d", 3, false, 0.55);
  codeTex.repeat.set(2.4, 1.4);
  const screen = new THREE.Mesh(empGeo("plane", 0.84, 0.5),
    new THREE.MeshBasicMaterial({ map: codeTex }));
  screen.position.set(0, 0.38, 0.04); screen.userData.noMerge = true; mon.add(screen);
  empBox(mon, 0.12, 0.28, 0.12, "frame", 0, 0.02, -0.04);
  // teclado, mouse, caneca, caderno e luminária
  empBox(g, 0.78, 0.05, 0.3, "frame", -0.18, 0.9, 0.24);
  empBox(g, 0.68, 0.02, 0.2, "furn2", -0.18, 0.935, 0.24, { cast: false });
  empMesh(g, empGeo("sphere", 0.09, 12, 10), empMat("furn2"), 0.34, 0.91, 0.28, { scale: [1, 0.55, 1.35] });
  empMesh(g, empGeo("cyl", 0.09, 0.08, 0.18, 14), empMat("accent"), -0.72, 0.96, -0.18);
  empBox(g, 0.42, 0.04, 0.55, "paper", -0.62, 0.89, 0.22, { ry: 0.25 });
  const lampArm = empMesh(g, empGeo("cyl", 0.035, 0.035, 0.72, 8), empMat("frame"), 0.8, 1.18, -0.28);
  lampArm.rotation.z = -0.35;
  empMesh(g, empGeo("cone", 0.17, 0.24, 14), empMat("furn2"), 0.68, 1.52, -0.28, { rz: 0.5 });
  // cadeira fofa
  const chair = new THREE.Group(); chair.position.set(-0.12, 0, -0.82); g.add(chair);
  empBox(chair, 0.72, 0.16, 0.68, "furn2", 0, 0.56, 0);
  empBox(chair, 0.72, 0.82, 0.16, "furn", 0, 1.02, -0.34);
  [-0.42, 0.42].forEach((ax) => empBox(chair, 0.1, 0.08, 0.55, "frame", ax, 0.82, 0));
  empMesh(chair, empGeo("cyl", 0.05, 0.05, 0.5, 10), empMat("frame"), 0, 0.28, 0);
  empMesh(chair, empGeo("torus", 0.34, 0.045), empMat("frame"), 0, 0.07, 0, { rx: Math.PI / 2 });
  g.userData.screen = screen;
  g.userData.agentId = agent.id;
  return { group: g, screen, chairPos: { x: x - 0.12, y, z: z - 0.82 }, deskPos: { x, y, z } };
}
function empShelf(parent, x, y, z, ry = 0) {
  const g = new THREE.Group(); g.position.set(x, y, z); g.rotation.y = ry; parent.add(g);
  for (let s = 0; s < 3; s++) {
    empBox(g, 1.7, 0.09, 0.42, "furn", 0, 0.45 + s * 0.72, 0);
    for (let i = 0; i < 5; i++) {
      const h = 0.42 + ((i * 37 + s * 13) % 5) * 0.055;
      empBox(g, 0.15, h, 0.3, [0xe63946, 0x457b9d, 0xf4a261, 0x2a9d8f, 0x8b5cf6, 0xffd166][(i + s * 2) % 6],
        -0.68 + i * 0.22, 0.5 + s * 0.72 + h / 2, 0, { cast: false });
    }
  }
  [-0.82, 0.82].forEach((sx) => empBox(g, 0.09, 2.25, 0.42, "furn2", sx, 1.12, 0));
  return g;
}
function empBoard(parent, x, y, z, title, sub, w = 4.6) {
  empBox(parent, w + 0.24, 1.72, 0.1, "frame", x, y, z - 0.04);
  empSign(parent, [
    { text: title, size: 76, y: 105 },
    { text: sub, size: 44, y: 185, color: "#e76f51", weight: 650 },
  ], w, 1.5, x, y, z + 0.03, { w: 1024, h: 340 });
}
function empBuildFloorShell(parent, floor) {
  const y = floor.index * EMP2.FH;
  const g = new THREE.Group(); g.position.y = y; parent.add(g);
  const slab = empBox(g, EMP2.W + 0.7, 0.28, EMP2.D - 0.3, "slab", 0, -0.14, -0.5,
    { userData: { floorIndex: floor.index, kind: "floor" } });
  slab.name = "floor-slab-" + floor.index;
  const floorTex = empPatternTexture(B.light ? "#c08a5e" : "#9a6b4f", 3, true, 0.22);
  floorTex.repeat.set(14, 6);
  const floorMesh = new THREE.Mesh(empGeo("plane", EMP2.W, EMP2.D - 0.7),
    new THREE.MeshStandardMaterial({ map: floorTex, roughness: 0.95 }));
  floorMesh.rotation.x = -Math.PI / 2; floorMesh.position.set(0, 0.015, -0.35);
  floorMesh.receiveShadow = true; floorMesh.userData = { floorIndex: floor.index, kind: "floor" };
  g.add(floorMesh);
  B.signRedraws.push(() => {
    floorMesh.material.map = empPatternTexture(B.light ? "#c08a5e" : "#9a6b4f", 3, true, 0.22);
    floorMesh.material.map.repeat.set(14, 6);
    floorMesh.material.needsUpdate = true;
  });
  // parede do fundo com janelas (instancing nos vidros)
  empBox(g, EMP2.W, EMP2.FH, 0.28, "wall", 0, EMP2.FH / 2, -EMP2.D / 2 - 0.14,
    { userData: { floorIndex: floor.index, kind: "floor" } });
  const paneGeo = empGeo("plane", 1.35, 1.55);
  const panes = new THREE.InstancedMesh(paneGeo, empMat("glass", { transparent: true, opacity: 0.5, rough: 0.25 }), 9);
  const dummy = new THREE.Object3D();
  for (let i = 0; i < 9; i++) {
    dummy.position.set(-7.6 + i * 1.9, 2.15, -EMP2.D / 2 + 0.02);
    dummy.rotation.set(0, 0, 0); dummy.updateMatrix();
    panes.setMatrixAt(i, dummy.matrix);
  }
  panes.receiveShadow = true; g.add(panes);
  empBox(g, 16.6, 0.1, 0.08, "frame", 0, 2.96, -EMP2.D / 2 + 0.03, { cast: false });
  empBox(g, 16.6, 0.1, 0.08, "frame", 0, 1.34, -EMP2.D / 2 + 0.03, { cast: false });
  // laterais, colunas da frente aberta e vigas/luminárias
  [-1, 1].forEach((side) => {
    empBox(g, 0.28, EMP2.FH, EMP2.D - 0.7, "wall2", side * (EMP2.W / 2 + 0.14), EMP2.FH / 2, -0.35);
    empBox(g, 0.34, EMP2.FH, 0.34, "frame", side * (EMP2.W / 2 - 0.1), EMP2.FH / 2, EMP2.D / 2 - 0.85);
  });
    for (let i = 0; i < 3; i++) {
    const x = -5.2 + i * 5.2;
    empMesh(g, empGeo("cyl", 0.025, 0.025, 0.55, 8), empMat("frame"), x, EMP2.FH - 0.48, 0.4, { cast: false });
    empMesh(g, empGeo("cone", 0.34, 0.34, 16), empMat("furn2"), x, EMP2.FH - 0.88, 0.4);
    empMesh(g, empGeo("sphere", 0.13, 12, 10),
      empMat("lamp", { emissive: 0xffffff, emissiveIntensity: B.light ? 0.25 : 0.75 }),
      x, EMP2.FH - 1.05, 0.4, { cast: false });
  }
  // placa do andar
  empSign(g, [{ text: floor.label, size: 62, y: 92 }],
    3.4, 0.62, -6.9, EMP2.FH - 0.62, EMP2.D / 2 - 0.62, { w: 900, h: 170 });
  return g;
}
function empRoomPartitions(parent, floor, rooms) {
  // divisórias de vidro entre salas (com vão de porta no corredor)
  const bounds = rooms.map((r) => r.x1).filter((x) => x > -EMP2.W / 2 + 0.5 && x < EMP2.W / 2 - 0.5);
  [...new Set(bounds.map((x) => Math.round(x * 10) / 10))].forEach((x) => {
    const glass = empBox(parent, 0.09, 2.65, 4.7, "glass", x, 1.38, -1.15,
      { matOpts: { transparent: true, opacity: 0.34, rough: 0.2 }, cast: false });
    glass.userData = { floorIndex: floor.index, kind: "floor" };
    empBox(parent, 0.14, 2.8, 0.14, "frame", x, 1.4, 1.2);
    empBox(parent, 0.14, 0.14, 4.8, "frame", x, 2.76, -1.15);
  });
  rooms.forEach((room) => {
    if (room.title) empSign(parent, [{ text: room.title, size: 54, y: 86 }],
      Math.min(3.2, Math.max(1.7, room.x1 - room.x0 - 0.5)), 0.52,
      (room.x0 + room.x1) / 2, 3.02, 1.28, { w: 900, h: 160 });
  });
}
function empBuildReception(parent, floor) {
  const g = empBuildFloorShell(parent, floor);
  empBoard(g, -3.4, 2.05, -EMP2.D / 2 + 0.08, "FreeCode", "recepção · bem-vindo");
  // balcão, logo, sofás, mesa de centro e plantas
  const counter = empClonePeca("Counter");
  if (counter) { counter.position.set(-3.4, 0, -1.5); g.add(counter); }
  else {
    empBox(g, 4.6, 1.05, 0.95, "furn", -3.4, 0.53, -1.5);
    empBox(g, 4.9, 0.14, 1.15, "top", -3.4, 1.12, -1.5);
  }
  empSign(g, [{ text: "F", size: 150, y: 185 }], 0.85, 0.85, -3.4, 0.58, -0.98, { w: 300, h: 300 });
  empSofa(g, 1.8, 0, -2.15, 0);
  empSofa(g, 1.8, 0, 0.65, Math.PI);
  empBox(g, 1.7, 0.12, 0.85, "top", 1.8, 0.48, -0.75);
  empPlant(g, -7.9, 0, -2.7, 1.15); empPlant(g, 5.6, 0, -2.8, 1);
  empPlant(g, -7.9, 0, 2.55, 0.9);
  empShelf(g, -8.15, 0, 0.4, Math.PI / 2);
  // tapete listrado da entrada
  const rugTex = empPatternTexture(B.light ? "#38b2a6" : "#2a9d8f", 1, false, 0.35);
  rugTex.repeat.set(3, 2);
  const rug = new THREE.Mesh(empGeo("plane", 5.6, 2.5),
    new THREE.MeshStandardMaterial({ map: rugTex, roughness: 1 }));
  rug.rotation.x = -Math.PI / 2; rug.position.set(-1.2, 0.035, 2.25); rug.receiveShadow = true; g.add(rug);
  floor.rooms = [{ title: "Recepção", x0: -9, x1: 6.4 }];
  return g;
}
function empBuildMeeting(parent, floor) {
  const g = empBuildFloorShell(parent, floor);
  empBoard(g, -2.8, 2.1, -EMP2.D / 2 + 0.08, "Reunião", "integração e comemoração", 5.4);
  const mtable = empClonePeca("MeetingTable");
  if (mtable) { mtable.position.set(-1.4, 0, -0.55); g.add(mtable); }
  else {
    empBox(g, 5.6, 0.16, 1.9, "top", -1.4, 0.82, -0.55);
    [-3.8, 1].forEach((x) => empBox(g, 0.18, 0.8, 1.5, "furn", x, 0.4, -0.55));
  }
  for (let i = 0; i < 6; i++) {
    const x = -3.7 + i * 0.95;
    empBox(g, 0.62, 0.14, 0.6, "furn2", x, 0.55, -1.85);
    empBox(g, 0.62, 0.75, 0.13, "furn", x, 0.98, -2.16);
    empBox(g, 0.62, 0.14, 0.6, "furn2", x, 0.55, 0.78);
    empBox(g, 0.62, 0.75, 0.13, "furn", x, 0.98, 1.1);
  }
  empSofa(g, 4.4, 0, -2.2, 0);
  empPlant(g, -8, 0, -2.7, 1.1); empPlant(g, 5.8, 0, 2.5, 0.95);
  empShelf(g, 5.9, 0, -0.6, -Math.PI / 2);
  // relógio
  empMesh(g, empGeo("cyl", 0.42, 0.42, 0.09, 28), empMat("paper"), 4.9, 2.55, -EMP2.D / 2 + 0.12, { rx: Math.PI / 2 });
  empBox(g, 0.05, 0.3, 0.04, "frame", 4.9, 2.66, -EMP2.D / 2 + 0.19, { cast: false });
  empBox(g, 0.24, 0.05, 0.04, "frame", 5.0, 2.55, -EMP2.D / 2 + 0.19, { cast: false });
  floor.rooms = [{ title: "Sala de reunião", x0: -9, x1: 6.4 }];
  floor.meetingSpots = Array.from({ length: 10 }, (_, i) => ({
    x: -4.4 + (i % 5) * 1.55, y: floor.index * EMP2.FH, z: i < 5 ? 1.95 : 0.95,
  }));
  return g;
}
function empBuildWorkFloor(parent, floor) {
  const g = empBuildFloorShell(parent, floor);
  const agents = floor.group.agents;
  // salas: Projeto v2 agrupa por pasta; equipe/Canvas numa sala ampla
  const roomMap = new Map();
  agents.forEach((a) => {
    const key = a.source === "projeto2" ? (a.folder || a.room) : "sala";
    if (!roomMap.has(key)) roomMap.set(key, { title: a.source === "projeto2" ? a.room : floor.group.title, agents: [] });
    roomMap.get(key).agents.push(a);
  });
  const rooms = [...roomMap.values()];
  const usableX0 = -8.55, usableX1 = 6.25, totalW = usableX1 - usableX0;
  let cursor = usableX0;
  rooms.forEach((room, ri) => {
    const w = totalW * (room.agents.length / Math.max(1, agents.length));
    room.x0 = cursor; room.x1 = ri === rooms.length - 1 ? usableX1 : cursor + w;
    cursor = room.x1;
    const cols = Math.max(1, Math.ceil(Math.sqrt(room.agents.length * 1.7)));
    const rows = Math.ceil(room.agents.length / cols);
    room.agents.forEach((agent, i) => {
      const col = i % cols, row = Math.floor(i / cols);
      const x = room.x0 + (room.x1 - room.x0) * ((col + 0.5) / cols);
      const z = rows === 1 ? -0.75 : -1.75 + row * 2.0;
      agent._desk = empDesk(g, x, 0, z, agent);
      agent._desk.chairPos.y = floor.index * EMP2.FH;
      agent._desk.deskPos.y = floor.index * EMP2.FH;
      agent._floor = floor.index;
      agent._room = room.title;
    });
    // quadro/prateleira/planta por sala
    empBoard(g, (room.x0 + room.x1) / 2, 2.5, -EMP2.D / 2 + 0.08,
      room.title.slice(0, 24), floor.group.kind === "projeto2" ? "pasta da equipe" : "trabalhando de verdade",
      Math.min(4.2, Math.max(2.2, room.x1 - room.x0 - 0.7)));
    if (room.x1 - room.x0 > 3.4) empPlant(g, room.x0 + 0.55, 0, 2.65, 0.85);
  });
  empRoomPartitions(g, floor, rooms);
  floor.rooms = rooms;
  return g;
}
function empBuildElevatorAndStairs(parent, floorCount) {
  const totalH = floorCount * EMP2.FH;
  const g = new THREE.Group(); parent.add(g);
  // poço do elevador (vidro + moldura) no lado direito
  const shaftX = 7.62, shaftZ = -1.85;
  [[-0.85, -0.85], [0.85, -0.85], [-0.85, 0.85], [0.85, 0.85]].forEach(([dx, dz]) =>
    empBox(g, 0.16, totalH, 0.16, "frame", shaftX + dx, totalH / 2, shaftZ + dz));
  const glass = empBox(g, 1.72, totalH, 0.07, "glass", shaftX, totalH / 2, shaftZ + 0.88,
    { matOpts: { transparent: true, opacity: 0.28, rough: 0.18 }, cast: false });
  glass.name = "elevator-glass";
  empBox(g, 0.07, totalH, 1.72, "glass", shaftX - 0.88, totalH / 2, shaftZ,
    { matOpts: { transparent: true, opacity: 0.22, rough: 0.18 }, cast: false });
  for (let f = 0; f < floorCount; f++) {
    empBox(g, 1.9, 0.16, 1.9, "slab", shaftX, f * EMP2.FH + EMP2.FH - 0.08, shaftZ);
    empSign(g, [{ text: String(f), size: 120, y: 165 }], 0.52, 0.52,
      shaftX, f * EMP2.FH + 2.95, shaftZ + 0.96, { w: 256, h: 256 });
  }
  const blCabin = empClonePeca("Cabin");
  const cabin = blCabin || new THREE.Group();
  cabin.position.set(shaftX, 0, shaftZ); g.add(cabin);
  let doorL, doorR;
  if (blCabin) {
    doorL = cabin.getObjectByName("PortaL");
    doorR = cabin.getObjectByName("PortaR");
  } else {
    empBox(cabin, 1.55, 0.14, 1.55, "furn2", 0, 0.07, 0);
    empBox(cabin, 1.55, 0.14, 1.55, "furn", 0, 2.62, 0);
    empBox(cabin, 1.55, 2.55, 0.09, "wall2", 0, 1.34, -0.74);
    doorL = empBox(cabin, 0.74, 2.45, 0.07, "top", -0.38, 1.3, 0.76);
    doorR = empBox(cabin, 0.74, 2.45, 0.07, "top", 0.38, 1.3, 0.76);
  }
  empSign(cabin, [{ text: "F", size: 130, y: 175 }], 0.62, 0.62, 0, 1.75, -0.68, { w: 256, h: 256 });
  cabin.traverse((o) => { o.userData.noMerge = true; });
  B.elevator = { group: cabin, doorL, doorR, y: 0, targetY: 0, riders: new Set(), x: shaftX, z: shaftZ };
  // escada decorativa no lado esquerdo, lance por andar
  for (let f = 0; f < floorCount - 1; f++) {
    const y = f * EMP2.FH;
    for (let s = 0; s < 9; s++) {
      empBox(g, 1.05, 0.13, 0.42, s % 2 ? "furn2" : "furn",
        -8.15, y + 0.22 + s * (EMP2.FH / 9), 2.75 - s * 0.48, { cast: false });
    }
    const rail = empMesh(g, empGeo("cyl", 0.035, 0.035, 5.4, 8), empMat("frame"), -7.55, y + EMP2.FH / 2 + 0.75, 0.85);
    rail.rotation.x = Math.atan2(EMP2.FH, 4.3);
  }
  return g;
}
function empBuildExterior(parent, floorCount) {
  const totalH = floorCount * EMP2.FH;
  // calçada, rua, entrada e letreiro do teto
  empBox(parent, 25, 0.24, 12, "grass", 0, -0.42, 1.2, { cast: false });
  const walkTex = empPatternTexture(B.light ? "#cfd8dc" : "#90a4ae", 4, true, 0.18);
  walkTex.repeat.set(10, 3);
  const walk = new THREE.Mesh(empGeo("plane", 24, 5.2),
    new THREE.MeshStandardMaterial({ map: walkTex, roughness: 1 }));
  walk.rotation.x = -Math.PI / 2; walk.position.set(0, -0.28, 6.1); walk.receiveShadow = true; parent.add(walk);
  B.signRedraws.push(() => {
    walk.material.map = empPatternTexture(B.light ? "#cfd8dc" : "#90a4ae", 4, true, 0.18);
    walk.material.map.repeat.set(10, 3); walk.material.needsUpdate = true;
  });
  empBox(parent, 4.6, 0.22, 1.5, "furn2", -1.2, -0.16, 4.65);
  empBox(parent, 5.4, 0.16, 0.9, "frame", -1.2, 3.18, 4.15, { rx: -0.18 });
  for (let i = 0; i < 6; i++)
    empBox(parent, 0.45, 0.05, 0.95, i % 2 ? "paper" : "accent", -3.45 + i * 0.9, 3.27, 4.15, { rx: -0.18, cast: false });
  empPlant(parent, -7.8, -0.3, 5.4, 1.25); empPlant(parent, 6.9, -0.3, 5.5, 1.1);
  empPlant(parent, 9.7, -0.3, 2.8, 1.35);
  // entorno colorido: árvores, rua com carros, nuvens e sol
  const empTree = (x, z, s2 = 1) => {
    const bl = empClonePeca("Tree");
    if (bl) { bl.position.set(x, -0.3, z); bl.scale.setScalar(s2); parent.add(bl); return; }
    const t = new THREE.Group(); t.position.set(x, -0.3, z); t.scale.setScalar(s2); parent.add(t);
    empMesh(t, empGeo("cyl", 0.16, 0.22, 1.5, 10), empMat("trunk"), 0, 0.75, 0);
    empMesh(t, empGeo("sphere", 1.05, 16, 12), empMat("plant"), 0, 2.1, 0);
    empMesh(t, empGeo("sphere", 0.75, 14, 10), empMat("plant2"), 0.65, 1.65, 0.25);
    empMesh(t, empGeo("sphere", 0.65, 14, 10), empMat("plant2"), -0.6, 1.8, -0.2);
  };
  empTree(-11.5, 4.6, 1.25); empTree(11.8, 4.2, 1.1); empTree(-12.5, -1.5, 1.4); empTree(12.6, -2, 1.3);
  empTree(-10.8, 8.6, 0.95); empTree(10.6, 8.8, 1.05);
  const road = empBox(parent, 30, 0.1, 3.4, "road", 0, -0.34, 10.6, { cast: false });
  road.receiveShadow = true;
  for (let i = 0; i < 9; i++)
    empBox(parent, 1.5, 0.03, 0.18, "paper", -12 + i * 3, -0.27, 10.6, { cast: false });
  const empCar = (x, z, color, ry = 0) => {
    const bl = empClonePeca("Car");
    if (bl) {
      bl.position.set(x, -0.28, z); bl.rotation.y = ry; parent.add(bl);
      bl.traverse((o) => {
        if (o.isMesh && o.material.name === "carro") {
          o.material = o.material.clone(); o.material.color.set(color);
        }
      });
      return;
    }
    const c = new THREE.Group(); c.position.set(x, -0.28, z); c.rotation.y = ry; parent.add(c);
    const body = empGrayMat(color, { rough: 0.35 });
    empBox(c, 2.5, 0.55, 1.15, color, 0, 0.45, 0, { matOpts: { rough: 0.35 } });
    empBox(c, 1.35, 0.5, 1.05, "glass", -0.1, 0.95, 0, { matOpts: { transparent: true, opacity: 0.75, rough: 0.2 } });
    empBox(c, 1.45, 0.09, 1.1, color, -0.1, 1.23, 0, { matOpts: { rough: 0.35 } });
    [[-0.85, 0.58], [0.85, 0.58], [-0.85, -0.58], [0.85, -0.58]].forEach(([wx, wz]) => {
      const wheel = empMesh(c, empGeo("cyl", 0.3, 0.3, 0.16, 16), empGrayMat(0x1a1a1a), wx, 0.3, wz);
      wheel.rotation.x = Math.PI / 2;
    });
    empBox(c, 0.08, 0.16, 0.8, "lamp", 1.27, 0.5, 0, { cast: false });
    void body;
  };
  empCar(-6.5, 11.4, 0xe63946); empCar(2.5, 9.8, 0x457b9d, Math.PI); empCar(8.5, 11.4, 0xffd166);
  const cloudMat = empMat("cloud", { rough: 1 });
  [[-13, totalH + 4.5, -6], [4, totalH + 6, -9], [14, totalH + 3.8, -5], [-5, totalH + 7.5, -11]].forEach(([x, y, z]) => {
    const cl = new THREE.Group(); cl.position.set(x, y, z); parent.add(cl);
    empMesh(cl, empGeo("sphere", 1.5, 14, 10), cloudMat, 0, 0, 0, { scale: [1.5, 0.55, 1], cast: false });
    empMesh(cl, empGeo("sphere", 1.05, 12, 10), cloudMat, 1.5, -0.12, 0.2, { scale: [1.3, 0.5, 1], cast: false });
    empMesh(cl, empGeo("sphere", 0.9, 12, 10), cloudMat, -1.5, -0.15, -0.1, { scale: [1.2, 0.5, 1], cast: false });
  });
  empMesh(parent, empGeo("sphere", 1.35, 20, 16),
    empMat("lamp", { emissive: 0xffc93c, emissiveIntensity: 1.1 }), 16, totalH + 6.5, -10, { cast: false });
  // teto: platibanda, letreiro, caixa d'água e antena
  empBox(parent, EMP2.W + 0.9, 0.42, EMP2.D + 0.9, "roof", 0, totalH + 0.05, 0);
  empSign(parent, [{ text: "FreeCode", size: 118, y: 150 }],
    6.8, 1.25, -2.6, totalH + 1.55, EMP2.D / 2 + 0.25, { w: 1200, h: 240 });
  empBox(parent, 0.18, 1.1, 0.18, "frame", -5.4, totalH + 0.55, EMP2.D / 2);
  empBox(parent, 0.18, 1.1, 0.18, "frame", 0.2, totalH + 0.55, EMP2.D / 2);
  empMesh(parent, empGeo("cyl", 0.85, 0.85, 1.25, 18), empGrayMat(0x457b9d), 6.9, totalH + 0.9, -2.2);
  empMesh(parent, empGeo("cone", 1.0, 0.55, 18), empMat("frame"), 6.9, totalH + 1.8, -2.2);
  empBox(parent, 1.7, 0.85, 1.1, "furn", 3.8, totalH + 0.68, -2.4);
  const ant = empMesh(parent, empGeo("cyl", 0.035, 0.035, 2.6, 8), empMat("frame"), -7.9, totalH + 1.55, -2.6);
  empMesh(parent, empGeo("sphere", 0.13, 12, 10), empMat("accent", { emissive: 0xff2222, emissiveIntensity: 0.9 }),
    -7.9, totalH + 2.9, -2.6, { cast: false });
  void ant;
}

/* ---------- bonecos chibi ---------- */
const EMP_SKINS = [0xffd9b3, 0xf1c27d, 0xe0ac69, 0xc68642, 0x8d5524];
const EMP_HAIRS = [0x2b2118, 0x4a2f1d, 0x8a5a2b, 0xd9a441, 0xb5522d, 0x3a3a3a];
function empRoleKind(agent) {
  const s = `${agent.role || ""} ${agent.name || ""}`.toLowerCase();
  if (/lider|líder|coordena|arquitet/.test(s)) return "lider";
  if (/design|visual|front|ux|ui/.test(s)) return "designer";
  if (/pesquis|research|dados|analis/.test(s)) return "pesquisador";
  if (/test|qa|revis/.test(s)) return "testador";
  if (/program|dev|codigo|código|back|servidor|site/.test(s)) return "programador";
  return ["programador", "designer", "pesquisador", "testador", "lider"][empHash(agent.id) % 5];
}
function empBadgeTexture(agent) {
  const cv = document.createElement("canvas"); cv.width = 256; cv.height = 160;
  const cx = cv.getContext("2d");
  cx.fillStyle = "#ffffff"; cx.fillRect(0, 0, 256, 160);
  cx.strokeStyle = agentColor(agent, agent.idx || 0); cx.lineWidth = 12; cx.strokeRect(6, 6, 244, 148);
  cx.fillStyle = "#111111"; cx.textAlign = "center";
  cx.font = "900 58px system-ui, sans-serif";
  const initials = String(agent.name || "?").split(/\s+/).slice(0, 2).map((p) => p[0] || "").join("").toUpperCase();
  cx.fillText(initials || "F", 128, 72);
  cx.font = "700 30px system-ui, sans-serif"; cx.fillStyle = "#555555";
  cx.fillText(String(agent.modelName || "").slice(0, 18), 128, 122, 225);
  const tex = new THREE.CanvasTexture(cv); tex.anisotropy = 4;
  return tex;
}
function empHeartGeo() {
  if (!B.geoCache.has("heart")) {
    const s = new THREE.Shape();
    s.moveTo(0, -0.16);
    s.bezierCurveTo(-0.34, 0.08, -0.2, 0.34, 0, 0.18);
    s.bezierCurveTo(0.2, 0.34, 0.34, 0.08, 0, -0.16);
    B.geoCache.set("heart", new THREE.ShapeGeometry(s));
  }
  return B.geoCache.get("heart");
}
function empStarGeo() {
  if (!B.geoCache.has("star")) {
    const s = new THREE.Shape();
    for (let i = 0; i < 10; i++) {
      const r = i % 2 ? 0.09 : 0.2, a = (i / 10) * Math.PI * 2 - Math.PI / 2;
      const x = Math.cos(a) * r, y = Math.sin(a) * r;
      if (i === 0) s.moveTo(x, y); else s.lineTo(x, y);
    }
    s.closePath();
    B.geoCache.set("star", new THREE.ShapeGeometry(s));
  }
  return B.geoCache.get("star");
}
function empMakeCharacter(agent, idx) {
  const hash = empHash(agent.id + agent.name);
  const kind = empRoleKind(agent);
  const gray = agentColor(agent, idx);
  const group = new THREE.Group();
  group.userData.agentId = agent.id;
  const scale = 0.94 + (hash % 13) / 100; // 0.94–1.06
  group.scale.setScalar(scale);
  const skin = empGrayMat(EMP_SKINS[hash % EMP_SKINS.length], { rough: 0.65 });
  const hairMat = empGrayMat(EMP_HAIRS[(hash >> 3) % EMP_HAIRS.length], { rough: 0.9 });
  const shirtTex = empPatternTexture(gray, agentPattern(idx), true);
  const shirt = new THREE.MeshStandardMaterial({ map: shirtTex, roughness: 0.85 });
  const pants = empGrayMat([0x35507a, 0x4a4e69, 0x6b705c, 0x7f5539][hash % 4]);
  const dark = empGrayMat(0x141414, { rough: 0.55 });
  const white = empGrayMat(0xffffff, { rough: 0.5 });

  // corpo: modelo do Blender (partes nomeadas, origem nas juntas) ou,
  // se o GLB ainda não chegou/falhou, o mesmo boneco montado por código.
  let legs, arms, torso, head;
  const blBoneco = B.blender?.boneco ? B.blender.boneco.clone(true) : null;
  if (blBoneco) {
    group.add(blBoneco);
    blBoneco.traverse((o) => {
      if (!o.isMesh) return;
      if (o.material.name === "camisa") {
        o.material = o.material.clone();
        o.material.map = shirtTex; o.material.color.set(0xffffff);
      } else if (o.material.name === "pele") {
        o.material = o.material.clone();
        o.material.color.set(EMP_SKINS[hash % EMP_SKINS.length]);
      } else if (o.material.name === "calca") {
        o.material = o.material.clone();
        o.material.color.set([0x35507a, 0x4a4e69, 0x6b705c, 0x7f5539][hash % 4]);
      }
    });
    torso = blBoneco.getObjectByName("Torso");
    head = blBoneco.getObjectByName("Head");
    legs = [-1, 1].map((side) => ({
      hip: blBoneco.getObjectByName(side < 0 ? "LegL" : "LegR"),
      knee: blBoneco.getObjectByName(side < 0 ? "ShinL" : "ShinR"),
    }));
    arms = [-1, 1].map((side) => {
      const shoulder = blBoneco.getObjectByName(side < 0 ? "ArmL" : "ArmR");
      const elbow = blBoneco.getObjectByName(side < 0 ? "ForeL" : "ForeR");
      shoulder.rotation.z = side * 0.18;
      return { shoulder, elbow, hand: elbow, side };
    });
    empMesh(torso, empGeo("torus", 0.2, 0.055), white, 0, 0.66, 0.1, { rx: Math.PI / 2.25 });
    const badge = new THREE.Mesh(empGeo("plane", 0.34, 0.21),
      new THREE.MeshBasicMaterial({ map: empBadgeTexture(agent) }));
    badge.position.set(0.19, 0.38, 0.39); badge.rotation.x = -0.12; torso.add(badge);
    if (kind === "lider") {
      [-1, 1].forEach((sd) => {
        const bow = empMesh(torso, empGeo("cone", 0.11, 0.22, 10), empGrayMat(0x8b5cf6), sd * 0.12, 0.62, 0.36);
        bow.rotation.z = sd * Math.PI / 2;
      });
      empMesh(torso, empGeo("sphere", 0.055, 10, 8), dark, 0, 0.62, 0.38);
    }
  } else {
  // pernas curtinhas articuladas (quadril -> joelho -> sapato)
  legs = [-1, 1].map((side) => {
    const hip = new THREE.Group(); hip.position.set(side * 0.17, 0.56, 0); group.add(hip);
    empMesh(hip, empGeo("cyl", 0.115, 0.1, 0.34, 12), pants, 0, -0.16, 0);
    const knee = new THREE.Group(); knee.position.set(0, -0.32, 0); hip.add(knee);
    empMesh(knee, empGeo("cyl", 0.09, 0.08, 0.3, 12), skin, 0, -0.14, 0);
    empMesh(knee, empGeo("sphere", 0.13, 14, 10), white, 0, -0.3, 0.07, { scale: [1, 0.55, 1.55] });
    empBox(knee, 0.2, 0.045, 0.34, 0x222222, 0, -0.345, 0.08);
    return { hip, knee };
  });
  // corpinho arredondado + barriguinha + gola + crachá
  torso = new THREE.Group(); torso.position.y = 0.56; group.add(torso);
  empMesh(torso, empGeo("sphere", 0.42, 22, 16), shirt, 0, 0.3, 0, { scale: [1, 1.02, 0.86] });
  empMesh(torso, empGeo("sphere", 0.3, 18, 14), shirt, 0, 0.14, 0.13, { scale: [1, 0.85, 0.8] });
  empMesh(torso, empGeo("torus", 0.2, 0.055), white, 0, 0.66, 0.1, { rx: Math.PI / 2.25 });
  const badge = new THREE.Mesh(empGeo("plane", 0.34, 0.21),
    new THREE.MeshBasicMaterial({ map: empBadgeTexture(agent) }));
  badge.position.set(0.19, 0.38, 0.39); badge.rotation.x = -0.12; torso.add(badge);
  empBox(torso, 0.05, 0.2, 0.02, 0x222222, 0.19, 0.56, 0.37, { cast: false });
  if (kind === "lider") {
    [-1, 1].forEach((s) => {
      const bow = empMesh(torso, empGeo("cone", 0.11, 0.22, 10), empGrayMat(0x8b5cf6), s * 0.12, 0.62, 0.36);
      bow.rotation.z = s * Math.PI / 2;
    });
    empMesh(torso, empGeo("sphere", 0.055, 10, 8), dark, 0, 0.62, 0.38);
  }
  // bracinhos articulados (ombro -> cotovelo -> mãozinha)
  arms = [-1, 1].map((side) => {
    const shoulder = new THREE.Group(); shoulder.position.set(side * 0.4, 0.52, 0); torso.add(shoulder);
    empMesh(shoulder, empGeo("sphere", 0.15, 14, 12), shirt, 0, 0, 0);
    empMesh(shoulder, empGeo("cyl", 0.095, 0.085, 0.34, 12), shirt, side * 0.04, -0.17, 0);
    const elbow = new THREE.Group(); elbow.position.set(side * 0.07, -0.34, 0); shoulder.add(elbow);
    empMesh(elbow, empGeo("cyl", 0.08, 0.07, 0.3, 12), skin, 0, -0.14, 0);
    const hand = empMesh(elbow, empGeo("sphere", 0.105, 14, 12), skin, 0, -0.32, 0.01, { scale: [1, 1.08, 1] });
    shoulder.rotation.z = side * 0.18;
    return { shoulder, elbow, hand, side };
  });
  // cabecinha grande chibi
  head = new THREE.Group(); head.position.y = 1.38; group.add(head);
  empMesh(head, empGeo("sphere", 0.46, 28, 22), skin, 0, 0, 0, { scale: [1, 0.94, 0.92] });
  [-1, 1].forEach((s) => empMesh(head, empGeo("sphere", 0.11, 12, 10), skin, s * 0.45, -0.02, 0, { scale: [0.45, 1, 0.8] }));
  empMesh(head, empGeo("sphere", 0.055, 10, 8), skin, 0, -0.08, 0.43, { scale: [1, 0.8, 0.7] });
  } // fim do corpo por código (reserva sem Blender)
  // olhos grandes brilhantes + versão feliz (arcos) + sobrancelhas
  const eyes = [-1, 1].map((s) => {
    const eye = new THREE.Group(); eye.position.set(s * 0.17, 0.06, 0.4); head.add(eye);
    empMesh(eye, empGeo("sphere", 0.105, 16, 14), white, 0, 0, 0, { scale: [0.92, 1.18, 0.5], cast: false });
    const pupil = empMesh(eye, empGeo("sphere", 0.062, 14, 12), dark, 0, -0.01, 0.045, { scale: [1, 1.25, 0.55], cast: false });
    empMesh(eye, empGeo("sphere", 0.026, 8, 8), white, 0.025, 0.045, 0.085, { cast: false });
    empMesh(eye, empGeo("sphere", 0.013, 8, 8), white, -0.025, -0.035, 0.088, { cast: false });
    const happy = empMesh(eye, empGeo("torus", 0.085, 0.02, Math.PI), dark, 0, -0.02, 0.055, { cast: false });
    happy.visible = false;
    const brow = empBox(head, 0.16, 0.035, 0.03, 0x222222, s * 0.17, 0.25, 0.42, { cast: false });
    return { eye, pupil, happy, brow, side: s };
  });
  // bochechas em cinza claro
  const cheekMat = empGrayMat(0xff9e9e, { rough: 1 });
  [-1, 1].forEach((s) =>
    empMesh(head, empGeo("sphere", 0.105, 14, 10), cheekMat, s * 0.3, -0.14, 0.36, { scale: [1, 0.62, 0.32], cast: false }));
  // boquinhas por status
  const mouths = {};
  const mkMouth = (name, arc, ry, y, scaleY = 1) => {
    const m = empMesh(head, empGeo("torus", 0.115, 0.022, arc), dark, 0, y, 0.425, { cast: false });
    m.rotation.z = ry; m.scale.y = scaleY; m.visible = false; mouths[name] = m; return m;
  };
  mkMouth("smile", Math.PI, Math.PI, -0.16);
  mkMouth("bigSmile", Math.PI, Math.PI, -0.13, 1.35);
  mkMouth("flat", Math.PI, Math.PI, -0.2, 0.28);
  mkMouth("frown", Math.PI, 0, -0.3, 0.8);
  mouths.open = empMesh(head, empGeo("sphere", 0.07, 14, 12), dark, 0, -0.22, 0.42, { scale: [0.85, 1.15, 0.4], cast: false });
  mouths.open.visible = false;
  mouths.smile.visible = true;
  // cabelo fofo (estilo determinístico) + acessório por papel
  const hairStyle = hash % 6;
  const hair = new THREE.Group(); head.add(hair);
  const cap = empMesh(hair, empGeo("sphere", 0.475, 24, 16), hairMat, 0, 0.09, -0.035, { scale: [1, 0.82, 0.96] });
  cap.geometry = new THREE.SphereGeometry(0.475, 24, 14, 0, Math.PI * 2, 0, Math.PI * 0.55);
  if (hairStyle === 0) { // topete
    for (let i = 0; i < 3; i++) {
      const tuft = empMesh(hair, empGeo("cone", 0.11, 0.34, 10), hairMat, -0.14 + i * 0.14, 0.52, 0.16);
      tuft.rotation.x = -0.45; tuft.rotation.z = -0.25 + i * 0.25;
    }
  } else if (hairStyle === 1) { // coquinho
    empMesh(hair, empGeo("sphere", 0.19, 16, 14), hairMat, 0, 0.52, -0.12);
    empMesh(hair, empGeo("torus", 0.13, 0.04), white, 0, 0.43, -0.1, { rx: Math.PI / 2.4 });
  } else if (hairStyle === 2) { // maria-chiquinha
    [-1, 1].forEach((s) => {
      empMesh(hair, empGeo("sphere", 0.17, 14, 12), hairMat, s * 0.48, 0.24, -0.02);
      const tail = empMesh(hair, empGeo("cone", 0.15, 0.48, 12), hairMat, s * 0.54, -0.08, -0.02);
      tail.rotation.x = Math.PI; tail.rotation.z = s * 0.22;
      empMesh(hair, empGeo("sphere", 0.07, 10, 8), white, s * 0.47, 0.34, 0.08);
    });
  } else if (hairStyle === 3) { // chanelzinho
    [-1, 1].forEach((s) =>
      empMesh(hair, empGeo("sphere", 0.24, 16, 14), hairMat, s * 0.4, -0.12, -0.08, { scale: [0.62, 1.35, 0.95] }));
    empMesh(hair, empGeo("box", 0.62, 0.13, 0.08), hairMat, 0, 0.34, 0.38);
  } else if (hairStyle === 4) { // cachinhos
    for (let i = 0; i < 9; i++) {
      const a = (i / 9) * Math.PI * 2;
      empMesh(hair, empGeo("sphere", 0.14, 12, 10), hairMat, Math.sin(a) * 0.34, 0.38 + (i % 3) * 0.07, Math.cos(a) * 0.3 - 0.04);
    }
  } else { // moicano fofo
    for (let i = 0; i < 5; i++)
      empMesh(hair, empGeo("sphere", 0.15, 12, 10), hairMat, 0, 0.5 - Math.abs(i - 2) * 0.045, 0.3 - i * 0.16, { scale: [0.55, 1.15, 1] });
  }
  const accessory = new THREE.Group(); head.add(accessory);
  if (kind === "programador") { // fone de ouvido
    const band = empMesh(accessory, empGeo("torus", 0.47, 0.045, Math.PI), dark, 0, 0.1, 0);
    band.rotation.z = 0;
    [-1, 1].forEach((s) => {
      empMesh(accessory, empGeo("cyl", 0.16, 0.16, 0.11, 18), empGrayMat(0x3b82f6), s * 0.48, 0.02, 0, { rz: Math.PI / 2 });
      empMesh(accessory, empGeo("cyl", 0.1, 0.1, 0.13, 16), white, s * 0.48, 0.02, 0, { rz: Math.PI / 2 });
    });
    const mic = empMesh(accessory, empGeo("cyl", 0.025, 0.025, 0.42, 8), dark, 0.42, -0.18, 0.2);
    mic.rotation.z = 0.9; mic.rotation.x = -0.5;
    empMesh(accessory, empGeo("sphere", 0.055, 10, 8), dark, 0.27, -0.3, 0.34);
  } else if (kind === "designer") { // boina + lacinho
    const beret = empMesh(accessory, empGeo("sphere", 0.4, 20, 14), empGrayMat(0xec4899), 0.1, 0.42, -0.02, { scale: [1.08, 0.42, 1.08] });
    beret.rotation.z = -0.14;
    empMesh(accessory, empGeo("cyl", 0.035, 0.035, 0.12, 8), dark, 0.1, 0.62, -0.02);
    [-1, 1].forEach((s) => {
      const wing = empMesh(accessory, empGeo("cone", 0.1, 0.24, 10), white, -0.34 + s * 0.11, 0.42, 0.28);
      wing.rotation.z = s * Math.PI / 2.2;
    });
    empMesh(accessory, empGeo("sphere", 0.055, 10, 8), dark, -0.34, 0.42, 0.3);
  } else if (kind === "pesquisador" || kind === "lider") { // óculos redondos
    [-1, 1].forEach((s) =>
      empMesh(accessory, empGeo("torus", 0.145, 0.022), dark, s * 0.17, 0.06, 0.46, { cast: false }));
    empBox(accessory, 0.12, 0.03, 0.03, 0x141414, 0, 0.1, 0.46, { cast: false });
    if (kind === "pesquisador") {
      const book = empBox(torso, 0.34, 0.44, 0.09, 0xf2f2f2, -0.42, 0.28, 0.3, { ry: 0.35 });
      empBox(torso, 0.36, 0.46, 0.04, 0x14b8a6, -0.44, 0.28, 0.27, { ry: 0.35 });
      void book;
    }
  } else if (kind === "testador") { // bonezinho pra trás + prancheta
    empMesh(accessory, empGeo("sphere", 0.47, 20, 14), empGrayMat(0xf59e0b), 0, 0.2, -0.03, { scale: [1, 0.62, 1] })
      .geometry = new THREE.SphereGeometry(0.47, 20, 12, 0, Math.PI * 2, 0, Math.PI * 0.5);
    empBox(accessory, 0.52, 0.06, 0.42, 0xd97706, 0, 0.28, -0.58, { rx: 0.16 });
    empMesh(accessory, empGeo("sphere", 0.07, 10, 8), dark, 0, 0.5, -0.03);
    empBox(torso, 0.36, 0.48, 0.05, 0x9a6b4f, 0.44, 0.24, 0.3, { ry: -0.3 });
    empBox(torso, 0.3, 0.4, 0.02, 0xffffff, 0.45, 0.24, 0.34, { ry: -0.3 });
  }
  // partículas fofas: corações/estrelas ao comemorar, zzz no soninho, pontinhos pensando
  const particles = [];
  for (let i = 0; i < 5; i++) {
    const isHeart = i % 2 === 0;
    const p = new THREE.Mesh(isHeart ? empHeartGeo() : empStarGeo(),
      new THREE.MeshBasicMaterial({ color: isHeart ? 0xff5d8f : 0xffc93c, transparent: true, opacity: 0, side: THREE.DoubleSide }));
    p.visible = false; group.add(p);
    particles.push({ mesh: p, seed: hash % 97 + i * 1.37, heart: isHeart });
  }
  const zzz = empSign(group, [{ text: "z z", size: 92, y: 130 }], 0.62, 0.42, 0.52, 2.02, 0.15, { w: 320, h: 220 });
  zzz.material.transparent = true; zzz.material.opacity = 0; zzz.visible = false;
  const think = empSign(group, [{ text: "…", size: 150, y: 150 }], 0.55, 0.4, 0.55, 2.05, 0.15, { w: 300, h: 220 });
  think.material.transparent = true; think.material.opacity = 0; think.visible = false;

  // etiqueta HTML com nome/modelo/status
  const label = document.createElement("button");
  label.type = "button";
  label.className = "empresa-label";
  label.innerHTML = `<b></b><small></small>`;
  label.querySelector("b").textContent = agent.name;
  label.style.setProperty("--agent-color", gray);
  label.dataset.pattern = agentPattern(idx);
  label.onclick = () => selectEmpresaAgent(agent.id, true);
  $("empresa-labels").appendChild(label);

  group.traverse((o) => { if (o.isMesh) { o.userData.agentId = agent.id; o.castShadow = true; } });
  return {
    agent, group, torso, head, arms, legs, eyes, mouths, label, particles, zzz, think,
    kind, hash, phase: (hash % 100) / 9, status: agent.status,
    floor: agent._floor || 1, desk: agent._desk || null,
    path: [], pathKey: "", seated: 0, blinkAt: 1 + (hash % 30) / 10, talkUntil: 0, talkWith: null,
    celebrateUntil: 0, idleSince: 0, wanderAt: 0, facing: 0, speed: 0,
  };
}
function empSetMouth(ch, name) {
  Object.entries(ch.mouths).forEach(([k, m]) => { m.visible = k === name; });
}

/* ---------- cena, câmera e controles ---------- */
function empApplyTheme() {
  if (!B || B.fallback) return;
  B.light = empIsLight();
  const pal = EMP_PALETTES[B.light ? "light" : "dark"];
  B.scene.background.set(pal.bg);
  B.scene.fog.color.set(pal.fog);
  B.themeMats.forEach((m) => { if (pal[m.userData.tone] !== undefined) m.color.set(pal[m.userData.tone]); });
  B.sun.intensity = B.light ? 0.85 : 0.95;
  B.ambient.intensity = B.light ? 0.62 : 0.72;
  B.signRedraws.forEach((fn) => { try { fn(); } catch {} });
  document.querySelectorAll("#empresa-canvas-wrap").forEach((w) =>
    w.classList.toggle("empresa-light", B.light));
}
function empViewbar() {
  const wrap = $("empresa-canvas-wrap");
  let bar = wrap.querySelector(".empresa-viewbar");
  if (!bar) {
    bar = document.createElement("div");
    bar.className = "empresa-viewbar";
    wrap.appendChild(bar);
  }
  const views = [{ id: "predio", label: "Prédio" }, { id: "recepcao", label: "Recepção" }];
  (B?.floors || []).filter((f) => f.kind === "work").forEach((f) =>
    views.push({ id: "floor:" + f.index, label: f.shortLabel || f.label }));
  views.push({ id: "reuniao", label: "Reunião" }, { id: "sala", label: "Dentro da sala" });
  bar.innerHTML = "";
  views.forEach((v) => {
    const b = document.createElement("button");
    b.type = "button"; b.className = "empresa-view-btn"; b.textContent = v.label;
    b.dataset.view = v.id;
    b.classList.toggle("active", B && B.view === v.id);
    b.onclick = () => empSetView(v.id);
    bar.appendChild(b);
  });
  const hint = document.createElement("span");
  hint.className = "empresa-view-hint";
  hint.textContent = "arraste pra girar · roda pra zoom · clique num boneco";
  bar.appendChild(hint);
}
function empCamTargetFor(view) {
  const floors = B.floors || [];
  const totalH = Math.max(1, floors.length) * EMP2.FH;
  if (view === "recepcao") return { target: [-1.2, 1.2, -0.4], radius: 20, theta: 0.14, phi: 1.16 };
  if (view === "reuniao") {
    const f = floors[floors.length - 1];
    return { target: [-1.2, (f ? f.index * EMP2.FH : totalH) + 1.1, -0.4], radius: 15, theta: 0.14, phi: 1.28 };
  }
  if (view.startsWith("floor:")) {
    const idx = Number(view.slice(6));
    return { target: [-0.8, idx * EMP2.FH + 1.2, -0.5], radius: 23, theta: 0.12, phi: 1.18 };
  }
  if (view === "sala") {
    const ch = B.chars.get(empresaSelected) || [...B.chars.values()][0];
    if (ch) {
      const p = ch.group.position;
      return { target: [p.x, p.y + 1.0, p.z], radius: 5.6, theta: 0.16, phi: 1.24 };
    }
  }
  return { target: [0, totalH * 0.46, -0.4], radius: 34 + floors.length * 4, theta: 0.24, phi: 1.0 };
}
function empSetView(view, instant = false) {
  if (!B || B.fallback) return;
  try { empSetViewInner(view, instant); } catch (e) { empSafeFail(e); }
}
function empSafeFail(e) {
  try {
    if (B && !B.fallback) {
      cancelAnimationFrame(B.raf);
      B.renderer?.domElement?.remove();
    }
  } catch {}
  empresaFallback("A vista 3D tropeçou (" + (e?.message || e) + ") — prédio em lista por andar, o resto do app segue normal:");
}
function empSetViewInner(view, instant = false) {
  B.view = view;
  const c = empCamTargetFor(view);
  B.camGoal = { target: new THREE.Vector3(...c.target), radius: c.radius, theta: c.theta, phi: c.phi };
  if (instant || !animationsOn()) {
    B.cam.target.copy(B.camGoal.target);
    B.cam.radius = B.camGoal.radius; B.cam.theta = B.camGoal.theta; B.cam.phi = B.camGoal.phi;
  }
  empViewbar();
}
function empFocusAgent(id) {
  const ch = B?.chars.get(id);
  if (!ch || B.fallback) return;
  const p = ch.group.position;
  B.view = "sala";
  B.camGoal = { target: new THREE.Vector3(p.x, p.y + 1.0, p.z), radius: 5.6, theta: 0.16, phi: 1.24 };
  empViewbar();
}
function empFocusFloor(index) { empSetView(index === 0 ? "recepcao" : "floor:" + index); }

initEmpresaScene = function () {
  if (B && !B.fallback) { empresaResize(); empPollProjeto2(); return; }
  if (B?.fallback && !new URLSearchParams(location.search).has("empresa2d") && window.THREE) B = null;
  if (B) { empresaSyncCharacters(); return; }
  const wrap = $("empresa-canvas-wrap");
  if (!window.THREE || new URLSearchParams(location.search).has("empresa2d")) {
    empresaFallback("3D indisponível neste aparelho — prédio em lista por andar:");
    return;
  }
  let renderer;
  try {
    renderer = new THREE.WebGLRenderer({ antialias: true, powerPreference: "high-performance" });
  } catch {
    empresaFallback("3D indisponível neste aparelho — prédio em lista por andar:");
    return;
  }
  const buildStart = performance.now();
  renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, 1.25));
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.type = THREE.PCFSoftShadowMap;
  renderer.domElement.id = "empresa-canvas";
  renderer.domElement.setAttribute("aria-label", "Prédio 3D da Empresa FreeCode");
  wrap.insertBefore(renderer.domElement, wrap.firstChild);
  const scene = new THREE.Scene();
  const camera = new THREE.PerspectiveCamera(42, 1.6, 0.1, 140);
  B = {
    renderer, scene, camera, chars: new Map(), floors: [], groups: [], p2Runs: [], polling: false,
    matCache: new Map(), geoCache: new Map(), themeMats: [], signRedraws: [],
    light: empIsLight(), t: 0, last: performance.now(), raf: 0, view: "predio",
    cam: { target: new THREE.Vector3(0, 5, -0.4), radius: 40, theta: 0.24, phi: 0.88 },
    camGoal: null, signature: "", buildMs: 0, fps: 0, frames: 0, fpsAt: performance.now(),
    elevator: null, building: null, pointers: new Map(), dragDist: 0,
  };
  scene.background = new THREE.Color(EMP_PALETTES[B.light ? "light" : "dark"].bg);
  scene.fog = new THREE.Fog(scene.background.getHex(), 34, 72);
  B.ambient = new THREE.AmbientLight(0xffffff, B.light ? 0.95 : 0.72);
  scene.add(B.ambient);
  B.sun = new THREE.DirectionalLight(0xffe8c0, 0.95);
  B.sun.position.set(10, 18, 14);
  B.sun.castShadow = true;
  B.sun.shadow.mapSize.set(512, 512);
  B.sun.shadow.camera.left = -16; B.sun.shadow.camera.right = 16;
  B.sun.shadow.camera.top = 24; B.sun.shadow.camera.bottom = -4;
  B.sun.shadow.camera.far = 55; B.sun.shadow.bias = -0.0004;
  scene.add(B.sun);
  const fill = new THREE.PointLight(0xffffff, 0.35, 45);
  fill.position.set(-10, 9, 12); scene.add(fill);
  // chão do entorno
  const ground = new THREE.Mesh(empGeo("plane", 70, 46), empMat("grass"));
  ground.rotation.x = -Math.PI / 2; ground.position.set(0, -0.56, 4);
  ground.receiveShadow = true; scene.add(ground);

  // controles: arrastar orbita, roda/pinça zoom, clique seleciona
  const el = renderer.domElement;
  el.style.touchAction = "none";
  el.addEventListener("webglcontextlost", (e) => {
    e.preventDefault();
    try { cancelAnimationFrame(B.raf); } catch {}
    const p2 = B.p2Runs;
    el.remove();
    empresaFallback("O 3D perdeu o contexto de vídeo neste aparelho — prédio em lista por andar (o app continua normal):");
    if (B) B.p2Runs = p2 || B.p2Runs;
  });
  el.addEventListener("pointerdown", (e) => {
    el.setPointerCapture(e.pointerId);
    B.pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
    B.dragDist = 0;
  });
  el.addEventListener("pointermove", (e) => {
    const prev = B.pointers.get(e.pointerId);
    if (!prev) return;
    const dx = e.clientX - prev.x, dy = e.clientY - prev.y;
    B.pointers.set(e.pointerId, { x: e.clientX, y: e.clientY });
    B.dragDist += Math.abs(dx) + Math.abs(dy);
    if (B.pointers.size === 1) {
      B.cam.theta = empClamp(B.cam.theta - dx * 0.005, -1.05, 1.05);
      B.cam.phi = empClamp(B.cam.phi - dy * 0.004, 0.55, 1.42);
      B.camGoal = null;
    } else if (B.pointers.size === 2) {
      const pts = [...B.pointers.values()];
      const dist = Math.hypot(pts[0].x - pts[1].x, pts[0].y - pts[1].y);
      if (B.pinchDist) B.cam.radius = empClamp(B.cam.radius * (B.pinchDist / Math.max(20, dist)), 4.2, 52);
      B.pinchDist = dist; B.camGoal = null;
    }
  });
  const endPointer = (e) => {
    const wasClick = B.dragDist < 7 && B.pointers.size === 1;
    B.pointers.delete(e.pointerId);
    if (B.pointers.size < 2) B.pinchDist = 0;
    if (!wasClick) return;
    const rect = el.getBoundingClientRect();
    const mouse = new THREE.Vector2(((e.clientX - rect.left) / rect.width) * 2 - 1,
      -((e.clientY - rect.top) / rect.height) * 2 + 1);
    const ray = new THREE.Raycaster();
    ray.setFromCamera(mouse, camera);
    const charHits = ray.intersectObjects([...B.chars.values()].map((c) => c.group), true);
    if (charHits.length) {
      let obj = charHits[0].object;
      while (obj && !obj.userData.agentId) obj = obj.parent;
      if (obj) { selectEmpresaAgent(obj.userData.agentId, true); empFocusAgent(obj.userData.agentId); return; }
    }
    const floorHits = ray.intersectObjects(B.building ? [B.building] : [], true)
      .filter((h) => h.object.userData.floorIndex !== undefined);
    if (floorHits.length) empFocusFloor(floorHits[0].object.userData.floorIndex);
  };
  el.addEventListener("pointerup", endPointer);
  el.addEventListener("pointercancel", (e) => B.pointers.delete(e.pointerId));
  el.addEventListener("wheel", (e) => {
    e.preventDefault();
    B.cam.radius = empClamp(B.cam.radius * (e.deltaY > 0 ? 1.09 : 0.92), 4.2, 52);
    B.camGoal = null;
  }, { passive: false });
  el.addEventListener("dblclick", () => empSetView("sala"));
  new MutationObserver(() => empApplyTheme())
    .observe(document.documentElement, { attributes: true, attributeFilter: ["class", "style", "data-theme"] });

  empRebuildBuilding(true);
  empLoadBlender();
  B.buildMs = Math.round(performance.now() - buildStart);
  empSetView("predio", true);
  empresaResize();
  empresaLoop();
  empPollProjeto2();
  if (!B.pollTimer) B.pollTimer = setInterval(empPollProjeto2, 2500);
};

function empFloorPlan(groups) {
  const floors = [{ index: 0, kind: "recepcao", label: "Térreo · Recepção", shortLabel: "Recepção" }];
  groups.forEach((g, i) => floors.push({
    index: i + 1, kind: "work", group: g,
    label: `${i + 1}º andar · ${g.title}`, shortLabel: g.kind === "equipe" ? "Equipe" : g.kind === "canvas" ? "Canvas" : "Projeto v2",
  }));
  floors.push({ index: floors.length, kind: "reuniao", label: `${floors.length}º andar · Reunião`, shortLabel: "Reunião" });
  return floors.slice(0, EMP2.maxFloors);
}

/* funde meshes estáticos do prédio por material: centenas de caixas viram
   poucas chamadas de desenho. Elevador, telas e placas ficam fora. */
function empMergeStatic(root) {
  const groups = new Map();
  root.updateMatrixWorld(true);
  root.traverse((o) => {
    if (!o.isMesh || o.isInstancedMesh || o.userData.noMerge) return;
    const key = o.material.uuid + "|" + (o.castShadow ? 1 : 0) + (o.receiveShadow ? 1 : 0);
    if (!groups.has(key)) groups.set(key, { mat: o.material, cast: o.castShadow, recv: o.receiveShadow, items: [] });
    groups.get(key).items.push(o);
  });
  for (const g of groups.values()) {
    if (g.items.length < 2) continue;
    const pos = [], nor = [], uv = [];
    for (const o of g.items) {
      const geo = o.geometry.index ? o.geometry.toNonIndexed() : o.geometry.clone();
      geo.applyMatrix4(o.matrixWorld);
      pos.push(...geo.attributes.position.array);
      nor.push(...geo.attributes.normal.array);
      if (geo.attributes.uv) uv.push(...geo.attributes.uv.array);
      else for (let i = 0; i < geo.attributes.position.count; i++) uv.push(0, 0);
      o.parent.remove(o);
    }
    const merged = new THREE.BufferGeometry();
    merged.setAttribute("position", new THREE.Float32BufferAttribute(pos, 3));
    merged.setAttribute("normal", new THREE.Float32BufferAttribute(nor, 3));
    merged.setAttribute("uv", new THREE.Float32BufferAttribute(uv, 2));
    const mesh = new THREE.Mesh(merged, g.mat);
    mesh.castShadow = g.cast; mesh.receiveShadow = g.recv;
    root.add(mesh);
  }
}

function empRebuildBuilding(force = false) {
  if (!B || B.fallback) return;
  const groups = empGroups();
  const floors = empFloorPlan(groups);
  const signature = floors.map((f) => f.kind + ":" + (f.group?.id || "") + ":" +
    (f.group?.agents || []).map((a) => a.id + "@" + (a.folder || a.room)).join(",")).join("|");
  B.groups = groups;
  if (!force && signature === B.signature) { empSyncAgentStates(groups); return; }
  const oldChars = B.chars;
  if (B.building) {
    B.scene.remove(B.building);
    oldChars.forEach((ch) => ch.label.remove());
    B.building.traverse((o) => {
      if (o.isMesh) { o.geometry?.dispose(); }
    });
  }
  B.signature = signature;
  B.floors = floors;
  B.building = new THREE.Group();
  B.scene.add(B.building);
  B.chars = new Map();
  floors.forEach((floor) => {
    if (floor.kind === "recepcao") empBuildReception(B.building, floor);
    else if (floor.kind === "reuniao") empBuildMeeting(B.building, floor);
    else empBuildWorkFloor(B.building, floor);
  });
  empBuildElevatorAndStairs(B.building, floors.length);
  empBuildExterior(B.building, floors.length);
  B.building.traverse((o) => { if (o.userData.screen) o.userData.noMerge = true; });
  empMergeStatic(B.building);
  // personagens (reaproveita posição de quem já existia)
  let idx = 0;
  floors.filter((f) => f.kind === "work").forEach((floor) => {
    floor.group.agents.forEach((agent) => {
      const ch = empMakeCharacter(agent, idx++);
      const old = oldChars.get(agent.id);
      if (old) ch.group.position.copy(old.group.position);
      else if (agent._desk) ch.group.position.set(agent._desk.chairPos.x, agent._desk.chairPos.y, agent._desk.chairPos.z - 0.4);
      ch.floor = floor.index;
      B.building.add(ch.group);
      B.chars.set(agent.id, ch);
    });
  });
  empSyncAgentStates(groups);
  empViewbar();
  empApplyTheme();
}
function empSyncAgentStates(groups) {
  const byId = new Map();
  (groups || B.groups || []).forEach((g) => g.agents.forEach((a) => byId.set(a.id, a)));
  B.chars.forEach((ch, id) => {
    const a = byId.get(id);
    if (!a) return;
    const prev = ch.status;
    ch.agent = a;
    ch.status = a.status;
    if (prev !== "pronto" && a.status === "pronto") ch.celebrateUntil = B.t + 14;
    if (a._desk) ch.desk = a._desk;
    const icon = EMP2.statusIcon[a.status] || "●";
    ch.label.querySelector("b").textContent = a.name;
    ch.label.querySelector("small").textContent =
      `${icon} ${TEAM_STATUS_LABEL[a.status] || a.status} · ${a.modelName}`;
    ch.label.title = `${a.name} — ${TEAM_STATUS_LABEL[a.status] || a.status}${a.detail ? " · " + a.detail : ""}`;
    ch.label.classList.toggle("sel", empresaSelected === id);
    ch.label.classList.toggle("st-aguardando", a.status === "aguardando");
    if (ch.desk?.screen && ch._screenStatus !== a.status) {
      ch._screenStatus = a.status;
      const screenBg = { trabalhando: "#0f2a3d", aguardando: "#7a4a12", pronto: "#14532d",
        erro: "#7f1d1d", cancelado: "#3f3f46", pausado: "#312e81", fila: "#1e293b" }[a.status] || "#0f2a3d";
      const oldMat = ch.desk.screen.material;
      ch.desk.screen.material = new THREE.MeshBasicMaterial({
        map: empPatternTexture(screenBg, a.status === "trabalhando" ? 3 : 4, false, 0.55),
      });
      ch.desk.screen.material.map.repeat.set(2.4, 1.4);
      if (oldMat) { oldMat.map?.dispose(); oldMat.dispose(); }
    }
  });
  // conversa recente do Projeto v2: bonecos se viram um pro outro
  (B.p2Runs || []).forEach((run) => {
    const msgs = (run.messages || []).slice(-4);
    msgs.forEach((m) => {
      if (!m.fromId || !m.toId || Date.now() - (m.at || 0) > 45000) return;
      const from = B.chars.get(`p2:${run.id}:${m.fromId}`);
      const to = B.chars.get(`p2:${run.id}:${m.toId}`);
      if (from && to) {
        from.talkUntil = B.t + 5; from.talkWith = to.agent.id; from.talkText = m.text;
        to.talkUntil = B.t + 5; to.talkWith = from.agent.id;
      }
    });
  });
}
empresaSyncCharacters = function () {
  if (!B) return;
  if (B.fallback) { empRenderFallback(); return; }
  empRebuildBuilding(false);
};
empresaResize = function () {
  if (!B || B.fallback) return;
  const wrap = $("empresa-canvas-wrap");
  const w = Math.max(320, wrap.clientWidth), h = Math.max(300, wrap.clientHeight);
  B.renderer.setSize(w, h);
  B.camera.aspect = w / h;
  B.camera.updateProjectionMatrix();
};
empresaFallback = function (msg) {
  const fb = $("empresa-fallback");
  fb.classList.remove("hidden");
  fb.innerHTML = `<p class="hint"></p><div class="empresa-fallback-building"></div>`;
  fb.querySelector(".hint").textContent = msg;
  B = { fallback: true, chars: new Map(), p2Runs: B?.p2Runs || [], floors: [], groups: [] };
  empRenderFallback();
  empPollProjeto2();
  if (!B.pollTimer) B.pollTimer = setInterval(empPollProjeto2, 2500);
};
function empRenderFallback() {
  const box = document.querySelector(".empresa-fallback-building");
  if (!box) return;
  const groups = empGroups();
  B.groups = groups;
  B.floors = empFloorPlan(groups);
  box.innerHTML = "";
  [...B.floors].reverse().forEach((floor) => {
    const sec = document.createElement("section");
    sec.className = "empresa-fallback-floor floor-" + floor.kind;
    const h = document.createElement("h4"); h.textContent = floor.label; sec.appendChild(h);
    const agents = floor.group?.agents || [];
    if (!agents.length) {
      const p = document.createElement("p"); p.className = "hint";
      p.textContent = floor.kind === "recepcao" ? "Entrada, sofás e balcão." : "Mesa grande pra integrar e comemorar.";
      sec.appendChild(p);
    }
    agents.forEach((a, i) => {
      const d = document.createElement("button");
      d.type = "button";
      d.className = "empresa-fallback-agent st-" + a.status;
      d.innerHTML = `<span class="empresa-mini-boneco" data-pattern="${agentPattern(i)}" style="--agent-color:${agentColor(a, i)}"><i></i></span>
        <span class="team-agent-main"><b></b><small></small></span>
        <span class="team-status st-${a.status}"></span>`;
      d.querySelector("b").textContent = a.name;
      d.querySelector("small").textContent = `${a.room} · ${a.modelName} · ${a.detail || ""}`;
      d.querySelector(".team-status").textContent = `${EMP2.statusIcon[a.status] || "●"} ${TEAM_STATUS_LABEL[a.status] || a.status}`;
      d.onclick = () => selectEmpresaAgent(a.id, true);
      sec.appendChild(d);
    });
    box.appendChild(sec);
  });
}
const empSelectInner = function (id, scroll) {
  const ch = B?.chars?.get(id);
  const agent = ch?.agent || (B?.groups || []).flatMap((g) => g.agents).find((a) => a.id === id);
  if (!agent || agent.source === "equipe") {
    empOldSelect(agent ? agent.rawId : id, scroll);
    if (ch) empFocusAgent(id);
    return;
  }
  empresaSelected = id;
  const box = $("empresa-detail");
  if (!box) return;
  box.classList.remove("hidden");
  box.innerHTML = `<h4><span class="team-dot" data-pattern="${agentPattern(agent.idx || 0)}" style="background-color:${agentColor(agent, agent.idx || 0)}"></span><span></span></h4>
    <p class="hint"></p><div class="empresa-detail-body"></div>
    <button type="button" class="btn-secondary empresa-open-source"></button>`;
  box.querySelector("h4 span:last-child").textContent =
    `${agent.name} — ${EMP2.statusIcon[agent.status] || ""} ${TEAM_STATUS_LABEL[agent.status] || agent.status}`;
  box.querySelector(".hint").textContent =
    `${agent.source === "projeto2" ? "Projeto v2" : "Canvas"} · sala ${agent.room} · modelo ${agent.modelName}` +
    (agent.folder ? ` · pasta ${agent.folder}` : "") + (agent.detail ? ` · ${agent.detail}` : "");
  box.querySelector(".empresa-detail-body").innerHTML =
    renderMarkdown(agent.error ? "Erro: " + agent.error : (agent.result || agent.detail || "Ainda trabalhando na parte dele…"));
  const btn = box.querySelector(".empresa-open-source");
  btn.textContent = agent.source === "projeto2" ? "Abrir no Projeto v2 (aprovações e chat)" : "Abrir o Canvas";
  btn.onclick = () => {
    if (agent.source === "projeto2" && window.fcProjeto2) window.fcProjeto2.open();
    else if (window.FCStudio) window.FCStudio.open("canvas");
  };
  document.querySelectorAll("#empresa-agents .team-agent-row").forEach((r) => r.classList.remove("sel"));
  if (ch) empFocusAgent(id);
  if (scroll && empresaOpen) box.scrollIntoView({ block: "nearest", behavior: "smooth" });
};
selectEmpresaAgent = function (id, scroll) {
  try { empSelectInner(id, scroll); }
  catch (e) { try { empOldSelect(id, scroll); } catch {} }
};

/* ---------- movimento, elevador e poses fofas ---------- */
function empRoute(ch, dest) {
  // dest: {x,y,z,floor,sit}
  const p = ch.group.position;
  const fromFloor = Math.round(p.y / EMP2.FH);
  const pts = [];
  const corridorZ = 2.35, lobby = { x: 6.55, z: 2.35 }, cabin = { x: B.elevator.x, z: B.elevator.z };
  if (fromFloor !== dest.floor) {
    if (Math.abs(p.z - corridorZ) > 0.25) pts.push({ x: p.x, y: fromFloor * EMP2.FH, z: corridorZ });
    pts.push({ x: lobby.x, y: fromFloor * EMP2.FH, z: lobby.z });
    pts.push({ x: cabin.x, y: fromFloor * EMP2.FH, z: cabin.z, elevator: "enter" });
    pts.push({ x: cabin.x, y: dest.floor * EMP2.FH, z: cabin.z, elevator: "ride" });
    pts.push({ x: lobby.x, y: dest.floor * EMP2.FH, z: lobby.z, elevator: "exit" });
    pts.push({ x: dest.x, y: dest.floor * EMP2.FH, z: corridorZ });
  } else if (Math.abs(p.x - dest.x) > 1.6 && Math.abs(p.z - corridorZ) > 0.3 && Math.abs(dest.z - corridorZ) > 0.3) {
    pts.push({ x: p.x, y: dest.y, z: corridorZ });
    pts.push({ x: dest.x, y: dest.y, z: corridorZ });
  }
  pts.push({ x: dest.x, y: dest.y, z: dest.z, sit: !!dest.sit });
  return pts;
}
function empDesiredSpot(ch) {
  const desk = ch.desk;
  const meeting = B.floors[B.floors.length - 1];
  const spots = meeting?.meetingSpots || [];
  const spot = spots[(ch.hash + (ch.agent.idx || 0)) % Math.max(1, spots.length)] ||
    { x: -1, y: (B.floors.length - 1) * EMP2.FH, z: 1.8 };
  switch (ch.status) {
    case "trabalhando": case "erro": case "cancelado": case "pausado":
      return desk ? { ...desk.chairPos, floor: ch.floor, sit: true } : null;
    case "aguardando":
      return desk ? { x: desk.deskPos.x - 1.25, y: desk.deskPos.y, z: desk.deskPos.z + 0.75, floor: ch.floor } : null;
    case "pronto":
      return { ...spot, floor: meeting.index };
    default: { // fila: recepção/corredor, passeando ou cochilando no sofá
      if (B.t < ch.wanderAt && ch.wanderSpot) return ch.wanderSpot;
      const sofa = (ch.hash % 3) === 0;
      ch.wanderSpot = sofa
        ? { x: 1.1 + (ch.hash % 3) * 0.7, y: 0, z: -2.05, floor: 0, sit: true, sofa: true }
        : { x: -6 + (ch.hash % 11), y: 0, z: 2.35, floor: 0 };
      ch.wanderAt = B.t + 7 + (ch.hash % 6);
      return ch.wanderSpot;
    }
  }
}
function empMoveChar(ch, dt, anim) {
  const dest = empDesiredSpot(ch);
  if (!dest) return false;
  const key = [dest.floor, dest.x.toFixed(2), dest.z.toFixed(2), dest.sit ? 1 : 0].join(":");
  if (key !== ch.pathKey) {
    ch.pathKey = key;
    ch.path = empRoute(ch, dest);
    ch.destSit = !!dest.sit;
  }
  const p = ch.group.position;
  let walking = false;
  while (ch.path.length) {
    const target = ch.path[0];
    if (target.elevator === "ride") {
      // espera a cabine, entra no grupo de passageiros e sobe junto
      B.elevator.targetY = target.y;
      const cabinHere = Math.abs(B.elevator.y - p.y) < 0.08;
      if (!cabinHere && !B.elevator.riders.has(ch.agent.id)) { ch.waitingElevator = true; break; }
      B.elevator.riders.add(ch.agent.id);
      ch.waitingElevator = false;
      const dy = target.y - p.y;
      if (Math.abs(dy) < 0.04) {
        p.y = target.y; B.elevator.riders.delete(ch.agent.id); ch.path.shift(); continue;
      }
      const step = empClamp(dy, -dt * 3.4, dt * 3.4);
      p.y += step;
      B.elevator.y = p.y; B.elevator.targetY = target.y;
      ch.facing = 0; // de frente pra porta
      walking = false;
      break;
    }
    const dx = target.x - p.x, dz = target.z - p.z, dy = target.y - p.y;
    const dist = Math.hypot(dx, dz);
    if (dist < 0.09 && Math.abs(dy) < 0.09) {
      p.x = target.x; p.z = target.z; p.y = target.y;
      ch.path.shift();
      continue;
    }
    walking = true;
    const speed = anim ? 3.5 : 80;
    const stepLen = Math.min(dist, speed * dt);
    if (dist > 0.001) {
      p.x += (dx / dist) * stepLen;
      p.z += (dz / dist) * stepLen;
      ch.facing = Math.atan2(dx, dz);
    }
    p.y += empClamp(dy, -speed * dt, speed * dt);
    break;
  }
  ch.walking = walking;
  ch.seatedTarget = (!walking && ch.path.length === 0 && ch.destSit) ? 1 : 0;
  ch.seated = empLerp(ch.seated, ch.seatedTarget, Math.min(1, dt * (anim ? 7 : 60)));
  return walking;
}
function empPoseChar(ch, dt, anim) {
  const t = B.t + ch.phase;
  const g = ch.group;
  const walking = !!ch.walking;
  const seated = ch.seated;
  const talking = B.t < ch.talkUntil;
  const thinking = ch.status === "trabalhando" &&
    /planej|pens|pesquis|lendo|analis|revis/i.test(ch.agent.detail || "");
  const sleeping = ch.status === "pausado" || (ch.status === "fila" && ch.wanderSpot?.sofa && !walking);
  const celebrating = ch.status === "pronto" && !walking;
  const waving = ch.status === "aguardando" && !walking;
  const typing = ch.status === "trabalhando" && seated > 0.7 && !thinking;

  // direção: conversa vira pro colega; sentado olha pro PC/câmera; erro abaixa
  let face = ch.facing;
  if (talking && ch.talkWith && B.chars.get(ch.talkWith)) {
    const o = B.chars.get(ch.talkWith).group.position;
    face = Math.atan2(o.x - g.position.x, o.z - g.position.z);
  } else if (seated > 0.5) face = 0.12;
  else if (celebrating || waving) face = 0;
  g.rotation.y = empAngleLerp(g.rotation.y, face, Math.min(1, dt * (anim ? 8 : 60)));

  const swing = anim && walking ? Math.sin(t * 10.5) : 0;
  const bounce = !anim ? 0
    : walking ? Math.abs(Math.sin(t * 10.5)) * 0.075
    : celebrating ? Math.abs(Math.sin(t * 7.2)) * 0.22
    : sleeping ? Math.sin(t * 1.7) * 0.018
    : Math.sin(t * 2.3) * 0.02;
  const floorY = Math.round(g.position.y / EMP2.FH) * EMP2.FH;
  if (!ch.path.length || ch.path[0]?.elevator !== "ride")
    g.position.y = empLerp(g.position.y, floorY + seated * 0.14 + bounce, Math.min(1, dt * 12));
  g.rotation.z = anim && walking ? Math.sin(t * 10.5) * 0.045 : anim && celebrating ? Math.sin(t * 7.2) * 0.06 : 0;

  const lerpRot = (obj, axis, target, speed = 11) => {
    obj.rotation[axis] = empLerp(obj.rotation[axis], target, Math.min(1, dt * (anim ? speed : 60)));
  };
  // perninhas: andar, sentar (coxa pra frente, canela pra baixo), pular
  ch.legs.forEach((leg, i) => {
    const s = i === 0 ? 1 : -1;
    lerpRot(leg.hip, "x", seated > 0.4 ? -1.42 * seated : swing * 0.72 * s + (celebrating ? -0.25 : 0));
    lerpRot(leg.knee, "x", seated > 0.4 ? 1.38 * seated : Math.max(0, -swing * s) * 0.85 + (celebrating ? 0.35 : 0));
    lerpRot(leg.hip, "z", celebrating ? s * 0.16 : s * 0.03);
  });
  // bracinhos por estado
  ch.arms.forEach((arm, i) => {
    const s = arm.side;
    let shX = walking ? -swing * 0.75 * (i === 0 ? 1 : -1) : Math.sin(t * 2.1 + i) * 0.06;
    let shZ = s * 0.2, elX = -0.18;
    if (typing) {
      shX = -1.02 + Math.sin(t * (11 + i * 1.7)) * 0.13;
      shZ = s * 0.34; elX = -0.55 + Math.cos(t * (12.4 + i)) * 0.18;
    } else if (thinking && seated > 0.4) {
      if (i === 1) { shX = -0.72; shZ = s * 0.52; elX = -2.15; } // mãozinha no queixo
      else { shX = -0.9; elX = -0.5; }
    } else if (celebrating) {
      shX = -2.85 + Math.sin(t * 7.2 + i * 1.4) * 0.34;
      shZ = s * (0.42 + Math.sin(t * 7.2) * 0.12); elX = -0.22;
    } else if (waving) {
      if (i === 1) { shX = -2.65; shZ = s * (0.55 + Math.sin(t * 9) * 0.38); elX = -0.25; }
      else { shX = -0.25; elX = -0.4; }
    } else if (talking) {
      shX = -0.62 + Math.sin(t * 6.4 + i * 2.2) * 0.28;
      shZ = s * 0.46; elX = -0.75 + Math.cos(t * 5.6 + i) * 0.24;
    } else if (sleeping) {
      shX = -0.32; shZ = s * 0.3; elX = -0.85;
    } else if (ch.status === "erro" || ch.status === "cancelado") {
      shX = 0.22; shZ = s * 0.12; elX = -0.08;
    } else if (seated > 0.4) {
      shX = -0.82; shZ = s * 0.32; elX = -0.5;
    }
    lerpRot(arm.shoulder, "x", shX, 13);
    lerpRot(arm.shoulder, "z", shZ, 13);
    lerpRot(arm.elbow, "x", elX, 13);
  });
  // cabecinha e rostinho
  const headTilt = ch.status === "erro" || ch.status === "cancelado" ? 0.42
    : sleeping ? 0.3 + Math.sin(t * 1.7) * 0.05
    : thinking ? 0.16
    : typing ? 0.1 + Math.sin(t * 2.4) * 0.035
    : celebrating ? -0.14
    : talking ? Math.sin(t * 5.2) * 0.07 : Math.sin(t * 1.9) * 0.03;
  lerpRot(ch.head, "x", headTilt, 9);
  lerpRot(ch.head, "z", thinking ? 0.14 : sleeping ? 0.18 : celebrating ? Math.sin(t * 7.2) * 0.08 : 0, 9);
  const happyEyes = celebrating || (talking && ch.status === "pronto");
  const blink = anim && !sleeping && ((B.t + ch.blinkAt) % 3.7) < 0.11;
  ch.eyes.forEach((e) => {
    e.eye.visible = !happyEyes;
    e.happy.visible = happyEyes;
    const sy = sleeping ? 0.08 : blink ? 0.1 : ch.status === "aguardando" ? 1.14 : 1;
    e.eye.scale.y = empLerp(e.eye.scale.y, sy, Math.min(1, dt * 22));
    e.pupil.position.x = empClamp(Math.sin(t * 0.9 + ch.phase) * 0.018, -0.02, 0.02);
    e.brow.rotation.z = e.side * (ch.status === "erro" ? -0.42 : ch.status === "aguardando" ? 0.22 : 0.05);
    e.brow.position.y = ch.status === "aguardando" ? 0.3 : 0.25;
  });
  empSetMouth(ch,
    celebrating ? "bigSmile"
    : talking ? (Math.sin(t * 9) > 0 ? "open" : "smile")
    : ch.status === "erro" || ch.status === "cancelado" ? "frown"
    : ch.status === "aguardando" ? "open"
    : sleeping ? "flat"
    : thinking ? "flat" : "smile");
  // partículas fofas
  ch.particles.forEach((p, i) => {
    const active = anim && celebrating;
    p.mesh.visible = active;
    if (!active) return;
    const cycle = ((B.t * 0.55 + p.seed) % 1);
    const a = p.seed * 2.4 + B.t * 1.6;
    p.mesh.position.set(Math.sin(a) * (0.42 + cycle * 0.3), 1.72 + cycle * 0.85, 0.25 + Math.cos(a) * 0.18);
    p.mesh.rotation.z = Math.sin(B.t * 3 + i) * 0.45;
    p.mesh.scale.setScalar(0.75 + cycle * 0.75);
    p.mesh.material.opacity = Math.sin(cycle * Math.PI) * 0.95;
    p.mesh.lookAt(B.camera.position);
  });
  const showZ = anim && sleeping;
  ch.zzz.visible = showZ;
  if (showZ) {
    ch.zzz.material.opacity = 0.55 + Math.sin(t * 2.2) * 0.35;
    ch.zzz.position.y = 2.0 + Math.sin(t * 1.7) * 0.07;
    ch.zzz.lookAt(B.camera.position);
  }
  const showThink = anim && thinking && seated > 0.4;
  ch.think.visible = showThink;
  if (showThink) {
    ch.think.material.opacity = 0.65 + Math.sin(t * 4) * 0.3;
    ch.think.lookAt(B.camera.position);
  }
  ch.pose = celebrating ? "comemorando" : sleeping ? "soninho" : thinking ? "pensando"
    : typing ? "digitando" : waving ? "acenando" : talking ? "conversando"
    : walking ? "andando" : seated > 0.5 ? "sentado" : "em-pe";
}
function empAnimateElevator(dt, anim) {
  const ev = B.elevator;
  if (!ev) return;
  if (!ev.riders.size) {
    // cabine vazia busca quem está esperando; sem ninguém, volta pro térreo
    const waiting = [...B.chars.values()].find((c) => c.waitingElevator);
    ev.targetY = waiting ? waiting.group.position.y : 0;
    const dy = ev.targetY - ev.y;
    ev.y += empClamp(dy, -dt * (anim ? 3.4 : 80), dt * (anim ? 3.4 : 80));
  }
  ev.group.position.y = ev.y;
  const open = ev.riders.size > 0 || [...B.chars.values()].some((c) => c.waitingElevator);
  const doorX = open ? 0.68 : 0.38;
  ev.doorL.position.x = empLerp(ev.doorL.position.x, -doorX, Math.min(1, dt * 8));
  ev.doorR.position.x = empLerp(ev.doorR.position.x, doorX, Math.min(1, dt * 8));
}
empresaLoop = function () {
  if (!B || B.fallback) return;
  cancelAnimationFrame(B.raf);
  const step = (now) => {
    try { empStep(now); } catch (e) { empSafeFail(e); }
  };
  const empStep = (now) => {
    B.raf = requestAnimationFrame(step);
    if (!empresaOpen) { B.last = now; return; }
    const dt = Math.min(0.5, Math.max(0.001, (now - B.last) / 1000));
    B.last = now;
    B.t += dt;
    B.frames++;
    if (now - B.fpsAt >= 1000) {
      B.fps = Math.round(B.frames * 1000 / (now - B.fpsAt));
      B.frames = 0; B.fpsAt = now;
    }
    const anim = animationsOn();
    let rest = dt;
    while (rest > 0) {
      const stepDt = Math.min(0.05, rest);
      B.chars.forEach((ch) => empMoveChar(ch, stepDt, anim));
      empAnimateElevator(stepDt, anim);
      rest -= stepDt;
    }
    B.chars.forEach((ch) => empPoseChar(ch, Math.min(dt, 0.05), anim));
    // câmera suave
    if (B.camGoal) {
      const k = Math.min(1, dt * (anim ? 3.2 : 60));
      B.cam.target.lerp(B.camGoal.target, k);
      B.cam.radius = empLerp(B.cam.radius, B.camGoal.radius, k);
      B.cam.theta = empLerp(B.cam.theta, B.camGoal.theta, k);
      B.cam.phi = empLerp(B.cam.phi, B.camGoal.phi, k);
      if (B.cam.target.distanceTo(B.camGoal.target) < 0.03) B.camGoal = null;
    }
    const sp = Math.sin(B.cam.phi), cp = Math.cos(B.cam.phi);
    B.camera.position.set(
      B.cam.target.x + B.cam.radius * sp * Math.sin(B.cam.theta),
      B.cam.target.y + B.cam.radius * cp,
      B.cam.target.z + B.cam.radius * sp * Math.cos(B.cam.theta));
    B.camera.lookAt(B.cam.target);
    B.renderer.render(B.scene, B.camera);
    // etiquetas acompanham os bonecos
    const wrap = $("empresa-canvas-wrap");
    const rect = wrap.getBoundingClientRect();
    wrap.classList.toggle("empresa-far", B.cam.radius > 30);
    B.chars.forEach((ch) => {
      const v = new THREE.Vector3();
      ch.group.getWorldPosition(v);
      v.y += 2.12 * ch.group.scale.y;
      v.project(B.camera);
      const visible = v.z < 1 && Math.abs(v.x) < 1.08 && Math.abs(v.y) < 1.12;
      ch.label.style.display = visible ? "" : "none";
      if (visible) {
        ch.label.style.left = ((v.x * 0.5 + 0.5) * rect.width) + "px";
        ch.label.style.top = ((-v.y * 0.5 + 0.5) * rect.height) + "px";
        const dist = B.camera.position.distanceTo(ch.group.position);
        ch.label.style.opacity = dist > 30 ? "0.72" : "1";
        ch.label.style.zIndex = String(100 - Math.round(dist));
      }
    });
  };
  B.raf = requestAnimationFrame(step);
};

/* hooks de teste/diagnóstico (sem segredos) */
window.fcEmpresa3D = {
  state: () => {
    if (!B) return { ready: false };
    if (B.fallback) return { ready: true, fallback: true, floors: B.floors?.length || 0,
      agents: (B.groups || []).reduce((n, g) => n + g.agents.length, 0) };
    let meshes = 0;
    B.scene.traverse((o) => { if (o.isMesh) meshes++; });
    return {
      ready: true, fallback: false, view: B.view, light: B.light, colorful: true,
      sky: "#" + B.scene.background.getHexString(),
      blender: B.blenderInfo || null,
      floors: B.floors.map((f) => ({ index: f.index, kind: f.kind, label: f.label,
        rooms: (f.rooms || []).map((r) => r.title), agents: f.group?.agents.length || 0 })),
      chars: [...B.chars.values()].map((ch) => ({
        id: ch.agent.id, name: ch.agent.name, source: ch.agent.source, status: ch.status,
        pose: ch.pose || "", floor: Math.round(ch.group.position.y / EMP2.FH),
        color: agentColor(ch.agent, ch.agent.idx || 0), kind: ch.kind,
        blender: !!B.blender?.boneco,
        parts: { arms: ch.arms.length, legs: ch.legs.length, eyes: ch.eyes.length,
          mouths: Object.keys(ch.mouths).length, particles: ch.particles.length },
        pos: ch.group.position.toArray().map((n) => Math.round(n * 100) / 100),
      })),
      elevatorY: Math.round((B.elevator?.y || 0) * 100) / 100,
      meshes, fps: B.fps, buildMs: B.buildMs,
      drawCalls: B.renderer.info.render.calls,
      triangles: B.renderer.info.render.triangles,
    };
  },
  setView: (v) => empSetView(v),
  focusFloor: (i) => empFocusFloor(i),
  focusAgent: (id) => empFocusAgent(id),
  refresh: () => { empPollProjeto2(); empresaSyncCharacters(); },
};
