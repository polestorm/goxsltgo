<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:q" extension-element-prefixes="q">
  <!-- elementy rozszerzeń (XSLT 14.1) i xsl:fallback (15): goxsltgo nie ma rozszerzeń, więc wykonuje treść
       każdego xsl:fallback po kolei -->
  <xsl:output method="xml" indent="no"/>
  <q:top-level-ignored/>
  <xsl:template match="/">
    <r>
      <xsl:variable name="w" select="2"/>
      <q:x a="1">t<xsl:fallback>fb</xsl:fallback>u<xsl:fallback>fb2-<xsl:value-of select="$w"/></xsl:fallback></q:x>
      <q:x><q:y><xsl:fallback>inner</xsl:fallback></q:y><xsl:fallback>outer</xsl:fallback></q:x>
      <q:x><xsl:fallback><b><xsl:value-of select="name(*)"/></b></xsl:fallback></q:x>
      <xsl:if test="false()"><q:never/></xsl:if>
      <xsl:fallback>alone</xsl:fallback>ok
    </r>
  </xsl:template>
</xsl:stylesheet>
