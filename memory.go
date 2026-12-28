package main

/* Memória do projeto (v0.6): notas com proveniência, por projeto.

   Cada projeto tem seu arquivo em ~/.freecode/memory/<hash>.json
   (hash do caminho absoluto). Nota guarda título, corpo, tags,
   ligações automáticas (tag compartilhada ou menção ao título),
   fonte (quem/onde registrou: "manual", "agente", URL importada...)
   e data. O agente consulta/registra pelas ferramentas memory_search
   e memory_add; memoryContext injeta as notas relevantes no prompt. */

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

type memoryNote struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Tags    []string `json:"tags"`
	Links   []string `json:"links"`
	Source  string   `json:"source"`
	Created int64    `json:"created"`
	// v1.6: tipo da memória (decisao|erro|preferencia|arquivo|tentativa|nota)
	Kind    string `json:"kind,omitempty"`
	Updated int64  `json:"updated,omitempty"`
}

type memoryStore struct {
	Project string       `json:"project"`
	Notes   []memoryNote `json:"notes,omitempty"`
}

var memoryMu sync.Mutex

func memoryFileFor(projectDir string) string {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		abs = filepath.Clean(projectDir)
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(homeDir(), "memory", hex.EncodeToString(sum[:])+".json")
}

func loadMemoryStore(projectDir string) memoryStore {
	var st memoryStore
	studioReadJSON(memoryFileFor(projectDir), &st)
	if st.Project == "" {
		st.Project = projectDir
	}
	return st
}

func saveMemoryStore(projectDir string, st memoryStore) error {
	return studioWriteJSON(memoryFileFor(projectDir), st)
}

func normalizeTags(tags []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, t := range tags {
		t = strings.TrimSpace(strings.ToLower(t))
		t = strings.TrimPrefix(t, "#")
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, studioTruncate(t, 40))
		if len(out) >= 12 {
			break
		}
	}
	return out
}

// v1.6: memória NUNCA guarda segredo. Padrões fortes de chave/token/
// senha são bloqueados em qualquer caminho (manual, agente, importação).
var memorySecretRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(sk-[A-Za-z0-9_\-]{16,}|ghp_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,}|AKIA[0-9A-Z]{16}|xox[baprs]-[A-Za-z0-9\-]{10,}|nvapi-[A-Za-z0-9_\-]{16,}|AIza[0-9A-Za-z_\-]{20,}|glpat-[A-Za-z0-9_\-]{16,})`),
	regexp.MustCompile(`-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\b(api[_-]?key|access[_-]?token|auth[_-]?token|senha|password|passwd|secret)\s*[:=]\s*\S{6,}`),
	regexp.MustCompile(`(?i)\bbearer\s+[A-Za-z0-9_\-\.]{24,}`),
}

func memorySecretFound(text string) bool {
	for _, re := range memorySecretRes {
		if re.MatchString(text) {
			return true
		}
	}
	return false
}

var errMemorySecret = fmt.Errorf("isso parece conter chave/token/senha — memória nunca guarda segredo. Apague o segredo do texto e tente de novo (chave vai em Configurações → API Keys)")

func normalizeMemoryKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "decisao", "decisão":
		return "decisao"
	case "erro":
		return "erro"
	case "preferencia", "preferência":
		return "preferencia"
	case "arquivo":
		return "arquivo"
	case "tentativa":
		return "tentativa"
	default:
		return "nota"
	}
}

// addMemoryNote grava a nota e liga automaticamente: tag compartilhada
// ou menção ao título (nos dois sentidos). Devolve a nota gravada.
func addMemoryNote(projectDir, title, body string, tags []string, source string) (memoryNote, error) {
	return addMemoryNoteKind(projectDir, title, body, tags, source, "nota")
}

func addMemoryNoteKind(projectDir, title, body string, tags []string, source, kind string) (memoryNote, error) {
	if memorySecretFound(title + "\n" + body) {
		return memoryNote{}, errMemorySecret
	}
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" && body == "" {
		return memoryNote{}, fmt.Errorf("a nota precisa de título ou texto")
	}
	if title == "" {
		title = studioTruncate(firstLine(body), 90)
	}
	if source == "" {
		source = "manual"
	}
	note := memoryNote{
		ID:      studioNewID("mem"),
		Title:   studioTruncate(title, 160),
		Body:    studioTruncate(body, 20000),
		Tags:    normalizeTags(tags),
		Links:   []string{},
		Source:  studioTruncate(source, 300),
		Created: time.Now().Unix(),
		Kind:    normalizeMemoryKind(kind),
	}
	memoryMu.Lock()
	defer memoryMu.Unlock()
	st := loadMemoryStore(projectDir)
	newText := studioNormalize(note.Title + "\n" + note.Body)
	for i := range st.Notes {
		other := &st.Notes[i]
		linked := false
		for _, t := range note.Tags {
			for _, ot := range other.Tags {
				if t == ot {
					linked = true
				}
			}
		}
		if !linked && len([]rune(other.Title)) >= 3 && strings.Contains(newText, studioNormalize(other.Title)) {
			linked = true
		}
		if !linked && len([]rune(note.Title)) >= 3 && strings.Contains(studioNormalize(other.Title+"\n"+other.Body), studioNormalize(note.Title)) {
			linked = true
		}
		if linked {
			note.Links = append(note.Links, other.ID)
			if !containsString(other.Links, note.ID) {
				other.Links = append(other.Links, note.ID)
			}
		}
	}
	st.Notes = append(st.Notes, note)
	if err := saveMemoryStore(projectDir, st); err != nil {
		return memoryNote{}, err
	}
	return note, nil
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimLeft(line, "#> -*"))
		if line != "" {
			return line
		}
	}
	return ""
}

// searchMemoryNotes filtra por texto/tag (sem acento, sem caixa).
// q vazio = todas, mais recentes primeiro.
func searchMemoryNotes(projectDir, q string) []memoryNote {
	memoryMu.Lock()
	defer memoryMu.Unlock()
	st := loadMemoryStore(projectDir)
	needle := studioNormalize(strings.TrimSpace(strings.TrimPrefix(q, "#")))
	out := []memoryNote{}
	for _, n := range st.Notes {
		if n.Tags == nil {
			n.Tags = []string{}
		}
		if n.Links == nil {
			n.Links = []string{}
		}
		if needle != "" {
			hay := studioNormalize(n.Title + "\n" + n.Body + "\n" + strings.Join(n.Tags, " ") + "\n" + n.Source)
			if !strings.Contains(hay, needle) {
				continue
			}
		}
		out = append(out, n)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Created > out[b].Created })
	return out
}

var memoryStopwords = map[string]bool{
	"para": true, "como": true, "que": true, "com": true, "uma": true, "uns": true,
	"umas": true, "dos": true, "das": true, "por": true, "pelo": true, "pela": true,
	"isso": true, "esse": true, "essa": true, "este": true, "esta": true, "aqui": true,
	"agora": true, "mais": true, "muito": true, "sobre": true, "quando": true,
	"onde": true, "qual": true, "quais": true, "quem": true, "voce": true,
	"pode": true, "quer": true, "quero": true, "faz": true, "fazer": true,
	"the": true, "and": true, "for": true, "with": true, "this": true, "that": true,
}

// memoryContext: bloco curto com as notas relevantes ao texto do
// usuário (máx. ~1500 caracteres) ou "" se nada relevante.
func memoryContext(cfg *Config, userText string) string {
	if cfg == nil || strings.TrimSpace(userText) == "" {
		return ""
	}
	words := map[string]bool{}
	for _, w := range strings.FieldsFunc(studioNormalize(userText), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if len(w) >= 3 && !memoryStopwords[w] {
			words[w] = true
		}
	}
	if len(words) == 0 {
		return ""
	}
	type scored struct {
		note   memoryNote
		score  int
		escopo string
	}
	var hits []scored
	// v1.6: memória do projeto + memória geral do usuário.
	type escopedNote struct {
		n      memoryNote
		escopo string
	}
	var all []escopedNote
	for _, n := range searchMemoryNotes(cfg.projectDir(), "") {
		all = append(all, escopedNote{n, "projeto"})
	}
	for _, n := range searchMemoryNotes(memoryGlobalDir(), "") {
		all = append(all, escopedNote{n, "geral"})
	}
	for _, en := range all {
		n := en.n
		title := studioNormalize(n.Title)
		body := studioNormalize(n.Body)
		tags := studioNormalize(strings.Join(n.Tags, " "))
		score := 0
		for w := range words {
			if strings.Contains(title, w) {
				score += 3
			}
			if strings.Contains(tags, w) {
				score += 2
			}
			if strings.Contains(body, w) {
				score++
			}
		}
		if score > 0 {
			hits = append(hits, scored{n, score, en.escopo})
		}
	}
	if len(hits) == 0 {
		return ""
	}
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].score != hits[b].score {
			return hits[a].score > hits[b].score
		}
		return hits[a].note.Created > hits[b].note.Created
	})
	if len(hits) > 5 {
		hits = hits[:5]
	}
	var b strings.Builder
	header := "\nMEMÓRIA (projeto + geral; decisões/erros/preferências registrados antes; use como contexto, pode estar desatualizado — confira no código quando importar. Quando usar uma memória na resposta, cite assim: [memória: título]. Nunca registre segredo/chave/senha na memória):"
	b.WriteString(header)
	for _, h := range hits {
		kind := h.note.Kind
		if kind == "" {
			kind = "nota"
		}
		line := fmt.Sprintf("\n- [%s] (%s/%s) %s (fonte: %s)", h.note.Title, h.escopo, kind, studioTruncate(strings.Join(strings.Fields(h.note.Body), " "), 260), h.note.Source)
		if b.Len()+len(line) > 1800 {
			break
		}
		b.WriteString(line)
	}
	if b.Len() <= len(header) {
		return ""
	}
	return studioTruncate(b.String(), 1800)
}

/* Ferramentas do agente */

func memoryToolDefs() []ToolDef {
	str := map[string]any{"type": "string"}
	return []ToolDef{
		toolDef("memory_search", "Consulta a memória do projeto (notas registradas antes: decisões, fatos, preferências). Use antes de perguntar de novo algo que já pode ter sido decidido.", map[string]any{
			"query": map[string]any{"type": "string", "description": "Texto ou tag pra procurar (vazio = notas recentes)"},
		}, nil),
		toolDef("memory_add", "Registra na memória (decisão tomada, erro corrigido, preferência do usuário, arquivo importante, tentativa que falhou) pra lembrar nas próximas conversas. kind: decisao|erro|preferencia|arquivo|tentativa|nota. escopo: projeto (padrão) ou geral (vale pra todos os projetos). Não registre segredo/chave/senha — é bloqueado.", map[string]any{
			"title":  str,
			"body":   str,
			"kind":   str,
			"escopo": str,
			"tags":   map[string]any{"type": "array", "items": str, "description": "Tags curtas pra achar depois"},
		}, []string{"title", "body"}),
	}
}

// runMemoryTool executa sem aprovação: é memória local do projeto.
func runMemoryTool(cfg *Config, name string, args map[string]any) string {
	if cfg == nil {
		return "Erro: memória indisponível sem projeto."
	}
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return v
		}
		return ""
	}
	switch name {
	case "memory_search":
		notes := searchMemoryNotes(cfg.projectDir(), get("query"))
		notes = append(notes, searchMemoryNotes(memoryGlobalDir(), get("query"))...)
		if len(notes) == 0 {
			return "Nenhuma nota na memória (projeto + geral) pra essa busca."
		}
		if len(notes) > 10 {
			notes = notes[:10]
		}
		var b strings.Builder
		b.WriteString(fmt.Sprintf("%d nota(s) na memória do projeto:\n", len(notes)))
		for _, n := range notes {
			b.WriteString(fmt.Sprintf("\n## %s (fonte: %s, %s)\n%s\n", n.Title, n.Source, time.Unix(n.Created, 0).Format("2006-01-02"), studioTruncate(n.Body, 800)))
			if len(n.Tags) > 0 {
				b.WriteString("Tags: " + strings.Join(n.Tags, ", ") + "\n")
			}
		}
		return studioTruncate(b.String(), 9000)
	case "memory_add":
		var tags []string
		switch raw := args["tags"].(type) {
		case []any:
			for _, t := range raw {
				if s, ok := t.(string); ok {
					tags = append(tags, s)
				}
			}
		case string:
			tags = strings.Split(raw, ",")
		}
		dir, escopo := cfg.projectDir(), "projeto"
		if get("escopo") == "geral" {
			dir, escopo = memoryGlobalDir(), "geral"
		}
		note, err := addMemoryNoteKind(dir, get("title"), get("body"), tags, "agente", get("kind"))
		if err != nil {
			return "Erro ao registrar na memória: " + err.Error()
		}
		return fmt.Sprintf("Memória registrada (%s/%s): \"%s\" (id %s, %d ligação(ões) automática(s)).", escopo, note.Kind, note.Title, note.ID, len(note.Links))
	}
	return "Ferramenta de memória desconhecida: " + name
}

/* Importação de URL (mesma proteção SSRF do web_fetch) */

var memoryTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
var memorySentenceRe = regexp.MustCompile(`[^.!?]+[.!?]+`)

// fetchMemoryURL baixa página pública com a mesma validação do
// web_fetch (validatePublicURL, inclusive nos redirecionamentos).
func fetchMemoryURL(raw string) (title, text string, err error) {
	u, err := validatePublicURL(raw)
	if err != nil {
		return "", "", fmt.Errorf("leitura bloqueada: %s (só páginas públicas http/https, nunca rede local)", err)
	}
	client := &http.Client{
		Timeout: 25 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("redirecionamentos demais")
			}
			_, err := validatePublicURL(req.URL.String())
			return err
		},
	}
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("não consegui ler a página: %s", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", "", fmt.Errorf("a página respondeu HTTP %d", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "text/") && !strings.Contains(ct, "json") && !strings.Contains(ct, "xml") {
		return "", "", fmt.Errorf("esse endereço não é uma página de texto (%s)", ct)
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if m := memoryTitleRe.FindSubmatch(body); m != nil {
		title = strings.Join(strings.Fields(stripHTML(string(m[1]))), " ")
	}
	text = stripHTML(string(body))
	if strings.TrimSpace(text) == "" {
		return "", "", fmt.Errorf("a página não tinha texto legível (pode ser um app que só monta no navegador)")
	}
	if title == "" {
		title = firstLine(text)
	}
	if title == "" {
		if parsed, perr := url.Parse(raw); perr == nil {
			title = parsed.Host
		}
	}
	return studioTruncate(title, 160), text, nil
}

// extractiveSummary: primeiras frases até ~600 caracteres.
func extractiveSummary(text string) string {
	flat := strings.Join(strings.Fields(text), " ")
	sentences := memorySentenceRe.FindAllString(flat, -1)
	if len(sentences) == 0 {
		return studioTruncate(flat, 600)
	}
	var b strings.Builder
	for _, s := range sentences {
		s = strings.TrimSpace(s)
		if len(s) < 25 {
			continue // fragmento de menu/cabeçalho
		}
		if b.Len() > 0 && b.Len()+len(s)+1 > 600 {
			break
		}
		if b.Len() > 0 {
			b.WriteString(" ")
		}
		b.WriteString(s)
		if b.Len() >= 400 {
			break
		}
	}
	if b.Len() == 0 {
		return studioTruncate(flat, 600)
	}
	return b.String()
}

/* Rotas */

func registerMemoryRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/memory", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"notes": searchMemoryNotes(s.cfg.projectDir(), r.URL.Query().Get("q"))})
	})

	mux.HandleFunc("/api/memory/add", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title  string   `json:"title"`
			Body   string   `json:"body"`
			Tags   []string `json:"tags"`
			Source string   `json:"source"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		note, err := addMemoryNote(s.cfg.projectDir(), in.Title, in.Body, in.Tags, in.Source)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "note": note})
	})

	mux.HandleFunc("/api/memory/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		memoryMu.Lock()
		defer memoryMu.Unlock()
		st := loadMemoryStore(s.cfg.projectDir())
		kept := make([]memoryNote, 0, len(st.Notes))
		removed := false
		for _, n := range st.Notes {
			if n.ID == in.ID {
				removed = true
				continue
			}
			// limpa ligação apontando pra nota apagada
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
			studioWriteError(w, 404, "Nota não encontrada: "+in.ID)
			return
		}
		st.Notes = kept
		if err := saveMemoryStore(s.cfg.projectDir(), st); err != nil {
			studioWriteError(w, 500, "Não consegui apagar a nota: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/memory/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text string `json:"text"`
			URL  string `json:"url"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.URL) != "" {
			title, text, err := fetchMemoryURL(strings.TrimSpace(in.URL))
			if err != nil {
				studioWriteError(w, 400, err.Error())
				return
			}
			body := extractiveSummary(text) + "\n\nFonte: " + strings.TrimSpace(in.URL)
			note, err := addMemoryNote(s.cfg.projectDir(), title, body, []string{"importado", "web"}, strings.TrimSpace(in.URL))
			if err != nil {
				studioWriteError(w, 500, err.Error())
				return
			}
			writeJSON(w, map[string]any{"ok": true, "note": note})
			return
		}
		if strings.TrimSpace(in.Text) == "" {
			studioWriteError(w, 400, "Informe um texto ou uma URL pra importar.")
			return
		}
		note, err := addMemoryNote(s.cfg.projectDir(), firstLine(in.Text), in.Text, []string{"importado"}, "texto importado")
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "note": note})
	})

	mux.HandleFunc("/api/memory/graph", func(w http.ResponseWriter, r *http.Request) {
		notes := searchMemoryNotes(s.cfg.projectDir(), "")
		type graphNode struct {
			ID    string   `json:"id"`
			Title string   `json:"title"`
			Tags  []string `json:"tags"`
		}
		type graphEdge struct {
			From string `json:"from"`
			To   string `json:"to"`
		}
		nodes := []graphNode{}
		edges := []graphEdge{}
		exists := map[string]bool{}
		for _, n := range notes {
			exists[n.ID] = true
			nodes = append(nodes, graphNode{n.ID, n.Title, n.Tags})
		}
		seen := map[string]bool{}
		for _, n := range notes {
			for _, l := range n.Links {
				if !exists[l] || l == n.ID {
					continue
				}
				a, b := n.ID, l
				if a > b {
					a, b = b, a
				}
				key := a + "|" + b
				if seen[key] {
					continue
				}
				seen[key] = true
				edges = append(edges, graphEdge{a, b})
			}
		}
		writeJSON(w, map[string]any{"nodes": nodes, "edges": edges})
	})

}
