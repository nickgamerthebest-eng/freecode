// Testes da v0.9.12-beta (Agentes conectados na Fábrica leve):
// acompanha a v1.6.1-beta do PC; status dos agentes externos vem do
// campo `agentes` (nome/instalado/conectado/versao) do
// GET /api/remote/fabrica/status. Agentes rodam no PC; o celular só
// acompanha. PC antigo sem o campo = aviso honesto, sem inventar.
// Uso: node test-v912.mjs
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

ok(html.includes("const APP_VERSION='0.9.12-beta';"), 'APP_VERSION 0.9.12-beta');
ok(manifest.includes('android:versionCode="31"') &&
   manifest.includes('android:versionName="0.9.12-beta"'), 'manifest 0.9.12-beta code 31');
ok(build.includes('--version-code 31 --version-name "0.9.12-beta"'), 'build.sh 0.9.12-beta code 31');
ok(readme.includes('`0.9.12-beta` (versionCode 31)'), 'README 0.9.12-beta code 31');
ok(html.includes('FreeCode 0.9.12-beta para Android. Acompanha a v1.6.1-beta do PC'),
   'texto de versão acompanha v1.6.1-beta');
ok(!html.includes('<span class="ver">0.9.11-beta</span>') &&
   !html.includes("['Versão','0.9.11-beta (Android)']"),
   'nenhuma versão exibida ficou na 0.9.11');

const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe dos scripts embutidos válida');

// Seção Agentes conectados dentro da aba Fábrica existente
ok(html.includes('id="panel-fabrica"') && html.includes('id="fabricaAgentes"') &&
   html.includes('id="fabricaAgentesPrompts"'), 'seção Agentes na aba Fábrica');
ok(html.includes('Agentes conectados (no PC)') &&
   html.includes('Claude Code, Codex, OpenCode, Gemini CLI, Aider, Muse Code'),
   'agentes externos listados na tela');
ok(html.includes('os <b>agentes rodam no PC pareado</b>') &&
   html.includes('celular só acompanha'), 'limite declarado: agentes rodam no PC');
// Status reaproveita o fetch da fila e lê o campo agentes
ok(html.includes('/api/remote/fabrica/status') &&
   html.includes('fabricaAgentesPcView=fabricaAgentesView(data)'),
   'status dos agentes vem do /api/remote/fabrica/status');
ok(html.includes('atualize o FreeCode do PC pra v1.6.1-beta pra ver quem está instalado/conectado'),
   'fallback honesto pra PC antigo sem campo agentes');
ok(html.includes("store.get('v912seen'") &&
   html.includes('Novidade da 0.9.12-beta'), 'aviso de novidade v912');

const pure = html.match(/\/\*PURE912-START\*\/([\s\S]*?)\/\*PURE912-END\*\//)[1];
const ctx = {};
vm.createContext(ctx);
vm.runInContext(pure + '\nthis.P=FABRICA_AGENTES_PROMPTS;this.v=fabricaAgentesView;', ctx);
ok(ctx.P.length === 2 && ctx.P.every(p => p.title && p.text.includes('Fábrica')),
   'prompts de agentes prontos');
const v = ctx.v({ agentes: [
  { nome: 'Claude Code', instalado: true, conectado: true, versao: '2.0.1' },
  { nome: 'Codex', instalado: true, conectado: false, versao: '0.9' },
  { nome: 'Aider', instalado: false, conectado: false, versao: '' }] });
ok(v.disponivel && v.total === 3 && v.instalados === 2 && v.conectados === 1,
   'status de agentes normalizado (contagens)');
ok(v.agentes[0].nome === 'Claude Code' && v.agentes[0].versao === '2.0.1' &&
   v.agentes[2].instalado === false, 'nome/versao/instalado preservados');
ok(ctx.v({ jobs: [] }).disponivel === false && ctx.v(null).disponivel === false &&
   ctx.v({ agentes: 'nada' }).disponivel === false,
   'PC antigo sem campo agentes não inventa status');
ok(ctx.v({ agentes: [] }).disponivel === true && ctx.v({ agentes: [] }).total === 0,
   'lista vazia de agentes é status válido');
ok(ctx.v({ agentes: [{}] }).agentes[0].nome === 'Agente',
   'agente sem nome não quebra');

console.log('\n' + n + ' verificações v0.9.12 OK');
