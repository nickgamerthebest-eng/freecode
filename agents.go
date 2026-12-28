package main

/* Subagentes em paralelo + aba Empresa (v0.5).

   A equipe divide a tarefa entre papéis (Líder, Programador, Designer,
   Pesquisador, Testador), cada um com modelo próprio tirado dos
   Free-Models/provedores conectados (com fallback), rodando AO MESMO
   TEMPO até o limite configurável (Configurações → Agentes, 1-5).
   Segurança igual ao agente principal: escrita/comando/MCP pedem
   aprovação ação por ação (ou Sempre permitir), diff + checkpoint
   compartilhado valem pra equipe, Plan continua sem executar.
   Um subagente falhar não derruba os outros; no fim o Líder sintetiza. */

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
)

type TeamAgent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Task       string `json:"task"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	ModelName  string `json:"modelName"`
	Status     string `json:"status"` // fila | trabalhando | aguardando | pronto | erro | cancelado
	Detail     string `json:"detail,omitempty"`
	Result     string `json:"result,omitempty"`
	Error      string `json:"error,omitempty"`
	Color      string `json:"color"`
	StartedAt  string `json:"startedAt,omitempty"`
	FinishedAt string `json:"finishedAt,omitempty"`
}

type TeamRun struct {
	ID        string      `json:"id"`
	Task      string      `json:"task"`
	Source    string      `json:"source"` // chat | empresa | tool
	Status    string      `json:"status"` // trabalhando | pausado | pronto | erro | cancelado
	Agents    []TeamAgent `json:"agents"`
	Synthesis string      `json:"synthesis,omitempty"`
	Files     []string    `json:"files,omitempty"`
	CreatedAt string      `json:"createdAt"`
}

type teamRunState struct {
	mu        sync.Mutex
	run       *TeamRun
	cancelled bool
	paused    bool
	pauseCh   chan struct{} // fechado = liberado
	done      bool
}

func (t *teamRunState) snapshot() *TeamRun {
	t.mu.Lock()
	defer t.mu.Unlock()
	cp := *t.run
	cp.Agents = append([]TeamAgent(nil), t.run.Agents...)
	cp.Files = append([]string(nil), t.run.Files...)
	return &cp
}

func (t *teamRunState) isCancelled() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.cancelled
}

// waitIfPaused bloqueia enquanto pausado; false = cancelado.
func (t *teamRunState) waitIfPaused() bool {
	for {
		t.mu.Lock()
		if t.cancelled {
			t.mu.Unlock()
			return false
		}
		if !t.paused {
			t.mu.Unlock()
			return true
		}
		ch := t.pauseCh
		t.mu.Unlock()
		<-ch
	}
}

func (t *teamRunState) setPaused(p bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done || t.cancelled {
		return
	}
	if p && !t.paused {
		t.paused = true
		t.pauseCh = make(chan struct{})
		t.run.Status = "pausado"
	} else if !p && t.paused {
		t.paused = false
		close(t.pauseCh)
		t.run.Status = "trabalhando"
	}
}

func (t *teamRunState) cancel() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return
	}
	t.cancelled = true
	if t.paused {
		t.paused = false
		close(t.pauseCh)
	}
	t.run.Status = "cancelado"
}

type roleDef struct {
	Role   string
	Name   string
	Color  string
	Tools  []string // nil = todas do modo
	Prompt string
	Task   func(task string) string
}

var teamRoles = []roleDef{
	{
		Role: "lider", Name: "Líder", Color: "#f5c542",
		Tools:  []string{"list_files", "read_file", "web_search", "web_fetch"},
		Prompt: "Você é o LÍDER da equipe. Você NÃO escreve arquivos nem roda comandos. Leia o projeto se precisar e entregue um plano curto e claro de como a tarefa deve ser feita, com os arquivos envolvidos e os cuidados. Seus colegas já estão trabalhando em paralelo nas partes deles.",
		Task: func(task string) string {
			return "Planeje e coordene esta tarefa da equipe (só leitura, sem executar): " + task
		},
	},
	{
		Role: "programador", Name: "Programador", Color: "#4da3ff",
		Tools:  nil, // todas: é quem constrói
		Prompt: "Você é o PROGRAMADOR da equipe: é quem constrói a parte principal (estrutura, lógica, arquivos centrais). Colegas trabalham em paralelo (design, pesquisa, testes) — não espere por eles. Se a tarefa for um site/arquivo único, crie o arquivo completo e funcional. Termine resumindo o que criou/alterou.",
		Task: func(task string) string {
			return "Construa a parte principal desta tarefa: " + task
		},
	},
	{
		Role: "designer", Name: "Designer", Color: "#ff7ac6",
		Tools:  []string{"list_files", "read_file", "edit_file", "web_search", "web_fetch"},
		Prompt: "Você é o DESIGNER da equipe: cuida do visual (layout, cores, tipografia, animações). Use edit_file só em trechos visuais (CSS/estilo/apresentação) de arquivos que já existem; NUNCA sobrescreva um arquivo inteiro nem mexa na lógica — o Programador está construindo em paralelo. Se o arquivo principal ainda não existir, entregue no resumo o CSS/paleta/layout prontos pra aplicar, sem criar arquivo concorrente.",
		Task: func(task string) string {
			return "Cuide do visual desta tarefa (layout, cores, estilo), sem sobrescrever o trabalho do Programador: " + task
		},
	},
	{
		Role: "pesquisador", Name: "Pesquisador", Color: "#7ee2a0",
		Tools:  []string{"list_files", "read_file", "web_search", "web_fetch"},
		Prompt: "Você é o PESQUISADOR da equipe: só leitura e web. Traga fatos, referências e o que o projeto já tem que seja útil pra tarefa, com fontes quando usar a web. Não escreva arquivos.",
		Task: func(task string) string {
			return "Pesquise o que ajuda nesta tarefa (projeto + web, com fontes): " + task
		},
	},
	{
		Role: "testador", Name: "Testador", Color: "#b18cff",
		Tools:  []string{"list_files", "read_file", "run_command"},
		Prompt: "Você é o TESTADOR da equipe: confira o projeto, rode os testes/checagens que existirem (com aprovação) e aponte problemas com evidência. Você NÃO escreve nem edita arquivos — quem corrige é o Programador. Se os arquivos da tarefa ainda estão sendo criados em paralelo, teste o que já existe e diga o que falta conferir depois.",
		Task: func(task string) string {
			return "Teste e revise o que der desta tarefa, com evidência (sem editar arquivos): " + task
		},
	},
	// v1.7: papéis de delegação do agente principal.
	{
		Role: "revisor", Name: "Revisor", Color: "#ffffff",
		Tools:  []string{"list_files", "read_file", "web_search", "web_fetch"},
		Prompt: "Você é o REVISOR: só leitura. Revise o código/diff indicado procurando bug, erro de lógica, segurança (segredo vazado, entrada sem validar), caso limite esquecido e código confuso. Aponte cada achado com arquivo:linha e gravidade (alta/média/baixa). Não edite nada.",
		Task: func(task string) string {
			return "Revise com arquivo:linha e gravidade (só leitura, sem editar): " + task
		},
	},
	{
		Role: "documentador", Name: "Documentador", Color: "#cccccc",
		Tools:  []string{"list_files", "read_file", "write_file", "edit_file"},
		Prompt: "Você é o DOCUMENTADOR: escreva/atualize documentação (README, comentários, guia) em português simples, só com o que o código realmente faz — leia antes, não invente recurso. Edição de arquivo pede aprovação como sempre.",
		Task: func(task string) string {
			return "Documente em português simples, lendo o código antes: " + task
		},
	},
}

// v17RoleAliases: verbos de delegação → papel (pesquisar/revisar/testar/documentar).
var v17RoleAliases = map[string]string{
	"pesquisar": "pesquisador", "pesquisa": "pesquisador",
	"revisar": "revisor", "revisao": "revisor", "revisão": "revisor",
	"testar": "testador", "teste": "testador",
	"documentar": "documentador", "documentacao": "documentador", "documentação": "documentador",
	"programar": "programador", "codificar": "programador",
	"planejar": "lider", "design": "designer",
}

func roleByID(id string) *roleDef {
	if alias, ok := v17RoleAliases[strings.ToLower(strings.TrimSpace(id))]; ok {
		id = alias
	}
	for i := range teamRoles {
		if teamRoles[i].Role == id || strings.EqualFold(teamRoles[i].Name, id) {
			return &teamRoles[i]
		}
	}
	return nil
}

// defaultTeamRoles: equipe padrão conforme a quantidade pedida.
func defaultTeamRoles(n int) []string {
	switch {
	case n <= 1:
		return []string{"programador"}
	case n == 2:
		return []string{"programador", "testador"}
	case n == 3:
		return []string{"lider", "programador", "testador"}
	case n == 4:
		return []string{"lider", "programador", "designer", "testador"}
	default:
		return []string{"lider", "programador", "designer", "pesquisador", "testador"}
	}
}

type modelPick struct {
	Provider, Model, Name string
}

// teamModelPool: modelos disponíveis pra equipe — atual primeiro, depois
// Free-Models prontos (variando provedor) e provedores conectados.
func teamModelPool(cfg *Config) []modelPick {
	var pool []modelPick
	seen := map[string]bool{}
	add := func(prov, model, name string) {
		key := prov + "/" + model
		if prov == "" || model == "" || seen[key] {
			return
		}
		pc, ok := cfg.Providers[prov]
		if !ok || pc.BaseURL == "" || strings.Contains(pc.BaseURL, "{account_id}") {
			return
		}
		if presetByID(prov).NeedKey && pc.APIKey == "" {
			return
		}
		seen[key] = true
		pool = append(pool, modelPick{prov, model, name})
	}
	cur := cfg.activeProvider()
	curName := cur.Model
	if cm := catalogModel(cfg.Provider, cur.Model); cm != nil {
		curName = cm.Name
	}
	add(cfg.Provider, cur.Model, curName)
	// Free-Models prontos, um por provedor primeiro (espalha o limite)
	readyByProv := map[string][]CatalogModel{}
	var provOrder []string
	for _, m := range Catalog {
		if !m.Ready {
			continue
		}
		if _, ok := readyByProv[m.Provider]; !ok {
			provOrder = append(provOrder, m.Provider)
		}
		readyByProv[m.Provider] = append(readyByProv[m.Provider], m)
	}
	for round := 0; round < 4; round++ {
		for _, prov := range provOrder {
			if round < len(readyByProv[prov]) {
				m := readyByProv[prov][round]
				add(m.Provider, m.ID, m.Name)
			}
		}
	}
	// Provedores conectados (chave do usuário / local ativo)
	for _, m := range Catalog {
		if m.Ready {
			continue
		}
		pc := cfg.Providers[m.Provider]
		if pc.Connected || pc.APIKey != "" {
			add(m.Provider, m.ID, m.Name)
		}
	}
	return pool
}

type teamSpec struct {
	Role string
	Task string // vazio = tarefa padrão do papel
}

// buildTeamRun monta a equipe (papéis + modelos) sem executar.
func buildTeamRun(cfg *Config, task, source string, specs []teamSpec) *teamRunState {
	if len(specs) == 0 {
		specs = nil
		for _, r := range defaultTeamRoles(4) {
			specs = append(specs, teamSpec{Role: r})
		}
	}
	if len(specs) > 5 {
		specs = specs[:5]
	}
	pool := teamModelPool(cfg)
	run := &TeamRun{
		ID:        fmt.Sprintf("team-%d", time.Now().UnixNano()%100000000),
		Task:      task,
		Source:    source,
		Status:    "trabalhando",
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	for i, sp := range specs {
		rd := roleByID(sp.Role)
		if rd == nil {
			rd = &teamRoles[1] // programador
		}
		agentTask := sp.Task
		if agentTask == "" {
			agentTask = rd.Task(task)
		}
		pick := modelPick{cfg.Provider, cfg.activeProvider().Model, cfg.activeProvider().Model}
		if len(pool) > 0 {
			pick = pool[i%len(pool)]
		}
		run.Agents = append(run.Agents, TeamAgent{
			ID: fmt.Sprintf("%s-%d", rd.Role, i+1), Name: rd.Name, Role: rd.Role,
			Task: agentTask, Provider: pick.Provider, Model: pick.Model, ModelName: pick.Name,
			Status: "fila", Detail: "na fila…", Color: rd.Color,
		})
	}
	return &teamRunState{run: run}
}

// runTeam executa a equipe em paralelo e devolve a síntese.
// emit recebe eventos de status (type "agent_status"/"team") e os eventos
// normais de cada agente (approval/diff/terminal/info/usage) marcados com
// AgentID. Aprovações continuam valendo ação por ação.
func runTeam(cfg *Config, st *teamRunState, approve Approver, emit func(AgentEvent)) string {
	parallel := cfg.agentParallel()
	sem := make(chan struct{}, parallel)
	checkpoint := &checkpointSession{}
	var writeMu sync.Mutex

	emitTeam := func() {
		snap := st.snapshot()
		emit(AgentEvent{Type: "team", RunID: snap.ID, Status: snap.Status, Team: snap})
	}
	setAgent := func(idx int, status, detail string) {
		st.mu.Lock()
		a := &st.run.Agents[idx]
		a.Status = status
		if detail != "" {
			a.Detail = detail
		}
		if status == "trabalhando" && a.StartedAt == "" {
			a.StartedAt = time.Now().Format(time.RFC3339Nano)
		}
		if status == "pronto" || status == "erro" || status == "cancelado" {
			a.FinishedAt = time.Now().Format(time.RFC3339Nano)
		}
		cp := *a
		runID := st.run.ID
		st.mu.Unlock()
		emit(AgentEvent{Type: "agent_status", RunID: runID, AgentID: cp.ID, AgentName: cp.Name, Role: cp.Role, Status: cp.Status, Detail: cp.Detail, Agent: &cp})
	}
	emitTeam()

	var wg sync.WaitGroup
	for i := range st.run.Agents {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			// Fila do limite de paralelismo (modelos free têm ritmo)
			select {
			case sem <- struct{}{}:
			}
			defer func() { <-sem }()
			if !st.waitIfPaused() || st.isCancelled() {
				setAgent(idx, "cancelado", "cancelado antes de começar")
				return
			}
			st.mu.Lock()
			agent := st.run.Agents[idx]
			st.mu.Unlock()
			rd := roleByID(agent.Role)
			var toolAllow map[string]bool
			if rd != nil && rd.Tools != nil {
				toolAllow = map[string]bool{}
				for _, tn := range rd.Tools {
					toolAllow[tn] = true
				}
			}
			setAgent(idx, "trabalhando", statusDetailForRole(agent.Role))
			agentEmit := func(ev AgentEvent) {
				ev.RunID = st.run.ID
				ev.AgentID = agent.ID
				ev.AgentName = agent.Name
				ev.Role = agent.Role
				switch ev.Type {
				case "token", "done", "plan":
					return // texto do subagente não polui o chat; vai no resultado
				case "tool":
					setAgent(idx, "trabalhando", toolDetail(ev.Text))
					return
				case "diff":
					st.mu.Lock()
					found := false
					for _, f := range st.run.Files {
						if f == ev.Path {
							found = true
						}
					}
					if !found && ev.Path != "" {
						st.run.Files = append(st.run.Files, ev.Path)
					}
					st.mu.Unlock()
				case "approval":
					setAgent(idx, "aguardando", "esperando sua aprovação…")
				}
				emit(ev)
				if ev.Type == "approval" {
					// volta a "trabalhando" quando a decisão sair (o runAgent segue)
					go func() {
						time.Sleep(300 * time.Millisecond)
						st.mu.Lock()
						cur := st.run.Agents[idx].Status
						st.mu.Unlock()
						if cur == "aguardando" {
							setAgent(idx, "trabalhando", statusDetailForRole(agent.Role))
						}
					}()
				}
			}
			extra := ""
			if rd != nil {
				extra = rd.Prompt
			}
			extra += fmt.Sprintf("\nVocê faz parte de uma equipe de %d agentes trabalhando em paralelo nesta tarefa geral: %s\nEntregue só a sua parte, de forma completa, e termine com um resumo curto do que fez (arquivos, evidências, pendências).", len(st.run.Agents), st.run.Task)
			result, _, err := runAgent(cfg, nil, agent.Task, agentOptions{
				Skill: cfg.ActiveSkill, ProviderID: agent.Provider, ModelID: agent.Model,
				SystemExtra: extra, ToolAllow: toolAllow, IsSubagent: true,
				Checkpoint: checkpoint, WriteMu: &writeMu,
				Cancelled: st.isCancelled, WaitIfPaused: st.waitIfPaused, Team: st,
				AgentName: agent.Name, Role: agent.Role,
			}, approve, agentEmit)
			if err != nil {
				if st.isCancelled() {
					setAgent(idx, "cancelado", "cancelado")
					st.mu.Lock()
					st.run.Agents[idx].Error = "cancelado pelo usuário"
					st.mu.Unlock()
				} else {
					// Um falhar não derruba os outros.
					st.mu.Lock()
					st.run.Agents[idx].Error = err.Error()
					st.mu.Unlock()
					setAgent(idx, "erro", "falhou — os colegas continuam")
				}
				emitTeam()
				return
			}
			st.mu.Lock()
			st.run.Agents[idx].Result = result
			st.mu.Unlock()
			setAgent(idx, "pronto", "terminou a parte dele")
			emitTeam()
		}(i)
	}
	wg.Wait()

	// Síntese do Líder (ou resumo determinístico se ele falhar/cancelar)
	synthesis := ""
	if !st.isCancelled() {
		synthesis = synthesizeTeam(cfg, st, approve, emit)
	}
	st.mu.Lock()
	st.done = true
	if st.cancelled {
		st.run.Status = "cancelado"
		if synthesis == "" {
			synthesis = "Equipe cancelada pelo usuário. O que já foi alterado continua com checkpoint — /undo desfaz o último lote."
		}
	} else {
		st.run.Status = "pronto"
	}
	st.run.Synthesis = synthesis
	st.mu.Unlock()
	emitTeam()
	return synthesis
}

func statusDetailForRole(role string) string {
	switch role {
	case "lider":
		return "planejando…"
	case "programador":
		return "escrevendo código…"
	case "designer":
		return "cuidando do visual…"
	case "pesquisador":
		return "pesquisando…"
	case "testador":
		return "testando…"
	}
	return "trabalhando…"
}

func toolDetail(tool string) string {
	switch tool {
	case "write_file":
		return "escrevendo arquivo…"
	case "edit_file":
		return "editando arquivo…"
	case "read_file", "list_files":
		return "lendo o projeto…"
	case "run_command":
		return "rodando comando…"
	case "web_search":
		return "buscando na web…"
	case "web_fetch":
		return "lendo página…"
	}
	return "usando " + tool + "…"
}

func synthesizeTeam(cfg *Config, st *teamRunState, approve Approver, emit func(AgentEvent)) string {
	snap := st.snapshot()
	var b strings.Builder
	b.WriteString("Tarefa da equipe: " + snap.Task + "\n\nResultados dos agentes:\n")
	okCount := 0
	for _, a := range snap.Agents {
		b.WriteString(fmt.Sprintf("\n## %s (%s, modelo %s) — %s\n", a.Name, a.Role, a.ModelName, a.Status))
		if a.Error != "" {
			b.WriteString("Erro: " + a.Error + "\n")
		}
		if a.Result != "" {
			b.WriteString(truncate(a.Result, 6000) + "\n")
			okCount++
		}
	}
	if len(snap.Files) > 0 {
		b.WriteString("\nArquivos alterados: " + strings.Join(snap.Files, ", ") + "\n")
	}
	// Líder sintetiza com o modelo dele (somente leitura)
	leader := snap.Agents[0]
	for _, a := range snap.Agents {
		if a.Role == "lider" {
			leader = a
		}
	}
	prompt := b.String() + "\nSintetize pra pessoa usuária, em português claro: o que a equipe fez, arquivos criados/alterados, o que foi testado, o que falhou ou ficou pendente e o próximo passo. Não invente nada além dos resultados acima. Seja direto."
	result, _, err := runAgent(cfg, nil, prompt, agentOptions{
		ProviderID: leader.Provider, ModelID: leader.Model, IsSubagent: true,
		ToolAllow:    map[string]bool{},
		SystemExtra:  "Você é o LÍDER sintetizando o trabalho da equipe. Sem ferramentas: só o resumo final honesto.",
		Cancelled:    st.isCancelled,
		WaitIfPaused: st.waitIfPaused,
	}, approve, func(ev AgentEvent) {})
	if err == nil && strings.TrimSpace(result) != "" {
		return result
	}
	// Fallback determinístico: nunca ficar sem síntese.
	var out strings.Builder
	out.WriteString(fmt.Sprintf("Equipe terminou: %d de %d agentes entregaram.\n", okCount, len(snap.Agents)))
	for _, a := range snap.Agents {
		out.WriteString(fmt.Sprintf("\n- %s (%s): %s", a.Name, a.ModelName, a.Status))
		if a.Error != "" {
			out.WriteString(" — " + a.Error)
		}
	}
	if len(snap.Files) > 0 {
		out.WriteString("\n\nArquivos alterados: " + strings.Join(snap.Files, ", ") + " (checkpoint guardado, /undo desfaz).")
	}
	return out.String()
}

func spawnSubagentsToolDef() ToolDef {
	return toolDef("spawn_subagents",
		"Dispara subagentes em paralelo (cada um com papel e modelo próprios) pra partes independentes da tarefa e devolve a síntese da equipe. Papéis: lider (planeja, só leitura), programador (constrói), designer (visual, só edita trechos de estilo), pesquisador/pesquisar (leitura+web), revisor/revisar (só leitura, arquivo:linha), testador/testar (testa, não edita), documentador/documentar (README/comentários). Escrita/comando dos subagentes continua pedindo aprovação.",
		map[string]any{
			"task": map[string]any{"type": "string", "description": "Tarefa geral da equipe"},
			"agents": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"role": map[string]any{"type": "string", "description": "lider|programador|designer|pesquisador|revisor|testador|documentador (ou pesquisar|revisar|testar|documentar)"},
						"task": map[string]any{"type": "string", "description": "Parte específica deste agente"},
					},
					"required": []string{"role", "task"},
				},
			},
		}, []string{"task", "agents"})
}

// runSpawnSubagentsTool: a ferramenta do agente principal.
func runSpawnSubagentsTool(cfg *Config, args map[string]any, approve Approver, emit func(AgentEvent), opts agentOptions) string {
	task, _ := args["task"].(string)
	if strings.TrimSpace(task) == "" {
		return "Erro: informe a tarefa geral da equipe."
	}
	var specs []teamSpec
	if raw, ok := args["agents"].([]any); ok {
		for _, item := range raw {
			m, _ := item.(map[string]any)
			role, _ := m["role"].(string)
			t, _ := m["task"].(string)
			if roleByID(role) != nil && strings.TrimSpace(t) != "" {
				specs = append(specs, teamSpec{Role: role, Task: t})
			}
		}
	}
	if len(specs) == 0 {
		return "Erro: informe ao menos um agente com papel válido (lider, programador, designer, pesquisador, revisor, testador, documentador) e a parte dele."
	}
	if cfg.Mode == "plan" {
		return "Modo Plan ativo: subagentes não executam nada. Apresente o plano e peça /start."
	}
	st := buildTeamRun(cfg, task, "tool", specs)
	if opts.Team != nil {
		// equipe dentro de equipe não acontece (IsSubagent bloqueia), mas por segurança:
		return "Subagente não pode disparar outra equipe."
	}
	registerTeamRun(st)
	synthesis := runTeam(cfg, st, approve, emit)
	snap := st.snapshot()
	var b strings.Builder
	b.WriteString("Síntese da equipe:\n" + synthesis + "\n\nDetalhe por agente:\n")
	for _, a := range snap.Agents {
		b.WriteString(fmt.Sprintf("\n## %s (%s) — %s\n", a.Name, a.ModelName, a.Status))
		if a.Error != "" {
			b.WriteString("Erro: " + a.Error + "\n")
		}
		b.WriteString(truncate(a.Result, 4000) + "\n")
	}
	data, _ := json.Marshal(snap.Files)
	b.WriteString("\nArquivos alterados: " + string(data))
	return b.String()
}

/* Registro da equipe atual (painel /agents, Empresa, pausa/cancelar) */

var teamRegistryMu sync.Mutex
var currentTeam *teamRunState

func registerTeamRun(st *teamRunState) {
	teamRegistryMu.Lock()
	currentTeam = st
	teamRegistryMu.Unlock()
}

func getCurrentTeam() *teamRunState {
	teamRegistryMu.Lock()
	defer teamRegistryMu.Unlock()
	return currentTeam
}
