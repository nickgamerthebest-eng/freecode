package main

/* v1.7 Prompt Enhancer: ideia simples vira prompt completo
   (objetivo, contexto do projeto, requisitos, restrições, formato
   de saída, critérios de pronto). Níveis rápido/detalhado. Tenta a
   IA do FreeCode (Infinity/free); se não responder, template
   offline declarado — nunca finge que foi IA. O usuário edita e
   aprova antes de enviar (a UI mostra antes/depois). Também vale
   na Fábrica de Shorts (contexto "fabrica"). */

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// v17ContextoProjeto: resumo curto e real do projeto pra ancorar o prompt.
func v17ContextoProjeto(cfg *Config) string {
	proj := cfg.projectDir()
	files := listProjectFiles(proj, "")
	nomes := []string{}
	for _, f := range files {
		if !f.Dir {
			nomes = append(nomes, f.Path)
		}
		if len(nomes) >= 25 {
			break
		}
	}
	regras, _ := projectRules(proj)
	var b strings.Builder
	b.WriteString("Pasta do projeto: " + proj + "\n")
	if len(regras) > 0 {
		b.WriteString("Regras do projeto ativas: " + strings.Join(regras, ", ") + " (ler e seguir).\n")
	}
	if len(nomes) > 0 {
		b.WriteString(fmt.Sprintf("Arquivos do projeto (%d no total, primeiros): %s\n",
			len(files), strings.Join(nomes, ", ")))
	} else {
		b.WriteString("Projeto ainda sem arquivos listados.\n")
	}
	if data, err := os.ReadFile(filepath.Join(proj, "README.md")); err == nil {
		b.WriteString("Começo do README: " + studioTruncate(strings.TrimSpace(string(data)), 400) + "\n")
	}
	return b.String()
}

// v17PromptTemplateOffline: monta o prompt completo sem IA (declarado).
func v17PromptTemplateOffline(ideia, nivel, contexto, ctxProjeto string) string {
	ideia = strings.TrimSpace(ideia)
	var b strings.Builder
	if contexto == "fabrica" {
		b.WriteString("## Objetivo\nCriar um Short a partir desta ideia: " + ideia + "\n\n")
		b.WriteString("## Contexto\nShort vertical 9:16 pra YouTube, em português simples, com gancho nos 2 primeiros segundos e final que prende (pergunta ou reviravolta). Sem inventar fato como se fosse verdade.\n\n")
		b.WriteString("## Requisitos\n- Título curto e chamativo (com emoji pode, é título de vídeo)\n- Roteiro falado de 35 a 55 segundos, frases curtas\n- Cenas visuais diferentes ao longo do vídeo (não um cenário só)\n- Legendas palavra por palavra acompanhando a voz\n")
		if nivel == "detalhado" {
			b.WriteString("- Descrição com 2-3 linhas e chamada pra se inscrever/compartilhar (sem pedir comentário)\n- 5 a 8 tags relacionadas ao tema\n- Indicar onde entra música e efeitos sonoros (volume abaixo da voz)\n")
		}
		b.WriteString("\n## Restrições\n- Nada de conteúdo perigoso, ilegal ou que engane o público\n- Se usar fato real, dizer a fonte; se for história inventada, deixar claro que é historinha\n\n")
		b.WriteString("## Formato de saída\nTítulo, roteiro completo, lista de cenas na ordem, descrição e tags — cada parte com seu título.\n\n")
		b.WriteString("## Critérios de pronto\n- [ ] Gancho forte nos 2 primeiros segundos\n- [ ] Roteiro cabe em 35-55s falado\n- [ ] Final prende (pergunta/reviravolta)\n- [ ] Título, descrição e tags prontos pra postar\n")
		return b.String()
	}
	b.WriteString("## Objetivo\n" + ideia + "\n\n")
	b.WriteString("## Contexto do projeto\n" + ctxProjeto + "\n")
	b.WriteString("## Requisitos\n")
	b.WriteString("- Fazer exatamente o objetivo acima, completo e funcionando, sem deixar pela metade\n")
	b.WriteString("- Seguir o estilo e os padrões que o projeto já usa (ler os arquivos relacionados antes de editar)\n")
	b.WriteString("- Tratar erros e casos vazios/limite sem quebrar\n")
	if nivel == "detalhado" {
		b.WriteString("- Explicar em português simples o que foi feito e por quê, arquivo por arquivo\n")
		b.WriteString("- Testar o caminho principal e mostrar a evidência (saída do teste/comando)\n")
		b.WriteString("- Se algo não der pra fazer, dizer o limite com honestidade em vez de fingir\n")
	}
	b.WriteString("\n## Restrições\n")
	b.WriteString("- Não apagar nem sobrescrever trabalho existente sem necessidade; mostrar diff antes de aplicar\n")
	b.WriteString("- Escritas e comandos só com a minha aprovação\n")
	b.WriteString("- Não inventar arquivo, API ou resultado: ler/conferir antes de afirmar\n")
	if nivel == "detalhado" {
		b.WriteString("- Não guardar chave/senha em arquivo nem mostrar segredo na tela\n")
		b.WriteString("- Manter a interface preto/branco/cinza com ícones SVG (sem emoji na interface), se mexer em tela\n")
	}
	b.WriteString("\n## Formato de saída\n")
	b.WriteString("Resumo curto do que mudou (arquivos), como testar e o que ficou pendente — em português simples.\n\n")
	b.WriteString("## Critérios de pronto\n")
	b.WriteString("- [ ] Objetivo funcionando de ponta a ponta\n")
	b.WriteString("- [ ] Testado com evidência mostrada\n")
	b.WriteString("- [ ] Nada que já funcionava quebrou\n")
	if nivel == "detalhado" {
		b.WriteString("- [ ] Limites e pendências declarados com honestidade\n")
	}
	return b.String()
}

// v17MelhorarComIA tenta a fila Infinity/free; devolve ("","") se falhar.
var v17MelhorarComIA = func(cfg *Config, ideia, nivel, contexto, ctxProjeto string) (string, string) {
	if cfg == nil || fabSemIA() {
		return "", ""
	}
	detalhe := "rápido e direto, mas completo"
	if nivel == "detalhado" {
		detalhe = "detalhado, com subitens onde ajudar"
	}
	extra := ""
	if contexto == "fabrica" {
		extra = " O prompt é pra Fábrica de Shorts: Short vertical 9:16, gancho nos 2 primeiros segundos, roteiro de 35-55s, cenas variadas, título/descrição/tags."
	}
	prompt := "Você é o Prompt Enhancer do FreeCode. Transforme a ideia simples abaixo num prompt completo e claro, em português, nível " + detalhe + "." + extra +
		"\nEstrutura obrigatória em markdown: ## Objetivo, ## Contexto do projeto, ## Requisitos, ## Restrições, ## Formato de saída, ## Critérios de pronto (com - [ ]). " +
		"Use o contexto real do projeto sem inventar arquivo que não existe. Não execute a tarefa: devolva SÓ o prompt melhorado.\n\nIdeia: " + ideia +
		"\n\nContexto real do projeto:\n" + ctxProjeto
	cands := providerCandidates(cfg)
	if len(cands) > 4 {
		cands = cands[:4]
	}
	for _, cand := range cands {
		txt, err := fabChamarModelo(cand, prompt)
		if err == nil && strings.Contains(txt, "## Objetivo") && strings.Contains(txt, "Critérios de pronto") {
			return strings.TrimSpace(txt), "IA do FreeCode (" + presetByID(cand.ID).Name + " · " + cand.PC.Model + ")"
		}
	}
	return "", ""
}

func registerV17PromptRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v17/melhorar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Texto    string `json:"texto"`
			Nivel    string `json:"nivel"`    // rapido | detalhado
			Contexto string `json:"contexto"` // chat | fabrica
			Offline  bool   `json:"offline"`  // forçar template (teste/sem gastar modelo)
		}
		if !studioDecode(w, r, &in) {
			return
		}
		ideia := strings.TrimSpace(in.Texto)
		if ideia == "" {
			studioWriteError(w, 400, "Escreva a ideia primeiro, aí eu melhoro o prompt.")
			return
		}
		nivel := "rapido"
		if in.Nivel == "detalhado" {
			nivel = "detalhado"
		}
		ctxProjeto := v17ContextoProjeto(s.cfg)
		depois, fonte := "", ""
		if !in.Offline {
			depois, fonte = v17MelhorarComIA(s.cfg, ideia, nivel, in.Contexto, ctxProjeto)
		}
		offline := false
		if depois == "" {
			depois = v17PromptTemplateOffline(ideia, nivel, in.Contexto, ctxProjeto)
			fonte = "template offline do FreeCode (sem IA — a IA free não respondeu ou você pediu offline)"
			offline = true
		}
		writeJSON(w, map[string]any{"ok": true, "antes": ideia, "depois": depois,
			"fonte": fonte, "offline": offline, "nivel": nivel,
			"contextoProjeto": ctxProjeto})
	})
}
