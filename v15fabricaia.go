package main

// v1.5 Fábrica de Shorts (portado de ~/workspace/fabrica-shorts/ia.go,
// símbolos com prefixo fab).
//
// IA pra melhorar roteiro: PRIMEIRO a IA do próprio FreeCode — a fila
// do Infinity/free (providerCandidates: suas chaves grátis conectadas
// primeiro, depois os modelos sem chave, com rotação/cooldown da
// v1.2). Se o FreeCode não tiver candidato utilizável ou todos
// baterem no limite, cai pras fontes free diretas da Fábrica
// (Kilo/OVH/Pollinations) e, por último, pro template offline.
// A fonte real é sempre declarada no pacote. Nada de nome inventado.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type fabFonteIA struct {
	Nome, URL, Modelo string
}

// Fontes free diretas (reserva, quando a fila do FreeCode não responde).
var fabFontesIA = []fabFonteIA{
	{"Auto Free (Kilo Gateway)", "https://ai-gateway.kilo.ai/api/v1/chat/completions", "kilo-auto/free"},
	{"Qwen3.8 27B (OVHcloud)", "https://oai.endpoints.kepler.ai.cloud.ovh.net/v1/chat/completions", "Qwen3.8-27B"},
	{"Nemotron Lightning (Pollinations)", "https://text.pollinations.ai/openai/chat/completions", "openai"},
}

func fabSemIA() bool {
	return os.Getenv("FABRICA_SEM_IA") == "1" || os.Getenv("FREECODE_FABRICA_SEM_IA") == "1"
}

// fabChamarModelo chama um candidato do FreeCode (injetável nos testes).
var fabChamarModelo = func(cand providerCand, prompt string) (string, error) {
	msg, usage, err := callProvider(cand.PC,
		[]Message{{Role: "user", Content: prompt}}, nil, effortByID("low"), nil)
	if err == nil && usage != nil {
		recordInfinitySuccess(cand.ID, usage.PromptTokens+usage.CompletionTokens)
	}
	if err != nil {
		recordInfinityFailure(cand.ID, err)
	}
	return msg.Content, err
}

// fabIAFreeCode tenta a fila Infinity/free do FreeCode (no máximo 5
// candidatos, 50s cada). Devolve (texto, fonte declarada).
func (s *fabServidor) fabIAFreeCode(ctx context.Context, prompt string, minPalavras int) (string, string) {
	if s == nil || s.cfg == nil || fabSemIA() {
		return "", ""
	}
	cands := providerCandidates(s.cfg)
	if len(cands) > 5 {
		cands = cands[:5]
	}
	for _, cand := range cands {
		if ctx.Err() != nil {
			return "", ""
		}
		type resultado struct {
			txt string
			err error
		}
		ch := make(chan resultado, 1)
		go func(cand providerCand) {
			txt, err := fabChamarModelo(cand, prompt)
			ch <- resultado{txt, err}
		}(cand)
		select {
		case r := <-ch:
			if r.err == nil && len(strings.Fields(r.txt)) >= minPalavras &&
				!strings.Contains(r.txt, "Free limit reached") {
				return fabLimparRoteiro(r.txt),
					"IA do FreeCode (Infinity/free): " + cand.ID + "/" + cand.PC.Model
			}
		case <-time.After(50 * time.Second):
			// candidato lento demais: tenta o próximo da fila
		case <-ctx.Done():
			return "", ""
		}
	}
	return "", ""
}

// fabIAFontesDiretas: reserva com as fontes free da Fábrica original.
func fabIAFontesDiretas(ctx context.Context, prompt string, minPalavras int) (string, string) {
	if fabSemIA() {
		return "", ""
	}
	for _, f := range fabFontesIA {
		txt, err := fabChamarIA(ctx, f, prompt)
		if err == nil && len(strings.Fields(txt)) >= minPalavras {
			return fabLimparRoteiro(txt), "IA free (fonte direta da Fábrica): " + f.Nome
		}
	}
	return "", ""
}

// fabMelhorarRoteiro tenta IA; devolve (roteiro, fonte). Sem IA, template.
func (s *fabServidor) fabMelhorarRoteiro(ctx context.Context, m fabModo, tema string) (string, string) {
	if fabSemIA() {
		return "", ""
	}
	prompt := fabPromptIA(m, tema)
	if txt, fonte := s.fabIAFreeCode(ctx, prompt, 25); txt != "" {
		return txt, fonte
	}
	return fabIAFontesDiretas(ctx, prompt, 25)
}

// fabMelhorarTextoLivre: sugestão curta do painel, mesma ordem de fontes.
func (s *fabServidor) fabMelhorarTextoLivre(ctx context.Context, prompt string) (string, string) {
	if txt, fonte := s.fabIAFreeCode(ctx, prompt, 8); txt != "" {
		return txt, fonte
	}
	return fabIAFontesDiretas(ctx, prompt, 8)
}

func fabChamarIA(ctx context.Context, f fabFonteIA, prompt string) (string, error) {
	cctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	body, _ := json.Marshal(map[string]any{
		"model": f.Modelo,
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
		"max_tokens": 500,
	})
	req, err := http.NewRequestWithContext(cctx, "POST", f.URL, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	dados, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("status %d", resp.StatusCode)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(dados, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("resposta inválida")
	}
	txt := strings.TrimSpace(out.Choices[0].Message.Content)
	if strings.Contains(txt, "Free limit reached") || strings.Contains(txt, "rate limit") {
		return "", fmt.Errorf("limite free")
	}
	return txt, nil
}

func fabLimparRoteiro(s string) string {
	s = strings.Trim(s, " \n\t\"'`")
	// tira markdown simples
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "#", "")
	linhas := strings.Split(s, "\n")
	var boas []string
	for _, l := range linhas {
		l = strings.TrimSpace(l)
		if l != "" {
			boas = append(boas, l)
		}
	}
	return strings.Join(boas, " ")
}
