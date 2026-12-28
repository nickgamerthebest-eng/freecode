package main

/* v1.1.0-beta: loja de MCPs + escolha na primeira instalação + CLI.

   Catálogo curado (comandos pesquisados em 26/12/2026): cada entrada
   declara o comando EXATO e a fonte; nada baixa executável sem origem
   declarada. Instalar/ativar exige aprovação explícita do usuário
   (approved:true) depois de ver o comando. Requisito faltando NÃO
   impede configurar — devolve missing[] com guia e o status mostra o
   erro, sem travar o resto. Valores de env (token/chave) nunca voltam
   pra UI: só os nomes (envKeys). */

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

// ---------- catálogo ----------

type mcpRequirement struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Guia    string `json:"guia"`
	URL     string `json:"url,omitempty"`
	OK      bool   `json:"ok"`
	Detalhe string `json:"detalhe,omitempty"`
}

func (r mcpRequirement) MarshalJSON() ([]byte, error) {
	type Alias mcpRequirement
	return json.Marshal(struct {
		Alias
		Guide  string `json:"guide"`
		Detail string `json:"detail,omitempty"`
	}{Alias: Alias(r), Guide: r.Guia, Detail: r.Detalhe})
}

type mcpCatalogDef struct {
	ID          string
	Name        string
	Description string
	Category    string
	Command     string   // pode conter {project}/{home}
	Args        []string // idem
	EnvKeys     []string
	Source      string
	Note        string
	SetupChoice bool // aparece na escolha da primeira instalação
	ReqIDs      []string
}

// Comandos exatamente como pesquisados em 26/12/2026 — não inventar outros.
var mcpCatalogDefs = []mcpCatalogDef{
	{
		ID: "rea", Name: "REA — Reverse Engineer Anything",
		Description: "Engenharia reversa assistida por IA: analisa binários e apps e explica como funcionam, via Ghidra/Hopper por baixo.",
		Category:    "Engenharia reversa",
		Command:     "npx", Args: []string{"-y", "rea-agents@latest", "mcp"},
		Source:      "https://github.com/morluto/rea",
		Note:        "Use só em software seu ou que você tem autorização pra analisar. No Windows o suporte ao Ghidra ainda é experimental.",
		SetupChoice: true,
		ReqIDs:      []string{"node22", "npx"},
	},
	{
		ID: "ghidra", Name: "GhidraMCP",
		Description: "Controla o Ghidra (descompilador da NSA) pela IA: listar funções, descompilar, renomear e comentar no binário aberto.",
		Category:    "Engenharia reversa",
		Command:     "uvx", Args: []string{"--from", "git+https://github.com/LaurieWired/GhidraMCP", "ghidra-mcp", "--ghidra-server", "http://127.0.0.1:8080/"},
		Source:      "https://github.com/LaurieWired/GhidraMCP",
		Note:        "Use só em software seu ou autorizado. Precisa do Ghidra aberto com a extensão GhidraMCP instalada — sem isso o servidor não responde.",
		SetupChoice: true,
		ReqIDs:      []string{"uvx", "java21", "ghidra", "ghidra-server"},
	},
	{
		ID: "filesystem", Name: "Arquivos do projeto (Filesystem)",
		Description: "Ler e escrever arquivos da pasta do projeto com ferramentas dedicadas de arquivo.",
		Category:    "Arquivos",
		Command:     "npx", Args: []string{"-y", "@modelcontextprotocol/server-filesystem", "{project}"},
		Source: "https://github.com/modelcontextprotocol/servers/tree/main/src/filesystem",
		Note:   "O acesso fica limitado à pasta do projeto indicada no comando.",
		ReqIDs: []string{"node18", "npx"},
	},
	{
		ID: "github", Name: "GitHub",
		Description: "Repositórios, issues, pull requests e código do GitHub direto pela IA (servidor oficial, via Docker).",
		Category:    "Código",
		Command:     "docker", Args: []string{"run", "-i", "--rm", "-e", "GITHUB_PERSONAL_ACCESS_TOKEN", "ghcr.io/github/github-mcp-server"},
		EnvKeys: []string{"GITHUB_PERSONAL_ACCESS_TOKEN"},
		Source:  "https://github.com/github/github-mcp-server",
		Note:    "Precisa de um token do GitHub preenchido por você (nada é injetado automaticamente). Se você já conectou o GitHub no FreeCode, pode reusar o mesmo token colando aqui.",
		ReqIDs:  []string{"docker", "env:GITHUB_PERSONAL_ACCESS_TOKEN"},
	},
	{
		ID: "playwright", Name: "Playwright (navegador)",
		Description: "Automatiza um navegador de verdade: abrir páginas, clicar, preencher e ler o resultado.",
		Category:    "Navegador",
		Command:     "npx", Args: []string{"-y", "@playwright/mcp@latest"},
		Source: "https://github.com/microsoft/playwright-mcp",
		Note:   "Na primeira vez baixa o navegador do Playwright.",
		ReqIDs: []string{"node18", "npx"},
	},
	{
		ID: "chrome-devtools", Name: "Chrome DevTools",
		Description: "Inspeciona páginas no Chrome: console, rede, performance e elementos, como no DevTools.",
		Category:    "Navegador",
		Command:     "npx", Args: []string{"-y", "chrome-devtools-mcp@latest"},
		Source: "https://github.com/ChromeDevTools/chrome-devtools-mcp",
		Note:   "Precisa do Google Chrome instalado.",
		ReqIDs: []string{"node18", "npx", "chrome"},
	},
	{
		ID: "memory", Name: "Memória (grafo de conhecimento)",
		Description: "Memória persistente em grafo: entidades e relações que a IA guarda entre conversas.",
		Category:    "Memória",
		Command:     "npx", Args: []string{"-y", "@modelcontextprotocol/server-memory"},
		Source: "https://github.com/modelcontextprotocol/servers/tree/main/src/memory",
		ReqIDs: []string{"node18", "npx"},
	},
	{
		ID: "sequential-thinking", Name: "Pensamento sequencial",
		Description: "Raciocínio passo a passo estruturado pra problemas difíceis, com revisão e ramificação de ideias.",
		Category:    "Raciocínio",
		Command:     "npx", Args: []string{"-y", "@modelcontextprotocol/server-sequential-thinking"},
		Source: "https://github.com/modelcontextprotocol/servers/tree/main/src/sequentialthinking",
		ReqIDs: []string{"node18", "npx"},
	},
	{
		ID: "fetch", Name: "Fetch (buscar páginas)",
		Description: "Busca páginas da web e converte pra texto legível pra IA.",
		Category:    "Web",
		Command:     "uvx", Args: []string{"mcp-server-fetch"},
		Source: "https://github.com/modelcontextprotocol/servers/tree/main/src/fetch",
		ReqIDs: []string{"uvx"},
	},
	{
		ID: "git", Name: "Git do projeto",
		Description: "Status, diff, log e commits do repositório Git da pasta do projeto.",
		Category:    "Código",
		Command:     "uvx", Args: []string{"mcp-server-git", "--repository", "{project}"},
		Source: "https://github.com/modelcontextprotocol/servers/tree/main/src/git",
		Note:   "A pasta do projeto precisa ser um repositório Git.",
		ReqIDs: []string{"uvx", "git"},
	},
	{
		ID: "sqlite", Name: "SQLite",
		Description: "Consultar e mexer num banco SQLite local com SQL pela IA (servidor oficial da Toolbox).",
		Category:    "Banco de dados",
		Command:     "npx", Args: []string{"-y", "@toolbox-sdk/server", "--prebuilt=sqlite", "--stdio"},
		Source: "https://github.com/googleapis/genai-toolbox",
		Note:   "O arquivo do banco (.db) é configurável depois, nas opções do servidor.",
		ReqIDs: []string{"node18", "npx"},
	},
	{
		ID: "brave-search", Name: "Brave Search",
		Description: "Busca na web pela API do Brave Search.",
		Category:    "Web",
		Command:     "npx", Args: []string{"-y", "@brave/brave-search-mcp-server"},
		EnvKeys: []string{"BRAVE_API_KEY"},
		Source:  "https://github.com/brave/brave-search-mcp-server",
		Note:    "Precisa de uma chave da API do Brave (tem plano grátis) preenchida por você.",
		ReqIDs:  []string{"node18", "npx", "env:BRAVE_API_KEY"},
	},
	{
		ID: "blender", Name: "Blender (modelos 3D)",
		Description: "A IA cria e mexe em modelos 3D dentro do Blender aberto: objetos, materiais, cena e exportação.",
		Category:    "Jogos",
		Command:     "uvx", Args: []string{"mcp-for-blender"},
		Source: "https://github.com/ahujasid/mcp-for-blender",
		Note:   "Projeto de terceiros (não é oficial do Blender). Precisa do Blender 3.0+ aberto com o addon MCP for Blender ligado (porta 9876, só no seu PC). Use o assistente Fazer jogo pra instalar o addon guiado.",
		ReqIDs: []string{"uvx", "blender", "blender-addon"},
	},
	{
		ID: "roblox-studio", Name: "Roblox Studio (oficial)",
		Description: "Servidor MCP oficial embutido no Roblox Studio: a IA mexe no seu jogo aberto no Studio.",
		Category:    "Jogos",
		// Command/Args preenchidos por sistema em robloxStudioCommand().
		Source: "https://create.roblox.com/docs/studio/mcp",
		Note:   "Ative no Studio: Assistant → ⋯ → Manage MCP Servers → \"Enable Studio as MCP server\", com o Studio aberto.",
		ReqIDs: []string{"roblox-studio"},
	},
}

func mcpCatalogByID(id string) *mcpCatalogDef {
	for i := range mcpCatalogDefs {
		if mcpCatalogDefs[i].ID == id {
			return &mcpCatalogDefs[i]
		}
	}
	return nil
}

// robloxStudioCommand: comando oficial por sistema. Linux não tem
// Studio, então volta vazio (requisito faltando com guia).
func robloxStudioCommand() (string, []string) {
	switch runtime.GOOS {
	case "windows":
		return "cmd.exe", []string{"/c", `%LOCALAPPDATA%\Roblox\mcp.bat`}
	case "darwin":
		return "/Applications/RobloxStudio.app/Contents/MacOS/StudioMCP", nil
	default:
		return "", nil
	}
}

func (d *mcpCatalogDef) rawCommand() (string, []string) {
	if d.ID == "roblox-studio" && d.Command == "" {
		return robloxStudioCommand()
	}
	return d.Command, d.Args
}

// resolveMCPArgs troca {project}/{home} e expande %LOCALAPPDATA% (o
// exec direto não passa por shell, então ninguém expandiria por nós).
func resolveMCPTemplate(s string, cfg *Config) string {
	home, _ := os.UserHomeDir()
	s = strings.ReplaceAll(s, "{project}", cfg.projectDir())
	s = strings.ReplaceAll(s, "{home}", home)
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		s = strings.ReplaceAll(s, "%LOCALAPPDATA%", v)
	}
	return s
}

func (d *mcpCatalogDef) resolvedCommand(cfg *Config) (string, []string) {
	cmd, args := d.rawCommand()
	out := make([]string, len(args))
	for i, a := range args {
		out[i] = resolveMCPTemplate(a, cfg)
	}
	return resolveMCPTemplate(cmd, cfg), out
}

// commandLine: comando exato pra mostrar na aprovação (aspas onde precisa).
func mcpCommandLine(command string, args []string) string {
	if command == "" {
		return ""
	}
	parts := []string{command}
	parts = append(parts, args...)
	for i, p := range parts {
		if p == "" || strings.ContainsAny(p, " \t\"'") {
			parts[i] = strconv.Quote(p)
		}
	}
	return strings.Join(parts, " ")
}

// ---------- checagem de requisitos (de verdade, com cache curto) ----------

// mcpReqChecker é injetável nos testes (mock de requisitos).
var mcpReqChecker = checkMCPRequirement

var (
	mcpReqCacheMu sync.Mutex
	mcpReqCache   = map[string]struct {
		req mcpRequirement
		at  time.Time
	}{}
)

func clearMCPReqCache() {
	mcpReqCacheMu.Lock()
	mcpReqCache = map[string]struct {
		req mcpRequirement
		at  time.Time
	}{}
	mcpReqCacheMu.Unlock()
}

// requisitos que mudam rápido (servidor aberto, env preenchida) não cacheiam
func mcpReqCacheable(id string) bool {
	return id != "ghidra-server" && id != "blender-addon" && id != "blender" && id != "roblox-studio" && !strings.HasPrefix(id, "env:")
}

func mcpRequirementFor(id string, cfg *Config, def *mcpCatalogDef) mcpRequirement {
	if mcpReqCacheable(id) {
		mcpReqCacheMu.Lock()
		if hit, ok := mcpReqCache[id]; ok && time.Since(hit.at) < 30*time.Second {
			mcpReqCacheMu.Unlock()
			return hit.req
		}
		mcpReqCacheMu.Unlock()
	}
	req := mcpReqChecker(id, cfg, def)
	if mcpReqCacheable(id) {
		mcpReqCacheMu.Lock()
		mcpReqCache[id] = struct {
			req mcpRequirement
			at  time.Time
		}{req, time.Now()}
		mcpReqCacheMu.Unlock()
	}
	return req
}

func mcpRequirements(cfg *Config, def *mcpCatalogDef) []mcpRequirement {
	out := []mcpRequirement{}
	for _, id := range def.ReqIDs {
		out = append(out, mcpRequirementFor(id, cfg, def))
	}
	return out
}

func mcpMissing(reqs []mcpRequirement) []mcpRequirement {
	out := []mcpRequirement{}
	for _, r := range reqs {
		if !r.OK {
			out = append(out, r)
		}
	}
	return out
}

func runVersionCmd(name string, args ...string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, _ := hiddenCmdContext(ctx, path, args...).CombinedOutput()
	return strings.TrimSpace(string(out))
}

var semverRe = regexp.MustCompile(`(\d+)\.(\d+)\.(\d+)`)

func parseSemver(s string) (int, int, int, bool) {
	m := semverRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, 0, false
	}
	a, _ := strconv.Atoi(m[1])
	b, _ := strconv.Atoi(m[2])
	c, _ := strconv.Atoi(m[3])
	return a, b, c, true
}

func semverAtLeast(s string, want [3]int) bool {
	a, b, c, ok := parseSemver(s)
	if !ok {
		return false
	}
	got := [3]int{a, b, c}
	for i := 0; i < 3; i++ {
		if got[i] != want[i] {
			return got[i] > want[i]
		}
	}
	return true
}

// REA pede Node 22+ nas linhas 22.23.4+ / 24.22.1+ / 26.12.1+.
func node22OK(version string) bool {
	a, _, _, ok := parseSemver(version)
	if !ok || a < 22 {
		return false
	}
	switch a {
	case 22:
		return semverAtLeast(version, [3]int{22, 23, 4})
	case 24:
		return semverAtLeast(version, [3]int{24, 22, 1})
	case 26:
		return semverAtLeast(version, [3]int{26, 12, 1})
	default:
		return true // 23, 25, 27+...
	}
}

func javaMajor(versionOut string) int {
	// openjdk version "21.0.5" / java version "1.8.0_402"
	m := regexp.MustCompile(`version "(\d+)(?:\.(\d+))?`).FindStringSubmatch(versionOut)
	if m == nil {
		if a, _, _, ok := parseSemver(versionOut); ok {
			return a
		}
		return 0
	}
	major, _ := strconv.Atoi(m[1])
	if major == 1 && m[2] != "" { // esquema antigo 1.8 = Java 8
		major, _ = strconv.Atoi(m[2])
	}
	return major
}

func findGhidraDir() string {
	if v := os.Getenv("GHIDRA_INSTALL_DIR"); v != "" {
		if st, err := os.Stat(v); err == nil && st.IsDir() {
			return v
		}
		return ""
	}
	home, _ := os.UserHomeDir()
	patterns := []string{
		filepath.Join(home, "ghidra*"),
		filepath.Join(home, "Ghidra*"),
		"/opt/ghidra*",
		"/usr/local/ghidra*",
		"/Applications/ghidra*",
	}
	if runtime.GOOS == "windows" {
		patterns = append(patterns, `C:\ghidra*`, `C:\Program Files\ghidra*`, filepath.Join(home, "Downloads", "ghidra*"))
	}
	for _, p := range patterns {
		matches, _ := filepath.Glob(p)
		sort.Strings(matches)
		for _, m := range matches {
			if st, err := os.Stat(m); err == nil && st.IsDir() {
				return m
			}
		}
	}
	return ""
}

func findChrome() string {
	for _, name := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		filepath.Join(home, `AppData\Local\Google\Chrome\Application\chrome.exe`),
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func checkMCPRequirement(id string, cfg *Config, def *mcpCatalogDef) mcpRequirement {
	look := func(name string) (string, bool) {
		p, err := exec.LookPath(name)
		return p, err == nil
	}
	switch {
	case id == "node18" || id == "node22":
		label, guia := "Node.js 18+", "Instale o Node.js (LTS) e reabra o FreeCode."
		if id == "node22" {
			label = "Node.js 22+ (22.23.4+ / 24.22.1+ / 26.12.1+)"
			guia = "O REA pede Node 22 ou mais novo nessas versões. Instale/atualize o Node.js (LTS) e reabra o FreeCode."
		}
		req := mcpRequirement{ID: id, Label: label, Guia: guia, URL: "https://nodejs.org"}
		if _, ok := look("node"); !ok {
			req.Detalhe = "node não encontrado no PATH"
			return req
		}
		v := runVersionCmd("node", "--version")
		req.Detalhe = "encontrado: " + v
		if id == "node18" {
			req.OK = semverAtLeast(v, [3]int{18, 0, 0})
		} else {
			req.OK = node22OK(v)
		}
		if !req.OK {
			req.Detalhe += " (versão antiga demais)"
		}
		return req
	case id == "npx":
		req := mcpRequirement{ID: id, Label: "npx (vem com o Node.js)", Guia: "O npx vem junto com o Node.js. Instale o Node e reabra o FreeCode.", URL: "https://nodejs.org"}
		if p, ok := look("npx"); ok {
			req.OK, req.Detalhe = true, p
		} else {
			req.Detalhe = "npx não encontrado no PATH"
		}
		return req
	case id == "uvx":
		req := mcpRequirement{ID: id, Label: "uv (comando uvx)", Guia: "Instale o uv (gerenciador Python da Astral) e reabra o FreeCode.", URL: "https://docs.astral.sh/uv/getting-started/installation/"}
		if p, ok := look("uvx"); ok {
			req.OK, req.Detalhe = true, p
		} else {
			req.Detalhe = "uvx não encontrado no PATH"
		}
		return req
	case id == "docker":
		req := mcpRequirement{ID: id, Label: "Docker", Guia: "Instale o Docker Desktop e deixe ele aberto/rodando.", URL: "https://www.docker.com/products/docker-desktop/"}
		if p, ok := look("docker"); ok {
			req.OK, req.Detalhe = true, p+" (o Docker precisa estar rodando)"
		} else {
			req.Detalhe = "docker não encontrado no PATH"
		}
		return req
	case id == "git":
		req := mcpRequirement{ID: id, Label: "Git", Guia: "Instale o Git e reabra o FreeCode.", URL: "https://git-scm.com/downloads"}
		if p, ok := look("git"); ok {
			req.OK, req.Detalhe = true, p
		} else {
			req.Detalhe = "git não encontrado no PATH"
		}
		return req
	case id == "java21":
		req := mcpRequirement{ID: id, Label: "JDK 21+", Guia: "O Ghidra 12.1.x pede JDK 21 (64 bits). Instale um JDK 21+ e confira com: java -version", URL: "https://adoptium.net"}
		if _, ok := look("java"); !ok {
			req.Detalhe = "java não encontrado no PATH"
			return req
		}
		out := runVersionCmd("java", "-version")
		first := strings.SplitN(out, "\n", 2)[0]
		req.Detalhe = "encontrado: " + first
		req.OK = javaMajor(out) >= 21
		if !req.OK {
			req.Detalhe += " (precisa ser 21 ou mais novo)"
		}
		return req
	case id == "ghidra":
		req := mcpRequirement{ID: id, Label: "Ghidra 12.1.x instalado", Guia: "Baixe o Ghidra 12.1.x, extraia a pasta e, se ela não for encontrada sozinha, defina GHIDRA_INSTALL_DIR apontando pra ela.", URL: "https://github.com/NationalSecurityAgency/ghidra/releases"}
		if dir := findGhidraDir(); dir != "" {
			req.OK, req.Detalhe = true, dir
		} else {
			req.Detalhe = "nenhuma pasta do Ghidra encontrada (GHIDRA_INSTALL_DIR não definida)"
		}
		return req
	case id == "ghidra-server":
		req := mcpRequirement{ID: id, Label: "Ghidra aberto com a extensão GhidraMCP (porta 8080)", Guia: "Instale a extensão GhidraMCP no Ghidra (File → Install Extensions), reinicie o Ghidra e abra um projeto — o servidor sobe em http://127.0.0.1:8080/.", URL: "https://github.com/LaurieWired/GhidraMCP"}
		client := &http.Client{Timeout: 800 * time.Millisecond}
		resp, err := client.Get("http://127.0.0.1:8080/")
		if err == nil {
			resp.Body.Close()
			req.OK, req.Detalhe = true, "respondendo em http://127.0.0.1:8080/"
		} else {
			req.Detalhe = "nada respondendo em http://127.0.0.1:8080/ (Ghidra fechado ou extensão não instalada)"
		}
		return req
	case id == "chrome":
		req := mcpRequirement{ID: id, Label: "Google Chrome", Guia: "Instale o Google Chrome.", URL: "https://www.google.com/chrome/"}
		if p := findChrome(); p != "" {
			req.OK, req.Detalhe = true, p
		} else {
			req.Detalhe = "Chrome não encontrado"
		}
		return req
	case id == "blender":
		req := mcpRequirement{ID: id, Label: "Blender 3.0+ instalado", Guia: "Instale o Blender grátis e deixe ele aberto ao usar.", URL: "https://www.blender.org/download/"}
		if p := findBlender(); p != "" {
			req.OK, req.Detalhe = true, p
		} else {
			req.Detalhe = "Blender não encontrado neste PC"
		}
		return req
	case id == "blender-addon":
		req := mcpRequirement{ID: id, Label: "Addon do Blender ligado (porta 9876)", Guia: "No Blender: Edit → Preferences → Add-ons → ligue \"Interface: MCP for Blender\". Depois aperte N na tela 3D, abra a aba MCP for Blender e clique em Start MCP Server.", URL: "https://github.com/ahujasid/mcp-for-blender"}
		if blenderAddonListening() {
			req.OK, req.Detalhe = true, "respondendo em 127.0.0.1:9876"
		} else {
			req.Detalhe = "nada respondendo em 127.0.0.1:9876 (Blender fechado ou addon desligado)"
		}
		return req
	case id == "roblox-studio":
		req := mcpRequirement{ID: id, Label: "Roblox Studio atualizado com \"Enable Studio as MCP server\" ligado", Guia: "Abra o Roblox Studio atualizado, vá em Assistant → ⋯ → Manage MCP Servers e ligue \"Enable Studio as MCP server\". Deixe o Studio aberto ao usar.", URL: "https://create.roblox.com/docs/studio/mcp"}
		switch runtime.GOOS {
		case "windows":
			bat := filepath.Join(os.Getenv("LOCALAPPDATA"), "Roblox", "mcp.bat")
			if _, err := os.Stat(bat); err == nil {
				req.OK, req.Detalhe = true, bat
			} else {
				req.Detalhe = "não achei " + bat + " (atualize o Studio e ligue o MCP nele)"
			}
		case "darwin":
			bin := "/Applications/RobloxStudio.app/Contents/MacOS/StudioMCP"
			if _, err := os.Stat(bin); err == nil {
				req.OK, req.Detalhe = true, bin
			} else {
				req.Detalhe = "não achei " + bin + " (atualize o Studio e ligue o MCP nele)"
			}
		default:
			req.Detalhe = "indisponível no Linux: o Roblox Studio só existe pra Windows e macOS"
		}
		return req
	case strings.HasPrefix(id, "env:"):
		key := strings.TrimPrefix(id, "env:")
		req := mcpRequirement{ID: id, Label: "Variável " + key + " preenchida", Guia: "Preencha " + key + " ao instalar (fica só no seu config local; nunca é devolvida pra tela)."}
		if os.Getenv(key) != "" {
			req.OK, req.Detalhe = true, "presente no ambiente do sistema"
			return req
		}
		if cfg != nil && def != nil {
			for _, s := range cfg.MCPServers {
				if s.CatalogID == def.ID && s.Env[key] != "" {
					req.OK, req.Detalhe = true, "já preenchida neste servidor"
					return req
				}
			}
		}
		req.Detalhe = key + " ainda não preenchida"
		return req
	default:
		return mcpRequirement{ID: id, Label: id, Guia: "", OK: false, Detalhe: "requisito desconhecido"}
	}
}

// ---------- instalar / testar / status ----------

func findMCPServer(cfg *Config, name string) (int, *MCPServerCfg) {
	for i := range cfg.MCPServers {
		if cfg.MCPServers[i].Name == name {
			return i, &cfg.MCPServers[i]
		}
	}
	return -1, nil
}

// upsertMCPServer adiciona ou atualiza pelo nome e salva.
func upsertMCPServer(cfg *Config, srv MCPServerCfg) error {
	if i, _ := findMCPServer(cfg, srv.Name); i >= 0 {
		cfg.MCPServers[i] = srv
	} else {
		cfg.MCPServers = append(cfg.MCPServers, srv)
	}
	return cfg.save()
}

// testMCPServer sobe (ou reusa) o servidor e lista as ferramentas, com
// prazo pra rota não travar num download longo do npx/uvx: se passar do
// prazo, a subida continua em segundo plano e o status mostra depois.
var mcpTestWait = 60 * time.Second

func testMCPServer(srv MCPServerCfg) (tools []string, errText string) {
	type res struct {
		client *mcpClient
		err    error
	}
	ch := make(chan res, 1)
	go func() {
		c, err := getMCPClient(srv)
		ch <- res{c, err}
	}()
	select {
	case r := <-ch:
		if r.err != nil {
			return []string{}, r.err.Error()
		}
		tools = []string{}
		for _, t := range r.client.tools {
			tools = append(tools, t.Name)
		}
		return tools, ""
	case <-time.After(mcpTestWait):
		return []string{}, "ainda iniciando (primeira vez pode baixar o pacote; confira o status em instantes)"
	}
}

// installedMCPView: um servidor configurado + status, sem valores de env.
func installedMCPView(srv MCPServerCfg) map[string]any {
	st := mcpStatus(srv.Name)
	args := srv.Args
	if args == nil {
		args = []string{}
	}
	return map[string]any{
		"name":        srv.Name,
		"catalogId":   srv.CatalogID,
		"command":     srv.Command,
		"args":        args,
		"commandLine": mcpCommandLine(srv.Command, args),
		"envKeys":     envKeysOf(srv.Env),
		"disabled":    srv.Disabled,
		"approved":    srv.Approved,
		"running":     st["running"],
		"starting":    st["starting"],
		"tools":       st["tools"],
		"error":       st["error"],
	}
}

func catalogEntryView(cfg *Config, def *mcpCatalogDef) map[string]any {
	cmd, args := def.resolvedCommand(cfg)
	reqs := mcpRequirements(cfg, def)
	installed := false
	enabled := false
	for _, s := range cfg.MCPServers {
		if s.CatalogID == def.ID {
			installed = true
			enabled = !s.Disabled
		}
	}
	envKeys := def.EnvKeys
	if envKeys == nil {
		envKeys = []string{}
	}
	if args == nil {
		args = []string{}
	}
	return map[string]any{
		"id":           def.ID,
		"name":         def.Name,
		"description":  def.Description,
		"desc":         def.Description,
		"category":     def.Category,
		"command":      cmd,
		"args":         args,
		"commandLine":  mcpCommandLine(cmd, args),
		"envKeys":      envKeys,
		"source":       def.Source,
		"note":         def.Note,
		"setupChoice":  def.SetupChoice,
		"requirements": reqs,
		"missing":      mcpMissing(reqs),
		"installed":    installed,
		"enabled":      enabled,
	}
}

// installCatalogMCP configura (templates resolvidos), salva e tenta
// testar. Requisito faltando não impede: volta em missing + erro.
// Pressupõe aprovação já conferida por quem chamou.
// mcpInstallMu: uma instalação por vez — clique duplo/poll nunca
// dispara dois npx/uvx ao mesmo tempo.
var mcpInstallMu sync.Mutex

func installCatalogMCP(cfg *Config, id string, env map[string]string) map[string]any {
	mcpInstallMu.Lock()
	defer mcpInstallMu.Unlock()
	def := mcpCatalogByID(id)
	if def == nil {
		return map[string]any{"ok": false, "id": id, "installed": false,
			"error": "MCP não encontrado no catálogo: " + id, "missing": []mcpRequirement{}, "tools": []string{}}
	}
	cmd, args := def.resolvedCommand(cfg)
	reqs := mcpRequirements(cfg, def)
	missing := mcpMissing(reqs)
	if cmd == "" {
		// ex.: Roblox Studio no Linux — não existe comando pra configurar.
		return map[string]any{"ok": false, "id": id, "name": def.ID, "installed": false,
			"command": cmd, "args": args, "commandLine": "", "source": def.Source,
			"missing": missing, "tools": []string{},
			"error": "indisponível neste sistema: " + firstMissingDetalhe(missing)}
	}
	// env: mantém o que já estava, aplica o novo (valor vazio apaga a chave)
	merged := map[string]string{}
	if _, old := findMCPServer(cfg, def.ID); old != nil {
		for k, v := range old.Env {
			merged[k] = v
		}
	}
	for k, v := range env {
		if v == "" {
			delete(merged, k)
		} else {
			merged[k] = v
		}
	}
	if len(merged) == 0 {
		merged = nil
	}
	srv := MCPServerCfg{
		Name: def.ID, Command: cmd, Args: args, Env: merged,
		Disabled: false, CatalogID: def.ID, Approved: true,
	}
	if err := upsertMCPServer(cfg, srv); err != nil {
		return map[string]any{"ok": false, "id": id, "name": def.ID, "installed": false,
			"command": cmd, "args": args, "commandLine": mcpCommandLine(cmd, args), "source": def.Source,
			"missing": missing, "tools": []string{}, "error": "não consegui salvar a configuração: " + err.Error()}
	}
	// requisitos de env podem ter acabado de ser preenchidos: recheca
	reqs = mcpRequirements(cfg, def)
	missing = mcpMissing(reqs)
	tools, errText := testMCPServer(srv)
	st := mcpStatus(srv.Name)
	return map[string]any{
		"ok": errText == "", "id": id, "name": srv.Name, "installed": true,
		"command": cmd, "args": args, "commandLine": mcpCommandLine(cmd, args),
		"source": def.Source, "envKeys": envKeysOf(merged),
		"missing": missing, "requirements": reqs,
		"running": st["running"], "starting": st["starting"],
		"tools": tools, "error": errText,
	}
}

func firstMissingDetalhe(missing []mcpRequirement) string {
	if len(missing) > 0 && missing[0].Detalhe != "" {
		return missing[0].Detalhe
	}
	return "requisito faltando"
}

// approvalNeededView: resposta 400 pedindo aprovação, com o comando exato.
func approvalNeededView(cfg *Config, def *mcpCatalogDef) map[string]any {
	cmd, args := def.resolvedCommand(cfg)
	reqs := mcpRequirements(cfg, def)
	return map[string]any{
		"ok": false, "needsApproval": true, "id": def.ID, "name": def.ID,
		"error":        "instalação precisa da sua aprovação: confira o comando exato e aprove pra continuar",
		"command":      cmd,
		"args":         args,
		"commandLine":  mcpCommandLine(cmd, args),
		"source":       def.Source,
		"note":         def.Note,
		"envKeys":      def.EnvKeys,
		"requirements": reqs,
		"missing":      mcpMissing(reqs),
	}
}

var envKeyRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func validEnvMap(env map[string]string) string {
	for k := range env {
		if !envKeyRe.MatchString(k) {
			return "nome de variável inválido: " + k
		}
	}
	return ""
}

// ---------- importar MCP (colar JSON ou linha de comando) ----------

var mcpNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)

// caracteres de shell perigosos fora de aspas: recusar explicando.
func dangerousShellChar(s string) string {
	inSingle, inDouble := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'' && !inDouble:
			inSingle = !inSingle
		case c == '"' && !inSingle:
			inDouble = !inDouble
		case inSingle || inDouble:
			// dentro de aspas é só texto, não executa nada
		case c == ';' || c == '&' || c == '|' || c == '`' || c == '>' || c == '<' || c == '\n':
			return string(c)
		case c == '$' && i+1 < len(s) && s[i+1] == '(':
			return "$("
		}
	}
	return ""
}

func validateImportedServer(srv MCPServerCfg) error {
	if !mcpNameRe.MatchString(srv.Name) {
		return fmt.Errorf("nome de servidor inválido %q: use letras, números, ponto, hífen ou sublinhado (até 64 caracteres)", srv.Name)
	}
	if strings.TrimSpace(srv.Command) == "" {
		return fmt.Errorf("servidor %q sem comando: informe o comando que sobe o MCP (ex.: npx)", srv.Name)
	}
	if bad := dangerousShellChar(srv.Command); bad != "" {
		return fmt.Errorf("comando do servidor %q tem %q, que é caractere de shell perigoso — o FreeCode roda o comando direto, sem shell; cole só o comando do MCP, sem encadear outros", srv.Name, bad)
	}
	if msg := validEnvMap(srv.Env); msg != "" {
		return fmt.Errorf("servidor %q: %s", srv.Name, msg)
	}
	return nil
}

// splitCommandLine: divide respeitando aspas simples e duplas.
func splitCommandLine(s string) ([]string, error) {
	var parts []string
	var cur strings.Builder
	inSingle, inDouble, has := false, false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\'' && !inDouble:
			inSingle = !inSingle
			has = true
		case c == '"' && !inSingle:
			inDouble = !inDouble
			has = true
		case (c == ' ' || c == '\t') && !inSingle && !inDouble:
			if has {
				parts = append(parts, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteByte(c)
			has = true
		}
	}
	if inSingle || inDouble {
		return nil, fmt.Errorf("aspas não fechadas na linha de comando — confira e cole de novo")
	}
	if has {
		parts = append(parts, cur.String())
	}
	return parts, nil
}

// deriveMCPName: nome legível a partir do pacote/comando colado.
func deriveMCPName(command string, args []string) string {
	clean := func(s string) string {
		s = strings.TrimPrefix(s, "@")
		if i := strings.LastIndex(s, "/"); i >= 0 {
			s = s[i+1:]
		}
		s = strings.TrimPrefix(s, "server-")
		s = strings.TrimSuffix(s, "-mcp")
		s = strings.TrimSuffix(s, "@latest")
		if i := strings.LastIndex(s, "@"); i > 0 {
			s = s[:i]
		}
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
				b.WriteRune(r)
			} else {
				b.WriteRune('-')
			}
		}
		return strings.Trim(b.String(), "-.")
	}
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		if n := clean(a); n != "" && n != "mcp" {
			return n
		}
	}
	base := filepath.Base(command)
	base = strings.TrimSuffix(base, ".exe")
	if n := clean(base); n != "" {
		return n
	}
	return "importado"
}

type importedMCPJSON struct {
	Name    string            `json:"name"`
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

// parseMCPImport aceita: {"mcpServers":{...}}, {"servers":{...}},
// objeto único {"command":...} ou uma linha de comando solta.
func parseMCPImport(text, nameHint string) ([]MCPServerCfg, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("cole o JSON do MCP ou a linha de comando pra importar")
	}
	if strings.HasPrefix(text, "{") {
		var root map[string]json.RawMessage
		if err := json.Unmarshal([]byte(text), &root); err != nil {
			return nil, fmt.Errorf("JSON inválido: %v — confira vírgulas e aspas e cole de novo", err)
		}
		for _, key := range []string{"mcpServers", "servers"} {
			if raw, ok := root[key]; ok {
				var byName map[string]importedMCPJSON
				if err := json.Unmarshal(raw, &byName); err != nil {
					return nil, fmt.Errorf("JSON inválido dentro de %q: %v", key, err)
				}
				if len(byName) == 0 {
					return nil, fmt.Errorf("nenhum servidor dentro de %q", key)
				}
				names := make([]string, 0, len(byName))
				for n := range byName {
					names = append(names, n)
				}
				sort.Strings(names)
				out := []MCPServerCfg{}
				for _, n := range names {
					j := byName[n]
					srv := MCPServerCfg{Name: n, Command: j.Command, Args: j.Args, Env: j.Env}
					if err := validateImportedServer(srv); err != nil {
						return nil, err
					}
					out = append(out, srv)
				}
				return out, nil
			}
		}
		var single importedMCPJSON
		if err := json.Unmarshal([]byte(text), &single); err != nil {
			return nil, fmt.Errorf("JSON inválido: %v", err)
		}
		if single.Command == "" {
			return nil, fmt.Errorf("não achei servidores nesse JSON: use o formato {\"mcpServers\": {\"nome\": {\"command\": \"...\", \"args\": [...]}}} ou um objeto único com \"command\"")
		}
		name := single.Name
		if name == "" {
			name = nameHint
		}
		if name == "" {
			name = deriveMCPName(single.Command, single.Args)
		}
		srv := MCPServerCfg{Name: name, Command: single.Command, Args: single.Args, Env: single.Env}
		if err := validateImportedServer(srv); err != nil {
			return nil, err
		}
		return []MCPServerCfg{srv}, nil
	}
	// linha de comando solta
	if bad := dangerousShellChar(text); bad != "" {
		return nil, fmt.Errorf("a linha tem %q fora de aspas, que é caractere de shell perigoso — cole só o comando do MCP, sem encadear outros comandos (sem ;, &, |, `, $(), > ou <)", bad)
	}
	parts, err := splitCommandLine(text)
	if err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("cole o JSON do MCP ou a linha de comando pra importar")
	}
	name := nameHint
	if name == "" {
		name = deriveMCPName(parts[0], parts[1:])
	}
	srv := MCPServerCfg{Name: name, Command: parts[0], Args: parts[1:]}
	if err := validateImportedServer(srv); err != nil {
		return nil, err
	}
	return []MCPServerCfg{srv}, nil
}

// importPreviewView: prévia sem salvar e sem valores de env.
func importPreviewView(servers []MCPServerCfg) []map[string]any {
	out := []map[string]any{}
	for _, s := range servers {
		args := s.Args
		if args == nil {
			args = []string{}
		}
		out = append(out, map[string]any{
			"name":        s.Name,
			"command":     s.Command,
			"args":        args,
			"commandLine": mcpCommandLine(s.Command, args),
			"envKeys":     envKeysOf(s.Env),
		})
	}
	return out
}

// ---------- rotas ----------

func writeMCPError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}

func mcpCatalogPayload(cfg *Config) map[string]any {
	entries := []map[string]any{}
	for i := range mcpCatalogDefs {
		entries = append(entries, catalogEntryView(cfg, &mcpCatalogDefs[i]))
	}
	installed := []map[string]any{}
	for _, srv := range cfg.MCPServers {
		installed = append(installed, installedMCPView(srv))
	}
	return map[string]any{
		"ok":           true,
		"version":      Version,
		"mcpSetupDone": cfg.MCPSetupDone,
		"setupChoices": []map[string]any{
			{"id": "none", "label": "Nenhum por enquanto", "description": "Começar sem MCP; dá pra adicionar depois na loja."},
			{"id": "rea", "label": "REA", "description": "Engenharia reversa assistida por IA (precisa de Node 22+)."},
			{"id": "ghidra", "label": "Ghidra", "description": "GhidraMCP: controlar o Ghidra pela IA (precisa de uv, JDK 21+ e Ghidra 12.1.x com a extensão)."},
			{"id": "rea+ghidra", "label": "REA + Ghidra", "description": "Os dois de engenharia reversa juntos."},
		},
		"entries":   entries,
		"installed": installed,
	}
}

// remoteMCPCatalog: celular pareado vê status dos MCPs do PC (só leitura).
func (s *server) remoteMCPCatalog(w http.ResponseWriter, r *http.Request) {
	if s.remoteAuth(r) == nil {
		remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
		return
	}
	writeJSON(w, mcpCatalogPayload(s.cfg))
}

func registerV11Routes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v11/mcp/catalog", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, mcpCatalogPayload(s.cfg))
	})

	// Instalar da loja: exige aprovação vendo o comando exato.
	mux.HandleFunc("/api/v11/mcp/install", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID       string            `json:"id"`
			Approved bool              `json:"approved"`
			Env      map[string]string `json:"env"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.ID == "" {
			writeMCPError(w, 400, "informe o id do MCP do catálogo")
			return
		}
		def := mcpCatalogByID(in.ID)
		if def == nil {
			writeMCPError(w, 404, "MCP não encontrado no catálogo: "+in.ID)
			return
		}
		if msg := validEnvMap(in.Env); msg != "" {
			writeMCPError(w, 400, msg)
			return
		}
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(approvalNeededView(s.cfg, def))
			return
		}
		writeJSON(w, installCatalogMCP(s.cfg, in.ID, in.Env))
	})

	// Ligar/desligar: ativar exige aprovação; desativar mata o processo.
	mux.HandleFunc("/api/v11/mcp/toggle", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Enabled  bool   `json:"enabled"`
			Approved bool   `json:"approved"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Name == "" {
			writeMCPError(w, 400, "informe o nome do servidor MCP")
			return
		}
		i, srv := findMCPServer(s.cfg, in.Name)
		if i < 0 {
			writeMCPError(w, 404, "servidor MCP não encontrado: "+in.Name)
			return
		}
		if in.Enabled && !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "needsApproval": true, "name": srv.Name,
				"error":       "ativar precisa da sua aprovação: confira o comando exato e aprove pra continuar",
				"command":     srv.Command,
				"args":        srv.Args,
				"commandLine": mcpCommandLine(srv.Command, srv.Args),
				"envKeys":     envKeysOf(srv.Env),
			})
			return
		}
		srv.Disabled = !in.Enabled
		if in.Enabled {
			srv.Approved = true
		}
		updated := *srv
		if err := s.cfg.save(); err != nil {
			writeMCPError(w, 500, "não consegui salvar: "+err.Error())
			return
		}
		if !in.Enabled {
			stopMCPClient(in.Name)
			view := installedMCPView(updated)
			view["ok"] = true
			writeJSON(w, view)
			return
		}
		tools, errText := testMCPServer(updated)
		view := installedMCPView(updated)
		view["ok"] = errText == ""
		view["tools"] = tools
		view["error"] = errText
		writeJSON(w, view)
	})

	// Remover: mata o processo e apaga da config.
	mux.HandleFunc("/api/v11/mcp/remove", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name string `json:"name"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Name == "" {
			writeMCPError(w, 400, "informe o nome do servidor MCP")
			return
		}
		i, _ := findMCPServer(s.cfg, in.Name)
		if i < 0 {
			writeMCPError(w, 404, "servidor MCP não encontrado: "+in.Name)
			return
		}
		stopMCPClient(in.Name)
		s.cfg.MCPServers = append(s.cfg.MCPServers[:i], s.cfg.MCPServers[i+1:]...)
		if err := s.cfg.save(); err != nil {
			writeMCPError(w, 500, "não consegui salvar: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "removed": in.Name})
	})

	// Testar: por nome (configurado) ou comando avulso {command,args,env}.
	mux.HandleFunc("/api/v11/mcp/test", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name    string            `json:"name"`
			Command string            `json:"command"`
			Args    []string          `json:"args"`
			Env     map[string]string `json:"env"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeMCPError(w, 400, "json inválido")
			return
		}
		if msg := validEnvMap(in.Env); msg != "" {
			writeMCPError(w, 400, msg)
			return
		}
		if in.Command == "" {
			_, srv := findMCPServer(s.cfg, in.Name)
			if srv == nil {
				writeMCPError(w, 404, "servidor MCP não encontrado: "+in.Name)
				return
			}
			tools, errText := testMCPServer(*srv)
			view := installedMCPView(*srv)
			view["ok"] = errText == ""
			view["tools"] = tools
			view["error"] = errText
			writeJSON(w, view)
			return
		}
		// Avulso: nome temporário único e para o processo depois do teste.
		tmpName := fmt.Sprintf("__teste__%d", time.Now().UnixNano())
		srv := MCPServerCfg{Name: tmpName, Command: in.Command, Args: in.Args, Env: in.Env}
		tools, errText := testMCPServer(srv)
		stopMCPClient(tmpName)
		args := in.Args
		if args == nil {
			args = []string{}
		}
		writeJSON(w, map[string]any{
			"ok": errText == "", "name": in.Name, "command": in.Command, "args": args,
			"commandLine": mcpCommandLine(in.Command, args),
			"envKeys":     envKeysOf(in.Env), "tools": tools, "error": errText,
		})
	})

	// Importar: prévia sem salvar (JSON padrão ou linha de comando).
	mux.HandleFunc("/api/v11/mcp/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text string `json:"text"`
			Name string `json:"name"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeMCPError(w, 400, "json inválido")
			return
		}
		servers, err := parseMCPImport(in.Text, in.Name)
		if err != nil {
			writeMCPError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "servers": importPreviewView(servers)})
	})

	// Importar de verdade: exige aprovação. Aceita {servers:[...]} ou
	// {text:"..."} (re-parseia no servidor, assim os valores de env do
	// JSON colado são salvos sem nunca serem devolvidos pra tela).
	mux.HandleFunc("/api/v11/mcp/import/apply", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Text     string         `json:"text"`
			Name     string         `json:"name"`
			Servers  []MCPServerCfg `json:"servers"`
			Approved bool           `json:"approved"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeMCPError(w, 400, "json inválido")
			return
		}
		servers := in.Servers
		if in.Text != "" {
			parsed, err := parseMCPImport(in.Text, in.Name)
			if err != nil {
				writeMCPError(w, 400, err.Error())
				return
			}
			servers = parsed
		}
		if len(servers) == 0 {
			writeMCPError(w, 400, "nenhum servidor pra importar")
			return
		}
		for _, srv := range servers {
			if err := validateImportedServer(srv); err != nil {
				writeMCPError(w, 400, err.Error())
				return
			}
		}
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "needsApproval": true,
				"error":   "importar precisa da sua aprovação: confira os comandos exatos e aprove pra continuar",
				"servers": importPreviewView(servers),
			})
			return
		}
		results := []map[string]any{}
		for _, srv := range servers {
			srv.Approved = true
			srv.CatalogID = "" // importado, não veio da loja
			if err := upsertMCPServer(s.cfg, srv); err != nil {
				writeMCPError(w, 500, "não consegui salvar: "+err.Error())
				return
			}
			if srv.Disabled {
				stopMCPClient(srv.Name)
				view := installedMCPView(srv)
				view["ok"] = true
				results = append(results, view)
				continue
			}
			tools, errText := testMCPServer(srv)
			view := installedMCPView(srv)
			view["ok"] = errText == ""
			view["tools"] = tools
			view["error"] = errText
			results = append(results, view)
		}
		writeJSON(w, map[string]any{"ok": true, "servers": results})
	})

	// Primeira instalação: Nenhum / REA / Ghidra / REA+Ghidra (+ extras da loja).
	mux.HandleFunc("/api/v11/setup/mcps", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Choice   string                       `json:"choice"`
			IDs      []string                     `json:"ids"`
			Env      map[string]map[string]string `json:"env"` // opcional: env por id
			Approved bool                         `json:"approved"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeMCPError(w, 400, "json inválido")
			return
		}
		var ids []string
		switch in.Choice {
		case "", "none":
		case "rea":
			ids = append(ids, "rea")
		case "ghidra":
			ids = append(ids, "ghidra")
		case "rea+ghidra":
			ids = append(ids, "rea", "ghidra")
		default:
			writeMCPError(w, 400, "escolha inválida: use none, rea, ghidra ou rea+ghidra")
			return
		}
		seen := map[string]bool{}
		ordered := []string{}
		for _, id := range append(ids, in.IDs...) {
			if mcpCatalogByID(id) == nil {
				writeMCPError(w, 400, "MCP não encontrado no catálogo: "+id)
				return
			}
			if !seen[id] {
				seen[id] = true
				ordered = append(ordered, id)
			}
		}
		if len(ordered) > 0 && !in.Approved {
			previews := []map[string]any{}
			for _, id := range ordered {
				previews = append(previews, approvalNeededView(s.cfg, mcpCatalogByID(id)))
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "needsApproval": true,
				"error":   "instalar os MCPs escolhidos precisa da sua aprovação: confira os comandos exatos e aprove pra continuar",
				"servers": previews,
			})
			return
		}
		results := []map[string]any{}
		for _, id := range ordered {
			results = append(results, installCatalogMCP(s.cfg, id, in.Env[id]))
		}
		s.cfg.MCPSetupDone = true
		if err := s.cfg.save(); err != nil {
			writeMCPError(w, 500, "não consegui salvar: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok": true, "choice": in.Choice, "mcpSetupDone": true, "results": results,
		})
	})
}

// ---------- CLI: freecode mcp list|add|remove|test ----------

var (
	mcpCLIIn  io.Reader = os.Stdin
	mcpCLIOut io.Writer = os.Stdout
)

func runMCPCommand(args []string) int {
	out := mcpCLIOut
	usage := func() int {
		fmt.Fprintln(out, "Uso:")
		fmt.Fprintln(out, "  freecode mcp list                 catálogo da loja + instalados e status")
		fmt.Fprintln(out, "  freecode mcp add <id> [--yes]     instala um MCP do catálogo (ex.: rea, ghidra)")
		fmt.Fprintln(out, "      [--env CHAVE=valor ...]       variável de ambiente do servidor (ex.: token)")
		fmt.Fprintln(out, "  freecode mcp remove <nome>        remove um servidor configurado")
		fmt.Fprintln(out, "  freecode mcp test <nome>          sobe o servidor e lista as ferramentas")
		return 2
	}
	if len(args) == 0 {
		return usage()
	}
	cfg := loadConfig()
	switch args[0] {
	case "list", "ls":
		fmt.Fprintln(out, "Loja de MCPs (freecode mcp add <id>):")
		for i := range mcpCatalogDefs {
			def := &mcpCatalogDefs[i]
			view := catalogEntryView(cfg, def)
			mark := " "
			if view["installed"].(bool) {
				mark = "✓"
			}
			fmt.Fprintf(out, "  %s %-20s %s\n", mark, def.ID, def.Name)
			fmt.Fprintf(out, "      comando: %s\n", view["commandLine"])
			if missing := view["missing"].([]mcpRequirement); len(missing) > 0 {
				labels := []string{}
				for _, m := range missing {
					labels = append(labels, m.Label)
				}
				fmt.Fprintf(out, "      faltando: %s\n", strings.Join(labels, "; "))
			}
		}
		fmt.Fprintln(out, "\nInstalados:")
		if len(cfg.MCPServers) == 0 {
			fmt.Fprintln(out, "  (nenhum — adicione com: freecode mcp add <id>)")
		}
		for _, srv := range cfg.MCPServers {
			state := "ativado"
			if srv.Disabled {
				state = "desativado"
			}
			fmt.Fprintf(out, "  %-20s %s · %s\n", srv.Name, state, mcpCommandLine(srv.Command, srv.Args))
			if keys := envKeysOf(srv.Env); len(keys) > 0 {
				fmt.Fprintf(out, "      env: %s (valores guardados só no config local)\n", strings.Join(keys, ", "))
			}
			if st := mcpStatus(srv.Name); st["error"] != "" {
				fmt.Fprintf(out, "      último erro: %s\n", st["error"])
			}
		}
		return 0
	case "add":
		if len(args) < 2 {
			return usage()
		}
		id := args[1]
		yes := false
		env := map[string]string{}
		for i := 2; i < len(args); i++ {
			switch {
			case args[i] == "--yes" || args[i] == "-y":
				yes = true
			case args[i] == "--env" && i+1 < len(args):
				i++
				k, v, found := strings.Cut(args[i], "=")
				if !found || !envKeyRe.MatchString(k) {
					fmt.Fprintln(out, "Env inválida (use --env CHAVE=valor):", args[i])
					return 2
				}
				env[k] = v
			default:
				fmt.Fprintln(out, "Opção desconhecida:", args[i])
				return usage()
			}
		}
		def := mcpCatalogByID(id)
		if def == nil {
			fmt.Fprintln(out, "MCP não encontrado no catálogo:", id)
			fmt.Fprintln(out, "Veja os ids com: freecode mcp list")
			return 1
		}
		cmd, cmdArgs := def.resolvedCommand(cfg)
		fmt.Fprintf(out, "%s\n  %s\n", def.Name, def.Description)
		fmt.Fprintf(out, "  comando exato: %s\n", mcpCommandLine(cmd, cmdArgs))
		fmt.Fprintf(out, "  fonte: %s\n", def.Source)
		if def.Note != "" {
			fmt.Fprintf(out, "  nota: %s\n", def.Note)
		}
		for _, req := range mcpRequirements(cfg, def) {
			mark := "✓"
			if !req.OK {
				mark = "✗"
			}
			fmt.Fprintf(out, "  %s %s — %s\n", mark, req.Label, req.Detalhe)
			if !req.OK {
				fmt.Fprintf(out, "      guia: %s\n", req.Guia)
			}
		}
		if len(def.EnvKeys) > 0 {
			fmt.Fprintf(out, "  variáveis pedidas: %s (passe com --env CHAVE=valor)\n", strings.Join(def.EnvKeys, ", "))
		}
		if !yes {
			fmt.Fprint(out, "Instalar e ativar esse MCP? [s/N] ")
			line, _ := bufio.NewReader(mcpCLIIn).ReadString('\n')
			line = strings.ToLower(strings.TrimSpace(line))
			if line != "s" && line != "sim" && line != "y" && line != "yes" {
				fmt.Fprintln(out, "Cancelado, nada foi instalado.")
				return 0
			}
		}
		res := installCatalogMCP(cfg, id, env)
		if res["installed"] != true {
			fmt.Fprintln(out, "Não deu pra configurar:", res["error"])
			return 1
		}
		fmt.Fprintf(out, "✅ %s configurado e ativado.\n", id)
		if missing, _ := res["missing"].([]mcpRequirement); len(missing) > 0 {
			for _, m := range missing {
				fmt.Fprintf(out, "  ⚠ faltando: %s — %s\n", m.Label, m.Guia)
			}
		}
		if errText, _ := res["error"].(string); errText != "" {
			fmt.Fprintln(out, "  teste:", errText)
			fmt.Fprintln(out, "  (ficou configurado mesmo assim; resolva o que falta e rode: freecode mcp test "+id+")")
		} else {
			fmt.Fprintf(out, "  ferramentas: %s\n", strings.Join(res["tools"].([]string), ", "))
		}
		stopMCPClient(id) // CLI encerra: não deixa processo órfão
		return 0
	case "remove", "rm":
		if len(args) < 2 {
			return usage()
		}
		name := args[1]
		i, _ := findMCPServer(cfg, name)
		if i < 0 {
			fmt.Fprintln(out, "Servidor MCP não encontrado:", name)
			return 1
		}
		stopMCPClient(name)
		cfg.MCPServers = append(cfg.MCPServers[:i], cfg.MCPServers[i+1:]...)
		if err := cfg.save(); err != nil {
			fmt.Fprintln(out, "Erro ao salvar:", err)
			return 1
		}
		fmt.Fprintf(out, "✅ %s removido. (Se a janela do FreeCode estiver aberta, ela relê ao reabrir.)\n", name)
		return 0
	case "test":
		if len(args) < 2 {
			return usage()
		}
		name := args[1]
		_, srv := findMCPServer(cfg, name)
		if srv == nil {
			fmt.Fprintln(out, "Servidor MCP não encontrado:", name)
			fmt.Fprintln(out, "Veja os instalados com: freecode mcp list")
			return 1
		}
		fmt.Fprintf(out, "Testando %s: %s\n", name, mcpCommandLine(srv.Command, srv.Args))
		tools, errText := testMCPServer(*srv)
		stopMCPClient(name)
		if errText != "" {
			fmt.Fprintln(out, "✗", errText)
			return 1
		}
		fmt.Fprintf(out, "✅ %s respondeu. Ferramentas: %s\n", name, strings.Join(tools, ", "))
		return 0
	default:
		return usage()
	}
}
