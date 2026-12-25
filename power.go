package main

/* Power (v0.7): paleta Ctrl+P, @ turbinado, varinha de prompt,
   /goal, /grill-me, /modo e memória semântica local.

   Integração (pai): chamar registerPowerRoutes(mux, s) nas rotas;
   noteTerminalOutput(linha) a cada linha do terminal pra alimentar
   o @terminal; expandPowerMentionsWithHistory(cfg, history, texto)
   antes de mandar a mensagem do usuário pro agente (o @arquivo
   antigo continua sendo expandido por expandAtMentions/
   attachFilesContext — aqui só entram os @ especiais, sem duplicar);
   modeInstructionV07(modoAtual()) pode entrar no SystemExtra.

   Estado próprio em ~/.freecode/power.json (modo, política do
   navegador, destinos VPS sem segredo) — Config não é tocado. */

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* ---------------- store próprio (power.json) ---------------- */

type powerStore struct {
	Mode         string      `json:"mode,omitempty"` // dev | pesquisa | revisao
	BrowserAllow []string    `json:"browserAllow,omitempty"`
	BrowserBlock []string    `json:"browserBlock,omitempty"`
	VPSTargets   []vpsTarget `json:"vpsTargets,omitempty"`
}

var powerMu sync.Mutex

func powerStorePath() string { return studioStorePath("power.json") }

// loadPowerStoreLocked: chamador segura powerMu.
func loadPowerStoreLocked() powerStore {
	var st powerStore
	studioReadJSON(powerStorePath(), &st)
	if st.BrowserAllow == nil {
		st.BrowserAllow = []string{}
	}
	if st.BrowserBlock == nil {
		st.BrowserBlock = []string{}
	}
	if st.VPSTargets == nil {
		st.VPSTargets = []vpsTarget{}
	}
	return st
}

func savePowerStoreLocked(st powerStore) error {
	return studioWriteJSON(powerStorePath(), st)
}

func loadPowerStore() powerStore {
	powerMu.Lock()
	defer powerMu.Unlock()
	return loadPowerStoreLocked()
}

/* ---------------- arquivos do projeto (walk com limites) ---------------- */

type powerFileInfo struct {
	Rel     string // caminho relativo com /
	Abs     string
	Size    int64
	ModTime time.Time
}

// powerWalkFiles lista arquivos do projeto ignorando .git, node_modules
// e afins (skipDirs) e ocultos (menos .github). max limita a coleta.
func powerWalkFiles(project string, max int) []powerFileInfo {
	var out []powerFileInfo
	_ = filepath.WalkDir(project, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != project && (skipDirs[d.Name()] || (strings.HasPrefix(d.Name(), ".") && d.Name() != ".github")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") && d.Name() != ".gitignore" {
			return nil
		}
		rel, rerr := filepath.Rel(project, path)
		if rerr != nil {
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		out = append(out, powerFileInfo{Rel: filepath.ToSlash(rel), Abs: path, Size: info.Size(), ModTime: info.ModTime()})
		if max > 0 && len(out) >= max {
			return filepath.SkipAll
		}
		return nil
	})
	return out
}

/* ---------------- 1. Paleta Ctrl+P ---------------- */

type paletteItem struct {
	Kind     string  `json:"kind"` // file | command
	ID       string  `json:"id"`
	Label    string  `json:"label"`
	Detail   string  `json:"detail,omitempty"`
	Keywords string  `json:"keywords,omitempty"`
	Action   string  `json:"action,omitempty"` // ação pra UI executar (comandos)
	Path     string  `json:"path,omitempty"`   // caminho relativo (arquivos)
	Score    float64 `json:"score"`
}

var paletteCommands = []paletteItem{
	{Kind: "command", ID: "chat.new", Label: "Nova conversa", Detail: "Começar um chat do zero", Keywords: "novo chat conversa limpar", Action: "chat.new"},
	{Kind: "command", ID: "settings.open", Label: "Abrir configurações", Detail: "Provedores, chaves de API, permissões", Keywords: "configuracoes api key chave provedor ajustes", Action: "settings.open"},
	{Kind: "command", ID: "model.pick", Label: "Trocar modelo", Detail: "Escolher provedor/modelo", Keywords: "modelo provedor ia trocar seletor", Action: "model.pick"},
	{Kind: "command", ID: "mode.plan", Label: "Modo Plan (só planejar)", Detail: "O agente não executa, só faz o plano", Keywords: "plan planejar modo /plan", Action: "mode.plan"},
	{Kind: "command", ID: "mode.build", Label: "Modo Build (executar)", Detail: "Voltar a criar/editar código", Keywords: "build executar modo /start comecar", Action: "mode.build"},
	{Kind: "command", ID: "goal.start", Label: "/goal — trabalhar até concluir", Detail: "Rodadas automáticas até a meta", Keywords: "goal meta objetivo autonomo concluir", Action: "goal.start"},
	{Kind: "command", ID: "grill.start", Label: "/grill-me — perguntas antes de construir", Detail: "Responder perguntas clicáveis e montar o pedido", Keywords: "grill perguntas ideia entrevista planejar", Action: "grill.start"},
	{Kind: "command", ID: "modo.dev", Label: "/modo dev", Detail: "Foco em construir e testar", Keywords: "modo dev desenvolvimento codigo", Action: "modo.dev"},
	{Kind: "command", ID: "modo.pesquisa", Label: "/modo pesquisa", Detail: "Foco em pesquisar e citar fontes", Keywords: "modo pesquisa web fontes investigar", Action: "modo.pesquisa"},
	{Kind: "command", ID: "modo.revisao", Label: "/modo revisao", Detail: "Foco em revisar e achar problemas", Keywords: "modo revisao review bugs qualidade", Action: "modo.revisao"},
	{Kind: "command", ID: "prompt.improve", Label: "Varinha: melhorar meu pedido", Detail: "Reescrever o prompt com contexto do projeto", Keywords: "varinha melhorar prompt pedido reescrever", Action: "prompt.improve"},
	{Kind: "command", ID: "codemap.open", Label: "Codemap do projeto", Detail: "Grafo de arquivos e imports", Keywords: "codemap mapa grafo arquivos imports arquitetura", Action: "codemap.open"},
	{Kind: "command", ID: "memory.open", Label: "Memória do projeto", Detail: "Notas registradas e busca semântica", Keywords: "memoria notas lembrar buscar semantica", Action: "memory.open"},
	{Kind: "command", ID: "skills.open", Label: "Skills", Detail: "Ativar/criar instruções especializadas", Keywords: "skill habilidades instrucoes", Action: "skills.open"},
	{Kind: "command", ID: "browser.open", Label: "Navegador do agente", Detail: "Abrir página pública e ler", Keywords: "navegador browser web pagina site", Action: "browser.open"},
	{Kind: "command", ID: "terminal.open", Label: "Terminal", Detail: "Rodar comandos no projeto", Keywords: "terminal comando shell console", Action: "terminal.open"},
	{Kind: "command", ID: "preview.open", Label: "Preview do site/app", Detail: "Ver o projeto rodando", Keywords: "preview visualizar site app rodar", Action: "preview.open"},
	{Kind: "command", ID: "git.status", Label: "Git: status e diff", Detail: "O que mudou no projeto", Keywords: "git status diff mudancas alteracoes", Action: "git.status"},
	{Kind: "command", ID: "git.commit", Label: "Git: commit", Detail: "Salvar as mudanças com mensagem", Keywords: "git commit salvar versao", Action: "git.commit"},
	{Kind: "command", ID: "git.push", Label: "Git: push (GitHub)", Detail: "Enviar commits pro GitHub", Keywords: "git push github enviar publicar", Action: "git.push"},
	{Kind: "command", ID: "checkpoint.undo", Label: "Desfazer último lote (/undo)", Detail: "Restaurar checkpoint anterior", Keywords: "undo desfazer checkpoint voltar restaurar", Action: "checkpoint.undo"},
	{Kind: "command", ID: "isolated.start", Label: "Cópia isolada pra experimentar", Detail: "Worktree/cópia separada, integra depois", Keywords: "isolada copia worktree experimento branch seguro", Action: "isolated.start"},
	{Kind: "command", ID: "android.devices", Label: "Android via USB", Detail: "Aparelhos conectados e screenshot", Keywords: "android celular usb adb aparelho screenshot", Action: "android.devices"},
	{Kind: "command", ID: "vps.deploy", Label: "Publicar na VPS", Detail: "Deploy via SSH com chave", Keywords: "vps deploy publicar servidor ssh hospedar", Action: "vps.deploy"},
	{Kind: "command", ID: "recorder.start", Label: "Gravar cliques e virar skill", Detail: "Registrar passos no navegador", Keywords: "gravar cliques recorder skill automatizar passos", Action: "recorder.start"},
	{Kind: "command", ID: "project.open", Label: "Abrir outro projeto", Detail: "Trocar a pasta do projeto", Keywords: "projeto pasta abrir trocar diretorio", Action: "project.open"},
	{Kind: "command", ID: "chat.export", Label: "Exportar conversa", Detail: "Salvar o chat em arquivo", Keywords: "exportar conversa salvar baixar historico", Action: "chat.export"},
}

// fuzzyScore: casamento por subsequência sem acento/caixa, com bônus pra
// trecho contínuo, começo de palavra e nome do arquivo. -1 = não casa.
func fuzzyScore(query, target string) float64 {
	q := studioNormalize(strings.TrimSpace(query))
	t := studioNormalize(target)
	if q == "" {
		return 0
	}
	if idx := strings.Index(t, q); idx >= 0 {
		score := 100.0 - float64(idx)*0.5
		base := t
		if slash := strings.LastIndex(t, "/"); slash >= 0 {
			base = t[slash+1:]
		}
		if strings.HasPrefix(base, q) {
			score += 40
		} else if strings.Contains(base, q) {
			score += 25
		}
		return score
	}
	// subsequência
	qi := 0
	score := 0.0
	prevMatched := false
	qr := []rune(q)
	for i, r := range t {
		if qi < len(qr) && r == qr[qi] {
			score += 10
			if prevMatched {
				score += 8 // contínuo
			}
			if i == 0 || strings.ContainsRune("/-_. ", rune(t[i-1])) {
				score += 6 // começo de palavra/segmento
			}
			qi++
			prevMatched = true
		} else {
			prevMatched = false
		}
	}
	if qi < len(qr) {
		return -1
	}
	// alvo muito maior que a busca pesa menos
	return score - float64(len(t)-len(q))*0.05
}

// paletteSearch mistura arquivos do projeto e comandos, ranqueados.
// q vazio = comandos primeiro + arquivos mais recentes.
func paletteSearch(projectDir, q string, limit int) []paletteItem {
	if limit <= 0 {
		limit = 30
	}
	if limit > 60 {
		limit = 60
	}
	q = strings.TrimSpace(q)
	var items []paletteItem
	for _, cmd := range paletteCommands {
		if q == "" {
			c := cmd
			c.Score = 50
			items = append(items, c)
			continue
		}
		score := fuzzyScore(q, cmd.Label)
		if ks := fuzzyScore(q, cmd.Keywords); ks > score {
			score = ks - 5
		}
		if score >= 0 {
			c := cmd
			c.Score = score + 5 // comando ganha um empurrãozinho sobre arquivo
			items = append(items, c)
		}
	}
	files := powerWalkFiles(projectDir, 8000)
	if q == "" {
		sort.Slice(files, func(a, b int) bool { return files[a].ModTime.After(files[b].ModTime) })
		for i, f := range files {
			if i >= 15 {
				break
			}
			items = append(items, paletteItem{
				Kind: "file", ID: "file:" + f.Rel, Label: filepath.Base(f.Rel),
				Detail: f.Rel, Path: f.Rel, Action: "file.open", Score: 40 - float64(i)*0.1,
			})
		}
	} else {
		for _, f := range files {
			score := fuzzyScore(q, f.Rel)
			if score < 0 {
				continue
			}
			items = append(items, paletteItem{
				Kind: "file", ID: "file:" + f.Rel, Label: filepath.Base(f.Rel),
				Detail: f.Rel, Path: f.Rel, Action: "file.open", Score: score,
			})
		}
	}
	sort.SliceStable(items, func(a, b int) bool {
		if items[a].Score != items[b].Score {
			return items[a].Score > items[b].Score
		}
		return items[a].Label < items[b].Label
	})
	if len(items) > limit {
		items = items[:limit]
	}
	if items == nil {
		items = []paletteItem{}
	}
	return items
}

/* ---------------- 2. @ turbinado ---------------- */

// Ring buffer da saída recente do terminal, alimentado pelo pai via
// noteTerminalOutput a cada linha que o terminal imprime.
var (
	terminalMu    sync.Mutex
	terminalLines []string
)

const terminalMaxLines = 200

func noteTerminalOutput(line string) {
	terminalMu.Lock()
	defer terminalMu.Unlock()
	for _, l := range strings.Split(strings.ReplaceAll(line, "\r\n", "\n"), "\n") {
		terminalLines = append(terminalLines, truncateRunes(l, 2000))
	}
	if len(terminalLines) > terminalMaxLines {
		terminalLines = terminalLines[len(terminalLines)-terminalMaxLines:]
	}
}

func clearTerminalOutput() {
	terminalMu.Lock()
	defer terminalMu.Unlock()
	terminalLines = nil
}

func terminalRecent(maxChars int) string {
	terminalMu.Lock()
	defer terminalMu.Unlock()
	if len(terminalLines) == 0 {
		return ""
	}
	text := strings.Join(terminalLines, "\n")
	if len(text) > maxChars {
		text = "…[saída anterior cortada]\n" + text[len(text)-maxChars:]
	}
	return text
}

// Trocáveis nos testes (sem rede de verdade).
var (
	powerWebSearch = webSearch
	powerWebFetch  = webFetch
)

var powerAtKindRe = regexp.MustCompile(`(?i)@(git|terminal|conversa|web|docs|url)`)

type powerMention struct{ kind, arg string }

// findPowerMentions acha as menções especiais sem engolir as seguintes:
// @url/@docs pegam só o primeiro token, @web pega a frase até o fim da
// linha, forma com parênteses pega o conteúdo exato. @gitignore e
// @docs/pasta (fronteira inválida) não são menção especial.
func findPowerMentions(text string) []powerMention {
	var out []powerMention
	pos := 0
	for pos < len(text) {
		loc := powerAtKindRe.FindStringSubmatchIndex(text[pos:])
		if loc == nil {
			break
		}
		start, end := pos+loc[0], pos+loc[1]
		kind := strings.ToLower(text[pos+loc[2] : pos+loc[3]])
		// fronteira: próximo caractere não pode continuar um nome/caminho
		if end < len(text) && strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./\\-", rune(text[end])) {
			pos = end
			continue
		}
		arg := ""
		consumed := end
		rest := text[end:]
		if strings.HasPrefix(rest, "(") {
			if close := strings.Index(rest, ")"); close >= 0 {
				arg = strings.TrimSpace(rest[1:close])
				consumed = end + close + 1
			}
		} else if len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
			line := rest
			if nl := strings.Index(line, "\n"); nl >= 0 {
				line = line[:nl]
			}
			trimmed := strings.TrimSpace(line)
			switch kind {
			case "web":
				arg = trimmed
				consumed = end + len(line)
			case "url", "docs":
				if fields := strings.Fields(trimmed); len(fields) > 0 {
					arg = fields[0]
					consumed = end + strings.Index(line, arg) + len(arg)
				}
			}
		}
		_ = start
		out = append(out, powerMention{kind: kind, arg: strings.TrimRight(arg, ".,;:)")})
		pos = consumed
		if pos <= start {
			pos = end
		}
	}
	return out
}

// expandPowerMentions resolve os @ especiais (@git, @terminal,
// @conversa, @web termo ou @web(termo), @docs lib, @url https://...)
// e anexa o contexto ao fim do texto, devolvendo os rótulos do que foi
// anexado. @arquivo comum NÃO é tocado (fluxo antigo cuida, sem
// duplicar). Limites: máx. 6 expansões, ~24 mil caracteres de contexto.
func expandPowerMentions(cfg *Config, text string) (string, []string) {
	return expandPowerMentionsWithHistory(cfg, nil, text)
}

func expandPowerMentionsWithHistory(cfg *Config, history []Message, text string) (string, []string) {
	mentions := findPowerMentions(text)
	if len(mentions) == 0 {
		return text, nil
	}
	var blocks []string
	var labels []string
	total := 0
	for _, m := range mentions {
		if len(blocks) >= 6 || total > 24000 {
			blocks = append(blocks, "[limite de contexto @ atingido; menções restantes não expandidas]")
			break
		}
		kind, arg := m.kind, m.arg
		var block, label string
		switch kind {
		case "git":
			block, label = powerAtGit(cfg), "git"
		case "terminal":
			if out := terminalRecent(6000); out != "" {
				block = "Saída recente do terminal:\n" + out
			} else {
				block = "[@terminal: nenhuma saída de terminal registrada ainda nesta sessão]"
			}
			label = "terminal"
		case "conversa":
			block, label = powerAtConversa(history), "conversa"
		case "web":
			if arg == "" {
				block = "[@web sem termo: escreva @web o que você quer buscar]"
				label = "web"
			} else {
				block = "Busca na web por \"" + arg + "\":\n" + truncate(powerWebSearch(arg), 6000)
				label = "web:" + arg
			}
		case "docs":
			if arg == "" {
				block = "[@docs sem biblioteca: escreva @docs nome-da-lib]"
				label = "docs"
			} else {
				q := arg + " documentação oficial docs"
				block = "Documentação de \"" + arg + "\" (busca focada em docs):\n" + truncate(powerWebSearch(q), 6000)
				label = "docs:" + arg
			}
		case "url":
			if arg == "" {
				block = "[@url sem endereço: escreva @url https://...]"
				label = "url"
			} else if _, err := validatePublicURL(arg); err != nil {
				block = "[@url bloqueada: " + err.Error() + " — só páginas públicas http/https, nunca rede local]"
				label = "url:" + arg
			} else {
				block = truncate(powerWebFetch(arg), 8000)
				label = "url:" + arg
			}
		}
		if block == "" {
			continue
		}
		blocks = append(blocks, fmt.Sprintf("--- Contexto @%s ---\n%s\n--- fim de @%s ---", label, block, label))
		labels = append(labels, label)
		total += len(block)
	}
	if len(blocks) == 0 {
		return text, nil
	}
	return text + "\n\nContexto anexado pelo usuário com @ (turbinado):\n" + strings.Join(blocks, "\n\n"), labels
}

func powerAtGit(cfg *Config) string {
	if cfg == nil || !gitAvailable() {
		return "[@git: git não encontrado neste computador]"
	}
	if !gitIsRepo(cfg) {
		return "[@git: esta pasta ainda não é um repositório git]"
	}
	var b strings.Builder
	if branch := gitBranch(cfg); branch != "" {
		b.WriteString("Branch: " + branch + "\n")
	}
	if status, err := gitCmd(cfg, "status", "--short"); err == nil {
		if strings.TrimSpace(status) == "" {
			b.WriteString("Status: limpo, nada alterado.\n")
		} else {
			b.WriteString("Status (arquivos alterados):\n" + truncate(status, 2000) + "\n")
		}
	}
	if stat, err := gitCmd(cfg, "diff", "--stat", "HEAD"); err == nil && strings.TrimSpace(stat) != "" {
		b.WriteString("\nResumo do diff:\n" + truncate(stat, 2000) + "\n")
	}
	if diff, err := gitCmd(cfg, "diff", "HEAD"); err == nil && strings.TrimSpace(diff) != "" {
		b.WriteString("\nDiff:\n" + truncate(diff, 8000))
	}
	return strings.TrimSpace(b.String())
}

func powerAtConversa(history []Message) string {
	if len(history) == 0 {
		return "[@conversa: ainda não há conversa anterior nesta sessão]"
	}
	start := 0
	if len(history) > 20 {
		start = len(history) - 20
	}
	var lines []string
	for _, m := range history[start:] {
		content := strings.TrimSpace(m.Content)
		if content == "" {
			continue
		}
		who := m.Role
		switch m.Role {
		case "user":
			who = "usuário"
		case "assistant":
			who = "assistente"
		case "tool":
			who = "ferramenta " + m.Name
		}
		lines = append(lines, "- "+who+": "+truncateRunes(strings.Join(strings.Fields(content), " "), 300))
	}
	if len(lines) == 0 {
		return "[@conversa: conversa anterior sem texto legível]"
	}
	return "Resumo da conversa atual (últimas mensagens):\n" + truncate(strings.Join(lines, "\n"), 6000)
}

/* ---------------- segredos: nunca enviar ---------------- */

var powerSecretRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(sk|pk|rk)-[A-Za-z0-9_\-]{12,}`),
	regexp.MustCompile(`\bgh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`\bAKIA[0-9A-Z]{16}\b`),
	regexp.MustCompile(`(?i)\bBearer\s+[A-Za-z0-9._\-]{12,}`),
	regexp.MustCompile(`(?i)\b(api[_-]?key|token|senha|password|secret)\s*[:=]\s*\S+`),
}

// redactPowerSecrets tira chaves/tokens conhecidos do texto antes de
// qualquer envio a provedor (varinha/grill) e do contexto montado.
func redactPowerSecrets(cfg *Config, s string) string {
	if cfg != nil {
		s = scrubToken(cfg, s)
		for _, pc := range cfg.Providers {
			if pc.APIKey != "" {
				s = strings.ReplaceAll(s, pc.APIKey, "•••")
			}
		}
	}
	for _, re := range powerSecretRes {
		s = re.ReplaceAllString(s, "•••")
	}
	return s
}

/* ---------------- chamada simples de modelo (varinha/grill) ---------------- */

// powerCallModel faz uma chamada simples (sem ferramentas) no provedor
// pedido ou no atual. Erro = sem modelo acessível (quem chama decide o
// fallback). Timeout de 60s pra UI não travar.
var powerCallModel = func(cfg *Config, providerID, modelID, system, user string) (string, error) {
	if cfg == nil {
		return "", fmt.Errorf("sem configuração")
	}
	candidates := providerCandidatesFor(cfg, providerID, modelID)
	if len(candidates) == 0 {
		return "", fmt.Errorf("nenhum provedor configurado")
	}
	pc := candidates[0].PC
	type result struct {
		text string
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		msg, _, err := callProvider(pc, []Message{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		}, nil, effortByID("medium"), nil)
		ch <- result{strings.TrimSpace(msg.Content), err}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			return "", r.err
		}
		if r.text == "" {
			return "", fmt.Errorf("modelo respondeu vazio")
		}
		return r.text, nil
	case <-time.After(60 * time.Second):
		return "", fmt.Errorf("modelo demorou demais")
	}
}

/* ---------------- 3. Varinha (melhorar prompt) ---------------- */

// improvePrompt reescreve o pedido com contexto do projeto (regras,
// memória relevante, arquivos recentes). Sem modelo acessível, devolve
// melhoria determinística por template com fallback=true.
func improvePrompt(cfg *Config, text, providerID, modelID string) (improved string, fallback bool) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", true
	}
	var ctxParts []string
	if cfg != nil {
		if _, rules := projectRules(cfg.projectDir()); strings.TrimSpace(rules) != "" {
			ctxParts = append(ctxParts, "Regras do projeto:"+truncate(rules, 1500))
		}
		if mem := memoryContext(cfg, text); mem != "" {
			ctxParts = append(ctxParts, truncate(mem, 1200))
		}
		files := powerWalkFiles(cfg.projectDir(), 4000)
		sort.Slice(files, func(a, b int) bool { return files[a].ModTime.After(files[b].ModTime) })
		var names []string
		for i, f := range files {
			if i >= 8 {
				break
			}
			names = append(names, f.Rel)
		}
		if len(names) > 0 {
			ctxParts = append(ctxParts, "Arquivos recentes do projeto: "+strings.Join(names, ", "))
		}
	}
	context := redactPowerSecrets(cfg, strings.Join(ctxParts, "\n"))
	safeText := redactPowerSecrets(cfg, text)
	system := "Você melhora pedidos pra um agente de código. Reescreva o pedido do usuário de forma clara e completa: objetivo, contexto relevante, requisitos, o que NÃO fazer e critério de pronto (como saber que terminou). Mantenha a intenção e o idioma (português). Não invente requisitos que mudam o pedido. Responda SÓ com o pedido melhorado, sem explicação antes ou depois."
	user := "Pedido original:\n" + safeText
	if context != "" {
		user += "\n\nContexto do projeto (use só o que for relevante):\n" + context
	}
	if out, err := powerCallModel(cfg, providerID, modelID, system, user); err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out), false
	}
	return improvePromptTemplate(text, context), true
}

// improvePromptTemplate: fallback determinístico (sem modelo).
func improvePromptTemplate(text, context string) string {
	obj := strings.TrimSpace(text)
	if obj != "" {
		r := []rune(obj)
		r[0] = []rune(strings.ToUpper(string(r[0])))[0]
		obj = string(r)
		if !strings.HasSuffix(obj, ".") && !strings.HasSuffix(obj, "!") && !strings.HasSuffix(obj, "?") {
			obj += "."
		}
	}
	var b strings.Builder
	b.WriteString("Objetivo: " + obj + "\n\n")
	if strings.TrimSpace(context) != "" {
		b.WriteString("Contexto do projeto:\n" + truncate(strings.TrimSpace(context), 1200) + "\n\n")
	}
	b.WriteString("Requisitos:\n")
	b.WriteString("- Leia os arquivos relevantes antes de editar; não invente conteúdo de arquivo.\n")
	b.WriteString("- Faça a menor mudança que resolve, seguindo o estilo que o projeto já usa.\n")
	b.WriteString("- Não apague nem reescreva partes que não têm relação com o pedido.\n")
	b.WriteString("- Se faltar uma informação que muda a solução, pergunte antes de executar.\n\n")
	b.WriteString("Critério de pronto:\n")
	b.WriteString("- O objetivo acima funciona de verdade (teste ou conferência executada, não só \"deve funcionar\").\n")
	b.WriteString("- Explique em português simples o que mudou, em quais arquivos e como testar.")
	return b.String()
}

/* ---------------- 4a. /modo ---------------- */

// modeInstructionV07 devolve a instrução do modo de trabalho
// (dev | pesquisa | revisao). Modo desconhecido = "".
func modeInstructionV07(modo string) string {
	switch strings.ToLower(strings.TrimSpace(modo)) {
	case "dev", "desenvolvimento":
		return "MODO DEV: foco em construir. Leia o código antes de editar, faça a menor mudança que resolve, rode testes/checagens de verdade e mostre o resultado. Explique o que mudou e como testar."
	case "pesquisa", "research":
		return "MODO PESQUISA: foco em investigar antes de concluir. Busque na web e leia as fontes (cite os links), compare alternativas com prós/contras honestos e separe fato confirmado de opinião. Não altere código sem o usuário pedir."
	case "revisao", "revisão", "review":
		return "MODO REVISÃO: foco em revisar o que já existe. Procure bugs, casos de borda, riscos de segurança e problemas de qualidade, nessa ordem, sempre com arquivo/linha e gravidade. Não invente problema: se estiver bom, diga o que está bom. Só corrija se o usuário pedir."
	}
	return ""
}

func setPowerMode(modo string) error {
	powerMu.Lock()
	defer powerMu.Unlock()
	st := loadPowerStoreLocked()
	st.Mode = modo
	return savePowerStoreLocked(st)
}

func currentPowerMode() string {
	modo := loadPowerStore().Mode
	if modeInstructionV07(modo) == "" {
		return "dev"
	}
	return modo
}

/* ---------------- 4b. /grill-me ---------------- */

type grillQuestion struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	AllowCustom bool     `json:"allowCustom"`
}

type grillAnswer struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// grillQuestions gera perguntas clicáveis pra ideia: modelo se houver,
// senão template determinístico (fallback=true).
func grillQuestions(cfg *Config, idea, providerID, modelID string) ([]grillQuestion, bool) {
	idea = strings.TrimSpace(idea)
	system := "Você faz perguntas curtas pra entender uma ideia antes de construir. Responda SÓ com um array JSON de 5 a 7 objetos {\"id\":\"curto\",\"question\":\"...\",\"options\":[\"...\",\"...\",\"...\"]} em português, cada pergunta com 3 ou 4 opções clicáveis e concretas sobre a ideia. Sem texto fora do JSON."
	if out, err := powerCallModel(cfg, providerID, modelID, system, "Ideia: "+redactPowerSecrets(cfg, idea)); err == nil {
		if qs := parseGrillQuestions(out); len(qs) >= 3 {
			return qs, false
		}
	}
	return grillTemplateQuestions(idea), true
}

func parseGrillQuestions(out string) []grillQuestion {
	start := strings.Index(out, "[")
	end := strings.LastIndex(out, "]")
	if start < 0 || end <= start {
		return nil
	}
	var raw []grillQuestion
	if err := json.Unmarshal([]byte(out[start:end+1]), &raw); err != nil {
		return nil
	}
	var qs []grillQuestion
	for i, q := range raw {
		q.Question = strings.TrimSpace(q.Question)
		if q.Question == "" || len(q.Options) < 2 {
			continue
		}
		if q.ID == "" {
			q.ID = fmt.Sprintf("q%d", i+1)
		}
		if len(q.Options) > 5 {
			q.Options = q.Options[:5]
		}
		q.AllowCustom = true
		qs = append(qs, q)
		if len(qs) >= 8 {
			break
		}
	}
	return qs
}

func grillTemplateQuestions(idea string) []grillQuestion {
	short := truncateRunes(strings.TrimSpace(idea), 80)
	return []grillQuestion{
		{ID: "escopo", Question: "Qual é o tamanho da primeira versão de \"" + short + "\"?", AllowCustom: true,
			Options: []string{"Mínima que já funciona (MVP)", "Completa, com tudo que imaginei", "Só um protótipo pra testar a ideia"}},
		{ID: "plataforma", Question: "Onde isso vai rodar?", AllowCustom: true,
			Options: []string{"No navegador (site)", "Programa no computador (Windows)", "No celular", "Site + celular"}},
		{ID: "publico", Question: "Quem vai usar?", AllowCustom: true,
			Options: []string{"Só eu", "Amigos/comunidade pequena", "Qualquer pessoa (público)"}},
		{ID: "visual", Question: "Como deve ser o visual?", AllowCustom: true,
			Options: []string{"Simples e limpo", "Bonito e caprichado, com animações", "Parecido com algo que já existe (digo qual)"}},
		{ID: "dados", Question: "Precisa guardar dados/contas?", AllowCustom: true,
			Options: []string{"Não, tudo na hora", "Salvar no próprio aparelho", "Conta com login e dados na nuvem"}},
		{ID: "prazo", Question: "Qual a pressa?", AllowCustom: true,
			Options: []string{"Sem pressa, capricha na qualidade", "Quero ver funcionando hoje, mesmo simples", "Meio-termo: rápido, mas bem feito"}},
	}
}

// grillFinalPrompt monta o pedido final a partir das respostas.
func grillFinalPrompt(idea string, answers []grillAnswer) string {
	var b strings.Builder
	b.WriteString("Quero construir isto: " + strings.TrimSpace(idea) + "\n\n")
	var decided []string
	for _, a := range answers {
		ans := strings.TrimSpace(a.Answer)
		if ans == "" {
			continue
		}
		q := strings.TrimSpace(a.Question)
		if q == "" {
			q = a.ID
		}
		decided = append(decided, "- "+q+" → "+ans)
	}
	if len(decided) > 0 {
		b.WriteString("Decisões que eu já tomei (siga estas):\n" + strings.Join(decided, "\n") + "\n\n")
	}
	b.WriteString("Como trabalhar:\n")
	b.WriteString("- Primeiro me mostre um plano curto do que vai construir e em quais arquivos.\n")
	b.WriteString("- Construa a primeira versão funcionando de verdade, sem placeholders quebrados.\n")
	b.WriteString("- Teste o caminho principal e me diga como abrir/testar.\n")
	b.WriteString("- Se alguma decisão acima conflitar com outra, me pergunte antes de escolher sozinho.")
	return b.String()
}

/* ---------------- 4c. /goal ---------------- */

type goalState struct {
	Running    bool   `json:"running"`
	Goal       string `json:"goal"`
	Round      int    `json:"round"`
	MaxRounds  int    `json:"maxRounds"`
	MaxMinutes int    `json:"maxMinutes"`
	Status     string `json:"status"` // idle | running | done | stopped | limit | error
	LastReply  string `json:"lastReply,omitempty"`
	Error      string `json:"error,omitempty"`
	StartedAt  int64  `json:"startedAt,omitempty"`
}

type goalRun struct {
	mu    sync.Mutex
	state goalState
	stop  chan struct{}
	once  sync.Once
}

func (g *goalRun) requestStop() { g.once.Do(func() { close(g.stop) }) }

func (g *goalRun) stopped() bool {
	select {
	case <-g.stop:
		return true
	default:
		return false
	}
}

func (g *goalRun) snapshot() goalState {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.state
}

func (g *goalRun) update(fn func(*goalState)) {
	g.mu.Lock()
	defer g.mu.Unlock()
	fn(&g.state)
}

var (
	goalMu  sync.Mutex
	goalCur *goalRun
)

// powerGoalRunner é o runAgent de verdade; trocável em teste se um dia
// precisar (o teste atual usa provedor mock HTTP, caminho real).
var powerGoalRunner = runAgent

func currentGoalState() goalState {
	goalMu.Lock()
	defer goalMu.Unlock()
	if goalCur == nil {
		return goalState{Status: "idle"}
	}
	return goalCur.snapshot()
}

// startGoal dispara as rodadas em goroutine. Erro se já houver uma
// meta rodando ou a meta estiver vazia.
func startGoal(s *server, goal string, maxRounds, maxMinutes int) (goalState, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return goalState{}, fmt.Errorf("informe a meta (o que precisa ficar pronto)")
	}
	if maxRounds <= 0 {
		maxRounds = 5
	}
	if maxRounds > 20 {
		maxRounds = 20
	}
	if maxMinutes <= 0 {
		maxMinutes = 15
	}
	if maxMinutes > 120 {
		maxMinutes = 120
	}
	goalMu.Lock()
	if goalCur != nil && goalCur.snapshot().Running {
		st := goalCur.snapshot()
		goalMu.Unlock()
		return st, fmt.Errorf("já existe uma meta rodando; pare ela antes de começar outra")
	}
	run := &goalRun{stop: make(chan struct{}), state: goalState{
		Running: true, Goal: goal, MaxRounds: maxRounds, MaxMinutes: maxMinutes,
		Status: "running", StartedAt: time.Now().Unix(),
	}}
	goalCur = run
	goalMu.Unlock()
	go runGoalRounds(s, run)
	return run.snapshot(), nil
}

func stopGoal() goalState {
	goalMu.Lock()
	run := goalCur
	goalMu.Unlock()
	if run == nil {
		return goalState{Status: "idle"}
	}
	run.requestStop()
	return run.snapshot()
}

func runGoalRounds(s *server, run *goalRun) {
	st := run.snapshot()
	deadline := time.Now().Add(time.Duration(st.MaxMinutes) * time.Minute)
	cfg := s.cfg.clone()
	var history []Message
	finish := func(status, errMsg string) {
		run.update(func(g *goalState) {
			g.Running = false
			g.Status = status
			if errMsg != "" {
				g.Error = errMsg
			}
		})
		s.broadcast(AgentEvent{Type: "goal", Status: status, Text: "Meta " + status + ": " + truncateRunes(st.Goal, 120)})
	}
	for round := 1; round <= st.MaxRounds; round++ {
		if run.stopped() {
			finish("stopped", "")
			return
		}
		if time.Now().After(deadline) {
			finish("limit", fmt.Sprintf("teto de tempo atingido (%d min)", st.MaxMinutes))
			return
		}
		run.update(func(g *goalState) { g.Round = round })
		var prompt string
		if round == 1 {
			prompt = "META: " + st.Goal + "\n\nTrabalhe nesta meta até concluir de verdade (construir, testar e conferir). Quando estiver 100% concluída e conferida, termine sua resposta com a linha exata: [META CONCLUÍDA]. Se ainda faltar algo, NÃO escreva essa linha — diga o que falta que eu mando continuar."
		} else {
			prompt = fmt.Sprintf("Continue a meta (rodada %d de %d): %s\n\nSe já estiver 100%% concluída e conferida, termine com a linha exata: [META CONCLUÍDA]. Senão, avance o próximo passo concreto.", round, st.MaxRounds, st.Goal)
		}
		opts := agentOptions{
			SystemExtra: modeInstructionV07(currentPowerMode()),
			Cancelled:   func() bool { return run.stopped() || time.Now().After(deadline) },
		}
		reply, newHistory, err := powerGoalRunner(cfg, history, prompt, opts, s.approver(s.broadcast), s.broadcast)
		if err != nil {
			if run.stopped() {
				finish("stopped", "")
			} else {
				finish("error", err.Error())
			}
			return
		}
		history = newHistory
		run.update(func(g *goalState) { g.LastReply = truncateRunes(reply, 2000) })
		if strings.Contains(reply, "[META CONCLUÍDA]") {
			finish("done", "")
			return
		}
	}
	finish("limit", fmt.Sprintf("teto de rodadas atingido (%d) sem o modelo declarar [META CONCLUÍDA]", st.MaxRounds))
}

/* ---------------- 5. Memória semântica local ----------------

   Técnica (declarada): vetor TF-IDF local sobre as notas da memória,
   com expansão por dicionário de sinônimos PT embutido (consulta e
   nota) e similaridade de cosseno. Não é embedding de rede nem de
   modelo — roda 100% local, sem baixar nada. O dicionário faz
   "entrar na conta" achar nota sobre "login/autenticação". */

type scoredNote struct {
	Note    memoryNote `json:"note"`
	Score   float64    `json:"score"`
	Matched []string   `json:"matched,omitempty"`
}

// Grupos de sinônimos PT (já sem acento, como o tokenizador entrega).
var powerSynonymGroups = [][]string{
	{"login", "autenticacao", "entrar", "conta", "acesso", "acessar", "senha", "signin", "logar", "usuario"},
	{"erro", "bug", "falha", "quebrou", "defeito", "problema", "crash", "travou"},
	{"pagamento", "pagar", "preco", "cobranca", "assinatura", "plano", "pix", "cartao"},
	{"banco", "dados", "database", "sql", "tabela", "registro"},
	{"arquivo", "file", "documento"},
	{"pasta", "diretorio", "folder"},
	{"tela", "interface", "ui", "visual", "layout", "pagina"},
	{"botao", "clicar", "clique", "button"},
	{"velocidade", "lento", "rapido", "performance", "desempenho", "otimizar"},
	{"teste", "testar", "testes", "conferir", "verificar", "validar"},
	{"publicar", "deploy", "lancar", "hospedar", "subir"},
	{"baixar", "download", "instalar", "instalacao"},
	{"atualizar", "update", "upgrade", "versao"},
	{"apagar", "excluir", "deletar", "remover", "limpar"},
	{"criar", "novo", "gerar", "adicionar", "montar"},
	{"corrigir", "consertar", "arrumar", "fix", "resolver"},
	{"buscar", "pesquisar", "procurar", "search", "consulta"},
	{"imagem", "foto", "icone", "logo", "figura"},
	{"video", "filme", "gravacao"},
	{"som", "audio", "voz", "musica"},
	{"mensagem", "chat", "conversa", "texto"},
	{"notificacao", "aviso", "alerta", "lembrete"},
	{"seguranca", "proteger", "permissao", "privacidade", "chave", "token"},
	{"backup", "copia", "restaurar", "salvar"},
	{"rede", "internet", "conexao", "online", "wifi"},
	{"celular", "mobile", "android", "iphone", "smartphone"},
	{"computador", "pc", "desktop", "windows", "notebook"},
	{"jogo", "game", "jogar", "jogador"},
	{"site", "website", "web", "dominio"},
	{"servidor", "server", "backend", "api", "vps"},
	{"memoria", "lembrar", "nota", "anotacao"},
	{"cor", "tema", "escuro", "claro", "dark"},
	{"idioma", "lingua", "traducao", "portugues", "ingles"},
	{"dinheiro", "vender", "venda", "lucro", "cliente", "negocio"},
}

var powerSynonyms = func() map[string][]string {
	m := map[string][]string{}
	for _, group := range powerSynonymGroups {
		for _, w := range group {
			for _, other := range group {
				if other != w {
					m[w] = append(m[w], other)
				}
			}
		}
	}
	return m
}()

func powerStem(w string) string {
	if len(w) > 5 && strings.HasSuffix(w, "mente") {
		w = strings.TrimSuffix(w, "mente")
	}
	if len(w) > 4 && strings.HasSuffix(w, "coes") {
		w = strings.TrimSuffix(w, "coes") + "cao"
	}
	if len(w) > 4 && strings.HasSuffix(w, "s") {
		w = strings.TrimSuffix(w, "s")
	}
	return w
}

func powerTokens(text string) []string {
	var out []string
	for _, w := range strings.FieldsFunc(studioNormalize(text), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if len(w) < 3 || memoryStopwords[w] {
			continue
		}
		out = append(out, powerStem(w))
	}
	return out
}

// semanticSearchMemory: TF-IDF + sinônimos PT + cosseno sobre as notas.
func semanticSearchMemory(projectDir, query string, limit int) []scoredNote {
	if limit <= 0 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}
	notes := searchMemoryNotes(projectDir, "")
	if len(notes) == 0 || strings.TrimSpace(query) == "" {
		return []scoredNote{}
	}
	// Documento = título (peso 3) + tags (peso 2) + corpo.
	docs := make([]map[string]float64, len(notes))
	df := map[string]int{}
	for i, n := range notes {
		tf := map[string]float64{}
		for _, t := range powerTokens(n.Title) {
			tf[t] += 3
		}
		for _, t := range powerTokens(strings.Join(n.Tags, " ")) {
			tf[t] += 2
		}
		for _, t := range powerTokens(n.Body) {
			tf[t]++
		}
		docs[i] = tf
		for t := range tf {
			df[t]++
		}
	}
	idf := func(term string) float64 {
		return math.Log(1 + float64(len(notes))/(1+float64(df[term])))
	}
	// Consulta expandida: termo vale 1, sinônimo vale 0,6.
	qvec := map[string]float64{}
	for _, t := range powerTokens(query) {
		qvec[t] += 1
		for _, syn := range powerSynonyms[t] {
			if qvec[syn] < 0.6 {
				qvec[syn] = 0.6
			}
		}
	}
	if len(qvec) == 0 {
		return []scoredNote{}
	}
	var qNorm float64
	for term, w := range qvec {
		v := w * idf(term)
		qvec[term] = v
		qNorm += v * v
	}
	qNorm = math.Sqrt(qNorm)
	if qNorm == 0 {
		return []scoredNote{}
	}
	var out []scoredNote
	for i, n := range notes {
		var dot, dNorm float64
		var matched []string
		for term, tf := range docs[i] {
			v := (1 + math.Log(tf)) * idf(term)
			dNorm += v * v
			if qw, ok := qvec[term]; ok {
				dot += qw * v
				matched = append(matched, term)
			}
		}
		if dot <= 0 || dNorm == 0 {
			continue
		}
		sort.Strings(matched)
		out = append(out, scoredNote{Note: n, Score: dot / (qNorm * math.Sqrt(dNorm)), Matched: matched})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Score != out[b].Score {
			return out[a].Score > out[b].Score
		}
		return out[a].Note.Created > out[b].Note.Created
	})
	if len(out) > limit {
		out = out[:limit]
	}
	if out == nil {
		out = []scoredNote{}
	}
	return out
}

/* ---------------- rotas (parte 1; resto em power2.go) ---------------- */

func registerPowerRoutes(mux *http.ServeMux, s *server) {
	// 1. Paleta Ctrl+P
	mux.HandleFunc("/api/palette", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			wsError(w, "Método não suportado aqui.")
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		writeJSON(w, map[string]any{
			"ok":    true,
			"query": r.URL.Query().Get("q"),
			"items": paletteSearch(s.cfg.projectDir(), r.URL.Query().Get("q"), limit),
		})
	})

	// 2. @ turbinado: preview/expansão pra UI
	mux.HandleFunc("/api/at/expand", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Text string `json:"text"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		s.historyMu.Lock()
		history := append([]Message(nil), s.history...)
		s.historyMu.Unlock()
		expanded, mentions := expandPowerMentionsWithHistory(s.cfg, history, in.Text)
		if mentions == nil {
			mentions = []string{}
		}
		writeJSON(w, map[string]any{"ok": true, "expanded": expanded, "mentions": mentions})
	})

	// 3. Varinha
	mux.HandleFunc("/api/prompt/improve", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Text     string `json:"text"`
			Provider string `json:"provider"`
			Model    string `json:"model"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Text) == "" {
			wsError(w, "Informe o texto do pedido pra melhorar.")
			return
		}
		improved, fallback := improvePrompt(s.cfg, in.Text, in.Provider, in.Model)
		writeJSON(w, map[string]any{
			"ok": true, "improved": improved, "original": in.Text, "fallback": fallback,
		})
	})

	// 4. /goal, /grill-me, /modo
	mux.HandleFunc("/api/goal/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Goal       string `json:"goal"`
			MaxRounds  int    `json:"maxRounds"`
			MaxMinutes int    `json:"maxMinutes"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		st, err := startGoal(s, in.Goal, in.MaxRounds, in.MaxMinutes)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": st})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": st})
	})
	mux.HandleFunc("/api/goal/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "state": currentGoalState()})
	})
	mux.HandleFunc("/api/goal/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": stopGoal()})
	})

	mux.HandleFunc("/api/grill", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Idea     string `json:"idea"`
			Provider string `json:"provider"`
			Model    string `json:"model"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Idea) == "" {
			wsError(w, "Informe a ideia pra eu fazer as perguntas.")
			return
		}
		questions, fallback := grillQuestions(s.cfg, in.Idea, in.Provider, in.Model)
		writeJSON(w, map[string]any{
			"ok": true, "idea": in.Idea, "questions": questions, "fallback": fallback,
		})
	})
	mux.HandleFunc("/api/grill/answer", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Idea    string        `json:"idea"`
			Answers []grillAnswer `json:"answers"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Idea) == "" {
			wsError(w, "Informe a ideia e as respostas.")
			return
		}
		writeJSON(w, map[string]any{
			"ok": true, "prompt": grillFinalPrompt(in.Idea, in.Answers),
		})
	})

	mux.HandleFunc("/api/mode", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			modo := currentPowerMode()
			writeJSON(w, map[string]any{
				"ok": true, "modo": modo, "instruction": modeInstructionV07(modo),
				"modes": []string{"dev", "pesquisa", "revisao"},
			})
			return
		}
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Modo string `json:"modo"`
			Mode string `json:"mode"`
		}
		if !decodeJSONBody(w, r, &in) {
			wsError(w, "JSON inválido no pedido.")
			return
		}
		modo := strings.ToLower(strings.TrimSpace(in.Modo))
		if modo == "" {
			modo = strings.ToLower(strings.TrimSpace(in.Mode))
		}
		if modeInstructionV07(modo) == "" {
			wsError(w, "Modo desconhecido. Use dev, pesquisa ou revisao.")
			return
		}
		powerMu.Lock()
		st := loadPowerStoreLocked()
		st.Mode = modo
		err := savePowerStoreLocked(st)
		powerMu.Unlock()
		if err != nil {
			wsError(w, "Não consegui salvar o modo: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok": true, "modo": modo, "instruction": modeInstructionV07(modo),
		})
	})

	// 5. Memória semântica
	mux.HandleFunc("/api/memory/semantic", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			wsError(w, "Método não suportado aqui.")
			return
		}
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		writeJSON(w, map[string]any{
			"ok":        true,
			"query":     r.URL.Query().Get("q"),
			"technique": "TF-IDF local + sinônimos PT embutidos + cosseno (sem rede, sem modelo)",
			"results":   semanticSearchMemory(s.cfg.projectDir(), r.URL.Query().Get("q"), limit),
		})
	})

	registerPowerRoutes2(mux, s)
}
