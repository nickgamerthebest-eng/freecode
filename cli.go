package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var slashCommands = []struct{ Name, Desc string }{
	{"/help", "lista todos os comandos"},
	{"/start", "executar o plano do modo Plan (troca pra Build)"},
	{"/plan", "modo Plan: só planejar, sem executar nada"},
	{"/build", "modo Build: executar com aprovação"},
	{"/model", "ver/trocar o modelo: /model [nome]"},
	{"/models", "listar os modelos embutidos"},
	{"/provider", "ver/trocar o provedor: /provider [id]"},
	{"/infinity", "modo Infinity: fontes/cotas e ativar a rotação automática"},
	{"/effort", "esforço: /effort [low|medium|high|xhigh|max]"},
	{"/mode", "ver/trocar o modo: /mode [build|plan|spec]"},
	{"/spec", "Modo Spec: /spec [ideia] gera SPEC.md; /spec aprovar|executar"},
	{"/publicar", "publicar site em 1 clique: /publicar [github|vercel|netlify] [nome]"},
	{"/backup", "backup/exportar tudo (sem segredos): /backup"},
	{"/visual", "teste visual antes/depois: /visual [before|after]"},
	{"/mcp", "listar servidores MCP e ferramentas"},
	{"/voice", "resposta por voz: /voice [on|off]"},
	{"/settings", "onde ficam as configurações"},
	{"/skill", "ativar skill: /skill [nome|off]"},
	{"/skills", "listar skills (embutidas e suas)"},
	{"/rules", "regras do projeto (FREECODE.md/AGENTS.md)"},
	{"/melhorar", "melhorar prompt: /melhorar <ideia> (antes/depois, você aprova)"},
	{"/subagentes", "subagentes paralelos: /subagentes <tarefa> (pesquisar/revisar/testar/documentar)"},
	{"/code", "Modo Code (editor) fica na janela do app; aqui mostra a pasta do projeto"},
	{"/projeto", "pasta do projeto, recentes e repo map: /projeto [caminho]"},
	{"/compact", "compactar a conversa longa"},
	{"/usage", "contador de uso e tokens"},
	{"/undo", "desfazer o último lote de alterações (checkpoint)"},
	{"/test", "rodar os testes do projeto e corrigir até passar"},
	{"/agents", "equipe de subagentes: /agents [tarefa]"},
	{"/empresa", "aba Empresa no terminal: /empresa <tarefa>"},
	{"/github", "status do GitHub integrado"},
	{"/projetos", "projetos recentes e atual (workspace)"},
	{"/ide", "IDE, preview e modo design ficam na janela do app"},
	{"/assistentes", "listar assistentes especialistas"},
	{"/assistente", "ativar assistente: /assistente [id|off]"},
	{"/equipes", "listar equipes prontas e suas"},
	{"/canvas", "listar fluxos do Agent Canvas"},
	{"/memoria", "memória do projeto: /memoria [busca]"},
	{"/tarefas", "tarefas e rotinas agendadas"},
	{"/navegador", "navegador do agente fica na janela do app"},
	{"/goal", "meta em rodadas: /goal <meta> (janela do app acompanha)"},
	{"/stop", "encerrar a meta"},
	{"/grill-me", "entrevista antes de começar: /grill-me <ideia>"},
	{"/modo", "modo dev|pesquisa|revisao"},
	{"/inbox", "caixa Precisa de você: pendências e aprovações"},
	{"/conectores", "conectores e estado (conectar fica na janela)"},
	{"/conta", "conta local e segundo plano (janela do app)"},
	{"/daemon", "segundo plano: /daemon [start|stop|status]"},
	{"/clear", "limpar a conversa e o plano"},
	{"/reset", "limpar a conversa (reset total: freecode reset)"},
	{"/projeto2", "Projeto v2: /projeto2 [run <config> <tarefa>|chat <run>]"},
	{"/exit", "sair"},
}

func runCLI(cfg *Config) {
	reader := bufio.NewReader(os.Stdin)
	readLine := func() (string, bool) {
		line, err := reader.ReadString('\n')
		if err != nil && line == "" {
			return "", false
		}
		return strings.TrimRight(line, "\r\n"), true
	}

	fmt.Printf("\n  FreeCode %s — agente de código gratuito\n", Version)
	fmt.Printf("  Provedor: %s · modelo: %s · esforço: %s · modo: %s\n", cfg.Provider, cfg.activeProvider().Model, cfg.Effort, cfg.Mode)
	fmt.Printf("  Projeto: %s\n", cfg.projectDir())
	fmt.Println("  /help pra ver os comandos. Escrita e comandos pedem sua aprovação.")
	if cfg.AlwaysAllow {
		fmt.Println("  ⚠ MODO SEMPRE PERMITIR ATIVO: escrita, comandos e MCP executam SEM pedir aprovação.")
		fmt.Println("    Desligue na janela em Configurações → Zona de perigo. Plan continua sem executar.")
	}
	if names, _ := projectRules(cfg.projectDir()); len(names) > 0 {
		fmt.Println("  Regras do projeto ativas:", strings.Join(names, ", "))
	}
	if cfg.ActiveSkill != "" {
		fmt.Println("  Skill ativa:", cfg.ActiveSkill, "(/skill off desativa)")
	}

	if !cfg.SetupDone {
		fmt.Println("\n  Primeira vez? Setup rápido (Enter aceita o padrão, sem login nenhum):")
		fmt.Print("  Língua [pt/en/es] (pt): ")
		if v, ok := readLine(); ok && v != "" {
			cfg.Lang = v
		}
		fmt.Println("  O Infinity (automático) já funciona sem chave, somando os modelos free. Chaves de API só em Configurações → API Keys (na janela).")
		cfg.SetupDone = true
		_ = cfg.save()
		fmt.Println("  ✅ Configurações terminadas!")
	}

	approve := func(req ApprovalRequest) bool {
		fmt.Printf("\n  ⚠ Aprovação necessária: %s\n", req.Title)
		for _, line := range strings.Split(req.Detail, "\n") {
			fmt.Println("    " + line)
		}
		for _, d := range req.Diff {
			sign := " "
			if d.Kind == "add" {
				sign = "+"
			} else if d.Kind == "del" {
				sign = "-"
			}
			fmt.Printf("    %s %s\n", sign, d.Text)
		}
		fmt.Print("  Permitir? [s/N] ")
		v, ok := readLine()
		if !ok {
			return false
		}
		v = strings.ToLower(strings.TrimSpace(v))
		return v == "s" || v == "sim" || v == "y" || v == "yes"
	}

	var history []Message
	var lastPlan string
	for {
		fmt.Print("\n> ")
		line, ok := readLine()
		if !ok {
			fmt.Println()
			return
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "/") && line != "/start" {
			parts := strings.Fields(line)
			switch parts[0] {
			case "/exit", "/quit", "/sair":
				fmt.Println("Até mais! 👋")
				return
			case "/help", "/ajuda":
				for _, c := range slashCommands {
					fmt.Printf("  %-12s %s\n", c.Name, c.Desc)
				}
			case "/plan":
				cfg.Mode = "plan"
				_ = cfg.save()
				fmt.Println("  Modo Plan: eu só leio e planejo, não executo nada. Depois /start pra executar.")
			case "/build":
				cfg.Mode = "build"
				_ = cfg.save()
				fmt.Println("  Modo Build: executo com a sua aprovação.")
			case "/model":
				pc := cfg.activeProvider()
				if len(parts) > 1 {
					pc.Model = parts[1]
					cfg.Providers[cfg.Provider] = pc
					cfg.touchRecent(cfg.Provider, pc.Model)
					_ = cfg.save()
				}
				fmt.Println("  Modelo:", cfg.activeProvider().Model)
			case "/provider":
				if len(parts) > 1 {
					cfg.Provider = parts[1]
					_ = cfg.save()
				}
				fmt.Println("  Provedor:", cfg.Provider, "· modelo:", cfg.activeProvider().Model)
			case "/infinity":
				st := infinityStatePayload(cfg)
				fmt.Printf("  Infinity: %d/%d fontes ativas · %d modelos sem chave · %d provedores com chave conectados\n",
					st["activeSources"], st["totalSources"], st["readyModels"], st["connectedKeyProviders"])
				fmt.Println("  Não é ilimitado de verdade: soma as cotas grátis e troca sozinho no limite (cada fonte tem reset).")
				fmt.Println("  Cloudflare já vem embutida (sem instalar programa): cole Account ID + token na janela, Configurações → API Keys.")
				if cfg.Provider == infinityProviderID {
					fmt.Println("  Infinity já está em uso.")
				} else if len(parts) > 1 && parts[1] == "on" {
					cfg.Provider = infinityProviderID
					pc := cfg.Providers[infinityProviderID]
					pc.Model = infinityModelID
					pc.BaseURL = ""
					cfg.Providers[infinityProviderID] = pc
					cfg.touchRecent(infinityProviderID, infinityModelID)
					_ = cfg.save()
					fmt.Println("  Infinity (automático) ativado.")
				} else {
					fmt.Println("  Ative com /infinity on (ou /provider infinity).")
				}
			case "/effort":
				if len(parts) > 1 {
					cfg.Effort = parts[1]
					_ = cfg.save()
				}
				e := effortByID(cfg.Effort)
				fmt.Printf("  Esforço: %s — %s\n", e.ID, e.Desc)
			case "/mcp":
				if len(cfg.MCPServers) == 0 {
					fmt.Println("  Nenhum servidor MCP configurado ainda.")
				}
				for _, srv := range cfg.MCPServers {
					if srv.Disabled {
						fmt.Printf("  %s: desativado (ative na loja de MCPs)\n", srv.Name)
						continue
					}
					client, err := getMCPClient(srv)
					if err != nil {
						fmt.Printf("  %s: erro — %v\n", srv.Name, err)
						continue
					}
					var names []string
					for _, t := range client.tools {
						names = append(names, t.Name)
					}
					fmt.Printf("  %s: %s\n", srv.Name, strings.Join(names, ", "))
				}
				fmt.Println("  Loja de MCPs: na janela (Configurações → MCP) ou no terminal: freecode mcp list | freecode mcp add <id>")
			case "/models":
				fmt.Println("  Free-Models (sem chave) + provedores conectados:")
				for _, m := range Catalog {
					pc := cfg.Providers[m.Provider]
					if m.Provider != infinityProviderID && !m.Ready && !pc.Connected && pc.APIKey == "" {
						continue
					}
					mark := " "
					if m.Provider == cfg.Provider && m.ID == cfg.activeProvider().Model {
						mark = "✓"
					}
					need := ""
					price := "Grátis"
					if m.Provider == infinityProviderID {
						need = " · rotação automática das fontes grátis"
					} else if m.Ready {
						need = " · Free-Models, sem chave"
					} else if m.NeedKey {
						need = " · precisa de chave"
					} else if m.NeedEndpoint {
						need = " · precisa de serviço local"
					}
					if !m.Free {
						price = "Trial com cartão (não é free permanente)"
					}
					fmt.Printf("  %s %-34s %s · %s%s\n", mark, m.Name, m.ProviderName, price, need)
				}
				fmt.Println("  Troque com /provider <id> e /model <id>. Chaves só em Configurações → API Keys (na janela).")
			case "/mode":
				if len(parts) > 1 && (parts[1] == "build" || parts[1] == "plan" || parts[1] == "spec") {
					cfg.Mode = parts[1]
					_ = cfg.save()
				}
				fmt.Println("  Modo:", cfg.Mode)
			case "/voice":
				if len(parts) > 1 {
					cfg.VoiceOut = parts[1] == "on"
					_ = cfg.save()
				}
				fmt.Println("  Voz de resposta:", cfg.VoiceOut, "(a voz falada funciona na janela do app)")
			case "/settings":
				fmt.Println("  Configurações completas ficam na janela do app (engrenagem). Chaves de API só em Configurações → API Keys.")
				fmt.Printf("  Provedor: %s · modelo: %s · esforço: %s · modo: %s\n", cfg.Provider, cfg.activeProvider().Model, cfg.Effort, cfg.Mode)
			case "/skills":
				for _, sk := range listSkills() {
					mark := " "
					if sk.Name == cfg.ActiveSkill {
						mark = "✓"
					}
					fmt.Printf("  %s %-20s %s (%s)\n", mark, sk.Name, sk.Desc, sk.Source)
				}
				fmt.Println("  Ative com /skill <nome>. Skills suas: ~/.freecode/skills/<nome>.md")
			case "/skill":
				if len(parts) < 2 {
					fmt.Println("  Skill ativa:", map[bool]string{true: cfg.ActiveSkill, false: "(nenhuma)"}[cfg.ActiveSkill != ""])
					fmt.Println("  Uso: /skill <nome> pra ativar, /skill off pra desativar, /skills pra listar.")
				} else if parts[1] == "off" {
					cfg.ActiveSkill = ""
					_ = cfg.save()
					fmt.Println("  Skill desativada.")
				} else if sk := findSkill(parts[1]); sk != nil {
					cfg.ActiveSkill = sk.Name
					_ = cfg.save()
					fmt.Println("  Skill ativa:", sk.Name, "—", sk.Desc)
				} else {
					fmt.Println("  Skill não encontrada. /skills pra listar.")
				}
			case "/rules":
				names, text := projectRules(cfg.projectDir())
				if len(names) == 0 {
					fmt.Println("  Nenhuma regra do projeto. Crie um FREECODE.md na pasta do projeto e eu sigo ele.")
				} else {
					fmt.Println("  Regras ativas:", strings.Join(names, ", "))
					fmt.Println(text)
				}
			case "/melhorar":
				ideia := strings.TrimSpace(strings.TrimPrefix(line, parts[0]))
				if ideia == "" {
					fmt.Println("  Uso: /melhorar <ideia simples> — devolvo o prompt completo pra você editar/aprovar.")
				} else {
					depois, fonte := v17MelhorarComIA(cfg, ideia, "detalhado", "chat", v17ContextoProjeto(cfg))
					if depois == "" {
						depois = v17PromptTemplateOffline(ideia, "detalhado", "chat", v17ContextoProjeto(cfg))
						fonte = "template offline (IA free não respondeu)"
					}
					fmt.Println("  Antes:", ideia)
					fmt.Println("  Fonte:", fonte)
					fmt.Println(depois)
					fmt.Println("  (edite e cole como próxima mensagem se aprovar — nada foi enviado)")
				}
			case "/code":
				fmt.Println("  Modo Code (editor de verdade) fica na janela do app: /code lá.")
				fmt.Println("  Pasta do projeto atual:", cfg.projectDir())
			case "/projeto":
				caminho := strings.TrimSpace(strings.TrimPrefix(line, parts[0]))
				if caminho == "" {
					fmt.Println("  Projeto atual:", cfg.projectDir())
					fmt.Println("  Recentes:", strings.Join(v17RecentesLoad(), " | "))
					fmt.Println(v17GerarRepoMap(cfg).Markdown)
				} else if abs, err := v17TrocarProjeto(&server{cfg: cfg, pending: map[string]chan bool{}}, caminho); err != nil {
					fmt.Println("  Não troquei:", err)
				} else {
					fmt.Println("  Projeto trocado pra:", abs)
				}
			case "/compact":
				if compacted, ok := compactHistory(history); ok {
					history = compacted
					fmt.Println("  Conversa compactada: resumo guardado, últimas mensagens na íntegra.")
				} else {
					fmt.Println("  Conversa ainda curta, nada pra compactar.")
				}
			case "/usage":
				fmt.Println(" ", usageText())
			case "/undo":
				if msg, err := undoLastCheckpoint(); err != nil {
					fmt.Println("  Nada pra desfazer:", err)
				} else {
					fmt.Println(" ", msg)
				}
			case "/test":
				cmd := detectTestCommand(cfg.projectDir())
				if cmd == "" {
					fmt.Println("  Não achei comando de testes conhecido neste projeto (npm test, go test, pytest, cargo test, make test).")
					continue
				}
				fmt.Println("  Rodando testes com:", cmd)
				line = "Rode os testes do projeto com o comando `" + cmd + "` usando run_command. Se falhar, leia o erro, corrija o código e rode de novo, repetindo até passar ou até o limite de voltas. No fim, resuma o resultado real dos testes."
				// cai pro fluxo normal de envio abaixo
				goto send
			case "/agents", "/empresa", "/subagentes":
				task := strings.TrimSpace(strings.TrimPrefix(line, parts[0]))
				if task == "" {
					st := getCurrentTeam()
					if st == nil {
						fmt.Println("  Nenhuma equipe rodou ainda. Uso: /agents <tarefa> — ex.: /agents faz um index.html de um site de IA")
						fmt.Println("  Papéis: Líder, Programador, Designer, Testador (modelos Free-Models em paralelo).")
					} else {
						snap := st.snapshot()
						fmt.Printf("  Equipe: %s — %s\n", snap.Task, snap.Status)
						for _, a := range snap.Agents {
							fmt.Printf("    %-12s %-22s %s\n", a.Name, a.ModelName, a.Status)
						}
						if snap.Synthesis != "" {
							fmt.Println("  Síntese:", snap.Synthesis)
						}
					}
					continue
				}
				if cfg.Mode == "plan" {
					fmt.Println("  Modo Plan: a equipe não executa nada. /build pra liberar.")
					continue
				}
				fmt.Println("  Equipe trabalhando em paralelo (aprovações continuam valendo)…")
				st := buildTeamRun(cfg, task, "chat", nil)
				registerTeamRun(st)
				synthesis := runTeam(cfg, st, approve, func(ev AgentEvent) {
					switch ev.Type {
					case "agent_status":
						fmt.Printf("  [%s] %s — %s\n", ev.AgentName, ev.Status, ev.Detail)
					case "diff":
						fmt.Printf("  ✎ %s (%s) — /undo desfaz\n", ev.Title, ev.Detail)
					case "terminal":
						fmt.Println("  | " + ev.Text)
					case "info":
						fmt.Println("  ℹ " + ev.Text)
					}
				})
				fmt.Println("\n  Síntese da equipe:\n" + synthesis)
			case "/github":
				st := githubState(cfg)
				if st["connected"] == true {
					fmt.Println("  GitHub conectado como", st["user"])
				} else {
					fmt.Println("  GitHub não conectado. Conecte na janela em Configurações → GitHub (token pessoal, escopos repo e workflow).")
				}
				if st["isRepo"] == true {
					fmt.Printf("  Repo: branch %s · remoto %s · %d arquivo(s) alterado(s)\n", st["branch"], st["remote"], len(gitChangedFiles(cfg)))
					for _, c := range gitRecentCommits(cfg) {
						fmt.Println("   ", c)
					}
				} else {
					fmt.Println("  Esta pasta ainda não é um repositório git.")
				}
			case "/projetos":
				fmt.Println("  Projeto atual:", cfg.projectDir())
				fmt.Println("  Criar/abrir/clonar/trocar de projeto fica na janela do app (aba Projetos).")
			case "/ide":
				fmt.Println("  A IDE (explorador, editor, preview, modo design) fica na janela do app, aba IDE.")
			case "/navegador":
				fmt.Println("  O navegador do agente fica na janela do app, aba Navegador. Aqui o agente já usa web_search/web_fetch e browser_open com aprovação.")
			case "/assistentes":
				for _, a := range assistantCatalog {
					mark := " "
					if a.ID == activeAssistantID() {
						mark = "✓"
					}
					fmt.Printf("  %s %-28s %s — %s\n", mark, a.ID, a.Name, a.Category)
				}
				fmt.Println("  Ative com /assistente <id>, desative com /assistente off.")
			case "/assistente":
				if len(parts) < 2 {
					fmt.Println("  Assistente ativo:", map[bool]string{true: activeAssistantID(), false: "(nenhum)"}[activeAssistantID() != ""])
				} else if parts[1] == "off" {
					_ = setActiveAssistant("")
					fmt.Println("  Assistente desativado.")
				} else if a := assistantByID(parts[1]); a != nil {
					_ = setActiveAssistant(a.ID)
					fmt.Println("  Assistente ativo:", a.Name, "—", a.Desc)
				} else {
					fmt.Println("  Assistente não encontrado. /assistentes pra listar.")
				}
			case "/equipes":
				for _, tm := range listStudioTeams() {
					kind := "sua"
					if tm.Builtin {
						kind = "pronta"
					}
					fmt.Printf("  %-24s %s (%s) — papéis: %s\n", tm.ID, tm.Name, kind, strings.Join(tm.Roles, ", "))
				}
				fmt.Println("  Rode uma equipe na janela (aba Equipes/Empresa) ou peça /agents <tarefa> aqui.")
			case "/canvas":
				for _, f := range listCanvasFlows() {
					fmt.Printf("  %-24s %s — %d nó(s), %d ligação(ões)\n", f.ID, f.Name, len(f.Nodes), len(f.Edges))
				}
				fmt.Println("  Montar e executar fluxos fica na janela do app, aba Canvas.")
			case "/memoria":
				q := strings.TrimSpace(strings.TrimPrefix(line, "/memoria"))
				notes := searchMemoryNotes(cfg.projectDir(), q)
				if len(notes) == 0 {
					fmt.Println("  Nenhuma nota na memória deste projeto. Registre na janela (aba Memória) ou peça pro agente guardar com memory_add.")
				}
				for _, n := range notes {
					fmt.Printf("  %s [%s] (fonte: %s)\n    %s\n", n.Title, strings.Join(n.Tags, ", "), n.Source, truncate(strings.ReplaceAll(n.Body, "\n", " "), 160))
				}
			case "/tarefas":
				tasks := listStudioTasks()
				if len(tasks) == 0 {
					fmt.Println("  Nenhuma tarefa/rotina. Crie na janela do app, aba Tarefas (roda com o app aberto).")
				}
				for _, tk := range tasks {
					fmt.Printf("  %-28s %s · %s · status %s\n", tk.Title, tk.Schedule.Kind, map[bool]string{true: "ligada", false: "desligada"}[tk.Enabled], tk.Status)
				}
			case "/modo":
				arg := strings.TrimSpace(strings.TrimPrefix(line, "/modo"))
				if arg == "dev" || arg == "pesquisa" || arg == "revisao" {
					_ = setPowerMode(arg)
					fmt.Println("  Modo de trabalho:", arg)
				} else {
					fmt.Println("  Modo atual:", currentPowerMode(), "· troque com /modo dev|pesquisa|revisao")
				}
			case "/inbox":
				items := inboxList()
				if len(items) == 0 {
					fmt.Println("  Caixa vazia: nada precisa de você.")
				}
				for _, it := range items {
					fmt.Printf("  [%s] %s — %s (%s)\n", it.Status, it.Title, it.Kind, it.Source)
				}
			case "/conectores":
				for _, c := range connectorCatalog {
					fmt.Printf("  %-18s %s\n", c.ID, c.Name)
				}
				fmt.Println("  Conectar e permissões ficam na janela: Configurações → Conectores.")
			case "/conta":
				fmt.Println("  Conta local, bloqueio, cofre e segundo plano ficam na janela do app, aba Conta. Convidado continua funcionando sem conta.")
			case "/daemon":
				arg := strings.TrimSpace(strings.TrimPrefix(line, "/daemon"))
				switch arg {
				case "start":
					if err := startDaemon(); err != nil {
						fmt.Println("  Não consegui iniciar o segundo plano:", err)
					} else {
						fmt.Println("  Segundo plano ligado: a IA continua trabalhando ao fechar a janela.")
					}
				case "stop":
					_ = stopDaemon()
					fmt.Println("  Segundo plano parado.")
				default:
					st, _ := daemonStatus()
					fmt.Printf("  Segundo plano: rodando=%v pid=%v trabalhos=%d\n", st.Running, st.PID, len(st.Jobs))
				}
			case "/loja":
				st := loadV08(cfg)
				for _, it := range storeCatalog(st) {
					fmt.Printf("  %-10s %-28s %s\n", it.Kind, it.ID, it.Name)
				}
				fmt.Println("  Instalar, avaliar e compartilhar pacotes fica na janela, aba Loja.")
			case "/temas", "/tema":
				st := loadV08(cfg)
				for _, t := range allThemes(st) {
					mark := " "
					if t.ID == st.ActiveTheme {
						mark = "*"
					}
					fmt.Printf("  %s %-22s %s (%s)\n", mark, t.ID, t.Name, t.Mode)
				}
				fmt.Println("  Trocar e criar tema fica na janela, aba Temas.")
			case "/best":
				task := strings.TrimSpace(strings.TrimPrefix(line, "/best"))
				if task == "" {
					fmt.Println("  Uso: /best <tarefa> — vários modelos tentam, o juiz escolhe, você aprova na janela (aba Pro).")
				} else if run, err := runBestOfN(cfg, task, 3); err != nil {
					fmt.Println("  Best-of-N falhou:", err)
				} else {
					for _, r := range run.Results {
						fmt.Printf("  #%d %s nota %d %s %s\n", r.Index, r.Model, r.Score, r.Summary, r.Error)
					}
					fmt.Printf("  Vencedor: #%d. Aplicar fica na janela do app (aba Pro), com a sua aprovação.\n", run.Winner)
				}
			case "/projeto2":
				rest := strings.TrimSpace(strings.TrimPrefix(line, "/projeto2"))
				st := p2Load(cfg)
				if rest == "" || rest == "list" || rest == "listar" {
					fmt.Println("  Projeto v2 — configurações salvas (montar fica na janela, aba Projeto v2):")
					if len(st.Configs) == 0 {
						fmt.Println("    nenhuma ainda. Monte na janela: 2+ pastas, um modelo por pasta.")
					}
					for _, c := range st.Configs {
						fmt.Printf("    %s  %s (%d pastas, principal %s)\n", c.ID, c.Name, len(c.Slots), c.MainDir)
						for _, sl := range c.Slots {
							fmt.Printf("      - %s [%s] %s -> %s\n", sl.Name, sl.Role, p2ModelName(sl.Provider, sl.Model), sl.Dir)
						}
					}
					for _, r := range st.Runs {
						fmt.Printf("    run %s  %s [%s] %s\n", r.ID, r.Name, r.Status, studioTruncate(r.Task, 70))
					}
				} else if strings.HasPrefix(rest, "chat ") {
					runID := strings.TrimSpace(strings.TrimPrefix(rest, "chat "))
					if run, ok := p2GetRun(cfg, runID); ok {
						for _, m := range run.Messages {
							fmt.Printf("  [%s] %s\n", m.FromName, m.Text)
						}
						if run.Synthesis != "" {
							fmt.Println(run.Synthesis)
						}
					} else {
						fmt.Println("  Execução não encontrada:", runID)
					}
				} else if strings.HasPrefix(rest, "run ") {
					args := strings.Fields(strings.TrimPrefix(rest, "run "))
					if len(args) < 2 {
						fmt.Println("  Uso: /projeto2 run <id-ou-nome-da-config> <tarefa>")
					} else {
						var conf *p2Config
						for i := range st.Configs {
							if st.Configs[i].ID == args[0] || strings.EqualFold(st.Configs[i].Name, args[0]) {
								conf = &st.Configs[i]
							}
						}
						if conf == nil {
							fmt.Println("  Configuração não encontrada:", args[0], "(veja /projeto2)")
						} else if validated, err := p2ValidateConfig(cfg, *conf); err != nil {
							fmt.Println("  Projeto v2 inválido:", err)
						} else {
							task := strings.Join(args[1:], " ")
							run := p2NewRun(cfg, validated, task)
							p2DivideTask(cfg, &run)
							p2Mu.Lock()
							st2 := p2Load(cfg)
							st2.Runs = append(st2.Runs, run)
							_ = p2Save(cfg, st2)
							p2Mu.Unlock()
							fmt.Println("  Projeto v2 rodando:", run.ID, "— chat da equipe com /projeto2 chat", run.ID)
							syn, err := p2Execute(cfg, run.ID, approve, func(ev AgentEvent) {
								if ev.Type == "info" || ev.Type == "projeto2" {
									fmt.Println(" ", ev.Text)
								}
							})
							fmt.Println(syn)
							if err != nil {
								fmt.Println("  Erro:", err)
							}
							fmt.Println("  Integração no projeto principal fica na janela (prévia de diff + sua aprovação).")
						}
					}
				} else {
					fmt.Println("  Uso: /projeto2 | /projeto2 run <config> <tarefa> | /projeto2 chat <run>")
				}
			case "/spec":
				arg := strings.TrimSpace(strings.TrimPrefix(line, "/spec"))
				if arg == "aprovar" {
					doc := loadSpec(cfg)
					for i := range doc.Sections {
						doc.Sections[i].Approved = true
					}
					if saved, err := saveSpec(cfg, doc); err == nil && saved.Approved {
						fmt.Println("  Spec aprovada por completo (SPEC.md). /spec executar pra codificar seguindo ela.")
					} else {
						fmt.Println("  Não consegui aprovar a spec (ela existe?). Gere com /spec <ideia>.")
					}
				} else if arg == "executar" {
					doc := loadSpec(cfg)
					if !doc.Approved {
						fmt.Println("  Aprove todas as seções primeiro (/spec aprovar ou na janela, seção por seção).")
					} else {
						cfg.Mode = "build"
						_ = cfg.save()
						fmt.Println("  Spec aprovada. Peça a tarefa e eu codifico seguindo a spec, marcando o checklist.")
					}
				} else if arg != "" {
					doc := generateSpec(cfg, arg)
					if saved, err := saveSpec(cfg, doc); err == nil {
						cfg.Mode = "spec"
						_ = cfg.save()
						fmt.Printf("  Spec gerada em %s (%d seções, fonte: %s). Revise, aprove seção por seção na janela ou /spec aprovar.\n", saved.Path, len(saved.Sections), saved.Source)
					} else {
						fmt.Println("  Erro ao salvar a spec:", err)
					}
				} else {
					doc := loadSpec(cfg)
					if !doc.Exists {
						fmt.Println("  Sem spec ainda. Uso: /spec <sua ideia>")
					} else {
						fmt.Printf("  Spec: %s · aprovada=%v · %d seções · checklist %d itens (%s)\n", doc.Idea, doc.Approved, len(doc.Sections), len(doc.Checklist), doc.Path)
					}
				}
			case "/publicar":
				provider := "github"
				repoName := ""
				if len(parts) > 1 {
					provider = parts[1]
				}
				if len(parts) > 2 {
					repoName = parts[2]
				}
				pv := collectPublishFiles(cfg.projectDir())
				fmt.Printf("  Prévia: %d arquivo(s), %d bytes, index.html=%v. O site fica PÚBLICO.\n", pv.FileCount, pv.TotalSize, pv.HasIndex)
				for _, warn := range pv.Warnings {
					fmt.Println("  ⚠", warn)
				}
				if approve(ApprovalRequest{Kind: "publish", Title: "Publicar site (" + provider + ")", Detail: cfg.projectDir(), Inside: true}) {
					if url, note, err := publishSite(cfg, provider, repoName); err != nil {
						fmt.Println("  Erro ao publicar:", err)
					} else {
						fmt.Println("  Publicado:", url, "—", note)
					}
				} else {
					fmt.Println("  Publicação cancelada.")
				}
			case "/backup":
				zipData, manifest, err := buildBackupZip(&server{cfg: cfg}, backupInclude{Account: true, Projects: true, Memory: true, Config: true, Skills: true, Conversations: true}, false, nil)
				if err != nil {
					fmt.Println("  Erro no backup:", err)
				} else {
					_ = os.MkdirAll(backupDir(), 0o700)
					name := "freecode-backup-" + time.Now().Format("20060102-150405") + ".freecode-backup"
					if err := os.WriteFile(filepath.Join(backupDir(), name), zipData, 0o600); err != nil {
						fmt.Println("  Erro ao gravar backup:", err)
					} else {
						fmt.Printf("  Backup sem segredos: %s (%d arquivos, %d bytes). Segredos só na janela, com senha.\n", filepath.Join(backupDir(), name), manifest.FileCount, len(zipData))
					}
				}
			case "/visual":
				phase := "before"
				if len(parts) > 1 {
					phase = parts[1]
				}
				fmt.Println(" ", runVisualTool(cfg, map[string]any{"title": "Página do projeto", "phase": phase}))
			case "/call":
				fmt.Println("  O Modo Call é por voz na janela do app, aba Call: escolha a voz, converse, e as tarefas combinadas começam ao desligar.")
			case "/gateway":
				st := loadV08(cfg)
				fmt.Printf("  Gateway local: ligado=%v url=http://127.0.0.1:%d/v1 (token e ligar/desligar na aba Pro)\n", st.GatewayOn, st.GatewayPort)
			case "/goal", "/stop", "/grill-me":
				fmt.Println("  Esse comando roda na janela do app (acompanha rodadas, perguntas e aprovações na caixa Precisa de você).")
			case "/clear", "/reset":
				history = nil
				lastPlan = ""
				fmt.Println("  Conversa e plano limpos.")
			default:
				fmt.Println("  Comando desconhecido. /help pra ver a lista.")
			}
			continue
		}
		if line == "/start" {
			if lastPlan == "" {
				fmt.Println("  Ainda não há plano pra executar. Use /plan, peça o plano e depois /start.")
				continue
			}
			cfg.Mode = "build"
			_ = cfg.save()
			fmt.Println("  ▶ Executando o plano (modo Build, aprovações continuam valendo)…")
			line = "Execute agora, passo a passo, o plano que você apresentou. Plano:\n\n" + lastPlan + "\n\nSiga os passos na ordem, pedindo aprovação nas ações que exigem, e no fim resuma o que foi feito."
		}

	send:
		line = expandAtMentions(cfg.projectDir(), line)
		if cfg.needsKeyNow() {
			fmt.Println("  Esse modelo precisa de chave. Abra a janela do FreeCode → Configurações → API Keys e cole sua chave grátis — ou use /provider pollinations, que funciona sem chave.")
			continue
		}
		fmt.Println()
		streamed := false
		emit := func(ev AgentEvent) {
			switch ev.Type {
			case "token":
				fmt.Print(ev.Text)
				streamed = true
			case "tool":
				fmt.Printf("\n  🔧 %s\n", ev.Text)
			case "plan":
				lastPlan = ev.Text
				fmt.Println("\n  📋 Plano guardado. Digite /start pra executar.")
			case "diff":
				fmt.Printf("\n  ✎ %s (%s) — /undo desfaz\n", ev.Title, ev.Detail)
				for _, d := range ev.Diff {
					sign := " "
					if d.Kind == "add" {
						sign = "+"
					} else if d.Kind == "del" {
						sign = "-"
					}
					fmt.Printf("    %s %s\n", sign, d.Text)
				}
			case "terminal":
				fmt.Println("  | " + ev.Text)
			case "info":
				fmt.Println("\n  ℹ " + ev.Text)
			case "usage":
				if ev.Usage != nil {
					est := ""
					if ev.Usage.Estimated {
						est = " (estimativa)"
					}
					fmt.Printf("\n  [uso: %d tokens entrada + %d saída%s · %s]\n", ev.Usage.PromptTokens, ev.Usage.CompletionTokens, est, ev.Model)
				}
			case "done":
				if !streamed && ev.Text != "" {
					fmt.Print(ev.Text)
				}
				fmt.Println()
			}
		}
		_, newHistory, err := runAgent(cfg, history, line, agentOptions{Skill: cfg.ActiveSkill}, approve, emit)
		if err != nil {
			fmt.Println("\n  ❌", err)
			continue
		}
		history = newHistory
	}
}
