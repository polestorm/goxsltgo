# Testy i pomiary

| Warstwa | Gdzie | Co sprawdza |
|---|---|---|
| jednostkowe XPath | `internal/xpath/*_test.go` | składnia, funkcje, osie, wzorce, liczby |
| model drzewa | `internal/tree/tree_test.go` | scalanie tekstu, porządek dokumentu, przestrzenie nazw |
| korpus CRD | `xslt/corpus_test.go` | trzy warstwy ADR 0002 wobec `testdata/oracle` |
| przypadki syntetyczne | `xslt/cases_test.go`, `testdata/cases` | instrukcje i zapis wobec `testdata/oracle/cases`; błędy wobec `errors.tsv` |
| rekomendacja zamiast `xsltproc` | `xslt/spec_test.go` | ADR 0003 |
| wymagania | `xslt/requirements_test.go` | pokrycie `requirements/`, katalog błędów, dokumentacja API |
| fuzzing | `xslt/fuzz_test.go`, `internal/xpath` | bez paniki, tylko `*Error` |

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
