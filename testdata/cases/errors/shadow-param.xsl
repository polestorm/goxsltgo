<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="/"><xsl:call-template name="t"/></xsl:template>
  <xsl:template name="t"><xsl:param name="p"/><xsl:if test="true()"><xsl:variable name="p" select="2"/></xsl:if></xsl:template>
</xsl:stylesheet>
