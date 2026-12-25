package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// powerTestServer monta server + mux só com as rotas power, HOME e
// projeto temporários (FREECODE_HOME isolado).
func powerTestServer(t *testing.T) (*server, http.Handler, string) {
	t.Helper()
	t.Setenv("FREECODE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg := defaultConfig()
	project := t.TempDir()
	cfg.ProjectDir = project
	s := &server{
		cfg:     cfg,
		pending: map[string]chan bool{},
		hub:     map[chan AgentEvent]bool{},
	}
	mux := http.NewServeMux()
	registerPowerRoutes(mux, s)
	return s, mux, project
}

func powerDo(t *testing.T, h http.Handler, method, path, body string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: resposta não é JSON (%v): %s", method, path, err, rec.Body.String())
	}
	return out
}

func powerWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// cfgSemModelo: nenhum provedor acessível (fallback determinístico).
func cfgSemModelo(project string) *Config {
	cfg := defaultConfig()
	cfg.ProjectDir = project
	cfg.Provider = "custom"
	cfg.Providers["custom"] = ProviderCfg{} // sem base/modelo
	fb := false
	cfg.FallbackEnabled = &fb
	return cfg
}

func TestPowerPaletteAchaArquivoEComando(t *testing.T) {
	_, h, project := powerTestServer(t)
	powerWrite(t, filepath.Join(project, "src", "login.go"), "package src\n")
	powerWrite(t, filepath.Join(project, "README.md"), "# oi\n")
	powerWrite(t, filepath.Join(project, "node_modules", "login-lib.js"), "x")

	out := powerDo(t, h, "GET", "/api/palette?q=login", "")
	items, _ := out["items"].([]any)
	foundFile := false
	for _, raw := range items {
		item, _ := raw.(map[string]any)
		if item["path"] == "src/login.go" {
			foundFile = true
		}
		if strings.Contains(fmt.Sprint(item["path"]), "node_modules") {
			t.Fatalf("paleta não devia listar node_modules: %+v", item)
		}
	}
	if !foundFile {
		t.Fatalf("paleta não achou src/login.go: %+v", out)
	}

	out = powerDo(t, h, "GET", "/api/palette?q=goal", "")
	foundCmd := false
	for _, raw := range out["items"].([]any) {
		item, _ := raw.(map[string]any)
		if item["kind"] == "command" && item["id"] == "goal.start" {
			foundCmd = true
		}
	}
	if !foundCmd {
		t.Fatalf("paleta não achou comando /goal: %+v", out)
	}
}

func powerGitRepo(t *testing.T, project string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não disponível")
	}
	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = project
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "HOME="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	run("config", "user.email", "teste@freecode.local")
	run("config", "user.name", "Teste")
	powerWrite(t, filepath.Join(project, "app.go"), "package main\n\nfunc main() {}\n")
	run("add", ".")
	run("commit", "-qm", "inicial")
}

func TestPowerAtGitETerminal(t *testing.T) {
	s, h, project := powerTestServer(t)
	powerGitRepo(t, project)
	powerWrite(t, filepath.Join(project, "app.go"), "package main\n\nfunc main() { println(\"oi\") }\n")

	expanded, mentions := expandPowerMentions(s.cfg, "olha isso @git e me diz")
	if len(mentions) != 1 || mentions[0] != "git" {
		t.Fatalf("menções = %v", mentions)
	}
	if !strings.Contains(expanded, "app.go") || !strings.Contains(expanded, "println") {
		t.Fatalf("@git devia incluir status+diff:\n%s", expanded)
	}

	clearTerminalOutput()
	expanded, _ = expandPowerMentions(s.cfg, "e o @terminal?")
	if !strings.Contains(expanded, "nenhuma saída de terminal") {
		t.Fatalf("@terminal vazio devia avisar:\n%s", expanded)
	}
	noteTerminalOutput("go test ./...\nok  freecode  0.1s")
	expanded, mentions = expandPowerMentions(s.cfg, "vê o @terminal")
	if !strings.Contains(expanded, "ok  freecode") || len(mentions) != 1 {
		t.Fatalf("@terminal devia incluir a saída:\n%s", expanded)
	}

	// @arquivo comum fica intacto (quem expande é o fluxo antigo)
	expanded, mentions = expandPowerMentions(s.cfg, "lê o @app.go pra mim")
	if len(mentions) != 0 || expanded != "lê o @app.go pra mim" {
		t.Fatalf("@arquivo não devia ser tocado: %q %v", expanded, mentions)
	}

	// @url pra rede local é bloqueada (SSRF) e não engole a menção seguinte
	expanded, mentions = expandPowerMentions(s.cfg, "lê @url http://127.0.0.1:8080/admin e vê o @terminal")
	if len(mentions) != 2 || !strings.Contains(expanded, "bloqueada") || !strings.Contains(expanded, "ok  freecode") {
		t.Fatalf("@url SSRF + @terminal: %v\n%s", mentions, expanded)
	}
	// @conversa resume o histórico passado
	expanded, mentions = expandPowerMentionsWithHistory(s.cfg,
		[]Message{{Role: "user", Content: "cria a tela inicial"}, {Role: "assistant", Content: "criei a tela"}},
		"continua daí @conversa")
	if len(mentions) != 1 || !strings.Contains(expanded, "cria a tela inicial") {
		t.Fatalf("@conversa: %v\n%s", mentions, expanded)
	}

	// rota de preview
	out := powerDo(t, h, "POST", "/api/at/expand", `{"text":"confere @git"}`)
	if out["ok"] != true || !strings.Contains(fmt.Sprint(out["expanded"]), "app.go") {
		t.Fatalf("POST /api/at/expand: %+v", out)
	}
}

func TestPowerVarinhaFallbackDeterministico(t *testing.T) {
	_, h, project := powerTestServer(t)
	// troca o cfg do server por um sem modelo acessível
	s2 := &server{cfg: cfgSemModelo(project), pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerPowerRoutes(mux, s2)
	_ = h
	out := powerDo(t, mux, "POST", "/api/prompt/improve", `{"text":"cria uma tela de login"}`)
	if out["ok"] != true || out["fallback"] != true {
		t.Fatalf("varinha sem modelo devia declarar fallback: %+v", out)
	}
	improved := fmt.Sprint(out["improved"])
	if !strings.Contains(improved, "Objetivo:") || !strings.Contains(improved, "tela de login") ||
		!strings.Contains(improved, "Critério de pronto") {
		t.Fatalf("melhoria determinística incompleta:\n%s", improved)
	}
	if out["original"] != "cria uma tela de login" {
		t.Fatalf("original devia voltar intacto: %+v", out)
	}
}

func TestPowerGrillPerguntasEResposta(t *testing.T) {
	_, _, project := powerTestServer(t)
	s := &server{cfg: cfgSemModelo(project), pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerPowerRoutes(mux, s)

	out := powerDo(t, mux, "POST", "/api/grill", `{"idea":"app de receitas"}`)
	if out["ok"] != true || out["fallback"] != true {
		t.Fatalf("grill sem modelo devia ser template: %+v", out)
	}
	questions, _ := out["questions"].([]any)
	if len(questions) < 4 {
		t.Fatalf("poucas perguntas: %+v", out)
	}
	for _, raw := range questions {
		q, _ := raw.(map[string]any)
		opts, _ := q["options"].([]any)
		if q["question"] == "" || len(opts) < 2 {
			t.Fatalf("pergunta sem opções clicáveis: %+v", q)
		}
	}

	out = powerDo(t, mux, "POST", "/api/grill/answer",
		`{"idea":"app de receitas","answers":[{"id":"escopo","question":"Qual o tamanho?","answer":"Mínima que já funciona (MVP)"},{"id":"plataforma","question":"Onde roda?","answer":"No celular"}]}`)
	prompt := fmt.Sprint(out["prompt"])
	if !strings.Contains(prompt, "app de receitas") || !strings.Contains(prompt, "MVP") ||
		!strings.Contains(prompt, "No celular") {
		t.Fatalf("pedido final não montou as respostas:\n%s", prompt)
	}
}

func TestPowerModoPersiste(t *testing.T) {
	_, h, _ := powerTestServer(t)
	out := powerDo(t, h, "POST", "/api/mode", `{"modo":"pesquisa"}`)
	if out["ok"] != true || out["modo"] != "pesquisa" {
		t.Fatalf("POST /api/mode: %+v", out)
	}
	if currentPowerMode() != "pesquisa" {
		t.Fatalf("modo não persistiu em power.json: %q", currentPowerMode())
	}
	if !strings.Contains(modeInstructionV07("pesquisa"), "PESQUISA") ||
		!strings.Contains(modeInstructionV07("dev"), "DEV") ||
		!strings.Contains(modeInstructionV07("revisao"), "REVISÃO") ||
		modeInstructionV07("banana") != "" {
		t.Fatal("modeInstructionV07 incompleta")
	}
	out = powerDo(t, h, "POST", "/api/mode", `{"modo":"banana"}`)
	if out["ok"] != false {
		t.Fatalf("modo inválido devia recusar: %+v", out)
	}
}

// mockOpenAI devolve sempre a mesma resposta (JSON não-streaming).
func mockOpenAI(t *testing.T, reply string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": reply}},
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func cfgComMock(project, baseURL string) *Config {
	cfg := defaultConfig()
	cfg.ProjectDir = project
	cfg.Provider = "custom"
	cfg.Providers["custom"] = ProviderCfg{BaseURL: baseURL + "/v1", Model: "mock"}
	fb := false
	cfg.FallbackEnabled = &fb
	return cfg
}

func esperaGoal(t *testing.T, h http.Handler, status string) map[string]any {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		out := powerDo(t, h, "GET", "/api/goal/state", "")
		state, _ := out["state"].(map[string]any)
		if state["status"] == status && state["running"] == false {
			return state
		}
		time.Sleep(50 * time.Millisecond)
	}
	out := powerDo(t, h, "GET", "/api/goal/state", "")
	t.Fatalf("goal não chegou em %q: %+v", status, out["state"])
	return nil
}

func TestPowerGoalConcluiETeto(t *testing.T) {
	_, _, project := powerTestServer(t)

	// modelo declara a meta concluída na 1ª rodada
	mock := mockOpenAI(t, "Pronto, fiz tudo e conferi.\n[META CONCLUÍDA]")
	s := &server{cfg: cfgComMock(project, mock.URL), pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerPowerRoutes(mux, s)
	out := powerDo(t, mux, "POST", "/api/goal/start", `{"goal":"deixar o app pronto","maxRounds":3,"maxMinutes":1}`)
	if out["ok"] != true {
		t.Fatalf("goal/start: %+v", out)
	}
	state := esperaGoal(t, mux, "done")
	if state["round"].(float64) != 1 {
		t.Fatalf("devia concluir na rodada 1: %+v", state)
	}

	// modelo nunca conclui: bate no teto de rodadas
	mock2 := mockOpenAI(t, "ainda estou trabalhando nisso")
	s2 := &server{cfg: cfgComMock(project, mock2.URL), pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux2 := http.NewServeMux()
	registerPowerRoutes(mux2, s2)
	out = powerDo(t, mux2, "POST", "/api/goal/start", `{"goal":"meta impossível","maxRounds":2,"maxMinutes":1}`)
	if out["ok"] != true {
		t.Fatalf("goal/start 2: %+v", out)
	}
	state = esperaGoal(t, mux2, "limit")
	if state["round"].(float64) != 2 {
		t.Fatalf("devia parar no teto de 2 rodadas: %+v", state)
	}
}

func TestPowerMemoriaSemanticaSinonimo(t *testing.T) {
	_, h, project := powerTestServer(t)
	if _, err := addMemoryNote(project, "Login e autenticação",
		"O login usa autenticação com token JWT e expira em 7 dias.", []string{"auth"}, "manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := addMemoryNote(project, "Cores do tema",
		"O tema escuro usa fundo preto e detalhes roxos.", []string{"visual"}, "manual"); err != nil {
		t.Fatal(err)
	}
	// "entrar na conta" não tem nenhuma palavra igual à nota de login:
	// só acha pelos sinônimos PT embutidos.
	results := semanticSearchMemory(project, "entrar na conta", 5)
	if len(results) == 0 {
		t.Fatal("busca semântica não achou nada por sinônimo")
	}
	if results[0].Note.Title != "Login e autenticação" {
		t.Fatalf("primeiro resultado devia ser a nota de login: %+v", results[0].Note)
	}
	out := powerDo(t, h, "GET", "/api/memory/semantic?q=entrar+na+conta", "")
	if out["ok"] != true || !strings.Contains(fmt.Sprint(out["technique"]), "TF-IDF") {
		t.Fatalf("rota semântica devia declarar a técnica: %+v", out)
	}
}

func TestPowerCodemapGo(t *testing.T) {
	_, h, project := powerTestServer(t)
	powerWrite(t, filepath.Join(project, "go.mod"), "module example.com/proj\n\ngo 1.24\n")
	powerWrite(t, filepath.Join(project, "main.go"),
		"package main\n\nimport \"example.com/proj/util\"\n\nfunc main() { util.Oi() }\n")
	powerWrite(t, filepath.Join(project, "util", "util.go"),
		"package util\n\nfunc Oi() {}\n")
	powerWrite(t, filepath.Join(project, "web", "app.js"),
		"import { x } from './lib.js'\nconsole.log(x)\n")
	powerWrite(t, filepath.Join(project, "web", "lib.js"), "export const x = 1\n")

	out := powerDo(t, h, "GET", "/api/codemap", "")
	if out["ok"] != true {
		t.Fatalf("codemap: %+v", out)
	}
	edges, _ := out["edges"].([]any)
	foundGo, foundJS := false, false
	for _, raw := range edges {
		e, _ := raw.(map[string]any)
		if e["from"] == "main.go" && e["to"] == "util/util.go" {
			foundGo = true
		}
		if e["from"] == "web/app.js" && e["to"] == "web/lib.js" {
			foundJS = true
		}
	}
	if !foundGo || !foundJS {
		t.Fatalf("arestas esperadas não achadas: %+v", edges)
	}
	summary, _ := out["summary"].(map[string]any)
	if summary["files"].(float64) < 4 {
		t.Fatalf("summary incompleto: %+v", summary)
	}
}

func TestPowerRecorderGeraRascunho(t *testing.T) {
	_, h, _ := powerTestServer(t)
	out := powerDo(t, h, "POST", "/api/recorder/save",
		`{"name":"Baixar relatório","steps":[
			{"type":"navigate","url":"https://exemplo.com/painel"},
			{"type":"click","selector":"#btn-relatorio","text":"Relatórios"},
			{"type":"type","selector":"input[name=password]","value":"segredo123"}
		]}`)
	if out["ok"] != true || out["enabled"] != false || out["reviewRequired"] != true {
		t.Fatalf("recorder/save devia gerar rascunho desativado: %+v", out)
	}
	draft, _ := out["draft"].(map[string]any)
	path := fmt.Sprint(draft["path"])
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("SKILL.md não existe em %s: %v", path, err)
	}
	text := string(data)
	if !strings.Contains(text, "enabled: false") || !strings.Contains(text, "source: recorder") ||
		!strings.Contains(text, "#btn-relatorio") {
		t.Fatalf("SKILL.md fora do formato:\n%s", text)
	}
	if strings.Contains(text, "segredo123") {
		t.Fatal("valor de campo de senha nunca pode ir pra skill gravada")
	}
	out = powerDo(t, h, "GET", "/api/recorder/list", "")
	drafts, _ := out["drafts"].([]any)
	if len(drafts) != 1 {
		t.Fatalf("recorder/list devia listar 1 rascunho: %+v", out)
	}
}

func TestPowerStripAdsEPolicy(t *testing.T) {
	_, h, _ := powerTestServer(t)
	html := `<html><body>
		<script src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"></script>
		<iframe src="https://doubleclick.net/ads"></iframe>
		<a href="https://taboola.com/click">anúncio</a>
		<p>conteúdo de verdade</p>
		<a href="https://exemplo.com/artigo">artigo</a>
		<script src="https://exemplo.com/app.js"></script>
	</body></html>`
	clean, removed := stripAds(html)
	if removed != 3 {
		t.Fatalf("stripAds removeu %d, esperado 3:\n%s", removed, clean)
	}
	if strings.Contains(clean, "googlesyndication") || strings.Contains(clean, "doubleclick") ||
		!strings.Contains(clean, "conteúdo de verdade") || !strings.Contains(clean, "exemplo.com/artigo") {
		t.Fatalf("stripAds limpou errado:\n%s", clean)
	}
	if ok, _ := browserDomainAllowed("https://doubleclick.net/x"); ok {
		t.Fatal("domínio de anúncio conhecido devia ser bloqueado")
	}
	// usuário bloqueia um domínio e libera um da lista embutida
	out := powerDo(t, h, "POST", "/api/browser/policy",
		`{"allow":["taboola.com"],"block":["exemplo.com"]}`)
	if out["ok"] != true {
		t.Fatalf("POST policy: %+v", out)
	}
	if ok, reason := browserDomainAllowed("https://exemplo.com/artigo"); ok || !strings.Contains(reason, "usuário") {
		t.Fatalf("bloqueio do usuário não valeu: %v %q", ok, reason)
	}
	if ok, _ := browserDomainAllowed("https://taboola.com/click"); !ok {
		t.Fatal("permitido do usuário devia vencer a lista embutida")
	}
	out = powerDo(t, h, "GET", "/api/browser/policy", "")
	if out["ok"] != true || len(out["builtin"].([]any)) == 0 {
		t.Fatalf("GET policy: %+v", out)
	}
}

func TestPowerIsolatedWorktreeIntegra(t *testing.T) {
	_, _, project := powerTestServer(t)
	powerGitRepo(t, project)

	workDir, err := isolatedStart(project)
	if err != nil {
		t.Fatalf("isolatedStart: %v", err)
	}
	meta, ok := loadIsolatedMeta(workDir)
	if !ok || meta.Kind != "worktree" {
		t.Fatalf("repo git devia usar worktree: %+v", meta)
	}
	powerWrite(t, filepath.Join(workDir, "app.go"),
		"package main\n\nfunc main() { println(\"isolado\") }\n")
	powerWrite(t, filepath.Join(workDir, "novo.txt"), "arquivo novo\n")

	diff := isolatedDiff(workDir)
	if !strings.Contains(diff, "app.go") || !strings.Contains(diff, "isolado") {
		t.Fatalf("diff da cópia incompleto:\n%s", diff)
	}
	// original ainda intacto antes de integrar
	if data, _ := os.ReadFile(filepath.Join(project, "app.go")); strings.Contains(string(data), "isolado") {
		t.Fatal("original não podia mudar antes da integração")
	}
	// integração negada não aplica
	if err := isolatedIntegrate(project, workDir, func(ApprovalRequest) bool { return false }); err == nil {
		t.Fatal("integração negada devia dar erro")
	}
	if data, _ := os.ReadFile(filepath.Join(project, "app.go")); strings.Contains(string(data), "isolado") {
		t.Fatal("integração negada não podia aplicar")
	}
	// integração aprovada aplica (e cria checkpoint)
	if err := isolatedIntegrate(project, workDir, func(req ApprovalRequest) bool {
		return req.Kind == "write" && strings.Contains(req.Detail, "app.go")
	}); err != nil {
		t.Fatalf("isolatedIntegrate: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(project, "app.go"))
	if !strings.Contains(string(data), "isolado") {
		t.Fatalf("arquivo real devia ter mudado:\n%s", data)
	}
	if _, err := os.Stat(filepath.Join(project, "novo.txt")); err != nil {
		t.Fatalf("arquivo novo devia ter sido integrado: %v", err)
	}
	if err := isolatedDiscard(workDir); err != nil {
		t.Fatalf("isolatedDiscard: %v", err)
	}
	if _, err := os.Stat(workDir); !os.IsNotExist(err) {
		t.Fatal("cópia devia ter sido descartada")
	}
	// descarte fora da área isolada é recusado
	if err := isolatedDiscard(project); err == nil {
		t.Fatal("descartar pasta fora de ~/.freecode/isolated devia recusar")
	}
}

func TestPowerAndroidSemAdbHonesto(t *testing.T) {
	_, h, _ := powerTestServer(t)
	// PATH vazio: adb some mesmo se a máquina tiver um instalado
	t.Setenv("PATH", t.TempDir())
	out := powerDo(t, h, "GET", "/api/android/devices", "")
	if out["available"] != false {
		t.Fatalf("sem adb devia responder available:false: %+v", out)
	}
	if !strings.Contains(fmt.Sprint(out["reason"]), "adb") {
		t.Fatalf("motivo honesto esperado: %+v", out)
	}
}

func TestPowerVPSDryRunNaoExecuta(t *testing.T) {
	_, h, project := powerTestServer(t)
	powerWrite(t, filepath.Join(project, "index.html"), "<h1>oi</h1>")
	executou := 0
	old := vpsRunner
	vpsRunner = func(name string, args ...string) (string, error) {
		executou++
		return "", nil
	}
	t.Cleanup(func() { vpsRunner = old })

	out := powerDo(t, h, "POST", "/api/vps/deploy",
		`{"host":"servidor.exemplo.com","user":"deploy","port":22,"remoteDir":"/var/www/site","files":["index.html"],"command":"systemctl restart site"}`)
	if out["ok"] != true || out["dryRun"] != true || out["executed"] != false {
		t.Fatalf("sem confirm devia ser dry-run: %+v", out)
	}
	if executou != 0 {
		t.Fatal("dry-run não pode executar ssh/scp")
	}
	plan := fmt.Sprint(out["plan"])
	if !strings.Contains(plan, "scp") || !strings.Contains(plan, "ssh") ||
		!strings.Contains(plan, "deploy@servidor.exemplo.com") {
		t.Fatalf("plano incompleto: %s", plan)
	}
	// destino salvo sem segredo
	out = powerDo(t, h, "GET", "/api/vps/targets", "")
	targets, _ := out["targets"].([]any)
	if len(targets) != 1 {
		t.Fatalf("destino devia estar salvo: %+v", out)
	}
	// senha em texto é rejeitada; host com símbolo também
	out = powerDo(t, h, "POST", "/api/vps/deploy",
		`{"host":"servidor.exemplo.com","user":"deploy","remoteDir":"/var/www/site","command":"ls","password":"1234"}`)
	if out["ok"] != false || !strings.Contains(fmt.Sprint(out["error"]), "senha") {
		t.Fatalf("senha em texto devia ser rejeitada: %+v", out)
	}
	out = powerDo(t, h, "POST", "/api/vps/deploy",
		`{"host":"x.com; rm -rf /","user":"deploy","remoteDir":"/var/www/site","command":"ls"}`)
	if out["ok"] != false {
		t.Fatalf("host com injeção devia ser rejeitado: %+v", out)
	}
	if executou != 0 {
		t.Fatal("validação não pode executar nada")
	}
}
