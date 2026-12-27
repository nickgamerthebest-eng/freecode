# Publicar o FreeCode no npm 📦

Passo a passo pra publicar o pacote `freecode` (nome sem escopo — conferido
livre no registry em 26/12/2026). **Nada foi publicado ainda**; isto aqui é o
roteiro pra quando o Nick aprovar.

## Antes de publicar (obrigatório)

1. Build final da versão pronto e **release `v1.4.0-beta` publicada no GitHub**
   com os assets `FreeCode-v1.4.0-beta.zip` (Windows),
   `FreeCode-v1.4.0-beta-linux-amd64.tar.gz` (Linux),
   `FreeCode-v1.4.0-beta-mac-arm64.zip` (Mac Apple Silicon) e
   `FreeCode-v1.4.0-beta-mac-amd64.zip` (Mac Intel) — é de lá que o pacote
   baixa o binário na primeira vez.
2. Regenerar os checksums a partir dos assets finais em `dist/`:

   ```bash
   cd npm
   node scripts/gerar-checksums.mjs
   ```

   Confira que **não** aparece o aviso "ainda não existe em dist/" — se
   aparecer, o checksum embutido é de um build antigo e o download vai
   falhar na conferência de SHA-256.
3. Conferir o conteúdo do pacote (tem que ser só `bin/freecode.js`,
   `checksums.json`, `README.md`, `LICENSE` e o `package.json`):

   ```bash
   npm pack --dry-run
   ```

## Publicar

1. Criar conta em https://www.npmjs.com/signup (se ainda não tiver) e ativar
   a autenticação em dois fatores (2FA) nas configurações da conta — o npm
   pede pra publicar.
2. Login no terminal (pede usuário, senha e código 2FA):

   ```bash
   npm login
   ```

3. Publicar (nome sem escopo já é público; `--access public` deixa explícito):

   ```bash
   cd npm
   npm publish --access public
   ```

   Nota: como é a primeira versão, ela vira a `latest` mesmo sendo
   `1.4.0-beta`. Se preferir segurar o `latest` pra uma versão estável
   futura, publique com `npm publish --access public --tag beta` — aí
   `npm install -g freecode` **não** pega esta versão (só
   `freecode@beta`); decida antes.

4. Conferir no ar:

   ```bash
   npm view freecode
   npx freecode@1.4.0-beta version
   ```

   E abrir https://www.npmjs.com/package/freecode pra ver a página.

## Alternativa sem publicar: instalar do .tgz local

O `npm pack` gera `freecode-1.4.0-beta.tgz` (também copiado pra `dist/`).
Dá pra mandar esse arquivo pra alguém instalar direto, sem conta no npm:

```bash
npm install -g ./freecode-1.4.0-beta.tgz
freecode version
```

Funciona igual ao publicado: na primeira vez baixa o binário da release
oficial do GitHub e confere o SHA-256.

## Próximas versões

1. Atualizar a versão: `node scripts/gerar-checksums.mjs 1.4.0-beta`
   (grava no `package.json` e regenera os checksums dos assets novos em
   `dist/`).
2. Publicar a release correspondente no GitHub **antes** do `npm publish`.
3. `npm publish --access public` de novo. O npm não deixa republicar a
   mesma versão — errou, sobe a versão e publica outra.
