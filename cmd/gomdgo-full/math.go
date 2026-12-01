//go:build !nomath

// Wzory: $…$, $$…$$ i blok "math" → gomathgo → MathML Core. Znacznik nomath usuwa ten plik; wtedy dolar jest
// zwykłym znakiem, a blok "math" zwykłym blokiem kodu.
package main

import (
	"github.com/polestorm/gomathgo/formula"
	"github.com/polestorm/gomdgo/internal/cli"
	gomdgo "github.com/polestorm/gomdgo/markdown"
)

func init() {
	addMath = func(o *cli.Options) { o.Math = mathML }
}

// mathML zwraca element <math>; wzór spoza obsługiwanego podzbioru przerywa polecenie z wierszem i kolumną
// wzoru, tak jak błędny diagram (ADR 0020).
func mathML(m gomdgo.Math) ([]byte, error) {
	return formula.MathML(m.Source, formula.Options{Display: m.Display})
}
