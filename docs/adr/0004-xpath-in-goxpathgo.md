# 0004 XPath 1.0 w osobnym module goxpathgo

Status: **przyjęta** · 2026-12-07 (decyzja właściciela z 2026-12-07: „chcę *xpath (XPath 1.0) osobno przed *xslt
0.1.0”; uzasadnienie i zakres: goxpathgo ADR 0001).

## Decyzja

1. `internal/xpath` i `internal/tree` przechodzą do modułu `github.com/polestorm/goxpathgo` (repozytorium
   prywatne `polestorm/goxpathgo`, założone 2026-12-07). goxsltgo zależy od goxpathgo i goxmlgo.
2. goxsltgo v0.1.0 czeka na goxpathgo v0.1.0. Kampania fuzzingu `goxsltgo-d25f936` na M6 biegnie do końca, ale nie
   jest kampanią wydania; jej wyniki liczą się jako testy przenoszonego kodu.
3. Fragment drzewa wyniku zostaje w goxsltgo (zbiór węzłów z jednym korzeniem z własnym oznaczeniem, reguły XSLT 1.0
   §11.1 pilnowane tutaj); goxpathgo nie zna typów XSLT poza wzorcami.
4. Po przejściu: tanie poprawki kompilacji z profilu (mapa funkcji raz na moduł, zapamiętane przestrzenie nazw
   elementów wynikowych, wspólna kompilacja identycznych wyrażeń), pomiar `tools/compare`, kampanie wydania obu
   modułów.

## Pomiar, z którego wynika punkt 4 (2026-12-07, `e91b752`, Apple M4)

Kompilacja FA(3) 3,85 ms: tokenizacja goxmlgo 1,10 ms, budowa `xmltree` 0,37 ms, przepisanie na `internal/tree`
0,59 ms, kompilacja szablonów i wyrażeń ok. 1,8 ms (tymczasowe benchmarki, mediana z 5). Budowa ze strumienia
w goxpathgo usuwa dwa środkowe etapy.
