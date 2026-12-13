# W3C XSLT test suite: goxsltgo against xsltproc

Written by `tools/w3crun` from the XSLT 1.0 cases of https://github.com/w3c/xslt30-test at the commit pinned in
`testdata/w3c/manifest.tsv` (fetched by `tools/w3cfetch`), run on 2026-12-13. The oracle is
xsltproc (Using libxml 20913, libxslt 10135 and libexslt 820), run as a black box; the expected results of the suite are not used
(ADR 0005, decision 3). One line per case: `w3c-raw.tsv`; the goxsltgo commit is in `docs/test-log.md`.

| status | cases |
|---|--:|
| equal | 1720 |
| equal-attr-order | 18 |
| equal-whitespace | 0 |
| both-error | 149 |
| different | 62 |
| only-xsltproc-error | 1 |
| only-goxsltgo-error | 45 |
| skipped | 43 |
| **total** | **2038** |

Statuses: `equal` byte for byte; `equal-attr-order` equal after sorting the attributes and namespace declarations of
every start tag (XSLT does not fix their order); `equal-whitespace` equal after that and collapsing white space;
`both-error` both refuse (the stylesheet or the transformation); `different` both succeed with different output;
`only-…-error` one of them refuses; `skipped` the case cannot be run by an XSLT 1.0 processor through xsltproc's
command line.

## Differences, by cause

Every case where the two disagree (`different`, `only-…-error`) was reviewed by hand; the cause of each is in
`testdata/w3c/known.tsv` (categories explained at its top).

| cause | cases |
|---|--:|
| spec | 61 |
| xslt2 | 30 |
| open | 7 |
| dtd | 6 |
| equivalent | 2 |
| api | 1 |
| exslt | 1 |
| not explained | 0 |

## Skipped, by reason

| reason | cases |
|---|--:|
| feature XML_1.1 | 15 |
| initial template or mode (no xsltproc option) | 11 |
| source mapped to a URI | 11 |
| feature schema_aware | 4 |
| environment with schema, resource or collection | 2 |

## Errors only in goxsltgo, by code

| code | cases |
|---|--:|
| `xpath-syntax` | 17 |
| `xslt-stylesheet` | 10 |
| `xslt-unsupported` | 10 |
| `xml-parse` | 6 |
| `xpath-unknown-function` | 1 |
| `xslt-resolve` | 1 |

## By test set

| test set | equal | equal-attr-order | equal-whitespace | both-error | different | only-xsltproc-error | only-goxsltgo-error | skipped |
|---|--:|--:|--:|--:|--:|--:|--:|--:|
| apply-templates | 14 | 1 | 0 | 1 | 0 | 0 | 2 | 0 |
| attribute | 9 | 1 | 0 | 3 | 0 | 0 | 0 | 0 |
| attribute-set | 28 | 7 | 0 | 0 | 2 | 0 | 1 | 0 |
| avt | 14 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| axes | 173 | 1 | 0 | 0 | 8 | 0 | 0 | 0 |
| backwards | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 |
| boolean | 83 | 0 | 0 | 2 | 0 | 0 | 4 | 0 |
| bug | 44 | 1 | 0 | 0 | 2 | 0 | 2 | 6 |
| call-template | 21 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| choose | 25 | 0 | 0 | 2 | 1 | 0 | 0 | 0 |
| collations | 0 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| construct-node | 2 | 0 | 0 | 2 | 0 | 0 | 0 | 0 |
| copy | 48 | 2 | 0 | 1 | 0 | 0 | 4 | 0 |
| core-function | 85 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| data-manipulation | 28 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| docbook | 0 | 0 | 0 | 0 | 0 | 0 | 2 | 0 |
| document | 1 | 0 | 0 | 2 | 0 | 0 | 0 | 5 |
| element | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 |
| expression | 52 | 0 | 0 | 1 | 0 | 0 | 0 | 1 |
| format-number | 31 | 0 | 0 | 0 | 2 | 0 | 4 | 0 |
| function-available | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| id | 22 | 0 | 0 | 1 | 3 | 0 | 0 | 0 |
| import | 16 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| include | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| initial-mode | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 |
| key | 42 | 0 | 0 | 9 | 1 | 0 | 1 | 2 |
| lre | 13 | 0 | 0 | 0 | 5 | 0 | 0 | 0 |
| match | 39 | 0 | 0 | 1 | 1 | 0 | 0 | 0 |
| math | 105 | 0 | 0 | 0 | 1 | 0 | 4 | 0 |
| message | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| mode | 17 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| namespace | 104 | 4 | 0 | 5 | 23 | 0 | 3 | 3 |
| namespace-alias | 9 | 0 | 0 | 0 | 0 | 1 | 0 | 2 |
| node | 21 | 1 | 0 | 0 | 0 | 0 | 1 | 0 |
| nodetest | 2 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| number | 77 | 0 | 0 | 106 | 8 | 0 | 0 | 0 |
| output | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| package-version | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |
| path | 10 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| position | 175 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| predicate | 51 | 0 | 0 | 2 | 0 | 0 | 0 | 0 |
| select | 85 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| sequence | 2 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |
| sort | 31 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| string | 116 | 0 | 0 | 0 | 0 | 0 | 5 | 0 |
| strip-space | 13 | 0 | 0 | 4 | 2 | 0 | 2 | 4 |
| system-property | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| template | 5 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| type | 0 | 0 | 0 | 1 | 0 | 0 | 0 | 0 |
| use-when | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| validation | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 1 |
| variable | 68 | 0 | 0 | 1 | 0 | 0 | 1 | 1 |
| version | 12 | 0 | 0 | 0 | 1 | 0 | 0 | 0 |
| whitespace | 13 | 0 | 0 | 3 | 0 | 0 | 9 | 0 |
| xml-version | 0 | 0 | 0 | 0 | 0 | 0 | 0 | 15 |
| xpath-default-namespace | 4 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
