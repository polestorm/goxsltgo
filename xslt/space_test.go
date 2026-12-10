package xslt

import "testing"

// TestStripSpaceXMLSpace: xml:space="preserve" chroni białe węzły tekstu w elemencie i jego potomkach, bliższe
// xml:space="default" przywraca reguły arkusza (XSLT 1.0 §3.4); xsltproc pomija xml:space (ADR 0003).
// REQ: XSL-013
func TestStripSpaceXMLSpace(t *testing.T) {
	src := `<doc><pre xml:space="preserve"> <list>  </list> <inner xml:space="default"> <list>  </list> </inner> </pre> <x> </x></doc>`
	got, err := run(t, sheetHead+`<xsl:strip-space elements="*"/><xsl:template match="/">`+
		`<xsl:for-each select="//*"><xsl:value-of select="concat(name(), ':', count(text()), ' ')"/></xsl:for-each>`+
		`</xsl:template></xsl:stylesheet>`, src, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "doc:0 pre:3 list:1 inner:0 list:0 x:0 "; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// bez xsl:strip-space dokument czytamy bez filtra: wszystkie białe znaki zostają
	got, err = run(t, sheetHead+`<xsl:preserve-space elements="*"/><xsl:template match="/"><xsl:value-of select="count(//text())"/></xsl:template></xsl:stylesheet>`, src, Options{})
	if err != nil || got != "9" {
		t.Errorf("preserve-space only: got %q, %v", got, err)
	}
}

// TestStripSpaceErrors: deklaracje, które są błędem, i błąd dokumentu czytanego przez filtr.
// REQ: XSL-013
func TestStripSpaceErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:strip-space/>`, CodeStylesheet},
		{`<xsl:strip-space elements="q:*"/>`, CodeStylesheet},
		{`<xsl:preserve-space elements="q:a"/>`, CodeStylesheet},
		{`<xsl:strip-space elements="a/b"/>`, CodeStylesheet},
	} {
		_, err := Compile([]byte(sheetHead+c.body+`</xsl:stylesheet>`), Options{})
		checkCode(t, err, c.code)
	}
	_, err := run(t, sheetHead+`<xsl:strip-space elements="*"/><xsl:template match="/"/></xsl:stylesheet>`, `<a> <b></a>`, Options{})
	checkCode(t, err, CodeParse)
}
