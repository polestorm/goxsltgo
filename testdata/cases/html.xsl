<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:output method="html" indent="no" doctype-public="-//W3C//DTD HTML 4.01//EN"/>
  <xsl:template match="/">
    <html>
      <head><meta http-equiv="Content-Type" content="text/plain"/><title>T &amp; &lt;t&gt; ż</title>
        <style>a &lt; b { x: "&amp;" }</style><script>if (a &lt; b &amp;&amp; c) {}</script></head>
      <body>
        <p class="a&amp;b" title="&lt;x&gt; &quot;q&quot; &amp;{x}">text &amp; &lt; &gt; " ' ż&#160;nbsp</p>
        <br/><hr/><img src="a.png" alt=""/><input type="checkbox" checked="checked" disabled="x" value=""/>
        <td></td><div/><span><xsl:value-of select="root/item[1]"/></span>
        <xsl:comment>c</xsl:comment>
        <a href="https://example.com/a b?x=ż&amp;y=1">link</a>
        <BR/><Input CHECKED="checked"/>
      </body>
    </html>
  </xsl:template>
</xsl:stylesheet>
