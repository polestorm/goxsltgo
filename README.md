# goxsltgo

XSLT 1.0 and XPath 1.0 in pure Go: transform XML with an XSL stylesheet into HTML, XML or text. No cgo; built on
[goxmlgo](https://github.com/polestorm/goxmlgo) of the same family. Written from the W3C recommendations.

**Status: planning.** No library code yet. The first stage (done 2026-12-07) measured which XSLT and XPath features the official stylesheets
of the Polish Central Repository of Templates (CRD) use — for example the visualisation of the KSeF invoice FA(3) —
and set the scope of v0.1 from that: `docs/results/crd-usage.md`. Plan: `docs/roadmap.md`; measurement: `docs/measurement.md`; proposed scope:
`docs/adr/0001-scope-and-acceptance.md`.
