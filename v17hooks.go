package main

/* v1.7 Hooks do projeto: comandos que rodam antes/depois de
   editar e antes/depois de testar. Ficam em .freecode-hooks.json
   na pasta do projeto (visível, versionável). Rodar hook SEMPRE
   pede aprovação (cartão do agente ou botão aprovado na UI) —
   hook nunca roda escondido. Hook "antes-*" que falha/é negado
   bloqueia a ação; "depois-*" só reporta. */

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type v17Hook struct {
	ID      string `json:"id"`
	Evento  string `json:"evento"` // antes-editar|depois-editar|antes-testar|depois-testar
	Nome    string `json:"nome"`
	Comando string `json:"comando"`
	Ativo   bool   `json:"ativo"`
}

type v17HooksStore struct {
	Hooks []v17Hook `json:"hooks,omitempty"`
}

var v17HookEventos = []string{"antes-editar", "depois-editar", "antes-testar", "depois-testar"}

func v17HooksPath(projeto string) string {
	return filepath.Join(projeto, ".freecode-hooks.json")
}

func v17HooksLoad(projeto string) []v17Hook {
	var st v17HooksStore
	studioReadJSON(v17HooksPath(projeto), &st)
	if st.Hooks == nil {
		return []v17Hook{}
	}
	return st.Hooks
}

func v17HooksSave(projeto string, hooks []v17Hook) error {
	return studioWriteJSON(v17HooksPath(projeto), v17HooksStore{Hooks: hooks})
}

func v17HooksDoEvento(projeto, evento string) []v17Hook {
	out := []v17Hook{}
	for _, h := range v17HooksLoad(projeto) {
		if h.Ativo && h.Evento == evento && strings.TrimSpace(h.Comando) != "" {
			out = append(out, h)
		}
	}
	return out
}

// v17RodarComandoLocal roda comando do usuário na pasta, com timeout.
func v17RodarComandoLocal(ctx context.Context, projeto, comando string, timeoutSeg int) (string, error) {
	if timeoutSeg < 1 {
		timeoutSeg = 60
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeg)*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = hiddenCmdContext(ctx, "cmd", "/C", comando)
	} else {
		cmd = hiddenCmdContext(ctx, "sh", "-c", comando)
	}
	cmd.Dir = projeto
	out, err := cmd.CombinedOutput()
	return studioTruncate(string(out), 6000), err
}

// v17HooksGate é chamado pelo agente antes/depois de editar/testar.
// Devolve (bloqueio, relatório): bloqueio != "" impede a ação.
func v17HooksGate(env *toolEnv, evento, contexto string) (string, string) {
	hooks := v17HooksDoEvento(env.project, evento)
	if len(hooks) == 0 {
		return "", ""
	}
	var relatorio strings.Builder
	for _, h := range hooks {
		aprovado := env.approve(ApprovalRequest{
			Kind: "command", Inside: true,
			Title: "Hook " + evento + ": " + h.Nome,
			Detail: "Comando do hook (.freecode-hooks.json):\n" + h.Comando +
				"\n\nContexto: " + contexto + "\n(pasta: " + env.project + ")",
			AgentName: env.agentName, Role: env.role,
		})
		if !aprovado {
			if strings.HasPrefix(evento, "antes-") {
				return "Hook " + evento + " \"" + h.Nome + "\" foi NEGADO por você, então a ação foi bloqueada. Não tente de novo sem ele pedir.", relatorio.String()
			}
			relatorio.WriteString("\nHook " + evento + " \"" + h.Nome + "\" negado por você (não rodou).")
			continue
		}
		env.emit(AgentEvent{Type: "terminal", Text: "$ [hook " + evento + "] " + h.Comando})
		saida, err := v17RodarComandoLocal(context.Background(), env.project, h.Comando, 120)
		if strings.TrimSpace(saida) != "" {
			env.emit(AgentEvent{Type: "terminal", Text: saida})
		}
		if err != nil {
			if strings.HasPrefix(evento, "antes-") {
				return fmt.Sprintf("Hook %s \"%s\" FALHOU (%v), então a ação foi bloqueada.\nSaída:\n%s", evento, h.Nome, err, saida), relatorio.String()
			}
			relatorio.WriteString(fmt.Sprintf("\nHook %s \"%s\" falhou (%v): %s", evento, h.Nome, err, studioTruncate(saida, 800)))
			// build/teste falhou depois de testar: dispara automações desse gatilho.
			if evento == "depois-testar" {
				v17AutomacoesBuildFalhou(env.project, saida)
			}
			continue
		}
		relatorio.WriteString("\nHook " + evento + " \"" + h.Nome + "\" passou.")
	}
	return "", relatorio.String()
}

func registerV17HooksRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/hooks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "projeto": s.cfg.projectDir(),
			"arquivo": v17HooksPath(s.cfg.projectDir()),
			"eventos": v17HookEventos, "hooks": v17HooksLoad(s.cfg.projectDir()),
			"aviso": "Hooks rodam antes/depois de editar e testar, sempre com a sua aprovação. Hook 'antes' negado ou que falha bloqueia a ação."})
	})
	mux.HandleFunc("POST /api/v17/hooks", func(w http.ResponseWriter, r *http.Request) {
		var in v17Hook
		if !studioDecode(w, r, &in) {
			return
		}
		valido := false
		for _, e := range v17HookEventos {
			if in.Evento == e {
				valido = true
			}
		}
		if !valido || strings.TrimSpace(in.Comando) == "" {
			studioWriteError(w, 400, "Hook precisa de evento válido (antes-editar, depois-editar, antes-testar, depois-testar) e comando.")
			return
		}
		if strings.TrimSpace(in.Nome) == "" {
			in.Nome = in.Evento
		}
		hooks := v17HooksLoad(s.cfg.projectDir())
		if in.ID == "" {
			in.ID = studioNewID("hook")
			hooks = append(hooks, in)
		} else {
			found := false
			for i := range hooks {
				if hooks[i].ID == in.ID {
					hooks[i] = in
					found = true
				}
			}
			if !found {
				studioWriteError(w, 404, "Hook não encontrado.")
				return
			}
		}
		if err := v17HooksSave(s.cfg.projectDir(), hooks); err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "hooks": hooks})
	})
	mux.HandleFunc("POST /api/v17/hooks/apagar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		out := []v17Hook{}
		for _, h := range v17HooksLoad(s.cfg.projectDir()) {
			if h.ID != in.ID {
				out = append(out, h)
			}
		}
		_ = v17HooksSave(s.cfg.projectDir(), out)
		writeJSON(w, map[string]any{"ok": true, "hooks": out})
	})
	// Rodar um hook na mão: exige aprovado=true vindo do clique na UI.
	mux.HandleFunc("POST /api/v17/hooks/rodar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string `json:"id"`
			Aprovado bool   `json:"aprovado"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !in.Aprovado {
			studioWriteError(w, 403, "Hook só roda com a sua aprovação explícita.")
			return
		}
		for _, h := range v17HooksLoad(s.cfg.projectDir()) {
			if h.ID == in.ID {
				saida, err := v17RodarComandoLocal(r.Context(), s.cfg.projectDir(), h.Comando, 120)
				erro := ""
				if err != nil {
					erro = err.Error()
				}
				writeJSON(w, map[string]any{"ok": err == nil, "saida": saida, "erro": erro, "hook": h})
				return
			}
		}
		studioWriteError(w, 404, "Hook não encontrado.")
	})
}
