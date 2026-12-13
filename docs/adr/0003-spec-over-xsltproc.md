# 0003 Rekomendacja W3C przed `xsltproc` tam, gdzie się różnią; zakres instrukcji etapu A

Status: **przyjęta** · 2026-12-07 (decyzja właściciela z 2026-12-07: „zostajemy przy W3C”).

## Kontekst

ADR 0002 przyjmuje `xsltproc` (libxml 2.9.13, libxslt 1.1.35) jako wyrocznię. Przypadki syntetyczne etapu A
(`testdata/cases`, czarna skrzynka, kodu libxslt nie czytamy) pokazały cztery miejsca, w których `xsltproc`
odbiega od tekstu rekomendacji XSLT 1.0 / XPath 1.0. Żadne z nich nie występuje w arkuszach CRD z korpusu:
FA(3), FA(2) i VAT-UE(5) dają wynik równy wyroczni we wszystkich trzech warstwach.

| Konstrukcja | Rekomendacja | `xsltproc` | goxsltgo |
|---|---|---|---|
| `$rtf = '12'`, gdzie `$rtf` to fragment drzewa wyniku o wartości tekstowej `12` | XSLT 11.1: fragment zachowuje się jak zbiór węzłów z jednym korzeniem, więc porównanie jak dla zbioru: `true` | `false` (przy tym `$rtf = 12` i `string($rtf) = '12'` dają `true`) | `true` |
| `xsl:copy` elementu, który dziedziczy deklarację przestrzeni nazw po przodku | XSLT 7.5: kopiowane są węzły przestrzeni nazw elementu, także dziedziczone | kopiuje tylko deklaracje z samego elementu | kopiuje wszystkie; zapis dokłada `xmlns:p` |
| liczba `123456789012` zamieniana na napis | XPath 4.2: zapis dziesiętny bez wykładnika | `1.23456789012e+11` | `123456789012` |
| `1 div 3` zamieniane na napis | XPath 4.2: tyle cyfr, ile trzeba do jednoznacznego odróżnienia od sąsiednich liczb IEEE 754 | 15 cyfr: `0.333333333333333` | `0.3333333333333333` |
| element wynikowy z arkusza (literal result element) wewnątrz instrukcji (`xsl:if`, `xsl:choose`, `xsl:for-each`, `xsl:element`, po `xsl:variable`), gdy przestrzeń nazw z arkusza nie jest zadeklarowana u przodka w wyniku *(dopisane 2026-12-07)* | XSLT 7.1.1: element dostaje węzły przestrzeni nazw elementu z arkusza (poza przestrzenią XSLT i wykluczonymi) | deklaruje je tylko elementom stojącym wprost w `xsl:template`; w pozostałych pomija | deklaruje wszystkie; zapis dokłada `xmlns:p` |
| `xsl:sort` z `case-order` *(dopisane 2026-12-10, ADR 0005)* | XSLT 10: `upper-first` stawia wielkie litery przed małymi, `lower-first` odwrotnie (przykład: `A a B b` i `a A b B`) | pomija atrybut, sortuje według punktów kodowych (`A B a b`) | według przykładu z rekomendacji; bez `case-order` jak `xsltproc` (punkty kodowe) |
| `format-number()` z tekstem w apostrofach (`'#'0`, `0' units'`) *(dopisane 2026-12-10, ADR 0005)* | XSLT 12.3 i składnia JDK 1.1: tekst w apostrofach jest dosłowny | `#05`; `0' units'` odrzuca i formatuje wzorcem domyślnym | `#5`, `12 units` |
| `format-number()` z `zero-digit` spoza ASCII (np. `٠`) *(dopisane 2026-12-10)* | XSLT 12.3: cyfry wyniku to kolejne znaki od `zero-digit` | znaki zepsute (bajty UTF-8 traktowane osobno) | `١٢٣` |
| `format-number()` dużej liczby całkowitej (`123456789012345678`) *(dopisane 2026-12-10)* | XPath 4.2 i XSLT 12.3: liczba to wartość IEEE 754 (`123456789012345680`) | `123456789012345706` | `123456789012345680` |
| `format-number()` nieskończoności ze wzorcem z podwzorcem ujemnym (`0;(0)`) *(dopisane 2026-12-10)* | XSLT 12.3 i JDK 1.1: podwzorzec ujemny daje przedrostek i przyrostek liczby ujemnej | `-Infinity` (pomija podwzorzec) | `(Infinity)` |
| `xsl:strip-space` w elemencie z `xml:space="preserve"` *(dopisane 2026-12-10, ADR 0005)* | XSLT 3.4: biały węzeł tekstu zostaje, gdy przodek ma `xml:space="preserve"`, a żaden bliższy nie ma `"default"` | pomija `xml:space` i usuwa węzeł | zachowuje |
| `use-attribute-sets="t v"` na `xsl:attribute-set`, oba zbiory z atrybutem `p` *(dopisane 2026-12-10, ADR 0005)* | XSLT 7.1.4: jak `xsl:attribute` zbiorów wstawione w kolejności listy, więc `p` z `v` | `p` z `t` (pierwszy zbiór) | `p` z `v` |
| atrybut własny zbioru z nazwą z szablonu wartości (`name="{'p'}"`) i ten sam atrybut w używanym zbiorze *(dopisane 2026-12-10, ADR 0005)* | XSLT 7.1.4: atrybuty używanych zbiorów przed własnymi, więc własny wygrywa | wygrywa atrybut używanego zbioru | wygrywa własny |
| `xsl:number` dla korzenia (`level="single"` albo `"multiple"`, domyślne `count`) *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7: domyślne `count` pasuje do węzłów tego samego typu, więc korzeń ma numer 1 | pusty napis | `1` |
| `xsl:number level="any"` z `from`, gdy węzeł `from` pasuje też do `count` *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7: liczą się tylko węzły po węźle `from` | liczy też węzeł `from` (jak definicja z XSLT 2.0) | nie liczy |
| `xsl:number level="any"` bez pasujących węzłów, np. `format="[1]"` *(dopisane 2026-12-12, ADR 0005)* | erratum E23 do XSLT 1.0: pusta lista | `[0]` | pusty napis, jak dla pustej listy `single` w `xsltproc` |
| `xsl:number value` mniejsze niż 0.5 (`-2`, `0.4`) *(dopisane 2026-12-12, ADR 0005)* | erratum E24: błąd, z którego można wyjść, wstawiając napis jak z `string()` | komunikat `negative value` i `0` | `-2`, `0.4` |
| `grouping-separator` i `grouping-size` z wyrażeniem (`{'_'}`, `{2}`) *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7.1: oba atrybuty to szablony wartości | grupowanie pominięte | `10_00` |
| token formatu `ab`, `ii`, `Aa` *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7.1: token, od którego nie zaczyna się żaden obsługiwany ciąg, działa jak `1` | ciąg od pierwszej litery (`c`, `iii`, `C`) | `3` |
| token formatu z cyfrą spoza ASCII i arabskich (`１`, `𝟏`) albo ze znakiem Nl, No (`Ⅰ`, `①`) *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7.1: litery i cyfry wszystkich tych kategorii tworzą token; `1` z dowolnej rodziny cyfr Nd daje liczby tej rodziny | znak bierze za przedrostek (`１12`, `①3`) | `１２`, `𝟑`; `Ⅰ` i `①` jak `1` |
| `lang` i `letter-value` w `xsl:number` *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.7.1: atrybuty dozwolone | błąd kompilacji `not implemented` (przekształcenie biegnie dalej) | przyjęte, bez wpływu na wynik |
| `cdata-section-elements` w `xsl:output` modułu importowanego *(dopisane 2026-12-12, ADR 0005)* | XSLT 16: wartość to suma nazw ze wszystkich `xsl:output` | tylko nazwy z `xsl:output` o najwyższym pierwszeństwie | suma ze wszystkich |
| znak spoza kodowania wyniku w sekcji CDATA (`encoding="US-ASCII"`, `<c>a ż b</c>`) *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1: sekcję zamknąć przed znakiem, znak jako odwołanie, potem nowa sekcja | `<![CDATA[a &#380; b]]>` (odwołanie w środku sekcji, czyli tekst `&#380;`) | `<![CDATA[a ]]>&#380;<![CDATA[ b]]>` |
| znak spoza kodowania wyniku w nazwie, komentarzu, instrukcji przetwarzania, treści `script`/`style` albo w metodzie `text` *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1–16.3: tam, gdzie nie ma odwołań znakowych, procesor powinien zgłosić błąd | wstawia odwołanie znakowe (nazwa `<&#380;>` nie jest już poprawnym XML) | błąd `xslt-result-tree` |
| `encoding` ISO-8859-2, windows-1250 albo alias (np. `latin1`) w metodzie `xml` *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1: zapis w podanym kodowaniu | wynik zepsuty (zgubione znaki i znaczniki, np. `&#60;/script>`); poprawnie tylko UTF-8, UTF-16, US-ASCII i ISO-8859-1 | zapis w podanym kodowaniu (tablice z `iconv`) |
| kodowanie, którego procesor nie zna (`encoding="bogus"`) *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1: procesor może zgłosić błąd, a jeśli nie, powinien użyć UTF-8 albo UTF-16 | pisze UTF-8, ale w deklaracji zostawia `encoding="bogus"` | błąd `xslt-unsupported` |
| `doctype-public` bez `doctype-system` w metodzie `xml` *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1: deklarację typu dokumentu pisze się, gdy jest `doctype-system`; samo `doctype-public` jest bez znaczenia | `<!DOCTYPE a PUBLIC "x" "">` (pusty identyfikator systemowy) | bez deklaracji typu dokumentu |
| pusty wynik w metodzie `xml` *(dopisane 2026-12-12, ADR 0005)* | XSLT 16.1: deklaracja XML, o ile `omit-xml-declaration` nie jest `yes` | nic (zero bajtów) | `<?xml version="1.0"?>` i nowy wiersz |
| `element-available('xsl:sort')`, także `xsl:when`, `xsl:otherwise`, `xsl:param`, `xsl:with-param` *(dopisane 2026-12-12, ADR 0005)* | XSLT 15: prawda tylko dla instrukcji, a te elementy instrukcjami nie są (dodatek B) | `true` | `false` |
| `system-property('xsl:version')` *(dopisane 2026-12-12, ADR 0005)* | XSLT 12.4: liczba 1.0, więc jako napis `1` | napis `1.0` | liczba 1 (`1`) |
| `version="1.1"` na `xsl:stylesheet` *(dopisane 2026-12-12, ADR 0005)* | XSLT 2.5: tryb zgodności w przód, bo wersja różna od 1.0 | jak 1.0: nieznany element XSLT to błąd | tryb zgodności w przód |
| wyrażenie ze składnią spoza XPath 1.0 w trybie zgodności w przód, nieobliczane *(dopisane 2026-12-12, ADR 0005)* | XSLT 2.5: błąd tylko, gdy wyrażenie jest obliczane | arkusz odrzucony przy kompilacji | błąd dopiero przy obliczeniu |
| nieznany element XSLT bez `xsl:fallback` w trybie zgodności w przód, wykonywany *(dopisane 2026-12-12, ADR 0005)* | XSLT 2.5, 15: procesor musi zgłosić błąd | komunikat na stderr, element pominięty, kod wyjścia 0 | błąd `xslt-unsupported` |
| `xsl:extension-element-prefixes` na elemencie wynikowym *(dopisane 2026-12-12, ADR 0005)* | XSLT 14.1: elementy z tej przestrzeni w poddrzewie są elementami rozszerzeń | pomija atrybut, pisze je jak elementy wynikowe | elementy rozszerzeń (`xsl:fallback` albo błąd) |
| `xsl:exclude-result-prefixes` na korzeniu arkusza uproszczonego *(dopisane 2026-12-12, ADR 0005)* | XSLT 7.1.1: przestrzeń wyłączona z wyniku | pisze deklarację przestrzeni | wyłącza przestrzeń |
| element bez węzła przestrzeni domyślnej (kopia `xsl:copy-of`, `xsl:copy`) pod elementem z przestrzenią domyślną *(dopisane 2026-12-13, decyzja właściciela „zgodne z normami”)* | XSLT 7.5, 7.1.1: kopia ma te same węzły przestrzeni nazw co oryginał, więc nie zyskuje przestrzeni domyślnej rodzica | `xmlns=""` tylko przy dosłownej deklaracji `xmlns=""` w źródle albo w arkuszu | `xmlns=""` zawsze, gdy element nie ma węzła przestrzeni domyślnej, a rodzic w wyniku ma |
| `current()` we wzorcu *(dopisane 2026-12-13, decyzja właściciela „zgodne z normami”)* | XSLT 12.4: błąd | znaczenie z XSLT 2.0 (węzeł dopasowywany) | `xslt-stylesheet` przy kompilacji, także w trybie zgodności w przód |
| `unparsed-entity-uri()` z nazwą encji parsowanej *(dopisane 2026-12-12, ADR 0005 pkt 14)* | XSLT 12.4: adres encji nieparsowanej, inaczej napis pusty | adres encji parsowanej | napis pusty |

Dodatkowo goxsltgo jest surowszy w jednym miejscu: nieznany element w przestrzeni nazw XSLT w treści szablonu
(`<xsl:frobnicate/>`) to błąd kompilacji `xslt-stylesheet`, a `xsltproc` wypisuje komunikat i kończy z kodem 0
(XSLT 1.0 §2.1 pozwala na to tylko w trybie zgodności w przód, `version` różne od `1.0`; ten tryb v0.1 nie
obsługuje). *(2026-12-12)* Tryb zgodności w przód jest od kroku 8 etapu B (ADR 0005 pkt 13); przy `version="1.0"`
nieznany element XSLT zostaje błędem kompilacji, także z dzieckiem `xsl:fallback` (`xsltproc` wykonuje wtedy
`xsl:fallback`).

## Decyzja

1. W tych miejscach goxsltgo trzyma się rekomendacji; przypadki syntetyczne porównywane z wyrocznią ich nie
   używają, a zachowanie według rekomendacji sprawdza `TestSpecWhereXsltprocDiffers` (wymaganie XSL-009).
   Nową różnicę dopisujemy do tabeli wyżej, zanim zmienimy przypadek testowy.
2. Tam, gdzie rekomendacja pozwala wybrać między błędem a naprawą (atrybut po dzieciach, `--` w komentarzu,
   `?>` w instrukcji przetwarzania, §7.1.3, §7.4, §7.3), wybieramy błąd `xslt-result-tree`, jak `xsltproc`.
   Tak samo przesłonięcie zmiennej lokalnej (§11.5) jest błędem przy kompilacji.
3. Etap A ma więcej niż 19 elementów z pomiaru, bo dodatkowe są tanie i wspólne z obsługą tamtych:
   `xsl:element`, `xsl:copy`, `xsl:comment`, `xsl:processing-instruction`, `xsl:message`, `xsl:fallback`,
   `xsl:include`, tryby i atrybut `priority`. Pełny XPath 1.0 (27 funkcji, 13 osi) zamiast 17 funkcji z pomiaru.
   Pozostałe elementy i funkcje (lista: `requirements/xslt.md`, XSL-007) dają `xslt-unsupported` i czekają na
   etap B. *(2026-12-12: etap B dał wszystkie; XSL-007 wycofane.)*

Różnice z zestawu W3C (`docs/conformance.md`) nie trafiają do tabeli wyżej, bo jest ich kilkadziesiąt: każda ma
wiersz w `testdata/w3c/known.tsv` z kategorią `spec` (np. oś `following` od atrybutu, `id()` i `key()` we wzorcach,
`xsl:exclude-result-prefixes` na elemencie wynikowym, rekomendowany wybór przy sprzecznych `xsl:strip-space`
i `xsl:preserve-space`, przesłonięcie parametru zmienną w tym samym szablonie). *(dopisane 2026-12-13)*

## Skutki

- *(2026-12-07, po dodaniu próbek PIT-11(29) i JPK_V7M(3))* Piąta różnica występuje w korpusie: w PIT-11(29)
  z załącznikiem PIT-R szablon `NaglowekTytulowy` z głównego `styl.xsl` (z `xmlns:tns`) tworzy `div class="prawne"`
  w `xsl:if` wewnątrz załącznika, gdzie przodek w wyniku nie deklaruje `tns`. goxsltgo dopisuje
  `xmlns:tns="…"` na tym elemencie, `xsltproc` nie. Próbka `pit-11-29/korekta-nierezydent` jest w
  `testdata/samples/differences.tsv`: testy przyjmują wynik równy wyroczni po usunięciu dokładnie jednej takiej
  wstawki w każdej warstwie. Widoczny tekst i drzewo strony (bez atrybutów `xmlns`) są takie same.

- Wynik goxsltgo może się różnić od `xsltproc` dla arkuszy spoza korpusu, które używają powyższych konstrukcji;
  różnice są udokumentowane i mają test.
- Gdy właściciel zdecyduje inaczej (np. „zawsze jak `xsltproc`”), zmiana dotyczy modułu `goxpathgo`
  (porównanie fragmentu, zapis liczby; do 2026-12-07 `internal/xpath`) i `xslt/exec.go` (`xsl:copy`), a przypadki z `TestSpecWhereXsltprocDiffers`
  przejdą do `testdata/cases`.
