<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template name="t">1</xsl:template>
  <xsl:template name="t">2</xsl:template>
  <xsl:template match="/"><xsl:call-template name="t"/></xsl:template>
</xsl:stylesheet>
