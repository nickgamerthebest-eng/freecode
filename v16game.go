package main

/* v1.6.0-beta "/Game" — testador de jogos do Nick.
   O Nick manda o jogo (upload até 200MB ou caminho local) e o FreeCode
   testa de verdade onde dá e inspeciona honestamente onde não dá:

   - Roblox .rbxlx: parseia o XML, conta instâncias/classes, extrai os
     scripts e checa Luau (parênteses/end desbalanceados, require e
     WaitForChild/FindFirstChild apontando pra objeto que não existe).
     .rbxl binário: inspeção parcial das strings/scripts embutidos.
   - Web (pasta, .html ou zip): acha o index, confere referências
     locais, sintaxe JS com `node --check` (só parse), serve local e
     busca a página; se houver Chromium/Chrome, abre headless e lê o
     DOM + erros de console. Sem browser, declara que não jogou.
   - Godot: project.godot, cena principal, referências res://, GDScript
     básico; roda `godot --headless` numa CÓPIA temporária se existir.
   - Unity/GameMaker: estrutura, cenas, referências e sintaxe básica.
     Não roda o editor — declara.
   - .exe/.apk: só inspeção (magic, PE, manifest, dicas de engine).
     NUNCA executa binário enviado; declara que não testou jogando.
   - Zip genérico: descompacta isolado com anti zip-slip e limites,
     depois detecta a engine dentro.

   Segurança: upload em ~/.freecode/game-testes/<job>/ (env
   FREECODE_GAME_DIR sobrescreve), caminho local é só lido (nada é
   apagado nem alterado — Godot roda numa cópia), execução só em pasta
   temporária do job, timeout curto, ambiente mínimo e rede externa
   bloqueada no browser headless. Relatório salvo em JSON na pasta do
   job; jobs sobrevivem a reinício (recarregados do disco, fila retoma).
   Integração (pai): chamar registerV16GameRoutes(mux, s) nas rotas. */

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	v16gMaxUpload     = 200 << 20 // 200MB de upload
	v16gMaxLocalFile  = 1 << 30   // arquivo local (já está no PC do Nick)
	v16gMaxZipFiles   = 10000
	v16gMaxZipTotal   = 500 << 20 // descompactado
	v16gMaxZipArquivo = 200 << 20
	v16gMaxWalkFiles  = 20000
	v16gMaxErros      = 200
)

type v16gErro struct {
	Arquivo    string `json:"arquivo"`
	Linha      int    `json:"linha"`
	Severidade string `json:"severidade"` // erro | aviso
	Mensagem   string `json:"mensagem"`
	Sugestao   string `json:"sugestao"`
}

type v16gEstrutura struct {
	Arquivos     int            `json:"arquivos"`
	Pastas       int            `json:"pastas"`
	Scripts      int            `json:"scripts"`
	Cenas        int            `json:"cenas"`
	Imagens      int            `json:"imagens"`
	Sons         int            `json:"sons"`
	Modelos      int            `json:"modelos"`
	TamanhoBytes int64          `json:"tamanhoBytes"`
	Classes      map[string]int `json:"classes,omitempty"`
	Extensoes    map[string]int `json:"extensoes,omitempty"`
}

type v16gRelatorio struct {
	Veredito          string        `json:"veredito"` // funciona | funciona com avisos | não funciona | não deu pra testar jogando
	Resumo            string        `json:"resumo"`
	TestadoJogando    bool          `json:"testadoJogando"`
	OQueFoiTestado    []string      `json:"oQueFoiTestado"`
	OQueNaoFoiTestado []string      `json:"oQueNaoFoiTestado"`
	Erros             []v16gErro    `json:"erros"`
	Estrutura         v16gEstrutura `json:"estrutura"`
	EngineDetectada   string        `json:"engineDetectada"`
	ProximosPassos    []string      `json:"proximosPassos,omitempty"`
}

type v16gJob struct {
	ID            string         `json:"id"`
	Nome          string         `json:"nome"`
	Formato       string         `json:"formato"`
	Status        string         `json:"status"` // na fila | testando | pronto | erro
	Progresso     int            `json:"progresso"`
	Etapa         string         `json:"etapa"`
	CriadoEm      string         `json:"criadoEm"`
	Veredito      string         `json:"veredito,omitempty"`
	Resumo        string         `json:"resumo,omitempty"`
	Erro          string         `json:"erro,omitempty"`
	Pasta         string         `json:"pasta,omitempty"`
	Entrada       string         `json:"entrada,omitempty"`       // arquivo enviado (dentro da pasta do job)
	CaminhoOrigem string         `json:"caminhoOrigem,omitempty"` // caminho local informado
	Relatorio     *v16gRelatorio `json:"relatorio,omitempty"`
}

type v16gServidor struct {
	baseDir string
	cfg     *Config
	mu      sync.Mutex
	jobs    map[string]*v16gJob
	ordem   []string
	fila    chan string
}

// v16gBaseDir: pasta de dados própria (~/.freecode/game-testes).
func v16gBaseDir() string {
	if dir := os.Getenv("FREECODE_GAME_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(homeDir(), "game-testes")
}

func newV16GameServidor(cfg *Config) *v16gServidor {
	g := &v16gServidor{baseDir: v16gBaseDir(), cfg: cfg,
		jobs: map[string]*v16gJob{}, fila: make(chan string, 64)}
	g.v16gCarregar()
	go g.v16gTrabalhador()
	// retoma o que ficou na fila/testando antes do reinício
	g.mu.Lock()
	var retomar []string
	for _, id := range g.ordem {
		if j := g.jobs[id]; j != nil && (j.Status == "na fila" || j.Status == "testando") {
			j.Status, j.Etapa = "na fila", "Retomando depois do reinício"
			retomar = append(retomar, id)
		}
	}
	g.mu.Unlock()
	for _, id := range retomar {
		g.v16gEnfileirar(id)
	}
	return g
}

func (g *v16gServidor) v16gEnfileirar(id string) {
	go func() { g.fila <- id }()
}

// v16gCarregar relê os jobs salvos em disco (um job.json por pasta).
func (g *v16gServidor) v16gCarregar() {
	entradas, err := os.ReadDir(g.baseDir)
	if err != nil {
		return
	}
	var jobs []*v16gJob
	for _, e := range entradas {
		if !e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(g.baseDir, e.Name(), "job.json"))
		if err != nil {
			continue
		}
		var j v16gJob
		if json.Unmarshal(data, &j) != nil || j.ID == "" {
			continue
		}
		j.Pasta = filepath.Join(g.baseDir, e.Name())
		jobs = append(jobs, &j)
	}
	sort.Slice(jobs, func(i, k int) bool {
		if jobs[i].CriadoEm != jobs[k].CriadoEm {
			return jobs[i].CriadoEm < jobs[k].CriadoEm
		}
		return jobs[i].ID < jobs[k].ID
	})
	for _, j := range jobs {
		g.jobs[j.ID] = j
		g.ordem = append(g.ordem, j.ID)
	}
}

// v16gSalvar grava job.json (+ relatorio.json) na pasta do job.
func (g *v16gServidor) v16gSalvar(j *v16gJob) {
	if j.Pasta == "" {
		return
	}
	_ = os.MkdirAll(j.Pasta, 0o700)
	gravar := func(nome string, v any) {
		data, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			return
		}
		tmp := filepath.Join(j.Pasta, nome+".tmp")
		if os.WriteFile(tmp, data, 0o600) == nil {
			_ = os.Rename(tmp, filepath.Join(j.Pasta, nome))
		}
	}
	gravar("job.json", j)
	if j.Relatorio != nil {
		gravar("relatorio.json", j.Relatorio)
	}
}

func (g *v16gServidor) v16gAtualizar(id string, fn func(*v16gJob)) {
	g.mu.Lock()
	j := g.jobs[id]
	if j != nil {
		fn(j)
		copia := *j
		g.mu.Unlock()
		g.v16gSalvar(&copia)
		return
	}
	g.mu.Unlock()
}

func (g *v16gServidor) v16gObter(id string) (v16gJob, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	j := g.jobs[id]
	if j == nil {
		return v16gJob{}, false
	}
	return *j, true
}

// v16gListar devolve os jobs, mais recentes primeiro. Com resumido=true
// o relatório completo sai (fica veredito/resumo no próprio job).
func (g *v16gServidor) v16gListar(resumido bool) []v16gJob {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := []v16gJob{}
	for i := len(g.ordem) - 1; i >= 0; i-- {
		if j := g.jobs[g.ordem[i]]; j != nil {
			copia := *j
			if resumido {
				copia.Relatorio = nil
			}
			out = append(out, copia)
		}
	}
	return out
}

func (g *v16gServidor) v16gTrabalhador() {
	for id := range g.fila {
		g.v16gExecutar(id)
	}
}

func (g *v16gServidor) v16gExecutar(id string) {
	job, ok := g.v16gObter(id)
	if !ok {
		return
	}
	defer func() {
		if r := recover(); r != nil {
			g.v16gAtualizar(id, func(j *v16gJob) {
				j.Status, j.Etapa = "erro", "O testador tropeçou"
				j.Erro = fmt.Sprintf("erro interno do testador: %v", r)
			})
		}
	}()
	g.v16gAtualizar(id, func(j *v16gJob) {
		j.Status, j.Progresso, j.Etapa = "testando", 5, "Olhando o que você mandou"
	})
	progresso := func(pct int, etapa string) {
		g.v16gAtualizar(id, func(j *v16gJob) { j.Progresso, j.Etapa = pct, etapa })
	}
	rel, formato := g.v16gAnalisar(&job, progresso)
	g.v16gAtualizar(id, func(j *v16gJob) {
		j.Status, j.Progresso, j.Etapa = "pronto", 100, "Teste terminado"
		j.Formato = formato
		j.Relatorio = rel
		j.Veredito, j.Resumo = rel.Veredito, rel.Resumo
	})
}

/* ---------------- rotas ---------------- */

// registerV16GameRoutes registra o testador /Game sob /api/v16/game/*
// + status somente-leitura pro celular pareado.
func registerV16GameRoutes(mux *http.ServeMux, s *server) {
	g := newV16GameServidor(s.cfg)
	mux.HandleFunc("POST /api/v16/game/testar", g.v16gHandleTestar)
	mux.HandleFunc("GET /api/v16/game/jobs", func(w http.ResponseWriter, r *http.Request) {
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "jobs": g.v16gListar(true)})
	})
	mux.HandleFunc("GET /api/v16/game/job", func(w http.ResponseWriter, r *http.Request) {
		job, ok := g.v16gObter(r.URL.Query().Get("id"))
		if !ok {
			fabErroJSON(w, 404, "não achei esse teste")
			return
		}
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "job": job, "relatorio": job.Relatorio})
	})
	mux.HandleFunc("POST /api/v16/game/corrigir", g.v16gHandleCorrigir)

	// Celular pareado: acompanhar os testes do PC (só leitura, sem caminho).
	mux.HandleFunc("GET /api/remote/v16/game/status", func(w http.ResponseWriter, r *http.Request) {
		if s == nil || s.remote == nil || s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		jobs := g.v16gListar(true)
		if len(jobs) > 10 {
			jobs = jobs[:10]
		}
		resumo := make([]map[string]any, 0, len(jobs))
		for _, j := range jobs {
			erros := 0
			if completo, ok := g.v16gObter(j.ID); ok && completo.Relatorio != nil {
				for _, e := range completo.Relatorio.Erros {
					if e.Severidade == "erro" {
						erros++
					}
				}
			}
			resumo = append(resumo, map[string]any{
				"id": j.ID, "nome": j.Nome, "formato": j.Formato, "status": j.Status,
				"progresso": j.Progresso, "etapa": j.Etapa, "criadoEm": j.CriadoEm,
				"veredito": j.Veredito, "resumo": j.Resumo, "erros": erros,
			})
		}
		writeJSON(w, map[string]any{"ok": true, "jobs": resumo})
	})
}

func (g *v16gServidor) v16gNovoJob(nome, formato string) *v16gJob {
	id := studioNewID("game") + "-" + randomHex(3)
	j := &v16gJob{
		ID: id, Nome: nome, Formato: formato, Status: "na fila",
		Etapa: "Esperando na fila", CriadoEm: time.Now().Format(time.RFC3339),
		Pasta: filepath.Join(g.baseDir, id),
	}
	return j
}

func (g *v16gServidor) v16gRegistrar(j *v16gJob) {
	g.mu.Lock()
	g.jobs[j.ID] = j
	g.ordem = append(g.ordem, j.ID)
	copia := *j
	g.mu.Unlock()
	g.v16gSalvar(&copia)
	g.v16gEnfileirar(j.ID)
}

func v16gNomeSeguro(nome string) string {
	nome = filepath.Base(strings.ReplaceAll(nome, "\\", "/"))
	nome = strings.TrimSpace(nome)
	if nome == "" || nome == "." || nome == "/" {
		return "jogo"
	}
	return nome
}

func (g *v16gServidor) v16gHandleTestar(w http.ResponseWriter, r *http.Request) {
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, v16gMaxUpload+(8<<20))
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			fabErroJSON(w, 400, "não consegui ler o upload (limite de 200MB): "+err.Error())
			return
		}
		defer r.MultipartForm.RemoveAll()
		arquivo, cabecalho, err := r.FormFile("arquivo")
		if err != nil {
			fabErroJSON(w, 400, "mande o jogo no campo \"arquivo\"")
			return
		}
		defer arquivo.Close()
		nome := v16gNomeSeguro(cabecalho.Filename)
		job := g.v16gNovoJob(nome, v16gFormatoInicial(nome))
		entradaDir := filepath.Join(job.Pasta, "entrada")
		if err := os.MkdirAll(entradaDir, 0o700); err != nil {
			fabErroJSON(w, 500, "não consegui criar a pasta do teste")
			return
		}
		destino := filepath.Join(entradaDir, nome)
		saida, err := os.OpenFile(destino, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			fabErroJSON(w, 500, "não consegui guardar o upload")
			return
		}
		copiados, err := io.Copy(saida, io.LimitReader(arquivo, v16gMaxUpload+1))
		_ = saida.Close()
		if err != nil || copiados > v16gMaxUpload {
			_ = os.Remove(destino)
			fabErroJSON(w, 413, "arquivo maior que 200MB — manda um zip mais leve ou o caminho local")
			return
		}
		job.Entrada = destino
		id, status, nomeJob := job.ID, job.Status, job.Nome
		g.v16gRegistrar(job)
		fabEscreverJSON(w, 200, map[string]any{"ok": true, "id": id, "status": status, "nome": nomeJob})
		return
	}

	var in struct {
		Caminho string `json:"caminho"`
		Nome    string `json:"nome"`
	}
	if !studioDecode(w, r, &in) {
		return
	}
	caminho := strings.TrimSpace(in.Caminho)
	if caminho == "" {
		fabErroJSON(w, 400, "mande {\"caminho\": \"/pasta/ou/arquivo\"} ou upload no campo \"arquivo\"")
		return
	}
	if !filepath.IsAbs(caminho) && g.cfg != nil {
		caminho = filepath.Join(g.cfg.projectDir(), caminho)
	}
	caminho = filepath.Clean(caminho)
	info, err := os.Stat(caminho)
	if err != nil {
		fabErroJSON(w, 404, "não achei esse caminho no PC: "+caminho)
		return
	}
	if !info.IsDir() && info.Size() > v16gMaxLocalFile {
		fabErroJSON(w, 413, "arquivo local maior que 1GB — grande demais pra testar aqui")
		return
	}
	nome := strings.TrimSpace(in.Nome)
	if nome == "" {
		nome = filepath.Base(caminho)
	}
	formato := v16gFormatoInicial(nome)
	if info.IsDir() {
		formato = "pasta"
	}
	job := g.v16gNovoJob(nome, formato)
	job.CaminhoOrigem = caminho
	_ = os.MkdirAll(job.Pasta, 0o700)
	id, status, nomeJob := job.ID, job.Status, job.Nome
	g.v16gRegistrar(job)
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "id": id, "status": status, "nome": nomeJob})
}

func (g *v16gServidor) v16gHandleCorrigir(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID string `json:"id"`
	}
	if !studioDecode(w, r, &in) {
		return
	}
	job, ok := g.v16gObter(in.ID)
	if !ok {
		fabErroJSON(w, 404, "não achei esse teste")
		return
	}
	if job.Relatorio == nil {
		fabErroJSON(w, 409, "esse teste ainda não terminou ("+job.Status+")")
		return
	}
	fabEscreverJSON(w, 200, map[string]any{"ok": true, "prompt": v16gPromptCorrecao(&job)})
}

// v16gPromptCorrecao monta o pedido pronto pra IA corrigir — só o
// prompt; nada é aplicado sozinho, a IA pede aprovação com diff.
func v16gPromptCorrecao(job *v16gJob) string {
	rel := job.Relatorio
	var b strings.Builder
	fmt.Fprintf(&b, "O testador /Game do FreeCode testou o jogo %q (engine: %s, formato: %s) e o veredito foi: %s.\n", job.Nome, rel.EngineDetectada, job.Formato, rel.Veredito)
	fmt.Fprintf(&b, "Resumo: %s\n\n", rel.Resumo)
	if len(rel.Erros) == 0 {
		b.WriteString("Não foram encontrados erros nem avisos nas checagens automáticas.\n")
		b.WriteString("Mesmo assim, revise o que NÃO foi testado automaticamente (abaixo) e monte um roteiro curto de teste manual pra eu jogar e conferir.\n")
	} else {
		b.WriteString("Problemas encontrados (arquivo e linha quando o testador conseguiu saber):\n")
		for i, e := range rel.Erros {
			onde := e.Arquivo
			if e.Linha > 0 {
				onde = fmt.Sprintf("%s:%d", e.Arquivo, e.Linha)
			}
			fmt.Fprintf(&b, "%d. [%s] %s — %s", i+1, e.Severidade, onde, e.Mensagem)
			if e.Sugestao != "" {
				fmt.Fprintf(&b, " (sugestão do testador: %s)", e.Sugestao)
			}
			b.WriteString("\n")
		}
	}
	if len(rel.OQueNaoFoiTestado) > 0 {
		b.WriteString("\nO que o teste automático NÃO cobriu:\n")
		for _, s := range rel.OQueNaoFoiTestado {
			b.WriteString("- " + s + "\n")
		}
	}
	b.WriteString(`
Como quero a correção:
1. Explique a causa de cada problema em linguagem simples, sem inventar arquivo que não existe — se precisar ver o código, peça ou leia o arquivo citado.
2. Mostre a correção como diff (antes/depois) de cada arquivo/linha, uma de cada vez.
3. NÃO aplique nada sozinho: espere minha aprovação em cada diff.
4. Depois de aprovado e aplicado, me lembre de rodar o /Game de novo pra confirmar que o erro sumiu e que nada novo quebrou.
5. Se algum problema for falso alarme do testador, diga por quê em vez de "corrigir" à toa.`)
	return b.String()
}

func v16gFormatoInicial(nome string) string {
	switch strings.ToLower(filepath.Ext(nome)) {
	case ".rbxlx", ".rbxmx":
		return "Roblox (.rbxlx)"
	case ".rbxl", ".rbxm":
		return "Roblox (.rbxl binário)"
	case ".zip":
		return "zip"
	case ".apk":
		return "APK (Android)"
	case ".exe":
		return "executável (.exe)"
	case ".html", ".htm":
		return "web (HTML)"
	case ".yyp":
		return "GameMaker"
	default:
		return "arquivo"
	}
}

/* ---------------- contexto da análise ---------------- */

type v16gCtx struct {
	g          *v16gServidor
	job        *v16gJob
	rel        *v16gRelatorio
	progresso  func(int, string)
	rodou      bool // o jogo executou de verdade (headless/servido+browser)
	soInspecao bool // formato que aqui só dá pra inspecionar (exe/apk/rbxl)
}

func (c *v16gCtx) foi(s string) {
	for _, x := range c.rel.OQueFoiTestado {
		if x == s {
			return
		}
	}
	c.rel.OQueFoiTestado = append(c.rel.OQueFoiTestado, s)
}

func (c *v16gCtx) naoFoi(s string) {
	for _, x := range c.rel.OQueNaoFoiTestado {
		if x == s {
			return
		}
	}
	c.rel.OQueNaoFoiTestado = append(c.rel.OQueNaoFoiTestado, s)
}

func (c *v16gCtx) passo(s string) {
	for _, x := range c.rel.ProximosPassos {
		if x == s {
			return
		}
	}
	c.rel.ProximosPassos = append(c.rel.ProximosPassos, s)
}

func (c *v16gCtx) problema(arquivo string, linha int, severidade, mensagem, sugestao string) {
	if len(c.rel.Erros) >= v16gMaxErros {
		return
	}
	if arquivo == "" {
		arquivo = c.job.Nome
	}
	c.rel.Erros = append(c.rel.Erros, v16gErro{
		Arquivo: arquivo, Linha: linha, Severidade: severidade,
		Mensagem: mensagem, Sugestao: sugestao,
	})
}

func (c *v16gCtx) contar() (erros, avisos int) {
	for _, e := range c.rel.Erros {
		if e.Severidade == "erro" {
			erros++
		} else {
			avisos++
		}
	}
	return
}

// finalizar fecha veredito/resumo com honestidade: "funciona" seco só
// quando o jogo rodou de verdade e nada quebrou; inspeção limpa vira
// "funciona com avisos" (o aviso é não ter jogado) ou, nos formatos
// que aqui não rodam de jeito nenhum, "não deu pra testar jogando".
func (c *v16gCtx) finalizar(resumoBase string) {
	erros, avisos := c.contar()
	rel := c.rel
	rel.TestadoJogando = c.rodou
	switch {
	case erros > 0:
		rel.Veredito = "não funciona"
	case c.soInspecao:
		rel.Veredito = "não deu pra testar jogando"
	case c.rodou && avisos == 0:
		rel.Veredito = "funciona"
	default:
		rel.Veredito = "funciona com avisos"
	}
	partes := []string{resumoBase}
	if erros > 0 {
		partes = append(partes, fmt.Sprintf("%d erro(s) que quebram o jogo", erros))
	}
	if avisos > 0 {
		partes = append(partes, fmt.Sprintf("%d aviso(s)", avisos))
	}
	if erros == 0 && avisos == 0 {
		partes = append(partes, "nenhum problema encontrado nas checagens")
	}
	if !c.rodou {
		partes = append(partes, "não foi jogado de verdade aqui (veja o que não foi testado)")
	}
	rel.Resumo = strings.Join(partes, "; ") + "."
	if rel.OQueFoiTestado == nil {
		rel.OQueFoiTestado = []string{}
	}
	if rel.OQueNaoFoiTestado == nil {
		rel.OQueNaoFoiTestado = []string{}
	}
	if rel.Erros == nil {
		rel.Erros = []v16gErro{}
	}
	sort.SliceStable(rel.Erros, func(i, k int) bool {
		if rel.Erros[i].Severidade != rel.Erros[k].Severidade {
			return rel.Erros[i].Severidade == "erro"
		}
		if rel.Erros[i].Arquivo != rel.Erros[k].Arquivo {
			return rel.Erros[i].Arquivo < rel.Erros[k].Arquivo
		}
		return rel.Erros[i].Linha < rel.Erros[k].Linha
	})
}

/* ---------------- despacho por formato ---------------- */

func (g *v16gServidor) v16gAnalisar(job *v16gJob, progresso func(int, string)) (*v16gRelatorio, string) {
	rel := &v16gRelatorio{EngineDetectada: "desconhecida"}
	c := &v16gCtx{g: g, job: job, rel: rel, progresso: progresso}
	origem := job.Entrada
	if origem == "" {
		origem = job.CaminhoOrigem
	}
	info, err := os.Stat(origem)
	if err != nil {
		c.problema(job.Nome, 0, "erro", "o arquivo/pasta sumiu antes do teste começar", "mande o jogo de novo")
		c.finalizar("Não deu pra abrir o que foi enviado")
		return rel, job.Formato
	}
	progresso(15, "Identificando o formato do jogo")
	if info.IsDir() {
		return rel, c.v16gAnalisarPasta(origem, 0)
	}
	return rel, c.v16gAnalisarArquivo(origem, 0)
}

// v16gAnalisarArquivo decide pelo conteúdo (magic) e pela extensão.
func (c *v16gCtx) v16gAnalisarArquivo(caminho string, profundidade int) string {
	nome := filepath.Base(caminho)
	ext := strings.ToLower(filepath.Ext(nome))
	cabeca := v16gLerInicio(caminho, 512)
	info, _ := os.Stat(caminho)
	if info != nil {
		c.rel.Estrutura.Arquivos = 1
		c.rel.Estrutura.TamanhoBytes = info.Size()
	}
	switch {
	case bytes.HasPrefix(cabeca, []byte("<roblox!")):
		return c.v16gRobloxBinario(caminho)
	case ext == ".rbxlx" || ext == ".rbxmx" || bytes.HasPrefix(bytes.TrimSpace(cabeca), []byte("<roblox")):
		return c.v16gRobloxXML(caminho)
	case ext == ".apk":
		return c.v16gAPK(caminho)
	case ext == ".exe" || bytes.HasPrefix(cabeca, []byte("MZ")):
		return c.v16gEXE(caminho)
	case ext == ".zip" || bytes.HasPrefix(cabeca, []byte("PK\x03\x04")):
		return c.v16gZip(caminho, profundidade)
	case ext == ".html" || ext == ".htm":
		return c.v16gWebArquivo(caminho)
	case ext == ".yyp":
		return c.v16gGameMaker(filepath.Dir(caminho), caminho)
	case nome == "project.godot":
		return c.v16gGodot(filepath.Dir(caminho))
	default:
		return c.v16gArquivoGenerico(caminho)
	}
}

// v16gAnalisarPasta detecta a engine dentro de uma pasta de projeto.
func (c *v16gCtx) v16gAnalisarPasta(dir string, profundidade int) string {
	tem := func(nome string) bool {
		_, err := os.Stat(filepath.Join(dir, nome))
		return err == nil
	}
	// pasta única dentro (zip com uma pasta raiz) → desce um nível
	if profundidade == 0 {
		if entradas, err := os.ReadDir(dir); err == nil && len(entradas) == 1 && entradas[0].IsDir() &&
			!tem("project.godot") && !tem("index.html") && !tem("Assets") {
			return c.v16gAnalisarPasta(filepath.Join(dir, entradas[0].Name()), profundidade+1)
		}
	}
	switch {
	case tem("project.godot"):
		return c.v16gGodot(dir)
	case tem("Assets") && tem("ProjectSettings"):
		return c.v16gUnity(dir)
	case tem("index.html") || tem("index.htm"):
		return c.v16gWebPasta(dir)
	}
	// arquivos marcadores na raiz da pasta
	entradas, _ := os.ReadDir(dir)
	var yyp, html, roblox string
	temExe, temDataUnity := false, false
	for _, e := range entradas {
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch {
		case e.IsDir() && strings.HasSuffix(e.Name(), "_Data"):
			temDataUnity = true
		case ext == ".yyp" && yyp == "":
			yyp = filepath.Join(dir, e.Name())
		case (ext == ".html" || ext == ".htm") && html == "":
			html = filepath.Join(dir, e.Name())
		case (ext == ".rbxlx" || ext == ".rbxl") && roblox == "":
			roblox = filepath.Join(dir, e.Name())
		case ext == ".exe":
			temExe = true
		}
	}
	switch {
	case yyp != "":
		return c.v16gGameMaker(dir, yyp)
	case roblox != "":
		return c.v16gAnalisarArquivo(roblox, profundidade)
	case html != "":
		return c.v16gWebPasta(dir)
	case temExe && temDataUnity:
		return c.v16gUnityBuild(dir)
	default:
		return c.v16gPastaGenerica(dir)
	}
}

/* ---------------- zip seguro ---------------- */

func (c *v16gCtx) v16gZip(caminho string, profundidade int) string {
	c.rel.EngineDetectada = "zip (projeto compactado)"
	if profundidade >= 2 {
		c.problema(filepath.Base(caminho), 0, "erro", "zip dentro de zip dentro de zip — parei de descompactar", "mande o projeto com um zip só")
		c.finalizar("Zip aninhado demais")
		return "zip"
	}
	leitor, err := zip.OpenReader(caminho)
	if err != nil {
		c.problema(filepath.Base(caminho), 0, "erro", "o zip está corrompido ou não é um zip de verdade: "+err.Error(), "compacte o projeto de novo e reenvie")
		c.finalizar("Não consegui abrir o zip")
		return "zip"
	}
	defer leitor.Close()
	// APK disfarçado de zip?
	temManifest, temDex := false, false
	for _, f := range leitor.File {
		if f.Name == "AndroidManifest.xml" {
			temManifest = true
		}
		if f.Name == "classes.dex" {
			temDex = true
		}
	}
	if temManifest && temDex {
		return c.v16gAPK(caminho)
	}
	c.progresso(30, "Descompactando numa pasta isolada (com anti zip-slip)")
	destino := filepath.Join(c.job.Pasta, "extraido")
	if profundidade > 0 {
		destino = filepath.Join(c.job.Pasta, fmt.Sprintf("extraido-%d", profundidade))
	}
	if err := c.v16gExtrairZip(&leitor.Reader, destino); err != nil {
		c.problema(filepath.Base(caminho), 0, "erro", err.Error(), "confira o zip: caminho escapando da pasta (zip-slip) ou tamanho acima do limite não passa")
		c.naoFoi("o conteúdo do zip não foi testado porque a extração foi bloqueada por segurança")
		c.finalizar("Extração do zip bloqueada")
		return "zip"
	}
	c.foi("zip descompactado em pasta isolada com checagem anti zip-slip e limites de tamanho/arquivos")
	// zip com um arquivo só (ex.: jogo.rbxlx) → analisa o arquivo
	if entradas, err := os.ReadDir(destino); err == nil && len(entradas) == 1 && !entradas[0].IsDir() {
		return c.v16gAnalisarArquivo(filepath.Join(destino, entradas[0].Name()), profundidade+1)
	}
	formato := c.v16gAnalisarPasta(destino, profundidade)
	return "zip → " + formato
}

// v16gExtrairZip extrai com anti zip-slip, sem symlink e com limites.
func (c *v16gCtx) v16gExtrairZip(leitor *zip.Reader, destino string) error {
	if len(leitor.File) > v16gMaxZipFiles {
		return fmt.Errorf("zip com %d arquivos (limite %d)", len(leitor.File), v16gMaxZipFiles)
	}
	var total int64
	for _, f := range leitor.File {
		if f.UncompressedSize64 > v16gMaxZipArquivo {
			return fmt.Errorf("arquivo %q dentro do zip passa de 200MB descompactado", f.Name)
		}
		total += int64(f.UncompressedSize64)
		if total > v16gMaxZipTotal {
			return fmt.Errorf("zip descompacta pra mais de 500MB (limite de segurança)")
		}
	}
	destinoLimpo := filepath.Clean(destino)
	for _, f := range leitor.File {
		nome := strings.ReplaceAll(f.Name, "\\", "/")
		if nome == "" || strings.HasPrefix(nome, "/") || (len(nome) > 1 && nome[1] == ':') {
			return fmt.Errorf("zip-slip bloqueado: entrada com caminho absoluto %q", f.Name)
		}
		alvo := filepath.Join(destinoLimpo, filepath.FromSlash(nome))
		if alvo != destinoLimpo && !strings.HasPrefix(alvo, destinoLimpo+string(filepath.Separator)) {
			return fmt.Errorf("zip-slip bloqueado: %q tentaria gravar fora da pasta do teste", f.Name)
		}
		if f.Mode()&os.ModeSymlink != 0 {
			c.problema(f.Name, 0, "aviso", "link simbólico dentro do zip foi ignorado por segurança", "mande o arquivo de verdade no lugar do link")
			continue
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(alvo, 0o700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(alvo), 0o700); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return fmt.Errorf("não consegui ler %q dentro do zip: %w", f.Name, err)
		}
		saida, err := os.OpenFile(alvo, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, err = io.Copy(saida, io.LimitReader(rc, v16gMaxZipArquivo+1))
		_ = saida.Close()
		_ = rc.Close()
		if err != nil {
			return fmt.Errorf("falha extraindo %q: %w", f.Name, err)
		}
	}
	return nil
}

/* ---------------- exe / apk: só inspeção ---------------- */

func (c *v16gCtx) v16gEXE(caminho string) string {
	c.rel.EngineDetectada = "executável Windows"
	c.soInspecao = true
	nome := filepath.Base(caminho)
	dados, err := os.ReadFile(caminho)
	if err != nil {
		c.problema(nome, 0, "erro", "não consegui ler o .exe", "reenvie o arquivo")
		c.finalizar("Leitura do .exe falhou")
		return "executável (.exe)"
	}
	c.foi("inspeção do arquivo: tamanho, assinatura MZ/PE e dicas de engine nas strings")
	c.naoFoi("o .exe NÃO foi executado — binário enviado nunca roda aqui (e .exe de Windows nem roda neste sistema se não for Windows)")
	c.naoFoi("gameplay, tela, controles e desempenho não foram testados")
	c.passo("rode o .exe no seu PC (ou mande o projeto/zip com os arquivos do jogo) pra testar jogando")
	if len(dados) < 64 || dados[0] != 'M' || dados[1] != 'Z' {
		c.problema(nome, 0, "erro", "não começa com a assinatura MZ — não é um executável Windows válido (pode ter renomeado outro arquivo pra .exe)", "exporte o jogo de novo pela engine")
		c.finalizar("Arquivo .exe inválido")
		return "executável (.exe)"
	}
	// cabeçalho PE: e_lfanew em 0x3C aponta pra "PE\0\0"
	peOK := false
	if len(dados) > 0x40 {
		off := int(uint32(dados[0x3C]) | uint32(dados[0x3D])<<8 | uint32(dados[0x3E])<<16 | uint32(dados[0x3F])<<24)
		if off > 0 && off+24 < len(dados) && string(dados[off:off+4]) == "PE\x00\x00" {
			peOK = true
			maquina := uint16(dados[off+4]) | uint16(dados[off+5])<<8
			secoes := uint16(dados[off+6]) | uint16(dados[off+7])<<8
			arch := fmt.Sprintf("máquina 0x%04x", maquina)
			if maquina == 0x8664 {
				arch = "64 bits (x64)"
			} else if maquina == 0x14c {
				arch = "32 bits (x86)"
			}
			c.foi(fmt.Sprintf("cabeçalho PE válido: %s, %d seções", arch, secoes))
		}
	}
	if !peOK {
		c.problema(nome, 0, "aviso", "tem MZ mas não achei o cabeçalho PE — pode ser executável bem antigo (DOS) ou arquivo truncado", "confira se o download/exportação terminou")
	}
	if dica := v16gDicaEngine(dados); dica != "" {
		c.rel.EngineDetectada = dica
		c.foi("strings do binário sugerem: " + dica)
	}
	if len(dados) < 100*1024 {
		c.problema(nome, 0, "aviso", fmt.Sprintf("só %d KB — jogo exportado costuma ser maior; pode faltar a pasta de dados (ex.: *_Data do Unity) ao lado do .exe", len(dados)/1024), "mande o zip da pasta inteira do jogo exportado, não só o .exe")
	}
	c.finalizar(fmt.Sprintf("Inspecionei o .exe (%s) sem executar", v16gTamanhoHumano(int64(len(dados)))))
	return "executável (.exe)"
}

func (c *v16gCtx) v16gAPK(caminho string) string {
	c.rel.EngineDetectada = "Android (APK)"
	c.soInspecao = true
	nome := filepath.Base(caminho)
	leitor, err := zip.OpenReader(caminho)
	if err != nil {
		c.problema(nome, 0, "erro", "APK não abre como zip — arquivo corrompido ou renomeado", "exporte o APK de novo pela engine")
		c.finalizar("APK inválido")
		return "APK (Android)"
	}
	defer leitor.Close()
	c.rel.Estrutura.Arquivos = len(leitor.File)
	temManifest, temDex, libs, assets := false, false, 0, 0
	var manifest []byte
	for _, f := range leitor.File {
		switch {
		case f.Name == "AndroidManifest.xml":
			temManifest = true
			if rc, err := f.Open(); err == nil {
				manifest, _ = io.ReadAll(io.LimitReader(rc, 1<<20))
				_ = rc.Close()
			}
		case strings.HasPrefix(f.Name, "classes") && strings.HasSuffix(f.Name, ".dex"):
			temDex = true
		case strings.HasPrefix(f.Name, "lib/") && strings.HasSuffix(f.Name, ".so"):
			libs++
		case strings.HasPrefix(f.Name, "assets/"):
			assets++
		}
	}
	c.foi("inspeção do pacote: AndroidManifest.xml, código dex, bibliotecas nativas e assets (sem instalar)")
	c.naoFoi("o APK NÃO foi instalado nem aberto — aqui não tem emulador/celular pra rodar")
	c.naoFoi("gameplay, toque, desempenho e permissões em uso não foram testados")
	c.passo("instale no seu celular pra testar jogando, ou mande o projeto pra checagem do código")
	if !temManifest {
		c.problema(nome, 0, "erro", "sem AndroidManifest.xml — não é um APK válido", "exporte de novo pela engine (Build APK)")
	}
	if !temDex {
		c.problema(nome, 0, "aviso", "sem classes.dex — pode ser pacote só de assets ou exportação incompleta", "confira a exportação")
	}
	if len(manifest) > 0 {
		if m := regexp.MustCompile(`package="([^"]+)"`).FindSubmatch(manifest); m != nil {
			c.foi("pacote declarado no manifest: " + string(m[1]))
		} else {
			c.foi("manifest em formato binário (AXML), normal em APK de verdade — pacote não lido na inspeção")
		}
	}
	if dica := ""; libs > 0 {
		_ = dica
		c.foi(fmt.Sprintf("%d biblioteca(s) nativa(s) e %d arquivo(s) em assets/", libs, assets))
	}
	c.finalizar(fmt.Sprintf("Inspecionei o APK (%d arquivos dentro) sem instalar", len(leitor.File)))
	return "APK (Android)"
}

// v16gDicaEngine procura nomes conhecidos nas strings do binário.
func v16gDicaEngine(dados []byte) string {
	texto := string(dados)
	dicas := []struct{ agulha, nome string }{
		{"UnityPlayer", "Unity (build)"},
		{"Godot Engine", "Godot (build)"},
		{"UnrealEngine", "Unreal Engine (build)"},
		{"GameMaker", "GameMaker (build)"},
		{"Electron", "Electron (app web empacotado)"},
		{"RobloxPlayer", "Roblox Player"},
		{"love2d", "LÖVE (build)"},
		{"pygame", "Pygame (build)"},
	}
	for _, d := range dicas {
		if strings.Contains(texto, d.agulha) {
			return d.nome
		}
	}
	return ""
}

/* ---------------- utilidades ---------------- */

func v16gLerInicio(caminho string, n int) []byte {
	f, err := os.Open(caminho)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, n)
	lidos, _ := io.ReadFull(f, buf)
	return buf[:lidos]
}

func v16gTamanhoHumano(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n/(1<<10))
	default:
		return fmt.Sprintf("%d bytes", n)
	}
}

type v16gArquivo struct {
	Rel     string // caminho relativo com /
	Abs     string
	Tamanho int64
}

// v16gColetar lista os arquivos de uma pasta (com limites e pulando
// pastas de cache/VCS que só fazem barulho).
func (c *v16gCtx) v16gColetar(dir string) []v16gArquivo {
	pular := map[string]bool{".git": true, ".godot": true, "Library": true,
		"Temp": true, "obj": true, "__pycache__": true, ".idea": true}
	var arquivos []v16gArquivo
	pastas := 0
	_ = filepath.WalkDir(dir, func(caminho string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if caminho != dir {
				pastas++
				if pular[d.Name()] {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if len(arquivos) >= v16gMaxWalkFiles {
			return filepath.SkipAll
		}
		rel, _ := filepath.Rel(dir, caminho)
		info, _ := d.Info()
		var tam int64
		if info != nil {
			tam = info.Size()
		}
		arquivos = append(arquivos, v16gArquivo{Rel: filepath.ToSlash(rel), Abs: caminho, Tamanho: tam})
		return nil
	})
	c.rel.Estrutura.Pastas = pastas
	if len(arquivos) >= v16gMaxWalkFiles {
		c.problema(filepath.Base(dir), 0, "aviso", fmt.Sprintf("pasta gigante: só olhei os primeiros %d arquivos", v16gMaxWalkFiles), "mande só a pasta do jogo, sem cache/build junto")
	}
	return arquivos
}

// v16gPreencherEstrutura conta arquivos/scripts/cenas/mídia por extensão.
func (c *v16gCtx) v16gPreencherEstrutura(arquivos []v16gArquivo) {
	est := &c.rel.Estrutura
	est.Arquivos = len(arquivos)
	est.Extensoes = map[string]int{}
	scripts := map[string]bool{".lua": true, ".luau": true, ".js": true, ".mjs": true,
		".ts": true, ".gd": true, ".cs": true, ".gml": true, ".py": true, ".cpp": true,
		".c": true, ".h": true, ".java": true, ".go": true, ".rs": true}
	cenas := map[string]bool{".tscn": true, ".unity": true, ".prefab": true, ".yy": true, ".html": true}
	imagens := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".svg": true, ".bmp": true}
	sons := map[string]bool{".wav": true, ".mp3": true, ".ogg": true, ".flac": true}
	modelos := map[string]bool{".fbx": true, ".obj": true, ".gltf": true, ".glb": true, ".blend": true, ".mesh": true}
	for _, a := range arquivos {
		ext := strings.ToLower(filepath.Ext(a.Rel))
		if ext == "" {
			ext = "(sem extensão)"
		}
		est.Extensoes[ext]++
		est.TamanhoBytes += a.Tamanho
		switch {
		case scripts[ext]:
			est.Scripts++
		case cenas[ext]:
			est.Cenas++
		case imagens[ext]:
			est.Imagens++
		case sons[ext]:
			est.Sons++
		case modelos[ext]:
			est.Modelos++
		}
	}
}

// v16gRodar executa um comando de checagem com timeout, ambiente
// mínimo e pasta temporária do job como HOME/TEMP. Nunca é usado pra
// rodar binário enviado — só ferramentas do sistema (node --check,
// godot headless na cópia, chromium headless).
func (c *v16gCtx) v16gRodar(timeout time.Duration, nome string, args ...string) (string, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), timeout)
	defer cancelar()
	cmd := hiddenCmdContext(ctx, nome, args...)
	tmp := filepath.Join(c.job.Pasta, "tmp")
	_ = os.MkdirAll(tmp, 0o700)
	cmd.Dir = tmp
	env := []string{"PATH=" + os.Getenv("PATH"), "HOME=" + tmp, "TEMP=" + tmp, "TMP=" + tmp}
	for _, chave := range []string{"SystemRoot", "windir", "USERPROFILE"} {
		if v := os.Getenv(chave); v != "" {
			env = append(env, chave+"="+v)
		}
	}
	cmd.Env = env
	var saida bytes.Buffer
	cmd.Stdout = &saida
	cmd.Stderr = &saida
	err := cmd.Run()
	texto := saida.String()
	if len(texto) > 64*1024 {
		texto = texto[:64*1024]
	}
	if ctx.Err() == context.DeadlineExceeded {
		return texto, fmt.Errorf("passou do tempo limite de %s", timeout)
	}
	return texto, err
}

// v16gBalanceamento confere (), {} e [] fora de strings/comentários.
// Devolve (linha, mensagem) do primeiro problema, ou (0, "").
func v16gBalanceamento(codigoLimpo string) (int, string) {
	type aberto struct {
		simbolo byte
		linha   int
	}
	var pilha []aberto
	linha := 1
	fecha := map[byte]byte{')': '(', '}': '{', ']': '['}
	for i := 0; i < len(codigoLimpo); i++ {
		ch := codigoLimpo[i]
		switch ch {
		case '\n':
			linha++
		case '(', '{', '[':
			pilha = append(pilha, aberto{ch, linha})
		case ')', '}', ']':
			if len(pilha) == 0 {
				return linha, fmt.Sprintf("fecha %q sem ter aberto antes", string(ch))
			}
			topo := pilha[len(pilha)-1]
			if topo.simbolo != fecha[ch] {
				return linha, fmt.Sprintf("fecha %q mas o que estava aberto era %q da linha %d", string(ch), string(topo.simbolo), topo.linha)
			}
			pilha = pilha[:len(pilha)-1]
		}
	}
	if len(pilha) > 0 {
		topo := pilha[len(pilha)-1]
		return topo.linha, fmt.Sprintf("abre %q e nunca fecha", string(topo.simbolo))
	}
	return 0, ""
}

// v16gLimparCodigo apaga strings e comentários mantendo as quebras de
// linha (pra checagem de balanceamento não tropeçar em texto).
// estilo: "lua" (-- e --[[ ]]), "c" (// e /* */), "hash" (#).
func v16gLimparCodigo(codigo, estilo string) string {
	var b strings.Builder
	b.Grow(len(codigo))
	i := 0
	apagar := func(trecho string) {
		for _, r := range trecho {
			if r == '\n' {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
		}
	}
	for i < len(codigo) {
		resto := codigo[i:]
		switch {
		case estilo == "lua" && strings.HasPrefix(resto, "--[["):
			fim := strings.Index(resto[4:], "]]")
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:4+fim+2])
				i += 4 + fim + 2
			}
		case estilo == "lua" && strings.HasPrefix(resto, "--"):
			fim := strings.IndexByte(resto, '\n')
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:fim])
				i += fim
			}
		case estilo == "c" && strings.HasPrefix(resto, "//"):
			fim := strings.IndexByte(resto, '\n')
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:fim])
				i += fim
			}
		case estilo == "c" && strings.HasPrefix(resto, "/*"):
			fim := strings.Index(resto[2:], "*/")
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:2+fim+2])
				i += 2 + fim + 2
			}
		case estilo == "hash" && resto[0] == '#':
			fim := strings.IndexByte(resto, '\n')
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:fim])
				i += fim
			}
		case estilo == "lua" && strings.HasPrefix(resto, "[["):
			fim := strings.Index(resto[2:], "]]")
			if fim < 0 {
				apagar(resto)
				i = len(codigo)
			} else {
				apagar(resto[:2+fim+2])
				i += 2 + fim + 2
			}
		case resto[0] == '"' || resto[0] == '\'' || resto[0] == '`':
			aspas := resto[0]
			j := 1
			for j < len(resto) {
				if resto[j] == '\\' && aspas != '`' {
					j += 2
					continue
				}
				if resto[j] == aspas {
					j++
					break
				}
				if resto[j] == '\n' && aspas != '`' {
					break
				}
				j++
			}
			if j > len(resto) {
				j = len(resto)
			}
			apagar(resto[:j])
			i += j
		default:
			b.WriteByte(resto[0])
			i++
		}
	}
	return b.String()
}

func v16gLinhaDe(texto string, pos int) int {
	if pos > len(texto) {
		pos = len(texto)
	}
	return strings.Count(texto[:pos], "\n") + 1
}

func v16gLerTexto(caminho string, max int64) string {
	f, err := os.Open(caminho)
	if err != nil {
		return ""
	}
	defer f.Close()
	dados, _ := io.ReadAll(io.LimitReader(f, max))
	return string(dados)
}

/* ---------------- Roblox ---------------- */

type v16gNo struct {
	Classe     string
	Nome       string
	Source     string
	Desativado bool
	Pai        *v16gNo
	Filhos     []*v16gNo
}

func (n *v16gNo) caminho() string {
	var partes []string
	for atual := n; atual != nil; atual = atual.Pai {
		nome := atual.Nome
		if nome == "" {
			nome = atual.Classe
		}
		partes = append([]string{nome}, partes...)
	}
	return strings.Join(partes, ".")
}

func (n *v16gNo) filho(nome string) *v16gNo {
	for _, f := range n.Filhos {
		if f.Nome == nome {
			return f
		}
	}
	return nil
}

func (c *v16gCtx) v16gRobloxXML(caminho string) string {
	c.rel.EngineDetectada = "Roblox"
	c.progresso(35, "Lendo o place (.rbxlx) e os scripts")
	f, err := os.Open(caminho)
	if err != nil {
		c.problema(filepath.Base(caminho), 0, "erro", "não consegui abrir o .rbxlx", "reenvie o arquivo")
		c.finalizar("Leitura do place falhou")
		return "Roblox (.rbxlx)"
	}
	defer f.Close()
	raiz, scripts, classes, err := v16gParsearRBXLX(f)
	if err != nil {
		c.problema(filepath.Base(caminho), 0, "erro", "XML do place quebrado: "+err.Error(), "salve de novo no Studio (File → Save to File) — se foi editado na mão, confira as tags")
		c.naoFoi("scripts e objetos não foram conferidos porque o XML não parseou")
		c.finalizar("Place .rbxlx com XML inválido")
		return "Roblox (.rbxlx)"
	}
	total := 0
	for _, n := range classes {
		total += n
	}
	c.rel.Estrutura.Classes = classes
	c.rel.Estrutura.Scripts = len(scripts)
	c.rel.Estrutura.Cenas = 1
	c.foi(fmt.Sprintf("XML do place parseado: %d instância(s) em %d classe(s) diferente(s)", total, len(classes)))
	c.foi(fmt.Sprintf("%d script(s) (Script/LocalScript/ModuleScript) lidos e checados", len(scripts)))
	c.naoFoi("não abri o jogo no Roblox Studio: gameplay, física, animação, rede e DataStore não foram testados jogando")
	c.passo("abra no Roblox Studio (Play ▶) pra testar jogando; com o MCP do Studio conectado, a IA pode inspecionar o place aberto")

	// serviços/objetos que quase todo jogo espera
	if raiz.filho("Workspace") == nil && classes["Workspace"] == 0 {
		c.problema(filepath.Base(caminho), 0, "aviso", "não achei o Workspace no place", "confira se salvou o place inteiro, não só um modelo")
	}
	if classes["SpawnLocation"] == 0 {
		c.problema("Workspace", 0, "aviso", "nenhum SpawnLocation: o jogador pode nascer caindo no vazio", "adicione um SpawnLocation no Workspace")
	}

	for _, script := range scripts {
		c.v16gChecarLuau(script, raiz)
	}
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Place Roblox com %d instância(s) e %d script(s) checados", total, len(scripts)))
	return "Roblox (.rbxlx)"
}

// v16gParsearRBXLX lê o XML do place montando a árvore de instâncias.
func v16gParsearRBXLX(r io.Reader) (raiz *v16gNo, scripts []*v16gNo, classes map[string]int, err error) {
	classes = map[string]int{}
	raiz = &v16gNo{Classe: "DataModel", Nome: "game"}
	dec := xml.NewDecoder(io.LimitReader(r, 256<<20))
	var pilha []*v16gNo
	var capturando *v16gNo // nó dono da propriedade sendo lida
	var propNome string
	var texto strings.Builder
	dentroProps := 0
	for {
		tok, terr := dec.Token()
		if terr == io.EOF {
			break
		}
		if terr != nil {
			return raiz, scripts, classes, terr
		}
		switch t := tok.(type) {
		case xml.StartElement:
			switch t.Name.Local {
			case "Item":
				classe := ""
				for _, a := range t.Attr {
					if a.Name.Local == "class" {
						classe = a.Value
					}
				}
				no := &v16gNo{Classe: classe}
				if len(pilha) > 0 {
					no.Pai = pilha[len(pilha)-1]
					no.Pai.Filhos = append(no.Pai.Filhos, no)
				} else {
					no.Pai = raiz
					raiz.Filhos = append(raiz.Filhos, no)
				}
				pilha = append(pilha, no)
				classes[classe]++
			case "Properties":
				dentroProps++
			default:
				if dentroProps > 0 && len(pilha) > 0 {
					for _, a := range t.Attr {
						if a.Name.Local == "name" && (a.Value == "Name" || a.Value == "Source" || a.Value == "Disabled") {
							capturando = pilha[len(pilha)-1]
							propNome = a.Value
							texto.Reset()
						}
					}
				}
			}
		case xml.CharData:
			if capturando != nil {
				texto.Write([]byte(t))
			}
		case xml.EndElement:
			switch t.Name.Local {
			case "Item":
				if len(pilha) > 0 {
					no := pilha[len(pilha)-1]
					pilha = pilha[:len(pilha)-1]
					if no.Classe == "Script" || no.Classe == "LocalScript" || no.Classe == "ModuleScript" {
						scripts = append(scripts, no)
					}
				}
			case "Properties":
				dentroProps--
			default:
				if capturando != nil {
					valor := texto.String()
					switch propNome {
					case "Name":
						capturando.Nome = valor
					case "Source":
						capturando.Source = valor
					case "Disabled":
						capturando.Desativado = strings.TrimSpace(valor) == "true"
					}
					capturando = nil
					propNome = ""
				}
			}
		}
	}
	// nome padrão = classe (serviços vêm sem Name às vezes)
	var nomear func(n *v16gNo)
	nomear = func(n *v16gNo) {
		if n.Nome == "" {
			n.Nome = n.Classe
		}
		for _, f := range n.Filhos {
			nomear(f)
		}
	}
	nomear(raiz)
	return raiz, scripts, classes, nil
}

var (
	v16gReWaitForChild = regexp.MustCompile(`([A-Za-z_][\w.:]*(?:\([^)]*\))?(?:\.[A-Za-z_]\w*)*)[:.](WaitForChild|FindFirstChild)\(\s*["']([^"']+)["']`)
	v16gReRequire      = regexp.MustCompile(`\brequire\(\s*([^)]+)\)`)
	v16gRePalavra      = regexp.MustCompile(`[A-Za-z_]\w*`)
)

// v16gChecarLuau: balanceamento, blocos (function/if/for/while/do/
// repeat × end/until), require e WaitForChild de objeto inexistente.
func (c *v16gCtx) v16gChecarLuau(script, raiz *v16gNo) {
	onde := script.caminho() + " (" + script.Classe + ")"
	fonte := script.Source
	if script.Desativado {
		c.problema(onde, 0, "aviso", "script está com Disabled = true: ele não roda no jogo", "ative o script se era pra ele funcionar")
	}
	if strings.TrimSpace(fonte) == "" {
		c.problema(onde, 0, "aviso", "script vazio", "apague o script ou escreva o código dele")
		return
	}
	limpo := v16gLimparCodigo(fonte, "lua")
	if linha, msg := v16gBalanceamento(limpo); msg != "" {
		c.problema(onde, linha, "erro", "Luau quebrado: "+msg, "confira parênteses/chaves/colchetes nessa região")
	}
	if linha, msg := v16gBlocosLuau(limpo); msg != "" {
		c.problema(onde, linha, "erro", "Luau quebrado: "+msg, "cada function/if/for/while/do precisa de um end (repeat fecha com until)")
	}

	// WaitForChild / FindFirstChild com caminho resolvível
	for _, m := range v16gReWaitForChild.FindAllStringSubmatchIndex(fonte, -1) {
		receptor := fonte[m[2]:m[3]]
		metodo := fonte[m[4]:m[5]]
		alvo := fonte[m[6]:m[7]]
		linha := v16gLinhaDe(fonte, m[0])
		base := c.v16gResolverCaminhoRoblox(receptor, script, raiz)
		if base == nil {
			// caminho resolvível (game./script./workspace) que não existe
			// no place = objeto faltando no meio do caminho. Objetos que
			// só existem rodando (LocalPlayer, Character) ficam de fora.
			resolvivel := strings.HasPrefix(receptor, "game") || strings.HasPrefix(receptor, "script") ||
				strings.HasPrefix(receptor, "workspace")
			runtime := strings.Contains(receptor, "LocalPlayer") || strings.Contains(receptor, "Character")
			if resolvivel && !runtime {
				c.problema(onde, linha, "erro",
					fmt.Sprintf("%s(%q) parte de %s, mas esse caminho não existe no place", metodo, alvo, receptor),
					"crie os objetos desse caminho ou corrija o nome no código")
			}
			continue
		}
		if base.filho(alvo) == nil {
			if metodo == "WaitForChild" {
				c.problema(onde, linha, "erro",
					fmt.Sprintf("WaitForChild(%q) em %s, mas %q não existe dentro de %s — o script vai travar esperando pra sempre", alvo, receptor, alvo, base.caminho()),
					"crie o objeto com esse nome exato ou corrija o nome no código")
			} else {
				c.problema(onde, linha, "aviso",
					fmt.Sprintf("FindFirstChild(%q) em %s não vai achar nada (%q não existe em %s) e volta nil", alvo, receptor, alvo, base.caminho()),
					"confira o nome do objeto ou trate o nil")
			}
		}
	}

	// require(...)
	for _, m := range v16gReRequire.FindAllStringSubmatchIndex(fonte, -1) {
		arg := strings.TrimSpace(fonte[m[2]:m[3]])
		linha := v16gLinhaDe(fonte, m[0])
		if _, err := strconv.ParseInt(arg, 10, 64); err == nil {
			c.problema(onde, linha, "aviso", "require("+arg+") carrega módulo por ID da internet: não deu pra conferir offline e é risco se o módulo for de outra pessoa", "prefira ModuleScript dentro do próprio place")
			continue
		}
		if strings.HasPrefix(arg, "\"") || strings.HasPrefix(arg, "'") {
			c.problema(onde, linha, "erro", "require com texto ("+arg+") não funciona no Roblox: require recebe o ModuleScript", "use require(caminho.Do.ModuleScript)")
			continue
		}
		alvo := c.v16gResolverCaminhoRoblox(arg, script, raiz)
		if alvo == nil {
			// só acusa quando o caminho parece resolvível (game./script./workspace)
			if strings.HasPrefix(arg, "game") || strings.HasPrefix(arg, "script") || strings.HasPrefix(arg, "workspace") {
				c.problema(onde, linha, "erro", "require("+arg+") aponta pra um objeto que não existe no place", "crie o ModuleScript nesse caminho ou corrija o require")
			}
			continue
		}
		if alvo.Classe != "ModuleScript" {
			c.problema(onde, linha, "erro", fmt.Sprintf("require(%s) aponta pra %s, que é %s — require só funciona em ModuleScript", arg, alvo.caminho(), alvo.Classe), "troque a classe pra ModuleScript ou aponte pro módulo certo")
		}
	}
}

// v16gResolverCaminhoRoblox resolve game.X.Y, workspace.X,
// game:GetService("X").Y e script.Parent(.Parent).X contra a árvore.
// Devolve nil quando não dá pra saber (variável, função etc.).
func (c *v16gCtx) v16gResolverCaminhoRoblox(expr string, script, raiz *v16gNo) *v16gNo {
	expr = strings.TrimSpace(expr)
	var atual *v16gNo
	resto := ""
	switch {
	case expr == "game":
		return raiz
	case expr == "workspace" || expr == "game.Workspace":
		return raiz.filho("Workspace")
	case strings.HasPrefix(expr, "game:GetService("):
		m := regexp.MustCompile(`^game:GetService\(\s*["']([^"']+)["']\s*\)(.*)$`).FindStringSubmatch(expr)
		if m == nil {
			return nil
		}
		atual = raiz.filho(m[1])
		if atual == nil {
			// serviço que o Studio cria sozinho mesmo sem estar no arquivo
			atual = &v16gNo{Classe: m[1], Nome: m[1], Pai: raiz}
		}
		resto = m[2]
	case strings.HasPrefix(expr, "workspace."):
		atual = raiz.filho("Workspace")
		resto = strings.TrimPrefix(expr, "workspace")
	case strings.HasPrefix(expr, "game."):
		atual = raiz
		resto = strings.TrimPrefix(expr, "game")
	case expr == "script":
		return script
	case strings.HasPrefix(expr, "script."):
		atual = script
		resto = strings.TrimPrefix(expr, "script")
	default:
		return nil
	}
	for resto != "" {
		if !strings.HasPrefix(resto, ".") {
			return nil
		}
		resto = resto[1:]
		fim := strings.IndexAny(resto, ".:(")
		parte := resto
		if fim >= 0 {
			parte = resto[:fim]
			resto = resto[fim:]
		} else {
			resto = ""
		}
		if parte == "Parent" {
			if atual.Pai == nil {
				return nil
			}
			atual = atual.Pai
			continue
		}
		proximo := atual.filho(parte)
		if proximo == nil {
			return nil
		}
		atual = proximo
	}
	return atual
}

// v16gBlocosLuau confere function/if/for/while/do/repeat × end/until.
func v16gBlocosLuau(limpo string) (int, string) {
	type bloco struct {
		tipo  string
		linha int
	}
	var pilha []bloco
	esperandoDo := false // for/while já abriram bloco; o do é deles
	anterior := ""
	for _, loc := range v16gRePalavra.FindAllStringIndex(limpo, -1) {
		palavra := limpo[loc[0]:loc[1]]
		linha := v16gLinhaDe(limpo, loc[0])
		switch palavra {
		case "function", "for", "while", "repeat":
			pilha = append(pilha, bloco{palavra, linha})
			esperandoDo = palavra == "for" || palavra == "while"
		case "if":
			// if-expressão do Luau (local x = if a then 1 else 2) não tem end
			if anterior == "=" || anterior == "(" || anterior == "," || anterior == "return" {
				esperandoDo = false
			} else {
				pilha = append(pilha, bloco{"if", linha})
			}
		case "do":
			if esperandoDo {
				esperandoDo = false
			} else {
				pilha = append(pilha, bloco{"do", linha})
			}
		case "end":
			esperandoDo = false
			if len(pilha) == 0 {
				return linha, "tem um \"end\" a mais (fecha bloco que nunca abriu)"
			}
			topo := pilha[len(pilha)-1]
			if topo.tipo == "repeat" {
				return linha, "\"repeat\" da linha " + strconv.Itoa(topo.linha) + " fecha com \"until\", não com \"end\""
			}
			pilha = pilha[:len(pilha)-1]
		case "until":
			if len(pilha) == 0 || pilha[len(pilha)-1].tipo != "repeat" {
				return linha, "\"until\" sem \"repeat\" aberto"
			}
			pilha = pilha[:len(pilha)-1]
		}
		// token anterior significativo (palavra ou símbolo colado)
		anterior = palavra
		if loc[0] > 0 {
			antes := strings.TrimSpace(limpo[:loc[0]])
			if antes != "" {
				ultimo := antes[len(antes)-1]
				if ultimo == '=' || ultimo == '(' || ultimo == ',' {
					anterior = string(ultimo)
				}
			}
		}
	}
	if len(pilha) > 0 {
		topo := pilha[len(pilha)-1]
		fecha := "end"
		if topo.tipo == "repeat" {
			fecha = "until"
		}
		return topo.linha, fmt.Sprintf("bloco \"%s\" aberto aqui nunca fecha (falta \"%s\")", topo.tipo, fecha)
	}
	return 0, ""
}

// v16gRobloxBinario: .rbxl é binário — inspeção parcial honesta.
func (c *v16gCtx) v16gRobloxBinario(caminho string) string {
	c.rel.EngineDetectada = "Roblox"
	c.soInspecao = true
	nome := filepath.Base(caminho)
	dados, err := os.ReadFile(caminho)
	if err != nil {
		c.problema(nome, 0, "erro", "não consegui ler o .rbxl", "reenvie o arquivo")
		c.finalizar("Leitura do place falhou")
		return "Roblox (.rbxl binário)"
	}
	c.foi("assinatura binária \"<roblox!\" conferida: é um place .rbxl de verdade")
	c.naoFoi("o .rbxl binário só foi inspecionado por fora: objetos e scripts embutidos não foram parseados por completo")
	c.naoFoi("não abri no Roblox Studio: gameplay, física e rede não foram testados jogando")
	c.passo("salve como .rbxlx (Studio: File → Save to File As, formato XML) pra checagem completa dos scripts, ou abra no Studio e aperte Play")
	c.passo("com o MCP do Roblox Studio conectado, a IA pode inspecionar o place aberto no Studio")
	// strings imprimíveis: nomes de classes/serviços e trechos de script
	textos := v16gStringsImprimiveis(dados, 4)
	classesConhecidas := []string{"Workspace", "ServerScriptService", "ReplicatedStorage",
		"StarterGui", "StarterPlayer", "Lighting", "Script", "LocalScript", "ModuleScript",
		"SpawnLocation", "Part", "Model", "Humanoid"}
	achadas := map[string]bool{}
	scriptsAparentes := 0
	for _, t := range textos {
		for _, classe := range classesConhecidas {
			if t == classe {
				achadas[classe] = true
			}
		}
		if strings.Contains(t, "WaitForChild") || strings.Contains(t, "game:GetService") ||
			strings.Contains(t, "Instance.new") || strings.Contains(t, "print(") {
			scriptsAparentes++
		}
	}
	if len(achadas) > 0 {
		var lista []string
		for classe := range achadas {
			lista = append(lista, classe)
		}
		sort.Strings(lista)
		c.foi("classes/serviços vistos nas strings embutidas: " + strings.Join(lista, ", "))
		c.rel.Estrutura.Classes = map[string]int{}
		for classe := range achadas {
			c.rel.Estrutura.Classes[classe] = 1
		}
	}
	if scriptsAparentes > 0 {
		c.foi(fmt.Sprintf("%d trecho(s) com cara de código Luau dentro do binário (só contados, não checados linha a linha)", scriptsAparentes))
		c.rel.Estrutura.Scripts = scriptsAparentes
	} else {
		c.problema(nome, 0, "aviso", "não vi trecho de script nas strings do binário — pode ser place sem script ou tudo comprimido", "se o jogo tem script, salve em .rbxlx pra conferir")
	}
	if len(dados) < 1024 {
		c.problema(nome, 0, "aviso", "arquivo bem pequeno pra um place — pode estar truncado", "salve de novo no Studio")
	}
	c.finalizar(fmt.Sprintf("Inspecionei o .rbxl binário (%s) por fora", v16gTamanhoHumano(int64(len(dados)))))
	return "Roblox (.rbxl binário)"
}

func v16gStringsImprimiveis(dados []byte, minimo int) []string {
	var out []string
	inicio := -1
	for i := 0; i <= len(dados); i++ {
		imprimivel := i < len(dados) && dados[i] >= 32 && dados[i] < 127
		if imprimivel && inicio < 0 {
			inicio = i
		}
		if !imprimivel && inicio >= 0 {
			if i-inicio >= minimo {
				out = append(out, string(dados[inicio:i]))
				if len(out) > 200000 {
					return out
				}
			}
			inicio = -1
		}
	}
	return out
}

/* ---------------- Web / HTML / JS ---------------- */

var v16gReRefHTML = regexp.MustCompile(`(?i)\b(src|href)\s*=\s*["']([^"']+)["']`)
var v16gReScriptInline = regexp.MustCompile(`(?is)<script\b([^>]*)>(.*?)</script>`)

func (c *v16gCtx) v16gWebArquivo(caminho string) string {
	// .html solto: testa a pasta dele como raiz do jogo
	dir := filepath.Dir(caminho)
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	return c.v16gWeb(dir, caminho, arquivos)
}

func (c *v16gCtx) v16gWebPasta(dir string) string {
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	entrada := ""
	for _, nome := range []string{"index.html", "index.htm"} {
		if _, err := os.Stat(filepath.Join(dir, nome)); err == nil {
			entrada = filepath.Join(dir, nome)
			break
		}
	}
	if entrada == "" {
		for _, a := range arquivos {
			if strings.HasSuffix(strings.ToLower(a.Rel), ".html") && !strings.Contains(a.Rel, "/") {
				entrada = a.Abs
				break
			}
		}
		if entrada != "" {
			c.problema(filepath.Base(entrada), 0, "aviso", "não tem index.html na raiz — usei "+filepath.Base(entrada)+" como página inicial", "renomeie a página principal pra index.html pra hospedar fácil")
		}
	}
	if entrada == "" {
		c.problema(filepath.Base(dir), 0, "erro", "nenhuma página .html na pasta", "o jogo web precisa de um index.html")
		c.finalizar("Pasta web sem página")
		return "web (HTML/JS)"
	}
	return c.v16gWeb(dir, entrada, arquivos)
}

func (c *v16gCtx) v16gWeb(dir, entrada string, arquivos []v16gArquivo) string {
	c.rel.EngineDetectada = "web (HTML/JS)"
	c.progresso(35, "Conferindo páginas, referências e sintaxe JS")
	relEntrada, _ := filepath.Rel(dir, entrada)
	relEntrada = filepath.ToSlash(relEntrada)

	// páginas HTML: referências locais + scripts inline
	var refsLocais []string
	paginas := 0
	for _, a := range arquivos {
		ext := strings.ToLower(filepath.Ext(a.Rel))
		if ext != ".html" && ext != ".htm" {
			continue
		}
		paginas++
		if paginas > 50 {
			break
		}
		html := v16gLerTexto(a.Abs, 2<<20)
		for _, m := range v16gReRefHTML.FindAllStringSubmatchIndex(html, -1) {
			ref := html[m[4]:m[5]]
			linha := v16gLinhaDe(html, m[0])
			if v16gRefExterna(ref) {
				continue
			}
			limpa := strings.Split(strings.Split(ref, "#")[0], "?")[0]
			if limpa == "" {
				continue
			}
			if decodificada, err := url.PathUnescape(limpa); err == nil {
				limpa = decodificada
			}
			alvo := filepath.Join(filepath.Dir(a.Abs), filepath.FromSlash(strings.TrimPrefix(limpa, "/")))
			if _, err := os.Stat(alvo); err != nil {
				severidade := "erro"
				if strings.EqualFold(html[m[2]:m[3]], "href") && strings.HasSuffix(strings.ToLower(limpa), ".html") {
					severidade = "aviso"
				}
				c.problema(a.Rel, linha, severidade,
					fmt.Sprintf("referência quebrada: %s=\"%s\" aponta pra arquivo que não existe", html[m[2]:m[3]], ref),
					"crie o arquivo, corrija o caminho ou tire a referência")
			} else if rel, err := filepath.Rel(dir, alvo); err == nil {
				refsLocais = append(refsLocais, filepath.ToSlash(rel))
			}
		}
		// scripts inline: sintaxe
		for i, m := range v16gReScriptInline.FindAllStringSubmatchIndex(html, -1) {
			atributos := html[m[2]:m[3]]
			if strings.Contains(strings.ToLower(atributos), "src=") {
				continue
			}
			codigo := html[m[4]:m[5]]
			if strings.TrimSpace(codigo) == "" {
				continue
			}
			linhaBase := v16gLinhaDe(html, m[4]) - 1
			c.v16gChecarJS(fmt.Sprintf("%s (script inline %d)", a.Rel, i+1), codigo, linhaBase)
		}
	}
	c.foi(fmt.Sprintf("%d página(s) HTML conferidas: referências locais (src/href) existem ou foram apontadas", paginas))

	// arquivos JS: sintaxe com node --check (só parse, não executa)
	jsContados := 0
	for _, a := range arquivos {
		ext := strings.ToLower(filepath.Ext(a.Rel))
		if ext != ".js" && ext != ".mjs" {
			continue
		}
		if strings.Contains(a.Rel, "node_modules/") {
			continue
		}
		jsContados++
		if jsContados > 100 {
			c.problema(a.Rel, 0, "aviso", "JS demais: parei a checagem de sintaxe nos 100 primeiros arquivos", "")
			break
		}
		c.v16gChecarJS(a.Rel, v16gLerTexto(a.Abs, 4<<20), 0)
	}
	if _, err := exec.LookPath("node"); err == nil {
		c.foi("sintaxe de todos os JS conferida com node --check (só leitura/parse, o código não rodou nessa etapa)")
	} else {
		c.foi("sintaxe JS conferida por balanceamento de chaves/parênteses (node não está instalado neste PC)")
		c.naoFoi("checagem completa de sintaxe JS: instale o Node pra o testador usar node --check")
	}

	// serve local temporário e busca a página + referências
	c.progresso(60, "Servindo o jogo local e abrindo a página")
	urlLocal, fechar, err := v16gServirLocal(dir)
	if err != nil {
		c.problema(relEntrada, 0, "aviso", "não consegui subir o servidor local de teste: "+err.Error(), "")
		c.naoFoi("a página não foi aberta num servidor local")
	} else {
		defer fechar()
		corpo, status, err := v16gBuscar(urlLocal + "/" + relEntrada)
		if err != nil || status != 200 {
			c.problema(relEntrada, 0, "erro", fmt.Sprintf("a página inicial não carregou no servidor local (status %d)", status), "confira se o index.html está na raiz do jogo")
		} else {
			c.foi(fmt.Sprintf("jogo servido localmente e página inicial respondeu HTTP 200 (%d bytes)", len(corpo)))
			if !strings.Contains(strings.ToLower(corpo), "<canvas") && !strings.Contains(strings.ToLower(corpo), "<script") {
				c.problema(relEntrada, 0, "aviso", "a página não tem <canvas> nem <script> — parece página parada, não jogo", "confira se mandou a página certa")
			}
			quebradas := 0
			for i, ref := range refsLocais {
				if i >= 50 {
					break
				}
				if _, status, err := v16gBuscar(urlLocal + "/" + ref); err != nil || status != 200 {
					quebradas++
				}
			}
			if quebradas == 0 && len(refsLocais) > 0 {
				c.foi("arquivos referenciados pela página também responderam no servidor local")
			}
		}
		// browser headless de verdade, se houver
		c.v16gWebHeadless(urlLocal+"/"+relEntrada, relEntrada)
	}
	if !c.rodou {
		c.naoFoi("não joguei: sem browser headless aqui, teclado/mouse/toque e o desenho na tela não foram simulados")
		c.passo("abra o index.html no navegador e jogue um pouco; instale Chrome/Chromium pra o /Game abrir o jogo sozinho")
	} else {
		c.naoFoi("entradas de verdade (teclado/mouse/toque) não foram simuladas — o jogo só abriu e rodou os primeiros segundos")
	}
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Jogo web com %d arquivo(s), entrada %s", len(arquivos), relEntrada))
	return "web (HTML/JS)"
}

func v16gRefExterna(ref string) bool {
	baixo := strings.ToLower(strings.TrimSpace(ref))
	return baixo == "" || strings.HasPrefix(baixo, "http://") || strings.HasPrefix(baixo, "https://") ||
		strings.HasPrefix(baixo, "//") || strings.HasPrefix(baixo, "data:") ||
		strings.HasPrefix(baixo, "#") || strings.HasPrefix(baixo, "mailto:") ||
		strings.HasPrefix(baixo, "javascript:") || strings.HasPrefix(baixo, "blob:")
}

// v16gChecarJS: node --check quando dá; senão balanceamento.
func (c *v16gCtx) v16gChecarJS(onde, codigo string, linhaBase int) {
	if node, err := exec.LookPath("node"); err == nil {
		tmp := filepath.Join(c.job.Pasta, "tmp")
		_ = os.MkdirAll(tmp, 0o700)
		arquivo := filepath.Join(tmp, "checagem-"+randomHex(4)+".js")
		if os.WriteFile(arquivo, []byte(codigo), 0o600) == nil {
			defer os.Remove(arquivo)
			saida, err := c.v16gRodar(5*time.Second, node, "--check", arquivo)
			if err != nil && (strings.Contains(saida, "import") || strings.Contains(saida, "export") || strings.Contains(saida, "await")) {
				// pode ser módulo ES: tenta como .mjs antes de acusar
				modulo := strings.TrimSuffix(arquivo, ".js") + ".mjs"
				if os.WriteFile(modulo, []byte(codigo), 0o600) == nil {
					defer os.Remove(modulo)
					saida2, err2 := c.v16gRodar(5*time.Second, node, "--check", modulo)
					if err2 == nil {
						return
					}
					saida = saida2
				}
			}
			if err != nil {
				linha := linhaBase + 1
				if m := regexp.MustCompile(`:(\d+)`).FindStringSubmatch(saida); m != nil {
					if n, e := strconv.Atoi(m[1]); e == nil {
						linha = linhaBase + n
					}
				}
				detalhe := ""
				for _, l := range strings.Split(saida, "\n") {
					if strings.Contains(l, "SyntaxError") {
						detalhe = strings.TrimSpace(l)
						break
					}
				}
				c.problema(onde, linha, "erro", "erro de sintaxe JS"+v16gDoisPontos(detalhe), "o navegador para de rodar esse script inteiro com erro de sintaxe — corrija essa linha")
				return
			}
			return
		}
	}
	limpo := v16gLimparCodigo(codigo, "c")
	if linha, msg := v16gBalanceamento(limpo); msg != "" {
		c.problema(onde, linhaBase+linha, "erro", "JS quebrado: "+msg, "confira chaves/parênteses nessa região")
	}
}

func v16gDoisPontos(s string) string {
	if s == "" {
		return ""
	}
	return ": " + s
}

func v16gServirLocal(dir string) (string, func(), error) {
	ouvinte, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	servidor := &http.Server{Handler: http.FileServer(http.Dir(dir))}
	go func() { _ = servidor.Serve(ouvinte) }()
	return "http://" + ouvinte.Addr().String(), func() { _ = servidor.Close() }, nil
}

func v16gBuscar(url string) (string, int, error) {
	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Get(url)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	corpo, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	return string(corpo), resp.StatusCode, nil
}

func v16gAcharChromium() string {
	for _, nome := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "chrome", "msedge"} {
		if caminho, err := exec.LookPath(nome); err == nil {
			return caminho
		}
	}
	var candidatos []string
	switch runtime.GOOS {
	case "windows":
		for _, base := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")} {
			if base == "" {
				continue
			}
			candidatos = append(candidatos,
				filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
				filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(base, "Chromium", "Application", "chrome.exe"))
		}
	case "darwin":
		candidatos = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
	}
	for _, candidato := range candidatos {
		if _, err := os.Stat(candidato); err == nil {
			return candidato
		}
	}
	return ""
}

// v16gWebHeadless abre o jogo num Chromium headless (rede externa
// bloqueada via proxy morto com bypass só pro localhost) e lê o DOM
// depois de rodar + erros de console.
func (c *v16gCtx) v16gWebHeadless(urlLocal, relEntrada string) {
	chrome := v16gAcharChromium()
	if chrome == "" {
		return
	}
	c.progresso(75, "Abrindo o jogo no navegador headless")
	perfil := filepath.Join(c.job.Pasta, "tmp", "perfil-chrome")
	_ = os.MkdirAll(perfil, 0o700)
	saida, err := c.v16gRodar(25*time.Second, chrome,
		"--headless=new", "--disable-gpu", "--no-first-run", "--disable-extensions",
		"--user-data-dir="+perfil,
		"--proxy-server=127.0.0.1:9", "--proxy-bypass-list=127.0.0.1",
		"--enable-logging=stderr", "--v=0",
		"--virtual-time-budget=6000", "--dump-dom", urlLocal)
	errosConsole := []string{}
	for _, linha := range strings.Split(saida, "\n") {
		if strings.Contains(linha, "CONSOLE") && (strings.Contains(linha, "Uncaught") ||
			strings.Contains(linha, "Error") || strings.Contains(linha, "error")) {
			errosConsole = append(errosConsole, strings.TrimSpace(linha))
		}
	}
	domOK := strings.Contains(strings.ToLower(saida), "<html") || strings.Contains(strings.ToLower(saida), "<body")
	if err != nil && !domOK {
		c.problema(relEntrada, 0, "aviso", "o navegador headless não conseguiu abrir o jogo ("+err.Error()+") — pode ser limitação do teste, não do jogo", "abra manualmente pra confirmar")
		return
	}
	c.rodou = true
	c.foi("jogo aberto de verdade num navegador headless (Chromium) por alguns segundos, com rede externa bloqueada")
	if len(errosConsole) > 0 {
		for _, e := range errosConsole {
			if len(e) > 300 {
				e = e[:300] + "…"
			}
			c.problema(relEntrada, 0, "erro", "erro no console ao abrir o jogo: "+e, "abra o jogo no navegador com F12 → Console pra ver a linha exata")
		}
	} else {
		c.foi("nenhum erro de console ao abrir o jogo no navegador headless")
	}
}

/* ---------------- Godot ---------------- */

func (c *v16gCtx) v16gGodot(dir string) string {
	c.rel.EngineDetectada = "Godot"
	c.progresso(35, "Conferindo projeto Godot (cena principal, referências, scripts)")
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	projeto := v16gLerTexto(filepath.Join(dir, "project.godot"), 1<<20)
	if projeto == "" {
		c.problema("project.godot", 0, "erro", "project.godot vazio ou ilegível", "abra o projeto no Godot e salve de novo")
	}
	nomeJogo := ""
	if m := regexp.MustCompile(`(?m)^config/name="([^"]*)"`).FindStringSubmatch(projeto); m != nil {
		nomeJogo = m[1]
	}
	cenaPrincipal := ""
	if m := regexp.MustCompile(`(?m)^run/main_scene="([^"]*)"`).FindStringSubmatch(projeto); m != nil {
		cenaPrincipal = m[1]
	}
	if cenaPrincipal == "" {
		c.problema("project.godot", 0, "aviso", "nenhuma cena principal definida (run/main_scene) — ao apertar Play o Godot pergunta qual cena rodar", "Project → Project Settings → Application → Run → Main Scene")
	} else if caminho, ok := v16gResParaCaminho(dir, cenaPrincipal); ok {
		if _, err := os.Stat(caminho); err != nil {
			c.problema("project.godot", 0, "erro",
				fmt.Sprintf("a cena principal %q não existe no projeto — o jogo não abre", cenaPrincipal),
				"crie a cena ou aponte run/main_scene pra cena certa")
		} else {
			c.foi("cena principal existe: " + cenaPrincipal)
		}
	}
	if nomeJogo != "" {
		c.foi("nome do jogo no project.godot: " + nomeJogo)
	}

	// referências res:// em cenas, recursos e scripts
	reRes := regexp.MustCompile(`res://[^"'\s\)]+`)
	referencias := 0
	for _, a := range arquivos {
		ext := strings.ToLower(filepath.Ext(a.Rel))
		if ext != ".tscn" && ext != ".tres" && ext != ".gd" && ext != ".godot" && ext != ".import" {
			continue
		}
		conteudo := v16gLerTexto(a.Abs, 2<<20)
		for _, loc := range reRes.FindAllStringIndex(conteudo, -1) {
			ref := conteudo[loc[0]:loc[1]]
			referencias++
			if caminho, ok := v16gResParaCaminho(dir, ref); ok {
				if _, err := os.Stat(caminho); err != nil {
					c.problema(a.Rel, v16gLinhaDe(conteudo, loc[0]), "erro",
						fmt.Sprintf("referência quebrada: %s não existe no projeto", ref),
						"restaure o arquivo ou corrija o caminho (renomear fora do Godot quebra res://)")
				}
			}
		}
		if ext == ".gd" {
			c.v16gChecarGDScript(a.Rel, conteudo)
		}
	}
	c.foi(fmt.Sprintf("%d referência(s) res:// conferidas em cenas/scripts", referencias))

	// roda de verdade se o Godot estiver instalado (numa cópia!)
	godot := ""
	for _, nome := range []string{"godot", "godot4", "Godot"} {
		if caminho, err := exec.LookPath(nome); err == nil {
			godot = caminho
			break
		}
	}
	if godot == "" {
		c.naoFoi("o Godot não está instalado neste PC (ou não está no PATH): o jogo não foi aberto nem jogado")
		c.passo("instale o Godot (godotengine.org) e deixe no PATH pra o /Game rodar a cena principal sozinho, ou aperte Play no editor")
	} else if cenaPrincipal != "" {
		c.progresso(65, "Rodando o jogo no Godot headless (cópia temporária)")
		copia := filepath.Join(c.job.Pasta, "godot-run")
		if err := v16gCopiarPasta(dir, copia, arquivos); err != nil {
			c.problema("project.godot", 0, "aviso", "não consegui copiar o projeto pra rodar isolado: "+err.Error(), "")
			c.naoFoi("o jogo não rodou no Godot por falha ao copiar o projeto")
		} else {
			saida, err := c.v16gRodar(40*time.Second, godot, "--headless", "--path", copia, "--quit-after", "90")
			errosGodot := 0
			for _, linha := range strings.Split(saida, "\n") {
				linha = strings.TrimSpace(linha)
				if strings.HasPrefix(linha, "SCRIPT ERROR") || strings.HasPrefix(linha, "ERROR:") {
					errosGodot++
					if errosGodot <= 10 {
						c.problema(cenaPrincipal, 0, "erro", "Godot ao rodar: "+studioTruncate(linha, 250), "abra no editor e rode com o painel Debugger aberto")
					}
				}
			}
			if err == nil && errosGodot == 0 {
				c.rodou = true
				c.foi("jogo rodou de verdade no Godot headless (cena principal, ~90 frames) sem erro")
			} else if errosGodot > 0 {
				c.rodou = true
				c.foi("jogo abriu no Godot headless, mas cuspiu erro(s) ao rodar")
			} else {
				c.problema(cenaPrincipal, 0, "aviso", "Godot headless não terminou limpo ("+err.Error()+") — pode ser o jogo esperando entrada ou limitação do teste", "rode no editor pra confirmar")
				c.naoFoi("a cena principal não completou a rodada headless")
			}
			c.naoFoi("entradas (teclado/mouse/controle) e o desenho na tela não foram testados — headless não mostra imagem")
		}
	}
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Projeto Godot com %d arquivo(s) e %d script(s) .gd", len(arquivos), c.rel.Estrutura.Scripts))
	return "Godot"
}

func v16gResParaCaminho(dir, ref string) (string, bool) {
	if !strings.HasPrefix(ref, "res://") {
		return "", false
	}
	resto := strings.TrimPrefix(ref, "res://")
	if resto == "" || strings.Contains(resto, "..") {
		return "", false
	}
	return filepath.Join(dir, filepath.FromSlash(resto)), true
}

func (c *v16gCtx) v16gChecarGDScript(onde, codigo string) {
	limpo := v16gLimparCodigo(codigo, "hash")
	if linha, msg := v16gBalanceamento(limpo); msg != "" {
		c.problema(onde, linha, "erro", "GDScript quebrado: "+msg, "confira parênteses/colchetes nessa região")
	}
	linhas := strings.Split(codigo, "\n")
	usaTab, usaEspaco := false, false
	for i, linha := range linhas {
		if strings.HasPrefix(linha, "\t") {
			usaTab = true
		}
		if strings.HasPrefix(linha, "    ") {
			usaEspaco = true
		}
		trim := strings.TrimSpace(linha)
		if strings.HasPrefix(trim, "func ") && strings.HasSuffix(trim, ":") {
			// corpo: próxima linha não-vazia precisa estar indentada
			indentFunc := len(linha) - len(strings.TrimLeft(linha, " \t"))
			temCorpo := false
			for j := i + 1; j < len(linhas); j++ {
				prox := linhas[j]
				if strings.TrimSpace(prox) == "" || strings.HasPrefix(strings.TrimSpace(prox), "#") {
					continue
				}
				indentProx := len(prox) - len(strings.TrimLeft(prox, " \t"))
				temCorpo = indentProx > indentFunc
				break
			}
			if !temCorpo {
				c.problema(onde, i+1, "erro", "função sem corpo: \""+studioTruncate(trim, 60)+"\" — GDScript exige pelo menos um pass indentado", "adicione o corpo da função ou um pass")
			}
		}
	}
	if usaTab && usaEspaco {
		c.problema(onde, 0, "aviso", "indentação mista (tabs e espaços no mesmo arquivo) — o Godot costuma reclamar de indentação inconsistente", "padronize pra tabs (padrão do editor)")
	}
}

func v16gCopiarPasta(origem, destino string, arquivos []v16gArquivo) error {
	var total int64
	for _, a := range arquivos {
		total += a.Tamanho
		if total > v16gMaxZipTotal {
			return fmt.Errorf("projeto maior que 500MB")
		}
		alvo := filepath.Join(destino, filepath.FromSlash(a.Rel))
		if err := os.MkdirAll(filepath.Dir(alvo), 0o700); err != nil {
			return err
		}
		entrada, err := os.Open(a.Abs)
		if err != nil {
			continue
		}
		saida, err := os.OpenFile(alvo, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			_ = entrada.Close()
			return err
		}
		_, err = io.Copy(saida, entrada)
		_ = saida.Close()
		_ = entrada.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

/* ---------------- Unity ---------------- */

func (c *v16gCtx) v16gUnity(dir string) string {
	c.rel.EngineDetectada = "Unity"
	c.progresso(35, "Conferindo projeto Unity (cenas, scripts C#, referências)")
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	c.naoFoi("o Unity não foi aberto aqui: o jogo não rodou, nada foi jogado (Play no editor é o teste de verdade)")
	c.passo("abra no Unity Hub e aperte Play; corrija o que o Console mostrar em vermelho")

	versao := v16gLerTexto(filepath.Join(dir, "ProjectSettings", "ProjectVersion.txt"), 4096)
	if m := regexp.MustCompile(`m_EditorVersion:\s*(\S+)`).FindStringSubmatch(versao); m != nil {
		c.foi("versão do editor do projeto: Unity " + m[1])
	}

	// cenas do build existem?
	buildSettings := v16gLerTexto(filepath.Join(dir, "ProjectSettings", "EditorBuildSettings.asset"), 1<<20)
	cenasBuild := regexp.MustCompile(`(?m)^\s*path:\s*(Assets/\S+)`).FindAllStringSubmatch(buildSettings, -1)
	if len(cenasBuild) == 0 {
		c.problema("ProjectSettings/EditorBuildSettings.asset", 0, "aviso", "nenhuma cena na lista de build — o jogo exportado pode abrir sem cena", "File → Build Settings → Add Open Scenes")
	}
	for _, m := range cenasBuild {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(m[1]))); err != nil {
			c.problema("ProjectSettings/EditorBuildSettings.asset", 0, "erro",
				"cena do build não existe: "+m[1], "restaure a cena ou tire ela do Build Settings")
		}
	}
	if len(cenasBuild) > 0 {
		c.foi(fmt.Sprintf("%d cena(s) do Build Settings conferidas", len(cenasBuild)))
	}

	// GUIDs conhecidos (.meta) × GUIDs citados em cenas/prefabs
	guids := map[string]bool{}
	reGUID := regexp.MustCompile(`(?m)^guid:\s*([0-9a-f]{32})`)
	for _, a := range arquivos {
		if strings.HasSuffix(a.Rel, ".meta") {
			if m := reGUID.FindStringSubmatch(v16gLerTexto(a.Abs, 8192)); m != nil {
				guids[m[1]] = true
			}
		}
	}
	reRefGUID := regexp.MustCompile(`guid:\s*([0-9a-f]{32})`)
	faltando := map[string]bool{}
	for _, a := range arquivos {
		ext := strings.ToLower(filepath.Ext(a.Rel))
		if ext == ".cs" {
			codigo := v16gLerTexto(a.Abs, 2<<20)
			limpo := v16gLimparCodigo(codigo, "c")
			if linha, msg := v16gBalanceamento(limpo); msg != "" {
				c.problema(a.Rel, linha, "erro", "C# quebrado: "+msg, "confira as chaves da classe/método nessa região")
			}
			continue
		}
		if ext != ".unity" && ext != ".prefab" && ext != ".asset" {
			continue
		}
		conteudo := v16gLerTexto(a.Abs, 4<<20)
		for _, m := range reRefGUID.FindAllStringSubmatch(conteudo, -1) {
			guid := m[1]
			// GUIDs de pacotes/built-in do Unity não têm .meta no projeto
			if !guids[guid] && !strings.HasPrefix(guid, "0000000000000000") {
				faltando[guid] = true
			}
		}
	}
	if len(faltando) > 0 {
		c.problema("Assets", 0, "aviso",
			fmt.Sprintf("%d referência(s) GUID em cenas/prefabs sem .meta correspondente no projeto — pode ser pacote do Unity ou asset apagado (script/modelo \"Missing\")", len(faltando)),
			"abra as cenas no editor e procure por \"Missing\" no Inspector")
	}
	c.foi(fmt.Sprintf("estrutura conferida: %d arquivo(s), %d script(s) C#, %d cena(s)/prefab(s)", len(arquivos), c.rel.Estrutura.Scripts, c.rel.Estrutura.Cenas))
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Projeto Unity com %d arquivo(s)", len(arquivos)))
	return "Unity (projeto)"
}

func (c *v16gCtx) v16gUnityBuild(dir string) string {
	c.rel.EngineDetectada = "Unity (build)"
	c.soInspecao = true
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	c.foi("pasta de build do Unity reconhecida (.exe + pasta *_Data)")
	c.naoFoi("o jogo NÃO foi executado — binário não roda no testador")
	c.naoFoi("gameplay e desempenho não foram testados")
	c.passo("rode o .exe no seu PC pra testar jogando; pra checagem de código, mande o projeto (Assets/ + ProjectSettings/)")
	for _, a := range arquivos {
		if strings.HasSuffix(a.Rel, ".exe") {
			if dica := v16gDicaEngine(v16gLerInicio(a.Abs, 1<<20)); dica != "" {
				c.foi("strings do executável sugerem: " + dica)
			}
		}
	}
	c.finalizar(fmt.Sprintf("Inspecionei a build Unity (%d arquivos) sem executar", len(arquivos)))
	return "Unity (build)"
}

/* ---------------- GameMaker ---------------- */

func (c *v16gCtx) v16gGameMaker(dir, yyp string) string {
	c.rel.EngineDetectada = "GameMaker"
	c.progresso(35, "Conferindo projeto GameMaker")
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	c.naoFoi("o GameMaker não foi aberto aqui: o jogo não rodou nem foi jogado")
	c.passo("abra o .yyp no GameMaker e aperte F5 (Run) pra testar jogando")

	conteudo := v16gLerTexto(yyp, 4<<20)
	// .yyp/.yy é JSON com vírgula sobrando — limpa pra parsear
	limpo := regexp.MustCompile(`,(\s*[}\]])`).ReplaceAllString(conteudo, "$1")
	var projeto map[string]any
	if err := json.Unmarshal([]byte(limpo), &projeto); err != nil {
		c.problema(filepath.Base(yyp), 0, "erro", "o arquivo do projeto (.yyp) não parseou: "+err.Error(), "abra no GameMaker e salve de novo")
	} else {
		c.foi("arquivo do projeto (.yyp) parseado")
		if recursos, ok := projeto["resources"].([]any); ok {
			faltando := 0
			for _, r := range recursos {
				recurso, _ := r.(map[string]any)
				id, _ := recurso["id"].(map[string]any)
				caminho, _ := id["path"].(string)
				if caminho == "" {
					continue
				}
				if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(caminho))); err != nil {
					faltando++
					if faltando <= 10 {
						c.problema(filepath.Base(yyp), 0, "erro", "recurso do projeto não existe: "+caminho, "restaure o arquivo ou remova o recurso no GameMaker")
					}
				}
			}
			c.foi(fmt.Sprintf("%d recurso(s) do projeto conferidos", len(recursos)))
		}
	}
	for _, a := range arquivos {
		if strings.ToLower(filepath.Ext(a.Rel)) != ".gml" {
			continue
		}
		codigo := v16gLerTexto(a.Abs, 1<<20)
		if linha, msg := v16gBalanceamento(v16gLimparCodigo(codigo, "c")); msg != "" {
			c.problema(a.Rel, linha, "erro", "GML quebrado: "+msg, "confira chaves/parênteses nessa região")
		}
	}
	c.foi(fmt.Sprintf("estrutura conferida: %d arquivo(s), %d script(s) .gml", len(arquivos), c.rel.Estrutura.Scripts))
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Projeto GameMaker com %d arquivo(s)", len(arquivos)))
	return "GameMaker"
}

/* ---------------- genérico ---------------- */

func (c *v16gCtx) v16gArquivoGenerico(caminho string) string {
	nome := filepath.Base(caminho)
	ext := strings.ToLower(filepath.Ext(nome))
	c.rel.EngineDetectada = "não reconhecida"
	c.soInspecao = true
	c.foi("inspeção básica: tamanho " + v16gTamanhoHumano(c.rel.Estrutura.TamanhoBytes) + ", extensão " + ext)
	c.naoFoi("formato não reconhecido pelo /Game: não foi aberto nem jogado")
	c.passo("mande o zip do projeto, o .rbxlx do Roblox, a pasta web com index.html, ou o projeto Godot/Unity/GameMaker")
	switch ext {
	case ".love":
		c.rel.EngineDetectada = "LÖVE"
		c.passo("arquivo .love é um zip: renomeie pra .zip e mande de novo pra checar o código Lua dentro")
	case ".pck":
		c.rel.EngineDetectada = "Godot (pacote .pck)"
	case ".jar":
		c.rel.EngineDetectada = "Java (.jar)"
	case ".swf":
		c.rel.EngineDetectada = "Flash (.swf, formato morto)"
		c.problema(nome, 0, "aviso", "Flash acabou em 2020: navegador nenhum abre .swf mais", "porte o jogo pra web (HTML/JS) ou outra engine")
	}
	if dica := v16gDicaEngine(v16gLerInicio(caminho, 1<<20)); dica != "" {
		c.rel.EngineDetectada = dica
		c.foi("strings do arquivo sugerem: " + dica)
	}
	c.finalizar("Arquivo inspecionado por fora")
	return "arquivo"
}

func (c *v16gCtx) v16gPastaGenerica(dir string) string {
	c.progresso(35, "Pasta sem engine conhecida: mapeando o código")
	arquivos := c.v16gColetar(dir)
	c.v16gPreencherEstrutura(arquivos)
	linguagens := map[string]string{".py": "Python", ".js": "JavaScript", ".ts": "TypeScript",
		".lua": "Lua", ".cpp": "C++", ".c": "C", ".java": "Java", ".go": "Go", ".rs": "Rust", ".cs": "C#"}
	contagem := map[string]int{}
	for _, a := range arquivos {
		if lang, ok := linguagens[strings.ToLower(filepath.Ext(a.Rel))]; ok {
			contagem[lang]++
		}
	}
	principal, maior := "", 0
	for lang, n := range contagem {
		if n > maior {
			principal, maior = lang, n
		}
	}
	if principal != "" {
		c.rel.EngineDetectada = "código " + principal + " (sem engine detectada)"
		c.foi(fmt.Sprintf("linguagem principal: %s (%d arquivo(s))", principal, maior))
	} else {
		c.rel.EngineDetectada = "pasta genérica"
	}
	// checagens de sintaxe seguras (só parse) por linguagem
	checados := 0
	for _, a := range arquivos {
		if checados >= 100 {
			break
		}
		ext := strings.ToLower(filepath.Ext(a.Rel))
		switch ext {
		case ".js", ".mjs":
			if strings.Contains(a.Rel, "node_modules/") {
				continue
			}
			checados++
			c.v16gChecarJS(a.Rel, v16gLerTexto(a.Abs, 2<<20), 0)
		case ".py":
			checados++
			c.v16gChecarPython(a)
		case ".lua":
			checados++
			codigo := v16gLerTexto(a.Abs, 1<<20)
			if linha, msg := v16gBalanceamento(v16gLimparCodigo(codigo, "lua")); msg != "" {
				c.problema(a.Rel, linha, "erro", "Lua quebrado: "+msg, "confira parênteses/chaves")
			}
			if linha, msg := v16gBlocosLuau(v16gLimparCodigo(codigo, "lua")); msg != "" {
				c.problema(a.Rel, linha, "erro", "Lua quebrado: "+msg, "cada function/if/for/while/do precisa de end")
			}
		case ".cs", ".cpp", ".c", ".h", ".java", ".go", ".rs":
			checados++
			codigo := v16gLerTexto(a.Abs, 1<<20)
			if linha, msg := v16gBalanceamento(v16gLimparCodigo(codigo, "c")); msg != "" {
				c.problema(a.Rel, linha, "erro", "código quebrado: "+msg, "confira as chaves nessa região")
			}
		}
	}
	if checados > 0 {
		c.foi(fmt.Sprintf("sintaxe básica conferida em %d arquivo(s) de código (só leitura/parse)", checados))
	}
	// ponto de entrada óbvio?
	entrada := ""
	for _, nome := range []string{"main.py", "main.lua", "main.js", "index.js", "main.go", "main.cpp", "package.json"} {
		if _, err := os.Stat(filepath.Join(dir, nome)); err == nil {
			entrada = nome
			break
		}
	}
	if entrada != "" {
		c.foi("ponto de entrada provável: " + entrada)
	} else if principal != "" {
		c.problema(filepath.Base(dir), 0, "aviso", "não achei ponto de entrada óbvio (main.py/main.lua/index.js...)", "confira se mandou a pasta raiz do jogo")
	}
	c.naoFoi("código genérico não é executado pelo /Game (rodar código qualquer sem isolamento seria inseguro): nada foi jogado")
	c.naoFoi("testes do projeto (npm test, pytest...) não foram rodados pelo mesmo motivo")
	c.passo("rode o jogo do seu jeito pra testar jogando; se for web/Godot/Roblox/Unity, mande no formato da engine pra checagem completa")
	c.progresso(90, "Fechando o relatório")
	c.finalizar(fmt.Sprintf("Pasta com %d arquivo(s) analisada estaticamente", len(arquivos)))
	return "pasta de código"
}

// v16gChecarPython usa compile() do próprio Python — parse puro,
// sem executar o jogo e sem gravar __pycache__ na pasta do usuário.
func (c *v16gCtx) v16gChecarPython(a v16gArquivo) {
	python := ""
	for _, nome := range []string{"python3", "python"} {
		if caminho, err := exec.LookPath(nome); err == nil {
			python = caminho
			break
		}
	}
	if python == "" {
		codigo := v16gLerTexto(a.Abs, 1<<20)
		if linha, msg := v16gBalanceamento(v16gLimparCodigo(codigo, "hash")); msg != "" {
			c.problema(a.Rel, linha, "erro", "Python quebrado: "+msg, "confira parênteses/colchetes")
		}
		return
	}
	script := "import sys; compile(open(sys.argv[1], encoding='utf-8', errors='replace').read(), sys.argv[1], 'exec')"
	saida, err := c.v16gRodar(5*time.Second, python, "-c", script, a.Abs)
	if err != nil {
		linha := 0
		if m := regexp.MustCompile(`line (\d+)`).FindStringSubmatch(saida); m != nil {
			linha, _ = strconv.Atoi(m[1])
		}
		detalhe := ""
		for _, l := range strings.Split(saida, "\n") {
			if strings.Contains(l, "Error") {
				detalhe = strings.TrimSpace(l)
			}
		}
		c.problema(a.Rel, linha, "erro", "erro de sintaxe Python"+v16gDoisPontos(detalhe), "corrija essa linha — o jogo nem abre com SyntaxError")
	}
}
