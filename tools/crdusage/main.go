// Command crdusage counts which XSLT 1.0 and XPath 1.0 features the CRD
// stylesheets of the goxsltgo corpus use, so that the scope of v0.1 follows
// from data. It reads testdata/crd/manifest.tsv, takes every styl.xsl as a
// root, follows xsl:import/xsl:include through the local copies, and prints a
// Markdown report: one column per root stylesheet (counts over the whole
// import closure), one row per feature.
//
//	go run . -root ../../testdata/crd > ../../docs/results/crd-usage-raw.md
//
// The XPath lexer follows the token disambiguation rules of XPath 1.0
// section 3.7; it is a measuring aid, not part of the library.
package main

import (
	"bytes"
	"encoding/xml"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const xslNS = "http://www.w3.org/1999/XSL/Transform"

// counts maps feature key -> occurrences.
type counts map[string]int

func (c counts) add(k string) { c[k]++ }

type module struct {
	url     string
	file    string
	feat    counts
	imports []string // absolute http:// URLs
	docs    []string // literal document() targets found
}

type corpus struct {
	root  string
	files map[string]string // url -> local path
	mods  map[string]*module
}

func main() {
	root := flag.String("root", "testdata/crd", "corpus directory with manifest.tsv")
	flag.Parse()
	c := &corpus{root: *root, files: map[string]string{}, mods: map[string]*module{}}
	if err := c.loadManifest(); err != nil {
		fatal(err)
	}
	var roots []string
	for u := range c.files {
		if strings.HasSuffix(u, "/styl.xsl") {
			roots = append(roots, u)
		}
	}
	sort.Strings(roots)
	report(os.Stdout, c, roots)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "crdusage:", err)
	os.Exit(1)
}

func (c *corpus) loadManifest() error {
	data, err := os.ReadFile(filepath.Join(c.root, "manifest.tsv"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		c.files[f[0]] = filepath.Join(c.root, filepath.FromSlash(f[1]))
	}
	return nil
}

func resolve(base, ref string) string {
	b, _ := url.Parse(base)
	r, err := url.Parse(ref)
	if err != nil {
		return ref
	}
	a := b.ResolveReference(r)
	a.Scheme = "http"
	return a.String()
}

func (c *corpus) module(u string) (*module, error) {
	if m, ok := c.mods[u]; ok {
		return m, nil
	}
	file, ok := c.files[u]
	if !ok {
		return nil, fmt.Errorf("%s: not in manifest", u)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	m := &module{url: u, file: file, feat: counts{}}
	if err := scan(m, data); err != nil {
		return nil, fmt.Errorf("%s: %w", u, err)
	}
	c.mods[u] = m
	return m, nil
}

// closure returns the root module and every module it imports or includes.
func (c *corpus) closure(u string) ([]*module, error) {
	var out []*module
	seen := map[string]bool{}
	var walk func(string) error
	walk = func(u string) error {
		if seen[u] {
			return nil
		}
		seen[u] = true
		m, err := c.module(u)
		if err != nil {
			return err
		}
		out = append(out, m)
		for _, i := range m.imports {
			if err := walk(i); err != nil {
				return err
			}
		}
		return nil
	}
	return out, walk(u)
}

// Attributes of XSLT elements that hold an expression or a pattern.
var exprAttrs = map[string]string{
	"select": "expr", "test": "expr", "use": "expr", "value": "expr",
	"match": "pattern", "count": "pattern", "from": "pattern",
}

// Attributes of XSLT elements that are attribute value templates (XSLT 1.0).
var avtAttrs = map[string]bool{
	"xsl:element/name": true, "xsl:element/namespace": true,
	"xsl:attribute/name": true, "xsl:attribute/namespace": true,
	"xsl:processing-instruction/name": true,
	"xsl:number/format":               true, "xsl:number/lang": true, "xsl:number/letter-value": true,
	"xsl:number/grouping-separator": true, "xsl:number/grouping-size": true,
	"xsl:sort/lang": true, "xsl:sort/data-type": true, "xsl:sort/order": true, "xsl:sort/case-order": true,
}

var (
	reCSSProp = regexp.MustCompile(`(?m)(?:^|[;{\s])([a-z-]+)\s*:\s*[^;{}]+;`)
	reCSSAt   = regexp.MustCompile(`@[a-z-]+`)
)

func scan(m *module, data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	type frame struct {
		name  string            // "xsl:x", "lre:x" or "ext:{ns}x"
		scope map[string]string // prefix -> namespace in force
	}
	var stack []frame
	var styleText strings.Builder
	inStyle := 0
	for {
		tok, err := d.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			scope := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
			if len(stack) > 0 {
				scope = stack[len(stack)-1].scope
			}
			scope = declare(scope, t)
			name := classify(t, scope)
			stack = append(stack, frame{name: name, scope: scope})
			m.feat.add("elem " + name)
			if name == "lre:style" {
				inStyle++
			}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					m.feat.add("ns " + a.Value)
					continue
				}
				an := a.Name.Local
				if a.Name.Space != "" {
					an = a.Name.Space + ":" + an
				}
				if strings.HasPrefix(name, "xsl:") {
					m.feat.add("attr " + name + "/@" + an + attrValueTag(name, an, a.Value))
					numberOnly := an == "value" || an == "count" || an == "from"
					switch {
					case exprAttrs[an] != "" && (!numberOnly || name == "xsl:number"):
						xpath(m.feat, a.Value, exprAttrs[an])
					case avtAttrs[name+"/"+an]:
						avt(m.feat, a.Value)
					case an == "href" && (name == "xsl:import" || name == "xsl:include"):
						m.imports = append(m.imports, resolve(m.url, a.Value))
					}
				} else {
					avt(m.feat, a.Value)
				}
			}
		case xml.EndElement:
			if len(stack) > 0 {
				if stack[len(stack)-1].name == "lre:style" {
					inStyle--
				}
				stack = stack[:len(stack)-1]
			}
		case xml.CharData:
			if inStyle > 0 {
				styleText.Write(t)
			}
		}
	}
	css := styleText.String()
	for _, mm := range reCSSProp.FindAllStringSubmatch(css, -1) {
		m.feat.add("css " + mm[1])
	}
	for _, at := range reCSSAt.FindAllString(css, -1) {
		m.feat.add("css " + at)
	}
	return nil
}

// declare returns the prefix map in force inside t (a copy when t declares
// namespaces, the parent map otherwise).
func declare(parent map[string]string, t xml.StartElement) map[string]string {
	scope := parent
	copied := false
	for _, a := range t.Attr {
		prefix, ok := "", false
		switch {
		case a.Name.Space == "xmlns":
			prefix, ok = a.Name.Local, true
		case a.Name.Space == "" && a.Name.Local == "xmlns":
			ok = true
		}
		if !ok {
			continue
		}
		if !copied {
			scope = make(map[string]string, len(parent)+1)
			for k, v := range parent {
				scope[k] = v
			}
			copied = true
		}
		scope[prefix] = a.Value
	}
	return scope
}

func classify(t xml.StartElement, scope map[string]string) string {
	ns := scope[t.Name.Space]
	switch {
	case ns == xslNS:
		return "xsl:" + t.Name.Local
	case t.Name.Space == "" && (ns == "" || ns == "http://www.w3.org/1999/xhtml"):
		return "lre:" + strings.ToLower(t.Name.Local)
	default:
		return "ext:{" + ns + "}" + t.Name.Local
	}
}

// attrValueTag records the value for attributes whose value is an enumeration.
func attrValueTag(elem, attr, v string) string {
	switch elem + "/" + attr {
	case "xsl:output/method", "xsl:output/indent", "xsl:output/encoding", "xsl:output/doctype-public",
		"xsl:output/doctype-system", "xsl:output/omit-xml-declaration", "xsl:output/media-type",
		"xsl:value-of/disable-output-escaping", "xsl:text/disable-output-escaping",
		"xsl:sort/data-type", "xsl:sort/order", "xsl:number/level", "xsl:number/format",
		"xsl:stylesheet/version", "xsl:stylesheet/exclude-result-prefixes", "xsl:stylesheet/extension-element-prefixes",
		"xsl:strip-space/elements", "xsl:preserve-space/elements":
		return "=" + v
	}
	return ""
}

func avt(c counts, v string) {
	for i := 0; i < len(v); i++ {
		switch v[i] {
		case '{':
			if i+1 < len(v) && v[i+1] == '{' {
				i++
				continue
			}
			j := i + 1
			for j < len(v) && v[j] != '}' {
				if v[j] == '"' || v[j] == '\'' {
					q := v[j]
					j++
					for j < len(v) && v[j] != q {
						j++
					}
				}
				j++
			}
			if j > len(v) {
				j = len(v)
			}
			c.add("avt expression")
			xpath(c, v[i+1:j], "expr")
			i = j
		case '}':
			if i+1 < len(v) && v[i+1] == '}' {
				i++
			}
		}
	}
}

// --- XPath 1.0 lexer (section 3.7) ---

type tok struct {
	kind string // name, op, punct, lit, num, var, func, axis, nodetype
	text string
}

var nodeTypes = map[string]bool{"node": true, "text": true, "comment": true, "processing-instruction": true}
var opNames = map[string]bool{"and": true, "or": true, "mod": true, "div": true}

func isNameStart(r byte) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= 0x80
}
func isNameChar(r byte) bool {
	return isNameStart(r) || r == '-' || r == '.' || r >= '0' && r <= '9'
}

func lex(s string) []tok {
	var out []tok
	prevAllowsOperator := func() bool {
		if len(out) == 0 {
			return false
		}
		p := out[len(out)-1]
		switch {
		case p.kind == "op":
			return false
		case p.kind == "punct" && (p.text == "@" || p.text == "::" || p.text == "(" || p.text == "[" || p.text == ","):
			return false
		}
		return true
	}
	i := 0
	for i < len(s) {
		ch := s[i]
		switch {
		case ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r':
			i++
		case ch == '"' || ch == '\'':
			j := strings.IndexByte(s[i+1:], ch)
			if j < 0 {
				j = len(s) - i - 1
			}
			out = append(out, tok{"lit", s[i+1 : i+1+j]})
			i += j + 2
		case ch >= '0' && ch <= '9' || ch == '.' && i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9':
			j := i
			for j < len(s) && (s[j] >= '0' && s[j] <= '9' || s[j] == '.') {
				j++
			}
			out = append(out, tok{"num", s[i:j]})
			i = j
		case ch == '$':
			j := i + 1
			for j < len(s) && (isNameChar(s[j]) || s[j] == ':') {
				j++
			}
			out = append(out, tok{"var", s[i+1 : j]})
			i = j
		case strings.HasPrefix(s[i:], "//"):
			out = append(out, tok{"op", "//"})
			i += 2
		case strings.HasPrefix(s[i:], ".."):
			out = append(out, tok{"punct", ".."})
			i += 2
		case strings.HasPrefix(s[i:], "::"):
			out = append(out, tok{"punct", "::"})
			i += 2
		case strings.HasPrefix(s[i:], "!=") || strings.HasPrefix(s[i:], "<=") || strings.HasPrefix(s[i:], ">="):
			out = append(out, tok{"op", s[i : i+2]})
			i += 2
		case strings.ContainsRune("/|+=<>", rune(ch)):
			out = append(out, tok{"op", string(ch)})
			i++
		case ch == '-':
			if prevAllowsOperator() {
				out = append(out, tok{"op", "-"})
			} else {
				out = append(out, tok{"op", "unary-"})
			}
			i++
		case ch == '*':
			if prevAllowsOperator() {
				out = append(out, tok{"op", "*"})
			} else {
				out = append(out, tok{"name", "*"})
			}
			i++
		case strings.ContainsRune("()[],@.", rune(ch)):
			out = append(out, tok{"punct", string(ch)})
			i++
		case isNameStart(ch):
			j := i
			for j < len(s) && isNameChar(s[j]) {
				j++
			}
			// QName or prefix:*
			if j < len(s) && s[j] == ':' && j+1 < len(s) && s[j+1] != ':' {
				if s[j+1] == '*' {
					j += 2
				} else if isNameStart(s[j+1]) {
					j++
					for j < len(s) && isNameChar(s[j]) {
						j++
					}
				}
			}
			name := s[i:j]
			i = j
			if prevAllowsOperator() && opNames[name] {
				out = append(out, tok{"op", name})
				continue
			}
			k := i
			for k < len(s) && (s[k] == ' ' || s[k] == '\t' || s[k] == '\n' || s[k] == '\r') {
				k++
			}
			switch {
			case strings.HasPrefix(s[k:], "::"):
				out = append(out, tok{"axis", name})
			case k < len(s) && s[k] == '(' && nodeTypes[name]:
				out = append(out, tok{"nodetype", name})
			case k < len(s) && s[k] == '(':
				out = append(out, tok{"func", name})
			default:
				out = append(out, tok{"name", name})
			}
		default:
			out = append(out, tok{"punct", "?" + string(ch)})
			i++
		}
	}
	return out
}

func xpath(c counts, expr, kind string) {
	c.add(kind + " count")
	toks := lex(expr)
	for _, t := range toks {
		switch t.kind {
		case "func":
			c.add("fn " + t.text + "()")
		case "axis":
			c.add("axis " + t.text + "::")
		case "nodetype":
			c.add("nodetype " + t.text + "()")
		case "var":
			c.add("syntax $variable")
		case "lit":
			c.add("syntax string literal")
		case "num":
			c.add("syntax number literal")
		case "op":
			c.add("op " + t.text)
		case "punct":
			switch t.text {
			case "[":
				c.add("syntax predicate [ ]")
			case "@":
				c.add("syntax @ (attribute abbreviation)")
			case "..":
				c.add("syntax .. (parent abbreviation)")
			case ".":
				c.add("syntax . (self abbreviation)")
			case "?{", "?}", "?;", "?!", "?#":
				c.add("lexer unknown char " + t.text)
			}
		case "name":
			if t.text == "*" || strings.HasSuffix(t.text, ":*") {
				c.add("nametest wildcard")
			} else if strings.Contains(t.text, ":") {
				c.add("nametest prefixed QName")
			}
		}
	}
}

// --- report ---

func short(u string) string {
	u = strings.TrimPrefix(u, "http://crd.gov.pl/")
	return path.Dir(u)
}

func report(w io.Writer, c *corpus, roots []string) {
	type col struct {
		root string
		mods []*module
		sum  counts
	}
	var cols []col
	all := counts{}
	for _, r := range roots {
		mods, err := c.closure(r)
		if err != nil {
			fatal(err)
		}
		sum := counts{}
		for _, m := range mods {
			for k, v := range m.feat {
				sum[k] += v
			}
		}
		for k, v := range sum {
			all[k] += v
		}
		cols = append(cols, col{r, mods, sum})
	}
	fmt.Fprintln(w, "<!-- Generated by tools/crdusage from testdata/crd/manifest.tsv; do not edit by hand. -->")
	fmt.Fprintln(w, "# CRD stylesheet feature census (raw)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Columns: each `styl.xsl` with its whole `xsl:import`/`xsl:include` closure. Cells: occurrences.")
	fmt.Fprintln(w)
	for i, cl := range cols {
		fmt.Fprintf(w, "- **S%d** `%s` — %d module(s):", i+1, cl.root, len(cl.mods))
		for _, m := range cl.mods[1:] {
			fmt.Fprintf(w, " `%s`", path.Base(m.url))
		}
		fmt.Fprintln(w)
	}
	groups := []struct{ prefix, title string }{
		{"elem xsl:", "XSLT instructions and top-level elements"},
		{"attr ", "Attributes of XSLT elements"},
		{"fn ", "XPath and XSLT functions"},
		{"axis ", "Axes (explicit)"},
		{"nodetype ", "Node type tests"},
		{"nametest ", "Name tests"},
		{"op ", "Operators"},
		{"syntax ", "Expression syntax"},
		{"expr ", "Expressions"},
		{"pattern ", "Patterns"},
		{"avt ", "Attribute value templates"},
		{"elem ext:", "Elements in other namespaces"},
		{"ns ", "Namespace declarations"},
		{"lexer ", "Lexer: unexpected characters (check by hand)"},
		{"elem lre:", "Literal result elements (HTML)"},
		{"css ", "CSS properties and at-rules in <style>"},
	}
	for _, g := range groups {
		var keys []string
		for k := range all {
			if strings.HasPrefix(k, g.prefix) {
				keys = append(keys, k)
			}
		}
		if len(keys) == 0 {
			continue
		}
		sort.Strings(keys)
		fmt.Fprintf(w, "\n## %s\n\n| feature |", g.title)
		for i := range cols {
			fmt.Fprintf(w, " S%d |", i+1)
		}
		fmt.Fprint(w, " total |\n|---|")
		for range cols {
			fmt.Fprint(w, "--:|")
		}
		fmt.Fprintln(w, "--:|")
		for _, k := range keys {
			label := strings.TrimPrefix(k, g.prefix)
			if g.prefix == "elem xsl:" {
				label = "xsl:" + label
			}
			fmt.Fprintf(w, "| `%s` |", strings.ReplaceAll(label, "|", `\|`))
			for _, cl := range cols {
				if v := cl.sum[k]; v > 0 {
					fmt.Fprintf(w, " %d |", v)
				} else {
					fmt.Fprint(w, " · |")
				}
			}
			fmt.Fprintf(w, " %d |\n", all[k])
		}
	}
}
