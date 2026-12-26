package main

/* v1.0.0-beta — ferramentas escolhidas pelo Nick: 2, 3, 4, 7, 9.
   2. Publicar em 1 clique (GitHub Pages / Vercel / Netlify, mocks em teste)
   3. Aviso no celular (caixa Precisa de você no pareamento remoto)
   4. Modo Spec (v10_spec.go)
   7. Backup/exportar tudo (v10_backup.go)
   9. Teste visual antes/depois (v10_visual.go)
   PC da IA e toggle da Empresa NÃO entraram (guardados pra depois). */

import (
	"archive/zip"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

/* ================= 2. Publicar em 1 clique ================= */

type publishFile struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	abs  string
}

type publishPreview struct {
	Files     []publishFile `json:"files"`
	TotalSize int64         `json:"totalSize"`
	FileCount int           `json:"fileCount"`
	HasIndex  bool          `json:"hasIndex"`
	Warnings  []string      `json:"warnings"`
	Project   string        `json:"project"`
}

type publishRecord struct {
	Provider string `json:"provider"`
	URL      string `json:"url"`
	At       int64  `json:"at"`
	Repo     string `json:"repo,omitempty"`
	Project  string `json:"project,omitempty"`
}

func publishHistoryPath() string { return studioStorePath("publish.json") }

func loadPublishHistory() []publishRecord {
	var list []publishRecord
	readJSONFile(publishHistoryPath(), &list)
	if list == nil {
		list = []publishRecord{}
	}
	return list
}

func addPublishHistory(rec publishRecord) {
	list := append([]publishRecord{rec}, loadPublishHistory()...)
	if len(list) > 50 {
		list = list[:50]
	}
	_ = writeJSONAtomic(publishHistoryPath(), list)
}

var publishSkipDirs = map[string]bool{
	".git": true, "node_modules": true, ".freecode": true,
	".next": true, ".vercel": true, ".netlify": true, "__pycache__": true,
}

func publishSecretLike(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, ".env") || lower == "id_rsa" || lower == "id_ed25519" {
		return true
	}
	for _, suf := range []string{".pem", ".key", ".p12", ".keystore"} {
		if strings.HasSuffix(lower, suf) {
			return true
		}
	}
	return false
}

// collectPublishFiles: o que subiria num site estático. Segredo nunca
// entra (excluído com aviso), .git/node_modules fora, teto de tamanho.
func collectPublishFiles(dir string) publishPreview {
	pv := publishPreview{Files: []publishFile{}, Warnings: []string{}, Project: dir}
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rerr := filepath.Rel(dir, path)
		if rerr != nil || rel == "." {
			return nil
		}
		if d.IsDir() {
			if publishSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		info, ierr := d.Info()
		if ierr != nil {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if publishSecretLike(d.Name()) {
			pv.Warnings = append(pv.Warnings, "Excluído por parecer segredo: "+relSlash+" (não vai pro ar)")
			return nil
		}
		if info.Size() > 25<<20 {
			pv.Warnings = append(pv.Warnings, "Excluído por ser grande demais (>25 MB): "+relSlash)
			return nil
		}
		pv.Files = append(pv.Files, publishFile{Path: relSlash, Size: info.Size(), abs: path})
		pv.TotalSize += info.Size()
		if relSlash == "index.html" {
			pv.HasIndex = true
		}
		return nil
	})
	sort.Slice(pv.Files, func(i, j int) bool { return pv.Files[i].Path < pv.Files[j].Path })
	pv.FileCount = len(pv.Files)
	if !pv.HasIndex {
		pv.Warnings = append(pv.Warnings, "Não achei index.html na raiz — o site pode abrir numa página de erro. Crie um index.html ou publique mesmo assim sabendo disso.")
	}
	if pv.TotalSize > 100<<20 {
		pv.Warnings = append(pv.Warnings, "Total acima de 100 MB: provedores gratuitos podem recusar. Tire arquivos grandes.")
	}
	return pv
}

func publishProvidersState(cfg *Config) map[string]any {
	return map[string]any{
		"github":  map[string]any{"connected": cfg.GitHubToken != "", "user": cfg.GitHubUser},
		"vercel":  map[string]any{"connected": cfg.PublishVercelToken != ""},
		"netlify": map[string]any{"connected": cfg.PublishNetlifyToken != ""},
	}
}

func sanitizeRepoName(name, fallback string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = fallback
	}
	name = strings.ToLower(name)
	name = regexp.MustCompile(`[^a-z0-9._-]+`).ReplaceAllString(name, "-")
	name = strings.Trim(name, "-.")
	if name == "" {
		name = "meu-site"
	}
	return name
}

// publishGitHubPages: repo público + commit + push + ativar Pages.
// Republicar = novo commit/push no mesmo repo (atualiza o site).
func publishGitHubPages(cfg *Config, repoName string) (string, string, error) {
	if cfg.GitHubToken == "" {
		return "", "", fmt.Errorf("GitHub não conectado. Conecte em Configurações → GitHub (token com escopos repo e workflow) ou exporte o zip e arraste no Netlify/Vercel.")
	}
	if !gitAvailable() {
		return "", "", fmt.Errorf("git não encontrado neste computador. Instale o Git (git-scm.com) ou exporte o zip pronto pra arrastar.")
	}
	repoName = sanitizeRepoName(repoName, filepath.Base(cfg.projectDir()))
	// Cria o repo (422 = já existe, segue pra atualizar).
	status, out, err := githubAPI(cfg, "POST", "/user/repos", map[string]any{
		"name": repoName, "private": false, "auto_init": false,
		"description": "Site publicado com o FreeCode",
	})
	if err != nil {
		return "", "", err
	}
	owner := cfg.GitHubUser
	if status == 201 {
		if o, ok := out["owner"].(map[string]any); ok {
			if login, ok := o["login"].(string); ok && login != "" {
				owner = login
			}
		}
	} else if status != 422 {
		msg, _ := out["message"].(string)
		return "", "", fmt.Errorf("o GitHub recusou criar o repositório (HTTP %d): %s", status, scrubToken(cfg, msg))
	}
	if owner == "" {
		// Token conectado sem usuário salvo: pergunta pra API.
		if st, me, e := githubAPI(cfg, "GET", "/user", nil); e == nil && st == 200 {
			owner, _ = me["login"].(string)
		}
	}
	if owner == "" {
		return "", "", fmt.Errorf("não consegui descobrir seu usuário do GitHub. Reconecte em Configurações → GitHub.")
	}
	// git local: init, remoto, commit, push.
	if !gitIsRepo(cfg) {
		if _, err := gitCmd(cfg, "init", "-b", "main"); err != nil {
			if _, err2 := gitCmd(cfg, "init"); err2 != nil {
				return "", "", err2
			}
		}
	}
	cloneURL := fmt.Sprintf("https://github.com/%s/%s.git", owner, repoName)
	if base := os.Getenv("FREECODE_GITHUB_CLONE_BASE"); base != "" {
		cloneURL = strings.TrimRight(base, "/") + "/" + owner + "/" + repoName + ".git"
	}
	if gitRemote(cfg) == "" {
		if _, err := gitCmd(cfg, "remote", "add", "origin", cloneURL); err != nil {
			return "", "", err
		}
	}
	// .gitignore mínimo pra não subir segredo/dependência no commit.
	ensurePublishGitignore(cfg.projectDir())
	if _, _, err := githubAction(cfg, "commit", map[string]any{"message": "Publicar site pelo FreeCode (" + time.Now().Format("2006-01-02 15:04") + ")"}); err != nil {
		return "", "", err
	}
	branch := gitBranch(cfg)
	if branch == "" {
		branch = "main"
	}
	if _, err := gitPush(cfg, branch); err != nil {
		return "", "", err
	}
	// Ativa o Pages na branch (201 criou, 409 já estava ativo).
	pstatus, pout, perr := githubAPI(cfg, "POST", fmt.Sprintf("/repos/%s/%s/pages", owner, repoName), map[string]any{
		"source": map[string]any{"branch": branch, "path": "/"},
	})
	url := fmt.Sprintf("https://%s.github.io/%s/", owner, repoName)
	note := ""
	if perr != nil {
		note = "Push feito, mas não consegui confirmar o Pages agora (" + perr.Error() + "). Ative em github.com/" + owner + "/" + repoName + " → Settings → Pages."
	} else if pstatus == 201 || pstatus == 409 {
		if u, ok := pout["html_url"].(string); ok && u != "" {
			url = u
		}
		note = "GitHub Pages ativado. A primeira publicação pode levar 1–2 minutos pra aparecer no link."
	} else {
		msg, _ := pout["message"].(string)
		note = fmt.Sprintf("Push feito; o Pages respondeu HTTP %d (%s). Se o link não abrir, ative em Settings → Pages do repositório.", pstatus, scrubToken(cfg, msg))
	}
	return url, note, nil
}

func ensurePublishGitignore(dir string) {
	path := filepath.Join(dir, ".gitignore")
	data, _ := os.ReadFile(path)
	text := string(data)
	changed := false
	for _, line := range []string{".env", ".env.*", "node_modules/", "*.pem", "*.key"} {
		if !strings.Contains(text, line) {
			if text != "" && !strings.HasSuffix(text, "\n") {
				text += "\n"
			}
			text += line + "\n"
			changed = true
		}
	}
	if changed {
		_ = os.WriteFile(path, []byte(text), 0o644)
	}
}

func publishAPIBase(envName, cfgBase, real string) string {
	if v := os.Getenv(envName); v != "" {
		return strings.TrimRight(v, "/")
	}
	if cfgBase != "" {
		return strings.TrimRight(cfgBase, "/")
	}
	return real
}

func publishHTTP(method, url, token string, body []byte, contentType string) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return resp.StatusCode, data, nil
}

// publishVercel: deployment via API oficial (arquivos inline base64).
func publishVercel(cfg *Config, name string, pv publishPreview) (string, string, error) {
	if cfg.PublishVercelToken == "" {
		return "", "", fmt.Errorf("Vercel não conectada. Pegue um token em vercel.com → Settings → Tokens e cole aqui, ou exporte o zip e arraste em vercel.com/new.")
	}
	name = sanitizeRepoName(name, filepath.Base(cfg.projectDir()))
	type vfile struct {
		File     string `json:"file"`
		Data     string `json:"data"`
		Encoding string `json:"encoding"`
	}
	files := []vfile{}
	for _, f := range pv.Files {
		data, err := os.ReadFile(f.abs)
		if err != nil {
			continue
		}
		files = append(files, vfile{File: f.Path, Data: b64encode(data), Encoding: "base64"})
	}
	body, _ := json.Marshal(map[string]any{
		"name": name, "files": files, "target": "production",
		"projectSettings": map[string]any{"framework": nil},
	})
	base := publishAPIBase("FREECODE_VERCEL_API", cfg.PublishVercelBase, "https://api.vercel.com")
	status, data, err := publishHTTP("POST", base+"/v13/deployments", cfg.PublishVercelToken, body, "application/json")
	if err != nil {
		return "", "", fmt.Errorf("sem conexão com a Vercel: %s", err.Error())
	}
	var out map[string]any
	_ = json.Unmarshal(data, &out)
	if status != 200 && status != 201 {
		msg := publishErrMsg(out)
		return "", "", fmt.Errorf("a Vercel recusou publicar (HTTP %d): %s", status, msg)
	}
	url, _ := out["url"].(string)
	if url != "" && !strings.HasPrefix(url, "http") {
		url = "https://" + url
	}
	if url == "" {
		url = "https://" + name + ".vercel.app"
	}
	return url, "Deployment enviado pra Vercel (produção). Pode levar alguns segundos pra ficar no ar.", nil
}

// publishNetlify: site + deploy via API oficial (zip do site estático).
func publishNetlify(cfg *Config, name string, pv publishPreview) (string, string, error) {
	if cfg.PublishNetlifyToken == "" {
		return "", "", fmt.Errorf("Netlify não conectada. Pegue um token em app.netlify.com → User settings → Applications → New access token e cole aqui, ou exporte o zip e arraste em app.netlify.com/drop.")
	}
	name = sanitizeRepoName(name, filepath.Base(cfg.projectDir()))
	base := publishAPIBase("FREECODE_NETLIFY_API", cfg.PublishNetlifyBase, "https://api.netlify.com/api/v1")
	// Cria o site (se o nome já existir, a API devolve erro e tentamos listar).
	siteID, siteURL := "", ""
	body, _ := json.Marshal(map[string]any{"name": name})
	status, data, err := publishHTTP("POST", base+"/sites", cfg.PublishNetlifyToken, body, "application/json")
	if err != nil {
		return "", "", fmt.Errorf("sem conexão com a Netlify: %s", err.Error())
	}
	var site map[string]any
	_ = json.Unmarshal(data, &site)
	if status == 200 || status == 201 {
		siteID, _ = site["id"].(string)
		siteURL, _ = site["ssl_url"].(string)
		if siteURL == "" {
			siteURL, _ = site["url"].(string)
		}
	} else {
		// Nome ocupado: procura um site nosso com esse nome pra republicar.
		lstatus, ldata, lerr := publishHTTP("GET", base+"/sites?name="+name, cfg.PublishNetlifyToken, nil, "")
		if lerr == nil && lstatus == 200 {
			var sites []map[string]any
			_ = json.Unmarshal(ldata, &sites)
			for _, s := range sites {
				if s["name"] == name {
					siteID, _ = s["id"].(string)
					siteURL, _ = s["ssl_url"].(string)
					break
				}
			}
		}
		if siteID == "" {
			return "", "", fmt.Errorf("a Netlify recusou criar o site (HTTP %d): %s", status, publishErrMsg(site))
		}
	}
	zipBytes, err := publishZipBytes(pv)
	if err != nil {
		return "", "", err
	}
	dstatus, ddata, err := publishHTTP("POST", base+"/sites/"+siteID+"/deploys", cfg.PublishNetlifyToken, zipBytes, "application/zip")
	if err != nil {
		return "", "", fmt.Errorf("sem conexão com a Netlify no deploy: %s", err.Error())
	}
	var deploy map[string]any
	_ = json.Unmarshal(ddata, &deploy)
	if dstatus != 200 && dstatus != 201 {
		return "", "", fmt.Errorf("a Netlify recusou o deploy (HTTP %d): %s", dstatus, publishErrMsg(deploy))
	}
	if u, ok := deploy["ssl_url"].(string); ok && u != "" {
		siteURL = u
	}
	if siteURL == "" {
		siteURL = "https://" + name + ".netlify.app"
	}
	return siteURL, "Deploy enviado pra Netlify. Pode levar alguns segundos pra ficar no ar.", nil
}

func publishErrMsg(out map[string]any) string {
	if out == nil {
		return "sem detalhe"
	}
	if e, ok := out["error"].(map[string]any); ok {
		if m, ok := e["message"].(string); ok {
			return m
		}
	}
	for _, k := range []string{"message", "error", "error_description"} {
		if m, ok := out[k].(string); ok && m != "" {
			return m
		}
	}
	return "sem detalhe"
}

func publishZipBytes(pv publishPreview) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range pv.Files {
		data, err := os.ReadFile(f.abs)
		if err != nil {
			continue
		}
		w, err := zw.Create(f.Path)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func publishSite(cfg *Config, provider, repoName string) (string, string, error) {
	pv := collectPublishFiles(cfg.projectDir())
	if pv.FileCount == 0 {
		return "", "", fmt.Errorf("não achei arquivos pra publicar nesta pasta (%s). Crie um index.html primeiro.", cfg.projectDir())
	}
	var url, note string
	var err error
	switch provider {
	case "github":
		url, note, err = publishGitHubPages(cfg, repoName)
	case "vercel":
		url, note, err = publishVercel(cfg, repoName, pv)
	case "netlify":
		url, note, err = publishNetlify(cfg, repoName, pv)
	default:
		return "", "", fmt.Errorf("provedor desconhecido: %s (use github, vercel ou netlify)", provider)
	}
	if err != nil {
		return "", "", err
	}
	addPublishHistory(publishRecord{Provider: provider, URL: url, At: time.Now().Unix(), Repo: sanitizeRepoName(repoName, filepath.Base(cfg.projectDir())), Project: cfg.projectDir()})
	inboxAddSimple("result", "Site publicado ("+provider+")", url+" — "+note, "publish", "Publicar")
	return url, note, nil
}

/* ================= 3. Aviso no celular ================= */

// phoneState: sessões pareadas + pendências, pro PC mostrar e o APK sincronizar.
func (s *server) phoneState() map[string]any {
	info := s.remoteInfo()
	sessions, _ := info["sessions"].([]map[string]any)
	now := time.Now()
	for _, sess := range sessions {
		connected := false
		if ls, ok := sess["lastSeen"].(string); ok {
			if t, err := time.ParseInLocation("2006-01-02 15:04", ls, time.Local); err == nil {
				connected = now.Sub(t) < 3*time.Minute
			}
		}
		sess["connected"] = connected
	}
	items := inboxList()
	pending := []inboxItem{}
	for _, it := range items {
		if it.Status == "pending" {
			pending = append(pending, it)
		}
	}
	return map[string]any{
		"enabled": info["enabled"], "running": info["running"],
		"address": info["address"], "sessions": sessions,
		"pending": pending, "pendingCount": len(pending),
		"note": "Sem servidor push: o aviso chega com o celular na mesma rede e o app aberto/em segundo plano permitido. Fora da rede ou app fechado, sincroniza ao abrir.",
	}
}

// Rotas remotas novas (mesma auth do pareamento): caixa no celular.
func (s *server) remoteInbox(w http.ResponseWriter, r *http.Request) {
	if s.remoteAuth(r) == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	items := inboxList()
	writeJSON(w, map[string]any{
		"ok": true, "version": Version, "items": items,
		"pending": inboxPendingCount(items),
	})
}

func (s *server) remoteInboxResolve(w http.ResponseWriter, r *http.Request) {
	sess := s.remoteAuth(r)
	if sess == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	var in struct {
		ID       string `json:"id"`
		Approved bool   `json:"approved"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || in.ID == "" {
		remoteErr(w, 400, "Faltou o id da pendência.")
		return
	}
	if !inboxResolve(in.ID, in.Approved) {
		remoteErr(w, 404, "Pendência não encontrada ou já resolvida.")
		return
	}
	verdict := "recusou"
	if in.Approved {
		verdict = "aprovou"
	}
	s.broadcast(AgentEvent{Type: "info", Text: "Celular (" + sess.Device + ") " + verdict + " uma pendência da caixa Precisa de você."})
	items := inboxList()
	var resolved *inboxItem
	for i := range items {
		if items[i].ID == in.ID {
			resolved = &items[i]
			break
		}
	}
	writeJSON(w, map[string]any{"ok": true, "item": resolved, "pending": inboxPendingCount(items)})
}

func (s *server) remotePublish(w http.ResponseWriter, r *http.Request) {
	sess := s.remoteAuth(r)
	if sess == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	var in struct {
		Provider string `json:"provider"`
		RepoName string `json:"repoName"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Provider == "" {
		in.Provider = "github"
	}
	// Publicar pelo celular pede aprovação no PC (fica público!).
	approve := s.approver(func(ev AgentEvent) {
		if ev.Type == "approval" {
			s.broadcast(ev)
		}
	})
	if !approve(ApprovalRequest{Kind: "publish", Title: "Publicar site pelo celular (" + sess.Device + ")", Detail: "Provedor: " + in.Provider + "\nPasta: " + s.cfg.projectDir() + "\nO site fica PÚBLICO na internet.", Inside: true}) {
		remoteErr(w, 403, "Publicação recusada no PC.")
		return
	}
	url, note, err := publishSite(s.cfg, in.Provider, in.RepoName)
	if err != nil {
		remoteErr(w, 502, err.Error())
		return
	}
	writeJSON(w, map[string]any{"ok": true, "url": url, "message": note})
}

/* ================= rotas v1.0 ================= */

func registerV10Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v10/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"ok": true, "version": Version,
			"publish": map[string]any{
				"providers": publishProvidersState(s.cfg),
				"history":   loadPublishHistory(),
				"preview":   collectPublishFiles(s.cfg.projectDir()),
			},
			"phone":  s.phoneState(),
			"spec":   specState(s.cfg),
			"backup": backupState(),
			"visual": map[string]any{"history": loadVisualHistory()},
		})
	})

	mux.HandleFunc("/api/v10/publish/preview", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "preview": collectPublishFiles(s.cfg.projectDir()),
			"providers": publishProvidersState(s.cfg), "history": loadPublishHistory()})
	})

	mux.HandleFunc("/api/v10/publish/token", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
			Token    string `json:"token"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		token := strings.TrimSpace(in.Token)
		if token == "" {
			studioWriteError(w, 400, "Cole o token primeiro.")
			return
		}
		switch in.Provider {
		case "vercel":
			s.cfg.PublishVercelToken = token
		case "netlify":
			s.cfg.PublishNetlifyToken = token
		default:
			studioWriteError(w, 400, "Provedor de token desconhecido (vercel ou netlify; GitHub conecta em Configurações → GitHub).")
			return
		}
		if err := s.cfg.save(); err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		// Token nunca volta pra UI: só o estado conectado.
		writeJSON(w, map[string]any{"ok": true, "providers": publishProvidersState(s.cfg)})
	})

	mux.HandleFunc("/api/v10/publish/disconnect", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		switch in.Provider {
		case "vercel":
			s.cfg.PublishVercelToken = ""
		case "netlify":
			s.cfg.PublishNetlifyToken = ""
		default:
			studioWriteError(w, 400, "Provedor desconhecido.")
			return
		}
		_ = s.cfg.save()
		writeJSON(w, map[string]any{"ok": true, "providers": publishProvidersState(s.cfg)})
	})

	mux.HandleFunc("/api/v10/publish", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
			RepoName string `json:"repoName"`
			Confirm  bool   `json:"confirm"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !in.Confirm {
			studioWriteError(w, 400, "Confirme que entende que o site fica público antes de publicar.")
			return
		}
		url, note, err := publishSite(s.cfg, in.Provider, in.RepoName)
		if err != nil {
			studioWriteError(w, 502, err.Error())
			return
		}
		s.broadcast(AgentEvent{Type: "info", Text: "Site publicado: " + url})
		writeJSON(w, map[string]any{"ok": true, "url": url, "message": note, "history": loadPublishHistory()})
	})

	mux.HandleFunc("/api/v10/publish/export.zip", func(w http.ResponseWriter, r *http.Request) {
		pv := collectPublishFiles(s.cfg.projectDir())
		data, err := publishZipBytes(pv)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		name := sanitizeRepoName("", filepath.Base(s.cfg.projectDir())) + "-site.zip"
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/api/v10/phone/test", func(w http.ResponseWriter, r *http.Request) {
		item := inboxAdd(inboxItem{
			Kind: "question", Title: "Aviso de teste pro celular",
			Detail: "Se você está vendo isto no celular, o aviso está funcionando. Aprove ou recuse pra testar.",
			Source: "phone-test", Status: "pending",
		})
		writeJSON(w, map[string]any{"ok": true, "item": item, "phone": s.phoneState()})
	})

	registerSpecRoutes(mux, s)
	registerBackupRoutes(mux, s)
	registerVisualRoutes(mux, s)
}

func b64encode(data []byte) string { return base64.StdEncoding.EncodeToString(data) }

// sha1Hex: usado no teste visual (diff de imagem/HTML).
func sha1Hex(data []byte) string {
	h := sha1.Sum(data)
	return hex.EncodeToString(h[:])
}
