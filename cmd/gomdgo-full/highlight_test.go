//go:build !nohighlight

package main

import (
	"strings"
	"testing"
)

// TestHighlight sprawdza, że znany język dostaje znaczniki <span class="hl-…">, nieznany zostaje zwykłym blokiem
// kodu, a przy -standalone motyw (jasny i ciemny, na papierze jasny) trafia do <head>.
func TestHighlight(t *testing.T) {
	code, out, errOut := run(t, []string{"-standalone"}, "```go\nfunc f() {}\n```\n\n```nosuchlang\nx <y>\n```\n")
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{
		"<pre class=\"hl\"><code class=\"language-go\"><span class=\"hl-",
		"<pre><code class=\"language-nosuchlang\">x &lt;y&gt;\n</code></pre>",
		"@media print{",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}
