// Command compare runs XSLT processors for Go, as black boxes through their
// public API, on the goxsltgo sample corpus and compares each output with the
// xsltproc oracle in testdata/oracle. It is the tool behind the comparison
// table in the README; the method is described in docs/methodology.md.
//
//	go run . -repo ../.. -runs 20
//	go run -tags cgocandidates . -repo ../.. -runs 20
//
// The first runs the pure-Go processors. The build tag cgocandidates adds the
// two that need cgo (cgo_candidates.go), wamuir/go-xslt and jbowtie/ratago; it
// needs a C compiler and the libxml2 and libxslt headers. Their program size is
// not measured, because they link libxml2 and libxslt dynamically.
//
// For every sample in testdata/samples (forms.tsv names the CRD stylesheet of
// each directory) and every candidate it records:
//
//   - text: the visible text of the page equals the oracle's;
//   - dom: the parsed HTML tree equals the oracle's after canonicalization
//     (see canonical in canon.go);
//   - layer3: the output of the stylesheet as published equals the oracle's
//     after the whitespace normalization of ADR 0002;
//   - layer2: the output with method="html" indent="no" equals the oracle's
//     byte for byte;
//   - compile and transform time: the median of -runs runs.
//
// It then builds the programs in size/ and records how much each processor
// adds to a program and how many modules outside the standard library it
// brings in. Results are written to docs/results/compare.tsv,
// docs/results/compare-size.tsv and docs/results/compare.md.
// Everything runs offline: stylesheets and the MF files they read come from
// testdata/crd.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"
)

func main() {
	repo := flag.String("repo", "../..", "repository root")
	runs := flag.Int("runs", 20, "timed runs per measurement (the median is recorded)")
	out := flag.String("out", "", "output directory (default <repo>/docs/results)")
	noSize := flag.Bool("nosize", false, "skip the binary size measurement")
	flag.Parse()
	if err := run(*repo, *out, *runs, !*noSize); err != nil {
		fmt.Fprintln(os.Stderr, "compare:", err)
		os.Exit(1)
	}
}

// sample to jedna próbka z korpusu z wynikami wyroczni.
type sample struct {
	form, name string
	styleURI   string
	src        []byte
	want3      []byte // warstwa 3: <name>.html
	want2      []byte // warstwa 2: <name>.noindent.html
}

// result to wynik jednego kandydata na jednej próbce.
type result struct {
	cand, form, name            string
	err                         string
	diff                        string // pierwsza różnica od wyroczni, gdy nie ma błędu
	text, dom, layer3, layer2   bool
	gotRuns, wantRuns           int
	compileMedian, transformMed time.Duration
}

func run(repo, out string, runs int, size bool) error {
	repo, err := filepath.Abs(repo)
	if err != nil {
		return err
	}
	if out == "" {
		out = filepath.Join(repo, "docs", "results")
	}
	samples, forms, err := loadSamples(repo)
	if err != nil {
		return err
	}
	st := &store{mirror: filepath.Join(repo, "testdata", "crd", "crd.gov.pl"), wrappers: map[string][]byte{}}
	for _, f := range forms {
		st.wrappers[wrapperURI(f.dir)] = wrapper(f.style)
	}
	if err := st.buildSpeedataMirror(); err != nil {
		return err
	}
	defer os.RemoveAll(st.sdRoot)

	var results []result
	for _, c := range candidates {
		compileTimes := map[string]time.Duration{}
		for _, f := range forms {
			compileTimes[f.dir] = median(runs, func() error { _, err := safeCompile(c, st, f.style); return err })
		}
		for _, s := range samples {
			r := measure(c, st, s, runs)
			r.compileMedian = compileTimes[s.form]
			results = append(results, r)
			fmt.Fprintf(os.Stderr, "%-16s %-8s %-20s text=%v dom=%v layer3=%v layer2=%v %s\n",
				c.name, s.form, s.name, r.text, r.dom, r.layer3, r.layer2, r.err)
		}
	}

	env := environment(repo, runs)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := writeResults(filepath.Join(out, "compare.tsv"), env, results); err != nil {
		return err
	}
	var sizes []sizeResult
	if size {
		if sizes, err = measureSizes(); err != nil {
			return err
		}
		if err := writeSizes(filepath.Join(out, "compare-size.tsv"), env, sizes); err != nil {
			return err
		}
	}
	return writeSummary(filepath.Join(out, "compare.md"), env, forms, results, sizes)
}

type form struct{ dir, style string }

func wrapperURI(dir string) string { return crdPrefix + "__compare__/" + dir + ".xsl" }

func loadSamples(repo string) ([]sample, []form, error) {
	list, err := os.ReadFile(filepath.Join(repo, "testdata", "samples", "forms.tsv"))
	if err != nil {
		return nil, nil, err
	}
	var samples []sample
	var forms []form
	for _, line := range strings.Split(string(list), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		dir, style, ok := strings.Cut(line, "\t")
		if !ok {
			return nil, nil, fmt.Errorf("forms.tsv: bad line %q", line)
		}
		forms = append(forms, form{dir, style})
		files, err := filepath.Glob(filepath.Join(repo, "testdata", "samples", dir, "*.xml"))
		if err != nil {
			return nil, nil, err
		}
		sort.Strings(files)
		for _, f := range files {
			name := strings.TrimSuffix(filepath.Base(f), ".xml")
			s := sample{form: dir, name: name, styleURI: style}
			oracle := filepath.Join(repo, "testdata", "oracle", dir, name)
			if s.src, err = os.ReadFile(f); err != nil {
				return nil, nil, err
			}
			if s.want3, err = os.ReadFile(oracle + ".html"); err != nil {
				return nil, nil, err
			}
			if s.want2, err = os.ReadFile(oracle + ".noindent.html"); err != nil {
				return nil, nil, err
			}
			samples = append(samples, s)
		}
	}
	return samples, forms, nil
}

// safeCompile i safeRun zamieniają panikę kandydata na błąd, żeby jeden kandydat nie przerwał pomiaru.
func safeCompile(c candidate, st *store, uri string) (t transformer, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return c.compile(st, uri)
}

func safeRun(t transformer, src []byte) (out []byte, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return t(src)
}

func measure(c candidate, st *store, s sample, runs int) result {
	r := result{cand: c.name, form: s.form, name: s.name, wantRuns: textRuns(s.want3)}
	fail := func(err error) result {
		r.err = strings.Join(strings.Fields(st.clean(err.Error())), " ")
		if len(r.err) > 200 {
			r.err = r.err[:200]
		}
		return r
	}
	t, err := safeCompile(c, st, s.styleURI)
	if err != nil {
		return fail(err)
	}
	got, err := safeRun(t, s.src)
	if err != nil {
		return fail(err)
	}
	r.gotRuns = textRuns(got)
	r.text = canonical(got, true) == canonical(s.want3, true)
	r.dom = canonical(got, false) == canonical(s.want3, false)
	r.layer3 = bytes.Equal(normalize(got), normalize(s.want3))
	r.diff = describeDiff(got, s.want3, r)
	r.transformMed = median(runs, func() error { _, err := safeRun(t, s.src); return err })

	t2, err := safeCompile(c, st, wrapperURI(s.form))
	if err == nil {
		got2, err := safeRun(t2, s.src)
		r.layer2 = err == nil && bytes.Equal(got2, s.want2)
		if err == nil && !r.layer2 && r.diff == "" {
			r.diff = "layer 2: " + firstDiff(string(got2), string(s.want2))
		}
	}
	return r
}

// median uruchamia f runs razy po jednym przebiegu rozgrzewającym i zwraca medianę czasu.
// Błąd w którymkolwiek przebiegu daje 0 (pomiaru nie ma).
func median(runs int, f func() error) time.Duration {
	if f() != nil {
		return 0
	}
	ds := make([]time.Duration, runs)
	for i := range ds {
		runtime.GC()
		t0 := time.Now()
		if f() != nil {
			return 0
		}
		ds[i] = time.Since(t0)
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	if runs%2 == 1 {
		return ds[runs/2]
	}
	return (ds[runs/2-1] + ds[runs/2]) / 2
}

// env opisuje przebieg: nagłówek każdego pliku wyników. commit dostaje "-dirty", gdy kod biblioteki
// (xslt, internal, go.mod, go.sum) różni się od commitu; zmiany w dokumentach i narzędziach się nie liczą.
type env struct {
	date, commit, goVersion, platform, cpu string
	runs                                   int
	versions                               map[string]string // moduł -> wersja
}

func environment(repo string, runs int) env {
	e := env{
		date:      time.Now().UTC().Format("2006-01-02 15:04 UTC"),
		goVersion: runtime.Version(),
		platform:  runtime.GOOS + "/" + runtime.GOARCH,
		cpu:       cpuName(),
		runs:      runs,
		versions:  map[string]string{},
	}
	if b, err := exec.Command("git", "-C", repo, "rev-parse", "--short", "HEAD").Output(); err == nil {
		e.commit = strings.TrimSpace(string(b))
		if st, err := exec.Command("git", "-C", repo, "status", "--porcelain", "--", "xslt", "internal", "go.mod", "go.sum").Output(); err == nil && len(st) > 0 {
			e.commit += "-dirty"
		}
	}
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, d := range bi.Deps {
			v := d.Version
			if d.Replace != nil {
				v = "working tree"
			}
			e.versions[d.Path] = v
		}
	}
	return e
}

func cpuName() string {
	switch runtime.GOOS {
	case "darwin":
		if b, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
			return strings.TrimSpace(string(b))
		}
	case "linux":
		if b, err := os.ReadFile("/proc/cpuinfo"); err == nil {
			for _, l := range strings.Split(string(b), "\n") {
				if k, v, ok := strings.Cut(l, ":"); ok && strings.TrimSpace(k) == "model name" {
					return strings.TrimSpace(v)
				}
			}
		}
	}
	return fmt.Sprintf("%d CPUs", runtime.NumCPU())
}

func (e env) header(w *strings.Builder) {
	fmt.Fprintf(w, "# date\t%s\n# goxsltgo commit\t%s\n# go\t%s\n# platform\t%s\n# cpu\t%s\n# runs\t%d (median)\n",
		e.date, e.commit, e.goVersion, e.platform, e.cpu, e.runs)
	for _, c := range candidates {
		fmt.Fprintf(w, "# candidate\t%s\t%s\t%s\n", c.name, c.module, e.versions[c.module])
	}
}

func writeResults(path string, e env, rs []result) error {
	var w strings.Builder
	e.header(&w)
	w.WriteString("candidate\tform\tsample\ttext\tdom\tlayer3\tlayer2\ttext_runs\toracle_text_runs\tcompile_us\ttransform_us\terror\tfirst_difference\n")
	for _, r := range rs {
		fmt.Fprintf(&w, "%s\t%s\t%s\t%v\t%v\t%v\t%v\t%d\t%d\t%d\t%d\t%s\t%s\n", r.cand, r.form, r.name,
			r.text, r.dom, r.layer3, r.layer2, r.gotRuns, r.wantRuns,
			r.compileMedian.Microseconds(), r.transformMed.Microseconds(), r.err, r.diff)
	}
	return os.WriteFile(path, []byte(w.String()), 0o644)
}

// difference to udokumentowana różnica goxsltgo wobec xsltproc (testdata/samples/differences.tsv, ADR 0003):
// goxsltgo dopisuje insert dokładnie count razy, poza tym wynik jest równy wyroczni.
type difference struct {
	insert string
	count  int
}

func loadDifferences(repo string) (map[string]difference, error) {
	b, err := os.ReadFile(filepath.Join(repo, "testdata", "samples", "differences.tsv"))
	if err != nil {
		return nil, err
	}
	out := map[string]difference{}
	for _, line := range strings.Split(string(b), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		var n int
		if len(f) != 4 {
			return nil, fmt.Errorf("differences.tsv: bad line %q", line)
		}
		if _, err := fmt.Sscan(f[2], &n); err != nil || n < 1 {
			return nil, fmt.Errorf("differences.tsv: bad count in %q", line)
		}
		out[f[0]] = difference{f[1], n}
	}
	return out, nil
}

// equalWithInserts mówi, ile razy trzeba usunąć ins z got, żeby dostać want; ok=false, gdy to nie wystarcza.
// Wstawkę bierzemy tylko tam, gdzie want w tym miejscu jej nie ma.
func equalWithInserts(got, want []byte, ins string) (n int, ok bool) {
	i, j := 0, 0
	for i < len(got) {
		if bytes.HasPrefix(got[i:], []byte(ins)) && !bytes.HasPrefix(want[j:], []byte(ins)) {
			i += len(ins)
			n++
			continue
		}
		if j < len(want) && got[i] == want[j] {
			i++
			j++
			continue
		}
		return n, false
	}
	return n, j == len(want)
}
