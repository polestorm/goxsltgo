<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:namespace-alias (7.1.1): arkusz piszący arkusz; alias z prefiksem i z #default, przestrzeń atrybutów,
     węzły przestrzeni nazw; xsl:element nie podlega aliasom. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"
    xmlns:axsl="urn:alias" xmlns:o="urn:old" xmlns:n="urn:new" xmlns="urn:def"
    exclude-result-prefixes="n">
  <xsl:namespace-alias stylesheet-prefix="axsl" result-prefix="xsl"/>
  <xsl:namespace-alias stylesheet-prefix="o" result-prefix="#default"/>
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <axsl:stylesheet version="1.0">
      <axsl:template match="item" o:at="1">
        <axsl:value-of select="@n"/>
        <o:e o:at="{count(root/item)}"><plain/></o:e>
      </axsl:template>
      <xsl:element name="o:q"/>
    </axsl:stylesheet>
  </xsl:template>
</xsl:stylesheet>
