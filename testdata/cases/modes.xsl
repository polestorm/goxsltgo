<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out><xsl:apply-templates select="root/item"/>|<xsl:apply-templates select="root/item" mode="short"/>|<xsl:apply-templates select="root" mode="builtin"/></out>
  </xsl:template>
  <xsl:template match="item">[<xsl:value-of select="@n"/>]</xsl:template>
  <xsl:template match="item" mode="short"><xsl:value-of select="position()"/>/<xsl:value-of select="last()"/>;</xsl:template>
  <xsl:template match="b" mode="builtin">{B}</xsl:template>
</xsl:stylesheet>
