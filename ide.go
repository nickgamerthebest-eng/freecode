package main

/* IDE (v0.6): árvore de arquivos, abrir/salvar no editor, busca no
   projeto, edição com IA (trecho, arquivo inteiro e Modo Design) e
   Live Preview servindo a pasta do projeto com o script do Modo
   Design injetado. Tudo restrito à pasta do projeto atual: caminho
   fora dela (inclusive via link simbólico) é recusado. */

import (
	"bytes"
	"fmt"
	"html"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	ideMaxFileBytes   = 1024 * 1024 // abrir no editor: até 1 MB
	ideMaxSearchBytes = 512 * 1024  // busca textual: arquivos até 512 KB
	ideMaxModelBytes  = 512 * 1024  // mandar pro modelo: até 512 KB
	ideTreeLimit      = 1000
	ideSearchLimit    = 200
	ideSearchFiles    = 5000
)

// ideResolve resolve um caminho relativo dentro do projeto atual.
// Devolve o absoluto, o relativo com barras "/" e erro em PT-BR se o
// caminho tentar sair da pasta (../, absoluto fora, link simbólico).
func ideResolve(s *server, rel string) (abs string, relSlash string, err error) {
	project := filepath.Clean(s.cfg.projectDir())
	if strings.TrimSpace(rel) == "" {
		rel = "."
	}
	abs, inside := resolvePath(project, rel)
	if !inside {
		return "", "", fmt.Errorf("caminho fora da pasta do projeto")
	}
	// Link simbólico dentro do projeto apontando pra fora também sai:
	// confere o destino real do caminho (ou da pasta pai, se o arquivo
	// ainda não existe, caso do salvamento de arquivo novo).
	realProject := project
	if rp, e := filepath.EvalSymlinks(project); e == nil {
		realProject = rp
	}
	check := abs
	for {
		if _, e := os.Lstat(check); e == nil {
			break
		}
		parent := filepath.Dir(check)
		if parent == check {
			break
		}
		check = parent
	}
	if realCheck, e := filepath.EvalSymlinks(check); e == nil {
		relToProject, e2 := filepath.Rel(realProject, realCheck)
		if e2 != nil || relToProject == ".." ||
			strings.HasPrefix(relToProject, ".."+string(filepath.Separator)) {
			return "", "", fmt.Errorf("caminho fora da pasta do projeto")
		}
	}
	relToProject, e := filepath.Rel(project, abs)
	if e != nil {
		return "", "", fmt.Errorf("caminho inválido")
	}
	return abs, filepath.ToSlash(relToProject), nil
}

// ideLangForPath diz a linguagem pelo nome/extensão (pra destaque no editor).
func ideLangForPath(path string) string {
	base := strings.ToLower(filepath.Base(path))
	switch base {
	case "dockerfile":
		return "dockerfile"
	case "makefile":
		return "makefile"
	case ".gitignore", ".env":
		return "text"
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(base)), ".")
	switch ext {
	case "go":
		return "go"
	case "js", "mjs", "cjs":
		return "javascript"
	case "ts", "mts", "cts":
		return "typescript"
	case "jsx":
		return "javascriptreact"
	case "tsx":
		return "typescriptreact"
	case "py":
		return "python"
	case "html", "htm":
		return "html"
	case "css":
		return "css"
	case "scss":
		return "scss"
	case "less":
		return "less"
	case "json", "jsonc":
		return "json"
	case "md", "markdown":
		return "markdown"
	case "txt", "text", "log":
		return "text"
	case "java":
		return "java"
	case "kt", "kts":
		return "kotlin"
	case "rs":
		return "rust"
	case "c", "h":
		return "c"
	case "cpp", "cc", "cxx", "hpp", "hh":
		return "cpp"
	case "cs":
		return "csharp"
	case "php":
		return "php"
	case "rb":
		return "ruby"
	case "sh", "bash", "zsh":
		return "shell"
	case "ps1", "psm1":
		return "powershell"
	case "bat", "cmd":
		return "bat"
	case "yml", "yaml":
		return "yaml"
	case "toml":
		return "toml"
	case "xml", "svg":
		return "xml"
	case "sql":
		return "sql"
	case "swift":
		return "swift"
	case "dart":
		return "dart"
	case "vue":
		return "vue"
	case "svelte":
		return "svelte"
	case "lua":
		return "lua"
	case "r":
		return "r"
	case "pl":
		return "perl"
	case "hs":
		return "haskell"
	case "ex", "exs":
		return "elixir"
	case "erl":
		return "erlang"
	case "clj":
		return "clojure"
	case "scala":
		return "scala"
	case "groovy":
		return "groovy"
	case "ini", "cfg", "conf":
		return "ini"
	case "env":
		return "text"
	}
	if ext != "" {
		return ext
	}
	return "text"
}

// ideIsBinary: NUL no começo ou UTF-8 inválido = não é texto editável.
func ideIsBinary(data []byte) bool {
	head := data
	if len(head) > 8000 {
		head = head[:8000]
	}
	if bytes.IndexByte(head, 0) >= 0 {
		return true
	}
	return !utf8.Valid(data)
}

// ideReadTextFile lê um arquivo de texto do projeto com os limites da IDE.
func ideReadTextFile(s *server, rel string, maxBytes int64) (abs, relSlash, content string, err error) {
	abs, relSlash, err = ideResolve(s, rel)
	if err != nil {
		return "", "", "", err
	}
	info, statErr := os.Stat(abs)
	if statErr != nil {
		return "", "", "", fmt.Errorf("arquivo não encontrado: %s", relSlash)
	}
	if info.IsDir() {
		return "", "", "", fmt.Errorf("%s é uma pasta, não um arquivo", relSlash)
	}
	if info.Size() > maxBytes {
		return "", "", "", fmt.Errorf("arquivo grande demais pra isso (%d KB; limite de %d KB)", info.Size()/1024, maxBytes/1024)
	}
	data, readErr := os.ReadFile(abs)
	if readErr != nil {
		return "", "", "", fmt.Errorf("não consegui ler o arquivo: %s", readErr.Error())
	}
	if ideIsBinary(data) {
		return "", "", "", fmt.Errorf("esse arquivo parece binário (imagem, executável etc.), não dá pra abrir no editor de texto")
	}
	return abs, relSlash, string(data), nil
}

// ideDiffOrEmpty garante [] em vez de null no JSON quando não há mudança.
func ideDiffOrEmpty(oldText, newText string) []DiffLine {
	diff := computeDiff(oldText, newText)
	if diff == nil {
		diff = []DiffLine{}
	}
	return diff
}

// stripCodeFence tira a cerca ```lang ... ``` se o modelo embrulhar a
// resposta inteira nela (pedimos só código, mas nem sempre obedecem).
func stripCodeFence(text string) string {
	trimmed := strings.TrimSpace(text)
	if !strings.HasPrefix(trimmed, "```") {
		return text
	}
	rest := trimmed[3:]
	if idx := strings.Index(rest, "\n"); idx >= 0 {
		rest = rest[idx+1:]
	} else {
		return text
	}
	rest = strings.TrimSpace(rest)
	if strings.HasSuffix(rest, "```") {
		rest = strings.TrimSpace(strings.TrimSuffix(rest, "```"))
		return rest
	}
	return text
}

// callModelForEdit chama o modelo atual (com fallback) sem ferramentas e
// devolve só o texto da resposta. Erro em PT-BR se nada estiver configurado.
func callModelForEdit(cfg *Config, system, user string) (string, error) {
	candidates := providerCandidatesFor(cfg, "", "")
	if len(candidates) == 0 {
		return "", fmt.Errorf("nenhum modelo configurado pra edição com IA. Conecte um provedor em Configurações → API Keys (ou use o modelo grátis sem chave) e tente de novo")
	}
	msgs := []Message{
		{Role: "system", Content: system},
		{Role: "user", Content: user},
	}
	var lastErr error
	for _, cand := range candidates {
		msg, _, err := callProvider(cand.PC, msgs, nil, effortByID(cfg.Effort), nil)
		if err != nil {
			lastErr = err
			continue
		}
		proposed := stripCodeFence(strings.TrimSpace(msg.Content))
		if proposed == "" {
			lastErr = fmt.Errorf("o modelo devolveu uma resposta vazia")
			continue
		}
		return proposed, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("o modelo não respondeu agora; tente de novo")
}

const ideEditSystemPrompt = "Você é o editor de código do FreeCode. " +
	"Responda SOMENTE com o código novo pedido, sem explicação, sem markdown, sem cerca de código (```). " +
	"Preserve a linguagem, o estilo, a indentação e os nomes já usados. " +
	"Não invente APIs nem mude nada além do que a instrução pede."

func registerIDERoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/ide/tree", func(w http.ResponseWriter, r *http.Request) {
		abs, relSlash, err := ideResolve(s, r.URL.Query().Get("path"))
		if err != nil {
			wsError(w, "Caminho fora da pasta do projeto.")
			return
		}
		info, statErr := os.Stat(abs)
		if statErr != nil || !info.IsDir() {
			wsError(w, "Essa pasta não existe no projeto.")
			return
		}
		dirEntries, readErr := os.ReadDir(abs)
		if readErr != nil {
			wsError(w, "Não consegui listar essa pasta: "+readErr.Error())
			return
		}
		type treeEntry struct {
			Name string `json:"name"`
			Path string `json:"path"`
			Dir  bool   `json:"dir"`
			Size int64  `json:"size"`
		}
		entries := make([]treeEntry, 0, len(dirEntries))
		for _, e := range dirEntries {
			if e.IsDir() && skipDirs[e.Name()] {
				continue
			}
			childRel := e.Name()
			if relSlash != "." && relSlash != "" {
				childRel = relSlash + "/" + e.Name()
			}
			var size int64
			if !e.IsDir() {
				if fi, e2 := e.Info(); e2 == nil {
					size = fi.Size()
				}
			}
			entries = append(entries, treeEntry{
				Name: e.Name(), Path: childRel, Dir: e.IsDir(), Size: size,
			})
			if len(entries) >= ideTreeLimit {
				break
			}
		}
		sort.Slice(entries, func(a, b int) bool {
			if entries[a].Dir != entries[b].Dir {
				return entries[a].Dir // pastas primeiro
			}
			return strings.ToLower(entries[a].Name) < strings.ToLower(entries[b].Name)
		})
		writeJSON(w, map[string]any{"entries": entries})
	})

	mux.HandleFunc("/api/ide/file", func(w http.ResponseWriter, r *http.Request) {
		rel := r.URL.Query().Get("path")
		if strings.TrimSpace(rel) == "" {
			wsError(w, "Informe o arquivo pra abrir.")
			return
		}
		_, relSlash, content, err := ideReadTextFile(s, rel, ideMaxFileBytes)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"path":    relSlash,
			"content": content,
			"lang":    ideLangForPath(relSlash),
			"size":    len(content),
		})
	})

	mux.HandleFunc("/api/ide/write", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Path    string `json:"path"`
			Content string `json:"content"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Path) == "" {
			wsError(w, "Informe o arquivo e o conteúdo pra salvar.")
			return
		}
		abs, relSlash, err := ideResolve(s, in.Path)
		if err != nil {
			wsError(w, "Caminho fora da pasta do projeto; não salvei nada.")
			return
		}
		if info, statErr := os.Stat(abs); statErr == nil && info.IsDir() {
			wsError(w, relSlash+" é uma pasta, não um arquivo.")
			return
		}
		old := ""
		perm := os.FileMode(0o644)
		if data, readErr := os.ReadFile(abs); readErr == nil {
			old = string(data)
		}
		if info, statErr := os.Stat(abs); statErr == nil {
			perm = info.Mode().Perm()
		}
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			wsError(w, "Não consegui preparar a pasta do arquivo: "+err.Error())
			return
		}
		// Salvamento do usuário no editor: grava direto (é ação dele),
		// mas registra checkpoint antes pra dar pra desfazer.
		cs := &checkpointSession{}
		cs.record(abs)
		if err := os.WriteFile(abs, []byte(in.Content), perm); err != nil {
			wsError(w, "Não consegui salvar o arquivo: "+err.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok":   true,
			"diff": ideDiffOrEmpty(old, in.Content),
		})
	})

	mux.HandleFunc("/api/ide/search", func(w http.ResponseWriter, r *http.Request) {
		type searchHit struct {
			Path string `json:"path"`
			Line int    `json:"line"`
			Text string `json:"text"`
		}
		results := []searchHit{}
		query := strings.TrimSpace(r.URL.Query().Get("q"))
		if query == "" {
			writeJSON(w, map[string]any{"results": results})
			return
		}
		project := filepath.Clean(s.cfg.projectDir())
		lowerQuery := strings.ToLower(query)
		filesScanned := 0
		_ = filepath.WalkDir(project, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if d.IsDir() {
				if path != project && skipDirs[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if filesScanned >= ideSearchFiles || len(results) >= ideSearchLimit {
				return filepath.SkipAll
			}
			info, infoErr := d.Info()
			if infoErr != nil || info.Size() > ideMaxSearchBytes {
				return nil
			}
			filesScanned++
			data, readErr := os.ReadFile(path)
			if readErr != nil || ideIsBinary(data) {
				return nil
			}
			rel, relErr := filepath.Rel(project, path)
			if relErr != nil {
				return nil
			}
			relSlash := filepath.ToSlash(rel)
			lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			for i, line := range lines {
				if strings.Contains(strings.ToLower(line), lowerQuery) {
					results = append(results, searchHit{
						Path: relSlash,
						Line: i + 1,
						Text: truncateRunes(strings.TrimSpace(line), 300),
					})
					if len(results) >= ideSearchLimit {
						return filepath.SkipAll
					}
				}
			}
			return nil
		})
		writeJSON(w, map[string]any{"results": results})
	})

	mux.HandleFunc("/api/ide/ai-edit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Path        string `json:"path"`
			Selection   string `json:"selection"`
			Instruction string `json:"instruction"`
			Full        bool   `json:"full"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Path) == "" {
			wsError(w, "Informe o arquivo pra editar com IA.")
			return
		}
		if strings.TrimSpace(in.Instruction) == "" {
			wsError(w, "Diga o que a IA deve mudar (a instrução).")
			return
		}
		_, relSlash, content, err := ideReadTextFile(s, in.Path, ideMaxModelBytes)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		lang := ideLangForPath(relSlash)
		var original, userPrompt string
		if in.Full {
			original = content
			userPrompt = fmt.Sprintf(
				"Arquivo: %s (linguagem: %s)\nInstrução: %s\n\n"+
					"Reescreva o arquivo INTEIRO aplicando a instrução e devolva só o arquivo inteiro novo.\n\n"+
					"----- arquivo atual -----\n%s\n----- fim do arquivo -----",
				relSlash, lang, strings.TrimSpace(in.Instruction), content)
		} else {
			if strings.TrimSpace(in.Selection) == "" {
				wsError(w, "Selecione um trecho do código pra IA editar (ou peça a edição do arquivo inteiro).")
				return
			}
			original = in.Selection
			userPrompt = fmt.Sprintf(
				"Arquivo: %s (linguagem: %s)\nInstrução: %s\n\n"+
					"Substitua o trecho selecionado aplicando a instrução e devolva SÓ o trecho novo "+
					"(ele entra no lugar do trecho atual; não devolva o arquivo inteiro).\n\n"+
					"----- trecho selecionado -----\n%s\n----- fim do trecho -----",
				relSlash, lang, strings.TrimSpace(in.Instruction), in.Selection)
		}
		// Não grava nada: a aprovação/aplicação é na UI via /api/ide/write.
		proposed, modelErr := callModelForEdit(s.cfg.clone(), ideEditSystemPrompt, userPrompt)
		if modelErr != nil {
			wsError(w, modelErr.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok":       true,
			"path":     relSlash,
			"proposed": proposed,
			"diff":     ideDiffOrEmpty(original, proposed),
		})
	})

	mux.HandleFunc("/api/ide/design-edit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			Path        string `json:"path"`
			Element     string `json:"element"`
			Instruction string `json:"instruction"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.Path) == "" {
			wsError(w, "Informe o arquivo da página pra editar no Modo Design.")
			return
		}
		if strings.TrimSpace(in.Element) == "" {
			wsError(w, "Clique num elemento da prévia primeiro (Modo Design).")
			return
		}
		if strings.TrimSpace(in.Instruction) == "" {
			wsError(w, "Diga o que mudar nesse elemento (a instrução).")
			return
		}
		_, relSlash, content, err := ideReadTextFile(s, in.Path, ideMaxModelBytes)
		if err != nil {
			wsError(w, err.Error())
			return
		}
		userPrompt := fmt.Sprintf(
			"Arquivo: %s (linguagem: %s)\n"+
				"Elemento clicado na prévia (Modo Design): %s\n"+
				"Instrução: %s\n\n"+
				"Aplique a instrução SOMENTE nesse elemento (mude o mínimo possível no resto) "+
				"e devolva o arquivo INTEIRO alterado, só o código.\n\n"+
				"----- arquivo atual -----\n%s\n----- fim do arquivo -----",
			relSlash, ideLangForPath(relSlash),
			strings.TrimSpace(in.Element), strings.TrimSpace(in.Instruction), content)
		// Não grava nada: a aprovação/aplicação é na UI via /api/ide/write.
		proposed, modelErr := callModelForEdit(s.cfg.clone(), ideEditSystemPrompt, userPrompt)
		if modelErr != nil {
			wsError(w, modelErr.Error())
			return
		}
		writeJSON(w, map[string]any{
			"ok":       true,
			"path":     relSlash,
			"proposed": proposed,
			"diff":     ideDiffOrEmpty(content, proposed),
		})
	})

	// Live Preview: arquivos estáticos da pasta do projeto.
	mux.HandleFunc("/preview", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/preview/", http.StatusFound)
	})
	mux.HandleFunc("/preview/", func(w http.ResponseWriter, r *http.Request) {
		previewServe(s, w, r)
	})
}

// previewContentType: tipos certos pros arquivos comuns de um site,
// com charset nos textos; o resto cai no mime do sistema.
func previewContentType(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".html", ".htm":
		return "text/html; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".js", ".mjs":
		return "text/javascript; charset=utf-8"
	case ".json":
		return "application/json; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".ico":
		return "image/x-icon"
	case ".txt", ".md":
		return "text/plain; charset=utf-8"
	case ".xml":
		return "application/xml; charset=utf-8"
	case ".wasm":
		return "application/wasm"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	case ".woff":
		return "font/woff"
	case ".woff2":
		return "font/woff2"
	}
	if ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(path))); ct != "" {
		return ct
	}
	return "application/octet-stream"
}

// designModeScript é injetado nas páginas HTML da prévia. Fica desligado
// até a UI mandar postMessage {type:"fc-design-on"}; ligado, o clique
// num elemento destaca ele e avisa a janela pai com
// {type:"fc-design-pick", selector, tag, text, classes}.
const designModeScript = `<script>
(function () {
  if (window.__fcDesignInstalled) return;
  window.__fcDesignInstalled = true;
  window.__fcDesign = false;
  var highlighted = null;
  var prevOutline = "";
  var prevOffset = "";
  function clearHighlight() {
    if (highlighted) {
      highlighted.style.outline = prevOutline;
      highlighted.style.outlineOffset = prevOffset;
      highlighted = null;
    }
  }
  function selectorFor(el) {
    var parts = [];
    var node = el;
    while (node && node.nodeType === 1 && parts.length < 5) {
      var part = node.tagName.toLowerCase();
      if (node.id) {
        part += "#" + node.id;
        parts.unshift(part);
        break;
      }
      if (typeof node.className === "string" && node.className.trim()) {
        var classes = node.className.trim().split(/\s+/).slice(0, 3);
        part += "." + classes.join(".");
      }
      var parent = node.parentElement;
      if (parent) {
        var sameTag = [];
        for (var i = 0; i < parent.children.length; i++) {
          if (parent.children[i].tagName === node.tagName) sameTag.push(parent.children[i]);
        }
        if (sameTag.length > 1) {
          part += ":nth-of-type(" + (sameTag.indexOf(node) + 1) + ")";
        }
      }
      parts.unshift(part);
      node = parent;
    }
    return parts.join(" > ");
  }
  window.addEventListener("message", function (event) {
    var data = event.data || {};
    if (data.type === "fc-design-on") {
      window.__fcDesign = true;
    } else if (data.type === "fc-design-off") {
      window.__fcDesign = false;
      clearHighlight();
    }
  });
  document.addEventListener("click", function (event) {
    if (!window.__fcDesign) return;
    var el = event.target;
    if (!el || el.nodeType !== 1) return;
    event.preventDefault();
    event.stopPropagation();
    clearHighlight();
    highlighted = el;
    prevOutline = el.style.outline || "";
    prevOffset = el.style.outlineOffset || "";
    el.style.outline = "2px solid #7c3aed";
    el.style.outlineOffset = "2px";
    var text = (el.innerText || el.textContent || "").trim().replace(/\s+/g, " ").slice(0, 80);
    var classes = typeof el.className === "string" ? el.className.trim() : "";
    window.parent.postMessage({
      type: "fc-design-pick",
      selector: selectorFor(el),
      tag: el.tagName.toLowerCase(),
      text: text,
      classes: classes
    }, "*");
  }, true);
})();
</script>`

// injectDesignScript coloca o script do Modo Design antes de </body>
// (ou de </html>, ou no fim, se a página não tiver essas tags).
func injectDesignScript(page []byte) []byte {
	lower := bytes.ToLower(page)
	for _, marker := range []string{"</body>", "</html>"} {
		if idx := bytes.LastIndex(lower, []byte(marker)); idx >= 0 {
			out := make([]byte, 0, len(page)+len(designModeScript)+1)
			out = append(out, page[:idx]...)
			out = append(out, designModeScript...)
			out = append(out, '\n')
			out = append(out, page[idx:]...)
			return out
		}
	}
	out := make([]byte, 0, len(page)+len(designModeScript)+1)
	out = append(out, page...)
	out = append(out, '\n')
	out = append(out, designModeScript...)
	return out
}

// previewServe serve /preview/<caminho> de dentro da pasta do projeto.
func previewServe(s *server, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	rel := strings.TrimPrefix(r.URL.Path, "/preview/")
	abs, relSlash, err := ideResolve(s, rel)
	if err != nil {
		http.Error(w, "Caminho fora da pasta do projeto.", http.StatusForbidden)
		return
	}
	info, statErr := os.Stat(abs)
	if statErr != nil {
		http.Error(w, "Não achei esse arquivo no projeto: "+relSlash, http.StatusNotFound)
		return
	}
	if info.IsDir() {
		index := filepath.Join(abs, "index.html")
		if indexInfo, e := os.Stat(index); e == nil && !indexInfo.IsDir() {
			previewServeFile(w, r, index, indexInfo)
			return
		}
		previewListing(w, r, abs, relSlash)
		return
	}
	previewServeFile(w, r, abs, info)
}

func previewServeFile(w http.ResponseWriter, r *http.Request, abs string, info os.FileInfo) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", previewContentType(abs))
	ext := strings.ToLower(filepath.Ext(abs))
	if (ext == ".html" || ext == ".htm") && info.Size() <= 5*1024*1024 {
		data, err := os.ReadFile(abs)
		if err != nil {
			http.Error(w, "Não consegui ler essa página.", http.StatusInternalServerError)
			return
		}
		page := injectDesignScript(data)
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(page)))
		if r.Method != http.MethodHead {
			_, _ = w.Write(page)
		}
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		http.Error(w, "Não consegui abrir esse arquivo.", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	http.ServeContent(w, r, filepath.Base(abs), info.ModTime(), f)
}

// previewListing: pasta sem index.html vira uma listagem simples.
func previewListing(w http.ResponseWriter, r *http.Request, abs, relSlash string) {
	entries, err := os.ReadDir(abs)
	if err != nil {
		http.Error(w, "Não consegui listar essa pasta.", http.StatusInternalServerError)
		return
	}
	sort.Slice(entries, func(a, b int) bool {
		if entries[a].IsDir() != entries[b].IsDir() {
			return entries[a].IsDir()
		}
		return strings.ToLower(entries[a].Name()) < strings.ToLower(entries[b].Name())
	})
	title := "Prévia do projeto"
	if relSlash != "." && relSlash != "" {
		title = "Prévia: " + relSlash
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html lang=\"pt-BR\">\n<head><meta charset=\"utf-8\">")
	b.WriteString("<title>" + html.EscapeString(title) + "</title></head>\n<body>\n")
	b.WriteString("<h1>" + html.EscapeString(title) + "</h1>\n<ul>\n")
	if relSlash != "." && relSlash != "" {
		b.WriteString("<li><a href=\"../\">../ (pasta acima)</a></li>\n")
	}
	for _, e := range entries {
		if e.IsDir() && skipDirs[e.Name()] {
			continue
		}
		href := url.PathEscape(e.Name())
		label := e.Name()
		if e.IsDir() {
			href += "/"
			label += "/"
		}
		b.WriteString("<li><a href=\"" + href + "\">" + html.EscapeString(label) + "</a></li>\n")
	}
	b.WriteString("</ul>\n</body>\n</html>\n")
	page := injectDesignScript([]byte(b.String()))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(page)))
	if r.Method != http.MethodHead {
		_, _ = w.Write(page)
	}
}
