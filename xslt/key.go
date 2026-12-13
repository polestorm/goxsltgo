package xslt

import (
	"strconv"
	"strings"

	"github.com/polestorm/goxpathgo/xpath"
)

// keyDecl to jeden element xsl:key (XSLT 1.0 §12.2). Klucze o tej samej nazwie łączą się, bez względu na
// pierwszeństwo importu.
type keyDecl struct {
	match []*xpath.Pattern
	use   *xpath.Expr
	el    *xpath.Node
	uri   string
}

func (c *compiler) keyDecl(el *xpath.Node, uri string) error {
	n, ok := el.Attr("", "name")
	if !ok {
		return c.errAt(CodeStylesheet, uri, el, "xsl:key has no name attribute")
	}
	name, err := c.expandQName(el, uri, n)
	if err != nil {
		return err
	}
	m, ok := el.Attr("", "match")
	if !ok {
		return c.errAt(CodeStylesheet, uri, el, "xsl:key has no match attribute")
	}
	if hasVariableRef(m) {
		return c.errAt(CodeStylesheet, uri, el, "the match pattern of xsl:key refers to a variable")
	}
	pats, err := xpath.CompilePattern(m, c.static(el, uri))
	if err != nil {
		return c.xpathErr(err, uri, el)
	}
	if u, _ := el.Attr("", "use"); hasVariableRef(u) {
		return c.errAt(CodeStylesheet, uri, el, "the use expression of xsl:key refers to a variable")
	}
	use, err := c.requiredExpr(el, uri, "use")
	if err != nil {
		return err
	}
	if c.sheet.keys == nil {
		c.sheet.keys = map[qname][]*keyDecl{}
	}
	c.sheet.keys[name] = append(c.sheet.keys[name], &keyDecl{match: pats, use: use, el: el, uri: uri})
	return nil
}

// keyIndex to indeks jednego klucza w jednym dokumencie: wartość klucza → węzły w porządku dokumentu.
type keyIndex map[string][]*xpath.Node

type keyRef struct {
	doc  *xpath.Document
	name qname
}

// index buduje (raz na przekształcenie) indeks klucza w dokumencie, przechodząc wszystkie węzły w porządku
// dokumentu; atrybuty elementu przed jego dziećmi.
func (t *transform) index(d *xpath.Document, name qname) (keyIndex, error) {
	ref := keyRef{d, name}
	if ix, ok := t.keys[ref]; ok {
		return ix, nil
	}
	decls := t.s.keys[name]
	if t.keyBusy[ref] {
		return nil, &Error{Code: CodeCircular, Message: "key " + name.String() + " is used in its own definition"}
	}
	t.keyBusy[ref] = true
	defer delete(t.keyBusy, ref)
	ix := keyIndex{}
	add := func(n *xpath.Node) error {
		if err := t.check(); err != nil {
			return err
		}
		for _, k := range decls {
			// w match i use klucza nie wolno odwoływać się do zmiennych (§12.2); current() to węzeł indeksowany
			env := &xenv{t: t, cur: n, inKey: true}
			matched := false
			for _, p := range k.match {
				ok, err := p.Matches(t.ctx, n, xpath.EvalOptions{Variables: env})
				if err != nil {
					return placeErr(err, k.uri, k.el)
				}
				if ok {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
			v, err := k.use.Evaluate(t.ctx, n, xpath.EvalOptions{Variables: env, Position: 1, Size: 1})
			if err != nil {
				return placeErr(err, k.uri, k.el)
			}
			if ns, ok := nodeSet(v); ok {
				for _, u := range ns {
					ix.add(u.StringValue(), n)
				}
			} else {
				ix.add(xpath.ToString(v), n)
			}
		}
		return nil
	}
	var walk func(n *xpath.Node) error
	walk = func(n *xpath.Node) error {
		if err := add(n); err != nil {
			return err
		}
		for i := range n.NumAttrs() {
			if err := add(n.AttrAt(i)); err != nil {
				return err
			}
		}
		for k := n.FirstChild(); k != nil; k = k.NextSibling() {
			if err := walk(k); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(d.Root()); err != nil {
		return nil, err
	}
	t.keys[ref] = ix
	return ix, nil
}

// add dopisuje węzeł do wartości; ten sam węzeł z tą samą wartością raz (indeks budujemy w porządku dokumentu,
// więc powtórzenie może być tylko ostatnim elementem).
func (ix keyIndex) add(v string, n *xpath.Node) {
	l := ix[v]
	if len(l) > 0 && l[len(l)-1] == n {
		return
	}
	ix[v] = append(l, n)
}

// key to funkcja key() (§12.2): węzły dokumentu węzła kontekstu, których klucz o podanej nazwie ma jedną
// z wartości; nazwa to QName rozwijany przestrzeniami nazw wyrażenia w arkuszu.
func (t *transform) key(c *xpath.Context, ns *xpath.Node, args []xpath.Value) (xpath.Value, error) {
	name, err := expandName(ns, xpath.ToString(args[0]))
	if err != nil {
		return nil, err
	}
	if _, ok := t.s.keys[name]; !ok {
		return nil, &Error{Code: CodeStylesheet, Message: "no xsl:key named " + name.String()}
	}
	ix, err := t.index(c.Node().Document(), name)
	if err != nil {
		return nil, err
	}
	var vals []string
	if set, ok := nodeSet(args[1]); ok {
		for _, n := range set {
			vals = append(vals, n.StringValue())
		}
	} else {
		vals = []string{xpath.ToString(args[1])}
	}
	if len(vals) == 1 {
		return append(xpath.NodeSet(nil), ix[vals[0]]...), nil
	}
	var out []*xpath.Node
	for _, v := range vals {
		out = append(out, ix[v]...)
	}
	return xpath.SortUnique(out), nil
}

// expandName rozwija QName podany w czasie wykonania (key(), format-number()) przestrzeniami nazw elementu
// arkusza, w którym stoi wyrażenie; bez prefiksu nazwa nie ma przestrzeni nazw (jak nazwy w arkuszu, 2.4).
func expandName(ns *xpath.Node, s string) (qname, error) {
	s = strings.TrimSpace(s)
	prefix, local, ok := strings.Cut(s, ":")
	if !ok {
		prefix, local = "", s
	}
	if local == "" || strings.ContainsAny(local, ": \t\n\r") || (ok && prefix == "") {
		return qname{}, &Error{Code: CodeStylesheet, Message: strconv.Quote(s) + " is not a QName"}
	}
	if prefix == "" {
		return qname{local: local}, nil
	}
	uri, ok := ns.LookupNamespace(prefix)
	if !ok {
		return qname{}, &Error{Code: CodeXPathUnknownPrefix, Message: "prefix " + prefix + " of " + s + " is not declared"}
	}
	return qname{uri, local}, nil
}

// generateID to funkcja generate-id() (§12.4): identyfikator z liter i cyfr ASCII, zaczynający się literą,
// stały dla węzła w jednym przekształceniu i różny dla różnych węzłów. Numery nadajemy w kolejności pierwszego
// użycia; węzeł przestrzeni nazw rozpoznajemy po elemencie i prefiksie, bo goxpathgo tworzy go przy każdym
// odczycie osi na nowo.
func (t *transform) generateID(n *xpath.Node) string {
	k := idKey{n: n}
	if n.Kind() == xpath.KindNamespace {
		k = idKey{n: n.Parent(), prefix: n.Local(), ns: true}
	}
	if id, ok := t.ids[k]; ok {
		return id
	}
	id := "n" + strconv.Itoa(len(t.ids)+1)
	t.ids[k] = id
	return id
}

type idKey struct {
	n      *xpath.Node
	prefix string
	ns     bool
}
