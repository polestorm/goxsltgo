// Command w3cfetch downloads the part of the W3C XSLT test suite
// (https://github.com/w3c/xslt30-test) that applies to XSLT 1.0, at a pinned
// commit, and writes or checks a manifest with SHA-256 sums.
//
// The suite is not kept in the repository: files go to testdata/w3c/suite/
// (ignored by git), only testdata/w3c/manifest.tsv is committed.
//
//	w3cfetch update [-root testdata/w3c]   # select files at the pinned commit, download, write manifest.tsv
//	w3cfetch fetch  [-root testdata/w3c]   # download what is missing or wrong, then check every sum
//	w3cfetch verify [-root testdata/w3c]   # check local files against manifest.tsv (offline)
//
// Selection: every test set listed in catalog.xml that has a test case whose
// <spec> dependency names XSLT10 (XSLT10+, "XSLT10 XSLT20"), the whole flat
// directory of that test set, and every file those files refer to by a
// quoted relative path that exists in the suite (xsl:import, xsl:include,
// document() arguments, DTDs, external entities), followed transitively.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The suite and the commit the manifest is pinned to (ADR 0005, decision 3).
const (
	repo   = "w3c/xslt30-test"
	commit = "fddf1cf920087e791f13315d68dfbe874d97dc56"
)

// entry is one line of manifest.tsv.
type entry struct {
	Path   string // path in the suite, slash-separated
	Size   int64
	SHA256 string
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fs.String("root", "testdata/w3c", "directory with manifest.tsv; files go to <root>/suite")
	fs.Parse(os.Args[2:])
	var err error
	switch cmd {
	case "update":
		err = update(*root)
	case "fetch":
		err = fetch(*root)
	case "verify":
		err = verify(*root)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "w3cfetch:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: w3cfetch update|fetch|verify [-root dir]")
	os.Exit(2)
}

var client = &http.Client{Timeout: 60 * time.Second}

func get(u string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goxsltgo-w3cfetch")
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		resp, err := client.Do(req)
		if err != nil {
			last = err
			continue
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
		resp.Body.Close()
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			last = fmt.Errorf("%s: %s", u, resp.Status)
			if resp.StatusCode == http.StatusNotFound {
				break
			}
			continue
		}
		return data, nil
	}
	return nil, last
}

func rawURL(p string) string {
	return "https://raw.githubusercontent.com/" + repo + "/" + commit + "/" + p
}

// tree lists every file of the suite at the pinned commit.
func tree() (map[string]bool, error) {
	data, err := get("https://api.github.com/repos/" + repo + "/git/trees/" + commit + "?recursive=1")
	if err != nil {
		return nil, err
	}
	var t struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
		Truncated bool `json:"truncated"`
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	if t.Truncated {
		return nil, errors.New("the tree listing is truncated")
	}
	files := map[string]bool{}
	for _, e := range t.Tree {
		if e.Type == "blob" {
			files[e.Path] = true
		}
	}
	return files, nil
}

// xslt10 reports whether a <spec value> applies to an XSLT 1.0 processor.
func xslt10(v string) bool {
	for _, f := range strings.Fields(v) {
		if f == "XSLT10" || f == "XSLT10+" {
			return true
		}
	}
	return false
}

// testSets returns the test set files of catalog.xml.
func testSets(catalog []byte) ([]string, error) {
	var c struct {
		Sets []struct {
			File string `xml:"file,attr"`
		} `xml:"test-set"`
	}
	if err := xml.Unmarshal(catalog, &c); err != nil {
		return nil, err
	}
	var out []string
	for _, s := range c.Sets {
		out = append(out, s.File)
	}
	return out, nil
}

// hasXSLT10 reports whether a test set file has a test case (or a set-level dependency) for XSLT 1.0.
func hasXSLT10(set []byte) bool {
	d := xml.NewDecoder(strings.NewReader(string(set)))
	for {
		t, err := d.Token()
		if err != nil {
			return false
		}
		if s, ok := t.(xml.StartElement); ok && s.Name.Local == "spec" {
			for _, a := range s.Attr {
				if a.Name.Local == "value" && xslt10(a.Value) {
					return true
				}
			}
		}
	}
}

// quoted finds relative references inside a text file.
var quoted = regexp.MustCompile(`["']([^"'<>\s{}$]+\.(?:xml|xsl|xslt|dtd|ent|txt|xsd|html|css))["']`)

func refs(p string, data []byte, files map[string]bool) []string {
	var out []string
	dir := path.Dir(p)
	for _, m := range quoted.FindAllSubmatch(data, -1) {
		r := string(m[1])
		if strings.Contains(r, ":") {
			continue
		}
		q := path.Clean(path.Join(dir, r))
		if files[q] {
			out = append(out, q)
		}
	}
	return out
}

func update(root string) error {
	files, err := tree()
	if err != nil {
		return err
	}
	fmt.Printf("suite at %s: %d files\n", commit[:7], len(files))
	catalog, err := get(rawURL("catalog.xml"))
	if err != nil {
		return err
	}
	sets, err := testSets(catalog)
	if err != nil {
		return err
	}
	data := map[string][]byte{"catalog.xml": catalog}
	want := map[string]bool{"catalog.xml": true}
	var queue []string
	add := func(p string) {
		if !want[p] {
			want[p] = true
			queue = append(queue, p)
		}
	}
	setData, err := getAll(sets)
	if err != nil {
		return err
	}
	used := 0
	for i, s := range sets {
		if !hasXSLT10(setData[i]) {
			continue
		}
		used++
		dir := path.Dir(s)
		for f := range files {
			if path.Dir(f) == dir {
				add(f)
			}
		}
	}
	fmt.Printf("%d of %d test sets have XSLT 1.0 cases\n", used, len(sets))
	for len(queue) > 0 {
		batch := queue
		queue = nil
		got, err := getAll(batch)
		if err != nil {
			return err
		}
		for i, p := range batch {
			data[p] = got[i]
			for _, r := range refs(p, got[i], files) {
				add(r)
			}
		}
	}
	var entries []entry
	for p := range want {
		b := data[p]
		if err := store(root, p, b); err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		entries = append(entries, entry{p, int64(len(b)), hex.EncodeToString(sum[:])})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return writeManifest(root, entries)
}

// getAll downloads files of the suite in parallel, keeping the order.
func getAll(paths []string) ([][]byte, error) {
	out := make([][]byte, len(paths))
	errs := make([]error, len(paths))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			out[i], errs[i] = get(rawURL(p))
		}()
	}
	wg.Wait()
	return out, errors.Join(errs...)
}

func local(root, p string) string {
	return filepath.Join(root, "suite", filepath.FromSlash(p))
}

func store(root, p string, b []byte) error {
	f := local(root, p)
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f, b, 0o644)
}

func writeManifest(root string, entries []entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# W3C XSLT test suite, files for XSLT 1.0 cases; selected and fetched %s by tools/w3cfetch\n", time.Now().UTC().Format("2006-01-02"))
	fmt.Fprintf(&b, "# repository https://github.com/%s commit %s\n", repo, commit)
	b.WriteString("# path\tsize\tsha256\n")
	var total int64
	for _, e := range entries {
		fmt.Fprintf(&b, "%s\t%d\t%s\n", e.Path, e.Size, e.SHA256)
		total += e.Size
	}
	fmt.Printf("manifest: %d files, %d bytes\n", len(entries), total)
	return os.WriteFile(filepath.Join(root, "manifest.tsv"), []byte(b.String()), 0o644)
}

func readManifest(root string) ([]entry, error) {
	f, err := os.Open(filepath.Join(root, "manifest.tsv"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []entry
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			if strings.HasPrefix(line, "# repository ") && !strings.HasSuffix(line, " commit "+commit) {
				return nil, errors.New("manifest.tsv is pinned to another commit than this tool: " + line)
			}
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 3 {
			return nil, fmt.Errorf("manifest.tsv: bad line %q", line)
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("manifest.tsv: bad size in %q", line)
		}
		if strings.Contains(f[0], "..") || path.IsAbs(f[0]) {
			return nil, fmt.Errorf("manifest.tsv: bad path %q", f[0])
		}
		out = append(out, entry{f[0], n, f[2]})
	}
	return out, sc.Err()
}

// check reports whether the local copy of e matches its sum.
func check(root string, e entry) bool {
	b, err := os.ReadFile(local(root, e.Path))
	if err != nil {
		return false
	}
	sum := sha256.Sum256(b)
	return int64(len(b)) == e.Size && hex.EncodeToString(sum[:]) == e.SHA256
}

func fetch(root string) error {
	entries, err := readManifest(root)
	if err != nil {
		return err
	}
	var missing []string
	for _, e := range entries {
		if !check(root, e) {
			missing = append(missing, e.Path)
		}
	}
	fmt.Printf("%d of %d files to download\n", len(missing), len(entries))
	got, err := getAll(missing)
	if err != nil {
		return err
	}
	for i, p := range missing {
		if err := store(root, p, got[i]); err != nil {
			return err
		}
	}
	return verify(root)
}

func verify(root string) error {
	entries, err := readManifest(root)
	if err != nil {
		return err
	}
	bad := 0
	for _, e := range entries {
		if !check(root, e) {
			fmt.Println("mismatch or missing:", e.Path)
			bad++
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d of %d files do not match manifest.tsv", bad, len(entries))
	}
	fmt.Printf("%d files match manifest.tsv (%s at %s)\n", len(entries), repo, commit[:7])
	return nil
}
