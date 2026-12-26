// Testes da logica pura da v0.6.0 (temas monocromaticos desde a v0.7.1, Empresa-predio desde a v0.7.2, loja, Modo Call, Best-of-N, atualizacao, editor).
// Uso: node test-v6.mjs   (extrai os blocos PURE/PURE6 do index.html do APK)
import { readFileSync } from 'node:fs';
import assert from 'node:assert';

const html = readFileSync(new URL('./app/src/main/assets/www/index.html', import.meta.url), 'utf8');
function block(start, end) {
  const a = html.indexOf(start), b = html.indexOf(end);
  assert(a >= 0 && b > a, 'bloco nao encontrado: ' + start);
  return html.slice(a + start.length, b);
}
const src = block('/*PURE-START*/', '/*PURE-END*/') + '\n' +
            block('/*PURE6-START*/', '/*PURE6-END*/');
const api = new Function(src + `
return {APP_VERSION,THEMES,LEGACY_THEME_MAP,migrateThemeId,toGrayHex,isGrayHex,
grayCustomTheme,themeById,hexToRgb,mixHex,relLuminance,contrastRatio,
bestTextOn,customThemeVars,STORE_NEW_ITEMS,storeNormState,storeToggleFav,
storeSetInstalled,storeIsInstalled,storeFilterItems,sanitizeStoreItem,
buildStorePackage,parseStorePackage,VOICE_PRESETS,voicePresetById,
createCallState,parseCallUtterance,applyCallUtterance,fmtDuration,callSummary,
pickBestModels,parseJudgeRanking,heuristicRank,runBestOfN,compareVersions,
parseUpdateInfo,formatLight,findNextInText};`)();

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// Versao e temas (v0.7.2 Empresa-predio, monocromatico desde a v0.7.1)
ok(api.APP_VERSION === '0.7.3-beta', 'versao 0.7.3-beta (Empresa colorida)');
ok(api.THEMES.length === 3, api.THEMES.length + ' temas (Branco e Preto/Claro/personalizado cinza)');
ok(api.THEMES[0].id === 'escuro' && api.THEMES[0].name === 'Branco e Preto' && !api.THEMES[0].light,
   'Branco e Preto (escuro) e o padrao');
const claro = api.themeById('claro');
ok(claro.name === 'Branco e Preto Claro' && claro.light && api.relLuminance(claro.sw[0]) > 0.7,
   'Branco e Preto Claro e claro de verdade (fundo luminoso)');
ok(api.contrastRatio(claro.sw[0], claro.sw[2]) > 10, 'claro: contraste fundo/destaque alto');
ok(api.THEMES.every(t => t.sw.every(c => api.isGrayHex(c))),
   'swatches dos temas sao so cinza');
ok(!api.THEMES.some(t => ['roxo', 'oceano', 'floresta', 'por-do-sol'].includes(t.id)),
   'nenhum tema colorido na lista');
for (const legacy of ['roxo', 'oceano', 'floresta', 'por-do-sol'])
  ok(api.migrateThemeId(legacy) === 'escuro', 'tema colorido antigo ' + legacy + ' migra pro Branco e Preto');
ok(api.migrateThemeId('claro') === 'claro' && api.migrateThemeId('personalizado') === 'personalizado',
   'claro/personalizado nao mudam na migracao');
ok(new Set(api.THEMES.map(t => t.id)).size === api.THEMES.length, 'ids de temas unicos');
ok(api.themeById('nao-existe').id === 'escuro', 'tema desconhecido cai no escuro');
// Personalizado: cor vira cinza de mesma luminosidade; texto legivel nos dois lados
const customClaro = api.customThemeVars('#f5f0e6', '#ff7a45');
ok(customClaro.light && customClaro.vars['--txt'] === '#111111', 'personalizado claro: texto escuro');
ok(Object.values(customClaro.vars).every(v => api.isGrayHex(v)),
   'personalizado claro: todas as variaveis em cinza');
ok(api.contrastRatio(customClaro.vars['--bg'], customClaro.vars['--txt']) > 7,
   'personalizado claro: contraste legivel');
const customEscuro = api.customThemeVars('#0a1428', '#22b8f0');
ok(!customEscuro.light && customEscuro.vars['--txt'] === '#ffffff', 'personalizado escuro: texto claro');
ok(Object.values(customEscuro.vars).every(v => api.isGrayHex(v)),
   'personalizado escuro: todas as variaveis em cinza');
ok(api.contrastRatio(customEscuro.vars['--acc'], customEscuro.vars['--onacc']) > 3,
   'personalizado: texto sobre o destaque legivel');
ok(api.customThemeVars('lixo', 'tambem-lixo').vars['--bg'] === '#111111',
   'personalizado invalido cai no padrao seguro (cinza)');
ok(Math.abs(api.relLuminance(api.toGrayHex('#22b8f0')) - api.relLuminance('#22b8f0')) < 0.01,
   'toGrayHex preserva a luminosidade relativa');
ok(api.mixHex('#000000', '#ffffff', 0.5) === '#808080', 'mixHex mistura cores');

// Loja: catalogo novo, busca/filtro, favoritos, instalar, pacote exportar/importar
const items = api.STORE_NEW_ITEMS;
ok(items.length >= 12, items.length + ' itens novos na loja');
for (const kind of ['skill', 'assistente', 'equipe'])
  ok(items.some(i => i.kind === kind), 'loja tem ' + kind);
ok(new Set(items.map(i => i.id)).size === items.length, 'ids da loja unicos');
ok(items.every(i => i.name && i.desc && i.cat), 'todo item tem nome/descricao/categoria');
ok(items.filter(i => i.kind !== 'equipe').every(i => i.prompt && i.prompt.length > 40),
   'skills/assistentes novos tem prompt de verdade');
ok(items.filter(i => i.kind === 'equipe').every(i => i.roles.length >= 2),
   'equipes novas tem 2+ papeis');
let state = api.storeNormState(null);
ok(state.installed.length === 0 && state.favs.length === 0, 'estado da loja comeca vazio');
state = api.storeSetInstalled(state, items[0].id, true);
ok(api.storeIsInstalled(items[0], state), 'instalar marca instalado');
state = api.storeSetInstalled(state, items[0].id, false);
ok(!api.storeIsInstalled(items[0], state), 'desinstalar desmarca');
ok(api.storeIsInstalled({ id: 'skill:x', builtin: true }, state),
   'item que ja vinha no app conta como instalado');
state = api.storeToggleFav(state, items[1].id);
ok(state.favs.includes(items[1].id), 'favoritar funciona');
state = api.storeToggleFav(state, items[1].id);
ok(!state.favs.includes(items[1].id), 'desfavoritar funciona');
const busca = api.storeFilterItems(items, 'youtube', 'todos', state);
ok(busca.length >= 1 && busca.every(i => /youtube/i.test(i.name + i.desc + i.cat)),
   'busca da loja acha por nome/descricao');
ok(api.storeFilterItems(items, '', 'equipe', state).every(i => i.kind === 'equipe'),
   'filtro por tipo (equipes)');
const favState = api.storeToggleFav(state, items[2].id);
ok(api.storeFilterItems(items, '', 'favoritos', favState).length === 1, 'filtro favoritos');
const pkg = api.buildStorePackage(items, api.storeSetInstalled(favState, items[0].id, true));
ok(pkg.tipo === 'freecode-pacote-loja' && pkg.itens.length === 1, 'exportar pacote leva instalados');
const parsed = api.parseStorePackage(JSON.stringify(pkg));
ok(parsed.itens.length === 1 && parsed.itens[0].id === items[0].id, 'importar pacote (ida e volta)');
ok(parsed.favoritos.includes(items[2].id), 'pacote leva favoritos');
assert.throws(() => api.parseStorePackage('nao e json'), /inválido/); n++;
console.log('ok - pacote quebrado e recusado com erro claro');
assert.throws(() => api.parseStorePackage('{"tipo":"outro","itens":[]}'), /inválido/); n++;
console.log('ok - pacote sem marcador e recusado');
const malicioso = api.parseStorePackage(JSON.stringify({ tipo: 'freecode-pacote-loja', itens: [
  { kind: 'skill', ref: 'x', name: 'X', prompt: 'faz algo' },
  { kind: 'virus', ref: 'y', name: 'Y', prompt: 'apaga tudo' },
  { kind: 'equipe', ref: 'z', name: 'Z', roles: ['lider', 'hacker'] }] }));
ok(malicioso.itens.length === 2, 'importacao descarta tipo desconhecido');
ok(malicioso.itens[1].roles.join() === 'programador,testador',
   'equipe importada com papel invalido cai em papeis seguros');

// Modo Call: vozes, intencoes (memoria/tarefa/encerrar/conversa), resumo
ok(api.VOICE_PRESETS.length >= 4, api.VOICE_PRESETS.length + ' estilos de voz');
ok(api.VOICE_PRESETS.every(v => v.pitch > 0 && v.rate > 0), 'vozes tem tom/velocidade validos');
ok(api.voicePresetById('robo').pitch < api.voicePresetById('aguda').pitch,
   'robo mais grave que aguda');
ok(api.parseCallUtterance('adiciona na memória que o site é azul').type === 'memory',
   'call: "adiciona na memória" vira memoria');
ok(api.parseCallUtterance('lembra que o botão é verde').text.includes('botão é verde'),
   'call: "lembra que" guarda o texto com acento');
ok(api.parseCallUtterance('tarefa: cria um site de portfólio').type === 'task',
   'call: "tarefa:" vira tarefa combinada');
ok(api.parseCallUtterance('quando desligar, faz um resumo do projeto').type === 'task',
   'call: "quando desligar" vira tarefa');
ok(api.parseCallUtterance('encerra').type === 'end', 'call: "encerra" desliga');
ok(api.parseCallUtterance('como faço um botão em CSS?').type === 'chat',
   'call: pergunta comum e conversa');
let call = api.createCallState();
call = api.applyCallUtterance(call, 'adiciona na memória o tema é roxo').state;
call = api.applyCallUtterance(call, 'tarefa: monta a landing page').state;
call = api.applyCallUtterance(call, 'e aí, tudo bem?').state;
ok(call.memories.length === 1 && call.tasks.length === 1 && call.turns.length === 3,
   'call: estado acumula memoria, tarefa e transcricao');
const resumo = api.callSummary(call, 125);
ok(resumo.includes('02:05') && resumo.includes('tema é roxo') &&
   resumo.includes('landing page') && resumo.includes('fila'),
   'call: resumo ao encerrar tem duracao, memoria e tarefa na fila');
ok(api.fmtDuration(9) === '00:09' && api.fmtDuration(600) === '10:00', 'cronometro mm:ss');

// Best-of-N: escolha de modelos, juiz (mock), fallback e erro total
const models = [
  { key: 'a/1', name: 'Modelo A', prov: 'a', ready: true },
  { key: 'a/2', name: 'Modelo A2', prov: 'a', ready: true },
  { key: 'b/1', name: 'Modelo B', prov: 'b', ready: true },
  { key: 'c/1', name: 'Modelo C', prov: 'c', ready: true },
  { key: 'd/1', name: 'Modelo D (chave)', prov: 'd', ready: false }];
const picked = api.pickBestModels(models, 3, 'b/1');
ok(picked.length === 3 && picked[0].key === 'b/1', 'best: N=3 com o modelo atual primeiro');
ok(new Set(picked.map(m => m.prov)).size === 3, 'best: provedores diferentes');
ok(!picked.some(m => !m.ready), 'best: so modelos free prontos (sem chave)');
ok(api.parseJudgeRanking('[2, 1, 3]', 3).join() === '1,0,2', 'juiz: array JSON vira ranking');
ok(api.parseJudgeRanking('a melhor é a 3, depois 1 e 2', 3).join() === '2,0,1',
   'juiz: texto livre com numeros tambem vira ranking');
ok(api.parseJudgeRanking('sei lá', 3) === null, 'juiz: resposta vaga nao vira ranking');
ok(api.heuristicRank([{ text: 'curto' }, { text: 'x'.repeat(900) + '\n```js\ncode\n```' }])[0] === 1,
   'heuristica prefere resposta completa com codigo');
const mockCall = async (m) => 'Resposta do ' + m.name + ' ' + 'detalhe '.repeat(m.name.length * 4);
const mockJudge = async () => '[3, 1, 2]';
const best = await api.runBestOfN('tarefa teste', picked, mockCall, mockJudge);
ok(best.judgeUsed && best.ranking.join() === '2,0,1' && best.winner === 2,
   'best-of-n com juiz mock escolhe o vencedor do ranking');
ok(best.results.length === 3 && best.results.every(r => r.text), 'best: todos responderam em paralelo');
const bestSemJuiz = await api.runBestOfN('tarefa', picked.slice(0, 2),
  async (m) => m.name === 'Modelo B' ? 'oi' : 'resposta longa '.repeat(60) + '```\ncodigo\n```',
  async () => { throw new Error('juiz caiu'); });
ok(!bestSemJuiz.judgeUsed && bestSemJuiz.winner === 1 &&
   /automática/.test(bestSemJuiz.judgeNote), 'best: juiz falhando cai na comparacao automatica honesta');
const bestUmSo = await api.runBestOfN('tarefa', picked.slice(0, 2),
  async (m) => { if (m.name === 'Modelo B') throw new Error('limite 429'); return 'unica resposta'; },
  mockJudge);
ok(bestUmSo.winner === 1 && /Só um/.test(bestUmSo.judgeNote), 'best: um so respondendo vence sem juiz');
const bestNenhum = await api.runBestOfN('tarefa', picked.slice(0, 2),
  async () => { throw new Error('sem internet'); }, mockJudge);
ok(bestNenhum.winner === -1 && bestNenhum.results.every(r => r.error),
   'best: nenhum respondendo reporta os erros');

// Atualizacao: comparacao de versao e parse da fonte
ok(api.compareVersions('0.7.2-beta', '0.7.1-beta') > 0, 'update: 0.7.2 > 0.7.1');
ok(api.compareVersions('0.6.0', '0.6.0-beta') === 0, 'update: mesma versao empata');
ok(api.compareVersions('1.0.0', '0.9.9') > 0 && api.compareVersions('0.5.9', '0.6.0') < 0,
   'update: comparacao numerica por partes');
const info = api.parseUpdateInfo({ version: '0.7.2-beta', apkUrl: 'https://exemplo.com/app.apk', notes: 'novidades' });
ok(info && info.version === '0.7.2-beta' && info.apkUrl.endsWith('.apk'), 'update: fonte valida');
ok(api.parseUpdateInfo({ version: '0.7.0' }) === null, 'update: sem link do APK e invalido');
ok(api.parseUpdateInfo({ version: '0.7.0', apkUrl: 'javascript:alert(1)' }) === null,
   'update: link perigoso e recusado');
ok(api.parseUpdateInfo(null) === null, 'update: fonte vazia e invalida');

// Editor leve: formatar e buscar
ok(api.formatLight('{"a":1,"b":[2,3]}') === '{\n  "a": 1,\n  "b": [\n    2,\n    3\n  ]\n}',
   'editor: formata JSON com indentacao');
ok(api.formatLight('linha  \n\n\n\noutra   ') === 'linha\n\noutra\n',
   'editor: limpa espacos e linhas em branco repetidas');
const found = api.findNextInText('Botão verde, botão azul, BOTÃO roxo', 'botão', 0);
ok(found.count === 3 && found.index === 0, 'editor: busca conta ocorrencias sem ligar pra caixa');
ok(api.findNextInText('a b a b a', 'a', 2).index === 4, 'editor: buscar proximo avanca');
ok(api.findNextInText('abc', 'z', 0).index === -1, 'editor: busca sem resultado');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
