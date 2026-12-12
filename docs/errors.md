# Error codes

Every error returned by `Compile` and `Transform` is a `*xslt.Error`. Its `Code` is one of the codes below
and never changes its meaning; `Message` is English text for people and may change between versions. `URI`,
`Line` and `Column` point at the stylesheet element (or document) the error is about, when known; `Err` holds
the underlying error (an XPath error, a Resolver error, a parse error).

| Code | Constant | When |
|---|---|---|
| `xml-parse` | `CodeParse` | the stylesheet, an imported module, a `document()` resource or the source is not well-formed XML |
| `xslt-stylesheet` | `CodeStylesheet` | the stylesheet breaks a rule of XSLT 1.0: wrong root element, missing attribute, element in a wrong place, duplicate named template or global variable, a local variable shadowing another one, unknown XSLT element |
| `xslt-unsupported` | `CodeUnsupported` | the stylesheet uses an XSLT 1.0 feature this version does not implement (list: `requirements/xslt.md`, XSL-007); the stylesheet is refused instead of giving a wrong result. Also at run time: an extension element, or an unknown XSLT element in forwards-compatible mode, is instantiated and has no `xsl:fallback` |
| `xslt-resolve` | `CodeResolve` | `xsl:import`, `xsl:include` or `document()` could not load a resource: no `Resolver`, or the `Resolver` failed |
| `xslt-unknown-template` | `CodeUnknownTemplate` | `xsl:call-template` names a template that does not exist (found at compile time) |
| `xslt-circular` | `CodeCircular` | a global variable depends on itself, or modules import or include each other in a cycle |
| `xslt-result-tree` | `CodeResultTree` | the transformation built a result XSLT 1.0 forbids: an attribute after children or outside an element, `--` or a final `-` in a comment, `?>` in a processing instruction, an invalid name, a character the output encoding cannot write where a character reference is not allowed (a name, a comment, a processing instruction, `script` or `style` content, the `text` method) |
| `xslt-terminated` | `CodeTerminated` | `xsl:message terminate="yes"` stopped the transformation |
| `xpath-syntax` | `CodeXPathSyntax` | an expression or pattern is not valid XPath 1.0 |
| `xpath-unknown-function` | `CodeXPathUnknownFunction` | an expression calls a function that does not exist |
| `xpath-arity` | `CodeXPathArity` | a function is called with the wrong number of arguments |
| `xpath-unknown-prefix` | `CodeXPathUnknownPrefix` | a name in an expression uses an undeclared namespace prefix |
| `xpath-unknown-variable` | `CodeXPathUnknownVariable` | an expression refers to a variable that is not in scope |
| `xpath-not-node-set` | `CodeXPathNotNodeSet` | a node-set was required (path step, predicate, union, `apply-templates`, `for-each`) and the value is not one; a result tree fragment is not a node-set in XSLT 1.0 |
| `xpath-pattern` | `CodeXPathPattern` | a `match` attribute is a valid expression but not a pattern (XSLT 1.0, 5.2) |
| `xpath-function` | `CodeXPathFunction` | a function failed on its arguments |
| `xpath-limit-expr-depth` | `CodeXPathLimitExprDepth` | an expression is nested deeper than goxpathgo allows (default 256) |
| `xpath-limit-steps` | `CodeXPathLimitSteps` | the evaluation of one expression took more steps than goxpathgo allows (default 20 000 000; every 8 bytes of text count as a step) |
| `xpath-limit-node-set` | `CodeXPathLimitNodeSet` | an expression made a node-set larger than goxpathgo allows (default 1 000 000 nodes) |
| `xpath-limit-string` | `CodeXPathLimitString` | `concat()` built a string longer than goxpathgo allows (default 16 MiB) |
| `xpath-limit-nodes` | `CodeXPathLimitNodes` | the stylesheet, the source or a `document()` resource has more nodes than goxpathgo allows (default 2 000 000) |
| `xpath-limit-tree-depth` | `CodeXPathLimitTreeDepth` | elements of the stylesheet, the source or a `document()` resource are nested deeper than goxpathgo allows (default 512) |
| `limit-depth` | `CodeLimitDepth` | template calls are nested deeper than `Options.MaxDepth` (default 3000) |
| `limit-output` | `CodeLimitOutput` | the result has more nodes than `Options.MaxOutputNodes` (default 10 000 000) |
| `canceled` | `CodeCanceled` | the context passed to `Transform` was canceled or its deadline passed |

The `xpath-limit-*` defaults are those of goxpathgo and are provisional (goxpathgo ADR 0002).

An error raised by `document()` inside an expression keeps its own code (`xslt-resolve`, `xml-parse`), not
`xpath-function`.
