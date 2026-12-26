// Testes da v0.7.2-beta (Empresa leve como predio em cartoes
// monocromaticos): versao 0.7.2/code 12, andares empilhados
// (reuniao/integracao, equipe, recepcao), bonecos SVG com partes/rosto
// e cabelo/acessorio/padrao por papel, status real no boneco e no
// cartao, varredura de cores so cinza e zero emoji na Empresa.
// Uso: node test-v72.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';
import vm from 'node:vm';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');
const readme = read('./README.md');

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
// Papeis reais da tela (nome/cor/tarefa), extraidos do index.html
const rolesSrc = html.slice(html.indexOf('const EMP_ROLES='),
                            html.indexOf('const EMP_TEAMS='));
const EMP_ROLES = new Function(rolesSrc + '\nreturn EMP_ROLES;')();
const ROLE_IDS = ['lider', 'programador', 'designer', 'pesquisador', 'testador'];

// ---------- versao 0.7.2-beta / versionCode 12 ----------
ok(html.includes("const APP_VERSION='0.7.3-beta';"), 'APP_VERSION 0.7.3-beta');
ok((html.match(/0\.7\.3-beta/g) || []).length >= 6,
   '0.7.3-beta nas telas/APP_VERSION/info/novidade do index.html');
ok(!html.includes('<span class="ver">0.7.1-beta</span>'),
   'nenhum selo de versao antigo nas telas');
ok(html.includes('Novidade da 0.7.2-beta: a Empresa leve virou um predio'),
   'aviso de novidade da Empresa-predio da 0.7.2-beta');
ok(html.includes("store.get('v72seen',false)") && html.includes('bootV72()'),
   'novidade da 0.7.2 mostrada uma vez (v72seen)');
ok(manifest.includes('android:versionCode="13"') &&
   manifest.includes('android:versionName="0.7.3-beta"'),
   'AndroidManifest 0.7.3-beta (versionCode 13)');
ok(build.includes('--version-code 13 --version-name "0.7.3-beta"'),
   'build.sh 0.7.3-beta (versionCode 13)');
ok(readme.includes('`0.7.3-beta` (versionCode 13)') &&
   readme.includes('Empresa como prédio leve (v0.7.2)') &&
   readme.includes('test-v73.mjs'),
   'README android na 0.7.3-beta com a Empresa colorida e o teste novo');

// ---------- predio: andares empilhados ----------
const agents = [
  { role: 'lider', model: 'Modelo Lider', status: 'trabalhando', detail: 'pensando' },
  { role: 'programador', model: 'Modelo Prog', status: 'aguardando', detail: 'esperando aprovacao' },
  { role: 'designer', model: 'Modelo Design', status: 'pronto', detail: 'entregou a parte dele' },
  { role: 'pesquisador', model: 'Modelo Pesq', status: 'erro', detail: 'HTTP 429' },
  { role: 'testador', model: 'Modelo Teste', status: 'na fila', detail: 'esperando vaga' }];
const predio = api.empBuildingHTML(agents, EMP_ROLES);
ok(predio.includes('class="emp-building"') && predio.includes('Prédio da Empresa'),
   'predio com placa/telhado da Empresa');
for (const andar of ['data-floor="reuniao"', 'data-floor="equipe"', 'data-floor="recepcao"',
                     'Sala de reunião / integração', 'Sala da equipe', 'Recepção',
                     '2º andar', '1º andar', 'térreo'])
  ok(predio.includes(andar), 'andar/sala no predio: ' + andar);
ok(predio.indexOf('data-floor="reuniao"') < predio.indexOf('data-floor="equipe"') &&
   predio.indexOf('data-floor="equipe"') < predio.indexOf('data-floor="recepcao"'),
   'andares empilhados: reuniao em cima, equipe no meio, recepcao embaixo');
ok(predio.includes('data-part="sala-reuniao"') &&
   predio.includes('data-part="mesa-reuniao"') &&
   predio.includes('data-part="quadro-reuniao"'),
   'sala de reuniao/integracao desenhada (mesa + quadro)');
ok(predio.includes('data-part="recepcao"') &&
   predio.includes('data-part="balcao-recepcao"') &&
   predio.includes('data-part="porta"') &&
   predio.includes('data-part="headset"'),
   'recepcao desenhada (balcao, porta, headset)');
ok((predio.match(/class="emp-agent /g) || []).length === 5,
   '5 cartoes de agente na sala da equipe');
for (const chip of ['1 trabalhando', '1 aguardando', '1 pronto', '1 erro',
                    '1 na fila/pausado'])
  ok(predio.includes(chip), 'contagem real por status na integracao: ' + chip);
ok(api.empCounts(agents).trabalhando === 1 && api.empCounts([]).fila === 0,
   'empCounts conta por status (e vazio nao quebra)');
ok(api.empBuildingHTML([], EMP_ROLES).includes('0 agente(s)'),
   'predio vazio renderiza sem quebrar');
ok(!predio.includes('<canvas') && !/<script[^>]+three|from\s+['"]three|require\(['"]three|new\s+THREE\./i.test(pure72 + sheet0()),
   'sem canvas/Three.js no predio leve do celular');
function sheet0() {
  return html.slice(html.indexOf('<div class="sheet" id="empresa">'),
                    html.indexOf('<div class="sheet" id="remote">'));
}

// ---------- bonecos: partes, rosto, papel ----------
for (const role of ROLE_IDS) {
  const doll = api.empDollSVG(role, 'trabalhando', EMP_ROLES[role].color, 't-' + role);
  for (const parte of ['data-part="cabeca"', 'data-part="rosto"',
                       'data-part="tronco"', 'data-part="braco-esquerdo-digitando"',
                       'data-part="braco-direito-digitando"', 'data-part="pernas"',
                       'data-part="perna-esquerda"', 'data-part="perna-direita"',
                       'data-part="mesa-pc"', 'data-part="monitor"',
                       'data-part="tela-pc"', 'data-part="teclado"',
                       'data-part="cadeira"', 'data-part="mesa-tampo"'])
    ok(doll.includes(parte), EMP_ROLES[role].name + ': boneco tem ' + parte);
  ok(doll.includes('data-doll-role="' + role + '"') &&
     doll.includes('viewBox="0 0 160 132"'),
     EMP_ROLES[role].name + ': SVG do boneco identificado e responsivo');
}
const hairs = ROLE_IDS.map((r) => api.EMP_LOOKS[r].hair);
const accessories = ROLE_IDS.map((r) => api.EMP_LOOKS[r].accessory);
const patterns = ROLE_IDS.map((r) => api.EMP_LOOKS[r].pattern);
ok(new Set(hairs).size === 5, 'cabelo diferente por papel: ' + hairs.join('/'));
ok(new Set(accessories).size === 5,
   'acessorio diferente por papel: ' + accessories.join('/'));
ok(new Set(patterns).size === 5,
   'padrao do tronco diferente por papel: ' + patterns.join('/'));
const dollDe = (role) => api.empDollSVG(role, 'pronto', EMP_ROLES[role].color, 'x-' + role);
ok(dollDe('lider').includes('data-part="gravata"') &&
   dollDe('lider').includes('data-part="cabelo-penteado"') &&
   dollDe('lider').includes('data-part="padrao-terno"'),
   'Lider: cabelo penteado, gravata, tronco de terno');
ok(dollDe('programador').includes('data-part="fone"') &&
   dollDe('programador').includes('data-part="cabelo-espetado"') &&
   dollDe('programador').includes('data-part="padrao-codigo"'),
   'Programador: cabelo espetado, fone, tronco com codigo');
ok(dollDe('designer').includes('data-part="cabelo-coque"') &&
   dollDe('designer').includes('data-part="oculos-redondos"') &&
   dollDe('designer').includes('data-part="padrao-bolinhas"'),
   'Designer: coque, oculos redondos, tronco de bolinhas');
ok(dollDe('pesquisador').includes('data-part="cabelo-repartido"') &&
   dollDe('pesquisador').includes('data-part="oculos-quadrados"') &&
   dollDe('pesquisador').includes('data-part="padrao-listras"'),
   'Pesquisador: cabelo repartido, oculos quadrados, tronco listrado');
ok(dollDe('testador').includes('data-part="bone"') &&
   dollDe('testador').includes('data-part="prancheta"') &&
   dollDe('testador').includes('data-part="padrao-xadrez"'),
   'Testador: bone, prancheta, tronco xadrez');
// cracha: nome/papel, modelo e status (com escape)
const cartao = api.empAgentCardHTML(
  { role: 'programador', model: 'Modelo <b>X</b>', status: 'trabalhando', detail: 'a & b' },
  EMP_ROLES.programador, 0);
ok(cartao.includes('data-part="cracha"') && cartao.includes('<b>Programador</b>') &&
   cartao.includes('Modelo &lt;b&gt;X&lt;/b&gt;') &&
   cartao.includes('a &amp; b') && !cartao.includes('Modelo <b>X</b>'),
   'cracha com nome/papel/modelo/status e texto escapado');

// ---------- status real no boneco e no cartao ----------
const mapa = [['trabalhando', 'trabalhando'], ['aguardando', 'aguardando'],
  ['esperando aprovação', 'aguardando'], ['pronto', 'pronto'],
  ['erro', 'erro'], ['na fila', 'fila'], ['pausado', 'fila'],
  ['cancelado', 'fila'], ['interrompido', 'fila'], ['', 'fila']];
for (const [entrada, esperado] of mapa)
  ok(api.empStatusKey(entrada) === esperado,
     'status "' + entrada + '" -> ' + esperado);
const porStatus = {
  trabalhando: ['braco-esquerdo-digitando', 'tela-acesa-codigo',
                'olhos-focados', 'sobrancelhas-focadas', 'icone-status-trabalhando'],
  aguardando: ['braco-direito-acenando', 'acenando-linhas', 'tela-aguardando',
               'olhos-abertos', 'icone-status-aguardando'],
  pronto: ['braco-esquerdo-comemorando', 'braco-direito-comemorando',
           'tela-pronto-check', 'olhos-felizes', 'boca-sorriso',
           'icone-status-pronto'],
  erro: ['olhos-baixos', 'sobrancelhas-tristes', 'boca-triste',
         'tela-erro-x', 'icone-status-erro'],
  'na fila': ['braco-esquerdo-parado', 'tela-pausada', 'olhos-fechados',
              'icone-status-fila']};
for (const [status, partes] of Object.entries(porStatus)) {
  const doll = api.empDollSVG('lider', status, EMP_ROLES.lider.color, 's-' + status);
  for (const parte of partes)
    ok(doll.includes(parte), 'status ' + status + ': boneco mostra ' + parte);
  const key = api.empStatusKey(status);
  const card = api.empAgentCardHTML(
    { role: 'lider', model: 'M', status, detail: 'd' }, EMP_ROLES.lider, 1);
  ok(card.includes('emp-agent emp-st-' + key) &&
     card.includes('emp-status-pill') && card.includes('>' + status + '</span>'),
     'status ' + status + ': cartao emp-st-' + key + ' com selo de texto');
}
ok(api.empStatusMeta('trabalhando').pose === 'digitando' &&
   api.empStatusMeta('aguardando').pose === 'acenando' &&
   api.empStatusMeta('pronto').pose === 'comemorando' &&
   api.empStatusMeta('erro').face === 'cabeca-baixa' &&
   api.empStatusMeta('fila').pose === 'parado',
   'poses: digitando/acenando/comemorando/cabeca-baixa/parado');
// animacoes leves + respeito a configuracao e a reduced-motion
const cssEmp = html.slice(html.indexOf('/* ---- v0.7.2: Empresa leve'),
                          html.indexOf('</style>'));
for (const trecho of ['@keyframes empType', '@keyframes empWave',
                      '@keyframes empCelebrate', 'emp-st-trabalhando .doll-arm-l',
                      'emp-st-aguardando .doll-arm-r',
                      'emp-st-pronto .doll-body',
                      'emp-st-erro .doll-head{transform:translateY(5px) rotate(7deg)}',
                      'body.noanim .emp-building',
                      '@media (prefers-reduced-motion:reduce){.emp-building'])
  ok(cssEmp.includes(trecho), 'CSS da Empresa: ' + trecho);
ok(cssEmp.includes('.emp-building{max-width:100%') &&
   cssEmp.includes('overflow:hidden') &&
   cssEmp.includes('minmax(min(100%,152px),1fr)') &&
   cssEmp.includes('.emp-badge{min-width:0') &&
   cssEmp.includes('word-break:break-word'),
   'sem overflow mobile: predio contido, grade fluida, cracha quebra texto');

// ---------- funcionamento atual intacto ----------
for (const trecho of ['function openEmpresa()', 'function startEmpresa()',
                      'function cancelEmpresa()', 'id="empStart"',
                      'id="empCancel"', 'id="empTask"', 'id="empCount"',
                      'id="empResult"', 'function useTeam(',
                      'function clearTeam()', 'function renderEmpTeam()',
                      "empRender(agents)", 'Promise.all([worker(),worker(),worker()])',
                      "a.status='trabalhando'", "a.status='pronto'",
                      "a.status=empRun.cancelled?'cancelado':'erro'",
                      'Síntese da equipe'])
  ok(html.includes(trecho), 'Empresa segue funcionando: ' + trecho);
ok(html.includes("function empRender(agents){$('empAgents').innerHTML=empBuildingHTML(agents,EMP_ROLES)}"),
   'empRender desenha o predio com os agentes reais');

// ---------- so cinza: varredura de cores ----------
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
  return { hexes, bad: [...badHex, ...badRgb] };
}
// v0.7.3: Empresa colorida, resto monocromatico
const pure72scan = html.slice(html.indexOf('/*PURE72-START*/'), html.indexOf('/*PURE72-END*/'));
const rolesScan = html.slice(html.indexOf('const EMP_ROLES='), html.indexOf('const EMP_TEAMS='));
const foraEmpresa = html.replace(cssEmp, '').replace(pure72scan, '').replace(rolesScan, '');
const scanHtml = coresComMatiz(foraEmpresa);
ok(scanHtml.hexes.length > 100 && scanHtml.bad.length === 0,
   'fora da Empresa so cinza (' + scanHtml.hexes.length + ' hex, 0 com matiz)' +
   (scanHtml.bad.length ? ' — com matiz: ' + scanHtml.bad.join(' ') : ''));
const scanPredio = coresComMatiz(predio + cssEmp);
ok(scanPredio.bad.length >= 10,
   'predio/bonecos/CSS da Empresa coloridos (' + scanPredio.bad.length + ' cores com matiz)');
ok(!/\bhsla?\s*\(/i.test(cssEmp + predio), 'nenhum hsl()/hsla() na Empresa');
const hueNames = ['red', 'green', 'blue', 'purple', 'violet', 'orange', 'yellow',
  'pink', 'cyan', 'magenta', 'lime', 'teal', 'gold', 'indigo', 'brown',
  'crimson', 'turquoise', 'lavender', 'beige', 'khaki', 'olive', 'maroon',
  'navy', 'aqua', 'fuchsia', 'coral', 'orchid', 'plum', 'sienna', 'tan'];
const namedFound = hueNames.filter((name) =>
  new RegExp('[:\\s,\\(]' + name + '\\b', 'i').test(cssEmp));
ok(namedFound.length === 0, 'nenhuma cor nomeada com matiz no CSS da Empresa' +
   (namedFound.length ? ' — achadas: ' + namedFound.join(' ') : ''));

// ---------- zero emoji na Empresa ----------
const emojiRe = /[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}\u{FE0F}]/u;
const sheet = html.slice(html.indexOf('<div class="sheet" id="empresa">'),
                         html.indexOf('<div class="sheet" id="remote">'));
ok(sheet.length > 200 && !emojiRe.test(sheet), 'zero emoji na tela da Empresa');
ok(!emojiRe.test(pure72), 'zero emoji no codigo do predio/bonecos');
ok(!emojiRe.test(predio), 'zero emoji no predio renderizado');
ok(sheet.includes('prédio leve e colorido da Empresa') && sheet.includes('sem 3D'),
   'tela da Empresa explica o predio leve sem 3D');

// ---------- sintaxe do script inteiro ----------
const main = html.slice(html.indexOf('<script>\n') + 9,
                        html.indexOf('</script></body>'));
new vm.Script(main, { filename: 'index-main.js' });
n++; console.log('ok - script principal do index.html compila (sintaxe)');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
console.log('varredura: ' + scanHtml.hexes.length + ' hex fora da Empresa, 0 com matiz; Empresa colorida');
