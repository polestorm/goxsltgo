package xslt

import (
	"context"
	"errors"
	"testing"
)

// TestCDATAImported: cdata-section-elements z modułu importowanego też działa, bo wartość to suma ze wszystkich
// xsl:output (16); xsltproc bierze tylko moduł o najwyższym pierwszeństwie (ADR 0003).
// REQ: OUT-011
func TestCDATAImported(t *testing.T) {
	imp := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:p="urn:p">` +
		`<xsl:output cdata-section-elements="p:x"/></xsl:stylesheet>`
	main := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform" xmlns:q="urn:p">` +
		`<xsl:import href="imp.xsl"/><xsl:output omit-xml-declaration="yes" indent="no" cdata-section-elements="s"/>` +
		`<xsl:template match="/"><out><q:x>a</q:x><s>b</s></out></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(main), Options{BaseURI: "http://x.test/main.xsl", Resolver: func(uri string) ([]byte, error) {
		if uri == "http://x.test/imp.xsl" {
			return []byte(imp), nil
		}
		return nil, errors.New("not found")
	}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Transform(context.Background(), []byte(`<a/>`), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := `<out xmlns:q="urn:p"><q:x><![CDATA[a]]></q:x><s><![CDATA[b]]></s></out>`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

// TestOutputErrors: błędne wartości disable-output-escaping i cdata-section-elements.
// REQ: OUT-010, OUT-011
func TestOutputErrors(t *testing.T) {
	for _, body := range []string{
		`<xsl:template match="/"><xsl:text disable-output-escaping="maybe">x</xsl:text></xsl:template>`,
		`<xsl:template match="/"><xsl:value-of select="1" disable-output-escaping="YES"/></xsl:template>`,
		`<xsl:output cdata-section-elements="n:a"/><xsl:template match="/"/>`,
		`<xsl:output cdata-section-elements="1a"/><xsl:template match="/"/>`,
	} {
		_, err := Compile([]byte(sheetHead+body+`</xsl:stylesheet>`), Options{})
		checkCode(t, err, CodeStylesheet)
	}
}

// TestEncodings: kodowania, których wyrocznia nie sprawdza (xsltproc psuje wynik w ISO-8859-2 i windows-1250),
// sekcje CDATA dzielone wokół znaku spoza kodowania (16.1; xsltproc wstawia odwołanie do środka sekcji, ADR 0003)
// i UTF-16 ze znacznikiem kolejności bajtów.
// REQ: OUT-012
func TestEncodings(t *testing.T) {
	for _, c := range []struct{ enc, extra, body, want string }{
		{"ISO-8859-2", "", "zażółć €", "za\xbf\xf3\xb3\xe6 &#8364;"},
		{"latin2", "", "Ź", "\xac"},
		{"windows-1250", "", "zażółć €", "za\xbf\xf3\xb3\xe6 \x80"},
		{"CP1250", "", "ś ", "\x9c\xa0"},
		{"US-ASCII", ` cdata-section-elements="c"`, "<c>a ż b]]&gt;</c>", "<c><![CDATA[a ]]>&#380;<![CDATA[ b]]]]><![CDATA[>]]></c>"},
		{"US-ASCII", ` cdata-section-elements="c"`, "<c>ż</c>", "<c>&#380;</c>"},
		{"UTF-16", "", "<a>ż\U00010000</a>", "\xff\xfe<\x00a\x00>\x00\x7c\x01\x00\xd8\x00\xdc<\x00/\x00a\x00>\x00"},
	} {
		sheet := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
			`<xsl:output omit-xml-declaration="yes" indent="no" encoding="` + c.enc + `"` + c.extra + `/>` +
			`<xsl:template match="/">` + c.body + `</xsl:template></xsl:stylesheet>`
		got, err := run(t, sheet, `<a/>`, Options{})
		if err != nil {
			t.Errorf("%s %q: %v", c.enc, c.body, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s %q: got %q, want %q", c.enc, c.body, got, c.want)
		}
	}
}

// TestEncodingErrors: znak spoza kodowania tam, gdzie nie ma odwołań znakowych, to błąd (16.1–16.3; xsltproc
// wstawia odwołanie, ADR 0003); kodowanie, którego nie obsługujemy, to xslt-unsupported.
// REQ: OUT-012
func TestEncodingErrors(t *testing.T) {
	head := func(m string) string {
		return `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output encoding="US-ASCII" method="` + m + `"/>`
	}
	for _, c := range []struct{ method, body string }{
		{"xml", `<a><xsl:comment>ż</xsl:comment></a>`},
		{"xml", `<a><xsl:processing-instruction name="p">ż</xsl:processing-instruction></a>`},
		{"xml", `<xsl:element name="ż"/>`},
		{"xml", `<a><xsl:attribute name="ż">1</xsl:attribute></a>`},
		{"html", `<html><script>ż</script></html>`},
		{"html", `<html><xsl:comment>ż</xsl:comment></html>`},
		{"text", `ż`},
	} {
		_, err := run(t, head(c.method)+`<xsl:template match="/">`+c.body+`</xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
		checkCode(t, err, CodeResultTree)
	}
	_, err := Compile([]byte(sheetHead+`<xsl:output encoding="KOI8-R"/></xsl:stylesheet>`), Options{})
	checkCode(t, err, CodeUnsupported)
}
