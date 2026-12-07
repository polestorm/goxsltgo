<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:p="urn:p">
  <xsl:output method="xml" indent="no"/>
  <xsl:template match="/"><out><xsl:apply-templates select="root/*|root/@*|root/text()[2] | root/comment() | root/processing-instruction()"/></out></xsl:template>
  <xsl:template match="*">any;</xsl:template>
  <xsl:template match="p:*">p-any;</xsl:template>
  <xsl:template match="item">item;</xsl:template>
  <xsl:template match="item[@kind='a']">item-a;</xsl:template>
  <xsl:template match="root/item[@n='2']">item-2;</xsl:template>
  <xsl:template match="item[@n='1']" priority="-1">low;</xsl:template>
  <xsl:template match="empty" priority="5">empty5;</xsl:template>
  <xsl:template match="node()" priority="-3">node-low;</xsl:template>
  <xsl:template match="text()">text;</xsl:template>
  <xsl:template match="@id">id;</xsl:template>
  <xsl:template match="code">first-code;</xsl:template>
  <xsl:template match="code">last-code;</xsl:template>
</xsl:stylesheet>
