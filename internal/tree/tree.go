// Package tree jest modelem danych XPath 1.0 (rozdz. 5): węzeł korzenia, elementy, atrybuty, tekst, komentarze,
// instrukcje przetwarzania i węzły przestrzeni nazw, z kolejnością dokumentu. Tego samego modelu używa dokument
// źródłowy, arkusz w czasie kompilacji i drzewo wyniku (także fragmenty drzewa wyniku).
//
// Model różni się od goxmlgo/xmltree tam, gdzie wymaga tego XPath: atrybut jest węzłem z rodzicem, sąsiednie
// teksty i sekcje CDATA są jednym węzłem tekstowym, a każdy węzeł ma numer w kolejności dokumentu.
package tree

import (
	"sort"
	"strings"
)

// Kind to rodzaj węzła według XPath 1.0, rozdz. 5.
type Kind uint8

const (
	Root Kind = iota + 1
	Element
	Attribute
	Text
	Comment
	ProcInst
	Namespace
)

// NSXML to przestrzeń nazw prefiksu xml, zawsze związana.
const NSXML = "http://www.w3.org/XML/1998/namespace"

// Binding to deklaracja przestrzeni nazw: prefiks (pusty — przestrzeń domyślna) i URI (pusty — odwiązanie).
type Binding struct{ Prefix, URI string }

// Node to węzeł drzewa. Pola są publiczne dla pakietów wewnętrznych; drzewa źródłowego i arkusza po zbudowaniu
// nikt nie zmienia, więc można je czytać z wielu gorutyn.
type Node struct {
	Kind Kind
	// Space, Local, Prefix: nazwa elementu albo atrybutu; instrukcja przetwarzania ma cel w Local; węzeł
	// przestrzeni nazw ma prefiks w Local (XPath 5.4: nazwa rozszerzona to prefiks, bez URI).
	Space, Local, Prefix string
	// Value: tekst węzła tekstowego, komentarza, dane instrukcji, wartość atrybutu, URI węzła przestrzeni nazw.
	Value    string
	Parent   *Node
	Children []*Node
	Attrs    []*Node
	// Decls: deklaracje przestrzeni nazw zapisane na elemencie (także w drzewie wyniku: przestrzenie, które
	// element ma mieć w zasięgu).
	Decls []Binding
	// Order: numer w kolejności dokumentu w obrębie Doc; atrybuty i przestrzenie nazw po elemencie, przed dziećmi.
	Order int
	Doc   *Doc
	// Line i Column: miejsce w źródle (element arkusza dla komunikatów błędów); zero dla węzłów zbudowanych.
	Line, Column int
}

// Doc to jedno drzewo: dokument źródłowy, moduł arkusza, dokument z document() albo fragment drzewa wyniku.
type Doc struct {
	Root *Node
	// Seq rozstrzyga kolejność węzłów z różnych drzew (XPath 5: zależna od implementacji, ale stała); nadaje go
	// wywołujący w kolejności tworzenia drzew, więc wynik jest powtarzalny.
	Seq int
	// URI: adres bazowy dokumentu (document(), xsl:import), pusty dla fragmentów.
	URI string
	// ids: identyfikatory dla id() — atrybuty typu ID z DTD i xml:id.
	ids map[string]*Node
}

// NewDoc tworzy puste drzewo z korzeniem.
func NewDoc(uri string, seq int) *Doc {
	d := &Doc{URI: uri, Seq: seq}
	d.Root = &Node{Kind: Root, Doc: d}
	return d
}

// ByID zwraca element o identyfikatorze id.
func (d *Doc) ByID(id string) *Node {
	if d.ids == nil {
		return nil
	}
	return d.ids[id]
}

// SetID zapisuje identyfikator elementu (pierwszy wygrywa, jak w XML 1.0 VC: ID).
func (d *Doc) SetID(id string, el *Node) {
	if d.ids == nil {
		d.ids = map[string]*Node{}
	}
	if _, ok := d.ids[id]; !ok {
		d.ids[id] = el
	}
}

// Renumber nadaje numery kolejności dokumentu całemu drzewu; wołane po zbudowaniu drzewa.
func (d *Doc) Renumber() {
	n := 0
	var walk func(*Node)
	walk = func(x *Node) {
		x.Order = n
		x.Doc = d
		n++
		for _, a := range x.Attrs {
			a.Order = n
			a.Doc = d
			n++
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(d.Root)
}

// Before mówi, czy a jest przed b w kolejności dokumentu.
func Before(a, b *Node) bool {
	if a.Doc != b.Doc {
		return a.Doc.Seq < b.Doc.Seq
	}
	if a.Order != b.Order {
		return a.Order < b.Order
	}
	// węzły przestrzeni nazw tworzone na żądanie mają numer swojego elementu: są po nim (i przed atrybutami,
	// które mają numery większe), między sobą w kolejności prefiksów
	if a.Kind == Namespace && b.Kind == Namespace {
		return a.Local < b.Local
	}
	return a.Kind != Namespace && b.Kind == Namespace
}

// SortUnique porządkuje węzły w kolejności dokumentu i usuwa powtórzenia.
func SortUnique(ns []*Node) []*Node {
	if len(ns) < 2 {
		return ns
	}
	sorted := true
	for i := 1; i < len(ns); i++ {
		if !Before(ns[i-1], ns[i]) {
			sorted = false
			break
		}
	}
	if sorted {
		return ns
	}
	sort.SliceStable(ns, func(i, j int) bool { return Before(ns[i], ns[j]) })
	out := ns[:1]
	for _, n := range ns[1:] {
		if !same(out[len(out)-1], n) {
			out = append(out, n)
		}
	}
	return out
}

// same porównuje tożsamość węzłów; węzły przestrzeni nazw tworzone na żądanie są równe, gdy mają ten sam
// element i prefiks.
func same(a, b *Node) bool {
	if a == b {
		return true
	}
	return a.Kind == Namespace && b.Kind == Namespace && a.Parent == b.Parent && a.Local == b.Local
}

// Same mówi, czy a i b to ten sam węzeł.
func Same(a, b *Node) bool { return same(a, b) }

// StringValue zwraca wartość tekstową węzła (XPath 5).
func (n *Node) StringValue() string {
	switch n.Kind {
	case Root, Element:
		var b strings.Builder
		n.appendText(&b)
		return b.String()
	default:
		return n.Value
	}
}

func (n *Node) appendText(b *strings.Builder) {
	for _, c := range n.Children {
		switch c.Kind {
		case Text:
			b.WriteString(c.Value)
		case Element:
			c.appendText(b)
		}
	}
}

// LookupNamespace zwraca przestrzeń nazw prefiksu w zasięgu elementu (prefiks pusty: przestrzeń domyślna).
func (n *Node) LookupNamespace(prefix string) (string, bool) {
	if prefix == "xml" {
		return NSXML, true
	}
	for e := n; e != nil; e = e.Parent {
		for i := len(e.Decls) - 1; i >= 0; i-- {
			if e.Decls[i].Prefix == prefix {
				return e.Decls[i].URI, e.Decls[i].URI != ""
			}
		}
	}
	return "", false
}

// InScope zwraca przestrzenie nazw w zasięgu elementu, posortowane po prefiksie, z prefiksem xml (XPath 5.4).
func (n *Node) InScope() []Binding {
	seen := map[string]bool{}
	var out []Binding
	for e := n; e != nil; e = e.Parent {
		for i := len(e.Decls) - 1; i >= 0; i-- {
			b := e.Decls[i]
			if seen[b.Prefix] {
				continue
			}
			seen[b.Prefix] = true
			if b.URI != "" {
				out = append(out, b)
			}
		}
	}
	if !seen["xml"] {
		out = append(out, Binding{"xml", NSXML})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Prefix < out[j].Prefix })
	return out
}

// NamespaceNodes zwraca węzły przestrzeni nazw elementu (oś namespace), tworzone na żądanie.
func (n *Node) NamespaceNodes() []*Node {
	if n.Kind != Element {
		return nil
	}
	bs := n.InScope()
	out := make([]*Node, len(bs))
	for i, b := range bs {
		out[i] = &Node{Kind: Namespace, Local: b.Prefix, Value: b.URI, Parent: n, Order: n.Order, Doc: n.Doc}
	}
	return out
}

// Attr zwraca wartość atrybutu bez przestrzeni nazw (space == "") albo w przestrzeni space.
func (n *Node) Attr(space, local string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Local == local && a.Space == space {
			return a.Value, true
		}
	}
	return "", false
}

// QName zwraca nazwę z prefiksem (prefix:local albo local).
func (n *Node) QName() string {
	if n.Prefix == "" {
		return n.Local
	}
	return n.Prefix + ":" + n.Local
}
