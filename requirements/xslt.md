# Wymagania: XSLT 1.0

Status: przyjęte

Źródło: XSLT 1.0 (W3C REC 1999-11-16). Zakres v0.1: ADR 0001 i pomiar `docs/results/crd-usage.md`.

| Id | Wymaganie |
|---|---|
| XSL-001 | Arkusz: korzeń `xsl:stylesheet` albo `xsl:transform` z `version`; `xsl:import` przed innymi elementami najwyższego poziomu, `xsl:include` wklejający elementy; pierwszeństwo importu według drzewa importów (2.6.2); cykl importów daje `xslt-circular`. |
| XSL-002 | Wybór reguły (5.5): pierwszeństwo importu, potem priorytet, potem ostatnia w arkuszu; tryby; reguły wbudowane (5.8). |
| XSL-003 | Szablony nazwane i `xsl:call-template`; nieznana nazwa daje `xslt-unknown-template` przy kompilacji; dwa szablony o tej samej nazwie i pierwszeństwie to `xslt-stylesheet`. |
| XSL-004 | Zmienne i parametry (rozdz. 11): globalne obliczane leniwie z wykrywaniem cykli (`xslt-circular`), lokalne widoczne dla następnego rodzeństwa i jego potomków, przesłonięcie lokalnej zmiennej przez lokalną to `xslt-stylesheet`; fragmenty drzewa wyniku jako wartości; `xsl:with-param` i parametry domyślne; parametry z wywołania zastępują globalne `xsl:param`. |
| XSL-005 | Instrukcje: `apply-templates`, `call-template`, `for-each`, `if`, `choose`, `value-of`, `copy-of`, `text`, `variable`, `param`, `attribute`, `element`, `copy`, `comment`, `processing-instruction`, `number` z `value` i `format`, `message`, `fallback`; elementy wyniku dosłowne z szablonami wartości atrybutów i `exclude-result-prefixes`. |
| XSL-006 | `document()` (12.1) przez `Options.Resolver`, z adresem względnym do arkusza albo węzła, `document('')` jako sam arkusz; ten sam adres daje ten sam dokument (te same węzły). |
| XSL-007 | Funkcje XSLT spoza v0.1 (`key`, `format-number`, `generate-id`, `unparsed-entity-uri`, `element-available`, `function-available`) i elementy spoza v0.1 (`xsl:key`, `xsl:sort`, `xsl:strip-space`, `xsl:preserve-space`, `xsl:decimal-format`, `xsl:attribute-set`, `xsl:namespace-alias`, `xsl:apply-imports`, `disable-output-escaping="yes"`, arkusz uproszczony) dają przy kompilacji `xslt-unsupported`. |
| XSL-008 | Drzewo wyniku, którego XSLT zabrania (atrybut po dzieciach albo poza elementem, `--` lub końcowy `-` w komentarzu, `?>` w instrukcji przetwarzania), daje `xslt-result-tree` zamiast naprawy, jak w `xsltproc`. |
| XSL-009 | Tam, gdzie `xsltproc` odbiega od rekomendacji, goxsltgo trzyma się rekomendacji; lista różnic: ADR 0003. |
