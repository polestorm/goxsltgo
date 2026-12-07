package xpath

import (
	"math"

	"github.com/polestorm/goxsltgo/internal/tree"
)

// Env to środowisko obliczenia, które dostarcza wywołujący (XSLT): zmienne i stan dla funkcji dodatkowych.
type Env interface {
	// Variable zwraca wartość zmiennej o nazwie rozszerzonej; ok == false, gdy zmiennej nie ma w zasięgu.
	Variable(space, local string) (v Value, ok bool, err error)
}

// Context to kontekst obliczenia (XPath 1.0, 1): węzeł, pozycja, rozmiar i środowisko.
type Context struct {
	Node      *tree.Node
	Pos, Size int
	Env       Env
}

// Eval oblicza wyrażenie.
func (e *Expr) Eval(c *Context) (Value, error) {
	v, err := e.root.eval(c)
	if err != nil {
		if xe, ok := err.(*Error); ok && xe.Expr == "" {
			xe.Expr = e.src
		}
		return nil, err
	}
	return v, nil
}

// EvalNodeSet oblicza wyrażenie, które ma dać zbiór węzłów.
func (e *Expr) EvalNodeSet(c *Context) (NodeSet, error) {
	v, err := e.Eval(c)
	if err != nil {
		return nil, err
	}
	ns, ok := v.(NodeSet)
	if !ok {
		return nil, &Error{Code: CodeNotNodeSet, Expr: e.src, Offset: -1, Message: "the expression does not give a node-set"}
	}
	return ns, nil
}

type node interface {
	eval(c *Context) (Value, error)
}

type literalNode struct{ v string }
type numberNode struct{ v float64 }

func (n *literalNode) eval(*Context) (Value, error) { return n.v, nil }
func (n *numberNode) eval(*Context) (Value, error)  { return n.v, nil }

type varNode struct{ space, local, name string }

func (n *varNode) eval(c *Context) (Value, error) {
	if c.Env != nil {
		v, ok, err := c.Env.Variable(n.space, n.local)
		if err != nil {
			return nil, err
		}
		if ok {
			return v, nil
		}
	}
	return nil, evalErr(CodeUnknownVariable, "variable $"+n.name+" is not in scope")
}

type negNode struct{ e node }

func (n *negNode) eval(c *Context) (Value, error) {
	v, err := n.e.eval(c)
	if err != nil {
		return nil, err
	}
	return -ToNumber(v), nil
}

type binaryNode struct {
	op   string
	l, r node
}

func (n *binaryNode) eval(c *Context) (Value, error) {
	l, err := n.l.eval(c)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "or":
		if ToBool(l) {
			return true, nil
		}
		r, err := n.r.eval(c)
		if err != nil {
			return nil, err
		}
		return ToBool(r), nil
	case "and":
		if !ToBool(l) {
			return false, nil
		}
		r, err := n.r.eval(c)
		if err != nil {
			return nil, err
		}
		return ToBool(r), nil
	}
	r, err := n.r.eval(c)
	if err != nil {
		return nil, err
	}
	switch n.op {
	case "=", "!=", "<", ">", "<=", ">=":
		return compare(n.op, l, r), nil
	}
	a, b := ToNumber(l), ToNumber(r)
	switch n.op {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "div":
		return a / b, nil
	case "mod":
		return math.Mod(a, b), nil
	}
	panic("xpath: unknown operator " + n.op)
}

// asNodes traktuje fragment drzewa wyniku jak zbiór z jednym korzeniem (porównania).
func asNodes(v Value) (NodeSet, bool) {
	switch x := v.(type) {
	case NodeSet:
		return x, true
	case *Fragment:
		return NodeSet{x.Root}, true
	}
	return nil, false
}

// compare porównuje według XPath 3.4.
func compare(op string, l, r Value) bool {
	ln, lok := asNodes(l)
	rn, rok := asNodes(r)
	switch {
	case lok && rok:
		for _, a := range ln {
			sa := a.StringValue()
			for _, b := range rn {
				if compareAtoms(op, sa, b.StringValue()) {
					return true
				}
			}
		}
		return false
	case lok:
		return compareSetAtom(op, ln, r, false)
	case rok:
		return compareSetAtom(op, rn, l, true)
	}
	return compareAtoms(op, l, r)
}

func compareSetAtom(op string, set NodeSet, atom Value, swapped bool) bool {
	if b, ok := atom.(bool); ok {
		if swapped {
			return compareAtoms(op, b, ToBool(set))
		}
		return compareAtoms(op, ToBool(set), b)
	}
	for _, n := range set {
		var v Value = n.StringValue()
		if _, num := atom.(float64); num {
			v = StringToNumber(n.StringValue())
		}
		var ok bool
		if swapped {
			ok = compareAtoms(op, atom, v)
		} else {
			ok = compareAtoms(op, v, atom)
		}
		if ok {
			return true
		}
	}
	return false
}

// compareAtoms porównuje dwie wartości, które nie są zbiorami węzłów.
func compareAtoms(op string, l, r Value) bool {
	if op == "=" || op == "!=" {
		var eq bool
		_, lb := l.(bool)
		_, rb := r.(bool)
		_, lf := l.(float64)
		_, rf := r.(float64)
		switch {
		case lb || rb:
			eq = ToBool(l) == ToBool(r)
		case lf || rf:
			eq = ToNumber(l) == ToNumber(r)
		default:
			eq = ToString(l) == ToString(r)
		}
		if op == "=" {
			return eq
		}
		return !eq
	}
	a, b := ToNumber(l), ToNumber(r)
	switch op {
	case "<":
		return a < b
	case ">":
		return a > b
	case "<=":
		return a <= b
	case ">=":
		return a >= b
	}
	return false
}

type unionNode struct{ l, r node }

func (n *unionNode) eval(c *Context) (Value, error) {
	l, err := n.l.eval(c)
	if err != nil {
		return nil, err
	}
	r, err := n.r.eval(c)
	if err != nil {
		return nil, err
	}
	ln, lok := l.(NodeSet)
	rn, rok := r.(NodeSet)
	if !lok || !rok {
		return nil, evalErr(CodeNotNodeSet, "the operands of | must be node-sets")
	}
	all := make([]*tree.Node, 0, len(ln)+len(rn))
	all = append(append(all, ln...), rn...)
	return NodeSet(tree.SortUnique(all)), nil
}

type filterNode struct {
	e     node
	preds []node
}

func (n *filterNode) eval(c *Context) (Value, error) {
	v, err := n.e.eval(c)
	if err != nil {
		return nil, err
	}
	ns, ok := v.(NodeSet)
	if !ok {
		return nil, evalErr(CodeNotNodeSet, "a predicate applies only to a node-set")
	}
	for _, p := range n.preds {
		ns, err = filter(c, ns, p)
		if err != nil {
			return nil, err
		}
	}
	return ns, nil
}

// filter stosuje predykat do węzłów w podanej kolejności (osi albo dokumentu): liczba porównywana z pozycją,
// inna wartość zamieniana na wartość logiczną (XPath 2.4).
func filter(c *Context, ns NodeSet, pred node) (NodeSet, error) {
	out := ns[:0:0]
	sub := &Context{Size: len(ns), Env: c.Env}
	for i, x := range ns {
		sub.Node, sub.Pos = x, i+1
		v, err := pred.eval(sub)
		if err != nil {
			return nil, err
		}
		keep := false
		if f, ok := v.(float64); ok {
			keep = f == float64(i+1)
		} else {
			keep = ToBool(v)
		}
		if keep {
			out = append(out, x)
		}
	}
	return out, nil
}

type startKind uint8

const (
	startContext startKind = iota
	startRoot
	startFilter
)

type pathNode struct {
	start  startKind
	filter node
	steps  []*step
}

func (n *pathNode) eval(c *Context) (Value, error) {
	var cur NodeSet
	switch n.start {
	case startContext:
		cur = NodeSet{c.Node}
	case startRoot:
		r := c.Node
		for r.Parent != nil {
			r = r.Parent
		}
		cur = NodeSet{r}
	case startFilter:
		v, err := n.filter.eval(c)
		if err != nil {
			return nil, err
		}
		ns, ok := v.(NodeSet)
		if !ok {
			return nil, evalErr(CodeNotNodeSet, "the expression before / does not give a node-set")
		}
		cur = ns
	}
	for _, s := range n.steps {
		var next []*tree.Node
		for _, x := range cur {
			got, err := s.apply(c, x)
			if err != nil {
				return nil, err
			}
			next = append(next, got...)
		}
		cur = NodeSet(tree.SortUnique(next))
	}
	return cur, nil
}

type step struct {
	axis  axis
	test  nodeTest
	preds []node
}

// apply zwraca węzły kroku dla jednego węzła kontekstu, w kolejności osi.
func (s *step) apply(c *Context, x *tree.Node) (NodeSet, error) {
	var ns NodeSet
	s.axis.walk(x, func(n *tree.Node) {
		if s.test.matches(n, s.axis.principal()) {
			ns = append(ns, n)
		}
	})
	var err error
	for _, p := range s.preds {
		ns, err = filter(c, ns, p)
		if err != nil {
			return nil, err
		}
	}
	return ns, nil
}

type callNode struct {
	name string
	f    *Func
	args []node
}

func (n *callNode) eval(c *Context) (Value, error) {
	args := make([]Value, len(n.args))
	for i, a := range n.args {
		v, err := a.eval(c)
		if err != nil {
			return nil, err
		}
		args[i] = v
	}
	v, err := n.f.Fn(c, args)
	if err != nil {
		if xe, ok := err.(*Error); ok {
			return nil, xe
		}
		return nil, &Error{Code: CodeFunction, Offset: -1, Message: n.name + "(): " + err.Error(), Err: err}
	}
	return v, nil
}
