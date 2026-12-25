package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

/* Contador de uso: tokens do provedor quando ele informa; estimativa
   marcada como estimativa quando não. Grátis = R$ 0,00. */

type usageStats struct {
	Date             string `json:"date"`
	FreeToday        int    `json:"freeToday"` // respostas do modelo grátis sem chave hoje
	TotalRequests    int    `json:"totalRequests"`
	PromptTokens     int    `json:"promptTokens"`
	CompletionTokens int    `json:"completionTokens"`
	Estimated        int    `json:"estimated"` // quantas respostas foram estimativa
}

var usageMu sync.Mutex

func usagePath() string { return filepath.Join(homeDir(), "usage.json") }

func loadUsage() usageStats {
	var u usageStats
	data, err := os.ReadFile(usagePath())
	if err == nil {
		_ = json.Unmarshal(data, &u)
	}
	today := time.Now().Format("2006-01-02")
	if u.Date != today {
		u.Date = today
		u.FreeToday = 0
	}
	return u
}

type UsageInfo struct {
	PromptTokens     int    `json:"promptTokens"`
	CompletionTokens int    `json:"completionTokens"`
	Estimated        bool   `json:"estimated"`
	Provider         string `json:"provider,omitempty"`
	Model            string `json:"model,omitempty"`
}

func estimateTokens(text string) int {
	n := len([]rune(text)) / 4
	if n < 1 && text != "" {
		n = 1
	}
	return n
}

// recordUsage grava e devolve o resumo atualizado.
func recordUsage(providerID string, u UsageInfo) map[string]any {
	usageMu.Lock()
	defer usageMu.Unlock()
	stats := loadUsage()
	stats.TotalRequests++
	stats.PromptTokens += u.PromptTokens
	stats.CompletionTokens += u.CompletionTokens
	if u.Estimated {
		stats.Estimated++
	}
	if providerID == "pollinations" {
		stats.FreeToday++
	}
	_ = os.MkdirAll(homeDir(), 0o700)
	data, _ := json.MarshalIndent(stats, "", "  ")
	_ = os.WriteFile(usagePath(), data, 0o600)
	return usageSummaryLocked(stats)
}

func usageSummary() map[string]any {
	usageMu.Lock()
	defer usageMu.Unlock()
	return usageSummaryLocked(loadUsage())
}

func usageSummaryLocked(u usageStats) map[string]any {
	const freeLimit = 100 // limite publicado do Pollinations anônimo/dia
	restantes := freeLimit - u.FreeToday
	if restantes < 0 {
		restantes = 0
	}
	return map[string]any{
		"date": u.Date, "freeToday": u.FreeToday, "freeLimit": freeLimit,
		"freeRemaining": restantes, "totalRequests": u.TotalRequests,
		"promptTokens": u.PromptTokens, "completionTokens": u.CompletionTokens,
		"totalTokens": u.PromptTokens + u.CompletionTokens,
		"estimated":   u.Estimated, "costBRL": "R$ 0,00",
	}
}

func usageText() string {
	u := usageSummary()
	return fmt.Sprintf("Uso: %d respostas no total · %d tokens (%d entrada + %d saída%s) · custo R$ 0,00 (modelos grátis) · modelo grátis sem chave hoje: %d/%d (restam ~%d).",
		u["totalRequests"], u["totalTokens"], u["promptTokens"], u["completionTokens"],
		map[bool]string{true: ", parte estimada", false: ""}[u["estimated"].(int) > 0],
		u["freeToday"], u["freeLimit"], u["freeRemaining"])
}
