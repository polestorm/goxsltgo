package main

import "testing"

func TestXSLT10(t *testing.T) {
	for v, want := range map[string]bool{"XSLT10+": true, "XSLT10 XSLT20": true, "XSLT10": true, "XSLT20+": false, "XSLT30+": false, "XSLT100": false} {
		if got := xslt10(v); got != want {
			t.Errorf("xslt10(%q) = %v, want %v", v, got, want)
		}
	}
}

func TestRefs(t *testing.T) {
	files := map[string]bool{"tests/a/b.xsl": true, "tests/c/d.xml": true, "tests/a/e.dtd": true}
	data := []byte(`<xsl:import href="b.xsl"/> document('../c/d.xml') <!DOCTYPE x SYSTEM "e.dtd"> "missing.xml" "http://x/b.xsl" "{$v}.xml"`)
	got := refs("tests/a/main.xsl", data, files)
	want := []string{"tests/a/b.xsl", "tests/c/d.xml", "tests/a/e.dtd"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}

func TestHasXSLT10(t *testing.T) {
	yes := []byte(`<test-set><test-case name="a"><dependencies><spec value="XSLT10+"/></dependencies></test-case></test-set>`)
	no := []byte(`<test-set><test-case name="a"><dependencies><spec value="XSLT20+"/></dependencies></test-case></test-set>`)
	if !hasXSLT10(yes) || hasXSLT10(no) {
		t.Error("hasXSLT10 is wrong")
	}
}
