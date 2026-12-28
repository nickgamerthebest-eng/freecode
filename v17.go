package main

/* v1.7.0-beta — Prompt Enhancer (/melhorar), subagentes de verdade
   (delegar em paralelo + personalizados), Pesquisa profunda 2.0
   (pesquisadores paralelos, divergências, citações clicáveis),
   Modo Code (editor de verdade + escolher pasta do projeto) e os
   gaps: FREECODE.md com editor, repo map, hooks com aprovação,
   automações locais, code review de diff, sessões paralelas +
   exportar, diagnósticos (LSP quando der, básico declarado) e
   autocomplete Tab. Interface preto/branco/cinza (web/v17.css),
   APK com abas leves. Aprovações nunca são puladas pelos
   subagentes/hooks/automações novos. */

import "net/http"

func registerV17Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/saude", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "versao": Version,
			"projeto": s.cfg.projectDir(),
			"recursos": []string{"melhorar", "subagentes", "pesquisa2", "code",
				"regras", "repomap", "hooks", "automacoes", "review",
				"sessoes", "diagnosticos", "autocomplete"}})
	})
	registerV17PromptRoutes(mux, s)
	registerV17SubagentesRoutes(mux, s)
	registerV17ProjetoRoutes(mux, s)
	registerV17HooksRoutes(mux, s)
	registerV17AutomacoesRoutes(mux, s)
	registerV17ReviewRoutes(mux, s)
	registerV17SessoesRoutes(mux, s)
	registerV17CodeRoutes(mux, s)
	v17IniciarAutomacoes(s)

	// Celular pareado: resumo somente-leitura da v1.7.
	mux.HandleFunc("/api/remote/v17/status", func(w http.ResponseWriter, r *http.Request) {
		if s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		runs := v17SubRunsResumo()
		autos := v17AutomacoesLoad()
		writeJSON(w, map[string]any{"ok": true, "versao": Version,
			"projeto": s.cfg.projectDir(), "subagentes": runs,
			"personalizados": len(v17CustomLoad().Agentes),
			"automacoes":     len(autos.Automacoes),
			"sessoes":        len(v17SessoesLoad().Sessoes),
			"limiteParalelo": s.cfg.agentParallel()})
	})
}
