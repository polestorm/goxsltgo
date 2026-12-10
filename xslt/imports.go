package xslt

import (
	"strconv"
	"strings"

	"github.com/polestorm/goxpathgo/xpath"
)

// --- xsl:apply-imports (5.6) ---

type applyImportsInstr struct {
	el  *xpath.Node
	uri string
}

// exec stosuje do węzła bieżącego reguły z modułów importowanych przez moduł bieżącej reguły, w jej trybie;
// gdy żadna nie pasuje, regułę wbudowaną.
func (in *applyImportsInstr) exec(f *frame, out *builder) error {
	r := f.rule
	if r == nil {
		return &Error{Code: CodeStylesheet, URI: in.uri, Line: in.el.Line(), Column: in.el.Column(),
			Message: "xsl:apply-imports with no current template rule"}
	}
	t := f.t
	next, err := t.findRuleIn(f.node, r.t.mode, t.s.importsOf[r.prec])
	if err != nil {
		return err
	}
	fr := &frame{t: t, node: f.node, pos: f.pos, size: f.size, rule: next}
	if next == nil {
		return t.builtin(fr, r.t.mode, out)
	}
	return t.invoke(next.t, fr, nil, out)
}

// --- xsl:attribute-set (7.1.4) ---

// attrSet to jedna deklaracja xsl:attribute-set; deklaracje o tej samej nazwie łączą się.
type attrSet struct {
	uses  []qname
	attrs []instr
	el    *xpath.Node
	uri   string
}

// setRef to użycie zbioru atrybutów, sprawdzane po wczytaniu wszystkich deklaracji.
type setRef struct {
	names []qname
	el    *xpath.Node
	uri   string
}

func (c *compiler) attrSetDecl(el *xpath.Node, uri string) error {
	n, ok := el.Attr("", "name")
	if !ok {
		return c.errAt(CodeStylesheet, uri, el, "xsl:attribute-set has no name attribute")
	}
	name, err := c.expandQName(el, uri, n)
	if err != nil {
		return err
	}
	if !isQName(n) {
		return c.errAt(CodeStylesheet, uri, el, "attribute set name is not a QName: "+strconv.Quote(n))
	}
	uses, err := c.useSets(el, uri, "")
	if err != nil {
		return err
	}
	d := &attrSet{uses: uses, el: el, uri: uri}
	c.locals = c.locals[:0]
	defer func() { c.locals = c.locals[:0] }()
	for _, k := range c.significantChildren(el) {
		if k.Kind() != xpath.KindElement || k.Space() != xslNS || k.Local() != "attribute" {
			return c.errAt(CodeStylesheet, uri, el, "xsl:attribute-set may contain only xsl:attribute")
		}
		in, err := c.attribute(k, uri)
		if err != nil {
			return err
		}
		d.attrs = append(d.attrs, in)
	}
	// moduły przychodzą od najniższego pierwszeństwa, więc kolejność dopisywania to kolejność wykonania:
	// późniejszy atrybut o tej samej nazwie zastępuje wcześniejszy
	c.sheet.attrSets[name] = append(c.sheet.attrSets[name], d)
	return nil
}

// useSets czyta use-attribute-sets (w przestrzeni space: XSLT na elemencie wynikowym, pustej na elementach
// XSLT): lista QName oddzielonych białymi znakami.
func (c *compiler) useSets(el *xpath.Node, uri, space string) ([]qname, error) {
	v, ok := el.Attr(space, "use-attribute-sets")
	if !ok {
		return nil, nil
	}
	var out []qname
	for _, s := range strings.Fields(v) {
		if !isQName(s) {
			return nil, c.errAt(CodeStylesheet, uri, el, "attribute set name is not a QName: "+strconv.Quote(s))
		}
		q, err := c.expandQName(el, uri, s)
		if err != nil {
			return nil, err
		}
		out = append(out, q)
	}
	c.setRefs = append(c.setRefs, setRef{out, el, uri})
	return out, nil
}

// checkAttrSets: każdy użyty zbiór istnieje i żaden zbiór nie używa sam siebie, wprost ani pośrednio.
func (c *compiler) checkAttrSets() error {
	for _, r := range c.setRefs {
		for _, q := range r.names {
			if c.sheet.attrSets[q] == nil {
				return c.errAt(CodeStylesheet, r.uri, r.el, "no attribute set named "+q.String())
			}
		}
	}
	const (
		visiting = 1
		done     = 2
	)
	state := map[qname]int{}
	var visit func(q qname) error
	visit = func(q qname) error {
		switch state[q] {
		case visiting:
			d := c.sheet.attrSets[q][0]
			return c.errAt(CodeCircular, d.uri, d.el, "attribute set "+q.String()+" uses itself")
		case done:
			return nil
		}
		state[q] = visiting
		for _, d := range c.sheet.attrSets[q] {
			for _, u := range d.uses {
				if err := visit(u); err != nil {
					return err
				}
			}
		}
		state[q] = done
		return nil
	}
	for q := range c.sheet.attrSets {
		if err := visit(q); err != nil {
			return err
		}
	}
	return nil
}

// useSets dodaje do bieżącego elementu atrybuty ze zbiorów, w podanej kolejności. Każda deklaracja zbioru
// (od najniższego pierwszeństwa, w kolejności arkusza) dodaje najpierw atrybuty zbiorów, których używa, potem
// własne; późniejszy atrybut o tej samej nazwie zastępuje wcześniejszy. Atrybuty liczymy z węzłem bieżącym
// miejsca użycia, ale bez jego zmiennych lokalnych: zbiór jest deklaracją najwyższego poziomu.
func (f *frame) useSets(names []qname, out *builder) error {
	for _, q := range names {
		for _, d := range f.t.s.attrSets[q] {
			if err := f.t.check(); err != nil {
				return err
			}
			if err := f.useSets(d.uses, out); err != nil {
				return err
			}
			fr := &frame{t: f.t, node: f.node, pos: f.pos, size: f.size}
			for _, in := range d.attrs {
				if err := in.exec(fr, out); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// --- xsl:namespace-alias (7.1.1) ---

// aliasDecls zbiera xsl:namespace-alias modułu.
func (c *compiler) aliasDecls(m *module) error {
	for _, te := range m.top {
		el, uri := te.el, te.uri
		if el.Space() != xslNS || el.Local() != "namespace-alias" {
			continue
		}
		from, err := c.aliasPrefix(el, uri, "stylesheet-prefix")
		if err != nil {
			return err
		}
		to, err := c.aliasPrefix(el, uri, "result-prefix")
		if err != nil {
			return err
		}
		if c.aliases == nil {
			c.aliases = map[string]string{}
		}
		c.aliases[from] = to
	}
	return nil
}

// aliasPrefix rozwija prefiks z atrybutu xsl:namespace-alias; #default to przestrzeń domyślna, a gdy jej nie
// ma, przestrzeń pusta.
func (c *compiler) aliasPrefix(el *xpath.Node, uri, attr string) (string, error) {
	p, ok := el.Attr("", attr)
	if !ok {
		return "", c.errAt(CodeStylesheet, uri, el, "xsl:namespace-alias has no "+attr+" attribute")
	}
	p = strings.TrimSpace(p)
	if p == "#default" {
		u, _ := el.LookupNamespace("")
		return u, nil
	}
	u, found := el.LookupNamespace(p)
	if !found || p == "" {
		return "", c.errAt(CodeStylesheet, uri, el, "undeclared namespace prefix "+strconv.Quote(p))
	}
	return u, nil
}

// alias zamienia przestrzeń nazw elementu albo atrybutu wynikowego według xsl:namespace-alias. Prefiks
// zostaje z arkusza (jak w xsltproc; XSLT 1.0 go nie przesądza), chyba że przestrzeń wyniku jest pusta.
func (c *compiler) alias(space, prefix string) (string, string) {
	to, ok := c.aliases[space]
	if !ok {
		return space, prefix
	}
	if to == "" {
		return "", ""
	}
	return to, prefix
}

// isQName: nazwa z najwyżej jednym prefiksem, obie części to NCName.
func isQName(s string) bool {
	p, l, ok := strings.Cut(s, ":")
	if !ok {
		return isNCName(s)
	}
	return isNCName(p) && isNCName(l)
}
