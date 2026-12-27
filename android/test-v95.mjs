// Testes da v0.9.5-beta (logo F de volta + Infinity leve no celular):
// Infinity (automatico) no seletor somando chaves proprias conectadas +
// 25 Free-Models sem chave, rotacao mock 429 -> proxima fonte, cooldown
// local por provedor com volta automatica, Cloudflare com Account ID +
// token (password, nunca reexibido), medidor de fontes, versao
// 0.9.5-beta/code 24 e monocromatico fora das excecoes (Empresa/arvore).
// Uso: node test-v92.mjs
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

// ---------- versao 0.9.5-beta / versionCode 24 ----------
ok(html.includes("const APP_VERSION='0.9.5-beta';"), 'APP_VERSION 0.9.5-beta');
ok((html.match(/<span class="ver">0\.9\.5-beta<\/span>/g) || []).length === 3,
   '3 selos de versao na 0.9.5-beta');
ok(manifest.includes('android:versionCode="24"') &&
   manifest.includes('android:versionName="0.9.5-beta"'),
   'AndroidManifest 0.9.5-beta (versionCode 24)');
ok(build.includes('--version-code 24 --version-name "0.9.5-beta"'),
   'build.sh 0.9.5-beta (versionCode 24)');
ok(readme.includes('`0.9.5-beta` (versionCode 24)'), 'README na 0.9.5-beta (code 24)');
ok(readme.includes('Logo de volta (v0.9.3)') && readme.includes('Infinity leve (v0.9.2)'), 'README explica logo de volta + Infinity leve');

// ---------- sintaxe dos scripts embutidos ----------
const scripts = [...html.matchAll(/<script>([\s\S]*?)<\/script>/g)].map(m => m[1]);
ok(scripts.length >= 2, scripts.length + ' blocos <script> pra conferir sintaxe');
scripts.forEach((code, i) => new vm.Script(code, { filename: 'script-' + i + '.js' }));
ok(true, 'sintaxe de todos os scripts embutidos valida');

// ---------- catalogo real embutido (PROVIDERS/MODELS) ----------
const parseConst = (name) => JSON.parse(
  html.match(new RegExp('const ' + name + '=(\\[.*?\\]);\\n', 's'))[1]);
const PROVIDERS = parseConst('PROVIDERS');
const MODELS = parseConst('MODELS');
const ready = MODELS.filter(m => m.ready);
ok(ready.length === 25, '25 Free-Models sem chave (eram 20)');
for (const id of ['upstage/solar-mini-4-5-free',
                  'nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free',
                  'openrouter/free', 'reflection/beam-contributor',
                  'stealth/glyph-cluster']) {
  const m = ready.find(x => x.id === id && x.prov === 'kilo');
  ok(!!m && m.name.includes('(Kilo)') && m.provName === 'Kilo Gateway',
     'novo sem chave via Kilo, nome+provedor visiveis: ' + id);
}
ok(new Set(MODELS.map(m => m.key)).size === MODELS.length,
   'chaves de modelo sem repeticao');
ok(ready.every(m => m.name && m.provName && !m.needKey),
   'todo sem-chave tem nome/provedor e nao pede chave');

// ---------- funcoes puras v0.9.2 (extraidas do index.html) ----------
const pureStart = html.indexOf('/*PURE92-START*/');
const pureEnd = html.indexOf('/*PURE92-END*/');
assert(pureStart >= 0 && pureEnd > pureStart, 'bloco PURE92 nao encontrado');
const pure = html.slice(pureStart, pureEnd);
const api = new Function(pure + `
return {INFINITY_KEY,INFINITY_MODEL,CF_MODELS,cfEndpoint,cfAccountFromEndpoint,
 provEndpoint,infIsLimitError,infCooldownUntil,infPickModel,infSources,
 infMeter,infRotate,infStatusLabel};`)();

ok(api.INFINITY_KEY === 'infinity/auto' &&
   api.INFINITY_MODEL.name === 'Infinity (automático)',
   'pseudo-modelo Infinity (automático)');
ok(html.includes("S.model!=='infinity/auto'"),
   'selecao Infinity persiste (nao reseta no boot)');
ok(html.includes('Infinity (automático)') &&
   html.includes("setModel(\\''+INFINITY_KEY+'\\')") &&
   html.includes('Infinity leve</h3>'),
   'Infinity no seletor de modelos, no topo');
ok(html.includes('soma de limites, não é infinito literal') ||
   html.includes('Soma de limites, não é infinito literal'),
   'texto honesto: soma de limites, nao infinito literal');

// ---------- fontes: ordem, medidor, cooldown ----------
const now = Date.UTC(2026, 11, 27, 12, 0, 0);
const keys = {
  groq: { key: 'chave-groq', connected: true },
  cloudflare: { accountId: 'conta123456', key: 'token-cf', connected: true },
  openrouter: { connected: true }, // sem chave de verdade: nao entra
};
let sources = api.infSources(MODELS, PROVIDERS, keys, {}, now, false);
const usable = sources.filter(s => s.kind);
ok(usable.slice(0, 2).every(s => s.kind === 'chave') &&
   usable.slice(0, 2).map(s => s.prov).join(',') === 'groq,cloudflare',
   'chaves conectadas primeiro: ' + usable.map(s => s.prov).join(','));
ok(usable.slice(2).map(s => s.prov).join(',') === 'pollinations,kilo,ovh',
   'depois os sem chave (pollinations, kilo, ovh)');
ok(!usable.some(s => s.prov === 'openrouter' || s.prov === 'custom'),
   'sem chave de verdade nao vira fonte');
ok(usable.find(s => s.prov === 'kilo').modelKey === 'kilo/kilo-auto/free',
   'representante do Kilo e o kilo-auto/free');
ok(usable.find(s => s.prov === 'cloudflare').modelKey ===
   'cloudflare/@cf/openai/gpt-oss-20b',
   'representante da Cloudflare e o gpt-oss-20b');
let meter = api.infMeter(sources, MODELS);
ok(meter.ativas === 5 && meter.fontes === 5 && meter.chaves === 2 &&
   meter.semChaveModelos === 25 && meter.emCooldown === 0,
   'medidor: 5/5 fontes, 25 sem chave, 2 chaves conectadas');

sources = api.infSources(MODELS, PROVIDERS, keys,
  { groq: now + 10 * 60000, kilo: now - 1000 }, now, false);
meter = api.infMeter(sources, MODELS);
ok(sources.find(s => s.prov === 'groq').status === 'cooldown' &&
   meter.ativas === 4 && meter.emCooldown === 1,
   'cooldown futuro tira a fonte das ativas');
ok(sources.find(s => s.prov === 'kilo').status === 'ativa',
   'cooldown vencido volta sozinho (automatico)');
ok(api.infStatusLabel(sources.find(s => s.prov === 'groq'), now)
     .includes('volta em ~10 min'),
   'rotulo de cooldown com tempo de volta');
ok(api.infStatusLabel(sources.find(s => s.prov === 'nvidia'), now) ===
   'Sem chave conectada', 'provedor sem chave rotulado honesto');

const visionSources = api.infSources(MODELS, PROVIDERS, keys, {}, now, true);
ok(visionSources.find(s => s.prov === 'kilo').modelName.includes('Particle') &&
   visionSources.find(s => s.prov === 'pollinations').status === 'sem-visao',
   'com imagem: Kilo usa modelo com visao, Pollinations sai da rotacao');

// ---------- cooldown: Retry-After, cota diaria, padrao ----------
ok(api.infIsLimitError(429, '') && api.infIsLimitError(402, '') &&
   api.infIsLimitError(400, 'rate limit exceeded') &&
   !api.infIsLimitError(401, 'invalid key'),
   '429/402/texto de limite detectados; 401 nao e limite');
ok(api.infCooldownUntil(429, 90, now, '') === now + 90000,
   'cooldown respeita Retry-After');
ok(api.infCooldownUntil(429, 0, now, 'Neurons quota exceeded') ===
   Date.UTC(2026, 11, 28),
   'cota diaria (Neurons) volta no reset 00:00 UTC');
ok(api.infCooldownUntil(429, 0, now, '') === now + 120000,
   'cooldown padrao de 2 min sem Retry-After');

// ---------- rotacao mock: 429 -> proxima fonte ----------
const cooled = [];
const tried = [];
const result = await api.infRotate(
  api.infSources(MODELS, PROVIDERS, keys, {}, now, false),
  async (s) => {
    tried.push(s.prov);
    if (s.prov === 'groq') {
      const e = new Error('Limite atingido'); e.status = 429; e.limit = true;
      throw e;
    }
    return 'resposta de ' + s.prov;
  },
  (s) => cooled.push(s.prov));
ok(tried.join(',') === 'groq,cloudflare' && result.source.prov === 'cloudflare' &&
   result.switched === true && result.text === 'resposta de cloudflare',
   'mock 429 na 1a fonte troca pra proxima e responde');
ok(cooled.join(',') === 'groq', 'fonte que bateu no limite entra em cooldown');
let allFail = null;
try {
  await api.infRotate(
    api.infSources(MODELS, PROVIDERS, {}, { pollinations: now + 60000 }, now, false),
    async (s) => { const e = new Error('429'); e.status = 429; e.limit = true; throw e; },
    () => {});
} catch (e) { allFail = e; }
ok(allFail && allFail.attempts.map(a => a.prov).join(',') === 'kilo,ovh',
   'todas no limite: erro com tentativas, fonte em cooldown nem e tentada');
ok(html.includes('Infinity: respondeu ') &&
   html.includes('depois de trocar de fonte por limite'),
   'aviso discreto de quem respondeu no fim da resposta');
ok(html.includes('infRotate(sources') && html.includes('callModelOnce(m,sys,hist,userContent,eff)'),
   'chat Infinity reaproveita o cliente existente (callModelOnce)');

// ---------- Cloudflare: endpoint, modelos, campos, sem vazar token ----------
ok(api.cfEndpoint('conta123456') ===
   'https://api.cloudflare.com/client/v4/accounts/conta123456/ai/v1',
   'endpoint Cloudflare com Account ID');
ok(api.cfAccountFromEndpoint(api.cfEndpoint('conta123456')) === 'conta123456',
   'Account ID recuperado do endpoint salvo');
ok(api.provEndpoint({ id: 'cloudflare', url: 'x/{account_id}' },
     { accountId: 'conta123456' }) === api.cfEndpoint('conta123456'),
   'provEndpoint monta a URL da Cloudflare pelo Account ID');
for (const id of ['@cf/openai/gpt-oss-20b',
                  '@cf/qwen/qwen2.5-coder-32b-instruct',
                  '@cf/meta/llama-3.3-70b-instruct-fp8-fast']) {
  ok(api.CF_MODELS.includes(id) &&
     MODELS.some(m => m.prov === 'cloudflare' && m.id === id),
     'modelo Cloudflare no catalogo: ' + id);
}
ok(html.includes('id="cfAccountId"') &&
   /<input type="password" id="cfToken"/.test(html),
   'campos Account ID + token (password) na tela');
ok(html.includes("$('cfToken').value='';") &&
   html.includes('token já salvo (nunca reexibido)'),
   'token nunca reexibido: campo sempre limpo ao abrir');
ok(!html.includes("$('cfToken').value=k.key") &&
   !html.includes("$('cfgKey').value=k.key"),
   'nenhum caminho joga chave/token salvo de volta no formulario');
ok(html.includes('10.000 Neurons') && html.includes('reset 00:00 UTC') &&
   html.includes('não é ilimitado'),
   'limite honesto da Cloudflare na tela');
ok(html.includes('AI → Workers AI') && html.includes('dash.cloudflare.com'),
   'passos curtos PT pra pegar Account ID + token');
ok(html.includes("openCloudflareSettings()") &&
   html.includes("sel.value='cloudflare'"),
   'atalho do Infinity abre API Keys ja na Cloudflare');

// callModelOnce de verdade com fetch mock: URL CF + Bearer + 429 vira limite
const onceStart = html.indexOf('async function callModelOnce(');
const onceEnd = html.indexOf('/* ---- Imagem da galeria ---- */');
assert(onceStart >= 0 && onceEnd > onceStart, 'callModelOnce nao encontrado');
const calls = [];
let fetchReply = { ok: true, status: 200, headers: { get: () => null },
  json: async () => ({ choices: [{ message: { content: 'oi da CF' } }] }),
  text: async () => '' };
const ctx = {
  console, PROVIDERS, MODELS,
  provKeys: () => ({ cloudflare: { accountId: 'conta123456', key: 'SEGREDO-CF', connected: true } }),
  fetch: async (url, opts) => { calls.push({ url, opts }); return fetchReply; },
};
vm.createContext(ctx);
vm.runInContext(pure + '\n' + html.slice(onceStart, onceEnd) +
  '\n;globalThis.__once=callModelOnce;', ctx);
const cfModel = MODELS.find(m => m.key === 'cloudflare/@cf/openai/gpt-oss-20b');
const eff = { t: 1500, r: 'medium' };
const out = await ctx.__once(cfModel, 'sys', [], 'oi', eff);
ok(out === 'oi da CF' &&
   calls[0].url === 'https://api.cloudflare.com/client/v4/accounts/conta123456/ai/v1/chat/completions' &&
   calls[0].opts.headers.Authorization === 'Bearer SEGREDO-CF' &&
   JSON.parse(calls[0].opts.body).model === '@cf/openai/gpt-oss-20b',
   'chamada Cloudflare: endpoint com Account ID, Bearer, modelo certo');
fetchReply = { ok: false, status: 429,
  headers: { get: (h) => h === 'retry-after' ? '45' : null },
  json: async () => ({}), text: async () => 'Neurons quota exceeded' };
let limitErr = null;
try { await ctx.__once(cfModel, 'sys', [], 'oi', eff); } catch (e) { limitErr = e; }
ok(limitErr && limitErr.status === 429 && limitErr.limit === true &&
   limitErr.retryAfter === 45 && !limitErr.message.includes('SEGREDO-CF'),
   '429 vira erro de limite com Retry-After, sem vazar o token');

// ---------- tela: aba, painel, medidor, comando, paleta ----------
ok(html.includes('data-tab="infinity"') && html.includes("openHubTab('infinity')"),
   'aba Infinity no hub (Mais)');
ok(html.includes('id="panel-infinity"') && html.includes('id="infMeter"') &&
   html.includes('id="infProvList"'), 'painel Infinity com medidor e lista');
ok(html.includes('não é infinito literal') &&
   html.includes('suas próprias chaves'),
   'honesto na tela: soma de limites, so chaves proprias');
ok(html.includes('Cerebras ficou de fora') &&
   html.includes('trial com cartão'),
   'Cerebras fora explicado (trial com cartao)');
ok(html.includes("['/infinity'") && html.includes("c==='/infinity'"),
   'comando /infinity abre a aba');
ok(html.includes("id:'infinity'") && html.includes("id==='infinity'"),
   'paleta de comandos tem Infinity');
ok(html.includes('function renderInfinity()') &&
   html.includes('fontes ativas agora') &&
   html.includes('modelos sem chave (Free-Models)') &&
   html.includes('chaves suas conectadas'),
   'medidor simplificado: fontes/modelos sem chave/chaves');

// renderInfinity de verdade com DOM mock
const uiStart = html.indexOf('function infEsc(');
const uiEnd = html.indexOf('function useInfinity()');
assert(uiStart >= 0 && uiEnd > uiStart, 'bloco UI do Infinity nao encontrado');
const els = { infMeter: { innerHTML: '' }, infProvList: { innerHTML: '' } };
const ctx2 = {
  console, MODELS,
  $: (id) => els[id] || null,
  infCurrentSources: (v) => api.infSources(MODELS, PROVIDERS, keys,
    { groq: Date.now() + 5 * 60000 }, Date.now(), v),
};
vm.createContext(ctx2);
vm.runInContext(pure + '\n' + html.slice(uiStart, uiEnd) +
  '\n;globalThis.__render=renderInfinity;', ctx2);
ctx2.__render();
ok(els.infMeter.innerHTML.includes('4/5') &&
   els.infMeter.innerHTML.includes('>25<') &&
   els.infMeter.innerHTML.includes('em cooldown'),
   'medidor renderiza 4/5 fontes, 25 sem chave, cooldown avisado');
ok(els.infProvList.innerHTML.includes('Cloudflare') &&
   els.infProvList.innerHTML.includes('Cooldown') &&
   els.infProvList.innerHTML.includes('Ativa · sem chave') &&
   !els.infProvList.innerHTML.includes('token-cf') &&
   !els.infProvList.innerHTML.includes('chave-groq'),
   'lista de provedores com status/cooldown, sem vazar chave/token');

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
const css92 = html.slice(html.indexOf('/* ---- v0.9.2:'), html.indexOf('</style>'));
ok(css92.length > 200 && css92.includes('minmax(0,1fr)') &&
   css92.includes('overflow-wrap:anywhere'),
   'CSS do Infinity com grade anti-overflow (minmax(0,1fr))');
ok(!/[\u{1F300}-\u{1FAFF}]/u.test(html.slice(html.indexOf('panel-infinity'),
     html.indexOf('panel-infinity') + 3500)),
   'sem emoji na tela do Infinity (texto/icone)');

console.log(`\nv0.9.5: ${n} testes passaram`);
