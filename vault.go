package main

/* Cofre de senhas/tokens (v0.7).

   Itens em ~/.freecode/vault.json (0600), segredo criptografado com
   AES-256-GCM e nonce aleatório por item. Chave:
   - com conta ativa e senha conhecida neste processo (login/criação/
     desbloqueio): chave derivada da senha da conta via PBKDF2 com
     salt próprio do cofre, guardada SÓ em memória. Fechou o app ou
     fez logout, a chave some; sem a senha os itens da conta não abrem.
   - convidado (sem conta): chave local aleatória em vault.key (0600).
     Honesto: quem tem acesso aos arquivos do usuário lê o cofre do
     convidado — a proteção real é a conta com senha.
   Cada item registra qual chave o protege (keyId), então itens de
   convidado e de conta coexistem sem um quebrar o outro.

   NENHUMA rota devolve segredo. A ferramenta do agente (vault_use)
   pede aprovação e devolve só confirmação de uso — o valor nunca vai
   ao modelo. Usar o segredo de verdade num login (preencher campo)
   é integração do pai, via vaultGetFull no backend. */

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type vaultItem struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Kind      string `json:"kind"` // username|password|token|note
	Username  string `json:"username,omitempty"`
	SecretEnc string `json:"secretEnc"` // base64(nonce||AES-256-GCM)
	Notes     string `json:"notes,omitempty"`
	KeyID     string `json:"keyId"` // "local" ou "account:<id>"
	Created   int64  `json:"created"`
	Updated   int64  `json:"updated"`
}

type vaultStore struct {
	Version      int               `json:"version"`
	AccountSalts map[string]string `json:"accountSalts,omitempty"` // accountID -> salt hex do KDF
	Items        []vaultItem       `json:"items,omitempty"`
}

// vaultItemPublic: metadados seguros pra UI — sem segredo, sem cifrado.
type vaultItemPublic struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Kind     string `json:"kind"`
	Username string `json:"username,omitempty"`
	Notes    string `json:"notes,omitempty"`
	Created  int64  `json:"created"`
	Updated  int64  `json:"updated"`
}

// vaultSecret: só backend (nunca serializar pra UI/modelo).
type vaultSecret struct {
	Label, Kind, Username, Secret, Notes string
}

var (
	vaultMu       sync.Mutex
	vaultKeyCache = map[string][]byte{} // accountID -> chave derivada (memória)
)

func vaultPath() string    { return filepath.Join(homeDir(), "vault.json") }
func vaultKeyPath() string { return filepath.Join(homeDir(), "vault.key") }

func loadVaultStore() vaultStore {
	var st vaultStore
	readJSONFile(vaultPath(), &st)
	if st.AccountSalts == nil {
		st.AccountSalts = map[string]string{}
	}
	st.Version = 1
	return st
}

func saveVaultStore(st vaultStore) error {
	return writeJSONAtomic(vaultPath(), st)
}

// vaultLocalKey: chave do convidado, criada na primeira vez (0600).
func vaultLocalKey() ([]byte, error) {
	if data, err := os.ReadFile(vaultKeyPath()); err == nil {
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(data)))
		if err == nil && len(key) == 32 {
			return key, nil
		}
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(homeDir(), 0o700); err != nil {
		return nil, err
	}
	enc := base64.StdEncoding.EncodeToString(key)
	if err := os.WriteFile(vaultKeyPath(), []byte(enc+"\n"), 0o600); err != nil {
		return nil, err
	}
	return key, nil
}

// vaultRememberAccountKey deriva e guarda (só em memória) a chave do
// cofre da conta a partir da senha recém-conferida.
func vaultRememberAccountKey(accountID, password string) {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	st := loadVaultStore()
	saltHex, ok := st.AccountSalts[accountID]
	if !ok {
		salt := make([]byte, 16)
		if _, err := rand.Read(salt); err != nil {
			return
		}
		saltHex = hex.EncodeToString(salt)
		st.AccountSalts[accountID] = saltHex
		_ = saveVaultStore(st)
	}
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return
	}
	vaultKeyCache[accountID] = pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
}

func vaultForgetAccountKey(accountID string) {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	delete(vaultKeyCache, accountID)
}

// vaultForgetAccount apaga itens e salt da conta (conta excluída).
func vaultForgetAccount(accountID string) {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	delete(vaultKeyCache, accountID)
	st := loadVaultStore()
	kept := st.Items[:0]
	for _, it := range st.Items {
		if it.KeyID != "account:"+accountID {
			kept = append(kept, it)
		}
	}
	st.Items = kept
	delete(st.AccountSalts, accountID)
	_ = saveVaultStore(st)
}

// vaultClearKeyCache simula reinício do processo (testes).
func vaultClearKeyCache() {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	vaultKeyCache = map[string][]byte{}
}

// vaultRekeyAccount recifra os itens da conta pra nova senha.
func vaultRekeyAccount(accountID, oldPassword, newPassword string) error {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	st := loadVaultStore()
	keyID := "account:" + accountID
	hasItems := false
	for _, it := range st.Items {
		if it.KeyID == keyID {
			hasItems = true
		}
	}
	saltHex, hasSalt := st.AccountSalts[accountID]
	if !hasItems && !hasSalt {
		return nil // nada cifrado com a senha antiga
	}
	if !hasSalt {
		return fmt.Errorf("salt do cofre não encontrado")
	}
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return err
	}
	oldKey := pbkdf2SHA256([]byte(oldPassword), salt, pbkdf2Iterations, 32)
	// Salt novo pra nova senha.
	newSalt := make([]byte, 16)
	if _, err := rand.Read(newSalt); err != nil {
		return err
	}
	newKey := pbkdf2SHA256([]byte(newPassword), newSalt, pbkdf2Iterations, 32)
	for i := range st.Items {
		if st.Items[i].KeyID != keyID {
			continue
		}
		plain, err := vaultDecrypt(oldKey, st.Items[i].SecretEnc)
		if err != nil {
			return fmt.Errorf("não consegui abrir o item %q com a senha atual", st.Items[i].Label)
		}
		enc, err := vaultEncrypt(newKey, plain)
		if err != nil {
			return err
		}
		st.Items[i].SecretEnc = enc
		st.Items[i].Updated = time.Now().Unix()
	}
	st.AccountSalts[accountID] = hex.EncodeToString(newSalt)
	if err := saveVaultStore(st); err != nil {
		return err
	}
	vaultKeyCache[accountID] = newKey
	return nil
}

func vaultEncrypt(key []byte, plain string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

func vaultDecrypt(key []byte, enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("item do cofre corrompido")
	}
	plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// vaultCurrentKeyID/key: conta ativa com chave em memória usa a chave
// da conta; senão, chave local do convidado. Chamar com vaultMu travado.
func vaultCurrentKeyLocked() (keyID string, key []byte, err error) {
	if acc, ok := activeAccount(); ok {
		if k, cached := vaultKeyCache[acc.ID]; cached {
			return "account:" + acc.ID, k, nil
		}
	}
	k, err := vaultLocalKey()
	return "local", k, err
}

func vaultKeyForLocked(keyID string) ([]byte, error) {
	if keyID == "local" || keyID == "" {
		return vaultLocalKey()
	}
	if strings.HasPrefix(keyID, "account:") {
		if k, ok := vaultKeyCache[strings.TrimPrefix(keyID, "account:")]; ok {
			return k, nil
		}
		return nil, fmt.Errorf("este item é protegido pela senha da conta — faça login (ou desbloqueie a tela) pra usar")
	}
	return nil, fmt.Errorf("chave do cofre desconhecida")
}

func vaultValidKind(kind string) bool {
	switch kind {
	case "username", "password", "token", "note":
		return true
	}
	return false
}

// vaultSet cria ou atualiza (pelo label, sem diferenciar maiúsculas).
func vaultSet(label, kind, username, secret, notes string) (vaultItemPublic, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return vaultItemPublic{}, fmt.Errorf("dê um nome pro item do cofre (ex.: GitHub, e-mail do trabalho)")
	}
	if kind == "" {
		kind = "password"
	}
	if !vaultValidKind(kind) {
		return vaultItemPublic{}, fmt.Errorf("tipo inválido — use username, password, token ou note")
	}
	if secret == "" {
		return vaultItemPublic{}, fmt.Errorf("o segredo está vazio")
	}
	vaultMu.Lock()
	defer vaultMu.Unlock()
	keyID, key, err := vaultCurrentKeyLocked()
	if err != nil {
		return vaultItemPublic{}, err
	}
	enc, err := vaultEncrypt(key, secret)
	if err != nil {
		return vaultItemPublic{}, err
	}
	st := loadVaultStore()
	now := time.Now().Unix()
	for i := range st.Items {
		if strings.EqualFold(st.Items[i].Label, label) {
			st.Items[i].Kind = kind
			st.Items[i].Username = username
			st.Items[i].SecretEnc = enc
			st.Items[i].Notes = notes
			st.Items[i].KeyID = keyID
			st.Items[i].Updated = now
			if err := saveVaultStore(st); err != nil {
				return vaultItemPublic{}, err
			}
			return vaultPublic(st.Items[i]), nil
		}
	}
	it := vaultItem{
		ID: "vault-" + randomHex(8), Label: label, Kind: kind, Username: username,
		SecretEnc: enc, Notes: notes, KeyID: keyID, Created: now, Updated: now,
	}
	st.Items = append(st.Items, it)
	if err := saveVaultStore(st); err != nil {
		return vaultItemPublic{}, err
	}
	return vaultPublic(it), nil
}

func vaultPublic(it vaultItem) vaultItemPublic {
	return vaultItemPublic{
		ID: it.ID, Label: it.Label, Kind: it.Kind, Username: it.Username,
		Notes: it.Notes, Created: it.Created, Updated: it.Updated,
	}
}

// vaultListPublic: só metadados, nunca segredo nem texto cifrado.
func vaultListPublic() []vaultItemPublic {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	st := loadVaultStore()
	out := []vaultItemPublic{}
	for _, it := range st.Items {
		out = append(out, vaultPublic(it))
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label) })
	return out
}

// vaultGetFull: SÓ backend. Nunca devolver pra UI nem pro modelo.
func vaultGetFull(label string) (vaultSecret, error) {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	st := loadVaultStore()
	for _, it := range st.Items {
		if strings.EqualFold(it.Label, strings.TrimSpace(label)) {
			key, err := vaultKeyForLocked(it.KeyID)
			if err != nil {
				return vaultSecret{}, err
			}
			plain, err := vaultDecrypt(key, it.SecretEnc)
			if err != nil {
				return vaultSecret{}, fmt.Errorf("não consegui abrir o item %q do cofre (senha da conta mudou?)", it.Label)
			}
			return vaultSecret{Label: it.Label, Kind: it.Kind, Username: it.Username, Secret: plain, Notes: it.Notes}, nil
		}
	}
	return vaultSecret{}, fmt.Errorf("item %q não está no cofre", label)
}

// vaultGet devolve só o segredo (backend).
func vaultGet(label string) (string, error) {
	full, err := vaultGetFull(label)
	return full.Secret, err
}

func vaultDelete(id string) bool {
	vaultMu.Lock()
	defer vaultMu.Unlock()
	st := loadVaultStore()
	kept := st.Items[:0]
	found := false
	for _, it := range st.Items {
		if it.ID == id {
			found = true
			continue
		}
		kept = append(kept, it)
	}
	st.Items = kept
	if found {
		_ = saveVaultStore(st)
	}
	return found
}

/* ---- rotas ---- */

// vaultAccessOK: com conta ativa, exige sessão válida e desbloqueada;
// convidado (sem conta ativa) usa o cofre local direto.
func vaultAccessOK(cfg *Config, token string) (int, string, bool) {
	if _, hasActive := activeAccount(); !hasActive {
		return 0, "", true
	}
	sess, _, ok := resolveSession(cfg, token)
	if !ok {
		return 401, "Faça login na sua conta pra abrir o cofre.", false
	}
	if sess.Locked {
		return 423, "Tela bloqueada. Desbloqueie com sua senha pra abrir o cofre.", false
	}
	return 0, "", true
}

func registerVaultRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/vault", func(w http.ResponseWriter, r *http.Request) {
		if status, msg, ok := vaultAccessOK(s.cfg, sessionTokenFrom(r, "")); !ok {
			studioWriteError(w, status, msg)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "items": vaultListPublic()})
	})

	mux.HandleFunc("/api/vault/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session  string `json:"session"`
			Label    string `json:"label"`
			Kind     string `json:"kind"`
			Username string `json:"username"`
			Secret   string `json:"secret"`
			Notes    string `json:"notes"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if status, msg, ok := vaultAccessOK(s.cfg, sessionTokenFrom(r, in.Session)); !ok {
			studioWriteError(w, status, msg)
			return
		}
		item, err := vaultSet(in.Label, in.Kind, in.Username, in.Secret, in.Notes)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		// Resposta sem segredo, sempre.
		writeJSON(w, map[string]any{"ok": true, "item": item, "items": vaultListPublic()})
	})

	mux.HandleFunc("/api/vault/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Session string `json:"session"`
			ID      string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if status, msg, ok := vaultAccessOK(s.cfg, sessionTokenFrom(r, in.Session)); !ok {
			studioWriteError(w, status, msg)
			return
		}
		if !vaultDelete(in.ID) {
			studioWriteError(w, 404, "Item do cofre não encontrado.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "items": vaultListPublic()})
	})
}

/* ---- ferramenta do agente ---- */

func vaultToolDefs() []ToolDef {
	return []ToolDef{
		toolDef("vault_list", "Lista os nomes dos itens do cofre do usuário (sem nenhum segredo)", map[string]any{}, nil),
		toolDef("vault_use", "Pede aprovação do usuário pra usar um item do cofre (ex.: fazer login num site). O valor do segredo NUNCA é mostrado pra você; você recebe só a confirmação de uso.", map[string]any{
			"label":   map[string]any{"type": "string", "description": "Nome do item no cofre, como aparece em vault_list"},
			"purpose": map[string]any{"type": "string", "description": "Pra que você quer usar (ex.: login no GitHub)"},
		}, []string{"label", "purpose"}),
	}
}

// runVaultTool: o valor nunca vai ao modelo. vault_use aprovado devolve
// só confirmação; preencher o login de verdade é integração do pai
// (backend chama vaultGetFull e usa sem expor).
func runVaultTool(name string, args map[string]any, env *toolEnv) string {
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return v
		}
		return ""
	}
	switch name {
	case "vault_list":
		items := vaultListPublic()
		if len(items) == 0 {
			return "O cofre está vazio. O usuário pode guardar senhas/tokens em Configurações → Cofre."
		}
		var lines []string
		for _, it := range items {
			lines = append(lines, fmt.Sprintf("- %s (%s)", it.Label, it.Kind))
		}
		return "Itens do cofre (só nomes, sem segredos):\n" + strings.Join(lines, "\n")
	case "vault_use":
		label, purpose := get("label"), get("purpose")
		if label == "" {
			return "Erro: informe o label do item do cofre."
		}
		// Confere que existe e abre ANTES de pedir aprovação, sem
		// revelar valor nenhum (nem usuário) nesta resposta.
		if _, err := vaultGetFull(label); err != nil {
			return "Não consegui usar o cofre: " + err.Error()
		}
		if env == nil || env.approve == nil {
			return "Uso do cofre negado: sem canal de aprovação do usuário."
		}
		detail := fmt.Sprintf("Usar o item %q do cofre", label)
		if purpose != "" {
			detail += " para: " + purpose
		}
		detail += ". O valor não será mostrado ao agente."
		// Kind "vault": o pai NÃO deve deixar "Sempre permitir" aprovar
		// cofre automaticamente (wrapApprover precisa excluir "vault").
		if !env.approve(ApprovalRequest{Kind: "vault", Title: "Usar item do cofre", Detail: detail}) {
			return "Usuário negou o uso do item do cofre. Respeite e não insista."
		}
		return fmt.Sprintf("Uso do item %q autorizado pelo usuário para: %s. O valor do segredo não foi mostrado a você (nunca é). A aplicação automática no login ainda é integração pendente — se precisar do login feito, peça pro usuário concluir essa etapa.", label, purpose)
	default:
		return "Ferramenta de cofre desconhecida: " + name
	}
}
