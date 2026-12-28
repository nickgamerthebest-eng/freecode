package main

/* v1.7 Code review de diff: lê o diff (git do projeto ou colado),
   aponta achados com arquivo:linha. Checagem local declarada
   (segredo, TODO, console.log/print de depuração, erro ignorado,
   arquivo/linha gigante, teste faltando) + revisão por IA free
   quando responde. Nunca inventa linha: só linhas do diff. */

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type v17Achado struct {
	Arquivo   string `json:"arquivo"`
	Linha     int    `json:"linha"`
	Gravidade string `json:"gravidade"` // alta|media|baixa
	Titulo    string `json:"titulo"`
	Detalhe   string `json:"detalhe"`
	Fonte     string `json:"fonte"` // local|ia
}

var (
	v17DiffFileRe = regexp.MustCompile(`^\+\+\+ b/(.+)$`)
	v17DiffHunkRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)
	v17SegredoRe  = regexp.MustCompile(`(?i)(api[_-]?key|secret|senha|password|token)\s*[:=]\s*["'][^"']{8,}["']`)
	v17ErroIgnRe  = regexp.MustCompile(`(_\s*=|catch\s*(\([^)]*\))?\s*\{\s*\}|except\s*:\s*pass)`)
)

// v17ReviewLocal analisa o diff linha a linha (só linhas adicionadas).
func v17ReviewLocal(diff string) ([]v17Achado, int, int) {
	achados := []v17Achado{}
	arquivo := ""
	linhaNova := 0
	arquivos := map[string]bool{}
	linhasAdd := 0
	temTeste := false
	temCodigo := false
	for _, linha := range strings.Split(diff, "\n") {
		if m := v17DiffFileRe.FindStringSubmatch(linha); m != nil {
			arquivo = strings.TrimSpace(m[1])
			arquivos[arquivo] = true
			if strings.Contains(arquivo, "_test.") || strings.Contains(arquivo, ".test.") ||
				strings.Contains(arquivo, "test_") || strings.Contains(arquivo, "/tests/") {
				temTeste = true
			} else if arquivo != "/dev/null" {
				temCodigo = true
			}
			continue
		}
		if m := v17DiffHunkRe.FindStringSubmatch(linha); m != nil {
			linhaNova, _ = strconv.Atoi(m[1])
			continue
		}
		if strings.HasPrefix(linha, "+") && !strings.HasPrefix(linha, "+++") {
			linhasAdd++
			conteudo := linha[1:]
			add := func(grav, titulo, detalhe string) {
				achados = append(achados, v17Achado{Arquivo: arquivo, Linha: linhaNova,
					Gravidade: grav, Titulo: titulo, Detalhe: detalhe, Fonte: "local"})
			}
			if v17SegredoRe.MatchString(conteudo) {
				add("alta", "Possível segredo no código",
					"Chave/senha/token escrito direto no arquivo. Tire daqui, use Configurações → API Keys/cofre e troque o segredo se ele já foi compartilhado.")
			}
			if strings.Contains(conteudo, "TODO") || strings.Contains(conteudo, "FIXME") {
				add("baixa", "TODO/FIXME novo", "Ficou um lembrete no código: resolva ou transforme em tarefa pra não esquecer.")
			}
			if strings.Contains(conteudo, "console.log(") || strings.Contains(conteudo, "fmt.Println(") && strings.Contains(arquivo, "_test") == false && strings.Contains(conteudo, "debug") {
				add("baixa", "Log de depuração", "console.log/print de depuração pode poluir a saída em produção.")
			}
			if v17ErroIgnRe.MatchString(conteudo) {
				add("media", "Erro ignorado", "Erro engolido sem tratar pode esconder bug. Trate ou registre o erro.")
			}
			if len(conteudo) > 220 {
				add("baixa", "Linha muito longa", fmt.Sprintf("Linha com %d caracteres fica difícil de ler/revisar.", len(conteudo)))
			}
			linhaNova++
		} else if strings.HasPrefix(linha, "-") && !strings.HasPrefix(linha, "---") {
			// linha removida não avança a numeração nova
		} else if arquivo != "" {
			linhaNova++
		}
	}
	if temCodigo && !temTeste && linhasAdd > 40 {
		achados = append(achados, v17Achado{Arquivo: "(diff inteiro)", Linha: 0,
			Gravidade: "media", Titulo: "Sem teste no diff",
			Detalhe: fmt.Sprintf("%d linhas novas de código sem arquivo de teste junto. Rode/adicione um teste do caminho principal.", linhasAdd),
			Fonte:   "local"})
	}
	return achados, len(arquivos), linhasAdd
}

var v17ReviewComIA = func(cfg *Config, diff string) (string, string) {
	if cfg == nil || fabSemIA() {
		return "", ""
	}
	prompt := "Você é o revisor de código do FreeCode. Revise o diff abaixo e liste achados em português, cada um no formato \"arquivo:linha — [alta|média|baixa] título: detalhe curto\". Só aponte o que está no diff, não invente linha nem arquivo. Se estiver bom, diga o que conferiu. Termine com um veredito curto.\n\n" +
		studioTruncate(diff, 24000)
	cands := providerCandidates(cfg)
	if len(cands) > 3 {
		cands = cands[:3]
	}
	for _, cand := range cands {
		txt, err := fabChamarModelo(cand, prompt)
		if err == nil && len(strings.Fields(txt)) >= 20 {
			return strings.TrimSpace(txt), "IA do FreeCode (" + presetByID(cand.ID).Name + " · " + cand.PC.Model + ")"
		}
	}
	return "", ""
}

func v17GitDiff(projeto string) (string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := hiddenCmdContext(ctx, "git", "-C", projeto, "diff", "HEAD")
	out, err := cmd.CombinedOutput()
	if err != nil {
		// sem commit ainda: diff contra a árvore vazia / staged
		cmd2 := hiddenCmdContext(ctx, "git", "-C", projeto, "diff", "--cached")
		out2, err2 := cmd2.CombinedOutput()
		if err2 != nil {
			return "", "não consegui ler o diff do git aqui (" + strings.TrimSpace(string(out)) +
				"). Cole o diff na caixa ou confira se a pasta é um repositório git."
		}
		out = out2
	}
	return string(out), ""
}

func registerV17ReviewRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v17/review", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Diff    string `json:"diff"` // vazio = git diff do projeto
			ComIA   bool   `json:"comIA"`
			Offline bool   `json:"offline"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		diff := in.Diff
		fonteDiff := "diff colado por você"
		if strings.TrimSpace(diff) == "" {
			var motivo string
			diff, motivo = v17GitDiff(s.cfg.projectDir())
			fonteDiff = "git diff HEAD de " + s.cfg.projectDir()
			if motivo != "" {
				studioWriteError(w, 400, motivo)
				return
			}
			if strings.TrimSpace(diff) == "" {
				writeJSON(w, map[string]any{"ok": true, "achados": []v17Achado{},
					"arquivos": 0, "linhas": 0, "fonteDiff": fonteDiff,
					"aviso": "Diff vazio: nada alterado em relação ao último commit."})
				return
			}
		}
		achados, nArquivos, nLinhas := v17ReviewLocal(diff)
		iaTexto, iaFonte := "", ""
		if in.ComIA && !in.Offline {
			iaTexto, iaFonte = v17ReviewComIA(s.cfg, diff)
		}
		aviso := "Checagem local declarada (regras do FreeCode sobre as linhas novas)."
		if in.ComIA && iaTexto == "" {
			aviso += " A IA free não respondeu agora, então a revisão ficou só na checagem local."
		}
		writeJSON(w, map[string]any{"ok": true, "achados": achados,
			"arquivos": nArquivos, "linhas": nLinhas, "fonteDiff": fonteDiff,
			"iaTexto": iaTexto, "iaFonte": iaFonte, "aviso": aviso,
			"diffResumo": studioTruncate(diff, 3000)})
	})
}
