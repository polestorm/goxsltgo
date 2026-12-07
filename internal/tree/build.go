package tree

import (
	"github.com/polestorm/goxmlgo/xmltree"
)

// FromXMLTree buduje drzewo XPath z dokumentu goxmlgo: scala sąsiednie teksty i sekcje CDATA w jeden węzeł
// tekstowy (XPath 5.7), zamienia atrybuty na węzły i zapisuje identyfikatory (atrybuty typu ID, xml:id) dla id().
// Białe znaki zostają: usuwanie (xsl:strip-space, białe znaki arkusza) robi wywołujący.
func FromXMLTree(src *xmltree.Document, uri string, seq int) *Doc {
	d := NewDoc(uri, seq)
	var copyChildren func(dst *Node, from *xmltree.Node)
	copyChildren = func(dst *Node, from *xmltree.Node) {
		for c := from.FirstChild(); c != nil; c = c.NextSibling() {
			switch c.Kind() {
			case xmltree.KindElement:
				nm := c.Name()
				el := &Node{Kind: Element, Space: nm.Space, Local: nm.Local, Prefix: nm.Prefix, Parent: dst,
					Line: c.Line(), Column: c.Column()}
				for _, b := range c.Namespaces() {
					el.Decls = append(el.Decls, Binding{b.Prefix, b.URI})
				}
				for i := 0; i < c.NumAttrs(); i++ {
					a := c.AttrAt(i)
					an := &Node{Kind: Attribute, Space: a.Name.Space, Local: a.Name.Local, Prefix: a.Name.Prefix,
						Value: a.Value, Parent: el, Line: a.Line, Column: a.Column}
					el.Attrs = append(el.Attrs, an)
					if a.Type == "ID" || (a.Name.Space == NSXML && a.Name.Local == "id") {
						d.SetID(a.Value, el)
					}
				}
				dst.Children = append(dst.Children, el)
				copyChildren(el, c)
			case xmltree.KindText:
				AppendText(dst, c.Data())
			case xmltree.KindComment:
				dst.Children = append(dst.Children, &Node{Kind: Comment, Value: c.Data(), Parent: dst})
			case xmltree.KindProcInst:
				dst.Children = append(dst.Children, &Node{Kind: ProcInst, Local: c.Name().Local, Value: c.Data(), Parent: dst})
			}
		}
	}
	copyChildren(d.Root, src.Node())
	d.Renumber()
	return d
}

// AppendText dokleja tekst do ostatniego dziecka, jeśli jest tekstem, albo dodaje nowy węzeł tekstowy; pusty
// tekst nie tworzy węzła (XPath 5.7: węzeł tekstowy nigdy nie jest pusty).
func AppendText(parent *Node, s string) {
	if s == "" {
		return
	}
	if k := len(parent.Children); k > 0 && parent.Children[k-1].Kind == Text {
		parent.Children[k-1].Value += s
		return
	}
	parent.Children = append(parent.Children, &Node{Kind: Text, Value: s, Parent: parent})
}
