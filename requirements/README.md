# Wymagania

Każde wymaganie ma identyfikator `PREFIKS-nnn`. Testy odwołują się do nich komentarzem `REQ: PREFIKS-nnn`;
`TestRequirementsCovered` (`xslt/requirements_test.go`) sprawdza pokrycie w obie strony: każde przyjęte wymaganie ma
test, każde odwołanie wskazuje istniejące wymaganie.

| Prefiks | Plik | Zakres | Etap | Status |
|---|---|---|---|---|
| `XP` | `xpath.md` | XPath 1.0: składnia, typy, funkcje, osie, wzorce | A | przyjęte |
| `XSL` | `xslt.md` | XSLT 1.0: arkusz, moduły, reguły, instrukcje | A | przyjęte |
| `OUT` | `output.md` | zapis wyniku (`xml`, `html`, `text`), zgodność z wyrocznią | A | przyjęte |
| `SAFE` | `safety.md` | limity, anulowanie, brak sieci i dysku | A | przyjęte |
| `API` | `api.md` | API, kody błędów, dokumentacja | A | przyjęte |

Plik ma wiersz `Status: szkic` albo `Status: przyjęte`; dotyczy tabel pod nim, do następnego takiego wiersza.
Test jest wymagany tylko dla wymagań przyjętych. Identyfikator raz przyjęty nie zmienia znaczenia; wymaganie
wycofane zostaje w pliku z dopiskiem.
