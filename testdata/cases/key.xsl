<?xml version="1.0" encoding="UTF-8"?>
<!-- xsl:key, key() i generate-id() (XSLT 1.0 §12.2, §12.4): grupowanie metodą Muencha, klucz z kilkoma
     elementami xsl:key o tej samej nazwie, use dające zbiór węzłów, key() z napisem i ze zbiorem węzłów, klucz
     na atrybutach, nazwa klucza z prefiksem, key() w predykacie i we wzorcu, klucze w dokumencie z document('').
     Identyfikatory z generate-id() zależą od implementacji, więc wynik pokazuje tylko ich porównania. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:k="urn:keys" xmlns:p="urn:p"
    exclude-result-prefixes="k p">
  <xsl:output method="text" encoding="UTF-8"/>
  <xsl:key name="by-customer" match="order" use="@customer"/>
  <xsl:key name="by-city" match="order" use="@city"/>
  <xsl:key name="k:any" match="order" use="@id"/>
  <xsl:key name="k:any" match="item" use="@sku"/>
  <xsl:key name="by-sku" match="order" use="item/@sku"/>
  <xsl:key name="attr" match="@qty" use="."/>
  <xsl:key name="tag" match="order" use="@p:tag"/>
  <xsl:key name="self" match="k:entry" use="@code"/>
  <k:entry code="x">from the stylesheet</k:entry>
  <xsl:template match="/">
    <xsl:text>groups:</xsl:text>
    <xsl:for-each select="orders/order[generate-id() = generate-id(key('by-customer', @customer)[1])]">
      <xsl:sort select="@customer"/>
      <xsl:value-of select="concat(' ', @customer, '=', count(key('by-customer', @customer)))"/>
      <xsl:for-each select="key('by-customer', @customer)">
        <xsl:value-of select="concat(' ', @id)"/>
      </xsl:for-each>
    </xsl:for-each>
    <xsl:text>&#10;two declarations: </xsl:text>
    <xsl:value-of select="count(key('k:any', 'o3'))"/>,<xsl:value-of select="count(key('k:any', 'A'))"/>
    <xsl:text>&#10;node-set use: </xsl:text>
    <xsl:for-each select="key('by-sku', 'A')"><xsl:value-of select="@id"/>;</xsl:for-each>
    <xsl:text>&#10;node-set argument: </xsl:text>
    <xsl:for-each select="key('k:any', orders/ref/@to)"><xsl:value-of select="@id"/>;</xsl:for-each>
    <xsl:for-each select="key('by-city', orders/order/@city)"><xsl:value-of select="@id"/>;</xsl:for-each>
    <xsl:text>&#10;tokens are not split: </xsl:text>
    <xsl:value-of select="count(key('k:any', 'o2 o4'))"/>,<xsl:value-of select="count(key('tag', 'x y'))"/>,<xsl:value-of select="count(key('tag', 'x'))"/>
    <xsl:text>&#10;attributes: </xsl:text>
    <xsl:for-each select="key('attr', '1')"><xsl:value-of select="concat(../@sku, ../../@id)"/>;</xsl:for-each>
    <xsl:text>&#10;numbers as strings: </xsl:text>
    <xsl:value-of select="count(key('attr', 1))"/>,<xsl:value-of select="count(key('attr', 2 - 1))"/>,<xsl:value-of select="count(key('attr', '01'))"/>
    <xsl:text>&#10;missing: </xsl:text>
    <xsl:value-of select="count(key('by-customer', 'Zieliński'))"/>,<xsl:value-of select="count(key('k:any', orders/nothing))"/>
    <xsl:text>&#10;predicate: </xsl:text>
    <xsl:value-of select="count(orders/order[key('by-city', 'Gdańsk')/@id = @id])"/>
    <xsl:text>&#10;pattern: </xsl:text>
    <xsl:apply-templates select="orders/order" mode="pattern"/>
    <xsl:text>&#10;other document: </xsl:text>
    <xsl:for-each select="document('')"><xsl:value-of select="key('self', 'x')"/>,<xsl:value-of select="count(key('by-customer', 'Nowak'))"/></xsl:for-each>
    <xsl:text>&#10;ids: </xsl:text>
    <xsl:variable name="o1" select="orders/order[1]"/>
    <xsl:value-of select="generate-id($o1) = generate-id(orders/order[@id='o1'])"/>,<xsl:value-of select="generate-id($o1) = generate-id(orders/order[2])"/>,<xsl:value-of select="generate-id($o1/@id) = generate-id($o1/@customer)"/>,<xsl:value-of select="generate-id($o1) = generate-id($o1/@id)"/>,<xsl:value-of select="generate-id(/) = generate-id(document(''))"/>,<xsl:value-of select="generate-id(orders/nothing) = ''"/>,<xsl:value-of select="generate-id() = generate-id(/)"/>,<xsl:value-of select="string-length(generate-id($o1)) &gt; 0"/>,<xsl:value-of select="translate(substring(generate-id($o1), 1, 1), 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ', '') = ''"/>
    <xsl:text>&#10;</xsl:text>
  </xsl:template>
  <xsl:template match="key('by-city', 'Gdańsk')" mode="pattern">G</xsl:template>
  <xsl:template match="order" mode="pattern">.</xsl:template>
</xsl:stylesheet>
