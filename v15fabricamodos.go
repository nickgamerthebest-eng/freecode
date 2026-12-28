package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/modos.go, símbolos com prefixo fab).

// Modos prontos: os formatos das skills de vídeo do Nick, embutidos.
// Cada modo sabe montar roteiro (template offline), título, descrição e
// tags. Quando há IA disponível (FreeCode local ou modelo free), o
// roteiro é melhorado por ela; sem IA, o template já sai completo.

import (
	"fmt"
	"strings"
)

type fabModo struct {
	ID        string `json:"id"`
	Nome      string `json:"nome"`
	Skill     string `json:"skill"`
	Descricao string `json:"descricao"`
	Canal     string `json:"canal"`
	Icone     string `json:"icone"`
	Cor       string `json:"cor"`
	Exemplo   string `json:"exemplo"`
}

var fabModos = []fabModo{
	{ID: "historinha", Nome: "Historinha animada", Skill: "RickClips2027",
		Descricao: "Historinha com virada, vários lugares, narração guiando o ritmo. Pro Historias Paranormais.",
		Canal:     "Historias Paranormais", Icone: "ghost", Cor: "#8b5cf6",
		Exemplo: "o elevador que parava no andar que não existe"},
	{ID: "cartoon", Nome: "Cartoon curto com twist", Skill: "cartoon-audio-short",
		Descricao: "Personagem cabeça-redonda, objeto icônico gigante e virada no final. Curto e direto.",
		Canal:     "Historias Paranormais", Icone: "smile", Cor: "#f59e0b",
		Exemplo: "um meteoro caiu bem no sofá da sala"},
	{ID: "minecraft", Nome: "Minecraft parkour fato", Skill: "minecraft-parkour-fact-shorts",
		Descricao: "Fato curioso rápido com fundo de parkour em blocos, legenda grande e final em loop.",
		Canal:     "Livre", Icone: "blocks", Cor: "#22c55e",
		Exemplo: "o polvo tem três corações"},
	{ID: "tutorial", Nome: "Tutorial IA", Skill: "youtube_tutorial_video_package",
		Descricao: "Tutorial no formato Instala Aí: gancho INFINITO + GRÁTIS e a parte honesta dos limites.",
		Canal:     "Instala Aí", Icone: "terminal", Cor: "#3b82f6",
		Exemplo: "uma IA de código grátis no PC"},
	{ID: "livre", Nome: "Short livre", Skill: "prompt livre",
		Descricao: "Você escreve o tema ou o roteiro inteiro e a fábrica monta o Short.",
		Canal:     "Livre", Icone: "clapper", Cor: "#ec4899",
		Exemplo: "3 truques que ninguém te conta"},
}

func fabModoPorID(id string) (fabModo, bool) {
	for _, m := range fabModos {
		if m.ID == id {
			return m, true
		}
	}
	return fabModo{}, false
}

type fabPacote struct {
	Modo      string   `json:"modo"`
	Tema      string   `json:"tema"`
	Titulo    string   `json:"titulo"`
	Descricao string   `json:"descricao"`
	Tags      []string `json:"tags"`
	Roteiro   string   `json:"roteiro"`
	Cenas     []string `json:"cenas"`
	Fonte     string   `json:"fonte"` // "template offline" ou nome da IA
	// v1.6.1: quem fez cada etapa e log dos agentes externos
	FonteEtapas map[string]string `json:"fonteEtapas,omitempty"`
	LogAgentes  []string          `json:"logAgentes,omitempty"`
}

func fabTituloTema(tema string) string {
	t := strings.TrimSpace(tema)
	if t == "" {
		return "Sem título"
	}
	r := []rune(t)
	r[0] = []rune(strings.ToUpper(string(r[0])))[0]
	return string(r)
}

// roteiroTemplate monta o pacote completo sem internet nenhuma.
func fabRoteiroTemplate(modoID, tema, roteiroUsuario string) fabPacote {
	tema = strings.TrimSpace(tema)
	if tema == "" {
		tema = "um mistério sem explicação"
	}
	p := fabPacote{Modo: modoID, Tema: tema, Fonte: "template offline"}
	switch modoID {
	case "historinha":
		p.Titulo = fabTituloTema(tema) + " 😱 #shorts"
		p.Roteiro = fmt.Sprintf("Isso aconteceu de verdade. %s. "+
			"No começo, ninguém acreditou. Mas toda noite, no mesmo horário, acontecia de novo. "+
			"Ele decidiu gravar tudo com o celular. Na gravação, dava pra ouvir uma voz chamando o nome dele. "+
			"O problema é que ele morava sozinho. No dia seguinte, a gravação tinha sumido. "+
			"E até hoje, ninguém sabe explicar. Você teria coragem de ficar lá uma noite?", fabTituloTema(tema))
		p.Cenas = []string{"rua escura", "casa antiga", "corredor", "quarto escuro", "janela com lua"}
		p.Tags = []string{"historias paranormais", "terror", "shorts", "mistério", "história real"}
	case "cartoon":
		p.Titulo = fabTituloTema(tema) + " 😂 #shorts"
		p.Roteiro = fmt.Sprintf("Era um dia normal, até que %s. "+
			"Ele olhou. Piscou. Olhou de novo. Tentou empurrar. Tentou negociar. "+
			"Nada funcionou. Então ele fez a única coisa possível: sentou do lado e aceitou. "+
			"Agora os dois são melhores amigos.", tema)
		p.Cenas = []string{"sala colorida", "objeto gigante", "reação surpresa", "amizade improvável"}
		p.Tags = []string{"cartoon", "animação", "shorts", "engraçado", "twist"}
	case "minecraft":
		p.Titulo = "Você sabia? " + fabTituloTema(tema) + " 🤯 #shorts"
		p.Roteiro = fmt.Sprintf("Você sabia que %s? "+
			"Parece mentira, mas é verdade. E o mais louco é que quase ninguém sabe disso. "+
			"Agora você sabe. Manda pra alguém que também não sabia. "+
			"E fica até o final, porque o próximo fato é ainda mais estranho.", tema)
		p.Cenas = []string{"parkour blocos", "fato gigante", "reação", "loop final"}
		p.Tags = []string{"minecraft", "fatos curiosos", "shorts", "você sabia", "parkour"}
	case "tutorial":
		p.Titulo = "IA INFINITA E GRÁTIS: " + fabTituloTema(tema) + " ♾️ #shorts"
		p.Roteiro = fmt.Sprintf("Você ainda paga pra usar IA? Olha isso: %s, de graça. "+
			"É só baixar, abrir e usar, sem cartão e sem pegadinha. "+
			"Agora a parte honesta: grátis tem limite, então usa com cabeça e soma as fontes. "+
			"Quer o passo a passo completo? Tá no canal Instala Aí. Se inscreve e compartilha.", tema)
		p.Cenas = []string{"terminal azul", "download", "tela do app", "parte honesta", "inscreva-se"}
		p.Tags = []string{"ia grátis", "instala aí", "tutorial", "shorts", "inteligência artificial"}
	default: // livre
		p.Titulo = fabTituloTema(tema) + " 🔥 #shorts"
		if strings.TrimSpace(roteiroUsuario) != "" {
			p.Roteiro = strings.TrimSpace(roteiroUsuario)
			p.Fonte = "roteiro seu"
		} else {
			p.Roteiro = fmt.Sprintf("%s. Presta atenção, porque isso muda tudo. "+
				"Primeiro, o que ninguém te conta. Depois, o truque que funciona de verdade. "+
				"E no final, o resultado que ninguém esperava. Salva esse vídeo e compartilha.", fabTituloTema(tema))
		}
		p.Cenas = []string{"gancho", "desenvolvimento", "virada", "final"}
		p.Tags = []string{"shorts", "viral", "dicas"}
	}
	if modoID != "livre" && strings.TrimSpace(roteiroUsuario) != "" {
		p.Roteiro = strings.TrimSpace(roteiroUsuario)
		p.Fonte = "roteiro seu"
	}
	p.Descricao = p.Titulo + "\n\nFeito com a Fábrica de Shorts 🎬\n" +
		"Discord Best Code: https://discord.gg/EV8SCNb4aD\n" +
		"#" + strings.Join(p.Tags, " #")
	return p
}

// promptIA monta o pedido pra IA melhorar o roteiro seguindo a skill.
func fabPromptIA(m fabModo, tema string) string {
	return fmt.Sprintf("Você é roteirista de Shorts do Nick. Modo: %s (skill %s). "+
		"Tema: %s. Escreva SÓ o roteiro falado em português informal, 60 a 90 palavras, "+
		"gancho forte nos 3 primeiros segundos, frases curtas, virada no final, "+
		"sem inventar fato falso, sem pedir comentário (CTA é inscrever e compartilhar). "+
		"Sem título, sem explicação, só o texto que será narrado.", m.Nome, m.Skill, tema)
}
