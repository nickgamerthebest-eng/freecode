package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func printHelp() {
	fmt.Println("FreeCode", Version, "— agente de código com IA grátis")
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  freecode                 abre a interface do app")
	fmt.Println("  freecode cli             agente direto no terminal")
	fmt.Println("  freecode version         mostra a versão")
	fmt.Println("  freecode help            mostra esta ajuda")
	fmt.Println("  freecode mcp list        lista os MCPs da loja")
	fmt.Println("  freecode mcp add <id>    instala um MCP da loja (ex.: rea, ghidra)")
	fmt.Println("  freecode mcp remove <n>  remove um MCP")
	fmt.Println("  freecode mcp test <n>    testa um MCP")
	fmt.Println("  freecode daemon          segundo plano (start|status|stop)")
	fmt.Println("  freecode reset           apaga tudo e volta à primeira abertura")
	fmt.Println()
	fmt.Println("Opções da interface:")
	fmt.Println("  -port N                  porta da interface (0 = automática)")
	fmt.Println("  -browser                 abre no navegador em vez da janela")
	fmt.Println("  -no-open                 só o servidor, sem abrir janela")
}

func main() {
	args := os.Args[1:]

	if len(args) > 0 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h" || args[0] == "ajuda") {
		attachConsole()
		printHelp()
		return
	}

	// `freecode cli` entra direto no terminal
	if len(args) > 0 && (args[0] == "cli" || args[0] == "--cli") {
		attachConsole()
		runCLI(loadConfig())
		return
	}
	// `freecode daemon` = processo em segundo plano (trabalhos e
	// rotinas com a janela fechada). `daemon start|status|stop`
	// controla o daemon já rodando.
	if len(args) > 0 && args[0] == "daemon" {
		sub := ""
		if len(args) > 1 {
			sub = args[1]
		}
		switch sub {
		case "", "run":
			if err := runDaemon(); err != nil {
				attachConsole()
				fmt.Fprintln(os.Stderr, "Erro no daemon:", err)
				os.Exit(1)
			}
			return
		case "start":
			attachConsole()
			if err := startDaemon(); err != nil {
				fmt.Fprintln(os.Stderr, "Erro:", err)
				os.Exit(1)
			}
			st, _ := daemonStatus()
			fmt.Printf("Daemon do FreeCode rodando (pid %d, porta %d).\n", st.PID, st.Port)
			return
		case "status":
			attachConsole()
			st, err := daemonStatus()
			if err != nil || !st.Running {
				fmt.Println("Daemon do FreeCode não está rodando.")
				return
			}
			fmt.Printf("Daemon rodando: pid %d, porta %d, %d trabalho(s) na fila/histórico.\n", st.PID, st.Port, len(st.Jobs))
			return
		case "stop":
			attachConsole()
			if err := stopDaemon(); err != nil {
				fmt.Fprintln(os.Stderr, "Erro:", err)
				os.Exit(1)
			}
			fmt.Println("Daemon do FreeCode encerrado.")
			return
		default:
			attachConsole()
			fmt.Fprintln(os.Stderr, "Uso: freecode daemon [start|status|stop]")
			os.Exit(2)
		}
	}
	// `freecode mcp list|add <id>|remove <nome>|test <nome>` = loja de MCPs no terminal
	if len(args) > 0 && args[0] == "mcp" {
		attachConsole()
		os.Exit(runMCPCommand(args[1:]))
	}
	if len(args) > 0 && (args[0] == "version" || args[0] == "--version" || args[0] == "-v") {
		attachConsole()
		fmt.Println("FreeCode", Version)
		return
	}
	// `freecode reset` apaga TODO o progresso (config, chave, recentes, MCP):
	// próxima abertura é como se nunca tivesse entrado.
	if len(args) > 0 && args[0] == "reset" {
		attachConsole()
		yes := len(args) > 1 && (args[1] == "--yes" || args[1] == "-y")
		if !yes {
			fmt.Print("Apagar TODAS as configurações do FreeCode (chave, modelos recentes, MCP) e voltar ao zero? [s/N] ")
			line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
			line = strings.ToLower(strings.TrimSpace(line))
			if line != "s" && line != "sim" && line != "y" && line != "yes" {
				fmt.Println("Cancelado, nada foi apagado.")
				return
			}
		}
		if err := factoryReset(); err != nil {
			fmt.Fprintln(os.Stderr, "Erro ao resetar:", err)
			os.Exit(1)
		}
		fmt.Println("✅ Progresso resetado. Na próxima abertura o FreeCode começa do zero, como na primeira vez.")
		return
	}

	// Subcomando desconhecido: erro claro em vez de abrir o servidor.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		attachConsole()
		fmt.Fprintf(os.Stderr, "Comando desconhecido: %s\n\n", args[0])
		printHelp()
		os.Exit(2)
	}

	fs := flag.NewFlagSet("freecode", flag.ContinueOnError)
	fs.Usage = printHelp
	port := fs.Int("port", 0, "porta da interface (0 = porta livre automática)")
	browser := fs.Bool("browser", false, "abrir no navegador em vez da janela do app")
	noOpen := fs.Bool("no-open", false, "não abrir janela nem navegador (só servidor)")
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return
		}
		os.Exit(2)
	}
	if fs.NArg() > 0 {
		attachConsole()
		fmt.Fprintf(os.Stderr, "Argumento desconhecido: %s\n\n", fs.Arg(0))
		printHelp()
		os.Exit(2)
	}

	mode := "window"
	if *browser {
		mode = "browser"
	}
	if *noOpen {
		mode = "none"
	}
	cfg := loadConfig()
	if err := serveUI(cfg, *port, mode); err != nil {
		attachConsole()
		fmt.Fprintln(os.Stderr, "Erro:", err)
		os.Exit(1)
	}
}
