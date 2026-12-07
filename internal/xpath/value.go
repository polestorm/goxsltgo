package xpath

import (
	"math"
	"strconv"
	"strings"

	"github.com/polestorm/goxsltgo/internal/tree"
)

// Value to wartość wyrażenia: NodeSet, bool, float64, string albo *Fragment (fragment drzewa wyniku, XSLT 1.0,
// 11.1).
type Value any

// NodeSet to zbiór węzłów w kolejności dokumentu, bez powtórzeń.
type NodeSet []*tree.Node

// Fragment to fragment drzewa wyniku: korzeń drzewa zbudowanego przez treść xsl:variable albo xsl:param. Jako
// napis i liczba zachowuje się jak zbiór z jednym węzłem korzenia, jako wartość logiczna jest zawsze prawdą.
type Fragment struct{ Root *tree.Node }

// ToString zamienia wartość na napis (XPath 4.2, funkcja string()).
func ToString(v Value) string {
	switch x := v.(type) {
	case string:
		return x
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		return NumberToString(x)
	case NodeSet:
		if len(x) == 0 {
			return ""
		}
		return x[0].StringValue()
	case *Fragment:
		return x.Root.StringValue()
	}
	return ""
}

// NumberToString zapisuje liczbę według XPath 4.2: bez wykładnika, liczba całkowita bez kropki, -0 jako 0.
func NumberToString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// ToNumber zamienia wartość na liczbę (XPath 4.4, funkcja number()).
func ToNumber(v Value) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case bool:
		if x {
			return 1
		}
		return 0
	default:
		return StringToNumber(ToString(v))
	}
}

// StringToNumber czyta napis według produkcji Number z XPath 4.4: opcjonalne białe znaki, minus, cyfry
// z kropką; wszystko inne daje NaN.
func StringToNumber(s string) float64 {
	s = strings.Trim(s, " \t\r\n")
	t := s
	if strings.HasPrefix(t, "-") {
		t = t[1:]
	}
	if t == "" || t == "." {
		return math.NaN()
	}
	dot := false
	for i := 0; i < len(t); i++ {
		c := t[i]
		switch {
		case c >= '0' && c <= '9':
		case c == '.' && !dot:
			dot = true
		default:
			return math.NaN()
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return math.NaN()
	}
	return f
}

// ToBool zamienia wartość na wartość logiczną (XPath 4.3, funkcja boolean()).
func ToBool(v Value) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0 && !math.IsNaN(x)
	case string:
		return x != ""
	case NodeSet:
		return len(x) > 0
	case *Fragment:
		return true
	}
	return false
}
