<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:q" exclude-result-prefixes="q">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out a="{{literal}} {root/@id}" b="x{1+1}y">
      <xsl:attribute name="c">c-<xsl:value-of select="count(//item)"/></xsl:attribute>
      <xsl:attribute name="a">replaced</xsl:attribute>
      <xsl:attribute name="q:attr">ns-attr</xsl:attribute>
      <xsl:element name="made"><xsl:attribute name="k">v</xsl:attribute>m</xsl:element>
      <xsl:element name="{concat('dyn', '-', 'name')}"/>
      <xsl:element name="z:el" namespace="urn:z">ns</xsl:element>
      <xsl:element name="q:qel">q</xsl:element>
      <cp><xsl:for-each select="root/@id"><xsl:copy/></xsl:for-each><xsl:for-each select="root/processing-instruction() | root/comment()"><xsl:copy>copied</xsl:copy></xsl:for-each><xsl:for-each select="document('')//xsl:template"><xsl:copy/></xsl:for-each></cp>
      <xsl:copy-of select="root/item[3] | root/*[local-name()='extra']"/>
      <xsl:comment> a - b </xsl:comment>
      <xsl:processing-instruction name="pi">x y</xsl:processing-instruction>
      <xsl:text>  kept  </xsl:text>
      <sp xml:space="preserve">  <w/>  </sp>
      <nosp>  <w/>  </nosp>
    </out>
  </xsl:template>
</xsl:stylesheet>
