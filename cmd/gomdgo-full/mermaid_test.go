//go:build !nomermaid

package main

import (
	"strings"
	"testing"
)

// TestDiagram sprawdza, że blok mermaid wychodzi jako SVG w <figure class="diagram">, a przy -standalone
// arkusz stylów diagramów trafia do <head>.
func TestDiagram(t *testing.T) {
	code, out, errOut := run(t, []string{"-standalone"}, "# T\n\n```mermaid\nflowchart LR\n  A[Start] --> B[End]\n```\n")
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{"<figure class=\"diagram\">\n<svg ", "</svg>\n</figure>\n", "figure.diagram{"} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "language-mermaid") || strings.Contains(out, "class=\"hl\"") {
		t.Errorf("mermaid block was not drawn:\n%s", out)
	}
}

// TestDiagramError sprawdza, że błąd w diagramie kończy polecenie kodem 1 i wskazuje wiersz dokumentu.
func TestDiagramError(t *testing.T) {
	code, out, errOut := run(t, nil, "text\n\n```mermaid\nnonsense here\n```\n")
	if code != 1 || out != "" || !strings.Contains(errOut, "gomdgo-full: ") || !strings.Contains(errOut, "line 3") {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, out, errOut)
	}
}
