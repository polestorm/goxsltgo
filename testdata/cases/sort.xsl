<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:sort (XSLT 1.0 §10): klucze tekstowe i liczbowe, kierunek, kilka kluczy, stabilność, wartości atrybutów
     z szablonami ({}), position() i current() w kluczu, sortowanie w apply-templates z with-param. Bez case-order
     i lang: tam kolejność zależy od implementacji (ADR 0005). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="text" encoding="UTF-8"/>
  <xsl:param name="dir" select="'descending'"/>
  <xsl:template match="/">
    <xsl:text>text: </xsl:text>
    <xsl:for-each select="r/w"><xsl:sort select="."/>[<xsl:value-of select="."/>]</xsl:for-each>
    <xsl:text>&#10;text desc: </xsl:text>
    <xsl:for-each select="r/w"><xsl:sort select="." order="descending"/>[<xsl:value-of select="."/>]</xsl:for-each>
    <xsl:text>&#10;number: </xsl:text>
    <xsl:for-each select="r/w"><xsl:sort select="." data-type="number"/>[<xsl:value-of select="."/>]</xsl:for-each>
    <xsl:text>&#10;number desc: </xsl:text>
    <xsl:for-each select="r/w"><xsl:sort select="." data-type="number" order="descending"/>[<xsl:value-of select="."/>]</xsl:for-each>
    <xsl:text>&#10;stable desc: </xsl:text>
    <xsl:for-each select="r/i"><xsl:sort select="@k" order="descending"/><xsl:value-of select="."/></xsl:for-each>
    <xsl:text>&#10;two keys: </xsl:text>
    <xsl:for-each select="r/i">
      <xsl:sort select="@k"/>
      <xsl:sort select="@n" data-type="number" order="descending"/>
      <xsl:value-of select="concat(., ':', position(), '/', last(), ',')"/>
    </xsl:for-each>
    <xsl:text>&#10;position key: </xsl:text>
    <xsl:apply-templates select="r/i" mode="plain">
      <xsl:with-param name="p" select="'-'"/>
      <xsl:sort select="position()" data-type="number" order="descending"/>
    </xsl:apply-templates>
    <xsl:text>&#10;current key: </xsl:text>
    <xsl:for-each select="r/i"><xsl:sort select="concat(@k, current()/@n)"/><xsl:value-of select="."/></xsl:for-each>
    <xsl:text>&#10;avt: </xsl:text>
    <xsl:for-each select="r/i"><xsl:sort select="@k" order="{$dir}" data-type="{'text'}"/><xsl:value-of select="."/></xsl:for-each>
    <xsl:text>&#10;default select: </xsl:text>
    <xsl:for-each select="r/i"><xsl:sort/><xsl:sort select="@k"/><xsl:value-of select="."/></xsl:for-each>
    <xsl:text>&#10;children: </xsl:text>
    <xsl:apply-templates select="r"><xsl:sort select="@missing"/></xsl:apply-templates>
    <xsl:text>&#10;</xsl:text>
  </xsl:template>
  <xsl:template match="r"><xsl:apply-templates select="i" mode="plain"><xsl:sort select="@n" data-type="number"/></xsl:apply-templates></xsl:template>
  <xsl:template match="i" mode="plain"><xsl:param name="p" select="'+'"/><xsl:value-of select="concat($p, ., position())"/></xsl:template>
</xsl:stylesheet>
