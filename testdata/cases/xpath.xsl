<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:p="urn:p">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out>
      <v><xsl:value-of select="-0 * 1"/></v>
      <v><xsl:value-of select="1 div 4"/>,<xsl:value-of select="12345678"/>,<xsl:value-of select="-2.5 * 2"/></v>
      <v><xsl:value-of select="system-property('xsl:vendor') != ''"/></v>
      <v><xsl:value-of select="sum(//item/@n) div count(//item)"/></v>
      <v><xsl:value-of select="round(-1.5)"/>,<xsl:value-of select="round(1.5)"/>,<xsl:value-of select="floor(-0.5)"/></v>
      <v><xsl:value-of select="number('abc')"/>,<xsl:value-of select="1 div 0"/></v>
      <v><xsl:value-of select="//item[@n &gt; 1][last()]"/></v>
      <v><xsl:value-of select="count(//item[. = //item])"/></v>
      <v><xsl:value-of select="name(//*[namespace-uri() = 'urn:p'])"/>,<xsl:value-of select="local-name(//@p:attr)"/></v>
      <v><xsl:value-of select="translate(//p:extra, 'ąćęłńóśźż', 'acelnoszz')"/></v>
      <v><xsl:value-of select="substring(//p:extra, 3, 4)"/>|<xsl:value-of select="string-length(//p:extra)"/></v>
      <v><xsl:value-of select="count(//node())"/>,<xsl:value-of select="count(//text())"/>,<xsl:value-of select="count(//@*)"/></v>
      <v><xsl:value-of select="count(/root/item[2]/following::*)"/>,<xsl:value-of select="count(/root/item[2]/preceding::node())"/></v>
      <v><xsl:for-each select="//item"><xsl:value-of select="count(current()/preceding-sibling::item)"/></xsl:for-each></v>
      <v><xsl:for-each select="//item"><xsl:value-of select="//item[@n = current()/@n]/@kind"/></xsl:for-each></v>
      <v><xsl:value-of select="boolean(//item[@kind='c']) or 'x' = 'x'"/></v>
      <v><xsl:value-of select="count(//item/ancestor-or-self::*)"/>,<xsl:value-of select="count((//item)[1]/self::item)"/></v>
      <v><xsl:value-of select="count(//p:extra/namespace::*)"/></v>
      <v><xsl:value-of select="lang('pl')"/></v>
    </out>
  </xsl:template>
</xsl:stylesheet>
