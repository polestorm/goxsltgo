<?xml version="1.0" encoding="UTF-8"?>
<!-- format-number() i xsl:decimal-format (XSLT 1.0 §12.3): grupowanie, cyfry obowiązkowe i opcjonalne, zaokrąglanie
     (połowa od zera na dokładnej wartości IEEE 754), podwzorzec ujemny, procent i promil, przedrostki i przyrostki,
     apostrofy, NaN i nieskończoność, format domyślny zmieniony i formaty nazwane (także z prefiksem). Tylko
     przypadki, w których xsltproc trzyma się rekomendacji (ADR 0005). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:q" xmlns:c="urn:cases"
    exclude-result-prefixes="q c">
  <xsl:output method="text" encoding="UTF-8"/>
  <xsl:decimal-format infinity="∞"/>
  <xsl:decimal-format name="eu" decimal-separator="," grouping-separator="."/>
  <xsl:decimal-format name="q:x" infinity="INF" minus-sign="−" NaN="n/a" grouping-separator=" " decimal-separator=","/>
  <xsl:decimal-format name="sym" percent="#" per-mille="m" digit="x" zero-digit="0" pattern-separator="|"/>
  <c:cases>
    <c n="1234567.891" p="#,##0.00"/><c n="1234567.891" p="#,##0.###"/><c n="1234.5678" p="#,##0.0#"/>
    <c n="0.5" p="0"/><c n="1.5" p="0"/><c n="2.5" p="0"/><c n="-0.5" p="0"/><c n="-2.5" p="0"/><c n="-0.4" p="0"/>
    <c n="0.125" p="0.00"/><c n="0.135" p="0.00"/><c n="1.005" p="0.00"/><c n="2.675" p="0.00"/>
    <c n="0.999" p="0.00"/><c n="9.999" p="#,##0.00"/><c n="999.999" p="#,##0.00"/>
    <c n="0.1" p="#"/><c n="0" p="#"/><c n="0" p="#.#"/><c n="0" p="0.#"/><c n="0" p=".00"/><c n="0.5" p=".00"/>
    <c n="12" p="#.00"/><c n="12" p="000"/><c n="12.3" p="00.000"/><c n="-0" p="0.0"/><c n="-0.01" p="0.0"/>
    <c n="-1234.5" p="#,##0.00;(#,##0.00)"/><c n="-1234.5" p="#,##0.00"/><c n="1234.5" p="#,##0.00;(#)"/>
    <c n="-5" p="0;-0"/><c n="-5" p="0;neg 0 x"/><c n="5" p="pos 0 x;neg 0 y"/><c n="-0.4" p="0;(0)"/>
    <c n="0.256" p="#%"/><c n="0.256" p="0.0%"/><c n="0.5" p="0.0%"/><c n="12" p="%0"/><c n="0.0256" p="#‰"/>
    <c n="1234567" p="#,###,##0"/><c n="1234567" p="#,##,###"/><c n="1234567" p="##,#0"/>
    <c n="12.5" p="ab0.0cd"/><c n="-12.5" p="ab0.0cd"/><c n="1234.5" p="$#,##0.00"/><c n="12" p="0''"/>
    <c n="0.000001234" p="0.##########"/><c n="NaN" p="0"/>
    <c n="1234567.891" p="#.##0,00" f="eu"/><c n="-1234567.891" p="# ##0,0" f="q:x"/><c n="x" p="0" f="q:x"/>
    <c n="0.256" p="0.0#" f="sym"/><c n="0.256" p="xm" f="sym"/><c n="-3" p="0|[0]" f="sym"/>
  </c:cases>
  <xsl:template match="/">
    <xsl:for-each select="document('')//c:cases/c">
      <xsl:value-of select="concat(@n, ' ', @p, ' ', @f, ' [')"/>
      <xsl:choose>
        <xsl:when test="@f"><xsl:value-of select="format-number(@n, @p, @f)"/></xsl:when>
        <xsl:otherwise><xsl:value-of select="format-number(@n, @p)"/></xsl:otherwise>
      </xsl:choose>
      <xsl:text>]&#10;</xsl:text>
    </xsl:for-each>
    <xsl:value-of select="concat(format-number(1 div 0, '0'), ' ', format-number(-1 div 0, '#,##0'), ' ', format-number(1 div 0, '0', 'q:x'), ' ', format-number(-1 div 0, '0', 'q:x'), ' ', format-number(12345, '#.##0', 'eu'))"/>
    <xsl:text>&#10;</xsl:text>
  </xsl:template>
</xsl:stylesheet>
