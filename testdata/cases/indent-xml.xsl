<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="yes" doctype-system="out.dtd" cdata-section-elements="c"/>
  <xsl:template match="/">
    <xsl:comment>top</xsl:comment>
    <xsl:processing-instruction name="pi">top</xsl:processing-instruction>
    <out a="1">
      <empty/><text>x</text>
      <mixed><d><e/></d>t<f><g/></f></mixed>
      <ws><o/><xsl:text> </xsl:text><o/></ws>
      <raw><o/><xsl:text disable-output-escaping="yes">&lt;r/&gt;</xsl:text></raw>
      <nested><xsl:comment>k</xsl:comment><xsl:processing-instruction name="p">q</xsl:processing-instruction><h><i>z</i><j/></h></nested>
      <c>cdata</c><c><o/></c>
      <xsl:for-each select="//item"><item n="{position()}"><xsl:value-of select="."/></item></xsl:for-each>
      <d1><d2><d3><d4><d5><d6><d7><d8><d9><d10><d11><d12><d13><d14><d15><d16><d17><d18><d19><d20><d21><d22><d23><d24><d25><d26><d27><d28><d29><d30><d31><d32><d33><x/></d33></d32></d31></d30></d29></d28></d27></d26></d25></d24></d23></d22></d21></d20></d19></d18></d17></d16></d15></d14></d13></d12></d11></d10></d9></d8></d7></d6></d5></d4></d3></d2></d1>
    </out>
    <xsl:comment>end</xsl:comment>
  </xsl:template>
</xsl:stylesheet>
