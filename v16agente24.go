package main

/* v1.6.0-beta — Agente 24h (escolha 6 do Nick).
   Missão longa rodando sozinha em segundo plano via daemon local
   (continua com a janela fechada), fila de missões, pausa/retoma/
   cancela, aviso ao terminar (notificação do sistema + caixa
   "Precisa de você", que sincroniza com o celular pareado),
   relatório final com diff do que mudou no projeto.
   Aprovações NUNCA puladas: AlwaysAllow e "lembrar aprovações" são
   desligados na missão — se precisar permissão, espera o usuário na
   caixa (até 24h). Limite free/cota: se bater, a missão para e avisa
   (status "limite"), sem ficar tentando pra sempre. */

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type v16Missao struct {
	ID        string `json:"id"`
	Titulo    string `json:"titulo"`
	Missao    string `json:"missao"`
	Status    string `json:"status"` // na fila|rodando|pausada|pronta|erro|cancelada|limite
	CriadoEm  int64  `json:"criadoEm"`
	Iniciado  int64  `json:"iniciado,omitempty"`
	Terminado int64  `json:"terminado,omitempty"`
	Resultado string `json:"resultado,omitempty"`
	Diff      string `json:"diff,omitempty"`
	Erro      string `json:"erro,omitempty"`
	Aviso     string `json:"aviso,omitempty"`
	JobDaemon string `json:"jobDaemon,omitempty"`
}

type v16Agente24Store struct {
	Missoes []v16Missao `json:"missoes,omitempty"`
}

var v16Agente24Mu sync.Mutex

func v16Agente24Path() string { return filepath.Join(homeDir(), "agente24.json") }

func v16Agente24Load() v16Agente24Store {
	var st v16Agente24Store
	studioReadJSON(v16Agente24Path(), &st)
	return st
}

func v16Agente24Save(st v16Agente24Store) {
	if len(st.Missoes) > 50 {
		st.Missoes = st.Missoes[len(st.Missoes)-50:]
	}
	_ = studioWriteJSON(v16Agente24Path(), st)
}

func v16MissaoUpdate(id string, fn func(*v16Missao)) {
	v16Agente24Mu.Lock()
	defer v16Agente24Mu.Unlock()
	st := v16Agente24Load()
	for i := range st.Missoes {
		if st.Missoes[i].ID == id {
			fn(&st.Missoes[i])
		}
	}
	v16Agente24Save(st)
}

func v16MissaoGet(id string) (v16Missao, bool) {
	v16Agente24Mu.Lock()
	defer v16Agente24Mu.Unlock()
	for _, m := range v16Agente24Load().Missoes {
		if m.ID == id {
			return m, true
		}
	}
	return v16Missao{}, false
}

func v16MissaoStatus(id string) string {
	m, ok := v16MissaoGet(id)
	if !ok {
		return "cancelada"
	}
	return m.Status
}

/* ---- snapshot/diff do projeto pra relatório final ---- */

type v16ArquivoSnap struct {
	Hash     string
	Conteudo string // só texto pequeno, pra diff
}

func v16SnapshotProjeto(dir string) map[string]v16ArquivoSnap {
	out := map[string]v16ArquivoSnap{}
	skip := map[string]bool{".git": true, "node_modules": true, "dist": true,
		".freecode": true, "pesquisas": true, "vendor": true}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if skip[d.Name()] && path != dir {
				return filepath.SkipDir
			}
			return nil
		}
		if len(out) >= 2000 {
			return filepath.SkipAll
		}
		info, err := d.Info()
		if err != nil || info.Size() > 512<<10 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		sum := sha256.Sum256(data)
		snap := v16ArquivoSnap{Hash: hex.EncodeToString(sum[:])}
		if !strings.ContainsRune(string(data), '\x00') {
			snap.Conteudo = string(data)
		}
		out[rel] = snap
		return nil
	})
	return out
}

func v16DiffSnapshot(antes, depois map[string]v16ArquivoSnap) string {
	var linhas []string
	var nomes []string
	for nome := range depois {
		nomes = append(nomes, nome)
	}
	sort.Strings(nomes)
	for _, nome := range nomes {
		a, existia := antes[nome]
		d := depois[nome]
		if !existia {
			linhas = append(linhas, "+ criado: "+nome)
			continue
		}
		if a.Hash == d.Hash {
			continue
		}
		linhas = append(linhas, "~ alterado: "+nome)
		if a.Conteudo != "" && d.Conteudo != "" {
			linhas = append(linhas, "  "+diffSummary(computeDiff(a.Conteudo, d.Conteudo)))
		}
	}
	for nome := range antes {
		if _, ok := depois[nome]; !ok {
			linhas = append(linhas, "- apagado: "+nome)
		}
	}
	if len(linhas) == 0 {
		return "Nenhum arquivo do projeto mudou durante a missão."
	}
	return studioTruncate(strings.Join(linhas, "\n"), 8000)
}

/* ---- execução da missão (dentro do daemon) ---- */

// Injetável em teste; o real roda o agente com aprovações na caixa.
var v16Agente24RunAgent = func(ctx context.Context, d *daemonRuntime, m v16Missao) (string, error) {
	cfg := d.cfg.clone()
	cfg.AlwaysAllow = false               // aprovação nunca pulada no Agente 24h
	cfg.Permissions = map[string]string{} // nem "lembrar aprovações"
	extra := fmt.Sprintf("Você é o Agente 24h executando a missão longa %q em segundo plano, com a janela do FreeCode possivelmente fechada. Trabalhe até concluir, em passos verificáveis. Aprovações pedidas aqui ESPERAM o usuário na caixa \"Precisa de você\" — nunca tente contornar. Se bater em limite de cota, pare e resuma o que já fez. Termine com relatório curto: o que fez, o que falta, como testar.", m.Titulo)
	if mc := memoryContext(cfg, m.Missao); mc != "" {
		extra += mc
	}
	approve := func(req ApprovalRequest) bool {
		v16MissaoUpdate(m.ID, func(x *v16Missao) {
			x.Aviso = "Esperando sua aprovação na caixa \"Precisa de você\": " + req.Title
		})
		ok := inboxWaitApproval(ctx, d.srv, "agente24", inboxApprovalTimeout, req)
		v16MissaoUpdate(m.ID, func(x *v16Missao) { x.Aviso = "" })
		return ok
	}
	emit := func(ev AgentEvent) {
		switch ev.Type {
		case "token", "done", "plan":
			return
		}
		ev.AgentName = "Agente 24h: " + m.Titulo
		d.srv.broadcast(ev)
	}
	result, _, err := runAgent(cfg, nil, m.Missao, agentOptions{
		Skill: cfg.ActiveSkill, SystemExtra: extra, AgentName: "Agente 24h: " + m.Titulo,
		Cancelled: func() bool {
			return ctx.Err() != nil || v16MissaoStatus(m.ID) == "cancelada"
		},
		WaitIfPaused: func() bool {
			for v16MissaoStatus(m.ID) == "pausada" {
				if ctx.Err() != nil {
					return false
				}
				time.Sleep(2 * time.Second)
			}
			return v16MissaoStatus(m.ID) != "cancelada" && ctx.Err() == nil
		},
	}, approve, emit)
	return result, err
}

// runAgente24Job é chamado pelo daemon (kind "agente24").
func runAgente24Job(ctx context.Context, d *daemonRuntime, job daemonJob) (string, error) {
	m, ok := v16MissaoGet(job.RefID)
	if !ok {
		return "", fmt.Errorf("missão do Agente 24h não encontrada: %s", job.RefID)
	}
	if d.cfg.Mode == "plan" {
		err := fmt.Errorf("modo Plan ativo: o Agente 24h não executa neste modo (troque pra Build e crie a missão de novo)")
		v16MissaoUpdate(m.ID, func(x *v16Missao) { x.Status, x.Erro = "erro", err.Error() })
		return "", err
	}
	antes := v16SnapshotProjeto(d.cfg.projectDir())
	v16MissaoUpdate(m.ID, func(x *v16Missao) {
		if x.Status != "pausada" {
			x.Status = "rodando"
		}
		x.Iniciado = time.Now().Unix()
		x.Aviso = ""
	})
	result, err := v16Agente24RunAgent(ctx, d, m)
	diff := v16DiffSnapshot(antes, v16SnapshotProjeto(d.cfg.projectDir()))
	agora := time.Now().Unix()
	switch {
	case v16MissaoStatus(m.ID) == "cancelada" || ctx.Err() != nil:
		v16MissaoUpdate(m.ID, func(x *v16Missao) {
			x.Status, x.Terminado, x.Diff = "cancelada", agora, diff
		})
		return result, fmt.Errorf("missão cancelada")
	case err != nil && isRateLimitErr(err):
		msg := "Bateu no limite free/cota e parou sozinho (sem ficar tentando). Retome depois que o limite resetar ou conecte outra chave grátis. Detalhe: " + err.Error()
		v16MissaoUpdate(m.ID, func(x *v16Missao) {
			x.Status, x.Terminado, x.Erro, x.Diff, x.Resultado = "limite", agora, msg, diff, studioTruncate(result, 8000)
		})
		inboxAddSimple("error", "Agente 24h pausou por limite: "+m.Titulo, msg, "agente24", "Agente 24h: "+m.Titulo)
		go notifySystem("FreeCode: Agente 24h pausou por limite", m.Titulo)
		return result, err
	case err != nil:
		v16MissaoUpdate(m.ID, func(x *v16Missao) {
			x.Status, x.Terminado, x.Erro, x.Diff = "erro", agora, studioTruncate(err.Error(), 2000), diff
		})
		inboxAddSimple("error", "Agente 24h falhou: "+m.Titulo, studioTruncate(err.Error(), 1000), "agente24", "Agente 24h: "+m.Titulo)
		go notifySystem("FreeCode: Agente 24h falhou", m.Titulo)
		return result, err
	default:
		v16MissaoUpdate(m.ID, func(x *v16Missao) {
			x.Status, x.Terminado = "pronta", agora
			x.Resultado, x.Diff, x.Aviso = studioTruncate(result, 8000), diff, ""
		})
		inboxAddSimple("result", "Agente 24h terminou: "+m.Titulo,
			studioTruncate(strings.Join(strings.Fields(result), " "), 1000)+"\n\nDiff:\n"+studioTruncate(diff, 1500),
			"agente24", "Agente 24h: "+m.Titulo)
		go notifySystem("FreeCode: Agente 24h terminou", m.Titulo)
		// Memória: registra a missão concluída (sem segredo — bloqueado se tiver).
		_, _ = addMemoryNoteKind(d.cfg.projectDir(), "Agente 24h: "+m.Titulo,
			"Missão concluída. "+studioTruncate(strings.Join(strings.Fields(result), " "), 600),
			[]string{"agente24"}, "agente24", "tentativa")
		return result, nil
	}
}

func isRateLimitErr(err error) bool {
	if pe, ok := err.(*ProviderError); ok && pe.Kind == "rate_limit" {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "rate limit") || strings.Contains(s, "429") ||
		strings.Contains(s, "limite de uso") || strings.Contains(s, "quota")
}

/* ---- rotas no app ---- */

func registerV16Agente24Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v16/agente24", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Titulo string `json:"titulo"`
			Missao string `json:"missao"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		missao := strings.TrimSpace(in.Missao)
		if missao == "" {
			studioWriteError(w, 400, "Descreva a missão do Agente 24h.")
			return
		}
		titulo := strings.TrimSpace(in.Titulo)
		if titulo == "" {
			titulo = studioTruncate(strings.Join(strings.Fields(missao), " "), 60)
		}
		m := v16Missao{ID: studioNewID("missao"), Titulo: titulo, Missao: missao,
			Status: "na fila", CriadoEm: time.Now().Unix()}
		v16Agente24Mu.Lock()
		st := v16Agente24Load()
		st.Missoes = append(st.Missoes, m)
		v16Agente24Save(st)
		v16Agente24Mu.Unlock()

		aviso := ""
		if st2, err := daemonStatus(); err != nil || !st2.Running {
			if err := startDaemon(); err != nil {
				aviso = "Missão guardada na fila, mas o daemon não subiu agora (" + err.Error() + "). Ela roda quando o daemon ligar (Configurações → Segundo plano)."
			}
		}
		if aviso == "" {
			out, err := daemonRequest(http.MethodPost, "/jobs", map[string]any{
				"title": "Agente 24h: " + titulo, "prompt": missao, "kind": "agente24", "refId": m.ID})
			if err != nil {
				aviso = "Missão guardada na fila, mas não consegui entregar pro daemon agora: " + err.Error()
			} else if job, ok := out["job"].(map[string]any); ok {
				if jid, ok := job["id"].(string); ok {
					m.JobDaemon = jid
					v16MissaoUpdate(m.ID, func(x *v16Missao) { x.JobDaemon = jid })
				}
			}
		}
		if aviso != "" {
			m.Aviso = aviso
			v16MissaoUpdate(m.ID, func(x *v16Missao) { x.Aviso = aviso })
		}
		writeJSON(w, map[string]any{"ok": true, "id": m.ID, "missao": m, "aviso": aviso})
	})

	mux.HandleFunc("GET /api/v16/agente24", func(w http.ResponseWriter, r *http.Request) {
		v16Agente24Mu.Lock()
		missoes := append([]v16Missao(nil), v16Agente24Load().Missoes...)
		v16Agente24Mu.Unlock()
		sort.Slice(missoes, func(a, b int) bool { return missoes[a].CriadoEm > missoes[b].CriadoEm })
		if missoes == nil {
			missoes = []v16Missao{}
		}
		st, _ := daemonStatus()
		writeJSON(w, map[string]any{"ok": true, "missoes": missoes,
			"daemon": map[string]any{"rodando": st.Running, "pid": st.PID}})
	})

	acao := func(status string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				ID string `json:"id"`
			}
			if !studioDecode(w, r, &in) {
				return
			}
			m, ok := v16MissaoGet(in.ID)
			if !ok {
				studioWriteError(w, 404, "Missão não encontrada.")
				return
			}
			switch status {
			case "pausada":
				if m.Status == "rodando" || m.Status == "na fila" {
					v16MissaoUpdate(in.ID, func(x *v16Missao) { x.Status = "pausada" })
				}
			case "retomar":
				if m.Status == "pausada" || m.Status == "limite" || m.Status == "erro" {
					// Limite/erro: reenfileira no daemon; pausada rodando só destrava.
					reenfileirar := m.Status != "pausada"
					v16MissaoUpdate(in.ID, func(x *v16Missao) {
						x.Status, x.Erro, x.Aviso = "na fila", "", ""
					})
					if reenfileirar {
						if st2, err := daemonStatus(); err != nil || !st2.Running {
							_ = startDaemon()
						}
						_, _ = daemonRequest(http.MethodPost, "/jobs", map[string]any{
							"title": "Agente 24h: " + m.Titulo, "prompt": m.Missao, "kind": "agente24", "refId": m.ID})
					}
				}
			case "cancelada":
				v16MissaoUpdate(in.ID, func(x *v16Missao) { x.Status = "cancelada" })
				if m.JobDaemon != "" {
					_, _ = daemonRequest(http.MethodPost, "/jobs/cancel", map[string]any{"id": m.JobDaemon})
				}
			}
			atual, _ := v16MissaoGet(in.ID)
			writeJSON(w, map[string]any{"ok": true, "missao": atual})
		}
	}
	mux.HandleFunc("POST /api/v16/agente24/pausar", acao("pausada"))
	mux.HandleFunc("POST /api/v16/agente24/retomar", acao("retomar"))
	mux.HandleFunc("POST /api/v16/agente24/cancelar", acao("cancelada"))

	mux.HandleFunc("GET /api/v16/agente24/relatorio", func(w http.ResponseWriter, r *http.Request) {
		m, ok := v16MissaoGet(r.URL.Query().Get("id"))
		if !ok {
			studioWriteError(w, 404, "Missão não encontrada.")
			return
		}
		rel := "# Agente 24h: " + m.Titulo + "\n\nStatus: " + m.Status + "\n\n## Missão\n" + m.Missao
		if m.Resultado != "" {
			rel += "\n\n## Resultado\n" + m.Resultado
		}
		if m.Erro != "" {
			rel += "\n\n## Erro/limite\n" + m.Erro
		}
		if m.Diff != "" {
			rel += "\n\n## Diff (arquivos que mudaram)\n" + m.Diff
		}
		writeJSON(w, map[string]any{"ok": true, "relatorio": rel, "diff": m.Diff, "missao": m})
	})
}
