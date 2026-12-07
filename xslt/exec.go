package xslt

import (
	"context"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode"

	"github.com/polestorm/goxsltgo/internal/serialize"
	"github.com/polestorm/goxsltgo/internal/tree"
	"github.com/polestorm/goxsltgo/internal/xpath"
)

// transform to stan jednego przekształcenia.
type transform struct {
	s       *Stylesheet
	ctx     context.Context
	src     *tree.Doc
	params  Params
	docs    map[string]*tree.Doc // document(): ten sam URI daje ten sam dokument (12.1)
	seq     int
	depth   int
	nodes   int
	steps   int
	globals map[qname]xpath.Value
	busy    map[qname]bool
}

// binding to zmienna lokalna w zasięgu (lista jednokierunkowa, najbliższa na początku).
type binding struct {
	name qname
	val  xpath.Value
	next *binding
}

// frame to kontekst wykonania instrukcji: węzeł bieżący, pozycja i rozmiar listy węzłów bieżących, zmienne.
type frame struct {
	t         *transform
	node      *tree.Node
	pos, size int
	vars      *binding
}

// xenv łączy XPath ze stanem przekształcenia: zmienne i węzeł bieżący dla current().
type xenv struct {
	t    *transform
	vars *binding
	cur  *tree.Node
}

func (e *xenv) Variable(space, local string) (xpath.Value, bool, error) {
	q := qname{space, local}
	for b := e.vars; b != nil; b = b.next {
		if b.name == q {
			return b.val, true, nil
		}
	}
	if e.t == nil {
		return nil, false, nil
	}
	return e.t.global(q)
}

func (f *frame) env() *xenv { return &xenv{t: f.t, vars: f.vars, cur: f.node} }

func (f *frame) eval(e *xpath.Expr) (xpath.Value, error) {
	return e.Eval(&xpath.Context{Node: f.node, Pos: f.pos, Size: f.size, Env: f.env()})
}

func (s *Stylesheet) transform(ctx context.Context, src *tree.Doc, params Params, w io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	t := &transform{s: s, ctx: ctx, params: params, docs: map[string]*tree.Doc{}, seq: s.nextSeq,
		globals: map[qname]xpath.Value{}, busy: map[qname]bool{}}
	// dokument źródłowy dostaje numer po modułach arkusza, żeby kolejność drzew była stała
	src.Seq = t.newSeq()
	t.src = src
	// zmienne globalne liczymy wszystkie, w kolejności deklaracji (błędy wychodzą zawsze, także nieużywanych)
	for _, g := range s.globalList {
		if _, _, err := t.global(g.decl.name); err != nil {
			return err
		}
	}
	out := t.newBuilder()
	root := &frame{t: t, node: src.Root, pos: 1, size: 1}
	if err := t.apply(root, xpath.NodeSet{src.Root}, qname{}, nil, out); err != nil {
		return err
	}
	out.doc.Renumber()
	return serialize.Write(w, out.doc.Root, s.output.settings(out.doc.Root))
}

func (t *transform) newSeq() int {
	t.seq++
	return t.seq
}

// global zwraca wartość zmiennej albo parametru globalnego, liczoną leniwie z wykryciem cykli (11.4).
func (t *transform) global(q qname) (xpath.Value, bool, error) {
	if v, ok := t.globals[q]; ok {
		return v, true, nil
	}
	g, ok := t.s.globals[q]
	if !ok {
		return nil, false, nil
	}
	if t.busy[q] {
		return nil, false, &Error{Code: CodeCircular, URI: g.decl.uri, Line: g.decl.el.Line, Column: g.decl.el.Column,
			Message: "global variable $" + q.local + " depends on itself"}
	}
	t.busy[q] = true
	defer delete(t.busy, q)
	var v xpath.Value
	if p, given := t.params[q.local]; given && g.decl.isParam && q.space == "" {
		v = p
	} else {
		f := &frame{t: t, node: t.src.Root, pos: 1, size: 1}
		var err error
		v, err = f.value(g.decl)
		if err != nil {
			return nil, false, err
		}
	}
	t.globals[q] = v
	return v, true, nil
}

// value liczy wartość xsl:variable, xsl:param albo xsl:with-param (11.2).
func (f *frame) value(d *varDecl) (xpath.Value, error) {
	if d.sel != nil {
		v, err := f.eval(d.sel)
		if err != nil {
			return nil, placeErr(err, d.uri, d.el)
		}
		return v, nil
	}
	if len(d.body) == 0 {
		return "", nil
	}
	b := f.t.newBuilder()
	if err := execSeq(d.body, f, b); err != nil {
		return nil, err
	}
	b.doc.Renumber()
	return &xpath.Fragment{Root: b.doc.Root}, nil
}

// placeErr dopisuje do błędu XPath miejsce w arkuszu.
func placeErr(err error, uri string, el *tree.Node) error {
	switch e := err.(type) {
	case *Error:
		return e
	case *xpath.Error:
		// błąd XSLT zgłoszony z funkcji (document(), anulowanie) zachowuje swój kod
		var inner *Error
		if errors.As(e.Err, &inner) {
			return inner
		}
		out := &Error{Code: e.Code, URI: uri, Message: "evaluation failed", Err: e}
		if el != nil {
			out.Line, out.Column = el.Line, el.Column
		}
		return out
	}
	return err
}

func (t *transform) check() error {
	t.steps++
	if t.steps&1023 == 0 {
		if err := t.ctx.Err(); err != nil {
			return &Error{Code: CodeCanceled, Message: "the transformation was canceled", Err: err}
		}
	}
	return nil
}

func execSeq(body []instr, f *frame, out *builder) error {
	fr := *f
	for _, in := range body {
		if v, ok := in.(*varInstr); ok {
			val, err := fr.value(v.d)
			if err != nil {
				return err
			}
			fr.vars = &binding{name: v.d.name, val: val, next: fr.vars}
			continue
		}
		if err := in.exec(&fr, out); err != nil {
			return err
		}
	}
	return nil
}

// apply stosuje szablony do listy węzłów (5.4).
func (t *transform) apply(f *frame, nodes xpath.NodeSet, mode qname, params []*binding, out *builder) error {
	for i, n := range nodes {
		if err := t.check(); err != nil {
			return err
		}
		fr := &frame{t: t, node: n, pos: i + 1, size: len(nodes)}
		r, err := t.findRule(n, mode)
		if err != nil {
			return err
		}
		if r == nil {
			if err := t.builtin(fr, mode, out); err != nil {
				return err
			}
			continue
		}
		if err := t.invoke(r.t, fr, params, out); err != nil {
			return err
		}
	}
	return nil
}

func (t *transform) findRule(n *tree.Node, mode qname) (*rule, error) {
	env := &xenv{t: t, cur: n}
	for _, r := range t.s.rules[mode] {
		ok, err := r.pat.Matches(n, env)
		if err != nil {
			return nil, placeErr(err, r.t.uri, r.t.el)
		}
		if ok {
			return r, nil
		}
	}
	return nil, nil
}

// builtin to wbudowane reguły szablonów (5.8).
func (t *transform) builtin(f *frame, mode qname, out *builder) error {
	switch f.node.Kind {
	case tree.Root, tree.Element:
		return t.apply(f, xpath.NodeSet(f.node.Children), mode, nil, out)
	case tree.Text, tree.Attribute:
		return out.text(f.node.Value)
	}
	return nil
}

// invoke wykonuje szablon w kontekście f z parametrami przekazanymi przez wywołującego.
func (t *transform) invoke(tp *template, f *frame, params []*binding, out *builder) error {
	if err := t.check(); err != nil {
		return err
	}
	t.depth++
	defer func() { t.depth-- }()
	if t.depth > t.s.maxDepth() {
		return &Error{Code: CodeLimitDepth, URI: tp.uri, Line: tp.el.Line, Column: tp.el.Column,
			Message: "template calls nested deeper than " + strconv.Itoa(t.s.maxDepth())}
	}
	fr := &frame{t: t, node: f.node, pos: f.pos, size: f.size}
	for _, d := range tp.params {
		var val xpath.Value
		found := false
		for _, p := range params {
			if p.name == d.name {
				val, found = p.val, true
				break
			}
		}
		if !found {
			var err error
			val, err = fr.value(d)
			if err != nil {
				return err
			}
		}
		fr.vars = &binding{name: d.name, val: val, next: fr.vars}
	}
	return execSeq(tp.body, fr, out)
}

func (s *Stylesheet) maxDepth() int {
	if s.opts.MaxDepth > 0 {
		return s.opts.MaxDepth
	}
	return DefaultMaxDepth
}

func (s *Stylesheet) maxNodes() int {
	if s.opts.MaxOutputNodes > 0 {
		return s.opts.MaxOutputNodes
	}
	return DefaultMaxOutputNodes
}

// evalParams liczy xsl:with-param w kontekście wywołującego.
func (f *frame) evalParams(ds []*varDecl) ([]*binding, error) {
	var out []*binding
	for _, d := range ds {
		v, err := f.value(d)
		if err != nil {
			return nil, err
		}
		out = append(out, &binding{name: d.name, val: v})
	}
	return out, nil
}

// --- instrukcje ---

type textInstr struct{ s string }

func (in *textInstr) exec(_ *frame, out *builder) error { return out.text(in.s) }

type literalAttr struct {
	space, local, prefix string
	value                avt
}

type literalInstr struct {
	space, local, prefix string
	decls                []tree.Binding
	attrs                []literalAttr
	body                 []instr
}

func (in *literalInstr) exec(f *frame, out *builder) error {
	if err := out.startElement(in.space, in.local, in.prefix, in.decls); err != nil {
		return err
	}
	for _, a := range in.attrs {
		v, err := a.value.eval(f)
		if err != nil {
			return err
		}
		if err := out.attribute(a.space, a.local, a.prefix, v); err != nil {
			return err
		}
	}
	if err := execSeq(in.body, f, out); err != nil {
		return err
	}
	out.endElement()
	return nil
}

type applyInstr struct {
	sel    *xpath.Expr
	mode   qname
	params []*varDecl
}

func (in *applyInstr) exec(f *frame, out *builder) error {
	var nodes xpath.NodeSet
	if in.sel == nil {
		nodes = xpath.NodeSet(f.node.Children)
	} else {
		v, err := f.eval(in.sel)
		if err != nil {
			return err
		}
		ns, ok := v.(xpath.NodeSet)
		if !ok {
			return &Error{Code: CodeXPathNotNodeSet, Message: "xsl:apply-templates select does not give a node-set: " + in.sel.String()}
		}
		nodes = ns
	}
	params, err := f.evalParams(in.params)
	if err != nil {
		return err
	}
	return f.t.apply(f, nodes, in.mode, params, out)
}

type callInstr struct {
	name   qname
	params []*varDecl
	el     *tree.Node
	uri    string
}

func (in *callInstr) exec(f *frame, out *builder) error {
	tp := f.t.s.named[in.name]
	if tp == nil {
		return &Error{Code: CodeUnknownTemplate, URI: in.uri, Line: in.el.Line, Column: in.el.Column, Message: "no template named " + in.name.String()}
	}
	params, err := f.evalParams(in.params)
	if err != nil {
		return err
	}
	return f.t.invoke(tp, f, params, out)
}

type forEachInstr struct {
	sel  *xpath.Expr
	body []instr
}

func (in *forEachInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	ns, ok := v.(xpath.NodeSet)
	if !ok {
		return &Error{Code: CodeXPathNotNodeSet, Message: "xsl:for-each select does not give a node-set: " + in.sel.String()}
	}
	for i, n := range ns {
		if err := f.t.check(); err != nil {
			return err
		}
		fr := &frame{t: f.t, node: n, pos: i + 1, size: len(ns), vars: f.vars}
		if err := execSeq(in.body, fr, out); err != nil {
			return err
		}
	}
	return nil
}

type ifInstr struct {
	test *xpath.Expr
	body []instr
}

func (in *ifInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.test)
	if err != nil {
		return err
	}
	if xpath.ToBool(v) {
		return execSeq(in.body, f, out)
	}
	return nil
}

type when struct {
	test *xpath.Expr
	body []instr
}

type chooseInstr struct {
	whens     []when
	otherwise []instr
}

func (in *chooseInstr) exec(f *frame, out *builder) error {
	for _, w := range in.whens {
		v, err := f.eval(w.test)
		if err != nil {
			return err
		}
		if xpath.ToBool(v) {
			return execSeq(w.body, f, out)
		}
	}
	return execSeq(in.otherwise, f, out)
}

type valueOfInstr struct{ sel *xpath.Expr }

func (in *valueOfInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	return out.text(xpath.ToString(v))
}

type copyOfInstr struct{ sel *xpath.Expr }

func (in *copyOfInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	switch x := v.(type) {
	case xpath.NodeSet:
		for _, n := range x {
			if err := out.copyNode(n, true); err != nil {
				return err
			}
		}
		return nil
	case *xpath.Fragment:
		return out.copyNode(x.Root, true)
	}
	return out.text(xpath.ToString(v))
}

type varInstr struct{ d *varDecl }

func (in *varInstr) exec(*frame, *builder) error { return nil } // obsługuje execSeq

type attributeInstr struct {
	name, ns avt
	body     []instr
	el       *tree.Node
}

func (in *attributeInstr) exec(f *frame, out *builder) error {
	space, local, prefix, err := in.resolveName(f, in.name, in.ns, in.el, false)
	if err != nil {
		return err
	}
	val, err := f.textOf(in.body)
	if err != nil {
		return err
	}
	if local == "xmlns" && prefix == "" {
		return nil // xmlns nie jest atrybutem (7.1.3)
	}
	return out.attribute(space, local, prefix, val)
}

// resolveName liczy nazwę xsl:element albo xsl:attribute: QName z prefiksem z zasięgu elementu arkusza albo
// przestrzeń z atrybutu namespace (7.1.2, 7.1.3).
func (in *attributeInstr) resolveName(f *frame, name, ns avt, el *tree.Node, isElement bool) (space, local, prefix string, err error) {
	qn, err := name.eval(f)
	if err != nil {
		return "", "", "", err
	}
	qn = strings.TrimSpace(qn)
	prefix, local, hasPrefix := strings.Cut(qn, ":")
	if !hasPrefix {
		local, prefix = prefix, ""
	}
	if local == "" || strings.ContainsAny(local, " :") {
		return "", "", "", &Error{Code: CodeStylesheet, Line: el.Line, Column: el.Column, Message: "invalid name " + strconv.Quote(qn)}
	}
	if ns != nil {
		space, err = ns.eval(f)
		return space, local, prefix, err
	}
	if hasPrefix || isElement {
		u, ok := el.LookupNamespace(prefix)
		if !ok && hasPrefix {
			return "", "", "", &Error{Code: CodeStylesheet, Line: el.Line, Column: el.Column, Message: "undeclared namespace prefix " + strconv.Quote(prefix)}
		}
		space = u
	}
	return space, local, prefix, nil
}

// textOf wykonuje treść do fragmentu i zwraca jego tekst (xsl:attribute, xsl:comment, xsl:message).
func (f *frame) textOf(body []instr) (string, error) {
	if len(body) == 0 {
		return "", nil
	}
	b := f.t.newBuilder()
	if err := execSeq(body, f, b); err != nil {
		return "", err
	}
	return b.doc.Root.StringValue(), nil
}

type elementInstr struct {
	name, ns avt
	body     []instr
	el       *tree.Node
}

func (in *elementInstr) exec(f *frame, out *builder) error {
	space, local, prefix, err := (&attributeInstr{}).resolveName(f, in.name, in.ns, in.el, true)
	if err != nil {
		return err
	}
	var decls []tree.Binding
	if space != "" || prefix == "" {
		decls = []tree.Binding{{Prefix: prefix, URI: space}}
	}
	if err := out.startElement(space, local, prefix, decls); err != nil {
		return err
	}
	if err := execSeq(in.body, f, out); err != nil {
		return err
	}
	out.endElement()
	return nil
}

type copyInstr struct{ body []instr }

func (in *copyInstr) exec(f *frame, out *builder) error {
	n := f.node
	switch n.Kind {
	case tree.Element:
		var decls []tree.Binding
		for _, b := range n.InScope() {
			if b.Prefix != "xml" {
				decls = append(decls, b)
			}
		}
		if err := out.startElement(n.Space, n.Local, n.Prefix, decls); err != nil {
			return err
		}
		if err := execSeq(in.body, f, out); err != nil {
			return err
		}
		out.endElement()
		return nil
	case tree.Root:
		return execSeq(in.body, f, out)
	}
	return out.copyNode(n, false)
}

type commentInstr struct{ body []instr }

func (in *commentInstr) exec(f *frame, out *builder) error {
	s, err := f.textOf(in.body)
	if err != nil {
		return err
	}
	if strings.Contains(s, "--") || strings.HasSuffix(s, "-") {
		return &Error{Code: CodeResultTree, Message: `"--" or a final "-" is not allowed in a comment`}
	}
	return out.add(&tree.Node{Kind: tree.Comment, Value: s})
}

type piInstr struct {
	name avt
	body []instr
}

func (in *piInstr) exec(f *frame, out *builder) error {
	name, err := in.name.eval(f)
	if err != nil {
		return err
	}
	s, err := f.textOf(in.body)
	if err != nil {
		return err
	}
	if strings.Contains(s, "?>") {
		return &Error{Code: CodeResultTree, Message: `"?>" is not allowed in a processing instruction`}
	}
	if name == "" || strings.ContainsAny(name, " :") || strings.EqualFold(name, "xml") {
		return &Error{Code: CodeResultTree, Message: "invalid processing instruction name " + strconv.Quote(name)}
	}
	return out.add(&tree.Node{Kind: tree.ProcInst, Local: name, Value: s})
}

type messageInstr struct {
	body      []instr
	terminate bool
	el        *tree.Node
	uri       string
}

func (in *messageInstr) exec(f *frame, _ *builder) error {
	if !in.terminate {
		return nil
	}
	s, err := f.textOf(in.body)
	if err != nil {
		return err
	}
	return &Error{Code: CodeTerminated, URI: in.uri, Line: in.el.Line, Column: in.el.Column, Message: s}
}

type numberInstr struct {
	value  *xpath.Expr
	format avt
}

func (in *numberInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.value)
	if err != nil {
		return err
	}
	format, err := in.format.eval(f)
	if err != nil {
		return err
	}
	return out.text(formatNumber(xpath.Round(xpath.ToNumber(v)), format))
}

// formatNumber formatuje jedną liczbę według atrybutu format (7.7.1): przedrostek, pierwszy token, przyrostek.
func formatNumber(n float64, format string) string {
	if n != n || n < 1 || n > 1e15 {
		return xpath.NumberToString(n)
	}
	alnum := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	rs := []rune(format)
	i := 0
	for i < len(rs) && !alnum(rs[i]) {
		i++
	}
	prefix := string(rs[:i])
	j := i
	for j < len(rs) && alnum(rs[j]) {
		j++
	}
	tok := string(rs[i:j])
	k := len(rs)
	for k > j && !alnum(rs[k-1]) {
		k--
	}
	suffix := string(rs[k:])
	if tok == "" {
		tok = "1"
	}
	v := int64(n)
	var body string
	switch {
	case tok == "a" || tok == "A":
		body = alphabetic(v, rune(tok[0]))
	case tok == "i" || tok == "I":
		body = roman(v)
		if tok == "i" {
			body = strings.ToLower(body)
		}
	case strings.Trim(tok, "0") == "1":
		body = strconv.FormatInt(v, 10)
		for len(body) < len(tok) {
			body = "0" + body
		}
	default:
		body = strconv.FormatInt(v, 10)
	}
	return prefix + body + suffix
}

func alphabetic(n int64, base rune) string {
	var out []rune
	for n > 0 {
		n--
		out = append([]rune{base + rune(n%26)}, out...)
		n /= 26
	}
	return string(out)
}

func roman(n int64) string {
	if n >= 5000 {
		return strconv.FormatInt(n, 10)
	}
	vals := []int64{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}
	syms := []string{"M", "CM", "D", "CD", "C", "XC", "L", "XL", "X", "IX", "V", "IV", "I"}
	var b strings.Builder
	for i, v := range vals {
		for n >= v {
			b.WriteString(syms[i])
			n -= v
		}
	}
	return b.String()
}

// --- drzewo wyniku ---

type builder struct {
	t   *transform
	doc *tree.Doc
	cur *tree.Node
}

func (t *transform) newBuilder() *builder {
	d := tree.NewDoc("", t.newSeq())
	return &builder{t: t, doc: d, cur: d.Root}
}

func (b *builder) count() error {
	b.t.nodes++
	if b.t.nodes > b.t.s.maxNodes() {
		return &Error{Code: CodeLimitOutput, Message: "the result has more than " + strconv.Itoa(b.t.s.maxNodes()) + " nodes"}
	}
	return nil
}

func (b *builder) add(n *tree.Node) error {
	if err := b.count(); err != nil {
		return err
	}
	n.Parent = b.cur
	b.cur.Children = append(b.cur.Children, n)
	return nil
}

func (b *builder) text(s string) error {
	if s == "" {
		return nil
	}
	if k := len(b.cur.Children); k > 0 && b.cur.Children[k-1].Kind == tree.Text {
		b.cur.Children[k-1].Value += s
		return nil
	}
	return b.add(&tree.Node{Kind: tree.Text, Value: s})
}

func (b *builder) startElement(space, local, prefix string, decls []tree.Binding) error {
	el := &tree.Node{Kind: tree.Element, Space: space, Local: local, Prefix: prefix, Decls: decls}
	if err := b.add(el); err != nil {
		return err
	}
	b.cur = el
	return nil
}

func (b *builder) endElement() { b.cur = b.cur.Parent }

// attribute dodaje atrybut do bieżącego elementu; atrybut o tej samej nazwie zastępuje poprzedni. Atrybut po
// dzieciach albo poza elementem to błąd (7.1.3; xsltproc też go zgłasza zamiast pomijać).
func (b *builder) attribute(space, local, prefix, value string) error {
	el := b.cur
	if el.Kind != tree.Element {
		return &Error{Code: CodeResultTree, Message: "attribute " + local + " is not inside an element"}
	}
	if len(el.Children) > 0 {
		return &Error{Code: CodeResultTree, Message: "attribute " + local + " is added after children of element " + el.Local}
	}
	for _, a := range el.Attrs {
		if a.Space == space && a.Local == local {
			a.Value = value
			return nil
		}
	}
	if err := b.count(); err != nil {
		return err
	}
	el.Attrs = append(el.Attrs, &tree.Node{Kind: tree.Attribute, Space: space, Local: local, Prefix: prefix, Value: value, Parent: el})
	return nil
}

// copyNode kopiuje węzeł do wyniku; deep: z potomkami (xsl:copy-of), inaczej sam węzeł (xsl:copy).
func (b *builder) copyNode(n *tree.Node, deep bool) error {
	switch n.Kind {
	case tree.Root:
		for _, c := range n.Children {
			if err := b.copyNode(c, true); err != nil {
				return err
			}
		}
	case tree.Element:
		var decls []tree.Binding
		for _, d := range n.InScope() {
			if d.Prefix != "xml" {
				decls = append(decls, d)
			}
		}
		if err := b.startElement(n.Space, n.Local, n.Prefix, decls); err != nil {
			return err
		}
		for _, a := range n.Attrs {
			if err := b.attribute(a.Space, a.Local, a.Prefix, a.Value); err != nil {
				return err
			}
		}
		for _, c := range n.Children {
			if err := b.copyNode(c, true); err != nil {
				return err
			}
		}
		b.endElement()
	case tree.Attribute:
		return b.attribute(n.Space, n.Local, n.Prefix, n.Value)
	case tree.Text:
		return b.text(n.Value)
	case tree.Comment, tree.ProcInst:
		return b.add(&tree.Node{Kind: n.Kind, Local: n.Local, Value: n.Value})
	case tree.Namespace:
		if b.cur.Kind == tree.Element && len(b.cur.Children) == 0 {
			b.cur.Decls = append(b.cur.Decls, tree.Binding{Prefix: n.Local, URI: n.Value})
		}
	}
	return nil
}

// --- funkcje XSLT (12) ---

func xsltFuncs(base string) map[string]*xpath.Func {
	return map[string]*xpath.Func{
		"current": {Min: 0, Max: 0, Fn: func(c *xpath.Context, _ []xpath.Value) (xpath.Value, error) {
			e, ok := c.Env.(*xenv)
			if !ok || e.cur == nil {
				return xpath.NodeSet{}, nil
			}
			return xpath.NodeSet{e.cur}, nil
		}},
		"document": {Min: 1, Max: 2, Fn: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Env.(*xenv)
			if !ok || e.t == nil {
				return xpath.NodeSet{}, nil
			}
			return e.t.document(args, base)
		}},
		"system-property": {Min: 1, Max: 1, Fn: func(_ *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			switch xpath.ToString(args[0]) {
			case "xsl:version":
				return 1.0, nil
			case "xsl:vendor":
				return "goxsltgo", nil
			case "xsl:vendor-url":
				return "https://github.com/polestorm/goxsltgo", nil
			}
			return "", nil
		}},
	}
}

// document ładuje dokumenty przez Resolver (12.1); adresy względne liczy od adresu węzła albo modułu arkusza.
func (t *transform) document(args []xpath.Value, base string) (xpath.Value, error) {
	type ref struct{ uri, base string }
	var refs []ref
	if ns, ok := args[0].(xpath.NodeSet); ok {
		for _, n := range ns {
			b := base
			if n.Doc != nil && n.Doc.URI != "" {
				b = n.Doc.URI
			}
			refs = append(refs, ref{n.StringValue(), b})
		}
	} else {
		refs = append(refs, ref{xpath.ToString(args[0]), base})
	}
	if len(args) == 2 {
		ns, ok := args[1].(xpath.NodeSet)
		if !ok {
			return nil, &Error{Code: CodeXPathNotNodeSet, Message: "the second argument of document() must be a node-set"}
		}
		if len(ns) == 0 {
			return xpath.NodeSet{}, nil
		}
		for i := range refs {
			if ns[0].Doc != nil {
				refs[i].base = ns[0].Doc.URI
			}
		}
	}
	var out []*tree.Node
	for _, r := range refs {
		uri, _, _ := strings.Cut(r.uri, "#")
		abs := resolveURI(r.base, uri)
		d, err := t.load(abs)
		if err != nil {
			return nil, err
		}
		out = append(out, d.Root)
	}
	return xpath.NodeSet(tree.SortUnique(out)), nil
}

func (t *transform) load(uri string) (*tree.Doc, error) {
	if d, ok := t.docs[uri]; ok {
		return d, nil
	}
	if t.s.opts.Resolver == nil {
		return nil, &Error{Code: CodeResolve, Message: "document(): no Resolver to load " + uri}
	}
	src, err := t.s.opts.Resolver(uri)
	if err != nil {
		return nil, &Error{Code: CodeResolve, Message: "document(): cannot load " + uri, Err: err}
	}
	d, err := parseXML(src, uri, t.newSeq())
	if err != nil {
		return nil, err
	}
	t.docs[uri] = d
	return d, nil
}
