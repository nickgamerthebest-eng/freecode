package main

import (
	"encoding/json"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"sync"
)

const Version = "v1.2.0-beta"

type ProviderCfg struct {
	BaseURL string `json:"baseURL"`
	APIKey  string `json:"apiKey,omitempty"`
	Model   string `json:"model"`
	// v1.2: AI Gateway da Cloudflare (opcional). Quando setado, o pedido
	// leva o header cf-aig-gateway-id. Não é segredo, mas só volta pra UI
	// no painel Infinity (gatewayId).
	GatewayID string `json:"gatewayId,omitempty"`
	// Connected: usuário conectou este provedor em Configurações → API Keys.
	// Só provedor conectado aparece no seletor (além dos Free-Models).
	Connected bool `json:"connected,omitempty"`
}

type MCPServerCfg struct {
	Name    string   `json:"name"`
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	// v1.1: loja de MCPs. Env pode guardar segredo (token/chave): fica só
	// no config local 0600 e NUNCA volta pra UI (só os nomes, envKeys).
	Env       map[string]string `json:"env,omitempty"`
	Disabled  bool              `json:"disabled,omitempty"`  // desligado: não sobe nem entra no agente
	CatalogID string            `json:"catalogId,omitempty"` // id na loja (vazio = manual/importado)
	Approved  bool              `json:"approved,omitempty"`  // usuário viu o comando exato e aprovou
}

type Config struct {
	SetupDone  bool                   `json:"setupDone"`
	Lang       string                 `json:"lang"`
	Provider   string                 `json:"provider"`
	Providers  map[string]ProviderCfg `json:"providers"`
	Effort     string                 `json:"effort"`
	Mode       string                 `json:"mode"`              // build | plan
	Recents    []string               `json:"recents,omitempty"` // "provedor/modelo" recentes
	VoiceOut   bool                   `json:"voiceOut"`
	VoiceRate  float64                `json:"voiceRate,omitempty"`
	Animations *bool                  `json:"animations,omitempty"`
	// Padrões aplicados ao abrir / nova conversa
	DefaultProvider string `json:"defaultProvider,omitempty"`
	DefaultModel    string `json:"defaultModel,omitempty"`
	DefaultEffort   string `json:"defaultEffort,omitempty"`
	// Permissões lembradas por tipo de ação dentro do projeto:
	// "ask" (perguntar sempre) ou "remember" (não perguntar de novo)
	Permissions map[string]string `json:"permissions,omitempty"`
	ProjectDir  string            `json:"projectDir,omitempty"`
	MCPServers  []MCPServerCfg    `json:"mcpServers,omitempty"`
	// v0.4
	AlwaysAllow     bool     `json:"alwaysAllow,omitempty"` // Zona de perigo: sem cartões de aprovação
	FallbackEnabled *bool    `json:"fallbackEnabled,omitempty"`
	FallbackOrder   []string `json:"fallbackOrder,omitempty"` // ids de provedores, em ordem
	ActiveSkill     string   `json:"activeSkill,omitempty"`
	UpdateURL       string   `json:"updateURL,omitempty"`
	RemoteEnabled   bool     `json:"remoteEnabled,omitempty"`
	// v0.5: subagentes + GitHub
	AgentParallel int    `json:"agentParallel,omitempty"` // subagentes ao mesmo tempo (1-5)
	GitHubToken   string `json:"githubToken,omitempty"`   // só local, 0600, nunca devolvido à UI
	GitHubUser    string `json:"githubUser,omitempty"`
	GitHubAPIBase string `json:"githubApiBase,omitempty"` // testes/mock; vazio = api.github.com
	// v0.7: conta local + daemon em segundo plano
	AutoLockMinutes     int  `json:"autoLockMinutes,omitempty"`     // 0 = bloqueio automático desligado
	BackgroundEnabled   bool `json:"backgroundEnabled,omitempty"`   // daemon ligado
	BackgroundAutostart bool `json:"backgroundAutostart,omitempty"` // daemon sobe com o sistema
	DaemonPort          int  `json:"daemonPort,omitempty"`          // 0 = padrão 3849
	DaemonMaxConcurrent int  `json:"daemonMaxConcurrent,omitempty"` // 0 = padrão 2
	// v0.9: login com Google (OAuth 2.0 + PKCE, loopback). Client ID é
	// do próprio usuário (Google Cloud Console, grátis); nenhum segredo
	// nosso embutido. ClientSecret opcional (app desktop), só local 0600,
	// nunca devolvido à UI/modelo/log.
	GoogleClientID     string `json:"googleClientId,omitempty"`
	GoogleClientSecret string `json:"googleClientSecret,omitempty"`
	GoogleOAuthBase    string `json:"googleOAuthBase,omitempty"` // testes/mock; vazio = Google de verdade
	// v1.0: publicar em 1 clique (tokens só locais, nunca devolvidos à UI)
	PublishVercelToken  string `json:"publishVercelToken,omitempty"`
	PublishNetlifyToken string `json:"publishNetlifyToken,omitempty"`
	PublishVercelBase   string `json:"publishVercelBase,omitempty"`  // testes/mock
	PublishNetlifyBase  string `json:"publishNetlifyBase,omitempty"` // testes/mock
	// v1.1: escolha de MCPs da primeira instalação já feita? Reset de
	// fábrica apaga o config inteiro, então volta a perguntar.
	MCPSetupDone bool `json:"mcpSetupDone,omitempty"`
	// v1.2 Infinity: Cloudflare de primeira classe. Account ID monta a
	// BaseURL efetiva (sem editar {account_id} na mão); Gateway ID é
	// opcional (AI Gateway). Token continua em Providers["cloudflare"].
	// Account ID nunca volta inteiro pra UI (só mascarado).
	CloudflareAccountID string `json:"cloudflareAccountId,omitempty"`
	CloudflareGatewayID string `json:"cloudflareGatewayId,omitempty"`

	mu sync.Mutex `json:"-"`
}

type Preset struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	BaseURL  string `json:"baseURL"`
	Model    string `json:"model"`
	NeedKey  bool   `json:"needKey"`
	KeyURL   string `json:"keyURL,omitempty"`   // onde pegar a chave grátis
	KeyLabel string `json:"keyLabel,omitempty"` // texto do link
}

var Presets = []Preset{
	// v1.2: provedor pseudo — não tem endpoint próprio; o Infinity soma
	// as fontes grátis (chaves conectadas primeiro, depois os 25 modelos
	// sem chave) e troca sozinho quando uma bate no limite/cooldown.
	{"infinity", "Infinity (automático)", "Soma as cotas grátis: suas chaves conectadas primeiro, depois 25 modelos sem chave; troca sozinho no limite. Não é ilimitado de verdade — cada fonte tem cota e reset.", "", "infinity-auto", false, "", ""},
	{"pollinations", "Pollinations (grátis, sem chave)", "Pronto pra usar sem chave nem cadastro — limite de 1 resposta a cada ~45s e 100/dia por rede", "https://text.pollinations.ai/openai", "openai", false, "https://enter.pollinations.ai", "Pollinations: chave opcional (mais limite)"},
	{"kilo", "Kilo Gateway (grátis, sem chave)", "Modelos :free sem chave nem cadastro — limite anônimo de 200 pedidos/h por rede", "https://ai-gateway.kilo.ai/api/v1", "kilo-auto/free", false, "", ""},
	{"ovh", "OVHcloud (grátis, sem chave)", "Catálogo anônimo sem chave (Europa) — limite de 2 pedidos/min por modelo", "https://oai.endpoints.kepler.ai.cloud.ovh.net/v1", "Qwen3.8-27B", false, "", ""},
	{"openrouter", "OpenRouter (grátis)", "13 modelos :free — precisa de chave grátis do OpenRouter (20/min, 50/dia no free)", "https://openrouter.ai/api/v1", "openrouter/free", true, "https://openrouter.ai/keys", "Pegar chave grátis do OpenRouter"},
	{"groq", "Groq (grátis)", "GPT-OSS e Qwen3.8 em velocidade extrema — chave grátis, sem cartão", "https://api.groq.com/openai/v1", "openai/gpt-oss-120b", true, "https://console.groq.com/keys", "Pegar chave grátis do Groq"},
	{"gemini", "Google Gemini (grátis)", "Gemini 4/3.x Flash e Gemma 4 no free tier — chave grátis do AI Studio, sem cartão", "https://generativelanguage.googleapis.com/v1beta/openai", "gemini-3.8-flash", true, "https://aistudio.google.com/apikey", "Pegar chave grátis do Gemini"},
	{"nvidia", "NVIDIA Build (grátis)", "Nemotron, GLM, Kimi e mais nos endpoints free — chave grátis, sem cartão", "https://integrate.api.nvidia.com/v1", "nvidia/nemotron-3.5-lightning-30b-a3b", true, "https://build.nvidia.com", "Pegar chave grátis da NVIDIA"},
	{"cohere", "Cohere (grátis)", "North Mini Code e Command — chave trial grátis, 1.000 chamadas/mês, sem cartão", "https://api.cohere.com/compatibility/v1", "north-mini-code-1.0", true, "https://dashboard.cohere.com/api-keys", "Pegar chave trial grátis da Cohere"},
	{"cloudflare", "Cloudflare Workers AI (grátis)", "10.000 Neurons grátis/dia somando todos os modelos, reset 00:00 UTC — no plano Free, acima disso o pedido falha (não cobra). Cole o token + Account ID no painel Infinity; não é ilimitado.", "https://api.cloudflare.com/client/v4/accounts/{account_id}/ai/v1", "@cf/openai/gpt-oss-20b", true, "https://dash.cloudflare.com", "Criar token grátis na Cloudflare (AI → Workers AI)"},
	{"sambanova", "SambaNova (grátis)", "GPT-OSS 120B e Gemma 4 — chave grátis, sem cartão (20 pedidos/dia)", "https://api.sambanova.ai/v1", "gpt-oss-120b", true, "https://cloud.sambanova.ai", "Pegar chave grátis da SambaNova"},
	{"zai", "Z.AI GLM (grátis)", "GLM Flash a US$ 0 — chave grátis, sem cartão", "https://api.z.ai/api/paas/v4", "glm-4.7-flash", true, "https://z.ai/manage-apikey/apikey-list", "Pegar chave grátis da Z.AI"},
	// Cerebras NÃO tem free permanente: trial de US$ 5 por 30 dias depois
	// de cadastrar método de pagamento. Entra rotulado trial/com cartão,
	// fora da promessa de grátis permanente (só roda no Infinity se o
	// usuário conectar por vontade própria).
	{"cerebras", "Cerebras (trial com cartão)", "NÃO é grátis permanente: trial de US$ 5 por 30 dias, exige método de pagamento. Velocidade extrema enquanto durar o trial.", "https://api.cerebras.ai/v1", "gpt-oss-120b", true, "https://cloud.cerebras.ai", "Criar conta trial na Cerebras (pede cartão)"},
	{"freellmapi", "FreeLLMAPI local", "Gateway local somando provedores grátis (127.0.0.1:31415)", "http://127.0.0.1:31415/v1", "auto", false, "", ""},
	{"ollama", "Ollama local", "IA rodando no seu PC, sem internet e sem cota (127.0.0.1:11434)", "http://127.0.0.1:11434/v1", "llama3.2", false, "", ""},
	{"custom", "Personalizado (sua chave)", "Qualquer API compatível com OpenAI: sua base URL, chave e modelo", "", "", false, "", ""},
}

func presetByID(id string) Preset {
	for _, p := range Presets {
		if p.ID == id {
			return p
		}
	}
	return Presets[0]
}

func homeDir() string {
	if h := os.Getenv("FREECODE_HOME"); h != "" {
		return h
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".freecode")
}

func configPath() string { return filepath.Join(homeDir(), "config.json") }

func defaultConfig() *Config {
	// v1.2: usuário NOVO (sem config salva) começa no Infinity, que já
	// funciona sem chave com os 25 modelos prontos. Quem já tem config
	// salva mantém o provedor/modelo que escolheu — loadConfig nunca
	// força a troca (ver migração lá).
	c := &Config{
		Lang:      "pt",
		Provider:  "infinity",
		Providers: map[string]ProviderCfg{},
		Effort:    "medium",
		Mode:      "build",
		Recents:   []string{"infinity/infinity-auto"},
	}
	c.VoiceRate = 1
	anim := true
	c.Animations = &anim
	c.AgentParallel = 3
	c.DefaultProvider = "infinity"
	c.DefaultModel = "infinity-auto"
	c.DefaultEffort = "medium"
	c.Permissions = map[string]string{"write": "ask", "edit": "ask", "command": "ask", "mcp": "ask", "read-outside": "ask", "web": "remember"}
	fb := true
	c.FallbackEnabled = &fb
	// "infinity" não entra na fila: ele É a fila (rotação própria em v12.go).
	c.FallbackOrder = []string{"pollinations", "kilo", "ovh", "openrouter", "groq", "gemini", "nvidia", "cohere", "zai", "cloudflare", "sambanova", "cerebras", "freellmapi", "ollama", "custom"}
	for _, p := range Presets {
		c.Providers[p.ID] = ProviderCfg{BaseURL: p.BaseURL, Model: p.Model}
	}
	if d := os.Getenv("FREECODE_PROJECT"); d != "" {
		c.ProjectDir = d
	}
	return c
}

func loadConfig() *Config {
	c := defaultConfig()
	data, err := os.ReadFile(configPath())
	if err != nil {
		return c
	}
	var saved Config
	if json.Unmarshal(data, &saved) != nil {
		return c
	}
	// Mescla sobre os padrões (presets novos aparecem sem apagar chaves salvas)
	if saved.Lang != "" {
		c.Lang = saved.Lang
	}
	if saved.Provider != "" {
		// v1.2: quem já usava o FreeCode mantém o modelo salvo; Infinity
		// é o padrão só de instalação nova (defaultConfig).
		c.Provider = saved.Provider
	} else if len(saved.Recents) > 0 {
		// Config antiga sem provider mas com recentes: respeita o último
		// modelo usado em vez de cair no Infinity.
		if i := strings.Index(saved.Recents[0], "/"); i > 0 {
			c.Provider = saved.Recents[0][:i]
		}
	}
	if saved.Effort != "" {
		c.Effort = saved.Effort
	}
	if saved.Mode != "" {
		c.Mode = saved.Mode
	}
	if len(saved.Recents) > 0 {
		c.Recents = saved.Recents
	}
	c.SetupDone = saved.SetupDone
	c.VoiceOut = saved.VoiceOut
	if saved.VoiceRate > 0 {
		c.VoiceRate = saved.VoiceRate
	}
	if saved.Animations != nil {
		c.Animations = saved.Animations
	}
	if saved.DefaultProvider != "" {
		c.DefaultProvider = saved.DefaultProvider
	} else if saved.Provider != "" {
		c.DefaultProvider = saved.Provider // idem: não força Infinity
	}
	if saved.DefaultModel != "" {
		c.DefaultModel = saved.DefaultModel
	}
	if saved.DefaultEffort != "" {
		c.DefaultEffort = saved.DefaultEffort
	}
	for k, v := range saved.Permissions {
		c.Permissions[k] = v
	}
	c.MCPServers = saved.MCPServers
	if saved.ProjectDir != "" {
		c.ProjectDir = saved.ProjectDir
	}
	for id, pc := range saved.Providers {
		if pc.BaseURL == "" {
			pc.BaseURL = presetByID(id).BaseURL
		}
		if pc.Model == "" {
			pc.Model = presetByID(id).Model
		}
		c.Providers[id] = pc
	}
	c.AlwaysAllow = saved.AlwaysAllow
	if saved.FallbackEnabled != nil {
		c.FallbackEnabled = saved.FallbackEnabled
	}
	if len(saved.FallbackOrder) > 0 {
		c.FallbackOrder = nil
		for _, id := range saved.FallbackOrder {
			if id != "infinity" { // pseudo-provedor não entra na fila
				c.FallbackOrder = append(c.FallbackOrder, id)
			}
		}
		for _, p := range Presets {
			if p.ID == "infinity" {
				continue
			}
			found := false
			for _, id := range c.FallbackOrder {
				if id == p.ID {
					found = true
				}
			}
			if !found {
				c.FallbackOrder = append(c.FallbackOrder, p.ID)
			}
		}
	}
	c.ActiveSkill = saved.ActiveSkill
	c.UpdateURL = saved.UpdateURL
	c.RemoteEnabled = saved.RemoteEnabled
	if saved.AgentParallel >= 1 && saved.AgentParallel <= 5 {
		c.AgentParallel = saved.AgentParallel
	}
	c.GitHubToken = saved.GitHubToken
	c.GitHubUser = saved.GitHubUser
	c.GitHubAPIBase = saved.GitHubAPIBase
	c.AutoLockMinutes = saved.AutoLockMinutes
	c.BackgroundEnabled = saved.BackgroundEnabled
	c.BackgroundAutostart = saved.BackgroundAutostart
	c.DaemonPort = saved.DaemonPort
	c.DaemonMaxConcurrent = saved.DaemonMaxConcurrent
	c.GoogleClientID = saved.GoogleClientID
	c.GoogleClientSecret = saved.GoogleClientSecret
	c.GoogleOAuthBase = saved.GoogleOAuthBase
	c.PublishVercelToken = saved.PublishVercelToken
	c.PublishNetlifyToken = saved.PublishNetlifyToken
	c.PublishVercelBase = saved.PublishVercelBase
	c.PublishNetlifyBase = saved.PublishNetlifyBase
	c.MCPSetupDone = saved.MCPSetupDone
	c.CloudflareAccountID = saved.CloudflareAccountID
	c.CloudflareGatewayID = saved.CloudflareGatewayID
	// Migração v1.2 Cloudflare: quem já tinha colado o Account ID na mão
	// na BaseURL (.../accounts/<id>/ai/v1) ganha o campo próprio e a
	// BaseURL efetiva montada dele, sem precisar reconfigurar.
	if pc, ok := c.Providers["cloudflare"]; ok {
		if c.CloudflareAccountID == "" {
			if id := cloudflareAccountFromURL(pc.BaseURL); id != "" {
				c.CloudflareAccountID = id
			}
		}
		if c.CloudflareGatewayID == "" && pc.GatewayID != "" {
			c.CloudflareGatewayID = pc.GatewayID
		}
		c.Providers["cloudflare"] = resolvedProviderCfg(c, "cloudflare", pc)
	}
	if d := os.Getenv("FREECODE_PROJECT"); d != "" {
		c.ProjectDir = d
	}
	// Migração v0.4.3: local/custom já em uso (atual ou recente) continua
	// visível no seletor; provedor com chave também (hasKey).
	for _, id := range []string{"ollama", "freellmapi", "custom"} {
		pc := c.Providers[id]
		if c.Provider == id {
			pc.Connected = true
		}
		for _, r := range c.Recents {
			if len(r) > len(id) && r[:len(id)+1] == id+"/" {
				pc.Connected = true
			}
		}
		if id == "custom" && pc.BaseURL != "" && pc.Model != "" {
			pc.Connected = true
		}
		c.Providers[id] = pc
	}
	// Migração v0.2 -> v0.3: quem ficou no OpenRouter sem chave tomava 401.
	// Se não há chave salva, o padrão passa a ser o modelo grátis sem chave.
	if c.Provider == "openrouter" && c.Providers["openrouter"].APIKey == "" {
		c.Provider = "pollinations"
	}
	return c
}

func (c *Config) save() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := os.MkdirAll(homeDir(), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// 0600: a chave de API fica só pro dono do arquivo
	return os.WriteFile(configPath(), data, 0o600)
}

func (c *Config) activeProvider() ProviderCfg {
	if pc, ok := c.Providers[c.Provider]; ok {
		return pc
	}
	p := presetByID(c.Provider)
	return ProviderCfg{BaseURL: p.BaseURL, Model: p.Model}
}

func (c *Config) projectDir() string {
	if c.ProjectDir != "" {
		return c.ProjectDir
	}
	wd, _ := os.Getwd()
	return wd
}

// Versão segura pra UI: nunca devolve a chave, só se ela existe.
func (c *Config) publicState() map[string]any {
	provs := map[string]any{}
	for id, pc := range c.Providers {
		base := pc.BaseURL
		entry := map[string]any{
			"baseURL":   base,
			"model":     pc.Model,
			"hasKey":    pc.APIKey != "",
			"connected": pc.Connected || pc.APIKey != "",
		}
		if id == "cloudflare" {
			// Account ID nunca volta inteiro: mascara o trecho da URL e
			// expõe só accountMasked + gatewayId (detalhe no /api/v12).
			if c.CloudflareAccountID != "" {
				entry["baseURL"] = strings.Replace(base, "/accounts/"+c.CloudflareAccountID+"/", "/accounts/{account_id}/", 1)
			}
			entry["accountMasked"] = maskAccountID(c.CloudflareAccountID)
			entry["gatewayId"] = c.CloudflareGatewayID
			entry["connected"] = pc.APIKey != "" && (c.CloudflareAccountID != "" || !strings.Contains(base, "{account_id}"))
		}
		provs[id] = entry
	}
	return map[string]any{
		"version":         Version,
		"mode":            c.Mode,
		"recents":         c.Recents,
		"catalog":         Catalog,
		"configured":      c.configured(),
		"fastSetup":       os.Getenv("FREECODE_FAST_SETUP") == "1",
		"user":            currentUser(),
		"setupDone":       c.SetupDone,
		"lang":            c.Lang,
		"provider":        c.Provider,
		"providers":       provs,
		"presets":         Presets,
		"effort":          c.Effort,
		"efforts":         Efforts,
		"voiceOut":        c.VoiceOut,
		"voiceRate":       c.VoiceRate,
		"animations":      c.Animations == nil || *c.Animations,
		"defaultProvider": c.DefaultProvider,
		"defaultModel":    c.DefaultModel,
		"defaultEffort":   c.DefaultEffort,
		"permissions":     c.Permissions,
		"projectDir":      c.projectDir(),
		"mcpServers":      publicMCPServers(c.MCPServers), // sem valores de env (segredo)
		"mcpSetupDone":    c.MCPSetupDone,
		"alwaysAllow":     c.AlwaysAllow,
		"fallbackEnabled": c.FallbackEnabled == nil || *c.FallbackEnabled,
		"fallbackOrder":   c.FallbackOrder,
		"activeSkill":     c.ActiveSkill,
		"activeAssistant": activeAssistantID(),
		"updateURL":       c.UpdateURL,
		"remoteEnabled":   c.RemoteEnabled,
		"agentParallel":   c.agentParallel(),
		"github":          map[string]any{"connected": c.GitHubToken != "", "user": c.GitHubUser},
		"rules":           projectRulesInfo(c.projectDir()),
		"usage":           usageSummary(),
		"skills":          listSkills(),
		"testCommand":     detectTestCommand(c.projectDir()),
		// v1.2: resumo do Infinity (sem segredos); detalhe em
		// GET /api/v12/infinity/state.
		"infinity": infinitySummary(c),
	}
}

// configured diz se dá pra conversar agora ou se falta conectar a API.
func (c *Config) configured() bool {
	if c.Provider == "infinity" {
		// Infinity roda com o que tiver: chaves conectadas ou os modelos
		// sem chave. Só não configura se nenhuma fonte estiver utilizável.
		return len(infinityCandidates(c)) > 0
	}
	pc := resolvedProviderCfg(c, c.Provider, c.activeProvider())
	if pc.BaseURL == "" || pc.Model == "" || strings.Contains(pc.BaseURL, "{account_id}") {
		return false
	}
	if presetByID(c.Provider).NeedKey && pc.APIKey == "" {
		return false
	}
	// pollinations/freellmapi/ollama: sem chave; se o serviço local estiver
	// fora do ar, o erro vira mensagem amigável (não bloqueia aqui).
	return true
}

// touchRecent coloca o modelo no topo dos recentes (máx. 5, sem duplicar).
func (c *Config) touchRecent(provider, model string) {
	key := provider + "/" + model
	out := []string{key}
	for _, r := range c.Recents {
		if r != key && len(out) < 5 {
			out = append(out, r)
		}
	}
	c.Recents = out
}

// factoryReset apaga TODO o estado salvo (config, chave, recentes, MCP):
// próxima abertura é como se nunca tivesse entrado.
func factoryReset() error {
	return os.RemoveAll(homeDir())
}

func currentUser() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	if v := os.Getenv("USERNAME"); v != "" {
		return v
	}
	return os.Getenv("USER")
}

// needsKeyNow: o provedor/modelo atual exige chave e ela não foi colocada?
func (c *Config) needsKeyNow() bool {
	if c.Provider == "infinity" {
		return false // roda sem chave (fontes prontas)
	}
	if presetByID(c.Provider).NeedKey && c.activeProvider().APIKey == "" {
		return true
	}
	// Cloudflare também precisa do Account ID pra montar o endpoint.
	if c.Provider == "cloudflare" && c.CloudflareAccountID == "" &&
		strings.Contains(c.activeProvider().BaseURL, "{account_id}") {
		return true
	}
	return false
}

// permissionRemembered: usuário mandou lembrar aprovações deste tipo?
func (c *Config) permissionRemembered(kind string) bool {
	return c.Permissions[kind] == "remember"
}

// agentParallel: limite de subagentes ao mesmo tempo (1-5, padrão 3).
func (c *Config) agentParallel() int {
	if c.AgentParallel < 1 {
		return 3
	}
	if c.AgentParallel > 5 {
		return 5
	}
	return c.AgentParallel
}

// clone: cópia segura pra subagentes rodarem em paralelo (sem copiar o mutex).
func (c *Config) clone() *Config {
	cp := &Config{
		SetupDone: c.SetupDone, Lang: c.Lang, Provider: c.Provider,
		Providers: map[string]ProviderCfg{}, Effort: c.Effort, Mode: c.Mode,
		Recents: append([]string(nil), c.Recents...), VoiceOut: c.VoiceOut, VoiceRate: c.VoiceRate,
		DefaultProvider: c.DefaultProvider, DefaultModel: c.DefaultModel, DefaultEffort: c.DefaultEffort,
		Permissions: map[string]string{}, ProjectDir: c.ProjectDir,
		MCPServers:   cloneMCPServers(c.MCPServers),
		MCPSetupDone: c.MCPSetupDone,
		AlwaysAllow:  c.AlwaysAllow, FallbackOrder: append([]string(nil), c.FallbackOrder...),
		ActiveSkill: c.ActiveSkill, UpdateURL: c.UpdateURL, RemoteEnabled: c.RemoteEnabled,
		AgentParallel: c.AgentParallel, GitHubToken: c.GitHubToken,
		GitHubUser: c.GitHubUser, GitHubAPIBase: c.GitHubAPIBase,
		AutoLockMinutes: c.AutoLockMinutes, BackgroundEnabled: c.BackgroundEnabled,
		BackgroundAutostart: c.BackgroundAutostart, DaemonPort: c.DaemonPort,
		DaemonMaxConcurrent: c.DaemonMaxConcurrent,
		PublishVercelToken:  c.PublishVercelToken, PublishNetlifyToken: c.PublishNetlifyToken,
		PublishVercelBase: c.PublishVercelBase, PublishNetlifyBase: c.PublishNetlifyBase,
		CloudflareAccountID: c.CloudflareAccountID, CloudflareGatewayID: c.CloudflareGatewayID,
	}
	if c.Animations != nil {
		v := *c.Animations
		cp.Animations = &v
	}
	if c.FallbackEnabled != nil {
		v := *c.FallbackEnabled
		cp.FallbackEnabled = &v
	}
	for k, v := range c.Providers {
		cp.Providers[k] = v
	}
	for k, v := range c.Permissions {
		cp.Permissions[k] = v
	}
	return cp
}
