<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="no"/>
  <xsl:variable name="sep" select="'/'"/>
  <xsl:template match="/">
    <out><xsl:apply-templates select="//title|//para|//@id"/><xsl:apply-templates select="//comment()"/></out>
  </xsl:template>
  <xsl:template match="title">
    <t v="{.}">
      <xsl:number/>|<xsl:number count="section"/>|<xsl:number level="multiple" count="chapter|section|appendix"/>|<xsl:number level="multiple" count="chapter|section" format="1.a"/>|<xsl:number level="multiple" count="chapter|section" format="I-1-a)"/>|<xsl:number level="multiple" count="chapter|section" format="(1)"/>|<xsl:number level="multiple" count="chapter|section" format="1#a"/>|<xsl:number level="multiple" count="chapter|section" format="{$sep}1"/>|<xsl:number level="any"/>|<xsl:number level="any" count="title|para"/>|<xsl:number level="any" count="title" from="chapter"/>|<xsl:number count="section|chapter" from="chapter"/>|<xsl:number level="multiple" count="chapter|section" from="chapter"/>|<xsl:number level="multiple" count="section" from="section"/>|<xsl:number count="nothing" format="[1]"/>|<xsl:number level="multiple" count="nothing" format="[1]"/>|<xsl:number level="multiple" count="*"/>|<xsl:number level="multiple" count="*" format="#"/>|<xsl:number level="multiple" count="*" format="x1y"/>|<xsl:number level="multiple" count="*" format="1 "/>
    </t>
  </xsl:template>
  <xsl:template match="para">
    <p v="{.}"><xsl:number/>|<xsl:number level="any"/>|<xsl:number level="any" count="para" from="section"/>|<xsl:number level="any" count="para[. != 'p2']"/>|<xsl:number level="multiple" count="node()"/>|<xsl:number level="any" count="node()"/>|<xsl:number level="any" count="text()"/></p>
  </xsl:template>
  <xsl:template match="comment()">
    <c v="{.}"><xsl:number/>|<xsl:number level="any"/>|<xsl:number level="multiple"/>|<xsl:number count="chapter"/></c>
  </xsl:template>
  <xsl:template match="@id">
    <a v="{.}"><xsl:number/>|<xsl:number level="any"/>|<xsl:number count="chapter"/>|<xsl:number level="multiple" count="chapter|section"/></a>
  </xsl:template>
</xsl:stylesheet>
