// Package xslt is an XSLT 1.0 processor with XPath 1.0, in pure Go.
//
// Compile a stylesheet once and use it for many transformations, also from several goroutines:
//
//	sheet, err := xslt.Compile(styleXSL, xslt.Options{BaseURI: uri, Resolver: r})
//	html, err := sheet.Transform(ctx, invoiceXML, nil)
//
// The processor never reads files or the network by itself: xsl:import, xsl:include and document() go through
// Options.Resolver, and without a Resolver they fail with CodeResolve.
//
// Version 0.x implements the part of XSLT 1.0 that the official stylesheets of the Polish Central Repository of
// Templates (CRD) use, and refuses the rest with CodeUnsupported (see docs/results/crd-usage.md). XPath 1.0 is
// complete: all axes, operators and core functions.
package xslt

import (
	"bytes"
	"context"
	"errors"
	"github.com/polestorm/goxpathgo/xpath"
)

// Resolver returns the bytes of the resource at an absolute URI. It is called for xsl:import, xsl:include and
// document(); the processor caches the result for the lifetime of a Stylesheet (imports) or of one Transform
// (documents).
type Resolver func(uri string) ([]byte, error)

// Options configure Compile.
type Options struct {
	// BaseURI is the absolute URI of the stylesheet; relative xsl:import, xsl:include and document() references
	// are resolved against it.
	BaseURI string
	// Resolver loads imported modules and documents for document(). Nil means no resource can be loaded.
	Resolver Resolver
	// MaxDepth limits the nesting of template calls (xsl:apply-templates, xsl:call-template). Zero means
	// DefaultMaxDepth.
	MaxDepth int
	// MaxOutputNodes limits the number of nodes in the result tree. Zero means DefaultMaxOutputNodes.
	MaxOutputNodes int
}

// Default limits.
const (
	DefaultMaxDepth       = 3000
	DefaultMaxOutputNodes = 10_000_000
)

// Params are the values of global xsl:param elements, given by the caller as strings (like xsltproc
// --stringparam). Keys are local names without a prefix.
type Params map[string]string

// Compile compiles a stylesheet.
func Compile(stylesheet []byte, opts Options) (*Stylesheet, error) {
	return compile(stylesheet, opts)
}

// Transform applies the stylesheet to a source document and returns the serialized result. The source document
// has no URI: a relative reference resolved against it, such as document('x.xml', /), reaches the Resolver
// unchanged. TransformURI gives the source its URI.
func (s *Stylesheet) Transform(ctx context.Context, source []byte, params Params) ([]byte, error) {
	return s.TransformURI(ctx, source, "", params)
}

// TransformURI is Transform for a source document with the absolute URI sourceURI: relative references in
// document() and unparsed-entity-uri() that are resolved against a node of the source document are resolved
// against it, and document(sourceURI) returns the source document itself instead of loading it again
// (XSLT 1.0 section 12.1).
func (s *Stylesheet) TransformURI(ctx context.Context, source []byte, sourceURI string, params Params) ([]byte, error) {
	// dokument źródłowy dostaje numer po modułach arkusza, żeby kolejność drzew była stała
	doc, dtd, err := s.readSource(source, sourceURI, s.nextSeq+1)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := s.transform(ctx, doc, dtd, params, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// parseXML czyta dokument XML do modelu XPath.
func parseXML(src []byte, uri string, seq int) (*xpath.Document, error) {
	d, err := xpath.Parse(bytes.NewReader(src), xpath.ParseOptions{URI: uri, Sequence: seq})
	return d, parseErr(err, uri)
}

// parseErr zamienia błąd budowy dokumentu na *Error: limity XPath zachowują kod, reszta to CodeParse.
func parseErr(err error, uri string) error {
	if err != nil {
		var xe *xpath.Error
		if errors.As(err, &xe) {
			if xe.Code != xpath.CodeDocument {
				// limit węzłów albo głębokości drzewa: kod XPath zostaje
				return &Error{Code: xe.Code, URI: uri, Message: xe.Message}
			}
			err = xe.Err
		}
		return &Error{Code: CodeParse, URI: uri, Message: "the document is not well-formed", Err: err}
	}
	return nil
}
