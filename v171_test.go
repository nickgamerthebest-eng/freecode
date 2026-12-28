package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Bug do Nick: instalar MCP abria infinitos CMD no Windows.
// Causa: app GUI sem console + filho de console sem CREATE_NO_WINDOW,
// sem single-flight (cada chamada subia um processo) e kill só do pai.
func TestV171MCPNaoSpawnaEmLoop(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("script sh")
	}
	dir := t.TempDir()
	count := filepath.Join(dir, "starts.txt")
	script := filepath.Join(dir, "fake-mcp.sh")
	// servidor que conta cada subida, demora e morre sem responder
	err := os.WriteFile(script, []byte("#!/bin/sh\necho start >> "+count+"\nsleep 0.4\nexit 1\n"), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	cfg := MCPServerCfg{Name: "fake-loop", Command: script}
	old := mcpStartTimeout
	mcpStartTimeout = 2 * time.Second
	defer func() { mcpStartTimeout = old; stopMCPClient(cfg.Name) }()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = getMCPClient(cfg) }()
	}
	wg.Wait()
	data, _ := os.ReadFile(count)
	starts := strings.Count(string(data), "start")
	if starts != 1 {
		t.Fatalf("10 chamadas concorrentes subiram %d processos, queria 1 (single-flight)", starts)
	}
	// cooldown: chamada logo depois da falha não sobe outro processo
	if _, err := getMCPClient(cfg); err == nil {
		t.Fatal("esperava erro de cooldown")
	}
	data, _ = os.ReadFile(count)
	if strings.Count(string(data), "start") != 1 {
		t.Fatal("cooldown não segurou o respawn")
	}
}

func TestV171TodoComandoFilhoEscondido(t *testing.T) {
	// nenhum exec.Command fora do wrapper proc*.go
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "proc") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), "exec.Command(") || strings.Contains(string(b), "exec.CommandContext(") {
			t.Errorf("%s roda comando fora do hiddenCmd (janela de CMD visível no Windows)", f)
		}
	}
	win, err := os.ReadFile("proc_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"HideWindow", "createNoWindow", "taskkill", "/T"} {
		if !strings.Contains(string(win), want) {
			t.Errorf("proc_windows.go sem %s", want)
		}
	}
}

func TestV171KillTreeMataFilhos(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh")
	}
	dir := t.TempDir()
	marker := filepath.Join(dir, "filho-vivo.txt")
	// pai sobe filho que escreve depois de 1s; matar a árvore impede
	cmd := hiddenCmd("sh", "-c", "(sleep 1; echo vivo > "+marker+") & sleep 30")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	time.Sleep(150 * time.Millisecond)
	if err := killTree(cmd); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	time.Sleep(1300 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("filho sobreviveu ao killTree (órfão = janela aberta)")
	}
}

func TestV171VersaoEGuiInicial(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão %s", Version)
	}
	for _, f := range []string{"web/v171.css", "web/v171.js"} {
		if _, err := os.Stat(f); err != nil {
			t.Fatal(f, err)
		}
	}
	idx, _ := os.ReadFile("web/index.html")
	if !strings.Contains(string(idx), "v171.css") || !strings.Contains(string(idx), "v171.js") {
		t.Fatal("index sem v171")
	}
}
