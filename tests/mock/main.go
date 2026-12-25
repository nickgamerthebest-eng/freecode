// Provedor mock compatível com OpenAI, só pra testes locais (sem chave real).
// Regras: pedido com "crie o arquivo" -> write_file; "rode" -> run_command;
// depois do resultado da ferramenta -> resposta final; senão, saudação.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type msg struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

func (m msg) text() string {
	var t string
	if json.Unmarshal(m.Content, &t) == nil {
		return t
	}
	var parts []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	}
	_ = json.Unmarshal(m.Content, &parts)
	out := ""
	for _, p := range parts {
		out += p.Text
	}
	return out
}
func (m msg) hasImage() bool {
	return strings.Contains(string(m.Content), "image_url")
}

func main() {
	port := "18099"
	if len(os.Args) > 1 {
		port = os.Args[1]
	}
	http.HandleFunc("/fail/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(429)
		fmt.Fprint(w, `{"error":{"message":"rate limit mock"}}`)
	})
	http.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, "<html><body><table><tr><td><a class='result-link' href=\"https://example.com/guia\">Guia Mock de Testes</a></td></tr><tr><td class='result-snippet'>Resultado mock sobre %s com informacao util.</td></tr></table></body></html>", r.URL.Query().Get("q"))
	})
	http.HandleFunc("/update.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"version":"v9.9.9","url":"https://example.com/freecode","notes":"mock"}`)
	})
	http.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model    string `json:"model"`
			Messages []msg  `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		lastUser := ""
		systemText := ""
		for _, m := range req.Messages {
			if m.Role == "system" {
				systemText += m.text()
			}
		}
		hasToolResult := false
		toolResult := ""
		for _, m := range req.Messages {
			if m.Role == "user" {
				lastUser = m.text()
				if m.hasImage() {
					lastUser += " [com imagem]"
				}
				hasToolResult = false
				toolResult = ""
			}
			if m.Role == "tool" {
				hasToolResult = true
				toolResult = m.text()
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		send := func(delta map[string]any) {
			chunk := map[string]any{"choices": []any{map[string]any{"delta": delta}}}
			data, _ := json.Marshal(chunk)
			fmt.Fprintf(w, "data: %s\n\n", data)
		}
		lower := strings.ToLower(lastUser)
		switch {
		case strings.Contains(systemText, "MODO PLAN ATIVO") && !hasToolResult:
			text := "Plano:\n1. Criar o arquivo hello.txt com a saudação.\n2. Conferir o conteúdo criado.\nQuando quiser que eu execute, digite /start (ou clique em Começar)."
			for _, word := range strings.SplitAfter(text, " ") {
				send(map[string]any{"content": word})
			}
		case strings.Contains(lower, "execute agora") && !hasToolResult:
			send(map[string]any{"content": "Executando o plano. "})
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_plan", "type": "function",
				"function": map[string]any{"name": "write_file", "arguments": `{"path":"hello.txt","content":"Olá do FreeCode!\n"}`},
			}}})
		case hasToolResult:
			text := "Pronto! Resultado da ferramenta: " + toolResult
			for _, word := range strings.SplitAfter(text, " ") {
				send(map[string]any{"content": word})
			}
		case strings.Contains(lower, "crie o arquivo"):
			send(map[string]any{"content": "Vou criar o arquivo pra você. "})
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_1", "type": "function",
				"function": map[string]any{"name": "write_file", "arguments": `{"path":"hello.txt","content":"Olá do FreeCode!\n"}`},
			}}})
		case strings.Contains(lower, "rode"):
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_2", "type": "function",
				"function": map[string]any{"name": "run_command", "arguments": `{"command":"echo comando-rodou"}`},
			}}})
		case strings.Contains(lower, "eco mcp"):
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_3", "type": "function",
				"function": map[string]any{"name": "mcp__mock__echo", "arguments": `{"text":"oi do mcp"}`},
			}}})
		case strings.Contains(lower, "conteudo secreto da nota"):
			send(map[string]any{"content": "A nota diz: conteudo secreto da nota."})
		case strings.Contains(lower, "[com imagem]"):
			send(map[string]any{"content": "Vi a imagem anexada e analisei o print."})
		case strings.Contains(lower, "qual skill") || strings.Contains(lower, "skill ativa"):
			if strings.Contains(systemText, "SKILL ATIVA") {
				send(map[string]any{"content": "Estou seguindo a skill ativa das instruções."})
			} else {
				send(map[string]any{"content": "Nenhuma skill ativa nas instruções."})
			}
		case strings.Contains(lower, "quais regras") || strings.Contains(lower, "regra do projeto"):
			if strings.Contains(systemText, "Regras do projeto") {
				send(map[string]any{"content": "Estou seguindo as regras do projeto (FREECODE.md)."})
			} else {
				send(map[string]any{"content": "Sem regras do projeto nas instruções."})
			}
		case strings.Contains(lower, "edite o arquivo"):
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_edit", "type": "function",
				"function": map[string]any{"name": "edit_file", "arguments": `{"path":"hello.txt","old_text":"Olá do FreeCode!","new_text":"Olá editado pelo FreeCode!"}`},
			}}})
		case strings.Contains(lower, "pesquise na web"):
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_search", "type": "function",
				"function": map[string]any{"name": "web_search", "arguments": `{"query":"guia mock de testes"}`},
			}}})
		case strings.Contains(lower, "leia a pagina local"):
			send(map[string]any{"tool_calls": []any{map[string]any{
				"index": 0, "id": "call_fetch", "type": "function",
				"function": map[string]any{"name": "web_fetch", "arguments": `{"url":"http://127.0.0.1:18099/search?q=x"}`},
			}}})
		default:
			text := "Olá! Sou o modelo mock do FreeCode. Peça pra eu criar um arquivo ou rodar um comando."
			for _, word := range strings.SplitAfter(text, " ") {
				send(map[string]any{"content": word})
			}
		}
		fmt.Fprint(w, "data: {\"choices\":[],\"usage\":{\"prompt_tokens\":111,\"completion_tokens\":22}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	})
	fmt.Println("mock provider em 127.0.0.1:" + port)
	_ = http.ListenAndServe("127.0.0.1:"+port, nil)
}
