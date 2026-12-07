<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="/"><xsl:variable name="v" select="1"/><xsl:for-each select="*"><xsl:variable name="v" select="2"/><xsl:value-of select="$v"/></xsl:for-each></xsl:template>
</xsl:stylesheet>
