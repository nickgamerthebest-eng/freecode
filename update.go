package main

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

/* Atualização: mecanismo pronto e honesto. Sem fonte configurada (ainda
   não há releases públicas), ele diz isso em vez de fingir. A fonte é um
   JSON {"version":"v0.5.0-beta","url":"https://...","notes":"..."} em
   Configurações → Sobre. Nunca baixa/instala sozinho sem o dono clicar. */

func versionParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	v = strings.SplitN(v, "-", 2)[0]
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

func versionNewer(latest, current string) bool {
	a, b := versionParts(latest), versionParts(current)
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			return x > y
		}
	}
	// mesma base: release sem "-beta" é mais nova que beta
	return strings.Contains(current, "-") && !strings.Contains(latest, "-")
}

func checkUpdate(cfg *Config) map[string]any {
	res := map[string]any{"current": Version, "configured": cfg.UpdateURL != ""}
	if cfg.UpdateURL == "" {
		res["message"] = "Nenhuma fonte de atualização configurada ainda (não há releases públicas). Quando houver, cole o endereço aqui e o FreeCode avisa quando sair versão nova."
		return res
	}
	if !strings.HasPrefix(cfg.UpdateURL, "http://") && !strings.HasPrefix(cfg.UpdateURL, "https://") {
		res["message"] = "Endereço de atualização inválido (precisa começar com http:// ou https://)."
		return res
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", cfg.UpdateURL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		res["message"] = "Não consegui verificar agora (rede). Tente de novo depois."
		return res
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
	var info struct {
		Version string `json:"version"`
		URL     string `json:"url"`
		Notes   string `json:"notes"`
	}
	if json.Unmarshal(body, &info) != nil || info.Version == "" {
		res["message"] = "A fonte respondeu num formato inesperado."
		return res
	}
	res["latest"] = info.Version
	res["url"] = info.URL
	res["notes"] = info.Notes
	res["updateAvailable"] = versionNewer(info.Version, Version)
	if res["updateAvailable"] == true {
		res["message"] = "Tem versão nova: " + info.Version + " (você está na " + Version + ")."
	} else {
		res["message"] = "Você já está na versão mais nova (" + Version + ")."
	}
	return res
}
