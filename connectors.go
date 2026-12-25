package main

/* Conectores (v0.7): catálogo de serviços externos que o usuário conecta
   colando token/senha de app (sem OAuth próprio — o FreeCode não tem
   servidor pra guardar client_secret; nos serviços Google o token vem do
   OAuth Playground e expira, isso é declarado na ajuda de cada um).

   Segredos ficam SÓ em ~/.freecode/connectors.json (0600) e nunca voltam
   em rota, log ou erro (connScrub). Permissão por conector: "read" lê,
   "act" lê e age — e agir SEMPRE passa pela aprovação do usuário
   (kind "connector"; o "Sempre permitir" é tratado fora, no approver).

   A base de cada API pode ser sobrescrita por
   FREECODE_CONNECTOR_BASE_<ID> (id em maiúsculas, "-" vira "_") — usado
   pelos testes com mock local; com override, o guarda SSRF não se aplica
   àquela base (é escolha explícita de quem configurou o ambiente). */

import (
	"bufio"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/smtp"
	"net/url"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type connectorField struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Secret      bool   `json:"secret,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
	Optional    bool   `json:"optional,omitempty"`
}

type connectorDef struct {
	ID        string           `json:"id"`
	Name      string           `json:"name"`
	Category  string           `json:"category"`
	Desc      string           `json:"desc"`
	AuthKind  string           `json:"authKind"` // token|app-password|imap|api-key|none|local
	Fields    []connectorField `json:"fields"`
	HelpSteps []string         `json:"helpSteps"`
	HelpURL   string           `json:"helpURL,omitempty"`
	CanRead   bool             `json:"canRead"`
	CanAct    bool             `json:"canAct"`
	ReadActs  []string         `json:"readActions"`
	ActActs   []string         `json:"actActions"`
	LimitNote string           `json:"limitNote,omitempty"`
}

func connF(key, label, ph string) connectorField {
	return connectorField{Key: key, Label: label, Placeholder: ph}
}
func connFS(key, label, ph string) connectorField {
	return connectorField{Key: key, Label: label, Secret: true, Placeholder: ph}
}
func connFO(key, label, ph string) connectorField {
	return connectorField{Key: key, Label: label, Placeholder: ph, Optional: true}
}

var googleTokenHelp = []string{
	"Abra o OAuth Playground (link abaixo) e faça login com sua conta Google.",
	"À esquerda, escolha a API e o escopo indicados e clique em Authorize APIs.",
	"Clique em Exchange authorization code for tokens e copie o Access token.",
	"Cole o token aqui. Ele expira em cerca de 1 hora: quando parar, gere outro e reconecte (o FreeCode não tem servidor pra renovar sozinho).",
}

var connectorCatalog = []connectorDef{
	{ID: "gmail", Name: "Gmail", Category: "E-mail", AuthKind: "app-password",
		Desc:      "Ler e enviar e-mail do Gmail por IMAP/SMTP com senha de app",
		Fields:    []connectorField{connF("email", "Seu e-mail", "voce@gmail.com"), connFS("appPassword", "Senha de app (16 letras)", "xxxx xxxx xxxx xxxx")},
		HelpSteps: []string{"Ative a verificação em duas etapas na conta Google.", "Em myaccount.google.com/apppasswords, crie uma senha de app chamada FreeCode.", "Cole o e-mail e a senha de app aqui (não é a senha normal da conta)."},
		HelpURL:   "https://myaccount.google.com/apppasswords",
		CanRead:   true, CanAct: true, ReadActs: []string{"list_recent", "search"}, ActActs: []string{"send"}},
	{ID: "email-imap", Name: "E-mail (IMAP genérico)", Category: "E-mail", AuthKind: "imap",
		Desc: "Qualquer e-mail com IMAP/SMTP (Outlook, Yahoo, provedor próprio)",
		Fields: []connectorField{connF("email", "E-mail / usuário", "voce@empresa.com"), connFS("password", "Senha ou senha de app", ""),
			connF("imapHost", "Servidor IMAP", "imap.exemplo.com"), connFO("imapPort", "Porta IMAP (993 SSL, 143 sem)", "993"),
			connF("smtpHost", "Servidor SMTP", "smtp.exemplo.com"), connFO("smtpPort", "Porta SMTP", "587")},
		HelpSteps: []string{"Pegue os endereços IMAP/SMTP na ajuda do seu provedor de e-mail.", "Se o provedor pedir, gere uma senha de app em vez de usar a senha da conta."},
		CanRead:   true, CanAct: true, ReadActs: []string{"list_recent", "search"}, ActActs: []string{"send"}},
	{ID: "google-drive", Name: "Google Drive", Category: "Google", AuthKind: "token",
		Desc:      "Listar e buscar arquivos do Drive (token do OAuth Playground, escopo drive.readonly)",
		Fields:    []connectorField{connFS("token", "Access token do Google", "ya29.…")},
		HelpSteps: googleTokenHelp, HelpURL: "https://developers.google.com/oauthplayground",
		CanRead: true, ReadActs: []string{"list_files", "search"},
		LimitNote: "Token colado expira em ~1h; reconecte quando parar. Só leitura nesta fase."},
	{ID: "google-agenda", Name: "Google Agenda", Category: "Google", AuthKind: "token",
		Desc:      "Ver próximos eventos e criar evento (escopo calendar.events)",
		Fields:    []connectorField{connFS("token", "Access token do Google", "ya29.…")},
		HelpSteps: googleTokenHelp, HelpURL: "https://developers.google.com/oauthplayground",
		CanRead: true, CanAct: true, ReadActs: []string{"list_events"}, ActActs: []string{"create_event"},
		LimitNote: "Token colado expira em ~1h; reconecte quando parar."},
	{ID: "google-docs", Name: "Google Docs", Category: "Google", AuthKind: "token",
		Desc:      "Ler o texto de um documento pelo ID/URL (escopo documents.readonly)",
		Fields:    []connectorField{connFS("token", "Access token do Google", "ya29.…")},
		HelpSteps: googleTokenHelp, HelpURL: "https://developers.google.com/oauthplayground",
		CanRead: true, ReadActs: []string{"read_doc"},
		LimitNote: "Token colado expira em ~1h; reconecte quando parar. Só leitura nesta fase."},
	{ID: "google-planilhas", Name: "Google Planilhas", Category: "Google", AuthKind: "token",
		Desc:      "Ler intervalo e adicionar linha (escopo spreadsheets)",
		Fields:    []connectorField{connFS("token", "Access token do Google", "ya29.…")},
		HelpSteps: googleTokenHelp, HelpURL: "https://developers.google.com/oauthplayground",
		CanRead: true, CanAct: true, ReadActs: []string{"read_range"}, ActActs: []string{"append_row"},
		LimitNote: "Token colado expira em ~1h; reconecte quando parar."},
	{ID: "github", Name: "GitHub", Category: "Código", AuthKind: "token",
		Desc:      "Usa a conta já conectada em Configurações → GitHub (mesmo token)",
		Fields:    []connectorField{},
		HelpSteps: []string{"Conecte em Configurações → GitHub; aqui você só escolhe a permissão (ler ou agir)."},
		HelpURL:   "https://github.com/settings/tokens",
		CanRead:   true, CanAct: true, ReadActs: []string{"state", "list_repos"}, ActActs: []string{"create_issue"}},
	{ID: "gitlab", Name: "GitLab", Category: "Código", AuthKind: "token",
		Desc:      "Projetos e issues do GitLab com token pessoal",
		Fields:    []connectorField{connFS("token", "Token pessoal (api)", "glpat-…"), connFO("baseURL", "Instância própria (opcional)", "https://gitlab.empresa.com")},
		HelpSteps: []string{"No GitLab: foto do perfil → Edit profile → Access tokens.", "Crie um token com escopo api e cole aqui."},
		HelpURL:   "https://gitlab.com/-/user_settings/personal_access_tokens",
		CanRead:   true, CanAct: true, ReadActs: []string{"list_projects", "list_issues"}, ActActs: []string{"create_issue"}},
	{ID: "notion", Name: "Notion", Category: "Produtividade", AuthKind: "token",
		Desc:      "Buscar páginas e criar página com token de integração interna",
		Fields:    []connectorField{connFS("token", "Token da integração", "ntn_… ou secret_…")},
		HelpSteps: []string{"Em notion.so/my-integrations, crie uma integração interna e copie o token.", "Na página que quer usar, menu ••• → Connections → adicione a integração (sem isso ela não enxerga nada)."},
		HelpURL:   "https://www.notion.so/my-integrations",
		CanRead:   true, CanAct: true, ReadActs: []string{"search"}, ActActs: []string{"create_page"}},
	{ID: "trello", Name: "Trello", Category: "Produtividade", AuthKind: "api-key",
		Desc:      "Quadros e criar cartão com chave de API + token",
		Fields:    []connectorField{connFS("apiKey", "Chave de API", ""), connFS("token", "Token", "")},
		HelpSteps: []string{"Em trello.com/power-ups/admin, crie um Power-Up e pegue a chave de API.", "Gere o token no link Token da mesma tela e autorize."},
		HelpURL:   "https://trello.com/power-ups/admin",
		CanRead:   true, CanAct: true, ReadActs: []string{"list_boards", "list_lists"}, ActActs: []string{"create_card"}},
	{ID: "slack", Name: "Slack", Category: "Comunicação", AuthKind: "token",
		Desc:      "Canais e enviar mensagem com token de bot (xoxb-)",
		Fields:    []connectorField{connFS("token", "Token do bot", "xoxb-…")},
		HelpSteps: []string{"Em api.slack.com/apps, crie um app no seu workspace.", "Em OAuth & Permissions, adicione escopos channels:read e chat:write, instale e copie o Bot User OAuth Token.", "Convide o bot pro canal onde ele vai postar (/invite @seubot)."},
		HelpURL:   "https://api.slack.com/apps",
		CanRead:   true, CanAct: true, ReadActs: []string{"list_channels"}, ActActs: []string{"post_message"}},
	{ID: "discord", Name: "Discord (bot)", Category: "Comunicação", AuthKind: "token",
		Desc:      "Servidores/canais e enviar mensagem como bot",
		Fields:    []connectorField{connFS("token", "Token do bot", "")},
		HelpSteps: []string{"Em discord.com/developers/applications, crie um app e um bot.", "Copie o token do bot e convide ele pro servidor com permissão de enviar mensagens."},
		HelpURL:   "https://discord.com/developers/applications",
		CanRead:   true, CanAct: true, ReadActs: []string{"list_guilds", "list_channels"}, ActActs: []string{"post_message"}},
	{ID: "telegram", Name: "Telegram (bot)", Category: "Comunicação", AuthKind: "token",
		Desc:      "Enviar mensagem como bot (criado no @BotFather)",
		Fields:    []connectorField{connFS("token", "Token do bot", "123456:ABC-…")},
		HelpSteps: []string{"No Telegram, fale com @BotFather → /newbot e copie o token.", "Mande uma mensagem pro seu bot e pegue o chat_id (a IA pode usar get_updates pra descobrir)."},
		HelpURL:   "https://t.me/BotFather",
		CanRead:   true, CanAct: true, ReadActs: []string{"get_me", "get_updates"}, ActActs: []string{"send_message"}},
	{ID: "youtube", Name: "YouTube", Category: "Vídeo", AuthKind: "api-key",
		Desc:      "Buscar vídeos e estatísticas de canal (chave de API, só leitura pública)",
		Fields:    []connectorField{connFS("apiKey", "Chave de API do YouTube Data v3", "AIza…")},
		HelpSteps: []string{"No Google Cloud Console, ative a YouTube Data API v3 e crie uma chave de API."},
		HelpURL:   "https://console.cloud.google.com/apis/library/youtube.googleapis.com",
		CanRead:   true, ReadActs: []string{"search", "channel_stats"},
		LimitNote: "Só dados públicos; publicar vídeo exige OAuth do canal (fora desta fase)."},
	{ID: "spotify", Name: "Spotify", Category: "Música", AuthKind: "token",
		Desc:      "Buscar música e ver o que está tocando (token colado)",
		Fields:    []connectorField{connFS("token", "Access token do Spotify", "BQ…")},
		HelpSteps: []string{"No painel de desenvolvedor do Spotify, crie um app e gere um access token (escopo user-read-currently-playing pra ver o que toca).", "O token expira em ~1h; reconecte quando parar."},
		HelpURL:   "https://developer.spotify.com/dashboard",
		CanRead:   true, ReadActs: []string{"search", "now_playing"},
		LimitNote: "Token colado expira em ~1h. Só leitura nesta fase."},
	{ID: "dropbox", Name: "Dropbox", Category: "Arquivos", AuthKind: "token",
		Desc:      "Listar arquivos com token de acesso gerado no console do app",
		Fields:    []connectorField{connFS("token", "Access token", "sl.…")},
		HelpSteps: []string{"Em dropbox.com/developers/apps, crie um app e clique em Generate access token."},
		HelpURL:   "https://www.dropbox.com/developers/apps",
		CanRead:   true, ReadActs: []string{"list_files"},
		LimitNote: "Só leitura nesta fase."},
	{ID: "onedrive", Name: "OneDrive", Category: "Arquivos", AuthKind: "token",
		Desc:      "Listar arquivos via Microsoft Graph (token colado do Graph Explorer)",
		Fields:    []connectorField{connFS("token", "Access token do Graph", "eyJ…")},
		HelpSteps: []string{"Abra o Graph Explorer, faça login e copie o access token na aba Access token.", "Ele expira em ~1h; reconecte quando parar."},
		HelpURL:   "https://developer.microsoft.com/graph/graph-explorer",
		CanRead:   true, ReadActs: []string{"list_files"},
		LimitNote: "Token colado expira em ~1h. Só leitura nesta fase."},
	{ID: "banco-de-dados", Name: "Banco de dados do projeto", Category: "Dados", AuthKind: "local",
		Desc:      "Aponta pro painel Banco de dados: SQLite/JSON/CSV do projeto",
		Fields:    []connectorField{},
		HelpSteps: []string{"Nada pra colar: ative aqui e use o painel Banco de dados; a IA lista os arquivos de banco do projeto."},
		CanRead:   true, ReadActs: []string{"list_databases"}},
	{ID: "api-generica", Name: "API genérica (REST)", Category: "Dados", AuthKind: "api-key",
		Desc: "GET/POST em qualquer API REST pública com um cabeçalho de autenticação",
		Fields: []connectorField{connF("baseURL", "URL base", "https://api.exemplo.com/v1"),
			connFO("headerName", "Cabeçalho (ex.: Authorization)", "Authorization"), connFS("headerValue", "Valor do cabeçalho (opcional)", "Bearer …")},
		HelpSteps: []string{"Cole a URL base da API e, se ela pedir, o cabeçalho de autenticação.", "Por segurança (SSRF), só endereços públicos http/https — API em rede local é bloqueada."},
		CanRead:   true, CanAct: true, ReadActs: []string{"get"}, ActActs: []string{"post"}},
	{ID: "rss", Name: "RSS / notícias", Category: "Dados", AuthKind: "none",
		Desc:      "Ler feed RSS/Atom de notícias ou blog",
		Fields:    []connectorField{connF("feedURL", "URL do feed", "https://exemplo.com/feed.xml")},
		HelpSteps: []string{"Cole a URL do feed; a IA pode ler esse ou outro feed público que você pedir."},
		CanRead:   true, ReadActs: []string{"fetch_feed"}},
	{ID: "clima", Name: "Clima (Open-Meteo)", Category: "Utilidades", AuthKind: "none",
		Desc:      "Previsão do tempo por cidade, sem chave (Open-Meteo)",
		Fields:    []connectorField{},
		HelpSteps: []string{"Nada pra colar: ative e peça a previsão de qualquer cidade."},
		HelpURL:   "https://open-meteo.com",
		CanRead:   true, ReadActs: []string{"forecast"}},
	{ID: "traducao", Name: "Tradução (MyMemory)", Category: "Utilidades", AuthKind: "none",
		Desc:      "Traduzir texto sem chave (MyMemory, limite diário gratuito)",
		Fields:    []connectorField{},
		HelpSteps: []string{"Nada pra colar: ative e peça pra traduzir."},
		HelpURL:   "https://mymemory.translated.net",
		CanRead:   true, ReadActs: []string{"translate"},
		LimitNote: "Limite gratuito diário do MyMemory; texto longo pode ser cortado pelo serviço."},
	{ID: "docker", Name: "Docker (local)", Category: "Local", AuthKind: "local",
		Desc:      "Listar e reiniciar containers pelo CLI docker instalado",
		Fields:    []connectorField{},
		HelpSteps: []string{"Precisa do Docker instalado e rodando neste computador (comando docker no PATH)."},
		CanRead:   true, CanAct: true, ReadActs: []string{"list_containers"}, ActActs: []string{"restart_container"}},
	{ID: "roblox-studio", Name: "Roblox Studio (local)", Category: "Local", AuthKind: "local",
		Desc:      "Aponta pra pasta do projeto Roblox / MCP local; sem ponte oficial nesta fase",
		Fields:    []connectorField{connFO("path", "Pasta do projeto Roblox (opcional)", "C:\\Users\\voce\\Roblox\\meu-jogo")},
		HelpSteps: []string{"Informe a pasta onde ficam os arquivos do jogo (.rbxl/.lua); a IA lista o que tem lá.", "Controlar o Studio aberto exigiria o servidor MCP do Roblox configurado em MCP — aqui é só arquivo local."},
		CanRead:   true, ReadActs: []string{"status", "list_files"},
		LimitNote: "Sem controle do Studio aberto nesta fase (só arquivos locais; MCP é caminho separado)."},
	{ID: "whatsapp", Name: "WhatsApp (link)", Category: "Comunicação", AuthKind: "none",
		Desc:      "Gera link wa.me com mensagem pronta pra você enviar (sem ler conversas)",
		Fields:    []connectorField{connFO("phone", "Seu número com DDI (opcional)", "5511999999999")},
		HelpSteps: []string{"Nada de senha: a IA monta o link e você clica pra enviar no seu WhatsApp."},
		CanRead:   true, ReadActs: []string{"make_link"},
		LimitNote: "Não lê conversas nem envia sozinho: só gera o link wa.me."},
}

func connectorByID(id string) *connectorDef {
	for i := range connectorCatalog {
		if connectorCatalog[i].ID == id {
			return &connectorCatalog[i]
		}
	}
	return nil
}

/* Estado salvo (com segredos — arquivo 0600, nunca devolvido cru). */

type connectorState struct {
	Connected    bool              `json:"connected"`
	Permission   string            `json:"permission"` // read | act
	Health       string            `json:"health"`     // ok | error | missing | unknown
	LastCheck    string            `json:"lastCheck,omitempty"`
	AccountLabel string            `json:"accountLabel,omitempty"`
	Fields       map[string]string `json:"fields,omitempty"`
}

var connectorsMu sync.Mutex

func connectorsPath() string { return studioStorePath("connectors.json") }

func loadConnectors() map[string]*connectorState {
	st := map[string]*connectorState{}
	studioReadJSON(connectorsPath(), &st)
	return st
}

func saveConnectors(st map[string]*connectorState) error {
	return studioWriteJSON(connectorsPath(), st)
}

// connScrub tira qualquer segredo conhecido de um texto (erro/resposta).
func connScrub(s string, fields map[string]string) string {
	for _, v := range fields {
		if len(v) >= 4 {
			s = strings.ReplaceAll(s, v, "•••")
		}
	}
	return s
}

// connPublicState: catálogo + estado SEM segredos.
func connPublicState(cfg *Config) map[string]any {
	connectorsMu.Lock()
	st := loadConnectors()
	connectorsMu.Unlock()
	list := make([]map[string]any, 0, len(connectorCatalog))
	for _, def := range connectorCatalog {
		cs := st[def.ID]
		connected, permission, health, lastCheck, label := false, "read", "missing", "", ""
		if cs != nil {
			connected, permission, health, lastCheck, label = cs.Connected, cs.Permission, cs.Health, cs.LastCheck, cs.AccountLabel
			if permission == "" {
				permission = "read"
			}
			if health == "" {
				health = "unknown"
			}
		}
		if def.ID == "github" && cfg != nil {
			connected = cfg.GitHubToken != ""
			label = cfg.GitHubUser
			if connected && cs == nil {
				health = "unknown"
			}
			if !connected {
				health = "missing"
			}
		}
		list = append(list, map[string]any{
			"id": def.ID, "name": def.Name, "category": def.Category, "desc": def.Desc,
			"authKind": def.AuthKind, "fields": def.Fields, "helpSteps": def.HelpSteps,
			"helpURL": def.HelpURL, "canRead": def.CanRead, "canAct": def.CanAct,
			"readActions": def.ReadActs, "actActions": def.ActActs, "limitNote": def.LimitNote,
			"connected": connected, "permission": permission, "health": health,
			"lastCheck": lastCheck, "accountLabel": label,
		})
	}
	return map[string]any{"ok": true, "connectors": list, "count": len(list)}
}

func connBaseOverride(id string) string {
	key := "FREECODE_CONNECTOR_BASE_" + strings.ToUpper(strings.ReplaceAll(id, "-", "_"))
	return strings.TrimRight(os.Getenv(key), "/")
}

func connBase(id, def string) string {
	if o := connBaseOverride(id); o != "" {
		return o
	}
	return strings.TrimRight(def, "/")
}

var connHTTPClient = &http.Client{Timeout: 15 * time.Second}

// connHTTP faz a chamada e devolve status+corpo (truncado, scrub aplicado
// por quem chama). Erro de rede vira mensagem PT curta.
func connHTTP(method, rawURL string, headers map[string]string, body []byte) (int, string, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, rawURL, rd)
	if err != nil {
		return 0, "", fmt.Errorf("URL inválida")
	}
	req.Header.Set("User-Agent", "FreeCode/0.7")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := connHTTPClient.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("não consegui falar com o serviço (rede/timeout)")
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	return resp.StatusCode, string(data), nil
}

func connJSONBody(v any) []byte { b, _ := json.Marshal(v); return b }

// connExpectOK traduz status HTTP em erro PT claro (sem corpo cru gigante).
func connExpectOK(status int, body string) error {
	if status >= 200 && status < 300 {
		return nil
	}
	switch status {
	case 401, 403:
		return fmt.Errorf("o serviço recusou a credencial (HTTP %d): confira o token/senha e se ele não expirou", status)
	case 404:
		return fmt.Errorf("não encontrado no serviço (HTTP 404): confira o ID/nome pedido")
	case 429:
		return fmt.Errorf("limite de pedidos do serviço atingido (HTTP 429): espere um pouco")
	default:
		return fmt.Errorf("o serviço respondeu HTTP %d: %s", status, studioTruncate(strings.Join(strings.Fields(body), " "), 200))
	}
}

func argStr(args map[string]any, k string) string {
	if v, ok := args[k].(string); ok {
		return strings.TrimSpace(v)
	}
	if v, ok := args[k].(float64); ok {
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return ""
}

func argInt(args map[string]any, k string, def int) int {
	if v, ok := args[k].(float64); ok {
		return int(v)
	}
	if n, err := strconv.Atoi(argStr(args, k)); err == nil {
		return n
	}
	return def
}

func argList(args map[string]any, k string) []string {
	out := []string{}
	if v, ok := args[k].([]any); ok {
		for _, it := range v {
			out = append(out, fmt.Sprint(it))
		}
	} else if s := argStr(args, k); s != "" {
		out = append(out, s)
	}
	return out
}

// connSummarizeJSON: extrai linhas legíveis de uma resposta JSON genérica
// (lista de objetos → "campo: valor" dos campos mais úteis).
func connSummarizeJSON(body string, keys []string, max int) string {
	var v any
	if json.Unmarshal([]byte(body), &v) != nil {
		return truncate(body, 4000)
	}
	var items []any
	switch t := v.(type) {
	case []any:
		items = t
	case map[string]any:
		for _, k := range []string{"items", "results", "files", "channels", "messages", "data", "projects", "boards", "value", "entries", "events"} {
			if arr, ok := t[k].([]any); ok {
				items = arr
				break
			}
		}
		if items == nil {
			return truncate(body, 4000)
		}
	default:
		return truncate(body, 4000)
	}
	if len(items) == 0 {
		return "(nada encontrado)"
	}
	var lines []string
	for i, it := range items {
		if i >= max {
			lines = append(lines, fmt.Sprintf("… e mais %d", len(items)-max))
			break
		}
		m, _ := it.(map[string]any)
		if m == nil {
			lines = append(lines, fmt.Sprint(it))
			continue
		}
		var parts []string
		for _, k := range keys {
			if val, ok := m[k]; ok && fmt.Sprint(val) != "" {
				parts = append(parts, k+"="+studioTruncate(fmt.Sprint(val), 120))
			}
		}
		if len(parts) == 0 {
			b, _ := json.Marshal(m)
			parts = append(parts, studioTruncate(string(b), 200))
		}
		lines = append(lines, "- "+strings.Join(parts, " · "))
	}
	return strings.Join(lines, "\n")
}

/* Ações reais por conector. Devolve texto legível (truncado) ou erro PT.
   Nunca inclui segredo: o chamador aplica connScrub no resultado/erro. */

func connBearer(fields map[string]string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + fields["token"]}
}

func connDoAction(cfg *Config, id, action string, args map[string]any, fields map[string]string) (string, error) {
	switch id {
	case "gmail", "email-imap":
		return connMailAction(id, action, args, fields)
	case "google-drive":
		base := connBase(id, "https://www.googleapis.com")
		q := ""
		if action == "search" {
			q = "name contains '" + strings.ReplaceAll(argStr(args, "query"), "'", "") + "'"
		}
		u := base + "/drive/v3/files?pageSize=30&fields=files(id,name,mimeType,modifiedTime,size)&orderBy=modifiedTime desc"
		if q != "" {
			u += "&q=" + url.QueryEscape(q)
		}
		st, body, err := connHTTP("GET", u, connBearer(fields), nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return connSummarizeJSON(body, []string{"name", "id", "mimeType", "modifiedTime"}, 30), nil
	case "google-agenda":
		base := connBase(id, "https://www.googleapis.com")
		if action == "list_events" {
			u := base + "/calendar/v3/calendars/primary/events?singleEvents=true&orderBy=startTime&maxResults=20&timeMin=" + url.QueryEscape(time.Now().UTC().Format(time.RFC3339))
			st, body, err := connHTTP("GET", u, connBearer(fields), nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var cal struct {
				Items []struct {
					Summary string `json:"summary"`
					Start   struct {
						DateTime string `json:"dateTime"`
						Date     string `json:"date"`
					} `json:"start"`
				} `json:"items"`
			}
			_ = json.Unmarshal([]byte(body), &cal)
			if len(cal.Items) == 0 {
				return "(nenhum evento próximo)", nil
			}
			var lines []string
			for _, e := range cal.Items {
				when := e.Start.DateTime
				if when == "" {
					when = e.Start.Date
				}
				lines = append(lines, "- "+when+" · "+e.Summary)
			}
			return strings.Join(lines, "\n"), nil
		}
		// create_event {title, start, end} ISO 8601
		ev := map[string]any{"summary": argStr(args, "title"),
			"start": map[string]any{"dateTime": argStr(args, "start")},
			"end":   map[string]any{"dateTime": argStr(args, "end")}}
		if argStr(args, "title") == "" || argStr(args, "start") == "" {
			return "", fmt.Errorf("create_event precisa de title e start (ISO 8601, ex.: 2026-12-26T15:00:00-03:00)")
		}
		if argStr(args, "end") == "" {
			if t, err := time.Parse(time.RFC3339, argStr(args, "start")); err == nil {
				ev["end"] = map[string]any{"dateTime": t.Add(time.Hour).Format(time.RFC3339)}
			}
		}
		h := connBearer(fields)
		h["Content-Type"] = "application/json"
		st, body, err := connHTTP("POST", base+"/calendar/v3/calendars/primary/events", h, connJSONBody(ev))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var created struct {
			HTMLLink string `json:"htmlLink"`
		}
		_ = json.Unmarshal([]byte(body), &created)
		return "Evento criado: " + argStr(args, "title") + " " + created.HTMLLink, nil
	case "google-docs":
		base := connBase(id, "https://docs.googleapis.com")
		docID := connGoogleDocID(argStr(args, "docId"))
		if docID == "" {
			docID = connGoogleDocID(argStr(args, "url"))
		}
		if docID == "" {
			return "", fmt.Errorf("read_doc precisa de docId (ID ou URL do documento)")
		}
		st, body, err := connHTTP("GET", base+"/v1/documents/"+url.PathEscape(docID), connBearer(fields), nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return truncate(connDocText(body), 8000), nil
	case "google-planilhas":
		base := connBase(id, "https://sheets.googleapis.com")
		sheetID := connGoogleDocID(argStr(args, "spreadsheetId"))
		if sheetID == "" {
			return "", fmt.Errorf("precisa de spreadsheetId (ID ou URL da planilha)")
		}
		rng := argStr(args, "range")
		if rng == "" {
			rng = "A1:Z50"
		}
		if action == "read_range" {
			st, body, err := connHTTP("GET", base+"/v4/spreadsheets/"+url.PathEscape(sheetID)+"/values/"+url.PathEscape(rng), connBearer(fields), nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var vr struct {
				Values [][]any `json:"values"`
			}
			_ = json.Unmarshal([]byte(body), &vr)
			var lines []string
			for _, row := range vr.Values {
				cells := make([]string, len(row))
				for i, c := range row {
					cells[i] = fmt.Sprint(c)
				}
				lines = append(lines, strings.Join(cells, " | "))
			}
			if len(lines) == 0 {
				return "(intervalo vazio)", nil
			}
			return truncate(strings.Join(lines, "\n"), 8000), nil
		}
		vals := argList(args, "values")
		if len(vals) == 0 {
			return "", fmt.Errorf("append_row precisa de values (lista de células)")
		}
		row := make([]any, len(vals))
		for i, v := range vals {
			row[i] = v
		}
		h := connBearer(fields)
		h["Content-Type"] = "application/json"
		u := base + "/v4/spreadsheets/" + url.PathEscape(sheetID) + "/values/" + url.PathEscape(rng) + ":append?valueInputOption=USER_ENTERED"
		st, body, err := connHTTP("POST", u, h, connJSONBody(map[string]any{"values": [][]any{row}}))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return "Linha adicionada na planilha: " + strings.Join(vals, " | "), nil
	case "github":
		if action == "state" {
			if cfg == nil || cfg.GitHubToken == "" {
				return "GitHub não conectado (conecte em Configurações → GitHub).", nil
			}
			return "GitHub conectado como " + cfg.GitHubUser + ".", nil
		}
		base := connBaseOverride(id)
		if base == "" && cfg != nil && cfg.GitHubAPIBase != "" {
			base = strings.TrimRight(cfg.GitHubAPIBase, "/")
		}
		if base == "" {
			base = "https://api.github.com"
		}
		if cfg == nil || cfg.GitHubToken == "" {
			return "", fmt.Errorf("GitHub não conectado: conecte em Configurações → GitHub")
		}
		h := map[string]string{"Authorization": "Bearer " + cfg.GitHubToken, "Accept": "application/vnd.github+json"}
		if action == "list_repos" {
			st, body, err := connHTTP("GET", base+"/user/repos?per_page=30&sort=updated", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"full_name", "description", "updated_at"}, 30), nil
		}
		owner, repo := argStr(args, "owner"), argStr(args, "repo")
		if owner == "" || repo == "" || argStr(args, "title") == "" {
			return "", fmt.Errorf("create_issue precisa de owner, repo e title")
		}
		h["Content-Type"] = "application/json"
		st, body, err := connHTTP("POST", base+"/repos/"+url.PathEscape(owner)+"/"+url.PathEscape(repo)+"/issues", h,
			connJSONBody(map[string]any{"title": argStr(args, "title"), "body": argStr(args, "body")}))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var iss struct {
			HTMLURL string `json:"html_url"`
		}
		_ = json.Unmarshal([]byte(body), &iss)
		return "Issue criada: " + iss.HTMLURL, nil
	case "gitlab":
		base := connBaseOverride(id)
		if base == "" {
			inst := strings.TrimRight(fields["baseURL"], "/")
			if inst == "" {
				inst = "https://gitlab.com"
			}
			base = inst + "/api/v4"
		}
		h := map[string]string{"PRIVATE-TOKEN": fields["token"]}
		switch action {
		case "list_projects":
			st, body, err := connHTTP("GET", base+"/projects?membership=true&per_page=30&order_by=last_activity_at", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"path_with_namespace", "id", "web_url"}, 30), nil
		case "list_issues":
			st, body, err := connHTTP("GET", base+"/issues?scope=created_by_me&state=opened&per_page=30", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"title", "web_url", "state"}, 30), nil
		case "create_issue":
			pid := argStr(args, "projectId")
			if pid == "" || argStr(args, "title") == "" {
				return "", fmt.Errorf("create_issue precisa de projectId e title")
			}
			h["Content-Type"] = "application/json"
			st, body, err := connHTTP("POST", base+"/projects/"+url.PathEscape(pid)+"/issues", h,
				connJSONBody(map[string]any{"title": argStr(args, "title"), "description": argStr(args, "body")}))
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var iss struct {
				WebURL string `json:"web_url"`
			}
			_ = json.Unmarshal([]byte(body), &iss)
			return "Issue criada: " + iss.WebURL, nil
		}
	case "notion":
		base := connBase(id, "https://api.notion.com")
		h := map[string]string{"Authorization": "Bearer " + fields["token"], "Notion-Version": "2022-06-28", "Content-Type": "application/json"}
		if action == "search" {
			st, body, err := connHTTP("POST", base+"/v1/search", h,
				connJSONBody(map[string]any{"query": argStr(args, "query"), "page_size": 20}))
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connNotionSummary(body), nil
		}
		parent, title := argStr(args, "parentId"), argStr(args, "title")
		if parent == "" || title == "" {
			return "", fmt.Errorf("create_page precisa de parentId (página pai compartilhada com a integração) e title")
		}
		payload := map[string]any{
			"parent":     map[string]any{"page_id": parent},
			"properties": map[string]any{"title": []any{map[string]any{"text": map[string]any{"content": title}}}},
		}
		if txt := argStr(args, "text"); txt != "" {
			payload["children"] = []any{map[string]any{"object": "block", "type": "paragraph",
				"paragraph": map[string]any{"rich_text": []any{map[string]any{"text": map[string]any{"content": studioTruncate(txt, 1900)}}}}}}
		}
		st, body, err := connHTTP("POST", base+"/v1/pages", h, connJSONBody(payload))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var pg struct {
			URL string `json:"url"`
		}
		_ = json.Unmarshal([]byte(body), &pg)
		return "Página criada no Notion: " + title + " " + pg.URL, nil
	case "trello":
		base := connBase(id, "https://api.trello.com")
		auth := "key=" + url.QueryEscape(fields["apiKey"]) + "&token=" + url.QueryEscape(fields["token"])
		switch action {
		case "list_boards":
			st, body, err := connHTTP("GET", base+"/1/members/me/boards?fields=name,url&"+auth, nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"name", "id", "url"}, 30), nil
		case "list_lists":
			board := argStr(args, "boardId")
			if board == "" {
				return "", fmt.Errorf("list_lists precisa de boardId")
			}
			st, body, err := connHTTP("GET", base+"/1/boards/"+url.PathEscape(board)+"/lists?"+auth, nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"name", "id"}, 30), nil
		case "create_card":
			list, name := argStr(args, "listId"), argStr(args, "name")
			if list == "" || name == "" {
				return "", fmt.Errorf("create_card precisa de listId e name")
			}
			u := base + "/1/cards?idList=" + url.QueryEscape(list) + "&name=" + url.QueryEscape(name) +
				"&desc=" + url.QueryEscape(argStr(args, "desc")) + "&" + auth
			st, body, err := connHTTP("POST", u, nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var card struct {
				URL string `json:"url"`
			}
			_ = json.Unmarshal([]byte(body), &card)
			return "Cartão criado: " + name + " " + card.URL, nil
		}
	case "slack":
		base := connBase(id, "https://slack.com/api")
		h := connBearer(fields)
		if action == "list_channels" {
			st, body, err := connHTTP("GET", base+"/conversations.list?limit=100", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			if err := connSlackOK(body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"name", "id", "is_private"}, 50), nil
		}
		ch, text := argStr(args, "channel"), argStr(args, "text")
		if ch == "" || text == "" {
			return "", fmt.Errorf("post_message precisa de channel (ID C…) e text")
		}
		h["Content-Type"] = "application/json"
		st, body, err := connHTTP("POST", base+"/chat.postMessage", h, connJSONBody(map[string]any{"channel": ch, "text": text}))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		if err := connSlackOK(body); err != nil {
			return "", err
		}
		return "Mensagem enviada no Slack pro canal " + ch + ".", nil
	case "discord":
		base := connBase(id, "https://discord.com/api/v10")
		h := map[string]string{"Authorization": "Bot " + fields["token"]}
		switch action {
		case "list_guilds":
			st, body, err := connHTTP("GET", base+"/users/@me/guilds", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"name", "id"}, 30), nil
		case "list_channels":
			g := argStr(args, "guildId")
			if g == "" {
				return "", fmt.Errorf("list_channels precisa de guildId (use list_guilds antes)")
			}
			st, body, err := connHTTP("GET", base+"/guilds/"+url.PathEscape(g)+"/channels", h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return connSummarizeJSON(body, []string{"name", "id", "type"}, 50), nil
		case "post_message":
			ch, text := argStr(args, "channelId"), argStr(args, "text")
			if ch == "" || text == "" {
				return "", fmt.Errorf("post_message precisa de channelId e text")
			}
			h["Content-Type"] = "application/json"
			st, body, err := connHTTP("POST", base+"/channels/"+url.PathEscape(ch)+"/messages", h,
				connJSONBody(map[string]any{"content": studioTruncate(text, 1900)}))
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return "Mensagem enviada no Discord pro canal " + ch + ".", nil
		}
	case "telegram":
		base := connBase(id, "https://api.telegram.org")
		bot := base + "/bot" + fields["token"]
		switch action {
		case "get_me":
			st, body, err := connHTTP("GET", bot+"/getMe", nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var me struct {
				Result struct {
					Username  string `json:"username"`
					FirstName string `json:"first_name"`
				} `json:"result"`
			}
			_ = json.Unmarshal([]byte(body), &me)
			return "Bot conectado: @" + me.Result.Username + " (" + me.Result.FirstName + ")", nil
		case "get_updates":
			st, body, err := connHTTP("GET", bot+"/getUpdates?limit=10", nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return truncate(body, 4000), nil
		case "send_message":
			chat, text := argStr(args, "chatId"), argStr(args, "text")
			if chat == "" || text == "" {
				return "", fmt.Errorf("send_message precisa de chatId e text (descubra o chatId com get_updates)")
			}
			st, body, err := connHTTP("POST", bot+"/sendMessage", map[string]string{"Content-Type": "application/json"},
				connJSONBody(map[string]any{"chat_id": chat, "text": text}))
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return "Mensagem enviada no Telegram pro chat " + chat + ".", nil
		}
	case "youtube":
		base := connBase(id, "https://www.googleapis.com")
		key := url.QueryEscape(fields["apiKey"])
		if action == "search" {
			q := argStr(args, "query")
			if q == "" {
				return "", fmt.Errorf("search precisa de query")
			}
			u := base + "/youtube/v3/search?part=snippet&type=video&maxResults=10&q=" + url.QueryEscape(q) + "&key=" + key
			st, body, err := connHTTP("GET", u, nil, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var res struct {
				Items []struct {
					ID struct {
						VideoID string `json:"videoId"`
					} `json:"id"`
					Snippet struct {
						Title        string `json:"title"`
						ChannelTitle string `json:"channelTitle"`
					} `json:"snippet"`
				} `json:"items"`
			}
			_ = json.Unmarshal([]byte(body), &res)
			var lines []string
			for _, it := range res.Items {
				lines = append(lines, "- "+it.Snippet.Title+" ("+it.Snippet.ChannelTitle+") https://youtu.be/"+it.ID.VideoID)
			}
			if len(lines) == 0 {
				return "(nada encontrado)", nil
			}
			return strings.Join(lines, "\n"), nil
		}
		u := base + "/youtube/v3/channels?part=snippet,statistics&key=" + key
		if hnd := argStr(args, "handle"); hnd != "" {
			u += "&forHandle=" + url.QueryEscape(strings.TrimPrefix(hnd, "@"))
		} else if cid := argStr(args, "channelId"); cid != "" {
			u += "&id=" + url.QueryEscape(cid)
		} else {
			return "", fmt.Errorf("channel_stats precisa de handle (@canal) ou channelId")
		}
		st, body, err := connHTTP("GET", u, nil, nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var res struct {
			Items []struct {
				Snippet struct {
					Title string `json:"title"`
				} `json:"snippet"`
				Statistics struct {
					SubscriberCount string `json:"subscriberCount"`
					ViewCount       string `json:"viewCount"`
					VideoCount      string `json:"videoCount"`
				} `json:"statistics"`
			} `json:"items"`
		}
		_ = json.Unmarshal([]byte(body), &res)
		if len(res.Items) == 0 {
			return "(canal não encontrado)", nil
		}
		c := res.Items[0]
		return fmt.Sprintf("%s: %s inscritos, %s views, %s vídeos", c.Snippet.Title,
			c.Statistics.SubscriberCount, c.Statistics.ViewCount, c.Statistics.VideoCount), nil
	case "spotify":
		base := connBase(id, "https://api.spotify.com")
		if action == "search" {
			q := argStr(args, "query")
			if q == "" {
				return "", fmt.Errorf("search precisa de query")
			}
			st, body, err := connHTTP("GET", base+"/v1/search?type=track&limit=10&q="+url.QueryEscape(q), connBearer(fields), nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			var res struct {
				Tracks struct {
					Items []struct {
						Name    string `json:"name"`
						Artists []struct {
							Name string `json:"name"`
						} `json:"artists"`
						ExternalURLs struct {
							Spotify string `json:"spotify"`
						} `json:"external_urls"`
					} `json:"items"`
				} `json:"tracks"`
			}
			_ = json.Unmarshal([]byte(body), &res)
			var lines []string
			for _, t := range res.Tracks.Items {
				artist := ""
				if len(t.Artists) > 0 {
					artist = t.Artists[0].Name
				}
				lines = append(lines, "- "+t.Name+" — "+artist+" "+t.ExternalURLs.Spotify)
			}
			if len(lines) == 0 {
				return "(nada encontrado)", nil
			}
			return strings.Join(lines, "\n"), nil
		}
		st, body, err := connHTTP("GET", base+"/v1/me/player/currently-playing", connBearer(fields), nil)
		if err != nil {
			return "", err
		}
		if st == 204 || strings.TrimSpace(body) == "" {
			return "Nada tocando agora no Spotify.", nil
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var np struct {
			IsPlaying bool `json:"is_playing"`
			Item      struct {
				Name    string `json:"name"`
				Artists []struct {
					Name string `json:"name"`
				} `json:"artists"`
			} `json:"item"`
		}
		_ = json.Unmarshal([]byte(body), &np)
		artist := ""
		if len(np.Item.Artists) > 0 {
			artist = np.Item.Artists[0].Name
		}
		return fmt.Sprintf("Tocando agora: %s — %s (playing=%v)", np.Item.Name, artist, np.IsPlaying), nil
	case "dropbox":
		base := connBase(id, "https://api.dropboxapi.com")
		h := connBearer(fields)
		h["Content-Type"] = "application/json"
		path := argStr(args, "path")
		st, body, err := connHTTP("POST", base+"/2/files/list_folder", h, connJSONBody(map[string]any{"path": path, "limit": 50}))
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return connSummarizeJSON(body, []string{"name", "path_display", ".tag"}, 50), nil
	case "onedrive":
		base := connBase(id, "https://graph.microsoft.com/v1.0")
		st, body, err := connHTTP("GET", base+"/me/drive/root/children?$top=50&$select=name,size,lastModifiedDateTime", connBearer(fields), nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return connSummarizeJSON(body, []string{"name", "size", "lastModifiedDateTime"}, 50), nil
	case "banco-de-dados":
		project := ""
		if cfg != nil {
			project = cfg.projectDir()
		}
		files := dbScanFiles(project)
		if len(files) == 0 {
			return "Nenhum arquivo de banco (.db/.sqlite/.json/.csv) encontrado no projeto " + project + ".", nil
		}
		var lines []string
		for _, f := range files {
			lines = append(lines, "- "+f.Path+" ("+f.Kind+")")
		}
		return "Bancos do projeto:\n" + strings.Join(lines, "\n"), nil
	case "api-generica":
		base := connBaseOverride(id)
		if base == "" {
			base = strings.TrimRight(fields["baseURL"], "/")
		}
		path := argStr(args, "path")
		full := base + "/" + strings.TrimLeft(path, "/")
		if connBaseOverride(id) == "" {
			if _, err := validatePublicURL(full); err != nil {
				return "", fmt.Errorf("URL bloqueada por segurança (SSRF): %s. Só API pública http/https", err.Error())
			}
		}
		h := map[string]string{}
		if fields["headerName"] != "" && fields["headerValue"] != "" {
			h[fields["headerName"]] = fields["headerValue"]
		}
		if action == "get" {
			st, body, err := connHTTP("GET", full, h, nil)
			if err != nil {
				return "", err
			}
			if err := connExpectOK(st, body); err != nil {
				return "", err
			}
			return truncate(body, 6000), nil
		}
		h["Content-Type"] = "application/json"
		payload := []byte(argStr(args, "body"))
		if len(payload) == 0 {
			if v, ok := args["body"]; ok {
				payload = connJSONBody(v)
			}
		}
		st, body, err := connHTTP("POST", full, h, payload)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return truncate(body, 6000), nil
	case "rss":
		feed := argStr(args, "url")
		if feed == "" {
			feed = fields["feedURL"]
		}
		if o := connBaseOverride(id); o != "" && argStr(args, "url") == "" {
			feed = o
		} else if _, err := validatePublicURL(feed); err != nil {
			return "", fmt.Errorf("URL do feed bloqueada/inválida: %s", err.Error())
		}
		st, body, err := connHTTP("GET", feed, nil, nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		return connParseFeed(body, argInt(args, "limit", 10))
	case "clima":
		city := argStr(args, "city")
		if city == "" {
			city = "São Paulo"
		}
		geoBase := connBase(id, "https://geocoding-api.open-meteo.com/v1")
		st, body, err := connHTTP("GET", geoBase+"/search?count=1&language=pt&name="+url.QueryEscape(city), nil, nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var geo struct {
			Results []struct {
				Name      string  `json:"name"`
				Country   string  `json:"country"`
				Latitude  float64 `json:"latitude"`
				Longitude float64 `json:"longitude"`
			} `json:"results"`
		}
		_ = json.Unmarshal([]byte(body), &geo)
		if len(geo.Results) == 0 {
			return "", fmt.Errorf("cidade %q não encontrada no Open-Meteo", city)
		}
		place := geo.Results[0]
		fcBase := connBase(id, "https://api.open-meteo.com/v1")
		u := fmt.Sprintf("%s/forecast?latitude=%f&longitude=%f&current=temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m&daily=temperature_2m_max,temperature_2m_min,precipitation_probability_max&forecast_days=5&timezone=auto",
			fcBase, place.Latitude, place.Longitude)
		st, body, err = connHTTP("GET", u, nil, nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var fc struct {
			Current struct {
				Temp     float64 `json:"temperature_2m"`
				Humidity float64 `json:"relative_humidity_2m"`
				Code     int     `json:"weather_code"`
				Wind     float64 `json:"wind_speed_10m"`
			} `json:"current"`
			Daily struct {
				Time   []string  `json:"time"`
				Max    []float64 `json:"temperature_2m_max"`
				Min    []float64 `json:"temperature_2m_min"`
				Precip []float64 `json:"precipitation_probability_max"`
			} `json:"daily"`
		}
		_ = json.Unmarshal([]byte(body), &fc)
		var b strings.Builder
		fmt.Fprintf(&b, "%s (%s): %.1f°C agora, %s, umidade %.0f%%, vento %.0f km/h.\n",
			place.Name, place.Country, fc.Current.Temp, connWeatherLabel(fc.Current.Code), fc.Current.Humidity, fc.Current.Wind)
		for i, d := range fc.Daily.Time {
			if i < len(fc.Daily.Max) && i < len(fc.Daily.Min) {
				prec := 0.0
				if i < len(fc.Daily.Precip) {
					prec = fc.Daily.Precip[i]
				}
				fmt.Fprintf(&b, "- %s: %.0f–%.0f°C, chuva %.0f%%\n", d, fc.Daily.Min[i], fc.Daily.Max[i], prec)
			}
		}
		return strings.TrimSpace(b.String()), nil
	case "traducao":
		text := argStr(args, "text")
		if text == "" {
			return "", fmt.Errorf("translate precisa de text")
		}
		from, to := argStr(args, "from"), argStr(args, "to")
		if from == "" {
			from = "pt"
		}
		if to == "" {
			to = "en"
		}
		base := connBase(id, "https://api.mymemory.translated.net")
		u := base + "/get?q=" + url.QueryEscape(studioTruncate(text, 450)) + "&langpair=" + url.QueryEscape(from+"|"+to)
		st, body, err := connHTTP("GET", u, nil, nil)
		if err != nil {
			return "", err
		}
		if err := connExpectOK(st, body); err != nil {
			return "", err
		}
		var tr struct {
			ResponseData struct {
				TranslatedText string `json:"translatedText"`
			} `json:"responseData"`
		}
		_ = json.Unmarshal([]byte(body), &tr)
		if tr.ResponseData.TranslatedText == "" {
			return "", fmt.Errorf("o MyMemory não devolveu tradução (limite diário?)")
		}
		return tr.ResponseData.TranslatedText, nil
	case "docker":
		if _, err := exec.LookPath("docker"); err != nil {
			return "", fmt.Errorf("docker não encontrado neste computador (instale o Docker e deixe ele rodando)")
		}
		if action == "list_containers" {
			out, err := connRunCmd(20*time.Second, "docker", "ps", "-a", "--format", "{{.Names}}\t{{.Image}}\t{{.Status}}\t{{.Ports}}")
			if err != nil {
				return "", fmt.Errorf("docker ps falhou (o Docker está rodando?): %s", studioTruncate(out, 300))
			}
			if strings.TrimSpace(out) == "" {
				return "(nenhum container)", nil
			}
			return truncate(out, 4000), nil
		}
		name := argStr(args, "name")
		if name == "" {
			return "", fmt.Errorf("restart_container precisa de name")
		}
		out, err := connRunCmd(60*time.Second, "docker", "restart", name)
		if err != nil {
			return "", fmt.Errorf("não consegui reiniciar %s: %s", name, studioTruncate(out, 300))
		}
		return "Container " + name + " reiniciado.", nil
	case "roblox-studio":
		path := fields["path"]
		if action == "status" {
			if path == "" {
				return "Roblox Studio: nenhuma pasta informada. Informe a pasta do projeto no conector; controle do Studio aberto não existe nesta fase (só arquivos locais/MCP separado).", nil
			}
			if _, err := os.Stat(path); err != nil {
				return "Pasta informada não existe neste computador: " + path, nil
			}
			return "Pasta do projeto Roblox encontrada: " + path + " (só arquivos locais; sem controle do Studio aberto nesta fase).", nil
		}
		if path == "" {
			return "", fmt.Errorf("informe a pasta do projeto Roblox no conector primeiro")
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return "", fmt.Errorf("não consegui listar a pasta: %s", err.Error())
		}
		var lines []string
		for _, e := range entries {
			kind := "arquivo"
			if e.IsDir() {
				kind = "pasta"
			}
			lines = append(lines, "- "+e.Name()+" ("+kind+")")
			if len(lines) >= 60 {
				break
			}
		}
		sort.Strings(lines)
		return strings.Join(lines, "\n"), nil
	case "whatsapp":
		phone := argStr(args, "phone")
		if phone == "" {
			phone = fields["phone"]
		}
		digits := ""
		for _, r := range phone {
			if r >= '0' && r <= '9' {
				digits += string(r)
			}
		}
		if len(digits) < 10 {
			return "", fmt.Errorf("make_link precisa de phone com DDI+DDD (ex.: 5511999999999)")
		}
		link := "https://wa.me/" + digits
		if text := argStr(args, "text"); text != "" {
			link += "?text=" + url.QueryEscape(text)
		}
		return "Link do WhatsApp (clique pra enviar, nada foi enviado sozinho): " + link, nil
	}
	return "", fmt.Errorf("ação %q não existe no conector %s", action, id)
}

func connRunCmd(timeout time.Duration, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	done := make(chan error, 1)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	if err := cmd.Start(); err != nil {
		return "", err
	}
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return buf.String(), err
	case <-time.After(timeout):
		_ = cmd.Process.Kill()
		return buf.String(), fmt.Errorf("tempo esgotado")
	}
}

func connGoogleDocID(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.Contains(s, "/d/") {
		parts := strings.Split(s, "/d/")
		rest := parts[len(parts)-1]
		if i := strings.IndexAny(rest, "/?#"); i >= 0 {
			rest = rest[:i]
		}
		return rest
	}
	return s
}

func connDocText(body string) string {
	var doc struct {
		Title string `json:"title"`
		Body  struct {
			Content []struct {
				Paragraph *struct {
					Elements []struct {
						TextRun *struct {
							Content string `json:"content"`
						} `json:"textRun"`
					} `json:"elements"`
				} `json:"paragraph"`
			} `json:"content"`
		} `json:"body"`
	}
	if json.Unmarshal([]byte(body), &doc) != nil {
		return truncate(body, 4000)
	}
	var b strings.Builder
	if doc.Title != "" {
		b.WriteString(doc.Title + "\n\n")
	}
	for _, c := range doc.Body.Content {
		if c.Paragraph == nil {
			continue
		}
		for _, el := range c.Paragraph.Elements {
			if el.TextRun != nil {
				b.WriteString(el.TextRun.Content)
			}
		}
	}
	if strings.TrimSpace(b.String()) == "" {
		return "(documento sem texto legível)"
	}
	return b.String()
}

func connNotionSummary(body string) string {
	var res struct {
		Results []struct {
			ID         string `json:"id"`
			Object     string `json:"object"`
			URL        string `json:"url"`
			Properties map[string]struct {
				Type  string `json:"type"`
				Title []struct {
					PlainText string `json:"plain_text"`
				} `json:"title"`
			} `json:"properties"`
		} `json:"results"`
	}
	if json.Unmarshal([]byte(body), &res) != nil || len(res.Results) == 0 {
		return "(nada encontrado — lembre de compartilhar a página com a integração no Notion)"
	}
	var lines []string
	for _, r := range res.Results {
		title := ""
		for _, p := range r.Properties {
			if p.Type == "title" && len(p.Title) > 0 {
				title = p.Title[0].PlainText
			}
		}
		if title == "" {
			title = "(sem título)"
		}
		lines = append(lines, fmt.Sprintf("- %s [%s] id=%s %s", title, r.Object, r.ID, r.URL))
	}
	return strings.Join(lines, "\n")
}

func connSlackOK(body string) error {
	var r struct {
		OK    bool   `json:"ok"`
		Error string `json:"error"`
	}
	if json.Unmarshal([]byte(body), &r) == nil && !r.OK && r.Error != "" {
		return fmt.Errorf("o Slack recusou: %s (confira escopos do bot e se ele foi convidado pro canal)", r.Error)
	}
	return nil
}

func connWeatherLabel(code int) string {
	switch {
	case code == 0:
		return "céu limpo"
	case code <= 3:
		return "parcialmente nublado"
	case code == 45 || code == 48:
		return "neblina"
	case code >= 51 && code <= 57:
		return "garoa"
	case code >= 61 && code <= 67:
		return "chuva"
	case code >= 71 && code <= 77:
		return "neve"
	case code >= 80 && code <= 82:
		return "pancadas de chuva"
	case code >= 95:
		return "tempestade"
	default:
		return fmt.Sprintf("código do tempo %d", code)
	}
}

func connParseFeed(body string, limit int) (string, error) {
	if limit <= 0 || limit > 30 {
		limit = 10
	}
	type item struct {
		Title string `xml:"title"`
		Link  string `xml:"link"`
		Desc  string `xml:"description"`
	}
	var rss struct {
		Channel struct {
			Title string `xml:"title"`
			Items []item `xml:"item"`
		} `xml:"channel"`
	}
	var lines []string
	if xml.Unmarshal([]byte(body), &rss) == nil && len(rss.Channel.Items) > 0 {
		lines = append(lines, "Feed: "+strings.TrimSpace(rss.Channel.Title))
		for i, it := range rss.Channel.Items {
			if i >= limit {
				break
			}
			lines = append(lines, "- "+strings.TrimSpace(it.Title)+" "+strings.TrimSpace(it.Link))
		}
		return truncate(strings.Join(lines, "\n"), 6000), nil
	}
	var atom struct {
		Title   string `xml:"title"`
		Entries []struct {
			Title string `xml:"title"`
			Link  struct {
				Href string `xml:"href,attr"`
			} `xml:"link"`
		} `xml:"entry"`
	}
	if xml.Unmarshal([]byte(body), &atom) == nil && len(atom.Entries) > 0 {
		lines = append(lines, "Feed: "+strings.TrimSpace(atom.Title))
		for i, e := range atom.Entries {
			if i >= limit {
				break
			}
			lines = append(lines, "- "+strings.TrimSpace(e.Title)+" "+e.Link.Href)
		}
		return truncate(strings.Join(lines, "\n"), 6000), nil
	}
	return "", fmt.Errorf("não consegui ler esse feed (não parece RSS/Atom válido)")
}

/* E-mail: IMAP mínimo (LOGIN/SELECT/SEARCH/FETCH cabeçalhos) com net/tls,
   SMTP com net/smtp. Sem dependência nova. */

func connMailHosts(id string, fields map[string]string) (imapHost, imapPort, smtpHost, smtpPort, user, pass string) {
	user, pass = fields["email"], fields["appPassword"]
	if pass == "" {
		pass = fields["password"]
	}
	imapHost, imapPort = fields["imapHost"], fields["imapPort"]
	smtpHost, smtpPort = fields["smtpHost"], fields["smtpPort"]
	if id == "gmail" {
		if imapHost == "" {
			imapHost = "imap.gmail.com"
		}
		if smtpHost == "" {
			smtpHost = "smtp.gmail.com"
		}
	}
	if imapPort == "" {
		imapPort = "993"
	}
	if smtpPort == "" {
		smtpPort = "587"
	}
	return
}

type imapConn struct {
	conn net.Conn
	rd   *bufio.Reader
	tag  int
}

func imapDial(host, port, user, pass string) (*imapConn, error) {
	addr := net.JoinHostPort(host, port)
	d := &net.Dialer{Timeout: 12 * time.Second}
	var conn net.Conn
	var err error
	if port == "143" {
		conn, err = d.Dial("tcp", addr)
	} else {
		conn, err = tls.DialWithDialer(d, "tcp", addr, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
	}
	if err != nil {
		return nil, fmt.Errorf("não consegui conectar no IMAP %s (rede/host/porta?)", addr)
	}
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))
	c := &imapConn{conn: conn, rd: bufio.NewReader(conn)}
	if _, err := c.readLine(); err != nil { // greeting
		conn.Close()
		return nil, fmt.Errorf("servidor IMAP não respondeu")
	}
	quote := func(s string) string {
		return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
	}
	if _, err := c.cmd("LOGIN " + quote(user) + " " + quote(pass)); err != nil {
		conn.Close()
		return nil, fmt.Errorf("login IMAP recusado: confira e-mail e senha de app (senha normal costuma ser recusada)")
	}
	return c, nil
}

func (c *imapConn) readLine() (string, error) {
	line, err := c.rd.ReadString('\n')
	return strings.TrimRight(line, "\r\n"), err
}

// cmd manda um comando e devolve todas as linhas até a resposta com a tag,
// expandindo literais {n} do FETCH.
func (c *imapConn) cmd(command string) ([]string, error) {
	c.tag++
	tag := fmt.Sprintf("a%d", c.tag)
	if _, err := fmt.Fprintf(c.conn, "%s %s\r\n", tag, command); err != nil {
		return nil, err
	}
	var lines []string
	for {
		line, err := c.readLine()
		if err != nil {
			return lines, err
		}
		// literal IMAP: linha termina em {n}; os próximos n bytes são dado
		if i := strings.LastIndex(line, "{"); i >= 0 && strings.HasSuffix(line, "}") {
			if n, cerr := strconv.Atoi(line[i+1 : len(line)-1]); cerr == nil && n >= 0 && n < 1<<20 {
				buf := make([]byte, n)
				if _, rerr := io.ReadFull(c.rd, buf); rerr == nil {
					line = line[:i] + string(buf)
					// o resto da linha lógica vem depois do literal
					if rest, rerr := c.readLine(); rerr == nil {
						line += rest
					}
				}
			}
		}
		if strings.HasPrefix(line, tag+" ") {
			if strings.HasPrefix(line, tag+" OK") {
				return lines, nil
			}
			return lines, fmt.Errorf("IMAP recusou: %s", studioTruncate(line, 160))
		}
		lines = append(lines, line)
	}
}

func (c *imapConn) close() {
	_, _ = c.cmd("LOGOUT")
	c.conn.Close()
}

func connMailAction(id, action string, args map[string]any, fields map[string]string) (string, error) {
	imapHost, imapPort, smtpHost, smtpPort, user, pass := connMailHosts(id, fields)
	if action == "send" {
		to, subject, text := argStr(args, "to"), argStr(args, "subject"), argStr(args, "text")
		if to == "" || subject == "" {
			return "", fmt.Errorf("send precisa de to e subject (text é o corpo)")
		}
		msg := "From: " + user + "\r\nTo: " + to + "\r\nSubject: " + subject +
			"\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + text + "\r\n"
		auth := smtp.PlainAuth("", user, pass, smtpHost)
		if err := smtp.SendMail(net.JoinHostPort(smtpHost, smtpPort), auth, user, []string{to}, []byte(msg)); err != nil {
			return "", fmt.Errorf("não consegui enviar pelo SMTP %s: confira senha de app e porta (587)", smtpHost)
		}
		return "E-mail enviado pra " + to + " (assunto: " + subject + ").", nil
	}
	c, err := imapDial(imapHost, imapPort, user, pass)
	if err != nil {
		return "", err
	}
	defer c.close()
	if _, err := c.cmd("SELECT INBOX"); err != nil {
		return "", fmt.Errorf("não consegui abrir a caixa de entrada")
	}
	search := "ALL"
	if action == "search" && argStr(args, "query") != "" {
		q := strings.NewReplacer(`"`, "", `\`, "").Replace(argStr(args, "query"))
		search = `TEXT "` + q + `"`
	}
	lines, err := c.cmd("SEARCH " + search)
	if err != nil {
		return "", fmt.Errorf("busca IMAP falhou")
	}
	var ids []string
	for _, l := range lines {
		if strings.HasPrefix(l, "* SEARCH") {
			ids = strings.Fields(strings.TrimPrefix(l, "* SEARCH"))
		}
	}
	if len(ids) == 0 {
		return "(nenhum e-mail encontrado)", nil
	}
	limit := argInt(args, "limit", 10)
	if limit <= 0 || limit > 30 {
		limit = 10
	}
	if len(ids) > limit {
		ids = ids[len(ids)-limit:]
	}
	var out []string
	for i := len(ids) - 1; i >= 0; i-- {
		fl, ferr := c.cmd("FETCH " + ids[i] + " (BODY.PEEK[HEADER.FIELDS (FROM SUBJECT DATE)])")
		if ferr != nil {
			continue
		}
		head := strings.Join(fl, "\n")
		from := connHeaderValue(head, "From")
		subject := connHeaderValue(head, "Subject")
		date := connHeaderValue(head, "Date")
		out = append(out, fmt.Sprintf("- [%s] %s — %s (%s)", ids[i], subject, from, date))
	}
	if len(out) == 0 {
		return "(não consegui ler os cabeçalhos)", nil
	}
	return strings.Join(out, "\n"), nil
}

func connHeaderValue(head, name string) string {
	for _, line := range strings.Split(head, "\n") {
		if strings.HasPrefix(strings.ToLower(line), strings.ToLower(name)+":") {
			return strings.TrimSpace(line[len(name)+1:])
		}
	}
	return "(sem " + strings.ToLower(name) + ")"
}

/* Health check: leitura barata por conector. Nunca finge ok. */

func connCheck(cfg *Config, id string, fields map[string]string) (health, label, msg string) {
	def := connectorByID(id)
	if def == nil {
		return "error", "", "conector desconhecido"
	}
	label = fields["email"]
	switch id {
	case "github":
		if cfg != nil && cfg.GitHubToken != "" {
			return "ok", cfg.GitHubUser, "GitHub conectado como " + cfg.GitHubUser
		}
		return "missing", "", "conecte em Configurações → GitHub"
	case "banco-de-dados":
		return "ok", "", "painel Banco de dados disponível"
	case "whatsapp":
		return "ok", fields["phone"], "pronto pra gerar link wa.me (não lê conversas)"
	case "roblox-studio":
		if fields["path"] != "" {
			if _, err := os.Stat(fields["path"]); err != nil {
				return "error", "", "pasta informada não existe neste computador"
			}
		}
		return "ok", "", "arquivos locais (sem controle do Studio aberto)"
	case "docker":
		if _, err := exec.LookPath("docker"); err != nil {
			return "error", "", "docker não encontrado neste computador"
		}
		if _, err := connRunCmd(10*time.Second, "docker", "version", "--format", "{{.Server.Version}}"); err != nil {
			return "error", "", "docker instalado mas não respondeu (está rodando?)"
		}
		return "ok", "", "Docker respondendo"
	case "gmail", "email-imap":
		imapHost, imapPort, _, _, user, pass := connMailHosts(id, fields)
		c, err := imapDial(imapHost, imapPort, user, pass)
		if err != nil {
			return "error", label, err.Error()
		}
		c.close()
		return "ok", label, "login IMAP funcionou"
	}
	// demais: uma leitura barata de verdade
	probe := map[string]struct {
		action string
		args   map[string]any
	}{
		"google-drive":     {"list_files", map[string]any{}},
		"google-agenda":    {"list_events", map[string]any{}},
		"google-docs":      {"", nil}, // sem docId não dá; usa tokeninfo abaixo
		"google-planilhas": {"", nil},
		"gitlab":           {"list_projects", map[string]any{}},
		"notion":           {"search", map[string]any{"query": ""}},
		"trello":           {"list_boards", map[string]any{}},
		"slack":            {"list_channels", map[string]any{}},
		"discord":          {"list_guilds", map[string]any{}},
		"telegram":         {"get_me", map[string]any{}},
		"youtube":          {"search", map[string]any{"query": "teste"}},
		"spotify":          {"now_playing", map[string]any{}},
		"dropbox":          {"list_files", map[string]any{}},
		"onedrive":         {"list_files", map[string]any{}},
		"api-generica":     {"get", map[string]any{"path": ""}},
		"rss":              {"fetch_feed", map[string]any{"limit": float64(1)}},
		"clima":            {"forecast", map[string]any{"city": "São Paulo"}},
		"traducao":         {"translate", map[string]any{"text": "oi", "from": "pt", "to": "en"}},
	}
	p, ok := probe[id]
	if !ok {
		return "unknown", label, "sem teste automático pra este conector"
	}
	if p.action == "" {
		// Google Docs/Planilhas: valida o token no tokeninfo
		base := connBase(id, "https://oauth2.googleapis.com")
		st, body, err := connHTTP("GET", base+"/tokeninfo?access_token="+url.QueryEscape(fields["token"]), nil, nil)
		if err != nil {
			return "error", label, err.Error()
		}
		if err := connExpectOK(st, body); err != nil {
			return "error", label, connScrub(err.Error(), fields)
		}
		return "ok", label, "token do Google válido (expira em ~1h)"
	}
	out, err := connDoAction(cfg, id, p.action, p.args, fields)
	if err != nil {
		return "error", label, connScrub(err.Error(), fields)
	}
	if id == "telegram" {
		label = strings.TrimPrefix(strings.Fields(out + " ")[2], "@")
		if len(strings.Fields(out)) >= 3 {
			label = "@" + strings.TrimPrefix(strings.Fields(out)[2], "@")
		}
	}
	return "ok", label, "conexão testada e funcionando"
}

/* Rotas */

func connDecode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(v); err != nil {
		studioWriteError(w, 400, "JSON inválido no pedido.")
		return false
	}
	return true
}

func registerConnectorRoutes(mux *http.ServeMux, s *server) {
	mux.HandleFunc("/api/connectors", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, connPublicState(s.cfg))
	})

	mux.HandleFunc("/api/connectors/connect", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID         string            `json:"id"`
			Fields     map[string]string `json:"fields"`
			Permission string            `json:"permission"`
		}
		if !connDecode(w, r, &in) {
			return
		}
		def := connectorByID(in.ID)
		if def == nil {
			studioWriteError(w, 404, "Conector desconhecido.")
			return
		}
		if in.Permission != "act" {
			in.Permission = "read"
		}
		if in.Permission == "act" && !def.CanAct {
			in.Permission = "read"
		}
		fields := map[string]string{}
		for _, f := range def.Fields {
			v := strings.TrimSpace(in.Fields[f.Key])
			if v == "" && !f.Optional {
				studioWriteError(w, 400, "Falta preencher: "+f.Label+".")
				return
			}
			if v != "" {
				fields[f.Key] = v
			}
		}
		// testa de verdade antes de dizer que conectou; se falhar, salva
		// mesmo assim com health=error e mensagem clara (nunca finge ok)
		health, label, msg := connCheck(s.cfg, in.ID, fields)
		connectorsMu.Lock()
		st := loadConnectors()
		st[in.ID] = &connectorState{
			Connected: true, Permission: in.Permission, Health: health,
			LastCheck: time.Now().Format(time.RFC3339), AccountLabel: label, Fields: fields,
		}
		err := saveConnectors(st)
		connectorsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar a conexão neste computador.")
			return
		}
		writeJSON(w, map[string]any{"ok": health == "ok", "health": health, "message": connScrub(msg, fields),
			"state": connPublicState(s.cfg)})
	})

	mux.HandleFunc("/api/connectors/disconnect", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !connDecode(w, r, &in) {
			return
		}
		connectorsMu.Lock()
		st := loadConnectors()
		delete(st, in.ID) // apaga o segredo junto
		err := saveConnectors(st)
		connectorsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui desconectar.")
			return
		}
		note := "Desconectado e segredo apagado deste computador."
		if in.ID == "github" {
			note = "Permissão removida aqui; o token do GitHub continua em Configurações → GitHub (desconecte lá pra apagar)."
		}
		writeJSON(w, map[string]any{"ok": true, "message": note, "state": connPublicState(s.cfg)})
	})

	mux.HandleFunc("/api/connectors/permission", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID         string `json:"id"`
			Permission string `json:"permission"`
		}
		if !connDecode(w, r, &in) {
			return
		}
		def := connectorByID(in.ID)
		if def == nil {
			studioWriteError(w, 404, "Conector desconhecido.")
			return
		}
		if in.Permission != "act" {
			in.Permission = "read"
		}
		if in.Permission == "act" && !def.CanAct {
			studioWriteError(w, 400, "Este conector é só de leitura.")
			return
		}
		connectorsMu.Lock()
		st := loadConnectors()
		cs := st[in.ID]
		if cs == nil {
			cs = &connectorState{Health: "unknown"}
			st[in.ID] = cs
		}
		cs.Permission = in.Permission
		err := saveConnectors(st)
		connectorsMu.Unlock()
		if err != nil {
			studioWriteError(w, 500, "Não consegui salvar a permissão.")
			return
		}
		writeJSON(w, map[string]any{"ok": true, "state": connPublicState(s.cfg)})
	})

	mux.HandleFunc("/api/connectors/check", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID string `json:"id"`
		}
		if !connDecode(w, r, &in) {
			return
		}
		connectorsMu.Lock()
		st := loadConnectors()
		cs := st[in.ID]
		connectorsMu.Unlock()
		fields := map[string]string{}
		if cs != nil {
			fields = cs.Fields
		}
		health, label, msg := connCheck(s.cfg, in.ID, fields)
		connectorsMu.Lock()
		st = loadConnectors()
		if st[in.ID] != nil {
			st[in.ID].Health = health
			st[in.ID].LastCheck = time.Now().Format(time.RFC3339)
			if label != "" {
				st[in.ID].AccountLabel = label
			}
			_ = saveConnectors(st)
		}
		connectorsMu.Unlock()
		writeJSON(w, map[string]any{"ok": health == "ok", "health": health,
			"message": connScrub(msg, fields), "state": connPublicState(s.cfg)})
	})

	// test-action: só leitura, pra UI provar que funciona (agir é pela IA
	// com aprovação, ou pelo painel próprio do serviço).
	mux.HandleFunc("/api/connectors/test-action", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID     string         `json:"id"`
			Action string         `json:"action"`
			Args   map[string]any `json:"args"`
		}
		if !connDecode(w, r, &in) {
			return
		}
		out, err := connRunChecked(s.cfg, in.ID, in.Action, in.Args, false, nil)
		if err != nil {
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, map[string]any{"ok": true, "result": out})
	})
}

// connRunChecked aplica conexão+permissão (+aprovação se act) e executa.
func connRunChecked(cfg *Config, id, action string, args map[string]any, wantAct bool, approve Approver) (string, error) {
	def := connectorByID(id)
	if def == nil {
		return "", fmt.Errorf("conector %q não existe (use connector_list)", id)
	}
	isRead := containsString(def.ReadActs, action)
	isAct := containsString(def.ActActs, action)
	if !isRead && !isAct {
		return "", fmt.Errorf("ação %q não existe em %s. Leitura: %s. Ação: %s",
			action, def.Name, strings.Join(def.ReadActs, ", "), strings.Join(def.ActActs, ", "))
	}
	if wantAct && isRead {
		return "", fmt.Errorf("%s.%s é leitura: use connector_read", id, action)
	}
	if !wantAct && isAct {
		return "", fmt.Errorf("%s.%s altera coisas: use connector_act (pede aprovação do usuário)", id, action)
	}
	connectorsMu.Lock()
	st := loadConnectors()
	cs := st[id]
	connectorsMu.Unlock()
	connected := cs != nil && cs.Connected
	permission := "read"
	fields := map[string]string{}
	if cs != nil {
		if cs.Permission != "" {
			permission = cs.Permission
		}
		fields = cs.Fields
	}
	if id == "github" && cfg != nil {
		connected = cfg.GitHubToken != ""
	}
	if !connected {
		return "", fmt.Errorf("%s não está conectado: peça pro usuário conectar em Conectores", def.Name)
	}
	if isAct {
		if permission != "act" {
			return "", fmt.Errorf("permissão de %s é só leitura: o usuário precisa mudar pra \"pode agir\" em Conectores", def.Name)
		}
		if approve == nil || !approve(ApprovalRequest{
			Kind: "connector", Title: def.Name + ": " + action,
			Detail: connApprovalDetail(id, action, args), Inside: true,
		}) {
			return "", fmt.Errorf("usuário negou a ação %s em %s", action, def.Name)
		}
	}
	if args == nil {
		args = map[string]any{}
	}
	out, err := connDoAction(cfg, id, action, args, fields)
	if err != nil {
		return "", fmt.Errorf("%s", connScrub(err.Error(), fields))
	}
	return truncate(connScrub(out, fields), 8000), nil
}

func connApprovalDetail(id, action string, args map[string]any) string {
	// resumo sem segredo: só os argumentos que a IA mandou
	b, _ := json.Marshal(args)
	return id + "." + action + " " + studioTruncate(string(b), 400)
}

/* Ferramentas do agente */

func connectorToolDefs() []ToolDef {
	str := map[string]any{"type": "string"}
	obj := map[string]any{"type": "object", "description": "Argumentos da ação (ex.: {\"query\":\"...\"})"}
	return []ToolDef{
		toolDef("connector_list", "Lista os conectores (Gmail, Notion, Telegram, clima etc.), quais estão conectados, permissão e ações de leitura/ação de cada um", map[string]any{}, nil),
		toolDef("connector_read", "Lê dados de um conector conectado (ex.: connector=notion action=search args={\"query\":\"projeto\"}; clima forecast {\"city\":\"São Paulo\"}; gmail list_recent/search). Só leitura.", map[string]any{
			"connector": str, "action": str, "args": obj,
		}, []string{"connector", "action"}),
		toolDef("connector_act", "Age num conector conectado (enviar mensagem/e-mail, criar página/evento/cartão). Exige permissão \"pode agir\" e aprovação do usuário em cada chamada.", map[string]any{
			"connector": str, "action": str, "args": obj,
		}, []string{"connector", "action"}),
	}
}

func runConnectorTool(name string, args map[string]any, env *toolEnv) string {
	cfg := (*Config)(nil)
	var approve Approver
	if env != nil {
		cfg, approve = env.cfg, env.approve
	}
	if name == "connector_list" {
		state := connPublicState(cfg)
		var lines []string
		for _, item := range state["connectors"].([]map[string]any) {
			status := "não conectado"
			if item["connected"] == true {
				status = "conectado (" + fmt.Sprint(item["permission"]) + ", saúde " + fmt.Sprint(item["health"]) + ")"
			}
			lines = append(lines, fmt.Sprintf("- %s [%s]: %s. Leitura: %s. Ação: %s",
				item["name"], item["id"], status,
				strings.Join(item["readActions"].([]string), ", "),
				strings.Join(item["actActions"].([]string), ", ")))
		}
		return strings.Join(lines, "\n")
	}
	id, action := argStr(args, "connector"), argStr(args, "action")
	sub := map[string]any{}
	switch v := args["args"].(type) {
	case map[string]any:
		sub = v
	case string:
		_ = json.Unmarshal([]byte(v), &sub)
	}
	out, err := connRunChecked(cfg, id, action, sub, name == "connector_act", approve)
	if err != nil {
		return "Erro: " + err.Error()
	}
	return out
}

// connConnectedFields devolve campos de um conector conectado (uso interno
// do app Correio; nunca expor em rota).
func connConnectedFields(id string) (map[string]string, bool) {
	connectorsMu.Lock()
	defer connectorsMu.Unlock()
	cs := loadConnectors()[id]
	if cs == nil || !cs.Connected {
		return nil, false
	}
	return cs.Fields, true
}
