package main

// v1.5 Fábrica de Shorts dentro do FreeCode (preto e branco):
// modos, importar skill, fila/render curto, painel, rotas, IA do
// FreeCode com mock e CSS sem nenhuma cor (só cinza r=g=b).

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func fabTestServidor(t *testing.T) *fabServidor {
	t.Helper()
	s := &fabServidor{baseDir: t.TempDir(), cfg: defaultConfig(),
		jobs: map[string]*fabJob{}, fila: make(chan string, 64)}
	go s.fabTrabalhador()
	return s
}

func TestV15VersionAndModos(t *testing.T) {
	if Version != "v1.7.1-beta" {
		t.Fatalf("versão deveria ser v1.7.1-beta, veio %s", Version)
	}
	if len(fabModos) != 5 {
		t.Fatalf("esperava 5 modos embutidos, veio %d", len(fabModos))
	}
	esperados := []string{"historinha", "cartoon", "minecraft", "tutorial", "livre"}
	for i, id := range esperados {
		if fabModos[i].ID != id {
			t.Errorf("modo %d deveria ser %s, veio %s", i, id, fabModos[i].ID)
		}
		p := fabRoteiroTemplate(id, "tema de teste", "")
		if p.Titulo == "" || len(strings.Fields(p.Roteiro)) < 30 || len(p.Cenas) < 3 || len(p.Tags) == 0 {
			t.Errorf("modo %s incompleto: %+v", id, p)
		}
		if p.Modo != id || p.Fonte != "template offline" {
			t.Errorf("modo %s pacote errado: %+v", id, p)
		}
		if strings.Contains(strings.ToLower(p.Roteiro), "comenta") {
			t.Errorf("modo %s pede comentário (CTA é inscrever/compartilhar)", id)
		}
	}
	// roteiro do usuário vence o template e declara a fonte
	p := fabRoteiroTemplate("historinha", "tema", "meu roteiro próprio aqui")
	if p.Roteiro != "meu roteiro próprio aqui" || p.Fonte != "roteiro seu" {
		t.Errorf("roteiro do usuário não respeitado: %+v", p)
	}
}

const fabSkillExemplo = "---\nname: Shorts de Curiosidade Animal\ndescription: Fato animal rápido com legenda grande e final em loop\n---\n" +
	"# Shorts de Curiosidade Animal\n\nFormato vertical 9:16, 35-50s, legenda palavra por palavra, música de fundo.\n\n" +
	"## Gancho\n- Nunca comece devagar, sempre abra com o fato mais estranho.\n\n" +
	"## O fato\n- Não invente fato sem fonte confiável.\n\n## Final em loop\n- Sempre termine ligando com o começo.\n"

func TestV15ImportarSkill(t *testing.T) {
	s := fabTestServidor(t)
	sk, err := s.fabImportarSkillBytes("SKILL.md", []byte(fabSkillExemplo))
	if err != nil {
		t.Fatal(err)
	}
	if sk.Nome != "Shorts de Curiosidade Animal" || sk.DuracaoS != 42 || !sk.Ativa {
		t.Errorf("skill mal lida: %+v", sk)
	}
	if len(sk.Regras) < 2 || len(sk.Cenas) < 3 {
		t.Errorf("regras/cenas não lidas: %+v", sk)
	}
	// dados dentro da pasta da Fábrica, não na raiz do projeto
	if !strings.HasPrefix(s.fabSkillsDir(), s.baseDir) {
		t.Errorf("skills fora da pasta de dados: %s", s.fabSkillsDir())
	}
	achou := false
	for _, m := range s.fabTodosModos() {
		if m.ID == sk.ID {
			achou = true
		}
	}
	if !achou {
		t.Error("skill importada não virou modo")
	}
	pac, err := s.fabMontarPacote(context.Background(),
		fabPedidoShort{Modo: sk.ID, Tema: "o polvo tem três corações"})
	if err != nil || !strings.Contains(pac.Roteiro, "polvo") || pac.Modo != sk.ID {
		t.Errorf("roteiro da skill falhou: %v %+v", err, pac)
	}
	// desativar tira da lista de modos, continua na biblioteca
	sk.Ativa = false
	conteudo, _ := os.ReadFile(filepath.Join(s.fabSkillsDir(), sk.ID, "SKILL.md"))
	if err := s.fabSalvarSkill(sk, string(conteudo)); err != nil {
		t.Fatal(err)
	}
	for _, m := range s.fabTodosModos() {
		if m.ID == sk.ID {
			t.Error("skill desativada continua na lista de modos")
		}
	}
	if len(s.fabListarSkills()) != 1 {
		t.Error("skill desativada sumiu da biblioteca")
	}
	// inválidas: erro claro
	if _, err := s.fabImportarSkillBytes("SKILL.md", []byte("oi")); err == nil {
		t.Error("skill curta deveria dar erro claro")
	}
	if _, err := s.fabImportarSkillBytes("x.zip", []byte("não é zip")); err == nil {
		t.Error("zip inválido deveria dar erro claro")
	}
	longo := strings.Repeat("receita de bolo de cenoura com cobertura de chocolate e fermento ", 10)
	if _, err := s.fabImportarSkillBytes("SKILL.md", []byte(longo)); err == nil {
		t.Error("skill que não é de vídeo deveria dar erro claro")
	}
}

func TestV15RenderCurtoECompilado(t *testing.T) {
	if fabFFmpegPath() == "" {
		t.Skip("sem ffmpeg neste ambiente")
	}
	t.Setenv("FABRICA_SEM_IA", "1")
	var videos []string
	for _, id := range []string{"historinha", "minecraft"} {
		modo, _ := fabModoPorID(id)
		dir := filepath.Join(t.TempDir(), id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		p := fabRoteiroTemplate(id, modo.Exemplo, "")
		res, err := fabRenderizarShort(context.Background(), p, dir,
			fabOpcoesRender{Largura: 360, Altura: 640, DuracaoMax: 4, SemVoz: true},
			func(int, string) {})
		if err != nil {
			t.Fatalf("modo %s: %v", id, err)
		}
		for _, nome := range []string{"short.mp4", "short-preview.mp4", "thumbnail.jpg",
			"titulo.txt", "descricao.txt", "tags.txt", "roteiro.txt"} {
			if st, err := os.Stat(filepath.Join(dir, nome)); err != nil || st.Size() == 0 {
				t.Errorf("modo %s sem %s", id, nome)
			}
		}
		if res["duracao"].(float64) <= 0 {
			t.Errorf("modo %s sem duração", id)
		}
		videos = append(videos, filepath.Join(dir, "short.mp4"))
	}
	saida := filepath.Join(t.TempDir(), "compilado.mp4")
	if err := fabCompilar(context.Background(), videos, saida, func(int, string) {}); err != nil {
		t.Fatal(err)
	}
	if d := fabDuracaoAudio(saida); d < 6 {
		t.Errorf("compilado curto demais: %.1fs", d)
	}
}

func TestV15PainelParsersEHonesto(t *testing.T) {
	// parser RSS
	var feed fabFeedYT
	rss := `<feed><title>Instala Aí</title><entry><title>Vídeo novo</title>` +
		`<published>2026-12-26T12:00:00+00:00</published>` +
		`<link href="https://youtube.com/watch?v=abc"/></entry></feed>`
	if err := xml.Unmarshal([]byte(rss), &feed); err != nil || len(feed.Entries) != 1 ||
		feed.Entries[0].Link.Href != "https://youtube.com/watch?v=abc" {
		t.Errorf("parser RSS falhou: %v %+v", err, feed)
	}
	if m := fabReNumeroIAs.FindStringSubmatch("750 IAs no catálogo"); m == nil || m[1] != "750" {
		t.Errorf("regex Vê Aí falhou: %v", m)
	}
	// painel sem rede/IA: cartões honestos, nada inventado
	t.Setenv("FABRICA_SEM_IA", "1")
	s := fabTestServidor(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	p := s.fabMontarPainel(ctx)
	if p.ConferidoEm == "" || len(p.Cartoes) != 6 || len(p.Sugestoes) == 0 {
		t.Fatalf("painel incompleto: %+v", p)
	}
	for _, c := range p.Cartoes {
		if c.Titulo == "" || c.Valor == "" || c.Fonte == "" {
			t.Errorf("cartão sem título/valor/fonte: %+v", c)
		}
	}
	ultimo := p.Cartoes[len(p.Cartoes)-1]
	if ultimo.Titulo != "Fábrica de Shorts" || !strings.Contains(ultimo.Valor, "prontos") {
		t.Errorf("cartão local da fábrica errado: %+v", ultimo)
	}
	if p.SugestaoIA == "" {
		t.Error("sugestão IA deveria declarar o limite quando sem IA")
	}
}

func TestV15IAFreeCodeMock(t *testing.T) {
	old := fabChamarModelo
	defer func() { fabChamarModelo = old }()
	fabChamarModelo = func(cand providerCand, prompt string) (string, error) {
		return "Isso aconteceu de verdade e ninguém acreditou no começo daquela noite estranha. " +
			"Ele gravou tudo com o celular e ouviu uma voz chamando o nome dele no corredor escuro. " +
			"O problema é que ele morava sozinho e no dia seguinte a gravação tinha sumido pra sempre.", nil
	}
	s := fabTestServidor(t)
	modo, _ := fabModoPorID("historinha")
	txt, fonte := s.fabMelhorarRoteiro(context.Background(), modo, "o elevador")
	if txt == "" || !strings.HasPrefix(fonte, "IA do FreeCode (Infinity/free):") {
		t.Errorf("roteiro deveria vir da IA do FreeCode com fonte declarada: %q %q", txt, fonte)
	}
	// sem IA: template offline declarado
	t.Setenv("FABRICA_SEM_IA", "1")
	if txt, fonte := s.fabMelhorarRoteiro(context.Background(), modo, "x"); txt != "" || fonte != "" {
		t.Errorf("FABRICA_SEM_IA deveria desligar a IA: %q %q", txt, fonte)
	}
}

func TestV15YouTubeSemConectar(t *testing.T) {
	s := fabTestServidor(t)
	if _, err := s.fabAccessTokenValido(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "não conectado") {
		t.Errorf("sem conectar deveria declarar: %v", err)
	}
	if _, _, err := s.fabURLAutorizacao("http://127.0.0.1:1234/api/fabrica/youtube/callback"); err == nil {
		t.Error("sem credenciais deveria pedir Client ID")
	}
	if err := s.fabSalvarYTConfig(fabYTConfig{ClientID: "abc", ClientSecret: "segredo"}); err != nil {
		t.Fatal(err)
	}
	url, estado, err := s.fabURLAutorizacao("http://127.0.0.1:1234/api/fabrica/youtube/callback")
	if err != nil || !strings.Contains(url, "accounts.google.com") || estado == "" ||
		!strings.Contains(url, "youtube.upload") {
		t.Errorf("URL OAuth oficial falhou: %v %s", err, url)
	}
	// credencial guardada 0600 e nunca devolvida no status
	st, err := os.Stat(filepath.Join(s.fabYTDir(), "credenciais.json"))
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Errorf("credenciais deveriam ser 0600: %v %v", st, err)
	}
}

func v15TestHandler(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("FREECODE_HOME", t.TempDir())
	t.Setenv("FREECODE_FABRICA_DIR", filepath.Join(t.TempDir(), "fabrica-shorts"))
	t.Setenv("FABRICA_SEM_IA", "1")
	cfg := defaultConfig()
	cfg.ProjectDir = t.TempDir()
	cfg.SetupDone = true
	s := &server{cfg: cfg, pending: map[string]chan bool{}, remote: &remoteState{}, hub: map[chan AgentEvent]bool{}}
	s.remote.load()
	return s.routes()
}

func TestV15RotasRegistradas(t *testing.T) {
	h := v15TestHandler(t)
	get := func(path string) (int, string) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		return rec.Code, rec.Body.String()
	}
	post := func(path, body string) (int, string) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("POST", path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}

	if code, body := get("/api/fabrica/saude"); code != 200 || !strings.Contains(body, "v1.7.1-beta") {
		t.Errorf("saude: %d %s", code, body)
	}
	if code, body := get("/api/fabrica/modos"); code != 200 || !strings.Contains(body, "historinha") {
		t.Errorf("modos: %d %s", code, body)
	}
	if code, body := post("/api/fabrica/roteiro", `{"modo":"cartoon","tema":"um meteoro no sofá"}`); code != 200 ||
		!strings.Contains(body, "template offline") {
		t.Errorf("roteiro: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/roteiro", `{"modo":"nada"}`); code != 400 {
		t.Errorf("modo desconhecido deveria ser 400, veio %d", code)
	}
	if code, body := get("/api/fabrica/jobs"); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Errorf("jobs vazio deveria ser []: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/fila", `[]`); code != 400 {
		t.Errorf("fila vazia deveria ser 400, veio %d", code)
	}
	if code, _ := post("/api/fabrica/compilar", `{"ids":["x"]}`); code != 400 {
		t.Errorf("compilar com 1 deveria ser 400, veio %d", code)
	}
	if code, body := get("/api/fabrica/skills"); code != 200 || strings.TrimSpace(body) != "[]" {
		t.Errorf("skills vazio deveria ser []: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/skills/alternar", `{"id":"nada","ativa":true}`); code != 404 {
		t.Errorf("alternar skill inexistente deveria ser 404, veio %d", code)
	}
	if code, _ := post("/api/fabrica/skills/testar", `{"id":"nada"}`); code != 404 {
		t.Errorf("testar skill inexistente deveria ser 404, veio %d", code)
	}
	if code, body := get("/api/fabrica/conexoes"); code != 200 || !strings.Contains(body, "instalaAiId") {
		t.Errorf("conexoes: %d %s", code, body)
	}
	if code, body := get("/api/fabrica/youtube/status"); code != 200 ||
		!strings.Contains(body, "/api/fabrica/youtube/callback") ||
		strings.Contains(body, "clientSecret") {
		t.Errorf("youtube status: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/youtube/credenciais", `{"clientId":""}`); code != 400 {
		t.Errorf("credenciais vazias deveria ser 400, veio %d", code)
	}
	if code, body := get("/api/fabrica/youtube/conectar"); code != 400 || !strings.Contains(body, "Client ID") {
		t.Errorf("conectar sem credenciais: %d %s", code, body)
	}
	if code, body := get("/api/fabrica/youtube/callback?state=errado"); code != 200 ||
		!strings.Contains(body, "inválido") {
		t.Errorf("callback state errado: %d %s", code, body)
	}
	if code, _ := post("/api/fabrica/youtube/publicar", `{"id":"nada"}`); code != 400 {
		t.Errorf("publicar inexistente deveria ser 400, veio %d", code)
	}
	// path traversal no arquivo/pacote não escapa
	if code, _ := get("/api/fabrica/arquivo/x/..%2F..%2Fconfig.go"); code == 200 {
		t.Error("arquivo escapou da pasta do job")
	}
	if code, _ := get("/api/fabrica/pacote/inexistente"); code != 404 {
		t.Errorf("pacote inexistente deveria ser 404, veio %d", code)
	}
	// celular pareado sem token: 401 claro
	if code, _ := get("/api/remote/fabrica/status"); code != 401 {
		t.Errorf("remote fabrica sem parear deveria ser 401, veio %d", code)
	}
	// Modo Vídeo antigo continua registrado
	if code, _ := get("/api/v13/video/status"); code != 200 {
		t.Errorf("Modo Vídeo v13 quebrou: %d", code)
	}
}

func TestV15ImportarSkillViaHTTP(t *testing.T) {
	h := v15TestHandler(t)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("arquivos", "minha-skill/SKILL.md")
	_, _ = fw.Write([]byte(fabSkillExemplo))
	_ = mw.Close()
	req := httptest.NewRequest("POST", "/api/fabrica/skills/importar", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Curiosidade Animal") {
		t.Fatalf("importar via HTTP: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/fabrica/modos", nil))
	var modos []fabModo
	_ = json.Unmarshal(rec.Body.Bytes(), &modos)
	if len(modos) != 6 {
		t.Errorf("modos com skill importada = %d, esperava 6", len(modos))
	}
}

// Preto e branco de verdade: nenhum hex/rgb colorido (r=g=b sempre),
// nenhum hsl, nenhuma cor nomeada no CSS novo; JS não usa a cor do modo.
func TestV15CSSPretoEBranco(t *testing.T) {
	css, err := os.ReadFile(filepath.Join("web", "v15.css"))
	if err != nil {
		t.Fatal(err)
	}
	texto := string(css)
	hexRe := regexp.MustCompile(`#([0-9a-fA-F]{3,8})\b`)
	for _, m := range hexRe.FindAllStringSubmatch(texto, -1) {
		h := m[1]
		var r, g, b string
		switch len(h) {
		case 3, 4:
			r, g, b = h[0:1], h[1:2], h[2:3]
		case 6, 8:
			r, g, b = h[0:2], h[2:4], h[4:6]
		default:
			t.Errorf("hex estranho no v15.css: #%s", h)
			continue
		}
		if !strings.EqualFold(r, g) || !strings.EqualFold(g, b) {
			t.Errorf("cor vazando no v15.css: #%s (só cinza r=g=b)", h)
		}
	}
	rgbRe := regexp.MustCompile(`rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)
	for _, m := range rgbRe.FindAllStringSubmatch(texto, -1) {
		if m[1] != m[2] || m[2] != m[3] {
			t.Errorf("rgb colorido no v15.css: %s", m[0])
		}
	}
	if strings.Contains(texto, "hsl") {
		t.Error("hsl no v15.css (cor disfarçada)")
	}
	for _, nome := range []string{"red", "blue", "green", "yellow", "purple", "pink",
		"orange", "teal", "cyan", "magenta", "lime", "violet", "indigo"} {
		if regexp.MustCompile(`(?i)[:\s]` + nome + `\b`).MatchString(texto) {
			t.Errorf("cor nomeada %q no v15.css", nome)
		}
	}
	if strings.Contains(texto, "var(--accent") || strings.Contains(texto, "var(--ok") ||
		strings.Contains(texto, "var(--danger") {
		t.Error("v15.css usa variável que pode ser colorida em tema")
	}

	js, err := os.ReadFile(filepath.Join("web", "v15.js"))
	if err != nil {
		t.Fatal(err)
	}
	jsTexto := string(js)
	for _, m := range hexRe.FindAllStringSubmatch(jsTexto, -1) {
		h := m[1]
		if len(h) >= 6 && (!strings.EqualFold(h[0:2], h[2:4]) || !strings.EqualFold(h[2:4], h[4:6])) {
			t.Errorf("cor vazando no v15.js: #%s", h)
		}
	}
	if strings.Contains(jsTexto, ".cor") || strings.Contains(jsTexto, "m.cor") {
		t.Error("v15.js usa a cor do modo na interface (tem que ser preto e branco)")
	}
	for _, trecho := range []string{"/api/fabrica/modos", "/api/fabrica/fila",
		"/api/fabrica/skills/importar", "/api/fabrica/youtube/publicar",
		"/api/fabrica/painel", "Modo Vídeo (editar existente)", "fcV13.openVideo",
		"side-v15-fabrica", "Fábrica de Shorts"} {
		if !strings.Contains(jsTexto, trecho) {
			t.Errorf("v15.js sem %q", trecho)
		}
	}

	index, err := os.ReadFile(filepath.Join("web", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(index), `href="v15.css"`) ||
		!strings.Contains(string(index), `src="v15.js"`) {
		t.Error("index.html não registra v15.css/v15.js")
	}
	app, err := os.ReadFile(filepath.Join("web", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(app), `"/fabrica"`) ||
		!strings.Contains(string(app), "window.fcV15?.open()") {
		t.Error("app.js sem comando /fabrica")
	}
}

func TestV15AndroidFabricaLeve(t *testing.T) {
	manifest, err := os.ReadFile(filepath.Join("android", "app", "src", "main", "AndroidManifest.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(manifest), `android:versionCode="33"`) ||
		!strings.Contains(string(manifest), `android:versionName="0.9.14-beta"`) {
		t.Errorf("AndroidManifest sem 0.9.14-beta/code 33:\n%s", manifest)
	}
	apk, err := os.ReadFile(filepath.Join("android", "app", "src", "main", "assets", "www", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	texto := string(apk)
	for _, trecho := range []string{`data-tab="fabrica"`, `id="panel-fabrica"`,
		"/api/remote/fabrica/status", "renderizar é no PC pareado",
		"o celular não renderiza", "0.9.10-beta", "fc-pixel-tree"} {
		if !strings.Contains(texto, trecho) {
			t.Errorf("Android sem %q", trecho)
		}
	}
	// aba Fábrica sem cor nova: o bloco v0.9.10 não traz hex colorido
	inicio := strings.Index(texto, "v0.9.10: Fabrica de Shorts leve")
	fim := strings.Index(texto, "/* init v0.5.0 */")
	if inicio < 0 || fim < inicio {
		t.Fatal("bloco v0.9.10 não encontrado no Android")
	}
	bloco := texto[inicio:fim]
	hexRe := regexp.MustCompile(`#([0-9a-fA-F]{6})\b`)
	for _, m := range hexRe.FindAllStringSubmatch(bloco, -1) {
		h := m[1]
		if !strings.EqualFold(h[0:2], h[2:4]) || !strings.EqualFold(h[2:4], h[4:6]) {
			t.Errorf("cor vazando no bloco Fábrica do Android: #%s", h)
		}
	}
	// versionName do package.json do npm acompanha a v1.5
	pkg, err := os.ReadFile(filepath.Join("npm", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Version string `json:"version"`
	}
	if json.Unmarshal(pkg, &parsed) != nil || parsed.Version != "1.7.1-beta" {
		t.Errorf("npm/package.json versão = %q", parsed.Version)
	}
}
