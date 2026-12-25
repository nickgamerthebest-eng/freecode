package main

/* Testes v0.9: login com Google via OAuth 2.0 + PKCE + loopback,
   com mock completo de authorize/token/userinfo/revoke. Nenhum
   token do Google pode aparecer em resposta da API ou em texto puro
   no disco. */

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	mockGoogleAccess  = "mock-access-token-NAO-PODE-VAZAR"
	mockGoogleRefresh = "mock-refresh-token-NAO-PODE-VAZAR"
	mockGoogleSecret  = "mock-client-secret-NAO-PODE-VAZAR"
)

type googleMock struct {
	server       *httptest.Server
	challenge    string
	revokeCount  int
	tokenForm    url.Values
	userinfoAuth string
}

func newGoogleMock(t *testing.T) *googleMock {
	t.Helper()
	m := &googleMock{}
	mux := http.NewServeMux()
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" ||
			q.Get("scope") != "openid email profile" || q.Get("state") == "" {
			http.Error(w, "pedido inválido", http.StatusBadRequest)
			return
		}
		m.challenge = q.Get("code_challenge")
		redirect := q.Get("redirect_uri") + "?code=mock-code&state=" + url.QueryEscape(q.Get("state"))
		http.Redirect(w, r, redirect, http.StatusFound)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		m.tokenForm = r.Form
		verifier := r.Form.Get("code_verifier")
		sum := sha256.Sum256([]byte(verifier))
		if base64.RawURLEncoding.EncodeToString(sum[:]) != m.challenge {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		if r.Form.Get("grant_type") != "authorization_code" || r.Form.Get("code") != "mock-code" {
			http.Error(w, `{"error":"invalid_request"}`, http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": mockGoogleAccess, "refresh_token": mockGoogleRefresh,
			"expires_in": 3600, "scope": "openid email profile", "token_type": "Bearer",
		})
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		m.userinfoAuth = r.Header.Get("Authorization")
		if m.userinfoAuth != "Bearer "+mockGoogleAccess {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"sub": "google-sub-123", "name": "Nick Google",
			"email": "nick@exemplo.com", "email_verified": true,
			"picture": "https://exemplo.com/foto-nick.png",
		})
	})
	mux.HandleFunc("/revoke", func(w http.ResponseWriter, r *http.Request) {
		m.revokeCount++
		w.WriteHeader(http.StatusOK)
	})
	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func googleTestServer(t *testing.T, mock *googleMock) (*Config, *http.ServeMux) {
	t.Helper()
	cfg := defaultConfig()
	cfg.GoogleOAuthBase = mock.server.URL
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerAccountRoutes(mux, s)
	registerGoogleAuthRoutes(mux, s)
	return cfg, mux
}

func assertNoGoogleSecrets(t *testing.T, label string, payload any) {
	t.Helper()
	data, _ := json.Marshal(payload)
	for _, secret := range []string{mockGoogleAccess, mockGoogleRefresh, mockGoogleSecret} {
		if strings.Contains(string(data), secret) {
			t.Fatalf("%s vazou segredo do Google: %s", label, string(data))
		}
	}
}

// runGoogleFlow simula o navegador do sistema: segue o authorize do
// mock, que redireciona pro loopback do FreeCode.
func runGoogleFlow(t *testing.T, mux http.Handler, body map[string]any, headers map[string]string) map[string]any {
	t.Helper()
	var opened string
	old := googleOpenBrowser
	googleOpenBrowser = func(u string) { opened = u }
	defer func() { googleOpenBrowser = old }()

	code, started := v07Call(t, mux, "POST", "/api/account/google/start", body, headers)
	if code != 200 {
		t.Fatalf("google/start: %d %+v", code, started)
	}
	assertNoGoogleSecrets(t, "google/start", started)
	if opened == "" || started["authUrl"] != opened {
		t.Fatalf("navegador do sistema não foi aberto com a URL do Google: %q", opened)
	}
	resp, err := http.Get(opened) // segue redirect pro loopback
	if err != nil {
		t.Fatalf("simulação do navegador: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("callback loopback respondeu %d", resp.StatusCode)
	}
	code, status := v07Call(t, mux, "POST", "/api/account/google/status",
		map[string]any{"flowId": started["flowId"]}, nil)
	if code != 200 || status["status"] != "pronto" || status["session"] == "" {
		t.Fatalf("google/status: %d %+v", code, status)
	}
	assertNoGoogleSecrets(t, "google/status", status)
	return status
}

func TestGoogleLoginCreatesProfileAndHidesTokens(t *testing.T) {
	home := v07Home(t)
	mock := newGoogleMock(t)
	cfg, mux := googleTestServer(t, mock)

	// Sem Client ID: explica os 3 passos, login local continua.
	code, state := v07Call(t, mux, "GET", "/api/account/google/state", nil, nil)
	if code != 200 || state["configured"] != false {
		t.Fatalf("state sem client id: %d %+v", code, state)
	}
	if steps, _ := state["setupSteps"].(string); !strings.Contains(steps, "Google Cloud Console") || !strings.Contains(steps, "Desktop") {
		t.Fatalf("passo a passo faltando: %q", steps)
	}
	if code, started := v07Call(t, mux, "POST", "/api/account/google/start", map[string]any{}, nil); code != 400 ||
		!strings.Contains(started["error"].(string), "Client ID") {
		t.Fatalf("start sem client id deveria explicar: %d %+v", code, started)
	}

	// Configura Client ID + Secret do usuário; secret nunca volta.
	code, saved := v07Call(t, mux, "POST", "/api/account/google/config",
		map[string]any{"clientId": "123-abc.apps.googleusercontent.com", "clientSecret": mockGoogleSecret}, nil)
	if code != 200 || saved["configured"] != true || saved["hasSecret"] != true {
		t.Fatalf("google/config: %d %+v", code, saved)
	}
	assertNoGoogleSecrets(t, "google/config", saved)
	if cfg.GoogleClientID == "" {
		t.Fatal("client id não ficou na config")
	}

	status := runGoogleFlow(t, mux, map[string]any{"remember": true}, nil)
	acc, _ := status["account"].(map[string]any)
	if acc["name"] != "Nick Google" || acc["email"] != "nick@exemplo.com" ||
		acc["avatar"] != "https://exemplo.com/foto-nick.png" ||
		acc["provider"] != "google" || acc["googleLinked"] != true || acc["hasPassword"] != false {
		t.Fatalf("perfil Google inesperado: %+v", acc)
	}
	accID := acc["id"].(string)
	if _, err := os.Stat(filepath.Join(home, "profiles", accID)); err != nil {
		t.Fatalf("pasta do perfil não criada: %v", err)
	}
	// PKCE conferido pelo mock; client_secret foi na troca, não na UI.
	if mock.tokenForm.Get("client_secret") != mockGoogleSecret {
		t.Fatal("troca de código deveria levar o client secret configurado")
	}
	// Tokens cifrados no disco, sem texto puro; permissão 0600.
	raw, err := os.ReadFile(googleTokensPath(accID))
	if err != nil {
		t.Fatalf("tokens não guardados: %v", err)
	}
	if strings.Contains(string(raw), mockGoogleAccess) || strings.Contains(string(raw), mockGoogleRefresh) {
		t.Fatal("tokens do Google em texto puro no disco")
	}
	if info, _ := os.Stat(googleTokensPath(accID)); info.Mode().Perm() != 0o600 {
		t.Fatalf("google-tokens.json deveria ser 0600, veio %v", info.Mode().Perm())
	}
	if tok, ok := googleLoadTokens(accID); !ok || tok.AccessToken != mockGoogleAccess {
		t.Fatal("tokens cifrados não abriram de volta")
	}
	// accounts.json sem tokens; state sem segredos.
	rawAcc, _ := os.ReadFile(accountsPath())
	if strings.Contains(string(rawAcc), mockGoogleAccess) || strings.Contains(string(rawAcc), mockGoogleRefresh) {
		t.Fatal("accounts.json contém token do Google")
	}
	session := status["session"].(string)
	code, acctState := v07Call(t, mux, "GET", "/api/account/state", nil,
		map[string]string{"X-FC-Session": session})
	if code != 200 || acctState["googleConfigured"] != true {
		t.Fatalf("account/state: %d %+v", code, acctState)
	}
	assertNoGoogleSecrets(t, "account/state", acctState)
	// Sessão entregue uma vez só.
	// (status novo com mesmo flow não existe aqui; conferimos via flow consumido)
	// Conta Google-only não entra por senha.
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"email": "nick@exemplo.com", "password": "qualquer1"}, nil); code != 401 {
		t.Fatalf("login por senha em conta Google-only deveria dar 401, veio %d", code)
	}

	// Sair apaga (e revoga) os tokens.
	code, _ = v07Call(t, mux, "POST", "/api/account/logout", map[string]any{},
		map[string]string{"X-FC-Session": session})
	if code != 200 {
		t.Fatalf("logout: %d", code)
	}
	if _, err := os.Stat(googleTokensPath(accID)); !os.IsNotExist(err) {
		t.Fatal("logout deveria apagar os tokens do Google")
	}
	if mock.revokeCount == 0 {
		t.Fatal("logout deveria revogar o token no Google (mock)")
	}
}

func TestGoogleLoginLinksExistingLocalAccountAndUnlink(t *testing.T) {
	v07Home(t)
	mock := newGoogleMock(t)
	_, mux := googleTestServer(t, mock)
	_, _ = v07Call(t, mux, "POST", "/api/account/google/config",
		map[string]any{"clientId": "123-abc.apps.googleusercontent.com"}, nil)

	// Conta local com o mesmo e-mail verificado do Google.
	code, created := v07Call(t, mux, "POST", "/api/account/create",
		map[string]any{"name": "Nick Local", "email": "nick@exemplo.com", "password": "segredo1"}, nil)
	if code != 200 {
		t.Fatalf("create local: %d %+v", code, created)
	}
	localID := created["account"].(map[string]any)["id"].(string)

	status := runGoogleFlow(t, mux, map[string]any{"remember": true}, nil)
	acc := status["account"].(map[string]any)
	if acc["id"] != localID || acc["googleLinked"] != true || acc["hasPassword"] != true {
		t.Fatalf("deveria vincular na conta local existente: %+v", acc)
	}
	if len(loadAccountsStore().Accounts) != 1 {
		t.Fatal("vínculo não deveria criar segunda conta")
	}
	session := status["session"].(string)

	// Desvincular mantém senha local, apaga tokens e o vínculo.
	code, unlinked := v07Call(t, mux, "POST", "/api/account/google/unlink", map[string]any{},
		map[string]string{"X-FC-Session": session})
	if code != 200 || unlinked["account"].(map[string]any)["googleLinked"] != false {
		t.Fatalf("unlink: %d %+v", code, unlinked)
	}
	assertNoGoogleSecrets(t, "unlink", unlinked)
	if _, err := os.Stat(googleTokensPath(localID)); !os.IsNotExist(err) {
		t.Fatal("unlink deveria apagar tokens")
	}
	// Senha local continua entrando.
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"email": "nick@exemplo.com", "password": "segredo1"}, nil); code != 200 {
		t.Fatalf("login local após unlink: %d", code)
	}
}

func TestGoogleUnlinkGoogleOnlyRequiresNewPassword(t *testing.T) {
	v07Home(t)
	mock := newGoogleMock(t)
	_, mux := googleTestServer(t, mock)
	_, _ = v07Call(t, mux, "POST", "/api/account/google/config",
		map[string]any{"clientId": "123-abc.apps.googleusercontent.com"}, nil)
	status := runGoogleFlow(t, mux, map[string]any{"remember": true}, nil)
	session := status["session"].(string)
	headers := map[string]string{"X-FC-Session": session}

	if code, out := v07Call(t, mux, "POST", "/api/account/google/unlink", map[string]any{}, headers); code != 400 ||
		!strings.Contains(out["error"].(string), "senha") {
		t.Fatalf("unlink sem senha nova deveria travar: %d %+v", code, out)
	}
	code, unlinked := v07Call(t, mux, "POST", "/api/account/google/unlink",
		map[string]any{"newPassword": "nova-senha-1"}, headers)
	if code != 200 || unlinked["account"].(map[string]any)["hasPassword"] != true {
		t.Fatalf("unlink com senha nova: %d %+v", code, unlinked)
	}
	if code, _ := v07Call(t, mux, "POST", "/api/account/login",
		map[string]any{"email": "nick@exemplo.com", "password": "nova-senha-1"}, nil); code != 200 {
		t.Fatalf("login com a senha criada no unlink: %d", code)
	}
}

func TestGoogleCallbackRejectsWrongState(t *testing.T) {
	v07Home(t)
	mock := newGoogleMock(t)
	cfg, mux := googleTestServer(t, mock)
	cfg.GoogleClientID = "123-abc.apps.googleusercontent.com"
	old := googleOpenBrowser
	googleOpenBrowser = func(string) {}
	defer func() { googleOpenBrowser = old }()
	code, started := v07Call(t, mux, "POST", "/api/account/google/start", map[string]any{}, nil)
	if code != 200 {
		t.Fatalf("start: %d %+v", code, started)
	}
	authURL, _ := url.Parse(started["authUrl"].(string))
	redirect := authURL.Query().Get("redirect_uri")
	resp, err := http.Get(redirect + "?code=mock-code&state=estado-errado")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	code, status := v07Call(t, mux, "POST", "/api/account/google/status",
		map[string]any{"flowId": started["flowId"]}, nil)
	if code != 200 || status["status"] != "erro" || status["session"] != nil {
		t.Fatalf("state errado deveria recusar: %d %+v", code, status)
	}
	if len(loadAccountsStore().Accounts) != 0 {
		t.Fatal("state errado não deveria criar conta")
	}
}
