"use strict";

/* Ícones SVG inline (traço consistente, sem emoji como ícone de UI) */
const ICONS = {
  plus: '<path d="M5 12h14"/><path d="M12 5v14"/>',
  pen: '<path d="M17 3a2.8 2.8 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z"/>',
  info: '<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>',
  settings: '<circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.51 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9c.24.6.86 1 1.51 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.51 1z"/>',
  volume: '<path d="M11 4.7 6.7 8.2A2 2 0 0 1 5.5 8.6H3v6.8h2.5c.4 0 .8.1 1.2.4L11 19.3Z"/><path d="M15.5 8.5a5 5 0 0 1 0 7"/><path d="M18.5 5.5a9 9 0 0 1 0 13"/>',
  volumeOff: '<path d="M11 4.7 6.7 8.2A2 2 0 0 1 5.5 8.6H3v6.8h2.5c.4 0 .8.1 1.2.4L11 19.3Z"/><path d="m16 9 6 6"/><path d="m22 9-6 6"/>',
  mic: '<path d="M12 2a3 3 0 0 0-3 3v7a3 3 0 0 0 6 0V5a3 3 0 0 0-3-3Z"/><path d="M19 10v2a7 7 0 0 1-14 0v-2"/><path d="M12 19v3"/>',
  send: '<path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/>',
  chev: '<path d="m6 9 6 6 6-6"/>',
  check: '<path d="M20 6 9 17l-5-5"/>',
  x: '<path d="M18 6 6 18"/><path d="m6 6 12 12"/>',
  search: '<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>',
  hammer: '<path d="m15 12-8.5 8.5a2.1 2.1 0 1 1-3-3L12 9"/><path d="M17.6 15 22 10.6"/><path d="m17.8 1.9 4.3 4.3-2.8 2.8a5.2 5.2 0 0 1-6.4-6.4l2.8-2.8a5.2 5.2 0 0 0 2.1 2.1Z"/>',
  list: '<path d="M8 6h13"/><path d="M8 12h13"/><path d="M8 18h13"/><path d="m3.5 6 1 1L6.5 5"/><path d="m3.5 12 1 1 2-2"/><path d="m3.5 18 1 1 2-2"/>',
  play: '<path d="M6 3.8v16.4a.8.8 0 0 0 1.2.7l13-8.2a.8.8 0 0 0 0-1.4l-13-8.2A.8.8 0 0 0 6 3.8Z"/>',
  cpu: '<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v2"/><path d="M15 2v2"/><path d="M9 20v2"/><path d="M15 20v2"/><path d="M2 9h2"/><path d="M2 15h2"/><path d="M20 9h2"/><path d="M20 15h2"/>',
  gauge: '<path d="m12 14 4-4"/><path d="M3.3 19a10 10 0 1 1 17.4 0"/><circle cx="12" cy="14" r="1.6"/>',
  sliders: '<path d="M4 21v-7"/><path d="M4 10V3"/><path d="M12 21v-9"/><path d="M12 8V3"/><path d="M20 21v-5"/><path d="M20 12V3"/><path d="M2 14h4"/><path d="M10 8h4"/><path d="M18 16h4"/>',
  key: '<circle cx="7.5" cy="15.5" r="4.5"/><path d="m10.8 12.2 9.7-9.7"/><path d="M15.5 7.5 19 11"/>',
  shield: '<path d="M20 13c0 5-3.5 7.5-7.7 9a.6.6 0 0 1-.6 0C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.2-2.7a1.2 1.2 0 0 1 1.6 0C14.5 3.8 17 5 19 5a1 1 0 0 1 1 1Z"/><path d="m9 12 2 2 4-4"/>',
  alert: '<path d="m21.7 18.4-8-14A2 2 0 0 0 12 3.4a2 2 0 0 0-1.7 1l-8 14A2 2 0 0 0 4 21.4h16a2 2 0 0 0 1.7-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>',
  plug: '<path d="M9 2v6"/><path d="M15 2v6"/><path d="M5 8h14v3a7 7 0 0 1-14 0Z"/><path d="M12 18v4"/>',
  folder: '<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.7-.9L9.2 3.9A2 2 0 0 0 7.5 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>',
  file: '<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>',
  terminal: '<path d="m4 17 6-6-6-6"/><path d="M12 19h8"/>',
  spark: '<path d="M12 3v3"/><path d="M12 18v3"/><path d="M3 12h3"/><path d="M18 12h3"/><path d="m5.6 5.6 2.1 2.1"/><path d="m16.3 16.3 2.1 2.1"/><path d="m18.4 5.6-2.1 2.1"/><path d="m7.7 16.3-2.1 2.1"/>',
  trash: '<path d="M3 6h18"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M10 11v6"/><path d="M14 11v6"/>',
  message: '<path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/>',
  user: '<circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.6-6.5 8-6.5s8 2.5 8 6.5"/>',
  clock: '<circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/>',
  zap: '<path d="M13 2 3 14h7l-1 8 10-12h-7Z"/>',
  globe: '<circle cx="12" cy="12" r="10"/><path d="M12 2a14.5 14.5 0 0 0 0 20 14.5 14.5 0 0 0 0-20"/><path d="M2 12h20"/>',
  eye: '<path d="M2.1 12a1 1 0 0 1 0-.7C3.2 7.1 7.1 4 12 4s8.8 3.1 9.9 7.3a1 1 0 0 1 0 .7C20.8 16.9 16.9 20 12 20s-8.8-3.1-9.9-7.3Z"/><circle cx="12" cy="12" r="3"/>',
  ext: '<path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>',
  sidebar: '<rect x="3" y="3" width="18" height="18" rx="2"/><path d="M9 3v18"/>',
  image: '<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.1-3.1a2 2 0 0 0-2.8 0L6 21"/>',
  undo: '<path d="M9 14 4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>',
  monitor: '<rect x="2" y="3" width="20" height="14" rx="2"/><path d="M8 21h8"/><path d="M12 17v4"/>',
  book: '<path d="M4 19.5v-15A2.5 2.5 0 0 1 6.5 2H20v20H6.5a2.5 2.5 0 0 1 0-5H20"/>',
  chart: '<path d="M3 3v16a2 2 0 0 0 2 2h16"/><path d="M7 16v-5"/><path d="M12 16V8"/><path d="M17 16v-8"/>',
  building: '<path d="M6 22V4a2 2 0 0 1 2-2h8a2 2 0 0 1 2 2v18Z"/><path d="M2 22h20"/><path d="M18 9h2a2 2 0 0 1 2 2v11"/><path d="M9 6h1"/><path d="M14 6h1"/><path d="M9 10h1"/><path d="M14 10h1"/><path d="M9 14h1"/><path d="M14 14h1"/><path d="M10 22v-3h4v3"/>',
  users: '<circle cx="9" cy="8" r="3.5"/><path d="M2.5 20.5c.8-3.7 3.4-5.5 6.5-5.5s5.7 1.8 6.5 5.5"/><path d="M16 5.2a3.5 3.5 0 0 1 0 5.6"/><path d="M18.8 15.3c1.6.9 2.5 2.6 2.8 5.2"/>',
  gitBranch: '<circle cx="6" cy="6" r="3"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="8" r="3"/><path d="M6 9v6"/><path d="M18 11a9 9 0 0 1-9 9"/>',
  pause: '<rect x="6" y="4" width="4" height="16" rx="1"/><rect x="14" y="4" width="4" height="16" rx="1"/>',
  stop: '<rect x="5" y="5" width="14" height="14" rx="2"/>',
  game: '<path d="M6 12h4"/><path d="M8 10v4"/><path d="M15 13h.01"/><path d="M18 11h.01"/><path d="M17.3 5H6.7a4 4 0 0 0-4 3.6c0 .1 0 .2 0 .3C2.6 9.4 2 14.5 2 16a3 3 0 0 0 3 3c1 0 1.5-.5 2-1l1.4-1.4a2 2 0 0 1 1.4-.6h4.4a2 2 0 0 1 1.4.6L17 18c.5.5 1 1 2 1a3 3 0 0 0 3-3c0-1.5-.6-6.6-.7-7.3 0-.1 0-.2 0-.3a4 4 0 0 0-4-3.6Z"/>',
  video: '<path d="M20.2 6 3 11l-.9-2.4c-.3-1.1.3-2.2 1.3-2.5l13.5-4c1.1-.3 2.2.3 2.5 1.3Z"/><path d="m6.2 5.3 3.1 3.9"/><path d="m12.4 3.4 3.1 4"/><path d="M3 11h18v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/>',
  wand: '<path d="m15 4 5 5L8.5 20.5a2.1 2.1 0 0 1-3-3Z"/><path d="m14 7 3 3"/><path d="M5 6v4"/><path d="M3 8h4"/><path d="M19 14v4"/><path d="M17 16h4"/>',
};
const icon = (name, cls = "") => `<svg class="ic ${cls}" viewBox="0 0 24 24" aria-hidden="true">${ICONS[name] || ""}</svg>`;

const I18N = {
  pt: {
    welcome: "Seu agente de código gratuito. Sem login, sem conta — só configurar e usar.",
    language: "Língua", provider: "Provedor de IA", apiKey: "API key",
    keyHint: "A chave fica salva só no seu computador e só é enviada pro provedor escolhido.",
    model: "Modelo", finishSetup: "Terminar configurações", settings: "Configurações",
    voiceOut: "Responder por voz", add: "Adicionar", save: "Salvar", saved: "Salvo",
    setupModelsHint: "O Infinity (automático) já funciona sem chave, somando modelos grátis. Outros modelos você conecta depois em Configurações → API Keys.",
    downloading: "Baixando componentes", skipHint: "Esc para pular",
    heroSub: "Modelo grátis pronto pra usar, sem chave. Peça, planeje com /plan e execute com /start.",
    sessions: "Conversas", newChat: "Nova conversa",
    secGeneral: "Geral", secApi: "API Keys", secDefaults: "Padrões", secVoice: "Voz",
    secAppearance: "Aparência", secPermissions: "Permissões", dangerZone: "Zona de perigo",
    secSkills: "Skills", secRemote: "Remoto", secAbout: "Sobre", secInfo: "Informações", secAgents: "Agentes", secGithub: "GitHub", empresa: "Empresa", permWeb: "Buscar/ler na web",
    projectDir: "Pasta do projeto", projectHint: "Onde o agente lê e (com aprovação) escreve arquivos.",
    apiKeysHint: "Único lugar de chaves e endpoints. Sem chave, o seletor mostra só os Free-Models. Conecte um provedor aqui (chave grátis dele) e os modelos dele aparecem no seletor.",
    defaultModel: "Modelo padrão", defaultEffort: "Esforço padrão",
    defaultsHint: "Aplicado ao abrir o app e em novas conversas.",
    voiceRate: "Velocidade da voz", voiceTest: "Testar voz",
    animations: "Animações", animationsHint: "Fundo em movimento, transições e micro-interações. Desligue se preferir tudo parado.",
    permissionsHint: "Dentro da pasta do projeto: perguntar sempre, ou lembrar e não perguntar de novo. Fora do projeto sempre pergunta.",
    permAsk: "Perguntar sempre", permRemember: "Lembrar (não perguntar)",
    permWrite: "Escrever arquivo", permEdit: "Editar arquivo", permCommand: "Rodar comando",
    permMcp: "Ferramenta MCP", permReadOutside: "Ler fora do projeto",
    connectApi: "Abrir API Keys",
    mcpHint: "Servidores MCP via comando local (stdio). As ferramentas deles pedem sua aprovação antes de rodar.",
    placeholder: "Me explique…  ( / pra comandos )", searchModels: "Buscar modelos", recent: "Recent",
    free: "Grátis", standard: "Padrão", ready: "Grátis · pronto", needKey: "Grátis · precisa de chave", needLocal: "Local", connected: "Grátis · conectado", yourKey: "Sua chave", connect: "conectar", modelsCount: "modelos",
    noModels: "Nenhum modelo encontrado.",
    buildDesc: "Cria e edita código, rodando comandos com a sua aprovação.",
    planDesc: "Somente leitura: lê o projeto e entrega um plano numerado, sem executar nada. Depois /start executa.",
    thinking: "pensando", allow: "Permitir", deny: "Negar", allowed: "Permitido", denied: "Negado",
    approvalNeeded: "Aprovação necessária", noVoice: "Seu navegador não suporta reconhecimento de voz. Tente o Chrome.",
    listening: "Ouvindo… fale agora",
    planTitle: "Plano (nada foi executado ainda)", startBtn: "Começar (/start)",
    noPlan: "Ainda não há plano pra executar. Troque pro modo Plan, peça o plano e depois digite /start.",
    factoryReset: "Resetar tudo e voltar ao zero",
    factoryResetHint: "Apaga todas as configurações, chave, modelos recentes e MCP. Na próxima abertura é como se nunca tivesse entrado.",
    factoryResetConfirm: "Tem certeza? Isso apaga chave, configurações, recentes e MCP, e o FreeCode volta pra primeira abertura.",
    dlItems: ["Catálogo de modelos grátis", "Ferramentas do agente", "Motor de voz", "Conector MCP", "Interface e animações", "Modos de esforço"],
    dlSub: "Preparando o FreeCode pra você…",
    tips: [
      "Dica: digite / pra ver todos os comandos.",
      "Dica: /plan planeja sem executar; /start executa o plano.",
      "Dica: Tab alterna Build/Plan. Ctrl+K abre nova conversa.",
      "Dica: o Infinity (automático) já funciona sem chave e troca de modelo sozinho no limite.",
      "Dica: nada é escrito ou executado sem a sua aprovação.",
    ],
    cmdDesc: {
      "/help": "lista todos os comandos", "/start": "executar o plano do modo Plan",
      "/plan": "modo Plan: só planejar, sem executar", "/build": "modo Build: executar com aprovação", "/spec": "Modo Spec: spec aprovada antes de codificar", "/publicar": "publicar site em 1 clique", "/backup": "backup/exportar tudo", "/visual": "teste visual antes/depois", "/celular": "avisos e aprovações no celular",
      "/model": "trocar o modelo", "/models": "abrir o seletor de modelos",
      "/provider": "trocar o provedor", "/effort": "trocar o esforço (low…max)",
      "/mode": "ver/trocar o modo", "/mcp": "servidores MCP nas configurações", "/mcps": "loja de MCPs: instalar REA, Ghidra e outros",
      "/voice": "resposta por voz liga/desliga", "/settings": "abrir configurações",
      "/clear": "limpar conversa e plano", "/reset": "limpar a conversa", "/exit": "sair (no CLI)",
      "/skill": "ativar skill especializada (/skill nome ou off)", "/skills": "listar skills",
      "/rules": "regras do projeto (FREECODE.md)", "/compact": "compactar conversa longa",
      "/usage": "uso e tokens", "/undo": "desfazer último lote (checkpoint)",
      "/test": "rodar testes e corrigir até passar",
      "/agents": "equipe de subagentes em paralelo (/agents tarefa)",
      "/empresa": "abrir a Empresa: equipe 3D trabalhando",
      "/github": "GitHub integrado nas configurações",
      "/projetos": "abrir Projetos: criar, abrir e clonar projetos",
      "/ide": "abrir a IDE: editor, preview e agente lado a lado",
      "/assistentes": "abrir Assistentes e Skills",
      "/equipes": "abrir Equipes: montar e rodar equipes de agentes",
      "/canvas": "abrir o Canvas: fluxo visual de agentes",
      "/memoria": "abrir a Memória: notas e grafo do projeto",
      "/tarefas": "abrir Tarefas: rotinas agendadas",
      "/navegador": "abrir o Navegador: ler páginas públicas",
      "/goal": "meta: trabalho em rodadas até cumprir (/goal meta)", "/stop": "encerrar a meta",
      "/grill-me": "eu te entrevisto antes de começar", "/modo": "modo dev|pesquisa|revisao",
      "/inbox": "caixa Precisa de você", "/conectores": "conectores (Gmail, Drive, Notion…)",
      "/banco": "banco de dados do projeto", "/apps": "aplicativos embutidos",
      "/conta": "conta local, segundo plano e cofre", "/paleta": "paleta de comandos (Ctrl+P)",
      "/pesquisa": "pesquisa profunda com fontes (v1.6)", "/seguro": "rodar comando isolado, sem rede (v1.6)",
      "/agente24": "agente 24h: missão em segundo plano (v1.6)",
      "/game": "testar seu jogo: erros com arquivo e linha (v1.6, /game caminho opcional)",
      "/melhorar": "melhorar prompt: ideia simples vira prompt completo (v1.7)",
      "/code": "Modo Code: editor de verdade + escolher pasta (v1.7)",
      "/subagentes": "subagentes em paralelo: pesquisar/revisar/testar/documentar (v1.7)",
      "/projeto": "pasta do projeto, FREECODE.md e repo map (v1.7)",
      "/hooks": "hooks e automações locais (v1.7)",
      "/revisao": "revisão de código do diff, arquivo:linha (v1.7)",
      "/sessoes": "sessões paralelas e exportar conversa (v1.7)",
    },
  },
};
I18N.en = { ...I18N.pt,
  welcome: "Your free coding agent. No login, no account — just set up and use.",
  language: "Language", finishSetup: "Finish setup", settings: "Settings", save: "Save",
  placeholder: "Explain to me…  ( / for commands )", searchModels: "Search models",
  free: "Free", standard: "Default", ready: "Free · ready", needKey: "Free · needs a key", needLocal: "Local", connected: "Free · connected", yourKey: "Your key", connect: "connect", modelsCount: "models",
  thinking: "thinking", allow: "Allow", deny: "Deny", sessions: "Chats",
  secGeneral: "General", secInfo: "Information", secDefaults: "Defaults", secVoice: "Voice", secAppearance: "Appearance", secPermissions: "Permissions",
  planTitle: "Plan (nothing executed yet)", startBtn: "Start (/start)",
};
I18N.es = { ...I18N.pt,
  welcome: "Tu agente de código gratuito. Sin login, sin cuenta — configura y usa.",
  language: "Idioma", finishSetup: "Terminar configuraciones", settings: "Configuraciones", save: "Guardar",
  placeholder: "Explícame…  ( / para comandos )", searchModels: "Buscar modelos",
  free: "Gratis", standard: "Predeterminado", ready: "Gratis · listo", needKey: "Gratis · necesita clave", needLocal: "Local", connected: "Gratis · conectado", yourKey: "Tu clave", connect: "conectar", modelsCount: "modelos",
  thinking: "pensando", allow: "Permitir", deny: "Denegar", sessions: "Conversaciones",
  planTitle: "Plan (nada ejecutado aún)", startBtn: "Empezar (/start)", secInfo: "Información",
};

const SLASH = ["/help","/start","/plan","/build","/spec","/publicar","/backup","/visual","/celular","/agents","/empresa","/github","/projetos","/ide","/assistentes","/equipes","/canvas","/memoria","/tarefas","/navegador","/goal","/stop","/grill-me","/modo","/inbox","/conectores","/banco","/apps","/conta","/paleta","/skill","/skills","/model","/models","/provider","/effort","/mode","/mcp","/mcps","/jogo","/video","/show","/apoiadores","/fabrica","/fabrica-agentes","/pesquisa","/seguro","/agente24","/game","/melhorar","/code","/subagentes","/projeto","/hooks","/revisao","/sessoes","/voice","/settings","/rules","/compact","/usage","/undo","/test","/clear","/reset","/exit"];

let state = null;
let setupLang = "pt";
let sessions = [];
let currentSessionId = null;
let lastPlan = "";
const $ = (id) => document.getElementById(id);
const t = () => I18N[state?.lang || setupLang] || I18N.pt;

function applyI18n() {
  document.querySelectorAll("[data-i18n]").forEach((el) => {
    if (t()[el.dataset.i18n]) el.textContent = t()[el.dataset.i18n];
  });
  $("input").placeholder = t().placeholder;
  $("model-search").placeholder = t().searchModels;
  document.body.classList.toggle("no-anim", state && state.animations === false);
}
async function api(path, body) {
  const res = await fetch(path, {
    method: body ? "POST" : "GET",
    headers: { "Content-Type": "application/json" },
    body: body ? JSON.stringify(body) : undefined,
  });
  return res.json();
}
function bindLangPills(containerId, onPick) {
  $(containerId).querySelectorAll(".pill").forEach((pill) => {
    pill.onclick = () => {
      $(containerId).querySelectorAll(".pill").forEach((p) => p.classList.remove("active"));
      pill.classList.add("active");
      onPick(pill.dataset.lang);
    };
  });
}
function paintStaticIcons() {
  $("voice-toggle").innerHTML = icon(state?.voiceOut ? "volume" : "volumeOff");
  $("settings-btn").innerHTML = icon("settings");
  $("side-settings").innerHTML = icon("settings") + `<span>${t().settings}</span>`;
  $("side-new").innerHTML = icon("plus");
  $("sidebar-toggle").innerHTML = icon("sidebar");
  $("new-chat-btn").innerHTML = icon("pen");
  $("footer-info-btn").innerHTML = icon("info", "sm");
  $("mic-btn").innerHTML = icon("mic");
  $("send-btn").innerHTML = icon("send");
  $("picker-add").innerHTML = icon("key");
  $("settings-close").innerHTML = icon("x");
  document.querySelector(".picker-search-icon").innerHTML = icon("search");
  $("mode-icon").innerHTML = icon(state?.mode === "plan" ? "list" : "hammer", "sm");
  $("model-icon").innerHTML = icon("cpu", "sm");
  $("effort-icon").innerHTML = icon("gauge", "sm");
  $("custom-icon").innerHTML = icon("sliders", "sm");
  document.querySelectorAll(".chev").forEach((c) => (c.innerHTML = icon("chev")));
  $("attach-btn").innerHTML = icon("image");
  $("terminal-toggle").innerHTML = icon("terminal");
  $("empresa-toggle").innerHTML = icon("building");
  $("side-empresa").innerHTML = icon("building") + `<span>${t().empresa || "Empresa"}</span>`;
  $("term-title").innerHTML = icon("terminal", "sm") + " Terminal";
  $("term-clear").innerHTML = icon("trash", "sm");
  $("term-close").innerHTML = icon("x", "sm");
  $("term-test").innerHTML = icon("play", "sm") + "<span>Rodar testes</span>";
  renderBadges();
}
function renderBadges() {
  if (!state) return;
  const badge = $("always-badge");
  badge.classList.toggle("hidden", !state.alwaysAllow);
  if (state.alwaysAllow) badge.innerHTML = icon("shield", "sm") + "<span>Sempre permitir</span>";
  const box = $("footer-badges");
  box.innerHTML = "";
  if (state.activeSkill) {
    const b = document.createElement("button");
    b.className = "footer-badge skill";
    b.innerHTML = icon("wand", "sm") + "<span></span>";
    b.querySelector("span").textContent = "skill: " + state.activeSkill;
    b.title = "Clique pra desativar a skill";
    b.onclick = async () => { state = await api("/api/skill", { name: "off" }); renderBadges(); addInfoMsg("Skill desativada."); };
    box.appendChild(b);
  }
  if (state.mode === "plan") {
    const b = document.createElement("span");
    b.className = "footer-badge plan";
    b.innerHTML = icon("list", "sm") + "<span>Plan — só planeja</span>";
    b.title = "Modo Plan: nada é executado até você digitar /start";
    box.appendChild(b);
  }
  { const b = document.createElement("span"); b.className = "footer-badge model-badge";
    b.innerHTML = icon("cpu", "sm") + "<span></span>";
    b.querySelector("span").textContent = "modelo: " + currentModel().name;
    b.title = "Modelo atual (troque no chip do composer)"; box.appendChild(b); }
  const rules = state.rules?.active || [];
  if (rules.length) {
    const b = document.createElement("span");
    b.className = "footer-badge rules";
    b.innerHTML = icon("book", "sm") + "<span></span>";
    b.querySelector("span").textContent = "regras: " + rules.join(", ");
    box.appendChild(b);
  }
  if (state.usage) {
    const b = document.createElement("span");
    b.className = "footer-badge usage";
    b.innerHTML = icon("chart", "sm") + "<span></span>";
    b.querySelector("span").textContent = `${state.usage.totalTokens} tok · grátis ${state.usage.freeToday}/${state.usage.freeLimit}`;
    b.title = `Uso: ${state.usage.totalTokens} tokens · modelo grátis hoje ${state.usage.freeToday}/${state.usage.freeLimit} (/usage)`;
    box.appendChild(b);
  }
}

/* ---------------- Primeira abertura ---------------- */
async function finishSetup() {
  state = await api("/api/setup", { lang: setupLang, setupDone: true });
  $("setup").classList.add("hidden");
  await showDownload();
  await showLoading();
  enterApp();
}
function showDownload() {
  return new Promise((resolve) => {
    const fast = state.fastSetup;
    const totalMs = fast ? 1200 : 80000;
    const sizes = [4.2, 18.6, 26.4, 6.8, 9.5, 2.1];
    const totalMB = sizes.reduce((a, b) => a + b, 0);
    const items = t().dlItems;
    $("download-sub").textContent = t().dlSub;
    const list = $("download-list");
    list.innerHTML = "";
    items.forEach((name, i) => {
      const li = document.createElement("li");
      li.innerHTML = `<span class="st"></span><span class="nm"></span><span class="sz">${sizes[i].toFixed(1)} MB</span>`;
      li.querySelector(".nm").textContent = name;
      list.appendChild(li);
    });
    $("download").classList.remove("hidden");
    const start = performance.now();
    let done = false;
    const finish = () => {
      if (done) return;
      done = true;
      document.removeEventListener("keydown", onKey);
      clearInterval(timer);
      $("download-fill").style.width = "100%";
      $("download-pct").textContent = "100%";
      setTimeout(() => { $("download").classList.add("hidden"); resolve(); }, fast ? 60 : 450);
    };
    const onKey = (e) => { if (e.key === "Escape") finish(); };
    document.addEventListener("keydown", onKey);
    const tick = () => {
      const p = Math.min(1, (performance.now() - start) / totalMs);
      const eased = 1 - Math.pow(1 - p, 1.35);
      $("download-fill").style.width = (eased * 100).toFixed(1) + "%";
      $("download-pct").textContent = Math.round(eased * 100) + "%";
      $("download-size").textContent = `${(eased * totalMB).toFixed(1)} / ${totalMB.toFixed(1)} MB`;
      const activeIdx = Math.min(items.length - 1, Math.floor(eased * items.length));
      [...list.children].forEach((li, i) => {
        const st = i < activeIdx || p >= 1 ? "done" : i === activeIdx ? "active" : "";
        if (li.dataset.st === st) return;
        li.dataset.st = st;
        li.className = st;
        li.querySelector(".st").innerHTML =
          st === "done" ? icon("check", "sm") : st === "active" ? `<span class="spin">${icon("clock", "sm")}</span>` : icon("clock", "sm");
      });
      if (p >= 1) finish();
    };
    const timer = setInterval(tick, fast ? 40 : 200);
    tick();
  });
}
function showLoading() {
  return new Promise((resolve) => {
    $("loading").classList.remove("hidden");
    const tips = t().tips;
    let step = 0;
    $("loading-tip").textContent = tips[0];
    const timer = setInterval(() => {
      step++;
      $("loading-fill").style.width = Math.min(100, step * 25) + "%";
      $("loading-tip").textContent = tips[step % tips.length];
      if (step >= 4) {
        clearInterval(timer);
        setTimeout(() => { $("loading").classList.add("hidden"); resolve(); }, 300);
      }
    }, state.fastSetup ? 90 : 550);
  });
}

/* ---------------- Sessões (conversas na lateral) ---------------- */
function loadSessions() {
  try { sessions = JSON.parse(localStorage.getItem("freecode.sessions") || "[]"); } catch { sessions = []; }
  if (!sessions.length) sessions = [{ id: Date.now(), title: t().newChat, msgs: [], plan: "" }];
  currentSessionId = sessions[0].id;
  lastPlan = sessions[0].plan || "";
}
function saveSessions() {
  try { localStorage.setItem("freecode.sessions", JSON.stringify(sessions.slice(0, 30))); } catch {}
}
function currentSession() { return sessions.find((s) => s.id === currentSessionId); }
function renderSessions() {
  const nav = $("session-list");
  nav.innerHTML = "";
  sessions.forEach((s) => {
    const btn = document.createElement("button");
    btn.className = "session" + (s.id === currentSessionId ? " active" : "");
    btn.innerHTML = `${icon("message", "sm")}<span class="s-title"></span><span class="s-del" title="Apagar">${icon("trash", "sm")}</span>`;
    btn.querySelector(".s-title").textContent = s.title || t().newChat;
    btn.onclick = () => switchSession(s.id);
    btn.querySelector(".s-del").onclick = (e) => {
      e.stopPropagation();
      sessions = sessions.filter((x) => x.id !== s.id);
      if (!sessions.length) sessions = [{ id: Date.now(), title: t().newChat, msgs: [], plan: "" }];
      if (currentSessionId === s.id) switchSession(sessions[0].id);
      saveSessions(); renderSessions();
    };
    nav.appendChild(btn);
  });
}
async function switchSession(id) {
  currentSessionId = id;
  const s = currentSession();
  lastPlan = s.plan || "";
  await api("/api/restore-history", {
    messages: s.msgs.map((m) => ({ role: m.role, content: m.text })),
    plan: s.plan || "",
  });
  $("chat").innerHTML = "";
  $("chat").classList.add("restoring");
  $("app").classList.toggle("chatting", s.msgs.length > 0);
  s.msgs.forEach((m) => {
    if (m.role === "user") addUserMsg(m.text, false);
    else if (m.role === "plan") addPlanCard(m.text, false);
    else addAssistantMsg(m.text);
  });
  requestAnimationFrame(() => $("chat").classList.remove("restoring"));
  renderSessions();
  if (window.innerWidth <= 820) $("app").classList.add("sidebar-hidden");
  $("input").focus();
}
async function newSession() {
  /* Nova conversa sempre volta pro chat (fecha Empresa/Studio abertos) */
  if (typeof closeEmpresa === "function") closeEmpresa();
  window.FCStudio?.close();
  $("stage")?.classList.remove("hidden");
  const s = { id: Date.now(), title: t().newChat, msgs: [], plan: "" };
  sessions.unshift(s);
  // padrões configurados valem pra conversa nova
  if (state.defaultProvider && state.defaultModel) {
    state = await api("/api/select-model", { provider: state.defaultProvider, model: state.defaultModel });
  }
  if (state.defaultEffort) state = await api("/api/config", { effort: state.defaultEffort });
  saveSessions();
  await switchSession(s.id);
  renderComposer(); updateBanner();
}
function recordMsg(role, text) {
  const s = currentSession();
  if (!s) return;
  s.msgs.push({ role, text });
  if (role === "user" && s.msgs.filter((m) => m.role === "user").length === 1) {
    s.title = text.slice(0, 42);
  }
  if (role === "plan") s.plan = text;
  saveSessions(); renderSessions();
}

/* ---------------- App / composer ---------------- */
function currentModel() {
  const pc = state.providers[state.provider] || {};
  const found = state.catalog.find((m) => m.provider === state.provider && m.id === pc.model);
  if (found) return found;
  // v1.2 Infinity: nome inteiro no chip mesmo se o catálogo não trouxer a entrada
  if (state.provider === "infinity")
    return { id: "infinity-auto", name: "Infinity (automático)", provider: "infinity" };
  return { id: pc.model || "modelo", name: pc.model || "Modelo", provider: state.provider };
}
/* v1.2 Infinity (v12.js): gancho mínimo pra camada nova aplicar o estado
   devolvido por /api/select-model e /api/state sem recarregar a página. */
window.fcState = () => state;
window.fcSendMessage = (text) => sendMessage(text); // v1.3 Modo Jogo: prompts prontos
window.fcApplyState = (s) => {
  if (!s || typeof s !== "object" || !Array.isArray(s.catalog)) return;
  state = s; renderComposer(); updateBanner();
};
function updateBanner() {
  const need = !state.configured;
  $("api-banner").classList.toggle("hidden", !need);
  if (need) $("api-banner-text").textContent =
    "Esse modelo precisa de chave (ou do endpoint completo, tipo o Account ID da Cloudflare). Conecte em Configurações → API Keys — ou use o Infinity (automático), que já funciona sem chave.";
}
function enterApp() {
  applyI18n(); paintStaticIcons();
  $("app").classList.remove("hidden");
  if (window.innerWidth <= 820) $("app").classList.add("sidebar-hidden");
  $("version-badge").textContent = state.version;
  $("hero-version").textContent = state.version;
  loadSessions();
  renderSessions();
  const s = currentSession();
  if (s && s.msgs.length) switchSession(s.id);
  updateBanner();
  renderComposer();
  renderBadges();
  connectEvents();
  if (state.updateURL) {
    api("/api/update/check", {}).then((r) => {
      if (r.updateAvailable) addInfoMsg(r.message + (r.url ? " Baixe em: " + r.url : ""));
    }).catch(() => {});
  }
  $("input").focus();
}
let eventsConnected = false;
function connectEvents() {
  if (eventsConnected) return;
  eventsConnected = true;
  const es = new EventSource("/api/events");
  es.onmessage = (e) => {
    let ev;
    try { ev = JSON.parse(e.data); } catch { return; }
    if (ev.type === "approval") { showApproval(ev); scrollChat(); }
    else if (ev.type === "diff") { addDiffCard(ev); }
    else if (ev.type === "terminal") { appendTerminal(ev.text); }
    else if (ev.type === "info") { addInfoMsg(ev.text); }
    else if (ev.type === "usage" && ev.summary) { state.usage = ev.summary; renderBadges(); }
    else if ((ev.type === "team" || ev.type === "agent_status") && window.onTeamEvent) { window.onTeamEvent(ev); }
  };
}
function renderComposer() {
  $("mode-label").textContent = state.mode === "plan" ? "Plan" : state.mode === "spec" ? "Spec" : "Build";
  const mi = state.mode === "plan" || state.mode === "spec" ? "list" : "hammer";
  if ($("mode-icon").dataset.ic !== mi) { $("mode-icon").innerHTML = icon(mi, "sm"); $("mode-icon").dataset.ic = mi; }
  const cm = currentModel();
  $("model-label").textContent = cm.name;
  const provName = (state.presets.find((p) => p.id === state.provider) || {}).name ||
    (state.provider === "infinity" ? "Infinity" : state.provider);
  /* v1.2.2: provedor repetido no nome (Infinity (automático) · Infinity)
     não aparece de novo no chip — era o que invadia o esforço (noxx). */
  const provShort = provName.replace(/\s*\(.*\)$/, "");
  const provRedundante = !provShort ||
    cm.name.toLowerCase().includes(provShort.toLowerCase());
  const mp = $("model-provider");
  if (mp) mp.textContent = provRedundante ? "" : "· " + provShort;
  $("model-btn").classList.toggle("v12-infinity", state.provider === "infinity");
  $("model-btn").title = "Modelo atual: " + cm.name +
    (provRedundante ? "" : " (" + provName + ")") + " — clique pra trocar";
  $("model-btn").setAttribute("aria-label", "Modelo atual: " + cm.name +
    (provRedundante ? "" : ", provedor " + provName) + ". Trocar modelo");
  $("effort-label").textContent = state.effort;
  $("mode-btn").classList.toggle("plan-active", state.mode === "plan");
  renderBadges();
}
function closePopovers() {
  ["model-picker", "effort-picker", "mode-picker", "slash-pop"].forEach((id) => $(id).classList.add("hidden"));
}
function positionPopover(el, anchorBtn) {
  const wrap = $("composer-wrap").getBoundingClientRect();
  const popW = el.offsetWidth || 380;
  let left = 0;
  if (anchorBtn) left = anchorBtn.getBoundingClientRect().left - wrap.left;
  left = Math.max(0, Math.min(left, Math.max(0, wrap.width - popW)));
  el.style.left = left + "px";
}
// Abre (montando o conteúdo ANTES de mostrar, pra animação não piscar vazia)
// ou fecha se já estava aberto. Retorna true se abriu.
function togglePopover(id, anchorBtn, build) {
  const el = $(id);
  const wasHidden = el.classList.contains("hidden");
  closePopovers();
  if (!wasHidden) return false;
  if (build) build();
  el.classList.remove("hidden");
  positionPopover(el, anchorBtn);
  return true;
}
document.addEventListener("click", (e) => {
  if (!e.target.closest?.("#composer-wrap")) closePopovers();
});
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape" && !e.target.closest?.("#input")) closePopovers();
});
window.addEventListener("resize", closePopovers);

function modelRow(m) {
  const pc = state.providers[state.provider] || {};
  const selected = m.provider === state.provider && m.id === pc.model;
  const btn = document.createElement("button");
  btn.className = "model-row" + (selected ? " sel" : "");
  btn.title = m.note || "";
  const badges = [];
  const hasKey = !!state.providers[m.provider]?.hasKey;
  if (m.ready) badges.push(`<span class="badge ready">${icon("zap", "sm")}${t().ready}</span>`);
  else if (m.local) badges.push(`<span class="badge">${icon("monitor", "sm")}${t().needLocal}</span>`);
  else if (m.provider === "custom") badges.push(`<span class="badge need">${icon("key", "sm")}${t().yourKey}</span>`);
  else if (m.needKey && hasKey) badges.push(`<span class="badge ready">${icon("check", "sm")}${t().connected}</span>`);
  else if (m.needKey) badges.push(`<span class="badge need">${icon("key", "sm")}${t().needKey}</span>`);
  if (m.default) badges.push(`<span class="badge">${t().standard}</span>`);
  if (m.vision) badges.push(`<span class="badge">${icon("eye", "sm")}visão</span>`);
  btn.innerHTML = `<span class="check">${selected ? icon("check", "sm") : ""}</span>
    <span class="mname"></span><span class="mprov"></span>${badges.join("")}`;
  btn.querySelector(".mname").textContent = m.name;
  btn.querySelector(".mprov").textContent = m.providerName;
  btn.onclick = async () => {
    state = await api("/api/select-model", { provider: m.provider, model: m.id });
    closePopovers(); renderComposer(); updateBanner();
    $("input").focus();
  };
  return btn;
}
function providerConnected(pid) {
  const pc = state.providers[pid] || {};
  return !!(pc.connected || pc.hasKey);
}
function modelVisible(m) {
  // Regra do Nick: sem chave, só Free-Models. Provedor só aparece depois
  // de conectado em Configurações → API Keys.
  return m.ready || providerConnected(m.provider);
}
function renderModelList(filter = "") {
  const list = $("model-list");
  list.innerHTML = "";
  const q = filter.trim().toLowerCase();
  const match = (m) => modelVisible(m) && (!q || (m.name + " " + m.id + " " + m.providerName).toLowerCase().includes(q));
  let any = false;
  const freeModels = state.catalog.filter((m) => m.ready && match(m));
  if (freeModels.length) {
    const h = document.createElement("div");
    h.className = "picker-section free-models";
    h.innerHTML = icon("zap", "sm") + `<span>Free-Models</span><span class="picker-count"></span>`;
    h.querySelector(".picker-count").textContent = freeModels.length + " " + (t().modelsCount || "modelos");
    list.appendChild(h);
    freeModels.forEach((m) => { list.appendChild(modelRow(m)); any = true; });
  }
  [...new Set(state.catalog.map((m) => m.provider))].forEach((provId) => {
    if (!providerConnected(provId)) return;
    const models = state.catalog.filter((m) => m.provider === provId && !m.ready && match(m));
    if (!models.length) return;
    const h = document.createElement("div");
    h.className = "picker-section";
    h.innerHTML = icon("cpu", "sm") + `<span></span><span class="picker-count"></span>`;
    h.querySelector("span").textContent = models[0].providerName;
    h.querySelector(".picker-count").textContent = models.length + " " + (t().modelsCount || "modelos");
    list.appendChild(h);
    models.forEach((m) => { list.appendChild(modelRow(m)); any = true; });
  });
  // Rodapé do seletor: onde conectar mais provedores
  const foot = document.createElement("button");
  foot.className = "picker-foot";
  foot.innerHTML = icon("key", "sm") + `<span></span>`;
  foot.querySelector("span").textContent = "Conectar mais provedores em Configurações → API Keys";
  foot.onclick = () => { closePopovers(); openSettings("api"); };
  list.appendChild(foot);
  if (!any) {
    const div = document.createElement("div");
    div.className = "picker-empty";
    div.textContent = t().noModels;
    list.appendChild(div);
  }
}
function openModelPicker() {
  const opened = togglePopover("model-picker", $("model-btn"), () => {
    $("model-search").value = "";
    renderModelList();
  });
  if (opened) $("model-search").focus();
  else $("input").focus();
}
$("model-btn").onclick = openModelPicker;
$("model-search").addEventListener("input", (e) => renderModelList(e.target.value));
$("picker-add").onclick = () => { closePopovers(); openSettings("api"); };

$("effort-btn").onclick = () => {
  const opened = togglePopover("effort-picker", $("effort-btn"), () => {
    const box = $("effort-picker");
    box.innerHTML = "";
    state.efforts.forEach((e) => {
      const btn = document.createElement("button");
      btn.className = "opt-row" + (e.id === state.effort ? " sel" : "");
      btn.dataset.effort = e.id;
      btn.innerHTML = `<span class="check">${e.id === state.effort ? icon("check", "sm") : ""}</span><span><b>${icon("gauge", "sm")}<span></span></b><p></p></span>`;
      btn.querySelector("b span").textContent = e.label;
      btn.querySelector("p").textContent = e.desc;
      btn.onclick = async () => {
        const prev = state.effort;
        state.effort = e.id;              // aplica na hora, sem esperar a rede
        closePopovers(); renderComposer(); $("input").focus();
        try { state = await api("/api/config", { effort: e.id }); }
        catch { state.effort = prev; }
        renderComposer();
      };
      box.appendChild(btn);
    });
  });
  if (!opened) $("input").focus();
};
async function setMode(mode) {
  state = await api("/api/config", { mode });
  renderComposer();
}
$("mode-btn").onclick = () => {
  const opened = togglePopover("mode-picker", $("mode-btn"), () => {
    const box = $("mode-picker");
    box.innerHTML = "";
    [["build", "Build", t().buildDesc, "hammer"], ["plan", "Plan", t().planDesc, "list"], ["spec", "Spec", "Spec completa aprovada seção por seção antes de codificar", "list"]].forEach(([id, label, desc, ic]) => {
      const btn = document.createElement("button");
      btn.className = "opt-row" + (state.mode === id ? " sel" : "");
      btn.innerHTML = `<span class="check">${state.mode === id ? icon("check", "sm") : ""}</span><span><b>${icon(ic, "sm")}<span></span></b><p></p></span>`;
      btn.querySelector("b span").textContent = label;
      btn.querySelector("p").textContent = desc;
      btn.onclick = async () => { closePopovers(); await setMode(id); $("input").focus(); };
      box.appendChild(btn);
    });
  });
  if (!opened) $("input").focus();
};
$("custom-btn").onclick = () => openSettings("api");
$("api-banner-btn").onclick = () => openSettings("api");
$("new-chat-btn").onclick = newSession;
$("side-new").onclick = newSession;
$("sidebar-toggle").onclick = () => $("app").classList.toggle("sidebar-hidden");
$("voice-toggle").onclick = async () => {
  state.voiceOut = !state.voiceOut;
  if (!state.voiceOut) speechSynthesis.cancel();
  state = await api("/api/config", { voiceOut: state.voiceOut });
  paintStaticIcons();
};

/* ---------------- Chat ---------------- */
function escapeHtml(s) {
  return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
}
function renderMarkdown(text) {
  const parts = text.split(/```(\w*)\n?/);
  let html = "";
  for (let i = 0; i < parts.length; i++) {
    if (i % 3 === 2) html += `<pre><code>${escapeHtml(parts[i])}</code></pre>`;
    else if (i % 3 === 0) {
      html += escapeHtml(parts[i])
        .replace(/`([^`]+)`/g, "<code>$1</code>")
        .replace(/\*\*([^*]+)\*\*/g, "<b>$1</b>")
        .replace(/\n/g, "<br>");
    }
  }
  return html;
}
let scrollQueued = false;
function scrollChat(smooth = false) {
  if (scrollQueued) return;
  scrollQueued = true;
  requestAnimationFrame(() => {
    scrollQueued = false;
    const chat = $("chat");
    chat.scrollTo({ top: chat.scrollHeight, behavior: smooth && state?.animations !== false ? "smooth" : "auto" });
  });
}
function addUserMsg(text, record = true) {
  if (text.length > 600) {
    const full = text;
    text = text.slice(0, 600) + "\n\n… (mensagem longa de " +
      full.length.toLocaleString("pt-BR") + " caracteres — enviada inteira)";
  }
  $("app").classList.add("chatting");
  const div = document.createElement("div");
  div.className = "msg user";
  div.textContent = text;
  $("chat").appendChild(div);
  scrollChat();
  if (record) recordMsg("user", text);
}
function addAssistantMsg(text) {
  $("app").classList.add("chatting");
  const div = document.createElement("div");
  div.className = "msg assistant";
  div.innerHTML = renderMarkdown(text);
  $("chat").appendChild(div);
  scrollChat();
  return div;
}
function addInfoMsg(text, withApiBtn = false) {
  $("app").classList.add("chatting");
  const div = document.createElement("div");
  div.className = "msg " + (withApiBtn ? "error" : "info");
  div.innerHTML = `<span></span>`;
  div.querySelector("span").textContent = text;
  if (withApiBtn) {
    const btn = document.createElement("button");
    btn.className = "btn-secondary";
    btn.innerHTML = icon("key", "sm") + `<span>${t().connectApi}</span>`;
    btn.onclick = () => openSettings("api");
    div.appendChild(btn);
  }
  $("chat").appendChild(div);
  scrollChat();
}
function addPlanCard(planText, record = true) {
  $("app").classList.add("chatting");
  lastPlan = planText;
  const card = document.createElement("div");
  card.className = "plan-card";
  card.innerHTML = `<h4>${icon("list")}<span></span></h4><div class="plan-body"></div>
    <div class="actions"><button class="btn-allow">${icon("play", "sm")}<span></span></button></div>`;
  card.querySelector("h4 span").textContent = t().planTitle;
  card.querySelector(".plan-body").innerHTML = renderMarkdown(planText);
  const btn = card.querySelector(".btn-allow");
  btn.querySelector("span").textContent = t().startBtn;
  btn.onclick = () => { btn.disabled = true; sendMessage("/start"); };
  $("chat").appendChild(card);
  scrollChat();
  if (record) recordMsg("plan", planText);
}
function speak(text) {
  if (!state.voiceOut || !("speechSynthesis" in window)) return;
  const clean = text.replace(/```[\s\S]*?```/g, " ").replace(/[#*`>]/g, "").trim();
  if (!clean) return;
  speechSynthesis.cancel();
  const utter = new SpeechSynthesisUtterance(clean.slice(0, 1200));
  utter.lang = { pt: "pt-BR", en: "en-US", es: "es-ES" }[state.lang] || "pt-BR";
  utter.rate = state.voiceRate || 1;
  speechSynthesis.speak(utter);
}

/* Anexos do composer: @arquivos (contexto) e imagens (visão) */
let attachFiles = [];   // caminhos @
let attachImages = [];  // {name, dataUrl}
function renderAttachChips() {
  const box = $("attach-chips");
  box.innerHTML = "";
  box.classList.toggle("hidden", !attachFiles.length && !attachImages.length);
  attachFiles.forEach((p, i) => {
    const chip = document.createElement("span");
    chip.className = "attach-chip";
    chip.innerHTML = icon("file", "sm") + `<span></span><button title="Remover">${icon("x", "sm")}</button>`;
    chip.querySelector("span").textContent = "@" + p;
    chip.querySelector("button").onclick = () => { attachFiles.splice(i, 1); renderAttachChips(); };
    box.appendChild(chip);
  });
  attachImages.forEach((img, i) => {
    const chip = document.createElement("span");
    chip.className = "attach-chip";
    chip.innerHTML = `<img alt=""><span></span><button title="Remover">${icon("x", "sm")}</button>`;
    chip.querySelector("img").src = img.dataUrl;
    chip.querySelector("span").textContent = img.name;
    chip.querySelector("button").onclick = () => { attachImages.splice(i, 1); renderAttachChips(); };
    box.appendChild(chip);
  });
}
function addImageFile(file) {
  if (!file || !file.type.startsWith("image/")) return;
  if (file.size > 4 * 1024 * 1024) {
    addInfoMsg("Imagem grande demais (limite de 4 MB). Reduza ou recorte e tente de novo.");
    return;
  }
  const reader = new FileReader();
  reader.onload = () => {
    attachImages.push({ name: file.name || "imagem.png", dataUrl: reader.result });
    renderAttachChips();
    const m = currentModel();
    if (!m.vision) {
      addInfoMsg(`Aviso: o modelo atual (${m.name}) não enxerga imagem. Troque pra um com selo "visão" no seletor (ex.: Gemma 4) — senão o envio é recusado, sem fingir que viu.`);
    }
    $("input").focus();
  };
  reader.readAsDataURL(file);
}
$("attach-btn").onclick = () => $("image-input").click();
$("image-input").addEventListener("change", (e) => {
  [...e.target.files].forEach(addImageFile);
  e.target.value = "";
});
$("input").addEventListener("paste", (e) => {
  const files = [...(e.clipboardData?.files || [])].filter((f) => f.type.startsWith("image/"));
  if (files.length) { e.preventDefault(); files.forEach(addImageFile); }
});
$("composer").addEventListener("dragover", (e) => e.preventDefault());
$("composer").addEventListener("drop", (e) => {
  e.preventDefault();
  [...(e.dataTransfer?.files || [])].forEach(addImageFile);
});

/* Terminal integrado */
function appendTerminal(line) {
  const log = $("terminal-log");
  log.textContent += (log.textContent ? "\n" : "") + line;
  if (log.textContent.length > 60000) log.textContent = log.textContent.slice(-50000);
  log.scrollTop = log.scrollHeight;
}
$("terminal-toggle").onclick = () => $("terminal-panel").classList.toggle("hidden");
$("term-close").onclick = () => $("terminal-panel").classList.add("hidden");
$("term-clear").onclick = () => { $("terminal-log").textContent = ""; };
$("term-test").onclick = () => runTests();
function runTests() {
  $("terminal-panel").classList.remove("hidden");
  const cmd = state.testCommand;
  if (!cmd) {
    addInfoMsg("Não achei comando de testes conhecido neste projeto (npm test, go test, pytest, cargo test, make test). Peça no chat o comando que você usa.");
    return;
  }
  sendMessage(`Rode os testes do projeto com o comando \`${cmd}\` usando run_command. Se falhar, leia o erro, corrija o código e rode de novo, repetindo até passar ou até o limite de voltas do esforço. No fim, resuma o resultado real dos testes.`);
}

/* Diff visual */
function diffHtml(diff) {
  const box = document.createElement("div");
  box.className = "diff-box";
  (diff || []).forEach((d) => {
    const line = document.createElement("div");
    line.className = "diff-line " + d.kind;
    line.textContent = (d.kind === "add" ? "+ " : d.kind === "del" ? "− " : "  ") + d.text;
    box.appendChild(line);
  });
  return box;
}
function addDiffCard(ev, container) {
  $("app").classList.add("chatting");
  const card = document.createElement("div");
  card.className = "diff-card";
  card.innerHTML = `<h4>${icon("file")}<span></span></h4>`;
  card.querySelector("h4 span").textContent = `${ev.title} alterado (${ev.detail})`;
  card.appendChild(diffHtml(ev.diff));
  const actions = document.createElement("div");
  actions.className = "actions";
  const undoBtn = document.createElement("button");
  undoBtn.className = "btn-deny";
  undoBtn.innerHTML = icon("undo", "sm") + "<span>Desfazer (/undo)</span>";
  undoBtn.onclick = async () => {
    const r = await api("/api/undo", {});
    addInfoMsg(r.message);
    undoBtn.disabled = true;
  };
  actions.appendChild(undoBtn);
  card.appendChild(actions);
  (container || $("chat")).appendChild(card);
  if (!container) scrollChat();
}

let sending = false;
async function sendMessage(text) {
  text = (text ?? $("input").value).trim();
  if ((!text && !attachImages.length && !attachFiles.length) || sending) return;
  if (!text) text = attachImages.length ? "Analise esta imagem." : "Olhe os arquivos anexados.";
  if (text.startsWith("/") && text !== "/start") { handleSlash(text); return; }
  const teamMatch = text.match(/^(?:usa|use|usar|chama|chame)\s+(?:os\s+)?subagentes?\s+(?:pra|para|pro)\s+(.+)$/is) ||
    text.match(/^subagentes?\s*:\s*(.+)$/is);
  if (teamMatch && window.runTeamInChat) {
    $("input").value = ""; autoGrow(); hideSlash();
    addUserMsg(text);
    window.runTeamInChat(teamMatch[1].trim());
    return;
  }
  if (text === "/start" && !lastPlan) {
    $("input").value = ""; autoGrow(); hideSlash();
    addUserMsg("/start");
    addInfoMsg(t().noPlan);
    return;
  }
  /* Texto gigante (>120 mil caracteres): vira arquivo no projeto e vai
     como anexo — enviar direto estoura o contexto do modelo grátis e
     parecia que "não enviava". Se salvar falhar, avisa e mantém o texto. */
  let longFile = null;
  if (text.length > LONG_TEXT_CHARS) {
    longFile = "texto-longo-" + new Date().toISOString().replace(/[:.]/g, "-") + ".txt";
    try {
      const r = await api("/api/ide/write", { path: longFile, content: text });
      if (r && r.ok === false) throw new Error(r.error || "não consegui salvar");
    } catch (e) {
      addInfoMsg("Seu texto tem " + text.length.toLocaleString("pt-BR") +
        " caracteres e não consegui salvar como arquivo pra anexar (" + e.message +
        "). O texto continua na caixa — tente enviar em partes menores.");
      return;
    }
    text = "Leia o arquivo anexado " + longFile + " (" +
      text.length.toLocaleString("pt-BR") +
      " caracteres, enviado como arquivo porque é longo demais pra mensagem) e responda sobre ele.";
  }
  sending = true;
  $("send-btn").disabled = true;
  const sentAttach = { files: attachFiles, images: attachImages };
  attachFiles = []; attachImages = []; renderAttachChips();
  $("input").value = "";
  autoGrow(); hideSlash();
  addUserMsg(text);

  const thinking = document.createElement("div");
  thinking.className = "thinking";
  thinking.innerHTML = `<span></span><span class="dots"><i></i><i></i><i></i></span>`;
  thinking.querySelector("span").textContent = t().thinking;
  $("chat").appendChild(thinking);
  scrollChat();

  let assistantDiv = null;
  let fullText = "";
  let planText = "";
  const ensureAssistant = () => {
    if (!assistantDiv) {
      thinking.remove();
      assistantDiv = document.createElement("div");
      assistantDiv.className = "msg assistant";
      $("chat").appendChild(assistantDiv);
    }
    return assistantDiv;
  };

  try {
    const res = await fetch("/api/chat", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ message: text, effort: state.effort, mode: state.mode, provider: state.provider, model: (state.providers[state.provider] || {}).model, attachments: longFile ? [...sentAttach.files, longFile] : sentAttach.files, images: sentAttach.images.map((i) => i.dataUrl) }),
    });
    if (!res.ok || !res.body) {
      const detail = await res.text().catch(() => "");
      throw new Error("o FreeCode local recusou o envio (HTTP " + res.status + ")" +
        (detail ? ": " + detail.slice(0, 200) : "") +
        ". Seu texto foi: " + text.slice(0, 120) + (text.length > 120 ? "…" : ""));
    }
    const reader = res.body.getReader();
    const decoder = new TextDecoder();
    let buffer = "";
    while (true) {
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split("\n");
      buffer = lines.pop();
      for (const line of lines) {
        if (!line.startsWith("data:")) continue;
        const ev = JSON.parse(line.slice(5));
        if (ev.type === "token") {
          fullText += ev.text;
          ensureAssistant().innerHTML = renderMarkdown(fullText) + '<span class="cursor-blink"></span>';
          scrollChat();
        } else if (ev.type === "tool") {
          thinking.remove();
          if (assistantDiv) assistantDiv.innerHTML = renderMarkdown(fullText);
          const tl = document.createElement("div");
          tl.className = "tool-line";
          tl.innerHTML = icon("terminal", "sm") + `<span></span>`;
          tl.querySelector("span").textContent = ev.text;
          $("chat").appendChild(tl);
          assistantDiv = null; fullText = "";
          scrollChat();
        } else if (ev.type === "diff") {
          thinking.remove();
          addDiffCard(ev);
        } else if (ev.type === "terminal") {
          appendTerminal(ev.text);
        } else if (ev.type === "usage") {
          if (ev.summary) { state.usage = ev.summary; renderBadges(); }
        } else if (ev.type === "approval") {
          thinking.remove();
          if (assistantDiv) assistantDiv.innerHTML = renderMarkdown(fullText);
          showApproval(ev);
          scrollChat();
        } else if (ev.type === "plan") {
          planText = ev.text;
        } else if (ev.type === "mode") {
          state.mode = ev.text;
          renderComposer();
        } else if (ev.type === "done") {
          thinking.remove();
          const finalText = fullText || ev.text || "";
          if (planText) {
            if (assistantDiv) assistantDiv.remove();
            addPlanCard(planText);
          } else if (finalText) {
            ensureAssistant().innerHTML = renderMarkdown(finalText);
            recordMsg("assistant", finalText);
          }
          speak(finalText);
          scrollChat();
        } else if (ev.type === "needs_api") {
          thinking.remove();
          addInfoMsg(ev.text, true);
        } else if (ev.type === "info") {
          thinking.remove();
          addInfoMsg(ev.text);
        } else if (ev.type === "error") {
          thinking.remove();
          addInfoMsg(ev.text, /API Keys|chave/i.test(ev.text));
        }
      }
    }
  } catch (e) {
    thinking.remove();
    addInfoMsg("Não consegui falar com o FreeCode local. Feche e abra o app de novo. (" + e.message + ")");
  }
  sending = false;
  $("send-btn").disabled = false;
  $("input").focus();
}

function showApproval(ev, container) {
  const card = document.createElement("div");
  card.className = "approval";
  card.innerHTML = `
    <h4>${icon("alert")}<span></span></h4>
    <pre></pre>
    <div class="actions">
      <button class="btn-deny">${icon("x", "sm")}<span>${escapeHtml(t().deny)}</span></button>
      <button class="btn-allow">${icon("check", "sm")}<span>${escapeHtml(t().allow)}</span></button>
    </div>`;
  card.querySelector("h4 span").textContent = t().approvalNeeded + ": " + ev.title;
  card.querySelector("pre").textContent = ev.detail;
  if (ev.diff && ev.diff.length) {
    card.querySelector("pre").replaceWith(diffHtml(ev.diff));
  }
  const decide = async (allow) => {
    card.querySelector(".actions").outerHTML =
      `<p class="verdict">${icon(allow ? "check" : "x", "sm")}<span>${allow ? t().allowed : t().denied}</span></p>`;
    await api("/api/approve", { id: ev.id, allow });
  };
  if (ev.agentName) card.querySelector("h4 span").textContent += " · " + ev.agentName;
  // Teste visual: se houver captura antes/depois recente, mostra no cartão.
  fetch("/api/v10/visual/history").then((r) => r.json()).then((data) => {
    const hist = data.history || [];
    const before = hist.find((h) => h.phase === "before");
    const after = hist.find((h) => h.phase === "after");
    if (!before && !after) return;
    const box = document.createElement("div");
    box.className = "approval-visual";
    box.style.cssText = "display:flex;gap:8px;margin:8px 0;flex-wrap:wrap";
    [[before, "Antes"], [after, "Depois"]].forEach(([cap, label]) => {
      if (!cap) return;
      const fig = document.createElement("figure");
      fig.style.cssText = "margin:0;flex:1 1 160px;min-width:0";
      const img = document.createElement("img");
      img.src = cap.image; img.alt = label + ": " + (cap.title || "");
      img.style.cssText = "width:100%;border:1px solid var(--border,#444);border-radius:8px;display:block";
      const capEl = document.createElement("figcaption");
      capEl.textContent = label + " — teste visual";
      capEl.style.cssText = "font-size:12px;opacity:.75;margin-top:4px";
      fig.append(img, capEl); box.appendChild(fig);
    });
    card.querySelector(".actions")?.before(box);
  }).catch(() => {});
  card.querySelector(".btn-allow").onclick = () => decide(true);
  card.querySelector(".btn-deny").onclick = () => decide(false);
  (container || $("chat")).appendChild(card);
}

/* ---------------- Autocomplete: / comandos, /skill nome, @arquivos ----------------
   Mesmo padrão sem bugs: hover só troca a seleção (nunca reconstrói a
   lista), guarda contra hover fantasma após setas, mousedown seleciona. */
let ac = { kind: null, items: [], sel: 0, sig: "" };
let slashHoverGuardUntil = 0;
const SLASH_NEEDS_ARG = new Set(["/model", "/provider", "/effort", "/mode", "/voice", "/skill", "/goal", "/grill-me", "/modo", "/melhorar"]);
function slashMatches() {
  const v = $("input").value;
  if (!v.startsWith("/") || v.includes(" ") || v.includes("\n")) return [];
  return SLASH.filter((c) => c.startsWith(v.toLowerCase()));
}
function slashIsOpen() { return ac.kind !== null && !$("slash-pop").classList.contains("hidden"); }
function hideSlash() { $("slash-pop").classList.add("hidden"); ac = { kind: null, items: [], sel: 0, sig: "" }; }
function paintSlashSel() {
  [...$("slash-pop").children].forEach((row, i) => row.classList.toggle("sel", i === ac.sel));
  const row = $("slash-pop").children[ac.sel];
  if (row) row.scrollIntoView({ block: "nearest" });
}
function pickSlash(cmd) {
  hideSlash();
  if (SLASH_NEEDS_ARG.has(cmd)) {
    $("input").value = cmd + " ";
    autoGrow();
    $("input").focus();
    renderSlash();
    return;
  }
  $("input").value = cmd;
  sendMessage(cmd);
}
function pickAc(item) {
  if (ac.kind === "slash") { pickSlash(item.value); return; }
  if (ac.kind === "skill") {
    hideSlash();
    $("input").value = "/skill " + item.value;
    sendMessage("/skill " + item.value);
    return;
  }
  if (ac.kind === "at") {
    const input = $("input");
    const upto = input.value.slice(0, input.selectionStart ?? input.value.length);
    const rest = input.value.slice(input.selectionStart ?? input.value.length);
    const cleaned = upto.replace(/@[^\s@]*$/, "");
    input.value = cleaned + rest;
    if (!attachFiles.includes(item.value)) attachFiles.push(item.value);
    renderAttachChips();
    hideSlash();
    autoGrow();
    input.focus();
  }
}
function renderAc(kind, items) {
  const pop = $("slash-pop");
  if (!items.length) { hideSlash(); return; }
  const sig = kind + ":" + items.map((i) => i.value).join(",");
  if (sig !== ac.sig) { ac.sel = 0; }
  ac.kind = kind; ac.items = items; ac.sig = sig;
  ac.sel = Math.max(0, Math.min(ac.sel, items.length - 1));
  const current = [...pop.children].map((r) => r.dataset.value).join(",");
  if (current !== items.map((i) => i.value).join(",")) {
    pop.innerHTML = "";
    items.forEach((item, i) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "slash-row";
      btn.dataset.value = item.value;
      btn.innerHTML = `<span class="s-ic">${icon(item.icon || "terminal", "sm")}</span><code></code><span></span>`;
      btn.querySelector("code").textContent = item.label;
      btn.querySelector("span:last-child").textContent = item.desc || "";
      btn.onmouseenter = () => { if (Date.now() < slashHoverGuardUntil) return; if (ac.sel !== i) { ac.sel = i; paintSlashSel(); } };
      btn.onmousedown = (e) => { e.preventDefault(); pickAc(item); };
      pop.appendChild(btn);
    });
  }
  if (pop.classList.contains("hidden")) {
    ["model-picker", "effort-picker", "mode-picker"].forEach((id) => $(id).classList.add("hidden"));
    pop.classList.remove("hidden");
    positionPopover(pop, null);
    pop.scrollTop = 0;
  }
  paintSlashSel();
}
let atFetchSeq = 0;
function renderSlash() {
  const v = $("input").value;
  // /skill <nome>
  const skillMatch = v.match(/^\/skill\s+(\S*)$/);
  if (skillMatch) {
    const q = skillMatch[1].toLowerCase();
    const items = (state.skills || [])
      .filter((sk) => sk.name.includes(q))
      .map((sk) => ({ value: sk.name, label: sk.name, desc: sk.desc + (state.activeSkill === sk.name ? " (ativa)" : ""), icon: "wand" }));
    if ("off".includes(q) && q) items.push({ value: "off", label: "off", desc: "desativar a skill atual", icon: "x" });
    renderAc("skill", items);
    return;
  }
  // @arquivo (token no fim, antes do cursor)
  const input = $("input");
  const upto = v.slice(0, input.selectionStart ?? v.length);
  const atMatch = upto.match(/(?:^|\s)@([^\s@]*)$/);
  if (atMatch && !v.startsWith("/")) {
    const q = atMatch[1];
    const seq = ++atFetchSeq;
    fetch("/api/files?q=" + encodeURIComponent(q)).then((r) => r.json()).then((data) => {
      if (seq !== atFetchSeq) return;
      const items = (data.files || []).map((f) => ({
        value: f.path, label: "@" + f.path, desc: f.dir ? "pasta" : "arquivo — anexa o conteúdo",
        icon: f.dir ? "folder" : "file",
      }));
      renderAc("at", items);
    }).catch(() => hideSlash());
    return;
  }
  const matches = slashMatches();
  renderAc("slash", matches.map((c) => ({ value: c, label: c, desc: t().cmdDesc[c] || "", icon: "terminal" })));
}
async function handleSlash(text) {
  const [cmd, ...rest] = text.split(/\s+/);
  const arg = rest.join(" ");
  $("input").value = ""; autoGrow(); hideSlash();
  addUserMsg(text);
  switch (cmd) {
    case "/help":
      addAssistantMsg(SLASH.map((c) => `\`${c}\` — ${t().cmdDesc[c] || ""}`).join("\n"));
      break;
    case "/plan": await setMode("plan"); addInfoMsg("Modo Plan: eu só leio e planejo, não executo nada. Depois /start pra executar."); break;
    case "/build": await setMode("build"); addInfoMsg("Modo Build: executo com a sua aprovação."); break;
    case "/spec": await setMode("spec"); window.fcV10?.open("spec"); addInfoMsg("Modo Spec: descreva a ideia, aprove cada seção e só depois eu codifico seguindo a spec."); break;
    case "/publicar": window.fcV10?.open("publicar"); break;
    case "/backup": window.fcV10?.open("backup"); break;
    case "/visual": window.fcV10?.open("visual"); break;
    case "/celular": window.fcV10?.open("celular"); break;
    case "/mode":
      if (arg === "plan" || arg === "build" || arg === "spec") await setMode(arg);
      addInfoMsg("Modo atual: " + state.mode);
      break;
    case "/models": openModelPicker(); break;
    case "/model": {
      if (arg) {
        const m = state.catalog.find((x) => x.id === arg || x.name.toLowerCase() === arg.toLowerCase());
        if (m) { state = await api("/api/select-model", { provider: m.provider, model: m.id }); renderComposer(); updateBanner(); }
      }
      addInfoMsg("Modelo atual: " + currentModel().name + " (" + currentModel().id + ")");
      break;
    }
    case "/provider": {
      if (arg && state.presets.some((p) => p.id === arg)) {
        state = await api("/api/config", { provider: arg });
        renderComposer(); updateBanner();
      }
      addInfoMsg("Provedor atual: " + state.provider + " · modelo: " + currentModel().name);
      break;
    }
    case "/effort": {
      if (arg && state.efforts.some((e) => e.id === arg)) {
        state = await api("/api/config", { effort: arg });
        renderComposer();
      }
      addInfoMsg("Esforço atual: " + state.effort);
      break;
    }
    case "/mcp": openSettings("mcp"); break;
    case "/mcps": window.fcV11?.open(); break;
    case "/jogo": window.fcV13?.open(); break;
    case "/video": window.fcV13?.openVideo(); break;
    case "/show": window.fcV14?.open(); break;
    case "/apoiadores": window.fcApoiadores?.open(); break;
    case "/fabrica": window.fcV15?.open(); break;
    case "/fabrica-agentes": window.fcV15?.open("agentes"); break;
    case "/pesquisa": window.fcV16?.open("pesquisa", arg); break;
    case "/seguro": window.fcV16?.open("seguro"); break;
    case "/agente24": window.fcV16?.open("agente24"); break;
    case "/game": window.fcV16?.open("game", arg); break;
    case "/melhorar": window.fcV17?.melhorar(arg, "chat", null); break;
    case "/code": window.fcV17?.openCode(arg || undefined); break;
    case "/subagentes": window.fcV17?.open("subagentes"); break;
    case "/projeto": window.fcV17?.open("projeto"); break;
    case "/hooks": window.fcV17?.open("hooks"); break;
    case "/revisao": window.fcV17?.open("revisao"); break;
    case "/sessoes": window.fcV17?.open("sessoes"); break;
    case "/skills": {
      const list = (state.skills || []).map((sk) =>
        `${state.activeSkill === sk.name ? "✓" : "·"} \`${sk.name}\` — ${sk.desc} (${sk.source})`).join("\n");
      addAssistantMsg("Skills disponíveis (ative com /skill nome, desative com /skill off):\n" + list +
        "\n\nCrie a sua em Configurações → Skills ou em ~/.freecode/skills/<nome>.md");
      break;
    }
    case "/skill": {
      if (!arg) {
        addInfoMsg(state.activeSkill
          ? `Skill ativa: ${state.activeSkill}. /skill off desativa, /skills lista todas.`
          : "Nenhuma skill ativa. Digite /skill e escolha, ou /skills pra listar.");
        break;
      }
      try {
        state = await api("/api/skill", { name: arg });
        renderBadges();
        addInfoMsg(state.activeSkill
          ? `Skill ativa: ${state.activeSkill}. O modelo agora segue as instruções dela nesta conversa.`
          : "Skill desativada.");
      } catch {
        addInfoMsg("Skill não encontrada: " + arg + ". /skills pra listar.");
      }
      break;
    }
    case "/rules": {
      const r = await api("/api/rules");
      if (!r.active || !r.active.length) {
        addInfoMsg("Nenhuma regra do projeto. Crie um FREECODE.md na pasta do projeto com suas instruções e eu sigo ele em toda conversa.");
      } else {
        addAssistantMsg("Regras do projeto ativas (" + r.active.join(", ") + "):\n" + r.text);
      }
      break;
    }
    case "/compact": {
      const r = await api("/api/compact", {});
      addInfoMsg(r.message);
      break;
    }
    case "/usage": {
      const r = await api("/api/usage");
      state.usage = r.summary; renderBadges();
      addInfoMsg(r.text);
      break;
    }
    case "/undo": {
      const r = await api("/api/undo", {});
      addInfoMsg(r.message);
      break;
    }
    case "/test": runTests(); break;
    case "/empresa":
      if (window.openEmpresa) window.openEmpresa(arg || "");
      break;
    case "/agents":
      if (arg && window.runTeamInChat) window.runTeamInChat(arg);
      else if (window.showAgentsPanel) window.showAgentsPanel();
      break;
    case "/github": openSettings("github"); break;
    case "/projetos": window.FCStudio?.open("projetos"); break;
    case "/ide": window.FCStudio?.open("ide"); break;
    case "/assistentes": window.FCStudio?.open("assistentes"); break;
    case "/equipes": window.FCStudio?.open("equipes"); break;
    case "/canvas": window.FCStudio?.open("canvas"); break;
    case "/memoria": window.FCStudio?.open("memoria"); break;
    case "/tarefas": window.FCStudio?.open("tarefas"); break;
    case "/navegador": window.FCStudio?.open("navegador"); break;
    case "/goal": {
      if (!arg) { const g = await api("/api/goal/state"); addInfoMsg(g.running ? `Meta rodando: ${g.goal} (rodada ${g.round}/${g.maxRounds}). /stop encerra.` : "Nenhuma meta rodando. Use /goal <meta> pra eu trabalhar em rodadas até cumprir."); break; }
      const r = await api("/api/goal/start", { goal: arg });
      addInfoMsg(r.ok === false ? (r.error || "Não consegui iniciar a meta.") : `Meta iniciada: ${arg}. Trabalho em rodadas até cumprir e verificar; aprovações caem no cartão e na caixa Precisa de você. /stop encerra.`);
      break;
    }
    case "/stop": { await api("/api/goal/stop", {}); addInfoMsg("Meta encerrada."); break; }
    case "/grill-me": {
      const r = await api("/api/grill", { idea: arg || "novo projeto" });
      const qs = (r.questions || []).map((q, i) => `${i + 1}. ${q.question}${q.options ? "\n   Opções: " + q.options.join(" · ") : ""}`).join("\n");
      addAssistantMsg("Antes de começar, me responde (pode responder tudo numa mensagem):\n" + qs);
      break;
    }
    case "/modo": {
      if (["dev", "pesquisa", "revisao"].includes(arg)) { await api("/api/mode", { modo: arg }); addInfoMsg("Modo de trabalho: " + arg + " (dev implementa e testa · pesquisa entende antes · revisao só lê e lista achados)."); }
      else { const m = await api("/api/mode"); addInfoMsg("Modo atual: " + (m.modo || "dev") + ". Troque com /modo dev|pesquisa|revisao."); }
      break;
    }
    case "/inbox": window.fcV07?.open("inbox"); break;
    case "/conectores": window.fcV07?.open("connectors"); break;
    case "/banco": window.fcV07?.open("db"); break;
    case "/apps": window.fcV07?.open("apps"); break;
    case "/conta": window.fcV07?.open("account"); break;
    case "/paleta": window.fcV07?.palette(); break;
    case "/voice":
      state.voiceOut = arg ? arg === "on" : !state.voiceOut;
      state = await api("/api/config", { voiceOut: state.voiceOut });
      paintStaticIcons();
      addInfoMsg("Resposta por voz: " + (state.voiceOut ? "ligada" : "desligada"));
      break;
    case "/settings": openSettings("general"); break;
    case "/clear": case "/reset": await newSession(); break;
    case "/exit": addInfoMsg("No app de janela é só fechar a janela. O /exit funciona no modo CLI (terminal)."); break;
    default: addInfoMsg("Comando desconhecido. Digite /help pra ver a lista.");
  }
  $("input").focus();
}

const LONG_TEXT_CHARS = 120000;
function updateCharCounter() {
  const el = $("char-counter");
  if (!el) return;
  const n = $("input").value.length;
  if (n < 2000) { el.classList.add("hidden"); return; }
  el.classList.remove("hidden");
  const fmt = n.toLocaleString("pt-BR");
  el.textContent = n > LONG_TEXT_CHARS
    ? fmt + " caracteres — vai como arquivo anexo pra não estourar o modelo"
    : n > 60000
      ? fmt + " caracteres — texto bem longo, o modelo grátis pode recusar; se recusar, tente em partes"
      : fmt + " caracteres";
  el.classList.toggle("warn", n > 60000);
}
function autoGrow() {
  updateCharCounter();
  const ta = $("input");
  const prev = ta.style.height;
  ta.style.height = "auto";
  const next = Math.min(150, ta.scrollHeight) + "px";
  ta.style.height = next === prev ? prev : next;
}
$("input").addEventListener("input", () => { autoGrow(); renderSlash(); });
$("input").addEventListener("keydown", async (e) => {
  if (e.isComposing) return; // IME: não intercepta Enter/setas
  const slashOpen = slashIsOpen() && ac.items.length > 0;
  if (slashOpen && (e.key === "ArrowDown" || e.key === "ArrowUp")) {
    e.preventDefault();
    slashHoverGuardUntil = Date.now() + 400;
    ac.sel = (ac.sel + (e.key === "ArrowDown" ? 1 : -1) + ac.items.length) % ac.items.length;
    paintSlashSel();
    return;
  }
  if (slashOpen && e.key === "Tab") {
    e.preventDefault();
    const item = ac.items[ac.sel];
    if (ac.kind === "slash" && !SLASH_NEEDS_ARG.has(item.value)) {
      $("input").value = item.value; hideSlash(); autoGrow();
    } else pickAc(item);
    return;
  }
  if (e.key === "Escape") { hideSlash(); closePopovers(); return; }
  if (e.key === "Tab" && !slashOpen) {
    e.preventDefault();
    await setMode(state.mode === "plan" ? "build" : "plan");
    return;
  }
  if (e.key === "Enter" && !e.shiftKey) {
    e.preventDefault();
    if (slashOpen) { pickAc(ac.items[ac.sel]); return; }
    sendMessage();
  }
});
$("send-btn").onclick = () => sendMessage();
window.addEventListener("resize", () => {
  if (window.innerWidth <= 820) $("app").classList.add("sidebar-hidden");
});
document.addEventListener("keydown", (e) => {
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === "k") { e.preventDefault(); newSession(); }
  if ((e.ctrlKey || e.metaKey) && e.key === ",") { e.preventDefault(); openSettings("general"); }
});

/* ---------------- Voz (entrada) ---------------- */
$("mic-btn").onclick = () => {
  const SR = window.SpeechRecognition || window.webkitSpeechRecognition;
  if (!SR) { alert(t().noVoice); return; }
  const rec = new SR();
  rec.lang = { pt: "pt-BR", en: "en-US", es: "es-ES" }[state.lang] || "pt-BR";
  rec.interimResults = true;
  const btn = $("mic-btn");
  btn.classList.add("recording");
  $("input").placeholder = t().listening;
  let finalText = "";
  rec.onresult = (e) => {
    let interim = "";
    for (const r of e.results) {
      if (r.isFinal) finalText += r[0].transcript;
      else interim += r[0].transcript;
    }
    $("input").value = finalText + interim;
    autoGrow();
  };
  const stop = () => { btn.classList.remove("recording"); $("input").placeholder = t().placeholder; };
  rec.onend = () => { stop(); if (finalText.trim()) sendMessage(finalText); };
  rec.onerror = stop;
  rec.start();
};

/* ---------------- Configurações em seções ---------------- */
const SETTINGS_SECTIONS = [
  ["general", "secGeneral", "sliders"],
  ["info", "secInfo", "info"],
  ["api", "secApi", "key"],
  ["defaults", "secDefaults", "cpu"],
  ["voice", "secVoice", "volume"],
  ["appearance", "secAppearance", "spark"],
  ["permissions", "secPermissions", "shield"],
  ["skills", "secSkills", "wand"],
  ["agents", "secAgents", "users"],
  ["github", "secGithub", "gitBranch"],
  ["remote", "secRemote", "monitor"],
  ["mcp", null, "plug"],
  ["about", "secAbout", "chart"],
  ["danger", "dangerZone", "alert"],
];
let settingsSection = "general";
function showSettingsSection(id) {
  settingsSection = id;
  document.querySelectorAll("#settings-nav button").forEach((b) =>
    b.classList.toggle("active", b.dataset.section === id));
  document.querySelectorAll("#settings-panels section").forEach((sec) =>
    sec.classList.toggle("hidden", sec.dataset.panel !== id));
}
function renderMCPList() {
  const list = $("mcp-list");
  list.innerHTML = "";
  (state.mcpServers || []).forEach((srv, i) => {
    const div = document.createElement("div");
    div.className = "mcp-item";
    div.innerHTML = `<span><b></b> <code></code></span>
      <span><button data-act="test" class="icon-btn" title="Testar">${icon("play", "sm")}</button><button data-act="del" class="icon-btn" title="Remover">${icon("trash", "sm")}</button></span>`;
    div.querySelector("b").textContent = srv.name;
    div.querySelector("code").textContent = [srv.command, ...(srv.args || [])].join(" ");
    div.querySelector('[data-act="del"]').onclick = async () => {
      state.mcpServers.splice(i, 1);
      state = await api("/api/config", { mcpServers: state.mcpServers });
      renderMCPList();
    };
    div.querySelector('[data-act="test"]').onclick = async () => {
      $("mcp-status").textContent = "…";
      const res = await api("/api/mcp/test", srv);
      $("mcp-status").textContent = res.ok
        ? `OK — ${srv.name}: ${(res.tools || []).join(", ") || "(sem ferramentas)"}`
        : `Erro — ${srv.name}: ${res.error}`;
    };
    list.appendChild(div);
  });
}

function fillSettingsFromProvider() {
  const pid = $("settings-provider").value;
  const pc = state.providers[pid] || {};
  const preset = state.presets.find((p) => p.id === pid);
  $("provider-desc").textContent = preset?.desc || "";
  $("settings-baseurl").value = pc.baseURL || preset?.baseURL || "";
  $("settings-model").value = pc.model || preset?.model || "";
  $("settings-key").value = "";
  $("settings-key").placeholder = pc.hasKey ? "•••••••• (vazio mantém a atual)" : (preset?.needKey ? "cole sua chave aqui" : "opcional neste provedor");
  const disc = $("api-disconnect");
  if (disc) {
    const connected = !!(pc.connected || pc.hasKey);
    disc.classList.toggle("hidden", !connected);
    disc.onclick = async () => {
      state = await api("/api/config", { disconnect: pid });
      fillSettingsFromProvider(); renderComposer(); updateBanner();
      $("settings-saved").textContent = "Desconectado: o provedor saiu do seletor de modelos.";
    };
  }
  const links = $("api-links");
  links.innerHTML = "";
  if (preset?.keyURL) {
    const a = document.createElement("a");
    a.href = preset.keyURL;
    a.target = "_blank";
    a.rel = "noreferrer";
    a.innerHTML = icon("ext", "sm") + `<span></span>`;
    a.querySelector("span").textContent = preset.keyLabel || preset.keyURL;
    links.appendChild(a);
  }
}
function renderPermissions() {
  const kinds = [
    ["write", t().permWrite], ["edit", t().permEdit], ["command", t().permCommand],
    ["mcp", t().permMcp], ["web", t().permWeb || "Buscar/ler na web"], ["read-outside", t().permReadOutside],
  ];
  const box = $("permissions-list");
  box.innerHTML = "";
  kinds.forEach(([kind, label]) => {
    const row = document.createElement("div");
    row.className = "perm-row";
    row.innerHTML = `<span><b></b><p>${kind === "read-outside" ? "Sempre pergunta (fora do projeto)." : "Dentro da pasta do projeto."}</p></span>
      <select data-perm="${kind}" ${kind === "read-outside" ? "disabled" : ""}>
        <option value="ask">${t().permAsk}</option>
        <option value="remember">${t().permRemember}</option>
      </select>`;
    row.querySelector("b").textContent = label;
    row.querySelector("select").value = state.permissions?.[kind] || "ask";
    box.appendChild(row);
  });
}
let fallbackOrderDraft = [];
function renderFallback() {
  const box = $("fallback-list");
  box.innerHTML = "";
  fallbackOrderDraft.forEach((pid, i) => {
    const preset = state.presets.find((p) => p.id === pid);
    if (!preset) return;
    const pc = state.providers[pid] || {};
    const configured = pc.baseURL && pc.model && (!preset.needKey || pc.hasKey);
    const div = document.createElement("div");
    div.className = "fallback-item";
    div.innerHTML = `<span><b></b> <span class="hint"></span></span>
      <span class="fb-btns">
        <button class="icon-btn" data-dir="-1" title="Subir">${icon("chev", "sm")}</button>
        <button class="icon-btn" data-dir="1" title="Descer" style="transform:rotate(180deg)">${icon("chev", "sm")}</button>
      </span>`;
    div.querySelector("b").textContent = `${i + 1}. ${preset.name}`;
    div.querySelector(".hint").textContent = configured ? `(${pc.model})` : "(não configurado — fora da fila)";
    div.querySelectorAll("button").forEach((btn) => {
      btn.onclick = () => {
        const j = i + Number(btn.dataset.dir);
        if (j < 0 || j >= fallbackOrderDraft.length) return;
        [fallbackOrderDraft[i], fallbackOrderDraft[j]] = [fallbackOrderDraft[j], fallbackOrderDraft[i]];
        renderFallback();
      };
    });
    box.appendChild(div);
  });
}
function renderSkillsSettings() {
  const box = $("skills-list");
  box.innerHTML = "";
  (state.skills || []).forEach((sk) => {
    const div = document.createElement("div");
    div.className = "skill-item";
    div.innerHTML = `<span><b></b><p></p></span><button class="btn-secondary"></button>`;
    div.querySelector("b").textContent = sk.name + (state.activeSkill === sk.name ? " (ativa)" : "");
    div.querySelector("p").textContent = sk.desc + " · " + sk.source;
    const btn = div.querySelector("button");
    btn.textContent = state.activeSkill === sk.name ? "Desativar" : "Ativar";
    btn.onclick = async () => {
      state = await api("/api/skill", { name: state.activeSkill === sk.name ? "off" : sk.name });
      renderBadges(); renderSkillsSettings();
    };
    box.appendChild(div);
  });
}
async function renderRemote() {
  const info = await api("/api/remote/state");
  $("remote-enabled").checked = !!info.enabled;
  $("remote-box").classList.toggle("hidden", !info.enabled);
  $("remote-address").textContent = info.address;
  if (info.pairCode) {
    $("remote-code-box").classList.remove("hidden");
    $("remote-code").textContent = info.pairCode;
  }
  const box = $("remote-sessions");
  box.innerHTML = "";
  if (!info.sessions.length) {
    box.innerHTML = `<p class="hint">Nenhum aparelho pareado ainda. Gere o código e digite no APK (Conectar ao PC).</p>`;
  }
  info.sessions.forEach((sess) => {
    const div = document.createElement("div");
    div.className = "remote-item";
    div.innerHTML = `<span><b></b><p></p></span><button class="btn-secondary">Revogar</button>`;
    div.querySelector("b").textContent = sess.device;
    div.querySelector("p").textContent = `pareado em ${sess.created} · último uso ${sess.lastSeen}`;
    div.querySelector("button").onclick = async () => {
      await api("/api/remote/revoke", { id: sess.id });
      renderRemote();
    };
    box.appendChild(div);
  });
  return info;
}
function renderInfo() {
  const u = state.usage || {};
  const rules = state.rules?.active || [];
  const rows = [
    ["Versão", state.version],
    ["Usuário", state.user || "—"],
    ["Pasta do projeto", state.projectDir || "—"],
    ["Modelo atual", currentModel().name],
    ["Modo", state.mode === "plan" ? "Plan (só planeja; /start executa)" : "Build (executa com aprovação)"],
    ["Esforço", state.effort],
    ["Skill ativa", state.activeSkill || "nenhuma (ative com /skill nome)"],
    ["Regras do projeto", rules.length ? rules.join(", ") : "nenhuma (FREECODE.md na pasta do projeto)"],
    ["Sempre permitir", state.alwaysAllow ? "LIGADO — ações executam sem perguntar" : "desligado (pede aprovação)"],
    ["Uso", `${u.totalRequests || 0} respostas · ${u.totalTokens || 0} tokens (${u.promptTokens || 0} entrada + ${u.completionTokens || 0} saída${u.estimated ? ", parte estimada" : ""}) · custo R$ 0,00 nos grátis`],
    ["Modelo grátis sem chave hoje", `${u.freeToday || 0}/${u.freeLimit || 100} (restam ~${u.freeRemaining ?? 100})`],
    ["Atalhos", "/ comandos · @ arquivos · Tab alterna Build/Plan · Ctrl+K nova conversa · Ctrl+, configurações"],
  ];
  $("info-box").innerHTML = rows.map(([k, v]) =>
    `<div class="info-row"><span class="info-k"></span><span class="info-v"></span></div>`).join("");
  $("info-box").querySelectorAll(".info-row").forEach((row, i) => {
    row.querySelector(".info-k").textContent = rows[i][0];
    row.querySelector(".info-v").textContent = rows[i][1];
    if (rows[i][0] === "Skill ativa" && state.activeSkill) row.classList.add("hl-skill");
    if (rows[i][0] === "Sempre permitir" && state.alwaysAllow) row.classList.add("hl-always");
    if (rows[i][0] === "Modo" && state.mode === "plan") row.classList.add("hl-plan");
  });
}
function renderAbout() {
  $("about-version").textContent = state.version;
  $("settings-update-url").value = state.updateURL || "";
  const u = state.usage || {};
  $("usage-box").innerHTML =
    `<b>Uso</b><br>${u.totalRequests || 0} respostas · ${u.totalTokens || 0} tokens (${u.promptTokens || 0} entrada + ${u.completionTokens || 0} saída${u.estimated ? ", parte estimada" : ""})<br>` +
    `Custo: R$ 0,00 (modelos grátis) · Modelo grátis sem chave hoje: ${u.freeToday || 0}/${u.freeLimit || 100} (restam ~${u.freeRemaining ?? 100})`;
}
function renderAlways() {
  $("always-off-box").classList.toggle("hidden", !!state.alwaysAllow);
  $("always-on-box").classList.toggle("hidden", !state.alwaysAllow);
}
function openSettings(section = "general", providerId = null) {
  const nav = $("settings-nav");
  nav.innerHTML = "";
  SETTINGS_SECTIONS.forEach(([id, labelKey, ic]) => {
    const btn = document.createElement("button");
    btn.dataset.section = id;
    btn.innerHTML = icon(ic, "sm") + `<span>${labelKey ? t()[labelKey] : "MCP"}</span>`;
    btn.onclick = () => showSettingsSection(id);
    nav.appendChild(btn);
  });
  const sel = $("settings-provider");
  sel.innerHTML = "";
  state.presets.forEach((p) => {
    const opt = document.createElement("option");
    opt.value = p.id;
    opt.textContent = p.name;
    if (p.id === (providerId || state.provider)) opt.selected = true;
    sel.appendChild(opt);
  });
  sel.onchange = fillSettingsFromProvider;
  fillSettingsFromProvider();
  $("settings-project").value = state.projectDir || "";
  const dm = $("settings-default-model");
  dm.innerHTML = "";
  state.catalog.forEach((m) => {
    const opt = document.createElement("option");
    opt.value = m.provider + "/" + m.id;
    opt.textContent = m.name + " — " + m.providerName + (m.ready ? " (pronto pra usar)" : m.needKey ? " (precisa de chave)" : "");
    if (m.provider === state.defaultProvider && m.id === state.defaultModel) opt.selected = true;
    dm.appendChild(opt);
  });
  const de = $("settings-default-effort");
  de.innerHTML = "";
  state.efforts.forEach((e) => {
    const opt = document.createElement("option");
    opt.value = e.id;
    opt.textContent = e.label + " — " + e.desc;
    if (e.id === state.defaultEffort) opt.selected = true;
    de.appendChild(opt);
  });
  $("settings-voice").checked = !!state.voiceOut;
  $("settings-voice-rate").value = state.voiceRate || 1;
  $("voice-rate-val").textContent = (state.voiceRate || 1).toFixed(1) + "x";
  $("settings-animations").checked = state.animations !== false;
  $("settings-lang-pills").querySelectorAll(".pill").forEach((p) =>
    p.classList.toggle("active", p.dataset.lang === state.lang));
  $("mcp-status").textContent = "";
  $("settings-saved").textContent = "";
  renderMCPList();
  renderPermissions();
  $("settings-fallback").checked = state.fallbackEnabled !== false;
  fallbackOrderDraft = [...(state.fallbackOrder || state.presets.map((p) => p.id))];
  state.presets.forEach((p) => { if (!fallbackOrderDraft.includes(p.id)) fallbackOrderDraft.push(p.id); });
  renderFallback();
  renderSkillsSettings();
  $("settings-agent-parallel").value = String(state.agentParallel || 3);
  if (window.renderGithubSettings) window.renderGithubSettings();
  renderRemote();
  renderInfo();
  renderAbout();
  renderAlways();
  applyI18n();
  $("settings").classList.remove("hidden");
  showSettingsSection(section);
  if (section === "api") $("settings-key").focus();
}
$("settings-btn").onclick = () => openSettings("general");
$("footer-info-btn").onclick = () => openSettings("info");
$("side-settings").onclick = () => openSettings("general");
$("settings-close").onclick = () => $("settings").classList.add("hidden");
$("settings").addEventListener("click", (e) => {
  if (e.target === $("settings")) $("settings").classList.add("hidden");
});
bindLangPills("settings-lang-pills", (lang) => { state.lang = lang; applyI18n(); });
$("settings-voice-rate").addEventListener("input", (e) => {
  $("voice-rate-val").textContent = Number(e.target.value).toFixed(1) + "x";
});
$("voice-test").onclick = () => {
  const was = state.voiceOut;
  state.voiceOut = true;
  state.voiceRate = Number($("settings-voice-rate").value);
  speak("Olá! Eu sou o FreeCode, seu agente de código gratuito.");
  state.voiceOut = was;
};
$("settings-animations").addEventListener("change", (e) => {
  document.body.classList.toggle("no-anim", !e.target.checked);
});
$("mcp-add-btn").onclick = async () => {
  const name = $("mcp-name").value.trim();
  const command = $("mcp-command").value.trim();
  const args = $("mcp-args").value.trim().split(/\s+/).filter(Boolean);
  if (!name || !command) return;
  state.mcpServers = state.mcpServers || [];
  state.mcpServers.push({ name, command, args });
  state = await api("/api/config", { mcpServers: state.mcpServers });
  $("mcp-name").value = $("mcp-command").value = $("mcp-args").value = "";
  renderMCPList();
};
$("settings-save").onclick = async () => {
  const [defProv, ...defModelParts] = $("settings-default-model").value.split("/");
  const permissions = {};
  document.querySelectorAll("[data-perm]").forEach((sel) => (permissions[sel.dataset.perm] = sel.value));
  state = await api("/api/config", {
    lang: state.lang,
    provider: $("settings-provider").value,
    baseURL: $("settings-baseurl").value.trim(),
    apiKey: $("settings-key").value.trim(),
    model: $("settings-model").value.trim(),
    voiceOut: $("settings-voice").checked,
    voiceRate: Number($("settings-voice-rate").value),
    animations: $("settings-animations").checked,
    defaultProvider: defProv,
    defaultModel: defModelParts.join("/"),
    defaultEffort: $("settings-default-effort").value,
    permissions,
    projectDir: $("settings-project").value.trim(),
    mcpServers: state.mcpServers || [],
    fallbackEnabled: $("settings-fallback").checked,
    agentParallel: Number($("settings-agent-parallel").value || 3),
    fallbackOrder: fallbackOrderDraft,
    updateURL: $("settings-update-url").value.trim(),
  });
  $("settings-saved").textContent = t().saved;
  applyI18n(); renderComposer(); updateBanner(); renderBadges();
  setTimeout(() => $("settings").classList.add("hidden"), 650);
};
$("always-enable-btn").onclick = async () => {
  if ($("always-confirm-input").value.trim() !== "PERMITIR") {
    $("always-status").textContent = "Digite PERMITIR (maiúsculas) pra confirmar que você entendeu o risco.";
    return;
  }
  state = await api("/api/config", { alwaysAllow: true, confirmAlways: true });
  $("always-confirm-input").value = "";
  $("always-status").textContent = "";
  renderAlways(); renderBadges();
  addInfoMsg("Modo Sempre permitir ATIVADO: escrita, comandos e MCP executam sem pedir aprovação. O selo no topo lembra que ele está ligado; /undo continua desfazendo.");
};
$("always-disable-btn").onclick = async () => {
  state = await api("/api/config", { alwaysAllow: false });
  renderAlways(); renderBadges();
  addInfoMsg("Sempre permitir desativado: voltei a pedir aprovação.");
};
$("skill-create-btn").onclick = async () => {
  const res = await fetch("/api/skills/create", {
    method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      name: $("skill-new-name").value, desc: $("skill-new-desc").value, body: $("skill-new-body").value,
    }),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    $("skill-status").textContent = "Não consegui criar: " + (data.error || res.statusText || "confira nome e instruções");
    return;
  }
  state.skills = data.skills;
  $("skill-status").textContent = `Skill "${data.skill.name}" criada. Ative com /skill ${data.skill.name}.`;
  $("skill-new-name").value = $("skill-new-desc").value = $("skill-new-body").value = "";
  renderSkillsSettings();
};
$("remote-enabled").addEventListener("change", async (e) => {
  const r = await api("/api/remote/enable", { enabled: e.target.checked });
  if (!r.ok) $("remote-status").textContent = r.error || "";
  else $("remote-status").textContent = e.target.checked
    ? "Remoto ligado. Gere o código e digite no celular (mesma Wi-Fi)."
    : "Remoto desligado: nenhum celular consegue mandar tarefa.";
  state.remoteEnabled = e.target.checked;
  renderRemote();
});
$("remote-pair-btn").onclick = async () => {
  const info = await api("/api/remote/pair-code", {});
  if (info.pairCode) {
    $("remote-code-box").classList.remove("hidden");
    $("remote-code").textContent = info.pairCode;
    $("remote-address").textContent = info.address;
    $("remote-status").textContent = "Digite o endereço e o código no APK em Conectar ao PC (vale 10 minutos).";
  }
  renderRemote();
};
$("update-check-btn").onclick = async () => {
  $("update-status").textContent = "Verificando…";
  // salva a fonte antes de verificar
  state = await api("/api/config", { updateURL: $("settings-update-url").value.trim() });
  const r = await api("/api/update/check", {});
  $("update-status").textContent = r.message + (r.updateAvailable && r.url ? " Baixe em: " + r.url : "");
};
$("factory-reset-btn").onclick = async () => {
  if (!confirm(t().factoryResetConfirm)) return;
  localStorage.removeItem("freecode.sessions");
  state = await api("/api/factory-reset", {});
  location.reload();
};

/* ---------------- Animação ao clicar no fundo ---------------- */
function spawnClickRipple(x, y) {
  if ((state && state.animations === false) || document.body.classList.contains("no-anim")) return;
  if (window.matchMedia("(prefers-reduced-motion: reduce)").matches) return;
  if (document.querySelectorAll(".click-ripple").length > 6) return;
  const el = document.createElement("span");
  el.className = "click-ripple";
  el.style.left = x + "px";
  el.style.top = y + "px";
  el.innerHTML = '<i class="ring r1"></i><i class="ring r2"></i><i class="dot"></i>' +
    Array.from({ length: 6 }, (_, i) => `<i class="spark" style="--a:${i * 60}deg"></i>`).join("");
  document.body.appendChild(el);
  setTimeout(() => el.remove(), 750);
}
document.addEventListener("pointerdown", (e) => {
  if (e.button !== undefined && e.button !== 0) return;
  const stage = $("stage");
  if (!stage || $("app").classList.contains("hidden")) return;
  if (!stage.contains(e.target)) return;
  if (e.target.closest("button, a, input, textarea, select, label, #composer, .popover, .msg, .approval, .plan-card, .diff-card, #terminal-panel, #api-banner, .attach-chip")) return;
  if (window.getSelection && String(window.getSelection())) return;
  spawnClickRipple(e.clientX, e.clientY);
});

/* ---------------- Boot ---------------- */
(async function boot() {
  state = await api("/api/state");
  setupLang = state.lang || "pt";
  paintStaticIcons();
  if (!state.setupDone) {
    $("setup-version").textContent = state.version;
    bindLangPills("lang-pills", (lang) => {
      setupLang = lang;
      state.lang = lang;
      applyI18n();
    });
    $("lang-pills").querySelectorAll(".pill").forEach((p) =>
      p.classList.toggle("active", p.dataset.lang === setupLang));
    applyI18n();
    $("setup-finish").onclick = finishSetup;
    $("setup").classList.remove("hidden");
  } else {
    enterApp();
  }
})();
