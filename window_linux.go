//go:build linux

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// No Linux a janela própria usa o modo app de um navegador Chromium
// instalado (Chrome/Chromium/Brave/Edge/Vivaldi): janela limpa, sem
// barra de endereço, com classe própria pra casar com o atalho/ícone
// do menu. Perfil separado em ~/.freecode/browser-profile pra não
// misturar com a navegação do usuário. Sem navegador Chromium ou
// sem tela (DISPLAY/WAYLAND), devolve erro e serveUI cai pro
// navegador padrão avisando. `--browser` força o navegador.
var linuxAppBrowsers = []string{
	"google-chrome", "google-chrome-stable", "chromium", "chromium-browser",
	"brave-browser", "brave", "microsoft-edge", "microsoft-edge-stable",
	"vivaldi", "vivaldi-stable",
}

func findLinuxAppBrowser() string {
	if b := os.Getenv("FREECODE_BROWSER"); b != "" {
		if p, err := exec.LookPath(b); err == nil {
			return p
		}
	}
	for _, name := range linuxAppBrowsers {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func openAppWindow(url string) error {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return errors.New("sem tela gráfica (DISPLAY/WAYLAND)")
	}
	browser := findLinuxAppBrowser()
	if browser == "" {
		return errors.New("nenhum navegador Chromium encontrado pra janela do app")
	}
	profile := filepath.Join(homeDir(), "browser-profile")
	if err := os.MkdirAll(profile, 0o755); err != nil {
		return err
	}
	cmd := exec.Command(browser,
		"--app="+url,
		"--class=FreeCode",
		"--user-data-dir="+profile,
		"--window-size=1280,860",
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-features=Translate",
	)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return err
	}
	// Espera a janela fechar: fechou = encerra o FreeCode, igual Windows.
	start := time.Now()
	_ = cmd.Wait()
	if time.Since(start) < 3*time.Second {
		// O navegador delegou pra uma instância já aberta com esse
		// perfil e saiu na hora: a janela existe, então segura o
		// servidor no ar até o processo ser encerrado (Ctrl+C).
		select {}
	}
	return nil
}

func attachConsole() {}
