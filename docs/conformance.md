# Conformance: the W3C XSLT test suite

goxsltgo is run on the XSLT 1.0 cases of the W3C XSLT test suite (https://github.com/w3c/xslt30-test) and its
output is compared with xsltproc's. This file says how, so that anyone can repeat the run. The summary of the last
run is [results/w3c.md](results/w3c.md), one line per case is [results/w3c-raw.tsv](results/w3c-raw.tsv), and every
run is listed in [test-log.md](test-log.md).

## Input

- **The suite is not in this repository.** [`testdata/w3c/manifest.tsv`](../testdata/w3c/manifest.tsv) pins the
  commit (`fddf1cf9`) and lists every file used, with its size and SHA-256. `tools/w3cfetch` downloads exactly these
  files from GitHub into `testdata/w3c/suite/` (ignored by git) and checks every sum.
- **Which cases**: those whose `<spec>` dependency names XSLT 1.0 (`XSLT10+`, `XSLT10 XSLT20`); 2038 cases in 56
  test sets. Many of their stylesheets say `version="2.0"` and run in forwards-compatible mode (XSLT 1.0
  section 2.5).
- **Licence**: W3C publishes its test suites under the W3C Test Suite Licence and the 3-clause BSD licence
  (https://www.w3.org/copyright/test-suites-licenses/); the owner accepted this on 2026-12-10 (ADR 0005,
  decision 3).

## The oracle

The expected results of the suite are **not** used: they are written for an XSLT 3.0 processor running 1.0
stylesheets in backwards-compatible mode, often as XPath 3.1 assertions, and some of them a 1.0 processor cannot
give. The reference is xsltproc, run as a black box, as for the CRD corpus. Where xsltproc departs from the
recommendation, goxsltgo follows the recommendation (ADR 0003).

## Command

```sh
cd tools/w3cfetch && go run . fetch -root ../../testdata/w3c   # download and check the suite
cd tools/w3crun && go run . -check                              # run, write docs/results/w3c.md and w3c-raw.tsv
cd tools/w3crun && go run . -show namespace-3108                # both outputs of one case
```

`w3cfetch update` selects the files again at the pinned commit and rewrites the manifest; it is needed only when
the pinned commit changes.

## What a case does

- The principal stylesheet is compiled with its `file:` URL as base URI; imported, included and `document()` files
  are read from the suite only. xsltproc gets `--nonet` and runs in the test set's directory.
- The source document is the environment's `.` source (a file, or inline content given to xsltproc on standard
  input). goxsltgo gets it through `TransformURI` with the `file:` URL of the file, or of the test set for inline
  content, as its base URI. A case without a source gets `<dummy/>`, as XSLT 1.0 has no transformation without one.
- Parameters given as literals (`'text'`, numbers) are passed as strings to both (`--stringparam`).
- **Skipped** (the reason is in the summary): cases needing XML 1.1, a schema-aware processor, an initial template
  or mode (xsltproc has no option for them), a static parameter or one that is not a literal, a source mapped to a
  URI, or an environment with a schema, resource or collection.

## Statuses and causes

Outputs are compared byte for byte, then after sorting the attributes and namespace declarations of every start tag,
then also after collapsing white space. A case where both refuse the stylesheet or the transformation counts as
agreement (`both-error`).

Every case where they disagree was reviewed by hand. [`testdata/w3c/known.tsv`](../testdata/w3c/known.tsv) gives
each one a cause: `spec` (xsltproc departs from XSLT or XPath 1.0), `xslt2` (the stylesheet needs XSLT or XPath 2.0),
`dtd` (goxmlgo never reads an external DTD subset or external entities), `exslt`, `equivalent` (the same XML written
differently) and `open` (not decided yet; listed in `docs/adr/open-questions.md`). With `-check` the tool
fails when a difference is not in `known.tsv`, or when a listed case no longer differs, so the run works as a
regression test.

## Machine

The run takes a few seconds; xsltproc is the one shipped with macOS (libxml 2.9.13, libxslt 1.1.35). The date and
the goxsltgo commit of each run are in [test-log.md](test-log.md).
