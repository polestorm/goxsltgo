<xsl:stylesheet version="2.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <!-- tryb zgodności w przód (XSLT 2.5): version różne od 1.0 -->
  <xsl:output method="xml" indent="yes" future-attribute="x"/>
  <xsl:function name="f"/>
  <xsl:if test="true()">ignored at the top level</xsl:if>
  <xsl:template match="/">
    <r>
      <a><xsl:future-instruction select="1"><xsl:fallback>fb1</xsl:fallback>skipped<xsl:fallback>fb2</xsl:fallback></xsl:future-instruction></a>
      <b><xsl:if test="false()"><xsl:not-there/></xsl:if>not instantiated</b>
      <c><xsl:value-of select="count(//t)" separator=","/></c>
      <d><xsl:if test="function-available('matches')"><xsl:value-of select="matches('a', 'a')"/></xsl:if>guarded</d>
      <e><xsl:value-of select="element-available('xsl:future-instruction')"/></e>
      <f><xsl:for-each select="//sec" future="1"><xsl:next-match/></xsl:for-each>ok</f>
      <g><xsl:choose><xsl:when test="true()">when</xsl:when><xsl:future/></xsl:choose></g>
    </r>
  </xsl:template>
</xsl:stylesheet>
