# 0005 Etap B: pełne XSLT 1.0

Status: **przyjęta** · 2026-12-10 (polecenie właściciela z 2026-12-10: „kontynuuj etap B”; pkt 3 i 4 przyjęte
2026-12-10: „zgoda na 3 i 4”).

## Kontekst

v0.1.0 (2026-12-10) ma podzbiór XSLT 1.0 potrzebny arkuszom CRD (ADR 0001) i odrzuca resztę przy kompilacji
z kodem `xslt-unsupported` (XSL-007). Etap B z `docs/roadmap.md` ma dać całe XSLT 1.0. XPath 1.0 jest już pełny
w goxpathgo (ADR 0004).

Brakuje, według kodu v0.1.0:

- elementy najwyższego poziomu: `xsl:key`, `xsl:strip-space`, `xsl:preserve-space`, `xsl:decimal-format`,
  `xsl:attribute-set`, `xsl:namespace-alias`;
- instrukcje i atrybuty: `xsl:sort`, `xsl:apply-imports`, `use-attribute-sets`, `xsl:number` z `level`, `count`,
  `from`, `letter-value`, `grouping-*` (dziś tylko `value`), `disable-output-escaping`;
- funkcje: `key()`, `format-number()`, `generate-id()`, `unparsed-entity-uri()`, `element-available()`,
  `function-available()`, `system-property()`;
- arkusz uproszczony (element wyniku jako arkusz, 2.3), tryb zgodności w przód (2.5);
- wynik: `cdata-section-elements`, kodowania inne niż UTF-8, `doctype-*` i wcięcia dla `xml` (OUT-009).

## Decyzja

1. **Kolejność** według tego, jak często arkusze z praktyki używają danej rzeczy, i według zależności:
   1. `xsl:sort` (**zrobione 2026-12-10**, XSL-010);
   2. `xsl:key` i `key()`, `generate-id()` (grupowanie metodą Muencha potrzebuje obu; **zrobione 2026-12-10**,
      XSL-011);
   3. `format-number()` i `xsl:decimal-format` (**zrobione 2026-12-10**, XSL-012);
   4. `xsl:strip-space` i `xsl:preserve-space` (**zrobione 2026-12-10**, XSL-013);
   5. `xsl:apply-imports`, `xsl:attribute-set` z `use-attribute-sets`, `xsl:namespace-alias` (**zrobione
      2026-12-10**, XSL-014, XSL-015, XSL-016);
   6. pełne `xsl:number` (**zrobione 2026-12-12**, XSL-017);
   7. `disable-output-escaping`, `cdata-section-elements`, kodowania (**zrobione 2026-12-12**, OUT-010, OUT-011,
      OUT-012), `doctype-*` dla `xml`, wcięcia (**zrobione 2026-12-12**, OUT-009);
   8. funkcje `*-available`, `system-property`, `unparsed-entity-uri`, arkusz uproszczony, tryb zgodności w przód
      (**zrobione 2026-12-12**, XSL-018, XSL-019, XSL-020; `unparsed-entity-uri` tego samego dnia po wydaniu
      goxmlgo v0.6.0, XSL-021, pkt 14).

   Każdy krok: najpierw przypadek w `testdata/cases` z wynikiem `xsltproc` (`tools/oracle`), testy błędów
   i wymaganie w `requirements/`, potem kod. Kod `xslt-unsupported` zostaje dla tego, czego jeszcze nie ma.
2. **Porządek tekstu w `xsl:sort`.** §10 każe sortować tekst „w sposób kulturowo poprawny” dla `lang` i zostawia
   szczegóły implementacji. Sortujemy według punktów kodowych Unicode, jak `xsltproc` (sprawdzone jako czarna
   skrzynka: pomija `lang` i `case-order`). Powód: wynik powtarzalny i niezależny od tablic językowych, których nie
   chcemy wbudowywać (niezależność, rozmiar). `lang` jest liczony (błąd w szablonie wartości wychodzi), ale nie
   zmienia porządku. **`case-order` działa według przykładu z §10** (`A a B b` przy `upper-first`, `a A b B` przy
   `lower-first`): najpierw porównanie bez wielkości liter, potem pierwsza różnica wielkości. Tu odchodzimy od
   `xsltproc`, zgodnie z ADR 0003; arkusze CRD nie sortują.
3. **Zestaw zgodności (pytanie otwarte nr 5).** Proponuję testy z zestawu W3C `xslt30-test`
   (https://github.com/w3c/xslt30-test) oznaczone jako `XSLT10+`, ok. 2040 przypadków (zliczenie 2026-12-10 na
   commicie `fddf1cf`). Repozytorium nie ma pliku licencji; W3C wydaje zestawy testów na swojej licencji zestawów
   testów i na licencji BSD z trzema klauzulami (https://www.w3.org/copyright/test-suites-licenses/); właściciel
   przyjął to 2026-12-10. Sposób:
   - manifest z adresem, przypiętym commitem i sumami SHA-256 oraz narzędzie, które pobiera tylko wybrane pliki
     (jak `tools/crdfetch`); w repozytorium nie trzymamy kopii zestawu;
   - **wyrocznią jest `xsltproc`, nie oczekiwane wyniki zestawu**: zestaw opisuje wyniki asercjami XPath 3.1
     i dla procesora XSLT 3.0, który przetwarza arkusze 1.0 w trybie zgodności wstecz, więc części wyników
     procesor 1.0 nie może dać. Tam, gdzie `xsltproc` odbiega od rekomendacji, obowiązuje ADR 0003;
   - wynik przebiegu (ile równych, ile różnic w podziale na przyczyny) w `docs/test-log.md`, jako miara postępu
     etapu B, nieblokująca dla pojedynczego kroku.

   *Realizacja (2026-12-13):* `tools/w3cfetch` (manifest `testdata/w3c/manifest.tsv`: 5662 pliki, 13,6 MB, z 56
   zbiorów testów) i `tools/w3crun` (`docs/conformance.md`). Pierwszy przebieg: 2038 przypadków, z czego 1738 równych
   (18 po posortowaniu atrybutów), 149 z błędem po obu stronach, 43 pominięte, 108 różnych. Każdą różnicę
   przejrzeliśmy i opisaliśmy w `testdata/w3c/known.tsv`; `w3crun -check` pilnuje, żeby nowa różnica nie przeszła
   niezauważona. Przebieg znalazł cztery błędy goxsltgo, poprawione od razu: prefiksy atrybutów w przestrzeni nazw
   przy zapisie (atrybut bez prefiksu tracił przestrzeń albo dostawał prefiks bez deklaracji; teraz `ns_N` i `p_N`
   jak w `xsltproc`), komentarze i instrukcje przetwarzania w metodzie `text`, `exclude-result-prefixes` czytane
   z każdego elementu XSLT (w 1.0 tylko `xsl:stylesheet`) i zmienna we wzorcu `xsl:template` (5.3) albo `xsl:key`
   (12.2) przyjmowana bez błędu. Trzy sprawy czekały na decyzję (`open-questions.md` pkt 12–14); właściciel
   2026-12-13: „decyzje mają być zgodne z normami” — odwiązanie `xmlns=""` według węzłów przestrzeni nazw,
   `current()` we wzorcu jako błąd, `TransformURI` dla adresu dokumentu źródłowego. Po nich 1740 przypadków
   zgodnych, 106 różnic, wszystkie wyjaśnione, żadna otwarta.

   Odrzucony wariant: zestaw OASIS z 2001–2005 r. (testy XSLT 1.0 od kilku firm); warunków licencji nie udało się
   ustalić z publicznych stron, paczka leży w repozytorium dokumentów komitetu.
4. **`xsl:strip-space` a goxpathgo.** Usuwanie białych węzłów tekstu musi się stać przy budowie dokumentu
   źródłowego i dokumentów z `document()` (3.4). goxpathgo v0.1.0 nie ma takiej opcji. Krok 4 zaczynamy od
   przebudowy dokumentu w goxsltgo (`Builder`, bez białych węzłów), tylko gdy arkusz ma `xsl:strip-space`;
   docelowo opcja `ParseOptions` w goxpathgo (osobne wydanie tamże, z pomiarem), bo przebudowa kosztuje drugi
   przebieg po dokumencie.

   *Zmiana przy realizacji (2026-12-10):* zamiast przebudowy filtr na strumieniu tokenów goxmlgo przed
   `xpath.ReadDocument` (`xslt/space.go`), tylko gdy arkusz ma regułę usuwania. Jeden przebieg jak bez
   usuwania, identyfikatory z DTD dla `id()` zostają (przebudowa przez `Builder` by je zgubiła), a goxpathgo nie
   potrzebuje nowej opcji. goxsltgo importuje przez to `goxmlgo/xmlreader` wprost; zbiór modułów się nie zmienia.
5. **Zaokrąglanie w `format-number()`.** XSLT 1.0 przejmuje z JDK 1.1 tylko składnię wzorca, sposobu
   zaokrąglania nie określa. Zaokrąglamy połowę od zera na dokładnej wartości liczby IEEE 754, jak `xsltproc`
   (sprawdzone jako czarna skrzynka): `2.5` → `3`, `2.675` (binarnie 2,67499…) → `2.67`. Wzorzec, którego składnia
   JDK nie dopuszcza (np. `0` po `#` w części ułamkowej), daje błąd `xslt-stylesheet`; `xsltproc` część takich
   wzorców przyjmuje.
6. **`generate-id()`** nie wymaga zmian w goxpathgo: identyfikator nadawany leniwie w przekształceniu, w kolejności
   pierwszego użycia, z kluczem (dokument, węzeł; dla atrybutu i przestrzeni nazw: element i pozycja), więc ten
   sam węzeł daje zawsze ten sam identyfikator, a wynik jest powtarzalny, bo przekształcenie biegnie w jednym
   wątku.
7. **Zbiory atrybutów i kolejność atrybutów** *(dopisane 2026-12-10, krok 5)*. Wartości według 7.1.4: deklaracje
   zbioru o tej samej nazwie wykonujemy od najniższego pierwszeństwa, w kolejności arkusza, każdą jako atrybuty
   używanych zbiorów (w kolejności listy), a potem własne `xsl:attribute`; późniejszy atrybut o tej samej nazwie
   zastępuje wcześniejszy (przy remisie pierwszeństwa to naprawa, na którą rekomendacja pozwala, i reguła XSLT
   2.0). `xsltproc` w dwóch miejscach daje inne wartości (ADR 0003). Kolejność atrybutów w wyniku XSLT nie jest
   ustalona, a `xsltproc` układa je inaczej (najpierw własne, potem z używanych zbiorów), więc przypadki z
   wyrocznią mają tryb porównania `attr-order`: bajty po posortowaniu atrybutów i deklaracji przestrzeni nazw
   w znacznikach początkowych. Tryb przyda się też przy zestawie W3C.
8. **`xsl:namespace-alias` zostawia prefiks z arkusza** *(dopisane 2026-12-10, krok 5)*. XSLT 1.0 nie mówi, jaki
   prefiks ma element z aliasem; zostawiamy prefiks z arkusza i wiążemy go z przestrzenią wyniku, jak `xsltproc`,
   a gdy przestrzeń wyniku jest pusta, element i atrybut tracą prefiks. Alias działa tylko na elementy i atrybuty
   wynikowe (nie na `xsl:element` ani `xsl:attribute`). `#default` bez przestrzeni domyślnej oznacza przestrzeń
   pustą (tak robi `xsltproc` i tak precyzuje XSLT 2.0). Bieżąca reguła dla `xsl:apply-imports` przechodzi przez
   `xsl:call-template`, a `xsl:for-each` ją zeruje (5.6).
9. **`xsl:number`** *(dopisane 2026-12-12, krok 6)*. Rekomendacja nie ustala kilku rzeczy; przyjmujemy:
   - `from` przy `single` i `multiple` wyklucza węzeł, który do niego pasuje, także węzeł bieżący („potomkowie
     najbliższego przodka pasującego do `from`”), jak `xsltproc`; XSLT 2.0 liczy ten węzeł, ale to późniejsza
     zmiana. Przy `any` liczą się węzły po węźle `from` (7.7), bez niego; `xsltproc` go liczy (ADR 0003);
   - pusta lista (brak pasującego węzła, także `any` według erratum E23) nie daje nic, bez przedrostka
     i przyrostka, jak `xsltproc` dla `single`;
   - `value` NaN, nieskończone albo mniejsze niż 0.5: napis jak z `string()` (erratum E24); liczba powyżej 10^15
     po zaokrągleniu też jako napis, bez formatu (jak w v0.1);
   - ciągi: cyfry dziesiętne każdej rodziny Nd (z wiodącymi zerami jako szerokość), `a`, `A`, `i`, `I`
     (rzymskie do 4999, dalej cyfry arabskie); inne tokeny działają jak `1`. `lang` i `letter-value` liczymy, ale
     nie zmieniają ciągu, bo nie wbudowujemy alfabetów (niezależność, rozmiar);
   - `grouping-separator` dłuższy niż jeden znak: pierwszy znak (jak `xsltproc`); `grouping-size`, które nie jest
     dodatnią liczbą całkowitą, wyłącza grupowanie; grupowanie obejmuje zera dopełnienia (`0001` → `00.12`).
   `level="any"` przechodzi wstecz cały dokument przed węzłem, więc numerowanie każdego węzła dużego dokumentu
   ma koszt kwadratowy; przerywa je `context.Context`, a pamięci nie zajmuje. Nowy fuzzer `FuzzNumber`.
10. **Tekst bez escapowania w drzewie wyniku** *(dopisane 2026-12-12, krok 7)*. Model danych XPath nie ma
    znacznika „bez escapowania” na węźle tekstu, a goxpathgo skleja sąsiednie węzły tekstu. Tekst z
    `disable-output-escaping="yes"` otaczamy więc dwiema instrukcjami przetwarzania o pustym celu
    (`serialize.RawMarker`), których arkusz nie może utworzyć (pusta nazwa to błąd) i których parser nie przepuści.
    Serializer przełącza na nich escapowanie, a wartość tekstowa fragmentu drzewa wyniku je pomija. Daje to
    zachowanie `xsltproc`: `xsl:copy-of` fragmentu zachowuje tekst bez escapowania, a napis z fragmentu,
    wartość atrybutu i komentarza mają tekst zwykły (naprawa, na którą 16.4 pozwala). Bez zmian w goxpathgo.
    Przy okazji wyszło, że `xsltproc` w metodzie `xml` kończy wynik znakiem nowego wiersza, gdy `indent` nie jest
    ustawione na `no`; to część wcięć (OUT-009), dalej w kroku 7.
11. **Kodowania wyniku** *(dopisane 2026-12-12, krok 7)*. Obsługujemy UTF-8 i UTF-16 (16.1 ich wymaga; UTF-16
    little-endian ze znacznikiem kolejności bajtów, jak `xsltproc`), US-ASCII, ISO-8859-1 oraz ISO-8859-2
    i windows-1250, potrzebne polskim dokumentom. Bez zależności: kodowania jednobajtowe to tablice górnej
    połowy bajtów, odczytane z `iconv` uruchamianego jako czarna skrzynka i sprawdzane z nim w teście, gdy jest
    w systemie. Inne kodowanie to `xslt-unsupported` (16.1 na to pozwala), zamiast cichego UTF-8. Znak spoza
    kodowania według 16.1–16.3: odwołanie znakowe w tekście i atrybutach, podział sekcji CDATA, błąd tam, gdzie
    odwołań nie ma. Wyrocznia sprawdza tylko US-ASCII i ISO-8859-1, bo `xsltproc` z macOS psuje wynik w innych
    kodowaniach jednobajtowych (ADR 0003); reszta ma testy jednostkowe.
12. **Wcięcia i nowe wiersze** *(dopisane 2026-12-12, krok 7)*. 16.1 i 16.2 pozwalają procesorowi dodać białe
    znaki przy `indent="yes"`, nie mówią jak. Odtwarzamy `xsltproc` co do bajtu z obserwacji czarnej skrzynki
    (przypadki `indent-*.xsl` z wyrocznią), więc warstwa 3 korpusu CRD przechodzi bez normalizacji:
    - `xml`: nowy wiersz po deklaracji zawsze; przy `indent` innym niż `no` także po DOCTYPE, po komentarzu
      najwyższego poziomu z następnym rodzeństwem i na końcu niepustego wyniku. `indent="yes"`: każde dziecko
      elementu w nowym wierszu, wcięte o 2 spacje na poziom (najwyżej 60), znacznik końcowy w nowym wierszu;
      element z choćby jednym dzieckiem tekstowym (także białym albo bez escapowania) pisany jest w całości bez
      wcięć;
    - `html`: tylko nowe wiersze, bez spacji. Elementy blokowe (`div`, `table`, `tr`, `td`, `head`, `body`, …;
      tabela `htmlBlock`) z co najmniej dwojgiem dzieci dostają nowy wiersz po znaczniku początkowym i przed
      końcowym, o ile dziecko z brzegu nie jest tekstem; po elemencie blokowym, `p`, `pre` i pustym elemencie
      blokowym (`hr`, `link`, `meta`, …) następne rodzeństwo, które nie jest tekstem, zaczyna nowy wiersz, poza
      wnętrzem `p` i `pre`. Elementy w przestrzeni nazw i najwyższy poziom bez zmian. Pusty element HTML nie
      ma treści ani znacznika końcowego, nawet gdy w drzewie ma dzieci (jak `xsltproc`).
    Reguły są heurystyką `xsltproc`, nie specyfikacji; arkusz, który zależy od białych znaków, powinien ustawić
    `indent="no"`. Koszt: bez nowych alokacji (`BenchmarkTransformFA3` bez zmian, `docs/testing.md`).
13. **Tryb zgodności w przód, rozszerzenia, arkusz uproszczony** *(dopisane 2026-12-12, krok 8)*.
    - Tryb (2.5) wyznacza najbliższy przodek albo sam element z `version` (na `xsl:stylesheet`) lub `xsl:version`
      (na elemencie wynikowym); wartość porównujemy jako liczbę z 1, więc `1` i `1.00` to 1.0, a `1.1` już nie.
      Rekomendacja nie mówi, czy wewnętrzne `xsl:version="1.0"` wyłącza tryb; bierzemy najbliższe (jak XSLT 2.0).
    - Błędne wyrażenie w tym trybie zamieniamy na wywołanie funkcji w przestrzeni, której arkusz nie może
      nazwać (`deferredNS`); funkcja zwraca zapisany błąd z kodem i miejscem z kompilacji. Odkładamy całe
      wyrażenie, więc `function-available('f') and f()` w trybie zgodności w przód da błąd przy obliczeniu,
      a nie `false`; strażnik w `xsl:if` lub `xsl:choose` działa. Bez zmian w goxpathgo. Tak samo, w każdym
      trybie, wywołanie funkcji z prefiksem, której nie ma (14.2): nazwę bierzemy z miejsca błędu w wyrażeniu.
    - Elementów rozszerzeń nie mamy, więc każdy element z przestrzeni rozszerzeń wykonuje swoje `xsl:fallback`
      albo daje `xslt-unsupported` przy wykonaniu; `element-available` daje dla nich `false`, a
      `function-available` dla funkcji z prefiksem `false` (EXSLT nie ma, w przeciwieństwie do `xsltproc`).
    - Arkusz uproszczony jest modułem z jednym elementem najwyższego poziomu oznaczonym `simplified`; działa też
      jako moduł importowany i dołączany.
    - Funkcje XSLT kompilatora (tablica `xsltFuncs`) używają elementu arkusza tylko do rozwijania QName, więc
      elementy z tym samym najbliższym przodkiem deklarującym przestrzenie nazw dzielą jedną tablicę. Usuwa to
      wzrost kosztu kompilacji z v0.2.0 (`docs/testing.md`, 2026-12-11): `BenchmarkCompileFA3` 3,15 ms/op wobec
      3,47 ms/op przed krokiem 8 i 3,37 ms/op w v0.1.0.
14. **`unparsed-entity-uri()` przez zmianę w goxmlgo** *(decyzja właściciela z 2026-12-12: „zgoda”;
    zamyka `open-questions.md` pkt 11)*. goxmlgo v0.5.0 czyta identyfikatory systemowy i publiczny encji
    z `NDATA` (`xmlreader/dtd.go`), ale ich nie zachowuje; na zewnątrz daje tylko `Reader.UnparsedEntity(name) bool`.
    - **goxmlgo** (inna sesja, osobne wydanie): `entity` zachowuje oba identyfikatory, nowa metoda
      `(*Reader).UnparsedEntityURI(name string) (systemID, publicID string, ok bool)`; `ok` tylko dla encji
      nieparsowanej (z `NDATA`), identyfikator systemowy w postaci z deklaracji (bez rozwijania), z testem.
    - **goxsltgo** po wydaniu goxmlgo: `readSource` zawsze czyta przez `xmlreader.Reader` i
      `xpath.ReadDocument` (zmiana w goxpathgo niepotrzebna); po przeczytaniu zbiera encje nieparsowane
      dokumentu do mapy przy `*xpath.Document`. Funkcja bierze dokument węzła kontekstu (12.4: „in the same
      document as the context node”), rozwija identyfikator względem adresu dokumentu i zwraca `""`, gdy encji
      nie ma. Koszt dla dokumentu bez DTD: zero (pusta mapa).
    - Wyrocznia (sprawdzone 2026-12-12, `xsltproc` jako czarna skrzynka): rozwija względem adresu podanego
      w wierszu poleceń (`sub/img/pic.gif`), adres bezwzględny zostawia, nieznana encja daje `""`, ale encja
      **parsowana** daje swój adres. Rekomendacja mówi o encjach nieparsowanych, więc dla parsowanej dajemy `""`;
      to nowy wiersz ADR 0003 razem z implementacją.
    - Do czasu wydania goxmlgo funkcja daje `xslt-unsupported`, a `function-available` odpowiada `false`.
    - *(2026-12-12, zrobione)* goxmlgo v0.6.0 (`0d026e0`) ma metodę. `readSource` czyta przez
      `xmlreader.Reader`, a przekształcenie trzyma czytnik każdego dokumentu do swojego końca i pyta go przy
      wywołaniu, więc encji nie kopiujemy. Filtr tokenów, który puszczałby czytnik tylko przy deklaracji typu,
      kosztował 6% czasu `BenchmarkTransformFA3` (kopiowanie tokenów); bez niego czas jest jak przed zmianą
      (pomiar na przemian, 2 × 5 przebiegów: 738 µs/op wobec 755 µs/op, alokacje 10 829 wobec 10 827). XSL-007 wycofane: przy kompilacji nic już nie daje `xslt-unsupported`.

## Skutki

- XSL-007 kurczy się z każdym krokiem; nowe wymagania XSL-010 i dalsze.
- Fuzzer `FuzzCompile` dostaje ziarna z nowymi instrukcjami po każdym kroku; kampania na stacjach przed v0.2.0.
- Wydanie v0.2.0 po krokach 1–5 albo wcześniej, jeśli właściciel zdecyduje; porównanie z konkurencją
  powtarzamy przed wydaniem, bo zmienia się kod.
