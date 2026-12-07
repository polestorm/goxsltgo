# Test log

Release, fuzzing and corpus runs, newest last. Entries are appended, never edited. Times are local (Europe/Warsaw).

## Unreleased (stage A, working tree on top of `fd3f3d5`)

### Corpus runs

| Date | Commit | Corpus | Result | Raw output |
|---|---|---|---|---|
| 2026-12-07 | working tree on `fd3f3d5` | CRD samples, 3 forms × 3 layers (ADR 0002), 27 comparisons | 27 / 27 equal to xsltproc (layers 1–2 byte for byte, layer 3 after normalization; layer 3 differs byte for byte only in indentation) | `go test -run TestCorpusOracle -v ./xslt`; expected files `testdata/oracle/` |
| 2026-12-07 | `72f5c08` + new samples | CRD samples after adding 6 fictitious FA(3) invoices covering the rarer sections (`pelna`, `korekta`, `zaliczka`, `rozliczeniowa`, `uproszczona-marza`, `korekta-zaliczkowej`; all valid against `schemat.xsd`); FA(3) now covers 280 of the 285 FA(3) element names the stylesheet refers to | 45 / 45 equal to xsltproc (FA(3) 30, FA(2) 12, VAT-UE(5) 3) | `go test -run TestCorpusOracle -v ./xslt` |
| 2026-12-07 | `72f5c08` | 4 FA(3) files made by programs (2 by the ksefbridge converter, 2 from ksefbridge and xml.pro test data); run locally, not in the repository; one is derived from a customer's document, so this run **cannot be repeated from outside** — its public counterpart is the CRD sample set above | 12 / 12 equal to xsltproc | ad hoc comparison program in a scratch directory, same three layers as ADR 0002 |
| 2026-12-07 | working tree on `fd3f3d5` | synthetic cases, 14 stylesheets | 14 / 14 equal to xsltproc (13 byte for byte, 1 after normalization) | `go test -run TestCases -v ./xslt`; expected files `testdata/oracle/cases/` |
| 2026-12-07 | working tree on `fd3f3d5` | error cases, 18 stylesheets | 18 / 18 rejected with the expected code; xsltproc rejects 17 (ADR 0003) | `go test -run TestErrorCases -v ./xslt`; `testdata/oracle/README.md` |

### Comparison runs

| Date | Commit | Corpus | Result | Raw output |
|---|---|---|---|---|
| 2026-12-07 | `d25f936` (library code) | CRD samples (15) with go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 | same visible text as xsltproc: goxsltgo 15, knroy/go-xml 15, others 0; same bytes (layers 2 and 3): goxsltgo 15, others 0 | `docs/results/compare.md`, method `docs/methodology.md` |

### Fuzzing

Short local checks only (owner's Mac, Apple M-series, `-parallel 2`); the release campaigns will run on the
fuzzing stations.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompileEval` (`internal/xpath`) | owner's Mac (darwin/arm64) | 2026-12-07 | 41 s | 2 | 0.02 | 3 990 296 | 577 | 0 |
| `FuzzCompile` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 40 s | 2 | 0.02 | 3 077 216 | 147 | 0 |
| `FuzzTransformFA3` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 31 s | 2 | 0.02 | 646 593 | 2 | 0 |
