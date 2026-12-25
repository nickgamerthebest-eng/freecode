// Testes da logica pura da v0.5.0 (conta/hash, semantica, conversores, catalogo).
// Uso: node test-v5.mjs   (extrai os blocos PURE/PURE5 do index.html do APK)
import { readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import assert from 'node:assert';

const html = readFileSync(new URL('./app/src/main/assets/www/index.html', import.meta.url), 'utf8');
function block(start, end) {
  const a = html.indexOf(start), b = html.indexOf(end);
  assert(a >= 0 && b > a, 'bloco nao encontrado: ' + start);
  return html.slice(a + start.length, b);
}
const src = block('/*PURE-START*/', '/*PURE-END*/') + '\n' +
            block('/*PURE5-START*/', '/*PURE5-END*/');
const api = new Function(src + `
return {sha256hex,hashPasswordSync,pbkdf2Hex,initialsOf,colorForName,AVATAR_COLORS,
parseCSV,toCSV,jsonToTables,filterRows,sortRows,columnsOf,b64EncodeText,b64DecodeText,
transferCode,tokenizePT,semanticRank,semanticMatch,CONNECTORS,connectorById,
PALETTE_ACTIONS,inboxPendingCount,queuePending,normSkillName};`)();

let n = 0;
const ok = (cond, msg) => { assert(cond, msg); n++; console.log('ok -', msg); };

// SHA-256 puro == node crypto (inclui UTF-8 e texto longo)
for (const t of ['', 'abc', 'senha com acento: coração', 'x'.repeat(5000)]) {
  ok(api.sha256hex(t) === createHash('sha256').update(t, 'utf8').digest('hex'),
     'sha256hex bate com crypto (' + t.length + ' chars)');
}
// Hash de senha: deterministico, salt muda, senha errada nao bate
const h1 = api.hashPasswordSync('minhasenha', 'salt123', 10000);
ok(h1 === api.hashPasswordSync('minhasenha', 'salt123', 10000), 'hash de conta deterministico');
ok(h1 !== api.hashPasswordSync('minhasenha', 'outrosalt', 10000), 'salt muda o hash');
ok(h1 !== api.hashPasswordSync('errada', 'salt123', 10000), 'senha errada nao bate');
// PBKDF2 via WebCrypto (mesmo caminho do app quando disponivel)
const p1 = await api.pbkdf2Hex('minhasenha', '00112233445566778899aabbccddeeff', 100000);
ok(/^[0-9a-f]{64}$/.test(p1), 'pbkdf2 gera 32 bytes hex');
ok(p1 === await api.pbkdf2Hex('minhasenha', '00112233445566778899aabbccddeeff', 100000),
   'pbkdf2 deterministico');
ok(p1 !== await api.pbkdf2Hex('errada', '00112233445566778899aabbccddeeff', 100000),
   'pbkdf2 senha errada nao bate');
// Avatar
ok(api.initialsOf('Nick Silva') === 'NS', 'iniciais nome+sobrenome');
ok(api.initialsOf('nick') === 'NI', 'iniciais nome unico');
ok(api.AVATAR_COLORS.includes(api.colorForName('Nick')), 'cor de avatar da paleta');
// CSV: aspas, virgula dentro, ponto-e-virgula, ida e volta
const csv = api.parseCSV('nome,obs,valor\nAna,"oi, tudo bem",300\nBruno,"disse ""oi""",120');
ok(csv.columns.join() === 'nome,obs,valor' && csv.rows.length === 2, 'parseCSV colunas/linhas');
ok(csv.rows[0].obs === 'oi, tudo bem' && csv.rows[1].obs === 'disse "oi"', 'parseCSV aspas');
const semi = api.parseCSV('nome;valor\nAna;1,5');
ok(semi.columns.length === 2 && semi.rows[0].valor === '1,5', 'parseCSV ponto-e-virgula');
const round = api.parseCSV(api.toCSV(csv.rows, csv.columns));
ok(JSON.stringify(round.rows) === JSON.stringify(csv.rows), 'CSV ida e volta');
// JSON -> tabelas
ok(api.jsonToTables([{ a: 1 }, { a: 2, b: 3 }])[0].columns.join() === 'a,b', 'jsonToTables lista');
const multi = api.jsonToTables({ clientes: [{ nome: 'Ana' }], pedidos: [{ id: 1 }] });
ok(multi.length === 2 && multi[1].name === 'pedidos', 'jsonToTables multiplas tabelas');
// Filtro e ordenacao do Banco leve
const rows = [{ nome: 'Ana', valor: '300', status: 'pago' },
              { nome: 'Bruno', valor: '120', status: 'pendente' },
              { nome: 'Carla', valor: '450', status: 'pago' }];
ok(api.filterRows(rows, 'status', 'eq', 'pago').length === 2, 'filtro igual');
ok(api.filterRows(rows, 'valor', 'gt', '200').length === 2, 'filtro maior que (numerico)');
ok(api.filterRows(rows, 'nome', 'contains', 'an').length === 1, 'filtro contem');
ok(api.sortRows(rows, 'valor', 'asc')[0].nome === 'Bruno', 'ordenacao numerica crescente');
ok(api.sortRows(rows, 'valor', 'desc')[0].nome === 'Carla', 'ordenacao numerica decrescente');
// Conversores
ok(api.b64DecodeText(api.b64EncodeText('olá, coração')) === 'olá, coração', 'base64 UTF-8 ida e volta');
ok(api.transferCode('abc') === api.transferCode('abc') &&
   /^[0-9A-F]{4}-[0-9A-F]{4}$/.test(api.transferCode('abc')), 'codigo de conferencia estavel');
// Memoria semantica: sinonimo acha nota sem a palavra exata
const notes = [
  { text: 'o site usa fundo preto e botao verde', tags: ['visual'] },
  { text: 'preco do plano e 30 reais por mes', tags: ['vendas'] },
  { text: 'nunca guardar senha no codigo', tags: ['regra'] }];
const ranked = api.semanticRank('como esta a pagina?', notes);
ok(ranked[0].i === 0 && ranked[0].score > 0, 'semantica: pagina acha nota de site');
ok(api.semanticRank('quanto custa?', notes)[0].i === 1, 'semantica: quanto custa acha preco');
ok(api.semanticMatch('login', 'nunca guardar senha no codigo'), 'semantica: login ~ senha');
ok(!api.semanticMatch('receita de bolo', 'preco do plano'), 'semantica: sem relacao nao casa');
// Catalogo de conectores: 24, ids unicos, acoes com permissao valida
ok(api.CONNECTORS.length === 24, 'catalogo tem 24 conectores');
ok(new Set(api.CONNECTORS.map(c => c.id)).size === 24, 'ids de conectores unicos');
const expected = ['gmail','drive','agenda','docs','planilhas','github','gitlab','notion',
  'trello','slack','discord','telegram','youtube','spotify','dropbox','onedrive','banco',
  'api','rss','clima','traducao','docker','roblox','whatsapp'];
ok(expected.every(id => api.connectorById(id)), 'todos os 24 nomes esperados presentes');
ok(api.CONNECTORS.every(c => c.name && c.cat && c.desc && c.limit && c.actions.length >= 1),
   'todo conector tem nome/categoria/descricao/limite/acao');
ok(api.CONNECTORS.every(c => c.actions.every(a => ['read','write'].includes(a.perm))),
   'toda acao declara permissao ler/escrever');
ok(api.CONNECTORS.filter(c => c.actions.some(a => a.perm === 'write')).length >= 10,
   'pelo menos 10 conectores com acao de escrita (bloqueavel em so-ler)');
const cats = [...new Set(api.CONNECTORS.map(c => c.cat))];
ok(cats.length >= 6, 'categorias: ' + cats.join(', '));
// Paleta e contadores
ok(api.PALETTE_ACTIONS.length >= 20, 'paleta com ' + api.PALETTE_ACTIONS.length + ' acoes');
ok(new Set(api.PALETTE_ACTIONS.map(a => a.id)).size === api.PALETTE_ACTIONS.length,
   'ids da paleta unicos');
ok(api.inboxPendingCount([{ read: false }, { read: true }, { resolved: true }]) === 1,
   'selo de pendencias conta so nao-lidos nao-resolvidos');
ok(api.queuePending([{ status: 'pendente' }, { status: 'feito' },
                     { status: 'interrompido' }]).length === 2, 'fila pendente conta interrompidos');

console.log('\nTODOS OS ' + n + ' TESTES PASSARAM');
