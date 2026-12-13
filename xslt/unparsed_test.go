package xslt

import (
	"context"
	"errors"
	"testing"
)

const unparsedDTD = `<?xml version="1.0"?>
<!DOCTYPE r [
<!NOTATION gif SYSTEM "image/gif">
<!ENTITY pic SYSTEM "img/pic.gif" NDATA gif>
<!ENTITY abs SYSTEM "http://example.com/a.gif" NDATA gif>
<!ENTITY parsed SYSTEM "p.xml">
<!ENTITY inner "tekst">
]>
<r> <e/> </r>`

// TestUnparsedEntityURI: unparsed-entity-uri() (12.4) w dokumencie węzła kontekstu, z adresem względnym
// rozwiniętym od adresu dokumentu; encja parsowana daje napis pusty (xsltproc daje jej adres, ADR 0003).
// REQ: XSL-021, XSL-009
func TestUnparsedEntityURI(t *testing.T) {
	docs := map[string]string{
		"http://x.test/dir/ent.xml": unparsedDTD,
		"http://x.test/plain.xml":   `<r/>`,
	}
	resolver := func(uri string) ([]byte, error) {
		if d, ok := docs[uri]; ok {
			return []byte(d), nil
		}
		return nil, errNotFound(uri)
	}
	cases := []struct{ name, head, body, src, want string }{
		// dokument główny nie ma adresu: adres względny zostaje, jak w xsltproc czytającym z wejścia
		{"main-relative", "", `<xsl:value-of select="unparsed-entity-uri('pic')"/>`, unparsedDTD, "img/pic.gif"},
		{"main-absolute", "", `<xsl:value-of select="unparsed-entity-uri('abs')"/>`, unparsedDTD, "http://example.com/a.gif"},
		{"parsed-external", "", `[<xsl:value-of select="unparsed-entity-uri('parsed')"/>]`, unparsedDTD, "[]"},
		{"parsed-internal", "", `[<xsl:value-of select="unparsed-entity-uri('inner')"/>]`, unparsedDTD, "[]"},
		{"unknown", "", `[<xsl:value-of select="unparsed-entity-uri('pi')"/>]`, unparsedDTD, "[]"},
		{"no-dtd", "", `[<xsl:value-of select="unparsed-entity-uri('pic')"/>]`, `<r/>`, "[]"},
		// dokument z document(): adres od adresu tego dokumentu, a nie arkusza
		{"document-relative", "", `<xsl:for-each select="document('http://x.test/dir/ent.xml')/r/e"><xsl:value-of select="unparsed-entity-uri('pic')"/></xsl:for-each>`, `<r/>`, "http://x.test/dir/img/pic.gif"},
		// encje pochodzą z dokumentu węzła kontekstu: dokument bez DTD nie widzi encji dokumentu głównego
		{"other-document", "", `[<xsl:for-each select="document('http://x.test/plain.xml')"><xsl:value-of select="unparsed-entity-uri('pic')"/></xsl:for-each>]`, unparsedDTD, "[]"},
		// xsl:strip-space czyta przez filtr, a encje zostają
		{"strip-space", `<xsl:strip-space elements="*"/>`, `<xsl:value-of select="concat(count(r/node()), unparsed-entity-uri('pic'))"/>`, unparsedDTD, "1img/pic.gif"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sheet := sheetHead + c.head + `<xsl:template match="/">` + c.body + `</xsl:template></xsl:stylesheet>`
			s, err := Compile([]byte(sheet), Options{Resolver: resolver})
			if err != nil {
				t.Fatal(err)
			}
			out, err := s.Transform(context.Background(), []byte(c.src), nil)
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != c.want {
				t.Errorf("got %q, want %q", out, c.want)
			}
		})
	}
}

type errNotFound string

func (e errNotFound) Error() string { return "not found: " + string(e) }

// TestTransformURI: adres dokumentu źródłowego jako baza dla document() i unparsed-entity-uri(); document()
// z tym adresem daje ten sam dokument bez wołania Resolver.
// REQ: API-005
func TestTransformURI(t *testing.T) {
	const srcURI = "http://x.test/dir/src.xml"
	var asked []string
	resolver := func(uri string) ([]byte, error) {
		asked = append(asked, uri)
		if uri == "http://x.test/dir/data.xml" {
			return []byte(`<d>data</d>`), nil
		}
		return nil, errNotFound(uri)
	}
	sheet := sheetHead + `<xsl:template match="/">` +
		`<xsl:value-of select="document('data.xml', /)"/>|` +
		`<xsl:value-of select="count(document('` + srcURI + `') | /)"/>|` +
		`<xsl:value-of select="unparsed-entity-uri('pic')"/>` +
		`</xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(sheet), Options{Resolver: resolver})
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.TransformURI(context.Background(), []byte(unparsedDTD), srcURI, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := "data|1|http://x.test/dir/img/pic.gif"; string(out) != want {
		t.Errorf("got %q, want %q", out, want)
	}
	if len(asked) != 1 {
		t.Errorf("Resolver asked for %v, want only data.xml", asked)
	}
	_, err = s.TransformURI(context.Background(), []byte(`<a>`), srcURI, nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeParse || e.URI != srcURI {
		t.Errorf("parse error: got %v, want %s with URI %s", err, CodeParse, srcURI)
	}
}
