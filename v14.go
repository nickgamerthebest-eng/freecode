package main

/* v1.4.0-beta "Show de Agentes": palco 2D onde todas as IAs conectadas
   trabalham juntas numa missão. NÃO é 3D (correção do Nick): cartões/
   personagens 2D nas mesas, balões com o que cada IA está fazendo,
   setas mostrando quem passa tarefa pra quem.
   Modos: Equipe (planeja → divide → paralelo → revisa/junta),
   Debate (propõe → critica/melhora → votação), Corrida (Best-of-N
   visual, usuário escolhe a vencedora).
   Sem chave: modelos free. Com chaves: entram automaticamente.
   Aplicar arquivos só com aprovação explícita + checkpoint. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ---------- elenco ----------

type showAgentInfo struct {
	ID           string `json:"id"` // provedor/modelo
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"providerName"`
	Model        string `json:"model"`
	Kind         string `json:"kind"` // free | chave | local | cloudflare
	Note         string `json:"note,omitempty"`
	cand         providerCand
}

// showRoster: todas as IAs disponíveis agora — 25 free sem chave +
// modelos dos provedores com chave conectada (Cloudflare incluso) +
// locais ligados. Infinity entra como agente "maestro" opcional? Não:
// Infinity é rotação, não um modelo; no Show cada agente é um modelo
// de verdade, com nome real (honestidade do Nick).
func showRoster(cfg *Config) []showAgentInfo {
	var out []showAgentInfo
	seen := map[string]bool{}
	add := func(m CatalogModel, kind string) {
		key := m.Provider + "/" + m.ID
		if seen[key] {
			return
		}
		pc := resolvedProviderCfg(cfg, m.Provider, cfg.Providers[m.Provider])
		pc.Model = m.ID
		if !providerUsable(cfg, m.Provider, pc) {
			return
		}
		seen[key] = true
		out = append(out, showAgentInfo{
			ID: key, Name: m.Name, Provider: m.Provider,
			ProviderName: m.ProviderName, Model: m.ID, Kind: kind,
			Note: m.Note, cand: providerCand{m.Provider, pc},
		})
	}
	// Com chave conectada primeiro (mais fôlego), Cloudflare incluso.
	for _, m := range Catalog {
		if m.Ready || m.Provider == infinityProviderID {
			continue
		}
		// Fontes prontas sem chave (Pollinations/Kilo/OVH) entram na
		// passada free abaixo, não como "com chave".
		if m.Provider == "pollinations" || m.Provider == "kilo" || m.Provider == "ovh" {
			continue
		}
		if !providerConnected(cfg, m.Provider) {
			continue
		}
		kind := "chave"
		if m.Provider == "cloudflare" {
			kind = "cloudflare"
		} else if m.Local {
			kind = "local"
		}
		add(m, kind)
	}
	// Provedor conectado sem modelo no catálogo (custom/local): entra
	// com o modelo configurado pelo usuário.
	for id, pc0 := range cfg.Providers {
		if id == infinityProviderID || id == "pollinations" || id == "kilo" || id == "ovh" || !providerConnected(cfg, id) {
			continue
		}
		pc := resolvedProviderCfg(cfg, id, pc0)
		key := id + "/" + pc.Model
		if pc.Model == "" || seen[key] || !providerUsable(cfg, id, pc) {
			continue
		}
		kind := "chave"
		if id == "cloudflare" {
			kind = "cloudflare"
		} else if id == "ollama" || id == "freellmapi" || id == "custom" {
			kind = "local"
		}
		seen[key] = true
		out = append(out, showAgentInfo{
			ID: key, Name: pc.Model, Provider: id,
			ProviderName: presetByID(id).Name, Model: pc.Model,
			Kind: kind, cand: providerCand{id, pc},
		})
	}
	// Free sem chave.
	for _, m := range Catalog {
		if m.Ready {
			add(m, "free")
		}
	}
	return out
}

// showPickAgents escolhe N agentes diversos: conectados primeiro,
// depois free alternando provedor pra não estourar o limite de uma
// fonte só (fila inteligente começa na escolha).
func showPickAgents(cfg *Config, n int, wanted []string) []showAgentInfo {
	roster := showRoster(cfg)
	if len(wanted) > 0 {
		byID := map[string]showAgentInfo{}
		for _, a := range roster {
			byID[a.ID] = a
		}
		var out []showAgentInfo
		for _, id := range wanted {
			if a, ok := byID[id]; ok {
				out = append(out, a)
			}
		}
		if len(out) > 0 {
			if len(out) > n {
				out = out[:n]
			}
			return out
		}
	}
	if n > len(roster) {
		n = len(roster)
	}
	var out []showAgentInfo
	usedProv := map[string]int{}
	// 1ª passada: um por provedor; 2ª: completa.
	for pass := 0; pass < 2 && len(out) < n; pass++ {
		for _, a := range roster {
			if len(out) >= n {
				break
			}
			if pass == 0 && usedProv[a.Provider] > 0 {
				continue
			}
			already := false
			for _, o := range out {
				if o.ID == a.ID {
					already = true
				}
			}
			if already {
				continue
			}
			usedProv[a.Provider]++
			out = append(out, a)
		}
	}
	return out
}

// ---------- missão ----------

type showAgentState struct {
	Info    showAgentInfo `json:"info"`
	Role    string        `json:"role"`
	Task    string        `json:"task"`
	Status  string        `json:"status"` // pronto|pensando|trabalhando|pausado|terminou|erro|cancelado
	Bubble  string        `json:"bubble"` // balão 2D: o que está fazendo agora
	Output  string        `json:"output"`
	Error   string        `json:"error,omitempty"`
	Score   int           `json:"score,omitempty"`
	Votes   int           `json:"votes,omitempty"`
	Credit  string        `json:"credit,omitempty"`
	Files   []string      `json:"files,omitempty"`
	raw     string
	paused  bool
	started time.Time
	ended   time.Time
}

type showEvent struct {
	At   string `json:"at"`
	Text string `json:"text"`
	From string `json:"from,omitempty"` // id do agente (seta 2D)
	To   string `json:"to,omitempty"`
}

type showMission struct {
	ID         string            `json:"id"`
	Mode       string            `json:"mode"` // equipe|debate|corrida
	Mission    string            `json:"mission"`
	Status     string            `json:"status"` // rodando|pronto|erro|cancelado
	Phase      string            `json:"phase"`
	Progress   int               `json:"progress"`
	Agents     []*showAgentState `json:"agents"`
	Timeline   []showEvent       `json:"timeline"`
	Final      string            `json:"final,omitempty"`
	FinalFiles []string          `json:"finalFiles,omitempty"`
	Winner     int               `json:"winner"` // índice ou -1
	Applied    bool              `json:"applied,omitempty"`
	CreatedAt  string            `json:"createdAt"`
	Parallel   int               `json:"parallel"`

	mu        sync.Mutex
	cancelled bool
	finalRaw  string
	credits   []string
}

var (
	showMu       sync.Mutex
	showMissions = map[string]*showMission{}
	showLatestID string
	// showCall injetável nos testes (mock sem rede).
	showCall = func(cfg *Config, cand providerCand, msgs []Message, onToken func(string)) (string, error) {
		msg, usage, err := callProvider(cand.PC, msgs, nil, effortByID(cfg.Effort), onToken)
		if err == nil && usage != nil {
			recordInfinitySuccess(cand.ID, usage.PromptTokens+usage.CompletionTokens)
		}
		if err != nil {
			recordInfinityFailure(cand.ID, err)
		}
		return msg.Content, err
	}
)

func (m *showMission) event(text, from, to string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Timeline = append(m.Timeline, showEvent{
		At: time.Now().Format("15:04:05"), Text: text, From: from, To: to,
	})
	if len(m.Timeline) > 200 {
		m.Timeline = m.Timeline[len(m.Timeline)-200:]
	}
}

func (m *showMission) setPhase(phase string, progress int) {
	m.mu.Lock()
	m.Phase = phase
	if progress >= 0 {
		m.Progress = progress
	}
	m.mu.Unlock()
}

func (m *showMission) isCancelled() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cancelled
}

// callAgent roda uma chamada com streaming pro cartão 2D, respeitando
// pausa (antes de começar) e cancelamento (resultado descartado).
func (m *showMission) callAgent(cfg *Config, a *showAgentState, sem chan struct{}, bubble string, msgs []Message) (string, error) {
	// Fila inteligente: semáforo de simultâneos.
	if sem != nil {
		sem <- struct{}{}
		defer func() { <-sem }()
	}
	for {
		m.mu.Lock()
		paused, cancelled := a.paused, m.cancelled
		m.mu.Unlock()
		if cancelled {
			m.setAgent(a, "cancelado", "cancelado")
			return "", fmt.Errorf("missão cancelada")
		}
		if !paused {
			break
		}
		m.setAgent(a, "pausado", "pausado — esperando você retomar")
		time.Sleep(250 * time.Millisecond)
	}
	m.mu.Lock()
	a.Status = "pensando"
	a.Bubble = bubble
	a.Output = ""
	a.started = time.Now()
	m.mu.Unlock()
	m.event(a.Info.Name+" começou: "+bubble, "", a.Info.ID)

	var buf strings.Builder
	onToken := func(tok string) {
		m.mu.Lock()
		if buf.Len() < 24000 {
			buf.WriteString(tok)
			a.Output = buf.String()
		}
		if a.Status == "pensando" {
			a.Status = "trabalhando"
		}
		m.mu.Unlock()
	}
	out, err := showCall(cfg, a.Info.cand, msgs, onToken)
	m.mu.Lock()
	a.ended = time.Now()
	if m.cancelled {
		a.Status = "cancelado"
		a.Bubble = "cancelado"
		m.mu.Unlock()
		return "", fmt.Errorf("missão cancelada")
	}
	if err != nil {
		a.Status = "erro"
		a.Bubble = "deu erro: " + shortErr(err)
		a.Error = truncate(err.Error(), 240)
		m.mu.Unlock()
		m.event(a.Info.Name+" deu erro ("+shortErr(err)+") — os outros continuam", a.Info.ID, "")
		return "", err
	}
	a.raw = out
	a.Output = truncate(out, 24000)
	a.Status = "terminou"
	a.Bubble = "terminei!"
	m.mu.Unlock()
	m.event(a.Info.Name+" terminou", a.Info.ID, "")
	return out, nil
}

func (m *showMission) setAgent(a *showAgentState, status, bubble string) {
	m.mu.Lock()
	a.Status = status
	a.Bubble = bubble
	m.mu.Unlock()
}

const showFileFormat = "Responda com o resultado completo. Se a missão pede arquivos/código, entregue em blocos neste formato exato:\n" +
	"===ARQUIVO: caminho/relativo.ext===\n<conteúdo completo>\n===FIM===\n" +
	"Se for só texto, responda o texto direto (sem bloco). Seja completo e funcional, sem placeholder/TODO."

func showSys(role string) string {
	return "Você é um agente do Show de Agentes do FreeCode, trabalhando em equipe com outras IAs. " +
		"Seu papel nesta missão: " + role + ". Responda em português brasileiro. " + showFileFormat
}

// ---------- modos ----------

func runShowMission(cfg *Config, m *showMission) {
	defer func() {
		m.mu.Lock()
		if m.Status == "rodando" {
			if m.cancelled {
				m.Status = "cancelado"
				m.Phase = "Missão cancelada"
			} else if m.Final != "" {
				m.Status = "pronto"
				m.Progress = 100
				m.Phase = "Show terminado!"
			} else {
				m.Status = "erro"
				m.Phase = "Nenhum agente conseguiu entregar (limite/erro nas fontes). Tente de novo ou conecte uma chave grátis."
			}
		}
		m.mu.Unlock()
	}()
	sem := make(chan struct{}, m.Parallel)
	switch m.Mode {
	case "debate":
		runShowDebate(cfg, m, sem)
	case "corrida":
		runShowRace(cfg, m, sem)
	default:
		runShowTeam(cfg, m, sem)
	}
}

func parallelAgents(cfg *Config, m *showMission, sem chan struct{}, bubble string,
	prompt func(a *showAgentState) []Message) []string {
	outs := make([]string, len(m.Agents))
	var wg sync.WaitGroup
	for i, a := range m.Agents {
		wg.Add(1)
		go func(i int, a *showAgentState) {
			defer wg.Done()
			out, err := m.callAgent(cfg, a, sem, bubble, prompt(a))
			if err == nil {
				outs[i] = out
			}
		}(i, a)
	}
	wg.Wait()
	return outs
}

func runShowTeam(cfg *Config, m *showMission, sem chan struct{}) {
	planner := m.Agents[0]
	planner.Role = "Planejador"
	workers := m.Agents[1:]
	if len(workers) == 0 {
		workers = m.Agents
	}
	m.setPhase("Planejando a missão", 8)
	plan, err := m.callAgent(cfg, planner, nil, "planejando e dividindo as tarefas...",
		[]Message{
			{Role: "system", Content: "Você é o planejador do Show de Agentes. Divida a missão em exatamente " +
				strconv.Itoa(len(workers)) + " tarefas claras e independentes, uma por linha, no formato \"TAREFA: ...\". Só as linhas, sem explicação."},
			{Role: "user", Content: "Missão: " + m.Mission},
		})
	tasks := parseShowTasks(plan, len(workers), m.Mission)
	if err != nil {
		m.event("Planejador falhou — dividindo a missão do jeito simples", "", "")
	}
	roles := []string{"Construtor", "Designer", "Pesquisador", "Testador", "Construtor", "Revisor", "Designer"}
	for i, w := range workers {
		w.Role = roles[i%len(roles)]
		w.Task = tasks[i]
		w.Bubble = "recebi minha parte!"
		m.event(planner.Info.Name+" passou uma tarefa pra "+w.Info.Name, planner.Info.ID, w.Info.ID)
	}
	m.setPhase("Equipe trabalhando em paralelo", 30)
	outs := make([]string, len(workers))
	var wg sync.WaitGroup
	done := 0
	for i, w := range workers {
		wg.Add(1)
		go func(i int, w *showAgentState) {
			defer wg.Done()
			out, err := m.callAgent(cfg, w, sem, "fazendo minha parte: "+truncate(w.Task, 60),
				[]Message{
					{Role: "system", Content: showSys(w.Role)},
					{Role: "user", Content: "Missão geral: " + m.Mission + "\n\nSua parte: " + w.Task +
						"\nEntregue só a sua parte, completa."},
				})
			if err == nil {
				outs[i] = out
				w.Credit = w.Role + ": " + truncate(w.Task, 90)
			}
			m.mu.Lock()
			done++
			m.Progress = 30 + done*45/max(1, len(workers))
			m.mu.Unlock()
		}(i, w)
	}
	wg.Wait()
	if m.isCancelled() {
		return
	}
	var parts []string
	for i, w := range workers {
		if outs[i] != "" {
			parts = append(parts, "--- Parte de "+w.Info.Name+" ("+w.Role+"): "+w.Task+" ---\n"+truncate(outs[i], 6000))
			m.credits = append(m.credits, w.Info.Name+" ("+w.ProviderName()+") — "+w.Credit)
		}
	}
	if len(parts) == 0 {
		return
	}
	// Revisor/juntador: o planejador volta pra fechar (ou um worker que entregou).
	joiner := planner
	m.setPhase("Revisando e juntando tudo", 82)
	joiner.Role = "Revisor"
	m.event("Partes prontas — "+joiner.Info.Name+" vai revisar e juntar", "", joiner.Info.ID)
	final, err := m.callAgent(cfg, joiner, nil, "revisando e juntando as partes...",
		[]Message{
			{Role: "system", Content: showSys("Revisor que junta o trabalho da equipe num resultado final único e coerente, corrigindo conflitos entre as partes")},
			{Role: "user", Content: "Missão: " + m.Mission + "\n\nPartes da equipe:\n\n" + strings.Join(parts, "\n\n") +
				"\n\nEntregue o resultado FINAL juntado e revisado."},
		})
	if err != nil || strings.TrimSpace(final) == "" {
		// Sem juntador: entrega as partes coladas, com crédito (honesto).
		final = strings.Join(parts, "\n\n")
		m.event("Revisor falhou — resultado final são as partes da equipe coladas", "", "")
	}
	m.finishWith(final)
}

func (a *showAgentState) ProviderName() string { return a.Info.ProviderName }

func parseShowTasks(plan string, n int, mission string) []string {
	var tasks []string
	for _, line := range strings.Split(plan, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(line), "TAREFA:") {
			t := strings.TrimSpace(line[len("TAREFA:"):])
			if t != "" {
				tasks = append(tasks, t)
			}
		}
	}
	fallback := []string{
		"Estrutura principal e lógica central da missão",
		"Visual/apresentação e experiência de quem usa",
		"Conteúdo, textos e detalhes que faltam",
		"Conferir, testar mentalmente e corrigir problemas",
		"Parte complementar e acabamento",
		"Documentação curta de como usar",
		"Melhorias e polimento final",
	}
	for len(tasks) < n {
		tasks = append(tasks, fallback[len(tasks)%len(fallback)]+" — missão: "+mission)
	}
	return tasks[:n]
}

func runShowDebate(cfg *Config, m *showMission, sem chan struct{}) {
	for _, a := range m.Agents {
		a.Role = "Debatedor"
		a.Task = "Propor a melhor solução"
	}
	m.setPhase("Rodada 1: cada IA propõe sua solução", 12)
	proposals := parallelAgents(cfg, m, sem, "pensando na minha proposta...",
		func(a *showAgentState) []Message {
			return []Message{
				{Role: "system", Content: showSys("Debatedor propondo sua melhor solução")},
				{Role: "user", Content: "Missão: " + m.Mission + "\nProponha sua melhor solução completa."},
			}
		})
	m.setPhase("Rodada 2: criticando e melhorando", 48)
	var digest strings.Builder
	for i, a := range m.Agents {
		if proposals[i] != "" {
			digest.WriteString(fmt.Sprintf("\n--- Proposta %d de %s ---\n%s\n", i+1, a.Info.Name, truncate(proposals[i], 2200)))
		}
	}
	if digest.Len() == 0 {
		return
	}
	improved := make([]string, len(m.Agents))
	var wg sync.WaitGroup
	for i, a := range m.Agents {
		if proposals[i] == "" {
			continue
		}
		wg.Add(1)
		go func(i int, a *showAgentState) {
			defer wg.Done()
			out, err := m.callAgent(cfg, a, sem, "criticando as outras e melhorando a minha...",
				[]Message{
					{Role: "system", Content: showSys("Debatedor na rodada de crítica: aponte fraquezas das outras propostas e entregue SUA proposta melhorada e final")},
					{Role: "user", Content: "Missão: " + m.Mission + "\n\nPropostas da rodada 1:" + digest.String() +
						"\n\nVocê é o autor da proposta " + strconv.Itoa(i+1) +
						". Critique brevemente as outras e entregue sua versão FINAL melhorada (só ela vale pra votação)."},
				})
			if err == nil {
				improved[i] = out
			} else {
				improved[i] = proposals[i]
			}
		}(i, a)
	}
	wg.Wait()
	if m.isCancelled() {
		return
	}
	// Votação: cada agente vota na melhor (não na própria, se der).
	m.setPhase("Votação da melhor solução", 80)
	var ballot strings.Builder
	for i, a := range m.Agents {
		if improved[i] != "" {
			ballot.WriteString(fmt.Sprintf("\n--- Finalista %d de %s ---\n%s\n", i+1, a.Info.Name, truncate(improved[i], 1800)))
		}
	}
	var voteMu sync.Mutex
	var wg2 sync.WaitGroup
	for i, a := range m.Agents {
		wg2.Add(1)
		go func(i int, a *showAgentState) {
			defer wg2.Done()
			out, err := m.callAgent(cfg, a, sem, "votando na melhor solução...",
				[]Message{
					{Role: "system", Content: "Você é jurado do Show de Agentes. Responda SOMENTE com JSON: {\"voto\":N,\"motivo\":\"frase curta\"} onde N é o número da melhor proposta finalista."},
					{Role: "user", Content: "Missão: " + m.Mission + "\n\nFinalistas:" + ballot.String() +
						"\n\nVote na melhor (correção, completude, qualidade)."},
				})
			if err != nil {
				return
			}
			v := parseShowVote(out, len(m.Agents))
			if v >= 0 {
				voteMu.Lock()
				m.Agents[v].Votes++
				voteMu.Unlock()
				m.event(a.Info.Name+" votou em "+m.Agents[v].Info.Name, a.Info.ID, m.Agents[v].Info.ID)
			}
		}(i, a)
	}
	wg2.Wait()
	winner := -1
	for i, a := range m.Agents {
		if improved[i] == "" {
			continue
		}
		if winner < 0 || a.Votes > m.Agents[winner].Votes {
			winner = i
		}
	}
	if winner < 0 {
		return
	}
	m.mu.Lock()
	m.Winner = winner
	m.mu.Unlock()
	m.credits = append(m.credits, "Vencedora do debate: "+m.Agents[winner].Info.Name+
		" ("+m.Agents[winner].Info.ProviderName+") com "+strconv.Itoa(m.Agents[winner].Votes)+" voto(s)")
	m.event("🏆 "+m.Agents[winner].Info.Name+" venceu o debate!", "", m.Agents[winner].Info.ID)
	m.finishWith(improved[winner])
}

func parseShowVote(out string, n int) int {
	start, end := strings.Index(out, "{"), strings.LastIndex(out, "}")
	if start >= 0 && end > start {
		var v struct {
			Voto int `json:"voto"`
		}
		if json.Unmarshal([]byte(out[start:end+1]), &v) == nil && v.Voto >= 1 && v.Voto <= n {
			return v.Voto - 1
		}
	}
	return -1
}

func runShowRace(cfg *Config, m *showMission, sem chan struct{}) {
	for _, a := range m.Agents {
		a.Role = "Corredor"
		a.Task = "Resolver a missão inteira"
	}
	m.setPhase("Corrida: todos resolvendo ao mesmo tempo", 20)
	outs := parallelAgents(cfg, m, sem, "correndo pra resolver primeiro...",
		func(a *showAgentState) []Message {
			return []Message{
				{Role: "system", Content: showSys("Corredor: resolva a missão inteira sozinho, o melhor que conseguir")},
				{Role: "user", Content: "Missão: " + m.Mission},
			}
		})
	best := -1
	for i, a := range m.Agents {
		if outs[i] == "" {
			continue
		}
		a.Score = showScore(outs[i])
		if best < 0 || a.Score > m.Agents[best].Score {
			best = i
		}
	}
	if best < 0 {
		return
	}
	m.mu.Lock()
	m.Winner = best // sugestão; usuário pode trocar na tela
	m.mu.Unlock()
	m.credits = append(m.credits, "Sugestão da corrida: "+m.Agents[best].Info.Name+
		" ("+m.Agents[best].Info.ProviderName+") — você escolhe a vencedora na tela")
	m.setPhase("Corrida terminada — escolha a vencedora", 92)
	m.finishWith(outs[best])
}

func showScore(text string) int {
	files := parseBestFiles(text)
	score := 40 + len(files)*10
	if len(text) > 400 {
		score += 15
	}
	if len(text) > 2000 {
		score += 10
	}
	if strings.Contains(text, "TODO") || strings.Contains(text, "placeholder") {
		score -= 15
	}
	if score > 98 {
		score = 98
	}
	if score < 5 {
		score = 5
	}
	return score
}

func (m *showMission) finishWith(final string) {
	files := parseBestFiles(final)
	var names []string
	for _, f := range files {
		names = append(names, f.Path)
	}
	m.mu.Lock()
	m.Final = truncate(final, 30000)
	m.finalRaw = final
	m.FinalFiles = names
	m.mu.Unlock()
}

// ---------- visão / relatório ----------

func (m *showMission) view() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	agents := make([]map[string]any, 0, len(m.Agents))
	for i, a := range m.Agents {
		agents = append(agents, map[string]any{
			"index": i, "id": a.Info.ID, "name": a.Info.Name,
			"provider": a.Info.Provider, "providerName": a.Info.ProviderName,
			"model": a.Info.Model, "kind": a.Info.Kind, "role": a.Role,
			"task": a.Task, "status": a.Status, "bubble": a.Bubble,
			"output": a.Output, "error": a.Error, "score": a.Score,
			"votes": a.Votes, "credit": a.Credit, "paused": a.paused,
		})
	}
	return map[string]any{
		"id": m.ID, "mode": m.Mode, "mission": m.Mission, "status": m.Status,
		"phase": m.Phase, "progress": m.Progress, "agents": agents,
		"timeline": m.Timeline, "final": m.Final, "finalFiles": m.FinalFiles,
		"winner": m.Winner, "applied": m.Applied, "createdAt": m.CreatedAt,
		"parallel": m.Parallel, "credits": m.credits,
		"honest": "Free tem limite: cada agente gasta cota da fonte dele (sem chave = limite por rede; com chave = cota do seu plano). " +
			"Quem bater no limite entra em cooldown no Infinity e os outros continuam. Nada é aplicado sem sua aprovação.",
	}
}

func (m *showMission) report() string {
	v := m.view()
	var b strings.Builder
	b.WriteString("# Show de Agentes — relatório da missão\n\n")
	b.WriteString("- Missão: " + m.Mission + "\n- Modo: " + m.Mode + "\n- Status: " + m.Status +
		"\n- Criada em: " + m.CreatedAt + "\n\n## Agentes\n\n")
	for _, a := range m.Agents {
		b.WriteString(fmt.Sprintf("- **%s** (%s · %s) — papel: %s · status: %s",
			a.Info.Name, a.Info.ProviderName, a.Info.Model, a.Role, a.Status))
		if a.Votes > 0 {
			b.WriteString(fmt.Sprintf(" · %d voto(s)", a.Votes))
		}
		if a.Score > 0 {
			b.WriteString(fmt.Sprintf(" · nota %d", a.Score))
		}
		b.WriteString("\n")
		if a.Credit != "" {
			b.WriteString("  - Crédito: " + a.Credit + "\n")
		}
	}
	b.WriteString("\n## Linha do tempo\n\n")
	for _, e := range m.Timeline {
		b.WriteString("- " + e.At + " — " + e.Text + "\n")
	}
	if len(m.credits) > 0 {
		b.WriteString("\n## Créditos\n\n")
		for _, c := range m.credits {
			b.WriteString("- " + c + "\n")
		}
	}
	b.WriteString("\n## Resultado final\n\n" + m.Final + "\n")
	_ = v
	return b.String()
}

func showRosterPayload(cfg *Config) map[string]any {
	roster := showRoster(cfg)
	agents := make([]map[string]any, 0, len(roster))
	free, keyed := 0, 0
	for _, a := range roster {
		if a.Kind == "free" {
			free++
		} else {
			keyed++
		}
		agents = append(agents, map[string]any{
			"id": a.ID, "name": a.Name, "provider": a.Provider,
			"providerName": a.ProviderName, "model": a.Model,
			"kind": a.Kind, "note": a.Note, "status": "pronto",
		})
	}
	sort.SliceStable(agents, func(i, j int) bool {
		return agents[i]["kind"] == "free" && agents[j]["kind"] != "free"
	})
	return map[string]any{
		"version": Version, "agents": agents, "total": len(agents),
		"freeCount": free, "connectedCount": keyed,
		"modes": []map[string]string{
			{"id": "equipe", "title": "Equipe", "desc": "Um planeja, divide as tarefas, cada IA faz uma parte em paralelo e um revisa e junta tudo."},
			{"id": "debate", "title": "Debate", "desc": "Cada IA propõe, critica e melhora a dos outros em rodadas, e a votação escolhe a melhor."},
			{"id": "corrida", "title": "Corrida", "desc": "Todas resolvem a mesma missão ao mesmo tempo, lado a lado, e você escolhe a vencedora."},
		},
		"honest": "Sem chave já funciona com os modelos free (limite por rede). Cada chave grátis conectada em Configurações → API Keys entra como mais agentes no palco. " +
			"Free não é infinito: missão grande com muitos agentes gasta cota de várias fontes ao mesmo tempo — o limite de simultâneos segura o ritmo.",
	}
}

// ---------- rotas ----------

func registerV14Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v14/show/roster", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, showRosterPayload(s.cfg))
	})

	mux.HandleFunc("/api/v14/show/start", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Mission  string   `json:"mission"`
			Mode     string   `json:"mode"`
			Agents   int      `json:"agents"`
			Parallel int      `json:"parallel"`
			AgentIDs []string `json:"agentIds"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Mission) == "" {
			writeJSON(w, map[string]any{"ok": false, "error": "escreva a missão pro Show de Agentes"})
			return
		}
		if in.Mode != "equipe" && in.Mode != "debate" && in.Mode != "corrida" {
			in.Mode = "equipe"
		}
		if in.Agents < 2 {
			in.Agents = 4
		}
		if in.Agents > 8 {
			in.Agents = 8
		}
		if in.Parallel < 1 {
			in.Parallel = 3
		}
		if in.Parallel > 6 {
			in.Parallel = 6
		}
		picked := showPickAgents(s.cfg, in.Agents, in.AgentIDs)
		if len(picked) == 0 {
			writeJSON(w, map[string]any{"ok": false,
				"error": "nenhuma IA disponível agora — conecte uma chave grátis em Configurações → API Keys ou tente de novo (modelos free têm limite por rede)"})
			return
		}
		m := &showMission{
			ID:   "show-" + strconv.FormatInt(time.Now().UnixNano(), 36),
			Mode: in.Mode, Mission: strings.TrimSpace(in.Mission),
			Status: "rodando", Phase: "Entrando no palco", Winner: -1,
			CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
			Parallel:  in.Parallel,
		}
		for _, a := range picked {
			m.Agents = append(m.Agents, &showAgentState{
				Info: a, Status: "pronto", Bubble: "pronto pra missão!",
			})
		}
		showMu.Lock()
		showMissions[m.ID] = m
		showLatestID = m.ID
		// Não acumular missões velhas na memória.
		if len(showMissions) > 12 {
			for id := range showMissions {
				if id != m.ID {
					delete(showMissions, id)
					break
				}
			}
		}
		showMu.Unlock()
		m.event("Show começou: "+strconv.Itoa(len(picked))+" agentes no palco ("+in.Mode+")", "", "")
		go runShowMission(s.cfg.clone(), m)
		writeJSON(w, map[string]any{"ok": true, "mission": m.view()})
	})

	getMission := func(id string) *showMission {
		showMu.Lock()
		defer showMu.Unlock()
		if id == "" {
			id = showLatestID
		}
		return showMissions[id]
	}

	mux.HandleFunc("/api/v14/show/state", func(w http.ResponseWriter, r *http.Request) {
		m := getMission(r.URL.Query().Get("id"))
		if m == nil {
			writeJSON(w, map[string]any{"ok": true, "mission": nil, "roster": showRosterPayload(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "mission": m.view()})
	})

	mux.HandleFunc("/api/v14/show/cancel", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		m := getMission(in.ID)
		if m == nil {
			writeJSON(w, map[string]any{"ok": false, "error": "missão não encontrada"})
			return
		}
		m.mu.Lock()
		m.cancelled = true
		m.mu.Unlock()
		m.event("Você cancelou o show", "", "")
		writeJSON(w, map[string]any{"ok": true, "mission": m.view()})
	})

	mux.HandleFunc("/api/v14/show/pause", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID     string `json:"id"`
			Agent  string `json:"agent"`
			Paused bool   `json:"paused"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		m := getMission(in.ID)
		if m == nil {
			writeJSON(w, map[string]any{"ok": false, "error": "missão não encontrada"})
			return
		}
		m.mu.Lock()
		for _, a := range m.Agents {
			if a.Info.ID == in.Agent {
				a.paused = in.Paused
				if in.Paused && a.Status == "pronto" {
					a.Status = "pausado"
					a.Bubble = "pausado — esperando você retomar"
				}
			}
		}
		m.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "mission": m.view()})
	})

	// Escolher/trocar a vencedora (corrida/debate) antes de aplicar.
	mux.HandleFunc("/api/v14/show/winner", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID    string `json:"id"`
			Index int    `json:"index"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		m := getMission(in.ID)
		if m == nil || in.Index < 0 || in.Index >= len(m.Agents) {
			writeJSON(w, map[string]any{"ok": false, "error": "agente inválido"})
			return
		}
		a := m.Agents[in.Index]
		m.mu.Lock()
		raw := a.raw
		m.mu.Unlock()
		if raw == "" {
			writeJSON(w, map[string]any{"ok": false, "error": "esse agente não entregou resultado"})
			return
		}
		m.mu.Lock()
		m.Winner = in.Index
		m.mu.Unlock()
		m.finishWith(raw)
		m.event("Você escolheu "+a.Info.Name+" como vencedora", "", a.Info.ID)
		writeJSON(w, map[string]any{"ok": true, "mission": m.view()})
	})

	// Aplicar arquivos do resultado: só com aprovação explícita,
	// mostrando os arquivos antes (needsApproval), com checkpoint.
	mux.HandleFunc("/api/v14/show/apply", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string `json:"id"`
			Approved bool   `json:"approved"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		m := getMission(in.ID)
		if m == nil {
			writeJSON(w, map[string]any{"ok": false, "error": "missão não encontrada"})
			return
		}
		m.mu.Lock()
		raw, applied := m.finalRaw, m.Applied
		m.mu.Unlock()
		files := parseBestFiles(raw)
		if len(files) == 0 {
			writeJSON(w, map[string]any{"ok": false, "error": "o resultado final não tem arquivos pra aplicar (é só texto — copie ou exporte o relatório)"})
			return
		}
		var names []string
		for _, f := range files {
			names = append(names, f.Path)
		}
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "needsApproval": true, "files": names,
				"error": "aplicar precisa da sua aprovação: confira os arquivos e aprove pra gravar no projeto (com checkpoint pra desfazer)",
			})
			return
		}
		if applied {
			writeJSON(w, map[string]any{"ok": true, "message": "Já aplicado antes.", "mission": m.view()})
			return
		}
		cs := &checkpointSession{}
		for _, f := range files {
			abs := filepath.Join(s.cfg.projectDir(), filepath.FromSlash(f.Path))
			if !strings.HasPrefix(abs, filepath.Clean(s.cfg.projectDir())+string(os.PathSeparator)) {
				writeJSON(w, map[string]any{"ok": false, "error": "caminho fora do projeto: " + f.Path})
				return
			}
			cs.record(abs)
			if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
				return
			}
			if err := os.WriteFile(abs, []byte(f.Content), 0o600); err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
				return
			}
		}
		m.mu.Lock()
		m.Applied = true
		m.mu.Unlock()
		m.event("Resultado aplicado no projeto com sua aprovação ("+strings.Join(names, ", ")+")", "", "")
		writeJSON(w, map[string]any{"ok": true,
			"message": "Aplicado: " + strings.Join(names, ", ") + " (checkpoint guardado — desfaça com /undo)",
			"mission": m.view()})
	})

	mux.HandleFunc("/api/v14/show/report", func(w http.ResponseWriter, r *http.Request) {
		m := getMission(r.URL.Query().Get("id"))
		if m == nil {
			writeJSON(w, map[string]any{"ok": false, "error": "missão não encontrada"})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "report": m.report(),
			"filename": "show-de-agentes-" + m.ID + ".md"})
	})

	// Celular pareado: acompanhar o Show do PC (só leitura).
	mux.HandleFunc("/api/remote/show/status", func(w http.ResponseWriter, r *http.Request) {
		if s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		m := getMission("")
		out := map[string]any{"ok": true, "roster": showRosterPayload(s.cfg), "mission": nil}
		if m != nil {
			out["mission"] = m.view()
		}
		writeJSON(w, out)
	})
}
