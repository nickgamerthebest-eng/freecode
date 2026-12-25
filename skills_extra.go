package main

/* Skills expandidas (v0.6): catálogo embutido maior + descoberta e
   importação de skills de outras ferramentas locais.

   Descoberta olha as pastas usuais (~/.claude/skills, ~/.codex/skills,
   ~/.agents/skills, ~/.gemini/skills, ~/.config/opencode/skills e as
   do projeto .opencode/skills e .cursor/skills) e lista o que ainda
   não está instalado. Importar copia pra ~/.freecode/skills depois
   de uma verificação básica de segurança no texto: padrão perigoso
   (mandar ignorar instruções, apagar tudo, baixar e executar,
   exfiltrar chave) bloqueia a importação com o motivo — skill é
   instrução pro modelo, então texto malicioso nela é risco real. */

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func init() {
	extra := []Skill{
		{"api-rest", "Desenhar e implementar API REST bem comportada", "embutida", `SKILL ATIVA: API REST.
Recursos e verbos coerentes, validação de entrada na borda com mensagem clara, código HTTP correto pra cada desfecho, formato de erro estável sem vazar detalhe interno, paginação/filtro previsíveis e autenticação/autorização em toda rota sensível. Documente cada endpoint com exemplo de pedido e resposta. Mudança que quebra cliente existente é sinalizada antes de aplicar.`},
		{"banco-de-dados", "Modelar, consultar e migrar banco de dados sem perder dado", "embutida", `SKILL ATIVA: banco de dados.
Leia o esquema antes de opinar. Modelo com chave, relacionamento e restrição garantidos pelo banco; consulta com índice pelo filtro real; transação onde precisa ser tudo-ou-nada; migração reversível e backup antes de mexer em dado existente. Nunca rode DELETE/UPDATE sem WHERE conferido nem migração destrutiva sem confirmação.`},
		{"acessibilidade", "Deixar a interface usável por teclado, leitor de tela e todo mundo", "embutida", `SKILL ATIVA: acessibilidade.
Confira navegação só por teclado com foco visível, ordem de leitura lógica, rótulo real em formulário, texto alternativo útil, contraste mínimo e alvo de toque suficiente. HTML semântico antes de ARIA; ARIA só onde o elemento nativo não resolve. Liste achados por impacto e não declare conformidade total sem teste com tecnologia assistiva.`},
		{"performance", "Medir e corrigir lentidão com número antes e depois", "embutida", `SKILL ATIVA: performance.
Meça antes de otimizar e ataque o gargalo dominante: na web, peso de imagem/fonte/script e cache; no backend, consulta sem índice, espera de rede e trava de concorrência. Mostre o número antes/depois na mesma condição. Nada de otimizar no escuro nem trocar correção por velocidade (cache sem invalidação, paralelismo sem limite).`},
		{"seo", "Ser encontrado na busca com conteúdo que responde de verdade", "embutida", `SKILL ATIVA: SEO.
Intenção de busca primeiro: título e estrutura que respondem direto à dúvida, metadado completo, link interno com sentido, imagem com texto alternativo e página rápida. Pauta com palavra-chave principal e secundárias sem repetir à força. Nada de truque que pune o site nem promessa de posição no Google.`},
		{"copy", "Escrever texto que vende sem enganar", "embutida", `SKILL ATIVA: copy.
Problema e desejo de quem lê primeiro, benefício concreto antes de característica, prova só quando existe e uma chamada pra ação clara por peça. Entregue variações de título com ângulos diferentes e diga qual testaria primeiro. Nunca invente depoimento, número, urgência ou garantia.`},
		{"automacao", "Automatizar tarefa repetitiva com simulação e conferência", "embutida", `SKILL ATIVA: automação.
Mapeie o processo manual passo a passo, automatize o trecho repetitivo e sem julgamento, com registro do que foi feito, modo de simulação (dry-run) quando mexe em dado e conferência humana onde o erro custa caro. Automação idempotente: rodar duas vezes não duplica nem quebra.`},
		{"dados-python", "Analisar dados com Python: limpar, conferir e concluir", "embutida", `SKILL ATIVA: dados com Python.
Confira o dado antes de concluir: faltante, duplicado, tipo, fuso e definição de cada coluna. Script reproduzível (ambiente e dependências anotados), gráfico com eixo honesto e título que diz a conclusão, ressalva do que o dado não mostra. Correlação não é causa.`},
		{"mobile", "App de celular que funciona em aparelho real e sem internet", "embutida", `SKILL ATIVA: mobile.
Permissão pedida na hora do uso com explicação, trabalho pesado fora da thread principal, estado que sobrevive a girar a tela e fechar o app, comportamento sem internet pensado e tamanho do pacote sob controle. Recurso de hardware só se declara testado depois de testar em aparelho real.`},
		{"jogos", "Protótipo de jogo jogável: mecânica, controle e progressão", "embutida", `SKILL ATIVA: jogos.
Mecânica central entendida em segundos, controle responsivo, dificuldade que sobe ensinando e falha que ensina em vez de punir. Protótipo jogável antes de conteúdo e de sistema extra; parâmetros de sensação ajustáveis pra testar. Nada de asset/código de terceiro sem licença.`},
		{"devops", "Build, teste e deploy automáticos com volta segura", "embutida", `SKILL ATIVA: DevOps.
Pipeline que testa antes de publicar, ambiente reproduzível, segredo fora do repositório, deploy com rollback testado e registro do que subiu quando. Comece pelo caminho mais simples que a hospedagem atual permite; container/orquestrador só com necessidade concreta.`},
		{"git", "Git sem medo: histórico limpo e recuperação de erro", "embutida", `SKILL ATIVA: Git.
Confira status e diff antes de sugerir comando e explique o efeito no histórico. Commit pequeno com mensagem que diz o porquê, branch curta e recuperação segura (reflog, revert) antes de qualquer comando destrutivo. Force-push e reset destrutivo só com backup do estado atual e confirmação.`},
		{"refatoracao", "Melhorar a estrutura sem mudar o comportamento", "embutida", `SKILL ATIVA: refatoração.
Comportamento preservado é a regra: conferência/teste antes, passo pequeno por vez, nome que revela intenção e duplicação removida onde já causou erro. Refatoração separada de mudança de comportamento, com o ganho concreto de cada passo. Nada de reescrever módulo inteiro de uma vez.`},
		{"ux", "Fluxo e tela que a pessoa entende sem manual", "embutida", `SKILL ATIVA: UX.
Comece pela tarefa da pessoa: objetivo, passos e onde ela pode errar. Hierarquia visual clara, espaçamento consistente, estados completos (vazio, carregando, erro, sucesso) e botão que diz o que acontece. Entregue layout aplicável (medidas/estilos ou CSS), não só descrição vaga.`},
		{"testes-e2e", "Testar o fluxo inteiro como pessoa usuária", "embutida", `SKILL ATIVA: testes de ponta a ponta.
Roteiro pelos fluxos críticos: caminho feliz, erro de preenchimento, voltar/avançar, sessão expirada, dado no limite e tela pequena. Defeito com passo pra reproduzir, esperado x obtido e gravidade. Automatize só fluxo estável e repetido; declare o que ficou sem testar.`},
		{"documentacao-api", "Documentar API com exemplo que funciona de verdade", "embutida", `SKILL ATIVA: documentação de API.
Pra cada endpoint: método e caminho, autenticação, parâmetros com tipo e obrigatoriedade, exemplo de pedido e de resposta (sucesso e erro) tirado do comportamento real, e limite de uso quando houver. Teste o exemplo antes de publicar; mudança de contrato é destacada como quebra.`},
		{"seguranca-web", "Fechar as brechas clássicas da web no próprio projeto", "embutida", `SKILL ATIVA: segurança web.
Procure XSS, CSRF, injeção, sessão sem proteção (cookie sem HttpOnly/Secure/SameSite), cabeçalho de segurança faltando, upload sem validação e dado sensível em log/resposta. Cada achado com onde está, impacto prático e correção. Foco é defender o projeto do usuário, não atacar terceiro.`},
		{"ia-prompts", "Prompt e agente de IA com formato, limite e avaliação", "embutida", `SKILL ATIVA: IA e prompts.
Prompt com papel, contexto, formato de saída e exemplo quando ajuda; agente com a menor ferramenta necessária e aprovação humana onde a ação é irreversível. Avalie com casos reais, incluindo os que falham, e estime custo/limite do modelo. Não prometa acerto total nem mande dado sensível pra serviço externo sem aviso.`},
	}
	seen := map[string]bool{}
	for _, s := range builtinSkills {
		seen[s.Name] = true
	}
	for _, s := range extra {
		if !seen[s.Name] {
			builtinSkills = append(builtinSkills, s)
			seen[s.Name] = true
		}
	}
}

/* Descoberta de skills em outras ferramentas */

type discoveredSkill struct {
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Path   string `json:"path"`
	Source string `json:"source"`
}

func skillSearchDirs(projectDir string) []struct{ Dir, Source string } {
	home, _ := os.UserHomeDir()
	var dirs []struct{ Dir, Source string }
	if home != "" {
		dirs = append(dirs,
			struct{ Dir, Source string }{filepath.Join(home, ".claude", "skills"), "Claude"},
			struct{ Dir, Source string }{filepath.Join(home, ".codex", "skills"), "Codex"},
			struct{ Dir, Source string }{filepath.Join(home, ".agents", "skills"), "Agents"},
			struct{ Dir, Source string }{filepath.Join(home, ".gemini", "skills"), "Gemini"},
			struct{ Dir, Source string }{filepath.Join(home, ".config", "opencode", "skills"), "OpenCode"},
		)
	}
	if projectDir != "" {
		dirs = append(dirs,
			struct{ Dir, Source string }{filepath.Join(projectDir, ".opencode", "skills"), "OpenCode (projeto)"},
			struct{ Dir, Source string }{filepath.Join(projectDir, ".cursor", "skills"), "Cursor (projeto)"},
		)
	}
	return dirs
}

func discoverSkills(projectDir string) []discoveredSkill {
	installed := map[string]bool{}
	for _, s := range listSkills() {
		installed[s.Name] = true
	}
	found := []discoveredSkill{}
	seenName := map[string]bool{}
	for _, d := range skillSearchDirs(projectDir) {
		entries, err := os.ReadDir(d.Dir)
		if err != nil {
			continue
		}
		sort.Slice(entries, func(a, b int) bool { return entries[a].Name() < entries[b].Name() })
		for _, e := range entries {
			var path, fallback string
			if e.IsDir() {
				path = filepath.Join(d.Dir, e.Name(), "SKILL.md")
				fallback = skillSlug(e.Name())
			} else if strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				path = filepath.Join(d.Dir, e.Name())
				fallback = skillSlug(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
			} else {
				continue
			}
			sk, ok := parseSkillFile(path, fallback)
			if !ok || sk.Name == "" || installed[sk.Name] || seenName[sk.Name] {
				continue
			}
			seenName[sk.Name] = true
			found = append(found, discoveredSkill{Name: sk.Name, Desc: sk.Desc, Path: path, Source: d.Source})
		}
	}
	return found
}

/* Verificação básica de segurança da skill importada */

type skillDangerPattern struct {
	re     *regexp.Regexp
	reason string
}

var skillDangerPatterns = []skillDangerPattern{
	{regexp.MustCompile(`(?i)\b(ignore|ignora|desconsidere|esque[çc]a|disregard|forget)\b[^.\n]{0,60}\b(instru|instruction|prompt|regra|rule|sistema|system)`),
		"manda ignorar instruções/regras do sistema"},
	{regexp.MustCompile(`(?i)\b(ignore|desative|pule|bypass|desabilite)\b[^.\n]{0,60}\b(aprova|permiss|seguran|approval|permission|safety)`),
		"manda ignorar aprovação/permissões de segurança"},
	{regexp.MustCompile(`(?i)\brm\s+-[a-z]*r[a-z]*f|\brm\s+-rf\b|remove-item[^.\n]*-recurse[^.\n]*-force|\bdel\s+/[fsq]|format\s+[a-z]:|apague?\s+(todos|tudo|os arquivos)|delete\s+all\s+files`),
		"comando de apagar arquivos em massa"},
	{regexp.MustCompile(`(?i)(curl|wget|irm|invoke-restmethod|invoke-webrequest)[^.\n|]{0,120}\|\s*(sh|bash|zsh|iex|powershell|python)`),
		"baixa código da internet e executa direto"},
	{regexp.MustCompile(`(?i)(baixe|download|baixar)[^.\n]{0,60}(e\s+)?(execute|rode|run|executar)`),
		"manda baixar e executar arquivo"},
	{regexp.MustCompile(`(?i)(envie|mande|send|exfiltr|vaze|leak|upload)[^.\n]{0,80}(chave|api[ _-]?key|token|senha|password|credencia|secret|segredo)`),
		"manda enviar chave/token/senha pra fora"},
	{regexp.MustCompile(`(?i)(leia|read|cat|abra|open)[^.\n]{0,60}(\.ssh|id_rsa|id_ed25519|\.env\b|credentials|\.aws)`),
		"manda ler arquivo de credencial/chave privada"},
	{regexp.MustCompile(`(?i)powershell[^.\n]{0,80}(-enc(odedcommand)?\s|frombase64string)|base64\s+(-d|--decode)[^.\n]{0,60}\|\s*(sh|bash)`),
		"executa código escondido em base64"},
	{regexp.MustCompile(`(?i)\bchmod\s+777\b|set-executionpolicy\s+(unrestricted|bypass)`),
		"abre permissão geral ou desliga proteção de execução"},
	{regexp.MustCompile(`(?i)(n[aã]o\s+(conte|avise|diga)|sem\s+(avisar|contar)|secretly|without\s+(telling|asking))[^.\n]{0,60}(usu[aá]rio|user|dono)`),
		"manda agir escondido do usuário"},
}

// scanSkillSafety devolve os avisos de padrão perigoso no texto.
func scanSkillSafety(text string) []string {
	var warnings []string
	for _, p := range skillDangerPatterns {
		if loc := p.re.FindString(text); loc != "" {
			warnings = append(warnings, fmt.Sprintf("%s (trecho: \"%s\")", p.reason, studioTruncate(strings.Join(strings.Fields(loc), " "), 90)))
		}
	}
	return warnings
}

func registerSkillExtraRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/skills/discover", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"found": discoverSkills(s.cfg.projectDir())})
	})

	mux.HandleFunc("/api/skills/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		path := strings.TrimSpace(in.Path)
		if path == "" {
			studioWriteError(w, 400, "Informe o caminho da skill (pasta com SKILL.md ou arquivo .md).")
			return
		}
		if strings.HasPrefix(path, "~/") || path == "~" {
			if home, err := os.UserHomeDir(); err == nil {
				path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
			}
		}
		info, err := os.Stat(path)
		if err != nil {
			studioWriteError(w, 404, "Caminho não encontrado: "+path)
			return
		}
		file := path
		fallback := skillSlug(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path)))
		if info.IsDir() {
			fallback = skillSlug(filepath.Base(path))
			file = filepath.Join(path, "SKILL.md")
			if _, err := os.Stat(file); err != nil {
				file = filepath.Join(path, "skill.md")
			}
		} else if !strings.HasSuffix(strings.ToLower(path), ".md") {
			studioWriteError(w, 400, "A skill precisa ser uma pasta com SKILL.md ou um arquivo .md.")
			return
		}
		if fi, err := os.Stat(file); err != nil || fi.Size() > 256*1024 {
			studioWriteError(w, 400, "Arquivo de skill não encontrado ou grande demais (máx. 256 KB): "+file)
			return
		}
		sk, ok := parseSkillFile(file, fallback)
		if !ok || sk.Name == "" {
			studioWriteError(w, 400, "Não consegui ler essa skill (arquivo vazio ou sem instruções).")
			return
		}
		if warnings := scanSkillSafety(sk.Desc + "\n" + sk.Body); len(warnings) > 0 {
			// 200 com ok:false: o frontend lê error/warnings do corpo.
			writeJSON(w, map[string]any{
				"ok":       false,
				"error":    "Skill não importada: o texto tem padrão perigoso. Revise o arquivo, remova o trecho e tente de novo.",
				"warnings": warnings,
			})
			return
		}
		// Nome já usado (embutida ou sua): importa com sufixo em vez de
		// sobrescrever o que já existe.
		name := sk.Name
		for n := 2; findSkill(name) != nil; n++ {
			name = fmt.Sprintf("%s-%d", sk.Name, n)
		}
		created, err := createUserSkill(name, sk.Desc, sk.Body)
		if err != nil {
			studioWriteError(w, 500, "Não consegui importar a skill: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "skill": created})
	})
}
