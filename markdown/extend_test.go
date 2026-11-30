package markdown

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// REQ: EXT-001
func TestCodeBlockRendererInput(t *testing.T) {
	var seen []CodeBlock
	conv := New(Config{CodeBlocks: map[string]CodeBlockFunc{
		"mermaid": func(b CodeBlock) ([]byte, error) {
			seen = append(seen, b)
			if len(b.Code) > 0 {
				b.Code[0] = '!' // funkcja dostaje kopię, więc dokumentu to nie zmienia
			}
			return []byte("<svg></svg>"), nil
		},
	}})
	doc := conv.Parse([]byte("```mermaid tytuł=\"A&amp;B\"\ngraf TD\n  A-->B\n```\n\n> - ~~~mermaid\n>   C\n\n```mermaid\n```\n"))
	for i := 0; i < 2; i++ {
		if _, err := doc.HTML(); err != nil {
			t.Fatal(err)
		}
	}
	want := []CodeBlock{
		{Lang: "mermaid", Info: "mermaid tytuł=\"A&B\"", Code: []byte("graf TD\n  A-->B\n"), Line: 1},
		{Lang: "mermaid", Info: "mermaid", Code: []byte("C\n"), Line: 6},
		{Lang: "mermaid", Info: "mermaid", Code: nil, Line: 9},
	}
	if len(seen) != 2*len(want) {
		t.Fatalf("got %d calls, want %d", len(seen), 2*len(want))
	}
	for i, got := range seen[len(want):] { // drugi przebieg: treść musi być nietknięta przez pierwszy
		w := want[i]
		code := append([]byte(nil), got.Code...)
		if len(code) > 0 {
			code[0] = w.Code[0]
		}
		if got.Lang != w.Lang || got.Info != w.Info || got.Line != w.Line || !bytes.Equal(code, w.Code) || (len(got.Code) > 0 && got.Code[0] != '!') {
			t.Errorf("call %d: got %+v (code %q), want %+v (code %q)", i, got, got.Code, w, w.Code)
		}
	}
}

// REQ: EXT-001 EXT-004
func TestCodeBlockRendererOutput(t *testing.T) {
	calls := 0
	registry := map[string]CodeBlockFunc{
		"d": func(b CodeBlock) ([]byte, error) {
			calls++
			return []byte(fmt.Sprintf("<figure data-line=\"%d\">%s</figure>", b.Line, bytes.TrimSpace(b.Code))), nil
		},
	}
	conv := New(Config{CodeBlocks: registry})
	delete(registry, "d") // rejestr jest kopiowany
	cases := [][2]string{
		{"```d\nA\n```", "<figure data-line=\"1\">A</figure>\n"},
		{"a\n```d\nA\n```\nb", "<p>a</p>\n<figure data-line=\"2\">A</figure>\n<p>b</p>\n"},
		{"- x\n  ```d\n  A\n  ```\n- y", "<ul>\n<li>x\n<figure data-line=\"2\">A</figure>\n</li>\n<li>y</li>\n</ul>\n"},
		{"> ~~~d opis\n> A", "<blockquote>\n<figure data-line=\"1\">A</figure>\n</blockquote>\n"},
		{"    d\n\n```D\nA\n```\n\n```dd\nA\n```", "<pre><code>d\n</code></pre>\n<figure data-line=\"3\">A</figure>\n<pre><code class=\"language-dd\">A\n</code></pre>\n"},
		{"``` &#100; opis\nB\n```", "<figure data-line=\"1\">B</figure>\n"},
	}
	checkCases(t, conv, cases)
	doc := conv.Parse([]byte("```d\nA\n```"))
	before := calls
	first, _ := doc.HTML()
	second, _ := doc.HTML()
	if !bytes.Equal(first, second) || calls != before+2 {
		t.Errorf("repeated rendering: %q, %q, %d calls", first, second, calls-before)
	}
	if got := string(Render([]byte("```d\nA\n```"))); got != "<pre><code class=\"language-d\">A\n</code></pre>\n" {
		t.Errorf("without a renderer: %q", got)
	}
}

// REQ: EXT-001
func TestCodeBlockLanguageCase(t *testing.T) {
	var langs []string
	record := func(tag string) CodeBlockFunc {
		return func(b CodeBlock) ([]byte, error) {
			langs = append(langs, tag+":"+b.Lang)
			return []byte("<" + tag + ">"), nil
		}
	}
	src := []byte("```Go\nA\n```\n\n```GO\nB\n```\n\n```go\nC\n```\n\n```ŻÓŁW\nD\n```\n")
	// Klucze różniące się tylko wielkością liter: wygrywa pierwszy w porządku bajtowym („Go” < „go”), niezależnie
	// od kolejności przechodzenia mapy; sprawdzamy wiele konwerterów.
	for i := 0; i < 20; i++ {
		langs = langs[:0]
		conv := New(Config{CodeBlocks: map[string]CodeBlockFunc{"go": record("lower"), "Go": record("upper"), "żółw": record("turtle")}})
		out, err := conv.Parse(src).HTML()
		if err != nil {
			t.Fatal(err)
		}
		want := "<upper>\n<upper>\n<upper>\n<turtle>\n"
		if string(out) != want || strings.Join(langs, " ") != "upper:Go upper:GO upper:go turtle:ŻÓŁW" {
			t.Fatalf("got %q, calls %v", out, langs)
		}
	}
}

// REQ: EXT-002
func TestReferences(t *testing.T) {
	var seen []Reference
	conv := New(Config{References: func(r Reference) (ReferenceLink, error) {
		seen = append(seen, r)
		switch {
		case strings.HasPrefix(r.Target, "NC-"):
			return ReferenceLink{Href: "/nc/" + r.Target, Title: "Niezgodność \"" + r.Target + "\""}, nil
		case r.Target == "tekst":
			return ReferenceLink{Href: "/ścieżka?a=1&b=2", Text: "<b>Zażółć</b> & gęślą"}, nil
		case r.Target == "js":
			return ReferenceLink{Href: "javascript:alert(1)", Text: "klik"}, nil
		case r.Target == "tel":
			return ReferenceLink{Href: "tel:+48123"}, nil
		}
		return ReferenceLink{}, nil
	}})
	checkCases(t, conv, [][2]string{
		{"Patrz [[NC-2026-017]].", "<p>Patrz <a href=\"/nc/NC-2026-017\" title=\"Niezgodność &quot;NC-2026-017&quot;\">NC-2026-017</a>.</p>\n"},
		{"[[ tekst ]] i [[js]] i [[tel]]", "<p><a href=\"/%C5%9Bcie%C5%BCka?a=1&amp;b=2\">&lt;b&gt;Zażółć&lt;/b&gt; &amp; gęślą</a> i klik i <a href=\"tel:+48123\">tel</a></p>\n"},
		{"[[nieznane]] [[<x>]]", "<p>nieznane &lt;x&gt;</p>\n"},
		{"[[]] [[ ]] [[a\nb]] [[a]b]] [[a[b]] [a] `[[NC-1]]`", "<p>[[]] [[ ]] [[a\nb]] [[a]b]] [[a[b]] [a] <code>[[NC-1]]</code></p>\n"},
		{"*[[NC-1]]* ~~[[NC-2]]~~ # nie nagłówek", "<p><em><a href=\"/nc/NC-1\" title=\"Niezgodność &quot;NC-1&quot;\">NC-1</a></em> <del><a href=\"/nc/NC-2\" title=\"Niezgodność &quot;NC-2&quot;\">NC-2</a></del> # nie nagłówek</p>\n"},
		{"| a |\n|---|\n| [[NC-3]] |", table("<th>a</th>\n", "<td><a href=\"/nc/NC-3\" title=\"Niezgodność &quot;NC-3&quot;\">NC-3</a></td>\n")},
		{"[[NC-4]](/x) [a [[NC-5]] b](/y)", "<p><a href=\"/nc/NC-4\" title=\"Niezgodność &quot;NC-4&quot;\">NC-4</a>(/x) <a href=\"/y\">a <a href=\"/nc/NC-5\" title=\"Niezgodność &quot;NC-5&quot;\">NC-5</a> b</a></p>\n"},
	})
	seen = nil
	if _, err := conv.Render([]byte("a\n\n> x [[NC-9]]\n")); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0] != (Reference{Target: "NC-9", Line: 3, Column: 5}) {
		t.Errorf("reference passed to the resolver: %+v", seen)
	}
	// Bez funkcji zapis [[cel]] jest zwykłym tekstem CommonMark, a z etykietą także odsyłaczem.
	if got := string(Render([]byte("[[NC-1]]\n\n[nc-1]: /u"))); got != "<p>[<a href=\"/u\">NC-1</a>]</p>\n" {
		t.Errorf("without a resolver: %q", got)
	}
	// Opis nagłówka i obrazu zawiera cel odwołania.
	ids := New(Config{HeadingIDs: true, References: func(Reference) (ReferenceLink, error) { return ReferenceLink{}, nil }})
	if got, _ := ids.Render([]byte("# Raport [[NC-1]]\n\n![a [[b]]](/i)")); string(got) != "<h1 id=\"raport-nc-1\">Raport NC-1</h1>\n<p><img src=\"/i\" alt=\"a b\" /></p>\n" {
		t.Errorf("plain text of references: %q", got)
	}
}

// REQ: EXT-003
func TestExtensionErrors(t *testing.T) {
	boom := errors.New("boom")
	var calls []string
	conv := New(Config{
		CodeBlocks: map[string]CodeBlockFunc{"d": func(b CodeBlock) ([]byte, error) {
			calls = append(calls, "code:"+strings.TrimSpace(string(b.Code)))
			if bytes.Contains(b.Code, []byte("zły")) {
				return []byte("częściowy wynik"), boom
			}
			return []byte("ok"), nil
		}},
		References: func(r Reference) (ReferenceLink, error) {
			calls = append(calls, "ref:"+r.Target)
			if r.Target == "zły" {
				return ReferenceLink{Href: "/x"}, boom
			}
			return ReferenceLink{}, nil
		},
	})
	out, err := conv.Render([]byte("[[a]]\n\n```d\ndobry\n```\n\n> ```d\n> zły\n> ```\n\n[[b]]\n\n```d\npóźniej\n```\n"))
	var e *Error
	if out != nil || !errors.As(err, &e) || !errors.Is(err, boom) {
		t.Fatalf("got output %q and error %v", out, err)
	}
	if e.Code != ErrCodeBlock || e.Line != 7 || e.Column != 3 || e.Detail != "d" {
		t.Errorf("error fields: %+v", e)
	}
	if want := `gomdgo: line 7, column 3: code block renderer for language "d" failed: boom`; err.Error() != want {
		t.Errorf("message: got %q, want %q", err.Error(), want)
	}
	if got := strings.Join(calls, " "); got != "ref:a code:dobry code:zły" {
		t.Errorf("calls: %s", got)
	}

	out, err = conv.Render([]byte("tekst\n*x [[zły]]* [[c]]\n"))
	if out != nil || !errors.As(err, &e) || e.Code != ErrReference || e.Line != 2 || e.Column != 4 || e.Detail != "zły" {
		t.Errorf("reference error: output %q, error %+v", out, err)
	}
	if want := `gomdgo: line 2, column 4: resolver for reference "zły" failed: boom`; err.Error() != want {
		t.Errorf("message: got %q, want %q", err.Error(), want)
	}
	if out, err := conv.Render([]byte("[[a]]\n\n```d\ndobry\n```")); err != nil || string(out) != "<p>a</p>\nok\n" {
		t.Errorf("after an error the converter still works: %q, %v", out, err)
	}
}

// mathConverter zapisuje wzór w postaci widocznej w teście: [treść] w wierszu, [[treść]] wystawiony.
func mathConverter(seen *[]Math) *Converter {
	return New(Config{Math: func(m Math) ([]byte, error) {
		if seen != nil {
			*seen = append(*seen, m)
		}
		if m.Source == "zły" {
			return []byte("częściowy wynik"), errors.New("boom")
		}
		if m.Display {
			return []byte("<m>[[" + m.Source + "]]</m>"), nil
		}
		return []byte("<m>[" + m.Source + "]</m>"), nil
	}})
}

// REQ: EXT-008
func TestMath(t *testing.T) {
	conv := mathConverter(nil)
	checkCases(t, conv, [][2]string{
		// wzór w wierszu; treść nie jest Markdownem
		{"Pole $S = \\pi r^2$.", "<p>Pole <m>[S = \\pi r^2]</m>.</p>\n"},
		{"$a_1 * b_2 * c_3$ i $x_i$ oraz $y_i$", "<p><m>[a_1 * b_2 * c_3]</m> i <m>[x_i]</m> oraz <m>[y_i]</m></p>\n"},
		{"$a<b$ $\\&amp;$ $`$ $[x](y)$", "<p><m>[a<b]</m> <m>[\\&amp;]</m> <m>[`]</m> <m>[[x](y)]</m></p>\n"},
		{"*$a*b$* [$x]$](/u) **$a$**", "<p><em><m>[a*b]</m></em> <a href=\"/u\"><m>[x]]</m></a> <strong><m>[a]</m></strong></p>\n"},
		{"$a\nb$", "<p><m>[a\nb]</m></p>\n"},
		// kwoty zostają tekstem
		{"$5 i $10, US$5 oraz A$6", "<p>$5 i $10, US$5 oraz A$6</p>\n"},
		{"$ a b", "<p>$ a b</p>\n"},
		{"$a $ b", "<p>$a $ b</p>\n"},
		{"a $ b $ c", "<p>a $ b $ c</p>\n"},
		{"5$ i $", "<p>5$ i $</p>\n"},
		// reguły nie chronią przed wszystkim: dwie kwoty w układzie „$5 … 10$” to wzór, jak w pandoc
		{"od $5 do 10$ zł", "<p>od <m>[5 do 10]</m> zł</p>\n"},
		{"cena \\$5 i \\$6, a $x$", "<p>cena $5 i $6, a <m>[x]</m></p>\n"},
		{"$a\\$b$ $a\\\\$ $\\$$", "<p><m>[a\\$b]</m> <m>[a\\\\]</m> <m>[\\$]</m></p>\n"},
		{"$a $b$ c $d$1 $e$", "<p><m>[a $b]</m> c <m>[d$1 $e]</m></p>\n"},
		// kod ma pierwszeństwo, gdy zaczyna się wcześniej, i odwrotnie
		{"`$a$` $`a`$ `a $b` c$", "<p><code>$a$</code> <m>[`a`]</m> <code>a $b</code> c$</p>\n"},
		// wzór wystawiony
		{"$$\\frac{a}{b}$$", "<p><m>[[\\frac{a}{b}]]</m></p>\n"},
		{"Tekst $$ a $$ dalej", "<p>Tekst <m>[[a]]</m> dalej</p>\n"},
		{"$$\na\n= b\n$$", "<p><m>[[a\n= b]]</m></p>\n"},
		{"> $$\n> a\n> $$", "<blockquote>\n<p><m>[[a]]</m></p>\n</blockquote>\n"},
		{"$$ $$ i $$$$", "<p>$$ $$ i $$$$</p>\n"},
		{"$$$a$$$ i $$a$", "<p>$$$a$$$ i $$a$</p>\n"},
		{"$$a\\$$ b$$", "<p><m>[[a\\$$ b]]</m></p>\n"},
		{"$$a$$$ b$$", "<p><m>[[a$$$ b]]</m></p>\n"},
		{"$$a$b$$ $c$", "<p><m>[[a$b]]</m> <m>[c]</m></p>\n"},
		// tabela, nagłówek, lista
		{"| a |\n|---|\n| $x^2$ |", table("<th>a</th>\n", "<td><m>[x^2]</m></td>\n")},
		{"# Wzór $E=mc^2$\n\n- $a$", "<h1>Wzór <m>[E=mc^2]</m></h1>\n<ul>\n<li><m>[a]</m></li>\n</ul>\n"},
		// blok kodu math
		{"```math\n\\sum_i x_i\n```", "<m>[[\\sum_i x_i]]</m>\n"},
		{"a\n~~~Math opis\nx\n\ny\n~~~\nb", "<p>a</p>\n<m>[[x\n\ny]]</m>\n<p>b</p>\n"},
		{"    math\n\n```maths\nx\n```", "<pre><code>math\n</code></pre>\n<pre><code class=\"language-maths\">x\n</code></pre>\n"},
	})

	// Funkcja dostaje pozycję otwarcia i znacznik wzoru wystawionego.
	var seen []Math
	conv = mathConverter(&seen)
	if _, err := conv.Render([]byte("a\n\n> x $y$ $$ z $$\n\n```math\n w \n```\n")); err != nil {
		t.Fatal(err)
	}
	want := []Math{{"y", false, 3, 5}, {"z", true, 3, 9}, {"w", true, 5, 1}}
	if fmt.Sprint(seen) != fmt.Sprint(want) {
		t.Errorf("formulas passed to the function: %+v, want %+v", seen, want)
	}

	// Bez funkcji dolar jest zwykłym znakiem, a blok math zwykłym blokiem kodu.
	if got := string(Render([]byte("$a*1$ i $b*2$\n\n```math\nx\n```"))); got != "<p>$a<em>1$ i $b</em>2$</p>\n<pre><code class=\"language-math\">x\n</code></pre>\n" {
		t.Errorf("without a function: %q", got)
	}

	// Własna funkcja dla bloku math w CodeBlocks ma pierwszeństwo.
	both := New(Config{
		Math:       func(m Math) ([]byte, error) { return []byte("M"), nil },
		CodeBlocks: map[string]CodeBlockFunc{"MATH": func(CodeBlock) ([]byte, error) { return []byte("C"), nil }},
	})
	if got, _ := both.Render([]byte("$x$\n\n```math\ny\n```")); string(got) != "<p>M</p>\nC\n" {
		t.Errorf("math block with its own function: %q", got)
	}

	// Opis nagłówka i obrazu zawiera treść wzoru.
	ids := New(Config{HeadingIDs: true, Math: func(Math) ([]byte, error) { return []byte("M"), nil }})
	if got, _ := ids.Render([]byte("# Pole $r^2$\n\n![a $b$](/i)")); string(got) != "<h1 id=\"pole-r2\">Pole M</h1>\n<p><img src=\"/i\" alt=\"a b\" /></p>\n" {
		t.Errorf("plain text of formulas: %q", got)
	}

	// Drzewo: wzór jest węzłem z treścią i znacznikiem.
	var nodes []string
	conv.Parse([]byte("a $x$ $$y$$")).Walk(func(n Node, entering bool) bool {
		if entering && n.Kind() == KindMath {
			line, col := n.Position()
			nodes = append(nodes, fmt.Sprintf("%s %q %v %d:%d", n.Kind(), n.Text(), n.Display(), line, col))
		}
		return true
	})
	if got := strings.Join(nodes, "; "); got != `math "x" false 1:3; math "y" true 1:7` {
		t.Errorf("walk: %s", got)
	}
}

// REQ: EXT-003 EXT-008
func TestMathErrors(t *testing.T) {
	var seen []Math
	conv := mathConverter(&seen)
	out, err := conv.Render([]byte("$a$\n\n- x $zły$ $b$\n"))
	var e *Error
	if out != nil || !errors.As(err, &e) || e.Code != ErrMath || e.Line != 3 || e.Column != 5 || e.Detail != "zły" {
		t.Fatalf("output %q, error %+v", out, err)
	}
	if want := `gomdgo: line 3, column 5: math renderer for formula "zły" failed: boom`; err.Error() != want {
		t.Errorf("message: got %q, want %q", err.Error(), want)
	}
	if len(seen) != 2 {
		t.Errorf("calls after the error: %+v", seen)
	}
	_, err = conv.Render([]byte("```math\nzły\n```"))
	if !errors.As(err, &e) || e.Code != ErrMath || e.Line != 1 || e.Column != 1 {
		t.Errorf("math block error: %+v", err)
	}
	// Długi wzór jest w komunikacie skracany na granicy znaku.
	long := New(Config{Math: func(Math) ([]byte, error) { return nil, errors.New("boom") }})
	_, err = long.Render([]byte("$" + strings.Repeat("ż", 100) + "$"))
	if !errors.As(err, &e) || e.Detail != strings.Repeat("ż", 30)+"…" {
		t.Errorf("long formula in the error: %+v", err)
	}
}
