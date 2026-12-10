<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:strip-space i xsl:preserve-space (XSLT 1.0 §3.4): test nazwy, gwiazdka i prefiks:*, priorytet testów
     nazwy, pierwszeństwo importu, tekst z sekcją CDATA, węzły tekstu
     rozdzielone komentarzem, dokument z document(), id() z identyfikatorem z DTD po usunięciu białych znaków.
     Wynik: każdy węzeł tekstu w nawiasach, z długością. xml:space="preserve" sprawdza spec_test.go, bo xsltproc
     go pomija (ADR 0003). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:p="urn:p">
  <xsl:import href="space-imp.xsl"/>
  <xsl:output method="text" encoding="UTF-8"/>
  <xsl:strip-space elements="*"/>
  <xsl:preserve-space elements="keep p:*"/>
  <xsl:strip-space elements="p:x  sub"/>
  <xsl:template match="/">
    <xsl:apply-templates select="doc/*"/>
    <xsl:text>id: </xsl:text>
    <xsl:value-of select="count(id('i1 i2'))"/>
    <xsl:text>&#10;other: </xsl:text>
    <xsl:value-of select="count(document('space.xml')//text())"/>
    <xsl:text>&#10;</xsl:text>
  </xsl:template>
  <xsl:template match="*">
    <xsl:value-of select="concat(name(), ':', count(text()))"/>
    <xsl:for-each select="text()">[<xsl:value-of select="string-length()"/>]</xsl:for-each>
    <xsl:text> </xsl:text>
    <xsl:apply-templates select="*"/>
    <xsl:if test="not(parent::*/parent::*)"><xsl:text>&#10;</xsl:text></xsl:if>
  </xsl:template>
</xsl:stylesheet>
