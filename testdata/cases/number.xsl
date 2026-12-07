<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out>
      <xsl:for-each select="root/item">
        <n><xsl:number value="position()"/>|<xsl:number value="position()" format="01"/>|<xsl:number value="position() + 25" format="a"/>|<xsl:number value="position() * 7" format="A"/>|<xsl:number value="position() + 1993" format="I"/>|<xsl:number value="position() * 4" format="i"/>|<xsl:number value="position()" format=" (1) "/>|<xsl:number value="position()" format="1. "/>|<xsl:number value="2.5"/></n>
      </xsl:for-each>
    </out>
  </xsl:template>
</xsl:stylesheet>
