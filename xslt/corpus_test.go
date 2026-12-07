package xslt

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// crdResolver odwzorowuje adresy CRD na kopie z testdata/crd (manifest: testdata/crd/manifest.tsv).
func crdResolver(uri string) ([]byte, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if u.Host != "crd.gov.pl" {
		return nil, fmt.Errorf("not in the corpus: %s", uri)
	}
	return os.ReadFile(filepath.Join("..", "testdata", "crd", "crd.gov.pl", filepath.FromSlash(u.Path)))
}

// normalize to porównanie warstwy 3 z ADR 0002 (ta sama reguła co Normalize w tools/oracle).
func normalize(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			j := i
			for j < len(b) && (b[j] == ' ' || b[j] == '\t' || b[j] == '\r' || b[j] == '\n') {
				j++
			}
			if !(len(out) > 0 && out[len(out)-1] == '>' && j < len(b) && b[j] == '<') {
				out = append(out, ' ')
			}
			i = j - 1
			continue
		}
		out = append(out, c)
	}
	return out
}

// firstDiff opisuje pierwsze miejsce, w którym wyniki się różnią.
func firstDiff(got, want []byte) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	lo := max(0, i-80)
	ctx := func(b []byte) string { return string(b[lo:min(len(b), i+80)]) }
	return fmt.Sprintf("first difference at byte %d (got %d bytes, want %d)\n got: %q\nwant: %q", i, len(got), len(want), ctx(got), ctx(want))
}

type corpusSample struct{ dir, style, sample string }

// knownDifference to udokumentowana różnica wobec xsltproc (testdata/samples/differences.tsv, ADR 0003):
// goxsltgo dopisuje insert dokładnie count razy w każdej warstwie, poza tym wynik jest równy wyroczni.
type knownDifference struct {
	insert string
	count  int
}

func knownDifferences(t *testing.T) map[string]knownDifference {
	b, err := os.ReadFile(filepath.Join("..", "testdata", "samples", "differences.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]knownDifference{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			t.Fatalf("differences.tsv: bad line %q", line)
		}
		var n int
		if _, err := fmt.Sscan(f[2], &n); err != nil || n < 1 {
			t.Fatalf("differences.tsv: bad count in %q", line)
		}
		out[f[0]] = knownDifference{f[1], n}
	}
	return out
}

// equalWithInserts mówi, ile razy trzeba usunąć ins z got, żeby dostać want; ok=false, gdy to nie wystarcza.
// Wstawkę bierzemy tylko tam, gdzie want w tym miejscu jej nie ma.
func equalWithInserts(got, want []byte, ins string) (n int, ok bool) {
	i, j := 0, 0
	for i < len(got) {
		if bytes.HasPrefix(got[i:], []byte(ins)) && !bytes.HasPrefix(want[j:], []byte(ins)) {
			i += len(ins)
			n++
			continue
		}
		if j < len(want) && got[i] == want[j] {
			i++
			j++
			continue
		}
		return n, false
	}
	return n, j == len(want)
}

func corpusSamples(t *testing.T) []corpusSample {
	forms, err := os.ReadFile(filepath.Join("..", "testdata", "samples", "forms.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var out []corpusSample
	for _, line := range strings.Split(string(forms), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		files, _ := filepath.Glob(filepath.Join("..", "testdata", "samples", f[0], "*.xml"))
		for _, s := range files {
			out = append(out, corpusSample{f[0], f[1], s})
		}
	}
	return out
}

// TestCorpusOracle porównuje wynik z wyrocznią xsltproc w trzech warstwach (ADR 0002).
// REQ: OUT-005, OUT-003, OUT-002, OUT-001, XSL-001, XSL-002, XSL-005, XSL-006
func TestCorpusOracle(t *testing.T) {
	diffs := knownDifferences(t)
	for _, cs := range corpusSamples(t) {
		name := strings.TrimSuffix(filepath.Base(cs.sample), ".xml")
		kd, hasDiff := diffs[cs.dir+"/"+name]
		delete(diffs, cs.dir+"/"+name)
		src, err := os.ReadFile(cs.sample)
		if err != nil {
			t.Fatal(err)
		}
		for _, layer := range []struct{ suffix, method string }{
			{".tree.xml", "xml"}, {".noindent.html", "html"}, {".html", ""},
		} {
			t.Run(cs.dir+"/"+name+layer.suffix, func(t *testing.T) {
				var sheet []byte
				base := cs.style
				if layer.method == "" {
					sheet, err = crdResolver(cs.style)
				} else {
					base = "http://goxsltgo.test/wrapper.xsl"
					sheet = []byte(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
						`<xsl:import href="` + cs.style + `"/><xsl:output method="` + layer.method + `" indent="no"/></xsl:stylesheet>`)
				}
				if err != nil {
					t.Fatal(err)
				}
				s, err := Compile(sheet, Options{BaseURI: base, Resolver: crdResolver})
				if err != nil {
					t.Fatalf("Compile: %v", err)
				}
				got, err := s.Transform(context.Background(), src, nil)
				if err != nil {
					t.Fatalf("Transform: %v", err)
				}
				want, err := os.ReadFile(filepath.Join("..", "testdata", "oracle", cs.dir, name+layer.suffix))
				if err != nil {
					t.Fatal(err)
				}
				rawEqual := bytes.Equal(got, want)
				if layer.method == "" {
					got, want = normalize(got), normalize(want)
				}
				if hasDiff {
					if n, ok := equalWithInserts(got, want, kd.insert); !ok || n != kd.count {
						t.Errorf("known difference (differences.tsv): %d inserts of %q, want %d; equal otherwise: %v\n%s",
							n, kd.insert, kd.count, ok, firstDiff(got, want))
					}
					return
				}
				if layer.method == "" {
					if !bytes.Equal(got, want) {
						t.Errorf("layer 3 (after normalization): %s", firstDiff(got, want))
					} else if !rawEqual {
						t.Logf("layer 3 equal after normalization, not byte for byte")
					}
					return
				}
				if !bytes.Equal(got, want) {
					t.Errorf("%s", firstDiff(got, want))
				}
			})
		}
	}
	for k := range diffs {
		t.Errorf("differences.tsv names %s, which is not a sample", k)
	}
}

// TestDeterministic: dziesięć przebiegów tego samego arkusza na tej samej próbce daje te same bajty.
// REQ: OUT-008
func TestDeterministic(t *testing.T) {
	const style = "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl"
	sheet, err := crdResolver(style)
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("..", "testdata", "samples", "fa3", "sprzedaz.xml"))
	if err != nil {
		t.Fatal(err)
	}
	var first []byte
	for i := range 10 {
		s, err := Compile(sheet, Options{BaseURI: style, Resolver: crdResolver})
		if err != nil {
			t.Fatal(err)
		}
		out, err := s.Transform(context.Background(), src, nil)
		if err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = out
		} else if !bytes.Equal(out, first) {
			t.Fatalf("run %d differs: %s", i, firstDiff(out, first))
		}
	}
}

// TestConcurrentTransform: jeden skompilowany arkusz używany naraz z wielu gorutyn (sens ma pod -race).
// REQ: OUT-008
func TestConcurrentTransform(t *testing.T) {
	const style = "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl"
	sheet, err := crdResolver(style)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Compile(sheet, Options{BaseURI: style, Resolver: crdResolver})
	if err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(filepath.Join("..", "testdata", "samples", "fa3", "sprzedaz.xml"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := s.Transform(context.Background(), src, nil)
	if err != nil {
		t.Fatal(err)
	}
	errs := make(chan error, 8)
	for range 8 {
		go func() {
			got, err := s.Transform(context.Background(), src, nil)
			if err == nil && !bytes.Equal(got, want) {
				err = fmt.Errorf("concurrent result differs: %s", firstDiff(got, want))
			}
			errs <- err
		}()
	}
	for range 8 {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}
