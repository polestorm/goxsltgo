<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:import href="imp-base.xsl"/>
  <xsl:include href="imp-inc.xsl"/>
  <xsl:output method="xml" indent="no"/>
  <xsl:variable name="who" select="'main'"/>
  <xsl:template match="/">
    <out p="{$p}"><xsl:call-template name="hello"/><xsl:call-template name="only-base"/><xsl:call-template name="included"/><xsl:apply-templates select="root/item|root/code"/></out>
  </xsl:template>
  <xsl:template name="hello">hello from main;</xsl:template>
  <xsl:template match="item">main-item;</xsl:template>
</xsl:stylesheet>
