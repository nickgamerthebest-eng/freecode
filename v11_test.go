package main

/* v1.1: loja de MCPs + setup + CLI. Servidor MCP mock local
   (tests/mockmcp-bin, ou node tests/mock-mcp.mjs), requisitos mockados
   via mcpReqChecker, FREECODE_HOME temporário. Nada baixa da rede. */

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func v11MockCommand(t *testing.T) (string, []string) {
	t.Helper()
	wd, _ := os.Getwd()
	bin := filepath.Join(wd, "tests", "mockmcp-bin")
	if st, err := os.Stat(bin); err == nil && st.Mode()&0o111 != 0 {
		return bin, nil
	}
	if _, err := os.Stat(filepath.Join(wd, "tests", "mock-mcp.mjs")); err == nil {
		return "node", []string{filepath.Join(wd, "tests", "mock-mcp.mjs")}
	}
	t.Skip("sem servidor MCP mock (tests/mockmcp-bin ou tests/mock-mcp.mjs)")
	return "", nil
}

func v11TestServer(t *testing.T) (*server, http.Handler) {
	t.Helper()
	home := t.TempDir()
	proj := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	cfg := defaultConfig()
	cfg.ProjectDir = proj
	cfg.SetupDone = true
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	s.remote.load()
	t.Cleanup(func() {
		for _, srv := range s.cfg.MCPServers {
			stopMCPClient(srv.Name)
		}
	})
	return s, s.routes()
}

func v11Post(t *testing.T, h http.Handler, path string, body any) (int, map[string]any, string) {
	t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

func v11Get(t *testing.T, h http.Handler, path string) (int, map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

// mock de requisitos: tudo ok (ou tudo faltando), sem depender da máquina
func v11MockReqs(t *testing.T, ok bool) {
	t.Helper()
	old := mcpReqChecker
	mcpReqChecker = func(id string, cfg *Config, def *mcpCatalogDef) mcpRequirement {
		return mcpRequirement{ID: id, Label: "req " + id, Guia: "guia " + id, OK: ok, Detalhe: "mock"}
	}
	clearMCPReqCache()
	t.Cleanup(func() { mcpReqChecker = old; clearMCPReqCache() })
}

// troca o comando de uma entrada do catálogo pelo mock (restaura no fim)
func v11MockCatalogCommand(t *testing.T, id string) {
	t.Helper()
	cmd, args := v11MockCommand(t)
	def := mcpCatalogByID(id)
	if def == nil {
		// entrada temporária só pro teste
		mcpCatalogDefs = append(mcpCatalogDefs, mcpCatalogDef{
			ID: id, Name: "Mock " + id, Description: "mock", Category: "Teste",
			Command: cmd, Args: args, EnvKeys: []string{"MOCK_TOKEN"},
			Source: "https://example.invalid/mock", ReqIDs: []string{"node18"},
		})
		t.Cleanup(func() {
			stopMCPClient(id)
			mcpCatalogDefs = mcpCatalogDefs[:len(mcpCatalogDefs)-1]
		})
		return
	}
	oldCmd, oldArgs := def.Command, def.Args
	def.Command, def.Args = cmd, args
	t.Cleanup(func() { stopMCPClient(id); def.Command, def.Args = oldCmd, oldArgs })
}

func TestV11CatalogReaGhidraCommands(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão deveria ser v1.7.2-beta, veio %s", Version)
	}
	rea := mcpCatalogByID("rea")
	if rea == nil || rea.Command != "npx" || strings.Join(rea.Args, " ") != "-y rea-agents@latest mcp" {
		t.Fatalf("comando do REA errado: %+v", rea)
	}
	if !rea.SetupChoice || !strings.Contains(rea.Source, "github.com/morluto/rea") {
		t.Fatalf("REA sem setupChoice/fonte: %+v", rea)
	}
	if !strings.Contains(rea.Note, "autorização") {
		t.Fatalf("REA sem nota honesta: %q", rea.Note)
	}
	gh := mcpCatalogByID("ghidra")
	wantArgs := "--from git+https://github.com/LaurieWired/GhidraMCP ghidra-mcp --ghidra-server http://127.0.0.1:8080/"
	if gh == nil || gh.Command != "uvx" || strings.Join(gh.Args, " ") != wantArgs {
		t.Fatalf("comando do GhidraMCP errado: %+v", gh)
	}
	if !gh.SetupChoice {
		t.Fatal("Ghidra deveria ser opção do setup")
	}
	// catálogo completo da loja, todo mundo com fonte declarada
	for _, id := range []string{"rea", "ghidra", "filesystem", "github", "playwright", "chrome-devtools",
		"memory", "sequential-thinking", "fetch", "git", "sqlite", "brave-search", "roblox-studio"} {
		def := mcpCatalogByID(id)
		if def == nil {
			t.Fatalf("catálogo sem %s", id)
		}
		if def.Source == "" || def.Description == "" || def.Category == "" {
			t.Fatalf("entrada %s sem fonte/descrição/categoria", id)
		}
	}
	gh2 := mcpCatalogByID("github")
	if len(gh2.EnvKeys) != 1 || gh2.EnvKeys[0] != "GITHUB_PERSONAL_ACCESS_TOKEN" {
		t.Fatalf("github envKeys: %v", gh2.EnvKeys)
	}
}

func TestV11RequirementVersionParsing(t *testing.T) {
	if !node22OK("v22.23.4") || node22OK("v22.10.0") || !node22OK("v24.22.1") ||
		node22OK("v24.0.0") || !node22OK("v26.12.1") || node22OK("v20.19.0") || !node22OK("v27.0.0") {
		t.Fatal("node22OK errado")
	}
	if javaMajor("openjdk version \"21.0.5\" 2024-10-15") != 21 ||
		javaMajor("java version \"1.8.0_402\"") != 8 ||
		javaMajor("openjdk version \"17.0.9\"") != 17 {
		t.Fatal("javaMajor errado")
	}
}

func TestV11InstallNeedsApprovalThenWorks(t *testing.T) {
	v11MockReqs(t, true)
	v11MockCatalogCommand(t, "mock-loja")
	s, h := v11TestServer(t)

	// sem aprovação: 400 mostrando o comando, nada salvo
	code, out, _ := v11Post(t, h, "/api/v11/mcp/install", map[string]any{"id": "mock-loja"})
	if code != 400 || out["needsApproval"] != true || out["commandLine"] == "" || out["commandLine"] == nil {
		t.Fatalf("install sem aprovação deveria recusar com comando: %d %v", code, out)
	}
	if len(s.cfg.MCPServers) != 0 {
		t.Fatal("install sem aprovação salvou servidor")
	}

	// com aprovação + env secreto: instala, testa e lista tools
	code, out, raw := v11Post(t, h, "/api/v11/mcp/install", map[string]any{
		"id": "mock-loja", "approved": true, "env": map[string]any{"MOCK_TOKEN": "segredo-123"},
	})
	if code != 200 || out["ok"] != true || out["installed"] != true {
		t.Fatalf("install aprovado falhou: %d %v", code, out)
	}
	tools, _ := out["tools"].([]any)
	if len(tools) != 1 || tools[0] != "echo" {
		t.Fatalf("tools do mock: %v", out["tools"])
	}
	if strings.Contains(raw, "segredo-123") {
		t.Fatal("valor de env vazou na resposta do install")
	}
	if len(s.cfg.MCPServers) != 1 || s.cfg.MCPServers[0].Env["MOCK_TOKEN"] != "segredo-123" ||
		!s.cfg.MCPServers[0].Approved || s.cfg.MCPServers[0].CatalogID != "mock-loja" {
		t.Fatalf("cfg salva errada: %+v", s.cfg.MCPServers)
	}
	// persistiu e recarrega igual
	if reloaded := loadConfig(); len(reloaded.MCPServers) != 1 || reloaded.MCPServers[0].Env["MOCK_TOKEN"] != "segredo-123" {
		t.Fatalf("reload perdeu env: %+v", reloaded.MCPServers)
	}
	// clone é cópia de verdade (env não compartilha mapa)
	cp := s.cfg.clone()
	cp.MCPServers[0].Env["MOCK_TOKEN"] = "mudou"
	if s.cfg.MCPServers[0].Env["MOCK_TOKEN"] != "segredo-123" {
		t.Fatal("clone compartilhou o mapa de env")
	}

	// catálogo + publicState: envKeys sim, valor nunca
	_, cat, rawCat := v11Get(t, h, "/api/v11/mcp/catalog")
	if strings.Contains(rawCat, "segredo-123") || !strings.Contains(rawCat, "MOCK_TOKEN") {
		t.Fatal("catálogo vazou ou escondeu envKeys")
	}
	installed, _ := cat["installed"].([]any)
	if len(installed) != 1 {
		t.Fatalf("installed: %v", cat["installed"])
	}
	inst := installed[0].(map[string]any)
	if inst["running"] != true || inst["name"] != "mock-loja" {
		t.Fatalf("status do instalado: %v", inst)
	}
	stateJSON, _ := json.Marshal(s.cfg.publicState())
	if strings.Contains(string(stateJSON), "segredo-123") {
		t.Fatal("publicState vazou valor de env")
	}
	if !strings.Contains(string(stateJSON), `"mcpSetupDone"`) {
		t.Fatal("publicState sem mcpSetupDone")
	}
}

func TestV11InstallMissingRequirementsDoesNotBlock(t *testing.T) {
	v11MockReqs(t, false) // tudo faltando
	v11MockCatalogCommand(t, "mock-sem-req")
	s, h := v11TestServer(t)
	code, out, _ := v11Post(t, h, "/api/v11/mcp/install", map[string]any{"id": "mock-sem-req", "approved": true})
	if code != 200 || out["installed"] != true {
		t.Fatalf("requisito faltando não deveria impedir configurar: %d %v", code, out)
	}
	missing, _ := out["missing"].([]any)
	if len(missing) == 0 {
		t.Fatalf("missing vazio: %v", out)
	}
	if len(s.cfg.MCPServers) != 1 {
		t.Fatal("não configurou com requisito faltando")
	}
}

func TestV11ToggleAndRemove(t *testing.T) {
	v11MockReqs(t, true)
	v11MockCatalogCommand(t, "mock-toggle")
	s, h := v11TestServer(t)
	if code, out, _ := v11Post(t, h, "/api/v11/mcp/install", map[string]any{"id": "mock-toggle", "approved": true}); code != 200 || out["ok"] != true {
		t.Fatalf("install: %d %v", code, out)
	}
	if mcpStatus("mock-toggle")["running"] != true {
		t.Fatal("deveria estar rodando depois do install")
	}
	// desligar mata o processo e sai das ferramentas do agente
	code, out, _ := v11Post(t, h, "/api/v11/mcp/toggle", map[string]any{"name": "mock-toggle", "enabled": false})
	if code != 200 || out["disabled"] != true || out["running"] != false {
		t.Fatalf("toggle off: %d %v", code, out)
	}
	if mcpStatus("mock-toggle")["running"] != false {
		t.Fatal("processo continuou vivo depois do toggle off")
	}
	if defs, _ := mcpToolDefs(s.cfg); len(defs) != 0 {
		t.Fatalf("desativado entrou no agente: %v", defs)
	}
	// religar sem aprovação recusa; com aprovação sobe de novo
	code, out, _ = v11Post(t, h, "/api/v11/mcp/toggle", map[string]any{"name": "mock-toggle", "enabled": true})
	if code != 400 || out["needsApproval"] != true {
		t.Fatalf("toggle on sem aprovação: %d %v", code, out)
	}
	code, out, _ = v11Post(t, h, "/api/v11/mcp/toggle", map[string]any{"name": "mock-toggle", "enabled": true, "approved": true})
	if code != 200 || out["ok"] != true || out["running"] != true {
		t.Fatalf("toggle on aprovado: %d %v", code, out)
	}
	if defs, _ := mcpToolDefs(s.cfg); len(defs) != 1 {
		t.Fatalf("ativado fora do agente: %v", defs)
	}
	// remover mata e limpa a config
	code, out, _ = v11Post(t, h, "/api/v11/mcp/remove", map[string]any{"name": "mock-toggle"})
	if code != 200 || out["removed"] != "mock-toggle" || len(s.cfg.MCPServers) != 0 {
		t.Fatalf("remove: %d %v cfg=%v", code, out, s.cfg.MCPServers)
	}
	if mcpStatus("mock-toggle")["running"] != false {
		t.Fatal("processo vivo depois do remove")
	}
	if code, _, _ := v11Post(t, h, "/api/v11/mcp/remove", map[string]any{"name": "mock-toggle"}); code != 404 {
		t.Fatalf("remove de novo deveria ser 404, veio %d", code)
	}
}

func TestV11TestRouteAdHocAndByName(t *testing.T) {
	cmd, args := v11MockCommand(t)
	s, h := v11TestServer(t)
	s.cfg.MCPServers = []MCPServerCfg{{Name: "mock-nome", Command: cmd, Args: args, Approved: true}}
	t.Cleanup(func() { stopMCPClient("mock-nome") })

	code, out, _ := v11Post(t, h, "/api/v11/mcp/test", map[string]any{"name": "mock-nome"})
	if code != 200 || out["ok"] != true {
		t.Fatalf("test por nome: %d %v", code, out)
	}
	code, out, raw := v11Post(t, h, "/api/v11/mcp/test", map[string]any{
		"command": cmd, "args": args, "env": map[string]any{"X_TOKEN": "nao-vaza"},
	})
	if code != 200 || out["ok"] != true || strings.Contains(raw, "nao-vaza") {
		t.Fatalf("test avulso: %d %v", code, out)
	}
	code, out, _ = v11Post(t, h, "/api/v11/mcp/test", map[string]any{"command": "comando-que-nao-existe-xyz"})
	if code != 200 || out["ok"] != false || out["error"] == "" {
		t.Fatalf("test de comando inexistente: %d %v", code, out)
	}
}

func TestV11ImportPreviewAndApply(t *testing.T) {
	_, h := v11TestServer(t)
	// JSON padrão mcpServers, com env secreto: prévia sem valor, sem salvar
	text := `{"mcpServers":{"meu":{"command":"npx","args":["-y","pacote-mcp"],"env":{"MEU_TOKEN":"segredo-import"}}}}`
	code, out, raw := v11Post(t, h, "/api/v11/mcp/import", map[string]any{"text": text})
	if code != 200 || strings.Contains(raw, "segredo-import") || !strings.Contains(raw, "MEU_TOKEN") {
		t.Fatalf("prévia de import: %d %s", code, raw)
	}
	servers, _ := out["servers"].([]any)
	if len(servers) != 1 || servers[0].(map[string]any)["name"] != "meu" {
		t.Fatalf("prévia servers: %v", out)
	}
	// objeto único e linha de comando com aspas simples
	code, out, _ = v11Post(t, h, "/api/v11/mcp/import", map[string]any{"text": `{"command":"uvx","args":["mcp-server-fetch"]}`})
	if code != 200 {
		t.Fatalf("import objeto único: %d %v", code, out)
	}
	code, out, _ = v11Post(t, h, "/api/v11/mcp/import", map[string]any{"text": "npx -y @modelcontextprotocol/server-filesystem '/pasta com espaco'"})
	if code != 200 {
		t.Fatalf("import linha de comando: %d %v", code, out)
	}
	srv := out["servers"].([]any)[0].(map[string]any)
	if srv["name"] != "filesystem" {
		t.Fatalf("nome derivado: %v", srv)
	}
	// inválidos e perigosos
	for _, bad := range []string{
		`{"mcpServers":`,                   // JSON quebrado
		`{"foo":1}`,                        // sem servidores
		`{"mcpServers":{"x":{"args":[]}}}`, // sem comando
		`{"mcpServers":{"nome ruim!":{"command":"npx"}}}`,
		"npx -y pacote; rm -rf /",    // ; perigoso
		"npx -y pacote && curl evil", // &
		"npx $(curl evil)",           // $()
		"npx `id`",                   // crase
		"npx pacote > /tmp/x",        // >
	} {
		code, out, _ := v11Post(t, h, "/api/v11/mcp/import", map[string]any{"text": bad})
		if code != 400 || out["error"] == "" || out["error"] == nil {
			t.Fatalf("import deveria recusar %q: %d %v", bad, code, out)
		}
	}
	// apply sem aprovação recusa; com aprovação via text preserva env sem devolver
	cmd, args := v11MockCommand(t)
	applyText, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{
		"mock-import": map[string]any{"command": cmd, "args": args, "env": map[string]any{"TOK": "segredo-apply"}},
	}})
	code, out, _ = v11Post(t, h, "/api/v11/mcp/import/apply", map[string]any{"text": string(applyText)})
	if code != 400 || out["needsApproval"] != true {
		t.Fatalf("apply sem aprovação: %d %v", code, out)
	}
	code, out, raw = v11Post(t, h, "/api/v11/mcp/import/apply", map[string]any{"text": string(applyText), "approved": true})
	if code != 200 || out["ok"] != true || strings.Contains(raw, "segredo-apply") {
		t.Fatalf("apply aprovado: %d %s", code, raw)
	}
	t.Cleanup(func() { stopMCPClient("mock-import") })
	if reloaded := loadConfig(); len(reloaded.MCPServers) != 1 || reloaded.MCPServers[0].Env["TOK"] != "segredo-apply" {
		t.Fatalf("env do import não persistiu: %+v", reloaded.MCPServers)
	}
}

func TestV11SetupChoices(t *testing.T) {
	v11MockReqs(t, true)
	v11MockCatalogCommand(t, "rea")
	v11MockCatalogCommand(t, "ghidra")
	v11MockCatalogCommand(t, "mock-extra")

	run := func(choice string, ids []string, approved bool) (*server, int, map[string]any) {
		s, h := v11TestServer(t)
		body := map[string]any{"choice": choice, "approved": approved}
		if ids != nil {
			body["ids"] = ids
		}
		code, out, _ := v11Post(t, h, "/api/v11/setup/mcps", body)
		return s, code, out
	}

	// none: nada instalado, setup marcado
	s, code, out := run("none", nil, true)
	if code != 200 || out["mcpSetupDone"] != true || len(s.cfg.MCPServers) != 0 || !s.cfg.MCPSetupDone {
		t.Fatalf("setup none: %d %v cfg=%+v", code, out, s.cfg.MCPServers)
	}
	if reloaded := loadConfig(); !reloaded.MCPSetupDone {
		t.Fatal("mcpSetupDone não persistiu")
	}
	// rea / ghidra / ambos (+ extra do catálogo)
	for choice, want := range map[string][]string{
		"rea": {"rea"}, "ghidra": {"ghidra"}, "rea+ghidra": {"rea", "ghidra"},
	} {
		s, code, out := run(choice, nil, true)
		if code != 200 || out["ok"] != true {
			t.Fatalf("setup %s: %d %v", choice, code, out)
		}
		results, _ := out["results"].([]any)
		if len(results) != len(want) || len(s.cfg.MCPServers) != len(want) {
			t.Fatalf("setup %s: results=%v cfg=%v", choice, results, s.cfg.MCPServers)
		}
		for i, id := range want {
			r := results[i].(map[string]any)
			if r["id"] != id || r["ok"] != true || r["installed"] != true {
				t.Fatalf("setup %s resultado %d: %v", choice, i, r)
			}
			stopMCPClient(id)
		}
	}
	s, code, out = run("rea", []string{"mock-extra", "rea"}, true) // extra + duplicado
	if code != 200 || len(s.cfg.MCPServers) != 2 {
		t.Fatalf("setup com extra: %d %v cfg=%v", code, out, s.cfg.MCPServers)
	}
	stopMCPClient("rea")
	stopMCPClient("mock-extra")
	// sem aprovação e escolha inválida: recusa sem marcar setup
	s, code, out = run("rea+ghidra", nil, false)
	if code != 400 || out["needsApproval"] != true || s.cfg.MCPSetupDone || len(s.cfg.MCPServers) != 0 {
		t.Fatalf("setup sem aprovação: %d %v", code, out)
	}
	if _, code, _ := run("tudo", nil, true); code != 400 {
		t.Fatalf("setup escolha inválida: %d", code)
	}
	if _, code, _ := run("none", []string{"nao-existe"}, true); code != 400 {
		t.Fatalf("setup id inválido: %d", code)
	}
}

func TestV11ConfigChangeRestartsClient(t *testing.T) {
	cmd, args := v11MockCommand(t)
	v11TestServer(t) // FREECODE_HOME isolado
	a := MCPServerCfg{Name: "mock-restart", Command: cmd, Args: args, Env: map[string]string{"A": "1"}}
	b := MCPServerCfg{Name: "mock-restart", Command: cmd, Args: args, Env: map[string]string{"A": "2"}}
	t.Cleanup(func() { stopMCPClient("mock-restart") })
	c1, err := getMCPClient(a)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := getMCPClient(a)
	if err != nil || c2 != c1 {
		t.Fatalf("mesma cfg deveria reusar: %v", err)
	}
	c3, err := getMCPClient(b)
	if err != nil {
		t.Fatal(err)
	}
	if c3 == c1 {
		t.Fatal("cfg de env mudou mas o processo não reiniciou")
	}
	if c1.alive() {
		t.Fatal("processo antigo continuou vivo após restart")
	}
	// erro de subida fica guardado pro status
	_, err = getMCPClient(MCPServerCfg{Name: "mock-quebrado", Command: "comando-que-nao-existe-xyz"})
	if err == nil || mcpStatus("mock-quebrado")["error"] == "" {
		t.Fatalf("erro não guardado no status: %v %v", err, mcpStatus("mock-quebrado"))
	}
}

func TestV11CLI(t *testing.T) {
	v11MockReqs(t, true)
	v11MockCatalogCommand(t, "mock-cli")
	v11TestServer(t)
	var buf bytes.Buffer
	oldIn, oldOut := mcpCLIIn, mcpCLIOut
	mcpCLIOut = &buf
	t.Cleanup(func() { mcpCLIIn, mcpCLIOut = oldIn, oldOut; stopMCPClient("mock-cli") })

	if code := runMCPCommand([]string{"list"}); code != 0 || !strings.Contains(buf.String(), "rea") ||
		!strings.Contains(buf.String(), "rea-agents@latest") {
		t.Fatalf("cli list: %d\n%s", code, buf.String())
	}
	// add sem --yes e respondendo não: cancela sem instalar
	buf.Reset()
	mcpCLIIn = strings.NewReader("n\n")
	if code := runMCPCommand([]string{"add", "mock-cli"}); code != 0 || !strings.Contains(buf.String(), "Cancelado") {
		t.Fatalf("cli add cancelado: %d\n%s", code, buf.String())
	}
	if len(loadConfig().MCPServers) != 0 {
		t.Fatal("cli add cancelado instalou")
	}
	// add --yes com env: instala e testa
	buf.Reset()
	if code := runMCPCommand([]string{"add", "mock-cli", "--yes", "--env", "MOCK_TOKEN=segredo-cli"}); code != 0 ||
		!strings.Contains(buf.String(), "echo") || strings.Contains(buf.String(), "segredo-cli") {
		t.Fatalf("cli add: %d\n%s", code, buf.String())
	}
	if cfg := loadConfig(); len(cfg.MCPServers) != 1 || cfg.MCPServers[0].Env["MOCK_TOKEN"] != "segredo-cli" {
		t.Fatalf("cli add não salvou: %+v", cfg.MCPServers)
	}
	buf.Reset()
	if code := runMCPCommand([]string{"test", "mock-cli"}); code != 0 || !strings.Contains(buf.String(), "echo") {
		t.Fatalf("cli test: %d\n%s", code, buf.String())
	}
	buf.Reset()
	if code := runMCPCommand([]string{"remove", "mock-cli"}); code != 0 || len(loadConfig().MCPServers) != 0 {
		t.Fatalf("cli remove: %d\n%s", code, buf.String())
	}
	if code := runMCPCommand([]string{"add", "nao-existe", "--yes"}); code != 1 {
		t.Fatalf("cli add id inválido: %d", code)
	}
	if code := runMCPCommand([]string{"qualquer"}); code != 2 {
		t.Fatalf("cli uso inválido: %d", code)
	}
}
