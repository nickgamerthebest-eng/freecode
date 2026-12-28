# FreeCode no Mac 🍎 — v1.7.2-beta

Agente de código com IA grátis: 25 modelos free sem chave, Modo
Infinity, Modo Jogo (Roblox Studio + Blender), Modo Vídeo, IDE,
Empresa 3D e muito mais. Na v1.6.1, a Fábrica de Shorts conecta
agentes externos instalados no Mac (Claude Code, Codex, OpenCode,
Gemini CLI, Aider, Muse Code ou personalizado) por etapa do Short,
com aprovação antes de rodar comando e fallback Infinity/free
declarado. Agora também no macOS!

## Qual arquivo baixar?

- **Mac com chip Apple (M1, M2, M3, M4...)** →
  `FreeCode-v1.7.2-beta-mac-arm64.zip`
- **Mac Intel (mais antigo)** →
  `FreeCode-v1.7.2-beta-mac-amd64.zip`

Não sabe qual é o seu? Menu  (maçã) → **Sobre Este Mac**: se
aparecer "Chip Apple M...", é o **arm64**. Se aparecer "Processador
Intel", é o **amd64**.

## Como abrir (primeira vez)

1. Baixe o zip certo e clique duas vezes pra extrair.
2. Arraste **FreeCode.app** pra pasta **Aplicativos** (opcional, mas
   recomendado).
3. **Na primeira abertura**, o macOS vai avisar que o app é de um
   "desenvolvedor não identificado". Isso é esperado — veja a parte
   honesta abaixo. Pra abrir:
   - Clique com o **botão direito** (ou Ctrl + clique) no
     **FreeCode.app** → **Abrir** → **Abrir** de novo na janelinha.
   - Se mesmo assim bloquear: **Ajustes do Sistema → Privacidade e
     Segurança** → desça até a mensagem sobre o FreeCode → **Abrir
     Mesmo Assim**.
4. Pronto! Nas próximas vezes abre com clique normal, igual a
   qualquer app. Pode fixar no Dock (botão direito no ícone →
   Opções → Manter no Dock).

> **Parte honesta:** o FreeCode **não tem assinatura paga da Apple**
> (o programa de desenvolvedor custa US$ 99/ano), então o macOS
> mostra esse aviso na primeira vez — é o Gatekeeper sendo
> cuidadoso, não é vírus. O código é aberto (MIT) e você pode
> conferir tudo no GitHub. Se um dia houver assinatura, o aviso
> some.

## O que funciona no Mac

- **Janela própria do app** usando o modo app do Chrome/Brave/Edge/
  Vivaldi/Chromium instalado, com perfil separado. Se você só tiver
  o Safari, o FreeCode abre nele avisando (funciona igual, só fica
  com a barra de endereço).
- **Terminal**: dentro do zip também dá pra usar pelo Terminal —
  `FreeCode.app/Contents/MacOS/freecode cli` (agente no terminal),
  `version`, `help`, `mcp list`. Ou instale pelo npm:
  `npm install -g freecode` e digite `freecode` (precisa Node 18+;
  baixa o binário certo do seu Mac conferindo SHA-256).
- **Modo Jogo**: Roblox Studio do Mac é detectado em
  `/Applications/RobloxStudio.app` (MCP oficial), e o Blender em
  `/Applications/Blender.app` — mesmo passo a passo guiado do
  Windows.
- **Modo Vídeo**: vídeos saem em `~/Movies/FreeCode` (pasta Filmes).
  O ffmpeg instala guiado com `brew install ffmpeg` (precisa do
  Homebrew — https://brew.sh). A narração usa a voz do próprio
  macOS (`say`) sem instalar nada, ou a voz neural se tiver `uv`.
- **Notificações** do sistema, **segundo plano** com autostart via
  LaunchAgent, e dados em `~/.freecode` (mesma pasta dos outros
  sistemas).

## Dicas e limites honestos

- Fechar a janela do app encerra o FreeCode. Se a janela foi aberta
  reaproveitando um Chrome já aberto, o servidor pode continuar no
  ar: pra encerrar de vez, feche pelo Monitor de Atividade ou rode
  `pkill freecode` no Terminal.
- Ferramentas que o FreeCode procura (ffmpeg, node/npx, uvx, git)
  são achadas também nos lugares do Homebrew (`/opt/homebrew/bin`
  no Apple Silicon, `/usr/local/bin` no Intel), mesmo abrindo pelo
  Finder.
- Esta é a **primeira versão pra Mac**: foi compilada e conferida
  (estrutura do .app, ícone, permissões), mas a validação final é
  num Mac de verdade. Achou bug? Conta no Discord Best Code que a
  gente corrige.

## Desinstalar

Arraste o **FreeCode.app** pra Lixeira. Se quiser apagar também os
dados/configurações, apague a pasta `~/.freecode` (no Finder:
Ir → Ir para a Pasta… → digite `~/.freecode`).
