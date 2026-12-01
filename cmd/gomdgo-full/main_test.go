package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/polestorm/gomdgo/internal/cli"
)

// run puszcza polecenie z ustawieniami złożonymi z wkompilowanych dodatków.
func run(t *testing.T, args []string, src string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = cli.Run(args, strings.NewReader(src), &o, &e, options())
	return code, o.String(), e.String()
}

// TestBuildTags sprawdza, że każdy dodatek jest obecny dokładnie wtedy, gdy jego plik został wkompilowany,
// i że bez dodatku dokument przechodzi jak w gomdgo: blok zostaje blokiem kodu, dolar zwykłym znakiem.
// Puszczany w CI z każdym znacznikiem z osobna i ze wszystkimi naraz.
func TestBuildTags(t *testing.T) {
	src := "```mermaid\nflowchart LR\n  A --> B\n```\n\n```go\nx := 1\n```\n\n$x^2$\n"
	code, out, errOut := run(t, nil, src)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut)
	}
	checks := []struct {
		on            bool
		with, without string
	}{
		{addDiagrams != nil, "<figure class=\"diagram\">", "<code class=\"language-mermaid\">"},
		{addHighlighting != nil, "<pre class=\"hl\"><code class=\"language-go\">", "<pre><code class=\"language-go\">x := 1\n"},
		{addMath != nil, "<math ", "<p>$x^2$</p>"},
	}
	for _, c := range checks {
		want, unwanted := c.with, c.without
		if !c.on {
			want, unwanted = c.without, c.with
		}
		if !strings.Contains(out, want) || strings.Contains(out, unwanted) {
			t.Errorf("want %q and not %q in:\n%s", want, unwanted, out)
		}
	}
	_, standalone, _ := run(t, []string{"-standalone"}, "x\n")
	if hasStyle := strings.Contains(standalone, "<style>"); hasStyle != (addDiagrams != nil || addHighlighting != nil) {
		t.Errorf("<style> present: %v, diagrams %v, highlighting %v", hasStyle, addDiagrams != nil, addHighlighting != nil)
	}
}

// TestRawHTML sprawdza, że dodatki nie zmieniają polityki bezpieczeństwa: surowy HTML dokumentu zostaje tekstem.
func TestRawHTML(t *testing.T) {
	_, out, _ := run(t, nil, "<script>x</script>\n\n$<script>$\n")
	if strings.Contains(out, "<script>") {
		t.Errorf("raw <script> in the output:\n%s", out)
	}
}
