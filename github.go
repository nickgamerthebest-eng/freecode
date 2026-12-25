package main

/* GitHub integrado (v0.5): conectar com token pessoal (só em
   Configurações, guardado local 0600, nunca devolvido à UI nem logado),
   criar repositório, git init, commit com mensagem gerada, branch, push
   e pull request — tudo com aprovação. Testes usam mock da API
   (FREECODE_GITHUB_API ou campo githubApiBase da config). */

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func githubAPIBase(cfg *Config) string {
	if v := os.Getenv("FREECODE_GITHUB_API"); v != "" {
		return strings.TrimRight(v, "/")
	}
	if cfg.GitHubAPIBase != "" {
		return strings.TrimRight(cfg.GitHubAPIBase, "/")
	}
	return "https://api.github.com"
}

func scrubToken(cfg *Config, s string) string {
	if cfg.GitHubToken != "" {
		s = strings.ReplaceAll(s, cfg.GitHubToken, "•••")
	}
	return s
}

func githubAPI(cfg *Config, method, path string, body any) (int, map[string]any, error) {
	var reader io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, githubAPIBase(cfg)+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if cfg.GitHubToken != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.GitHubToken)
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("sem conexão com o GitHub: %s", scrubToken(cfg, err.Error()))
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var out map[string]any
	_ = json.Unmarshal(data, &out)
	if out == nil {
		out = map[string]any{}
	}
	return resp.StatusCode, out, nil
}

// githubConnect valida o token (GET /user) e salva só se funcionar.
func githubConnect(cfg *Config, token string) (string, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return "", fmt.Errorf("cole o token pessoal do GitHub")
	}
	probe := cfg.clone()
	probe.GitHubToken = token
	status, out, err := githubAPI(probe, "GET", "/user", nil)
	if err != nil {
		return "", err
	}
	if status != 200 {
		return "", fmt.Errorf("o GitHub recusou esse token (HTTP %d). Confira se copiou inteiro e se ele tem os escopos repo e workflow.", status)
	}
	login, _ := out["login"].(string)
	cfg.GitHubToken = token
	cfg.GitHubUser = login
	if err := cfg.save(); err != nil {
		return "", err
	}
	return login, nil
}

func githubDisconnect(cfg *Config) {
	cfg.GitHubToken = ""
	cfg.GitHubUser = ""
	_ = cfg.save()
}

/* ---- git local ---- */

func gitCmd(cfg *Config, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = cfg.projectDir()
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	out, err := cmd.CombinedOutput()
	text := scrubToken(cfg, strings.TrimSpace(string(out)))
	if err != nil {
		if text == "" {
			text = err.Error()
		}
		return text, fmt.Errorf("%s", text)
	}
	return text, nil
}

func gitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

func gitIsRepo(cfg *Config) bool {
	_, err := gitCmd(cfg, "rev-parse", "--is-inside-work-tree")
	return err == nil
}

func gitBranch(cfg *Config) string {
	out, err := gitCmd(cfg, "branch", "--show-current")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func gitRemote(cfg *Config) string {
	out, err := gitCmd(cfg, "remote", "get-url", "origin")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func gitChangedFiles(cfg *Config) []string {
	out, err := gitCmd(cfg, "status", "--porcelain")
	if err != nil || strings.TrimSpace(out) == "" {
		return nil
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if len(line) > 3 {
			files = append(files, strings.TrimSpace(line[2:]))
		}
	}
	return files
}

func gitRecentCommits(cfg *Config) []string {
	out, err := gitCmd(cfg, "log", "--oneline", "-5")
	if err != nil || strings.TrimSpace(out) == "" {
		return nil
	}
	return strings.Split(strings.TrimSpace(out), "\n")
}

var repoSlugRe = regexp.MustCompile(`github\.com[:/]([^/]+)/([^/.]+)`)

func gitOwnerRepo(cfg *Config) (string, string) {
	m := repoSlugRe.FindStringSubmatch(gitRemote(cfg))
	if m == nil {
		return "", ""
	}
	return m[1], m[2]
}

func githubState(cfg *Config) map[string]any {
	st := map[string]any{
		"connected": cfg.GitHubToken != "",
		"user":      cfg.GitHubUser,
		"git":       gitAvailable(),
		"project":   cfg.projectDir(),
	}
	if gitAvailable() {
		st["isRepo"] = gitIsRepo(cfg)
		if st["isRepo"] == true {
			st["branch"] = gitBranch(cfg)
			st["remote"] = scrubToken(cfg, gitRemote(cfg))
			st["changed"] = gitChangedFiles(cfg)
			st["commits"] = gitRecentCommits(cfg)
			owner, repo := gitOwnerRepo(cfg)
			st["owner"] = owner
			st["repo"] = repo
		}
	}
	return st
}

// generatedCommitMessage: mensagem gerada a partir dos arquivos alterados.
func generatedCommitMessage(files []string) string {
	if len(files) == 0 {
		return "Atualização pelo FreeCode"
	}
	names := []string{}
	for _, f := range files {
		names = append(names, filepath.Base(f))
		if len(names) == 3 {
			break
		}
	}
	msg := "Atualiza " + strings.Join(names, ", ")
	if len(files) > 3 {
		msg += fmt.Sprintf(" e mais %d arquivo(s)", len(files)-3)
	}
	return msg + " (FreeCode)"
}

var branchNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

// githubAction executa uma ação (já aprovada por quem chamou).
// Devolve texto pro usuário + dados (links etc.).
func githubAction(cfg *Config, action string, args map[string]any) (string, map[string]any, error) {
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	needToken := map[string]bool{"create-repo": true, "pr": true, "push": true}
	if needToken[action] && cfg.GitHubToken == "" {
		return "", nil, fmt.Errorf("GitHub não conectado. Abra Configurações → GitHub e cole seu token pessoal (escopos repo e workflow).")
	}
	if !gitAvailable() && action != "create-repo" {
		return "", nil, fmt.Errorf("git não encontrado neste computador. Instale o Git (git-scm.com) e tente de novo.")
	}
	switch action {
	case "status":
		st := githubState(cfg)
		if st["isRepo"] != true {
			return "Esta pasta ainda não é um repositório git. Use \"Inicializar git\" pra começar.", st, nil
		}
		changed, _ := st["changed"].([]string)
		return fmt.Sprintf("Branch %s · %d arquivo(s) alterado(s) · remoto: %s", st["branch"], len(changed), st["remote"]), st, nil

	case "init":
		if gitIsRepo(cfg) {
			return "Já é um repositório git (branch " + gitBranch(cfg) + ").", githubState(cfg), nil
		}
		if _, err := gitCmd(cfg, "init", "-b", "main"); err != nil {
			// git antigo sem -b
			if _, err2 := gitCmd(cfg, "init"); err2 != nil {
				return "", nil, err2
			}
		}
		return "Git inicializado nesta pasta (branch main). Agora faça o primeiro commit.", githubState(cfg), nil

	case "create-repo":
		name := get("name")
		if name == "" {
			name = filepath.Base(cfg.projectDir())
		}
		private, _ := args["private"].(bool)
		status, out, err := githubAPI(cfg, "POST", "/user/repos", map[string]any{
			"name": name, "private": private, "auto_init": false,
			"description": "Criado com o FreeCode",
		})
		if err != nil {
			return "", nil, err
		}
		if status != 201 {
			msg, _ := out["message"].(string)
			return "", nil, fmt.Errorf("o GitHub recusou criar o repositório (HTTP %d): %s", status, scrubToken(cfg, msg))
		}
		htmlURL, _ := out["html_url"].(string)
		cloneURL, _ := out["clone_url"].(string)
		detail := "Repositório criado: " + htmlURL
		// Liga o remoto local, se for repo git
		if gitAvailable() && gitIsRepo(cfg) && cloneURL != "" {
			if gitRemote(cfg) == "" {
				if _, err := gitCmd(cfg, "remote", "add", "origin", cloneURL); err == nil {
					detail += "\nRemoto origin ligado nesta pasta. Faça commit e push pra subir o código."
				}
			} else {
				detail += "\nEsta pasta já tinha um remoto origin, então não mexi nele."
			}
		}
		return detail, map[string]any{"url": htmlURL, "cloneUrl": cloneURL, "state": githubState(cfg)}, nil

	case "commit":
		if !gitIsRepo(cfg) {
			return "", nil, fmt.Errorf("esta pasta não é um repositório git ainda — inicialize o git primeiro")
		}
		files := gitChangedFiles(cfg)
		if len(files) == 0 {
			return "Nada pra commitar: nenhum arquivo alterado.", githubState(cfg), nil
		}
		msg := get("message")
		if msg == "" {
			msg = generatedCommitMessage(files)
		}
		if _, err := gitCmd(cfg, "add", "-A"); err != nil {
			return "", nil, err
		}
		commitArgs := []string{}
		// Identidade só neste commit se o git não tiver uma configurada
		if _, err := gitCmd(cfg, "config", "user.email"); err != nil {
			name := cfg.GitHubUser
			if name == "" {
				name = "FreeCode"
			}
			email := "freecode@localhost"
			if cfg.GitHubUser != "" {
				email = cfg.GitHubUser + "@users.noreply.github.com"
			}
			commitArgs = append(commitArgs, "-c", "user.name="+name, "-c", "user.email="+email)
		}
		commitArgs = append(commitArgs, "commit", "-m", msg)
		out, err := gitCmd(cfg, commitArgs...)
		if err != nil {
			return "", nil, err
		}
		return "Commit feito: \"" + msg + "\"\n" + out, githubState(cfg), nil

	case "branch":
		name := get("name")
		if name == "" || !branchNameRe.MatchString(name) || strings.Contains(name, "..") {
			return "", nil, fmt.Errorf("nome de branch inválido (use letras, números, -, _ e /)")
		}
		if _, err := gitCmd(cfg, "checkout", "-b", name); err != nil {
			return "", nil, err
		}
		return "Branch criada e ativa: " + name, githubState(cfg), nil

	case "push":
		if !gitIsRepo(cfg) {
			return "", nil, fmt.Errorf("esta pasta não é um repositório git ainda")
		}
		remote := gitRemote(cfg)
		if remote == "" {
			return "", nil, fmt.Errorf("sem remoto origin. Crie o repositório no GitHub (botão acima) pra ligar o remoto.")
		}
		branch := gitBranch(cfg)
		if branch == "" {
			branch = "main"
		}
		out, err := gitPush(cfg, branch)
		if err != nil {
			return "", nil, err
		}
		owner, repo := gitOwnerRepo(cfg)
		link := ""
		if owner != "" {
			link = fmt.Sprintf("https://github.com/%s/%s/tree/%s", owner, repo, branch)
		}
		return "Push feito pra origin/" + branch + ".\n" + out + ifNonEmpty("\n", link), map[string]any{"url": link, "state": githubState(cfg)}, nil

	case "pr":
		owner, repo := gitOwnerRepo(cfg)
		if owner == "" {
			return "", nil, fmt.Errorf("não achei dono/repositório no remoto origin — crie o repositório e faça push primeiro")
		}
		head := get("head")
		if head == "" {
			head = gitBranch(cfg)
		}
		base := get("base")
		if base == "" {
			base = "main"
		}
		if head == base {
			return "", nil, fmt.Errorf("a branch atual é a mesma da base (%s). Crie uma branch nova, commite, push e aí abra o PR.", base)
		}
		title := get("title")
		if title == "" {
			commits := gitRecentCommits(cfg)
			if len(commits) > 0 {
				parts := strings.SplitN(commits[0], " ", 2)
				if len(parts) == 2 {
					title = parts[1]
				}
			}
			if title == "" {
				title = "Atualização pelo FreeCode (" + head + ")"
			}
		}
		body := get("body")
		if body == "" {
			body = "Pull request aberto pelo FreeCode a partir da branch `" + head + "`."
		}
		status, out, err := githubAPI(cfg, "POST", fmt.Sprintf("/repos/%s/%s/pulls", owner, repo), map[string]any{
			"title": title, "head": head, "base": base, "body": body,
		})
		if err != nil {
			return "", nil, err
		}
		if status != 201 {
			msg, _ := out["message"].(string)
			return "", nil, fmt.Errorf("o GitHub recusou o PR (HTTP %d): %s — confira se já fez push da branch %s", status, scrubToken(cfg, msg), head)
		}
		htmlURL, _ := out["html_url"].(string)
		return "Pull request aberto: " + htmlURL, map[string]any{"url": htmlURL, "state": githubState(cfg)}, nil
	}
	return "", nil, fmt.Errorf("ação do GitHub desconhecida: %s", action)
}

func ifNonEmpty(prefix, s string) string {
	if s == "" {
		return ""
	}
	return prefix + s
}

// gitPush com token via GIT_ASKPASS temporário (nunca na URL/args/log).
func gitPush(cfg *Config, branch string) (string, error) {
	cmd := exec.Command("git", "push", "-u", "origin", branch)
	cmd.Dir = cfg.projectDir()
	env := append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	remote := gitRemote(cfg)
	if cfg.GitHubToken != "" && strings.HasPrefix(remote, "https://") {
		askpass := filepath.Join(homeDir(), ".git-askpass-freecode.sh")
		script := "#!/bin/sh\ncase \"$1\" in *sername*) echo x-access-token;; *) echo \"$FREECODE_GH_TOKEN\";; esac\n"
		if os.WriteFile(askpass, []byte(script), 0o700) == nil {
			defer os.Remove(askpass)
			env = append(env, "GIT_ASKPASS="+askpass, "FREECODE_GH_TOKEN="+cfg.GitHubToken)
		}
	}
	cmd.Env = env
	out, err := cmd.CombinedOutput()
	text := scrubToken(cfg, strings.TrimSpace(string(out)))
	if err != nil {
		if text == "" {
			text = err.Error()
		}
		return text, fmt.Errorf("push falhou: %s", text)
	}
	return text, nil
}

func githubToolDef() ToolDef {
	return toolDef("github_action",
		"Ações do GitHub com aprovação do usuário: status, init, create-repo, commit (mensagem gerada se vazia), branch, push, pr. Precisa do token conectado em Configurações → GitHub pra criar repo/push/PR.",
		map[string]any{
			"action":  map[string]any{"type": "string", "description": "status|init|create-repo|commit|branch|push|pr"},
			"name":    map[string]any{"type": "string", "description": "nome do repositório (create-repo) ou da branch (branch)"},
			"private": map[string]any{"type": "boolean", "description": "repositório privado (create-repo)"},
			"message": map[string]any{"type": "string", "description": "mensagem do commit (vazia = gerada)"},
			"title":   map[string]any{"type": "string", "description": "título do PR"},
			"base":    map[string]any{"type": "string", "description": "branch base do PR (padrão main)"},
		}, []string{"action"})
}

// runGitHubTool: ferramenta do agente (aprovação ação por ação).
func runGitHubTool(cfg *Config, args map[string]any, approve Approver) string {
	action, _ := args["action"].(string)
	if action == "status" {
		text, _, err := githubAction(cfg, action, args)
		if err != nil {
			return "Erro: " + err.Error()
		}
		return text
	}
	detail := "Ação: " + action
	for _, k := range []string{"name", "message", "title", "base"} {
		if v, ok := args[k].(string); ok && v != "" {
			detail += "\n" + k + ": " + v
		}
	}
	detail += "\nPasta: " + cfg.projectDir()
	if !approve(ApprovalRequest{Kind: "github", Title: "GitHub: " + action, Detail: detail, Inside: true}) {
		return "Usuário NEGOU a ação do GitHub. Não tente de novo sem ele pedir."
	}
	text, _, err := githubAction(cfg, action, args)
	if err != nil {
		return "Erro: " + scrubToken(cfg, err.Error())
	}
	return text
}
