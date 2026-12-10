package xslt

import (
	"context"
	"errors"
	"os"
	"path/filepath"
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
