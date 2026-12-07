package xpath

import (
	"math"
	"strings"
	"testing"

	"github.com/polestorm/goxmlgo/xmltree"
	"github.com/polestorm/goxsltgo/internal/tree"
)

const testDoc = `<doc xmlns:p="urn:p" xml:lang="en-GB">
<chapter n="1"><title>A</title><para>a1</para><para type="warning">a2</para></chapter>
<chapter n="2"><title>B</title><para>b1</para><!--c--><?pi data?></chapter>
<chapter n="3"><p:x p:a="7">px</p:x><para>c1</para><para>c2</para><para>c3</para></chapter>
</doc>`

func doc(t testing.TB, s string) *tree.Doc {
	t.Helper()
	x, err := xmltree.Parse(strings.NewReader(s), xmltree.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return tree.FromXMLTree(x, "", 1)
}

type mapEnv map[string]Value

func (m mapEnv) Variable(space, local string) (Value, bool, error) {
	v, ok := m[local]
	return v, ok, nil
}

func eval(t *testing.T, d *tree.Doc, ctx *tree.Node, expr string) Value {
	t.Helper()
	st := &Static{Namespace: func(p string) (string, bool) {
		if p == "p" {
			return "urn:p", true
		}
		return "", false
	}}
	e, err := Compile(expr, st)
	if err != nil {
		t.Fatalf("compile %q: %v", expr, err)
	}
	v, err := e.Eval(&Context{Node: ctx, Pos: 1, Size: 1, Env: mapEnv{"n": 2.0, "s": "b1"}})
	if err != nil {
		t.Fatalf("eval %q: %v", expr, err)
	}
	return v
}

// show zapisuje wynik do porównania: zbiór węzłów jako wartości tekstowe rozdzielone |.
func show(v Value) string {
	if ns, ok := v.(NodeSet); ok {
		var parts []string
		for _, n := range ns {
			parts = append(parts, n.StringValue())
		}
		return "{" + strings.Join(parts, "|") + "}"
	}
	return ToString(v)
}

// REQ: XP-001, XP-003, XP-004, XP-006
func TestExpressions(t *testing.T) {
	d := doc(t, testDoc)
	root := d.Root
	tests := []struct{ expr, want string }{
		// 2.5 skróty
		{"/doc/chapter[2]/title", "{B}"},
		{"//para", "{a1|a2|b1|c1|c2|c3}"},
		{"//chapter[3]/para[last()]", "{c3}"},
		{"//para[@type='warning']", "{a2}"},
		{"//para[@type=\"warning\"][1]", "{a2}"},
		{"//chapter[title='B']/para", "{b1}"},
		{"/doc/chapter[para][2]/@n", "{2}"},
		{"count(//chapter[para][@n > 1])", "2"},
		{"//para[position() = last() - 1]", "{a1|c2}"},
		{"/descendant::para[3]", "{b1}"},
		{"//chapter/para[2]", "{a2|c2}"},
		{"(//para)[2]", "{a2}"},
		{"//title/..", "{Aa1a2|Bb1}"},
		{"//para[1]/following-sibling::*", "{a2|c2|c3}"},
		{"//chapter[3]/para[1]/preceding-sibling::*", "{px}"},
		{"//chapter[3]/para[3]/preceding::para[1]", "{c2}"},
		{"(//chapter[3]/para[3]/preceding::para)[1]", "{a1}"},
		{"//chapter[2]/title/following::para[1]", "{b1}"},
		{"//p:x/ancestor::*", "{" + "\nAa1a2\nBb1\npxc1c2c3\n" + "|pxc1c2c3}"},
		{"//p:x/@p:a", "{7}"},
		{"//p:*", "{px}"},
		{"//comment()", "{c}"},
		{"//processing-instruction('pi')", "{data}"},
		{"//processing-instruction('other')", "{}"},
		{"//chapter[2]/node()[3]", "{c}"},
		{"//chapter/text()", "{}"},
		{"//para[. = $s]", "{b1}"},
		{"//chapter[$n]/title", "{B}"},
		{"//para | //title", "{A|a1|a2|B|b1|c1|c2|c3}"},
		{"local-name(//p:x)", "x"},
		{"name(//p:x/@p:a)", "p:a"},
		{"namespace-uri(//p:x)", "urn:p"},
		{"count(//p:x/namespace::*)", "2"},
		{"count(//para[lang('en')])", "6"},
		{"count(//para[lang('pl')])", "0"},
		// 3.4 porównania
		{"//para = 'c2'", "true"},
		{"//para != 'c2'", "true"},
		{"//chapter/@n > 2", "true"},
		{"//chapter/@n > 3", "false"},
		{"//chapter/@n = 2.0", "true"},
		{"//title = //para", "false"},
		{"//nothing = false()", "true"},
		{"true() = 'x'", "true"},
		{"1 = '1.0'", "true"},
		{"'1' = '1.0'", "false"},
		{"'abc' < 'abd'", "false"},
		{"2 < 3 and 3 > 2", "true"},
		{"1 or 0 and 0", "true"},
		// 3.5 liczby
		{"7 mod 3", "1"},
		{"-7 mod 3", "-1"},
		{"7 div 2", "3.5"},
		{"1 div 0", "Infinity"},
		{"-1 div 0", "-Infinity"},
		{"0 div 0", "NaN"},
		{"- - 3", "3"},
		{"2*3-1", "5"},
		{"0.1 + 0.2", "0.30000000000000004"},
		{"1000000 * 1000000 * 1000000 * 1000", "1000000000000000000000"},
		{"-0", "0"},
		{".5 + 1.", "1.5"},
		// 4 funkcje
		{"string(12.50)", "12.5"},
		{"concat('a', 1, true())", "a1true"},
		{"substring('12345', 1.5, 2.6)", "234"},
		{"substring('12345', 0, 3)", "12"},
		{"substring('12345', 0 div 0, 3)", ""},
		{"substring('12345', 1, 0 div 0)", ""},
		{"substring('12345', -42, 1 div 0)", "12345"},
		{"substring('12345', -1 div 0, 1 div 0)", ""},
		{"substring('zażółć', 3)", "żółć"},
		{"string-length('zażółć')", "6"},
		{"substring-before('1999/04/01', '/')", "1999"},
		{"substring-after('1999/04/01', '/')", "04/01"},
		{"substring-after('abc', '')", "abc"},
		{"normalize-space('  a \n\t b  ')", "a b"},
		{"translate('bar', 'abc', 'ABC')", "BAr"},
		{"translate('--aaa--', 'abc-', 'ABC')", "AAA"},
		{"starts-with('abc', 'ab')", "true"},
		{"contains('abc', 'd')", "false"},
		{"number(' 12 ')", "12"},
		{"number('1e3')", "NaN"},
		{"number('+1')", "NaN"},
		{"number('-.5')", "-0.5"},
		{"sum(//chapter/@n)", "6"},
		{"floor(-1.5)", "-2"},
		{"ceiling(1.2)", "2"},
		{"round(2.5)", "3"},
		{"round(-2.5)", "-2"},
		{"round(-0.4)", "0"},
		{"1 div round(-0.4)", "-Infinity"},
		{"boolean('')", "false"},
		{"boolean(//nothing)", "false"},
		{"not(0 div 0)", "true"},
		{"string(//para)", "a1"},
		{"string(/doc/chapter[1])", "Aa1a2"},
	}
	for _, tt := range tests {
		if got := show(eval(t, d, root, tt.expr)); got != tt.want {
			t.Errorf("%s = %q, want %q", tt.expr, got, tt.want)
		}
	}
}

// REQ: XP-006
func TestContextFunctions(t *testing.T) {
	d := doc(t, testDoc)
	x := d.Root.Children[0].Children[5].Children[0] // p:x
	if got := show(eval(t, d, x, "string()")); got != "px" {
		t.Errorf("string() = %q", got)
	}
	if got := show(eval(t, d, x, "name()")); got != "p:x" {
		t.Errorf("name() = %q", got)
	}
	if got := show(eval(t, d, x, "../@n")); got != "{3}" {
		t.Errorf("../@n = %q", got)
	}
	if got := show(eval(t, d, x, "following::para[2]")); got != "{c2}" {
		t.Errorf("following::para[2] = %q", got)
	}
	if got := show(eval(t, d, x.Attrs[0], "following::text()[1]")); got != "{px}" {
		t.Errorf("following of attribute = %q", got)
	}
}

// REQ: XP-005
func TestNumberToString(t *testing.T) {
	tests := map[float64]string{
		1: "1", -1: "-1", 0.5: "0.5", 1e21: "1000000000000000000000", 1e-7: "0.0000001",
		math.Copysign(0, -1): "0", 123456789.125: "123456789.125",
	}
	for f, want := range tests {
		if got := NumberToString(f); got != want {
			t.Errorf("NumberToString(%v) = %q, want %q", f, got, want)
		}
	}
}

// REQ: XP-001
func TestSyntaxErrors(t *testing.T) {
	tests := map[string]string{
		"":              CodeSyntax,
		"//":            CodeSyntax,
		"a[":            CodeSyntax,
		"'abc":          CodeSyntax,
		"foo()":         CodeUnknownFunction,
		"concat('a')":   CodeArity,
		"q:a":           CodeUnknownPrefix,
		"bogus::a":      CodeSyntax,
		"1 +":           CodeSyntax,
		"a b":           CodeSyntax,
		"$":             CodeSyntax,
		"count(1, 2)":   CodeArity,
		"child::text":   "",
		"div div div":   "",
		"*  * *":        "",
		"and":           "",
		"a/and/or[or]":  "",
		"@*[1] | /":     "",
		"- -1":          "",
		"(1)[1]":        "",
		"$n[1]/a":       "",
		"text ()":       "",
		"//para[1 = 1]": "",
	}
	for expr, code := range tests {
		_, err := Compile(expr, nil)
		got := ""
		if err != nil {
			got = err.(*Error).Code
		}
		if got != code {
			t.Errorf("Compile(%q): code %q, want %q (err %v)", expr, got, code, err)
		}
	}
}

// FuzzCompileEval: dowolne wyrażenie kończy się wartością albo *Error, bez paniki.
// REQ: XP-008
func FuzzCompileEval(f *testing.F) {
	for _, s := range []string{"1 + 2 * 3", "//a[@b='c']/text()", "substring('abc', 1.5, 2)", "count(//*) div 0",
		"a | b/c[last()]", "-'1' = 1", "string(1e3)", "ancestor-or-self::node()[2]", "translate('a','a','b')",
		"*[. = 'x' or position() mod 2]", "../@*", "id('x y')/self::*", "concat('a', \"b\", 1 > 2)"} {
		f.Add(s)
	}
	d := doc(f, `<a b="c" id="x"><b>1</b><c id="y">x<d/></c><!--k--></a>`)
	f.Fuzz(func(t *testing.T, src string) {
		e, err := Compile(src, &Static{})
		if err != nil {
			if _, ok := err.(*Error); !ok {
				t.Fatalf("Compile error is %T", err)
			}
			return
		}
		if _, err := e.Eval(&Context{Node: d.Root, Pos: 1, Size: 1, Env: mapEnv{}}); err != nil {
			if _, ok := err.(*Error); !ok {
				t.Fatalf("Eval error is %T", err)
			}
		}
	})
}
