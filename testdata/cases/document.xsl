<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:xs="http://www.w3.org/2001/XMLSchema">
  <xsl:output method="xml" indent="no"/>
  <xsl:variable name="codes" select="document('document-data.xml')"/>
  <xsl:template match="/">
    <out>
      <xsl:for-each select="root/code">
        <c><xsl:value-of select="$codes//xs:enumeration[@value = current()]/xs:annotation/xs:documentation"/></c>
      </xsl:for-each>
      <same><xsl:value-of select="count($codes | document('document-data.xml'))"/></same>
      <self><xsl:value-of select="count(document('')//xsl:template)"/></self>
    </out>
  </xsl:template>
</xsl:stylesheet>
