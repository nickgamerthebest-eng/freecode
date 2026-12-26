// Testes da v0.9.0-beta (ferramentas da v1.0 no celular):
// Precisa de voce sincronizado com o PC pareado (polling/resolve/notificacao
// local), Modo Spec leve, Backup do aparelho, Publicar leve, Teste visual
// leve, versao 0.9.0-beta/code 19 e monocromatico fora das excecoes
// (Empresa colorida + arvore pixelada).
// Uso: node test-v90.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';
import vm from 'node:vm';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');
const java = read('./app/src/main/java/com/freecode/app/MainActivity.java');
const readme = read('./README.md');

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// ---------- versao 0.9.0-beta / versionCode 19 ----------
ok(html.includes("const APP_VERSION='0.9.0-beta';"), 'APP_VERSION 0.9.0-beta');
ok((html.match(/<span class="ver">0\.9\.0-beta<\/span>/g) || []).length === 3,
   '3 selos de versao na 0.9.0-beta');
ok(manifest.includes('android:versionCode="19"') &&
   manifest.includes('android:versionName="0.9.0-beta"'),
   'AndroidManifest 0.9.0-beta (versionCode 19)');
ok(build.includes('--version-code 19 --version-name "0.9.0-beta"'),
   'build.sh 0.9.0-beta (versionCode 19)');
ok(java.includes('return "0.9.0-beta"'), 'ponte nativa reporta 0.9.0-beta');
ok(readme.includes('`0.9.0-beta` (versionCode 19)'), 'README na 0.9.0-beta (code 19)');

// ---------- funcoes puras v0.9 (extraidas do index.html) ----------
const pureStart = html.indexOf('/*PURE90-START*/');
const pureEnd = html.indexOf('/*PURE90-END*/');
assert(pureStart >= 0 && pureEnd > pureStart, 'bloco PURE90 nao encontrado');
const pure = html.slice(pureStart, pureEnd);
const api = new Function(pure + `
return {remoteItemKind,remoteItemPending,remoteNormalizeInbox,remoteDiffSummary,
 remoteDiffSign,remoteNewPending,specGenerate,specToMarkdown,specPendingSections,
 specSlug,backupBuild,backupValidate,backupSummary,backupStripSecrets,
 publishPlan,visualDiffSummary};`)();

// ---------- Precisa de voce: contrato do PC ----------
const inbox = api.remoteNormalizeInbox({pending:1,version:'1.0.0',items:[
 {id:'a1',kind:'approval',title:'Gravar index.html',detail:'O agente quer gravar',
  diff:[{type:'add',text:'<h1>Oi</h1>'},{type:'del',text:'<h1>Velho</h1>'},{type:'ctx',text:'</body>'}],
  path:'index.html',agentName:'Programador',created:1,status:'pending',result:'',source:'pc'},
 {id:'a2',kind:'resultado',title:'Tarefa pronta',status:'done',result:'feito'},
 {id:'a3',kind:'erro',title:'Falhou',status:'error',detail:'sem rede'},
 {semId:true},
]});
ok(inbox.items.length === 3 && inbox.pending === 1 && inbox.version === '1.0.0',
   'inbox do PC normalizada (sem id cai fora, pending do contrato)');
ok(inbox.items[0].kind === 'aprovacao' && api.remoteItemPending(inbox.items[0]),
   'approval pendente vira aprovacao pendente');
ok(!api.remoteItemPending(inbox.items[1]) && !api.remoteItemPending(inbox.items[2]),
   'resultado/erro nao contam como pendencia de aprovacao');
const sum = api.remoteDiffSummary(inbox.items[0].diff);
ok(sum.added === 1 && sum.removed === 1 && sum.total === 3,
   'diff resumido +1/-1 de 3 linhas');
ok(api.remoteDiffSign('add') === '+' && api.remoteDiffSign('-') === '-' &&
   api.remoteDiffSign('ctx') === ' ', 'sinais do diff (add/del/ctx)');
ok(api.remoteNewPending(['a1'], inbox.items).length === 0 &&
   api.remoteNewPending([], inbox.items).length === 1,
   'so pendencia nova (nao vista) notifica');

// polling/resolve de verdade, com fetch mock do contrato
const uiStart = html.indexOf('let remoteInboxItems=[]');
const uiEnd = html.indexOf('let remotePollTimer=null;');
assert(uiStart >= 0 && uiEnd > uiStart, 'bloco UI do inbox remoto nao encontrado');
const calls = [];
const storeData = {};
const notifications = [];
const localInbox = [];
let pcItems = [
 {id:'p1',kind:'approval',title:'Rodar comando',detail:'npm test',
  diff:[{type:'+',text:'linha nova'}],path:'',agentName:'Lider',
  status:'pending',result:'',source:'pc'}];
const ctx = {
 console, Set, Map, JSON, Date, Promise, confirm: () => true,
 document: {visibilityState:'visible', getElementById:() => null,
   addEventListener:() => {}},
 window: {AndroidBridge:{
   notifyPending:(t,b,tag) => { notifications.push({t,b,tag}); return 'sent'; },
   notificationStatus:() => 'granted',
   requestNotificationPermission:() => 'granted'}},
 store:{get:(k,d) => (k in storeData ? storeData[k] : d),
        set:(k,v) => { storeData[k] = v; }},
 remoteAddr:() => '192.168.0.10:3847',
 remoteToken:() => 'token-pareado',
 remoteNetError:(a) => 'sem PC em ' + a,
 fetchTimeout: async (url, opts) => {
   calls.push({url, opts});
   if (url.endsWith('/api/remote/inbox'))
     return {ok:true,status:200,json:async () => ({items:pcItems,pending:pcItems.filter(i=>i.status==='pending').length,version:'1.0.0'})};
   if (url.endsWith('/api/remote/inbox/resolve')) {
     const body = JSON.parse(opts.body);
     pcItems = pcItems.map(i => i.id === body.id
       ? {...i,status:body.approved?'aprovado':'recusado',result:'resolvido'} : i);
     return {ok:true,status:200,json:async () => ({ok:true,item:pcItems.find(i=>i.id===body.id)})};
   }
   return {ok:false,status:404,json:async () => ({})};
 },
 inboxPush:(kind,title,body,action) => localInbox.push({kind,title,action}),
 updateInboxBadge:() => {},
 esc:(s) => String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;'),
 $:() => null,
};
ctx.window.AndroidBridge = ctx.window.AndroidBridge;
vm.createContext(ctx);
vm.runInContext(pure + '\n' + html.slice(uiStart, uiEnd) +
  '\n;globalThis.__t={syncRemoteInbox,remoteResolveUI,get items(){return remoteInboxItems},get pending(){return remoteInboxPending}};', ctx);
await ctx.__t.syncRemoteInbox(true);
ok(calls[0].url === 'http://192.168.0.10:3847/api/remote/inbox' &&
   calls[0].opts.headers.Authorization === 'Bearer token-pareado',
   'polling GET /api/remote/inbox com Bearer do pareamento existente');
ok(ctx.__t.items.length === 1 && ctx.__t.pending === 1,
   'pendencia do PC entra na tela (pending=1)');
ok(notifications.length === 1 && localInbox.length === 1 &&
   localInbox[0].action.type === 'open-precisa',
   'pendencia nova: notificacao local + item no Precisa de voce');
await ctx.__t.syncRemoteInbox(false);
ok(notifications.length === 1, 'polling seguinte nao renotifica o que ja foi visto');
await ctx.__t.remoteResolveUI(0, true);
const resolveCall = calls.find(c => c.url.endsWith('/api/remote/inbox/resolve'));
ok(resolveCall && JSON.parse(resolveCall.opts.body).id === 'p1' &&
   JSON.parse(resolveCall.opts.body).approved === true &&
   resolveCall.opts.headers.Authorization === 'Bearer token-pareado',
   'aprovar POST /api/remote/inbox/resolve {id,approved} com Bearer');
ok(ctx.__t.pending === 0 && ctx.__t.items[0].status === 'aprovado',
   'depois de aprovar, pendencia zera e status atualiza');
ok(html.includes('setInterval(') && html.includes('},8000);') &&
   html.includes("document.visibilityState==='visible'"),
   'polling a cada ~8s so com app visivel (sem drenar bateria)');
ok(html.includes('remoteInboxPending') && html.includes('inboxPendingCount(inboxItems())+queuePending(queueJobs()).length+remoteInboxPending'),
   'selo do menu soma pendencias do PC');
ok(html.includes('Sem servidor push, sem fingir') &&
   html.includes('não chega na hora') && html.includes('ao abrir, sincroniza'),
   'limite honesto declarado na tela (sem push, fora da rede/app fechado)');
ok(html.includes('id="remoteInboxList"') && html.includes('remoteResolveUI(') &&
   html.includes('Ver resultado'), 'tela lista, aprova/recusa e mostra resultado');

// notificacao: ponte Java
ok(manifest.includes('android.permission.POST_NOTIFICATIONS'),
   'manifest declara POST_NOTIFICATIONS');
for (const trecho of ['NotificationManager','NotificationChannel','freecode_precisa',
                      'notifyPending','requestNotificationPermission',
                      'notificationStatus','REQ_NOTIFICATIONS','onRequestPermissionsResult'])
  ok(java.includes(trecho), 'ponte Java de notificacao: ' + trecho);
ok(html.includes('requestNotifPermission()') && html.includes('Android 13+') &&
   html.includes('se negar, o aviso fica só dentro do app') ||
   html.includes('o aviso fica só dentro do app'),
   'permissao pedida com explicacao; negada = so aviso no app');

// ---------- Modo Spec leve ----------
const spec = api.specGenerate('um site de portfólio preto e branco', 'Meu site');
ok(spec.sections.map(s => s.id).join(',') ===
   'objetivo,telas,arquivos,passos,riscos,criterios',
   'spec com objetivo/telas/arquivos/passos/riscos/criterios');
ok(spec.sections[0].body.includes('portfólio') &&
   spec.sections.every(s => !s.approved) && spec.checklist.length >= 3,
   'spec nasce da ideia, nada aprovado, com checklist');
ok(api.specPendingSections(spec).length === 6, '6 secoes aguardando aprovacao');
spec.sections.forEach(s => { s.approved = true; });
spec.checklist[0].done = true;
const md = api.specToMarkdown(spec);
ok(md.includes('# SPEC — Meu site') && md.includes('## Objetivo (aprovado)') &&
   md.includes('- [x] Spec aprovada'),
   'SPEC.md com secoes aprovadas e checklist marcado');
ok(api.specPendingSections(spec).length === 0, 'tudo aprovado libera codificar');
ok(html.includes('id="panel-spec"') && html.includes("openHubTab('spec')") &&
   html.includes("['/spec'"), 'aba Spec + comando /spec');
ok(html.includes("wsWriteText('SPEC.md',specToMarkdown(curSpec))"),
   'salva SPEC.md pela ponte de arquivos existente');
ok(html.includes('Codificar seguindo a spec aprovada') &&
   html.includes('specToMarkdown(curSpec)'),
   'botao codificar manda a spec aprovada pro chat');

// ---------- Backup do aparelho ----------
const dados = {
 projects:{list:[{id:'geral',name:'Geral'}],curProject:'geral',
   files:[{projectId:'geral',path:'index.html',size:5,b64:'aGVsbG8='}]},
 memory:{geral:[{text:'nota'}]},
 settings:{model:'x',provKeys:{groq:{key:'SEGREDO'}}},
 skills:{teams:[{name:'Time'}]},
 chats:[{title:'Oi',project:'geral',msgs:[{r:'user',c:'oi'}]}],
 secrets:{githubToken:'SEGREDO2'}};
const backup = api.backupBuild(dados,
  {projects:true,memory:true,settings:true,skills:true,chats:true,includeSecrets:false});
const backupText = JSON.stringify(backup);
ok(backup.tipo === 'freecode-backup' && !backup.incluiSegredos &&
   !backupText.includes('SEGREDO'),
   'backup padrao sem segredos (chave/token fora)');
ok(api.backupValidate(backup).ok &&
   !api.backupValidate({tipo:'outro'}).ok &&
   !api.backupValidate(null).ok, 'validacao do arquivo de backup');
const bsum = api.backupSummary(backup);
ok(bsum.projetos === 1 && bsum.arquivos === 1 && bsum.notas === 1 &&
   bsum.conversas === 1 && bsum.temConfiguracoes && bsum.temSkills,
   'previa do backup conta projetos/arquivos/notas/conversas');
const backupComSegredo = api.backupBuild(dados,
  {projects:true,includeSecrets:true});
ok(backupComSegredo.incluiSegredos &&
   JSON.stringify(backupComSegredo).includes('SEGREDO2'),
   'segredo so entra com opt-in explicito');
ok(html.includes('id="panel-backup"') && html.includes("['/backup'") &&
   html.includes('.freecode-backup') && html.includes('base64'),
   'aba Backup + /backup, arquivo unico JSON com base64 declarado');
ok(html.includes('backupPreview') && html.includes('Importar agora') &&
   html.includes('Segredos fora por padrão'),
   'importar com previa e confirmacao; segredos fora por padrao');

// ---------- Publicar leve ----------
ok(api.publishPlan('vercel', true).canRemote &&
   api.publishPlan('vercel', true).route === 'pc',
   'com PC pareado, publicar vai pelo PC');
ok(!api.publishPlan('netlify', false).canRemote &&
   api.publishPlan('netlify', false).route === 'zip',
   'sem PC pareado, rota e o zip (sem fingir publicar direto)');
ok(html.includes('id="panel-publicar"') && html.includes("['/publicar'") &&
   html.includes('GitHub Pages') && html.includes('Vercel') &&
   html.includes('Netlify'), 'tela Publicar explica as 3 rotas');
ok(html.includes("'/api/remote/publish'") &&
   html.includes('JSON.stringify({provider:provider,repoName:repoName})'),
   'publicar pelo PC chama POST /api/remote/publish {provider,repoName}');
ok(html.includes('ainda não conhece publicar pelo celular (404)'),
   '404 do PC vira aviso claro (sem fingir que publicou)');
ok(html.includes('wsExportZip()') && html.includes('zip pronto pra arrastar'),
   'zip do projeto pronto pra arrastar reaproveita export existente');

// ---------- Teste visual leve ----------
const vd = api.visualDiffSummary('<h1>Oi</h1>\n<p>a</p>', '<h1>Oi</h1>\n<p>b</p>\n<p>c</p>');
ok(vd.added === 2 && vd.removed === 1 && !vd.same &&
   vd.beforeLines === 2 && vd.afterLines === 3,
   'diff visual de linhas antes/depois');
ok(api.visualDiffSummary('x','x').same, 'sem mudanca = same');
ok(html.includes('id="panel-visual"') && html.includes("['/visual'") &&
   html.includes('id="visAntes"') && html.includes('id="visDepois"'),
   'aba Visual + /visual com antes/depois lado a lado');
ok(html.includes('print (screenshot) de verdade do preview não sai daqui') &&
   html.includes('HTML antes/depois'),
   'limite do screenshot declarado; guarda HTML antes/depois');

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
const css90 = html.slice(html.indexOf('/* ---- v0.9.0:'), html.indexOf('</style>'));
ok(css90.length > 200 && !/#[0-9a-fA-F]*[1-9a-fA-F]/.test(
     css90.replace(/#([0-9a-fA-F]{6})/g, (m,x) =>
       x.slice(0,2) === x.slice(2,4) && x.slice(2,4) === x.slice(4,6) ? '' : m)),
   'CSS novo da v0.9 so cinza');
ok(!/[\u{1F300}-\u{1FAFF}]/u.test(html.slice(html.indexOf('panel-spec'),
     html.indexOf('panel-visual') + 2000)),
   'sem emoji nas telas novas (icones/texto)');

console.log(`\nv0.9.0: ${n} testes passaram`);
