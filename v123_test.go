package main

import (
	"strings"
	"testing"
)

// v1.3.0: spec com menos de 6 seções avisa quais faltam; completa não avisa.
func TestSpecWarningV123(t *testing.T) {
	if Version != "v1.7.1-beta" {
		t.Fatalf("versão deveria ser v1.7.1-beta, veio %s", Version)
	}
	partial := specDoc{Exists: true, Sections: []specSection{
		{Title: "Objetivo"}, {Title: "Arquivos"}, {Title: "Passos"}, {Title: "Riscos"},
	}}
	w := specWarning(partial)
	if !strings.Contains(w, "4 de 6") || !strings.Contains(w, "Telas e funcionalidades") ||
		!strings.Contains(w, "Critérios de pronto") {
		t.Fatalf("aviso de spec incompleta errado: %q", w)
	}
	full := specDoc{Exists: true}
	for _, title := range specSectionTitles {
		full.Sections = append(full.Sections, specSection{Title: title})
	}
	if specWarning(full) != "" {
		t.Fatalf("spec completa não deveria avisar: %q", specWarning(full))
	}
	if specWarning(specDoc{}) != "" {
		t.Fatal("sem spec não deveria avisar")
	}
}
