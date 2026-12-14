# goxsltgo — instrukcje dla Claude Code

Projekt: procesor **XSLT 1.0 z XPath 1.0 w czystym Go** (bez cgo), na drzewie XML z `goxmlgo`. Pierwsze
zastosowanie: oficjalne wizualizacje MF z Centralnego Repozytorium Wzorów (CRD) — przy wielu wzorach, np. faktury
KSeF FA(3), obok `schemat.xsd` leży `styl.xsl`, który z pliku XML robi stronę HTML. Skrót roboczy: *xslt.

Katalog przygotowany 2026-12-07 w sesji ksefbridge (decyzja Michała z 2026-12-07: „załóż osobny folder goxsltgo
i tam zapisz prace: oba etapy, oraz pomiar na początek”). **Stan (2026-12-14): wydane v0.3.0 (całe XSLT 1.0, zestaw W3C z każdą różnicą wyjaśnioną; podpisany tag); v0.2.0 (etap B, kroki 1–5) 2026-12-12; v0.1.0 (etap A) 2026-12-10.** Etap A w commitach `72f5c08` i
`d25f936` (FA(3), FA(2), VAT-UE(5) równe `xsltproc` w trzech warstwach; od `9ae55e7` także PIT-11(29) i JPK_V7M(3),
20 próbek, z jedną różnicą z ADR 0003 zapisaną w `testdata/samples/differences.tsv`), repozytorium na GitHubie prywatne, od 2026-12-14 przygotowane do upublicznienia (decyzja i przegląd strony należą do właściciela)
(`polestorm/goxsltgo`). ADR 0001–0003 przyjęte (0003: rekomendacja W3C zamiast `xsltproc`, decyzja z 2026-12-07).
Porównanie z konkurencją zrobione (`tools/compare`, `docs/methodology.md`, `docs/results/compare.md`; ostatni pomiar
2026-12-13 na `b3088a3`, 20 próbek).
XPath i model danych pochodzą z modułu `goxpathgo` (ADR 0004, `../goxpathgo`, przejście 2026-12-07, od 2026-12-09
wydanie v0.1.0; fragment drzewa wyniku to dokument `Opaque`). goxpathgo i goxmlgo są publiczne (sprawdzone 2026-12-14); CI goxsltgo nie rusza, dopóki repozytorium jest prywatne, bo konto nie ma opłaconych minut (2026-12-14), a testy jak w CI przechodzą na p16. Kampania fuzzingu kodu na goxpathgo: `d39f6ce` na pgx2, 2 × 24 h rdzenia, bez błędów
(`docs/test-log.md`); kampania `d25f936` dotyczyła dawnej własnej kopii XPath.
Korpus: `testdata/crd/` (manifest + `tools/crdfetch`), wyrocznia: `testdata/oracle/` (`tools/oracle`, `xsltproc`).

## Po co

- **ksefbridge** (`../ksefbridge.pro`) i **xml.pro / sklep** (`../xml.pro`) pokazują faktury FA(3) przez
  `goksefgo/ksefview` — własny, stały układ (szablon HTML, ok. 100 wierszy parsera pól), który **nie korzysta**
  z arkusza MF i wygląda inaczej niż wizualizacja MF. Procesor XSLT dałby wygląd z oficjalnego `styl.xsl`.
- **Punkt odniesienia: urzędowy `styl.xsl` faktur KSeF** (FA(3), razem z nim FA(2)) — decyzja właściciela
  z 2026-12-07 (ADR 0001, pkt 7–8). Biblioteka jest samodzielna: **na razie nie dołączamy jej do xml.pro**,
  ewentualnie trafi do ksefbridge (bez przesądzenia). **Decyzja właściciela z 2026-12-08:** wizualizacja według
  `styl.xsl` MF trafia do programu końcowego (np. ksefbridge jako opcja obok `ksefview`), nie do goksefgo, które
  zostaje bez zależności; arkusz MF nie rysuje KOD I ani numeru KSeF, więc kopia dla nabywcy zostaje przy `ksefview`. Inne wzory CRD w korpusie (JPK, e-Deklaracje) to testy
  dodatkowe, nieblokujące.
- Procesory XSLT w czystym Go **istnieją** (sprawdzone 2026-12-07): `go-xslt/xslt` i jego odpowiednik
  `go-ruby-xslt/xslt` (XSLT 1.0), `knroy/go-xml` (XSLT 2.0/3.0; bieżąca wersja główna to moduł `/v2`),
  `speedata/goxslt` (XSLT 3.0, według README beta); `jbowtie/ratago` i `wamuir/go-xslt` używają cgo (libxml2).
  Tabela porównania w README pochodzi z `tools/compare` (go-ruby-xslt pominięty: wymaga Go 1.27.1, a narzędzia
  budujemy na Go 1.26); kodu kandydatów nie czytamy (`docs/provenance.md`). Przeglądarki mają XSLT 1.0 wbudowane, ale według informacji z pamięci (niesprawdzonej
  2026-12-07) Chrome zapowiedział jego usunięcie — nie warto na tym polegać.

## Jak pracujemy

- najpierw test, potem kod; commit i push tylko na prośbę właściciela;
- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` i nie są tu powtarzane (układ katalogu,
  README z tabelą porównania, ROADIE, Go 1.26, podpisane tagi, czysty rodowód, fuzzing poza Makiem właściciela);
- **czysty rodowód**: piszemy z rekomendacji W3C (XSLT 1.0, XPath 1.0) i z arkuszy CRD jako danych testowych;
  cudzych implementacji nie czytamy (lista w `docs/provenance.md`), wolno je uruchamiać jako czarną skrzynkę
  (np. `xsltproc` jako wyrocznia w testach porównawczych);
- arkusze CRD i pliki wspólne MF są publiczne; trzymamy je w `testdata/` z manifestem (adres, data pobrania,
  SHA-256) i narzędziem, które je pobiera ponownie i sprawdza sumy;
- xml.pro, ksefbridge i goksefgo przechodzą na moduł osobnymi zadaniami w swoich repozytoriach; tu ich nie edytujemy.
