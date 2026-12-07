package xpath

import "strconv"

// Kody błędów XPath; pakiet główny eksportuje je jako stałe publiczne.
const (
	CodeSyntax          = "xpath-syntax"
	CodeUnknownFunction = "xpath-unknown-function"
	CodeArity           = "xpath-arity"
	CodeUnknownPrefix   = "xpath-unknown-prefix"
	CodeUnknownVariable = "xpath-unknown-variable"
	CodeNotNodeSet      = "xpath-not-node-set"
	CodePattern         = "xpath-pattern"
	CodeFunction        = "xpath-function"
)

// Error to błąd kompilacji albo obliczenia wyrażenia.
type Error struct {
	Code    string
	Expr    string // całe wyrażenie
	Offset  int    // miejsce w wyrażeniu (bajty), -1 gdy nieznane
	Message string
	Err     error // błąd funkcji spoza pakietu (np. document() z Resolverem), jeśli był
}

func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Error() string {
	s := e.Code + ": " + e.Message
	if e.Expr != "" {
		s += " in " + strconv.Quote(e.Expr)
		if e.Offset >= 0 {
			s += " at offset " + strconv.Itoa(e.Offset)
		}
	}
	return s
}

func syntaxErr(expr string, off int, msg string) *Error {
	return &Error{Code: CodeSyntax, Expr: expr, Offset: off, Message: msg}
}

func evalErr(code, msg string) *Error {
	return &Error{Code: code, Offset: -1, Message: msg}
}
