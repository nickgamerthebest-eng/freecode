package main

/* Equipes prontas + equipes do usuário (v0.6).

   Embutidas cobrem os trabalhos mais comuns; o usuário salva as dele
   em ~/.freecode/teams.json, com memória (notas) que persiste entre
   sessões. Equipe embutida também aceita nota: fica num overlay no
   mesmo arquivo, sem alterar o catálogo. Os papéis são os da Empresa
   (lider/programador/designer/pesquisador/testador, agents.go). */

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type studioTeam struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Roles   []string `json:"roles"`
	Builtin bool     `json:"builtin"`
	Memory  []string `json:"memory"`
}

var builtinTeams = []studioTeam{
	{ID: "oficina-de-software", Name: "Oficina de Software", Builtin: true,
		Desc:  "Construir ou corrigir software com plano, código, visual e teste",
		Roles: []string{"lider", "programador", "designer", "testador"}},
	{ID: "criacao-de-site", Name: "Criação de Site", Builtin: true,
		Desc:  "Site completo: pesquisa de referência, layout, código e conferência",
		Roles: []string{"lider", "pesquisador", "designer", "programador", "testador"}},
	{ID: "revisao-de-codigo", Name: "Revisão de Código", Builtin: true,
		Desc:  "Ler o projeto, achar problema com evidência e propor correção",
		Roles: []string{"lider", "pesquisador", "programador", "testador"}},
	{ID: "conteudo-e-social", Name: "Conteúdo e Social", Builtin: true,
		Desc:  "Pauta, texto e visual pra rede social, blog e divulgação",
		Roles: []string{"lider", "pesquisador", "designer"}},
	{ID: "app-mobile", Name: "App Mobile", Builtin: true,
		Desc:  "Aplicativo de celular com tela, lógica e teste de fluxo",
		Roles: []string{"lider", "designer", "programador", "testador"}},
	{ID: "equipe-de-dados", Name: "Equipe de Dados", Builtin: true,
		Desc:  "Coletar, limpar, analisar e apresentar dados com gráfico e conclusão",
		Roles: []string{"lider", "pesquisador", "programador", "testador"}},
	{ID: "equipe-de-seguranca", Name: "Equipe de Segurança", Builtin: true,
		Desc:  "Revisão de segurança do projeto e correção do que for risco real",
		Roles: []string{"lider", "pesquisador", "testador", "programador"}},
	{ID: "equipe-de-produto", Name: "Equipe de Produto", Builtin: true,
		Desc:  "Da ideia ao menor produto útil: pesquisa, desenho e construção",
		Roles: []string{"lider", "pesquisador", "designer", "programador"}},
	{ID: "documentacao-e-tutorial", Name: "Documentação e Tutorial", Builtin: true,
		Desc:  "README, guia e tutorial testados a partir do comportamento real",
		Roles: []string{"lider", "pesquisador", "programador"}},
	{ID: "automacao-e-rotinas", Name: "Automação e Rotinas", Builtin: true,
		Desc:  "Automatizar tarefa repetitiva com simulação e conferência",
		Roles: []string{"lider", "programador", "testador"}},
	{ID: "estudio-de-jogos", Name: "Estúdio de Jogos", Builtin: true,
		Desc:  "Protótipo jogável: mecânica, visual, código e teste de sensação",
		Roles: []string{"lider", "designer", "programador", "testador"}},
}

type teamsStore struct {
	Teams  []studioTeam        `json:"teams,omitempty"`
	Memory map[string][]string `json:"memory,omitempty"` // overlay das embutidas
}

var teamsMu sync.Mutex

func loadTeamsStore() teamsStore {
	var st teamsStore
	studioReadJSON(studioStorePath("teams.json"), &st)
	if st.Memory == nil {
		st.Memory = map[string][]string{}
	}
	return st
}

func saveTeamsStore(st teamsStore) error {
	return studioWriteJSON(studioStorePath("teams.json"), st)
}

func builtinTeamByID(id string) *studioTeam {
	for i := range builtinTeams {
		if builtinTeams[i].ID == id {
			return &builtinTeams[i]
		}
	}
	return nil
}

// listStudioTeams: embutidas (com memória do overlay) + do usuário.
func listStudioTeams() []studioTeam {
	teamsMu.Lock()
	defer teamsMu.Unlock()
	st := loadTeamsStore()
	out := make([]studioTeam, 0, len(builtinTeams)+len(st.Teams))
	for _, t := range builtinTeams {
		t.Memory = append([]string{}, st.Memory[t.ID]...)
		if t.Memory == nil {
			t.Memory = []string{}
		}
		out = append(out, t)
	}
	for _, t := range st.Teams {
		t.Builtin = false
		if t.Memory == nil {
			t.Memory = []string{}
		}
		if t.Roles == nil {
			t.Roles = []string{}
		}
		out = append(out, t)
	}
	return out
}

func studioTeamByID(id string) *studioTeam {
	for _, t := range listStudioTeams() {
		if t.ID == id {
			cp := t
			return &cp
		}
	}
	return nil
}

// teamMemoryPrompt: bloco com as notas da equipe pra injetar no contexto
// de quem for executar a equipe (integração pode usar; "" se sem notas).
func teamMemoryPrompt(id string) string {
	t := studioTeamByID(id)
	if t == nil || len(t.Memory) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\nMEMÓRIA DA EQUIPE \"" + t.Name + "\" (notas de sessões anteriores; use como contexto, pode estar desatualizado):")
	for _, note := range t.Memory {
		b.WriteString("\n- " + note)
	}
	return studioTruncate(b.String(), 2000)
}

func validTeamRoles(roles []string) ([]string, string) {
	if len(roles) == 0 {
		return nil, "Escolha pelo menos um papel pra equipe."
	}
	if len(roles) > 10 {
		return nil, "Equipe com no máximo 10 papéis (a execução roda até 5 ao mesmo tempo)."
	}
	out := make([]string, 0, len(roles))
	for _, r := range roles {
		rd := roleByID(strings.TrimSpace(r))
		if rd == nil {
			return nil, "Papel desconhecido: " + r + " (use lider, programador, designer, pesquisador ou testador)."
		}
		out = append(out, rd.Role)
	}
	return out, ""
}

func registerTeamRoutes(mux *http.ServeMux, s *server) {
	_ = s
	mux.HandleFunc("/api/teams", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"teams": listStudioTeams()})
	})

	mux.HandleFunc("/api/teams/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID    string   `json:"id"`
			Name  string   `json:"name"`
			Desc  string   `json:"desc"`
			Roles []string `json:"roles"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		name := strings.TrimSpace(in.Name)
		if name == "" {
			studioWriteError(w, 400, "Dê um nome pra equipe.")
			return
		}
		roles, msg := validTeamRoles(in.Roles)
		if msg != "" {
			studioWriteError(w, 400, msg)
			return
		}
		id := strings.TrimSpace(in.ID)
		if id != "" && builtinTeamByID(id) != nil {
			studioWriteError(w, 400, "Equipe embutida não se edita; salve sem id pra criar a sua versão.")
			return
		}
		teamsMu.Lock()
		defer teamsMu.Unlock()
		st := loadTeamsStore()
		team := studioTeam{Name: studioTruncate(name, 80), Desc: studioTruncate(strings.TrimSpace(in.Desc), 300), Roles: roles, Memory: []string{}}
		found := -1
		if id != "" {
			for i := range st.Teams {
				if st.Teams[i].ID == id {
					found = i
					break
				}
			}
		}
		if found >= 0 {
			team.ID = id
			team.Memory = st.Teams[found].Memory // editar não apaga a memória
			if team.Memory == nil {
				team.Memory = []string{}
			}
			st.Teams[found] = team
		} else {
			if id == "" {
				slug := skillSlug(name)
				if slug == "" {
					slug = "equipe"
				}
				id = slug
				// id único sem colidir com embutida nem com outra do usuário
				taken := func(x string) bool {
					if builtinTeamByID(x) != nil {
						return true
					}
					for _, t := range st.Teams {
						if t.ID == x {
							return true
						}
					}
					return false
				}
				for n := 2; taken(id); n++ {
					id = slug + "-" + strconv.Itoa(n)
				}
			} else if skillSlug(id) != id {
				studioWriteError(w, 400, "Id de equipe inválido (use letras minúsculas, números e hífen).")
				return
			}
			team.ID = id
			st.Teams = append(st.Teams, team)
		}
		if err := saveTeamsStore(st); err != nil {
			studioWriteError(w, 500, "Não consegui salvar a equipe: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "team": team})
	})

	mux.HandleFunc("/api/teams/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if builtinTeamByID(in.ID) != nil {
			studioWriteError(w, 400, "Equipe embutida não pode ser apagada.")
			return
		}
		teamsMu.Lock()
		defer teamsMu.Unlock()
		st := loadTeamsStore()
		kept := st.Teams[:0]
		removed := false
		for _, t := range st.Teams {
			if t.ID == in.ID {
				removed = true
				continue
			}
			kept = append(kept, t)
		}
		if !removed {
			studioWriteError(w, 404, "Equipe não encontrada: "+in.ID)
			return
		}
		st.Teams = kept
		if err := saveTeamsStore(st); err != nil {
			studioWriteError(w, 500, "Não consegui apagar a equipe: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/teams/memory", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID   string `json:"id"`
			Note string `json:"note"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		note := strings.TrimSpace(in.Note)
		if note == "" {
			studioWriteError(w, 400, "A nota está vazia.")
			return
		}
		note = studioTruncate(note, 1000)
		teamsMu.Lock()
		defer teamsMu.Unlock()
		st := loadTeamsStore()
		appendNote := func(notes []string) []string {
			notes = append(notes, note)
			if len(notes) > 100 {
				notes = notes[len(notes)-100:] // memória recente, sem crescer pra sempre
			}
			return notes
		}
		if builtinTeamByID(in.ID) != nil {
			st.Memory[in.ID] = appendNote(st.Memory[in.ID])
		} else {
			found := false
			for i := range st.Teams {
				if st.Teams[i].ID == in.ID {
					st.Teams[i].Memory = appendNote(st.Teams[i].Memory)
					found = true
				}
			}
			if !found {
				studioWriteError(w, 404, "Equipe não encontrada: "+in.ID)
				return
			}
		}
		if err := saveTeamsStore(st); err != nil {
			studioWriteError(w, 500, "Não consegui salvar a nota: "+err.Error())
			return
		}
		// devolve a equipe atualizada (fora do lock seria reler; monta aqui)
		var team *studioTeam
		if bt := builtinTeamByID(in.ID); bt != nil {
			cp := *bt
			cp.Memory = append([]string{}, st.Memory[in.ID]...)
			team = &cp
		} else {
			for i := range st.Teams {
				if st.Teams[i].ID == in.ID {
					cp := st.Teams[i]
					team = &cp
				}
			}
		}
		writeJSON(w, map[string]any{"ok": true, "team": team})
	})
}
