<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:attribute-set (7.1.4) w elemencie wynikowym, xsl:element i xsl:copy; zbiór używający innych zbiorów;
     zbiór z importu; wartości z węzłem bieżącym miejsca użycia i zmienną globalną. Zbiory łączone z kilku
     deklaracji sprawdza TestAttributeSetMerge (kolejność atrybutów w xsltproc jest inna). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:s="urn:sets" xmlns:p="urn:p">
  <xsl:import href="attribute-set-imp.xsl"/>
  <xsl:output method="xml" indent="no"/>
  <xsl:variable name="g" select="'G'"/>
  <xsl:attribute-set name="base">
    <xsl:attribute name="class">base</xsl:attribute>
    <xsl:attribute name="where"><xsl:value-of select="name()"/>/<xsl:value-of select="$g"/></xsl:attribute>
  </xsl:attribute-set>
  <xsl:attribute-set name="s:more" use-attribute-sets="base">
    <xsl:attribute name="class">more</xsl:attribute>
    <xsl:attribute name="{concat('n', 'um')}"><xsl:value-of select="position()"/></xsl:attribute>
  </xsl:attribute-set>
  <xsl:attribute-set name="t">
    <xsl:attribute name="t">t</xsl:attribute>
    <xsl:attribute name="class">t</xsl:attribute>
  </xsl:attribute-set>
  <xsl:template match="/">
    <out>
      <lit xsl:use-attribute-sets="base" class="lit"/>
      <lit xsl:use-attribute-sets="base t"/>
      <lit xsl:use-attribute-sets="t base"/>
      <xsl:for-each select="root/item">
        <xsl:element name="el" use-attribute-sets="s:more">
          <xsl:attribute name="where">own</xsl:attribute>
        </xsl:element>
        <xsl:copy use-attribute-sets="imp"/>
      </xsl:for-each>
      <attr>
        <xsl:for-each select="root/@id">
          <xsl:copy use-attribute-sets="t"/>
        </xsl:for-each>
      </attr>
    </out>
  </xsl:template>
</xsl:stylesheet>
