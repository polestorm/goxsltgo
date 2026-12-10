<?xml version="1.0" encoding="UTF-8"?>
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:import href="apply-imports-imp2.xsl"/>
  <xsl:template match="item[@kind='a']">
    <imp kind="{@kind}"><xsl:apply-imports/></imp>
  </xsl:template>
</xsl:stylesheet>
