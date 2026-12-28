package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// v1.4 Show de Agentes: palco 2D, equipe/debate/corrida com mock,
// elenco free+chave, aplicar só com aprovação.

func showTestCfg(t *testing.T) *Config {
	t.Helper()
	cfg := defaultConfig()
	cfg.ProjectDir = t.TempDir()
	return cfg
}

func mockShowCall(t *testing.T, fn func(cand providerCand, msgs []Message) (string, error)) {
	t.Helper()
	old := showCall
	showCall = func(cfg *Config, cand providerCand, msgs []Message, onToken func(string)) (string, error) {
		out, err := fn(cand, msgs)
		if err == nil && onToken != nil {
			onToken(out)
		}
		return out, err
	}
	t.Cleanup(func() { showCall = old })
}

func waitShow(t *testing.T, m *showMission) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		st := m.Status
		m.mu.Unlock()
		if st != "rodando" {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("missão do Show não terminou")
}

func startShow(t *testing.T, cfg *Config, mode string, n int) *showMission {
	t.Helper()
	picked := showPickAgents(cfg, n, nil)
	if len(picked) < 2 {
		t.Fatalf("elenco pequeno demais: %d", len(picked))
	}
	m := &showMission{ID: "show-test-" + mode, Mode: mode, Mission: "cria um jogo de obby",
		Status: "rodando", Winner: -1, Parallel: 3, CreatedAt: "teste"}
	for _, a := range picked {
		m.Agents = append(m.Agents, &showAgentState{Info: a, Status: "pronto", Bubble: "pronto pra missão!"})
	}
	runShowMission(cfg, m)
	return m
}

func TestV14VersionAndRoster(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão deveria ser v1.7.2-beta, veio %s", Version)
	}
	cfg := showTestCfg(t)
	roster := showRoster(cfg)
	free := 0
	for _, a := range roster {
		if a.Kind == "free" {
			free++
		}
		if a.Name == "" || a.ProviderName == "" || a.Model == "" {
			t.Fatalf("agente sem identidade: %+v", a)
		}
	}
	if free != 25 {
		t.Fatalf("sem chave deveriam ser 25 agentes free, veio %d (total %d)", free, len(roster))
	}
	// Com chave conectada (Cloudflare incluso), entram mais agentes.
	cfg.Providers["groq"] = ProviderCfg{BaseURL: presetByID("groq").BaseURL, APIKey: "chave-teste", Model: presetByID("groq").Model, Connected: true}
	cfg.CloudflareAccountID = "conta123"
	cfg.Providers["cloudflare"] = ProviderCfg{APIKey: "token-teste", Model: "@cf/qwen/qwen2.5-coder-32b-instruct", Connected: true}
	roster2 := showRoster(cfg)
	var groq, cf bool
	for _, a := range roster2 {
		if a.Provider == "groq" && a.Kind == "chave" {
			groq = true
		}
		if a.Provider == "cloudflare" && a.Kind == "cloudflare" {
			cf = true
		}
	}
	if !groq || !cf || len(roster2) <= len(roster) {
		t.Fatalf("chaves conectadas deveriam entrar no palco: groq=%v cf=%v %d->%d", groq, cf, len(roster), len(roster2))
	}
	// Escolha diversa: primeiros agentes de provedores diferentes.
	picked := showPickAgents(cfg, 4, nil)
	provs := map[string]bool{}
	for _, a := range picked {
		provs[a.Provider] = true
	}
	if len(picked) != 4 || len(provs) < 3 {
		t.Fatalf("escolha deveria ser diversa: %d agentes, %d provedores", len(picked), len(provs))
	}
}

func TestV14TeamMode(t *testing.T) {
	cfg := showTestCfg(t)
	mockShowCall(t, func(cand providerCand, msgs []Message) (string, error) {
		sys := msgs[0].Content
		switch {
		case strings.Contains(sys, "planejador"):
			return "TAREFA: mapa do obby\nTAREFA: script de checkpoint\nTAREFA: visual e cores", nil
		case strings.Contains(sys, "Revisor"):
			return "===ARQUIVO: obby.lua===\nprint('obby pronto')\n===FIM===", nil
		default:
			return "parte pronta de " + cand.PC.Model, nil
		}
	})
	m := startShow(t, cfg, "equipe", 4)
	if m.Status != "pronto" || m.Progress != 100 {
		t.Fatalf("equipe deveria terminar pronta: %s %d%% fase=%s", m.Status, m.Progress, m.Phase)
	}
	if len(m.FinalFiles) != 1 || m.FinalFiles[0] != "obby.lua" {
		t.Fatalf("arquivo final errado: %v", m.FinalFiles)
	}
	if len(m.credits) < 2 {
		t.Fatalf("créditos por parte faltando: %v", m.credits)
	}
	// Setas 2D: planejador passou tarefa pros trabalhadores.
	arrows := 0
	for _, e := range m.Timeline {
		if e.From != "" && e.To != "" {
			arrows++
		}
	}
	if arrows < 2 {
		t.Fatalf("linha do tempo sem ligações agente->agente: %+v", m.Timeline)
	}
	for _, a := range m.Agents {
		if a.Bubble == "" {
			t.Fatal("agente sem balão 2D")
		}
	}
	if !strings.Contains(m.report(), "Show de Agentes") || !strings.Contains(m.report(), "Créditos") {
		t.Fatal("relatório da missão incompleto")
	}
}

func TestV14DebateMode(t *testing.T) {
	cfg := showTestCfg(t)
	mockShowCall(t, func(cand providerCand, msgs []Message) (string, error) {
		sys := msgs[0].Content
		switch {
		case strings.Contains(sys, "jurado"):
			return `{"voto":2,"motivo":"mais completa"}`, nil
		case strings.Contains(sys, "crítica"):
			return "proposta melhorada de " + cand.PC.Model, nil
		default:
			return "proposta inicial de " + cand.PC.Model, nil
		}
	})
	m := startShow(t, cfg, "debate", 3)
	if m.Status != "pronto" || m.Winner != 1 {
		t.Fatalf("debate: vencedor deveria ser o índice 1, veio status=%s winner=%d", m.Status, m.Winner)
	}
	if m.Agents[1].Votes != 3 {
		t.Fatalf("votos errados: %d", m.Agents[1].Votes)
	}
	if !strings.Contains(m.Final, "melhorada") {
		t.Fatalf("final deveria ser a proposta melhorada: %s", m.Final)
	}
}

func TestV14RaceModeAndWinnerSwap(t *testing.T) {
	cfg := showTestCfg(t)
	mockShowCall(t, func(cand providerCand, msgs []Message) (string, error) {
		return "===ARQUIVO: solucao-" + strings.ReplaceAll(cand.PC.Model, "/", "-") + ".md===\n" +
			strings.Repeat("solução completa e funcional. ", 30) + "\n===FIM===", nil
	})
	m := startShow(t, cfg, "corrida", 3)
	if m.Status != "pronto" || m.Winner < 0 {
		t.Fatalf("corrida deveria terminar com sugestão: %s winner=%d", m.Status, m.Winner)
	}
	for _, a := range m.Agents {
		if a.Score <= 0 || a.Status != "terminou" {
			t.Fatalf("corredor sem nota/status: %+v", a)
		}
	}
}

func TestV14ApplyNeedsApproval(t *testing.T) {
	cfg := showTestCfg(t)
	s := &server{cfg: cfg}
	mux := http.NewServeMux()
	registerV14Routes(mux, s)
	m := &showMission{ID: "show-apply", Mode: "equipe", Mission: "teste", Status: "pronto", Winner: -1}
	m.finishWith("===ARQUIVO: novo.txt===\nconteúdo do show\n===FIM===")
	showMu.Lock()
	showMissions[m.ID] = m
	showLatestID = m.ID
	showMu.Unlock()
	t.Cleanup(func() { showMu.Lock(); delete(showMissions, m.ID); showMu.Unlock() })

	post := func(body string) (int, map[string]any) {
		req := httptest.NewRequest("POST", "/api/v14/show/apply", strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, out
	}
	code, out := post(`{"id":"show-apply","approved":false}`)
	if code != 400 || out["needsApproval"] != true {
		t.Fatalf("sem aprovação deveria pedir aprovação: %d %+v", code, out)
	}
	if _, err := os.Stat(filepath.Join(cfg.ProjectDir, "novo.txt")); !os.IsNotExist(err) {
		t.Fatal("arquivo gravado sem aprovação!")
	}
	code, out = post(`{"id":"show-apply","approved":true}`)
	if code != 200 || out["ok"] != true {
		t.Fatalf("com aprovação deveria aplicar: %d %+v", code, out)
	}
	data, err := os.ReadFile(filepath.Join(cfg.ProjectDir, "novo.txt"))
	if err != nil || !strings.Contains(string(data), "conteúdo do show") {
		t.Fatalf("arquivo aplicado errado: %v %s", err, data)
	}
}

func TestV14CancelAndParse(t *testing.T) {
	if got := parseShowTasks("lixo\nTAREFA: um\nTAREFA: dois", 3, "missão x"); len(got) != 3 || got[0] != "um" {
		t.Fatalf("parse de tarefas errado: %v", got)
	}
	if parseShowVote(`{"voto":2}`, 3) != 1 || parseShowVote("sem json", 3) != -1 {
		t.Fatal("parse de voto errado")
	}
	cfg := showTestCfg(t)
	mockShowCall(t, func(cand providerCand, msgs []Message) (string, error) {
		time.Sleep(30 * time.Millisecond)
		return "ok", nil
	})
	picked := showPickAgents(cfg, 3, nil)
	m := &showMission{ID: "show-cancel", Mode: "corrida", Mission: "x", Status: "rodando", Winner: -1, Parallel: 1}
	for _, a := range picked {
		m.Agents = append(m.Agents, &showAgentState{Info: a, Status: "pronto"})
	}
	m.mu.Lock()
	m.cancelled = true
	m.mu.Unlock()
	runShowMission(cfg, m)
	if m.Status != "cancelado" {
		t.Fatalf("missão cancelada deveria fechar cancelada: %s", m.Status)
	}
}

func TestV14WebAssets(t *testing.T) {
	js, err := os.ReadFile("web/v14.js")
	if err != nil {
		t.Fatal(err)
	}
	css, err := os.ReadFile("web/v14.css")
	if err != nil {
		t.Fatal(err)
	}
	html, _ := os.ReadFile("web/index.html")
	app, _ := os.ReadFile("web/app.js")
	for _, want := range []string{"Show de Agentes", "v14-stage", "v14-bubble", "drawArrows", "/api/v14/show/start", "Equipe", "Debate", "Corrida"} {
		if !strings.Contains(string(js), want) && !strings.Contains(string(css), want) {
			t.Fatalf("palco 2D sem %q", want)
		}
	}
	if strings.Contains(string(js), "three") || strings.Contains(string(js), "WebGL") {
		t.Fatal("Show NÃO é 3D (correção do Nick)")
	}
	if !strings.Contains(string(html), "v14.js") || !strings.Contains(string(html), "v14.css") {
		t.Fatal("index sem assets v14")
	}
	if !strings.Contains(string(app), `"/show"`) || !strings.Contains(string(app), "fcV14") {
		t.Fatal("/show não ligado no app.js")
	}
	if !strings.Contains(string(css), "prefers-reduced-motion") || !strings.Contains(string(css), "no-anim") {
		t.Fatal("palco precisa respeitar reduzir animações")
	}
	// Apoiadores: dados + avatar embutidos, noxx em destaque.
	data, err := os.ReadFile("web/apoiadores.json")
	if err != nil {
		t.Fatal(err)
	}
	var apo struct {
		Convite string `json:"conviteDiscord"`
		Lista   []struct {
			Nome          string `json:"nome"`
			Username      string `json:"username"`
			Avatar        string `json:"avatar"`
			Destaque      bool   `json:"destaque"`
			Contribuicoes []struct {
				Titulo string `json:"titulo"`
			} `json:"contribuicoes"`
		} `json:"apoiadores"`
	}
	if json.Unmarshal(data, &apo) != nil || len(apo.Lista) != 1 ||
		apo.Lista[0].Nome != "noxx" || apo.Lista[0].Username != "loiringg" ||
		!apo.Lista[0].Destaque || len(apo.Lista[0].Contribuicoes) != 3 ||
		apo.Convite != "https://discord.gg/EV8SCNb4aD" {
		t.Fatalf("dados de apoiadores errados: %s", data)
	}
	if st, err := os.Stat("web/" + apo.Lista[0].Avatar); err != nil || st.Size() < 10000 {
		t.Fatalf("avatar do noxx deveria estar embutido: %v", err)
	}
	if !strings.Contains(string(js), "fcApoiadores") || !strings.Contains(string(app), `"/apoiadores"`) {
		t.Fatal("aba Apoiadores não ligada (sidebar//apoiadores)")
	}
}
