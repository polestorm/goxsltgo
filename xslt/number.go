package xslt

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/polestorm/goxpathgo/xpath"
)

// numberInstr to xsl:number (XSLT 1.0 §7.7): liczba z value albo z położenia węzła bieżącego, zapisana
// według atrybutów z §7.7.1.
type numberInstr struct {
	value *xpath.Expr // nil: numer z położenia węzła
	level string      // single, multiple, any
	count []*xpath.Pattern
	from  []*xpath.Pattern
	// format, lang, letter-value, grouping-separator, grouping-size; nil, gdy atrybutu nie ma
	format, lang, letterValue, groupSep, groupSize avt
	el                                             *xpath.Node
	uri                                            string
}

func (c *compiler) number(el *xpath.Node, uri string) (instr, error) {
	if len(c.significantChildren(el)) > 0 {
		return nil, c.errAt(CodeStylesheet, uri, el, "xsl:number must be empty")
	}
	in := &numberInstr{level: "single", format: avt{{lit: "1"}}, el: el, uri: uri}
	if l, ok := el.Attr("", "level"); ok {
		if l != "single" && l != "multiple" && l != "any" {
			return nil, c.errAt(CodeStylesheet, uri, el, "xsl:number level must be single, multiple or any, not "+l)
		}
		in.level = l
	}
	if v, ok := el.Attr("", "value"); ok {
		e, err := c.expr(v, el, uri)
		if err != nil {
			return nil, err
		}
		in.value = e
	}
	// count i from kompilujemy także obok value, żeby błąd we wzorcu nie przeszedł niezauważony
	for _, p := range []struct {
		name string
		dst  *[]*xpath.Pattern
	}{{"count", &in.count}, {"from", &in.from}} {
		src, ok := el.Attr("", p.name)
		if !ok {
			continue
		}
		pats, err := xpath.CompilePattern(src, c.static(el, uri))
		if err != nil {
			return nil, c.xpathErr(err, uri, el)
		}
		*p.dst = pats
	}
	for _, a := range []struct {
		name string
		dst  *avt
	}{{"format", &in.format}, {"lang", &in.lang}, {"letter-value", &in.letterValue},
		{"grouping-separator", &in.groupSep}, {"grouping-size", &in.groupSize}} {
		src, ok := el.Attr("", a.name)
		if !ok {
			continue
		}
		v, err := c.avt(src, el, uri)
		if err != nil {
			return nil, err
		}
		*a.dst = v
	}
	return in, nil
}

func (in *numberInstr) exec(f *frame, out *builder) error {
	var nums []int64
	if in.value != nil {
		v, err := f.eval(in.value)
		if err != nil {
			return err
		}
		n := xpath.ToNumber(v)
		// erratum E24: NaN, nieskończoność i liczba mniejsza niż 0.5 to błąd, z którego wychodzimy, wstawiając
		// napis jak z string()
		if math.IsNaN(n) || math.IsInf(n, 0) || n < 0.5 {
			return out.text(xpath.NumberToString(n))
		}
		r := xpath.Round(n)
		if r > 1e15 {
			return out.text(xpath.NumberToString(r))
		}
		nums = []int64{int64(r)}
	} else {
		var err error
		if nums, err = in.place(f); err != nil {
			return err
		}
	}
	format, err := in.format.eval(f)
	if err != nil {
		return err
	}
	// lang i letter-value liczymy (błąd w wyrażeniu wychodzi), ale nie zmieniają ciągu: obsługujemy tylko
	// cyfry dziesiętne, alfabet łaciński i liczby rzymskie (ADR 0005 pkt 9)
	for _, a := range []avt{in.lang, in.letterValue} {
		if a != nil {
			if _, err := a.eval(f); err != nil {
				return err
			}
		}
	}
	var g grouping
	if in.groupSep != nil && in.groupSize != nil {
		sep, err := in.groupSep.eval(f)
		if err != nil {
			return err
		}
		size, err := in.groupSize.eval(f)
		if err != nil {
			return err
		}
		// separator dłuższy niż jeden znak: pierwszy znak, jak xsltproc; rozmiar, który nie jest dodatnią
		// liczbą całkowitą, wyłącza grupowanie
		if r := []rune(sep); len(r) > 0 {
			if k, err := strconv.Atoi(strings.TrimSpace(size)); err == nil && k > 0 {
				g = grouping{sep: string(r[0]), size: k}
			}
		}
	}
	if len(nums) == 0 {
		// pusta lista: nic, bez przedrostka i przyrostka (jak xsltproc; rekomendacja tego nie ustala)
		return nil
	}
	return out.text(formatList(nums, format, g))
}

// place liczy listę numerów z położenia węzła bieżącego według level, count i from (§7.7).
func (in *numberInstr) place(f *frame) ([]int64, error) {
	t, cur := f.t, f.node
	env := f.env()
	matches := func(pats []*xpath.Pattern, n *xpath.Node) (bool, error) {
		for _, p := range pats {
			ok, err := p.Matches(t.ctx, n, xpath.EvalOptions{Variables: env})
			if err != nil {
				return false, placeErr(err, in.uri, in.el)
			}
			if ok {
				return true, nil
			}
		}
		return false, nil
	}
	count := func(n *xpath.Node) (bool, error) {
		if err := t.check(); err != nil {
			return false, err
		}
		if in.count == nil {
			// domyślnie: ten sam typ węzła i ta sama nazwa rozwinięta (cel instrukcji przetwarzania)
			return n.Kind() == cur.Kind() && n.Space() == cur.Space() && n.Local() == cur.Local(), nil
		}
		return matches(in.count, n)
	}
	from := func(n *xpath.Node) (bool, error) {
		if in.from == nil {
			return false, nil
		}
		return matches(in.from, n)
	}
	siblings := func(n *xpath.Node) (int64, error) {
		k := int64(1)
		for s := n.PrevSibling(); s != nil; s = s.PrevSibling() {
			ok, err := count(s)
			if err != nil {
				return 0, err
			}
			if ok {
				k++
			}
		}
		return k, nil
	}
	switch in.level {
	case "any":
		// węzeł bieżący i węzły przed nim w porządku dokumentu (przodkowie i preceding), bez atrybutów i węzłów
		// przestrzeni nazw; z from tylko węzły po najbliższym wcześniejszym węźle from, bez niego samego
		var k int64
		for n := cur; n != nil; n = prevInDocument(n) {
			if n != cur {
				stop, err := from(n)
				if err != nil {
					return nil, err
				}
				if stop {
					break
				}
			}
			ok, err := count(n)
			if err != nil {
				return nil, err
			}
			if ok {
				k++
			}
		}
		if k == 0 {
			return nil, nil // erratum E23
		}
		return []int64{k}, nil
	default:
		// single i multiple: przodkowie lub sam węzeł, tylko potomkowie najbliższego węzła from (bez niego)
		var list []*xpath.Node
		for a := cur; a != nil; a = a.Parent() {
			stop, err := from(a)
			if err != nil {
				return nil, err
			}
			if stop {
				break
			}
			ok, err := count(a)
			if err != nil {
				return nil, err
			}
			if ok {
				list = append(list, a)
				if in.level == "single" {
					break
				}
			}
		}
		nums := make([]int64, len(list))
		for i, a := range list {
			k, err := siblings(a)
			if err != nil {
				return nil, err
			}
			nums[len(list)-1-i] = k
		}
		return nums, nil
	}
}

// prevInDocument daje węzeł tuż przed n w porządku dokumentu, pomijając atrybuty i węzły przestrzeni nazw;
// dla atrybutu i węzła przestrzeni nazw to element, do którego należy.
func prevInDocument(n *xpath.Node) *xpath.Node {
	if k := n.Kind(); k == xpath.KindAttribute || k == xpath.KindNamespace {
		return n.Parent()
	}
	p := n.PrevSibling()
	if p == nil {
		return n.Parent()
	}
	for c := p.LastChild(); c != nil; c = p.LastChild() {
		p = c
	}
	return p
}

type grouping struct {
	sep  string
	size int // 0: bez grupowania
}

// formatList zapisuje listę numerów według atrybutu format (§7.7.1): przedrostek, tokeny formatu
// rozdzielone separatorami, przyrostek; ostatni token i jego separator służą dla nadmiarowych numerów.
func formatList(nums []int64, format string, g grouping) string {
	var runs []string
	var alnum []bool
	for _, r := range format {
		a := isAlnum(r)
		if len(runs) == 0 || alnum[len(alnum)-1] != a {
			runs = append(runs, "")
			alnum = append(alnum, a)
		}
		runs[len(runs)-1] += string(r)
	}
	var prefix, suffix string
	var tokens, seps []string // seps[i]: separator przed tokens[i]; seps[0] nieużywany
	for i, s := range runs {
		switch {
		case alnum[i]:
			tokens = append(tokens, s)
			if len(seps) < len(tokens) {
				seps = append(seps, ".")
			}
		case len(tokens) == 0:
			prefix = s
		case i == len(runs)-1:
			suffix = s
		default:
			seps = append(seps, s)
		}
	}
	if len(tokens) == 0 {
		tokens, seps = []string{"1"}, []string{"."}
	}
	var b strings.Builder
	b.WriteString(prefix)
	for k, n := range nums {
		ti := min(k, len(tokens)-1)
		if k > 0 {
			if ti > 0 {
				b.WriteString(seps[ti])
			} else {
				b.WriteString(".")
			}
		}
		b.WriteString(formatToken(n, tokens[ti], g))
	}
	b.WriteString(suffix)
	return b.String()
}

// isAlnum: znak tokenu formatu, czyli litera albo cyfra (kategorie Nd, Nl, No, Lu, Ll, Lt, Lm, Lo; §7.7.1).
func isAlnum(r rune) bool {
	return unicode.In(r, unicode.Nd, unicode.Nl, unicode.No, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Lm, unicode.Lo)
}

// formatToken zapisuje jeden numer według tokenu: a, A, i, I albo cyfra 1 z wiodącymi zerami tej samej rodziny
// cyfr; każdy inny token działa jak 1 (§7.7.1).
func formatToken(n int64, tok string, g grouping) string {
	switch tok {
	case "a", "A":
		return alphabetic(n, rune(tok[0]))
	case "i":
		return strings.ToLower(roman(n))
	case "I":
		return roman(n)
	}
	zero, width := '0', 1
	rs := []rune(tok)
	if z, ok := digitZero(rs[len(rs)-1]); ok && rs[len(rs)-1] == z+1 {
		pad := true
		for _, r := range rs[:len(rs)-1] {
			pad = pad && r == z
		}
		if pad {
			zero, width = z, len(rs)
		}
	}
	s := strconv.FormatInt(n, 10)
	if len(s) < width {
		s = strings.Repeat("0", width-len(s)) + s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if g.size > 0 && i > 0 && (len(s)-i)%g.size == 0 {
			b.WriteString(g.sep)
		}
		b.WriteRune(zero + rune(s[i]-'0'))
	}
	return b.String()
}

// digitZero daje cyfrę zero rodziny cyfr dziesiętnych (Nd), do której należy r. Unicode trzyma każdą rodzinę
// jako dziesięć kolejnych znaków od zera, więc w ciągłym przedziale tabeli Nd rodziny zaczynają się co 10.
func digitZero(r rune) (rune, bool) {
	for _, rg := range unicode.Nd.R16 {
		if lo, hi := rune(rg.Lo), rune(rg.Hi); r >= lo && r <= hi && rg.Stride == 1 {
			return r - (r-lo)%10, true
		}
	}
	for _, rg := range unicode.Nd.R32 {
		if lo, hi := rune(rg.Lo), rune(rg.Hi); r >= lo && r <= hi && rg.Stride == 1 {
			return r - (r-lo)%10, true
		}
	}
	return 0, false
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

// roman zapisuje liczbę rzymską; od 5000 w górę cyframi arabskimi.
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
