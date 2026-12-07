# Etap 0 — czego używają arkusze CRD (wynik pomiaru)

Pomiar 2026-12-07, przed pierwszym commitem (repozytorium git jeszcze nie istnieje), Mac właściciela (Apple M4,
macOS 27.0.1, Go 1.26.6). Surowy spis: [`crd-usage-raw.md`](crd-usage-raw.md) (generowany, nie edytować ręcznie).
Wyrocznia: [`testdata/oracle/README.md`](../../testdata/oracle/README.md).

## Jak powtórzyć

```sh
cd tools/crdfetch && go run . verify -root ../../testdata/crd   # pliki zgodne z manifestem (offline)
cd tools/crdfetch && go run . remote -root ../../testdata/crd   # CRD nadal serwuje te same bajty (sieć)
cd tools/crdusage && go run . -root ../../testdata/crd > ../../docs/results/crd-usage-raw.md
cd tools/oracle   && go run . -repo ../..                       # wymaga xsltproc w PATH
```

`crdfetch fetch` pobiera od nowa wszystko z `testdata/crd/roots.txt` razem z zależnościami i przepisuje manifest.

## Korpus

5 wzorów, 43 pliki, 1,9 MB (`testdata/crd/manifest.tsv`: adres, ścieżka, rozmiar, SHA-256; pobrane 2026-12-07).
Pliki leżą pod ścieżką z adresu (`testdata/crd/crd.gov.pl/…`), więc `Resolver` w testach to proste odwzorowanie
URL → plik, a `testdata/crd/catalog.xml` robi to samo dla `xsltproc`.

| Kol. | Wzór | Arkusz | Moduły w domknięciu importów |
|---|---|---|--:|
| S1 | VAT-UE(5) | `wzor/2021/01/12/10293/styl.xsl` | 3 (Posredni_wspolne v8, WspolneSzablonyWizualizacji v8) |
| S2 | PIT-11(29) | `wzor/2022/11/09/11890/styl.xsl` | 5 (+ PIT-R(21)_Z, ORD-ZU(3), Wspolne… v13) |
| S3 | FA(2) | `wzor/2023/06/29/12648/styl.xsl` | 2 (Wspolne… v12) |
| S4 | **FA(3)** | `wzor/2025/06/25/13775/styl.xsl` | 2 (Wspolne… v12) |
| S5 | JPK_V7M(3) | `wzor/2025/12/19/14090/styl.xsl` | 2 (Wspolne… v15) |

Poza arkuszami korpus zawiera pliki XSD, które arkusze czytają przez `document()` (słowniki krajów, walut, urzędów
skarbowych), oraz `schemat.xsd` każdego wzoru (do walidacji próbek).

Próbki (`testdata/samples/`, wszystkie przechodzą walidację `xmllint --schema` ze `schemat.xsd`):

- `fa3/` — 4 faktury z `goksefgo/testdata/*.golden.xml` (własne dane testowe rodziny, nie pliki klientów)
  z danymi podmiotów zamienionymi na fikcyjne (2026-12-07; NIP-y i REGON z błędną sumą kontrolną);
- `fa2/` — te same 4 faktury przepisane na przestrzeń FA(2) (usunięte `JST`/`GV`, `np II` → `np`);
- `vat-ue5/` — jedna fikcyjna informacja VAT-UE napisana ręcznie.

JPK_V7M(3) i PIT-11(29) mają na razie tylko spis statyczny, bez próbki i wyroczni.

## Wynik: zakres etapu A

Wszystkie 5 arkuszy to XSLT 1.0, `method="html"`, UTF-8, `indent="yes"`, doctype HTML 4.01 Strict. **Ani jednego**
rozszerzenia (EXSLT, `msxsl`), `disable-output-escaping`, `xsl:key`, `xsl:sort`, trybów (`mode`), `priority`,
`xsl:element`, `xsl:copy`, `xsl:apply-imports`, `xsl:include`, `xsl:message`, `strip-space`, `format-number`,
`generate-id`, operatorów `and`, `!=`, `<`, `<=`, ani arytmetyki (`+ - * div mod`) — sprawdzone też grepem po
wszystkich 14 modułach.

### XSLT — musi (19 elementów)

| Element | Wystąpień (5 arkuszy) | Uwagi |
|---|--:|---|
| `xsl:value-of` | 820 | |
| `xsl:if` | 759 | |
| `xsl:text` | 651 | |
| `xsl:apply-templates` | 495 | 91× bez `select` (dzieci, w tym węzły tekstowe z białymi znakami) |
| `xsl:when` / `xsl:choose` / `xsl:otherwise` | 476 / 144 / 60 | |
| `xsl:with-param` | 450 | 47× z treścią zamiast `select` (fragment drzewa wyniku) |
| `xsl:param` | 412 | parametry globalne (z `select` jako domyślną wartością) i szablonów |
| `xsl:call-template` | 317 | |
| `xsl:template` | 300 | 202 nazwane, 113 z `match` |
| `xsl:for-each` | 163 | |
| `xsl:copy-of` | 161 | głównie kopiowanie fragmentów drzewa przekazanych parametrem |
| `xsl:variable` | 59 | 20× z treścią (fragment drzewa wyniku) |
| `xsl:attribute` | 20 | tylko `name`, bez AVT |
| `xsl:number` | 18 | tylko FA: zawsze `value="position()"`, formaty `1. `, `(1) `, ` (1) ` |
| `xsl:import` | 11 | pierwszeństwo importu: arkusz główny nadpisuje nazwane szablony `TytulDokumentu`, `StyleDlaFormularza` (wszystkie 5), `NaglowekTytulowy`, `MiejsceICel` (PIT-11), `PouczeniaKoncowe` (JPK) |
| `xsl:output` | 7 | PIT-11 ma 3 (w trzech modułach) — scalanie według pierwszeństwa |
| `xsl:stylesheet` | 14 | |

### XPath — musi

- **Funkcje (17)**: `local-name()` (1072×), `string()` (112), `position()` (23), `true()` (12), `not()` (11),
  `substring-after()` (11), `string-length()` (7), `concat()` (6), `starts-with()` (6), `substring()` (6),
  `document()` (5 — po jednym na arkusz, w szablonie `ZnajdzWEnumeracji`), `count()` (4), `substring-before()` (4),
  `contains()` (3), `false()` (2), `normalize-space()` (2), `current()` (1).
- **Osie**: skróty `child` (domyślna), `@`, `//`, `.`; jawnie tylko `ancestor::` (9×, PIT-11). `..` nie występuje.
- **Operatory**: `/`, `//`, `|`, `=`, `>`, `or`. Porównania węzłów z napisami (`*[local-name()='X']`, `@a='1'`)
  dominują.
- **Testy**: QName z prefiksem (2141), `*` (1027), `text()` (27). Predykaty: 1037, żaden liczbowy (`[1]` nie występuje); liczby tylko jako argumenty
  (`substring(…, 1, 4)`) i w porównaniach (`string-length(…) > 0`).
- **Wzorce `match`** mają tylko kształty `*[local-name()='X']` (68), `*[…]/*[…]` (42), `/` (4) i QName (8),
  łączone `|`. Wszystkie dopasowania z predykatem mają ten sam domyślny priorytet 0,5 — konflikty rozstrzyga reguła
  „ostatni w arkuszu” (XSLT 1.0 §5.5, zachowanie naprawcze), którą trzeba odtworzyć tak jak `xsltproc`.

### Rzeczy, których plan nie przewidywał w etapie A

1. **`document()` jest potrzebne od razu.** Szablon `ZnajdzWEnumeracji` ze wspólnych szablonów czyta plik XSD
   słownika (`document($schema)`) i szuka w nim opisu kodu: tak powstaje „PL (POLSKA)” na fakturze. FA(3) wywołuje
   go dla `KodKraju` i `KodWaluty`. Plan odkładał `document()` do etapu B — przenosimy je do A, tylko przez
   `Resolver` (bez sieci). Wywołujący dostaje słowniki XSD razem z arkuszami (są w korpusie).
2. **Fragmenty drzewa wyniku** (zmienne i parametry z treścią, `copy-of` na nich, użycie w `test`) — 67 miejsc.
3. **Pierwszeństwo importu** dla nazwanych szablonów i `xsl:output` — każdy arkusz z niego korzysta.
4. **Serializacja HTML zgodna z libxslt**: `xsltproc` dokłada `<meta http-equiv="Content-Type" …>` w `<head>`,
   minimalizuje atrybuty logiczne (`<input type="checkbox" checked disabled>`), nie zamyka elementów pustych
   (`<br>`), wypisuje `xmlns:xs` z arkusza na `<html>` (arkusze nie mają `exclude-result-prefixes`), NBSP jako
   znak UTF-8, a `indent="yes"` dokłada wcięcia według własnej heurystyki. Ten ostatni punkt to główne ryzyko
   kryterium „równo z `xsltproc`”: rozwiązanie: porównanie w trzech warstwach (ADR 0002, przyjęte 2026-12-07) — drzewo
   wyniku i zapis HTML co do bajtu przez nakładkę z `indent="no"`, wcięcia po normalizacji.
5. **Model drzewa `goxmlgo/xmltree`**: atrybuty i przestrzenie nazw nie są tam węzłami (`Attrs()`, `Namespaces()`),
   a CDATA jest osobnym węzłem tekstowym. XPath potrzebuje uchwytu węzła (element, atrybut, przestrzeń nazw),
   kolejności dokumentu i scalania sąsiednich tekstów/CDATA w jeden węzeł tekstowy — warstwa adaptera w etapie A,
   bez zmian w `goxmlgo`.

### Odkłada się do etapu B (brak w korpusie)

`xsl:key`/`key()`, `xsl:sort`, tryby, `priority`, `xsl:element`, `xsl:copy`, `xsl:apply-imports`, `xsl:include`,
`xsl:message`, `xsl:fallback`, `strip-space`/`preserve-space`, `decimal-format`/`format-number()`, `generate-id()`,
`unparsed-entity-uri()`, `system-property()`, `element-available()`/`function-available()`,
`disable-output-escaping`, AVT w atrybutach instrukcji XSLT, `xsl:number` poza `value=`, arytmetyka, `and`, `!=`,
`<`/`<=`, pozostałe osie (`following`, `preceding`, `*-sibling`, `descendant::` jawnie, `namespace::`), `sum()`,
`floor()`/`ceiling()`/`round()`, `translate()`, `lang()`, `id()`, `name()`, `namespace-uri()`, `boolean()`,
`number()`, `last()`, metody wyjścia `xml` i `text`.

Uwaga praktyczna: parser XPath i tak warto napisać od razu pełny (gramatyka XPath 1.0 jest mała, a niepełny parser
utrudnia fuzzing); w etapie A ogranicza się **biblioteka funkcji i osi** oraz **instrukcje XSLT**, nie gramatyka.
Niewspierana funkcja czy instrukcja ma dawać błąd kompilacji ze stałym kodem, nie cichy zły wynik.

## Wyrocznia `xsltproc`

`xsltproc` z macOS (libxml 20913, libxslt 10135, libexslt 820), uruchamiany offline (`--nonet`, katalog XML).
9 transformacji (FA(3) ×4, FA(2) ×4, VAT-UE ×1): wszystkie kod 0, bez komunikatów na stderr, dwa przebiegi
identyczne bajt w bajt. Wyniki: `testdata/oracle/<wzór>/<próbka>.html` (12,7–16,6 KB), sumy w
`testdata/oracle/README.md`.

Uzupełnienie z 2026-12-07 (ADR 0002): każda próbka ma też wynik warstwy 1 (`<próbka>.tree.xml`, nakładka
`method="xml" indent="no"`) i warstwy 2 (`<próbka>.noindent.html`, nakładka `method="html" indent="no"`), razem
27 transformacji, wszystkie kod 0 i powtarzalne. Dla każdej próbki warstwy 2 i 3 są równe po normalizacji, czyli
`indent="yes"` w libxslt dokłada tylko białe znaki między znacznikami.

## Wynik HTML / CSS i druk przez `gopdfgo`

Znaczniki w wyniku: `table/tr/td/th/tbody`, `div`, `span`, `b`, `i`, `br`, `sup`, `h1–h3`, `p`, `a`, `img`
(VAT-UE: flaga UE), `input type="checkbox"` (zaznaczenia „1. tak / 2. nie”), `font` (35×, przestarzały), oraz
nieznane HTML `h1-new`/`h2-new`/`h3-new` (JPK_V7M(3)). CSS: ok. 30 własności z poziomu CSS 2.1 (`border`,
`padding`, `font-*`, `text-align`, `vertical-align`, `width`, `page-break-before/inside`, `word-wrap`,
`white-space`) i jedno `@media` na arkusz.

Próba (2026-12-07, `gopdfgo/cmd/gopdfgo` z bieżącego drzewa roboczego, czcionki Noto z `gopdfgo/testdata/fonts`):
FA(3) sprzedaz i zw, FA(2) sprzedaz, VAT-UE — wszystkie dają PDF (2–3 strony), polskie znaki i pola wyboru
widoczne. Uwagi:

- **szeroka tabela wierszy faktury** (18 kolumn) wychodzi poza prawy margines A4 w pionie — tak samo zaprojektował
  ją MF; do decyzji: wydruk poziomy (`-css "@page { size: A4 landscape }"`) albo ściśnięcie przez wywołującego;
- ostrzeżenie `Invalid value for size: 2pt` (VAT-UE) — atrybut HTML `size` w wyniku, nieszkodliwe;
- arkusze żądają `font-family: Arial` — wywołujący musi podać Arial albo zamiennik metryczny (Arimo,
  Liberation Sans).

## Odpowiedzi na pytania otwarte

- **2 (kod QR)**: arkusz FA(3) **nie zawiera** kodu QR (0 wystąpień „QR” w `styl.xsl`, brak `img` w wyniku).
  Wywołujący dokłada KOD I / KOD II do wyniku. Arkusz nie ma parametru na wstawkę, więc wstawienie po
  transformacji (np. przed `</body>` albo za nagłówkiem) — do ustalenia w ksefbridge/xml.pro.
- **3 (inne wzory)**: wspólny mianownik jest mocny — FA(2), JPK_V7M(3), PIT-11(29) i VAT-UE(5) nie wymagają
  niczego, czego nie wymaga FA(3), poza `ancestor::`, `count()`, `current()`, `contains()`, `normalize-space()`,
  `substring-before()`, `false()` i wieloma `xsl:output`. Zakres etapu A obejmuje je wszystkie bez zauważalnego
  kosztu. Listę wzorów potrzebnych xml.pro trzeba nadal ustalić z właścicielem.
- **4 (druk `gopdfgo`)**: tak, bez zmian w `gopdfgo`; zastrzeżenie o szerokiej tabeli wyżej.
- **1 (Aplikacja Podatnika)**: nie sprawdzone w tym pomiarze (wymaga porównania wyglądu na żywo).

## Poprawiony szacunek etapu A

Zakres jest **węższy**, niż zakładał plan (brak kluczy, sortowania, trybów, arytmetyki, formatowania liczb), ale
dochodzą `document()`, fragmenty drzewa wyniku i serializator HTML zgodny z libxslt.

| Część | Szacunek |
|---|---|
| adapter drzewa `goxmlgo` → model XPath (uchwyty, kolejność dokumentu, scalanie tekstu) | 1 dzień |
| pełny parser XPath 1.0 + ewaluator z osiami i funkcjami z listy „musi” | 3 dni |
| kompilator i wykonawca XSLT (19 elementów, import z pierwszeństwem, wzorce, RTF, `document()` przez `Resolver`) | 4 dni |
| serializator `method="html"` zgodny z wynikiem `xsltproc` (meta, atrybuty logiczne, wcięcia) | 2–3 dni |
| testy na korpusie (wyrocznia), limity, błędy ze stałymi kodami, próbki JPK_V7M i PIT-11 | 2 dni |

Razem **ok. 2 tygodnie** (było: 2–3 tygodnie). Największe ryzyko: dokładna zgodność wcięć HTML z libxslt.
