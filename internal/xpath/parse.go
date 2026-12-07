package xpath

import (
	"strconv"
	"strings"
)

// Static to kontekst kompilacji wyrażenia: przestrzenie nazw prefiksów i dostępne funkcje (XPath 1.0, 1).
type Static struct {
	// Namespace zwraca URI prefiksu (bez przestrzeni domyślnej: nazwa bez prefiksu nie ma przestrzeni).
	Namespace func(prefix string) (string, bool)
	// Funcs: funkcje dodatkowe (XSLT) po nazwie rozszerzonej "{uri}local" albo "local"; mają pierwszeństwo przed
	// biblioteką rdzenia tylko wtedy, gdy rdzeń nie zna nazwy.
	Funcs map[string]*Func
}

// Expr to skompilowane wyrażenie.
type Expr struct {
	src  string
	root node
}

// String zwraca tekst źródłowy wyrażenia.
func (e *Expr) String() string { return e.src }

type parser struct {
	src  string
	toks []token
	i    int
	st   *Static
}

// Compile kompiluje wyrażenie XPath 1.0.
func Compile(src string, st *Static) (*Expr, error) {
	n, err := parseExpr(src, st)
	if err != nil {
		return nil, err
	}
	return &Expr{src: src, root: n}, nil
}

func parseExpr(src string, st *Static) (node, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	if st == nil {
		st = &Static{}
	}
	p := &parser{src: src, toks: toks, st: st}
	n, err := p.orExpr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind != tEOF {
		return nil, p.errHere("unexpected " + describe(p.peek()))
	}
	return n, nil
}

func describe(t token) string {
	if t.kind == tEOF {
		return "end of expression"
	}
	if t.kind == tLiteral {
		return "literal " + strconv.Quote(t.text)
	}
	return strconv.Quote(t.text)
}

func (p *parser) peek() token { return p.toks[p.i] }
func (p *parser) next() token {
	t := p.toks[p.i]
	if t.kind != tEOF {
		p.i++
	}
	return t
}
func (p *parser) isOp(op string) bool {
	t := p.peek()
	return t.kind == tOperator && t.text == op
}
func (p *parser) errHere(msg string) error { return syntaxErr(p.src, p.peek().pos, msg) }

func (p *parser) expect(k tokKind, what string) error {
	if p.peek().kind != k {
		return p.errHere(what + " expected, found " + describe(p.peek()))
	}
	p.next()
	return nil
}

func (p *parser) binary(sub func() (node, error), ops ...string) (node, error) {
	l, err := sub()
	if err != nil {
		return nil, err
	}
	for {
		t := p.peek()
		matched := ""
		if t.kind == tOperator {
			for _, op := range ops {
				if t.text == op {
					matched = op
				}
			}
		}
		if matched == "" {
			return l, nil
		}
		p.next()
		r, err := sub()
		if err != nil {
			return nil, err
		}
		l = &binaryNode{op: matched, l: l, r: r}
	}
}

func (p *parser) orExpr() (node, error)  { return p.binary(p.andExpr, "or") }
func (p *parser) andExpr() (node, error) { return p.binary(p.eqExpr, "and") }
func (p *parser) eqExpr() (node, error)  { return p.binary(p.relExpr, "=", "!=") }
func (p *parser) relExpr() (node, error) { return p.binary(p.addExpr, "<", ">", "<=", ">=") }
func (p *parser) addExpr() (node, error) { return p.binary(p.mulExpr, "+", "-") }
func (p *parser) mulExpr() (node, error) { return p.binary(p.unaryExpr, "*", "div", "mod") }

func (p *parser) unaryExpr() (node, error) {
	if p.isOp("-") {
		p.next()
		e, err := p.unaryExpr()
		if err != nil {
			return nil, err
		}
		return &negNode{e: e}, nil
	}
	return p.unionExpr()
}

func (p *parser) unionExpr() (node, error) {
	l, err := p.pathExpr()
	if err != nil {
		return nil, err
	}
	for p.isOp("|") {
		p.next()
		r, err := p.pathExpr()
		if err != nil {
			return nil, err
		}
		l = &unionNode{l: l, r: r}
	}
	return l, nil
}

func (p *parser) pathExpr() (node, error) {
	switch p.peek().kind {
	case tVarRef, tLParen, tLiteral, tNumber, tFuncName:
		f, err := p.filterExpr()
		if err != nil {
			return nil, err
		}
		if p.isOp("/") || p.isOp("//") {
			path := &pathNode{start: startFilter, filter: f}
			if err := p.relativePath(path); err != nil {
				return nil, err
			}
			return path, nil
		}
		return f, nil
	}
	return p.locationPath()
}

func (p *parser) filterExpr() (node, error) {
	prim, err := p.primary()
	if err != nil {
		return nil, err
	}
	var preds []node
	for p.peek().kind == tLBracket {
		pr, err := p.predicate()
		if err != nil {
			return nil, err
		}
		preds = append(preds, pr)
	}
	if len(preds) == 0 {
		return prim, nil
	}
	return &filterNode{e: prim, preds: preds}, nil
}

func (p *parser) primary() (node, error) {
	t := p.next()
	switch t.kind {
	case tVarRef:
		space, local, err := p.resolveQName(t.text, t.pos)
		if err != nil {
			return nil, err
		}
		return &varNode{space: space, local: local, name: t.text}, nil
	case tLParen:
		e, err := p.orExpr()
		if err != nil {
			return nil, err
		}
		if err := p.expect(tRParen, "')'"); err != nil {
			return nil, err
		}
		return e, nil
	case tLiteral:
		return &literalNode{v: t.text}, nil
	case tNumber:
		f, _ := strconv.ParseFloat(t.text, 64)
		return &numberNode{v: f}, nil
	case tFuncName:
		return p.funcCall(t)
	}
	return nil, syntaxErr(p.src, t.pos, "expression expected, found "+describe(t))
}

func (p *parser) funcCall(t token) (node, error) {
	if err := p.expect(tLParen, "'('"); err != nil {
		return nil, err
	}
	var args []node
	if p.peek().kind != tRParen {
		for {
			a, err := p.orExpr()
			if err != nil {
				return nil, err
			}
			args = append(args, a)
			if p.peek().kind != tComma {
				break
			}
			p.next()
		}
	}
	if err := p.expect(tRParen, "')' or ','"); err != nil {
		return nil, err
	}
	key := t.text
	if strings.Contains(t.text, ":") {
		space, local, err := p.resolveQName(t.text, t.pos)
		if err != nil {
			return nil, err
		}
		key = "{" + space + "}" + local
	}
	f := coreFuncs[key]
	if f == nil && p.st.Funcs != nil {
		f = p.st.Funcs[key]
	}
	if f == nil {
		return nil, &Error{Code: CodeUnknownFunction, Expr: p.src, Offset: t.pos, Message: "unknown function " + t.text + "()"}
	}
	if len(args) < f.Min || (f.Max >= 0 && len(args) > f.Max) {
		return nil, &Error{Code: CodeArity, Expr: p.src, Offset: t.pos,
			Message: t.text + "() takes " + arity(f) + " arguments, got " + strconv.Itoa(len(args))}
	}
	return &callNode{name: t.text, f: f, args: args}, nil
}

func arity(f *Func) string {
	switch {
	case f.Max < 0:
		return "at least " + strconv.Itoa(f.Min)
	case f.Min == f.Max:
		return strconv.Itoa(f.Min)
	}
	return strconv.Itoa(f.Min) + " to " + strconv.Itoa(f.Max)
}

func (p *parser) resolveQName(qn string, pos int) (space, local string, err error) {
	prefix, loc, ok := strings.Cut(qn, ":")
	if !ok {
		return "", qn, nil
	}
	if p.st.Namespace != nil {
		if uri, ok := p.st.Namespace(prefix); ok {
			return uri, loc, nil
		}
	}
	if prefix == "xml" {
		return "http://www.w3.org/XML/1998/namespace", loc, nil
	}
	return "", "", &Error{Code: CodeUnknownPrefix, Expr: p.src, Offset: pos, Message: "undeclared namespace prefix " + strconv.Quote(prefix)}
}

func (p *parser) predicate() (node, error) {
	p.next() // [
	e, err := p.orExpr()
	if err != nil {
		return nil, err
	}
	if err := p.expect(tRBracket, "']'"); err != nil {
		return nil, err
	}
	return e, nil
}

func (p *parser) locationPath() (node, error) {
	path := &pathNode{start: startContext}
	if p.isOp("/") {
		p.next()
		path.start = startRoot
		// samo "/" albo "/" z dalszą ścieżką
		switch p.peek().kind {
		case tNameTest, tNodeType, tAxisName, tAt, tDot, tDotDot:
		default:
			return path, nil
		}
		if err := p.steps(path); err != nil {
			return nil, err
		}
		return path, nil
	}
	if p.isOp("//") {
		p.next()
		path.start = startRoot
		path.steps = append(path.steps, descendantOrSelfStep())
	}
	if err := p.steps(path); err != nil {
		return nil, err
	}
	return path, nil
}

// relativePath czyta "/" albo "//" i ścieżkę względną po wyrażeniu filtrującym.
func (p *parser) relativePath(path *pathNode) error {
	if p.isOp("//") {
		path.steps = append(path.steps, descendantOrSelfStep())
	}
	p.next()
	return p.steps(path)
}

func descendantOrSelfStep() *step {
	return &step{axis: axisDescendantOrSelf, test: nodeTest{kind: testNode}}
}

func (p *parser) steps(path *pathNode) error {
	for {
		s, err := p.step()
		if err != nil {
			return err
		}
		path.steps = append(path.steps, s)
		switch {
		case p.isOp("/"):
			p.next()
		case p.isOp("//"):
			p.next()
			path.steps = append(path.steps, descendantOrSelfStep())
		default:
			return nil
		}
	}
}

func (p *parser) step() (*step, error) {
	t := p.peek()
	switch t.kind {
	case tDot:
		p.next()
		return &step{axis: axisSelf, test: nodeTest{kind: testNode}}, nil
	case tDotDot:
		p.next()
		return &step{axis: axisParent, test: nodeTest{kind: testNode}}, nil
	}
	s := &step{axis: axisChild}
	switch t.kind {
	case tAt:
		p.next()
		s.axis = axisAttribute
	case tAxisName:
		p.next()
		s.axis = axisByName[t.text]
		if s.axis == 0 {
			return nil, syntaxErr(p.src, t.pos, "unknown axis "+t.text)
		}
		if err := p.expect(tColonColon, "'::'"); err != nil {
			return nil, err
		}
	}
	if err := p.nodeTest(s); err != nil {
		return nil, err
	}
	for p.peek().kind == tLBracket {
		pr, err := p.predicate()
		if err != nil {
			return nil, err
		}
		s.preds = append(s.preds, pr)
	}
	return s, nil
}

func (p *parser) nodeTest(s *step) error {
	t := p.next()
	switch t.kind {
	case tNameTest:
		switch {
		case t.text == "*":
			s.test = nodeTest{kind: testAny}
		case strings.HasSuffix(t.text, ":*"):
			space, _, err := p.resolveQName(strings.TrimSuffix(t.text, "*")+"x", t.pos)
			if err != nil {
				return err
			}
			s.test = nodeTest{kind: testNamespace, space: space}
		default:
			space, local, err := p.resolveQName(t.text, t.pos)
			if err != nil {
				return err
			}
			s.test = nodeTest{kind: testName, space: space, local: local}
		}
		return nil
	case tNodeType:
		if err := p.expect(tLParen, "'('"); err != nil {
			return err
		}
		switch t.text {
		case "node":
			s.test = nodeTest{kind: testNode}
		case "text":
			s.test = nodeTest{kind: testText}
		case "comment":
			s.test = nodeTest{kind: testComment}
		case "processing-instruction":
			s.test = nodeTest{kind: testPI}
			if p.peek().kind == tLiteral {
				s.test.local = p.next().text
				s.test.hasTarget = true
			}
		}
		return p.expect(tRParen, "')'")
	}
	return syntaxErr(p.src, t.pos, "node test expected, found "+describe(t))
}
