package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content,omitempty"`
	Images     []string   `json:"-"` // dataURLs de imagem anexada (visão)
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// MarshalJSON: com imagem, content vira array multimodal (formato OpenAI).
func (m Message) MarshalJSON() ([]byte, error) {
	type alias Message
	if len(m.Images) == 0 {
		return json.Marshal((*alias)(&m))
	}
	parts := []map[string]any{{"type": "text", "text": m.Content}}
	for _, img := range m.Images {
		parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": img}})
	}
	return json.Marshal(map[string]any{
		"role": m.Role, "content": parts,
	})
}

func (m *Message) UnmarshalJSON(data []byte) error {
	var raw struct {
		Role       string          `json:"role"`
		Content    json.RawMessage `json:"content"`
		ToolCalls  []ToolCall      `json:"tool_calls"`
		ToolCallID string          `json:"tool_call_id"`
		Name       string          `json:"name"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	m.Role, m.ToolCalls, m.ToolCallID, m.Name = raw.Role, raw.ToolCalls, raw.ToolCallID, raw.Name
	if len(raw.Content) > 0 {
		var text string
		if json.Unmarshal(raw.Content, &text) == nil {
			m.Content = text
		} else {
			var parts []struct {
				Type     string `json:"type"`
				Text     string `json:"text"`
				ImageURL struct {
					URL string `json:"url"`
				} `json:"image_url"`
			}
			if json.Unmarshal(raw.Content, &parts) == nil {
				for _, p := range parts {
					if p.Type == "text" {
						m.Content += p.Text
					}
					if p.Type == "image_url" && p.ImageURL.URL != "" {
						m.Images = append(m.Images, p.ImageURL.URL)
					}
				}
			}
		}
	}
	return nil
}

type ToolDef struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

func toolDef(name, desc string, props map[string]any, required []string) ToolDef {
	if required == nil {
		required = []string{} // "required": null é recusado por provedores estritos
	}
	var t ToolDef
	t.Type = "function"
	t.Function.Name = name
	t.Function.Description = desc
	t.Function.Parameters = map[string]any{
		"type":       "object",
		"properties": props,
		"required":   required,
	}
	return t
}

type chatRequest struct {
	Model           string    `json:"model"`
	Messages        []Message `json:"messages"`
	Tools           []ToolDef `json:"tools,omitempty"`
	MaxTokens       int       `json:"max_tokens,omitempty"`
	ReasoningEffort string    `json:"reasoning_effort,omitempty"`
	Stream          bool      `json:"stream"`
}

// ProviderError é um erro já traduzido pra pessoa: mensagem clara em
// PT-BR + próximo passo. Nunca mostramos o JSON cru do provedor.
// RetryAfter/Status/Detail são internos (cooldown do Infinity v1.2):
// Detail guarda um trecho do corpo só pra classificar o erro (ex.:
// cota diária da Cloudflare), nunca vai pra tela nem pro log do usuário.
type ProviderError struct {
	Kind       string // needs_key | rate_limit | unavailable | network | http
	Msg        string
	RetryAfter time.Duration // do header Retry-After, quando o provedor manda
	Status     int           // HTTP status (0 = nem chegou a responder)
	Detail     string        // trecho interno do corpo do erro (classificação)
}

func (e *ProviderError) Error() string { return e.Msg }

// parseRetryAfter lê o header Retry-After (segundos ou data HTTP).
func parseRetryAfter(v string) time.Duration {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

func friendlyHTTPError(status int, body string, pc ProviderCfg, retryAfter time.Duration) error {
	lower := strings.ToLower(body)
	mk := func(kind, msg string) error {
		return &ProviderError{Kind: kind, Msg: msg, RetryAfter: retryAfter, Status: status, Detail: body}
	}
	switch {
	case status == 401 || status == 403:
		return mk("needs_key", "Esse modelo precisa de uma chave de API (ou a chave salva não foi aceita). Abra Configurações → API Keys, cole sua chave grátis e salve — ou use o Infinity, que já funciona sem chave.")
	case status == 402 || strings.Contains(lower, "free_limit") || strings.Contains(lower, "free limit"):
		return mk("rate_limit", "O modelo grátis sem chave tem limite de ritmo: 1 resposta a cada ~45 segundos (até 100 por dia). Espere um pouquinho e tente de novo — ou conecte sua chave em Configurações → API Keys pra ir mais rápido.")
	case status == 429:
		return mk("rate_limit", "O provedor grátis bateu no limite de uso por agora. Espere um pouco e tente de novo, troque de modelo no seletor, ou conecte sua própria chave em Configurações → API Keys.")
	case status == 404 || strings.Contains(lower, "unavailable") || strings.Contains(lower, "not found"):
		return mk("unavailable", "Esse modelo não está disponível no provedor agora (rotas grátis mudam). Escolha outro no seletor de modelos — o Infinity funciona sem chave.")
	case status >= 500:
		return mk("unavailable", "O provedor está fora do ar ou instável agora. Tente de novo em alguns minutos ou troque de modelo no seletor.")
	default:
		return mk("http", fmt.Sprintf("O provedor recusou o pedido (HTTP %d). Confira o modelo e, se ele pedir chave, conecte em Configurações → API Keys.", status))
	}
}

func chatURL(base string) string {
	base = strings.TrimRight(base, "/")
	// Pollinations: o endpoint OpenAI-compatível já é .../openai (sem
	// /chat/completions). Outros .../openai (Gemini) precisam do caminho.
	if strings.Contains(base, "pollinations") && strings.HasSuffix(base, "/openai") {
		return base
	}
	return base + "/chat/completions"
}

// Chama um provedor compatível com OpenAI (chat/completions) com streaming.
// onToken recebe os pedaços de texto conforme chegam.
func callProvider(pc ProviderCfg, msgs []Message, tools []ToolDef, eff Effort, onToken func(string)) (Message, *UsageInfo, error) {
	if strings.Contains(pc.BaseURL, "pollinations") {
		// Rota anônima: sem streaming e sem reasoning_effort (recusa com 400
		// e cada tentativa consome o limite de ritmo).
		return callProviderOnce(pc, msgs, tools, eff, false, false, onToken)
	}
	msg, usage, err := callProviderOnce(pc, msgs, tools, eff, true, true, onToken)
	if err != nil && strings.Contains(err.Error(), "HTTP 400") {
		msg, usage, err = callProviderOnce(pc, msgs, tools, eff, false, true, onToken)
	}
	if err != nil && strings.Contains(err.Error(), "HTTP 400") {
		msg, usage, err = callProviderOnce(pc, msgs, tools, eff, false, false, onToken)
	}
	return msg, usage, err
}

func callProviderOnce(pc ProviderCfg, msgs []Message, tools []ToolDef, eff Effort, withReasoning, stream bool, onToken func(string)) (Message, *UsageInfo, error) {
	base := strings.TrimRight(pc.BaseURL, "/")
	if base == "" {
		return Message{}, nil, fmt.Errorf("base URL vazia: configure o provedor nas configurações")
	}
	if strings.Contains(base, "{account_id}") {
		// Cloudflare sem Account ID: nem tenta a rede (URL inválida).
		// A integração é embutida (HTTPS direto do app, sem instalar
		// programa nenhum) — só falta colar Account ID + token.
		return Message{}, nil, &ProviderError{Kind: "needs_key", Msg: "Falta o Account ID da Cloudflare. Abra Configurações → API Keys, no Assistente Infinity, e cole Account ID + token — a Cloudflare já vem embutida no FreeCode, não precisa instalar nenhum programa."}
	}
	model := pc.Model
	if model == "" {
		return Message{}, nil, fmt.Errorf("modelo vazio: configure o provedor nas configurações")
	}
	maxTokens := eff.MaxTokens
	if strings.Contains(pc.BaseURL, "pollinations") && maxTokens > 2048 {
		maxTokens = 2048 // rota anônima recusa orçamentos grandes
	}
	reqBody := chatRequest{Model: model, Messages: msgs, Tools: tools, MaxTokens: maxTokens, Stream: stream}
	if withReasoning {
		reqBody.ReasoningEffort = eff.ReasoningEffort
	}
	payload, _ := json.Marshal(reqBody)
	req, err := http.NewRequest("POST", chatURL(base), bytes.NewReader(payload))
	if err != nil {
		return Message{}, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if pc.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+pc.APIKey)
	}
	if pc.GatewayID != "" {
		// AI Gateway da Cloudflare (opcional): roteia pelo gateway pra
		// analytics/cache/rate-limit. Não muda a cota de Neurons.
		req.Header.Set("cf-aig-gateway-id", pc.GatewayID)
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		if strings.Contains(base, "127.0.0.1") || strings.Contains(base, "localhost") {
			return Message{}, nil, &ProviderError{Kind: "network", Msg: "Não consegui falar com o serviço local (" + base + "). Ele está rodando? Abra o FreeLLMAPI/Ollama e tente de novo — ou troque pro modelo Pollinations, que funciona sem instalar nada."}
		}
		return Message{}, nil, &ProviderError{Kind: "network", Msg: "Não consegui falar com o provedor. Confira sua internet e tente de novo; se continuar, troque de modelo no seletor."}
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		return Message{}, nil, friendlyHTTPError(resp.StatusCode, string(body), pc, parseRetryAfter(resp.Header.Get("Retry-After")))
	}
	// Alguns provedores ignoram stream=true e devolvem JSON direto.
	if ct := resp.Header.Get("Content-Type"); strings.Contains(ct, "application/json") {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
		var full struct {
			Choices []struct {
				Message Message `json:"message"`
			} `json:"choices"`
			Usage *struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(body, &full) == nil && len(full.Choices) > 0 {
			m := full.Choices[0].Message
			m.Role = "assistant"
			var usage *UsageInfo
			if full.Usage != nil {
				usage = &UsageInfo{PromptTokens: full.Usage.PromptTokens, CompletionTokens: full.Usage.CompletionTokens}
			}
			if m.Content != "" && onToken != nil {
				onToken(m.Content)
			}
			return m, usage, nil
		}
		return Message{}, nil, &ProviderError{Kind: "unavailable", Msg: "O provedor respondeu num formato inesperado. Tente de novo ou troque de modelo no seletor."}
	}

	out := Message{Role: "assistant"}
	var usage *UsageInfo
	toolByIndex := map[int]*ToolCall{}
	var toolOrder []int

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}
		var chunk struct {
			Usage *struct {
				PromptTokens     int `json:"prompt_tokens"`
				CompletionTokens int `json:"completion_tokens"`
			} `json:"usage"`
			Choices []struct {
				Delta struct {
					Content   string `json:"content"`
					ToolCalls []struct {
						Index    int    `json:"index"`
						ID       string `json:"id"`
						Function struct {
							Name      string `json:"name"`
							Arguments string `json:"arguments"`
						} `json:"function"`
					} `json:"tool_calls"`
				} `json:"delta"`
				Message *Message `json:"message"`
			} `json:"choices"`
		}
		if json.Unmarshal([]byte(data), &chunk) != nil {
			continue
		}
		if chunk.Usage != nil {
			usage = &UsageInfo{PromptTokens: chunk.Usage.PromptTokens, CompletionTokens: chunk.Usage.CompletionTokens}
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		d := chunk.Choices[0].Delta
		if d.Content != "" {
			out.Content += d.Content
			if onToken != nil {
				onToken(d.Content)
			}
		}
		for _, tc := range d.ToolCalls {
			cur, ok := toolByIndex[tc.Index]
			if !ok {
				cur = &ToolCall{Type: "function"}
				toolByIndex[tc.Index] = cur
				toolOrder = append(toolOrder, tc.Index)
			}
			if tc.ID != "" {
				cur.ID = tc.ID
			}
			if tc.Function.Name != "" {
				cur.Function.Name += tc.Function.Name
			}
			cur.Function.Arguments += tc.Function.Arguments
		}
	}
	if err := scanner.Err(); err != nil {
		return Message{}, nil, err
	}
	for _, idx := range toolOrder {
		tc := *toolByIndex[idx]
		if tc.ID == "" {
			tc.ID = fmt.Sprintf("call_%d", idx)
		}
		out.ToolCalls = append(out.ToolCalls, tc)
	}
	return out, usage, nil
}
