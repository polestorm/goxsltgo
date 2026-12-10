<?xml version="1.0" encoding="UTF-8"?>
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:attribute-set name="imp">
    <xsl:attribute name="from">imp</xsl:attribute>
    <xsl:attribute name="n"><xsl:value-of select="@n * 10"/></xsl:attribute>
  </xsl:attribute-set>
</xsl:stylesheet>
