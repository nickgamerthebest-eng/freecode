// Testes da v0.7.4-beta (Empresa colorida, resto monocromatico):
// versao 0.7.4/code 14, predio/entorno/cartões/bonecos SVG com cor
// normal por papel/andar/status (status tambem com icone e texto),
// e varredura provando que NENHUMA outra tela ganhou matiz.
// Uso: node test-v74.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';
import vm from 'node:vm';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

function block(start, end) {
  const a = html.indexOf(start), b = html.indexOf(end);
  assert(a >= 0 && b > a, 'bloco nao encontrado: ' + start);
  return html.slice(a + start.length, b);
}
const pure72 = block('/*PURE72-START*/', '/*PURE72-END*/');
const api = new Function(pure72 + `
return {EMP_LOOKS,empEsc,empStatusKey,empStatusMeta,empDollSVG,
empAgentCardHTML,empCounts,empBuildingHTML};`)();
const rolesSrc = html.slice(html.indexOf('const EMP_ROLES='),
                            html.indexOf('const EMP_TEAMS='));
const EMP_ROLES = new Function(rolesSrc + '\nreturn EMP_ROLES;')();
const ROLE_IDS = ['lider', 'programador', 'designer', 'pesquisador', 'testador'];
// CSS da Empresa = bloco v0.7.2 (estrutura) + v0.7.4 (cor), ate o </style>
const cssEmp = html.slice(html.indexOf('/* ---- v0.7.2: Empresa leve'),
                          html.indexOf('</style>'));
const css73 = html.slice(html.indexOf('/* ---- v0.7.3: Empresa colorida'),
                         html.indexOf('</style>'));
const sheet = html.slice(html.indexOf('<div class="sheet" id="empresa">'),
                         html.indexOf('<div class="sheet" id="remote">'));

// ---------- versao 0.7.4-beta / versionCode 14 ----------
ok(html.includes("const APP_VERSION='0.7.4-beta';"), 'APP_VERSION 0.7.4-beta');
ok((html.match(/0\.7\.4-beta/g) || []).length >= 6,
   '0.7.4-beta nas telas/APP_VERSION/info/novidade do index.html');
ok((html.match(/<span class="ver">0\.7\.4-beta<\/span>/g) || []).length === 3 &&
   !html.includes('<span class="ver">0.7.2-beta</span>'),
   '3 selos de versao na 0.7.4-beta, nenhum selo 0.7.2 nas telas');
ok(html.includes("['Versão','0.7.4-beta (Android)']") &&
   html.includes('FreeCode 0.7.4-beta para Android. Empresa leve como prédio colorido'),
   'info do app na 0.7.4-beta descrevendo o predio colorido');
ok(html.includes('Novidade da 0.7.3-beta: o predio da Empresa ganhou cor normal') &&
   html.includes("store.get('v73seen',false)") && html.includes('bootV73()'),
   'novidade da 0.7.3 mostrada uma vez (v73seen)');
ok(html.includes('Novidade da 0.7.2-beta: a Empresa leve virou um predio'),
   'historico da novidade 0.7.2 preservado (changelog, nao selo atual)');
ok(manifest.includes('android:versionCode="14"') &&
   manifest.includes('android:versionName="0.7.4-beta"'),
   'AndroidManifest 0.7.4-beta (versionCode 14)');
ok(build.includes('--version-code 14 --version-name "0.7.4-beta"'),
   'build.sh 0.7.4-beta (versionCode 14)');

// ---------- pontinhos animados v0.7.4 ----------
ok(html.includes('@keyframes fcDotWave') && html.includes('@keyframes fcBubble') &&
   html.includes('.typing i:nth-child(2){animation-delay:.16s'),
   'pontinhos pensando em onda com bolhinhas no APK');

// ---------- cor por papel ----------
function hue(hex) {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16) / 255);
  const mx = Math.max(r, g, b), mn = Math.min(r, g, b), d = mx - mn;
  if (!d) return -1;
  let h = mx === r ? ((g - b) / d) % 6 : mx === g ? (b - r) / d + 2 : (r - g) / d + 4;
  return (h * 60 + 360) % 360;
}
const esperado = { // papel: [hex, faixa de matiz, nome da cor]
  lider: ['#7c3aed', [255, 290], 'roxo'],
  programador: ['#2563eb', [205, 240], 'azul'],
  designer: ['#ec4899', [315, 350], 'rosa'],
  pesquisador: ['#0d9488', [160, 190], 'verde-azulado'],
  testador: ['#f97316', [10, 40], 'laranja']};
for (const role of ROLE_IDS) {
  const [hex, [lo, hi], nome] = esperado[role];
  ok(EMP_ROLES[role].color === hex && hue(hex) >= lo && hue(hex) <= hi,
     EMP_ROLES[role].name + ' ' + nome + ' ' + hex + ' (matiz ' +
     Math.round(hue(hex)) + '°)');
  const look = api.EMP_LOOKS[role];
  ok(/^#[0-9a-f]{6}$/.test(look.skin) && hue(look.skin) >= 10 &&
     hue(look.skin) <= 45 && look.hairTone && look.accent &&
     hue(look.accent) >= 0,
     EMP_ROLES[role].name + ': pele ' + look.skin + ', cabelo ' +
     look.hairTone + ', acessorio ' + look.accent);
  const doll = api.empDollSVG(role, 'trabalhando', EMP_ROLES[role].color, 'c-' + role);
  ok(doll.includes('fill="' + hex + '"') && doll.includes('stroke:' + hex) &&
     doll.includes('fill="' + look.skin + '"') &&
     doll.includes(look.hairTone) && doll.includes(look.accent),
     EMP_ROLES[role].name + ': boneco com tronco/manga/caneca, pele, cabelo e acessorio coloridos');
  ok(css73.includes('.emp-agent[data-role="' + role + '"]') &&
     css73.includes('border-top:6px solid ' + hex) &&
     css73.includes('.emp-agent[data-role="' + role + '"] .emp-scene'),
     EMP_ROLES[role].name + ': cartao com faixa ' + hex + ' e cena tingida');
}
ok(new Set(ROLE_IDS.map((r) => EMP_ROLES[r].color)).size === 5 &&
   new Set(ROLE_IDS.map((r) => api.EMP_LOOKS[r].skin)).size === 5,
   '5 cores de papel e 5 tons de pele distintos');

// ---------- predio/entorno coloridos ----------
const agents = [
  { role: 'lider', model: 'Modelo Lider', status: 'trabalhando', detail: 'pensando' },
  { role: 'programador', model: 'Modelo Prog', status: 'aguardando', detail: 'esperando aprovacao' },
  { role: 'designer', model: 'Modelo Design', status: 'pronto', detail: 'entregou' },
  { role: 'pesquisador', model: 'Modelo Pesq', status: 'erro', detail: 'HTTP 429' },
  { role: 'testador', model: 'Modelo Teste', status: 'na fila', detail: 'esperando vaga' }];
const predio = api.empBuildingHTML(agents, EMP_ROLES);
for (const trecho of ['data-floor="reuniao"', 'data-floor="equipe"',
                      'data-floor="recepcao"', 'Prédio da Empresa',
                      'data-part="grafico-reuniao"', 'data-part="planta"',
                      'data-part="vidro-porta"', 'data-part="ceu-janela"',
                      'data-part="sol-janela"', 'data-part="nuvem-janela"',
                      'data-part="grama-janela"', '#bae6fd', '#fde047',
                      '#4ade80', '#16a34a', '#d6a15c', '#0891b2'])
  ok(predio.includes(trecho), 'predio/entorno colorido: ' + trecho);
ok(predio.indexOf('data-floor="reuniao"') < predio.indexOf('data-floor="equipe"') &&
   predio.indexOf('data-floor="equipe"') < predio.indexOf('data-floor="recepcao"') &&
   (predio.match(/class="emp-agent /g) || []).length === 5,
   'andares empilhados com 5 cartoes (estrutura da v0.7.2 intacta)');
for (const trecho of [
  '.emp-building{border-color:#334155;background:linear-gradient(180deg,#7dd3fc',
  '.emp-roof{border-bottom:8px solid #b45309', '#38bdf8', // ceu + telhado
  '.emp-floor-meeting{background:linear-gradient(180deg,#ede9fe,#f5f3ff);border-bottom:6px solid #8b5cf6}',
  '.emp-floor-team{background:linear-gradient(180deg,#eff6ff,#f8fafc);border-bottom:6px solid #3b82f6}',
  '.emp-floor-ground{background:linear-gradient(180deg,#ecfdf5 0,#f0fdf4 84%,#86efac 84%,#22c55e 100%)',
  '.emp-floor-meeting .emp-floor-num{background:#7c3aed}',
  '.emp-floor-team .emp-floor-num{background:#2563eb',
  '.emp-floor-ground .emp-floor-num{background:#059669',
  '.emp-doll .doll-desk-top{fill:#d6a15c}', // mesa de madeira
  '.emp-doll .doll-cheek{fill:#f9a8d4']) // bochecha rosa
  ok(css73.includes(trecho), 'CSS colorido da Empresa: ' + trecho.slice(0, 64));
// todo seletor do bloco colorido e escopado na Empresa
const seletores = [...css73.replace(/\/\*[\s\S]*?\*\//g, '')
  .matchAll(/([^{}]+)\{/g)].flatMap((m) => m[1].split(',').map((s) => s.trim()))
  .filter(Boolean);
ok(seletores.length > 40 && seletores.every((s) => s.startsWith('.emp-')),
   'todos os ' + seletores.length + ' seletores coloridos comecam com .emp- (escopo Empresa)');

// ---------- status: cor + icone + texto (nunca so cor) ----------
const statusCor = { trabalhando: ['#2563eb', '#dbeafe', '#bae6fd'],
  aguardando: ['#d97706', '#fef3c7', '#fde68a'],
  pronto: ['#16a34a', '#bbf7d0', '#bbf7d0'],
  erro: ['#dc2626', '#fee2e2', '#fecaca'],
  fila: ['#94a3b8', '#e2e8f0', '#e2e8f0']};
for (const [status, cores] of Object.entries(statusCor)) {
  const entrada = status === 'fila' ? 'na fila' : status;
  const doll = api.empDollSVG('lider', entrada, EMP_ROLES.lider.color, 's-' + status);
  const card = api.empAgentCardHTML(
    { role: 'lider', model: 'M', status: entrada, detail: 'd' }, EMP_ROLES.lider, 1);
  ok(doll.includes('data-part="icone-status-' + status + '"') &&
     card.includes('emp-status-pill') && card.includes('>' + entrada + '</span>'),
     'status ' + entrada + ': icone desenhado + selo com texto');
  ok(cores.every((c) => css73.includes(c)) &&
     css73.includes('.emp-st-' + status + ' .emp-status-pill') &&
     css73.includes('.emp-st-' + status + ' .doll-status-bg') &&
     css73.includes('.emp-st-' + status + ' .doll-screen'),
     'status ' + entrada + ': cor no selo, no icone e na tela (' + cores.join(' ') + ')');
}
for (const trecho of ['.emp-agent.emp-st-trabalhando{border-style:dashed',
                      '.emp-agent.emp-st-aguardando{border-style:dotted',
                      '.emp-agent.emp-st-erro{border:3px double',
                      'braco-esquerdo-digitando', 'braco-direito-acenando',
                      'braco-esquerdo-comemorando', 'olhos-baixos',
                      'tela-acesa-codigo', 'tela-pronto-check',
                      'tela-erro-x', 'tela-aguardando', 'tela-pausada'])
  ok(cssEmp.includes(trecho) || predio.includes(trecho),
     'status tambem por padrao/pose/rosto: ' + trecho);
for (const chip of ['1 trabalhando', '1 aguardando', '1 pronto', '1 erro',
                    '1 na fila/pausado'])
  ok(predio.includes(chip), 'contagem real por status: ' + chip);
ok(sheet.includes('prédio leve e colorido da Empresa') &&
   sheet.includes('o resto do app continua branco, preto e cinza'),
   'tela da Empresa avisa: so o predio/entorno tem cor');

// ---------- resto SEM matiz (varredura fora das zonas da Empresa) ----------
function coresComMatiz(texto) {
  const hexes = [...texto.matchAll(/#([0-9a-fA-F]{3,8})\b/g)].map((m) => m[0]);
  const badHex = hexes.filter((h) => {
    const x = h.slice(1);
    let r, g, b;
    if (x.length === 3 || x.length === 4) [r, g, b] = [x[0], x[1], x[2]].map((c) => parseInt(c + c, 16));
    else if (x.length === 6 || x.length === 8) [r, g, b] = [0, 2, 4].map((i) => parseInt(x.slice(i, i + 2), 16));
    else return true;
    return !(r === g && g === b);
  });
  const badRgb = [...texto.matchAll(/\brgba?\(([^)]+)\)/g)].filter((m) => {
    const p = m[1].split(',').slice(0, 3).map((v) => v.trim());
    return !(p[0] === p[1] && p[1] === p[2]);
  }).map((m) => m[0]);
  return { hexes, bad: [...new Set([...badHex, ...badRgb])] };
}
// zonas da Empresa: CSS do predio, funcoes puras do predio, EMP_ROLES
const resto = html.replace(cssEmp, '').replace(pure72, '').replace(rolesSrc, '');
const scanResto = coresComMatiz(resto);
ok(scanResto.hexes.length > 100 && scanResto.bad.length === 0,
   'fora da Empresa: ' + scanResto.hexes.length + ' hex, 0 com matiz' +
   (scanResto.bad.length ? ' — vazou: ' + scanResto.bad.join(' ') : ''));
ok(!/\bhsla?\s*\(/i.test(resto), 'fora da Empresa: nenhum hsl()/hsla()');
const cssResto = resto.slice(resto.indexOf('<style>'), resto.indexOf('</style>'));
const hueNames = ['red', 'green', 'blue', 'purple', 'violet', 'orange', 'yellow',
  'pink', 'cyan', 'magenta', 'lime', 'teal', 'gold', 'indigo', 'brown',
  'crimson', 'turquoise', 'lavender', 'beige', 'khaki', 'olive', 'maroon',
  'navy', 'aqua', 'fuchsia', 'coral', 'orchid', 'plum', 'sienna', 'tan'];
const namedFound = hueNames.filter((name) =>
  new RegExp('[:\\s,\\(]' + name + '\\b', 'i').test(cssResto));
ok(namedFound.length === 0, 'fora da Empresa: nenhuma cor nomeada com matiz no CSS' +
   (namedFound.length ? ' — achadas: ' + namedFound.join(' ') : ''));
ok(coresComMatiz(sheet).bad.length === 0,
   'controles da tela da Empresa (fora do predio) seguem monocromaticos');
const scanEmp = coresComMatiz(css73 + pure72 + rolesSrc + predio);
ok(scanEmp.bad.length >= 30,
   'dentro da Empresa: ' + scanEmp.bad.length + ' cores distintas com matiz');
ok(!/\bhsla?\s*\(/i.test(css73 + pure72), 'Empresa usa hex/rgb, sem hsl() solto');

// ---------- funcionamento intacto + zero emoji + sintaxe ----------
for (const trecho of ['function openEmpresa()', 'function startEmpresa()',
                      'function cancelEmpresa()', 'id="empStart"',
                      'id="empCancel"', 'id="empTask"', 'id="empCount"',
                      'id="empResult"', 'function useTeam(',
                      'function clearTeam()', 'function renderEmpTeam()',
                      'Promise.all([worker(),worker(),worker()])',
                      "a.status='trabalhando'", "a.status='pronto'",
                      'Síntese da equipe',
                      "function empRender(agents){$('empAgents').innerHTML=empBuildingHTML(agents,EMP_ROLES)}"])
  ok(html.includes(trecho), 'Empresa segue funcionando: ' + trecho);
ok(api.empBuildingHTML([], EMP_ROLES).includes('0 agente(s)') &&
   api.empCounts([]).fila === 0, 'predio vazio renderiza sem quebrar');
ok(!predio.includes('<canvas') &&
   !/<script[^>]+three|from\s+['"]three|require\(['"]three|new\s+THREE\./i.test(pure72 + sheet),
   'sem canvas/Three.js no predio leve do celular');
const emojiRe = /[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}\u{FE0F}]/u;
ok(!emojiRe.test(sheet) && !emojiRe.test(pure72) && !emojiRe.test(predio),
   'zero emoji na tela/codigo/predio da Empresa');
const main = html.slice(html.indexOf('<script>\n') + 9,
                        html.indexOf('</script></body>'));
new vm.Script(main, { filename: 'index-main.js' });
n++; console.log('ok - script principal do index.html compila (sintaxe)');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
console.log('varredura: fora da Empresa ' + scanResto.hexes.length +
  ' hex, 0 com matiz; dentro da Empresa ' + scanEmp.bad.length +
  ' cores com matiz');
