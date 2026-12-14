# goxsltgo

XSLT 1.0 and XPath 1.0 in pure Go: transform XML with an XSL stylesheet into HTML, XML or text. No cgo; two
dependencies, both of the same family: [goxmlgo](https://github.com/polestorm/goxmlgo) reads XML and
[goxpathgo](https://github.com/polestorm/goxpathgo) evaluates XPath 1.0. Written from the W3C
recommendations and checked against xsltproc on the official stylesheets of the Polish Central Repository of
Templates (CRD), first of all the KSeF e-invoice FA(3), and on the XSLT 1.0 cases of the W3C test suite.

Compared with the other XSLT processors written in pure Go[^ref], and for reference with two that need cgo[^cgo],
on 20 CRD documents with their official stylesheets (corpus and method are linked under the table):

| | goxsltgo | go-xslt/xslt 0.1.0 | knroy/go-xml 2.3.1 | speedata/goxslt 0.0.6 | wamuir/go-xslt 0.1.5 (cgo) | jbowtie/ratago (cgo) |
|---|:---:|:---:|:---:|:---:|:---:|:---:|
| Pages with the same visible text as xsltproc, of 20[^text] | 20 🥇 | 0 | 20 🥇 | 15 | 20 | 0 |
| Pages with the same HTML tree, of 20[^dom] | 20 🥇 | 0 | 20 🥇 | 14 | 20 | 0 |
| Pages with the same bytes, indentation aside, of 20[^bytes] | 19[^spec] 🥇 | 0 | 0 | 0 | 20 | 0 |
| Pages with the same bytes with `indent="no"`, of 20 | 19[^spec] 🥇 | 0 | 0 | 0 | 20 | 0 |
| Compiling the FA(3) stylesheet[^time] | 2.86 ms | 2.23 ms 🥇 | 7.61 ms | 3.47 ms | 2.16 ms | 2.17 ms |
| Transforming one FA(3) invoice | 0.60 ms 🥇 | 14.01 ms | 1.11 ms | 1.45 ms | 0.71 ms | 1.12 ms |
| Added to a program[^size] | 1,153 kB | 644 kB 🥇 | 11,571 kB | 4,814 kB | not measured | not measured |
| Modules outside the standard library | 2 | 2 | 1 🥇 | 4 | 0, and libxml2 and libxslt in C | 1, and libxml2 in C |
| XSLT version | 1.0, all of it[^scope] | 1.0 | 2.0 and 3.0 | 3.0, beta | 1.0 (libxslt) | 1.0, "mostly compliant", experimental |
| Stylesheet modules and `document()` | one resolver for both; nothing else is opened | resolver for `xsl:import` and `xsl:include` | a resolver for each | read from the file system | no resolver; libxslt opens them itself | read from the file system |
| Cancellation with `context.Context` | yes | no | yes | no | no | no |
| License | Apache 2.0 | BSD 3-Clause | MIT | BSD 3-Clause | MIT | MIT |
| Released | v0.3.0 | v0.1.0 | v2.3.1 | v0.0.6 | v0.1.5 | no release; last commit 2020-04-01 |

The documents: [The test corpus](#the-test-corpus). How each number was measured and how to repeat it:
[How the comparison was measured](#how-the-comparison-was-measured), in full in
[docs/methodology.md](docs/methodology.md). Raw results: [docs/results/compare.md](docs/results/compare.md),
measured on 2026-12-14 at commit `cdf19b7` (library code of `b3088a3`). The run of 2026-12-14 corrects the
results of speedata/goxslt: earlier runs gave it a broken copy of the stylesheets ([docs/test-log.md](docs/test-log.md)).

[^cgo]: wamuir/go-xslt wraps libxslt, the engine of xsltproc, which is the reference here, so it agrees with it
    by construction, also where goxsltgo follows the recommendation instead ([ADR 0003](docs/adr/0003-spec-over-xsltproc.md)).
    jbowtie/ratago is XSLT written in Go on the libxml2 tree. Both need cgo, a C compiler and the C libraries, which
    goxsltgo avoids by design, so they get no medals; they are measured with `go run -tags cgocandidates`, against
    libxml2 2.9.13 and libxslt 1.1.35 of the macOS SDK. Their program size is not measured, because the C libraries
    are linked dynamically. On every page jbowtie/ratago leaves out some text, e.g. the invoice type ("Faktura
    podstawowa") on every invoice, 20 pieces of 78 on VAT-UE(5) and 170 of 531 on one PIT-11.
[^ref]: The candidates are only run, through their public API. goxsltgo is written from the W3C recommendations,
    not from the source code of other implementations ([docs/provenance.md](docs/provenance.md)). Not measured:
    go-ruby-xslt/xslt, described as the counterpart of go-xslt/xslt, because its only version requires Go 1.27.
[^text]: The words a reader sees, in the same order. Both pages are parsed as HTML and compared without markup.
    go-xslt/xslt does not pass the files that `document()` reads to its resolver, so offline the names that the
    stylesheets take from the MF code lists stay empty: "PL ()" instead of "PL (POLSKA)" on every invoice, and
    no tax office name on VAT-UE(5), PIT-11 and JPK_V7M. On three FA(3) samples it also writes a space before ";" and "%"
    ("40 %" instead of "40%"). The rest of its text is the same. speedata/goxslt has the same text on the FA(3),
    FA(2) and VAT-UE(5) pages; on JPK_V7M it drops a space ("B.DANE PODATNIKA" instead of "B. DANE PODATNIKA"),
    and on PIT-11 it reports a circular import that is not there.
[^dom]: The same elements, attributes and text after parsing. The `<meta>` that XSLT adds to an HTML page,
    namespace declarations, the order of attributes, whitespace and `checked` versus `checked="checked"` are
    ignored. speedata/goxslt has one `<b>` element more on one FA(3) page.
[^bytes]: The bytes xsltproc writes, after whitespace between tags is removed. knroy/go-xml writes U+00A0 as
    `&nbsp;` and leaves out the final newline. A browser shows the same page, but the bytes differ. speedata/goxslt
    writes an XML declaration instead of the HTML 4.01 document type.
[^spec]: The twentieth page, a PIT-11 with the PIT-R attachment, differs by one namespace declaration
    (`xmlns:tns="…"` on one `<div>`). XSLT 1.0 §7.1.1 requires it and xsltproc leaves it out, so goxsltgo follows
    the recommendation ([ADR 0003](docs/adr/0003-spec-over-xsltproc.md)); the page tree and the text are the same.
    The difference is listed in `testdata/samples/differences.tsv`, and the tests accept exactly this one.
[^time]: Median of 20 runs on an Apple M4. Compiling includes every imported stylesheet. Transforming includes
    parsing the invoice and writing the HTML. Times are ranked only for candidates that render the whole page. The
    measurement ran on a working machine; differences under about 10 % are not a ranking.
[^size]: Size of a program that compiles a stylesheet and transforms one document, minus the same program without
    XSLT; `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`, macOS arm64.
[^scope]: Every instruction and function of XSLT 1.0 and XPath 1.0, simplified stylesheets and forwards-compatible
    mode, since v0.3.0 ([ADR 0005](docs/adr/0005-stage-b.md)). Checked on the 2038 XSLT 1.0 cases of the W3C test suite: [W3C conformance](#w3c-conformance).

## Why goxsltgo

- **The same page as xsltproc.** The official MF stylesheets give the bytes that xsltproc gives. Where xsltproc
  departs from the W3C text (38 places, one of them on a PIT-11 page: one namespace declaration more), goxsltgo
  follows the text and says so ([ADR 0003](docs/adr/0003-spec-over-xsltproc.md)).
- **Checked on the W3C test suite.** Of its 2038 XSLT 1.0 cases, 1740 give the same output as xsltproc and 149
  are refused by both; each of the 106 differences has a recorded cause ([W3C conformance](#w3c-conformance)).
- **Nothing is opened behind your back.** `xsl:import`, `xsl:include` and `document()` all go through one resolver
  that you provide. Without it, the stylesheet cannot read a file or the network.
- **Limits for stylesheets you did not write.** Template nesting and output size are capped, a `context.Context`
  stops a transformation, and every error has a fixed code and the place in the stylesheet
  ([docs/errors.md](docs/errors.md)).
- **Small and fast where it counts.** A stylesheet is compiled once and reused from many goroutines. One FA(3)
  invoice is rendered in under a millisecond.

Where goxsltgo is weaker:

- It has no XSLT 2.0 or 3.0, which knroy/go-xml and speedata/goxslt offer, and no EXSLT extension functions.
- It never reads an external DTD subset or external entities (goxmlgo does not fetch them), so default attributes,
  entities and unparsed entities declared only there are unknown; xsltproc reads them.
- Where xsltproc departs from the recommendation, goxsltgo gives different output, by design (ADR 0003): 67 of
  the W3C cases.
- go-xslt/xslt compiles faster and adds less to a program. libxslt itself (through wamuir/go-xslt, with cgo)
  compiles the stylesheets faster too; goxsltgo transforms faster.

## Contents

- `xslt`: the processor (`Compile`, `Stylesheet.Transform`, `Stylesheet.TransformURI`, `Options`, `Error`)
- XPath 1.0 and its data model (parser, 27 functions, 13 axes, patterns) come from the module
  `github.com/polestorm/goxpathgo`
- `internal/serialize`: the xml, html and text output methods
- `tools/`: `crdfetch` (downloads and checks the CRD corpus), `oracle` (runs xsltproc to make the expected
  results), `compare` (the comparison above), `crdusage` (what the CRD stylesheets use), `w3cfetch` and `w3crun`
  (download the W3C test suite and run it against xsltproc)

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

`TransformURI` does the same for a source document with a URI, against which `document()` resolves relative
references. A compiled `*Stylesheet` can be reused. Limits: `Options.MaxDepth` (template nesting) and
`Options.MaxOutputNodes`; `ctx` cancels a transformation.

## Status

v0.3.0, released on 2026-12-14 ([docs/CHANGELOG.md](docs/CHANGELOG.md)): the whole of XSLT 1.0 and XPath 1.0,
checked on the XSLT 1.0 cases of the W3C test suite ([W3C conformance](#w3c-conformance)). The stylesheets for
KSeF FA(3) and FA(2), VAT-UE(5), PIT-11(29) and JPK_V7M(3) give the same output as xsltproc in all three layers of
[ADR 0002](docs/adr/0002-oracle-comparison-layers.md): the result tree and the HTML byte for byte, and the indented
HTML after whitespace normalization, except the one difference that ADR 0003 records. Fuzzing of the released code
(`b3088a3`): 24 core hours for each of the five fuzzers (`FuzzCompile`, `FuzzTransformFA3`, `FuzzFormatNumber`,
`FuzzStripSpace`, `FuzzNumber`), 120 core hours in all, 12 h by the clock, no failure; XPath itself is fuzzed in
goxpathgo ([docs/test-log.md](docs/test-log.md)).

## The test corpus

- `testdata/crd/`: the CRD stylesheets and the MF schemas and code lists they read. They are copied unchanged,
  with a manifest of addresses and SHA-256 checksums; `go -C tools/crdfetch run . verify -root ../../testdata/crd`
  checks them.
- `testdata/samples/`: 20 fictitious documents, each valid against its schema: 10 FA(3) invoices covering 280 of
  the 285 FA(3) elements the stylesheet refers to, 4 FA(2) invoices, 1 VAT-UE(5) declaration, 2 PIT-11(29)
  declarations and 3 JPK_V7M(3) files.
- `testdata/oracle/`: what xsltproc (libxslt 1.1.35) makes of them. `tools/oracle` makes these files again.
- `testdata/cases/`: synthetic stylesheets for single instructions and for errors.
- `testdata/w3c/`: the manifest of the W3C XSLT test suite files that the XSLT 1.0 cases use (pinned commit,
  sizes, SHA-256) and `known.tsv`, the cause of every difference from xsltproc. The suite itself is downloaded by
  `tools/w3cfetch`.

## W3C conformance

```sh
go -C tools/w3cfetch run . fetch -root ../../testdata/w3c
go -C tools/w3crun run . -check
```

The 2038 cases of [w3c/xslt30-test](https://github.com/w3c/xslt30-test) marked for XSLT 1.0 run through xsltproc
and goxsltgo; the outputs are compared byte for byte, then up to attribute order. On 2026-12-13 at commit
`b3088a3`: 1718 equal, 22 equal up to attribute order, 149 refused by both, 106 different and 43 skipped (features
neither can be given on the command line, such as an initial template). The 106 differences: 67 where xsltproc
departs from XSLT or XPath 1.0, 30 stylesheets that need XSLT 2.0, 6 external DTDs, 2 the same XML written
differently, 1 EXSLT. `-check` fails on any difference not explained in `testdata/w3c/known.tsv`. Method:
[docs/conformance.md](docs/conformance.md); results: [docs/results/w3c.md](docs/results/w3c.md).

## How the comparison was measured

```sh
cd tools/compare
go run -tags cgocandidates . -repo ../.. -runs 20
```

Without `-tags cgocandidates` the tool runs only the pure-Go candidates and needs no C compiler. It runs every
candidate offline on the 20 samples, compares each page with xsltproc's in four ways, times
compiling and transforming (median of 20 runs), and builds a small program per pure-Go candidate to measure size. It writes
`docs/results/compare.tsv`, `compare-size.tsv` and `compare.md`. Candidate versions, settings, the machine and the
known sources of noise are in [docs/methodology.md](docs/methodology.md).

## Documentation

- [docs/roadmap.md](docs/roadmap.md): the plan
- [docs/adr/](docs/adr/): decisions
- [docs/errors.md](docs/errors.md): error codes
- [requirements/](requirements/): requirements
- [docs/testing.md](docs/testing.md), [docs/test-log.md](docs/test-log.md): tests and measurements
- [docs/methodology.md](docs/methodology.md): the method of the comparison
- [docs/conformance.md](docs/conformance.md): the W3C test suite run
- [docs/provenance.md](docs/provenance.md): provenance
- [docs/CHANGELOG.md](docs/CHANGELOG.md): changes

## License

Apache 2.0, see [LICENSE](LICENSE). The CRD stylesheets and schemas in `testdata/crd/` are official documents of the
Polish Ministry of Finance, and `testdata/oracle/` holds xsltproc's output; see [NOTICE](NOTICE).
