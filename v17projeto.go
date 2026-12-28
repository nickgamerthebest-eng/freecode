package main

/* v1.7 Projeto: escolher a pasta do projeto (seletor do sistema
   quando der, caminho digitado senão), projetos recentes, trocar
   sem fechar o app — chat, memória, Fábrica e subagentes usam
   cfg.projectDir(), então trocar aqui troca pra todo mundo.
   FREECODE.md lido automaticamente (já era, via projectRules no
   systemPrompt) + editor aqui. Repo map: árvore, linguagens,
   símbolos e arquivos principais, em texto/markdown. */

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

type v17RecentesStore struct {
	Recentes []string `json:"recentes,omitempty"`
}

func v17RecentesPath() string { return filepath.Join(homeDir(), "projetos-recentes.json") }

func v17RecentesLoad() []string {
	var st v17RecentesStore
	studioReadJSON(v17RecentesPath(), &st)
	out := []string{}
	for _, p := range st.Recentes {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

func v17RecentesAdd(path string) []string {
	lista := []string{path}
	for _, p := range v17RecentesLoad() {
		if p != path && len(lista) < 10 {
			lista = append(lista, p)
		}
	}
	_ = studioWriteJSON(v17RecentesPath(), v17RecentesStore{Recentes: lista})
	return lista
}

// v17TrocarProjeto valida e troca a pasta pra todo o app.
func v17TrocarProjeto(s *server, caminho string) (string, error) {
	caminho = strings.TrimSpace(caminho)
	if caminho == "" {
		return "", fmt.Errorf("informe a pasta do projeto")
	}
	if strings.HasPrefix(caminho, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			caminho = filepath.Join(home, caminho[2:])
		}
	}
	abs, err := filepath.Abs(caminho)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", fmt.Errorf("essa pasta não existe: %s", abs)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s é um arquivo, não uma pasta", abs)
	}
	s.cfg.ProjectDir = abs
	if err := s.cfg.save(); err != nil {
		return "", err
	}
	v17RecentesAdd(abs)
	// Histórico do chat é do projeto antigo: limpa pra não misturar.
	s.historyMu.Lock()
	s.history = nil
	s.lastPlan = ""
	s.historyMu.Unlock()
	return abs, nil
}

// v17SeletorPastaNativo tenta o seletor de pasta do sistema.
// Devolve (caminho, "") ou ("", motivo) — a UI cai pro caminho digitado.
var v17SeletorPastaNativo = func() (string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		script := "Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description='Escolha a pasta do projeto'; if($d.ShowDialog() -eq 'OK'){ $d.SelectedPath }"
		cmd = hiddenCmdContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", script)
	case "darwin":
		cmd = hiddenCmdContext(ctx, "osascript", "-e",
			`POSIX path of (choose folder with prompt "Escolha a pasta do projeto")`)
	default:
		if p, err := exec.LookPath("zenity"); err == nil {
			cmd = hiddenCmdContext(ctx, p, "--file-selection", "--directory",
				"--title=Escolha a pasta do projeto")
		} else if p, err := exec.LookPath("kdialog"); err == nil {
			cmd = hiddenCmdContext(ctx, p, "--getexistingdirectory", ".")
		} else {
			return "", "seletor de pasta do sistema não encontrado neste Linux (falta zenity/kdialog) — digite o caminho abaixo"
		}
	}
	out, err := cmd.Output()
	path := strings.TrimSpace(string(out))
	if err != nil || path == "" {
		return "", "seletor fechado sem escolher pasta — digite o caminho abaixo se quiser"
	}
	return path, ""
}

/* ---------- repo map ---------- */

type v17RepoMap struct {
	Projeto    string              `json:"projeto"`
	Arquivos   int                 `json:"arquivos"`
	Pastas     int                 `json:"pastas"`
	Linguagens map[string]int      `json:"linguagens"`
	Principais []string            `json:"principais"`
	Arvore     []string            `json:"arvore"`
	Simbolos   map[string][]string `json:"simbolos,omitempty"`
	Markdown   string              `json:"markdown"`
}

func v17GerarRepoMap(cfg *Config) v17RepoMap {
	proj := cfg.projectDir()
	rm := v17RepoMap{Projeto: proj, Linguagens: map[string]int{}}
	files := listProjectFiles(proj, "")
	extNome := map[string]string{".go": "Go", ".js": "JavaScript", ".mjs": "JavaScript",
		".ts": "TypeScript", ".tsx": "TypeScript", ".py": "Python", ".html": "HTML",
		".css": "CSS", ".json": "JSON", ".md": "Markdown", ".java": "Java",
		".rs": "Rust", ".lua": "Lua", ".sh": "Shell", ".ps1": "PowerShell"}
	principaisSet := map[string]bool{"README.md": true, "FREECODE.md": true, "AGENTS.md": true,
		"go.mod": true, "package.json": true, "main.go": true, "index.html": true,
		"main.py": true, "Cargo.toml": true, "requirements.txt": true}
	for _, f := range files {
		if f.Dir {
			rm.Pastas++
			continue
		}
		rm.Arquivos++
		ext := strings.ToLower(filepath.Ext(f.Path))
		if nome, ok := extNome[ext]; ok {
			rm.Linguagens[nome]++
		} else if ext != "" {
			rm.Linguagens[ext]++
		}
		if principaisSet[filepath.Base(f.Path)] && !strings.Contains(f.Path, "/") {
			rm.Principais = append(rm.Principais, f.Path)
		}
		if len(rm.Arvore) < 300 {
			rm.Arvore = append(rm.Arvore, f.Path)
		}
	}
	sort.Strings(rm.Principais)
	// Símbolos (funções/classes) por arquivo, reaproveitando o editor v0.8.
	syms := projectSymbols(cfg)
	if len(syms) > 0 {
		rm.Simbolos = map[string][]string{}
		keys := make([]string, 0, len(syms))
		for k := range syms {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, nome := range keys {
			for _, loc := range syms[nome] {
				if len(rm.Simbolos[loc.Path]) >= 12 {
					continue
				}
				if _, ok := rm.Simbolos[loc.Path]; !ok && len(rm.Simbolos) >= 60 {
					continue
				}
				rm.Simbolos[loc.Path] = append(rm.Simbolos[loc.Path],
					fmt.Sprintf("%s (linha %d)", nome, loc.Line))
			}
		}
	}
	var b strings.Builder
	b.WriteString("# Mapa do projeto\n\nPasta: " + proj + "\n")
	b.WriteString(fmt.Sprintf("Arquivos: %d · Pastas: %d\n\n", rm.Arquivos, rm.Pastas))
	if len(rm.Linguagens) > 0 {
		langs := make([]string, 0, len(rm.Linguagens))
		for l, n := range rm.Linguagens {
			langs = append(langs, fmt.Sprintf("%s (%d)", l, n))
		}
		sort.Strings(langs)
		b.WriteString("## Linguagens\n" + strings.Join(langs, ", ") + "\n\n")
	}
	if len(rm.Principais) > 0 {
		b.WriteString("## Arquivos principais\n- " + strings.Join(rm.Principais, "\n- ") + "\n\n")
	}
	b.WriteString("## Árvore (até 300 arquivos)\n```\n" + strings.Join(rm.Arvore, "\n") + "\n```\n")
	if len(rm.Simbolos) > 0 {
		b.WriteString("\n## Símbolos por arquivo\n")
		keys := make([]string, 0, len(rm.Simbolos))
		for k := range rm.Simbolos {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.WriteString("- " + k + ": " + strings.Join(rm.Simbolos[k], ", ") + "\n")
		}
	}
	rm.Markdown = b.String()
	return rm
}

func registerV17ProjetoRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/v17/projeto", func(w http.ResponseWriter, r *http.Request) {
		regras, _ := projectRules(s.cfg.projectDir())
		writeJSON(w, map[string]any{"ok": true, "projeto": s.cfg.projectDir(),
			"recentes": v17RecentesLoad(), "regrasAtivas": regras})
	})
	mux.HandleFunc("POST /api/v17/projeto/escolher", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Caminho string `json:"caminho"`
			Criar   bool   `json:"criar"` // criar a pasta se não existir (ação do usuário)
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Criar {
			p := strings.TrimSpace(in.Caminho)
			if strings.HasPrefix(p, "~/") {
				if home, err := os.UserHomeDir(); err == nil {
					p = filepath.Join(home, p[2:])
				}
			}
			if abs, err := filepath.Abs(p); err == nil {
				_ = os.MkdirAll(abs, 0o755)
			}
		}
		abs, err := v17TrocarProjeto(s, in.Caminho)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		regras, _ := projectRules(abs)
		writeJSON(w, map[string]any{"ok": true, "projeto": abs,
			"recentes": v17RecentesLoad(), "regrasAtivas": regras,
			"aviso": "Projeto trocado sem fechar o app: chat, memória, Fábrica e subagentes já usam a pasta nova. A conversa anterior foi limpa pra não misturar."})
	})
	mux.HandleFunc("POST /api/v17/projeto/seletor", func(w http.ResponseWriter, r *http.Request) {
		path, motivo := v17SeletorPastaNativo()
		if path == "" {
			writeJSON(w, map[string]any{"ok": false, "motivo": motivo})
			return
		}
		abs, err := v17TrocarProjeto(s, path)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "projeto": abs, "recentes": v17RecentesLoad()})
	})

	/* FREECODE.md: editor das regras (lido automaticamente no systemPrompt) */
	mux.HandleFunc("GET /api/v17/regras", func(w http.ResponseWriter, r *http.Request) {
		proj := s.cfg.projectDir()
		path := filepath.Join(proj, "FREECODE.md")
		data, err := os.ReadFile(path)
		nomes, texto := projectRules(proj)
		writeJSON(w, map[string]any{"ok": true, "projeto": proj, "arquivo": path,
			"existe": err == nil, "conteudo": string(data),
			"ativas": nomes, "textoQueAIARecebe": texto,
			"aviso": "O FREECODE.md (e o AGENTS.md, se existir) é lido automaticamente em toda conversa, subagente e missão. Salvar aqui já vale pra próxima mensagem."})
	})
	mux.HandleFunc("POST /api/v17/regras", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Conteudo string `json:"conteudo"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		path := filepath.Join(s.cfg.projectDir(), "FREECODE.md")
		cs := &checkpointSession{}
		cs.record(path)
		if err := os.WriteFile(path, []byte(in.Conteudo), 0o644); err != nil {
			studioWriteError(w, 500, "Não consegui salvar o FREECODE.md: "+err.Error())
			return
		}
		nomes, _ := projectRules(s.cfg.projectDir())
		writeJSON(w, map[string]any{"ok": true, "arquivo": path, "ativas": nomes,
			"aviso": "Regras salvas (checkpoint guardado). Valem já na próxima mensagem."})
	})

	mux.HandleFunc("GET /api/v17/repomap", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "mapa": v17GerarRepoMap(s.cfg)})
	})
}
