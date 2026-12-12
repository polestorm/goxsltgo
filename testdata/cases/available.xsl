<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:t="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:q">
  <!-- function-available(), element-available() i system-property() z QName rozwijanym przestrzeniami nazw
       arkusza (XSLT 15); tylko nazwy, przy których xsltproc trzyma się rekomendacji -->
  <xsl:output method="xml" indent="yes"/>
  <xsl:template match="/">
    <r>
      <xsl:for-each select="document('')//q:f/@n">
        <f n="{.}"><xsl:value-of select="function-available(.)"/></f>
      </xsl:for-each>
      <xsl:for-each select="document('')//q:e/@n">
        <e n="{.}"><xsl:value-of select="element-available(.)"/></e>
      </xsl:for-each>
      <p><xsl:value-of select="system-property('t:vendor') != ''"/></p>
      <p><xsl:value-of select="system-property('xsl:version') &gt;= 1"/></p>
      <p><xsl:value-of select="system-property('q:version')"/></p>
      <p><xsl:value-of select="system-property('version')"/></p>
      <xsl:if test="function-available('q:missing')">
        <xsl:value-of select="q:missing()"/>
      </xsl:if>
      <xsl:choose>
        <xsl:when test="element-available('q:x')"><q:x/></xsl:when>
        <xsl:otherwise><no-q-x/></xsl:otherwise>
      </xsl:choose>
    </r>
  </xsl:template>
  <q:list>
    <q:f n="concat"/><q:f n="count"/><q:f n="last"/><q:f n="id"/><q:f n="lang"/><q:f n="round"/>
    <q:f n="translate"/><q:f n="substring-after"/><q:f n="normalize-space"/><q:f n="not"/>
    <q:f n="key"/><q:f n="document"/><q:f n="current"/><q:f n="format-number"/><q:f n="generate-id"/>
    <q:f n="system-property"/><q:f n="function-available"/><q:f n="element-available"/>
    <q:f n="foo"/><q:f n="q:f"/><q:f n="xsl:concat"/><q:f n="t:key"/><q:f n="node-set"/><q:f n="1bad"/>
    <q:e n="xsl:value-of"/><q:e n="xsl:if"/><q:e n="t:for-each"/><q:e n="xsl:apply-imports"/>
    <q:e n="xsl:number"/><q:e n="xsl:message"/><q:e n="xsl:fallback"/><q:e n="xsl:variable"/>
    <q:e n="xsl:copy"/><q:e n="xsl:template"/><q:e n="xsl:stylesheet"/><q:e n="xsl:output"/>
    <q:e n="xsl:key"/><q:e n="xsl:import"/><q:e n="xsl:attribute-set"/><q:e n="value-of"/>
    <q:e n="q:x"/><q:e n="xsl:foo"/>
  </q:list>
</xsl:stylesheet>
