package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

type ApprovalRequest struct {
	Kind      string     `json:"kind"`   // write | edit | command | read-outside | mcp | web
	Title     string     `json:"title"`  // resumo curto
	Detail    string     `json:"detail"` // comando / caminho / resumo
	Inside    bool       `json:"inside"` // dentro da pasta do projeto
	Diff      []DiffLine `json:"diff,omitempty"`
	Path      string     `json:"path,omitempty"`
	AgentName string     `json:"agentName,omitempty"` // subagente que pediu (equipe)
	Role      string     `json:"role,omitempty"`
}

// fileLockGrant: trava de UM arquivo concedida (Projeto v2 com pasta
// compartilhada). Waited=true quando outro modelo segurava o arquivo e
// este esperou — nesse caso write_file relê o conteúdo atual e NÃO
// sobrescreve com base velha se o arquivo mudou durante a espera.
type fileLockGrant struct {
	Release func()
	Waited  bool
	Holder  string // quem segurava o arquivo enquanto este esperava
}

// fileLockHook adquire a trava do arquivo (caminho absoluto) durante
// aprovação+escrita/edição. Devolve (grant, "") ou (nil, mensagem pro
// modelo) em timeout/cancelamento. Hook nil = comportamento atual.
type fileLockHook func(absPath string) (*fileLockGrant, string)

// toolEnv: contexto de execução das ferramentas (aprovação, eventos
// pra UI — diff/terminal — e checkpoint do lote).
type toolEnv struct {
	cfg           *Config
	approve       Approver
	emit          func(AgentEvent)
	checkpoint    *checkpointSession
	project       string
	writeMu       *sync.Mutex // equipe: uma escrita/edição por vez (sem sobrescrever colega)
	agentName     string
	role          string
	restrict      bool // Projeto v2: nada fora da própria pasta
	fileLock      fileLockHook
	onFileWritten func(absPath string)
}

// acquireFileLock: sem hook, concede na hora (comportamento atual).
func (env *toolEnv) acquireFileLock(abs string) (*fileLockGrant, string) {
	if env.fileLock == nil {
		return &fileLockGrant{Release: func() {}}, ""
	}
	grant, errMsg := env.fileLock(abs)
	if grant == nil {
		if errMsg == "" {
			errMsg = "Não consegui a trava do arquivo " + abs + ". Combine pelo chat da equipe (team_message/team_help) quem edita esse arquivo e tente de novo."
		}
		return nil, errMsg
	}
	if grant.Release == nil {
		grant.Release = func() {}
	}
	return grant, ""
}

func (env *toolEnv) notifyFileWritten(abs string) {
	if env.onFileWritten != nil {
		env.onFileWritten(abs)
	}
}

type Approver func(req ApprovalRequest) bool

func builtinToolDefs() []ToolDef {
	str := map[string]any{"type": "string"}
	return []ToolDef{
		toolDef("list_files", "Lista arquivos e pastas de um diretório do projeto", map[string]any{
			"path": map[string]any{"type": "string", "description": "Pasta relativa ao projeto (padrão: raiz)"},
		}, nil),
		toolDef("read_file", "Lê o conteúdo de um arquivo de texto", map[string]any{
			"path": str,
		}, []string{"path"}),
		toolDef("write_file", "Cria ou sobrescreve um arquivo com o conteúdo dado (pede aprovação do usuário)", map[string]any{
			"path": str, "content": str,
		}, []string{"path", "content"}),
		toolDef("edit_file", "Substitui um trecho exato de um arquivo por outro (pede aprovação do usuário)", map[string]any{
			"path": str, "old_text": str, "new_text": str,
		}, []string{"path", "old_text", "new_text"}),
		toolDef("run_command", "Roda um comando no terminal, na pasta do projeto (pede aprovação do usuário)", map[string]any{
			"command": str,
		}, []string{"command"}),
	}
}

func resolvePath(project, p string) (abs string, inside bool) {
	if p == "" {
		p = "."
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(project, p)
	}
	abs = filepath.Clean(p)
	rel, err := filepath.Rel(project, abs)
	inside = err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
	return abs, inside
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n] + "\n…[cortado]"
	}
	return s
}

// Executa uma ferramenta embutida. Escrita/comando SEMPRE pedem aprovação;
// leitura fora da pasta do projeto também.
func runBuiltinTool(name string, args map[string]any, env *toolEnv) string {
	origApprove := env.approve
	approveTagged := func(req ApprovalRequest) bool {
		req.AgentName = env.agentName
		req.Role = env.role
		return origApprove(req)
	}
	cp := *env
	cp.approve = approveTagged
	env = &cp
	if (name == "write_file" || name == "edit_file") && env.writeMu != nil {
		env.writeMu.Lock()
		defer env.writeMu.Unlock()
	}
	project := env.project
	approve := env.approve
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return v
		}
		return ""
	}
	switch name {
	case "list_files":
		abs, inside := resolvePath(project, get("path"))
		if env.restrict && !inside {
			return "Bloqueado pelo Projeto v2: você só trabalha na sua pasta (" + project + "). Pra algo de outra pasta, peça ao colega com team_help ou team_message."
		}
		if !inside && !approve(ApprovalRequest{Kind: "read-outside", Title: "Listar pasta fora do projeto", Detail: abs}) {
			return "Usuário negou a leitura fora do projeto."
		}
		entries, err := os.ReadDir(abs)
		if err != nil {
			return "Erro: " + err.Error()
		}
		var lines []string
		for _, e := range entries {
			kind := "arquivo"
			if e.IsDir() {
				kind = "pasta"
			}
			lines = append(lines, fmt.Sprintf("%s (%s)", e.Name(), kind))
		}
		sort.Strings(lines)
		if len(lines) == 0 {
			return "(pasta vazia)"
		}
		return truncate(strings.Join(lines, "\n"), 8000)

	case "read_file":
		abs, inside := resolvePath(project, get("path"))
		if env.restrict && !inside {
			return "Bloqueado pelo Projeto v2: você só lê a sua pasta (" + project + "). Peça o arquivo/trecho ao colega com team_help (ele compartilha com team_share)."
		}
		if !inside && !approve(ApprovalRequest{Kind: "read-outside", Title: "Ler arquivo fora do projeto", Detail: abs}) {
			return "Usuário negou a leitura fora do projeto."
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			return "Erro: " + err.Error()
		}
		return truncate(string(data), 30000)

	case "write_file":
		abs, inside := resolvePath(project, get("path"))
		if env.restrict && !inside {
			return "Bloqueado pelo Projeto v2: você só escreve na sua pasta (" + project + "). Não pise no arquivo do colega — peça com team_help."
		}
		content := get("content")
		// Foto de antes da trava: se esperarmos um colega e o arquivo
		// mudar durante a espera, o conteúdo que o modelo mandou nasceu
		// de uma base velha — não sobrescreve sem ele ver o atual.
		beforeData, beforeErr := os.ReadFile(abs)
		grant, lockErr := env.acquireFileLock(abs)
		if lockErr != "" {
			return lockErr
		}
		defer grant.Release()
		oldData, oldErr := os.ReadFile(abs) // relê já com a trava na mão
		if grant.Waited && (string(oldData) != string(beforeData) || (oldErr == nil) != (beforeErr == nil)) {
			holder := grant.Holder
			if holder == "" {
				holder = "um colega"
			}
			return fmt.Sprintf("Não escrevi %s: %s estava editando esse arquivo, você esperou a trava liberar e o conteúdo mudou durante a espera. Sobrescrever agora apagaria a edição do colega com base velha.\nConteúdo ATUAL do arquivo (relido após a espera):\n%s\nReleia, incorpore a mudança do colega e só então reescreva o arquivo inteiro atualizado — ou use edit_file num trecho. Se precisar, combine pelo chat da equipe (team_message/team_help) quem fica com esse arquivo.", abs, holder, truncate(string(oldData), 8000))
		}
		diff := computeDiff(string(oldData), content)
		detail := "Arquivo: " + abs + " (" + diffSummary(diff) + ")"
		if !approve(ApprovalRequest{Kind: "write", Title: "Escrever arquivo " + filepath.Base(abs), Detail: detail, Inside: inside, Diff: diff, Path: abs}) {
			return "Usuário NEGOU a escrita do arquivo. Não tente de novo sem ele pedir."
		}
		if bloqueio, _ := v17HooksGate(env, "antes-editar", "escrever "+abs); bloqueio != "" {
			return bloqueio
		}
		env.checkpoint.record(abs)
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			return "Erro: " + err.Error()
		}
		if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
			return "Erro: " + err.Error()
		}
		env.notifyFileWritten(abs)
		env.emit(AgentEvent{Type: "diff", Title: filepath.Base(abs), Detail: diffSummary(diff), Diff: diff, Path: abs})
		_, relHooks := v17HooksGate(env, "depois-editar", "escreveu "+abs)
		return fmt.Sprintf("Arquivo escrito: %s (%d bytes, %s). Checkpoint guardado: dá pra desfazer com /undo.%s", abs, len(content), diffSummary(diff), relHooks)

	case "edit_file":
		abs, inside := resolvePath(project, get("path"))
		if env.restrict && !inside {
			return "Bloqueado pelo Projeto v2: você só edita a sua pasta (" + project + "). Peça ao colega com team_help."
		}
		grant, lockErr := env.acquireFileLock(abs)
		if lockErr != "" {
			return lockErr
		}
		defer grant.Release()
		// Relê o conteúdo ATUAL já com a trava: se esperou um colega, a
		// edição nasce da versão nova dele, nunca de uma base velha.
		data, err := os.ReadFile(abs)
		if err != nil {
			return "Erro: " + err.Error()
		}
		oldText, newText := get("old_text"), get("new_text")
		if !strings.Contains(string(data), oldText) {
			if grant.Waited {
				holder := grant.Holder
				if holder == "" {
					holder = "um colega"
				}
				return fmt.Sprintf("Não editei %s: você esperou %s liberar a trava desse arquivo e, relendo o conteúdo atual, o trecho antigo não existe mais (o colega mudou essa parte). Conteúdo ATUAL:\n%s\nReleia o arquivo e refaça a edição sobre a versão nova, ou combine pelo chat da equipe (team_message/team_help) quem fica com esse trecho.", abs, holder, truncate(string(data), 8000))
			}
			return "Erro: trecho antigo não encontrado no arquivo."
		}
		updated := strings.Replace(string(data), oldText, newText, 1)
		diff := computeDiff(string(data), updated)
		detail := "Arquivo: " + abs + " (" + diffSummary(diff) + ")"
		if !approve(ApprovalRequest{Kind: "edit", Title: "Editar arquivo " + filepath.Base(abs), Detail: detail, Inside: inside, Diff: diff, Path: abs}) {
			return "Usuário NEGOU a edição. Não tente de novo sem ele pedir."
		}
		if bloqueio, _ := v17HooksGate(env, "antes-editar", "editar "+abs); bloqueio != "" {
			return bloqueio
		}
		env.checkpoint.record(abs)
		if err := os.WriteFile(abs, []byte(updated), 0o644); err != nil {
			return "Erro: " + err.Error()
		}
		env.notifyFileWritten(abs)
		env.emit(AgentEvent{Type: "diff", Title: filepath.Base(abs), Detail: diffSummary(diff), Diff: diff, Path: abs})
		_, relHooks := v17HooksGate(env, "depois-editar", "editou "+abs)
		return "Arquivo editado: " + abs + " (" + diffSummary(diff) + "). Checkpoint guardado: /undo desfaz." + relHooks

	case "run_command":
		cmdStr := get("command")
		ehTeste := v17EhComandoTeste(cmdStr)
		if ehTeste {
			if bloqueio, _ := v17HooksGate(env, "antes-testar", "comando: "+cmdStr); bloqueio != "" {
				return bloqueio
			}
		}
		if !approve(ApprovalRequest{Kind: "command", Title: "Rodar comando", Detail: cmdStr + "\n\n(pasta: " + project + ")", Inside: true}) {
			return "Usuário NEGOU o comando. Não tente de novo sem ele pedir."
		}
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		var cmd *exec.Cmd
		if runtime.GOOS == "windows" {
			cmd = hiddenCmdContext(ctx, "cmd", "/C", cmdStr)
		} else {
			cmd = hiddenCmdContext(ctx, "sh", "-c", cmdStr)
		}
		cmd.Dir = project
		env.emit(AgentEvent{Type: "terminal", Text: "$ " + cmdStr})
		var buf strings.Builder
		var mu sync.Mutex
		out, err := runStreaming(cmd, func(line string) {
			mu.Lock()
			buf.WriteString(line + "\n")
			mu.Unlock()
			noteTerminalOutput(line)
			env.emit(AgentEvent{Type: "terminal", Text: line})
		})
		_ = out
		result := truncate(buf.String(), 12000)
		if err != nil {
			result += "\n[erro: " + err.Error() + "]"
		}
		if strings.TrimSpace(result) == "" {
			result = "(comando rodou sem saída)"
		}
		if ehTeste {
			_, relHooks := v17HooksGate(env, "depois-testar", "comando: "+cmdStr)
			result += relHooks
			if err != nil {
				v17AutomacoesBuildFalhou(project, result)
			}
		}
		return result
	}
	return "Ferramenta desconhecida: " + name
}

// runStreaming roda o comando emitindo a saída linha a linha (terminal
// integrado) e devolve erro de saída, se houver.
func runStreaming(cmd *exec.Cmd, onLine func(string)) (string, error) {
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return "", err
	}
	sc := bufio.NewScanner(stdout)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		onLine(sc.Text())
	}
	return "", cmd.Wait()
}
