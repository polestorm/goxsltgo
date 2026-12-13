package xslt

import (
	"context"
	"testing"
	"time"
)

func run(t *testing.T, sheet, src string, opts Options) (string, error) {
	t.Helper()
	s, err := Compile([]byte(sheet), opts)
	if err != nil {
		return "", err
	}
	out, err := s.Transform(context.Background(), []byte(src), nil)
	return string(out), err
}

const sheetHead = `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output method="text"/>`

// TestSpecWhereXsltprocDiffers: zachowanie według rekomendacji tam, gdzie xsltproc od niej odbiega (ADR 0003).
// REQ: XSL-009, XP-005, OUT-014
func TestSpecWhereXsltprocDiffers(t *testing.T) {
	cases := []struct{ name, body, want string }{
		// XSLT 11.1: fragment drzewa wyniku zachowuje się jak zbiór z jednym węzłem korzenia; xsltproc daje false
		{"rtf-equals-string", `<xsl:variable name="r"><x>1</x><y>2</y></xsl:variable><xsl:template match="/"><xsl:value-of select="$r = '12'"/></xsl:template>`, "true"},
		// XPath 4.2: liczba bez wykładnika; xsltproc pisze 1.23456789012e+11
		{"large-number", `<xsl:template match="/"><xsl:value-of select="123456789012"/></xsl:template>`, "123456789012"},
		// XPath 4.2: tyle cyfr, ile trzeba do jednoznacznego odróżnienia liczby; xsltproc daje 15 cyfr
		{"one-third", `<xsl:template match="/"><xsl:value-of select="1 div 3"/></xsl:template>`, "0.3333333333333333"},
		{"tiny-number", `<xsl:template match="/"><xsl:value-of select="0.000001"/></xsl:template>`, "0.000001"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(t, sheetHead+c.body+`</xsl:stylesheet>`, `<a/>`, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
	// XSLT 7.5: xsl:copy kopiuje węzły przestrzeni nazw elementu, także dziedziczone; xsltproc kopiuje tylko
	// deklaracje z samego elementu
	got, err := run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>`+
		`<xsl:template match="/"><r><xsl:for-each select="*/item"><xsl:copy/></xsl:for-each></r></xsl:template></xsl:stylesheet>`,
		`<root xmlns:p="urn:p"><item/></root>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<r><item xmlns:p="urn:p"/></r>`; got != want {
		t.Errorf("xsl:copy: got %q, want %q", got, want)
	}
	// XSLT 7.5 i 7.1.1: element bez węzła przestrzeni domyślnej (kopia, xsl:copy, element wynikowy z xmlns="")
	// pod elementem z przestrzenią domyślną dostaje xmlns=""; xsltproc pisze je tylko przy deklaracji xmlns=""
	// w źródle albo w arkuszu, więc kopia elementu z dokumentu bez przestrzeni domyślnej ją zyskuje
	got, err = run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>`+
		`<xsl:template match="/"><r xmlns="urn:d"><xsl:copy-of select="*/*"/><xsl:for-each select="*/*"><xsl:copy/></xsl:for-each><q:e xmlns:q="urn:q" xmlns=""/></r></xsl:template></xsl:stylesheet>`,
		`<root><p:x xmlns:p="urn:p"><y/></p:x></root>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<r xmlns="urn:d"><p:x xmlns:p="urn:p" xmlns=""><y/></p:x><p:x xmlns:p="urn:p" xmlns=""/><q:e xmlns:q="urn:q" xmlns=""/></r>`; got != want {
		t.Errorf("default namespace undeclaration: got %q, want %q", got, want)
	}
	// XSLT 7.1.1: element wynikowy dostaje węzły przestrzeni nazw elementu z arkusza, także wewnątrz instrukcji;
	// xsltproc zostawia je tylko elementom stojącym wprost w xsl:template (tu pomija xmlns:t na z i w)
	got, err = run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:t="urn:t"><xsl:output method="xml" omit-xml-declaration="yes" indent="no"/>`+
		`<xsl:template match="/"><xsl:element name="r"><xsl:if test="true()"><z/></xsl:if><xsl:for-each select="*"><w/></xsl:for-each></xsl:element></xsl:template></xsl:stylesheet>`,
		`<a/>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := `<r><z xmlns:t="urn:t"/><w xmlns:t="urn:t"/></r>`; got != want {
		t.Errorf("literal result element: got %q, want %q", got, want)
	}
	// XSLT 16.1: doctype-public bez doctype-system nie daje deklaracji typu; xsltproc pisze PUBLIC "x" ""
	got, err = run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output doctype-public="x"/>`+
		`<xsl:template match="/"><a/></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "<?xml version=\"1.0\"?>\n<a/>\n"; got != want {
		t.Errorf("doctype-public alone: got %q, want %q", got, want)
	}
	// XSLT 16.1: metoda xml zawsze pisze deklarację XML, gdy omit-xml-declaration nie jest yes; xsltproc przy
	// pustym wyniku nie pisze nic
	got, err = run(t, `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">`+
		`<xsl:template match="/"/></xsl:stylesheet>`, `<a/>`, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if want := "<?xml version=\"1.0\"?>\n"; got != want {
		t.Errorf("empty result: got %q, want %q", got, want)
	}
}

// TestLimits: limity głębokości i rozmiaru wyniku, anulowanie kontekstu.
// REQ: SAFE-002, SAFE-003
func TestLimits(t *testing.T) {
	loop := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:template match="/"><xsl:call-template name="l"/></xsl:template>` +
		`<xsl:template name="l"><x/><xsl:call-template name="l"/></xsl:template></xsl:stylesheet>`
	_, err := run(t, loop, `<a/>`, Options{MaxDepth: 50})
	checkCode(t, err, CodeLimitDepth)

	wide := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:template match="/"><r><xsl:for-each select="//node()"><xsl:for-each select="//node()"><x/></xsl:for-each></xsl:for-each></r></xsl:template></xsl:stylesheet>`
	_, err = run(t, wide, `<a><b/><b/><b/><b/><b/><b/><b/><b/><b/><b/></a>`, Options{MaxOutputNodes: 50})
	checkCode(t, err, CodeLimitOutput)

	// wykładniczy arkusz: bez anulowania biegłby bardzo długo
	slow := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:template match="/"><xsl:call-template name="f"><xsl:with-param name="n" select="40"/></xsl:call-template></xsl:template>` +
		`<xsl:template name="f"><xsl:param name="n"/><xsl:if test="$n &gt; 0">` +
		`<xsl:call-template name="f"><xsl:with-param name="n" select="$n - 1"/></xsl:call-template>` +
		`<xsl:call-template name="f"><xsl:with-param name="n" select="$n - 1"/></xsl:call-template></xsl:if></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(slow), Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = s.Transform(ctx, []byte(`<a/>`), nil)
	checkCode(t, err, CodeCanceled)
	if d := time.Since(start); d > 2*time.Second {
		t.Errorf("cancellation took %v", d)
	}
}

// TestParams: parametry z wywołania zastępują globalne xsl:param jako napisy; xsl:variable nie zastępują.
// REQ: XSL-004
func TestParams(t *testing.T) {
	sheet := sheetHead + `<xsl:param name="p" select="'default'"/><xsl:variable name="v" select="'var'"/>` +
		`<xsl:template match="/"><xsl:value-of select="concat($p, '|', $v)"/></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(sheet), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		params Params
		want   string
	}{{nil, "default|var"}, {Params{"p": "x<y", "v": "no"}, "x<y|var"}} {
		got, err := s.Transform(context.Background(), []byte(`<a/>`), c.params)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != c.want {
			t.Errorf("params %v: got %q, want %q", c.params, got, c.want)
		}
	}
}

// TestResolverErrors: brak Resolvera i błąd Resolvera dają CodeResolve.
// REQ: SAFE-001, XSL-006
func TestResolverErrors(t *testing.T) {
	imp := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:import href="x.xsl"/></xsl:stylesheet>`
	_, err := Compile([]byte(imp), Options{BaseURI: "http://x.test/a.xsl"})
	checkCode(t, err, CodeResolve)
	_, err = Compile([]byte(imp), Options{BaseURI: "http://x.test/a.xsl", Resolver: func(string) ([]byte, error) {
		return nil, context.DeadlineExceeded
	}})
	checkCode(t, err, CodeResolve)
	doc := sheetHead + `<xsl:template match="/"><xsl:value-of select="count(document('y.xml'))"/></xsl:template></xsl:stylesheet>`
	_, err = run(t, doc, `<a/>`, Options{})
	checkCode(t, err, CodeResolve)
}
