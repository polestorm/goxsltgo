# Test log

Release, fuzzing and corpus runs, newest last. Entries are appended, never edited. Times are local (Europe/Warsaw).

## Unreleased (stage A, working tree on top of `fd3f3d5`)

### Corpus runs

| Date | Commit | Corpus | Result | Raw output |
|---|---|---|---|---|
| 2026-12-07 | working tree on `fd3f3d5` | CRD samples, 3 forms × 3 layers (ADR 0002), 27 comparisons | 27 / 27 equal to xsltproc (layers 1–2 byte for byte, layer 3 after normalization; layer 3 differs byte for byte only in indentation) | `go test -run TestCorpusOracle -v ./xslt`; expected files `testdata/oracle/` |
| 2026-12-07 | working tree on `fd3f3d5` | synthetic cases, 14 stylesheets | 14 / 14 equal to xsltproc (13 byte for byte, 1 after normalization) | `go test -run TestCases -v ./xslt`; expected files `testdata/oracle/cases/` |
| 2026-12-07 | working tree on `fd3f3d5` | error cases, 18 stylesheets | 18 / 18 rejected with the expected code; xsltproc rejects 17 (ADR 0003) | `go test -run TestErrorCases -v ./xslt`; `testdata/oracle/README.md` |

### Fuzzing

Short local checks only (owner's Mac, Apple M-series, `-parallel 2`); the release campaigns will run on the
fuzzing stations.

| Fuzzer | Station | Date | Wall clock | Processes | Core hours | Execs | New inputs | Failures |
|---|---|---|---|---|---|---|---|---|
| `FuzzCompileEval` (`internal/xpath`) | owner's Mac (darwin/arm64) | 2026-12-07 | 41 s | 2 | 0.02 | 3 990 296 | 577 | 0 |
| `FuzzCompile` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 40 s | 2 | 0.02 | 3 077 216 | 147 | 0 |
| `FuzzTransformFA3` (`./xslt`) | owner's Mac (darwin/arm64) | 2026-12-07 | 31 s | 2 | 0.02 | 646 593 | 2 | 0 |
