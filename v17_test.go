package main

// v1.7: Melhorar prompt, subagentes paralelos/personalizados,
// Pesquisa 2.0 (paralela + divergências), Modo Code (pasta,
// diagnósticos, autocomplete), FREECODE.md, repo map, hooks com
// aprovação, automações, review arquivo:linha, sessões paralelas.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func v17TestServer(t *testing.T) (*server, string) {
	t.Helper()
	home := t.TempDir()
	proj := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	cfg := defaultConfig()
	cfg.ProjectDir = proj
	cfg.SetupDone = true
	s := &server{cfg: cfg, pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	return s, proj
}

func v17Req(t *testing.T, mux *http.ServeMux, method, path, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestV17VersaoESaude(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão deveria ser v1.7.2-beta, veio %s", Version)
	}
	s, _ := v17TestServer(t)
	mux := http.NewServeMux()
	registerV17Routes(mux, s)
	code, out := v17Req(t, mux, "GET", "/api/v17/saude", "")
	if code != 200 || out["versao"] != "v1.7.2-beta" {
		t.Fatalf("saúde v17: %d %v", code, out)
	}
}

func TestV17MelhorarPromptOfflineEIA(t *testing.T) {
	s, proj := v17TestServer(t)
	_ = os.WriteFile(filepath.Join(proj, "main.go"), []byte("package main\n"), 0o644)
	_ = os.WriteFile(filepath.Join(proj, "FREECODE.md"), []byte("- português simples\n"), 0o644)
	mux := http.NewServeMux()
	registerV17PromptRoutes(mux, s)

	code, out := v17Req(t, mux, "POST", "/api/v17/melhorar",
		`{"texto":"faz um site de receitas","nivel":"detalhado","offline":true}`)
	if code != 200 {
		t.Fatalf("melhorar offline: %d %v", code, out)
	}
	depois, _ := out["depois"].(string)
	for _, parte := range []string{"## Objetivo", "## Contexto do projeto", "## Requisitos",
		"## Restrições", "## Formato de saída", "## Critérios de pronto", "main.go", "FREECODE.md"} {
		if !strings.Contains(depois, parte) {
			t.Errorf("prompt melhorado sem %q:\n%s", parte, depois)
		}
	}
	if out["offline"] != true || !strings.Contains(out["fonte"].(string), "template offline") {
		t.Errorf("fonte offline não declarada: %v", out)
	}
	if out["antes"] != "faz um site de receitas" {
		t.Errorf("antes errado: %v", out["antes"])
	}

	// Fábrica: contexto de Short
	code, out = v17Req(t, mux, "POST", "/api/v17/melhorar",
		`{"texto":"elevador proibido","nivel":"rapido","contexto":"fabrica","offline":true}`)
	if code != 200 || !strings.Contains(out["depois"].(string), "Short vertical") {
		t.Fatalf("melhorar fábrica: %d %v", code, out)
	}

	// IA responde: fonte declarada, sem template
	old := v17MelhorarComIA
	defer func() { v17MelhorarComIA = old }()
	v17MelhorarComIA = func(cfg *Config, ideia, nivel, contexto, ctx string) (string, string) {
		return "## Objetivo\n" + ideia + "\n## Critérios de pronto\n- [ ] feito", "IA de teste"
	}
	code, out = v17Req(t, mux, "POST", "/api/v17/melhorar", `{"texto":"um jogo de corrida"}`)
	if code != 200 || out["offline"] != false || out["fonte"] != "IA de teste" {
		t.Fatalf("melhorar com IA: %d %v", code, out)
	}
	// vazio é erro claro
	if code, _ := v17Req(t, mux, "POST", "/api/v17/melhorar", `{"texto":"  "}`); code != 400 {
		t.Fatalf("ideia vazia deveria dar 400, veio %d", code)
	}
}

func TestV17SubagentesParalelosPersonalizadoCancelar(t *testing.T) {
	s, _ := v17TestServer(t)
	s.cfg.AgentParallel = 2
	mux := http.NewServeMux()
	registerV17SubagentesRoutes(mux, s)

	// personalizado CRUD
	code, out := v17Req(t, mux, "POST", "/api/v17/subagentes/personalizado",
		`{"nome":"Caçador de bugs","instrucao":"só bug de segurança, arquivo:linha","papelBase":"revisor","provider":"groq","model":"modelo-x"}`)
	if code != 200 {
		t.Fatalf("criar personalizado: %d %v", code, out)
	}
	customID := out["agente"].(map[string]any)["id"].(string)

	// execução paralela de verdade (mede concorrência)
	old := v17RunSubFunc
	defer func() { v17RunSubFunc = old }()
	var rodando, maxRodando atomic.Int32
	v17RunSubFunc = func(cfg *Config, st *v17SubRunState, idx int, approve Approver, emit func(AgentEvent)) (string, error) {
		n := rodando.Add(1)
		for {
			m := maxRodando.Load()
			if n <= m || maxRodando.CompareAndSwap(m, n) {
				break
			}
		}
		time.Sleep(120 * time.Millisecond)
		rodando.Add(-1)
		st.mu.Lock()
		nome := st.run.Agentes[idx].Nome
		st.mu.Unlock()
		return "resumo de " + nome, nil
	}
	st, err := v17MontarDelegacao(s.cfg, "tarefa geral", []v17DelegarSpec{
		{Papel: "pesquisar"}, {Papel: "revisar"}, {Papel: "testar"}, {CustomID: customID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(st.run.Agentes) != 4 {
		t.Fatalf("agentes = %d", len(st.run.Agentes))
	}
	// personalizado mantém nome/modelo próprios
	ultimo := st.run.Agentes[3]
	if ultimo.Nome != "Caçador de bugs" || ultimo.Provider != "groq" || ultimo.Model != "modelo-x" {
		t.Errorf("personalizado mal montado: %+v", ultimo)
	}
	sintese := v17ExecutarDelegacao(s.cfg, st, func(ApprovalRequest) bool { return true },
		func(AgentEvent) {})
	if maxRodando.Load() < 2 {
		t.Errorf("não rodou em paralelo (máx simultâneo %d, limite 2)", maxRodando.Load())
	}
	if maxRodando.Load() > 2 {
		t.Errorf("passou do limite configurável: %d", maxRodando.Load())
	}
	snap := st.snapshot()
	if snap.Status != "pronto" || !strings.Contains(sintese, "4 de 4") {
		t.Errorf("síntese: %s / %+v", sintese, snap.Status)
	}
	for _, a := range snap.Agentes {
		if a.Status != "pronto" || a.Resumo == "" {
			t.Errorf("agente sem resumo: %+v", a)
		}
	}
	// espelho no Show/Empresa
	if getCurrentTeam() == nil || len(getCurrentTeam().snapshot().Agents) != 4 {
		t.Errorf("delegação não espelhou no Show")
	}

	// cancelar um agente antes de começar
	st2, _ := v17MontarDelegacao(s.cfg, "outra", []v17DelegarSpec{{Papel: "pesquisar"}, {Papel: "testar"}})
	st2.cancelled[st2.run.Agentes[0].ID] = true
	v17ExecutarDelegacao(s.cfg, st2, func(ApprovalRequest) bool { return true }, func(AgentEvent) {})
	if st2.snapshot().Agentes[0].Status != "cancelado" {
		t.Errorf("cancelar um agente falhou: %+v", st2.snapshot().Agentes[0])
	}

	// limite configurável pela rota
	code, out = v17Req(t, mux, "POST", "/api/v17/subagentes/limite", `{"limite":4}`)
	if code != 200 || out["limiteParalelo"].(float64) != 4 {
		t.Fatalf("limite: %d %v", code, out)
	}
	// papéis novos existem com alias
	for alias, esperado := range map[string]string{
		"pesquisar": "pesquisador", "revisar": "revisor",
		"testar": "testador", "documentar": "documentador"} {
		if rd := roleByID(alias); rd == nil || rd.Role != esperado {
			t.Errorf("alias %s -> %+v, esperava %s", alias, rd, esperado)
		}
	}
	if rd := roleByID("revisor"); rd == nil || rd.Tools == nil {
		t.Errorf("revisor deveria ser só leitura")
	}
}

func TestV17Pesquisa2ParalelaDivergencias(t *testing.T) {
	consultas, maxFontes := v16PlanoPesquisa("tema x", "profundo")
	if maxFontes < 16 || len(consultas) < 8 {
		t.Errorf("profundo 2.0 deveria ter mais fontes/consultas: %d consultas, %d fontes", len(consultas), maxFontes)
	}
	grupos := v17DividirConsultas(consultas, 3)
	total := 0
	for _, g := range grupos {
		total += len(g)
	}
	if len(grupos) != 3 || total != len(consultas) {
		t.Errorf("divisão entre pesquisadores errada: %v", grupos)
	}

	oldSearch, oldFetch := v16SearchFunc, v16FetchFunc
	defer func() { v16SearchFunc, v16FetchFunc = oldSearch, oldFetch }()
	var buscas atomic.Int32
	v16SearchFunc = func(q string) ([]searchResult, string) {
		buscas.Add(1)
		time.Sleep(30 * time.Millisecond)
		return []searchResult{{Title: "Fonte " + q, URL: "https://example.com/" + strings.ReplaceAll(q, " ", "-"),
			Snippet: "trecho"}}, ""
	}
	v16FetchFunc = func(url string) string { return "Fonte: " + url + "\n\ntexto lido" }
	inicio := time.Now()
	fontes, _, pesquisadores := v17PesquisaParalela(func() bool { return false },
		consultas, maxFontes, func(int, string, []v16Pesquisador) {})
	dur := time.Since(inicio)
	if len(pesquisadores) != 3 {
		t.Errorf("pesquisadores = %d", len(pesquisadores))
	}
	if len(fontes) == 0 || buscas.Load() != int32(len(consultas)) {
		t.Errorf("fontes %d buscas %d", len(fontes), buscas.Load())
	}
	// sequencial seria >= 10*30ms=300ms só de busca; paralelo tem que ser bem menos
	if dur > 280*time.Millisecond {
		t.Errorf("pesquisa não paralelizou: %v", dur)
	}

	divs := v17CompararFontes([]v16Fonte{
		{Titulo: "A", URL: "https://a.example", Trecho: "são 10 milhões de usuários, grande vantagem"},
		{Titulo: "B", URL: "https://b.example", Trecho: "são 40 milhões de usuários, mas tem desvantagem e problema"},
	})
	joined := strings.Join(divs, "\n")
	if !strings.Contains(joined, "https://a.example") || !strings.Contains(joined, "https://b.example") {
		t.Errorf("divergência sem as duas fontes clicáveis: %s", joined)
	}
	if !strings.Contains(joined, "discordam") && !strings.Contains(joined, "diferentes") &&
		!strings.Contains(joined, "opostas") {
		t.Errorf("divergência não declarada: %s", joined)
	}
}

func TestV17ProjetoPastaRegrasRepoMap(t *testing.T) {
	s, proj := v17TestServer(t)
	outro := t.TempDir()
	_ = os.WriteFile(filepath.Join(outro, "app.js"), []byte("function ola(){ return 1 }\n"), 0o644)
	mux := http.NewServeMux()
	registerV17ProjetoRoutes(mux, s)

	code, out := v17Req(t, mux, "POST", "/api/v17/projeto/escolher",
		`{"caminho":`+jsonStr(outro)+`}`)
	if code != 200 || s.cfg.projectDir() != outro {
		t.Fatalf("trocar pasta: %d %v (cfg=%s)", code, out, s.cfg.projectDir())
	}
	if len(v17RecentesLoad()) == 0 || v17RecentesLoad()[0] != outro {
		t.Errorf("recentes não guardou a pasta nova")
	}
	if code, _ := v17Req(t, mux, "POST", "/api/v17/projeto/escolher",
		`{"caminho":"/pasta/que/nao/existe-xyz"}`); code != 400 {
		t.Errorf("pasta inexistente deveria dar 400, veio %d", code)
	}
	_ = proj

	// FREECODE.md editor + leitura automática
	code, out = v17Req(t, mux, "POST", "/api/v17/regras",
		`{"conteudo":"# Regras\n- sempre testar\n"}`)
	if code != 200 {
		t.Fatalf("salvar regras: %d %v", code, out)
	}
	nomes, texto := projectRules(outro)
	if len(nomes) != 1 || !strings.Contains(texto, "sempre testar") {
		t.Errorf("FREECODE.md não lido automaticamente: %v %q", nomes, texto)
	}
	if !strings.Contains(systemPrompt(s.cfg, effortByID("low"), ""), "sempre testar") {
		t.Errorf("regra não entrou no systemPrompt")
	}

	// repo map
	rm := v17GerarRepoMap(s.cfg)
	if rm.Arquivos < 2 || rm.Linguagens["JavaScript"] != 1 ||
		!strings.Contains(rm.Markdown, "app.js") || !strings.Contains(rm.Markdown, "ola") {
		t.Errorf("repo map incompleto: %+v\n%s", rm, rm.Markdown)
	}
}

func jsonStr(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func TestV17HooksAprovacaoBloqueio(t *testing.T) {
	s, proj := v17TestServer(t)
	hooks := []v17Hook{{ID: "h1", Evento: "antes-editar", Nome: "trava",
		Comando: "echo hook-rodou", Ativo: true}}
	if err := v17HooksSave(proj, hooks); err != nil {
		t.Fatal(err)
	}
	// negado bloqueia
	env := &toolEnv{cfg: s.cfg, project: proj, checkpoint: &checkpointSession{},
		approve: func(ApprovalRequest) bool { return false },
		emit:    func(AgentEvent) {}}
	bloqueio, _ := v17HooksGate(env, "antes-editar", "editar x")
	if !strings.Contains(bloqueio, "NEGADO") {
		t.Errorf("hook negado deveria bloquear: %q", bloqueio)
	}
	// aprovado roda
	env.approve = func(ApprovalRequest) bool { return true }
	bloqueio, rel := v17HooksGate(env, "antes-editar", "editar x")
	if bloqueio != "" || !strings.Contains(rel, "passou") {
		t.Errorf("hook aprovado: bloqueio=%q rel=%q", bloqueio, rel)
	}
	// hook que falha bloqueia antes-*
	_ = v17HooksSave(proj, []v17Hook{{ID: "h2", Evento: "antes-testar", Nome: "falha",
		Comando: "exit 3", Ativo: true}})
	bloqueio, _ = v17HooksGate(env, "antes-testar", "go test")
	if !strings.Contains(bloqueio, "FALHOU") {
		t.Errorf("hook que falha deveria bloquear: %q", bloqueio)
	}
	// rota rodar exige aprovação explícita
	mux := http.NewServeMux()
	registerV17HooksRoutes(mux, s)
	if code, _ := v17Req(t, mux, "POST", "/api/v17/hooks/rodar", `{"id":"h2"}`); code != 403 {
		t.Errorf("rodar hook sem aprovação deveria dar 403, veio %d", code)
	}
	if !v17EhComandoTeste("go test ./...") || v17EhComandoTeste("echo oi") {
		t.Errorf("detecção de comando de teste errada")
	}
}

func TestV17AutomacoesGatilhos(t *testing.T) {
	s, proj := v17TestServer(t)
	oldMissao := v17CriarMissaoFunc
	defer func() { v17CriarMissaoFunc = oldMissao }()
	criadas := []string{}
	v17CriarMissaoFunc = func(titulo, missao string) (string, string) {
		criadas = append(criadas, titulo)
		return "missao-teste", ""
	}
	arquivo := filepath.Join(proj, "vigia.txt")
	_ = os.WriteFile(arquivo, []byte("v1"), 0o644)
	st := v17AutomacoesStore{Automacoes: []v17Automacao{
		{ID: "a-hora", Nome: "manhã", Gatilho: "horario", Horario: "09:30",
			AcaoTipo: "prompt", Acao: "resuma o projeto", Ativa: true, Projeto: proj},
		{ID: "a-arq", Nome: "vigia", Gatilho: "arquivo", Caminho: "vigia.txt",
			AcaoTipo: "prompt", Acao: "arquivo mudou, confira", Ativa: true, Projeto: proj},
		{ID: "a-build", Nome: "build", Gatilho: "build-falhou",
			AcaoTipo: "prompt", Acao: "corrija o build", Ativa: true, Projeto: proj},
	}}
	v17AutomacoesSave(st)
	agora := time.Date(2026, 12, 27, 9, 30, 0, 0, time.Local)
	disparadas := v17AutomacoesTick(s, agora)
	// horário dispara; arquivo só registra a primeira vez
	if len(disparadas) != 1 || disparadas[0] != "a-hora" {
		t.Errorf("tick horário: %v", disparadas)
	}
	// mesmo dia não redispara
	if d := v17AutomacoesTick(s, agora); len(d) != 0 {
		t.Errorf("horário redisparou no mesmo dia: %v", d)
	}
	// arquivo mudou dispara
	time.Sleep(20 * time.Millisecond)
	_ = os.WriteFile(arquivo, []byte("v2 maior"), 0o644)
	_ = os.Chtimes(arquivo, time.Now().Add(time.Second), time.Now().Add(time.Second))
	if d := v17AutomacoesTick(s, agora.Add(time.Hour)); len(d) != 1 || d[0] != "a-arq" {
		t.Errorf("tick arquivo: %v", d)
	}
	// build falhou dispara (e respeita anti-rajada)
	v17AutoServer = s
	v17AutomacoesBuildFalhou(proj, "erro de compilação")
	v17AutomacoesBuildFalhou(proj, "erro de novo")
	joined := strings.Join(criadas, ",")
	if strings.Count(joined, "build") != 1 {
		t.Errorf("build-falhou deveria disparar 1x (anti-rajada): %v", criadas)
	}
	if len(criadas) != 3 {
		t.Errorf("missões criadas: %v", criadas)
	}
	// comando de automação espera aprovação (não roda escondido)
	marcador := filepath.Join(proj, "rodou.txt")
	auto := v17Automacao{ID: "a-cmd", Nome: "cmd", Gatilho: "horario", Horario: "10:00",
		AcaoTipo: "comando", Acao: "touch rodou.txt", Ativa: true, Projeto: proj}
	res := v17DispararAutomacao(s, auto, "teste")
	if !strings.Contains(res, "esperando sua aprovação") {
		t.Errorf("comando deveria esperar aprovação: %q", res)
	}
	if _, err := os.Stat(marcador); err == nil {
		t.Errorf("comando de automação rodou sem aprovação!")
	}
}

func TestV17ReviewArquivoLinha(t *testing.T) {
	diff := "diff --git a/app.js b/app.js\n--- a/app.js\n+++ b/app.js\n@@ -1,2 +1,5 @@\n const x = 1;\n+const apiKey = \"segredo123456\";\n+// TODO arrumar depois\n+console.log(\"debug\");\n+try { f() } catch {}\n"
	achados, arquivos, linhas := v17ReviewLocal(diff)
	if arquivos != 1 || linhas != 4 {
		t.Fatalf("arquivos %d linhas %d", arquivos, linhas)
	}
	porTitulo := map[string]v17Achado{}
	for _, a := range achados {
		porTitulo[a.Titulo] = a
		if a.Arquivo != "app.js" || a.Linha < 2 {
			t.Errorf("achado sem arquivo:linha certo: %+v", a)
		}
	}
	if a, ok := porTitulo["Possível segredo no código"]; !ok || a.Linha != 2 || a.Gravidade != "alta" {
		t.Errorf("segredo não apontado na linha 2: %+v", achados)
	}
	if _, ok := porTitulo["TODO/FIXME novo"]; !ok {
		t.Errorf("TODO não apontado: %+v", achados)
	}
	if _, ok := porTitulo["Erro ignorado"]; !ok {
		t.Errorf("erro ignorado não apontado: %+v", achados)
	}
}

func TestV17SessoesParalelasExportImport(t *testing.T) {
	s, proj := v17TestServer(t)
	mux := http.NewServeMux()
	registerV17SessoesRoutes(mux, s)
	code, out := v17Req(t, mux, "POST", "/api/v17/sessoes/salvar",
		`{"titulo":"Conversa A","mensagens":[{"role":"user","content":"oi A"}]}`)
	if code != 200 {
		t.Fatalf("salvar sessão: %d %v", code, out)
	}
	idA := out["sessao"].(map[string]any)["id"].(string)
	_, outB := v17Req(t, mux, "POST", "/api/v17/sessoes/salvar",
		`{"titulo":"Conversa B","mensagens":[{"role":"user","content":"oi B"}]}`)
	idB := outB["sessao"].(map[string]any)["id"].(string)
	if idA == idB {
		t.Fatal("sessões com mesmo id")
	}
	a, _ := v17SessaoGet(idA)
	b, _ := v17SessaoGet(idB)
	if a.Mensagens[0].Content != "oi A" || b.Mensagens[0].Content != "oi B" {
		t.Errorf("sessões misturaram: %+v %+v", a, b)
	}
	if a.Projeto != proj {
		t.Errorf("sessão sem projeto: %q", a.Projeto)
	}
	// exportar arquivo + importar de volta
	req := httptest.NewRequest("GET", "/api/v17/sessoes/exportar?id="+idA, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("exportar: %d %v", rec.Code, rec.Header())
	}
	var exportado map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &exportado); err != nil {
		t.Fatal(err)
	}
	if exportado["formato"] != "freecode-sessao" {
		t.Errorf("formato exportado errado: %v", exportado["formato"])
	}
	code, out = v17Req(t, mux, "POST", "/api/v17/sessoes/importar", rec.Body.String())
	if code != 200 || !strings.Contains(out["sessao"].(map[string]any)["titulo"].(string), "importada") {
		t.Fatalf("importar: %d %v", code, out)
	}
	if code, _ := v17Req(t, mux, "POST", "/api/v17/sessoes/importar", `{"formato":"outro"}`); code != 400 {
		t.Errorf("importar formato errado deveria dar 400, veio %d", code)
	}
}

func TestV17CodeDiagnosticosAutocomplete(t *testing.T) {
	s, _ := v17TestServer(t)
	// básico declarado: JS com erro de sintaxe
	diags, nota := v17DiagnosticosBasicos(s.cfg, "app.js", "function x( { return }\n")
	achouErro := false
	for _, d := range diags {
		if d.Severity == "erro" {
			achouErro = true
		}
	}
	if !achouErro {
		t.Errorf("diagnóstico básico não achou erro de sintaxe JS: %+v", diags)
	}
	if !strings.Contains(nota, "BÁSICA declarada") {
		t.Errorf("nota sem declarar básico: %q", nota)
	}
	// JSON inválido
	diags, _ = v17DiagnosticosBasicos(s.cfg, "dados.json", "{quebrado")
	if len(diags) == 0 {
		t.Errorf("JSON inválido sem diagnóstico")
	}
	// LSP: sem servidor instalado neste ambiente de teste, erro claro
	if _, _, err := v17DiagnosticosLSP(s.cfg, "main.go", "package main\n"); err != nil {
		t.Logf("LSP indisponível aqui (esperado sem gopls): %v", err)
	} else {
		t.Logf("LSP respondeu de verdade neste ambiente")
	}
	// autocomplete local do próprio código
	sug := v17AutocompleteLocal(s.cfg, "app.js",
		"function calcularTotal() {}\nconst totalFinal = calcular", "calcular")
	achou := false
	for _, x := range sug {
		if x["label"] == "calcularTotal" {
			achou = true
		}
	}
	if !achou {
		t.Errorf("autocomplete local sem calcularTotal: %v", sug)
	}
	// rota autocomplete com limite declarado
	mux := http.NewServeMux()
	registerV17CodeRoutes(mux, s)
	code, out := v17Req(t, mux, "POST", "/api/v17/code/autocomplete",
		`{"path":"app.js","content":"function somarValores(){}\nsomar","cursor":32}`)
	if code != 200 || !strings.Contains(out["limite"].(string), "Tab aceita") {
		t.Fatalf("autocomplete rota: %d %v", code, out)
	}
	// IA na seleção sem trecho = erro claro
	if code, _ := v17Req(t, mux, "POST", "/api/v17/code/ia",
		`{"acao":"explicar","path":"app.js","trecho":""}`); code != 400 {
		t.Errorf("IA sem seleção deveria dar 400, veio %d", code)
	}
	_ = context.Background
}
