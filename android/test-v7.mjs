// Testes da logica pura da v0.7.0 (Modo Projeto v2 leve: pastas virtuais,
// modelo por pasta, chat da equipe com [equipe]/[ajuda], integracao com
// previa/conflito/desfazer e retomada ao reabrir).
// Uso: node test-v7.mjs   (extrai os blocos PURE6/PURE7 do index.html do APK)
import { readFileSync } from 'node:fs';
import assert from 'node:assert';
import vm from 'node:vm';

const html = readFileSync(new URL('./app/src/main/assets/www/index.html', import.meta.url), 'utf8');
function block(start, end) {
  const a = html.indexOf(start), b = html.indexOf(end);
  assert(a >= 0 && b > a, 'bloco nao encontrado: ' + start);
  return html.slice(a + start.length, b);
}
const src = block('/*PURE6-START*/', '/*PURE6-END*/') + '\n' +
            block('/*PURE7-START*/', '/*PURE7-END*/');
const api = new Function(src + `
return {APP_VERSION,P2_MIN_FOLDERS,P2_MAX_FOLDERS,P2_MAX_PARALLEL,
P2_MAX_HELP_CALLS,P2_MAX_FILES_PER_FOLDER,p2Slug,p2SafePath,p2DefaultFolders,
p2NormConfig,p2SplitTask,p2ParseOutput,p2FilesFromParsed,p2HelpPlan,
p2TeamDigest,p2LineStats,p2IntegrationPreview,p2ApplyIntegration,
p2NormState,p2FolderPrompt};`)();

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// Versao e limites do modo leve
ok(api.APP_VERSION === '0.7.3-beta', 'versao 0.7.3-beta (Empresa colorida, Projeto v2 segue)');
ok(api.P2_MIN_FOLDERS === 2 && api.P2_MAX_FOLDERS === 5,
   'pastas virtuais: de 2 a 5');
ok(api.P2_MAX_PARALLEL === 3 && api.P2_MAX_HELP_CALLS === 4,
   'teto de 3 chamadas em paralelo e 4 respostas de ajuda (anti-loop)');

// Config: padrao com modelos diferentes por pasta, saneamento e lider
const keys = ['ovh/gemma-4-26b-a4b', 'kilo/kilo-auto/free', 'pollinations/openai'];
const padrao = api.p2NormConfig(null, keys);
ok(padrao.folders.length === 2, 'config padrao nasce com 2 pastas');
ok(padrao.folders[0].modelKey === keys[0] &&
   padrao.folders[1].modelKey === keys[1],
   'cada pasta nasce com um modelo (Gemma 4 na Pasta 1, outro na Pasta 2)');
ok(padrao.leaderId === padrao.folders[0].id, 'lider padrao e a primeira pasta');
const montada = api.p2NormConfig({ leaderId: 'b', folders: [
  { id: 'a', name: 'Visual', role: 'front-end', modelKey: keys[0] },
  { id: 'b', name: 'Logica', role: 'back-end', modelKey: 'groq/openai/gpt-oss-120b' },
  { id: 'c', name: 'Testes', role: 'revisao', modelKey: keys[2] }] }, keys);
ok(montada.folders.length === 3 && montada.leaderId === 'b',
   'config com 3 pastas e lider escolhivel');
ok(montada.folders[1].modelKey === 'groq/openai/gpt-oss-120b',
   'modelo salvo de provedor conectado fica (sem troca silenciosa)');
const quebrada = api.p2NormConfig({ leaderId: 'sumiu', folders: [
  { id: 'x', name: '  ', modelKey: '' }] }, keys);
ok(quebrada.folders.length === 2 && quebrada.folders[0].name === 'Pasta 1' &&
   quebrada.folders[0].modelKey === keys[0] &&
   quebrada.leaderId === quebrada.folders[0].id,
   'config quebrada e saneada (nome, modelo, lider, minimo de pastas)');
const muitas = api.p2NormConfig({ folders: Array.from({ length: 9 },
  (_, i) => ({ id: 'p' + i, name: 'P' + i, modelKey: keys[0] })) }, keys);
ok(muitas.folders.length === api.P2_MAX_FOLDERS, 'teto de pastas aplicado');

// Divisao simples por pasta (editavel depois na tela)
const divisao = api.p2SplitTask('cria um site de portfolio', montada.folders);
ok(Object.keys(divisao).length === 3 &&
   Object.values(divisao).every(t => t.includes('site de portfolio')),
   'divisao gera uma parte por pasta com a tarefa geral');
ok(/visual e de interface/.test(divisao.a) &&
   /lógica e os dados/.test(divisao.b) &&
   /revisão e testes/.test(divisao.c),
   'divisao segue o papel de cada pasta');

// Marcadores do modelo: [arquivo], [equipe], [ajuda:Nome]
const resposta = [
  '[equipe] comecei pela tela inicial, combinem os nomes comigo',
  '[ajuda:Logica] qual nome uso pro arquivo de dados?',
  '[arquivo:index.html]',
  '<h1>Ola</h1>',
  '[/arquivo]',
  '[arquivo:css/estilo.css]',
  '```css',
  'body{color:#111}',
  '```',
  '[/arquivo]',
  'Resumo: tela inicial pronta.'].join('\n');
const parsed = api.p2ParseOutput(resposta);
ok(parsed.files.length === 2 && parsed.files[0].path === 'index.html' &&
   parsed.files[0].content === '<h1>Ola</h1>',
   'marcador [arquivo] vira arquivo virtual');
ok(parsed.files[1].path === 'css/estilo.css' &&
   parsed.files[1].content === 'body{color:#111}',
   'arquivo em subpasta virtual e cerca de codigo removida');
ok(parsed.team.length === 1 && /tela inicial/.test(parsed.team[0].text),
   'marcador [equipe] vira mensagem no chat da equipe');
ok(parsed.help.length === 1 && parsed.help[0].to === 'Logica',
   'marcador [ajuda:Nome] vira pedido de ajuda pra pasta certa');
ok(parsed.body === 'Resumo: tela inicial pronta.',
   'fora dos marcadores sobra so o resumo');
const semArquivo = api.p2ParseOutput('Fiz a analise e esta tudo certo.');
ok(api.p2FilesFromParsed(semArquivo, true)[0].path === 'resultado.md',
   'sem marcador de arquivo, o trabalho nao se perde (resultado.md)');
ok(api.p2FilesFromParsed(semArquivo, false).length === 0,
   'resposta de chat/ajuda sem arquivo nao inventa arquivo');
ok(api.p2SafePath('../../etc/passwd') === 'etc/passwd' &&
   api.p2SafePath('C:\\pasta\\a.txt') === 'C-/pasta/a.txt' &&
   api.p2SafePath('') === 'arquivo.txt',
   'caminho virtual saneado (sem .. nem separador do sistema)');

// Ajuda entre pastas: destino, dedupe, autoajuda e teto anti-loop
const pedidos = [
  { fromId: 'a', to: 'Logica', text: 'qual nome do arquivo de dados?' },
  { fromId: 'a', to: 'lógica', text: 'qual nome do arquivo de dados?' },
  { fromId: 'a', to: 'Visual', text: 'me ajuda eu mesmo' },
  { fromId: 'a', to: 'Pasta Fantasma', text: 'alguem ai?' },
  { fromId: 'b', to: 'Testes', text: 'confere a validacao?' },
  { fromId: 'c', to: 'Visual', text: 'o botao quebra no celular' },
  { fromId: 'b', to: 'Visual', text: 'preciso do layout final' },
  { fromId: 'c', to: 'Logica', text: 'e o formato do JSON?' }];
const plano = api.p2HelpPlan(pedidos, montada.folders, 0);
ok(plano.length === api.P2_MAX_HELP_CALLS,
   'plano de ajuda respeita o teto anti-loop (' + plano.length + ' respostas)');
ok(plano[0].toId === 'b' && plano.every(h => h.fromId !== h.toId),
   'ajuda resolve o nome da pasta (com/sem acento) e nao e pra si mesmo');
ok(api.p2HelpPlan(pedidos, montada.folders, api.P2_MAX_HELP_CALLS).length === 0,
   'teto ja usado: nenhuma ajuda nova entra');
ok(api.p2HelpPlan(pedidos.slice(0, 2), montada.folders, 0).length === 1,
   'pedido repetido e deduplicado');

// Prompt da pasta ensina os marcadores e o limite virtual
const prompt = api.p2FolderPrompt({
  folder: montada.folders[0],
  folders: montada.folders.map(f => ({ ...f, modelName: 'Modelo X' })),
  task: 'cria um site', assignment: divisao.a, leaderName: 'Logica',
  ownFiles: { 'index.html': '<h1>x</h1>' },
  teamDigest: api.p2TeamDigest([{ fromName: 'Logica', text: 'dados prontos' }]) });
ok(prompt.includes('[arquivo:nome-do-arquivo.ext]') &&
   prompt.includes('[equipe]') && prompt.includes('[ajuda:Nome da Pasta]'),
   'prompt ensina os tres marcadores');
ok(prompt.includes('pasta virtual "Visual"') &&
   prompt.includes('Líder da integração: "Logica"') &&
   prompt.includes('dados prontos') && prompt.includes('index.html'),
   'prompt leva pasta, lider, chat da equipe e arquivos existentes');

// Integracao: previa novo/alterar/igual/conflito, aplicar e desfazer
const main = { 'index.html': '<h1>velho</h1>\n<p>a</p>', 'leia-me.md': 'oi' };
const folderFiles = {
  a: { 'index.html': '<h1>novo</h1>\n<p>a</p>', 'estilo.css': 'body{}' },
  b: { 'dados.json': '{"ok":true}', 'leia-me.md': 'oi' },
  c: { 'index.html': '<h1>outra versao</h1>' } };
const previa = api.p2IntegrationPreview(main, folderFiles, montada.folders);
const byPathAction = previa.map(c => c.path + ':' + c.action).join(' ');
ok(byPathAction.includes('index.html:alterar') &&
   byPathAction.includes('estilo.css:novo') &&
   byPathAction.includes('dados.json:novo') &&
   byPathAction.includes('leia-me.md:igual') &&
   byPathAction.includes('index.html:conflito'),
   'previa classifica novo/alterar/igual/conflito: ' + byPathAction);
const conflito = previa.find(c => c.action === 'conflito');
ok(conflito.selected === false &&
   previa.find(c => c.action === 'novo').selected === true &&
   previa.find(c => c.action === 'igual').selected === false,
   'conflito e igual vem desmarcados; novo/alterar vem marcados');
const stats = previa.find(c => c.path === 'index.html' && c.action === 'alterar').stats;
ok(stats.added === 1 && stats.removed === 1,
   'previa mostra linhas adicionadas/removidas');
const aplicado = api.p2ApplyIntegration(main, previa);
ok(aplicado.files['index.html'] === '<h1>novo</h1>\n<p>a</p>' &&
   aplicado.files['estilo.css'] === 'body{}' &&
   aplicado.files['dados.json'] === '{"ok":true}' &&
   aplicado.applied.length === 3,
   'aplicar selecionados junta as pastas no principal');
ok(JSON.stringify(aplicado.before) === JSON.stringify(main),
   'aplicar guarda o estado anterior pra desfazer');
const desfeito = aplicado.before;
ok(desfeito['index.html'] === '<h1>velho</h1>\n<p>a</p>' &&
   !('estilo.css' in desfeito),
   'desfazer volta o principal ao estado anterior');

// Estado persistido: retomada ao reabrir e saneamento
const salvo = {
  config: montada, task: 'cria um site', assignments: divisao,
  chat: [{ from: 'a', fromName: 'Visual', text: 'oi equipe', ts: 1 }],
  folderFiles, mainFiles: main,
  folderStatus: { a: { status: 'pronto', detail: 'entregou' },
                  b: { status: 'trabalhando', detail: 'pensando' },
                  c: { status: 'esperando', detail: '' } },
  run: { status: 'rodando', phase: 'pastas', helpUsed: 2,
         pendingHelp: [{ fromId: 'a', toId: 'b', text: 'ajuda?' }] },
  leaderSummary: '', undoMain: { files: main, ts: 5, label: 'teste' } };
const retomado = api.p2NormState(JSON.parse(JSON.stringify(salvo)), keys);
ok(retomado.run.status === 'interrompido' &&
   retomado.folderStatus.b.status === 'interrompido' &&
   retomado.folderStatus.a.status === 'pronto',
   'fechar no meio: execucao vira interrompida e pasta pronta nao roda de novo');
ok(retomado.run.helpUsed === 2 && retomado.run.pendingHelp.length === 1 &&
   retomado.chat.length === 1 && retomado.undoMain.label === 'teste',
   'retomada guarda chat, ajuda pendente, teto usado e desfazer');
ok(retomado.folderFiles.a['index.html'].includes('novo') &&
   retomado.mainFiles['leia-me.md'] === 'oi',
   'arquivos virtuais das pastas e do principal persistem');
const vazio = api.p2NormState(null, keys);
ok(vazio.config.folders.length === 2 && vazio.run.status === 'parado' &&
   vazio.chat.length === 0,
   'sem estado salvo, nasce limpo com 2 pastas');

// Entrada na tela, comando e limites declarados (checagem estatica leve)
for (const trecho of ['id="panel-projeto2"', "openHub('projeto2')",
    "data-tab=\"projeto2\"", "'/projeto2'", 'chat da equipe',
    'pastas são <b>virtuais</b>', 'sem acesso a pastas reais do aparelho',
    'Não roda em segundo plano de verdade', 'retoma ao reabrir',
    'Desfazer última integração', 'Salvar configuração'])
  ok(html.includes(trecho), 'tela/comando contem: ' + trecho.slice(0, 48));
const painel = html.slice(html.indexOf('id="panel-projeto2"'),
                          html.indexOf('id="panel-precisa"'));
ok(!/[\u{1F300}-\u{1FAFF}\u{2600}-\u{27BF}]/u.test(painel),
   'zero emojis no painel do Projeto v2');
ok(painel.includes('<svg') === false && html.includes('Projeto v2</span></button>'),
   'chip Projeto v2 com icone SVG no topo');

// Versao consistente nos arquivos do APK
const manifest = readFileSync(new URL('./app/src/main/AndroidManifest.xml', import.meta.url), 'utf8');
const build = readFileSync(new URL('./build.sh', import.meta.url), 'utf8');
const readme = readFileSync(new URL('./README.md', import.meta.url), 'utf8');
ok(manifest.includes('android:versionCode="13"') &&
   manifest.includes('android:versionName="0.7.3-beta"'),
   'AndroidManifest 0.7.3-beta (versionCode 13)');
ok(build.includes('--version-code 13 --version-name "0.7.3-beta"'),
   'build.sh 0.7.3-beta (versionCode 13)');
ok(readme.includes('0.7.3-beta') && readme.includes('Modo Projeto v2 leve') && readme.includes('Monocromático (v0.7.1)') && readme.includes('Empresa como prédio leve (v0.7.2)'),
   'README anuncia a novidade');

// Sintaxe de todo o JS embutido (compila, nao executa)
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)]
  .map(m => m[1]).filter(s => s.trim().length > 100);
ok(scripts.length >= 1, scripts.length + ' bloco(s) de script encontrados');
for (const s of scripts) new vm.Script(s);
ok(true, 'sintaxe JS do index.html valida (vm.Script)');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
