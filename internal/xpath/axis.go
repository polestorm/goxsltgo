package xpath

import "github.com/polestorm/goxsltgo/internal/tree"

type axis uint8

const (
	axisChild axis = iota + 1
	axisDescendant
	axisDescendantOrSelf
	axisParent
	axisAncestor
	axisAncestorOrSelf
	axisFollowingSibling
	axisPrecedingSibling
	axisFollowing
	axisPreceding
	axisAttribute
	axisNamespace
	axisSelf
)

var axisByName = map[string]axis{
	"child": axisChild, "descendant": axisDescendant, "descendant-or-self": axisDescendantOrSelf,
	"parent": axisParent, "ancestor": axisAncestor, "ancestor-or-self": axisAncestorOrSelf,
	"following-sibling": axisFollowingSibling, "preceding-sibling": axisPrecedingSibling,
	"following": axisFollowing, "preceding": axisPreceding, "attribute": axisAttribute,
	"namespace": axisNamespace, "self": axisSelf,
}

// principal zwraca główny rodzaj węzła osi (XPath 2.3).
func (a axis) principal() tree.Kind {
	switch a {
	case axisAttribute:
		return tree.Attribute
	case axisNamespace:
		return tree.Namespace
	}
	return tree.Element
}

func descendants(n *tree.Node, visit func(*tree.Node)) {
	for _, c := range n.Children {
		visit(c)
		descendants(c, visit)
	}
}

// siblingIndex zwraca pozycję węzła wśród dzieci rodzica (-1 dla atrybutów, przestrzeni nazw i korzenia).
func siblingIndex(n *tree.Node) int {
	if n.Parent == nil || n.Kind == tree.Attribute || n.Kind == tree.Namespace {
		return -1
	}
	for i, c := range n.Parent.Children {
		if c == n {
			return i
		}
	}
	return -1
}

// walk odwiedza węzły osi w kolejności osi: odwrotnej kolejności dokumentu dla osi wstecznych (XPath 2.4).
func (a axis) walk(n *tree.Node, visit func(*tree.Node)) {
	switch a {
	case axisSelf:
		visit(n)
	case axisChild:
		for _, c := range n.Children {
			visit(c)
		}
	case axisDescendant:
		descendants(n, visit)
	case axisDescendantOrSelf:
		visit(n)
		descendants(n, visit)
	case axisParent:
		if n.Parent != nil {
			visit(n.Parent)
		}
	case axisAncestor:
		for p := n.Parent; p != nil; p = p.Parent {
			visit(p)
		}
	case axisAncestorOrSelf:
		for p := n; p != nil; p = p.Parent {
			visit(p)
		}
	case axisAttribute:
		if n.Kind == tree.Element {
			for _, at := range n.Attrs {
				visit(at)
			}
		}
	case axisNamespace:
		for _, ns := range n.NamespaceNodes() {
			visit(ns)
		}
	case axisFollowingSibling:
		if i := siblingIndex(n); i >= 0 {
			for _, s := range n.Parent.Children[i+1:] {
				visit(s)
			}
		}
	case axisPrecedingSibling:
		if i := siblingIndex(n); i >= 0 {
			for j := i - 1; j >= 0; j-- {
				visit(n.Parent.Children[j])
			}
		}
	case axisFollowing:
		x := n
		if x.Kind == tree.Attribute || x.Kind == tree.Namespace {
			// za atrybutem są dzieci jego elementu, potem to, co za elementem
			descendants(x.Parent, visit)
			x = x.Parent
		}
		for ; x != nil && x.Parent != nil; x = x.Parent {
			i := siblingIndex(x)
			for _, s := range x.Parent.Children[i+1:] {
				visit(s)
				descendants(s, visit)
			}
		}
	case axisPreceding:
		// wszystkie węzły przed n w kolejności dokumentu, bez przodków; od najbliższego
		x := n
		if x.Kind == tree.Attribute || x.Kind == tree.Namespace {
			x = x.Parent
		}
		anc := map[*tree.Node]bool{}
		for p := x.Parent; p != nil; p = p.Parent {
			anc[p] = true
		}
		root := x
		for root.Parent != nil {
			root = root.Parent
		}
		var before []*tree.Node
		var stop bool
		var walk func(*tree.Node)
		walk = func(m *tree.Node) {
			for _, c := range m.Children {
				if stop {
					return
				}
				if c == x {
					stop = true
					return
				}
				if !anc[c] {
					before = append(before, c)
				}
				walk(c)
			}
		}
		walk(root)
		for i := len(before) - 1; i >= 0; i-- {
			visit(before[i])
		}
	}
}

type testKind uint8

const (
	testName      testKind = iota + 1 // QName
	testNamespace                     // NCName:*
	testAny                           // *
	testNode                          // node()
	testText
	testComment
	testPI
)

type nodeTest struct {
	kind         testKind
	space, local string
	hasTarget    bool // processing-instruction('cel')
}

// matches sprawdza test węzła (XPath 2.3) dla głównego rodzaju węzła osi.
func (t nodeTest) matches(n *tree.Node, principal tree.Kind) bool {
	switch t.kind {
	case testNode:
		return true
	case testText:
		return n.Kind == tree.Text
	case testComment:
		return n.Kind == tree.Comment
	case testPI:
		return n.Kind == tree.ProcInst && (!t.hasTarget || n.Local == t.local)
	case testAny:
		return n.Kind == principal
	case testNamespace:
		return n.Kind == principal && principal != tree.Namespace && n.Space == t.space
	case testName:
		if n.Kind != principal {
			return false
		}
		if principal == tree.Namespace {
			return t.space == "" && n.Local == t.local
		}
		return n.Local == t.local && n.Space == t.space
	}
	return false
}
