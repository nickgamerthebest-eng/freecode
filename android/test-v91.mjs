// Testes da v0.9.1-beta (MCPs leve no celular):
// catalogo estatico espelhando a Loja de MCPs do PC (rea/ghidra e
// outros, comando exato/fonte/chave), aviso claro de que MCP de verdade
// roda no PC (nada instala no celular), status via PC pareado pelo canal
// existente (Bearer, 404 = aviso claro), versao 0.9.1-beta/code 20 e
// monocromatico fora das excecoes (Empresa colorida + arvore pixelada).
// Uso: node test-v91.mjs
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

// ---------- versao 0.9.1-beta / versionCode 20 ----------
ok(html.includes("const APP_VERSION='0.9.1-beta';"), 'APP_VERSION 0.9.1-beta');
ok((html.match(/<span class="ver">0\.9\.1-beta<\/span>/g) || []).length === 3,
   '3 selos de versao na 0.9.1-beta');
ok(manifest.includes('android:versionCode="20"') &&
   manifest.includes('android:versionName="0.9.1-beta"'),
   'AndroidManifest 0.9.1-beta (versionCode 20)');
ok(build.includes('--version-code 20 --version-name "0.9.1-beta"'),
   'build.sh 0.9.1-beta (versionCode 20)');
ok(readme.includes('`0.9.1-beta` (versionCode 20)'), 'README na 0.9.1-beta (code 20)');
ok(readme.includes('MCPs leve (v0.9.1)'), 'README explica a aba MCPs leve');

// ---------- sintaxe dos scripts embutidos ----------
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
ok(scripts.length >= 2, scripts.length + ' blocos <script> pra conferir sintaxe');
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe de todos os scripts embutidos valida');

// ---------- funcoes puras v0.9.1 (extraidas do index.html) ----------
const pureStart = html.indexOf('/*PURE91-START*/');
const pureEnd = html.indexOf('/*PURE91-END*/');
assert(pureStart >= 0 && pureEnd > pureStart, 'bloco PURE91 nao encontrado');
const pure = html.slice(pureStart, pureEnd);
const api = new Function(pure + `
return {MCP_CATALOG,mcpCmdLine,mcpFilterCatalog,mcpPcStatus,mcpStatusLabel};`)();

// ---------- catalogo: rea/ghidra + outros, comando/fonte/chave ----------
const ids = api.MCP_CATALOG.map(e => e.id);
ok(ids.includes('rea') && ids.includes('ghidra'),
   'catalogo tem rea e ghidra (' + ids.join(', ') + ')');
ok(api.MCP_CATALOG.length >= 10, api.MCP_CATALOG.length + ' MCPs no catalogo leve');
ok(new Set(ids).size === ids.length, 'ids do catalogo sem repeticao');
const rea = api.MCP_CATALOG.find(e => e.id === 'rea');
const ghidra = api.MCP_CATALOG.find(e => e.id === 'ghidra');
ok(rea.setupChoice === 'rea' && ghidra.setupChoice === 'ghidra',
   'rea/ghidra marcados como escolha do setup do PC');
ok(api.mcpCmdLine(rea.command, rea.args) === 'npx -y rea-agents@latest mcp',
   'comando exato do REA: npx -y rea-agents mcp');
ok(api.mcpCmdLine(ghidra.command, ghidra.args) ===
   'uvx --from git+https://github.com/LaurieWired/GhidraMCP ghidra-mcp --ghidra-server http://127.0.0.1:8080/',
   'comando exato do GhidraMCP');
ok(rea.source.includes('github.com/morluto/rea') &&
   ghidra.source.includes('github.com/LaurieWired/GhidraMCP'),
   'fonte oficial de rea/ghidra no catalogo');
ok(api.MCP_CATALOG.every(e => e.id && e.name && e.desc && e.category &&
   e.command && Array.isArray(e.args) && Array.isArray(e.envKeys) && e.source),
   'todo item tem id/nome/descricao/categoria/comando/args/envKeys/fonte');
const brave = api.MCP_CATALOG.find(e => e.id === 'brave-search');
ok(brave && brave.envKeys.includes('BRAVE_API_KEY'),
   'brave-search declara BRAVE_API_KEY');
ok(api.mcpCmdLine('npx', ['-y', 'pacote com espaco']) === 'npx -y "pacote com espaco"',
   'arg com espaco sai entre aspas no comando exato');
ok(api.mcpFilterCatalog('ghidra').some(e => e.id === 'ghidra') &&
   api.mcpFilterCatalog('').length === api.MCP_CATALOG.length &&
   api.mcpFilterCatalog('zzz-inexistente').length === 0,
   'busca do catalogo filtra por nome/comando e vazio mostra tudo');

// ---------- status do PC pareado: normalizar + rotulo ----------
const byId = api.mcpPcStatus({installed:[
 {name:'rea',catalogId:'rea',running:true,disabled:false,error:'',
  tools:[{name:'list_functions'},'decompile']},
 {name:'ghidra',catalogId:'ghidra',running:false,disabled:true,tools:[]},
 {name:'meu-mcp',running:false,disabled:false,error:'sem Java',tools:[]},
 {semNome:true},
]});
ok(byId.rea.running && byId.rea.tools.join(',') === 'list_functions,decompile',
   'status do PC: rea rodando com ferramentas (objeto e string)');
ok(api.mcpStatusLabel(byId.rea).startsWith('Rodando no PC'),
   'rotulo rodando no PC');
ok(api.mcpStatusLabel(byId.ghidra) === 'Desativado no PC',
   'rotulo desativado no PC');
ok(api.mcpStatusLabel(byId['meu-mcp']).startsWith('Erro no PC: sem Java'),
   'rotulo erro no PC com detalhe');
ok(api.mcpStatusLabel(null) === 'Não instalado no PC',
   'sem status = nao instalado no PC');
ok(Object.keys(api.mcpPcStatus(null)).length === 0 &&
   Object.keys(api.mcpPcStatus({})).length === 0,
   'resposta vazia do PC nao quebra');

// ---------- tela: aba, painel, aviso PC, slash, paleta ----------
ok(html.includes('data-tab="mcps"') && html.includes("openHubTab('mcps')"),
   'aba MCPs no hub (Mais)');
ok(html.includes('id="panel-mcps"') && html.includes('id="mcpList"') &&
   html.includes('id="mcpSearch"'), 'painel MCPs com busca e lista');
ok(html.includes('MCP de verdade roda no PC') &&
   html.includes('não instala no celular'),
   'aviso claro: MCP roda no PC, nao instala no celular');
ok(html.includes('celular usa os MCPs instalados lá') ||
   html.includes('usa os MCPs instalados lá'),
   'celular pareado usa os MCPs do PC');
ok(html.includes('Ver status no PC pareado') &&
   html.includes('checkMcpsPC()'), 'botao de status via PC pareado');
ok(html.includes("['/mcps'") && html.includes("c==='/mcps'"),
   'comando /mcps abre a aba');
ok(html.includes("id:'mcps'") && html.includes("id==='mcps'"),
   'paleta de comandos tem MCPs');
ok(html.includes('só pra software seu') &&
   html.includes('nada de crackear'),
   'parte honesta de engenharia reversa na tela');
ok(!/instalar no celular|Instalar aqui|instala aqui/i.test(
     html.slice(html.indexOf('panel-mcps'), html.indexOf('panel-mcps') + 3000)
       .replace('não instala no celular', '')),
   'painel nao promete instalar no celular');

// ---------- checkMcpsPC de verdade, com fetch mock do contrato ----------
const uiStart = html.indexOf('let mcpPcById=null;');
const uiEnd = html.indexOf('/* ---- v0.9.1 integracao');
assert(uiStart >= 0 && uiEnd > uiStart, 'bloco UI dos MCPs nao encontrado');
const els = {
 mcpList:{innerHTML:''}, mcpSearch:{value:''}, mcpPcMsg:{textContent:''}};
const calls = [];
let pcResponse = {ok:true,status:200,json:async () => ({entries:[],installed:[
 {name:'rea',catalogId:'rea',running:true,tools:[{name:'list_functions'}]}]})};
let token = 'token-pareado';
const ctx = {
 console, Set, Map, JSON, Promise,
 $:(id) => els[id] || null,
 remoteAddr:() => '192.168.0.10:3847',
 remoteToken:() => token,
 remoteNetError:(a) => 'sem PC em ' + a,
 fetchTimeout: async (url, opts) => { calls.push({url, opts}); return pcResponse; },
};
vm.createContext(ctx);
vm.runInContext(pure + '\n' + html.slice(uiStart, uiEnd) +
  '\n;globalThis.__t={renderMcps,checkMcpsPC,get byId(){return mcpPcById}};', ctx);
ctx.__t.renderMcps();
ok(els.mcpList.innerHTML.includes('REA') &&
   els.mcpList.innerHTML.includes('npx -y rea-agents@latest mcp') &&
   els.mcpList.innerHTML.includes('Ghidra'),
   'lista renderiza rea/ghidra com comando exato');
ok(!els.mcpList.innerHTML.includes('Status no PC pareado'),
   'sem consultar o PC, nenhum status inventado');
await ctx.__t.checkMcpsPC();
ok(calls[0].url === 'http://192.168.0.10:3847/api/remote/mcp/catalog' &&
   calls[0].opts.headers.Authorization === 'Bearer token-pareado',
   'status GET /api/remote/mcp/catalog com Bearer do pareamento existente');
ok(ctx.__t.byId.rea.running &&
   els.mcpList.innerHTML.includes('Rodando no PC'),
   'status do PC aparece no cartao do rea');
ok(els.mcpPcMsg.textContent.includes('1 MCP(s) instalado(s)'),
   'resumo do status do PC na tela');
pcResponse = {ok:false,status:404,json:async () => ({})};
await ctx.__t.checkMcpsPC();
ok(els.mcpPcMsg.textContent.includes('404') &&
   els.mcpPcMsg.textContent.includes('atualize o FreeCode do PC'),
   'PC antigo (404) vira aviso claro, sem fingir status');
token = '';
await ctx.__t.checkMcpsPC();
ok(els.mcpPcMsg.textContent.includes('Nenhum PC pareado') &&
   els.mcpPcMsg.textContent.includes('MCP de verdade roda no PC'),
   'sem parear: so catalogo + explicacao');

// ---------- monocromatico fora das excecoes ----------
const empresaCss = html.slice(html.indexOf('/* ---- v0.7.2: Empresa leve'),
                              html.indexOf('/* ---- v0.9.0:'));
const treeCss = html.slice(html.indexOf('/* v0.8.3: arvorezinha'),
                           html.indexOf('*{box-sizing'));
const treeJs = html.slice(html.indexOf('arvorezinha PIXELADA em cima da textbox (pedido'),
                          html.indexOf('</script></body>'));
const pure72 = html.slice(html.indexOf('/*PURE72-START*/'), html.indexOf('/*PURE72-END*/'));
const roles = html.slice(html.indexOf('const EMP_ROLES='), html.indexOf('const EMP_TEAMS='));
let fora = html;
for (const bloco of [empresaCss, treeCss, treeJs, pure72, roles])
  if (bloco) fora = fora.replace(bloco, '');
const hexes = [...fora.matchAll(/#([0-9a-fA-F]{3,8})\b/g)].map(m => m[0]);
ok(hexes.length > 100, hexes.length + ' cores hex pra varrer fora das excecoes');
const hue = hexes.filter(h => {
  const x = h.slice(1); let r, g, b;
  if (x.length === 3 || x.length === 4) [r,g,b] = [x[0],x[1],x[2]].map(c => parseInt(c+c,16));
  else if (x.length === 6 || x.length === 8) [r,g,b] = [0,2,4].map(i => parseInt(x.slice(i,i+2),16));
  else return true;
  return !(r === g && g === b);
});
ok(hue.length === 0, 'todos os hex fora de Empresa/arvore sao cinza' +
   (hue.length ? ' — com matiz: ' + [...new Set(hue)].join(' ') : ''));
const css91 = html.slice(html.indexOf('/* ---- v0.9.1:'), html.indexOf('</style>'));
ok(css91.length > 200 && !/#[0-9a-fA-F]*[1-9a-fA-F]/.test(
     css91.replace(/#([0-9a-fA-F]{6})/g, (m,x) =>
       x.slice(0,2) === x.slice(2,4) && x.slice(2,4) === x.slice(4,6) ? '' : m)),
   'CSS novo da v0.9.1 so cinza');
ok(!/[\u{1F300}-\u{1FAFF}]/u.test(html.slice(html.indexOf('panel-mcps'),
     html.indexOf('panel-mcps') + 3000)),
   'sem emoji na tela de MCPs (texto/icone)');

console.log(`\nv0.9.1: ${n} testes passaram`);
