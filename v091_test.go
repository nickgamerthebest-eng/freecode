package main

/* Testes v0.9.1-beta: interface só branco, preto e tons de cinza —
   dois temas embutidos, migração dos coloridos e normalização de
   personalizado/importado/salvo sem perder configurações. */

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isGrayHex(v string) bool {
	return len(v) == 7 && v[0] == '#' &&
		strings.EqualFold(v[1:3], v[3:5]) && strings.EqualFold(v[3:5], v[5:7])
}

func TestV091BuiltinThemesOnlyBlackAndWhite(t *testing.T) {
	if Version != "v0.9.1-beta" {
		t.Fatalf("versão desktop deveria ser v0.9.1-beta, veio %s", Version)
	}
	if len(builtinThemes) != 2 {
		t.Fatalf("só 2 temas embutidos, veio %d", len(builtinThemes))
	}
	want := []struct{ id, name, mode string }{
		{"branco-preto", "Branco e Preto", "dark"},
		{"branco-preto-claro", "Branco e Preto Claro", "light"},
	}
	for i, w := range want {
		th := builtinThemes[i]
		if th.ID != w.id || th.Name != w.name || th.Mode != w.mode {
			t.Fatalf("tema %d = %+v, queria %s/%s/%s", i, th, w.id, w.name, w.mode)
		}
		for k, v := range th.Colors {
			if !isGrayHex(v) {
				t.Fatalf("tema %s cor %s não é cinza: %s", th.ID, k, v)
			}
		}
		if msg := validateTheme(th); msg != "" {
			t.Fatalf("tema %s inválido: %s", th.ID, msg)
		}
	}
}

func TestV091NormalizeThemeGrayscalesEverything(t *testing.T) {
	in := themeDef{ID: "personalizado-x", Name: "Meu tema roxo", Mode: "dark", Colors: map[string]string{
		"bg": "#1a0f2e", "panel": "rgb(40, 20, 80)", "panel2": "hsl(270, 60%, 20%)",
		"border": "#f00", "text": "#ffe9ff", "muted": "#a99ad1", "accent": "#a78bfa",
		"onAccent": "#1c0f3d", "danger": "#ff0000", "success": "#00ff00", "warn": "#ffaa00",
		"extra": "#00ccff",
	}}
	out := normalizeTheme(in)
	if out.ID != in.ID || out.Name != in.Name || out.Mode != in.Mode {
		t.Fatalf("normalização perdeu identidade: %+v", out)
	}
	for k, v := range out.Colors {
		if !isGrayHex(v) {
			t.Fatalf("cor %s não virou cinza: %s", k, v)
		}
	}
	// status fixo do sistema (branco/cinza no escuro)
	if out.Colors["danger"] != "#ffffff" || out.Colors["success"] != "#d9d9d9" || out.Colors["warn"] != "#a3a3a3" {
		t.Fatalf("danger/success/warn deveriam ser do sistema: %v", out.Colors)
	}
	if msg := validateTheme(in); msg != "" {
		t.Fatalf("tema colorido válido deveria validar após converter: %s", msg)
	}
	light := normalizeTheme(themeDef{Name: "claro", Mode: "light", Colors: map[string]string{
		"bg": "#eef6fd", "panel": "#ffffff", "panel2": "#ddeefb", "border": "#bcd8f0",
		"text": "#10222f", "muted": "#55707f", "accent": "#0284c7", "onAccent": "#ffffff",
	}})
	if light.Colors["danger"] != "#000000" || light.Colors["success"] != "#262626" {
		t.Fatalf("status claro deveria ser preto/cinza escuro: %v", light.Colors)
	}
	for k, v := range light.Colors {
		if !isGrayHex(v) {
			t.Fatalf("tema claro cor %s não é cinza: %s", k, v)
		}
	}
	// inválido continua recusado
	if validateTheme(themeDef{Name: "x", Mode: "dark", Colors: map[string]string{"bg": "vermelho"}}) == "" {
		t.Fatal("cor inválida deveria ser recusada")
	}
}

func TestV091LegacyMigrationPreservesState(t *testing.T) {
	cases := map[string]string{
		"oceano": "branco-preto", "floresta": "branco-preto",
		"por-do-sol": "branco-preto", "roxo-neon": "branco-preto",
		"freecode-escuro": "branco-preto",
		"areia":           "branco-preto-claro", "ceu-claro": "branco-preto-claro",
		"freecode-claro": "branco-preto-claro",
	}
	for old, want := range cases {
		st := v08State{ActiveTheme: old, GatewayPort: 9999, Favorites: []string{"skill:x"}}
		migrateThemesState(&st)
		if st.ActiveTheme != want {
			t.Fatalf("ativo %s migrou pra %s, queria %s", old, st.ActiveTheme, want)
		}
		if st.GatewayPort != 9999 || len(st.Favorites) != 1 {
			t.Fatalf("migração perdeu configurações: %+v", st)
		}
	}
	// personalizado salvo colorido: converte e continua ativo
	st := v08State{ActiveTheme: "personalizado-meu", CustomThemes: []themeDef{{
		ID: "personalizado-meu", Name: "Meu", Mode: "light",
		Colors: map[string]string{"bg": "#faf5ec", "panel": "#fffdf8", "panel2": "#f1e7d6",
			"border": "#ddd0b8", "text": "#2b2118", "muted": "#7a6a58", "accent": "#b45309", "onAccent": "#ffffff"},
	}}}
	migrateThemesState(&st)
	if st.ActiveTheme != "personalizado-meu" || len(st.CustomThemes) != 1 || st.CustomThemes[0].Name != "Meu" {
		t.Fatalf("personalizado deveria continuar ativo: %+v", st)
	}
	for k, v := range st.CustomThemes[0].Colors {
		if !isGrayHex(v) {
			t.Fatalf("personalizado salvo cor %s não é cinza: %s", k, v)
		}
	}
	// ativo desconhecido cai no padrão escuro
	st = v08State{ActiveTheme: "tema-que-nao-existe"}
	migrateThemesState(&st)
	if st.ActiveTheme != "branco-preto" {
		t.Fatalf("desconhecido deveria cair em branco-preto, veio %s", st.ActiveTheme)
	}
}

func TestV091LoadMigratesSavedFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("FREECODE_HOME", home)
	cfg := defaultConfig()
	dir := profileHomeDir(cfg)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	saved := map[string]any{
		"activeTheme": "oceano",
		"customThemes": []map[string]any{{
			"id": "importado-sol", "name": "Sol", "mode": "dark",
			"colors": map[string]string{"bg": "#1a0f14", "panel": "#28141d", "panel2": "#381c29",
				"border": "#4d2839", "text": "#fdf0f3", "muted": "#c4a3ae", "accent": "#fb7185", "onAccent": "#2b0a12"},
		}},
		"favorites": []string{"skill:testes"}, "gatewayPort": 3849,
	}
	data, _ := json.Marshal(saved)
	if err := os.WriteFile(filepath.Join(dir, "v08.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	st := loadV08(cfg)
	if st.ActiveTheme != "branco-preto" {
		t.Fatalf("arquivo salvo com oceano deveria migrar, veio %s", st.ActiveTheme)
	}
	if len(st.Favorites) != 1 || st.GatewayPort != 3849 {
		t.Fatalf("load perdeu configurações: %+v", st)
	}
	if len(st.CustomThemes) != 1 {
		t.Fatalf("custom sumiu no load: %+v", st.CustomThemes)
	}
	for k, v := range st.CustomThemes[0].Colors {
		if !isGrayHex(v) {
			t.Fatalf("custom salvo cor %s não é cinza: %s", k, v)
		}
	}
}
