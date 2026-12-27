package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func v10TestServer(t *testing.T) (*server, string, string) {
	t.Helper()
	home := t.TempDir()
	proj := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	t.Setenv("FREECODE_SPEC_NO_AI", "1")
	if err := os.WriteFile(filepath.Join(proj, "index.html"), []byte("<h1>Oi</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, ".env"), []byte("SEGREDO=1"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	cfg.ProjectDir = proj
	cfg.SetupDone = true
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	s.remote.load()
	return s, home, proj
}

func v10Post(t *testing.T, h http.Handler, path string, body any) (int, map[string]any) {
	t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestV10PublishPreviewExcludesSecrets(t *testing.T) {
	s, _, _ := v10TestServer(t)
	pv := collectPublishFiles(s.cfg.projectDir())
	if !pv.HasIndex || pv.FileCount != 1 {
		t.Fatalf("preview errado: %+v", pv)
	}
	joined := strings.Join(pv.Warnings, " ")
	if !strings.Contains(joined, ".env") {
		t.Fatalf("aviso de segredo ausente: %v", pv.Warnings)
	}
}

func TestV10PublishVercelNetlifyMock(t *testing.T) {
	s, _, _ := v10TestServer(t)
	vercel := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-v" {
			t.Errorf("auth vercel errada: %s", r.Header.Get("Authorization"))
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		files, _ := body["files"].([]any)
		if len(files) != 1 {
			t.Errorf("vercel deveria receber 1 arquivo, veio %d", len(files))
		}
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"url":"meu-site-abc.vercel.app"}`))
	}))
	defer vercel.Close()
	s.cfg.PublishVercelToken = "tok-v"
	s.cfg.PublishVercelBase = vercel.URL
	url, _, err := publishSite(s.cfg, "vercel", "meu-site")
	if err != nil || url != "https://meu-site-abc.vercel.app" {
		t.Fatalf("vercel: url=%s err=%v", url, err)
	}

	netlify := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/sites":
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"id":"site-1","ssl_url":"https://meu-site.netlify.app"}`))
		case strings.HasSuffix(r.URL.Path, "/deploys"):
			if r.Header.Get("Content-Type") != "application/zip" {
				t.Errorf("deploy netlify sem zip: %s", r.Header.Get("Content-Type"))
			}
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"ssl_url":"https://meu-site.netlify.app"}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer netlify.Close()
	s.cfg.PublishNetlifyToken = "tok-n"
	s.cfg.PublishNetlifyBase = netlify.URL
	url, _, err = publishSite(s.cfg, "netlify", "meu-site")
	if err != nil || url != "https://meu-site.netlify.app" {
		t.Fatalf("netlify: url=%s err=%v", url, err)
	}
	if len(loadPublishHistory()) != 2 {
		t.Fatalf("histórico de publicação: %d", len(loadPublishHistory()))
	}
}

func TestV10PublishGitHubPagesMock(t *testing.T) {
	if !gitAvailable() {
		t.Skip("sem git")
	}
	s, _, proj := v10TestServer(t)
	bare := filepath.Join(t.TempDir(), "nick", "meu-site.git")
	if err := os.MkdirAll(filepath.Dir(bare), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatalf("bare: %s %v", out, err)
	}
	t.Setenv("FREECODE_GITHUB_CLONE_BASE", filepath.Dir(filepath.Dir(bare)))
	pagesCalled := false
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "POST" && r.URL.Path == "/user/repos":
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"owner":{"login":"nick"},"html_url":"https://github.com/nick/meu-site"}`))
		case strings.HasSuffix(r.URL.Path, "/pages"):
			pagesCalled = true
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"html_url":"https://nick.github.io/meu-site/"}`))
		default:
			w.WriteHeader(404)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
		}
	}))
	defer gh.Close()
	s.cfg.GitHubToken = "tok-gh"
	s.cfg.GitHubUser = "nick"
	s.cfg.GitHubAPIBase = gh.URL
	url, note, err := publishSite(s.cfg, "github", "meu-site")
	if err != nil {
		t.Fatalf("github pages: %v (%s)", err, note)
	}
	if url != "https://nick.github.io/meu-site/" || !pagesCalled {
		t.Fatalf("url=%s pages=%v", url, pagesCalled)
	}
	if _, err := os.Stat(filepath.Join(proj, ".gitignore")); err != nil {
		t.Fatal(".gitignore de proteção não criado")
	}
	// Republicar atualiza (repo já existe -> 422 simulado pelo mesmo mock 201; push de novo ok).
	if err := os.WriteFile(filepath.Join(proj, "index.html"), []byte("<h1>Oi v2</h1>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := publishSite(s.cfg, "github", "meu-site"); err != nil {
		t.Fatalf("republicar: %v", err)
	}
}

func TestV10PhoneInboxRemote(t *testing.T) {
	s, _, _ := v10TestServer(t)
	// Sessão pareada direto no estado (token conhecido).
	s.remote.sessions = []remoteSession{{ID: "sess1", Device: "Celular do Nick", Hash: hashToken("token-celular")}}
	item := inboxAdd(inboxItem{Kind: "approval", Title: "Escrever index.html", Detail: "Arquivo: index.html", Source: "app", Status: "pending",
		Diff: []DiffLine{{Kind: "add", Text: "<h1>Oi</h1>"}}})
	mux := http.NewServeMux()
	mux.HandleFunc("/api/remote/inbox", s.remoteInbox)
	mux.HandleFunc("/api/remote/inbox/resolve", s.remoteInboxResolve)

	req := httptest.NewRequest("GET", "/api/remote/inbox", nil)
	req.Header.Set("Authorization", "Bearer token-celular")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Escrever index.html") {
		t.Fatalf("inbox remoto: %d %s", rec.Code, rec.Body.String())
	}
	// Sem token: 401.
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/api/remote/inbox", nil))
	if rec.Code != 401 {
		t.Fatalf("sem token deveria ser 401, veio %d", rec.Code)
	}
	// Aprovar pelo celular resolve a pendência.
	code, out := v10Post(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Header.Set("Authorization", "Bearer token-celular")
		mux.ServeHTTP(w, r)
	}), "/api/remote/inbox/resolve", map[string]any{"id": item.ID, "approved": true})
	if code != 200 || out["ok"] != true {
		t.Fatalf("resolve: %d %v", code, out)
	}
	for _, it := range inboxList() {
		if it.ID == item.ID && it.Status != "approved" {
			t.Fatalf("status deveria ser approved, veio %s", it.Status)
		}
	}
}

func TestV10SpecFlow(t *testing.T) {
	s, _, proj := v10TestServer(t)
	h := s.routes()
	code, out := v10Post(t, h, "/api/v10/spec/generate", map[string]any{"idea": "site de receitas da vovó"})
	if code != 200 {
		t.Fatalf("generate: %d %v", code, out)
	}
	if _, err := os.Stat(filepath.Join(proj, "SPEC.md")); err != nil {
		t.Fatal("SPEC.md não salvo no projeto")
	}
	doc := loadSpec(s.cfg)
	if len(doc.Sections) != 6 || doc.Approved {
		t.Fatalf("spec inicial errada: %+v", doc)
	}
	// Executar sem aprovar: bloqueado.
	code, _ = v10Post(t, h, "/api/v10/spec/execute", map[string]any{})
	if code != 400 {
		t.Fatalf("execute sem aprovação deveria ser 400, veio %d", code)
	}
	// Aprova seção por seção.
	for _, sec := range doc.Sections {
		code, _ = v10Post(t, h, "/api/v10/spec/approve", map[string]any{"sectionId": sec.ID, "approved": true})
		if code != 200 {
			t.Fatalf("approve %s: %d", sec.ID, code)
		}
	}
	if !loadSpec(s.cfg).Approved {
		t.Fatal("spec deveria estar aprovada por completo")
	}
	code, out = v10Post(t, h, "/api/v10/spec/execute", map[string]any{})
	if code != 200 || out["prompt"] == nil {
		t.Fatalf("execute aprovado: %d %v", code, out)
	}
	// Checklist via ferramenta do agente.
	msg := runSpecTool(s.cfg, map[string]any{"index": float64(0), "done": true})
	if !strings.Contains(msg, "atualizado") || !loadSpec(s.cfg).Checklist[0].Done {
		t.Fatalf("spec_check: %s", msg)
	}
}

func TestV10BackupSemSegredosECifrado(t *testing.T) {
	s, home, _ := v10TestServer(t)
	s.cfg.PublishVercelToken = "SEGREDO-VERCEL"
	s.cfg.Providers["openrouter"] = ProviderCfg{BaseURL: "https://openrouter.ai/api/v1", APIKey: "SEGREDO-KEY", Model: "openrouter/free", Connected: true}
	if err := s.cfg.save(); err != nil {
		t.Fatal(err)
	}
	h := s.routes()
	inc := map[string]any{"account": true, "projects": true, "memory": true, "config": true, "skills": true, "conversations": true}
	code, out := v10Post(t, h, "/api/v10/backup/export", map[string]any{"include": inc})
	if code != 200 {
		t.Fatalf("export: %d %v", code, out)
	}
	data, err := os.ReadFile(filepath.Join(home, "backups", out["filename"].(string)))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(data, []byte("SEGREDO-VERCEL")) || bytes.Contains(data, []byte("SEGREDO-KEY")) || bytes.Contains(data, []byte("SEGREDO=1")) {
		t.Fatal("backup sem segredos vazou segredo")
	}
	// Prévia + importação com checkpoint.
	b64 := base64.StdEncoding.EncodeToString(data)
	code, out = v10Post(t, h, "/api/v10/backup/preview", map[string]any{"dataBase64": b64})
	if code != 200 {
		t.Fatalf("preview: %d %v", code, out)
	}
	code, out = v10Post(t, h, "/api/v10/backup/import", map[string]any{"dataBase64": b64, "confirm": true})
	if code != 200 || out["checkpoint"] == nil {
		t.Fatalf("import: %d %v", code, out)
	}
	// Com segredos exige senha e cifra.
	code, _ = v10Post(t, h, "/api/v10/backup/export", map[string]any{"include": inc, "includeSecrets": true})
	if code != 400 {
		t.Fatalf("segredo sem senha deveria ser 400, veio %d", code)
	}
	code, out = v10Post(t, h, "/api/v10/backup/export", map[string]any{"include": inc, "includeSecrets": true, "password": "senha-forte"})
	if code != 200 || out["encrypted"] != true {
		t.Fatalf("export cifrado: %d %v", code, out)
	}
	enc, err := os.ReadFile(filepath.Join(home, "backups", out["filename"].(string)))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(enc, []byte("SEGREDO-VERCEL")) {
		t.Fatal("backup cifrado vazou segredo em texto puro")
	}
	encB64 := base64.StdEncoding.EncodeToString(enc)
	code, _ = v10Post(t, h, "/api/v10/backup/preview", map[string]any{"dataBase64": encB64, "password": "errada"})
	if code != 400 {
		t.Fatalf("senha errada deveria ser 400, veio %d", code)
	}
	code, _ = v10Post(t, h, "/api/v10/backup/preview", map[string]any{"dataBase64": encB64, "password": "senha-forte"})
	if code != 200 {
		t.Fatalf("senha certa deveria abrir, veio %d", code)
	}
}

func TestV10VisualAntesDepois(t *testing.T) {
	s, _, proj := v10TestServer(t)
	h := s.routes()
	code, before := v10Post(t, h, "/api/v10/visual/capture", map[string]any{"title": "Página", "phase": "before"})
	if code != 200 {
		t.Fatalf("capture before: %d %v", code, before)
	}
	if err := os.WriteFile(filepath.Join(proj, "index.html"), []byte("<h1>Oi</h1>\n<p>Novo parágrafo</p>\n<p>Mais um</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, after := v10Post(t, h, "/api/v10/visual/capture", map[string]any{"title": "Página", "phase": "after"})
	if code != 200 {
		t.Fatalf("capture after: %d %v", code, after)
	}
	code, cmp := v10Post(t, h, "/api/v10/visual/compare", map[string]any{"beforeId": before["id"], "afterId": after["id"]})
	if code != 200 {
		t.Fatalf("compare: %d %v", code, cmp)
	}
	score, _ := cmp["diffScore"].(float64)
	if score <= 0 || score > 1 {
		t.Fatalf("diffScore fora do esperado: %v", score)
	}
	if len(loadVisualHistory()) != 2 {
		t.Fatalf("histórico visual: %d", len(loadVisualHistory()))
	}
	// Ferramenta do agente.
	if msg := runVisualTool(s.cfg, map[string]any{"title": "Página", "phase": "after"}); !strings.Contains(msg, "Comparação") {
		t.Fatalf("visual_test: %s", msg)
	}
}

func TestV10State(t *testing.T) {
	s, _, _ := v10TestServer(t)
	req := httptest.NewRequest("GET", "/api/v10/state", nil)
	rec := httptest.NewRecorder()
	s.routes().ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("state: %d", rec.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"publish", "phone", "spec", "backup", "visual"} {
		if out[key] == nil {
			t.Fatalf("state sem %s", key)
		}
	}
	if out["version"] != "v1.2.1-beta" {
		t.Fatalf("versão: %v", out["version"])
	}
}
