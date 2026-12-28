package main

/* v1.7 Automações locais: gatilho por horário, arquivo que mudou
   ou build/teste que falhou. A ação é um prompt (vira missão do
   Agente 24h, com aprovações esperando você) ou um comando (só
   roda depois de aprovado na caixa Precisa de você). Nada roda
   escondido: todo disparo fica registrado e comando sem aprovação
   espera. O relógio roda enquanto o FreeCode estiver aberto
   (app ou daemon) — declarado na tela. */

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type v17Automacao struct {
	ID              string `json:"id"`
	Nome            string `json:"nome"`
	Gatilho         string `json:"gatilho"`           // horario|arquivo|build-falhou
	Horario         string `json:"horario,omitempty"` // HH:MM
	Caminho         string `json:"caminho,omitempty"` // arquivo vigiado (relativo ao projeto)
	AcaoTipo        string `json:"acaoTipo"`          // prompt|comando
	Acao            string `json:"acao"`
	Ativa           bool   `json:"ativa"`
	Projeto         string `json:"projeto,omitempty"`
	UltimoDisparo   int64  `json:"ultimoDisparo,omitempty"`
	UltimoResultado string `json:"ultimoResultado,omitempty"`
	// estado interno do gatilho arquivo/horário
}

type v17AutomacoesStore struct {
	Automacoes []v17Automacao `json:"automacoes,omitempty"`
}

var (
	v17AutoMu      sync.Mutex
	v17AutoServer  *server
	v17AutoStarted bool
	// estado em memória dos gatilhos (mtime/dia já disparado)
	v17AutoEstado = map[string]struct {
		mtime int64
		dia   string
	}{}
)

func v17AutomacoesPath() string { return filepath.Join(homeDir(), "automacoes.json") }

func v17AutomacoesLoad() v17AutomacoesStore {
	var st v17AutomacoesStore
	studioReadJSON(v17AutomacoesPath(), &st)
	if st.Automacoes == nil {
		st.Automacoes = []v17Automacao{}
	}
	return st
}

func v17AutomacoesSave(st v17AutomacoesStore) {
	_ = studioWriteJSON(v17AutomacoesPath(), st)
}

func v17EhComandoTeste(cmd string) bool {
	baixo := strings.ToLower(cmd)
	for _, marca := range []string{"go test", "go vet", "go build", "npm test", "npm run build",
		"yarn test", "pytest", "cargo test", "cargo build", "make test", "make build",
		"dotnet test", "dotnet build", "gradle test", "mvn test", "node --check"} {
		if strings.Contains(baixo, marca) {
			return true
		}
	}
	return false
}

// v17DispararAutomacao executa a ação do jeito seguro e registra.
func v17DispararAutomacao(s *server, auto v17Automacao, motivo string) string {
	projeto := auto.Projeto
	if projeto == "" && s != nil {
		projeto = s.cfg.projectDir()
	}
	resultado := ""
	switch auto.AcaoTipo {
	case "comando":
		// Comando de automação NUNCA roda sem aprovação: cai na caixa
		// Precisa de você e só roda quando você aprovar lá.
		item := inboxAdd(inboxItem{Kind: "approval",
			Title:  "Automação \"" + auto.Nome + "\" quer rodar um comando",
			Detail: "Gatilho: " + motivo + "\nComando:\n" + auto.Acao + "\n\n(pasta: " + projeto + ")",
			Source: "task", Status: "pending"})
		go func() {
			deadline := time.Now().Add(24 * time.Hour)
			for time.Now().Before(deadline) {
				for _, it := range inboxList() {
					if it.ID == item.ID && it.Status == "approved" {
						saida, err := v17RodarComandoLocal(context.Background(), projeto, auto.Acao, 300)
						res := "comando rodou após sua aprovação"
						if err != nil {
							res = "comando falhou: " + err.Error()
						}
						v17AutoRegistrar(auto.ID, res+": "+studioTruncate(saida, 500))
						inboxAddSimple("result", "Automação \""+auto.Nome+"\": "+res,
							studioTruncate(saida, 2000), "task", "")
						return
					}
					if it.ID == item.ID && it.Status == "rejected" {
						v17AutoRegistrar(auto.ID, "comando negado por você (não rodou)")
						return
					}
				}
				time.Sleep(2 * time.Second)
			}
			v17AutoRegistrar(auto.ID, "aprovação expirou sem resposta (comando não rodou)")
		}()
		resultado = "comando esperando sua aprovação na caixa Precisa de você"
	default: // prompt → missão do Agente 24h (aprovações esperam você)
		id, aviso := v17CriarMissaoFunc(auto.Nome, auto.Acao+"\n\n(Gatilho da automação: "+motivo+")")
		resultado = "missão criada no Agente 24h (" + id + "); aprovações esperam você"
		if aviso != "" {
			resultado += " — " + aviso
		}
		inboxAddSimple("info", "Automação \""+auto.Nome+"\" disparou",
			motivo+". "+resultado, "task", "")
	}
	v17AutoRegistrar(auto.ID, resultado)
	return resultado
}

func v17AutoRegistrar(id, resultado string) {
	v17AutoMu.Lock()
	defer v17AutoMu.Unlock()
	st := v17AutomacoesLoad()
	for i := range st.Automacoes {
		if st.Automacoes[i].ID == id {
			st.Automacoes[i].UltimoDisparo = time.Now().Unix()
			st.Automacoes[i].UltimoResultado = resultado
		}
	}
	v17AutomacoesSave(st)
}

// v17AutomacoesBuildFalhou: chamado quando teste/build falha no agente/hooks.
func v17AutomacoesBuildFalhou(projeto, saida string) {
	s := v17AutoServer
	st := v17AutomacoesLoad()
	for _, auto := range st.Automacoes {
		if !auto.Ativa || auto.Gatilho != "build-falhou" {
			continue
		}
		if auto.Projeto != "" && auto.Projeto != projeto {
			continue
		}
		// evita rajada: no máximo 1 disparo a cada 5 minutos por automação
		if time.Now().Unix()-auto.UltimoDisparo < 300 {
			continue
		}
		v17DispararAutomacao(s, auto, "build/teste falhou no projeto "+projeto)
	}
}

// v17AutomacoesTick confere horário e arquivo vigiado (testável).
func v17AutomacoesTick(s *server, agora time.Time) []string {
	disparadas := []string{}
	st := v17AutomacoesLoad()
	for _, auto := range st.Automacoes {
		if !auto.Ativa {
			continue
		}
		projeto := auto.Projeto
		if projeto == "" && s != nil {
			projeto = s.cfg.projectDir()
		}
		switch auto.Gatilho {
		case "horario":
			dia := agora.Format("2006-01-02")
			if agora.Format("15:04") == auto.Horario {
				v17AutoMu.Lock()
				estado := v17AutoEstado[auto.ID]
				if estado.dia != dia {
					estado.dia = dia
					v17AutoEstado[auto.ID] = estado
					v17AutoMu.Unlock()
					v17DispararAutomacao(s, auto, "horário "+auto.Horario)
					disparadas = append(disparadas, auto.ID)
				} else {
					v17AutoMu.Unlock()
				}
			}
		case "arquivo":
			caminho := auto.Caminho
			if !filepath.IsAbs(caminho) {
				caminho = filepath.Join(projeto, caminho)
			}
			info, err := os.Stat(caminho)
			if err != nil {
				continue
			}
			mtime := info.ModTime().UnixNano()
			v17AutoMu.Lock()
			estado := v17AutoEstado[auto.ID]
			primeira := estado.mtime == 0
			mudou := !primeira && mtime != estado.mtime
			estado.mtime = mtime
			v17AutoEstado[auto.ID] = estado
			v17AutoMu.Unlock()
			if mudou {
				v17DispararAutomacao(s, auto, "arquivo mudou: "+auto.Caminho)
				disparadas = append(disparadas, auto.ID)
			}
		}
	}
	return disparadas
}

func v17IniciarAutomacoes(s *server) {
	v17AutoMu.Lock()
	v17AutoServer = s
	if v17AutoStarted {
		v17AutoMu.Unlock()
		return
	}
	v17AutoStarted = true
	v17AutoMu.Unlock()
	go func() {
		for {
			time.Sleep(30 * time.Second)
			v17AutomacoesTick(s, time.Now())
		}
	}()
}

func registerV17AutomacoesRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/automacoes", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true,
			"automacoes": v17AutomacoesLoad().Automacoes,
			"aviso":      "Gatilhos: horário (HH:MM), arquivo que mudou, build/teste que falhou. Prompt vira missão do Agente 24h; comando só roda após você aprovar na caixa Precisa de você. O relógio roda com o FreeCode aberto (app ou daemon)."})
	})
	mux.HandleFunc("POST /api/v17/automacoes", func(w http.ResponseWriter, r *http.Request) {
		var in v17Automacao
		if !studioDecode(w, r, &in) {
			return
		}
		in.Nome = strings.TrimSpace(in.Nome)
		in.Acao = strings.TrimSpace(in.Acao)
		if in.Nome == "" || in.Acao == "" {
			studioWriteError(w, 400, "Automação precisa de nome e ação (prompt ou comando).")
			return
		}
		switch in.Gatilho {
		case "horario":
			if len(in.Horario) != 5 || in.Horario[2] != ':' {
				studioWriteError(w, 400, "Horário no formato HH:MM (ex.: 09:30).")
				return
			}
		case "arquivo":
			if strings.TrimSpace(in.Caminho) == "" {
				studioWriteError(w, 400, "Informe o arquivo vigiado (relativo ao projeto).")
				return
			}
		case "build-falhou":
		default:
			studioWriteError(w, 400, "Gatilho inválido: use horario, arquivo ou build-falhou.")
			return
		}
		if in.AcaoTipo != "comando" {
			in.AcaoTipo = "prompt"
		}
		if in.Projeto == "" {
			in.Projeto = s.cfg.projectDir()
		}
		st := v17AutomacoesLoad()
		if in.ID == "" {
			in.ID = studioNewID("auto")
			st.Automacoes = append(st.Automacoes, in)
		} else {
			found := false
			for i := range st.Automacoes {
				if st.Automacoes[i].ID == in.ID {
					in.UltimoDisparo = st.Automacoes[i].UltimoDisparo
					in.UltimoResultado = st.Automacoes[i].UltimoResultado
					st.Automacoes[i] = in
					found = true
				}
			}
			if !found {
				studioWriteError(w, 404, "Automação não encontrada.")
				return
			}
		}
		v17AutomacoesSave(st)
		writeJSON(w, map[string]any{"ok": true, "automacoes": st.Automacoes})
	})
	mux.HandleFunc("POST /api/v17/automacoes/apagar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		st := v17AutomacoesLoad()
		out := []v17Automacao{}
		for _, a := range st.Automacoes {
			if a.ID != in.ID {
				out = append(out, a)
			}
		}
		st.Automacoes = out
		v17AutomacoesSave(st)
		writeJSON(w, map[string]any{"ok": true, "automacoes": out})
	})
	mux.HandleFunc("POST /api/v17/automacoes/testar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		for _, auto := range v17AutomacoesLoad().Automacoes {
			if auto.ID == in.ID {
				res := v17DispararAutomacao(s, auto, "teste manual pelo painel")
				writeJSON(w, map[string]any{"ok": true, "resultado": res,
					"automacoes": v17AutomacoesLoad().Automacoes})
				return
			}
		}
		studioWriteError(w, 404, "Automação não encontrada.")
	})
}

// v17CriarMissaoFunc cria missão do Agente 24h (injetável em teste).
var v17CriarMissaoFunc = func(titulo, missao string) (string, string) {
	m := v16Missao{ID: studioNewID("missao"), Titulo: titulo, Missao: missao,
		Status: "na fila", CriadoEm: time.Now().Unix()}
	v16Agente24Mu.Lock()
	st := v16Agente24Load()
	st.Missoes = append(st.Missoes, m)
	v16Agente24Save(st)
	v16Agente24Mu.Unlock()
	if st2, err := daemonStatus(); err != nil || !st2.Running {
		if err := startDaemon(); err != nil {
			aviso := "missão guardada na fila; roda quando o daemon ligar"
			v16MissaoUpdate(m.ID, func(x *v16Missao) { x.Aviso = aviso })
			return m.ID, aviso
		}
	}
	out, err := daemonRequest(http.MethodPost, "/jobs", map[string]any{
		"title": "Agente 24h: " + titulo, "prompt": missao, "kind": "agente24", "refId": m.ID})
	if err != nil {
		aviso := "missão guardada na fila, daemon não recebeu agora: " + err.Error()
		v16MissaoUpdate(m.ID, func(x *v16Missao) { x.Aviso = aviso })
		return m.ID, aviso
	}
	if job, ok := out["job"].(map[string]any); ok {
		if jid, ok := job["id"].(string); ok {
			v16MissaoUpdate(m.ID, func(x *v16Missao) { x.JobDaemon = jid })
		}
	}
	return m.ID, ""
}
