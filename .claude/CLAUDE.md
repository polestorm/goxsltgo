# goxsltgo — instrukcje dla Claude Code

Projekt: procesor **XSLT 1.0 z XPath 1.0 w czystym Go** (bez cgo), na drzewie XML z `goxmlgo`. Pierwsze
zastosowanie: oficjalne wizualizacje MF z Centralnego Repozytorium Wzorów (CRD) — przy wielu wzorach, np. faktury
KSeF FA(3), obok `schemat.xsd` leży `styl.xsl`, który z pliku XML robi stronę HTML. Skrót roboczy: *xslt.

Katalog przygotowany 2026-12-07 w sesji ksefbridge (decyzja Michała z 2026-12-07: „załóż osobny folder goxsltgo
i tam zapisz prace: oba etapy, oraz pomiar na początek”). **Stan (2026-12-07): etap A zrobiony w kodzie, niezatwierdzony commitem**
(FA(3), FA(2), VAT-UE(5) równe `xsltproc` w trzech warstwach). Repozytorium git lokalne; na GitHubie jeszcze nie ma
(za zgodą właściciela). ADR 0003 (rekomendacja zamiast `xsltproc` w czterech miejscach) czeka na decyzję.

Wynik pomiaru: `docs/results/crd-usage.md` (zakres etapu A, szacunek ok. 2 tygodnie). ADR 0001 i 0002 (porównanie
z `xsltproc` w trzech warstwach) przyjęte 2026-12-07. Następny krok: commit etapu A, kampania fuzzingu na stacjach
(`FuzzCompile`, `FuzzTransformFA3`, `internal/xpath` `FuzzCompileEval`), decyzja w ADR 0003.
Korpus: `testdata/crd/` (manifest + `tools/crdfetch`), wyrocznia: `testdata/oracle/` (`tools/oracle`, `xsltproc`).

## Po co

- **ksefbridge** (`../ksefbridge.pro`) i **xml.pro / sklep** (`../xml.pro`) pokazują faktury FA(3) przez
  `goksefgo/ksefview` — własny, stały układ (szablon HTML, ok. 100 wierszy parsera pól), który **nie korzysta**
  z arkusza MF i wygląda inaczej niż wizualizacja MF. Procesor XSLT dałby wygląd z oficjalnego `styl.xsl`.
- **Punkt odniesienia: urzędowy `styl.xsl` faktur KSeF** (FA(3), razem z nim FA(2)) — decyzja właściciela
  z 2026-12-07 (ADR 0001, pkt 7–8). Biblioteka jest samodzielna: **na razie nie dołączamy jej do xml.pro**,
  ewentualnie trafi do ksefbridge (bez przesądzenia). Inne wzory CRD w korpusie (JPK, e-Deklaracje) to testy
  dodatkowe, nieblokujące.
- W Go nie ma procesora XSLT w czystym Go (do potwierdzenia przy porównaniu z konkurencją w etapie A); są
  nakładki cgo na libxslt. Przeglądarki mają XSLT 1.0 wbudowane, ale według informacji z pamięci (niesprawdzonej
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
