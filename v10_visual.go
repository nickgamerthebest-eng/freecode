package main

/* v1.0 — 9. Teste visual antes/depois: captura a página do projeto
   (ou HTML informado) antes e depois da mudança, mostra lado a lado
   com diferença destacada, no cartão de aprovação e no histórico.
   Renderização: navegador Chromium headless quando houver um instalado
   (print de verdade); sem ele, guarda o HTML e gera imagem-resumo
   declarando o limite — nunca finge print que não tirou. */

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type visualCapture struct {
	ID     string `json:"id"`
	At     int64  `json:"at"`
	Title  string `json:"title"`
	Phase  string `json:"phase"` // before | after
	Image  string `json:"image"` // URL local ou dataURL
	Note   string `json:"note,omitempty"`
	Hash   string `json:"hash"`
	Real   bool   `json:"real"` // print de navegador de verdade
	html   string
	imgRel string
}

func visualDir() string { return filepath.Join(homeDir(), "visual") }
func visualHistoryPath() string {
	return filepath.Join(visualDir(), "history.json")
}

type visualStore struct {
	Items []visualCapture `json:"items"`
}

func loadVisualStore() visualStore {
	var st visualStore
	readJSONFile(visualHistoryPath(), &st)
	if st.Items == nil {
		st.Items = []visualCapture{}
	}
	return st
}

func loadVisualHistory() []visualCapture {
	st := loadVisualStore()
	out := append([]visualCapture(nil), st.Items...)
	sort.Slice(out, func(i, j int) bool { return out[i].At > out[j].At })
	for i := range out {
		if out[i].imgRel != "" || strings.HasSuffix(out[i].Image, ".png") {
			out[i].Image = "/api/v10/visual/image?id=" + out[i].ID
		}
	}
	if out == nil {
		out = []visualCapture{}
	}
	return out
}

func findChromium() string {
	if v := os.Getenv("FREECODE_CHROMIUM"); v != "" {
		if _, err := os.Stat(v); err == nil {
			return v
		}
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "brave-browser", "brave", "microsoft-edge", "msedge"} {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	// Windows: locais comuns do Chrome/Edge.
	for _, path := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
	} {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

// captureVisual: html vazio = index.html do projeto.
func captureVisual(cfg *Config, title, phase, htmlText string) (visualCapture, error) {
	if phase != "before" && phase != "after" {
		phase = "before"
	}
	if title == "" {
		title = "Página do projeto"
	}
	source := htmlText
	sourcePath := ""
	if strings.TrimSpace(source) == "" {
		sourcePath = filepath.Join(cfg.projectDir(), "index.html")
		data, err := os.ReadFile(sourcePath)
		if err != nil {
			return visualCapture{}, fmt.Errorf("não achei index.html no projeto pra capturar. Crie a página ou informe o HTML.")
		}
		source = string(data)
	}
	id := "vis-" + randomHex(6)
	cap := visualCapture{
		ID: id, At: time.Now().Unix(), Title: title, Phase: phase,
		Hash: sha1Hex([]byte(source)), html: source,
	}
	_ = os.MkdirAll(visualDir(), 0o700)
	// HTML guardado sempre (comparação de texto quando não há print).
	_ = os.WriteFile(filepath.Join(visualDir(), id+".html"), []byte(source), 0o600)

	if browser := findChromium(); browser != "" {
		target := sourcePath
		if target == "" {
			target = filepath.Join(visualDir(), id+"-src.html")
			_ = os.WriteFile(target, []byte(source), 0o600)
			defer os.Remove(target)
		}
		pngPath := filepath.Join(visualDir(), id+".png")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, browser,
			"--headless=new", "--disable-gpu", "--no-sandbox", "--hide-scrollbars",
			"--window-size=1280,800", "--screenshot="+pngPath,
			"file://"+filepath.ToSlash(target))
		if err := cmd.Run(); err == nil {
			if info, err := os.Stat(pngPath); err == nil && info.Size() > 0 {
				cap.Real = true
				cap.imgRel = id + ".png"
				cap.Image = "/api/v10/visual/image?id=" + id
				cap.Note = "Print real do navegador headless (1280×800)."
			}
		}
	}
	if !cap.Real {
		// Sem navegador: imagem-resumo honesta (SVG com título/hash).
		cap.Image = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(visualSummarySVG(cap, source)))
		cap.Note = "Sem navegador Chromium instalado pra tirar print de verdade: guardei o HTML e gerei este resumo. Instale Chrome/Chromium/Edge pra captura real. Página externa com login e app nativo também não dá pra capturar daqui."
	}
	st := loadVisualStore()
	st.Items = append([]visualCapture{cap}, st.Items...)
	if len(st.Items) > 60 {
		st.Items = st.Items[:60]
	}
	_ = writeJSONAtomic(visualHistoryPath(), st)
	return cap, nil
}

func visualSummarySVG(cap visualCapture, source string) string {
	phase := "ANTES"
	if cap.Phase == "after" {
		phase = "DEPOIS"
	}
	lines := strings.Count(source, "\n") + 1
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="640" height="400"><rect width="640" height="400" fill="#111"/><rect x="24" y="24" width="592" height="352" rx="16" fill="#1c1c1c" stroke="#444"/><text x="48" y="84" font-family="monospace" font-size="28" fill="#fff">%s</text><text x="48" y="128" font-family="monospace" font-size="20" fill="#bbb">%s</text><text x="48" y="180" font-family="monospace" font-size="16" fill="#888">HTML guardado: %d linhas · %d bytes</text><text x="48" y="212" font-family="monospace" font-size="16" fill="#888">hash %s</text><text x="48" y="300" font-family="monospace" font-size="15" fill="#666">resumo sem navegador — instale Chrome/Chromium</text><text x="48" y="326" font-family="monospace" font-size="15" fill="#666">pra print de verdade</text></svg>`,
		phase, html.EscapeString(truncate(cap.Title, 40)), lines, len(source), cap.Hash[:12])
}

func visualByID(id string) (visualCapture, bool) {
	for _, item := range loadVisualStore().Items {
		if item.ID == id {
			if item.html == "" {
				if data, err := os.ReadFile(filepath.Join(visualDir(), id+".html")); err == nil {
					item.html = string(data)
				}
			}
			if item.Real {
				item.Image = "/api/v10/visual/image?id=" + item.ID
			}
			return item, true
		}
	}
	return visualCapture{}, false
}

// compareVisual: diff de pixels quando os dois são prints reais;
// senão, diff de linhas do HTML. Score 0..1 (fração diferente).
func compareVisual(before, after visualCapture) (float64, string) {
	if before.Real && after.Real {
		bImg, bErr := decodePNGFile(filepath.Join(visualDir(), before.ID+".png"))
		aImg, aErr := decodePNGFile(filepath.Join(visualDir(), after.ID+".png"))
		if bErr == nil && aErr == nil {
			score := pixelDiffScore(bImg, aImg)
			return score, fmt.Sprintf("%.1f%% dos pixels mudaram entre antes e depois.", score*100)
		}
	}
	score := lineDiffScore(before.html, after.html)
	return score, fmt.Sprintf("%.1f%% das linhas do HTML mudaram (comparação de texto, sem print real dos dois lados).", score*100)
}

func decodePNGFile(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func pixelDiffScore(a, b image.Image) float64 {
	ab, bb := a.Bounds(), b.Bounds()
	w := ab.Dx()
	if bb.Dx() < w {
		w = bb.Dx()
	}
	h := ab.Dy()
	if bb.Dy() < h {
		h = bb.Dy()
	}
	if w == 0 || h == 0 {
		return 1
	}
	diff, total := 0, 0
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			r1, g1, b1, _ := a.At(ab.Min.X+x, ab.Min.Y+y).RGBA()
			r2, g2, b2, _ := b.At(bb.Min.X+x, bb.Min.Y+y).RGBA()
			delta := int(r1>>8) - int(r2>>8)
			if delta < 0 {
				delta = -delta
			}
			dg := int(g1>>8) - int(g2>>8)
			if dg < 0 {
				dg = -dg
			}
			db := int(b1>>8) - int(b2>>8)
			if db < 0 {
				db = -db
			}
			if delta+dg+db > 36 {
				diff++
			}
			total++
		}
	}
	if total == 0 {
		return 0
	}
	return float64(diff) / float64(total)
}

func lineDiffScore(a, b string) float64 {
	if a == b {
		return 0
	}
	setA := map[string]int{}
	for _, line := range strings.Split(a, "\n") {
		setA[strings.TrimSpace(line)]++
	}
	linesB := strings.Split(b, "\n")
	same := 0
	for _, line := range linesB {
		key := strings.TrimSpace(line)
		if setA[key] > 0 {
			setA[key]--
			same++
		}
	}
	total := len(strings.Split(a, "\n"))
	if len(linesB) > total {
		total = len(linesB)
	}
	if total == 0 {
		return 0
	}
	return 1 - float64(same)/float64(total)
}

func visualToolDef() ToolDef {
	return toolDef("visual_test",
		"Teste visual antes/depois da página do projeto: capture phase=before antes de mexer no site e phase=after depois; o FreeCode compara e mostra lado a lado no histórico e no cartão de aprovação.",
		map[string]any{
			"title": map[string]any{"type": "string", "description": "título da captura"},
			"phase": map[string]any{"type": "string", "description": "before ou after"},
		}, []string{"phase"})
}

func runVisualTool(cfg *Config, args map[string]any) string {
	title, _ := args["title"].(string)
	phase, _ := args["phase"].(string)
	cap, err := captureVisual(cfg, title, phase, "")
	if err != nil {
		return "Teste visual não capturou: " + err.Error()
	}
	msg := fmt.Sprintf("Captura visual %s guardada (%s). %s", cap.Phase, cap.ID, cap.Note)
	if cap.Phase == "after" {
		// Compara com o before mais recente do mesmo título.
		for _, item := range loadVisualHistory() {
			if item.Phase == "before" && item.Title == cap.Title {
				before, _ := visualByID(item.ID)
				score, summary := compareVisual(before, cap)
				msg += fmt.Sprintf(" Comparação com o antes: %s (score %.3f)", summary, score)
				break
			}
		}
	}
	return msg
}

func registerVisualRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/v10/visual/capture", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Title string `json:"title"`
			Phase string `json:"phase"`
			HTML  string `json:"html"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		cap, err := captureVisual(s.cfg, in.Title, in.Phase, in.HTML)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "id": cap.ID, "image": cap.Image, "note": cap.Note, "capture": cap})
	})

	mux.HandleFunc("/api/v10/visual/history", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true, "history": loadVisualHistory()})
	})

	mux.HandleFunc("/api/v10/visual/compare", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			BeforeID string `json:"beforeId"`
			AfterID  string `json:"afterId"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		before, okB := visualByID(in.BeforeID)
		after, okA := visualByID(in.AfterID)
		if !okB || !okA {
			studioWriteError(w, 404, "Captura não encontrada (antes/depois).")
			return
		}
		score, summary := compareVisual(before, after)
		writeJSON(w, map[string]any{
			"ok": true, "diffScore": score, "summary": summary,
			"before": before, "after": after,
		})
	})

	mux.HandleFunc("/api/v10/visual/image", func(w http.ResponseWriter, r *http.Request) {
		id := filepath.Base(r.URL.Query().Get("id"))
		if !strings.HasPrefix(id, "vis-") {
			studioWriteError(w, 400, "Id inválido.")
			return
		}
		data, err := os.ReadFile(filepath.Join(visualDir(), id+".png"))
		if err != nil {
			studioWriteError(w, 404, "Print não encontrado.")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
	})
}
