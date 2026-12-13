// Command w3crun runs the XSLT 1.0 cases of the W3C XSLT test suite (fetched
// by tools/w3cfetch) through xsltproc and goxsltgo and compares the outputs.
//
// xsltproc (libxslt, run as a black box) is the oracle, not the expected
// results of the suite: those are written for an XSLT 3.0 processor running
// 1.0 stylesheets in backwards-compatible mode (ADR 0005, decision 3).
//
//	go run . [-root ../../testdata/w3c] [-out ../../docs/results] [-only name-prefix]
//
// Writes <out>/w3c-raw.tsv (one line per case) and <out>/w3c.md (summary).
package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/polestorm/goxsltgo/xslt"
)

type source struct {
	Role       string `xml:"role,attr"`
	File       string `xml:"file,attr"`
	URI        string `xml:"uri,attr"`
	Select     string `xml:"select,attr"`
	Validation string `xml:"validation,attr"`
	Content    string `xml:"content"`
}

type environment struct {
	Name      string     `xml:"name,attr"`
	Ref       string     `xml:"ref,attr"`
	Sources   []source   `xml:"source"`
	Schemas   []struct{} `xml:"schema"`
	Resources []struct{} `xml:"resource"`
	Collect   []struct{} `xml:"collection"`
}

type dependency struct {
	XMLName   xml.Name
	Value     string `xml:"value,attr"`
	Satisfied string `xml:"satisfied,attr"`
}

type dependencies struct {
	Items []dependency `xml:",any"`
}

type testCase struct {
	Name string        `xml:"name,attr"`
	Env  *environment  `xml:"environment"`
	Deps *dependencies `xml:"dependencies"`
	Test struct {
		Stylesheets []struct {
			File string `xml:"file,attr"`
			Role string `xml:"role,attr"`
		} `xml:"stylesheet"`
		Params []struct {
			Name   string `xml:"name,attr"`
			Select string `xml:"select,attr"`
			Static string `xml:"static,attr"`
		} `xml:"param"`
		InitialTemplate *struct{} `xml:"initial-template"`
		InitialMode     *struct{} `xml:"initial-mode"`
		InitialFunction *struct{} `xml:"initial-function"`
	} `xml:"test"`
	Result struct {
		Errors []struct {
			Code string `xml:"code,attr"`
		} `xml:"error"`
	} `xml:"result"`
}

type testSet struct {
	Name  string        `xml:"name,attr"`
	Envs  []environment `xml:"environment"`
	Deps  *dependencies `xml:"dependencies"`
	Cases []testCase    `xml:"test-case"`
}

// job is one case ready to run, or skipped with a reason.
type job struct {
	set, name string
	dir       string // directory of the test set, absolute
	setFile   string // the test set file, absolute: base URI of inline sources
	style     string // absolute path
	src       []byte // source document; nil: no source
	srcFile   string // absolute path when the source is a file
	params    map[string]string
	skip      string
	suiteErr  bool // the suite expects an error (for information)
}

// outcome of one processor.
type outcome struct {
	out  []byte
	err  string // empty: success
	code int    // xsltproc exit code
}

type result struct {
	job
	status, detail string
}

func main() {
	root := flag.String("root", "../../testdata/w3c", "directory of tools/w3cfetch (manifest.tsv, suite/)")
	outDir := flag.String("out", "../../docs/results", "where w3c-raw.tsv and w3c.md go")
	only := flag.String("only", "", "run only cases whose name starts with this")
	show := flag.String("show", "", "print the stylesheet path and both outputs of one case, write nothing")
	check := flag.Bool("check", false, "exit with an error when a difference is not in known.tsv or a known.tsv entry no longer differs")
	flag.Parse()
	if *show != "" {
		if err := showCase(*root, *show); err != nil {
			fmt.Fprintln(os.Stderr, "w3crun:", err)
			os.Exit(1)
		}
		return
	}
	if err := run(*root, *outDir, *only, *check); err != nil {
		fmt.Fprintln(os.Stderr, "w3crun:", err)
		os.Exit(1)
	}
}

// known is one line of known.tsv.
type known struct{ category, note string }

func readKnown(root string) (map[string]known, error) {
	b, err := os.ReadFile(filepath.Join(root, "known.tsv"))
	if err != nil {
		return nil, err
	}
	out := map[string]known{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.SplitN(line, "\t", 3)
		if len(f) != 3 {
			return nil, fmt.Errorf("known.tsv: bad line %q", line)
		}
		out[f[0]] = known{f[1], f[2]}
	}
	return out, nil
}

// agree: obie strony dały ten sam wynik albo obie odmówiły.
func agree(status string) bool {
	switch status {
	case "equal", "equal-attr-order", "equal-whitespace", "both-error", "skipped":
		return true
	}
	return false
}

func run(root, outDir, only string, check bool) error {
	suite, err := filepath.Abs(filepath.Join(root, "suite"))
	if err != nil {
		return err
	}
	jobs, err := load(suite)
	if err != nil {
		return err
	}
	if only != "" {
		var keep []job
		for _, j := range jobs {
			if strings.HasPrefix(j.name, only) {
				keep = append(keep, j)
			}
		}
		jobs = keep
	}
	version, err := exec.Command("xsltproc", "--version").Output()
	if err != nil {
		return fmt.Errorf("xsltproc --version: %w", err)
	}
	results := make([]result, len(jobs))
	sem := make(chan struct{}, max(1, runtime.NumCPU()/2))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			results[i] = compare(j, suite)
		}()
	}
	wg.Wait()
	sort.Slice(results, func(a, b int) bool {
		if results[a].set != results[b].set {
			return results[a].set < results[b].set
		}
		return results[a].name < results[b].name
	})
	kn, err := readKnown(root)
	if err != nil {
		return err
	}
	bad, err := write(outDir, suite, results, kn, strings.TrimSpace(firstLine(string(version))))
	if err != nil {
		return err
	}
	if check && bad > 0 {
		return fmt.Errorf("%d case(s) not explained by known.tsv or listed there without a difference", bad)
	}
	return nil
}

func showCase(root, name string) error {
	suite, err := filepath.Abs(filepath.Join(root, "suite"))
	if err != nil {
		return err
	}
	jobs, err := load(suite)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.name != name {
			continue
		}
		if j.skip != "" {
			return errors.New("skipped: " + j.skip)
		}
		if j.src == nil {
			j.src = []byte("<dummy/>")
		}
		fmt.Printf("stylesheet: %s\nsource: %s\nparams: %v\n", j.style, j.srcFile, j.params)
		if j.srcFile == "" {
			fmt.Printf("--- inline source\n%s\n", j.src)
		}
		w, g := runXsltproc(j), runGoxsltgo(j, suite)
		fmt.Printf("--- xsltproc %s\n%s\n--- goxsltgo %s\n%s\n", w.err, w.out, g.err, g.out)
		return nil
	}
	return errors.New("no such case: " + name)
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}

func readXML(file string, v any) error {
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	return xml.Unmarshal(b, v)
}

func xslt10(deps ...*dependencies) bool {
	any10, anySpec := false, false
	for _, d := range deps {
		if d == nil {
			continue
		}
		for _, x := range d.Items {
			if x.XMLName.Local != "spec" {
				continue
			}
			anySpec = true
			for _, f := range strings.Fields(x.Value) {
				if f == "XSLT10" || f == "XSLT10+" {
					any10 = true
				}
			}
		}
	}
	return anySpec && any10
}

// unsupportedFeature: dependencies an XSLT 1.0 processor over XML 1.0 cannot meet.
func unsupportedFeature(deps ...*dependencies) string {
	for _, d := range deps {
		if d == nil {
			continue
		}
		for _, x := range d.Items {
			if x.XMLName.Local == "feature" && x.Satisfied != "false" {
				switch x.Value {
				case "XML_1.1", "schema_aware", "XSD_1.1", "higher_order_functions", "streaming":
					return "feature " + x.Value
				}
			}
		}
	}
	return ""
}

var literal = regexp.MustCompile(`^\s*(?:'([^']*)'|"([^"]*)"|(-?[0-9]+(?:\.[0-9]+)?))\s*$`)

func load(suite string) ([]job, error) {
	var cat struct {
		Sets []struct {
			File string `xml:"file,attr"`
		} `xml:"test-set"`
	}
	if err := readXML(filepath.Join(suite, "catalog.xml"), &cat); err != nil {
		return nil, err
	}
	var jobs []job
	for _, s := range cat.Sets {
		file := filepath.Join(suite, filepath.FromSlash(s.File))
		if _, err := os.Stat(file); err != nil {
			continue // poza wybranym podzbiorem
		}
		var ts testSet
		if err := readXML(file, &ts); err != nil {
			return nil, fmt.Errorf("%s: %w", s.File, err)
		}
		dir := filepath.Dir(file)
		envs := map[string]*environment{}
		for i := range ts.Envs {
			envs[ts.Envs[i].Name] = &ts.Envs[i]
		}
		for _, c := range ts.Cases {
			// spec przypadku rozstrzyga; bez niego spec zbioru testów
			if !xslt10(c.Deps) && (hasSpec(c.Deps) || !xslt10(ts.Deps)) {
				continue
			}
			j := job{set: ts.Name, name: c.Name, dir: dir, setFile: file, params: map[string]string{}, suiteErr: len(c.Result.Errors) > 0}
			j.skip = prepare(&j, c, ts, envs, dir)
			jobs = append(jobs, j)
		}
	}
	return jobs, nil
}

func hasSpec(d *dependencies) bool {
	if d == nil {
		return false
	}
	for _, x := range d.Items {
		if x.XMLName.Local == "spec" {
			return true
		}
	}
	return false
}

// prepare fills the job and returns a reason to skip it, or "".
func prepare(j *job, c testCase, ts testSet, envs map[string]*environment, dir string) string {
	if f := unsupportedFeature(c.Deps, ts.Deps); f != "" {
		return f
	}
	t := c.Test
	if t.InitialTemplate != nil || t.InitialMode != nil || t.InitialFunction != nil {
		return "initial template or mode (no xsltproc option)"
	}
	for _, s := range t.Stylesheets {
		if s.Role == "" || s.Role == "principal" {
			j.style = filepath.Join(dir, filepath.FromSlash(s.File))
		}
	}
	if j.style == "" {
		return "no principal stylesheet"
	}
	for _, p := range t.Params {
		if p.Static == "yes" {
			return "static parameter"
		}
		m := literal.FindStringSubmatch(p.Select)
		if m == nil {
			return "parameter that is not a literal"
		}
		j.params[p.Name] = m[1] + m[2] + m[3]
	}
	env := c.Env
	if env != nil && env.Ref != "" {
		env = envs[env.Ref]
		if env == nil {
			return "unknown environment " + c.Env.Ref
		}
	}
	if env == nil {
		return ""
	}
	if len(env.Schemas) > 0 || len(env.Resources) > 0 || len(env.Collect) > 0 {
		return "environment with schema, resource or collection"
	}
	for _, s := range env.Sources {
		switch {
		case s.URI != "":
			return "source mapped to a URI"
		case s.Select != "" || s.Validation != "":
			return "source with select or validation"
		case s.Role != ".":
			return "source with role " + s.Role
		case s.File != "":
			j.srcFile = filepath.Join(dir, filepath.FromSlash(s.File))
			b, err := os.ReadFile(j.srcFile)
			if err != nil {
				return "source file missing: " + s.File
			}
			j.src = b
		default:
			j.src = []byte(s.Content)
		}
	}
	return ""
}

func compare(j job, suite string) result {
	r := result{job: j}
	if j.skip != "" {
		r.status, r.detail = "skipped", j.skip
		return r
	}
	if j.src == nil {
		// XSLT 1.0 nie ma przekształcenia bez dokumentu źródłowego
		j.src = []byte("<dummy/>")
	}
	want := runXsltproc(j)
	got := runGoxsltgo(j, suite)
	switch {
	case want.err != "" && got.err != "":
		c, _, _ := strings.Cut(got.err, " ")
		r.status, r.detail = "both-error", c
	case want.err != "":
		r.status, r.detail = "only-xsltproc-error", oneLine(want.err)
	case got.err != "":
		r.status, r.detail = "only-goxsltgo-error", got.err
	case bytes.Equal(want.out, got.out):
		r.status = "equal"
	case bytes.Equal(sortAttrs(want.out), sortAttrs(got.out)):
		r.status = "equal-attr-order"
	case bytes.Equal(normalize(sortAttrs(want.out)), normalize(sortAttrs(got.out))):
		r.status = "equal-whitespace"
	default:
		r.status, r.detail = "different", firstDiff(want.out, got.out)
	}
	return r
}

func oneLine(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

func runXsltproc(j job) outcome {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	args := []string{"--nonet"}
	for _, n := range sortedKeys(j.params) {
		args = append(args, "--stringparam", n, j.params[n])
	}
	src := j.srcFile
	if src == "" {
		src = "-"
	}
	args = append(args, j.style, src)
	cmd := exec.CommandContext(ctx, "xsltproc", args...)
	cmd.Dir = j.dir
	if j.srcFile == "" {
		cmd.Stdin = bytes.NewReader(j.src)
	}
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case errors.As(err, &ee):
		return outcome{err: fmt.Sprintf("exit %d: %s", ee.ExitCode(), e.String()), code: ee.ExitCode()}
	case err != nil:
		return outcome{err: err.Error(), code: -1}
	}
	return outcome{out: o.Bytes()}
}

func sortedKeys(m map[string]string) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	sort.Strings(k)
	return k
}

func fileURL(p string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(p)}).String()
}

func runGoxsltgo(j job, suite string) outcome {
	resolver := func(uri string) ([]byte, error) {
		u, err := url.Parse(uri)
		if err != nil || u.Scheme != "file" {
			return nil, fmt.Errorf("not a local suite file: %s", uri)
		}
		p := filepath.Clean(filepath.FromSlash(u.Path))
		if !strings.HasPrefix(p, suite+string(filepath.Separator)) {
			return nil, fmt.Errorf("outside the suite: %s", uri)
		}
		return os.ReadFile(p)
	}
	style, err := os.ReadFile(j.style)
	if err != nil {
		return outcome{err: err.Error()}
	}
	s, err := xslt.Compile(style, xslt.Options{BaseURI: fileURL(j.style), Resolver: resolver})
	if err != nil {
		return outcome{err: code(err)}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	// xsltproc zna adres pliku źródłowego; źródło wpisane w katalog ma adres pliku zbioru testów (xsltproc czyta
	// je ze standardowego wejścia w katalogu zbioru, więc adresy względne rozwija tak samo)
	srcURI := fileURL(j.setFile)
	if j.srcFile != "" {
		srcURI = fileURL(j.srcFile)
	}
	out, err := s.TransformURI(ctx, j.src, srcURI, xslt.Params(j.params))
	if err != nil {
		return outcome{err: code(err)}
	}
	return outcome{out: out}
}

func code(err error) string {
	var e *xslt.Error
	if errors.As(err, &e) {
		return e.Code + " " + oneLine(err.Error())
	}
	return "other " + oneLine(err.Error())
}

// sortAttrs sortuje atrybuty i deklaracje przestrzeni nazw w każdym znaczniku początkowym (kopia z
// xslt/cases_test.go, bo narzędzie nie widzi kodu testów).
func sortAttrs(b []byte) []byte {
	var out []byte
	for i := 0; i < len(b); {
		if b[i] != '<' || i+1 >= len(b) || b[i+1] == '/' || b[i+1] == '!' || b[i+1] == '?' {
			out = append(out, b[i])
			i++
			continue
		}
		j := i + 1
		for j < len(b) && !strings.ContainsRune(" \t\r\n/>", rune(b[j])) {
			j++
		}
		out = append(out, b[i:j]...)
		var attrs []string
		for j < len(b) {
			for j < len(b) && strings.ContainsRune(" \t\r\n", rune(b[j])) {
				j++
			}
			if j >= len(b) || b[j] == '>' || b[j] == '/' {
				break
			}
			k := j
			for k < len(b) && b[k] != '"' && b[k] != '\'' {
				k++
			}
			if k >= len(b) {
				break
			}
			q := b[k]
			k++
			for k < len(b) && b[k] != q {
				k++
			}
			attrs = append(attrs, string(b[j:min(k+1, len(b))]))
			j = k + 1
		}
		sort.Strings(attrs)
		for _, a := range attrs {
			out = append(out, ' ')
			out = append(out, a...)
		}
		i = j
	}
	return out
}

var space = regexp.MustCompile(`\s+`)

func normalize(b []byte) []byte {
	return bytes.TrimSpace(space.ReplaceAll(b, []byte(" ")))
}

func firstDiff(a, b []byte) string {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	cut := func(x []byte) string {
		end := min(len(x), i+40)
		return strings.ReplaceAll(strings.ReplaceAll(string(x[i:end]), "\n", `\n`), "\t", `\t`)
	}
	return fmt.Sprintf("at byte %d: xsltproc %q, goxsltgo %q", i, cut(a), cut(b))
}

func write(outDir, suite string, results []result, kn map[string]known, version string) (int, error) {
	var raw strings.Builder
	raw.WriteString("# W3C XSLT test suite (XSLT 1.0 cases), goxsltgo vs xsltproc; written by tools/w3crun\n")
	raw.WriteString("# test-set\tcase\tstatus\tsuite expects error\tknown difference\tdetail\n")
	causes := map[string]int{}
	var unexplained, stale []string
	counts := map[string]int{}
	perSet := map[string]map[string]int{}
	reasons := map[string]int{}
	ourErrors := map[string]int{}
	for _, r := range results {
		k, isKnown := kn[r.name]
		switch {
		case agree(r.status) && isKnown:
			stale = append(stale, r.name)
		case !agree(r.status) && isKnown:
			causes[k.category]++
		case !agree(r.status):
			unexplained = append(unexplained, r.name+" ("+r.status+")")
		}
		fmt.Fprintf(&raw, "%s\t%s\t%s\t%v\t%s\t%s\n", r.set, r.name, r.status, r.suiteErr, k.category, strings.ReplaceAll(r.detail, "\t", " "))
		counts[r.status]++
		if perSet[r.set] == nil {
			perSet[r.set] = map[string]int{}
		}
		perSet[r.set][r.status]++
		switch r.status {
		case "skipped":
			reasons[r.detail]++
		case "only-goxsltgo-error", "both-error":
			if r.status == "only-goxsltgo-error" {
				c, _, _ := strings.Cut(r.detail, " ")
				ourErrors[c]++
			}
		}
	}
	// ścieżki lokalne (katalog domowy) nie trafiają do wyniku: zostaje ścieżka w zestawie
	rawText := strings.ReplaceAll(raw.String(), fileURL(suite)+"/", "")
	rawText = strings.ReplaceAll(rawText, suite+"/", "")
	if err := os.WriteFile(filepath.Join(outDir, "w3c-raw.tsv"), []byte(rawText), 0o644); err != nil {
		return 0, err
	}
	statuses := []string{"equal", "equal-attr-order", "equal-whitespace", "both-error", "different", "only-xsltproc-error", "only-goxsltgo-error", "skipped"}
	var md strings.Builder
	md.WriteString("# W3C XSLT test suite: goxsltgo against xsltproc\n\n")
	md.WriteString("Written by `tools/w3crun` from the XSLT 1.0 cases of https://github.com/w3c/xslt30-test at the commit pinned in\n")
	md.WriteString("`testdata/w3c/manifest.tsv` (fetched by `tools/w3cfetch`), run on " + time.Now().Format("2006-01-02") + ". The oracle is\n")
	md.WriteString("xsltproc (" + version + "), run as a black box; the expected results of the suite are not used\n")
	md.WriteString("(ADR 0005, decision 3). One line per case: `w3c-raw.tsv`; the goxsltgo commit is in `docs/test-log.md`.\n\n")
	md.WriteString("| status | cases |\n|---|--:|\n")
	total := 0
	for _, s := range statuses {
		fmt.Fprintf(&md, "| %s | %d |\n", s, counts[s])
		total += counts[s]
	}
	fmt.Fprintf(&md, "| **total** | **%d** |\n\n", total)
	md.WriteString("Statuses: `equal` byte for byte; `equal-attr-order` equal after sorting the attributes and namespace declarations of\n")
	md.WriteString("every start tag (XSLT does not fix their order); `equal-whitespace` equal after that and collapsing white space;\n")
	md.WriteString("`both-error` both refuse (the stylesheet or the transformation); `different` both succeed with different output;\n")
	md.WriteString("`only-…-error` one of them refuses; `skipped` the case cannot be run by an XSLT 1.0 processor through xsltproc's\n")
	md.WriteString("command line.\n\n")
	md.WriteString("## Differences, by cause\n\n")
	md.WriteString("Every case where the two disagree (`different`, `only-…-error`) was reviewed by hand; the cause of each is in\n")
	md.WriteString("`testdata/w3c/known.tsv` (categories explained at its top).\n\n| cause | cases |\n|---|--:|\n")
	for _, k := range byCount(causes) {
		fmt.Fprintf(&md, "| %s | %d |\n", k, causes[k])
	}
	fmt.Fprintf(&md, "| not explained | %d |\n\n", len(unexplained))
	for _, u := range unexplained {
		fmt.Fprintf(&md, "- not explained: %s\n", u)
	}
	for _, u := range stale {
		fmt.Fprintf(&md, "- in known.tsv but no longer different: %s\n", u)
	}
	if len(unexplained)+len(stale) > 0 {
		md.WriteString("\n")
	}
	md.WriteString("## Skipped, by reason\n\n| reason | cases |\n|---|--:|\n")
	for _, k := range byCount(reasons) {
		fmt.Fprintf(&md, "| %s | %d |\n", k, reasons[k])
	}
	md.WriteString("\n## Errors only in goxsltgo, by code\n\n| code | cases |\n|---|--:|\n")
	for _, k := range byCount(ourErrors) {
		fmt.Fprintf(&md, "| `%s` | %d |\n", k, ourErrors[k])
	}
	md.WriteString("\n## By test set\n\n| test set |")
	for _, s := range statuses {
		md.WriteString(" " + s + " |")
	}
	md.WriteString("\n|---|" + strings.Repeat("--:|", len(statuses)) + "\n")
	var sets []string
	for s := range perSet {
		sets = append(sets, s)
	}
	sort.Strings(sets)
	for _, set := range sets {
		md.WriteString("| " + set + " |")
		for _, s := range statuses {
			fmt.Fprintf(&md, " %d |", perSet[set][s])
		}
		md.WriteString("\n")
	}
	fmt.Print(md.String()[:strings.Index(md.String(), "## Skipped")])
	return len(unexplained) + len(stale), os.WriteFile(filepath.Join(outDir, "w3c.md"), []byte(md.String()), 0o644)
}

func byCount(m map[string]int) []string {
	var k []string
	for n := range m {
		k = append(k, n)
	}
	sort.Slice(k, func(a, b int) bool {
		if m[k[a]] != m[k[b]] {
			return m[k[a]] > m[k[b]]
		}
		return k[a] < k[b]
	})
	return k
}
