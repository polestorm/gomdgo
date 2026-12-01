//go:build !nomath

package main

import (
	"strings"
	"testing"
)

// TestMath sprawdza wzór w wierszu, wzór wystawiony i blok math, a także to, że kwoty zostają tekstem.
func TestMath(t *testing.T) {
	src := "Pole $S = \\pi r^2$, od $5 do $10.\n\n$$\\frac{a}{b}$$\n\n```math\nE = mc^2\n```\n"
	code, out, errOut := run(t, nil, src)
	if code != 0 {
		t.Fatalf("exit code %d, stderr: %s", code, errOut)
	}
	for _, want := range []string{
		`display="inline"><mi>S</mi>`, `display="block"><mfrac>`, "<msup><mi>c</mi><mn>2</mn></msup>",
		"od $5 do $10.",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "language-math") {
		t.Errorf("math block was not converted:\n%s", out)
	}
}

// TestMathError sprawdza, że polecenie spoza podzbioru kończy polecenie kodem 1 z wierszem i kolumną wzoru
// oraz kodem błędu gomathgo.
func TestMathError(t *testing.T) {
	code, out, errOut := run(t, nil, "a\n\nb $\\foo{x}$\n")
	if code != 1 || out != "" || !strings.Contains(errOut, "line 3, column 3") || !strings.Contains(errOut, "unknown-command") {
		t.Errorf("exit code %d, stdout %q, stderr %q", code, out, errOut)
	}
}
