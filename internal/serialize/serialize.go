// Package serialize zapisuje drzewo wyniku metodą xml, html albo text (XSLT 1.0, rozdz. 16). Szczegóły, których
// rekomendacja nie ustala (kolejność deklaracji, zakończenie pliku, wcięcia), są dobrane tak, żeby wynik zgadzał
// się z xsltproc uruchamianym jako czarna skrzynka (ADR 0002); każdy taki wybór ma test na korpusie.
package serialize

import (
	"bufio"
	"github.com/polestorm/goxpathgo/xpath"
	"io"
	"strings"
)

// Settings to ustawienia xsl:output po scaleniu.
type Settings struct {
	Method            string // xml, html, text
	Version, Encoding string
	// EncodingSet: atrybut encoding był w xsl:output (xsltproc pisze go wtedy w deklaracji XML)
	EncodingSet                  bool
	OmitXMLDecl                  bool
	Standalone                   string
	DoctypePublic, DoctypeSystem string
	Indent                       bool
	MediaType                    string
}

// Write zapisuje dzieci korzenia drzewa wyniku.
func Write(w io.Writer, root *xpath.Node, s Settings) error {
	bw := bufio.NewWriter(w)
	switch s.Method {
	case "html":
		writeHTML(bw, root, s)
	case "text":
		for n := root.FirstChild(); n != nil; n = n.NextSibling() {
			bw.WriteString(n.StringValue())
		}
	default:
		writeXML(bw, root, s)
	}
	return bw.Flush()
}

// scope to przestrzenie nazw zadeklarowane w zapisanym już wyniku (prefiks → URI), dla bieżącego elementu.
type scope map[string]string

// declarations zwraca deklaracje, które trzeba zapisać na elemencie, i zasięg dla jego dzieci: przestrzenie
// z węzłów przestrzeni nazw elementu (Decls), przestrzeń jego nazwy i nazw atrybutów, jeśli w zasięgu jej nie ma.
func declarations(n *xpath.Node, parent scope) ([][2]string, scope) {
	var out [][2]string
	sc := parent
	need := func(prefix, uri string) {
		if prefix == "xml" {
			return
		}
		cur, ok := sc[prefix]
		if ok && cur == uri {
			return
		}
		if !ok && uri == "" {
			return // przestrzeń domyślna nie jest związana — nic do odwiązywania
		}
		if len(out) == 0 {
			sc = make(scope, len(parent)+2)
			for k, v := range parent {
				sc[k] = v
			}
		}
		for i := range out {
			if out[i][0] == prefix {
				return // pierwszy wiązanie prefiksu na elemencie wygrywa
			}
		}
		sc[prefix] = uri
		out = append(out, [2]string{prefix, uri})
	}
	for _, d := range n.DeclaredNamespaces() {
		need(d.Prefix, d.URI)
	}
	need(n.Prefix(), n.Space())
	for i := range n.NumAttrs() {
		a := n.AttrAt(i)
		if a.Space() != "" {
			need(a.Prefix(), a.Space())
		}
	}
	return out, sc
}

func writeDecl(w *bufio.Writer, d [2]string) {
	if d[0] == "" {
		w.WriteString(` xmlns="`)
	} else {
		w.WriteString(" xmlns:" + d[0] + `="`)
	}
	escapeAttr(w, d[1])
	w.WriteByte('"')
}

func qname(n *xpath.Node) string {
	if n.Prefix() == "" {
		return n.Local()
	}
	return n.Prefix() + ":" + n.Local()
}

// documentElementName zwraca nazwę pierwszego elementu wyniku (dla DOCTYPE).
func documentElementName(root *xpath.Node) string {
	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == xpath.KindElement {
			return qname(c)
		}
	}
	return ""
}

func writeDoctype(w *bufio.Writer, root *xpath.Node, s Settings, html bool) {
	name := documentElementName(root)
	if html && name == "" {
		name = "html"
	}
	if s.DoctypeSystem == "" && !(html && s.DoctypePublic != "") {
		return
	}
	if name == "" {
		return
	}
	w.WriteString("<!DOCTYPE " + name)
	switch {
	case s.DoctypePublic != "":
		w.WriteString(` PUBLIC "` + s.DoctypePublic + `"`)
		if s.DoctypeSystem != "" {
			w.WriteString(` "` + s.DoctypeSystem + `"`)
		}
	default:
		w.WriteString(` SYSTEM "` + s.DoctypeSystem + `"`)
	}
	w.WriteString(">")
	if html {
		w.WriteByte('\n') // xsltproc: po DOCTYPE nowy wiersz w html, w xml nie
	}
}

func escapeText(w *bufio.Writer, s string) {
	last := 0
	for i := 0; i < len(s); i++ {
		var rep string
		switch s[i] {
		case '&':
			rep = "&amp;"
		case '<':
			rep = "&lt;"
		case '>':
			rep = "&gt;"
		case '\r':
			rep = "&#13;"
		default:
			continue
		}
		w.WriteString(s[last:i])
		w.WriteString(rep)
		last = i + 1
	}
	w.WriteString(s[last:])
}

func escapeAttr(w *bufio.Writer, s string) {
	last := 0
	for i := 0; i < len(s); i++ {
		var rep string
		switch s[i] {
		case '&':
			rep = "&amp;"
		case '<':
			rep = "&lt;"
		case '>':
			rep = "&gt;"
		case '"':
			rep = "&quot;"
		case '\n':
			rep = "&#10;"
		case '\r':
			rep = "&#13;"
		case '\t':
			rep = "&#9;"
		default:
			continue
		}
		w.WriteString(s[last:i])
		w.WriteString(rep)
		last = i + 1
	}
	w.WriteString(s[last:])
}

// --- xml ---

func writeXML(w *bufio.Writer, root *xpath.Node, s Settings) {
	if !s.OmitXMLDecl {
		v := s.Version
		if v == "" || v == "4.01" || v == "4.0" {
			v = "1.0"
		}
		w.WriteString(`<?xml version="` + v + `"`)
		if s.EncodingSet {
			w.WriteString(` encoding="` + s.Encoding + `"`)
		}
		if s.Standalone != "" {
			w.WriteString(` standalone="` + s.Standalone + `"`)
		}
		w.WriteString("?>\n")
	}
	writeDoctype(w, root, s, false)
	x := &xmlWriter{w: w, indent: s.Indent}
	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		x.node(c, scope{}, 0)
	}
}

type xmlWriter struct {
	w      *bufio.Writer
	indent bool
}

func (x *xmlWriter) node(n *xpath.Node, sc scope, depth int) {
	w := x.w
	switch n.Kind() {
	case xpath.KindText:
		escapeText(w, n.Value())
	case xpath.KindComment:
		w.WriteString("<!--" + n.Value() + "-->")
	case xpath.KindProcInst:
		w.WriteString("<?" + n.Local())
		if n.Value() != "" {
			w.WriteString(" " + n.Value())
		}
		w.WriteString("?>")
	case xpath.KindElement:
		decls, inner := declarations(n, sc)
		w.WriteString("<" + qname(n))
		for _, d := range decls {
			writeDecl(w, d)
		}
		for i := range n.NumAttrs() {
			a := n.AttrAt(i)
			w.WriteString(" " + qname(a) + `="`)
			escapeAttr(w, a.Value())
			w.WriteByte('"')
		}
		if n.NumChildren() == 0 {
			w.WriteString("/>")
			return
		}
		w.WriteByte('>')
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			x.node(c, inner, depth+1)
		}
		w.WriteString("</" + qname(n) + ">")
	}
}

// --- html ---

// htmlEmpty to elementy HTML 4.01 bez znacznika końcowego (16.2).
var htmlEmpty = map[string]bool{
	"area": true, "base": true, "basefont": true, "br": true, "col": true, "frame": true, "hr": true,
	"img": true, "input": true, "isindex": true, "link": true, "meta": true, "param": true,
}

// htmlBoolean to atrybuty logiczne HTML 4.01 zapisywane w postaci skróconej.
var htmlBoolean = map[string]bool{
	"checked": true, "compact": true, "declare": true, "defer": true, "disabled": true, "ismap": true,
	"multiple": true, "nohref": true, "noresize": true, "noshade": true, "nowrap": true, "readonly": true,
	"selected": true,
}

// htmlRaw to elementy, których tekstu nie escapujemy (16.2).
var htmlRaw = map[string]bool{"script": true, "style": true}

func writeHTML(w *bufio.Writer, root *xpath.Node, s Settings) {
	writeDoctype(w, root, s, true)
	h := &htmlWriter{w: w, s: s}
	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		h.node(c, scope{}, false)
	}
	w.WriteByte('\n')
}

type htmlWriter struct {
	w *bufio.Writer
	s Settings
}

func isHTML(n *xpath.Node) bool { return n.Kind() == xpath.KindElement && n.Space() == "" }

func (h *htmlWriter) node(n *xpath.Node, sc scope, raw bool) {
	w := h.w
	switch n.Kind() {
	case xpath.KindText:
		if raw {
			w.WriteString(n.Value())
		} else {
			escapeHTMLText(w, n.Value())
		}
	case xpath.KindComment:
		w.WriteString("<!--" + n.Value() + "-->")
	case xpath.KindProcInst:
		w.WriteString("<?" + n.Local())
		if n.Value() != "" {
			w.WriteString(" " + n.Value())
		}
		w.WriteString(">")
	case xpath.KindElement:
		lname := strings.ToLower(n.Local())
		decls, inner := declarations(n, sc)
		w.WriteString("<" + qname(n))
		for _, d := range decls {
			writeDecl(w, d)
		}
		for i := range n.NumAttrs() {
			a := n.AttrAt(i)
			an := qname(a)
			if isHTML(n) && a.Space() == "" && htmlBoolean[strings.ToLower(a.Local())] {
				w.WriteString(" " + an)
				continue
			}
			w.WriteString(" " + an + "=")
			v := a.Value()
			if isHTML(n) && a.Space() == "" && isURIAttr(lname, strings.ToLower(a.Local())) {
				v = escapeURI(strings.TrimLeft(v, " \t\r\n"))
			}
			writeHTMLAttrValue(w, v)
		}
		w.WriteByte('>')
		if isHTML(n) && lname == "head" {
			w.WriteString(`<meta http-equiv="Content-Type" content="` + h.contentType() + `">`)
		}
		if isHTML(n) && htmlEmpty[lname] && n.NumChildren() == 0 {
			return
		}
		childRaw := isHTML(n) && htmlRaw[lname]
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			if isHTML(n) && lname == "head" && isMeta(c) {
				continue // xsltproc zastępuje własny meta Content-Type
			}
			h.node(c, inner, childRaw)
		}
		w.WriteString("</" + qname(n) + ">")
	}
}

func (h *htmlWriter) contentType() string {
	mt := h.s.MediaType
	if mt == "" {
		mt = "text/html"
	}
	return mt + "; charset=" + h.s.Encoding
}

func isMeta(n *xpath.Node) bool {
	if !isHTML(n) || !strings.EqualFold(n.Local(), "meta") {
		return false
	}
	v, _ := n.Attr("", "http-equiv")
	return strings.EqualFold(v, "Content-Type")
}

func escapeHTMLText(w *bufio.Writer, s string) {
	last := 0
	for i := 0; i < len(s); i++ {
		var rep string
		switch s[i] {
		case '&':
			rep = "&amp;"
		case '<':
			rep = "&lt;"
		case '>':
			rep = "&gt;"
		default:
			continue
		}
		w.WriteString(s[last:i])
		w.WriteString(rep)
		last = i + 1
	}
	w.WriteString(s[last:])
}

// isURIAttr: atrybuty, których wartość xsltproc zapisuje jako URI (16.2: znaki spoza ASCII jako %HH; zakres
// atrybutów i znaków ustalony z obserwacji wyjścia xsltproc, testdata/cases/html-attrs.xsl).
func isURIAttr(elem, attr string) bool {
	switch attr {
	case "href", "src", "action":
		return true
	case "name":
		return elem == "a"
	}
	return false
}

// uriKeep: znaki ASCII, których escapeURI nie koduje.
const uriKeep = "-_.!~*'()@/:=?;#%&,+<>"

func escapeURI(s string) string {
	var b strings.Builder
	const hex = "0123456789ABCDEF"
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(uriKeep, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// writeHTMLAttrValue zapisuje wartość atrybutu w cudzysłowach: & < > jako encje; wartość z " i bez ' idzie
// w apostrofach bez escapowania ", inaczej w cudzysłowach z &quot; (jak xsltproc).
func writeHTMLAttrValue(w *bufio.Writer, s string) {
	quote := byte('"')
	if strings.IndexByte(s, '"') >= 0 && strings.IndexByte(s, '\'') < 0 {
		quote = '\''
	}
	w.WriteByte(quote)
	last := 0
	for i := 0; i < len(s); i++ {
		var rep string
		switch s[i] {
		case '&':
			rep = "&amp;"
		case '<':
			rep = "&lt;"
		case '>':
			rep = "&gt;"
		case '"':
			if quote == '\'' {
				continue
			}
			rep = "&quot;"
		default:
			continue
		}
		w.WriteString(s[last:i])
		w.WriteString(rep)
		last = i + 1
	}
	w.WriteString(s[last:])
	w.WriteByte(quote)
}
