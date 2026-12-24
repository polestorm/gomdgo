# 0022 Rozszerzone autolinki przed wyróżnieniami

Status: przyjęta · 2026-12-24 (decyzja właściciela: „to błąd, poprawić”; zamyka pytanie 11 z
`open-questions.md`)

## Kontekst

Do v0.2.1 `gomdgo` rozpoznawał rozszerzone autolinki (GFM 0.29, rozdział 6.9) po połączeniu ograniczników
wyróżnień w pary, w węzłach tekstu, które zostały. Para `_…_`, `__…__` albo `*…*` w ścieżce adresu stawała się
więc wyróżnieniem i ucinała adres: `https://github.com/a/b/blob/main/pkg/__init__.py` dawał odnośnik do `…/pkg/`
i pogrubione `init`. Tekst GFM mówi, że po poprawnej domenie do adresu należą wszystkie znaki do spacji albo `<`,
a potem odcinamy końcową interpunkcję (`?`, `!`, `.`, `,`, `:`, `*`, `_`, `~`). Specyfikacja nie ma przykładu
z parą ograniczników w ścieżce, ale tekst jest jednoznaczny i tak samo robi `goldmark`. Różnicę znalazł
`FuzzDifferential` (wiersz 48 `docs/differences.md`, 2026-12-24); przypadek jest częsty w dokumentach
technicznych (pliki Pythona, ścieżki `/_static/`).

## Decyzja

1. Autolinki `www.` oraz `https://`, `http://`, `ftp://` rozpoznajemy po przeglądzie całego tekstu w wierszu
   (odnośniki w nawiasach są wtedy gotowe), ale **przed** łączeniem ograniczników w pary. Szukamy w ciągach
   sąsiednich węzłów tekstu na najwyższym poziomie; serie ograniczników są w tej chwili zwykłymi węzłami tekstu
   na stosie. Seria, która w całości trafiła do adresu, schodzi ze stosu. Treść odnośników i obrazów zostaje bez
   zmian (`[www.a.com](x)` nie daje zagnieżdżonego odnośnika).
2. Serii ograniczników nie dzielimy: adres, który by ją przeciął, pomijamy. Według reguły końcowej interpunkcji
   to się nie zdarza (seria `_`, `*` albo `~` na końcu adresu jest odcinana w całości), ale zabezpieczenie zostaje.
3. Domenę sprawdzamy po odcięciu końcowej interpunkcji, bo ogranicznik zamykający jest teraz częścią tekstu:
   w `_www.a.com_` domeną jest `a.com`, nie `a.com_`.
4. **Adresy e-mail** zostają po wyróżnieniach, jak dotąd: przykład specyfikacji `a.b-c_d@a.b_` (bez odnośnika,
   bo domena kończy się na `_`) wymaga, żeby końcowe `_` należało do domeny, a `x __a@b.com__ y` ma dalej dawać
   pogrubiony odnośnik.
5. Czas liniowy: sprawdzenie, czy ciąg ma `www.` albo `://`, nie kopiuje tekstu; domena niepoprawna nawet bez
   końcowych `.` i `_` jest odrzucana przed przeglądem ścieżki; sprawdzenie przecięcia serii dotyczy tylko
   dwóch węzłów na końcach adresu. Nowe przypadki w `TestPathological`: `delimiters in urls`,
   `urls between delimiters`, `urls without spaces`.

## Skutki

+ adresy z `_` i `*` w ścieżce są całe, zgodnie z tekstem GFM i z `goldmark`; wiersz 48 `docs/differences.md`
  znika;
− dodatkowe przejście po tekście w wierszu: `BenchmarkCorpus` (2026-12-24, Mac właściciela M4, mediana z 5) korpus 0,142 → 0,155 ms,
  duży dokument 6,90 → 7,22 ms; `gomdgo` jest dalej ponad dwa razy szybszy od `goldmark` (K7);
− zmiana kodu biblioteki: przed wydaniem znów 24 godziny rdzenia fuzzingu (K5, ADR 0012).
