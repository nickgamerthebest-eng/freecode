package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"
)

/* Ferramentas web do agente: busca pública sem chave (DuckDuckGo Lite,
   testado de verdade) e leitura de páginas com proteção contra rede
   local/privada (SSRF). */

func webToolDefs() []ToolDef {
	str := map[string]any{"type": "string"}
	return []ToolDef{
		toolDef("web_search", "Busca na web (público, sem chave) e devolve resultados com links. Use AUTOMATICAMENTE quando a pergunta depender de informação atual/externa (preço, notícia, versão, documentação, fato verificável) e cite as fontes com links na resposta; se não confirmar, diga que não confirmou.", map[string]any{
			"query": str,
		}, []string{"query"}),
		toolDef("web_fetch", "Lê o texto de uma página http/https pública (não acessa rede local). Devolve o texto extraído.", map[string]any{
			"url": str,
		}, []string{"url"}),
	}
}

var (
	ddgLinkRe    = regexp.MustCompile(`(?s)<a[^>]+class='result-link'[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	ddgSnippetRe = regexp.MustCompile(`(?s)<td class='result-snippet'>(.*?)</td>`)
	tagRe        = regexp.MustCompile(`(?s)<[^>]+>`)
	scriptRe     = regexp.MustCompile(`(?is)<(script|style|noscript|svg)[^>]*>.*?</(script|style|noscript|svg)>`)
	spaceRe      = regexp.MustCompile(`[ \t]+`)
	blankRe      = regexp.MustCompile(`\n{3,}`)
)

func stripHTML(s string) string {
	s = scriptRe.ReplaceAllString(s, " ")
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	lines := strings.Split(s, "\n")
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return strings.TrimSpace(blankRe.ReplaceAllString(strings.Join(lines, "\n"), "\n\n"))
}

const browserUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36"

type searchResult struct{ Title, URL, Snippet string }

func fetchSearchPage(endpoint string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	return string(body)
}

var (
	bingTitleRe   = regexp.MustCompile(`(?s)<h2[^>]*><a[^>]+href="([^"]+)"[^>]*>(.*?)</a>`)
	bingSnippetRe = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
)

func parseBing(body string) []searchResult {
	var out []searchResult
	blocks := strings.Split(body, `class="b_algo"`)
	for _, block := range blocks[1:] {
		m := bingTitleRe.FindStringSubmatch(block)
		if m == nil {
			continue
		}
		href := html.UnescapeString(m[1])
		// Bing embrulha o link em /ck/a?...&u=a1<base64url>
		if u, err := url.Parse(href); err == nil {
			if enc := u.Query().Get("u"); strings.HasPrefix(enc, "a1") {
				if dec, err := base64.RawURLEncoding.DecodeString(enc[2:]); err == nil {
					href = string(dec)
				}
			}
		}
		snippet := ""
		if sm := bingSnippetRe.FindStringSubmatch(block); sm != nil {
			snippet = stripHTML(sm[1])
		}
		out = append(out, searchResult{stripHTML(m[2]), href, snippet})
		if len(out) >= 6 {
			break
		}
	}
	return out
}

func parseDDG(body string) []searchResult {
	links := ddgLinkRe.FindAllStringSubmatch(body, -1)
	snippets := ddgSnippetRe.FindAllStringSubmatch(body, -1)
	var out []searchResult
	for i, l := range links {
		if i >= 6 {
			break
		}
		href := html.UnescapeString(l[1])
		if u, err := url.Parse(href); err == nil {
			if real := u.Query().Get("uddg"); real != "" {
				href = real
			}
		}
		snippet := ""
		if i < len(snippets) {
			snippet = stripHTML(snippets[i][1])
		}
		out = append(out, searchResult{stripHTML(l[2]), href, snippet})
	}
	return out
}

// webSearchResults: busca estruturada (v1.6 Pesquisa profunda reusa).
// Devolve resultados + nota honesta quando caiu pra reserva.
func webSearchResults(query string) ([]searchResult, string) {
	var results []searchResult
	if endpoint := os.Getenv("FREECODE_SEARCH_URL"); endpoint != "" {
		// só pra testes (mock local)
		body := fetchSearchPage(strings.Replace(endpoint, "%s", url.QueryEscape(query), 1))
		results = parseBing(body)
		if len(results) == 0 {
			results = parseDDG(body)
		}
	} else {
		results = parseBing(fetchSearchPage("https://www.bing.com/search?q=" + url.QueryEscape(query)))
		if len(results) == 0 {
			results = parseDDG(fetchSearchPage("https://lite.duckduckgo.com/lite/?q=" + url.QueryEscape(query)))
		}
	}
	note := ""
	if len(results) == 0 {
		// Motores de busca às vezes bloqueiam IPs de datacenter. Reserva
		// honesta: Wikipédia + DuckDuckGo Instant Answers (APIs públicas).
		results = wikiSearch(query)
		note = " (motores de busca não responderam; resultados da Wikipédia/DuckDuckGo — cite as fontes)"
	}
	return results, note
}

// webSearch: busca pública sem chave. Bing primeiro (responde de forma
// consistente), DuckDuckGo Lite como reserva.
func webSearch(query string) string {
	results, note := webSearchResults(query)
	if len(results) == 0 {
		return "A busca não devolveu resultados agora pra: " + query + ". Responda com o que sabe, avisando que não confirmou na web."
	}
	var b strings.Builder
	b.WriteString("Resultados da web pra \"" + query + "\"" + note + " (cite as fontes com os links):\n")
	for i, r := range results {
		b.WriteString(fmt.Sprintf("\n%d. %s\n   %s\n   %s\n", i+1, r.Title, r.URL, truncate(r.Snippet, 300)))
	}
	return truncate(b.String(), 8000)
}

// wikiSearch: reserva enciclopédica via APIs públicas sem chave
// (Wikipédia PT/EN + DuckDuckGo Instant Answers).
func wikiSearch(query string) []searchResult {
	var out []searchResult
	for _, lang := range []string{"pt", "en"} {
		endpoint := "https://" + lang + ".wikipedia.org/w/api.php?action=opensearch&limit=5&format=json&search=" + url.QueryEscape(query)
		body := fetchSearchPage(endpoint)
		var parsed []json.RawMessage
		if json.Unmarshal([]byte(body), &parsed) != nil || len(parsed) < 4 {
			continue
		}
		var titles, descs, urls []string
		_ = json.Unmarshal(parsed[1], &titles)
		_ = json.Unmarshal(parsed[2], &descs)
		_ = json.Unmarshal(parsed[3], &urls)
		for i := range titles {
			if i >= len(urls) {
				break
			}
			desc := ""
			if i < len(descs) {
				desc = descs[i]
			}
			out = append(out, searchResult{titles[i] + " (Wikipédia " + strings.ToUpper(lang) + ")", urls[i], desc})
		}
		if len(out) >= 4 {
			break
		}
	}
	// DuckDuckGo Instant Answers
	body := fetchSearchPage("https://api.duckduckgo.com/?format=json&no_html=1&q=" + url.QueryEscape(query))
	var ia struct {
		AbstractText string `json:"AbstractText"`
		AbstractURL  string `json:"AbstractURL"`
		Heading      string `json:"Heading"`
	}
	if json.Unmarshal([]byte(body), &ia) == nil && ia.AbstractText != "" && ia.AbstractURL != "" {
		out = append([]searchResult{{ia.Heading + " (DuckDuckGo)", ia.AbstractURL, ia.AbstractText}}, out...)
	}
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// validatePublicURL: só http/https e nunca rede local/privada.
func validatePublicURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("URL inválida")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("só http/https")
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") || strings.HasSuffix(strings.ToLower(host), ".local") {
		return nil, fmt.Errorf("rede local bloqueada")
	}
	ips, err := net.DefaultResolver.LookupIP(context.Background(), "ip", host)
	if err != nil {
		return nil, fmt.Errorf("não consegui resolver o endereço")
	}
	for _, ip := range ips {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
			return nil, fmt.Errorf("rede local/privada bloqueada")
		}
	}
	return u, nil
}

func webFetch(raw string) string {
	u, err := validatePublicURL(raw)
	if err != nil {
		return "Leitura bloqueada: " + err.Error() + ". O web_fetch só lê páginas públicas http/https (nunca rede local)."
	}
	client := &http.Client{
		Timeout: 25 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("redirecionamentos demais")
			}
			_, err := validatePublicURL(req.URL.String())
			return err
		},
	}
	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return "Erro: " + err.Error()
	}
	req.Header.Set("User-Agent", browserUA)
	resp, err := client.Do(req)
	if err != nil {
		return "Não consegui ler a página: " + err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Sprintf("A página respondeu HTTP %d.", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if ct != "" && !strings.Contains(ct, "text/") && !strings.Contains(ct, "json") && !strings.Contains(ct, "xml") {
		return "Esse endereço não é uma página de texto (" + ct + "); não vou baixar binário."
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	text := stripHTML(string(body))
	if text == "" {
		return "A página não tinha texto legível (pode ser um app que só monta no navegador)."
	}
	return "Fonte: " + u.String() + "\n\n" + truncate(text, 12000)
}

func runWebTool(name string, args map[string]any, env *toolEnv) string {
	get := func(k string) string {
		if v, ok := args[k].(string); ok {
			return v
		}
		return ""
	}
	detail := get("query")
	if name == "web_fetch" {
		detail = get("url")
	}
	if !env.approve(ApprovalRequest{Kind: "web", Title: "Usar a web (" + name + ")", Detail: detail, Inside: true}) {
		return "Usuário negou o acesso à web. Responda sem buscar, avisando que não confirmou na web."
	}
	if name == "web_search" {
		return webSearch(get("query"))
	}
	return webFetch(get("url"))
}

var webURLRe = regexp.MustCompile(`https?://[^\s)\]]+`)

// webResearchNote: aviso pra UI de que pesquisou, com as fontes achadas.
func webResearchNote(tool, result string) string {
	urls := webURLRe.FindAllString(result, -1)
	seen := map[string]bool{}
	var uniq []string
	for _, u := range urls {
		u = strings.TrimRight(u, ".,;")
		if !seen[u] {
			seen[u] = true
			uniq = append(uniq, u)
		}
		if len(uniq) >= 4 {
			break
		}
	}
	if len(uniq) == 0 {
		return "Pesquisei na internet, mas não consegui confirmar com fontes agora — a resposta avisa isso em vez de inventar."
	}
	return "Pesquisei na internet. Fontes: " + strings.Join(uniq, " · ")
}
