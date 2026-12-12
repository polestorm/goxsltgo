package xslt

import (
	"context"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fuzzResolver nie sięga po nic poza arkuszem testowym, żeby fuzzer nie czytał dysku.
func fuzzResolver(string) ([]byte, error) { return nil, errors.New("no resources while fuzzing") }

// FuzzCompile: dowolny arkusz kończy się wynikiem albo *Error, bez paniki; skompilowany przechodzi
// transformację krótkiego dokumentu z limitami.
// REQ: SAFE-004
func FuzzCompile(f *testing.F) {
	files, _ := filepath.Glob(filepath.Join("..", "testdata", "cases", "*.xsl"))
	errs, _ := filepath.Glob(filepath.Join("..", "testdata", "cases", "errors", "*.xsl"))
	for _, p := range append(files, errs...) {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(b)
		}
	}
	src := []byte(`<root xmlns:p="urn:p" id="r1"><item n="1">a</item><item n="2"><b>c</b></item><p:x p:a="1"/><?pi d?><!--c--></root>`)
	f.Fuzz(func(t *testing.T, sheet []byte) {
		s, err := Compile(sheet, Options{BaseURI: "http://fuzz.test/a.xsl", Resolver: fuzzResolver})
		if err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Compile error is %T, not *Error: %v", err, err)
			}
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		s.opts.MaxDepth, s.opts.MaxOutputNodes = 200, 100_000
		if _, err := s.Transform(ctx, src, nil); err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Transform error is %T, not *Error: %v", err, err)
			}
		}
	})
}

// FuzzTransformFA3: urzędowy arkusz FA(3) na dowolnym dokumencie źródłowym.
// REQ: SAFE-004
func FuzzTransformFA3(f *testing.F) {
	const style = "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl"
	sheet, err := crdResolver(style)
	if err != nil {
		f.Fatal(err)
	}
	s, err := Compile(sheet, Options{BaseURI: style, Resolver: crdResolver, MaxDepth: 500, MaxOutputNodes: 1_000_000})
	if err != nil {
		f.Fatal(err)
	}
	samples, _ := filepath.Glob(filepath.Join("..", "testdata", "samples", "fa*", "*.xml"))
	for _, p := range samples {
		if b, err := os.ReadFile(p); err == nil {
			f.Add(b)
		}
	}
	f.Fuzz(func(t *testing.T, doc []byte) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := s.Transform(ctx, doc, nil); err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("Transform error is %T, not *Error: %v", err, err)
			}
		}
	})
}

// FuzzFormatNumber: format-number() z dowolnym wzorcem i liczbą kończy się wynikiem albo błędem, bez paniki
// i bez wyniku nieproporcjonalnie długiego.
// REQ: XSL-012, SAFE-004
func FuzzFormatNumber(f *testing.F) {
	for _, p := range []string{"#,##0.00", "0.0#;(0)", "'x'0%", "#‰", "000", ".##", "0''"} {
		f.Add(1234.5678, p)
	}
	f.Add(-0.5, "0")
	f.Add(1e300, "#,##0.0000")
	f.Fuzz(func(t *testing.T, x float64, p string) {
		out, err := formatDecimal(x, p, defaultDecimalFormat)
		if err != nil {
			return
		}
		// najdłuższa część całkowita to 309 cyfr z grupowaniem, ułamek nie dłuższy niż wzorzec
		if len(out) > 4*len(p)+1500 {
			t.Fatalf("output of %d bytes for pattern of %d", len(out), len(p))
		}
	})
}

// FuzzStripSpace: dowolny dokument czytany przez filtr xsl:strip-space daje wynik albo *Error, a każdy biały
// węzeł tekstu, który zostaje, leży pod xml:space="preserve" albo w elemencie z regułą zachowania.
// REQ: XSL-013, SAFE-004
func FuzzStripSpace(f *testing.F) {
	for _, s := range []string{`<a> <b> x </b> <c xml:space="preserve"> </c></a>`, `<a><![CDATA[ ]]> <!--c--> </a>`,
		`<!DOCTYPE a [<!ATTLIST a id ID #IMPLIED>]><a id="x"> <k> </k></a>`, `<p:a xmlns:p="urn:p"> <k> </k> </p:a>`} {
		f.Add([]byte(s))
	}
	sheet, err := Compile([]byte(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">`+
		`<xsl:output method="text"/><xsl:strip-space elements="*"/><xsl:preserve-space elements="k"/>`+
		`<xsl:template match="/"><xsl:for-each select="//text()[normalize-space() = '']">`+
		`<xsl:if test="not(ancestor::*[@xml:space][1][@xml:space = 'preserve']) and not(parent::k)">!</xsl:if>`+
		`</xsl:for-each></xsl:template></xsl:stylesheet>`), Options{})
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, doc []byte) {
		out, err := sheet.Transform(context.Background(), doc, nil)
		if err != nil {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("error is %T, not *Error: %v", err, err)
			}
			return
		}
		if len(out) > 0 {
			t.Fatalf("a whitespace text node was kept outside xml:space=\"preserve\" and k: %q", out)
		}
	})
}

// FuzzNumber: xsl:number z dowolnym dokumentem, poziomem, wzorcem count i atrybutem format daje wynik albo
// *Error, bez paniki.
// REQ: XSL-017, SAFE-004
func FuzzNumber(f *testing.F) {
	f.Add([]byte(`<a><b><c/></b><b><c/><c/></b></a>`), uint8(0), "b|c", "1.a)")
	f.Add([]byte(`<a x="1"><!--k--><?p q?><b>t</b></a>`), uint8(2), "node()", "(i) ")
	f.Add([]byte(`<a><b/><b/></a>`), uint8(1), "*", "&#x661;#A")
	levels := []string{"single", "multiple", "any"}
	f.Fuzz(func(t *testing.T, doc []byte, level uint8, count, format string) {
		var b strings.Builder
		b.WriteString(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform"><xsl:output method="text"/>`)
		b.WriteString(`<xsl:template match="/"><xsl:for-each select="//node()|//@*"><xsl:number level="`)
		b.WriteString(levels[int(level)%len(levels)])
		b.WriteString(`" count="`)
		xml.EscapeText(&b, []byte(count))
		b.WriteString(`" format="`)
		xml.EscapeText(&b, []byte(format))
		b.WriteString(`" grouping-separator="," grouping-size="2"/>;</xsl:for-each></xsl:template></xsl:stylesheet>`)
		isErr := func(err error) {
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("error is %T, not *Error: %v", err, err)
			}
		}
		sheet, err := Compile([]byte(b.String()), Options{})
		if err != nil {
			isErr(err)
			return
		}
		if _, err := sheet.Transform(context.Background(), doc, nil); err != nil {
			isErr(err)
		}
	})
}
