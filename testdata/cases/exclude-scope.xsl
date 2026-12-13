<?xml version="1.0"?>
<!-- exclude-result-prefixes działa tylko na xsl:stylesheet (7.1.1); na xsl:template to atrybut XSLT 2.0, którego
     arkusz 1.0 nie zna, więc przestrzeń zostaje w wyniku. -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:a="urn:a" xmlns:b="urn:b"
    exclude-result-prefixes="a">
  <xsl:output omit-xml-declaration="yes"/>
  <xsl:template match="/" xmlns:c="urn:c" exclude-result-prefixes="c">
    <out/>
  </xsl:template>
</xsl:stylesheet>
