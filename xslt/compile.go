package xslt

import (
	"errors"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/polestorm/goxpathgo/xpath"
)

const xslNS = "http://www.w3.org/1999/XSL/Transform"

// qname to nazwa rozszerzona (przestrzeń nazw i nazwa lokalna).
type qname struct{ space, local string }

func (q qname) String() string {
	if q.space == "" {
		return q.local
	}
	return "{" + q.space + "}" + q.local
}

// Stylesheet is a compiled stylesheet. It is immutable and safe for concurrent use.
type Stylesheet struct {
	opts    Options
	rules   map[qname][]*rule // reguły szablonów według trybu, posortowane od najsilniejszej
	named   map[qname]*template
	globals map[qname]*global
	// globalList: zmienne i parametry globalne w kolejności deklaracji (do obliczenia wszystkich na starcie)
	globalList []*global
	output     outputSpec
	nextSeq    int                  // numer pierwszego drzewa tworzonego w czasie przekształcenia
	keys       map[qname][]*keyDecl // xsl:key według nazwy (§12.2)
	// decimalFormats: xsl:decimal-format według nazwy; format domyślny ma pustą nazwę (§12.3)
	decimalFormats map[qname]decimalFormat
	// spaceRules: xsl:strip-space i xsl:preserve-space (§3.4)
	spaceRules []spaceRule
	// importsOf: dla pierwszeństwa modułu pierwszeństwa modułów, które importuje wprost albo pośrednio
	// (xsl:apply-imports, 5.6)
	importsOf map[int]map[int]bool
	// attrSets: deklaracje xsl:attribute-set według nazwy, od najniższego pierwszeństwa, w kolejności arkusza
	// (7.1.4)
	attrSets map[qname][]*attrSet
}

type module struct {
	uri     string
	doc     *xpath.Document
	root    *xpath.Node
	imports []*module
	// top: elementy najwyższego poziomu (bez xsl:import), z wklejonymi elementami modułów z xsl:include
	top  []topElem
	prec int
}

type topElem struct {
	el  *xpath.Node
	uri string // moduł, z którego element pochodzi (dla document() i komunikatów)
	// simplified: el to element wynikowy, który jest całym modułem (arkusz uproszczony, 2.3)
	simplified bool
}

type template struct {
	name   qname
	named  bool
	mode   qname
	params []*varDecl
	body   []instr
	prec   int
	el     *xpath.Node
	uri    string
}

type rule struct {
	t        *template
	pat      *xpath.Pattern
	prec     int
	priority float64
	order    int
}

type varDecl struct {
	name    qname
	sel     *xpath.Expr
	body    []instr
	isParam bool
	el      *xpath.Node
	uri     string
}

type global struct {
	decl *varDecl
	prec int
}

type compiler struct {
	opts    Options
	funcs   map[funcsKey]map[xpath.Name]*xpath.Function // funcsFor
	seq     int
	loading map[string]bool
	modules map[string]*module // według URI: ten sam moduł importowany dwa razy ma jedno drzewo
	order   int
	sheet   *Stylesheet
	// globalNames: nazwy zmiennych globalnych w kolejności pierwszej deklaracji
	globalNames []qname
	// calls: wszystkie xsl:call-template, sprawdzane po wczytaniu wszystkich szablonów nazwanych
	calls []*callInstr
	// locals: zmienne i parametry lokalne w zasięgu kompilowanej instrukcji (11.5: przesłonięcie to błąd)
	locals []qname
	// aliases: xsl:namespace-alias, przestrzeń z arkusza na przestrzeń w wyniku (7.1.1)
	aliases map[string]string
	// setRefs: użycia zbiorów atrybutów, sprawdzane po wczytaniu wszystkich deklaracji
	setRefs []setRef
}

func compile(src []byte, opts Options) (*Stylesheet, error) {
	c := &compiler{opts: opts, loading: map[string]bool{}, modules: map[string]*module{}}
	c.sheet = &Stylesheet{opts: opts, rules: map[qname][]*rule{}, named: map[qname]*template{}, globals: map[qname]*global{},
		importsOf: map[int]map[int]bool{}, attrSets: map[qname][]*attrSet{}}
	main, err := c.load(opts.BaseURI, src)
	if err != nil {
		return nil, err
	}
	// pierwszeństwo importu (XSLT 2.6.2): moduł importujący ponad importowanymi, późniejszy import ponad
	// wcześniejszym — czyli numeracja w porządku post-order drzewa importów
	var ordered []*module
	prec := 0
	var visit func(m *module)
	done := map[*module]bool{}
	visit = func(m *module) {
		for _, im := range m.imports {
			visit(im)
		}
		prec++
		if !done[m] {
			m.prec = prec
			done[m] = true
			ordered = append(ordered, m)
		}
	}
	visit(main)
	for _, m := range ordered {
		set := map[int]bool{}
		var walk func(m *module)
		walk = func(m *module) {
			for _, im := range m.imports {
				set[im.prec] = true
				walk(im)
			}
		}
		walk(m)
		c.sheet.importsOf[m.prec] = set
	}
	// aliasy przestrzeni nazw działają na elementy wynikowe we wszystkich modułach, więc zbieramy je przed
	// kompilacją szablonów; późniejszy moduł (wyższe pierwszeństwo) nadpisuje wcześniejszy
	for _, m := range ordered {
		if err := c.aliasDecls(m); err != nil {
			return nil, err
		}
	}
	for _, m := range ordered {
		if err := c.declarations(m); err != nil {
			return nil, err
		}
	}
	if err := c.checkAttrSets(); err != nil {
		return nil, err
	}
	for _, in := range c.calls {
		if c.sheet.named[in.name] == nil {
			return nil, c.errAt(CodeUnknownTemplate, in.uri, in.el, "no template named "+in.name.String())
		}
	}
	for mode, rs := range c.sheet.rules {
		sort.SliceStable(rs, func(i, j int) bool {
			a, b := rs[i], rs[j]
			if a.prec != b.prec {
				return a.prec > b.prec
			}
			if a.priority != b.priority {
				return a.priority > b.priority
			}
			return a.order > b.order // przy konflikcie wygrywa ostatni w arkuszu (5.5)
		})
		c.sheet.rules[mode] = rs
	}
	for _, n := range c.globalNames {
		c.sheet.globalList = append(c.sheet.globalList, c.sheet.globals[n])
	}
	c.sheet.nextSeq = c.seq + 1
	return c.sheet, nil
}

func resolveURI(base, ref string) string {
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	if r.IsAbs() || base == "" {
		return ref
	}
	b, err := url.Parse(base)
	if err != nil {
		return ref
	}
	return b.ResolveReference(r).String()
}

func (c *compiler) fetch(uri string, el *xpath.Node, from string) ([]byte, error) {
	if c.opts.Resolver == nil {
		return nil, &Error{Code: CodeResolve, URI: from, Line: el.Line(), Column: el.Column(), Message: "no Resolver to load " + uri}
	}
	b, err := c.opts.Resolver(uri)
	if err != nil {
		return nil, &Error{Code: CodeResolve, URI: from, Line: el.Line(), Column: el.Column(), Message: "cannot load " + uri, Err: err}
	}
	return b, nil
}

// load czyta moduł arkusza i (rekurencyjnie) moduły, które importuje albo dołącza.
func (c *compiler) load(uri string, src []byte) (*module, error) {
	if m, ok := c.modules[uri]; ok && uri != "" {
		return m, nil
	}
	if c.loading[uri] {
		return nil, &Error{Code: CodeCircular, URI: uri, Message: "the module imports or includes itself"}
	}
	c.loading[uri] = true
	defer delete(c.loading, uri)
	c.seq++
	doc, err := parseXML(src, uri, c.seq)
	if err != nil {
		var e *Error
		if errors.As(err, &e) && e.URI == "" {
			e.URI = uri
		}
		return nil, err
	}
	root := documentElement(doc)
	if root != nil && root.Space() != xslNS {
		if _, simplified := root.Attr(xslNS, "version"); simplified {
			// arkusz uproszczony (2.3): element wynikowy z xsl:version to szablon dla korzenia
			m := &module{uri: uri, doc: doc, root: root, top: []topElem{{el: root, uri: uri, simplified: true}}}
			if uri != "" {
				c.modules[uri] = m
			}
			return m, nil
		}
	}
	if root == nil || root.Space() != xslNS || (root.Local() != "stylesheet" && root.Local() != "transform") {
		return nil, c.errAt(CodeStylesheet, uri, root, "the root element is not xsl:stylesheet or xsl:transform")
	}
	if _, ok := root.Attr("", "version"); !ok {
		return nil, c.errAt(CodeStylesheet, uri, root, "xsl:stylesheet has no version attribute")
	}
	m := &module{uri: uri, doc: doc, root: root}
	importsAllowed := true
	for _, el := range elementChildren(root) {
		if el.Space() == xslNS && el.Local() == "import" {
			if !importsAllowed {
				return nil, c.errAt(CodeStylesheet, uri, el, "xsl:import must come before other top-level elements")
			}
			im, err := c.loadRef(m.uri, el)
			if err != nil {
				return nil, err
			}
			m.imports = append(m.imports, im)
			continue
		}
		importsAllowed = false
		if el.Space() == xslNS && el.Local() == "include" {
			inc, err := c.loadRef(m.uri, el)
			if err != nil {
				return nil, err
			}
			// moduł dołączony: jego importy stają się importami dołączającego, a deklaracje wchodzą w miejsce
			// xsl:include (XSLT 2.6.1)
			m.imports = append(m.imports, inc.imports...)
			m.top = append(m.top, inc.top...)
			continue
		}
		m.top = append(m.top, topElem{el: el, uri: uri})
	}
	if uri != "" {
		c.modules[uri] = m
	}
	return m, nil
}

func (c *compiler) loadRef(base string, el *xpath.Node) (*module, error) {
	href, ok := el.Attr("", "href")
	if !ok {
		return nil, c.errAt(CodeStylesheet, base, el, "xsl:"+el.Local()+" has no href attribute")
	}
	abs := resolveURI(base, href)
	if m, ok := c.modules[abs]; ok {
		return m, nil
	}
	if c.loading[abs] {
		return nil, c.errAt(CodeCircular, base, el, abs+" imports or includes itself")
	}
	src, err := c.fetch(abs, el, base)
	if err != nil {
		return nil, err
	}
	return c.load(abs, src)
}

func documentElement(d *xpath.Document) *xpath.Node {
	for ch := d.Root().FirstChild(); ch != nil; ch = ch.NextSibling() {
		if ch.Kind() == xpath.KindElement {
			return ch
		}
	}
	return nil
}

func elementChildren(n *xpath.Node) []*xpath.Node {
	var out []*xpath.Node
	for ch := n.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if ch.Kind() == xpath.KindElement {
			out = append(out, ch)
		}
	}
	return out
}

func (c *compiler) errAt(code, uri string, el *xpath.Node, msg string) *Error {
	e := &Error{Code: code, URI: uri, Message: msg}
	if el != nil {
		e.Line, e.Column = el.Line(), el.Column()
	}
	return e
}

// declarations kompiluje elementy najwyższego poziomu modułu.
func (c *compiler) declarations(m *module) error {
	for _, te := range m.top {
		el, uri := te.el, te.uri
		if te.simplified {
			if err := c.simplifiedTemplate(m, el, uri); err != nil {
				return err
			}
			continue
		}
		if el.Space() != xslNS {
			continue // elementy najwyższego poziomu spoza XSLT są dozwolone i pomijane (2.2)
		}
		switch el.Local() {
		case "template":
			if err := c.templateDecl(m, el, uri); err != nil {
				return err
			}
		case "variable", "param":
			d, err := c.varDecl(el, uri)
			if err != nil {
				return err
			}
			if g, ok := c.sheet.globals[d.name]; ok {
				if g.prec == m.prec {
					return c.errAt(CodeStylesheet, uri, el, "global variable $"+d.name.local+" is declared twice")
				}
				if g.prec > m.prec {
					continue
				}
			} else {
				c.globalNames = append(c.globalNames, d.name)
			}
			c.sheet.globals[d.name] = &global{decl: d, prec: m.prec}
		case "output":
			if err := c.sheet.output.merge(el, m.prec); err != nil {
				return withPlace(err, uri, el)
			}
		case "strip-space", "preserve-space":
			if err := c.spaceDecl(el, uri, m.prec); err != nil {
				return err
			}
		case "key":
			if err := c.keyDecl(el, uri); err != nil {
				return err
			}
		case "decimal-format":
			if err := c.decimalFormatDecl(el, uri); err != nil {
				return err
			}
		case "attribute-set":
			if err := c.attrSetDecl(el, uri); err != nil {
				return err
			}
		case "namespace-alias":
			// zebrane wcześniej przez aliasDecls
		case "import":
			return c.errAt(CodeStylesheet, uri, el, "xsl:import must come before other top-level elements")
		default:
			if forwards(el) {
				continue // element XSLT, którego 1.0 nie dopuszcza na najwyższym poziomie, w trybie zgodności w przód (2.5)
			}
			return c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" is not allowed at the top level")
		}
	}
	return nil
}

func withPlace(err error, uri string, el *xpath.Node) error {
	var e *Error
	if errors.As(err, &e) {
		if e.URI == "" {
			e.URI = uri
		}
		if e.Line == 0 && el != nil {
			e.Line, e.Column = el.Line(), el.Column()
		}
	}
	return err
}

// expandQName rozwija QName z atrybutu (nazwa szablonu, trybu, zmiennej) w zasięgu przestrzeni nazw elementu;
// nazwa bez prefiksu nie ma przestrzeni.
func (c *compiler) expandQName(el *xpath.Node, uri, s string) (qname, error) {
	s = strings.TrimSpace(s)
	prefix, local, ok := strings.Cut(s, ":")
	if !ok {
		return qname{local: s}, nil
	}
	ns, found := el.LookupNamespace(prefix)
	if !found {
		return qname{}, c.errAt(CodeStylesheet, uri, el, "undeclared namespace prefix "+strconv.Quote(prefix))
	}
	return qname{ns, local}, nil
}

func (c *compiler) templateDecl(m *module, el *xpath.Node, uri string) error {
	t := &template{prec: m.prec, el: el, uri: uri}
	if n, ok := el.Attr("", "name"); ok {
		q, err := c.expandQName(el, uri, n)
		if err != nil {
			return err
		}
		t.name, t.named = q, true
	}
	if md, ok := el.Attr("", "mode"); ok {
		q, err := c.expandQName(el, uri, md)
		if err != nil {
			return err
		}
		t.mode = q
	}
	match, hasMatch := el.Attr("", "match")
	if !hasMatch && !t.named {
		return c.errAt(CodeStylesheet, uri, el, "xsl:template needs a match or a name attribute")
	}
	params, body, err := c.templateBody(el, uri)
	if err != nil {
		return err
	}
	t.params, t.body = params, body
	if t.named {
		if old, ok := c.sheet.named[t.name]; ok && old.prec == t.prec {
			return c.errAt(CodeStylesheet, uri, el, "named template "+t.name.String()+" is declared twice")
		}
		// moduły przechodzimy od najniższego pierwszeństwa, więc późniejszy wygrywa
		c.sheet.named[t.name] = t
	}
	if hasMatch {
		if hasVariableRef(match) {
			return c.errAt(CodeStylesheet, uri, el, "the match pattern of xsl:template refers to a variable")
		}
		alts, err := c.pattern(match, el, uri, "xsl:template")
		if err != nil {
			return err
		}
		explicit, hasPriority := 0.0, false
		if p, ok := el.Attr("", "priority"); ok {
			f := xpath.StringToNumber(p)
			if f != f {
				return c.errAt(CodeStylesheet, uri, el, "priority is not a number: "+strconv.Quote(p))
			}
			explicit, hasPriority = f, true
		}
		for _, a := range alts {
			pr := a.DefaultPriority()
			if hasPriority {
				pr = explicit
			}
			c.order++
			c.sheet.rules[t.mode] = append(c.sheet.rules[t.mode], &rule{t: t, pat: a, prec: t.prec, priority: pr, order: c.order})
		}
	}
	return nil
}

// simplifiedTemplate tworzy szablon arkusza uproszczonego: match="/" z elementem wynikowym jako treścią (2.3).
func (c *compiler) simplifiedTemplate(m *module, el *xpath.Node, uri string) error {
	t := &template{prec: m.prec, el: el, uri: uri}
	c.locals = c.locals[:0]
	body, err := c.sequence([]*xpath.Node{el}, uri)
	if err != nil {
		return err
	}
	t.body = body
	alts, err := xpath.CompilePattern("/", c.static(el, uri))
	if err != nil {
		return c.xpathErr(err, uri, el)
	}
	for _, a := range alts {
		c.order++
		c.sheet.rules[t.mode] = append(c.sheet.rules[t.mode], &rule{t: t, pat: a, prec: t.prec, priority: a.DefaultPriority(), order: c.order})
	}
	return nil
}

// templateBody dzieli treść szablonu na xsl:param (na początku) i resztę.
func (c *compiler) templateBody(el *xpath.Node, uri string) ([]*varDecl, []instr, error) {
	var params []*varDecl
	c.locals = c.locals[:0]
	defer func() { c.locals = c.locals[:0] }()
	kids := c.significantChildren(el)
	i := 0
	for ; i < len(kids); i++ {
		k := kids[i]
		if k.Kind() != xpath.KindElement || k.Space() != xslNS || k.Local() != "param" {
			break
		}
		d, err := c.varDecl(k, uri)
		if err != nil {
			return nil, nil, err
		}
		if err := c.bindLocal(d); err != nil {
			return nil, nil, err
		}
		params = append(params, d)
	}
	body, err := c.sequence(kids[i:], uri)
	if err != nil {
		return nil, nil, err
	}
	return params, body, nil
}

func (c *compiler) varDecl(el *xpath.Node, uri string) (*varDecl, error) {
	n, ok := el.Attr("", "name")
	if !ok {
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" has no name attribute")
	}
	q, err := c.expandQName(el, uri, n)
	if err != nil {
		return nil, err
	}
	d := &varDecl{name: q, isParam: el.Local() == "param" || el.Local() == "with-param", el: el, uri: uri}
	if sel, ok := el.Attr("", "select"); ok {
		if len(c.significantChildren(el)) > 0 {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" has both a select attribute and content")
		}
		d.sel, err = c.expr(sel, el, uri)
		if err != nil {
			return nil, err
		}
		return d, nil
	}
	d.body, err = c.sequence(c.significantChildren(el), uri)
	if err != nil {
		return nil, err
	}
	if d.body == nil {
		d.body = []instr{} // pusta treść: pusty napis (11.2), a nie fragment
	}
	return d, nil
}

// significantChildren pomija w arkuszu węzły tekstowe z samych białych znaków, z wyjątkiem wnętrza xsl:text
// i miejsc z xml:space="preserve" (XSLT 3), oraz komentarze i instrukcje przetwarzania.
func (c *compiler) significantChildren(el *xpath.Node) []*xpath.Node {
	var out []*xpath.Node
	for ch := el.FirstChild(); ch != nil; ch = ch.NextSibling() {
		switch ch.Kind() {
		case xpath.KindElement:
			out = append(out, ch)
		case xpath.KindText:
			if strings.Trim(ch.Value(), " \t\r\n") != "" || preserveSpace(el) {
				out = append(out, ch)
			}
		}
	}
	return out
}

func preserveSpace(el *xpath.Node) bool {
	if el.Space() == xslNS && el.Local() == "text" {
		return true
	}
	for e := el; e != nil; e = e.Parent() {
		if v, ok := e.Attr(xpath.NamespaceXML, "space"); ok {
			return v == "preserve"
		}
	}
	return false
}

// hasVariableRef mówi, czy wyrażenie albo wzorzec odwołuje się do zmiennej: znak $ poza literałem napisowym
// (w XPath 1.0 nie ma go gdzie indziej). Zmienne są zabronione we wzorcach xsl:template (5.3) i xsl:key (12.2).
func hasVariableRef(src string) bool {
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '\'', '"':
			j := strings.IndexByte(src[i+1:], src[i])
			if j < 0 {
				return false // literał bez końca: błąd składni zgłosi kompilacja wzorca
			}
			i += j + 1
		case '$':
			return true
		}
	}
	return false
}

// pattern kompiluje wzorzec. current() we wzorcu to błąd (12.4), w każdym trybie: tryb zgodności w przód (2.5)
// odkłada tylko błędy składni wyrażeń 1.0, a to nie jest błąd składni.
func (c *compiler) pattern(src string, el *xpath.Node, uri, owner string) ([]*xpath.Pattern, error) {
	if callsCurrent(src) {
		return nil, c.errAt(CodeStylesheet, uri, el, "a pattern of "+owner+" calls current()")
	}
	alts, err := xpath.CompilePattern(src, c.static(el, uri))
	if err != nil {
		return nil, c.xpathErr(err, uri, el)
	}
	return alts, nil
}

// callsCurrent mówi, czy wyrażenie wywołuje funkcję current() bez prefiksu: nazwa current poza literałem
// napisowym, przed nią nic, co należy do nazwy, a po niej (po białych znakach) nawias.
func callsCurrent(src string) bool {
	const name = "current"
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '\'', '"':
			j := strings.IndexByte(src[i+1:], src[i])
			if j < 0 {
				return false
			}
			i += j + 1
			continue
		}
		if !strings.HasPrefix(src[i:], name) || i > 0 && isQNameByte(src[i-1]) {
			continue
		}
		rest := strings.TrimLeft(src[i+len(name):], " \t\r\n")
		if strings.HasPrefix(rest, "(") {
			return true
		}
	}
	return false
}

// isQNameByte: znak, który może stać w nazwie przed jej końcem (także dwukropek prefiksu i $ zmiennej).
func isQNameByte(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '_' || b == '.' ||
		b == ':' || b == '$' || b >= 0x80
}
