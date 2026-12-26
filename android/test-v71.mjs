// Testes da v0.7.1-beta (monocromatico + Projeto v2 com varios modelos
// na mesma pasta virtual): varredura estatica de cores do
// index.html (so branco/preto/cinza), migracao de tema colorido antigo,
// personalizado forcando cinza, diff/status/pastas por padrao e versao.
// Uso: node test-v71.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';
import vm from 'node:vm';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');
const readme = read('./README.md');
const styles = read('./app/src/main/res/values/styles.xml');
const colorsXml = read('./app/src/main/res/values/colors.xml');

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// ---------- varredura estatica: nenhuma cor com matiz FORA da Empresa
// (v0.7.3: o predio da Empresa e o entorno tem cor normal) ----------
const cssEmp71 = html.slice(html.indexOf('/* ---- v0.7.2: Empresa leve'),
                            html.indexOf('</style>'));
const pure72_71 = html.slice(html.indexOf('/*PURE72-START*/'),
                             html.indexOf('/*PURE72-END*/'));
const roles71 = html.slice(html.indexOf('const EMP_ROLES='),
                           html.indexOf('const EMP_TEAMS='));
const htmlForaEmpresa = html.replace(cssEmp71, '').replace(pure72_71, '').replace(roles71, '');
const hexes = [...htmlForaEmpresa.matchAll(/#([0-9a-fA-F]{3,8})\b/g)].map((m) => m[0]);
ok(hexes.length > 100, hexes.length + ' cores hex no index.html pra varrer');
const hueHex = hexes.filter((h) => {
  const x = h.slice(1);
  let r, g, b;
  if (x.length === 3 || x.length === 4) [r, g, b] = [x[0], x[1], x[2]].map((c) => parseInt(c + c, 16));
  else if (x.length === 6 || x.length === 8) [r, g, b] = [0, 2, 4].map((i) => parseInt(x.slice(i, i + 2), 16));
  else return true; // tamanho estranho: reprova pra investigar
  return !(r === g && g === b);
});
ok(hueHex.length === 0, 'todos os hex fora da Empresa sao cinza (r=g=b)' +
  (hueHex.length ? ' — com matiz: ' + [...new Set(hueHex)].join(' ') : ''));

const rgbs = [...htmlForaEmpresa.matchAll(/\brgba?\(([^)]+)\)/g)];
ok(rgbs.length > 0, rgbs.length + ' rgb()/rgba() no index.html pra varrer');
const hueRgb = rgbs.filter((m) => {
  const p = m[1].split(',').slice(0, 3).map((v) => v.trim());
  return !(p[0] === p[1] && p[1] === p[2]);
});
ok(hueRgb.length === 0, 'todos os rgb()/rgba() fora da Empresa sao cinza (canais iguais)' +
  (hueRgb.length ? ' — com matiz: ' + hueRgb.map((m) => m[0]).join(' ') : ''));
ok(!/\bhsla?\s*\(/i.test(htmlForaEmpresa), 'nenhum hsl()/hsla() fora da Empresa');

const css = html.slice(html.indexOf('<style>'), html.indexOf('</style>'));
const hueNames = ['red', 'green', 'blue', 'purple', 'violet', 'orange', 'yellow',
  'pink', 'cyan', 'magenta', 'lime', 'teal', 'gold', 'indigo', 'brown', 'salmon',
  'crimson', 'turquoise', 'lavender', 'beige', 'khaki', 'olive', 'maroon', 'navy',
  'aqua', 'fuchsia', 'coral', 'orchid', 'plum', 'sienna', 'tan'];
const namedFound = hueNames.filter((name) =>
  new RegExp('[:\\s,\\(]' + name + '\\b', 'i').test(css));
ok(namedFound.length === 0, 'nenhuma cor nomeada com matiz no CSS' +
  (namedFound.length ? ' — achadas: ' + namedFound.join(' ') : ''));
for (const [label, xml] of [['styles.xml', styles], ['colors.xml', colorsXml]]) {
  const bad = [...xml.matchAll(/#([0-9a-fA-F]{6})\b/g)]
    .filter((m) => !(m[1].slice(0, 2) === m[1].slice(2, 4) && m[1].slice(2, 4) === m[1].slice(4, 6)));
  ok(bad.length === 0, label + ' (janela/icone Android) so cinza');
}

// ---------- temas: so Branco e Preto / Claro / personalizado cinza ----------
for (const legacy of ['roxo', 'oceano', 'floresta', 'por-do-sol'])
  ok(!html.includes('html[data-theme="' + legacy + '"]'),
     'CSS do tema colorido "' + legacy + '" removido');
ok(html.includes('html[data-theme="claro"]'), 'CSS do Branco e Preto Claro existe');
ok(/logo-invert[^{]*\{filter:invert\(1\)\}/.test(html),
   'logo do usuario continua invertida no tema claro (imagem intacta)');
ok(html.includes("['/tema','Tema monocromatico: /tema escuro, /tema claro ou /tema personalizado']"),
   '/tema anuncia so os temas monocromaticos');

function block(start, end) {
  const a = html.indexOf(start), b = html.indexOf(end);
  assert(a >= 0 && b > a, 'bloco nao encontrado: ' + start);
  return html.slice(a + start.length, b);
}
const src = block('/*PURE-START*/', '/*PURE-END*/') + '\n' +
            block('/*PURE5-START*/', '/*PURE5-END*/') + '\n' +
            block('/*PURE6-START*/', '/*PURE6-END*/');
const api = new Function(src + `
return {APP_VERSION,THEMES,LEGACY_THEME_MAP,migrateThemeId,toGrayHex,isGrayHex,
grayCustomTheme,themeById,relLuminance,contrastRatio,bestTextOn,customThemeVars,
AVATAR_COLORS,colorForName};`)();

ok(api.APP_VERSION === '0.7.3-beta', 'APP_VERSION 0.7.3-beta (Empresa colorida)');
ok(api.THEMES.map((t) => t.id).join() === 'escuro,claro,personalizado',
   'so 3 temas: escuro, claro, personalizado');
ok(api.THEMES[0].name === 'Branco e Preto' && !api.THEMES[0].light,
   'Branco e Preto (escuro) e o padrao');
ok(api.THEMES[1].name === 'Branco e Preto Claro' && api.THEMES[1].light,
   'Branco e Preto Claro e o claro');
ok(/cinza/i.test(api.THEMES[2].name + api.THEMES[2].desc),
   'personalizado se anuncia restrito a cinza');
ok(api.THEMES.every((t) => t.sw.every((c) => api.isGrayHex(c))),
   'swatches dos 3 temas em cinza');
ok(api.contrastRatio(api.THEMES[0].sw[0], '#ffffff') > 15 &&
   api.contrastRatio(api.THEMES[1].sw[0], '#161616') > 12,
   'contraste dos temas padrao continua alto');

// ---------- migracao de quem estava num tema colorido ----------
for (const legacy of ['roxo', 'oceano', 'floresta', 'por-do-sol']) {
  ok(api.LEGACY_THEME_MAP[legacy] === 'escuro',
     'mapa de migracao: ' + legacy + ' -> escuro (Branco e Preto)');
  ok(api.migrateThemeId(legacy) === 'escuro', 'migrateThemeId(' + legacy + ') = escuro');
}
ok(api.migrateThemeId('claro') === 'claro' &&
   api.migrateThemeId('personalizado') === 'personalizado' &&
   api.migrateThemeId('escuro') === 'escuro',
   'temas atuais nao sao alterados pela migracao');
ok(api.migrateThemeId('qualquer-coisa') === 'escuro' && api.migrateThemeId('') === 'escuro',
   'tema desconhecido/vazio cai no Branco e Preto');
ok(html.includes("localStorage.getItem('fc_theme_global')") &&
   html.includes("localStorage.setItem('fc_theme_global',__t)") &&
   html.includes("'por-do-sol':'escuro'"),
   'primeira pintura (fc_theme_global) migra colorido antes de mostrar a tela');
ok(/function curThemeId\(\)\{[^}]*migrateThemeId\(t\)[^}]*store\.set\('theme',migrated\)/.test(html),
   'curThemeId migra e salva o tema migrado (resto das configuracoes intacto)');
ok(html.includes("O tema colorido") && html.includes('migrei voce pro Branco e Preto'),
   '/tema <colorido antigo> explica a migracao em vez de so dar erro');

// ---------- personalizado forcando cinza ----------
for (const cor of ['#22b8f0', '#ff7a45', '#3ddc84', '#a06bff', '#d92d20', '#f5c542']) {
  const gray = api.toGrayHex(cor);
  ok(api.isGrayHex(gray), 'toGrayHex(' + cor + ') = ' + gray + ' (cinza)');
  ok(Math.abs(api.relLuminance(gray) - api.relLuminance(cor)) < 0.01,
     'toGrayHex(' + cor + ') preserva a luminosidade relativa');
}
ok(api.toGrayHex('#abc') === api.toGrayHex('#aabbcc'), 'toGrayHex aceita hex curto');
ok(api.toGrayHex('rgb(34,184,240)') === api.toGrayHex('#22b8f0'),
   'toGrayHex aceita rgb() (cor salva antiga)');
ok(api.toGrayHex('lixo', '#111111') === '#111111', 'toGrayHex invalido usa fallback cinza');
const customColorido = api.grayCustomTheme({ bg: '#12081f', acc: '#a06bff' });
ok(api.isGrayHex(customColorido.bg) && api.isGrayHex(customColorido.acc),
   'personalizado colorido antigo converte pra cinza: ' +
   customColorido.bg + ' / ' + customColorido.acc);
ok(api.grayCustomTheme(null).bg === '#111111' && api.grayCustomTheme({}).acc === '#f2f2f2',
   'personalizado vazio cai nos padroes cinza');
for (const [bg, acc] of [['#04141d', '#22b8f0'], ['#f5f0e6', '#ff7a45'], ['#808080', '#808080']]) {
  const made = api.customThemeVars(bg, acc);
  ok(Object.values(made.vars).every((v) => api.isGrayHex(v)),
     'customThemeVars(' + bg + ',' + acc + '): todas as variaveis em cinza');
  ok(api.contrastRatio(made.vars['--bg'], made.vars['--txt']) > 4.5,
     'customThemeVars(' + bg + '): texto legivel sobre o fundo');
  ok(api.contrastRatio(made.vars['--acc'], made.vars['--onacc']) > 3,
     'customThemeVars(' + acc + '): texto legivel sobre o destaque');
}
ok(html.includes('oninput="forceGrayInput(this)"') &&
   html.includes('function forceGrayInput(el)'),
   'seletores do personalizado forcam cinza ao escolher');
ok(html.includes('Só branco, preto e cinza:') &&
   html.includes('vira na hora o tom de cinza de mesma luminosidade'),
   'tela do personalizado avisa que so aceita cinza');
ok(/store\.set\('themeCustom',c\)/.test(html) &&
   html.includes('grayCustomTheme(custom||store.get('),
   'applyTheme converte e salva o personalizado em cinza');

// ---------- avatar / empresa / pastas / diff sem depender de cor ----------
ok(api.AVATAR_COLORS.length >= 6 && api.AVATAR_COLORS.every((c) => api.isGrayHex(c)),
   'paleta de avatar so tons de cinza: ' + api.AVATAR_COLORS.join(' '));
ok(new Set(api.AVATAR_COLORS).size === api.AVATAR_COLORS.length,
   'tons de avatar distinguiveis entre si');
ok(api.AVATAR_COLORS.includes(api.colorForName('Nick')), 'colorForName cai num tom da paleta');
const roleColors = [...html.matchAll(/\{name:'(?:Líder|Programador|Designer|Pesquisador|Testador)',color:'(#[0-9a-fA-F]{6})'/g)]
  .map((m) => m[1]);
ok(roleColors.length === 5 && roleColors.every((c) => !api.isGrayHex(c)) &&
   new Set(roleColors).size === 5,
   '5 papeis da Empresa em 5 cores distintas (v0.7.3): ' + roleColors.join(' '));
for (const cls of ['p2tone0', 'p2tone1', 'p2tone2', 'p2tone3', 'p2tone4', 'p2tonechip'])
  ok(html.includes(cls), 'Projeto v2: classe de tom/padrao por pasta .' + cls);
ok(html.includes('pasta ') && html.includes('tom ') && html.includes("P'+(tone+1)"),
   'pasta do Projeto v2 tem etiqueta P1-P5 + texto pasta/tom');
ok(/\.p2tone1\{border-left-style:dashed\}/.test(html) &&
   /\.p2tone2\{border-left-style:dotted\}/.test(html) &&
   /\.p2tone3\{border-left-style:double/.test(html),
   'pastas distinguiveis por padrao de borda (solida/tracejada/pontilhada/dupla)');
ok(html.includes('class="diffadd">+') && html.includes('class="diffdel">-') &&
   html.includes('linhas</b>'),
   'diff mostra +N linhas / -N linhas em selos com texto');
ok(/\.p2change\.novo\{border-left:6px solid/.test(html) &&
   /\.p2change\.alterar\{border-left:6px dashed/.test(html) &&
   /\.p2change\.conflito\{border-left:6px double[^}]*repeating-linear-gradient/.test(html) &&
   /\.p2change\.igual\{border-left:6px dotted/.test(html),
   'diff novo/alterar/conflito/igual por padrao de borda (+hachura no conflito)');
ok(/\.msg\.err[^{]*\{border-style:dashed\}/.test(html) &&
   /\.remline\.wait[^{]*\{border-style:dotted\}/.test(html) &&
   /\.p2dot\.trabalhando\{background:transparent;border:2px dashed/.test(html) &&
   /\.p2dot\.pronto\{background:var\(--txt\)/.test(html),
   'status erro/aguardando/trabalhando/pronto por padrao, nao so tom');
ok(html.includes('Novidade da 0.7.1-beta: visual monocromatico'),
   'aviso de novidade monocromatica da 0.7.1-beta');

// ---------- versao em todos os lugares do android ----------
ok((html.match(/0\.7\.3-beta/g) || []).length >= 5,
   '0.7.3-beta nas telas/APP_VERSION/novidade do index.html');
ok(!html.includes('<span class="ver">0.7.1-beta</span>') &&
   !html.includes('<span class="ver">0.7.0-beta</span>'),
   'nenhum selo de versao antigo nas telas');
ok(manifest.includes('android:versionCode="13"') &&
   manifest.includes('android:versionName="0.7.3-beta"'),
   'AndroidManifest 0.7.3-beta (versionCode 13)');
ok(build.includes('--version-code 13 --version-name "0.7.3-beta"'),
   'build.sh 0.7.3-beta (versionCode 13)');
ok(readme.includes('`0.7.3-beta` (versionCode 13)') &&
   readme.includes('Monocromático (v0.7.1)') &&
   readme.includes('Empresa como prédio leve (v0.7.2)') &&
   readme.includes('Branco e Preto Claro'),
   'README android na 0.7.3-beta com monocromatico + Empresa colorida');

// ---------- Projeto v2: varios modelos na mesma pasta virtual ----------
const src7 = block('/*PURE7-START*/', '/*PURE7-END*/');
const p2 = new Function(src7 + `
return {P2_MIN_MODELS,P2_MAX_MODELS,p2FolderKey,p2FolderGroups,p2CountsLabel,
p2Colleagues,p2SharedFiles,p2ConfigIssues,p2SlotForSameFolder,p2NormConfig,
p2SplitTask,p2HelpPlan,p2IntegrationPreview,p2ApplyIntegration,
p2FolderPrompt};`)();
const keys7 = ['ovh/gemma-4-26b-a4b', 'kilo/kilo-auto/free', 'pollinations/openai'];

// montar 2 modelos na mesma pasta (+1 em outra): config aceita e agrupa
const mesmaPasta = p2.p2NormConfig({ leaderId: 'a', folders: [
  { id: 'a', name: 'App', role: 'visual', modelKey: keys7[0] },
  { id: 'b', name: 'App', role: 'logica', modelKey: keys7[1] },
  { id: 'c', name: 'Textos', role: 'docs', modelKey: keys7[0] }] }, keys7);
ok(mesmaPasta.folders.length === 3 &&
   mesmaPasta.folders[0].name === 'App' && mesmaPasta.folders[1].name === 'App',
   'montar 2 modelos na mesma pasta virtual: config mantem os dois slots');
ok(mesmaPasta.folders[2].modelKey === keys7[0],
   'o mesmo modelo tambem pode estar em outra pasta');
const grupos = p2.p2FolderGroups(mesmaPasta.folders);
ok(grupos.folderCount === 2 && grupos.byId.a.count === 2 &&
   grupos.byId.b.count === 2 && grupos.byId.c.count === 1 &&
   grupos.byId.a.firstIndex === grupos.byId.b.firstIndex,
   'grupos: App tem 2 modelos (mesmo tom/padrao), Textos tem 1');
ok(p2.p2CountsLabel(mesmaPasta.folders) === '3 modelos \u00b7 2 pastas',
   'contagem X modelos / Y pastas: ' + p2.p2CountsLabel(mesmaPasta.folders));
ok(p2.p2Colleagues(mesmaPasta.folders[0], mesmaPasta.folders)
     .map((f) => f.id).join() === 'b',
   'colega da mesma pasta identificado');
const novoSlot = p2.p2SlotForSameFolder(mesmaPasta.folders[0],
  mesmaPasta.folders, keys7, 'novo-id');
ok(novoSlot.name === 'App' && novoSlot.id === 'novo-id' &&
   novoSlot.role === '' && novoSlot.modelKey !== keys7[0],
   'Adicionar modelo nesta pasta: mesmo nome, papel proprio, outro modelo sugerido');

// validacao aceita mesma pasta; minimo/teto contam modelos
ok(p2.p2ConfigIssues(mesmaPasta.folders) === '',
   'validacao aceita 2 modelos com o mesmo nome de pasta');
ok(/pelo menos 2 modelos/.test(p2.p2ConfigIssues([mesmaPasta.folders[0]])) &&
   /podem dividir a mesma pasta/.test(p2.p2ConfigIssues([mesmaPasta.folders[0]])),
   'validacao: minimo de 2 modelos, podendo dividir a mesma pasta');
const seisModelos = Array.from({ length: 6 }, (_, i) =>
  ({ id: 'm' + i, name: 'App', role: '', modelKey: keys7[0] }));
ok(/Teto de 5 modelos/.test(p2.p2ConfigIssues(seisModelos)) &&
   /não de pastas/.test(p2.p2ConfigIssues(seisModelos)),
   'validacao: teto de 5 modelos (nao de pastas), mesmo todos na mesma pasta');
ok(p2.P2_MIN_MODELS === 2 && p2.P2_MAX_MODELS === 5,
   'constantes de minimo/teto de modelos (2..5)');
ok(/Escolha um modelo/.test(p2.p2ConfigIssues([
  { id: 'a', name: 'App', modelKey: '' },
  { id: 'b', name: 'App', modelKey: keys7[1] }])),
   'validacao: slot sem modelo na pasta compartilhada e recusado');

// divisao/prompt/chat cientes da pasta compartilhada
const divisao7 = p2.p2SplitTask('cria um app', mesmaPasta.folders);
ok(/divide esta pasta/.test(divisao7.a) && /trava/.test(divisao7.a) &&
   /coordenem pelo chat/.test(divisao7.b) && !/divide esta pasta/.test(divisao7.c),
   'divisao avisa colegas da mesma pasta: chat + trava de arquivo');
const prompt7 = p2.p2FolderPrompt({
  folder: { ...mesmaPasta.folders[0], modelName: 'Gemma 4' },
  folders: mesmaPasta.folders.map((f) => ({ ...f, modelName: 'Modelo ' + f.id })),
  task: 'cria um app', assignment: divisao7.a, leaderName: 'App',
  ownFiles: { 'index.html': '<h1>x</h1>' }, teamDigest: '' });
ok(/DIVIDE a pasta virtual "App"/.test(prompt7) && /trava/.test(prompt7) &&
   prompt7.includes('[ajuda:App]'),
   'prompt ensina a dividir a pasta e pedir ajuda ao colega dela');
const ajudaMesma = p2.p2HelpPlan(
  [{ fromId: 'a', to: 'App', text: 'qual nome do arquivo?' }],
  mesmaPasta.folders, 0);
ok(ajudaMesma.length === 1 && ajudaMesma[0].toId === 'b',
   '[ajuda:App] de quem esta na App vai pro colega da mesma pasta, nao pra si');

// integracao sem duplicar arquivo igual da pasta compartilhada
const arquivos7 = {
  a: { 'index.html': '<h1>app</h1>', 'estilo.css': 'body{}' },
  b: { 'index.html': '<h1>app</h1>', 'dados.json': '{"ok":true}' },
  c: { 'leia-me.md': 'oi' } };
const previa7 = p2.p2IntegrationPreview({}, arquivos7, mesmaPasta.folders);
ok(previa7.filter((c) => c.path === 'index.html').length === 1 &&
   previa7.length === 4,
   'integracao: arquivo igual dos colegas da mesma pasta aparece uma vez so');
const idx7 = previa7.find((c) => c.path === 'index.html');
ok(idx7.sharedCount === 2 && (idx7.sharedFrom || []).join() === 'a,b' &&
   idx7.selected === true,
   'previa marca mesma pasta / entregue igual por 2 modelos e vem selecionada');
const aplicado7 = p2.p2ApplyIntegration({}, previa7);
ok(aplicado7.applied.filter((a) => a.path === 'index.html').length === 1 &&
   aplicado7.files['index.html'] === '<h1>app</h1>' &&
   aplicado7.files['dados.json'] === '{"ok":true}',
   'aplicar nao duplica o arquivo igual da pasta compartilhada');
const conflito7 = p2.p2IntegrationPreview({}, {
  a: { 'index.html': '<h1>versao A</h1>' },
  b: { 'index.html': '<h1>versao B</h1>' } }, mesmaPasta.folders.slice(0, 2));
ok(conflito7.length === 2 && conflito7[1].action === 'conflito' &&
   conflito7[1].selected === false,
   'mesma pasta com conteudo diferente no mesmo caminho continua conflito');
ok(Object.keys(p2.p2SharedFiles(arquivos7, mesmaPasta.folders,
     mesmaPasta.folders[0])).sort().join() === 'dados.json,estilo.css,index.html',
   'arquivos da pasta compartilhada sao a uniao dos colegas (sem duplicar)');

// tela: botao, selo monocromatico e trava (checagem estatica)
for (const trecho of ['Adicionar modelo nesta pasta', 'p2AddModelHere',
    'mesma pasta', 'p2sharebadge', 'p2modeltag', 'p2FolderLocks',
    'p2CountsLabel', 'Remover modelo'])
  ok(html.includes(trecho), 'Projeto v2 mesma pasta na tela/codigo: ' + trecho);
ok(/\.p2sharebadge\{border:1\.5px dashed var\(--txt\)/.test(html) &&
   /\.p2shared\{outline:1\.5px dashed var\(--mut\)/.test(html),
   'selo mesma pasta monocromatico (tracejado, variaveis do tema)');

// ---------- sintaxe do script inteiro ----------
const main = html.slice(html.indexOf('<script>\n') + 9, html.indexOf('</script></body>'));
new vm.Script(main, { filename: 'index-main.js' });
n++; console.log('ok - script principal do index.html compila (sintaxe)');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
console.log('varredura: ' + hexes.length + ' hex + ' + rgbs.length +
  ' rgb/rgba, 0 com matiz');
