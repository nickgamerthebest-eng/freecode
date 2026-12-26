package main

/* v1.0 — 7. Backup/exportar tudo: um arquivo único (.freecode-backup,
   zip por dentro) com o que a pessoa escolher. Segredos FORA por
   padrão; incluir segredo exige opção explícita + senha, e aí o
   arquivo inteiro vai cifrado (AES-256-GCM, chave via PBKDF2).
   Importar mostra prévia, pede confirmação e guarda checkpoint do
   estado atual antes de sobrescrever qualquer coisa. */

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type backupInclude struct {
	Account       bool `json:"account"`
	Projects      bool `json:"projects"`
	Memory        bool `json:"memory"`
	Config        bool `json:"config"`
	Skills        bool `json:"skills"`
	Conversations bool `json:"conversations"`
}

type backupManifest struct {
	App       string        `json:"app"`
	Version   string        `json:"version"`
	Created   int64         `json:"created"`
	Encrypted bool          `json:"encrypted"`
	Secrets   bool          `json:"secrets"`
	Include   backupInclude `json:"include"`
	Items     []string      `json:"items"`
	FileCount int           `json:"fileCount"`
	TotalSize int64         `json:"totalSize"`
}

func backupDir() string { return filepath.Join(homeDir(), "backups") }

func backupState() map[string]any {
	last := ""
	if entries, err := os.ReadDir(backupDir()); err == nil {
		var newest int64
		for _, e := range entries {
			if info, err := e.Info(); err == nil && info.ModTime().Unix() > newest {
				newest = info.ModTime().Unix()
				last = e.Name()
			}
		}
	}
	return map[string]any{"lastExport": last, "dir": backupDir()}
}

// sanitizeJSONSecrets: remove campos de segredo conhecidos de um JSON.
func sanitizeJSONSecrets(data []byte) []byte {
	var v any
	if json.Unmarshal(data, &v) != nil {
		return data
	}
	secretKeys := map[string]bool{
		"apiKey": true, "githubToken": true, "googleClientSecret": true,
		"publishVercelToken": true, "publishNetlifyToken": true,
		"hash": true, "salt": true, "secretEnc": true, "token": true,
		"accessToken": true, "refreshToken": true, "password": true,
	}
	var walk func(x any) any
	walk = func(x any) any {
		switch t := x.(type) {
		case map[string]any:
			out := map[string]any{}
			for k, val := range t {
				if secretKeys[k] {
					continue
				}
				out[k] = walk(val)
			}
			return out
		case []any:
			out := make([]any, len(t))
			for i, val := range t {
				out[i] = walk(val)
			}
			return out
		default:
			return x
		}
	}
	out, err := json.MarshalIndent(walk(v), "", "  ")
	if err != nil {
		return data
	}
	return out
}

type backupEntry struct {
	name string
	data []byte
}

// collectBackupEntries monta o conteúdo do backup conforme as escolhas.
func collectBackupEntries(s *server, inc backupInclude, secrets bool, conversations json.RawMessage) ([]backupEntry, []string) {
	entries := []backupEntry{}
	items := []string{}
	add := func(name string, data []byte) {
		entries = append(entries, backupEntry{name, data})
	}
	addFile := func(zipName, path string, sanitize bool) bool {
		data, err := os.ReadFile(path)
		if err != nil {
			return false
		}
		if sanitize && !secrets && strings.HasSuffix(strings.ToLower(path), ".json") {
			data = sanitizeJSONSecrets(data)
		}
		add(zipName, data)
		return true
	}
	addTree := func(zipPrefix, dir string, sanitizeJSON bool) int {
		count := 0
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				if d != nil && d.IsDir() && publishSkipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			info, ierr := d.Info()
			if ierr != nil || info.Size() > 25<<20 {
				return nil
			}
			rel, rerr := filepath.Rel(dir, path)
			if rerr != nil {
				return nil
			}
			if !secrets && publishSecretLike(d.Name()) {
				return nil
			}
			if addFile(zipPrefix+"/"+filepath.ToSlash(rel), path, sanitizeJSON) {
				count++
			}
			return nil
		})
		return count
	}

	if inc.Account {
		n := 0
		if addFile("conta/accounts.json", accountsPath(), true) {
			n++
		}
		n += addTree("conta/profiles", filepath.Join(homeDir(), "profiles"), true)
		if n > 0 {
			items = append(items, fmt.Sprintf("Conta/perfil (%d arquivo(s))", n))
		}
	}
	if inc.Config {
		n := 0
		if addFile("config/config.json", configPath(), true) {
			n++
		}
		for _, f := range []string{"studio.json", "teams.json", "flows.json", "tasks.json", "projects.json"} {
			if addFile("config/"+f, studioStorePath(f), true) {
				n++
			}
		}
		if secrets {
			// Cofre só entra com segredos + senha (arquivo cifrado).
			if addFile("segredos/vault.json", vaultPath(), false) {
				n++
			}
			if addFile("segredos/vault.key", vaultKeyPath(), false) {
				n++
			}
		}
		if n > 0 {
			items = append(items, fmt.Sprintf("Configurações (%d arquivo(s))", n))
		}
	}
	if inc.Memory {
		n := addTree("memoria", filepath.Join(homeDir(), "memory"), true)
		if n > 0 {
			items = append(items, fmt.Sprintf("Memória dos projetos (%d arquivo(s))", n))
		}
	}
	if inc.Skills {
		n := addTree("skills", skillsDir(), false)
		if n > 0 {
			items = append(items, fmt.Sprintf("Skills suas (%d arquivo(s))", n))
		}
	}
	if inc.Projects {
		seen := map[string]bool{}
		total := 0
		addProject := func(path string) {
			abs, err := filepath.Abs(path)
			if err != nil || seen[abs] {
				return
			}
			if info, err := os.Stat(abs); err != nil || !info.IsDir() {
				return
			}
			seen[abs] = true
			total += addTree("projetos/"+sanitizeRepoName("", filepath.Base(abs)), abs, false)
		}
		addProject(s.cfg.projectDir())
		projectsMu.Lock()
		for _, p := range loadProjectsLocked() {
			addProject(p.Path)
		}
		projectsMu.Unlock()
		if total > 0 {
			items = append(items, fmt.Sprintf("Arquivos dos projetos (%d arquivo(s))", total))
		}
	}
	if inc.Conversations {
		if len(conversations) > 0 {
			add("conversas/conversas.json", conversations)
			items = append(items, "Conversas (exportadas pela tela)")
		} else {
			// Histórico do servidor como reserva honesta.
			s.historyMu.Lock()
			hist := append([]Message(nil), s.history...)
			s.historyMu.Unlock()
			data, _ := json.MarshalIndent(hist, "", "  ")
			add("conversas/conversas.json", data)
			items = append(items, "Conversa atual do servidor")
		}
	}
	sort.Strings(items)
	return entries, items
}

func buildBackupZip(s *server, inc backupInclude, secrets bool, conversations json.RawMessage) ([]byte, backupManifest, error) {
	entries, items := collectBackupEntries(s, inc, secrets, conversations)
	manifest := backupManifest{
		App: "FreeCode", Version: Version, Created: time.Now().Unix(),
		Secrets: secrets, Include: inc, Items: items,
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			return nil, manifest, err
		}
		if _, err := w.Write(e.data); err != nil {
			return nil, manifest, err
		}
		manifest.FileCount++
		manifest.TotalSize += int64(len(e.data))
	}
	mdata, _ := json.MarshalIndent(manifest, "", "  ")
	w, err := zw.Create("manifest.json")
	if err != nil {
		return nil, manifest, err
	}
	if _, err := w.Write(mdata); err != nil {
		return nil, manifest, err
	}
	if err := zw.Close(); err != nil {
		return nil, manifest, err
	}
	return buf.Bytes(), manifest, nil
}

// Formato cifrado: "FCBK1" + salt(16) + nonce(12) + AES-256-GCM(zip).
var backupMagic = []byte("FCBK1")

func encryptBackup(plain []byte, password string) ([]byte, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append([]byte{}, backupMagic...)
	out = append(out, salt...)
	out = append(out, gcm.Seal(nonce, nonce, plain, nil)...)
	return out, nil
}

func decryptBackup(data []byte, password string) ([]byte, error) {
	if !bytes.HasPrefix(data, backupMagic) {
		return data, nil // não cifrado
	}
	rest := data[len(backupMagic):]
	if len(rest) < 16+12 {
		return nil, fmt.Errorf("backup cifrado corrompido")
	}
	salt, sealed := rest[:16], rest[16:]
	key := pbkdf2SHA256([]byte(password), salt, pbkdf2Iterations, 32)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():], nil)
	if err != nil {
		return nil, fmt.Errorf("senha do backup errada (ou arquivo corrompido)")
	}
	return plain, nil
}

func readBackupManifest(zipData []byte) (backupManifest, *zip.Reader, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return backupManifest{}, nil, fmt.Errorf("arquivo de backup inválido (não é um backup do FreeCode)")
	}
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			rc, err := f.Open()
			if err != nil {
				return backupManifest{}, nil, err
			}
			data, _ := io.ReadAll(io.LimitReader(rc, 1<<20))
			rc.Close()
			var m backupManifest
			if json.Unmarshal(data, &m) != nil || m.App != "FreeCode" {
				return backupManifest{}, nil, fmt.Errorf("manifest do backup inválido")
			}
			return m, zr, nil
		}
	}
	return backupManifest{}, nil, fmt.Errorf("backup sem manifest.json — não parece um backup do FreeCode")
}

// importBackup restaura com checkpoint prévio do estado atual.
func importBackup(s *server, zipData []byte) (string, error) {
	manifest, zr, err := readBackupManifest(zipData)
	if err != nil {
		return "", err
	}
	// Checkpoint: backup automático do estado atual antes de sobrescrever.
	_ = os.MkdirAll(backupDir(), 0o700)
	checkpointName := "checkpoint-antes-de-importar-" + time.Now().Format("20060102-150405") + ".freecode-backup"
	if cur, _, cerr := buildBackupZip(s, backupInclude{Account: true, Projects: true, Memory: true, Config: true, Skills: true, Conversations: true}, false, nil); cerr == nil {
		_ = os.WriteFile(filepath.Join(backupDir(), checkpointName), cur, 0o600)
	}
	restored := 0
	for _, f := range zr.File {
		if f.Name == "manifest.json" || strings.HasSuffix(f.Name, "/") {
			continue
		}
		dest, ok := backupDestPath(s, f.Name)
		if !ok {
			continue // caminho fora do esperado: ignora, nunca escreve fora
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, 64<<20))
		rc.Close()
		if err != nil {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			continue
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(f.Name, "segredos/") || strings.HasSuffix(f.Name, "config.json") || strings.HasSuffix(f.Name, "accounts.json") {
			mode = 0o600
		}
		if os.WriteFile(dest, data, mode) == nil {
			restored++
		}
	}
	_ = manifest
	return checkpointName + fmt.Sprintf(" (%d arquivo(s) restaurado(s))", restored), nil
}

// backupDestPath mapeia o caminho do zip pro destino seguro local.
func backupDestPath(s *server, name string) (string, bool) {
	name = filepath.ToSlash(name)
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return "", false
	}
	parts := strings.SplitN(name, "/", 2)
	if len(parts) < 2 {
		return "", false
	}
	rest := parts[1]
	switch parts[0] {
	case "conta":
		if rest == "accounts.json" {
			return accountsPath(), true
		}
		if strings.HasPrefix(rest, "profiles/") {
			return filepath.Join(homeDir(), filepath.FromSlash(rest)), true
		}
	case "config":
		if rest == "config.json" {
			return configPath(), true
		}
		return filepath.Join(homeDir(), filepath.Base(rest)), true
	case "segredos":
		if rest == "vault.json" {
			return vaultPath(), true
		}
		if rest == "vault.key" {
			return vaultKeyPath(), true
		}
	case "memoria":
		return filepath.Join(homeDir(), "memory", filepath.FromSlash(rest)), true
	case "skills":
		return filepath.Join(skillsDir(), filepath.FromSlash(rest)), true
	case "projetos":
		// projetos/<nome>/<arquivo> -> pasta do projeto atual se o nome
		// bater; senão ~/FreeCode-projetos/<nome> (nunca sobrescreve
		// pasta arbitrária do disco).
		sub := strings.SplitN(rest, "/", 2)
		if len(sub) < 2 {
			return "", false
		}
		if sub[0] == sanitizeRepoName("", filepath.Base(s.cfg.projectDir())) {
			return filepath.Join(s.cfg.projectDir(), filepath.FromSlash(sub[1])), true
		}
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "FreeCode-projetos", sub[0], filepath.FromSlash(sub[1])), true
	case "conversas":
		return filepath.Join(homeDir(), "conversas-importadas.json"), true
	}
	return "", false
}

func registerBackupRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v10/backup/export", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Include        backupInclude   `json:"include"`
			IncludeSecrets bool            `json:"includeSecrets"`
			Password       string          `json:"password"`
			Conversations  json.RawMessage `json:"conversations,omitempty"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.IncludeSecrets && len(in.Password) < 6 {
			studioWriteError(w, 400, "Pra incluir segredos, defina uma senha de proteção com pelo menos 6 caracteres. Sem senha, segredos ficam fora.")
			return
		}
		zipData, manifest, err := buildBackupZip(s, in.Include, in.IncludeSecrets, in.Conversations)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		data := zipData
		encrypted := false
		if in.IncludeSecrets {
			data, err = encryptBackup(zipData, in.Password)
			if err != nil {
				studioWriteError(w, 500, err.Error())
				return
			}
			encrypted = true
		}
		_ = os.MkdirAll(backupDir(), 0o700)
		name := "freecode-backup-" + time.Now().Format("20060102-150405") + ".freecode-backup"
		if err := os.WriteFile(filepath.Join(backupDir(), name), data, 0o600); err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		manifest.Encrypted = encrypted
		writeJSON(w, map[string]any{
			"ok": true, "filename": name, "size": len(data), "encrypted": encrypted,
			"download": "/api/v10/backup/download?name=" + name, "manifest": manifest,
		})
	})

	mux.HandleFunc("/api/v10/backup/download", func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Query().Get("name"))
		if !strings.HasSuffix(name, ".freecode-backup") {
			studioWriteError(w, 400, "Nome de backup inválido.")
			return
		}
		data, err := os.ReadFile(filepath.Join(backupDir(), name))
		if err != nil {
			studioWriteError(w, 404, "Backup não encontrado.")
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
		_, _ = w.Write(data)
	})

	decodeBackupInput := func(w http.ResponseWriter, r *http.Request) ([]byte, string, bool) {
		var in struct {
			DataBase64 string `json:"dataBase64"`
			Password   string `json:"password"`
			Confirm    bool   `json:"confirm"`
		}
		if !studioDecode(w, r, &in) {
			return nil, "", false
		}
		raw, err := base64.StdEncoding.DecodeString(in.DataBase64)
		if err != nil || len(raw) == 0 {
			studioWriteError(w, 400, "Arquivo de backup vazio ou inválido.")
			return nil, "", false
		}
		zipData, err := decryptBackup(raw, in.Password)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return nil, "", false
		}
		return zipData, fmt.Sprint(in.Confirm), true
	}

	mux.HandleFunc("/api/v10/backup/preview", func(w http.ResponseWriter, r *http.Request) {
		zipData, _, ok := decodeBackupInput(w, r)
		if !ok {
			return
		}
		manifest, _, err := readBackupManifest(zipData)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "manifest": manifest})
	})

	mux.HandleFunc("/api/v10/backup/import", func(w http.ResponseWriter, r *http.Request) {
		zipData, confirm, ok := decodeBackupInput(w, r)
		if !ok {
			return
		}
		if confirm != "true" {
			studioWriteError(w, 400, "Confirme a importação (ela sobrescreve o estado atual; um checkpoint é guardado antes).")
			return
		}
		checkpoint, err := importBackup(s, zipData)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		// Config restaurada vale na próxima abertura (não troca o objeto
		// vivo com mutex no meio do uso).
		writeJSON(w, map[string]any{"ok": true, "checkpoint": checkpoint,
			"message": "Backup importado. Checkpoint do estado anterior guardado em " + backupDir() + ". Reinicie o FreeCode se algo parecer desatualizado."})
	})
}
