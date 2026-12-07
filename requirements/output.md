# Wymagania: zapis wyniku

Status: przyjęte

Źródło: XSLT 1.0 rozdz. 16; kryterium zgodności: ADR 0002.

| Id | Wymaganie |
|---|---|
| OUT-001 | `xsl:output` scalane z modułów według pierwszeństwa importu; metoda domyślna `html`, gdy pierwszym elementem wyniku jest `html` bez przestrzeni nazw (16). Kodowanie inne niż UTF-8 i `cdata-section-elements` dają `xslt-unsupported`. |
| OUT-002 | Metoda `xml`: deklaracja XML, deklaracje przestrzeni nazw tylko tam, gdzie potrzebne, `<x/>` dla pustego elementu, ucieczki w tekście i atrybutach jak w `xsltproc`. |
| OUT-003 | Metoda `html` (16.2): elementy puste bez znacznika końcowego, atrybuty logiczne skrócone, `script` i `style` bez ucieczek, `meta` z `Content-Type` po `head`, atrybuty z adresem (`href`, `src`, `action`, `name` w `a`) z bajtami spoza ASCII jako `%HH`, wybór cudzysłowu jak w `xsltproc`. |
| OUT-004 | Metoda `text`: same wartości tekstowe, bez ucieczek. |
| OUT-005 | Korpus CRD (próbki w `testdata/samples`): warstwy 1 i 2 z ADR 0002 równe wyjściu `xsltproc` co do bajtu, warstwa 3 równa po normalizacji. Kryterium blokujące: FA(3) i FA(2). |
| OUT-006 | Przypadki syntetyczne (`testdata/cases`) równe wyjściu `xsltproc` (co do bajtu albo po normalizacji, według `cases.tsv`). |
| OUT-007 | Każdy `styl.xsl` z korpusu CRD się kompiluje. |
| OUT-008 | Ten sam arkusz, dokument i parametry dają ten sam wynik bajt w bajt. |

Status: szkic

| Id | Wymaganie |
|---|---|
| OUT-009 | Wcięcia `indent="yes"` co do bajtu jak w `xsltproc` (dziś: równe po normalizacji, warstwa 3). |
