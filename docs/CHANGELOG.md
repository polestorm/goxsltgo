# Changelog

All notable changes to goxsltgo. Versions follow semantic versioning; before 1.0.0 a minor version may change
the API (with an ADR).

## Unreleased

- tools/compare: with the build tag `cgocandidates` it also runs wamuir/go-xslt (libxslt) and jbowtie/ratago
  (libxml2), which need cgo; the README shows them for reference, without medals.
- tools/compare: the copy of the stylesheets that speedata/goxslt reads from disk no longer changes namespace URIs
  and gives every file the same path to the copy. The earlier runs measured speedata/goxslt on a broken copy; the
  README now shows its corrected results (15 pages with the same text as xsltproc, 14 with the same tree, instead
  of 0).

## v0.3.0 (2026-12-14)

Stage B complete: the whole of XSLT 1.0 and XPath 1.0 (docs/adr/0005-stage-b.md), checked on the XSLT 1.0 cases of
the W3C test suite (docs/conformance.md). Requires goxmlgo v0.6.0 and goxpathgo v0.1.0. Tags are signed since v0.1.0.

- `xsl:number` without `value`: `level` (`single`, `multiple`, `any`), `count` and `from`; `format` with several
  tokens and separators, decimal digits of every Unicode digit family, `grouping-separator` and `grouping-size`
  as attribute value templates; `lang` and `letter-value` are accepted. Where xsltproc departs from the
  recommendation and its errata E23 and E24, goxsltgo follows them (ADR 0003, ADR 0005). New fuzzer `FuzzNumber`.
- `disable-output-escaping` on `xsl:text` and `xsl:value-of`, kept through result tree fragments copied with
  `xsl:copy-of`, as xsltproc does.
- `cdata-section-elements`: text in the listed elements is written as CDATA sections by the `xml` method. The
  names of every `xsl:output` count, imported ones too, which xsltproc ignores (ADR 0003).
- Output encodings UTF-16, US-ASCII, ISO-8859-1, ISO-8859-2 and windows-1250, besides UTF-8. A character the
  encoding lacks becomes a character reference in text and attributes and splits a CDATA section; in a name, a
  comment, a processing instruction, `script` or `style` content or the `text` method it is an error
  `xslt-result-tree` (XSLT 1.0 section 16; xsltproc writes a reference there, ADR 0003). Other encodings are
  refused with `xslt-unsupported`.
- Indentation and line breaks as xsltproc writes them, byte for byte: the `xml` method ends a non-empty result
  with a newline and, with `indent="yes"`, indents element-only content by two spaces a level; the `html` method
  breaks lines around block elements. The CRD corpus now matches xsltproc byte for byte in all three layers
  (layer 3 was compared after whitespace normalization). Content of an empty HTML element (`br`, `img`, …) is
  not written, as xsltproc does. Use `indent="no"` for output without added whitespace.
- `function-available()` and `element-available()`; `system-property()` now expands its QName with the
  namespaces of the stylesheet, so any prefix bound to the XSLT namespace works.
- Simplified stylesheets: a literal result element with `xsl:version` as the whole stylesheet, also as an
  imported or included module.
- Forwards-compatible processing (XSLT 1.0 section 2.5) when `version` is not 1.0: unknown XSLT elements run
  their `xsl:fallback` children or fail when instantiated, unknown top-level elements and attributes of
  `xsl:output` are ignored, and an invalid expression is an error only when evaluated. Extension elements run
  their `xsl:fallback` children; calling an extension function that does not exist is an error only when the
  call is evaluated. Where xsltproc departs from the recommendation, goxsltgo follows it (ADR 0003).
- An error raised inside `key()`, `format-number()` and the functions above now carries the place of the
  instruction in the stylesheet.
- Compiling a stylesheet is about 9% faster and allocates 16% less: the XSLT function table is shared by
  elements with the same namespace declarations instead of being built for each.
- `unparsed-entity-uri()`: the system identifier of an unparsed entity declared in the internal DTD subset of
  the context node's document, resolved against the document's URI. With it every XSLT 1.0 instruction and
  function is implemented, and no stylesheet is refused with `xslt-unsupported` at compile time any more.
- goxmlgo v0.6.0 (for `Reader.UnparsedEntityURI`).
- The XSLT 1.0 cases of the W3C XSLT test suite run against xsltproc: `tools/w3cfetch` downloads them by a pinned
  manifest, `tools/w3crun` compares the outputs, and every difference is explained in `testdata/w3c/known.tsv`
  (`docs/conformance.md`, `docs/results/w3c.md`).
- Fixed: an attribute in a namespace whose name had no prefix lost its namespace in the output (and could change
  the namespace of its element); one whose prefix was bound to another namespace on the element, or that had a
  prefix but no namespace, was written with a wrong or undeclared prefix. The serializer now picks a prefix bound
  to the namespace on the element or a new `ns_N` / `<prefix>_N`, as xsltproc does.
- Fixed: the `text` output method wrote the content of comments and processing instructions at the top level of
  the result.
- Fixed: `exclude-result-prefixes` on XSLT elements other than `xsl:stylesheet` (an XSLT 2.0 attribute) excluded
  namespaces.
- `Stylesheet.TransformURI`: Transform for a source document with a URI, against which `document()` and
  `unparsed-entity-uri()` resolve relative references from its nodes; `document()` with that URI returns the
  source document itself.
- `current()` in a pattern (`xsl:template`, `xsl:key`, `count` and `from` of `xsl:number`) is refused with
  `xslt-stylesheet` at compile time, as XSLT 1.0 section 12.4 says; xsltproc gives it the XSLT 2.0 meaning
  (ADR 0003).
- An element without a default namespace node (a copy by `xsl:copy-of` or `xsl:copy`, or a literal result element
  under `xmlns=""`) placed under an element that has one is written with `xmlns=""`, so the output keeps the
  namespace nodes of the result tree; xsltproc writes it only for a literal `xmlns=""` (ADR 0003).
- Fixed: a variable reference in the match pattern of `xsl:template` or in the match or use of `xsl:key` is now
  refused with `xslt-stylesheet` at compile time (XSLT 1.0 sections 5.3 and 12.2).

## v0.2.0 (2026-12-12)

Stage B, steps 1–5 (docs/adr/0005-stage-b.md). Tags are signed since v0.1.0.


- `xsl:sort` in `xsl:for-each` and `xsl:apply-templates`: text and number keys, order, several keys, attribute
  value templates; stable. Text is ordered by Unicode code points, as xsltproc does; `case-order` follows the
  example of XSLT 1.0 section 10, which xsltproc ignores (ADR 0003).
- `xsl:key`, `key()` and `generate-id()`, enough for grouping by the Muenchian method.
- `format-number()` and `xsl:decimal-format`, rounding half away from zero on the exact value of the number, as
  xsltproc does. Quoted text, digits from a `zero-digit` outside ASCII and large integers follow the
  recommendation where xsltproc does not (ADR 0003).
- `xsl:strip-space` and `xsl:preserve-space` for the source and for documents read by `document()`, done by
  a filter on the token stream of goxmlgo, so identifiers declared in a DTD still work in `id()`.
  `xml:space="preserve"` keeps whitespace, which xsltproc ignores (ADR 0003). New fuzzer `FuzzStripSpace`.
- `xsl:apply-imports`, `xsl:attribute-set` with `use-attribute-sets` (on literal result elements, `xsl:element`,
  `xsl:copy` and attribute sets) and `xsl:namespace-alias`. Merged attribute sets follow XSLT 1.0 section 7.1.4
  in two cases where xsltproc does not (ADR 0003). Test cases compared with xsltproc may now ignore the order of
  attributes (`attr-order`), which XSLT leaves to the processor.
- `ExampleError` now shows an unknown function, since `xsl:key` is no longer refused.
- New fuzzer `FuzzFormatNumber`.
- `format-number()` takes the exact decimal value from `strconv` instead of `math/big`; the output is the same and
  the library adds about 100 kB less to a program (docs/testing.md).
- The PIT-11(29) and JPK_V7M(3) samples used tax numbers (NIP, PESEL) with valid check digits, two of them of
  existing companies; they now use fictitious numbers with wrong check digits, like the FA(3) samples, and the
  xsltproc outputs were made again (docs/provenance.md).
- Comparison with the other pure-Go XSLT processors measured again at `638179e`: the same agreement with
  xsltproc; FA(3) compiles in 3.45 ms (3.36 ms in v0.1.0) and the library adds 1,069 kB to a program (966 kB).

## v0.1.0 (2026-12-10)

The first release (stage A of docs/roadmap.md).


- Package `github.com/polestorm/goxsltgo/xslt` (library code in a subpackage, like the other go*go modules).
- XPath 1.0: full grammar, all 27 core functions, all 13 axes, XSLT patterns with default priorities.
- XSLT 1.0 subset for the stylesheets of the Polish Central Repository of Templates (CRD): import precedence,
  includes, modes, named templates, variables and parameters with result tree fragments, `document()` through a
  caller-supplied `Resolver`, literal result elements, `xsl:element`, `xsl:attribute`, `xsl:copy`,
  `xsl:copy-of`, `xsl:number value=`, `xsl:message`, built-in rules. Features outside v0.1 are refused at
  compile time with the code `xslt-unsupported`.
- Output methods `xml`, `html` and `text`; `xsl:output` merged by import precedence.
- The official KSeF invoice stylesheets FA(3) and FA(2) and the VAT-UE(5) stylesheet give the same output as
  xsltproc (docs/adr/0002-oracle-comparison-layers.md). So do PIT-11(29) and JPK_V7M(3), apart from one namespace
  declaration that XSLT 1.0 §7.1.1 requires and xsltproc leaves out (ADR 0003, testdata/samples/differences.tsv).
- Limits: template nesting depth, result size, context cancellation. Stable error codes: docs/errors.md.
- Where xsltproc departs from the W3C recommendations, goxsltgo follows the recommendations (ADR 0003, accepted).
- XPath 1.0 and its data model now come from the module `github.com/polestorm/goxpathgo` (ADR 0004); the packages
  `internal/xpath` and `internal/tree` are gone. The source, the stylesheet and `document()` resources are built
  straight from the token stream of goxmlgo. The output on the corpus is unchanged; FA(3) compiles about 16%
  and transforms about 14% faster (docs/testing.md). New error codes `xpath-limit-*` report the limits of
  goxpathgo (docs/errors.md).
- goxpathgo `ad8c2ac`: `//T[predicate]` is evaluated in one step; FA(3) transforms about 31% faster again.
- goxpathgo v0.1.0, its first release; the XPath code is that of `842f29c`, used before.
- `tools/compare`: comparison with the other pure-Go XSLT processors on the CRD corpus; method in
  docs/methodology.md, results in docs/results/compare.md.
