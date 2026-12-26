// Testes da v0.8.0-beta (arquivos de verdade no celular):
// workspace por projeto, IA (mock) gera 3 arquivos com aprovacao/diff,
// recusar nao grava, checkpoint/desfazer, editar/salvar persiste,
// preview HTML com CSS/JS inlinados, zip do projeto conferido,
// importar arquivo/zip, compartilhar/SAF (intents no Java), midia
// (SVG->PNG protocolo, WAV gerado), Empresa/Projeto v2 gravando,
// pontinhos animados e UI nova monocromatica.
// Uso: node test-v80.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');
const java = read('./app/src/main/java/com/freecode/app/MainActivity.java');

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// ---------- versao 0.8.0-beta / versionCode 15 ----------
ok(html.includes("const APP_VERSION='0.8.0-beta';"), 'APP_VERSION 0.8.0-beta');
ok((html.match(/<span class="ver">0\.8\.0-beta<\/span>/g) || []).length === 3,
   '3 selos de versao na 0.8.0-beta');
ok(manifest.includes('android:versionCode="15"') &&
   manifest.includes('android:versionName="0.8.0-beta"'),
   'AndroidManifest 0.8.0-beta (versionCode 15)');
ok(build.includes('--version-code 15 --version-name "0.8.0-beta"'),
   'build.sh 0.8.0-beta (versionCode 15)');
ok(java.includes('return "0.8.0-beta"'), 'ponte nativa reporta 0.8.0-beta');
ok(html.includes("store.get('v80seen',false)") && html.includes('bootV8()'),
   'novidade da 0.8.0 mostrada uma vez (v80seen)');

// ---------- ponte nativa de arquivos ----------
for (const m of ['fsList', 'fsRead', 'fsWrite', 'fsMkdir', 'fsDelete',
                 'fsRename', 'fsExists', 'shareFile', 'shareBytes',
                 'viewFile', 'saveBytesAs'])
  ok(java.includes('public ' + (m.startsWith('fsExists') || m.startsWith('share') ||
     m.startsWith('view') || m.startsWith('save') ? 'boolean ' : 'String ') + m + '('),
     'ponte nativa tem ' + m);
ok(java.includes('getFilesDir(), "freecode-workspace"'),
   'workspace no armazenamento interno do app');
ok(java.includes('getCanonicalPath()') &&
   java.includes('startsWith(rootPath + File.separator)'),
   'caminho canonico impede escapar do workspace');
ok(java.includes('Intent.ACTION_SEND') &&
   java.includes('FLAG_GRANT_READ_URI_PERMISSION'),
   'compartilhar via share sheet com permissao de leitura');
ok(java.includes('Intent.ACTION_CREATE_DOCUMENT') &&
   java.includes('openOutputStream'),
   'salvar em Downloads via SAF (ACTION_CREATE_DOCUMENT)');
ok(java.includes('class FilesProvider extends ContentProvider') &&
   manifest.includes('com.freecode.app.files') &&
   manifest.includes('android:grantUriPermissions="true"'),
   'provider proprio pra compartilhar/abrir arquivo interno');
ok(!manifest.includes('WRITE_EXTERNAL_STORAGE') &&
   !manifest.includes('READ_EXTERNAL_STORAGE'),
   'sem permissao ampla de armazenamento (SAF/seletor bastam)');

// ---------- tela Arquivos / integracoes na UI ----------
for (const frag of ['data-tab="arquivos"', 'id="panel-arquivos"',
  'id="wsTree"', 'id="wsEditor"', 'id="wsApprove"', 'wsApproveDecide(true)',
  'wsApproveReject()', "openHub('arquivos')", "'/arquivos'",
  'Compartilhar zip do projeto', 'Salvar zip em Downloads',
  'Enviar projeto pro PC', 'Importar do celular', 'Desfazer (checkpoint)',
  'Preview ao vivo', 'Gerar som .wav', 'Gerar PNG do SVG aberto'])
  ok(html.includes(frag), 'UI Arquivos tem: ' + frag);
ok(html.includes('wsFileProtocolNote()') &&
   html.includes('wsHandleAgentReply(reply,text)'),
   'chat Build usa protocolo de arquivos e trata a resposta');
ok(html.includes('Empresa: gravar') && html.includes('wsProposeFiles(items'),
   'Empresa propoe gravar os arquivos da equipe com aprovacao');
ok(html.includes("path:'projeto-v2/'+p2Slug(g.name)+'/'+path") &&
   html.includes('Projeto v2: gravar a integracao na raiz do projeto'),
   'Projeto v2 grava pastas em projeto-v2/ e integracao na raiz');
ok(html.includes('@keyframes fcDotWave') && html.includes('@keyframes fcBubble'),
   'pontinhos animados da v0.7.4 mantidos');
ok(html.includes('Free-Models') && html.includes('modelVisible'),
   'regra Free-Models mantida');

// CSS novo monocromatico (sem matiz fora da Empresa)
const css80 = html.slice(html.indexOf('/* ---- v0.8.0: Arquivos'),
                         html.indexOf('/* ---- v0.7.2: Empresa leve'));
const hexes = css80.match(/#[0-9a-fA-F]{6}/g) || [];
ok(hexes.every(h => h.slice(1, 3) === h.slice(3, 5) &&
                    h.slice(3, 5) === h.slice(5, 7)),
   'CSS da tela Arquivos so branco/preto/cinza (' + hexes.length + ' hex)');

// ---------- nucleo funcional (workspace virtual + stubs) ----------
const start = html.indexOf('/*PURE80-START*/');
const end = html.indexOf('/* integracao: aba, comandos, paleta, chat, Empresa, Projeto v2 */');
assert(start >= 0 && end > start, 'bloco v0.8.0 nao encontrado');
const core = html.slice(start, end);
const storeMap = new Map();
const sandbox = {
  console, TextEncoder, TextDecoder, Blob, Response,
  DecompressionStream: globalThis.DecompressionStream,
  btoa: (s) => Buffer.from(s, 'binary').toString('base64'),
  atob: (s) => Buffer.from(s, 'base64').toString('binary'),
  store: {
    get: (k, d) => storeMap.has(k) ? JSON.parse(storeMap.get(k)) : d,
    set: (k, v) => storeMap.set(k, JSON.stringify(v)),
  },
  curProject: 'meu-site',
  curAccountId: null,
  curProj: () => ({ id: 'meu-site', name: 'Meu Site' }),
  uid: () => 'id' + Math.random().toString(36).slice(2, 9),
  esc: (s) => String(s).replace(/&/g, '&amp;').replace(/</g, '&lt;'),
  p2EscAttr: (s) => String(s).replace(/"/g, '&quot;'),
  document: { querySelectorAll: () => [] },
  $: () => null,
  S: { mode: 'Build' },
  sysMsg: () => {},
  prompt: () => null,
  confirm: () => true,
  navigator: {},
  Image: class { },
  URL,
};
sandbox.window = sandbox;
sandbox.globalThis = sandbox;
const api = new Function('sandbox', `
  with (sandbox) {
    ${core}
    return {wsSafePath, wsMime, wsParseAgentFiles, wsFilesFromFences,
      wsDiffLines, wsCrc32, wsZipStore, wsZipList, wsMakeWav, wsNoteFreq,
      wsInlineHtml, wsList, wsReadText, wsReadBytes, wsWriteText, wsExists,
      wsMkdir, wsRename, wsDelete, wsWalk, wsProposeFiles, wsUndoLast,
      wsHandleAgentReply, wsProjectZip, wsUnzip, wsEnc, wsDec, wsB64,
      wsAgentItems, wsCheckpoints};
  }`)(sandbox);

// caminhos seguros
ok(api.wsSafePath('index.html') === 'index.html', 'caminho simples ok');
ok(api.wsSafePath('../segredo.txt') === null, 'traversal ../ recusado');
ok(api.wsSafePath('/etc/passwd') === 'etc/passwd', 'absoluto vira relativo');
ok(api.wsSafePath('docs/nota.md') === 'docs/nota.md', 'subpasta ok');
ok(api.wsMime('a.html') === 'text/html' && api.wsMime('a.zip') === 'application/zip',
   'mime por extensao');

// IA mock gera 3 arquivos, com aprovacao
let approvalSeen = null;
sandbox.__wsDecider = async (items, title) => {
  approvalSeen = { items: items.map(i => i.path + ':' + i.action), title };
  return items.map(i => i.path);
};
const replyMock = 'Criei seu site!\n' +
  '[arquivo:index.html]\n<!DOCTYPE html><html><head>' +
  '<link rel="stylesheet" href="style.css"></head><body><h1>Oi</h1>' +
  '<script src="script.js"></' + 'script></body></html>\n[/arquivo]\n' +
  '[arquivo:style.css]\nbody{background:#111;color:#fff}\n[/arquivo]\n' +
  '[arquivo:script.js]\nconsole.log("oi");\n[/arquivo]';
const shown = await api.wsHandleAgentReply(replyMock, 'faz um site pra mim');
ok(approvalSeen && approvalSeen.items.length === 3 &&
   approvalSeen.items.every(i => i.endsWith(':novo')),
   'cartao de aprovacao viu 3 arquivos novos');
ok(api.wsReadText('index.html').includes('<h1>Oi</h1>') &&
   api.wsReadText('style.css').includes('background') &&
   api.wsReadText('script.js').includes('console.log'),
   '3 arquivos gravados de verdade no workspace');
ok(shown.includes('Arquivos criados no projeto: index.html, style.css, script.js'),
   'conversa mostra o que foi criado');
ok(api.wsList('').map(i => i.name).join(',') === 'index.html,script.js,style.css',
   'explorador lista os arquivos');

// preview HTML inlina CSS/JS do projeto
const preview = api.wsInlineHtml(api.wsReadText('index.html'),
  (rel) => api.wsReadText(rel));
ok(preview.includes('<style>') && preview.includes('background:#111') &&
   preview.includes('console.log("oi")') && !preview.includes('href="style.css"'),
   'preview ao vivo inlina style.css e script.js');

// recusar nao grava
sandbox.__wsDecider = async () => [];
const resReject = await api.wsProposeFiles(
  [{ path: 'recusado.txt', bytes: api.wsEnc('nao grava') }], 'teste recusa');
ok(resReject.applied.length === 0 && !api.wsExists('recusado.txt'),
   'recusar no cartao nao grava nada');

// editar com diff + desfazer restaura
sandbox.__wsDecider = async (items) => items.map(i => i.path);
const before = api.wsReadText('index.html');
await api.wsProposeFiles(
  [{ path: 'index.html', bytes: api.wsEnc(before.replace('Oi', 'Tchau')) }],
  'editar index');
ok(api.wsReadText('index.html').includes('Tchau'), 'edicao aprovada gravou');
const diff = api.wsDiffLines('a\nb\nc', 'a\nB\nc\nd');
ok(diff.added === 2 && diff.removed === 1, 'diff conta +2/-1 linhas');
ok(api.wsUndoLast() && api.wsReadText('index.html') === before,
   'desfazer (checkpoint) restaura o conteudo anterior');

// editar/salvar persiste (store sobrevive a "reabrir")
api.wsWriteText('docs/nota.md', '# Nota\npersistiu');
ok(api.wsReadText('docs/nota.md').includes('persistiu') &&
   storeMap.has('wsVirtual'),
   'arquivo em subpasta persiste no armazenamento');
ok(api.wsList('').some(i => i.name === 'docs' && i.dir),
   'explorador mostra a pasta docs');

// mkdir/renomear/apagar
api.wsMkdir('assets');
ok(api.wsList('').some(i => i.name === 'assets' && i.dir), 'criar pasta');
api.wsRename('docs/nota.md', 'docs/nota-final.md');
ok(api.wsExists('docs/nota-final.md') && !api.wsExists('docs/nota.md'),
   'renomear arquivo');
api.wsDelete('assets');
ok(!api.wsList('').some(i => i.name === 'assets'), 'apagar pasta vazia');

// zip do projeto: exportar e conferir conteudo + importar de volta
const zip = api.wsProjectZip();
ok(zip && zip.name === 'Meu-Site.zip' && zip.count >= 4,
   'zip do projeto montado (' + (zip && zip.count) + ' arquivos)');
const listed = api.wsZipList(zip.bytes);
ok(listed && listed.some(e => e.path === 'index.html') &&
   listed.some(e => e.path === 'docs/nota-final.md'),
   'zip lista index.html e docs/nota-final.md');
const extracted = await api.wsUnzip(zip.bytes);
const idxEntry = extracted.find(e => e.path === 'index.html');
ok(idxEntry && api.wsDec(idxEntry.bytes) === before,
   'extrair o zip devolve o conteudo exato');
// importar arquivo avulso via propose (mesmo caminho do importar da UI)
const resImport = await api.wsProposeFiles(
  [{ path: 'importado.csv', bytes: api.wsEnc('nome,idade\nAna,30') }],
  'Importar 1 arquivo');
ok(resImport.applied.includes('importado.csv') &&
   api.wsReadText('importado.csv').includes('Ana,30'),
   'importar arquivo grava no projeto');

// midia: WAV gerado + protocolo som/png
const wav = api.wsMakeWav('C4:0.3 E4:0.3 G4:0.6');
ok(api.wsDec(wav.subarray(0, 4)) === 'RIFF' &&
   api.wsDec(wav.subarray(8, 12)) === 'WAVE' && wav.length > 40000,
   'WAV gerado no aparelho (RIFF/WAVE, ' + wav.length + ' bytes)');
ok(Math.abs(api.wsNoteFreq('A4') - 440) < 0.01, 'A4 = 440Hz');
const mediaItems = await api.wsAgentItems(
  api.wsParseAgentFiles('[som:musica.wav]C4:0.2 G4:0.4[/som]').files);
ok(mediaItems.length === 1 && mediaItems[0].path === 'musica.wav' &&
   api.wsDec(mediaItems[0].bytes.subarray(0, 4)) === 'RIFF',
   'protocolo [som:] vira arquivo .wav de verdade');
const docItems = await api.wsAgentItems(api.wsParseAgentFiles(
  '[arquivo:README.md]# Oi[/arquivo][arquivo:dados.json]{"a":1}[/arquivo]' +
  '[arquivo:imagem.svg]<svg xmlns="http://www.w3.org/2000/svg"></svg>[/arquivo]').files);
ok(docItems.length === 3, 'documento, JSON e SVG entram como arquivos');

// Plan nao grava
sandbox.S.mode = 'Plan';
const planShown = await api.wsHandleAgentReply(
  '[arquivo:plano.txt]nao grava[/arquivo]', 'faz um arquivo');
ok(!api.wsExists('plano.txt') && planShown.includes('Modo Plan'),
   'modo Plan nao grava arquivo (/start executa)');
sandbox.S.mode = 'Build';

// fallback de cercas de codigo quando o modelo ignora o protocolo
const fenced = api.wsFilesFromFences(
  '```html\n<h1>x</h1>\n```\n```css\nbody{}\n```');
ok(fenced.map(f => f.path).join(',') === 'index.html,style.css',
   'fallback: blocos de codigo viram index.html/style.css');

console.log('\n' + n + ' testes passaram (v0.8.0 arquivos no celular)');
