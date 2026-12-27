package main

/* v1.2 "Infinity": rotação com mocks (429 -> próxima fonte), cooldown
   que pula e volta, Cloudflare embutida com mock (URL com Account ID,
   Bearer, header do AI Gateway, chave nunca vaza), connect que testa
   de verdade (falha não salva / saveAnyway salva), disconnect apaga,
   catálogo com 25 Ready + tiers, Cerebras trial rotulada, select do
   Infinity e migração que não força quem já tinha modelo. Tudo com
   FREECODE_HOME temporário e httptest — nada sai pra rede. */

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func v12TestServer(t *testing.T) (*server, http.Handler) {
	t.Helper()
	t.Setenv("FREECODE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg := defaultConfig()
	cfg.ProjectDir = t.TempDir()
	cfg.SetupDone = true
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	s.remote.load()
	return s, s.routes()
}

func v12Post(t *testing.T, h http.Handler, path string, body any) (map[string]any, string) {
	t.Helper()
	data, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", path, bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out, rec.Body.String()
}

func v12Get(t *testing.T, h http.Handler, path string) (map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return out, rec.Body.String()
}

type v12Req struct {
	Path, Model, Auth, Gateway string
}

// v12Mock: provedor OpenAI-compatível falso; fn decide por modelo.
func v12Mock(t *testing.T, fn func(model string, w http.ResponseWriter, r *http.Request)) (*httptest.Server, *[]v12Req) {
	t.Helper()
	var mu sync.Mutex
	reqs := &[]v12Req{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var in struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(body, &in)
		mu.Lock()
		*reqs = append(*reqs, v12Req{r.URL.Path, in.Model, r.Header.Get("Authorization"), r.Header.Get("cf-aig-gateway-id")})
		mu.Unlock()
		fn(in.Model, w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, reqs
}

func v12OK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []map[string]any{{"message": map[string]any{"role": "assistant", "content": "ok"}}},
		"usage":   map[string]any{"prompt_tokens": 5, "completion_tokens": 1},
	})
}

func TestV12VersionCatalogTiersCerebras(t *testing.T) {
	if Version != "v1.2.1-beta" {
		t.Fatalf("versão deveria ser v1.2.1-beta, veio %s", Version)
	}
	readyByProv := map[string]int{}
	for _, m := range Catalog {
		if m.Ready {
			readyByProv[m.Provider]++
		}
		switch m.Tier {
		case "codigo", "rapido", "contexto", "geral":
		default:
			t.Fatalf("modelo %s/%s sem tier válido: %q", m.Provider, m.ID, m.Tier)
		}
	}
	if got := readyModelCount(); got != 25 {
		t.Fatalf("Ready deveria ser 25, veio %d (%v)", got, readyByProv)
	}
	if readyByProv["pollinations"] != 1 || readyByProv["kilo"] != 14 || readyByProv["ovh"] != 10 {
		t.Fatalf("Ready por provedor errado: %v", readyByProv)
	}
	for _, id := range []string{"upstage/solar-mini-4-5-free", "nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free", "openrouter/free", "reflection/beam-contributor", "stealth/glyph-cluster"} {
		m := catalogModel("kilo", id)
		if m == nil || !m.Ready || m.NeedKey {
			t.Fatalf("novo Ready do Kilo faltando/errado: %s %+v", id, m)
		}
	}
	if m := catalogModel("kilo", "recursive/flint-v1.1:free"); m.Tier != "codigo" {
		t.Fatalf("Flint deveria ser tier codigo, veio %s", m.Tier)
	}
	if m := catalogModel("kilo", "upstage/solar-mini-4-5-free"); m.Tier != "contexto" {
		t.Fatalf("Solar (524K) deveria ser tier contexto, veio %s", m.Tier)
	}
	if m := catalogModel("kilo", "liquid/lfm-3-1.7b:free"); m.Tier != "rapido" {
		t.Fatalf("LFM deveria ser tier rapido, veio %s", m.Tier)
	}
	// Infinity no catálogo sem inflar a contagem de Ready
	inf := catalogModel("infinity", "infinity-auto")
	if inf == nil || inf.Ready || inf.NeedKey || !inf.Default {
		t.Fatalf("entrada Infinity do catálogo errada: %+v", inf)
	}
	// Cerebras: trial honesto, fora da promessa free
	preset, known := presetKnown("cerebras")
	if !known || !preset.NeedKey || preset.BaseURL != "https://api.cerebras.ai/v1" ||
		!strings.Contains(strings.ToLower(preset.Desc), "trial") ||
		!strings.Contains(preset.Desc, "NÃO é grátis permanente") {
		t.Fatalf("preset Cerebras errado: %+v", preset)
	}
	for _, id := range []string{"gpt-oss-120b", "qwen-3.8-27b", "inkling-2-small"} {
		m := catalogModel("cerebras", id)
		if m == nil || m.Free || !m.NeedKey || m.Ready ||
			!strings.Contains(strings.ToLower(m.Note), "trial") ||
			!strings.Contains(m.Note, "NÃO é free permanente") {
			t.Fatalf("modelo Cerebras deveria ser trial rotulado: %s %+v", id, m)
		}
	}
	// Cloudflare: limites reais na nota e no preset
	cf := catalogModel("cloudflare", "@cf/openai/gpt-oss-20b")
	if cf == nil || !strings.Contains(cf.Note, "10.000 Neurons/dia") ||
		!strings.Contains(cf.Note, "00:00 UTC") || !strings.Contains(cf.Note, "Não é ilimitado") {
		t.Fatalf("nota Cloudflare sem limites reais: %+v", cf)
	}
	cfp, _ := presetKnown("cloudflare")
	if !strings.Contains(cfp.Desc, "00:00 UTC") || strings.Contains(cfp.Desc, "{account_id} no endpoint") {
		t.Fatalf("desc do preset Cloudflare desatualizada: %q", cfp.Desc)
	}
}

func TestV12InfinityRotation429(t *testing.T) {
	t.Setenv("FREECODE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	mock, reqs := v12Mock(t, func(model string, w http.ResponseWriter, r *http.Request) {
		if strings.Contains(model, "lightning") {
			w.Header().Set("Retry-After", "90")
			w.WriteHeader(429)
			_, _ = w.Write([]byte(`{"error":"rate limited"}`))
			return
		}
		v12OK(w)
	})
	cfg := defaultConfig() // usuário novo: Infinity
	cfg.ProjectDir = t.TempDir()
	cfg.Providers["nvidia"] = ProviderCfg{BaseURL: mock.URL + "/v1", APIKey: "nvapi-teste", Model: "nvidia/nemotron-3.5-lightning-30b-a3b", Connected: true}
	cfg.Providers["gemini"] = ProviderCfg{BaseURL: mock.URL + "/v1", APIKey: "gemini-teste", Model: "gemini-3.8-flash", Connected: true}
	for _, id := range []string{"kilo", "ovh", "pollinations"} {
		pc := cfg.Providers[id]
		pc.BaseURL = mock.URL + "/v1"
		cfg.Providers[id] = pc
	}
	cands := providerCandidatesFor(cfg, "", "")
	if len(cands) == 0 || cands[0].ID != "nvidia" || cands[1].ID != "gemini" {
		t.Fatalf("fila Infinity deveria começar nvidia->gemini: %+v", cands)
	}
	if len(cands) > infinityMaxCand {
		t.Fatalf("fila passou do teto: %d", len(cands))
	}

	var events []AgentEvent
	answer, _, err := runAgent(cfg, nil, "diga ok", agentOptions{},
		func(ApprovalRequest) bool { return true },
		func(ev AgentEvent) { events = append(events, ev) })
	if err != nil || answer != "ok" {
		t.Fatalf("rotação 429->próximo falhou: answer=%q err=%v reqs=%+v", answer, err, *reqs)
	}
	var sawSwap, sawWho bool
	for _, ev := range events {
		if ev.Type == "info" && strings.Contains(ev.Text, "Infinity:") && strings.Contains(ev.Text, "cooldown") {
			sawSwap = true
		}
		if ev.Type == "info" && strings.Contains(ev.Text, "quem respondeu foi") {
			sawWho = true
		}
	}
	if !sawSwap || !sawWho {
		t.Fatalf("avisos discretos do Infinity faltando: %+v", events)
	}
	// estado persistido: nvidia em cooldown (Retry-After 90s), gemini ok
	stats := loadInfinityFile().Providers
	nv, gm := stats["nvidia"], stats["gemini"]
	if nv == nil || nv.Failures != 1 || nv.LastError != "rate_limit" || nv.CooldownUntil == "" {
		t.Fatalf("stats nvidia errados: %+v", nv)
	}
	until, _ := time.Parse(time.RFC3339, nv.CooldownUntil)
	if d := time.Until(until); d < 60*time.Second || d > 120*time.Second {
		t.Fatalf("cooldown deveria respeitar Retry-After 90s, veio %v", d)
	}
	if gm == nil || gm.Successes != 1 || gm.Tokens != 6 || gm.CooldownUntil != "" {
		t.Fatalf("stats gemini errados: %+v", gm)
	}
	// próxima fila: nvidia (cooldown) sai da frente
	cands = providerCandidatesFor(cfg, "", "")
	if cands[0].ID != "gemini" {
		t.Fatalf("cooldown deveria pular a nvidia: %+v", cands)
	}
	// arquivo 0600
	fi, err := os.Stat(infinityStatePath())
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("infinity.json deveria existir 0600: %v %v", fi, err)
	}
}

func TestV12CooldownSkipsAndReturns(t *testing.T) {
	t.Setenv("FREECODE_HOME", t.TempDir())
	cfg := defaultConfig()
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	old := infinityNow
	infinityNow = func() time.Time { return now }
	defer func() { infinityNow = old }()

	recordInfinityFailure("kilo", &ProviderError{Kind: "rate_limit", Msg: "limite"})
	cands := infinityCandidates(cfg)
	if len(cands) == 0 || cands[0].ID == "kilo" {
		t.Fatalf("kilo em cooldown deveria sair da frente: %+v", cands)
	}
	// 61s depois (cooldown de 60s vencido): volta sozinho pra frente
	now = now.Add(61 * time.Second)
	cands = infinityCandidates(cfg)
	if cands[0].ID != "kilo" || cands[0].PC.Model != "kilo-auto/free" {
		t.Fatalf("kilo deveria voltar após o cooldown: %+v", cands)
	}
	// regras de cooldown por tipo
	base := time.Date(2026, 12, 27, 23, 30, 0, 0, time.UTC)
	if got := cooldownFor("groq", &ProviderError{Kind: "needs_key"}, base); !got.Equal(base.Add(10 * time.Minute)) {
		t.Fatalf("needs_key deveria ser 10min: %v", got)
	}
	if got := cooldownFor("groq", &ProviderError{Kind: "unavailable"}, base); !got.Equal(base.Add(2 * time.Minute)) {
		t.Fatalf("unavailable deveria ser 2min: %v", got)
	}
	if got := cooldownFor("groq", &ProviderError{Kind: "network"}, base); !got.Equal(base.Add(2 * time.Minute)) {
		t.Fatalf("network deveria ser 2min: %v", got)
	}
	// Cloudflare cota diária: até o próximo 00:00 UTC
	cfErr := &ProviderError{Kind: "rate_limit", Msg: "limite", Detail: `{"errors":[{"code":4006,"message":"neurons quota daily exceeded"}]}`}
	if got := cooldownFor("cloudflare", cfErr, base); !got.Equal(time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("cota diária Cloudflare deveria ir até 00:00 UTC: %v", got)
	}
	if parseRetryAfter("45") != 45*time.Second || parseRetryAfter("") != 0 {
		t.Fatalf("parseRetryAfter errado")
	}
	// modelo específico: cooldown pula quando há alternativa
	cfg.Provider = "kilo"
	cfg.FallbackOrder = []string{"kilo", "ovh"}
	recordInfinityFailure("kilo", &ProviderError{Kind: "rate_limit", Msg: "limite"})
	cands = providerCandidatesFor(cfg, "", "")
	if len(cands) < 2 || cands[0].ID != "ovh" || cands[len(cands)-1].ID != "kilo" {
		t.Fatalf("fallback específico deveria pular o cooldown: %+v", cands)
	}
	// FallbackEnabled desligado: Infinity só tenta a primeira fonte
	off := false
	cfg.Provider = "infinity"
	cfg.FallbackEnabled = &off
	if cands := infinityCandidates(cfg); len(cands) != 1 {
		t.Fatalf("sem fallback, Infinity deveria ter 1 candidato: %+v", cands)
	}
}

func TestV12CloudflareEmbeddedConnectAndState(t *testing.T) {
	s, h := v12TestServer(t)
	mock, reqs := v12Mock(t, func(model string, w http.ResponseWriter, r *http.Request) { v12OK(w) })
	// BaseURL já salva é respeitada (mock); conta/gateway vêm do pedido
	pc := s.cfg.Providers["cloudflare"]
	pc.BaseURL = mock.URL + "/v1"
	s.cfg.Providers["cloudflare"] = pc

	const account = "abc123def4567890"
	const token = "cf-token-segredo"
	out, raw := v12Post(t, h, "/api/v12/infinity/connect", map[string]any{
		"provider": "cloudflare", "key": token, "accountId": account, "gatewayId": "meu-gateway",
	})
	if out["ok"] != true || out["tested"] != true || out["saved"] != true {
		t.Fatalf("connect Cloudflare deveria testar e salvar: %s", raw)
	}
	if len(*reqs) != 1 || (*reqs)[0].Path != "/v1/chat/completions" ||
		(*reqs)[0].Auth != "Bearer "+token || (*reqs)[0].Gateway != "meu-gateway" {
		t.Fatalf("pedido Cloudflare errado (path/Bearer/gateway): %+v", *reqs)
	}
	if s.cfg.CloudflareAccountID != account || s.cfg.CloudflareGatewayID != "meu-gateway" ||
		!s.cfg.Providers["cloudflare"].Connected || s.cfg.Providers["cloudflare"].GatewayID != "meu-gateway" {
		t.Fatalf("Cloudflare não salvou conta/gateway: %+v", s.cfg)
	}
	// URL efetiva montada do Account ID (endpoint oficial, HTTPS direto)
	resolved := resolvedProviderCfg(s.cfg, "cloudflare",
		ProviderCfg{BaseURL: presetByID("cloudflare").BaseURL, APIKey: token, Model: "@cf/openai/gpt-oss-20b"})
	if resolved.BaseURL != "https://api.cloudflare.com/client/v4/accounts/"+account+"/ai/v1" ||
		chatURL(resolved.BaseURL) != "https://api.cloudflare.com/client/v4/accounts/"+account+"/ai/v1/chat/completions" {
		t.Fatalf("URL efetiva Cloudflare errada: %s", resolved.BaseURL)
	}
	// estado: mascarado, sem vazar token nem Account ID inteiro
	state, rawState := v12Get(t, h, "/api/v12/infinity/state")
	if strings.Contains(rawState, token) || strings.Contains(rawState, account) {
		t.Fatalf("state vazou segredo/conta: %s", rawState)
	}
	cf, _ := state["cloudflare"].(map[string]any)
	if cf["connected"] != true || cf["gatewayId"] != "meu-gateway" ||
		cf["neuronsPerDay"] != float64(10000) || cf["resetUTC"] != "00:00 UTC" ||
		!strings.Contains(cf["accountMasked"].(string), "…") {
		t.Fatalf("bloco cloudflare do state errado: %+v", cf)
	}
	// assistente: primeiro passo explícito, nenhum passo manda instalar
	assistant, _ := state["assistant"].([]any)
	var cfSteps []any
	for _, a := range assistant {
		entry := a.(map[string]any)
		steps, _ := entry["steps"].([]any)
		for _, step := range steps {
			text := strings.ToLower(step.(string))
			for _, banned := range []string{"wrangler", "cloudflared", "npm install", "instale o", "baixe o programa"} {
				if strings.Contains(text, banned) {
					t.Fatalf("passo do assistente manda instalar programa (%s): %q", entry["id"], step)
				}
			}
		}
		if entry["id"] == "cloudflare" {
			cfSteps = steps
			if entry["needsAccountId"] != true || entry["needsGateway"] != true {
				t.Fatalf("assistente Cloudflare sem flags: %+v", entry)
			}
		}
	}
	wantFirst := "A Cloudflare já vem embutida no FreeCode — não precisa instalar nenhum programa. Só criar a conta grátis e colar Account ID + token."
	if len(cfSteps) == 0 || cfSteps[0] != wantFirst {
		t.Fatalf("primeiro passo Cloudflare errado: %v", cfSteps)
	}
	// publicState também não vaza
	pub, _ := json.Marshal(s.cfg.publicState())
	if strings.Contains(string(pub), token) || strings.Contains(string(pub), account) {
		t.Fatalf("publicState vazou segredo/conta")
	}
}

func TestV12CloudflareMigrationFromSavedURL(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	saved := map[string]any{
		"provider": "cloudflare",
		"providers": map[string]any{
			"cloudflare": map[string]any{
				"baseURL":   "https://api.cloudflare.com/client/v4/accounts/contaantiga123/ai/v1",
				"apiKey":    "token-antigo",
				"model":     "@cf/openai/gpt-oss-20b",
				"connected": true,
			},
		},
	}
	data, _ := json.Marshal(saved)
	if err := os.WriteFile(filepath.Join(home, "config.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := loadConfig()
	if cfg.CloudflareAccountID != "contaantiga123" {
		t.Fatalf("migração deveria extrair o Account ID da URL salva: %q", cfg.CloudflareAccountID)
	}
	if cfg.Provider != "cloudflare" || !cfg.configured() || cfg.needsKeyNow() {
		t.Fatalf("Cloudflare migrada deveria estar configurada: provider=%s configured=%v", cfg.Provider, cfg.configured())
	}
	if !providerConnected(cfg, "cloudflare") {
		t.Fatalf("Cloudflare migrada deveria contar como conectada")
	}
}

func TestV12ConnectFailSaveAnywayDisconnect(t *testing.T) {
	s, h := v12TestServer(t)
	mock, _ := v12Mock(t, func(model string, w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Authorization"), "boa") {
			v12OK(w)
			return
		}
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":"invalid api key"}`))
	})
	pc := s.cfg.Providers["groq"]
	pc.BaseURL = mock.URL + "/v1"
	s.cfg.Providers["groq"] = pc

	// falha: testa de verdade e NÃO salva
	out, raw := v12Post(t, h, "/api/v12/infinity/connect", map[string]any{
		"provider": "groq", "key": "chave-ruim-segredo",
	})
	if out["ok"] != false || out["tested"] != true || out["saved"] != false {
		t.Fatalf("connect com chave ruim deveria falhar sem salvar: %s", raw)
	}
	if strings.Contains(raw, "chave-ruim-segredo") {
		t.Fatalf("resposta vazou a chave")
	}
	if s.cfg.Providers["groq"].APIKey != "" || s.cfg.Providers["groq"].Connected {
		t.Fatalf("falha não pode salvar: %+v", s.cfg.Providers["groq"])
	}
	// saveAnyway: salva mesmo com teste falhando
	out, raw = v12Post(t, h, "/api/v12/infinity/connect", map[string]any{
		"provider": "groq", "key": "chave-ruim-segredo", "saveAnyway": true,
	})
	if out["ok"] != false || out["saved"] != true || s.cfg.Providers["groq"].APIKey == "" {
		t.Fatalf("saveAnyway deveria salvar: %s", raw)
	}
	// testOnly com chave boa: ok, mas não salva por cima
	out, raw = v12Post(t, h, "/api/v12/infinity/connect", map[string]any{
		"provider": "groq", "key": "chave-boa", "testOnly": true,
	})
	if out["ok"] != true || out["saved"] != false || s.cfg.Providers["groq"].APIKey != "chave-ruim-segredo" {
		t.Fatalf("testOnly não pode salvar: %s", raw)
	}
	// disconnect apaga a chave
	out, raw = v12Post(t, h, "/api/v12/infinity/disconnect", map[string]any{"provider": "groq"})
	if out["ok"] != true || s.cfg.Providers["groq"].APIKey != "" || s.cfg.Providers["groq"].Connected {
		t.Fatalf("disconnect deveria apagar a chave: %s", raw)
	}
	// disconnect Cloudflare apaga token + conta + gateway
	s.cfg.CloudflareAccountID = "conta123456789"
	s.cfg.CloudflareGatewayID = "gw"
	cfpc := s.cfg.Providers["cloudflare"]
	cfpc.APIKey, cfpc.Connected, cfpc.GatewayID = "tok", true, "gw"
	s.cfg.Providers["cloudflare"] = cfpc
	out, _ = v12Post(t, h, "/api/v12/infinity/disconnect", map[string]any{"provider": "cloudflare"})
	if out["ok"] != true || s.cfg.CloudflareAccountID != "" || s.cfg.CloudflareGatewayID != "" ||
		s.cfg.Providers["cloudflare"].APIKey != "" || s.cfg.Providers["cloudflare"].GatewayID != "" {
		t.Fatalf("disconnect Cloudflare deveria apagar tudo: %+v", s.cfg)
	}
}

func TestV12SelectInfinityDefaultAndMigration(t *testing.T) {
	s, h := v12TestServer(t)
	// instalação nova: Infinity é o padrão e já está configurado
	if s.cfg.Provider != "infinity" || s.cfg.activeProvider().Model != "infinity-auto" || !s.cfg.configured() || s.cfg.needsKeyNow() {
		t.Fatalf("default novo deveria ser Infinity configurado: %s/%s", s.cfg.Provider, s.cfg.activeProvider().Model)
	}
	// quem tinha outro modelo troca e volta pelo select-model existente
	s.cfg.Provider = "kilo"
	out, raw := v12Post(t, h, "/api/select-model", map[string]any{"provider": "infinity", "model": "infinity-auto"})
	if out["provider"] != "infinity" || out["configured"] != true {
		t.Fatalf("select Infinity falhou: %s", raw)
	}
	inf, _ := out["infinity"].(map[string]any)
	if inf["readyModels"] != float64(25) || inf["activeSources"].(float64) < 3 {
		t.Fatalf("resumo infinity do publicState errado: %+v", inf)
	}
	// migração: config salva com modelo próprio NÃO é forçada pro Infinity
	home := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	data, _ := json.Marshal(map[string]any{
		"provider":  "kilo",
		"recents":   []string{"kilo/kilo-auto/free"},
		"providers": map[string]any{"kilo": map[string]any{"baseURL": "https://ai-gateway.kilo.ai/api/v1", "model": "kilo-auto/free"}},
	})
	if err := os.WriteFile(filepath.Join(home, "config.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := loadConfig()
	if cfg.Provider != "kilo" || cfg.DefaultProvider == "infinity" {
		t.Fatalf("migração forçou Infinity em quem já tinha modelo: provider=%s default=%s", cfg.Provider, cfg.DefaultProvider)
	}
	for _, id := range cfg.FallbackOrder {
		if id == "infinity" {
			t.Fatalf("infinity não pode entrar na FallbackOrder")
		}
	}
	foundCerebras := false
	for _, id := range cfg.FallbackOrder {
		if id == "cerebras" {
			foundCerebras = true
		}
	}
	if !foundCerebras {
		t.Fatalf("cerebras deveria entrar na FallbackOrder migrada")
	}
}

func TestV12StateShape(t *testing.T) {
	s, h := v12TestServer(t)
	pc := s.cfg.Providers["nvidia"]
	pc.APIKey = "nvapi-segredo-total"
	pc.Connected = true
	s.cfg.Providers["nvidia"] = pc

	state, raw := v12Get(t, h, "/api/v12/infinity/state")
	if strings.Contains(raw, "nvapi-segredo-total") {
		t.Fatalf("state vazou chave")
	}
	if state["version"] != "v1.2.1-beta" || state["readyModels"] != float64(25) ||
		state["totalSources"] != float64(15) || state["connectedKeyProviders"] != float64(1) {
		t.Fatalf("state topo errado: %s", raw)
	}
	if !strings.Contains(state["honest"].(string), "não é ilimitado") {
		t.Fatalf("honest sem a parte honesta: %v", state["honest"])
	}
	providers, _ := state["providers"].([]any)
	if len(providers) != 15 {
		t.Fatalf("providers deveria ter 15 fontes: %d", len(providers))
	}
	byID := map[string]map[string]any{}
	for _, p := range providers {
		entry := p.(map[string]any)
		byID[entry["id"].(string)] = entry
		for _, field := range []string{"name", "connected", "needKey", "status", "model", "quotaLabel", "resetLabel", "requests", "successes", "failures", "lastError", "cooldownUntil", "lastUsed"} {
			if _, ok := entry[field]; !ok {
				t.Fatalf("provider %s sem campo %s", entry["id"], field)
			}
		}
	}
	if byID["kilo"]["status"] != "ativo" || byID["nvidia"]["status"] != "ativo" ||
		byID["gemini"]["status"] != "sem-chave" || byID["ollama"]["status"] != "local" ||
		byID["cerebras"]["status"] != "sem-chave" ||
		!strings.Contains(byID["cerebras"]["quotaLabel"].(string), "não é free permanente") ||
		byID["cloudflare"]["resetLabel"] != "00:00 UTC" {
		t.Fatalf("status/quota errados: kilo=%v gemini=%v ollama=%v cerebras=%v",
			byID["kilo"]["status"], byID["gemini"]["status"], byID["ollama"]["status"], byID["cerebras"])
	}
	assistant, _ := state["assistant"].([]any)
	wantIDs := []string{"cloudflare", "nvidia", "gemini", "groq", "openrouter", "cohere", "zai", "sambanova", "cerebras"}
	if len(assistant) != len(wantIDs) {
		t.Fatalf("assistant deveria ter %d provedores: %d", len(wantIDs), len(assistant))
	}
	for i, id := range wantIDs {
		entry := assistant[i].(map[string]any)
		if entry["id"] != id || entry["url"] == "" || entry["limit"] == "" {
			t.Fatalf("assistant[%d] errado: %+v", i, entry)
		}
		if steps, _ := entry["steps"].([]any); len(steps) < 3 {
			t.Fatalf("assistant %s com poucos passos", id)
		}
	}
	if assistant[len(assistant)-1].(map[string]any)["trial"] != true {
		t.Fatalf("cerebras no assistant deveria ser trial=true")
	}
}
