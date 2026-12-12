<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
<xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>
<xsl:variable name="v"><xsl:text disable-output-escaping="yes">&lt;r/&gt;</xsl:text>&amp;<xsl:value-of select="'&lt;q&gt;'" disable-output-escaping="yes"/></xsl:variable>
<xsl:template match="/">
<out>
<a><xsl:text disable-output-escaping="yes">&lt;b&gt;x&amp;amp;&lt;/b&gt;</xsl:text>&lt;<xsl:value-of select="'&lt;i/&gt;'" disable-output-escaping="yes"/>&lt;<xsl:value-of select="'&lt;'" disable-output-escaping="no"/></a>
<c><xsl:copy-of select="$v"/></c>
<s><xsl:value-of select="$v"/></s>
<t at="{$v}"><xsl:attribute name="x"><xsl:text disable-output-escaping="yes">&lt;&amp;</xsl:text></xsl:attribute></t>
<xsl:comment><xsl:text disable-output-escaping="yes">&lt;c&gt;</xsl:text></xsl:comment>
<n><xsl:value-of select="string-length($v)"/></n>
</out>
</xsl:template>
</xsl:stylesheet>
