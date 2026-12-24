//go:build !nohighlight

// Kolorowanie składni: bloki kodu w językach znanych gohighlightgo. Znacznik nohighlight usuwa ten plik.
package main

import (
	"html"

	"github.com/polestorm/gohighlightgo/highlight"
	"github.com/polestorm/gomdgo/internal/cli"
	gomdgo "github.com/polestorm/gomdgo/markdown"
)

func init() {
	addHighlighting = func(o *cli.Options) {
		// Język, który ma już funkcję (np. "mermaid" od diagramów), zostaje przy niej.
		for _, name := range highlight.Languages() {
			if o.CodeBlocks[name] == nil {
				o.CodeBlocks[name] = highlighted
			}
		}
		// Motyw "auto" idzie za jasnym albo ciemnym wyglądem systemu; na papierze zawsze jasny.
		o.Head += themeCSS("auto") + "@media print{\n" + themeCSS("light") + "}\n"
	}
}

// themeCSS zwraca arkusz motywu; nazwy są stałe w tym pliku, więc nieznana nazwa to błąd programu.
func themeCSS(name string) string {
	css, ok := highlight.ThemeCSS(name)
	if !ok {
		panic("gohighlightgo: unknown theme " + name)
	}
	return css
}

// highlighted zapisuje blok jak gomdgo (<pre><code class="language-…">), z klasą hl, do której odnosi się motyw.
func highlighted(b gomdgo.CodeBlock) ([]byte, error) {
	code, ok := highlight.HTML(b.Lang, b.Code)
	if !ok {
		// funkcja jest zapisana tylko dla języków z highlight.Languages(), ale gdyby biblioteka przestała
		// znać język, blok zostaje bez kolorów zamiast stracić treść
		code = []byte(html.EscapeString(string(b.Code)))
	}
	out := []byte(`<pre class="hl"><code class="language-` + html.EscapeString(b.Lang) + `">`)
	out = append(out, code...)
	return append(out, "</code></pre>\n"...), nil
}
