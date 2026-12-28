//go:build windows

package main

import (
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

// applyHidden: janela de console nunca aparece.
func applyHidden(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
}

// resolveBatch: npx/npm/yarn no Windows são arquivos .cmd — o
// CreateProcess não executa batch direto; roda via cmd.exe escondido.
func resolveBatch(name string, args []string) []string {
	path, err := exec.LookPath(name)
	if err != nil {
		return append([]string{name}, args...)
	}
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".cmd" || ext == ".bat" {
		return append([]string{"cmd.exe", "/d", "/s", "/c", path}, args...)
	}
	return append([]string{name}, args...)
}

// killTree: mata o processo e todos os filhos (taskkill /T), escondido.
func killTree(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	pid := cmd.Process.Pid
	tk := exec.Command("taskkill.exe", "/PID", strconv.Itoa(pid), "/T", "/F")
	tk.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := tk.Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
