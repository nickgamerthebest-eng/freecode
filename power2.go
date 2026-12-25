package main

/* Power (v0.7), parte 2: codemaps, gravar cliques → skill, navegador
   anti-anúncio, cópia isolada Git, Android via USB e publicar na VPS.

   Integração (pai): stripAds(html) + browserDomainAllowed(url) entram
   no fetchBrowserPage/parseBrowserPage de browser.go; o rascunho do
   recorder nasce com "enabled: false" no frontmatter — parseSkillFile/
   userSkills (skills.go) precisam respeitar isso pra skill gravada só
   valer depois da revisão do usuário. */

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

/* ---------------- 6. Codemaps ---------------- */

type codemapNode struct {
	ID         string `json:"id"` // caminho relativo
	Label      string `json:"label"`
	Package    string `json:"package"` // pasta (pacote)
	Lang       string `json:"lang"`
	Lines      int    `json:"lines"`
	Bytes      int64  `json:"bytes"`
	Imports    int    `json:"imports"`    // arestas saindo
	ImportedBy int    `json:"importedBy"` // arestas chegando
}

type codemapEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"` // import | include | reference
}

var codemapLangs = map[string]string{
	".go": "Go", ".js": "JavaScript", ".mjs": "JavaScript", ".ts": "TypeScript",
	".tsx": "TypeScript", ".jsx": "JavaScript", ".py": "Python", ".java": "Java",
	".kt": "Kotlin", ".rs": "Rust", ".c": "C", ".h": "C", ".cpp": "C++",
	".cs": "C#", ".rb": "Ruby", ".php": "PHP", ".html": "HTML", ".css": "CSS",
	".vue": "Vue", ".svelte": "Svelte", ".swift": "Swift",
}

var (
	codemapGoImportRe = regexp.MustCompile(`(?m)^\s*(?:import\s+)?(?:[\w.]+\s+)?"([^"]+)"`)
	codemapJSImportRe = regexp.MustCompile(`(?:from\s+|require\(\s*|import\s*\(\s*|import\s+)['"]([^'"]+)['"]`)
	codemapPyImportRe = regexp.MustCompile(`(?m)^\s*(?:from\s+([\w.]+)\s+import|import\s+([\w.]+))`)
	codemapRefRe      = regexp.MustCompile(`(?:src|href)\s*=\s*["']([^"']+)["']`)
	codemapIncludeRe  = regexp.MustCompile(`(?m)^\s*#include\s*"([^"]+)"`)
	codemapGoModuleRe = regexp.MustCompile(`(?m)^module\s+(\S+)`)
)

// buildCodemap monta o grafo de arquivos do projeto: nós por arquivo,
// arestas por import/include/referência simples (Go/JS/TS/Python/C/HTML).
// Limites: 600 nós, leitura de até 512 KB por arquivo pra achar imports.
func buildCodemap(projectDir string) map[string]any {
	files := powerWalkFiles(projectDir, 20000)
	var code []powerFileInfo
	for _, f := range files {
		if _, ok := codemapLangs[strings.ToLower(filepath.Ext(f.Rel))]; ok {
			code = append(code, f)
		}
	}
	sort.Slice(code, func(a, b int) bool { return code[a].Rel < code[b].Rel })
	truncated := false
	if len(code) > 600 {
		code = code[:600]
		truncated = true
	}
	byRel := map[string]bool{}
	byDirGo := map[string][]string{} // pasta -> arquivos .go (pra resolver import Go local)
	for _, f := range code {
		byRel[f.Rel] = true
		if strings.HasSuffix(f.Rel, ".go") {
			dir := path.Dir(f.Rel)
			byDirGo[dir] = append(byDirGo[dir], f.Rel)
		}
	}
	module := ""
	if data, err := os.ReadFile(filepath.Join(projectDir, "go.mod")); err == nil {
		if m := codemapGoModuleRe.FindSubmatch(data); m != nil {
			module = string(m[1])
		}
	}

	nodes := map[string]*codemapNode{}
	var nodeOrder []string
	edgeSeen := map[string]bool{}
	var edges []codemapEdge
	addEdge := func(from, to, kind string) {
		if from == to || !byRel[to] {
			return
		}
		key := from + "->" + to + "|" + kind
		if edgeSeen[key] {
			return
		}
		edgeSeen[key] = true
		edges = append(edges, codemapEdge{From: from, To: to, Kind: kind})
	}

	for _, f := range code {
		ext := strings.ToLower(filepath.Ext(f.Rel))
		node := &codemapNode{
			ID: f.Rel, Label: path.Base(f.Rel), Package: path.Dir(f.Rel),
			Lang: codemapLangs[ext], Bytes: f.Size,
		}
		nodes[f.Rel] = node
		nodeOrder = append(nodeOrder, f.Rel)
		if f.Size > 512*1024 {
			continue
		}
		data, err := os.ReadFile(f.Abs)
		if err != nil {
			continue
		}
		content := string(data)
		node.Lines = strings.Count(content, "\n") + 1
		dir := path.Dir(f.Rel)
		switch ext {
		case ".go":
			for _, m := range codemapGoImportRe.FindAllStringSubmatch(content, -1) {
				imp := m[1]
				local := ""
				if module != "" && (imp == module || strings.HasPrefix(imp, module+"/")) {
					local = strings.TrimPrefix(strings.TrimPrefix(imp, module), "/")
					if local == "" {
						local = "."
					}
				}
				if local == "" {
					continue // stdlib/externo: não vira nó
				}
				targets := byDirGo[local]
				if len(targets) > 10 {
					targets = targets[:10]
				}
				for _, t := range targets {
					addEdge(f.Rel, t, "import")
				}
			}
		case ".js", ".mjs", ".ts", ".tsx", ".jsx", ".vue", ".svelte":
			for _, m := range codemapJSImportRe.FindAllStringSubmatch(content, -1) {
				if t := resolveCodemapRef(dir, m[1], byRel); t != "" {
					addEdge(f.Rel, t, "import")
				}
			}
		case ".py":
			for _, m := range codemapPyImportRe.FindAllStringSubmatch(content, -1) {
				mod := m[1]
				if mod == "" {
					mod = m[2]
				}
				rel := strings.ReplaceAll(mod, ".", "/")
				for _, cand := range []string{
					path.Join(dir, rel+".py"), rel + ".py",
					path.Join(dir, rel, "__init__.py"), path.Join(rel, "__init__.py"),
				} {
					if byRel[cand] {
						addEdge(f.Rel, cand, "import")
						break
					}
				}
			}
		case ".c", ".h", ".cpp":
			for _, m := range codemapIncludeRe.FindAllStringSubmatch(content, -1) {
				if t := resolveCodemapRef(dir, m[1], byRel); t != "" {
					addEdge(f.Rel, t, "include")
				}
			}
		case ".html", ".css":
			for _, m := range codemapRefRe.FindAllStringSubmatch(content, -1) {
				if t := resolveCodemapRef(dir, m[1], byRel); t != "" {
					addEdge(f.Rel, t, "reference")
				}
			}
		}
	}
	for _, e := range edges {
		if n := nodes[e.From]; n != nil {
			n.Imports++
		}
		if n := nodes[e.To]; n != nil {
			n.ImportedBy++
		}
	}
	nodeList := make([]codemapNode, 0, len(nodeOrder))
	byLang := map[string]int{}
	byPackage := map[string]int{}
	totalLines := 0
	for _, id := range nodeOrder {
		n := nodes[id]
		nodeList = append(nodeList, *n)
		byLang[n.Lang]++
		byPackage[n.Package]++
		totalLines += n.Lines
	}
	largest := append([]codemapNode(nil), nodeList...)
	sort.Slice(largest, func(a, b int) bool { return largest[a].Bytes > largest[b].Bytes })
	if len(largest) > 10 {
		largest = largest[:10]
	}
	if edges == nil {
		edges = []codemapEdge{}
	}
	return map[string]any{
		"ok":        true,
		"nodes":     nodeList,
		"edges":     edges,
		"truncated": truncated,
		"summary": map[string]any{
			"files": len(nodeList), "edges": len(edges), "lines": totalLines,
			"byLang": byLang, "byPackage": byPackage, "largest": largest,
		},
	}
}

// resolveCodemapRef resolve referência relativa (./x, ../x) pros arquivos
// conhecidos, tentando extensões e index.*. "" = externo/não achou.
func resolveCodemapRef(dir, ref string, byRel map[string]bool) string {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") ||
		strings.HasPrefix(ref, "//") || strings.HasPrefix(ref, "#") || strings.HasPrefix(ref, "data:") {
		return ""
	}
	if i := strings.IndexAny(ref, "?#"); i >= 0 {
		ref = ref[:i]
	}
	base := ref
	if strings.HasPrefix(ref, "./") || strings.HasPrefix(ref, "../") || !strings.Contains(ref, "/") {
		base = path.Join(dir, ref)
	} else if !strings.HasPrefix(ref, "/") {
		// caminho sem ./ pode ser relativo à pasta ou à raiz: tenta os dois
		if t := resolveCodemapRef(dir, "./"+ref, byRel); t != "" {
			return t
		}
		base = path.Clean(ref)
	} else {
		base = strings.TrimPrefix(path.Clean(ref), "/")
	}
	candidates := []string{base}
	for _, ext := range []string{".js", ".ts", ".tsx", ".jsx", ".mjs", ".py", ".go", ".css", ".html", ".json"} {
		candidates = append(candidates, base+ext)
	}
	for _, ext := range []string{".js", ".ts", ".tsx", ".jsx"} {
		candidates = append(candidates, path.Join(base, "index"+ext))
	}
	for _, c := range candidates {
		if byRel[c] {
			return c
		}
	}
	return ""
}

/* ---------------- 7. Gravar cliques → skill (rascunho) ---------------- */

type recorderStep struct {
	Type     string `json:"type"` // click | type | navigate | key | wait | select | submit
	Selector string `json:"selector"`
	Text     string `json:"text"`
	URL      string `json:"url"`
	Value    string `json:"value"`
}

type recorderDraft struct {
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Desc    string `json:"desc"`
	Path    string `json:"path"`
	Enabled bool   `json:"enabled"`
	Steps   int    `json:"steps"`
}

// saveRecorderSkill gera ~/.freecode/skills/<slug>/SKILL.md como
// RASCUNHO (enabled: false) pra revisão humana antes de valer.
func saveRecorderSkill(name string, steps []recorderStep) (recorderDraft, error) {
	slug := skillSlug(name)
	if slug == "" {
		return recorderDraft{}, fmt.Errorf("dê um nome pra skill gravada")
	}
	if len(steps) == 0 {
		return recorderDraft{}, fmt.Errorf("nenhum passo gravado")
	}
	if len(steps) > 200 {
		steps = steps[:200]
	}
	// nome único: não sobrescreve skill existente sem querer
	base := slug
	for i := 2; ; i++ {
		if _, err := os.Stat(filepath.Join(skillsDir(), slug)); os.IsNotExist(err) {
			if _, err := os.Stat(filepath.Join(skillsDir(), slug+".md")); os.IsNotExist(err) {
				break
			}
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	desc := fmt.Sprintf("Passos gravados no navegador (%d passos) — rascunho, revisar antes de ativar", len(steps))
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("name: " + slug + "\n")
	b.WriteString("description: " + desc + "\n")
	b.WriteString("enabled: false\n")
	b.WriteString("source: recorder\n")
	b.WriteString("---\n\n")
	b.WriteString("# " + strings.TrimSpace(name) + " (rascunho gravado)\n\n")
	b.WriteString("SKILL GRAVADA — RASCUNHO: estes passos foram gravados de cliques reais e ainda NÃO foram revisados. ")
	b.WriteString("Quem revisar: confira cada passo, ajuste seletores/textos, apague o que for pessoal e só então troque `enabled: false` pra `enabled: true` no topo deste arquivo.\n\n")
	b.WriteString("## Passos gravados\n\n")
	for i, st := range steps {
		b.WriteString(fmt.Sprintf("%d. %s\n", i+1, describeRecorderStep(st)))
	}
	b.WriteString("\n## Regras ao executar\n\n")
	b.WriteString("- Siga os passos na ordem; se um seletor não existir mais, pare e avise em vez de chutar.\n")
	b.WriteString("- Nunca digite senha, código de verificação ou dado de pagamento — peça pro usuário digitar.\n")
	b.WriteString("- Antes de qualquer ação irreversível (enviar, apagar, comprar, publicar), peça confirmação.\n")
	b.WriteString("- Ao terminar, resuma o que foi feito e onde parou.\n")
	dir := filepath.Join(skillsDir(), slug)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return recorderDraft{}, err
	}
	path := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		return recorderDraft{}, err
	}
	return recorderDraft{Name: strings.TrimSpace(name), Slug: slug, Desc: desc, Path: path, Enabled: false, Steps: len(steps)}, nil
}

func describeRecorderStep(st recorderStep) string {
	sel := strings.TrimSpace(st.Selector)
	text := truncateRunes(strings.TrimSpace(st.Text), 120)
	// campo de senha: nunca grava o valor digitado
	if strings.Contains(strings.ToLower(sel), "password") || strings.Contains(strings.ToLower(sel), "senha") {
		st.Value = ""
		text = ""
	}
	switch strings.ToLower(strings.TrimSpace(st.Type)) {
	case "navigate", "goto", "open":
		return "Abrir " + strings.TrimSpace(st.URL)
	case "click":
		s := "Clicar em `" + sel + "`"
		if text != "" {
			s += " (texto: \"" + text + "\")"
		}
		return s
	case "type", "fill", "input":
		v := truncateRunes(strings.TrimSpace(st.Value), 120)
		if v == "" {
			v = text
		}
		return "Digitar \"" + v + "\" em `" + sel + "`"
	case "select":
		return "Selecionar \"" + truncateRunes(strings.TrimSpace(st.Value), 80) + "\" em `" + sel + "`"
	case "key", "press":
		return "Teclar " + strings.TrimSpace(st.Value)
	case "wait":
		return "Esperar a página carregar (" + sel + ")"
	case "submit":
		return "Enviar o formulário `" + sel + "` (confirmar com o usuário antes)"
	default:
		parts := []string{strings.TrimSpace(st.Type)}
		if sel != "" {
			parts = append(parts, "`"+sel+"`")
		}
		if text != "" {
			parts = append(parts, "\""+text+"\"")
		}
		if strings.TrimSpace(st.URL) != "" {
			parts = append(parts, strings.TrimSpace(st.URL))
		}
		return strings.Join(parts, " ")
	}
}

// listRecorderDrafts lista skills gravadas (source: recorder) e se já
// foram revisadas/ativadas (enabled: true).
func listRecorderDrafts() []recorderDraft {
	out := []recorderDraft{}
	entries, err := os.ReadDir(skillsDir())
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		path := filepath.Join(skillsDir(), e.Name(), "SKILL.md")
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		text := string(data)
		if !strings.Contains(text, "source: recorder") {
			continue
		}
		d := recorderDraft{Slug: e.Name(), Name: e.Name(), Path: path}
		d.Enabled = strings.Contains(text, "enabled: true")
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "description:") {
				d.Desc = strings.TrimSpace(strings.TrimPrefix(line, "description:"))
			}
			if strings.HasPrefix(line, "# ") && d.Name == e.Name() {
				d.Name = strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(line, "# "), " (rascunho gravado)"))
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Slug < out[b].Slug })
	return out
}

/* ---------------- 8. Navegador anti-anúncio ---------------- */

// Domínios conhecidos de anúncio/rastreador (lista embutida, curta e
// conservadora: rede de anúncio e tracker, não site de conteúdo).
var builtinAdDomains = []string{
	"doubleclick.net", "googlesyndication.com", "googleadservices.com",
	"adservice.google.com", "google-analytics.com", "googletagmanager.com",
	"adsbygoogle.com", "pagead2.googlesyndication.com",
	"connect.facebook.net", "ads.facebook.com", "analytics.twitter.com",
	"ads-twitter.com", "adnxs.com", "adsrvr.org", "amazon-adsystem.com",
	"taboola.com", "outbrain.com", "criteo.com", "criteo.net",
	"scorecardresearch.com", "hotjar.com", "mixpanel.com", "fullstory.com",
	"clarity.ms", "bat.bing.com", "ads.yahoo.com", "advertising.com",
	"moatads.com", "quantserve.com", "chartbeat.com", "smartadserver.com",
	"pubmatic.com", "rubiconproject.com", "openx.net", "casalemedia.com",
	"adform.net", "serving-sys.com", "yieldmo.com", "sharethrough.com",
	"teads.tv", "mgid.com", "revcontent.com", "adroll.com", "bidswitch.net",
	"3lift.com", "indexww.com", "sovrn.com", "gumgum.com", "zedo.com",
	"adcolony.com", "applovin.com", "unityads.unity3d.com", "vungle.com",
	"inmobi.com", "mopub.com", "flurry.com", "adjust.com", "appsflyer.com",
	"branch.io", "amplitude.com", "heap.io", "loggly.com", "newrelic.com",
	"sentry.io", "bugsnag.com", "mouseflow.com", "luckyorange.com",
}

func domainMatches(host, domain string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	domain = strings.ToLower(strings.TrimSpace(domain))
	return host == domain || strings.HasSuffix(host, "."+domain)
}

// browserDomainAllowed decide se uma URL pode ser aberta/carregada pelo
// navegador do agente. Ordem: permitidos do usuário > bloqueados do
// usuário > lista embutida de anúncios/rastreadores.
func browserDomainAllowed(rawURL string) (bool, string) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" {
		return false, "endereço inválido"
	}
	host := u.Hostname()
	st := loadPowerStore()
	for _, d := range st.BrowserAllow {
		if domainMatches(host, d) {
			return true, "permitido pelo usuário (" + d + ")"
		}
	}
	for _, d := range st.BrowserBlock {
		if domainMatches(host, d) {
			return false, "bloqueado pelo usuário (" + d + ")"
		}
	}
	for _, d := range builtinAdDomains {
		if domainMatches(host, d) {
			return false, "domínio de anúncio/rastreador conhecido (" + d + ")"
		}
	}
	return true, "ok"
}

var (
	stripAdsScriptRe = regexp.MustCompile(`(?is)<script\b[^>]*\bsrc\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>.*?</script\s*>`)
	stripAdsTagRe    = regexp.MustCompile(`(?is)<(iframe|img|link|embed|source)\b[^>]*\b(?:src|href)\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>`)
	stripAdsAnchorRe = regexp.MustCompile(`(?is)<a\b[^>]*\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')[^>]*>.*?</a\s*>`)
)

func stripAdsURL(m []string, idx int) string {
	for i := idx; i < len(m); i++ {
		if m[i] != "" {
			return m[i]
		}
	}
	return ""
}

// stripAds remove script/iframe/img/link/a apontando pra domínio de
// anúncio/rastreador (embutido ou bloqueado pelo usuário, respeitando
// os permitidos). Devolve o HTML limpo e quantos elementos saíram.
// Integração: chamar no HTML bruto antes do parseBrowserPage.
func stripAds(htmlText string) (string, int) {
	removed := 0
	clean := func(re *regexp.Regexp, srcIdx int, s string) string {
		return re.ReplaceAllStringFunc(s, func(match string) string {
			m := re.FindStringSubmatch(match)
			raw := stripAdsURL(m, srcIdx)
			if raw == "" {
				return match
			}
			if strings.HasPrefix(raw, "//") {
				raw = "https:" + raw
			}
			if ok, _ := browserDomainAllowed(raw); !ok {
				removed++
				return ""
			}
			return match
		})
	}
	out := clean(stripAdsScriptRe, 1, htmlText)
	out = clean(stripAdsTagRe, 2, out)
	out = clean(stripAdsAnchorRe, 1, out)
	return out, removed
}

func normalizePolicyDomain(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "*.")
	if i := strings.IndexAny(s, "/:?#"); i >= 0 {
		s = s[:i]
	}
	return strings.Trim(s, ".")
}

var policyDomainRe = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)+$`)

func cleanPolicyDomains(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, d := range in {
		d = normalizePolicyDomain(d)
		if d == "" {
			continue
		}
		if !policyDomainRe.MatchString(d) {
			return nil, fmt.Errorf("domínio inválido: %q (ex.: exemplo.com)", d)
		}
		if !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	sort.Strings(out)
	return out, nil
}

/* ---------------- 9. Cópia isolada Git ---------------- */

type isolatedMeta struct {
	ProjectDir string `json:"projectDir"`
	WorkDir    string `json:"workDir"`
	Kind       string `json:"kind"` // worktree | copy
	Created    int64  `json:"created"`
}

func isolatedRoot() string { return filepath.Join(homeDir(), "isolated") }

func isolatedMetaPath(workDir string) string {
	return filepath.Join(isolatedRoot(), filepath.Base(workDir)+".json")
}

func loadIsolatedMeta(workDir string) (isolatedMeta, bool) {
	var meta isolatedMeta
	studioReadJSON(isolatedMetaPath(workDir), &meta)
	return meta, meta.WorkDir != ""
}

func gitInDir(dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	// Só apara o fim: o começo pode ser significativo (ex.: o espaço
	// inicial de " M arquivo" no git status --porcelain).
	text := strings.TrimRight(string(out), " \t\r\n")
	if err != nil {
		if text == "" {
			text = err.Error()
		}
		return text, fmt.Errorf("%s", text)
	}
	return text, nil
}

// isolatedStart cria uma cópia isolada do projeto pra experimentar sem
// tocar no original: git worktree quando é repo com commit; senão cópia
// de arquivos (limites: 5.000 arquivos, 200 MB, ignora .git/
// node_modules/dist e afins, arquivo >20 MB fica de fora).
func isolatedStart(projectDir string) (string, error) {
	info, err := os.Stat(projectDir)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("pasta do projeto não encontrada: %s", projectDir)
	}
	if err := os.MkdirAll(isolatedRoot(), 0o700); err != nil {
		return "", err
	}
	id := fmt.Sprintf("iso-%d", time.Now().UnixNano())
	workDir := filepath.Join(isolatedRoot(), id)
	meta := isolatedMeta{ProjectDir: projectDir, WorkDir: workDir, Created: time.Now().Unix()}

	if gitAvailable() {
		if _, err := gitInDir(projectDir, "rev-parse", "--is-inside-work-tree"); err == nil {
			if _, err := gitInDir(projectDir, "worktree", "add", "--detach", workDir, "HEAD"); err == nil {
				meta.Kind = "worktree"
				if err := studioWriteJSON(isolatedMetaPath(workDir), meta); err != nil {
					return "", err
				}
				return workDir, nil
			}
			// repo sem commit ainda: cai pra cópia de arquivos
			_ = os.RemoveAll(workDir)
		}
	}
	meta.Kind = "copy"
	if err := copyProjectTree(projectDir, workDir); err != nil {
		_ = os.RemoveAll(workDir)
		return "", err
	}
	if err := studioWriteJSON(isolatedMetaPath(workDir), meta); err != nil {
		return "", err
	}
	return workDir, nil
}

func copyProjectTree(src, dst string) error {
	files := powerWalkFiles(src, 5001)
	if len(files) > 5000 {
		return fmt.Errorf("projeto grande demais pra cópia isolada (mais de 5.000 arquivos); use um repositório git pra usar worktree")
	}
	var total int64
	for _, f := range files {
		if f.Size > 20*1024*1024 {
			continue
		}
		total += f.Size
		if total > 200*1024*1024 {
			return fmt.Errorf("projeto grande demais pra cópia isolada (mais de 200 MB)")
		}
		target := filepath.Join(dst, filepath.FromSlash(f.Rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(f.Abs)
		if err != nil {
			continue
		}
		perm := os.FileMode(0o644)
		if st, err := os.Stat(f.Abs); err == nil {
			perm = st.Mode().Perm()
		}
		if err := os.WriteFile(target, data, perm); err != nil {
			return err
		}
	}
	return os.MkdirAll(dst, 0o755)
}

type isolatedChange struct {
	Rel     string
	Deleted bool
}

// isolatedChanges lista o que mudou na cópia em relação ao original.
func isolatedChanges(projectDir, workDir string, meta isolatedMeta) []isolatedChange {
	seen := map[string]bool{}
	var changes []isolatedChange
	add := func(rel string, deleted bool) {
		rel = filepath.ToSlash(rel)
		if rel == "" || seen[rel] {
			return
		}
		seen[rel] = true
		changes = append(changes, isolatedChange{Rel: rel, Deleted: deleted})
	}
	if meta.Kind == "worktree" {
		// -z: entradas separadas por NUL, caminho sem aspas (espaço ok).
		// Rename/copy traz o caminho antigo como entrada seguinte.
		if status, err := gitInDir(workDir, "status", "--porcelain", "-z"); err == nil {
			entries := strings.Split(status, "\x00")
			for i := 0; i < len(entries); i++ {
				line := entries[i]
				if len(line) < 4 {
					continue
				}
				code, rel := line[:2], line[3:]
				if strings.ContainsAny(code, "RC") {
					i++ // pula o caminho antigo do rename/copy
				}
				add(rel, strings.Contains(code, "D"))
			}
		}
		return changes
	}
	// cópia: compara árvores com as MESMAS regras de exclusão dos dois
	// lados (node_modules etc. nunca conta como "apagado").
	workFiles := map[string]powerFileInfo{}
	for _, f := range powerWalkFiles(workDir, 20000) {
		workFiles[f.Rel] = f
	}
	projFiles := map[string]powerFileInfo{}
	for _, f := range powerWalkFiles(projectDir, 20000) {
		if f.Size <= 20*1024*1024 {
			projFiles[f.Rel] = f
		}
	}
	for rel, wf := range workFiles {
		pf, ok := projFiles[rel]
		if !ok {
			add(rel, false)
			continue
		}
		if wf.Size != pf.Size || !sameFileContent(wf.Abs, pf.Abs) {
			add(rel, false)
		}
	}
	for rel := range projFiles {
		if _, ok := workFiles[rel]; !ok {
			add(rel, true)
		}
	}
	sort.Slice(changes, func(a, b int) bool { return changes[a].Rel < changes[b].Rel })
	return changes
}

func sameFileContent(a, b string) bool {
	da, err1 := os.ReadFile(a)
	db, err2 := os.ReadFile(b)
	return err1 == nil && err2 == nil && string(da) == string(db)
}

// isolatedDiff devolve o diff/resumo do que mudou na cópia isolada.
func isolatedDiff(workDir string) string {
	meta, ok := loadIsolatedMeta(workDir)
	if !ok {
		return "[cópia isolada não encontrada: " + workDir + "]"
	}
	changes := isolatedChanges(meta.ProjectDir, workDir, meta)
	if len(changes) == 0 {
		return "Nenhuma alteração na cópia isolada ainda."
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%d arquivo(s) alterado(s) na cópia isolada (%s):\n", len(changes), meta.Kind))
	for _, c := range changes {
		verb := "alterado/novo"
		if c.Deleted {
			verb = "apagado"
		}
		b.WriteString("- " + c.Rel + " (" + verb + ")\n")
	}
	if meta.Kind == "worktree" {
		if diff, err := gitInDir(workDir, "diff", "HEAD"); err == nil && strings.TrimSpace(diff) != "" {
			b.WriteString("\n" + truncate(diff, 20000))
		}
		for _, c := range changes {
			if c.Deleted {
				continue
			}
			// arquivo novo (untracked) não aparece no git diff: mostra o conteúdo
			if _, err := gitInDir(workDir, "ls-files", "--error-unmatch", c.Rel); err != nil {
				if data, err := os.ReadFile(filepath.Join(workDir, filepath.FromSlash(c.Rel))); err == nil {
					b.WriteString("\n--- arquivo novo: " + c.Rel + " ---\n" + truncate(string(data), 4000))
				}
			}
		}
		return b.String()
	}
	for _, c := range changes {
		if c.Deleted {
			continue
		}
		data, err := os.ReadFile(filepath.Join(workDir, filepath.FromSlash(c.Rel)))
		if err == nil {
			b.WriteString("\n--- " + c.Rel + " (conteúdo na cópia) ---\n" + truncate(string(data), 4000))
		}
		if b.Len() > 24000 {
			b.WriteString("\n…[diff cortado]")
			break
		}
	}
	return b.String()
}

// isolatedIntegrate aplica as mudanças da cópia no projeto real, com
// aprovação e checkpoint (dá pra desfazer com /undo). A cópia continua
// existindo depois — descartar é decisão separada (isolatedDiscard).
func isolatedIntegrate(projectDir, workDir string, approve Approver) error {
	meta, ok := loadIsolatedMeta(workDir)
	if !ok {
		return fmt.Errorf("cópia isolada não encontrada: %s", workDir)
	}
	if projectDir == "" {
		projectDir = meta.ProjectDir
	}
	changes := isolatedChanges(projectDir, workDir, meta)
	if len(changes) == 0 {
		return nil
	}
	if approve == nil {
		return fmt.Errorf("integrar a cópia isolada precisa de aprovação do usuário")
	}
	var names []string
	for _, c := range changes {
		names = append(names, c.Rel)
	}
	detail := "Arquivos que vão mudar no projeto real:\n" + strings.Join(names, "\n") +
		"\n\n" + truncate(isolatedDiff(workDir), 4000)
	if !approve(ApprovalRequest{
		Kind: "write", Title: "Integrar cópia isolada no projeto",
		Detail: detail, Inside: true,
	}) {
		return fmt.Errorf("usuário negou a integração da cópia isolada")
	}
	checkpoint := &checkpointSession{}
	for _, c := range changes {
		dest := filepath.Join(projectDir, filepath.FromSlash(c.Rel))
		checkpoint.record(dest)
		if c.Deleted {
			_ = os.Remove(dest)
			continue
		}
		data, err := os.ReadFile(filepath.Join(workDir, filepath.FromSlash(c.Rel)))
		if err != nil {
			return fmt.Errorf("não consegui ler %s da cópia: %w", c.Rel, err)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		perm := os.FileMode(0o644)
		if st, err := os.Stat(filepath.Join(workDir, filepath.FromSlash(c.Rel))); err == nil {
			perm = st.Mode().Perm()
		}
		if err := os.WriteFile(dest, data, perm); err != nil {
			return err
		}
	}
	return nil
}

// isolatedDiscard apaga a cópia isolada. Só aceita pastas dentro de
// ~/.freecode/isolated (nunca apaga pasta arbitrária).
func isolatedDiscard(workDir string) error {
	abs, err := filepath.Abs(workDir)
	if err != nil {
		return err
	}
	root, _ := filepath.Abs(isolatedRoot())
	if abs == root || !strings.HasPrefix(abs, root+string(filepath.Separator)) {
		return fmt.Errorf("só descarto cópias dentro de %s", root)
	}
	meta, hasMeta := loadIsolatedMeta(abs)
	if hasMeta && meta.Kind == "worktree" && gitAvailable() {
		if _, err := gitInDir(meta.ProjectDir, "worktree", "remove", "--force", abs); err != nil {
			_ = os.RemoveAll(abs)
			_, _ = gitInDir(meta.ProjectDir, "worktree", "prune")
		}
	} else {
		if err := os.RemoveAll(abs); err != nil {
			return err
		}
	}
	_ = os.Remove(isolatedMetaPath(abs))
	return nil
}

/* ---------------- 10. Android real via USB ---------------- */

// Trocável em teste; padrão usa o adb do PATH (não baixa nada).
var adbLookPath = exec.LookPath

func runADB(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "adb", args...).CombinedOutput()
}

type androidDevice struct {
	Serial string `json:"serial"`
	State  string `json:"state"` // device | unauthorized | offline
}

// androidDevices detecta adb e aparelhos. Sem adb/aparelho, resposta
// honesta com available:false e o motivo.
func androidDevices() map[string]any {
	if _, err := adbLookPath("adb"); err != nil {
		return map[string]any{
			"ok": true, "available": false, "devices": []androidDevice{},
			"reason": "adb não encontrado no PATH. Instale o Android Platform Tools (adb) e conecte o celular por USB com depuração USB ligada — o FreeCode não baixa nada sozinho.",
		}
	}
	out, err := runADB("devices")
	if err != nil {
		return map[string]any{
			"ok": true, "available": false, "devices": []androidDevice{},
			"reason": "adb está instalado mas respondeu erro: " + truncate(strings.TrimSpace(string(out)), 300),
		}
	}
	devices := []androidDevice{}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			devices = append(devices, androidDevice{Serial: fields[0], State: fields[1]})
		}
	}
	if len(devices) == 0 {
		return map[string]any{
			"ok": true, "available": false, "devices": devices,
			"reason": "adb encontrado, mas nenhum aparelho conectado. Conecte por USB, ligue a depuração USB e aceite o aviso no celular.",
		}
	}
	usable := false
	for _, d := range devices {
		if d.State == "device" {
			usable = true
		}
	}
	resp := map[string]any{"ok": true, "available": usable, "devices": devices}
	if !usable {
		resp["reason"] = "Aparelho detectado mas não autorizado/offline — aceite a depuração USB no celular."
	}
	return resp
}

// androidScreenshot tira screenshot do aparelho (PNG em base64).
func androidScreenshot(serial string) (string, error) {
	if _, err := adbLookPath("adb"); err != nil {
		return "", fmt.Errorf("adb não encontrado no PATH")
	}
	args := []string{}
	if strings.TrimSpace(serial) != "" {
		if !regexp.MustCompile(`^[A-Za-z0-9._:\-]+$`).MatchString(serial) {
			return "", fmt.Errorf("serial de aparelho inválido")
		}
		args = append(args, "-s", serial)
	}
	args = append(args, "exec-out", "screencap", "-p")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "adb", args...).Output()
	if err != nil {
		return "", fmt.Errorf("não consegui tirar o screenshot: %w", err)
	}
	if len(out) == 0 || len(out) > 8*1024*1024 {
		return "", fmt.Errorf("screenshot vazio ou grande demais")
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

/* ---------------- 11. Publicar na VPS (SSH) ---------------- */

// Destino salvo SEM segredo: só host/usuário/porta/caminho da chave.
type vpsTarget struct {
	Name      string `json:"name,omitempty"`
	Host      string `json:"host"`
	User      string `json:"user"`
	Port      int    `json:"port"`
	KeyPath   string `json:"keyPath,omitempty"`
	RemoteDir string `json:"remoteDir"`
	Command   string `json:"command,omitempty"`
}

type vpsDeployRequest struct {
	vpsTarget
	Files    []string `json:"files,omitempty"` // relativos ao projeto
	Confirm  bool     `json:"confirm"`
	DryRun   bool     `json:"dryRun"`
	Password string   `json:"password,omitempty"` // rejeitado: só chave SSH
}

// vpsRunner executa ssh/scp do sistema; trocável em teste (dry-run e
// validação não chamam rede de verdade).
var vpsRunner = func(name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return truncate(strings.TrimSpace(string(out)), 4000), err
}

var (
	vpsHostRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.\-]*[A-Za-z0-9])?$`)
	vpsUserRe = regexp.MustCompile(`^[A-Za-z0-9._\-]+$`)
)

// vpsPlan valida o pedido e monta os comandos (sem executar nada).
// Devolve os comandos como listas de argumentos (sem shell local).
func vpsPlan(cfg *Config, req vpsDeployRequest) ([][]string, error) {
	if strings.TrimSpace(req.Password) != "" {
		return nil, fmt.Errorf("senha em texto não é aceita: use chave SSH (keyPath) — o FreeCode nunca guarda senha de servidor")
	}
	host := strings.TrimSpace(req.Host)
	user := strings.TrimSpace(req.User)
	if !vpsHostRe.MatchString(host) {
		return nil, fmt.Errorf("host inválido (use nome ou IP, sem espaços/símbolos)")
	}
	if !vpsUserRe.MatchString(user) {
		return nil, fmt.Errorf("usuário SSH inválido")
	}
	port := req.Port
	if port == 0 {
		port = 22
	}
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("porta inválida")
	}
	remoteDir := strings.TrimSpace(req.RemoteDir)
	if remoteDir == "" || !strings.HasPrefix(remoteDir, "/") ||
		strings.Contains(remoteDir, "..") || strings.ContainsAny(remoteDir, " \t'\"`$;|&<>\\") {
		return nil, fmt.Errorf("pasta remota inválida (caminho absoluto simples, ex.: /var/www/meu-site)")
	}
	keyPath := strings.TrimSpace(req.KeyPath)
	if keyPath != "" {
		if _, err := os.Stat(keyPath); err != nil {
			return nil, fmt.Errorf("chave SSH não encontrada em %s", keyPath)
		}
	}
	sshBase := []string{"-p", strconv.Itoa(port), "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new", "-o", "ConnectTimeout=15"}
	scpBase := []string{"-P", strconv.Itoa(port), "-o", "BatchMode=yes", "-o", "StrictHostKeyChecking=accept-new", "-o", "ConnectTimeout=15"}
	if keyPath != "" {
		sshBase = append(sshBase, "-i", keyPath)
		scpBase = append(scpBase, "-i", keyPath)
	}
	dest := user + "@" + host
	var plan [][]string
	project := ""
	if cfg != nil {
		project = cfg.projectDir()
	}
	for _, f := range req.Files {
		abs, inside := resolvePath(project, f)
		if !inside {
			return nil, fmt.Errorf("arquivo fora da pasta do projeto: %s", f)
		}
		if _, err := os.Stat(abs); err != nil {
			return nil, fmt.Errorf("arquivo não encontrado: %s", f)
		}
		plan = append(plan, append(append([]string{"scp"}, scpBase...), abs, dest+":"+remoteDir+"/"))
	}
	if cmd := strings.TrimSpace(req.Command); cmd != "" {
		remote := "cd " + remoteDir + " && " + cmd
		plan = append(plan, append(append([]string{"ssh"}, sshBase...), dest, remote))
	}
	if len(plan) == 0 {
		return nil, fmt.Errorf("nada pra fazer: informe arquivos pra enviar e/ou um comando remoto")
	}
	return plan, nil
}

func saveVPSTarget(t vpsTarget) {
	if t.Port == 0 {
		t.Port = 22
	}
	powerMu.Lock()
	defer powerMu.Unlock()
	st := loadPowerStoreLocked()
	key := t.User + "@" + t.Host + ":" + strconv.Itoa(t.Port) + t.RemoteDir
	replaced := false
	for i, old := range st.VPSTargets {
		if old.User+"@"+old.Host+":"+strconv.Itoa(old.Port)+old.RemoteDir == key {
			st.VPSTargets[i] = t
			replaced = true
		}
	}
	if !replaced {
		st.VPSTargets = append(st.VPSTargets, t)
	}
	if len(st.VPSTargets) > 20 {
		st.VPSTargets = st.VPSTargets[len(st.VPSTargets)-20:]
	}
	_ = savePowerStoreLocked(st)
}

/* ---------------- rotas (parte 2) ---------------- */

func registerPowerRoutes2(mux *http.ServeMux, s *server) {
	// 6. Codemap
	mux.HandleFunc("/api/codemap", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			wsError(w, "Método não suportado aqui.")
			return
		}
		writeJSON(w, buildCodemap(s.cfg.projectDir()))
	})

	// 7. Gravar cliques → skill
	mux.HandleFunc("/api/recorder/save", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Name  string         `json:"name"`
			Steps []recorderStep `json:"steps"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		draft, err := saveRecorderSkill(in.Name, in.Steps)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok": true, "draft": draft, "enabled": false, "reviewRequired": true,
			"note": "Skill gravada como rascunho (enabled: false). Revise o SKILL.md e ative quando estiver certo.",
		})
	})
	mux.HandleFunc("/api/recorder/list", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "drafts": listRecorderDrafts()})
	})

	// 8. Navegador anti-anúncio
	mux.HandleFunc("/api/browser/policy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			st := loadPowerStore()
			writeJSON(w, map[string]any{
				"ok": true, "builtin": builtinAdDomains,
				"allow": st.BrowserAllow, "block": st.BrowserBlock,
			})
			return
		}
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Allow []string `json:"allow"`
			Block []string `json:"block"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		allow, err := cleanPolicyDomains(in.Allow)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		block, err := cleanPolicyDomains(in.Block)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		powerMu.Lock()
		st := loadPowerStoreLocked()
		st.BrowserAllow = allow
		st.BrowserBlock = block
		err = savePowerStoreLocked(st)
		powerMu.Unlock()
		if err != nil {
			wsError(w, "Não consegui salvar a política: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "allow": allow, "block": block})
	})

	// 9. Cópia isolada
	mux.HandleFunc("/api/isolated/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			ProjectDir string `json:"projectDir"`
		}
		_ = decodeJSONBody(w, r, &in)
		project := strings.TrimSpace(in.ProjectDir)
		if project == "" {
			project = s.cfg.projectDir()
		}
		workDir, err := isolatedStart(project)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		meta, _ := loadIsolatedMeta(workDir)
		writeJSON(w, map[string]any{
			"ok": true, "workDir": workDir, "kind": meta.Kind, "projectDir": project,
		})
	})
	mux.HandleFunc("/api/isolated/diff", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			WorkDir string `json:"workDir"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.WorkDir) == "" {
			wsError(w, "Informe a pasta da cópia isolada (workDir).")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "diff": isolatedDiff(in.WorkDir)})
	})
	mux.HandleFunc("/api/isolated/integrate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			WorkDir    string `json:"workDir"`
			ProjectDir string `json:"projectDir"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.WorkDir) == "" {
			wsError(w, "Informe a pasta da cópia isolada (workDir).")
			return
		}
		if err := isolatedIntegrate(in.ProjectDir, in.WorkDir, s.approver(s.broadcast)); err != nil {
			wsError(w, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "note": "Cópia integrada no projeto (checkpoint salvo; /undo desfaz)."})
	})
	mux.HandleFunc("/api/isolated/discard", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			WorkDir string `json:"workDir"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.WorkDir) == "" {
			wsError(w, "Informe a pasta da cópia isolada (workDir).")
			return
		}
		if err := isolatedDiscard(in.WorkDir); err != nil {
			wsError(w, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	// 10. Android via USB
	mux.HandleFunc("/api/android/devices", func(w http.ResponseWriter, r *http.Request) {
		resp := androidDevices()
		if r.URL.Query().Get("screenshot") == "1" && resp["available"] == true {
			if shot, err := androidScreenshot(r.URL.Query().Get("serial")); err == nil {
				resp["screenshot"] = shot
			} else {
				resp["screenshotError"] = err.Error()
			}
		}
		writeJSON(w, resp)
	})
	mux.HandleFunc("/api/android/screenshot", func(w http.ResponseWriter, r *http.Request) {
		shot, err := androidScreenshot(r.URL.Query().Get("serial"))
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "available": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "available": true, "screenshot": shot})
	})

	// 11. Publicar na VPS
	mux.HandleFunc("/api/vps/targets", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "targets": loadPowerStore().VPSTargets})
	})
	mux.HandleFunc("/api/vps/deploy", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in vpsDeployRequest
		body := http.MaxBytesReader(w, r.Body, 1<<20)
		if err := json.NewDecoder(body).Decode(&in); err != nil {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		plan, err := vpsPlan(s.cfg, in)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		// destino salvo sem segredo (nunca senha; chave é só o caminho)
		saveVPSTarget(in.vpsTarget)
		planText := make([]string, len(plan))
		for i, cmd := range plan {
			planText[i] = strings.Join(cmd, " ")
		}
		// Dry-run é o padrão: só executa com confirm=true E aprovação.
		if !in.Confirm || in.DryRun {
			writeJSON(w, map[string]any{
				"ok": true, "dryRun": true, "executed": false, "plan": planText,
				"note": "Simulação (dry-run): nada foi enviado. Confirme na tela pra executar de verdade.",
			})
			return
		}
		port := in.Port
		if port == 0 {
			port = 22
		}
		detail := "Destino: " + in.User + "@" + in.Host + " (porta " + strconv.Itoa(port) + ")\n" +
			"Pasta remota: " + in.RemoteDir + "\nComandos:\n" + strings.Join(planText, "\n")
		if !s.approver(s.broadcast)(ApprovalRequest{
			Kind: "command", Title: "Publicar na VPS via SSH", Detail: detail, Inside: false,
		}) {
			wsError(w, "Publicação negada na aprovação; nada foi enviado.")
			return
		}
		var outputs []string
		for _, cmd := range plan {
			out, err := vpsRunner(cmd[0], cmd[1:]...)
			if out != "" {
				outputs = append(outputs, out)
			}
			if err != nil {
				writeJSON(w, map[string]any{
					"ok": false, "executed": true, "plan": planText, "outputs": outputs,
					"error": "Comando falhou (" + cmd[0] + "): " + err.Error(),
				})
				return
			}
		}
		writeJSON(w, map[string]any{
			"ok": true, "dryRun": false, "executed": true, "plan": planText, "outputs": outputs,
		})
	})
}
