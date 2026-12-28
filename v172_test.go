package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// v1.7.2: bug do amigo do Nick — drawtext com y=h0.78 (sem *) e
// "Invalid argument" ao criar Short no Windows.

func TestV172Versao(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão deveria ser v1.7.2-beta, veio %s", Version)
	}
}

func TestV172DrawtextPixelsEEscape(t *testing.T) {
	// fonte Windows: dois-pontos escapado, barras normais
	arg := fonteArgDrawtext(`C:\Windows\Fonts\arialbd.ttf`)
	if arg != `fontfile='C\:/Windows/Fonts/arialbd.ttf':` {
		t.Fatalf("fontfile Windows errado: %s", arg)
	}
	// legenda: y em pixels, nunca h*0.78, escape completo
	f := drawtextLegenda(`C:\Windows\Fonts\arialbd.ttf`, "AÇÃO: 100% d'água, oi; [x]",
		"yellow", 83, 1080, 1920*78/100, 23.870, 24.096, true)
	for _, quer := range []string{"y=1497", `text='AÇÃO\: 100% d’água\, oi\; \[x\]'`,
		"expansion=none", "enable='between(t,23.870,24.096)'", `C\:/Windows/Fonts/arialbd.ttf`} {
		if !strings.Contains(f, quer) {
			t.Errorf("filtro sem %q:\n%s", quer, f)
		}
	}
	if strings.Contains(f, "h*") || strings.Contains(f, "h0.78") {
		t.Errorf("filtro ainda tem expressão de altura: %s", f)
	}
}

func TestV172ErroAmigavel(t *testing.T) {
	err := novoErroFFmpeg("...drawtext...y=h0.78... Error : Invalid argument")
	if strings.Contains(err.Error(), "drawtext") || strings.Contains(err.Error(), "h0.78") {
		t.Fatalf("erro simples despejou detalhe: %s", err.Error())
	}
	simples, detalhe := erroSimplesEDetalhe(err)
	if simples == "" || !strings.Contains(detalhe, "Invalid argument") {
		t.Fatalf("simples/detalhe errados: %q / %q", simples, detalhe)
	}
}

func TestV172DeteccaoSemReabrir(t *testing.T) {
	// caminho salvo pelo usuário é achado na hora, mesmo fora do PATH
	dir := t.TempDir()
	t.Setenv("FREECODE_HOME", dir)
	falso := filepath.Join(dir, "ffmpeg.exe")
	if err := os.WriteFile(falso, []byte("x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := salvarCaminhoFFmpeg(falso); err != nil {
		t.Fatal(err)
	}
	if got := findFFmpeg(); got != falso {
		t.Fatalf("findFFmpeg deveria achar o salvo %s, veio %s", falso, got)
	}
	if err := salvarCaminhoFFmpeg(filepath.Join(dir, "nada.exe")); err == nil {
		t.Fatal("caminho inexistente deveria dar erro claro")
	}
}

// Render real: muitas palavras com tempos, acento/pontuação/%/apóstrofo,
// fonte com dois-pontos no caminho (simula C:/Windows/Fonts).
func TestV172RenderLegendaReal(t *testing.T) {
	if findFFmpeg() == "" {
		t.Skip("sem ffmpeg neste ambiente")
	}
	dir := t.TempDir()
	// fonte real copiada pra um caminho com ":" (igual drive do Windows)
	fonteReal := fabFonteArquivo()
	if fonteReal == "" {
		t.Skip("sem fonte neste ambiente")
	}
	dados, err := os.ReadFile(fonteReal)
	if err != nil {
		t.Fatal(err)
	}
	fonteWin := filepath.Join(dir, "C:arialbd.ttf")
	if err := os.WriteFile(fonteWin, dados, 0o644); err != nil {
		t.Fatal(err)
	}
	roteiro := "Ele acordou na cama: ação! 100% de certeza, d'água gelada; [surpresa] você não vai acreditar nisso aqui."
	var filtros []string
	for _, pt := range fabTemposPalavras(roteiro, 8) {
		filtros = append(filtros, drawtextLegenda(fonteWin, strings.ToUpper(pt.Palavra),
			"yellow", 83, 1080, 1920*78/100, pt.Inicio, pt.Fim, true))
	}
	filtro := "[0:v]" + strings.Join(filtros, ",") + "[v];[1:a]volume=0.5[a]"
	saida := filepath.Join(dir, "legenda.mp4")
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	err = rodarFFmpegFiltroArquivo(ctx, dir, filtro, func(filtroArgs []string) []string {
		args := []string{"-y", "-f", "lavfi", "-i", "color=c=black:s=1080x1920:r=30:d=8",
			"-f", "lavfi", "-i", "anullsrc=r=44100:cl=stereo:d=8"}
		args = append(args, filtroArgs...)
		return append(args, "-map", "[v]", "-map", "[a]", "-t", "8",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-preset", "veryfast",
			"-c:a", "aac", saida)
	})
	if err != nil {
		simples, detalhe := erroSimplesEDetalhe(err)
		t.Fatalf("render com legenda falhou: %s\n%s", simples, detalhe)
	}
	if st, err := os.Stat(saida); err != nil || st.Size() < 10000 {
		t.Fatalf("saída inválida: %v", err)
	}
	// o filtro foi por arquivo e sem expressão h*
	script, _ := os.ReadFile(filepath.Join(dir, "filtro-ffmpeg.txt"))
	if strings.Contains(string(script), "h*0.78") || !strings.Contains(string(script), "y=1497") {
		t.Fatalf("script de filtro errado:\n%s", script)
	}
}

// Short completo da Fábrica com roteiro acentuado (o caminho do amigo).
func TestV172ShortCompleto(t *testing.T) {
	if findFFmpeg() == "" {
		t.Skip("sem ffmpeg neste ambiente")
	}
	dir := t.TempDir()
	pac := fabPacote{
		Modo: "historinha", Tema: "a cama misteriosa",
		Titulo:  "Ele acordou: 100% surpresa!",
		Roteiro: "Ele acordou na cama. Ação: 100% de certeza, d'água gelada; você não vai acreditar no que viu!",
		Cenas:   []string{"quarto", "surpresa"},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	res, err := fabRenderizarShort(ctx, pac, dir,
		fabOpcoesRender{Largura: 540, Altura: 960, DuracaoMax: 6, SemVoz: true},
		func(int, string) {})
	if err != nil {
		simples, detalhe := erroSimplesEDetalhe(err)
		t.Fatalf("Short falhou: %s\n%s", simples, detalhe)
	}
	if res["video"] != "short.mp4" {
		t.Fatalf("resultado inesperado: %v", res)
	}
	if st, err := os.Stat(filepath.Join(dir, "short.mp4")); err != nil || st.Size() < 10000 {
		t.Fatalf("short.mp4 inválido: %v", err)
	}
}
