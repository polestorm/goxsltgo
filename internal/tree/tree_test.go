package tree

import (
	"strings"
	"testing"

	"github.com/polestorm/goxmlgo/xmltree"
)

func parse(t *testing.T, s string) *Doc {
	t.Helper()
	x, err := xmltree.Parse(strings.NewReader(s), xmltree.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return FromXMLTree(x, "", 1)
}

// REQ: XP-002
func TestFromXMLTreeMergesTextAndCDATA(t *testing.T) {
	d := parse(t, `<a>x<![CDATA[<y>]]>z<!--c--><b/></a>`)
	a := d.Root.Children[0]
	if len(a.Children) != 3 || a.Children[0].Kind != Text || a.Children[0].Value != "x<y>z" {
		t.Fatalf("children = %+v", a.Children)
	}
	if a.StringValue() != "x<y>z" {
		t.Errorf("string value %q", a.StringValue())
	}
}

// REQ: XP-002
func TestDocumentOrder(t *testing.T) {
	d := parse(t, `<a xmlns:p="urn:p" p:x="1" y="2"><b/>t</a>`)
	a := d.Root.Children[0]
	ns := a.NamespaceNodes()
	if len(ns) != 2 || ns[0].Local != "p" || ns[1].Local != "xml" {
		t.Fatalf("namespace nodes %+v", ns)
	}
	order := []*Node{d.Root, a, ns[0], ns[1], a.Attrs[0], a.Attrs[1], a.Children[0], a.Children[1]}
	for i := 1; i < len(order); i++ {
		if !Before(order[i-1], order[i]) || Before(order[i], order[i-1]) {
			t.Errorf("order broken at %d", i)
		}
	}
	shuffled := []*Node{order[7], order[2], order[0], order[4], order[2], order[1]}
	got := SortUnique(shuffled)
	if len(got) != 5 || got[0] != d.Root || got[4] != order[7] {
		t.Errorf("SortUnique gave %d nodes", len(got))
	}
	if a.Attrs[0].Space != "urn:p" || a.Attrs[0].Parent != a {
		t.Errorf("attribute %+v", a.Attrs[0])
	}
}

// REQ: XP-002
func TestLookupNamespace(t *testing.T) {
	d := parse(t, `<a xmlns="urn:d"><b xmlns=""><c/></b></a>`)
	c := d.Root.Children[0].Children[0].Children[0]
	if _, ok := c.LookupNamespace(""); ok {
		t.Error("default namespace should be undeclared")
	}
	if u, _ := d.Root.Children[0].LookupNamespace(""); u != "urn:d" {
		t.Errorf("got %q", u)
	}
	if len(c.InScope()) != 1 {
		t.Errorf("in scope %+v", c.InScope())
	}
}
