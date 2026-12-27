// Testes da v0.9.6-beta (Jogo e Video leves no celular, acompanha a
// v1.3.0-beta do PC — Modo Jogo + Modo Video): aba Jogo com status do
// Roblox Studio/Blender no PC pareado (GET /api/remote/game/status,
// Bearer do pareamento, 404/401 = aviso claro) e prompts prontos que
// preenchem o chat; aba Video com os 4 tipos (Short 9:16, Tutorial
// 16:9, Historinha, Editar existente), prompts de roteiro e o limite
// honesto (celular nao renderiza, ffmpeg no PC); versao 0.9.6-beta/
// code 25 e monocromatico fora das excecoes (Empresa/arvore).
// Uso: node test-v96.mjs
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

// ---------- versao 0.9.6-beta / versionCode 25 ----------
ok(html.includes("const APP_VERSION='0.9.8-beta';"), 'APP_VERSION 0.9.8-beta');
ok((html.match(/<span class="ver">0\.9\.8-beta<\/span>/g) || []).length === 3 &&
   !html.includes('<span class="ver">0.9.7-beta</span>'),
   '3 selos de versao na 0.9.8-beta, nenhum selo velho');
ok(manifest.includes('android:versionCode="27"') &&
   manifest.includes('android:versionName="0.9.8-beta"'),
   'AndroidManifest 0.9.8-beta (versionCode 27)');
ok(build.includes('--version-code 27 --version-name "0.9.8-beta"'),
   'build.sh 0.9.8-beta (versionCode 27)');
ok(readme.includes('`0.9.8-beta` (versionCode 27)'), 'README na 0.9.8-beta (code 27)');
ok(readme.includes('Jogo e Vídeo leves (v0.9.6)') &&
   readme.includes('v1.3.0-beta do PC') &&
   readme.includes('GET /api/remote/game/status') &&
   readme.includes('o celular não renderiza vídeo'),
   'README explica Jogo/Video leves + limite honesto');
ok(html.includes('FreeCode 0.9.8-beta para Android. Acompanha a v1.3.2-beta do PC'),
   'texto de versao no www acompanha a v1.3.2-beta do PC');

// ---------- sintaxe dos scripts embutidos ----------
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
ok(scripts.length >= 2, scripts.length + ' blocos <script> pra conferir sintaxe');
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe de todos os scripts embutidos valida');

// ---------- tela: abas, paineis, textos honestos ----------
ok(html.includes('data-tab="jogo"') && html.includes("openHubTab('jogo')") &&
   html.includes('data-tab="video"') && html.includes("openHubTab('video')"),
   'abas Jogo e Vídeo no hub (Mais)');
ok(html.includes('id="panel-jogo"') && html.includes('id="gameStatus"') &&
   html.includes('id="gamePrompts"') && html.includes('id="gamePcMsg"'),
   'painel Jogo com status, mensagem e prompts');
ok(html.includes('id="panel-video"') && html.includes('id="videoTypes"') &&
   html.includes('id="videoPrompts"'),
   'painel Vídeo com tipos e prompts');
ok(html.includes('Roblox Studio e Blender <b>conectam no PC pareado</b>') &&
   html.includes('o celular não roda o Studio, o Blender nem MCP'),
   'Jogo honesto: Studio/Blender conectam no PC, nao no celular');
ok(html.includes('gerar/renderizar vídeo <b>roda no PC pareado</b> (ffmpeg lá)') &&
   html.includes('o <b>celular não renderiza vídeo</b>'),
   'Vídeo honesto: renderiza no PC com ffmpeg, celular nao renderiza');
ok(html.includes('checkGamePC()') && html.includes('Ver status no PC pareado'),
   'botao de status do Modo Jogo via PC pareado');
ok(html.includes("['/jogo'") && html.includes("c==='/jogo'") &&
   html.includes("['/video'") && html.includes("c==='/video'"),
   'comandos /jogo e /video abrem as abas');
ok(html.includes("id:'jogo'") && html.includes("id==='jogo'") &&
   html.includes("id:'video'") && html.includes("id==='video'"),
   'paleta de comandos tem Jogo e Vídeo');
ok(html.includes("jogo:'Jogo (Roblox Studio + Blender)'") &&
   html.includes("video:'Vídeo (gera no PC)'"),
   'titulos das abas no hub');

// ---------- funcoes puras v0.9.6 (extraidas do index.html) ----------
const pureStart = html.indexOf('/*PURE96-START*/');
const pureEnd = html.indexOf('/*PURE96-END*/');
assert(pureStart >= 0 && pureEnd > pureStart, 'bloco PURE96 nao encontrado');
const pure = html.slice(pureStart, pureEnd);
const api = new Function(pure + `
return {GAME_PROMPTS,VIDEO_TYPES,VIDEO_PROMPTS,gameTargetView,gameStatusView};`)();

ok(api.GAME_PROMPTS.length === 4 &&
   api.GAME_PROMPTS.map(p => p.title).join('|') ===
   'Bloco de pontos|Moedas pra pegar|Obby com checkpoint|Espada low poly',
   '4 prompts de jogo: bloco de pontos, moedas, obby, espada low poly');
ok(api.GAME_PROMPTS.slice(0, 3).every(p => p.where === 'Roblox Studio' &&
     p.text.includes('Roblox Studio conectado no PC')) &&
   api.GAME_PROMPTS[3].where === 'Blender' &&
   api.GAME_PROMPTS[3].text.includes('Blender conectado no PC'),
   'prompts de jogo miram Studio (3) e Blender (espada)');
ok(api.GAME_PROMPTS.every(p => p.text.includes('não estiver conectado')),
   'prompt de jogo tem plano B sem PC conectado (script/roteiro)');
ok(api.VIDEO_TYPES.length === 4 &&
   api.VIDEO_TYPES.map(t => t.name).join('|') ===
   'Short 9:16|Tutorial 16:9|Historinha|Editar existente',
   '4 tipos de video: Short 9:16, Tutorial 16:9, Historinha, Editar');
ok(api.VIDEO_PROMPTS.length === 4 &&
   api.VIDEO_PROMPTS.every(p => p.text.includes('PC pareado') &&
     p.text.includes('ffmpeg')),
   '4 prompts de video pedem roteiro e apontam a geracao pro PC (ffmpeg)');

// ---------- status do PC: normalizacao do payload da v1.3 ----------
let view = api.gameStatusView({
  roblox: { id: 'roblox-studio', name: 'Roblox Studio', configured: true,
            enabled: true, connected: true, installed: true, open: true,
            tools: ['a', 'b', 'c'], problems: [] },
  blender: { id: 'blender', name: 'Blender', configured: false,
             enabled: false, connected: false, installed: true, open: false,
             tools: [], problems: [{ title: 'O Blender está fechado',
             fix: 'Abra o Blender e deixe ele aberto.' }] },
});
ok(view.length === 2 && view[0].name === 'Roblox Studio' &&
   view[0].connected === true && view[0].label === 'Conectado' &&
   view[0].detail.includes('3 ferramenta(s)'),
   'Roblox conectado: rotulo + ferramentas no detalhe');
ok(view[1].name === 'Blender' && view[1].connected === false &&
   view[1].label === 'Não conectado' &&
   view[1].detail.includes('Fechado no PC') &&
   view[1].detail.includes('Abra o Blender'),
   'Blender nao conectado: motivo + conserto vindos do PC');
view = api.gameStatusView(null);
ok(view.every(c => !c.connected && c.label === 'Não conectado' &&
     c.detail.includes('não mandou o status')),
   'payload vazio nao finge conectado');
view = api.gameStatusView({ roblox: { connected: false, configured: true,
  installed: false, open: false, problems: [] } });
ok(view[0].detail.includes('Não achei instalado no PC') &&
   view[0].detail.includes('conexão ainda não fechou') &&
   view[1].label === 'Não conectado',
   'nao instalado/configurado explicado; Blender ausente nao conectado');

// ---------- UI de verdade com DOM/fetch mock ----------
const uiStart = html.indexOf('let gamePcView=null;');
const uiEnd = html.indexOf('/* ---- v0.9.6 integracao');
assert(uiStart >= 0 && uiEnd > uiStart, 'bloco UI v0.9.6 nao encontrado');
const els = {
  gameStatus: { innerHTML: '' }, gamePrompts: { innerHTML: '' },
  gamePcMsg: { textContent: '' }, videoTypes: { innerHTML: '' },
  videoPrompts: { innerHTML: '' },
  prompt: { value: '', focused: false, focus() { this.focused = true; },
            dispatchEvent() { return true; } },
};
let token = '';
let fetchReply = null;
const fetchCalls = [];
const closed = [];
let grew = 0;
const ctx = {
  console, Event: class { constructor(type) { this.type = type; } },
  $: (id) => els[id] || null,
  remoteToken: () => token,
  remoteAddr: () => '192.168.0.10:8765',
  remoteNetError: (addr) => 'Nao achei o PC em ' + addr + '.',
  fetchTimeout: async (url, opts) => {
    fetchCalls.push({ url, opts });
    if (fetchReply instanceof Error) throw fetchReply;
    return fetchReply;
  },
  closeSheet: (id) => closed.push(id),
  autoGrow: () => { grew++; },
};
vm.createContext(ctx);
vm.runInContext(pure + '\n' + html.slice(uiStart, uiEnd) +
  '\n;globalThis.__t={renderGame,renderVideo,checkGamePC,fillChatPrompt};', ctx);

// sem parear: nao busca, avisa claro, prompts aparecem
await ctx.__t.checkGamePC();
ok(fetchCalls.length === 0 &&
   els.gamePcMsg.textContent.includes('Nenhum PC pareado') &&
   els.gameStatus.innerHTML.includes('Sem status ainda') &&
   els.gameStatus.innerHTML.includes('Roblox Studio') &&
   els.gameStatus.innerHTML.includes('Blender'),
   'sem PC pareado: nao busca status e avisa claro');
ok(els.gamePrompts.innerHTML.includes('Bloco de pontos') &&
   els.gamePrompts.innerHTML.includes('Espada low poly') &&
   els.gamePrompts.innerHTML.includes("fillChatPrompt('game',3)"),
   'prompts de jogo renderizam com toque pra preencher o chat');

// pareado: GET /api/remote/game/status com Bearer, status dos dois
token = 'token-do-pareamento';
fetchReply = { ok: true, status: 200, json: async () => ({
  roblox: { name: 'Roblox Studio', configured: true, connected: true,
            installed: true, open: true, tools: ['x'], problems: [] },
  blender: { name: 'Blender', configured: false, connected: false,
             installed: true, open: true, tools: [], problems: [] },
}) };
await ctx.__t.checkGamePC();
ok(fetchCalls.length === 1 &&
   fetchCalls[0].url === 'http://192.168.0.10:8765/api/remote/game/status' &&
   fetchCalls[0].opts.headers.Authorization === 'Bearer token-do-pareamento',
   'status busca GET /api/remote/game/status com Bearer do pareamento');
ok(els.gameStatus.innerHTML.includes('Conectado') &&
   els.gameStatus.innerHTML.includes('Não conectado') &&
   els.gamePcMsg.textContent.includes('conectado — Roblox Studio') &&
   !els.gameStatus.innerHTML.includes('token-do-pareamento'),
   'status conectado/nao dos dois na tela, sem vazar o token');

// PC antigo (404) e token recusado (401): aviso claro, sem fingir
fetchReply = { ok: false, status: 404, json: async () => ({}) };
await ctx.__t.checkGamePC();
ok(els.gamePcMsg.textContent.includes('404') &&
   els.gamePcMsg.textContent.includes('v1.3.0-beta'),
   'PC antigo sem Modo Jogo (404) vira aviso de atualizar pra v1.3');
fetchReply = { ok: false, status: 401, json: async () => ({}) };
await ctx.__t.checkGamePC();
ok(els.gamePcMsg.textContent.includes('token recusado'),
   'token recusado (401) vira aviso de parear de novo');
fetchReply = new Error('rede caiu');
await ctx.__t.checkGamePC();
ok(els.gamePcMsg.textContent.includes('Não consegui falar com o PC pareado'),
   'falha de rede vira aviso claro com o endereco');

// video: 4 tipos + prompts, limite em cada cartao
ctx.__t.renderVideo();
ok(['Short 9:16', 'Tutorial 16:9', 'Historinha', 'Editar existente']
     .every(t => els.videoTypes.innerHTML.includes(t)) &&
   (els.videoTypes.innerHTML.match(/celular não renderiza/g) || []).length === 4,
   'aba Vídeo lista os 4 tipos, limite de renderizacao em cada um');
ok(els.videoPrompts.innerHTML.includes('Roteiro de Short 9:16') &&
   els.videoPrompts.innerHTML.includes("fillChatPrompt('video',0)"),
   'prompts de video renderizam com toque pra preencher o chat');

// prompt pronto preenche o chat (fecha o hub, foca, nao envia sozinho)
ctx.__t.fillChatPrompt('game', 3);
ok(els.prompt.value.includes('espada low poly') && els.prompt.focused &&
   closed.includes('hub') && grew >= 1,
   'prompt Espada low poly preenche o chat e foca (sem enviar sozinho)');
ctx.__t.fillChatPrompt('video', 2);
ok(els.prompt.value.includes('historinha') &&
   els.prompt.value.includes('ffmpeg'),
   'prompt Historinha preenche o chat pedindo roteiro + PC/ffmpeg');
const before = els.prompt.value;
ctx.__t.fillChatPrompt('game', 99);
ok(els.prompt.value === before, 'indice invalido nao mexe no chat');

// ---------- monocromatico fora das excecoes + overflow ----------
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
const hue = hexes.filter(hx => {
  const x = hx.slice(1); let r, g, b;
  if (x.length === 3 || x.length === 4) [r, g, b] = [x[0], x[1], x[2]].map(c => parseInt(c + c, 16));
  else if (x.length === 6 || x.length === 8) [r, g, b] = [0, 2, 4].map(i => parseInt(x.slice(i, i + 2), 16));
  else return true;
  return !(r === g && g === b);
});
ok(hue.length === 0, 'todos os hex fora de Empresa/arvore sao cinza' +
   (hue.length ? ' — com matiz: ' + [...new Set(hue)].join(' ') : ''));
const css96 = html.slice(html.indexOf('/* ---- v0.9.6:'), html.indexOf('</style>'));
ok(css96.length > 200 && css96.includes('minmax(0,1fr)') &&
   css96.includes('overflow-wrap:anywhere'),
   'CSS de Jogo/Vídeo com grade anti-overflow (minmax(0,1fr))');
const panels = html.slice(html.indexOf('id="panel-jogo"'),
                          html.indexOf('id="panel-jogo"') + 6000);
ok(!/[\u{1F300}-\u{1FAFF}]/u.test(panels),
   'sem emoji nas telas de Jogo/Vídeo (texto/icone)');

// ---------- v0.9.7 animacoes leves ----------
ok(html.includes('fc97ViewIn') && html.includes('fc97CardIn') &&
   html.includes('fc97SendPulse') && html.includes('fc97LogoBreathe'),
   'CSS de animacoes leves presente (tela/cartao/enviar/logo)');
ok(html.includes('fcV097') && html.includes("version:'0.9.7'") &&
   html.includes('fc97-ready') && html.includes('fc97-card-in'),
   'motor fcV097 com stagger e enviar pulsando');
ok(html.includes('prefers-reduced-motion:reduce') &&
   /fc97-view-in[\s\S]{0,200}animation:none/.test(html),
   'reduzir animacoes do sistema desliga a camada nova');
ok(readme.includes('Mais animações leves (v0.9.7)') &&
   readme.includes('v1.3.1-beta do PC'),
   'README explica animacoes leves v0.9.7');
ok(html.includes('M6 12h4') && html.includes('M20.2 6 3 11'), 'gamepad novo + claquete nas abas Jogo/Video');
console.log(`\nv0.9.8: ${n} testes passaram`);
