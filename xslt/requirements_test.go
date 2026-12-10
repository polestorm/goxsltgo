package xslt

import (
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// prefixRow to wiersz tabeli prefiksów w requirements/README.md, np. "| `XP` | `xpath.md` | ...".
var prefixRow = regexp.MustCompile("^\\| `([A-Z]{2,5})` \\|")

// anyID to wszystko, co wygląda jak identyfikator wymagania.
var anyID = regexp.MustCompile(`\b[A-Z]{2,5}-\d{3}\b`)

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// TestRequirementsCovered: każde przyjęte wymaganie z requirements/ ma test, a każde odwołanie „REQ:” wskazuje
// istniejące wymaganie (wzór: gozipgo, goxmlgo).
// REQ: API-001
func TestRequirementsCovered(t *testing.T) {
	prefixes := map[string]bool{}
	for _, line := range strings.Split(readText(t, "../requirements/README.md"), "\n") {
		if m := prefixRow.FindStringSubmatch(line); m != nil {
			prefixes[m[1]] = true
		}
	}
	if len(prefixes) == 0 {
		t.Fatal("no prefixes in requirements/README.md")
	}
	accepted := map[string]bool{}
	docs, _ := filepath.Glob("../requirements/*.md")
	for _, doc := range docs {
		if filepath.Base(doc) == "README.md" {
			continue
		}
		status := ""
		for _, line := range strings.Split(readText(t, doc), "\n") {
			if s, ok := strings.CutPrefix(line, "Status: "); ok {
				status = strings.TrimSpace(s)
				if status != "szkic" && status != "przyjęte" {
					t.Errorf("%s: unknown status %q", doc, status)
				}
				continue
			}
			id := anyID.FindString(line)
			if id == "" || !strings.HasPrefix(line, "| "+id+" |") {
				continue
			}
			if !prefixes[id[:strings.IndexByte(id, '-')]] {
				t.Errorf("%s: %s has a prefix that is not in requirements/README.md", doc, id)
			}
			if status == "" {
				t.Errorf("%s: %s is defined before any Status line", doc, id)
			}
			if _, dup := accepted[id]; dup {
				t.Errorf("requirement %s is defined twice", id)
			}
			accepted[id] = status == "przyjęte"
		}
	}
	used := map[string]bool{}
	filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "testdata" || d.Name() == "out" || strings.HasPrefix(d.Name(), ".") && p != ".." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, "_test.go") {
			return nil
		}
		for _, line := range strings.Split(readText(t, p), "\n") {
			i := strings.Index(line, "// REQ:")
			if i < 0 {
				continue
			}
			for _, id := range anyID.FindAllString(line[i:], -1) {
				used[id] = true
				if _, ok := accepted[id]; !ok {
					t.Errorf("%s refers to unknown requirement %s", p, id)
				}
			}
		}
		return nil
	})
	var ids []string
	for id := range accepted {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	n := 0
	for _, id := range ids {
		if accepted[id] {
			n++
			if !used[id] {
				t.Errorf("accepted requirement %s has no test", id)
			}
		}
	}
	t.Logf("requirements: %d accepted, %d in total; %d referenced", n, len(ids), len(used))
}

// codeConst: stała kodu błędu w errors.go, np. `CodeParse = "xml-parse"` albo `CodeXPathSyntax = xpath.CodeSyntax`.
var codeConst = regexp.MustCompile(`(?m)^\s+(Code\w+)\s+=`)

// TestErrorCatalog: każda stała Code* jest w docs/errors.md i każdy wiersz katalogu ma stałą.
// REQ: API-002
func TestErrorCatalog(t *testing.T) {
	catalog := readText(t, filepath.Join("..", "docs", "errors.md"))
	values := map[string]string{
		"CodeXPathSyntax": CodeXPathSyntax, "CodeXPathUnknownFunction": CodeXPathUnknownFunction, "CodeXPathArity": CodeXPathArity,
		"CodeXPathUnknownPrefix": CodeXPathUnknownPrefix, "CodeXPathUnknownVariable": CodeXPathUnknownVariable,
		"CodeXPathNotNodeSet": CodeXPathNotNodeSet, "CodeXPathPattern": CodeXPathPattern, "CodeXPathFunction": CodeXPathFunction,
		"CodeXPathLimitExprDepth": CodeXPathLimitExprDepth, "CodeXPathLimitSteps": CodeXPathLimitSteps,
		"CodeXPathLimitNodeSet": CodeXPathLimitNodeSet, "CodeXPathLimitString": CodeXPathLimitString,
		"CodeXPathLimitNodes": CodeXPathLimitNodes, "CodeXPathLimitTreeDepth": CodeXPathLimitTreeDepth,
		"CodeParse": CodeParse, "CodeStylesheet": CodeStylesheet, "CodeUnsupported": CodeUnsupported, "CodeResolve": CodeResolve,
		"CodeUnknownTemplate": CodeUnknownTemplate, "CodeCircular": CodeCircular, "CodeResultTree": CodeResultTree,
		"CodeTerminated": CodeTerminated, "CodeLimitDepth": CodeLimitDepth, "CodeLimitOutput": CodeLimitOutput, "CodeCanceled": CodeCanceled,
	}
	declared := codeConst.FindAllStringSubmatch(readText(t, "errors.go"), -1)
	if len(declared) != len(values) {
		t.Errorf("errors.go declares %d codes, the test knows %d", len(declared), len(values))
	}
	for _, m := range declared {
		v, ok := values[m[1]]
		if !ok {
			t.Errorf("%s is not known to the test", m[1])
			continue
		}
		if !strings.Contains(catalog, "| `"+v+"` | `"+m[1]+"` |") {
			t.Errorf("docs/errors.md has no row for %s (%s)", m[1], v)
		}
	}
	rows := regexp.MustCompile("(?m)^\\| `([a-z-]+)` \\| `(Code\\w+)` \\|").FindAllStringSubmatch(catalog, -1)
	if len(rows) != len(values) {
		t.Errorf("docs/errors.md has %d rows, want %d", len(rows), len(values))
	}
}

// TestModule: moduł zależy tylko od goxpathgo i goxmlgo (ADR 0004; goxmlgo/xmlreader wprost od ADR 0005; bez cgo sprawdza CI:
// CGO_ENABLED=0 go build).
// REQ: API-003
func TestModule(t *testing.T) {
	var deps []string
	inRequire := false
	for _, line := range strings.Split(readText(t, "../go.mod"), "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) == 0:
		case f[0] == "require" && len(f) > 1 && f[1] == "(":
			inRequire = true
		case inRequire && f[0] == ")":
			inRequire = false
		case f[0] == "require":
			deps = append(deps, f[1])
		case inRequire:
			deps = append(deps, f[0])
		}
	}
	sort.Strings(deps)
	want := []string{"github.com/polestorm/goxmlgo", "github.com/polestorm/goxpathgo"}
	if !slices.Equal(deps, want) {
		t.Errorf("dependencies %v, want %v", deps, want)
	}
}

// TestExportedDocs: każdy eksportowany identyfikator pakietu głównego ma komentarz dokumentacyjny.
// REQ: API-004
func TestExportedDocs(t *testing.T) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", func(fi fs.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	p := doc.New(pkgs["xslt"], "github.com/polestorm/goxsltgo/xslt", 0)
	if p.Doc == "" {
		t.Error("package has no doc comment")
	}
	check := func(kind, name, d string) {
		if ast.IsExported(name) && strings.TrimSpace(d) == "" {
			t.Errorf("%s %s has no doc comment", kind, name)
		}
	}
	for _, f := range p.Funcs {
		check("func", f.Name, f.Doc)
	}
	for _, v := range append(p.Consts, p.Vars...) {
		for _, n := range v.Names {
			// stałe w grupie mają komentarz w wierszu nad sobą; doc.Value daje komentarz grupy
			check("value", n, v.Doc+groupComment(v.Decl, n))
		}
	}
	for _, ty := range p.Types {
		check("type", ty.Name, ty.Doc)
		for _, f := range append(ty.Funcs, ty.Methods...) {
			check("func", ty.Name+"."+f.Name, f.Doc)
		}
		for _, v := range ty.Consts {
			for _, n := range v.Names {
				check("value", n, v.Doc+groupComment(v.Decl, n))
			}
		}
		if st, ok := ty.Decl.Specs[0].(*ast.TypeSpec).Type.(*ast.StructType); ok {
			for _, fl := range st.Fields.List {
				for _, n := range fl.Names {
					check("field", ty.Name+"."+n.Name, fl.Doc.Text())
				}
			}
		}
	}
}

func groupComment(d *ast.GenDecl, name string) string {
	for _, s := range d.Specs {
		vs := s.(*ast.ValueSpec)
		for _, n := range vs.Names {
			if n.Name == name {
				return vs.Doc.Text()
			}
		}
	}
	return ""
}
