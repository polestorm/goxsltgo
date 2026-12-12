package xslt

import (
	"github.com/polestorm/goxpathgo/xpath"
	"strings"

	"github.com/polestorm/goxsltgo/internal/serialize"
)

// outputSpec to scalone xsl:output (16): każdy atrybut z elementu o najwyższym pierwszeństwie importu.
type outputSpec struct {
	vals map[string]string
	prec map[string]int
	// cdata: suma cdata-section-elements ze wszystkich xsl:output, bez względu na pierwszeństwo (16)
	cdata map[[2]string]bool
}

var outputAttrs = map[string]bool{
	"method": true, "version": true, "encoding": true, "omit-xml-declaration": true, "standalone": true,
	"doctype-public": true, "doctype-system": true, "cdata-section-elements": true, "indent": true,
	"media-type": true,
}

func (o *outputSpec) merge(el *xpath.Node, prec int) error {
	if o.vals == nil {
		o.vals, o.prec = map[string]string{}, map[string]int{}
	}
	for i := range el.NumAttrs() {
		a := el.AttrAt(i)
		if a.Space() != "" {
			continue
		}
		if !outputAttrs[a.Local()] {
			if forwards(el) {
				continue // nieznany atrybut w trybie zgodności w przód (2.5)
			}
			return &Error{Code: CodeStylesheet, Message: "unknown attribute " + a.Local() + " on xsl:output"}
		}
		switch a.Local() {
		case "cdata-section-elements":
			// nazwy QName rozwijane deklaracjami z xsl:output, z przestrzenią domyślną dla nazw bez prefiksu
			for _, q := range strings.Fields(a.Value()) {
				prefix, local, ok := strings.Cut(q, ":")
				if !ok {
					prefix, local = "", q
				}
				space, found := el.LookupNamespace(prefix)
				if !isNCName(local) || prefix != "" && (!isNCName(prefix) || !found) {
					return &Error{Code: CodeStylesheet, Message: "cdata-section-elements: " + q + " is not a QName in scope"}
				}
				if o.cdata == nil {
					o.cdata = map[[2]string]bool{}
				}
				o.cdata[[2]string{space, local}] = true
			}
			continue
		case "method":
			switch a.Value() {
			case "xml", "html", "text":
			default:
				return &Error{Code: CodeUnsupported, Message: "output method " + a.Value() + " is not supported"}
			}
		case "encoding":
			// 16.1 pozwala zgłosić błąd dla kodowania, którego procesor nie obsługuje
			if _, ok := serialize.LookupEncoding(a.Value()); !ok {
				return &Error{Code: CodeUnsupported, Message: "output encoding " + a.Value() + " is not supported " +
					"(UTF-8, UTF-16, US-ASCII, ISO-8859-1, ISO-8859-2 and windows-1250 are)"}
			}
		}
		// moduły idą od najniższego pierwszeństwa, więc późniejszy (wyższy albo równy) wygrywa
		if p, ok := o.prec[a.Local()]; !ok || prec >= p {
			o.vals[a.Local()], o.prec[a.Local()] = a.Value(), prec
		}
	}
	return nil
}

// settings ustala ustawienia zapisu; metoda domyślna według 16: html, gdy pierwszym elementem wyniku jest html
// bez przestrzeni nazw i przed nim nie ma tekstu innego niż białe znaki.
func (o *outputSpec) settings(root *xpath.Node) serialize.Settings {
	v := o.vals
	s := serialize.Settings{
		Method:        v["method"],
		Version:       v["version"],
		Encoding:      v["encoding"],
		OmitXMLDecl:   v["omit-xml-declaration"] == "yes",
		Standalone:    v["standalone"],
		DoctypePublic: v["doctype-public"],
		DoctypeSystem: v["doctype-system"],
		MediaType:     v["media-type"],
		CDATA:         o.cdata,
	}
	if s.Method == "" {
		s.Method = "xml"
		for c := root.FirstChild(); c != nil; c = c.NextSibling() {
			if c.Kind() == xpath.KindText && strings.Trim(c.Value(), " \t\r\n") == "" ||
				c.Kind() == xpath.KindProcInst && c.Local() == serialize.RawMarker {
				continue
			}
			if c.Kind() == xpath.KindElement && c.Space() == "" && strings.EqualFold(c.Local(), "html") {
				s.Method = "html"
			}
			break
		}
	}
	s.EncodingSet = s.Encoding != ""
	if s.Encoding == "" {
		s.Encoding = "UTF-8"
	}
	s.IndentNo = v["indent"] == "no"
	switch ind := v["indent"]; {
	case ind == "yes":
		s.Indent = true
	case ind == "" && s.Method == "html":
		s.Indent = true // domyślnie yes dla html (16.2)
	}
	return s
}
