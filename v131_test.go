package main

import (
	"strings"
	"testing"
)

// v1.3.1: camada de animações presente, ligada no index e respeitando
// o interruptor (body.no-anim) e prefers-reduced-motion.
func TestV131Animacoes(t *testing.T) {
	if Version != "v1.7.2-beta" {
		t.Fatalf("versão deveria ser v1.7.2-beta, veio %s", Version)
	}
	css, err := webFS.ReadFile("web/v131.css")
	if err != nil {
		t.Fatalf("v131.css não embutido: %v", err)
	}
	js, err := webFS.ReadFile("web/v131.js")
	if err != nil {
		t.Fatalf("v131.js não embutido: %v", err)
	}
	idx, err := webFS.ReadFile("web/index.html")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"v131.css", "v131.js"} {
		if !strings.Contains(string(idx), want) {
			t.Fatalf("index.html não carrega %s", want)
		}
	}
	for _, want := range []string{
		"fc131ViewIn", "fc131CardIn", "fc131-nav-pill", "fc131SendPulse",
		"fc131DotWave", "fc131LogoBreathe", "fc131ToastIn", "fc131Shine",
		"body.no-anim", "prefers-reduced-motion",
	} {
		if !strings.Contains(string(css), want) {
			t.Fatalf("v131.css sem %s", want)
		}
	}
	for _, want := range []string{
		"fcV131", "movePill", "stagger", "countUps", "fc131-ready",
		"fc131-ripple", "no-anim", "prefers-reduced-motion",
	} {
		if !strings.Contains(string(js), want) {
			t.Fatalf("v131.js sem %s", want)
		}
	}
	// pontinhos continuam pontinhos: nada de animal na camada nova
	for _, banned := range []string{"cachorro", "patinha", "dog"} {
		if strings.Contains(strings.ToLower(string(css)+string(js)), banned) {
			t.Fatalf("v131 não deveria mencionar %s", banned)
		}
	}
}
