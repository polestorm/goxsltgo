<?xml version="1.0"?>
<!-- Metoda text (16.3) zapisuje tylko węzły tekstu: komentarze i instrukcje przetwarzania wyniku znikają. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="text"/>
  <xsl:template match="/">
    <xsl:text>first&#10;</xsl:text>
    <xsl:comment>comment</xsl:comment>
    <xsl:processing-instruction name="pi">data</xsl:processing-instruction>
    <a><xsl:comment>inner</xsl:comment>element</a>
    <xsl:text>&#10;last&#10;</xsl:text>
  </xsl:template>
</xsl:stylesheet>
