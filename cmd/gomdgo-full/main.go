// Polecenie gomdgo-full to polecenie gomdgo z trzema dodatkami, każdy we własnym pliku:
//
//   - diagramy: blok kodu o języku "mermaid" rysuje gomermaidgo (SVG w <figure class="diagram">), mermaid.go;
//   - kolorowanie składni: bloki kodu w językach znanych gohighlightgo, highlight.go;
//   - wzory: $…$, $$…$$ i blok "math" zamienia gomathgo na MathML, math.go.
//
// Wszystkie trzy są wkompilowane domyślnie. Znaczniki kompilacji nomermaid, nohighlight i nomath usuwają
// odpowiedni dodatek razem z jego biblioteką z binarki (ADR 0020):
//
//	go build .                          # wszystkie trzy
//	go build -tags nomath .             # bez wzorów
//	go build -tags "nomermaid nomath" . # tylko kolorowanie
//
// Użycie i flagi jak w gomdgo:
//
//	gomdgo-full [flagi] [plik.md]
package main

import (
	"os"

	"github.com/polestorm/gomdgo/internal/cli"
	gomdgo "github.com/polestorm/gomdgo/markdown"
)

// Dodatki ustawiają te funkcje w init() swojego pliku; plik usunięty znacznikiem zostawia nil.
var (
	addDiagrams     func(*cli.Options)
	addHighlighting func(*cli.Options)
	addMath         func(*cli.Options)
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, options()))
}

// options składa ustawienia z wkompilowanych dodatków. Kolejność jest stała: diagramy przed kolorowaniem,
// żeby blok "mermaid" był rysowany, a nie kolorowany, niezależnie od kolejności init().
func options() cli.Options {
	opts := cli.Options{Name: "gomdgo-full", CodeBlocks: map[string]gomdgo.CodeBlockFunc{}}
	for _, add := range []func(*cli.Options){addDiagrams, addHighlighting, addMath} {
		if add != nil {
			add(&opts)
		}
	}
	if opts.Head != "" {
		opts.Head = "<style>" + opts.Head + "</style>\n"
	}
	return opts
}
