# Methodology of the comparison

Every number and every row in the README that compares goxsltgo with another XSLT processor leads here. This file
says what was measured, on what input, with which versions, on which machine and with which commands, so that
anyone can repeat the measurement. The raw results are in [`results/`](results/): `compare.tsv`,
`compare-size.tsv`, and `compare.md`, which is generated from them.

## Rules

- **Input** is in the repository: the CRD stylesheets and the MF files they read (`testdata/crd/`, with a manifest
  of addresses and SHA-256 checksums; `tools/crdfetch` downloads them again and checks them) and the samples
  (`testdata/samples/`, fictitious invoices and declarations, each valid against its schema). No private files.
- **The reference** is xsltproc (libxml 2.9.13, libxslt 1.1.35, as shipped with macOS), run by `tools/oracle`. Its
  outputs are committed in `testdata/oracle/`. goxsltgo follows the W3C recommendation in four places where
  xsltproc does not ([adr/0003](adr/0003-spec-over-xsltproc.md)). None of these four constructs occurs in the CRD
  stylesheets, so this choice does not affect any number here.
- **The tool** is `tools/compare`, a separate Go module in this repository.
- **Candidates are only run**, through their public API, as documented in their README and `go doc`. Their
  source code is not read ([provenance.md](provenance.md)).
- When the input, a candidate's version, the method or a result changes, the whole measurement is run again with
  the same tool. Numbers are not edited by hand.

## Command

```sh
cd tools/compare
go run -tags cgocandidates . -repo ../.. -runs 20   # all six candidates, as in the README
go run . -repo ../.. -runs 20                       # only the pure-Go candidates; no C compiler needed
```

The build tag `cgocandidates` adds the two candidates that need cgo (`cgo_candidates.go`). It needs a C compiler
and the libxml2 and libxslt headers: on macOS those of the SDK that comes with Xcode or its command line tools; on
Linux the `libxml2-dev` and `libxslt1-dev` packages. The run takes about 20 seconds on an Apple M4. The tool works offline: every stylesheet, `xsl:import` and
`document()` is served from `testdata/crd/`, and any other address is refused.

## Candidates

The ranked candidates are processors written in pure Go; two that need cgo are measured for reference (below). knroy/go-xml (XSLT 2.0 and 3.0) and speedata/goxslt (XSLT 3.0,
described in its README as beta) are newer-version processors; they get the XSLT 1.0 stylesheets as they are
(`version="1.0"`). Each pure-Go candidate builds with `CGO_ENABLED=0`; the size measurement builds
with that setting. Versions are pinned in `tools/compare/go.mod`. That file says `go 1.26.4` rather than `go 1.26`, because
go-xslt/xslt and go-nokogiri/nokogiri require 1.26.4. The library itself requires only `go 1.26`. Every result file records the versions actually
linked, read from the build information.

| Candidate | Version | How it is called |
|---|---|---|
| goxsltgo | the working tree at the recorded commit (`replace ../..`) | `xslt.Compile` with `Options{BaseURI, Resolver}`, then `Stylesheet.Transform` |
| [go-xslt/xslt](https://github.com/go-xslt/xslt) | v0.1.0, with go-nokogiri/nokogiri v0.1.0 | `ParseStringWithResolver` with a `ResolverFunc`, then `nokogiri.XML` and `Stylesheet.Apply` |
| [knroy/go-xml](https://github.com/knroy/go-xml) | v2.3.1 (module `github.com/knroy/go-xml/v2`, the current major version) | `xdm.Parse` of the stylesheet, `xslt.Compile` with a `ModuleResolver`, then `Transform` with `TransformOptions.Documents` (a `DocumentResolver`) and `Serialize` |
| [speedata/goxslt](https://github.com/speedata/goxslt) | v0.0.6, with speedata/goxml v1.0.12 | `CompileFile`, then `goxml.Parse`, `Transform` and `SerializeWithOutput` |
| [wamuir/go-xslt](https://github.com/wamuir/go-xslt) (cgo) | v0.1.5, linked against libxml2 2.9.13 and libxslt 1.1.35 of macOS (`/usr/lib`, the same libraries as xsltproc) | `NewStylesheet` with a two-line stylesheet that imports the principal one by its `file:` URL in the copy described below (the API takes only the bytes of a stylesheet, without a base URI), then `Transform` |
| [jbowtie/ratago](https://github.com/jbowtie/ratago) (cgo) | commit of 2020-04-01 (pseudo-version `v0.0.0-20200401224626-3140c0a9b186`; no release), with jbowtie/gokogiri at the version it requires, linked against libxml2 2.9.13 | `gokogiri/xml.ReadFile` of the stylesheet in the copy below and `xslt.ParseStylesheet`, then `xml.Parse` of the document and `Stylesheet.Process` |

The two cgo candidates are shown in the README for reference and get no medals: they need a C compiler and C
libraries, which goxsltgo avoids by design, and wamuir/go-xslt runs libxslt, the engine of the reference
xsltproc, so it agrees with it by construction. Their program size is not measured: the size programs are built
with `CGO_ENABLED=0`, and the C libraries are linked dynamically.

Each candidate gets the same files. go-xslt/xslt documents its resolver for `xsl:include` and `xsl:import` only. In
this run it does not ask that resolver for `document()`, so the country name that the FA(3) stylesheet reads from
`KodyKrajow_v10-0E.xsd` stays empty ("()" instead of "(POLSKA)").

speedata/goxslt, wamuir/go-xslt and jbowtie/ratago have no resolver. Before the run the tool copies `testdata/crd/` to a temporary directory and
replaces every file address `http://crd.gov.pl/` in it with a path to that copy; the candidate then reads the
stylesheets from disk. Namespace URIs (`xmlns`, `targetNamespace`, `namespace`) are left as they are. The path is
relative, because speedata/goxslt does not accept an absolute one, but it leads to the same place from every file:
it starts with more `../` than any directory is deep, and extra `..` stop at the root. This copy is made outside
the timed part, and error messages show it as `<mirror>`.

Before 2026-12-14 the copy also replaced namespace URIs, so the templates did not match the documents, and used a
path relative to each file, which breaks an address that one module keeps in a variable and another passes to
`document()`. The earlier results of speedata/goxslt (0 pages with the same text) came from that broken copy, not
from the candidate.

Not measured:

- [go-ruby-xslt/xslt](https://github.com/go-ruby-xslt/xslt): its documentation describes it as the counterpart of
  go-xslt/xslt for the go-ruby stack. Its only published version (pseudo-version of 2026-11-20) requires Go 1.27.1,
  and the tools of this repository build with Go 1.26.

## Input

There are 20 samples in five stylesheet families. `testdata/samples/forms.tsv` maps each sample directory to its
stylesheet.

| Directory | Stylesheet | Samples |
|---|---|---:|
| `fa3` | KSeF invoice FA(3), `http://crd.gov.pl/wzor/2025/06/25/13775/styl.xsl` | 10 |
| `fa2` | KSeF invoice FA(2), `http://crd.gov.pl/wzor/2023/06/29/12648/styl.xsl` | 4 |
| `vat-ue5` | VAT-UE(5), `http://crd.gov.pl/wzor/2021/01/12/10293/styl.xsl` | 1 |
| `pit-11-29` | PIT-11(29), `http://crd.gov.pl/wzor/2022/11/09/11890/styl.xsl` | 2 |
| `jpk-v7m-3` | JPK_V7M(3), `http://crd.gov.pl/wzor/2025/12/19/14090/styl.xsl` | 3 |

The ten FA(3) samples together use 280 of the 285 FA(3) element names that the stylesheet refers to
([test-log.md](test-log.md)).

## What is compared

For each candidate and each sample, the output of the stylesheet as published is compared with
`testdata/oracle/<dir>/<name>.html`. There are four comparisons, from the most lenient to the strictest. A
candidate that returns an error, or panics, fails all four for that sample.

1. **text**: the visible text of the page is the same. Both pages are parsed with the HTML5 parser of
   `golang.org/x/net/html` and the text nodes are taken outside `<style>` and `<script>`. Whitespace is collapsed,
   and U+00A0 counts as a space. A reader of the invoice sees the same words in the same order.
2. **dom**: the parsed tree is the same: the same elements, attributes and text. Differences in how the same page
   is written are removed first:
   - `<meta http-equiv>` is dropped; XSLT 1.0 §16.2 says the processor should add it, and not every candidate
     does;
   - `xmlns` and `xmlns:*` attributes are dropped;
   - attributes are sorted;
   - whitespace in values and text is collapsed;
   - a boolean attribute whose value is its own name (`checked="checked"`) counts as `checked`.
3. **layer 3**: the bytes are the same after the normalization of [ADR 0002](adr/0002-oracle-comparison-layers.md).
   Every run of whitespace becomes one space, and a space that is the only thing between `>` and `<` is removed.
   This hides only the indentation that `indent="yes"` adds.
4. **layer 2**: the bytes are the same with `method="html" indent="no"`. A wrapper stylesheet imports the original
   and overrides `xsl:output`, and its output is compared with `<name>.noindent.html`.

The tool's tests check the comparison itself:

- `TestCanonical` checks that the canonical form removes only differences in how a page is written;
- `TestNormalizeLayer3` checks that the normalization is the one `tools/oracle` uses;
- `TestOursAgrees` checks that goxsltgo passes all four comparisons, so the adapter does not lower anyone's score.
  The exception is a sample listed in `testdata/samples/differences.tsv`, where goxsltgo follows the W3C
  recommendation and xsltproc does not ([ADR 0003](adr/0003-spec-over-xsltproc.md)). For such a sample the test
  requires text and dom to pass and the bytes of layers 3 and 2 to differ only by the listed insertion, exactly
  the listed number of times.

The measurement itself stays strict: a listed sample counts as a failure in layers 3 and 2, and the README
explains it in a footnote.

## Time

Two times are measured. **Compile** is one stylesheet with all its imports, from the bytes of the main stylesheet
to a reusable compiled stylesheet. **Transform** is one sample with a stylesheet compiled beforehand; it covers
parsing the input and serializing the output.

Each time is measured with one warm-up run followed by 20 timed runs, with `runtime.GC()` before each; the median
is recorded. Everything runs in one process, one candidate after another, single-threaded.

The tables give the median, over a family's samples, of these per-sample medians. In the README, FA(3) times are
compared only between candidates whose output has as many visible text pieces as the oracle's, that is, candidates
that render the whole page. A candidate that leaves most of the page out is faster for that reason alone.

Known sources of noise:

- the measurement runs on the owner's working Mac, with other programs running and on mains power;
- one run is a few milliseconds, so the scheduler and the garbage collector matter.

Differences under about 10 % should not be read as a ranking.

## Size and dependencies

The programs in `tools/compare/size/` read a stylesheet and a document, transform, and write the result. Each uses
only the public API, once per candidate. `size/baseline` reads the same two files and writes them without any XSLT.
Each program is built with:

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"
```

"Added to a program" is the size minus the size of `baseline`. "Modules outside the standard library" is the
output of `go list -deps` for the program, without the candidate's own module. The table counts modules, not
packages.

## Runs

| Date | goxsltgo commit | Machine | Raw result |
|---|---|---|---|
| 2026-12-07 | `d25f936` (library code as committed) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power | replaced by the next run; in the history of `docs/results/` at commit `e91b752` |
| 2026-12-07 | `d582e15` (clean tree; 20 samples, goxsltgo on goxpathgo `842f29c`) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power; other sessions running (load average about 7 at the start) | replaced by the next run; in the history of `docs/results/` at commit `d12c3e0` |
| 2026-12-11 | `638179e` (clean library code; stage B steps 1–5, goxpathgo v0.1.0) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power; other sessions running (load average about 2) | replaced by the next run; in the history of `docs/results/` at commit `b3088a3` |
| 2026-12-13 | `b3088a3` (clean tree; the whole of XSLT 1.0, goxmlgo v0.6.0) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power; other sessions running (load average about 2.6) | replaced by the next run (speedata/goxslt measured on a broken copy); in the history of `docs/results/` at commit `3273e8d` |
| 2026-12-14 | `3273e8d` + the corrected copy for speedata/goxslt (library code of `b3088a3`) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power; other sessions running (load average about 2) | replaced by the next run; in the history of `docs/results/` at commit `cdf19b7` |
| 2026-12-14 | `cdf19b7` + the two cgo candidates (`-tags cgocandidates`; library code of `b3088a3`) | Apple M4, macOS 27.0.1, Go 1.26.6, darwin/arm64, mains power, Xcode SDK; other sessions running (load average about 2.5) | [results/compare.md](results/compare.md), [compare.tsv](results/compare.tsv), [compare-size.tsv](results/compare-size.tsv) |
