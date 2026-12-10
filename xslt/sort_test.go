package xslt

import "testing"

// TestSortCaseOrder: case-order według przykładu z XSLT 1.0 §10 (A a B b albo a A b B); xsltproc ten atrybut
// pomija i porządkuje według punktów kodowych (ADR 0005).
// REQ: XSL-010
func TestSortCaseOrder(t *testing.T) {
	src := `<r><w>b</w><w>B</w><w>a</w><w>A</w><w>ą</w><w>Ą</w><w>ab</w><w>Ab</w><w>aB</w></r>`
	for _, c := range []struct{ attrs, want string }{
		{``, "AAbBaaBabbĄą"},
		{`case-order="upper-first"`, "AaAbaBabBbĄą"},
		{`case-order="lower-first"`, "aAabaBAbbBąĄ"},
		{`case-order="upper-first" order="descending"`, "ąĄbBabaBAbaA"},
	} {
		got, err := run(t, sheetHead+`<xsl:template match="/"><xsl:for-each select="r/w"><xsl:sort `+c.attrs+`/>`+
			`<xsl:value-of select="."/></xsl:for-each></xsl:template></xsl:stylesheet>`, src, Options{})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.attrs, got, c.want)
		}
	}
}

// TestSortErrors: xsl:sort poza miejscem albo z błędną wartością atrybutu.
// REQ: XSL-010
func TestSortErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:template match="/"><xsl:for-each select="*"><x/><xsl:sort/></xsl:for-each></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:sort/></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:call-template name="n"><xsl:sort/></xsl:call-template></xsl:template><xsl:template name="n"/>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:for-each select="*"><xsl:sort><x/></xsl:sort></xsl:for-each></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:for-each select="*"><xsl:sort order="up"/></xsl:for-each></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:for-each select="*"><xsl:sort data-type="date"/></xsl:for-each></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:for-each select="*"><xsl:sort case-order="{'mixed'}"/></xsl:for-each></xsl:template>`, CodeStylesheet},
	} {
		_, err := run(t, sheetHead+c.body+`</xsl:stylesheet>`, `<a><b/><c/></a>`, Options{})
		checkCode(t, err, c.code)
	}
	// QName z prefiksem jako data-type: znaczenie zależy od implementacji, tu sortowanie tekstowe
	got, err := run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:q"><xsl:output method="text"/>`+
		`<xsl:template match="/"><xsl:for-each select="r/w"><xsl:sort data-type="q:date"/><xsl:value-of select="."/></xsl:for-each></xsl:template></xsl:stylesheet>`,
		`<r><w>2</w><w>10</w><w>1</w></r>`, Options{})
	if err != nil || got != "1102" {
		t.Errorf("prefixed data-type: got %q, %v", got, err)
	}
}
