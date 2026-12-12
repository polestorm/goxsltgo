<out xsl:version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <!-- arkusz uproszczony (XSLT 2.3): element wynikowy z xsl:version jako cały arkusz -->
  <count><xsl:value-of select="count(//*)"/></count>
  <xsl:for-each select="//t">
    <t><xsl:value-of select="."/></t>
  </xsl:for-each>
</out>
