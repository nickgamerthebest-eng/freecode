package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v16TestServer(t *testing.T) (*server, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	proj := t.TempDir()
	cfg := defaultConfig()
	cfg.ProjectDir = proj
	return &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}, proj
}

func v16Req(t *testing.T, mux *http.ServeMux, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestV16MemoriaCRUDSegredoExportImport(t *testing.T) {
	s, _ := v16TestServer(t)
	mux := http.NewServeMux()
	registerV16MemoriaRoutes(mux, s)

	code, out := v16Req(t, mux, "POST", "/api/v16/memoria",
		`{"titulo":"Usar preto e branco","corpo":"Interface sempre preto/branco/cinza","tipo":"preferencia","tags":["ui"],"escopo":"geral"}`)
	if code != 200 {
		t.Fatalf("criar geral: %d %v", code, out)
	}
	code, out = v16Req(t, mux, "POST", "/api/v16/memoria",
		`{"titulo":"Erro do chip","corpo":"Chip Infinity sobrepunha esforço; corrigido na v1.2.2","tipo":"erro","escopo":"projeto"}`)
	if code != 200 {
		t.Fatalf("criar projeto: %d %v", code, out)
	}
	// Segredo bloqueado, nunca guardado.
	code, out = v16Req(t, mux, "POST", "/api/v16/memoria",
		`{"titulo":"chave","corpo":"minha chave é sk-1234567890abcdefghij","tipo":"nota","escopo":"projeto"}`)
	if code != 400 {
		t.Fatalf("segredo deveria bloquear: %d %v", code, out)
	}
	_, out = v16Req(t, mux, "GET", "/api/v16/memoria?q=preto&escopo=tudo", "")
	notas, _ := out["notas"].([]any)
	if len(notas) != 1 {
		t.Fatalf("busca preto: %v", out)
	}
	_, out = v16Req(t, mux, "GET", "/api/v16/memoria?escopo=tudo", "")
	notas, _ = out["notas"].([]any)
	if len(notas) != 2 {
		t.Fatalf("total 2 memórias (segredo fora): %v", out)
	}
	// Editar + apagar.
	var id string
	for _, n := range notas {
		m := n.(map[string]any)
		if m["escopo"] == "projeto" {
			id = m["id"].(string)
		}
	}
	code, _ = v16Req(t, mux, "POST", "/api/v16/memoria/editar",
		fmt.Sprintf(`{"id":%q,"titulo":"Erro do chip (resolvido)","corpo":"corrigido","tipo":"erro","escopo":"projeto"}`, id))
	if code != 200 {
		t.Fatalf("editar: %d", code)
	}
	// Exportar e importar em outro "usuário" (home novo).
	req := httptest.NewRequest("GET", "/api/v16/memoria/exportar", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	exportado := rec.Body.String()
	if !strings.Contains(exportado, "freecode-memorias-v1") {
		t.Fatalf("export: %s", exportado)
	}
	code, _ = v16Req(t, mux, "POST", "/api/v16/memoria/apagar",
		fmt.Sprintf(`{"id":%q,"escopo":"projeto"}`, id))
	if code != 200 {
		t.Fatalf("apagar: %d", code)
	}
	s2, _ := v16TestServer(t)
	mux2 := http.NewServeMux()
	registerV16MemoriaRoutes(mux2, s2)
	body, _ := json.Marshal(map[string]string{"json": exportado})
	code, out = v16Req(t, mux2, "POST", "/api/v16/memoria/importar", string(body))
	if code != 200 || out["importadas"] != float64(2) {
		t.Fatalf("importar: %d %v", code, out)
	}
	// Contexto da IA cita e inclui geral.
	ctx := memoryContext(s.cfg, "qual cor da interface preto branco?")
	if !strings.Contains(ctx, "[memória:") || !strings.Contains(ctx, "preto") {
		t.Fatalf("memoryContext sem citação/geral: %q", ctx)
	}
}

func TestV16PesquisaComFontesESemFontes(t *testing.T) {
	s, proj := v16TestServer(t)
	oldSearch, oldFetch, oldSynth := v16SearchFunc, v16FetchFunc, v16SynthFunc
	defer func() { v16SearchFunc, v16FetchFunc, v16SynthFunc = oldSearch, oldFetch, oldSynth }()
	v16SearchFunc = func(q string) ([]searchResult, string) {
		return []searchResult{{Title: "Fonte A", URL: "https://example.com/a", Snippet: "trecho A"},
			{Title: "Fonte B", URL: "https://example.com/b", Snippet: "trecho B"}}, ""
	}
	v16FetchFunc = func(url string) string { return "Fonte: " + url + "\n\nTexto lido da página " + url }
	v16SynthFunc = func(cfg *Config, pergunta string, fontes []v16Fonte) (string, string) {
		return "## Resposta curta\nSegundo a fonte (https://example.com/a), sim.", "IA de teste"
	}
	mux := http.NewServeMux()
	registerV16PesquisaRoutes(mux, s)
	code, out := v16Req(t, mux, "POST", "/api/v16/pesquisa", `{"pergunta":"isso funciona?","profundidade":"rapido"}`)
	if code != 200 {
		t.Fatalf("criar pesquisa: %d %v", code, out)
	}
	id := out["id"].(string)
	deadline := time.Now().Add(10 * time.Second)
	var job v16PesquisaJob
	for time.Now().Before(deadline) {
		job, _ = v16PesquisaGet(id)
		if job.Status == "pronto" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if job.Status != "pronto" || len(job.Fontes) != 2 || !strings.Contains(job.Relatorio, "example.com/a") {
		t.Fatalf("job: %+v", job)
	}
	if job.Arquivo == "" || !strings.HasPrefix(job.Arquivo, proj) {
		t.Fatalf("relatório deveria salvar no projeto: %q", job.Arquivo)
	}
	if _, err := os.Stat(job.Arquivo); err != nil {
		t.Fatalf("arquivo do relatório: %v", err)
	}

	// Sem fontes: declara, não inventa.
	v16SearchFunc = func(q string) ([]searchResult, string) { return nil, "" }
	job2 := v16PesquisaJob{ID: studioNewID("pesq"), Pergunta: "nada disso existe xyz", Profundidade: "rapido", Status: "na fila", CriadoEm: time.Now().Unix()}
	v16PesquisaMu.Lock()
	st := v16PesquisaLoad()
	st.Jobs = append(st.Jobs, job2)
	v16PesquisaSave(st)
	v16PesquisaMu.Unlock()
	v16RodarPesquisa(context.Background(), s.cfg, job2)
	got, _ := v16PesquisaGet(job2.ID)
	if !strings.Contains(got.Relatorio, "Não achei fontes") {
		t.Fatalf("sem fontes deveria declarar: %q", got.Relatorio)
	}
}

func TestV16SeguroIsolamento(t *testing.T) {
	_, _ = v16TestServer(t)
	t.Setenv("MINHA_CHAVE_SECRETA", "nao-pode-vazar")
	res, err := v16RodarSeguro("echo oi-seguro; echo chave=$MINHA_CHAVE_SECRETA; echo home=$HOME; curl -s https://example.com || echo rede-falhou",
		[]v16SeguroArquivo{{Nome: "codigo.txt", Conteudo: "suspeito"}}, false, 10)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Saida, "oi-seguro") {
		t.Fatalf("saída: %q erro %q", res.Saida, res.Erro)
	}
	if strings.Contains(res.Saida, "nao-pode-vazar") {
		t.Fatalf("chave vazou pro ambiente isolado: %q", res.Saida)
	}
	if !strings.Contains(res.Saida, res.Pasta) {
		t.Fatalf("HOME deveria ser a pasta isolada: %q vs %q", res.Saida, res.Pasta)
	}
	joined := strings.Join(res.Tentativas, " ")
	if !strings.Contains(joined, "rede") {
		t.Fatalf("tentativa de rede não detectada: %v", res.Tentativas)
	}
	if !strings.Contains(res.Relatorio, "NÃO é máquina virtual") {
		t.Fatalf("relatório sem limite honesto: %q", res.Relatorio)
	}
	if _, err := os.Stat(filepath.Join(res.Pasta, "codigo.txt")); err != nil {
		t.Fatalf("arquivo isolado: %v", err)
	}
	// Arquivo fora da pasta é recusado.
	if _, err := v16RodarSeguro("echo x", []v16SeguroArquivo{{Nome: "../fora.txt", Conteudo: "x"}}, false, 5); err == nil {
		t.Fatal("path traversal deveria ser recusado")
	}
	// Timeout encerra.
	res, err = v16RodarSeguro("sleep 5", nil, false, 1)
	if err != nil || !res.Timeout {
		t.Fatalf("timeout: %+v err %v", res, err)
	}
}

func TestV16Agente24MissaoPausaDiffLimite(t *testing.T) {
	s, proj := v16TestServer(t)
	_ = os.WriteFile(filepath.Join(proj, "antes.txt"), []byte("linha1\n"), 0o644)

	oldRun := v16Agente24RunAgent
	defer func() { v16Agente24RunAgent = oldRun }()
	v16Agente24RunAgent = func(ctx context.Context, d *daemonRuntime, m v16Missao) (string, error) {
		_ = os.WriteFile(filepath.Join(proj, "novo.txt"), []byte("criado pela missão\n"), 0o644)
		_ = os.WriteFile(filepath.Join(proj, "antes.txt"), []byte("linha1\nlinha2\n"), 0o644)
		return "Missão feita: criei novo.txt e editei antes.txt.", nil
	}
	m := v16Missao{ID: studioNewID("missao"), Titulo: "teste", Missao: "cria arquivo", Status: "na fila", CriadoEm: time.Now().Unix()}
	v16Agente24Mu.Lock()
	st := v16Agente24Load()
	st.Missoes = append(st.Missoes, m)
	v16Agente24Save(st)
	v16Agente24Mu.Unlock()

	d := &daemonRuntime{cfg: s.cfg, srv: s}
	out, err := runAgente24Job(context.Background(), d, daemonJob{Kind: "agente24", RefID: m.ID})
	if err != nil || !strings.Contains(out, "Missão feita") {
		t.Fatalf("run: %q err %v", out, err)
	}
	got, _ := v16MissaoGet(m.ID)
	if got.Status != "pronta" || !strings.Contains(got.Diff, "novo.txt") || !strings.Contains(got.Diff, "antes.txt") {
		t.Fatalf("missão pronta+diff: %+v", got)
	}

	// Limite free: para e avisa, status limite.
	v16Agente24RunAgent = func(ctx context.Context, d *daemonRuntime, m v16Missao) (string, error) {
		return "", &ProviderError{Kind: "rate_limit", Msg: "429"}
	}
	m2 := v16Missao{ID: studioNewID("missao"), Titulo: "limite", Missao: "x", Status: "na fila", CriadoEm: time.Now().Unix()}
	v16Agente24Mu.Lock()
	st = v16Agente24Load()
	st.Missoes = append(st.Missoes, m2)
	v16Agente24Save(st)
	v16Agente24Mu.Unlock()
	_, _ = runAgente24Job(context.Background(), d, daemonJob{Kind: "agente24", RefID: m2.ID})
	got, _ = v16MissaoGet(m2.ID)
	if got.Status != "limite" || !strings.Contains(got.Erro, "limite") {
		t.Fatalf("limite: %+v", got)
	}

	// Rotas pausar/retomar/cancelar/relatório (sem daemon real: missão
	// criada direto no store; retomar de pausada não reenfileira).
	mux := http.NewServeMux()
	registerV16Agente24Routes(mux, s)
	code, _ := v16Req(t, mux, "POST", "/api/v16/agente24/pausar", fmt.Sprintf(`{"id":%q}`, m.ID))
	_ = code // pronta não pausa; só não pode quebrar
	code, out2 := v16Req(t, mux, "GET", "/api/v16/agente24/relatorio?id="+m.ID, "")
	if code != 200 || !strings.Contains(fmt.Sprint(out2["relatorio"]), "Diff") {
		t.Fatalf("relatório: %d %v", code, out2)
	}
	code, out2 = v16Req(t, mux, "GET", "/api/v16/agente24", "")
	if code != 200 || out2["missoes"] == nil {
		t.Fatalf("lista: %d %v", code, out2)
	}
}
