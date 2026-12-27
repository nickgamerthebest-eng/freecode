package main

/* v1.2.0-beta "Infinity" — backend.

   O Infinity é um provedor pseudo ("infinity" / modelo "infinity-auto"):
   não tem endpoint próprio. A cada pedido ele monta uma fila de fontes
   reais, da mais forte pra mais leve — provedores com chave grátis
   conectados primeiro, depois os 25 modelos que já funcionam sem chave
   (Pollinations/Kilo/OVH) — e troca sozinho quando uma fonte bate no
   limite, cai ou entra em cooldown. Honesto: NÃO é ilimitado de
   verdade; é a soma das cotas grátis, cada uma com seu reset. Se todas
   baterem ao mesmo tempo, espera o reset (ex.: Cloudflare 00:00 UTC).

   Cloudflare é 100% embutida: chamada HTTPS direta do app pro endpoint
   OpenAI-compatível (api.cloudflare.com/.../ai/v1/chat/completions),
   sem cloudflared, sem Wrangler, sem binário externo. O usuário só
   cola Account ID + token (Gateway ID opcional) e o FreeCode monta a
   URL. Limite real pesquisado (dez/2026): 10.000 Neurons/dia somando
   todos os modelos, reset 00:00 UTC; no plano Free, acima disso o
   pedido falha (não cobra); no Paid cobra US$ 0,011/1.000 Neurons.
   AI Gateway: analytics/cache/rate-limit grátis em todos os planos,
   cache só de pedidos idênticos e desligado por padrão, header
   cf-aig-gateway-id pra rotear — não torna ilimitado.

   Cerebras entra como trial honesto (US$ 5/30 dias, exige cartão),
   fora da promessa de free permanente; só roda se o usuário conectar.

   Estado por provedor em ~/.freecode/infinity.json (0600): pedidos,
   sucessos, falhas, tokens estimados, último uso/erro e cooldown.
   Chave de API nunca entra nesse arquivo nem volta pra UI. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	infinityProviderID = "infinity"
	infinityModelID    = "infinity-auto"
	infinityMaxCand    = 12 // teto da fila: não trava tentando fonte demais
)

// infinityNow é trocável nos testes (cooldown que volta, reset UTC...).
var infinityNow = time.Now

/* ---------------- estado persistido (infinity.json) ---------------- */

type infinityProviderStats struct {
	Requests      int    `json:"requests"`
	Successes     int    `json:"successes"`
	Failures      int    `json:"failures"`
	Tokens        int    `json:"tokens"` // estimados quando o provedor não informa
	LastUsed      string `json:"lastUsed,omitempty"`
	LastError     string `json:"lastError,omitempty"` // kind: rate_limit|unavailable|network|needs_key|http
	CooldownUntil string `json:"cooldownUntil,omitempty"`
}

type infinityFile struct {
	Providers map[string]*infinityProviderStats `json:"providers"`
}

var infinityMu sync.Mutex

func infinityStatePath() string { return filepath.Join(homeDir(), "infinity.json") }

func loadInfinityFile() *infinityFile {
	f := &infinityFile{Providers: map[string]*infinityProviderStats{}}
	data, err := os.ReadFile(infinityStatePath())
	if err == nil {
		_ = json.Unmarshal(data, f)
		if f.Providers == nil {
			f.Providers = map[string]*infinityProviderStats{}
		}
	}
	return f
}

func saveInfinityFile(f *infinityFile) {
	_ = os.MkdirAll(homeDir(), 0o700)
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(infinityStatePath(), data, 0o600)
}

func (f *infinityFile) stats(id string) *infinityProviderStats {
	st, ok := f.Providers[id]
	if !ok || st == nil {
		st = &infinityProviderStats{}
		f.Providers[id] = st
	}
	return st
}

// cooldownFor decide quanto tempo a fonte descansa depois de uma falha:
//   - Cloudflare com cota diária estourada (Neurons): até 00:00 UTC;
//   - 429 com Retry-After do provedor: o tempo que ele pediu (teto 24h);
//   - 429 sem Retry-After: 60s;
//   - indisponível/rede/HTTP: 2min;
//   - precisa de chave (401/403): 10min.
func cooldownFor(providerID string, err error, now time.Time) time.Time {
	pe, ok := err.(*ProviderError)
	if !ok {
		return now.Add(2 * time.Minute)
	}
	if providerID == "cloudflare" && isCloudflareDailyQuota(pe) {
		return nextUTCMidnight(now)
	}
	switch pe.Kind {
	case "needs_key":
		return now.Add(10 * time.Minute)
	case "rate_limit":
		if pe.RetryAfter > 0 {
			d := pe.RetryAfter
			if d > 24*time.Hour {
				d = 24 * time.Hour
			}
			return now.Add(d)
		}
		return now.Add(60 * time.Second)
	default: // unavailable | network | http
		return now.Add(2 * time.Minute)
	}
}

// isCloudflareDailyQuota: o erro fala da cota diária de Neurons?
func isCloudflareDailyQuota(pe *ProviderError) bool {
	text := strings.ToLower(pe.Msg + " " + pe.Detail)
	for _, hint := range []string{"neuron", "quota", "daily", "4006", "3036"} {
		if strings.Contains(text, hint) {
			return true
		}
	}
	return false
}

func nextUTCMidnight(now time.Time) time.Time {
	u := now.UTC()
	return time.Date(u.Year(), u.Month(), u.Day()+1, 0, 0, 0, 0, time.UTC)
}

// recordInfinitySuccess/Failure: chamados pelo loop do agente (e pelo
// teste de conexão). Sucesso limpa cooldown e último erro — a fonte
// volta pra fila na hora.
func recordInfinitySuccess(providerID string, tokens int) {
	if providerID == "" || providerID == infinityProviderID {
		return
	}
	infinityMu.Lock()
	defer infinityMu.Unlock()
	f := loadInfinityFile()
	st := f.stats(providerID)
	st.Requests++
	st.Successes++
	if tokens > 0 {
		st.Tokens += tokens
	}
	st.LastUsed = infinityNow().UTC().Format(time.RFC3339)
	st.LastError = ""
	st.CooldownUntil = ""
	saveInfinityFile(f)
}

func recordInfinityFailure(providerID string, err error) {
	if providerID == "" || providerID == infinityProviderID || err == nil {
		return
	}
	infinityMu.Lock()
	defer infinityMu.Unlock()
	f := loadInfinityFile()
	st := f.stats(providerID)
	st.Requests++
	st.Failures++
	now := infinityNow()
	st.LastUsed = now.UTC().Format(time.RFC3339)
	if pe, ok := err.(*ProviderError); ok {
		st.LastError = pe.Kind
	} else {
		st.LastError = "http"
	}
	st.CooldownUntil = cooldownFor(providerID, err, now).UTC().Format(time.RFC3339)
	saveInfinityFile(f)
}

// cooldownUntilFor devolve o fim do cooldown se ele ainda está valendo.
func cooldownUntilFor(stats map[string]*infinityProviderStats, id string, now time.Time) (time.Time, bool) {
	st := stats[id]
	if st == nil || st.CooldownUntil == "" {
		return time.Time{}, false
	}
	until, err := time.Parse(time.RFC3339, st.CooldownUntil)
	if err != nil || !until.After(now) {
		return time.Time{}, false // cooldown vencido: volta automático
	}
	return until, true
}

/* ---------------- Cloudflare embutida ---------------- */

func cloudflareBaseURL(accountID string) string {
	return "https://api.cloudflare.com/client/v4/accounts/" + accountID + "/ai/v1"
}

// cloudflareAccountFromURL extrai o Account ID de uma BaseURL salva no
// formato antigo (.../accounts/<id>/ai/v1), pra migração v1.2.
func cloudflareAccountFromURL(base string) string {
	i := strings.Index(base, "/accounts/")
	if i < 0 {
		return ""
	}
	rest := base[i+len("/accounts/"):]
	if j := strings.Index(rest, "/"); j > 0 {
		id := rest[:j]
		if id != "{account_id}" {
			return id
		}
	}
	return ""
}

func maskAccountID(id string) string {
	if id == "" {
		return ""
	}
	if len(id) <= 8 {
		return "••••"
	}
	return id[:4] + "…" + id[len(id)-4:]
}

// resolvedProviderCfg devolve a config efetiva do provedor: Cloudflare
// ganha BaseURL montada do Account ID (sem editar placeholder na mão) e
// o Gateway ID. BaseURL customizada/mock (sem placeholder e fora de
// api.cloudflare.com) é respeitada como está.
func resolvedProviderCfg(cfg *Config, id string, pc ProviderCfg) ProviderCfg {
	if id == infinityProviderID {
		if pc.Model == "" {
			pc.Model = infinityModelID
		}
		return pc
	}
	if pc.BaseURL == "" {
		pc.BaseURL = presetByID(id).BaseURL
	}
	if pc.Model == "" {
		pc.Model = presetByID(id).Model
	}
	if id == "cloudflare" {
		if pc.GatewayID == "" {
			pc.GatewayID = cfg.CloudflareGatewayID
		}
		if cfg.CloudflareAccountID != "" &&
			(pc.BaseURL == "" || strings.Contains(pc.BaseURL, "{account_id}") || strings.Contains(pc.BaseURL, "api.cloudflare.com")) {
			pc.BaseURL = cloudflareBaseURL(cfg.CloudflareAccountID)
		}
	}
	return pc
}

// providerUsable: dá pra chamar esse provedor agora (endpoint + modelo
// + chave quando exige)? Cloudflare exige token + Account ID (ou uma
// BaseURL já completa, ex.: colada na mão/mock de teste).
func providerUsable(cfg *Config, id string, pc ProviderCfg) bool {
	if id == infinityProviderID {
		return false
	}
	pc = resolvedProviderCfg(cfg, id, pc)
	if pc.BaseURL == "" || pc.Model == "" || strings.Contains(pc.BaseURL, "{account_id}") {
		return false
	}
	if presetByID(id).NeedKey && pc.APIKey == "" {
		return false
	}
	return true
}

// providerConnected: o usuário conectou (chave presente) ou é fonte
// pronta sem chave? Local/custom só contam se ele ligou de verdade.
func providerConnected(cfg *Config, id string) bool {
	pc := cfg.Providers[id]
	switch id {
	case "pollinations", "kilo", "ovh":
		return providerUsable(cfg, id, pc)
	case "cloudflare":
		return pc.APIKey != "" && providerUsable(cfg, id, pc)
	case "freellmapi", "ollama", "custom":
		return pc.Connected && providerUsable(cfg, id, pc)
	default:
		return pc.APIKey != "" && providerUsable(cfg, id, pc)
	}
}

/* ---------------- rotação Infinity ---------------- */

type infinityPick struct{ Provider, Model string }

// Ordem por força/equivalência: chaves grátis conectadas primeiro
// (Cerebras trial só se o usuário conectou), depois os Ready sem chave.
var infinityKeyPicks = []infinityPick{
	{"nvidia", "nvidia/nemotron-3.5-lightning-30b-a3b"},
	{"gemini", "gemini-3.8-flash"},
	{"groq", "openai/gpt-oss-120b"},
	{"openrouter", "openrouter/free"},
	{"cloudflare", "@cf/qwen/qwen2.5-coder-32b-instruct"},
	{"cohere", "north-mini-code-1.0"},
	{"zai", "glm-4.7-flash"},
	{"sambanova", "gpt-oss-120b"},
	{"cerebras", "gpt-oss-120b"}, // trial: só entra conectado
}

var infinityReadyPicks = []infinityPick{
	{"kilo", "kilo-auto/free"},
	{"kilo", "recursive/flint-v1.1:free"},
	{"ovh", "Qwen3.8-27B"},
	{"pollinations", "openai"},
	{"kilo", "upstage/solar-mini-4-5-free"},
	{"ovh", "gpt-oss-120b"},
	{"kilo", "nvidia/nemotron-3.5-lightning:free"},
}

// infinityCandidates monta a fila model-level do Infinity: fontes
// utilizáveis na ordem acima, quem está em cooldown vai pro fim da
// fila (só é tentado se todas as alternativas falharem) e volta
// sozinho quando o cooldown vence. Respeita FallbackEnabled (desligado
// = só a primeira fonte) e o teto de infinityMaxCand.
func infinityCandidates(cfg *Config) []providerCand {
	var picks []infinityPick
	picks = append(picks, infinityKeyPicks...)
	if providerConnected(cfg, "freellmapi") {
		picks = append(picks, infinityPick{"freellmapi", cfg.Providers["freellmapi"].Model})
	}
	picks = append(picks, infinityReadyPicks...)
	if providerConnected(cfg, "ollama") {
		picks = append(picks, infinityPick{"ollama", cfg.Providers["ollama"].Model})
	}
	if providerConnected(cfg, "custom") {
		picks = append(picks, infinityPick{"custom", cfg.Providers["custom"].Model})
	}

	var out []providerCand
	seen := map[string]bool{}
	for _, pick := range picks {
		pc := resolvedProviderCfg(cfg, pick.Provider, cfg.Providers[pick.Provider])
		if pick.Model != "" {
			pc.Model = pick.Model
		}
		if !providerUsable(cfg, pick.Provider, pc) {
			continue
		}
		// Provedor de chave só entra conectado (chave do próprio usuário).
		if presetByID(pick.Provider).NeedKey && !providerConnected(cfg, pick.Provider) {
			continue
		}
		key := pick.Provider + "/" + pc.Model
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, providerCand{pick.Provider, pc})
	}
	out = applyCooldownOrder(out)
	if cfg.FallbackEnabled != nil && !*cfg.FallbackEnabled && len(out) > 1 {
		out = out[:1]
	}
	if len(out) > infinityMaxCand {
		out = out[:infinityMaxCand]
	}
	return out
}

// applyCooldownOrder: fontes ativas primeiro (ordem original), fontes
// em cooldown depois, da que volta mais cedo pra mais tarde. Usado na
// rotação Infinity e também no fallback de modelo específico.
func applyCooldownOrder(cands []providerCand) []providerCand {
	if len(cands) < 2 {
		return cands
	}
	infinityMu.Lock()
	stats := loadInfinityFile().Providers
	infinityMu.Unlock()
	now := infinityNow()
	var active, cooling []providerCand
	until := map[string]time.Time{}
	for _, c := range cands {
		if u, ok := cooldownUntilFor(stats, c.ID, now); ok {
			cooling = append(cooling, c)
			until[c.ID+"/"+c.PC.Model] = u
		} else {
			active = append(active, c)
		}
	}
	if len(cooling) == 0 || len(active) == 0 {
		return cands
	}
	sort.SliceStable(cooling, func(i, j int) bool {
		return until[cooling[i].ID+"/"+cooling[i].PC.Model].Before(until[cooling[j].ID+"/"+cooling[j].PC.Model])
	})
	return append(active, cooling...)
}

/* ---------------- estado pro painel/assistente ---------------- */

var infinitySourceIDs = []string{
	"nvidia", "gemini", "groq", "openrouter", "cloudflare", "cohere",
	"zai", "sambanova", "cerebras", // com chave (cerebras = trial)
	"kilo", "ovh", "pollinations", // prontos sem chave
	"freellmapi", "ollama", "custom", // locais / sua chave
}

var infinityQuotaLabels = map[string][2]string{
	"nvidia":       {"Endpoints free com limite de ritmo", "limite do plano free"},
	"gemini":       {"Cota free do AI Studio, por projeto", "reset diário da cota"},
	"groq":         {"Plano free com limite por minuto/dia", "reset diário"},
	"openrouter":   {"20/min · 50/dia no free (1.000/dia com US$ 10 de crédito)", "reset diário"},
	"cloudflare":   {"10.000 Neurons/dia somando todos os modelos", "00:00 UTC"},
	"cohere":       {"1.000 chamadas/mês (chave trial)", "reset mensal"},
	"zai":          {"GLM Flash a US$ 0, limite de concorrência", "sem reset diário publicado"},
	"sambanova":    {"20 pedidos/dia no free", "reset diário"},
	"cerebras":     {"Trial: US$ 5 por 30 dias (exige cartão) — não é free permanente", "expira em 30 dias"},
	"kilo":         {"200 pedidos/h anônimo, por rede", "janela de 1h"},
	"ovh":          {"2 pedidos/min por modelo (anônimo)", "janela de 1min"},
	"pollinations": {"1 resposta a cada ~45s · 100/dia por rede", "reset diário"},
	"freellmapi":   {"Gateway local somando suas chaves grátis", "depende dos provedores"},
	"ollama":       {"Local no seu PC, sem cota", "—"},
	"custom":       {"Sua chave/endpoint", "depende do provedor"},
}

func infinityPickModel(id string) string {
	for _, p := range append(append([]infinityPick{}, infinityKeyPicks...), infinityReadyPicks...) {
		if p.Provider == id {
			return p.Model
		}
	}
	return ""
}

func lastErrorLabel(kind string) string {
	switch kind {
	case "rate_limit":
		return "limite de uso (429)"
	case "unavailable":
		return "modelo indisponível"
	case "network":
		return "sem conexão com o serviço"
	case "needs_key":
		return "chave recusada ou faltando"
	case "http":
		return "erro do provedor"
	}
	return ""
}

// infinitySummary: resumo sem segredos pro publicState.
func infinitySummary(cfg *Config) map[string]any {
	st := infinityStatePayload(cfg)
	return map[string]any{
		"provider":              infinityProviderID,
		"model":                 infinityModelID,
		"totalSources":          st["totalSources"],
		"activeSources":         st["activeSources"],
		"readyModels":           st["readyModels"],
		"connectedKeyProviders": st["connectedKeyProviders"],
	}
}

func infinityStatePayload(cfg *Config) map[string]any {
	infinityMu.Lock()
	stats := loadInfinityFile().Providers
	infinityMu.Unlock()
	now := infinityNow()

	providers := make([]map[string]any, 0, len(infinitySourceIDs))
	active, connectedKeys := 0, 0
	for _, id := range infinitySourceIDs {
		preset := presetByID(id)
		pc := resolvedProviderCfg(cfg, id, cfg.Providers[id])
		connected := providerConnected(cfg, id)
		needKey := preset.NeedKey || id == "custom"
		if needKey && id != "custom" && connected {
			connectedKeys++
		}
		st := stats[id]
		if st == nil {
			st = &infinityProviderStats{}
		}
		_, cooling := cooldownUntilFor(stats, id, now)
		status := "ativo"
		switch {
		case cooling && (connected || !needKey):
			status = "cooldown"
		case id == "ollama" || id == "freellmapi":
			status = "local"
		case needKey && !connected:
			status = "sem-chave"
		}
		if status == "ativo" || (status == "local" && connected) {
			active++
		}
		model := infinityPickModel(id)
		if model == "" {
			model = pc.Model
		}
		quota := infinityQuotaLabels[id]
		providers = append(providers, map[string]any{
			"id": id, "name": preset.Name, "connected": connected,
			"needKey": needKey, "status": status, "model": model,
			"quotaLabel": quota[0], "resetLabel": quota[1],
			"requests": st.Requests, "successes": st.Successes, "failures": st.Failures,
			"tokens":    st.Tokens,
			"lastError": lastErrorLabel(st.LastError), "lastErrorKind": st.LastError,
			"cooldownUntil": st.CooldownUntil, "lastUsed": st.LastUsed,
		})
	}

	return map[string]any{
		"version":               Version,
		"totalSources":          len(infinitySourceIDs),
		"activeSources":         active,
		"readyModels":           readyModelCount(),
		"connectedKeyProviders": connectedKeys,
		"honest": "O Infinity não é ilimitado de verdade: ele soma as cotas grátis de várias fontes " +
			"(só as suas chaves e os modelos sem chave) e troca sozinho quando uma bate no limite. " +
			"Sem nenhuma chave já são 25 modelos prontos; cada chave grátis conectada adiciona mais fôlego. " +
			"Se todas baterem no limite ao mesmo tempo, é esperar o reset de cada uma (ex.: Cloudflare volta 00:00 UTC).",
		"providers": providers,
		"cloudflare": map[string]any{
			"connected":     providerConnected(cfg, "cloudflare"),
			"accountMasked": maskAccountID(cfg.CloudflareAccountID),
			"gatewayId":     cfg.CloudflareGatewayID,
			"neuronsPerDay": 10000,
			"resetUTC":      "00:00 UTC",
			"gatewayNote": "AI Gateway (opcional, já embutido): analytics/cache/rate-limit grátis em todos os planos; " +
				"cache só de pedidos idênticos e desligado por padrão. Não torna ilimitado — a cota continua 10.000 Neurons/dia.",
		},
		"assistant": infinityAssistant(cfg),
	}
}

// infinityAssistant: passo a passo PT pra pegar cada chave grátis.
// Nenhum passo manda instalar programa — tudo é conta + colar a chave
// em Configurações → API Keys (painel Infinity).
func infinityAssistant(cfg *Config) []map[string]any {
	mk := func(id, name, url, limit string, steps []string, needsAccount, needsGateway, trial bool) map[string]any {
		return map[string]any{
			"id": id, "name": name, "url": url, "steps": steps, "limit": limit,
			"needsAccountId": needsAccount, "needsGateway": needsGateway, "trial": trial,
			"connected": providerConnected(cfg, id),
		}
	}
	colar := "Cole a chave aqui em Configurações → API Keys (Assistente Infinity) e clique em Testar e conectar."
	return []map[string]any{
		mk("cloudflare", "Cloudflare Workers AI", "https://dash.cloudflare.com",
			"10.000 Neurons/dia somando todos os modelos, reset 00:00 UTC; no plano Free, acima disso o pedido falha (não cobra). Não é ilimitado.",
			[]string{
				"A Cloudflare já vem embutida no FreeCode — não precisa instalar nenhum programa. Só criar a conta grátis e colar Account ID + token.",
				"Crie a conta grátis em dash.cloudflare.com (sem cartão pro plano Free).",
				"No painel, copie seu Account ID (fica na página da conta).",
				"Em My Profile → API Tokens, crie um token com a permissão Workers AI e copie o token.",
				"Cole Account ID + token aqui em Configurações → API Keys (Assistente Infinity). Gateway ID é opcional (AI Gateway: cache/logs, não aumenta a cota).",
				"Clique em Testar e conectar — o FreeCode fala direto com a Cloudflare por HTTPS.",
			}, true, true, false),
		mk("nvidia", "NVIDIA Build", "https://build.nvidia.com",
			"Endpoints free pra prototipar, com limite de ritmo. Sem cartão.",
			[]string{
				"Crie a conta grátis em build.nvidia.com (sem cartão).",
				"Abra um modelo e clique em Get API Key pra gerar sua chave nvapi-…",
				colar,
			}, false, false, false),
		mk("gemini", "Google Gemini (AI Studio)", "https://aistudio.google.com/apikey",
			"Cota free por projeto no AI Studio. Sem cartão.",
			[]string{
				"Entre com sua conta Google em aistudio.google.com/apikey.",
				"Clique em Create API key e copie a chave.",
				colar,
			}, false, false, false),
		mk("groq", "Groq", "https://console.groq.com/keys",
			"Plano free com limite por minuto/dia, velocidade extrema. Sem cartão.",
			[]string{
				"Crie a conta grátis em console.groq.com (sem cartão).",
				"Em API Keys, clique em Create API Key e copie a chave.",
				colar,
			}, false, false, false),
		mk("openrouter", "OpenRouter", "https://openrouter.ai/keys",
			"Modelos :free — 20 pedidos/min e 50/dia no free (1.000/dia se já comprou US$ 10 de crédito).",
			[]string{
				"Crie a conta grátis em openrouter.ai.",
				"Em Keys, crie uma chave e copie.",
				colar,
			}, false, false, false),
		mk("cohere", "Cohere", "https://dashboard.cohere.com/api-keys",
			"Chave trial grátis: 1.000 chamadas/mês, uso pessoal/avaliação. Sem cartão.",
			[]string{
				"Crie a conta grátis em dashboard.cohere.com (sem cartão).",
				"Em API Keys, copie sua chave trial.",
				colar,
			}, false, false, false),
		mk("zai", "Z.AI GLM", "https://z.ai/manage-apikey/apikey-list",
			"Modelos GLM Flash a US$ 0, com limite de concorrência. Sem cartão.",
			[]string{
				"Crie a conta grátis em z.ai (sem cartão).",
				"Na página de API Keys, crie uma chave e copie.",
				colar,
			}, false, false, false),
		mk("sambanova", "SambaNova", "https://cloud.sambanova.ai",
			"Free apertado: 20 pedidos/dia. Sem cartão.",
			[]string{
				"Crie a conta grátis em cloud.sambanova.ai (sem cartão).",
				"Gere sua API key no painel e copie.",
				colar,
			}, false, false, false),
		mk("cerebras", "Cerebras (trial com cartão)", "https://cloud.cerebras.ai",
			"Trial de US$ 5 por 30 dias — exige método de pagamento. NÃO é free permanente.",
			[]string{
				"Atenção: a Cerebras não tem plano grátis permanente. É um trial de US$ 5 por 30 dias e pede cartão.",
				"Se mesmo assim quiser, crie a conta em cloud.cerebras.ai e cadastre o método de pagamento do trial.",
				"Gere a API key no painel e copie.",
				colar + " Quando o trial acabar, desconecte aqui pra sair da rotação.",
			}, false, false, true),
	}
}

/* ---------------- endpoints /api/v12/infinity/* ---------------- */

func registerV12Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v12/infinity/state", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "use GET", http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, infinityStatePayload(s.cfg))
	})

	// Testar e conectar: pedido mínimo real (maxTokens baixo, effort
	// low). Sucesso salva; falha só salva com saveAnyway. testOnly não
	// salva nada. A chave nunca volta na resposta.
	mux.HandleFunc("/api/v12/infinity/connect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Provider   string `json:"provider"`
			Key        string `json:"key"`
			AccountID  string `json:"accountId"`
			GatewayID  string `json:"gatewayId"`
			TestOnly   bool   `json:"testOnly"`
			SaveAnyway bool   `json:"saveAnyway"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Provider == "" {
			writeJSON(w, map[string]any{"ok": false, "tested": false, "message": "Informe o provedor pra conectar.", "state": infinityStatePayload(s.cfg)})
			return
		}
		preset, known := presetKnown(in.Provider)
		if !known || in.Provider == infinityProviderID || in.Provider == "pollinations" || in.Provider == "kilo" || in.Provider == "ovh" {
			writeJSON(w, map[string]any{"ok": false, "tested": false, "message": "Esse provedor não precisa de chave (já funciona sem) ou não existe.", "state": infinityStatePayload(s.cfg)})
			return
		}

		// Parte da config salva (respeita BaseURL já salva — inclusive
		// mock de teste) e aplica o que veio no pedido.
		pc := s.cfg.Providers[in.Provider]
		if pc.BaseURL == "" {
			pc.BaseURL = preset.BaseURL
		}
		if pc.Model == "" {
			pc.Model = preset.Model
		}
		if strings.TrimSpace(in.Key) != "" {
			pc.APIKey = strings.TrimSpace(in.Key)
		}
		accountID := strings.TrimSpace(in.AccountID)
		if accountID == "" {
			accountID = s.cfg.CloudflareAccountID
		}
		gatewayID := strings.TrimSpace(in.GatewayID)
		if in.Provider == "cloudflare" {
			if gatewayID != "" {
				pc.GatewayID = gatewayID
			} else if pc.GatewayID == "" {
				pc.GatewayID = s.cfg.CloudflareGatewayID
			}
			if accountID != "" &&
				(pc.BaseURL == "" || strings.Contains(pc.BaseURL, "{account_id}") || strings.Contains(pc.BaseURL, "api.cloudflare.com")) {
				pc.BaseURL = cloudflareBaseURL(accountID)
			}
		}

		fail := func(tested bool, msg string) {
			writeJSON(w, map[string]any{"ok": false, "tested": tested, "saved": false, "message": msg, "state": infinityStatePayload(s.cfg)})
		}
		if pc.APIKey == "" {
			fail(false, "Cole a chave primeiro — o campo está vazio e não há chave salva desse provedor.")
			return
		}
		if strings.Contains(pc.BaseURL, "{account_id}") {
			fail(false, "Falta o Account ID da Cloudflare (fica na página da sua conta em dash.cloudflare.com). A Cloudflare já vem embutida no FreeCode — não precisa instalar nenhum programa, só colar Account ID + token.")
			return
		}
		if pc.BaseURL == "" || pc.Model == "" {
			fail(false, "Esse provedor precisa de endpoint e modelo configurados em Configurações → API Keys antes de testar.")
			return
		}

		eff := effortByID("low")
		eff.MaxTokens = 16
		_, usage, err := callProvider(pc, []Message{{Role: "user", Content: "Responda só: ok"}}, nil, eff, nil)
		if err != nil {
			recordInfinityFailure(in.Provider, err)
			if in.SaveAnyway && !in.TestOnly {
				saveInfinityConnection(s.cfg, in.Provider, pc, accountID, gatewayID)
				writeJSON(w, map[string]any{
					"ok": false, "tested": true, "saved": true,
					"message": fmt.Sprintf("O teste falhou: %s Salvei mesmo assim a seu pedido — se continuar falhando, confira a chave.", err.Error()),
					"state":   infinityStatePayload(s.cfg),
				})
				return
			}
			fail(true, fmt.Sprintf("O teste falhou: %s Nada foi salvo.", err.Error()))
			return
		}

		tokens := 0
		if usage != nil {
			tokens = usage.PromptTokens + usage.CompletionTokens
		}
		recordInfinitySuccess(in.Provider, tokens)
		if in.TestOnly {
			writeJSON(w, map[string]any{
				"ok": true, "tested": true, "saved": false,
				"message": fmt.Sprintf("Teste ok: %s respondeu. Nada foi salvo (só teste).", preset.Name),
				"state":   infinityStatePayload(s.cfg),
			})
			return
		}
		saveInfinityConnection(s.cfg, in.Provider, pc, accountID, gatewayID)
		msg := fmt.Sprintf("Conectado e testado: %s respondeu. Já entra na rotação do Infinity.", preset.Name)
		if in.Provider == "cerebras" {
			msg += " Lembrete honesto: é trial de US$ 5/30 dias com cartão, não free permanente."
		}
		writeJSON(w, map[string]any{"ok": true, "tested": true, "saved": true, "message": msg, "state": infinityStatePayload(s.cfg)})
	})

	mux.HandleFunc("/api/v12/infinity/disconnect", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var in struct {
			Provider string `json:"provider"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Provider == "" {
			writeJSON(w, map[string]any{"ok": false, "message": "Informe o provedor pra desconectar.", "state": infinityStatePayload(s.cfg)})
			return
		}
		preset, known := presetKnown(in.Provider)
		if !known || in.Provider == infinityProviderID {
			writeJSON(w, map[string]any{"ok": false, "message": "Provedor desconhecido.", "state": infinityStatePayload(s.cfg)})
			return
		}
		pc := s.cfg.Providers[in.Provider]
		pc.APIKey = ""
		pc.Connected = false
		if in.Provider == "cloudflare" {
			pc.GatewayID = ""
			pc.BaseURL = preset.BaseURL // volta ao modelo com {account_id}
			s.cfg.CloudflareAccountID = ""
			s.cfg.CloudflareGatewayID = ""
		}
		s.cfg.Providers[in.Provider] = pc
		if s.cfg.Provider == in.Provider {
			// Era o modelo em uso: cai pro Infinity (funciona sem chave).
			s.cfg.Provider = infinityProviderID
			inf := s.cfg.Providers[infinityProviderID]
			inf.Model = infinityModelID
			s.cfg.Providers[infinityProviderID] = inf
		}
		_ = s.cfg.save()
		writeJSON(w, map[string]any{
			"ok":      true,
			"message": fmt.Sprintf("%s desconectado — a chave salva foi apagada deste computador.", preset.Name),
			"state":   infinityStatePayload(s.cfg),
		})
	})
}

// presetKnown: presetByID cai no Pollinations pra id desconhecido;
// aqui precisamos saber se o id existe de verdade.
func presetKnown(id string) (Preset, bool) {
	for _, p := range Presets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

func saveInfinityConnection(cfg *Config, providerID string, pc ProviderCfg, accountID, gatewayID string) {
	pc.Connected = true
	cfg.Providers[providerID] = pc
	if providerID == "cloudflare" {
		if accountID != "" {
			cfg.CloudflareAccountID = accountID
		}
		if gatewayID != "" {
			cfg.CloudflareGatewayID = gatewayID
		}
	}
	_ = cfg.save()
}
