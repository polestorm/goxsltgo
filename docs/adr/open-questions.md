# Pytania otwarte

1. **Czy Aplikacja Podatnika MF pokazuje FA(3) arkuszem `styl.xsl` z CRD**, czy własnym generatorem? (Od tego
   zależy, czy „wygląd jak w Aplikacji Podatnika” = wynik tego arkusza.) — sprawdzić porównaniem wyglądu,
   bez czytania cudzego kodu. *(2026-12-07: nadal otwarte.)*
2. **Czy arkusz FA(3) zawiera kod QR** (KOD I / KOD II)? Jeśli nie — wywołujący (ksefbridge, xml.pro) dokłada go
   do wyniku HTML; czy przez parametr arkusza, czy przez wstawienie po transformacji.
   *(2026-12-07, pomiar: arkusz FA(3) nie ma kodu QR ani parametru na wstawkę — wywołujący wstawia go po
   transformacji; miejsce wstawienia do ustalenia w ksefbridge/xml.pro.)*
3. **Które inne wzory CRD** mają `styl.xsl` i są potrzebne xml.pro (JPK, e-Deklaracje, FA(2))? — lista do korpusu. *(2026-12-07: korpus ma FA(3), FA(2), JPK_V7M(3), PIT-11(29),
   VAT-UE(5); wszystkie mieszczą się w zakresie FA(3) plus kilka tanich funkcji. Decyzja właściciela z 2026-12-07:
   biblioteka nie trafia na razie do xml.pro; punktem odniesienia jest urzędowy arkusz faktur KSeF — ADR 0001,
   pkt 7–8. Zamknięte.)*
4. **Czy wynik HTML arkuszy CRD da się wydrukować `gopdfgo/htmlpdf`** (CSS, tabele, podziały stron), czy potrzeba
   zmian w `gopdfgo`? *(2026-12-07: drukuje bez zmian; szeroka tabela wierszy FA(3) wychodzi poza A4 w pionie —
   decyzja o wydruku poziomym po stronie wywołującego; arkusze chcą czcionki Arial lub zamiennika.)*
5. **Zestaw testów zgodności XSLT 1.0 / XPath 1.0**: który (OASIS, W3C), na jakiej licencji, czy można go trzymać
   w repozytorium, czy przez manifest. *(2026-12-10: rozstrzygnięte — testy `XSLT10+` z W3C `xslt30-test` przez
   manifest i narzędzie, wyrocznia `xsltproc`, ADR 0005 pkt 3. Zamknięte.)*
6. **Nazwa i publikacja**: `goxsltgo` (zgodnie z rodziną); repozytorium prywatne czy publiczne od v0.1.
7. **Priorytet względem innych prac** — moduł nie blokuje ksefbridge (`ksefview` spełnia wymogi prawne).
   *(2026-12-07: biblioteka samodzielna, bez dołączania do xml.pro; ksefbridge ewentualnie — ADR 0001, pkt 8.)*
8. **Próbki `fa3/` z `goksefgo`** (repozytorium prywatne, bez pliku `LICENSE`): czy fikcyjne faktury
   `*.golden.xml` mogą trafić do publicznego `goxsltgo` na Apache 2.0? Te same dane w `fa2/` (przepisane).
   Do decyzji właściciela przed upublicznieniem. *(2026-12-07, właściciel: „jeśli faktury mają fikcyjne dane, to
   ok, przed upublicznieniem jeszcze będziemy sprawdzać”. Uwaga z przeglądu próbek: sprzedawca to „XML.PRO
   sp. z o.o.” z NIP 9522290444 i `kontakt@xml.pro`, a NIP nabywcy 5260250274 bywa podawany jako NIP MF — to mogą
   być dane realnych podmiotów. Za zgodą właściciela zamienione na fikcyjne przed pierwszym commitem — także KRS,
   REGON, rachunek, VAT UE, `SystemInfo`. Przed upublicznieniem: ponowny przegląd.)* *(2026-12-14: przegląd przed
   upublicznieniem zrobiony — w `testdata/samples` i `testdata/cases` tylko domeny `example.com` i `przyklad.example`,
   nazwy „Przykładowa…”, „Beispiel…”, NIP-y 1234567890–1234567894 i PESEL-e z błędną sumą kontrolną, REGON
   123456789, rachunki i telefony z zer; numery w historii — `docs/provenance.md`. Zamknięte.)*
9. **Porównanie z wyrocznią a wcięcia**: `indent="yes"` w libxslt dokłada wcięcia według własnej heurystyki. Czy
   kryterium v0.1 to równość po normalizacji białych znaków między znacznikami (propozycja), czy co do bajtu?
   *(2026-12-07: rozstrzygnięte — porównanie w trzech warstwach, ADR 0002. Zamknięte.)*
10. **Rekomendacja czy `xsltproc` tam, gdzie się różnią** (fragment drzewa wyniku porównywany z napisem,
    `xsl:copy` a dziedziczone przestrzenie nazw, zapis dużych liczb i liczba cyfr): propozycja — rekomendacja,
    ADR 0003. Żadna z różnic nie występuje w korpusie CRD. *(2026-12-07: rozstrzygnięte — rekomendacja W3C, ADR 0003
    przyjęta. Zamknięte.)*
11. **`unparsed-entity-uri()` (XSLT 12.4) a goxmlgo** *(2026-12-12)*: funkcja potrzebuje identyfikatora
    systemowego encji nieparsowanej z DTD dokumentu źródłowego (adres bezwzględny względem adresu deklaracji).
    goxmlgo v0.5.0 mówi tylko, czy encja istnieje (`Reader.UnparsedEntity`), a identyfikatora nie udostępnia.
    Propozycja: nowa metoda w goxmlgo (np. `UnparsedEntityURI(name) (systemID, publicID string, ok bool)`,
    osobne wydanie tam, z testem), potem goxsltgo zbiera encje w filtrze tokenów jak przy `xsl:strip-space`.
    Do tego czasu funkcja daje `xslt-unsupported`, a `function-available` odpowiada `false`. W korpusie CRD jej
    nie ma. Do decyzji właściciela: czy dodać to do goxmlgo (inna sesja), czy zostawić funkcję bez obsługi.
    *(2026-12-12: rozstrzygnięte — zmiana w goxmlgo, potem implementacja tutaj; ADR 0005 pkt 14. Zamknięte.)*
12. **`xmlns=""` na elemencie z prefiksem** *(2026-12-13, zestaw W3C: `namespace-2616`, `namespace-3002`–`3004`)*:
    element z prefiksem bez domyślnego węzła przestrzeni nazw, wstawiony pod element z przestrzenią domyślną,
    wychodzi bez `xmlns=""`, więc po ponownym wczytaniu ma o jeden węzeł przestrzeni nazw więcej (`xsltproc`
    pisze `xmlns=""`). Model wyniku nie zapisuje braku wiązania: element wynikowy i `xsl:copy` mogłyby dopisać
    wiązanie `("", "")` (u nas), ale kopia `xsl:copy-of` powstaje w goxpathgo (`Builder.Copy`, inna sesja).
    Propozycja: zgłosić to goxpathgo (kopia dopisuje odwiązanie przestrzeni domyślnej, gdy kopiowany element jej
    nie ma) i poprawić oba miejsca razem. Nazwy elementów i atrybutów są poprawne, różni się tylko zbiór węzłów
    przestrzeni nazw. *(2026-12-13: rozstrzygnięte — decyzja właściciela „decyzje mają być zgodne z normami”:
    element wynikowy, `xsl:copy` i `xsl:copy-of` zapisują brak przestrzeni domyślnej jako odwiązanie; kopię
    najwyższego elementu bez przestrzeni domyślnej pod elementem, który ją ma, składa goxsltgo, bez zmiany
    w goxpathgo. Nowa różnica z `xsltproc` w ADR 0003. Zamknięte.)*
13. **`current()` we wzorcu** *(2026-12-13, zestaw W3C: `number-1701`, `1702`, `1901`)*: XSLT 1.0 (12.4) mówi, że
    `current()` we wzorcu to błąd, a goxsltgo zwraca w nim węzeł bieżący instrukcji (np. `xsl:number`). XSLT 2.0
    i `xsltproc` dają węzeł dopasowywany. Propozycja: błąd przy kompilacji w arkuszu 1.0 (rekomendacja, ADR 0003),
    w trybie zgodności w przód znaczenie z XSLT 2.0. Do decyzji właściciela. *(2026-12-13: rozstrzygnięte według
    normy — błąd `xslt-stylesheet` przy kompilacji w każdym trybie, bo tryb zgodności w przód (2.5) odkłada tylko
    błędy składni; XSL-023, ADR 0003. Zamknięte.)*
14. **Adres dokumentu źródłowego w API** *(2026-12-13, zestaw W3C: `bug-2502`)*: `Transform` dostaje same bajty,
    więc dokument źródłowy nie ma adresu bazowego, a `document('x.xml', /)` nie ma względem czego rozwinąć adresu
    (dziś dostaje go `Resolver` bez zmian). Propozycja: nowe pole w opcjach przekształcenia albo metoda
    `TransformURI(ctx, source, uri, params)`, bez zmiany istniejącej sygnatury. Zmiana API, do decyzji właściciela.
    *(2026-12-13: rozstrzygnięte — `TransformURI` dodane (węzeł źródłowy ma adres bazowy jak w modelu danych XPath,
    12.1); `document()` z adresem źródła daje sam dokument źródłowy; API-005. Zamknięte.)*
