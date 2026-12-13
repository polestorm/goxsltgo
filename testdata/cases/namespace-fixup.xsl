<?xml version="1.0"?>
<!-- Prefiksy w wyniku (7.1.2, 7.1.3): atrybut w przestrzeni bez prefiksu albo z prefiksem związanym na elemencie
     inaczej dostaje nowy prefiks (ns_N, p_N jak xsltproc), atrybut i element bez przestrzeni tracą prefiks. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns="urn:d">
<xsl:output omit-xml-declaration="yes"/>
<xsl:template match="/">
<out xmlns:q="urn:q">
<xsl:element name="inner"><xsl:attribute name="a" namespace="urn:t">1</xsl:attribute></xsl:element>
<xsl:element name="e"><xsl:attribute name="b:x" namespace="">2</xsl:attribute></xsl:element>
<xsl:element name="p:e" namespace="urn:1"><xsl:attribute name="p:a" namespace="urn:2">3</xsl:attribute></xsl:element>
<xsl:element name="e" namespace=""><xsl:attribute name="p:a" namespace="urn:1">4</xsl:attribute><xsl:attribute name="p:b" namespace="urn:2">5</xsl:attribute></xsl:element>
<xsl:element name="e"><xsl:attribute name="a" namespace="urn:q">6</xsl:attribute></xsl:element>
<xsl:element name="p:e" namespace=""/>
</out>
</xsl:template>
</xsl:stylesheet>
