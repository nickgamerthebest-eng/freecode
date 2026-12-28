package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/render.go, símbolos com prefixo fab).

// Renderização: cenas 2D desenhadas por código (PNG via Go), personagem
// animado por cima (ffmpeg overlay), narração TTS, legenda palavra por
// palavra queimada, música sintetizada a 50% da voz. MP4 9:16.

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func fabFFmpegPath() string {
	p, _ := exec.LookPath("ffmpeg")
	return p
}

func fabFonteArquivo() string {
	candidatas := []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
		"/usr/share/fonts/truetype/liberation/LiberationSans-Bold.ttf",
		"C:\\Windows\\Fonts\\arialbd.ttf",
		"/System/Library/Fonts/Supplemental/Arial Bold.ttf",
		"/Library/Fonts/Arial Bold.ttf",
	}
	for _, c := range candidatas {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}

func fabHexCor(s string) color.RGBA {
	s = strings.TrimPrefix(s, "#")
	if len(s) != 6 {
		return color.RGBA{59, 130, 246, 255}
	}
	n, _ := strconv.ParseUint(s, 16, 32)
	return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
}

func fabMisturar(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		uint8(float64(a.B)*(1-t) + float64(b.B)*t), 255}
}

func fabRetangulo(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	draw.Draw(img, image.Rect(x0, y0, x1, y1), &image.Uniform{c}, image.Point{}, draw.Over)
}

func fabCirculo(img *image.RGBA, cx, cy, r int, c color.RGBA) {
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r*r && image.Pt(x, y).In(img.Bounds()) {
				img.Set(x, y, c)
			}
		}
	}
}

// fundoCena desenha o cenário 2D de cada modo/cena (540x960, escala 2x no render).
func fabFundoCena(modo string, cena int, corTema color.RGBA) *image.RGBA {
	W, H := 540, 960
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	var topo, base color.RGBA
	switch modo {
	case "historinha":
		topo, base = color.RGBA{18, 16, 43, 255}, color.RGBA{58, 38, 92, 255}
	case "cartoon":
		topo, base = color.RGBA{255, 214, 165, 255}, color.RGBA{255, 150, 120, 255}
	case "minecraft":
		topo, base = color.RGBA{125, 211, 252, 255}, color.RGBA{74, 222, 128, 255}
	case "tutorial":
		topo, base = color.RGBA{10, 18, 38, 255}, color.RGBA{23, 52, 110, 255}
	default:
		topo, base = color.RGBA{30, 27, 55, 255}, fabMisturar(corTema, color.RGBA{0, 0, 0, 255}, 0.45)
	}
	for y := 0; y < H; y++ {
		c := fabMisturar(topo, base, float64(y)/float64(H))
		fabRetangulo(img, 0, y, W, y+1, c)
	}
	// chão
	fabRetangulo(img, 0, H-170, W, H, fabMisturar(base, color.RGBA{0, 0, 0, 255}, 0.35))
	desloc := cena * 67 % 200
	switch modo {
	case "historinha":
		fabCirculo(img, 440, 140, 52, color.RGBA{245, 240, 200, 255}) // lua
		fabCirculo(img, 418, 128, 46, topo)
		for i := 0; i < 5; i++ { // casas/prédios escuros
			x := (i*125+desloc)%(W+80) - 40
			h := 220 + (i*53+cena*31)%160
			fabRetangulo(img, x, H-170-h, x+92, H-170, color.RGBA{22, 20, 40, 255})
			fabRetangulo(img, x+16, H-170-h+34, x+38, H-170-h+62, color.RGBA{250, 204, 21, 255})
			fabRetangulo(img, x+52, H-170-h+80, x+74, H-170-h+108, color.RGBA{250, 204, 21, 160})
		}
	case "minecraft":
		fabCirculo(img, 90, 120, 44, color.RGBA{254, 240, 138, 255}) // sol quadrado-ish
		for i := 0; i < 7; i++ {                                     // blocos de parkour
			x := (i*92+desloc)%(W+60) - 30
			y := H - 260 - (i%3)*95 - cena*8
			fabRetangulo(img, x, y, x+76, y+34, color.RGBA{34, 197, 94, 255})
			fabRetangulo(img, x, y+34, x+76, y+76, color.RGBA{146, 96, 54, 255})
		}
	case "tutorial":
		// janela de terminal
		fabRetangulo(img, 46, 210, W-46, 620, color.RGBA{8, 12, 24, 255})
		fabRetangulo(img, 46, 210, W-46, 262, color.RGBA{30, 41, 70, 255})
		fabCirculo(img, 82, 236, 11, color.RGBA{239, 68, 68, 255})
		fabCirculo(img, 116, 236, 11, color.RGBA{245, 158, 11, 255})
		fabCirculo(img, 150, 236, 11, color.RGBA{34, 197, 94, 255})
		for i := 0; i < 6; i++ {
			larg := 300 - (i*47+cena*29)%180
			c := color.RGBA{74, 222, 128, 255}
			if i%3 == 1 {
				c = color.RGBA{96, 165, 250, 255}
			}
			fabRetangulo(img, 78, 300+i*48, 78+larg, 322+i*48, c)
		}
	case "cartoon":
		fabCirculo(img, 452, 128, 50, color.RGBA{255, 240, 170, 255})
		// objeto icônico gigante da cena
		cx, cy := 390, 560
		fabCirculo(img, cx, cy, 118, fabMisturar(corTema, color.RGBA{255, 255, 255, 255}, 0.25))
		fabCirculo(img, cx-38, cy-34, 20, color.RGBA{255, 255, 255, 200})
		fabRetangulo(img, 40, 640, 300, 700, color.RGBA{146, 64, 90, 255}) // sofá
		fabRetangulo(img, 40, 590, 96, 700, color.RGBA{170, 80, 110, 255})
	default:
		for i := 0; i < 6; i++ {
			fabCirculo(img, (i*113+desloc)%W, 150+(i*97+cena*41)%420, 26+(i%3)*14,
				fabMisturar(corTema, color.RGBA{255, 255, 255, 255}, 0.35))
		}
	}
	return img
}

// personagem desenha o mascote cabeça-redonda com expressão por cena.
func fabPersonagem(corTema color.RGBA, cena int) *image.RGBA {
	W, H := 300, 380
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	pele := color.RGBA{255, 214, 170, 255}
	// corpo
	fabRetangulo(img, 88, 216, 212, 340, corTema)
	fabRetangulo(img, 88, 216, 212, 246, fabMisturar(corTema, color.RGBA{0, 0, 0, 255}, 0.25))
	// braços
	fabRetangulo(img, 46, 232, 92, 316, fabMisturar(corTema, color.RGBA{0, 0, 0, 255}, 0.15))
	fabRetangulo(img, 208, 232, 254, 316, fabMisturar(corTema, color.RGBA{0, 0, 0, 255}, 0.15))
	fabCirculo(img, 68, 326, 20, pele)
	fabCirculo(img, 232, 326, 20, pele)
	// pernas
	fabRetangulo(img, 104, 340, 140, 378, color.RGBA{31, 41, 55, 255})
	fabRetangulo(img, 162, 340, 198, 378, color.RGBA{31, 41, 55, 255})
	// cabeça redonda
	fabCirculo(img, 150, 122, 104, pele)
	// cabelo
	for y := 18; y < 92; y++ {
		for x := 46; x < 254; x++ {
			dx, dy := x-150, y-122
			if dx*dx+dy*dy <= 104*104 {
				img.Set(x, y, color.RGBA{55, 38, 28, 255})
			}
		}
	}
	// olhos (surpresa na cena 2)
	olho := 13
	if cena == 2 {
		olho = 19
	}
	fabCirculo(img, 112, 132, olho, color.RGBA{20, 20, 25, 255})
	fabCirculo(img, 188, 132, olho, color.RGBA{20, 20, 25, 255})
	fabCirculo(img, 116, 127, 4, color.RGBA{255, 255, 255, 255})
	fabCirculo(img, 192, 127, 4, color.RGBA{255, 255, 255, 255})
	// boca: sorriso, ou "o" de surpresa
	if cena == 2 {
		fabCirculo(img, 150, 182, 17, color.RGBA{120, 53, 53, 255})
	} else {
		for a := 0.15; a < math.Pi-0.15; a += 0.02 {
			x := 150 + int(38*math.Cos(a))
			y := 168 + int(24*math.Sin(a))
			fabCirculo(img, x, y, 5, color.RGBA{120, 53, 53, 255})
		}
	}
	// bochechas
	fabCirculo(img, 84, 168, 15, color.RGBA{244, 150, 150, 255})
	fabCirculo(img, 216, 168, 15, color.RGBA{244, 150, 150, 255})
	return img
}

func fabSalvarPNG(caminho string, img image.Image) error {
	f, err := os.Create(caminho)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

// musicaWAV sintetiza uma caminha de acordes livre (gerada aqui, sem
// copyright) pra tocar a 50% do nível da voz.
func fabMusicaWAV(caminho string, segundos float64) error {
	const taxa = 44100
	n := int(segundos * taxa)
	acordes := [][3]float64{{261.6, 329.6, 392}, {220, 261.6, 329.6}, {174.6, 220, 261.6}, {196, 246.9, 293.7}}
	dados := make([]byte, 44+n*2)
	copy(dados, "RIFF")
	fabPut32(dados[4:], uint32(36+n*2))
	copy(dados[8:], "WAVEfmt ")
	fabPut32(dados[16:], 16)
	fabPut16(dados[20:], 1)
	fabPut16(dados[22:], 1)
	fabPut32(dados[24:], taxa)
	fabPut32(dados[28:], taxa*2)
	fabPut16(dados[32:], 2)
	fabPut16(dados[34:], 16)
	copy(dados[36:], "data")
	fabPut32(dados[40:], uint32(n*2))
	for i := 0; i < n; i++ {
		t := float64(i) / taxa
		ac := acordes[int(t/2)%len(acordes)]
		v := 0.0
		for _, f := range ac {
			v += math.Sin(2*math.Pi*f*t) * 0.16
		}
		v += math.Sin(2*math.Pi*ac[0]*2*t) * 0.05 * math.Max(0, math.Sin(2*math.Pi*0.5*t))
		s := int16(v * 32767 * 0.5)
		dados[44+i*2] = byte(s)
		dados[45+i*2] = byte(s >> 8)
	}
	return os.WriteFile(caminho, dados, 0o644)
}

func fabPut16(b []byte, v uint16) { b[0], b[1] = byte(v), byte(v>>8) }
func fabPut32(b []byte, v uint32) {
	b[0], b[1], b[2], b[3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24)
}

// narrar tenta edge-tts (uvx), voz do macOS (say), espeak; sem TTS,
// devolve vazio e o vídeo sai com música + legenda (declarado).
func fabNarrar(ctx context.Context, texto, dir string) (string, string) {
	if uvx, err := exec.LookPath("uvx"); err == nil {
		out := filepath.Join(dir, "voz.mp3")
		cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		cmd := hiddenCmdContext(cctx, uvx, "edge-tts", "--voice", "pt-BR-FranciscaNeural",
			"--text", texto, "--write-media", out)
		err := cmd.Run()
		cancel()
		if err == nil {
			if st, e := os.Stat(out); e == nil && st.Size() > 1000 {
				return out, "voz neural pt-BR (edge-tts)"
			}
		}
	}
	if runtime.GOOS == "darwin" {
		if say, err := exec.LookPath("say"); err == nil {
			out := filepath.Join(dir, "voz.aiff")
			if hiddenCmdContext(ctx, say, "-v", "Luciana", "-o", out, texto).Run() == nil {
				return out, "voz do macOS (say)"
			}
		}
	}
	for _, nome := range []string{"espeak-ng", "espeak"} {
		if p, err := exec.LookPath(nome); err == nil {
			out := filepath.Join(dir, "voz.wav")
			if hiddenCmdContext(ctx, p, "-v", "pt-br", "-s", "165", "-w", out, texto).Run() == nil {
				return out, "voz do sistema (" + nome + ")"
			}
		}
	}
	return "", "sem voz neste PC (instale uv pra voz neural) — música + legenda"
}

func fabDuracaoAudio(caminho string) float64 {
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0
	}
	out, err := hiddenCmd(ffprobe, "-v", "error", "-show_entries", "format=duration",
		"-of", "csv=p=0", caminho).Output()
	if err != nil {
		return 0
	}
	d, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return d
}

type fabPalavraTempo struct {
	Palavra string
	Inicio  float64
	Fim     float64
}

func fabTemposPalavras(roteiro string, total float64) []fabPalavraTempo {
	palavras := strings.Fields(roteiro)
	if len(palavras) == 0 || total <= 0 {
		return nil
	}
	peso := 0.0
	pesos := make([]float64, len(palavras))
	for i, p := range palavras {
		pesos[i] = float64(len([]rune(p))) + 2
		if strings.HasSuffix(p, ".") || strings.HasSuffix(p, "!") || strings.HasSuffix(p, "?") {
			pesos[i] += 4
		}
		peso += pesos[i]
	}
	var out []fabPalavraTempo
	t := 0.15
	util := total - 0.3
	for i, p := range palavras {
		d := util * pesos[i] / peso
		out = append(out, fabPalavraTempo{p, t, t + d})
		t += d
	}
	return out
}

func fabEscaparDrawtext(s string) string {
	r := strings.NewReplacer("\\", "\\\\", "'", "\\'", ":", "\\:", "%", "\\%")
	return r.Replace(s)
}

func fabRodarFFmpeg(ctx context.Context, args ...string) error {
	cmd := hiddenCmdContext(ctx, fabFFmpegPath(), args...)
	saida, err := cmd.CombinedOutput()
	if err != nil {
		trecho := string(saida)
		if len(trecho) > 600 {
			trecho = trecho[len(trecho)-600:]
		}
		return fmt.Errorf("ffmpeg falhou: %s", strings.TrimSpace(trecho))
	}
	return nil
}

type fabOpcoesRender struct {
	Largura, Altura int
	DuracaoMax      float64 // testes: corta a duração
	SemVoz          bool
}

func fabRenderizarShort(ctx context.Context, p fabPacote, dir string, op fabOpcoesRender, progresso func(int, string)) (map[string]any, error) {
	if fabFFmpegPath() == "" {
		return nil, fmt.Errorf("ffmpeg não encontrado neste PC — instale o ffmpeg (Windows: winget install ffmpeg; Mac: brew install ffmpeg; Linux: sudo apt install ffmpeg) e abra de novo")
	}
	if op.Largura == 0 {
		op.Largura, op.Altura = 1080, 1920
	}
	modo, _ := fabModoPorID(p.Modo)
	cor := fabHexCor(modo.Cor)
	tmp := filepath.Join(dir, ".tmp")
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	progresso(8, "Narrando o roteiro…")
	voz, vozNome := "", "sem voz (desligada)"
	if !op.SemVoz {
		voz, vozNome = fabNarrar(ctx, p.Roteiro, tmp)
	}
	duracao := 0.0
	if voz != "" {
		duracao = fabDuracaoAudio(voz)
	}
	if duracao <= 0 {
		duracao = float64(len(strings.Fields(p.Roteiro))) / 2.6
	}
	if duracao < 6 {
		duracao = 6
	}
	if op.DuracaoMax > 0 && duracao > op.DuracaoMax {
		duracao = op.DuracaoMax
	}

	progresso(22, "Desenhando as cenas 2D…")
	cenas := p.Cenas
	if len(cenas) == 0 {
		cenas = []string{"cena única"}
	}
	var segmentos []string
	durCena := duracao / float64(len(cenas))
	fonte := fabFonteArquivo()
	for i, cena := range cenas {
		bg := filepath.Join(tmp, fmt.Sprintf("bg%d.png", i))
		ch := filepath.Join(tmp, fmt.Sprintf("ch%d.png", i))
		if err := fabSalvarPNG(bg, fabFundoCena(p.Modo, i, cor)); err != nil {
			return nil, err
		}
		if err := fabSalvarPNG(ch, fabPersonagem(cor, i)); err != nil {
			return nil, err
		}
		seg := filepath.Join(tmp, fmt.Sprintf("seg%d.mp4", i))
		// personagem anda e pula (overlay animado), zoom leve no fundo
		filtro := fmt.Sprintf("[0:v]scale=%d:%d,zoompan=z='1+0.04*on/150':d=1:s=%dx%d:fps=30[bg];"+
			"[1:v]scale=%d:-1[ch];[bg][ch]overlay=x='%d+90*sin(t*0.9+%d)':y='%d-26*abs(sin(t*3.2))'[v]",
			op.Largura, op.Altura, op.Largura, op.Altura, op.Largura*46/100,
			op.Largura*8/100, i, op.Altura*52/100)
		_ = cena
		if err := fabRodarFFmpeg(ctx, "-y", "-loop", "1", "-t", fmt.Sprint(durCena), "-i", bg,
			"-loop", "1", "-t", fmt.Sprint(durCena), "-i", ch,
			"-filter_complex", filtro, "-map", "[v]", "-r", "30",
			"-c:v", "libx264", "-pix_fmt", "yuv420p", "-preset", "veryfast", seg); err != nil {
			return nil, err
		}
		segmentos = append(segmentos, seg)
		progresso(22+30*(i+1)/len(cenas), "Cena "+cena+" pronta")
	}

	progresso(56, "Juntando cenas, legenda e música…")
	lista := filepath.Join(tmp, "lista.txt")
	var linhas []string
	for _, s := range segmentos {
		linhas = append(linhas, "file '"+s+"'")
	}
	if err := os.WriteFile(lista, []byte(strings.Join(linhas, "\n")), 0o644); err != nil {
		return nil, err
	}
	junto := filepath.Join(tmp, "junto.mp4")
	if err := fabRodarFFmpeg(ctx, "-y", "-f", "concat", "-safe", "0", "-i", lista,
		"-c", "copy", junto); err != nil {
		return nil, err
	}
	musica := filepath.Join(tmp, "musica.wav")
	if err := fabMusicaWAV(musica, duracao+1); err != nil {
		return nil, err
	}

	// legenda palavra por palavra + título
	fonteArg := ""
	if fonte != "" {
		fonteArg = "fontfile='" + strings.ReplaceAll(fonte, "\\", "/") + "':"
	}
	var filtros []string
	// título em até 2 linhas curtas, nunca cortado nas bordas
	linhasTitulo := []string{}
	linhaAtual := ""
	for _, palavra := range strings.Fields(p.Titulo) {
		if len([]rune(linhaAtual))+len([]rune(palavra)) > 24 && linhaAtual != "" {
			linhasTitulo = append(linhasTitulo, linhaAtual)
			linhaAtual = palavra
		} else {
			linhaAtual = strings.TrimSpace(linhaAtual + " " + palavra)
		}
		if len(linhasTitulo) == 2 {
			break
		}
	}
	if linhaAtual != "" && len(linhasTitulo) < 2 {
		linhasTitulo = append(linhasTitulo, linhaAtual)
	}
	for i, linha := range linhasTitulo {
		filtros = append(filtros, fmt.Sprintf("drawtext=%stext='%s':fontcolor=white:fontsize=%d:x=(w-text_w)/2:y=h*0.05+%d:box=1:boxcolor=black@0.5:boxborderw=14",
			fonteArg, fabEscaparDrawtext(linha), op.Largura/18, i*op.Largura/13))
	}
	for _, pt := range fabTemposPalavras(p.Roteiro, duracao) {
		filtros = append(filtros, fmt.Sprintf("drawtext=%stext='%s':fontcolor=yellow:fontsize=%d:x=(w-text_w)/2:y=h*0.78:box=1:boxcolor=black@0.6:boxborderw=14:enable='between(t,%.3f,%.3f)'",
			fonteArg, fabEscaparDrawtext(strings.ToUpper(pt.Palavra)), op.Largura/13, pt.Inicio, pt.Fim))
	}

	saida := filepath.Join(dir, "short.mp4")
	args := []string{"-y", "-i", junto}
	if voz != "" {
		args = append(args, "-i", voz, "-i", musica,
			"-filter_complex", "[0:v]"+strings.Join(filtros, ",")+"[v];[1:a]volume=1.0[voz];[2:a]volume=0.22[mus];[voz][mus]amix=inputs=2:duration=first:dropout_transition=0[a]",
			"-map", "[v]", "-map", "[a]")
	} else {
		args = append(args, "-i", musica,
			"-filter_complex", "[0:v]"+strings.Join(filtros, ",")+"[v];[1:a]volume=0.5[a]",
			"-map", "[v]", "-map", "[a]")
	}
	args = append(args, "-t", fmt.Sprint(duracao), "-c:v", "libx264", "-pix_fmt", "yuv420p",
		"-preset", "veryfast", "-c:a", "aac", "-b:a", "160k", "-movflags", "+faststart", saida)
	if err := fabRodarFFmpeg(ctx, args...); err != nil {
		return nil, err
	}

	progresso(86, "Thumbnail e prévia leve…")
	thumb := filepath.Join(dir, "thumbnail.jpg")
	_ = fabRodarFFmpeg(ctx, "-y", "-ss", "1", "-i", saida, "-frames:v", "1",
		"-vf", fmt.Sprintf("scale=%d:%d", op.Largura, op.Altura), thumb)
	preview := filepath.Join(dir, "short-preview.mp4")
	_ = fabRodarFFmpeg(ctx, "-y", "-i", saida, "-vf", "scale=360:640",
		"-c:v", "libx264", "-crf", "30", "-preset", "veryfast", "-c:a", "aac", "-b:a", "64k", preview)

	// pacote de texto pra subir manual
	_ = os.WriteFile(filepath.Join(dir, "titulo.txt"), []byte(p.Titulo+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "descricao.txt"), []byte(p.Descricao+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "tags.txt"), []byte(strings.Join(p.Tags, ", ")+"\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "roteiro.txt"), []byte(p.Roteiro+"\n"), 0o644)
	progresso(100, "Short pronto!")
	return map[string]any{
		"video": "short.mp4", "preview": "short-preview.mp4", "thumbnail": "thumbnail.jpg",
		"duracao": duracao, "voz": vozNome, "musica": "música sintetizada livre (gerada no app), a 50% da voz",
	}, nil
}

// compilar junta vários Shorts num vídeo longo 16:9 (técnica do Nick
// pra somar horas de exibição), com fundo borrado nas laterais.
func fabCompilar(ctx context.Context, videos []string, saida string, progresso func(int, string)) error {
	if fabFFmpegPath() == "" {
		return fmt.Errorf("ffmpeg não encontrado neste PC")
	}
	if len(videos) < 2 {
		return fmt.Errorf("escolha pelo menos 2 Shorts pra compilar")
	}
	tmp, err := os.MkdirTemp("", "fabrica-compilado")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	var partes []string
	for i, v := range videos {
		parte := filepath.Join(tmp, fmt.Sprintf("parte%d.mp4", i))
		filtro := "[0:v]split[a][b];[a]scale=1920:1080:force_original_aspect_ratio=increase,crop=1920:1080,boxblur=24[bg];" +
			"[b]scale=-2:1080[fg];[bg][fg]overlay=(W-w)/2:0[v]"
		if err := fabRodarFFmpeg(ctx, "-y", "-i", v, "-filter_complex", filtro,
			"-map", "[v]", "-map", "0:a?", "-r", "30", "-c:v", "libx264", "-pix_fmt", "yuv420p",
			"-preset", "veryfast", "-c:a", "aac", "-b:a", "160k", "-ar", "44100", parte); err != nil {
			return err
		}
		partes = append(partes, parte)
		progresso(70*(i+1)/len(videos), fmt.Sprintf("Parte %d de %d pronta", i+1, len(videos)))
	}
	lista := filepath.Join(tmp, "lista.txt")
	var linhas []string
	for _, p := range partes {
		linhas = append(linhas, "file '"+p+"'")
	}
	if err := os.WriteFile(lista, []byte(strings.Join(linhas, "\n")), 0o644); err != nil {
		return err
	}
	progresso(85, "Juntando o compilado…")
	if err := fabRodarFFmpeg(ctx, "-y", "-f", "concat", "-safe", "0", "-i", lista,
		"-c", "copy", "-movflags", "+faststart", saida); err != nil {
		return err
	}
	progresso(100, "Compilado pronto!")
	return nil
}
