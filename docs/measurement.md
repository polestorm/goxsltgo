# Etap 0 — pomiar: czego używają arkusze CRD

**Zrobione 2026-12-07** — wynik: [`results/crd-usage.md`](results/crd-usage.md). Niżej plan pomiaru w pierwotnej postaci.

Cel: zastąpić wstępne szacunki z `roadmap.md` zakresem wyznaczonym z danych. Wynik: `docs/results/crd-usage.md`
(datowany, z SHA-256 plików i poleceniami, którymi go uzyskano) oraz poprawiony szacunek etapu A.

## Co już wiadomo (sesja ksefbridge, 2026-12-07)

- Wzór FA(3) w CRD: `https://crd.gov.pl/wzor/2025/06/25/13775/` — pliki `schemat.xsd`, `styl.xsl`, `wyroznik.xml`.
- `styl.xsl`: `xsl:stylesheet version="1.0"`, przestrzeń `tns` = `http://crd.gov.pl/wzor/2025/06/25/13775/`,
  `xsl:output method="html"` (UTF-8, `indent="yes"`, doctype HTML 4.01 Strict), ok. 114 tys. znaków.
- Importuje `http://crd.gov.pl/xml/schematy/dziedzinowe/mf/2022/01/07/eD/DefinicjeSzablony/WspolneSzablonyWizualizacji_v12-0E.xsl`
  (przez `http`); bez niego arkusz nie zadziała. Innych zależności w przeczytanej części nie widać — sprawdzić
  w całości.
- Nie sprawdzono: czy Aplikacja Podatnika MF pokazuje fakturę tym arkuszem, czy arkusz zawiera kod QR.

## Kroki

1. **Korpus**: pobrać (za zgodą właściciela — pobieranie plików wymaga zgody) do `testdata/crd/` z manifestem
   (adres, data, SHA-256):
   - FA(3): `styl.xsl`, `schemat.xsd`, `wyroznik.xml` i wszystkie pliki importowane (rekurencyjnie);
   - porównawczo 3–5 innych wzorów z `styl.xsl` (np. FA(2), JPK_V7M, wybrana deklaracja e-Deklaracji) — po to,
     żeby zakres etapu A nie był szyty tylko na FA(3);
   - przykładowe pliki FA(3): fikcyjne wzorce z `goksefgo` (np. `np-ii.golden.xml`) — **nie** pliki klientów.
2. **Spis** (narzędzie w `tools/crdusage`, osobny moduł): dla każdego arkusza liczba wystąpień każdej instrukcji
   `xsl:*` i jej atrybutów, funkcji XPath (core i XSLT: `key`, `format-number`, `generate-id`, `document`,
   `current`, `system-property`…), osi, typów węzłów, rozszerzeń (przestrzenie spoza XSLT), `xsl:import`/`include`
   (graf), `disable-output-escaping`, trybów, priorytetów, `xsl:key`, `xsl:decimal-format`. Wynik jako tabela
   instrukcja × arkusz.
3. **Wyrocznia**: `xsltproc` (libxslt, uruchamiany jako czarna skrzynka) na każdym arkuszu z przykładowym
   plikiem — zapisany HTML to oczekiwany wynik testów etapu A; zanotować wersję `xsltproc` i różnice
   w białych znakach.
4. **Wynik HTML / CSS**: jakich znaczników i własności CSS używa wynik — czy `gopdfgo/htmlpdf` je obsłuży (PDF),
   czy trzeba czegoś w `gopdfgo`.
5. **Raport** `docs/results/crd-usage.md`: zakres etapu A (lista „musi” z liczbami), czego nie ma w żadnym
   arkuszu (odkłada się do etapu B), poprawiony szacunek czasu, odpowiedzi na pytania 1–4 z `adr/open-questions.md`.

Bez fuzzingu i długich obciążeń — to pomiar na kilku plikach.
