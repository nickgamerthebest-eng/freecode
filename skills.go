package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

/* Sistema de skills (ideia do Nick, tipo Claude): /skill <nome> ativa
   instruções especializadas na conversa. Embutidas + do usuário em
   ~/.freecode/skills/<nome>.md ou ~/.freecode/skills/<nome>/SKILL.md */

type Skill struct {
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Source string `json:"source"` // embutida | usuario
	Body   string `json:"-"`
}

var builtinSkills = []Skill{
	{"revisao-de-codigo", "Revisar código procurando bugs, riscos e melhorias", "embutida", `SKILL ATIVA: revisão de código.
Ao revisar: leia o código de verdade antes de opinar; procure bugs, casos de borda, problemas de segurança, performance e legibilidade, nessa ordem. Para cada achado diga arquivo/linha, gravidade e a correção sugerida com trecho. Não invente problemas: se estiver bom, diga o que está bom. Termine com uma lista priorizada do que corrigir primeiro.`},
	{"criar-site", "Criar sites e páginas completos e bonitos", "embutida", `SKILL ATIVA: criar site.
Entregue site completo e funcional (HTML/CSS/JS ou a stack do projeto), responsivo, com visual caprichado e consistente, sem placeholders quebrados. Explique a estrutura criada, como abrir/publicar e o que dá pra personalizar. Confira que todos os arquivos referenciados existem.`},
	{"depurar-erro", "Investigar e corrigir erros passo a passo", "embutida", `SKILL ATIVA: depurar erro.
Método: reproduza ou leia o erro exato, forme hipóteses, verifique uma a uma lendo o código e rodando checagens, ache a causa raiz (não só o sintoma), corrija o mínimo necessário e prove que corrigiu (teste ou comando). Explique a causa em linguagem simples.`},
	{"testes", "Escrever e rodar testes de verdade", "embutida", `SKILL ATIVA: testes.
Escreva testes que cobrem o comportamento importante e os casos de borda, usando o framework que o projeto já usa. Rode os testes, mostre o resultado real e corrija o que falhar (no código ou no teste, dizendo qual). Nunca declare "passou" sem ter rodado.`},
	{"documentacao", "Escrever README e documentação clara", "embutida", `SKILL ATIVA: documentação.
Escreva documentação clara e honesta: o que é, como instalar/usar com exemplos reais, comandos e limites conhecidos. Sem promessas exageradas. Estruture com títulos, exemplos copiáveis e seção de problemas comuns quando fizer sentido.`},
	{"seguranca", "Revisão de segurança e boas práticas", "embutida", `SKILL ATIVA: segurança.
Procure: segredos expostos, injeção (SQL/comando/XSS), autenticação/autorização fraca, dados sensíveis em log, dependências e permissões excessivas. Para cada risco: onde está, impacto prático e correção. Não ajude a atacar sistemas de terceiros; foco é defender o projeto do usuário.`},
}

func skillsDir() string { return filepath.Join(homeDir(), "skills") }

var skillSlugRe = regexp.MustCompile(`[^a-z0-9-]+`)

func skillSlug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = strings.NewReplacer("á", "a", "à", "a", "ã", "a", "â", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "õ", "o", "ô", "o", "ú", "u", "ç", "c", " ", "-").Replace(s)
	s = skillSlugRe.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func parseSkillFile(path, fallbackName string) (Skill, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Skill{}, false
	}
	text := string(data)
	sk := Skill{Name: fallbackName, Source: "usuario", Body: text}
	// frontmatter simples: ---\nname: x\ndescription: y\n---
	if strings.HasPrefix(text, "---") {
		if end := strings.Index(text[3:], "\n---"); end >= 0 {
			front := text[3 : 3+end]
			sk.Body = strings.TrimSpace(text[3+end+4:])
			for _, line := range strings.Split(front, "\n") {
				k, v, ok := strings.Cut(line, ":")
				if !ok {
					continue
				}
				if strings.TrimSpace(k) == "enabled" && strings.TrimSpace(strings.ToLower(v)) == "false" {
					return Skill{}, false // rascunho (ex.: gravador) não ativa até revisar
				}
				switch strings.TrimSpace(k) {
				case "name":
					if n := skillSlug(strings.TrimSpace(v)); n != "" {
						sk.Name = n
					}
				case "description", "desc":
					sk.Desc = strings.TrimSpace(v)
				}
			}
		}
	}
	if sk.Desc == "" {
		for _, line := range strings.Split(sk.Body, "\n") {
			line = strings.TrimSpace(strings.TrimPrefix(line, "#"))
			if line != "" {
				sk.Desc = truncate(line, 90)
				break
			}
		}
	}
	if strings.TrimSpace(sk.Body) == "" {
		return Skill{}, false
	}
	return sk, true
}

func userSkills() []Skill {
	var out []Skill
	entries, err := os.ReadDir(skillsDir())
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			if sk, ok := parseSkillFile(filepath.Join(skillsDir(), e.Name(), "SKILL.md"), skillSlug(e.Name())); ok {
				out = append(out, sk)
			}
		} else if strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			name := skillSlug(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
			if sk, ok := parseSkillFile(filepath.Join(skillsDir(), e.Name()), name); ok {
				out = append(out, sk)
			}
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out
}

func listSkills() []Skill {
	all := append([]Skill{}, builtinSkills...)
	seen := map[string]bool{}
	for _, s := range all {
		seen[s.Name] = true
	}
	for _, s := range userSkills() {
		if !seen[s.Name] {
			all = append(all, s)
			seen[s.Name] = true
		}
	}
	return all
}

func findSkill(name string) *Skill {
	name = skillSlug(name)
	for _, s := range listSkills() {
		if s.Name == name {
			cp := s
			return &cp
		}
	}
	return nil
}

func createUserSkill(name, desc, body string) (Skill, error) {
	slug := skillSlug(name)
	if slug == "" {
		return Skill{}, fmt.Errorf("nome de skill inválido")
	}
	if strings.TrimSpace(body) == "" {
		return Skill{}, fmt.Errorf("a skill precisa de instruções (o que o modelo deve fazer)")
	}
	if err := os.MkdirAll(skillsDir(), 0o700); err != nil {
		return Skill{}, err
	}
	content := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", slug, strings.TrimSpace(desc), strings.TrimSpace(body))
	path := filepath.Join(skillsDir(), slug+".md")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return Skill{}, err
	}
	return Skill{Name: slug, Desc: desc, Source: "usuario", Body: body}, nil
}

// skillPrompt: bloco injetado no system prompt quando há skill ativa.
func skillPrompt(active string) string {
	if active == "" {
		return ""
	}
	sk := findSkill(active)
	if sk == nil {
		return ""
	}
	return "\n\n" + truncate(sk.Body, 8000)
}
