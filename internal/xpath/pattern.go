package xpath

import (
	"github.com/polestorm/goxsltgo/internal/tree"
)

// Pattern to jedna alternatywa wzorca XSLT 1.0 (rozdz. 5.2); wzorzec z | daje kilka alternatyw, każda z własnym
// priorytetem domyślnym (5.5).
type Pattern struct {
	src string
	// root: wzorzec "/" albo ścieżka zaczynająca się od "/"
	root bool
	// anchor: id() albo key() na początku ścieżki (IdKeyPattern)
	anchor node
	// steps: kroki ścieżki od lewej; sep[i] == true, gdy przed krokiem i stoi // (w steps[0]: po anchor albo "/")
	steps []*step
	sep   []bool
	// positional[i][j]: czy predykat j kroku i zależy od pozycji (wtedy liczy się go na zbiorze rodzeństwa)
	positional [][]bool
	// Priority to priorytet domyślny alternatywy.
	Priority float64
}

// String zwraca tekst całego wzorca, z którego pochodzi alternatywa.
func (p *Pattern) String() string { return p.src }

// CompilePattern kompiluje wzorzec do listy alternatyw.
func CompilePattern(src string, st *Static) ([]*Pattern, error) {
	n, err := parseExpr(src, st)
	if err != nil {
		return nil, err
	}
	var alts []node
	var split func(node)
	split = func(x node) {
		if u, ok := x.(*unionNode); ok {
			split(u.l)
			split(u.r)
			return
		}
		alts = append(alts, x)
	}
	split(n)
	var out []*Pattern
	for _, a := range alts {
		p, err := toPattern(src, a)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// checkAnchor sprawdza IdKeyPattern: id(Literal) albo key(Literal, Literal).
func checkAnchor(src string, call *callNode) error {
	if call.name != "id" && call.name != "key" {
		return patternErr(src, "a pattern may start only with id() or key()")
	}
	for _, a := range call.args {
		if _, lit := a.(*literalNode); !lit {
			return patternErr(src, "id() and key() in a pattern take literal arguments")
		}
	}
	return nil
}

func patternErr(src, msg string) error {
	return &Error{Code: CodePattern, Expr: src, Offset: -1, Message: msg}
}

func toPattern(src string, n node) (*Pattern, error) {
	p := &Pattern{src: src}
	var steps []*step
	switch x := n.(type) {
	case *pathNode:
		switch x.start {
		case startRoot:
			p.root = true
		case startFilter:
			call, ok := x.filter.(*callNode)
			if !ok {
				return nil, patternErr(src, "a pattern may start only with id() or key()")
			}
			if err := checkAnchor(src, call); err != nil {
				return nil, err
			}
			p.anchor = call
		}
		steps = x.steps
	case *callNode:
		if err := checkAnchor(src, x); err != nil {
			return nil, err
		}
		p.anchor = x
	default:
		return nil, patternErr(src, "not a pattern")
	}
	// // zapisany jako krok descendant-or-self::node() zamieniamy na znacznik przy następnym kroku
	pendingDesc := false
	for i, s := range steps {
		isDesc := s.axis == axisDescendantOrSelf && s.test.kind == testNode && len(s.preds) == 0
		if isDesc && i+1 < len(steps) {
			pendingDesc = true
			continue
		}
		if s.axis != axisChild && s.axis != axisAttribute {
			return nil, patternErr(src, "a pattern may use only the child and attribute axes")
		}
		p.steps = append(p.steps, s)
		p.sep = append(p.sep, pendingDesc)
		pendingDesc = false
		pos := make([]bool, len(s.preds))
		for j, pr := range s.preds {
			pos[j] = isPositional(pr)
		}
		p.positional = append(p.positional, pos)
	}
	p.Priority = defaultPriority(p)
	return p, nil
}

// defaultPriority według XSLT 1.0, 5.5.
func defaultPriority(p *Pattern) float64 {
	if p.root || p.anchor != nil || len(p.steps) != 1 || p.sep[0] || len(p.steps[0].preds) > 0 {
		return 0.5
	}
	switch t := p.steps[0].test; t.kind {
	case testName:
		return 0
	case testPI:
		if t.hasTarget {
			return 0
		}
		return -0.5
	case testNamespace:
		return -0.25
	}
	return -0.5
}

// isPositional mówi, czy wynik predykatu może zależeć od pozycji węzła: wynik liczbowy (porównywany z pozycją)
// albo użycie position()/last() poza zagnieżdżonymi predykatami.
func isPositional(n node) bool {
	switch x := n.(type) {
	case *numberNode, *negNode, *varNode:
		return true
	case *literalNode, *pathNode, *unionNode, *filterNode:
		return false
	case *binaryNode:
		switch x.op {
		case "+", "-", "*", "div", "mod":
			return true
		}
		return usesPosition(x.l) || usesPosition(x.r)
	case *callNode:
		switch x.name {
		case "position", "last", "count", "sum", "number", "string-length", "floor", "ceiling", "round":
			return true
		case "not", "boolean", "true", "false", "contains", "starts-with", "lang",
			"string", "concat", "substring", "substring-before", "substring-after", "normalize-space",
			"translate", "local-name", "name", "namespace-uri":
			for _, a := range x.args {
				if usesPosition(a) {
					return true
				}
			}
			return false
		}
		return true
	}
	return true
}

// usesPosition: czy wyrażenie woła position() albo last() dla kontekstu predykatu.
func usesPosition(n node) bool {
	switch x := n.(type) {
	case *callNode:
		if x.name == "position" || x.name == "last" {
			return true
		}
		for _, a := range x.args {
			if usesPosition(a) {
				return true
			}
		}
	case *binaryNode:
		return usesPosition(x.l) || usesPosition(x.r)
	case *negNode:
		return usesPosition(x.e)
	case *unionNode:
		return usesPosition(x.l) || usesPosition(x.r)
	case *filterNode:
		return usesPosition(x.e)
	case *pathNode:
		if x.start == startFilter {
			return usesPosition(x.filter)
		}
	}
	return false
}

// Matches mówi, czy węzeł pasuje do alternatywy wzorca; env i current służą predykatom i argumentom id()/key().
func (p *Pattern) Matches(n *tree.Node, env Env) (bool, error) {
	if len(p.steps) == 0 {
		if p.anchor != nil {
			return p.inAnchor(n, env)
		}
		return n.Kind == tree.Root, nil // "/"
	}
	return p.matchStep(len(p.steps)-1, n, env)
}

func (p *Pattern) inAnchor(n *tree.Node, env Env) (bool, error) {
	v, err := p.anchor.eval(&Context{Node: n, Pos: 1, Size: 1, Env: env})
	if err != nil {
		return false, err
	}
	ns, _ := v.(NodeSet)
	for _, x := range ns {
		if x == n {
			return true, nil
		}
	}
	return false, nil
}

func (p *Pattern) matchStep(i int, n *tree.Node, env Env) (bool, error) {
	s := p.steps[i]
	if n.Parent == nil {
		return false, nil
	}
	if s.axis == axisAttribute {
		if n.Kind != tree.Attribute || !s.test.matches(n, tree.Attribute) {
			return false, nil
		}
	} else {
		if n.Kind == tree.Attribute || n.Kind == tree.Namespace || !s.test.matches(n, tree.Element) {
			return false, nil
		}
	}
	if len(s.preds) > 0 {
		ok, err := p.predicatesHold(i, n, env)
		if err != nil || !ok {
			return false, err
		}
	}
	parent := n.Parent
	if i == 0 {
		switch {
		case p.root && !p.sep[0]:
			return parent.Kind == tree.Root, nil
		case p.anchor != nil && !p.sep[0]:
			return p.inAnchor(parent, env)
		case p.anchor != nil:
			for a := parent; a != nil; a = a.Parent {
				if ok, err := p.inAnchor(a, env); err != nil || ok {
					return ok, err
				}
			}
			return false, nil
		}
		return true, nil // ścieżka względna albo "//"
	}
	if !p.sep[i] {
		return p.matchStep(i-1, parent, env)
	}
	for a := parent; a != nil; a = a.Parent {
		ok, err := p.matchStep(i-1, a, env)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// predicatesHold liczy predykaty kroku tak, jak przy wyborze węzła osią z rodzica (XSLT 5.2: węzeł pasuje, gdy
// należy do wyniku wzorca dla jakiegoś kontekstu).
func (p *Pattern) predicatesHold(i int, n *tree.Node, env Env) (bool, error) {
	s := p.steps[i]
	anyPositional := false
	for _, b := range p.positional[i] {
		anyPositional = anyPositional || b
	}
	if !anyPositional {
		c := &Context{Node: n, Pos: 1, Size: 1, Env: env}
		for _, pr := range s.preds {
			v, err := pr.eval(c)
			if err != nil {
				return false, err
			}
			if !ToBool(v) {
				return false, nil
			}
		}
		return true, nil
	}
	cands, err := s.apply(&Context{Env: env}, n.Parent)
	if err != nil {
		return false, err
	}
	for _, x := range cands {
		if x == n {
			return true, nil
		}
	}
	return false, nil
}
