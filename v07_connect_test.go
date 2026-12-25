package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func v07cServer(t *testing.T) (*server, http.Handler) {
	t.Helper()
	t.Setenv("FREECODE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	cfg := defaultConfig()
	cfg.ProjectDir = t.TempDir()
	s := &server{cfg: cfg, pending: map[string]chan bool{}, hub: map[chan AgentEvent]bool{}}
	mux := http.NewServeMux()
	registerConnectorRoutes(mux, s)
	registerDatabaseRoutes(mux, s)
	registerAppsRoutes(mux, s)
	return s, mux
}

func v07cDo(t *testing.T, h http.Handler, method, path, body string) (int, map[string]any, string) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out, rec.Body.String()
}

func v07cMock(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer notion-secret-123" {
			w.WriteHeader(401)
			return
		}
		fmt.Fprint(w, `{"results":[{"id":"pg1","object":"page","url":"https://notion.so/pg1","properties":{"title":{"type":"title","title":[{"plain_text":"Projeto X"}]}}}]}`)
	})
	mux.HandleFunc("/v1/pages", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":"pg2","url":"https://notion.so/pg2"}`)
	})
	mux.HandleFunc("/bot123:telegram-secret/getMe", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"ok":true,"result":{"username":"meubot","first_name":"Meu Bot"}}`)
	})
	mux.HandleFunc("/bot123:telegram-secret/sendMessage", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"ok":true,"result":{}}`)
	})
	mux.HandleFunc("/feed.xml", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>Notícias</title>`+
			`<item><title>Manchete um</title><link>https://exemplo.com/1</link></item>`+
			`<item><title>Manchete dois</title><link>https://exemplo.com/2</link></item></channel></rss>`)
	})
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"results":[{"name":"São Paulo","country":"Brasil","latitude":-23.55,"longitude":-46.63}]}`)
	})
	mux.HandleFunc("/forecast", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"current":{"temperature_2m":24.5,"relative_humidity_2m":60,"weather_code":1,"wind_speed_10m":10},`+
			`"daily":{"time":["2026-12-26"],"temperature_2m_max":[30],"temperature_2m_min":[20],"precipitation_probability_max":[10]}}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestV07ConnectorsFlow(t *testing.T) {
	s, h := v07cServer(t)
	mock := v07cMock(t)
	t.Setenv("FREECODE_CONNECTOR_BASE_NOTION", mock.URL)
	t.Setenv("FREECODE_CONNECTOR_BASE_TELEGRAM", mock.URL)
	t.Setenv("FREECODE_CONNECTOR_BASE_RSS", mock.URL+"/feed.xml")
	t.Setenv("FREECODE_CONNECTOR_BASE_CLIMA", mock.URL)

	if len(connectorCatalog) < 24 {
		t.Fatalf("catálogo com %d conectores, meta 24+", len(connectorCatalog))
	}
	seen := map[string]bool{}
	for _, def := range connectorCatalog {
		if seen[def.ID] || def.Name == "" || def.Category == "" || def.Desc == "" || len(def.HelpSteps) == 0 {
			t.Fatalf("conector incompleto/duplicado: %+v", def)
		}
		seen[def.ID] = true
		if def.CanRead && len(def.ReadActs) == 0 {
			t.Fatalf("%s canRead sem ação de leitura", def.ID)
		}
		if def.CanAct && len(def.ActActs) == 0 {
			t.Fatalf("%s canAct sem ação", def.ID)
		}
	}

	// conectar notion (health testado no mock), telegram, rss, clima
	code, out, _ := v07cDo(t, h, "POST", "/api/connectors/connect",
		`{"id":"notion","permission":"read","fields":{"token":"notion-secret-123"}}`)
	if code != 200 || out["health"] != "ok" {
		t.Fatalf("connect notion: %d %+v", code, out)
	}
	code, out, raw := v07cDo(t, h, "POST", "/api/connectors/connect",
		`{"id":"telegram","permission":"read","fields":{"token":"123:telegram-secret"}}`)
	if code != 200 || out["health"] != "ok" || strings.Contains(raw, "telegram-secret") {
		t.Fatalf("connect telegram: %d %s", code, raw)
	}
	for _, body := range []string{
		`{"id":"rss","permission":"read","fields":{"feedURL":"https://exemplo.com/feed.xml"}}`,
		`{"id":"clima","permission":"read","fields":{}}`,
	} {
		code, out, _ = v07cDo(t, h, "POST", "/api/connectors/connect", body)
		if code != 200 || out["health"] != "ok" {
			t.Fatalf("connect %s: %d %+v", body, code, out)
		}
	}

	// catálogo+estado sem segredo
	code, out, raw = v07cDo(t, h, "GET", "/api/connectors", "")
	if code != 200 || strings.Contains(raw, "notion-secret") || strings.Contains(raw, "telegram-secret") {
		t.Fatalf("GET /api/connectors vazou segredo: %d %s", code, raw)
	}
	if int(out["count"].(float64)) < 24 {
		t.Fatalf("count=%v", out["count"])
	}
	// store 0600
	info, err := os.Stat(filepath.Join(homeDir(), "connectors.json"))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("connectors.json perm=%v err=%v", info.Mode(), err)
	}

	env := &toolEnv{cfg: s.cfg, approve: func(ApprovalRequest) bool { return true }, project: s.cfg.ProjectDir}
	if got := runConnectorTool("connector_read", map[string]any{
		"connector": "notion", "action": "search", "args": map[string]any{"query": "projeto"}}, env); !strings.Contains(got, "Projeto X") {
		t.Fatalf("notion search: %q", got)
	}
	if got := runConnectorTool("connector_read", map[string]any{
		"connector": "rss", "action": "fetch_feed"}, env); !strings.Contains(got, "Manchete um") {
		t.Fatalf("rss: %q", got)
	}
	if got := runConnectorTool("connector_read", map[string]any{
		"connector": "clima", "action": "forecast", "args": map[string]any{"city": "São Paulo"}}, env); !strings.Contains(got, "24.5") {
		t.Fatalf("clima: %q", got)
	}
	if got := runConnectorTool("connector_list", nil, env); !strings.Contains(got, "Notion") || strings.Contains(got, "secret") {
		t.Fatalf("connector_list: %q", got)
	}

	// agir sem permissão act: negado mesmo com aprovação
	if got := runConnectorTool("connector_act", map[string]any{
		"connector": "notion", "action": "create_page",
		"args": map[string]any{"parentId": "pg1", "title": "Nova"}}, env); !strings.Contains(got, "só leitura") {
		t.Fatalf("act sem permissão devia negar: %q", got)
	}
	// leitura via connector_act e ação via connector_read: negados
	if got := runConnectorTool("connector_read", map[string]any{
		"connector": "telegram", "action": "send_message",
		"args": map[string]any{"chatId": "1", "text": "oi"}}, env); !strings.Contains(got, "connector_act") {
		t.Fatalf("send via read devia negar: %q", got)
	}
	// permissão act + aprovação negada: não executa
	v07cDo(t, h, "POST", "/api/connectors/permission", `{"id":"telegram","permission":"act"}`)
	denyEnv := &toolEnv{cfg: s.cfg, approve: func(ApprovalRequest) bool { return false }, project: s.cfg.ProjectDir}
	if got := runConnectorTool("connector_act", map[string]any{
		"connector": "telegram", "action": "send_message",
		"args": map[string]any{"chatId": "1", "text": "oi"}}, denyEnv); !strings.Contains(got, "negou") {
		t.Fatalf("act sem aprovação devia negar: %q", got)
	}
	// permissão act + aprovação: executa no mock
	var gotKind string
	okEnv := &toolEnv{cfg: s.cfg, project: s.cfg.ProjectDir,
		approve: func(req ApprovalRequest) bool { gotKind = req.Kind; return true }}
	if got := runConnectorTool("connector_act", map[string]any{
		"connector": "telegram", "action": "send_message",
		"args": map[string]any{"chatId": "1", "text": "oi"}}, okEnv); !strings.Contains(got, "enviada") {
		t.Fatalf("telegram send: %q", got)
	}
	if gotKind != "connector" {
		t.Fatalf("kind da aprovação = %q", gotKind)
	}
	// não conectado
	if got := runConnectorTool("connector_read", map[string]any{
		"connector": "slack", "action": "list_channels"}, env); !strings.Contains(got, "não está conectado") {
		t.Fatalf("slack desconectado: %q", got)
	}
	// test-action só leitura
	code, out, _ = v07cDo(t, h, "POST", "/api/connectors/test-action",
		`{"id":"telegram","action":"get_me"}`)
	if code != 200 || out["ok"] != true || !strings.Contains(fmt.Sprint(out["result"]), "@meubot") {
		t.Fatalf("test-action get_me: %d %+v", code, out)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/connectors/test-action",
		`{"id":"telegram","action":"send_message","args":{"chatId":"1","text":"oi"}}`)
	if out["ok"] == true {
		t.Fatalf("test-action não devia agir: %+v", out)
	}
	// check mantém health ok
	code, out, _ = v07cDo(t, h, "POST", "/api/connectors/check", `{"id":"notion"}`)
	if code != 200 || out["health"] != "ok" {
		t.Fatalf("check notion: %+v", out)
	}
	// token errado: health=error, nunca ok fingido
	code, out, _ = v07cDo(t, h, "POST", "/api/connectors/connect",
		`{"id":"notion","permission":"read","fields":{"token":"errado-999"}}`)
	if out["health"] != "error" || out["ok"] == true {
		t.Fatalf("token errado devia dar health=error: %+v", out)
	}
	// desconectar apaga o segredo do arquivo
	v07cDo(t, h, "POST", "/api/connectors/disconnect", `{"id":"telegram"}`)
	data, _ := os.ReadFile(filepath.Join(homeDir(), "connectors.json"))
	if strings.Contains(string(data), "telegram-secret") {
		t.Fatal("segredo do telegram continuou no arquivo após desconectar")
	}
}

func TestV07DatabaseEmbedded(t *testing.T) {
	s, h := v07cServer(t)
	proj := s.cfg.ProjectDir
	jsonPath := filepath.Join(proj, "dados.json")
	if err := os.WriteFile(jsonPath, []byte(
		`[{"nome":"Ana","idade":30},{"nome":"Beto","idade":25},{"nome":"Cida","idade":40}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := v07cDo(t, h, "GET", "/api/db/state", "")
	if code != 200 || out["engineNote"] == "" {
		t.Fatalf("db state: %+v", out)
	}
	if !strings.Contains(fmt.Sprint(out["files"]), "dados.json") {
		t.Fatalf("arquivo json não detectado: %+v", out["files"])
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/db/tables", `{"path":"dados.json"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["tables"]), "dados") {
		t.Fatalf("tables: %+v", out)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/db/rows",
		`{"path":"dados.json","table":"dados","page":0,"pageSize":2,"sort":"idade","dir":"desc"}`)
	rows, _ := out["rows"].([]any)
	if code != 200 || len(rows) != 2 || out["total"].(float64) != 3 ||
		!strings.Contains(fmt.Sprint(rows[0]), "Cida") {
		t.Fatalf("rows paginado/ordenado: %+v", out)
	}
	// query leitura
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"dados.json","sql":"SELECT nome FROM dados WHERE idade > 26 ORDER BY idade"}`)
	if code != 200 || len(out["rows"].([]any)) != 2 {
		t.Fatalf("query select: %+v", out)
	}
	// escrita sem confirm: bloqueada
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"dados.json","sql":"INSERT INTO dados (nome, idade) VALUES ('Duda', 22)"}`)
	if out["needsConfirm"] != true {
		t.Fatalf("escrita sem confirm devia bloquear: %+v", out)
	}
	// escrita com confirm + aprovação mock
	v07ApprovalHook = func(ApprovalRequest) bool { return true }
	defer func() { v07ApprovalHook = nil }()
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"dados.json","confirm":true,"sql":"INSERT INTO dados (nome, idade) VALUES ('Duda', 22)"}`)
	if code != 200 || out["ok"] != true {
		t.Fatalf("insert confirmado: %+v", out)
	}
	// export csv/json
	code, out, _ = v07cDo(t, h, "POST", "/api/db/export",
		`{"path":"dados.json","table":"dados","format":"csv"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["content"]), "Duda") {
		t.Fatalf("export csv: %+v", out)
	}
	// import com aprovação
	code, out, _ = v07cDo(t, h, "POST", "/api/db/import",
		`{"path":"dados.json","table":"dados","format":"csv","content":"nome,idade\nEnzo,19\n"}`)
	if code != 200 || out["imported"].(float64) != 1 {
		t.Fatalf("import: %+v", out)
	}
	// schema sem dados
	code, out, _ = v07cDo(t, h, "POST", "/api/db/schema", `{"path":"dados.json"}`)
	schema := fmt.Sprint(out["schema"])
	if code != 200 || !strings.Contains(schema, "nome") || strings.Contains(schema, "Ana") {
		t.Fatalf("schema vazou dado ou faltou coluna: %q", schema)
	}
	// ai-sql sem provedor explícito: esquema + prompt, declarado
	code, out, _ = v07cDo(t, h, "POST", "/api/db/ai-sql",
		`{"path":"dados.json","question":"quem tem mais de 30 anos?"}`)
	if code != 200 || out["prompt"] == "" || out["note"] == "" {
		t.Fatalf("ai-sql: %+v", out)
	}
	// backup
	code, out, _ = v07cDo(t, h, "POST", "/api/db/backup", `{"path":"dados.json"}`)
	if code != 200 {
		t.Fatalf("backup: %+v", out)
	}
	if _, err := os.Stat(fmt.Sprint(out["backupPath"])); err != nil {
		t.Fatalf("backup não existe: %v", err)
	}
	// CSV como banco
	if err := os.WriteFile(filepath.Join(proj, "vendas.csv"),
		[]byte("produto,preco\nMouse,50\nTeclado,120\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"vendas.csv","sql":"SELECT produto FROM vendas WHERE preco > 100"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["rows"]), "Teclado") {
		t.Fatalf("csv query: %+v", out)
	}
}

func TestV07DatabaseSQLiteCLI(t *testing.T) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		t.Skip("sqlite3 não disponível neste ambiente (motor JSON/CSV já testado)")
	}
	s, h := v07cServer(t)
	dbPath := filepath.Join(s.cfg.ProjectDir, "app.db")
	cmd := exec.Command("sqlite3", dbPath,
		"CREATE TABLE usuarios (id INTEGER PRIMARY KEY, nome TEXT);"+
			"INSERT INTO usuarios (nome) VALUES ('Ana'),('Beto');")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("criar sqlite: %v %s", err, out)
	}
	code, out, _ := v07cDo(t, h, "POST", "/api/db/tables", `{"path":"app.db"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["tables"]), "usuarios") {
		t.Fatalf("sqlite tables: %+v", out)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"app.db","sql":"SELECT nome FROM usuarios ORDER BY id"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["rows"]), "Ana") {
		t.Fatalf("sqlite query: %+v", out)
	}
	// DELETE sem confirm bloqueado; com confirm+aprovação executa
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"app.db","sql":"DELETE FROM usuarios WHERE nome='Beto'"}`)
	if out["needsConfirm"] != true {
		t.Fatalf("delete sem confirm: %+v", out)
	}
	v07ApprovalHook = func(ApprovalRequest) bool { return true }
	defer func() { v07ApprovalHook = nil }()
	code, out, _ = v07cDo(t, h, "POST", "/api/db/query",
		`{"path":"app.db","confirm":true,"sql":"DELETE FROM usuarios WHERE nome='Beto'"}`)
	if code != 200 || out["ok"] != true {
		t.Fatalf("delete confirmado: %+v", out)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/db/rows", `{"path":"app.db","table":"usuarios"}`)
	if code != 200 || out["total"].(float64) != 1 {
		t.Fatalf("rows após delete: %+v", out)
	}
}

func TestV07AppsConvert(t *testing.T) {
	_, h := v07cServer(t)
	// json -> csv -> json
	code, out, _ := v07cDo(t, h, "POST", "/api/apps/convert",
		`{"kind":"json-csv","content":"[{\"nome\":\"Ana\",\"idade\":30}]"}`)
	if code != 200 || !strings.Contains(fmt.Sprint(out["result"]), "Ana") {
		t.Fatalf("json-csv: %+v", out)
	}
	csvBody, _ := json.Marshal(map[string]any{"kind": "csv-json", "content": out["result"]})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", string(csvBody))
	if code != 200 || !strings.Contains(fmt.Sprint(out["result"]), "Ana") {
		t.Fatalf("csv-json: %+v", out)
	}
	// QR gera PNG válido com finder nos cantos
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert",
		`{"kind":"qr","content":"https://exemplo.com/ola","options":{"scale":4}}`)
	if code != 200 {
		t.Fatalf("qr: %+v", out)
	}
	pngData, err := base64.StdEncoding.DecodeString(fmt.Sprint(out["contentBase64"]))
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		t.Fatalf("QR não é PNG válido: %v", err)
	}
	// módulo (0,0) do QR é escuro (finder), com quiet zone de 4 módulos, escala 4
	r, g, b, _ := img.At(4*4+2, 4*4+2).RGBA()
	if r > 0x8000 || g > 0x8000 || b > 0x8000 {
		t.Fatal("canto do finder do QR devia ser escuro")
	}
	r, _, _, _ = img.At(2, 2).RGBA()
	if r < 0x8000 {
		t.Fatal("quiet zone do QR devia ser clara")
	}
	// QR longo demais: erro claro
	longBody, _ := json.Marshal(map[string]any{"kind": "qr", "content": strings.Repeat("a", 300)})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", string(longBody))
	if code == 200 {
		t.Fatalf("QR gigante devia falhar: %+v", out)
	}
	// zip roundtrip
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert",
		`{"kind":"zip","options":{"files":{"a.txt":"conteúdo A","pasta/b.txt":"conteúdo B"}}}`)
	if code != 200 {
		t.Fatalf("zip: %+v", out)
	}
	unzipBody, _ := json.Marshal(map[string]any{"kind": "unzip",
		"content": out["contentBase64"], "options": map[string]any{"encoding": "base64"}})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", string(unzipBody))
	if code != 200 || !strings.Contains(fmt.Sprint(out["files"]), "a.txt") {
		t.Fatalf("unzip: %+v", out)
	}
	contents, _ := out["contentsBase64"].(map[string]any)
	decoded, _ := base64.StdEncoding.DecodeString(fmt.Sprint(contents["pasta/b.txt"]))
	if string(decoded) != "conteúdo B" {
		t.Fatalf("conteúdo do zip: %q", decoded)
	}
	// base64 + hash + pdf-text simples
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", `{"kind":"base64","content":"olá"}`)
	enc := fmt.Sprint(out["result"])
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert",
		`{"kind":"base64","content":"`+enc+`","options":{"mode":"decode"}}`)
	if code != 200 || out["result"] != "olá" {
		t.Fatalf("base64 roundtrip: %+v", out)
	}
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", `{"kind":"hash","content":"abc"}`)
	if out["sha256"] != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("hash: %+v", out)
	}
	pdf := "%PDF-1.4\n1 0 obj<</Length 44>>stream\nBT /F1 24 Tf (Ola PDF) Tj ET\nendstream\nendobj\n%%EOF"
	pdfBody, _ := json.Marshal(map[string]any{"kind": "pdf-text",
		"content": base64.StdEncoding.EncodeToString([]byte(pdf)),
		"options": map[string]any{"encoding": "base64"}})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/convert", string(pdfBody))
	if code != 200 || !strings.Contains(fmt.Sprint(out["result"]), "Ola PDF") {
		t.Fatalf("pdf-text: %+v", out)
	}
	// monitor responde
	code, out, _ = v07cDo(t, h, "GET", "/api/apps/monitor", "")
	if code != 200 || out["os"] == "" || out["cpus"] == nil {
		t.Fatalf("monitor: %+v", out)
	}
	// correio sem conector: declarado
	code, out, _ = v07cDo(t, h, "GET", "/api/apps/mail/inbox", "")
	if out["connected"] != false {
		t.Fatalf("mail sem conector: %+v", out)
	}
	// ssh: salvar servidor (sem senha) e listar
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/ssh/servers",
		`{"name":"VPS","host":"203.0.113.10","user":"root","port":22}`)
	if code != 200 || out["ok"] != true {
		t.Fatalf("ssh add: %+v", out)
	}
	code, out, _ = v07cDo(t, h, "GET", "/api/apps/ssh/servers", "")
	if code != 200 || !strings.Contains(fmt.Sprint(out["servers"]), "VPS") {
		t.Fatalf("ssh list: %+v", out)
	}
}

func TestV07Transfer(t *testing.T) {
	_, h := v07cServer(t)
	code, out, _ := v07cDo(t, h, "POST", "/api/apps/transfer/start", `{}`)
	if code != 200 || fmt.Sprint(out["code"]) == "" {
		t.Fatalf("transfer start: %+v", out)
	}
	pairCode := fmt.Sprint(out["code"])
	pushBody, _ := json.Marshal(map[string]any{"code": pairCode, "text": "segredo da caixa", "name": "nota"})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/transfer/push", string(pushBody))
	if code != 200 || out["items"].(float64) != 1 {
		t.Fatalf("transfer push: %+v", out)
	}
	fileBody, _ := json.Marshal(map[string]any{"code": pairCode, "name": "a.txt",
		"fileBase64": base64.StdEncoding.EncodeToString([]byte("arquivo"))})
	code, out, _ = v07cDo(t, h, "POST", "/api/apps/transfer/push", string(fileBody))
	if code != 200 || out["items"].(float64) != 2 {
		t.Fatalf("transfer push arquivo: %+v", out)
	}
	pullBody, _ := json.Marshal(map[string]any{"code": pairCode})
	code, out, raw := v07cDo(t, h, "POST", "/api/apps/transfer/pull", string(pullBody))
	if code != 200 || !strings.Contains(raw, "segredo da caixa") {
		t.Fatalf("transfer pull: %s", raw)
	}
	code, _, _ = v07cDo(t, h, "POST", "/api/apps/transfer/pull", `{"code":"XXXXXX"}`)
	if code != 404 {
		t.Fatalf("código errado devia dar 404, deu %d", code)
	}
}

// QR: valida a matemática Reed-Solomon (síndrome zero) e o formato.
func TestV07QRMath(t *testing.T) {
	if got := qrFormatBits(0); got != 0b101010000010010 {
		t.Fatalf("format bits M/máscara0 = %015b, esperado 101010000010010", got)
	}
	data := []byte("HELLO WORLD")
	ec := qrRSEncode(data, 10)
	full := append(append([]byte{}, data...), ec...)
	// polinômio data+ec avaliado em α^i (i=0..9) tem que dar zero
	for i := 0; i < 10; i++ {
		var acc byte
		for _, c := range full {
			acc = qrGFMul(acc, qrGFExp[i]) ^ c
		}
		if acc != 0 {
			t.Fatalf("síndrome RS não-zero em α^%d: %d", i, acc)
		}
	}
	mod, version, err := appQRMatrix("https://exemplo.com/" + strings.Repeat("x", 100))
	if err != nil || version < 5 || len(mod) != 17+4*version {
		t.Fatalf("QR grande: version=%d err=%v", version, err)
	}
}
