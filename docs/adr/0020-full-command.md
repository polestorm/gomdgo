# 0020 Polecenie `gomdgo-full`: diagramy, kolorowanie i wzory z wyłączaniem znacznikami

Status: przyjęta · 2026-12-01 (polecenie właściciela; zastępuje punkty 3 i 4 ADR 0015)

## Kontekst

`cmd/gomdgo-mermaid` (ADR 0015) dokładał do polecenia `gomdgo` tylko diagramy. Doszły dwie biblioteki, które
podpina się tak samo: `gohighlightgo` (kolorowanie składni, przez `Config.CodeBlocks`) i `gomathgo` (wzory, przez
`Config.Math`, ADR 0019). Właściciel chce jednego polecenia, w którym wszystkie trzy są podłączone na stałe,
z możliwością wyłączenia każdego przy kompilacji.

Polecenie nie leży w żadnym łańcuchu: `gopressgo` i `gopeekgo` importują bibliotekę `markdown` i mają własne
adaptery. To narzędzie do użycia z wiersza poleceń.

## Decyzja

1. Moduł `cmd/gomdgo-mermaid` zmienia nazwę na `cmd/gomdgo-full` (`github.com/polestorm/gomdgo/cmd/gomdgo-full`).
   Starej ścieżki nikt nie mógł zainstalować przez `go install` (dyrektywa `replace`, ADR 0015), więc zmiana
   nie psuje instalacji u użytkowników.
2. Każdy dodatek to osobny plik z adapterem i znacznikiem kompilacji: `mermaid.go` (`!nomermaid`),
   `highlight.go` (`!nohighlight`), `math.go` (`!nomath`). Plik w `init()` ustawia funkcję, która dopisuje swoje
   wpisy do `cli.Options`; `main.go` woła je w stałej kolejności (diagramy, kolorowanie, wzory), więc blok
   `mermaid` jest rysowany, a nie kolorowany, niezależnie od kolejności `init()`.
3. Domyślnie (`go build`) wkompilowane są wszystkie trzy. Znacznik usuwa adapter razem z biblioteką z binarki.
   `go.mod` modułu i tak wymienia wszystkie trzy biblioteki: Go nie ma zależności opcjonalnych. Moduł główny
   `gomdgo` nadal nie ma sekcji `require`.
4. Kolorowanie: wszystkie języki znane `gohighlightgo`, poza tymi, które mają już funkcję; motyw `auto` (jasny
   albo ciemny według systemu), na papierze jasny. Tak samo jak w `gopeekgo`.
5. Wzory: `formula.MathML` z `Display` z gomdgo. Wzór spoza podzbioru `gomathgo` przerywa polecenie kodem 1
   z wierszem i kolumną, tak jak błędny diagram (ADR 0015, punkt 5). Zachowanie zastępcze (źródło wzoru
   w `<code>`) można dodać flagą, gdy będzie potrzebne.
6. Wersje: `gomermaidgo` v0.1.0, `gohighlightgo` v0.1.2, `gomathgo` na pseudowersji commita `b46580b`, bo nie
   ma jeszcze wydania; po tagu v0.1.0 wpis zastępujemy numerem wersji.
7. Testy dodatku mają ten sam znacznik co dodatek; `TestBuildTags` sprawdza dla każdego układu, że dodatek jest
   obecny dokładnie wtedy, gdy jest wkompilowany. CI puszcza testy bez znaczników, z każdym z osobna i ze
   wszystkimi naraz.
8. Zmiana leży poza kodem biblioteki (ADR 0015, punkt 8): nie zeruje licznika K5.

## Pomiar (2026-12-01, macOS arm64, Go 1.26.6, `-trimpath -ldflags="-s -w"`)

| Znaczniki | Rozmiar |
|---|---:|
| brak (wszystkie trzy dodatki) | 6,89 MB |
| `nomath` | 6,74 MB |
| `nohighlight` | 6,42 MB |
| `nomermaid` | 2,69 MB |
| `nohighlight nomath` (dawne `gomdgo-mermaid`) | 6,27 MB |
| `nomermaid nomath` | 2,53 MB |
| `nomermaid nohighlight` | 2,22 MB |
| `nomermaid nohighlight nomath` | 2,06 MB |
| `cmd/gomdgo` dla porównania | 2,06 MB |

Wzory kosztują ok. 0,15 MB, kolorowanie ok. 0,47 MB, diagramy ok. 4,2 MB. Bez dodatków binarka ma rozmiar
`gomdgo`.

## Skutki

+ jedno polecenie do dokumentów z diagramami, kodem i wzorami; każdy dodatek da się wyłączyć;
+ wszystkie osiem układów sprawdza ten sam zestaw testów;
− polecenie zależy od niewydanej wersji `gomathgo`, dopóki ta nie dostanie tagu;
− nazwa `gomdgo-mermaid` znika; kto budował go z klonu, buduje teraz `gomdgo-full` z `-tags "nohighlight nomath"`.
