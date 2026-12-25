package main

/* Testes v0.9 Projeto v2: pastas com modelos diferentes, chat da
   equipe com ajuda/compartilhamento, trava de pasta, integração com
   diff/aprovação/undo, anti-loop, pausa/cancelar e troca de modelo.
   Tudo com provedor mock e FREECODE_HOME temporário. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func p2MockProvider(t *testing.T) *httptest.Server {
	t.Helper()
	var mu sync.Mutex
	calls := map[string]int{}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		all := ""
		for _, m := range body.Messages {
			all += m.Content + "\n"
		}
		mu.Lock()
		if !strings.Contains(all, "líder de um Projeto v2") {
			calls[body.Model]++
		}
		n := calls[body.Model]
		mu.Unlock()

		toolReply := func(calls ...ToolCall) {
			w.Header().Set("Content-Type", "application/json")
			out, _ := json.Marshal(map[string]any{"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "", "tool_calls": calls}}}})
			_, _ = w.Write(out)
		}
		textReply := func(text string) {
			w.Header().Set("Content-Type", "application/json")
			out, _ := json.Marshal(map[string]any{"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": text}}}})
			_, _ = w.Write(out)
		}
		tc := func(id, name, args string) ToolCall {
			var c ToolCall
			c.ID, c.Type = id, "function"
			c.Function.Name, c.Function.Arguments = name, args
			return c
		}

		switch {
		case strings.Contains(all, "líder de um Projeto v2"):
			textReply(`{"assignments":{"pasta-1":"Faça o site na sua pasta","pasta-2":"Faça o servidor na sua pasta"}}`)
		case strings.Contains(body.Model, "gemma"):
			// Pasta 1 (site): escreve, tenta invadir a pasta do colega
			// (tem que bloquear), pede ajuda e compartilha.
			switch n {
			case 1:
				toolReply(
					tc("c1", "write_file", `{"path":"site.txt","content":"site pronto"}`),
					tc("c2", "write_file", `{"path":"../pasta-2/hack.txt","content":"invasao"}`),
					tc("c3", "team_help", `{"to":"pasta-2","text":"cria o arquivo de ajuda na sua pasta, por favor"}`),
				)
			case 2:
				if !strings.Contains(all, "Bloqueado pelo Projeto v2") {
					t.Errorf("escrita na pasta do colega não foi bloqueada: %s", all)
				}
				toolReply(tc("c4", "team_share", `{"path":"site.txt","text":"site pronto, olhem"}`))
			default:
				textReply("Site feito na minha pasta.")
			}
		default:
			// Pasta 2 (servidor)
			if strings.Contains(all, "[ajuda de") {
				if n <= 3 && !strings.Contains(all, "ajuda.txt") {
					toolReply(tc(fmt.Sprintf("h%d", n), "write_file", `{"path":"ajuda.txt","content":"ajuda entregue"}`))
					return
				}
				textReply("Ajuda entregue na minha pasta.")
				return
			}
			switch n {
			case 1:
				toolReply(
					tc("s1", "write_file", `{"path":"servidor.txt","content":"servidor pronto"}`),
					tc("s2", "team_message", `{"text":"servidor andando por aqui"}`),
				)
			default:
				textReply("Servidor feito na minha pasta.")
			}
		}
	}))
}

func p2TestCfg(t *testing.T, providerURL string) *Config {
	t.Helper()
	t.Setenv("FREECODE_HOME", t.TempDir())
	cfg := defaultConfig()
	cfg.ProjectDir = t.TempDir()
	for id := range cfg.Providers {
		pc := cfg.Providers[id]
		pc.BaseURL = providerURL + "/v1"
		cfg.Providers[id] = pc
	}
	cfg.Provider = "ovh"
	cfg.AlwaysAllow = true // aprovações já testadas nas suítes antigas
	cfg.FallbackOrder = []string{"ovh", "kilo"}
	return cfg
}

func p2TestConfig(cfg *Config) p2Config {
	return p2Config{
		Name: "Teste v2", MainDir: cfg.ProjectDir, LeaderSlotID: "pasta-1",
		Slots: []p2SlotCfg{
			{ID: "pasta-1", Name: "Pasta 1", Role: "site", Dir: "pasta-1", Create: true, Provider: "ovh", Model: "gemma-4-26b-a4b", Effort: "low"},
			{ID: "pasta-2", Name: "Pasta 2", Role: "servidor", Dir: "pasta-2", Create: true, Provider: "kilo", Model: "kilo-auto/free", Effort: "low"},
		},
	}
}

func TestProjeto2Validate(t *testing.T) {
	mock := p2MockProvider(t)
	defer mock.Close()
	cfg := p2TestCfg(t, mock.URL)

	one := p2TestConfig(cfg)
	one.Slots = one.Slots[:1]
	if _, err := p2ValidateConfig(cfg, one); err == nil {
		t.Fatal("1 pasta devia ser recusada (mínimo 2)")
	}
	dup := p2TestConfig(cfg)
	dup.Slots[1].Dir = dup.Slots[0].Dir
	if _, err := p2ValidateConfig(cfg, dup); err != nil {
		t.Fatalf("2 modelos na mesma pasta deviam ser aceitos: %v", err)
	}
	noKey := p2TestConfig(cfg)
	noKey.Slots[0].Provider, noKey.Slots[0].Model = "openrouter", "openrouter/free"
	if _, err := p2ValidateConfig(cfg, noKey); err == nil {
		t.Fatal("modelo de provedor sem chave devia ser recusado (regra Free-Models)")
	}
	conf, err := p2ValidateConfig(cfg, p2TestConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if len(conf.Slots) != 2 {
		t.Fatal("config inválida")
	}
	for _, sl := range conf.Slots {
		if info, err := os.Stat(sl.Dir); err != nil || !info.IsDir() {
			t.Fatalf("pasta não criada: %s", sl.Dir)
		}
	}
}

func TestProjeto2ExecuteChatAndIntegration(t *testing.T) {
	mock := p2MockProvider(t)
	defer mock.Close()
	cfg := p2TestCfg(t, mock.URL)
	conf, err := p2ValidateConfig(cfg, p2TestConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	// Arquivo existente no principal: integração vai sobrescrever.
	if err := os.WriteFile(filepath.Join(cfg.ProjectDir, "site.txt"), []byte("versao antiga"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := p2NewRun(cfg, conf, "fazer site e servidor")
	p2DivideTask(cfg, &run)
	if !strings.Contains(run.Slots[0].Assignment, "site") || !strings.Contains(run.Slots[1].Assignment, "servidor") {
		t.Fatalf("divisão do líder não aplicada: %+v", run.Slots)
	}
	p2Mu.Lock()
	st := p2Load(cfg)
	st.Runs = append(st.Runs, run)
	_ = p2Save(cfg, st)
	p2Mu.Unlock()

	approve := func(req ApprovalRequest) bool { return true }
	syn, err := p2Execute(cfg, run.ID, approve, func(AgentEvent) {})
	if err != nil {
		t.Fatalf("execução falhou: %v (%s)", err, syn)
	}
	final, _ := p2GetRun(cfg, run.ID)
	if final.Status != "pronto" {
		t.Fatalf("status=%s slots=%+v", final.Status, final.Slots)
	}
	// Cada um escreveu só na sua pasta; invasão bloqueada.
	if data, _ := os.ReadFile(filepath.Join(conf.Slots[0].Dir, "site.txt")); string(data) != "site pronto" {
		t.Fatalf("site.txt errado: %q", data)
	}
	if _, err := os.Stat(filepath.Join(conf.Slots[1].Dir, "hack.txt")); !os.IsNotExist(err) {
		t.Fatal("modelo escreveu na pasta do colega!")
	}
	if data, _ := os.ReadFile(filepath.Join(conf.Slots[1].Dir, "servidor.txt")); string(data) != "servidor pronto" {
		t.Fatalf("servidor.txt errado: %q", data)
	}
	// Ajuda virou subtarefa na pasta do colega.
	if data, _ := os.ReadFile(filepath.Join(conf.Slots[1].Dir, "ajuda.txt")); string(data) != "ajuda entregue" {
		t.Fatalf("ajuda não entregue: %q", data)
	}
	kinds := map[string]bool{}
	for _, m := range final.Messages {
		kinds[m.Kind] = true
	}
	for _, want := range []string{"ajuda", "compartilhou", "mensagem", "resultado", "sistema"} {
		if !kinds[want] {
			t.Fatalf("chat sem mensagem kind=%s: %+v", want, final.Messages)
		}
	}
	if len(final.Slots[0].ChangedFiles) == 0 || final.Synthesis == "" {
		t.Fatalf("sem arquivos alterados/síntese: %+v", final.Slots[0])
	}

	// Integração: prévia com diff, sobrescrita exige confirmação.
	preview := p2IntegrationPreview(final)
	if len(preview) < 3 {
		t.Fatalf("prévia curta: %+v", preview)
	}
	var sel []struct {
		SlotID string `json:"slotId"`
		Path   string `json:"path"`
	}
	for _, f := range preview {
		sel = append(sel, struct {
			SlotID string `json:"slotId"`
			Path   string `json:"path"`
		}{f.SlotID, f.Path})
	}
	if _, err := p2IntegrationApply(cfg, final, sel, false); err == nil {
		t.Fatal("sobrescrever sem confirmar devia falhar")
	}
	out, err := p2IntegrationApply(cfg, final, sel, true)
	if err != nil {
		t.Fatal(err)
	}
	if out["checkpointId"] == "" {
		t.Fatal("integração sem checkpoint")
	}
	if data, _ := os.ReadFile(filepath.Join(cfg.ProjectDir, "site.txt")); string(data) != "site pronto" {
		t.Fatalf("integração não aplicou: %q", data)
	}
	integrated, _ := p2GetRun(cfg, run.ID)
	if _, err := p2IntegrationUndo(cfg, integrated); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(cfg.ProjectDir, "site.txt")); string(data) != "versao antiga" {
		t.Fatalf("undo não restaurou: %q", data)
	}
}

func TestProjeto2AntiLoopPauseCancelSwap(t *testing.T) {
	mock := p2MockProvider(t)
	defer mock.Close()
	cfg := p2TestCfg(t, mock.URL)
	conf, _ := p2ValidateConfig(cfg, p2TestConfig(cfg))
	run := p2NewRun(cfg, conf, "teste anti-loop")
	p2Mu.Lock()
	st := p2Load(cfg)
	st.Runs = append(st.Runs, run)
	_ = p2Save(cfg, st)
	p2Mu.Unlock()

	accepted := 0
	for i := 0; i < p2MaxMessages+10; i++ {
		if _, ok := p2AppendMessage(cfg, run.ID, p2Message{FromID: "pasta-1", FromName: "Pasta 1", Kind: "mensagem", Text: "oi"}); ok {
			accepted++
		}
	}
	if accepted != p2MaxMessages {
		t.Fatalf("anti-loop aceitou %d, teto %d", accepted, p2MaxMessages)
	}
	if _, ok := p2AppendMessage(cfg, run.ID, p2Message{FromID: "usuario", FromName: "Você", Kind: "usuario", Text: "eu entro"}); !ok {
		t.Fatal("mensagem do usuário sempre entra")
	}

	rt := &p2Runtime{pending: map[string][]string{}, running: map[string]bool{}}
	rt.setPaused(true)
	done := make(chan bool, 1)
	go func() { done <- rt.waitIfPaused() }()
	select {
	case <-done:
		t.Fatal("pausa não segurou")
	case <-time.After(120 * time.Millisecond):
	}
	rt.cancel()
	select {
	case ok := <-done:
		if ok {
			t.Fatal("cancelado devia devolver false")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancelar não destravou a pausa")
	}

	// Rotas: state, salvar config, trocar modelo, mensagem do usuário.
	s := &server{cfg: cfg, pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerProjeto2Routes(mux, s)
	code, out := studioDo(t, mux, "GET", "/api/projeto2/state", "")
	if code != 200 || out["ok"] != true {
		t.Fatalf("state: %d %v", code, out)
	}
	if models, _ := out["models"].([]any); len(models) < 20 {
		t.Fatalf("modelos visíveis insuficientes: %d", len(models))
	}
	body, _ := json.Marshal(map[string]any{"config": p2TestConfig(cfg)})
	code, out = studioDo(t, mux, "POST", "/api/projeto2/config/save", string(body))
	if code != 200 || out["ok"] != true {
		t.Fatalf("config/save: %d %v", code, out)
	}
	swap, _ := json.Marshal(map[string]any{"runId": run.ID, "slotId": "pasta-2", "provider": "ovh", "model": "Qwen3.8-27B"})
	code, out = studioDo(t, mux, "POST", "/api/projeto2/swap", string(swap))
	if code != 200 || out["ok"] != true {
		t.Fatalf("swap: %d %v", code, out)
	}
	updated, _ := p2GetRun(cfg, run.ID)
	if p2SlotByID(updated, "pasta-2").Model != "Qwen3.8-27B" {
		t.Fatal("troca de modelo não gravou")
	}
}
