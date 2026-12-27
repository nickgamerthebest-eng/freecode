package main

/* v1.3 "Modo Vídeo": gerador guiado local com ffmpeg.
   Short 9:16, tutorial 16:9 (+thumbnail), historinha animada simples
   e editar vídeo existente (cortar/juntar/legendar/converter).
   Honesto: não é editor visual completo — é pipeline por código:
   roteiro (editável, template ou pedido no chat) → narração TTS
   (edge-tts neural via uvx quando der; senão espeak do sistema; senão
   sem voz, só legenda — sempre declarado) → legenda palavra por
   palavra com tempos do roteiro → MP4 com prévia no app.
   Progresso com cancelamento; saída em ~/Videos/FreeCode (ou
   Videos/FreeCode no Windows). */

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var (
	videoFFmpegPath  = func() string { p, _ := exec.LookPath("ffmpeg"); return p }
	videoFFprobePath = func() string { p, _ := exec.LookPath("ffprobe"); return p }
	videoTTSRunner   = defaultVideoTTS
)

func videoOutputDir() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, "Videos", "FreeCode")
	if runtime.GOOS == "darwin" {
		dir = filepath.Join(home, "Movies", "FreeCode") // pasta Filmes do Mac
	}
	_ = os.MkdirAll(dir, 0o755)
	return dir
}

func ffmpegInstallGuide() map[string]any {
	switch runtime.GOOS {
	case "windows":
		return map[string]any{"commandLine": "winget install --id=Gyan.FFmpeg -e", "canRun": true,
			"guide": "Clique em instalar e aprove: o Windows baixa o ffmpeg oficial pelo winget. Depois feche e abra o FreeCode."}
	case "darwin":
		return map[string]any{"commandLine": "brew install ffmpeg", "canRun": true,
			"guide": "Precisa do Homebrew. Clique em instalar e aprove, ou rode o comando no Terminal."}
	default:
		return map[string]any{"commandLine": "sudo apt install ffmpeg", "canRun": false,
			"guide": "No Linux a instalação pede senha de administrador, então o FreeCode não roda sozinho: copie o comando, rode no terminal e volte aqui."}
	}
}

// ---------- TTS ----------

// defaultVideoTTS tenta edge-tts (neural, grátis, precisa internet)
// via uvx; depois espeak-ng/espeak do sistema. Devolve caminho do
// áudio e descrição honesta da voz usada.
func defaultVideoTTS(ctx context.Context, text, outBase string) (string, string, error) {
	if uvx, err := exec.LookPath("uvx"); err == nil {
		out := outBase + ".mp3"
		cctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		cmd := exec.CommandContext(cctx, uvx, "edge-tts", "--voice", "pt-BR-FranciscaNeural",
			"--text", text, "--write-media", out)
		err := cmd.Run()
		cancel()
		if err == nil {
			if st, serr := os.Stat(out); serr == nil && st.Size() > 1000 {
				return out, "voz neural pt-BR (edge-tts, precisa de internet)", nil
			}
		}
	}
	if runtime.GOOS == "darwin" {
		// Voz do próprio macOS (say), sem instalar nada. Luciana é a
		// voz pt-BR padrão; se não estiver baixada, tenta a padrão.
		if say, err := exec.LookPath("say"); err == nil {
			out := outBase + ".aiff"
			for _, args := range [][]string{
				{"-v", "Luciana", "-o", out, text},
				{"-o", out, text},
			} {
				cctx, cancel := context.WithTimeout(ctx, time.Minute)
				err := exec.CommandContext(cctx, say, args...).Run()
				cancel()
				if err == nil {
					if st, serr := os.Stat(out); serr == nil && st.Size() > 1000 {
						return out, "voz do macOS (say)", nil
					}
				}
			}
		}
	}
	for _, name := range []string{"espeak-ng", "espeak"} {
		if p, err := exec.LookPath(name); err == nil {
			out := outBase + ".wav"
			cctx, cancel := context.WithTimeout(ctx, time.Minute)
			err := exec.CommandContext(cctx, p, "-v", "pt-br", "-s", "165", "-w", out, text).Run()
			cancel()
			if err == nil {
				if st, serr := os.Stat(out); serr == nil && st.Size() > 1000 {
					return out, "voz robótica do sistema (" + name + ")", nil
				}
			}
		}
	}
	return "", "sem voz (nenhum TTS disponível: instale o uv pra voz neural, ou o espeak-ng)", fmt.Errorf("nenhum TTS disponível")
}

func probeDuration(path string) float64 {
	ffprobe := videoFFprobePath()
	if ffprobe == "" {
		return 0
	}
	out, err := exec.Command(ffprobe, "-v", "error", "-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1", path).Output()
	if err != nil {
		return 0
	}
	d, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return d
}

// ---------- roteiro / legendas ----------

func splitSentences(script string) []string {
	parts := regexp.MustCompile(`[^.!?\n]+[.!?]?`).FindAllString(script, -1)
	out := []string{}
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 && strings.TrimSpace(script) != "" {
		out = []string{strings.TrimSpace(script)}
	}
	return out
}

type wordTime struct {
	Word       string
	Start, End float64
}

// wordTimings distribui as palavras pela duração total, proporcional
// ao tamanho de cada palavra (aproximação honesta do roteiro).
func wordTimings(script string, total float64) []wordTime {
	words := strings.Fields(script)
	if len(words) == 0 || total <= 0 {
		return nil
	}
	weights := make([]float64, len(words))
	sum := 0.0
	for i, w := range words {
		weights[i] = float64(utf8.RuneCountInString(w)) + 2
		sum += weights[i]
	}
	out := make([]wordTime, len(words))
	at := 0.0
	for i, w := range words {
		d := total * weights[i] / sum
		out[i] = wordTime{w, at, at + d}
		at += d
	}
	return out
}

func srtTime(sec float64) string {
	ms := int(sec * 1000)
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func buildSRT(words []wordTime) string {
	var b strings.Builder
	for i, w := range words {
		fmt.Fprintf(&b, "%d\n%s --> %s\n%s\n\n", i+1, srtTime(w.Start), srtTime(w.End), w.Word)
	}
	return b.String()
}

func scriptTemplate(kind, theme string) string {
	if strings.TrimSpace(theme) == "" {
		theme = "um tema legal"
	}
	switch kind {
	case "tutorial":
		return fmt.Sprintf("Hoje eu vou te mostrar %s, passo a passo e sem complicação. "+
			"Primeiro, olha a tela: é aqui que tudo começa. "+
			"Depois, segue cada passo com calma, na ordem. "+
			"Se der algum erro, volta um passo e confere de novo. "+
			"Pronto! Agora você já sabe %s. Se ajudou, compartilha com um amigo.", theme, theme)
	case "historinha":
		return fmt.Sprintf("Era uma vez, num lugar bem longe, alguém que sonhava com %s. "+
			"Um dia, apareceu um problema enorme no caminho. "+
			"Mas com coragem e um plano esperto, tudo começou a mudar. "+
			"No fim, deu tudo certo — e a aventura ficou pra história.", theme)
	default: // short
		return fmt.Sprintf("Você sabia disso sobre %s? "+
			"Quase ninguém percebe, mas faz toda a diferença. "+
			"Olha só como é simples quando você entende o truque. "+
			"Testa aí e me conta se funcionou pra você!", theme)
	}
}

// ---------- jobs ----------

type videoJob struct {
	ID       string  `json:"id"`
	Kind     string  `json:"kind"`
	Title    string  `json:"title"`
	Status   string  `json:"status"` // rodando|pronto|erro|cancelado
	Progress int     `json:"progress"`
	Step     string  `json:"step"`
	Output   string  `json:"output,omitempty"`
	Thumb    string  `json:"thumb,omitempty"`
	SRT      string  `json:"srt,omitempty"`
	Duration float64 `json:"duration,omitempty"`
	Voice    string  `json:"voice,omitempty"`
	Error    string  `json:"error,omitempty"`
	cancel   context.CancelFunc
}

var (
	videoJobsMu sync.Mutex
	videoJobs   = map[string]*videoJob{}
	videoSeq    int
)

func (j *videoJob) set(progress int, step string) {
	videoJobsMu.Lock()
	j.Progress, j.Step = progress, step
	videoJobsMu.Unlock()
}

func slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	repl := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ç", "c")
	s = repl.Replace(s)
	s = regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if len(s) > 40 {
		s = s[:40]
	}
	if s == "" {
		s = "video"
	}
	return s
}

func drawtextEscape(s string) string {
	r := strings.NewReplacer("\\", "\\\\", ":", "\\:", "'", "\\'", "%", "\\%", ",", "\\,", "[", "\\[", "]", "\\]")
	return r.Replace(s)
}

func findFontFile() string {
	candidates := []string{
		"/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
		"/usr/share/fonts/truetype/noto/NotoSans-Bold.ttf",
		`C:\Windows\Fonts\arialbd.ttf`,
		"/System/Library/Fonts/Supplemental/Arial Bold.ttf",
		"/Library/Fonts/Arial Bold.ttf",
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	// qualquer NotoSans regular
	if m, _ := filepath.Glob("/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf"); len(m) > 0 {
		return m[0]
	}
	return ""
}

// renderGenerated: Short/tutorial/historinha a partir do roteiro.
func renderGenerated(ctx context.Context, job *videoJob, kind, title, script string) error {
	ffmpeg := videoFFmpegPath()
	if ffmpeg == "" {
		return fmt.Errorf("ffmpeg não encontrado neste PC — use o botão de instalar guiado na tela Fazer vídeo")
	}
	w, h := 1080, 1920
	if kind == "tutorial" {
		w, h = 1920, 1080
	}
	outDir := videoOutputDir()
	stamp := time.Now().Format("20060102-150405")
	base := filepath.Join(outDir, slugify(title)+"-"+stamp)
	work, err := os.MkdirTemp("", "freecode-video-")
	if err != nil {
		work = outDir
	} else {
		defer os.RemoveAll(work)
	}

	job.set(10, "Gerando a narração…")
	audioPath, voice, ttsErr := videoTTSRunner(ctx, script, filepath.Join(work, "voz"))
	job.Voice = voice
	duration := 0.0
	if ttsErr == nil {
		duration = probeDuration(audioPath)
	}
	if duration <= 0 {
		words := len(strings.Fields(script))
		duration = float64(words) * 0.42
		if duration < 4 {
			duration = 4
		}
		if duration > 120 {
			duration = 120
		}
	}
	duration += 0.6 // respiro no fim

	job.set(35, "Montando as legendas palavra por palavra…")
	words := wordTimings(script, duration-0.6)
	srtPath := base + ".srt"
	_ = os.WriteFile(srtPath, []byte(buildSRT(words)), 0o644)
	job.SRT = srtPath

	font := findFontFile()
	fontArg := ""
	if font != "" {
		fontArg = "fontfile='" + strings.ReplaceAll(font, "\\", "/") + "':"
	}
	// fundo + título + legenda palavra por palavra (drawtext com enable)
	var filters []string
	bg := "0x111111"
	if kind == "historinha" {
		bg = "0x1a1a2e"
	}
	filters = append(filters, fmt.Sprintf("drawbox=x=0:y=0:w=iw:h=ih:color=%s:t=fill", bg))
	if kind == "tutorial" {
		// janela fake animada: barra de título + linhas de "código"
		filters = append(filters,
			"drawbox=x=iw*0.08:y=ih*0.16:w=iw*0.84:h=ih*0.62:color=0x1f1f1f:t=fill",
			"drawbox=x=iw*0.08:y=ih*0.16:w=iw*0.84:h=54:color=0x2c2c2c:t=fill",
			"drawbox=x=iw*0.11:y=ih*0.30:w=iw*0.5:h=22:color=0x8a8a8a:t=fill:enable='gte(t,0.5)'",
			"drawbox=x=iw*0.11:y=ih*0.37:w=iw*0.68:h=22:color=0x6a6a6a:t=fill:enable='gte(t,1.2)'",
			"drawbox=x=iw*0.11:y=ih*0.44:w=iw*0.42:h=22:color=0x8a8a8a:t=fill:enable='gte(t,1.9)'",
			"drawbox=x=iw*0.11:y=ih*0.51:w=iw*0.6:h=22:color=0x6a6a6a:t=fill:enable='gte(t,2.6)'")
	}
	if kind == "historinha" {
		// personagem simples andando + sol/cenário
		filters = append(filters,
			"drawbox=x=iw*0.78:y=ih*0.10:w=90:h=90:color=0xf5d76e:t=fill",
			"drawbox=x=0:y=ih*0.72:w=iw:h=ih*0.28:color=0x243b2a:t=fill",
			fmt.Sprintf("drawbox=x='iw*0.08+ (iw*0.7)*(t/%.2f)':y=ih*0.58:w=70:h=110:color=0xe8e8e8:t=fill", duration),
			fmt.Sprintf("drawbox=x='iw*0.08+ (iw*0.7)*(t/%.2f)+8':y=ih*0.52:w=54:h=54:color=0xf2c49b:t=fill", duration))
	}
	titleSize := w / 18
	filters = append(filters, fmt.Sprintf(
		"drawtext=%stext='%s':fontcolor=white:fontsize=%d:x=(w-text_w)/2:y=h*0.07:box=1:boxcolor=black@0.45:boxborderw=18",
		fontArg, drawtextEscape(title), titleSize))
	capSize := w / 13
	capY := "h*0.78"
	if kind == "tutorial" {
		capY = "h*0.86"
	}
	for _, wt := range words {
		filters = append(filters, fmt.Sprintf(
			"drawtext=%stext='%s':fontcolor=white:fontsize=%d:x=(w-text_w)/2:y=%s:box=1:boxcolor=black@0.55:boxborderw=14:enable='between(t,%.3f,%.3f)'",
			fontArg, drawtextEscape(wt.Word), capSize, capY, wt.Start, wt.End))
	}

	job.set(55, "Renderizando o vídeo com ffmpeg…")
	out := base + ".mp4"
	args := []string{"-y",
		"-f", "lavfi", "-i", fmt.Sprintf("color=c=black:s=%dx%d:r=30:d=%.2f", w, h, duration)}
	if ttsErr == nil {
		args = append(args, "-i", audioPath)
	} else {
		args = append(args, "-f", "lavfi", "-i", fmt.Sprintf("anullsrc=r=44100:cl=stereo:d=%.2f", duration))
	}
	args = append(args,
		"-vf", strings.Join(filters, ","),
		"-map", "0:v", "-map", "1:a",
		"-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "160k", "-shortest", "-movflags", "+faststart", out)
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	if outBytes, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tail := string(outBytes)
		if len(tail) > 600 {
			tail = tail[len(tail)-600:]
		}
		return fmt.Errorf("o ffmpeg falhou: %s", strings.TrimSpace(tail))
	}
	job.Output = out
	job.Duration = probeDuration(out)

	if kind == "tutorial" {
		job.set(90, "Gerando a thumbnail…")
		thumb := base + "-thumbnail.png"
		targs := []string{"-y", "-f", "lavfi", "-i", "color=c=0x111111:s=1280x720:d=1",
			"-vf", fmt.Sprintf("drawtext=%stext='%s':fontcolor=white:fontsize=84:x=(w-text_w)/2:y=(h-text_h)/2:box=1:boxcolor=black@0.45:boxborderw=24",
				fontArg, drawtextEscape(title)),
			"-frames:v", "1", thumb}
		if err := exec.CommandContext(ctx, ffmpeg, targs...).Run(); err == nil {
			job.Thumb = thumb
		}
	}
	job.set(100, "Pronto!")
	return nil
}

// renderEdit: cortar / juntar / legendar / converter vídeo existente.
func renderEdit(ctx context.Context, job *videoJob, in videoGenerateInput) error {
	ffmpeg := videoFFmpegPath()
	if ffmpeg == "" {
		return fmt.Errorf("ffmpeg não encontrado neste PC — use o botão de instalar guiado na tela Fazer vídeo")
	}
	if len(in.Files) == 0 {
		return fmt.Errorf("informe o caminho do vídeo (dentro do projeto ou caminho completo)")
	}
	for _, f := range in.Files {
		if _, err := os.Stat(f); err != nil {
			return fmt.Errorf("não achei o arquivo: %s", f)
		}
	}
	outDir := videoOutputDir()
	stamp := time.Now().Format("20060102-150405")
	ext := ".mp4"
	if in.Format == "webm" {
		ext = ".webm"
	} else if in.Format == "mov" {
		ext = ".mov"
	}
	out := filepath.Join(outDir, slugify(in.Title)+"-editado-"+stamp+ext)
	job.set(30, "Editando com ffmpeg…")

	args := []string{"-y"}
	if len(in.Files) > 1 {
		listPath := filepath.Join(outDir, ".concat-"+stamp+".txt")
		var b strings.Builder
		for _, f := range in.Files {
			abs, _ := filepath.Abs(f)
			fmt.Fprintf(&b, "file '%s'\n", strings.ReplaceAll(abs, "'", "'\\''"))
		}
		_ = os.WriteFile(listPath, []byte(b.String()), 0o644)
		defer os.Remove(listPath)
		args = append(args, "-f", "concat", "-safe", "0", "-i", listPath)
	} else {
		if in.Start > 0 {
			args = append(args, "-ss", strconv.FormatFloat(in.Start, 'f', 2, 64))
		}
		args = append(args, "-i", in.Files[0])
		if in.End > in.Start && in.End > 0 {
			args = append(args, "-t", strconv.FormatFloat(in.End-in.Start, 'f', 2, 64))
		}
	}
	var vf []string
	if in.Width > 0 && in.Height > 0 {
		vf = append(vf, fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2",
			in.Width, in.Height, in.Width, in.Height))
	}
	if strings.TrimSpace(in.Caption) != "" {
		dur := probeDuration(in.Files[0])
		if dur <= 0 {
			dur = 10
		}
		words := wordTimings(in.Caption, dur)
		srtPath := strings.TrimSuffix(out, ext) + ".srt"
		_ = os.WriteFile(srtPath, []byte(buildSRT(words)), 0o644)
		job.SRT = srtPath
		esc := strings.NewReplacer("\\", "/", ":", "\\:", "'", "\\'").Replace(srtPath)
		vf = append(vf, fmt.Sprintf("subtitles='%s':force_style='FontSize=22,PrimaryColour=&HFFFFFF,Outline=2'", esc))
	}
	if len(vf) > 0 {
		args = append(args, "-vf", strings.Join(vf, ","))
	}
	if ext == ".webm" {
		args = append(args, "-c:v", "libvpx-vp9", "-b:v", "2M", "-c:a", "libopus")
	} else {
		args = append(args, "-c:v", "libx264", "-preset", "veryfast", "-pix_fmt", "yuv420p", "-c:a", "aac")
	}
	args = append(args, out)
	cmd := exec.CommandContext(ctx, ffmpeg, args...)
	if outBytes, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		tail := string(outBytes)
		if len(tail) > 600 {
			tail = tail[len(tail)-600:]
		}
		return fmt.Errorf("o ffmpeg falhou: %s", strings.TrimSpace(tail))
	}
	job.Output = out
	job.Duration = probeDuration(out)
	job.Voice = "vídeo original (sem narração nova)"
	job.set(100, "Pronto!")
	return nil
}

type videoGenerateInput struct {
	Kind    string   `json:"kind"` // short|tutorial|historinha|editar
	Title   string   `json:"title"`
	Theme   string   `json:"theme"`
	Script  string   `json:"script"`
	Files   []string `json:"files"`
	Start   float64  `json:"start"`
	End     float64  `json:"end"`
	Caption string   `json:"caption"`
	Width   int      `json:"width"`
	Height  int      `json:"height"`
	Format  string   `json:"format"`
}

func registerV13VideoRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v13/video/status", func(w http.ResponseWriter, r *http.Request) {
		ffmpeg := videoFFmpegPath()
		voice := "voz neural pt-BR via edge-tts (uvx, precisa internet)"
		if _, err := exec.LookPath("uvx"); err != nil {
			if runtime.GOOS == "darwin" {
				voice = "voz do macOS (say), sem instalar nada"
			} else if _, err2 := exec.LookPath("espeak-ng"); err2 == nil {
				voice = "voz robótica do sistema (espeak-ng)"
			} else {
				voice = "sem voz por enquanto (instale o uv pra voz neural) — vídeo sai com legenda"
			}
		}
		writeJSON(w, map[string]any{
			"ffmpeg": ffmpeg != "", "ffmpegPath": ffmpeg,
			"install": ffmpegInstallGuide(), "voice": voice,
			"outputDir": videoOutputDir(),
			"kinds": []map[string]string{
				{"id": "short", "title": "Short vertical (9:16)", "desc": "Tema → roteiro → narração → legenda palavra por palavra → MP4 pronto."},
				{"id": "tutorial", "title": "Tutorial horizontal (16:9)", "desc": "Telas animadas + narração + legenda + thumbnail pronta."},
				{"id": "historinha", "title": "Historinha animada", "desc": "Personagem simples andando na cena + narração + legenda."},
				{"id": "editar", "title": "Editar vídeo existente", "desc": "Cortar, juntar vários, legendar e converter formato/resolução."},
			},
			"prompts": []map[string]string{
				{"title": "Roteiro de Short", "text": "Escreve um roteiro de Short vertical de 30 segundos, com gancho forte nos 2 primeiros segundos, sobre o tema que eu vou te passar. Frases curtas, uma por linha, pronto pra colar no Fazer vídeo do FreeCode."},
				{"title": "Roteiro de tutorial", "text": "Escreve um roteiro de tutorial horizontal passo a passo, frases curtas e simples, pronto pra colar no Fazer vídeo do FreeCode. Tema:"},
				{"title": "Historinha", "text": "Escreve uma historinha curta com começo, problema e final feliz, frases curtas, pronta pra colar no Fazer vídeo do FreeCode. Tema:"},
			},
		})
	})

	// Instalar ffmpeg guiado: só com aprovação vendo o comando; no
	// Linux (sudo) o FreeCode não roda — devolve o comando pra copiar.
	mux.HandleFunc("/api/v13/video/install-ffmpeg", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Approved bool `json:"approved"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		guide := ffmpegInstallGuide()
		if !in.Approved {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "needsApproval": true,
				"error": "instalar o ffmpeg precisa da sua aprovação: confira o comando exato", "install": guide})
			return
		}
		if canRun, _ := guide["canRun"].(bool); !canRun {
			writeJSON(w, map[string]any{"ok": false, "install": guide,
				"error": "neste sistema a instalação pede senha de administrador: rode o comando no terminal e volte aqui."})
			return
		}
		parts := strings.Fields(guide["commandLine"].(string))
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, parts[0], parts[1:]...).CombinedOutput()
		text := strings.TrimSpace(string(out))
		if len(text) > 1500 {
			text = text[len(text)-1500:]
		}
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "output": text, "error": "a instalação falhou: " + err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": videoFFmpegPath() != "", "output": text,
			"message": "ffmpeg instalado! Se ainda não aparecer, feche e abra o FreeCode."})
	})

	mux.HandleFunc("/api/v13/video/generate", func(w http.ResponseWriter, r *http.Request) {
		var in videoGenerateInput
		if json.NewDecoder(r.Body).Decode(&in) != nil || in.Kind == "" {
			writeMCPError(w, 400, "informe o tipo: short, tutorial, historinha ou editar")
			return
		}
		if in.Title == "" {
			in.Title = in.Theme
		}
		if in.Title == "" {
			in.Title = "Meu vídeo"
		}
		script := strings.TrimSpace(in.Script)
		if in.Kind != "editar" && script == "" {
			script = scriptTemplate(in.Kind, in.Theme)
		}
		videoJobsMu.Lock()
		videoSeq++
		job := &videoJob{ID: fmt.Sprintf("video-%d", videoSeq), Kind: in.Kind, Title: in.Title,
			Status: "rodando", Step: "Começando…"}
		ctx, cancel := context.WithCancel(context.Background())
		job.cancel = cancel
		videoJobs[job.ID] = job
		videoJobsMu.Unlock()
		go func() {
			var err error
			if in.Kind == "editar" {
				err = renderEdit(ctx, job, in)
			} else {
				err = renderGenerated(ctx, job, in.Kind, in.Title, script)
			}
			videoJobsMu.Lock()
			defer videoJobsMu.Unlock()
			if err != nil {
				if ctx.Err() != nil {
					job.Status, job.Step = "cancelado", "Cancelado por você."
				} else {
					job.Status, job.Error, job.Step = "erro", err.Error(), "Deu erro."
				}
			} else {
				job.Status = "pronto"
			}
		}()
		writeJSON(w, map[string]any{"ok": true, "job": job, "script": script})
	})

	mux.HandleFunc("/api/v13/video/job", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		videoJobsMu.Lock()
		job := videoJobs[id]
		videoJobsMu.Unlock()
		if job == nil {
			writeMCPError(w, 404, "trabalho de vídeo não encontrado: "+id)
			return
		}
		writeJSON(w, map[string]any{"ok": true, "job": job})
	})

	mux.HandleFunc("/api/v13/video/cancel", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		videoJobsMu.Lock()
		job := videoJobs[in.ID]
		videoJobsMu.Unlock()
		if job == nil {
			writeMCPError(w, 404, "trabalho de vídeo não encontrado: "+in.ID)
			return
		}
		if job.cancel != nil {
			job.cancel()
		}
		writeJSON(w, map[string]any{"ok": true, "message": "Cancelando…"})
	})

	// Prévia leve: serve só arquivos da pasta de saída de vídeos.
	mux.HandleFunc("/api/v13/video/file", func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Query().Get("name"))
		full := filepath.Join(videoOutputDir(), name)
		if _, err := os.Stat(full); err != nil {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, full)
	})
}
