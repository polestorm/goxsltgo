<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" encoding="US-ASCII" indent="no"/>
  <xsl:template match="/">
    <out a="zażółć é € &#x10000; &#xA0; &lt;&quot;">zażółć é € &#x10000; &#xA0; &lt; &amp; <xsl:text disable-output-escaping="yes">&lt;b&gt;ż€&lt;/b&gt;</xsl:text><xsl:comment> plain </xsl:comment><xsl:value-of select="concat('ł', 'Ł')"/></out>
  </xsl:template>
</xsl:stylesheet>
