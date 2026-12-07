<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="text"/>
  <xsl:template match="/"><a>&lt;tekst&gt; &amp; </a><xsl:for-each select="root/item"><xsl:value-of select="@n"/>;</xsl:for-each></xsl:template>
</xsl:stylesheet>
