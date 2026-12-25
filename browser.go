package main

/* Navegador do agente (v0.6): abre uma página pública http/https,
   extrai título, texto legível e links, e guarda como página atual
   pra UI mostrar. Mesma proteção SSRF do web_fetch (validatePublicURL
   de webtools.go, inclusive nos redirecionamentos): nunca rede local
   ou privada. Sem cofre de senhas: não guarda login, não preenche
   formulário e não mantém cookies entre páginas. */

import (
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type browserLink struct {
	Text string `json:"text"`
	Href string `json:"href"`
}

// browserPage é a página atual do navegador do agente.
type browserPage struct {
	URL   string        `json:"url"`
	Title string        `json:"title"`
	Text  string        `json:"text"`
	Links []browserLink `json:"links"`
}

var (
	browserMu      sync.Mutex
	browserCurrent *browserPage
)

func setBrowserCurrent(page *browserPage) {
	browserMu.Lock()
	defer browserMu.Unlock()
	cp := *page
	cp.Links = append([]browserLink(nil), page.Links...)
	browserCurrent = &cp
}

func getBrowserCurrent() *browserPage {
	browserMu.Lock()
	defer browserMu.Unlock()
	if browserCurrent == nil {
		return nil
	}
	cp := *browserCurrent
	cp.Links = append([]browserLink(nil), browserCurrent.Links...)
	return &cp
}

var (
	browserTitleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)
	browserLinkRe  = regexp.MustCompile(`(?is)<a\b[^>]*?\bhref\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))[^>]*>(.*?)</a>`)
)

const (
	browserMaxTextChars = 20000
	browserMaxLinks     = 60
	browserMaxBodyBytes = 2 * 1024 * 1024
)

// parseBrowserPage extrai título, texto legível e links absolutos do HTML.
// Função pura (sem rede) pra dar pra testar sem internet.
func parseBrowserPage(finalURL, body string) *browserPage {
	page := &browserPage{URL: finalURL, Links: []browserLink{}}
	if m := browserTitleRe.FindStringSubmatch(body); m != nil {
		page.Title = truncateRunes(strings.TrimSpace(stripHTML(m[1])), 300)
	}
	page.Text = truncateRunes(stripHTML(body), browserMaxTextChars)

	base, _ := url.Parse(finalURL)
	seen := map[string]bool{}
	for _, m := range browserLinkRe.FindAllStringSubmatch(body, -1) {
		href := m[1]
		if href == "" {
			href = m[2]
		}
		if href == "" {
			href = m[3]
		}
		href = strings.TrimSpace(html.UnescapeString(href))
		lower := strings.ToLower(href)
		if href == "" || strings.HasPrefix(href, "#") ||
			strings.HasPrefix(lower, "javascript:") ||
			strings.HasPrefix(lower, "mailto:") ||
			strings.HasPrefix(lower, "tel:") ||
			strings.HasPrefix(lower, "data:") {
			continue
		}
		abs := href
		if base != nil {
			if ref, err := url.Parse(href); err == nil {
				abs = base.ResolveReference(ref).String()
			}
		}
		if !strings.HasPrefix(abs, "http://") && !strings.HasPrefix(abs, "https://") {
			continue
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		text := strings.TrimSpace(stripHTML(m[4]))
		if text == "" {
			text = abs
		}
		page.Links = append(page.Links, browserLink{
			Text: truncateRunes(text, 120),
			Href: abs,
		})
		if len(page.Links) >= browserMaxLinks {
			break
		}
	}
	return page
}

// fetchBrowserPage busca a página com a mesma proteção SSRF do web_fetch
// e devolve o conteúdo extraído. Erro em PT-BR, pronto pra UI/modelo.
func fetchBrowserPage(raw string) (*browserPage, error) {
	if ok, why := browserDomainAllowed(raw); !ok {
		return nil, fmt.Errorf("domínio bloqueado pela sua política do navegador: %s", why)
	}
	u, err := validatePublicURL(raw)
	if err != nil {
		return nil, fmt.Errorf("endereço bloqueado: %s. O navegador do agente só abre páginas públicas http/https (nunca rede local)", err.Error())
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
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("URL inválida: %s", err.Error())
	}
	req.Header.Set("User-Agent", browserUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5")
	req.Header.Set("Accept-Language", "pt-BR,pt;q=0.9,en;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("não consegui abrir a página: %s", err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("a página respondeu HTTP %d", resp.StatusCode)
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if ct != "" && !strings.Contains(ct, "text/") &&
		!strings.Contains(ct, "json") && !strings.Contains(ct, "xml") {
		return nil, fmt.Errorf("esse endereço não é uma página de texto (%s); não vou baixar binário", resp.Header.Get("Content-Type"))
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, browserMaxBodyBytes))
	finalURL := u.String()
	if resp.Request != nil && resp.Request.URL != nil {
		finalURL = resp.Request.URL.String()
	}
	clean, _ := stripAds(string(body)) // bloqueia anúncios/rastreadores conhecidos
	page := parseBrowserPage(finalURL, clean)
	if page.Text == "" && page.Title == "" {
		return nil, fmt.Errorf("a página não tinha texto legível (pode ser um app que só monta no navegador com JavaScript)")
	}
	setBrowserCurrent(page)
	return page, nil
}

// browserPageResponse monta a resposta JSON do contrato.
func browserPageResponse(page *browserPage) map[string]any {
	links := page.Links
	if links == nil {
		links = []browserLink{}
	}
	return map[string]any{
		"ok":    true,
		"url":   page.URL,
		"title": page.Title,
		"text":  page.Text,
		"links": links,
	}
}

func registerBrowserRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/browser/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			wsError(w, "Método não suportado aqui.")
			return
		}
		var in struct {
			URL string `json:"url"`
		}
		if !decodeJSONBody(w, r, &in) || strings.TrimSpace(in.URL) == "" {
			wsError(w, "Informe o endereço da página pra abrir.")
			return
		}
		page, err := fetchBrowserPage(strings.TrimSpace(in.URL))
		if err != nil {
			wsError(w, err.Error())
			return
		}
		writeJSON(w, browserPageResponse(page))
	})

	mux.HandleFunc("/api/browser/state", func(w http.ResponseWriter, r *http.Request) {
		page := getBrowserCurrent()
		if page == nil {
			writeJSON(w, map[string]any{"ok": false})
			return
		}
		writeJSON(w, browserPageResponse(page))
	})
}

// browserToolDef é a ferramenta browser_open do agente.
func browserToolDef() ToolDef {
	return toolDef("browser_open",
		"Abre uma página pública http/https no navegador do agente e lê o conteúdo "+
			"(título, texto e links). Pede aprovação do usuário antes de abrir. "+
			"Não acessa rede local, não faz login e não guarda senhas nem cookies. "+
			"Use pra ler documentação e páginas que o usuário indicar; cite a fonte.",
		map[string]any{
			"url": map[string]any{
				"type":        "string",
				"description": "Endereço completo da página (https://...)",
			},
		}, []string{"url"})
}

// runBrowserTool executa o browser_open: aprovação primeiro, busca depois.
func runBrowserTool(cfg *Config, args map[string]any, approve Approver) string {
	rawURL, _ := args["url"].(string)
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "Informe a URL da página pra abrir no navegador do agente."
	}
	if approve == nil || !approve(ApprovalRequest{
		Kind:   "browser",
		Title:  "Abrir no navegador do agente",
		Detail: rawURL,
		Inside: true,
	}) {
		return "O usuário negou abrir essa página no navegador do agente. Continue sem ela e avise que não confirmou o conteúdo da página."
	}
	page, err := fetchBrowserPage(rawURL)
	if err != nil {
		return "Não consegui abrir a página no navegador do agente: " + err.Error()
	}
	var b strings.Builder
	if page.Title != "" {
		b.WriteString("Título: " + page.Title + "\n")
	}
	b.WriteString("Fonte: " + page.URL + "\n\n")
	b.WriteString(page.Text)
	if len(page.Links) > 0 {
		b.WriteString("\n\nLinks da página:\n")
		for i, link := range page.Links {
			b.WriteString(fmt.Sprintf("%d. %s — %s\n", i+1, link.Text, link.Href))
		}
	}
	return truncateRunes(b.String(), 24000)
}
