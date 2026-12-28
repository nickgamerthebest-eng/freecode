package main

/* v1.6.0-beta — Pesquisa profunda (escolha 2 do Nick).
   Pergunta → plano de buscas → busca web várias fontes (webtools.go,
   sem chave, com reserva Wikipédia/DDG) → lê páginas (SSRF protegido)
   → relatório com fontes citadas, salvo no projeto em pesquisas/.
   Progresso ao vivo, cancelar, profundidade rápido/normal/profundo.
   Sem fonte = declara que não achou, nunca inventa. Síntese pela IA
   do FreeCode (Infinity/free) quando responde; senão relatório
   extrativo com os trechos e links — fonte sempre declarada. */

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type v16Fonte struct {
	Titulo string `json:"titulo"`
	URL    string `json:"url"`
	Trecho string `json:"trecho,omitempty"`
}

type v16Pesquisador struct {
	Nome      string   `json:"nome"`
	Status    string   `json:"status"` // buscando|lendo|pronto
	Consultas []string `json:"consultas,omitempty"`
	Fontes    int      `json:"fontes"`
}

type v16PesquisaJob struct {
	ID           string     `json:"id"`
	Pergunta     string     `json:"pergunta"`
	Profundidade string     `json:"profundidade"`
	Status       string     `json:"status"` // na fila|pesquisando|pronto|erro|cancelado
	Progresso    int        `json:"progresso"`
	Etapa        string     `json:"etapa"`
	CriadoEm     int64      `json:"criadoEm"`
	Relatorio    string     `json:"relatorio,omitempty"`
	Fontes       []v16Fonte `json:"fontes,omitempty"`
	Arquivo      string     `json:"arquivo,omitempty"`
	Erro         string     `json:"erro,omitempty"`
	// v1.7 Pesquisa 2.0: pesquisadores paralelos + divergências.
	Pesquisadores []v16Pesquisador `json:"pesquisadores,omitempty"`
	Divergencias  []string         `json:"divergencias,omitempty"`
}

type v16PesquisaStore struct {
	Jobs []v16PesquisaJob `json:"jobs,omitempty"`
}

var (
	v16PesquisaMu      sync.Mutex
	v16PesquisaCancels = map[string]context.CancelFunc{}
	// Injetáveis em teste.
	v16SearchFunc = webSearchResults
	v16FetchFunc  = webFetch
	v16SynthFunc  = v16SintetizarComIA
)

func v16PesquisaPath() string { return filepath.Join(homeDir(), "pesquisa-jobs.json") }

func v16PesquisaLoad() v16PesquisaStore {
	var st v16PesquisaStore
	studioReadJSON(v16PesquisaPath(), &st)
	return st
}

func v16PesquisaSave(st v16PesquisaStore) {
	if len(st.Jobs) > 50 {
		st.Jobs = st.Jobs[len(st.Jobs)-50:]
	}
	_ = studioWriteJSON(v16PesquisaPath(), st)
}

func v16PesquisaUpdate(id string, fn func(*v16PesquisaJob)) {
	v16PesquisaMu.Lock()
	defer v16PesquisaMu.Unlock()
	st := v16PesquisaLoad()
	for i := range st.Jobs {
		if st.Jobs[i].ID == id {
			fn(&st.Jobs[i])
		}
	}
	v16PesquisaSave(st)
}

func v16PesquisaGet(id string) (v16PesquisaJob, bool) {
	v16PesquisaMu.Lock()
	defer v16PesquisaMu.Unlock()
	for _, j := range v16PesquisaLoad().Jobs {
		if j.ID == id {
			return j, true
		}
	}
	return v16PesquisaJob{}, false
}

// v16PlanoPesquisa: consultas derivadas da pergunta por profundidade.
func v16PlanoPesquisa(pergunta, profundidade string) (consultas []string, maxFontes int) {
	p := strings.TrimSpace(pergunta)
	switch profundidade {
	case "rapido":
		return []string{p, p + " resumo", p + " exemplos"}, 5
	case "profundo":
		return []string{p, p + " como funciona", p + " vantagens e desvantagens",
			p + " documentação oficial", p + " exemplos", p + " problemas comuns",
			p + " notícias recentes", p + " comparação alternativas",
			p + " preço limites", p + " opiniões críticas"}, 16
	default: // normal
		return []string{p, p + " como funciona", p + " exemplos", p + " documentação",
			p + " vantagens e desvantagens", p + " problemas comuns"}, 10
	}
}

func v16SintetizarComIA(cfg *Config, pergunta string, fontes []v16Fonte) (string, string) {
	if cfg == nil || fabSemIA() || len(fontes) == 0 {
		return "", ""
	}
	var b strings.Builder
	b.WriteString("Você é o agente de Pesquisa profunda do FreeCode. Responda em português, em markdown, SOMENTE com base nas fontes abaixo. Cite cada afirmação importante como link markdown clicável no formato [n](url da fonte). Se duas fontes discordarem (número, data ou conclusão diferente), mostre a discordância numa seção ## Fontes que discordam, citando as duas — não escolha uma calado. Se as fontes não responderem algo, diga que não foi confirmado. Não invente link nem fato.\n\nPergunta: " + pergunta + "\n\nFontes:\n")
	for i, f := range fontes {
		b.WriteString(fmt.Sprintf("\n[%d] %s\n%s\n%s\n", i+1, f.Titulo, f.URL, studioTruncate(f.Trecho, 1800)))
	}
	b.WriteString("\nEstrutura: ## Resposta curta, ## O que as fontes dizem, ## Fontes que discordam (só se houver), ## Limites do que não foi confirmado, ## Fontes (lista com links clicáveis).")
	cands := providerCandidates(cfg)
	if len(cands) > 4 {
		cands = cands[:4]
	}
	for _, cand := range cands {
		txt, err := fabChamarModelo(cand, b.String())
		if err == nil && len(strings.Fields(txt)) >= 40 && strings.Contains(txt, "http") {
			return txt, "IA do FreeCode (" + presetByID(cand.ID).Name + " · " + cand.PC.Model + ") sintetizando as fontes lidas"
		}
	}
	return "", ""
}

func v16RelatorioExtrativo(pergunta string, fontes []v16Fonte, notas []string) string {
	var b strings.Builder
	b.WriteString("# Pesquisa: " + pergunta + "\n\n")
	if len(fontes) == 0 {
		b.WriteString("Não achei fontes na web pra essa pergunta agora (busca sem resultados ou bloqueada). Não vou inventar resposta — tente reformular ou pesquisar de novo mais tarde.\n")
	} else {
		b.WriteString("A IA de síntese não respondeu (limite free ou sem provedor), então aqui vai o relatório extrativo: o que cada fonte diz, com link pra você conferir.\n\n## O que as fontes dizem\n")
		for i, f := range fontes {
			b.WriteString(fmt.Sprintf("\n### [%d](%s) %s\n%s\n\n%s\n", i+1, f.URL, f.Titulo, f.URL, studioTruncate(f.Trecho, 1200)))
		}
		b.WriteString("\n## Fontes\n")
		for _, f := range fontes {
			b.WriteString(fmt.Sprintf("- [%s](%s)\n", f.Titulo, f.URL))
		}
	}
	for _, n := range notas {
		b.WriteString("\n> " + n + "\n")
	}
	return b.String()
}

func v16Slug(s string) string {
	s = studioNormalize(s)
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
		if b.Len() >= 60 {
			break
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "pesquisa"
	}
	return out
}

func v16RodarPesquisa(ctx context.Context, cfg *Config, job v16PesquisaJob) {
	set := func(status string, progresso int, etapa string) {
		v16PesquisaUpdate(job.ID, func(j *v16PesquisaJob) {
			j.Status, j.Progresso, j.Etapa = status, progresso, etapa
		})
	}
	consultas, maxFontes := v16PlanoPesquisa(job.Pergunta, job.Profundidade)
	set("pesquisando", 5, fmt.Sprintf("Plano: %d busca(s), até %d fontes", len(consultas), maxFontes))

	// v1.7 Pesquisa 2.0: pesquisadores paralelos, mais fontes.
	fontes, notas, pesquisadores := v17PesquisaParalela(
		func() bool { return ctx.Err() != nil }, consultas, maxFontes,
		func(pct int, etapa string, pesq []v16Pesquisador) {
			v16PesquisaUpdate(job.ID, func(j *v16PesquisaJob) {
				j.Status, j.Progresso, j.Etapa = "pesquisando", pct, etapa
				j.Pesquisadores = pesq
			})
		})
	if ctx.Err() != nil {
		set("cancelado", 0, "Cancelado por você")
		return
	}
	divergencias := v17CompararFontes(fontes)

	set("pesquisando", 90, "Montando relatório com fontes citadas")
	relatorio, fonteSintese := "", ""
	if len(fontes) > 0 {
		relatorio, fonteSintese = v16SynthFunc(cfg, job.Pergunta, fontes)
	}
	if relatorio == "" {
		relatorio = v16RelatorioExtrativo(job.Pergunta, fontes, notas)
		if len(divergencias) > 0 && len(fontes) > 0 {
			relatorio += "\n## Fontes que discordam\n"
			for _, d := range divergencias {
				relatorio += "- " + d + "\n"
			}
		}
	} else {
		relatorio = "# Pesquisa: " + job.Pergunta + "\n\n" + relatorio +
			"\n\n---\nSíntese: " + fonteSintese + ". Confira nos links antes de confiar.\n"
		for _, n := range notas {
			relatorio += "\n> " + n + "\n"
		}
	}

	// Salva no projeto (pedido explícito da pesquisa) em pesquisas/.
	arquivo := ""
	if cfg != nil {
		dir := filepath.Join(cfg.projectDir(), "pesquisas")
		if err := os.MkdirAll(dir, 0o755); err == nil {
			nome := time.Now().Format("2006-01-02") + "-" + v16Slug(job.Pergunta) + ".md"
			path := filepath.Join(dir, nome)
			if err := os.WriteFile(path, []byte(relatorio), 0o644); err == nil {
				arquivo = path
			}
		}
	}
	v16PesquisaUpdate(job.ID, func(j *v16PesquisaJob) {
		j.Status, j.Progresso = "pronto", 100
		j.Etapa = fmt.Sprintf("Pronto: %d fonte(s) citada(s)", len(fontes))
		j.Relatorio, j.Fontes, j.Arquivo = relatorio, fontes, arquivo
		j.Pesquisadores, j.Divergencias = pesquisadores, divergencias
	})
}

func registerV16PesquisaRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v16/pesquisa", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Pergunta     string `json:"pergunta"`
			Profundidade string `json:"profundidade"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		pergunta := strings.TrimSpace(in.Pergunta)
		if pergunta == "" {
			studioWriteError(w, 400, "Escreva a pergunta da pesquisa.")
			return
		}
		prof := in.Profundidade
		if prof != "rapido" && prof != "profundo" {
			prof = "normal"
		}
		job := v16PesquisaJob{ID: studioNewID("pesq"), Pergunta: pergunta, Profundidade: prof,
			Status: "na fila", Etapa: "Na fila", CriadoEm: time.Now().Unix()}
		v16PesquisaMu.Lock()
		st := v16PesquisaLoad()
		st.Jobs = append(st.Jobs, job)
		v16PesquisaSave(st)
		v16PesquisaMu.Unlock()
		ctx, cancel := context.WithCancel(context.Background())
		v16PesquisaMu.Lock()
		v16PesquisaCancels[job.ID] = cancel
		v16PesquisaMu.Unlock()
		go func() {
			defer func() {
				v16PesquisaMu.Lock()
				delete(v16PesquisaCancels, job.ID)
				v16PesquisaMu.Unlock()
			}()
			v16RodarPesquisa(ctx, s.cfg, job)
		}()
		writeJSON(w, map[string]any{"ok": true, "id": job.ID, "job": job})
	})

	mux.HandleFunc("GET /api/v16/pesquisa/jobs", func(w http.ResponseWriter, r *http.Request) {
		v16PesquisaMu.Lock()
		jobs := append([]v16PesquisaJob(nil), v16PesquisaLoad().Jobs...)
		v16PesquisaMu.Unlock()
		sort.Slice(jobs, func(a, b int) bool { return jobs[a].CriadoEm > jobs[b].CriadoEm })
		for i := range jobs {
			jobs[i].Relatorio = "" // lista leve; detalhe no /job
		}
		if jobs == nil {
			jobs = []v16PesquisaJob{}
		}
		writeJSON(w, map[string]any{"ok": true, "jobs": jobs})
	})

	mux.HandleFunc("GET /api/v16/pesquisa/job", func(w http.ResponseWriter, r *http.Request) {
		job, ok := v16PesquisaGet(r.URL.Query().Get("id"))
		if !ok {
			studioWriteError(w, 404, "Pesquisa não encontrada.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "job": job})
	})

	mux.HandleFunc("POST /api/v16/pesquisa/cancelar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		v16PesquisaMu.Lock()
		cancel := v16PesquisaCancels[in.ID]
		v16PesquisaMu.Unlock()
		if cancel != nil {
			cancel()
		}
		v16PesquisaUpdate(in.ID, func(j *v16PesquisaJob) {
			if j.Status == "na fila" || j.Status == "pesquisando" {
				j.Status, j.Etapa = "cancelado", "Cancelado por você"
			}
		})
		writeJSON(w, map[string]any{"ok": true})
	})
}
