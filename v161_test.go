package main

// v1.6.1 Fábrica de Shorts com agentes externos: catálogo
// (Claude/Codex/OpenCode/Gemini/Aider/Muse), detecção real,
// agente falso/mock no pipeline completo, aprovação antes do
// comando, fallback declarado, cancelar e rotas.

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const fabAgenteFalsoScript = `#!/bin/sh
if [ "$1" = "--version" ]; then echo "agente-falso 1.2.3"; exit 0; fi
prompt="$*"
case "$prompt" in
  *conectado*) echo "conectado" ;;
  *"Melhore esta ideia"*) echo "o elevador proibido que só aparece à meia-noite" ;;
  *"Liste de 4 a 6 cenas"*) printf "rua escura\nporta do elevador\ncorredor sem fim\nrelógio parado\namanhecer\n" ;;
  *"JSON válido"*) echo '{"titulo":"O elevador proibido 😱 #shorts","descricao":"Não entre à meia-noite","tags":["terror","shorts","elevador"]}' ;;
  *"Revise este roteiro"*) echo "Para tudo. Esse elevador só aparece à meia-noite e ninguém sabe quem chama. Ele entrou, a porta fechou e o andar não existia no prédio. Na gravação, uma voz chamava o nome dele. O problema é que ele morava sozinho. Você entraria?" ;;
  *roteirista*) echo "Isso aconteceu de verdade e ninguém acreditou no começo. Toda noite o elevador parava num andar que não existe. Ele gravou tudo com o celular e ouviu uma voz chamando seu nome. O problema é que ele morava sozinho. E até hoje ninguém explica. Você teria coragem?" ;;
  *) echo "resposta do agente falso com palavras suficientes pra passar em qualquer etapa da fábrica de shorts do nick" ;;
esac
`

func fabAgenteFalso(t *testing.T, s *fabServidor, script string) fabAgentesConfig {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("script falso em sh só roda fora do Windows")
	}
	dir := t.TempDir()
	caminho := filepath.Join(dir, "agente-falso")
	if err := os.WriteFile(caminho, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := fabAgentesConfigPadrao()
	cfg.Personalizados = []fabAgenteCustom{
		{ID: "custom-agente-falso", Nome: "Agente Falso", Comando: caminho, Argumentos: "run {prompt}"},
	}
	cfg.Conectados["custom-agente-falso"] = true
	if err := s.fabSalvarAgentesConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestV161CatalogoAgentes(t *testing.T) {
	if Version != "v1.7.1-beta" {
		t.Fatalf("versão deveria ser v1.7.1-beta, veio %s", Version)
	}
	esperados := map[string]string{
		"claude": "claude -p", "codex": "codex exec", "opencode": "opencode run",
		"gemini": "gemini -p", "aider": "aider --message", "muse": "muse exec",
	}
	if len(fabAgentesCatalogo) != len(esperados) {
		t.Fatalf("catálogo com %d agentes", len(fabAgentesCatalogo))
	}
	for _, def := range fabAgentesCatalogo {
		prefixo, ok := esperados[def.ID]
		if !ok {
			t.Errorf("agente inesperado %s", def.ID)
			continue
		}
		exemplo := fabComandoTexto(def, "pedido")
		if !strings.HasPrefix(exemplo, prefixo) {
			t.Errorf("%s comando não-interativo errado: %s", def.ID, exemplo)
		}
		if def.Guia == "" || def.Login == "" || !strings.Contains(def.Login, "nunca pede") {
			t.Errorf("%s sem guia/login honesto: %+v", def.ID, def)
		}
	}
	if len(fabEtapasAgente) != 5 {
		t.Errorf("etapas = %d, esperava 5", len(fabEtapasAgente))
	}
	// detecção real deste ambiente: status sai pra todos, sem inventar
	s := fabTestServidor(t)
	status := s.fabAgentesStatus(fabAgentesConfigPadrao())
	if len(status) != 6 {
		t.Fatalf("status com %d agentes", len(status))
	}
	for _, st := range status {
		if st.Instalado && st.Caminho == "" {
			t.Errorf("%s instalado sem caminho", st.ID)
		}
		if !st.Instalado && st.Versao != "" {
			t.Errorf("%s não instalado com versão inventada %q", st.ID, st.Versao)
		}
		t.Logf("detecção real: %s instalado=%v versao=%q caminho=%s", st.ID, st.Instalado, st.Versao, st.Caminho)
	}
}

func TestV161AgenteFalsoNoPipeline(t *testing.T) {
	t.Setenv("FABRICA_SEM_IA", "1")
	s := fabTestServidor(t)
	cfg := fabAgenteFalso(t, s, fabAgenteFalsoScript)

	// detecção + versão do falso
	st, ok := s.fabAgentePorID(cfg, "custom-agente-falso")
	if !ok || !st.Instalado || !st.Conectado || st.Versao != "agente-falso 1.2.3" {
		t.Fatalf("agente falso mal detectado: %+v", st)
	}

	pedido := fabPedidoShort{Modo: "historinha", Tema: "um elevador estranho", UsarIA: true}
	// sem aprovação: não roda comando nenhum
	if _, err := s.fabMontarPacote(context.Background(), pedido); !errors.Is(err, errFabAgenteAprovacao) {
		t.Fatalf("sem aprovação deveria pedir aprovação, veio %v", err)
	}
	pedido.AprovadoAgentes = true
	pac, err := s.fabMontarPacote(context.Background(), pedido)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pac.Tema, "elevador proibido") {
		t.Errorf("ideia do agente não aplicada: %q", pac.Tema)
	}
	if !strings.Contains(pac.Roteiro, "Para tudo") {
		t.Errorf("revisão do agente não aplicada: %q", pac.Roteiro)
	}
	if len(pac.Cenas) != 5 || pac.Cenas[1] != "porta do elevador" {
		t.Errorf("cenas do agente não aplicadas: %v", pac.Cenas)
	}
	if !strings.Contains(pac.Titulo, "elevador proibido") || len(pac.Tags) != 3 {
		t.Errorf("título/tags do agente não aplicados: %q %v", pac.Titulo, pac.Tags)
	}
	for _, etapa := range []string{"ideia", "roteiro", "cenas", "revisao", "titulo"} {
		if pac.FonteEtapas[etapa] != "agente externo: Agente Falso" {
			t.Errorf("etapa %s fonte = %q", etapa, pac.FonteEtapas[etapa])
		}
	}
	joined := strings.Join(pac.LogAgentes, "\n")
	if !strings.Contains(joined, "comando aprovado por você") || !strings.Contains(joined, "respondeu em") {
		t.Errorf("log dos agentes incompleto:\n%s", joined)
	}
}

func TestV161FallbackDeclarado(t *testing.T) {
	t.Setenv("FABRICA_SEM_IA", "1")
	s := fabTestServidor(t)
	// agente que falha sempre
	cfg := fabAgenteFalso(t, s, "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo falso 0.1; exit 0; fi\necho quebrou >&2\nexit 1\n")
	for etapa := range cfg.Etapas {
		cfg.Etapas[etapa] = "freecode"
	}
	cfg.Etapas["roteiro"] = "custom-agente-falso"
	if err := s.fabSalvarAgentesConfig(cfg); err != nil {
		t.Fatal(err)
	}
	pac, err := s.fabMontarPacote(context.Background(), fabPedidoShort{
		Modo: "cartoon", Tema: "um meteoro no sofá", UsarIA: true, AprovadoAgentes: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if pac.Roteiro == "" || pac.Fonte != "template offline" {
		t.Errorf("fallback deveria cair no template sem travar: %+v", pac)
	}
	if !strings.Contains(pac.FonteEtapas["roteiro"], "falhou") ||
		!strings.Contains(pac.FonteEtapas["roteiro"], "Infinity/free") {
		t.Errorf("troca não declarada: %q", pac.FonteEtapas["roteiro"])
	}
	if !strings.Contains(strings.Join(pac.LogAgentes, "\n"), "troca declarada") {
		t.Errorf("log sem troca declarada: %v", pac.LogAgentes)
	}

	// agente escolhido mas não conectado/instalado: sem aprovação, com motivo
	cfg2 := fabAgentesConfigPadrao()
	cfg2.Etapas["roteiro"] = "claude"
	if err := s.fabSalvarAgentesConfig(cfg2); err != nil {
		t.Fatal(err)
	}
	pac2, err := s.fabMontarPacote(context.Background(), fabPedidoShort{
		Modo: "cartoon", Tema: "um meteoro no sofá", UsarIA: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(pac2.FonteEtapas["roteiro"], "Claude Code") ||
		!strings.Contains(pac2.FonteEtapas["roteiro"], "Infinity/free") {
		t.Errorf("motivo do fallback ausente: %q", pac2.FonteEtapas["roteiro"])
	}
}

func TestV161CancelarETestar(t *testing.T) {
	s := fabTestServidor(t)
	cfg := fabAgenteFalso(t, s, "#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then echo falso 0.1; exit 0; fi\nsleep 30\necho tarde demais\n")
	st, _ := s.fabAgentePorID(cfg, "custom-agente-falso")
	run := s.fabIniciarRunAgente(st, "teste", "demora aí", 60)
	time.Sleep(200 * time.Millisecond)
	s.agentesMu.Lock()
	cancel := s.agenteRuns[run.ID].cancel
	s.agentesMu.Unlock()
	cancel()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		runs := s.fabListarRunsAgente()
		if len(runs) == 1 && runs[0].Status == "cancelado" {
			if !strings.Contains(strings.Join(runs[0].Log, "\n"), "cancelado") {
				t.Errorf("log sem cancelamento: %v", runs[0].Log)
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("run não cancelou: %+v", s.fabListarRunsAgente())
}

func TestV161RotasAgentes(t *testing.T) {
	h := v15TestHandler(t)
	get := func(path string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec.Code, rec.Body.String()
	}
	post := func(path, body string) (int, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
	if code, body := get("/api/fabrica/agentes"); code != 200 ||
		!strings.Contains(body, "Claude Code") || !strings.Contains(body, "Codex") ||
		!strings.Contains(body, "Muse Code") || !strings.Contains(body, "nunca pede") {
		t.Errorf("agentes: %d %s", code, body)
	}
	// testar sem aprovação: 428 com comando exato (codex pode não existir aqui;
	// usa personalizado apontando pra um comando real do sistema)
	if runtime.GOOS != "windows" {
		if code, body := post("/api/fabrica/agentes/personalizado",
			`{"nome":"Eco Teste","comando":"echo","argumentos":"{prompt}"}`); code != 200 {
			t.Fatalf("personalizado: %d %s", code, body)
		}
		if code, body := post("/api/fabrica/agentes/testar", `{"id":"custom-eco-teste"}`); code != 428 ||
			!strings.Contains(body, "precisaAprovacao") {
			t.Errorf("testar sem aprovação deveria ser 428: %d %s", code, body)
		}
		if code, body := post("/api/fabrica/agentes/conectar",
			`{"id":"custom-eco-teste","conectado":true}`); code != 200 {
			t.Errorf("conectar eco: %d %s", code, body)
		}
		if code, body := post("/api/fabrica/agentes/testar",
			`{"id":"custom-eco-teste","aprovado":true}`); code != 200 || !strings.Contains(body, "rodando") {
			t.Errorf("testar aprovado: %d %s", code, body)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			code, body := get("/api/fabrica/agentes/runs")
			if code == 200 && strings.Contains(body, `"status":"pronto"`) &&
				strings.Contains(body, "conectado") {
				break
			}
			if time.Now().After(deadline) {
				t.Fatalf("run do eco não terminou: %d %s", code, body)
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	if code, _ := post("/api/fabrica/agentes/conectar", `{"id":"nada","conectado":true}`); code != 404 {
		t.Errorf("conectar inexistente deveria ser 404, veio %d", code)
	}
	if code, body := post("/api/fabrica/agentes/etapas",
		`{"escolhas":{"roteiro":"codex","cenas":"freecode"},"timeoutSeg":120}`); code != 200 ||
		!strings.Contains(body, `"roteiro":"codex"`) {
		t.Errorf("etapas: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/agentes/etapas", `{"escolhas":{"roteiro":"nada"}}`); code != 400 {
		t.Errorf("etapa inválida deveria ser 400, veio %d", code)
	}
	if code, _ := post("/api/fabrica/agentes/personalizado",
		`{"nome":"Ruim","comando":"echo; rm -rf /","argumentos":"{prompt}"}`); code != 400 {
		t.Errorf("comando com shell deveria ser 400, veio %d", code)
	}
	// UI: aba agentes + preto e branco continua valendo
	js, err := os.ReadFile(filepath.Join("web", "v15.js"))
	if err != nil {
		t.Fatal(err)
	}
	for _, trecho := range []string{"Agentes conectados", "/api/fabrica/agentes",
		"aprovadoAgentes", "Testar agente", "Quem faz cada etapa"} {
		if !strings.Contains(string(js), trecho) {
			t.Errorf("v15.js sem %q", trecho)
		}
	}
	app, err := os.ReadFile(filepath.Join("web", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), "/fabrica-agentes") {
		t.Error("app.js sem /fabrica-agentes")
	}
}
