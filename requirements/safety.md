# Wymagania: bezpieczeństwo i zasoby

Status: przyjęte

| Id | Wymaganie |
|---|---|
| SAFE-001 | Biblioteka nie sięga do sieci ani na dysk: `xsl:import`, `xsl:include` i `document()` idą wyłącznie przez `Options.Resolver`; bez niego albo przy jego błędzie wynik to `xslt-resolve`. |
| SAFE-002 | Zagnieżdżenie wywołań szablonów ograniczone `Options.MaxDepth` (`limit-depth`), liczba węzłów wyniku `Options.MaxOutputNodes` (`limit-output`). |
| SAFE-003 | Anulowanie albo termin kontekstu przerywa transformację w krótkim czasie (`canceled`). |
| SAFE-004 | Dowolny arkusz i dowolny dokument źródłowy kończą się wynikiem albo `*Error`, bez paniki (fuzzing `FuzzCompile`, `FuzzTransformFA3`, `FuzzFormatNumber`, `FuzzStripSpace`). |
| SAFE-005 | Limity `goxpathgo` działają z wartościami domyślnymi: kroki obliczenia wyrażenia, rozmiar zbioru węzłów, długość napisu, zagnieżdżenie wyrażenia, liczba węzłów i głębokość dokumentu (arkusza, źródła, zasobu `document()`). Przekroczenie wraca jako `*Error` z kodem `xpath-limit-*` i miejscem w arkuszu, gdy jest znane. |
