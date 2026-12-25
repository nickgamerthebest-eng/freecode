package main

/* Testes da frente workspace/IDE/preview/navegador (v0.6).
   Rodam sem internet: o modelo é um mock HTTP local e a extração do
   navegador é testada na função pura parseBrowserPage. */

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// setupWorkspaceTest monta um server isolado (FREECODE_HOME e HOME
// temporários) com um projeto inicial já registrado.
func setupWorkspaceTest(t *testing.T) (*server, http.Handler, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("FREECODE_HOME", filepath.Join(home, ".freecode"))
	t.Setenv("HOME", home)
	project := filepath.Join(home, "projeto-inicial")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	cfg.ProjectDir = project
	s := &server{cfg: cfg}
	mux := http.NewServeMux()
	registerWorkspaceRoutes(mux, s)
	return s, mux, project
}

func doJSON(t *testing.T, handler http.Handler, method, path, body string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("%s %s: HTTP %d, corpo: %s", method, path, rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: JSON inválido %q: %v", method, path, rec.Body.String(), err)
	}
	return out
}

func TestProjectsCreateListOpenRemove(t *testing.T) {
	s, handler, initial := setupWorkspaceTest(t)

	// Projeto atual entra no registro ao registrar as rotas.
	list := doJSON(t, handler, "GET", "/api/projects", "")
	if list["current"] != initial {
		t.Fatalf("current = %v, esperado %s", list["current"], initial)
	}
	projects, _ := list["projects"].([]any)
	if len(projects) != 1 {
		t.Fatalf("esperado 1 projeto registrado, veio %d", len(projects))
	}

	// Criar troca o projeto atual e cria FREECODE.md.
	created := doJSON(t, handler, "POST", "/api/projects/create", `{"name":"Meu App Legal"}`)
	if created["ok"] != true {
		t.Fatalf("create falhou: %v", created)
	}
	projectDir, _ := created["projectDir"].(string)
	if !strings.HasSuffix(projectDir, filepath.Join("FreeCodeProjects", "meu-app-legal")) {
		t.Fatalf("projectDir inesperado: %s", projectDir)
	}
	if s.cfg.ProjectDir != projectDir {
		t.Fatalf("projeto atual não trocou: %s", s.cfg.ProjectDir)
	}
	if _, err := os.Stat(filepath.Join(projectDir, "FREECODE.md")); err != nil {
		t.Fatalf("FREECODE.md não criado: %v", err)
	}
	proj, _ := created["project"].(map[string]any)
	if proj["exists"] != true || proj["name"] != "Meu App Legal" || proj["id"] == "" {
		t.Fatalf("project inesperado: %v", proj)
	}

	// Duplicado e nome inválido viram ok:false com HTTP 200.
	dup := doJSON(t, handler, "POST", "/api/projects/create", `{"name":"Meu App Legal"}`)
	if dup["ok"] != false || dup["error"] == "" {
		t.Fatalf("duplicado deveria falhar: %v", dup)
	}
	bad := doJSON(t, handler, "POST", "/api/projects/create", `{"name":"a/b"}`)
	if bad["ok"] != false {
		t.Fatalf("nome inválido deveria falhar: %v", bad)
	}

	// Abrir pasta existente troca de volta; pasta inexistente falha.
	opened := doJSON(t, handler, "POST", "/api/projects/open", `{"path":`+jsonString(initial)+`}`)
	if opened["ok"] != true || opened["projectDir"] != initial {
		t.Fatalf("open falhou: %v", opened)
	}
	missing := doJSON(t, handler, "POST", "/api/projects/open", `{"path":"/nao/existe/mesmo"}`)
	if missing["ok"] != false {
		t.Fatalf("open de pasta inexistente deveria falhar: %v", missing)
	}

	// Remover tira do registro, nunca apaga a pasta.
	list = doJSON(t, handler, "GET", "/api/projects", "")
	projects, _ = list["projects"].([]any)
	if len(projects) != 2 {
		t.Fatalf("esperado 2 projetos, veio %d", len(projects))
	}
	first, _ := projects[0].(map[string]any)
	removed := doJSON(t, handler, "POST", "/api/projects/remove", `{"id":`+jsonString(first["id"].(string))+`}`)
	if removed["ok"] != true {
		t.Fatalf("remove falhou: %v", removed)
	}
	list = doJSON(t, handler, "GET", "/api/projects", "")
	projects, _ = list["projects"].([]any)
	if len(projects) != 1 {
		t.Fatalf("esperado 1 projeto após remover, veio %d", len(projects))
	}
	if _, err := os.Stat(projectDir); err != nil {
		t.Fatalf("pasta removida do registro não pode ser apagada: %v", err)
	}

	// projects.json com 0600.
	info, err := os.Stat(projectsFilePath())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("projects.json deveria ser 0600, é %o", info.Mode().Perm())
	}
}

func jsonString(s string) string {
	data, _ := json.Marshal(s)
	return string(data)
}

func TestCloneURLValidation(t *testing.T) {
	_, handler, _ := setupWorkspaceTest(t)
	for _, raw := range []string{
		`{"url":"file:///etc/passwd"}`,
		`{"url":"http://github.com/a/b.git"}`,
		`{"url":"/caminho/local"}`,
		`{"url":""}`,
	} {
		out := doJSON(t, handler, "POST", "/api/projects/clone", raw)
		if out["ok"] != false {
			t.Fatalf("clone deveria recusar %s: %v", raw, out)
		}
	}
	if got := repoNameFromCloneURL("https://github.com/usuario/meu-repo.git"); got != "meu-repo" {
		t.Fatalf("repoNameFromCloneURL https = %q", got)
	}
	if got := repoNameFromCloneURL("git@github.com:usuario/meu-repo.git"); got != "meu-repo" {
		t.Fatalf("repoNameFromCloneURL ssh = %q", got)
	}
}

func TestIDETreeFileWriteSearch(t *testing.T) {
	_, handler, project := setupWorkspaceTest(t)
	if err := os.MkdirAll(filepath.Join(project, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(project, "node_modules", "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(project, "src", "main.go"), []byte("package main\n\n// ola mundo\n"), 0o644)
	_ = os.WriteFile(filepath.Join(project, "index.html"), []byte("<html><body><h1>Oi</h1></body></html>"), 0o644)
	_ = os.WriteFile(filepath.Join(project, "binario.bin"), []byte{0x00, 0x01, 0x02}, 0o644)

	tree := doJSON(t, handler, "GET", "/api/ide/tree", "")
	entries, _ := tree["entries"].([]any)
	names := map[string]bool{}
	for _, e := range entries {
		entry, _ := e.(map[string]any)
		names[entry["name"].(string)] = true
	}
	if !names["src"] || !names["index.html"] || names["node_modules"] {
		t.Fatalf("tree inesperada: %v", names)
	}
	if first, _ := entries[0].(map[string]any); first["dir"] != true {
		t.Fatalf("pastas deveriam vir primeiro: %v", entries[0])
	}

	file := doJSON(t, handler, "GET", "/api/ide/file?path=src/main.go", "")
	if file["lang"] != "go" || !strings.Contains(file["content"].(string), "ola mundo") {
		t.Fatalf("file inesperado: %v", file)
	}
	bin := doJSON(t, handler, "GET", "/api/ide/file?path=binario.bin", "")
	if bin["ok"] != false {
		t.Fatalf("binário deveria ser recusado: %v", bin)
	}
	outside := doJSON(t, handler, "GET", "/api/ide/file?path=../segredo.txt", "")
	if outside["ok"] != false {
		t.Fatalf("fora do projeto deveria ser recusado: %v", outside)
	}

	written := doJSON(t, handler, "POST", "/api/ide/write",
		`{"path":"src/main.go","content":"package main\n\n// ola de novo\n"}`)
	if written["ok"] != true {
		t.Fatalf("write falhou: %v", written)
	}
	diff, _ := written["diff"].([]any)
	if len(diff) == 0 {
		t.Fatalf("write deveria devolver diff")
	}
	data, _ := os.ReadFile(filepath.Join(project, "src", "main.go"))
	if !strings.Contains(string(data), "ola de novo") {
		t.Fatalf("arquivo não gravado: %s", data)
	}
	escape := doJSON(t, handler, "POST", "/api/ide/write",
		`{"path":"../fora.txt","content":"x"}`)
	if escape["ok"] != false {
		t.Fatalf("write fora do projeto deveria ser recusado: %v", escape)
	}

	search := doJSON(t, handler, "GET", "/api/ide/search?q=OLA", "")
	results, _ := search["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("search deveria achar 1 resultado: %v", results)
	}
	hit, _ := results[0].(map[string]any)
	if hit["path"] != "src/main.go" || hit["line"].(float64) != 3 {
		t.Fatalf("hit inesperado: %v", hit)
	}
}

func TestPreviewServesAndInjectsDesignScript(t *testing.T) {
	_, handler, project := setupWorkspaceTest(t)
	_ = os.WriteFile(filepath.Join(project, "index.html"),
		[]byte("<html><head><title>Oi</title></head><body><h1 class=\"titulo\">Ola</h1></body></html>"), 0o644)
	_ = os.WriteFile(filepath.Join(project, "estilo.css"), []byte("h1{color:red}"), 0o644)
	secret := filepath.Join(filepath.Dir(project), "segredo.txt")
	_ = os.WriteFile(secret, []byte("SEGREDO"), 0o644)

	req := httptest.NewRequest("GET", "/preview/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "fc-design-pick") ||
		!strings.Contains(body, "fc-design-on") || !strings.Contains(body, "Ola") {
		t.Fatalf("preview index inesperado: HTTP %d corpo %q", rec.Code, body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("preview sem Cache-Control no-store")
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/html") {
		t.Fatalf("content-type html errado: %s", rec.Header().Get("Content-Type"))
	}

	req = httptest.NewRequest("GET", "/preview/estilo.css", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if !strings.Contains(rec.Header().Get("Content-Type"), "text/css") {
		t.Fatalf("content-type css errado: %s", rec.Header().Get("Content-Type"))
	}

	// Traversal nunca pode vazar arquivo de fora do projeto.
	for _, path := range []string{"/preview/../segredo.txt", "/preview/%2e%2e/segredo.txt"} {
		req = httptest.NewRequest("GET", path, nil)
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if strings.Contains(rec.Body.String(), "SEGREDO") {
			t.Fatalf("preview vazou arquivo fora do projeto em %s", path)
		}
	}

	// Pasta sem index.html vira listagem.
	if err := os.MkdirAll(filepath.Join(project, "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(project, "docs", "guia.txt"), []byte("guia"), 0o644)
	req = httptest.NewRequest("GET", "/preview/docs/", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "guia.txt") {
		t.Fatalf("listagem inesperada: HTTP %d corpo %q", rec.Code, rec.Body.String())
	}
}

// mockProvider devolve sempre o mesmo texto como resposta do modelo.
func mockProvider(t *testing.T, reply string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": reply}},
			},
		})
	}))
}

func TestIDEAIEditAndDesignEdit(t *testing.T) {
	s, handler, project := setupWorkspaceTest(t)
	_ = os.WriteFile(filepath.Join(project, "index.html"),
		[]byte("<html><body><h1>Ola</h1></body></html>"), 0o644)

	// Sem modelo configurado: erro amigável, nada gravado.
	s.cfg.Provider = "custom"
	s.cfg.Providers = map[string]ProviderCfg{}
	s.cfg.FallbackOrder = nil
	out := doJSON(t, handler, "POST", "/api/ide/ai-edit",
		`{"path":"index.html","selection":"<h1>Ola</h1>","instruction":"deixe azul","full":false}`)
	if out["ok"] != false || out["error"] == "" {
		t.Fatalf("ai-edit sem modelo deveria falhar: %v", out)
	}

	// Com modelo mock: proposed vem do modelo, arquivo não muda.
	mock := mockProvider(t, "```html\n<h1 style=\"color:blue\">Ola</h1>\n```")
	defer mock.Close()
	s.cfg.Providers = map[string]ProviderCfg{
		"custom": {BaseURL: mock.URL + "/v1", Model: "mock"},
	}
	out = doJSON(t, handler, "POST", "/api/ide/ai-edit",
		`{"path":"index.html","selection":"<h1>Ola</h1>","instruction":"deixe azul","full":false}`)
	if out["ok"] != true || out["proposed"] != `<h1 style="color:blue">Ola</h1>` {
		t.Fatalf("ai-edit inesperado: %v", out)
	}
	data, _ := os.ReadFile(filepath.Join(project, "index.html"))
	if strings.Contains(string(data), "blue") {
		t.Fatalf("ai-edit não pode gravar o arquivo")
	}

	out = doJSON(t, handler, "POST", "/api/ide/design-edit",
		`{"path":"index.html","element":"h1 texto Ola","instruction":"deixe azul"}`)
	if out["ok"] != true || out["path"] != "index.html" {
		t.Fatalf("design-edit inesperado: %v", out)
	}
}

func TestBrowserParseAndTool(t *testing.T) {
	page := parseBrowserPage("https://exemplo.com/pagina", `
		<html><head><title>Minha Pagina</title><style>h1{}</style></head>
		<body><h1>Ola</h1><script>alert(1)</script>
		<a href="/outra">Outra pagina</a>
		<a href="https://outro.com/x">Externo</a>
		<a href="#ancora">Ancora</a>
		<a href="javascript:void(0)">Nao</a>
		</body></html>`)
	if page.Title != "Minha Pagina" {
		t.Fatalf("title = %q", page.Title)
	}
	if !strings.Contains(page.Text, "Ola") || strings.Contains(page.Text, "alert") {
		t.Fatalf("text inesperado: %q", page.Text)
	}
	if len(page.Links) != 2 || page.Links[0].Href != "https://exemplo.com/outra" {
		t.Fatalf("links inesperados: %+v", page.Links)
	}

	// Ferramenta: negada não busca; aprovada mas rede local é bloqueada.
	denied := runBrowserTool(defaultConfig(),
		map[string]any{"url": "https://exemplo.com"},
		func(req ApprovalRequest) bool {
			if req.Kind != "browser" || req.Title != "Abrir no navegador do agente" || !req.Inside {
				t.Fatalf("ApprovalRequest inesperado: %+v", req)
			}
			return false
		})
	if !strings.Contains(denied, "negou") {
		t.Fatalf("negado deveria dizer que negou: %q", denied)
	}
	blocked := runBrowserTool(defaultConfig(),
		map[string]any{"url": "http://127.0.0.1:8080/admin"},
		func(req ApprovalRequest) bool { return true })
	if !strings.Contains(blocked, "bloqueado") {
		t.Fatalf("rede local deveria ser bloqueada: %q", blocked)
	}
	if def := browserToolDef(); def.Function.Name != "browser_open" {
		t.Fatalf("browserToolDef name = %q", def.Function.Name)
	}
}

func TestBrowserStateEmpty(t *testing.T) {
	// Garante estado limpo independente da ordem dos testes.
	browserMu.Lock()
	browserCurrent = nil
	browserMu.Unlock()
	_, handler, _ := setupWorkspaceTest(t)
	out := doJSON(t, handler, "GET", "/api/browser/state", "")
	if out["ok"] != false {
		t.Fatalf("state vazio deveria ser ok:false: %v", out)
	}
	bad := doJSON(t, handler, "POST", "/api/browser/open", `{"url":"http://localhost:9999"}`)
	if bad["ok"] != false {
		t.Fatalf("open em localhost deveria ser bloqueado: %v", bad)
	}
}
