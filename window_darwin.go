//go:build darwin

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// macOS: app aberto pelo Finder recebe PATH mínimo (sem Homebrew),
// então ferramentas que o FreeCode procura (ffmpeg, node/npx, uvx,
// git) sumiriam mesmo instaladas. Completa o PATH com os lugares
// padrão do Mac antes de qualquer LookPath.
func init() {
	home, _ := os.UserHomeDir()
	extras := []string{
		"/opt/homebrew/bin", // Homebrew Apple Silicon
		"/opt/homebrew/sbin",
		"/usr/local/bin", // Homebrew Intel
		"/usr/local/sbin",
	}
	if home != "" {
		extras = append(extras,
			filepath.Join(home, ".local", "bin"),
			filepath.Join(home, ".cargo", "bin"),
		)
	}
	atual := os.Getenv("PATH")
	partes := strings.Split(atual, ":")
	tem := map[string]bool{}
	for _, p := range partes {
		tem[p] = true
	}
	var faltando []string
	for _, e := range extras {
		if !tem[e] {
			if st, err := os.Stat(e); err == nil && st.IsDir() {
				faltando = append(faltando, e)
			}
		}
	}
	if len(faltando) > 0 {
		_ = os.Setenv("PATH", strings.Join(faltando, ":")+":"+atual)
	}
}

// Janela própria no Mac: mesmo truque do Linux — modo app de um
// navegador Chromium instalado (Chrome/Brave/Edge/Vivaldi/Chromium),
// janela limpa sem barra de endereço e perfil separado em
// ~/.freecode/browser-profile. Sem nenhum deles, devolve erro e
// serveUI cai pro navegador padrão (Safari) avisando.
// `--browser` força o navegador padrão.
var macAppBrowsers = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
	"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
	"/Applications/Vivaldi.app/Contents/MacOS/Vivaldi",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
}

func findMacAppBrowser() string {
	if b := os.Getenv("FREECODE_BROWSER"); b != "" {
		if p, err := exec.LookPath(b); err == nil {
			return p
		}
		if _, err := os.Stat(b); err == nil {
			return b
		}
	}
	for _, p := range macAppBrowsers {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, name := range []string{"google-chrome", "brave-browser", "microsoft-edge", "vivaldi", "chromium"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func openAppWindow(url string) error {
	browser := findMacAppBrowser()
	if browser == "" {
		return errors.New("nenhum navegador Chromium encontrado pra janela do app (instale o Chrome ou use --browser)")
	}
	profile := filepath.Join(homeDir(), "browser-profile")
	if err := os.MkdirAll(profile, 0o755); err != nil {
		return err
	}
	cmd := exec.Command(browser,
		"--app="+url,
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
	// Espera a janela fechar: fechou = encerra o FreeCode, igual
	// Windows/Linux.
	start := time.Now()
	_ = cmd.Wait()
	if time.Since(start) < 3*time.Second {
		// O navegador delegou pra uma instância já aberta com esse
		// perfil e saiu na hora: a janela existe, então segura o
		// servidor no ar até o processo ser encerrado (Ctrl+C /
		// fechar pelo Dock não encerra o servidor — ver LEIAME-MAC).
		select {}
	}
	return nil
}

func attachConsole() {}
