package main

/* v1.3.0-beta "Modo Jogo": conectar Roblox Studio e Blender fácil.
   Assistente guiado de 1 clique pra cada um, por cima da loja de MCPs
   da v1.1 (mesma regra: comando exato + aprovação antes de rodar).
   Detecção real: arquivo do Studio/Blender instalado, processo aberto,
   addon do Blender respondendo na porta 9876. Erros em PT simples, cada
   um com "como resolver". Nada aqui baixa executável sem mostrar a
   origem: o addon do Blender instala pelo comando oficial do projeto
   (uvx mcp-for-blender install-addon), também com aprovação. */

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ---------- detecção (injetável nos testes) ----------

var (
	gameProcessRunning = defaultProcessRunning
	gameAddonListening = defaultBlenderAddonListening
	gameFindBlender    = findBlender
	gameAddonInstall   = defaultBlenderAddonInstall
)

func defaultBlenderAddonListening() bool {
	conn, err := net.DialTimeout("tcp", "127.0.0.1:9876", 600*time.Millisecond)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
func blenderAddonListening() bool { return gameAddonListening() }

func findBlender() string {
	if p, err := exec.LookPath("blender"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	patterns := []string{
		"/usr/bin/blender", "/usr/local/bin/blender", "/snap/bin/blender",
		"/Applications/Blender.app/Contents/MacOS/Blender",
		filepath.Join(home, "AppData", "Local", "Programs", "Blender Foundation", "Blender*", "blender.exe"),
		`C:\Program Files\Blender Foundation\Blender*\blender.exe`,
		`C:\Program Files (x86)\Blender Foundation\Blender*\blender.exe`,
	}
	for _, pat := range patterns {
		if matches, _ := filepath.Glob(pat); len(matches) > 0 {
			return matches[len(matches)-1]
		}
		if _, err := os.Stat(pat); err == nil {
			return pat
		}
	}
	return ""
}

// defaultProcessRunning: o programa está aberto agora?
func defaultProcessRunning(names ...string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var out []byte
	var err error
	if runtime.GOOS == "windows" {
		out, err = exec.CommandContext(ctx, "tasklist", "/FO", "CSV", "/NH").Output()
	} else {
		out, err = exec.CommandContext(ctx, "ps", "-eo", "comm=").Output()
	}
	if err != nil {
		return false
	}
	text := strings.ToLower(string(out))
	for _, n := range names {
		if strings.Contains(text, strings.ToLower(n)) {
			return true
		}
	}
	return false
}

func robloxStudioInstalledPath() string {
	switch runtime.GOOS {
	case "windows":
		bat := filepath.Join(os.Getenv("LOCALAPPDATA"), "Roblox", "mcp.bat")
		if _, err := os.Stat(bat); err == nil {
			return bat
		}
		// Studio instalado mas antigo/sem MCP: pasta Versions existe
		versions := filepath.Join(os.Getenv("LOCALAPPDATA"), "Roblox", "Versions")
		if st, err := os.Stat(versions); err == nil && st.IsDir() {
			return versions
		}
	case "darwin":
		bin := "/Applications/RobloxStudio.app/Contents/MacOS/StudioMCP"
		if _, err := os.Stat(bin); err == nil {
			return bin
		}
		if _, err := os.Stat("/Applications/RobloxStudio.app"); err == nil {
			return "/Applications/RobloxStudio.app"
		}
	}
	return ""
}

// ---------- visão do Modo Jogo ----------

type gameProblem struct {
	Title string `json:"title"`
	Fix   string `json:"fix"`
}

func gameTargetView(cfg *Config, id string) map[string]any {
	def := mcpCatalogByID(id)
	cmd, args := def.resolvedCommand(cfg)
	reqs := mcpRequirements(cfg, def)
	configured, enabled := false, false
	var tools []string
	running := false
	for _, s := range cfg.MCPServers {
		if s.CatalogID == id {
			configured = true
			enabled = !s.Disabled
			st := mcpStatus(s.Name)
			running, _ = st["running"].(bool)
			if t, ok := st["tools"].([]string); ok {
				tools = t
			}
		}
	}
	if tools == nil {
		tools = []string{}
	}
	view := map[string]any{
		"id": id, "name": def.Name, "commandLine": mcpCommandLine(cmd, args),
		"source": def.Source, "requirements": reqs, "missing": mcpMissing(reqs),
		"configured": configured, "enabled": enabled, "connected": running,
		"tools": tools, "problems": []gameProblem{},
	}
	problems := []gameProblem{}
	if id == "roblox-studio" {
		installedPath := robloxStudioInstalledPath()
		open := gameProcessRunning("RobloxStudioBeta", "RobloxStudio")
		view["installed"] = installedPath != ""
		view["installedPath"] = installedPath
		view["open"] = open
		view["supported"] = runtime.GOOS == "windows" || runtime.GOOS == "darwin"
		view["steps"] = []string{
			"Abra o Roblox Studio e abra o seu jogo (ou um jogo novo).",
			"No topo do Studio, clique em Assistant.",
			"Clique nos três pontinhos ⋯ e depois em Manage MCP Servers (nas versões novas: Settings → MCP Servers).",
			"Ligue a chavinha \"Enable Studio as MCP server\".",
			"Volte aqui e clique no botão grande de conectar. Deixe o Studio aberto enquanto a IA trabalha.",
		}
		if runtime.GOOS != "windows" && runtime.GOOS != "darwin" {
			problems = append(problems, gameProblem{"O Roblox Studio não existe pra este sistema", "O Studio só tem versão pra Windows e Mac. Neste PC dá pra pedir o script no chat e colar no Studio de outro computador."})
		} else if installedPath == "" {
			problems = append(problems, gameProblem{"Não achei o Roblox Studio neste PC", "Instale o Roblox Studio grátis em create.roblox.com, abra ele uma vez e volte aqui."})
		} else if !open {
			problems = append(problems, gameProblem{"O Studio está fechado", "Abra o Roblox Studio e o seu jogo, depois clique em conectar de novo. A IA só mexe no jogo com o Studio aberto."})
		}
		if configured && !running && open {
			problems = append(problems, gameProblem{"O MCP do Studio parece desligado", "No Studio: Assistant → ⋯ → Manage MCP Servers → ligue \"Enable Studio as MCP server\". Se já estiver ligado, feche e abra o Studio de novo."})
		}
	}
	if id == "blender" {
		blenderPath := gameFindBlender()
		open := gameProcessRunning("blender")
		addon := gameAddonListening()
		view["installed"] = blenderPath != ""
		view["installedPath"] = blenderPath
		view["open"] = open
		view["addonListening"] = addon
		view["addonCommandLine"] = "uvx mcp-for-blender install-addon"
		view["supported"] = true
		view["steps"] = []string{
			"Instale o Blender grátis (blender.org) se ainda não tiver, e abra ele.",
			"Aqui no FreeCode, clique em \"Instalar o addon do Blender\" e aprove o comando. Ele coloca a ponte dentro do Blender.",
			"No Blender: Edit → Preferences → Add-ons → procure \"MCP for Blender\" e ligue a caixinha \"Interface: MCP for Blender\".",
			"Na tela 3D do Blender, aperte a tecla N, abra a aba \"MCP for Blender\" e clique em Start MCP Server (nas versões novas ele já liga sozinho).",
			"Volte aqui e clique no botão grande de conectar. Deixe o Blender aberto enquanto a IA modela.",
		}
		if blenderPath == "" {
			problems = append(problems, gameProblem{"Não achei o Blender neste PC", "Baixe grátis em blender.org, instale, abra uma vez e volte aqui."})
		} else if !open {
			problems = append(problems, gameProblem{"O Blender está fechado", "Abra o Blender e deixe ele aberto. A IA modela dentro da janela dele."})
		} else if !addon {
			problems = append(problems, gameProblem{"A ponte do Blender (addon) está desligada", "Clique em \"Instalar o addon do Blender\" aqui embaixo. Depois, no Blender: Edit → Preferences → Add-ons → ligue \"Interface: MCP for Blender\", aperte N na tela 3D e clique em Start MCP Server."})
		}
		if configured && !running && addon {
			problems = append(problems, gameProblem{"A ponte responde, mas a conexão não fechou", "Feche outros programas de IA que estejam usando o Blender ao mesmo tempo (só um por vez) e clique em conectar de novo."})
		}
	}
	view["problems"] = problems
	return view
}

func gameStatusPayload(cfg *Config) map[string]any {
	return map[string]any{
		"roblox":  gameTargetView(cfg, "roblox-studio"),
		"blender": gameTargetView(cfg, "blender"),
		"prompts": map[string][]map[string]string{
			"roblox": {
				{"title": "Bloco de pontos", "text": "Usando o Roblox Studio conectado, cria um bloco que quando o jogador encosta ele ganha 10 pontos, com placar de pontos na tela. Explica o que você fez, bem simples."},
				{"title": "Moedas pra pegar", "text": "Usando o Roblox Studio conectado, espalha 10 moedas douradas girando pelo mapa. Quando o jogador pega uma, ela some, faz um som e soma 1 no contador de moedas."},
				{"title": "Obby com checkpoint", "text": "Usando o Roblox Studio conectado, cria um obby simples com 10 fases e checkpoint em cada fase. Se o jogador cair, volta pro último checkpoint."},
				{"title": "Loja de velocidade", "text": "Usando o Roblox Studio conectado, cria uma loja onde o jogador gasta as moedas que juntou pra comprar mais velocidade, com botão na tela mostrando o preço."},
			},
			"blender": {
				{"title": "Espada low poly", "text": "Usando o Blender conectado, cria uma espada low poly bonita (lâmina, guarda e cabo), com materiais coloridos, e mostra como ficou."},
				{"title": "Personagem simples", "text": "Usando o Blender conectado, cria um personagem simples e fofo estilo Roblox, com cabeça, corpo, braços e pernas, e cores alegres."},
				{"title": "Exportar pro Roblox", "text": "Exporta o modelo que está aberto no Blender como FBX pronto pro Roblox Studio e me explica, passo a passo e bem simples, como importar ele no Studio."},
			},
		},
		"checklist": []string{
			"1. Conecte o Blender e peça um modelo (espada, personagem, casinha).",
			"2. Exporte o modelo como FBX e importe no Roblox Studio.",
			"3. Conecte o Roblox Studio e peça o script do jogo (pontos, moedas, obby).",
			"4. Aperte Play no Studio pra testar. Deu erro? Copie o erro e cole aqui no chat.",
			"5. Salve o jogo no Studio (Ctrl+S) com frequência.",
		},
	}
}

func defaultBlenderAddonInstall() (string, error) {
	uvx, err := exec.LookPath("uvx")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, uvx, "mcp-for-blender", "install-addon").CombinedOutput()
	text := strings.TrimSpace(string(out))
	if len(text) > 2000 {
		text = text[len(text)-2000:]
	}
	return text, err
}

func registerV13Routes(mux *http.ServeMux, s *server) {
	registerV13VideoRoutes(mux, s)
	mux.HandleFunc("/api/v13/game/status", func(w http.ResponseWriter, r *http.Request) {
		clearMCPReqCache()
		writeJSON(w, gameStatusPayload(s.cfg))
	})

	// Conectar (Roblox ou Blender): aprovação vendo o comando, depois
	// instala/ativa pela loja e testa — verde quando as ferramentas vêm.
	mux.HandleFunc("/api/v13/game/connect", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Target   string `json:"target"`
			Approved bool   `json:"approved"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			writeMCPError(w, 400, "informe o alvo: roblox-studio ou blender")
			return
		}
		if in.Target != "roblox-studio" && in.Target != "blender" {
			writeMCPError(w, 400, "alvo desconhecido: "+in.Target+" (use roblox-studio ou blender)")
			return
		}
		def := mcpCatalogByID(in.Target)
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(approvalNeededView(s.cfg, def))
			return
		}
		clearMCPReqCache()
		result := installCatalogMCP(s.cfg, in.Target, nil)
		result["status"] = gameStatusPayload(s.cfg)
		writeJSON(w, result)
	})

	// Instalar o addon/ponte do Blender: comando oficial do projeto,
	// também só com aprovação vendo o comando exato.
	mux.HandleFunc("/api/v13/game/blender-addon", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Approved bool `json:"approved"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"ok": false, "needsApproval": true,
				"error":       "instalar o addon precisa da sua aprovação: confira o comando exato e aprove pra continuar",
				"commandLine": "uvx mcp-for-blender install-addon",
				"source":      "https://github.com/ahujasid/mcp-for-blender",
			})
			return
		}
		out, err := gameAddonInstall()
		clearMCPReqCache()
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "output": out,
				"error":  "não consegui instalar o addon: " + err.Error() + ". Confira se o uv está instalado (o FreeCode mostra o guia nos requisitos) e tente de novo.",
				"status": gameStatusPayload(s.cfg)})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "output": out, "status": gameStatusPayload(s.cfg),
			"message": "Addon instalado! Agora no Blender: Edit → Preferences → Add-ons → ligue \"Interface: MCP for Blender\". Depois aperte N na tela 3D e clique em Start MCP Server."})
	})

	// Celular pareado: status do Modo Jogo do PC (só leitura).
	mux.HandleFunc("/api/remote/game/status", func(w http.ResponseWriter, r *http.Request) {
		if s.remoteAuth(r) == nil {
			remoteErr(w, 401, "Não pareado. Conecte de novo com um código novo do PC.")
			return
		}
		clearMCPReqCache()
		writeJSON(w, gameStatusPayload(s.cfg))
	})
}
