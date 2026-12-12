<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out>
      <xsl:for-each select="(//node())[position() &lt;= 6]">
        <n><xsl:number value="position() * 123456" grouping-separator="," grouping-size="3"/>|<xsl:number value="position() * 12" format="0001" grouping-separator="." grouping-size="2"/>|<xsl:number value="position() + 9" format="&#x661;"/>|<xsl:number value="position() * 100" format="i"/>|<xsl:number value="position() * 345" format="I"/>|<xsl:number value="position() * 130" format="a"/>|<xsl:number value="position() + 25" format="A"/>|<xsl:number value="position()" format="Z"/>|<xsl:number value="position()" format="11"/>|<xsl:number value="position()" format="10"/>|<xsl:number value="position()" format="(1.a)"/>|<xsl:number value="position()" format=" "/>|<xsl:number value="position()" format=". 1 ."/>|<xsl:number value="position() * 1000" grouping-separator="," grouping-size="0"/>|<xsl:number value="position() * 1000" grouping-separator=","/>|<xsl:number value="position() * 1000" grouping-size="3"/>|<xsl:number value="position() * 1000" grouping-separator="," grouping-size="x"/>|<xsl:number value="position() div 2"/></n>
      </xsl:for-each>
    </out>
  </xsl:template>
</xsl:stylesheet>
