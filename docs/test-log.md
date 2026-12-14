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
| 2026-12-07 | working tree on `c11aa99` + new samples | CRD samples after adding 2 fictitious PIT-11(29) declarations (`umowa-o-prace`; `korekta-nierezydent`: correction, non-resident, PIT-R and ORD-ZU attachments) and 3 fictitious JPK_V7M(3) files (`miesiac`, `korekta-zwrot`, `tylko-ewidencja`), all valid against their `schemat.xsd` (`xmllint --schema`, offline catalog) | 60 / 60: 57 equal to xsltproc, 3 (`pit-11-29/korekta-nierezydent`, all layers) equal except one `xmlns:tns` declaration that goxsltgo adds and xsltproc omits (XSLT 1.0 §7.1.1, ADR 0003, `testdata/samples/differences.tsv`) | `go test -run TestCorpusOracle -v ./xslt` |
| 2026-12-07 | working tree after the move to the module `goxpathgo` (`70e46ec`) | CRD samples, 20 files in three layers | 60 / 60, the same result as the run above (57 equal to xsltproc, 3 with the one documented `xmlns:tns` declaration) | `go test -run TestCorpusOracle -v ./xslt` |

### Comparison runs

| Date | Commit | Corpus | Result | Raw output |
|---|---|---|---|---|
| 2026-12-07 | `d25f936` (library code) | CRD samples (15) with go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 | same visible text as xsltproc: goxsltgo 15, knroy/go-xml 15, others 0; same bytes (layers 2 and 3): goxsltgo 15, others 0 | `docs/results/compare.md`, method `docs/methodology.md` |
| 2026-12-07 | `d582e15` (goxpathgo `842f29c`) | CRD samples (20, five families) with the same candidates | same visible text and HTML tree as xsltproc: goxsltgo 20, knroy/go-xml 20, others 0; same bytes (layers 2 and 3): goxsltgo 19 (the twentieth is the ADR 0003 difference listed in `differences.tsv`), others 0; speedata/goxslt errors on 6 | `docs/results/compare.md`, method `docs/methodology.md` |

### Fuzzing

Short local checks only (owner's Mac, Apple M-series, `-parallel 2`); the release campaigns will run on the
fuzzing stations.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompileEval` (`internal/xpath`) | owner's Mac (darwin/arm64) | 2026-12-07 | 41 s | 2 | 0.02 | 3 990 296 | 577 | 0 |
| `FuzzCompile` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 40 s | 2 | 0.02 | 3 077 216 | 147 | 0 |
| `FuzzTransformFA3` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 31 s | 2 | 0.02 | 646 593 | 2 | 0 |

Campaign on commit `d25f936`, before the move to goxpathgo, with goxsltgo's own copy of XPath in
`internal/xpath`. It was queued as the release campaign and kept running after ADR 0004, so it is not one: the code
it tested is no longer in the library, though `internal/xpath` moved to goxpathgo almost unchanged. The three
fuzzers ran at once on M6, 2 processes each. Test binary built with `-fuzz` (the logs start with `gathering
baseline coverage`), Go 1.26.6.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompileEval` (`internal/xpath`) | M6 (darwin/arm64) | 2026-12-08 05:36–17:36 | 12 h | 2 | 24.0 | 4 987 025 395 | 1347 | 0 |
| `FuzzCompile` (`./xslt`) | M6 (darwin/arm64) | 2026-12-08 05:36–17:36 | 12 h | 2 | 24.0 | 2 640 702 248 | 712 | 0 |
| `FuzzTransformFA3` (`./xslt`) | M6 (darwin/arm64) | 2026-12-08 05:36–17:36 | 12 h | 2 | 24.0 | 1 897 858 221 | 858 | 0 |

Campaign on commit `d39f6ce`: goxsltgo on goxpathgo `842f29c`, whose `./xpath` code is the code that goxpathgo
v0.1.0 released after its own campaign on `d52b269` (see the goxpathgo test log). Queued on M6 and moved to pgx2
before it started, then run outside pgx2's night window at the owner's request (2026-12-08). Both fuzzers ran at
once, 9 processes each, 18 in all; on pgx2 only the 10 fast cores count, so core hours are wall clock × processes
× 10/18. Test binary built with `-fuzz`, Go 1.26.6. Fuzz caches of all three jobs removed after the campaigns; no
failing input, so nothing was added to `testdata/fuzz`.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-08 10:35–15:23 | 4 h 48 min | 9 | 24.0 | 2 832 466 218 | 953 | 0 |
| `FuzzTransformFA3` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-08 10:35–15:23 | 4 h 48 min | 9 | 24.0 | 2 091 897 946 | 872 | 0 |

## v0.1.0 (2026-12-10)

Released from the commit tagged `v0.1.0` (signed tag), with goxpathgo v0.1.0. The library code is that of
`d39f6ce`, on which the campaign above ran (2 fuzzers, 24 core hours each, no failure); goxpathgo v0.1.0 has the
XPath code of `842f29c`, used at `d39f6ce`, and its own release campaign (goxpathgo test log). The comparison in the
README was measured at `d582e15`, with the same library and XPath code.

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-10 | `24c882b` | unit tests with the race detector, the CRD corpus in three layers, the tests of the four tools, the CRD manifest, a build without cgo | pass; 43 files match the manifest | `go test -race ./...`, `go -C tools/<tool> test ./...`, `go -C tools/crdfetch run . verify -root ../../testdata/crd`, `CGO_ENABLED=0 go build ./...` |

## Unreleased (stage B, on top of v0.1.0)

### Fuzzing

Campaign on commit `5654cfa` (stage B steps 1–5: sort, keys, format-number, strip-space, apply-imports,
attribute sets, namespace aliases) on M5 Pro (darwin/arm64, Apple M5 Pro), 2026-12-10 18:28 to 2026-12-11 02:28.
All four fuzzers ran at once, 3 processes each, 12 in all; test binary built with `-fuzz`, Go 1.26.6. The fuzz
cache was removed after the campaign; no failing input was found, so nothing was added to `testdata/fuzz`.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xslt`) | M5 Pro (darwin/arm64) | 2026-12-10 18:28–02:28 | 8 h | 3 | 24.0 | 2 425 429 462 | 696 | 0 (see note) |
| `FuzzTransformFA3` (`./xslt`) | M5 Pro (darwin/arm64) | 2026-12-10 18:28–02:28 | 8 h | 3 | 24.0 | 1 673 771 822 | 868 | 0 |
| `FuzzFormatNumber` (`./xslt`) | M5 Pro (darwin/arm64) | 2026-12-10 18:28–02:28 | 8 h | 3 | 24.0 | 2 942 954 697 | 189 | 0 |
| `FuzzStripSpace` (`./xslt`) | M5 Pro (darwin/arm64) | 2026-12-10 18:28–02:28 | 8 h | 3 | 24.0 | 2 429 637 484 | 775 | 0 |

Note on `FuzzCompile`: the run ended with `--- FAIL: FuzzCompile (28801.01s)` and the single line
`context deadline exceeded`, at the moment `-fuzztime` ran out, with no failing input and no worker error; one
local run of 60 s on 2026-12-10 ended the same way. This is a race in the Go 1.26.6 fuzz coordinator, not a
failure of the fuzz target: `internal/fuzz` suppresses the end-of-time error only when it equals the error of
its child context `fuzzCtx`, but `context` closes the parent's done channel and stores its error (read without a
lock) before it cancels the children, so the coordinator can see the deadline on the parent while `fuzzCtx` still
has no error, and then reports the deadline as the fuzzing error. All executions before that passed.

`FuzzCompile` was run again on the same commit `5654cfa` on M6 (darwin/arm64, Apple M6), alone, 6 processes, and
ended with `PASS`. The fuzz cache was removed after the run.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xslt`) | M6 (darwin/arm64) | 2026-12-11 12:00–16:00 | 4 h | 6 | 24.0 | 2 871 875 322 | 569 | 0 |

### Comparison runs

| Date | Commit | Corpus | Result | Raw output |
|---|---|---|---|---|
| 2026-12-11 | `638179e` (goxpathgo v0.1.0) | CRD samples (20, five families; PIT-11 and JPK_V7M with the fictitious tax numbers of `029ba62`) with go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 | the same as at `d582e15`: same visible text and HTML tree as xsltproc: goxsltgo 20, knroy/go-xml 20, others 0; same bytes (layers 2 and 3): goxsltgo 19 (the ADR 0003 difference in `differences.tsv`), others 0; speedata/goxslt errors on 6 | `docs/results/compare.md`, method `docs/methodology.md` |

### Fuzzing after the change to `strconv`

Campaign on commit `638179e`, which changed only `format-number()` (`xslt/decimal.go`, exact decimal from `strconv`
instead of `math/big`) since `5654cfa`. Queued on M5 Pro and moved to pgx1 before it started, run outside pgx1's
night window at the owner's request (2026-12-11). 18 processes; on pgx1 only the 10 fast cores count, so core hours
are wall clock × 10. Test binary built with `-fuzz` (the log starts with `gathering baseline coverage`), Go 1.26.6;
the run ended with `PASS`. The fuzz cache was removed; no failing input, so nothing was added to `testdata/fuzz`.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzFormatNumber` (`./xslt`) | pgx1 (linux/arm64, GB10) | 2026-12-11 21:07–23:31 | 2 h 24 min | 18 | 24.0 | 4 713 128 772 | 146 | 0 |

## v0.2.0 (2026-12-12)

Released from the commit tagged `v0.2.0` (signed tag), with goxpathgo v0.1.0 and goxmlgo v0.5.0. The library code is
that of `638179e`. Fuzzing of that code: the campaign on `5654cfa` above (four fuzzers, 24 core hours each, and
`FuzzCompile` again on M6, 24 core hours), whose code differs from `638179e` only in `xslt/decimal.go`, and the
campaign on `638179e` for `FuzzFormatNumber` (24 core hours); no failure. The comparison in the README was
measured at `638179e`.

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-11 | `638179e` + release documents | unit tests with the race detector, the CRD corpus in three layers, the tests of the four tools, the CRD manifest, a build without cgo | pass; 43 files match the manifest | `go test -race ./...`, `go -C tools/<tool> test ./...`, `go -C tools/crdfetch run . verify -root ../../testdata/crd`, `CGO_ENABLED=0 go build ./...` |

## Unreleased (stage B, on top of v0.2.0)

### Corpus runs

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-13 | working tree on top of `3073d56` (the fixes below) | W3C XSLT test suite, the 2038 XSLT 1.0 cases at `fddf1cf9`, against xsltproc (libxml 20913, libxslt 10135) | 1720 equal, 18 equal up to attribute order, 149 both refuse, 108 differ, all reviewed and explained in `testdata/w3c/known.tsv` (61 xsltproc departs from the recommendation, 30 XSLT 2.0, 7 open, 6 external DTD, 2 equivalent, 1 API, 1 EXSLT), 43 skipped | `tools/w3crun -check`, [conformance.md](conformance.md), [results/w3c.md](results/w3c.md) |

The first run of the suite (before the fixes) found four faults in goxsltgo, fixed in the same change: attributes in a
namespace lost their namespace or got an undeclared prefix in the output, the text method wrote comments and
processing instructions, `exclude-result-prefixes` was read on any XSLT element instead of only `xsl:stylesheet`, and a
variable in a template or key pattern was accepted.

After the owner's decisions on open questions 12–14 ("the decisions are to follow the standards"):

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-13 | working tree on top of `c1f5214` (the owner's decisions on open questions 12–14) | W3C XSLT test suite, as above | 1718 equal, 22 equal up to attribute order, 149 both refuse, 106 differ, all explained in `testdata/w3c/known.tsv` (67 xsltproc departs from the recommendation, 30 XSLT 2.0, 6 external DTD, 2 equivalent, 1 EXSLT), none open, 43 skipped | `tools/w3crun -check`, [results/w3c.md](results/w3c.md) |
| 2026-12-13 | `b3088a3` (goxmlgo v0.6.0, clean tree) | CRD samples (20, five families) with go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 | agreement the same as at `638179e`: same visible text and HTML tree as xsltproc: goxsltgo 20, knroy/go-xml 20, others 0; same bytes (layers 2 and 3): goxsltgo 19, others 0; speedata/goxslt errors on 6. FA(3): compile 3.29 ms, transform 0.63 ms; 1,153 kB added to a program | `docs/results/compare.md`, method `docs/methodology.md` |

### Fuzzing

Campaign on `b3088a3`, started 2026-12-13 19:39 on pgx2 (linux/arm64, GB10): the five fuzzers of package `xslt`
together, 3 processes each for 12 h by the clock, that is 24 core hours each (15 processes, counted at 10 fast cores).
Results are added when it ends.

The campaign ended on 2026-12-14 at 07:39 with no failure: 60 h by the clock in all, 120 core hours, 12 317 101 449
executions. No fuzzer wrote a failing input, so nothing was added to `testdata/fuzz`; the fuzz cache on the
station was removed.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompile` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-13 19:39 – 2026-12-14 07:39 | 12 h | 3 | 24.0 | 2 454 551 455 | 903 | 0 |
| `FuzzTransformFA3` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-13 19:39 – 2026-12-14 07:39 | 12 h | 3 | 24.0 | 1 738 491 742 | 856 | 0 |
| `FuzzFormatNumber` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-13 19:39 – 2026-12-14 07:39 | 12 h | 3 | 24.0 | 4 532 131 415 | 142 | 0 |
| `FuzzStripSpace` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-13 19:39 – 2026-12-14 07:39 | 12 h | 3 | 24.0 | 2 492 694 448 | 775 | 0 |
| `FuzzNumber` (`./xslt`) | pgx2 (linux/arm64, GB10) | 2026-12-13 19:39 – 2026-12-14 07:39 | 12 h | 3 | 24.0 | 1 099 232 389 | 2 613 | 0 |

## v0.3.0 (2026-12-14)

Released from the commit tagged `v0.3.0` (signed tag), with goxpathgo v0.1.0 and goxmlgo v0.6.0. The library code is
that of `b3088a3`; its fuzzing is the campaign above (five fuzzers, 24 core hours each, no failure). The comparison in
the README was measured at `b3088a3`.

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | `b3088a3` + release documents | unit tests with the race detector, the CRD corpus in three layers, the tests of the six tools, the CRD and W3C manifests, the W3C suite against known.tsv, a build without cgo | pass; 43 CRD files and 5662 W3C files match the manifests; no unexplained W3C difference | `go test -race ./...`, `go -C tools/<tool> test ./...`, `go -C tools/crdfetch run . verify -root ../../testdata/crd`, `go -C tools/w3cfetch run . verify -root ../../testdata/w3c`, `go -C tools/w3crun run . -check`, `CGO_ENABLED=0 go build ./...` |

## Unreleased (on top of v0.3.0)

### Corpus runs

The comparison runs up to 2026-12-13 gave speedata/goxslt a broken copy of the stylesheets: namespace URIs were
replaced along with file addresses, so no template matched, and relative paths broke addresses kept in variables.
Its results there (0 pages with the same text) are not the candidate's; the other candidates were not affected.
Found on 2026-12-14 while running jbowtie/ratago and wamuir/go-xslt internally; fixed in `tools/compare`.

| Date | Commit | What | Result | How |
|---|---|---|---|---|
| 2026-12-14 | `3273e8d` + the corrected copy for speedata/goxslt (library code of `b3088a3`) | CRD samples (20, five families) with go-xslt/xslt 0.1.0, knroy/go-xml 2.3.1, speedata/goxslt 0.0.6 | same visible text as xsltproc: goxsltgo 20, knroy/go-xml 20, speedata/goxslt 15, go-xslt/xslt 0; same HTML tree: 20, 20, 14, 0; same bytes (layers 2 and 3): goxsltgo 19, others 0; speedata/goxslt errors on 2 (PIT-11). FA(3): goxsltgo compile 2.79 ms, transform 0.59 ms | `docs/results/compare.md`, method `docs/methodology.md` |
| 2026-12-14 | `cdf19b7` + the two cgo candidates (library code of `b3088a3`) | the same, with wamuir/go-xslt 0.1.5 (libxslt 1.1.35) and jbowtie/ratago (commit of 2020-04-01, libxml2 2.9.13) added by `-tags cgocandidates` | same visible text and HTML tree as xsltproc: goxsltgo 20, knroy/go-xml 20, wamuir/go-xslt 20, speedata/goxslt 15/14, go-xslt/xslt 0, jbowtie/ratago 0; same bytes: wamuir/go-xslt 20 (it is libxslt), goxsltgo 19, others 0. FA(3) compile/transform: goxsltgo 2.86/0.60 ms, wamuir/go-xslt 2.16/0.71 ms, jbowtie/ratago 2.17/1.12 ms | `docs/results/compare.md`, method `docs/methodology.md` |
