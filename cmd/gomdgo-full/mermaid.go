//go:build !nomermaid

// Diagramy: blok kodu "mermaid" → gomermaidgo → SVG. Znacznik nomermaid usuwa ten plik.
package main

import (
	"github.com/polestorm/gomdgo/internal/cli"
	gomdgo "github.com/polestorm/gomdgo/markdown"
	"github.com/polestorm/gomermaidgo/markdown"
	"github.com/polestorm/gomermaidgo/mermaid"
)

func init() {
	addDiagrams = func(o *cli.Options) {
		o.CodeBlocks["mermaid"] = diagram
		o.Head += markdown.CSS
	}
}

// diagram zwraca SVG w <figure class="diagram">; błąd diagramu przerywa polecenie z wierszem bloku.
func diagram(b gomdgo.CodeBlock) ([]byte, error) {
	svg, err := mermaid.Render(string(b.Code))
	if err != nil {
		return nil, err
	}
	out := append([]byte("<figure class=\"diagram\">\n"), svg...)
	if n := len(out); n > 0 && out[n-1] != '\n' {
		out = append(out, '\n')
	}
	return append(out, "</figure>\n"...), nil
}
