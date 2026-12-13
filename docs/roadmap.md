# Plan — goxsltgo

Stan 2026-12-12: etap B, kroki 1–5, wydany jako **v0.2.0** (podpisany tag; kampanie fuzzingu `5654cfa` i `638179e` bez błędów). Wcześniej, 2026-12-10: etap A wydany jako **v0.1.0** (podpisany tag, z goxpathgo v0.1.0). Wynik równy `xsltproc` w trzech
warstwach ADR 0002 dla FA(3), FA(2), VAT-UE(5), PIT-11(29) i JPK_V7M(3), poza jedną różnicą z ADR 0003; kampania
fuzzingu `d39f6ce` bez błędów (`docs/test-log.md`). Etap B w toku (ADR 0005, przyjęta): zrobione `xsl:sort`, `xsl:key` z `key()` i `generate-id()`,
`format-number()` z `xsl:decimal-format`, `xsl:strip-space` z `xsl:preserve-space`, `xsl:apply-imports`,
`xsl:attribute-set`, `xsl:namespace-alias` (2026-12-10); po v0.2.0 (2026-12-12) pełne `xsl:number`, `disable-output-escaping`,
`cdata-section-elements`, kodowania, wcięcia co do bajtu jak `xsltproc` (korpus CRD równy w trzech warstwach co do bajtu),
`function-available()`, `element-available()`, arkusz uproszczony i tryb zgodności w przód. Od 2026-12-12 także
`unparsed-entity-uri()` (goxmlgo v0.6.0, ADR 0005 pkt 14): całe XSLT 1.0 jest zrobione. 2026-12-13: zestaw W3C
(przypadki XSLT 1.0) przeciw `xsltproc`, każda różnica wyjaśniona (`docs/conformance.md`); znalezione cztery błędy
poprawione; trzy sprawy z `docs/adr/open-questions.md` pkt 12–14 rozstrzygnięte według norm (decyzja właściciela
z 2026-12-13: `xmlns=""` według węzłów przestrzeni nazw, `current()` we wzorcu jako błąd, `TransformURI`), po nich
żadna różnica nie jest otwarta.

Przed wydaniem **v0.3.0** (pozostałe kroki, zapisane 2026-12-13):

1. kampania fuzzingu bieżącego commitu przez `fuzzboard submit goxsltgo 24h all` (24 h rdzenia na każdy z pięciu
   fuzzerów pakietu `xslt`, stację wybiera `fuzzboard`), wynik w `docs/test-log.md`, nowe
   ziarna do `testdata/fuzz`, czyszczenie pamięci podręcznej fuzzera;
2. README: całe XSLT 1.0 zamiast listy braków (sekcja o słabościach, wiersz 78), wynik zestawu W3C z odsyłaczem do
   `docs/conformance.md` i `docs/results/w3c.md`, `TransformURI` w przykładach, łączny czas wygrzewania w „Status”;
3. ponowny pomiar `tools/compare` tym samym narzędziem (bez ręcznych poprawek liczb) i wpis w `docs/test-log.md`;
4. CHANGELOG: sekcja v0.3.0 z datą, podpisany tag `v0.3.0` (`git tag -v` przed wypchnięciem).

| Etap | Zakres | Szacunek | Stan |
|------|--------|----------|------|
| 0 | **Pomiar**: pobranie arkuszy CRD (FA(3) i porównawczo kilka innych wzorów), spis instrukcji XSLT, funkcji i osi XPath, `xsl:import`/`include`, rozszerzeń (EXSLT, `msxsl`), cech wyniku HTML i CSS; wyrocznia `xsltproc` na przykładowych plikach; raport `docs/results/crd-usage.md` z zakresem etapu A i szacunkiem | 1–2 h | **zrobione 2026-12-07**: korpus 5 wzorów (43 pliki) z manifestem, `tools/crdfetch`, `tools/crdusage`, `tools/oracle`, raport `docs/results/crd-usage.md` |
| A | **Podzbiór XSLT 1.0 wystarczający dla arkuszy CRD** (zakres z pomiaru, `docs/results/crd-usage.md`): pełny parser XPath 1.0; funkcje i osie użyte w CRD (17 funkcji, w tym `document()` przez `Resolver`; osie skrócone i `ancestor::`); 19 elementów XSLT (szablony z dopasowaniem, `apply-templates`, `call-template`, parametry i zmienne z fragmentami drzewa wyniku, `for-each`, `choose`/`if`, `value-of`, `copy-of`, `text`, `attribute`, `number value=`, `import` z pierwszeństwem, scalanie `xsl:output`); wynik `method="html"` jak w `xsltproc`; wynik jak `xsltproc` na korpusie CRD w trzech warstwach ADR 0002 (drzewo wyniku i zapis HTML co do bajtu, wcięcia po normalizacji); reszta daje błąd kompilacji ze stałym kodem | ok. 2 tygodnie (było 2–3) | **zrobione w kodzie 2026-12-07**: kryterium blokujące spełnione (FA(3), FA(2): 24/24 porównania; VAT-UE(5): 3/3), 14 przypadków syntetycznych i 18 błędnych, 33 wymagania z testami (`requirements/`); zakres szerszy niż pomiar (ADR 0003 pkt 3). ADR 0003 przyjęta, porównanie z konkurencją zrobione (`tools/compare`, `docs/methodology.md`, 2026-12-07). Przejście na goxpathgo (ADR 0004) i kampania fuzzingu zrobione; **wydane jako v0.1.0 2026-12-10** |
| | **kamień milowy A: wizualizacja FA(3) jak MF** — `Transform(xml, xsl)` daje HTML z oficjalnego `styl.xsl`; ksefbridge / xml.pro mogą go użyć (arkusz nie ma kodu QR — pomiar 2026-12-07; KOD I/II dokłada wywołujący po transformacji) | | |
| B | **Pełne XSLT 1.0 i XPath 1.0** z testami zgodności (zestaw OASIS / W3C dla XSLT 1.0 i XPath 1.0 — dostępność i licencja do sprawdzenia), `key`, `generate-id`, `sort`, `format-number`/`decimal-format`, `apply-imports`, `strip-space`/`preserve-space`, `attribute-set`, `namespace-alias`, `xsl:number` z `level`/`count`/`from`, `cdata-section-elements`, inne kodowania wyniku, wcięcia co do bajtu (OUT-009). Już w etapie A: tryby, `priority`, `element`/`copy`, `include`, `xsl:message`, metody `xml` i `text`, limity, fuzzery | 6–10 tygodni łącznie z etapem A | po kamieniu A, za zgodą właściciela |

Kolejność jest zależnością: A wymaga zakresu z 0; B rozszerza A. Etap A ma się dać użyć sam (bez B).

## Zasady dla wszystkich etapów

- **bez sieci**: `xsl:import` / `xsl:include` / `document()` rozwiązuje wywołujący (`Resolver` z wbudowanymi
  plikami); domyślnie odmowa. Arkusze CRD importują pliki po `http://crd.gov.pl/…` — wbudowujemy je;
- **bezpieczeństwo**: limity czasu, głębokości rekursji szablonów i rozmiaru wyniku; brak rozszerzeń
  wykonujących kod;
- **determinizm**: ten sam XML i XSL dają ten sam wynik bajt w bajt;
- porównania z konkurencją według reguły rodziny (wsad, metodologia, surowe wyniki w repozytorium).
