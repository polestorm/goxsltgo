package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestCanonical: różnice zapisu, które nie zmieniają strony, znikają; zmiana treści zostaje.
func TestCanonical(t *testing.T) {
	base := `<html><head><meta http-equiv="Content-Type" content="text/html; charset=UTF-8"></head>` +
		`<body><input type="checkbox" checked disabled><p class="a  b">x&#160;y</p></body></html>`
	same := []string{
		`<html xmlns:xs="urn:x"><head></head><body><input disabled="disabled" type="checkbox" checked="checked">` +
			`<p class="a b">x&nbsp;y</p></body></html>`,
		"<html><head></head><body>\n<input type=\"checkbox\" checked disabled>\n<p class=\"a b\">x y</p></body></html>",
	}
	for _, s := range same {
		if canonical([]byte(s), false) != canonical([]byte(base), false) {
			t.Errorf("should be equal:\n%s\n%s", canonical([]byte(s), false), canonical([]byte(base), false))
		}
	}
	differ := []string{
		`<html><body><input type="checkbox" disabled><p class="a b">x y</p></body></html>`,
		`<html><body><input type="checkbox" checked disabled><p class="a b">x z</p></body></html>`,
		`<html><body><input type="checkbox" checked="no" disabled><p class="a b">x y</p></body></html>`,
	}
	for _, s := range differ {
		if canonical([]byte(s), false) == canonical([]byte(base), false) {
			t.Errorf("should differ: %s", s)
		}
	}
	if got := canonical([]byte(`<p>a<style>p{}</style><b> b </b></p>`), true); got != "a|b|" {
		t.Errorf("text = %q", got)
	}
}

// TestNormalizeLayer3: wyniki wyroczni warstw 2 i 3 są równe po normalize (tę własność sprawdza też
// tools/oracle), więc normalize robi to samo co tamto porównanie.
func TestNormalizeLayer3(t *testing.T) {
	files, _ := filepath.Glob("../../testdata/oracle/*/*.noindent.html")
	if len(files) == 0 {
		t.Skip("no oracle files")
	}
	for _, f := range files {
		l2, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		l3, err := os.ReadFile(f[:len(f)-len(".noindent.html")] + ".html")
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(normalize(l2), normalize(l3)) {
			t.Errorf("%s: layers 2 and 3 differ after normalize", f)
		}
	}
}

// TestOursAgrees: goxsltgo z kopii roboczej przechodzi wszystkie cztery porównania na każdej próbce,
// czyli adapter i porównania nie zaniżają wyniku.
func TestOursAgrees(t *testing.T) {
	samples, forms, err := loadSamples("../..")
	if err != nil {
		t.Fatal(err)
	}
	st := &store{mirror: "../../testdata/crd/crd.gov.pl", wrappers: map[string][]byte{}}
	for _, f := range forms {
		st.wrappers[wrapperURI(f.dir)] = wrapper(f.style)
	}
	for _, s := range samples {
		r := measure(candidates[0], st, s, 1)
		if !(r.text && r.dom && r.layer3 && r.layer2) || r.err != "" {
			t.Errorf("%s/%s: %+v", s.form, s.name, r)
		}
	}
}
