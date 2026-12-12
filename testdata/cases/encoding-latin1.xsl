<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="html" encoding="ISO-8859-1" indent="no"/>
  <xsl:template match="/">
    <html><head><title>zażółć é</title></head><body><p title="ä ż € &#x10000;">zażółć é € &#xA0; ÿ <xsl:text disable-output-escaping="yes">&lt;b&gt;ż&lt;/b&gt;</xsl:text></p><a href="ä?x=ż">l</a><script>var a = "ascii";</script></body></html>
  </xsl:template>
</xsl:stylesheet>
