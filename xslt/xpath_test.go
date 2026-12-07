package xslt

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/polestorm/goxpathgo/xpath"
)

// XPath pochodzi z modułu goxpathgo (ADR 0004), który ma własne wymagania i testy modelu danych, wyrażeń
// i fuzzery. Testy niżej sprawdzają to samo przez procesor: że arkusz dostaje model danych XPath 1.0 i że błąd
// wyrażenia wraca jako *Error.

func valueOf(t *testing.T, expr, source string) string {
	t.Helper()
	sheet := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:output method="text"/><xsl:template match="/"><xsl:value-of select="` + expr + `"/></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(sheet), Options{})
	if err != nil {
		t.Fatalf("%s: Compile: %v", expr, err)
	}
	out, err := s.Transform(context.Background(), []byte(source), nil)
	if err != nil {
		t.Fatalf("%s: Transform: %v", expr, err)
	}
	return string(out)
}

// TestDataModel: model danych XPath 1.0 widziany z arkusza.
// REQ: XP-002
func TestDataModel(t *testing.T) {
	const src = `<r a="1" xmlns:p="urn:p">x<![CDATA[y]]>z<b/><!--c--><?t d?><p:e p:f="2"/></r>`
	for _, c := range [][2]string{
		{"count(/r/text())", "1"},                   // tekst i CDATA to jeden węzeł
		{"string(/r/text())", "xyz"},                //
		{"string(/r)", "xyz"},                       // wartość tekstowa elementu
		{"count(/r/node())", "5"},                   // tekst, b, komentarz, instrukcja, p:e
		{"count(/ | /r | /r/@a | /r/b)", "4"},       // korzeń, element i atrybut to różne węzły
		{"name((/r/b | /r/@a)[1])", "a"},            // atrybut przed dziećmi elementu
		{"name((/r/@a | /r)[1])", "r"},              // element przed swoim atrybutem
		{"count(/r/namespace::*)", "2"},             // p i xml
		{"name((/r/@a | /r/namespace::p)[1])", "p"}, // węzły przestrzeni nazw przed atrybutami
		{"string(/r/comment())", "c"},               //
		{"name(/r/processing-instruction())", "t"},  //
		{"count(/r/@a/..)", "1"},                    // atrybut ma rodzica
		{"namespace-uri(/r/*[2]/@*)", "urn:p"},      //
	} {
		if got := valueOf(t, c[0], src); got != c[1] {
			t.Errorf("%s = %q, want %q", c[0], got, c[1])
		}
	}
}

// TestBrokenExpressions: tekst, który nie jest wyrażeniem, kończy kompilację błędem *Error z kodem XPath
// i z błędem goxpathgo w środku, bez paniki. Fuzzing wyrażeń: goxpathgo (FuzzCompileEval), arkuszy: FuzzCompile.
// REQ: XP-008
func TestBrokenExpressions(t *testing.T) {
	for _, expr := range []string{
		"", "(", ")", "a b", "//", "a[", "a]", "1 +", "@", "a::b", "$", "f(", "'x", "..a", "a/", "*:*", "1 2",
		"a[1]]", "child::", "count(", "p:a", "$p:v", "#", strings.Repeat("(", 5000),
	} {
		esc := strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;").Replace(expr)
		sheet := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
			`<xsl:template match="/"><xsl:value-of select="` + esc + `"/></xsl:template></xsl:stylesheet>`
		_, err := Compile([]byte(sheet), Options{})
		var e *Error
		if !errors.As(err, &e) {
			t.Errorf("%q: error %v (%T), want *Error", expr, err, err)
			continue
		}
		var xe *xpath.Error
		if !strings.HasPrefix(e.Code, "xpath-") || !errors.As(err, &xe) {
			t.Errorf("%q: %v, want an xpath-* code with an *xpath.Error inside", expr, err)
		}
	}
}

// TestXPathLimit: limit goxpathgo wraca z własnym kodem i miejscem w arkuszu.
// REQ: SAFE-005
func TestXPathLimit(t *testing.T) {
	sheet := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
<xsl:template match="/"><xsl:value-of select="count(//n[count(//n[count(//n) &gt; 0]) &gt; 0])"/></xsl:template></xsl:stylesheet>`
	s, err := Compile([]byte(sheet), Options{})
	if err != nil {
		t.Fatal(err)
	}
	src := "<r>" + strings.Repeat("<n/>", 300) + "</r>"
	_, err = s.Transform(context.Background(), []byte(src), nil)
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeXPathLimitSteps || e.Line != 2 {
		t.Fatalf("error %v, want %s at line 2", err, CodeXPathLimitSteps)
	}
}
