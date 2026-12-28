package main

/* v1.7 Subagentes de verdade: o principal (ou você, pelo painel)
   delega pra subagentes paralelos com contexto próprio —
   pesquisar, revisar, testar, documentar, programar, planejar,
   design — e o resultado resumido volta sem poluir a conversa.
   Painel mostra cada um (status, modelo, tarefa, resumo), espelha
   no Show de Agentes/Empresa (teamRegistry) e dá pra cancelar a
   delegação inteira ou um subagente só. Limite de paralelismo
   configurável (1-5, cfg.AgentParallel). Aprovações NUNCA puladas:
   a cópia de config dos subagentes desliga o AlwaysAllow, então
   escrita/comando sempre pedem cartão. Subagente personalizado:
   nome, instrução própria e modelo (provedor/modelo). */

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type v17CustomAgente struct {
	ID        string `json:"id"`
	Nome      string `json:"nome"`
	Instrucao string `json:"instrucao"`
	Provider  string `json:"provider,omitempty"` // vazio = automático (pool free/Infinity)
	Model     string `json:"model,omitempty"`
	PapelBase string `json:"papelBase,omitempty"` // ferramentas do papel (padrão programador)
	CriadoEm  int64  `json:"criadoEm"`
}

type v17CustomStore struct {
	Agentes []v17CustomAgente `json:"agentes,omitempty"`
}

func v17CustomPath() string { return filepath.Join(homeDir(), "subagentes-personalizados.json") }

func v17CustomLoad() v17CustomStore {
	var st v17CustomStore
	studioReadJSON(v17CustomPath(), &st)
	if st.Agentes == nil {
		st.Agentes = []v17CustomAgente{}
	}
	return st
}

func v17CustomSave(st v17CustomStore) { _ = studioWriteJSON(v17CustomPath(), st) }

func v17CustomPorID(id string) (v17CustomAgente, bool) {
	for _, a := range v17CustomLoad().Agentes {
		if a.ID == id {
			return a, true
		}
	}
	return v17CustomAgente{}, false
}

type v17SubAgente struct {
	ID       string `json:"id"`
	Nome     string `json:"nome"`
	Papel    string `json:"papel"`
	Tarefa   string `json:"tarefa"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
	Status   string `json:"status"` // fila|trabalhando|aguardando|pronto|erro|cancelado
	Detalhe  string `json:"detalhe,omitempty"`
	Resumo   string `json:"resumo,omitempty"`
	Erro     string `json:"erro,omitempty"`
}

type v17SubRun struct {
	ID       string         `json:"id"`
	Tarefa   string         `json:"tarefa"`
	Status   string         `json:"status"` // trabalhando|pronto|cancelado
	Agentes  []v17SubAgente `json:"agentes"`
	Sintese  string         `json:"sintese,omitempty"`
	CriadoEm int64          `json:"criadoEm"`
	Arquivos []string       `json:"arquivos,omitempty"`
}

type v17SubRunState struct {
	mu        sync.Mutex
	run       v17SubRun
	cancelled map[string]bool // por agente; "" = todos
	done      bool
}

func (st *v17SubRunState) isCancelled(agentID string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.cancelled[""] || st.cancelled[agentID]
}

func (st *v17SubRunState) snapshot() v17SubRun {
	st.mu.Lock()
	defer st.mu.Unlock()
	cp := st.run
	cp.Agentes = append([]v17SubAgente(nil), st.run.Agentes...)
	cp.Arquivos = append([]string(nil), st.run.Arquivos...)
	return cp
}

var (
	v17SubMu    sync.Mutex
	v17SubRuns  = map[string]*v17SubRunState{}
	v17SubOrdem []string
	// injetável em teste: roda um subagente e devolve o resumo.
	v17RunSubFunc = v17RunSubReal
)

func v17SubRunsResumo() []map[string]any {
	v17SubMu.Lock()
	ids := append([]string(nil), v17SubOrdem...)
	v17SubMu.Unlock()
	out := []map[string]any{}
	for i := len(ids) - 1; i >= 0 && len(out) < 5; i-- {
		v17SubMu.Lock()
		st := v17SubRuns[ids[i]]
		v17SubMu.Unlock()
		if st == nil {
			continue
		}
		snap := st.snapshot()
		agentes := []map[string]any{}
		for _, a := range snap.Agentes {
			agentes = append(agentes, map[string]any{"nome": a.Nome, "papel": a.Papel,
				"status": a.Status, "model": a.Model})
		}
		out = append(out, map[string]any{"id": snap.ID, "tarefa": snap.Tarefa,
			"status": snap.Status, "agentes": agentes})
	}
	return out
}

type v17DelegarSpec struct {
	Papel    string `json:"papel"`    // pesquisar|revisar|testar|documentar|programador|lider|designer
	CustomID string `json:"customId"` // subagente personalizado
	Tarefa   string `json:"tarefa"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

// v17MontarDelegacao resolve papéis/personalizados/modelos sem executar.
func v17MontarDelegacao(cfg *Config, tarefa string, specs []v17DelegarSpec) (*v17SubRunState, error) {
	if strings.TrimSpace(tarefa) == "" {
		return nil, fmt.Errorf("informe a tarefa geral da delegação")
	}
	if len(specs) == 0 {
		specs = []v17DelegarSpec{{Papel: "pesquisar"}, {Papel: "programador"}, {Papel: "testar"}}
	}
	if len(specs) > 8 {
		specs = specs[:8]
	}
	pool := teamModelPool(cfg)
	run := v17SubRun{ID: studioNewID("deleg"), Tarefa: tarefa, Status: "trabalhando",
		CriadoEm: time.Now().Unix()}
	for i, sp := range specs {
		ag := v17SubAgente{ID: fmt.Sprintf("sub-%d", i+1), Status: "fila", Detalhe: "na fila…"}
		rd := roleByID(sp.Papel)
		if sp.CustomID != "" {
			custom, ok := v17CustomPorID(sp.CustomID)
			if !ok {
				return nil, fmt.Errorf("subagente personalizado não encontrado: %s", sp.CustomID)
			}
			ag.Nome = custom.Nome
			ag.Papel = "personalizado:" + custom.ID
			if custom.PapelBase != "" {
				rd = roleByID(custom.PapelBase)
			}
			if sp.Provider == "" {
				sp.Provider, sp.Model = custom.Provider, custom.Model
			}
		}
		if rd == nil {
			rd = roleByID("programador")
		}
		if ag.Nome == "" {
			ag.Nome = rd.Name
			ag.Papel = rd.Role
		}
		ag.Tarefa = strings.TrimSpace(sp.Tarefa)
		if ag.Tarefa == "" {
			ag.Tarefa = rd.Task(tarefa)
		}
		// modelo: pedido > pool free/Infinity (variando) > atual
		if sp.Provider != "" && sp.Model != "" {
			ag.Provider, ag.Model = sp.Provider, sp.Model
		} else if len(pool) > 0 {
			pick := pool[i%len(pool)]
			ag.Provider, ag.Model = pick.Provider, pick.Model
		} else {
			ag.Provider, ag.Model = cfg.Provider, cfg.activeProvider().Model
		}
		run.Agentes = append(run.Agentes, ag)
	}
	return &v17SubRunState{run: run, cancelled: map[string]bool{}}, nil
}

func v17RunSubReal(cfg *Config, st *v17SubRunState, idx int, approve Approver, emit func(AgentEvent)) (string, error) {
	st.mu.Lock()
	ag := st.run.Agentes[idx]
	geral := st.run.Tarefa
	st.mu.Unlock()

	papelBase := ag.Papel
	extra := ""
	if strings.HasPrefix(ag.Papel, "personalizado:") {
		custom, _ := v17CustomPorID(strings.TrimPrefix(ag.Papel, "personalizado:"))
		extra = "Você é o subagente personalizado \"" + custom.Nome + "\". Instrução do dono: " + custom.Instrucao
		papelBase = custom.PapelBase
		if papelBase == "" {
			papelBase = "programador"
		}
	}
	rd := roleByID(papelBase)
	var toolAllow map[string]bool
	if rd != nil {
		if extra == "" {
			extra = rd.Prompt
		}
		if rd.Tools != nil {
			toolAllow = map[string]bool{}
			for _, tn := range rd.Tools {
				toolAllow[tn] = true
			}
		}
	}
	extra += fmt.Sprintf("\nVocê é um subagente com contexto próprio, trabalhando em paralelo numa delegação. Tarefa geral: %s\nEntregue só a sua parte e termine com um resumo curto (o que fez, evidências, pendências). Só o resumo volta pro agente principal.", geral)

	// Aprovações nunca puladas: AlwaysAllow desligado pros subagentes.
	cfgSub := cfg.clone()
	cfgSub.AlwaysAllow = false
	agentEmit := func(ev AgentEvent) {
		ev.AgentID = ag.ID
		ev.AgentName = ag.Nome
		ev.Role = ag.Papel
		switch ev.Type {
		case "token", "done", "plan":
			return // texto do subagente não polui o chat
		case "tool":
			v17SubSet(st, idx, "trabalhando", toolDetail(ev.Text))
			return
		case "approval":
			v17SubSet(st, idx, "aguardando", "esperando sua aprovação…")
		case "diff":
			st.mu.Lock()
			found := false
			for _, f := range st.run.Arquivos {
				if f == ev.Path {
					found = true
				}
			}
			if !found && ev.Path != "" {
				st.run.Arquivos = append(st.run.Arquivos, ev.Path)
			}
			st.mu.Unlock()
		}
		emit(ev)
	}
	result, _, err := runAgent(cfgSub, nil, ag.Tarefa, agentOptions{
		Skill: cfg.ActiveSkill, ProviderID: ag.Provider, ModelID: ag.Model,
		SystemExtra: extra, ToolAllow: toolAllow, IsSubagent: true,
		Cancelled: func() bool { return st.isCancelled(ag.ID) },
		AgentName: ag.Nome, Role: ag.Papel,
	}, approve, agentEmit)
	return result, err
}

func v17SubSet(st *v17SubRunState, idx int, status, detalhe string) {
	st.mu.Lock()
	if idx < len(st.run.Agentes) {
		st.run.Agentes[idx].Status = status
		if detalhe != "" {
			st.run.Agentes[idx].Detalhe = detalhe
		}
	}
	st.mu.Unlock()
	v17EspelharNoShow(st)
}

// v17EspelharNoShow: o Show de Agentes/Empresa lê o teamRegistry;
// espelha a delegação lá pra aparecer no palco.
func v17EspelharNoShow(st *v17SubRunState) {
	snap := st.snapshot()
	team := &TeamRun{ID: snap.ID, Task: snap.Tarefa, Source: "subagentes",
		Status: snap.Status, Synthesis: snap.Sintese, Files: snap.Arquivos,
		CreatedAt: time.Unix(snap.CriadoEm, 0).Format(time.RFC3339)}
	for _, a := range snap.Agentes {
		team.Agents = append(team.Agents, TeamAgent{ID: a.ID, Name: a.Nome,
			Role: a.Papel, Task: a.Tarefa, Provider: a.Provider, Model: a.Model,
			ModelName: a.Model, Status: a.Status, Detail: a.Detalhe,
			Result: a.Resumo, Error: a.Erro, Color: "#ffffff"})
	}
	registerTeamRun(&teamRunState{run: team, cancelled: snap.Status == "cancelado",
		done: snap.Status != "trabalhando"})
}

// v17ExecutarDelegacao roda em paralelo até o limite e sintetiza.
func v17ExecutarDelegacao(cfg *Config, st *v17SubRunState, approve Approver, emit func(AgentEvent)) string {
	parallel := cfg.agentParallel()
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	v17EspelharNoShow(st)
	for i := range st.run.Agentes {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			st.mu.Lock()
			agID := st.run.Agentes[idx].ID
			st.mu.Unlock()
			if st.isCancelled(agID) {
				v17SubSet(st, idx, "cancelado", "cancelado antes de começar")
				return
			}
			v17SubSet(st, idx, "trabalhando", "trabalhando na parte dele…")
			resumo, err := v17RunSubFunc(cfg, st, idx, approve, emit)
			st.mu.Lock()
			if err != nil {
				if st.cancelled[""] || st.cancelled[agID] {
					st.run.Agentes[idx].Status = "cancelado"
					st.run.Agentes[idx].Erro = "cancelado por você"
				} else {
					st.run.Agentes[idx].Status = "erro"
					st.run.Agentes[idx].Erro = err.Error()
					st.run.Agentes[idx].Detalhe = "falhou — os colegas continuam"
				}
			} else {
				st.run.Agentes[idx].Status = "pronto"
				st.run.Agentes[idx].Detalhe = "terminou a parte dele"
				// Resumo limitado: não polui o contexto do principal.
				st.run.Agentes[idx].Resumo = studioTruncate(strings.TrimSpace(resumo), 4000)
			}
			st.mu.Unlock()
			v17EspelharNoShow(st)
		}(i)
	}
	wg.Wait()
	snap := st.snapshot()
	var b strings.Builder
	ok := 0
	for _, a := range snap.Agentes {
		if a.Status == "pronto" {
			ok++
		}
	}
	b.WriteString(fmt.Sprintf("Delegação terminou: %d de %d subagentes entregaram.\n", ok, len(snap.Agentes)))
	for _, a := range snap.Agentes {
		b.WriteString(fmt.Sprintf("\n## %s (%s, %s) — %s\n", a.Nome, a.Papel, a.Model, a.Status))
		if a.Erro != "" {
			b.WriteString("Erro: " + a.Erro + "\n")
		}
		if a.Resumo != "" {
			b.WriteString(a.Resumo + "\n")
		}
	}
	if len(snap.Arquivos) > 0 {
		b.WriteString("\nArquivos alterados: " + strings.Join(snap.Arquivos, ", ") +
			" (checkpoint guardado, /undo desfaz).")
	}
	st.mu.Lock()
	st.done = true
	if st.cancelled[""] {
		st.run.Status = "cancelado"
	} else {
		st.run.Status = "pronto"
	}
	st.run.Sintese = b.String()
	sintese := st.run.Sintese
	st.mu.Unlock()
	v17EspelharNoShow(st)
	return sintese
}

func registerV17SubagentesRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/subagentes", func(w http.ResponseWriter, r *http.Request) {
		papeis := []map[string]any{}
		for _, rd := range teamRoles {
			papeis = append(papeis, map[string]any{"papel": rd.Role, "nome": rd.Name,
				"soLeitura": rd.Tools != nil && rd.Role != "designer" && rd.Role != "documentador"})
		}
		v17SubMu.Lock()
		ids := append([]string(nil), v17SubOrdem...)
		v17SubMu.Unlock()
		runs := []v17SubRun{}
		for i := len(ids) - 1; i >= 0 && len(runs) < 10; i-- {
			v17SubMu.Lock()
			st := v17SubRuns[ids[i]]
			v17SubMu.Unlock()
			if st != nil {
				runs = append(runs, st.snapshot())
			}
		}
		writeJSON(w, map[string]any{"ok": true, "papeis": papeis,
			"personalizados": v17CustomLoad().Agentes, "delegacoes": runs,
			"limiteParalelo": s.cfg.agentParallel(),
			"aviso":          "Subagentes rodam em paralelo com contexto próprio; só o resumo volta. Escrita/comando sempre pedem aprovação (nunca pulada, nem com Sempre permitir). Modelos free têm limite — delegação grande pode esperar na fila."})
	})

	mux.HandleFunc("POST /api/v17/subagentes/limite", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Limite int `json:"limite"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Limite < 1 {
			in.Limite = 1
		}
		if in.Limite > 5 {
			in.Limite = 5
		}
		s.cfg.AgentParallel = in.Limite
		_ = s.cfg.save()
		writeJSON(w, map[string]any{"ok": true, "limiteParalelo": s.cfg.agentParallel()})
	})

	mux.HandleFunc("POST /api/v17/subagentes/personalizado", func(w http.ResponseWriter, r *http.Request) {
		var in v17CustomAgente
		if !studioDecode(w, r, &in) {
			return
		}
		in.Nome = strings.TrimSpace(in.Nome)
		in.Instrucao = strings.TrimSpace(in.Instrucao)
		if in.Nome == "" || in.Instrucao == "" {
			studioWriteError(w, 400, "Dê um nome e uma instrução pro subagente personalizado.")
			return
		}
		if in.PapelBase != "" && roleByID(in.PapelBase) == nil {
			studioWriteError(w, 400, "Papel base inválido: "+in.PapelBase)
			return
		}
		st := v17CustomLoad()
		if in.ID == "" {
			in.ID = studioNewID("sub")
			in.CriadoEm = time.Now().Unix()
			st.Agentes = append(st.Agentes, in)
		} else {
			found := false
			for i := range st.Agentes {
				if st.Agentes[i].ID == in.ID {
					in.CriadoEm = st.Agentes[i].CriadoEm
					st.Agentes[i] = in
					found = true
				}
			}
			if !found {
				studioWriteError(w, 404, "Subagente personalizado não encontrado.")
				return
			}
		}
		v17CustomSave(st)
		writeJSON(w, map[string]any{"ok": true, "agente": in, "personalizados": st.Agentes})
	})

	mux.HandleFunc("POST /api/v17/subagentes/personalizado/apagar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		st := v17CustomLoad()
		out := []v17CustomAgente{}
		for _, a := range st.Agentes {
			if a.ID != in.ID {
				out = append(out, a)
			}
		}
		st.Agentes = out
		v17CustomSave(st)
		writeJSON(w, map[string]any{"ok": true, "personalizados": out})
	})

	mux.HandleFunc("POST /api/v17/subagentes/delegar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Tarefa  string           `json:"tarefa"`
			Agentes []v17DelegarSpec `json:"agentes"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if s.cfg.Mode == "plan" {
			studioWriteError(w, 400, "Modo Plan ativo: subagentes não executam nada. Troque pra Build ou peça o plano.")
			return
		}
		st, err := v17MontarDelegacao(s.cfg, in.Tarefa, in.Agentes)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		v17SubMu.Lock()
		v17SubRuns[st.run.ID] = st
		v17SubOrdem = append(v17SubOrdem, st.run.ID)
		if len(v17SubOrdem) > 20 {
			delete(v17SubRuns, v17SubOrdem[0])
			v17SubOrdem = v17SubOrdem[1:]
		}
		v17SubMu.Unlock()
		emit := func(ev AgentEvent) { s.broadcast(ev) }
		go v17ExecutarDelegacao(s.cfg.clone(), st, s.approver(emit), emit)
		writeJSON(w, map[string]any{"ok": true, "delegacao": st.snapshot()})
	})

	mux.HandleFunc("POST /api/v17/subagentes/cancelar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string `json:"id"`
			AgenteID string `json:"agenteId"` // vazio = delegação inteira
		}
		if !studioDecode(w, r, &in) {
			return
		}
		v17SubMu.Lock()
		st := v17SubRuns[in.ID]
		v17SubMu.Unlock()
		if st == nil {
			studioWriteError(w, 404, "Delegação não encontrada.")
			return
		}
		st.mu.Lock()
		st.cancelled[in.AgenteID] = true
		st.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "delegacao": st.snapshot(),
			"aviso": "Cancelamento pedido: quem está esperando modelo/comando para na próxima checagem; o que já foi alterado fica com checkpoint (/undo)."})
	})
}
