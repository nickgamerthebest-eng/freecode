// Testes da v0.9.10-beta (Show de Agentes leve, acompanha v1.5.0-beta
// do PC): aba Show com status da missão no PC pareado
// (GET /api/remote/show/status, 404/401 = aviso claro), missões
// prontas e limite honesto (show roda no PC). Uso: node test-v910.mjs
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

ok(html.includes("const APP_VERSION='0.9.10-beta';"), 'APP_VERSION 0.9.10-beta');
ok((html.match(/<span class="ver">0\.9\.10-beta<\/span>/g) || []).length === 3 &&
   !html.includes('<span class="ver">0.9.8-beta</span>'), '3 selos 0.9.10-beta, nenhum velho');
ok(manifest.includes('android:versionCode="29"') &&
   manifest.includes('android:versionName="0.9.10-beta"'), 'manifest 0.9.10-beta code 29');
ok(build.includes('--version-code 29 --version-name "0.9.10-beta"'), 'build.sh 0.9.10-beta code 29');
ok(readme.includes('`0.9.10-beta` (versionCode 29)'), 'README 0.9.10-beta code 29');
ok(readme.includes('Show de Agentes leve (v0.9.9)') &&
   readme.includes('GET /api/remote/show/status') &&
   readme.includes('palco 2D'), 'README explica Show leve + palco 2D');
ok(html.includes('FreeCode 0.9.10-beta para Android. Acompanha a v1.5.0-beta do PC'),
   'texto de versão acompanha v1.5.0-beta');

const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
ok(scripts.length >= 2, scripts.length + ' blocos script');
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe dos scripts embutidos válida');

ok(html.includes('data-tab="show"') && html.includes("openHubTab('show')"), 'aba Show no hub');
ok(html.includes('id="panel-show"') && html.includes('id="showStatus"') &&
   html.includes('id="showPrompts"') && html.includes('id="showPcMsg"'), 'painel Show completo');
ok(html.includes('palco 2D') && html.includes('roda no PC pareado'),
   'Show honesto: palco 2D no PC, celular acompanha');
ok(html.includes("'/show'") && html.includes('checkShowPC') &&
   html.includes('/api/remote/show/status'), 'comando /show + status remoto ligados');
ok(html.includes('Equipe') && html.includes('Debate') && html.includes('Corrida'),
   'três modos citados no celular');

// lógica pura PURE99
const pure = html.match(/\/\*PURE99-START\*\/([\s\S]*?)\/\*PURE99-END\*\//)[1];
const ctx = {};
vm.createContext(ctx);
vm.runInContext(pure + '\nthis.SHOW_PROMPTS=SHOW_PROMPTS;this.showMissionView=showMissionView;', ctx);
ok(ctx.SHOW_PROMPTS.length === 3, '3 missões prontas');
const empty = ctx.showMissionView({ roster: { total: 25 }, mission: null });
ok(!empty.has && empty.total === 25, 'sem missão: palco pronto com 25 IAs');
const live = ctx.showMissionView({ roster: { total: 27 }, mission: {
  mode: 'equipe', mission: 'cria um obby', status: 'rodando', phase: 'Equipe trabalhando',
  progress: 55, agents: [{ name: 'Flint 1.1', providerName: 'Kilo Gateway', status: 'trabalhando', bubble: 'fazendo minha parte', role: 'Construtor' }],
  final: '' } });
ok(live.has && live.progress === 55 && live.agents[0].bubble.includes('fazendo'),
   'missão ao vivo normalizada com balão do agente');

ok(html.includes('data-tab="apoiadores"') && html.includes('id="panel-apoiadores"') &&
   html.includes('noxx') && html.includes('loiringg') && html.includes('noxx.webp'),
   'aba Apoiadores com cartao do noxx e avatar embutido');
ok(html.includes('Primeiro apoiador e testador oficial') &&
   html.includes('Ideia do Modo Infinity') && html.includes('discord.gg/EV8SCNb4aD'),
   'selo, contribuicoes e convite Discord no celular');


ok(html.includes('data-tab="fabrica"') && html.includes('id="panel-fabrica"'),
   'aba Fabrica leve no celular');
ok(html.includes('renderizar é no PC') || html.includes('celular não renderiza'),
   'Fabrica honesta: renderizar no PC pareado');
ok(readme.includes('Fábrica de Shorts leve (v0.9.10)') &&
   readme.includes('GET /api/remote/fabrica/status'),
   'README explica Fabrica leve');

console.log(`\nv0.9.10: ${n} testes passaram`);
