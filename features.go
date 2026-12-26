package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

func containsFold(s, sub string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

/* ---------------- Diff visual ---------------- */

type DiffLine struct {
	Kind string `json:"kind"` // ctx | add | del
	Text string `json:"text"`
}

// computeDiff: diff linha a linha (LCS) com contexto limitado.
// Arquivos grandes demais caem pra resumo honesto (contagens + trechos).
func computeDiff(oldText, newText string) []DiffLine {
	oldLines := strings.Split(strings.ReplaceAll(oldText, "\r\n", "\n"), "\n")
	newLines := strings.Split(strings.ReplaceAll(newText, "\r\n", "\n"), "\n")
	if oldText == "" {
		oldLines = nil
	}
	if len(oldLines)*len(newLines) > 400000 {
		var out []DiffLine
		out = append(out, DiffLine{"ctx", fmt.Sprintf("… arquivo grande: %d linhas antes, %d depois (mostrando o começo) …", len(oldLines), len(newLines))})
		for i, l := range oldLines {
			if i >= 60 {
				break
			}
			out = append(out, DiffLine{"del", l})
		}
		for i, l := range newLines {
			if i >= 60 {
				break
			}
			out = append(out, DiffLine{"add", l})
		}
		return out
	}
	// LCS
	n, m := len(oldLines), len(newLines)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if oldLines[i] == newLines[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var full []DiffLine
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case oldLines[i] == newLines[j]:
			full = append(full, DiffLine{"ctx", oldLines[i]})
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			full = append(full, DiffLine{"del", oldLines[i]})
			i++
		default:
			full = append(full, DiffLine{"add", newLines[j]})
			j++
		}
	}
	for ; i < n; i++ {
		full = append(full, DiffLine{"del", oldLines[i]})
	}
	for ; j < m; j++ {
		full = append(full, DiffLine{"add", newLines[j]})
	}
	// Mantém só 3 linhas de contexto ao redor de mudanças.
	const ctxKeep = 3
	keep := make([]bool, len(full))
	for idx, l := range full {
		if l.Kind != "ctx" {
			for k := idx - ctxKeep; k <= idx+ctxKeep; k++ {
				if k >= 0 && k < len(full) {
					keep[k] = true
				}
			}
		}
	}
	var out []DiffLine
	skipped := 0
	flushSkip := func() {
		if skipped > 0 {
			out = append(out, DiffLine{"ctx", fmt.Sprintf("… %d linhas sem mudança …", skipped)})
			skipped = 0
		}
	}
	for idx, l := range full {
		if keep[idx] {
			flushSkip()
			out = append(out, l)
		} else {
			skipped++
		}
	}
	flushSkip()
	if len(out) > 400 {
		out = append(out[:400], DiffLine{"ctx", "… diff cortado (arquivo grande) …"})
	}
	return out
}

func diffSummary(diff []DiffLine) string {
	add, del := 0, 0
	for _, l := range diff {
		if l.Kind == "add" {
			add++
		} else if l.Kind == "del" {
			del++
		}
	}
	return fmt.Sprintf("+%d −%d linhas", add, del)
}

/* ---------------- Checkpoint + desfazer ---------------- */

type checkpointEntry struct {
	Path    string `json:"path"`
	Existed bool   `json:"existed"`
	Blob    string `json:"blob,omitempty"` // arquivo dentro da pasta do checkpoint
}

type checkpointManifest struct {
	ID      string            `json:"id"`
	Created string            `json:"created"`
	Entries []checkpointEntry `json:"entries"`
}

func checkpointsDir() string { return filepath.Join(homeDir(), "checkpoints") }

type checkpointSession struct {
	mu       sync.Mutex
	manifest *checkpointManifest
	seen     map[string]bool
}

// checkpointIndexMu serializa o índice global de checkpoints: vários
// modelos (Projeto v2, inclusive na mesma pasta) gravam checkpoint em
// paralelo e o load-modify-save do index.json não pode perder entrada
// nem apagar checkpoint que outro modelo acabou de criar.
var checkpointIndexMu sync.Mutex

// id devolve o ID do checkpoint desta sessão ("" se nada foi gravado).
func (cs *checkpointSession) id() string {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if cs.manifest == nil {
		return ""
	}
	return cs.manifest.ID
}

// record guarda o estado atual do arquivo ANTES da primeira alteração
// deste lote. Cria o checkpoint na primeira chamada.
func (cs *checkpointSession) record(absPath string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	if cs.seen == nil {
		cs.seen = map[string]bool{}
	}
	if cs.seen[absPath] {
		return
	}
	cs.seen[absPath] = true
	if cs.manifest == nil {
		// ID único mesmo com vários modelos gravando no mesmo segundo
		// (timestamp + aleatório; a pasta é criada de forma exclusiva).
		for {
			id := time.Now().Format("20060102-150405") + "-" + randomHex(6)
			if err := os.MkdirAll(checkpointsDir(), 0o700); err != nil {
				break
			}
			if err := os.Mkdir(filepath.Join(checkpointsDir(), id), 0o700); err == nil {
				cs.manifest = &checkpointManifest{ID: id, Created: time.Now().Format(time.RFC3339)}
				break
			}
			if _, err := os.Stat(filepath.Join(checkpointsDir(), id)); err != nil {
				// Erro que não é colisão: segue com o ID mesmo assim
				// (comportamento antigo, melhor esforço).
				cs.manifest = &checkpointManifest{ID: id, Created: time.Now().Format(time.RFC3339)}
				_ = os.MkdirAll(filepath.Join(checkpointsDir(), id), 0o700)
				break
			}
		}
		if cs.manifest == nil {
			cs.manifest = &checkpointManifest{ID: time.Now().Format("20060102-150405") + "-" + randomHex(6), Created: time.Now().Format(time.RFC3339)}
			_ = os.MkdirAll(filepath.Join(checkpointsDir(), cs.manifest.ID), 0o700)
		}
	}
	entry := checkpointEntry{Path: absPath}
	if data, err := os.ReadFile(absPath); err == nil {
		entry.Existed = true
		entry.Blob = fmt.Sprintf("blob-%d", len(cs.manifest.Entries))
		_ = os.WriteFile(filepath.Join(checkpointsDir(), cs.manifest.ID, entry.Blob), data, 0o600)
	}
	cs.manifest.Entries = append(cs.manifest.Entries, entry)
	data, _ := json.MarshalIndent(cs.manifest, "", "  ")
	_ = os.WriteFile(filepath.Join(checkpointsDir(), cs.manifest.ID, "manifest.json"), data, 0o600)
	// índice: pilha de checkpoints (máx. 10, apaga os velhos).
	// Sob a trava global: sessões paralelas não perdem entrada uma da
	// outra nem apagam o checkpoint recém-criado do colega.
	checkpointIndexMu.Lock()
	idx := loadCheckpointIndex()
	found := false
	for _, x := range idx {
		if x == cs.manifest.ID {
			found = true
		}
	}
	if !found {
		idx = append(idx, cs.manifest.ID)
	}
	for len(idx) > 10 {
		_ = os.RemoveAll(filepath.Join(checkpointsDir(), idx[0]))
		idx = idx[1:]
	}
	saveCheckpointIndex(idx)
	checkpointIndexMu.Unlock()
}

func loadCheckpointIndex() []string {
	data, err := os.ReadFile(filepath.Join(checkpointsDir(), "index.json"))
	if err != nil {
		return nil
	}
	var idx []string
	_ = json.Unmarshal(data, &idx)
	return idx
}

// saveCheckpointIndex grava o índice de forma atômica. Quem chama
// segura checkpointIndexMu (o .tmp é o mesmo pra todo mundo).
func saveCheckpointIndex(idx []string) {
	_ = writeJSONAtomic(filepath.Join(checkpointsDir(), "index.json"), idx)
}

// undoLastCheckpoint restaura o último lote de alterações.
func undoLastCheckpoint() (string, error) {
	checkpointIndexMu.Lock()
	defer checkpointIndexMu.Unlock()
	idx := loadCheckpointIndex()
	if len(idx) == 0 {
		return "", fmt.Errorf("nenhum checkpoint pra desfazer ainda")
	}
	id := idx[len(idx)-1]
	data, err := os.ReadFile(filepath.Join(checkpointsDir(), id, "manifest.json"))
	if err != nil {
		return "", fmt.Errorf("checkpoint ilegível: %w", err)
	}
	var man checkpointManifest
	if json.Unmarshal(data, &man) != nil {
		return "", fmt.Errorf("checkpoint corrompido")
	}
	var restored []string
	for _, e := range man.Entries {
		if e.Existed {
			blob, err := os.ReadFile(filepath.Join(checkpointsDir(), id, e.Blob))
			if err != nil {
				continue
			}
			_ = os.MkdirAll(filepath.Dir(e.Path), 0o755)
			if os.WriteFile(e.Path, blob, 0o644) == nil {
				restored = append(restored, filepath.Base(e.Path)+" (restaurado)")
			}
		} else {
			if os.Remove(e.Path) == nil {
				restored = append(restored, filepath.Base(e.Path)+" (removido, não existia)")
			}
		}
	}
	_ = os.RemoveAll(filepath.Join(checkpointsDir(), id))
	saveCheckpointIndex(idx[:len(idx)-1])
	if len(restored) == 0 {
		return "Checkpoint desfeito (nada precisou mudar).", nil
	}
	return "Desfeito: " + strings.Join(restored, ", ") + ".", nil
}

/* ---------------- Regras do projeto (FREECODE.md / AGENTS.md) ---------------- */

func projectRules(project string) (names []string, text string) {
	for _, name := range []string{"FREECODE.md", "AGENTS.md"} {
		data, err := os.ReadFile(filepath.Join(project, name))
		if err == nil && len(bytes.TrimSpace(data)) > 0 {
			names = append(names, name)
			text += "\n\n## Regras do projeto (" + name + ") — siga estas instruções do dono do projeto:\n" + truncate(string(data), 20000)
		}
	}
	return names, text
}

func projectRulesInfo(project string) map[string]any {
	names, _ := projectRules(project)
	if names == nil {
		names = []string{}
	}
	return map[string]any{"active": names}
}

/* ---------------- @arquivos ---------------- */

var skipDirs = map[string]bool{
	".git": true, "node_modules": true, "dist": true, "toolchain": true,
	"vendor": true, ".next": true, "__pycache__": true, ".venv": true, "build": true,
}

type projectFile struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

func listProjectFiles(project, query string) []projectFile {
	query = strings.ToLower(query)
	var out []projectFile
	root := project
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(root, path)
		if rerr != nil || rel == "." {
			return nil
		}
		if d.IsDir() && skipDirs[d.Name()] {
			return filepath.SkipDir
		}
		if strings.HasPrefix(d.Name(), ".") && d.Name() != ".github" {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if query == "" || strings.Contains(strings.ToLower(relSlash), query) {
			out = append(out, projectFile{relSlash, d.IsDir()})
		}
		if len(out) > 600 {
			return filepath.SkipAll
		}
		return nil
	})
	sort.Slice(out, func(a, b int) bool {
		if len(out[a].Path) != len(out[b].Path) {
			return len(out[a].Path) < len(out[b].Path)
		}
		return out[a].Path < out[b].Path
	})
	if len(out) > 30 {
		out = out[:30]
	}
	if out == nil {
		out = []projectFile{}
	}
	return out
}

// attachFilesContext lê os arquivos anexados com @ (só dentro do projeto,
// limites honestos) e monta o bloco de contexto pra mensagem.
func attachFilesContext(project string, paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	var b strings.Builder
	total := 0
	for _, p := range paths {
		abs, inside := resolvePath(project, p)
		if !inside {
			b.WriteString(fmt.Sprintf("\n[arquivo @%s ignorado: fora da pasta do projeto]\n", p))
			continue
		}
		info, err := os.Stat(abs)
		if err != nil {
			b.WriteString(fmt.Sprintf("\n[arquivo @%s não encontrado]\n", p))
			continue
		}
		if info.IsDir() {
			entries, _ := os.ReadDir(abs)
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			b.WriteString(fmt.Sprintf("\n[Pasta @%s contém: %s]\n", p, strings.Join(names, ", ")))
			continue
		}
		if info.Size() > 200*1024 {
			b.WriteString(fmt.Sprintf("\n[arquivo @%s grande demais pra anexar (%d KB, limite 200 KB)]\n", p, info.Size()/1024))
			continue
		}
		data, err := os.ReadFile(abs)
		if err != nil || bytes.Contains(data, []byte{0}) {
			b.WriteString(fmt.Sprintf("\n[arquivo @%s é binário ou ilegível, não anexado]\n", p))
			continue
		}
		content := truncate(string(data), 100000)
		if total+len(content) > 120000 {
			b.WriteString("\n[limite total de contexto @ atingido; arquivos restantes não anexados]\n")
			break
		}
		total += len(content)
		b.WriteString(fmt.Sprintf("\n\n--- Arquivo anexado @%s ---\n%s\n--- fim de @%s ---\n", p, content, p))
	}
	if b.Len() == 0 {
		return ""
	}
	return "\n\nContexto anexado pelo usuário com @:" + b.String()
}

var atTokenRe = regexp.MustCompile(`@([A-Za-z0-9_./\\-]+)`)

// expandAtMentions (CLI): @caminho vira contexto anexado.
func expandAtMentions(project, text string) string {
	var paths []string
	for _, m := range atTokenRe.FindAllStringSubmatch(text, -1) {
		p := strings.TrimRight(m[1], ".,;:)")
		if _, err := os.Stat(filepath.Join(project, p)); err == nil {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return text
	}
	return text + attachFilesContext(project, paths)
}

/* ---------------- Compactação de conversa ---------------- */

func historyChars(history []Message) int {
	n := 0
	for _, m := range history {
		n += len(m.Content)
	}
	return n
}

var filePathRe = regexp.MustCompile(`[\w./\\-]+\.(go|js|ts|tsx|jsx|py|html|css|json|md|txt|java|kt|rs|c|cpp|h|sh|ps1|yml|yaml|toml)`)

// compactHistory resume as mensagens antigas localmente (sem gastar
// chamada de modelo), preservando pedidos, decisões e arquivos citados,
// e mantém as últimas mensagens na íntegra.
func compactHistory(history []Message) ([]Message, bool) {
	const keepLast = 4
	if len(history) <= keepLast+2 {
		return history, false
	}
	old := history[:len(history)-keepLast]
	recent := history[len(history)-keepLast:]
	var pedidos, decisoes []string
	files := map[string]bool{}
	for _, m := range old {
		text := strings.TrimSpace(m.Content)
		if text == "" {
			continue
		}
		for _, f := range filePathRe.FindAllString(text, -1) {
			files[f] = true
		}
		first := strings.SplitN(text, "\n", 2)[0]
		if len(first) > 220 {
			first = first[:220] + "…"
		}
		switch m.Role {
		case "user":
			if !strings.HasPrefix(first, "[Resumo da conversa") {
				pedidos = append(pedidos, "- "+first)
			}
		case "assistant":
			decisoes = append(decisoes, "- "+first)
		case "tool":
			decisoes = append(decisoes, "- ferramenta "+m.Name+": "+first)
		}
	}
	var fileList []string
	for f := range files {
		fileList = append(fileList, f)
	}
	sort.Strings(fileList)
	if len(fileList) > 30 {
		fileList = fileList[:30]
	}
	summary := "[Resumo da conversa compactada — contexto anterior resumido automaticamente pra caber no modelo]\n"
	if len(pedidos) > 0 {
		summary += "Pedidos do usuário:\n" + strings.Join(pedidos, "\n") + "\n"
	}
	if len(decisoes) > 0 {
		if len(decisoes) > 20 {
			decisoes = decisoes[len(decisoes)-20:]
		}
		summary += "O que foi feito/decidido:\n" + strings.Join(decisoes, "\n") + "\n"
	}
	if len(fileList) > 0 {
		summary += "Arquivos citados: " + strings.Join(fileList, ", ") + "\n"
	}
	summary = truncate(summary, 6000)
	out := []Message{{Role: "user", Content: summary}}
	out = append(out, recent...)
	return out, true
}

/* ---------------- Detecção de comando de testes ---------------- */

func detectTestCommand(project string) string {
	if data, err := os.ReadFile(filepath.Join(project, "package.json")); err == nil {
		var pkg struct {
			Scripts map[string]string `json:"scripts"`
		}
		if json.Unmarshal(data, &pkg) == nil && pkg.Scripts["test"] != "" &&
			!strings.Contains(pkg.Scripts["test"], "no test specified") {
			return "npm test"
		}
	}
	if _, err := os.Stat(filepath.Join(project, "go.mod")); err == nil {
		return "go test ./..."
	}
	if _, err := os.Stat(filepath.Join(project, "Cargo.toml")); err == nil {
		return "cargo test"
	}
	for _, name := range []string{"pytest.ini", "pyproject.toml", "setup.cfg"} {
		if _, err := os.Stat(filepath.Join(project, name)); err == nil {
			return "pytest"
		}
	}
	if data, err := os.ReadFile(filepath.Join(project, "Makefile")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "test:") {
				return "make test"
			}
		}
	}
	return ""
}
