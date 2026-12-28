package main

import (
	"os"
	"strings"
	"testing"
)

// v1.3.2: versão Mac — pacotes .app arm64/amd64, LEIAME PT com
// Gatekeeper honesto, lançador npm reconhecendo darwin e janela
// própria no Mac (window_darwin.go).
func TestV132Mac(t *testing.T) {
	if Version != "v1.7.1-beta" {
		t.Fatalf("versão deveria ser v1.7.1-beta, veio %s", Version)
	}
	leiame, err := os.ReadFile("mac/LEIAME-MAC.md")
	if err != nil {
		t.Fatalf("mac/LEIAME-MAC.md: %v", err)
	}
	for _, trecho := range []string{
		"mac-arm64.zip", "mac-amd64.zip", "botão direito",
		"assinatura paga da Apple", "Gatekeeper", "Apple Silicon",
	} {
		if !strings.Contains(string(leiame), trecho) {
			t.Errorf("LEIAME-MAC sem %q", trecho)
		}
	}
	build, err := os.ReadFile("mac/build-mac.sh")
	if err != nil {
		t.Fatalf("mac/build-mac.sh: %v", err)
	}
	for _, trecho := range []string{"GOOS=darwin", "arm64", "amd64", "FreeCode.app", "Info.plist", "freecode.icns"} {
		if !strings.Contains(string(build), trecho) {
			t.Errorf("build-mac.sh sem %q", trecho)
		}
	}
	if st, err := os.Stat("mac/freecode.icns"); err != nil || st.Size() < 10000 {
		t.Errorf("mac/freecode.icns ausente ou pequeno demais: %v", err)
	}
	launcher, err := os.ReadFile("npm/bin/freecode.js")
	if err != nil {
		t.Fatalf("npm/bin/freecode.js: %v", err)
	}
	for _, trecho := range []string{"platform === 'darwin'", "mac-${macArch}.zip", "arm64"} {
		if !strings.Contains(string(launcher), trecho) {
			t.Errorf("lançador npm sem suporte Mac %q", trecho)
		}
	}
	if strings.Contains(string(launcher), "ainda não há binário oficial pra macOS") {
		t.Error("lançador npm ainda diz que não há binário pra macOS")
	}
	v13, err := os.ReadFile("web/v13.js")
	if err != nil {
		t.Fatalf("web/v13.js: %v", err)
	}
	// gamepad novo (Lucide gamepad-2) + claquete de vídeo, sem o
	// controle antigo
	for _, trecho := range []string{"M6 12h4", "M15 13h.01", "video:", "M20.2 6 3 11"} {
		if !strings.Contains(string(v13), trecho) {
			t.Errorf("web/v13.js sem ícone novo %q", trecho)
		}
	}
	if strings.Contains(string(v13), "M6 9h12a4.5 4.5") {
		t.Error("web/v13.js ainda tem o ícone de controle antigo")
	}
	janela, err := os.ReadFile("window_darwin.go")
	if err != nil {
		t.Fatalf("window_darwin.go: %v", err)
	}
	for _, trecho := range []string{"//go:build darwin", "/opt/homebrew/bin", "--app="} {
		if !strings.Contains(string(janela), trecho) {
			t.Errorf("window_darwin.go sem %q", trecho)
		}
	}
}
