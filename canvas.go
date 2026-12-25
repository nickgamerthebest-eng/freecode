package main

/* Agent Canvas (v0.6): fluxo visual de agentes.

   Fluxo = nós + ligações, salvo em ~/.freecode/flows.json (mais
   exemplos embutidos). Execução em ordem topológica: nó só roda
   quando as ligações de entrada resolvem; nós independentes rodam
   em paralelo até cfg.agentParallel(). Tipos de nó:
   - agent/task: runAgent com papel + prompt do nó e os resultados
     dos nós anteriores ligados;
   - review: agente revisor; se responder começando com "REVISAR",
     o nó anterior ligado refaz a parte com o feedback (até 2 voltas);
   - condition: verifica se o resultado anterior contém o texto do
     prompt do nó (comparação sem caixa/acento). Ligação de saída com
     rótulo "sim" segue se verdadeiro, "não" se falso; sem rótulo
     segue o ramo verdadeiro. Ramo que não bate é pulado ("skipped");
   - approval: pede aprovação humana (cartão igual ao do chat) antes
     de seguir; negado pula o restante do ramo.
   Modo Plan recusa executar. Aprovações de escrita/comando dos nós
   continuam valendo ação por ação. */

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

type canvasNode struct {
	ID     string  `json:"id"`
	Type   string  `json:"type"` // agent|task|review|condition|approval
	Label  string  `json:"label"`
	Role   string  `json:"role"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Prompt string  `json:"prompt"`
}

type canvasEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
}

type canvasFlow struct {
	ID      string       `json:"id"`
	Name    string       `json:"name"`
	Nodes   []canvasNode `json:"nodes"`
	Edges   []canvasEdge `json:"edges"`
	Builtin bool         `json:"builtin,omitempty"`
}

var canvasNodeTypes = map[string]bool{
	"agent": true, "task": true, "review": true, "condition": true, "approval": true,
}

func canvasDefaultRole(nodeType string) string {
	switch nodeType {
	case "review":
		return "testador"
	case "condition", "approval":
		return "lider"
	default:
		return "programador"
	}
}

func canvasDefaultLabel(n canvasNode) string {
	switch n.Type {
	case "review":
		return "Revisão"
	case "condition":
		return "Condição"
	case "approval":
		return "Aprovação"
	case "task":
		return "Tarefa"
	default:
		if rd := roleByID(n.Role); rd != nil {
			return rd.Name
		}
		return "Agente"
	}
}

var builtinFlows = []canvasFlow{
	{
		ID: "exemplo-criar-site", Name: "Exemplo: criar um site", Builtin: true,
		Nodes: []canvasNode{
			{ID: "planejar", Type: "agent", Label: "Planejar", Role: "lider", X: 60, Y: 180, Prompt: "Leia o projeto e planeje o site: páginas, arquivos e cuidados. Só plano, sem executar."},
			{ID: "visual", Type: "agent", Label: "Visual", Role: "designer", X: 330, Y: 60, Prompt: "Defina layout, cores e tipografia do site e aplique nos trechos de estilo."},
			{ID: "construir", Type: "agent", Label: "Construir", Role: "programador", X: 330, Y: 300, Prompt: "Construa o site completo e funcional a partir do plano."},
			{ID: "revisar", Type: "review", Label: "Revisão", Role: "testador", X: 600, Y: 180, Prompt: "Confira se o site está completo, sem link quebrado nem placeholder. Responda APROVADO ou REVISAR com os problemas."},
			{ID: "testar", Type: "agent", Label: "Testar", Role: "testador", X: 870, Y: 180, Prompt: "Teste o que foi criado e aponte problema com evidência, sem editar arquivo."},
		},
		Edges: []canvasEdge{
			{From: "planejar", To: "visual"}, {From: "planejar", To: "construir"},
			{From: "visual", To: "revisar"}, {From: "construir", To: "revisar"},
			{From: "revisar", To: "testar"},
		},
	},
	{
		ID: "exemplo-corrigir-bug", Name: "Exemplo: corrigir um bug com revisão", Builtin: true,
		Nodes: []canvasNode{
			{ID: "investigar", Type: "agent", Label: "Investigar", Role: "pesquisador", X: 60, Y: 180, Prompt: "Investigue a causa do problema lendo o projeto. Traga evidência: arquivo, trecho e hipótese."},
			{ID: "corrigir", Type: "agent", Label: "Corrigir", Role: "programador", X: 330, Y: 180, Prompt: "Corrija a causa raiz com a menor mudança possível."},
			{ID: "revisar", Type: "review", Label: "Revisão", Role: "testador", X: 600, Y: 180, Prompt: "A correção resolve a causa sem quebrar outra coisa? Responda APROVADO ou REVISAR com o que falta."},
			{ID: "aprovar", Type: "approval", Label: "Você aprova?", Role: "lider", X: 870, Y: 180, Prompt: "Confira o resumo da correção e aprove pra encerrar o fluxo."},
		},
		Edges: []canvasEdge{
			{From: "investigar", To: "corrigir"}, {From: "corrigir", To: "revisar"},
			{From: "revisar", To: "aprovar"},
		},
	},
	{
		ID: "exemplo-pesquisar-documentar", Name: "Exemplo: pesquisar e documentar", Builtin: true,
		Nodes: []canvasNode{
			{ID: "pesquisar", Type: "agent", Label: "Pesquisar", Role: "pesquisador", X: 60, Y: 180, Prompt: "Pesquise no projeto e na web, com fontes, o que importa pra tarefa."},
			{ID: "tem-fonte", Type: "condition", Label: "Achou fonte?", Role: "lider", X: 330, Y: 180, Prompt: "http"},
			{ID: "documentar", Type: "agent", Label: "Documentar", Role: "programador", X: 600, Y: 60, Prompt: "Escreva a documentação usando a pesquisa e citando as fontes."},
			{ID: "sem-fonte", Type: "agent", Label: "Documentar sem web", Role: "programador", X: 600, Y: 300, Prompt: "A pesquisa não trouxe fonte web. Documente só com o que o projeto mostra e declare o limite."},
		},
		Edges: []canvasEdge{
			{From: "pesquisar", To: "tem-fonte"},
			{From: "tem-fonte", To: "documentar", Label: "sim"},
			{From: "tem-fonte", To: "sem-fonte", Label: "não"},
		},
	},
}

type flowsStore struct {
	Flows []canvasFlow `json:"flows,omitempty"`
}

var flowsMu sync.Mutex

func loadFlowsStore() flowsStore {
	var st flowsStore
	studioReadJSON(studioStorePath("flows.json"), &st)
	return st
}

func builtinFlowByID(id string) *canvasFlow {
	for i := range builtinFlows {
		if builtinFlows[i].ID == id {
			return &builtinFlows[i]
		}
	}
	return nil
}

func listCanvasFlows() []canvasFlow {
	flowsMu.Lock()
	defer flowsMu.Unlock()
	st := loadFlowsStore()
	out := append([]canvasFlow{}, builtinFlows...)
	for _, f := range st.Flows {
		f.Builtin = false
		out = append(out, f)
	}
	for i := range out {
		if out[i].Nodes == nil {
			out[i].Nodes = []canvasNode{}
		}
		if out[i].Edges == nil {
			out[i].Edges = []canvasEdge{}
		}
	}
	return out
}

/* Normalização e validação */

// normalizeCanvasFlow conserta o que dá (id, tipo, papel, rótulo,
// ligação inválida, posição) sem inventar nó. Devolve erro só no
// que impede executar: sem nó, nó demais ou ciclo.
func normalizeCanvasFlow(f canvasFlow, nameHint string) (canvasFlow, error) {
	if len(f.Nodes) == 0 {
		return f, fmt.Errorf("o fluxo precisa de pelo menos um nó")
	}
	if len(f.Nodes) > 30 {
		return f, fmt.Errorf("fluxo com no máximo 30 nós")
	}
	if strings.TrimSpace(f.Name) == "" {
		f.Name = studioTruncate(strings.TrimSpace(nameHint), 80)
	}
	if f.Name == "" {
		f.Name = "Fluxo sem nome"
	}
	seen := map[string]bool{}
	for i := range f.Nodes {
		n := &f.Nodes[i]
		n.ID = strings.TrimSpace(n.ID)
		if n.ID == "" || seen[n.ID] {
			n.ID = fmt.Sprintf("no-%d", i+1)
			for seen[n.ID] {
				n.ID += "-x"
			}
		}
		seen[n.ID] = true
		if !canvasNodeTypes[n.Type] {
			n.Type = "agent"
		}
		if rd := roleByID(n.Role); rd != nil {
			n.Role = rd.Role
		} else {
			n.Role = canvasDefaultRole(n.Type)
		}
		if strings.TrimSpace(n.Label) == "" {
			n.Label = canvasDefaultLabel(*n)
		}
		n.Label = studioTruncate(strings.TrimSpace(n.Label), 80)
		n.Prompt = studioTruncate(strings.TrimSpace(n.Prompt), 4000)
	}
	edges := []canvasEdge{}
	edgeSeen := map[string]bool{}
	for _, e := range f.Edges {
		if !seen[e.From] || !seen[e.To] || e.From == e.To {
			continue
		}
		key := e.From + ">" + e.To + ">" + e.Label
		if edgeSeen[key] {
			continue
		}
		edgeSeen[key] = true
		e.Label = studioTruncate(strings.TrimSpace(e.Label), 40)
		edges = append(edges, e)
	}
	f.Edges = edges
	if canvasHasCycle(f) {
		return f, fmt.Errorf("o fluxo tem um ciclo (ligação voltando pra trás); remova a ligação que fecha o laço")
	}
	// Sem posição nenhuma (fluxo gerado): arruma em colunas por nível.
	allZero := true
	for _, n := range f.Nodes {
		if n.X != 0 || n.Y != 0 {
			allZero = false
		}
	}
	if allZero {
		layoutCanvasFlow(&f)
	}
	return f, nil
}

func canvasHasCycle(f canvasFlow) bool {
	indeg := map[string]int{}
	succ := map[string][]string{}
	for _, n := range f.Nodes {
		indeg[n.ID] = 0
	}
	for _, e := range f.Edges {
		indeg[e.To]++
		succ[e.From] = append(succ[e.From], e.To)
	}
	queue := []string{}
	for id, d := range indeg {
		if d == 0 {
			queue = append(queue, id)
		}
	}
	done := 0
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		done++
		for _, next := range succ[id] {
			indeg[next]--
			if indeg[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	return done < len(f.Nodes)
}

func layoutCanvasFlow(f *canvasFlow) {
	level := map[string]int{}
	preds := map[string][]string{}
	for _, e := range f.Edges {
		preds[e.To] = append(preds[e.To], e.From)
	}
	var levelOf func(id string, visiting map[string]bool) int
	levelOf = func(id string, visiting map[string]bool) int {
		if l, ok := level[id]; ok {
			return l
		}
		if visiting[id] {
			return 0
		}
		visiting[id] = true
		max := -1
		for _, p := range preds[id] {
			if l := levelOf(p, visiting); l > max {
				max = l
			}
		}
		level[id] = max + 1
		return level[id]
	}
	perLevel := map[int]int{}
	for i := range f.Nodes {
		l := levelOf(f.Nodes[i].ID, map[string]bool{})
		f.Nodes[i].X = float64(60 + l*270)
		f.Nodes[i].Y = float64(60 + perLevel[l]*160)
		perLevel[l]++
	}
}

/* Geração de fluxo por IA (com reserva determinística) */

// parseGeneratedFlow aceita JSON puro, cercado em ``` ou com texto em
// volta; aceita o fluxo direto ou dentro de {"flow": {...}}.
func parseGeneratedFlow(text, prompt string) (canvasFlow, error) {
	raw := extractJSONObject(text)
	if raw == "" {
		return canvasFlow{}, fmt.Errorf("a IA não devolveu JSON")
	}
	var direct canvasFlow
	if json.Unmarshal([]byte(raw), &direct) == nil && len(direct.Nodes) > 0 {
		return normalizeCanvasFlow(direct, prompt)
	}
	var wrapped struct {
		Flow canvasFlow `json:"flow"`
	}
	if json.Unmarshal([]byte(raw), &wrapped) == nil && len(wrapped.Flow.Nodes) > 0 {
		return normalizeCanvasFlow(wrapped.Flow, prompt)
	}
	return canvasFlow{}, fmt.Errorf("JSON da IA sem nós de fluxo")
}

// extractJSONObject acha o primeiro objeto {...} balanceado.
func extractJSONObject(text string) string {
	start := strings.Index(text, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	inString := false
	escaped := false
	for i := start; i < len(text); i++ {
		c := text[i]
		if inString {
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inString = false
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return text[start : i+1]
			}
		}
	}
	return ""
}

// canvasFallbackFlow: fluxo sensato montado sem IA (provedor fora do
// ar, limite, JSON inválido). Nunca deixa o usuário sem fluxo.
func canvasFallbackFlow(prompt string) canvasFlow {
	lower := studioNormalize(prompt)
	nodes := []canvasNode{
		{ID: "planejar", Type: "agent", Label: "Planejar", Role: "lider", Prompt: "Leia o projeto e planeje como fazer: " + prompt},
	}
	edges := []canvasEdge{}
	last := "planejar"
	if strings.Contains(lower, "pesquis") || strings.Contains(lower, "compar") || strings.Contains(lower, "referencia") {
		nodes = append(nodes, canvasNode{ID: "pesquisar", Type: "agent", Label: "Pesquisar", Role: "pesquisador", Prompt: "Pesquise no projeto e na web, com fontes, o que ajuda em: " + prompt})
		edges = append(edges, canvasEdge{From: last, To: "pesquisar"})
		last = "pesquisar"
	}
	nodes = append(nodes, canvasNode{ID: "executar", Type: "agent", Label: "Executar", Role: "programador", Prompt: "Execute a parte principal de: " + prompt})
	edges = append(edges, canvasEdge{From: last, To: "executar"})
	if strings.Contains(lower, "site") || strings.Contains(lower, "design") || strings.Contains(lower, "visual") || strings.Contains(lower, "tela") {
		nodes = append(nodes, canvasNode{ID: "visual", Type: "agent", Label: "Visual", Role: "designer", Prompt: "Cuide do visual (layout, cores, estilo) de: " + prompt})
		edges = append(edges, canvasEdge{From: "planejar", To: "visual"}, canvasEdge{From: "visual", To: "revisar"})
	}
	nodes = append(nodes,
		canvasNode{ID: "revisar", Type: "review", Label: "Revisão", Role: "testador", Prompt: "Confira o resultado contra o pedido. Responda APROVADO ou REVISAR com os problemas encontrados."},
		canvasNode{ID: "testar", Type: "agent", Label: "Testar", Role: "testador", Prompt: "Teste o que foi feito e aponte problema com evidência, sem editar arquivo."},
	)
	edges = append(edges, canvasEdge{From: "executar", To: "revisar"}, canvasEdge{From: "revisar", To: "testar"})
	flow, _ := normalizeCanvasFlow(canvasFlow{Name: studioTruncate(prompt, 80), Nodes: nodes, Edges: edges}, prompt)
	return flow
}

func generateCanvasFlow(cfg *Config, prompt string) (canvasFlow, bool) {
	system := "Você monta fluxos visuais de agentes de IA. Responda SOMENTE com JSON válido, sem texto em volta, neste formato: " +
		`{"name":"nome curto","nodes":[{"id":"n1","type":"agent","label":"Planejar","role":"lider","prompt":"o que este nó faz"}],` +
		`"edges":[{"from":"n1","to":"n2"}]}. ` +
		"Tipos de nó: agent, task, review (revisor que responde APROVADO ou REVISAR), condition (prompt = texto que o resultado anterior precisa conter; ligação de saída com label sim ou não), approval (aprovação humana). " +
		"Papéis: lider (planeja, só leitura), programador (constrói), designer (visual), pesquisador (leitura e web), testador (testa, não edita). " +
		"Monte de 3 a 8 nós, sem ciclo, com prompt específico de cada nó em português. Nós independentes podem sair do mesmo nó anterior pra rodar em paralelo."
	msgs := []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: "Monte o fluxo pra esta tarefa: " + prompt},
	}
	for _, cand := range providerCandidates(cfg) {
		reply, _, err := callProvider(cand.PC, msgs, nil, effortByID("medium"), func(string) {})
		if err != nil {
			if isFallbackWorthy(err) {
				continue
			}
			break
		}
		if flow, perr := parseGeneratedFlow(reply.Content, prompt); perr == nil && len(flow.Nodes) >= 2 {
			return flow, true
		}
		break // respondeu mas não deu pra aproveitar: reserva determinística
	}
	return canvasFallbackFlow(prompt), false
}

/* Motor de execução */

type canvasEvent struct {
	Type   string `json:"type"`
	NodeID string `json:"nodeId,omitempty"`
	Status string `json:"status,omitempty"`
	Text   string `json:"text,omitempty"`
}

// canvasNodeRunner executa um nó agent/task/review. feedback só vem
// no laço de revisão (o revisor pediu ajuste).
type canvasNodeRunner func(node canvasNode, prevResults map[string]string, feedback string) (string, error)

type canvasEngine struct {
	flow     canvasFlow
	task     string
	parallel int
	emit     func(canvasEvent)
	approve  func(node canvasNode, prevResults map[string]string) bool
	runNode  canvasNodeRunner
	// cancelled: cliente desconectou; para de lançar nó novo.
	cancelled func() bool

	mu       sync.Mutex
	status   map[string]string // pending|running|done|error|skipped
	results  map[string]string
	edgeDone map[int]bool // ligação resolvida
	edgeTake map[int]bool // ligação seguida (false = ramo pulado)
}

func newCanvasEngine(flow canvasFlow, task string, parallel int, emit func(canvasEvent), approve func(canvasNode, map[string]string) bool, runNode canvasNodeRunner) *canvasEngine {
	if parallel < 1 {
		parallel = 1
	}
	e := &canvasEngine{
		flow: flow, task: task, parallel: parallel, emit: emit,
		approve: approve, runNode: runNode,
		status: map[string]string{}, results: map[string]string{},
		edgeDone: map[int]bool{}, edgeTake: map[int]bool{},
	}
	for _, n := range flow.Nodes {
		e.status[n.ID] = "pending"
	}
	return e
}

func (e *canvasEngine) nodeByID(id string) canvasNode {
	for _, n := range e.flow.Nodes {
		if n.ID == id {
			return n
		}
	}
	return canvasNode{ID: id}
}

func (e *canvasEngine) predsOf(id string) []string {
	var out []string
	for _, edge := range e.flow.Edges {
		if edge.To == id {
			out = append(out, edge.From)
		}
	}
	return out
}

func (e *canvasEngine) prevResults(id string) map[string]string {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := map[string]string{}
	for _, p := range e.predsOf(id) {
		if r, ok := e.results[p]; ok {
			out[p] = r
		}
	}
	return out
}

func (e *canvasEngine) setResult(id, result string) {
	e.mu.Lock()
	e.results[id] = result
	e.mu.Unlock()
}

// resolveOutgoing marca as ligações de saída conforme o desfecho.
func (e *canvasEngine) resolveOutgoing(node canvasNode, ok bool, condValue bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i, edge := range e.flow.Edges {
		if edge.From != node.ID || e.edgeDone[i] {
			continue
		}
		e.edgeDone[i] = true
		if !ok {
			e.edgeTake[i] = false
			continue
		}
		if node.Type == "condition" {
			switch studioNormalize(strings.TrimSpace(edge.Label)) {
			case "sim", "verdadeiro", "true", "yes", "ok":
				e.edgeTake[i] = condValue
			case "nao", "falso", "false", "no":
				e.edgeTake[i] = !condValue
			default: // sem rótulo segue o ramo verdadeiro
				e.edgeTake[i] = condValue
			}
		} else {
			e.edgeTake[i] = true
		}
	}
}

// readyNodes devolve nós pendentes cujas entradas resolveram com pelo
// menos uma ligação seguida (ou sem entrada). Também pula, em cascata,
// nó cujas entradas resolveram todas puladas.
func (e *canvasEngine) readyNodes() []canvasNode {
	for {
		var newlySkipped []canvasNode
		e.mu.Lock()
		for _, n := range e.flow.Nodes {
			if e.status[n.ID] != "pending" {
				continue
			}
			incoming, resolved, taken := 0, 0, 0
			for i, edge := range e.flow.Edges {
				if edge.To != n.ID {
					continue
				}
				incoming++
				if e.edgeDone[i] {
					resolved++
					if e.edgeTake[i] {
						taken++
					}
				}
			}
			if incoming > 0 && resolved == incoming && taken == 0 {
				e.status[n.ID] = "skipped"
				e.results[n.ID] = "Pulado: o ramo anterior não seguiu pra cá."
				newlySkipped = append(newlySkipped, n)
			}
		}
		e.mu.Unlock()
		if len(newlySkipped) == 0 {
			break
		}
		for _, n := range newlySkipped {
			e.resolveOutgoing(n, false, false)
			e.emit(canvasEvent{Type: "canvas-node", NodeID: n.ID, Status: "skipped", Text: "Pulado: o ramo anterior não seguiu pra cá."})
		}
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	var ready []canvasNode
	for _, n := range e.flow.Nodes {
		if e.status[n.ID] != "pending" {
			continue
		}
		allResolved := true
		for i, edge := range e.flow.Edges {
			if edge.To == n.ID && !e.edgeDone[i] {
				allResolved = false
			}
		}
		if allResolved {
			ready = append(ready, n)
		}
	}
	return ready
}

func (e *canvasEngine) executeNode(node canvasNode) {
	prev := e.prevResults(node.ID)
	switch node.Type {
	case "condition":
		e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: "running", Text: "Conferindo a condição…"})
		needle := strings.TrimSpace(node.Prompt)
		for _, prefix := range []string{"contém:", "contem:", "contains:"} {
			if strings.HasPrefix(studioNormalize(needle), prefix) {
				needle = strings.TrimSpace(needle[len(prefix):])
			}
		}
		hay := e.task
		if len(prev) > 0 {
			var parts []string
			for _, p := range e.predsOf(node.ID) {
				parts = append(parts, prev[p])
			}
			hay = strings.Join(parts, "\n")
		}
		value := needle == "" || strings.Contains(studioNormalize(hay), studioNormalize(needle))
		text := fmt.Sprintf("Condição falsa: o resultado anterior não contém \"%s\".", needle)
		if value {
			text = fmt.Sprintf("Condição verdadeira: o resultado anterior contém \"%s\".", needle)
		}
		e.setResult(node.ID, text)
		e.finishNode(node, true, value, text)
	case "approval":
		e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: "waiting", Text: "Esperando sua aprovação…"})
		if e.approve != nil && e.approve(node, prev) {
			text := "Aprovado por você."
			e.setResult(node.ID, text)
			e.finishNode(node, true, false, text)
		} else {
			text := "Aprovação negada: o restante deste ramo foi pulado."
			e.setResult(node.ID, text)
			e.finishNode(node, false, false, text)
		}
	case "review":
		e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: "running", Text: "Revisando o resultado anterior…"})
		result, err := e.runNode(node, prev, "")
		if err != nil {
			e.setResult(node.ID, "Erro na revisão: "+err.Error())
			e.finishNode(node, false, false, "Erro na revisão: "+err.Error())
			return
		}
		// Laço de revisão: REVISAR manda o nó anterior refazer (máx. 2).
		for volta := 0; volta < 2 && strings.HasPrefix(strings.ToUpper(strings.TrimSpace(result)), "REVISAR"); volta++ {
			redone := false
			for _, predID := range e.predsOf(node.ID) {
				pred := e.nodeByID(predID)
				if pred.Type != "agent" && pred.Type != "task" {
					continue
				}
				redone = true
				e.emit(canvasEvent{Type: "canvas-node", NodeID: pred.ID, Status: "running", Text: "Refazendo após a revisão (volta " + fmt.Sprint(volta+1) + ")…"})
				newResult, rerr := e.runNode(pred, e.prevResults(pred.ID), result)
				if rerr != nil {
					e.setResult(pred.ID, "Erro ao refazer: "+rerr.Error())
					e.emit(canvasEvent{Type: "canvas-node", NodeID: pred.ID, Status: "error", Text: "Erro ao refazer: " + rerr.Error()})
					continue
				}
				e.setResult(pred.ID, newResult)
				e.emit(canvasEvent{Type: "canvas-node", NodeID: pred.ID, Status: "done", Text: studioTruncate(newResult, 4000)})
			}
			if !redone {
				break
			}
			e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: "running", Text: "Revisando de novo…"})
			result, err = e.runNode(node, e.prevResults(node.ID), "")
			if err != nil {
				e.setResult(node.ID, "Erro na revisão: "+err.Error())
				e.finishNode(node, false, false, "Erro na revisão: "+err.Error())
				return
			}
		}
		e.setResult(node.ID, result)
		e.finishNode(node, true, false, studioTruncate(result, 4000))
	default: // agent | task
		e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: "running", Text: "Trabalhando…"})
		result, err := e.runNode(node, prev, "")
		if err != nil {
			e.setResult(node.ID, "Erro: "+err.Error())
			e.finishNode(node, false, false, "Erro: "+err.Error())
			return
		}
		e.setResult(node.ID, result)
		e.finishNode(node, true, false, studioTruncate(result, 4000))
	}
}

func (e *canvasEngine) finishNode(node canvasNode, ok bool, condValue bool, text string) {
	e.mu.Lock()
	if ok {
		e.status[node.ID] = "done"
	} else {
		e.status[node.ID] = "error"
	}
	e.mu.Unlock()
	e.resolveOutgoing(node, ok, condValue)
	status := "done"
	if !ok {
		status = "error"
	}
	e.emit(canvasEvent{Type: "canvas-node", NodeID: node.ID, Status: status, Text: text})
}

// run executa o fluxo inteiro e devolve a síntese.
func (e *canvasEngine) run() string {
	doneCh := make(chan string, len(e.flow.Nodes))
	running := 0
	for {
		if e.cancelled == nil || !e.cancelled() {
			for _, node := range e.readyNodes() {
				if running >= e.parallel {
					break
				}
				e.mu.Lock()
				if e.status[node.ID] != "pending" {
					e.mu.Unlock()
					continue
				}
				e.status[node.ID] = "running"
				e.mu.Unlock()
				running++
				go func(n canvasNode) {
					e.executeNode(n)
					doneCh <- n.ID
				}(node)
			}
		}
		e.mu.Lock()
		pending := 0
		for _, st := range e.status {
			if st == "pending" || st == "running" {
				pending++
			}
		}
		e.mu.Unlock()
		if pending == 0 {
			break
		}
		if running == 0 {
			// Nada rodando e nada pronto: ciclo (validação barra antes)
			// ou cliente desconectou. Marca o resto como pulado.
			for _, n := range e.flow.Nodes {
				e.mu.Lock()
				if e.status[n.ID] == "pending" {
					e.status[n.ID] = "skipped"
					e.results[n.ID] = "Pulado: fluxo interrompido."
					e.mu.Unlock()
					e.emit(canvasEvent{Type: "canvas-node", NodeID: n.ID, Status: "skipped", Text: "Pulado: fluxo interrompido."})
				} else {
					e.mu.Unlock()
				}
			}
			break
		}
		<-doneCh
		running--
	}
	return e.synthesis()
}

func (e *canvasEngine) synthesis() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	var b strings.Builder
	b.WriteString("Fluxo \"" + e.flow.Name + "\" terminou.\nTarefa: " + e.task + "\n")
	for _, n := range e.flow.Nodes {
		b.WriteString(fmt.Sprintf("\n## %s (%s) — %s\n", n.Label, n.Type, e.status[n.ID]))
		if r := e.results[n.ID]; r != "" {
			b.WriteString(studioTruncate(r, 2500) + "\n")
		}
	}
	return b.String()
}

/* Rotas */

func registerCanvasRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/canvas/flows", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"flows": listCanvasFlows()})
	})

	mux.HandleFunc("/api/canvas/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Flow canvasFlow `json:"flow"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		flow, err := normalizeCanvasFlow(in.Flow, "")
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		flowsMu.Lock()
		defer flowsMu.Unlock()
		st := loadFlowsStore()
		// Editar exemplo embutido salva uma cópia sua, sem tocar no exemplo.
		if flow.ID == "" || builtinFlowByID(flow.ID) != nil {
			flow.ID = studioNewID("flow")
		}
		flow.Builtin = false
		found := false
		for i := range st.Flows {
			if st.Flows[i].ID == flow.ID {
				st.Flows[i] = flow
				found = true
			}
		}
		if !found {
			st.Flows = append(st.Flows, flow)
		}
		if err := studioWriteJSON(studioStorePath("flows.json"), st); err != nil {
			studioWriteError(w, 500, "Não consegui salvar o fluxo: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "flow": flow})
	})

	mux.HandleFunc("/api/canvas/delete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if builtinFlowByID(in.ID) != nil {
			studioWriteError(w, 400, "Fluxo de exemplo não pode ser apagado.")
			return
		}
		flowsMu.Lock()
		defer flowsMu.Unlock()
		st := loadFlowsStore()
		kept := st.Flows[:0]
		removed := false
		for _, f := range st.Flows {
			if f.ID == in.ID {
				removed = true
				continue
			}
			kept = append(kept, f)
		}
		if !removed {
			studioWriteError(w, 404, "Fluxo não encontrado: "+in.ID)
			return
		}
		st.Flows = kept
		if err := studioWriteJSON(studioStorePath("flows.json"), st); err != nil {
			studioWriteError(w, 500, "Não consegui apagar o fluxo: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/canvas/generate", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Prompt string `json:"prompt"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		prompt := strings.TrimSpace(in.Prompt)
		if prompt == "" {
			studioWriteError(w, 400, "Descreva a tarefa pra IA montar o fluxo.")
			return
		}
		flow, byAI := generateCanvasFlow(s.cfg, studioTruncate(prompt, 2000))
		origem := "padrao"
		if byAI {
			origem = "ia"
		}
		// Não salva automaticamente: a pessoa revisa e salva se quiser.
		writeJSON(w, map[string]any{"ok": true, "flow": flow, "generated": origem})
	})

	mux.HandleFunc("/api/canvas/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Flow canvasFlow `json:"flow"`
			Task string     `json:"task"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		flow, err := normalizeCanvasFlow(in.Flow, "")
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		task := strings.TrimSpace(in.Task)
		if task == "" {
			task = flow.Name
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)
		var emitMu sync.Mutex
		emitRaw := func(v any) {
			emitMu.Lock()
			defer emitMu.Unlock()
			data, _ := json.Marshal(v)
			fmt.Fprintf(w, "data: %s\n\n", data)
			if flusher != nil {
				flusher.Flush()
			}
		}
		if s.cfg.Mode == "plan" {
			msg := "Modo Plan ativo: o fluxo não executa nada neste modo. Troque pra Build (ou digite /start no chat) e rode o fluxo de novo."
			emitRaw(canvasEvent{Type: "error", Text: msg})
			emitRaw(canvasEvent{Type: "done", Text: msg})
			return
		}
		labels := map[string]string{}
		for _, n := range flow.Nodes {
			labels[n.ID] = n.Label
		}
		pool := teamModelPool(s.cfg)
		nodeIndex := map[string]int{}
		for i, n := range flow.Nodes {
			nodeIndex[n.ID] = i
		}
		checkpoint := &checkpointSession{}
		var writeMu sync.Mutex
		emitAgent := func(node canvasNode) func(AgentEvent) {
			return func(ev AgentEvent) {
				switch ev.Type {
				case "token", "done", "plan":
					return // texto do nó vai no evento canvas-node
				}
				ev.AgentID = node.ID
				ev.AgentName = node.Label
				ev.Role = node.Role
				emitRaw(ev)
			}
		}
		runNode := func(node canvasNode, prevResults map[string]string, feedback string) (string, error) {
			rd := roleByID(node.Role)
			var toolAllow map[string]bool
			extra := ""
			if rd != nil {
				extra = rd.Prompt
				if rd.Tools != nil {
					toolAllow = map[string]bool{}
					for _, tn := range rd.Tools {
						toolAllow[tn] = true
					}
				}
			}
			extra += fmt.Sprintf("\nVocê é o nó \"%s\" de um fluxo visual de agentes. Faça só a sua parte, completa, e termine com um resumo curto do que fez (arquivos, evidências, pendências) — o próximo nó lê o seu resumo.", node.Label)
			if node.Type == "review" {
				extra += "\nVocê é o REVISOR deste fluxo: confira o resultado anterior contra a tarefa. Comece a resposta com APROVADO se estiver bom, ou REVISAR se precisar de ajuste, listando os problemas concretos. Não edite arquivos."
			}
			var b strings.Builder
			b.WriteString("Tarefa geral do fluxo: " + task + "\n")
			if node.Prompt != "" {
				b.WriteString("\nSua parte (" + node.Label + "): " + node.Prompt + "\n")
			}
			if len(prevResults) > 0 {
				b.WriteString("\nResultados dos nós anteriores:\n")
				for _, n := range flow.Nodes {
					if res, ok := prevResults[n.ID]; ok {
						b.WriteString(fmt.Sprintf("\n## %s\n%s\n", labels[n.ID], studioTruncate(res, 6000)))
					}
				}
			}
			if feedback != "" {
				b.WriteString("\nO revisor pediu ajustes na sua parte:\n" + studioTruncate(feedback, 4000) + "\nRefaça corrigindo esses pontos.\n")
			}
			opts := agentOptions{
				Skill: s.cfg.ActiveSkill, SystemExtra: extra, ToolAllow: toolAllow,
				IsSubagent: true, Checkpoint: checkpoint, WriteMu: &writeMu,
				AgentName: node.Label, Role: node.Role,
			}
			if len(pool) > 0 {
				pick := pool[nodeIndex[node.ID]%len(pool)]
				opts.ProviderID = pick.Provider
				opts.ModelID = pick.Model
			}
			result, _, err := runAgent(s.cfg, nil, b.String(), opts, s.approver(emitAgent(node)), emitAgent(node))
			return result, err
		}
		approveNode := func(node canvasNode, prevResults map[string]string) bool {
			detail := node.Prompt
			if len(prevResults) > 0 {
				var parts []string
				for _, n := range flow.Nodes {
					if res, ok := prevResults[n.ID]; ok {
						parts = append(parts, "## "+labels[n.ID]+"\n"+studioTruncate(res, 1500))
					}
				}
				detail += "\n\nResultado até aqui:\n" + strings.Join(parts, "\n")
			}
			if strings.TrimSpace(detail) == "" {
				detail = "O fluxo \"" + flow.Name + "\" chegou neste ponto e espera você aprovar pra seguir. Tarefa: " + task
			}
			// Gate explícito do fluxo: pede mesmo com Sempre permitir ligado.
			return s.approver(func(ev AgentEvent) {
				ev.AgentID = node.ID
				ev.AgentName = node.Label
				ev.Role = node.Role
				emitRaw(ev)
			})(ApprovalRequest{Kind: "canvas", Title: "Aprovação do fluxo: " + node.Label, Detail: detail, Inside: true, AgentName: node.Label, Role: node.Role})
		}
		engine := newCanvasEngine(flow, task, s.cfg.agentParallel(),
			func(ev canvasEvent) { emitRaw(ev) }, approveNode, runNode)
		engine.cancelled = func() bool { return r.Context().Err() != nil }
		synthesis := engine.run()
		emitRaw(canvasEvent{Type: "done", Text: synthesis})
	})
}
