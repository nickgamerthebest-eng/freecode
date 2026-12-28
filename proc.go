package main

import (
	"context"
	"os/exec"
	"time"
)

// hiddenCmd/hiddenCmdContext: TODO comando filho do FreeCode nasce por
// aqui. O app Windows é GUI (sem console próprio); sem CREATE_NO_WINDOW
// cada filho de console (cmd/npx/npm/uvx/python/git/ffmpeg...) abre uma
// janela de CMD visível — foi o bug "instalar MCP abre infinitos CMD".
// Também mata a ÁRVORE inteira ao cancelar/timeout (kill só do pai
// deixava o node filho órfão com a janela aberta).
func hiddenCmd(name string, args ...string) *exec.Cmd {
	parts := resolveBatch(name, args)
	cmd := exec.CommandContext(context.Background(), parts[0], parts[1:]...)
	applyHidden(cmd)
	cmd.Cancel = func() error { return killTree(cmd) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}

func hiddenCmdContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	parts := resolveBatch(name, args)
	cmd := exec.CommandContext(ctx, parts[0], parts[1:]...)
	applyHidden(cmd)
	cmd.Cancel = func() error { return killTree(cmd) }
	cmd.WaitDelay = 5 * time.Second
	return cmd
}
