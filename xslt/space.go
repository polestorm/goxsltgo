package xslt

import (
	"bytes"
	"strings"

	"github.com/polestorm/goxmlgo/xmlchars"
	"github.com/polestorm/goxmlgo/xmlreader"
	"github.com/polestorm/goxpathgo/xpath"
)

const xmlNS = "http://www.w3.org/XML/1998/namespace"

// spaceRule to jeden test nazwy z xsl:strip-space albo xsl:preserve-space (XSLT 1.0 §3.4).
type spaceRule struct {
	space, local string // local "*": dowolna nazwa w przestrzeni space; anyName: dowolna nazwa w ogóle
	anyName      bool
	strip        bool
	prec         int
	priority     float64 // jak dla wzorców (5.5): QName 0, prefiks:* -0.25, * -0.5
	order        int
}

func (c *compiler) spaceDecl(el *xpath.Node, uri string, prec int) error {
	list, ok := el.Attr("", "elements")
	if !ok {
		return c.errAt(CodeStylesheet, uri, el, "xsl:"+el.Local()+" has no elements attribute")
	}
	for _, test := range strings.Fields(list) {
		c.order++
		r := spaceRule{strip: el.Local() == "strip-space", prec: prec, order: c.order}
		switch {
		case test == "*":
			r.anyName, r.priority = true, -0.5
		case strings.HasSuffix(test, ":*"):
			prefix := strings.TrimSuffix(test, ":*")
			ns, found := el.LookupNamespace(prefix)
			if !found || prefix == "" {
				return c.errAt(CodeStylesheet, uri, el, "undeclared namespace prefix in "+strconvQuote(test))
			}
			r.space, r.local, r.priority = ns, "*", -0.25
		default:
			q, err := c.expandQName(el, uri, test)
			if err != nil {
				return err
			}
			if !isNCName(q.local) {
				return c.errAt(CodeStylesheet, uri, el, strconvQuote(test)+" is not a name test")
			}
			r.space, r.local = q.space, q.local
		}
		c.sheet.spaceRules = append(c.sheet.spaceRules, r)
	}
	return nil
}

// stripsIn mówi, czy białe węzły tekstu, których rodzicem jest element o tej nazwie, są usuwane. Wygrywa reguła
// o wyższym pierwszeństwie importu, potem o wyższym priorytecie; przy remisie ostatnia w arkuszu (§3.4 pozwala
// procesorowi tak rozstrzygnąć zamiast błędu). Bez pasującej reguły białe znaki zostają.
func (s *Stylesheet) stripsIn(space, local string) bool {
	var best *spaceRule
	for i := range s.spaceRules {
		r := &s.spaceRules[i]
		if !r.anyName && (r.space != space || (r.local != "*" && r.local != local)) {
			continue
		}
		if best == nil || r.prec > best.prec || r.prec == best.prec && (r.priority > best.priority ||
			r.priority == best.priority && r.order > best.order) {
			best = r
		}
	}
	return best != nil && best.strip
}

// stripFilter usuwa ze strumienia tokenów białe węzły tekstu (§3.4): węzeł tekstu złożony wyłącznie z białych
// znaków, którego rodzic ma nazwę z regułą usuwania i nie leży pod xml:space="preserve" (bez bliższego
// xml:space="default"). Węzeł tekstu modelu XPath może powstać z kilku tokenów (tekst, CDATA), więc tokeny
// tekstu czekają w kolejce do pierwszego tokenu innego rodzaju.
type stripFilter struct {
	src   xmlreader.TokenReader
	s     *Stylesheet
	stack []bool // dla każdego otwartego elementu: czy usuwać w nim białe węzły tekstu
	keep  []bool // xml:space="preserve" w zasięgu
	cache map[xmlreader.Name]bool
	queue []xmlreader.Token // tokeny tekstu jednego węzła (dane skopiowane)
	white bool              // wszystkie tokeny w kolejce to białe znaki
	out   []xmlreader.Token // tokeny do oddania, po kolei
	err   error
}

func (f *stripFilter) strips(n xmlreader.Name) bool {
	n.Prefix = ""
	v, ok := f.cache[n]
	if !ok {
		v = f.s.stripsIn(n.Space, n.Local)
		f.cache[n] = v
	}
	return v
}

func (f *stripFilter) Next() (xmlreader.Token, error) {
	for {
		if len(f.out) > 0 {
			t := f.out[0]
			f.out = f.out[1:]
			return t, nil
		}
		if f.err != nil {
			return xmlreader.Token{}, f.err
		}
		t, err := f.src.Next()
		if err != nil {
			f.err = err
			f.flush()
			continue
		}
		if t.Kind == xmlreader.KindText && len(f.stack) > 0 {
			if len(f.queue) == 0 {
				f.white = true
			}
			t.Data = bytes.Clone(t.Data)
			f.white = f.white && t.Whitespace
			f.queue = append(f.queue, t)
			continue
		}
		f.flush()
		switch t.Kind {
		case xmlreader.KindStartElement:
			keep := len(f.keep) > 0 && f.keep[len(f.keep)-1]
			for _, a := range t.Attrs {
				if a.Name.Space == xmlNS && a.Name.Local == "space" {
					switch a.Value {
					case "preserve":
						keep = true
					case "default":
						keep = false
					}
				}
			}
			f.keep = append(f.keep, keep)
			f.stack = append(f.stack, !keep && f.strips(t.Name))
		case xmlreader.KindEndElement:
			if n := len(f.stack); n > 0 {
				f.stack, f.keep = f.stack[:n-1], f.keep[:n-1]
			}
		}
		f.out = append(f.out, t)
	}
}

// flush oddaje albo odrzuca tokeny jednego węzła tekstu.
func (f *stripFilter) flush() {
	if len(f.queue) == 0 {
		return
	}
	if !(f.white && len(f.stack) > 0 && f.stack[len(f.stack)-1]) {
		f.out = append(f.out, f.queue...)
	}
	f.queue = f.queue[:0]
}

// readSource czyta dokument źródłowy (także z document()), z usuwaniem białych znaków, gdy arkusz ma
// xsl:strip-space. Zwraca też czytnik: unparsed-entity-uri() pyta go potem o encje nieparsowane (12.4).
// Przekształcenie trzyma go do swojego końca; filtr, który by sprawdzał, czy dokument ma DTD, kosztował 6%
// czasu FA(3) na kopiowaniu tokenów.
func (s *Stylesheet) readSource(src []byte, uri string, seq int) (*xpath.Document, *xmlreader.Reader, error) {
	r := xmlreader.New(bytes.NewReader(src), xmlreader.Options{})
	var tr xmlreader.TokenReader = r
	if s.anyStrip() {
		tr = &stripFilter{src: r, s: s, cache: map[xmlreader.Name]bool{}}
	}
	d, err := xpath.ReadDocument(tr, xpath.ParseOptions{URI: uri, Sequence: seq})
	if err != nil {
		return nil, nil, parseErr(err, uri)
	}
	return d, r, nil
}

func (s *Stylesheet) anyStrip() bool {
	for _, r := range s.spaceRules {
		if r.strip {
			return true
		}
	}
	return false
}

// isNCName: nazwa bez dwukropka według Namespaces in XML.
func isNCName(s string) bool {
	for i, r := range s {
		if r == ':' || !xmlchars.IsNameChar5(r) || i == 0 && !xmlchars.IsNameStart5(r) {
			return false
		}
	}
	return s != ""
}
