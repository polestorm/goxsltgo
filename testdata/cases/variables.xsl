<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="xml" indent="no"/>
  <xsl:variable name="b" select="concat($a, '-b')"/>
  <xsl:variable name="a" select="'A'"/>
  <xsl:param name="gp" select="count(//item)"/>
  <xsl:variable name="rtf"><x>1</x><y>2</y></xsl:variable>
  <xsl:variable name="empty"/>
  <xsl:template match="/">
    <out>
      <g><xsl:value-of select="$b"/>,<xsl:value-of select="$gp"/></g>
      <rtf s="{$rtf}"><xsl:copy-of select="$rtf"/><xsl:if test="$rtf">rtf-true</xsl:if><xsl:if test="string($rtf) = '12'">eq</xsl:if><xsl:if test="$rtf = 12">eqn</xsl:if></rtf>
      <e><xsl:value-of select="string-length($empty)"/><xsl:if test="$empty">!</xsl:if></e>
      <xsl:variable name="v" select="1"/>
      <xsl:for-each select="root/item">
        <xsl:variable name="w" select="concat('inner', @n, $v)"/>
        <i><xsl:value-of select="$w"/></i>
      </xsl:for-each>
      <xsl:for-each select="root/item"><xsl:variable name="w" select="@kind"/><k><xsl:value-of select="$w"/></k></xsl:for-each>
      <outer><xsl:value-of select="$v"/></outer>
      <xsl:call-template name="t"><xsl:with-param name="x" select="'passed'"/></xsl:call-template>
      <xsl:call-template name="t"/>
      <sg><xsl:call-template name="shadow-global"/></sg>
      <xsl:call-template name="t"><xsl:with-param name="x"><b>frag</b></xsl:with-param><xsl:with-param name="unknown" select="1"/></xsl:call-template>
    </out>
  </xsl:template>
  <xsl:variable name="g" select="'global'"/>
  <xsl:template name="shadow-global"><xsl:variable name="g" select="'local'"/><xsl:value-of select="$g"/></xsl:template>
  <xsl:template name="t">
    <xsl:param name="x" select="'default'"/>
    <xsl:param name="y" select="concat($x, '+y')"/>
    <t><xsl:copy-of select="$x"/>|<xsl:value-of select="$y"/></t>
  </xsl:template>
</xsl:stylesheet>
