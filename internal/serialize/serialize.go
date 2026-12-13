// Package serialize zapisuje drzewo wyniku metodą xml, html albo text (XSLT 1.0, rozdz. 16). Szczegóły, których
// rekomendacja nie ustala (kolejność deklaracji, zakończenie pliku, wcięcia), są dobrane tak, żeby wynik zgadzał
// się z xsltproc uruchamianym jako czarna skrzynka (ADR 0002); każdy taki wybór ma test na korpusie.
package serialize

import (
	"bufio"
	"github.com/polestorm/goxpathgo/xpath"
	"io"
	"strconv"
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
	// IndentNo: indent="no" wprost; xsltproc pisze wtedy w metodzie xml wynik bez nowych wierszy po węzłach
	// najwyższego poziomu i bez nowego wiersza na końcu
	IndentNo  bool
	MediaType string
	// CDATA: elementy z cdata-section-elements (przestrzeń, nazwa lokalna); ich dzieci tekstowe metoda xml
	// zapisuje jako sekcje CDATA
	CDATA map[[2]string]bool
}

// RawMarker to cel instrukcji przetwarzania, która otacza tekst z disable-output-escaping (16.4). Pusty cel nie
// jest nazwą, więc arkusz ani dokument takiej instrukcji nie utworzy; zapis jej nie wypisuje, tylko przełącza
// escapowanie tekstu.
const RawMarker = ""

func isRawMarker(n *xpath.Node) bool { return n.Kind() == xpath.KindProcInst && n.Local() == RawMarker }

// Write zapisuje dzieci korzenia drzewa wyniku.
func Write(w io.Writer, root *xpath.Node, s Settings) error {
	enc, ok := LookupEncoding(s.Encoding)
	if !ok {
		enc = nil // kodowanie sprawdza kompilacja arkusza; tu UTF-8 jak w 16.1
	}
	bw := &writer{b: bufio.NewWriter(w), enc: enc}
	if enc != nil && enc.utf16 {
		bw.b.WriteString("\xFF\xFE") // znacznik kolejności bajtów, little-endian jak xsltproc
	}
	switch s.Method {
	case "html":
		writeHTML(bw, root, s)
	case "text":
		// 16.3: wartość tekstowa wyniku, czyli tylko węzły tekstu (komentarze i instrukcje przetwarzania na
		// najwyższym poziomie nie mają w niej udziału); znak spoza kodowania to błąd
		for n := root.FirstChild(); n != nil; n = n.NextSibling() {
			if k := n.Kind(); k == xpath.KindComment || k == xpath.KindProcInst {
				continue
			}
			bw.strict(n.StringValue(), "text output")
		}
	default:
		writeXML(bw, root, s)
	}
	if bw.err != nil {
		return bw.err
	}
	return bw.b.Flush()
}

// scope to przestrzenie nazw zadeklarowane w zapisanym już wyniku (prefiks → URI), dla bieżącego elementu.
type scope map[string]string

// names to nazwy elementu i jego atrybutów do zapisu, po poprawkach prefiksów (attrs nil: nazwy z węzłów).
type names struct {
	elem  string
	attrs []string
}

func (nm names) attr(n *xpath.Node, i int) string {
	if nm.attrs != nil {
		return nm.attrs[i]
	}
	return qname(n.AttrAt(i))
}

// declarations zwraca deklaracje, które trzeba zapisać na elemencie, zasięg dla jego dzieci i nazwy do zapisu:
// przestrzenie z węzłów przestrzeni nazw elementu (Decls), przestrzeń jego nazwy i nazw atrybutów, jeśli
// w zasięgu jej nie ma. Prefiks w wyniku bywa niezgodny z przestrzenią (7.1.2, 7.1.3: procesor może go
// zmienić): element bez przestrzeni traci prefiks, atrybut w przestrzeni bez prefiksu albo z prefiksem
// związanym na tym elemencie inaczej dostaje prefiks już związany z jego przestrzenią albo nowy ns_N, a atrybut
// bez przestrzeni traci prefiks. Węzeł przestrzeni nazw sprzeczny z nazwą elementu przegrywa.
func declarations(n *xpath.Node, parent scope) ([][2]string, scope, names) {
	var out [][2]string
	sc := parent
	// need wiąże prefiks z przestrzenią; false, gdy prefiks jest już związany na tym elemencie inaczej
	need := func(prefix, uri string) bool {
		if prefix == "xml" {
			return true
		}
		if u, ok := boundHere(out, prefix); ok {
			return u == uri
		}
		cur, ok := sc[prefix]
		if ok && cur == uri {
			return true
		}
		if !ok && uri == "" {
			return true // przestrzeń domyślna nie jest związana — nic do odwiązywania
		}
		if len(out) == 0 {
			sc = make(scope, len(parent)+2)
			for k, v := range parent {
				sc[k] = v
			}
		}
		sc[prefix] = uri
		out = append(out, [2]string{prefix, uri})
		return true
	}
	ep, es := n.Prefix(), n.Space()
	if es == "" {
		ep = "" // element bez przestrzeni nie może mieć prefiksu
	}
	for _, d := range n.DeclaredNamespaces() {
		if d.Prefix == ep && d.URI != es {
			continue // nazwa elementu ma pierwszeństwo przed sprzecznym węzłem przestrzeni nazw
		}
		need(d.Prefix, d.URI)
	}
	need(ep, es)
	nm := names{elem: n.Local()}
	if ep != "" {
		nm.elem = ep + ":" + n.Local()
	}
	for i := range n.NumAttrs() {
		a := n.AttrAt(i)
		p, u := a.Prefix(), a.Space()
		switch {
		case u == "":
			if p == "" {
				continue
			}
			p = ""
		case p == "xml":
			continue
		case p != "" && need(p, u):
			continue
		default:
			p = attrPrefix(p, u, out, sc, need)
		}
		if nm.attrs == nil {
			nm.attrs = make([]string, n.NumAttrs()) // puste pola wypełnia pętla niżej
		}
		if p == "" {
			nm.attrs[i] = a.Local()
		} else {
			nm.attrs[i] = p + ":" + a.Local()
		}
	}
	if nm.attrs != nil {
		for i := range n.NumAttrs() {
			if nm.attrs[i] == "" {
				nm.attrs[i] = qname(n.AttrAt(i))
			}
		}
	}
	return out, sc, nm
}

// boundHere zwraca przestrzeń, z którą prefiks jest związany deklaracją na tym elemencie.
func boundHere(out [][2]string, prefix string) (string, bool) {
	for _, d := range out {
		if d[0] == prefix {
			return d[1], true
		}
	}
	return "", false
}

// attrPrefix wybiera prefiks dla atrybutu w przestrzeni uri, gdy jego własny nie pasuje: prefiks związany już
// z tą przestrzenią na elemencie, a gdy takiego nie ma, nowy <prefiks>_N albo ns_N dla nazwy bez prefiksu (jak
// xsltproc, czarna skrzynka; prefiksów z zasięgu przodków nie bierzemy).
func attrPrefix(prefix, uri string, out [][2]string, sc scope, need func(string, string) bool) string {
	for _, d := range out {
		if d[0] != "" && d[1] == uri {
			return d[0]
		}
	}
	base := prefix
	if base == "" {
		base = "ns"
	}
	for i := 1; ; i++ {
		p := base + "_" + strconv.Itoa(i)
		if _, taken := sc[p]; !taken && need(p, uri) {
			return p
		}
	}
}

func writeDecl(w *writer, d [2]string) {
	if d[0] == "" {
		w.put(` xmlns="`)
	} else {
		w.strict(" xmlns:"+d[0]+`="`, "a namespace prefix")
	}
	escapeAttr(w, d[1])
	w.putByte('"')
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

func writeDoctype(w *writer, root *xpath.Node, s Settings, html bool) {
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
	w.put("<!DOCTYPE ")
	w.strict(name, "the document type declaration")
	switch {
	case s.DoctypePublic != "":
		w.strict(` PUBLIC "`+s.DoctypePublic+`"`, "the document type declaration")
		if s.DoctypeSystem != "" {
			w.strict(` "`+s.DoctypeSystem+`"`, "the document type declaration")
		}
	default:
		w.strict(` SYSTEM "`+s.DoctypeSystem+`"`, "the document type declaration")
	}
	w.put(">")
	if html {
		w.putByte('\n') // xsltproc: po DOCTYPE nowy wiersz w html, w xml nie
	}
}

func escapeText(w *writer, s string) {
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
		w.text(s[last:i])
		w.put(rep)
		last = i + 1
	}
	w.text(s[last:])
}

func escapeAttr(w *writer, s string) {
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
		w.text(s[last:i])
		w.put(rep)
		last = i + 1
	}
	w.text(s[last:])
}

// --- xml ---

func writeXML(w *writer, root *xpath.Node, s Settings) {
	if !s.OmitXMLDecl {
		v := s.Version
		if v == "" || v == "4.01" || v == "4.0" {
			v = "1.0"
		}
		w.strict(`<?xml version="`+v+`"`, "the XML declaration")
		if s.EncodingSet {
			w.strict(` encoding="`+s.Encoding+`"`, "the XML declaration")
		}
		if s.Standalone != "" {
			w.strict(` standalone="`+s.Standalone+`"`, "the XML declaration")
		}
		w.put("?>\n")
	}
	// nowe wiersze między węzłami najwyższego poziomu według xsltproc (czarna skrzynka, testdata/cases/indent*.xsl):
	// po DOCTYPE, po komentarzu, za którym coś jest, i na końcu, gdy indent nie jest "no"
	lines := !s.IndentNo
	writeDoctype(w, root, s, false)
	if lines && documentElementName(root) != "" && s.DoctypeSystem != "" {
		w.putByte('\n')
	}
	x := &xmlWriter{w: w, indent: s.Indent, cdata: s.CDATA}
	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		x.node(c, scope{}, 0, x.indent)
		if lines && c.Kind() == xpath.KindComment && c.NextSibling() != nil {
			w.putByte('\n')
		}
	}
	if lines && root.FirstChild() != nil {
		w.putByte('\n')
	}
}

// maxIndent: wcięcie rośnie o dwie spacje na poziom do 60, jak w xsltproc.
const maxIndent = 60

func indentLine(w *writer, depth int) {
	w.putByte('\n')
	for range min(2*depth, maxIndent) {
		w.putByte(' ')
	}
}

// hasText: element ma dziecko tekstowe (także tekst bez escapowania); wtedy xsltproc nie wcina nic w jego
// poddrzewie.
func hasText(n *xpath.Node) bool {
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if c.Kind() == xpath.KindText || isRawMarker(c) {
			return true
		}
	}
	return false
}

type xmlWriter struct {
	w      *writer
	indent bool
	raw    bool // między znacznikami RawMarker
	cdata  map[[2]string]bool
}

// node zapisuje węzeł; format: wcięcia w tym poddrzewie (indent="yes" i brak tekstu wyżej).
func (x *xmlWriter) node(n *xpath.Node, sc scope, depth int, format bool) {
	w := x.w
	switch n.Kind() {
	case xpath.KindText:
		if x.raw {
			w.text(n.Value())
		} else {
			escapeText(w, n.Value())
		}
	case xpath.KindComment:
		w.put("<!--")
		w.strict(n.Value(), "a comment")
		w.put("-->")
	case xpath.KindProcInst:
		if isRawMarker(n) {
			x.raw = !x.raw
			return
		}
		w.put("<?")
		w.strict(n.Local(), "a processing instruction")
		if n.Value() != "" {
			w.strict(" "+n.Value(), "a processing instruction")
		}
		w.put("?>")
	case xpath.KindElement:
		decls, inner, nm := declarations(n, sc)
		w.put("<")
		w.strict(nm.elem, "an element name")
		for _, d := range decls {
			writeDecl(w, d)
		}
		for i := range n.NumAttrs() {
			a := n.AttrAt(i)
			w.strict(" "+nm.attr(n, i)+`="`, "an attribute name")
			escapeAttr(w, a.Value())
			w.putByte('"')
		}
		if n.NumChildren() == 0 {
			w.put("/>")
			return
		}
		w.putByte('>')
		format = format && !hasText(n)
		switch {
		case x.cdata[[2]string{n.Space(), n.Local()}]:
			x.cdataChildren(n, inner, depth, format)
		case format:
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				indentLine(w, depth+1)
				x.node(c, inner, depth+1, true)
			}
			indentLine(w, depth)
		default:
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				x.node(c, inner, depth+1, false)
			}
		}
		w.put("</")
		w.strict(nm.elem, "an element name")
		w.put(">")
	}
}

// cdataChildren zapisuje dzieci elementu z cdata-section-elements (16.1): kolejne węzły tekstu, także tekst bez
// escapowania, razem jako jedna sekcja CDATA, a "]]>" rozdzielone między dwie sekcje.
func (x *xmlWriter) cdataChildren(n *xpath.Node, sc scope, depth int, format bool) {
	var run strings.Builder
	flush := func() {
		if run.Len() > 0 {
			x.w.cdata(run.String())
			run.Reset()
		}
	}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch {
		case c.Kind() == xpath.KindText:
			run.WriteString(c.Value())
		case isRawMarker(c):
			x.raw = !x.raw
		default:
			flush()
			if format {
				indentLine(x.w, depth+1)
			}
			x.node(c, sc, depth+1, format)
		}
	}
	flush()
	if format && n.FirstChild() != nil {
		indentLine(x.w, depth)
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

func writeHTML(w *writer, root *xpath.Node, s Settings) {
	writeDoctype(w, root, s, true)
	h := &htmlWriter{w: w, s: s}
	for c := root.FirstChild(); c != nil; c = c.NextSibling() {
		h.node(c, scope{}, false)
	}
	w.putByte('\n')
}

type htmlWriter struct {
	w   *writer
	s   Settings
	raw bool // między znacznikami RawMarker
}

func isHTML(n *xpath.Node) bool { return n.Kind() == xpath.KindElement && n.Space() == "" }

func (h *htmlWriter) node(n *xpath.Node, sc scope, raw bool) {
	w := h.w
	switch n.Kind() {
	case xpath.KindText:
		if raw {
			w.strict(n.Value(), "script or style content")
		} else if h.raw {
			w.text(n.Value())
		} else {
			escapeHTMLText(w, n.Value())
		}
	case xpath.KindComment:
		w.put("<!--")
		w.strict(n.Value(), "a comment")
		w.put("-->")
	case xpath.KindProcInst:
		if isRawMarker(n) {
			h.raw = !h.raw
			return
		}
		w.put("<?")
		w.strict(n.Local(), "a processing instruction")
		if n.Value() != "" {
			w.strict(" "+n.Value(), "a processing instruction")
		}
		w.put(">")
	case xpath.KindElement:
		lname := strings.ToLower(n.Local())
		decls, inner, nm := declarations(n, sc)
		w.put("<")
		w.strict(nm.elem, "an element name")
		for _, d := range decls {
			writeDecl(w, d)
		}
		for i := range n.NumAttrs() {
			a := n.AttrAt(i)
			an := nm.attr(n, i)
			if isHTML(n) && a.Space() == "" && htmlBoolean[strings.ToLower(a.Local())] {
				w.strict(" "+an, "an attribute name")
				continue
			}
			w.strict(" "+an+"=", "an attribute name")
			v := a.Value()
			if isHTML(n) && a.Space() == "" && isURIAttr(lname, strings.ToLower(a.Local())) {
				v = escapeURI(strings.TrimLeft(v, " \t\r\n"))
			}
			writeHTMLAttrValue(w, v)
		}
		w.putByte('>')
		head := isHTML(n) && lname == "head"
		if isHTML(n) && htmlEmpty[lname] {
			return // element pusty: bez znacznika końcowego i, jak w xsltproc, bez treści
		}
		// dzieci widziane przez wcięcia: bez znaczników RawMarker i bez meta Content-Type, który zastępujemy;
		// w head pierwszym dzieckiem jest wstawiany meta (element)
		block := h.s.Indent && isHTML(n) && htmlBlock[lname]
		var lastText bool
		if block {
			kids, firstText := 0, false
			if head {
				kids = 1
			}
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				if isRawMarker(c) || head && isMeta(c) {
					continue
				}
				if kids == 0 {
					firstText = c.Kind() == xpath.KindText
				}
				kids++
				lastText = c.Kind() == xpath.KindText
			}
			block = kids >= 2
			if block && !firstText {
				w.putByte('\n')
			}
		}
		if head {
			w.strict(`<meta http-equiv="Content-Type" content="`+h.contentType()+`">`, "the content type")
		}
		// nowy wiersz między dziećmi (nie w p, pre i nie na najwyższym poziomie)
		between := h.s.Indent && !(isHTML(n) && (lname == "p" || lname == "pre"))
		childRaw := isHTML(n) && htmlRaw[lname]
		var prev *xpath.Node
		first := true
		if head {
			first = false // prev = wstawiony meta
		}
		for c := n.FirstChild(); c != nil; c = c.NextSibling() {
			if head && isMeta(c) {
				continue // xsltproc zastępuje własny meta Content-Type
			}
			if !isRawMarker(c) {
				if between && !first && lineAfter(prev, head) && c.Kind() != xpath.KindText {
					w.putByte('\n')
				}
				prev, first = c, false
			}
			h.node(c, inner, childRaw)
		}
		if block && !lastText {
			w.putByte('\n')
		}
		w.put("</")
		w.strict(nm.elem, "an element name")
		w.put(">")
	}
}

// Wcięcia metody html według xsltproc (czarna skrzynka, testdata/cases/indent-html*.xsl): bez spacji, tylko
// nowe wiersze. htmlBlock: elementy z nowym wierszem po znaczniku początkowym i przed końcowym, gdy mają co
// najmniej dwoje dzieci i dziecko z brzegu nie jest tekstem. htmlLineAfter: elementy, po których następne
// rodzeństwo (nie tekst) zaczyna się od nowego wiersza.
var htmlBlock = map[string]bool{
	"address": true, "blockquote": true, "body": true, "caption": true, "center": true, "colgroup": true,
	"dd": true, "dir": true, "div": true, "dl": true, "dt": true, "fieldset": true, "form": true,
	"frameset": true, "h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true, "head": true,
	"html": true, "legend": true, "li": true, "menu": true, "noframes": true, "noscript": true, "ol": true,
	"optgroup": true, "option": true, "style": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "title": true, "tr": true, "ul": true,
}

var htmlLineAfter = func() map[string]bool {
	m := map[string]bool{"p": true, "pre": true, "area": true, "base": true, "col": true, "frame": true,
		"hr": true, "isindex": true, "link": true, "meta": true, "param": true}
	for k := range htmlBlock {
		m[k] = true
	}
	return m
}()

// lineAfter: po dziecku prev zaczyna się nowy wiersz; prev nil przy head to wstawiany meta.
func lineAfter(prev *xpath.Node, head bool) bool {
	if prev == nil {
		return head
	}
	return isHTML(prev) && htmlLineAfter[strings.ToLower(prev.Local())]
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

func escapeHTMLText(w *writer, s string) {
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
		w.text(s[last:i])
		w.put(rep)
		last = i + 1
	}
	w.text(s[last:])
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
func writeHTMLAttrValue(w *writer, s string) {
	quote := byte('"')
	if strings.IndexByte(s, '"') >= 0 && strings.IndexByte(s, '\'') < 0 {
		quote = '\''
	}
	w.putByte(quote)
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
		w.text(s[last:i])
		w.put(rep)
		last = i + 1
	}
	w.text(s[last:])
	w.putByte(quote)
}
