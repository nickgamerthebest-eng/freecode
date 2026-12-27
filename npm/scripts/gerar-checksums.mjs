#!/usr/bin/env node
/*
 * Gera npm/checksums.json a partir dos assets em dist/ e (opcionalmente)
 * atualiza a versão do package.json.
 *
 * Uso:
 *   node scripts/gerar-checksums.mjs              usa a versão do package.json
 *   node scripts/gerar-checksums.mjs 1.2.0-beta   grava essa versão no package.json
 *   node scripts/gerar-checksums.mjs --dist /caminho/dist
 *
 * Procura em dist/ os assets da versão alvo:
 *   FreeCode-v<versão>.zip                    (Windows)
 *   FreeCode-v<versão>-linux-amd64.tar.gz     (Linux)
 *   FreeCode-v<versão>-mac-arm64.zip          (macOS Apple Silicon)
 *   FreeCode-v<versão>-mac-amd64.zip          (macOS Intel)
 * Se o asset da versão alvo ainda não existir (build final pendente), usa o
 * asset mais novo do mesmo tipo que estiver em dist/ e AVISA alto — nesse
 * caso rode de novo depois do build final, antes de `npm pack`/`npm publish`,
 * senão o checksum embutido não vai bater com o arquivo da release.
 */
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import { fileURLToPath } from 'node:url';

const dirNpm = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const args = process.argv.slice(2);

let versaoArg = null;
let dirDist = path.join(dirNpm, '..', 'dist');
for (let i = 0; i < args.length; i++) {
  if (args[i] === '--dist') dirDist = path.resolve(args[++i]);
  else if (!args[i].startsWith('--')) versaoArg = args[i].replace(/^v/, '');
  else { console.error('opção desconhecida: ' + args[i]); process.exit(1); }
}

const caminhoPkg = path.join(dirNpm, 'package.json');
const pkg = JSON.parse(fs.readFileSync(caminhoPkg, 'utf8'));
if (versaoArg && versaoArg !== pkg.version) {
  console.log(`package.json: versão ${pkg.version} -> ${versaoArg}`);
  pkg.version = versaoArg;
  fs.writeFileSync(caminhoPkg, JSON.stringify(pkg, null, 2) + '\n');
}
const tag = 'v' + pkg.version;

if (!fs.existsSync(dirDist)) {
  console.error('pasta dist não encontrada: ' + dirDist);
  process.exit(1);
}
const arquivosDist = fs.readdirSync(dirDist);

function acharAsset(nomeAlvo, padrao) {
  if (arquivosDist.includes(nomeAlvo)) return { caminho: path.join(dirDist, nomeAlvo), exato: true };
  const candidatos = arquivosDist
    .filter((n) => padrao.test(n))
    .map((n) => ({ n, mtime: fs.statSync(path.join(dirDist, n)).mtimeMs }))
    .sort((a, b) => b.mtime - a.mtime);
  if (!candidatos.length) return null;
  return { caminho: path.join(dirDist, candidatos[0].n), exato: false };
}

const alvos = [
  { asset: `FreeCode-${tag}.zip`, padrao: /^FreeCode-v[^-]+-beta\.zip$/ },
  { asset: `FreeCode-${tag}-linux-amd64.tar.gz`, padrao: /^FreeCode-v.+-linux-amd64\.tar\.gz$/ },
  { asset: `FreeCode-${tag}-mac-arm64.zip`, padrao: /^FreeCode-v.+-mac-arm64\.zip$/ },
  { asset: `FreeCode-${tag}-mac-amd64.zip`, padrao: /^FreeCode-v.+-mac-amd64\.zip$/ },
];

const saida = { versao: tag, geradoEm: new Date().toISOString(), arquivos: {} };
let avisos = 0;
for (const { asset, padrao } of alvos) {
  const achado = acharAsset(asset, padrao);
  if (!achado) {
    console.error(`ERRO: nenhum arquivo pra ${asset} em ${dirDist} (nem de outra versão).`);
    process.exit(1);
  }
  const buf = fs.readFileSync(achado.caminho);
  const sha256 = crypto.createHash('sha256').update(buf).digest('hex');
  const origem = path.basename(achado.caminho);
  saida.arquivos[asset] = { sha256, tamanho: buf.length, origem };
  console.log(`${asset}\n  sha256: ${sha256}\n  tamanho: ${buf.length} bytes\n  origem: dist/${origem}`);
  if (!achado.exato) {
    avisos++;
    console.log(
      `  ⚠️  ATENÇÃO: ${asset} ainda não existe em dist/ — checksum calculado do arquivo ` +
      `${origem}.\n     Rode este script de novo depois do build final ${tag}, antes de publicar.`
    );
  }
}

const caminhoSaida = path.join(dirNpm, 'checksums.json');
fs.writeFileSync(caminhoSaida, JSON.stringify(saida, null, 2) + '\n');
console.log('gravado: ' + caminhoSaida + (avisos ? `  (${avisos} aviso(s) acima!)` : ''));
