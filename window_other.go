//go:build !windows && !linux && !darwin

package main

import "errors"

// Fora do Windows/Linux/macOS não há janela própria ainda:
// serveUI cai pro navegador padrão avisando.
func openAppWindow(url string) error {
	return errors.New("janela nativa só no Windows, Linux e macOS")
}

func attachConsole() {}
