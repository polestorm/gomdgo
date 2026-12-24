package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/polestorm/gomdgo/internal/htmlnorm"
	"github.com/polestorm/gomdgo/internal/spectest"
	"github.com/polestorm/gomdgo/markdown"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

// FuzzDifferential porównuje wynik gomdgo z wynikiem goldmark (czarna skrzynka, docs/provenance.md) po
// normalizacji HTML. FuzzRender w bibliotece sprawdza tylko bezpieczeństwo i kodowanie wyniku; ten fuzzer szuka
// błędów poprawności, takich jak dwa zgłoszenia z gosformgo z 2026-12-16.
//
// Ustawienia po obu stronach są jak w tools/compare: surowy HTML przepuszczany, dowolne schematy adresów,
// wyrównanie kolumn w atrybucie align. Po naszej stronie SingleTilde i bez TagFilter, żeby różnice 6 i 3
// z docs/differences.md nie zasłaniały innych. Wejścia, w których różnica wynika z decyzji albo odstępstwa
// goldmark opisanego w docs/differences.md, pomija knownDifference; numery w komentarzach to wiersze tej tabeli.
//
// Różnica wyniku to porażka, więc fuzzer zatrzymuje się na pierwszej i minimalizuje wejście. Z ustawioną zmienną
// GOMDGO_DIFFLOG=<plik> różnice są tylko dopisywane do pliku, a przebieg trwa (rozpoznanie klas różnic).
func FuzzDifferential(f *testing.F) {
	for _, name := range []string{"commonmark-0.31.2.txt", "gfm-0.29.txt"} {
		examples, err := spectest.Load(filepath.Join("..", "..", "testdata", "spec", name))
		if err != nil {
			f.Fatal(err)
		}
		for _, e := range examples {
			f.Add([]byte(e.Markdown))
		}
	}
	corpus, _ := filepath.Glob(filepath.Join("..", "..", "testdata", "corpus", "*.md"))
	for _, path := range corpus {
		data, err := os.ReadFile(path)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(data)
	}

	ours := markdown.New(markdown.Config{RawHTML: markdown.RawHTMLPass, AnyScheme: true, SingleTilde: true, Disable: markdown.TagFilter})
	ref := goldmark.New(
		goldmark.WithExtensions(
			extension.NewTable(extension.WithTableCellAlignMethod(extension.TableCellAlignAttribute)),
			extension.Strikethrough, extension.Linkify, extension.TaskList),
		goldmark.WithRendererOptions(html.WithUnsafe()))
	logPath := os.Getenv("GOMDGO_DIFFLOG")
	var logMu sync.Mutex

	f.Fuzz(func(t *testing.T, src []byte) {
		if len(src) > 4096 || knownDifference(src) {
			return
		}
		rendered, err := ours.Render(src)
		if err != nil {
			return // błędy wejścia (np. limit zagnieżdżenia) sprawdza FuzzRender
		}
		// goldmark nie rozpoznaje niektórych konstrukcji zakończonych CRLF (np. pustej pozycji listy "*\r\n"),
		// choć rozpoznaje je z LF (różnica 14); dostaje więc wejście z LF, a gomdgo oryginał, co przy okazji
		// sprawdza, że gomdgo traktuje oba zakończenia tak samo.
		// Tak samo koniec źródła: goldmark kończy blok HTML na końcu wejścia bez znaku nowego wiersza, choć według
		// specyfikacji koniec źródła kończy wiersz (BLK-001).
		refSrc := bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
		if len(refSrc) > 0 && refSrc[len(refSrc)-1] != '\n' {
			refSrc = append(refSrc, '\n')
		}
		var buf bytes.Buffer
		if err := ref.Convert(refSrc, &buf); err != nil {
			return
		}
		a, b := normalize(string(rendered)), normalize(buf.String())
		if a == b {
			return
		}
		if logPath == "" {
			t.Fatalf("gomdgo and goldmark differ\n--- markdown\n%q\n--- gomdgo\n%s\n--- goldmark\n%s", src, a, b)
		}
		if len(src) > 64 {
			return // w rozpoznaniu wystarczą krótkie przykłady, a plik nie rośnie bez końca
		}
		logMu.Lock()
		defer logMu.Unlock()
		fh, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		defer fh.Close()
		fmt.Fprintf(fh, "=== %q\n--- gomdgo\n%s\n--- goldmark\n%s\n\n", src, a, b)
	})
}

// emptyCodeClass to klasa języka pustego bloku kodu: goldmark ją pomija, gdy blok nie ma treści (różnica 16).
var emptyCodeClass = regexp.MustCompile(`<code class="language-[^"]*"></code>`)

// tableNonInterrupt znajduje wiersz z samych "=", z "--" albo z samym znacznikiem listy (różnica 41).
var tableNonInterrupt = regexp.MustCompile(`(?m)^[ \t>]*(?:=+|--|[-*+]|[0-9]{1,9}[.)])[ \t]*$`)

// escapeAfterBackslashBreak znajduje "\" przed twardym złamaniem ze spacji i dalej kolejny "\" (różnica 42).
var escapeAfterBackslashBreak = regexp.MustCompile(`\\[ \t]{2,}\r?\n[\s\S]*\\`)

// pipeEscapeAtEnd znajduje "\|" na końcu wiersza, także przed końcowymi odstępami (różnica 27).
var pipeEscapeAtEnd = regexp.MustCompile(`\\\|[ \t]*(?:\r?\n|$)`)

// longLocalPart: ponad 64 znaki części lokalnej adresu e-mail przed "@" (różnica 50).
var longLocalPart = regexp.MustCompile(`[A-Za-z0-9._+-]{65}@`)

// escapedTrigger mówi, czy po rozwinięciu ucieczek znaków interpunkcji wejście ma więcej "www." albo "://" niż
// przed nim, np. "www\.a.com" (różnica 49).
func escapedTrigger(src []byte) bool {
	if bytes.IndexByte(src, '\\') < 0 {
		return false
	}
	plain := punctEscape.ReplaceAll(src, []byte("$1"))
	count := func(b []byte) int { return bytes.Count(b, []byte("www.")) + bytes.Count(b, []byte("://")) }
	return count(plain) > count(src)
}

var punctEscape = regexp.MustCompile("\\\\([!-/:-@\\[-`{-~])")

// fragmentDigits znajduje rozszerzony autolink, w którego części po "#" stoi kropka, małe litery i znak inny niż
// mała litera, np. cyfra, kropka albo wielka litera (różnica 30).
var fragmentDigits = regexp.MustCompile(`(?:www\.|://)[^\s<]*#[^\s<]*\.[a-z]+[^a-z\s<]`)

// longScheme znajduje "<" i schemat dłuższy niż 32 znaki (różnica 44).
var longScheme = regexp.MustCompile(`<[A-Za-z][-A-Za-z0-9+.]{32,}:`)

// blankRefLabel znajduje "][" i "]" z samymi odstępami i końcem wiersza pomiędzy (różnica 46).
var blankRefLabel = regexp.MustCompile(`\]\[[ \t]*\r?\n[ \t\r\n]*\]`)

// taskBreak znajduje znacznik zadania, po którym do końca wiersza są same odstępy albo "\\" (różnica 47).
var taskBreak = regexp.MustCompile(`\[[ \txX]\](?:[ \t]{2,}|[ \t]*\\)\r?\n`)

// quoteDelimiter znajduje wiersz cytatu, w którym zaraz po ">" stoi ogranicznik "*", "_" albo "~" (różnica 40).
var quoteDelimiter = regexp.MustCompile(`(?m)^ {0,3}(?:> ?)*>[*_~]`)

// normalize to htmlnorm.Normalize z usunięciem różnic, których nie da się rozpoznać po wejściu. Końcowe
// odstępy są pomijane: blok HTML na końcu wejścia bez znaku nowego wiersza goldmark kończy bez niego.
func normalize(s string) string {
	return strings.TrimRight(emptyCodeClass.ReplaceAllString(htmlnorm.Normalize(s), "<code></code>"), " \n")
}

// knownDifference mówi, czy wejście zawiera konstrukcję, przy której wyniki różnią się z powodu opisanego
// w docs/differences.md; takie wejścia fuzzer pomija. Filtry są celowo szerokie: pominięte wejście to tylko
// mniej pokrycia, a fałszywy alarm zatrzymuje kampanię.
func knownDifference(src []byte) bool {
	if !utf8.Valid(src) {
		return true // gomdgo zamienia błędne bajty na U+FFFD, goldmark je przepisuje (różnica 9)
	}
	at := bytes.IndexByte(src, '@') >= 0
	switch {
	case oddDomain(src):
		return true // domena autolinku spoza małych liter: goldmark stosuje własne reguły domen (różnica 22)
	case bytes.Contains(src, []byte("\\\\\\\n")) || bytes.Contains(src, []byte("\\\\\\\r")):
		return true // "\\\" przed końcem wiersza: znak "\" i twarde złamanie wiersza (różnica 32)
	case bytes.IndexByte(src, '|') >= 0 && tableNonInterrupt.Match(src):
		return true // po tabeli wiersz, który nie przerwałby akapitu ("=", pusta pozycja listy): u nas wiersz tabeli (różnica 41)
	case escapeAfterBackslashBreak.Match(src):
		return true // "\" i twarde złamanie, w następnym wierszu ucieczka: goldmark jej nie rozwija (różnica 42)
	case autolinkAfterBracket(src):
		return true // rozszerzony autolink po "[" w tym samym bloku: goldmark go nie rozpoznaje (różnica 45)
	case blankRefLabel.Match(src):
		return true // "[a][\n]": drugi nawias to tekst, nie etykieta ani "[]" (różnica 46)
	case taskBreak.Match(src):
		return true // znacznik zadania i twarde złamanie: u nas <br>, w goldmark spacja (różnica 47)
	case longLocalPart.Match(src):
		return true // część adresu e-mail przed "@" dłuższa niż 64 znaki: goldmark nie linkuje (różnica 50)
	case escapedTrigger(src):
		return true // znak ucieczki w "www." albo "://": u nas autolink po rozwinięciu ucieczki (różnica 49)
	case fragmentDigits.Match(src):
		return true // po "#" w autolinku ".litery" i cyfra albo kropka: goldmark tam kończy adres (różnica 30)
	case longScheme.Match(src):
		return true // schemat dłuższy niż 32 znaki nie tworzy autolinku (różnica 44)
	case quoteDelimiter.Match(src):
		return true // "*", "_" albo "~" tuż po ">": goldmark bierze ">" za znak przed ogranicznikiem (różnica 40)
	case nestedEmptyItem(src):
		return true // pusta pozycja listy zagnieżdżona w pozycji, po niej pusty wiersz (różnica 34)
	case emptyItemThenList(src):
		return true // lista zagnieżdżona w pozycji zaczętej pustym wierszem (różnica 34)
	case fenceInfoTab.Match(src):
		return true // tabulator w opisie bloku kodu kończy nazwę języka (różnica 36)
	case (bytes.Contains(src, []byte("<!")) || bytes.Contains(src, []byte("<?"))) && blankLine.Match(src):
		// pusty wiersz w niezamkniętym bloku HTML typu 2–5 nie rozdziela pozycji listy, więc lista zostaje
		// zwarta; goldmark robi ją luźną (różnica 39)
		return true
	case fenceInList(src) && blankLine.Match(src):
		return true // pusty wiersz w niezamkniętym bloku kodu z płotem w pozycji listy, jak wyżej (różnica 39)
	case longLabel(src):
		return true // etykieta dłuższa niż 999 znaków nie jest etykietą odnośnika (różnica 38)
	case multilineTitleIndent(src):
		return true // wcięty wiersz tytułu definicji: gomdgo zdejmuje wcięcie jak w akapicie (różnica 43)
	case titleLineAfterDefinition(src):
		return true // definicja z błędnym tytułem w następnym wierszu (różnica 13)
	case at && bytes.IndexByte(src, '[') >= 0:
		return true // adres e-mail po niezamkniętym "[": goldmark go nie rozpoznaje (różnica 25)
	case definitionInList(src):
		return true // definicja odnośnika w pozycji listy nie czyni listy luźną (różnica 33)
	case bytes.IndexByte(src, ';') >= 0 && (at || bytes.Contains(src, []byte("www.")) || bytes.Contains(src, []byte("://"))):
		return true // średnik na końcu autolinku, odcinany przez goldmark także bez encji przed nim (różnica 30)
	case bytes.IndexByte(src, '\\') >= 0 && autolinkDomain.Match(src):
		return true // znak ucieczki w pobliżu autolinku, np. www\.a.b, foo\+@a.b (różnica 12)
	case bytes.Contains(src, []byte("\\&")):
		return true // "\&" przed nazwą encji: goldmark rozwija encję w adresie (różnica 37)
	case bytes.ContainsAny(src, "\u0085\u2028\u2029"):
		return true // NEL, LS, PS: dla goldmark białe znaki, dla CommonMark 0.31.2 nie (różnica 17)
	case bytes.Contains(src, []byte("\\~")):
		return true // tylda po znaku ucieczki obok ogranicznika przekreślenia (różnica 31)
	case pipeEscapeAtEnd.Match(src):
		return true // "\|" na końcu wiersza tabeli to kreska w komórce, nie kreska końcowa (różnica 27)
	case bytes.Contains(src, []byte("\\\\|")):
		return true // "\\|": u nas ukośnik w komórce i kreska rozdzielająca, w goldmark kreska w komórce (różnica 27)
	case tableCellMismatch(src):
		return true // nagłówek i wiersz rozdzielający o różnej liczbie komórek (różnica 27)
	case bytes.Contains(src, []byte("<?>")):
		return true // goldmark czyta "<?>" jako całą instrukcję przetwarzania (różnica 28)
	case bytes.Contains(src, []byte("||")):
		return true // pusta komórka między kreskami zmienia liczbę komórek wiersza tabeli (różnica 27)
	case tabIndent(src):
		return true // tabulator we wcięciu wiersza w liście albo cytacie (różnica 18)
	}
	if at || bytes.Contains(src, []byte("://")) || bytes.Contains(src, []byte("www.")) {
		for _, c := range src {
			if c >= 0x80 {
				return true // znak spoza ASCII w rozszerzonym autolinku (różnica 7)
			}
		}
	}
	for i, c := range src {
		switch {
		case c == '\r' && (i+1 == len(src) || src[i+1] != '\n'):
			return true // samotne CR kończy wiersz według specyfikacji, goldmark go tak nie traktuje (różnica 10)
		case c == '<' && i+2 < len(src) && src[i+1] == '!' && 'a' <= src[i+2] && src[i+2] <= 'z':
			return true // deklaracja <! z małą literą, CommonMark 0.31.2 (różnica 11)
		case c == '\\' && at && i+1 < len(src) && bytes.IndexByte([]byte(".-_+"), src[i+1]) >= 0:
			return true // ucieczka w adresie e-mail, np. foo\+@bar.example.com (różnica 12)
		case c == '[' && i+2 < len(src) && bytes.IndexByte([]byte(" \txX"), src[i+1]) >= 0 && src[i+2] == ']' &&
			(i+3 == len(src) || bytes.IndexByte([]byte(" \t"), src[i+3]) < 0):
			return true // znacznik zadania bez odstępu, np. "- [ ]a" (różnica 5)
		case c < 0x20 && c != '\t' && c != '\n' && c != '\r', c == 0x7f:
			// znaki sterujące: NUL jako U+FFFD przy ocenie ograniczników (różnica 15), VT nie jest białym znakiem
			// (różnica 17), znak sterujący wyklucza adres odnośnika (różnica 13)
			return true
		case c == '@' && (i+1 < len(src) && src[i+1] == '.' || bytes.Contains(src, []byte(".."))),
			c == '/' && bytes.HasPrefix(src[i:], []byte("//.")):
			return true // pusty segment domeny e-mail albo www (a@.b.c, www..b), poprawny według GFM (różnica 22)
		case c == '@' && emailAfterOther(src[:i]):
			return true // adres e-mail po znaku spoza adresu, np. <a@b.c, "a@b.c, x*a@b.c (różnica 25)
		case c == '<' && tabInTag(src[i+1:]):
			return true // tabulator jako odstęp w znaczniku zaczynającym blok HTML (różnica 26)
		case c == '|' && pipeOnlyLine(src, i):
			return true // wiersz tabeli z samą kreską: gomdgo nie widzi w nim komórki (różnica 27)
		case c == '<' && i+1 < len(src) && src[i+1] == '/' && notClosingTag(src[i+2:]):
			// "</ x>", "</x/>" nie są znacznikami zamykającymi, a "</pre>" i trzy inne nie zaczynają bloku HTML
			// typu 7 (różnica 23)
			return true
		case c == '<' && type1OddEnd(src[i+1:]):
			return true // "<pre/>" i podobne: ani blok HTML typu 1, ani typu 7 (różnica 23)
		case c == '%' && !(i+2 < len(src) && isHex(src[i+1]) && isHex(src[i+2])):
			return true // samotny % w adresie zostaje, goldmark koduje go jako %25 (różnica 21)
		case c == '\t' && afterListMarker(src[:i]):
			return true // tabulator po znaczniku listy albo cytatu liczony w kolumnach (różnica 18)
		}
	}
	if k := bytes.Index(src, []byte("](")); k >= 0 && (bytes.IndexByte(src[k+2:], '(') >= 0 ||
		bytes.HasPrefix(src[k+2:], []byte("<")) && bytes.Count(src[k+2:], []byte("<")) > 1) {
		// nawias albo "<" w adresie odnośnika, który według specyfikacji go unieważnia; goldmark przyjmuje adres
		// (różnica 13)
		return true
	}
	return badDefinition(src) || lazyDelimiterRow(src) || indentedFenceBlankLine(src) || pipelessTable(src)
}

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// afterListMarker mówi, czy prefiks kończy się znacznikiem listy albo cytatu i samymi odstępami po nim.
func afterListMarker(prefix []byte) bool {
	t := bytes.TrimRight(prefix, " \t")
	return len(t) > 0 && bytes.IndexByte([]byte("-*+.)>"), t[len(t)-1]) >= 0
}

// lazyDelimiterRow mówi, czy wiersz podobny do wiersza rozdzielającego tabeli (same "-", ":", "|" i odstępy)
// następuje po akapicie zaczętym w cytacie albo pozycji listy, bez ich znacznika. gomdgo traktuje go jak
// leniwą kontynuację akapitu, tak jak specyfikacja każe traktować podkreślenie nagłówka Setext, a goldmark
// zaczyna tabelę w kontenerze (różnica 19).
func lazyDelimiterRow(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i := 1; i < len(lines); i++ {
		row := bytes.TrimSpace(lines[i])
		if len(row) == 0 || bytes.IndexByte(row, '-') < 0 || len(bytes.Trim(row, "-:| \t")) > 0 {
			continue
		}
		// kontener mógł się zacząć przed pustym wierszem ("* A\n\n  A\n--"), więc szukamy we wszystkich wcześniejszych
		for j := i - 1; j >= 0; j-- {
			t := bytes.TrimLeft(lines[j], " \t")
			if len(t) > 0 && (bytes.IndexByte([]byte(">-*+"), t[0]) >= 0 || '0' <= t[0] && t[0] <= '9') {
				return true
			}
		}
	}
	return false
}

// autolinkDomain: początek rozszerzonego autolinku i znaki, które mogą należeć do domeny (szerzej niż GFM);
// simpleDomain: domena z małych liter, segmenty niepuste.
var (
	autolinkDomain = regexp.MustCompile(`(?:www\.|://|@)([-\w.+]*)`)
	simpleDomain   = regexp.MustCompile(`^[a-z]+(?:\.[a-z]+)*\.?$`)
)

// oddDomain mówi, czy wejście ma rozszerzony autolink z domeną inną niż prosta albo ze znakiem po domenie spoza
// liter, cyfr i "/._-?#=". GFM
// dopuszcza w domenie litery, cyfry, "_", "-" i puste segmenty, a goldmark odrzuca np. www.ww.0, www.A.Bo,
// http://A..A i przyjmuje www.A+.o; przy takich domenach różnice nie mówią nic o gomdgo.
func oddDomain(src []byte) bool {
	for _, m := range autolinkDomain.FindAllSubmatchIndex(src, -1) {
		d := src[m[2]:m[3]]
		if !simpleDomain.Match(d) {
			return true
		}
		if len(d) > 256 {
			// domena dłuższa niż 256 znaków: goldmark odrzuca adres albo ucina ostatni segment, GFM nie ogranicza
			// długości (różnica 22)
			return true
		}
		if src[m[0]] != '@' && bytes.IndexByte(d, '.') < 0 {
			return true // domena bez kropki przed znakiem spoza domeny, np. www.a#.a (różnica 22)
		}
	}
	for _, m := range autolinkDomain.FindAllIndex(src, -1) {
		if d := src[m[0]:m[1]]; len(d) > 1 && d[len(d)-1] == '.' && m[1] < len(src) && src[m[1]] != ' ' && src[m[1]] != '\n' {
			return true // kropka na końcu domeny, po niej ścieżka: należy do adresu (różnica 30)
		}
		if s := autolinkStart(src, m[0]); s > 0 && bytes.IndexByte([]byte(" \n*_~("), src[s-1]) < 0 {
			return true // autolink po znaku innym niż spacja i "*_~(", np. po "<a>" albo po tabulatorze (różnica 35)
		}
		if m[1] < len(src) && src[m[0]] != '@' && bytes.IndexByte([]byte(" \t\n\r</?#"), src[m[1]]) < 0 {
			return true // zaraz po domenie znak inny niż "/", "?", "#", np. "www.a.a=": goldmark kończy przed nim adres (różnica 30)
		}
		for _, c := range src[m[1]:] {
			if c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '<' {
				break
			}
			if !isAlnum(c) && bytes.IndexByte([]byte("/._-?#="), c) < 0 {
				return true // po domenie znak, przed którym goldmark kończy adres, a GFM nie (różnica 30)
			}
		}
	}
	return false
}

// autolinkAfterBracket mówi, czy przed początkiem rozszerzonego autolinku stoi "[" bez pustego wiersza pomiędzy.
func autolinkAfterBracket(src []byte) bool {
	for _, m := range autolinkDomain.FindAllIndex(src, -1) {
		before := src[:m[0]]
		if b := bytes.LastIndex(before, []byte("\n\n")); b >= 0 {
			before = before[b:]
		}
		if bytes.IndexByte(before, '[') >= 0 {
			return true
		}
	}
	return false
}

// nestedEmptyItem mówi, czy wejście ma wiersz z samych znaczników listy (np. "* *", "- 1.") albo wcięty wiersz
// z samym znacznikiem (np. "  *", zagnieżdżona pusta pozycja) i pusty wiersz. Zewnętrzna pozycja ma treść, więc
// trwa po pustym wierszu; goldmark ją wtedy kończy (FuzzDifferential, 2026-12-18: "* A\n\n  *\n\n  0").
func nestedEmptyItem(src []byte) bool {
	nested, blank := false, false
	for _, line := range bytes.Split(src, []byte("\n")) {
		t := bytes.TrimSpace(line)
		if len(t) == 0 {
			blank = true
			continue
		}
		if f := bytes.Fields(t); len(f) >= 2 && len(bytes.Trim(t, "-*+.)0123456789 \t>")) == 0 {
			nested = true
		}
		if line[0] == ' ' || line[0] == '\t' {
			if c := t[len(t)-1]; bytes.IndexByte([]byte("-*+.)"), c) >= 0 && len(bytes.Trim(t, "-*+.)0123456789")) == 0 {
				nested = true
			}
		}
	}
	return nested && blank
}

// autolinkStart zwraca początek autolinku, którego dopasowanie autolinkDomain zaczyna się w m: "www." albo
// schemat przed "://"; dla adresu e-mail zwraca 0 (tam ograniczenie nie obowiązuje).
func autolinkStart(src []byte, m int) int {
	if src[m] == '@' {
		return 0
	}
	s := m
	if src[m] == ':' {
		for s > 0 && isAlnum(src[s-1]) {
			s--
		}
	}
	return s
}

// emptyItemThenList mówi, czy po wierszu z samym znacznikiem listy następuje wiersz zaczynający się znacznikiem
// listy z wcięciem: to lista zagnieżdżona w pustej z początku pozycji (przykład 278), a goldmark zaczyna nową.
func emptyItemThenList(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i := 0; i+1 < len(lines); i++ {
		t := bytes.TrimSpace(lines[i])
		if len(t) == 0 || len(bytes.Trim(t, "-*+.)0123456789>")) > 0 {
			continue
		}
		n := bytes.TrimLeft(lines[i+1], " \t")
		if len(n) < len(lines[i+1]) && len(n) > 0 && (bytes.IndexByte([]byte("-*+"), n[0]) >= 0 || '0' <= n[0] && n[0] <= '9') {
			return true
		}
	}
	return false
}

// longLabel mówi, czy między "[" a następnym "]" jest ponad 999 bajtów.
func longLabel(src []byte) bool {
	if len(src) < 1000 {
		return false
	}
	for i, c := range src {
		if c == '[' {
			k := bytes.IndexByte(src[i+1:], ']')
			if k < 0 {
				k = len(src) - i - 1
			}
			if k > 999 {
				return true
			}
		}
	}
	return false
}

// parenDepth zwraca liczbę nawiasów otwierających minus zamykających, bez znaków po "\\".
func parenDepth(b []byte) int {
	depth := 0
	for j := 0; j < len(b); j++ {
		switch b[j] {
		case '\\':
			j++
		case '(':
			depth++
		case ')':
			depth--
		}
	}
	return depth
}

// titleLineAfterDefinition mówi, czy po wierszu z "]:" któryś wiersz zaczyna się znakiem otwierającym tytuł.
func titleLineAfterDefinition(src []byte) bool {
	k := bytes.Index(src, []byte("]:"))
	if k < 0 {
		return false
	}
	for _, line := range bytes.Split(src[k:], []byte("\n"))[1:] {
		if t := bytes.TrimLeft(line, " \t"); len(t) > 0 && bytes.IndexByte([]byte("\"'("), t[0]) >= 0 {
			return true
		}
	}
	return false
}

// multilineTitleIndent mówi, czy po "]:" stoi znak, który może zacząć tytuł, a dalej wiersz zaczęty odstępem albo
// tabulatorem (tytuł na kilka wierszy z wciętym dalszym ciągiem).
func multilineTitleIndent(src []byte) bool {
	k := bytes.Index(src, []byte("]:"))
	if k < 0 || bytes.IndexAny(src[k:], "\"'(") < 0 {
		return false
	}
	return bytes.Contains(src[k:], []byte("\n ")) || bytes.Contains(src[k:], []byte("\n\t"))
}

// fenceInList mówi, czy wejście ma płot bloku kodu i wiersz zaczęty znacznikiem listy (przybliżenie: czy blok kodu
// z płotem może leżeć w pozycji listy).
func fenceInList(src []byte) bool {
	return (bytes.Contains(src, []byte("```")) || bytes.Contains(src, []byte("~~~"))) && listMarkerLine.Match(src)
}

var listMarkerLine = regexp.MustCompile(`(?m)^[ \t>]*(?:[-*+]|[0-9]{1,9}[.)])(?:[ \t]|$)`)

// definitionInList mówi, czy wiersz zaczynający się znacznikiem listy zawiera "]:".
func definitionInList(src []byte) bool {
	for _, line := range bytes.Split(src, []byte("\n")) {
		t := bytes.TrimLeft(line, " \t>")
		if len(t) > 0 && (bytes.IndexByte([]byte("-*+"), t[0]) >= 0 || '0' <= t[0] && t[0] <= '9') &&
			bytes.Contains(t, []byte("]:")) {
			return true
		}
	}
	// etykieta definicji na kilka wierszy: "]:" w kolejnym wierszu pozycji ("* [\nA]:0\n0")
	return listMarkerLine.Match(src) && bytes.Contains(src, []byte("]:"))
}

// blankLine: wiersz pusty albo z samych odstępów.
var blankLine = regexp.MustCompile(`(?m)^[ \t]*\r?$`)

// fenceInfoTab: płot bloku kodu z tabulatorem w opisie.
var fenceInfoTab = regexp.MustCompile("(?m)^[ >*+\\-0-9.)]*(?:```|~~~)[^\n]*\t")

// tableCellMismatch mówi, czy wiersz podobny do wiersza rozdzielającego tabeli (z kreską) ma inną liczbę komórek
// niż wiersz przed nim. GFM nie rozpoznaje wtedy tabeli, a goldmark tak.
func tableCellMismatch(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i := 1; i < len(lines); i++ {
		row := bytes.TrimSpace(lines[i])
		if bytes.IndexByte(row, '|') < 0 || bytes.IndexByte(row, '-') < 0 || len(bytes.Trim(row, "-:| \t")) > 0 {
			continue
		}
		if cellCount(row) != cellCount(bytes.TrimSpace(lines[i-1])) {
			return true
		}
	}
	return false
}

// cellCount liczy komórki wiersza tabeli: kreski bez znaku ucieczki, bez kreski na początku i na końcu.
func cellCount(row []byte) int {
	row = bytes.TrimPrefix(row, []byte("|"))
	if bytes.HasSuffix(row, []byte("|")) && !bytes.HasSuffix(row, []byte("\\|")) {
		row = row[:len(row)-1]
	}
	n := 1
	for i := 0; i < len(row); i++ {
		switch row[i] {
		case '\\':
			i++
		case '|':
			n++
		}
	}
	return n
}

// tabIndent mówi, czy we wcięciu któregoś wiersza jest tabulator, a wejście ma znacznik listy albo cytatu.
func tabIndent(src []byte) bool {
	if bytes.IndexAny(src, "-*+>.)") < 0 {
		return false
	}
	for _, line := range bytes.Split(src, []byte("\n")) {
		t := bytes.TrimLeft(line, " \t")
		if bytes.IndexByte(line[:len(line)-len(t)], '\t') >= 0 {
			return true
		}
	}
	return false
}

// notClosingTag mówi, czy tekst po "</" nie tworzy znacznika zamykającego dopuszczalnego jako blok HTML typu 7.
func notClosingTag(rest []byte) bool {
	if len(rest) == 0 || !isAlnum(rest[0]) {
		return len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t' || rest[0] == '\n')
	}
	k := 0
	for k < len(rest) && (isAlnum(rest[k]) || rest[k] == '-') {
		k++
	}
	switch strings.ToLower(string(rest[:k])) {
	case "pre", "script", "style", "textarea":
		return true
	}
	return k < len(rest) && rest[k] == '/'
}

// type1OddEnd mówi, czy po "<" stoi nazwa pre, script, style albo textarea, a po niej znak, który nie pozwala
// zacząć bloku HTML typu 1 (inny niż odstęp, tabulator, koniec wiersza i ">"), np. "<pre/>".
func type1OddEnd(rest []byte) bool {
	k := 0
	for k < len(rest) && isAlnum(rest[k]) {
		k++
	}
	switch strings.ToLower(string(rest[:k])) {
	case "pre", "script", "style", "textarea":
		return k < len(rest) && bytes.IndexByte([]byte(" \t\r\n>"), rest[k]) < 0
	}
	return false
}

// emailAfterOther mówi, czy przed częścią lokalną adresu e-mail kończącego prefiks stoi znak inny niż odstęp
// albo nawias otwierający, albo czy ta część zaczyna się znakiem innym niż litera lub cyfra (GFM dopuszcza oba,
// goldmark żadnego).
func emailAfterOther(prefix []byte) bool {
	i := len(prefix)
	for i > 0 && (isAlnum(prefix[i-1]) || bytes.IndexByte([]byte(".-_+"), prefix[i-1]) >= 0) {
		i--
	}
	if i < len(prefix) && !isAlnum(prefix[i]) {
		return true // część lokalna zaczyna się od ".", "-", "_" albo "+"
	}
	// po tabulatorze gomdgo rozpoznaje adres, a goldmark nie (różnica 35, jak przy innych autolinkach)
	return i > 0 && bytes.IndexByte([]byte(" \n("), prefix[i-1]) < 0
}

func isAlnum(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// tabInTag mówi, czy po "<" stoi nazwa znacznika (z ewentualnym "/") i znacznik, w którego wierszu jest tabulator.
func tabInTag(rest []byte) bool {
	line := rest
	if k := bytes.IndexByte(rest, '\n'); k >= 0 {
		line = rest[:k]
	}
	line = bytes.TrimPrefix(line, []byte("/"))
	return len(line) > 0 && isAlnum(line[0]) && bytes.IndexByte(line, '\t') >= 0
}

// pipeOnlyLine mówi, czy wiersz z bajtem src[i] składa się z samych kresek "|" i odstępów.
func pipeOnlyLine(src []byte, i int) bool {
	a, b := bytes.LastIndexByte(src[:i], '\n')+1, len(src)
	if k := bytes.IndexByte(src[i:], '\n'); k >= 0 {
		b = i + k
	}
	return len(bytes.Trim(src[a:b], "| \t")) == 0
}

// pipelessTable mówi, czy wejście ma wiersz z samych "-", ":" i odstępów, z co najmniej jednym ":", albo wiersz
// z samych "-" po wierszu z kreską "|". Bez kreski w nagłówku albo w wierszu rozdzielającym gomdgo nie zaczyna
// tabeli, a goldmark tak (różnica 24); po nagłówku z kreską i wierszu "-" gomdgo zaczyna tabelę, a goldmark
// nagłówek Setext (różnica 29).
func pipelessTable(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i, line := range lines {
		if bytes.IndexByte(line, '-') < 0 {
			continue
		}
		if bytes.IndexByte(line, ':') >= 0 && len(bytes.Trim(line, "-: \t\r")) == 0 {
			return true
		}
		if i > 0 && len(bytes.Trim(line, "- \t\r")) == 0 && bytes.IndexByte(lines[i-1], '|') >= 0 {
			return true
		}
		// wiersz rozdzielający, który jest też pozycją listy ("- |-"): gomdgo zaczyna tabelę, goldmark listę
		if t := bytes.TrimLeft(line, " "); i > 0 && len(t) > 1 && bytes.IndexByte([]byte("-*+"), t[0]) >= 0 &&
			(t[1] == ' ' || t[1] == '\t') && len(bytes.Trim(t, "-:| \t\r")) == 0 {
			return true
		}
	}
	return false
}

// indentedFenceBlankLine mówi, czy wejście ma płot bloku kodu i wiersz z samych odstępów. Specyfikacja zdejmuje
// z wierszy treści wcięcie płotu i kontenera, także z wierszy pustych; goldmark zdejmuje z nich wcięcie płotu
// albo wszystkie odstępy w pozycji listy (różnica 20).
func indentedFenceBlankLine(src []byte) bool {
	fence, blank := false, false
	for _, line := range bytes.Split(src, []byte("\n")) {
		if bytes.Contains(line, []byte("```")) || bytes.Contains(line, []byte("~~~")) {
			fence = true
		}
		if len(line) > 0 && len(bytes.Trim(line, " \t")) == 0 {
			blank = true
		}
	}
	return fence && blank
}

// badDefinition mówi, czy wejście ma wiersz z "]:" (koniec etykiety definicji odnośnika, także wielowierszowej),
// po którym w tym i w następnym wierszu jest niezrównoważony nawias. Taka definicja jest według specyfikacji
// błędna i zostaje akapitem, a goldmark ją przyjmuje (różnica 13).
func badDefinition(src []byte) bool {
	lines := bytes.Split(src, []byte("\n"))
	for i, line := range lines {
		k := bytes.Index(line, []byte("]:"))
		if k < 0 || bytes.IndexByte(src, '[') < 0 {
			continue
		}
		rest := line[k+2:]
		if t := bytes.TrimLeft(rest, " \t"); len(t) > 0 && (t[0] == '(' || t[0] == '<' && bytes.Count(t, []byte("<")) > 1) {
			return true
		}
		// adres nie przechodzi do następnego wiersza, więc nawiasy liczymy w samym adresie (tytuł bywa w tym samym
		// wierszu i ma własne nawiasy: "[0]:0( ')'"), w całym wierszu i razem z następnym
		dest := bytes.TrimLeft(rest, " \t")
		if e := bytes.IndexAny(dest, " \t"); e >= 0 {
			dest = dest[:e]
		}
		if parenDepth(dest) != 0 || parenDepth(rest) != 0 || i+1 < len(lines) && parenDepth(append(append([]byte{}, rest...), lines[i+1]...)) != 0 {
			return true
		}
	}
	return false
}
