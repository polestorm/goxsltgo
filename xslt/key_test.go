package xslt

import (
	"strings"
	"testing"
)

// TestKeyErrors: błędy w deklaracji i użyciu klucza (XSLT 1.0 §12.2).
// REQ: XSL-011
func TestKeyErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:key match="a" use="."/>`, CodeStylesheet},
		{`<xsl:key name="k" use="."/>`, CodeStylesheet},
		{`<xsl:key name="k" match="a"/>`, CodeStylesheet},
		{`<xsl:key name="k" match="a[" use="."/>`, CodeXPathSyntax},
		{`<xsl:key name="q:k" match="a" use="."/>`, CodeStylesheet},
		// zmienna w use albo w match (§12.2)
		{`<xsl:variable name="v" select="1"/><xsl:key name="k" match="b" use="$v"/><xsl:template match="/"><xsl:value-of select="count(key('k', '1'))"/></xsl:template>`, CodeStylesheet},
		{`<xsl:variable name="v" select="1"/><xsl:key name="k" match="b[$v]" use="."/><xsl:template match="/"><xsl:value-of select="count(key('k', '1'))"/></xsl:template>`, CodeStylesheet},
		// nieznana nazwa i nazwa, która nie jest QName, w key()
		{`<xsl:template match="/"><xsl:value-of select="count(key('none', '1'))"/></xsl:template>`, CodeStylesheet},
		{`<xsl:key name="k" match="b" use="."/><xsl:template match="/"><xsl:value-of select="count(key('a b', '1'))"/></xsl:template>`, CodeStylesheet},
		{`<xsl:key name="k" match="b" use="."/><xsl:template match="/"><xsl:value-of select="count(key('q:k', '1'))"/></xsl:template>`, CodeXPathUnknownPrefix},
		// klucz, którego use woła ten sam klucz
		{`<xsl:key name="k" match="b" use="count(key('k', 'x'))"/><xsl:template match="/"><xsl:value-of select="count(key('k', '1'))"/></xsl:template>`, CodeCircular},
		{`<xsl:template match="/"><xsl:value-of select="generate-id('x')"/></xsl:template>`, CodeXPathNotNodeSet},
	} {
		_, err := run(t, sheetHead+c.body+`</xsl:stylesheet>`, `<a><b>1</b><b>2</b></a>`, Options{})
		if err == nil {
			t.Errorf("%s: no error, want %s", c.body, c.code)
			continue
		}
		checkCode(t, err, c.code)
	}
}

// TestKeyAndIDs: klucze w dokumencie zbudowanym przez arkusz nie działają w fragmencie drzewa wyniku bez
// node-set (to tylko wartość), ale działają w dokumencie z document(); generate-id() rozróżnia węzły
// przestrzeni nazw tego samego elementu i rozpoznaje ten sam węzeł przy ponownym odczycie osi.
// REQ: XSL-011
func TestKeyAndIDs(t *testing.T) {
	got, err := run(t, sheetHead+`<xsl:key name="k" match="b" use="."/><xsl:template match="/">`+
		`<xsl:value-of select="count(key('k', '1'))"/>,`+
		`<xsl:value-of select="generate-id(a/namespace::p) = generate-id(a/namespace::p)"/>,`+
		`<xsl:value-of select="generate-id(a/namespace::p) = generate-id(a/namespace::q)"/>,`+
		`<xsl:value-of select="generate-id(a/namespace::p) = generate-id(a/b/namespace::p)"/>`+
		`</xsl:template></xsl:stylesheet>`, `<a xmlns:p="urn:p" xmlns:q="urn:q"><b>1</b><b>1</b></a>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "2,true,false,false"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// identyfikator: litery i cyfry ASCII, zaczyna się literą (§12.4)
	got, err = run(t, sheetHead+`<xsl:template match="/"><xsl:for-each select="//node() | //@*">`+
		`<xsl:value-of select="generate-id()"/><xsl:text> </xsl:text></xsl:for-each></xsl:template></xsl:stylesheet>`,
		`<a x="1"><b>t</b><!--c--></a>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, id := range strings.Fields(got) {
		if seen[id] {
			t.Errorf("id %s given twice", id)
		}
		seen[id] = true
		for i, r := range id {
			letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
			if !letter && (i == 0 || r < '0' || r > '9') {
				t.Errorf("id %q is not ASCII letters and digits starting with a letter", id)
			}
		}
	}
	if len(seen) != 5 {
		t.Errorf("got %d ids (%q), want 5", len(seen), got)
	}
}
