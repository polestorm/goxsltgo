<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="/"><xsl:call-template name="loop"/></xsl:template>
  <xsl:template name="loop"><x><xsl:call-template name="loop"/></x></xsl:template>
</xsl:stylesheet>
