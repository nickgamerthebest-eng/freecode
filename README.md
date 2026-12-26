# FreeCode

**Agente de código com IA grátis e praticamente infinita** — IDE, equipes de agentes, conectores e modelos free prontos, sem pagar assinatura. Para **Windows, Android e Linux**.

[![Licença: MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-white.svg)](LICENSE)
[![Versão](https://img.shields.io/badge/vers%C3%A3o-v1.1.0--beta-black.svg)](https://github.com/nickgamerthebest-eng/freecode/releases)
[![Downloads](https://img.shields.io/github/downloads/nickgamerthebest-eng/freecode/total?color=black)](https://github.com/nickgamerthebest-eng/freecode/releases)
[![Estrelas](https://img.shields.io/github/stars/nickgamerthebest-eng/freecode?color=white)](https://github.com/nickgamerthebest-eng/freecode/stargazers)

> **EN summary:** FreeCode is a free, open-source AI coding agent and IDE for Windows, Android and Linux. It ships with 20 ready-to-use free models (no API key), multi-agent teams (Empresa 3D building modeled in Blender, and Projeto v2), one-click publishing (GitHub Pages/Vercel/Netlify), phone approval alerts, Spec mode, single-file backup, visual before/after tests, an easy MCP store (13 servers incl. REA and GhidraMCP, first-run picker), an npm launcher (`npx freecode`, no Go needed) and a professional desktop UI, a voice-call mode, 25 connectors (Gmail, Drive, Notion, Discord…), a skills store, background work and an OpenAI-compatible local gateway. Interface in Portuguese. MIT licensed.

⭐ **Se o FreeCode te ajudou, deixa uma estrela no repositório** — é o que faz mais gente descobrir o projeto!

## Baixar

Na [Release mais recente](https://github.com/nickgamerthebest-eng/freecode/releases):

- **Terminal (Node 18+, sem Go):** `npx freecode` ou `npm install -g freecode` — na primeira vez baixa o binário oficial desta release conferindo SHA-256 (publicação no npm em andamento; pacote em [`npm/`](npm/)).
- **Windows:** `FreeCode-v1.1.0-beta.zip` — descompacte e abra o `FreeCode.exe` (janela própria, sem navegador). Pode aparecer aviso do SmartScreen porque o app ainda não tem assinatura digital.
- **Android:** `FreeCode-android-beta.apk` — instalação manual (sideload), Android 7+.
- **Linux (amd64):** `FreeCode-v1.1.0-beta-linux-amd64.tar.gz` para qualquer distro (extraia e rode `./install.sh`, sem sudo, com atalho e ícone no menu) ou `freecode_1.1.0-beta_amd64.deb` para Ubuntu/Debian (`sudo apt install ./freecode_1.1.0-beta_amd64.deb`). Detalhes em [`linux/LEIAME-LINUX.md`](linux/LEIAME-LINUX.md).

## Novidades da v1.1

- 🔌 **Loja de MCPs** — 13 servidores com comandos oficiais (REA, GhidraMCP, arquivos, GitHub, Playwright, Chrome DevTools, memória, pensamento sequencial, fetch, git, SQLite, Brave Search e Roblox Studio oficial): descrição em português, comando exato que vai rodar, fonte oficial, requisitos conferidos no seu PC e instalar/ativar/desativar/remover/testar em 1 clique, sempre com a sua confirmação. Personalizado: cole um comando ou JSON de outro cliente (ou importe o arquivo), com prévia validada. `/mcps` no chat, `freecode mcp list|add|remove|test` no terminal.
- 🎁 **Primeira abertura pergunta** — "Quer já vir com algum MCP?": **Nenhum / REA / Ghidra / REA + Ghidra** e os outros do catálogo marcáveis. Se faltar requisito (Node 22+, uv, JDK 21+, Ghidra 12.1.x com a extensão), fica configurado com o guia do que falta, sem travar. Engenharia reversa só em software seu ou autorizado.
- ⌨️ **Terminal via Node, sem Go** — pacote npm `freecode` ([`npm/`](npm/)): `npm install -g freecode` ou `npx freecode`, e digitar `freecode` abre. Na primeira vez baixa o binário certo da release oficial do GitHub conferindo SHA-256, com cache local. Os instaladores Windows/Linux também deixam `freecode` no PATH.
- ✨ **Visual profissional no desktop** — animações suaves e discretas (transição de tela, entrada escalonada de cartões/mensagens, hover/press refinados, foco de teclado visível), respeitando o interruptor de animações e o "reduzir animações" do sistema. A arvorezinha pixelada saiu do PC e continua no celular. 🌲
- 🐛 **Texto longo corrigido** — contador de caracteres, caixa que rola sem esconder o botão e texto gigante (mais de 120 mil caracteres) vira arquivo anexo sozinho, sem travar calado.
- 📱 No celular, aba MCPs com o catálogo e o status dos MCPs do PC pareado (MCP de verdade roda no PC).

## Novidades da v1.0

- 🚀 **Publicar em 1 clique** — site pronto vira link no ar no GitHub Pages, Vercel ou Netlify, com prévia do que vai subir, segredos (`.env`, chaves) fora por padrão, histórico e republicação.
- 📱 **Aviso no celular** — tarefa do PC terminou ou pede aprovação? A caixa "Precisa de você" sincroniza no APK, com diff resumido, e você aprova ou recusa de lá, com notificação local.
- 📋 **Modo Spec** — você descreve a ideia, a IA monta a spec completa, você aprova seção por seção e só então ela codifica seguindo o plano (`SPEC.md` no projeto).
- 💾 **Backup/exportar tudo** — um arquivo único com conta, projetos, memória, configurações e conversas. Segredos fora por padrão; com segredo, só cifrado com senha.
- 📸 **Teste visual** — print antes/depois da página, lado a lado, com % de diferença.

## O que ele faz

- **20 modelos free prontos, sem chave** (Free-Models) com fallback automático e nome do modelo + provedor sempre visíveis. Conectou uma chave grátis de provedor em Configurações → API Keys? Ele aparece no seletor com os modelos dele.
- **Empresa 3D** — prédio colorido com bonecos chibi modelados no Blender (script em [`blender/criar-modelos.py`](blender/criar-modelos.py)): equipe de subagentes (líder, programador, designer, pesquisador, testador) trabalhando, andando e subindo de elevador, com aprovações ação por ação.
- **Modo Projeto v2** — você escolhe 2 ou mais pastas e o modelo de cada uma; eles conversam entre si pra se ajudar, vários modelos podem dividir a mesma pasta com trava por arquivo, e a integração final passa pela sua aprovação.
- **No celular a IA gera os arquivos de verdade** — projeto com pastas, explorador e editor, aprovação com diff, preview ao vivo, documento/planilha/imagem/som, zip, compartilhar, importar e enviar pro PC.
- **Modo Call** — ligação por voz com a IA: escolhe a voz, conversa mãos livres, fala "adiciona na memória" que ela guarda, e ao desligar ela já começa a fazer o combinado.
- **IDE completa** — editor com autocompletar, definição/referências/renomear, explorador, terminal, Git, Live Preview com Modo Design, Ctrl+I pra IA editar o trecho.
- **Agent Canvas** — quadro visual de fluxos multi-agente com revisão, condição e aprovação humana.
- **25 conectores** — Gmail, Drive, Agenda, Docs, Planilhas, GitHub, Notion, Discord, Telegram, YouTube, Spotify e mais, com permissão só-leitura ou leitura+ação aprovada.
- **Loja de skills e assistentes** — 81 itens pra instalar com 1 clique e compartilhar pacotes com a comunidade; 46 assistentes especialistas e 11 equipes prontas.
- **Login local ou com Google**, perfis separados, cofre de senhas e memória do projeto com busca semântica.
- **Segundo plano** — fechou a janela, a IA continua trabalhando; ao voltar, a caixa "Precisa de você" mostra o resultado e o que espera aprovação.
- **Best-of-N, gateway local OpenAI-compatível, pesquisa na internet com fontes citadas**, banco de dados, aplicativos embutidos e atualização automática.
- **Capricho visual** — interface branco/preto/cinza profissional, com fontes embutidas, animações suaves e pontinhos de "pensando" animados (no celular, a arvorezinha pixelada continua em cima da caixa de texto 🌲).
- **Segurança em primeiro lugar:** escrita, comando e ação em conector pedem aprovação; diff visual e checkpoint/`/undo` em tudo; chaves só nas Configurações; Plan + `/start` pra planejar antes de executar.

## A parte honesta sobre "praticamente infinita"

Os modelos free têm limites por rede (por minuto/hora/dia, dependendo do provedor). O FreeCode soma 20 modelos prontos + fallback automático + provedores com chave grátis que você conectar + Ollama local, então na prática dura muito — mas não é infinito de verdade, e a gente não finge que é. Ilimitado mesmo é modelo local no seu PC.

Outros limites declarados: publicar, aviso no celular e MCPs REA/Ghidra foram testados com simulações (o uso real no seu PC é a confirmação final); sem servidor push, aviso fora da mesma rede sincroniza ao abrir o app; o pacote npm depende da release deste repositório e a publicação no npm está em andamento; login Google usa o seu próprio Client ID gratuito do Google Cloud; Linux por enquanto só amd64; app sem assinatura digital (SmartScreen no Windows, sideload no Android).

## Compilar do fonte

Requer Go recente.

```bash
go build -o freecode .
./freecode            # abre a interface
./freecode cli        # modo terminal
```

Windows: `build.ps1` · Linux: `linux/build-linux.sh` · Android: veja `android/README.md`.

> Os binários de imagem/modelo (logo, ícones, fontes, modelos 3D `.glb`/`.blend`) não estão neste repositório porque o push é só de texto; eles vão dentro do zip/APK/pacotes da Release. Sem eles o app compila e funciona, só sem esses enfeites embutidos. O script do Blender que gera os modelos está em `blender/`.

## Comunidade

- 🎬 Canal **Instala Aí** (tutoriais de IA grátis): https://www.youtube.com/@Instala-Ai-Tutoriais
- 💬 Discord da comunidade: https://discord.gg/EV8SCNb4aD
- 🔎 **Vê Aí** — descubra centenas de IAs grátis: https://nickgamerthebest-eng.github.io/ve-ai/

## Contribuir

Issues e pull requests são bem-vindos! Veja [CONTRIBUTING.md](CONTRIBUTING.md). Achou um problema de segurança? Veja [SECURITY.md](SECURITY.md).

## Licença

[MIT](LICENSE) © 2026 Nick (Instala Aí)
