package main

/* v1.7.2-beta: correção do bug relatado por amigo do Nick no Windows
   ao criar Short na Fábrica: "ffmpeg falhou: ... y=h0.78 ... Error:
   Invalid argument" e "não tá detectando meu ffmpeg, reabri e voltou".

   Causa: o filtro inteiro (centenas de drawtext) ia como UM argumento
   gigante na linha de comando. No Windows isso é frágil: se o ffmpeg
   resolve pra um shim .bat/.cmd, o comando passa pelo cmd.exe e a
   citação/escape se perde no caminho (o "*" de h*0.78 sumia em parte
   dos segmentos); texto com %, vírgula, ponto e vírgula ou apóstrofo
   também quebrava o parser do filtro. E a detecção só olhava o PATH
   do processo — ffmpeg instalado com o FreeCode aberto (winget) só
   aparecia depois de reabrir.

   Correção:
   - filtro sempre por ARQUIVO (-filter_complex_script; ffmpeg novo
     que removeu a opção usa -/filter_complex), nunca na linha de
     comando;
   - coordenadas em PIXELS calculados (y=1497), sem expressão h*0.78;
   - escape completo do texto + expansion=none (% literal);
   - fonte com dois-pontos escapado (C\:/Windows/Fonts/arialbd.ttf);
   - detecção a cada uso: caminho salvo pelo usuário, PATH atual e
     pastas comuns (winget/scoop/choco/Homebrew), sem reabrir o app;
   - erro amigável em PT, detalhe técnico separado (botão na UI). */

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// ---------- detecção do ffmpeg (sem reabrir o app) ----------

func ffmpegCaminhoSalvoPath() string {
	return filepath.Join(homeDir(), "ffmpeg-path.txt")
}

// ffmpegCandidatosComuns: onde winget/scoop/choco/Homebrew/apt deixam
// o ffmpeg mesmo quando o PATH do processo ainda é o antigo.
func ffmpegCandidatosComuns() []string {
	home, _ := os.UserHomeDir()
	var out []string
	add := func(p string) {
		if p != "" {
			out = append(out, p)
		}
	}
	switch runtime.GOOS {
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		if local == "" && home != "" {
			local = filepath.Join(home, "AppData", "Local")
		}
		// winget: link shim + pasta do pacote Gyan.FFmpeg
		add(filepath.Join(local, "Microsoft", "WinGet", "Links", "ffmpeg.exe"))
		if m, _ := filepath.Glob(filepath.Join(local, "Microsoft", "WinGet", "Packages", "Gyan.FFmpeg*", "*", "bin", "ffmpeg.exe")); len(m) > 0 {
			out = append(out, m...)
		}
		if m, _ := filepath.Glob(filepath.Join(local, "Microsoft", "WinGet", "Packages", "*[Ff][Ff]mpeg*", "*", "bin", "ffmpeg.exe")); len(m) > 0 {
			out = append(out, m...)
		}
		add(filepath.Join(home, "scoop", "shims", "ffmpeg.exe"))
		add(filepath.Join(home, "scoop", "apps", "ffmpeg", "current", "bin", "ffmpeg.exe"))
		add(`C:\ProgramData\chocolatey\bin\ffmpeg.exe`)
		add(`C:\ffmpeg\bin\ffmpeg.exe`)
		add(`C:\Program Files\ffmpeg\bin\ffmpeg.exe`)
	default:
		add("/opt/homebrew/bin/ffmpeg")
		add("/usr/local/bin/ffmpeg")
		add("/usr/bin/ffmpeg")
		add(filepath.Join(home, ".local", "bin", "ffmpeg"))
	}
	return out
}

func ffmpegExecutavel(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// findFFmpeg procura de novo a CADA chamada (nada fica em cache):
// caminho que o usuário apontou, variável de ambiente, PATH atual e
// pastas comuns. Instalar com o app aberto passa a funcionar na hora.
func findFFmpeg() string {
	if p := strings.TrimSpace(os.Getenv("FREECODE_FFMPEG")); ffmpegExecutavel(p) {
		return p
	}
	if b, err := os.ReadFile(ffmpegCaminhoSalvoPath()); err == nil {
		if p := strings.TrimSpace(string(b)); ffmpegExecutavel(p) {
			return p
		}
	}
	// PATH relido do ambiente atual do processo
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		for _, nome := range []string{"ffmpeg", "ffmpeg.exe"} {
			if p := filepath.Join(dir, nome); ffmpegExecutavel(p) {
				return p
			}
		}
	}
	for _, p := range ffmpegCandidatosComuns() {
		if ffmpegExecutavel(p) {
			return p
		}
	}
	return ""
}

func findFFprobe() string {
	if ff := findFFmpeg(); ff != "" {
		nome := "ffprobe"
		if runtime.GOOS == "windows" {
			nome = "ffprobe.exe"
		}
		if p := filepath.Join(filepath.Dir(ff), nome); ffmpegExecutavel(p) {
			return p
		}
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if p := filepath.Join(dir, "ffprobe"); ffmpegExecutavel(p) {
			return p
		}
	}
	return ""
}

func salvarCaminhoFFmpeg(p string) error {
	p = strings.Trim(strings.TrimSpace(p), `"`)
	if !ffmpegExecutavel(p) {
		return fmt.Errorf("não achei esse arquivo: %s — confira o caminho do ffmpeg.exe", p)
	}
	if !strings.Contains(strings.ToLower(filepath.Base(p)), "ffmpeg") {
		return fmt.Errorf("esse arquivo não parece ser o ffmpeg: %s", filepath.Base(p))
	}
	if err := os.MkdirAll(homeDir(), 0o700); err != nil {
		return err
	}
	return os.WriteFile(ffmpegCaminhoSalvoPath(), []byte(p+"\n"), 0o600)
}

// seletorArquivoFFmpeg: seletor nativo de arquivo (botão "Procurar
// ffmpeg.exe"). Devolve (caminho, "") ou ("", motivo) pra UI cair no
// caminho digitado.
var seletorArquivoFFmpeg = func() (string, string) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	var cmd interface {
		Output() ([]byte, error)
	}
	switch runtime.GOOS {
	case "windows":
		script := "Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.OpenFileDialog; $d.Title='Escolha o ffmpeg.exe'; $d.Filter='ffmpeg (ffmpeg.exe)|ffmpeg.exe|Executáveis (*.exe)|*.exe'; if($d.ShowDialog() -eq 'OK'){ $d.FileName }"
		cmd = hiddenCmdContext(ctx, "powershell", "-NoProfile", "-STA", "-Command", script)
	case "darwin":
		cmd = hiddenCmdContext(ctx, "osascript", "-e",
			`POSIX path of (choose file with prompt "Escolha o ffmpeg")`)
	default:
		if p := findFFmpeg(); p != "" {
			_ = p
		}
		zenity := ""
		for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
			if c := filepath.Join(dir, "zenity"); ffmpegExecutavel(c) {
				zenity = c
				break
			}
		}
		if zenity == "" {
			return "", "seletor de arquivo do sistema não encontrado neste Linux (falta zenity) — cole o caminho abaixo"
		}
		cmd = hiddenCmdContext(ctx, zenity, "--file-selection", "--title=Escolha o ffmpeg")
	}
	out, err := cmd.Output()
	path := strings.TrimSpace(string(out))
	if err != nil || path == "" {
		return "", "seletor fechado sem escolher — cole o caminho do ffmpeg.exe abaixo se quiser"
	}
	return path, ""
}

// ---------- erro amigável ----------

// erroFFmpeg separa a mensagem simples (o que o usuário lê) do detalhe
// técnico (atrás do botão "ver detalhe"). Nunca despeja o comando
// gigante na cara de quem só quer fazer um Short.
type erroFFmpeg struct {
	Simples string
	Detalhe string
}

func (e *erroFFmpeg) Error() string { return e.Simples }

func novoErroFFmpeg(saida string) *erroFFmpeg {
	detalhe := strings.TrimSpace(saida)
	if len(detalhe) > 4000 {
		detalhe = detalhe[len(detalhe)-4000:]
	}
	simples := "O ffmpeg (motor do vídeo) falhou ao montar o vídeo. Tente de novo; se repetir, toque em \"ver detalhe\" e mande o texto pra quem te passou o FreeCode."
	baixo := strings.ToLower(detalhe)
	switch {
	case strings.Contains(baixo, "no space left"):
		simples = "Faltou espaço em disco pra terminar o vídeo. Libere espaço e tente de novo."
	case strings.Contains(baixo, "permission denied") || strings.Contains(baixo, "access is denied"):
		simples = "O Windows negou acesso a algum arquivo do vídeo (pasta protegida ou antivírus). Tente de novo ou escolha outra pasta de saída."
	case strings.Contains(baixo, "unknown encoder") || strings.Contains(baixo, "encoder") && strings.Contains(baixo, "not found"):
		simples = "Seu ffmpeg é uma versão incompleta (sem o codificador de vídeo). Instale o ffmpeg completo pelo botão guiado e tente de novo."
	case strings.Contains(baixo, "invalid argument") || strings.Contains(baixo, "error parsing"):
		simples = "O ffmpeg recusou a montagem do vídeo (legenda/filtro). Atualize o FreeCode — a v1.7.2 corrigiu isso — e tente de novo."
	}
	return &erroFFmpeg{Simples: simples, Detalhe: detalhe}
}

func erroSimplesEDetalhe(err error) (string, string) {
	if err == nil {
		return "", ""
	}
	if fe, ok := err.(*erroFFmpeg); ok {
		return fe.Simples, fe.Detalhe
	}
	return err.Error(), ""
}

// ---------- filtro por arquivo + drawtext seguro ----------

// escaparTextoDrawtext: escape completo pro parser de filtros.
// Apóstrofo vira ’ (o parser não aceita \' dentro das aspas) e o %
// fica literal porque usamos expansion=none.
func escaparTextoDrawtext(s string) string {
	s = strings.ReplaceAll(s, "'", "’")
	r := strings.NewReplacer(
		`\`, `\\`,
		`:`, `\:`,
		`,`, `\,`,
		`;`, `\;`,
		`[`, `\[`,
		`]`, `\]`,
	)
	return r.Replace(s)
}

// fonteArgDrawtext: fontfile com barras normais e o dois-pontos do
// drive escapado (C\:/Windows/Fonts/arialbd.ttf) — sem isso o parser
// corta a opção no "C:".
func fonteArgDrawtext(fonte string) string {
	if fonte == "" {
		return ""
	}
	p := strings.ReplaceAll(fonte, `\`, `/`)
	p = strings.ReplaceAll(p, `:`, `\:`)
	return "fontfile='" + p + "':"
}

// drawtextLegenda monta UM drawtext de legenda com coordenadas em
// pixels (nada de h*0.78) e enable opcional.
func drawtextLegenda(fonte, texto, cor string, tamanho, largura, y int, inicio, fim float64, comTempo bool) string {
	_ = largura
	s := fmt.Sprintf("drawtext=%stext='%s':fontcolor=%s:fontsize=%d:x=(w-text_w)/2:y=%d:box=1:boxcolor=black@0.6:boxborderw=14:expansion=none",
		fonteArgDrawtext(fonte), escaparTextoDrawtext(texto), cor, tamanho, y)
	if comTempo {
		s += fmt.Sprintf(":enable='between(t,%.3f,%.3f)'", inicio, fim)
	}
	return s
}

// rodarFFmpegFiltroArquivo roda o ffmpeg com o filtro lido de arquivo:
// tenta -filter_complex_script (ffmpeg clássico) e, se a versão nova
// recusar a opção, repete com -/filter_complex. montar recebe os
// argumentos do filtro já prontos pra encaixar na linha de comando.
func rodarFFmpegFiltroArquivo(ctx context.Context, dir, filtro string, montar func(filtroArgs []string) []string) error {
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		return fmt.Errorf("ffmpeg não encontrado neste PC — instale pelo botão guiado ou aponte o ffmpeg.exe em \"Procurar ffmpeg\" (não precisa reabrir o FreeCode)")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	script := filepath.Join(dir, "filtro-ffmpeg.txt")
	if err := os.WriteFile(script, []byte(filtro+"\n"), 0o644); err != nil {
		return err
	}
	tentativas := [][]string{
		{"-filter_complex_script", script},
		{"-/filter_complex", script},
	}
	var ultimo error
	for _, filtroArgs := range tentativas {
		args := montar(filtroArgs)
		saida, err := hiddenCmdContext(ctx, ffmpeg, args...).CombinedOutput()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		ultimo = novoErroFFmpeg(string(saida))
		// só tenta a outra sintaxe se foi a opção que a versão recusou
		baixo := strings.ToLower(string(saida))
		if !strings.Contains(baixo, "unrecognized option") && !strings.Contains(baixo, "option not found") {
			return ultimo
		}
	}
	return ultimo
}

// rodarFFmpegSimples: comandos sem filtro (concat, thumbnail, prévia)
// com o mesmo erro amigável.
func rodarFFmpegSimples(ctx context.Context, args ...string) error {
	ffmpeg := findFFmpeg()
	if ffmpeg == "" {
		return fmt.Errorf("ffmpeg não encontrado neste PC — instale pelo botão guiado ou aponte o ffmpeg.exe em \"Procurar ffmpeg\" (não precisa reabrir o FreeCode)")
	}
	saida, err := hiddenCmdContext(ctx, ffmpeg, args...).CombinedOutput()
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return novoErroFFmpeg(string(saida))
	}
	return nil
}

// ---------- rotas: status / procurar / apontar ffmpeg ----------

func registerV172FFmpegRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("GET /api/ffmpeg/status", func(w http.ResponseWriter, r *http.Request) {
		p := findFFmpeg()
		writeJSON(w, map[string]any{
			"ok": p != "", "ffmpeg": p != "", "ffmpegPath": p,
			"install": ffmpegInstallGuide(),
			"guia":    "Sem ffmpeg? Instale pelo botão guiado (winget no Windows, brew no Mac) ou toque em Procurar ffmpeg e escolha o ffmpeg.exe. Não precisa fechar e reabrir o FreeCode: ele procura de novo a cada uso.",
		})
	})
	mux.HandleFunc("POST /api/ffmpeg/procurar", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Caminho string `json:"caminho"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		caminho := strings.TrimSpace(in.Caminho)
		if caminho == "" {
			escolhido, motivo := seletorArquivoFFmpeg()
			if escolhido == "" {
				writeJSON(w, map[string]any{"ok": false, "error": motivo, "ffmpeg": findFFmpeg() != ""})
				return
			}
			caminho = escolhido
		}
		if err := salvarCaminhoFFmpeg(caminho); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "ffmpeg": true, "ffmpegPath": findFFmpeg(),
			"message": "ffmpeg encontrado e salvo! Já pode criar o Short, sem reabrir o FreeCode."})
	})
}
