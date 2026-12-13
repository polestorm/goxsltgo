package xslt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const casesBase = "http://cases.goxsltgo.test/"

// casesResolver odwzorowuje adresy przypadków syntetycznych na pliki testdata/cases.
func casesResolver(uri string) ([]byte, error) {
	u, err := url.Parse(uri)
	if err != nil {
		return nil, err
	}
	if u.Host != "cases.goxsltgo.test" {
		return nil, fmt.Errorf("unknown resource %s", uri)
	}
	return os.ReadFile(filepath.Join("..", "testdata", "cases", filepath.FromSlash(strings.TrimPrefix(u.Path, "/"))))
}

func tsvLines(t *testing.T, path string) [][]string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, line := range strings.Split(string(b), "\n") {
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, strings.Split(line, "\t"))
		}
	}
	return out
}

// TestCases porównuje przypadki syntetyczne z wyrocznią xsltproc (testdata/oracle/cases).
// REQ: OUT-006, OUT-009, OUT-013, OUT-001, OUT-010, OUT-011, OUT-012, OUT-002, OUT-003, OUT-004, XSL-001, XSL-002, XSL-003, XSL-004, XSL-005, XSL-006, XSL-010, XSL-011, XSL-012, XSL-013, XSL-014, XSL-015, XSL-016, XSL-017, XSL-018, XSL-019, XSL-020, XSL-021, XP-003, XP-004, XP-006
func TestCases(t *testing.T) {
	for _, f := range tsvLines(t, filepath.Join("..", "testdata", "cases", "cases.tsv")) {
		t.Run(f[0], func(t *testing.T) {
			style, err := casesResolver(casesBase + f[0])
			if err != nil {
				t.Fatal(err)
			}
			input, err := casesResolver(casesBase + f[1])
			if err != nil {
				t.Fatal(err)
			}
			s, err := Compile(style, Options{BaseURI: casesBase + f[0], Resolver: casesResolver})
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			got, err := s.Transform(context.Background(), input, nil)
			if err != nil {
				t.Fatalf("Transform: %v", err)
			}
			want, err := os.ReadFile(filepath.Join("..", "testdata", "oracle", "cases", strings.TrimSuffix(f[0], ".xsl")+".out"))
			if err != nil {
				t.Fatal(err)
			}
			switch f[2] {
			case "normalized":
				got, want = normalize(got), normalize(want)
			case "attr-order":
				got, want = sortAttrs(got), sortAttrs(want)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("%s", firstDiff(got, want))
			}
		})
	}
}

// TestErrorCases sprawdza, że arkusze błędne są odrzucane na właściwym etapie i z właściwym kodem.
// REQ: XSL-001, XSL-003, XSL-004, XSL-008, XP-001, XP-007, SAFE-002, API-002
func TestErrorCases(t *testing.T) {
	input, err := casesResolver(casesBase + "input.xml")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range tsvLines(t, filepath.Join("..", "testdata", "cases", "errors", "errors.tsv")) {
		name := strings.TrimPrefix(f[0], "!")
		t.Run(name, func(t *testing.T) {
			uri := casesBase + "errors/" + name
			style, err := casesResolver(uri)
			if err != nil {
				t.Fatal(err)
			}
			s, err := Compile(style, Options{BaseURI: uri, Resolver: casesResolver})
			if f[1] == "compile" {
				checkCode(t, err, f[2])
				return
			}
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			_, err = s.Transform(context.Background(), input, nil)
			checkCode(t, err, f[2])
		})
	}
}

func checkCode(t *testing.T, err error, code string) {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("error %v (%T), want *Error with code %s", err, err, code)
	}
	if e.Code != code {
		t.Fatalf("code %s, want %s (%v)", e.Code, code, err)
	}
}

// sortAttrs sortuje atrybuty w każdym znaczniku początkowym wyniku serializacji; kolejność atrybutów
// w XSLT zależy od implementacji (7.1.4 nie ustala jej dla zbiorów atrybutów).
func sortAttrs(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); {
		if b[i] != '<' || i+1 >= len(b) || b[i+1] == '/' || b[i+1] == '!' || b[i+1] == '?' {
			out = append(out, b[i])
			i++
			continue
		}
		j := i + 1
		for j < len(b) && !strings.ContainsRune(" \t\r\n/>", rune(b[j])) {
			j++
		}
		out = append(out, b[i:j]...)
		var attrs []string
		for j < len(b) {
			for j < len(b) && strings.ContainsRune(" \t\r\n", rune(b[j])) {
				j++
			}
			if j >= len(b) || b[j] == '>' || b[j] == '/' {
				break
			}
			k := j
			for k < len(b) && b[k] != '"' && b[k] != '\'' {
				k++
			}
			if k >= len(b) {
				break
			}
			q := b[k]
			k++
			for k < len(b) && b[k] != q {
				k++
			}
			attrs = append(attrs, string(b[j:min(k+1, len(b))]))
			j = k + 1
		}
		slices.Sort(attrs)
		for _, a := range attrs {
			out = append(out, ' ')
			out = append(out, a...)
		}
		i = j
	}
	return out
}
