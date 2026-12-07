package xslt

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCompileCorpusStylesheets kompiluje każdy styl.xsl z korpusu, także te bez próbek (JPK_V7M(3), PIT-11(29)).
// REQ: OUT-007
func TestCompileCorpusStylesheets(t *testing.T) {
	roots, err := os.ReadFile(filepath.Join("..", "testdata", "crd", "roots.txt"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range strings.Split(string(roots), "\n") {
		if !strings.HasSuffix(line, "/styl.xsl") {
			continue
		}
		src, err := crdResolver(line)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Compile(src, Options{BaseURI: line, Resolver: crdResolver}); err != nil {
			t.Errorf("%s: %v", line, err)
		}
		n++
	}
	if n != 5 {
		t.Errorf("compiled %d stylesheets, want 5", n)
	}
}

func BenchmarkTransformFA3(b *testing.B) {
	const style = "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl"
	src, _ := crdResolver(style)
	s, err := Compile(src, Options{BaseURI: style, Resolver: crdResolver})
	if err != nil {
		b.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join("..", "testdata", "samples", "fa3", "sprzedaz.xml"))
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := s.Transform(context.Background(), doc, nil); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCompileFA3(b *testing.B) {
	const style = "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl"
	src, _ := crdResolver(style)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Compile(src, Options{BaseURI: style, Resolver: crdResolver}); err != nil {
			b.Fatal(err)
		}
	}
}
