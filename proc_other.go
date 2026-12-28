//go:build !windows

package main

import (
	"os/exec"
	"syscall"
)

// applyHidden: grupo de processos próprio pra matar a árvore toda.
func applyHidden(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func resolveBatch(name string, args []string) []string {
	return append([]string{name}, args...)
}

// killTree: mata o grupo inteiro (pai + filhos).
func killTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
