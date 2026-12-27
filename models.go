package main

// Catálogo de modelos que já vem embutido no FreeCode (visível no seletor
// desde a primeira abertura, TODOS agrupados por provedor — pedido do Nick
// na v0.4.3: "colocar mais IAs free igual o OpenCode", sem esconder modelo
// de provedor não conectado).
//
// Regra de honestidade:
//   - "Free-Models" (Ready): só quem responde DE VERDADE sem chave e sem
//     configurar nada — é a única seção do seletor pra quem não conectou
//     nenhuma chave (regra do Nick na v0.4.3). Conferido em 2026-12-25:
//     Pollinations anônimo tem 1 modelo (openai-fast/Nemotron Lightning);
//     Kilo Gateway serve os modelos :free sem autenticação (200/h por IP,
//     testado: kilo-auto/free respondeu 200); OVHcloud AI Endpoints serve
//     o catálogo anônimo a 2 pedidos/min por IP e modelo (testado:
//     Qwen3.8-27B respondeu "funcionou"). Limites anônimos são apertados e
//     compartilhados por rede — a nota de cada modelo diz isso. LLM7 foi
//     testado e descartado (agora exige token).
//   - "Grátis · precisa de chave": plano free real do provedor, com chave
//     grátis dele. Lista conferida em 2026-12-25 (OpenRouter pela API
//     pública /v1/models: 15 rotas :free incluindo o Free Router; os
//     aliases "~...-latest:free" ficaram fora pra não duplicar o mesmo
//     modelo). Limites de cada plano vão na nota do modelo/provedor.
//   - "Local": Ollama/FreeLLMAPI rodando no PC do usuário.
//   - Modelos Free exclusivos do OpenCode (Big Pickle, Iceman, MiMo Flash
//     Free etc.) NÃO entram: os termos dizem que free-tier chat exige o
//     cliente OpenCode; listar aqui seria promessa falsa. Alguns deles têm
//     rota free real em outro provedor (Flint 1.1 e Nemotron no OpenRouter,
//     North Mini Code na Cohere) e entram por lá.
//   - Descartados por não terem mais free de API em dez/2026: GitHub Models
//     (aposentado em jul/2026), Hugging Face Inference (sem créditos free)
//     e Mistral (API sem free tier). Cerebras (só trial com cartão) entrou
//     na v1.2 rotulada trial, FORA da promessa de grátis permanente.
//   - v1.2 "Infinity": 25 Ready sem chave (Pollinations 1, Kilo 14,
//     OVH 10). Os 5 novos do Kilo responderam "ok" ao vivo sem chave em
//     2026-12-27. OVH novos deram 429 anônimo compartilhado e ficaram
//     fora até teste limpo. O Infinity soma essas fontes + chaves
//     conectadas e troca no limite — não é ilimitado de verdade.
type CatalogModel struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Provider     string `json:"provider"`
	ProviderName string `json:"providerName"`
	Free         bool   `json:"free"`
	Default      bool   `json:"default,omitempty"`
	NeedKey      bool   `json:"needKey"`
	NeedEndpoint bool   `json:"needEndpoint"`
	Ready        bool   `json:"ready"` // funciona agora, sem chave e sem configurar nada
	Local        bool   `json:"local"` // roda no PC do usuário (Ollama/FreeLLMAPI)
	Note         string `json:"note"`
	Vision       bool   `json:"vision"` // enxerga imagem anexada
	// v1.2: faixa do modelo pro seletor/painel Infinity:
	// "codigo" | "rapido" | "contexto" | "geral" (preenchido no init).
	Tier string `json:"tier"`
}

func readyModel(id, name, prov, provName, note string) CatalogModel {
	return CatalogModel{ID: id, Name: name, Provider: prov, ProviderName: provName,
		Free: true, Ready: true, Note: note}
}
func keyModel(id, name, prov, provName, note string, vision bool) CatalogModel {
	return CatalogModel{ID: id, Name: name, Provider: prov, ProviderName: provName,
		Free: true, NeedKey: true, Note: note, Vision: vision}
}
func localModel(id, name, prov, provName, note string, vision bool) CatalogModel {
	return CatalogModel{ID: id, Name: name, Provider: prov, ProviderName: provName,
		Free: true, NeedEndpoint: true, Local: true, Note: note, Vision: vision}
}

// trialModel: NÃO é free permanente (ex.: Cerebras). Free=false de
// propósito, pra UI nunca vender como grátis pra sempre.
func trialModel(id, name, prov, provName, note string, vision bool) CatalogModel {
	return CatalogModel{ID: id, Name: name, Provider: prov, ProviderName: provName,
		Free: false, NeedKey: true, Note: note, Vision: vision}
}

const (
	noteOR     = "Chave grátis do OpenRouter. Plano free: 20 pedidos/min e 50/dia (1.000/dia se já comprou US$ 10 de crédito)."
	noteGroq   = "Chave grátis do Groq (console.groq.com), sem cartão. Plano free com limite por minuto/dia."
	noteGemini = "Chave grátis do Google AI Studio (aistudio.google.com), sem cartão. Cota free por projeto."
	noteNvidia = "Chave grátis do NVIDIA Build (build.nvidia.com), sem cartão. Endpoints free pra prototipar, com limite de ritmo."
	noteCohere = "Chave trial grátis da Cohere (dashboard.cohere.com), sem cartão: 1.000 chamadas/mês, uso pessoal/avaliação."
	noteCF     = "Token grátis da Cloudflare + Account ID (painel Infinity monta o endpoint). Limite real: 10.000 Neurons/dia somando todos os modelos, reset 00:00 UTC; no plano Free, acima disso o pedido falha (não cobra). Não é ilimitado."
	noteCereb  = "TRIAL com cartão, NÃO é free permanente: US$ 5 de crédito por 30 dias depois de cadastrar método de pagamento (cloud.cerebras.ai)."
	noteSamba  = "Chave grátis da SambaNova (cloud.sambanova.ai), sem cartão. Free bem apertado: 20 pedidos/dia."
	noteZai    = "Chave grátis da Z.AI (z.ai), sem cartão. Modelos Flash a US$ 0, com limite de concorrência."
)

var Catalog = []CatalogModel{
	// v1.2 Infinity — provedor pseudo: soma chaves conectadas + 25
	// modelos sem chave e troca sozinho no limite/cooldown. Ready=false
	// de propósito (não é um modelo a mais sem chave; é a rotação), pra
	// contagem honesta de 25 Ready não inflar. Padrão de instalação nova.
	{ID: "infinity-auto", Name: "Infinity (automático)", Provider: "infinity", ProviderName: "Infinity",
		Free: true, Default: true, Tier: "geral",
		Note: "Um modelo só, várias fontes grátis: suas chaves conectadas primeiro, depois 25 modelos sem chave. Troca sozinho quando uma fonte bate no limite. Não é ilimitado de verdade — cada fonte tem cota e reset."},

	// Pollinations — pronto sem chave (catálogo anônimo conferido)
	readyModel("openai", "Nemotron Lightning", "pollinations", "Pollinations",
		"Pronto pra usar: sem chave e sem cadastro. Limite de 1 resposta a cada ~45s e 100/dia por rede."),

	// Kilo Gateway — modelos :free SEM chave (200 pedidos/h por IP)
	readyModel("kilo-auto/free", "Auto Free (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave: o gateway escolhe um modelo grátis. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("nvidia/nemotron-3.5-super-vl:free", "Nemotron 3.5 Super VL (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, enxerga imagem. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("prime-intellect/intellect-4:free", "INTELLECT-4 (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, contexto de 1M. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("recursive/flint-v1.1:free", "Flint 1.1 (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, feito pra código. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("nvidia/nemotron-3-ultra-550b-a55b:free", "Nemotron 3 Ultra (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, contexto de 1M. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("nvidia/nemotron-3.5-lightning:free", "Nemotron 3.5 Lightning (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, rápido. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("particle-ai/particle-1:free", "Particle-1 (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, enxerga imagem. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("scaledown/toolcall:free", "Toolcall (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, especialista em ferramentas. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("liquid/lfm-3-1.7b:free", "LFM3 1.7B (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, pequenininho e rápido. Limite anônimo de 200 pedidos/h por rede."),
	// v1.2: testados ao vivo sem chave em 2026-12-27 (responderam "ok")
	readyModel("upstage/solar-mini-4-5-free", "Solar Mini 4.5 (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, contexto de 524K. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free", "Nemotron 3 Nano Omni (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo, multimodal com raciocínio. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("openrouter/free", "Free Router (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo: escolhe sozinho um modelo grátis disponível. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("reflection/beam-contributor", "Beam Contributor (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo. Limite anônimo de 200 pedidos/h por rede."),
	readyModel("stealth/glyph-cluster", "Glyph Cluster (Kilo)", "kilo", "Kilo Gateway",
		"Sem chave pelo Kilo. Limite anônimo de 200 pedidos/h por rede."),

	// OVHcloud AI Endpoints — catálogo anônimo SEM chave (2 pedidos/min por modelo)
	readyModel("Qwen3.8-27B", "Qwen3.8 27B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud (Europa). Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("Qwen3.5-397B-A17B", "Qwen3.5 397B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, gigante de contexto 262K. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("DeepSeek-V4.1-Flash-1017", "DeepSeek V4.1 Flash (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("gpt-oss-120b", "GPT-OSS 120B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, raciocínio forte. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("gpt-oss-20b", "GPT-OSS 20B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, leve e rápido. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("Meta-Llama-3_3-70B-Instruct", "Llama 3.3 70B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("Mistral-Small-3.2-24B-Instruct-2506", "Mistral Small 3.2 (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("gemma-4-26b-a4b", "Gemma 4 26B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, multimodal. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("qwen3-vl-30b-a3b", "Qwen3-VL 30B (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, enxerga imagem. Limite anônimo: 2 pedidos/min por modelo."),
	readyModel("laguna-xs-2.1", "Laguna XS 2.1 (OVH)", "ovh", "OVHcloud",
		"Sem chave na OVHcloud, feito pra código. Limite anônimo: 2 pedidos/min por modelo."),

	// OpenRouter — rotas :free atuais (API pública conferida em 2026-12-25)
	keyModel("openrouter/free", "Free Router", "openrouter", "OpenRouter",
		"Escolhe sozinho um modelo grátis disponível. "+noteOR, true),
	keyModel("z-ai/glm-5.3:free", "GLM 5.3", "openrouter", "OpenRouter",
		"Contexto de 1M, forte em código e agente. "+noteOR, false),
	keyModel("prime-intellect/intellect-4:free", "INTELLECT-4", "openrouter", "OpenRouter",
		"Contexto de 1M, feito pra tarefas longas de agente. "+noteOR, false),
	keyModel("particle-ai/particle-1:free", "Particle-1", "openrouter", "OpenRouter",
		"Contexto de 1M, enxerga imagem. "+noteOR, true),
	keyModel("nvidia/nemotron-3-ultra-550b-a55b:free", "Nemotron 3 Ultra 550B", "openrouter", "OpenRouter",
		"Modelo gigante da NVIDIA, contexto de 1M. "+noteOR, false),
	keyModel("nvidia/nemotron-3.5-lightning:free", "Nemotron 3.5 Lightning", "openrouter", "OpenRouter",
		"Rápido, contexto de 1M, bom com ferramentas. "+noteOR, false),
	keyModel("nvidia/nemotron-3.5-super-vl:free", "Nemotron 3.5 Super VL", "openrouter", "OpenRouter",
		"Contexto de 1M e enxerga imagem/vídeo. "+noteOR, true),
	keyModel("nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free", "Nemotron 3 Nano Omni", "openrouter", "OpenRouter",
		"Multimodal (imagem/áudio/vídeo), raciocínio. "+noteOR, true),
	keyModel("recursive/flint-v1.1:free", "Flint 1.1", "openrouter", "OpenRouter",
		"Feito pra agentes de código (o mesmo do OpenCode Free, por aqui com chave). "+noteOR, false),
	keyModel("scaledown/toolcall:free", "Toolcall", "openrouter", "OpenRouter",
		"Especialista em chamada de ferramentas, contexto de 1M. "+noteOR, false),
	keyModel("google/gemma-4-31b-it:free", "Gemma 4 31B", "openrouter", "OpenRouter",
		"Modelo aberto do Google, multimodal. "+noteOR, true),
	keyModel("google/gemma-4-26b-a4b-it:free", "Gemma 4 26B", "openrouter", "OpenRouter",
		"Versão leve do Gemma 4, multimodal. "+noteOR, true),
	keyModel("liquid/lfm-3-1.7b:free", "LFM3 1.7B", "openrouter", "OpenRouter",
		"Pequenininho e rápido pra tarefas simples. "+noteOR, false),

	// Groq — free sem cartão (modelos de chat do plano free, dez/2026)
	keyModel("openai/gpt-oss-120b", "GPT-OSS 120B", "groq", "Groq",
		"Raciocínio forte e velocidade absurda. "+noteGroq, false),
	keyModel("openai/gpt-oss-20b", "GPT-OSS 20B", "groq", "Groq",
		"Leve e muito rápido. "+noteGroq, false),
	keyModel("qwen/qwen3.8-27b", "Qwen3.8 27B", "groq", "Groq",
		"Multimodal, enxerga imagem. "+noteGroq, true),

	// Google Gemini — free tier do AI Studio
	keyModel("gemini-4-hydrogen", "Gemini 4 Hydrogen", "gemini", "Google Gemini",
		"Geração nova do Google no free tier, multimodal. "+noteGemini, true),
	keyModel("gemini-3.8-flash", "Gemini 3.8 Flash", "gemini", "Google Gemini",
		"Contexto de 1M, multimodal, forte em código. "+noteGemini, true),
	keyModel("gemini-3.6-flash", "Gemini 3.6 Flash", "gemini", "Google Gemini",
		"Contexto de 1M, multimodal. "+noteGemini, true),
	keyModel("gemini-3.5-flash-lite", "Gemini 3.5 Flash-Lite", "gemini", "Google Gemini",
		"Rápido e econômico na cota, multimodal. "+noteGemini, true),
	keyModel("gemini-3.1-flash-lite", "Gemini 3.1 Flash-Lite", "gemini", "Google Gemini",
		"Leve pra tarefas do dia a dia, multimodal. "+noteGemini, true),
	keyModel("gemma-4-31b-it", "Gemma 4 31B (Google)", "gemini", "Google Gemini",
		"Modelo aberto do Google pela API do Gemini. "+noteGemini, true),

	// NVIDIA Build (NIM) — endpoints free marcados no catálogo deles
	keyModel("nvidia/nemotron-3-ultra-550b-a55b", "Nemotron 3 Ultra (NVIDIA)", "nvidia", "NVIDIA",
		"550B MoE, contexto de até 1M. "+noteNvidia, false),
	keyModel("nvidia/nemotron-3.5-lightning-30b-a3b", "Nemotron 3.5 Lightning (NVIDIA)", "nvidia", "NVIDIA",
		"Rápido, bom com ferramentas. "+noteNvidia, false),
	keyModel("nvidia/nemotron-3.5-super-vl-120b-a12b", "Nemotron 3.5 Super VL (NVIDIA)", "nvidia", "NVIDIA",
		"Enxerga imagem. "+noteNvidia, true),
	keyModel("nvidia/nemotron-3-nano-omni-30b-a3b-reasoning", "Nemotron 3 Nano Omni (NVIDIA)", "nvidia", "NVIDIA",
		"Multimodal com raciocínio. "+noteNvidia, true),
	keyModel("z-ai/glm-5.3-flash", "GLM 5.3 Flash (NVIDIA)", "nvidia", "NVIDIA",
		"GLM rápido pra código. "+noteNvidia, false),
	keyModel("moonshotai/kimi-k3.1-pro", "Kimi K3.1 Pro (NVIDIA)", "nvidia", "NVIDIA",
		"Kimi forte em código e agente. "+noteNvidia, false),
	keyModel("minimaxai/minimax-m3.1-flash", "MiniMax M3.1 Flash (NVIDIA)", "nvidia", "NVIDIA",
		"MiniMax rápido. "+noteNvidia, false),
	keyModel("thinkingmachines/inkling-2-small", "Inkling 2 Small (NVIDIA)", "nvidia", "NVIDIA",
		"Modelo da Thinking Machines. "+noteNvidia, false),
	keyModel("poolside/laguna-xs-2.1", "Laguna XS 2.1 (NVIDIA)", "nvidia", "NVIDIA",
		"Feito pra código. "+noteNvidia, false),
	keyModel("stepfun-ai/step-5-preview", "Step 5 Preview (NVIDIA)", "nvidia", "NVIDIA",
		"Preview gigante da StepFun. "+noteNvidia, false),

	// Cohere — chave trial grátis
	keyModel("north-mini-code-1.0", "North Mini Code", "cohere", "Cohere",
		"Especialista em código agêntico, grátis na Cohere. "+noteCohere, false),
	keyModel("command-a-plus-05-2026", "Command A+", "cohere", "Cohere",
		"Flagship da Cohere. "+noteCohere, false),
	keyModel("command-a-03-2025", "Command A", "cohere", "Cohere",
		"Contexto de 256K, forte em agente. "+noteCohere, false),
	keyModel("command-a-reasoning-08-2025", "Command A Reasoning", "cohere", "Cohere",
		"Versão de raciocínio do Command A. "+noteCohere, false),
	keyModel("command-a-vision-07-2025", "Command A Vision", "cohere", "Cohere",
		"Enxerga imagem. "+noteCohere, true),
	keyModel("command-r-plus-08-2024", "Command R+", "cohere", "Cohere",
		"Clássico forte em RAG e ferramentas. "+noteCohere, false),
	keyModel("command-r-08-2024", "Command R", "cohere", "Cohere",
		"Equilíbrio de qualidade e velocidade. "+noteCohere, false),
	keyModel("command-r7b-12-2024", "Command R7B", "cohere", "Cohere",
		"Pequeno e rápido. "+noteCohere, false),

	// Cloudflare Workers AI — embutido no FreeCode (HTTPS direto, sem
	// instalar programa nenhum): token + Account ID no painel Infinity.
	// 10.000 Neurons/dia somando modelos, reset 00:00 UTC, não ilimitado.
	keyModel("@cf/openai/gpt-oss-120b", "GPT-OSS 120B (Cloudflare)", "cloudflare", "Cloudflare",
		"Raciocínio forte dentro da cota diária. "+noteCF, false),
	keyModel("@cf/openai/gpt-oss-20b", "GPT-OSS 20B (Cloudflare)", "cloudflare", "Cloudflare",
		"Leve, gasta pouca cota. "+noteCF, false),
	keyModel("@cf/qwen/qwen3.8-27b", "Qwen3.8 27B (Cloudflare)", "cloudflare", "Cloudflare",
		"Contexto de 262K, multimodal. "+noteCF, true),
	keyModel("@cf/qwen/qwen2.5-coder-32b-instruct", "Qwen2.5 Coder 32B (Cloudflare)", "cloudflare", "Cloudflare",
		"Especialista em código. "+noteCF, false),
	keyModel("@cf/meta/llama-3.3-70b-instruct-fp8-fast", "Llama 3.3 70B (Cloudflare)", "cloudflare", "Cloudflare",
		"Llama grande e rápido. "+noteCF, false),
	keyModel("@cf/meta/llama-4-scout-17b-16e-instruct", "Llama 4 Scout (Cloudflare)", "cloudflare", "Cloudflare",
		"Multimodal, contexto de 131K. "+noteCF, true),
	keyModel("@cf/google/gemma-4-26b-a4b-it", "Gemma 4 26B (Cloudflare)", "cloudflare", "Cloudflare",
		"Gemma leve e multimodal. "+noteCF, true),

	// SambaNova — free apertado, mas real
	keyModel("gpt-oss-120b", "GPT-OSS 120B (SambaNova)", "sambanova", "SambaNova",
		"Velocidade extrema no chip RDU. "+noteSamba, false),
	keyModel("gemma-4-31B-it", "Gemma 4 31B (SambaNova)", "sambanova", "SambaNova",
		"Multimodal. "+noteSamba, true),

	// Z.AI — Flash a US$ 0
	keyModel("glm-4.7-flash", "GLM-4.7-Flash", "zai", "Z.AI",
		"GLM free pra código e agente. "+noteZai, false),
	keyModel("glm-4.5-flash", "GLM-4.5-Flash", "zai", "Z.AI",
		"GLM free rápido. "+noteZai, false),
	keyModel("glm-4.6v-flash", "GLM-4.6V-Flash", "zai", "Z.AI",
		"GLM free que enxerga imagem. "+noteZai, true),

	// Cerebras — TRIAL com cartão, não é free permanente (v1.2)
	trialModel("gpt-oss-120b", "GPT-OSS 120B (Cerebras trial)", "cerebras", "Cerebras",
		"Velocidade extrema no trial. "+noteCereb, false),
	trialModel("qwen-3.8-27b", "Qwen3.8 27B (Cerebras trial)", "cerebras", "Cerebras",
		"Qwen rápido no trial. "+noteCereb, false),
	trialModel("inkling-2-small", "Inkling 2 Small (Cerebras trial)", "cerebras", "Cerebras",
		"Modelo da Thinking Machines no trial. "+noteCereb, false),

	// FreeLLMAPI local — gateway que soma provedores grátis
	localModel("auto", "Auto (melhor grátis)", "freellmapi", "FreeLLMAPI",
		"O gateway local escolhe o melhor provedor grátis. Precisa do FreeLLMAPI rodando no seu PC.", false),
	localModel("auto:smart", "Auto Smart", "freellmapi", "FreeLLMAPI",
		"Prioriza qualidade entre os provedores grátis. Precisa do FreeLLMAPI rodando.", false),
	localModel("auto:fast", "Auto Fast", "freellmapi", "FreeLLMAPI",
		"Prioriza velocidade entre os provedores grátis. Precisa do FreeLLMAPI rodando.", false),

	// Ollama local — roda no PC, sem internet e sem cota
	localModel("llama3.2", "Llama 3.2", "ollama", "Ollama",
		"Local e infinito de verdade, leve. Precisa do Ollama e `ollama pull llama3.2`.", false),
	localModel("llama3.1", "Llama 3.1", "ollama", "Ollama",
		"Local, clássico com ferramentas. `ollama pull llama3.1`.", false),
	localModel("qwen3", "Qwen3", "ollama", "Ollama",
		"Local, pensa antes de responder. `ollama pull qwen3`.", false),
	localModel("qwen3.5", "Qwen3.5", "ollama", "Ollama",
		"Local, multimodal e com ferramentas. `ollama pull qwen3.5`.", true),
	localModel("qwen2.5-coder", "Qwen2.5 Coder", "ollama", "Ollama",
		"Local, focado em código. `ollama pull qwen2.5-coder`.", false),
	localModel("qwen3-coder", "Qwen3-Coder", "ollama", "Ollama",
		"Local, agente de código (30B, pede PC forte). `ollama pull qwen3-coder`.", false),
	localModel("deepseek-r1", "DeepSeek R1", "ollama", "Ollama",
		"Local, forte em raciocínio. `ollama pull deepseek-r1`.", false),
	localModel("gemma3", "Gemma 3", "ollama", "Ollama",
		"Local, leve e multimodal. `ollama pull gemma3`.", true),
	localModel("gemma4", "Gemma 4", "ollama", "Ollama",
		"Local, multimodal com ferramentas. `ollama pull gemma4`.", true),
	localModel("gpt-oss", "GPT-OSS (local)", "ollama", "Ollama",
		"Local, raciocínio e ferramentas (20B). `ollama pull gpt-oss`.", false),

	// Sua chave — qualquer API compatível com OpenAI
	{ID: "custom", Name: "Personalizado (sua chave)", Provider: "custom", ProviderName: "Sua chave",
		Free: false, NeedKey: true, NeedEndpoint: true,
		Note: "Qualquer API compatível com OpenAI: endpoint, chave e modelo em Configurações → API Keys."},
}

func init() {
	for i := range Catalog {
		if Catalog[i].Provider == "kilo" && (Catalog[i].ID == "particle-ai/particle-1:free" || Catalog[i].ID == "nvidia/nemotron-3.5-super-vl:free" || Catalog[i].ID == "nvidia/nemotron-3-nano-omni-30b-a3b-reasoning:free") {
			Catalog[i].Vision = true
		}
		if Catalog[i].Provider == "ovh" && (Catalog[i].ID == "gemma-4-26b-a4b" || Catalog[i].ID == "qwen3-vl-30b-a3b") {
			Catalog[i].Vision = true
		}
		if Catalog[i].Tier == "" {
			Catalog[i].Tier = tierForModel(Catalog[i])
		}
	}
}

// tierForModel classifica o modelo numa faixa do seletor v1.2:
// "codigo" (feito pra programar/agente), "contexto" (janela gigante),
// "rapido" (leve/veloz) ou "geral". Regra por nome/nota do catálogo —
// todo modelo sai com tier preenchido.
func tierForModel(m CatalogModel) string {
	id := lowerASCII(m.ID)
	note := lowerASCII(m.Note)
	switch {
	case containsAny(id, "coder", "code", "flint", "laguna", "north-mini", "toolcall", "kimi", "glm-"):
		return "codigo"
	case containsAny(note, "contexto de 1m", "contexto de 524k", "contexto 262k", "contexto de 262k", "contexto de 256k") ||
		containsAny(id, "intellect", "ultra", "particle", "solar-mini"):
		return "contexto"
	case containsAny(id, "flash-lite", "lightning", "lfm", "nano", "mini", "small", "20b", "fast", "scout", "r7b", "1.7b", "xs-"):
		return "rapido"
	default:
		return "geral"
	}
}

func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 32
		}
	}
	return string(b)
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if containsFold(s, sub) {
			return true
		}
	}
	return false
}

// readyModelCount: quantos modelos funcionam agora sem chave (25 na v1.2).
func readyModelCount() int {
	n := 0
	for _, m := range Catalog {
		if m.Ready {
			n++
		}
	}
	return n
}

func catalogModel(provider, id string) *CatalogModel {
	for i := range Catalog {
		if Catalog[i].Provider == provider && Catalog[i].ID == id {
			return &Catalog[i]
		}
	}
	return nil
}

// modelVision: o modelo atual enxerga imagem? Catálogo primeiro; depois
// heurística pelo nome (modelos custom conhecidos).
func modelVision(provider, id string) bool {
	if cm := catalogModel(provider, id); cm != nil {
		return cm.Vision
	}
	for _, hint := range []string{"vision", "-vl", "vl-", "llava", "gemma-4", "gemma3", "gemma4", "gpt-4o", "claude", "qwen2-vl", "pixtral", "moondream", "gemini", "qwen3.5", "qwen3.8"} {
		if containsFold(id, hint) {
			return true
		}
	}
	return false
}
