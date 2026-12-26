//go:build !windows && !linux

package main

import "errors"

// Fora do Windows/Linux (ex.: macOS) não há janela própria ainda:
// serveUI cai pro navegador padrão avisando.
func openAppWindow(url string) error {
	return errors.New("janela nativa só no Windows e no Linux")
}

func attachConsole() {}
