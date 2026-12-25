package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Cliente MCP mínimo via stdio (JSON-RPC 2.0, uma mensagem por linha).
type mcpClient struct {
	cfg    MCPServerCfg
	cmd    *exec.Cmd
	stdin  *bufio.Writer
	reader *bufio.Reader
	mu     sync.Mutex
	nextID int
	tools  []mcpTool
}

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

var (
	mcpClients   = map[string]*mcpClient{}
	mcpClientsMu sync.Mutex
)

func getMCPClient(cfg MCPServerCfg) (*mcpClient, error) {
	mcpClientsMu.Lock()
	defer mcpClientsMu.Unlock()
	if c, ok := mcpClients[cfg.Name]; ok && c.cmd != nil && c.cmd.Process != nil {
		return c, nil
	}
	c := &mcpClient{cfg: cfg, nextID: 1}
	cmd := exec.Command(cfg.Command, cfg.Args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("não consegui iniciar o servidor MCP %q: %v", cfg.Name, err)
	}
	c.cmd = cmd
	c.stdin = bufio.NewWriter(stdin)
	c.reader = bufio.NewReader(stdout)

	// initialize + notifications/initialized + tools/list
	if _, err := c.call("initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "freecode", "version": Version},
	}); err != nil {
		return nil, fmt.Errorf("MCP %q não respondeu ao initialize: %v", cfg.Name, err)
	}
	c.notify("notifications/initialized")
	res, err := c.call("tools/list", map[string]any{})
	if err != nil {
		return nil, fmt.Errorf("MCP %q: erro no tools/list: %v", cfg.Name, err)
	}
	var parsed struct {
		Tools []mcpTool `json:"tools"`
	}
	_ = json.Unmarshal(res, &parsed)
	c.tools = parsed.Tools
	mcpClients[cfg.Name] = c
	return c, nil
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
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		line, err := c.reader.ReadBytes('\n')
		if err != nil {
			return nil, err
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
