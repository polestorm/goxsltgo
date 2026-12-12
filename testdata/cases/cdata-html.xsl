<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:p">
  <xsl:output method="html" indent="no" cdata-section-elements="s q:x"/>
  <xsl:output cdata-section-elements="t"/>
  <xsl:output xmlns="urn:d" cdata-section-elements="y"/>
  <xsl:template match="/">
    <out><s>a&lt;b]]&gt;c</s><s/><s><e>in</e>tail&amp;</s><q:x>pref</q:x><t>tt</t><s><xsl:text disable-output-escaping="yes">&lt;raw&gt;</xsl:text>z</s><s>x]]]]&gt;y</s><s>&#x10000;</s><s>a<xsl:comment>m</xsl:comment>b</s><y xmlns="urn:d">def</y><y>nodef</y><e><s>deep</s></e><s><xsl:value-of select="'v'"/><xsl:text>w</xsl:text></s></out>
  </xsl:template>
</xsl:stylesheet>
