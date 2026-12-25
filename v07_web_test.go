package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Adendo v0.7: agente pesquisa na internet e cita fontes.
func TestV07WebResearchCitesSources(t *testing.T) {
	// Mock de busca (formato Bing) via FREECODE_SEARCH_URL
	search := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<html><body><li class="b_algo"><h2><a href="https://exemplo.com/versao-nova">Versão nova lançada</a></h2><p>A versão 9.9 saiu hoje com novidades.</p></li></body></html>`)
	}))
	defer search.Close()
	t.Setenv("FREECODE_SEARCH_URL", search.URL+"/?q=%s")
	t.Setenv("FREECODE_HOME", t.TempDir())

	// Mock do provedor: 1ª resposta pede web_search; 2ª cita a fonte
	// que veio no resultado da ferramenta (como um modelo de verdade).
	calls := 0
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"web_search","arguments":"{\"query\":\"versão mais nova\"}"}}]}}]}`)
			return
		}
		toolText := ""
		for _, m := range body.Messages {
			if m.Role == "tool" {
				toolText += m.Content
			}
		}
		if !strings.Contains(toolText, "https://exemplo.com/versao-nova") {
			t.Errorf("resultado da busca sem fonte: %s", toolText)
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Segundo a fonte que pesquisei, a versão 9.9 saiu hoje. Fonte: https://exemplo.com/versao-nova"}}]}`)
	}))
	defer provider.Close()

	cfg := defaultConfig()
	cfg.Provider = "pollinations"
	cfg.Providers["pollinations"] = ProviderCfg{BaseURL: provider.URL + "/v1", Model: "mock"}
	cfg.ProjectDir = t.TempDir()
	_ = os.MkdirAll(cfg.ProjectDir, 0o755)

	var events []AgentEvent
	answer, _, err := runAgent(cfg, nil, "qual é a versão mais nova?", agentOptions{},
		func(req ApprovalRequest) bool { return true },
		func(ev AgentEvent) { events = append(events, ev) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer, "https://exemplo.com/versao-nova") {
		t.Fatalf("resposta sem citação de fonte: %s", answer)
	}
	sawNote := false
	for _, ev := range events {
		if ev.Type == "info" && strings.Contains(ev.Text, "Pesquisei na internet") && strings.Contains(ev.Text, "exemplo.com/versao-nova") {
			sawNote = true
		}
	}
	if !sawNote {
		t.Fatalf("UI não foi avisada da pesquisa/fontes: %+v", events)
	}
	// Prompt do sistema manda pesquisar e não inventar
	sp := systemPrompt(cfg, effortByID("medium"), "")
	for _, want := range []string{"PESQUISA NA INTERNET", "AUTOMATICAMENTE", "cite as fontes", "não conseguiu confirmar"} {
		if !strings.Contains(sp, want) {
			t.Fatalf("system prompt sem %q", want)
		}
	}
}
