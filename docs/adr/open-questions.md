# Pytania otwarte

Numery są stałe; pytania rozstrzygnięte znikają z listy, a decyzja jest w ADR.

- pytanie 1 (przykłady specyfikacji w repozytorium) → rozstrzygnięte, `0002-spec-examples-in-repo.md`;
- pytanie 2 (licencja) → rozstrzygnięte, `0013-licence.md`;
- pytanie 3 (publiczne drzewo dokumentu) → rozstrzygnięte, `0010-document-walk.md`;
- pytanie 4 (wzorzec dla przypisów i bloków uwag) → rozstrzygnięte, `0011-alerts-and-footnotes.md`;
- pytanie 5 (pozycje w źródle) → rozstrzygnięte, `0003-source-positions.md`;
- pytanie 6 (niepoprawny UTF-8 na wejściu) → rozstrzygnięte, `0004-invalid-utf8.md`;
- pytanie 7 (sygnatura `Render`) → rozstrzygnięte, `0005-api-shape.md`;
- pytanie 8 (wybory robocze wykonawcy) → rozstrzygnięte 2026-11-22: właściciel potwierdził wszystkie bez zmian;
  zapis w `0006-safe-output.md`, `0007-extensions.md`, `0009-extension-points.md`, `0011-alerts-and-footnotes.md`;
- pytanie 9 (rozmiar wyniku dla tabel) → rozstrzygnięte, `0008-compat-and-table-limit.md`;
- pytanie 10 (zgodność z plikami wzorcowymi odbiorcy przy rozszerzeniach) → rozstrzygnięte, tamże.

## Pytanie 11: ograniczniki wyróżnienia w rozszerzonym autolinku (2026-12-24)

`gomdgo` rozpoznaje rozszerzone autolinki po przetworzeniu wyróżnień, w węzłach tekstu (`gfm.go`, `autolinks`).
Para `_…_` albo `*…*` w ścieżce adresu staje się więc wyróżnieniem i ucina adres: `www.a.a/_b_` daje odnośnik
`www.a.a/` i `<em>b</em>`. Tekst GFM 0.29 („After a valid domain, zero or more non-space non-`<` characters may
follow”, potem odcięcie końcowej interpunkcji) wskazuje na odnośnik `www.a.a/_b` i znak `_`, tak jak robi
`goldmark`. Specyfikacja nie ma przykładu takiego przypadku. Zmiana oznacza rozpoznawanie autolinku w trakcie
parsowania treści w wierszu, przed stosem ograniczników, czyli zmianę architektury tej części i nowy przebieg
K5. Do decyzji właściciela: zmienić teraz, zmienić przy najbliższej większej paczce czy zostawić z opisem.
Do czasu decyzji różnica jest wierszem 48 `docs/differences.md`.
