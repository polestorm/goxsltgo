<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="html" indent="yes" doctype-system="base.dtd"/>
  <xsl:variable name="who" select="'base'"/>
  <xsl:param name="p" select="'base-param'"/>
  <xsl:template name="hello">hello from base;</xsl:template>
  <xsl:template name="only-base">only base, who=<xsl:value-of select="$who"/>;</xsl:template>
  <xsl:template match="item" priority="10">base-item;</xsl:template>
  <xsl:template match="code">base-code;</xsl:template>
</xsl:stylesheet>
