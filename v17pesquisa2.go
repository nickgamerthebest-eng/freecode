package main

/* v1.7 Pesquisa profunda 2.0: subagentes pesquisadores em paralelo
   (cada um com suas consultas), mais fontes, comparação de fontes
   que discordam e citações clicáveis [n](url) no relatório.
   A discordância é detectada de forma declarada: números com a
   mesma unidade/contexto e valores diferentes entre fontes, e
   conclusões opostas (vantagem x desvantagem/problema) — sempre
   mostrando as duas fontes, nunca escolhendo uma calado. */

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// v17DividirConsultas reparte as consultas entre N pesquisadores.
func v17DividirConsultas(consultas []string, n int) [][]string {
	if n < 1 {
		n = 1
	}
	if n > len(consultas) {
		n = len(consultas)
	}
	grupos := make([][]string, n)
	for i, q := range consultas {
		grupos[i%n] = append(grupos[i%n], q)
	}
	return grupos
}

var v17NumeroRe = regexp.MustCompile(`(\d+(?:[.,]\d+)?)\s*(%|por cento|mil|milhões|milhoes|bilhões|bilhoes|reais|dólares|dolares|usuários|usuarios|downloads|segundos|minutos|horas|dias|anos|GB|MB|tokens|pedidos)`)

// v17CompararFontes procura discordâncias reais entre as fontes lidas.
func v17CompararFontes(fontes []v16Fonte) []string {
	type achado struct {
		valor float64
		texto string
		fonte int
	}
	porUnidade := map[string][]achado{}
	for i, f := range fontes {
		texto := f.Titulo + " " + f.Trecho
		for _, m := range v17NumeroRe.FindAllStringSubmatch(texto, -1) {
			v, err := strconv.ParseFloat(strings.Replace(m[1], ",", ".", 1), 64)
			if err != nil || v == 0 {
				continue
			}
			unidade := strings.ToLower(m[2])
			porUnidade[unidade] = append(porUnidade[unidade],
				achado{v, m[1] + " " + m[2], i})
		}
	}
	var divergencias []string
	unidades := make([]string, 0, len(porUnidade))
	for u := range porUnidade {
		unidades = append(unidades, u)
	}
	sort.Strings(unidades)
	for _, unidade := range unidades {
		achados := porUnidade[unidade]
		// maior diferença entre fontes diferentes
		var menor, maior *achado
		for i := range achados {
			a := &achados[i]
			if menor == nil || a.valor < menor.valor {
				menor = a
			}
			if maior == nil || a.valor > maior.valor {
				maior = a
			}
		}
		if menor != nil && maior != nil && menor.fonte != maior.fonte &&
			maior.valor >= menor.valor*1.5 && maior.valor-menor.valor >= 1 {
			divergencias = append(divergencias, fmt.Sprintf(
				"Números diferentes pra \"%s\": [%d](%s) fala %s, mas [%d](%s) fala %s. Confira as duas antes de confiar.",
				unidade, menor.fonte+1, fontes[menor.fonte].URL, menor.texto,
				maior.fonte+1, fontes[maior.fonte].URL, maior.texto))
		}
		if len(divergencias) >= 5 {
			break
		}
	}
	// Conclusões opostas: fonte elogiando x fonte apontando problema.
	positivos := []string{"vantagem", "excelente", "recomendado", "melhor opção", "vale a pena"}
	negativos := []string{"desvantagem", "problema", "evite", "não vale", "limitação grave", "reclamação"}
	posFonte, negFonte := -1, -1
	for i, f := range fontes {
		baixo := strings.ToLower(f.Titulo + " " + f.Trecho)
		if posFonte < 0 {
			for _, p := range positivos {
				if strings.Contains(baixo, p) {
					posFonte = i
					break
				}
			}
		}
		if negFonte < 0 {
			for _, n := range negativos {
				if strings.Contains(baixo, n) {
					negFonte = i
					break
				}
			}
		}
	}
	if posFonte >= 0 && negFonte >= 0 && posFonte != negFonte {
		divergencias = append(divergencias, fmt.Sprintf(
			"Conclusões opostas: [%d](%s) destaca vantagens, enquanto [%d](%s) aponta problemas/desvantagens. O relatório mostra os dois lados.",
			posFonte+1, fontes[posFonte].URL, negFonte+1, fontes[negFonte].URL))
	}
	return divergencias
}

// v17PesquisaParalela busca+lê com pesquisadores em paralelo.
// Devolve fontes, notas, pesquisadores (pro painel) — ordem das
// fontes é a ordem de descoberta, sem duplicar URL.
func v17PesquisaParalela(ctxDone func() bool, consultas []string, maxFontes int,
	progresso func(pct int, etapa string, pesquisadores []v16Pesquisador)) ([]v16Fonte, []string, []v16Pesquisador) {

	nPesq := 3
	if len(consultas) <= 3 {
		nPesq = len(consultas)
	}
	grupos := v17DividirConsultas(consultas, nPesq)
	pesquisadores := make([]v16Pesquisador, len(grupos))
	for i, g := range grupos {
		pesquisadores[i] = v16Pesquisador{
			Nome: fmt.Sprintf("Pesquisador %d", i+1), Status: "buscando", Consultas: g}
	}
	var mu sync.Mutex
	seen := map[string]bool{}
	var candidatos []searchResult
	var notas []string
	feitas := 0
	var wg sync.WaitGroup
	for gi, grupo := range grupos {
		wg.Add(1)
		go func(gi int, grupo []string) {
			defer wg.Done()
			for _, q := range grupo {
				if ctxDone() {
					return
				}
				results, note := v16SearchFunc(q)
				mu.Lock()
				if note != "" {
					notas = append(notas, "Busca \""+q+"\":"+note)
				}
				for _, r := range results {
					if r.URL == "" || seen[r.URL] {
						continue
					}
					seen[r.URL] = true
					candidatos = append(candidatos, r)
					pesquisadores[gi].Fontes++
				}
				feitas++
				pct := 10 + 40*feitas/max(1, len(consultas))
				snap := append([]v16Pesquisador(nil), pesquisadores...)
				mu.Unlock()
				progresso(pct, fmt.Sprintf("%d pesquisadores em paralelo buscando…", len(grupos)), snap)
			}
			mu.Lock()
			pesquisadores[gi].Status = "pronto"
			mu.Unlock()
		}(gi, grupo)
	}
	wg.Wait()
	if len(candidatos) > maxFontes {
		candidatos = candidatos[:maxFontes]
	}

	// Leitura das páginas também em paralelo (até 4 ao mesmo tempo).
	fontes := make([]v16Fonte, len(candidatos))
	sem := make(chan struct{}, 4)
	lidas := 0
	for i, r := range candidatos {
		wg.Add(1)
		go func(i int, r searchResult) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if ctxDone() {
				return
			}
			trecho := r.Snippet
			if texto := v16FetchFunc(r.URL); !strings.HasPrefix(texto, "Leitura bloqueada") &&
				!strings.HasPrefix(texto, "Não consegui") && !strings.HasPrefix(texto, "A página") &&
				!strings.HasPrefix(texto, "Esse endereço") {
				trecho = strings.TrimSpace(strings.TrimPrefix(texto, "Fonte: "+r.URL))
			}
			fontes[i] = v16Fonte{Titulo: r.Title, URL: r.URL, Trecho: studioTruncate(trecho, 4000)}
			mu.Lock()
			lidas++
			pct := 55 + 30*lidas/max(1, len(candidatos))
			snap := append([]v16Pesquisador(nil), pesquisadores...)
			mu.Unlock()
			progresso(pct, "Lendo fontes em paralelo…", snap)
		}(i, r)
	}
	wg.Wait()
	out := []v16Fonte{}
	for _, f := range fontes {
		if f.URL != "" {
			out = append(out, f)
		}
	}
	return out, notas, pesquisadores
}
