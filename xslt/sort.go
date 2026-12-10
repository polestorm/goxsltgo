package xslt

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"github.com/polestorm/goxpathgo/xpath"
)

// sortKey to jeden xsl:sort (XSLT 1.0 §10). Atrybuty poza select są szablonami wartości atrybutu, liczonymi raz
// na sortowanie, w kontekście instrukcji, która sortuje.
type sortKey struct {
	sel       *xpath.Expr
	order     avt
	dataType  avt
	caseOrder avt
	lang      avt
	el        *xpath.Node
	uri       string
}

// sortKeys kompiluje elementy xsl:sort spośród dzieci el. W xsl:for-each muszą stać na początku (§10); w
// xsl:apply-templates mogą przeplatać się z xsl:with-param (§5.4). Zwraca klucze i pozostałe dzieci.
func (c *compiler) sortKeys(el *xpath.Node, uri string, kids []*xpath.Node, leading bool) ([]*sortKey, []*xpath.Node, error) {
	var keys []*sortKey
	var rest []*xpath.Node
	for _, k := range kids {
		if k.Kind() != xpath.KindElement || k.Space() != xslNS || k.Local() != "sort" {
			rest = append(rest, k)
			continue
		}
		if leading && len(rest) > 0 {
			return nil, nil, c.errAt(CodeStylesheet, uri, k, "xsl:sort must come before the other content of xsl:"+el.Local())
		}
		if k.FirstChild() != nil {
			return nil, nil, c.errAt(CodeStylesheet, uri, k, "xsl:sort must be empty")
		}
		sel, ok := k.Attr("", "select")
		if !ok {
			sel = "."
		}
		e, err := c.expr(sel, k, uri)
		if err != nil {
			return nil, nil, err
		}
		key := &sortKey{sel: e, el: k, uri: uri}
		for _, a := range []struct {
			name string
			dst  *avt
		}{{"order", &key.order}, {"data-type", &key.dataType}, {"case-order", &key.caseOrder}, {"lang", &key.lang}} {
			v, err := c.optionalAVT(k, uri, a.name)
			if err != nil {
				return nil, nil, err
			}
			*a.dst = v
		}
		keys = append(keys, key)
	}
	return keys, rest, nil
}

// sortSpec to klucz po obliczeniu atrybutów.
type sortSpec struct {
	key        *sortKey
	descending bool
	number     bool
	caseOrder  string // "", "upper-first" albo "lower-first"
}

func (k *sortKey) spec(f *frame) (sortSpec, error) {
	s := sortSpec{key: k}
	attr := func(a avt, name string, allowed ...string) (string, error) {
		if a == nil {
			return "", nil
		}
		v, err := a.eval(f)
		if err != nil {
			return "", err
		}
		if !slices.Contains(allowed, v) {
			return "", &Error{Code: CodeStylesheet, URI: k.uri, Line: k.el.Line(), Column: k.el.Column(),
				Message: "xsl:sort " + name + " must be " + strings.Join(allowed, " or ") + ", not " + strconvQuote(v)}
		}
		return v, nil
	}
	order, err := attr(k.order, "order", "ascending", "descending")
	if err != nil {
		return s, err
	}
	s.descending = order == "descending"
	if k.dataType != nil {
		dt, err := k.dataType.eval(f)
		if err != nil {
			return s, err
		}
		switch {
		case dt == "number":
			s.number = true
		case dt == "text" || strings.Contains(dt, ":"):
			// QName z prefiksem: znaczenie zależy od implementacji (§10); ta nie zna żadnego, więc sortuje jak tekst
		default:
			return s, &Error{Code: CodeStylesheet, URI: k.uri, Line: k.el.Line(), Column: k.el.Column(),
				Message: "xsl:sort data-type must be text, number or a prefixed name, not " + strconvQuote(dt)}
		}
	}
	if s.caseOrder, err = attr(k.caseOrder, "case-order", "upper-first", "lower-first"); err != nil {
		return s, err
	}
	if k.lang != nil {
		if _, err := k.lang.eval(f); err != nil {
			return s, err
		}
	}
	return s, nil
}

func strconvQuote(s string) string { return `"` + s + `"` }

// sortNodes porządkuje listę węzłów według kluczy (§10). Każdy klucz jest liczony dla węzła jako węzła bieżącego,
// z listą przed sortowaniem jako listą węzłów bieżących; sortowanie jest stabilne, więc węzły o równych kluczach
// zostają w porządku listy.
func sortNodes(f *frame, nodes xpath.NodeSet, keys []*sortKey) (xpath.NodeSet, error) {
	if len(keys) == 0 {
		return nodes, nil
	}
	// atrybuty liczymy zawsze, także dla jednego węzła, żeby błędna wartość nie zależała od danych
	specs := make([]sortSpec, len(keys))
	for i, k := range keys {
		s, err := k.spec(f)
		if err != nil {
			return nil, err
		}
		specs[i] = s
	}
	if len(nodes) < 2 {
		return nodes, nil
	}
	type row struct {
		n    *xpath.Node
		strs []string
		nums []float64
	}
	rows := make([]row, len(nodes))
	for i, n := range nodes {
		if err := f.t.check(); err != nil {
			return nil, err
		}
		fr := &frame{t: f.t, node: n, pos: i + 1, size: len(nodes), vars: f.vars}
		r := row{n: n, strs: make([]string, len(specs)), nums: make([]float64, len(specs))}
		for j, s := range specs {
			v, err := fr.eval(s.key.sel)
			if err != nil {
				return nil, placeErr(err, s.key.uri, s.key.el)
			}
			if s.number {
				r.nums[j] = xpath.ToNumber(v)
			} else {
				r.strs[j] = xpath.ToString(v)
			}
		}
		rows[i] = r
	}
	slices.SortStableFunc(rows, func(a, b row) int {
		for j, s := range specs {
			var c int
			if s.number {
				c = compareNumbers(a.nums[j], b.nums[j])
			} else {
				c = compareText(a.strs[j], b.strs[j], s.caseOrder)
			}
			if s.descending {
				c = -c
			}
			if c != 0 {
				return c
			}
		}
		return 0
	})
	out := make(xpath.NodeSet, len(rows))
	for i, r := range rows {
		out[i] = r.n
	}
	return out, nil
}

// compareNumbers: NaN przed wszystkimi liczbami w porządku rosnącym (errata XSLT 1.0 do §10), NaN równe sobie.
func compareNumbers(a, b float64) int {
	an, bn := math.IsNaN(a), math.IsNaN(b)
	switch {
	case an && bn:
		return 0
	case an:
		return -1
	case bn:
		return 1
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// compareText porównuje napisy według punktów kodowych Unicode (ADR 0005: porządek niezależny od języka,
// powtarzalny). Z case-order najpierw porównuje napisy bez rozróżniania wielkości liter, a przy równości
// rozstrzyga pierwsza różnica wielkości: upper-first stawia wielką literę przed małą, lower-first odwrotnie
// (przykład z §10: A a B b albo a A b B).
func compareText(a, b, caseOrder string) int {
	if caseOrder == "" {
		return strings.Compare(a, b)
	}
	if c := strings.Compare(foldCase(a), foldCase(b)); c != 0 {
		return c
	}
	ar, br := []rune(a), []rune(b)
	for i := range min(len(ar), len(br)) {
		if ar[i] == br[i] {
			continue
		}
		upperA := unicode.IsUpper(ar[i])
		if caseOrder == "lower-first" {
			upperA = !upperA
		}
		if upperA {
			return -1
		}
		return 1
	}
	return 0
}

func foldCase(s string) string {
	return strings.Map(unicode.ToLower, s)
}
