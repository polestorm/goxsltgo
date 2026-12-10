<?xml version="1.0" encoding="UTF-8"?>
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="*"><imp2 name="{name()}"/></xsl:template>
  <xsl:template match="item" mode="m"><imp2m/></xsl:template>
</xsl:stylesheet>
