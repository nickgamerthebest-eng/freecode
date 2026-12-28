package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/painel.go, símbolos com prefixo fab).

// Painel "Minhas coisas": ele conecta canais/Discord/GitHub/site e a
// IA monta o painel com dados públicos reais. Sem inventar número:
// o que não der pra ler vira "não consegui conferir", com fonte e hora.

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"
)

type fabConexao struct {
	InstalaAiID    string `json:"instalaAiId"`
	HistoriasID    string `json:"historiasId"`
	DiscordConvite string `json:"discordConvite"`
	GitHubUsuario  string `json:"githubUsuario"`
	VeAiURL        string `json:"veAiUrl"`
}

func fabConexaoPadrao() fabConexao {
	return fabConexao{
		InstalaAiID:    "UCctgh-q_AFN37PrAH4au39A",
		HistoriasID:    "UCyY8THJoPfgxdB62xHHdNIQ",
		DiscordConvite: "EV8SCNb4aD",
		GitHubUsuario:  "nickgamerthebest-eng",
		VeAiURL:        "https://nickgamerthebest-eng.github.io/ve-ai/",
	}
}

func (s *fabServidor) fabCarregarConexao() fabConexao {
	c := fabConexaoPadrao()
	dados, err := os.ReadFile(filepath.Join(s.baseDir, "conexoes.json"))
	if err == nil {
		_ = json.Unmarshal(dados, &c)
	}
	return c
}

func (s *fabServidor) fabSalvarConexao(c fabConexao) error {
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return err
	}
	dados, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(filepath.Join(s.baseDir, "conexoes.json"), dados, 0o644)
}

type fabVideoRecente struct {
	Titulo string `json:"titulo"`
	Link   string `json:"link"`
	Data   string `json:"data"`
}

type fabCartaoPainel struct {
	Titulo  string            `json:"titulo"`
	Valor   string            `json:"valor"`
	Detalhe string            `json:"detalhe"`
	Fonte   string            `json:"fonte"`
	Link    string            `json:"link"`
	Videos  []fabVideoRecente `json:"videos,omitempty"`
}

type fabPainel struct {
	ConferidoEm string            `json:"conferidoEm"`
	Cartoes     []fabCartaoPainel `json:"cartoes"`
	Sugestoes   []string          `json:"sugestoes"`
	SugestaoIA  string            `json:"sugestaoIA"`
}

func fabBuscar(ctx context.Context, url string) ([]byte, error) {
	cctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "FreeCode/v1.5 (+Fabrica de Shorts, painel publico)")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 3<<20))
}

type fabFeedYT struct {
	Title   string `xml:"title"`
	Entries []struct {
		Title     string `xml:"title"`
		Published string `xml:"published"`
		Link      struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

func fabCartaoCanal(ctx context.Context, nome, id string) fabCartaoPainel {
	c := fabCartaoPainel{Titulo: nome, Fonte: "YouTube RSS público",
		Link: "https://www.youtube.com/channel/" + id}
	dados, err := fabBuscar(ctx, "https://www.youtube.com/feeds/videos.xml?channel_id="+id)
	if err != nil {
		c.Valor = "não consegui conferir"
		c.Detalhe = "O RSS público do canal não respondeu agora."
		return c
	}
	var feed fabFeedYT
	if xml.Unmarshal(dados, &feed) != nil || len(feed.Entries) == 0 {
		c.Valor = "não consegui conferir"
		c.Detalhe = "RSS respondeu sem vídeos."
		return c
	}
	c.Valor = fmt.Sprintf("%d vídeos recentes no RSS", len(feed.Entries))
	c.Detalhe = "Inscritos/views completos só no YouTube Studio ou conectando o canal (OAuth)."
	for i, e := range feed.Entries {
		if i >= 4 {
			break
		}
		data := e.Published
		if t, err := time.Parse(time.RFC3339, e.Published); err == nil {
			data = t.Format("02/01/2006")
		}
		c.Videos = append(c.Videos, fabVideoRecente{e.Title, e.Link.Href, data})
	}
	return c
}

func fabCartaoDiscord(ctx context.Context, convite string) fabCartaoPainel {
	c := fabCartaoPainel{Titulo: "Discord Best Code", Fonte: "API pública de convite do Discord",
		Link: "https://discord.gg/" + convite}
	dados, err := fabBuscar(ctx, "https://discord.com/api/v9/invites/"+convite+"?with_counts=true")
	if err != nil {
		c.Valor = "não consegui conferir"
		return c
	}
	var out struct {
		ApproximateMemberCount   int `json:"approximate_member_count"`
		ApproximatePresenceCount int `json:"approximate_presence_count"`
		Guild                    struct {
			Name string `json:"name"`
		} `json:"guild"`
	}
	if json.Unmarshal(dados, &out) != nil {
		c.Valor = "não consegui conferir"
		return c
	}
	c.Valor = fmt.Sprintf("~%d membros", out.ApproximateMemberCount)
	c.Detalhe = fmt.Sprintf("%s · ~%d online agora (contagem aproximada do Discord)",
		out.Guild.Name, out.ApproximatePresenceCount)
	return c
}

func fabCartaoGitHub(ctx context.Context, usuario string) fabCartaoPainel {
	c := fabCartaoPainel{Titulo: "GitHub + FreeCode", Fonte: "API pública do GitHub",
		Link: "https://github.com/" + usuario + "/freecode"}
	dados, err := fabBuscar(ctx, "https://api.github.com/repos/"+usuario+"/freecode/releases/latest")
	if err != nil {
		c.Valor = "não consegui conferir"
		c.Detalhe = "A API pública do GitHub não respondeu (limite sem login é apertado)."
		return c
	}
	var rel struct {
		TagName     string `json:"tag_name"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name          string `json:"name"`
			DownloadCount int    `json:"download_count"`
		} `json:"assets"`
	}
	if json.Unmarshal(dados, &rel) != nil {
		c.Valor = "não consegui conferir"
		return c
	}
	total := 0
	for _, a := range rel.Assets {
		total += a.DownloadCount
	}
	c.Valor = "FreeCode " + rel.TagName
	c.Detalhe = fmt.Sprintf("%d downloads somando os arquivos da última release pública", total)
	return c
}

var fabReNumeroIAs = regexp.MustCompile(`(\d{3,5})\s*(?:IAs|ferramentas|tools)`)

func fabCartaoVeAi(ctx context.Context, url string) fabCartaoPainel {
	c := fabCartaoPainel{Titulo: "Vê Aí", Fonte: "site público", Link: url}
	dados, err := fabBuscar(ctx, url)
	if err != nil {
		c.Valor = "não consegui conferir"
		return c
	}
	c.Valor = "site no ar"
	if m := fabReNumeroIAs.FindSubmatch(dados); m != nil {
		c.Valor = string(m[1]) + " IAs no catálogo"
	}
	c.Detalhe = "Conferido abrindo a página pública agora."
	return c
}

func (s *fabServidor) fabMontarPainel(ctx context.Context) fabPainel {
	c := s.fabCarregarConexao()
	p := fabPainel{ConferidoEm: time.Now().Format("02/01/2006 15:04")}
	// cartões em paralelo: painel abre rápido mesmo com fonte lenta
	feitos := make([]fabCartaoPainel, 5)
	var wg sync.WaitGroup
	tarefas := []func() fabCartaoPainel{
		func() fabCartaoPainel { return fabCartaoCanal(ctx, "Instala Aí", c.InstalaAiID) },
		func() fabCartaoPainel { return fabCartaoCanal(ctx, "Historias Paranormais", c.HistoriasID) },
		func() fabCartaoPainel { return fabCartaoDiscord(ctx, c.DiscordConvite) },
		func() fabCartaoPainel { return fabCartaoGitHub(ctx, c.GitHubUsuario) },
		func() fabCartaoPainel { return fabCartaoVeAi(ctx, c.VeAiURL) },
	}
	for i, tarefa := range tarefas {
		wg.Add(1)
		go func(i int, tarefa func() fabCartaoPainel) {
			defer wg.Done()
			feitos[i] = tarefa()
		}(i, tarefa)
	}
	wg.Wait()
	p.Cartoes = append(p.Cartoes, feitos...)
	// fila local
	jobs := s.fabListarJobs()
	prontos, naFila := 0, 0
	for _, j := range jobs {
		if j.Status == "pronto" {
			prontos++
		} else if j.Status == "na fila" || j.Status == "fazendo" {
			naFila++
		}
	}
	p.Cartoes = append(p.Cartoes, fabCartaoPainel{
		Titulo: "Fábrica de Shorts", Valor: fmt.Sprintf("%d prontos · %d na fila", prontos, naFila),
		Detalhe: "Contagem local desta instalação.", Fonte: "pasta de saída local"})
	// sugestões da IA (regras sobre dados reais + IA free quando der)
	p.Sugestoes = []string{
		"Postar 1 Short de historinha hoje e compilar os da semana no vídeo longo (suas horas de exibição).",
		"Tutorial IA com fórmula INFINITO + GRÁTIS e parte honesta dentro do vídeo.",
		"Anunciar o Short novo no Discord Best Code com o convite fixado.",
	}
	if prontos >= 3 {
		p.Sugestoes = append([]string{fmt.Sprintf("Você já tem %d Shorts prontos: compila num vídeo longo pra somar horas.", prontos)}, p.Sugestoes...)
	}
	resumo := ""
	for _, cartao := range p.Cartoes {
		resumo += cartao.Titulo + ": " + cartao.Valor + ". "
	}
	ctxIA, cancelaIA := context.WithTimeout(ctx, 9*time.Second)
	defer cancelaIA()
	if txt, fonte := s.fabMelhorarTextoLivre(ctxIA,
		"Você ajuda o Nick, criador dos canais Instala Aí e Historias Paranormais. "+
			"Dados conferidos agora: "+resumo+
			"Dê UMA sugestão curta e prática do próximo Short pra ele fazer hoje, em português informal, 2 frases no máximo."); txt != "" {
		p.SugestaoIA = txt + " (" + fonte + ")"
	} else {
		p.SugestaoIA = "IA free no limite agora — sugestões acima montadas dos dados conferidos."
	}
	return p
}
