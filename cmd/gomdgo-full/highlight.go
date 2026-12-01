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

func themeCSS(name string) string {
	css, _ := highlight.ThemeCSS(name)
	return css
}

// highlighted zapisuje blok jak gomdgo (<pre><code class="language-…">), z klasą hl, do której odnosi się motyw.
func highlighted(b gomdgo.CodeBlock) ([]byte, error) {
	code, _ := highlight.HTML(b.Lang, b.Code)
	out := []byte(`<pre class="hl"><code class="language-` + html.EscapeString(b.Lang) + `">`)
	out = append(out, code...)
	return append(out, "</code></pre>\n"...), nil
}
