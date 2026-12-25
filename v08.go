package main

/* FreeCode v0.8 — temas, loja, editor inteligente, atualização real,
   Best-of-N, Modo Call e gateway local. Tudo com identidade própria;
   aprovações e limites honestos valem em cada recurso. */

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* ---------- estado persistido (por perfil/conta) ---------- */

type themeDef struct {
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Mode   string            `json:"mode"` // dark | light
	Colors map[string]string `json:"colors"`
}

type storeItem struct {
	Kind      string `json:"kind"` // skill | assistant | team
	ID        string `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Category  string `json:"category"`
	Author    string `json:"author"`
	Version   string `json:"version"`
	Body      string `json:"body,omitempty"` // skill: instruções; assistant: prompt; team: papéis csv
	Installed bool   `json:"installed"`
	Favorite  bool   `json:"favorite"`
	Rating    int    `json:"rating"`
}

type gatewayLog struct {
	Time   string `json:"time"`
	Model  string `json:"model"`
	Status string `json:"status"`
}

type callRecord struct {
	ID        string   `json:"id"`
	StartedAt string   `json:"startedAt"`
	EndedAt   string   `json:"endedAt,omitempty"`
	Voice     string   `json:"voice,omitempty"`
	Summary   string   `json:"summary,omitempty"`
	Memory    []string `json:"memory,omitempty"`
	Tasks     []string `json:"tasks,omitempty"`
	Turns     []struct {
		Who  string `json:"who"`
		Text string `json:"text"`
	} `json:"turns,omitempty"`
}

type v08State struct {
	ActiveTheme  string            `json:"activeTheme,omitempty"`
	CustomThemes []themeDef        `json:"customThemes,omitempty"`
	Favorites    []string          `json:"favorites,omitempty"`
	Ratings      map[string]int    `json:"ratings,omitempty"`
	Installed    []string          `json:"installed,omitempty"`
	CatalogURL   string            `json:"catalogURL,omitempty"`
	RemoteItems  []storeItem       `json:"remoteItems,omitempty"`
	Imported     []storeItem       `json:"imported,omitempty"`
	GatewayOn    bool              `json:"gatewayOn,omitempty"`
	GatewayLAN   bool              `json:"gatewayLan,omitempty"`
	GatewayPort  int               `json:"gatewayPort,omitempty"`
	GatewayHash  string            `json:"gatewayHash,omitempty"`
	GatewayLimit int               `json:"gatewayLimit,omitempty"`
	GatewayLogs  []gatewayLog      `json:"gatewayLogs,omitempty"`
	UpdChannel   string            `json:"updChannel,omitempty"`
	UpdAuto      bool              `json:"updAuto,omitempty"`
	UpdState     string            `json:"updState,omitempty"`
	UpdMessage   string            `json:"updMessage,omitempty"`
	UpdLatest    string            `json:"updLatest,omitempty"`
	UpdBackup    string            `json:"updBackup,omitempty"`
	Calls        []callRecord      `json:"calls,omitempty"`
	Extra        map[string]string `json:"extra,omitempty"`
}

var v08Mu sync.Mutex

func v08Path(cfg *Config) string { return filepath.Join(profileHomeDir(cfg), "v08.json") }

func loadV08(cfg *Config) v08State {
	v08Mu.Lock()
	defer v08Mu.Unlock()
	return loadV08Locked(cfg)
}
func loadV08Locked(cfg *Config) v08State {
	st := v08State{ActiveTheme: "branco-preto", Ratings: map[string]int{}, GatewayPort: 3848, GatewayLimit: 60, UpdChannel: "beta"}
	if data, err := os.ReadFile(v08Path(cfg)); err == nil {
		_ = json.Unmarshal(data, &st)
	}
	if st.Ratings == nil {
		st.Ratings = map[string]int{}
	}
	if st.GatewayPort == 0 {
		st.GatewayPort = 3848
	}
	if st.GatewayLimit == 0 {
		st.GatewayLimit = 60
	}
	if st.ActiveTheme == "" {
		st.ActiveTheme = "branco-preto"
	}
	migrateThemesState(&st)
	return st
}
func saveV08(cfg *Config, st v08State) error {
	v08Mu.Lock()
	defer v08Mu.Unlock()
	return saveV08Locked(cfg, st)
}
func saveV08Locked(cfg *Config, st v08State) error {
	migrateThemesState(&st)
	if err := os.MkdirAll(profileHomeDir(cfg), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(st, "", "  ")
	return os.WriteFile(v08Path(cfg), data, 0o600)
}
func updateV08(cfg *Config, fn func(*v08State)) v08State {
	v08Mu.Lock()
	defer v08Mu.Unlock()
	st := loadV08Locked(cfg)
	fn(&st)
	_ = saveV08Locked(cfg, st)
	return st
}

/* ---------- temas (v0.9.1: só branco, preto e tons de cinza) ---------- */

/* A interface inteira é monocromática: só existem os dois temas
   embutidos abaixo e qualquer tema personalizado/importado/salvo é
   convertido pra escala de cinza preservando a luminosidade (luma
   Rec.601), sem perder nome/modo/configurações. danger/success/warn
   são fixos do sistema (branco/preto/cinza por modo) pra status nunca
   depender de matiz — ícone/texto/padrão acompanham na tela. */

func grayShift(hex string, delta int) string {
	g, ok := grayscaleHex(hex)
	if !ok {
		return hex
	}
	v, _ := strconv.ParseInt(g[1:3], 16, 0)
	v += int64(delta)
	if v < 0 {
		v = 0
	}
	if v > 255 {
		v = 255
	}
	return fmt.Sprintf("#%02x%02x%02x", v, v, v)
}

func statusColors(mode string) (danger, success, warn string) {
	if mode == "light" {
		return "#000000", "#262626", "#595959"
	}
	return "#ffffff", "#d9d9d9", "#a3a3a3"
}

func mkTheme(id, name, mode, bg, panel, panel2, border, text, muted, accent, onAccent string) themeDef {
	danger, success, warn := statusColors(mode)
	border2, faint := grayShift(border, 0x17), grayShift(muted, -0x35)
	if mode == "light" {
		border2, faint = grayShift(border, -0x31), grayShift(muted, 0x21)
	}
	return themeDef{ID: id, Name: name, Mode: mode, Colors: map[string]string{
		"bg": bg, "panel": panel, "panel2": panel2, "border": border, "border2": border2,
		"text": text, "muted": muted, "faint": faint, "accent": accent, "onAccent": onAccent,
		"danger": danger, "success": success, "warn": warn,
	}}
}

var builtinThemes = []themeDef{
	mkTheme("branco-preto", "Branco e Preto", "dark", "#0a0a0a", "#141414", "#1c1c1c", "#262626", "#f5f5f5", "#a8a8a8", "#ffffff", "#000000"),
	mkTheme("branco-preto-claro", "Branco e Preto Claro", "light", "#f5f5f5", "#ffffff", "#e8e8e8", "#d4d4d4", "#0a0a0a", "#525252", "#0a0a0a", "#ffffff"),
}

/*
Temas coloridos de versões anteriores migram pro monocromático

	equivalente pelo modo (escuro/claro), sem apagar o resto do estado.
*/
var legacyThemeMigration = map[string]string{
	"freecode-escuro": "branco-preto",
	"oceano":          "branco-preto",
	"floresta":        "branco-preto",
	"por-do-sol":      "branco-preto",
	"roxo-neon":       "branco-preto",
	"freecode-claro":  "branco-preto-claro",
	"areia":           "branco-preto-claro",
	"ceu-claro":       "branco-preto-claro",
}

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

/*
grayscaleHex converte #rgb/#rrggbb/#rrggbbaa pra cinza (R=G=B)

	preservando a luminosidade percebida.
*/
func grayscaleHex(v string) (string, bool) {
	v = strings.TrimSpace(strings.ToLower(v))
	if !strings.HasPrefix(v, "#") {
		return "", false
	}
	h := v[1:]
	var r, g, b int64
	var err error
	switch len(h) {
	case 3, 4:
		r, err = strconv.ParseInt(strings.Repeat(string(h[0]), 2), 16, 0)
		if err == nil {
			g, err = strconv.ParseInt(strings.Repeat(string(h[1]), 2), 16, 0)
		}
		if err == nil {
			b, err = strconv.ParseInt(strings.Repeat(string(h[2]), 2), 16, 0)
		}
	case 6, 8:
		r, err = strconv.ParseInt(h[0:2], 16, 0)
		if err == nil {
			g, err = strconv.ParseInt(h[2:4], 16, 0)
		}
		if err == nil {
			b, err = strconv.ParseInt(h[4:6], 16, 0)
		}
	default:
		return "", false
	}
	if err != nil {
		return "", false
	}
	y := int64(0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b) + 0.5)
	return fmt.Sprintf("#%02x%02x%02x", y, y, y), true
}

/*
grayscaleColor aceita hex, rgb()/rgba() e hsl()/hsla() e devolve

	sempre um #rrggbb cinza.
*/
func grayscaleColor(v string) (string, bool) {
	v = strings.TrimSpace(strings.ToLower(v))
	if strings.HasPrefix(v, "#") {
		return grayscaleHex(v)
	}
	open := strings.Index(v, "(")
	if open < 0 || !strings.HasSuffix(v, ")") {
		return "", false
	}
	fn := v[:open]
	parts := strings.FieldsFunc(v[open+1:len(v)-1], func(r rune) bool {
		return r == ',' || r == '/' || r == ' ' || r == '\t'
	})
	if len(parts) < 3 {
		return "", false
	}
	num := func(s string) (float64, bool) {
		s = strings.TrimSuffix(s, "%")
		f, err := strconv.ParseFloat(s, 64)
		return f, err == nil
	}
	switch fn {
	case "rgb", "rgba":
		var rgb [3]float64
		for i := 0; i < 3; i++ {
			f, ok := num(parts[i])
			if !ok {
				return "", false
			}
			if strings.HasSuffix(parts[i], "%") {
				f = f * 255 / 100
			}
			rgb[i] = f
		}
		y := int64(0.299*rgb[0] + 0.587*rgb[1] + 0.114*rgb[2] + 0.5)
		if y < 0 {
			y = 0
		}
		if y > 255 {
			y = 255
		}
		return fmt.Sprintf("#%02x%02x%02x", y, y, y), true
	case "hsl", "hsla":
		h, ok1 := num(strings.TrimSuffix(parts[0], "deg"))
		sat, ok2 := num(parts[1])
		lig, ok3 := num(parts[2])
		if !ok1 || !ok2 || !ok3 {
			return "", false
		}
		// HSL -> RGB -> luma (mesma luminosidade das outras rotas)
		h = float64(int64(h)%360) / 60
		if h < 0 {
			h += 6
		}
		sat /= 100
		lig /= 100
		c := (1 - absFloat(2*lig-1)) * sat
		x := c * (1 - absFloat(math.Mod(h, 2)-1))
		m := lig - c/2
		var r, g, b float64
		switch {
		case h < 1:
			r, g = c, x
		case h < 2:
			r, g = x, c
		case h < 3:
			g, b = c, x
		case h < 4:
			g, b = x, c
		case h < 5:
			r, b = x, c
		default:
			r, b = c, x
		}
		y := int64((0.299*(r+m)+0.587*(g+m)+0.114*(b+m))*255 + 0.5)
		if y < 0 {
			y = 0
		}
		if y > 255 {
			y = 255
		}
		return fmt.Sprintf("#%02x%02x%02x", y, y, y), true
	}
	return "", false
}

func absFloat(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

var themeColorKeys = []string{"bg", "panel", "panel2", "border", "border2", "text", "muted", "faint", "accent", "onAccent", "danger", "success", "warn"}

/*
normalizeTheme força tons de cinza em todas as cores, completa as

	opcionais que faltam com o embutido do modo e fixa danger/success/
	warn do sistema. Cor obrigatória inválida fica como veio pra
	validateTheme recusar com mensagem clara.
*/
func normalizeTheme(t themeDef) themeDef {
	if t.Mode == "" {
		t.Mode = "dark"
	}
	base := builtinThemes[0]
	if t.Mode == "light" {
		base = builtinThemes[1]
	}
	if t.Colors == nil {
		t.Colors = map[string]string{}
	}
	out := map[string]string{}
	for k, v := range t.Colors {
		if g, ok := grayscaleColor(v); ok {
			out[k] = g
		} else if !themeKeyKnown(themeColorKeys, k) {
			// chave extra não-cor sai: nada colorido vaza pra interface
			continue
		} else {
			out[k] = v
		}
	}
	for _, k := range []string{"border2", "faint"} {
		if _, ok := grayscaleColor(out[k]); !ok {
			out[k] = base.Colors[k]
		}
	}
	danger, success, warn := statusColors(t.Mode)
	out["danger"], out["success"], out["warn"] = danger, success, warn
	t.Colors = out
	return t
}

func themeKeyKnown(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func validateTheme(t themeDef) string {
	t = normalizeTheme(t)
	if strings.TrimSpace(t.Name) == "" {
		return "dê um nome ao tema"
	}
	if t.Mode != "dark" && t.Mode != "light" {
		return "modo do tema precisa ser dark ou light"
	}
	for _, k := range themeColorKeys {
		if !hexColorRe.MatchString(t.Colors[k]) {
			return "cor inválida em " + k + " (use #rrggbb; o FreeCode converte pra tom de cinza)"
		}
	}
	return ""
}

/*
migrateThemesState: tema ativo colorido vira o monocromático do

	mesmo modo; personalizados salvos são convertidos pra cinza
	mantendo id/nome/modo e todas as outras configurações.
*/
func migrateThemesState(st *v08State) {
	for i := range st.CustomThemes {
		st.CustomThemes[i] = normalizeTheme(st.CustomThemes[i])
	}
	if mapped, ok := legacyThemeMigration[st.ActiveTheme]; ok {
		st.ActiveTheme = mapped
		return
	}
	for _, t := range allThemes(*st) {
		if t.ID == st.ActiveTheme {
			return
		}
	}
	st.ActiveTheme = "branco-preto"
}

func allThemes(st v08State) []themeDef {
	out := append([]themeDef{}, builtinThemes...)
	for _, t := range st.CustomThemes {
		out = append(out, normalizeTheme(t))
	}
	return out
}

/* ---------- loja ---------- */

func storeCatalog(st v08State) []storeItem {
	var items []storeItem
	for _, sk := range listSkills() {
		items = append(items, storeItem{Kind: "skill", ID: sk.Name, Name: sk.Name, Desc: sk.Desc,
			Category: "Skills", Author: "FreeCode", Version: "1.0", Body: sk.Body})
	}
	for _, a := range assistantCatalog {
		items = append(items, storeItem{Kind: "assistant", ID: a.ID, Name: a.Name, Desc: a.Desc,
			Category: a.Category, Author: "FreeCode", Version: "1.0", Body: a.Prompt + "\n\nLimites: " + a.Limits})
	}
	for _, t := range listStudioTeams() {
		items = append(items, storeItem{Kind: "team", ID: t.ID, Name: t.Name, Desc: t.Desc,
			Category: "Equipes", Author: "FreeCode", Version: "1.0", Body: strings.Join(t.Roles, ",")})
	}
	items = append(items, st.RemoteItems...)
	items = append(items, st.Imported...)
	inst := map[string]bool{}
	for _, k := range st.Installed {
		inst[k] = true
	}
	fav := map[string]bool{}
	for _, k := range st.Favorites {
		fav[k] = true
	}
	seen := map[string]bool{}
	var out []storeItem
	for _, it := range items {
		key := it.Kind + ":" + it.ID
		if seen[key] {
			continue
		}
		seen[key] = true
		it.Installed = inst[key] || it.Author == "FreeCode"
		it.Favorite = fav[key]
		it.Rating = st.Ratings[key]
		out = append(out, it)
	}
	return out
}

func findStoreItem(st v08State, kind, id string) *storeItem {
	for _, it := range storeCatalog(st) {
		if it.Kind == kind && it.ID == id {
			cp := it
			return &cp
		}
	}
	return nil
}

// installStoreItem instala de verdade: skill vira arquivo em skills/ (entra
// desligada), assistente/equipe importados viram registros locais utilizáveis.
func installStoreItem(cfg *Config, it storeItem) error {
	if it.Author != "FreeCode" {
		if warns := scanSkillSafety(it.Body + "\n" + it.Desc); len(warns) > 0 {
			return fmt.Errorf("verificação de segurança recusou: %s", strings.Join(warns, "; "))
		}
	}
	switch it.Kind {
	case "skill":
		if findSkill(it.ID) != nil && it.Author == "FreeCode" {
			break // já embutida
		}
		if _, err := createUserSkill(it.ID, it.Desc, it.Body); err != nil {
			// já existe: atualiza o arquivo
			dir := filepath.Join(skillsDir(), skillSlug(it.ID))
			if err := os.MkdirAll(dir, 0o700); err != nil {
				return err
			}
			content := "---\nname: " + it.ID + "\ndescription: " + it.Desc + "\n---\n\n" + it.Body
			if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o600); err != nil {
				return err
			}
		}
	case "team":
		roles, msg := validTeamRoles(strings.Split(it.Body, ","))
		if msg != "" {
			return fmt.Errorf("%s", msg)
		}
		if builtinTeamByID(it.ID) == nil {
			teamsMu.Lock()
			ts := loadTeamsStore()
			found := false
			for i := range ts.Teams {
				if ts.Teams[i].ID == it.ID {
					ts.Teams[i].Name, ts.Teams[i].Desc, ts.Teams[i].Roles = it.Name, it.Desc, roles
					found = true
				}
			}
			if !found {
				ts.Teams = append(ts.Teams, studioTeam{ID: it.ID, Name: it.Name, Desc: it.Desc, Roles: roles})
			}
			err := saveTeamsStore(ts)
			teamsMu.Unlock()
			if err != nil {
				return err
			}
		}
	case "assistant":
		// assistentes importados ficam no registro da loja e podem ser
		// ativados; o prompt entra via assistente personalizado salvo.
		if assistantByID(it.ID) == nil {
			updateV08(cfg, func(st *v08State) {
				if st.Extra == nil {
					st.Extra = map[string]string{}
				}
				st.Extra["assistant:"+it.ID] = it.Body
			})
		}
	default:
		return fmt.Errorf("tipo desconhecido: %s", it.Kind)
	}
	updateV08(cfg, func(st *v08State) {
		key := it.Kind + ":" + it.ID
		for _, k := range st.Installed {
			if k == key {
				return
			}
		}
		st.Installed = append(st.Installed, key)
	})
	return nil
}

func exportStorePackage(it storeItem) (string, []byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	manifest, _ := json.MarshalIndent(map[string]any{
		"kind": it.Kind, "id": it.ID, "name": it.Name, "desc": it.Desc,
		"category": it.Category, "author": it.Author, "version": it.Version,
		"format": "freecode-store-1",
	}, "", "  ")
	w, _ := zw.Create("freecode-package.json")
	_, _ = w.Write(manifest)
	bodyName := "conteudo.md"
	if it.Kind == "skill" {
		bodyName = "SKILL.md"
	}
	w, _ = zw.Create(bodyName)
	_, _ = w.Write([]byte(it.Body))
	readme := "# " + it.Name + "\n\n" + it.Desc + "\n\nPacote da loja do FreeCode. Importe em Loja → Importar pacote. Compartilhe no Discord da comunidade.\n"
	w, _ = zw.Create("LEIAME.md")
	_, _ = w.Write([]byte(readme))
	if err := zw.Close(); err != nil {
		return "", nil, err
	}
	return "freecode-" + it.Kind + "-" + skillSlug(it.ID) + ".zip", buf.Bytes(), nil
}

func importStorePackage(data []byte) (storeItem, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return storeItem{}, fmt.Errorf("pacote inválido (não é um .zip legível)")
	}
	var it storeItem
	var body string
	total := int64(0)
	for _, f := range zr.File {
		if strings.Contains(f.Name, "..") || filepath.IsAbs(f.Name) {
			return storeItem{}, fmt.Errorf("pacote recusado: caminho perigoso %s", f.Name)
		}
		total += int64(f.UncompressedSize64)
		if total > 5<<20 {
			return storeItem{}, fmt.Errorf("pacote recusado: grande demais (máx. 5MB)")
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		content, _ := io.ReadAll(io.LimitReader(rc, 2<<20))
		rc.Close()
		switch filepath.Base(f.Name) {
		case "freecode-package.json":
			var man struct {
				Kind, ID, Name, Desc, Category, Author, Version, Format string
			}
			// campos com json tags minúsculas
			var raw map[string]string
			if json.Unmarshal(content, &raw) == nil {
				man.Kind, man.ID, man.Name, man.Desc = raw["kind"], raw["id"], raw["name"], raw["desc"]
				man.Category, man.Author, man.Version, man.Format = raw["category"], raw["author"], raw["version"], raw["format"]
			}
			it = storeItem{Kind: man.Kind, ID: skillSlug(man.ID), Name: man.Name, Desc: man.Desc,
				Category: man.Category, Author: man.Author, Version: man.Version}
			if it.Author == "" {
				it.Author = "Comunidade"
			}
			if it.Version == "" {
				it.Version = "1.0"
			}
		case "SKILL.md", "conteudo.md":
			body = string(content)
		}
	}
	if it.Kind != "skill" && it.Kind != "assistant" && it.Kind != "team" {
		return storeItem{}, fmt.Errorf("pacote recusado: tipo ausente ou desconhecido no manifesto")
	}
	if it.ID == "" || it.Name == "" || strings.TrimSpace(body) == "" {
		return storeItem{}, fmt.Errorf("pacote recusado: faltam id, nome ou conteúdo")
	}
	it.Body = body
	if warns := scanSkillSafety(body + "\n" + it.Desc); len(warns) > 0 {
		return storeItem{}, fmt.Errorf("verificação de segurança recusou o pacote: %s", strings.Join(warns, "; "))
	}
	return it, nil
}

/* ---------- Best-of-N ---------- */

type bestResult struct {
	Index   int        `json:"index"`
	Model   string     `json:"model"`
	Score   int        `json:"score"`
	Summary string     `json:"summary"`
	Diff    []DiffLine `json:"diff,omitempty"`
	Error   string     `json:"error,omitempty"`
	Files   []struct {
		Path    string `json:"path"`
		Content string `json:"-"`
	} `json:"-"`
	raw string
}

type bestRun struct {
	ID      string
	Task    string
	Results []bestResult
	Winner  int
}

var bestRunsMu sync.Mutex
var bestRuns = map[string]*bestRun{}

// bestCandidates: N modelos distintos prontos/conectados (Free-Models primeiro).
func bestCandidates(cfg *Config, n int) []providerCand {
	var out []providerCand
	seen := map[string]bool{}
	add := func(prov, model string) {
		key := prov + "/" + model
		if seen[key] || len(out) >= n {
			return
		}
		for _, c := range providerCandidatesFor(cfg, prov, model) {
			if c.ID == prov && c.PC.Model == model {
				seen[key] = true
				out = append(out, c)
				return
			}
		}
	}
	// atual primeiro
	add(cfg.Provider, cfg.Providers[cfg.Provider].Model)
	for _, m := range Catalog {
		if m.Ready {
			add(m.Provider, m.ID)
		}
	}
	for _, m := range Catalog {
		if !m.Ready && cfg.Providers[m.Provider].Connected {
			add(m.Provider, m.ID)
		}
	}
	return out
}

const bestSystemPrompt = "Você é um programador do FreeCode numa disputa Best-of-N: vários modelos tentam a mesma tarefa e o melhor vence. " +
	"Responda SOMENTE com blocos de arquivo neste formato exato, sem explicação fora dos blocos:\n" +
	"===ARQUIVO: caminho/relativo.ext===\n<conteúdo completo do arquivo>\n===FIM===\n" +
	"Entregue a solução completa e funcional. Se a tarefa for só responder texto, entregue um arquivo RESPOSTA.md com a resposta."

func parseBestFiles(text string) []struct {
	Path    string
	Content string
} {
	var out []struct {
		Path    string
		Content string
	}
	re := regexp.MustCompile(`(?s)===ARQUIVO:\s*([^\n=]+)===\n(.*?)===FIM===`)
	for _, m := range re.FindAllStringSubmatch(text, -1) {
		p := strings.TrimSpace(m[1])
		if p == "" || strings.Contains(p, "..") || filepath.IsAbs(p) {
			continue
		}
		out = append(out, struct {
			Path    string
			Content string
		}{filepath.ToSlash(p), strings.TrimRight(m[2], "\n") + "\n"})
	}
	if len(out) == 0 && strings.TrimSpace(text) != "" {
		out = append(out, struct {
			Path    string
			Content string
		}{"RESPOSTA.md", strings.TrimSpace(text) + "\n"})
	}
	return out
}

func runBestOfN(cfg *Config, task string, n int) (*bestRun, error) {
	if strings.TrimSpace(task) == "" {
		return nil, fmt.Errorf("descreva a tarefa do Best-of-N")
	}
	if n < 2 {
		n = 2
	}
	if n > 5 {
		n = 5
	}
	cands := bestCandidates(cfg, n)
	if len(cands) == 0 {
		return nil, fmt.Errorf("nenhum modelo pronto ou conectado pra disputar; conecte um provedor em Configurações → API Keys")
	}
	run := &bestRun{ID: "best-" + strconv.FormatInt(time.Now().UnixNano(), 36), Task: task, Winner: -1}
	results := make([]bestResult, len(cands))
	var wg sync.WaitGroup
	for i, cand := range cands {
		wg.Add(1)
		go func(i int, cand providerCand) {
			defer wg.Done()
			res := bestResult{Index: i, Model: cand.ID + "/" + cand.PC.Model}
			msgs := []Message{{Role: "system", Content: bestSystemPrompt}, {Role: "user", Content: task}}
			msg, _, err := callProvider(cand.PC, msgs, nil, effortByID(cfg.Effort), nil)
			if err != nil {
				res.Error = shortErr(err) + ": " + truncate(err.Error(), 160)
				results[i] = res
				return
			}
			res.raw = msg.Content
			files := parseBestFiles(msg.Content)
			for _, f := range files {
				res.Files = append(res.Files, struct {
					Path    string `json:"path"`
					Content string `json:"-"`
				}{f.Path, f.Content})
				old := ""
				if data, err := os.ReadFile(filepath.Join(cfg.projectDir(), filepath.FromSlash(f.Path))); err == nil {
					old = string(data)
				}
				res.Diff = append(res.Diff, ideDiffOrEmpty(old, f.Content)...)
			}
			res.Summary = fmt.Sprintf("%d arquivo(s): %s", len(files), joinPaths(files))
			// pontuação base: completude (arquivos, tamanho útil, sem erro)
			res.Score = 40 + len(files)*10
			if len(msg.Content) > 400 {
				res.Score += 15
			}
			if strings.Contains(msg.Content, "TODO") || strings.Contains(msg.Content, "placeholder") {
				res.Score -= 15
			}
			if res.Score > 95 {
				res.Score = 95
			}
			results[i] = res
		}(i, cand)
	}
	wg.Wait()
	// Juiz: modelo atual compara resumos/diffs e pode ajustar notas.
	judgeBest(cfg, task, results)
	best := -1
	for i, r := range results {
		if r.Error == "" && (best < 0 || r.Score > results[best].Score) {
			best = i
		}
	}
	run.Results = results
	run.Winner = best
	bestRunsMu.Lock()
	bestRuns[run.ID] = run
	bestRunsMu.Unlock()
	return run, nil
}

func joinPaths(files []struct {
	Path    string
	Content string
}) string {
	var ps []string
	for _, f := range files {
		ps = append(ps, f.Path)
	}
	return strings.Join(ps, ", ")
}

func judgeBest(cfg *Config, task string, results []bestResult) {
	var valid []int
	for i, r := range results {
		if r.Error == "" {
			valid = append(valid, i)
		}
	}
	if len(valid) < 2 {
		return
	}
	var b strings.Builder
	b.WriteString("Tarefa: " + task + "\n\nCandidatos:\n")
	for _, i := range valid {
		b.WriteString(fmt.Sprintf("\n--- Candidato %d (%s) ---\n%s\n", i, results[i].Model, truncate(results[i].raw, 2500)))
	}
	verdict, err := callModelForEdit(cfg,
		"Você é o juiz de uma disputa Best-of-N. Avalie cada candidato (correção, completude, qualidade). Responda SOMENTE com JSON: {\"scores\":{\"0\":85,\"1\":70},\"reason\":\"frase curta\"}. Notas de 0 a 100.",
		b.String())
	if err != nil {
		return
	}
	start, end := strings.Index(verdict, "{"), strings.LastIndex(verdict, "}")
	if start < 0 || end <= start {
		return
	}
	var parsed struct {
		Scores map[string]int `json:"scores"`
		Reason string         `json:"reason"`
	}
	if json.Unmarshal([]byte(verdict[start:end+1]), &parsed) != nil {
		return
	}
	for k, score := range parsed.Scores {
		if i, err := strconv.Atoi(k); err == nil && i >= 0 && i < len(results) && score >= 0 && score <= 100 {
			results[i].Score = score
			if parsed.Reason != "" {
				results[i].Summary += " · Juiz: " + truncate(parsed.Reason, 160)
			}
		}
	}
}

func applyBest(cfg *Config, runID string, index int) error {
	bestRunsMu.Lock()
	run := bestRuns[runID]
	bestRunsMu.Unlock()
	if run == nil {
		return fmt.Errorf("disputa não encontrada (rode o Best-of-N de novo)")
	}
	if index < 0 || index >= len(run.Results) {
		return fmt.Errorf("candidato inválido")
	}
	res := run.Results[index]
	if res.Error != "" || len(res.Files) == 0 {
		return fmt.Errorf("este candidato não entregou arquivos aplicáveis")
	}
	cs := &checkpointSession{}
	for _, f := range res.Files {
		abs := filepath.Join(cfg.projectDir(), filepath.FromSlash(f.Path))
		if !strings.HasPrefix(abs, filepath.Clean(cfg.projectDir())+string(os.PathSeparator)) {
			return fmt.Errorf("caminho fora do projeto: %s", f.Path)
		}
		cs.record(abs)
		if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(abs, []byte(f.Content), 0o600); err != nil {
			return err
		}
	}
	return nil
}

/* ---------- Modo Call ---------- */

type callSession struct {
	rec     callRecord
	history []Message
}

var callsMu sync.Mutex
var callSessions = map[string]*callSession{}

var callTaskRe = regexp.MustCompile(`(?i)(faz|fa[çc]a|cria|crie|monta|monte|corrige|corrija|adiciona|adicionar|implementa|implemente|escreve|escreva|gera|gere)\s+(.+)`)
var callFactRe = regexp.MustCompile(`(?i)(pre[çc]o|quanto custa|not[íi]cia|vers[ãa]o|lan[çc]amento|hoje|agora|atual|quem ganhou|resultado|clima|tempo em|pesquisa|procura na internet)`)

func callStart(cfg *Config, voice string) callRecord {
	rec := callRecord{
		ID:        "call-" + strconv.FormatInt(time.Now().UnixNano(), 36),
		StartedAt: time.Now().Format(time.RFC3339),
		Voice:     voice,
	}
	callsMu.Lock()
	callSessions[rec.ID] = &callSession{rec: rec}
	callsMu.Unlock()
	return rec
}

func callTurn(cfg *Config, id, text string) (map[string]any, error) {
	callsMu.Lock()
	sess := callSessions[id]
	callsMu.Unlock()
	if sess == nil {
		return nil, fmt.Errorf("ligação não encontrada (comece uma nova call)")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, fmt.Errorf("não ouvi nada — fale de novo ou digite")
	}
	var memoryAdded []map[string]any
	var tasksNow []string
	lower := strings.ToLower(text)
	// "adiciona X na memória" / "lembra disso: X"
	if strings.Contains(lower, "memória") || strings.Contains(lower, "memoria") ||
		strings.HasPrefix(lower, "lembra") || strings.HasPrefix(lower, "anota") {
		note := text
		// extrai o conteúdo: depois de ":" ou depois de "memória"/"lembra que"
		if i := strings.Index(text, ":"); i >= 0 && strings.TrimSpace(text[i+1:]) != "" {
			note = strings.TrimSpace(text[i+1:])
		} else if m := regexp.MustCompile(`(?i)(?:mem[óo]ria|lembra(?:\s+que)?|anota(?:\s+a[íi])?)\s+(.+)`).FindStringSubmatch(text); m != nil {
			note = strings.TrimSpace(m[1])
		}
		if n, err := addMemoryNote(cfg.projectDir(), firstLine(note), note, []string{"call"}, "Modo Call"); err == nil {
			memoryAdded = append(memoryAdded, map[string]any{"title": n.Title})
			sess.rec.Memory = append(sess.rec.Memory, n.Title)
		}
	}
	// tarefa combinada pra fazer ao desligar
	if m := callTaskRe.FindStringSubmatch(text); m != nil && !strings.Contains(lower, "memória") && !strings.Contains(lower, "memoria") {
		task := strings.TrimSpace(text)
		dupe := false
		for _, t := range sess.rec.Tasks {
			if t == task {
				dupe = true
			}
		}
		if !dupe {
			sess.rec.Tasks = append(sess.rec.Tasks, task)
			tasksNow = append(tasksNow, task)
		}
	}
	// pesquisa real quando depende de fato atual
	var sources []map[string]any
	webCtx := ""
	if callFactRe.MatchString(text) {
		raw := webSearch(text)
		webCtx = "\n\n[Pesquisa na internet — resuma falando e cite a fonte pelo nome; os links aparecem na tela]\n" + truncate(raw, 3500)
		urlRe := regexp.MustCompile(`https?://[^\s)]+`)
		for _, u := range urlRe.FindAllString(raw, 5) {
			sources = append(sources, map[string]any{"title": u, "url": u})
		}
	}
	memCtx := memoryContext(cfg, text)
	system := "Você está numa LIGAÇÃO POR VOZ (Modo Call) com o usuário, em português brasileiro. " +
		"Responda curto e natural, como conversa falada (2 a 4 frases), sem markdown, sem listas longas, sem emojis. " +
		"Se ele pedir pra adicionar/lembrar algo, confirme que já colocou na memória. " +
		"Se ele combinar uma tarefa, confirme que vai começar assim que desligarem. " +
		"Se pesquisou na internet, diga a fonte pelo nome e não invente o que não confirmou." + memCtx + webCtx
	msgs := append([]Message{{Role: "system", Content: system}}, sess.history...)
	msgs = append(msgs, Message{Role: "user", Content: text})
	reply, err := callModelMessages(cfg, msgs)
	if err != nil {
		// sem modelo: confirma o registro mesmo assim, honesto
		reply = "Anotei aqui."
		if len(memoryAdded) > 0 {
			reply = "Pronto, já coloquei na memória do projeto."
		} else if len(tasksNow) > 0 {
			reply = "Combinado: começo isso assim que a gente desligar."
		} else {
			reply = "Não consegui falar com o modelo agora (" + shortErr(err) + "), mas continuo ouvindo. Tenta de novo em instantes."
		}
	}
	sess.history = append(sess.history, Message{Role: "user", Content: text}, Message{Role: "assistant", Content: reply})
	sess.rec.Turns = append(sess.rec.Turns,
		struct {
			Who  string `json:"who"`
			Text string `json:"text"`
		}{"voce", text},
		struct {
			Who  string `json:"who"`
			Text string `json:"text"`
		}{"ia", reply})
	return map[string]any{"reply": reply, "sources": sources, "memoryAdded": memoryAdded, "tasks": sess.rec.Tasks}, nil
}

func callModelMessages(cfg *Config, msgs []Message) (string, error) {
	candidates := providerCandidatesFor(cfg, "", "")
	if len(candidates) == 0 {
		return "", fmt.Errorf("nenhum modelo configurado")
	}
	var lastErr error
	for _, cand := range candidates {
		msg, _, err := callProvider(cand.PC, msgs, nil, effortByID(cfg.Effort), nil)
		if err == nil && strings.TrimSpace(msg.Content) != "" {
			return strings.TrimSpace(msg.Content), nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("modelo não respondeu")
	}
	return "", lastErr
}

func callEnd(cfg *Config, id string) (map[string]any, error) {
	callsMu.Lock()
	sess := callSessions[id]
	delete(callSessions, id)
	callsMu.Unlock()
	if sess == nil {
		return nil, fmt.Errorf("ligação não encontrada")
	}
	sess.rec.EndedAt = time.Now().Format(time.RFC3339)
	// resumo: modelo se der, senão extrativo da transcrição
	var transcript strings.Builder
	for _, t := range sess.rec.Turns {
		transcript.WriteString(t.Who + ": " + t.Text + "\n")
	}
	summary := ""
	if transcript.Len() > 0 {
		if s, err := callModelForEdit(cfg,
			"Resuma esta ligação em português, em até 5 frases curtas: o que foi conversado, o que entrou na memória e as tarefas combinadas. Sem markdown.",
			transcript.String()); err == nil {
			summary = s
		}
	}
	if summary == "" {
		summary = fmt.Sprintf("Ligação com %d falas. Memória: %s. Tarefas combinadas: %s.",
			len(sess.rec.Turns), strings.Join(sess.rec.Memory, "; "), strings.Join(sess.rec.Tasks, "; "))
	}
	sess.rec.Summary = summary
	// já começa a fazer as tarefas combinadas (fila/segundo plano)
	var started []string
	for _, task := range sess.rec.Tasks {
		job, err := daemonEnqueue("Call: "+truncate(task, 60), task)
		if err == nil {
			started = append(started, job.ID)
		} else {
			inboxAdd(inboxItem{Kind: "info", Title: "Tarefa da call esperando", Detail: task + " (não consegui enfileirar agora: " + err.Error() + ")", Source: "call", Status: "pending"})
			started = append(started, "caixa-precisa-de-voce")
		}
	}
	updateV08(cfg, func(st *v08State) {
		st.Calls = append([]callRecord{sess.rec}, st.Calls...)
		if len(st.Calls) > 30 {
			st.Calls = st.Calls[:30]
		}
	})
	return map[string]any{"summary": summary, "memory": sess.rec.Memory, "tasks": sess.rec.Tasks, "started": started}, nil
}

/* ---------- Gateway local OpenAI-compatível ---------- */

var gatewayMu sync.Mutex
var gatewayServer *http.Server
var gatewayHits []time.Time

func gatewayTokenHash(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func gatewayStateView(st v08State) map[string]any {
	host := "127.0.0.1"
	if st.GatewayLAN {
		host = "0.0.0.0 (rede local)"
	}
	return map[string]any{
		"enabled": st.GatewayOn, "port": st.GatewayPort,
		"url": fmt.Sprintf("http://127.0.0.1:%d/v1", st.GatewayPort), "host": host,
		"hasToken": st.GatewayHash != "", "exposeLan": st.GatewayLAN,
		"limitPerMin": st.GatewayLimit, "logs": st.GatewayLogs,
	}
}

func startGateway(cfg *Config) error {
	st := loadV08(cfg)
	if !st.GatewayOn {
		return nil
	}
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	if gatewayServer != nil {
		return nil
	}
	mux := http.NewServeMux()
	cors := func(w http.ResponseWriter, r *http.Request) bool {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return true
		}
		return false
	}
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		if cors(w, r) {
			return
		}
		if !gatewayAuth(cfg, w, r) {
			return
		}
		var data []map[string]any
		for _, m := range Catalog {
			if m.Ready || cfg.Providers[m.Provider].Connected {
				data = append(data, map[string]any{"id": m.Provider + "/" + m.ID, "object": "model", "owned_by": "freecode"})
			}
		}
		writeJSON(w, map[string]any{"object": "list", "data": data})
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if cors(w, r) {
			return
		}
		if !gatewayAuth(cfg, w, r) {
			return
		}
		if !gatewayRateOK(cfg) {
			gatewayLogAdd(cfg, "", "limite por minuto atingido")
			http.Error(w, `{"error":{"message":"limite por minuto do gateway atingido"}}`, 429)
			return
		}
		var in struct {
			Model    string    `json:"model"`
			Messages []Message `json:"messages"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&in) != nil || len(in.Messages) == 0 {
			http.Error(w, `{"error":{"message":"pedido inválido: model e messages são obrigatórios"}}`, 400)
			return
		}
		prov, model := cfg.Provider, ""
		if parts := strings.SplitN(in.Model, "/", 2); len(parts) == 2 && presetExists(parts[0]) {
			prov, model = parts[0], parts[1]
		} else if in.Model != "" && in.Model != "freecode" && in.Model != "auto" {
			model = in.Model
		}
		cands := providerCandidatesFor(cfg, prov, model)
		if len(cands) == 0 {
			gatewayLogAdd(cfg, in.Model, "sem modelo disponível")
			http.Error(w, `{"error":{"message":"nenhum modelo pronto/conectado no FreeCode"}}`, 503)
			return
		}
		var lastErr error
		for _, cand := range cands {
			msg, usage, err := callProvider(cand.PC, in.Messages, nil, effortByID(cfg.Effort), nil)
			if err != nil {
				lastErr = err
				continue
			}
			gatewayLogAdd(cfg, cand.ID+"/"+cand.PC.Model, "ok")
			pt, ct := 0, 0
			if usage != nil {
				pt, ct = usage.PromptTokens, usage.CompletionTokens
			}
			writeJSON(w, map[string]any{
				"id": "chatcmpl-freecode", "object": "chat.completion", "created": time.Now().Unix(),
				"model":   cand.ID + "/" + cand.PC.Model,
				"choices": []map[string]any{{"index": 0, "message": map[string]any{"role": "assistant", "content": msg.Content}, "finish_reason": "stop"}},
				"usage":   map[string]any{"prompt_tokens": pt, "completion_tokens": ct, "total_tokens": pt + ct},
			})
			return
		}
		gatewayLogAdd(cfg, in.Model, "erro: "+shortErr(lastErr))
		http.Error(w, `{"error":{"message":"modelos indisponíveis agora; tente de novo"}}`, 502)
	})
	host := "127.0.0.1"
	if st.GatewayLAN {
		host = "0.0.0.0"
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, st.GatewayPort))
	if err != nil {
		return fmt.Errorf("gateway não subiu na porta %d: %w", st.GatewayPort, err)
	}
	gatewayServer = &http.Server{Handler: mux}
	go func() { _ = gatewayServer.Serve(ln) }()
	return nil
}

func presetExists(id string) bool {
	for _, p := range Presets {
		if p.ID == id {
			return true
		}
	}
	return false
}

func stopGateway() {
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	if gatewayServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = gatewayServer.Shutdown(ctx)
		cancel()
		gatewayServer = nil
	}
}

func gatewayAuth(cfg *Config, w http.ResponseWriter, r *http.Request) bool {
	st := loadV08(cfg)
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if st.GatewayHash == "" || token == "" || gatewayTokenHash(token) != st.GatewayHash {
		http.Error(w, `{"error":{"message":"token do gateway inválido ou ausente"}}`, 401)
		return false
	}
	return true
}

func gatewayRateOK(cfg *Config) bool {
	st := loadV08(cfg)
	gatewayMu.Lock()
	defer gatewayMu.Unlock()
	now := time.Now()
	var recent []time.Time
	for _, t := range gatewayHits {
		if now.Sub(t) < time.Minute {
			recent = append(recent, t)
		}
	}
	if len(recent) >= st.GatewayLimit {
		gatewayHits = recent
		return false
	}
	gatewayHits = append(recent, now)
	return true
}

func gatewayLogAdd(cfg *Config, model, status string) {
	updateV08(cfg, func(st *v08State) {
		st.GatewayLogs = append([]gatewayLog{{Time: time.Now().Format("15:04:05"), Model: model, Status: status}}, st.GatewayLogs...)
		if len(st.GatewayLogs) > 30 {
			st.GatewayLogs = st.GatewayLogs[:30]
		}
	})
}

/* ---------- Atualização automática de verdade ---------- */

type updateManifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	SHA256  string `json:"sha256"`
	Notes   string `json:"notes"`
	Channel string `json:"channel"`
}

func fetchUpdateManifest(cfg *Config) (updateManifest, error) {
	if cfg.UpdateURL == "" {
		return updateManifest{}, fmt.Errorf("nenhuma fonte de atualização configurada ainda; cole o endereço do manifesto em Configurações → Sobre/Pro")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", cfg.UpdateURL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return updateManifest{}, fmt.Errorf("não consegui verificar agora (rede)")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	var man updateManifest
	if json.Unmarshal(body, &man) != nil || man.Version == "" || man.URL == "" {
		return updateManifest{}, fmt.Errorf("a fonte respondeu num formato inesperado (precisa de version e url)")
	}
	return man, nil
}

func updateTargetPath() string {
	if p := os.Getenv("FREECODE_UPDATE_TARGET"); p != "" {
		return p
	}
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return exe
}

// installUpdate baixa, confere o hash, guarda backup e troca o executável.
// Dados/config nunca são tocados. Rollback restaura o backup.
func installUpdate(cfg *Config) (map[string]any, error) {
	man, err := fetchUpdateManifest(cfg)
	if err != nil {
		return nil, err
	}
	if !versionNewer(man.Version, Version) && os.Getenv("FREECODE_UPDATE_FORCE") != "1" {
		return map[string]any{"state": "atual", "message": "Você já está na versão mais nova (" + Version + ")."}, nil
	}
	updateV08(cfg, func(st *v08State) {
		st.UpdState, st.UpdMessage, st.UpdLatest = "baixando", "Baixando "+man.Version+"...", man.Version
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", man.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		updateV08(cfg, func(st *v08State) { st.UpdState, st.UpdMessage = "erro", "Download da atualização falhou." })
		return nil, fmt.Errorf("download da atualização falhou")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		return nil, fmt.Errorf("download interrompido")
	}
	if man.SHA256 != "" {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != strings.ToLower(man.SHA256) {
			updateV08(cfg, func(st *v08State) { st.UpdState, st.UpdMessage = "erro", "Hash não confere; atualização recusada." })
			return nil, fmt.Errorf("integridade falhou: o arquivo baixado não confere com o hash do manifesto; nada foi instalado")
		}
	}
	// pacote pode ser .zip com o executável dentro ou binário direto
	binary := data
	if zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
		found := false
		for _, f := range zr.File {
			base := strings.ToLower(filepath.Base(f.Name))
			if base == "freecode.exe" || base == "freecode" {
				rc, err := f.Open()
				if err != nil {
					continue
				}
				binary, _ = io.ReadAll(io.LimitReader(rc, 200<<20))
				rc.Close()
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("o pacote baixado não contém o executável do FreeCode")
		}
	}
	target := updateTargetPath()
	if target == "" {
		return nil, fmt.Errorf("não achei o executável atual pra atualizar")
	}
	backup := target + ".bak-" + Version
	if current, err := os.ReadFile(target); err == nil {
		_ = os.WriteFile(backup, current, 0o755)
	}
	staged := target + ".novo"
	if err := os.WriteFile(staged, binary, 0o755); err != nil {
		return nil, fmt.Errorf("não consegui preparar a versão nova: %w", err)
	}
	// troca: renomear o atual (permitido mesmo rodando) e pôr o novo no lugar
	oldRunning := target + ".antigo"
	_ = os.Remove(oldRunning)
	if err := os.Rename(target, oldRunning); err != nil {
		_ = os.Remove(staged)
		return nil, fmt.Errorf("não consegui trocar o executável (permissão?): %w", err)
	}
	if err := os.Rename(staged, target); err != nil {
		_ = os.Rename(oldRunning, target) // rollback imediato
		return nil, fmt.Errorf("troca falhou e voltei pra versão anterior: %w", err)
	}
	_ = os.Chmod(target, 0o755)
	updateV08(cfg, func(st *v08State) {
		st.UpdState, st.UpdLatest, st.UpdBackup = "instalada", man.Version, backup
		st.UpdMessage = "Versão " + man.Version + " instalada. Feche e abra o FreeCode pra usar; seus dados e configurações ficam intactos. Backup da anterior guardado pra rollback."
	})
	return map[string]any{"state": "instalada", "version": man.Version, "backup": backup,
		"message": "Atualização instalada. Reinicie o FreeCode pra entrar na versão nova."}, nil
}

func rollbackUpdate(cfg *Config) error {
	st := loadV08(cfg)
	target := updateTargetPath()
	if st.UpdBackup == "" || target == "" {
		return fmt.Errorf("nenhum backup de atualização guardado")
	}
	data, err := os.ReadFile(st.UpdBackup)
	if err != nil {
		return fmt.Errorf("backup não encontrado")
	}
	oldRunning := target + ".antigo"
	_ = os.Remove(oldRunning)
	if err := os.Rename(target, oldRunning); err != nil {
		return err
	}
	if err := os.WriteFile(target, data, 0o755); err != nil {
		_ = os.Rename(oldRunning, target)
		return err
	}
	updateV08(cfg, func(s *v08State) {
		s.UpdState, s.UpdMessage = "rollback", "Voltei pra versão anterior ("+Version+"). Reinicie o FreeCode."
	})
	return nil
}
