package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/skills.go, símbolos com prefixo fab).

// Importar skill de vídeo qualquer: pasta ou zip com SKILL.md vira modo
// novo, sem programar. O app lê nome, descrição, duração, estilo e
// regras da skill e monta roteiro/cenas a partir disso.

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type fabSkillImportada struct {
	ID        string   `json:"id"`
	Nome      string   `json:"nome"`
	Descricao string   `json:"descricao"`
	Ativa     bool     `json:"ativa"`
	DuracaoS  int      `json:"duracaoSegundos"`
	Formato   string   `json:"formato"`
	Estilo    []string `json:"estilo"`
	Regras    []string `json:"regras"`
	Cenas     []string `json:"cenas"`
	Origem    string   `json:"origem"`
}

func fabSlugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	repl := strings.NewReplacer("á", "a", "à", "a", "ã", "a", "â", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c", " ", "-", "_", "-")
	s = repl.Replace(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "skill"
	}
	return out
}

var (
	fabReFrontNome = regexp.MustCompile(`(?m)^name:\s*(.+)$`)
	fabReFrontDesc = regexp.MustCompile(`(?m)^description:\s*(.+)$`)
	fabReTitulo    = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	fabReDuracao   = regexp.MustCompile(`(\d{2,3})\s*(?:s|seg|seconds|segundos)\b`)
	fabReFaixa     = regexp.MustCompile(`(\d{2,3})\s*[–—-]\s*(\d{2,3})\s*s\b`)
)

// analisarSkill entende formato/duração/estilo/regras do SKILL.md.
func fabAnalisarSkill(conteudo string) (fabSkillImportada, error) {
	if len(strings.TrimSpace(conteudo)) < 80 {
		return fabSkillImportada{}, fmt.Errorf("SKILL.md muito curto ou vazio — uma skill de vídeo precisa descrever o formato")
	}
	baixo := strings.ToLower(conteudo)
	sinais := []string{"short", "vídeo", "video", "roteiro", "script", "narra", "legenda", "caption", "cena", "scene", "vertical", "9:16", "youtube"}
	achou := 0
	for _, s := range sinais {
		if strings.Contains(baixo, s) {
			achou++
		}
	}
	if achou < 2 {
		return fabSkillImportada{}, fmt.Errorf("não parece uma skill de vídeo: não achei sinais de formato/roteiro/cenas no SKILL.md")
	}
	sk := fabSkillImportada{Ativa: true, DuracaoS: 45, Formato: "vertical 9:16"}
	if m := fabReFrontNome.FindStringSubmatch(conteudo); m != nil {
		sk.Nome = strings.Trim(strings.TrimSpace(m[1]), `"'`)
	}
	if m := fabReFrontDesc.FindStringSubmatch(conteudo); m != nil {
		sk.Descricao = strings.Trim(strings.TrimSpace(m[1]), `"'`)
	}
	if sk.Nome == "" {
		if m := fabReTitulo.FindStringSubmatch(conteudo); m != nil {
			sk.Nome = strings.TrimSpace(m[1])
		}
	}
	if sk.Nome == "" {
		return fabSkillImportada{}, fmt.Errorf("skill sem nome: coloque 'name:' no topo do SKILL.md ou um título com #")
	}
	sk.ID = "skill-" + fabSlugify(sk.Nome)
	if sk.Descricao == "" {
		sk.Descricao = "Skill importada pelo usuário."
	}
	if m := fabReFaixa.FindStringSubmatch(baixo); m != nil {
		a, _ := strconv.Atoi(m[1])
		b, _ := strconv.Atoi(m[2])
		sk.DuracaoS = (a + b) / 2
	} else if m := fabReDuracao.FindStringSubmatch(baixo); m != nil {
		sk.DuracaoS, _ = strconv.Atoi(m[1])
	}
	if sk.DuracaoS < 10 {
		sk.DuracaoS = 10
	}
	if sk.DuracaoS > 180 {
		sk.DuracaoS = 180
	}
	if strings.Contains(baixo, "16:9") || strings.Contains(baixo, "horizontal") {
		sk.Formato = "vertical 9:16 (skill cita horizontal; Short sai vertical)"
	}
	estilos := map[string]string{
		"animad": "animação 2D", "cartoon": "cartoon", "parkour": "parkour",
		"minecraft": "Minecraft", "roblox": "Roblox", "tutorial": "tutorial",
		"historinha": "historinha", "terror": "terror", "paranormal": "paranormal",
		"legenda palavra": "legenda palavra por palavra", "caption": "legendas grandes",
		"música": "música de fundo", "music": "música de fundo", "twist": "virada no final",
		"loop": "final em loop", "gancho": "gancho forte no começo", "hook": "gancho forte no começo",
	}
	for chave, rotulo := range estilos {
		if strings.Contains(baixo, chave) {
			sk.Estilo = append(sk.Estilo, rotulo)
		}
	}
	// regras: linhas de lista com verbos de regra, até 8
	for _, linha := range strings.Split(conteudo, "\n") {
		l := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(linha), "-"))
		l = strings.TrimSpace(strings.TrimPrefix(l, "*"))
		ll := strings.ToLower(l)
		if len(l) > 25 && len(l) < 180 && (strings.Contains(ll, "nunca") || strings.Contains(ll, "sempre") ||
			strings.Contains(ll, "never") || strings.Contains(ll, "always") || strings.Contains(ll, "sem ") ||
			strings.Contains(ll, "não ")) {
			sk.Regras = append(sk.Regras, strings.ReplaceAll(l, "**", ""))
			if len(sk.Regras) >= 8 {
				break
			}
		}
	}
	// cenas: títulos de seção viram lugares/cenas
	for _, m := range regexp.MustCompile(`(?m)^##\s+(.+)$`).FindAllStringSubmatch(conteudo, 6) {
		nome := strings.TrimSpace(strings.ReplaceAll(m[1], "**", ""))
		if len(nome) > 3 && len(nome) < 60 {
			sk.Cenas = append(sk.Cenas, strings.ToLower(nome))
		}
	}
	if len(sk.Cenas) < 3 {
		sk.Cenas = []string{"gancho", "desenvolvimento", "virada", "final"}
	}
	if len(sk.Cenas) > 6 {
		sk.Cenas = sk.Cenas[:6]
	}
	return sk, nil
}

func (s *fabServidor) fabSkillsDir() string {
	return filepath.Join(s.baseDir, "skills-importadas")
}

func (s *fabServidor) fabListarSkills() []fabSkillImportada {
	entradas, _ := os.ReadDir(s.fabSkillsDir())
	var out []fabSkillImportada
	for _, e := range entradas {
		if !e.IsDir() {
			continue
		}
		dados, err := os.ReadFile(filepath.Join(s.fabSkillsDir(), e.Name(), "meta.json"))
		if err != nil {
			continue
		}
		var sk fabSkillImportada
		if json.Unmarshal(dados, &sk) == nil {
			out = append(out, sk)
		}
	}
	return out
}

func (s *fabServidor) fabSkillPorID(id string) (fabSkillImportada, bool) {
	for _, sk := range s.fabListarSkills() {
		if sk.ID == id {
			return sk, true
		}
	}
	return fabSkillImportada{}, false
}

func (s *fabServidor) fabSalvarSkill(sk fabSkillImportada, conteudo string) error {
	dir := filepath.Join(s.fabSkillsDir(), sk.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(conteudo), 0o644); err != nil {
		return err
	}
	dados, _ := json.MarshalIndent(sk, "", "  ")
	return os.WriteFile(filepath.Join(dir, "meta.json"), dados, 0o644)
}

// importarSkillBytes aceita SKILL.md direto ou zip contendo SKILL.md.
func (s *fabServidor) fabImportarSkillBytes(nomeArquivo string, dados []byte) (fabSkillImportada, error) {
	conteudo := ""
	if strings.HasSuffix(strings.ToLower(nomeArquivo), ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(dados), int64(len(dados)))
		if err != nil {
			return fabSkillImportada{}, fmt.Errorf("zip inválido: %v", err)
		}
		for _, f := range zr.File {
			base := filepath.Base(f.Name)
			if strings.EqualFold(base, "SKILL.md") && !strings.Contains(f.Name, "..") {
				if f.UncompressedSize64 > 2<<20 {
					return fabSkillImportada{}, fmt.Errorf("SKILL.md grande demais dentro do zip")
				}
				rc, err := f.Open()
				if err != nil {
					return fabSkillImportada{}, err
				}
				b, _ := io.ReadAll(io.LimitReader(rc, 2<<20))
				rc.Close()
				conteudo = string(b)
				break
			}
		}
		if conteudo == "" {
			return fabSkillImportada{}, fmt.Errorf("não achei SKILL.md dentro do zip — a skill precisa ter esse arquivo")
		}
	} else {
		conteudo = string(dados)
	}
	sk, err := fabAnalisarSkill(conteudo)
	if err != nil {
		return fabSkillImportada{}, err
	}
	sk.Origem = nomeArquivo
	if err := s.fabSalvarSkill(sk, conteudo); err != nil {
		return fabSkillImportada{}, err
	}
	return sk, nil
}

// modoDaSkill transforma skill importada em modo da lista.
func fabModoDaSkill(sk fabSkillImportada) fabModo {
	return fabModo{
		ID: sk.ID, Nome: sk.Nome, Skill: "skill importada",
		Descricao: sk.Descricao, Canal: "Skill sua", Icone: "sparkles",
		Cor: "#14b8a6", Exemplo: "um tema no estilo da skill",
	}
}

// roteiroDaSkill monta pacote seguindo duração/estilo/regras da skill.
func fabRoteiroDaSkill(sk fabSkillImportada, tema, roteiroUsuario string) fabPacote {
	p := fabRoteiroTemplate("livre", tema, roteiroUsuario)
	p.Modo = sk.ID
	p.Cenas = sk.Cenas
	if strings.TrimSpace(roteiroUsuario) == "" {
		estilo := "no estilo da skill"
		if len(sk.Estilo) > 0 {
			estilo = "com " + strings.Join(sk.Estilo, ", ")
		}
		p.Roteiro = fmt.Sprintf("Para tudo e presta atenção: %s. "+
			"Isso aqui foi feito %s, do jeito que a skill %s manda. "+
			"Primeiro vem o gancho. Depois a parte que ninguém espera. "+
			"E no final, a virada que faz você assistir de novo. "+
			"Salva, compartilha e se inscreve pra não perder o próximo.",
			tema, estilo, sk.Nome)
		p.Fonte = "template da skill importada " + sk.Nome
	}
	p.Tags = append([]string{fabSlugify(sk.Nome)}, p.Tags...)
	return p
}
