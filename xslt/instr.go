package xslt

import (
	"strings"

	"github.com/polestorm/goxpathgo/xpath"
)

// instr to instrukcja treści szablonu (sequence constructor).
type instr interface {
	exec(f *frame, out *builder) error
}

// static zwraca kontekst kompilacji wyrażeń elementu arkusza: przestrzenie nazw w jego zasięgu i funkcje XSLT
// z adresem bazowym modułu (document()).
func (c *compiler) static(el *xpath.Node, uri string) xpath.CompileOptions {
	return xpath.CompileOptions{Namespaces: el, Functions: c.funcsFor(el, uri)}
}

// funcsFor zwraca tablicę funkcji XSLT dla elementu. Funkcje używają elementu tylko do rozwijania QName, więc
// elementy z tym samym najbliższym przodkiem (albo sobą) deklarującym przestrzenie nazw i z tym samym modułem
// dzielą jedną tablicę zamiast budować ją dla każdego elementu.
func (c *compiler) funcsFor(el *xpath.Node, uri string) map[xpath.Name]*xpath.Function {
	scope := el
	for s := el; s != nil && s.Kind() == xpath.KindElement; s = s.Parent() {
		if len(s.DeclaredNamespaces()) > 0 {
			scope = s
			break
		}
	}
	k := funcsKey{scope, uri}
	if f, ok := c.funcs[k]; ok {
		return f
	}
	f := xsltFuncs(scope, uri)
	if c.funcs == nil {
		c.funcs = map[funcsKey]map[xpath.Name]*xpath.Function{}
	}
	c.funcs[k] = f
	return f
}

type funcsKey struct {
	scope *xpath.Node
	uri   string
}

func (c *compiler) xpathErr(err error, uri string, el *xpath.Node) error {
	e := &Error{URI: uri, Message: "invalid expression", Err: err}
	if el != nil {
		e.Line, e.Column = el.Line(), el.Column()
	}
	if xe, ok := err.(*xpath.Error); ok {
		e.Code = xe.Code
	} else {
		e.Code = CodeStylesheet
	}
	return e
}

func (c *compiler) expr(src string, el *xpath.Node, uri string) (*xpath.Expr, error) {
	e, err := xpath.Compile(src, c.static(el, uri))
	if err != nil {
		xe := c.xpathErr(err, uri, el)
		// w trybie zgodności w przód błędne wyrażenie (2.5), a w każdym trybie wywołanie funkcji rozszerzenia,
		// której nie ma (14.2), jest błędem dopiero przy obliczeniu
		if e, ok := xe.(*Error); ok && (forwards(el) || extensionCall(err)) {
			return deferred(e)
		}
		return nil, xe
	}
	return e, nil
}

func (c *compiler) requiredExpr(el *xpath.Node, uri, attr string) (*xpath.Expr, error) {
	src, ok := el.Attr("", attr)
	if !ok {
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" has no "+attr+" attribute")
	}
	return c.expr(src, el, uri)
}

// avt to szablon wartości atrybutu (XSLT 7.6.2): napisy na przemian z wyrażeniami.
type avt []avtPart

type avtPart struct {
	lit  string
	expr *xpath.Expr
}

func (c *compiler) avt(src string, el *xpath.Node, uri string) (avt, error) {
	var out avt
	var lit strings.Builder
	for i := 0; i < len(src); i++ {
		ch := src[i]
		switch {
		case ch == '{' && i+1 < len(src) && src[i+1] == '{':
			lit.WriteByte('{')
			i++
		case ch == '}' && i+1 < len(src) && src[i+1] == '}':
			lit.WriteByte('}')
			i++
		case ch == '}':
			return nil, c.errAt(CodeStylesheet, uri, el, "unmatched } in attribute value template "+src)
		case ch == '{':
			j := i + 1
			for j < len(src) && src[j] != '}' {
				if q := src[j]; q == '"' || q == '\'' {
					k := strings.IndexByte(src[j+1:], q)
					if k < 0 {
						j = len(src)
						break
					}
					j += k + 1
				}
				j++
			}
			if j >= len(src) {
				return nil, c.errAt(CodeStylesheet, uri, el, "unterminated { in attribute value template "+src)
			}
			e, err := c.expr(src[i+1:j], el, uri)
			if err != nil {
				return nil, err
			}
			if lit.Len() > 0 {
				out = append(out, avtPart{lit: lit.String()})
				lit.Reset()
			}
			out = append(out, avtPart{expr: e})
			i = j
		default:
			lit.WriteByte(ch)
		}
	}
	if lit.Len() > 0 || len(out) == 0 {
		out = append(out, avtPart{lit: lit.String()})
	}
	return out, nil
}

func (a avt) eval(f *frame) (string, error) {
	if len(a) == 1 && a[0].expr == nil {
		return a[0].lit, nil
	}
	var b strings.Builder
	for _, p := range a {
		if p.expr == nil {
			b.WriteString(p.lit)
			continue
		}
		v, err := f.eval(p.expr)
		if err != nil {
			return "", err
		}
		b.WriteString(xpath.ToString(v))
	}
	return b.String(), nil
}

// sequence kompiluje listę węzłów arkusza (treść szablonu, xsl:if, elementu wynikowego…).
func (c *compiler) sequence(nodes []*xpath.Node, uri string) ([]instr, error) {
	var out []instr
	mark := len(c.locals)
	defer func() { c.locals = c.locals[:mark] }()
	for _, n := range nodes {
		if n.Kind() == xpath.KindText {
			out = append(out, &textInstr{s: n.Value()})
			continue
		}
		in, err := c.instruction(n, uri)
		if err != nil {
			return nil, err
		}
		switch in.(type) {
		case nil:
		case *varInstr:
			out = append(out, in)
		default:
			out = append(out, &placed{in: in, uri: uri, el: n})
		}
	}
	return out, nil
}

// placed dopisuje do błędu XPath z wykonania instrukcji jej miejsce w arkuszu (najgłębsze miejsce wygrywa,
// bo placeErr nie zmienia *Error).
type placed struct {
	in  instr
	uri string
	el  *xpath.Node
}

func (p *placed) exec(f *frame, out *builder) error {
	if err := p.in.exec(f, out); err != nil {
		return placeErr(err, p.uri, p.el)
	}
	return nil
}

func (c *compiler) children(el *xpath.Node, uri string) ([]instr, error) {
	return c.sequence(c.significantChildren(el), uri)
}

func (c *compiler) instruction(el *xpath.Node, uri string) (instr, error) {
	if el.Space() != xslNS {
		ext, err := c.isExtension(el, uri)
		if err != nil {
			return nil, err
		}
		if ext {
			return c.fallback(el, uri) // goxsltgo nie ma elementów rozszerzeń (14.1)
		}
		return c.literalElement(el, uri)
	}
	switch el.Local() {
	case "apply-templates":
		return c.applyTemplates(el, uri)
	case "call-template":
		n, ok := el.Attr("", "name")
		if !ok {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:call-template has no name attribute")
		}
		q, err := c.expandQName(el, uri, n)
		if err != nil {
			return nil, err
		}
		params, err := c.withParams(el, uri)
		if err != nil {
			return nil, err
		}
		in := &callInstr{name: q, params: params, el: el, uri: uri}
		c.calls = append(c.calls, in)
		return in, nil
	case "for-each":
		sel, err := c.requiredExpr(el, uri, "select")
		if err != nil {
			return nil, err
		}
		keys, kids, err := c.sortKeys(el, uri, c.significantChildren(el), true)
		if err != nil {
			return nil, err
		}
		body, err := c.sequence(kids, uri)
		if err != nil {
			return nil, err
		}
		return &forEachInstr{sel: sel, sort: keys, body: body}, nil
	case "if":
		test, err := c.requiredExpr(el, uri, "test")
		if err != nil {
			return nil, err
		}
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		return &ifInstr{test: test, body: body}, nil
	case "choose":
		return c.choose(el, uri)
	case "value-of":
		sel, err := c.requiredExpr(el, uri, "select")
		if err != nil {
			return nil, err
		}
		raw, err := c.doe(el, uri)
		if err != nil {
			return nil, err
		}
		return &valueOfInstr{sel: sel, raw: raw}, nil
	case "text":
		raw, err := c.doe(el, uri)
		if err != nil {
			return nil, err
		}
		var b strings.Builder
		for ch := el.FirstChild(); ch != nil; ch = ch.NextSibling() {
			switch ch.Kind() {
			case xpath.KindText:
				b.WriteString(ch.Value())
			case xpath.KindElement:
				return nil, c.errAt(CodeStylesheet, uri, ch, "xsl:text may contain only text")
			}
		}
		return &textInstr{s: b.String(), raw: raw}, nil
	case "copy-of":
		sel, err := c.requiredExpr(el, uri, "select")
		if err != nil {
			return nil, err
		}
		return &copyOfInstr{sel: sel}, nil
	case "variable":
		d, err := c.varDecl(el, uri)
		if err != nil {
			return nil, err
		}
		if err := c.bindLocal(d); err != nil {
			return nil, err
		}
		return &varInstr{d: d}, nil
	case "param":
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:param is allowed only at the top level and at the start of xsl:template")
	case "attribute":
		return c.attribute(el, uri)
	case "element":
		sets, err := c.useSets(el, uri, "")
		if err != nil {
			return nil, err
		}
		name, err := c.requiredAVT(el, uri, "name")
		if err != nil {
			return nil, err
		}
		ns, err := c.optionalAVT(el, uri, "namespace")
		if err != nil {
			return nil, err
		}
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		return &elementInstr{name: name, ns: ns, sets: sets, body: body, el: el}, nil
	case "copy":
		sets, err := c.useSets(el, uri, "")
		if err != nil {
			return nil, err
		}
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		return &copyInstr{sets: sets, body: body}, nil
	case "comment":
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		return &commentInstr{body: body}, nil
	case "processing-instruction":
		name, err := c.requiredAVT(el, uri, "name")
		if err != nil {
			return nil, err
		}
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		return &piInstr{name: name, body: body}, nil
	case "number":
		return c.number(el, uri)
	case "message":
		body, err := c.children(el, uri)
		if err != nil {
			return nil, err
		}
		term, _ := el.Attr("", "terminate")
		return &messageInstr{body: body, terminate: term == "yes", el: el, uri: uri}, nil
	case "fallback":
		return nil, nil // xsl:fallback w instrukcji, którą znamy, nic nie robi (15)
	case "sort":
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:sort is allowed only in xsl:for-each and xsl:apply-templates")
	case "apply-imports":
		if len(c.significantChildren(el)) > 0 {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:apply-imports must be empty")
		}
		return &applyImportsInstr{el: el, uri: uri}, nil
	}
	if forwards(el) {
		return c.fallback(el, uri) // nieznany element XSLT w trybie zgodności w przód (2.5)
	}
	return nil, c.errAt(CodeStylesheet, uri, el, "unknown XSLT instruction xsl:"+el.Local())
}

// bindLocal dodaje zmienną lokalną do zasięgu; przesłonięcie innej zmiennej lokalnej albo parametru tego
// samego szablonu jest błędem (11.5), przesłonięcie globalnej wolno.
func (c *compiler) bindLocal(d *varDecl) error {
	for _, q := range c.locals {
		if q == d.name {
			return c.errAt(CodeStylesheet, d.uri, d.el, "variable $"+d.name.local+" shadows another local variable or parameter")
		}
	}
	c.locals = append(c.locals, d.name)
	return nil
}

// doe czyta disable-output-escaping z xsl:text i xsl:value-of (16.4).
func (c *compiler) doe(el *xpath.Node, uri string) (bool, error) {
	switch v, _ := el.Attr("", "disable-output-escaping"); v {
	case "", "no":
		return false, nil
	case "yes":
		return true, nil
	default:
		return false, c.errAt(CodeStylesheet, uri, el, "disable-output-escaping must be yes or no, not "+v)
	}
}

func (c *compiler) requiredAVT(el *xpath.Node, uri, attr string) (avt, error) {
	src, ok := el.Attr("", attr)
	if !ok {
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" has no "+attr+" attribute")
	}
	return c.avt(src, el, uri)
}

func (c *compiler) optionalAVT(el *xpath.Node, uri, attr string) (avt, error) {
	src, ok := el.Attr("", attr)
	if !ok {
		return nil, nil
	}
	return c.avt(src, el, uri)
}

func (c *compiler) withParams(el *xpath.Node, uri string) ([]*varDecl, error) {
	return c.withParamsOf(el, uri, c.significantChildren(el))
}

func (c *compiler) withParamsOf(el *xpath.Node, uri string, kids []*xpath.Node) ([]*varDecl, error) {
	var out []*varDecl
	for _, k := range kids {
		if k.Kind() == xpath.KindElement && k.Space() == xslNS && k.Local() == "with-param" {
			d, err := c.varDecl(k, uri)
			if err != nil {
				return nil, err
			}
			out = append(out, d)
			continue
		}
		if el.Local() == "apply-templates" {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:apply-templates may contain only xsl:sort and xsl:with-param")
		}
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" may contain only xsl:with-param")
	}
	return out, nil
}

func (c *compiler) applyTemplates(el *xpath.Node, uri string) (instr, error) {
	in := &applyInstr{}
	if sel, ok := el.Attr("", "select"); ok {
		e, err := c.expr(sel, el, uri)
		if err != nil {
			return nil, err
		}
		in.sel = e
	}
	if md, ok := el.Attr("", "mode"); ok {
		q, err := c.expandQName(el, uri, md)
		if err != nil {
			return nil, err
		}
		in.mode = q
	}
	keys, kids, err := c.sortKeys(el, uri, c.significantChildren(el), false)
	if err != nil {
		return nil, err
	}
	in.sort = keys
	params, err := c.withParamsOf(el, uri, kids)
	if err != nil {
		return nil, err
	}
	in.params = params
	return in, nil
}

func (c *compiler) choose(el *xpath.Node, uri string) (instr, error) {
	in := &chooseInstr{}
	for _, k := range c.significantChildren(el) {
		if k.Kind() == xpath.KindElement && k.Space() == xslNS && k.Local() != "when" && k.Local() != "otherwise" && forwards(k) {
			continue // nieznany element XSLT w trybie zgodności w przód (2.5)
		}
		if k.Kind() != xpath.KindElement || k.Space() != xslNS || (k.Local() != "when" && k.Local() != "otherwise") {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:choose may contain only xsl:when and xsl:otherwise")
		}
		body, err := c.children(k, uri)
		if err != nil {
			return nil, err
		}
		if k.Local() == "otherwise" {
			if in.otherwise != nil {
				return nil, c.errAt(CodeStylesheet, uri, k, "xsl:choose has more than one xsl:otherwise")
			}
			in.otherwise = body
			if in.otherwise == nil {
				in.otherwise = []instr{}
			}
			continue
		}
		if in.otherwise != nil {
			return nil, c.errAt(CodeStylesheet, uri, k, "xsl:when after xsl:otherwise")
		}
		test, err := c.requiredExpr(k, uri, "test")
		if err != nil {
			return nil, err
		}
		in.whens = append(in.whens, when{test, body})
	}
	if len(in.whens) == 0 {
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:choose has no xsl:when")
	}
	return in, nil
}

func (c *compiler) attribute(el *xpath.Node, uri string) (instr, error) {
	name, err := c.requiredAVT(el, uri, "name")
	if err != nil {
		return nil, err
	}
	ns, err := c.optionalAVT(el, uri, "namespace")
	if err != nil {
		return nil, err
	}
	body, err := c.children(el, uri)
	if err != nil {
		return nil, err
	}
	return &attributeInstr{name: name, ns: ns, body: body, el: el}, nil
}

// literalElement kompiluje element wynikowy (XSLT 7.1.1): atrybuty jako szablony wartości, węzły przestrzeni
// nazw z arkusza bez przestrzeni XSLT i bez przestrzeni wyłączonych.
func (c *compiler) literalElement(el *xpath.Node, uri string) (instr, error) {
	sets, err := c.useSets(el, uri, xslNS)
	if err != nil {
		return nil, err
	}
	excluded := excludedNamespaces(el)
	in := &literalInstr{sets: sets}
	in.space, in.prefix = c.alias(el.Space(), el.Prefix())
	in.local = el.Local()
	scope := el.InScopeNamespaces()
	if len(scope) > 1 {
		in.decls = make([]xpath.Binding, 0, len(scope)) // bez xml, z miejscem na odwiązanie
	}
	for _, b := range scope {
		if b.Prefix == "xml" || excluded[b.URI] {
			continue
		}
		if to, ok := c.aliases[b.URI]; ok {
			// węzeł przestrzeni z przestrzenią aliasu dostaje przestrzeń wyniku (7.1.1); prefiksu nie można
			// związać z pustą przestrzenią, więc taki węzeł znika
			if to == "" && b.Prefix != "" {
				continue
			}
			b.URI = to
		}
		in.decls = append(in.decls, b)
	}
	if in.space != el.Space() {
		// element w przestrzeni z aliasu potrzebuje wiązania swojego prefiksu z nową przestrzenią
		bound := false
		for i, b := range in.decls {
			if b.Prefix == in.prefix {
				in.decls[i].URI, bound = in.space, true
			}
		}
		if !bound {
			in.decls = append(in.decls, xpath.Binding{Prefix: in.prefix, URI: in.space})
		}
	}
	// po aliasach, bo one zmieniają wiązania w miejscu, a undeclareDefault jest wspólne
	switch {
	case len(in.decls) == 0:
		in.decls = undeclareDefault
	case !hasDefault(in.decls):
		// brak węzła przestrzeni domyślnej zapisujemy jako odwiązanie: pod rodzicem z przestrzenią domyślną
		// wynik dostaje xmlns="" (inaczej po wczytaniu element miałby węzeł przestrzeni nazw, którego nie ma)
		in.decls = append(in.decls, xpath.Binding{})
	}
	for i := range el.NumAttrs() {
		a := el.AttrAt(i)
		if a.Space() == xslNS {
			continue
		}
		v, err := c.avt(a.Value(), el, uri)
		if err != nil {
			return nil, err
		}
		space, prefix := a.Space(), a.Prefix()
		if space != "" {
			space, prefix = c.alias(space, prefix)
		}
		in.attrs = append(in.attrs, literalAttr{space: space, local: a.Local(), prefix: prefix, value: v})
	}
	body, err := c.children(el, uri)
	if err != nil {
		return nil, err
	}
	in.body = body
	return in, nil
}

// excludedNamespaces zbiera przestrzenie wyłączone z wyniku dla elementu wynikowego: XSLT,
// exclude-result-prefixes i extension-element-prefixes na xsl:stylesheet oraz xsl:exclude-result-prefixes
// na elementach wynikowych przodkach (7.1.1).
func excludedNamespaces(el *xpath.Node) map[string]bool {
	out := map[string]bool{xslNS: true}
	for e := el; e != nil && e.Kind() == xpath.KindElement; e = e.Parent() {
		space := ""
		if e.Space() != xslNS {
			space = xslNS
		} else if e.Local() != "stylesheet" && e.Local() != "transform" {
			continue // w XSLT 1.0 inne elementy XSLT nie mają tych atrybutów (2.0 je dodaje)
		}
		for _, attr := range []string{"exclude-result-prefixes", "extension-element-prefixes"} {
			v, ok := e.Attr(space, attr)
			if !ok {
				continue
			}
			for _, p := range strings.Fields(v) {
				if p == "#default" {
					p = ""
				}
				if u, ok := e.LookupNamespace(p); ok {
					out[u] = true
				}
			}
		}
	}
	return out
}

// undeclareDefault to wspólne wiązania elementu wynikowego bez żadnej przestrzeni nazw: samo odwiązanie
// przestrzeni domyślnej. Builder nie zmienia danego mu wycinka (Namespace dopisuje do kopii), więc może być wspólny.
var undeclareDefault = []xpath.Binding{{}}
