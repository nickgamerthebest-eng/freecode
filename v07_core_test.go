package main

/* Testes v0.7: contas locais, cofre, caixa "Precisa de você" e
   daemon em segundo plano. Tudo com FREECODE_HOME temporário. */

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v07Home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("FREECODE_HOME", dir)
	vaultClearKeyCache()
	return dir
}

func v07Server(cfg *Config) (*server, *http.ServeMux) {
	if cfg == nil {
		cfg = defaultConfig()
	}
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerAccountRoutes(mux, s)
	registerVaultRoutes(mux, s)
	registerInboxRoutes(mux, s)
	registerDaemonRoutes(mux, s)
	return s, mux
}

func v07Call(t *testing.T, mux http.Handler, method, path string, body any, headers map[string]string) (int, map[string]any) {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = strings.NewReader(string(data))
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out == nil {
		out = map[string]any{"_raw": rec.Body.String()}
	}
	return rec.Code, out
}

func TestV07AccountLifecycle(t *testing.T) {
	home := v07Home(t)
	// Dados existentes do convidado (migração copia, não move).
	_ = os.MkdirAll(filepath.Join(home, "memory"), 0o700)
	_ = os.WriteFile(filepath.Join(home, "config.json"), []byte(`{"lang":"pt"}`), 0o600)
	_ = os.WriteFile(filepath.Join(home, "tasks.json"), []byte(`{"tasks":[]}`), 0o600)
	_ = os.WriteFile(filepath.Join(home, "memory", "nota.md"), []byte("lembrete"), 0o600)

	cfg := defaultConfig()
	cfg.GitHubUser = "nickzx26"
	_, mux := v07Server(cfg)

	// Convidado: sem conta, perfil = homeDir.
	if got := profileHomeDir(cfg); got != home {
		t.Fatalf("convidado deveria usar homeDir, veio %s", got)
	}
	code, state := v07Call(t, mux, "GET", "/api/account/state", nil, nil)
	if code != 200 || state["guestAllowed"] != true || state["current"] != nil {
		t.Fatalf("state convidado: %d %+v", code, state)
	}
	if state["githubUser"] != "nickzx26" {
		t.Fatalf("state deveria trazer githubUser: %+v", state)
	}
	if note, _ := state["cloudNote"].(string); !strings.Contains(note, "sem nuvem") {
		t.Fatalf("cloudNote honesta faltando: %q", note)
	}

	// Validações.
	if code, _ := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"name": "Nick", "password": "123"}, nil); code != 400 {
		t.Fatalf("senha curta deveria dar 400, veio %d", code)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"name": "Nick", "email": "invalido", "password": "segredo1"}, nil); code != 400 {
		t.Fatalf("e-mail inválido deveria dar 400, veio %d", code)
	}

	// Criar conta (nome vindo do GitHub conectado, sem OAuth).
	code, created := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"useGithubName": true, "email": "Nick@Exemplo.com", "password": "segredo1", "remember": true}, nil)
	if code != 200 {
		t.Fatalf("create: %d %+v", code, created)
	}
	token, _ := created["session"].(string)
	acc, _ := created["account"].(map[string]any)
	accID, _ := acc["id"].(string)
	if token == "" || accID == "" || acc["name"] != "nickzx26" || acc["migrated"] != true {
		t.Fatalf("create inesperado: %+v", created)
	}

	// Arquivo não contém senha nem token em texto puro; hash != senha.
	raw, _ := os.ReadFile(accountsPath())
	if strings.Contains(string(raw), "segredo1") || strings.Contains(string(raw), token) {
		t.Fatal("accounts.json contém senha ou token em texto puro")
	}
	st := loadAccountsStore()
	if len(st.Accounts) != 1 || st.Accounts[0].Hash == "segredo1" || st.Accounts[0].Iterations < 120000 || len(st.Accounts[0].Salt) != 32 {
		t.Fatalf("hash/salt/iteracões inesperados: %+v", st.Accounts)
	}
	if info, err := os.Stat(accountsPath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("accounts.json deveria ser 0600: %v %v", info, err)
	}

	// Migração copiou e manteve originais.
	profile := profileDir(accID)
	for _, name := range []string{"config.json", "tasks.json", filepath.Join("memory", "nota.md")} {
		if _, err := os.Stat(filepath.Join(profile, name)); err != nil {
			t.Fatalf("migração não copiou %s: %v", name, err)
		}
		if _, err := os.Stat(filepath.Join(home, name)); err != nil {
			t.Fatalf("migração apagou original %s: %v", name, err)
		}
	}
	if got := profileHomeDir(cfg); got != profile {
		t.Fatalf("profileHomeDir com conta ativa: %s != %s", got, profile)
	}

	// E-mail duplicado.
	if code, _ := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"name": "Outro", "email": "nick@exemplo.com", "password": "segredo2"}, nil); code != 409 {
		t.Fatalf("e-mail duplicado deveria dar 409, veio %d", code)
	}

	// Login errado / certo.
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"email": "nick@exemplo.com", "password": "errada1"}, nil); code != 401 {
		t.Fatalf("login errado deveria dar 401, veio %d", code)
	}
	code, logged := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "segredo1"}, nil)
	if code != 200 {
		t.Fatalf("login certo: %d %+v", code, logged)
	}
	token, _ = logged["session"].(string)
	auth := map[string]string{"X-FC-Session": token}

	// Lock/unlock.
	if code, out := v07Call(t, mux, "POST", "/api/account/lock", map[string]any{}, auth); code != 200 || out["locked"] != true {
		t.Fatalf("lock: %d %+v", code, out)
	}
	if _, state := v07Call(t, mux, "GET", "/api/account/state", nil, auth); state["locked"] != true {
		t.Fatalf("state deveria estar locked: %+v", state)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/profile",
		map[string]any{"name": "Novo"}, auth); code != 423 {
		t.Fatalf("perfil com tela bloqueada deveria dar 423, veio %d", code)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/unlock",
		map[string]any{"password": "errada1"}, auth); code != 401 {
		t.Fatalf("unlock errado deveria dar 401, veio %d", code)
	}
	if code, out := v07Call(t, mux, "POST", "/api/account/unlock",
		map[string]any{"password": "segredo1"}, auth); code != 200 || out["locked"] != false {
		t.Fatalf("unlock: %d %+v", code, out)
	}

	// Bloqueio automático por inatividade.
	cfg.AutoLockMinutes = 1
	accountsMu.Lock()
	st = loadAccountsStore()
	for i := range st.Sessions {
		st.Sessions[i].LastActivity = time.Now().Unix() - 3600
	}
	_ = saveAccountsStore(st)
	accountsMu.Unlock()
	if _, state := v07Call(t, mux, "GET", "/api/account/state", nil, auth); state["locked"] != true {
		t.Fatalf("auto-lock não bloqueou: %+v", state)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/unlock",
		map[string]any{"password": "segredo1"}, auth); code != 200 {
		t.Fatalf("unlock pós auto-lock: %d", code)
	}
	cfg.AutoLockMinutes = 0

	// Troca de senha: antiga para de funcionar, nova entra.
	if code, _ := v07Call(t, mux, "POST", "/api/account/password",
		map[string]any{"current": "segredo1", "next": "novaSenha9"}, auth); code != 200 {
		t.Fatalf("troca de senha: %d", code)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "segredo1"}, nil); code != 401 {
		t.Fatalf("senha antiga deveria falhar, veio %d", code)
	}
	code, logged = v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "novaSenha9", "remember": true}, nil)
	if code != 200 {
		t.Fatalf("login com nova senha: %d %+v", code, logged)
	}
	token, _ = logged["session"].(string)
	auth = map[string]string{"X-FC-Session": token}

	// Perfil + avatar inválido/válido.
	if code, _ := v07Call(t, mux, "POST", "/api/account/profile",
		map[string]any{"avatar": "data:text/html;base64,PGI+"}, auth); code != 400 {
		t.Fatalf("avatar inválido deveria dar 400, veio %d", code)
	}
	if code, out := v07Call(t, mux, "POST", "/api/account/profile",
		map[string]any{"name": "Nick Z", "avatar": "data:image/png;base64,iVBORw0KGgo="}, auth); code != 200 {
		t.Fatalf("profile: %d %+v", code, out)
	}

	// Excluir exige senha e apaga conta + perfil.
	if code, _ := v07Call(t, mux, "POST", "/api/account/delete",
		map[string]any{"password": "errada1"}, auth); code != 401 {
		t.Fatalf("delete com senha errada deveria dar 401, veio %d", code)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/delete",
		map[string]any{"password": "novaSenha9"}, auth); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if _, err := os.Stat(profile); !os.IsNotExist(err) {
		t.Fatalf("perfil deveria ter sido apagado: %v", err)
	}
	if got := profileHomeDir(cfg); got != home {
		t.Fatalf("após excluir, convidado volta pra homeDir: %s", got)
	}
}

func TestV07Vault(t *testing.T) {
	home := v07Home(t)
	_, mux := v07Server(nil)
	const secret = "token-super-secreto-123"

	// Convidado: salva, lista sem segredo, arquivo sem texto puro.
	code, saved := v07Call(t, mux, "POST", "/api/vault/save",
		map[string]any{"label": "GitHub", "kind": "token", "username": "nick", "secret": secret, "notes": "principal"}, nil)
	if code != 200 {
		t.Fatalf("vault save: %d %+v", code, saved)
	}
	if strings.Contains(fmt.Sprint(saved), secret) {
		t.Fatal("resposta do save vazou o segredo")
	}
	code, listed := v07Call(t, mux, "GET", "/api/vault", nil, nil)
	if code != 200 || strings.Contains(fmt.Sprint(listed), secret) {
		t.Fatalf("vault list vazou ou falhou: %d %+v", code, listed)
	}
	raw, _ := os.ReadFile(filepath.Join(home, "vault.json"))
	if strings.Contains(string(raw), secret) {
		t.Fatal("vault.json contém segredo em texto puro")
	}
	if info, _ := os.Stat(filepath.Join(home, "vault.json")); info.Mode().Perm() != 0o600 {
		t.Fatalf("vault.json deveria ser 0600: %v", info.Mode())
	}
	if info, _ := os.Stat(filepath.Join(home, "vault.key")); info.Mode().Perm() != 0o600 {
		t.Fatalf("vault.key deveria ser 0600: %v", info.Mode())
	}
	got, err := vaultGet("github") // label sem diferenciar maiúsculas
	if err != nil || got != secret {
		t.Fatalf("vaultGet interno: %q %v", got, err)
	}
	if pub := vaultListPublic(); len(pub) != 1 || pub[0].Label != "GitHub" {
		t.Fatalf("vaultListPublic: %+v", pub)
	}

	// Ferramenta do agente: aprovação manda, valor nunca aparece.
	deny := &toolEnv{approve: func(ApprovalRequest) bool { return false }}
	if out := runVaultTool("vault_use", map[string]any{"label": "GitHub", "purpose": "login"}, deny); !strings.Contains(out, "negou") || strings.Contains(out, secret) {
		t.Fatalf("vault_use negado: %q", out)
	}
	allow := &toolEnv{approve: func(req ApprovalRequest) bool {
		if req.Kind != "vault" {
			t.Errorf("kind da aprovação do cofre: %q", req.Kind)
		}
		return true
	}}
	out := runVaultTool("vault_use", map[string]any{"label": "GitHub", "purpose": "login"}, allow)
	if !strings.Contains(out, "autorizado") || strings.Contains(out, secret) {
		t.Fatalf("vault_use aprovado vazou ou falhou: %q", out)
	}
	if out := runVaultTool("vault_list", nil, allow); strings.Contains(out, secret) || !strings.Contains(out, "GitHub") {
		t.Fatalf("vault_list: %q", out)
	}
	if defs := vaultToolDefs(); len(defs) != 2 {
		t.Fatalf("vaultToolDefs: %d", len(defs))
	}

	// Com conta: item novo é protegido pela senha; sem login não abre,
	// com login abre; troca de senha recifra.
	code, created := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"name": "Nick", "password": "segredo1"}, nil)
	if code != 200 {
		t.Fatalf("create p/ cofre: %d %+v", code, created)
	}
	token, _ := created["session"].(string)
	auth := map[string]string{"X-FC-Session": token}
	if code, _ := v07Call(t, mux, "GET", "/api/vault", nil, nil); code != 401 {
		t.Fatalf("cofre com conta ativa sem sessão deveria dar 401, veio %d", code)
	}
	const secret2 = "senha-do-banco-456"
	if code, _ := v07Call(t, mux, "POST", "/api/vault/save",
		map[string]any{"label": "Banco", "kind": "password", "secret": secret2}, auth); code != 200 {
		t.Fatalf("vault save com conta: %d", code)
	}
	raw, _ = os.ReadFile(filepath.Join(home, "vault.json"))
	if strings.Contains(string(raw), secret2) {
		t.Fatal("vault.json contém segredo da conta em texto puro")
	}
	vaultClearKeyCache() // simula fechar e reabrir o app
	if _, err := vaultGet("Banco"); err == nil {
		t.Fatal("item da conta abriu sem login/senha em memória")
	}
	if got, err := vaultGet("GitHub"); err != nil || got != secret {
		t.Fatalf("item de convidado deveria continuar abrindo: %q %v", got, err)
	}
	accID := loadAccountsStore().Accounts[0].ID
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "segredo1"}, nil); code != 200 {
		t.Fatalf("login p/ cofre: %d", code)
	}
	if got, err := vaultGet("Banco"); err != nil || got != secret2 {
		t.Fatalf("item da conta após login: %q %v", got, err)
	}
	// Troca de senha recifra: limpa cache, login com a nova, abre.
	code, logged := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "segredo1"}, nil)
	token, _ = logged["session"].(string)
	auth = map[string]string{"X-FC-Session": token}
	if code, _ := v07Call(t, mux, "POST", "/api/account/password",
		map[string]any{"current": "segredo1", "next": "outraSenha7"}, auth); code != 200 {
		t.Fatalf("troca de senha p/ cofre: %d", code)
	}
	vaultClearKeyCache()
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"id": accID, "password": "outraSenha7"}, nil); code != 200 {
		t.Fatalf("login nova senha p/ cofre: %d", code)
	}
	if got, err := vaultGet("Banco"); err != nil || got != secret2 {
		t.Fatalf("item da conta após troca de senha: %q %v", got, err)
	}
}

func TestV07Inbox(t *testing.T) {
	v07Home(t)
	s, mux := v07Server(nil)

	inboxAddSimple("result", "Rotina terminou", "resumo", "task", "Rotina: x")
	code, box := v07Call(t, mux, "GET", "/api/inbox?peek=1", nil, nil)
	if code != 200 {
		t.Fatalf("inbox get: %d %+v", code, box)
	}
	summary, _ := box["summarySinceAway"].(map[string]any)
	if summary["total"].(float64) != 1 {
		t.Fatalf("summarySinceAway: %+v", summary)
	}
	// Abrir a caixa marca visto; resumo zera na próxima.
	_, _ = v07Call(t, mux, "GET", "/api/inbox", nil, nil)
	_, box = v07Call(t, mux, "GET", "/api/inbox?peek=1", nil, nil)
	summary, _ = box["summarySinceAway"].(map[string]any)
	if summary["total"].(float64) != 0 {
		t.Fatalf("summary após abrir deveria zerar: %+v", summary)
	}

	// Approver destrava ao resolver pela rota.
	oldPoll := inboxPollInterval
	inboxPollInterval = 20 * time.Millisecond
	defer func() { inboxPollInterval = oldPoll }()
	approve := approverInboxWith(s, "daemon", 5*time.Second)
	resultCh := make(chan bool, 1)
	go func() {
		resultCh <- approve(ApprovalRequest{Kind: "command", Title: "Rodar comando", Detail: "go test ./..."})
	}()
	var pendingID string
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) && pendingID == "" {
		for _, it := range inboxList() {
			if it.Kind == "approval" && it.Status == "pending" {
				pendingID = it.ID
				if it.Source != "daemon" {
					t.Fatalf("source da aprovação: %q", it.Source)
				}
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	if pendingID == "" {
		t.Fatal("aprovação não caiu na caixa")
	}
	// Ler não aprova.
	if code, _ := v07Call(t, mux, "POST", "/api/inbox/read", map[string]any{"id": pendingID}, nil); code != 200 {
		t.Fatalf("inbox read: %d", code)
	}
	select {
	case <-resultCh:
		t.Fatal("ler a aprovação destravou o approver")
	case <-time.After(100 * time.Millisecond):
	}
	if code, out := v07Call(t, mux, "POST", "/api/inbox/resolve",
		map[string]any{"id": pendingID, "approved": true}, nil); code != 200 || out["pendingCount"].(float64) != 0 {
		t.Fatalf("inbox resolve: %d %+v", code, out)
	}
	select {
	case ok := <-resultCh:
		if !ok {
			t.Fatal("approver deveria ter recebido aprovação")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("approver não destravou")
	}

	// Recusa + clear-done mantém pending.
	q := inboxAdd(inboxItem{Kind: "question", Title: "Qual caminho?", Source: "chat"})
	if !inboxResolve(q.ID, false) {
		t.Fatal("inboxResolve recusando falhou")
	}
	still := inboxAdd(inboxItem{Kind: "question", Title: "E agora?", Source: "chat"})
	if removed := inboxClearDone(); removed < 2 {
		t.Fatalf("clear-done removeu %d", removed)
	}
	items := inboxList()
	if len(items) != 1 || items[0].ID != still.ID || items[0].Status != "pending" {
		t.Fatalf("clear-done deveria manter só o pending: %+v", items)
	}
}

func TestV07Daemon(t *testing.T) {
	home := v07Home(t)
	cfg := defaultConfig()
	cfg.DaemonMaxConcurrent = 1
	_, mux := v07Server(cfg)

	// Runner mock trocável: primeiro trabalho espera liberação.
	release := make(chan struct{})
	started := make(chan string, 4)
	oldRunner := daemonJobRunner
	daemonJobRunner = func(ctx context.Context, d *daemonRuntime, job daemonJob) (string, error) {
		started <- job.Title
		if job.Title == "longo" {
			select {
			case <-release:
			case <-ctx.Done():
				return "", ctx.Err()
			}
		}
		return "feito: " + job.Title, nil
	}
	defer func() { daemonJobRunner = oldRunner }()

	d, err := startDaemonRuntime(cfg, 0, daemonOptions{noScheduler: true})
	if err != nil {
		t.Fatalf("startDaemonRuntime: %v", err)
	}
	// "Fecha a janela": servidor principal para, daemon continua.
	mainSrv := httptest.NewServer(mux)
	mainSrv.Close()

	// Token errado = 401.
	req, _ := http.NewRequest("GET", fmt.Sprintf("http://127.0.0.1:%d/status", d.port), nil)
	req.Header.Set("X-FC-Daemon-Token", "errado")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("token errado deveria dar 401, veio %d", resp.StatusCode)
	}
	if info, err := os.Stat(daemonInfoPath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("daemon.json deveria existir 0600: %v %v", info, err)
	}

	// Enfileira pelo cliente: longo ocupa a vaga, rápido espera.
	longJob, err := daemonEnqueue("longo", "trabalho demorado")
	if err != nil {
		t.Fatalf("daemonEnqueue longo: %v", err)
	}
	select {
	case title := <-started:
		if title != "longo" {
			t.Fatalf("primeiro trabalho: %q", title)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("trabalho longo não começou")
	}
	queuedJob, err := daemonEnqueue("rapido", "trabalho rápido")
	if err != nil {
		t.Fatalf("daemonEnqueue rapido: %v", err)
	}
	st, err := daemonStatus()
	if err != nil || !st.Running || len(st.Jobs) != 2 {
		t.Fatalf("daemonStatus: %+v %v", st, err)
	}
	// Cancela o da fila; libera o longo; ele conclui e cai na caixa.
	if _, err := daemonRequest("POST", "/jobs/cancel", map[string]any{"id": queuedJob.ID}); err != nil {
		t.Fatalf("cancelar job da fila: %v", err)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	var final daemonClientStatus
	for time.Now().Before(deadline) {
		final, _ = daemonStatus()
		done := 0
		for _, j := range final.Jobs {
			if j.Status == "done" || j.Status == "cancelled" {
				done++
			}
		}
		if done == 2 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	byID := map[string]daemonJob{}
	for _, j := range final.Jobs {
		byID[j.ID] = j
	}
	if byID[longJob.ID].Status != "done" || !strings.Contains(byID[longJob.ID].Result, "feito: longo") {
		t.Fatalf("job longo final: %+v", byID[longJob.ID])
	}
	if byID[queuedJob.ID].Status != "cancelled" {
		t.Fatalf("job da fila final: %+v", byID[queuedJob.ID])
	}
	foundInbox := false
	for _, it := range inboxList() {
		if it.Kind == "result" && it.Source == "daemon" && strings.Contains(it.Title, "longo") {
			foundInbox = true
		}
	}
	if !foundInbox {
		t.Fatal("resultado do daemon não caiu na caixa")
	}
	// Fila persistida em disco.
	if _, err := os.Stat(filepath.Join(home, "daemon-jobs.json")); err != nil {
		t.Fatalf("daemon-jobs.json: %v", err)
	}
	// Estado pela rota do app principal.
	_, mux2 := v07Server(cfg)
	code, state := v07Call(t, mux2, "GET", "/api/daemon/state", nil, nil)
	if code != 200 || state["running"] != true || state["port"].(float64) != float64(d.port) {
		t.Fatalf("daemon state route: %d %+v", code, state)
	}
	if tail, _ := state["logTail"].([]any); len(tail) == 0 {
		t.Fatal("logTail vazio")
	}

	// Stop limpo pelo cliente apaga daemon.json.
	if err := stopDaemon(); err != nil {
		t.Fatalf("stopDaemon: %v", err)
	}
	if _, err := os.Stat(daemonInfoPath()); !os.IsNotExist(err) {
		t.Fatalf("daemon.json deveria sumir no stop: %v", err)
	}
	if st, err := daemonStatus(); err == nil && st.Running {
		t.Fatal("daemon continua respondendo após stop")
	}

	// Reinício: job running gravado volta pra queued e conclui.
	var store daemonJobsStore
	readJSONFile(daemonJobsPath(), &store)
	store.Jobs = append(store.Jobs, daemonJob{
		ID: "job-interrompido", Title: "interrompido", Prompt: "continua",
		Status: "running", Created: time.Now().Unix(),
	})
	if err := writeJSONAtomic(daemonJobsPath(), store); err != nil {
		t.Fatal(err)
	}
	d2, err := startDaemonRuntime(cfg, 0, daemonOptions{noScheduler: true})
	if err != nil {
		t.Fatalf("reiniciar daemon: %v", err)
	}
	defer d2.stop()
	deadline = time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		st, _ = daemonStatus()
		ok := false
		for _, j := range st.Jobs {
			if j.ID == "job-interrompido" && j.Status == "done" {
				ok = true
			}
		}
		if ok {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	found := false
	for _, j := range st.Jobs {
		if j.ID == "job-interrompido" && j.Status == "done" {
			found = true
		}
	}
	if !found {
		t.Fatalf("job interrompido não retomou: %+v", st.Jobs)
	}
}

func TestV07DaemonAutostart(t *testing.T) {
	v07Home(t)
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("APPDATA", filepath.Join(fakeHome, "AppData", "Roaming"))

	path, err := setDaemonAutostart(true)
	if err != nil {
		t.Fatalf("setDaemonAutostart(true): %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("arquivo de autostart: %v", err)
	}
	if !strings.Contains(string(data), "daemon") {
		t.Fatalf("autostart não chama o daemon: %s", data)
	}
	if on, _ := daemonAutostartState(); !on {
		t.Fatal("daemonAutostartState deveria ser true")
	}
	if _, err := setDaemonAutostart(false); err != nil {
		t.Fatalf("setDaemonAutostart(false): %v", err)
	}
	if on, _ := daemonAutostartState(); on {
		t.Fatal("daemonAutostartState deveria ser false após desligar")
	}
}
