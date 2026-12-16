package markdown

import "testing"

// REQ: INL-003
func TestCodeSpansBeyondSpec(t *testing.T) {
	cases := []struct{ in, want string }{
		// seria bez pary, potem kod z wewnętrznym ` i kod pojedynczy (zgłoszenie z fuzzingu w gosformgo)
		{"```a ``b`c`` `d`", "<p>```a <code>b`c</code> <code>d</code></p>\n"},
		{"```0``0`0``0`0`", "<p>```0<code>0`0</code>0<code>0</code></p>\n"},
		{"```a ``b`` `c`", "<p>```a <code>b</code> <code>c</code></p>\n"},
		{"``a ```b`` c` `d`", "<p><code>a ```b</code> c<code> </code>d`</p>\n"},
	}
	for _, c := range cases {
		if got := string(Render([]byte(c.in))); got != c.want {
			t.Errorf("%q:\ngot  %q\nwant %q", c.in, got, c.want)
		}
	}
}

// checkLookahead przechodzi tekst tak jak parser (od lewej do prawej, za znalezionym zamknięciem) i porównuje
// każde wyszukiwanie z zapamiętywaniem z tym samym wyszukiwaniem w świeżym parserze, bez pamięci.
func checkLookahead(t *testing.T, text []byte) {
	t.Helper()
	p := &inlineParser{text: text}
	for i := 0; i < len(text); {
		c := text[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c != '`' && c != '$' {
			i++
			continue
		}
		n := 1
		for i+n < len(text) && text[i+n] == c {
			n++
		}
		var got, want int
		switch {
		case c == '`':
			got, want = p.backtickCloser(i+n, n), (&inlineParser{text: text}).backtickCloser(i+n, n)
		case n <= 2:
			got, want = p.mathCloser(i+n, n), (&inlineParser{text: text}).mathCloser(i+n, n)
		default:
			i += n
			continue
		}
		if got != want {
			t.Fatalf("%q: closer for %q at %d: got %d, want %d", text, text[i:i+n], i, got, want)
		}
		if got < 0 {
			i += n
		} else {
			i = got + n
		}
	}
}

// Każdy tekst do zadanej długości z kilku alfabetów: dłuższe teksty z samych ` (błąd z 2026-12-16 wymagał
// czterech serii różnej długości, czyli ok. 15 znaków), krótsze z mieszanki znaków ważnych dla wzorów.
// REQ: INL-003 EXT-008 DET-003
func TestLookaheadMemo(t *testing.T) {
	for _, c := range []struct {
		alphabet string
		maxLen   int
	}{{"`a", 17}, {"$a \\1", 9}, {"`$a \\", 8}} {
		text := make([]byte, 0, c.maxLen)
		var walk func()
		walk = func() {
			checkLookahead(t, text)
			if len(text) == c.maxLen {
				return
			}
			for k := 0; k < len(c.alphabet); k++ {
				text = append(text, c.alphabet[k])
				walk()
				text = text[:len(text)-1]
			}
		}
		walk()
	}
}

// REQ: INL-003 EXT-008 DET-003
func FuzzLookaheadMemo(f *testing.F) {
	f.Add([]byte("```a ``b`c`` `d`"))
	f.Add([]byte("$a $$b$$ \\$c$ $1"))
	f.Fuzz(func(t *testing.T, text []byte) {
		checkLookahead(t, text)
	})
}
