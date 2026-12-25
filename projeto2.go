package main

/* Modo Projeto v2 (v0.9, nome de teste do Nick).

   O usuário escolhe 2+ modelos e, pra cada um, em qual pasta ele
   trabalha (ex.: Gemma 4 na Pasta 1, GPT na Pasta 2). Mais de um
   modelo pode usar a MESMA pasta (e o mesmo modelo pode estar em
   várias pastas): quem escreve/edita um arquivo segura trava por
   caminho absoluto durante aprovação+escrita, colega no mesmo arquivo
   espera com aviso no chat e relê o conteúdo atual ao liberar.
   Cada modelo só lê e escreve na SUA pasta (trava no runBuiltinTool
   via RestrictProject) e os modelos conversam num chat da equipe
   visível em tempo real, com
   ferramentas próprias: team_message, team_help, team_share,
   team_review, team_memory e team_inbox. Pedido de ajuda vira subtarefa
   na pasta do colega e o resultado volta pelo chat. Anti-loop: teto de
   mensagens por execução e de rodadas de ajuda por pasta; o líder
   encerra com a síntese e o usuário pausa/cancela quando quiser.
   Integração no projeto principal só com prévia de diff, aprovação do
   usuário, checkpoint e desfazer. Aprovações mostram modelo + pasta e
   esperam na caixa "Precisa de você"; com segundo plano ligado, a
   execução pode rodar no daemon (job kind "projeto2"). */

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	p2MaxFoldersHard = 8
	p2MaxMessages    = 80 // anti-loop do chat da equipe por execução
	p2MaxHelpRounds  = 3  // rodadas extras por pasta (ajuda/usuário)
)

type p2SlotCfg struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Role      string `json:"role,omitempty"` // papel da pasta: site, servidor, textos…
	Dir       string `json:"dir"`
	Create    bool   `json:"create,omitempty"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	Assistant string `json:"assistant,omitempty"`
	Effort    string `json:"effort,omitempty"`
	Color     string `json:"color,omitempty"`
}

type p2Config struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	MainDir      string      `json:"mainDir"`
	LeaderSlotID string      `json:"leaderSlotId"`
	MaxFolders   int         `json:"maxFolders,omitempty"`
	Slots        []p2SlotCfg `json:"slots"`
	UpdatedAt    int64       `json:"updatedAt,omitempty"`
}

type p2SlotRun struct {
	p2SlotCfg
	ModelName    string   `json:"modelName"`
	Status       string   `json:"status"` // fila|trabalhando|pausado|pronto|erro|cancelado
	Assignment   string   `json:"assignment,omitempty"`
	Result       string   `json:"result,omitempty"`
	Error        string   `json:"error,omitempty"`
	ChangedFiles []string `json:"changedFiles,omitempty"`
	// TouchedFiles: arquivos que ESTE modelo escreveu/editou de verdade
	// (write_file/edit_file) — atribuição na prévia de integração quando
	// vários modelos dividem a mesma pasta.
	TouchedFiles   []string `json:"touchedFiles,omitempty"`
	LastMessage    string   `json:"lastMessage,omitempty"`
	ActualProvider string   `json:"actualProvider,omitempty"`
	ActualModel    string   `json:"actualModel,omitempty"`
	HelpRounds     int      `json:"helpRounds,omitempty"`
	StartedAt      int64    `json:"startedAt,omitempty"`
	FinishedAt     int64    `json:"finishedAt,omitempty"`
}

type p2Message struct {
	ID         string `json:"id"`
	At         int64  `json:"at"`
	FromID     string `json:"fromId"` // slotId | usuario | sistema
	FromName   string `json:"fromName"`
	ToID       string `json:"toId,omitempty"` // "" = todos
	Kind       string `json:"kind"`           // mensagem|ajuda|compartilhou|revisao|decisao|sistema|usuario|resultado
	Text       string `json:"text"`
	Attachment string `json:"attachment,omitempty"` // trecho/arquivo compartilhado
}

type p2Integration struct {
	Applied      []string `json:"applied,omitempty"`
	CheckpointID string   `json:"checkpointId,omitempty"`
	At           int64    `json:"at,omitempty"`
	Undone       bool     `json:"undone,omitempty"`
}

type p2Run struct {
	ID           string                       `json:"id"`
	ConfigID     string                       `json:"configId,omitempty"`
	Name         string                       `json:"name"`
	Task         string                       `json:"task"`
	Status       string                       `json:"status"` // aguardando-inicio|trabalhando|pausado|pronto|erro|cancelado|integrado
	MainDir      string                       `json:"mainDir"`
	LeaderSlotID string                       `json:"leaderSlotId"`
	Slots        []p2SlotRun                  `json:"slots"`
	Messages     []p2Message                  `json:"messages"`
	Synthesis    string                       `json:"synthesis,omitempty"`
	Background   bool                         `json:"background,omitempty"`
	CreatedAt    int64                        `json:"createdAt"`
	FinishedAt   int64                        `json:"finishedAt,omitempty"`
	Integration  *p2Integration               `json:"integration,omitempty"`
	Baseline     map[string]map[string]string `json:"baseline,omitempty"` // slotId -> rel -> hash
}

type p2Store struct {
	Configs []p2Config `json:"configs,omitempty"`
	Runs    []p2Run    `json:"runs,omitempty"`
}

var p2Mu sync.Mutex
var p2Runtimes = map[string]*p2Runtime{}

type p2Runtime struct {
	mu        sync.Mutex
	paused    bool
	cancelled bool
	pauseCh   chan struct{}
	pending   map[string][]string // slotId -> subtarefas/mensagens aguardando rodada
	running   map[string]bool
	done      bool
	locks     *p2FileLockManager
	// touched: slotId -> rel -> true (arquivos escritos por cada modelo)
	touched map[string]map[string]bool
}

// newP2Runtime monta o runtime de uma execução (trava de arquivo com
// aviso no chat da equipe + cancelamento ligados).
func newP2Runtime(cfg *Config, runID string) *p2Runtime {
	rt := &p2Runtime{pending: map[string][]string{}, running: map[string]bool{},
		touched: map[string]map[string]bool{}}
	rt.locks = newP2FileLockManager(rt.isCancelled, func(waiter, holder, absPath string) {
		p2AppendMessage(cfg, runID, p2Message{FromID: "sistema", FromName: "Projeto v2", Kind: "sistema",
			Text: fmt.Sprintf("Trava de arquivo: %s está editando %s; %s tentou o mesmo arquivo e está esperando liberar (ao liberar, relê o conteúdo atual antes de editar).", holder, absPath, waiter)})
	})
	return rt
}

// ensureLocks: runtimes montados na mão (testes/rotas antigas) ganham a
// trava na primeira rodada, sem corrida entre slots.
func (rt *p2Runtime) ensureLocks(cfg *Config, runID string) *p2FileLockManager {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.locks == nil {
		fresh := newP2Runtime(cfg, runID)
		rt.locks = fresh.locks
		rt.locks.cancelled = rt.isCancelled
	}
	if rt.touched == nil {
		rt.touched = map[string]map[string]bool{}
	}
	if rt.pending == nil {
		rt.pending = map[string][]string{}
	}
	if rt.running == nil {
		rt.running = map[string]bool{}
	}
	return rt.locks
}

func (rt *p2Runtime) recordTouched(slotID, dir, absPath string) {
	rel, err := filepath.Rel(dir, absPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return
	}
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.touched == nil {
		rt.touched = map[string]map[string]bool{}
	}
	if rt.touched[slotID] == nil {
		rt.touched[slotID] = map[string]bool{}
	}
	rt.touched[slotID][filepath.ToSlash(rel)] = true
}

func (rt *p2Runtime) touchedFiles(slotID string) []string {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	var out []string
	for rel := range rt.touched[slotID] {
		out = append(out, rel)
	}
	sort.Strings(out)
	return out
}

/* -------- trava de arquivo (modelos na mesma pasta) -------- */

// p2FileLockTimeout: quanto um modelo espera a trava de um arquivo
// antes de devolver o problema pra coordenação pelo chat. Aprovação
// humana pode demorar, então o teto é generoso.
const p2FileLockTimeout = 3 * time.Minute

type p2FileLockHolder struct {
	ownerID   string
	ownerName string
	done      chan struct{}
}

// p2FileLockManager: uma trava por caminho absoluto. Arquivos
// diferentes andam em paralelo; mesmo arquivo serializa
// aprovação+escrita. Quem espera é avisado no chat da equipe uma vez.
type p2FileLockManager struct {
	mu        sync.Mutex
	holders   map[string]*p2FileLockHolder
	timeout   time.Duration
	cancelled func() bool
	notify    func(waiter, holder, absPath string)
}

func newP2FileLockManager(cancelled func() bool, notify func(waiter, holder, absPath string)) *p2FileLockManager {
	return &p2FileLockManager{holders: map[string]*p2FileLockHolder{},
		timeout: p2FileLockTimeout, cancelled: cancelled, notify: notify}
}

// hookFor devolve o hook de trava de um slot (agentOptions.FileLock).
func (m *p2FileLockManager) hookFor(ownerID, ownerName string) fileLockHook {
	return func(absPath string) (*fileLockGrant, string) {
		return m.acquire(ownerID, ownerName, absPath)
	}
}

func (m *p2FileLockManager) acquire(ownerID, ownerName, absPath string) (*fileLockGrant, string) {
	key := p2PathKey(absPath)
	timeout := m.timeout
	if timeout <= 0 {
		timeout = p2FileLockTimeout
	}
	deadline := time.Now().Add(timeout)
	waited := false
	holderName := ""
	for {
		m.mu.Lock()
		holder, held := m.holders[key]
		if !held {
			h := &p2FileLockHolder{ownerID: ownerID, ownerName: ownerName, done: make(chan struct{})}
			m.holders[key] = h
			m.mu.Unlock()
			var once sync.Once
			return &fileLockGrant{Waited: waited, Holder: holderName, Release: func() {
				once.Do(func() {
					m.mu.Lock()
					if m.holders[key] == h {
						delete(m.holders, key)
					}
					m.mu.Unlock()
					close(h.done)
				})
			}}, ""
		}
		if holder.ownerID == ownerID {
			m.mu.Unlock()
			return nil, fmt.Sprintf("Você já está editando %s nesta rodada — termine essa edição antes de mexer no mesmo arquivo de novo. Se foi um colega com o mesmo nome, combine pelo chat da equipe (team_message/team_help) quem fica com ele.", absPath)
		}
		holderName = holder.ownerName
		done := holder.done
		m.mu.Unlock()

		if !waited {
			waited = true
			if m.notify != nil {
				m.notify(ownerName, holderName, absPath) // fora da trava do manager
			}
		}
		if m.cancelled != nil && m.cancelled() {
			return nil, fmt.Sprintf("Execução cancelada enquanto você esperava a trava de %s (quem segurava: %s). Não editei nada. Se a equipe continuar, combine pelo chat (team_message/team_help) quem edita esse arquivo.", absPath, holderName)
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil, fmt.Sprintf("Esperei demais a trava de %s (quem segura: %s) e não editei nada pra não pisar no colega. Combine pelo chat da equipe (team_message/team_help) quem fica com esse arquivo, trabalhe em outro arquivo enquanto isso ou tente de novo depois que ele avisar que liberou.", absPath, holderName)
		}
		wait := remaining
		if wait > 50*time.Millisecond {
			wait = 50 * time.Millisecond // acorda pra checar cancelamento
		}
		select {
		case <-done:
			// Liberou: volta pro topo e tenta pegar (relê o arquivo já
			// com a trava, no runBuiltinTool).
		case <-time.After(wait):
		}
	}
}

// p2PathKey: chave canônica de caminho pra trava/agrupamento — limpa,
// resolve symlink quando dá e ignora caixa no Windows. Assim
// "pasta/./a.txt", symlink pra mesma pasta e "PASTA\A.TXT" (Windows)
// caem na mesma trava.
func p2PathKey(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = filepath.Clean(path)
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	} else if parent, err := filepath.EvalSymlinks(filepath.Dir(abs)); err == nil {
		abs = filepath.Join(parent, filepath.Base(abs))
	}
	abs = filepath.Clean(abs)
	if runtime.GOOS == "windows" {
		abs = strings.ToLower(abs)
	}
	return abs
}

// p2SameDirSlots: slots que dividem a mesma pasta física que o slot.
func p2SameDirSlots(slots []p2SlotRun, slotID string) []p2SlotRun {
	var me *p2SlotRun
	for i := range slots {
		if slots[i].ID == slotID {
			me = &slots[i]
		}
	}
	if me == nil {
		return nil
	}
	key := p2PathKey(me.Dir)
	var out []p2SlotRun
	for _, sl := range slots {
		if sl.ID != slotID && p2PathKey(sl.Dir) == key {
			out = append(out, sl)
		}
	}
	return out
}

func p2UniqueDirCount(slots []p2SlotRun) int {
	seen := map[string]bool{}
	for _, sl := range slots {
		seen[p2PathKey(sl.Dir)] = true
	}
	return len(seen)
}

// p2SlotAgentName: nome nas aprovações/eventos — modelo + slot; com
// colegas na mesma pasta, inclui a pasta compartilhada pra pessoa
// saber exatamente onde aquela escrita vai cair.
func p2SlotAgentName(run *p2Run, slot *p2SlotRun) string {
	name := slot.ModelName + " · " + slot.Name
	if same := p2SameDirSlots(run.Slots, slot.ID); len(same) > 0 {
		name += " · pasta compartilhada " + slot.Dir
	}
	return name
}

func (rt *p2Runtime) isCancelled() bool {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return rt.cancelled
}

func (rt *p2Runtime) waitIfPaused() bool {
	for {
		rt.mu.Lock()
		if rt.cancelled {
			rt.mu.Unlock()
			return false
		}
		if !rt.paused {
			rt.mu.Unlock()
			return true
		}
		ch := rt.pauseCh
		rt.mu.Unlock()
		<-ch
	}
}

func (rt *p2Runtime) setPaused(p bool) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.done || rt.cancelled {
		return
	}
	if p && !rt.paused {
		rt.paused = true
		rt.pauseCh = make(chan struct{})
	} else if !p && rt.paused {
		rt.paused = false
		close(rt.pauseCh)
	}
}

func (rt *p2Runtime) cancel() {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.done {
		return
	}
	rt.cancelled = true
	if rt.paused {
		rt.paused = false
		close(rt.pauseCh)
	}
}

func p2StorePath(cfg *Config) string {
	return filepath.Join(profileHomeDir(cfg), "projeto2.json")
}

func p2Load(cfg *Config) p2Store {
	var st p2Store
	readJSONFile(p2StorePath(cfg), &st)
	if st.Configs == nil {
		st.Configs = []p2Config{}
	}
	if st.Runs == nil {
		st.Runs = []p2Run{}
	}
	return st
}

func p2Save(cfg *Config, st p2Store) error {
	if len(st.Runs) > 20 {
		st.Runs = st.Runs[len(st.Runs)-20:]
	}
	return writeJSONAtomic(p2StorePath(cfg), st)
}

// p2UpdateRun: lê, altera e grava um run sob trava; devolve cópia.
func p2UpdateRun(cfg *Config, runID string, fn func(*p2Run)) (*p2Run, bool) {
	p2Mu.Lock()
	defer p2Mu.Unlock()
	st := p2Load(cfg)
	for i := range st.Runs {
		if st.Runs[i].ID == runID {
			fn(&st.Runs[i])
			_ = p2Save(cfg, st)
			cp := st.Runs[i]
			return &cp, true
		}
	}
	return nil, false
}

func p2GetRun(cfg *Config, runID string) (*p2Run, bool) {
	p2Mu.Lock()
	defer p2Mu.Unlock()
	st := p2Load(cfg)
	for i := range st.Runs {
		if st.Runs[i].ID == runID {
			cp := st.Runs[i]
			return &cp, true
		}
	}
	return nil, false
}

// p2Colors: tons de cinza (UI monocromática) — um por modelo/pasta.
var p2Colors = []string{"#f5f5f5", "#d4d4d4", "#a3a3a3", "#737373", "#525252", "#e5e5e5", "#8a8a8a", "#c2c2c2"}

// p2IsGrayHex: "#rrggbb" sem matiz (r=g=b). Cor salva antiga/com matiz
// é trocada por um cinza da paleta na validação.
func p2IsGrayHex(color string) bool {
	if len(color) != 7 || color[0] != '#' {
		return false
	}
	r, g, b := color[1:3], color[3:5], color[5:7]
	if !strings.EqualFold(r, g) || !strings.EqualFold(g, b) {
		return false
	}
	for _, c := range color[1:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return false
		}
	}
	return true
}

// p2VisibleModels: Free-Models prontos + modelos de provedores conectados
// (regra do Nick: sem chave, só Free-Models aparecem).
func p2VisibleModels(cfg *Config) []CatalogModel {
	var out []CatalogModel
	for _, m := range Catalog {
		if m.Ready {
			out = append(out, m)
			continue
		}
		pc := cfg.Providers[m.Provider]
		if pc.Connected || pc.APIKey != "" {
			out = append(out, m)
		}
	}
	return out
}

func p2ModelAllowed(cfg *Config, provider, model string) bool {
	if provider == "" || model == "" {
		return false
	}
	for _, m := range p2VisibleModels(cfg) {
		if m.Provider == provider && m.ID == model {
			return true
		}
	}
	// Personalizado conectado pode usar modelo fora do catálogo.
	if provider == "custom" {
		pc := cfg.Providers["custom"]
		return pc.Connected && pc.BaseURL != ""
	}
	return false
}

func p2ModelName(provider, model string) string {
	if cm := catalogModel(provider, model); cm != nil {
		return cm.Name
	}
	return model
}

// p2ValidateConfig normaliza e valida; cria pastas quando Create/relativa.
// Vale 2+ modelos na MESMA pasta (inclusive uma única pasta pra todos),
// o mesmo modelo em várias pastas e mistura dos dois. O teto
// (maxFolders no JSON, nome antigo) limita o número de slots/modelos.
func p2ValidateConfig(cfg *Config, in p2Config) (p2Config, error) {
	out := in
	if strings.TrimSpace(out.Name) == "" {
		out.Name = "Projeto v2"
	}
	if out.MainDir == "" {
		out.MainDir = cfg.projectDir()
	}
	if !filepath.IsAbs(out.MainDir) {
		out.MainDir = filepath.Join(cfg.projectDir(), out.MainDir)
	}
	out.MainDir = filepath.Clean(out.MainDir)
	maxF := out.MaxFolders
	if maxF < 2 || maxF > p2MaxFoldersHard {
		maxF = 6
	}
	out.MaxFolders = maxF
	if len(out.Slots) < 2 {
		return out, fmt.Errorf("o Projeto v2 precisa de pelo menos 2 modelos (podem dividir a mesma pasta ou cada um ter a sua)")
	}
	if len(out.Slots) > maxF {
		return out, fmt.Errorf("máximo de %d modelos/pastas neste Projeto v2 (ajuste o teto se quiser mais)", maxF)
	}
	seenID := map[string]bool{}
	dirCreate := map[string]bool{} // pasta física -> algum modelo pediu criar
	for i := range out.Slots {
		sl := &out.Slots[i]
		if sl.ID == "" || seenID[sl.ID] {
			// ID único de verdade, mesmo se "pasta-N" já estiver em uso.
			base := fmt.Sprintf("pasta-%d", i+1)
			sl.ID = base
			for n := 2; seenID[sl.ID]; n++ {
				sl.ID = fmt.Sprintf("%s-%d", base, n)
			}
		}
		seenID[sl.ID] = true
		if strings.TrimSpace(sl.Name) == "" {
			sl.Name = fmt.Sprintf("Pasta %d", i+1)
		}
		if strings.TrimSpace(sl.Dir) == "" {
			sl.Dir = filepath.Join(out.MainDir, fmt.Sprintf("pasta-%d", i+1))
			sl.Create = true
		}
		if !filepath.IsAbs(sl.Dir) {
			sl.Dir = filepath.Join(out.MainDir, sl.Dir)
			sl.Create = true
		}
		sl.Dir = filepath.Clean(sl.Dir)
		// Mesma pasta pra 2+ modelos é permitido (pasta compartilhada,
		// com trava por arquivo); mesmo modelo em várias pastas também.
		if sl.Create {
			dirCreate[p2PathKey(sl.Dir)] = true
		}
		if sl.Provider == "" || sl.Model == "" {
			sl.Provider, sl.Model = cfg.Provider, cfg.activeProvider().Model
		}
		if !p2ModelAllowed(cfg, sl.Provider, sl.Model) {
			return out, fmt.Errorf("modelo %s (%s) não está disponível: sem chave só entram os Free-Models; conecte o provedor em Configurações → API Keys pra usar os dele", sl.Model, sl.Provider)
		}
		if sl.Assistant != "" && assistantByID(sl.Assistant) == nil {
			return out, fmt.Errorf("assistente %q não existe no catálogo", sl.Assistant)
		}
		if sl.Effort == "" {
			sl.Effort = cfg.Effort
		}
		sl.Effort = effortByID(sl.Effort).ID
		if !p2IsGrayHex(sl.Color) {
			sl.Color = p2Colors[i%len(p2Colors)]
		}
	}
	// Pastas: se um modelo da pasta compartilhada pediu "criar", a pasta
	// é criada pros colegas dela também (ordem dos slots não importa).
	checkedDir := map[string]bool{}
	for i := range out.Slots {
		sl := &out.Slots[i]
		key := p2PathKey(sl.Dir)
		if dirCreate[key] {
			sl.Create = true
		}
		if checkedDir[key] {
			continue
		}
		checkedDir[key] = true
		if sl.Create {
			if err := os.MkdirAll(sl.Dir, 0o755); err != nil {
				return out, fmt.Errorf("não consegui criar a pasta %s: %w", sl.Dir, err)
			}
		} else if info, err := os.Stat(sl.Dir); err != nil || !info.IsDir() {
			return out, fmt.Errorf("a pasta %s não existe (marque \"criar\" pra eu criar)", sl.Dir)
		}
	}
	if out.LeaderSlotID == "" || !seenID[out.LeaderSlotID] {
		out.LeaderSlotID = out.Slots[0].ID
	}
	if err := os.MkdirAll(out.MainDir, 0o755); err != nil {
		return out, fmt.Errorf("não consegui abrir a pasta principal %s: %w", out.MainDir, err)
	}
	return out, nil
}

func p2Snapshot(dir string) map[string]string {
	out := map[string]string{}
	_ = filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			switch info.Name() {
			case ".git", "node_modules", ".freecode":
				return filepath.SkipDir
			}
			return nil
		}
		if info.Size() > 2<<20 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return nil
		}
		sum := sha256.Sum256(data)
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		if len(out) > 2000 {
			return filepath.SkipAll
		}
		return nil
	})
	return out
}

func p2ChangedFiles(baseline map[string]string, dir string) []string {
	now := p2Snapshot(dir)
	var changed []string
	for rel, h := range now {
		if baseline[rel] != h {
			changed = append(changed, rel)
		}
	}
	for rel := range baseline {
		if _, ok := now[rel]; !ok {
			changed = append(changed, rel+" (removido)")
		}
	}
	sort.Strings(changed)
	return changed
}

func p2NewRun(cfg *Config, conf p2Config, task string) p2Run {
	run := p2Run{
		ID: "p2-" + randomHex(6), ConfigID: conf.ID, Name: conf.Name,
		Task: task, Status: "aguardando-inicio", MainDir: conf.MainDir,
		LeaderSlotID: conf.LeaderSlotID, CreatedAt: time.Now().Unix(),
		Messages: []p2Message{}, Baseline: map[string]map[string]string{},
	}
	for _, sl := range conf.Slots {
		run.Slots = append(run.Slots, p2SlotRun{
			p2SlotCfg: sl, ModelName: p2ModelName(sl.Provider, sl.Model),
			Status: "fila", ChangedFiles: []string{},
		})
		run.Baseline[sl.ID] = p2Snapshot(sl.Dir)
	}
	return run
}

func p2SlotByID(run *p2Run, id string) *p2SlotRun {
	for i := range run.Slots {
		if run.Slots[i].ID == id {
			return &run.Slots[i]
		}
	}
	return nil
}

// p2AppendMessage grava no chat da equipe respeitando o teto anti-loop
// (mensagem do usuário/sistema sempre entra).
func p2AppendMessage(cfg *Config, runID string, msg p2Message) (p2Message, bool) {
	if msg.ID == "" {
		msg.ID = "msg-" + randomHex(5)
	}
	if msg.At == 0 {
		msg.At = time.Now().Unix()
	}
	accepted := false
	p2UpdateRun(cfg, runID, func(run *p2Run) {
		modelMsgs := 0
		for _, m := range run.Messages {
			if m.FromID != "usuario" && m.FromID != "sistema" {
				modelMsgs++
			}
		}
		if msg.FromID != "usuario" && msg.FromID != "sistema" && modelMsgs >= p2MaxMessages {
			return
		}
		run.Messages = append(run.Messages, msg)
		if sl := p2SlotByID(run, msg.FromID); sl != nil {
			sl.LastMessage = studioTruncate(msg.Text, 160)
		}
		accepted = true
	})
	return msg, accepted
}

func p2ChatDigest(run *p2Run, max int) string {
	var lines []string
	for _, m := range run.Messages {
		to := "todos"
		if m.ToID != "" {
			if sl := p2SlotByID(run, m.ToID); sl != nil {
				to = sl.Name
			} else {
				to = m.ToID
			}
		}
		lines = append(lines, fmt.Sprintf("[%s -> %s] %s", m.FromName, to, studioTruncate(m.Text, 400)))
	}
	if len(lines) > max {
		lines = lines[len(lines)-max:]
	}
	return strings.Join(lines, "\n")
}

// p2DivideTask: o líder divide a tarefa entre as pastas. Tenta o modelo
// do líder; se falhar/ vier inválido, divisão determinística por papel.
func p2DivideTask(cfg *Config, run *p2Run) {
	deterministic := func() {
		for i := range run.Slots {
			sl := &run.Slots[i]
			role := sl.Role
			if role == "" {
				role = sl.Name
			}
			sl.Assignment = fmt.Sprintf("Cuide da parte de %s desta tarefa, trabalhando só na sua pasta (%s): %s", role, sl.Dir, run.Task)
			if same := p2SameDirSlots(run.Slots, sl.ID); len(same) > 0 {
				var names []string
				for _, c := range same {
					names = append(names, c.Name+" ("+c.ModelName+")")
				}
				sl.Assignment += fmt.Sprintf(" Atenção: você divide essa pasta com %s — combinem pelo chat da equipe quem edita cada arquivo pra não pisarem um no outro (há trava por arquivo, mas combinar evita espera).", strings.Join(names, ", "))
			}
		}
	}
	leader := p2SlotByID(run, run.LeaderSlotID)
	if leader == nil {
		deterministic()
		return
	}
	pc, ok := cfg.Providers[leader.Provider]
	if !ok || pc.BaseURL == "" {
		deterministic()
		return
	}
	pc.Model = leader.Model
	var roster strings.Builder
	for _, sl := range run.Slots {
		shared := ""
		if same := p2SameDirSlots(run.Slots, sl.ID); len(same) > 0 {
			var ids []string
			for _, c := range same {
				ids = append(ids, c.ID)
			}
			shared = " MESMA PASTA que: " + strings.Join(ids, ",")
		}
		fmt.Fprintf(&roster, "- id=%s nome=%q papel=%q modelo=%s pasta=%s%s\n", sl.ID, sl.Name, sl.Role, sl.ModelName, sl.Dir, shared)
	}
	prompt := fmt.Sprintf("Você é o líder de um Projeto v2. Divida a tarefa entre os modelos abaixo (cada um trabalha só na sua pasta — alguns podem dividir a MESMA pasta — e eles conversam num chat da equipe). Pra modelos na mesma pasta, divida por arquivo/área pra não editarem o mesmo arquivo ao mesmo tempo e mande combinarem pelo chat.\nTarefa: %s\nModelos/pastas:\n%s\nResponda SOMENTE um JSON: {\"assignments\":{\"<id>\":\"parte da tarefa deste modelo, clara e completa\"}}", run.Task, roster.String())
	reply, _, err := callProvider(pc, []Message{{Role: "user", Content: prompt}}, nil, effortByID("low"), nil)
	if err != nil {
		deterministic()
		return
	}
	text := reply.Content
	start, end := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if start < 0 || end <= start {
		deterministic()
		return
	}
	var parsed struct {
		Assignments map[string]string `json:"assignments"`
	}
	if json.Unmarshal([]byte(text[start:end+1]), &parsed) != nil || len(parsed.Assignments) == 0 {
		deterministic()
		return
	}
	deterministic()
	for i := range run.Slots {
		if a := strings.TrimSpace(parsed.Assignments[run.Slots[i].ID]); a != "" {
			run.Slots[i].Assignment = a
		}
	}
}

func p2TeamToolDefs() []ToolDef {
	str := map[string]any{"type": "string"}
	return []ToolDef{
		toolDef("team_message", "Manda mensagem no chat da equipe do Projeto v2 (pra um colega pelo id dele, ou pra todos sem 'to'). Use pra avisar que terminou, combinar quem faz o quê — inclusive quem edita cada arquivo se dividirem a mesma pasta — e registrar decisão.", map[string]any{
			"to": str, "text": str, "kind": map[string]any{"type": "string", "description": "mensagem (padrão) ou decisao"},
		}, []string{"text"}),
		toolDef("team_help", "Pede ajuda a um colega (id dele): vira subtarefa pra ele e o resultado volta pelo chat da equipe. Use quando precisar de algo que é da pasta/parte do outro, ou pra combinar quem fica com um arquivo da pasta compartilhada.", map[string]any{
			"to": str, "text": str,
		}, []string{"to", "text"}),
		toolDef("team_share", "Compartilha um arquivo/trecho da SUA pasta com a equipe (ou com um colega) pelo chat.", map[string]any{
			"path": str, "to": str, "text": str,
		}, []string{"path"}),
		toolDef("team_review", "Pede revisão de um arquivo seu a um colega (id dele).", map[string]any{
			"to": str, "path": str, "text": str,
		}, []string{"to", "path"}),
		toolDef("team_memory", "Registra uma decisão/aprendizado da equipe na memória compartilhada do projeto, com proveniência.", map[string]any{
			"title": str, "text": str,
		}, []string{"text"}),
		toolDef("team_inbox", "Lê as mensagens novas do chat da equipe endereçadas a você ou a todos.", map[string]any{}, nil),
	}
}

// p2Execute roda o Projeto v2 até o fim (ou pausa/cancelamento).
// approve/emit vêm do servidor (janela) ou do daemon (caixa).
func p2Execute(cfg *Config, runID string, approve Approver, emit func(AgentEvent)) (string, error) {
	run, ok := p2GetRun(cfg, runID)
	if !ok {
		return "", fmt.Errorf("execução do Projeto v2 não encontrada")
	}
	rt := newP2Runtime(cfg, runID)
	p2Mu.Lock()
	p2Runtimes[runID] = rt
	p2Mu.Unlock()
	defer func() {
		rt.mu.Lock()
		rt.done = true
		rt.mu.Unlock()
	}()

	p2UpdateRun(cfg, runID, func(r *p2Run) {
		r.Status = "trabalhando"
		for i := range r.Slots {
			if r.Slots[i].Status == "fila" || r.Slots[i].Status == "" {
				r.Slots[i].Status = "fila"
			}
		}
	})
	p2AppendMessage(cfg, runID, p2Message{FromID: "sistema", FromName: "Projeto v2", Kind: "sistema",
		Text: fmt.Sprintf("Execução começou: %d modelos em %d pasta(s)%s. Tarefa: %s", len(run.Slots), p2UniqueDirCount(run.Slots), map[bool]string{true: " (há pasta compartilhada: trava por arquivo ligada)", false: ""}[p2UniqueDirCount(run.Slots) < len(run.Slots)], studioTruncate(run.Task, 300))})
	emit(AgentEvent{Type: "projeto2", Text: "Projeto v2 trabalhando", Status: "trabalhando"})

	sem := make(chan struct{}, cfg.agentParallel())
	var wg sync.WaitGroup
	for _, sl := range run.Slots {
		sl := sl
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			p2RunSlot(cfg, runID, sl.ID, rt, approve, emit, "")
		}()
	}
	wg.Wait()

	// Rodadas extras: ajuda/usuário que chegou enquanto trabalhavam.
	for round := 0; round < p2MaxHelpRounds; round++ {
		if rt.isCancelled() {
			break
		}
		rt.mu.Lock()
		var todo []string
		for slotID, items := range rt.pending {
			if len(items) > 0 {
				todo = append(todo, slotID)
			}
		}
		rt.mu.Unlock()
		if len(todo) == 0 {
			break
		}
		var wg2 sync.WaitGroup
		for _, slotID := range todo {
			slotID := slotID
			wg2.Add(1)
			go func() {
				defer wg2.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				p2RunSlot(cfg, runID, slotID, rt, approve, emit, "extra")
			}()
		}
		wg2.Wait()
	}

	final, _ := p2GetRun(cfg, runID)
	status := "pronto"
	if rt.isCancelled() {
		status = "cancelado"
	} else {
		allErr := true
		for _, sl := range final.Slots {
			if sl.Status != "erro" {
				allErr = false
			}
		}
		if allErr && len(final.Slots) > 0 {
			status = "erro"
		}
	}
	synthesis := p2Synthesize(cfg, final)
	p2UpdateRun(cfg, runID, func(r *p2Run) {
		r.Status = status
		r.Synthesis = synthesis
		r.FinishedAt = time.Now().Unix()
		for i := range r.Slots {
			r.Slots[i].ChangedFiles = p2ChangedFiles(r.Baseline[r.Slots[i].ID], r.Slots[i].Dir)
			if r.Slots[i].Status == "trabalhando" || r.Slots[i].Status == "fila" {
				if status == "cancelado" {
					r.Slots[i].Status = "cancelado"
				} else {
					r.Slots[i].Status = "pronto"
				}
			}
		}
	})
	p2AppendMessage(cfg, runID, p2Message{FromID: "sistema", FromName: "Projeto v2", Kind: "sistema",
		Text: "Execução " + status + ". " + studioTruncate(synthesis, 500)})
	if synthesis != "" {
		_, _ = addMemoryNote(final.MainDir, "Projeto v2: "+final.Name, synthesis+"\n\nTarefa: "+final.Task, []string{"projeto-v2"}, "Projeto v2 (chat da equipe)")
	}
	inboxAddSimple("result", "Projeto v2 "+status+": "+final.Name, studioTruncate(synthesis, 1000), "projeto2", "Projeto v2")
	emit(AgentEvent{Type: "projeto2", Text: synthesis, Status: status})
	if status == "erro" {
		return synthesis, fmt.Errorf("todos os modelos falharam — veja o chat da equipe")
	}
	return synthesis, nil
}

func p2Synthesize(cfg *Config, run *p2Run) string {
	var parts []string
	// Arquivo de pasta compartilhada aparece uma vez só na síntese
	// (ChangedFiles por slot pode repetir; aqui não duplica igual).
	seenShared := map[string]bool{}
	for _, sl := range run.Slots {
		changed := p2ChangedFiles(run.Baseline[sl.ID], sl.Dir)
		var fresh []string
		shared := len(p2SameDirSlots(run.Slots, sl.ID)) > 0
		for _, rel := range changed {
			key := p2PathKey(sl.Dir) + "|" + rel
			if shared && seenShared[key] {
				continue
			}
			seenShared[key] = true
			fresh = append(fresh, rel)
		}
		line := fmt.Sprintf("%s (%s, pasta %s%s): %s", sl.Name, sl.ModelName, sl.Dir,
			map[bool]string{true: ", compartilhada", false: ""}[shared], sl.Status)
		if len(fresh) > 0 {
			line += " — arquivos: " + strings.Join(fresh, ", ")
		} else if shared && len(changed) > 0 {
			line += " — arquivos da pasta compartilhada já listados acima"
		}
		if sl.Result != "" {
			line += "\n" + studioTruncate(sl.Result, 600)
		}
		if sl.Error != "" {
			line += "\nErro: " + studioTruncate(sl.Error, 300)
		}
		parts = append(parts, line)
	}
	return "Resumo do líder:\n" + strings.Join(parts, "\n\n") +
		"\n\nNada foi integrado ainda: veja a prévia de integração e aprove o que entra no projeto principal (" + run.MainDir + ")."
}

// p2SlotSystemExtra: prompt do sistema do slot, com colegas marcados
// como MESMA pasta vs outra pasta e as regras da pasta compartilhada.
func p2SlotSystemExtra(run *p2Run, slot *p2SlotRun, assistantExtra string) string {
	same := p2SameDirSlots(run.Slots, slot.ID)
	sameIDs := map[string]bool{}
	var sameNames []string
	for _, c := range same {
		sameIDs[c.ID] = true
		sameNames = append(sameNames, fmt.Sprintf("%s (id=%s, modelo=%s)", c.Name, c.ID, c.ModelName))
	}
	var colleagues strings.Builder
	for _, sl := range run.Slots {
		if sl.ID == slot.ID {
			continue
		}
		where := "outra pasta: " + sl.Dir
		if sameIDs[sl.ID] {
			where = "MESMA PASTA que você (" + sl.Dir + ")"
		}
		fmt.Fprintf(&colleagues, "- %s (id=%s, papel=%s, modelo=%s, %s)\n", sl.Name, sl.ID, sl.Role, sl.ModelName, where)
	}
	shared := ""
	if len(same) > 0 {
		shared = fmt.Sprintf(`
PASTA COMPARTILHADA: você divide %s com %s. Vocês veem e editam os MESMOS arquivos.
- Antes de editar, combine pelo chat da equipe (team_message) quem edita o quê; avise quando for mexer num arquivo que o colega também usa e quando liberar.
- Existe trava de arquivo: quem está escrevendo/editando um arquivo segura a trava dele durante aprovação+escrita; se você tentar o mesmo arquivo, você ESPERA (o chat avisa quem segura) e, ao liberar, o conteúdo atual é relido antes da sua edição. Arquivos diferentes andam em paralelo sem travar.
- Não pise no colega: nunca sobrescreva um arquivo inteiro com base numa leitura velha. Se uma escrita for recusada porque o arquivo mudou enquanto você esperava, releia o conteúdo atual que veio na resposta, incorpore a mudança do colega e só então reescreva. Se a espera estourar o tempo ou a execução cancelar, coordene pelo chat (team_message/team_help) quem fica com o arquivo.
- Prefira edit_file em trechos pequenos a write_file no arquivo inteiro quando o colega também trabalha nele.`, slot.Dir, strings.Join(sameNames, ", "))
	}
	return fmt.Sprintf(`MODO PROJETO V2 — você é o modelo %q (id=%s, papel=%s) e trabalha SOMENTE na sua pasta: %s. Ler/escrever fora da sua pasta é bloqueado; não pise no arquivo do colega de outra pasta — peça com team_help.%s
Colegas:
%sLíder da equipe: %s.
Chat da equipe: use team_message pra avisar/combinar/decidir, team_help pra pedir algo a um colega (vira subtarefa pra ele), team_share pra compartilhar arquivo seu, team_review pra pedir revisão, team_memory pra registrar decisão e team_inbox pra ler mensagens novas. Avise no chat quando terminar sua parte e o que mudou.
Histórico recente do chat:
%s%s`, slot.Name, slot.ID, slot.Role, slot.Dir, shared, colleagues.String(), run.LeaderSlotID, p2ChatDigest(run, 20), assistantExtra)
}

// p2RunSlot: um modelo trabalhando (rodada principal ou extra de ajuda).
func p2RunSlot(cfg *Config, runID, slotID string, rt *p2Runtime, approve Approver, emit func(AgentEvent), phase string) {
	if !rt.waitIfPaused() {
		return
	}
	run, ok := p2GetRun(cfg, runID)
	if !ok {
		return
	}
	slot := p2SlotByID(run, slotID)
	if slot == nil {
		return
	}
	locks := rt.ensureLocks(cfg, runID)
	rt.mu.Lock()
	if rt.running[slotID] {
		rt.mu.Unlock()
		return
	}
	rt.running[slotID] = true
	extra := rt.pending[slotID]
	rt.pending[slotID] = nil
	rt.mu.Unlock()
	defer func() {
		rt.mu.Lock()
		rt.running[slotID] = false
		rt.mu.Unlock()
	}()

	assignment := slot.Assignment
	if assignment == "" {
		assignment = run.Task
	}
	taskText := assignment
	if phase == "extra" || len(extra) > 0 {
		taskText = "Pedidos que chegaram pelo chat da equipe pra você:\n- " + strings.Join(extra, "\n- ") +
			"\n\nResolva na sua pasta e responda pelo chat (team_message) pra quem pediu. Tarefa geral da equipe: " + run.Task
		p2UpdateRun(cfg, runID, func(r *p2Run) {
			if sl := p2SlotByID(r, slotID); sl != nil {
				sl.HelpRounds++
			}
		})
	}
	p2UpdateRun(cfg, runID, func(r *p2Run) {
		if sl := p2SlotByID(r, slotID); sl != nil {
			sl.Status = "trabalhando"
			sl.StartedAt = time.Now().Unix()
			sl.Error = ""
		}
	})

	slotCfg := cfg.clone()
	slotCfg.ProjectDir = slot.Dir
	slotCfg.Provider = slot.Provider
	slotCfg.Effort = slot.Effort
	slotCfg.Mode = "build"
	if pc, ok := slotCfg.Providers[slot.Provider]; ok {
		pc.Model = slot.Model
		slotCfg.Providers[slot.Provider] = pc
	}

	assistantExtra := ""
	if a := assistantByID(slot.Assistant); a != nil {
		assistantExtra = fmt.Sprintf("\nASSISTENTE ESPECIALISTA DESTE MODELO: %s (%s).\n%s\nLimites: %s", a.Name, a.Category, a.Prompt, a.Limits)
	}
	systemExtra := p2SlotSystemExtra(run, slot, assistantExtra)

	handler := func(name string, args map[string]any) (string, bool) {
		return p2TeamTool(cfg, runID, slotID, rt, name, args)
	}
	agentName := p2SlotAgentName(run, slot)
	slotEmit := func(ev AgentEvent) {
		ev.AgentName = agentName
		ev.Role = slot.Role
		if ev.Type == "usage" && ev.Provider != "" {
			p2UpdateRun(cfg, runID, func(r *p2Run) {
				if sl := p2SlotByID(r, slotID); sl != nil {
					sl.ActualProvider, sl.ActualModel = ev.Provider, ev.Model
				}
			})
		}
		if ev.Type == "token" || ev.Type == "done" {
			return
		}
		emit(ev)
	}
	result, _, err := runAgent(slotCfg, nil, taskText, agentOptions{
		ProviderID: slot.Provider, ModelID: slot.Model, SystemExtra: systemExtra,
		IsSubagent: true, RestrictProject: true, Checkpoint: &checkpointSession{},
		ExtraTools: p2TeamToolDefs(), ExtraToolHandler: handler,
		Cancelled: rt.isCancelled, WaitIfPaused: rt.waitIfPaused,
		AgentName: agentName, Role: slot.Role,
		// Trava por arquivo (pasta compartilhada) + atribuição por modelo.
		// Checkpoint é por slot mesmo na mesma pasta.
		FileLock: locks.hookFor(slotID, agentName),
		OnFileWritten: func(absPath string) {
			rt.recordTouched(slotID, slot.Dir, absPath)
		},
	}, approve, slotEmit)

	p2UpdateRun(cfg, runID, func(r *p2Run) {
		sl := p2SlotByID(r, slotID)
		if sl == nil {
			return
		}
		sl.ChangedFiles = p2ChangedFiles(r.Baseline[slotID], sl.Dir)
		seenTouched := map[string]bool{}
		for _, rel := range sl.TouchedFiles {
			seenTouched[rel] = true
		}
		for _, rel := range rt.touchedFiles(slotID) {
			if !seenTouched[rel] {
				sl.TouchedFiles = append(sl.TouchedFiles, rel)
				seenTouched[rel] = true
			}
		}
		sort.Strings(sl.TouchedFiles)
		sl.FinishedAt = time.Now().Unix()
		if err != nil {
			if rt.isCancelled() {
				sl.Status = "cancelado"
			} else {
				sl.Status = "erro"
				sl.Error = studioTruncate(err.Error(), 800)
			}
		} else {
			sl.Status = "pronto"
			if phase != "extra" {
				sl.Result = studioTruncate(result, 4000)
			} else if result != "" {
				sl.Result = studioTruncate(sl.Result+"\n"+result, 4000)
			}
		}
	})
	if err == nil && result != "" {
		p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: slot.Name + " (" + slot.ModelName + ")",
			Kind: "resultado", Text: studioTruncate(result, 1200)})
	}
	emit(AgentEvent{Type: "projeto2", Text: slot.Name + " terminou a rodada", Status: "trabalhando", AgentName: agentName})
}

func p2TeamTool(cfg *Config, runID, slotID string, rt *p2Runtime, name string, args map[string]any) (string, bool) {
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	run, ok := p2GetRun(cfg, runID)
	if !ok {
		return "Execução não encontrada.", true
	}
	me := p2SlotByID(run, slotID)
	if me == nil {
		return "Modelo/pasta não encontrado.", true
	}
	fromName := me.Name + " (" + me.ModelName + ")"
	switch name {
	case "team_message":
		kind := get("kind")
		if kind != "decisao" {
			kind = "mensagem"
		}
		_, accepted := p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: fromName, ToID: get("to"), Kind: kind, Text: get("text")})
		if !accepted {
			return "Teto de mensagens do chat atingido (anti-loop). Termine sua parte e resuma.", true
		}
		if kind == "decisao" {
			_, _ = addMemoryNote(run.MainDir, "Decisão Projeto v2: "+studioTruncate(get("text"), 80), get("text"), []string{"projeto-v2", "decisao"}, "Projeto v2 · "+fromName)
		}
		return "Mensagem enviada no chat da equipe.", true
	case "team_help", "team_review":
		to := get("to")
		target := p2SlotByID(run, to)
		if target == nil || to == slotID {
			return "Colega inválido: use o id de um colega.", true
		}
		text := get("text")
		kind := "ajuda"
		if name == "team_review" {
			kind = "revisao"
			att := p2ReadOwnFile(me.Dir, get("path"))
			text = strings.TrimSpace(text + "\nRevise o arquivo " + get("path") + " da pasta de " + me.Name + " (conteúdo compartilhado no chat).")
			p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: fromName, ToID: to, Kind: kind, Text: text, Attachment: att})
		} else {
			p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: fromName, ToID: to, Kind: kind, Text: text})
		}
		rt.mu.Lock()
		rt.pending[to] = append(rt.pending[to], fmt.Sprintf("[%s de %s] %s", kind, fromName, text))
		rt.mu.Unlock()
		return "Pedido enviado pra " + target.Name + ": vira subtarefa pra ele e o resultado volta pelo chat. Continue sua parte sem esperar parado.", true
	case "team_share":
		att := p2ReadOwnFile(me.Dir, get("path"))
		if strings.HasPrefix(att, "Erro:") {
			return att, true
		}
		text := get("text")
		if text == "" {
			text = "Compartilhando " + get("path") + " da minha pasta."
		}
		p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: fromName, ToID: get("to"), Kind: "compartilhou", Text: text, Attachment: att})
		return "Arquivo compartilhado no chat da equipe.", true
	case "team_memory":
		title := get("title")
		if title == "" {
			title = "Projeto v2: " + studioTruncate(get("text"), 80)
		}
		if _, err := addMemoryNote(run.MainDir, title, get("text"), []string{"projeto-v2"}, "Projeto v2 · "+fromName); err != nil {
			return "Erro ao registrar na memória: " + err.Error(), true
		}
		p2AppendMessage(cfg, runID, p2Message{FromID: slotID, FromName: fromName, Kind: "decisao", Text: "Registrei na memória: " + title})
		return "Registrado na memória compartilhada do projeto.", true
	case "team_inbox":
		var lines []string
		for _, m := range run.Messages {
			if m.FromID == slotID {
				continue
			}
			if m.ToID == "" || m.ToID == slotID {
				line := fmt.Sprintf("[%s] %s", m.FromName, m.Text)
				if m.Attachment != "" {
					line += "\n" + studioTruncate(m.Attachment, 3000)
				}
				lines = append(lines, line)
			}
		}
		if len(lines) > 20 {
			lines = lines[len(lines)-20:]
		}
		if len(lines) == 0 {
			return "Nenhuma mensagem nova pra você no chat da equipe.", true
		}
		return strings.Join(lines, "\n"), true
	}
	return "", false
}

func p2ReadOwnFile(dir, path string) string {
	abs, inside := resolvePath(dir, path)
	if !inside {
		return "Erro: só dá pra compartilhar arquivo da sua própria pasta."
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		return "Erro: " + err.Error()
	}
	return "Arquivo: " + path + "\n" + truncate(string(data), 8000)
}

/* ---------------- integração no projeto principal ---------------- */

type p2IntegrationFile struct {
	SlotID    string     `json:"slotId"`
	SlotName  string     `json:"slotName"`
	Path      string     `json:"path"`
	Status    string     `json:"status"` // novo|alterado|removido
	Overwrite bool       `json:"overwrite"`
	Diff      []DiffLine `json:"diff,omitempty"`
	// Pasta compartilhada: Dir é a pasta física de origem; SlotIDs são
	// todos os modelos daquela pasta com esse arquivo na prévia (o
	// arquivo aparece UMA vez); Authors/AuthorIDs são quem mexeu de
	// verdade (write/edit), quando dá pra saber.
	Dir       string   `json:"dir,omitempty"`
	SlotIDs   []string `json:"slotIds,omitempty"`
	SlotNames []string `json:"slotNames,omitempty"`
	Authors   []string `json:"authors,omitempty"`
	AuthorIDs []string `json:"authorIds,omitempty"`
}

func p2IntegrationPreview(run *p2Run) []p2IntegrationFile {
	// Agrupa slots pela pasta física: mesmo Dir+rel vindo de modelos da
	// mesma pasta é o MESMO arquivo (uma entrada só). Pastas diferentes
	// gerando o mesmo rel continuam entradas separadas, como antes.
	type group struct {
		dir   string
		slots []p2SlotRun
	}
	var groups []*group
	byDir := map[string]*group{}
	for _, sl := range run.Slots {
		key := p2PathKey(sl.Dir)
		g := byDir[key]
		if g == nil {
			g = &group{dir: sl.Dir}
			byDir[key] = g
			groups = append(groups, g)
		}
		g.slots = append(g.slots, sl)
	}
	var out []p2IntegrationFile
	for _, g := range groups {
		now := p2Snapshot(g.dir)
		diffBySlot := map[string]map[string]bool{}
		relSet := map[string]bool{}
		for _, sl := range g.slots {
			base := run.Baseline[sl.ID]
			diffBySlot[sl.ID] = map[string]bool{}
			for rel, h := range now {
				if base[rel] != h {
					diffBySlot[sl.ID][rel] = true
					relSet[rel] = true
				}
			}
			for rel := range base {
				if _, ok := now[rel]; !ok {
					diffBySlot[sl.ID][rel] = true
					relSet[rel] = true
				}
			}
		}
		var rels []string
		for rel := range relSet {
			rels = append(rels, rel)
		}
		sort.Strings(rels)
		for _, rel := range rels {
			f := p2IntegrationFile{Path: rel, Dir: g.dir}
			for _, sl := range g.slots {
				if diffBySlot[sl.ID][rel] {
					f.SlotIDs = append(f.SlotIDs, sl.ID)
					f.SlotNames = append(f.SlotNames, sl.Name)
				}
				for _, touched := range sl.TouchedFiles {
					if touched == rel {
						f.AuthorIDs = append(f.AuthorIDs, sl.ID)
						f.Authors = append(f.Authors, sl.Name)
					}
				}
			}
			if len(f.Authors) == 0 {
				// Sem registro de quem escreveu (ex.: comando no
				// terminal, execução antiga): atribui aos modelos da
				// pasta que têm esse arquivo na prévia.
				f.AuthorIDs = append([]string(nil), f.SlotIDs...)
				f.Authors = append([]string(nil), f.SlotNames...)
			}
			if len(f.AuthorIDs) > 0 {
				f.SlotID = f.AuthorIDs[0]
				f.SlotName = f.Authors[0]
			} else if len(f.SlotIDs) > 0 {
				f.SlotID = f.SlotIDs[0]
				f.SlotName = f.SlotNames[0]
			}
			src := filepath.Join(g.dir, filepath.FromSlash(rel))
			dst := filepath.Join(run.MainDir, filepath.FromSlash(rel))
			srcData, srcErr := os.ReadFile(src)
			dstData, dstErr := os.ReadFile(dst)
			switch {
			case srcErr != nil:
				f.Status = "removido"
				f.Overwrite = dstErr == nil
				f.Diff = computeDiff(string(dstData), "")
			case dstErr != nil:
				f.Status = "novo"
				f.Diff = computeDiff("", string(srcData))
			default:
				f.Status = "alterado"
				f.Overwrite = string(dstData) != string(srcData)
				f.Diff = computeDiff(string(dstData), string(srcData))
			}
			out = append(out, f)
		}
	}
	if out == nil {
		out = []p2IntegrationFile{}
	}
	return out
}

func p2IntegrationApply(cfg *Config, run *p2Run, files []struct {
	SlotID string `json:"slotId"`
	Path   string `json:"path"`
}, confirm bool) (map[string]any, error) {
	preview := p2IntegrationPreview(run)
	byKey := map[string]p2IntegrationFile{}
	for _, f := range preview {
		byKey[f.SlotID+"|"+f.Path] = f
		// Pasta compartilhada: qualquer modelo da pasta resolve pro
		// mesmo arquivo da prévia (alias), sem duplicar a entrada.
		for _, id := range f.SlotIDs {
			byKey[id+"|"+f.Path] = f
		}
	}
	var chosen []p2IntegrationFile
	chosenSeen := map[string]bool{}
	needsConfirm := false
	for _, sel := range files {
		f, ok := byKey[sel.SlotID+"|"+sel.Path]
		if !ok {
			return nil, fmt.Errorf("arquivo %s do modelo/pasta %s não está na prévia de integração", sel.Path, sel.SlotID)
		}
		// Escolher o mesmo arquivo duas vezes (ou via dois modelos da
		// mesma pasta) aplica uma vez só.
		identity := p2PathKey(f.Dir) + "|" + f.Path
		if chosenSeen[identity] {
			continue
		}
		chosenSeen[identity] = true
		if f.Overwrite {
			needsConfirm = true
		}
		chosen = append(chosen, f)
	}
	if len(chosen) == 0 {
		return nil, fmt.Errorf("nenhum arquivo escolhido pra integrar")
	}
	if needsConfirm && !confirm {
		return nil, fmt.Errorf("integração sobrescreve arquivo existente no projeto principal: confirme explicitamente pra continuar")
	}
	checkpoint := &checkpointSession{}
	var applied []string
	for _, f := range chosen {
		srcDir := f.Dir
		if srcDir == "" {
			if slot := p2SlotByID(run, f.SlotID); slot != nil {
				srcDir = slot.Dir
			}
		}
		src := filepath.Join(srcDir, filepath.FromSlash(f.Path))
		dst := filepath.Join(run.MainDir, filepath.FromSlash(f.Path))
		// Nunca integrar pra fora do projeto principal.
		if _, inside := resolvePath(run.MainDir, dst); !inside {
			return nil, fmt.Errorf("caminho fora do projeto principal: %s", f.Path)
		}
		checkpoint.record(dst)
		if f.Status == "removido" {
			_ = os.Remove(dst)
		} else {
			data, err := os.ReadFile(src)
			if err != nil {
				return nil, err
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(dst, data, 0o644); err != nil {
				return nil, err
			}
		}
		label := f.SlotName
		if len(f.Authors) > 1 {
			label = strings.Join(f.Authors, " + ")
		}
		applied = append(applied, label+": "+f.Path)
	}
	cpID := checkpoint.id()
	p2UpdateRun(cfg, run.ID, func(r *p2Run) {
		r.Status = "integrado"
		r.Integration = &p2Integration{Applied: applied, CheckpointID: cpID, At: time.Now().Unix()}
	})
	p2AppendMessage(cfg, run.ID, p2Message{FromID: "sistema", FromName: "Projeto v2", Kind: "sistema",
		Text: "Integração aprovada pelo usuário: " + strings.Join(applied, ", ") + ". Checkpoint guardado pra desfazer."})
	return map[string]any{"ok": true, "applied": applied, "checkpointId": cpID}, nil
}

func p2IntegrationUndo(cfg *Config, run *p2Run) (map[string]any, error) {
	if run.Integration == nil || run.Integration.CheckpointID == "" {
		return nil, fmt.Errorf("nenhuma integração pra desfazer nesta execução")
	}
	id := run.Integration.CheckpointID
	data, err := os.ReadFile(filepath.Join(checkpointsDir(), id, "manifest.json"))
	if err != nil {
		return nil, fmt.Errorf("checkpoint da integração não encontrado")
	}
	var man checkpointManifest
	if json.Unmarshal(data, &man) != nil {
		return nil, fmt.Errorf("checkpoint da integração corrompido")
	}
	var restored []string
	for _, e := range man.Entries {
		if e.Existed {
			blob, err := os.ReadFile(filepath.Join(checkpointsDir(), id, e.Blob))
			if err != nil {
				continue
			}
			_ = os.MkdirAll(filepath.Dir(e.Path), 0o755)
			if os.WriteFile(e.Path, blob, 0o644) == nil {
				restored = append(restored, filepath.Base(e.Path))
			}
		} else if os.Remove(e.Path) == nil {
			restored = append(restored, filepath.Base(e.Path)+" (removido)")
		}
	}
	p2UpdateRun(cfg, run.ID, func(r *p2Run) {
		if r.Integration != nil {
			r.Integration.Undone = true
		}
		r.Status = "pronto"
	})
	return map[string]any{"ok": true, "restored": restored}, nil
}

/* ---------------- rotas ---------------- */

func registerProjeto2Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/projeto2/state", func(w http.ResponseWriter, r *http.Request) {
		p2Mu.Lock()
		st := p2Load(s.cfg)
		p2Mu.Unlock()
		var assistants []map[string]any
		for _, a := range assistantCatalog {
			assistants = append(assistants, map[string]any{"id": a.ID, "name": a.Name, "category": a.Category})
		}
		writeJSON(w, map[string]any{
			"ok": true, "configs": st.Configs, "runs": st.Runs,
			"models": p2VisibleModels(s.cfg), "assistants": assistants,
			"efforts": Efforts, "mainDir": s.cfg.projectDir(), "maxFolders": p2MaxFoldersHard,
			"backgroundEnabled": s.cfg.BackgroundEnabled,
		})
	})

	mux.HandleFunc("/api/projeto2/config/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Config p2Config `json:"config"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		conf, err := p2ValidateConfig(s.cfg, in.Config)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		if conf.ID == "" {
			conf.ID = "p2cfg-" + randomHex(5)
		}
		conf.UpdatedAt = time.Now().Unix()
		p2Mu.Lock()
		st := p2Load(s.cfg)
		replaced := false
		for i := range st.Configs {
			if st.Configs[i].ID == conf.ID {
				st.Configs[i] = conf
				replaced = true
			}
		}
		if !replaced {
			st.Configs = append(st.Configs, conf)
		}
		err = p2Save(s.cfg, st)
		p2Mu.Unlock()
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "config": conf})
	})

	mux.HandleFunc("/api/projeto2/config/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		p2Mu.Lock()
		st := p2Load(s.cfg)
		var kept []p2Config
		for _, c := range st.Configs {
			if c.ID != in.ID {
				kept = append(kept, c)
			}
		}
		st.Configs = kept
		_ = p2Save(s.cfg, st)
		p2Mu.Unlock()
		writeJSON(w, map[string]any{"ok": true})
	})

	// Líder divide a tarefa; usuário ajusta antes de começar.
	mux.HandleFunc("/api/projeto2/plan", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Config p2Config `json:"config"`
			Task   string   `json:"task"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Task) == "" {
			studioWriteError(w, 400, "escreva a tarefa geral da equipe")
			return
		}
		conf, err := p2ValidateConfig(s.cfg, in.Config)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		run := p2NewRun(s.cfg, conf, in.Task)
		p2DivideTask(s.cfg, &run)
		p2Mu.Lock()
		st := p2Load(s.cfg)
		st.Runs = append(st.Runs, run)
		_ = p2Save(s.cfg, st)
		p2Mu.Unlock()
		writeJSON(w, map[string]any{"ok": true, "run": run})
	})

	mux.HandleFunc("/api/projeto2/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID       string            `json:"runId"`
			Config      *p2Config         `json:"config"`
			Task        string            `json:"task"`
			Assignments map[string]string `json:"assignments"`
			Background  bool              `json:"background"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		var run *p2Run
		if in.RunID != "" {
			existing, ok := p2GetRun(s.cfg, in.RunID)
			if !ok {
				studioWriteError(w, 404, "execução não encontrada")
				return
			}
			if existing.Status == "trabalhando" || existing.Status == "pausado" {
				studioWriteError(w, 409, "essa execução já está rodando")
				return
			}
			run = existing
			if len(in.Assignments) > 0 {
				p2UpdateRun(s.cfg, run.ID, func(rr *p2Run) {
					for i := range rr.Slots {
						if a := strings.TrimSpace(in.Assignments[rr.Slots[i].ID]); a != "" {
							rr.Slots[i].Assignment = a
						}
						rr.Slots[i].Status = "fila"
						rr.Slots[i].Result = ""
						rr.Slots[i].Error = ""
					}
					rr.Baseline = map[string]map[string]string{}
					for _, sl := range rr.Slots {
						rr.Baseline[sl.ID] = p2Snapshot(sl.Dir)
					}
				})
				run, _ = p2GetRun(s.cfg, run.ID)
			}
		} else {
			if in.Config == nil || strings.TrimSpace(in.Task) == "" {
				studioWriteError(w, 400, "monte os modelos/pastas e escreva a tarefa geral")
				return
			}
			conf, err := p2ValidateConfig(s.cfg, *in.Config)
			if err != nil {
				studioWriteError(w, 400, err.Error())
				return
			}
			nr := p2NewRun(s.cfg, conf, in.Task)
			p2DivideTask(s.cfg, &nr)
			for i := range nr.Slots {
				if a := strings.TrimSpace(in.Assignments[nr.Slots[i].ID]); a != "" {
					nr.Slots[i].Assignment = a
				}
			}
			p2Mu.Lock()
			st := p2Load(s.cfg)
			st.Runs = append(st.Runs, nr)
			_ = p2Save(s.cfg, st)
			p2Mu.Unlock()
			run = &nr
		}
		background := in.Background && s.cfg.BackgroundEnabled
		p2UpdateRun(s.cfg, run.ID, func(rr *p2Run) { rr.Background = background })
		if background {
			if _, err := daemonEnqueueProjeto2(run.ID, run.Name); err == nil {
				updated, _ := p2GetRun(s.cfg, run.ID)
				writeJSON(w, map[string]any{"ok": true, "run": updated, "background": true})
				return
			}
			// Daemon indisponível: roda aqui mesmo, sem fingir segundo plano.
			p2UpdateRun(s.cfg, run.ID, func(rr *p2Run) { rr.Background = false })
		}
		go func(runID string) {
			approve := s.approver(func(ev AgentEvent) { s.broadcast(ev) })
			_, _ = p2Execute(s.cfg, runID, approve, func(ev AgentEvent) { s.broadcast(ev) })
		}(run.ID)
		updated, _ := p2GetRun(s.cfg, run.ID)
		writeJSON(w, map[string]any{"ok": true, "run": updated, "background": background})
	})

	mux.HandleFunc("/api/projeto2/message", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID string `json:"runId"`
			ToID  string `json:"toId"`
			Text  string `json:"text"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Text) == "" {
			studioWriteError(w, 400, "mensagem vazia")
			return
		}
		run, ok := p2GetRun(s.cfg, in.RunID)
		if !ok {
			studioWriteError(w, 404, "execução não encontrada")
			return
		}
		msg, _ := p2AppendMessage(s.cfg, in.RunID, p2Message{FromID: "usuario", FromName: "Você", ToID: in.ToID, Kind: "usuario", Text: in.Text})
		// Entra na fila de quem deve responder; se a execução já terminou,
		// dispara rodada extra pro modelo alvo (ou todos).
		p2Mu.Lock()
		rt := p2Runtimes[in.RunID]
		p2Mu.Unlock()
		targets := []string{}
		if in.ToID != "" {
			targets = append(targets, in.ToID)
		} else {
			for _, sl := range run.Slots {
				targets = append(targets, sl.ID)
			}
		}
		if rt != nil && !rt.done {
			rt.mu.Lock()
			for _, t := range targets {
				rt.pending[t] = append(rt.pending[t], "[mensagem do usuário] "+in.Text)
			}
			rt.mu.Unlock()
		} else if run.Status == "pronto" || run.Status == "erro" || run.Status == "integrado" {
			go func() {
				nrt := newP2Runtime(s.cfg, in.RunID)
				for _, t := range targets {
					nrt.pending[t] = []string{"[mensagem do usuário] " + in.Text}
				}
				p2Mu.Lock()
				p2Runtimes[in.RunID] = nrt
				p2Mu.Unlock()
				p2UpdateRun(s.cfg, in.RunID, func(rr *p2Run) { rr.Status = "trabalhando" })
				approve := s.approver(func(ev AgentEvent) { s.broadcast(ev) })
				sem := make(chan struct{}, s.cfg.agentParallel())
				var wg sync.WaitGroup
				for _, t := range targets {
					t := t
					wg.Add(1)
					go func() {
						defer wg.Done()
						sem <- struct{}{}
						defer func() { <-sem }()
						p2RunSlot(s.cfg, in.RunID, t, nrt, approve, func(ev AgentEvent) { s.broadcast(ev) }, "extra")
					}()
				}
				wg.Wait()
				nrt.mu.Lock()
				nrt.done = true
				nrt.mu.Unlock()
				p2UpdateRun(s.cfg, in.RunID, func(rr *p2Run) {
					rr.Status = "pronto"
					rr.Synthesis = p2Synthesize(s.cfg, rr)
				})
			}()
		}
		writeJSON(w, map[string]any{"ok": true, "message": msg})
	})

	mux.HandleFunc("/api/projeto2/pause", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID  string `json:"runId"`
			Paused bool   `json:"paused"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		p2Mu.Lock()
		rt := p2Runtimes[in.RunID]
		p2Mu.Unlock()
		if rt != nil {
			rt.setPaused(in.Paused)
		}
		p2UpdateRun(s.cfg, in.RunID, func(rr *p2Run) {
			if in.Paused && rr.Status == "trabalhando" {
				rr.Status = "pausado"
			} else if !in.Paused && rr.Status == "pausado" {
				rr.Status = "trabalhando"
			}
		})
		run, _ := p2GetRun(s.cfg, in.RunID)
		writeJSON(w, map[string]any{"ok": true, "run": run})
	})

	mux.HandleFunc("/api/projeto2/cancel", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID string `json:"runId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		p2Mu.Lock()
		rt := p2Runtimes[in.RunID]
		p2Mu.Unlock()
		if rt != nil {
			rt.cancel()
		}
		p2AppendMessage(s.cfg, in.RunID, p2Message{FromID: "usuario", FromName: "Você", Kind: "usuario", Text: "Cancelei a execução."})
		run, _ := p2GetRun(s.cfg, in.RunID)
		writeJSON(w, map[string]any{"ok": true, "run": run})
	})

	// Trocar o modelo de um slot no meio: o novo assume lendo o chat e
	// o estado da pasta (rodada extra imediata se estava parado).
	mux.HandleFunc("/api/projeto2/swap", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID    string `json:"runId"`
			SlotID   string `json:"slotId"`
			Provider string `json:"provider"`
			Model    string `json:"model"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if !p2ModelAllowed(s.cfg, in.Provider, in.Model) {
			studioWriteError(w, 400, "modelo não disponível: sem chave só Free-Models; conecte o provedor em Configurações → API Keys")
			return
		}
		run, ok := p2GetRun(s.cfg, in.RunID)
		if !ok || p2SlotByID(run, in.SlotID) == nil {
			studioWriteError(w, 404, "execução/modelo não encontrada")
			return
		}
		old := p2SlotByID(run, in.SlotID).ModelName
		p2UpdateRun(s.cfg, in.RunID, func(rr *p2Run) {
			if sl := p2SlotByID(rr, in.SlotID); sl != nil {
				sl.Provider, sl.Model = in.Provider, in.Model
				sl.ModelName = p2ModelName(in.Provider, in.Model)
				sl.Error = ""
			}
		})
		p2AppendMessage(s.cfg, in.RunID, p2Message{FromID: "sistema", FromName: "Projeto v2", Kind: "sistema",
			Text: fmt.Sprintf("Troca de modelo em %s: %s saiu, %s assumiu lendo o chat da equipe e o estado da pasta.", p2SlotByID(run, in.SlotID).Name, old, p2ModelName(in.Provider, in.Model))})
		updated, _ := p2GetRun(s.cfg, in.RunID)
		writeJSON(w, map[string]any{"ok": true, "run": updated,
			"note": "Se o modelo estava trabalhando, o novo assume na próxima rodada; se estava parado/com erro, mande uma mensagem pra ele ou rode de novo."})
	})

	mux.HandleFunc("/api/projeto2/integration/preview", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID string `json:"runId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		run, ok := p2GetRun(s.cfg, in.RunID)
		if !ok {
			studioWriteError(w, 404, "execução não encontrada")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "files": p2IntegrationPreview(run), "mainDir": run.MainDir})
	})

	mux.HandleFunc("/api/projeto2/integration/apply", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID   string `json:"runId"`
			Confirm bool   `json:"confirm"`
			Files   []struct {
				SlotID string `json:"slotId"`
				Path   string `json:"path"`
			} `json:"files"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		run, ok := p2GetRun(s.cfg, in.RunID)
		if !ok {
			studioWriteError(w, 404, "execução não encontrada")
			return
		}
		out, err := p2IntegrationApply(s.cfg, run, in.Files, in.Confirm)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, out)
	})

	mux.HandleFunc("/api/projeto2/integration/undo", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			RunID string `json:"runId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		run, ok := p2GetRun(s.cfg, in.RunID)
		if !ok {
			studioWriteError(w, 404, "execução não encontrada")
			return
		}
		out, err := p2IntegrationUndo(s.cfg, run)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, out)
	})
}
