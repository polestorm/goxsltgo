# Rodowód

## Źródła, z których piszemy

- W3C, *XSL Transformations (XSLT) Version 1.0*, Recommendation 16 November 1999 (z erratą).
- W3C, *XML Path Language (XPath) Version 1.0*, Recommendation 16 November 1999 (z erratą).
- W3C, *Namespaces in XML*; *XML 1.0* — przez `goxmlgo`.
- HTML 4.01 — reguły serializacji `method="html"` (sekcja 16.2 XSLT 1.0).
- Arkusze i schematy MF z CRD (`crd.gov.pl`) — **dane testowe**, nie kod do naśladowania.
- Zestaw testów W3C `xslt30-test` (przypadki XSLT 1.0, commit `fddf1cf9`) — **dane testowe** pobierane przez
  `tools/w3cfetch` według manifestu, nie trzymane w repozytorium (`docs/conformance.md`). Oczekiwanych wyników
  zestawu nie używamy; wyrocznią jest `xsltproc`.

## Uruchamiane jako czarna skrzynka (pomiar 2026-12-07)

- `xsltproc` z macOS (libxml 20913, libxslt 10135, libexslt 820) — wyrocznia, `tools/oracle`;
- `xmllint` (libxml 20913) — walidacja próbek schematem `schemat.xsd`;
- `iconv` z macOS — tablice kodowań ISO-8859-2 i windows-1250 w `internal/serialize/charset_tables.go`
  (bajty 0x80–0xFF zamienione na znaki, 2026-12-12), sprawdzane z nim w `TestCharsetTables`.

Próbki: `testdata/samples/fa3/` to faktury z `goksefgo/testdata/*.golden.xml` (własne dane testowe rodziny)
z danymi podmiotów zamienionymi na fikcyjne przed pierwszym commitem (NIP-y 1234567890/1234567891 i REGON
123456789 mają błędną sumę kontrolną, więc nie należą do nikogo; adresy, e-maile `example.com`, rachunek), `fa2/` to ich przepisanie na FA(2), `vat-ue5/` napisana ręcznie w tej sesji.
`pit-11-29/` i `jpk-v7m-3/` (commit `9ae55e7`) dostały przy pisaniu NIP-y z poprawną sumą kontrolną, które
w wykazie podatników VAT MF należą do istniejących podmiotów, oraz numery PESEL z poprawną sumą; 2026-12-11
zamienione na te same fikcyjne NIP-y co w `fa3/` i na PESEL-e z błędną sumą (85010112340, 92071512340),
wyrocznia wygenerowana ponownie. Stare numery zostają w historii (`9ae55e7`, tag v0.1.0); decyzja właściciela z 2026-12-11: historii nie przepisujemy („niczym nie grozi”). Potwierdzone 2026-12-14 po przeglądzie całej
historii (54 ciągi z poprawną sumą kontrolną NIP albo PESEL, z czego 48 to przypadkowe fragmenty sum SHA-256
i stałych w kodzie, a 4 to numery z `9ae55e7`): to wymyślone ciągi cyfr, które przypadkiem mają poprawną sumę;
nie pochodzą z żadnego źródła danych o osobach ani firmach, więc zostają w historii, także przy upublicznieniu.

## Implementacji nie czytamy

Wolno je uruchamiać jako czarną skrzynkę (wyrocznia, porównanie wyników i szybkości); kodu źródłowego, testów
wewnętrznych ani dokumentacji projektowej nie czytamy i nie kopiujemy:

- libxslt / libxml2 (`xsltproc`) i nakładki Go na nie (cgo);
- Saxon, Xalan (Java i C++), MSXML / System.Xml.Xsl (.NET);
- biblioteki XPath / XSLT w Go (np. pakiety XPath dla `encoding/xml` i podobne), w tym znalezione 2026-12-07
  procesory XSLT w Go: `github.com/go-xslt/xslt` z `github.com/go-nokogiri/nokogiri`,
  `github.com/go-ruby-xslt/xslt` z `github.com/go-ruby-nokogiri/nokogiri`, `github.com/knroy/go-xml` (także `/v2`),
  `github.com/speedata/goxslt` z `github.com/speedata/goxpath` i `goxml`, `github.com/jbowtie/ratago`
  (i odgałęzienie `freemed/ratago`), `github.com/wamuir/go-xslt` (cgo). Wolno czytać tylko ich README i
  dokumentację eksportowanego API (`go doc`), żeby je uruchomić;
- implementacje XSLT w przeglądarkach (Blink, Gecko, WebKit).
