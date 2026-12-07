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

Wyrocznię odtwarza `go -C tools/oracle run . -repo ../..` (wymaga `xsltproc`).

## Pomiary

Datowane, z commitem i sposobem pomiaru. To pomiar własny, bez porównania z konkurencją (porównanie z
`xsltproc` i innymi kandydatami — po metodologii, etap A/B).

| Data | Commit | Pomiar | Wynik | Sposób |
|---|---|---|---|---|
| 2026-12-07 | working tree na `fd3f3d5` | transformacja FA(3), próbka `sprzedaz` | 1,25 ms/op, 2,5 MB/op, 21 486 alokacji/op | `go test -run XXX -bench BenchmarkTransformFA3 -benchtime 2s .`, Mac właściciela (Apple M, darwin/arm64), Go 1.26 |
| 2026-12-07 | working tree na `fd3f3d5` | kompilacja `styl.xsl` FA(3) z importami | 3,8 ms/op, 6,5 MB/op, 61 359 alokacji/op | `BenchmarkCompileFA3`, jak wyżej |
