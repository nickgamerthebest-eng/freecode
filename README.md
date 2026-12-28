# FreeCode — v1.7.2-beta

![FreeCode](assets/logo-banner.png)

Agente de código gratuito: já vem com **25 Free-Models prontos pra
usar sem chave** (Pollinations, Kilo Gateway e OVHcloud), catálogo de
95 modelos em 16 provedores,
aceita sua própria API key, tem modos de esforço (low → max), modo
Build/Plan com `/start`, comandos slash, conversas na lateral, voz,
MCP e modo CLI — visual só branco, preto e cinza, animações clean, ícones
SVG e **setup sem login obrigatório** (conta local opcional na v0.7).

**Correções da v1.7.2-beta:** **Fábrica de Shorts no Windows** — a
legenda palavra por palavra não quebra mais com "Invalid argument"
(o filtro do ffmpeg agora vai por arquivo, coordenadas em pixels e
escape completo de acento/pontuação/%); **detecção do ffmpeg sem
reabrir o app** (procura a cada uso nas pastas do winget/scoop/choco
e tem botão **Procurar ffmpeg.exe**); erro do ffmpeg em português
simples, com o detalhe técnico atrás de "ver detalhe". Inclui as
correções da v1.7.1: tela inicial reorganizada e MCP sem abrir
janelas de CMD no Windows.

**Novidades da v1.7 (Melhorar prompt, Subagentes, Pesquisa
2.0, Modo Code e gaps ✨):** **Prompt Enhancer** — botão na caixa de
mensagem ou `/melhorar`: ideia simples vira prompt completo
(objetivo, contexto real do projeto, requisitos, restrições,
formato de saída, critérios de pronto), com **antes/depois**,
níveis rápido/detalhado e **você edita/aprova antes de enviar**;
também na Fábrica de Shorts. Modelo free/Infinity quando responde,
**template offline declarado** quando não. **Subagentes de
verdade** (`/subagentes`): o principal delega pra subagentes
**paralelos com contexto próprio** (pesquisar, revisar, testar,
documentar, programar, planejar, design + **personalizado** com
nome/instrução/modelo), painel mostrando cada um (espelha no Show
de Agentes), só o **resumo volta** sem poluir a conversa, limite
de paralelismo configurável (1-5), cancelar um ou todos e
**aprovações nunca puladas**. **Pesquisa profunda 2.0**:
pesquisadores paralelos, mais fontes (até 16 no profundo),
**fontes que discordam** mostradas lado a lado e **citações
clicáveis** no relatório. **Modo Code** (`/code`): editor de
verdade preto/branco — árvore do projeto, abas, destaque de
sintaxe, números de linha, busca no projeto, **autocomplete**
(sugestões do código + próxima edição por IA free com limite
declarado, Tab aceita), IA do lado pra explicar/corrigir/melhorar
a seleção com **diff e aprovação**, e **escolher a pasta do
projeto** (seletor do sistema quando der, caminho digitado senão,
recentes, troca sem fechar — chat, memória, Fábrica e subagentes
passam a usar a pasta nova). **Gaps**: `FREECODE.md` lido
automaticamente + editor (`/projeto`), **repo map**, **hooks**
antes/depois de editar/testar sempre com aprovação,
**automações locais** (horário, arquivo mudou, build falhou;
prompt vira missão do Agente 24h, comando espera aprovação na
caixa), **revisão de diff** com arquivo:linha (`/revisao`),
**sessões paralelas** sem misturar + exportar/importar arquivo
(`/sessoes`), **diagnósticos** LSP quando o servidor da linguagem
está instalado e básico declarado senão. Celular (APK
0.9.15-beta): abas leves **Melhorar** (template offline no
aparelho), **Subagentes**, **Code** e **Projeto** — rodar é no PC
pareado, o celular acompanha e edita leve.

**Antes, na v1.6.1-beta (Fábrica de Shorts com agentes externos
🤖🎬):** a Fábrica de Shorts do PC ganhou a tela **Agentes
conectados** — dá pra plugar os agentes de IA que você já tem
instalados no PC (**Claude Code, Codex, OpenCode, Gemini CLI,
Aider, Muse Code** ou um **personalizado**) pra trabalhar nas
etapas do Short. O FreeCode **detecta quem está instalado e a
versão**, mostra **guia de instalação** de quem falta e deixa
**escolher o agente de cada etapa** (ideia, roteiro, cenas, revisão
e título) ou deixar no **automático**. Antes de rodar qualquer
comando de agente externo, ele **pede sua aprovação** mostrando o
comando exato, com **timeout, botão cancelar e log** da execução.
Parte honesta: agente externo usa a **sua conta/limite daquele
serviço** (pode ser pago ou bater no limite dele) — se não tiver
nenhum instalado, ou um falhar, a Fábrica cai pro **Infinity/free**
do próprio FreeCode e **declara na tela** qual fonte escreveu cada
etapa, sem fingir. Celular (APK 0.9.12-beta): a aba leve **Fábrica**
ganha a seção **Agentes conectados**, mostrando o status dos
agentes do PC pareado — os agentes **rodam no PC**, o celular só
acompanha.

**Antes, na v1.6.0-beta (Memória, Pesquisa, Seguro, Agente 24h e
/Game):** cinco recursos novos, interface preto/branco/cinza.
🧠 **Memória do projeto** (sidebar ou `/memoria`): lembra entre
sessões — decisões, erros corrigidos, preferências, arquivos
importantes e tentativas — por projeto **e** memória geral do
usuário, com busca, editar/apagar e importar/exportar JSON. A IA usa
automaticamente e cita `[memória: título]`; **segredo nunca é
guardado** (chave/token/senha são bloqueados). 🔍 **Pesquisa
profunda** (`/pesquisa`): pergunta → plano → busca em várias fontes →
lê as páginas → **relatório com fontes citadas** salvo em
`pesquisas/` no projeto, progresso ao vivo, cancelar e profundidade
rápido/normal/profundo; sem fonte, declara que não achou.
🛡️ **Modo Seguro** (`/seguro`): roda código/comando suspeito em
pasta isolada, ambiente sem suas chaves, **rede desligada por
padrão**, limite de tempo/memória e relatório do que tentou fazer —
parte honesta: isolamento por pasta/processo **não é máquina
virtual**. 🤖 **Agente 24h** (`/agente24`): missão longa rodando
sozinha no daemon (continua com a janela fechada), fila,
pausa/retoma/cancela, aviso ao terminar e **relatório final com
diff**; aprovações **nunca são puladas** (espera você na caixa
"Precisa de você") e limite free pausa a missão com aviso.
🎮 **/Game** (`/game`): manda o jogo em **qualquer formato** —
Roblox `.rbxl/.rbxlx`, web/HTML/JS, zip, Godot, Unity, GameMaker,
exe/APK, pasta de código — e o FreeCode testa de verdade onde dá
(parse, referências, sintaxe, servidor local) e declara honestamente
o que foi só inspeção, com erros arquivo:linha e botão de corrigir
com IA (aprovação/diff). Celular (APK 0.9.11-beta) ganha abas leves
**Pesquisa, Seguro, Agente 24h e Game** pra acompanhar o PC pareado.

**Antes, na v1.5.0-beta (Fábrica de Shorts 🎬):** a Fábrica de
Shorts entrou no FreeCode, **toda em preto e branco** (sidebar, tela
inicial ou `/fabrica`) — interface só preto/branco/cinza, o vídeo
gerado sai colorido. **Criar**: os 5 modos das skills de vídeo
(Historinha animada, Cartoon curto com twist, Minecraft parkour
fato, Tutorial IA e Short livre) + **skills importadas** (pasta ou
zip com `SKILL.md` vira modo novo, ativar/desativar/testar com
prévia), tema, roteiro seu ou escrito pela **IA do FreeCode
(Infinity/free primeiro**, fontes free diretas de reserva, template
offline por último — fonte sempre declarada), 1 Short ou **3
variações na fila**. **Meus Shorts**: progresso, prévia leve, baixar
MP4 ou **pacote manual** (MP4 + thumbnail + título/descrição/tags),
**compilar selecionados em vídeo longo** (técnica de somar horas) e
publicar. **YouTube**: conectar pelo OAuth oficial do Google com
credenciais do seu projeto (guardadas só neste PC), publicar ou
**agendar** — ou pacote manual sem conectar. **Painel Minhas
coisas**: Instala Aí, Historias Paranormais, Discord, GitHub e Vê Aí
com dados públicos reais, fonte e hora; o que não der pra ler vira
"não consegui conferir", sem número inventado. Dados em
`~/.freecode/fabrica-shorts/`. Renderizar precisa do ffmpeg neste PC
(cenas 2D por código, narração TTS quando der, legenda palavra por
palavra, música sintetizada livre). O **Modo Vídeo antigo continua**
(`/video`, editar vídeo existente), com botão dentro da Fábrica.
Celular (APK 0.9.10-beta) ganha aba leve **Fábrica** (`/fabrica`):
ideias, roteiros, painel leve e fila do PC pareado — renderizar é
no PC, o celular não renderiza.

**Antes, na v1.4.0-beta (Show de Agentes 🎭):** tela nova
(sidebar, tela inicial ou `/show`) com um **palco 2D** — nada de 3D —
onde **todas as IAs conectadas trabalham juntas**: personagens 2D nas
mesas, balão mostrando o que cada IA está fazendo agora
("planejando...", "escrevendo o código...", "revisando..."),
animações suaves (digitando, pensando com pontinhos, comemoração ao
terminar, aviso no erro), setas 2D de quem passa tarefa pra quem,
barra de progresso e linha do tempo da missão. Três modos:
**Equipe** (um planeja, divide, cada IA faz uma parte em paralelo,
um revisa e junta com crédito de cada parte), **Debate** (propõe,
critica/melhora em rodadas, votação escolhe a melhor) e **Corrida**
(todas resolvem ao mesmo tempo, lado a lado, você escolhe a
vencedora). Sem chave funciona com os 25 modelos free; cada chave
grátis conectada (Cloudflare incluso) entra como mais agentes.
Limite de agentes simultâneos configurável pra segurar o rate limit,
cancelar tudo, pausar agente, resultado final com **aplicar arquivos
só com sua aprovação** (checkpoint pra desfazer) e exportar relatório
da missão. Parte honesta: free tem limite — missão com muitos
agentes gasta cota de várias fontes ao mesmo tempo. Celular
(APK 0.9.9-beta) acompanha o Show do PC pareado em tela leve.
E tem aba **Apoiadores** (sidebar ou `/apoiadores`): cartões de
quem dá dica e testa, com foto, @username, selo e as dicas que
viraram recurso — primeiro apoiador: **noxx** (@loiringg), ideia do
Modo Infinity e relato dos bugs da v1.2.2. Quer aparecer? Manda
dica no Discord Best Code.

**Antes, na v1.3.2-beta (versão Mac 🍎 + ícones novos):** conjunto
de ícones redesenhado inteiro (120 ícones SVG estilo Lucide, gamepad
de verdade no Modo Jogo, claquete no Fazer vídeo) e FreeCode rodando
no **macOS** (Apple Silicon e Intel, FreeCode.app + LEIAME-MAC;
sem assinatura paga da Apple, primeira abertura é botão direito →
Abrir).

**Novidades da v1.3.1-beta (mais animações):** entrada suave de
telas/abas (fade + subir), indicador ativo deslizando na barra
lateral, cartões entrando escalonados e elevando no hover
(Infinity, Fazer jogo, Fazer vídeo, MCPs, loja), botão enviar
pulsando quando tem texto, ripple discreto nos botões, mensagens
entrando suaves, pontinhos pensando em onda (continuam pontinhos),
cursor do streaming com brilho, modais/aprovações abrindo com mola,
toasts deslizando, logo F respirando com brilho discreto, fundo
vivo bem sutil, barras/medidor Infinity com brilho correndo e
números contando. Só transform/opacity (sem travar, teto nos
escalonados), respeita "reduzir animações" do sistema e o
interruptor em Configurações → Aparência → Animações. Celular
(APK 0.9.7-beta) ganha as versões leves: entrada de tela/cartões,
enviar pulsando e logo respirando.

**Novidades da v1.3.0-beta (Modo Jogo + Modo Vídeo):**
- **Fazer jogo**: assistente guiado de 1 clique pra conectar o
  **Roblox Studio** (MCP oficial embutido: Assistant → ⋯ → Manage MCP
  Servers → "Enable Studio as MCP server") e o **Blender** (agora na
  loja de MCPs: MCP for Blender, `uvx mcp-for-blender` + addon guiado).
  Detecta instalado/aberto/ponte ligada, erros em português simples
  com "como resolver", selo verde Conectado com as ferramentas, e
  prompts prontos (bloco de pontos, moedas, obby, loja, espada low
  poly). Tela junta os dois com checklist do primeiro jogo. `/jogo`.
- **Fazer vídeo**: Short vertical 9:16, tutorial horizontal 16:9
  (+thumbnail), historinha animada e editar vídeo existente
  (cortar/juntar/legendar/converter) — pipeline local com ffmpeg
  (instalação guiada com aprovação), narração TTS (voz neural
  edge-tts via uvx quando der; senão espeak do sistema; senão só
  legenda, sempre declarado), legenda palavra por palavra do
  roteiro, prévia no app, progresso com cancelamento, saída em
  `~/Videos/FreeCode`. Parte honesta: gerador guiado por código,
  não editor visual completo. `/video`.
- Celular: abas Jogo e Vídeo leves — conexão e renderização rodam
  no PC pareado, status quando pareado (APK 0.9.6-beta).

**Correções da v1.2.3-beta (teste completo como usuário):**
`freecode help`/`--help`/`-h` agora mostra a ajuda e sai (antes abria o
servidor e travava); subcomando desconhecido dá erro claro com a ajuda.
Empresa não abre mais dizendo "Equipe terminou: 0/4" sem ter rodado, o
setup fala do Infinity (automático) em vez do Pollinations, spec gerada
com menos de 6 seções avisa quais faltam e o rodapé da barra lateral não
é mais translúcido sobre os itens ao rolar.

**Correções da v1.2.2-beta (bugs reportados pelo noxx no Discord):**
o chip do modelo Infinity não invade mais o chip de esforço (sem
"Infinity (automático) · Infinity · medium" sobreposto; nome trunca
com elegância em janela estreita e o nome inteiro fica no tooltip) e
a barra lateral agora rola de verdade (os 27 itens não cabiam em
janela baixa e o rodapé sumia), colapsa pelo botão e redimensiona
arrastando a borda (duplo clique volta ao padrão).

**Correção da v1.2.1-beta:** a logo do FreeCode continua sendo o
símbolo "F" futurista de antes em tudo (app, ícone, instalador e
celular). Todo o resto da v1.2 Infinity segue igual.

**Novidades da v1.2.0-beta (Infinity + Cloudflare embutida):**
- **Modo Infinity (automático)**: o gateway que soma todas as fontes
  grátis dentro do próprio FreeCode — os 25 Free-Models sem chave mais
  as chaves grátis que você conectar (NVIDIA, Gemini, Groq,
  OpenRouter, Cloudflare, Cohere, Z.AI, SambaNova). Bateu no limite
  (429) numa fonte, ele troca pra próxima sozinho, avisa quem assumiu
  e volta quando a cota resetar. Painel Infinity com medidor de
  fontes ativas, cota/reset por provedor e cooldown com hora de volta.
  Parte honesta: não é infinito literal, é a **soma de limites
  grátis** — com várias chaves, na prática quase nunca trava. A
  rotação é só entre as suas próprias chaves e os modelos sem chave,
  respeitando os termos de cada provedor.
- **Cloudflare já vem embutida**: nada de instalar programa extra
  (sem cloudflared/Wrangler). Workers AI com **10.000 Neurons
  grátis/dia** somando todos os modelos, reset às **00:00 UTC**; no
  plano Free, acima disso os pedidos falham até o reset (não cobra).
  Só criar a conta grátis e colar Account ID + token no assistente.
  AI Gateway opcional (cache de pedidos idênticos, logs, fallback)
  pelo campo Gateway ID — ajuda, mas **não torna nada ilimitado**.
- **Assistente de chaves grátis** em Configurações → API Keys: passo
  a passo em português pra pegar cada chave (link oficial, onde
  clicar, onde colar), testar e conectar na hora; chave nunca é
  reexibida. Cerebras entra rotulada como trial com cartão (US$ 5 por
  30 dias), não free permanente.
- **Mais modelos free**: 20 → **25 sem chave** (5 novos do Kilo
  testados respondendo: Solar Mini 4.5, Nemotron Nano Omni, Free
  Router, Beam Contributor, Glyph Cluster), organizados por força
  (Código / Rápido / Contexto grande / Geral) no seletor.
- Celular: Infinity leve com rotação/cooldown, medidor e Cloudflare
  conectável (APK 0.9.4-beta).

**Novidades da v1.1.0-beta (MCP fácil + terminal Node):**
- **Loja de MCPs**: catálogo com 13 servidores (REA, GhidraMCP,
  arquivos, GitHub, Playwright, Chrome DevTools, memória, pensamento
  sequencial, fetch, git, SQLite, Brave Search e Roblox Studio
  oficial), descrição em português, comando exato, fonte oficial,
  requisitos conferidos no seu PC e instalar/ativar/desativar/
  remover/testar em 1 clique — sempre mostrando o comando que vai
  rodar e pedindo sua confirmação. Personalizado: cole comando ou
  JSON de outro cliente (ou importe o arquivo), com prévia validada.
  `/mcps` no chat, `freecode mcp list|add|remove|test` no terminal.
- **Primeira abertura**: tela "Quer já vir com algum MCP?" com
  **Nenhum / REA / Ghidra / REA + Ghidra** e os outros do catálogo
  marcáveis. Se faltar requisito (Node 22+, uv, JDK 21+, Ghidra
  12.1.x com a extensão), fica configurado com o guia do que falta,
  sem travar. Engenharia reversa só em software seu/autorizado.
- **Terminal via Node, sem Go**: pacote npm `freecode` (nome livre
  conferido; publicação depende da conta npm do Nick — ver
  `npm/PUBLICAR.md`): `npm install -g freecode` ou `npx freecode`,
  e digitar `freecode` abre. Na primeira vez baixa o binário certo
  da release oficial do GitHub conferindo SHA-256, com cache local.
  Instaladores Windows/Linux também deixam `freecode` no PATH.
- Celular: aba MCPs com o catálogo e status dos MCPs do PC pareado
  (MCP de verdade roda no PC).
- **Visual profissional no desktop**: a arvorezinha saiu do PC
  (continua no celular), animações suaves e discretas (transição de
  tela, entrada escalonada de cartões/mensagens, hover/press
  refinados, foco de teclado visível), respeitando o interruptor de
  animações e o "reduzir animações" do sistema.

**Novidades da v1.0.0-beta (publicar, celular, spec, backup, visual):**
- **Publicar em 1 clique**: site estático vira link no ar via GitHub
  Pages (conta já conectada), Vercel ou Netlify (token seu, passo a
  passo de onde pegar, guardado só local). Prévia de arquivos/tamanho,
  segredo (`.env`, chave) nunca sobe, confirmação do que fica público,
  histórico e republicar atualiza. Sem conta: exporta zip pronto pra
  arrastar. `/publicar` no chat/CLI.
- **Aviso no celular**: tarefa que termina, falha ou pede aprovação
  aparece na caixa Precisa de você do celular pareado, com diff
  resumido e aprovar/recusar de lá; notificação local no Android.
  Limite honesto: sem servidor push, fora da rede/app fechado o aviso
  sincroniza ao abrir. PC mostra celular conectado e pendências.
- **Modo Spec**: descreva a ideia, a IA monta a spec completa
  (objetivo, telas, arquivos, passos, riscos, critérios), você edita
  e aprova seção por seção, e só depois ela codifica seguindo a spec
  com checklist de progresso em `SPEC.md`. Desvio pede aprovação.
  `/spec` no chat/CLI e no celular.
- **Backup/exportar tudo**: um arquivo único com conta, projetos,
  memória, configurações, skills e conversas (você escolhe). Segredos
  fora por padrão; incluir segredo exige senha e cifra o arquivo
  inteiro (AES-256-GCM). Importar mostra prévia, pede confirmação e
  guarda checkpoint do estado atual antes. `/backup`.
- **Teste visual antes/depois**: captura a página antes e depois da
  mudança (print real com Chrome/Chromium/Edge instalado), compara
  lado a lado com % de diferença, no cartão de aprovação e no
  histórico. A IA pode capturar sozinha com `visual_test`. `/visual`.

**Novidades da v0.9.7-beta (correção + auditoria):**
- **Nome do modelo sempre visível e inteiro** no chip do composer
  (com o provedor ao lado) e no rodapé — nada de nome cortado com
  "...", nem em janela estreita/celular. Trocar de modelo atualiza
  na hora; se o fallback responder, o app avisa quem respondeu.
- **Despedida animada da arvorezinha**: ao digitar ela balança,
  encolhe em passinhos de sprite descendo pra dentro da caixa,
  folhinhas pixeladas voam e o passarinho voa embora; ao apagar
  tudo ela volta crescendo com elástico. Respeita o interruptor de
  animações e `prefers-reduced-motion`.
- **Empresa sem crash**: corrigido vazamento de memória de vídeo
  (material/textura da telinha do PC recriados a cada sincronização
  e geometrias do prédio sem descarte), render mais leve
  (pixelRatio e sombras menores) e proteção nova — se a vista 3D
  falhar ou perder o contexto de vídeo, cai pro prédio em lista
  com aviso e o resto do app continua normal. No celular, erro
  numa aba mostra aviso na própria aba sem fechar o app.
- Auditoria completa do que foi pedido (Free-Models, Plan//start,
  slash/@, esforço, voz, MCP, permissões/diff/desfazer, equipe,
  GitHub, Empresa/Blender, IDE, Canvas, memória, rotinas, skills,
  navegador, conta/Google, daemon, conectores, banco, loja, Call,
  gateway, Projeto v2, branco/preto, pontinhos, fontes, arquivos
  no celular, árvore) conferida no app real.

**Novidades da v0.9.6-beta (arvorezinha pixelada em cima da textbox):**
- **A arvorezinha agora mora EM CIMA da caixa de texto**, sentada na
  borda superior, e virou **pixel art de verdade**: grade de pixels
  com tronco marrom, copa verde em tons pixelados, frutinhas coloridas
  e passarinho pixelado — pixel aparente, sem borrão. Balança em
  passinhos de sprite, com folhinha pixelada caindo.
- **Ao digitar, ela some** com folhinhas pixeladas voando. Vale pra
  colar texto, usar @/slash ou preencher por voz — qualquer conteúdo
  esconde. Apagou tudo (ou enviou), ela volta crescendo em cima da caixa.
- Desktop e celular (APK 0.8.2-beta) com a mesma arvorezinha.
  Respeita o interruptor de animações e `prefers-reduced-motion`
  e é decorativa (`aria-hidden`, sem roubar clique nem foco).

**Novidades da v0.9.4-beta (pontinhos animados + capricho visual):**
- **Os 3 pontinhos de "pensando" ganharam animação de verdade**:
  pulam em onda um depois do outro, crescem e achatam ao pousar,
  soltam bolhinhas que sobem, com uma patinha discreta balançando
  ao lado — no chat, na IDE, na equipe e no celular. Respeita o
  interruptor de animações e `prefers-reduced-motion`.
- **Fontes próprias embutidas** (sem CDN, ~82KB): display pros
  títulos, texto legível pro corpo e mono pra código/selos, com
  hierarquia e escala tipográfica consistentes.
- **Mais animações limpas**: entrada suave de telas e mensagens,
  popovers elásticos, micro-interações de clique, logo respirando,
  skeleton de carregamento — só transform/opacity.
- **Tudo mais organizado**: espaçamentos, raios e sombras de cartão
  padronizados, seções com respiro, estados vazios orientados e
  mobile sem overflow. Interface segue branco/preto/cinza fora da
  Empresa colorida.

**Novidades da v0.9.3-beta (prédio colorido + modelos do Blender):**
- **O prédio da Empresa e o entorno têm cor normal**: céu azul (ou
  entardecer no tema escuro), fachada creme com telhado terracota,
  salas e móveis coloridos, plantas verdes, rua com carros, árvores
  e nuvens. Os bonecos ganharam pele, cabelo e roupa coloridos por
  papel (Líder roxo, Programador azul, Designer rosa, Pesquisador
  verde-azulado, Testador laranja), bochecha rosa e tela do PC que
  muda de cor com o status — sempre com ícone/texto junto, nunca só
  cor. **O resto da interface continua branco/preto/cinza** (a tela
  de temas avisa da exceção), e o fallback 2D + Empresa do celular
  também ficaram coloridos.
- **Modelos 3D feitos no Blender**: o boneco chibi articulado
  (partes nomeadas com origem nas juntas, animado por código) e as
  peças do prédio (mesa com PC e cadeira, sofá, planta, balcão da
  recepção, mesa de reunião, cabine do elevador com portas, árvore
  e carro) foram modelados no Blender via script
  (`blender/criar-modelos.py`, .blend guardado em `blender/`) e
  exportados em GLB low-poly embutido no app
  (`web/models/boneco.glb` + `predio-pecas.glb`, ~0,5 MB no total,
  carregador GLB próprio sem CDN). Se o GLB falhar, a cena cai pros
  modelos por código sem quebrar nada.

**Novidades da v0.9.2-beta (Prédio FreeCode + bonecos fofos):**
- **A Empresa virou um prédio de escritório 3D de verdade** (corte
  lateral estilo casa de boneca, tudo branco/preto/cinza): térreo
  com recepção (balcão, sofás, plantas, quadro), um andar pra
  equipe, um andar pra cada Projeto v2 (salas separadas por pasta,
  com divisórias de vidro), um andar pro Canvas e o último andar
  com a sala de reunião/integração. Mesas com PC e monitor,
  cadeiras, quadros, plantas, janelas, luminárias, escada,
  **elevador de vidro** que busca quem espera e leva de andar em
  andar, letreiro FreeCode no teto, calçada e entrada com toldo.
- **Bonecos chibi bonitinhos**: cabeça grande, corpo pequeno e
  arredondado, olhos grandes e brilhantes que piscam, bochechas
  em cinza claro, sorriso que muda com o status, cabelos fofos
  variados (topete, coquinho, maria-chiquinha, chanelzinho,
  cachinhos, moicano) e acessório por papel — Líder de gravata
  borboleta e óculos redondos, Programador de fone de ouvido,
  Designer de boina e lacinho, Pesquisador de óculos e livro,
  Testador de bonezinho pra trás e prancheta. Roupa em tons de
  cinza com padrão por papel e crachá com nome/modelo.
- **Animações fofas e status real**: andar balançando braços e
  pernas, sentar e digitar, pensar com a mãozinha no queixo e
  pontinhos, acenar esperando aprovação, comemorar pulando de
  braços pra cima com coraçãozinho/estrelinha em cinza na sala
  de reunião, erro de cabeça baixa, conversar virando pro colega
  e soninho com "z" quando ocioso/pausado. Cada boneco é um
  agente de verdade (equipe, Projeto v2 ou Canvas): clicar nele
  ou no andar foca a câmera e abre detalhes/aprovações.
- **Câmera do prédio**: arrastar pra girar, roda do mouse ou
  pinça pra zoom, barra de vistas (Prédio, Recepção, cada andar,
  Reunião, Dentro da sala) e duplo clique pra entrar na sala.
  Respeita o liga/desliga de animações e o `prefers-reduced-motion`;
  sem WebGL, cai pra lista 2D do prédio por andar com mini-bonecos.
- **APK 0.7.2-beta**: a Empresa leve do celular acompanha o
  visual — prédio em cartões monocromáticos (reunião, sala da
  equipe e recepção empilhados) com bonecos SVG por papel
  sentados na mesa com PC, crachá e status real animado. Sem
  Three.js no celular, declarado: é a versão leve do prédio.

**Novidades da v0.9.1-beta (tudo branco e preto):**
- **Interface inteira monocromática** no PC e no celular (APK
  0.7.1-beta): fundos, textos, botões, ícones, selos, gráficos,
  syntax highlight do editor, Empresa 3D e pastas do Projeto v2 só
  em branco, preto e tons de cinza — sem nenhuma cor de destaque
  colorida. O preview do seu site e as suas imagens continuam como
  são; só a interface do FreeCode mudou.
- **Temas**: ficam só **Branco e Preto** (escuro, padrão) e
  **Branco e Preto Claro**, mais o personalizado restrito a tons de
  cinza (o seletor força cinza ao escolher). Quem estava num tema
  colorido antigo migra automaticamente pro monocromático
  equivalente, sem perder conta, conversas nem configurações.
- **Projeto v2: vários modelos na mesma pasta**: na montagem, cada
  pasta tem "Adicionar modelo nesta pasta" — 2 ou mais modelos
  dividem a mesma pasta (e o mesmo modelo pode estar em várias
  pastas), cada um com papel/assistente/esforço próprios. Eles
  coordenam pelo chat da equipe e uma **trava por arquivo** evita
  pisar no mesmo arquivo: quem está editando segura, o colega
  espera com aviso no chat e relê o conteúdo atual antes de
  editar. Diff/checkpoint continuam por modelo e a integração
  final não duplica arquivo igual da pasta compartilhada. No
  celular vale o equivalente leve nas pastas virtuais.
- **Sem depender de cor**: diff mostra +/− com fundo claro sólido
  (adicionado) e escuro listrado (removido); sucesso/aviso/erro,
  status e pastas se distinguem por ícone, texto, padrão e tom —
  nunca só por cor.

**Novidades da v0.9.0-beta (Modo Projeto v2 + login com Google):**
- **Entrar com Google** (Conta → Entrar com Google, ou Configurações
  → Conta e Google): OAuth 2.0 com PKCE e retorno local — abre o
  navegador do sistema, você entra na conta Google e volta pro
  FreeCode já logado, com nome, e-mail e foto virando seu perfil
  local (dados separados por conta; e-mail verificado igual ao de
  uma conta local vincula nela). Tokens do Google ficam cifrados
  neste computador e nunca aparecem na tela, pro modelo ou em log;
  sair ou desvincular revoga e apaga. **Honesto:** sem um Client ID
  registrado não há botão mágico — a tela explica em 3 passos como
  criar o seu grátis no Google Cloud Console (projeto + consentimento
  + credencial Desktop app) e colar nas Configurações; nenhum segredo
  nosso vai embutido, e o login local continua funcionando sem isso.
  A conta continua local com identidade do Google; nuvem e
  sincronização são fase 2. No APK, o login com Google é do PC por
  enquanto e a conta do celular continua local, declarado na tela.
- **Projeto v2** (aba Projeto v2, nome de teste): você escolhe **2 ou
  mais pastas** e, pra cada pasta, **qual modelo trabalha nela**
  (ex.: Gemma 4 na Pasta 1, GPT na Pasta 2), com papel da pasta
  (site, servidor, textos…), assistente opcional, esforço e um
  **líder** escolhível. Configurações ficam salvas pra reusar.
- **Cada modelo só na sua pasta**: ler/escrever fora dela é bloqueado
  pelo app — nada de pisar no arquivo do colega. Escrita/comando
  continuam pedindo aprovação ação por ação, mostrando qual modelo
  e pasta pediu, com diff e checkpoint por pasta.
- **Chat da equipe ao vivo**: os modelos conversam entre si pra se
  ajudar — avisar que terminou, pedir ajuda (vira subtarefa na pasta
  do colega e o resultado volta pelo chat), compartilhar arquivo,
  pedir revisão e registrar decisão na memória compartilhada. Você
  pode entrar na conversa e mandar mensagem pra todos ou pra um
  modelo específico. Anti-loop: teto de mensagens e de rodadas de
  ajuda; pausar/cancelar quando quiser.
- **Divisão pelo líder**: o líder propõe quem faz o quê, você ajusta
  antes de começar. Se um modelo travar ou bater no limite, tem
  fallback automático e **troca manual no meio** — o novo assume a
  pasta lendo o chat da equipe e o estado da pasta.
- **Integração com aprovação**: no fim, prévia de diff por
  pasta/arquivo do que entra no projeto principal; sobrescrever
  arquivo existente exige confirmação explícita, com checkpoint e
  desfazer. Nada é integrado sem você aprovar.
- Funciona com **segundo plano/daemon** e a caixa **Precisa de
  você**; no terminal, `/projeto2` lista, roda configuração salva e
  mostra o chat. **APK 0.7.0-beta** traz a versão leve: pastas
  virtuais no aparelho, chat da equipe e integração com prévia —
  sem pastas reais do celular e sem segundo plano de verdade
  (retoma ao reabrir), declarado na tela.
- **Limites honestos:** modelos grátis em paralelo batem mais rápido
  nos limites por rede (fila + fallback ajudam, não é infinito);
  comando de terminal roda na pasta do modelo e pede aprovação,
  mas um comando pode tentar sair da pasta — por isso a aprovação
  mostra o comando inteiro antes.

**Novidades da v0.8.0-beta (temas, loja, editor pro, Best-of-N, Modo Call):**
- **Temas** (aba Temas): 8 temas prontos — escuro padrão, claro de
  verdade, Oceano, Floresta, Pôr do Sol, Roxo Neon, Areia e Céu —
  editor de tema personalizado com prévia ao vivo, importar/exportar
  e tema salvo por conta/perfil. Logo tratada no tema claro.
  *(Na v0.9.1 os temas coloridos saíram: só branco e preto.)*
- **Loja** (aba Loja): skills, assistentes e equipes com busca,
  categorias, autor, versão, favoritos e avaliação local; instalar
  com 1 clique (skill entra desligada), exportar pacote .zip pra
  compartilhar no Discord e importar pacote recebido, com
  verificação de segurança. **Honesto:** sem servidor central nosso —
  é catálogo embutido + pacotes da comunidade + URL de catálogo
  opcional que você configurar.
- **Editor nível VS Code**: autocompletar com símbolos do projeto,
  snippets e palavras-chave; ir pra definição (F12), referências
  (Shift+F12), renomear no projeto com prévia de diff e aprovação
  (F2), formatar (gofmt/prettier/black quando instalados),
  diagnósticos com ferramentas do projeto sob seu clique, minimapa,
  breadcrumbs e busca/substituição com prévia. Depurador usa
  delve/debugpy/node inspect quando instalados — sem eles, ele diz
  o que falta em vez de fingir breakpoint.
- **Atualização automática de verdade**: com uma fonte configurada
  (manifesto JSON com version/url/sha256), ele verifica, baixa,
  confere o hash, guarda backup, troca o executável e mantém seus
  dados; rollback volta pra anterior. Canal estável/beta e modo
  automático/manual. Sem fonte pública oficial ainda — o mecanismo
  está pronto e testado com servidor local.
- **Best-of-N** (aba Pro ou `/best <tarefa>`): 2–5 modelos tentam a
  mesma tarefa em paralelo, um juiz compara e dá notas, você vê o
  ranking com diffs e o vencedor só entra com a sua aprovação
  (checkpoint incluso). Consome mais limite dos modelos grátis.
- **Modo Call** (aba Call): ligação por voz com a IA. Antes de
  começar você escolhe a voz (com prévia), velocidade e tom;
  conversa sobre qualquer coisa com escuta contínua mãos livres,
  transcrição ao vivo, mudo e cronômetro. Falou "adiciona na
  memória", ela registra na hora e confirma; tarefa combinada entra
  na lista "pra fazer quando desligar" e, ao encerrar, ela resume a
  ligação e **já começa a fazer** (aprovações na caixa Precisa de
  você). Pergunta de fato atual ela pesquisa na internet e cita a
  fonte. Só transcrição local, sem gravar áudio; dá pra apagar.
  **Limite:** reconhecimento de voz depende do navegador/sistema
  (Web Speech no PC, nativo no celular) e de microfone.
- **Gateway local** (aba Pro): outros programas do seu PC usam os
  modelos do FreeCode via API compatível com OpenAI
  (`http://127.0.0.1:3848/v1`, `/chat/completions` e `/models`),
  com token próprio, fallback, limite por minuto e logs. Só
  localhost; expor na rede local é opção explícita com aviso.
- **Voz mãos livres**: além da call, comando por voz fora dela
  (abrir telas, ditar no composer) com confirmação visual.

**Novidades da v0.7.0-beta (login + segundo plano + conectores):**
- **Conta local** (aba Conta): criar conta (nome, e-mail opcional,
  senha com hash forte), entrar, sair, bloquear tela, bloqueio
  automático, trocar senha e perfil com avatar. Primeira conta herda
  cópia dos dados atuais; convidado sem conta continua funcionando.
  **Honesto:** a conta é local neste computador — nuvem/sincronizar
  entre aparelhos é fase 2 (precisa servidor) e não há recuperação de
  senha por e-mail.
- **IA continua trabalhando quando você sai**: ligando "continuar em
  segundo plano" (aba Conta), um processo daemon mantém fila de
  trabalhos, rotinas e tarefas longas rodando ao fechar a janela;
  aprovações esperam na caixa **Precisa de você** (nunca são puladas),
  com notificação quando termina/precisa de você e resumo "enquanto
  você estava fora" ao reabrir. Iniciar com o sistema é opcional
  (atalho na pasta Startup do Windows, sem admin).
- **Caixa "Precisa de você"**: aprovações, perguntas, planos, erros e
  resultados num lugar só, com aprovar/recusar ali mesmo.
- **Pesquisa na internet com fontes**: pergunta que depende de
  informação atual (preço, notícia, versão, documentação) faz o agente
  pesquisar sozinho e responder citando as fontes com links; se não
  confirmar, ele avisa em vez de inventar. A conversa mostra que
  pesquisou e quais fontes usou.
- **Paleta Ctrl+P** (arquivos e comandos), **@ turbinado**
  (`@git`, `@terminal`, `@web`, `@docs`, `@url`, `@conversa`),
  **varinha** pra melhorar o prompt, **/goal** (meta em rodadas até
  cumprir, `/stop` encerra), **/grill-me** (entrevista antes de
  começar) e **/modo dev|pesquisa|revisao**.
- **Conectores** (Configurações → Conectores): 25 serviços — Gmail/
  e-mail IMAP-SMTP, Google Drive/Agenda/Docs/Planilhas, GitHub,
  GitLab, Notion, Trello, Slack, Discord, Telegram, YouTube, Spotify,
  Dropbox, OneDrive, banco de dados, API genérica, RSS, clima,
  tradução, Docker, Roblox Studio e WhatsApp (mensagem pronta).
  Conecta com token/senha de app que você gera (passo a passo na
  tela), permissão só ler ou ler e agir; agir pede aprovação.
  **Limite:** Google/Spotify/OneDrive usam token colado que expira em
  ~1h (sem servidor não há renovação automática).
- **Banco de dados**: painel com tabelas, grade paginada, editor SQL,
  pedir SQL à IA (só o esquema vai ao modelo, nunca os dados),
  importar/exportar CSV/JSON e backup. SQLite real via `sqlite3` do
  sistema quando existe; motor JSON/CSV embutido sempre disponível;
  escrita pede confirmação mostrando o SQL.
- **Aplicativos embutidos**: conversor (PDF→texto, imagens, JSON↔CSV,
  QR code, zip, base64, hash), monitor do PC, SSH (só chave, com
  aprovação), correio via conector e transferência por código na
  rede local.
- **Cópia isolada do Git** (agente trabalha isolado, diff revisado
  antes de integrar), **memória semântica** local (TF-IDF + sinônimos
  em PT, sem baixar modelo), **codemaps**, gravar passos e virar
  rascunho de skill, navegador com **bloqueio de anúncios** e lista
  de domínios, preview de **Android real via USB** quando houver
  adb/aparelho, **publicar em VPS** via SSH com aprovação e **cofre
  local** criptografado (AES-256-GCM; o agente usa sem ver o segredo).
- **APK 0.5.0-beta** acompanha leve: conta local, caixa, 24
  conectores, banco por arquivo, aplicativos, paleta, varinha,
  /goal /grill-me /modo e memória semântica. No celular a fila retoma
  ao reabrir (Android mata processo; segundo plano de verdade é no PC).

**Novidades da v0.6.0-beta (o salto pra IDE):**
- **Workspace de projetos** (aba Projetos): projetos recentes, criar
  projeto novo, abrir pasta existente e clonar do GitHub (com
  confirmação), trocando de projeto sem reiniciar o app. Cada projeto
  guarda suas conversas, regras (`FREECODE.md`) e memória próprias.
- **IDE de verdade** (aba IDE): explorador em árvore, editor próprio
  embutido (sem CDN; números de linha, destaque de sintaxe, abas,
  Ctrl+S pra salvar), busca no projeto, **Ctrl+I** pra editar o trecho
  selecionado com IA (diff + aprovação antes de aplicar), terminal e
  painel Git — tudo lado a lado com o agente, colunas redimensionáveis.
- **Live Preview + Modo Design**: prévia do site/app do projeto dentro
  do FreeCode, molduras desktop/tablet/celular, recarrega ao salvar;
  no Modo Design você clica num elemento da prévia, pede o ajuste em
  texto e a IA edita o código com diff/aprovação.
- **46 assistentes especialistas** em 17 categorias (arquitetura,
  frontend, backend, banco, segurança, testes, documentação, copy,
  vendas, operações, dados/IA, mobile, jogos…), ativáveis com um
  clique (`/assistente <id>`), cada um com prompt e limites próprios.
- **11 equipes prontas** (oficina de software, criação de site,
  revisão, conteúdo, app mobile, dados, segurança, produto…) + equipes
  suas salvas com memória entre sessões, rodando na Empresa/Canvas.
- **Agent Canvas** (aba Canvas): quadro visual de fluxos multi-agente
  — nós de agente/tarefa/revisão/condição/aprovação humana, arrastar,
  ligar, salvar, executar com status ao vivo e laço de revisão; a IA
  também monta o fluxo a partir de um pedido em texto. A Empresa 3D
  continua como a vista "prédio" da equipe.
- **Memória do projeto** (aba Memória): notas/decisões conectadas com
  tags, busca, grafo visual e proveniência (de onde veio cada nota);
  o agente consulta e registra memória sozinho (`memory_search`/
  `memory_add`) e importa texto/link pra guardar resumido.
- **Tarefas e rotinas** (aba Tarefas): fila em segundo plano e rotinas
  agendadas (uma vez/diária/intervalo) com status e resultado —
  **rodam com o app aberto**; fechado, nada roda (a vencida dispara na
  abertura). Aprovações continuam valendo.
- **Skills expandidas**: 24 skills embutidas com busca, importar skill
  de pasta/arquivo e descobrir skills de outras CLIs na máquina
  (Claude Code, Codex, Gemini CLI, OpenCode, Cursor…), com verificação
  básica de segurança do conteúdo importado.
- **Navegador do agente** (aba Navegador): abre páginas públicas, lê o
  texto e segue links com a sua aprovação (`browser_open`), com
  proteção contra rede local. Sem cofre de senhas nesta versão.
- **APK 0.4.0-beta** acompanha leve: projetos locais, 29 especialistas,
  7 equipes prontas + a sua, memória por projeto, canvas em lista com
  aprovação humana e preview de HTML em moldura de celular — tudo
  local no aparelho, sem sincronizar com o PC.

**Novidades da v0.5.0-beta (equipe + GitHub + Empresa):**
- **Subagentes em paralelo**: `/agents <tarefa>`, "usa subagentes pra…"
  ou o agente principal dispara sozinho (`spawn_subagents`). Papéis com
  ferramentas próprias — Líder (só lê/planeja), Programador (constrói),
  Designer (só edita trechos visuais), Pesquisador (só leitura/web) e
  Testador (roda testes, não escreve) — cada um com um modelo diferente
  dos Free-Models/provedores conectados, com fallback. Painel mostra
  nome/papel/modelo/status, resultado de cada um e a síntese do Líder.
  Limite de paralelismo configurável (Configurações → Agentes, padrão 3,
  máx. 5): quem passar do limite espera na fila, e um agente falhar não
  derruba os outros. Escrita/comando/MCP continuam pedindo aprovação
  (o cartão diz qual agente pediu), diff + checkpoint/`/undo` valem pra
  equipe inteira e o Plan continua sem executar. Modelos free em
  paralelo batem mais rápido nos limites por rede — a fila e o fallback
  ajudam, mas não é infinito.
- **GitHub integrado** (Configurações → GitHub): conecte com token
  pessoal (instrução na tela: escopos `repo` + `workflow`), guardado só
  na sua máquina (`config.json` com permissão 0600, nunca volta pra
  tela nem vai pra log). Com aprovação: criar repositório, inicializar
  git na pasta, commit com mensagem gerada, criar branch, push e abrir
  pull request; status mostra branch, remoto, arquivos alterados e
  commits recentes. O agente também pode usar (`github_action`), sempre
  com a sua aprovação.
- **Aba Empresa**: escritório 3D (Three.js embutido no app, sem CDN)
  com a equipe andando, sentando nos PCs e trabalhando de verdade —
  cada personagem é um subagente real, o balãozinho mostra o estado
  real e clicar nele abre os detalhes. Caixa de tarefa ao lado,
  escolher 2–5 agentes, pausar/cancelar, aprovações e diffs no painel,
  arquivos alterados clicáveis pra abrir. Respeita o liga/desliga de
  animações e `prefers-reduced-motion`; se o 3D não rodar, cai pra
  lista 2D. No APK a Empresa é leve (lista animada, resultado pra
  copiar; arquivos de verdade via Conectar ao PC).

**Novidades da v0.4.3-beta (catálogo):** seletor de modelos do jeito
que o Nick pediu — **sem chave, mostra só a seção Free-Models** (20
modelos grátis sem chave nem cadastro: Nemotron Lightning do
Pollinations, modelos `:free` do Kilo Gateway e o catálogo anônimo da
OVHcloud, com limites honestos em cada um). Provedor só aparece no
seletor **depois de conectado** em Configurações → API Keys com a
chave grátis dele (OpenRouter, Groq, Gemini, NVIDIA, Cohere,
Cloudflare, SambaNova, Z.AI — cada um com link de onde pegar a chave);
desconectou, some do seletor. Local (Ollama/FreeLLMAPI) segue a mesma
regra. Catálogo total: **86 modelos em 14 provedores**, busca dentro do
que está visível e fallback automático entre os prontos/conectados.
Modelos Free exclusivos do OpenCode (Big Pickle etc.) **não** são
listados como usáveis: eles exigem o cliente OpenCode; quando o mesmo
modelo tem rota grátis real em outro provedor, ele entra por lá.

**Novidades da v0.4.2-beta:** **logo oficial nova** (símbolo "F" futurista
com órbita) em tudo — ícone do `.exe`/janela/barra de tarefas, hero,
setup, download, loading, sidebar/topbar, Informações/Sobre e APK
(ícone adaptativo + telas). Arquivos em `assets/` (`logo-full.png`,
`logo-symbol.png`, `logo-banner.png`, `freecode.ico`).

**Novidades da v0.4.1-beta (visual):** rodapé em **uma linha só** e
discreta (selos de skill/regras/Plan + uso resumido), com tudo o resto
em **Configurações → Informações** (usuário, pasta, modelo, modo,
esforço, skill, regras, uso e atalhos); ícones do composer redesenhados
e consistentes; setinhas dos seletores com respiro dentro do campo;
selos importantes (skill, regras, Plan, Sempre permitir) com fonte e
cor de destaque próprias; e **animação ao clicar no fundo** — anéis e
faíscas nascem no ponto clicado (respeita o liga/desliga de animações).

**Novidades da v0.4.0-beta:** diff visual por arquivo com aprovação e
checkpoint pra desfazer (`/undo`), `@arquivos` no prompt, regras do
projeto (`FREECODE.md`/`AGENTS.md`), compactação de conversa
(`/compact`), **celular controlando o PC** (APK pareado pela rede
local), fallback automático de modelos, busca/leitura na web, imagem
anexada (modelos com visão), terminal integrado + rodar testes e
corrigir, contador de uso (`/usage`), verificação de atualização,
instalador Windows e **`/skill`** (skills especializadas, tipo Claude).
Na Zona de perigo há ainda o modo **Sempre permitir** (desligado por
padrão, exige digitar PERMITIR): executa sem cartões de aprovação,
com selo visível — Plan continua sem executar.

> ⚠️ **Beta**: funciona e foi testado localmente, mas ainda está em evolução.
> Escritas de arquivo, comandos e ferramentas MCP **sempre pedem sua aprovação**.

## Como rodar

### Downloads

- **Windows**: `FreeCode-v1.7.2-beta.zip` (exe + instalador)
- **Mac Apple Silicon (M1/M2/M3/M4)**: `FreeCode-v1.7.2-beta-mac-arm64.zip`
- **Mac Intel**: `FreeCode-v1.7.2-beta-mac-amd64.zip`
- **Linux**: `FreeCode-v1.7.2-beta-linux-amd64.tar.gz` ou
  `freecode_1.7.2-beta_amd64.deb`
- **Android**: `FreeCode-android-beta.apk`
- **Terminal (Windows/Linux/Mac)**: `npm install -g freecode` ou
  `npx freecode` (Node 18+, sem Go)

### Mac 🍎

Baixe o zip do seu chip (menu maçã → Sobre Este Mac: "Chip Apple
M..." = **arm64**; "Processador Intel" = **amd64**), extraia e
arraste o **FreeCode.app** pra Aplicativos. Na primeira vez o macOS
avisa "desenvolvedor não identificado" (sem assinatura paga da
Apple): clique com **botão direito → Abrir → Abrir**. Depois abre
normal. Guia completo em [`mac/LEIAME-MAC.md`](mac/LEIAME-MAC.md).

### Janela do app (Windows)

```
FreeCode.exe
```

Abre numa **janela própria do FreeCode** (Microsoft Edge WebView2, runtime
que já vem no Windows 10/11) — sem abrir o navegador, sem barra de
endereço. Fechar a janela encerra o programa. Se o runtime WebView2 não
existir na máquina, ele avisa e abre no navegador como reserva.
Opções: `--browser` força o navegador, `--port 8080`, `--no-open` só sobe
o servidor local.

### Linux 🐧

Pacotes prontos em `dist/` (gerados por `linux/build-linux.sh`):

- **`FreeCode-v1.7.2-beta-linux-amd64.tar.gz`** — portátil, qualquer distro.
  Extrair e rodar `./freecode`, ou `./install.sh` pra instalar pro seu
  usuário **sem sudo** (binário em `~/.local/bin`, atalho **FreeCode** no
  menu e ícone). Desinstalar: `./uninstall.sh`.
- **`freecode_1.7.2-beta_amd64.deb`** — Ubuntu/Debian:
  `sudo apt install ./freecode_1.7.2-beta_amd64.deb`
  (desinstalar: `sudo apt remove freecode`).
- Fedora/Arch: usar o tar.gz + `install.sh`. `.rpm`/AUR/AppImage são o
  próximo passo.

A janela própria no Linux usa o modo app de um navegador Chromium
instalado (Chrome/Chromium/Brave/Edge/Vivaldi), com perfil separado em
`~/.freecode/browser-profile`; sem nenhum deles, abre no navegador padrão
avisando. Dados em `~/.freecode` (mesma pasta do Windows), segundo plano
com autostart XDG ou systemd `--user` opcional. Guia completo em
[`linux/LEIAME-LINUX.md`](linux/LEIAME-LINUX.md).

### Modo CLI (terminal)

```
FreeCode.exe cli
./freecode cli        # Linux/macOS
```

Mesmo agente no terminal. Comandos: `/help`, `/start`, `/plan`, `/build`, `/skill`,
`/skills`, `/model`, `/models`, `/provider`, `/effort`, `/mode`, `/mcp`, `/voice`,
`/settings`, `/rules`, `/compact`, `/usage`, `/undo`, `/test`, `/clear`,
`/reset`, `/exit`. Na janela, digite `/` pra ver o autocomplete e `@`
pra anexar arquivos do projeto.

### Resetar tudo (voltar ao zero)

```
FreeCode.exe reset
```

Apaga **todas** as configurações (chave, modelos recentes, MCP, setup) e a
próxima abertura é como se nunca tivesse entrado. Também dá pra fazer em
**Configurações → Zona de perigo → Resetar tudo**.

## Primeira abertura

1. **Setup rápido**: língua (PT/EN/ES) e o botão **Terminar configurações**
   — sem login com Google nem conta nenhuma.
2. **Baixando componentes**: tela de progresso dos componentes do app
   (leva um minutinho; `Esc` pula).
3. **Carregamento** com dicas.
4. **App**: caixa de prompt central com os seletores **Build/Plan**, modelo,
   esforço e **Custom**.

## Modelos já embutidos — e a conexão da API

O seletor de modelos (clique no nome do modelo na caixa de prompt) já vem
com catálogo, busca, **Recent**, selo **Grátis** e **Padrão**:

| Rota | Modelos | O que precisa pra usar |
|---|---|---|
| **Pollinations** | Nemotron Lightning (padrão) | **Nada** — sem chave, sem cadastro. Limite de 1 resposta a cada ~45s e até 100/dia por rede; os prompts vão pro serviço Pollinations |
| **OpenRouter** | Free Router (`openrouter/free`), Nemotron 3 Ultra/Lightning, Flint 1.0, North Mini Code, Gemma 4 31B/26B (rotas `:free`) | Sua **chave grátis** do OpenRouter |
| **FreeLLMAPI local** | Auto, Auto Smart, Auto Fast | FreeLLMAPI **rodando no seu PC** (`127.0.0.1:31415`) |
| **Ollama local** | Llama 3.2, Qwen2.5 Coder, DeepSeek R1, Gemma 3 | Ollama instalado + `ollama pull <modelo>` |
| **Custom** | Qualquer modelo de API compatível com OpenAI | Seu endpoint + chave + modelo |

O Pollinations já responde de cara. Pros outros, conecte em
**Configurações → API Keys** — o **único lugar** de chaves e endpoints
(não há campo de chave no setup nem em banner): escolha o provedor,
coloque o **endpoint (Base URL)** e a **API key**, salve. Se tentar usar
um modelo que precisa de chave sem conectar, o app mostra um guia claro
pra essa tela (nada de erro cru tipo 401). A chave fica salva só no seu
computador, em `~/.freecode/config.json` com permissão restrita (0600), e
só é enviada pro provedor escolhido.

> Os modelos "Free" do próprio OpenCode não estão no catálogo porque eles
> só funcionam dentro do OpenCode. Aqui só entra rota que funciona de
> verdade no FreeCode.

## Modos de trabalho e esforço

- **Build**: cria/edita código e roda comandos, sempre com sua aprovação.
- **Plan**: somente leitura — lê o projeto e entrega um **plano numerado**
  destacado na conversa, sem executar nada (o modelo nem enxerga as
  ferramentas de escrita). Digite **`/start`** ou clique em **Começar**
  pra trocar pra Build e executar o plano passo a passo, ainda pedindo
  aprovação. `/start` sem plano mostra uma mensagem clara.
- Atalhos: **Tab** alterna Build/Plan, **Ctrl+K** nova conversa,
  **Ctrl+,** configurações, `/` abre o autocomplete de comandos.
- **Conversas** ficam na lateral e podem ser reabertas/apagadas.

| Esforço | O que muda de verdade |
|---|---|
| `low` | Rápido/econômico: respostas curtas, até 3 voltas de ferramenta |
| `medium` | Equilíbrio (padrão): até 6 voltas |
| `high` | Planeja antes e verifica depois: até 10 voltas, mais tokens |
| `xhigh` | Plano detalhado, testes e revisão: até 16 voltas |
| `max` | Máximo: maior orçamento de tokens e até 25 voltas |

## Permissões (acesso ao PC)

- **Ler/listar dentro da pasta do projeto**: automático.
- **Ler fora do projeto, escrever/editar arquivo, rodar comando, ferramenta
  MCP**: sempre pede aprovação mostrando o que vai fazer, com
  **Permitir / Negar**. Se negar, o agente respeita e não insiste.
- Nada é executado sem aprovação. Comandos têm timeout de 60s.

## Configurações

Seções reais e salvas localmente: **Geral** (língua, pasta do projeto),
**API Keys** (único lugar de chaves/endpoints), **Padrões** (modelo,
esforço padrão e fila de fallback de modelos), **Voz**, **Aparência**,
**Permissões** (perguntar sempre ou lembrar, incl. web), **Skills**
(criar/ativar), **Remoto** (parear o celular), **MCP**, **Sobre**
(uso e verificação de atualização) e **Zona de perigo** (Sempre
permitir + reset).

## Voz

Na janela: microfone pra falar com a IA e resposta falada opcional
(velocidade ajustável nas configurações). Usa as APIs de voz do
WebView2/navegador — se não houver suporte, aparece um aviso claro.
Voz no CLI é fase 2.

## MCP

Em **Configurações → MCP**, adicione servidores MCP locais (nome, comando e
args — transporte stdio). Exemplo (REA): nome `rea`, comando `npx`, args
`-y rea-agents mcp`. O botão de play testa e lista as ferramentas. No chat elas
aparecem como `mcp__servidor__ferramenta` e pedem aprovação. No CLI,
`/mcp` lista servidores e ferramentas.

## Compilar

Precisa do Go 1.24+ (https://go.dev/dl/):

```bash
./build.sh      # Linux: gera dist/freecode e dist/FreeCode.exe
./linux/build-linux.sh  # pacotes Linux (.tar.gz + .deb)
./mac/build-mac.sh      # pacotes Mac (.app arm64 + amd64 em zip)
build.ps1       # Windows
```

O `.exe` é compilado como app de janela (`-H=windowsgui`, sem console
preto atrás); nos modos `cli`/`reset`/`version` ele se conecta ao terminal
de quem chamou.

## Limites honestos do beta

- A janela usa o **WebView2** do Windows (runtime já presente no
  Windows 10/11); sem ele, cai pro navegador avisando. No Linux e no
  Mac, a janela própria usa o modo app de um navegador Chromium
  instalado; sem nenhum, abre no navegador padrão avisando.
- A tela "Baixando componentes" da primeira abertura é a experiência visual
  de instalação — os componentes já vêm dentro do binário.
- O modelo sem chave (Pollinations) tem limite de ritmo (1 resposta a
  cada ~45s, até 100/dia por rede) e os prompts passam pelo serviço
  deles — não mande segredos. Pra uso pesado, conecte sua chave grátis
  do OpenRouter ou use o Ollama local (infinito de verdade).
- Modelos grátis têm limites dos provedores e qualidade variável; o
  catálogo de rotas grátis pode mudar com o tempo.
- A barra de título escura e o ícone da janela usam APIs do Windows
  (DWM immersive dark mode + ícone embutido no .exe); só se confirmam
  num Windows real.
- Voz depende do suporte do WebView2/navegador; voz no CLI é fase 2.
- Conversas ficam salvas na lateral (navegador/WebView2 local).
- MCP é via stdio local; servidores MCP remotos (HTTP) são fase 2.
- O `FreeCode.exe` foi cross-compilado e validado como binário Windows,
  mas ainda não testado num Windows real — pode aparecer o aviso do
  SmartScreen por não ter assinatura digital.
- Os pacotes Mac foram cross-compilados (arm64 + amd64) e conferidos
  (estrutura do .app, Info.plist, ícone, executável), mas ainda não
  testados num Mac real. Sem assinatura paga da Apple, a primeira
  abertura é botão direito → Abrir (Gatekeeper).

## Licença

MIT — veja [LICENSE](LICENSE).


## Skills (/skill)

Digite `/skill` e escolha: `revisao-de-codigo`, `criar-site`,
`depurar-erro`, `testes`, `documentacao` e `seguranca` já vêm
embutidas. `/skill <nome>` ativa (selo visível no rodapé), `/skill off`
desativa, `/skills` lista. Crie as suas em **Configurações → Skills**
ou como arquivo em `~/.freecode/skills/<nome>.md` (ou
`~/.freecode/skills/<nome>/SKILL.md`, com frontmatter `name`/`description`).

## Celular controlando o PC

No PC: **Configurações → Remoto** → ligue, gere o código de pareamento
(vale 10 minutos, uso único). No APK: **Conectar ao PC**, digite o
endereço `IP:3847` mostrado no PC e o código. O celular manda a
tarefa, o desktop executa e as **aprovações continuam no PC** (a menos
que o dono ligue o Sempre permitir). Token forte por aparelho,
revogável na mesma tela. Só rede local (mesma Wi-Fi) — não exponha a
porta na internet.

## Diff, checkpoint e Sempre permitir

Antes de escrever/editar, você vê o **diff por arquivo** e aprova ou
recusa cada um. Cada lote guarda **checkpoint**: `/undo` (ou o botão no
cartão de diff) volta atrás. O modo **Sempre permitir** (Zona de
perigo, digite PERMITIR pra ativar) pula os cartões — escrita, edição,
comandos e MCP executam direto, inclusive tarefas do celular e o fluxo
de testes. Diff e checkpoint continuam existindo, o selo no topo
mostra que está ligado, ler fora do projeto continua perguntando e o
**Plan continua sem executar nada**.

## Instalador Windows

No zip: `Instalar-FreeCode.bat` (clique duas vezes) instala pro
usuário atual sem admin em `%LOCALAPPDATA%\FreeCode`, cria atalhos no
Desktop/Menu Iniciar e registra desinstalador. Sem assinatura digital,
o SmartScreen pode avisar na primeira abertura (Mais informações →
Executar assim mesmo).
