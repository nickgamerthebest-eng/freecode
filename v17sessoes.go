package main

/* v1.7 Sessões paralelas sem misturar + compartilhar sessão.
   Cada sessão guarda mensagens, plano, projeto e modelo próprios
   em ~/.freecode/sessoes-v17.json. O /api/chat aceita sessionId:
   o histórico usado/gravado é o daquela sessão, não o global —
   duas conversas rodando não se misturam. Exportar gera um
   arquivo .json (compartilhar) e importar lê de volta, sem
   segredo (só conversa). */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type v17Sessao struct {
	ID           string    `json:"id"`
	Titulo       string    `json:"titulo"`
	Projeto      string    `json:"projeto,omitempty"`
	Provider     string    `json:"provider,omitempty"`
	Model        string    `json:"model,omitempty"`
	Plano        string    `json:"plano,omitempty"`
	Mensagens    []Message `json:"mensagens,omitempty"`
	CriadoEm     int64     `json:"criadoEm"`
	AtualizadoEm int64     `json:"atualizadoEm"`
}

type v17SessoesStore struct {
	Sessoes []v17Sessao `json:"sessoes,omitempty"`
}

var v17SessoesMu sync.Mutex

func v17SessoesPath() string { return filepath.Join(homeDir(), "sessoes-v17.json") }

func v17SessoesLoad() v17SessoesStore {
	var st v17SessoesStore
	studioReadJSON(v17SessoesPath(), &st)
	if st.Sessoes == nil {
		st.Sessoes = []v17Sessao{}
	}
	return st
}

func v17SessoesSave(st v17SessoesStore) {
	if len(st.Sessoes) > 50 {
		st.Sessoes = st.Sessoes[len(st.Sessoes)-50:]
	}
	_ = studioWriteJSON(v17SessoesPath(), st)
}

func v17SessaoGet(id string) (v17Sessao, bool) {
	v17SessoesMu.Lock()
	defer v17SessoesMu.Unlock()
	for _, s := range v17SessoesLoad().Sessoes {
		if s.ID == id {
			return s, true
		}
	}
	return v17Sessao{}, false
}

func v17SessaoSalvar(sessao v17Sessao) v17Sessao {
	v17SessoesMu.Lock()
	defer v17SessoesMu.Unlock()
	st := v17SessoesLoad()
	if sessao.ID == "" {
		sessao.ID = studioNewID("sessao")
		sessao.CriadoEm = time.Now().Unix()
	}
	sessao.AtualizadoEm = time.Now().Unix()
	if strings.TrimSpace(sessao.Titulo) == "" {
		sessao.Titulo = "Conversa"
		for _, m := range sessao.Mensagens {
			if m.Role == "user" && strings.TrimSpace(m.Content) != "" {
				sessao.Titulo = studioTruncate(strings.Join(strings.Fields(m.Content), " "), 60)
				break
			}
		}
	}
	found := false
	for i := range st.Sessoes {
		if st.Sessoes[i].ID == sessao.ID {
			if sessao.CriadoEm == 0 {
				sessao.CriadoEm = st.Sessoes[i].CriadoEm
			}
			st.Sessoes[i] = sessao
			found = true
		}
	}
	if !found {
		st.Sessoes = append(st.Sessoes, sessao)
	}
	v17SessoesSave(st)
	return sessao
}

// v17ExportarSessao monta o arquivo compartilhável (sem segredo).
func v17ExportarSessao(sessao v17Sessao) map[string]any {
	return map[string]any{
		"formato": "freecode-sessao", "versaoFormato": 1, "versaoApp": Version,
		"exportadoEm": time.Now().Format(time.RFC3339),
		"sessao": map[string]any{
			"titulo": sessao.Titulo, "projeto": sessao.Projeto,
			"provider": sessao.Provider, "model": sessao.Model,
			"plano": sessao.Plano, "mensagens": sessao.Mensagens,
		},
		"aviso": "Arquivo de conversa do FreeCode. Não contém chave de API nem senha. Importe em Sessões → Importar.",
	}
}

func registerV17SessoesRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/sessoes", func(w http.ResponseWriter, r *http.Request) {
		v17SessoesMu.Lock()
		sessoes := v17SessoesLoad().Sessoes
		v17SessoesMu.Unlock()
		resumo := []map[string]any{}
		for i := len(sessoes) - 1; i >= 0; i-- {
			sess := sessoes[i]
			resumo = append(resumo, map[string]any{"id": sess.ID, "titulo": sess.Titulo,
				"projeto": sess.Projeto, "provider": sess.Provider, "model": sess.Model,
				"mensagens": len(sess.Mensagens), "atualizadoEm": sess.AtualizadoEm})
		}
		writeJSON(w, map[string]any{"ok": true, "sessoes": resumo,
			"aviso": "Cada sessão tem histórico, plano, projeto e modelo próprios — rodar duas ao mesmo tempo não mistura as conversas."})
	})
	mux.HandleFunc("GET /api/v17/sessoes/obter", func(w http.ResponseWriter, r *http.Request) {
		sessao, ok := v17SessaoGet(r.URL.Query().Get("id"))
		if !ok {
			studioWriteError(w, 404, "Sessão não encontrada.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "sessao": sessao})
	})
	mux.HandleFunc("POST /api/v17/sessoes/salvar", func(w http.ResponseWriter, r *http.Request) {
		var in v17Sessao
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Projeto == "" {
			in.Projeto = s.cfg.projectDir()
		}
		salva := v17SessaoSalvar(in)
		writeJSON(w, map[string]any{"ok": true, "sessao": salva})
	})
	mux.HandleFunc("POST /api/v17/sessoes/apagar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		v17SessoesMu.Lock()
		st := v17SessoesLoad()
		out := []v17Sessao{}
		for _, sess := range st.Sessoes {
			if sess.ID != in.ID {
				out = append(out, sess)
			}
		}
		st.Sessoes = out
		v17SessoesSave(st)
		v17SessoesMu.Unlock()
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /api/v17/sessoes/exportar", func(w http.ResponseWriter, r *http.Request) {
		sessao, ok := v17SessaoGet(r.URL.Query().Get("id"))
		if !ok {
			studioWriteError(w, 404, "Sessão não encontrada.")
			return
		}
		nome := "freecode-sessao-" + v16Slug(sessao.Titulo) + ".json"
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", nome))
		_ = json.NewEncoder(w).Encode(v17ExportarSessao(sessao))
	})
	mux.HandleFunc("POST /api/v17/sessoes/importar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Formato string `json:"formato"`
			Sessao  struct {
				Titulo    string    `json:"titulo"`
				Projeto   string    `json:"projeto"`
				Provider  string    `json:"provider"`
				Model     string    `json:"model"`
				Plano     string    `json:"plano"`
				Mensagens []Message `json:"mensagens"`
			} `json:"sessao"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Formato != "freecode-sessao" {
			studioWriteError(w, 400, "Esse arquivo não é uma sessão exportada do FreeCode (formato freecode-sessao).")
			return
		}
		salva := v17SessaoSalvar(v17Sessao{
			Titulo: in.Sessao.Titulo + " (importada)", Projeto: in.Sessao.Projeto,
			Provider: in.Sessao.Provider, Model: in.Sessao.Model,
			Plano: in.Sessao.Plano, Mensagens: in.Sessao.Mensagens})
		writeJSON(w, map[string]any{"ok": true, "sessao": salva,
			"aviso": "Sessão importada como conversa nova, sem misturar com as suas."})
	})
}
