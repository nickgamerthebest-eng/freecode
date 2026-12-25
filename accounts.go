package main

/* Contas locais (v0.7).

   Conta é SÓ local, neste computador: sem nuvem, sem sincronização,
   sem recuperação de senha por e-mail. O e-mail é opcional e serve
   só como identificador de login. Senha nunca fica em texto puro:
   PBKDF2-HMAC-SHA256 (implementação própria, sem dependência nova),
   salt aleatório de 16 bytes, comparação em tempo constante.
   Sessão: token aleatório devolvido à UI (localStorage dela); no
   disco fica só o HASH do token, com expiração (12h, ou 30 dias com
   "continuar conectado"). Bloqueio de tela é estado da sessão;
   desbloqueia com a senha. Bloqueio automático por inatividade vem
   de cfg.AutoLockMinutes (0 = desligado) e é conferido no estado e
   no heartbeat.

   Perfis: cada conta tem ~/.freecode/profiles/<id>/. profileHomeDir
   devolve a pasta da conta ativa ou homeDir() pro convidado. A
   separação completa dos stores (config/tasks/studio por perfil) é
   integração do pai; aqui entregamos conta ativa persistida e a
   migração da PRIMEIRA conta: copia (não move, não apaga) os dados
   existentes pra pasta do perfil e registra migrated=true.
   Convidado continua usando homeDir() como sempre. */

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	pbkdf2Iterations   = 120000
	sessionShortTTL    = 12 * time.Hour
	sessionRememberTTL = 30 * 24 * time.Hour
	avatarMaxBytes     = 256 * 1024 // dataURL inteira
	accountCloudNote   = "Conta local neste computador: sem nuvem, sem sincronização e sem recuperação de senha por e-mail. Guarde sua senha — sem ela não dá pra entrar na conta."
)

/* ---- helpers compartilhados das frentes v0.7 ---- */

// writeJSONAtomic grava JSON 0600 via arquivo temporário + rename,
// pra outro processo (daemon x app) nunca ler arquivo pela metade.
func writeJSONAtomic(path string, v any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func readJSONFile(path string, v any) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, v)
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		// crypto/rand falhar é praticamente impossível; sem entropia
		// não geramos token/salt previsível.
		panic("crypto/rand indisponível: " + err.Error())
	}
	return hex.EncodeToString(b)
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// pbkdf2SHA256: PBKDF2-HMAC-SHA256 (RFC 2898) sem dependência nova.
func pbkdf2SHA256(password, salt []byte, iterations, keyLen int) []byte {
	hLen := sha256.Size
	blocks := (keyLen + hLen - 1) / hLen
	var dk []byte
	for block := 1; block <= blocks; block++ {
		mac := hmac.New(sha256.New, password)
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			mac = hmac.New(sha256.New, password)
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func hashPassword(password string) (saltHex, hashHex string) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		panic("crypto/rand indisponível: " + err.Error())
	}
	hash := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
	return hex.EncodeToString(salt), hex.EncodeToString(hash)
}

func verifyPassword(password, saltHex, hashHex string, iterations int) bool {
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(hashHex)
	if err != nil || len(want) == 0 {
		return false
	}
	if iterations < 1 {
		iterations = pbkdf2Iterations
	}
	got := pbkdf2SHA256([]byte(password), salt, iterations, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

/* ---- store ---- */

type account struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email,omitempty"`
	Avatar      string `json:"avatarDataURL,omitempty"`
	AvatarURL   string `json:"avatarURL,omitempty"` // foto do Google (https)
	Provider    string `json:"provider,omitempty"`  // ""/local | google
	GoogleSub   string `json:"googleSub,omitempty"` // id estável do Google, nunca token
	PasswordSet bool   `json:"passwordSet,omitempty"`
	Salt        string `json:"salt"`
	Hash        string `json:"hash"`
	Iterations  int    `json:"iterations"`
	Created     int64  `json:"created"`
	LastLogin   int64  `json:"lastLogin,omitempty"`
	Migrated    bool   `json:"migrated,omitempty"`
}

// hasPassword: contas locais antigas (sem o campo) têm senha; conta
// criada só pelo Google não tem senha local utilizável.
func (a *account) hasPassword() bool {
	return a.PasswordSet || a.Provider == "" || a.Provider == "local"
}

type accountSession struct {
	TokenHash    string `json:"tokenHash"` // só o hash; o token fica com a UI
	AccountID    string `json:"accountId"`
	Created      int64  `json:"created"`
	Expires      int64  `json:"expires"`
	LastActivity int64  `json:"lastActivity"`
	Locked       bool   `json:"locked,omitempty"`
	Remember     bool   `json:"remember,omitempty"`
}

type accountsStore struct {
	Accounts  []account        `json:"accounts,omitempty"`
	Sessions  []accountSession `json:"sessions,omitempty"`
	CurrentID string           `json:"currentId,omitempty"` // conta ativa persistida
}

var accountsMu sync.Mutex

func accountsPath() string { return filepath.Join(homeDir(), "accounts.json") }

func loadAccountsStore() accountsStore {
	var st accountsStore
	readJSONFile(accountsPath(), &st)
	return st
}

func saveAccountsStore(st accountsStore) error {
	return writeJSONAtomic(accountsPath(), st)
}

func (st *accountsStore) findAccount(id string) *account {
	for i := range st.Accounts {
		if st.Accounts[i].ID == id {
			return &st.Accounts[i]
		}
	}
	return nil
}

func (st *accountsStore) findByEmail(email string) *account {
	email = strings.ToLower(strings.TrimSpace(email))
	for i := range st.Accounts {
		if st.Accounts[i].Email != "" && strings.ToLower(st.Accounts[i].Email) == email {
			return &st.Accounts[i]
		}
	}
	return nil
}

// pruneSessions remove sessões expiradas (chamar com accountsMu travado
// ou sobre cópia local do store).
func (st *accountsStore) pruneSessions(now int64) {
	kept := st.Sessions[:0]
	for _, sess := range st.Sessions {
		if sess.Expires > now {
			kept = append(kept, sess)
		}
	}
	st.Sessions = kept
}

// resolveSession valida o token, aplica bloqueio automático por
// inatividade e devolve sessão+conta. Persiste se algo mudou.
func resolveSession(cfg *Config, token string) (*accountSession, *account, bool) {
	if strings.TrimSpace(token) == "" {
		return nil, nil, false
	}
	accountsMu.Lock()
	defer accountsMu.Unlock()
	st := loadAccountsStore()
	now := time.Now().Unix()
	before := len(st.Sessions)
	st.pruneSessions(now)
	changed := len(st.Sessions) != before
	hash := sha256Hex(token)
	var found *accountSession
	for i := range st.Sessions {
		if subtle.ConstantTimeCompare([]byte(st.Sessions[i].TokenHash), []byte(hash)) == 1 {
			found = &st.Sessions[i]
		}
	}
	if found == nil {
		if changed {
			_ = saveAccountsStore(st)
		}
		return nil, nil, false
	}
	accForLock := st.findAccount(found.AccountID)
	if cfg != nil && cfg.AutoLockMinutes > 0 && !found.Locked && accForLock != nil && accForLock.hasPassword() &&
		now-found.LastActivity > int64(cfg.AutoLockMinutes)*60 {
		found.Locked = true
		changed = true
	}
	acc := st.findAccount(found.AccountID)
	if acc == nil {
		return nil, nil, false
	}
	if changed {
		_ = saveAccountsStore(st)
	}
	sessCopy := *found
	accCopy := *acc
	return &sessCopy, &accCopy, true
}

// activeAccount devolve a conta ativa persistida (currentId), se existir.
func activeAccount() (*account, bool) {
	accountsMu.Lock()
	defer accountsMu.Unlock()
	st := loadAccountsStore()
	if st.CurrentID == "" {
		return nil, false
	}
	acc := st.findAccount(st.CurrentID)
	if acc == nil {
		return nil, false
	}
	cp := *acc
	return &cp, true
}

func profileDir(accountID string) string {
	return filepath.Join(homeDir(), "profiles", accountID)
}

// profileHomeDir: pasta da conta ativa, ou homeDir() pro convidado.
// Integração do pai: apontar os stores pra cá quando houver conta.
func profileHomeDir(cfg *Config) string {
	if acc, ok := activeAccount(); ok {
		return profileDir(acc.ID)
	}
	return homeDir()
}

func accountPublic(a *account) map[string]any {
	if a == nil {
		return nil
	}
	avatar := a.Avatar
	if a.AvatarURL != "" {
		avatar = a.AvatarURL
	}
	provider := a.Provider
	if provider == "" {
		provider = "local"
	}
	return map[string]any{
		"id": a.ID, "name": a.Name, "email": a.Email, "avatar": avatar,
		"created": a.Created, "lastLogin": a.LastLogin, "migrated": a.Migrated,
		"provider": provider, "googleLinked": a.GoogleSub != "",
		"hasPassword": a.hasPassword(),
	}
}

func validateEmail(email string) error {
	if email == "" {
		return nil
	}
	if strings.ContainsAny(email, " \t\n") || strings.Count(email, "@") != 1 {
		return fmt.Errorf("e-mail inválido — confira o endereço ou deixe o campo vazio (ele é opcional)")
	}
	parts := strings.Split(email, "@")
	if parts[0] == "" || !strings.Contains(parts[1], ".") || strings.HasPrefix(parts[1], ".") || strings.HasSuffix(parts[1], ".") {
		return fmt.Errorf("e-mail inválido — confira o endereço ou deixe o campo vazio (ele é opcional)")
	}
	return nil
}

func validateAvatar(dataURL string) error {
	if dataURL == "" {
		return nil
	}
	if len(dataURL) > avatarMaxBytes {
		return fmt.Errorf("foto muito grande — use uma imagem menor (máx. ~190KB)")
	}
	for _, prefix := range []string{"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/webp;base64,", "data:image/gif;base64,"} {
		if strings.HasPrefix(dataURL, prefix) {
			raw := strings.TrimPrefix(dataURL, prefix)
			if _, err := base64.StdEncoding.DecodeString(raw); err != nil {
				return fmt.Errorf("foto inválida — envie uma imagem PNG, JPEG, WebP ou GIF")
			}
			return nil
		}
	}
	return fmt.Errorf("foto inválida — envie uma imagem PNG, JPEG, WebP ou GIF")
}

// migrateFirstAccount copia (não move) os dados existentes pra pasta
// do perfil da primeira conta. Originais ficam intactos.
func migrateFirstAccount(accountID string) error {
	dst := profileDir(accountID)
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"config.json", "tasks.json", "studio.json"} {
		src := filepath.Join(homeDir(), name)
		if data, err := os.ReadFile(src); err == nil {
			if err := os.WriteFile(filepath.Join(dst, name), data, 0o600); err != nil {
				return err
			}
		}
	}
	return copyDirIfExists(filepath.Join(homeDir(), "memory"), filepath.Join(dst, "memory"))
}

func copyDirIfExists(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil || !info.IsDir() {
		return nil
	}
	return filepath.Walk(src, func(path string, fi os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if fi.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}

func newSession(st *accountsStore, accountID string, remember bool) (token string, sess accountSession) {
	token = randomHex(32)
	now := time.Now()
	ttl := sessionShortTTL
	if remember {
		ttl = sessionRememberTTL
	}
	sess = accountSession{
		TokenHash: sha256Hex(token), AccountID: accountID,
		Created: now.Unix(), Expires: now.Add(ttl).Unix(),
		LastActivity: now.Unix(), Remember: remember,
	}
	st.Sessions = append(st.Sessions, sess)
	return token, sess
}

func accountState(cfg *Config, token string) map[string]any {
	accountsMu.Lock()
	st := loadAccountsStore()
	accountsMu.Unlock()
	list := []map[string]any{}
	for i := range st.Accounts {
		list = append(list, accountPublic(&st.Accounts[i]))
	}
	var current any
	locked := false
	if sess, acc, ok := resolveSession(cfg, token); ok {
		current = accountPublic(acc)
		locked = sess.Locked
	}
	state := map[string]any{
		"ok": true, "accounts": list, "current": current, "locked": locked,
		"guestAllowed": true, "cloudNote": accountCloudNote,
		"autoLockMinutes": 0, "hasAccounts": len(st.Accounts) > 0,
		"profileDir": profileHomeDir(cfg),
	}
	if cfg != nil {
		state["googleConfigured"] = strings.TrimSpace(cfg.GoogleClientID) != ""
		state["autoLockMinutes"] = cfg.AutoLockMinutes
		if cfg.GitHubUser != "" {
			// Só o nome de usuário do GitHub já conectado — sem OAuth,
			// sem login com GitHub, nada sai deste computador.
			state["githubUser"] = cfg.GitHubUser
			state["githubNote"] = "Nome do GitHub já conectado neste FreeCode, só pra preencher seu nome. Não é login com GitHub."
		}
	}
	return state
}

func sessionTokenFrom(r *http.Request, bodySession string) string {
	if h := r.Header.Get("X-FC-Session"); h != "" {
		return h
	}
	if bodySession != "" {
		return bodySession
	}
	return r.URL.Query().Get("session")
}

func registerAccountRoutes(mux *http.ServeMux, s *server) {
	cfg := s.cfg

	mux.HandleFunc("/api/account/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, accountState(cfg, sessionTokenFrom(r, "")))
	})

	mux.HandleFunc("/api/account/create", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name          string `json:"name"`
			Email         string `json:"email"`
			Password      string `json:"password"`
			Avatar        string `json:"avatar"`
			Remember      bool   `json:"remember"`
			UseGithubName bool   `json:"useGithubName"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		name := strings.TrimSpace(in.Name)
		if name == "" && in.UseGithubName && cfg.GitHubUser != "" {
			name = cfg.GitHubUser // só o nome, sem OAuth
		}
		email := strings.ToLower(strings.TrimSpace(in.Email))
		if name == "" {
			studioWriteError(w, 400, "Diga seu nome pra criar a conta.")
			return
		}
		if len([]rune(name)) > 60 {
			studioWriteError(w, 400, "Nome muito longo (máx. 60 caracteres).")
			return
		}
		if len(in.Password) < 6 {
			studioWriteError(w, 400, "A senha precisa de pelo menos 6 caracteres.")
			return
		}
		if err := validateEmail(email); err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		if err := validateAvatar(in.Avatar); err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		accountsMu.Lock()
		st := loadAccountsStore()
		if email != "" && st.findByEmail(email) != nil {
			accountsMu.Unlock()
			studioWriteError(w, 409, "Já existe uma conta com esse e-mail neste computador. Faça login ou use outro e-mail.")
			return
		}
		first := len(st.Accounts) == 0
		salt, hash := hashPassword(in.Password)
		now := time.Now().Unix()
		acc := account{
			ID: "acc-" + randomHex(8), Name: name, Email: email, Avatar: in.Avatar,
			Provider: "local", PasswordSet: true,
			Salt: salt, Hash: hash, Iterations: pbkdf2Iterations,
			Created: now, LastLogin: now,
		}
		if err := os.MkdirAll(profileDir(acc.ID), 0o700); err != nil {
			accountsMu.Unlock()
			studioWriteError(w, 500, "Não consegui criar a pasta do perfil: "+err.Error())
			return
		}
		if first {
			if err := migrateFirstAccount(acc.ID); err != nil {
				accountsMu.Unlock()
				studioWriteError(w, 500, "Não consegui copiar seus dados atuais pro perfil: "+err.Error())
				return
			}
			acc.Migrated = true
		}
		st.Accounts = append(st.Accounts, acc)
		st.CurrentID = acc.ID
		token, sess := newSession(&st, acc.ID, in.Remember)
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar a conta: "+err.Error())
			return
		}
		vaultRememberAccountKey(acc.ID, in.Password)
		writeJSON(w, map[string]any{
			"ok": true, "session": token, "sessionToken": token,
			"expires": sess.Expires, "account": accountPublic(&acc),
			"state": accountState(cfg, token),
		})
	})

	mux.HandleFunc("/api/account/login", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string `json:"id"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Remember bool   `json:"remember"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		accountsMu.Lock()
		st := loadAccountsStore()
		var acc *account
		if in.ID != "" {
			acc = st.findAccount(in.ID)
		}
		if acc == nil && in.Email != "" {
			acc = st.findByEmail(in.Email)
		}
		if acc == nil && in.ID != "" && strings.Contains(in.ID, "@") {
			acc = st.findByEmail(in.ID)
		}
		if acc == nil {
			accountsMu.Unlock()
			studioWriteError(w, 404, "Conta não encontrada neste computador.")
			return
		}
		if !acc.hasPassword() {
			accountsMu.Unlock()
			studioWriteError(w, 401, "Esta conta entra pelo Google. Use o botão Entrar com Google.")
			return
		}
		if !verifyPassword(in.Password, acc.Salt, acc.Hash, acc.Iterations) {
			accountsMu.Unlock()
			studioWriteError(w, 401, "Senha incorreta. Confira e tente de novo.")
			return
		}
		acc.LastLogin = time.Now().Unix()
		st.CurrentID = acc.ID
		st.pruneSessions(time.Now().Unix())
		token, sess := newSession(&st, acc.ID, in.Remember)
		accCopy := *acc
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar a sessão: "+err.Error())
			return
		}
		vaultRememberAccountKey(accCopy.ID, in.Password)
		writeJSON(w, map[string]any{
			"ok": true, "session": token, "sessionToken": token,
			"expires": sess.Expires, "account": accountPublic(&accCopy),
			"state": accountState(cfg, token),
		})
	})

	// requireSession resolve o token do corpo/header; lockedOK permite
	// rotas de desbloqueio/logout com a tela bloqueada.
	requireSession := func(w http.ResponseWriter, r *http.Request, bodySession string, lockedOK bool) (*accountSession, *account, string, bool) {
		token := sessionTokenFrom(r, bodySession)
		sess, acc, ok := resolveSession(cfg, token)
		if !ok {
			studioWriteError(w, 401, "Sessão expirada ou inválida. Faça login de novo.")
			return nil, nil, "", false
		}
		if sess.Locked && !lockedOK {
			studioWriteError(w, 423, "Tela bloqueada. Desbloqueie com sua senha pra continuar.")
			return nil, nil, "", false
		}
		return sess, acc, token, true
	}

	mux.HandleFunc("/api/account/logout", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		token := sessionTokenFrom(r, in.Session)
		accountsMu.Lock()
		st := loadAccountsStore()
		hash := sha256Hex(token)
		kept := st.Sessions[:0]
		var removedAccount string
		for _, sess := range st.Sessions {
			if sess.TokenHash == hash {
				removedAccount = sess.AccountID
				continue
			}
			kept = append(kept, sess)
		}
		st.Sessions = kept
		if removedAccount != "" && st.CurrentID == removedAccount {
			st.CurrentID = ""
		}
		_ = saveAccountsStore(st)
		accountsMu.Unlock()
		if removedAccount != "" {
			vaultForgetAccountKey(removedAccount)
			googleRevokeAndDeleteTokens(cfg, removedAccount)
		}
		writeJSON(w, map[string]any{"ok": true, "state": accountState(cfg, "")})
	})

	mux.HandleFunc("/api/account/lock", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		_, _, token, ok := requireSession(w, r, in.Session, true)
		if !ok {
			return
		}
		setSessionLocked(token, true)
		writeJSON(w, map[string]any{"ok": true, "locked": true, "state": accountState(cfg, token)})
	})

	mux.HandleFunc("/api/account/unlock", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session  string `json:"session"`
			Password string `json:"password"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		_, acc, token, ok := requireSession(w, r, in.Session, true)
		if !ok {
			return
		}
		if !acc.hasPassword() {
			studioWriteError(w, 401, "Conta do Google sem senha local: saia e entre de novo pelo Google.")
			return
		}
		if !verifyPassword(in.Password, acc.Salt, acc.Hash, acc.Iterations) {
			studioWriteError(w, 401, "Senha incorreta. A tela continua bloqueada.")
			return
		}
		setSessionLocked(token, false)
		vaultRememberAccountKey(acc.ID, in.Password)
		writeJSON(w, map[string]any{"ok": true, "locked": false, "state": accountState(cfg, token)})
	})

	// Heartbeat de atividade: UI chama enquanto a pessoa usa o app;
	// sem heartbeat pelo tempo configurado, a próxima checagem bloqueia.
	heartbeat := func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		sess, _, token, ok := requireSession(w, r, in.Session, true)
		if !ok {
			return
		}
		if !sess.Locked {
			touchSessionActivity(token)
		}
		writeJSON(w, map[string]any{"ok": true, "locked": sess.Locked, "state": accountState(cfg, token)})
	}
	mux.HandleFunc("/api/account/heartbeat", heartbeat)
	mux.HandleFunc("/api/account/activity", heartbeat)

	mux.HandleFunc("/api/account/autolock", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
			Minutes int    `json:"minutes"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		_, _, token, ok := requireSession(w, r, in.Session, false)
		if !ok {
			return
		}
		if in.Minutes < 0 || in.Minutes > 24*60 {
			studioWriteError(w, 400, "Tempo de bloqueio automático inválido (0 desliga; máx. 1440 minutos).")
			return
		}
		cfg.AutoLockMinutes = in.Minutes
		if err := cfg.save(); err != nil {
			studioWriteError(w, 500, "Não consegui salvar: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": accountState(cfg, token)})
	})

	mux.HandleFunc("/api/account/password", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
			Current string `json:"current"`
			Next    string `json:"next"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		_, acc, token, ok := requireSession(w, r, in.Session, false)
		if !ok {
			return
		}
		if !acc.hasPassword() {
			studioWriteError(w, 400, "Conta do Google sem senha local. Pra criar uma senha, desvincular o Google pede uma senha nova.")
			return
		}
		if !verifyPassword(in.Current, acc.Salt, acc.Hash, acc.Iterations) {
			studioWriteError(w, 401, "Senha atual incorreta.")
			return
		}
		if len(in.Next) < 6 {
			studioWriteError(w, 400, "A nova senha precisa de pelo menos 6 caracteres.")
			return
		}
		// Recriptografa o cofre da conta pra nova senha antes de trocar.
		if err := vaultRekeyAccount(acc.ID, in.Current, in.Next); err != nil {
			studioWriteError(w, 500, "Não consegui atualizar o cofre pra nova senha, nada foi trocado: "+err.Error())
			return
		}
		salt, hash := hashPassword(in.Next)
		accountsMu.Lock()
		st := loadAccountsStore()
		target := st.findAccount(acc.ID)
		if target == nil {
			accountsMu.Unlock()
			studioWriteError(w, 404, "Conta não encontrada.")
			return
		}
		target.Salt, target.Hash, target.Iterations, target.PasswordSet = salt, hash, pbkdf2Iterations, true
		// Outras sessões da conta caem; a atual continua.
		kept := st.Sessions[:0]
		curHash := sha256Hex(token)
		for _, sess := range st.Sessions {
			if sess.AccountID == acc.ID && sess.TokenHash != curHash {
				continue
			}
			kept = append(kept, sess)
		}
		st.Sessions = kept
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar a nova senha: "+err.Error())
			return
		}
		vaultRememberAccountKey(acc.ID, in.Next)
		writeJSON(w, map[string]any{"ok": true, "state": accountState(cfg, token)})
	})

	mux.HandleFunc("/api/account/profile", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string  `json:"session"`
			Name    *string `json:"name"`
			Email   *string `json:"email"`
			Avatar  *string `json:"avatar"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		_, acc, token, ok := requireSession(w, r, in.Session, false)
		if !ok {
			return
		}
		accountsMu.Lock()
		st := loadAccountsStore()
		target := st.findAccount(acc.ID)
		if target == nil {
			accountsMu.Unlock()
			studioWriteError(w, 404, "Conta não encontrada.")
			return
		}
		if in.Name != nil {
			name := strings.TrimSpace(*in.Name)
			if name == "" || len([]rune(name)) > 60 {
				accountsMu.Unlock()
				studioWriteError(w, 400, "Nome inválido (1 a 60 caracteres).")
				return
			}
			target.Name = name
		}
		if in.Email != nil {
			email := strings.ToLower(strings.TrimSpace(*in.Email))
			if err := validateEmail(email); err != nil {
				accountsMu.Unlock()
				studioWriteError(w, 400, err.Error())
				return
			}
			if email != "" {
				if other := st.findByEmail(email); other != nil && other.ID != acc.ID {
					accountsMu.Unlock()
					studioWriteError(w, 409, "Já existe outra conta com esse e-mail neste computador.")
					return
				}
			}
			target.Email = email
		}
		if in.Avatar != nil {
			avatar := strings.TrimSpace(*in.Avatar)
			if strings.HasPrefix(avatar, "https://") {
				target.AvatarURL = avatar
			} else {
				if err := validateAvatar(avatar); err != nil {
					accountsMu.Unlock()
					studioWriteError(w, 400, err.Error())
					return
				}
				target.Avatar = avatar
				if avatar == "" {
					target.AvatarURL = ""
				}
			}
		}
		accCopy := *target
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar o perfil: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "account": accountPublic(&accCopy), "state": accountState(cfg, token)})
	})

	mux.HandleFunc("/api/account/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session  string `json:"session"`
			Password string `json:"password"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		_, acc, _, ok := requireSession(w, r, in.Session, false)
		if !ok {
			return
		}
		if !acc.hasPassword() {
			studioWriteError(w, 400, "Conta do Google sem senha local: desvincular o Google (criando uma senha) antes de apagar a conta.")
			return
		}
		if !verifyPassword(in.Password, acc.Salt, acc.Hash, acc.Iterations) {
			studioWriteError(w, 401, "Senha incorreta. A conta não foi apagada.")
			return
		}
		// Segurança: só apaga pasta dentro de profiles/ com id da conta.
		dir := profileDir(acc.ID)
		if !strings.HasPrefix(dir, filepath.Join(homeDir(), "profiles")+string(filepath.Separator)) {
			studioWriteError(w, 500, "Pasta do perfil inválida; nada foi apagado.")
			return
		}
		accountsMu.Lock()
		st := loadAccountsStore()
		keptAcc := st.Accounts[:0]
		for _, a := range st.Accounts {
			if a.ID != acc.ID {
				keptAcc = append(keptAcc, a)
			}
		}
		st.Accounts = keptAcc
		keptSess := st.Sessions[:0]
		for _, sess := range st.Sessions {
			if sess.AccountID != acc.ID {
				keptSess = append(keptSess, sess)
			}
		}
		st.Sessions = keptSess
		if st.CurrentID == acc.ID {
			st.CurrentID = ""
		}
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui apagar a conta: "+err.Error())
			return
		}
		_ = os.RemoveAll(dir)
		vaultForgetAccount(acc.ID) // itens do cofre da conta somem junto
		writeJSON(w, map[string]any{"ok": true, "state": accountState(cfg, "")})
	})
}

func setSessionLocked(token string, locked bool) {
	accountsMu.Lock()
	defer accountsMu.Unlock()
	st := loadAccountsStore()
	hash := sha256Hex(token)
	for i := range st.Sessions {
		if st.Sessions[i].TokenHash == hash {
			st.Sessions[i].Locked = locked
			st.Sessions[i].LastActivity = time.Now().Unix()
		}
	}
	_ = saveAccountsStore(st)
}

func touchSessionActivity(token string) {
	accountsMu.Lock()
	defer accountsMu.Unlock()
	st := loadAccountsStore()
	hash := sha256Hex(token)
	for i := range st.Sessions {
		if st.Sessions[i].TokenHash == hash && !st.Sessions[i].Locked {
			st.Sessions[i].LastActivity = time.Now().Unix()
		}
	}
	_ = saveAccountsStore(st)
}
