package main

type Effort struct {
	ID              string `json:"id"`
	Label           string `json:"label"`
	Desc            string `json:"desc"`
	ReasoningEffort string `json:"-"`
	MaxTokens       int    `json:"-"`
	MaxRounds       int    `json:"-"`
	Instruction     string `json:"-"`
}

var Efforts = []Effort{
	{"low", "low", "Rápido e econômico: respostas curtas, poucas voltas de ferramenta", "low", 1024, 3,
		"Seja breve e direto. Resolva com o mínimo de passos."},
	{"medium", "medium", "Equilíbrio: qualidade boa sem demorar (padrão)", "medium", 2048, 6,
		"Trabalhe com cuidado normal: entenda o pedido, execute e confira o resultado."},
	{"high", "high", "Pensa mais fundo: planeja antes e verifica depois", "high", 4096, 10,
		"Antes de agir, faça um plano curto. Depois de executar, verifique o resultado (leia o que escreveu ou rode uma checagem) e corrija se precisar."},
	{"xhigh", "xhigh", "Muito fundo: plano detalhado, testes e revisão do próprio trabalho", "high", 8192, 16,
		"Faça um plano detalhado antes de agir. Execute em etapas, teste cada parte, revise o próprio trabalho procurando erros e só entregue quando estiver consistente."},
	{"max", "max", "Máximo: tudo do xhigh, com o maior orçamento e mais voltas", "high", 16384, 25,
		"Esforço máximo: planeje em detalhe, considere alternativas, execute em etapas pequenas, teste tudo, revise criticamente o resultado final e corrija qualquer problema antes de entregar. Não tenha pressa."},
}

func effortByID(id string) Effort {
	for _, e := range Efforts {
		if e.ID == id {
			return e
		}
	}
	return Efforts[1]
}
