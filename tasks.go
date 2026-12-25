package main

/* Tarefas e rotinas agendadas (v0.6).

   Rotina roda com o app ABERTO: o scheduler (startTaskScheduler,
   chamado na integração) confere a cada ~20s e dispara as vencidas.
   Sem o app aberto nada roda; rotina vencida enquanto fechado
   dispara na abertura (catch-up) e o próximo horário é recalculado.
   Execução é um runAgent comum: escrita/comando pedem aprovação no
   cartão do chat (broadcast + approver), resultado fica salvo na
   tarefa e um aviso "Rotina ... terminou" vai pro hub. Modo Plan
   não executa rotina. Store: ~/.freecode/tasks.json. */

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type taskSchedule struct {
	Kind    string `json:"kind"`              // once|daily|interval
	At      string `json:"at,omitempty"`      // "HH:MM" (daily/once) ou RFC3339 (once)
	Minutes int    `json:"minutes,omitempty"` // interval
}

type studioTask struct {
	ID       string       `json:"id"`
	Title    string       `json:"title"`
	Prompt   string       `json:"prompt"`
	Schedule taskSchedule `json:"schedule"`
	Enabled  bool         `json:"enabled"`
	LastRun  int64        `json:"lastRun"`
	NextRun  int64        `json:"nextRun"`
	Status   string       `json:"status"` // idle|running|done|error
	Result   string       `json:"result"`
}

type tasksStore struct {
	Tasks []studioTask `json:"tasks,omitempty"`
}

var tasksMu sync.Mutex
var tasksRunning = map[string]bool{}

// taskAgentRunner é trocável em teste; o real roda o agente.
var taskAgentRunner = runTaskAgent

func loadTasksStore() tasksStore {
	var st tasksStore
	studioReadJSON(studioStorePath("tasks.json"), &st)
	return st
}

func saveTasksStore(st tasksStore) error {
	return studioWriteJSON(studioStorePath("tasks.json"), st)
}

func listStudioTasks() []studioTask {
	tasksMu.Lock()
	defer tasksMu.Unlock()
	st := loadTasksStore()
	out := st.Tasks
	if out == nil {
		out = []studioTask{}
	}
	return out
}

// parseDailyTime aceita "HH:MM" ou RFC3339 (usa a hora do dia dele).
func parseDailyTime(at string) (hour, minute int, ok bool) {
	at = strings.TrimSpace(at)
	if t, err := time.Parse(time.RFC3339, at); err == nil {
		return t.Hour(), t.Minute(), true
	}
	var h, m int
	if _, err := fmt.Sscanf(at, "%d:%d", &h, &m); err == nil && h >= 0 && h <= 23 && m >= 0 && m <= 59 && len(at) <= 5 {
		return h, m, true
	}
	return 0, 0, false
}

// computeTaskNextRun: próximo disparo a partir de `from` (0 = nunca).
func computeTaskNextRun(sch taskSchedule, from time.Time) int64 {
	switch sch.Kind {
	case "interval":
		if sch.Minutes <= 0 {
			return 0
		}
		return from.Add(time.Duration(sch.Minutes) * time.Minute).Unix()
	case "daily":
		h, m, ok := parseDailyTime(sch.At)
		if !ok {
			return 0
		}
		next := time.Date(from.Year(), from.Month(), from.Day(), h, m, 0, 0, from.Location())
		if !next.After(from) {
			next = next.AddDate(0, 0, 1)
		}
		return next.Unix()
	case "once":
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(sch.At)); err == nil {
			return t.Unix() // pode estar no passado: dispara na abertura
		}
		h, m, ok := parseDailyTime(sch.At)
		if !ok {
			return 0
		}
		next := time.Date(from.Year(), from.Month(), from.Day(), h, m, 0, 0, from.Location())
		if !next.After(from) {
			next = next.AddDate(0, 0, 1)
		}
		return next.Unix()
	}
	return 0
}

func validateTaskSchedule(sch taskSchedule) string {
	switch sch.Kind {
	case "once", "daily":
		if _, _, ok := parseDailyTime(sch.At); !ok {
			if _, err := time.Parse(time.RFC3339, strings.TrimSpace(sch.At)); err != nil {
				return "Horário inválido: use HH:MM (ex.: 09:30) ou data completa RFC3339."
			}
		}
	case "interval":
		if sch.Minutes < 1 || sch.Minutes > 60*24*30 {
			return "Intervalo inválido: informe minutos entre 1 e 43200 (30 dias)."
		}
	default:
		return "Tipo de agendamento inválido: use once, daily ou interval."
	}
	return ""
}

// updateStudioTask aplica fn na tarefa salva (se ainda existir).
func updateStudioTask(id string, fn func(*studioTask)) bool {
	tasksMu.Lock()
	defer tasksMu.Unlock()
	st := loadTasksStore()
	for i := range st.Tasks {
		if st.Tasks[i].ID == id {
			fn(&st.Tasks[i])
			_ = saveTasksStore(st)
			return true
		}
	}
	return false
}

func runTaskAgent(s *server, task studioTask) (string, error) {
	emit := func(ev AgentEvent) {
		switch ev.Type {
		case "token", "done", "plan":
			return // texto final vai no resultado da rotina, não no chat
		}
		ev.AgentName = "Rotina: " + task.Title
		s.broadcast(ev)
	}
	extra := fmt.Sprintf("Você está executando a rotina agendada \"%s\" do usuário, com o app aberto. Faça o pedido por completo e termine com um resumo curto do que fez, do que encontrou e de pendências — esse resumo é o resultado guardado da rotina. Se algo precisar de decisão do usuário além das aprovações normais, registre no resumo em vez de travar.", task.Title)
	if ap := assistantPrompt(s.cfg); ap != "" {
		extra += ap
	}
	if mc := memoryContext(s.cfg, task.Prompt); mc != "" {
		extra += mc
	}
	result, _, err := runAgent(s.cfg, nil, task.Prompt, agentOptions{
		Skill: s.cfg.ActiveSkill, SystemExtra: extra,
		AgentName: "Rotina: " + task.Title,
	}, s.approver(emit), emit)
	return result, err
}

// executeStudioTask roda uma rotina agora (manual ou scheduler).
// Devolve false se já estiver rodando.
func executeStudioTask(s *server, id string) bool {
	tasksMu.Lock()
	if tasksRunning[id] {
		tasksMu.Unlock()
		return false
	}
	st := loadTasksStore()
	var task *studioTask
	for i := range st.Tasks {
		if st.Tasks[i].ID == id {
			task = &st.Tasks[i]
		}
	}
	if task == nil {
		tasksMu.Unlock()
		return false
	}
	tasksRunning[id] = true
	task.Status = "running"
	task.LastRun = time.Now().Unix()
	snapshot := *task
	_ = saveTasksStore(st)
	tasksMu.Unlock()

	go func() {
		defer func() {
			tasksMu.Lock()
			delete(tasksRunning, id)
			tasksMu.Unlock()
		}()
		s.broadcast(AgentEvent{Type: "info", Text: fmt.Sprintf("Rotina \"%s\" começou.", snapshot.Title)})
		var result string
		var err error
		if s.cfg.Mode == "plan" {
			err = fmt.Errorf("modo Plan ativo: rotina não executa neste modo (troque pra Build e rode de novo)")
		} else {
			result, err = taskAgentRunner(s, snapshot)
		}
		finished := time.Now()
		updateStudioTask(id, func(t *studioTask) {
			if err != nil {
				t.Status = "error"
				t.Result = studioTruncate("Erro: "+err.Error(), 4000)
			} else {
				t.Status = "done"
				t.Result = studioTruncate(result, 4000)
			}
			switch t.Schedule.Kind {
			case "once":
				t.Enabled = false
				t.NextRun = 0
			default:
				if t.Enabled {
					t.NextRun = computeTaskNextRun(t.Schedule, finished)
				} else {
					t.NextRun = 0
				}
			}
		})
		if err != nil {
			s.broadcast(AgentEvent{Type: "info", Text: fmt.Sprintf("Rotina \"%s\" falhou: %s", snapshot.Title, studioTruncate(err.Error(), 300))})
		} else {
			s.broadcast(AgentEvent{Type: "info", Text: fmt.Sprintf("Rotina \"%s\" terminou: %s", snapshot.Title, studioTruncate(strings.Join(strings.Fields(result), " "), 300))})
		}
	}()
	return true
}

var taskSchedulerOnce sync.Once

// startTaskScheduler liga o relógio das rotinas (idempotente).
// Chamado na integração, com o app aberto.
func startTaskScheduler(s *server) {
	taskSchedulerOnce.Do(func() {
		go func() {
			// Primeira conferência logo na abertura (catch-up do que
			// venceu com o app fechado), depois a cada ~20s.
			time.Sleep(time.Second)
			for {
				now := time.Now().Unix()
				for _, t := range listStudioTasks() {
					if t.Enabled && t.NextRun > 0 && t.NextRun <= now && t.Status != "running" {
						executeStudioTask(s, t.ID)
					}
				}
				time.Sleep(20 * time.Second)
			}
		}()
	})
}

func registerTaskRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"tasks": listStudioTasks()})
	})

	mux.HandleFunc("/api/tasks/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Task studioTask `json:"task"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		task := in.Task
		task.Title = studioTruncate(strings.TrimSpace(task.Title), 120)
		task.Prompt = studioTruncate(strings.TrimSpace(task.Prompt), 8000)
		if task.Title == "" {
			studioWriteError(w, 400, "Dê um título pra rotina.")
			return
		}
		if task.Prompt == "" {
			studioWriteError(w, 400, "Escreva o que a rotina deve fazer (prompt).")
			return
		}
		if msg := validateTaskSchedule(task.Schedule); msg != "" {
			studioWriteError(w, 400, msg)
			return
		}
		tasksMu.Lock()
		defer tasksMu.Unlock()
		st := loadTasksStore()
		found := -1
		if task.ID != "" {
			for i := range st.Tasks {
				if st.Tasks[i].ID == task.ID {
					found = i
				}
			}
		}
		if found >= 0 {
			// Preserva o histórico de execução ao editar.
			old := st.Tasks[found]
			task.LastRun = old.LastRun
			task.Status = old.Status
			task.Result = old.Result
			if tasksRunning[task.ID] {
				task.Status = "running"
			}
			st.Tasks[found] = task
		} else {
			task.ID = studioNewID("task")
			task.Status = "idle"
			task.LastRun = 0
			task.Result = ""
			st.Tasks = append(st.Tasks, task)
		}
		// Recalcula o próximo disparo a partir de agora.
		for i := range st.Tasks {
			if st.Tasks[i].ID == task.ID {
				if st.Tasks[i].Enabled {
					st.Tasks[i].NextRun = computeTaskNextRun(st.Tasks[i].Schedule, time.Now())
				} else {
					st.Tasks[i].NextRun = 0
				}
				task = st.Tasks[i]
			}
		}
		if err := saveTasksStore(st); err != nil {
			studioWriteError(w, 500, "Não consegui salvar a rotina: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "task": task})
	})

	mux.HandleFunc("/api/tasks/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		tasksMu.Lock()
		defer tasksMu.Unlock()
		st := loadTasksStore()
		kept := st.Tasks[:0]
		removed := false
		for _, t := range st.Tasks {
			if t.ID == in.ID {
				removed = true
				continue
			}
			kept = append(kept, t)
		}
		if !removed {
			studioWriteError(w, 404, "Rotina não encontrada: "+in.ID)
			return
		}
		st.Tasks = kept
		if err := saveTasksStore(st); err != nil {
			studioWriteError(w, 500, "Não consegui apagar a rotina: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/tasks/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		exists := false
		for _, t := range listStudioTasks() {
			if t.ID == in.ID {
				exists = true
			}
		}
		if !exists {
			studioWriteError(w, 404, "Rotina não encontrada: "+in.ID)
			return
		}
		if !executeStudioTask(s, in.ID) {
			studioWriteError(w, 409, "Essa rotina já está rodando.")
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})
}
