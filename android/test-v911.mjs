// Testes da v0.9.11-beta (abas leves da v1.6 do PC): Pesquisa,
// Seguro, Agente 24h e /Game com status do PC pareado
// (GET /api/remote/v16/status e /api/remote/v16/game/status).
// Uso: node test-v911.mjs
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

ok(html.includes("const APP_VERSION='0.9.11-beta';"), 'APP_VERSION 0.9.11-beta');
ok(manifest.includes('android:versionCode="30"') &&
   manifest.includes('android:versionName="0.9.11-beta"'), 'manifest 0.9.11-beta code 30');
ok(build.includes('--version-code 30 --version-name "0.9.11-beta"'), 'build.sh 0.9.11-beta code 30');
ok(readme.includes('`0.9.11-beta` (versionCode 30)'), 'README 0.9.11-beta code 30');
ok(html.includes('FreeCode 0.9.11-beta para Android. Acompanha a v1.6.0-beta do PC'),
   'texto de versão acompanha v1.6.0-beta');

const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe dos scripts embutidos válida');

for (const tab of ['pesquisa', 'seguro', 'agente24', 'game']) {
  ok(html.includes(`data-tab="${tab}"`) && html.includes(`id="panel-${tab}"`),
     'aba + painel ' + tab);
}
ok(html.includes('/api/remote/v16/status') && html.includes('/api/remote/v16/game/status'),
   'status remoto v1.6 + game ligados');
ok(html.includes("'/pesquisa'") && html.includes("'/seguro'") &&
   html.includes("'/agente24'") && html.includes("'/game'"), 'slash novos');
ok(html.includes('não é máquina virtual') && html.includes('Aprovações nunca são puladas'),
   'limites honestos na tela');

const pure = html.match(/\/\*PURE911-START\*\/([\s\S]*?)\/\*PURE911-END\*\//)[1];
const ctx = {};
vm.createContext(ctx);
vm.runInContext(pure + '\nthis.V=V16_PROMPTS;this.v=v16StatusView;this.g=gameStatusView;', ctx);
ok(Object.keys(ctx.V).length === 4, 'prompts das 4 abas');
const v = ctx.v({ daemonRodando: true, memorias: 3, missoes: [
  { titulo: 'a', status: 'rodando' }, { titulo: 'b', status: 'pronta' }] });
ok(v.daemon && v.rodando === 1 && v.prontas === 1 && v.memorias === 3, 'status v1.6 normalizado');
const g = ctx.g({ jobs: [{ nome: 'obby.rbxlx', formato: 'Roblox', status: 'pronto',
  relatorio: { veredito: 'funciona com avisos' } }] });
ok(g.prontos === 1 && g.jobs[0].veredito.includes('avisos'), 'status game normalizado');
ok(ctx.v(null).total === 0 && ctx.g(null).total === 0, 'status vazio não quebra');

console.log('\n' + n + ' verificações v0.9.11 OK');
