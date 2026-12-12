<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" doctype-public="-//X//DTD x//EN" doctype-system="x.dtd"/>
  <xsl:template match="/">
    <xsl:comment>a</xsl:comment><xsl:comment>b</xsl:comment>
    <xsl:processing-instruction name="p">q</xsl:processing-instruction>
    <out><a><b/></a><xsl:comment>in</xsl:comment></out>
    <xsl:comment>c</xsl:comment>
    <xsl:text>tail</xsl:text>
  </xsl:template>
</xsl:stylesheet>
