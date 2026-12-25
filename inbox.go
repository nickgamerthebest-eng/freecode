package main

/* Caixa "Precisa de você" (v0.7).

   Store ~/.freecode/inbox.json: aprovações, perguntas, planos, erros,
   resultados e avisos esperando a pessoa — vindos do chat, do daemon,
   de rotinas, do canvas ou de conectores. Aprovação criada no mesmo
   processo destrava por canal em memória; aprovação criada pelo
   daemon (outro processo) fica pending no store e o daemon consulta
   o arquivo (polling) até a UI resolver pela rota. Escrita atômica
   (writeJSONAtomic) pra leitura entre processos nunca pegar arquivo
   pela metade. Limite honesto: escrita simultânea nos dois processos
   no mesmo instante pode perder uma atualização (janela de ms). */

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type inboxItem struct {
	ID        string     `json:"id"`
	Kind      string     `json:"kind"` // approval|question|plan|error|result|info
	Title     string     `json:"title"`
	Detail    string     `json:"detail,omitempty"`
	Diff      []DiffLine `json:"diff,omitempty"`
	Path      string     `json:"path,omitempty"`
	AgentName string     `json:"agentName,omitempty"`
	Created   int64      `json:"created"`
	Status    string     `json:"status"` // pending|approved|rejected|read|done
	Result    string     `json:"result,omitempty"`
	Source    string     `json:"source"` // chat|daemon|task|canvas|connector
}

type inboxStore struct {
	Items      []inboxItem `json:"items,omitempty"`
	LastSeenAt int64       `json:"lastSeenAt,omitempty"`
}

var (
	inboxMu      sync.Mutex
	inboxWaiters = map[string]chan bool{}
	// inboxApprovalTimeout: espera padrão de uma aprovação (daemon).
	inboxApprovalTimeout = 24 * time.Hour
	// inboxPollInterval: de quanto em quanto tempo quem espera relê o
	// store (resolução vinda de outro processo).
	inboxPollInterval = 500 * time.Millisecond
)

func inboxPath() string { return studioStorePath("inbox.json") }

func loadInboxStore() inboxStore {
	var st inboxStore
	readJSONFile(inboxPath(), &st)
	return st
}

func saveInboxStore(st inboxStore) error {
	return writeJSONAtomic(inboxPath(), st)
}

func inboxValidKind(kind string) bool {
	switch kind {
	case "approval", "question", "plan", "error", "result", "info":
		return true
	}
	return false
}

// inboxAdd grava um item (preenche id/created/status/source padrão).
func inboxAdd(item inboxItem) inboxItem {
	if item.ID == "" {
		item.ID = "inbox-" + randomHex(8)
	}
	if item.Created == 0 {
		item.Created = time.Now().Unix()
	}
	if !inboxValidKind(item.Kind) {
		item.Kind = "info"
	}
	if item.Status == "" {
		item.Status = "pending"
	}
	if item.Source == "" {
		item.Source = "chat"
	}
	inboxMu.Lock()
	st := loadInboxStore()
	st.Items = append(st.Items, item)
	_ = saveInboxStore(st)
	inboxMu.Unlock()
	return item
}

// inboxAddSimple: atalho pros casos comuns (resultado/erro/aviso).
func inboxAddSimple(kind, title, detail, source, agentName string) inboxItem {
	status := "pending"
	if kind == "result" || kind == "info" {
		status = "done"
	}
	return inboxAdd(inboxItem{
		Kind: kind, Title: title, Detail: detail,
		Source: source, AgentName: agentName, Status: status,
	})
}

func inboxList() []inboxItem {
	inboxMu.Lock()
	defer inboxMu.Unlock()
	st := loadInboxStore()
	out := append([]inboxItem(nil), st.Items...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Created != out[j].Created {
			return out[i].Created > out[j].Created
		}
		return out[i].ID > out[j].ID
	})
	if out == nil {
		out = []inboxItem{}
	}
	return out
}

func inboxPendingCount(items []inboxItem) int {
	n := 0
	for _, it := range items {
		if it.Status == "pending" {
			n++
		}
	}
	return n
}

// inboxResolve aprova/recusa um item pending e destrava quem espera
// neste processo. Quem espera em outro processo vê pelo polling.
func inboxResolve(id string, approved bool) bool {
	inboxMu.Lock()
	st := loadInboxStore()
	found := false
	for i := range st.Items {
		if st.Items[i].ID == id && st.Items[i].Status == "pending" {
			if approved {
				st.Items[i].Status = "approved"
				st.Items[i].Result = "Aprovado por você."
			} else {
				st.Items[i].Status = "rejected"
				st.Items[i].Result = "Recusado por você."
			}
			found = true
		}
	}
	if found {
		_ = saveInboxStore(st)
	}
	ch := inboxWaiters[id]
	inboxMu.Unlock()
	if found && ch != nil {
		select {
		case ch <- approved:
		default:
		}
	}
	return found
}

// inboxMarkRead marca como lido (aprovação pending continua pending:
// ler não é aprovar).
func inboxMarkRead(id string) bool {
	inboxMu.Lock()
	defer inboxMu.Unlock()
	st := loadInboxStore()
	found := false
	for i := range st.Items {
		if st.Items[i].ID == id {
			found = true
			if st.Items[i].Status == "pending" && st.Items[i].Kind != "approval" {
				st.Items[i].Status = "read"
			}
		}
	}
	if found {
		_ = saveInboxStore(st)
	}
	return found
}

func inboxClearDone() int {
	inboxMu.Lock()
	defer inboxMu.Unlock()
	st := loadInboxStore()
	kept := st.Items[:0]
	removed := 0
	for _, it := range st.Items {
		if it.Status == "pending" {
			kept = append(kept, it)
		} else {
			removed++
		}
	}
	st.Items = kept
	_ = saveInboxStore(st)
	return removed
}

// inboxSummarySinceAway resume o que chegou depois de lastSeenAt.
func inboxSummarySinceAway(items []inboxItem, lastSeenAt int64) map[string]any {
	byKind := map[string]int{}
	var highlights []map[string]any
	total, pending := 0, 0
	for _, it := range items { // items já vem do mais novo pro mais velho
		if it.Created <= lastSeenAt {
			continue
		}
		total++
		byKind[it.Kind]++
		if it.Status == "pending" {
			pending++
		}
		if len(highlights) < 5 {
			highlights = append(highlights, map[string]any{
				"id": it.ID, "kind": it.Kind, "title": it.Title,
				"status": it.Status, "created": it.Created, "source": it.Source,
			})
		}
	}
	if highlights == nil {
		highlights = []map[string]any{}
	}
	return map[string]any{
		"since": lastSeenAt, "total": total, "pending": pending,
		"byKind": byKind, "highlights": highlights,
	}
}

/* ---- approver via caixa de entrada ---- */

// approverInbox: aprovação vira item pending na caixa e espera a
// resolução (UI/rota), no app principal ou no daemon. O pai integra
// no chat; o daemon já usa com timeout de 24h.
func approverInbox(s *server) Approver {
	return approverInboxWith(s, "chat", inboxApprovalTimeout)
}

func approverInboxWith(s *server, source string, timeout time.Duration) Approver {
	return func(req ApprovalRequest) bool {
		return inboxWaitApproval(context.Background(), s, source, timeout, req)
	}
}

func inboxWaitApproval(ctx context.Context, s *server, source string, timeout time.Duration, req ApprovalRequest) bool {
	item := inboxAdd(inboxItem{
		Kind: "approval", Title: req.Title, Detail: req.Detail,
		Diff: req.Diff, Path: req.Path, AgentName: req.AgentName,
		Status: "pending", Source: source,
	})
	if s != nil {
		s.broadcast(AgentEvent{
			Type: "inbox", ID: item.ID, Kind: req.Kind, Title: req.Title,
			Detail: req.Detail, Diff: req.Diff, Path: req.Path,
			AgentName: req.AgentName, Role: req.Role, Status: "pending",
		})
	}
	if source == "daemon" {
		go notifySystem("FreeCode precisa de você", req.Title)
	}
	ch := make(chan bool, 1)
	inboxMu.Lock()
	inboxWaiters[item.ID] = ch
	inboxMu.Unlock()
	defer func() {
		inboxMu.Lock()
		delete(inboxWaiters, item.ID)
		inboxMu.Unlock()
	}()

	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	poll := time.NewTicker(inboxPollInterval)
	defer poll.Stop()
	for {
		select {
		case ok := <-ch:
			return ok
		case <-ctx.Done():
			inboxFinishWait(item.ID, "rejected", "Cancelado antes da sua decisão.")
			return false
		case <-deadline.C:
			inboxFinishWait(item.ID, "rejected", fmt.Sprintf("Tempo de espera esgotado (%s) sem decisão — recusado por segurança.", timeout))
			return false
		case <-poll.C:
			// Resolução pode ter vindo de outro processo (app principal
			// resolvendo item criado pelo daemon, e vice-versa).
			inboxMu.Lock()
			st := loadInboxStore()
			inboxMu.Unlock()
			for _, it := range st.Items {
				if it.ID == item.ID {
					if it.Status == "approved" {
						return true
					}
					if it.Status == "rejected" {
						return false
					}
				}
			}
		}
	}
}

func inboxFinishWait(id, status, result string) {
	inboxMu.Lock()
	defer inboxMu.Unlock()
	st := loadInboxStore()
	for i := range st.Items {
		if st.Items[i].ID == id && st.Items[i].Status == "pending" {
			st.Items[i].Status = status
			st.Items[i].Result = result
		}
	}
	_ = saveInboxStore(st)
}

/* ---- rotas ---- */

func registerInboxRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/inbox", func(w http.ResponseWriter, r *http.Request) {
		items := inboxList()
		inboxMu.Lock()
		st := loadInboxStore()
		lastSeen := st.LastSeenAt
		summary := inboxSummarySinceAway(items, lastSeen)
		// Abrir a caixa marca como visto (resumo é do que chegou
		// enquanto estava fora). ?peek=1 só consulta, sem marcar —
		// pra UI poder contar pendências sem apagar o resumo.
		if r.URL.Query().Get("peek") != "1" {
			st.LastSeenAt = time.Now().Unix()
			_ = saveInboxStore(st)
		}
		inboxMu.Unlock()
		writeJSON(w, map[string]any{
			"ok": true, "items": items,
			"pendingCount":     inboxPendingCount(items),
			"summarySinceAway": summary,
		})
	})

	mux.HandleFunc("/api/inbox/resolve", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string `json:"id"`
			Approved bool   `json:"approved"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !inboxResolve(in.ID, in.Approved) {
			studioWriteError(w, 404, "Item não encontrado ou já resolvido.")
			return
		}
		items := inboxList()
		writeJSON(w, map[string]any{"ok": true, "items": items, "pendingCount": inboxPendingCount(items)})
	})

	mux.HandleFunc("/api/inbox/read", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !inboxMarkRead(in.ID) {
			studioWriteError(w, 404, "Item não encontrado.")
			return
		}
		items := inboxList()
		writeJSON(w, map[string]any{"ok": true, "items": items, "pendingCount": inboxPendingCount(items)})
	})

	mux.HandleFunc("/api/inbox/clear-done", func(w http.ResponseWriter, r *http.Request) {
		removed := inboxClearDone()
		items := inboxList()
		writeJSON(w, map[string]any{
			"ok": true, "removed": removed, "items": items,
			"pendingCount": inboxPendingCount(items),
		})
	})

	// Atalho pra UI/outras frentes registrarem aviso sem montar o item.
	mux.HandleFunc("/api/inbox/add", func(w http.ResponseWriter, r *http.Request) {
		var in inboxItem
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Title) == "" {
			studioWriteError(w, 400, "Item da caixa precisa de título.")
			return
		}
		// Rota local não cria aprovação esperando ninguém: aprovação
		// de verdade nasce do approverInbox, com quem espera do outro lado.
		if in.Kind == "approval" {
			in.Kind = "question"
		}
		in.ID = ""
		in.Created = 0
		in.Status = ""
		item := inboxAdd(in)
		writeJSON(w, map[string]any{"ok": true, "item": item})
	})
}
