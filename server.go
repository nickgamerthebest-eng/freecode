package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"
)

//go:embed web
var webFS embed.FS

type server struct {
	cfg       *Config
	history   []Message
	lastPlan  string
	historyMu sync.Mutex
	pending   map[string]chan bool
	pendingMu sync.Mutex
	counter   int
	remote    *remoteState
	hubMu     sync.Mutex
	hub       map[chan AgentEvent]bool
}

// broadcast manda um evento pra janela do desktop (hub SSE /api/events):
// aprovações de tarefas remotas, diffs e terminal aparecem lá.
func (s *server) broadcast(ev AgentEvent) {
	s.hubMu.Lock()
	defer s.hubMu.Unlock()
	for ch := range s.hub {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (s *server) approver(emit func(AgentEvent)) Approver {
	return func(req ApprovalRequest) bool {
		s.pendingMu.Lock()
		s.counter++
		id := fmt.Sprintf("appr-%d", s.counter)
		ch := make(chan bool, 1)
		s.pending[id] = ch
		s.pendingMu.Unlock()
		// Espelha na caixa "Precisa de você": se fechar a janela, a
		// aprovação espera lá (e no daemon) em vez de expirar calada.
		item := inboxAdd(inboxItem{Kind: "approval", Title: req.Title, Detail: req.Detail, Diff: req.Diff, Path: req.Path, AgentName: req.AgentName, Source: "app", Status: "pending"})
		emit(AgentEvent{Type: "approval", ID: id, Kind: req.Kind, Title: req.Title, Detail: req.Detail, Diff: req.Diff, Path: req.Path, AgentName: req.AgentName, Role: req.Role})
		deadline := time.Now().Add(24 * time.Hour)
		for {
			select {
			case ok := <-ch:
				inboxResolve(item.ID, ok)
				return ok
			case <-time.After(2 * time.Second):
				for _, it := range inboxList() {
					if it.ID == item.ID && it.Status == "approved" {
						return true
					}
					if it.ID == item.ID && it.Status == "rejected" {
						return false
					}
				}
				if time.Now().After(deadline) {
					inboxResolve(item.ID, false)
					return false
				}
			}
		}
	}
}

func historySnapshot(s *server) []Message {
	s.historyMu.Lock()
	defer s.historyMu.Unlock()
	return append([]Message(nil), s.history...)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	web, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		st := s.cfg.publicState()
		// FREECODE_FAST_SETUP=1 acelera o download simulado (testes/dev).
		st["fastSetup"] = os.Getenv("FREECODE_FAST_SETUP") == "1"
		writeJSON(w, st)
	})

	// Escolher modelo no seletor (atualiza recentes)
	mux.HandleFunc("/api/select-model", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Provider string `json:"provider"`
			Model    string `json:"model"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Provider == "" || in.Model == "" {
			http.Error(w, "provedor/modelo vazios", 400)
			return
		}
		// v1.2: Infinity é provedor pseudo selecionável aqui mesmo
		// (provider "infinity", model "infinity-auto"), sem endpoint.
		if in.Provider == infinityProviderID {
			in.Model = infinityModelID
		}
		s.cfg.Provider = in.Provider
		pc := resolvedProviderCfg(s.cfg, in.Provider, s.cfg.activeProvider())
		pc.Model = in.Model
		if in.Provider == infinityProviderID {
			pc.BaseURL = ""
		}
		s.cfg.Providers[in.Provider] = pc
		s.cfg.touchRecent(in.Provider, in.Model)
		_ = s.cfg.save()
		writeJSON(w, s.cfg.publicState())
	})

	// Reset de fábrica: apaga tudo, como se nunca tivesse entrado.
	mux.HandleFunc("/api/factory-reset", func(w http.ResponseWriter, r *http.Request) {
		s.historyMu.Lock()
		s.history = nil
		s.historyMu.Unlock()
		if err := factoryReset(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.stopRemote()
		s.remote.mu.Lock()
		s.remote.sessions = nil
		s.remote.histories = map[string][]Message{}
		s.remote.mu.Unlock()
		*s.cfg = *defaultConfig()
		writeJSON(w, s.cfg.publicState())
	})

	// Setup de primeira vez + salvar configurações (mesmo formato)
	saveSettings := func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Lang            string            `json:"lang"`
			Provider        string            `json:"provider"`
			BaseURL         string            `json:"baseURL"`
			APIKey          string            `json:"apiKey"`
			Model           string            `json:"model"`
			Effort          string            `json:"effort"`
			Mode            string            `json:"mode"`
			VoiceOut        *bool             `json:"voiceOut"`
			VoiceRate       float64           `json:"voiceRate"`
			Animations      *bool             `json:"animations"`
			DefaultProvider string            `json:"defaultProvider"`
			DefaultModel    string            `json:"defaultModel"`
			DefaultEffort   string            `json:"defaultEffort"`
			Permissions     map[string]string `json:"permissions"`
			ProjectDir      string            `json:"projectDir"`
			MCPServers      []MCPServerCfg    `json:"mcpServers"`
			SetupDone       bool              `json:"setupDone"`
			AlwaysAllow     *bool             `json:"alwaysAllow"`
			ConfirmAlways   bool              `json:"confirmAlways"`
			FallbackEnabled *bool             `json:"fallbackEnabled"`
			FallbackOrder   []string          `json:"fallbackOrder"`
			UpdateURL       string            `json:"updateURL"`
			Disconnect      string            `json:"disconnect"` // id do provedor pra desconectar (apaga chave)
			AgentParallel   int               `json:"agentParallel"`
			GitHubAPIBase   string            `json:"githubApiBase"`
			// v1.2 Cloudflare embutida (Account ID monta o endpoint)
			CloudflareAccountID string `json:"cloudflareAccountId"`
			CloudflareGatewayID string `json:"cloudflareGatewayId"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "json inválido", 400)
			return
		}
		if in.Lang != "" {
			s.cfg.Lang = in.Lang
		}
		if in.Provider != "" {
			s.cfg.Provider = in.Provider
		}
		if in.Effort != "" {
			s.cfg.Effort = in.Effort
		}
		if in.Mode != "" {
			s.cfg.Mode = in.Mode
		}
		if in.VoiceOut != nil {
			s.cfg.VoiceOut = *in.VoiceOut
		}
		if in.MCPServers != nil {
			// Merge: publicState não devolve valores de env; reenviar a
			// lista (tela antiga de MCP) não pode apagar env/disabled/
			// catalogId/approved de quem já estava configurado.
			merged := make([]MCPServerCfg, 0, len(in.MCPServers))
			kept := map[string]bool{}
			for _, srv := range in.MCPServers {
				kept[srv.Name] = true
				for _, old := range s.cfg.MCPServers {
					if old.Name == srv.Name {
						if len(srv.Env) == 0 {
							srv.Env = old.Env
						}
						if srv.CatalogID == "" {
							srv.CatalogID = old.CatalogID
						}
						srv.Disabled = old.Disabled
						srv.Approved = old.Approved
					}
				}
				merged = append(merged, srv)
			}
			for _, old := range s.cfg.MCPServers {
				if !kept[old.Name] {
					stopMCPClient(old.Name)
				}
			}
			s.cfg.MCPServers = merged
		}
		if in.VoiceRate > 0 {
			s.cfg.VoiceRate = in.VoiceRate
		}
		if in.Animations != nil {
			s.cfg.Animations = in.Animations
		}
		if in.DefaultProvider != "" {
			s.cfg.DefaultProvider = in.DefaultProvider
		}
		if in.DefaultModel != "" {
			s.cfg.DefaultModel = in.DefaultModel
		}
		if in.DefaultEffort != "" {
			s.cfg.DefaultEffort = in.DefaultEffort
		}
		for k, v := range in.Permissions {
			if s.cfg.Permissions == nil {
				s.cfg.Permissions = map[string]string{}
			}
			s.cfg.Permissions[k] = v
		}
		if in.ProjectDir != "" {
			s.cfg.ProjectDir = in.ProjectDir
		}
		if in.SetupDone {
			s.cfg.SetupDone = true
		}
		if in.AlwaysAllow != nil {
			if *in.AlwaysAllow && !s.cfg.AlwaysAllow && !in.ConfirmAlways {
				http.Error(w, "ativar o Sempre permitir exige confirmação explícita", 400)
				return
			}
			s.cfg.AlwaysAllow = *in.AlwaysAllow
		}
		if in.FallbackEnabled != nil {
			s.cfg.FallbackEnabled = in.FallbackEnabled
		}
		if len(in.FallbackOrder) > 0 {
			s.cfg.FallbackOrder = in.FallbackOrder
		}
		if in.UpdateURL != "" {
			s.cfg.UpdateURL = in.UpdateURL
		}
		if in.AgentParallel >= 1 && in.AgentParallel <= 5 {
			s.cfg.AgentParallel = in.AgentParallel
		}
		if in.GitHubAPIBase != "" {
			s.cfg.GitHubAPIBase = in.GitHubAPIBase
		}
		if in.CloudflareAccountID != "" {
			s.cfg.CloudflareAccountID = in.CloudflareAccountID
		}
		if in.CloudflareGatewayID != "" {
			s.cfg.CloudflareGatewayID = in.CloudflareGatewayID
		}
		if in.Disconnect != "" {
			pc := s.cfg.Providers[in.Disconnect]
			pc.APIKey = ""
			pc.Connected = false
			if in.Disconnect == "cloudflare" {
				pc.GatewayID = ""
				pc.BaseURL = presetByID("cloudflare").BaseURL
				s.cfg.CloudflareAccountID = ""
				s.cfg.CloudflareGatewayID = ""
			}
			s.cfg.Providers[in.Disconnect] = pc
			// Se era o provedor em uso, volta pro grátis sem chave
			if s.cfg.Provider == in.Disconnect {
				s.cfg.Provider = "pollinations"
				pp := s.cfg.Providers["pollinations"]
				pp.Model = "openai"
				s.cfg.Providers["pollinations"] = pp
			}
			if err := s.cfg.save(); err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			writeJSON(w, s.cfg.publicState())
			return
		}
		// Atualiza o provedor ativo (chave vazia = manter a salva)
		pc := s.cfg.activeProvider()
		if in.BaseURL != "" {
			pc.BaseURL = in.BaseURL
		}
		if in.Model != "" {
			pc.Model = in.Model
		}
		if in.APIKey != "" {
			pc.APIKey = in.APIKey
		}
		if s.cfg.Provider == "cloudflare" {
			// Account ID colado na BaseURL antiga vira campo próprio;
			// placeholder + Account ID conhecido monta o endpoint real.
			if s.cfg.CloudflareAccountID == "" {
				s.cfg.CloudflareAccountID = cloudflareAccountFromURL(pc.BaseURL)
			}
			pc = resolvedProviderCfg(s.cfg, "cloudflare", pc)
		}
		if s.cfg.Provider == infinityProviderID {
			pc.BaseURL = ""
			pc.Model = infinityModelID
		}
		// Salvar em API Keys conecta o provedor: ele passa a aparecer no
		// seletor. Provedor de chave só conecta com chave presente.
		if presetByID(s.cfg.Provider).NeedKey {
			pc.Connected = pc.APIKey != ""
		} else {
			pc.Connected = true
		}
		s.cfg.Providers[s.cfg.Provider] = pc
		if err := s.cfg.save(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		writeJSON(w, s.cfg.publicState())
	}
	mux.HandleFunc("/api/setup", saveSettings)
	mux.HandleFunc("/api/config", saveSettings)

	mux.HandleFunc("/api/approve", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID    string `json:"id"`
			Allow bool   `json:"allow"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.pendingMu.Lock()
		ch, ok := s.pending[in.ID]
		delete(s.pending, in.ID)
		s.pendingMu.Unlock()
		if ok {
			ch <- in.Allow
		}
		writeJSON(w, map[string]any{"ok": ok})
	})

	mux.HandleFunc("/api/mcp/test", func(w http.ResponseWriter, r *http.Request) {
		var srv MCPServerCfg
		if json.NewDecoder(r.Body).Decode(&srv) != nil {
			http.Error(w, "json inválido", 400)
			return
		}
		client, err := getMCPClient(srv)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		var names []string
		for _, t := range client.tools {
			names = append(names, t.Name)
		}
		writeJSON(w, map[string]any{"ok": true, "tools": names})
	})

	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Message     string   `json:"message"`
			Effort      string   `json:"effort"`
			Mode        string   `json:"mode"`
			Provider    string   `json:"provider"`
			Model       string   `json:"model"`
			Attachments []string `json:"attachments"`
			Images      []string `json:"images"`
			SessionID   string   `json:"sessionId"` // v1.7 sessões paralelas
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Message == "" {
			http.Error(w, "mensagem vazia", 400)
			return
		}
		if in.Effort != "" {
			s.cfg.Effort = in.Effort
		}
		if in.Mode != "" {
			s.cfg.Mode = in.Mode
		}
		if in.Provider != "" {
			s.cfg.Provider = in.Provider
			pc := s.cfg.activeProvider()
			if in.Model != "" {
				pc.Model = in.Model
				s.cfg.Providers[s.cfg.Provider] = pc
			}
		}
		_ = s.cfg.save()

		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)
		var emitMu sync.Mutex
		emit := func(ev AgentEvent) {
			emitMu.Lock()
			defer emitMu.Unlock()
			data, _ := json.Marshal(ev)
			fmt.Fprintf(w, "data: %s\n\n", data)
			if flusher != nil {
				flusher.Flush()
			}
		}

		userText := in.Message
		if userText == "/start" {
			s.historyMu.Lock()
			plan := s.lastPlan
			s.historyMu.Unlock()
			if in.SessionID != "" {
				if sess, ok := v17SessaoGet(in.SessionID); ok && sess.Plano != "" {
					plan = sess.Plano
				}
			}
			if plan == "" {
				emit(AgentEvent{Type: "info", Text: "Ainda não há plano pra executar. Troque pro modo Plan, peça o plano e depois digite /start."})
				return
			}
			s.cfg.Mode = "build"
			_ = s.cfg.save()
			emit(AgentEvent{Type: "mode", Text: "build"})
			userText = "Execute agora, passo a passo, o plano que você apresentou. Plano:\n\n" + plan + "\n\nSiga os passos na ordem, pedindo aprovação nas ações que exigem, e no fim resuma o que foi feito."
		}
		if len(in.Images) > 0 && !modelVision(s.cfg.Provider, s.cfg.activeProvider().Model) {
			emit(AgentEvent{Type: "error", Text: "O modelo atual (" + s.cfg.activeProvider().Model + ") não enxerga imagem, então não vou fingir que vi. Troque pra um modelo com visão no seletor (ex.: Gemma 4 no OpenRouter, com chave grátis) ou envie sem a imagem."})
			return
		}
		if expanded, mentions := expandPowerMentionsWithHistory(s.cfg, historySnapshot(s), userText); len(mentions) > 0 {
			userText = expanded
		}
		if len(in.Attachments) > 0 {
			userText += attachFilesContext(s.cfg.projectDir(), in.Attachments)
		}
		if !s.cfg.configured() {
			emit(AgentEvent{Type: "needs_api", Text: "Esse modelo precisa de chave pra responder. Abra Configurações → API Keys e cole sua chave grátis — ou troque pro modelo Pollinations no seletor, que já funciona sem chave."})
			return
		}

		// v1.7: sessão paralela usa o histórico dela, sem misturar.
		var sessaoParalela *v17Sessao
		s.historyMu.Lock()
		history := s.history
		s.historyMu.Unlock()
		if in.SessionID != "" {
			if sess, ok := v17SessaoGet(in.SessionID); ok {
				cp := sess
				sessaoParalela = &cp
				history = sess.Mensagens
			}
		}

		planText := ""
		captureEmit := func(ev AgentEvent) {
			if ev.Type == "plan" {
				planText = ev.Text
			}
			emit(ev)
		}
		_, newHistory, err := runAgent(s.cfg, history, userText, agentOptions{Skill: s.cfg.ActiveSkill, Images: in.Images}, s.approver(captureEmit), captureEmit)
		if err != nil {
			emit(AgentEvent{Type: "error", Text: err.Error()})
			return
		}
		if sessaoParalela != nil {
			sessaoParalela.Mensagens = newHistory
			if planText != "" {
				sessaoParalela.Plano = planText
			}
			v17SessaoSalvar(*sessaoParalela)
		} else {
			s.historyMu.Lock()
			s.history = newHistory
			if planText != "" {
				s.lastPlan = planText
			}
			s.historyMu.Unlock()
		}
	})

	// Restaurar uma conversa salva na lateral (sessões)
	mux.HandleFunc("/api/restore-history", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Messages []Message `json:"messages"`
			Plan     string    `json:"plan"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.historyMu.Lock()
		s.history = in.Messages
		s.lastPlan = in.Plan
		s.historyMu.Unlock()
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/files", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"files": listProjectFiles(s.cfg.projectDir(), r.URL.Query().Get("q"))})
	})

	mux.HandleFunc("/api/skills", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"skills": listSkills(), "active": s.cfg.ActiveSkill})
	})
	mux.HandleFunc("/api/skill", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		name := skillSlug(in.Name)
		if name == "" || name == "off" {
			s.cfg.ActiveSkill = ""
		} else if findSkill(name) == nil {
			http.Error(w, "skill não encontrada: "+name, 404)
			return
		} else {
			s.cfg.ActiveSkill = name
		}
		_ = s.cfg.save()
		writeJSON(w, s.cfg.publicState())
	})
	mux.HandleFunc("/api/skills/create", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
			Desc string `json:"desc"`
			Body string `json:"body"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			http.Error(w, "json inválido", 400)
			return
		}
		sk, err := createUserSkill(in.Name, in.Desc, in.Body)
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "skill": sk, "skills": listSkills()})
	})

	mux.HandleFunc("/api/rules", func(w http.ResponseWriter, r *http.Request) {
		names, text := projectRules(s.cfg.projectDir())
		writeJSON(w, map[string]any{"active": names, "text": text})
	})

	mux.HandleFunc("/api/compact", func(w http.ResponseWriter, r *http.Request) {
		s.historyMu.Lock()
		compacted, ok := compactHistory(s.history)
		if ok {
			s.history = compacted
		}
		n := len(s.history)
		s.historyMu.Unlock()
		if !ok {
			writeJSON(w, map[string]any{"ok": false, "message": "Conversa ainda curta, nada pra compactar."})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "message": fmt.Sprintf("Conversa compactada: resumo guardado e últimas mensagens na íntegra (%d mensagens agora).", n)})
	})

	mux.HandleFunc("/api/undo", func(w http.ResponseWriter, r *http.Request) {
		msg, err := undoLastCheckpoint()
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "message": "Nada pra desfazer: " + err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "message": msg})
	})

	mux.HandleFunc("/api/usage", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"summary": usageSummary(), "text": usageText()})
	})

	mux.HandleFunc("/api/update/check", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, checkUpdate(s.cfg))
	})

	// Hub de eventos do desktop (aprovações remotas, diff, terminal)
	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)
		ch := make(chan AgentEvent, 32)
		s.hubMu.Lock()
		if s.hub == nil {
			s.hub = map[chan AgentEvent]bool{}
		}
		s.hub[ch] = true
		s.hubMu.Unlock()
		defer func() {
			s.hubMu.Lock()
			delete(s.hub, ch)
			s.hubMu.Unlock()
		}()
		fmt.Fprintf(w, "data: {\"type\":\"hello\"}\n\n")
		if flusher != nil {
			flusher.Flush()
		}
		for {
			select {
			case ev := <-ch:
				data, _ := json.Marshal(ev)
				fmt.Fprintf(w, "data: %s\n\n", data)
				if flusher != nil {
					flusher.Flush()
				}
			case <-r.Context().Done():
				return
			}
		}
	})

	// Remoto (celular controlando o PC) — só o desktop gerencia aqui
	mux.HandleFunc("/api/remote/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, s.remoteInfo())
	})
	mux.HandleFunc("/api/remote/enable", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled bool `json:"enabled"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.cfg.RemoteEnabled = in.Enabled
		_ = s.cfg.save()
		if in.Enabled {
			if err := s.startRemote(); err != nil {
				writeJSON(w, map[string]any{"ok": false, "error": "Não consegui abrir a porta do remoto: " + err.Error(), "state": s.remoteInfo()})
				return
			}
		} else {
			s.stopRemote()
		}
		writeJSON(w, map[string]any{"ok": true, "state": s.remoteInfo()})
	})
	mux.HandleFunc("/api/remote/pair-code", func(w http.ResponseWriter, r *http.Request) {
		if !s.cfg.RemoteEnabled {
			http.Error(w, "ligue o remoto primeiro", 400)
			return
		}
		if err := s.startRemote(); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		s.remote.mu.Lock()
		s.remote.pairCode = randCode()
		s.remote.pairUntil = time.Now().Add(10 * time.Minute)
		s.remote.attempts = 0
		s.remote.mu.Unlock()
		writeJSON(w, s.remoteInfo())
	})
	mux.HandleFunc("/api/remote/revoke", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		s.remote.mu.Lock()
		var kept []remoteSession
		for _, sess := range s.remote.sessions {
			if sess.ID != in.ID {
				kept = append(kept, sess)
			}
		}
		s.remote.sessions = kept
		delete(s.remote.histories, in.ID)
		s.remote.save()
		s.remote.mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "state": s.remoteInfo()})
	})

	// ---- v0.5: equipe de subagentes / Empresa ----
	mux.HandleFunc("/api/team/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Task   string   `json:"task"`
			Source string   `json:"source"`
			Agents int      `json:"agents"`
			Roles  []string `json:"roles"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Task == "" {
			http.Error(w, "tarefa vazia", 400)
			return
		}
		if s.cfg.Mode == "plan" {
			writeJSON(w, map[string]any{"ok": false, "error": "Modo Plan ativo: a equipe não executa nada. Troque pro Build (ou /start depois do plano) pra empresa trabalhar."})
			return
		}
		var specs []teamSpec
		roles := in.Roles
		if len(roles) == 0 {
			n := in.Agents
			if n < 1 || n > 5 {
				n = 4
			}
			roles = defaultTeamRoles(n)
		}
		for _, role := range roles {
			if roleByID(role) != nil {
				specs = append(specs, teamSpec{Role: role})
			}
		}
		st := buildTeamRun(s.cfg, in.Task, in.Source, specs)
		registerTeamRun(st)
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)
		var emitMu sync.Mutex
		emit := func(ev AgentEvent) {
			emitMu.Lock()
			defer emitMu.Unlock()
			data, _ := json.Marshal(ev)
			fmt.Fprintf(w, "data: %s\n\n", data)
			if flusher != nil {
				flusher.Flush()
			}
		}
		synthesis := runTeam(s.cfg, st, s.approver(emit), emit)
		emit(AgentEvent{Type: "done", Text: synthesis, RunID: st.run.ID, Team: st.snapshot()})
	})
	mux.HandleFunc("/api/team/state", func(w http.ResponseWriter, r *http.Request) {
		st := getCurrentTeam()
		if st == nil {
			writeJSON(w, map[string]any{"ok": false, "team": nil})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "team": st.snapshot()})
	})
	mux.HandleFunc("/api/team/pause", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Paused bool `json:"paused"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		st := getCurrentTeam()
		if st == nil {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		st.setPaused(in.Paused)
		s.broadcast(AgentEvent{Type: "team", RunID: st.run.ID, Status: st.snapshot().Status, Team: st.snapshot()})
		writeJSON(w, map[string]any{"ok": true, "team": st.snapshot()})
	})
	mux.HandleFunc("/api/team/cancel", func(w http.ResponseWriter, r *http.Request) {
		st := getCurrentTeam()
		if st == nil {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		st.cancel()
		// Nega aprovações pendentes pra ninguém ficar travado esperando
		s.pendingMu.Lock()
		for id, ch := range s.pending {
			select {
			case ch <- false:
			default:
			}
			delete(s.pending, id)
		}
		s.pendingMu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "team": st.snapshot()})
	})

	// ---- v0.5: GitHub integrado (token só aqui, nunca devolvido) ----
	mux.HandleFunc("/api/github/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, githubState(s.cfg))
	})
	mux.HandleFunc("/api/github/connect", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Token string `json:"token"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		login, err := githubConnect(s.cfg, in.Token)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "user": login, "state": githubState(s.cfg)})
	})
	mux.HandleFunc("/api/github/disconnect", func(w http.ResponseWriter, r *http.Request) {
		githubDisconnect(s.cfg)
		writeJSON(w, map[string]any{"ok": true, "state": githubState(s.cfg)})
	})
	mux.HandleFunc("/api/github/action", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Action  string `json:"action"`
			Name    string `json:"name"`
			Private bool   `json:"private"`
			Message string `json:"message"`
			Title   string `json:"title"`
			Base    string `json:"base"`
			Head    string `json:"head"`
			Body    string `json:"body"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Action == "" {
			http.Error(w, "ação vazia", 400)
			return
		}
		// A aprovação é o clique de confirmação na UI (modal) antes desta chamada.
		text, data, err := githubAction(s.cfg, in.Action, map[string]any{
			"name": in.Name, "private": in.Private, "message": in.Message,
			"title": in.Title, "base": in.Base, "head": in.Head, "body": in.Body,
		})
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": scrubToken(s.cfg, err.Error()), "state": githubState(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "text": text, "data": data, "state": githubState(s.cfg)})
	})

	// Abrir arquivo do projeto no programa padrão (clique do usuário na Empresa)
	mux.HandleFunc("/api/open-file", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		abs, inside := resolvePath(s.cfg.projectDir(), in.Path)
		if !inside {
			writeJSON(w, map[string]any{"ok": false, "error": "só abro arquivo dentro da pasta do projeto"})
			return
		}
		var cmd *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			cmd = hiddenCmd("rundll32", "url.dll,FileProtocolHandler", abs)
		case "darwin":
			cmd = hiddenCmd("open", abs)
		default:
			cmd = hiddenCmd("xdg-open", abs)
		}
		if err := cmd.Start(); err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "path": abs})
	})

	// v0.6: workspace/IDE/preview/navegador + assistentes/equipes/canvas/memória/tarefas/skills
	registerWorkspaceRoutes(mux, s)
	registerStudioRoutes(mux, s)
	// v0.7: conta local, cofre, caixa, daemon, conectores, banco, apps, power
	registerAccountRoutes(mux, s)
	registerGoogleAuthRoutes(mux, s)
	registerVaultRoutes(mux, s)
	registerInboxRoutes(mux, s)
	registerDaemonRoutes(mux, s)
	registerConnectorRoutes(mux, s)
	registerDatabaseRoutes(mux, s)
	registerAppsRoutes(mux, s)
	registerPowerRoutes(mux, s)
	// v0.8: temas, loja, editor inteligente, Best-of-N, Modo Call, gateway, atualização
	registerV08Routes(mux, s)
	registerProjeto2Routes(mux, s)
	registerV10Routes(mux, s)        // v1.0: publicar, celular, spec, backup, visual
	registerV11Routes(mux, s)        // v1.1: loja de MCPs + setup de MCPs
	registerV12Routes(mux, s)        // v1.2: Infinity (estado, conectar/desconectar chave)
	registerV13Routes(mux, s)        // v1.3: Modo Jogo (Roblox Studio + Blender fácil)
	registerV14Routes(mux, s)        // v1.4: Show de Agentes (palco 2D, equipe/debate/corrida)
	registerV15Routes(mux, s)        // v1.5: Fábrica de Shorts (preto e branco, /api/fabrica/*)
	registerV172FFmpegRoutes(mux, s) // v1.7.2: detecção/procurar ffmpeg sem reabrir
	registerV16Routes(mux, s)        // v1.6: Memória, Pesquisa, Seguro, Agente 24h, /Game
	registerV17Routes(mux, s)        // v1.7: Melhorar, Subagentes, Pesquisa 2.0, Modo Code, gaps

	mux.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) {
		s.historyMu.Lock()
		s.history = nil
		s.lastPlan = ""
		s.historyMu.Unlock()
		writeJSON(w, map[string]any{"ok": true})
	})

	return mux
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = hiddenCmd("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = hiddenCmd("open", url)
	default:
		cmd = hiddenCmd("xdg-open", url)
	}
	_ = cmd.Start()
}

// startServer sobe o servidor local e devolve a URL.
func startServer(cfg *Config, port int) (string, *http.Server, error) {
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	s.remote.load()
	startTaskScheduler(s) // rotinas rodam com o app aberto (e no daemon)
	if cfg.BackgroundEnabled {
		go func() { _ = startDaemon() }() // IA continua trabalhando ao fechar a janela
	}
	if cfg.RemoteEnabled {
		_ = s.startRemote()
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return "", nil, err
	}
	srv := &http.Server{Handler: s.routes()}
	go func() { _ = srv.Serve(ln) }()
	return "http://" + ln.Addr().String() + "/", srv, nil
}

// serveUI: mode "window" = janela própria do app (Windows/WebView2);
// "browser" = navegador padrão; "none" = só servidor (testes).
func serveUI(cfg *Config, port int, mode string) error {
	url, srv, err := startServer(cfg, port)
	if err != nil {
		return err
	}
	defer srv.Close()
	switch mode {
	case "none":
		fmt.Printf("FreeCode %s rodando em %s (sem abrir janela)\n", Version, url)
		select {}
	case "browser":
		fmt.Printf("FreeCode %s rodando em %s\n", Version, url)
		fmt.Println("Deixe esta janela aberta. Ctrl+C pra fechar.")
		openBrowser(url)
		select {}
	default: // window
		if err := openAppWindow(url); err != nil {
			// Sem runtime de janela (ex.: WebView2 ausente): cai pro navegador
			// avisando, em vez de não abrir nada.
			fmt.Println("Janela do app indisponível (" + err.Error() + "). Abrindo no navegador…")
			openBrowser(url)
			select {}
		}
		return nil // fechou a janela do app = encerra
	}
}
