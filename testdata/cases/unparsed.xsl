<?xml version="1.0"?>
<!-- unparsed-entity-uri() (XSLT 12.4): adres encji nieparsowanej z DTD dokumentu węzła kontekstu; pierwsza
     deklaracja wygrywa; nieznana nazwa i dokument bez DTD dają napis pusty. Adresy są bezwzględne, bo wyrocznia
     rozwija względne od ścieżki pliku, a test od adresu przypadków (rozwijanie: testy jednostkowe). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="text"/>
  <xsl:template match="/">
    <xsl:value-of select="function-available('unparsed-entity-uri')"/>
    <xsl:text>&#10;</xsl:text>
    <xsl:for-each select="r/e">
      <xsl:value-of select="concat('[', @ref, '] [', unparsed-entity-uri(@ref), ']&#10;')"/>
    </xsl:for-each>
    <xsl:value-of select="concat('number: [', unparsed-entity-uri(1), ']&#10;')"/>
    <xsl:for-each select="document('input.xml')">
      <xsl:value-of select="concat('no DTD: [', unparsed-entity-uri('abs'), ']&#10;')"/>
    </xsl:for-each>
  </xsl:template>
</xsl:stylesheet>
