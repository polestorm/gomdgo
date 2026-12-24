package markdown

import (
	"bytes"
	"sort"
	"strings"
)

// Rozszerzenia GFM 0.29: tabele, listy zadań, rozszerzone autolinki i filtr znaczników. Przekreślenie jest
// w inline.go, bo korzysta ze stosu ograniczników.

// Extension is a set of syntax extensions. The GFM extensions are on by default; Config.Disable turns
// the listed ones off.
type Extension uint16

const (
	// Tables: tables with a header row and a delimiter row.
	Tables Extension = 1 << iota
	// Strikethrough: ~~text~~.
	Strikethrough
	// TaskLists: list items that start with [ ] or [x].
	TaskLists
	// Autolinks: www., http://, https:// and ftp:// addresses and e-mail addresses recognised in plain text.
	Autolinks
	// TagFilter: when raw HTML is passed through, nine tags that change how a browser reads the document
	// (script, style, iframe and others) are written as text.
	TagFilter

	// GFM is all the extensions of the GitHub Flavored Markdown specification.
	GFM = Tables | Strikethrough | TaskLists | Autolinks | TagFilter

	// Alerts: a block quote that starts with [!NOTE], [!TIP], [!IMPORTANT], [!WARNING] or [!CAUTION].
	// Not part of the GFM specification; turned on through Config.Enable.
	Alerts Extension = 1 << 5
	// Footnotes: [^label] references with [^label]: text definitions. Not part of the GFM specification;
	// turned on through Config.Enable.
	Footnotes Extension = 1 << 6

	// Bity wewnętrzne, ustawiane przez Config.SingleTilde, Config.References i Config.Math.
	extSingleTilde Extension = 1 << 15
	extReferences  Extension = 1 << 14
	extMath        Extension = 1 << 13
)

// maxPaddedCells ogranicza liczbę komórek, którymi w jednym dokumencie dopełnia się wiersze tabel krótsze
// niż nagłówek (ADR 0008). Bez limitu tabela o wielu kolumnach i wielu krótkich wierszach dawałaby wynik
// o rozmiarze kolumny × wiersze. Po wyczerpaniu limitu krótsze wiersze zostają krótsze.
const maxPaddedCells = 100_000

// Wyrównanie kolumny tabeli.
const (
	alignNone = iota
	alignLeft
	alignCenter
	alignRight
)

var alignNames = [...]string{"", "left", "center", "right"}

// splitTableRow dzieli wiersz tabeli na komórki: zwraca położenia treści komórek w s, bez białych znaków
// na brzegach. Znak | poprzedzony ukośnikiem nie dzieli; skrajne znaki | są opcjonalne.
func splitTableRow(s []byte) []span {
	start, end := 0, len(s)
	for start < end && isSpaceOrTab(s[start]) {
		start++
	}
	for end > start && isSpaceOrTab(s[end-1]) {
		end--
	}
	if start < end && s[start] == '|' {
		start++
	}
	var cells []span
	cellStart := start
	for i := start; i <= end; i++ {
		if i < end {
			if s[i] == '\\' && i+1 < end {
				// ukośnik na końcu wiersza nie ma czego chronić: zostaje w komórce, a komórka się kończy
				i++
				continue
			}
			if s[i] != '|' {
				continue
			}
		} else if cellStart >= end {
			break // wiersz kończy się znakiem |: po nim nie ma komórki
		}
		a, b := cellStart, min(i, end)
		for a < b && isSpaceOrTab(s[a]) {
			a++
		}
		for b > a && isSpaceOrTab(s[b-1]) {
			b--
		}
		cells = append(cells, span{a, b})
		cellStart = i + 1
	}
	return cells
}

// tableDelimiterRow rozpoznaje wiersz ograniczników tabeli i zwraca wyrównania kolumn albo nil.
func tableDelimiterRow(s []byte) []uint8 {
	for _, c := range s {
		if c != '|' && c != '-' && c != ':' && c != ' ' && c != '\t' {
			return nil
		}
	}
	cells := splitTableRow(s)
	if len(cells) == 0 {
		return nil
	}
	aligns := make([]uint8, len(cells))
	for k, cell := range cells {
		c := s[cell.start:cell.end]
		left := len(c) > 0 && c[0] == ':'
		right := len(c) > 1 && c[len(c)-1] == ':'
		c = bytes.TrimSuffix(bytes.TrimPrefix(c, []byte(":")), []byte(":"))
		if len(c) == 0 || len(bytes.Trim(c, "-")) != 0 {
			return nil
		}
		switch {
		case left && right:
			aligns[k] = alignCenter
		case left:
			aligns[k] = alignLeft
		case right:
			aligns[k] = alignRight
		}
	}
	return aligns
}

// addTableRow dopisuje do tabeli wiersz z komórkami z podanego fragmentu źródła; level 0 to nagłówek.
// Komórek jest tyle, ile kolumn: brakujące są puste (do limitu maxPaddedCells), nadmiarowe pomijane.
func (p *parser) addTableRow(table *node, row span, level int) {
	src := p.doc.src
	r := newBlock(kindTableRow, row.start, p.lineNo)
	r.level = int32(level)
	table.appendChild(r)
	cells := splitTableRow(src[row.start:row.end])
	for col := range table.aligns {
		if col >= len(cells) {
			if p.padded >= maxPaddedCells {
				break
			}
			p.padded++
		}
		cell := newBlock(kindTableCell, row.end, p.lineNo)
		cell.level = int32(col)
		cell.padded = col >= len(cells)
		if col < len(cells) {
			cell.pos = row.start + cells[col].start
			if cells[col].end > cells[col].start {
				cell.spans = []span{{row.start + cells[col].start, row.start + cells[col].end}}
			}
		}
		r.appendChild(cell)
	}
}

// taskMarker rozpoznaje znacznik zadania na początku pierwszego akapitu elementu listy: [ ], [x] albo [X],
// a po nim biały znak. Zwraca 0 (brak), 1 (niezaznaczone) albo 2 (zaznaczone).
func taskMarker(src []byte, n *node) int {
	if n.parent.kind != kindItem || n.prev != nil || len(n.spans) == 0 {
		return 0
	}
	s := src[n.spans[0].start:n.spans[0].end]
	if len(s) < 3 || s[0] != '[' || s[2] != ']' {
		return 0
	}
	if len(s) == 3 && len(n.spans) == 1 || len(s) > 3 && !isSpaceOrTab(s[3]) {
		return 0
	}
	switch s[1] {
	case ' ', '\t':
		return 1
	case 'x', 'X':
		return 2
	}
	return 0
}

// Znaczniki zapisywane jako tekst przez filtr znaczników.
var filteredTags = map[string]bool{
	"title": true, "textarea": true, "style": true, "xmp": true, "iframe": true, "noembed": true,
	"noframes": true, "script": true, "plaintext": true,
}

// writeTagFiltered zapisuje surowy HTML, zamieniając < na &lt; w znacznikach z listy filtra.
func writeTagFiltered(out *bytes.Buffer, s []byte) {
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] != '<' {
			continue
		}
		j := i + 1
		if j < len(s) && s[j] == '/' {
			j++
		}
		k := j
		for k < len(s) && k-j < 10 && isLetter(s[k]) {
			k++
		}
		if k == j || k < len(s) && (isLetter(s[k]) || isDigit(s[k]) || s[k] == '-') {
			continue
		}
		if filteredTags[strings.ToLower(string(s[j:k]))] {
			out.Write(s[start:i])
			out.WriteString("&lt;")
			start = i + 1
		}
	}
	out.Write(s[start:])
}

// Rozszerzone autolinki www. i schemat:// (GFM 6.9) rozpoznajemy po zakończeniu przeglądu treści w wierszu, ale
// przed łączeniem ograniczników wyróżnień w pary (ADR 0022); adresy e-mail dopiero po wyróżnieniach (emailLinks),
// bo tak każe przykład specyfikacji a.b-c_d@a.b_ (końcowe _ wyklucza adres, choć mogłoby zamknąć wyróżnienie). Adres obejmuje wtedy wszystkie znaki do spacji albo <, także _ i *,
// które inaczej stałyby się wyróżnieniem i ucięły adres (…/pkg/__init__.py). W tej chwili odnośniki i obrazy
// w nawiasach są już gotowe, a serie ograniczników to jeszcze zwykłe węzły tekstu na stosie, więc szukamy
// w ciągach sąsiednich węzłów tekstu na najwyższym poziomie. Treść odnośników i obrazów zostaje bez zmian.
// Seria ograniczników, która trafiła do adresu, schodzi ze stosu.
func (p *inlineParser) autolinks() {
	var delims map[*node]*delim // węzeł tekstu serii → jej wpis na stosie; budowany przy pierwszym adresie
	delimsOf := func() map[*node]*delim {
		if delims == nil {
			delims = map[*node]*delim{}
			for d := p.delimTop; d != nil; d = d.prev {
				delims[d.node] = d
			}
		}
		return delims
	}
	for n := p.parent.first; n != nil; {
		if n.kind != kindText {
			n = n.next
			continue
		}
		last := n
		for last.next != nil && last.next.kind == kindText {
			last = last.next
		}
		next := last.next
		if hasAutolinkTrigger(n, last) {
			p.linkifyRun(n, last, delimsOf)
		}
		n = next
	}
}

// hasAutolinkTrigger mówi, czy w tekście węzłów od first do last stoi "www." albo "://", także na granicy węzłów
// (np. po znaku ucieczki: http\\://). Bez kopiowania tekstu: większość akapitów nie ma adresu. Prosta pętla po
// bajtach jest tu szybsza niż bytes.Contains, bo węzły tekstu są zwykle krótkie (pomiar 2026-12-24).
func hasAutolinkTrigger(first, last *node) bool {
	var b1, b2, b3 byte // trzy ostatnie bajty, b3 najnowszy
	for m := first; ; m = m.next {
		for _, c := range m.literal {
			if c == '.' && b1 == 'w' && b2 == 'w' && b3 == 'w' || c == '/' && b2 == ':' && b3 == '/' {
				return true
			}
			b1, b2, b3 = b2, b3, c
		}
		if m == last {
			return false
		}
	}
}

// autolinkMatch to rozpoznany autolink: text[a:b] w tekście ciągu węzłów i cel odnośnika.
type autolinkMatch struct {
	a, b int
	dest string
}

// linkifyRun zamienia adresy w ciągu węzłów tekstu od first do last na odnośniki. Węzły w całości poza adresami
// zostają (to ważne dla serii ograniczników, które wskazuje stos); węzły w całości w adresie znikają, a te
// częściowo w adresie są dzielone. Serii ograniczników nigdy nie dzielimy: adres, który by ją przeciął, pomijamy.
func (p *inlineParser) linkifyRun(first, last *node, delimsOf func() map[*node]*delim) {
	delims := delimsOf()
	var nodes []*node
	var offs []int // offs[k]: początek nodes[k] w text
	size := 0
	for m := first; ; m = m.next {
		nodes, offs = append(nodes, m), append(offs, size)
		size += len(m.literal)
		if m == last {
			break
		}
	}
	text := make([]byte, 0, size)
	for _, m := range nodes {
		text = append(text, m.literal...)
	}
	offs = append(offs, size)

	// cuts mówi, czy adres text[a:b] przecina serię ograniczników. Przeciąć można tylko węzeł na jednym z dwóch
	// końców adresu, więc sprawdzamy te dwa (wyszukiwanie binarne: czas liniowy przy wielu adresach).
	cuts := func(a, b int) bool {
		at := func(pos int) int { return sort.Search(len(nodes), func(k int) bool { return offs[k+1] > pos }) }
		ka, kb := at(a), at(b-1)
		return delims[nodes[ka]] != nil && offs[ka] < a || delims[nodes[kb]] != nil && b < offs[kb+1]
	}
	var matches []autolinkMatch
	limit := 0 // koniec poprzedniego adresu
	for j := 0; j < len(text); j++ {
		a, b, dest := 0, -1, ""
		switch text[j] {
		case 'w':
			if bytes.HasPrefix(text[j:], []byte("www.")) && autolinkBoundary(text, j, first.prev) {
				// poprawna domena to tekst po „www.” (GFM: „www. followed by a valid domain”), więc www.example
				// nie jest odnośnikiem, a www.example.com jest
				if a, b = j, urlEnd(text, j, j+4); b > 0 {
					dest = "http://" + string(text[a:b])
				}
			}
		case ':':
			if !bytes.HasPrefix(text[j:], []byte("://")) {
				continue
			}
			for _, scheme := range autolinkSchemes {
				if s := j - len(scheme); s >= limit && string(text[s:j]) == scheme && autolinkBoundary(text, s, first.prev) {
					if a, b = s, urlEnd(text, s, j+3); b > 0 {
						dest = string(text[a:b])
					}
					break
				}
			}
		default:
			continue
		}
		if b <= a || cuts(a, b) {
			continue
		}
		matches = append(matches, autolinkMatch{a, b, dest})
		limit, j = b, b-1
	}
	if len(matches) == 0 {
		return
	}

	// Nowy ciąg węzłów: kawałki tekstu poza adresami i odnośniki.
	var out []*node
	mi := 0
	for k, m := range nodes {
		s, e := offs[k], offs[k+1]
		for pos := s; pos < e; {
			if mi < len(matches) && matches[mi].a <= pos {
				am := matches[mi]
				if pos == am.a {
					link := &node{kind: kindLink, pos: m.pos + am.a - s, info: am.dest}
					link.appendChild(&node{kind: kindText, pos: link.pos, literal: text[am.a:am.b]})
					out = append(out, link)
				}
				pos = min(e, am.b)
				if pos == am.b {
					mi++
				}
				continue
			}
			end := e
			if mi < len(matches) && matches[mi].a < e {
				end = matches[mi].a
			}
			if pos == s && end == e {
				out = append(out, m) // węzeł w całości poza adresami zostaje ten sam
			} else {
				out = append(out, &node{kind: kindText, pos: m.pos + pos - s, literal: text[pos:end]})
			}
			pos = end
		}
	}
	kept := map[*node]bool{}
	for _, m := range out {
		kept[m] = true
	}
	parent, anchor := first.parent, first.prev
	for _, m := range nodes {
		if d := delims[m]; d != nil && !kept[m] {
			p.removeDelim(d) // seria w całości w adresie
			delete(delims, m)
		}
		m.unlink()
	}
	for _, m := range out {
		if anchor == nil {
			parent.prependChild(m)
		} else {
			anchor.insertAfter(m)
		}
		anchor = m
	}
}

// autolinkSchemes: schematy rozszerzonego autolinku z „://” (GFM 6.9).
var autolinkSchemes = [...]string{"https", "http", "ftp"}

// emailLinks łączy sąsiednie węzły tekstu w całym drzewie treści w wierszu (poza odnośnikami i obrazami)
// i zamienia w nich adresy e-mail na odnośniki. Działa po rozpoznaniu wyróżnień, gdy zostają już tylko kawałki
// tekstu, np. niesparowane ograniczniki.
func (p *inlineParser) emailLinks() {
	root := p.parent
	n := root.first
	if n == nil {
		return
	}
	for {
		if n.kind == kindText {
			mergeTextRun(n)
			if bytes.IndexByte(n.literal, '@') >= 0 {
				n = linkifyEmail(n)
			}
		}
		if n.first != nil && n.kind != kindLink && n.kind != kindImage {
			n = n.first
			continue
		}
		for n.next == nil {
			if n = n.parent; n == root {
				return
			}
		}
		n = n.next
	}
}

// linkifyEmail zamienia adresy e-mail w węźle tekstu na odnośniki, dzieląc węzeł; zwraca ostatni z powstałych
// węzłów. Pozycje nowych węzłów są liczone od początku węzła tekstu; po połączeniu węzłów albo po znaku ucieczki
// są przybliżone w obrębie wiersza.
func linkifyEmail(n *node) *node {
	text, base := n.literal, n.pos
	cur, last := n, 0 // cur to węzeł z tekstem text[last:]
	for j := 0; j < len(text); j++ {
		if text[j] != '@' {
			continue
		}
		a, b := emailAt(text, j, last)
		if b <= a {
			continue
		}
		link := &node{kind: kindLink, pos: base + a, info: "mailto:" + string(text[a:b])}
		link.appendChild(&node{kind: kindText, pos: base + a, literal: text[a:b]})
		cur.insertAfter(link)
		if a > last {
			cur.literal = text[last:a]
		} else {
			cur.unlink()
		}
		if b == len(text) {
			return link
		}
		cur = &node{kind: kindText, pos: base + b, literal: text[b:]}
		link.insertAfter(cur)
		last, j = b, b-1
	}
	return cur
}

// mergeTextRun łączy węzeł tekstu z następującymi bezpośrednio po nim węzłami tekstu.
func mergeTextRun(n *node) {
	if n.next == nil || n.next.kind != kindText {
		return
	}
	size := 0
	for m := n; m != nil && m.kind == kindText; m = m.next {
		size += len(m.literal)
	}
	buf := make([]byte, 0, size)
	buf = append(buf, n.literal...)
	for n.next != nil && n.next.kind == kindText {
		buf = append(buf, n.next.literal...)
		n.next.unlink()
	}
	n.literal = buf
}

// autolinkBoundary: autolink może zacząć się na początku wiersza, po białym znaku albo po jednym ze znaków
// * _ ~ (. Na początku ciągu węzłów tekstu rozstrzyga węzeł przed nim (prev): brak węzła albo koniec wiersza.
// Ograniczniki wyróżnień są w tej chwili jeszcze zwykłym tekstem ciągu, więc sprawdza je pierwszy warunek.
func autolinkBoundary(text []byte, j int, prev *node) bool {
	if j > 0 {
		c := text[j-1]
		return c == ' ' || c == '\t' || c == '\n' || c == '*' || c == '_' || c == '~' || c == '('
	}
	return prev == nil || prev.kind == kindSoftBreak || prev.kind == kindHardBreak
}

func isDomainByte(c byte) bool {
	return isLetter(c) || isDigit(c) || c == '_' || c == '-' || c == '.'
}

// validDomain: segmenty rozdzielone kropkami, co najmniej jedna kropka, bez podkreśleń w dwóch ostatnich
// segmentach. Kropki na końcu nie należą do domeny (są interpunkcją zdania).
func validDomain(s []byte) bool {
	s = bytes.TrimRight(s, ".")
	last := bytes.LastIndexByte(s, '.')
	if last < 0 || last == len(s)-1 {
		return false
	}
	prev := bytes.LastIndexByte(s[:last], '.')
	return bytes.IndexByte(s[prev+1:], '_') < 0
}

// urlEnd wyznacza koniec rozszerzonego autolinku zaczynającego się w text[start], którego domena zaczyna
// się w text[domain]; zwraca -1, gdy domena jest niepoprawna.
func urlEnd(text []byte, start, domain int) int {
	d := domain
	for d < len(text) && isDomainByte(text[d]) {
		d++
	}
	// Domenę sprawdzamy ostatecznie po odcięciu końcowej interpunkcji: w _www.a.com_ końcowe _ nie należy ani do
	// adresu, ani do domeny (ADR 0022: ograniczniki są tu jeszcze zwykłym tekstem). Wcześniej odrzucamy domenę,
	// która nie byłaby poprawna nawet bez końcowych kropek i podkreśleń, żeby nie przeglądać ścieżki na próżno
	// (czas liniowy: "(www._" powtórzone).
	if !validDomain(bytes.TrimRight(text[domain:d], "._")) {
		return -1
	}
	e := d
	opens, closes := 0, 0
	for ; e < len(text); e++ {
		c := text[e]
		if c == ' ' || c == '\t' || c == '\n' || c == '<' {
			break
		}
		if c == '(' {
			opens++
		} else if c == ')' {
			closes++
		}
	}
	// Interpunkcja na końcu nie należy do adresu; nawias zamykający tylko wtedy, gdy ma parę w adresie;
	// końcówka wyglądająca jak odwołanie znakowe też nie.
trim:
	for e > domain {
		switch c := text[e-1]; c {
		case '?', '!', '.', ',', ':', '*', '_', '~':
			e--
		case ')':
			if closes <= opens {
				break trim
			}
			closes--
			e--
		case ';':
			k := e - 2
			for k > domain && (isLetter(text[k]) || isDigit(text[k])) {
				k--
			}
			if k == e-2 || text[k] != '&' {
				break trim
			}
			e = k
		default:
			break trim
		}
	}
	if !validDomain(text[domain:min(d, e)]) {
		return -1
	}
	return e
}

// emailAt rozpoznaje adres e-mail wokół znaku @ w text[at]; część lokalna nie sięga przed pozycję limit.
func emailAt(text []byte, at, limit int) (a, b int) {
	a = at
	for a > limit && (isLetter(text[a-1]) || isDigit(text[a-1]) || bytes.IndexByte([]byte(".-_+"), text[a-1]) >= 0) {
		a--
	}
	if a == at {
		return 0, -1
	}
	// Domena: niepuste segmenty z liter, cyfr, „-” i „_”, rozdzielone kropkami (GFM: „One or more characters
	// which are alphanumeric, or - or _, separated by periods”), co najmniej jedna kropka. Kropka, po której nie
	// ma segmentu, kończy adres: a@b.c. i a@b.c..d dają a@b.c, a a@.b.c i a@foo..com nie są adresami.
	segment := func(c byte) bool { return isLetter(c) || isDigit(c) || c == '-' || c == '_' }
	b = at + 1
	dots := 0
	for {
		s := b
		for b < len(text) && segment(text[b]) {
			b++
		}
		if b == s {
			return 0, -1 // pusty pierwszy segment
		}
		if b+1 < len(text) && text[b] == '.' && segment(text[b+1]) {
			b++
			dots++
			continue
		}
		break
	}
	if dots == 0 || text[b-1] == '-' || text[b-1] == '_' {
		return 0, -1
	}
	return a, b
}
