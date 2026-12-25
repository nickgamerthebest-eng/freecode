package main

/* Login com Google (v0.9): OAuth 2.0 + PKCE com redirecionamento
   loopback local, do jeito recomendado pra app desktop.

   Honesto: sem um Client ID registrado não existe botão mágico.
   O Client ID é do próprio usuário, criado grátis no Google Cloud
   Console (passo a passo na tela Conta → Login com Google) e colado
   nas Configurações. Nenhum segredo nosso vai embutido. O Client
   Secret, quando o Google mostra um pro app desktop, é opcional
   aqui, fica só no config.json local (0600) e nunca é devolvido à
   UI, ao modelo ou a log.

   Fluxo: abre o navegador do sistema na tela do Google, a pessoa
   entra, o Google volta pra http://127.0.0.1:<porta>/oauth/google/
   callback (servidor temporário só neste computador), trocamos o
   código por tokens com PKCE, lemos nome/e-mail/foto no userinfo e
   criamos/vinculamos a conta LOCAL (perfil separado em
   profiles/<id>). A conta continua local: identidade do Google,
   dados neste computador; nuvem/sincronização é fase 2.

   Tokens do Google: guardados cifrados (AES-256-GCM com a chave
   local do cofre) em profiles/<id>/google-tokens.json (0600),
   nunca expostos à UI/modelo/log. Sair ou desvincular revoga
   (best-effort) e apaga os tokens. */

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const googleSetupSteps = "Pra ativar: 1) No Google Cloud Console (console.cloud.google.com), crie um projeto grátis e configure a tela de consentimento OAuth (externo; adicione seu e-mail como usuário de teste). 2) Em APIs e serviços → Credenciais → Criar credenciais → ID do cliente OAuth → tipo App para computador (Desktop app). 3) Copie o Client ID (e o Client Secret, se aparecer) e cole aqui nas Configurações. Depois o botão Entrar com Google abre o navegador pra você entrar."

func googleEndpoints(cfg *Config) (authURL, tokenURL, userinfoURL, revokeURL string) {
	if cfg != nil && strings.TrimSpace(cfg.GoogleOAuthBase) != "" {
		base := strings.TrimRight(strings.TrimSpace(cfg.GoogleOAuthBase), "/")
		return base + "/authorize", base + "/token", base + "/userinfo", base + "/revoke"
	}
	return "https://accounts.google.com/o/oauth2/v2/auth",
		"https://oauth2.googleapis.com/token",
		"https://openidconnect.googleapis.com/v1/userinfo",
		"https://oauth2.googleapis.com/revoke"
}

// googleOpenBrowser é variável pra teste não abrir navegador de verdade.
var googleOpenBrowser = openBrowser

var googleHTTPClient = &http.Client{Timeout: 20 * time.Second}

type googleFlow struct {
	ID          string
	State       string
	Verifier    string
	RedirectURI string
	Remember    bool
	LinkAccount string // conta atual pra vincular (opcional)
	Created     int64
	Status      string // aguardando | pronto | erro
	Error       string
	Session     string // token de sessão LOCAL, entregue uma vez à UI
	Account     map[string]any
	server      *http.Server
}

var (
	googleFlowsMu sync.Mutex
	googleFlows   = map[string]*googleFlow{}
)

func googleFlowGet(id string) *googleFlow {
	googleFlowsMu.Lock()
	defer googleFlowsMu.Unlock()
	return googleFlows[id]
}

func googlePublicState(cfg *Config) map[string]any {
	clientID := ""
	hasSecret := false
	if cfg != nil {
		clientID = strings.TrimSpace(cfg.GoogleClientID)
		hasSecret = strings.TrimSpace(cfg.GoogleClientSecret) != ""
	}
	return map[string]any{
		"ok": true, "configured": clientID != "",
		"clientId": clientID, "hasSecret": hasSecret,
		"setupSteps": googleSetupSteps,
		"note":       "Conta continua local neste computador, com identidade do Google. Nuvem e sincronização são fase 2.",
	}
}

/* ---- tokens cifrados ---- */

type googleTokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken,omitempty"`
	ExpiresAt    int64  `json:"expiresAt,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

func googleTokensPath(accountID string) string {
	return filepath.Join(profileDir(accountID), "google-tokens.json")
}

func googleSaveTokens(accountID string, tok googleTokens) error {
	key, err := vaultLocalKey()
	if err != nil {
		return err
	}
	plain, err := json.Marshal(tok)
	if err != nil {
		return err
	}
	enc, err := vaultEncrypt(key, string(plain))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(profileDir(accountID), 0o700); err != nil {
		return err
	}
	return writeJSONAtomic(googleTokensPath(accountID), map[string]any{
		"enc": enc, "updated": time.Now().Unix(),
	})
}

func googleLoadTokens(accountID string) (googleTokens, bool) {
	var stored struct {
		Enc string `json:"enc"`
	}
	readJSONFile(googleTokensPath(accountID), &stored)
	if stored.Enc == "" {
		return googleTokens{}, false
	}
	key, err := vaultLocalKey()
	if err != nil {
		return googleTokens{}, false
	}
	plain, err := vaultDecrypt(key, stored.Enc)
	if err != nil {
		return googleTokens{}, false
	}
	var tok googleTokens
	if json.Unmarshal([]byte(plain), &tok) != nil || tok.AccessToken == "" {
		return googleTokens{}, false
	}
	return tok, true
}

// googleRevokeAndDeleteTokens: revoga no Google (best-effort, sem
// logar token) e apaga o arquivo local. Chamado ao sair/desvincular.
func googleRevokeAndDeleteTokens(cfg *Config, accountID string) {
	if tok, ok := googleLoadTokens(accountID); ok {
		_, _, _, revokeURL := googleEndpoints(cfg)
		token := tok.RefreshToken
		if token == "" {
			token = tok.AccessToken
		}
		if token != "" {
			form := url.Values{"token": {token}}
			req, err := http.NewRequest(http.MethodPost, revokeURL, strings.NewReader(form.Encode()))
			if err == nil {
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				client := &http.Client{Timeout: 5 * time.Second}
				if resp, err := client.Do(req); err == nil {
					_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
					resp.Body.Close()
				}
			}
		}
	}
	_ = os.Remove(googleTokensPath(accountID))
}

/* ---- criar/vincular conta local a partir do userinfo ---- */

type googleUserInfo struct {
	Sub           string `json:"sub"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Picture       string `json:"picture"`
}

func googleUpsertAccount(cfg *Config, info googleUserInfo, tok googleTokens, remember bool, linkAccountID string) (string, map[string]any, error) {
	if strings.TrimSpace(info.Sub) == "" {
		return "", nil, fmt.Errorf("o Google não devolveu a identidade da conta; tente de novo")
	}
	email := strings.ToLower(strings.TrimSpace(info.Email))
	name := strings.TrimSpace(info.Name)
	if name == "" {
		name = email
	}
	if len([]rune(name)) > 60 {
		name = string([]rune(name)[:60])
	}
	picture := strings.TrimSpace(info.Picture)
	if picture != "" && !strings.HasPrefix(picture, "https://") {
		picture = ""
	}

	accountsMu.Lock()
	st := loadAccountsStore()
	var acc *account
	for i := range st.Accounts {
		if st.Accounts[i].GoogleSub == info.Sub {
			acc = &st.Accounts[i]
			break
		}
	}
	if acc == nil && linkAccountID != "" {
		acc = st.findAccount(linkAccountID)
		if acc != nil && acc.GoogleSub != "" && acc.GoogleSub != info.Sub {
			accountsMu.Unlock()
			return "", nil, fmt.Errorf("esta conta local já está vinculada a outra conta do Google; desvincule antes")
		}
	}
	if acc == nil && email != "" && info.EmailVerified {
		// Mesmo e-mail verificado de uma conta local: vincula nela,
		// mantendo senha, perfil e dados separados como já estavam.
		acc = st.findByEmail(email)
	}
	first := len(st.Accounts) == 0
	now := time.Now().Unix()
	if acc == nil {
		// Senha local inutilizável (aleatória e descartada): esta
		// conta entra pelo Google até a pessoa criar uma senha ao
		// desvincular.
		salt, hash := hashPassword(randomHex(32))
		newAcc := account{
			ID: "acc-" + randomHex(8), Name: name, Email: email,
			AvatarURL: picture, Provider: "google", GoogleSub: info.Sub,
			PasswordSet: false, Salt: salt, Hash: hash,
			Iterations: pbkdf2Iterations, Created: now, LastLogin: now,
		}
		if err := os.MkdirAll(profileDir(newAcc.ID), 0o700); err != nil {
			accountsMu.Unlock()
			return "", nil, err
		}
		if first {
			if err := migrateFirstAccount(newAcc.ID); err != nil {
				accountsMu.Unlock()
				return "", nil, err
			}
			newAcc.Migrated = true
		}
		st.Accounts = append(st.Accounts, newAcc)
		acc = &st.Accounts[len(st.Accounts)-1]
	} else {
		acc.GoogleSub = info.Sub
		if acc.Provider == "" {
			acc.Provider = "local"
		}
		if !acc.hasPassword() {
			acc.Provider = "google"
		}
		if name != "" {
			acc.Name = name
		}
		if email != "" {
			acc.Email = email
		}
		if picture != "" {
			acc.AvatarURL = picture
		}
		acc.LastLogin = now
	}
	st.CurrentID = acc.ID
	st.pruneSessions(now)
	token, _ := newSession(&st, acc.ID, remember)
	accCopy := *acc
	err := saveAccountsStore(st)
	accountsMu.Unlock()
	if err != nil {
		return "", nil, err
	}
	if err := googleSaveTokens(accCopy.ID, tok); err != nil {
		return "", nil, fmt.Errorf("entrei, mas não consegui guardar os tokens do Google cifrados: %w", err)
	}
	return token, accountPublic(&accCopy), nil
}

/* ---- fluxo OAuth ---- */

func googleStartFlow(cfg *Config, remember bool, linkAccountID string) (*googleFlow, string, error) {
	clientID := strings.TrimSpace(cfg.GoogleClientID)
	if clientID == "" {
		return nil, "", fmt.Errorf("login com Google ainda não ativado neste FreeCode. %s", googleSetupSteps)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	redirectURI := "http://" + ln.Addr().String() + "/oauth/google/callback"
	verifier := base64.RawURLEncoding.EncodeToString([]byte(randomHex(32)))
	challengeBytes := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(challengeBytes[:])
	flow := &googleFlow{
		ID: "gflow-" + randomHex(8), State: randomHex(24),
		Verifier: verifier, RedirectURI: redirectURI,
		Remember: remember, LinkAccount: linkAccountID,
		Created: time.Now().Unix(), Status: "aguardando",
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/oauth/google/callback", func(w http.ResponseWriter, r *http.Request) {
		googleHandleCallback(cfg, flow, w, r)
	})
	flow.server = &http.Server{Handler: mux}
	googleFlowsMu.Lock()
	// Limpa fluxos velhos/abandonados.
	for id, f := range googleFlows {
		if time.Now().Unix()-f.Created > 15*60 {
			if f.server != nil {
				go f.server.Close()
			}
			delete(googleFlows, id)
		}
	}
	googleFlows[flow.ID] = flow
	googleFlowsMu.Unlock()
	go func() { _ = flow.server.Serve(ln) }()
	go func() {
		time.Sleep(10 * time.Minute)
		googleFlowsMu.Lock()
		if flow.Status == "aguardando" {
			flow.Status = "erro"
			flow.Error = "O login com Google demorou demais e foi cancelado. Tente de novo."
		}
		googleFlowsMu.Unlock()
		_ = flow.server.Close()
	}()

	authBase, _, _, _ := googleEndpoints(cfg)
	q := url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {"openid email profile"},
		"state":                 {flow.State},
		"nonce":                 {randomHex(16)},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"select_account"},
	}
	authURL := authBase + "?" + q.Encode()
	googleOpenBrowser(authURL)
	return flow, authURL, nil
}

func googleFinishFlow(flow *googleFlow, status, errMsg, session string, acc map[string]any) {
	googleFlowsMu.Lock()
	flow.Status = status
	flow.Error = errMsg
	flow.Session = session
	flow.Account = acc
	googleFlowsMu.Unlock()
	if flow.server != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = flow.server.Close()
		}()
	}
}

func googleCallbackPage(w http.ResponseWriter, title, text string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><html lang="pt-BR"><head><meta charset="utf-8"><title>%s — FreeCode</title>
<style>body{font-family:system-ui,sans-serif;background:#0b0f17;color:#e8eef7;display:grid;place-items:center;min-height:100vh;margin:0}
main{max-width:420px;padding:32px;text-align:center}h1{font-size:22px}p{color:#9fb0c3;line-height:1.5}</style></head>
<body><main><h1>%s</h1><p>%s</p></main></body></html>`, title, title, text)
}

func googleHandleCallback(cfg *Config, flow *googleFlow, w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("error") != "" {
		googleFinishFlow(flow, "erro", "Você cancelou o login no Google ou ele foi recusado. O login local continua funcionando.", "", nil)
		googleCallbackPage(w, "Login cancelado", "Você pode fechar esta aba e voltar pro FreeCode.")
		return
	}
	if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(flow.State)) != 1 {
		googleFinishFlow(flow, "erro", "Resposta do Google não confere com o pedido (state). Por segurança, tente de novo.", "", nil)
		googleCallbackPage(w, "Não conferiu", "Por segurança o FreeCode recusou esta resposta. Feche a aba e tente de novo.")
		return
	}
	code := q.Get("code")
	if code == "" {
		googleFinishFlow(flow, "erro", "O Google não devolveu o código de login. Tente de novo.", "", nil)
		googleCallbackPage(w, "Algo faltou", "Feche esta aba e tente entrar de novo pelo FreeCode.")
		return
	}
	_, tokenURL, userinfoURL, _ := googleEndpoints(cfg)
	form := url.Values{
		"code":          {code},
		"client_id":     {strings.TrimSpace(cfg.GoogleClientID)},
		"redirect_uri":  {flow.RedirectURI},
		"grant_type":    {"authorization_code"},
		"code_verifier": {flow.Verifier},
	}
	if secret := strings.TrimSpace(cfg.GoogleClientSecret); secret != "" {
		form.Set("client_secret", secret)
	}
	req, err := http.NewRequest(http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		googleFinishFlow(flow, "erro", "Não consegui preparar a troca do código com o Google.", "", nil)
		googleCallbackPage(w, "Erro", "Feche esta aba e tente de novo pelo FreeCode.")
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := googleHTTPClient.Do(req)
	if err != nil {
		googleFinishFlow(flow, "erro", "Não consegui falar com o Google pra concluir o login. Confira a internet e tente de novo.", "", nil)
		googleCallbackPage(w, "Sem conexão", "Feche esta aba e tente de novo pelo FreeCode.")
		return
	}
	defer resp.Body.Close()
	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
		Error        string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&tokenResp)
	if resp.StatusCode != http.StatusOK || tokenResp.AccessToken == "" {
		// Nunca incluir corpo/token em erro ou log.
		googleFinishFlow(flow, "erro", "O Google recusou concluir o login. Confira o Client ID/Secret nas Configurações e tente de novo.", "", nil)
		googleCallbackPage(w, "Google recusou", "Confira o Client ID nas Configurações do FreeCode e tente de novo.")
		return
	}
	uiReq, err := http.NewRequest(http.MethodGet, userinfoURL, nil)
	if err != nil {
		googleFinishFlow(flow, "erro", "Não consegui ler seu perfil do Google.", "", nil)
		googleCallbackPage(w, "Erro", "Feche esta aba e tente de novo pelo FreeCode.")
		return
	}
	uiReq.Header.Set("Authorization", "Bearer "+tokenResp.AccessToken)
	uiResp, err := googleHTTPClient.Do(uiReq)
	if err != nil {
		googleFinishFlow(flow, "erro", "Não consegui ler seu perfil do Google. Tente de novo.", "", nil)
		googleCallbackPage(w, "Sem conexão", "Feche esta aba e tente de novo pelo FreeCode.")
		return
	}
	defer uiResp.Body.Close()
	var info googleUserInfo
	_ = json.NewDecoder(io.LimitReader(uiResp.Body, 1<<20)).Decode(&info)
	if uiResp.StatusCode != http.StatusOK || info.Sub == "" {
		googleFinishFlow(flow, "erro", "O Google não devolveu nome/e-mail do perfil. Tente de novo.", "", nil)
		googleCallbackPage(w, "Perfil não veio", "Feche esta aba e tente de novo pelo FreeCode.")
		return
	}
	tok := googleTokens{
		AccessToken: tokenResp.AccessToken, RefreshToken: tokenResp.RefreshToken,
		Scope: tokenResp.Scope,
	}
	if tokenResp.ExpiresIn > 0 {
		tok.ExpiresAt = time.Now().Unix() + tokenResp.ExpiresIn
	}
	session, acc, err := googleUpsertAccount(cfg, info, tok, flow.Remember, flow.LinkAccount)
	if err != nil {
		googleFinishFlow(flow, "erro", err.Error(), "", nil)
		googleCallbackPage(w, "Não deu pra vincular", "Volte pro FreeCode pra ver o motivo.")
		return
	}
	googleFinishFlow(flow, "pronto", "", session, acc)
	googleCallbackPage(w, "Você entrou!", "Conta do Google vinculada ao FreeCode neste computador. Pode fechar esta aba e voltar pro app.")
}

/* ---- rotas ---- */

func registerGoogleAuthRoutes(mux *http.ServeMux, s *server) {
	cfg := s.cfg

	mux.HandleFunc("/api/account/google/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, googlePublicState(cfg))
	})

	mux.HandleFunc("/api/account/google/config", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ClientID     string `json:"clientId"`
			ClientSecret string `json:"clientSecret"`
			ClearSecret  bool   `json:"clearSecret"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		clientID := strings.TrimSpace(in.ClientID)
		if strings.ContainsAny(clientID, " \t\n") || len(clientID) > 300 {
			studioWriteError(w, 400, "Client ID inválido — cole só o ID, sem espaços.")
			return
		}
		cfg.GoogleClientID = clientID
		if in.ClearSecret {
			cfg.GoogleClientSecret = ""
		} else if strings.TrimSpace(in.ClientSecret) != "" {
			cfg.GoogleClientSecret = strings.TrimSpace(in.ClientSecret)
		}
		if err := cfg.save(); err != nil {
			studioWriteError(w, 500, "Não consegui salvar: "+err.Error())
			return
		}
		writeJSON(w, googlePublicState(cfg))
	})

	mux.HandleFunc("/api/account/google/start", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Remember    bool   `json:"remember"`
			LinkCurrent bool   `json:"linkCurrent"`
			Session     string `json:"session"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		linkID := ""
		if in.LinkCurrent {
			_, acc, ok := resolveSession(cfg, sessionTokenFrom(r, in.Session))
			if !ok {
				studioWriteError(w, 401, "Sessão expirada. Entre na conta local antes de vincular o Google.")
				return
			}
			linkID = acc.ID
		}
		flow, authURL, err := googleStartFlow(cfg, in.Remember, linkID)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok": true, "flowId": flow.ID, "authUrl": authURL,
			"message": "Abri o navegador do sistema pra você entrar no Google. Depois volte aqui — a conta entra sozinha.",
		})
	})

	mux.HandleFunc("/api/account/google/status", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			FlowID string `json:"flowId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		flow := googleFlowGet(in.FlowID)
		if flow == nil {
			studioWriteError(w, 404, "Pedido de login com Google não encontrado ou expirado. Tente de novo.")
			return
		}
		googleFlowsMu.Lock()
		out := map[string]any{"ok": true, "status": flow.Status}
		if flow.Error != "" {
			out["error"] = flow.Error
		}
		if flow.Status == "pronto" && flow.Session != "" {
			out["session"] = flow.Session
			out["sessionToken"] = flow.Session
			out["account"] = flow.Account
			flow.Session = "" // entregue uma vez só
		}
		googleFlowsMu.Unlock()
		if out["session"] != nil {
			out["state"] = accountState(cfg, out["session"].(string))
		}
		writeJSON(w, out)
	})

	mux.HandleFunc("/api/account/google/unlink", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session     string `json:"session"`
			NewPassword string `json:"newPassword"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		token := sessionTokenFrom(r, in.Session)
		_, acc, ok := resolveSession(cfg, token)
		if !ok {
			studioWriteError(w, 401, "Sessão expirada ou inválida. Faça login de novo.")
			return
		}
		if acc.GoogleSub == "" {
			studioWriteError(w, 400, "Esta conta não está vinculada ao Google.")
			return
		}
		if !acc.hasPassword() && len(in.NewPassword) < 6 {
			studioWriteError(w, 400, "Sua conta só entra pelo Google. Pra desvincular sem ficar trancado fora, crie uma senha local de pelo menos 6 caracteres.")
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
		if !target.hasPassword() {
			salt, hash := hashPassword(in.NewPassword)
			target.Salt, target.Hash, target.Iterations, target.PasswordSet = salt, hash, pbkdf2Iterations, true
		}
		target.GoogleSub = ""
		target.Provider = "local"
		target.AvatarURL = ""
		accCopy := *target
		err := saveAccountsStore(st)
		accountsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui desvincular: "+err.Error())
			return
		}
		googleRevokeAndDeleteTokens(cfg, acc.ID)
		if in.NewPassword != "" {
			vaultRememberAccountKey(acc.ID, in.NewPassword)
		}
		writeJSON(w, map[string]any{
			"ok": true, "account": accountPublic(&accCopy),
			"state": accountState(cfg, token),
		})
	})
}
