package main

/* Banco de dados (v0.7) — decisão de engine, honesta:

   - SQLite REAL: pelo CLI `sqlite3` do sistema quando ele existe
     (Linux/macOS costumam ter; no Windows geralmente NÃO vem — aí o
     painel declara isso e o usuário pode instalar o sqlite3 e deixar no
     PATH). Não vendorizamos binário nem baixamos nada, e um leitor do
     formato de arquivo SQLite do zero seria pesado e arriscado.
   - Motor embutido JSON/CSV ("banco do projeto"): sempre disponível, sem
     dependência. Arquivo .json (lista de objetos = 1 tabela; objeto de
     listas = várias) e .csv (cabeçalho = colunas) viram tabelas
     editáveis pelo painel e por SQL simples (SELECT/INSERT — subconjunto
     declarado, não é SQL completo).
   - Postgres/MySQL: pelo CLI psql/mysql quando existe, com a string de
     conexão que o usuário colar no campo path (postgres://… / mysql://…).
     Sem CLI, declarado como indisponível nesta fase.

   Segurança: só arquivo de banco existente (extensão conferida); escrita
   via SQL exige confirm=true (UI mostra o SQL antes) E aprovação;
   importação exige aprovação; linhas sempre limitadas. O esquema
   (/api/db/schema) nunca leva dados — é o que a IA usa pra gerar SQL. */

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

/*
Aprovação compartilhada das frentes v0.7 (banco/apps): cartão na UI via

	broadcast; o hook existe pros testes não travarem esperando clique.
*/
var v07ApprovalHook Approver

func v07Approve(s *server, req ApprovalRequest) bool {
	if v07ApprovalHook != nil {
		return v07ApprovalHook(req)
	}
	if s == nil {
		return false
	}
	return s.approver(s.broadcast)(req)
}

type dbFileInfo struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Kind string `json:"kind"` // sqlite | json | csv
	Size int64  `json:"size"`
}

func dbKindOf(path string) string {
	if strings.HasPrefix(path, "postgres://") || strings.HasPrefix(path, "postgresql://") {
		return "postgres"
	}
	if strings.HasPrefix(path, "mysql://") {
		return "mysql"
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".db", ".sqlite", ".sqlite3":
		return "sqlite"
	case ".json":
		return "json"
	case ".csv":
		return "csv"
	}
	return ""
}

func dbScanFiles(project string) []dbFileInfo {
	var out []dbFileInfo
	if project == "" {
		return out
	}
	skip := map[string]bool{"node_modules": true, ".git": true, "dist": true, "vendor": true, ".freecode": true}
	_ = filepath.WalkDir(project, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(project, path)
		if d.IsDir() {
			if skip[d.Name()] || strings.Count(rel, string(filepath.Separator)) > 4 {
				return filepath.SkipDir
			}
			return nil
		}
		kind := dbKindOf(path)
		if kind == "sqlite" || kind == "csv" || (kind == "json" && dbLooksLikeDataJSON(path)) {
			info, _ := d.Info()
			size := int64(0)
			if info != nil {
				size = info.Size()
			}
			out = append(out, dbFileInfo{Path: path, Name: d.Name(), Kind: kind, Size: size})
		}
		if len(out) >= 100 {
			return filepath.SkipAll
		}
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// dbLooksLikeDataJSON evita listar package.json/config: só JSON que é
// lista de objetos ou objeto de listas de objetos.
func dbLooksLikeDataJSON(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil || len(data) > 8<<20 {
		return false
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return false
	}
	if trimmed[0] == '[' {
		var arr []map[string]any
		return json.Unmarshal(data, &arr) == nil && len(arr) > 0
	}
	if trimmed[0] == '{' {
		var obj map[string][]map[string]any
		if json.Unmarshal(data, &obj) != nil {
			return false
		}
		for _, v := range obj {
			if len(v) > 0 {
				return true
			}
		}
	}
	return false
}

func dbEngines() []map[string]any {
	_, sqliteErr := exec.LookPath("sqlite3")
	_, psqlErr := exec.LookPath("psql")
	_, mysqlErr := exec.LookPath("mysql")
	return []map[string]any{
		{"id": "sqlite", "name": "SQLite (CLI sqlite3)", "available": sqliteErr == nil,
			"note": map[bool]string{true: "sqlite3 encontrado no sistema", false: "sqlite3 não encontrado: instale e deixe no PATH (no Windows ele não vem de fábrica)"}[sqliteErr == nil]},
		{"id": "json-csv", "name": "Banco do projeto (JSON/CSV embutido)", "available": true,
			"note": "sempre disponível, sem instalar nada; SQL simples (SELECT/INSERT)"},
		{"id": "postgres", "name": "Postgres (CLI psql)", "available": psqlErr == nil,
			"note": map[bool]string{true: "cole postgres://usuario:senha@host:5432/banco no caminho", false: "psql não encontrado neste computador"}[psqlErr == nil]},
		{"id": "mysql", "name": "MySQL (CLI mysql)", "available": mysqlErr == nil,
			"note": map[bool]string{true: "cole mysql://usuario:senha@host:3306/banco no caminho", false: "mysql não encontrado neste computador"}[mysqlErr == nil]},
	}
}

const dbEngineNote = "SQLite usa o CLI sqlite3 do sistema (se não existir, instale e deixe no PATH — no Windows ele não vem de fábrica). " +
	"JSON/CSV têm motor embutido sempre disponível (SQL simples). Postgres/MySQL usam psql/mysql quando existem. " +
	"Não baixamos nem embutimos binário de banco."

// dbResolvePath: relativo = dentro do projeto; absoluto = escolha explícita
// da UI, mas só arquivo de banco existente fora da pasta de config.
func dbResolvePath(cfg *Config, path string) (string, string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", "", fmt.Errorf("informe o caminho do banco")
	}
	kind := dbKindOf(path)
	if kind == "postgres" || kind == "mysql" {
		return path, kind, nil
	}
	if kind == "" {
		return "", "", fmt.Errorf("extensão não suportada: use .db/.sqlite/.sqlite3, .json ou .csv (ou postgres://… / mysql://…)")
	}
	abs := path
	if !filepath.IsAbs(abs) {
		project := ""
		if cfg != nil {
			project = cfg.projectDir()
		}
		abs = filepath.Join(project, path)
	}
	abs = filepath.Clean(abs)
	if strings.HasPrefix(abs, filepath.Clean(homeDir())+string(filepath.Separator)) {
		return "", "", fmt.Errorf("arquivos da pasta de configuração do FreeCode não são banco do projeto")
	}
	info, err := os.Stat(abs)
	if err != nil || info.IsDir() {
		return "", "", fmt.Errorf("arquivo de banco não encontrado: %s", abs)
	}
	return abs, kind, nil
}

type dbTable struct {
	Name    string  `json:"name"`
	Columns []dbCol `json:"columns,omitempty"`
	Rows    int     `json:"rows,omitempty"`
	SQL     string  `json:"sql,omitempty"`
}
type dbCol struct {
	Name string `json:"name"`
	Type string `json:"type,omitempty"`
}

type dbResult struct {
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
	Total   int      `json:"total,omitempty"`
}

/* --- SQLite via CLI --- */

func dbSQLiteRun(path, sql string, readonly bool) (string, error) {
	if _, err := exec.LookPath("sqlite3"); err != nil {
		return "", fmt.Errorf("sqlite3 não encontrado neste computador: instale o SQLite e deixe o comando sqlite3 no PATH (no Windows ele não vem de fábrica). Enquanto isso, JSON/CSV funcionam no motor embutido")
	}
	args := []string{"-json", "-nullvalue", "null"}
	if readonly {
		args = append(args, "-readonly")
	}
	args = append(args, path, sql)
	out, err := connRunCmd(30*time.Second, "sqlite3", args...)
	if err != nil {
		return "", fmt.Errorf("sqlite3 recusou: %s", studioTruncate(strings.TrimSpace(out), 400))
	}
	return out, nil
}

// dbParseOrderedJSONRows lê a saída -json do sqlite3 preservando a ordem
// das colunas (mapa do Go perderia).
func dbParseOrderedJSONRows(out string) (*dbResult, error) {
	dec := json.NewDecoder(strings.NewReader(out))
	res := &dbResult{Columns: []string{}, Rows: [][]any{}}
	t, err := dec.Token()
	if err != nil {
		if strings.TrimSpace(out) == "" {
			return res, nil
		}
		return nil, fmt.Errorf("resposta inesperada do sqlite3")
	}
	if d, ok := t.(json.Delim); !ok || d != '[' {
		return res, nil
	}
	for dec.More() {
		if _, err := dec.Token(); err != nil { // {
			break
		}
		rowMap := map[string]any{}
		var keys []string
		for dec.More() {
			kt, _ := dec.Token()
			key, _ := kt.(string)
			var val any
			if err := dec.Decode(&val); err != nil {
				break
			}
			rowMap[key] = val
			keys = append(keys, key)
		}
		_, _ = dec.Token() // }
		if len(res.Columns) == 0 {
			res.Columns = keys
		}
		row := make([]any, len(res.Columns))
		for i, c := range res.Columns {
			row[i] = rowMap[c]
		}
		res.Rows = append(res.Rows, row)
	}
	res.Total = len(res.Rows)
	return res, nil
}

func dbQuoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func dbSQLiteTables(path string) ([]dbTable, error) {
	out, err := dbSQLiteRun(path, "SELECT name, sql FROM sqlite_master WHERE type IN ('table','view') AND name NOT LIKE 'sqlite_%' ORDER BY name", true)
	if err != nil {
		return nil, err
	}
	res, err := dbParseOrderedJSONRows(out)
	if err != nil {
		return nil, err
	}
	var tables []dbTable
	for _, row := range res.Rows {
		name := fmt.Sprint(row[0])
		t := dbTable{Name: name}
		if len(row) > 1 && row[1] != nil {
			t.SQL = fmt.Sprint(row[1])
		}
		cols, _ := dbSQLiteColumns(path, name)
		t.Columns = cols
		if cnt, err := dbSQLiteRun(path, "SELECT COUNT(*) AS n FROM "+dbQuoteIdent(name), true); err == nil {
			if cr, err := dbParseOrderedJSONRows(cnt); err == nil && len(cr.Rows) > 0 {
				if n, ok := cr.Rows[0][0].(float64); ok {
					t.Rows = int(n)
				}
			}
		}
		tables = append(tables, t)
	}
	return tables, nil
}

func dbSQLiteColumns(path, table string) ([]dbCol, error) {
	out, err := dbSQLiteRun(path, "PRAGMA table_info("+dbQuoteIdent(table)+")", true)
	if err != nil {
		return nil, err
	}
	res, err := dbParseOrderedJSONRows(out)
	if err != nil {
		return nil, err
	}
	nameIdx, typeIdx := 1, 2
	for i, c := range res.Columns {
		if c == "name" {
			nameIdx = i
		}
		if c == "type" {
			typeIdx = i
		}
	}
	var cols []dbCol
	for _, row := range res.Rows {
		col := dbCol{Name: fmt.Sprint(row[nameIdx])}
		if typeIdx < len(row) && row[typeIdx] != nil {
			col.Type = fmt.Sprint(row[typeIdx])
		}
		cols = append(cols, col)
	}
	return cols, nil
}

/* --- Motor JSON/CSV embutido --- */

type dbEmbedded struct {
	Tables map[string][]map[string]any
	Order  []string
	Single bool // .json lista ou .csv: uma tabela só
}

func dbLoadEmbedded(path, kind string) (*dbEmbedded, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("não consegui ler o arquivo")
	}
	emb := &dbEmbedded{Tables: map[string][]map[string]any{}}
	base := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	if kind == "csv" {
		rows, err := dbParseCSV(string(data))
		if err != nil {
			return nil, err
		}
		emb.Tables[base] = rows
		emb.Order = []string{base}
		emb.Single = true
		return emb, nil
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '[' {
		var arr []map[string]any
		if json.Unmarshal(data, &arr) != nil {
			return nil, fmt.Errorf("JSON precisa ser lista de objetos ou objeto de listas de objetos")
		}
		emb.Tables[base] = arr
		emb.Order = []string{base}
		emb.Single = true
		return emb, nil
	}
	var obj map[string][]map[string]any
	if json.Unmarshal(data, &obj) != nil {
		return nil, fmt.Errorf("JSON precisa ser lista de objetos ou objeto de listas de objetos")
	}
	for name := range obj {
		emb.Order = append(emb.Order, name)
	}
	sort.Strings(emb.Order)
	emb.Tables = obj
	return emb, nil
}

func dbSaveEmbedded(path, kind string, emb *dbEmbedded) error {
	if kind == "csv" {
		name := emb.Order[0]
		cols := dbEmbeddedColumns(emb.Tables[name])
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write(cols)
		for _, row := range emb.Tables[name] {
			rec := make([]string, len(cols))
			for i, c := range cols {
				rec[i] = dbCellString(row[c])
			}
			_ = w.Write(rec)
		}
		w.Flush()
		return os.WriteFile(path, buf.Bytes(), 0o644)
	}
	var data []byte
	var err error
	if emb.Single {
		data, err = json.MarshalIndent(emb.Tables[emb.Order[0]], "", "  ")
	} else {
		data, err = json.MarshalIndent(emb.Tables, "", "  ")
	}
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func dbEmbeddedColumns(rows []map[string]any) []string {
	seen := map[string]bool{}
	var cols []string
	for _, row := range rows {
		keys := make([]string, 0, len(row))
		for k := range row {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !seen[k] {
				seen[k] = true
				cols = append(cols, k)
			}
		}
	}
	return cols
}

func dbCellString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(t)
	default:
		b, _ := json.Marshal(t)
		return string(b)
	}
}

func dbParseCSV(content string) ([]map[string]any, error) {
	r := csv.NewReader(strings.NewReader(content))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV inválido: %s", studioTruncate(err.Error(), 200))
	}
	if len(records) == 0 {
		return []map[string]any{}, nil
	}
	header := records[0]
	var rows []map[string]any
	for _, rec := range records[1:] {
		row := map[string]any{}
		for i, col := range header {
			if i < len(rec) {
				row[col] = dbCoerce(rec[i])
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func dbCoerce(s string) any {
	if n, err := strconv.ParseFloat(s, 64); err == nil && s != "" {
		return n
	}
	if s == "true" {
		return true
	}
	if s == "false" {
		return false
	}
	return s
}

func dbEmbeddedTables(emb *dbEmbedded) []dbTable {
	var tables []dbTable
	for _, name := range emb.Order {
		rows := emb.Tables[name]
		var cols []dbCol
		for _, c := range dbEmbeddedColumns(rows) {
			cols = append(cols, dbCol{Name: c})
		}
		tables = append(tables, dbTable{Name: name, Columns: cols, Rows: len(rows)})
	}
	return tables
}

/* SQL simples do motor embutido:
   SELECT *|col,col FROM tabela [WHERE col =|!=|>|<|>=|<= valor|LIKE '%x%']
          [ORDER BY col [DESC]] [LIMIT n]
   INSERT INTO tabela (col,...) VALUES (valor,...)                        */

var (
	dbSelectRe = regexp.MustCompile(`(?is)^\s*SELECT\s+(.+?)\s+FROM\s+["\x60]?([\w-]+)["\x60]?(?:\s+WHERE\s+["\x60]?([\w-]+)["\x60]?\s*(=|!=|<>|>=|<=|>|<|LIKE)\s*('(?:[^']|'')*'|[\w.\-]+))?(?:\s+ORDER\s+BY\s+["\x60]?([\w-]+)["\x60]?(?:\s+(ASC|DESC))?)?(?:\s+LIMIT\s+(\d+))?\s*;?\s*$`)
	dbInsertRe = regexp.MustCompile(`(?is)^\s*INSERT\s+INTO\s+["\x60]?([\w-]+)["\x60]?\s*\(([^)]+)\)\s*VALUES\s*\((.+)\)\s*;?\s*$`)
)

func dbSQLValue(raw string) any {
	raw = strings.TrimSpace(raw)
	if strings.HasPrefix(raw, "'") && strings.HasSuffix(raw, "'") && len(raw) >= 2 {
		return strings.ReplaceAll(raw[1:len(raw)-1], "''", "'")
	}
	if strings.EqualFold(raw, "null") {
		return nil
	}
	return dbCoerce(raw)
}

func dbCompare(cell any, op string, val any) bool {
	cs, vs := dbCellString(cell), dbCellString(val)
	cn, cerr := strconv.ParseFloat(cs, 64)
	vn, verr := strconv.ParseFloat(vs, 64)
	numeric := cerr == nil && verr == nil && cs != "" && vs != ""
	switch strings.ToUpper(op) {
	case "=":
		if numeric {
			return cn == vn
		}
		return cs == vs
	case "!=", "<>":
		if numeric {
			return cn != vn
		}
		return cs != vs
	case ">":
		if numeric {
			return cn > vn
		}
		return cs > vs
	case "<":
		if numeric {
			return cn < vn
		}
		return cs < vs
	case ">=":
		if numeric {
			return cn >= vn
		}
		return cs >= vs
	case "<=":
		if numeric {
			return cn <= vn
		}
		return cs <= vs
	case "LIKE":
		pat := strings.Trim(vs, "%")
		return strings.Contains(strings.ToLower(cs), strings.ToLower(pat))
	}
	return false
}

func dbEmbeddedQuery(emb *dbEmbedded, sql string) (*dbResult, bool, error) {
	if m := dbSelectRe.FindStringSubmatch(sql); m != nil {
		colsPart, table, whereCol, op, whereVal, orderCol, dir, limitStr := m[1], m[2], m[3], m[4], m[5], m[6], m[7], m[8]
		rows, ok := emb.Tables[table]
		if !ok {
			return nil, false, fmt.Errorf("tabela %q não existe neste arquivo (tabelas: %s)", table, strings.Join(emb.Order, ", "))
		}
		filtered := rows
		if whereCol != "" {
			val := dbSQLValue(whereVal)
			filtered = nil
			for _, row := range rows {
				if dbCompare(row[whereCol], op, val) {
					filtered = append(filtered, row)
				}
			}
		}
		if orderCol != "" {
			sorted := append([]map[string]any(nil), filtered...)
			sort.SliceStable(sorted, func(i, j int) bool {
				less := dbCompare(sorted[i][orderCol], "<", sorted[j][orderCol])
				if strings.EqualFold(dir, "DESC") {
					return !less && !dbCompare(sorted[i][orderCol], "=", sorted[j][orderCol])
				}
				return less
			})
			filtered = sorted
		}
		cols := dbEmbeddedColumns(rows)
		if strings.TrimSpace(colsPart) != "*" {
			cols = nil
			for _, c := range strings.Split(colsPart, ",") {
				cols = append(cols, strings.Trim(strings.TrimSpace(c), "\"`"))
			}
		}
		limit := 500
		if n, err := strconv.Atoi(limitStr); err == nil && n > 0 && n < limit {
			limit = n
		}
		res := &dbResult{Columns: cols, Total: len(filtered)}
		for i, row := range filtered {
			if i >= limit {
				break
			}
			cells := make([]any, len(cols))
			for j, c := range cols {
				cells[j] = row[c]
			}
			res.Rows = append(res.Rows, cells)
		}
		if res.Rows == nil {
			res.Rows = [][]any{}
		}
		return res, false, nil
	}
	if m := dbInsertRe.FindStringSubmatch(sql); m != nil {
		table := m[1]
		if _, ok := emb.Tables[table]; !ok {
			return nil, true, fmt.Errorf("tabela %q não existe neste arquivo", table)
		}
		var cols []string
		for _, c := range strings.Split(m[2], ",") {
			cols = append(cols, strings.Trim(strings.TrimSpace(c), "\"`"))
		}
		vals := dbSplitSQLValues(m[3])
		if len(vals) != len(cols) {
			return nil, true, fmt.Errorf("INSERT com %d colunas e %d valores", len(cols), len(vals))
		}
		row := map[string]any{}
		for i, c := range cols {
			row[c] = dbSQLValue(vals[i])
		}
		emb.Tables[table] = append(emb.Tables[table], row)
		return &dbResult{Columns: []string{"inseridas"}, Rows: [][]any{{1}}, Total: 1}, true, nil
	}
	return nil, dbIsWriteSQL(sql), fmt.Errorf("o motor JSON/CSV entende SELECT simples e INSERT (WHERE/ORDER BY/LIMIT básicos). Pra SQL completo, use SQLite")
}

func dbSplitSQLValues(s string) []string {
	var out []string
	var cur strings.Builder
	inStr := false
	for _, r := range s {
		switch {
		case r == '\'':
			inStr = !inStr
			cur.WriteRune(r)
		case r == ',' && !inStr:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	out = append(out, cur.String())
	return out
}

func dbIsWriteSQL(sql string) bool {
	upper := strings.ToUpper(strings.TrimSpace(sql))
	for _, kw := range []string{"INSERT", "UPDATE", "DELETE", "DROP", "ALTER", "CREATE", "REPLACE", "TRUNCATE", "VACUUM", "ATTACH"} {
		if strings.HasPrefix(upper, kw) {
			return true
		}
	}
	return false
}

func dbIsReadSQL(sql string) bool {
	upper := strings.ToUpper(strings.TrimSpace(sql))
	for _, kw := range []string{"SELECT", "WITH", "PRAGMA", "EXPLAIN"} {
		if strings.HasPrefix(upper, kw) {
			return true
		}
	}
	return false
}

/* --- Postgres/MySQL via CLI --- */

func dbCLIQuery(kind, connStr, sql string) (*dbResult, error) {
	var out string
	var err error
	if kind == "postgres" {
		if _, lerr := exec.LookPath("psql"); lerr != nil {
			return nil, fmt.Errorf("psql não encontrado neste computador (instale o cliente Postgres pra usar esta conexão)")
		}
		out, err = connRunCmd(30*time.Second, "psql", connStr, "-X", "-A", "-F", "\t", "-P", "footer=off", "-c", sql)
	} else {
		if _, lerr := exec.LookPath("mysql"); lerr != nil {
			return nil, fmt.Errorf("mysql não encontrado neste computador (instale o cliente MySQL pra usar esta conexão)")
		}
		out, err = connRunCmd(30*time.Second, "mysql", "--batch", "--raw", connStr, "-e", sql)
	}
	if err != nil {
		return nil, fmt.Errorf("o banco recusou: %s", studioTruncate(strings.TrimSpace(out), 400))
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	res := &dbResult{Columns: []string{}, Rows: [][]any{}}
	if len(lines) == 0 || (len(lines) == 1 && lines[0] == "") {
		return res, nil
	}
	res.Columns = strings.Split(lines[0], "\t")
	for _, line := range lines[1:] {
		cells := strings.Split(line, "\t")
		row := make([]any, len(res.Columns))
		for i := range row {
			if i < len(cells) {
				row[i] = dbCoerce(cells[i])
			}
		}
		res.Rows = append(res.Rows, row)
	}
	res.Total = len(res.Rows)
	return res, nil
}

/* --- Operações unificadas --- */

func dbTables(cfg *Config, path string) ([]dbTable, string, string, error) {
	abs, kind, err := dbResolvePath(cfg, path)
	if err != nil {
		return nil, "", "", err
	}
	switch kind {
	case "sqlite":
		t, err := dbSQLiteTables(abs)
		return t, abs, kind, err
	case "json", "csv":
		emb, err := dbLoadEmbedded(abs, kind)
		if err != nil {
			return nil, abs, kind, err
		}
		return dbEmbeddedTables(emb), abs, kind, nil
	case "postgres":
		res, err := dbCLIQuery(kind, abs, "SELECT table_name FROM information_schema.tables WHERE table_schema='public' ORDER BY table_name")
		if err != nil {
			return nil, abs, kind, err
		}
		var tables []dbTable
		for _, row := range res.Rows {
			tables = append(tables, dbTable{Name: fmt.Sprint(row[0])})
		}
		return tables, abs, kind, nil
	case "mysql":
		res, err := dbCLIQuery(kind, abs, "SHOW TABLES")
		if err != nil {
			return nil, abs, kind, err
		}
		var tables []dbTable
		for _, row := range res.Rows {
			tables = append(tables, dbTable{Name: fmt.Sprint(row[0])})
		}
		return tables, abs, kind, nil
	}
	return nil, abs, kind, fmt.Errorf("tipo de banco não suportado")
}

func dbSchemaText(cfg *Config, path string) (string, error) {
	tables, abs, kind, err := dbTables(cfg, path)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Banco %s (%s)\n", filepath.Base(abs), kind)
	for _, t := range tables {
		var cols []string
		for _, c := range t.Columns {
			if c.Type != "" {
				cols = append(cols, c.Name+" "+c.Type)
			} else {
				cols = append(cols, c.Name)
			}
		}
		fmt.Fprintf(&b, "- tabela %s (%d linhas): %s\n", t.Name, t.Rows, strings.Join(cols, ", "))
	}
	return b.String(), nil
}

func dbRows(cfg *Config, path, table string, page, pageSize int, sortCol, dir string) (*dbResult, error) {
	abs, kind, err := dbResolvePath(cfg, path)
	if err != nil {
		return nil, err
	}
	if page < 0 {
		page = 0
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	offset := page * pageSize
	switch kind {
	case "sqlite":
		cols, err := dbSQLiteColumns(abs, table)
		if err != nil || len(cols) == 0 {
			return nil, fmt.Errorf("tabela %q não encontrada", table)
		}
		sql := "SELECT * FROM " + dbQuoteIdent(table)
		if sortCol != "" {
			valid := false
			for _, c := range cols {
				if c.Name == sortCol {
					valid = true
				}
			}
			if !valid {
				return nil, fmt.Errorf("coluna de ordenação inválida")
			}
			d := "ASC"
			if strings.EqualFold(dir, "desc") {
				d = "DESC"
			}
			sql += " ORDER BY " + dbQuoteIdent(sortCol) + " " + d
		}
		sql += fmt.Sprintf(" LIMIT %d OFFSET %d", pageSize, offset)
		out, err := dbSQLiteRun(abs, sql, true)
		if err != nil {
			return nil, err
		}
		res, err := dbParseOrderedJSONRows(out)
		if err != nil {
			return nil, err
		}
		if len(res.Columns) == 0 {
			for _, c := range cols {
				res.Columns = append(res.Columns, c.Name)
			}
		}
		if cnt, err := dbSQLiteRun(abs, "SELECT COUNT(*) AS n FROM "+dbQuoteIdent(table), true); err == nil {
			if cr, err := dbParseOrderedJSONRows(cnt); err == nil && len(cr.Rows) > 0 {
				if n, ok := cr.Rows[0][0].(float64); ok {
					res.Total = int(n)
				}
			}
		}
		return res, nil
	case "json", "csv":
		emb, err := dbLoadEmbedded(abs, kind)
		if err != nil {
			return nil, err
		}
		rows, ok := emb.Tables[table]
		if !ok {
			return nil, fmt.Errorf("tabela %q não encontrada", table)
		}
		cols := dbEmbeddedColumns(rows)
		sorted := append([]map[string]any(nil), rows...)
		if sortCol != "" {
			sort.SliceStable(sorted, func(i, j int) bool {
				less := dbCompare(sorted[i][sortCol], "<", sorted[j][sortCol])
				if strings.EqualFold(dir, "desc") {
					return !less && !dbCompare(sorted[i][sortCol], "=", sorted[j][sortCol])
				}
				return less
			})
		}
		res := &dbResult{Columns: cols, Rows: [][]any{}, Total: len(sorted)}
		for i := offset; i < len(sorted) && i < offset+pageSize; i++ {
			cells := make([]any, len(cols))
			for j, c := range cols {
				cells[j] = sorted[i][c]
			}
			res.Rows = append(res.Rows, cells)
		}
		return res, nil
	default: // postgres/mysql
		if !regexp.MustCompile(`^[\w-]+$`).MatchString(table) {
			return nil, fmt.Errorf("nome de tabela inválido")
		}
		sql := fmt.Sprintf("SELECT * FROM %s LIMIT %d OFFSET %d", table, pageSize, offset)
		return dbCLIQuery(kind, abs, sql)
	}
}

func dbQuery(cfg *Config, path, sql string) (*dbResult, error) {
	abs, kind, err := dbResolvePath(cfg, path)
	if err != nil {
		return nil, err
	}
	read := dbIsReadSQL(sql)
	switch kind {
	case "sqlite":
		out, err := dbSQLiteRun(abs, sql, read)
		if err != nil {
			return nil, err
		}
		res, err := dbParseOrderedJSONRows(out)
		if err != nil {
			return nil, err
		}
		if len(res.Rows) > 500 {
			res.Rows = res.Rows[:500]
		}
		return res, nil
	case "json", "csv":
		emb, err := dbLoadEmbedded(abs, kind)
		if err != nil {
			return nil, err
		}
		res, write, err := dbEmbeddedQuery(emb, sql)
		if err != nil {
			return nil, err
		}
		if write {
			if err := dbSaveEmbedded(abs, kind, emb); err != nil {
				return nil, fmt.Errorf("não consegui gravar o arquivo")
			}
		}
		return res, nil
	default:
		return dbCLIQuery(kind, abs, sql)
	}
}

func dbExport(cfg *Config, path, table, format string) (string, error) {
	res, err := dbRows(cfg, path, table, 0, 200, "", "")
	if err != nil {
		return "", err
	}
	// exporta tudo em páginas de 200 até 5000 linhas
	all := res.Rows
	for page := 1; len(all) < res.Total && len(all) < 5000; page++ {
		next, err := dbRows(cfg, path, table, page, 200, "", "")
		if err != nil || len(next.Rows) == 0 {
			break
		}
		all = append(all, next.Rows...)
	}
	if format == "json" {
		var objs []map[string]any
		for _, row := range all {
			obj := map[string]any{}
			for i, c := range res.Columns {
				obj[c] = row[i]
			}
			objs = append(objs, obj)
		}
		data, _ := json.MarshalIndent(objs, "", "  ")
		return string(data), nil
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write(res.Columns)
	for _, row := range all {
		rec := make([]string, len(row))
		for i, v := range row {
			rec[i] = dbCellString(v)
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return buf.String(), nil
}

func dbImport(cfg *Config, path, table, format, content string) (int, error) {
	abs, kind, err := dbResolvePath(cfg, path)
	if err != nil {
		return 0, err
	}
	var rows []map[string]any
	if format == "json" {
		if json.Unmarshal([]byte(content), &rows) != nil {
			return 0, fmt.Errorf("conteúdo JSON precisa ser lista de objetos")
		}
	} else {
		rows, err = dbParseCSV(content)
		if err != nil {
			return 0, err
		}
	}
	if len(rows) == 0 {
		return 0, fmt.Errorf("nada pra importar")
	}
	if len(rows) > 5000 {
		return 0, fmt.Errorf("importação limitada a 5000 linhas por vez")
	}
	switch kind {
	case "json", "csv":
		emb, err := dbLoadEmbedded(abs, kind)
		if err != nil {
			return 0, err
		}
		if _, ok := emb.Tables[table]; !ok {
			return 0, fmt.Errorf("tabela %q não encontrada", table)
		}
		emb.Tables[table] = append(emb.Tables[table], rows...)
		if err := dbSaveEmbedded(abs, kind, emb); err != nil {
			return 0, fmt.Errorf("não consegui gravar o arquivo")
		}
		return len(rows), nil
	case "sqlite":
		cols, err := dbSQLiteColumns(abs, table)
		if err != nil || len(cols) == 0 {
			return 0, fmt.Errorf("tabela %q não encontrada", table)
		}
		var stmts []string
		stmts = append(stmts, "BEGIN")
		for _, row := range rows {
			var names, vals []string
			for _, c := range cols {
				if v, ok := row[c.Name]; ok {
					names = append(names, dbQuoteIdent(c.Name))
					vals = append(vals, dbSQLLiteral(v))
				}
			}
			if len(names) > 0 {
				stmts = append(stmts, fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
					dbQuoteIdent(table), strings.Join(names, ","), strings.Join(vals, ",")))
			}
		}
		stmts = append(stmts, "COMMIT")
		if _, err := dbSQLiteRun(abs, strings.Join(stmts, ";\n"), false); err != nil {
			return 0, err
		}
		return len(rows), nil
	default:
		return 0, fmt.Errorf("importação em Postgres/MySQL não suportada nesta fase (use INSERT via query com confirmação)")
	}
}

func dbSQLLiteral(v any) string {
	switch t := v.(type) {
	case nil:
		return "NULL"
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		if t {
			return "1"
		}
		return "0"
	default:
		return "'" + strings.ReplaceAll(fmt.Sprint(t), "'", "''") + "'"
	}
}

/* Rotas */

func registerDatabaseRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/db/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"ok": true,
			"files": dbScanFiles(s.cfg.projectDir()), "engines": dbEngines(),
			"engineNote": dbEngineNote, "project": s.cfg.projectDir()})
	})

	decode := func(w http.ResponseWriter, r *http.Request, v any) bool {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(v); err != nil {
			studioWriteError(w, 400, "JSON inválido no pedido.")
			return false
		}
		return true
	}

	mux.HandleFunc("/api/db/tables", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if !decode(w, r, &in) {
			return
		}
		tables, abs, kind, err := dbTables(s.cfg, in.Path)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "path": abs, "kind": kind, "tables": tables})
	})

	mux.HandleFunc("/api/db/rows", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path     string `json:"path"`
			Table    string `json:"table"`
			Page     int    `json:"page"`
			PageSize int    `json:"pageSize"`
			Sort     string `json:"sort"`
			Dir      string `json:"dir"`
		}
		if !decode(w, r, &in) {
			return
		}
		res, err := dbRows(s.cfg, in.Path, in.Table, in.Page, in.PageSize, in.Sort, in.Dir)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "columns": res.Columns, "rows": res.Rows, "total": res.Total})
	})

	mux.HandleFunc("/api/db/query", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path    string `json:"path"`
			SQL     string `json:"sql"`
			Confirm bool   `json:"confirm"`
		}
		if !decode(w, r, &in) {
			return
		}
		sql := strings.TrimSpace(in.SQL)
		if sql == "" {
			studioWriteError(w, 400, "SQL vazio.")
			return
		}
		if !dbIsReadSQL(sql) {
			// escrita: UI mostra o SQL e manda confirm=true; e ainda passa
			// pelo cartão de aprovação
			if !in.Confirm {
				writeJSON(w, map[string]any{"ok": false, "needsConfirm": true,
					"error": "Este SQL altera dados. Confira o SQL e confirme pra executar: " + studioTruncate(sql, 300)})
				return
			}
			if !v07Approve(s, ApprovalRequest{Kind: "database", Title: "Executar SQL que altera o banco",
				Detail: studioTruncate(sql, 500) + "\n\nBanco: " + in.Path, Inside: true}) {
				studioWriteError(w, 403, "Você negou a execução do SQL.")
				return
			}
		}
		res, err := dbQuery(s.cfg, in.Path, sql)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "columns": res.Columns, "rows": res.Rows, "total": res.Total})
	})

	mux.HandleFunc("/api/db/export", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path   string `json:"path"`
			Table  string `json:"table"`
			Format string `json:"format"`
		}
		if !decode(w, r, &in) {
			return
		}
		if in.Format != "json" {
			in.Format = "csv"
		}
		content, err := dbExport(s.cfg, in.Path, in.Table, in.Format)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "format": in.Format,
			"filename": in.Table + "." + in.Format, "content": content})
	})

	mux.HandleFunc("/api/db/import", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path    string `json:"path"`
			Table   string `json:"table"`
			Format  string `json:"format"`
			Content string `json:"content"`
		}
		if !decode(w, r, &in) {
			return
		}
		if !v07Approve(s, ApprovalRequest{Kind: "database", Title: "Importar dados pra tabela " + in.Table,
			Detail: fmt.Sprintf("%d bytes em %s → %s", len(in.Content), in.Format, in.Path), Inside: true}) {
			studioWriteError(w, 403, "Você negou a importação.")
			return
		}
		n, err := dbImport(s.cfg, in.Path, in.Table, in.Format, in.Content)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "imported": n})
	})

	mux.HandleFunc("/api/db/backup", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if !decode(w, r, &in) {
			return
		}
		abs, kind, err := dbResolvePath(s.cfg, in.Path)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		if kind == "postgres" || kind == "mysql" {
			studioWriteError(w, 400, "Backup de Postgres/MySQL é pelo pg_dump/mysqldump (fora desta fase).")
			return
		}
		data, err := os.ReadFile(abs)
		if err != nil {
			studioWriteError(w, 500, "Não consegui ler o arquivo pra backup.")
			return
		}
		dest := abs + ".backup-" + time.Now().Format("20060102-150405")
		if err := os.WriteFile(dest, data, 0o644); err != nil {
			studioWriteError(w, 500, "Não consegui gravar o backup.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "backupPath": dest, "size": len(data)})
	})

	mux.HandleFunc("/api/db/schema", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if !decode(w, r, &in) {
			return
		}
		schema, err := dbSchemaText(s.cfg, in.Path)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		writeJSON(w, map[string]any{"ok": true, "schema": schema})
	})

	// ai-sql: gera SQL a partir da pergunta usando SÓ o esquema (nunca
	// dados). Usa o provedor configurado quando ele é explícito (chave ou
	// local); senão devolve esquema + prompt pronto, declarado.
	mux.HandleFunc("/api/db/ai-sql", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path     string `json:"path"`
			Question string `json:"question"`
		}
		if !decode(w, r, &in) {
			return
		}
		schema, err := dbSchemaText(s.cfg, in.Path)
		if err != nil {
			studioWriteError(w, 400, err.Error())
			return
		}
		prompt := "Você gera SQL de leitura (SELECT) pra este banco. Responda SÓ com o SQL, sem explicação.\n\n" +
			schema + "\nPergunta: " + in.Question
		pc := s.cfg.activeProvider()
		explicit := pc.APIKey != "" || strings.Contains(pc.BaseURL, "127.0.0.1") || strings.Contains(pc.BaseURL, "localhost")
		if !explicit || pc.BaseURL == "" || pc.Model == "" {
			writeJSON(w, map[string]any{"ok": true, "sql": "", "schema": schema, "prompt": prompt,
				"note": "Nenhum provedor com chave/local configurado pra gerar aqui sem gastar o limite grátis: use o prompt pronto no chat ou configure um provedor em Configurações → API Keys."})
			return
		}
		msg, _, err := callProvider(pc, []Message{{Role: "user", Content: prompt}}, nil, effortByID("low"), nil)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "schema": schema, "prompt": prompt,
				"error": "O provedor não respondeu: " + studioTruncate(err.Error(), 200)})
			return
		}
		sql := strings.TrimSpace(msg.Content)
		sql = strings.TrimPrefix(sql, "```sql")
		sql = strings.TrimPrefix(sql, "```")
		sql = strings.TrimSuffix(strings.TrimSpace(sql), "```")
		writeJSON(w, map[string]any{"ok": true, "sql": strings.TrimSpace(sql), "schema": schema,
			"note": "SQL gerado a partir do esquema (sem ler dados). Confira antes de executar; escrita pede confirmação."})
	})
}
