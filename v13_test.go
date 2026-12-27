package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestV13BlenderNoCatalogo(t *testing.T) {
	def := mcpCatalogByID("blender")
	if def == nil {
		t.Fatal("Blender não está na loja de MCPs")
	}
	if def.Command != "uvx" || len(def.Args) != 1 || def.Args[0] != "mcp-for-blender" {
		t.Fatalf("comando do Blender inesperado: %s %v", def.Command, def.Args)
	}
	if len(mcpCatalogDefs) != 14 {
		t.Fatalf("catálogo deveria ter 14 MCPs (13 + Blender), tem %d", len(mcpCatalogDefs))
	}
}

func TestV13GameStatusMocks(t *testing.T) {
	oldProc, oldAddon, oldFind := gameProcessRunning, gameAddonListening, gameFindBlender
	defer func() { gameProcessRunning, gameAddonListening, gameFindBlender = oldProc, oldAddon, oldFind }()
	gameProcessRunning = func(names ...string) bool { return false }
	gameAddonListening = func() bool { return false }
	gameFindBlender = func() string { return "" }
	clearMCPReqCache()

	cfg := &Config{}
	payload := gameStatusPayload(cfg)
	blender := payload["blender"].(map[string]any)
	if blender["installed"] != false || blender["addonListening"] != false {
		t.Fatalf("blender mock deveria estar não instalado: %v", blender)
	}
	problems := blender["problems"].([]gameProblem)
	if len(problems) == 0 || !strings.Contains(problems[0].Title, "Blender") {
		t.Fatalf("problema PT do Blender faltando: %v", problems)
	}
	roblox := payload["roblox"].(map[string]any)
	if len(roblox["steps"].([]string)) < 4 {
		t.Fatal("passo a passo do Roblox curto demais")
	}
	prompts := payload["prompts"].(map[string][]map[string]string)
	if len(prompts["roblox"]) != 4 || len(prompts["blender"]) != 3 {
		t.Fatalf("prompts prontos faltando: %v", prompts)
	}
	if len(payload["checklist"].([]string)) != 5 {
		t.Fatal("checklist do primeiro jogo faltando")
	}
}

func TestV13ConnectExigeAprovacao(t *testing.T) {
	s := &server{cfg: &Config{}}
	mux := http.NewServeMux()
	registerV13Routes(mux, s)
	req := httptest.NewRequest("POST", "/api/v13/game/connect", strings.NewReader(`{"target":"blender","approved":false}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("sem aprovação deveria ser 400, foi %d", rec.Code)
	}
	var body map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if body["needsApproval"] != true || body["commandLine"] != "uvx mcp-for-blender" {
		t.Fatalf("resposta de aprovação inesperada: %v", body)
	}
	// addon idem
	req = httptest.NewRequest("POST", "/api/v13/game/blender-addon", strings.NewReader(`{"approved":false}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != 400 || body["commandLine"] != "uvx mcp-for-blender install-addon" {
		t.Fatalf("addon sem aprovação: %d %v", rec.Code, body)
	}
	// alvo inválido
	req = httptest.NewRequest("POST", "/api/v13/game/connect", strings.NewReader(`{"target":"x","approved":true}`))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("alvo inválido deveria ser 400, foi %d", rec.Code)
	}
}

func TestV13LegendasPalavraPorPalavra(t *testing.T) {
	words := wordTimings("um dois três quatro", 4)
	if len(words) != 4 || words[0].Start != 0 || words[3].End < 3.9 {
		t.Fatalf("tempos errados: %+v", words)
	}
	srt := buildSRT(words)
	if !strings.Contains(srt, "00:00:00,000 -->") || !strings.Contains(srt, "três") {
		t.Fatalf("SRT inesperado:\n%s", srt)
	}
	if got := scriptTemplate("short", "Roblox"); !strings.Contains(got, "Roblox") {
		t.Fatal("template do Short sem o tema")
	}
}

// Gera um Short real curto com ffmpeg (sem TTS: mock silencioso) e
// confere arquivo, duração e legenda.
func TestV13GeraShortReal(t *testing.T) {
	if videoFFmpegPath() == "" {
		t.Skip("ffmpeg não instalado neste ambiente")
	}
	oldTTS := videoTTSRunner
	defer func() { videoTTSRunner = oldTTS }()
	videoTTSRunner = func(ctx context.Context, text, outBase string) (string, string, error) {
		return "", "sem voz (teste)", fmt.Errorf("mock sem TTS")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	job := &videoJob{ID: "teste", Kind: "short", Title: "Short de teste", Status: "rodando"}
	script := "Você sabia disso sobre Roblox? Testa aí e me conta!"
	if err := renderGenerated(context.Background(), job, "short", "Short de teste", script); err != nil {
		t.Fatalf("render falhou: %v", err)
	}
	st, err := os.Stat(job.Output)
	if err != nil || st.Size() < 10000 {
		t.Fatalf("MP4 não gerado ou pequeno demais: %v %v", job.Output, err)
	}
	if job.Duration < 2 || job.Duration > 30 {
		t.Fatalf("duração inesperada: %.1fs", job.Duration)
	}
	srt, err := os.ReadFile(job.SRT)
	if err != nil || !strings.Contains(string(srt), "Roblox") {
		t.Fatalf("legenda .srt faltando/errada: %v", err)
	}
	if !strings.HasPrefix(job.Output, filepath.Join(home, "Videos", "FreeCode")) {
		t.Fatalf("saída fora da pasta de vídeos: %s", job.Output)
	}
	t.Logf("Short real: %s (%.1fs, %d bytes)", job.Output, job.Duration, st.Size())
}

func TestV13EditarCortaEConverte(t *testing.T) {
	if videoFFmpegPath() == "" {
		t.Skip("ffmpeg não instalado neste ambiente")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	src := filepath.Join(home, "origem.mp4")
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// vídeo de origem sintético de 3s
	job := &videoJob{ID: "origem", Kind: "short", Title: "Origem", Status: "rodando"}
	oldTTS := videoTTSRunner
	defer func() { videoTTSRunner = oldTTS }()
	videoTTSRunner = func(ctx context.Context, text, outBase string) (string, string, error) {
		return "", "sem voz (teste)", fmt.Errorf("mock")
	}
	if err := renderGenerated(ctx, job, "short", "Origem", "Um dois três quatro cinco seis sete oito."); err != nil {
		t.Fatalf("origem falhou: %v", err)
	}
	src = job.Output
	edit := &videoJob{ID: "edit", Kind: "editar", Title: "Cortado", Status: "rodando"}
	err := renderEdit(ctx, edit, videoGenerateInput{Kind: "editar", Title: "Cortado",
		Files: []string{src}, Start: 0.5, End: 1.5, Width: 720, Height: 1280, Format: "mp4",
		Caption: "legenda de teste aqui"})
	if err != nil {
		t.Fatalf("editar falhou: %v", err)
	}
	if edit.Duration < 0.5 || edit.Duration > 2.0 {
		t.Fatalf("corte com duração inesperada: %.2fs", edit.Duration)
	}
	if _, err := os.Stat(edit.Output); err != nil {
		t.Fatalf("editado não existe: %v", err)
	}
}
