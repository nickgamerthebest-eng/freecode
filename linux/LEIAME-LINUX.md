# FreeCode no Linux 🐧

Agente de código com IA grátis: 25 modelos free sem chave, Empresa 3D,
Projeto v2 multi-modelo, Modo Call, IDE, conectores e loja de skills.
Tudo que tem no Windows e no celular, agora no Linux também.
Na v1.6.1, a Fábrica de Shorts conecta agentes externos instalados
no PC (Claude Code, Codex, OpenCode, Gemini CLI, Aider, Muse Code
ou personalizado) por etapa do Short, com aprovação antes de rodar
comando e fallback Infinity/free declarado.

## Jeito rápido (sem instalar nada)

```bash
tar xzf FreeCode-v1.7.2-beta-linux-amd64.tar.gz
cd FreeCode-v1.7.2-beta-linux-amd64
./freecode
```

Abre a janela do app. Fechou a janela, encerrou.
`./freecode cli` abre no terminal, `./freecode --browser` força o navegador,
`./freecode version` mostra a versão.

## Instalar pro seu usuário (sem sudo, recomendado)

Dentro da pasta extraída:

```bash
./install.sh
```

Isso coloca o binário em `~/.local/bin/freecode`, o atalho **FreeCode**
no menu de aplicativos e o ícone. Desinstalar: `./uninstall.sh`
(seus dados em `~/.freecode` ficam; apague com `rm -rf ~/.freecode`).

Se `~/.local/bin` ainda não estiver no seu PATH, o instalador avisa e
mostra a linha exata pro seu shell (bash/zsh: `export PATH="$HOME/.local/bin:$PATH"`
no `~/.bashrc`/`~/.zshrc`; fish: `fish_add_path ~/.local/bin`). Depois disso,
`freecode`, `freecode cli` e `freecode version` funcionam em qualquer terminal.

## Via npm (Node 18+, sem Go)

```bash
npm install -g freecode
freecode
```

Ou sem instalar: `npx freecode`. Na primeira vez o comando baixa o binário
oficial (~5 MB) da release no GitHub, confere o SHA-256 e guarda em
`~/.freecode/bin/v1.7.2-beta/`; depois reaproveita o cache.
`freecode --atualizar` baixa de novo.

## Ubuntu / Debian (.deb)

```bash
sudo apt install ./freecode_1.7.2-beta_amd64.deb
```

Instala em `/usr/local/bin/freecode` com atalho no menu e ícone.
Desinstalar: `sudo apt remove freecode`.

## Fedora / Arch

Use o `.tar.gz` + `./install.sh` acima — funciona igual, sem sudo.
Não há `.rpm`/pacote do AUR ainda (é o próximo passo, junto com AppImage).

## Janela do app

No Linux a janela própria usa o modo app de um navegador Chromium
instalado (Chrome, Chromium, Brave, Edge ou Vivaldi): janela limpa,
sem barra de endereço, perfil separado em `~/.freecode/browser-profile`.
Sem nenhum deles, abre no navegador padrão e avisa — funciona igual,
só fica dentro do navegador. Pra forçar um navegador específico:
`FREECODE_BROWSER=brave-browser ./freecode`.

Instalar o Chromium se quiser a janela:
Ubuntu/Debian `sudo apt install chromium-browser` (ou o Chrome oficial),
Fedora `sudo dnf install chromium`, Arch `sudo pacman -S chromium`.

## Segundo plano (daemon)

A IA continua trabalhando com a janela fechada, igual no Windows.
Ligar/desligar e "iniciar com o sistema" ficam nas Configurações do app
(cria `~/.config/autostart/freecode-daemon.desktop`, sem sudo).
Quem prefere systemd: tem um `freecode-daemon.service` pronto no pacote
(instruções dentro do arquivo). Controlar na mão:
`freecode daemon start|status|stop`.

## Onde ficam seus dados

Tudo em `~/.freecode/` (config, chaves com permissão 0600, perfis,
memória, skills suas em `~/.freecode/skills/`). É a mesma pasta do
Windows — dá pra copiar de um sistema pro outro.
`FREECODE_HOME=/outra/pasta ./freecode` muda o lugar.

## Limites honestos

- Binário **amd64** (PC comum). ARM (Raspberry Pi, Asahi) ainda não.
- Sem assinatura digital: alguns sistemas pedem confirmação na primeira
  execução. Se o arquivo vier sem permissão: `chmod +x freecode`.
- Janela própria depende de navegador Chromium (acima); sem ele, navegador.
- Voz usa o reconhecimento do navegador; qualidade varia por navegador.
- Notificações usam `notify-send` se existir (pacote `libnotify-bin`
  no Ubuntu/Debian); sem ele, o app só não mostra toast.
- Atualização automática ainda não tem fonte pública oficial no Linux:
  baixe a versão nova e rode o instalador de novo (dados preservados).
