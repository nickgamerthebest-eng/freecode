package main

/* Daemon em segundo plano (v0.7).

   Mesmo binário, subcomando `freecode daemon`: processo separado que
   continua trabalhando com a janela fechada. Servidor HTTP só em
   127.0.0.1, porta fixa configurável (padrão 3849, cfg.DaemonPort ou
   FREECODE_DAEMON_PORT), IPC protegido por token aleatório em
   ~/.freecode/daemon.json (0600) — todo endpoint exige o header
   X-FC-Daemon-Token. Fila de trabalhos persistida em daemon-jobs.json
   (sobrevive a reinício: running volta pra queued), máx. 2 ao mesmo
   tempo (cfg.DaemonMaxConcurrent). Aprovações dos trabalhos vão pra
   caixa "Precisa de você" (inbox.go) e esperam até 24h. Rotinas
   agendadas rodam via startTaskScheduler com server próprio — limite
   honesto: aprovação de ROTINA ainda usa o cartão do chat daquele
   server (tasks.go), que ninguém vê no daemon, e expira negando em
   5min; trocar pra caixa é integração do pai em tasks.go.
   Log em ~/.freecode/daemon.log com rotação simples por tamanho. */

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const daemonDefaultPort = 3849

type daemonJob struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Prompt   string `json:"prompt"`
	Kind     string `json:"kind,omitempty"`  // "" = agente | projeto2
	RefID    string `json:"refId,omitempty"` // run do Projeto v2
	Status   string `json:"status"`          // queued|running|done|error|cancelled
	Created  int64  `json:"created"`
	Started  int64  `json:"started,omitempty"`
	Finished int64  `json:"finished,omitempty"`
	Result   string `json:"result,omitempty"`
	Error    string `json:"error,omitempty"`
}

type daemonJobsStore struct {
	Jobs []daemonJob `json:"jobs,omitempty"`
}

type daemonInfo struct {
	PID       int    `json:"pid"`
	Port      int    `json:"port"`
	Token     string `json:"token"`
	StartedAt int64  `json:"startedAt"`
}

func daemonInfoPath() string { return filepath.Join(homeDir(), "daemon.json") }
func daemonJobsPath() string { return filepath.Join(homeDir(), "daemon-jobs.json") }
func daemonLogPath() string  { return filepath.Join(homeDir(), "daemon.log") }
func daemonPort(cfg *Config) int {
	if v := os.Getenv("FREECODE_DAEMON_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n < 65536 {
			return n
		}
	}
	if cfg != nil && cfg.DaemonPort > 0 && cfg.DaemonPort < 65536 {
		return cfg.DaemonPort
	}
	return daemonDefaultPort
}
func daemonMaxConcurrent(cfg *Config) int {
	if cfg != nil && cfg.DaemonMaxConcurrent >= 1 && cfg.DaemonMaxConcurrent <= 8 {
		return cfg.DaemonMaxConcurrent
	}
	return 2
}

/* ---- log ---- */

var daemonLogMu sync.Mutex

func daemonLog(format string, args ...any) {
	daemonLogMu.Lock()
	defer daemonLogMu.Unlock()
	_ = os.MkdirAll(homeDir(), 0o700)
	// Rotação simples: passou de 1MB, vira daemon.log.old (sobrescreve).
	if info, err := os.Stat(daemonLogPath()); err == nil && info.Size() > 1<<20 {
		_ = os.Rename(daemonLogPath(), daemonLogPath()+".old")
	}
	f, err := os.OpenFile(daemonLogPath(), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

func daemonLogTail(lines int) []string {
	data, err := os.ReadFile(daemonLogPath())
	if err != nil {
		return []string{}
	}
	all := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(all) > lines {
		all = all[len(all)-lines:]
	}
	if len(all) == 1 && all[0] == "" {
		return []string{}
	}
	return all
}

/* ---- notificação do sistema (best-effort, sem dependência) ---- */

// notifySystem tenta avisar pelo sistema operacional. Se não der,
// silêncio: o aviso sempre fica registrado na caixa de entrada.
func notifySystem(title, body string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		esc := func(s string) string { return strings.ReplaceAll(s, "'", "''") }
		script := fmt.Sprintf(
			`[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] > $null; `+
				`$xml = [Windows.UI.Notifications.ToastNotificationManager]::GetTemplateContent([Windows.UI.Notifications.ToastTemplateType]::ToastText02); `+
				`$texts = $xml.GetElementsByTagName('text'); $texts.Item(0).AppendChild($xml.CreateTextNode('%s')) > $null; $texts.Item(1).AppendChild($xml.CreateTextNode('%s')) > $null; `+
				`$toast = [Windows.UI.Notifications.ToastNotification]::new($xml); `+
				`[Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('{1AC14E77-02E7-4E5D-B744-2BA7F11A8C4C}\WindowsPowerShell\v1.0\powershell.exe').Show($toast)`,
			esc(title), esc(body))
		cmd = hiddenCmdContext(ctx, "powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	case "darwin":
		esc := func(s string) string {
			return strings.ReplaceAll(strings.ReplaceAll(s, `\`, `\\`), `"`, `\"`)
		}
		cmd = hiddenCmdContext(ctx, "osascript", "-e",
			fmt.Sprintf(`display notification "%s" with title "%s"`, esc(body), esc(title)))
	default:
		path, err := exec.LookPath("notify-send")
		if err != nil {
			return
		}
		cmd = hiddenCmdContext(ctx, path, title, body)
	}
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Run()
}

/* ---- runtime do daemon ---- */

type daemonRuntime struct {
	cfg       *Config
	srv       *server
	httpSrv   *http.Server
	ln        net.Listener
	token     string
	port      int
	startedAt int64

	mu      sync.Mutex
	jobs    []daemonJob
	cancels map[string]context.CancelFunc
	wake    chan struct{}
	done    chan struct{}
	stopped chan struct{}
	stopOne sync.Once
	wg      sync.WaitGroup
}

// daemonJobRunner é trocável em teste (mock). O real roda o agente.
var daemonJobRunner = runDaemonJobReal

func runDaemonJobReal(ctx context.Context, d *daemonRuntime, job daemonJob) (string, error) {
	if job.Kind == "agente24" {
		return runAgente24Job(ctx, d, job)
	}
	if job.Kind == "projeto2" {
		approve := func(req ApprovalRequest) bool {
			return inboxWaitApproval(ctx, d.srv, "daemon", inboxApprovalTimeout, req)
		}
		return p2Execute(d.cfg, job.RefID, approve, func(ev AgentEvent) { d.srv.broadcast(ev) })
	}
	if d.cfg.Mode == "plan" {
		return "", fmt.Errorf("modo Plan ativo: o daemon não executa trabalhos neste modo (troque pra Build e enfileire de novo)")
	}
	emit := func(ev AgentEvent) {
		switch ev.Type {
		case "token", "done", "plan":
			return
		}
		ev.AgentName = "Daemon: " + job.Title
		d.srv.broadcast(ev)
	}
	extra := fmt.Sprintf("Você está executando o trabalho em segundo plano %q, com a janela do FreeCode possivelmente fechada. Faça o pedido por completo e termine com um resumo curto — esse resumo vai pra caixa \"Precisa de você\" do usuário. Aprovações pedidas aqui esperam a decisão dele na caixa.", job.Title)
	if ap := assistantPrompt(d.cfg); ap != "" {
		extra += ap
	}
	if mc := memoryContext(d.cfg, job.Prompt); mc != "" {
		extra += mc
	}
	approve := func(req ApprovalRequest) bool {
		return inboxWaitApproval(ctx, d.srv, "daemon", inboxApprovalTimeout, req)
	}
	result, _, err := runAgent(d.cfg, nil, job.Prompt, agentOptions{
		Skill: d.cfg.ActiveSkill, SystemExtra: extra, AgentName: "Daemon: " + job.Title,
	}, approve, emit)
	return result, err
}

type daemonOptions struct {
	noScheduler bool // testes: não liga o relógio de rotinas global
}

// startDaemonRuntime sobe o daemon neste processo (porta 0 = livre,
// só pra teste; produção usa daemonPort(cfg)).
func startDaemonRuntime(cfg *Config, port int, opts daemonOptions) (*daemonRuntime, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return nil, fmt.Errorf("não consegui abrir a porta %d do daemon (já tem um rodando?): %w", port, err)
	}
	actualPort := ln.Addr().(*net.TCPAddr).Port
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	d := &daemonRuntime{
		cfg: cfg, srv: s, ln: ln, token: randomHex(32), port: actualPort,
		startedAt: time.Now().Unix(), cancels: map[string]context.CancelFunc{},
		wake: make(chan struct{}, 1), done: make(chan struct{}), stopped: make(chan struct{}),
	}
	// Fila persistida: running de uma vida anterior volta pra queued.
	var store daemonJobsStore
	readJSONFile(daemonJobsPath(), &store)
	d.jobs = store.Jobs
	for i := range d.jobs {
		if d.jobs[i].Status == "running" {
			d.jobs[i].Status = "queued"
			d.jobs[i].Started = 0
		}
	}
	d.persistJobsLocked()

	info := daemonInfo{PID: os.Getpid(), Port: actualPort, Token: d.token, StartedAt: d.startedAt}
	if err := writeJSONAtomic(daemonInfoPath(), info); err != nil {
		_ = ln.Close()
		return nil, err
	}
	d.httpSrv = &http.Server{Handler: d.handler()}
	go func() { _ = d.httpSrv.Serve(ln) }()
	go d.dispatchLoop()
	if !opts.noScheduler {
		startTaskScheduler(s)
	}
	daemonLog("daemon iniciado pid=%d porta=%d versão=%s", os.Getpid(), actualPort, Version)
	d.kick()
	return d, nil
}

func (d *daemonRuntime) persistJobsLocked() {
	_ = writeJSONAtomic(daemonJobsPath(), daemonJobsStore{Jobs: d.jobs})
}

func (d *daemonRuntime) kick() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

func (d *daemonRuntime) dispatchLoop() {
	for {
		select {
		case <-d.done:
			return
		case <-d.wake:
		}
		for {
			d.mu.Lock()
			running := 0
			var next *daemonJob
			for i := range d.jobs {
				if d.jobs[i].Status == "running" {
					running++
				}
				if next == nil && d.jobs[i].Status == "queued" {
					next = &d.jobs[i]
				}
			}
			if next == nil || running >= daemonMaxConcurrent(d.cfg) {
				d.mu.Unlock()
				break
			}
			next.Status = "running"
			next.Started = time.Now().Unix()
			job := *next
			ctx, cancel := context.WithCancel(context.Background())
			d.cancels[job.ID] = cancel
			d.persistJobsLocked()
			d.wg.Add(1)
			d.mu.Unlock()
			go d.runJob(ctx, job)
		}
	}
}

func (d *daemonRuntime) runJob(ctx context.Context, job daemonJob) {
	defer d.wg.Done()
	daemonLog("trabalho %q (%s) começou", job.Title, job.ID)
	result, err := daemonJobRunner(ctx, d, job)

	d.mu.Lock()
	delete(d.cancels, job.ID)
	final := ""
	for i := range d.jobs {
		if d.jobs[i].ID != job.ID {
			continue
		}
		if d.jobs[i].Status == "cancelled" {
			final = "cancelled"
			d.jobs[i].Finished = time.Now().Unix()
			break
		}
		d.jobs[i].Finished = time.Now().Unix()
		if err != nil {
			d.jobs[i].Status = "error"
			d.jobs[i].Error = studioTruncate(err.Error(), 2000)
			final = "error"
		} else {
			d.jobs[i].Status = "done"
			d.jobs[i].Result = studioTruncate(result, 8000)
			final = "done"
		}
	}
	d.persistJobsLocked()
	d.mu.Unlock()

	switch final {
	case "done":
		daemonLog("trabalho %q terminou", job.Title)
		inboxAddSimple("result", "Daemon: "+job.Title+" terminou",
			studioTruncate(strings.Join(strings.Fields(result), " "), 1000), "daemon", "Daemon: "+job.Title)
		go notifySystem("FreeCode: trabalho pronto", job.Title)
	case "error":
		daemonLog("trabalho %q falhou: %v", job.Title, err)
		inboxAddSimple("error", "Daemon: "+job.Title+" falhou",
			studioTruncate(err.Error(), 1000), "daemon", "Daemon: "+job.Title)
		go notifySystem("FreeCode: trabalho falhou", job.Title)
	case "cancelled":
		daemonLog("trabalho %q cancelado", job.Title)
	}
	d.kick()
}

func (d *daemonRuntime) enqueue(title, prompt string) daemonJob {
	return d.enqueueKind(title, prompt, "", "")
}

func (d *daemonRuntime) enqueueKind(title, prompt, kind, refID string) daemonJob {
	job := daemonJob{
		ID: "job-" + randomHex(8), Title: title, Prompt: prompt, Kind: kind, RefID: refID,
		Status: "queued", Created: time.Now().Unix(),
	}
	d.mu.Lock()
	d.jobs = append(d.jobs, job)
	d.persistJobsLocked()
	d.mu.Unlock()
	daemonLog("trabalho %q enfileirado (%s)", title, job.ID)
	d.kick()
	return job
}

func (d *daemonRuntime) cancelJob(id string) bool {
	d.mu.Lock()
	found := false
	var cancel context.CancelFunc
	for i := range d.jobs {
		if d.jobs[i].ID == id && (d.jobs[i].Status == "queued" || d.jobs[i].Status == "running") {
			d.jobs[i].Status = "cancelled"
			d.jobs[i].Finished = time.Now().Unix()
			cancel = d.cancels[id]
			found = true
		}
	}
	if found {
		d.persistJobsLocked()
	}
	d.mu.Unlock()
	if cancel != nil {
		cancel() // aprovação esperando destrava negando; agente em si é best-effort
	}
	d.kick()
	return found
}

func (d *daemonRuntime) cancelAllJobs() int {
	d.mu.Lock()
	var ids []string
	for _, j := range d.jobs {
		if j.Status == "queued" || j.Status == "running" {
			ids = append(ids, j.ID)
		}
	}
	d.mu.Unlock()
	for _, id := range ids {
		d.cancelJob(id)
	}
	return len(ids)
}

func (d *daemonRuntime) snapshot() map[string]any {
	d.mu.Lock()
	defer d.mu.Unlock()
	jobs := append([]daemonJob(nil), d.jobs...)
	if jobs == nil {
		jobs = []daemonJob{}
	}
	running := 0
	for _, j := range jobs {
		if j.Status == "running" {
			running++
		}
	}
	return map[string]any{
		"ok": true, "running": true, "pid": os.Getpid(), "port": d.port,
		"startedAt": d.startedAt, "uptime": time.Now().Unix() - d.startedAt,
		"jobs": jobs, "runningJobs": running,
		"maxConcurrent": daemonMaxConcurrent(d.cfg), "version": Version,
	}
}

// stop encerra limpo: para de aceitar, cancela trabalhos, espera um
// pouco e apaga daemon.json.
func (d *daemonRuntime) stop() {
	d.stopOne.Do(func() {
		defer close(d.stopped)
		daemonLog("daemon encerrando")
		d.cancelAllJobs()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = d.httpSrv.Shutdown(ctx)
		cancel()
		close(d.done)
		waited := make(chan struct{})
		go func() { d.wg.Wait(); close(waited) }()
		select {
		case <-waited:
		case <-time.After(3 * time.Second):
			daemonLog("daemon encerrando com trabalho ainda rodando (processo vai sair)")
		}
		// Só apaga daemon.json se ele ainda for nosso.
		var info daemonInfo
		readJSONFile(daemonInfoPath(), &info)
		if info.Token == d.token {
			_ = os.Remove(daemonInfoPath())
		}
		daemonLog("daemon encerrado")
	})
}

func (d *daemonRuntime) handler() http.Handler {
	mux := http.NewServeMux()
	auth := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get("X-FC-Daemon-Token")
			if subtle.ConstantTimeCompare([]byte(got), []byte(d.token)) != 1 {
				studioWriteError(w, 401, "Token do daemon inválido ou ausente.")
				return
			}
			next(w, r)
		}
	}
	mux.HandleFunc("/status", auth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, d.snapshot())
	}))
	mux.HandleFunc("/jobs", auth(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			writeJSON(w, d.snapshot())
			return
		}
		var in struct {
			Title  string `json:"title"`
			Prompt string `json:"prompt"`
			Kind   string `json:"kind"`
			RefID  string `json:"refId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if (in.Kind == "projeto2" || in.Kind == "agente24") && in.RefID != "" {
			title := strings.TrimSpace(in.Title)
			if title == "" {
				title = "Projeto v2"
			}
			job := d.enqueueKind(title, in.Prompt, in.Kind, in.RefID)
			writeJSON(w, map[string]any{"ok": true, "job": job})
			return
		}
		if strings.TrimSpace(in.Prompt) == "" {
			studioWriteError(w, 400, "Trabalho sem pedido (prompt vazio).")
			return
		}
		title := strings.TrimSpace(in.Title)
		if title == "" {
			title = studioTruncate(strings.Join(strings.Fields(in.Prompt), " "), 60)
		}
		job := d.enqueue(title, in.Prompt)
		writeJSON(w, map[string]any{"ok": true, "job": job})
	}))
	mux.HandleFunc("/jobs/cancel", auth(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !d.cancelJob(in.ID) {
			studioWriteError(w, 404, "Trabalho não encontrado ou já terminou.")
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	}))
	mux.HandleFunc("/jobs/cancel-all", auth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "cancelled": d.cancelAllJobs()})
	}))
	mux.HandleFunc("/stop", auth(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true})
		go d.stop()
	}))
	return mux
}

// runDaemon é o subcomando `freecode daemon` (processo em primeiro
// plano dele mesmo; quem destaca é startDaemon/autostart).
func runDaemon() error {
	cfg := loadConfig()
	if st, err := daemonStatus(); err == nil && st.Running {
		fmt.Printf("Daemon do FreeCode já está rodando (pid %d, porta %d).\n", st.PID, st.Port)
		return nil
	}
	d, err := startDaemonRuntime(cfg, daemonPort(cfg), daemonOptions{})
	if err != nil {
		return err
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
		d.stop()
	case <-d.done:
		// POST /stop está encerrando: espera a limpeza terminar
		// (daemon.json apagado) antes de sair do processo.
		<-d.stopped
	}
	return nil
}

/* ---- cliente (app principal falando com o daemon) ---- */

type daemonClientStatus struct {
	Running   bool        `json:"running"`
	PID       int         `json:"pid,omitempty"`
	Port      int         `json:"port,omitempty"`
	StartedAt int64       `json:"startedAt,omitempty"`
	Uptime    int64       `json:"uptime,omitempty"`
	Jobs      []daemonJob `json:"jobs,omitempty"`
}

func readDaemonInfo() (daemonInfo, bool) {
	var info daemonInfo
	readJSONFile(daemonInfoPath(), &info)
	return info, info.Port > 0 && info.Token != ""
}

func daemonRequest(method, path string, body any) (map[string]any, error) {
	info, ok := readDaemonInfo()
	if !ok {
		return nil, fmt.Errorf("daemon não está rodando")
	}
	var reader io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, fmt.Sprintf("http://127.0.0.1:%d%s", info.Port, path), reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-FC-Daemon-Token", info.Token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if resp.StatusCode != 200 {
		msg, _ := out["error"].(string)
		if msg == "" {
			msg = resp.Status
		}
		return out, fmt.Errorf("%s", msg)
	}
	return out, nil
}

func daemonStatus() (daemonClientStatus, error) {
	out, err := daemonRequest(http.MethodGet, "/status", nil)
	if err != nil {
		return daemonClientStatus{Running: false, Jobs: []daemonJob{}}, err
	}
	data, _ := json.Marshal(out)
	var st daemonClientStatus
	_ = json.Unmarshal(data, &st)
	st.Running = true
	if st.Jobs == nil {
		st.Jobs = []daemonJob{}
	}
	return st, nil
}

// startDaemon sobe o daemon destacado (mesmo executável, subcomando
// daemon) e espera ele responder. No Windows o .exe é GUI
// (windowsgui), então não abre janela de console; sem build tags
// novas, SysprocAttr fica genérico pros dois sistemas.
func startDaemon() error {
	if st, err := daemonStatus(); err == nil && st.Running {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.HasSuffix(strings.ToLower(filepath.Base(exe)), ".test") ||
		strings.HasSuffix(strings.ToLower(filepath.Base(exe)), ".test.exe") {
		return fmt.Errorf("daemon não inicia a partir do binário de teste")
	}
	cmd := hiddenCmd(exe, "daemon")
	cmd.Env = os.Environ()
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("não consegui iniciar o daemon: %w", err)
	}
	_ = cmd.Process.Release()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if st, err := daemonStatus(); err == nil && st.Running {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return fmt.Errorf("daemon não respondeu a tempo — veja %s", daemonLogPath())
}

func stopDaemon() error {
	if _, err := daemonRequest(http.MethodPost, "/stop", map[string]any{}); err != nil {
		// Sem resposta: limpa daemon.json velho pra não travar o próximo start.
		_ = os.Remove(daemonInfoPath())
		return nil
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := readDaemonInfo(); !ok {
			return nil
		}
		time.Sleep(150 * time.Millisecond)
	}
	return fmt.Errorf("daemon não encerrou a tempo")
}

// daemonEnqueue garante o daemon de pé e enfileira o trabalho.
func daemonEnqueue(title, prompt string) (daemonJob, error) {
	if st, err := daemonStatus(); err != nil || !st.Running {
		if err := startDaemon(); err != nil {
			return daemonJob{}, err
		}
	}
	out, err := daemonRequest(http.MethodPost, "/jobs", map[string]any{"title": title, "prompt": prompt})
	if err != nil {
		return daemonJob{}, err
	}
	data, _ := json.Marshal(out["job"])
	var job daemonJob
	_ = json.Unmarshal(data, &job)
	return job, nil
}

// daemonEnqueueProjeto2: o daemon executa o Projeto v2 com a janela
// fechada (aprovações esperam na caixa Precisa de você).
func daemonEnqueueProjeto2(runID, name string) (daemonJob, error) {
	if st, err := daemonStatus(); err != nil || !st.Running {
		if err := startDaemon(); err != nil {
			return daemonJob{}, err
		}
	}
	out, err := daemonRequest(http.MethodPost, "/jobs", map[string]any{
		"title": "Projeto v2: " + name, "prompt": "Executar o Projeto v2 " + runID,
		"kind": "projeto2", "refId": runID,
	})
	if err != nil {
		return daemonJob{}, err
	}
	data, _ := json.Marshal(out["job"])
	var job daemonJob
	_ = json.Unmarshal(data, &job)
	return job, nil
}

/* ---- autostart sem admin ---- */

// daemonAutostartPath devolve onde o autostart mora neste sistema.
func daemonAutostartPath() string {
	switch runtime.GOOS {
	case "windows":
		appData := os.Getenv("APPDATA")
		if appData == "" {
			home, _ := os.UserHomeDir()
			appData = filepath.Join(home, "AppData", "Roaming")
		}
		return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "FreeCodeDaemon.bat")
	case "darwin":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "LaunchAgents", "com.freecode.daemon.plist")
	default:
		home, _ := os.UserHomeDir()
		return filepath.Join(home, ".config", "autostart", "freecode-daemon.desktop")
	}
}

func daemonAutostartState() (bool, string) {
	path := daemonAutostartPath()
	_, err := os.Stat(path)
	return err == nil, path
}

// setDaemonAutostart liga/desliga o daemon ao entrar no sistema,
// sem admin: Startup do usuário (Windows), XDG autostart (Linux) ou
// LaunchAgent (macOS). Devolve caminho/mecanismo usado.
func setDaemonAutostart(on bool) (string, error) {
	path := daemonAutostartPath()
	if !on {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return path, err
		}
		return path, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return path, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, err
	}
	var content string
	switch runtime.GOOS {
	case "windows":
		content = "@echo off\r\nstart \"\" /min \"" + exe + "\" daemon\r\n"
	case "darwin":
		content = fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.freecode.daemon</string>
<key>ProgramArguments</key><array><string>%s</string><string>daemon</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`, exe)
	default:
		content = fmt.Sprintf("[Desktop Entry]\nType=Application\nName=FreeCode Daemon\nComment=Trabalhos em segundo plano do FreeCode\nExec=\"%s\" daemon\nX-GNOME-Autostart-enabled=true\nNoDisplay=true\n", exe)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return path, err
	}
	return path, nil
}

/* ---- rotas no app principal ---- */

func daemonStateForUI(cfg *Config) map[string]any {
	st, _ := daemonStatus()
	autostart, autostartPath := daemonAutostartState()
	jobs := st.Jobs
	if jobs == nil {
		jobs = []daemonJob{}
	}
	port := st.Port
	if port == 0 {
		port = daemonPort(cfg)
	}
	return map[string]any{
		"ok": true, "enabled": cfg.BackgroundEnabled,
		"running": st.Running, "pid": st.PID, "port": port,
		"jobs": jobs, "uptime": st.Uptime, "startedAt": st.StartedAt,
		"autostart": autostart, "autostartPath": autostartPath,
		"maxConcurrent": daemonMaxConcurrent(cfg),
		"logTail":       daemonLogTail(30),
	}
}

func registerDaemonRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/daemon/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, daemonStateForUI(s.cfg))
	})

	mux.HandleFunc("/api/daemon/config", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled       *bool `json:"enabled"`
			Autostart     *bool `json:"autostart"`
			Port          *int  `json:"port"`
			MaxConcurrent *int  `json:"maxConcurrent"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Port != nil {
			if *in.Port < 1024 || *in.Port > 65535 {
				studioWriteError(w, 400, "Porta do daemon inválida (1024–65535).")
				return
			}
			s.cfg.DaemonPort = *in.Port
		}
		if in.MaxConcurrent != nil {
			if *in.MaxConcurrent < 1 || *in.MaxConcurrent > 8 {
				studioWriteError(w, 400, "Trabalhos simultâneos: entre 1 e 8.")
				return
			}
			s.cfg.DaemonMaxConcurrent = *in.MaxConcurrent
		}
		if in.Autostart != nil {
			s.cfg.BackgroundAutostart = *in.Autostart
			if _, err := setDaemonAutostart(*in.Autostart); err != nil {
				studioWriteError(w, 500, "Não consegui ajustar o início com o sistema: "+err.Error())
				return
			}
		}
		if in.Enabled != nil {
			s.cfg.BackgroundEnabled = *in.Enabled
		}
		if err := s.cfg.save(); err != nil {
			studioWriteError(w, 500, "Não consegui salvar: "+err.Error())
			return
		}
		// Ligar o segundo plano já sobe o daemon; desligar encerra.
		// (Porta/limite novos valem no próximo start do daemon.)
		if in.Enabled != nil {
			var err error
			if *in.Enabled {
				err = startDaemon()
			} else {
				err = stopDaemon()
			}
			if err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
				return
			}
		}
		writeJSON(w, map[string]any{"ok": true, "state": daemonStateForUI(s.cfg)})
	})

	mux.HandleFunc("/api/daemon/start", func(w http.ResponseWriter, r *http.Request) {
		if err := startDaemon(); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
			return
		}
		s.cfg.BackgroundEnabled = true
		_ = s.cfg.save()
		writeJSON(w, map[string]any{"ok": true, "state": daemonStateForUI(s.cfg)})
	})

	mux.HandleFunc("/api/daemon/stop", func(w http.ResponseWriter, r *http.Request) {
		if err := stopDaemon(); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": daemonStateForUI(s.cfg)})
	})

	mux.HandleFunc("/api/daemon/enqueue", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title  string `json:"title"`
			Prompt string `json:"prompt"`
			Kind   string `json:"kind"`
			RefID  string `json:"refId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Kind == "projeto2" && in.RefID != "" {
			job, err := daemonEnqueueProjeto2(in.RefID, in.Title)
			if err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
				return
			}
			writeJSON(w, map[string]any{"ok": true, "job": job, "state": daemonStateForUI(s.cfg)})
			return
		}
		if strings.TrimSpace(in.Prompt) == "" {
			studioWriteError(w, 400, "Trabalho sem pedido (prompt vazio).")
			return
		}
		job, err := daemonEnqueue(in.Title, in.Prompt)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "job": job, "state": daemonStateForUI(s.cfg)})
	})

	// stop-all: cancela todos os trabalhos (daemon continua de pé).
	mux.HandleFunc("/api/daemon/stop-all", func(w http.ResponseWriter, r *http.Request) {
		out, err := daemonRequest(http.MethodPost, "/jobs/cancel-all", map[string]any{})
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": "Daemon não está rodando.", "state": daemonStateForUI(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "cancelled": out["cancelled"], "state": daemonStateForUI(s.cfg)})
	})

	mux.HandleFunc("/api/daemon/cancel", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if _, err := daemonRequest(http.MethodPost, "/jobs/cancel", map[string]any{"id": in.ID}); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error(), "state": daemonStateForUI(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": daemonStateForUI(s.cfg)})
	})
}
