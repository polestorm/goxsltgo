package xslt

import (
	"strconv"

	"github.com/polestorm/goxpathgo/xpath"
)

// Error codes. A code never changes its meaning; the message may change between versions.
const (
	// CodeXPathSyntax: an expression or pattern is not valid XPath 1.0.
	CodeXPathSyntax = xpath.CodeSyntax
	// CodeXPathUnknownFunction: an expression calls a function the processor does not have.
	CodeXPathUnknownFunction = xpath.CodeUnknownFunction
	// CodeXPathArity: a function is called with the wrong number of arguments.
	CodeXPathArity = xpath.CodeArity
	// CodeXPathUnknownPrefix: a QName in an expression uses an undeclared prefix.
	CodeXPathUnknownPrefix = xpath.CodeUnknownPrefix
	// CodeXPathUnknownVariable: an expression refers to a variable that is not in scope.
	CodeXPathUnknownVariable = xpath.CodeUnknownVariable
	// CodeXPathNotNodeSet: a node-set was required (path step, predicate, union, count() and similar).
	CodeXPathNotNodeSet = xpath.CodeNotNodeSet
	// CodeXPathPattern: a match pattern is a valid expression but not a pattern (XSLT 1.0, 5.2).
	CodeXPathPattern = xpath.CodePattern
	// CodeXPathFunction: a function failed on its arguments.
	CodeXPathFunction = xpath.CodeFunction
	// CodeXPathLimitExprDepth: an expression is nested deeper than the XPath compiler allows.
	CodeXPathLimitExprDepth = xpath.CodeLimitExprDepth
	// CodeXPathLimitSteps: the evaluation of one expression took more steps than the XPath evaluator allows.
	CodeXPathLimitSteps = xpath.CodeLimitSteps
	// CodeXPathLimitNodeSet: an expression made a node-set larger than the XPath evaluator allows.
	CodeXPathLimitNodeSet = xpath.CodeLimitNodeSet
	// CodeXPathLimitString: an expression built a string longer than the XPath evaluator allows.
	CodeXPathLimitString = xpath.CodeLimitString
	// CodeXPathLimitNodes: the stylesheet, the source or a document() resource has more nodes than the XPath
	// data model allows.
	CodeXPathLimitNodes = xpath.CodeLimitNodes
	// CodeXPathLimitTreeDepth: the elements of the stylesheet, the source or a document() resource are nested
	// deeper than the XPath data model allows.
	CodeXPathLimitTreeDepth = xpath.CodeLimitTreeDepth

	// CodeParse: the stylesheet or the source document is not well-formed XML.
	CodeParse = "xml-parse"
	// CodeStylesheet: the stylesheet breaks a rule of XSLT 1.0 (missing attribute, element in a wrong place,
	// duplicate named template, unknown XSLT element, and similar).
	CodeStylesheet = "xslt-stylesheet"
	// CodeUnsupported: an extension element, or an unknown XSLT element in forwards-compatible mode, is
	// instantiated and has no xsl:fallback (XSLT 1.0 sections 2.5 and 15). Every XSLT 1.0 instruction and
	// function is implemented, so a stylesheet is not refused with this code at compile time.
	CodeUnsupported = "xslt-unsupported"
	// CodeResolve: xsl:import, xsl:include or document() could not load a resource (no Resolver, the Resolver
	// refused it, or it failed).
	CodeResolve = "xslt-resolve"
	// CodeUnknownTemplate: xsl:call-template names a template that does not exist.
	CodeUnknownTemplate = "xslt-unknown-template"
	// CodeCircular: a global variable depends on itself, or modules import each other in a cycle.
	CodeCircular = "xslt-circular"
	// CodeResultTree: an instruction built a result tree that XSLT 1.0 forbids: an attribute after children or
	// outside an element, "--" in a comment, "?>" in a processing instruction, an invalid name. XSLT allows a
	// processor to recover from these; like xsltproc, goxsltgo stops with an error.
	CodeResultTree = "xslt-result-tree"
	// CodeTerminated: xsl:message with terminate="yes" stopped the transformation.
	CodeTerminated = "xslt-terminated"
	// CodeLimitDepth: template calls nested deeper than Options.MaxDepth.
	CodeLimitDepth = "limit-depth"
	// CodeLimitOutput: the result tree has more nodes than Options.MaxOutputNodes.
	CodeLimitOutput = "limit-output"
	// CodeCanceled: the context of Transform was canceled or its deadline passed.
	CodeCanceled = "canceled"
)

// Error is an error of compilation or transformation.
type Error struct {
	// Code is one of the Code constants.
	Code string
	// URI is the base URI of the stylesheet module or document the error is about; empty when unknown.
	URI string
	// Line and Column locate the stylesheet element (or the place in the document), from 1; zero when unknown.
	Line, Column int
	// Message describes the error in English; it may change between versions.
	Message string
	// Err is the underlying error, if any (an XPath error, a Resolver error, a parse error).
	Err error
}

// Error formats the error as "uri:line:column: code: message".
func (e *Error) Error() string {
	s := ""
	if e.URI != "" {
		s = e.URI + ":"
	}
	if e.Line > 0 {
		s += strconv.Itoa(e.Line) + ":" + strconv.Itoa(e.Column) + ":"
	}
	if s != "" {
		s += " "
	}
	s += e.Code + ": " + e.Message
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s
}

// Unwrap returns the underlying error.
func (e *Error) Unwrap() error { return e.Err }
