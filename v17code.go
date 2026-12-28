package main

/* v1.7 Modo Code (backend): diagnósticos de sintaxe/tipo — LSP de
   verdade quando o servidor da linguagem está instalado
   (gopls/typescript-language-server/pylsp), senão checagem básica
   declarada (parser/ferramenta local). Autocomplete: sugestões do
   próprio código/projeto na hora + próxima edição por IA free
   quando responde, com limite declarado. IA na seleção:
   explicar/corrigir/melhorar devolve proposta + diff; aplicar é
   só com aprovação na tela (via /api/ide/write com checkpoint). */

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

/* ---------- diagnósticos ---------- */

func v17LSPParaArquivo(path string) (string, []string, string) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		return "gopls", nil, "go"
	case ".ts", ".tsx", ".js", ".mjs", ".jsx":
		return "typescript-language-server", []string{"--stdio"}, "typescript"
	case ".py":
		return "pylsp", nil, "python"
	}
	return "", nil, ""
}

// v17DiagnosticosLSP fala LSP de verdade (initialize + didOpen +
// publishDiagnostics) com timeout curto. Erro = cai pro básico.
func v17DiagnosticosLSP(cfg *Config, path, content string) ([]diagnostic, string, error) {
	bin, args, langID := v17LSPParaArquivo(path)
	if bin == "" {
		return nil, "", fmt.Errorf("sem servidor LSP conhecido pra este tipo de arquivo")
	}
	full, err := exec.LookPath(bin)
	if err != nil {
		return nil, "", fmt.Errorf("%s não instalado neste computador", bin)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	cmd := hiddenCmdContext(ctx, full, args...)
	cmd.Dir = cfg.projectDir()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", err
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()

	send := func(v any) {
		data, _ := json.Marshal(v)
		fmt.Fprintf(stdin, "Content-Length: %d\r\n\r\n%s", len(data), data)
	}
	abs := path
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(cfg.projectDir(), path)
	}
	uri := "file://" + filepath.ToSlash(abs)
	send(map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{
		"processId": nil, "rootUri": "file://" + filepath.ToSlash(cfg.projectDir()),
		"capabilities": map[string]any{}}})
	send(map[string]any{"jsonrpc": "2.0", "method": "initialized", "params": map[string]any{}})
	send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/didOpen", "params": map[string]any{
		"textDocument": map[string]any{"uri": uri, "languageId": langID, "version": 1, "text": content}}})

	reader := bufio.NewReader(stdout)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		// lê headers
		length := 0
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return nil, "", fmt.Errorf("LSP %s fechou sem diagnósticos", bin)
			}
			line = strings.TrimSpace(line)
			if line == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(line), "content-length:") {
				length, _ = strconv.Atoi(strings.TrimSpace(line[len("content-length:"):]))
			}
		}
		if length <= 0 || length > 4<<20 {
			continue
		}
		body := make([]byte, length)
		if _, err := io.ReadFull(reader, body); err != nil {
			return nil, "", err
		}
		var msg struct {
			Method string `json:"method"`
			Params struct {
				URI         string `json:"uri"`
				Diagnostics []struct {
					Range struct {
						Start struct {
							Line      int `json:"line"`
							Character int `json:"character"`
						} `json:"start"`
					} `json:"range"`
					Severity int    `json:"severity"`
					Message  string `json:"message"`
					Source   string `json:"source"`
				} `json:"diagnostics"`
			} `json:"params"`
		}
		if json.Unmarshal(body, &msg) != nil {
			continue
		}
		if msg.Method == "textDocument/publishDiagnostics" && msg.Params.URI == uri {
			out := []diagnostic{}
			sev := map[int]string{1: "erro", 2: "aviso", 3: "info", 4: "info"}
			for _, d := range msg.Params.Diagnostics {
				s := sev[d.Severity]
				if s == "" {
					s = "info"
				}
				fonte := d.Source
				if fonte == "" {
					fonte = bin
				}
				out = append(out, diagnostic{d.Range.Start.Line + 1, d.Range.Start.Character + 1,
					s, d.Message, fonte + " (LSP)"})
			}
			return out, "Diagnósticos de verdade via LSP (" + bin + ").", nil
		}
	}
	return nil, "", fmt.Errorf("LSP %s não respondeu a tempo", bin)
}

// v17DiagnosticosBasicos: parser/ferramenta local, declarado como básico.
func v17DiagnosticosBasicos(cfg *Config, path, content string) ([]diagnostic, string) {
	out, note := editorDiagnostics(cfg, path, content, false)
	ext := strings.ToLower(filepath.Ext(path))
	// sintaxe de verdade onde dá, sem rodar o projeto inteiro
	tmp, err := os.CreateTemp("", "freecode-diag-*"+ext)
	if err == nil {
		_, _ = tmp.WriteString(content)
		_ = tmp.Close()
		defer os.Remove(tmp.Name())
		var tool string
		var args []string
		switch ext {
		case ".go":
			tool, args = "gofmt", []string{"-e", tmp.Name()}
		case ".js", ".mjs":
			tool, args = "node", []string{"--check", tmp.Name()}
		case ".py":
			tool, args = "python3", []string{"-m", "py_compile", tmp.Name()}
		}
		if tool != "" {
			if _, lookErr := exec.LookPath(tool); lookErr == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
				cmd := hiddenCmdContext(ctx, tool, args...)
				saida, runErr := cmd.CombinedOutput()
				cancel()
				note += " Sintaxe conferida com " + tool + "."
				if runErr != nil {
					linha := 1
					if m := regexp.MustCompile(`:(\d+)[:.]`).FindStringSubmatch(string(saida)); m != nil {
						linha, _ = strconv.Atoi(m[1])
					}
					out = append(out, diagnostic{linha, 1, "erro",
						studioTruncate(strings.TrimSpace(string(saida)), 400), tool})
				}
			} else {
				note += " " + tool + " não encontrado pra conferir sintaxe."
			}
		}
	}
	if out == nil {
		out = []diagnostic{}
	}
	return out, note + " Checagem BÁSICA declarada: sintaxe e regras simples, sem análise de tipos completa (instale o servidor LSP da linguagem pra isso)."
}

/* ---------- autocomplete ---------- */

var v17PalavraRe = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]{2,}`)

// v17AutocompleteLocal: palavras/símbolos do arquivo e do projeto.
func v17AutocompleteLocal(cfg *Config, path, content, prefixo string) []map[string]any {
	sugestoes := editorComplete(cfg, path, content, prefixo)
	vistos := map[string]bool{}
	for _, s := range sugestoes {
		if v, ok := s["label"].(string); ok {
			vistos[v] = true
		}
	}
	if len(prefixo) >= 2 {
		contagem := map[string]int{}
		for _, w := range v17PalavraRe.FindAllString(content, -1) {
			if strings.HasPrefix(w, prefixo) && w != prefixo {
				contagem[w]++
			}
		}
		palavras := make([]string, 0, len(contagem))
		for w := range contagem {
			palavras = append(palavras, w)
		}
		sort.Slice(palavras, func(i, j int) bool { return contagem[palavras[i]] > contagem[palavras[j]] })
		for _, w := range palavras {
			if !vistos[w] && len(sugestoes) < 12 {
				sugestoes = append(sugestoes, map[string]any{
					"label": w, "insert": w, "detail": "do seu código", "kind": "palavra"})
				vistos[w] = true
			}
		}
	}
	if sugestoes == nil {
		sugestoes = []map[string]any{}
	}
	return sugestoes
}

var (
	v17AutocompleteMu     sync.Mutex
	v17AutocompleteUltima time.Time
)

// v17AutocompleteIA: próxima edição por IA free, com limite de ritmo.
var v17AutocompleteIA = func(cfg *Config, path, antes, depois string) (string, string) {
	if cfg == nil || fabSemIA() {
		return "", ""
	}
	v17AutocompleteMu.Lock()
	if time.Since(v17AutocompleteUltima) < 4*time.Second {
		v17AutocompleteMu.Unlock()
		return "", "limite de ritmo do autocomplete por IA (1 a cada 4s, modelo free)"
	}
	v17AutocompleteUltima = time.Now()
	v17AutocompleteMu.Unlock()
	prompt := "Complete o código no ponto <CURSOR>. Responda SÓ com o trecho que entra no cursor (poucas linhas, sem markdown, sem explicação). Se não houver continuação óbvia, responda vazio.\nArquivo: " + path +
		"\n\n" + studioTruncate(antes, 3000) + "<CURSOR>" + studioTruncate(depois, 1000)
	cands := providerCandidates(cfg)
	if len(cands) > 2 {
		cands = cands[:2]
	}
	for _, cand := range cands {
		txt, err := fabChamarModelo(cand, prompt)
		if err == nil {
			txt = stripCodeFence(strings.TrimSpace(txt))
			if txt != "" && len(txt) <= 600 {
				return txt, "IA do FreeCode (" + presetByID(cand.ID).Name + " · " + cand.PC.Model + ")"
			}
			if txt == "" {
				return "", ""
			}
		}
	}
	return "", "IA free não respondeu agora (limite) — sugestões locais continuam"
}

/* ---------- rotas ---------- */

func registerV17CodeRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("POST /api/v17/code/diagnosticos", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if in.Path == "" {
			studioWriteError(w, 400, "Informe o arquivo pra diagnosticar.")
			return
		}
		diags, nota, err := v17DiagnosticosLSP(s.cfg, in.Path, in.Content)
		modo := "lsp"
		if err != nil {
			diags, nota = v17DiagnosticosBasicos(s.cfg, in.Path, in.Content)
			modo = "basico"
			nota = "LSP não usado: " + err.Error() + ". " + nota
		}
		writeJSON(w, map[string]any{"ok": true, "diagnosticos": diags,
			"modo": modo, "nota": nota})
	})

	mux.HandleFunc("POST /api/v17/code/autocomplete", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path    string `json:"path"`
			Content string `json:"content"`
			Cursor  int    `json:"cursor"` // posição em bytes/runas do textarea (JS: unidades UTF-16 ≈ runas no ASCII)
			ComIA   bool   `json:"comIA"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		runas := []rune(in.Content)
		cursor := in.Cursor
		if cursor < 0 {
			cursor = 0
		}
		if cursor > len(runas) {
			cursor = len(runas)
		}
		antes := string(runas[:cursor])
		depois := string(runas[cursor:])
		prefixo := ""
		if m := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*$`).FindString(antes); m != "" {
			prefixo = m
		}
		sugestoes := v17AutocompleteLocal(s.cfg, in.Path, in.Content, prefixo)
		iaTexto, iaFonte := "", ""
		if in.ComIA {
			iaTexto, iaFonte = v17AutocompleteIA(s.cfg, in.Path, antes, depois)
		}
		writeJSON(w, map[string]any{"ok": true, "sugestoes": sugestoes, "prefixo": prefixo,
			"iaTexto": iaTexto, "iaFonte": iaFonte,
			"limite": "Sugestões locais são instantâneas. A próxima edição por IA usa modelo free/Infinity com limite de ritmo (1 a cada 4s) e pode não responder no limite — Tab aceita, Esc dispensa."})
	})

	// IA na seleção do Modo Code: explicar / corrigir / melhorar.
	mux.HandleFunc("POST /api/v17/code/ia", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Acao     string `json:"acao"` // explicar|corrigir|melhorar
			Path     string `json:"path"`
			Trecho   string `json:"trecho"`
			Contexto string `json:"contexto,omitempty"`
		}
		if !studioDecode(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Trecho) == "" {
			studioWriteError(w, 400, "Selecione um trecho do código primeiro.")
			return
		}
		var system, user string
		switch in.Acao {
		case "explicar":
			system = "Você explica código em português simples, direto, sem enrolar. Diga o que o trecho faz, entrada/saída e qualquer cuidado. Não reescreva o código."
			user = "Arquivo: " + in.Path + "\n\nExplique este trecho:\n\n" + in.Trecho
		case "corrigir":
			system = ideEditSystemPrompt
			user = "Arquivo: " + in.Path + "\nCorrija bugs/erros deste trecho mantendo o comportamento certo. Devolva SÓ o trecho corrigido.\n\n" + in.Trecho
		case "melhorar":
			system = ideEditSystemPrompt
			user = "Arquivo: " + in.Path + "\nMelhore este trecho (clareza, nomes, simplicidade) sem mudar o comportamento. Devolva SÓ o trecho melhorado.\n\n" + in.Trecho
		default:
			studioWriteError(w, 400, "Ação inválida: use explicar, corrigir ou melhorar.")
			return
		}
		if in.Contexto != "" {
			user += "\n\nContexto ao redor:\n" + studioTruncate(in.Contexto, 3000)
		}
		resposta, err := callModelForEdit(s.cfg.clone(), system, user)
		if err != nil {
			studioWriteError(w, 502, "A IA free não respondeu agora: "+err.Error())
			return
		}
		out := map[string]any{"ok": true, "acao": in.Acao, "resposta": resposta,
			"aviso": "Nada foi aplicado ainda. Confira o diff e aprove pra aplicar (checkpoint guardado)."}
		if in.Acao != "explicar" {
			out["diff"] = ideDiffOrEmpty(in.Trecho, resposta)
			out["proposto"] = resposta
		}
		writeJSON(w, out)
	})
}
