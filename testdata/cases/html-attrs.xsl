<!-- Zapis atrybutów i tekstu w metodzie html: zakres ustalony z obserwacji xsltproc (czarna skrzynka). -->
<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
<xsl:output method="html" indent="no"/>
<xsl:variable name="v">a b"ż&amp;&lt;&gt;'#%{}|^`[]@/:=?;,+$!*()~_.-&#9;&#10;x</xsl:variable>
<xsl:template match="/"><r>
<a href="a\b&#13;c d  " title="  lead&#13;cr"/><a href="&#x10000;x"/><p title='q"only'/><p>t&#160;&#13;&#xA0;x &#xE9; &amp; &lt; &gt;</p><script>a&lt;/b &amp;</script><style>p &gt; a {}</style>
<a href="{$v}" name="{$v}" title="{$v}" src="{$v}" action="{$v}" cite="{$v}" longdesc="{$v}" background="{$v}" data="{$v}" usemap="{$v}" codebase="{$v}" profile="{$v}" classid="{$v}" archive="{$v}" for="{$v}"/>
<img name="{$v}" src="  lead" href="x"/>
<form action=" sp"/>
<p title="only'apos" lang="both'&quot;"/>
<p title="amp &amp; brace &amp;{{ ent &amp;lt; end&amp;"/>
<x:y xmlns:x="urn:x" href="{$v}"/>
<p HREF="ż"/>
<a href="ż" xmlns:q="urn:q" q:href="ż"/>
</r></xsl:template></xsl:stylesheet>
