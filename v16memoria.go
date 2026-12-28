package main

/* v1.6.0-beta — Memória do projeto turbinada (escolha 1 do Nick).
   Por projeto + memória geral do usuário, tipos (decisão/erro/
   preferência/arquivo/tentativa/nota), ver/editar/apagar/buscar,
   importar/exportar JSON. IA usa automaticamente via memoryContext
   (memory.go) e cita [memória: título]. Segredo é bloqueado em
   addMemoryNoteKind — nunca guarda chave/token/senha. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// memoryGlobalDir: "projeto" sentinela da memória geral — o arquivo
// cai em ~/.freecode/memory/<hash>.json como os outros, mas o caminho
// é estável e não colide com projeto real do usuário.
func memoryGlobalDir() string {
	return filepath.Join(homeDir(), "memoria-geral-do-usuario")
}

type v16Nota struct {
	ID       string   `json:"id"`
	Titulo   string   `json:"titulo"`
	Corpo    string   `json:"corpo"`
	Tipo     string   `json:"tipo"`
	Tags     []string `json:"tags"`
	Escopo   string   `json:"escopo"`
	Fonte    string   `json:"fonte"`
	CriadoEm int64    `json:"criadoEm"`
}

func v16NotaDe(n memoryNote, escopo string) v16Nota {
	kind := n.Kind
	if kind == "" {
		kind = "nota"
	}
	tags := n.Tags
	if tags == nil {
		tags = []string{}
	}
	return v16Nota{ID: n.ID, Titulo: n.Title, Corpo: n.Body, Tipo: kind,
		Tags: tags, Escopo: escopo, Fonte: n.Source, CriadoEm: n.Created}
}

func v16DirEscopo(s *server, escopo string) (string, string) {
	if escopo == "geral" {
		return memoryGlobalDir(), "geral"
	}
	return s.cfg.projectDir(), "projeto"
}

func v16ListarMemorias(s *server, q, escopo string) []v16Nota {
	out := []v16Nota{}
	if escopo != "geral" {
		for _, n := range searchMemoryNotes(s.cfg.projectDir(), q) {
			out = append(out, v16NotaDe(n, "projeto"))
		}
	}
	if escopo != "projeto" {
		for _, n := range searchMemoryNotes(memoryGlobalDir(), q) {
			out = append(out, v16NotaDe(n, "geral"))
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].CriadoEm > out[b].CriadoEm })
	return out
}

type v16MemoriaIn struct {
	ID     string   `json:"id"`
	Titulo string   `json:"titulo"`
	Corpo  string   `json:"corpo"`
	Tipo   string   `json:"tipo"`
	Tags   []string `json:"tags"`
	Escopo string   `json:"escopo"`
}

func registerV16MemoriaRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v16/memoria", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		writeJSON(w, map[string]any{"ok": true,
			"notas":   v16ListarMemorias(s, q.Get("q"), q.Get("escopo")),
			"projeto": s.cfg.projectDir()})
	})

	mux.HandleFunc("POST /api/v16/memoria", func(w http.ResponseWriter, r *http.Request) {
		var in v16MemoriaIn
		if !studioDecode(w, r, &in) {
			return
		}
		dir, escopo := v16DirEscopo(s, in.Escopo)
		note, err := addMemoryNoteKind(dir, in.Titulo, in.Corpo, in.Tags, "manual", in.Tipo)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "nota": v16NotaDe(note, escopo)})
	})

	mux.HandleFunc("POST /api/v16/memoria/editar", func(w http.ResponseWriter, r *http.Request) {
		var in v16MemoriaIn
		if !studioDecode(w, r, &in) {
			return
		}
		if memorySecretFound(in.Titulo + "\n" + in.Corpo) {
			studioWriteError(w, 400, errMemorySecret.Error())
			return
		}
		dir, escopo := v16DirEscopo(s, in.Escopo)
		memoryMu.Lock()
		defer memoryMu.Unlock()
		st := loadMemoryStore(dir)
		found := false
		var edited memoryNote
		for i := range st.Notes {
			if st.Notes[i].ID != in.ID {
				continue
			}
			if strings.TrimSpace(in.Titulo) != "" {
				st.Notes[i].Title = studioTruncate(strings.TrimSpace(in.Titulo), 160)
			}
			st.Notes[i].Body = studioTruncate(strings.TrimSpace(in.Corpo), 20000)
			st.Notes[i].Kind = normalizeMemoryKind(in.Tipo)
			if in.Tags != nil {
				st.Notes[i].Tags = normalizeTags(in.Tags)
			}
			st.Notes[i].Updated = time.Now().Unix()
			edited = st.Notes[i]
			found = true
		}
		if !found {
			studioWriteError(w, 404, "Memória não encontrada nesse escopo: "+in.ID)
			return
		}
		if err := saveMemoryStore(dir, st); err != nil {
			studioWriteError(w, 500, "Não consegui salvar: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "nota": v16NotaDe(edited, escopo)})
	})

	mux.HandleFunc("POST /api/v16/memoria/apagar", func(w http.ResponseWriter, r *http.Request) {
		var in v16MemoriaIn
		if !studioDecode(w, r, &in) {
			return
		}
		dir, _ := v16DirEscopo(s, in.Escopo)
		memoryMu.Lock()
		defer memoryMu.Unlock()
		st := loadMemoryStore(dir)
		kept := make([]memoryNote, 0, len(st.Notes))
		removed := false
		for _, n := range st.Notes {
			if n.ID == in.ID {
				removed = true
				continue
			}
			links := n.Links[:0]
			for _, l := range n.Links {
				if l != in.ID {
					links = append(links, l)
				}
			}
			n.Links = links
			kept = append(kept, n)
		}
		if !removed {
			studioWriteError(w, 404, "Memória não encontrada nesse escopo: "+in.ID)
			return
		}
		st.Notes = kept
		if err := saveMemoryStore(dir, st); err != nil {
			studioWriteError(w, 500, "Não consegui apagar: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("GET /api/v16/memoria/exportar", func(w http.ResponseWriter, r *http.Request) {
		payload := map[string]any{
			"formato":   "freecode-memorias-v1",
			"versao":    Version,
			"projeto":   s.cfg.projectDir(),
			"exportado": time.Now().Format(time.RFC3339),
			"notas":     v16ListarMemorias(s, "", "tudo"),
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="freecode-memorias.json"`)
		_ = json.NewEncoder(w).Encode(payload)
	})

	mux.HandleFunc("POST /api/v16/memoria/importar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			JSON string `json:"json"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		var payload struct {
			Notas []v16Nota `json:"notas"`
		}
		// Aceita o formato exportado ou uma lista pura de notas.
		if err := json.Unmarshal([]byte(in.JSON), &payload); err != nil || len(payload.Notas) == 0 {
			var lista []v16Nota
			if err2 := json.Unmarshal([]byte(in.JSON), &lista); err2 != nil {
				studioWriteError(w, 400, "Arquivo de memórias inválido: esperado JSON exportado pelo FreeCode.")
				return
			}
			payload.Notas = lista
		}
		if len(payload.Notas) > 500 {
			studioWriteError(w, 400, "Importação grande demais (máx. 500 memórias por vez).")
			return
		}
		importadas, bloqueadas := 0, 0
		for _, n := range payload.Notas {
			dir, _ := v16DirEscopo(s, n.Escopo)
			if _, err := addMemoryNoteKind(dir, n.Titulo, n.Corpo, n.Tags, "importado", n.Tipo); err != nil {
				bloqueadas++ // segredo ou nota vazia: pula e conta, sem guardar
				continue
			}
			importadas++
		}
		writeJSON(w, map[string]any{"ok": true, "importadas": importadas, "bloqueadas": bloqueadas,
			"aviso": fmt.Sprintf("%d memória(s) importada(s)%s.", importadas,
				map[bool]string{true: fmt.Sprintf(", %d bloqueada(s) por parecer segredo ou estar vazia", bloqueadas), false: ""}[bloqueadas > 0])})
	})
}
