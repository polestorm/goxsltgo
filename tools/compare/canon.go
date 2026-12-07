package main

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

// normalize to porównanie warstwy 3 z tools/oracle (ADR 0002): każdy ciąg białych znaków XML staje się
// jedną spacją, a spacja będąca jedynym znakiem między '>' i '<' znika. Kopia Normalize z tools/oracle,
// bo tamten moduł to program (package main); test pilnuje, że obie dają to samo na próbkach.
func normalize(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); i++ {
		c := b[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			j := i
			for j < len(b) && (b[j] == ' ' || b[j] == '\t' || b[j] == '\r' || b[j] == '\n') {
				j++
			}
			betweenTags := len(out) > 0 && out[len(out)-1] == '>' && j < len(b) && b[j] == '<'
			if !betweenTags {
				out = append(out, ' ')
			}
			i = j - 1
			continue
		}
		out = append(out, c)
	}
	return out
}

// booleanAttrs to atrybuty logiczne HTML 4.01; `checked` i `checked="checked"` znaczą to samo.
var booleanAttrs = map[string]bool{
	"checked": true, "compact": true, "declare": true, "defer": true, "disabled": true, "ismap": true,
	"multiple": true, "nohref": true, "noresize": true, "noshade": true, "nowrap": true, "readonly": true,
	"selected": true,
}

// canonical zapisuje stronę HTML po parsowaniu parserem HTML5 (golang.org/x/net/html) tak, żeby różnice
// zapisu, które nie zmieniają strony, znikły:
//   - pomijamy <meta http-equiv> (XSLT 1.0 §16.2 każe procesorowi go dodać, nie wszyscy dodają),
//   - pomijamy atrybuty xmlns i xmlns:*,
//   - atrybuty sortujemy, białe znaki w wartościach i tekście zwijamy, U+00A0 liczymy jako spację,
//   - atrybut logiczny z wartością równą nazwie liczymy jak atrybut bez wartości.
//
// textOnly zostawia sam widoczny tekst (bez style i script), w kolejności dokumentu.
func canonical(b []byte, textOnly bool) string {
	n, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return "parse error: " + err.Error()
	}
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		switch n.Type {
		case html.ElementNode:
			if n.Data == "meta" {
				for _, a := range n.Attr {
					if strings.EqualFold(a.Key, "http-equiv") {
						return
					}
				}
			}
			if textOnly && (n.Data == "style" || n.Data == "script") {
				return
			}
			if !textOnly {
				var as []string
				for _, a := range n.Attr {
					if a.Key == "xmlns" || strings.HasPrefix(a.Key, "xmlns:") || a.Namespace == "xmlns" {
						continue
					}
					v := strings.Join(strings.Fields(a.Val), " ")
					if booleanAttrs[a.Key] && strings.EqualFold(v, a.Key) {
						v = ""
					}
					as = append(as, a.Key+"="+v)
				}
				sort.Strings(as)
				sb.WriteString("<" + n.Data + " " + strings.Join(as, " ") + ">")
			}
		case html.TextNode:
			t := strings.Join(strings.Fields(strings.ReplaceAll(n.Data, " ", " ")), " ")
			if t != "" {
				sb.WriteString(t + "|")
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		if n.Type == html.ElementNode && !textOnly {
			sb.WriteString("</" + n.Data + ">")
		}
	}
	walk(n)
	return sb.String()
}

// textRuns liczy kawałki widocznego tekstu, do opisu wyniku, gdy tekst się różni.
func textRuns(b []byte) int {
	return strings.Count(canonical(b, true), "|")
}

// describeDiff opisuje pierwszą różnicę na najsłabszym poziomie, na którym wynik odbiega od wyroczni:
// widoczny tekst, potem drzewo, potem zapis po normalizacji.
func describeDiff(got, want []byte, r result) string {
	switch {
	case !r.text:
		return "text: " + firstDiff(canonical(got, true), canonical(want, true))
	case !r.dom:
		return "dom: " + firstDiff(canonical(got, false), canonical(want, false))
	case !r.layer3:
		return "layer 3: " + firstDiff(string(normalize(got)), string(normalize(want)))
	}
	return ""
}

// firstDiff pokazuje okolicę pierwszego różniącego się znaku w obu napisach.
func firstDiff(got, want string) string {
	i := 0
	for i < len(got) && i < len(want) && got[i] == want[i] {
		i++
	}
	from := max(0, i-30)
	clip := func(s string) string {
		end := min(len(s), i+50)
		if from > end {
			return ""
		}
		return strings.ToValidUTF8(s[from:end], "")
	}
	return fmt.Sprintf("got %q, oracle %q", clip(got), clip(want))
}
