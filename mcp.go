package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"
)

// Cliente MCP mínimo via stdio (JSON-RPC 2.0, uma mensagem por linha).
type mcpClient struct {
	cfg     MCPServerCfg
	cmd     *exec.Cmd
	stdin   *bufio.Writer
	reader  *bufio.Reader
	mu      sync.Mutex
	nextID  int
	tools   []mcpTool
	done    chan struct{} // fechado quando o processo morre (Wait)
	timeout time.Duration // por chamada; maior na subida (download do npx/uvx)
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var (
	mcpClients   = map[string]*mcpClient{}    // rodando e inicializado
	mcpStarting  = map[string]*mcpClient{}    // subindo (initialize/tools/list)
	mcpErrors    = map[string]string{}        // último erro de subida, por nome
	mcpGen       = map[string]int{}           // geração: stop invalida subida em andamento
	mcpInflight  = map[string]chan struct{}{} // single-flight: 1 subida por servidor
	mcpFailAt    = map[string]time.Time{}     // cooldown pós-falha: não respawna em loop
	mcpClientsMu sync.Mutex
)

// mcpStartTimeout: initialize/tools-list na subida. npx/uvx baixam o
// pacote na primeira vez, então é bem maior que o timeout de chamada.
var mcpStartTimeout = 90 * time.Second

func (c *mcpClient) alive() bool {
	if c == nil || c.cmd == nil || c.cmd.Process == nil {
		return false
	}
	if c.done == nil {
		return true
	}
	select {
	case <-c.done:
		return false
	default:
		return true
	}
}

func (c *mcpClient) kill() {
	if c != nil && c.cmd != nil {
		_ = killTree(c.cmd) // árvore toda: filho órfão = janela de CMD aberta
	}
}

// sameMCPConfig: comando/args/env iguais? Se mudou, o processo antigo
// não serve mais e precisa reiniciar com a cfg nova.
func sameMCPConfig(a, b MCPServerCfg) bool {
	if a.Command != b.Command || len(a.Args) != len(b.Args) || len(a.Env) != len(b.Env) {
		return false
	}
	for i := range a.Args {
		if a.Args[i] != b.Args[i] {
			return false
		}
	}
	for k, v := range a.Env {
		if b.Env[k] != v {
			return false
		}
	}
	return true
}

func cloneMCPServers(in []MCPServerCfg) []MCPServerCfg {
	if in == nil {
		return nil
	}
	out := make([]MCPServerCfg, len(in))
	for i, s := range in {
		cp := s
		cp.Args = append([]string(nil), s.Args...)
		if s.Env != nil {
			cp.Env = map[string]string{}
			for k, v := range s.Env {
				cp.Env[k] = v
			}
		}
		out[i] = cp
	}
	return out
}

// envKeysOf: só os NOMES das variáveis (valores podem ser segredo e
// nunca voltam pra UI), em ordem estável.
func envKeysOf(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for k := range env {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// publicMCPServers: versão segura pra UI — env vira só envKeys.
func publicMCPServers(servers []MCPServerCfg) []map[string]any {
	out := []map[string]any{}
	for _, s := range servers {
		args := s.Args
		if args == nil {
			args = []string{}
		}
		out = append(out, map[string]any{
			"name":      s.Name,
			"command":   s.Command,
			"args":      args,
			"envKeys":   envKeysOf(s.Env),
			"disabled":  s.Disabled,
			"catalogId": s.CatalogID,
			"approved":  s.Approved,
		})
	}
	return out
}

func setMCPError(name string, gen int, err error) {
	mcpClientsMu.Lock()
	defer mcpClientsMu.Unlock()
	if mcpGen[name] != gen {
		return // foi parado/removido enquanto subia: não ressuscita o erro
	}
	if err == nil {
		delete(mcpErrors, name)
		delete(mcpFailAt, name)
	} else {
		mcpErrors[name] = err.Error()
		mcpFailAt[name] = time.Now()
	}
}

// mcpFailCooldown: depois de falhar, espera antes de tentar subir de
// novo — sem isso, status/poll chamando em loop abria processo atrás
// de processo (os "infinitos CMD" no Windows).
var mcpFailCooldown = 20 * time.Second

func getMCPClient(cfg MCPServerCfg) (*mcpClient, error) {
	// single-flight: quem chegar durante a subida espera e reusa.
	for {
		mcpClientsMu.Lock()
		if ch, ok := mcpInflight[cfg.Name]; ok {
			mcpClientsMu.Unlock()
			<-ch
			continue
		}
		if c, ok := mcpClients[cfg.Name]; ok && c.alive() && sameMCPConfig(c.cfg, cfg) {
			mcpClientsMu.Unlock()
			return c, nil
		}
		if t, ok := mcpFailAt[cfg.Name]; ok && time.Since(t) < mcpFailCooldown {
			errText := mcpErrors[cfg.Name]
			mcpClientsMu.Unlock()
			return nil, fmt.Errorf("MCP %q falhou há pouco (%s); aguarde alguns segundos e tente de novo", cfg.Name, errText)
		}
		ch := make(chan struct{})
		mcpInflight[cfg.Name] = ch
		mcpClientsMu.Unlock()
		defer func() {
			mcpClientsMu.Lock()
			delete(mcpInflight, cfg.Name)
			mcpClientsMu.Unlock()
			close(ch)
		}()
		break
	}
	mcpClientsMu.Lock()
	if c, ok := mcpClients[cfg.Name]; ok {
		if c.alive() && sameMCPConfig(c.cfg, cfg) {
			mcpClientsMu.Unlock()
			return c, nil
		}
		// cfg mudou ou processo morreu: mata e sobe de novo com a cfg nova
		delete(mcpClients, cfg.Name)
		c.kill()
	}
	gen := mcpGen[cfg.Name]
	mcpClientsMu.Unlock()

	c := &mcpClient{cfg: cfg, nextID: 1, done: make(chan struct{}), timeout: mcpStartTimeout}
	cmd := hiddenCmd(cfg.Command, cfg.Args...)
	if len(cfg.Env) > 0 {
		// Env da cfg por cima do ambiente atual (ex.: token do servidor).
		cmd.Env = os.Environ()
		for _, k := range envKeysOf(cfg.Env) {
			cmd.Env = append(cmd.Env, k+"="+cfg.Env[k])
		}
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		setMCPError(cfg.Name, gen, err)
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		setMCPError(cfg.Name, gen, err)
		return nil, err
	}
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		err = fmt.Errorf("não consegui iniciar o servidor MCP %q: %v", cfg.Name, err)
		setMCPError(cfg.Name, gen, err)
		return nil, err
	}
	c.cmd = cmd
	c.stdin = bufio.NewWriter(stdin)
	c.reader = bufio.NewReader(stdout)
	go func() {
		_ = cmd.Wait()
		close(c.done)
	}()

	// Registra como "subindo" pra stop/toggle conseguir matar mesmo
	// durante o download/initialize.
	mcpClientsMu.Lock()
	mcpStarting[cfg.Name] = c
	mcpClientsMu.Unlock()
	defer func() {
		mcpClientsMu.Lock()
		if mcpStarting[cfg.Name] == c {
			delete(mcpStarting, cfg.Name)
		}
		mcpClientsMu.Unlock()
	}()

	fail := func(err error) (*mcpClient, error) {
		c.kill()
		setMCPError(cfg.Name, gen, err)
		return nil, err
	}

	// initialize + notifications/initialized + tools/list
	if _, err := c.call("initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "freecode", "version": Version},
	}); err != nil {
		return fail(fmt.Errorf("MCP %q não respondeu ao initialize: %v", cfg.Name, err))
	}
	c.notify("notifications/initialized")
	res, err := c.call("tools/list", map[string]any{})
	if err != nil {
		return fail(fmt.Errorf("MCP %q: erro no tools/list: %v", cfg.Name, err))
	}
	var parsed struct {
		Tools []mcpTool `json:"tools"`
	}
	_ = json.Unmarshal(res, &parsed)
	c.tools = parsed.Tools
	c.timeout = 30 * time.Second

	mcpClientsMu.Lock()
	if mcpGen[cfg.Name] != gen {
		// Parado/removido enquanto subia: não guarda processo órfão.
		mcpClientsMu.Unlock()
		c.kill()
		return nil, fmt.Errorf("MCP %q foi parado durante a inicialização", cfg.Name)
	}
	if old, ok := mcpClients[cfg.Name]; ok && old != c && old.alive() && sameMCPConfig(old.cfg, cfg) {
		mcpClientsMu.Unlock()
		c.kill() // outra subida ganhou a corrida; usa a dela
		return old, nil
	}
	mcpClients[cfg.Name] = c
	delete(mcpErrors, cfg.Name)
	mcpClientsMu.Unlock()
	return c, nil
}

// stopMCPClient mata o processo (rodando ou subindo) e limpa o cache.
func stopMCPClient(name string) {
	mcpClientsMu.Lock()
	mcpGen[name]++
	c := mcpClients[name]
	s := mcpStarting[name]
	delete(mcpClients, name)
	delete(mcpStarting, name)
	delete(mcpErrors, name)
	mcpClientsMu.Unlock()
	c.kill()
	if s != c {
		s.kill()
	}
}

// mcpStatus: rodando/subindo, nomes das ferramentas e último erro.
func mcpStatus(name string) map[string]any {
	mcpClientsMu.Lock()
	c := mcpClients[name]
	_, starting := mcpStarting[name]
	errText := mcpErrors[name]
	mcpClientsMu.Unlock()
	running := c.alive()
	tools := []string{}
	if running {
		for _, t := range c.tools {
			tools = append(tools, t.Name)
		}
	}
	return map[string]any{
		"running":  running,
		"starting": starting && !running,
		"tools":    tools,
		"error":    errText,
	}
}

func (c *mcpClient) send(payload map[string]any) error {
	data, _ := json.Marshal(payload)
	if _, err := c.stdin.Write(append(data, '\n')); err != nil {
		return err
	}
	return c.stdin.Flush()
}

func (c *mcpClient) notify(method string) {
	_ = c.send(map[string]any{"jsonrpc": "2.0", "method": method})
}

func (c *mcpClient) call(method string, params map[string]any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := c.nextID
	c.nextID++
	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return nil, err
	}
	timeout := c.timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		// Leitura com prazo de verdade: ReadBytes sozinho bloquearia
		// pra sempre num servidor que nunca responde.
		type lineRes struct {
			line []byte
			err  error
		}
		ch := make(chan lineRes, 1)
		go func() {
			line, err := c.reader.ReadBytes('\n')
			ch <- lineRes{line, err}
		}()
		var line []byte
		select {
		case r := <-ch:
			if r.err != nil {
				return nil, r.err
			}
			line = r.line
		case <-time.After(time.Until(deadline)):
			return nil, fmt.Errorf("timeout esperando resposta do MCP")
		}
		var resp struct {
			ID     *int            `json:"id"`
			Result json.RawMessage `json:"result"`
			Error  *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(line, &resp) != nil || resp.ID == nil || *resp.ID != id {
			continue // notificação ou resposta de outra chamada
		}
		if resp.Error != nil {
			return nil, fmt.Errorf("%s", resp.Error.Message)
		}
		return resp.Result, nil
	}
	return nil, fmt.Errorf("timeout esperando resposta do MCP")
}

func (c *mcpClient) callTool(name string, args map[string]any) string {
	res, err := c.call("tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return "Erro MCP: " + err.Error()
	}
	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if json.Unmarshal(res, &parsed) == nil && len(parsed.Content) > 0 {
		var parts []string
		for _, item := range parsed.Content {
			if item.Text != "" {
				parts = append(parts, item.Text)
			}
		}
		return truncate(strings.Join(parts, "\n"), 12000)
	}
	return truncate(string(res), 12000)
}

// Definições de ferramentas MCP pro agente, nomeadas mcp__servidor__ferramenta.
func mcpToolDefs(cfg *Config) ([]ToolDef, map[string]*mcpClient) {
	var defs []ToolDef
	byName := map[string]*mcpClient{}
	for _, srv := range cfg.MCPServers {
		if srv.Disabled {
			continue // desligado na loja/config: nem sobe
		}
		client, err := getMCPClient(srv)
		if err != nil {
			continue // servidor quebrado não derruba o agente; erro aparece no teste de MCP
		}
		for _, t := range client.tools {
			full := "mcp__" + srv.Name + "__" + t.Name
			schema := t.InputSchema
			if schema == nil {
				schema = map[string]any{"type": "object", "properties": map[string]any{}}
			}
			var td ToolDef
			td.Type = "function"
			td.Function.Name = full
			td.Function.Description = "[MCP " + srv.Name + "] " + t.Description
			td.Function.Parameters = schema
			defs = append(defs, td)
			byName[full] = client
		}
	}
	return defs, byName
}
