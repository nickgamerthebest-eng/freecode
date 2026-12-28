# FreeCode 🆓🤖

**Agente de código com IA grátis** — no terminal e numa janela própria no PC.
25 modelos free sem chave de API, IDE, Empresa 3D, Projeto v2 multi-modelo,
Modo Call, conectores, loja de skills e muito mais. Na v1.6.1, a
Fábrica de Shorts conecta agentes externos instalados no PC (Claude
Code, Codex, OpenCode, Gemini CLI, Aider, Muse Code ou
personalizado) por etapa do Short, com aprovação antes de rodar
comando e fallback Infinity/free declarado. Em português.

## Instalar (npm, sem Go)

Precisa só do **Node 18 ou mais novo** (https://nodejs.org). Não precisa de Go,
não compila nada na sua máquina:

```bash
npm install -g freecode
freecode
```

Ou sem instalar, direto:

```bash
npx freecode
```

Na **primeira vez**, o comando baixa o binário oficial (~5 MB) da release no
GitHub, confere o **SHA-256** contra o checksum embutido neste pacote e guarda
em `~/.freecode/bin/v1.7.1-beta/`. Nas próximas vezes ele reaproveita esse
cache e abre direto, sem baixar de novo. Seus dados (config, chaves,
conversas) ficam em `~/.freecode/`, igual nas outras instalações.

## Comandos

| Comando | O que faz |
|---|---|
| `freecode` | abre a interface (janela do app) |
| `freecode cli` | agente de código no terminal |
| `freecode version` | mostra a versão |
| `freecode --atualizar` | baixa o binário de novo (força, ignorando o cache) |
| `freecode mcp ...` | modo MCP (repassado pro binário) |

Todos os argumentos são repassados pro binário do FreeCode, com o código de
saída propagado. As mensagens do instalador vão pra `stderr`, sem poluir o
`stdout` do app.

## Variáveis de ambiente

- `FREECODE_BIN=/caminho/freecode` — usa um binário local, sem baixar nada
  (testes/offline).
- `FREECODE_RELEASE_BASE=https://...` — base alternativa de download
  (mirror/testes). O padrão é a release oficial no GitHub.
- `FREECODE_HOME=/outra/pasta` — muda a pasta de dados e do cache do binário.
- `FREECODE_IGNORAR_CHECKSUM=1` — pula a conferência de SHA-256
  (não recomendado; só se você confia na origem do download).

## Limites honestos

- **Windows x64, Linux x64 e macOS** (Apple Silicon arm64 e Intel x64).
  No Mac o lançador baixa o zip com o `FreeCode.app` da release e usa o
  binário de dentro dele; pelo npm não aparece o aviso do Gatekeeper
  (quem baixa o zip direto abre a primeira vez com botão direito → Abrir,
  porque ainda não há assinatura paga da Apple).
- A primeira execução **precisa de internet** pra baixar o binário (~5 MB)
  da release oficial. Depois disso funciona com o cache local.
- No Linux e no Mac, a janela própria usa um navegador Chromium instalado
  (Chrome, Chromium, Brave, Edge ou Vivaldi); sem ele, abre no navegador
  padrão (no Mac, o Safari).
- Versão **beta**: pode ter bugs. Reporte em
  https://github.com/nickgamerthebest-eng/freecode/issues

## Outras formas de instalar

Instalador do Windows, `.tar.gz`/`.deb` pro Linux, `.zip` com
`FreeCode.app` pro Mac (arm64/amd64) e APK Android estão nas
releases: https://github.com/nickgamerthebest-eng/freecode/releases
(os instaladores também deixam o comando `freecode` no PATH).

Licença: MIT.

---

## English (short)

**FreeCode** is a free AI coding agent (20 free models, no API key needed)
with a terminal CLI and its own app window, in Portuguese. Install with
Node 18+ — no Go required:

```bash
npm install -g freecode
freecode          # app window
freecode cli      # terminal agent
```

On first run it downloads the official ~5 MB binary from the GitHub release,
verifies its SHA-256 against a checksum embedded in this package, and caches
it in `~/.freecode/bin/v1.7.1-beta/`. Windows x64, Linux x64 and macOS (Apple Silicon + Intel). MIT licensed.
Source: https://github.com/nickgamerthebest-eng/freecode
