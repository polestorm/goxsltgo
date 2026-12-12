# 0002 Porównanie z wyrocznią `xsltproc` w trzech warstwach

Status: **przyjęta** · 2026-12-07 (decyzja właściciela; zamyka pytanie 9 z `open-questions.md`).

## Kontekst

Arkusze CRD mają `<xsl:output method="html" indent="yes"/>`. Przy `indent="yes"` procesor może dokładać białe
znaki według własnej heurystyki (XSLT 1.0, §16.1, §16.2); specyfikacja jej nie ustala. Porównanie z `xsltproc` co do
bajtu wymagałoby odtworzenia heurystyki libxslt z obserwacji wyjścia (kodu nie czytamy — `docs/provenance.md`),
a porównanie po samej normalizacji białych znaków mogłoby ukryć prawdziwe błędy (np. zgubioną spację między
elementami wierszowymi).

Próba z 2026-12-07 (FA(3), próbka `sprzedaz`) pokazała, że arkusz-nakładka importujący `styl.xsl` i deklarujący
własne `xsl:output` wygrywa pierwszeństwem importu (XSLT 1.0, §2.6.2, §16), także w libxslt, oraz że wynik
`indent="yes"` różni się od `indent="no"` tylko białymi znakami między znacznikami.

## Decyzja

Każdą próbkę porównujemy w trzech warstwach; wyniki wyroczni generuje `tools/oracle` (`testdata/oracle/`):

| Warstwa | Plik oczekiwany | Uruchomienie | Porównanie | Co sprawdza |
|---|---|---|---|---|
| 1. drzewo wyniku | `<próbka>.tree.xml` | nakładka z `method="xml" indent="no"` | **co do bajtu** | silnik XSLT i XPath: szablony, zmienne, `document()`, każdy znak tekstu, w tym spacje między elementami |
| 2. zapis HTML | `<próbka>.noindent.html` | nakładka z `method="html" indent="no"` | **co do bajtu** | serializator `method="html"`: dodawany `<meta>`, atrybuty logiczne, elementy puste, escapowanie, doctype |
| 3. wcięcia | `<próbka>.html` | arkusz bez zmian (`indent="yes"`) | po `Normalize` obu stron; zgodność co do bajtu tylko raportowana | wyłącznie wcięcia |

`Normalize` (w `tools/oracle`, test `TestNormalize`): każdy ciąg białych znaków XML staje się jedną spacją, a spacja
będąca jedynym znakiem między `>` i `<` znika. Jej znane ograniczenie (gubi znaczącą spację między elementami
wierszowymi) pokrywa warstwa 1. `tools/oracle` sprawdza przy każdym przebiegu, że warstwy 2 i 3 xsltproc są równe po
`Normalize`.

W goxsltgo odpowiednikiem nakładki jest nadpisanie `xsl:output` przez wywołującego (API etapu A) albo ta sama
nakładka skompilowana przez nasz procesor; oba sposoby dają porównywalne wyniki.

## Skutki

- Kryterium blokujące v0.1 (ADR 0001): warstwy 1 i 2 równe co do bajtu, warstwa 3 równa po `Normalize`, dla
  wszystkich próbek FA(3) i FA(2).
- Odtworzenie heurystyki wcięć libxslt nie jest warunkiem wydania; zgodność warstwy 3 co do bajtu raportujemy
  i możemy do niej dojść później. *(2026-12-12)* Doszliśmy: wcięcia odtworzone z obserwacji czarnej skrzynki
  (ADR 0005 pkt 12, OUT-009), `TestCorpusOracle` porównuje warstwę 3 co do bajtu. `Normalize` zostaje
  w `tools/oracle` i `tools/compare`, gdzie porównujemy kandydatów, którzy wcięć `xsltproc` nie odtwarzają.
- Trzy zestawy oczekiwanych wyników zamiast jednego (ok. 40 KB na próbkę).
