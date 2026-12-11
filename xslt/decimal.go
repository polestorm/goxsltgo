package xslt

import (
	"math"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/polestorm/goxpathgo/xpath"
)

// decimalFormat to xsl:decimal-format (XSLT 1.0 §12.3): znaki wzorca i wyniku funkcji format-number().
type decimalFormat struct {
	decimal, grouping, percent, perMille, zero, digit, sep, minus rune
	infinity, nan                                                 string
}

var defaultDecimalFormat = decimalFormat{
	decimal: '.', grouping: ',', percent: '%', perMille: '‰', zero: '0', digit: '#', sep: ';', minus: '-',
	infinity: "Infinity", nan: "NaN",
}

// decimalFormatDecl czyta xsl:decimal-format; atrybuty znakowe muszą być jednym znakiem.
func (c *compiler) decimalFormatDecl(el *xpath.Node, uri string) error {
	df := defaultDecimalFormat
	chars := []struct {
		name string
		dst  *rune
	}{{"decimal-separator", &df.decimal}, {"grouping-separator", &df.grouping}, {"percent", &df.percent},
		{"per-mille", &df.perMille}, {"zero-digit", &df.zero}, {"digit", &df.digit},
		{"pattern-separator", &df.sep}, {"minus-sign", &df.minus}}
	for _, a := range chars {
		v, ok := el.Attr("", a.name)
		if !ok {
			continue
		}
		if utf8.RuneCountInString(v) != 1 {
			return c.errAt(CodeStylesheet, uri, el, "xsl:decimal-format "+a.name+" must be one character, not "+strconvQuote(v))
		}
		*a.dst, _ = utf8.DecodeRuneInString(v)
	}
	if v, ok := el.Attr("", "infinity"); ok {
		df.infinity = v
	}
	if v, ok := el.Attr("", "NaN"); ok {
		df.nan = v
	}
	if !unicode0(df.zero) {
		return c.errAt(CodeStylesheet, uri, el, "xsl:decimal-format zero-digit must be a digit with the value zero")
	}
	var name qname
	if n, ok := el.Attr("", "name"); ok {
		q, err := c.expandQName(el, uri, n)
		if err != nil {
			return err
		}
		name = q
	}
	if c.sheet.decimalFormats == nil {
		c.sheet.decimalFormats = map[qname]decimalFormat{}
	}
	// ten sam format zadeklarowany drugi raz, także z innym pierwszeństwem importu, to błąd, chyba że wszystkie
	// atrybuty są takie same (§12.3)
	if old, ok := c.sheet.decimalFormats[name]; ok && old != df {
		what := "the default decimal format"
		if name.local != "" {
			what = "decimal format " + name.String()
		}
		return c.errAt(CodeStylesheet, uri, el, what+" is declared twice with different values")
	}
	c.sheet.decimalFormats[name] = df
	return nil
}

// unicode0: znak jest cyfrą o wartości zero, po której w Unicode stoją cyfry 1–9 (np. '0', '٠', '０').
func unicode0(r rune) bool {
	for d := range rune(10) {
		if !unicode.IsDigit(r + d) {
			return false
		}
	}
	return true
}

// numberPattern to jeden podwzorzec po rozbiorze (§12.3, składnia DecimalFormat z JDK 1.1).
type numberPattern struct {
	prefix, suffix string
	minInt         int
	minFrac        int
	maxFrac        int
	grouping       int // 0: bez grupowania
	multiplier     float64
}

type patternError string

func (e patternError) Error() string { return string(e) }

// parsePattern rozbiera wzorzec format-number() na podwzorzec dodatni i (opcjonalnie) ujemny.
func parsePattern(p string, df decimalFormat) (pos numberPattern, neg *numberPattern, err error) {
	parts, err := splitPattern(p, df)
	if err != nil {
		return pos, nil, err
	}
	if pos, err = parseSubpattern(parts[0], df); err != nil {
		return pos, nil, err
	}
	if len(parts) == 2 {
		n, err := parseSubpattern(parts[1], df)
		if err != nil {
			return pos, nil, err
		}
		neg = &n
	}
	return pos, neg, nil
}

// splitPattern dzieli wzorzec separatorem podwzorców poza apostrofami.
func splitPattern(p string, df decimalFormat) ([]string, error) {
	var parts []string
	quoted := false
	start := 0
	for i, r := range p {
		switch {
		case r == '\'':
			quoted = !quoted
		case r == df.sep && !quoted:
			parts = append(parts, p[start:i])
			start = i + utf8.RuneLen(r)
		}
	}
	if quoted {
		return nil, patternError("unterminated quote in the format pattern " + strconvQuote(p))
	}
	parts = append(parts, p[start:])
	if len(parts) > 2 {
		return nil, patternError("more than one pattern separator in " + strconvQuote(p))
	}
	return parts, nil
}

func parseSubpattern(s string, df decimalFormat) (numberPattern, error) {
	np := numberPattern{multiplier: 1}
	isNum := func(r rune) bool { return r == df.digit || r == df.zero || r == df.grouping || r == df.decimal }
	var prefix, suffix strings.Builder
	phase := 0 // 0: przedrostek, 1: liczba, 2: przyrostek
	quoted := false
	seenDecimal := false
	intDigits, intZeros, fracZeros, fracHashes := 0, 0, 0, 0
	lastGroup := -1 // liczba cyfr części całkowitej przed ostatnim separatorem grup
	runes := []rune(s)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\'' {
			if i+1 < len(runes) && runes[i+1] == '\'' {
				i++ // '' to sam apostrof, w cudzysłowie i poza nim
			} else {
				quoted = !quoted
				continue
			}
		} else if !quoted && isNum(r) {
			if phase == 2 {
				return np, patternError("digits after the suffix in the format pattern " + strconvQuote(s))
			}
			phase = 1
			switch r {
			case df.decimal:
				if seenDecimal {
					return np, patternError("two decimal separators in the format pattern " + strconvQuote(s))
				}
				seenDecimal = true
			case df.grouping:
				if seenDecimal {
					return np, patternError("a grouping separator after the decimal separator in " + strconvQuote(s))
				}
				lastGroup = intDigits
			case df.digit:
				if seenDecimal {
					fracHashes++
				} else {
					if intZeros > 0 {
						return np, patternError("a digit placeholder after a zero digit in " + strconvQuote(s))
					}
					intDigits++
				}
			case df.zero:
				if seenDecimal {
					if fracHashes > 0 {
						return np, patternError("a zero digit after a digit placeholder in the fraction of " + strconvQuote(s))
					}
					fracZeros++
				} else {
					intZeros++
					intDigits++
				}
			}
			continue
		}
		if phase == 1 {
			phase = 2
		}
		if !quoted {
			switch r {
			case df.percent, df.perMille:
				if np.multiplier != 1 {
					return np, patternError("more than one percent or per-mille sign in " + strconvQuote(s))
				}
				np.multiplier = 100
				if r == df.perMille {
					np.multiplier = 1000
				}
			}
		}
		if phase == 0 {
			prefix.WriteRune(r)
		} else {
			suffix.WriteRune(r)
		}
	}
	if phase == 0 {
		return np, patternError("no digits in the format pattern " + strconvQuote(s))
	}
	np.prefix, np.suffix = prefix.String(), suffix.String()
	np.minInt = intZeros
	np.minFrac, np.maxFrac = fracZeros, fracZeros+fracHashes
	if lastGroup >= 0 {
		np.grouping = intDigits - lastGroup
	}
	return np, nil
}

// formatDecimal to format-number() (§12.3). Zaokrągla połowę od zera, liczoną na dokładnej wartości liczby
// IEEE 754 (jak xsltproc; rekomendacja nie określa zaokrąglania, ADR 0005), więc 2.675 (w zapisie binarnym
// 2.67499…) daje 2.67, a 2.5 daje 3.
func formatDecimal(x float64, pattern string, df decimalFormat) (string, error) {
	pos, neg, err := parsePattern(pattern, df)
	if err != nil {
		return "", err
	}
	if math.IsNaN(x) {
		return df.nan, nil
	}
	p := pos
	negative := x < 0
	prefix, suffix := pos.prefix, pos.suffix
	if negative {
		if neg != nil {
			prefix, suffix = neg.prefix, neg.suffix
			p.multiplier = max(pos.multiplier, neg.multiplier)
		} else {
			prefix = string(df.minus) + prefix
		}
	}
	a := math.Abs(x) * p.multiplier
	if math.IsInf(a, 0) {
		return prefix + df.infinity + suffix, nil
	}
	intPart, frac := exactDecimal(a)
	intPart, frac = roundDecimal(intPart, frac, p.maxFrac)
	frac = strings.TrimRight(frac, "0")
	for len(frac) < p.minFrac {
		frac += "0"
	}
	intPart = strings.TrimLeft(intPart, "0")
	for len(intPart) < p.minInt {
		intPart = "0" + intPart
	}
	if intPart == "" && frac == "" {
		intPart = "0"
	}
	var b strings.Builder
	b.WriteString(prefix)
	for i, d := range intPart {
		if p.grouping > 0 && i > 0 && (len(intPart)-i)%p.grouping == 0 {
			b.WriteRune(df.grouping)
		}
		b.WriteRune(df.zero + (d - '0'))
	}
	if frac != "" {
		b.WriteRune(df.decimal)
		for _, d := range frac {
			b.WriteRune(df.zero + (d - '0'))
		}
	}
	b.WriteString(suffix)
	return b.String(), nil
}

// exactDecimal zwraca dokładny zapis dziesiętny nieujemnej liczby skończonej: część całkowitą i ułamkową.
func exactDecimal(a float64) (string, string) {
	_, exp := math.Frexp(a)
	fracDigits := 0
	if exp < 53 {
		fracDigits = 53 - exp // ułamek binarny o n cyfrach ma dokładnie n cyfr dziesiętnych
		fracDigits = min(fracDigits, 1100)
	}
	// strconv z jawną dokładnością zaokrągla poprawnie, a przy tylu cyfrach nie ma czego zaokrąglać: zapis jest
	// dokładny (sprawdzone na 3 mln liczb wobec math/big, 2026-12-11)
	s := strconv.FormatFloat(a, 'f', fracDigits, 64)
	i, f, _ := strings.Cut(s, ".")
	return i, strings.TrimRight(f, "0")
}

// roundDecimal zaokrągla zapis do n cyfr po przecinku, połowę w górę (liczba jest nieujemna).
func roundDecimal(intPart, frac string, n int) (string, string) {
	if len(frac) <= n {
		return intPart, frac
	}
	up := frac[n] >= '5'
	frac = frac[:n]
	if !up {
		return intPart, frac
	}
	digits := []byte(intPart + frac)
	i := len(digits) - 1
	for ; i >= 0; i-- {
		if digits[i] == '9' {
			digits[i] = '0'
			continue
		}
		digits[i]++
		break
	}
	s := string(digits)
	if i < 0 {
		s = "1" + s
	}
	return s[:len(s)-n], s[len(s)-n:]
}

// formatNumber liczy format-number() z argumentami wyrażenia; el to element arkusza, którego przestrzenie nazw
// rozwijają nazwę formatu.
func (s *Stylesheet) formatNumber(el *xpath.Node, args []xpath.Value) (xpath.Value, error) {
	df := defaultDecimalFormat
	var name qname
	if len(args) == 3 {
		q, err := expandName(el, xpath.ToString(args[2]))
		if err != nil {
			return nil, err
		}
		name = q
	}
	if d, ok := s.decimalFormats[name]; ok {
		df = d
	} else if name.local != "" {
		return nil, &Error{Code: CodeStylesheet, Message: "no xsl:decimal-format named " + name.String()}
	}
	out, err := formatDecimal(xpath.ToNumber(args[0]), xpath.ToString(args[1]), df)
	if err != nil {
		return nil, &Error{Code: CodeStylesheet, Message: err.Error()}
	}
	return out, nil
}
