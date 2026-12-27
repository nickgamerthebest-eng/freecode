package main

/* v1.0 — 4. Modo Spec: ideia -> spec completa -> aprova por seção ->
   só depois codifica seguindo a spec, com checklist de progresso.
   A spec mora no projeto em SPEC.md (legível e reutilizável);
   aprovação por seção e checklist vivem no próprio arquivo
   (marcadores HTML + checkboxes), então editar na mão também vale. */

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type specSection struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Approved bool   `json:"approved"`
}

type specCheck struct {
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type specDoc struct {
	Idea      string        `json:"idea"`
	Sections  []specSection `json:"sections"`
	Checklist []specCheck   `json:"checklist"`
	Approved  bool          `json:"approved"` // todas as seções aprovadas
	Exists    bool          `json:"exists"`
	Path      string        `json:"path"`
	Updated   int64         `json:"updated,omitempty"`
	Source    string        `json:"source,omitempty"`  // ia | modelo-local
	Warning   string        `json:"warning,omitempty"` // ex.: IA devolveu menos de 6 seções
}

func specPath(cfg *Config) string { return filepath.Join(cfg.projectDir(), "SPEC.md") }

// specWarning: avisa quando a spec tem menos seções que as 6 esperadas
// (a IA às vezes devolve 4-5) — nunca fingir que veio completa.
func specWarning(doc specDoc) string {
	if !doc.Exists || len(doc.Sections) == 0 || len(doc.Sections) >= len(specSectionTitles) {
		return ""
	}
	have := map[string]bool{}
	for _, s := range doc.Sections {
		have[strings.ToLower(strings.TrimSpace(s.Title))] = true
	}
	var missing []string
	for _, t := range specSectionTitles {
		if !have[strings.ToLower(t)] {
			missing = append(missing, t)
		}
	}
	msg := fmt.Sprintf("Atenção: esta spec veio com %d de %d seções", len(doc.Sections), len(specSectionTitles))
	if len(missing) > 0 {
		msg += " (faltando: " + strings.Join(missing, ", ") + ")"
	}
	return msg + ". Gere de novo ou complete as seções antes de aprovar tudo."
}

func specSectionID(title string) string {
	id := strings.ToLower(title)
	id = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(id, "-")
	return strings.Trim(id, "-")
}

var specSectionTitles = []string{
	"Objetivo", "Telas e funcionalidades", "Arquivos", "Passos", "Riscos", "Critérios de pronto",
}

// specTemplate: spec estruturada local (sem IA) — usada quando o modelo
// não responde; nunca finge que foi a IA.
func specTemplate(cfg *Config, idea string) specDoc {
	idea = strings.TrimSpace(idea)
	files := []string{}
	if entries, err := os.ReadDir(cfg.projectDir()); err == nil {
		for _, e := range entries {
			if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				files = append(files, e.Name())
			}
		}
	}
	filesText := "- (projeto novo: a IA propõe os arquivos ao codificar)"
	if len(files) > 0 {
		var b strings.Builder
		for _, f := range files {
			b.WriteString("- `" + f + "` (já existe)\n")
		}
		filesText = strings.TrimSpace(b.String())
	}
	bodies := map[string]string{
		"Objetivo":                idea + "\n\nResultado esperado: entregar funcionando, do jeito descrito acima, sem inventar escopo novo.",
		"Telas e funcionalidades": "- Tela principal com o fluxo central da ideia\n- Estados vazios, de erro e de carregamento tratados\n- Funciona em janela estreita/celular sem quebrar o layout",
		"Arquivos":                filesText,
		"Passos":                  "1. Montar a estrutura e a tela principal\n2. Implementar o fluxo central\n3. Tratar erros e estados vazios\n4. Testar de ponta a ponta e corrigir",
		"Riscos":                  "- Escopo crescer no meio: desvio da spec pede aprovação\n- Modelo grátis bater limite: fallback automático ajuda\n- Quebrar o que já funciona: diff + checkpoint antes de gravar",
		"Critérios de pronto":     "- O fluxo central funciona de ponta a ponta\n- Sem erro no console/terminal ao usar\n- Você testou e aprovou o resultado",
	}
	doc := specDoc{Idea: idea, Source: "modelo-local", Exists: true, Path: specPath(cfg)}
	for _, title := range specSectionTitles {
		doc.Sections = append(doc.Sections, specSection{
			ID: specSectionID(title), Title: title, Body: bodies[title],
		})
	}
	doc.Checklist = []specCheck{
		{Text: "Estrutura e tela principal"}, {Text: "Fluxo central funcionando"},
		{Text: "Erros e estados vazios"}, {Text: "Teste de ponta a ponta"},
	}
	return doc
}

// generateSpec: pede a spec pro modelo atual; sem resposta, template local.
func generateSpec(cfg *Config, idea string) specDoc {
	idea = strings.TrimSpace(idea)
	if os.Getenv("FREECODE_SPEC_NO_AI") != "1" {
		system := "Você monta uma SPEC de produto/código em português brasileiro, direta e completa. Responda SÓ com markdown usando exatamente estes títulos de seção (##): Objetivo, Telas e funcionalidades, Arquivos, Passos, Riscos, Critérios de pronto. Em Passos, lista numerada. Sem introdução nem conclusão fora das seções."
		user := "Ideia do usuário: " + idea + "\nPasta do projeto: " + cfg.projectDir()
		if text, err := callModelForEdit(cfg.clone(), system, user); err == nil {
			if doc, ok := parseSpecMarkdown(text); ok && len(doc.Sections) >= 4 {
				doc.Idea = idea
				doc.Source = "ia"
				doc.Exists = true
				doc.Path = specPath(cfg)
				doc.Warning = specWarning(doc)
				if len(doc.Checklist) == 0 {
					doc.Checklist = specTemplate(cfg, idea).Checklist
				}
				return doc
			}
		}
	}
	return specTemplate(cfg, idea)
}

func parseSpecMarkdown(text string) (specDoc, bool) {
	doc := specDoc{Sections: []specSection{}, Checklist: []specCheck{}}
	var cur *specSection
	inChecklist := false
	for _, line := range strings.Split(text, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "# ") && !strings.HasPrefix(trim, "## ") {
			if doc.Idea == "" {
				doc.Idea = strings.TrimSpace(strings.TrimPrefix(trim, "# "))
				doc.Idea = strings.TrimPrefix(doc.Idea, "Spec:")
				doc.Idea = strings.TrimSpace(doc.Idea)
			}
			continue
		}
		if strings.HasPrefix(trim, "## ") {
			title := strings.TrimSpace(strings.TrimPrefix(trim, "## "))
			inChecklist = strings.EqualFold(title, "Checklist de progresso") || strings.EqualFold(title, "Checklist")
			if inChecklist {
				cur = nil
				continue
			}
			doc.Sections = append(doc.Sections, specSection{ID: specSectionID(title), Title: title})
			cur = &doc.Sections[len(doc.Sections)-1]
			continue
		}
		if strings.Contains(line, "<!-- aprovado -->") {
			if cur != nil {
				cur.Approved = true
			}
			continue
		}
		if inChecklist {
			if m := regexp.MustCompile(`^- \[( |x|X)\]\s+(.*)$`).FindStringSubmatch(trim); m != nil {
				doc.Checklist = append(doc.Checklist, specCheck{Text: m[2], Done: m[1] != " "})
			}
			continue
		}
		if cur != nil {
			cur.Body += line + "\n"
		}
	}
	for i := range doc.Sections {
		doc.Sections[i].Body = strings.TrimSpace(doc.Sections[i].Body)
	}
	doc.Approved = len(doc.Sections) > 0
	for _, sec := range doc.Sections {
		if !sec.Approved {
			doc.Approved = false
		}
	}
	return doc, len(doc.Sections) > 0
}

func renderSpecMarkdown(doc specDoc) string {
	var b strings.Builder
	b.WriteString("# Spec: " + doc.Idea + "\n\n")
	b.WriteString("> Modo Spec do FreeCode: aprove cada seção antes de codificar. Desvio desta spec pede aprovação.\n\n")
	for _, sec := range doc.Sections {
		b.WriteString("## " + sec.Title + "\n")
		if sec.Approved {
			b.WriteString("<!-- aprovado -->\n")
		}
		b.WriteString(strings.TrimSpace(sec.Body) + "\n\n")
	}
	b.WriteString("## Checklist de progresso\n")
	for _, item := range doc.Checklist {
		box := " "
		if item.Done {
			box = "x"
		}
		b.WriteString("- [" + box + "] " + item.Text + "\n")
	}
	return b.String()
}

func saveSpec(cfg *Config, doc specDoc) (specDoc, error) {
	doc.Path = specPath(cfg)
	doc.Exists = true
	doc.Updated = time.Now().Unix()
	doc.Approved = len(doc.Sections) > 0
	for _, sec := range doc.Sections {
		if !sec.Approved {
			doc.Approved = false
		}
	}
	if err := os.MkdirAll(cfg.projectDir(), 0o755); err != nil {
		return doc, err
	}
	if err := os.WriteFile(doc.Path, []byte(renderSpecMarkdown(doc)), 0o644); err != nil {
		return doc, err
	}
	return doc, nil
}

func loadSpec(cfg *Config) specDoc {
	data, err := os.ReadFile(specPath(cfg))
	if err != nil {
		return specDoc{Exists: false, Path: specPath(cfg), Sections: []specSection{}, Checklist: []specCheck{}}
	}
	doc, _ := parseSpecMarkdown(string(data))
	doc.Exists = true
	doc.Path = specPath(cfg)
	doc.Warning = specWarning(doc)
	if info, err := os.Stat(specPath(cfg)); err == nil {
		doc.Updated = info.ModTime().Unix()
	}
	if doc.Sections == nil {
		doc.Sections = []specSection{}
	}
	if doc.Checklist == nil {
		doc.Checklist = []specCheck{}
	}
	return doc
}

func specState(cfg *Config) specDoc { return loadSpec(cfg) }

// specPromptContext: spec aprovada entra nas instruções do agente.
func specPromptContext(cfg *Config) string {
	doc := loadSpec(cfg)
	if !doc.Exists {
		return ""
	}
	var b strings.Builder
	if cfg.Mode == "spec" && !doc.Approved {
		b.WriteString("\nMODO SPEC ATIVO (spec ainda NÃO aprovada por completo): você NÃO codifica ainda. Ajude a refinar a spec em SPEC.md, seção por seção, e peça aprovação de cada uma. Nada de escrever código do produto antes de todas as seções aprovadas.\n")
	} else if doc.Approved {
		b.WriteString("\nSPEC APROVADA (SPEC.md) — codifique seguindo ela. Marque o progresso com a ferramenta spec_check conforme concluir itens do checklist. Se precisar desviar da spec (escopo, tela, arquivo ou comportamento diferente do aprovado), PARE e peça aprovação explicando o desvio antes de fazer.\n")
	} else {
		return ""
	}
	b.WriteString(renderSpecMarkdown(doc))
	return b.String()
}

func specToolDef() ToolDef {
	return toolDef("spec_check",
		"Marca um item do checklist da spec aprovada (SPEC.md) como concluído ou não, conforme o progresso real da codificação.",
		map[string]any{
			"index": map[string]any{"type": "integer", "description": "índice do item no checklist (começa em 0)"},
			"done":  map[string]any{"type": "boolean", "description": "true = concluído"},
		}, []string{"index", "done"})
}

func runSpecTool(cfg *Config, args map[string]any) string {
	doc := loadSpec(cfg)
	if !doc.Exists {
		return "Não há SPEC.md neste projeto."
	}
	idxF, _ := args["index"].(float64)
	idx := int(idxF)
	done, _ := args["done"].(bool)
	if idx < 0 || idx >= len(doc.Checklist) {
		return fmt.Sprintf("Índice fora do checklist (0 a %d).", len(doc.Checklist)-1)
	}
	doc.Checklist[idx].Done = done
	if _, err := saveSpec(cfg, doc); err != nil {
		return "Erro ao salvar a spec: " + err.Error()
	}
	return fmt.Sprintf("Checklist atualizado: %q = %v.", doc.Checklist[idx].Text, done)
}

func registerSpecRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v10/spec/generate", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Idea string `json:"idea"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Idea) == "" {
			studioWriteError(w, 400, "Descreva a ideia primeiro.")
			return
		}
		doc := generateSpec(s.cfg, in.Idea)
		saved, err := saveSpec(s.cfg, doc)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "spec": saved})
	})

	mux.HandleFunc("/api/v10/spec/save", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Idea      string        `json:"idea"`
			Sections  []specSection `json:"sections"`
			Checklist []specCheck   `json:"checklist"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		doc := loadSpec(s.cfg)
		if in.Idea != "" {
			doc.Idea = in.Idea
		}
		if len(in.Sections) > 0 {
			doc.Sections = in.Sections
		}
		if in.Checklist != nil {
			doc.Checklist = in.Checklist
		}
		saved, err := saveSpec(s.cfg, doc)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "spec": saved})
	})

	mux.HandleFunc("/api/v10/spec/approve", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			SectionID string `json:"sectionId"`
			Approved  bool   `json:"approved"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		doc := loadSpec(s.cfg)
		found := false
		for i := range doc.Sections {
			if doc.Sections[i].ID == in.SectionID {
				doc.Sections[i].Approved = in.Approved
				found = true
			}
		}
		if !found {
			studioWriteError(w, 404, "Seção não encontrada na spec.")
			return
		}
		saved, err := saveSpec(s.cfg, doc)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "spec": saved})
	})

	mux.HandleFunc("/api/v10/spec/check", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Index int  `json:"index"`
			Done  bool `json:"done"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		doc := loadSpec(s.cfg)
		if in.Index < 0 || in.Index >= len(doc.Checklist) {
			studioWriteError(w, 400, "Item do checklist fora do intervalo.")
			return
		}
		doc.Checklist[in.Index].Done = in.Done
		saved, err := saveSpec(s.cfg, doc)
		if err != nil {
			studioWriteError(w, 500, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "spec": saved})
	})

	mux.HandleFunc("/api/v10/spec/mode", func(w http.ResponseWriter, r *http.Request) {
		s.cfg.Mode = "spec"
		_ = s.cfg.save()
		writeJSON(w, map[string]any{"ok": true, "mode": "spec", "spec": loadSpec(s.cfg)})
	})

	mux.HandleFunc("/api/v10/spec/execute", func(w http.ResponseWriter, r *http.Request) {
		doc := loadSpec(s.cfg)
		if !doc.Exists {
			studioWriteError(w, 400, "Ainda não há spec. Descreva a ideia e gere a spec primeiro.")
			return
		}
		if !doc.Approved {
			studioWriteError(w, 400, "Aprove todas as seções da spec antes de codificar.")
			return
		}
		s.cfg.Mode = "build"
		_ = s.cfg.save()
		prompt := "Codifique seguindo a spec aprovada em SPEC.md, item a item do checklist (marque com spec_check conforme concluir). Se precisar desviar da spec, pare e peça aprovação antes."
		writeJSON(w, map[string]any{"ok": true, "mode": "build", "prompt": prompt, "spec": doc})
	})
}
