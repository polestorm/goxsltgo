package main

import (
	"encoding/xml"
	"testing"
)

func TestSortAttrs(t *testing.T) {
	a := sortAttrs([]byte(`<a y="1" xmlns:b="u" x='2>'><c/></a>`))
	b := sortAttrs([]byte(`<a x='2>' xmlns:b="u" y="1"><c/></a>`))
	if string(a) != string(b) {
		t.Errorf("%s != %s", a, b)
	}
}

func TestLiteral(t *testing.T) {
	for in, want := range map[string]string{`'a b'`: "a b", `"x"`: "x", ` 12 `: "12", `-1.5`: "-1.5"} {
		m := literal.FindStringSubmatch(in)
		if m == nil || m[1]+m[2]+m[3] != want {
			t.Errorf("%q: got %v, want %q", in, m, want)
		}
	}
	for _, in := range []string{`true()`, `$x`, `'a' || 'b'`} {
		if literal.MatchString(in) {
			t.Errorf("%q is not a literal", in)
		}
	}
}

func TestCaseSelection(t *testing.T) {
	var ts testSet
	src := `<test-set name="s" xmlns="http://www.w3.org/2012/10/xslt-test-catalog">
	  <dependencies><spec value="XSLT10+"/></dependencies>
	  <test-case name="inherits"><test><stylesheet file="a.xsl"/></test><result/></test-case>
	  <test-case name="own20"><dependencies><spec value="XSLT20+"/></dependencies><test><stylesheet file="a.xsl"/></test><result/></test-case>
	  <test-case name="own10"><dependencies><spec value="XSLT10 XSLT20"/><feature value="XML_1.1"/></dependencies><test><stylesheet file="a.xsl"/></test><result/></test-case>
	</test-set>`
	if err := xml.Unmarshal([]byte(src), &ts); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range ts.Cases {
		if !xslt10(c.Deps) && (hasSpec(c.Deps) || !xslt10(ts.Deps)) {
			continue
		}
		got = append(got, c.Name)
	}
	if len(got) != 2 || got[0] != "inherits" || got[1] != "own10" {
		t.Errorf("selected %v", got)
	}
	if f := unsupportedFeature(ts.Cases[2].Deps, ts.Deps); f != "feature XML_1.1" {
		t.Errorf("feature: %q", f)
	}
	if !agree("both-error") || agree("different") {
		t.Error("agree is wrong")
	}
}
