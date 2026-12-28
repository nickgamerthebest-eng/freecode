package main

/* v1.6.1-beta — Agentes conectados na Fábrica de Shorts (pedido do
   Nick: "colocar na fabrica de videos que possa conectar a por
   exemplo claude codex etc").

   Claude Code, Codex, OpenCode, Gemini CLI, Aider, Muse Code e
   agente personalizado viram motor da Fábrica: ideia, roteiro,
   cenas/código de animação, revisão e título/descrição. Cada etapa
   pode ter um agente escolhido ou ficar no automático (primeiro
   agente conectado e instalado; sem agente, IA Infinity/free do
   FreeCode e, por último, template offline — troca sempre declarada
   no log do pacote, a fila nunca trava).

   Regras: chamar só a CLI oficial em modo não-interativo, com
   aprovação do usuário vendo o comando exato antes de rodar,
   timeout, cancelar e log. Login/senha/chave são na ferramenta do
   agente — o FreeCode nunca pede nem guarda isso. O agente roda
   numa pasta de trabalho própria da Fábrica e o prompt manda
   responder só texto, sem editar arquivos. */

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ---------- catálogo ----------

type fabAgenteDef struct {
	ID         string   `json:"id"`
	Nome       string   `json:"nome"`
	Comando    string   `json:"comando"`
	Args       []string `json:"-"` // {prompt} é substituído
	VersaoArgs []string `json:"-"`
	Guia       string   `json:"guia"`
	Login      string   `json:"login"`
	Icone      string   `json:"icone"`
}

var fabAgentesCatalogo = []fabAgenteDef{
	{ID: "claude", Nome: "Claude Code", Comando: "claude",
		Args: []string{"-p", "{prompt}"}, VersaoArgs: []string{"--version"}, Icone: "terminal",
		Guia:  "Instale com: npm install -g @anthropic-ai/claude-code (precisa do Node.js). Depois feche e reabra o FreeCode.",
		Login: "Abra o terminal, rode claude uma vez e faça login na tela oficial da Anthropic. O FreeCode nunca pede sua senha ou chave."},
	{ID: "codex", Nome: "Codex (OpenAI)", Comando: "codex",
		Args:       []string{"exec", "--skip-git-repo-check", "--sandbox", "read-only", "{prompt}"},
		VersaoArgs: []string{"--version"}, Icone: "terminal",
		Guia:  "Instale com: npm install -g @openai/codex (precisa do Node.js). Depois feche e reabra o FreeCode.",
		Login: "Abra o terminal, rode codex e faça login na tela oficial da OpenAI. O FreeCode nunca pede sua senha ou chave."},
	{ID: "opencode", Nome: "OpenCode", Comando: "opencode",
		Args: []string{"run", "{prompt}"}, VersaoArgs: []string{"--version"}, Icone: "terminal",
		Guia:  "Instale pelo site oficial opencode.ai (ou npm install -g opencode-ai). Depois feche e reabra o FreeCode.",
		Login: "Abra o terminal, rode opencode e conecte seu provedor dentro dele. O FreeCode nunca pede sua senha ou chave."},
	{ID: "gemini", Nome: "Gemini CLI", Comando: "gemini",
		Args: []string{"-p", "{prompt}"}, VersaoArgs: []string{"--version"}, Icone: "sparkles",
		Guia:  "Instale com: npm install -g @google/gemini-cli (precisa do Node.js). Depois feche e reabra o FreeCode.",
		Login: "Abra o terminal, rode gemini uma vez e faça login com sua conta Google na tela oficial. O FreeCode nunca pede sua senha ou código."},
	{ID: "aider", Nome: "Aider", Comando: "aider",
		Args:       []string{"--message", "{prompt}", "--yes-always", "--no-auto-commits", "--no-suggest-shell-commands", "--no-stream"},
		VersaoArgs: []string{"--version"}, Icone: "terminal",
		Guia:  "Instale com: python -m pip install aider-chat (precisa do Python). Depois feche e reabra o FreeCode.",
		Login: "O Aider usa a chave do provedor configurada nele (variável de ambiente da sua conta). Configure no Aider; o FreeCode nunca pede sua chave."},
	{ID: "muse", Nome: "Muse Code", Comando: "muse",
		Args: []string{"exec", "{prompt}"}, VersaoArgs: []string{"--version"}, Icone: "sparkles",
		Guia:  "Instale o Muse Code oficial no PC. Depois feche e reabra o FreeCode pra ele aparecer aqui.",
		Login: "Abra o terminal, rode muse uma vez e faça login na ferramenta. O FreeCode nunca pede sua senha ou código."},
}

// Etapas da Fábrica que um agente pode fazer.
var fabEtapasAgente = []struct {
	ID, Nome, Descricao string
}{
	{"ideia", "Melhorar a ideia", "Deixa o tema mais forte antes de escrever"},
	{"roteiro", "Escrever o roteiro", "Texto falado do Short, no formato do modo"},
	{"cenas", "Cenas e animação", "Lista de cenas que o render desenha"},
	{"revisao", "Revisar o Short", "Reescreve o roteiro tirando o que está fraco"},
	{"titulo", "Título e descrição", "Título, descrição e tags prontos pra postar"},
}

func fabEtapaValida(id string) bool {
	for _, e := range fabEtapasAgente {
		if e.ID == id {
			return true
		}
	}
	return false
}

// ---------- config guardada só neste PC ----------

type fabAgenteCustom struct {
	ID         string `json:"id"`
	Nome       string `json:"nome"`
	Comando    string `json:"comando"`
	Argumentos string `json:"argumentos"` // ex.: run {prompt}
}

type fabAgentesConfig struct {
	Conectados     map[string]bool   `json:"conectados"`
	Personalizados []fabAgenteCustom `json:"personalizados"`
	Etapas         map[string]string `json:"etapas"` // auto | freecode | id do agente
	TimeoutSeg     int               `json:"timeoutSeg"`
}

func fabAgentesConfigPadrao() fabAgentesConfig {
	etapas := map[string]string{}
	for _, e := range fabEtapasAgente {
		etapas[e.ID] = "auto"
	}
	return fabAgentesConfig{Conectados: map[string]bool{}, Etapas: etapas, TimeoutSeg: 180}
}

func (s *fabServidor) fabAgentesConfigPath() string {
	return filepath.Join(s.baseDir, "agentes.json")
}

func (s *fabServidor) fabCarregarAgentesConfig() fabAgentesConfig {
	cfg := fabAgentesConfigPadrao()
	dados, err := os.ReadFile(s.fabAgentesConfigPath())
	if err != nil {
		return cfg
	}
	var lida fabAgentesConfig
	if json.Unmarshal(dados, &lida) != nil {
		return cfg
	}
	if lida.Conectados != nil {
		cfg.Conectados = lida.Conectados
	}
	cfg.Personalizados = lida.Personalizados
	for k, v := range lida.Etapas {
		if fabEtapaValida(k) {
			cfg.Etapas[k] = v
		}
	}
	if lida.TimeoutSeg >= 10 && lida.TimeoutSeg <= 900 {
		cfg.TimeoutSeg = lida.TimeoutSeg
	}
	return cfg
}

func (s *fabServidor) fabSalvarAgentesConfig(cfg fabAgentesConfig) error {
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return err
	}
	dados, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.fabAgentesConfigPath() + ".tmp"
	if err := os.WriteFile(tmp, dados, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.fabAgentesConfigPath())
}

// ---------- detecção ----------

// fabLookPath procura no PATH e nas pastas onde CLI de agente costuma
// morar (npm global, ~/.local/bin, Homebrew), porque o FreeCode pode
// ter sido aberto sem o PATH do terminal.
func fabLookPath(nome string) string {
	if strings.ContainsAny(nome, `/\`) {
		if st, err := os.Stat(nome); err == nil && !st.IsDir() {
			return nome
		}
		return ""
	}
	if p, err := exec.LookPath(nome); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	dirs := []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, "go", "bin"),
		filepath.Join(home, ".opencode", "bin"),
		"/opt/homebrew/bin", "/usr/local/bin",
	}
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			dirs = append(dirs, filepath.Join(appData, "npm"))
		}
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			dirs = append(dirs, filepath.Join(local, "Programs"))
		}
	}
	exts := []string{""}
	if runtime.GOOS == "windows" {
		exts = []string{".exe", ".cmd", ".bat", ""}
	}
	for _, dir := range dirs {
		for _, ext := range exts {
			p := filepath.Join(dir, nome+ext)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	return ""
}

func fabVersaoAgente(caminho string, args []string) string {
	if caminho == "" || len(args) == 0 {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := fabComandoExec(ctx, caminho, args)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return ""
	}
	linha := strings.TrimSpace(strings.Split(string(out), "\n")[0])
	if len(linha) > 80 {
		linha = linha[:80]
	}
	return linha
}

// fabComandoExec monta o comando; no Windows, shim .cmd/.bat do npm
// precisa passar pelo cmd /C.
func fabComandoExec(ctx context.Context, caminho string, args []string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		ext := strings.ToLower(filepath.Ext(caminho))
		if ext == ".cmd" || ext == ".bat" {
			return hiddenCmdContext(ctx, "cmd", append([]string{"/C", caminho}, args...)...)
		}
	}
	return hiddenCmdContext(ctx, caminho, args...)
}

type fabAgenteStatus struct {
	fabAgenteDef
	Instalado      bool   `json:"instalado"`
	Caminho        string `json:"caminho,omitempty"`
	Versao         string `json:"versao,omitempty"`
	Conectado      bool   `json:"conectado"`
	Personalizado  bool   `json:"personalizado,omitempty"`
	Argumentos     string `json:"argumentos,omitempty"`
	ComandoExemplo string `json:"comandoExemplo"`
}

func fabComandoTexto(def fabAgenteDef, prompt string) string {
	partes := []string{def.Comando}
	for _, a := range def.Args {
		if a == "{prompt}" {
			p := prompt
			if len([]rune(p)) > 90 {
				p = string([]rune(p)[:90]) + "…"
			}
			partes = append(partes, `"`+p+`"`)
		} else {
			partes = append(partes, a)
		}
	}
	return strings.Join(partes, " ")
}

func (s *fabServidor) fabAgentesDefs(cfg fabAgentesConfig) []fabAgenteDef {
	defs := append([]fabAgenteDef{}, fabAgentesCatalogo...)
	for _, c := range cfg.Personalizados {
		defs = append(defs, fabAgenteDef{
			ID: c.ID, Nome: c.Nome, Comando: c.Comando,
			Args: fabParseArgumentos(c.Argumentos), VersaoArgs: []string{"--version"},
			Icone: "terminal",
			Guia:  "Agente personalizado que você adicionou. O comando roda direto, sem shell.",
			Login: "Login e chave são na ferramenta desse agente. O FreeCode nunca pede senha ou chave.",
		})
	}
	return defs
}

func (s *fabServidor) fabAgentesStatus(cfg fabAgentesConfig) []fabAgenteStatus {
	personalizados := map[string]fabAgenteCustom{}
	for _, c := range cfg.Personalizados {
		personalizados[c.ID] = c
	}
	var out []fabAgenteStatus
	for _, def := range s.fabAgentesDefs(cfg) {
		caminho := fabLookPath(def.Comando)
		st := fabAgenteStatus{
			fabAgenteDef: def, Instalado: caminho != "", Caminho: caminho,
			Conectado:      cfg.Conectados[def.ID],
			ComandoExemplo: fabComandoTexto(def, "seu pedido aqui"),
		}
		if c, ok := personalizados[def.ID]; ok {
			st.Personalizado = true
			st.Argumentos = c.Argumentos
		}
		if caminho != "" {
			st.Versao = fabVersaoAgente(caminho, def.VersaoArgs)
		}
		out = append(out, st)
	}
	return out
}

func (s *fabServidor) fabAgentePorID(cfg fabAgentesConfig, id string) (fabAgenteStatus, bool) {
	for _, st := range s.fabAgentesStatus(cfg) {
		if st.ID == id {
			return st, true
		}
	}
	return fabAgenteStatus{}, false
}

// fabResolverEtapa decide quem faz a etapa. Devolve o agente (se for
// agente externo utilizável) e o motivo quando cai pro FreeCode.
func (s *fabServidor) fabResolverEtapa(cfg fabAgentesConfig, etapa string) (fabAgenteStatus, bool, string) {
	escolha := cfg.Etapas[etapa]
	if escolha == "" {
		escolha = "auto"
	}
	if escolha == "freecode" {
		return fabAgenteStatus{}, false, "etapa configurada pra IA do FreeCode (Infinity/free)"
	}
	status := s.fabAgentesStatus(cfg)
	if escolha == "auto" {
		for _, st := range status {
			if st.Conectado && st.Instalado {
				return st, true, ""
			}
		}
		return fabAgenteStatus{}, false, "nenhum agente conectado e instalado — usando a IA do FreeCode (Infinity/free)"
	}
	for _, st := range status {
		if st.ID != escolha {
			continue
		}
		if !st.Instalado {
			return fabAgenteStatus{}, false, st.Nome + " não está instalado neste PC — usando a IA do FreeCode (Infinity/free)"
		}
		if !st.Conectado {
			return fabAgenteStatus{}, false, st.Nome + " não está conectado na Fábrica — usando a IA do FreeCode (Infinity/free)"
		}
		return st, true, ""
	}
	return fabAgenteStatus{}, false, "agente escolhido não existe mais — usando a IA do FreeCode (Infinity/free)"
}

// ---------- execução ----------

type fabBufferLimitado struct {
	buf bytes.Buffer
	max int
}

func (b *fabBufferLimitado) Write(p []byte) (int, error) {
	if b.buf.Len() < b.max {
		restante := b.max - b.buf.Len()
		if len(p) > restante {
			b.buf.Write(p[:restante])
		} else {
			b.buf.Write(p)
		}
	}
	return len(p), nil
}

var fabAnsiRe = regexp.MustCompile("\x1b\\[[0-9;?]*[a-zA-Z]")

func fabLimparSaidaAgente(s string) string {
	s = fabAnsiRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.TrimSpace(s)
}

// fabExecutarAgente roda a CLI oficial do agente em modo
// não-interativo. Quem chama já conferiu a aprovação do usuário.
func (s *fabServidor) fabExecutarAgente(ctx context.Context, st fabAgenteStatus, prompt string, timeoutSeg int) (string, []string, error) {
	if timeoutSeg < 10 || timeoutSeg > 900 {
		timeoutSeg = 180
	}
	caminho := st.Caminho
	if caminho == "" {
		caminho = fabLookPath(st.Comando)
	}
	if caminho == "" {
		return "", []string{st.Nome + ": comando " + st.Comando + " não encontrado no PATH"},
			fmt.Errorf("%s não está instalado neste PC", st.Nome)
	}
	args := make([]string, 0, len(st.Args)+1)
	temPrompt := false
	for _, a := range st.Args {
		if a == "{prompt}" {
			args = append(args, prompt)
			temPrompt = true
		} else {
			args = append(args, a)
		}
	}
	if !temPrompt {
		args = append(args, prompt)
	}
	pasta := filepath.Join(s.baseDir, "agentes-trabalho")
	_ = os.MkdirAll(pasta, 0o755)

	cctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSeg)*time.Second)
	defer cancel()
	cmd := fabComandoExec(cctx, caminho, args)
	cmd.Dir = pasta
	cmd.Env = append(os.Environ(), "FREECODE_FABRICA=1", "NO_COLOR=1", "TERM=dumb", "CI=1")
	cmd.Stdin = strings.NewReader("")
	stdout := &fabBufferLimitado{max: 256 << 10}
	stderr := &fabBufferLimitado{max: 64 << 10}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	// se o agente deixar processo filho segurando a saída, cancelar/
	// timeout não pode travar esperando o pipe fechar
	cmd.WaitDelay = 1500 * time.Millisecond

	inicio := time.Now()
	log := []string{
		"comando aprovado por você: " + fabComandoTexto(st.fabAgenteDef, prompt),
		"pasta de trabalho: " + pasta,
	}
	err := cmd.Run()
	dur := time.Since(inicio).Round(time.Second)
	saida := fabLimparSaidaAgente(stdout.buf.String())
	erroTexto := fabLimparSaidaAgente(stderr.buf.String())
	if saida == "" && err == nil {
		saida = erroTexto
	}
	if cctx.Err() == context.DeadlineExceeded {
		log = append(log, fmt.Sprintf("%s passou do tempo limite de %ds e foi parado", st.Nome, timeoutSeg))
		return "", log, fmt.Errorf("%s passou do tempo limite de %ds", st.Nome, timeoutSeg)
	}
	if ctx.Err() == context.Canceled {
		log = append(log, st.Nome+" cancelado por você depois de "+dur.String())
		return "", log, errors.New("cancelado por você")
	}
	if err != nil {
		detalhe := erroTexto
		if len([]rune(detalhe)) > 300 {
			detalhe = string([]rune(detalhe)[:300]) + "…"
		}
		log = append(log, fmt.Sprintf("%s terminou com erro depois de %s: %v %s", st.Nome, dur, err, detalhe))
		return "", log, fmt.Errorf("%s falhou (%v). Confira se ele está logado na ferramenta dele", st.Nome, err)
	}
	if saida == "" {
		log = append(log, st.Nome+" terminou sem responder nada depois de "+dur.String())
		return "", log, fmt.Errorf("%s não respondeu nada", st.Nome)
	}
	log = append(log, fmt.Sprintf("%s respondeu em %s (%d caracteres)", st.Nome, dur, len([]rune(saida))))
	return saida, log, nil
}

// ---------- execuções com log e cancelar ----------

type fabAgenteRun struct {
	ID       string   `json:"id"`
	AgenteID string   `json:"agenteId"`
	Nome     string   `json:"nome"`
	Etapa    string   `json:"etapa"`
	Status   string   `json:"status"` // rodando | pronto | erro | cancelado
	Comando  string   `json:"comando"`
	Log      []string `json:"log"`
	Saida    string   `json:"saida,omitempty"`
	Erro     string   `json:"erro,omitempty"`
	Inicio   string   `json:"inicio"`
	Fim      string   `json:"fim,omitempty"`
	cancel   context.CancelFunc
}

func (s *fabServidor) fabIniciarRunAgente(st fabAgenteStatus, etapa, prompt string, timeoutSeg int) *fabAgenteRun {
	run := &fabAgenteRun{
		ID: fmt.Sprintf("%d", time.Now().UnixNano()), AgenteID: st.ID, Nome: st.Nome,
		Etapa: etapa, Status: "rodando", Comando: fabComandoTexto(st.fabAgenteDef, prompt),
		Inicio: time.Now().Format("02/01 15:04:05"),
	}
	ctx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	s.agentesMu.Lock()
	if s.agenteRuns == nil {
		s.agenteRuns = map[string]*fabAgenteRun{}
	}
	s.agenteRuns[run.ID] = run
	s.agenteRunsOrdem = append(s.agenteRunsOrdem, run.ID)
	s.agentesMu.Unlock()
	go func() {
		saida, log, err := s.fabExecutarAgente(ctx, st, prompt, timeoutSeg)
		s.agentesMu.Lock()
		run.Log = log
		run.Fim = time.Now().Format("02/01 15:04:05")
		switch {
		case err == nil:
			run.Status, run.Saida = "pronto", saida
		case ctx.Err() == context.Canceled:
			run.Status, run.Erro = "cancelado", err.Error()
		default:
			run.Status, run.Erro = "erro", err.Error()
		}
		s.agentesMu.Unlock()
	}()
	return run
}

func (s *fabServidor) fabListarRunsAgente() []fabAgenteRun {
	s.agentesMu.Lock()
	defer s.agentesMu.Unlock()
	var out []fabAgenteRun
	for i := len(s.agenteRunsOrdem) - 1; i >= 0 && len(out) < 20; i-- {
		if r := s.agenteRuns[s.agenteRunsOrdem[i]]; r != nil {
			copia := *r
			copia.cancel = nil
			out = append(out, copia)
		}
	}
	if out == nil {
		out = []fabAgenteRun{}
	}
	return out
}

// ---------- aprovação ----------

var errFabAgenteAprovacao = errors.New("precisa da sua aprovação pra rodar o agente")

// fabComandosPlanejados lista os comandos de agente que um pedido
// rodaria, pra tela pedir aprovação vendo o comando exato.
func (s *fabServidor) fabComandosPlanejados(cfg fabAgentesConfig, p fabPedidoShort) []string {
	if !p.UsarIA {
		return nil
	}
	etapas := []string{"ideia", "cenas", "revisao", "titulo"}
	if strings.TrimSpace(p.Roteiro) == "" {
		etapas = append([]string{"roteiro"}, etapas...)
	}
	var comandos []string
	vistos := map[string]bool{}
	for _, etapa := range etapas {
		if st, usar, _ := s.fabResolverEtapa(cfg, etapa); usar {
			cmd := fabComandoTexto(st.fabAgenteDef, "pedido da etapa "+etapa)
			if !vistos[cmd] {
				vistos[cmd] = true
				comandos = append(comandos, cmd)
			}
		}
	}
	sort.Strings(comandos)
	return comandos
}

// ---------- prompts por etapa ----------

func fabPromptAgente(etapa string, modo fabModo, tema string, pac fabPacote) string {
	base := "Você é o motor da Fábrica de Shorts do Nick. Responda SÓ com o texto pedido, em português informal, sem explicação, sem markdown, sem editar arquivos e sem rodar comandos. "
	switch etapa {
	case "ideia":
		return base + fmt.Sprintf("Modo: %s. Melhore esta ideia de Short deixando o gancho mais forte, em UMA frase curta: %s", modo.Nome, tema)
	case "roteiro":
		return fabPromptIA(modo, tema) + " Responda só o roteiro falado, sem editar arquivos e sem rodar comandos."
	case "cenas":
		return base + fmt.Sprintf("Modo: %s. Tema: %s. Roteiro: %s. Liste de 4 a 6 cenas visuais curtas pra animação 2D desse Short, uma por linha, só o nome da cena em cada linha.", modo.Nome, tema, pac.Roteiro)
	case "revisao":
		return base + fmt.Sprintf("Revise este roteiro de Short: gancho forte nos 3 primeiros segundos, frases curtas, virada no final, 60 a 90 palavras, sem pedir comentário (CTA é inscrever e compartilhar). Devolva SÓ o roteiro revisado: %s", pac.Roteiro)
	case "titulo":
		return base + fmt.Sprintf("Tema: %s. Roteiro: %s. Responda SÓ um JSON válido neste formato: {\"titulo\":\"...\",\"descricao\":\"...\",\"tags\":[\"...\",\"...\"]} com título chamativo de Short, descrição curta e 5 tags.", tema, pac.Roteiro)
	}
	return base + tema
}

func fabParseCenasAgente(saida string) []string {
	var cenas []string
	for _, linha := range strings.Split(saida, "\n") {
		linha = strings.TrimSpace(strings.TrimLeft(linha, "-*•0123456789.) "))
		if linha == "" || len([]rune(linha)) > 60 {
			continue
		}
		cenas = append(cenas, linha)
		if len(cenas) >= 8 {
			break
		}
	}
	if len(cenas) < 3 {
		return nil
	}
	return cenas
}

func fabParseTituloAgente(saida string, pac *fabPacote) bool {
	inicio := strings.Index(saida, "{")
	fim := strings.LastIndex(saida, "}")
	if inicio < 0 || fim <= inicio {
		return false
	}
	var out struct {
		Titulo    string   `json:"titulo"`
		Descricao string   `json:"descricao"`
		Tags      []string `json:"tags"`
	}
	if json.Unmarshal([]byte(saida[inicio:fim+1]), &out) != nil || strings.TrimSpace(out.Titulo) == "" {
		return false
	}
	pac.Titulo = strings.TrimSpace(out.Titulo)
	if strings.TrimSpace(out.Descricao) != "" {
		pac.Descricao = strings.TrimSpace(out.Descricao)
	}
	if len(out.Tags) > 0 {
		pac.Tags = out.Tags
	}
	return true
}

// ---------- argumentos do agente personalizado ----------

// fabParseArgumentos divide "run {prompt}" respeitando aspas simples
// e duplas. Sem shell: cada pedaço vira um argumento direto.
func fabParseArgumentos(s string) []string {
	var args []string
	var atual strings.Builder
	var aspas rune
	tem := false
	for _, r := range s {
		switch {
		case aspas != 0:
			if r == aspas {
				aspas = 0
			} else {
				atual.WriteRune(r)
			}
		case r == '"' || r == '\'':
			aspas = r
			tem = true
		case r == ' ' || r == '\t':
			if tem || atual.Len() > 0 {
				args = append(args, atual.String())
				atual.Reset()
				tem = false
			}
		default:
			atual.WriteRune(r)
			tem = true
		}
	}
	if tem || atual.Len() > 0 {
		args = append(args, atual.String())
	}
	return args
}

func fabValidarAgenteCustom(nome, comando, argumentos string) error {
	if len([]rune(strings.TrimSpace(nome))) < 2 || len([]rune(nome)) > 40 {
		return errors.New("dê um nome pro agente (2 a 40 letras)")
	}
	comando = strings.TrimSpace(comando)
	if comando == "" || strings.ContainsAny(comando, ";&|<>`$\n\r\"'") {
		return errors.New("comando inválido: coloque só o nome do programa (ex.: meu-agente) ou o caminho dele, sem shell")
	}
	if strings.ContainsAny(argumentos, "\n\r") {
		return errors.New("argumentos inválidos")
	}
	return nil
}

// ---------- rotas ----------

func registerFabAgentesRoutes(mux *http.ServeMux, s *server, fab *fabServidor) {
	mux.HandleFunc("GET /api/fabrica/agentes", func(w http.ResponseWriter, r *http.Request) {
		cfg := fab.fabCarregarAgentesConfig()
		etapas := []map[string]string{}
		for _, e := range fabEtapasAgente {
			etapas = append(etapas, map[string]string{"id": e.ID, "nome": e.Nome, "descricao": e.Descricao})
		}
		fabEscreverJSON(w, 200, map[string]any{
			"ok": true, "agentes": fab.fabAgentesStatus(cfg),
			"etapas": etapas, "escolhas": cfg.Etapas, "timeoutSeg": cfg.TimeoutSeg,
			"aviso": "Login, senha e chave são na ferramenta de cada agente. O FreeCode nunca pede nem guarda isso. Rodar agente pede sua aprovação vendo o comando exato.",
		})
	})
	mux.HandleFunc("POST /api/fabrica/agentes/conectar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID        string `json:"id"`
			Conectado bool   `json:"conectado"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		cfg := fab.fabCarregarAgentesConfig()
		st, ok := fab.fabAgentePorID(cfg, in.ID)
		if !ok {
			fabErroJSON(w, 404, "agente não encontrado")
			return
		}
		if in.Conectado && !st.Instalado {
			fabErroJSON(w, 400, st.Nome+" ainda não está instalado neste PC. "+st.Guia)
			return
		}
		cfg.Conectados[in.ID] = in.Conectado
		if err := fab.fabSalvarAgentesConfig(cfg); err != nil {
			fabErroJSON(w, 500, err.Error())
			return
		}
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "agentes": fab.fabAgentesStatus(cfg)})
	})
	mux.HandleFunc("POST /api/fabrica/agentes/personalizado", func(w http.ResponseWriter, r *http.Request) {
		var in fabAgenteCustom
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		in.Nome = strings.TrimSpace(in.Nome)
		in.Comando = strings.TrimSpace(in.Comando)
		in.Argumentos = strings.TrimSpace(in.Argumentos)
		if err := fabValidarAgenteCustom(in.Nome, in.Comando, in.Argumentos); err != nil {
			fabErroJSON(w, 400, err.Error())
			return
		}
		cfg := fab.fabCarregarAgentesConfig()
		in.ID = "custom-" + fabSlugify(in.Nome)
		for _, c := range cfg.Personalizados {
			if c.ID == in.ID {
				fabErroJSON(w, 400, "já existe um agente personalizado com esse nome")
				return
			}
		}
		cfg.Personalizados = append(cfg.Personalizados, in)
		if err := fab.fabSalvarAgentesConfig(cfg); err != nil {
			fabErroJSON(w, 500, err.Error())
			return
		}
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "agentes": fab.fabAgentesStatus(cfg)})
	})
	mux.HandleFunc("POST /api/fabrica/agentes/remover", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		cfg := fab.fabCarregarAgentesConfig()
		restantes := cfg.Personalizados[:0]
		achou := false
		for _, c := range cfg.Personalizados {
			if c.ID == in.ID {
				achou = true
				continue
			}
			restantes = append(restantes, c)
		}
		if !achou {
			fabErroJSON(w, 404, "só dá pra remover agente personalizado")
			return
		}
		cfg.Personalizados = restantes
		delete(cfg.Conectados, in.ID)
		for etapa, escolha := range cfg.Etapas {
			if escolha == in.ID {
				cfg.Etapas[etapa] = "auto"
			}
		}
		if err := fab.fabSalvarAgentesConfig(cfg); err != nil {
			fabErroJSON(w, 500, err.Error())
			return
		}
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "agentes": fab.fabAgentesStatus(cfg), "escolhas": cfg.Etapas})
	})
	mux.HandleFunc("POST /api/fabrica/agentes/etapas", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Escolhas   map[string]string `json:"escolhas"`
			TimeoutSeg int               `json:"timeoutSeg"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		cfg := fab.fabCarregarAgentesConfig()
		validos := map[string]bool{"auto": true, "freecode": true}
		for _, def := range fab.fabAgentesDefs(cfg) {
			validos[def.ID] = true
		}
		for etapa, escolha := range in.Escolhas {
			if !fabEtapaValida(etapa) || !validos[escolha] {
				fabErroJSON(w, 400, "escolha inválida pra etapa "+etapa)
				return
			}
			cfg.Etapas[etapa] = escolha
		}
		if in.TimeoutSeg != 0 {
			if in.TimeoutSeg < 10 || in.TimeoutSeg > 900 {
				fabErroJSON(w, 400, "tempo limite entre 10 e 900 segundos")
				return
			}
			cfg.TimeoutSeg = in.TimeoutSeg
		}
		if err := fab.fabSalvarAgentesConfig(cfg); err != nil {
			fabErroJSON(w, 500, err.Error())
			return
		}
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "escolhas": cfg.Etapas, "timeoutSeg": cfg.TimeoutSeg})
	})
	executar := func(w http.ResponseWriter, r *http.Request, etapaPadrao, promptPadrao string) {
		var in struct {
			ID       string `json:"id"`
			Etapa    string `json:"etapa"`
			Prompt   string `json:"prompt"`
			Aprovado bool   `json:"aprovado"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		cfg := fab.fabCarregarAgentesConfig()
		st, ok := fab.fabAgentePorID(cfg, in.ID)
		if !ok {
			fabErroJSON(w, 404, "agente não encontrado")
			return
		}
		if !st.Instalado {
			fabErroJSON(w, 400, st.Nome+" não está instalado neste PC. "+st.Guia)
			return
		}
		etapa := in.Etapa
		if etapa == "" {
			etapa = etapaPadrao
		}
		prompt := strings.TrimSpace(in.Prompt)
		if prompt == "" {
			prompt = promptPadrao
		}
		if !in.Aprovado {
			fabEscreverJSON(w, 428, map[string]any{
				"ok": false, "precisaAprovacao": true,
				"erro":    "Confira o comando exato e aprove pra rodar o agente.",
				"comando": fabComandoTexto(st.fabAgenteDef, prompt),
			})
			return
		}
		run := fab.fabIniciarRunAgente(st, etapa, prompt, cfg.TimeoutSeg)
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "run": run})
	}
	mux.HandleFunc("POST /api/fabrica/agentes/testar", func(w http.ResponseWriter, r *http.Request) {
		executar(w, r, "teste", "Responda só com a palavra: conectado")
	})
	mux.HandleFunc("POST /api/fabrica/agentes/executar", func(w http.ResponseWriter, r *http.Request) {
		executar(w, r, "manual", "")
	})
	mux.HandleFunc("GET /api/fabrica/agentes/runs", func(w http.ResponseWriter, r *http.Request) {
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "runs": fab.fabListarRunsAgente()})
	})
	mux.HandleFunc("POST /api/fabrica/agentes/cancelar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&in) != nil {
			fabErroJSON(w, 400, "JSON inválido")
			return
		}
		fab.agentesMu.Lock()
		run := fab.agenteRuns[in.ID]
		fab.agentesMu.Unlock()
		if run == nil || run.cancel == nil {
			fabErroJSON(w, 404, "execução não encontrada")
			return
		}
		run.cancel()
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "aviso": "Cancelando " + run.Nome + "…"})
	})
	_ = s
}

// resumo pro celular pareado (sem caminho de pasta do PC)
func (s *fabServidor) fabAgentesResumoRemoto() []map[string]any {
	cfg := s.fabCarregarAgentesConfig()
	var out []map[string]any
	for _, st := range s.fabAgentesStatus(cfg) {
		out = append(out, map[string]any{
			"id": st.ID, "nome": st.Nome, "instalado": st.Instalado,
			"conectado": st.Conectado, "versao": st.Versao,
		})
	}
	return out
}
