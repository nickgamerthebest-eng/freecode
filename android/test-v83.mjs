// Testes da v0.8.3-beta (arvorezinha colorida na textbox do celular):
// mesma arvore do desktop v0.9.5, some ao digitar/colar, volta vazia,
// decorativa, reduced-motion respeitado, versao 0.8.1/code 16.
// Uso: node test-v83.mjs
import { readFileSync } from 'node:fs';
import assert from 'node:assert';

const read = (rel) => readFileSync(new URL(rel, import.meta.url), 'utf8');
const html = read('./app/src/main/assets/www/index.html');
const manifest = read('./app/src/main/AndroidManifest.xml');
const build = read('./build.sh');
const java = read('./app/src/main/java/com/freecode/app/MainActivity.java');
const deskCss = read('../web/v097.css');
const deskJs = read('../web/v097.js');

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// ---------- versao 0.8.3-beta / versionCode 18 ----------
ok(html.includes("const APP_VERSION='0.8.3-beta';"), 'APP_VERSION 0.8.3-beta');
ok((html.match(/<span class="ver">0\.8\.3-beta<\/span>/g) || []).length === 3,
   '3 selos de versao na 0.8.3-beta');
ok(manifest.includes('android:versionCode="18"') &&
   manifest.includes('android:versionName="0.8.3-beta"'),
   'AndroidManifest 0.8.3-beta (versionCode 18)');
ok(build.includes('--version-code 18 --version-name "0.8.3-beta"'),
   'build.sh 0.8.3-beta (versionCode 18)');
ok(java.includes('return "0.8.3-beta"'), 'ponte nativa reporta 0.8.3-beta');

// ---------- arvore identica a do desktop ----------
for (const cor of ['#35a854', '#43b75d', '#67cc7a', '#1f7a3d', '#8a5a33',
                   '#e5484d', '#f59e0b', '#facc15', '#ec4899', '#38bdf8'])
  ok(html.includes(cor) && deskJs.includes(cor), 'cor da arvore presente: ' + cor);
for (const anim of ['fcTreeSway', 'fcBirdBob', 'fcLeafFall', 'fcLeafBurst'])
  ok(html.includes('@keyframes ' + anim) && deskCss.includes('@keyframes ' + anim),
     'animacao da arvore: ' + anim);
ok(html.includes('fc-bird') && html.includes('fc-fall-leaf') && html.includes('fc-burst'),
   'passarinho, folha caindo e folhinhas ao sumir');
ok(html.includes('document.querySelector("#composer .box")') &&
   html.includes('document.getElementById("prompt")'),
   'arvore ligada ao composer do celular (#prompt)');
ok(html.includes('tree.setAttribute("aria-hidden", "true")') &&
   html.includes('pointer-events:none'),
   'decorativa: aria-hidden e sem clique');
ok(html.includes("input.addEventListener(\"input\", sync)") &&
   html.includes("input.addEventListener(\"paste\"") &&
   html.includes('setInterval(sync, 150)'),
   'some ao digitar, colar ou preencher por voz/codigo; volta vazia');
ok(html.includes('input.value.length === 0') &&
   html.includes('fc-tree-hide') && html.includes('fc-tree-on'),
   'qualquer conteudo esconde, vazio mostra');
ok(html.includes('top:-52px') && html.includes('fc-pixel-tree'),
   'arvore em cima da textbox');
ok(html.includes('shape-rendering="crispEdges"') && html.includes('image-rendering:pixelated'),
   'pixel art nitida (crispEdges + pixelated)');
ok((html.match(/<rect /g) || []).length >= 40, 'grade de pixels (rects)');
ok(/prefers-reduced-motion:reduce\)\{\s*\.fc-tree/.test(html),
   'prefers-reduced-motion para a arvore');
ok(!/fc-tree[^}]*emoji/i.test(html), 'sem emoji na arvore (SVG proprio)');


// ---------- v0.8.3: nome do modelo + despedida + guarda da Empresa ----------
ok(html.includes('id="modelChip"') && html.includes('#modelLbl{overflow:visible'),
   'nome do modelo inteiro no chip (sem corte)');
for (const anim of ['fcTreeLeave','fcBirdFly','fcTreeReturn'])
  ok(html.includes('@keyframes ' + anim) && deskCss.includes('@keyframes ' + anim),
     'despedida/volta animada: ' + anim);
ok(html.includes('fc-tree-leaving') && html.includes('fc-tree-returning'),
   'classes de saida/volta da arvore');
ok(html.includes('A Empresa tropeçou ao abrir') && html.includes('Essa aba tropeçou'),
   'guarda: erro na Empresa/aba nao derruba o app');
console.log(`\nv0.8.3: ${n} testes passaram`);
