package xslt

import (
	"strconv"
	"strings"

	"github.com/polestorm/goxpathgo/xpath"
)

// Tryb zgodności w przód (XSLT 1.0, 2.5), elementy rozszerzeń i xsl:fallback (14.1, 15) oraz funkcje
// function-available() i element-available() (15).

// forwards mówi, czy element arkusza jest w trybie zgodności w przód: decyduje najbliższy przodek albo on sam
// z atrybutem wersji (version na xsl:stylesheet, xsl:version na elemencie wynikowym) różnej od 1.0.
func forwards(el *xpath.Node) bool {
	for e := el; e != nil && e.Kind() == xpath.KindElement; e = e.Parent() {
		var v string
		var ok bool
		if e.Space() == xslNS {
			if e.Local() == "stylesheet" || e.Local() == "transform" {
				v, ok = e.Attr("", "version")
			}
		} else {
			v, ok = e.Attr(xslNS, "version")
		}
		if ok {
			return xpath.StringToNumber(strings.TrimSpace(v)) != 1
		}
	}
	return false
}

// isExtension mówi, czy element spoza XSLT jest elementem rozszerzenia: jego przestrzeń wskazuje
// extension-element-prefixes na xsl:stylesheet albo xsl:extension-element-prefixes na nim samym lub przodku
// (14.1). Prefiks bez wiązania to błąd arkusza.
func (c *compiler) isExtension(el *xpath.Node, uri string) (bool, error) {
	found := false
	for e := el; e != nil && e.Kind() == xpath.KindElement; e = e.Parent() {
		var v string
		var ok bool
		if e.Space() == xslNS {
			if e.Local() != "stylesheet" && e.Local() != "transform" {
				continue
			}
			v, ok = e.Attr("", "extension-element-prefixes")
		} else {
			v, ok = e.Attr(xslNS, "extension-element-prefixes")
		}
		if !ok {
			continue
		}
		for _, p := range strings.Fields(v) {
			if p == "#default" {
				p = ""
			}
			u, bound := e.LookupNamespace(p)
			if !bound || u == "" {
				name := p
				if name == "" {
					name = "#default"
				}
				return false, c.errAt(CodeStylesheet, uri, e, "extension-element-prefixes: prefix "+strconv.Quote(name)+" is not declared")
			}
			if u == el.Space() {
				found = true
			}
		}
	}
	return found, nil
}

// fallback kompiluje element, którego procesor nie zna (element rozszerzenia albo nieznany element XSLT
// w trybie zgodności w przód): wykonanie daje kolejno treść każdego dziecka xsl:fallback, a bez nich błąd
// xslt-unsupported, ale dopiero gdy element jest wykonywany (15). Reszty treści i atrybutów nie czytamy.
func (c *compiler) fallback(el *xpath.Node, uri string) (instr, error) {
	in := &fallbackInstr{name: el.QName(), uri: uri, el: el}
	for ch := el.FirstChild(); ch != nil; ch = ch.NextSibling() {
		if ch.Kind() != xpath.KindElement || ch.Space() != xslNS || ch.Local() != "fallback" {
			continue
		}
		body, err := c.children(ch, uri)
		if err != nil {
			return nil, err
		}
		in.bodies = append(in.bodies, body)
	}
	return in, nil
}

type fallbackInstr struct {
	name   string
	bodies [][]instr
	uri    string
	el     *xpath.Node
}

func (in *fallbackInstr) exec(f *frame, out *builder) error {
	if in.bodies == nil {
		e := &Error{Code: CodeUnsupported, URI: in.uri, Message: in.name + " is not available and has no xsl:fallback"}
		e.Line, e.Column = in.el.Line(), in.el.Column()
		return e
	}
	for _, b := range in.bodies {
		if err := execSeq(b, f, out); err != nil {
			return err
		}
	}
	return nil
}

// deferredNS to przestrzeń funkcji, która zgłasza odłożony błąd wyrażenia; arkusz jej nie zobaczy, bo prefiks
// wiąże tylko deferredResolver.
const deferredNS = "urn:goxsltgo:deferred-error"

type deferredResolver struct{}

func (deferredResolver) LookupNamespace(prefix string) (string, bool) {
	if prefix == "e" {
		return deferredNS, true
	}
	return "", false
}

// deferred zamienia błąd kompilacji wyrażenia w trybie zgodności w przód na wyrażenie, które zgłasza ten błąd
// dopiero przy obliczeniu (2.5).
func deferred(err *Error) (*xpath.Expr, error) {
	return xpath.Compile("e:fail()", xpath.CompileOptions{
		Namespaces: deferredResolver{},
		Functions: map[xpath.Name]*xpath.Function{{Space: deferredNS, Local: "fail"}: {Call: func(*xpath.Context, []xpath.Value) (xpath.Value, error) {
			return nil, err
		}}},
	})
}

// extensionCall mówi, czy błąd kompilacji wyrażenia to wywołanie nieznanej funkcji z prefiksem, czyli funkcji
// rozszerzenia (14.2). Nazwę bierzemy z wyrażenia od miejsca błędu do nawiasu.
func extensionCall(err error) bool {
	xe, ok := err.(*xpath.Error)
	if !ok || xe.Code != xpath.CodeUnknownFunction || xe.Offset < 0 || xe.Offset > len(xe.Expr) {
		return false
	}
	name, _, _ := strings.Cut(xe.Expr[xe.Offset:], "(")
	return strings.Contains(name, ":")
}

// xpathCore to 27 funkcji biblioteki rdzenia XPath 1.0 (rozdz. 4).
var xpathCore = map[string]bool{
	"last": true, "position": true, "count": true, "id": true, "local-name": true, "namespace-uri": true,
	"name": true, "string": true, "concat": true, "starts-with": true, "contains": true,
	"substring-before": true, "substring-after": true, "substring": true, "string-length": true,
	"normalize-space": true, "translate": true, "boolean": true, "not": true, "true": true, "false": true,
	"lang": true, "number": true, "sum": true, "floor": true, "ceiling": true, "round": true,
}

// xsltAvailable to funkcje XSLT 1.0 (12, 15); goxsltgo ma wszystkie.
var xsltAvailable = map[string]bool{
	"document": true, "key": true, "format-number": true, "current": true, "generate-id": true,
	"unparsed-entity-uri": true,
	"system-property":     true, "function-available": true, "element-available": true,
}

// xsltInstructions to instrukcje XSLT 1.0 (elementy z kategorii „instruction”, dodatek B); xsl:sort, xsl:when,
// xsl:param i podobne nie są instrukcjami.
var xsltInstructions = map[string]bool{
	"apply-imports": true, "apply-templates": true, "attribute": true, "call-template": true, "choose": true,
	"comment": true, "copy": true, "copy-of": true, "element": true, "fallback": true, "for-each": true,
	"if": true, "message": true, "number": true, "processing-instruction": true, "text": true,
	"value-of": true, "variable": true,
}

// availableName rozwija QName z argumentu function-available(), element-available() i system-property()
// przestrzeniami nazw elementu arkusza (15). Napis, który nie jest QName, daje ok=false (jak xsltproc);
// prefiks bez wiązania to błąd.
func availableName(el *xpath.Node, v xpath.Value) (q qname, ok bool, err error) {
	q, err = expandName(el, xpath.ToString(v))
	if err != nil {
		if e, isErr := err.(*Error); isErr && e.Code == CodeStylesheet {
			return qname{}, false, nil
		}
		return qname{}, false, err
	}
	return q, true, nil
}
