package main

/* v1.6.0-beta — escolhas do Nick: 1 Memória do projeto, 2 Pesquisa
   profunda, 4 Modo Seguro, 6 Agente 24h e 7 /Game (testar jogo em
   qualquer formato, ideia dele). Interface preto/branco/cinza
   (web/v16.css), APK com abas leves. */

import "net/http"

func registerV16Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v16/saude", func(w http.ResponseWriter, r *http.Request) {
		st, _ := daemonStatus()
		writeJSON(w, map[string]any{"ok": true, "versao": Version,
			"daemonRodando": st.Running,
			"recursos":      []string{"memoria", "pesquisa", "seguro", "agente24", "game"}})
	})
	registerV16MemoriaRoutes(mux, s)
	registerV16PesquisaRoutes(mux, s)
	registerV16SeguroRoutes(mux, s)
	registerV16Agente24Routes(mux, s)
	registerV16GameRoutes(mux, s)

	// Celular pareado: resumo somente-leitura da v1.6 (missões, pesquisas).
	mux.HandleFunc("/api/remote/v16/status", func(w http.ResponseWriter, r *http.Request) {
		if s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		v16Agente24Mu.Lock()
		missoes := v16Agente24Load().Missoes
		v16Agente24Mu.Unlock()
		resumo := []map[string]any{}
		for i := len(missoes) - 1; i >= 0 && len(resumo) < 10; i-- {
			m := missoes[i]
			resumo = append(resumo, map[string]any{"id": m.ID, "titulo": m.Titulo,
				"status": m.Status, "criadoEm": m.CriadoEm, "aviso": m.Aviso})
		}
		st, _ := daemonStatus()
		writeJSON(w, map[string]any{"ok": true, "versao": Version,
			"daemonRodando": st.Running, "missoes": resumo,
			"memorias": len(v16ListarMemorias(s, "", "tudo"))})
	})
}
