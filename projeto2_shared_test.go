package main

/* Testes pasta compartilhada no Projeto v2: 2+ modelos na mesma pasta
   (e mesmo modelo em várias pastas), trava de arquivo com espera +
   aviso no chat + relê antes de editar, arquivos diferentes em
   paralelo, integração sem duplicar e checkpoints em paralelo.
   Tudo com provedor mock e FREECODE_HOME temporário. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// (a) validação: mesma pasta, mesmo modelo em 2 pastas, mista, mínimo.
func TestProjeto2SharedValidate(t *testing.T) {
	mock := p2MockProvider(t)
	defer mock.Close()
	cfg := p2TestCfg(t, mock.URL)

	// 1 modelo só continua recusado, mesmo com pasta válida.
	one := p2TestConfig(cfg)
	one.Slots = one.Slots[:1]
	if _, err := p2ValidateConfig(cfg, one); err == nil {
		t.Fatal("1 modelo só devia ser recusado (mínimo 2)")
	}

	// Uma única pasta compartilhada por 2 modelos diferentes.
	shared := p2TestConfig(cfg)
	shared.Slots[1].Dir = shared.Slots[0].Dir
	conf, err := p2ValidateConfig(cfg, shared)
	if err != nil {
		t.Fatalf("2 modelos na mesma pasta recusados: %v", err)
	}
	if conf.Slots[0].Dir != conf.Slots[1].Dir {
		t.Fatalf("pastas deviam ser a mesma: %q vs %q", conf.Slots[0].Dir, conf.Slots[1].Dir)
	}
	if conf.Slots[0].ID == conf.Slots[1].ID {
		t.Fatal("IDs dos slots têm que ser únicos mesmo na mesma pasta")
	}
	if conf.LeaderSlotID != "pasta-1" {
		t.Fatalf("líder inválido: %q", conf.LeaderSlotID)
	}
	for _, sl := range conf.Slots {
		if !p2IsGrayHex(sl.Color) {
			t.Fatalf("cor fora do cinza monocromático: %q", sl.Color)
		}
	}

	// Mesmo modelo em 2 pastas diferentes.
	sameModel := p2TestConfig(cfg)
	sameModel.Slots[1].Provider, sameModel.Slots[1].Model = sameModel.Slots[0].Provider, sameModel.Slots[0].Model
	if _, err := p2ValidateConfig(cfg, sameModel); err != nil {
		t.Fatalf("mesmo modelo em 2 pastas recusado: %v", err)
	}

	// Mista: 2 na mesma pasta + 1 em outra; cor com matiz vira cinza;
	// IDs repetidos/vazios viram únicos; líder inválido cai pro 1º.
	mixed := p2TestConfig(cfg)
	mixed.LeaderSlotID = "nao-existe"
	mixed.Slots[1].Dir = mixed.Slots[0].Dir
	mixed.Slots[0].Color = "#ff7ac6"
	mixed.Slots = append(mixed.Slots, p2SlotCfg{
		ID: "pasta-1", Name: "Terceiro", Dir: "pasta-3", Create: true,
		Provider: "kilo", Model: "kilo-auto/free", Effort: "low",
	})
	conf, err = p2ValidateConfig(cfg, mixed)
	if err != nil {
		t.Fatalf("configuração mista recusada: %v", err)
	}
	ids := map[string]bool{}
	for _, sl := range conf.Slots {
		if ids[sl.ID] {
			t.Fatalf("ID repetido após validação: %q", sl.ID)
		}
		ids[sl.ID] = true
		if !p2IsGrayHex(sl.Color) {
			t.Fatalf("cor com matiz não virou cinza: %q", sl.Color)
		}
	}
	if !ids[conf.LeaderSlotID] {
		t.Fatalf("líder não é um slot válido: %q", conf.LeaderSlotID)
	}
	if p2UniqueDirCount(p2SlotsToRunsForTest(conf)) != 2 {
		t.Fatal("mista devia ter 2 pastas físicas pra 3 modelos")
	}

	// Teto continua valendo pros slots (maxFolders no JSON).
	over := p2TestConfig(cfg)
	over.MaxFolders = 2
	over.Slots = append(over.Slots, over.Slots[0])
	over.Slots[2].ID = "pasta-3"
	if _, err := p2ValidateConfig(cfg, over); err == nil {
		t.Fatal("acima do teto de modelos/pastas devia ser recusado")
	}
}

// p2SlotsToRunsForTest: atalho de teste (config -> runs sem executar).
func p2SlotsToRunsForTest(c p2Config) []p2SlotRun {
	var out []p2SlotRun
	for _, sl := range c.Slots {
		out = append(out, p2SlotRun{p2SlotCfg: sl})
	}
	return out
}

/*
Mock pros testes de pasta compartilhada: distingue o slot pelo id no

	prompt do sistema (funciona até com o mesmo modelo nos dois).
*/
type p2SharedMock struct {
	srv *httptest.Server
	mu  sync.Mutex
	// chamadas por slotId
	calls map[string]int
	// roteiro: slotId -> função da n-ésima chamada (1-based)
	script map[string]func(n int, all string) (toolCalls []ToolCall, text string)
}

func p2SharedTC(id, name, args string) ToolCall {
	var c ToolCall
	c.ID, c.Type = id, "function"
	c.Function.Name, c.Function.Arguments = name, args
	return c
}

func newP2SharedMock(t *testing.T, script map[string]func(n int, all string) ([]ToolCall, string)) *p2SharedMock {
	t.Helper()
	m := &p2SharedMock{calls: map[string]int{}, script: script}
	m.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		all := ""
		for _, msg := range body.Messages {
			all += msg.Content + "\n"
		}
		// O prompt também lista os colegas com id; o dono é o
		// "você é o modelo ... (id=...)" do começo do prompt do slot.
		slotID := ""
		if match := regexp.MustCompile(`você é o modelo "[^"]*" \(id=([A-Za-z0-9-]+),`).FindStringSubmatch(all); match != nil {
			slotID = match[1]
		}
		if slotID == "" {
			t.Errorf("mock não reconheceu o slot; mensagens: %.300s", all)
			slotID = "desconhecido"
		}
		m.mu.Lock()
		m.calls[slotID]++
		n := m.calls[slotID]
		m.mu.Unlock()
		calls, text := m.script[slotID](n, all)
		w.Header().Set("Content-Type", "application/json")
		if len(calls) > 0 {
			out, _ := json.Marshal(map[string]any{"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": "", "tool_calls": calls}}}})
			_, _ = w.Write(out)
			return
		}
		out, _ := json.Marshal(map[string]any{"choices": []map[string]any{
			{"message": map[string]any{"role": "assistant", "content": text}}}})
		_, _ = w.Write(out)
	}))
	t.Cleanup(m.srv.Close)
	return m
}

func p2SharedConfig(cfg *Config) p2Config {
	return p2Config{
		Name: "Compartilhada", MainDir: cfg.ProjectDir, LeaderSlotID: "modelo-a",
		Slots: []p2SlotCfg{
			{ID: "modelo-a", Name: "Modelo A", Role: "parte A", Dir: "compartilhada", Create: true, Provider: "ovh", Model: "gemma-4-26b-a4b", Effort: "low"},
			{ID: "modelo-b", Name: "Modelo B", Role: "parte B", Dir: "compartilhada", Create: true, Provider: "kilo", Model: "kilo-auto/free", Effort: "low"},
		},
	}
}

func p2SaveRun(t *testing.T, cfg *Config, run p2Run) {
	t.Helper()
	p2Mu.Lock()
	st := p2Load(cfg)
	st.Runs = append(st.Runs, run)
	_ = p2Save(cfg, st)
	p2Mu.Unlock()
}

// (b) 2 modelos na mesma pasta, arquivos diferentes: paralelo de verdade
// (as duas aprovações ficam abertas ao mesmo tempo) e ambos prontos.
func TestProjeto2SharedParallelDifferentFiles(t *testing.T) {
	mock := newP2SharedMock(t, map[string]func(n int, all string) ([]ToolCall, string){
		"modelo-a": func(n int, all string) ([]ToolCall, string) {
			if n == 1 {
				return []ToolCall{p2SharedTC("a1", "write_file", `{"path":"a.txt","content":"feito pelo A"}`)}, ""
			}
			return nil, "Parte A pronta."
		},
		"modelo-b": func(n int, all string) ([]ToolCall, string) {
			if n == 1 {
				return []ToolCall{p2SharedTC("b1", "write_file", `{"path":"b.txt","content":"feito pelo B"}`)}, ""
			}
			return nil, "Parte B pronta."
		},
	})
	cfg := p2TestCfg(t, mock.srv.URL)
	cfg.AlwaysAllow = false // aprovação passa pelo approver-barreira
	conf, err := p2ValidateConfig(cfg, p2SharedConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	run := p2NewRun(cfg, conf, "cada um faz seu arquivo na pasta compartilhada")
	for i := range run.Slots {
		run.Slots[i].Assignment = "faça seu arquivo"
	}
	p2SaveRun(t, cfg, run)

	// Barreira: nenhuma aprovação libera antes das duas chegarem.
	// Se arquivos diferentes travassem um no outro, isto estouraria.
	arrived := make(chan string, 2)
	release := make(chan struct{})
	var once sync.Once
	approve := func(req ApprovalRequest) bool {
		if req.Kind != "write" && req.Kind != "edit" {
			return true
		}
		if !strings.Contains(req.AgentName, "pasta compartilhada") {
			t.Errorf("aprovação sem modelo+pasta compartilhada: %q", req.AgentName)
		}
		arrived <- req.AgentName
		select {
		case <-release:
		case <-time.After(8 * time.Second):
			t.Errorf("aprovações não ficaram abertas em paralelo (arquivos diferentes travaram?)")
			once.Do(func() { close(release) })
		}
		return true
	}
	go func() {
		<-arrived
		<-arrived
		once.Do(func() { close(release) })
	}()

	if _, err := p2Execute(cfg, run.ID, approve, func(AgentEvent) {}); err != nil {
		t.Fatal(err)
	}
	final, _ := p2GetRun(cfg, run.ID)
	if final.Status != "pronto" {
		t.Fatalf("status=%s slots=%+v", final.Status, final.Slots)
	}
	dir := conf.Slots[0].Dir
	if data, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(data) != "feito pelo A" {
		t.Fatalf("a.txt errado: %q", data)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "b.txt")); string(data) != "feito pelo B" {
		t.Fatalf("b.txt errado: %q", data)
	}
	for _, sl := range final.Slots {
		if sl.Status != "pronto" {
			t.Fatalf("slot %s status=%s erro=%s", sl.ID, sl.Status, sl.Error)
		}
	}
	// Síntese sem duplicar arquivo da pasta compartilhada.
	if strings.Count(final.Synthesis, "a.txt") != 1 || strings.Count(final.Synthesis, "b.txt") != 1 {
		t.Fatalf("síntese duplicou arquivo compartilhado:\n%s", final.Synthesis)
	}
	// Prompt avisa colega na MESMA pasta + trava + combinar pelo chat.
	prompt := p2SlotSystemExtra(final, &final.Slots[0], "")
	for _, want := range []string{"MESMA PASTA", "PASTA COMPARTILHADA", "trava de arquivo", "team_message"} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("prompt do slot sem %q:\n%s", want, prompt)
		}
	}
}

// (c) disputa pelo MESMO arquivo: A segura na aprovação, B espera com
// aviso no chat, depois relê e edita — as duas edições sobrevivem.
func TestProjeto2SharedSameFileWaits(t *testing.T) {
	holderApproving := make(chan struct{})
	var holderOnce sync.Once
	mock := newP2SharedMock(t, map[string]func(n int, all string) ([]ToolCall, string){
		"modelo-a": func(n int, all string) ([]ToolCall, string) {
			if n == 1 {
				return []ToolCall{p2SharedTC("a1", "edit_file",
					`{"path":"comum.txt","old_text":"linha A","new_text":"linha A editada pelo A"}`)}, ""
			}
			return nil, "Editei minha linha."
		},
		"modelo-b": func(n int, all string) ([]ToolCall, string) {
			if n == 1 {
				// Só tenta depois que A já está segurando a trava
				// (aprovação aberta), pra disputa ser determinística.
				select {
				case <-holderApproving:
				case <-time.After(8 * time.Second):
					t.Errorf("A nunca chegou na aprovação")
				}
				return []ToolCall{p2SharedTC("b1", "edit_file",
					`{"path":"comum.txt","old_text":"linha B","new_text":"linha B editada pelo B"}`)}, ""
			}
			return nil, "Editei minha linha depois de esperar."
		},
	})
	cfg := p2TestCfg(t, mock.srv.URL)
	cfg.AlwaysAllow = false
	conf, err := p2ValidateConfig(cfg, p2SharedConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	dir := conf.Slots[0].Dir
	if err := os.WriteFile(filepath.Join(dir, "comum.txt"), []byte("linha A\nlinha B\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := p2NewRun(cfg, conf, "editar o mesmo arquivo sem pisar")
	for i := range run.Slots {
		run.Slots[i].Assignment = "edite sua linha do comum.txt"
	}
	p2SaveRun(t, cfg, run)

	approve := func(req ApprovalRequest) bool {
		if strings.Contains(req.AgentName, "Modelo A") && req.Kind == "edit" {
			holderOnce.Do(func() { close(holderApproving) })
			// Segura a trava (aprovação lenta) até B tentar e o aviso
			// de espera aparecer no chat da equipe.
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				if cur, ok := p2GetRun(cfg, run.ID); ok {
					for _, m := range cur.Messages {
						if strings.Contains(m.Text, "Trava de arquivo") {
							return true
						}
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Errorf("B não esperou / aviso de trava não entrou no chat")
		}
		return true
	}
	if _, err := p2Execute(cfg, run.ID, approve, func(AgentEvent) {}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "comum.txt"))
	if string(data) != "linha A editada pelo A\nlinha B editada pelo B\n" {
		t.Fatalf("edições sequenciais se perderam: %q", data)
	}
	final, _ := p2GetRun(cfg, run.ID)
	foundNotice := false
	for _, m := range final.Messages {
		if strings.Contains(m.Text, "Trava de arquivo") &&
			strings.Contains(m.Text, "Modelo A") && strings.Contains(m.Text, "comum.txt") &&
			strings.Contains(m.Text, "esperando") {
			foundNotice = true
		}
	}
	if !foundNotice {
		t.Fatalf("chat sem aviso de quem segura/qual arquivo: %+v", final.Messages)
	}
	for _, sl := range final.Slots {
		if sl.Status != "pronto" {
			t.Fatalf("slot %s status=%s erro=%s", sl.ID, sl.Status, sl.Error)
		}
	}
}

// write_file com base velha após esperar: recusa, entrega o conteúdo
// atual e o modelo reescreve incorporando — nada se perde.
func TestProjeto2SharedWriteStaleBaseRefused(t *testing.T) {
	holderApproving := make(chan struct{})
	var holderOnce sync.Once
	mock := newP2SharedMock(t, map[string]func(n int, all string) ([]ToolCall, string){
		"modelo-a": func(n int, all string) ([]ToolCall, string) {
			if n == 1 {
				return []ToolCall{p2SharedTC("a1", "write_file",
					`{"path":"comum.txt","content":"base\nparte do A\n"}`)}, ""
			}
			return nil, "Parte do A escrita."
		},
		"modelo-b": func(n int, all string) ([]ToolCall, string) {
			switch n {
			case 1:
				select {
				case <-holderApproving:
				case <-time.After(8 * time.Second):
					t.Errorf("A nunca chegou na aprovação")
				}
				// Base velha: B ainda não viu a parte do A.
				return []ToolCall{p2SharedTC("b1", "write_file",
					`{"path":"comum.txt","content":"base\nparte do B\n"}`)}, ""
			case 2:
				if !strings.Contains(all, "Não escrevi") || !strings.Contains(all, "parte do A") {
					t.Errorf("recusa devia trazer o conteúdo atual com a parte do A: %.500s", all)
				}
				return []ToolCall{p2SharedTC("b2", "write_file",
					`{"path":"comum.txt","content":"base\nparte do A\nparte do B\n"}`)}, ""
			default:
				return nil, "Reescrevi incorporando a parte do A."
			}
		},
	})
	cfg := p2TestCfg(t, mock.srv.URL)
	cfg.AlwaysAllow = false
	conf, err := p2ValidateConfig(cfg, p2SharedConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	dir := conf.Slots[0].Dir
	if err := os.WriteFile(filepath.Join(dir, "comum.txt"), []byte("base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := p2NewRun(cfg, conf, "escrever no mesmo arquivo")
	for i := range run.Slots {
		run.Slots[i].Assignment = "escreva sua parte"
		// low = 3 voltas; B precisa de ferramenta, ferramenta, texto.
		run.Slots[i].Effort = "medium"
	}
	p2SaveRun(t, cfg, run)
	approve := func(req ApprovalRequest) bool {
		if strings.Contains(req.AgentName, "Modelo A") && req.Kind == "write" {
			holderOnce.Do(func() { close(holderApproving) })
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				if cur, ok := p2GetRun(cfg, run.ID); ok {
					for _, m := range cur.Messages {
						if strings.Contains(m.Text, "Trava de arquivo") {
							return true
						}
					}
				}
				time.Sleep(20 * time.Millisecond)
			}
			t.Errorf("aviso de trava não entrou no chat")
		}
		return true
	}
	if _, err := p2Execute(cfg, run.ID, approve, func(AgentEvent) {}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(dir, "comum.txt"))
	if string(data) != "base\nparte do A\nparte do B\n" {
		t.Fatalf("write com base velha pisou no colega: %q", data)
	}
}

// Trava: timeout e cancelamento devolvem mensagem de coordenar no chat;
// arquivo diferente não espera.
func TestProjeto2FileLockTimeoutCancel(t *testing.T) {
	notices := 0
	mgr := newP2FileLockManager(nil, func(waiter, holder, absPath string) { notices++ })
	mgr.timeout = 150 * time.Millisecond
	dir := t.TempDir()
	same := filepath.Join(dir, "x.txt")
	grant, errMsg := mgr.acquire("a", "Modelo A", same)
	if grant == nil || errMsg != "" {
		t.Fatalf("primeira trava falhou: %q", errMsg)
	}
	// Arquivo diferente: paralelo, sem esperar.
	other, errMsg := mgr.acquire("b", "Modelo B", filepath.Join(dir, "y.txt"))
	if other == nil || other.Waited || errMsg != "" {
		t.Fatalf("arquivo diferente devia passar direto: %+v %q", other, errMsg)
	}
	other.Release()
	// Mesmo arquivo: espera, avisa uma vez e estoura o timeout.
	start := time.Now()
	grantB, errMsg := mgr.acquire("b", "Modelo B", same)
	if grantB != nil || !strings.Contains(errMsg, "team_message") || !strings.Contains(errMsg, "Modelo A") {
		t.Fatalf("timeout sem mensagem clara: grant=%v msg=%q", grantB, errMsg)
	}
	if time.Since(start) < 100*time.Millisecond {
		t.Fatal("não esperou o timeout")
	}
	if notices != 1 {
		t.Fatalf("aviso de espera devia ser 1, foi %d", notices)
	}
	// Cancelamento durante a espera.
	mgr.timeout = 5 * time.Second
	var cancelled atomic.Bool
	mgr.cancelled = cancelled.Load
	go func() {
		time.Sleep(80 * time.Millisecond)
		cancelled.Store(true)
	}()
	grantB, errMsg = mgr.acquire("b", "Modelo B", same)
	if grantB != nil || !strings.Contains(errMsg, "cancelada") || !strings.Contains(errMsg, "team_help") {
		t.Fatalf("cancelamento sem mensagem clara: grant=%v msg=%q", grantB, errMsg)
	}
	grant.Release()
	// Depois de liberar, pega na hora.
	grantB, errMsg = mgr.acquire("b", "Modelo B", same)
	if grantB == nil || errMsg != "" {
		t.Fatalf("após liberar devia pegar: %q", errMsg)
	}
	grantB.Release()
	grantB.Release() // idempotente
}

// (d) integração: preview sem duplicar arquivo igual da pasta
// compartilhada, atribuição a quem mexeu, apply duplicado uma vez só;
// pasta diferente com mesmo rel continua entrada separada.
func TestProjeto2SharedIntegrationPreviewApply(t *testing.T) {
	mock := p2MockProvider(t)
	defer mock.Close()
	cfg := p2TestCfg(t, mock.URL)
	mainDir := cfg.ProjectDir
	sharedDir := filepath.Join(mainDir, "compartilhada")
	otherDir := filepath.Join(mainDir, "outra")
	for _, d := range []string{sharedDir, otherDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(sharedDir, "comum.txt"), []byte("versão compartilhada"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(otherDir, "comum.txt"), []byte("versão da outra pasta"), 0o644); err != nil {
		t.Fatal(err)
	}
	run := p2Run{
		ID: "p2-shared-test", Name: "Compartilhada", Status: "pronto", MainDir: mainDir,
		LeaderSlotID: "modelo-a",
		Slots: []p2SlotRun{
			{p2SlotCfg: p2SlotCfg{ID: "modelo-a", Name: "Modelo A", Dir: sharedDir},
				ModelName: "Gemma", Status: "pronto", TouchedFiles: []string{"comum.txt"}},
			{p2SlotCfg: p2SlotCfg{ID: "modelo-b", Name: "Modelo B", Dir: sharedDir},
				ModelName: "Kilo", Status: "pronto", TouchedFiles: []string{"comum.txt"}},
			{p2SlotCfg: p2SlotCfg{ID: "modelo-c", Name: "Modelo C", Dir: otherDir},
				ModelName: "Gemma", Status: "pronto", TouchedFiles: []string{"comum.txt"}},
		},
		Baseline: map[string]map[string]string{
			"modelo-a": {}, "modelo-b": {}, "modelo-c": {},
		},
	}
	p2SaveRun(t, cfg, run)

	preview := p2IntegrationPreview(&run)
	if len(preview) != 2 {
		t.Fatalf("preview devia ter 2 entradas (compartilhada 1x + outra pasta), veio %d: %+v", len(preview), preview)
	}
	var sharedEntry, otherEntry *p2IntegrationFile
	for i := range preview {
		if preview[i].Dir == sharedDir {
			sharedEntry = &preview[i]
		}
		if preview[i].Dir == otherDir {
			otherEntry = &preview[i]
		}
	}
	if sharedEntry == nil || otherEntry == nil {
		t.Fatalf("preview sem as duas origens: %+v", preview)
	}
	if len(sharedEntry.SlotIDs) != 2 || len(sharedEntry.Authors) != 2 {
		t.Fatalf("entrada compartilhada devia atribuir aos 2 modelos: %+v", sharedEntry)
	}
	if !strings.Contains(fmt.Sprint(sharedEntry.Diff), "versão compartilhada") {
		t.Fatalf("diff da compartilhada errado: %+v", sharedEntry.Diff)
	}

	// Apply escolhendo o duplicado (via A e via B) aplica uma vez só.
	sel := []struct {
		SlotID string `json:"slotId"`
		Path   string `json:"path"`
	}{
		{SlotID: "modelo-a", Path: "comum.txt"},
		{SlotID: "modelo-b", Path: "comum.txt"},
		{SlotID: "modelo-a", Path: "comum.txt"},
	}
	out, err := p2IntegrationApply(cfg, &run, sel, true)
	if err != nil {
		t.Fatal(err)
	}
	applied, _ := out["applied"].([]string)
	if len(applied) != 1 {
		t.Fatalf("apply duplicado devia aplicar 1 vez, aplicou %v", applied)
	}
	if data, _ := os.ReadFile(filepath.Join(mainDir, "comum.txt")); string(data) != "versão compartilhada" {
		t.Fatalf("integração aplicou conteúdo errado: %q", data)
	}
	if out["checkpointId"] == "" {
		t.Fatal("integração sem checkpoint")
	}
}

// Checkpoints por modelo em paralelo (mesma pasta): IDs únicos e
// índice sem perder entrada.
func TestCheckpointParallelUniqueIDs(t *testing.T) {
	t.Setenv("FREECODE_HOME", t.TempDir())
	dir := t.TempDir()
	const n = 8
	var wg sync.WaitGroup
	sessions := make([]*checkpointSession, n)
	for i := 0; i < n; i++ {
		sessions[i] = &checkpointSession{}
		path := filepath.Join(dir, fmt.Sprintf("f%d.txt", i))
		if err := os.WriteFile(path, []byte("antes"), 0o644); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func(cs *checkpointSession, p string) {
			defer wg.Done()
			cs.record(p)
			cs.record(p) // repetido na mesma sessão: uma entrada só
		}(sessions[i], path)
	}
	wg.Wait()
	ids := map[string]bool{}
	for _, cs := range sessions {
		id := cs.id()
		if id == "" || ids[id] {
			t.Fatalf("ID de checkpoint vazio/repetido: %q", id)
		}
		ids[id] = true
		if _, err := os.Stat(filepath.Join(checkpointsDir(), id, "manifest.json")); err != nil {
			t.Fatalf("manifest do checkpoint %s sumiu: %v", id, err)
		}
	}
	idx := loadCheckpointIndex()
	if len(idx) != n {
		t.Fatalf("índice perdeu entrada em paralelo: %d de %d (%v)", len(idx), n, idx)
	}
	for _, id := range idx {
		if !ids[id] {
			t.Fatalf("índice com ID desconhecido: %q", id)
		}
	}
}
