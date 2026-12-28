package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

type AgentEvent struct {
	Type     string         `json:"type"`
	Text     string         `json:"text,omitempty"`
	ID       string         `json:"id,omitempty"`
	Kind     string         `json:"kind,omitempty"`
	Title    string         `json:"title,omitempty"`
	Detail   string         `json:"detail,omitempty"`
	Diff     []DiffLine     `json:"diff,omitempty"`
	Path     string         `json:"path,omitempty"`
	Usage    *UsageInfo     `json:"usage,omitempty"`
	Summary  map[string]any `json:"summary,omitempty"`
	Provider string         `json:"provider,omitempty"`
	Model    string         `json:"model,omitempty"`
	// v0.5: equipe de subagentes / Empresa
	RunID     string     `json:"runId,omitempty"`
	AgentID   string     `json:"agentId,omitempty"`
	AgentName string     `json:"agentName,omitempty"`
	Role      string     `json:"role,omitempty"`
	Status    string     `json:"status,omitempty"`
	Agent     *TeamAgent `json:"agent,omitempty"`
	Team      *TeamRun   `json:"team,omitempty"`
}

type agentOptions struct {
	Skill  string
	Images []string
	// v0.5 subagentes: provedor/modelo próprios, papel, ferramentas
	// permitidas, checkpoint compartilhado, pausa/cancelamento da equipe.
	ProviderID   string
	ModelID      string
	SystemExtra  string
	ToolAllow    map[string]bool // nil = todas as do modo
	IsSubagent   bool
	Checkpoint   *checkpointSession
	WriteMu      *sync.Mutex // serializa escrita/edição entre subagentes
	Cancelled    func() bool
	WaitIfPaused func() bool // false = cancelado enquanto pausado
	Team         *teamRunState
	AgentName    string
	Role         string
	// v0.9 Projeto v2: ferramentas extras (chat da equipe) e trava de pasta
	ExtraTools       []ToolDef
	ExtraToolHandler func(name string, args map[string]any) (string, bool)
	RestrictProject  bool // só lê/escreve dentro da própria pasta
	// FileLock (Projeto v2, pasta compartilhada): trava por arquivo
	// durante aprovação+escrita/edição. Nil = comportamento atual.
	FileLock fileLockHook
	// OnFileWritten avisa escrita/edição bem-sucedida (atribuição por
	// modelo na integração). Nil = ninguém é avisado.
	OnFileWritten func(absPath string)
}

// wrapApprover: "Sempre permitir" (Zona de perigo) executa escrita/edição/
// comando/MCP/web direto, sem cartão. Ler fora do projeto continua
// perguntando. "Lembrar aprovações" vale dentro do projeto.
func wrapApprover(cfg *Config, approve Approver) Approver {
	return func(req ApprovalRequest) bool {
		if cfg.AlwaysAllow && req.Kind != "read-outside" && req.Kind != "vault" && req.Kind != "connector" && req.Kind != "database" && req.Kind != "ssh" && req.Kind != "vps" {
			return true
		}
		if req.Inside && cfg.permissionRemembered(req.Kind) {
			return true
		}
		return approve(req)
	}
}

func systemPrompt(cfg *Config, eff Effort, skill string) string {
	langName := map[string]string{"pt": "português brasileiro", "en": "English", "es": "español"}[cfg.Lang]
	if langName == "" {
		langName = "português brasileiro"
	}
	_, rulesText := projectRules(cfg.projectDir())
	return fmt.Sprintf(`Você é o FreeCode %s, um agente de código gratuito que roda no computador do usuário.
Responda em %s.
Pasta do projeto: %s
Você pode listar/ler arquivos, escrever/editar arquivos, rodar comandos, buscar na web (web_search), ler páginas públicas (web_fetch) e abrir o navegador do agente (browser_open).
PESQUISA NA INTERNET — REGRA: quando a pergunta depender de informação atual ou externa (preço, notícia, versão/lançamento, documentação, placar, clima, fato verificável, "qual é o mais novo/melhor agora"), pesquise na internet AUTOMATICAMENTE com web_search (e web_fetch/browser_open pra ler a fonte) antes de responder — não responda de memória o que pode ter mudado. Na resposta, cite as fontes com os links e deixe claro o que veio da web (ex.: "Segundo a fonte X (link)…") versus o que é conhecimento seu. Se a busca falhar ou não confirmar, diga explicitamente que não conseguiu confirmar na internet em vez de inventar. Pra conversa comum e código do projeto, não precisa pesquisar.
Escritas, edições, comandos e ferramentas MCP pedem aprovação do usuário automaticamente — se ele negar, respeite e não insista.
Antes de cada escrita o usuário vê um diff por arquivo; há checkpoint automático e ele pode desfazer com /undo.
Nunca invente conteúdo de arquivo: leia antes de editar. Mostre código em blocos markdown.
Modo de esforço atual: %s. %s
Modo de trabalho: %s.
%s%s%s`, Version, langName, cfg.projectDir(), eff.ID, eff.Instruction, cfg.Mode, modeInstruction(cfg.Mode), rulesText, skillPrompt(skill))
}

type providerCand struct {
	ID string
	PC ProviderCfg
}

// providerCandidates: atual + ordem de fallback (só configurados de verdade).
func providerCandidates(cfg *Config) []providerCand {
	return providerCandidatesFor(cfg, cfg.Provider, "")
}

// providerCandidatesFor: começa no provedor/modelo pedidos (subagente) e
// segue a fila de fallback. Modelo pedido entra mesmo se o provedor não
// estiver "conectado" no seletor (Free-Models prontos não precisam).
//
// v1.2: se o pedido é o Infinity (provedor pseudo "infinity"), a fila é
// a rotação model-level de infinityCandidates. Modelo específico mantém
// o comportamento de sempre, mas provedor em cooldown vai pro fim da
// fila quando há alternativa (applyCooldownOrder).
func providerCandidatesFor(cfg *Config, startID, startModel string) []providerCand {
	if startID == infinityProviderID || (startID == "" && cfg.Provider == infinityProviderID) {
		return infinityCandidates(cfg)
	}
	var out []providerCand
	seen := map[string]bool{}
	add := func(id string) {
		if seen[id] || id == infinityProviderID {
			return
		}
		pc, ok := cfg.Providers[id]
		if !ok {
			return
		}
		pc = resolvedProviderCfg(cfg, id, pc)
		if !providerUsable(cfg, id, pc) {
			return
		}
		seen[id] = true
		out = append(out, providerCand{id, pc})
	}
	if startID != "" {
		pc := resolvedProviderCfg(cfg, startID, cfg.Providers[startID])
		if startModel != "" {
			pc.Model = startModel
		}
		if providerUsable(cfg, startID, pc) {
			seen[startID] = true
			out = append(out, providerCand{startID, pc})
		}
	}
	add(cfg.Provider)
	if cfg.FallbackEnabled == nil || *cfg.FallbackEnabled {
		for _, id := range cfg.FallbackOrder {
			add(id)
		}
	}
	return applyCooldownOrder(out)
}

func isFallbackWorthy(err error) bool {
	if pe, ok := err.(*ProviderError); ok {
		switch pe.Kind {
		case "rate_limit", "unavailable", "network", "needs_key":
			return true
		}
	}
	return false
}

func shortErr(err error) string {
	if pe, ok := err.(*ProviderError); ok {
		switch pe.Kind {
		case "rate_limit":
			return "limite de uso"
		case "unavailable":
			return "modelo indisponível"
		case "network":
			return "sem conexão com o serviço"
		case "needs_key":
			return "precisa de chave"
		}
	}
	return "erro do provedor"
}

func msgsText(msgs []Message) string {
	var b strings.Builder
	for _, m := range msgs {
		b.WriteString(m.Content)
	}
	return b.String()
}

func runAgent(cfgIn *Config, history []Message, userText string, opts agentOptions, approve Approver, emit func(AgentEvent)) (string, []Message, error) {
	// Cópia local: subagentes rodam em paralelo sem brigar pelo cfg global.
	cfg := cfgIn.clone()
	if opts.ProviderID != "" {
		cfg.Provider = opts.ProviderID
		if opts.ModelID != "" {
			pc := cfg.Providers[cfg.Provider]
			if pc.BaseURL == "" {
				pc.BaseURL = presetByID(cfg.Provider).BaseURL
			}
			pc.Model = opts.ModelID
			cfg.Providers[cfg.Provider] = pc
		}
	}
	eff := effortByID(cfg.Effort)
	approve = wrapApprover(cfg, approve)
	checkpoint := opts.Checkpoint
	if checkpoint == nil {
		checkpoint = &checkpointSession{}
	}
	env := &toolEnv{cfg: cfg, approve: approve, emit: emit, checkpoint: checkpoint, project: cfg.projectDir(), writeMu: opts.WriteMu, agentName: opts.AgentName, role: opts.Role, restrict: opts.RestrictProject, fileLock: opts.FileLock, onFileWritten: opts.OnFileWritten}
	mcpDefs, mcpByName := mcpToolDefs(cfg)
	tools := append(builtinToolDefs(), webToolDefs()...)
	tools = append(tools, memoryToolDefs()...)
	tools = append(tools, connectorToolDefs()...)
	tools = append(tools, opts.ExtraTools...)
	tools = append(tools, vaultToolDefs()...)
	tools = append(tools, mcpDefs...)
	if cfg.Mode != "plan" {
		tools = append(tools, githubToolDef(), browserToolDef(), specToolDef(), visualToolDef())
		if !opts.IsSubagent {
			tools = append(tools, spawnSubagentsToolDef())
		}
	}
	if opts.ToolAllow != nil {
		var filtered []ToolDef
		for _, td := range tools {
			if opts.ToolAllow[td.Function.Name] {
				filtered = append(filtered, td)
			}
		}
		tools = filtered
		for name := range mcpByName {
			if !opts.ToolAllow[name] {
				delete(mcpByName, name)
			}
		}
	}
	specLocked := cfg.Mode == "spec" && !loadSpec(cfg).Approved
	if cfg.Mode == "plan" || specLocked {
		// Plan (e Spec ainda não aprovada): nem enxerga escrita.
		// Sempre permitir NÃO muda isso.
		var ro []ToolDef
		for _, td := range append(builtinToolDefs(), webToolDefs()...) {
			switch td.Function.Name {
			case "list_files", "read_file", "web_search", "web_fetch", "memory_search":
				ro = append(ro, td)
			}
		}
		tools = ro
		mcpByName = map[string]*mcpClient{}
	}
	if historyChars(history) > 28000 && len(history) > 8 {
		if compacted, ok := compactHistory(history); ok {
			history = compacted
			emit(AgentEvent{Type: "info", Text: "Conversa longa compactada automaticamente (resumo guardado, últimas mensagens na íntegra). Use /compact pra compactar quando quiser."})
		}
	}
	sysPrompt := systemPrompt(cfg, eff, opts.Skill)
	sysPrompt += assistantPrompt(cfg)
	sysPrompt += specPromptContext(cfg)
	sysPrompt += memoryContext(cfg, userText)
	if mi := modeInstructionV07(currentPowerMode()); mi != "" {
		sysPrompt += "\n" + mi
	}
	sysPrompt += "\nConectores: use connector_list pra ver o que está conectado (Gmail, Drive, Notion, Telegram etc. em Configurações → Conectores), connector_read pra ler e connector_act pra agir (agir pede aprovação e permissão ler-e-agir). Cofre: vault_list/vault_use — o segredo nunca é mostrado a você."
	if !opts.IsSubagent && cfg.Mode != "plan" {
		sysPrompt += "\nVocê pode disparar subagentes em paralelo com a ferramenta spawn_subagents quando a tarefa tiver partes independentes (pesquisar, codificar, revisar, testar, documentar). Delegue de verdade: cada subagente roda em paralelo com contexto próprio e devolve só o resumo, sem poluir esta conversa. Cada subagente tem papel e modelo próprios; escrita/comando continuam pedindo aprovação. Você também pode usar github_action (criar repo, commit, branch, push, PR) — sempre com aprovação do usuário."
	}
	if opts.SystemExtra != "" {
		sysPrompt += "\n" + opts.SystemExtra
	}
	msgs := []Message{{Role: "system", Content: sysPrompt}}
	msgs = append(msgs, history...)
	msgs = append(msgs, Message{Role: "user", Content: userText, Images: opts.Images})
	infinityMode := cfg.Provider == infinityProviderID
	if len(providerCandidatesFor(cfg, opts.ProviderID, opts.ModelID)) == 0 {
		return "", history, &ProviderError{Kind: "needs_key", Msg: "Nenhum provedor configurado. Abra Configurações → API Keys — ou use o Infinity, que funciona sem chave."}
	}
	for round := 0; round < eff.MaxRounds; round++ {
		if opts.WaitIfPaused != nil && !opts.WaitIfPaused() {
			return "", history, fmt.Errorf("cancelado pelo usuário")
		}
		if opts.Cancelled != nil && opts.Cancelled() {
			return "", history, fmt.Errorf("cancelado pelo usuário")
		}
		// Fila recalculada a cada volta: quem falhou entrou em cooldown
		// (infinity.json) e sai da frente; quem voltou do cooldown
		// reentra sozinho.
		candidates := providerCandidatesFor(cfg, opts.ProviderID, opts.ModelID)
		var reply Message
		var lastErr error
		answered := false
		for ci, cand := range candidates {
			msg, usage, err := callProvider(cand.PC, msgs, tools, eff, func(tok string) {
				emit(AgentEvent{Type: "token", Text: tok})
			})
			if err != nil {
				lastErr = err
				recordInfinityFailure(cand.ID, err)
				if isFallbackWorthy(err) && ci < len(candidates)-1 {
					next := candidates[ci+1]
					if infinityMode {
						emit(AgentEvent{Type: "info", Text: fmt.Sprintf("Infinity: %s falhou (%s) e entrou em cooldown. Trocando pra %s (%s)…", presetByID(cand.ID).Name, shortErr(err), presetByID(next.ID).Name, next.PC.Model)})
					} else {
						emit(AgentEvent{Type: "info", Text: fmt.Sprintf("O provedor %s falhou (%s). Tentando o próximo da fila de fallback: %s (%s)…", presetByID(cand.ID).Name, shortErr(err), presetByID(next.ID).Name, next.PC.Model)})
					}
					continue
				}
				break
			}
			reply = msg
			answered = true
			u := UsageInfo{Provider: cand.ID, Model: cand.PC.Model}
			if usage != nil && (usage.PromptTokens > 0 || usage.CompletionTokens > 0) {
				u.PromptTokens = usage.PromptTokens
				u.CompletionTokens = usage.CompletionTokens
			} else {
				u.Estimated = true
				u.PromptTokens = estimateTokens(msgsText(msgs))
				u.CompletionTokens = estimateTokens(reply.Content)
			}
			recordInfinitySuccess(cand.ID, u.PromptTokens+u.CompletionTokens)
			summary := recordUsage(cand.ID, u)
			emit(AgentEvent{Type: "usage", Usage: &u, Summary: summary, Provider: cand.ID, Model: cand.PC.Model})
			if ci > 0 {
				if infinityMode {
					emit(AgentEvent{Type: "info", Text: fmt.Sprintf("Infinity: quem respondeu foi %s (%s).", presetByID(cand.ID).Name, cand.PC.Model)})
				} else {
					emit(AgentEvent{Type: "info", Text: fmt.Sprintf("Quem respondeu foi %s (%s), pelo fallback automático.", presetByID(cand.ID).Name, cand.PC.Model)})
				}
			}
			break
		}
		if !answered {
			return "", history, lastErr
		}
		msgs = append(msgs, reply)
		if len(reply.ToolCalls) == 0 {
			if cfg.Mode == "plan" {
				emit(AgentEvent{Type: "plan", Text: reply.Content})
			}
			emit(AgentEvent{Type: "done", Text: reply.Content})
			return reply.Content, msgs[1:], nil
		}
		for _, tc := range reply.ToolCalls {
			emit(AgentEvent{Type: "tool", Text: tc.Function.Name})
			var args map[string]any
			_ = json.Unmarshal([]byte(tc.Function.Arguments), &args)
			if args == nil {
				args = map[string]any{}
			}
			var result string
			readOnly := tc.Function.Name == "list_files" || tc.Function.Name == "read_file" || tc.Function.Name == "web_search" || tc.Function.Name == "web_fetch" || tc.Function.Name == "memory_search"
			if (cfg.Mode == "plan" || specLocked) && !readOnly {
				result = "Modo Plan/Spec ativo: somente leitura. Não escreva arquivos nem rode comandos; apresente o plano pro usuário aprovar e trocar pro modo Build."
			} else if opts.ExtraToolHandler != nil {
				if r, handled := opts.ExtraToolHandler(tc.Function.Name, args); handled {
					result = r
				} else if tc.Function.Name == "spawn_subagents" && !opts.IsSubagent {
					result = runSpawnSubagentsTool(cfg, args, approve, emit, opts)
				} else if tc.Function.Name == "memory_search" || tc.Function.Name == "memory_add" {
					result = runMemoryTool(cfg, tc.Function.Name, args)
				} else if tc.Function.Name == "connector_list" || tc.Function.Name == "connector_read" || tc.Function.Name == "connector_act" {
					result = runConnectorTool(tc.Function.Name, args, env)
				} else if tc.Function.Name == "vault_list" || tc.Function.Name == "vault_use" {
					result = runVaultTool(tc.Function.Name, args, env)
				} else if tc.Function.Name == "browser_open" {
					result = runBrowserTool(cfg, args, approve)
				} else if tc.Function.Name == "github_action" {
					result = runGitHubTool(cfg, args, approve)
				} else if tc.Function.Name == "spec_check" {
					result = runSpecTool(cfg, args)
				} else if tc.Function.Name == "visual_test" {
					result = runVisualTool(cfg, args)
				} else if client, ok := mcpByName[tc.Function.Name]; ok {
					toolName := strings.TrimPrefix(tc.Function.Name, "mcp__"+client.cfg.Name+"__")
					argsJSON, _ := json.MarshalIndent(args, "", "  ")
					if approve(ApprovalRequest{Kind: "mcp", Title: "Ferramenta MCP " + tc.Function.Name, Detail: string(argsJSON), Inside: true, AgentName: opts.AgentName, Role: opts.Role}) {
						result = client.callTool(toolName, args)
					} else {
						result = "Usuário NEGOU a ferramenta MCP. Não tente de novo sem ele pedir."
					}
				} else if tc.Function.Name == "web_search" || tc.Function.Name == "web_fetch" {
					result = runWebTool(tc.Function.Name, args, env)
				} else {
					result = runBuiltinTool(tc.Function.Name, args, env)
				}
			} else if tc.Function.Name == "spawn_subagents" && !opts.IsSubagent {
				result = runSpawnSubagentsTool(cfg, args, approve, emit, opts)
			} else if tc.Function.Name == "memory_search" || tc.Function.Name == "memory_add" {
				result = runMemoryTool(cfg, tc.Function.Name, args)
			} else if tc.Function.Name == "connector_list" || tc.Function.Name == "connector_read" || tc.Function.Name == "connector_act" {
				result = runConnectorTool(tc.Function.Name, args, env)
			} else if tc.Function.Name == "vault_list" || tc.Function.Name == "vault_use" {
				result = runVaultTool(tc.Function.Name, args, env)
			} else if tc.Function.Name == "browser_open" {
				result = runBrowserTool(cfg, args, approve)
			} else if tc.Function.Name == "github_action" {
				result = runGitHubTool(cfg, args, approve)
			} else if tc.Function.Name == "spec_check" {
				result = runSpecTool(cfg, args)
			} else if tc.Function.Name == "visual_test" {
				result = runVisualTool(cfg, args)
			} else if client, ok := mcpByName[tc.Function.Name]; ok {
				toolName := strings.TrimPrefix(tc.Function.Name, "mcp__"+client.cfg.Name+"__")
				argsJSON, _ := json.MarshalIndent(args, "", "  ")
				if approve(ApprovalRequest{Kind: "mcp", Title: "Ferramenta MCP " + tc.Function.Name, Detail: string(argsJSON), Inside: true, AgentName: opts.AgentName, Role: opts.Role}) {
					result = client.callTool(toolName, args)
				} else {
					result = "Usuário NEGOU a ferramenta MCP. Não tente de novo sem ele pedir."
				}
			} else if tc.Function.Name == "web_search" || tc.Function.Name == "web_fetch" {
				result = runWebTool(tc.Function.Name, args, env)
			} else {
				result = runBuiltinTool(tc.Function.Name, args, env)
			}
			if tc.Function.Name == "web_search" || tc.Function.Name == "web_fetch" || tc.Function.Name == "browser_open" {
				emit(AgentEvent{Type: "info", Text: webResearchNote(tc.Function.Name, result)})
			}
			msgs = append(msgs, Message{Role: "tool", ToolCallID: tc.ID, Name: tc.Function.Name, Content: result})
		}
	}
	final := "Cheguei no limite de voltas do modo " + eff.ID + ". Aumente o esforço ou peça pra continuar."
	emit(AgentEvent{Type: "done", Text: final})
	return final, msgs[1:], nil
}

func modeInstruction(mode string) string {
	if mode == "spec" {
		return "MODO SPEC: primeiro a spec (SPEC.md) aprovada seção por seção, só depois código. Sem spec aprovada por completo, você só lê e ajuda a refinar a spec. Com spec aprovada, codifique seguindo ela, marque o checklist com spec_check e peça aprovação antes de qualquer desvio."
	}
	if mode == "plan" {
		return "MODO PLAN ATIVO — REGRA DURA: você NÃO executa nada. Nada de escrever/editar arquivos, rodar comandos ou chamar ferramentas MCP. Você pode apenas listar e ler arquivos do projeto e consultar a web pra entender o contexto.\nSua entrega é um PLANO numerado e claro, neste formato:\n1. Passo — o que fazer (arquivo/comando previsto)\n2. ...\nTermine o plano com a frase: \"Quando quiser que eu execute, digite /start (ou clique em Começar).\"\nNão peça aprovação de escrita agora; o plano é só o plano."
	}
	return "MODO BUILD: pode criar/editar código e rodar comandos; escritas, comandos e MCP pedem aprovação do usuário automaticamente (a menos que ele tenha ligado o modo Sempre permitir)."
}
