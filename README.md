# FreeCode

**Agente de código com IA grátis e praticamente infinita** — IDE, equipes de agentes, conectores e modelos free prontos, sem pagar assinatura.

[![Licença: MIT](https://img.shields.io/badge/licen%C3%A7a-MIT-white.svg)](LICENSE)
[![Versão](https://img.shields.io/badge/vers%C3%A3o-v0.9.1--beta-black.svg)](https://github.com/nickgamerthebest-eng/freecode/releases)
[![Downloads](https://img.shields.io/github/downloads/nickgamerthebest-eng/freecode/total?color=black)](https://github.com/nickgamerthebest-eng/freecode/releases)
[![Estrelas](https://img.shields.io/github/stars/nickgamerthebest-eng/freecode?color=white)](https://github.com/nickgamerthebest-eng/freecode/stargazers)

> **EN summary:** FreeCode is a free, open-source AI coding agent and IDE for Windows and Android. It ships with 20 ready-to-use free models (no API key), multi-agent teams (Empresa 3D and Projeto v2), a voice-call mode, 25 connectors (Gmail, Drive, Notion, Discord…), a skills store, background work and an OpenAI-compatible local gateway. Interface in Portuguese. MIT licensed.

⭐ **Se o FreeCode te ajudou, deixa uma estrela no repositório** — é o que faz mais gente descobrir o projeto!

## Baixar

Na [Release mais recente](https://github.com/nickgamerthebest-eng/freecode/releases):

- **Windows:** `FreeCode-v0.9.1-beta.zip` — descompacte e abra o `FreeCode.exe` (janela própria, sem navegador). Pode aparecer aviso do SmartScreen porque o app ainda não tem assinatura digital.
- **Android:** `FreeCode-android-beta.apk` — instalação manual (sideload), Android 7+.

## O que ele faz

- **20 modelos free prontos, sem chave** (Free-Models) com fallback automático. Conectou uma chave grátis de provedor? Ele aparece no seletor com os modelos dele.
- **Empresa 3D** — equipe de subagentes (líder, programador, designer, pesquisador, testador) trabalhando num escritório 3D, com aprovações ação por ação.
- **Modo Projeto v2** — você escolhe 2 ou mais pastas e o modelo de cada uma; cada modelo trabalha na sua pasta e eles conversam entre si pra se ajudar, com integração final aprovada por você.
- **Modo Call** — ligação por voz com a IA: escolhe a voz, conversa mãos livres, fala "adiciona na memória" que ela guarda, e ao desligar ela já começa a fazer o combinado.
- **IDE completa** — editor com IntelliSense, explorador, terminal, Git, Live Preview com Modo Design, Ctrl+I pra IA editar o trecho.
- **Agent Canvas** — quadro visual de fluxos multi-agente com revisão, condição e aprovação humana.
- **25 conectores** — Gmail, Drive, Agenda, Docs, Planilhas, GitHub, Notion, Discord, Telegram, YouTube, Spotify e mais, com permissão só-leitura ou leitura+ação aprovada.
- **Loja de skills e assistentes** — 81 itens pra instalar com 1 clique e compartilhar pacotes com a comunidade.
- **46 assistentes especialistas e 11 equipes prontas**, memória do projeto com busca semântica, tarefas e rotinas.
- **Login local ou com Google**, perfis separados e cofre de senhas.
- **Segundo plano** — fechou a janela, a IA continua trabalhando; ao voltar, a caixa "Precisa de você" mostra o resultado e o que espera aprovação.
- **Best-of-N** — vários modelos tentam a mesma tarefa, um juiz compara e você aprova o vencedor.
- **Gateway local** OpenAI-compatível pra outros programas usarem os modelos grátis do FreeCode.
- **Pesquisa na internet com fontes citadas**, banco de dados, aplicativos embutidos (conversor, monitor, SSH, correio), temas branco e preto, atualização automática.
- **Segurança em primeiro lugar:** escrita, comando e ação em conector pedem aprovação; diff visual e checkpoint/`/undo` em tudo; chaves só nas Configurações; Plan + `/start` pra planejar antes de executar.

## A parte honesta sobre "praticamente infinita"

Os modelos free têm limites por rede (por minuto/hora/dia, dependendo do provedor). O FreeCode soma 20 modelos prontos + fallback automático + provedores com chave grátis que você conectar + Ollama local, então na prática dura muito — mas não é infinito de verdade, e a gente não finge que é. Ilimitado mesmo é modelo local no seu PC.

## Compilar do fonte

Requer Go recente.

```bash
go build -o freecode .
./freecode            # abre a interface
./freecode cli        # modo terminal
```

Windows: `build.ps1` · Linux/macOS: `build.sh` · Android: veja `android/README.md`.

> As imagens da logo/ícones binários não estão neste repositório (o push é só de texto); elas vão dentro do zip/APK da Release. Sem elas o app compila e funciona, só sem a logo embutida.

## Comunidade

- 🎬 Canal **Instala Aí** (tutoriais de IA grátis): https://www.youtube.com/@Instala-Ai-Tutoriais
- 💬 Discord da comunidade: https://discord.gg/EV8SCNb4aD
- 🔎 **Vê Aí** — descubra centenas de IAs grátis: https://nickgamerthebest-eng.github.io/ve-ai/

## Contribuir

Issues e pull requests são bem-vindos! Veja [CONTRIBUTING.md](CONTRIBUTING.md). Achou um problema de segurança? Veja [SECURITY.md](SECURITY.md).

## Licença

[MIT](LICENSE) © 2026 Nick (Instala Aí)
