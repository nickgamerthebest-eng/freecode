//go:build !windows

package main

import "errors"

// Fora do Windows (dev/testes no Linux) não há janela WebView2:
// serveUI cai pro navegador padrão avisando. O alvo do app é o Windows.
func openAppWindow(url string) error {
	return errors.New("janela nativa só no Windows")
}

func attachConsole() {}
