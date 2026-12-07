# Plan — goxsltgo

Stan 2026-12-07: etap 0 (pomiar) zrobiony — wynik w `docs/results/crd-usage.md`. Etap A zrobiony w kodzie
(niezatwierdzony commitem): FA(3), FA(2) i VAT-UE(5) dają wynik równy `xsltproc` we wszystkich trzech warstwach
ADR 0002; różnice wobec `xsltproc` poza korpusem: ADR 0003 (przyjęta 2026-12-07). Szacunek etapu B nadal wstępny.

| Etap | Zakres | Szacunek | Stan |
|------|--------|----------|------|
| 0 | **Pomiar**: pobranie arkuszy CRD (FA(3) i porównawczo kilka innych wzorów), spis instrukcji XSLT, funkcji i osi XPath, `xsl:import`/`include`, rozszerzeń (EXSLT, `msxsl`), cech wyniku HTML i CSS; wyrocznia `xsltproc` na przykładowych plikach; raport `docs/results/crd-usage.md` z zakresem etapu A i szacunkiem | 1–2 h | **zrobione 2026-12-07**: korpus 5 wzorów (43 pliki) z manifestem, `tools/crdfetch`, `tools/crdusage`, `tools/oracle`, raport `docs/results/crd-usage.md` |
| A | **Podzbiór XSLT 1.0 wystarczający dla arkuszy CRD** (zakres z pomiaru, `docs/results/crd-usage.md`): pełny parser XPath 1.0; funkcje i osie użyte w CRD (17 funkcji, w tym `document()` przez `Resolver`; osie skrócone i `ancestor::`); 19 elementów XSLT (szablony z dopasowaniem, `apply-templates`, `call-template`, parametry i zmienne z fragmentami drzewa wyniku, `for-each`, `choose`/`if`, `value-of`, `copy-of`, `text`, `attribute`, `number value=`, `import` z pierwszeństwem, scalanie `xsl:output`); wynik `method="html"` jak w `xsltproc`; wynik jak `xsltproc` na korpusie CRD w trzech warstwach ADR 0002 (drzewo wyniku i zapis HTML co do bajtu, wcięcia po normalizacji); reszta daje błąd kompilacji ze stałym kodem | ok. 2 tygodnie (było 2–3) | **zrobione w kodzie 2026-12-07**: kryterium blokujące spełnione (FA(3), FA(2): 24/24 porównania; VAT-UE(5): 3/3), 14 przypadków syntetycznych i 18 błędnych, 33 wymagania z testami (`requirements/`); zakres szerszy niż pomiar (ADR 0003 pkt 3). ADR 0003 przyjęta, porównanie z konkurencją zrobione (`tools/compare`, `docs/methodology.md`, 2026-12-07). Do wydania v0.1: przejście na goxpathgo (ADR 0004), potem kampania fuzzingu wydania |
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
