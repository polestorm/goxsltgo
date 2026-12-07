# Wymagania: XPath 1.0

Status: przyjęte

Źródło: XPath 1.0 (W3C REC 1999-11-16). Przyjęte w etapie A (2026-12-07, ADR 0001).

Od przejścia na moduł `goxpathgo` (ADR 0004) XPath jest zaimplementowany i szczegółowo testowany tam (wymagania
`XP`, `MOD`, `SAFE`, `API` w `goxpathgo/requirements/`); testy tutaj sprawdzają te wymagania przez procesor.

| Id | Wymaganie |
|---|---|
| XP-001 | Pełna gramatyka XPath 1.0 (rozdz. 3) z rozstrzyganiem niejednoznaczności leksykalnych (3.7): `*` i nazwy operatorów zależnie od poprzedniego tokenu, `div`/`mod`/`and`/`or`, nazwy węzłów a nazwy funkcji i typów węzłów. Błędna składnia daje `xpath-syntax` z przesunięciem. |
| XP-002 | Model danych (rozdz. 5): siedem rodzajów węzłów, porządek dokumentu (atrybuty i węzły przestrzeni nazw po elemencie, przed dziećmi), wartość tekstowa, sąsiednie teksty i CDATA scalone w jeden węzeł. |
| XP-003 | Wszystkie 13 osi (2.2) z testami węzłów (2.3), predykaty z pozycją liczoną w kierunku osi (2.4), skróty `//`, `.`, `..`, `@` (2.5). |
| XP-004 | Porównania (3.4) dla wszystkich par typów, także zbiór–zbiór i zbiór–logiczna; arytmetyka IEEE 754 z NaN, nieskończonościami i `-0`. |
| XP-005 | Konwersje: liczba na napis bez wykładnika i z najmniejszą liczbą cyfr odróżniającą wartość (4.2), napis na liczbę według gramatyki `Number` (inaczej NaN), wartości logiczne (4.3). |
| XP-006 | Wszystkie 27 funkcji biblioteki podstawowej (rozdz. 4) z regułami brzegowymi `substring`, `round`, `translate`, `lang`, `id`; zła liczba argumentów daje `xpath-arity`, nieznana funkcja `xpath-unknown-function`. |
| XP-007 | Wzorce XSLT (XSLT 5.2): tylko osie `child` i `attribute` oraz `//`, `id()` i `key()` z literałem na początku; wyrażenie, które nie jest wzorcem, daje `xpath-pattern`. Priorytet domyślny według XSLT 5.5. |
| XP-008 | Dowolny tekst wyrażenia kończy się wyrażeniem albo błędem `*xpath.Error`, bez paniki (fuzzing). |
