# Wymagania: zapis wyniku

Status: przyjęte

Źródło: XSLT 1.0 rozdz. 16; kryterium zgodności: ADR 0002.

| Id | Wymaganie |
|---|---|
| OUT-001 | `xsl:output` scalane z modułów według pierwszeństwa importu; metoda domyślna `html`, gdy pierwszym elementem wyniku jest `html` bez przestrzeni nazw (16). Kodowanie spoza OUT-012 daje `xslt-unsupported`. |
| OUT-002 | Metoda `xml`: deklaracja XML, deklaracje przestrzeni nazw tylko tam, gdzie potrzebne, `<x/>` dla pustego elementu, ucieczki w tekście i atrybutach jak w `xsltproc`. |
| OUT-003 | Metoda `html` (16.2): elementy puste bez znacznika końcowego, atrybuty logiczne skrócone, `script` i `style` bez ucieczek, `meta` z `Content-Type` po `head`, atrybuty z adresem (`href`, `src`, `action`, `name` w `a`) z bajtami spoza ASCII jako `%HH`, wybór cudzysłowu jak w `xsltproc`. |
| OUT-004 | Metoda `text`: same wartości tekstowe, bez ucieczek. |
| OUT-005 | Korpus CRD (próbki w `testdata/samples`): trzy warstwy z ADR 0002 równe wyjściu `xsltproc` co do bajtu (warstwa 3 od 2026-12-12, wcześniej po normalizacji). Kryterium blokujące: FA(3) i FA(2). |
| OUT-006 | Przypadki syntetyczne (`testdata/cases`) równe wyjściu `xsltproc` (co do bajtu albo po normalizacji, według `cases.tsv`). |
| OUT-007 | Każdy `styl.xsl` z korpusu CRD się kompiluje. |
| OUT-008 | Ten sam arkusz, dokument i parametry dają ten sam wynik bajt w bajt. |
| OUT-010 | `disable-output-escaping="yes"` na `xsl:text` i `xsl:value-of` (16.4): tekst w wyniku `xml` i `html` bez escapowania; w fragmencie drzewa wyniku zostaje i `xsl:copy-of` niesie go do wyniku, a zamiana fragmentu na napis, wartość atrybutu, komentarza i instrukcji przetwarzania bierze zwykły tekst (naprawa z 16.4), jak `xsltproc`; wartość inna niż `yes` i `no` to `xslt-stylesheet`. |
| OUT-011 | `cdata-section-elements` (16, 16.1): nazwy QName rozwijane deklaracjami z `xsl:output`, także przestrzenią domyślną; wartość to suma ze wszystkich `xsl:output` bez względu na pierwszeństwo (ADR 0003); w metodzie `xml` kolejne węzły tekstu dziecka takiego elementu (także bez escapowania) idą jako jedna sekcja CDATA, `]]>` rozdzielone na dwie sekcje; metoda `html` je pomija; nazwa, która nie jest QName w zasięgu, to `xslt-stylesheet`. |
| OUT-009 | Wcięcia i nowe wiersze jak w `xsltproc` co do bajtu (16.1, 16.2 zostawiają je procesorowi; reguły z obserwacji czarnej skrzynki, ADR 0005 pkt 12). Metoda `xml`: nowy wiersz po deklaracji XML zawsze; gdy `indent` nie jest `no`, także po DOCTYPE, po komentarzu najwyższego poziomu, za którym coś jest, i na końcu niepustego wyniku; `indent="yes"` wcina dzieci elementu bez dzieci tekstowych o dwie spacje na poziom (najwyżej 60). Metoda `html` z `indent="yes"` (domyślnie): bez spacji, nowe wiersze wokół elementów blokowych według tabeli elementów. |
| OUT-012 | Kodowanie wyniku (16.1–16.3): UTF-8, UTF-16 (little-endian ze znacznikiem kolejności bajtów), US-ASCII, ISO-8859-1, ISO-8859-2 i windows-1250, nazwy IANA i ich aliasy bez rozróżniania wielkości liter; nazwa z arkusza w deklaracji XML i w `meta`. Znak spoza kodowania w tekście i wartości atrybutu (także tekście bez escapowania) to dziesiętne odwołanie znakowe, w sekcji CDATA zamyka ją i otwiera nową wokół odwołania; w nazwie, komentarzu, instrukcji przetwarzania, treści `script` i `style` oraz w metodzie `text` to `xslt-result-tree`. Tablice kodowań jednobajtowych zgodne z `iconv`. |
| OUT-013 | Prefiksy w wyniku zgodne z przestrzeniami nazw (7.1.2, 7.1.3): atrybut w przestrzeni bez prefiksu albo z prefiksem związanym na tym elemencie z inną przestrzenią dostaje prefiks już związany z jego przestrzenią na elemencie, a gdy takiego nie ma, nowy `ns_N` (bez prefiksu) albo `<prefiks>_N` jak w `xsltproc`; atrybut i element bez przestrzeni tracą prefiks; sprzeczny węzeł przestrzeni nazw przegrywa z nazwą elementu. Metoda `text` pomija komentarze i instrukcje przetwarzania (16.3). |
| OUT-014 | Brak węzła przestrzeni domyślnej zachowany w wyniku (7.1.1, 7.5): element wynikowy pod `xmlns=""`, kopia `xsl:copy` i `xsl:copy-of` elementu bez przestrzeni domyślnej pod elementem, który ją ma, dostają `xmlns=""` (ADR 0003). |
