# Testy i pomiary

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| XPath i model danych | moduł `goxpathgo` (własne testy i wymagania); tu `xslt/xpath_test.go` | model danych widziany z arkusza, błędy wyrażeń i limit XPath jako `*Error` |
| korpus CRD | `xslt/corpus_test.go` | trzy warstwy ADR 0002 wobec `testdata/oracle` |
| przypadki syntetyczne | `xslt/cases_test.go`, `testdata/cases` | instrukcje i zapis wobec `testdata/oracle/cases`; błędy wobec `errors.tsv` |
| rekomendacja zamiast `xsltproc` | `xslt/spec_test.go` | ADR 0003 |
| wymagania | `xslt/requirements_test.go` | pokrycie `requirements/`, katalog błędów, dokumentacja API |
| fuzzing | `xslt/fuzz_test.go` (wyrażenia: fuzzery `goxpathgo`) | bez paniki, tylko `*Error` |

Wyrocznię odtwarza `go -C tools/oracle run . -repo ../..` (wymaga `xsltproc`). Porównanie z konkurencją:
`cd tools/compare && go run . -repo ../.. -runs 20` (metoda: `docs/methodology.md`, wynik: `docs/results/compare.md`).

## Pomiary

Datowane, z commitem i sposobem pomiaru. Pomiary własne; porównanie z innymi procesorami prowadzi `tools/compare` i zapisuje
`docs/results/compare.md` (wiersz niżej).

| Data | Commit | Pomiar | Wynik | Sposób |
|---|---|---|---|---|
| 2026-12-07 | working tree na `fd3f3d5` | transformacja FA(3), próbka `sprzedaz` | 1,25 ms/op, 2,5 MB/op, 21 486 alokacji/op | `go test -run XXX -bench BenchmarkTransformFA3 -benchtime 2s .`, Mac właściciela (Apple M, darwin/arm64), Go 1.26 |
| 2026-12-07 | working tree na `fd3f3d5` | kompilacja `styl.xsl` FA(3) z importami | 3,8 ms/op, 6,5 MB/op, 61 359 alokacji/op | `BenchmarkCompileFA3`, jak wyżej |
| 2026-12-07 | `d25f936` (kod biblioteki) | porównanie z go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 na 15 próbkach CRD | goxsltgo 15/15 w czterech porównaniach; kompilacja FA(3) 3,54 ms, transformacja 0,86 ms (mediany z 20) | `tools/compare`, Mac właściciela (Apple M4, macOS 27.0.1, zasilacz), Go 1.26.6; `docs/results/compare.md` |
| 2026-12-07 | working tree na `c11aa99`, przed przejściem na `goxpathgo` (własne `internal/xpath`, `internal/tree`) | transformacja FA(3), próbka `sprzedaz` | 1,26 ms/op (1,23–1,28), 2,51 MB/op, 21 490 alokacji/op | `BenchmarkTransformFA3`, mediana z 7 przebiegów binarki testu na przemian z binarką „po”, domyślne `GOMAXPROCS`; Mac właściciela (Apple M4, zasilacz), Go 1.26.6 |
| 2026-12-07 | working tree na `c11aa99`, po przejściu na `goxpathgo` `70e46ec` | transformacja FA(3), próbka `sprzedaz` | 1,09 ms/op (1,08–1,10), 2,08 MB/op, 20 653 alokacji/op: o 14% szybciej | jak wyżej |
| 2026-12-07 | przed przejściem, jak wyżej | kompilacja `styl.xsl` FA(3) z importami | 3,89 ms/op (3,86–3,91), 6,63 MB/op, 63 817 alokacji/op | `BenchmarkCompileFA3`, jak wyżej |
| 2026-12-07 | po przejściu, jak wyżej | kompilacja `styl.xsl` FA(3) z importami | 3,29 ms/op (3,21–3,33), 5,13 MB/op, 53 290 alokacji/op: o 16% szybciej | jak wyżej |
| 2026-12-07 | przed i po, jak wyżej | to samo na jednym rdzeniu (`-test.cpu 1`), mediana z 6 | transformacja 1,65 → 1,46 ms/op, kompilacja 4,94 → 4,05 ms/op | jak wyżej; w tle działała inna sesja, więc liczby bezwzględne są wyższe |
| 2026-12-07 | working tree na `3735c78`, `goxpathgo` podbite z `70e46ec` na `ad8c2ac` (jeden krok dla `//T[predykat]`) | transformacja FA(3), próbka `sprzedaz` | 0,75 ms/op (0,74–0,75), 1,54 MB/op, 11 395 alokacji/op: o 31% szybciej niż na `70e46ec`; kompilacja bez zmian (3,25 ms/op) | `BenchmarkTransformFA3`, `BenchmarkCompileFA3`, mediana z 5 przebiegów, domyślne `GOMAXPROCS`; Mac właściciela (Apple M4, zasilacz), Go 1.26.6 |
| 2026-12-11 | `5654cfa` (etap B, kroki 1–5) wobec `v0.1.0` (`aca6041`) | transformacja FA(3), próbka `sprzedaz` | 0,738 ms/op wobec 0,762 ms/op (różnica w szumie), 1,54 MB/op, 11 398 wobec 11 395 alokacji/op | `BenchmarkTransformFA3`, `-test.benchtime 2s -test.benchmem`, mediana z 5 przebiegów dwóch binarek testu na przemian, domyślne `GOMAXPROCS`; Mac właściciela (Apple M4, zasilacz, obciążenie ok. 2,3), Go 1.26.6 |
| 2026-12-11 | jak wyżej | kompilacja `styl.xsl` FA(3) z importami | 3,51 ms/op wobec 3,37 ms/op (o 4% wolniej), 5,28 wobec 5,13 MB/op, 58 110 wobec 53 292 alokacji/op | `BenchmarkCompileFA3`, jak wyżej; przyczyna: tablica funkcji XSLT (`xsltFuncs`) tworzona dla każdego elementu z wyrażeniem ma po etapie B 6 funkcji zamiast 3 |
| 2026-12-11 | `d12c3e0` i ten sam kod z `strconv` zamiast `math/big` w `format-number()` | rozmiar dodany do programu (`tools/compare`, `size/`) | 966 kB (v0.1.0, pomiar z 2026-12-07) → 1168 kB → 1069 kB; `math/big` i `math/rand` znikają z zależności | `tools/compare`, `-runs 20`; liczby czasu z tych przebiegów pominięte (obciążenie ok. 3, czasy wszystkich kandydatów wyższe o 5–300%); pełny przebieg do `docs/results/` przy wydaniu |
| 2026-12-12 | working tree na `434c42a` (zapis przez `writer` z kodowaniem, tekst bez escapowania, CDATA) wobec `434c42a` | transformacja FA(3), próbka `sprzedaz` | 0,731 ms/op wobec 0,733 ms/op (bez zmian), 1,54 MB/op, 10 827 wobec 11 407 alokacji/op (mniej sklejania napisów przy nazwach i komentarzach) | `BenchmarkTransformFA3`, `-test.benchtime 2s -test.benchmem`, mediana z 5 przebiegów dwóch binarek testu na przemian; Mac właściciela (Apple M4, zasilacz, obciążenie ok. 1,5), Go 1.26.6 |
| 2026-12-12 | working tree na `a6ffff9` (wcięcia `xml` i `html` jak `xsltproc`, OUT-009) wobec `a6ffff9` | transformacja FA(3), próbka `sprzedaz` | 0,739 ms/op wobec 0,735 ms/op (różnica w szumie), 1,54 MB/op, 10 827 wobec 10 827 alokacji/op | `BenchmarkTransformFA3`, `-test.benchtime 2s -test.benchmem`, mediana z 5 przebiegów dwóch binarek testu na przemian; Mac właściciela (Apple M4, zasilacz, obciążenie ok. 3), Go 1.26.6; pierwsza wersja z listą dzieci na element: 0,747 ms/op, 11 147 alokacji/op, zastąpiona liczeniem bez alokacji |
| 2026-12-12 | working tree na `5b1a7ab` (krok 8: `*-available`, arkusz uproszczony, tryb zgodności w przód; wspólna tablica funkcji XSLT) wobec `5b1a7ab` | kompilacja `styl.xsl` FA(3) z importami | 3,15 ms/op wobec 3,47 ms/op (o 9% szybciej), 4,74 wobec 5,29 MB/op, 48 675 wobec 58 111 alokacji/op; przed wspólną tablicą 3,62 ms/op i 62 846 alokacji/op | `BenchmarkCompileFA3`, `-test.benchtime 2s -test.benchmem`, mediana z 5 przebiegów dwóch binarek testu na przemian; Mac właściciela (Apple M4, zasilacz, obciążenie ok. 3–4), Go 1.26.6 |
| 2026-12-12 | jak wyżej | transformacja FA(3), próbka `sprzedaz` | 0,745 ms/op wobec 0,745 ms/op (bez zmian), 1,54 MB/op, 10 827 alokacji/op | `BenchmarkTransformFA3`, jak wyżej |
