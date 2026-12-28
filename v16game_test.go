package main

// Testes do /Game (v1.6): jogos de exemplo reais em t.TempDir,
// testados pelas rotas HTTP de verdade (upload e caminho local).

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func v16gTestMux(t *testing.T) http.Handler {
	t.Helper()
	t.Setenv("FREECODE_GAME_DIR", t.TempDir())
	mux := http.NewServeMux()
	s := &server{cfg: defaultConfig(), remote: &remoteState{}}
	registerV16GameRoutes(mux, s)
	return mux
}

func v16gTestPost(t *testing.T, mux http.Handler, caminho string, corpo any) (int, map[string]any) {
	t.Helper()
	dados, _ := json.Marshal(corpo)
	req := httptest.NewRequest("POST", caminho, bytes.NewReader(dados))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func v16gTestUpload(t *testing.T, mux http.Handler, nome string, conteudo []byte) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	escritor := multipart.NewWriter(&buf)
	parte, err := escritor.CreateFormFile("arquivo", nome)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(conteudo); err != nil {
		t.Fatal(err)
	}
	_ = escritor.Close()
	req := httptest.NewRequest("POST", "/api/v16/game/testar", &buf)
	req.Header.Set("Content-Type", escritor.FormDataContentType())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// v16gTestEsperar espera o job terminar e devolve o relatório.
func v16gTestEsperar(t *testing.T, mux http.Handler, id string) map[string]any {
	t.Helper()
	limite := time.Now().Add(60 * time.Second)
	for time.Now().Before(limite) {
		req := httptest.NewRequest("GET", "/api/v16/game/job?id="+id, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		var out map[string]any
		if json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			t.Fatalf("job?id devolveu JSON inválido: %s", rec.Body.String())
		}
		job, _ := out["job"].(map[string]any)
		switch job["status"] {
		case "pronto":
			rel, _ := out["relatorio"].(map[string]any)
			if rel == nil {
				t.Fatalf("job pronto sem relatório: %v", out)
			}
			return rel
		case "erro":
			t.Fatalf("job terminou em erro: %v", job["erro"])
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("job não terminou a tempo")
	return nil
}

func v16gTestErros(rel map[string]any) []map[string]any {
	var out []map[string]any
	for _, e := range rel["erros"].([]any) {
		out = append(out, e.(map[string]any))
	}
	return out
}

func v16gTestTemErro(rel map[string]any, trecho string) bool {
	for _, e := range v16gTestErros(rel) {
		if e["severidade"] == "erro" && strings.Contains(e["mensagem"].(string), trecho) {
			return true
		}
	}
	return false
}

func v16gTestEscrever(t *testing.T, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func v16gTestZip(t *testing.T, arquivos map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for nome, conteudo := range arquivos {
		w, err := zw.Create(nome)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(conteudo)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

const v16gTestRBXLXQuebrado = `<?xml version="1.0" encoding="utf-8"?>
<roblox version="4">
  <Item class="Workspace" referent="RBX0">
    <Properties><string name="Name">Workspace</string></Properties>
    <Item class="SpawnLocation" referent="RBX1">
      <Properties><string name="Name">SpawnLocation</string></Properties>
    </Item>
    <Item class="Part" referent="RBX2">
      <Properties><string name="Name">Moeda</string></Properties>
    </Item>
  </Item>
  <Item class="ServerScriptService" referent="RBX3">
    <Properties><string name="Name">ServerScriptService</string></Properties>
    <Item class="Script" referent="RBX4">
      <Properties>
        <string name="Name">JogoBom</string>
        <ProtectedString name="Source"><![CDATA[
local moeda = workspace:WaitForChild("Moeda")
print("pegou", moeda.Name)
]]></ProtectedString>
      </Properties>
    </Item>
    <Item class="Script" referent="RBX5">
      <Properties>
        <string name="Name">JogoQuebrado</string>
        <ProtectedString name="Source"><![CDATA[
local porta = workspace:WaitForChild("PortaSecreta")
if porta then
	print("abriu"
end
]]></ProtectedString>
      </Properties>
    </Item>
  </Item>
</roblox>`

func TestV16GameRobloxRBXLX(t *testing.T) {
	mux := v16gTestMux(t)
	codigo, out := v16gTestUpload(t, mux, "meu-jogo.rbxlx", []byte(v16gTestRBXLXQuebrado))
	if codigo != 200 || out["ok"] != true || out["id"] == "" {
		t.Fatalf("upload rbxlx falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["engineDetectada"] != "Roblox" {
		t.Errorf("engine errada: %v", rel["engineDetectada"])
	}
	if rel["veredito"] != "não funciona" {
		t.Errorf("veredito deveria ser 'não funciona', veio %v (%v)", rel["veredito"], rel["resumo"])
	}
	if rel["testadoJogando"] != false {
		t.Error("rbxlx não pode dizer que testou jogando")
	}
	if !v16gTestTemErro(rel, "PortaSecreta") {
		t.Errorf("faltou erro do WaitForChild de objeto inexistente: %v", rel["erros"])
	}
	if !v16gTestTemErro(rel, "Luau quebrado") {
		t.Errorf("faltou erro de Luau (parêntese aberto): %v", rel["erros"])
	}
	est := rel["estrutura"].(map[string]any)
	if est["scripts"].(float64) != 2 {
		t.Errorf("esperava 2 scripts, veio %v", est["scripts"])
	}
	classes := est["classes"].(map[string]any)
	if classes["Part"].(float64) != 1 || classes["Script"].(float64) != 2 {
		t.Errorf("classes mal contadas: %v", classes)
	}
	// o script bom não pode gerar erro
	for _, e := range v16gTestErros(rel) {
		if strings.Contains(e["arquivo"].(string), "JogoBom") {
			t.Errorf("script bom acusado: %v", e)
		}
	}
	// corrigir: prompt com arquivo/linha pedindo aprovação, sem aplicar
	codigo, out = v16gTestPost(t, mux, "/api/v16/game/corrigir", map[string]any{"id": relID(t, mux)})
	if codigo != 200 {
		t.Fatalf("corrigir falhou: %d %v", codigo, out)
	}
	prompt := out["prompt"].(string)
	for _, trecho := range []string{"PortaSecreta", "diff", "NÃO aplique nada sozinho", "aprovação"} {
		if !strings.Contains(prompt, trecho) {
			t.Errorf("prompt de correção sem %q:\n%s", trecho, prompt)
		}
	}
}

// relID pega o id do job mais recente pela lista.
func relID(t *testing.T, mux http.Handler) string {
	t.Helper()
	req := httptest.NewRequest("GET", "/api/v16/game/jobs", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	var out map[string]any
	if json.Unmarshal(rec.Body.Bytes(), &out) != nil {
		t.Fatal("jobs JSON inválido")
	}
	jobs := out["jobs"].([]any)
	if len(jobs) == 0 {
		t.Fatal("lista de jobs vazia")
	}
	return jobs[0].(map[string]any)["id"].(string)
}

func TestV16GameWebQuebradoEOk(t *testing.T) {
	mux := v16gTestMux(t)
	// jogo web quebrado: JS com sintaxe errada + referência faltando
	dir := t.TempDir()
	v16gTestEscrever(t, filepath.Join(dir, "index.html"),
		"<!DOCTYPE html><html><body><canvas id=\"tela\"></canvas>"+
			"<script src=\"jogo.js\"></script><script src=\"sumiu.js\"></script></body></html>")
	v16gTestEscrever(t, filepath.Join(dir, "jogo.js"), "function pular( {\n  console.log('oi')\n}\n")
	codigo, out := v16gTestPost(t, mux, "/api/v16/game/testar", map[string]any{"caminho": dir})
	if codigo != 200 || out["ok"] != true {
		t.Fatalf("testar caminho falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não funciona" {
		t.Errorf("web quebrado deveria ser 'não funciona', veio %v", rel["veredito"])
	}
	if !v16gTestTemErro(rel, "sumiu.js") {
		t.Errorf("faltou erro da referência faltando: %v", rel["erros"])
	}
	achouJS := false
	for _, e := range v16gTestErros(rel) {
		if strings.Contains(e["arquivo"].(string), "jogo.js") && e["severidade"] == "erro" {
			achouJS = true
		}
	}
	if !achouJS {
		t.Errorf("faltou erro de sintaxe do jogo.js: %v", rel["erros"])
	}

	// jogo web ok via zip upload
	zipOK := v16gTestZip(t, map[string]string{
		"index.html": "<!DOCTYPE html><html><body><canvas id=\"tela\"></canvas><script src=\"jogo.js\"></script></body></html>",
		"jogo.js":    "const tela = document.getElementById('tela');\nconsole.log('jogo abriu', tela);\n",
	})
	codigo, out = v16gTestUpload(t, mux, "jogo-web.zip", zipOK)
	if codigo != 200 {
		t.Fatalf("upload zip web falhou: %d %v", codigo, out)
	}
	rel = v16gTestEsperar(t, mux, out["id"].(string))
	for _, e := range v16gTestErros(rel) {
		if e["severidade"] == "erro" {
			t.Errorf("jogo web ok com erro: %v", e)
		}
	}
	if rel["veredito"] != "funciona" && rel["veredito"] != "funciona com avisos" {
		t.Errorf("web ok com veredito estranho: %v", rel["veredito"])
	}
	if len(rel["oQueFoiTestado"].([]any)) == 0 || len(rel["oQueNaoFoiTestado"].([]any)) == 0 {
		t.Errorf("relatório precisa declarar o que foi e o que não foi testado: %v", rel)
	}
}

func TestV16GameGodotCenaFaltando(t *testing.T) {
	mux := v16gTestMux(t)
	zipGodot := v16gTestZip(t, map[string]string{
		"meu-jogo/project.godot": "[application]\nconfig/name=\"Pula Pula\"\nrun/main_scene=\"res://main.tscn\"\n",
		"meu-jogo/player.gd":     "extends CharacterBody2D\n\nfunc _ready():\n\tprint(\"oi\")\n",
	})
	codigo, out := v16gTestUpload(t, mux, "pula-pula.zip", zipGodot)
	if codigo != 200 {
		t.Fatalf("upload godot falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["engineDetectada"] != "Godot" {
		t.Errorf("engine errada: %v", rel["engineDetectada"])
	}
	if !v16gTestTemErro(rel, "cena principal") {
		t.Errorf("faltou erro da cena principal faltando: %v", rel["erros"])
	}
	if rel["veredito"] != "não funciona" {
		t.Errorf("veredito errado: %v", rel["veredito"])
	}
}

func TestV16GameUnityMinimo(t *testing.T) {
	mux := v16gTestMux(t)
	dir := t.TempDir()
	v16gTestEscrever(t, filepath.Join(dir, "Assets", "Scenes", "Main.unity"), "%YAML 1.1\n--- !u!29 &1\n")
	v16gTestEscrever(t, filepath.Join(dir, "Assets", "Scripts", "Player.cs"),
		"using UnityEngine;\npublic class Player : MonoBehaviour {\n  void Update() { transform.Translate(1, 0, 0); }\n}\n")
	v16gTestEscrever(t, filepath.Join(dir, "ProjectSettings", "ProjectVersion.txt"), "m_EditorVersion: 2022.3.10f1\n")
	v16gTestEscrever(t, filepath.Join(dir, "ProjectSettings", "EditorBuildSettings.asset"),
		"%YAML 1.1\nEditorBuildSettings:\n  m_Scenes:\n  - enabled: 1\n    path: Assets/Scenes/Main.unity\n")
	codigo, out := v16gTestPost(t, mux, "/api/v16/game/testar", map[string]any{"caminho": dir})
	if codigo != 200 {
		t.Fatalf("testar unity falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["engineDetectada"] != "Unity" {
		t.Errorf("engine errada: %v", rel["engineDetectada"])
	}
	if rel["testadoJogando"] != false {
		t.Error("Unity não pode dizer que testou jogando")
	}
	for _, e := range v16gTestErros(rel) {
		if e["severidade"] == "erro" {
			t.Errorf("unity mínimo ok com erro: %v", e)
		}
	}
	declarou := false
	for _, s := range rel["oQueNaoFoiTestado"].([]any) {
		if strings.Contains(s.(string), "Unity não foi aberto") {
			declarou = true
		}
	}
	if !declarou {
		t.Errorf("precisa declarar que não abriu o Unity: %v", rel["oQueNaoFoiTestado"])
	}
}

func TestV16GameExeEApkSoInspecao(t *testing.T) {
	mux := v16gTestMux(t)
	// .exe fake válido (MZ + PE x64 + dica Unity)
	exe := make([]byte, 0x200)
	exe[0], exe[1] = 'M', 'Z'
	exe[0x3C] = 0x80
	copy(exe[0x80:], []byte("PE\x00\x00\x64\x86\x03\x00"))
	copy(exe[0x100:], []byte("UnityPlayer.dll"))
	codigo, out := v16gTestUpload(t, mux, "jogo.exe", exe)
	if codigo != 200 {
		t.Fatalf("upload exe falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não deu pra testar jogando" || rel["testadoJogando"] != false {
		t.Errorf("exe deveria ser só inspeção: %v / %v", rel["veredito"], rel["testadoJogando"])
	}
	declarou := false
	for _, s := range rel["oQueNaoFoiTestado"].([]any) {
		if strings.Contains(s.(string), "NÃO foi executado") {
			declarou = true
		}
	}
	if !declarou {
		t.Errorf("exe precisa declarar que não executou: %v", rel["oQueNaoFoiTestado"])
	}

	// .apk fake (zip + manifest + dex)
	apk := v16gTestZip(t, map[string]string{
		"AndroidManifest.xml": `<manifest package="com.nick.jogo"></manifest>`,
		"classes.dex":         "dex\n035\x00fake",
		"assets/fase1.txt":    "fase 1",
	})
	codigo, out = v16gTestUpload(t, mux, "jogo.apk", apk)
	if codigo != 200 {
		t.Fatalf("upload apk falhou: %d %v", codigo, out)
	}
	rel = v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não deu pra testar jogando" || rel["testadoJogando"] != false {
		t.Errorf("apk deveria ser só inspeção: %v / %v", rel["veredito"], rel["testadoJogando"])
	}
	achouPacote := false
	for _, s := range rel["oQueFoiTestado"].([]any) {
		if strings.Contains(s.(string), "com.nick.jogo") {
			achouPacote = true
		}
	}
	if !achouPacote {
		t.Errorf("inspeção do apk deveria ler o pacote do manifest: %v", rel["oQueFoiTestado"])
	}
}

func TestV16GameZipSlipBloqueado(t *testing.T) {
	mux := v16gTestMux(t)
	base := os.Getenv("FREECODE_GAME_DIR")
	zipMalvado := v16gTestZip(t, map[string]string{
		"../evil.txt":     "pwned",
		"jogo/index.html": "<html><body><canvas></canvas></body></html>",
		"../../evil2.txt": "pwned2",
		"/tmp/evil3.txt":  "pwned3",
	})
	codigo, out := v16gTestUpload(t, mux, "malvado.zip", zipMalvado)
	if codigo != 200 {
		t.Fatalf("upload zip-slip falhou: %d %v", codigo, out)
	}
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não funciona" {
		t.Errorf("zip-slip deveria dar 'não funciona', veio %v", rel["veredito"])
	}
	if !v16gTestTemErro(rel, "zip-slip") {
		t.Errorf("faltou erro de zip-slip: %v", rel["erros"])
	}
	// nada escapou da pasta do job
	for _, nome := range []string{"evil.txt", "evil2.txt"} {
		if _, err := os.Stat(filepath.Join(base, nome)); err == nil {
			t.Errorf("%s escapou pra fora da pasta do job!", nome)
		}
		if _, err := os.Stat(filepath.Join(filepath.Dir(base), nome)); err == nil {
			t.Errorf("%s escapou pra fora da base!", nome)
		}
	}
}

func TestV16GameRemoteEPersistencia(t *testing.T) {
	mux := v16gTestMux(t)
	// sem parear: 401
	req := httptest.NewRequest("GET", "/api/remote/v16/game/status", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 401 {
		t.Errorf("remote sem parear deveria dar 401, deu %d", rec.Code)
	}
	// roda um teste e confere persistência em disco
	zipOK := v16gTestZip(t, map[string]string{
		"index.html": "<html><body><canvas></canvas><script>console.log(1)</script></body></html>",
	})
	_, out := v16gTestUpload(t, mux, "jogo.zip", zipOK)
	id := out["id"].(string)
	_ = v16gTestEsperar(t, mux, id)
	base := os.Getenv("FREECODE_GAME_DIR")
	if _, err := os.Stat(filepath.Join(base, id, "job.json")); err != nil {
		t.Errorf("job.json não persistiu: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, id, "relatorio.json")); err != nil {
		t.Errorf("relatorio.json não persistiu: %v", err)
	}
	// novo servidor na mesma pasta recarrega o job (sobrevive a reinício)
	g2 := newV16GameServidor(defaultConfig())
	job, ok := g2.v16gObter(id)
	if !ok || job.Status != "pronto" || job.Relatorio == nil {
		t.Errorf("job não recarregou do disco: ok=%v job=%+v", ok, job)
	}
	// caminho inexistente: 404 honesto
	codigo, _ := v16gTestPost(t, mux, "/api/v16/game/testar", map[string]any{"caminho": "/nao/existe/mesmo"})
	if codigo != 404 {
		t.Errorf("caminho inexistente deveria dar 404, deu %d", codigo)
	}
}

func TestV16GameRBXLBinarioGameMakerEGenerico(t *testing.T) {
	mux := v16gTestMux(t)
	// .rbxl binário: só inspeção parcial, declarada
	binario := append([]byte("<roblox!\x89\xff\x0d\x0a\x1a\x0a"), []byte("\x00\x00Workspace\x00Script\x00WaitForChild\x00")...)
	_, out := v16gTestUpload(t, mux, "place.rbxl", binario)
	rel := v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não deu pra testar jogando" || rel["testadoJogando"] != false {
		t.Errorf("rbxl binário deveria ser inspeção parcial: %v", rel["veredito"])
	}
	// GameMaker com recurso faltando
	dir := t.TempDir()
	v16gTestEscrever(t, filepath.Join(dir, "jogo.yyp"),
		`{"resources":[{"id":{"name":"obj_player","path":"objects/obj_player/obj_player.yy",},},],"MetaData":{}}`)
	v16gTestEscrever(t, filepath.Join(dir, "scripts", "scr.gml"), "function pular() {\n return 1;\n}\n")
	_, out = v16gTestPost(t, mux, "/api/v16/game/testar", map[string]any{"caminho": dir})
	rel = v16gTestEsperar(t, mux, out["id"].(string))
	if rel["engineDetectada"] != "GameMaker" || !v16gTestTemErro(rel, "recurso do projeto não existe") {
		t.Errorf("gamemaker: engine=%v erros=%v", rel["engineDetectada"], rel["erros"])
	}
	// pasta genérica Python quebrada: parse pega, sem executar
	dirPy := t.TempDir()
	v16gTestEscrever(t, filepath.Join(dirPy, "main.py"), "def pular(:\n    print('oi')\n")
	_, out = v16gTestPost(t, mux, "/api/v16/game/testar", map[string]any{"caminho": dirPy})
	rel = v16gTestEsperar(t, mux, out["id"].(string))
	if rel["veredito"] != "não funciona" || rel["testadoJogando"] != false {
		t.Errorf("python quebrado: veredito=%v erros=%v", rel["veredito"], rel["erros"])
	}
}
