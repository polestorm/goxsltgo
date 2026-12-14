//go:build cgocandidates

package main

// Kandydaci z cgo: wamuir/go-xslt (opakowanie libxslt) i jbowtie/ratago (XSLT w Go na libxml2). Budują się tylko
// ze znacznikiem cgocandidates, bo wymagają kompilatora C oraz nagłówków libxml2 i libxslt; API według README i go
// doc. Żaden nie ma resolvera, więc oba czytają to samo lustro co speedata/goxslt (buildSpeedataMirror).

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	gkxml "github.com/jbowtie/gokogiri/xml"
	ratago "github.com/jbowtie/ratago/xslt"
	wamuir "github.com/wamuir/go-xslt"
)

func init() {
	candidates = append(candidates,
		candidate{name: "wamuir/go-xslt", module: "github.com/wamuir/go-xslt", compile: compileWamuir, cgo: true},
		candidate{name: "jbowtie/ratago", module: "github.com/jbowtie/ratago", compile: compileRatago, cgo: true})
}

// mirrorFile to plik arkusza w lustrze na dysku.
func mirrorFile(st *store, styleURI string) (string, error) {
	if !strings.HasPrefix(styleURI, crdPrefix) {
		return "", fmt.Errorf("refused %q", styleURI)
	}
	return filepath.Join(st.sdRoot, filepath.FromSlash(strings.TrimPrefix(styleURI, crdPrefix))), nil
}

func compileWamuir(st *store, styleURI string) (transformer, error) {
	p, err := mirrorFile(st, styleURI)
	if err != nil {
		return nil, err
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return nil, err
	}
	// NewStylesheet bierze same bajty, bez adresu bazowego: arkusz-nakładka importuje plik z lustra adresem file:,
	// więc importy i document() rozwijają się względem niego; nakładka nie ma własnych reguł ani xsl:output
	u := (&url.URL{Scheme: "file", Path: filepath.ToSlash(abs)}).String()
	xs, err := wamuir.NewStylesheet([]byte(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:import href="` + u + `"/></xsl:stylesheet>`))
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) { return xs.Transform(src) }, nil
}

func compileRatago(st *store, styleURI string) (transformer, error) {
	p, err := mirrorFile(st, styleURI)
	if err != nil {
		return nil, err
	}
	doc, err := gkxml.ReadFile(p, gkxml.StrictParseOption)
	if err != nil {
		return nil, err
	}
	style, err := ratago.ParseStylesheet(doc, p)
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) {
		d, err := gkxml.Parse(src, gkxml.DefaultEncodingBytes, nil, gkxml.DefaultParseOption, gkxml.DefaultEncodingBytes)
		if err != nil {
			return nil, err
		}
		defer d.Free()
		out, err := style.Process(d, ratago.StylesheetOptions{})
		return []byte(out), err
	}, nil
}
