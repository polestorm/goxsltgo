package xslt

import (
	"context"
	"errors"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/polestorm/goxmlgo/xmlreader"
	"github.com/polestorm/goxpathgo/xpath"
	"github.com/polestorm/goxsltgo/internal/serialize"
)

// transform to stan jednego przekształcenia.
type transform struct {
	s       *Stylesheet
	ctx     context.Context
	src     *xpath.Document
	params  Params
	docs    map[string]*xpath.Document // document(): ten sam URI daje ten sam dokument (12.1)
	seq     int
	depth   int
	nodes   int
	steps   int
	globals map[qname]xpath.Value
	busy    map[qname]bool
	keys    map[keyRef]keyIndex // indeksy kluczy, budowane przy pierwszym key() w dokumencie
	keyBusy map[keyRef]bool
	ids     map[idKey]string                      // generate-id()
	srcDTD  *xmlreader.Reader                     // czytnik dokumentu głównego, dla unparsed-entity-uri()
	dtds    map[*xpath.Document]*xmlreader.Reader // czytniki dokumentów z document()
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
	node      *xpath.Node
	pos, size int
	vars      *binding
	// rule: bieżąca reguła szablonu dla xsl:apply-imports (5.6); nil w xsl:for-each i poza szablonem
	rule *rule
}

// xenv łączy XPath ze stanem przekształcenia: zmienne i węzeł bieżący dla current().
type xenv struct {
	t    *transform
	vars *binding
	cur  *xpath.Node
	// inKey: wyrażenie z xsl:key, w którym zmienne są zabronione (§12.2)
	inKey bool
}

func (e *xenv) Variable(name xpath.Name) (xpath.Value, bool, error) {
	if e.inKey {
		return nil, false, &Error{Code: CodeStylesheet, Message: "xsl:key match and use may not refer to variables ($" + name.Local + ")"}
	}
	q := qname{name.Space, name.Local}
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
	return e.Evaluate(f.t.ctx, f.node, xpath.EvalOptions{Variables: f.env(), Position: f.pos, Size: f.size})
}

func (s *Stylesheet) transform(ctx context.Context, src *xpath.Document, dtd *xmlreader.Reader, params Params, w io.Writer) error {
	if ctx == nil {
		ctx = context.Background()
	}
	t := &transform{s: s, ctx: ctx, params: params, docs: map[string]*xpath.Document{}, seq: src.Sequence(),
		globals: map[qname]xpath.Value{}, busy: map[qname]bool{},
		keys: map[keyRef]keyIndex{}, keyBusy: map[keyRef]bool{}, ids: map[idKey]string{}}
	t.src, t.srcDTD = src, dtd
	if u := src.URI(); u != "" {
		t.docs[u] = src // document() z adresem dokumentu źródłowego daje ten sam dokument (12.1)
	}
	// zmienne globalne liczymy wszystkie, w kolejności deklaracji (błędy wychodzą zawsze, także nieużywanych)
	for _, g := range s.globalList {
		if _, _, err := t.global(g.decl.name); err != nil {
			return err
		}
	}
	out := t.newBuilder(false)
	root := &frame{t: t, node: src.Root(), pos: 1, size: 1}
	if err := t.apply(root, xpath.NodeSet{src.Root()}, qname{}, nil, out); err != nil {
		return err
	}
	doc, err := out.finish()
	if err != nil {
		return err
	}
	err = serialize.Write(w, doc.Root(), s.output.settings(doc.Root()))
	var ce *serialize.CharError
	if errors.As(err, &ce) {
		return &Error{Code: CodeResultTree, Message: ce.Error()}
	}
	return err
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
		return nil, false, &Error{Code: CodeCircular, URI: g.decl.uri, Line: g.decl.el.Line(), Column: g.decl.el.Column(),
			Message: "global variable $" + q.local + " depends on itself"}
	}
	t.busy[q] = true
	defer delete(t.busy, q)
	var v xpath.Value
	if p, given := t.params[q.local]; given && g.decl.isParam && q.space == "" {
		v = p
	} else {
		f := &frame{t: t, node: t.src.Root(), pos: 1, size: 1}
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
	// fragment drzewa wyniku (11.1): dokument nieprzezroczysty, przekazywany jako zbiór z jego korzeniem
	b := f.t.newBuilder(true)
	if err := execSeq(d.body, f, b); err != nil {
		return nil, err
	}
	doc, err := b.finish()
	if err != nil {
		return nil, err
	}
	return xpath.NodeSet{doc.Root()}, nil
}

// placeErr dopisuje do błędu XPath miejsce w arkuszu.
func placeErr(err error, uri string, el *xpath.Node) error {
	switch e := err.(type) {
	case *Error:
		return e
	case *xpath.Error:
		// błąd XSLT zgłoszony z funkcji (document(), key(), anulowanie) zachowuje swój kod; bez miejsca dostaje
		// miejsce instrukcji
		var inner *Error
		if errors.As(e.Err, &inner) {
			if inner.URI == "" && inner.Line == 0 && el != nil && inner.Code != CodeCanceled {
				placed := *inner
				placed.URI, placed.Line, placed.Column = uri, el.Line(), el.Column()
				return &placed
			}
			return inner
		}
		if e.Code == xpath.CodeCanceled {
			return &Error{Code: CodeCanceled, Message: "the transformation was canceled", Err: e.Err}
		}
		out := &Error{Code: e.Code, URI: uri, Message: "evaluation failed", Err: e}
		if el != nil {
			out.Line, out.Column = el.Line(), el.Column()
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
		fr.rule = r
		if err := t.invoke(r.t, fr, params, out); err != nil {
			return err
		}
	}
	return nil
}

func (t *transform) findRule(n *xpath.Node, mode qname) (*rule, error) {
	return t.findRuleIn(n, mode, nil)
}

// findRuleIn szuka najsilniejszej reguły trybu, która pasuje do węzła; only, gdy nie jest nil, ogranicza
// reguły do modułów o podanych pierwszeństwach.
func (t *transform) findRuleIn(n *xpath.Node, mode qname, only map[int]bool) (*rule, error) {
	env := &xenv{t: t, cur: n}
	for _, r := range t.s.rules[mode] {
		if only != nil && !only[r.prec] {
			continue
		}
		ok, err := r.pat.Matches(t.ctx, n, xpath.EvalOptions{Variables: env})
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
	switch f.node.Kind() {
	case xpath.KindRoot, xpath.KindElement:
		return t.apply(f, f.node.Children(), mode, nil, out)
	case xpath.KindText, xpath.KindAttribute:
		return out.text(f.node.Value())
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
		return &Error{Code: CodeLimitDepth, URI: tp.uri, Line: tp.el.Line(), Column: tp.el.Column(),
			Message: "template calls nested deeper than " + strconv.Itoa(t.s.maxDepth())}
	}
	fr := &frame{t: t, node: f.node, pos: f.pos, size: f.size, rule: f.rule}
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

// textInstr to xsl:text; raw: disable-output-escaping="yes".
type textInstr struct {
	s   string
	raw bool
}

func (in *textInstr) exec(_ *frame, out *builder) error {
	if in.raw {
		return out.rawText(in.s)
	}
	return out.text(in.s)
}

type literalAttr struct {
	space, local, prefix string
	value                avt
}

type literalInstr struct {
	space, local, prefix string
	decls                []xpath.Binding
	sets                 []qname
	attrs                []literalAttr
	body                 []instr
}

func (in *literalInstr) exec(f *frame, out *builder) error {
	if err := out.startElement(in.space, in.local, in.prefix, in.decls); err != nil {
		return err
	}
	// atrybuty ze zbiorów przed atrybutami elementu wynikowego, które je zastępują (7.1.4)
	if err := f.useSets(in.sets, out); err != nil {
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
	return out.endElement()
}

type applyInstr struct {
	sel    *xpath.Expr
	mode   qname
	params []*varDecl
	sort   []*sortKey
}

func (in *applyInstr) exec(f *frame, out *builder) error {
	var nodes xpath.NodeSet
	if in.sel == nil {
		nodes = f.node.Children()
	} else {
		v, err := f.eval(in.sel)
		if err != nil {
			return err
		}
		ns, ok := nodeSet(v)
		if !ok {
			return &Error{Code: CodeXPathNotNodeSet, Message: "xsl:apply-templates select does not give a node-set: " + in.sel.String()}
		}
		nodes = ns
	}
	nodes, err := sortNodes(f, nodes, in.sort)
	if err != nil {
		return err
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
	el     *xpath.Node
	uri    string
}

func (in *callInstr) exec(f *frame, out *builder) error {
	tp := f.t.s.named[in.name]
	if tp == nil {
		return &Error{Code: CodeUnknownTemplate, URI: in.uri, Line: in.el.Line(), Column: in.el.Column(), Message: "no template named " + in.name.String()}
	}
	params, err := f.evalParams(in.params)
	if err != nil {
		return err
	}
	return f.t.invoke(tp, f, params, out)
}

type forEachInstr struct {
	sel  *xpath.Expr
	sort []*sortKey
	body []instr
}

func (in *forEachInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	ns, ok := nodeSet(v)
	if !ok {
		return &Error{Code: CodeXPathNotNodeSet, Message: "xsl:for-each select does not give a node-set: " + in.sel.String()}
	}
	ns, err = sortNodes(f, ns, in.sort)
	if err != nil {
		return err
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

type valueOfInstr struct {
	sel *xpath.Expr
	raw bool
}

func (in *valueOfInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	if in.raw {
		return out.rawText(xpath.ToString(v))
	}
	return out.text(xpath.ToString(v))
}

type copyOfInstr struct{ sel *xpath.Expr }

func (in *copyOfInstr) exec(f *frame, out *builder) error {
	v, err := f.eval(in.sel)
	if err != nil {
		return err
	}
	// fragment drzewa wyniku to zbiór z korzeniem swojego dokumentu: kopiują się jego dzieci (11.3)
	if ns, ok := v.(xpath.NodeSet); ok {
		for _, n := range ns {
			if err := out.copyNode(n); err != nil {
				return err
			}
		}
		return nil
	}
	return out.text(xpath.ToString(v))
}

type varInstr struct{ d *varDecl }

func (in *varInstr) exec(*frame, *builder) error { return nil } // obsługuje execSeq

type attributeInstr struct {
	name, ns avt
	body     []instr
	el       *xpath.Node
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
func (in *attributeInstr) resolveName(f *frame, name, ns avt, el *xpath.Node, isElement bool) (space, local, prefix string, err error) {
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
		return "", "", "", &Error{Code: CodeStylesheet, Line: el.Line(), Column: el.Column(), Message: "invalid name " + strconv.Quote(qn)}
	}
	if ns != nil {
		space, err = ns.eval(f)
		return space, local, prefix, err
	}
	if hasPrefix || isElement {
		u, ok := el.LookupNamespace(prefix)
		if !ok && hasPrefix {
			return "", "", "", &Error{Code: CodeStylesheet, Line: el.Line(), Column: el.Column(), Message: "undeclared namespace prefix " + strconv.Quote(prefix)}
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
	b := f.t.newBuilder(false)
	if err := execSeq(body, f, b); err != nil {
		return "", err
	}
	doc, err := b.finish()
	if err != nil {
		return "", err
	}
	return doc.Root().StringValue(), nil
}

type elementInstr struct {
	name, ns avt
	sets     []qname
	body     []instr
	el       *xpath.Node
}

func (in *elementInstr) exec(f *frame, out *builder) error {
	space, local, prefix, err := (&attributeInstr{}).resolveName(f, in.name, in.ns, in.el, true)
	if err != nil {
		return err
	}
	var decls []xpath.Binding
	if space != "" || prefix == "" {
		decls = []xpath.Binding{{Prefix: prefix, URI: space}}
	}
	if err := out.startElement(space, local, prefix, decls); err != nil {
		return err
	}
	if err := f.useSets(in.sets, out); err != nil {
		return err
	}
	if err := execSeq(in.body, f, out); err != nil {
		return err
	}
	return out.endElement()
}

type copyInstr struct {
	sets []qname
	body []instr
}

func (in *copyInstr) exec(f *frame, out *builder) error {
	n := f.node
	switch n.Kind() {
	case xpath.KindElement:
		var decls []xpath.Binding
		for _, b := range n.InScopeNamespaces() {
			if b.Prefix != "xml" {
				decls = append(decls, b)
			}
		}
		if !hasDefault(decls) {
			decls = append(decls, xpath.Binding{}) // odwiązanie przestrzeni domyślnej, jak w elemencie wynikowym
		}
		if err := out.startElement(n.Space(), n.Local(), n.Prefix(), decls); err != nil {
			return err
		}
		if err := f.useSets(in.sets, out); err != nil {
			return err
		}
		if err := execSeq(in.body, f, out); err != nil {
			return err
		}
		return out.endElement()
	case xpath.KindRoot:
		return execSeq(in.body, f, out)
	}
	return out.copyNode(n)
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
	return out.comment(s)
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
	return out.procInst(name, s)
}

type messageInstr struct {
	body      []instr
	terminate bool
	el        *xpath.Node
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
	return &Error{Code: CodeTerminated, URI: in.uri, Line: in.el.Line(), Column: in.el.Column(), Message: s}
}

// --- drzewo wyniku ---

// nodeSet zwraca zbiór węzłów, po którym wolno chodzić; fragment drzewa wyniku (zbiór z korzeniem dokumentu
// nieprzezroczystego) nim nie jest (11.1).
func nodeSet(v xpath.Value) (xpath.NodeSet, bool) {
	ns, ok := v.(xpath.NodeSet)
	if ok && len(ns) > 0 && ns[0].Document().Opaque() {
		return nil, false
	}
	return ns, ok
}

// builder buduje jedno drzewo wyniku (wynik przekształcenia, fragment albo treść atrybutu) i dolicza jego
// węzły do limitu przekształcenia.
type builder struct {
	t *transform
	b *xpath.Builder
	// lastText: ostatnim dzieckiem bieżącego węzła jest tekst, więc kolejny tekst nie tworzy nowego węzła
	lastText bool
}

func (t *transform) newBuilder(opaque bool) *builder {
	// limity dokumentu nie mają tu działać przed limitem przekształcenia (MaxOutputNodes liczy wszystkie drzewa
	// razem, zagnieżdżenie ogranicza MaxDepth wywołań szablonów)
	return &builder{t: t, b: xpath.NewBuilder(xpath.BuildOptions{Sequence: t.newSeq(), Opaque: opaque,
		MaxNodes: math.MaxInt32, MaxDepth: math.MaxInt32})}
}

// buildErr zamienia błąd budowania drzewa na błąd XSLT.
func buildErr(err error) error {
	if err == nil {
		return nil
	}
	xe, ok := err.(*xpath.Error)
	if !ok {
		return err
	}
	switch xe.Code {
	case xpath.CodeBuild:
		return &Error{Code: CodeResultTree, Message: xe.Message}
	case xpath.CodeLimitNodes:
		return &Error{Code: CodeLimitOutput, Message: xe.Message}
	}
	return &Error{Code: xe.Code, Message: xe.Message}
}

func (b *builder) finish() (*xpath.Document, error) {
	d, err := b.b.Document()
	return d, buildErr(err)
}

func (b *builder) count(n int) error {
	b.t.nodes += n
	if b.t.nodes > b.t.s.maxNodes() {
		return &Error{Code: CodeLimitOutput, Message: "the result has more than " + strconv.Itoa(b.t.s.maxNodes()) + " nodes"}
	}
	return nil
}

func (b *builder) text(s string) error {
	if s == "" {
		return nil
	}
	if !b.lastText {
		if err := b.count(1); err != nil {
			return err
		}
		b.lastText = true
	}
	return buildErr(b.b.Text(s))
}

// rawText dodaje tekst bez escapowania (disable-output-escaping, 16.4): węzeł tekstu między dwoma znacznikami,
// instrukcjami przetwarzania o pustym celu, których arkusz nie może utworzyć. Serializer przełącza na nich
// escapowanie; wartość tekstowa fragmentu drzewa wyniku znaczniki pomija, więc w napisie, atrybucie
// i komentarzu tekst jest zwykły (naprawa, na którą 16.4 pozwala), a xsl:copy-of fragmentu niesie je dalej.
func (b *builder) rawText(s string) error {
	if s == "" {
		return nil
	}
	if err := b.count(1); err != nil {
		return err
	}
	b.lastText = false
	if err := b.b.ProcInst(serialize.RawMarker, ""); err != nil {
		return buildErr(err)
	}
	if err := b.b.Text(s); err != nil {
		return buildErr(err)
	}
	return buildErr(b.b.ProcInst(serialize.RawMarker, ""))
}

func (b *builder) comment(s string) error {
	if err := b.count(1); err != nil {
		return err
	}
	b.lastText = false
	return buildErr(b.b.Comment(s))
}

func (b *builder) procInst(target, data string) error {
	if err := b.count(1); err != nil {
		return err
	}
	b.lastText = false
	return buildErr(b.b.ProcInst(target, data))
}

func (b *builder) startElement(space, local, prefix string, decls []xpath.Binding) error {
	if err := b.count(1); err != nil {
		return err
	}
	b.lastText = false
	return buildErr(b.b.StartElement(space, local, prefix, decls))
}

func (b *builder) endElement() error {
	b.lastText = false
	return buildErr(b.b.EndElement())
}

// attribute dodaje atrybut do bieżącego elementu; atrybut o tej samej nazwie zastępuje poprzedni. Atrybut po
// dzieciach albo poza elementem to błąd (7.1.3; xsltproc też go zgłasza zamiast pomijać).
func (b *builder) attribute(space, local, prefix, value string) error {
	if b.lastText {
		return &Error{Code: CodeResultTree, Message: "attribute " + local + " is added after children of element " + b.b.Current().Local()}
	}
	if err := b.b.Attribute(space, local, prefix, value); err != nil {
		return buildErr(err)
	}
	// zastąpienie nie tworzy węzła, ale liczymy je jak nowy: limit jest przez to najwyżej ostrzejszy
	return b.count(1)
}

// subtreeSize liczy węzły poddrzewa (z atrybutami), do limitu wyniku przed kopiowaniem.
func subtreeSize(n *xpath.Node) int {
	k := 1 + n.NumAttrs()
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == xpath.KindElement {
			k += subtreeSize(c)
		} else {
			k++
		}
	}
	return k
}

// copyNode kopiuje węzeł z potomkami do wyniku (xsl:copy-of; xsl:copy dla węzłów bez dzieci).
func (b *builder) copyNode(n *xpath.Node) error {
	switch n.Kind() {
	case xpath.KindRoot:
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			if err := b.copyNode(c); err != nil {
				return err
			}
		}
	case xpath.KindElement:
		if err := b.count(subtreeSize(n)); err != nil {
			return err
		}
		b.lastText = false
		if !defaultBound(n) && defaultBound(b.b.Current()) {
			return b.copyUndeclared(n)
		}
		return buildErr(b.b.Copy(n))
	case xpath.KindAttribute:
		return b.attribute(n.Space(), n.Local(), n.Prefix(), n.Value())
	case xpath.KindText:
		return b.text(n.Value())
	case xpath.KindComment:
		return b.comment(n.Value())
	case xpath.KindProcInst:
		return b.procInst(n.Local(), n.Value())
	case xpath.KindNamespace:
		// węzeł przestrzeni nazw poza elementem albo po jego dzieciach jest pomijany
		if cur := b.b.Current(); cur.Kind() == xpath.KindElement && cur.NumChildren() == 0 {
			return buildErr(b.b.Namespace(n.Local(), n.Value()))
		}
	}
	return nil
}

// --- funkcje XSLT (12) ---

func xsltFuncs(el *xpath.Node, base string) map[xpath.Name]*xpath.Function {
	return map[xpath.Name]*xpath.Function{
		{Local: "key"}: {MinArgs: 2, MaxArgs: 2, Call: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.t == nil {
				return xpath.NodeSet{}, nil
			}
			return e.t.key(c, el, args)
		}},
		{Local: "format-number"}: {MinArgs: 2, MaxArgs: 3, Call: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.t == nil {
				return "", nil
			}
			return e.t.s.formatNumber(el, args)
		}},
		{Local: "unparsed-entity-uri"}: {MinArgs: 1, MaxArgs: 1, Call: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.t == nil {
				return "", nil
			}
			return e.t.unparsedEntityURI(c.Node(), xpath.ToString(args[0])), nil
		}},
		{Local: "generate-id"}: {MinArgs: 0, MaxArgs: 1, Call: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.t == nil {
				return "", nil
			}
			n := c.Node()
			if len(args) == 1 {
				set, ok := nodeSet(args[0])
				if !ok {
					return nil, &Error{Code: CodeXPathNotNodeSet, Message: "the argument of generate-id() must be a node-set"}
				}
				if len(set) == 0 {
					return "", nil
				}
				n = set[0]
			}
			return e.t.generateID(n), nil
		}},
		{Local: "current"}: {MinArgs: 0, MaxArgs: 0, Call: func(c *xpath.Context, _ []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.cur == nil {
				return xpath.NodeSet{}, nil
			}
			return xpath.NodeSet{e.cur}, nil
		}},
		{Local: "document"}: {MinArgs: 1, MaxArgs: 2, Call: func(c *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			e, ok := c.Variables().(*xenv)
			if !ok || e.t == nil {
				return xpath.NodeSet{}, nil
			}
			return e.t.document(args, base)
		}},
		{Local: "system-property"}: {MinArgs: 1, MaxArgs: 1, Call: func(_ *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			q, ok, err := availableName(el, args[0])
			if err != nil || !ok || q.space != xslNS {
				return "", err
			}
			switch q.local {
			case "version":
				return 1.0, nil
			case "vendor":
				return "goxsltgo", nil
			case "vendor-url":
				return "https://github.com/polestorm/goxsltgo", nil
			}
			return "", nil
		}},
		{Local: "function-available"}: {MinArgs: 1, MaxArgs: 1, Call: func(_ *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			q, ok, err := availableName(el, args[0])
			if err != nil || !ok {
				return false, err
			}
			return q.space == "" && (xpathCore[q.local] || xsltAvailable[q.local]), nil
		}},
		{Local: "element-available"}: {MinArgs: 1, MaxArgs: 1, Call: func(_ *xpath.Context, args []xpath.Value) (xpath.Value, error) {
			q, ok, err := availableName(el, args[0])
			if err != nil || !ok {
				return false, err
			}
			return q.space == xslNS && xsltInstructions[q.local], nil
		}},
	}
}

// document ładuje dokumenty przez Resolver (12.1); adresy względne liczy od adresu węzła albo modułu arkusza.
func (t *transform) document(args []xpath.Value, base string) (xpath.Value, error) {
	type ref struct{ uri, base string }
	var refs []ref
	if ns, ok := nodeSet(args[0]); ok {
		for _, n := range ns {
			b := base
			if u := n.Document().URI(); u != "" {
				b = u
			}
			refs = append(refs, ref{n.StringValue(), b})
		}
	} else {
		refs = append(refs, ref{xpath.ToString(args[0]), base})
	}
	if len(args) == 2 {
		ns, ok := nodeSet(args[1])
		if !ok {
			return nil, &Error{Code: CodeXPathNotNodeSet, Message: "the second argument of document() must be a node-set"}
		}
		if len(ns) == 0 {
			return xpath.NodeSet{}, nil
		}
		for i := range refs {
			refs[i].base = ns[0].Document().URI()
		}
	}
	var out []*xpath.Node
	for _, r := range refs {
		uri, _, _ := strings.Cut(r.uri, "#")
		abs := resolveURI(r.base, uri)
		d, err := t.load(abs)
		if err != nil {
			return nil, err
		}
		out = append(out, d.Root())
	}
	return xpath.SortUnique(out), nil
}

func (t *transform) load(uri string) (*xpath.Document, error) {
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
	d, dtd, err := t.s.readSource(src, uri, t.newSeq())
	if err != nil {
		return nil, err
	}
	t.docs[uri] = d
	if t.dtds == nil {
		t.dtds = map[*xpath.Document]*xmlreader.Reader{}
	}
	t.dtds[d] = dtd
	return d, nil
}

// unparsedEntityURI (12.4): adres encji nieparsowanej z DTD dokumentu węzła kontekstu, rozwinięty względem
// adresu dokumentu; napis pusty, gdy takiej encji nie ma (także dla encji parsowanej, inaczej niż xsltproc,
// ADR 0003).
func (t *transform) unparsedEntityURI(n *xpath.Node, name string) string {
	d := n.Document()
	r := t.dtds[d]
	if d == t.src {
		r = t.srcDTD
	}
	if r == nil {
		return ""
	}
	sys, _, ok := r.UnparsedEntityURI(name)
	if !ok {
		return ""
	}
	return resolveURI(d.URI(), sys)
}

// hasDefault mówi, czy wśród wiązań jest przestrzeń domyślna (także jej odwiązanie).
func hasDefault(decls []xpath.Binding) bool {
	for _, b := range decls {
		if b.Prefix == "" {
			return true
		}
	}
	return false
}

// defaultBound mówi, czy element ma węzeł przestrzeni domyślnej: najbliższa deklaracja prefiksu pustego wśród
// przodków wiąże go z przestrzenią niepustą. Bez alokacji, w przeciwieństwie do InScopeNamespaces.
func defaultBound(n *xpath.Node) bool {
	for e := n; e != nil && e.Kind() == xpath.KindElement; e = e.Parent() {
		decls := e.DeclaredNamespaces()
		for i := len(decls) - 1; i >= 0; i-- {
			if decls[i].Prefix == "" {
				return decls[i].URI != ""
			}
		}
	}
	return false
}

// copyUndeclared kopiuje element bez przestrzeni domyślnej pod element, który ją ma: kopia dostaje odwiązanie
// xmlns="", którego Builder.Copy nie dopisuje (bierze tylko węzły przestrzeni nazw), a dzieci kopiuje Copy.
func (b *builder) copyUndeclared(n *xpath.Node) error {
	var decls []xpath.Binding
	for _, d := range n.InScopeNamespaces() {
		if d.Prefix != "xml" {
			decls = append(decls, d)
		}
	}
	decls = append(decls, xpath.Binding{})
	if err := buildErr(b.b.StartElement(n.Space(), n.Local(), n.Prefix(), decls)); err != nil {
		return err
	}
	for i := range n.NumAttrs() {
		a := n.AttrAt(i)
		if err := buildErr(b.b.Attribute(a.Space(), a.Local(), a.Prefix(), a.Value())); err != nil {
			return err
		}
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if err := buildErr(b.b.Copy(c)); err != nil {
			return err
		}
	}
	return buildErr(b.b.EndElement())
}
