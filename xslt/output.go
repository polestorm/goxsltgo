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
			return &Error{Code: CodeStylesheet, Message: "unknown attribute " + a.Local() + " on xsl:output"}
		}
		switch a.Local() {
		case "cdata-section-elements":
			return &Error{Code: CodeUnsupported, Message: "cdata-section-elements is not supported yet"}
		case "method":
			switch a.Value() {
			case "xml", "html", "text":
			default:
				return &Error{Code: CodeUnsupported, Message: "output method " + a.Value() + " is not supported"}
			}
		case "encoding":
			if !strings.EqualFold(a.Value(), "UTF-8") {
				return &Error{Code: CodeUnsupported, Message: "output encoding " + a.Value() + " is not supported (only UTF-8)"}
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
	}
	if s.Method == "" {
		s.Method = "xml"
		for c := root.FirstChild(); c != nil; c = c.NextSibling() {
			if c.Kind() == xpath.KindText && strings.Trim(c.Value(), " \t\r\n") == "" {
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
	switch ind := v["indent"]; {
	case ind == "yes":
		s.Indent = true
	case ind == "" && s.Method == "html":
		s.Indent = true // domyślnie yes dla html (16.2)
	}
	return s
}
