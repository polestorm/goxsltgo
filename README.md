# goxsltgo

XSLT 1.0 and XPath 1.0 in pure Go: transform XML with an XSL stylesheet into HTML, XML or text. No cgo; built on
[goxmlgo](https://github.com/polestorm/goxmlgo) of the same family. Written from the W3C recommendations.

**Status: v0.1 in progress, not released.** The official stylesheets of the Polish Central Repository of
Templates (CRD) for the KSeF invoices FA(3) and FA(2) and for VAT-UE(5) give the same output as xsltproc
(result tree and HTML byte for byte, indentation after normalization; `docs/adr/0002-oracle-comparison-layers.md`).
The scope of v0.1 comes from a measurement of what those stylesheets use (`docs/results/crd-usage.md`): full
XPath 1.0 and most of XSLT 1.0. Not yet supported, refused at compile time with `xslt-unsupported`: `xsl:key`,
`xsl:sort`, `format-number()`, `generate-id()`, `xsl:strip-space`, `xsl:attribute-set`, `xsl:apply-imports`
and a few more (`requirements/xslt.md`, XSL-007). Where xsltproc departs from the W3C text, goxsltgo follows the
text (`docs/adr/0003-spec-over-xsltproc.md`).

## Usage

```go
import "github.com/polestorm/goxsltgo/xslt"

s, err := xslt.Compile(styleXSL, xslt.Options{
	BaseURI:  "http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl",
	Resolver: resolve, // serves xsl:import and document(); there is no network or file access
})
if err != nil {
	return err // *xslt.Error with a stable Code, docs/errors.md
}
html, err := s.Transform(ctx, invoiceXML, nil)
```

A compiled `*Stylesheet` can be reused. Limits: `Options.MaxDepth` (template nesting) and
`Options.MaxOutputNodes`; `ctx` cancels a transformation.

## Documentation

Plan: `docs/roadmap.md`; decisions: `docs/adr/`; error codes: `docs/errors.md`; requirements:
`requirements/`; tests and measurements: `docs/testing.md`, `docs/test-log.md`; provenance: `docs/provenance.md`;
changes: `docs/CHANGELOG.md`.
