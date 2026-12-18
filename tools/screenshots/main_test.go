package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestImagesAreUpToDate fails when the committed images no longer match the
// programs, the language or its messages. Fix it with:
//
//	go run ./tools/screenshots
func TestImagesAreUpToDate(t *testing.T) {
	files, err := generate(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range files {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if strings.ReplaceAll(string(got), "\r\n", "\n") != want {
			t.Errorf("%s is out of date: run `go run ./tools/screenshots` from the repository root", filepath.ToSlash(path))
		}
	}
}

func TestSessionShowsAnswersAfterPrompts(t *testing.T) {
	src := "n Texto;\nMensaje.Texto(\"¿Nombre?\");\nn = Captura.Texto();\nMensaje.Texto(\"Hola \", n);"
	got, err := session(src, []string{"Ana"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"¿Nombre?", "> Ana", "Hola Ana"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("session = %q, want %q", got, want)
	}
}

func TestHighlightKeepsSpacing(t *testing.T) {
	got := highlight(`x  =  "a, b";`, 1)
	want := `<tspan fill="#d0b4ff">x</tspan>  <tspan fill="#9399b2">=</tspan>  <tspan fill="#a6e3a1">&#34;a, b&#34;</tspan><tspan fill="#9399b2">;</tspan>`
	if got != want {
		t.Errorf("highlight:\n got: %s\nwant: %s", got, want)
	}
}
