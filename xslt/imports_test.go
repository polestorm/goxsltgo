package xslt

import (
	"strings"
	"testing"
)

const xmlHead = `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>`

// TestAttributeSetMerge: deklaracje zbioru o tej samej nazwie łączą się od najniższego pierwszeństwa,
// w kolejności arkusza; każda dodaje najpierw atrybuty używanych zbiorów (w kolejności listy), potem własne,
// a późniejszy atrybut zastępuje wcześniejszy (7.1.4; przy remisie pierwszeństwa ostatni, jak pozwala
// rekomendacja). xsltproc w dwóch miejscach daje inne wartości (ADR 0003): w liście use-attribute-sets
// zbioru wygrywa u niego pierwszy zbiór, a atrybut własny o nazwie z szablonu wartości przegrywa z atrybutem
// użytego zbioru. Kolejność atrybutów nie jest częścią wyniku XSLT, więc porównujemy po sortowaniu.
// REQ: XSL-015
func TestAttributeSetMerge(t *testing.T) {
	imp := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:attribute-set name="s"><xsl:attribute name="a">imp-a</xsl:attribute><xsl:attribute name="e">imp-e</xsl:attribute></xsl:attribute-set>` +
		`</xsl:stylesheet>`
	main := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:import href="imp.xsl"/>` +
		`<xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>` +
		`<xsl:attribute-set name="s" use-attribute-sets="u"><xsl:attribute name="x">s1</xsl:attribute><xsl:attribute name="p">s1</xsl:attribute></xsl:attribute-set>` +
		`<xsl:attribute-set name="s" use-attribute-sets="t"><xsl:attribute name="x">s2</xsl:attribute><xsl:attribute name="q">s2</xsl:attribute></xsl:attribute-set>` +
		`<xsl:attribute-set name="t"><xsl:attribute name="t1">t</xsl:attribute><xsl:attribute name="p">t</xsl:attribute></xsl:attribute-set>` +
		`<xsl:attribute-set name="u"><xsl:attribute name="u1">u</xsl:attribute><xsl:attribute name="q">u</xsl:attribute></xsl:attribute-set>` +
		`<xsl:attribute-set name="v"><xsl:attribute name="v1">v</xsl:attribute><xsl:attribute name="p">v</xsl:attribute></xsl:attribute-set>` +
		`<xsl:attribute-set name="tv" use-attribute-sets="t v"/>` +
		`<xsl:attribute-set name="y" use-attribute-sets="t"><xsl:attribute name="{'p'}">y</xsl:attribute></xsl:attribute-set>` +
		`<xsl:template match="/"><r>` +
		`<e1 xsl:use-attribute-sets="s"/><e2 xsl:use-attribute-sets="t v"/><e3 xsl:use-attribute-sets="tv"/>` +
		`<e4 xsl:use-attribute-sets="y"/><e5 p="lit" xsl:use-attribute-sets="t"><xsl:attribute name="t1">own</xsl:attribute></e5>` +
		`</r></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(main), Options{BaseURI: "http://x.test/main.xsl", Resolver: func(uri string) ([]byte, error) {
		return []byte(imp), nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Transform(t.Context(), []byte(`<a/>`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `<r><e1 a="imp-a" e="imp-e" u1="u" q="s2" x="s2" p="t" t1="t"/><e2 t1="t" p="v" v1="v"/><e3 t1="t" p="v" v1="v"/>` +
		`<e4 p="y" t1="t"/><e5 t1="own" p="lit"/></r>`
	if g, w := sortAttrs(got), sortAttrs([]byte(want)); string(g) != string(w) {
		t.Errorf("got  %s\nwant %s", g, w)
	}
}

// TestAttributeSetErrors: nieznany zbiór, zbiór używający sam siebie, zła treść i zła nazwa.
// REQ: XSL-015
func TestAttributeSetErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:template match="/"><r xsl:use-attribute-sets="none"/></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:element name="r" use-attribute-sets="none"/></xsl:template>`, CodeStylesheet},
		{`<xsl:attribute-set name="a" use-attribute-sets="b"/><xsl:attribute-set name="b" use-attribute-sets="a"/>`, CodeCircular},
		{`<xsl:attribute-set name="a" use-attribute-sets="a"/>`, CodeCircular},
		{`<xsl:attribute-set name="a"><xsl:value-of select="1"/></xsl:attribute-set>`, CodeStylesheet},
		{`<xsl:attribute-set/>`, CodeStylesheet},
		{`<xsl:attribute-set name="a b"/>`, CodeStylesheet},
		{`<xsl:attribute-set name="q:a"/>`, CodeStylesheet},
		{`<xsl:attribute-set name="a" use-attribute-sets="q:b"/>`, CodeStylesheet},
	} {
		_, err := Compile([]byte(xmlHead+c.body+`</xsl:stylesheet>`), Options{})
		checkCode(t, err, c.code)
	}
	// zbiór liczony w miejscu użycia nie widzi zmiennych lokalnych tego miejsca
	_, err := run(t, xmlHead+`<xsl:attribute-set name="a"><xsl:attribute name="x"><xsl:value-of select="$v"/></xsl:attribute></xsl:attribute-set>`+
		`<xsl:template match="/"><xsl:variable name="v" select="1"/><r xsl:use-attribute-sets="a"/></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	if err == nil {
		t.Error("local variable visible in an attribute set")
	}
	// zbiory, które się mnożą, zatrzymuje limit wyniku
	var b strings.Builder
	b.WriteString(xmlHead + `<xsl:attribute-set name="s0"><xsl:attribute name="a">1</xsl:attribute></xsl:attribute-set>`)
	for i := 1; i <= 30; i++ {
		p := "s" + string(rune('0'+(i-1)%10)) + strings.Repeat("x", (i-1)/10)
		n := "s" + string(rune('0'+i%10)) + strings.Repeat("x", i/10)
		b.WriteString(`<xsl:attribute-set name="` + n + `" use-attribute-sets="` + p + ` ` + p + `"/>`)
	}
	b.WriteString(`<xsl:template match="/"><r xsl:use-attribute-sets="s0xxx"/></xsl:template></xsl:stylesheet>`)
	_, err = run(t, b.String(), `<a/>`, Options{MaxOutputNodes: 10000})
	checkCode(t, err, CodeLimitOutput)
}

// TestApplyImports: reguła wbudowana, gdy żaden import nie pasuje; brak bieżącej reguły w xsl:for-each
// i w zmiennej globalnej; xsl:apply-imports z treścią.
// REQ: XSL-014
func TestApplyImports(t *testing.T) {
	got, err := run(t, sheetHead+`<xsl:template match="b">[<xsl:apply-imports/>]</xsl:template></xsl:stylesheet>`, `<a><b>x<c>y</c></b></a>`, Options{})
	if err != nil || got != "[xy]" {
		t.Errorf("builtin: got %q, %v", got, err)
	}
	_, err = run(t, sheetHead+`<xsl:template match="/"><xsl:for-each select="*"><xsl:apply-imports/></xsl:for-each></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	checkCode(t, err, CodeStylesheet)
	_, err = run(t, sheetHead+`<xsl:variable name="g"><xsl:apply-imports/></xsl:variable><xsl:template match="/"><xsl:value-of select="$g"/></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	checkCode(t, err, CodeStylesheet)
	_, err = Compile([]byte(sheetHead+`<xsl:template match="/"><xsl:apply-imports><xsl:with-param name="p"/></xsl:apply-imports></xsl:template></xsl:stylesheet>`), Options{})
	checkCode(t, err, CodeStylesheet)
}

// TestNamespaceAlias: alias na przestrzeń pustą (#default bez przestrzeni domyślnej) zdejmuje prefiks;
// alias z #default bez przestrzeni domyślnej obejmuje elementy bez przestrzeni; błędne deklaracje.
// REQ: XSL-016
func TestNamespaceAlias(t *testing.T) {
	got, err := run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:o="urn:old">`+
		`<xsl:output method="xml" omit-xml-declaration="yes" indent="no"/><xsl:namespace-alias stylesheet-prefix="o" result-prefix="#default"/>`+
		`<xsl:template match="/"><o:e o:a="1"><x/></o:e></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	if want := `<e a="1"><x/></e>`; err != nil || got != want {
		t.Errorf("to null namespace: got %q, %v, want %q", got, err, want)
	}
	got, err = run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:n="urn:new" exclude-result-prefixes="n">`+
		`<xsl:output method="xml" omit-xml-declaration="yes" indent="no"/><xsl:namespace-alias stylesheet-prefix="#default" result-prefix="n"/>`+
		`<xsl:template match="/"><e a="1"/></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	if want := `<e xmlns="urn:new" a="1"/>`; err != nil || got != want {
		t.Errorf("from null namespace: got %q, %v, want %q", got, err, want)
	}
	for _, body := range []string{
		`<xsl:namespace-alias result-prefix="#default"/>`,
		`<xsl:namespace-alias stylesheet-prefix="#default"/>`,
		`<xsl:namespace-alias stylesheet-prefix="q" result-prefix="#default"/>`,
		`<xsl:namespace-alias stylesheet-prefix="" result-prefix="#default"/>`,
	} {
		_, err := Compile([]byte(xmlHead+body+`</xsl:stylesheet>`), Options{})
		checkCode(t, err, CodeStylesheet)
	}
}
