<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:apply-imports (5.6): reguły z modułów importowanych przez moduł bieżącej reguły, w jej trybie;
     reguła wbudowana, gdy żadna nie pasuje; bieżąca reguła przechodzi przez xsl:call-template. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:import href="apply-imports-imp.xsl"/>
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out>
      <xsl:apply-templates select="root/item"/>
      <xsl:apply-templates select="root/item" mode="m"/>
      <xsl:apply-templates select="root/code"/>
    </out>
  </xsl:template>
  <xsl:template match="item">
    <main n="{@n}"><xsl:apply-imports/></main>
  </xsl:template>
  <xsl:template match="item" mode="m">
    <m><xsl:call-template name="named"/></m>
  </xsl:template>
  <xsl:template name="named"><named><xsl:apply-imports/></named></xsl:template>
  <xsl:template match="code">
    <code><xsl:apply-imports/></code>
  </xsl:template>
</xsl:stylesheet>
