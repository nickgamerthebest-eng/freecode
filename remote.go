package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* Celular controlando o PC — segurança:
   - Servidor remoto separado, só sobe se o dono ligar em Configurações → Remoto.
   - Pareamento com código temporário (10 min, máx. 5 tentativas, uso único).
   - Token forte por aparelho, guardado só como hash (0600), revogável.
   - Aprovações continuam no desktop (salvo Sempre permitir ligado pelo dono).
   - Pensado pra rede local (Wi-Fi de casa); não exponha a porta na internet. */

type remoteSession struct {
	ID       string `json:"id"`
	Device   string `json:"device"`
	Hash     string `json:"hash"`
	Created  string `json:"created"`
	LastSeen string `json:"lastSeen"`
}

type remoteState struct {
	mu        sync.Mutex
	pairCode  string
	pairUntil time.Time
	attempts  int
	sessions  []remoteSession
	srv       *http.Server
	port      int
	histories map[string][]Message
	taskMu    sync.Mutex
}

func remotePort() int {
	if v := os.Getenv("FREECODE_REMOTE_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return 3847
}

func remoteSessionsPath() string { return homeDir() + "/remote.json" }

func (rs *remoteState) load() {
	data, err := os.ReadFile(remoteSessionsPath())
	if err == nil {
		_ = json.Unmarshal(data, &rs.sessions)
	}
	if rs.histories == nil {
		rs.histories = map[string][]Message{}
	}
}

func (rs *remoteState) save() {
	_ = os.MkdirAll(homeDir(), 0o700)
	data, _ := json.MarshalIndent(rs.sessions, "", "  ")
	_ = os.WriteFile(remoteSessionsPath(), data, 0o600)
}

func randCode() string {
	const chars = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	var out []byte
	for i, c := range b {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, chars[int(c)%len(chars)])
	}
	return string(out)
}

func randToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func hashToken(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

func lanIP() string {
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, a := range addrs {
			if ipnet, ok := a.(*net.IPNet); ok {
				ip := ipnet.IP.To4()
				if ip != nil && ip.IsPrivate() {
					return ip.String()
				}
			}
		}
	}
	return "127.0.0.1"
}

func (s *server) remoteInfo() map[string]any {
	rs := s.remote
	rs.mu.Lock()
	defer rs.mu.Unlock()
	sessions := []map[string]any{}
	for _, sess := range rs.sessions {
		sessions = append(sessions, map[string]any{
			"id": sess.ID, "device": sess.Device, "created": sess.Created, "lastSeen": sess.LastSeen,
		})
	}
	info := map[string]any{
		"enabled": s.cfg.RemoteEnabled, "running": rs.srv != nil,
		"address": fmt.Sprintf("%s:%d", lanIP(), remotePort()),
		"port":    remotePort(), "sessions": sessions,
	}
	if rs.pairCode != "" && time.Now().Before(rs.pairUntil) {
		info["pairCode"] = rs.pairCode
		info["pairExpiresInSec"] = int(time.Until(rs.pairUntil).Seconds())
	}
	return info
}

func (s *server) startRemote() error {
	rs := s.remote
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.srv != nil {
		return nil
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/remote/pair", s.remotePair)
	mux.HandleFunc("/api/remote/status", s.remoteStatus)
	mux.HandleFunc("/api/remote/task", s.remoteTask)
	mux.HandleFunc("/api/remote/inbox", s.remoteInbox)
	mux.HandleFunc("/api/remote/inbox/resolve", s.remoteInboxResolve)
	mux.HandleFunc("/api/remote/publish", s.remotePublish)
	mux.HandleFunc("/api/remote/mcp/catalog", s.remoteMCPCatalog)
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", remotePort()))
	if err != nil {
		return err
	}
	rs.port = remotePort()
	// CORS: o APK roda em file:// no WebView; sem isso o fetch é bloqueado.
	// A segurança continua no código de pareamento + token, não na origem.
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		mux.ServeHTTP(w, r)
	})
	rs.srv = &http.Server{Handler: handler}
	go func() { _ = rs.srv.Serve(ln) }()
	return nil
}

func (s *server) stopRemote() {
	rs := s.remote
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.srv != nil {
		_ = rs.srv.Close()
		rs.srv = nil
	}
	rs.pairCode = ""
}

func remoteErr(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": msg})
}

func (s *server) remotePair(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code   string `json:"code"`
		Device string `json:"device"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	rs := s.remote
	rs.mu.Lock()
	defer rs.mu.Unlock()
	if rs.pairCode == "" || time.Now().After(rs.pairUntil) {
		remoteErr(w, 401, "Nenhum código de pareamento ativo. Gere um novo no PC em Configurações → Remoto.")
		return
	}
	given := strings.ToUpper(strings.TrimSpace(in.Code))
	if given != rs.pairCode {
		rs.attempts++
		if rs.attempts >= 5 {
			rs.pairCode = ""
			remoteErr(w, 429, "Tentativas demais: o código foi cancelado. Gere um novo no PC.")
			return
		}
		remoteErr(w, 401, "Código errado. Confira o código mostrado no PC.")
		return
	}
	rs.pairCode = "" // uso único
	rs.attempts = 0
	device := strings.TrimSpace(in.Device)
	if device == "" {
		device = "Celular"
	}
	token := randToken()
	sess := remoteSession{
		ID: randToken()[:12], Device: device, Hash: hashToken(token),
		Created: time.Now().Format("2006-01-02 15:04"), LastSeen: time.Now().Format("2006-01-02 15:04"),
	}
	rs.sessions = append(rs.sessions, sess)
	rs.save()
	s.broadcast(AgentEvent{Type: "info", Text: "Celular pareado: " + device + " (controle remoto). Revogue em Configurações → Remoto quando quiser."})
	writeJSON(w, map[string]any{"token": token, "version": Version})
}

func (s *server) remoteAuth(r *http.Request) *remoteSession {
	auth := r.Header.Get("Authorization")
	tok := strings.TrimPrefix(auth, "Bearer ")
	if tok == "" || tok == auth {
		return nil
	}
	h := hashToken(tok)
	rs := s.remote
	rs.mu.Lock()
	defer rs.mu.Unlock()
	for i := range rs.sessions {
		if rs.sessions[i].Hash == h {
			rs.sessions[i].LastSeen = time.Now().Format("2006-01-02 15:04")
			rs.save()
			return &rs.sessions[i]
		}
	}
	return nil
}

func (s *server) remoteStatus(w http.ResponseWriter, r *http.Request) {
	if s.remoteAuth(r) == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	writeJSON(w, map[string]any{
		"ok": true, "version": Version, "mode": s.cfg.Mode,
		"model": s.cfg.activeProvider().Model, "project": s.cfg.projectDir(),
		"pending": inboxPendingCount(inboxList()),
	})
}

func (s *server) remoteTask(w http.ResponseWriter, r *http.Request) {
	sess := s.remoteAuth(r)
	if sess == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	var in struct {
		Message string `json:"message"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Message) == "" {
		remoteErr(w, 400, "Mensagem vazia.")
		return
	}
	if !s.remote.taskMu.TryLock() {
		remoteErr(w, 409, "O PC já está executando uma tarefa remota. Espere terminar.")
		return
	}
	defer s.remote.taskMu.Unlock()

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	flusher, _ := w.(http.Flusher)
	var emitMu sync.Mutex
	emitPhone := func(ev AgentEvent) {
		emitMu.Lock()
		defer emitMu.Unlock()
		data, _ := json.Marshal(ev)
		fmt.Fprintf(w, "data: %s\n\n", data)
		if flusher != nil {
			flusher.Flush()
		}
	}
	// Aprovações vão pro desktop (hub) e o celular vê que está aguardando.
	approve := s.approver(func(ev AgentEvent) {
		if ev.Type == "approval" {
			emitPhone(AgentEvent{Type: "approval_wait", Text: "Aguardando aprovação no PC: " + ev.Title})
			s.broadcast(ev)
		}
	})
	emit := func(ev AgentEvent) {
		switch ev.Type {
		case "token", "tool", "info", "done", "error", "plan":
			emitPhone(ev)
		case "diff":
			emitPhone(AgentEvent{Type: "info", Text: "Arquivo alterado no PC: " + ev.Title + " (" + ev.Detail + ")"})
			s.broadcast(ev)
		case "terminal":
			emitPhone(AgentEvent{Type: "info", Text: ev.Text})
			s.broadcast(ev)
		case "usage":
			s.broadcast(ev)
		}
	}
	s.broadcast(AgentEvent{Type: "info", Text: "Tarefa remota de " + sess.Device + ": " + truncate(in.Message, 160)})
	s.remote.mu.Lock()
	history := s.remote.histories[sess.ID]
	s.remote.mu.Unlock()
	_, newHistory, err := runAgent(s.cfg, history, in.Message, agentOptions{Skill: s.cfg.ActiveSkill}, approve, emit)
	if err != nil {
		emitPhone(AgentEvent{Type: "error", Text: err.Error()})
		return
	}
	s.remote.mu.Lock()
	s.remote.histories[sess.ID] = newHistory
	s.remote.mu.Unlock()
}
