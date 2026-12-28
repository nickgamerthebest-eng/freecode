package main

/* v1.5.0-beta "Fábrica de Shorts" dentro do FreeCode (pedido do Nick:
   "queria a fabrica de shorts no freecode e preto e branco").
   Portado de ~/workspace/fabrica-shorts (main.go/modos.go/render.go/
   skills.go/youtube.go/painel.go/ia.go) com símbolos prefixados fab.
   Interface toda preto/branco/cinza (web/v15.css); o vídeo gerado pode
   ter cor. Dados em ~/.freecode/fabrica-shorts/ (shorts-prontos,
   skills-importadas, youtube/, conexoes.json) — nunca na raiz do
   projeto. Roteiro usa a IA Infinity/free do FreeCode primeiro
   (v15fabricaia.go), fonte sempre declarada.
   O Modo Vídeo antigo (v13, /video, editar existente) continua igual. */

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type fabJob struct {
	ID          string         `json:"id"`
	Modo        string         `json:"modo"`
	Tema        string         `json:"tema"`
	Status      string         `json:"status"` // na fila | fazendo | pronto | erro
	Progresso   int            `json:"progresso"`
	Etapa       string         `json:"etapa"`
	Erro        string         `json:"erro,omitempty"`
	ErroDetalhe string         `json:"erroDetalhe,omitempty"` // v1.7.2: atrás do "ver detalhe"
	Pacote      fabPacote      `json:"pacote"`
	Resultado   map[string]any `json:"resultado,omitempty"`
	Pasta       string         `json:"pasta"`
	CriadoEm    string         `json:"criadoEm"`
	YouTube     string         `json:"youtube,omitempty"`
}

type fabServidor struct {
	baseDir         string
	cfg             *Config
	mu              sync.Mutex
	jobs            map[string]*fabJob
	ordem           []string
	fila            chan string
	estadoOAuth     string
	agentesMu       sync.Mutex
	agenteRuns      map[string]*fabAgenteRun
	agenteRunsOrdem []string
}

// fabBaseDir: pasta de dados própria dentro do diretório do FreeCode.
func fabBaseDir() string {
	if dir := os.Getenv("FREECODE_FABRICA_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(homeDir(), "fabrica-shorts")
}

func newFabServidor(cfg *Config) *fabServidor {
	s := &fabServidor{baseDir: fabBaseDir(), cfg: cfg,
		jobs: map[string]*fabJob{}, fila: make(chan string, 64)}
	go s.fabTrabalhador()
	return s
}

func (s *fabServidor) fabSaidaDir() string {
	return filepath.Join(s.baseDir, "shorts-prontos")
}

func fabEscreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func fabErroJSON(w http.ResponseWriter, status int, msg string) {
	fabEscreverJSON(w, status, map[string]any{"ok": false, "erro": msg, "error": msg})
}

// registerV15Routes registra a Fábrica sob /api/fabrica/* (padrão
// registerV13/V14Routes) + status somente-leitura pro celular pareado.
func registerV15Routes(mux *http.ServeMux, s *server) {
	fab := newFabServidor(s.cfg)
	mux.HandleFunc("GET /api/fabrica/saude", func(w http.ResponseWriter, r *http.Request) {
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "versao": Version,
			"ffmpeg": fabFFmpegPath() != "", "ffmpegPath": fabFFmpegPath(), "saida": fab.fabSaidaDir()})
	})
	mux.HandleFunc("GET /api/fabrica/modos", fab.fabHandleModos)
	mux.HandleFunc("POST /api/fabrica/roteiro", fab.fabHandleRoteiro)
	mux.HandleFunc("POST /api/fabrica/fila", fab.fabHandleEnfileirar)
	mux.HandleFunc("GET /api/fabrica/jobs", fab.fabHandleJobs)
	mux.HandleFunc("POST /api/fabrica/compilar", fab.fabHandleCompilar)
	mux.HandleFunc("GET /api/fabrica/skills", fab.fabHandleSkills)
	mux.HandleFunc("POST /api/fabrica/skills/importar", fab.fabHandleImportarSkill)
	mux.HandleFunc("POST /api/fabrica/skills/alternar", fab.fabHandleAlternarSkill)
	mux.HandleFunc("POST /api/fabrica/skills/testar", fab.fabHandleTestarSkill)
	mux.HandleFunc("GET /api/fabrica/painel", fab.fabHandlePainel)
	mux.HandleFunc("GET /api/fabrica/conexoes", func(w http.ResponseWriter, r *http.Request) {
		fabEscreverJSON(w, 200, fab.fabCarregarConexao())
	})
	mux.HandleFunc("POST /api/fabrica/conexoes", fab.fabHandleSalvarConexao)
	mux.HandleFunc("GET /api/fabrica/youtube/status", fab.fabHandleYTStatus)
	mux.HandleFunc("POST /api/fabrica/youtube/credenciais", fab.fabHandleYTCredenciais)
	mux.HandleFunc("GET /api/fabrica/youtube/conectar", fab.fabHandleYTConectar)
	mux.HandleFunc("GET /api/fabrica/youtube/callback", fab.fabHandleYTCallback)
	mux.HandleFunc("POST /api/fabrica/youtube/publicar", fab.fabHandleYTPublicar)
	registerFabAgentesRoutes(mux, s, fab) // v1.6.1: agentes externos
	mux.HandleFunc("GET /api/fabrica/arquivo/{job}/{nome}", fab.fabHandleArquivo)
	mux.HandleFunc("GET /api/fabrica/pacote/{job}", fab.fabHandlePacoteManual)

	// Celular pareado: acompanhar a fila da Fábrica do PC (só leitura).
	mux.HandleFunc("/api/remote/fabrica/status", func(w http.ResponseWriter, r *http.Request) {
		if s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		jobs := fab.fabListarJobs()
		if len(jobs) > 10 {
			jobs = jobs[:10]
		}
		// sem caminho de pasta do PC pro celular
		for i := range jobs {
			jobs[i].Pasta = ""
		}
		writeJSON(w, map[string]any{"ok": true, "jobs": jobs,
			"modos": fab.fabTodosModos(), "ffmpeg": fabFFmpegPath() != "",
			"agentes": fab.fabAgentesResumoRemoto()})
	})
}

func (s *fabServidor) fabTodosModos() []fabModo {
	out := append([]fabModo{}, fabModos...)
	for _, sk := range s.fabListarSkills() {
		if sk.Ativa {
			out = append(out, fabModoDaSkill(sk))
		}
	}
	return out
}

func (s *fabServidor) fabHandleModos(w http.ResponseWriter, r *http.Request) {
	fabEscreverJSON(w, 200, s.fabTodosModos())
}

type fabPedidoShort struct {
	Modo    string `json:"modo"`
	Tema    string `json:"tema"`
	Roteiro string `json:"roteiro"`
	UsarIA  bool   `json:"usarIA"`
	// v1.6.1: aprovação explícita pra rodar agente externo neste pedido
	AprovadoAgentes bool `json:"aprovadoAgentes"`
}

func (s *fabServidor) fabMontarPacote(ctx context.Context, p fabPedidoShort) (fabPacote, error) {
	var modo fabModo
	var skill *fabSkillImportada
	if sk, ok := s.fabSkillPorID(p.Modo); ok {
		skill = &sk
		modo = fabModoDaSkill(sk)
	} else {
		m, ok := fabModoPorID(p.Modo)
		if !ok {
			return fabPacote{}, fmt.Errorf("modo desconhecido: %s", p.Modo)
		}
		modo = m
	}
	tema := p.Tema
	fonteEtapas := map[string]string{}
	var logAgentes []string
	cfgAgentes := s.fabCarregarAgentesConfig()

	// aprovação antes de rodar qualquer comando de agente
	if comandos := s.fabComandosPlanejados(cfgAgentes, p); len(comandos) > 0 && !p.AprovadoAgentes {
		return fabPacote{}, fmt.Errorf("%w: %s", errFabAgenteAprovacao, strings.Join(comandos, " | "))
	}

	// rodarEtapa tenta o agente da etapa; sem agente utilizável ou com
	// falha, registra a troca e devolve "" pro caminho Infinity/free.
	rodarEtapa := func(etapa string, pac fabPacote) string {
		st, usar, motivo := s.fabResolverEtapa(cfgAgentes, etapa)
		if !usar {
			fonteEtapas[etapa] = motivo
			return ""
		}
		prompt := fabPromptAgente(etapa, modo, tema, pac)
		saida, log, err := s.fabExecutarAgente(ctx, st, prompt, cfgAgentes.TimeoutSeg)
		for _, linha := range log {
			logAgentes = append(logAgentes, etapa+": "+linha)
		}
		if err != nil {
			fonteEtapas[etapa] = st.Nome + " falhou (" + err.Error() + ") — usando a IA do FreeCode (Infinity/free) ou o template"
			logAgentes = append(logAgentes, etapa+": troca declarada — "+fonteEtapas[etapa])
			return ""
		}
		fonteEtapas[etapa] = "agente externo: " + st.Nome
		return saida
	}

	if p.UsarIA && strings.TrimSpace(tema) != "" {
		if saida := rodarEtapa("ideia", fabPacote{}); saida != "" {
			nova := strings.TrimSpace(strings.Split(saida, "\n")[0])
			nova = strings.Trim(nova, " \"'.")
			if nova != "" && len([]rune(nova)) <= 140 {
				tema = nova
			}
		}
	}

	var pac fabPacote
	if skill != nil {
		pac = fabRoteiroDaSkill(*skill, tema, p.Roteiro)
	} else {
		pac = fabRoteiroTemplate(p.Modo, tema, p.Roteiro)
	}

	if p.UsarIA {
		if strings.TrimSpace(p.Roteiro) == "" {
			if saida := rodarEtapa("roteiro", pac); saida != "" && len(strings.Fields(saida)) >= 20 {
				pac.Roteiro = fabLimparRoteiro(saida)
				pac.Fonte = fonteEtapas["roteiro"]
			} else {
				if fonteEtapas["roteiro"] == "" {
					fonteEtapas["roteiro"] = "agente respondeu curto demais — usando a IA do FreeCode (Infinity/free) ou o template"
				}
				if txt, fonte := s.fabMelhorarRoteiro(ctx, modo, tema); txt != "" {
					pac.Roteiro, pac.Fonte = txt, fonte
					fonteEtapas["roteiro"] += " → " + fonte
				}
			}
		}
		if saida := rodarEtapa("cenas", pac); saida != "" {
			if cenas := fabParseCenasAgente(saida); cenas != nil {
				pac.Cenas = cenas
			} else {
				fonteEtapas["cenas"] += " (resposta sem lista de cenas utilizável — mantidas as cenas do modo)"
			}
		}
		if saida := rodarEtapa("revisao", pac); saida != "" && len(strings.Fields(saida)) >= 20 {
			pac.Roteiro = fabLimparRoteiro(saida)
		} else if saida != "" {
			fonteEtapas["revisao"] += " (revisão curta demais — roteiro mantido)"
		}
		if saida := rodarEtapa("titulo", pac); saida != "" {
			if !fabParseTituloAgente(saida, &pac) {
				fonteEtapas["titulo"] += " (resposta fora do formato — título do modo mantido)"
			}
		}
	}
	pac.FonteEtapas = fonteEtapas
	pac.LogAgentes = logAgentes
	return pac, nil
}

func (s *fabServidor) fabHandleRoteiro(w http.ResponseWriter, r *http.Request) {
	var p fabPedidoShort
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&p) != nil {
		fabErroJSON(w, 400, "JSON inválido")
		return
	}
	pac, err := s.fabMontarPacote(r.Context(), p)
	if err != nil {
		if errors.Is(err, errFabAgenteAprovacao) {
			fabEscreverJSON(w, 428, map[string]any{"ok": false, "precisaAprovacao": true, "erro": err.Error()})
			return
		}
		fabErroJSON(w, 400, err.Error())
		return
	}
	fabEscreverJSON(w, 200, pac)
}

func (s *fabServidor) fabHandleEnfileirar(w http.ResponseWriter, r *http.Request) {
	var pedidos []fabPedidoShort
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&pedidos) != nil || len(pedidos) == 0 {
		fabErroJSON(w, 400, "mande pelo menos 1 Short pra fila")
		return
	}
	if len(pedidos) > 20 {
		fabErroJSON(w, 400, "máximo 20 Shorts por vez na fila")
		return
	}
	var ids []string
	for i, p := range pedidos {
		pac, err := s.fabMontarPacote(r.Context(), p)
		if err != nil {
			if errors.Is(err, errFabAgenteAprovacao) {
				fabEscreverJSON(w, 428, map[string]any{"ok": false, "precisaAprovacao": true, "erro": err.Error()})
				return
			}
			fabErroJSON(w, 400, err.Error())
			return
		}
		id := fmt.Sprintf("%d", time.Now().UnixNano()+int64(i))
		pasta := filepath.Join(s.fabSaidaDir(), fabSlugify(pac.Tema)+"-"+id[len(id)-6:])
		job := &fabJob{ID: id, Modo: p.Modo, Tema: p.Tema, Status: "na fila",
			Etapa: "Esperando na fila", Pacote: pac, Pasta: pasta,
			CriadoEm: time.Now().Format("02/01 15:04")}
		s.mu.Lock()
		s.jobs[id] = job
		s.ordem = append(s.ordem, id)
		s.mu.Unlock()
		ids = append(ids, id)
		go func(id string) { s.fila <- id }(id)
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "ids": ids})
}

func (s *fabServidor) fabTrabalhador() {
	for id := range s.fila {
		s.mu.Lock()
		job := s.jobs[id]
		if job != nil {
			job.Status = "fazendo"
		}
		s.mu.Unlock()
		if job == nil {
			continue
		}
		_ = os.MkdirAll(job.Pasta, 0o755)
		progresso := func(pct int, etapa string) {
			s.mu.Lock()
			job.Progresso, job.Etapa = pct, etapa
			s.mu.Unlock()
		}
		res, err := fabRenderizarShort(context.Background(), job.Pacote, job.Pasta, fabOpcoesRender{}, progresso)
		s.mu.Lock()
		if err != nil {
			job.Status = "erro"
			job.Erro, job.ErroDetalhe = erroSimplesEDetalhe(err)
		} else {
			job.Status, job.Resultado, job.Progresso = "pronto", res, 100
		}
		s.mu.Unlock()
	}
}

func (s *fabServidor) fabListarJobs() []fabJob {
	s.mu.Lock()
	var out []fabJob
	for i := len(s.ordem) - 1; i >= 0; i-- {
		if j := s.jobs[s.ordem[i]]; j != nil {
			out = append(out, *j)
		}
	}
	s.mu.Unlock()
	// também lista pastas antigas de execuções anteriores
	entradas, _ := os.ReadDir(s.fabSaidaDir())
	conhecidas := map[string]bool{}
	for _, j := range out {
		conhecidas[j.Pasta] = true
	}
	for _, e := range entradas {
		if !e.IsDir() || conhecidas[filepath.Join(s.fabSaidaDir(), e.Name())] {
			continue
		}
		if _, err := os.Stat(filepath.Join(s.fabSaidaDir(), e.Name(), "short.mp4")); err == nil {
			titulo, _ := os.ReadFile(filepath.Join(s.fabSaidaDir(), e.Name(), "titulo.txt"))
			out = append(out, fabJob{ID: "pasta-" + e.Name(), Tema: strings.TrimSpace(string(titulo)),
				Status: "pronto", Progresso: 100, Pasta: filepath.Join(s.fabSaidaDir(), e.Name())})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if out == nil {
		out = []fabJob{}
	}
	return out
}

func (s *fabServidor) fabHandleJobs(w http.ResponseWriter, r *http.Request) {
	fabEscreverJSON(w, 200, s.fabListarJobs())
}

func (s *fabServidor) fabJobPorID(id string) (*fabJob, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[id]
	return j, ok
}

func (s *fabServidor) fabHandleCompilar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []string `json:"ids"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil || len(in.IDs) < 2 {
		fabErroJSON(w, 400, "escolha pelo menos 2 Shorts prontos pra compilar")
		return
	}
	var videos []string
	for _, id := range in.IDs {
		if j, ok := s.fabJobPorID(id); ok && j.Status == "pronto" {
			videos = append(videos, filepath.Join(j.Pasta, "short.mp4"))
		} else if strings.HasPrefix(id, "pasta-") {
			nome := filepath.Base(strings.TrimPrefix(id, "pasta-"))
			videos = append(videos, filepath.Join(s.fabSaidaDir(), nome, "short.mp4"))
		}
	}
	if len(videos) < 2 {
		fabErroJSON(w, 400, "os Shorts escolhidos ainda não estão prontos")
		return
	}
	nome := "compilado-" + time.Now().Format("20060102-150405") + ".mp4"
	saida := filepath.Join(s.fabSaidaDir(), nome)
	_ = os.MkdirAll(s.fabSaidaDir(), 0o755)
	progresso := func(int, string) {}
	if err := fabCompilar(r.Context(), videos, saida, progresso); err != nil {
		fabErroJSON(w, 500, err.Error())
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "arquivo": nome,
		"duracao": fabDuracaoAudio(saida), "pasta": s.fabSaidaDir()})
}

func (s *fabServidor) fabHandleSkills(w http.ResponseWriter, r *http.Request) {
	skills := s.fabListarSkills()
	if skills == nil {
		skills = []fabSkillImportada{}
	}
	fabEscreverJSON(w, 200, skills)
}

func (s *fabServidor) fabHandleImportarSkill(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		fabErroJSON(w, 400, "envio inválido: mande um zip ou a pasta da skill")
		return
	}
	// pasta (webkitdirectory): vários arquivos, procura SKILL.md
	for _, arquivos := range r.MultipartForm.File {
		for _, fh := range arquivos {
			if fh.Size > 16<<20 {
				continue
			}
			f, err := fh.Open()
			if err != nil {
				continue
			}
			dados, _ := io.ReadAll(io.LimitReader(f, 16<<20))
			f.Close()
			base := filepath.Base(fh.Filename)
			if strings.EqualFold(base, "SKILL.md") || strings.HasSuffix(strings.ToLower(base), ".zip") {
				sk, err := s.fabImportarSkillBytes(base, dados)
				if err != nil {
					fabErroJSON(w, 400, err.Error())
					return
				}
				fabEscreverJSON(w, 200, map[string]any{"ok": true, "skill": sk})
				return
			}
		}
	}
	fabErroJSON(w, 400, "não achei SKILL.md no que você mandou — a skill precisa ter esse arquivo (pasta ou zip)")
}

func (s *fabServidor) fabHandleAlternarSkill(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Ativa bool   `json:"ativa"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fabErroJSON(w, 400, "JSON inválido")
		return
	}
	sk, ok := s.fabSkillPorID(in.ID)
	if !ok {
		fabErroJSON(w, 404, "skill não encontrada")
		return
	}
	sk.Ativa = in.Ativa
	conteudo, _ := os.ReadFile(filepath.Join(s.fabSkillsDir(), sk.ID, "SKILL.md"))
	if err := s.fabSalvarSkill(sk, string(conteudo)); err != nil {
		fabErroJSON(w, 500, err.Error())
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "skill": sk})
}

func (s *fabServidor) fabHandleTestarSkill(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID   string `json:"id"`
		Tema string `json:"tema"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fabErroJSON(w, 400, "JSON inválido")
		return
	}
	sk, ok := s.fabSkillPorID(in.ID)
	if !ok {
		fabErroJSON(w, 404, "skill não encontrada")
		return
	}
	if in.Tema == "" {
		in.Tema = "teste da skill " + sk.Nome
	}
	pac := fabRoteiroDaSkill(sk, in.Tema, "")
	// prévia: enfileira Short de verdade com a skill
	pedido := []fabPedidoShort{{Modo: sk.ID, Tema: in.Tema}}
	dados, _ := json.Marshal(pedido)
	req := r.Clone(r.Context())
	req.Body = io.NopCloser(strings.NewReader(string(dados)))
	rec := &fabGravador{header: http.Header{}}
	s.fabHandleEnfileirar(rec, req)
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "pacote": pac,
		"aviso": "Prévia entrou na fila — acompanhe em Meus Shorts."})
}

type fabGravador struct {
	header http.Header
	corpo  strings.Builder
	status int
}

func (g *fabGravador) Header() http.Header         { return g.header }
func (g *fabGravador) Write(b []byte) (int, error) { return g.corpo.Write(b) }
func (g *fabGravador) WriteHeader(s int)           { g.status = s }

func (s *fabServidor) fabHandlePainel(w http.ResponseWriter, r *http.Request) {
	fabEscreverJSON(w, 200, s.fabMontarPainel(r.Context()))
}

func (s *fabServidor) fabHandleSalvarConexao(w http.ResponseWriter, r *http.Request) {
	var c fabConexao
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&c) != nil {
		fabErroJSON(w, 400, "JSON inválido")
		return
	}
	if err := s.fabSalvarConexao(c); err != nil {
		fabErroJSON(w, 500, err.Error())
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true})
}

// fabRedirectOAuth usa o Host da requisição: a porta do FreeCode é
// automática, então o redirect cadastrado no Google é o endereço que
// a tela mostra (status devolve o mesmo valor).
func (s *fabServidor) fabRedirectOAuth(r *http.Request) string {
	host := r.Host
	if host == "" {
		host = "127.0.0.1"
	}
	return "http://" + host + "/api/fabrica/youtube/callback"
}

func (s *fabServidor) fabHandleYTStatus(w http.ResponseWriter, r *http.Request) {
	c := s.fabCarregarYTConfig()
	t, conectado := s.fabCarregarYTToken()
	fabEscreverJSON(w, 200, map[string]any{
		"credenciais": c.ClientID != "", "conectado": conectado,
		"canal": t.Canal, "redirect": s.fabRedirectOAuth(r),
	})
}

func (s *fabServidor) fabHandleYTCredenciais(w http.ResponseWriter, r *http.Request) {
	var c fabYTConfig
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&c) != nil ||
		strings.TrimSpace(c.ClientID) == "" || strings.TrimSpace(c.ClientSecret) == "" {
		fabErroJSON(w, 400, "cole Client ID e Client Secret do seu projeto no Google Cloud")
		return
	}
	if err := s.fabSalvarYTConfig(c); err != nil {
		fabErroJSON(w, 500, err.Error())
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true,
		"aviso": "Guardado só neste PC. Agora clique em Conectar com Google."})
}

func (s *fabServidor) fabHandleYTConectar(w http.ResponseWriter, r *http.Request) {
	url, _, err := s.fabURLAutorizacao(s.fabRedirectOAuth(r))
	if err != nil {
		fabErroJSON(w, 400, err.Error())
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "url": url})
}

func (s *fabServidor) fabHandleYTCallback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.URL.Query().Get("state") != s.estadoOAuth || s.estadoOAuth == "" {
		fmt.Fprint(w, "<h1>Link inválido ou expirado</h1><p>Volte pra Fábrica de Shorts no FreeCode e clique em Conectar de novo.</p>")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		fmt.Fprint(w, "<h1>Conexão cancelada</h1><p>Sem problema: dá pra exportar o pacote manual.</p>")
		return
	}
	if err := s.fabTrocarCodigo(r.Context(), code, s.fabRedirectOAuth(r)); err != nil {
		fmt.Fprintf(w, "<h1>Não consegui conectar</h1><p>%s</p>", err.Error())
		return
	}
	fmt.Fprint(w, "<h1>YouTube conectado!</h1><p>Pode fechar esta aba e voltar pra Fábrica de Shorts no FreeCode.</p>")
}

func (s *fabServidor) fabHandleYTPublicar(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID          string `json:"id"`
		AgendarPara string `json:"agendarPara"`
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		fabErroJSON(w, 400, "JSON inválido")
		return
	}
	job, ok := s.fabJobPorID(in.ID)
	if !ok || job.Status != "pronto" {
		// Short de execução anterior (pasta-): monta pacote dos txts
		if strings.HasPrefix(in.ID, "pasta-") {
			nome := filepath.Base(strings.TrimPrefix(in.ID, "pasta-"))
			pasta := filepath.Join(s.fabSaidaDir(), nome)
			titulo, _ := os.ReadFile(filepath.Join(pasta, "titulo.txt"))
			descricao, _ := os.ReadFile(filepath.Join(pasta, "descricao.txt"))
			pac := fabPacote{Titulo: strings.TrimSpace(string(titulo)),
				Descricao: strings.TrimSpace(string(descricao))}
			link, err := s.fabPublicarYouTube(r.Context(), filepath.Join(pasta, "short.mp4"), pac, in.AgendarPara)
			if err != nil {
				fabErroJSON(w, 500, err.Error())
				return
			}
			fabEscreverJSON(w, 200, map[string]any{"ok": true, "link": link})
			return
		}
		fabErroJSON(w, 400, "Short ainda não está pronto")
		return
	}
	link, err := s.fabPublicarYouTube(r.Context(), filepath.Join(job.Pasta, "short.mp4"), job.Pacote, in.AgendarPara)
	if err != nil {
		fabErroJSON(w, 500, err.Error())
		return
	}
	s.mu.Lock()
	job.YouTube = link
	s.mu.Unlock()
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "link": link})
}

func (s *fabServidor) fabPastaDoJob(id string) (string, bool) {
	if j, ok := s.fabJobPorID(id); ok {
		return j.Pasta, true
	}
	if strings.HasPrefix(id, "pasta-") {
		nome := filepath.Base(strings.TrimPrefix(id, "pasta-"))
		return filepath.Join(s.fabSaidaDir(), nome), true
	}
	return "", false
}

func (s *fabServidor) fabHandleArquivo(w http.ResponseWriter, r *http.Request) {
	pasta, ok := s.fabPastaDoJob(r.PathValue("job"))
	nome := filepath.Base(r.PathValue("nome"))
	if !ok || nome == "." {
		http.NotFound(w, r)
		return
	}
	caminho := filepath.Join(pasta, nome)
	if filepath.Dir(caminho) != filepath.Clean(pasta) {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, caminho)
}

func (s *fabServidor) fabHandlePacoteManual(w http.ResponseWriter, r *http.Request) {
	pasta, ok := s.fabPastaDoJob(r.PathValue("job"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", "attachment; filename=\"pacote-short.zip\"")
	zw := zip.NewWriter(w)
	defer zw.Close()
	for _, nome := range []string{"short.mp4", "short-preview.mp4", "thumbnail.jpg", "titulo.txt", "descricao.txt", "tags.txt", "roteiro.txt"} {
		dados, err := os.ReadFile(filepath.Join(pasta, nome))
		if err != nil {
			continue
		}
		f, _ := zw.Create(nome)
		_, _ = f.Write(dados)
	}
}
