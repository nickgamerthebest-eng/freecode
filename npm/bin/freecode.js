#!/usr/bin/env node
'use strict';
/*
 * FreeCode — lançador npm (Node puro, zero dependências).
 *
 * Na primeira vez baixa o binário oficial da release do GitHub
 * (Windows: .zip com FreeCode.exe / Linux: .tar.gz com freecode /
 * macOS: .zip com FreeCode.app, binário em Contents/MacOS/freecode),
 * confere o SHA-256 contra checksums.json embutido neste pacote,
 * guarda em ~/.freecode/bin/<versão>/ e reaproveita nas próximas.
 * Depois repassa todos os argumentos pro binário:
 *   freecode            abre a interface
 *   freecode cli        agente no terminal
 *   freecode version    mostra a versão
 *   freecode --atualizar  baixa o binário de novo (força)
 *
 * Variáveis de ambiente:
 *   FREECODE_BIN           usa um binário local (testes/offline), sem baixar
 *   FREECODE_RELEASE_BASE  base alternativa de download (testes/mirror)
 *   FREECODE_HOME          pasta de dados (padrão ~/.freecode); o cache do
 *                          binário fica em $FREECODE_HOME/bin/<versão>/
 *   FREECODE_IGNORAR_CHECKSUM=1  pula a conferência de SHA-256 (não recomendado)
 *
 * Todas as mensagens do lançador vão pra stderr, pra não poluir o stdout
 * do app (importante pro modo mcp/stdio e pra scripts).
 */
const fs = require('fs');
const os = require('os');
const path = require('path');
const crypto = require('crypto');
const zlib = require('zlib');
const http = require('http');
const https = require('https');
const { spawn } = require('child_process');

const PKG = require('../package.json');
const VERSAO = PKG.version; // ex.: 1.1.0-beta
const TAG = 'v' + VERSAO; // ex.: v1.1.0-beta
const BASE_PADRAO =
  'https://github.com/nickgamerthebest-eng/freecode/releases/download/' + TAG;

function log(msg) {
  process.stderr.write(msg + '\n');
}
function erro(msg) {
  log('FreeCode: ' + msg);
  process.exit(1);
}

// ---------------------------------------------------------------- plataforma
function alvo() {
  const { platform, arch } = process;
  if (platform === 'win32' && arch === 'x64') {
    return { asset: `FreeCode-${TAG}.zip`, binNome: 'FreeCode.exe', tipo: 'zip' };
  }
  if (platform === 'linux' && arch === 'x64') {
    return {
      asset: `FreeCode-${TAG}-linux-amd64.tar.gz`,
      binNome: 'freecode',
      tipo: 'tar',
    };
  }
  if (platform === 'darwin' && (arch === 'arm64' || arch === 'x64')) {
    // Apple Silicon = arm64; Intel = x64 (asset amd64). O zip traz o
    // FreeCode.app; o extrator pega o binário de Contents/MacOS.
    const macArch = arch === 'arm64' ? 'arm64' : 'amd64';
    return { asset: `FreeCode-${TAG}-mac-${macArch}.zip`, binNome: 'freecode', tipo: 'zip' };
  }
  erro(
    `plataforma não suportada ainda: ${platform}/${arch}. ` +
      'Hoje o pacote npm cobre Windows x64, Linux x64 e macOS (Apple Silicon e Intel). ' +
      'Veja https://github.com/nickgamerthebest-eng/freecode/releases'
  );
}

// ------------------------------------------------------------------ download
function baixar(url, redirecionamentos) {
  redirecionamentos = redirecionamentos || 0;
  return new Promise((resolve, reject) => {
    const lib = url.startsWith('https:') ? https : http;
    const req = lib.get(
      url,
      { headers: { 'User-Agent': `freecode-npm/${VERSAO}` } },
      (res) => {
        const status = res.statusCode || 0;
        if (status >= 300 && status < 400 && res.headers.location) {
          res.resume();
          if (redirecionamentos >= 5) {
            reject(new Error('redirecionamentos demais baixando ' + url));
            return;
          }
          const proxima = new URL(res.headers.location, url).toString();
          resolve(baixar(proxima, redirecionamentos + 1));
          return;
        }
        if (status !== 200) {
          res.resume();
          reject(
            new Error(
              `o servidor respondeu HTTP ${status} pra ${url}\n` +
                '  Confira sua internet e se a release ' + TAG + ' já foi publicada no GitHub.'
            )
          );
          return;
        }
        const total = parseInt(res.headers['content-length'] || '0', 10);
        const partes = [];
        let recebido = 0;
        let ultimoPct = -1;
        res.on('data', (chunk) => {
          partes.push(chunk);
          recebido += chunk.length;
          if (total > 0 && process.stderr.isTTY) {
            const pct = Math.floor((recebido / total) * 100);
            if (pct !== ultimoPct) {
              ultimoPct = pct;
              const mb = (n) => (n / 1048576).toFixed(1).replace('.', ',');
              process.stderr.write(
                `\r  baixando... ${pct}% (${mb(recebido)} de ${mb(total)} MB)   `
              );
            }
          }
        });
        res.on('end', () => {
          if (process.stderr.isTTY && total > 0) process.stderr.write('\r' + ' '.repeat(48) + '\r');
          resolve(Buffer.concat(partes));
        });
        res.on('error', reject);
      }
    );
    req.on('error', (e) =>
      reject(new Error(`falha de rede baixando ${url}: ${e.message}`))
    );
    req.setTimeout(120000, () => req.destroy(new Error('tempo esgotado no download')));
  });
}

// ------------------------------------------------------------- extrator: zip
// Leitor zip mínimo (store + deflate), suficiente pros assets da release.
// Usa o diretório central (tamanhos/offset confiáveis) e confere o CRC-32.
const CRC_TABELA = (() => {
  const t = new Int32Array(256);
  for (let n = 0; n < 256; n++) {
    let c = n;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    t[n] = c;
  }
  return t;
})();
function crc32(buf) {
  let c = 0xffffffff;
  for (let i = 0; i < buf.length; i++) {
    c = CRC_TABELA[(c ^ buf[i]) & 0xff] ^ (c >>> 8);
  }
  return (c ^ 0xffffffff) >>> 0;
}

function extrairDoZip(buf, nomeBase) {
  // Acha o End Of Central Directory (assinatura 0x06054b50), do fim pro começo.
  let eocd = -1;
  const min = Math.max(0, buf.length - 22 - 65536);
  for (let i = buf.length - 22; i >= min; i--) {
    if (buf.readUInt32LE(i) === 0x06054b50) { eocd = i; break; }
  }
  if (eocd < 0) throw new Error('arquivo .zip inválido (sem diretório central)');
  const totalEntradas = buf.readUInt16LE(eocd + 10);
  let pos = buf.readUInt32LE(eocd + 16); // offset do diretório central

  for (let n = 0; n < totalEntradas; n++) {
    if (buf.readUInt32LE(pos) !== 0x02014b50) {
      throw new Error('arquivo .zip inválido (diretório central corrompido)');
    }
    const metodo = buf.readUInt16LE(pos + 10);
    const crcEsperado = buf.readUInt32LE(pos + 16);
    const tamComprimido = buf.readUInt32LE(pos + 20);
    const tamNome = buf.readUInt16LE(pos + 28);
    const tamExtra = buf.readUInt16LE(pos + 30);
    const tamComentario = buf.readUInt16LE(pos + 32);
    const offsetLocal = buf.readUInt32LE(pos + 42);
    const nome = buf.toString('utf8', pos + 46, pos + 46 + tamNome);
    pos += 46 + tamNome + tamExtra + tamComentario;

    if (path.posix.basename(nome) !== nomeBase) continue;

    // Cabeçalho local: pula nome/extra locais pra achar os dados.
    if (buf.readUInt32LE(offsetLocal) !== 0x04034b50) {
      throw new Error('arquivo .zip inválido (cabeçalho local corrompido)');
    }
    const tamNomeLocal = buf.readUInt16LE(offsetLocal + 26);
    const tamExtraLocal = buf.readUInt16LE(offsetLocal + 28);
    const inicioDados = offsetLocal + 30 + tamNomeLocal + tamExtraLocal;
    const dados = buf.subarray(inicioDados, inicioDados + tamComprimido);

    let saida;
    if (metodo === 0) saida = Buffer.from(dados);
    else if (metodo === 8) saida = zlib.inflateRawSync(dados);
    else throw new Error(`método de compressão zip não suportado: ${metodo}`);

    if (crc32(saida) !== crcEsperado) {
      throw new Error('CRC-32 não bateu extraindo ' + nomeBase + ' do zip (download corrompido?)');
    }
    return saida;
  }
  throw new Error(nomeBase + ' não encontrado dentro do .zip baixado');
}

// ----------------------------------------------------------- extrator: tar.gz
// Parser tar mínimo (ustar + nome longo GNU), suficiente pro asset Linux.
function extrairDoTarGz(buf, nomeBase) {
  const tar = zlib.gunzipSync(buf);
  let pos = 0;
  let nomeLongo = null;
  while (pos + 512 <= tar.length) {
    const cab = tar.subarray(pos, pos + 512);
    if (cab.every((b) => b === 0)) break; // fim do tar
    const lerStr = (ini, tam) =>
      cab.toString('utf8', ini, ini + tam).replace(/\0.*$/, '');
    let nome = lerStr(0, 100);
    const prefixo = lerStr(345, 155); // ustar
    if (prefixo) nome = prefixo + '/' + nome;
    const tamanho = parseInt(lerStr(124, 12).trim() || '0', 8) || 0;
    const tipo = String.fromCharCode(cab[156] || 48);
    const dados = tar.subarray(pos + 512, pos + 512 + tamanho);
    pos += 512 + Math.ceil(tamanho / 512) * 512;

    if (tipo === 'L') { // nome longo GNU: vale pra próxima entrada
      nomeLongo = dados.toString('utf8').replace(/\0.*$/, '');
      continue;
    }
    if (tipo === 'x' || tipo === 'g') continue; // cabeçalhos pax: ignora
    const nomeFinal = nomeLongo || nome;
    nomeLongo = null;
    if ((tipo === '0' || tipo === '\0' || tipo === '') &&
        path.posix.basename(nomeFinal) === nomeBase) {
      return Buffer.from(dados);
    }
  }
  throw new Error(nomeBase + ' não encontrado dentro do .tar.gz baixado');
}

// ------------------------------------------------------------------ checksum
function checksumEsperado(asset) {
  try {
    const dados = require('../checksums.json');
    const entrada = dados && dados.arquivos && dados.arquivos[asset];
    if (entrada && entrada.sha256) return String(entrada.sha256).toLowerCase();
  } catch (e) { /* sem checksums.json: tratado abaixo */ }
  return null;
}

// --------------------------------------------------------------- instalação
async function garantirBinario(forcar) {
  const a = alvo();
  const home = process.env.FREECODE_HOME || path.join(os.homedir(), '.freecode');
  const dirCache = path.join(home, 'bin', TAG);
  const binPath = path.join(dirCache, a.binNome);

  if (!forcar && fs.existsSync(binPath)) return binPath;

  const base = (process.env.FREECODE_RELEASE_BASE || BASE_PADRAO).replace(/\/+$/, '');
  const url = base + '/' + a.asset;
  log(
    forcar
      ? `FreeCode ${TAG}: baixando de novo (${a.asset})...`
      : `FreeCode ${TAG}: primeira vez por aqui — baixando o binário oficial (~5 MB)...`
  );
  log('  ' + url);

  let arquivo;
  try {
    arquivo = await baixar(url);
  } catch (e) {
    erro(e.message);
  }

  const esperado = checksumEsperado(a.asset);
  const obtido = crypto.createHash('sha256').update(arquivo).digest('hex');
  if (esperado) {
    if (obtido !== esperado) {
      erro(
        'SHA-256 não bateu! O download pode estar corrompido ou adulterado — nada foi instalado.\n' +
          `  esperado: ${esperado}\n  obtido:   ${obtido}\n` +
          '  Tente de novo com: freecode --atualizar'
      );
    }
    log('  SHA-256 conferido ✓');
  } else if (process.env.FREECODE_IGNORAR_CHECKSUM === '1') {
    log('  aviso: sem checksum embutido pra ' + a.asset + ' e FREECODE_IGNORAR_CHECKSUM=1 — seguindo sem conferir.');
  } else {
    erro(
      'este pacote não traz checksum embutido pra ' + a.asset + ', então não vou instalar sem conferir.\n' +
        '  Atualize o pacote (npm install -g freecode@latest) ou, se você confia na origem,\n' +
        '  rode com FREECODE_IGNORAR_CHECKSUM=1.'
    );
  }

  let binario;
  try {
    binario = a.tipo === 'zip'
      ? extrairDoZip(arquivo, a.binNome)
      : extrairDoTarGz(arquivo, a.binNome);
  } catch (e) {
    erro('falha extraindo ' + a.binNome + ': ' + e.message);
  }

  fs.mkdirSync(dirCache, { recursive: true });
  const tmp = binPath + '.tmp-' + process.pid;
  fs.writeFileSync(tmp, binario);
  if (process.platform !== 'win32') fs.chmodSync(tmp, 0o755);
  try {
    fs.renameSync(tmp, binPath);
  } catch (e) {
    try { fs.unlinkSync(tmp); } catch (_) {}
    erro(
      'não consegui gravar em ' + binPath + ' (' + e.message + ').\n' +
        '  Se o FreeCode estiver aberto, feche e tente de novo.'
    );
  }
  log('  instalado em ' + binPath);
  return binPath;
}

// ------------------------------------------------------------------ execução
function executar(binPath, args) {
  const filho = spawn(binPath, args, { stdio: 'inherit' });
  const sinais = ['SIGINT', 'SIGTERM', 'SIGHUP'];
  const repassar = (sinal) => () => { try { filho.kill(sinal); } catch (_) {} };
  const manipuladores = sinais.map((s) => {
    const fn = repassar(s);
    process.on(s, fn);
    return [s, fn];
  });
  filho.on('error', (e) => {
    erro(
      'não consegui executar ' + binPath + ': ' + e.message + '\n' +
        '  Tente baixar de novo com: freecode --atualizar'
    );
  });
  filho.on('exit', (codigo, sinal) => {
    for (const [s, fn] of manipuladores) process.removeListener(s, fn);
    if (sinal) {
      const numero = (os.constants.signals && os.constants.signals[sinal]) || 0;
      process.exit(128 + numero);
    }
    process.exit(codigo === null ? 1 : codigo);
  });
}

async function main() {
  const maiorNode = parseInt(process.versions.node.split('.')[0], 10);
  if (maiorNode < 18) {
    erro(`precisa de Node 18 ou mais novo (você está no ${process.versions.node}). Atualize em https://nodejs.org`);
  }

  let args = process.argv.slice(2);
  let forcar = false;
  if (args[0] === '--atualizar' || args[0] === '--update') {
    forcar = true;
    args = args.slice(1);
  }

  const binLocal = process.env.FREECODE_BIN;
  if (binLocal) {
    if (!fs.existsSync(binLocal)) {
      erro('FREECODE_BIN aponta pra um arquivo que não existe: ' + binLocal);
    }
    if (forcar) log('FreeCode: FREECODE_BIN definido — usando o binário local, sem baixar nada.');
    if (forcar && args.length === 0) {
      process.stdout.write(`FreeCode (pacote npm) ${TAG} — binário local: ${binLocal}\n`);
      return;
    }
    executar(binLocal, args);
    return;
  }

  const binPath = await garantirBinario(forcar);
  if (forcar && args.length === 0) {
    process.stdout.write(`FreeCode ${TAG} pronto em ${binPath}\n`);
    return;
  }
  executar(binPath, args);
}

if (require.main === module) {
  main().catch((e) => erro(e && e.message ? e.message : String(e)));
}

// Exportado só pros testes locais dos extratores.
module.exports = { extrairDoZip, extrairDoTarGz, crc32 };
