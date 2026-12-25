package main

/* Workspace de projetos (v0.6): registro de projetos recentes em
   homeDir()/projects.json, criar/abrir/clonar/remover projetos e trocar
   o projeto atual. A integração (chamar registerWorkspaceRoutes no
   routes() do server.go) é feita pelo agente pai; este arquivo também
   registra as rotas da IDE/Live Preview (ide.go) e do navegador do
   agente (browser.go) pra ser um ponto de entrada só. */

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

// projectEntry é um projeto no registro (projects.json).
type projectEntry struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	LastOpened int64  `json:"lastOpened"`
}

// projectView é o formato devolvido pra UI (com exists calculado na hora).
type projectView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Path       string `json:"path"`
	LastOpened int64  `json:"lastOpened"`
	Exists     bool   `json:"exists"`
}

func (e projectEntry) view() projectView {
	info, err := os.Stat(e.Path)
	return projectView{
		ID: e.ID, Name: e.Name, Path: e.Path, LastOpened: e.LastOpened,
		Exists: err == nil && info.IsDir(),
	}
}

var projectsMu sync.Mutex

func projectsFilePath() string { return filepath.Join(homeDir(), "projects.json") }

// loadProjectsLocked lê o registro; arquivo ausente/corrompido vira lista
// vazia (nunca trava a UI por causa disso). Chamar com projectsMu travado.
func loadProjectsLocked() []projectEntry {
	data, err := os.ReadFile(projectsFilePath())
	if err != nil {
		return nil
	}
	var list []projectEntry
	if json.Unmarshal(data, &list) != nil {
		return nil
	}
	return list
}

// saveProjectsLocked grava o registro com 0600 (só o dono lê).
func saveProjectsLocked(list []projectEntry) error {
	if err := os.MkdirAll(homeDir(), 0o700); err != nil {
		return err
	}
	if list == nil {
		list = []projectEntry{}
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(projectsFilePath(), data, 0o600)
}

// projectIDForPath: id estável derivado do caminho (mesmo projeto, mesmo id).
func projectIDForPath(path string) string {
	sum := sha1.Sum([]byte(filepath.Clean(path)))
	return hex.EncodeToString(sum[:])[:12]
}

// touchProject registra o projeto (ou atualiza o "aberto por último") e
// devolve a entrada. name vazio mantém o nome já registrado.
func touchProject(name, path string) projectEntry {
	path = filepath.Clean(path)
	projectsMu.Lock()
	defer projectsMu.Unlock()
	list := loadProjectsLocked()
	now := time.Now().Unix()
	for i := range list {
		if filepath.Clean(list[i].Path) == path {
			if strings.TrimSpace(name) != "" {
				list[i].Name = strings.TrimSpace(name)
			}
			if list[i].ID == "" {
				list[i].ID = projectIDForPath(path)
			}
			list[i].Path = path
			list[i].LastOpened = now
			_ = saveProjectsLocked(list)
			return list[i]
		}
	}
	entry := projectEntry{
		ID:         projectIDForPath(path),
		Name:       strings.TrimSpace(name),
		Path:       path,
		LastOpened: now,
	}
	if entry.Name == "" {
		entry.Name = filepath.Base(path)
	}
	list = append(list, entry)
	_ = saveProjectsLocked(list)
	return entry
}

// switchCurrentProject troca o projeto atual e persiste na config.
func switchCurrentProject(s *server, path string) {
	s.cfg.ProjectDir = path
	_ = s.cfg.save()
}

// expandHomePath aceita "~/..." e devolve caminho absoluto limpo.
func expandHomePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				return home
			}
			p = filepath.Join(home, p[2:])
		}
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return filepath.Clean(p)
}

// defaultProjectsParent é onde projetos novos/clonados nascem sem parent.
func defaultProjectsParent() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "FreeCodeProjects")
	}
	return filepath.Join(homeDir(), "FreeCodeProjects")
}

// slugifyProjectName transforma "Meu App Legal!" em "meu-app-legal"
// (sem acento, seguro pra nome de pasta em qualquer sistema).
func slugifyProjectName(name string) string {
	accents := map[rune]rune{
		'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
		'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
		'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
		'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
		'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
		'ç': 'c', 'ñ': 'n',
	}
	var b strings.Builder
	lastDash := true // evita começar com "-"
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if plain, ok := accents[r]; ok {
			r = plain
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.Trim(b.String(), "-")
	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}
	return slug
}

// validateProjectName devolve "" se o nome serve, ou o erro em PT-BR.
func validateProjectName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Dê um nome pro projeto."
	}
	if len([]rune(name)) > 80 {
		return "Nome muito longo (máximo 80 caracteres)."
	}
	if name == "." || name == ".." {
		return "Esse nome não serve pra uma pasta de projeto."
	}
	for _, r := range name {
		if unicode.IsControl(r) || strings.ContainsRune(`/\:*?"<>|`, r) {
			return "O nome não pode ter / \\ : * ? \" < > | nem caracteres de controle."
		}
	}
	if slugifyProjectName(name) == "" {
		return "Use letras ou números no nome do projeto."
	}
	return ""
}

// truncateRunes corta por runas (não quebra acento no meio, diferente do
// truncate em bytes de tools.go).
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n…[cortado]"
}

// wsError responde o erro no formato do contrato: HTTP 200 + ok:false,
// pra UI mostrar a mensagem sem tratar como falha de rede.
func wsError(w http.ResponseWriter, msg string) {
	writeJSON(w, map[string]any{"ok": false, "error": msg})
}

// decodeJSONBody lê o corpo JSON com limite de tamanho.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024*1024)
	return json.NewDecoder(r.Body).Decode(dst) == nil
}

// registerWorkspaceRoutes registra projetos + IDE/preview + navegador.
// Também garante o projeto atual no registro de recentes.
func registerWorkspaceRoutes(mux *http.ServeMux, s *server) {
	if current := s.cfg.projectDir(); strings.TrimSpace(current) != "" {
		touchProject("", expandHomePath(current))
	}

	mux.HandleFunc("/api/projects", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			wsError(w, "Método não suportado aqui.")
			return
		}
		projectsMu.Lock()
		list := loadProjectsLocked()
		projectsMu.Unlock()
		sort.Slice(list, func(a, b int) bool {
			if list[a].LastOpened != list[b].LastOpened {
				return list[a].LastOpened > list[b].LastOpened
			}
			return strings.ToLower(list[a].Name) < strings.ToLower(list[b].Name)
		})
		views := make([]projectView, 0, len(list))
		for _, e := range list {
			views = append(views, e.view())
		}
		writeJSON(w, map[string]any{
			"projects": views,
			"current":  s.cfg.projectDir(),
		})
	})

	mux.HandleFunc("/api/projects/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Name   string `json:"name"`
			Parent string `json:"parent"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "Não consegui ler o pedido de criação.")
			return
		}
		if msg := validateProjectName(in.Name); msg != "" {
			wsError(w, msg)
			return
		}
		name := strings.TrimSpace(in.Name)
		parent := defaultProjectsParent()
		if strings.TrimSpace(in.Parent) != "" {
			parent = expandHomePath(in.Parent)
		}
		if info, err := os.Stat(parent); err == nil && !info.IsDir() {
			wsError(w, "A pasta de destino existe, mas não é uma pasta: "+parent)
			return
		}
		target := filepath.Join(parent, slugifyProjectName(name))
		if _, err := os.Stat(target); err == nil {
			wsError(w, "Já existe uma pasta com esse nome aí: "+target+". Escolha outro nome ou abra a pasta existente.")
			return
		}
		if err := os.MkdirAll(target, 0o755); err != nil {
			wsError(w, "Não consegui criar a pasta do projeto: "+err.Error())
			return
		}
		// FREECODE.md inicial simples (regras do projeto pro agente).
		rulesPath := filepath.Join(target, "FREECODE.md")
		if _, err := os.Stat(rulesPath); os.IsNotExist(err) {
			rules := "# " + name + "\n\n" +
				"Projeto criado no FreeCode.\n\n" +
				"## Sobre\n\n" +
				"Descreva aqui o que este projeto faz.\n\n" +
				"## Regras pro agente\n\n" +
				"- Explique as mudanças em português simples.\n" +
				"- Prefira soluções simples e testáveis.\n"
			_ = os.WriteFile(rulesPath, []byte(rules), 0o644)
		}
		entry := touchProject(name, target)
		switchCurrentProject(s, target)
		writeJSON(w, map[string]any{
			"ok":         true,
			"project":    entry.view(),
			"projectDir": target,
		})
	})

	mux.HandleFunc("/api/projects/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Path string `json:"path"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Path) == "" {
			wsError(w, "Informe a pasta do projeto pra abrir.")
			return
		}
		path := expandHomePath(in.Path)
		info, err := os.Stat(path)
		if err != nil || !info.IsDir() {
			wsError(w, "Essa pasta não existe (ou não é uma pasta): "+path)
			return
		}
		touchProject("", path)
		switchCurrentProject(s, path)
		writeJSON(w, map[string]any{"ok": true, "projectDir": path})
	})

	mux.HandleFunc("/api/projects/clone", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			URL  string `json:"url"`
			Name string `json:"name"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "Não consegui ler o pedido de clone.")
			return
		}
		rawURL := strings.TrimSpace(in.URL)
		if msg := validateCloneURL(rawURL); msg != "" {
			wsError(w, msg)
			return
		}
		name := strings.TrimSpace(in.Name)
		if name != "" {
			if msg := validateProjectName(name); msg != "" {
				wsError(w, msg)
				return
			}
		} else {
			name = repoNameFromCloneURL(rawURL)
			if name == "" {
				wsError(w, "Não consegui descobrir o nome do repositório pela URL. Informe um nome pro projeto.")
				return
			}
		}
		target := filepath.Join(defaultProjectsParent(), slugifyProjectName(name))
		if _, err := os.Stat(target); err == nil {
			wsError(w, "Já existe uma pasta com esse nome aí: "+target+". Escolha outro nome ou abra a pasta existente.")
			return
		}
		gitPath, err := exec.LookPath("git")
		if err != nil {
			wsError(w, "O Git não está instalado neste computador, então não dá pra clonar. Instale o Git (git-scm.com) e tente de novo.")
			return
		}
		if err := os.MkdirAll(defaultProjectsParent(), 0o755); err != nil {
			wsError(w, "Não consegui preparar a pasta de projetos: "+err.Error())
			return
		}
		// A aprovação é o clique de confirmação na UI (contrato da v0.6).
		ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, gitPath, "clone", "--", rawURL, target)
		// Nunca travar esperando senha no terminal: se pedir login, falha
		// rápido e a mensagem explica (sem cofre de senhas aqui).
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			_ = os.RemoveAll(target) // pasta parcial do clone que falhou
			if ctx.Err() == context.DeadlineExceeded {
				wsError(w, "O clone demorou mais de 2 minutos e foi cancelado. Confira a conexão e tente de novo.")
				return
			}
			detail := strings.TrimSpace(string(out))
			if detail != "" {
				detail = " Detalhe do Git: " + truncateRunes(detail, 500)
			}
			wsError(w, "Não consegui clonar esse repositório. Confira a URL e se ele é público (repositório privado precisa de login no Git, que o FreeCode não guarda)."+detail)
			return
		}
		touchProject(name, target)
		switchCurrentProject(s, target)
		writeJSON(w, map[string]any{"ok": true, "projectDir": target})
	})

	mux.HandleFunc("/api/projects/remove", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			ID string `json:"id"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.ID) == "" {
			wsError(w, "Informe qual projeto tirar da lista.")
			return
		}
		// Remove só do registro: a pasta no disco nunca é apagada aqui.
		projectsMu.Lock()
		list := loadProjectsLocked()
		kept := make([]projectEntry, 0, len(list))
		for _, e := range list {
			if e.ID != in.ID {
				kept = append(kept, e)
			}
		}
		err := saveProjectsLocked(kept)
		projectsMu.Unlock()
		if err != nil {
			wsError(w, "Não consegui atualizar a lista de projetos: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	registerIDERoutes(mux, s)
	registerBrowserRoutes(mux, s)
}

// validateCloneURL aceita só https:// ou git@ (nada de caminho local,
// file:// ou outro esquema disfarçado).
func validateCloneURL(raw string) string {
	if raw == "" {
		return "Cole a URL do repositório pra clonar."
	}
	if strings.ContainsAny(raw, " \t\r\n") {
		return "Essa URL tem espaços; confira se colou ela inteira."
	}
	if strings.HasPrefix(raw, "https://") {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "Essa URL https não parece válida."
		}
		return ""
	}
	if strings.HasPrefix(raw, "git@") {
		rest := strings.TrimPrefix(raw, "git@")
		host, path, found := strings.Cut(rest, ":")
		if !found || host == "" || strings.Trim(path, "/") == "" {
			return "URL SSH deve ser no formato git@servidor:usuario/repositorio.git."
		}
		return ""
	}
	return fmt.Sprintf("Só aceito URL https:// ou git@ pra clonar (recebi %q).", truncateRunes(raw, 80))
}

// repoNameFromCloneURL extrai "repositorio" de
// https://github.com/usuario/repositorio.git ou git@github.com:usuario/repositorio.git.
func repoNameFromCloneURL(raw string) string {
	s := strings.TrimSuffix(strings.TrimSpace(raw), "/")
	s = strings.TrimSuffix(s, ".git")
	if idx := strings.LastIndexAny(s, "/:"); idx >= 0 {
		s = s[idx+1:]
	}
	return strings.TrimSpace(s)
}
