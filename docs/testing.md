# Testy i porównania

## Warstwy

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| przykłady specyfikacji | `testdata/spec/*.txt`, `TestSpecCommonMark`, `TestSpecGFM` | CommonMark 0.31.2 (652 przykłady) i rozdziały rozszerzeń GFM 0.29-gfm (24 przykłady): wynik HTML **co do bajta** |
| wymagania | `requirements/*.md`, `TestRequirementsCovered` | każde wymaganie ma test albo plik korpusu; każde odwołanie `REQ:` wskazuje istniejące wymaganie |
| korpus własny | `testdata/corpus/*.md` + `*.html`, `TestCorpus` | dokumenty z polskimi znakami, rozszerzenia, punkty rozszerzeń; zmiana wzorca przez `go test -update` i przegląd różnicy; wymagania wskazuje pierwszy wiersz `[//]: # (REQ: …)`, który jest definicją odsyłacza i nie daje wyniku |
| różnicowe | `tools/compare` (osobny moduł) | ten sam korpus przez `gomdgo` i `goldmark`; raport różnic po normalizacji HTML; każda różnica w `differences.md` |
| bezpieczeństwo | `TestSafeByDefault`, `TestRawHTMLPolicy`, `TestSchemes` | przy ustawieniach domyślnych w wyniku są wyłącznie znaczniki i atrybuty z zamkniętej listy i adresy z dozwolonym schematem; sprawdzian `checkSafe` jest niezależny od renderera i działa na przykładach specyfikacji, korpusie, liście ataków oraz w `FuzzRender` |
| API | `TestConverterAPI`, `TestHeadingIDs` | dwa kroki `Parse` i `HTML`, powtarzalność i równoległość, identyfikatory nagłówków |
| punkty rozszerzeń | `TestCodeBlockRendererInput`, `TestCodeBlockRendererOutput`, `TestReferences`, `TestExtensionErrors` | co dostaje funkcja wywołującego, gdzie trafia jej wynik, bezpieczeństwo odnośników z odwołań, przerwanie na pierwszym błędzie ze stałym kodem i pozycją |
| rozszerzenia spoza GFM | `TestAlerts`, `TestFootnotes`, `testdata/corpus-extras/` | bloki uwag i przypisy według `EXT-005` i `EXT-006`; ten katalog korpusu ma własny konwerter i nie wchodzi do porównania z odniesieniem |
| publiczne drzewo | `TestWalk` | każdy rodzaj węzła z pozycją i cechami widziany przez `Document.Walk`; pary wejście–wyjście; równoległość z renderowaniem |
| powtarzalność | `TestDeterministic` | kilka renderowań daje ten sam wynik |
| odporność | `FuzzRender` | dowolne wejście: bez paniki, poprawny fragment HTML (`checkFragment`), wynik powtarzalny; ziarna: wszystkie przykłady obu specyfikacji |
| poprawność wobec odniesienia | `FuzzDifferential` w `tools/compare` | dowolne wejście daje po normalizacji ten sam HTML co `goldmark`, poza konstrukcjami z udokumentowaną różnicą (`knownDifference`, wiersze 3, 5–7 i 9–39 w `docs/differences.md`); ziarna: przykłady obu specyfikacji i korpus własny; nie wchodzi do K5 |
| patologiczne | `TestPathological` | głębokie zagnieżdżenia, długie serie ograniczników i nawiasów, wiele odsyłaczy: czas rośnie liniowo (porównanie dwóch rozmiarów różniących się 16 razy) |
| drzewo i pozycje | `TestBlockPositions`, `TestInlinePositions`, `TestReferenceDefinitions` | rodzaje węzłów z wierszem i kolumną (ADR 0003); zapisane definicje odsyłaczy |
| wydajność | `BenchmarkCorpus` w `tools/compare` | porównanie z `goldmark` (kryterium K7) na przykładach specyfikacji, korpusie własnym i dużym dokumencie |
| pakiet dowodów | `tools/evidence` | wymagania → testy → wynik ostatniego przebiegu (kryterium K9) |

Stan po etapie 5 i pierwszej części etapu 6: istnieją wszystkie warstwy. `TestPathological`
obejmuje strukturę bloków (15 przypadków), treść w wierszu (42, lista `pathologicalInlines`) i rozszerzenia
GFM, odwołania w wierszu, bloki uwag i przypisy (35, lista `pathologicalGFM`); wszystkie są mierzone
z włączonymi wszystkimi rozszerzeniami.

`TestPathological` mierzy czas procesora zużyty przez proces (`cpuTime`, `getrusage`), nie czas zegara:
odśmiecanie pamięci jest na czas pomiaru wyłączone, liczy się najlepszy z trzech przebiegów, a przekroczenie
progu jest sprawdzane drugi raz. Do 2026-11-22 test mierzył czas zegara i przy dużym obciążeniu maszyny zawodził
bez związku z kodem. Próba z tego dnia przy sztucznym obciążeniu (40 procesów zajmujących rdzenie, średnie
obciążenie ponad 120 na 10 rdzeniach): wersja z zegarem zawiodła 5 razy na 5, wersja z czasem procesora przeszła
5 razy na 5; funkcja o czasie kwadratowym daje w tym pomiarze stosunek 214 przy progu 96, więc test nadal ją
wykrywa. Poza systemami uniksowymi pomiar wraca do zegara. Pomiar kontrolny
z 2026-11-21 (160 tys. zagnieżdżonych cytatów w jednym wierszu): parsowanie 41–62 ns na poziom, renderowanie
147–205 ns na poziom przy rozmiarach od 10 tys. do 640 tys., czyli wzrost liniowy; różnica między małym a dużym
rozmiarem to koszt pamięci podręcznej procesora, nie algorytmu. `go test -short` pomija ten test.

## Przykłady specyfikacji i próg

Teksty specyfikacji leżą w `testdata/spec/` (pochodzenie i sumy: `testdata/spec/README.md`, decyzja: ADR 0002).
Przykłady wyciąga `internal/spectest`; jego test pilnuje liczby 652 dla CommonMark i 24 w pięciu rozdziałach
rozszerzeń GFM.

`testdata/spec/passing-commonmark.txt` i `passing-gfm.txt` to listy numerów zaliczonych przykładów:

- przykład spoza listy, który nie przechodzi, nie psuje testu (parser dopiero powstaje);
- przykład z listy, który przestał przechodzić, psuje test — liczba zaliczonych nie spada niezauważenie;
- przykład, który zaczął przechodzić, a nie ma go na liście, też psuje test, żeby lista nie zostawała w tyle.

```sh
go test -update ./markdown          # przepisuje obie listy; różnicę ogląda się w git diff
go test -v -run TestSpec ./markdown # liczby zaliczonych na rozdział
```

Usunięcie numeru z listy wymaga wpisu w opisie commita, dlaczego.

## Fuzzing

```sh
go test -run xxx -fuzz FuzzRender -fuzztime 10m ./markdown
```

Czas fuzzingu zapisujemy w tabeli pomiarów. Do kryterium K5 liczy się 24 h na kandydacie do wydania; każda zmiana
kodu biblioteki zeruje licznik, a wcześniejsze przebiegi są pomiarami pośrednimi (ADR 0012). Wejścia, które wywołały błąd, Go zapisuje
w `testdata/fuzz/FuzzRender/`; trafiają do repozytorium jako testy regresji.

`FuzzRender` sprawdza bezpieczeństwo i kodowanie wyniku, nie jego poprawność. Poprawność sprawdza fuzzer różnicowy
w module `tools/compare` (od 2026-12-17):

```sh
cd tools/compare && go test -run xxx -fuzz FuzzDifferential -fuzztime 10m .
```

Różnica wyniku zatrzymuje go i minimalizuje wejście. Przegląd różnicy kończy się poprawką `gomdgo` z testem
w bibliotece albo nowym wierszem w `docs/differences.md` i filtrem w `knownDifference`. Ze zmienną
`GOMDGO_DIFFLOG=<plik>` fuzzer tylko dopisuje krótkie różnice do pliku i biegnie dalej; tak rozpoznaje się klasy
różnic. Kampanie zlecamy jak dla biblioteki (`fuzzboard submit gomdgo 24h tools/compare:FuzzDifferential`).

Długi przebieg prowadzimy poza maszyną roboczą. Od 2026-11-30 pierwszym wyborem jest osobna stacja
(Mac mini, Apple M5 Pro, 15 rdzeni, darwin/arm64) ze wspólną kolejką zadań dla wszystkich projektów rodziny;
serwer Synology DS224+ (Intel J4125, linux/amd64) zostaje jako zapas. Na stację trafia stan commita
(`git archive`), a binarka powstaje na miejscu:

```sh
go test -c -fuzz=Fuzz -o markdown.test ./markdown
# z katalogu markdown/, bo testy czytają dane z ../testdata/
./markdown.test -test.run '^$' -test.fuzz '^FuzzRender$' -test.fuzztime 1440m -test.fuzzminimizetime 10s \
  -test.parallel 10 -test.timeout 0 -test.fuzzcachedir "$PWD/../../work/cache"
```

Binarkę budujemy zawsze z flagą `-fuzz`: bez niej nie ma instrumentacji pokrycia i fuzzer zmienia ziarna na
ślepo. Początek dziennika ma zawierać `gathering baseline coverage`, a nie ostrzeżenie o braku instrumentacji;
skrypt zadania traktuje to ostrzeżenie jako błąd. Oba przebiegi 24 h na Synology (2026-11-22 i 2026-11-24) miały
instrumentację: ich dzienniki zaczynają się od `gathering baseline coverage`.

Na serwerze bez Go (Synology) binarkę kompilujemy krzyżowo (`GOOS=linux GOARCH=amd64 go test -c -fuzz=Fuzz …`),
kopiujemy z katalogiem `testdata/` i uruchamiamy z podkatalogu `markdown/`, obok którego leży `testdata/`
(`-test.parallel` najwyżej 4).

Wynik to ostatnie wiersze dziennika (`PASS` albo opis błędu); wejście, które wywołało błąd, binarka zapisuje
w `testdata/fuzz/FuzzRender/` obok siebie i trzeba je przenieść do repozytorium. Korpus zebrany przez fuzzer
(katalog `-test.fuzzcachedir`) przenosimy do następnego przebiegu jako korpus startowy.

## Porównanie z parserem odniesienia

Drugim osobnym modułem jest `cmd/gomdgo-full` (polecenie z diagramami, kolorowaniem i wzorami, ADR 0015
i 0020). Jego testy puszcza się w jego katalogu: `cd cmd/gomdgo-full && go vet . && go test .`. Test każdego
dodatku ma znacznik dodatku, a `TestBuildTags` sprawdza, że dodatek jest obecny dokładnie wtedy, gdy jest
wkompilowany; dlatego testy puszczamy też ze znacznikami, np. `go test -tags "nomermaid nohighlight nomath" .`
(CI: bez znaczników, z każdym z osobna i ze wszystkimi naraz).
Testy wspólnej części poleceń są w `internal/cli` i biegną z katalogu głównego.

`tools/compare` to osobny moduł (`tools/compare/go.mod`, jedyne miejsce z zależnością od `goldmark`). Renderuje
każde wejście przez `gomdgo` i `goldmark`, normalizuje oba wyniki (`internal/htmlnorm`) i liczy zgodne.
Dla przykładów specyfikacji podaje też zgodność każdego z parserów ze specyfikacją.

```sh
cd tools/compare
go run . -spec ../../testdata/spec/commonmark-0.31.2.txt -spec ../../testdata/spec/gfm-0.29.txt \
    -out ../../out/compare ../../testdata/corpus/*.md
```

Normalizacja uznaje za nieistotne: białe znaki przy znacznikach blokowych i serie białych znaków poza `<pre>`,
kolejność i zapis atrybutów, `<br />` wobec `<br>`, znak zapisany wprost albo odwołaniem znakowym. Jej poprawność
potwierdza pomiar: `goldmark` po normalizacji zalicza 652 z 652 przykładów CommonMark.

Dwa tryby porównania:

- zwykły: `goldmark` z `html.WithUnsafe()`, `gomdgo` z `Config{RawHTML: RawHTMLPass, AnyScheme: true}`, bo tego
  oczekują przykłady specyfikacji; dla przykładów CommonMark oba parsery są bez rozszerzeń (`Disable: GFM`),
  dla rozdziałów rozszerzeń GFM i dla korpusu własnego oba je mają. Odniesienie zapisuje wtedy wyrównanie kolumn w atrybucie `align`
  (`-refalign=attribute`, domyślnie); z `-refalign=style` odniesienie ma ustawienia domyślne, a `gomdgo`
  opcje zgodności `SingleTilde` i `TableAlignStyle` (ADR 0008);
- `-safe`: `goldmark` z ustawieniami domyślnymi, `gomdgo` z `Config{RawHTML: RawHTMLOmit}`; komentarz, który
  `goldmark` wstawia w miejscu pominiętego HTML, jest usuwany przed normalizacją. Zgodności ze specyfikacją
  w tym trybie się nie liczy.

Polityki domyślnej `gomdgo` (`RawHTMLEscape`) nie da się porównać z `goldmark`, bo ten jej nie ma.

## Pomiary

Wyniki zapisujemy tutaj z datą, wersją i sposobem pomiaru. CommonMark i GFM: `go test -v -run TestSpec ./markdown`,
porównanie co do bajta. Zgodność z `goldmark`: `tools/compare` na przykładach obu specyfikacji (676 wejść),
po normalizacji.

| Data | Commit | CommonMark | GFM | Zgodność z `goldmark` | Uwagi |
|---|---|---|---|---|---|
| 2026-11-21 | `98bd706` (etap 0) | 80 / 652 | 1 / 24 | 88 / 676 (13,0%), `goldmark` v1.8.7 | zaślepka `Render` bez parsera: wynik przypadkowy, poziom zerowy miary; fuzzing 20 s (2,9 mln wywołań) bez błędu |
| 2026-11-21 | `c8733bd` (etap 1) | 343 / 652 | 2 / 24 | 345 / 676 (51,0%) na przykładach specyfikacji; korpus własny 4 / 4; `goldmark` v1.8.7 | struktura bloków bez treści w wierszu; rozdziały Tabs, Precedence, Indented code blocks, Blank lines, Block quotes, List items i Lists zaliczone w całości (124 / 124), w pozostałych rozdziałach blokowych brakuje tylko przykładów wymagających treści w wierszu; fuzzing łącznie 125 s bez błędu |
| 2026-11-21 | `4012d0e` (etap 2) | **652 / 652** | 2 / 24 | 654 / 676 (96,7%) na przykładach specyfikacji, w tym CommonMark 652 / 652; korpus własny 6 / 6; `goldmark` v1.8.7 | treść w wierszu; K1 spełnione przy porównaniu co do bajta; brakujące 22 przykłady to rozszerzenia GFM (etap 4); fuzzing łącznie 215 s (ok. 5 mln wywołań w ostatnim przebiegu) bez błędu |
| 2026-11-21 | `949a0b9` (etap 3) | 652 / 652 | 2 / 24 | tryb zwykły: 654 / 676 (96,7%), CommonMark 652 / 652, korpus 6 / 6; tryb `-safe`: CommonMark 648 / 652 (99,4%), korpus 6 / 6; `goldmark` v1.8.7 | API z ADR 0005, polityka surowego HTML, lista schematów, identyfikatory nagłówków, niepoprawny UTF-8 (ADR 0004); 4 różnice trybu bezpiecznego to wpis 1 w `differences.md`; fuzzing łącznie 315 s, od tego etapu ze sprawdzianem bezpieczeństwa (7 mln wywołań w ostatnim przebiegu), bez błędu |
| 2026-11-21 | `07e16d4` (etap 4) | 652 / 652 | **24 / 24** | tryb zwykły, 683 wejścia (676 przykładów + 7 plików korpusu): 681 (99,7%) z `-refalign=attribute`; 681 (99,7%) z `-refalign=style`, czyli odniesienie domyślne wobec `gomdgo` z opcjami zgodności (bez nich 680); tryb `-safe`: 677 (99,1%); `goldmark` v1.8.7 | lista schematów z `tel`; rozszerzenia GFM (domyślnie włączone, `Config.Disable` je wyłącza), opcje zgodności i limit dopełniania tabel (ADR 0007, 0008); CommonMark mierzony z `Disable: GFM`; K2 spełnione przy porównaniu co do bajta; wszystkie różnice opisane w `differences.md` (wiersze 1–8); `TestPathological` ma 80 przypadków; fuzzing łącznie 465 s, bez błędu |
| 2026-11-21 | `9e0d2e1` (etap 5) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%); tryb `-safe` 677 / 683 | punkty rozszerzeń (ADR 0009), publiczne drzewo `Document.Walk` (ADR 0010), bloki uwag i przypisy (ADR 0011); żadne z nich nie zmienia wyniku przy ustawieniach domyślnych; `TestPathological` ma 92 przypadki; fuzzing łącznie 615 s, także z punktami rozszerzeń, blokami uwag i przypisami, bez błędu |
| 2026-11-21 | `9c8577b` (etap 6, część 1) | 652 / 652 | 24 / 24 | przykłady specyfikacji i korpus własny: 681 / 683 (99,7%), tryb `-safe` 677 / 683; dokumenty rzeczywiste: 122 / 123 (99,2%), tryb `-safe` 123 / 123 | K7 zmierzone: stosunek czasu 0,42–0,72 wobec `goldmark` (sekcja „Wydajność”); K9: generator pakietu dowodów; komórki dopełnione bez wyrównania (ADR 0007); fuzzing: przebiegi 30 min (125,9 mln wywołań) i 60 min (127,1 mln wywołań, 2026-11-22) na 4 rdzeniach oraz 8 h (3366,9 mln wywołań, 2026-11-22, osobna sesja), bez błędu; łącznie 34 815 s (9 h 40 min), pomiar pośredni (ADR 0012) |
| 2026-11-23 | `6d8acc7` (kod biblioteki jak w `9c8577b`) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%); dokumenty rzeczywiste 122 / 123 | **fuzzing do K5 (ADR 0012): 24 h 0 min bez błędu**, 1336,8 mln wywołań, 4860 wejść w korpusie; `FuzzRender` z binarki skompilowanej krzyżowo (linux/amd64), Synology DS224+ (Intel J4125), 3 procesy robocze, start 2026-11-22 11:44, koniec 2026-11-23 11:44; odczyt wyniku 2026-11-24; K5 spełnione dla tego kodu biblioteki, każda jego zmiana zeruje licznik |
| 2026-11-24 | `681d498` (zmniejszenie pamięci) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | węzeł drzewa 288 → 128 bajtów dla treści w wierszu, rezerwacja bufora wyniku: pamięć na dokumencie 260 kB 13,05 → 8,05 MB, czas 4,11 → 3,34 ms; wynik identyczny co do bajta z poprzednią wersją na 4048 plikach; zmiana kodu biblioteki, więc licznik K5 od nowa: fuzzing lokalny 90 s (13,4 mln wywołań) bez błędu, przebieg 24 h na Synology DS224+ rozpoczęty 2026-11-24 19:53 (wynik do dopisania) |
| 2026-11-25 | po `fe0e929` (język bloku kodu bez rozróżniania wielkości liter, ADR 0018) | 652 / 652 | 24 / 24 | bez zmian | `Config.CodeBlocks` porównuje język bez rozróżniania wielkości liter, na prośbę właściciela przy kolorowaniu składni w `gohighlightgo`; zmiana kodu biblioteki, więc licznik K5 od nowa (przebieg z 2026-11-24 dotyczy poprzedniego kodu): fuzzing lokalny 120 s bez błędu; przebieg 24 h do powtórzenia na kandydacie do wydania |
| 2026-11-30 | `bc9ca36` (wzory, ADR 0019) | 652 / 652 | 24 / 24 | bez zmian | `Config.Math`: `$…$`, `$$…$$` i blok `math` oddawane funkcji wywołującego; 99 przypadków w `TestPathological` (7 nowych); zmiana kodu biblioteki, więc licznik K5 od nowa: fuzzing lokalny 15 min, 4 procesy robocze, 78,1 mln wywołań bez błędu. Odczytany wynik przebiegu z 2026-11-24 (kod biblioteki z `681d498`, Synology DS224+, 3 procesy robocze, z instrumentacją pokrycia): 24 h 0 min bez błędu, 1417,1 mln wywołań, korpus 4860 → 4898 wejść; to pomiar pośredni, bo kod zmienił się potem dwa razy (ADR 0018 i 0019). Przebieg 24 h do K5 na `bc9ca36` zlecony 2026-11-30 w kolejce stacji M5 Pro (darwin/arm64, 10 procesów roboczych, korpus startowy 6391 wejść z obu wcześniejszych przebiegów); wynik do dopisania |
| 2026-12-03 | `bc9ca36` (kod biblioteki bez zmian do `6409c5b`) | – | – | – | **kampania fuzzingu K5** na stacji M5 Pro (Mac mini, Apple M5 Pro, 15 rdzeni, go1.26.6 darwin/arm64), binarka z instrumentacją pokrycia, 10 procesów roboczych: `FuzzRender` 24 h czasu zegarowego (2026-12-02 10:50 – 2026-12-03 10:50) = 240 godzin pracy rdzeni, 21 961 501 777 wywołań, 3634 nowe wejścia, bez błędu. **K5 spełnione** na kodzie biblioteki z `bc9ca36`; `docs/test-log.md` |
| 2026-12-16 | po `6409c5b` (kod w wierszu po niesparowanej serii `) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | błąd zgłoszony z fuzzingu w `gosformgo` (gomdgo jako wyrocznia): `backtickCloser` w przebiegu, który znalazł zamknięcie, nadpisywał zapamiętane położenie ostatniej serii danej długości wcześniejszym, więc późniejszy kod w wierszu (np. ``` ```a ``b`c`` `d` ```) zostawał tekstem; poprawka: położenie zapisujemy tylko w przód. Nowe testy: `TestCodeSpansBeyondSpec` i `TestLookaheadMemo` (każdy tekst do 17 znaków z ` i liter, do 9 z dolarami, do 8 z mieszanki: wyszukiwanie z pamięcią daje to samo co bez niej; wykrywa dawny błąd) oraz fuzzer `FuzzLookaheadMemo`. `FuzzRender` sprawdza tylko bezpieczeństwo i poprawność kodowania wyniku, nie zgodność, dlatego 240 godzin rdzenia go nie znalazło. Zmiana kodu biblioteki, więc licznik K5 od nowa |
| 2026-12-16 | `e3e80b2` + poprawka tabel | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | kampania na `e3e80b2` na stacji M5 Pro (6 + 6 procesów, 4 h, z korpusem startowym z kampanii na `bc9ca36`): `FuzzRender` 24 godziny rdzenia, 2,38 mld wywołań, `FuzzLookaheadMemo` 24 godziny rdzenia, 4,42 mld wywołań, bez błędu; `docs/test-log.md`. Pomiar pośredni, bo tego samego dnia przyszło drugie zgłoszenie z `gosformgo`: wiersz tabeli zakończony ukośnikiem (bez końcowego `|`) gubił ostatnią komórkę, a taki wiersz nagłówka nie dawał tabeli (`splitTableRow` w `gfm.go`: ukośnik przeskakiwał koniec wiersza); poprawka: ukośnik na końcu zostaje w komórce, wynik zgodny z `goldmark`; trzy przypadki w `TestTablesBeyondSpec`. Zmiana kodu biblioteki, więc licznik K5 od nowa |
| 2026-12-17 | `8bf5046` (obie poprawki z 2026-12-16; v0.2.0) | – | – | – | **kampania fuzzingu K5** na stacji M5 Pro (go1.26.6 darwin/arm64, binarka z instrumentacją pokrycia, 6 + 6 procesów, 4 h, 2026-12-16 21:52 – 2026-12-17 01:52, z korpusem startowym z kampanii na `e3e80b2`): `FuzzRender` 24 godziny rdzenia, 2,39 mld wywołań, 19 nowych wejść; `FuzzLookaheadMemo` 24 godziny rdzenia, 4,42 mld wywołań, 3 nowe wejścia; bez błędu. **K5 spełnione** na kodzie biblioteki z `8bf5046`; wydanie v0.2.0 z podpisanym znacznikiem; `docs/test-log.md` |
| 2026-12-17 | po `1a0c5e6` (fuzzer różnicowy, trzy poprawki) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | nowy fuzzer `FuzzDifferential` w `tools/compare` (wynik `gomdgo` i `goldmark` po normalizacji). Rozpoznanie w trybie zapisu różnic: 13 przebiegów po 60–115 s na Macu właściciela (`-parallel 2`). Ocena każdej klasy według tekstu specyfikacji dała 31 nowych wierszy w `docs/differences.md` (9–39; w większości `goldmark` odbiega od CommonMark 0.31.2 albo GFM) i trzy błędy `gomdgo`: autolink `www.` z domeną bez kropki (`www.example`; GFM: po `www.` poprawna domena z kropką), brak reguły sumy podzielnej przez 3 dla tyld przy `Config.SingleTilde` (`~~a~b`; opcja ma dawać zachowanie odniesienia), wcięcie pozycji listy w wierszu z samych odstępów w bloku kodu z płotem (`- ```\n  a\n    \n`). Poprawki z testami (`TestAutolinks`, `TestCompatibilityOptions`, `TestBlankLinesInContainers`) zmieniły kod biblioteki, więc K5 trzeba powtórzyć przed v0.2.1 |
| 2026-12-18 | `f36424e` (v0.2.1) | – | – | – | **kampania fuzzingu K5** na stacji M5 Pro (go1.26.6 darwin/arm64, binarka z instrumentacją pokrycia, 4 + 4 + 4 procesy, 6 h, 2026-12-18 00:45 – 06:45, z korpusem startowym z kampanii na `8bf5046`): `FuzzRender` 24 godziny rdzenia, 2,45 mld wywołań, 44 nowe wejścia; `FuzzLookaheadMemo` 24 godziny rdzenia, 4,21 mld wywołań, 1 nowe wejście; bez błędu. **K5 spełnione** na kodzie biblioteki z `f36424e`. `FuzzDifferential` zatrzymał się po 14 s na różnicy z wiersza 34 (`* A\n\n  *\n\n  0`, filtr zbyt wąski). Dalsze krótkie przebiegi na Macu właściciela (do 2 min, `-parallel 2`) dały kolejne 14 różnic; żadna nie była błędem `gomdgo`: nowe wiersze 40–47 `docs/differences.md` i nowe przykłady w wierszach 13, 19, 23, 30, 34, 39, ostatni przebieg 115 s bez różnicy; `docs/test-log.md` |
| 2026-12-24 | po `b42384d` (poprawki z przeglądu kodu) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | przegląd `_reviews/gomdgo.md` (16 zgłoszeń) sprawdzony na kodzie. Poprawione w bibliotece z testami, które na starym kodzie nie przechodzą: odnośniki powrotne przypisów przy odwołaniu z treści przypisu zapisanego później (`TestFootnotes`), koniec wiersza po bloku HTML jako tekście w liście zwartej (`TestRawHTMLPolicy`), zwijanie w etykiecie tylko spacji, tabulatorów i końców wierszy (`TestReferenceDefinitions`), tabulator w schemacie adresu (`TestSchemes`); w narzędziach: `tools/evidence` (porażka kompilacji pakietu, kreski w tabeli, stan drzewa roboczego przy braku git, wynik wymagania według wagi), `tools/compare` (`-refalign`, powtórzony plik), `internal/cli` (`-o -`), `cmd/gomdgo-full` (wynik `ok` z `gohighlightgo`). Nieuzasadnione: domena adresu e-mail (GFM dopuszcza `_` i `-`), `<script/>` jako blok HTML typu 1 (specyfikacja wymaga odstępu, `>` albo końca wiersza; wiersz 23), `<pre/>` w `htmlnorm` (w HTML5 otwiera `pre`). Krótkie przebiegi `FuzzDifferential` (do 2 min, `-parallel 2`) dały 9 różnic: nowe przykłady w wierszach 27, 30, 35, 41 i 42 oraz wiersz 48 (wyróżnienie w ścieżce autolinku: tekst GFM wskazuje na `goldmark`, pytanie 11 w `docs/adr/open-questions.md`); ostatni przebieg 115 s bez różnicy. Kod biblioteki się zmienił, więc K5 trzeba powtórzyć |
| 2026-12-24 | po `4ad75cc` (autolinki przed wyróżnieniami, ADR 0022) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | rozszerzone autolinki `www.` i `schemat://` rozpoznawane przed łączeniem ograniczników w pary, więc `_` i `*` w ścieżce należą do adresu (`…/pkg/__init__.py`); e-mail po wyróżnieniach jak dotąd. Testy: nowe przypadki w `TestAutolinksBeyondSpec` (2 z 4 nie przechodzą na starym kodzie, 2 pilnują wyróżnienia wokół adresu i adresów e-mail) i trzy w `TestPathological`. `FuzzDifferential` bez filtra wiersza 48: 115 s bez różnicy (wiersz 48 usunięty; przy okazji wiersz 22 dostał segment domeny dłuższy niż 63 znaki); `FuzzRender` 110 s bez błędu. K7, `BenchmarkCorpus` na Macu właściciela (M4, `-benchtime 2s -count 5`, mediana): przykłady 0,849 ms (`goldmark` 2,379 ms, przewaga 64,3%), korpus 0,155 ms (0,348 ms, 55,4%), duży dokument 7,22 ms (15,10 ms, 52,2%); przed zmianą korpus 0,142 ms i duży dokument 6,90 ms. Kod biblioteki się zmienił, więc K5 trzeba powtórzyć |
| 2026-12-24 | po `efd549d` (domena adresu e-mail) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | odpowiedź PGX na przegląd poprawek: wszystkie przyjęte; nowa uwaga: `a@.b.c` i `a@foo..com` dostawały odnośnik, choć GFM wymaga niepustych segmentów domeny e-mail. Poprawione w `emailAt` z testem (`TestAutolinksBeyondSpec`, nie przechodzi na starym kodzie); wiersz 22 `docs/differences.md` już tych przykładów nie wymienia jako zgodnych ze specyfikacją. Kampania K5 na `efd549d` przerwana po ok. 38 min i zlecona od nowa na kodzie z tą poprawką |
| 2026-12-24 | po `ceff21a` (domena adresu e-mail z powrotem) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | wycofana zmiana `emailAt` z `b69f037`: jej uzasadnienie („separated by periods”) nie występuje w `testdata/spec/gfm-0.29.txt` (zauważył PGX, sprawdzone w pliku), a dosłowna lista reguł dla adresów e-mail dopuszcza kropki w dowolnym miejscu domeny. `a@.b.c` i `a@foo..com` znów są odnośnikami, jak do `efd549d`; test w `TestAutolinksBeyondSpec` przypina to zachowanie, a wiersz 22 `docs/differences.md` opisuje różnicę z `goldmark` (przy okazji domena dłuższa niż 256 znaków zamiast segmentu, nowy wiersz 50: część lokalna adresu e-mail dłuższa niż 64 znaki, oraz tabulator w znaczniku zadania w wierszu 47; `FuzzDifferential` 115 s bez różnicy). Kod biblioteki (poza komentarzem) jest jak w `efd549d`; kampania K5 na `b69f037` przerwana i zlecona od nowa |
| 2026-12-25 | `7762d50` (v0.2.2) | 652 / 652 | 24 / 24 | bez zmian: 681 / 683 (99,7%) | K5: kampania na P16 (linux/amd64, i9-13980HX) 2026-12-25 00:06–06:06, oba fuzzery równocześnie po 8 procesów, 24 godziny rdzenia każdy (6 h × 8 × 8/16): `FuzzRender` 1 916 721 251 wykonań, 3 427 nowych wejść, `FuzzLookaheadMemo` 3 712 811 156 wykonań, 312 nowych, bez błędu (`docs/test-log.md`). Wydana v0.2.2 |

Pomiar samego odniesienia, 2026-11-21, `goldmark` v1.8.7, po normalizacji: CommonMark 652 / 652; rozszerzenia GFM
22 / 24. Dwa odstępstwa od specyfikacji GFM są zapisane w `differences.md` jako zapowiedziane różnice.

## Dokumenty rzeczywiste

Korpus własny jest pisany pod wymagania, więc nie zastąpi dokumentów pisanych przez ludzi w innym celu. Dopóki
nie ma dokumentów odbiorców, rolę tę pełnią pliki Markdown z projektów rodziny: `../gopdfgo`, `../gomermaidgo`
i samo `gomdgo` (dokumentacja, decyzje, wymagania, przeglądy), bez katalogów `testdata`, `tests`, `out` i kopii
roboczych, po odrzuceniu plików o identycznej treści. Pliki nie są kopiowane do repozytorium; listę podaje się
do `tools/compare` jako argumenty.

Pomiar z 2026-11-21, `goldmark` v1.8.7, 123 dokumenty, 948 kB:

| Tryb | Identyczne | Różnice |
|---|---|---|
| zwykły (`-refalign=attribute`) | 122 (99,2%) | `0033-tagged-pdf.md`: `<title>` w zdaniu, filtr znaczników (wiersz 3 w `differences.md`) |
| zwykły, odniesienie domyślne i opcje zgodności (`-refalign=style`) | 122 (99,2%) | ta sama |
| bezpieczny (`-safe`) | 123 (100%) | brak |

Przed tym pomiarem identycznych było 121: drugą różnicą było wyrównanie w dopełnionych komórkach tabeli
(README jednego z projektów). Specyfikacja tego nie rozstrzyga, więc przyjęliśmy zachowanie odniesienia
(wiersz 4 w `differences.md`, ADR 0007). Pomiar nie wykrył błędu w `gomdgo`.

## Wydajność (K7)

```sh
cd tools/compare
go test -run xxx -bench BenchmarkCorpus -benchtime 2s -count 5 .
GOMDGO_BENCH_FILES="$(cat lista-plików.txt)" go test -run xxx -bench BenchmarkCorpus .   # zestaw extra
```

Oba parsery mają ustawienia z porównania różnicowego. Wynik podajemy jako **przewagę `gomdgo` w procentach**:
`(goldmark − gomdgo) / goldmark × 100%` dla miar, w których mniej znaczy lepiej (czas, pamięć, liczba alokacji,
rozmiar wyniku, rozmiar kodu). Wartość dodatnia oznacza, że `gomdgo` wypada lepiej, ujemna, że gorzej. Tak samo
zapisujemy porównania w `README.md`.

Pomiar z 2026-11-24, kod biblioteki po zmniejszeniu węzła drzewa (commit `681d498`), Apple M-series
(10 rdzeni), Go 1.26.6, `goldmark` v1.8.7, `-benchtime 2s -count 5`, mediana, średnie obciążenie maszyny 3–4,
rozrzut między przebiegami poniżej 3%:

| Zestaw | Miara | `gomdgo` | `goldmark` | Przewaga `gomdgo` |
|---|---|---:|---:|---:|
| spec: 652 przykłady CommonMark, osobno | czas | 0,45 ms | 1,30 ms | **+65,3%** |
| | pamięć | 1,18 MB | 4,43 MB | +73,4% |
| | alokacje | 12 718 | 18 461 | +31,1% |
| | rozmiar wyniku | 27 572 B | 27 444 B | −0,5% |
| corpus: 7 plików korpusu własnego, osobno | czas | 0,081 ms | 0,184 ms | **+56,0%** |
| | pamięć | 0,195 MB | 0,266 MB | +26,7% |
| | alokacje | 1 520 | 1 753 | +13,3% |
| | rozmiar wyniku | 8 725 B | 8 888 B | +1,8% |
| large: jeden dokument 258 kB | czas | 3,77 ms | 7,84 ms | **+51,9%** |
| | pamięć | 9,50 MB | 10,57 MB | +10,1% |
| | alokacje | 65 886 | 74 992 | +12,1% |
| | rozmiar wyniku | 395 400 B | 403 550 B | +2,0% |

K7 wymaga czasu najwyżej 2× `goldmark`, czyli przewagi nie mniejszej niż −100%; we wszystkich zestawach przewaga
jest dodatnia. Zestawu extra (123 dokumenty rzeczywiste) po tej zmianie nie mierzyliśmy.

Pomiar poprzedni, 2026-11-22, kod biblioteki jak w `9c8577b` (węzeł drzewa 288 bajtów): czas 0,52 / 0,091 /
4,98 ms (przewaga +58,0%, +49,6%, +40,9%), pamięć 1,53 / 0,290 / 13,45 MB (przewaga +65,4%, −9,2%, −27,9%);
zestaw extra: czas 9,36 ms wobec 15,91 ms (+41,2%), pamięć 21,58 MB wobec 18,58 MB (−16,1%), alokacje 78 223
wobec 101 696 (+23,1%), rozmiar wyniku 1 202 562 B wobec 1 204 674 B (+0,2%).

Zmniejszenie pamięci (2026-11-24): profil alokacji pokazał, że 68% pamięci zajmują węzły drzewa, każdy po
288 bajtów niezależnie od rodzaju. Pola potrzebne tylko blokom (lista, ogrodzenie, tabela, wiersze źródła)
przeszły do osobnej struktury `blockData`, przydzielanej razem z węzłem bloku; węzeł treści w wierszu ma teraz
128 bajtów. Bufor wyniku jest rezerwowany z góry (1,5× długość źródła). Skutek na dokumencie 260 kB z
`BenchmarkRivals`: 13,05 → 8,05 MB (−38%), czas 4,11 → 3,34 ms. Wynik HTML starej i nowej wersji jest identyczny
co do bajta na 4048 plikach (korpus fuzzingu, korpus własny, teksty specyfikacji, dokumenty sklejone) w czterech
zestawach flag. Zmiana dotyczy kodu biblioteki, więc licznik K5 biegnie od nowa (ADR 0012).

Rozmiar wyniku to miara `out-bytes` w wyniku wzorca: łączna liczba bajtów HTML dla zestawu. W zestawach z tabelami
część różnicy bierze się z zapisu wyrównania (`gomdgo` atrybutem `align`, odniesienie atrybutem `style`,
`differences.md`); pozostałych źródeł różnicy w bajtach nie rozbieraliśmy, bo porównanie różnicowe działa na
wyniku znormalizowanym.

Pomiar z 2026-11-21 był robiony przy fuzzingu na 4 rdzeniach w tle i dał przewagę czasu 58%, 42%, 28% i 35%;
obciążenie zaniżało wynik `gomdgo`. Dokumenty rzeczywiste nie są w repozytorium i zmieniają się, stąd zmienny
rozmiar zestawu extra.

Rozmiar kodu, pomiar z 2026-11-22, liczby `gomdgo` z 2026-11-24 (wiersze i bajty plików `*.go` bez testów; przyrost binarki to program
„stdin → HTML” z GFM, `-ldflags="-s -w"`, macOS arm64, minus ten sam program bez parsera):

| Miara | `gomdgo` | `goldmark` | Przewaga `gomdgo` |
|---|---:|---:|---:|
| wiersze kodu biblioteki | 3 586 | 13 293 | +73,0% |
| bajty kodu biblioteki | 99 629 | 461 450 | +78,4% |
| pliki | 14 | 53 | +73,6% |
| przyrost binarki | 466 kB | 1 289 kB | +63,8% |

## Porównanie z innymi bibliotekami Go

Poza parserem odniesienia są w Go dwie znane biblioteki Markdown: `gomarkdown/markdown` i jego przodek
`blackfriday` v2. Nie są kryterium (K3 i K7 liczymy tylko wobec `goldmark`); zestawienie służy do `README.md`.
Wszystkie biblioteki uruchamiamy przez publiczne API jako czarne skrzynki (`provenance.md`).

```sh
cd tools/compare
go test -v -run TestRivalsSpec .                                  # zgodność ze specyfikacją
go test -run xxx -bench BenchmarkRivals -benchtime 2s -count 5 .  # czas, pamięć, rozmiar wyniku
GOMDGO_DUMP=/jakiś/katalog go test -run TestDumpRivals .          # wyniki HTML do ręcznej analizy
```

Pomiar z 2026-11-24: `gomdgo` po zmniejszeniu węzła drzewa (commit `681d498`), `goldmark` v1.8.7,
`gomarkdown/markdown` v0.0.0-20261123200727-167101872811, `blackfriday` v2.1.0, Go 1.26.6, macOS arm64. Mediana
z 5 przebiegów po 2 s; obciążenie maszyny 2–4, rozrzut między przebiegami poniżej 2%. Przebieg przy obciążeniu
7–9 dał rozrzut do 40% i został odrzucony.

| Miara | `gomdgo` | `goldmark` | `gomarkdown` | `blackfriday` |
|---|---:|---:|---:|---:|
| przykłady CommonMark 0.31.2, bez rozszerzeń | 652 / 652 | 652 / 652 | 353 / 652 | 307 / 652 |
| przykłady CommonMark 0.31.2, z rozszerzeniami | 642 / 652 | 649 / 652 | 380 / 652 | 332 / 652 |
| wiersze kodu wkompilowane w program | 3 586 | 12 850 | 10 719 | 7 911 |
| przyrost binarki | 466 kB | 1 289 kB | 1 161 kB | 847 kB |
| zależności w `go.mod` | brak | brak | 2 (nie trafiają do programu z samym parserem) | brak |
| spec: czas | 0,459 ms | 1,300 ms | 1,495 ms | 1,058 ms |
| spec: pamięć | 1,18 MB | 4,43 MB | 5,31 MB | 5,05 MB |
| corpus: czas | 0,082 ms | 0,188 ms | 0,150 ms | 0,107 ms |
| corpus: pamięć | 0,195 MB | 0,273 MB | 0,207 MB | 0,345 MB |
| large (260 kB): czas | 3,34 ms | 7,47 ms | 5,81 ms | 4,49 ms |
| large (260 kB): pamięć | 8,05 MB | 10,25 MB | 6,96 MB | 13,50 MB |
| large (260 kB): rozmiar wyniku | 391 320 B | 401 460 B | 368 519 B | 362 699 B |

Przewaga `gomdgo`, `(inna − gomdgo) / inna × 100%`:

| Zestaw | Miara | wobec `goldmark` | wobec `gomarkdown` | wobec `blackfriday` |
|---|---|---:|---:|---:|
| spec | czas | +64,7% | +69,3% | +56,6% |
| | pamięć | +73,4% | +77,8% | +76,7% |
| corpus | czas | +56,6% | +45,4% | +24,0% |
| | pamięć | +28,5% | +5,9% | +43,5% |
| large | czas | +55,3% | +42,5% | +25,6% |
| | pamięć | +21,4% | −15,8% | +40,3% |
| rozmiar | wiersze kodu | +72,1% | +66,5% | +54,7% |
| | przyrost binarki | +63,8% | +59,9% | +45,0% |

Przed zmniejszeniem węzła (ten sam dzień, kod jak w `9c8577b`) `gomdgo` miał na tych zestawach: czas 0,487 /
0,095 / 4,11 ms, pamięć 1,53 / 0,290 / 13,05 MB; przewaga pamięci na zestawie large wynosiła wtedy −27,5%
wobec `goldmark` i −87,5% wobec `gomarkdown`.

Uwagi do pomiaru:

- wiersze kodu liczymy tu inaczej niż w tabeli rozmiaru wyżej: tylko pliki pakietów, które program „stdin → HTML”
  faktycznie wciąga (`go list -deps`), stąd 12 850 wierszy `goldmark` zamiast 13 293;
- wiersz „z rozszerzeniami” mierzy każdą bibliotekę w ustawieniu typu GFM, w którym część przykładów CommonMark
  celowo daje inny wynik (tabele, autolinki, filtr znaczników);
- `gomarkdown` i `blackfriday` w próbie z 2026-11-24 przepuszczają domyślnie `<script>` i adres `javascript:`;
  `gomdgo` zapisuje znacznik jako tekst i usuwa adres, `goldmark` pomija znacznik i usuwa adres;
- zestaw large w `BenchmarkRivals` to pliki korpusu bez 003 i 004 sklejone 60 razy. `BenchmarkCorpus` (K7) skleja
  je z plikiem 004 i tego zestawu nie wolno używać do `gomarkdown`: plik 004 zawiera niezamknięte ogrodzenie kodu
  w cytacie (`> ```), po którym następuje wiersz bez znaku `>`. Według CommonMark blok kodu kończy się razem
  z cytatem. `gomarkdown` szuka zamknięcia dalej, poza cytatem: gdy w dokumencie jest później jakiekolwiek
  ogrodzenie, cała treść pomiędzy staje się kodem. W dokumencie sklejonym 50 razy 25 kopii wychodziło jako kod
  (150 nagłówków `<h1>` zamiast 300, wynik 313 kB zamiast 395 kB), a pomiar pokazywał `gomarkdown` jako
  szybszy o 20% od ówczesnego `gomdgo`. Najmniejsze wejście: `> ```⏎abc⏎⏎# Nagłówek⏎⏎> ```⏎⏎koniec` (⏎ to nowy wiersz); `gomdgo`
  i `goldmark` oddają nagłówek, `gomarkdown` zamienia go w kod;
- pozostałe różnice rozmiaru wyniku to różnice dialektu: `gomarkdown` i `blackfriday` nie robią pól wyboru
  w listach zadań, nie zamieniają `www.example.com` na odnośnik i inaczej zagnieżdżają listy.

## Pakiet dowodów (K9)

```sh
go run ./tools/evidence -o out/evidence.md
```

Narzędzie czyta `requirements/`, odwołania `REQ:` w testach i plikach korpusu, uruchamia `go test -count=1 -json
./...` i zapisuje dla każdego wymagania jego treść, testy i wynik, z datą, commitem i wersją Go. Kończy się
kodem błędu, gdy któreś wymaganie nie ma testu albo test nie przeszedł. Wynik jest poza repozytorium (`out/`),
bo opisuje konkretny przebieg; generuje się go dla commita, który ma być przekazany odbiorcy.

Przebieg z 2026-11-21: 54 wymagania, wszystkie z dowodem; 44 testy, wszystkie przeszły; K1 652 z 652,
K2 24 z 24.
