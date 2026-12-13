<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:a="urn:a" xmlns:b="urn:b" xmlns="urn:default" exclude-result-prefixes="b">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/">
    <out>
      <inner xmlns:c="urn:c"><c:x/><deep/></inner>
      <none xmlns=""><child/></none>
      <plain xmlns=""><xsl:copy-of select="root/*[local-name()='extra']"/></plain>
      <t attr="&#9;tab&#10;nl&#13;cr &lt; &gt; &amp; &quot;">text &#13; ]]&gt; end</t>
    </out>
  </xsl:template>
</xsl:stylesheet>
