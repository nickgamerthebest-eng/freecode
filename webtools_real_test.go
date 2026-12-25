package main

import (
	"os"
	"strings"
	"testing"
)

// Teste real opcional: FREECODE_REAL_WEB=1 go test -run TestWebReal .
func TestWebReal(t *testing.T) {
	if os.Getenv("FREECODE_REAL_WEB") != "1" {
		t.Skip("defina FREECODE_REAL_WEB=1")
	}
	out := webSearch("golang")
	t.Log(out)
	if !strings.Contains(out, "http") {
		t.Fatalf("busca real sem links: %s", out)
	}
	page := webFetch("https://example.com")
	if !strings.Contains(page, "Example Domain") {
		t.Fatalf("fetch real falhou: %s", page[:200])
	}
	if blocked := webFetch("http://127.0.0.1:18099/"); !strings.Contains(blocked, "bloqueada") {
		t.Fatalf("fetch local não bloqueado: %s", blocked)
	}
}
