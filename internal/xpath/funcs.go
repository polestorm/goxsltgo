package xpath

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/polestorm/goxsltgo/internal/tree"
)

// Func to funkcja XPath: liczba argumentów (Max < 0: bez górnej granicy) i implementacja na wartościach
// argumentów obliczonych z góry.
type Func struct {
	Min, Max int
	Fn       func(c *Context, args []Value) (Value, error)
}

var coreFuncs map[string]*Func

func init() {
	coreFuncs = map[string]*Func{
		// 4.1 zbiory węzłów
		"last":          {0, 0, func(c *Context, _ []Value) (Value, error) { return float64(c.Size), nil }},
		"position":      {0, 0, func(c *Context, _ []Value) (Value, error) { return float64(c.Pos), nil }},
		"count":         {1, 1, fnCount},
		"id":            {1, 1, fnID},
		"local-name":    {0, 1, nameFunc(func(n *tree.Node) string { return n.Local })},
		"namespace-uri": {0, 1, nameFunc(namespaceURI)},
		"name":          {0, 1, nameFunc(qualifiedName)},
		// 4.2 napisy
		"string": {0, 1, func(c *Context, a []Value) (Value, error) { return ToString(argOrContext(c, a)), nil }},
		"concat": {2, -1, func(_ *Context, a []Value) (Value, error) {
			var b strings.Builder
			for _, v := range a {
				b.WriteString(ToString(v))
			}
			return b.String(), nil
		}},
		"starts-with": {2, 2, func(_ *Context, a []Value) (Value, error) {
			return strings.HasPrefix(ToString(a[0]), ToString(a[1])), nil
		}},
		"contains": {2, 2, func(_ *Context, a []Value) (Value, error) {
			return strings.Contains(ToString(a[0]), ToString(a[1])), nil
		}},
		"substring-before": {2, 2, func(_ *Context, a []Value) (Value, error) {
			s, sep := ToString(a[0]), ToString(a[1])
			if i := strings.Index(s, sep); i >= 0 {
				return s[:i], nil
			}
			return "", nil
		}},
		"substring-after": {2, 2, func(_ *Context, a []Value) (Value, error) {
			s, sep := ToString(a[0]), ToString(a[1])
			if i := strings.Index(s, sep); i >= 0 {
				return s[i+len(sep):], nil
			}
			return "", nil
		}},
		"substring": {2, 3, fnSubstring},
		"string-length": {0, 1, func(c *Context, a []Value) (Value, error) {
			return float64(utf8.RuneCountInString(ToString(argOrContext(c, a)))), nil
		}},
		"normalize-space": {0, 1, func(c *Context, a []Value) (Value, error) {
			return strings.Join(strings.FieldsFunc(ToString(argOrContext(c, a)), func(r rune) bool {
				return r == ' ' || r == '\t' || r == '\r' || r == '\n'
			}), " "), nil
		}},
		"translate": {3, 3, fnTranslate},
		// 4.3 wartości logiczne
		"boolean": {1, 1, func(_ *Context, a []Value) (Value, error) { return ToBool(a[0]), nil }},
		"not":     {1, 1, func(_ *Context, a []Value) (Value, error) { return !ToBool(a[0]), nil }},
		"true":    {0, 0, func(*Context, []Value) (Value, error) { return true, nil }},
		"false":   {0, 0, func(*Context, []Value) (Value, error) { return false, nil }},
		"lang":    {1, 1, fnLang},
		// 4.4 liczby
		"number": {0, 1, func(c *Context, a []Value) (Value, error) { return ToNumber(argOrContext(c, a)), nil }},
		"sum":    {1, 1, fnSum},
		"floor":  {1, 1, func(_ *Context, a []Value) (Value, error) { return math.Floor(ToNumber(a[0])), nil }},
		"ceiling": {1, 1, func(_ *Context, a []Value) (Value, error) {
			return math.Ceil(ToNumber(a[0])), nil
		}},
		"round": {1, 1, func(_ *Context, a []Value) (Value, error) { return Round(ToNumber(a[0])), nil }},
	}
}

// argOrContext: funkcje z argumentem domyślnym biorą zbiór z węzłem kontekstu.
func argOrContext(c *Context, a []Value) Value {
	if len(a) == 0 {
		return NodeSet{c.Node}
	}
	return a[0]
}

func nodeSetArg(name string, v Value) (NodeSet, error) {
	ns, ok := v.(NodeSet)
	if !ok {
		return nil, evalErr(CodeNotNodeSet, name+"() expects a node-set")
	}
	return ns, nil
}

func fnCount(_ *Context, a []Value) (Value, error) {
	ns, err := nodeSetArg("count", a[0])
	if err != nil {
		return nil, err
	}
	return float64(len(ns)), nil
}

func fnSum(_ *Context, a []Value) (Value, error) {
	ns, err := nodeSetArg("sum", a[0])
	if err != nil {
		return nil, err
	}
	s := 0.0
	for _, n := range ns {
		s += StringToNumber(n.StringValue())
	}
	return s, nil
}

func fnID(c *Context, a []Value) (Value, error) {
	var ids []string
	if ns, ok := a[0].(NodeSet); ok {
		for _, n := range ns {
			ids = append(ids, strings.Fields(n.StringValue())...)
		}
	} else {
		ids = strings.Fields(ToString(a[0]))
	}
	doc := c.Node.Doc
	var out []*tree.Node
	for _, id := range ids {
		if doc != nil {
			if el := doc.ByID(id); el != nil {
				out = append(out, el)
			}
		}
	}
	return NodeSet(tree.SortUnique(out)), nil
}

func nameFunc(f func(*tree.Node) string) func(*Context, []Value) (Value, error) {
	return func(c *Context, a []Value) (Value, error) {
		var n *tree.Node
		if len(a) == 0 {
			n = c.Node
		} else {
			ns, err := nodeSetArg("name", a[0])
			if err != nil {
				return nil, err
			}
			if len(ns) == 0 {
				return "", nil
			}
			n = ns[0]
		}
		switch n.Kind {
		case tree.Element, tree.Attribute, tree.ProcInst, tree.Namespace:
			return f(n), nil
		}
		return "", nil
	}
}

func namespaceURI(n *tree.Node) string {
	if n.Kind == tree.Element || n.Kind == tree.Attribute {
		return n.Space
	}
	return ""
}

func qualifiedName(n *tree.Node) string {
	if n.Kind == tree.Element || n.Kind == tree.Attribute {
		return n.QName()
	}
	return n.Local
}

// Round zaokrągla według XPath 4.4: do najbliższej liczby całkowitej, połówki w górę; -0,5 ≤ x < 0 daje -0.
func Round(f float64) float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return f
	}
	if f < 0 && f >= -0.5 {
		return math.Copysign(0, -1)
	}
	return math.Floor(f + 0.5)
}

// fnSubstring według XPath 4.2: znaki na pozycjach p, dla których round(start) ≤ p < round(start)+round(len).
func fnSubstring(_ *Context, a []Value) (Value, error) {
	s := []rune(ToString(a[0]))
	start := Round(ToNumber(a[1]))
	end := math.Inf(1)
	if len(a) == 3 {
		end = start + Round(ToNumber(a[2]))
	}
	var b strings.Builder
	for i, r := range s {
		p := float64(i + 1)
		if p >= start && p < end {
			b.WriteRune(r)
		}
	}
	return b.String(), nil
}

func fnTranslate(_ *Context, a []Value) (Value, error) {
	from, to := []rune(ToString(a[1])), []rune(ToString(a[2]))
	m := map[rune]rune{}
	drop := map[rune]bool{}
	for i, r := range from {
		if _, seen := m[r]; seen || drop[r] {
			continue
		}
		if i < len(to) {
			m[r] = to[i]
		} else {
			drop[r] = true
		}
	}
	var b strings.Builder
	for _, r := range ToString(a[0]) {
		if drop[r] {
			continue
		}
		if t, ok := m[r]; ok {
			b.WriteRune(t)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String(), nil
}

func fnLang(c *Context, a []Value) (Value, error) {
	want := strings.ToLower(ToString(a[0]))
	for n := c.Node; n != nil; n = n.Parent {
		if v, ok := n.Attr(tree.NSXML, "lang"); ok {
			v = strings.ToLower(v)
			return v == want || strings.HasPrefix(v, want+"-"), nil
		}
	}
	return false, nil
}
