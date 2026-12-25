package main

/* Editor inteligente v0.8: completar, definição, referências, renomear,
   formatar, diagnósticos, busca/substituição e depurador honesto.
   Sem servidor de linguagem pesado: índice próprio do projeto (símbolos
   por regex por linguagem) + ferramentas do projeto quando existem. */

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

var editorTextExts = map[string]bool{
	".go": true, ".js": true, ".mjs": true, ".ts": true, ".tsx": true, ".jsx": true,
	".py": true, ".html": true, ".css": true, ".json": true, ".md": true, ".txt": true,
	".java": true, ".c": true, ".h": true, ".cpp": true, ".cs": true, ".rb": true,
	".php": true, ".rs": true, ".sh": true, ".ps1": true, ".yml": true, ".yaml": true,
	".toml": true, ".xml": true, ".sql": true, ".vue": true, ".svelte": true,
}

type editorProjectFile struct {
	Rel     string
	Abs     string
	Content string
}

func walkProjectText(cfg *Config, limit int) []editorProjectFile {
	root := cfg.projectDir()
	var out []editorProjectFile
	skip := map[string]bool{".git": true, "node_modules": true, "dist": true, "vendor": true, ".next": true, "build": true, "toolchain": true}
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || len(out) >= limit {
			return nil
		}
		if d.IsDir() {
			if skip[d.Name()] || strings.HasPrefix(d.Name(), ".") && d.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !editorTextExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.Size() > 512*1024 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || ideIsBinary(data) {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		out = append(out, editorProjectFile{Rel: filepath.ToSlash(rel), Abs: path, Content: string(data)})
		return nil
	})
	return out
}

var symbolDefRes = []*regexp.Regexp{
	regexp.MustCompile(`(?m)^\s*(?:func|function|def|class|interface|type|struct|enum)\s+([A-Za-z_$][\w$]*)`),
	regexp.MustCompile(`(?m)^\s*(?:const|let|var)\s+([A-Za-z_$][\w$]*)\s*=`),
	regexp.MustCompile(`(?m)^\s*([A-Za-z_$][\w$]*)\s*(?::=|=)\s*(?:func|function|\()`),
	regexp.MustCompile(`(?m)^\s*(?:public|private|protected|static|async|export)\s+(?:async\s+)?(?:function\s+)?([A-Za-z_$][\w$]*)\s*\(`),
	regexp.MustCompile(`(?m)^\s*func\s*\([^)]*\)\s+([A-Za-z_$][\w$]*)`),
}

type symbolLoc struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
	Kind string `json:"kind,omitempty"`
}

func projectSymbols(cfg *Config) map[string][]symbolLoc {
	out := map[string][]symbolLoc{}
	for _, f := range walkProjectText(cfg, 800) {
		lines := strings.Split(f.Content, "\n")
		for _, re := range symbolDefRes {
			for _, m := range re.FindAllStringSubmatchIndex(f.Content, -1) {
				name := f.Content[m[2]:m[3]]
				line := strings.Count(f.Content[:m[0]], "\n") + 1
				text := ""
				if line-1 < len(lines) {
					text = strings.TrimSpace(lines[line-1])
				}
				out[name] = append(out[name], symbolLoc{Path: f.Rel, Line: line, Text: truncate(text, 140), Kind: "definição"})
			}
		}
	}
	return out
}

var langKeywords = map[string][]string{
	"go":         {"func", "return", "if", "else", "for", "range", "var", "const", "type", "struct", "interface", "package", "import", "defer", "go", "select", "switch", "case", "fmt.Println", "err != nil"},
	"javascript": {"function", "return", "const", "let", "var", "if", "else", "for", "while", "await", "async", "console.log", "document.querySelector", "addEventListener", "JSON.parse", "JSON.stringify", "fetch"},
	"typescript": {"function", "return", "const", "let", "interface", "type", "enum", "async", "await", "console.log"},
	"python":     {"def", "return", "if", "elif", "else", "for", "while", "class", "import", "from", "print", "len", "range", "with", "try", "except"},
	"html":       {"div", "section", "header", "footer", "main", "button", "input", "form", "script", "link", "img", "a", "span", "class", "id"},
	"css":        {"display:flex", "display:grid", "color", "background", "margin", "padding", "border-radius", "font-size", "align-items", "justify-content", "position", "width", "height"},
}

var langSnippets = map[string][][2]string{
	"go":         {{"iferr", "if err != nil {\n\treturn err\n}"}, {"funcmain", "func main() {\n\t\n}"}, {"forrange", "for i, v := range lista {\n\t_ = i\n\t_ = v\n}"}},
	"javascript": {{"arrow", "const nome = () => {\n  \n};"}, {"fetchjson", "const resp = await fetch(url);\nconst dados = await resp.json();"}, {"forof", "for (const item of lista) {\n  \n}"}},
	"python":     {{"defmain", "def main():\n    pass\n\nif __name__ == \"__main__\":\n    main()"}, {"forin", "for item in lista:\n    print(item)"}},
	"html":       {{"html5", "<!DOCTYPE html>\n<html lang=\"pt-BR\">\n<head>\n<meta charset=\"utf-8\">\n<title></title>\n</head>\n<body>\n</body>\n</html>"}},
}

func editorComplete(cfg *Config, path, content, prefix string) []map[string]any {
	lang := ideLangForPath(path)
	seen := map[string]bool{}
	var out []map[string]any
	add := func(label, detail, kind, insert string) {
		if label == "" || seen[label] || (prefix != "" && !strings.HasPrefix(strings.ToLower(label), strings.ToLower(prefix))) {
			return
		}
		seen[label] = true
		if insert == "" {
			insert = label
		}
		out = append(out, map[string]any{"label": label, "detail": detail, "kind": kind, "insert": insert})
	}
	for name, locs := range projectSymbols(cfg) {
		add(name, "símbolo do projeto · "+locs[0].Path, "símbolo", name)
	}
	wordRe := regexp.MustCompile(`[A-Za-z_$][\w$]{2,}`)
	for _, w := range wordRe.FindAllString(content, -1) {
		add(w, "palavra deste arquivo", "palavra", w)
	}
	for _, kw := range langKeywords[lang] {
		add(kw, "palavra-chave "+lang, "palavra-chave", kw)
	}
	for _, sn := range langSnippets[lang] {
		add(sn[0], "trecho pronto (snippet)", "snippet", sn[1])
	}
	sort.Slice(out, func(i, j int) bool { return out[i]["label"].(string) < out[j]["label"].(string) })
	if len(out) > 40 {
		out = out[:40]
	}
	return out
}

func editorReferences(cfg *Config, symbol string) []symbolLoc {
	if !regexp.MustCompile(`^[A-Za-z_$][\w$]*$`).MatchString(symbol) {
		return nil
	}
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\b`)
	var out []symbolLoc
	for _, f := range walkProjectText(cfg, 800) {
		for i, line := range strings.Split(f.Content, "\n") {
			if re.MatchString(line) {
				out = append(out, symbolLoc{Path: f.Rel, Line: i + 1, Text: truncate(strings.TrimSpace(line), 160)})
				if len(out) >= 200 {
					return out
				}
			}
		}
	}
	return out
}

func renamePreview(cfg *Config, symbol, newName string) ([]map[string]any, error) {
	if !regexp.MustCompile(`^[A-Za-z_$][\w$]*$`).MatchString(symbol) ||
		!regexp.MustCompile(`^[A-Za-z_$][\w$]*$`).MatchString(newName) {
		return nil, fmt.Errorf("nome inválido (use letras, números e _ , começando com letra)")
	}
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(symbol) + `\b`)
	var files []map[string]any
	for _, f := range walkProjectText(cfg, 800) {
		count := len(re.FindAllString(f.Content, -1))
		if count == 0 {
			continue
		}
		newContent := re.ReplaceAllString(f.Content, newName)
		files = append(files, map[string]any{"path": f.Rel, "count": count,
			"diff": ideDiffOrEmpty(f.Content, newContent), "abs": f.Abs, "newContent": newContent})
	}
	return files, nil
}

func applyFileChanges(changes []map[string]any) error {
	cs := &checkpointSession{}
	for _, ch := range changes {
		abs, _ := ch["abs"].(string)
		content, _ := ch["newContent"].(string)
		if abs == "" {
			continue
		}
		cs.record(abs)
		if err := os.WriteFile(abs, []byte(content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func formatCode(path, content string) (string, string) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		if out, err := runFormatter("gofmt", nil, content); err == nil {
			return out, "gofmt"
		}
	case ".json":
		var v any
		if err := json.Unmarshal([]byte(content), &v); err == nil {
			if data, err := json.MarshalIndent(v, "", "  "); err == nil {
				return string(data) + "\n", "JSON (2 espaços)"
			}
		}
	case ".py":
		if out, err := runFormatter("black", []string{"-q", "-"}, content); err == nil {
			return out, "black"
		}
	}
	if out, err := runFormatter("prettier", []string{"--stdin-filepath", filepath.Base(path)}, content); err == nil {
		return out, "prettier"
	}
	// formatador básico próprio: apara espaços no fim e garante newline final
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], " \t")
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n") + "\n", "básico do FreeCode (instale gofmt/prettier/black pra formatação completa)"
}

func runFormatter(name string, args []string, content string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin = strings.NewReader(content)
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return "", fmt.Errorf("formatador falhou")
	}
	return string(out), nil
}

type diagnostic struct {
	Line     int    `json:"line"`
	Col      int    `json:"col"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
}

func editorDiagnostics(cfg *Config, path, content string, runTools bool) ([]diagnostic, string) {
	var out []diagnostic
	ext := strings.ToLower(filepath.Ext(path))
	// checagens leves próprias
	for i, line := range strings.Split(content, "\n") {
		if strings.Contains(line, "\t ") && ext != ".go" {
			// mistura tab/espaço: só aviso discreto, sem poluir
		}
		if len(line) > 220 {
			out = append(out, diagnostic{i + 1, 220, "info", "linha muito longa (" + fmt.Sprint(len(line)) + " caracteres)", "FreeCode"})
		}
	}
	switch ext {
	case ".json":
		var v any
		if err := json.Unmarshal([]byte(content), &v); err != nil {
			out = append(out, diagnostic{1, 1, "erro", "JSON inválido: " + err.Error(), "FreeCode"})
		}
	case ".go":
		if !strings.Contains(content, "package ") {
			out = append(out, diagnostic{1, 1, "erro", "arquivo Go sem declaração package", "FreeCode"})
		}
	}
	note := "Diagnósticos leves do FreeCode."
	if runTools {
		tool, args := "", []string{}
		switch ext {
		case ".go":
			tool, args = "go", []string{"vet", "./..."}
		case ".ts", ".tsx":
			tool, args = "npx", []string{"tsc", "--noEmit"}
		case ".py":
			tool, args = "python3", []string{"-m", "py_compile", path}
		case ".js", ".mjs":
			tool, args = "node", []string{"--check", path}
		}
		if tool == "" {
			note += " Sem ferramenta conhecida pra este tipo de arquivo."
		} else if _, err := exec.LookPath(tool); err != nil {
			note += " Ferramenta " + tool + " não encontrada neste computador."
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			cmd := exec.CommandContext(ctx, tool, args...)
			cmd.Dir = cfg.projectDir()
			outBytes, err := cmd.CombinedOutput()
			cancel()
			note += " Rodou " + tool + " " + strings.Join(args, " ") + "."
			if err != nil {
				lineRe := regexp.MustCompile(`(?m)(?:^|:)(\d+)(?::(\d+))?:\s*(.+)$`)
				parsed := 0
				for _, m := range lineRe.FindAllStringSubmatch(string(outBytes), -1) {
					ln, _ := strconv.Atoi(m[1])
					col, _ := strconv.Atoi(m[2])
					out = append(out, diagnostic{ln, col, "erro", truncate(strings.TrimSpace(m[3]), 200), tool})
					parsed++
					if parsed >= 50 {
						break
					}
				}
				if parsed == 0 {
					out = append(out, diagnostic{1, 1, "erro", truncate(strings.TrimSpace(string(outBytes)), 400), tool})
				}
			}
		}
	}
	return out, note
}

func debugToolsState() []map[string]any {
	tools := []struct{ name, bin, note string }{
		{"Delve (Go)", "dlv", "breakpoints em programas Go"},
		{"debugpy (Python)", "debugpy", "breakpoints em Python (pip install debugpy)"},
		{"Node inspect (JS/TS)", "node", "node --inspect com DevTools"},
		{"Testes do projeto", "go", "rodar testes com saída e pilha de erro clicável"},
	}
	var out []map[string]any
	for _, t := range tools {
		_, err := exec.LookPath(t.bin)
		out = append(out, map[string]any{"name": t.name, "available": err == nil, "note": t.note,
			"hint": map[bool]string{true: "instalado neste computador", false: "não encontrado — instale pra depurar com breakpoints"}[err == nil]})
	}
	return out
}
