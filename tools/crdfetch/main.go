// Command crdfetch downloads the public CRD stylesheets used as the goxsltgo
// test corpus, follows their dependencies, and writes or checks a manifest.
//
// Every file is stored under testdata/crd/<host>/<URL path>, so a resolver
// can map an absolute URL to a file without a lookup table.
//
//	crdfetch fetch  [-root testdata/crd]   # download roots.txt + dependencies, write manifest.tsv
//	crdfetch verify [-root testdata/crd]   # check local files against manifest.tsv (offline)
//	crdfetch remote [-root testdata/crd]   # download every manifest URL again and compare sums
//
// Dependencies followed: xsl:import/xsl:include href, quoted absolute
// crd.gov.pl URLs ending in .xsl/.xsd/.xml inside stylesheets (document()
// targets, usually xsl:param defaults), and xs:import/xs:include
// schemaLocation inside schemas.
package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// entry is one line of manifest.tsv.
type entry struct {
	URL    string
	Path   string // relative to root
	Size   int64
	SHA256 string
}

var (
	reHref      = regexp.MustCompile(`<xsl:(?:import|include)\s[^>]*href="([^"]+)"`)
	reLiteral   = regexp.MustCompile(`['"](https?://crd\.gov\.pl/[^'"\s]+\.(?:xsl|xsd|xml))['"]`)
	reSchemaLoc = regexp.MustCompile(`<(?:xs|xsd):(?:import|include)\s[^>]*schemaLocation="([^"]+)"`)
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	cmd := os.Args[1]
	fs := flag.NewFlagSet(cmd, flag.ExitOnError)
	root := fs.String("root", "testdata/crd", "corpus directory (contains roots.txt and manifest.tsv)")
	fs.Parse(os.Args[2:])
	var err error
	switch cmd {
	case "fetch":
		err = fetchAll(*root)
	case "verify":
		err = verify(*root, false)
	case "remote":
		err = verify(*root, true)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "crdfetch:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: crdfetch fetch|verify|remote [-root dir]")
	os.Exit(2)
}

var client = &http.Client{Timeout: 60 * time.Second}

func download(u string) ([]byte, error) {
	// CRD serves the same files over https; the http form is kept as the
	// identity because that is how stylesheets refer to each other.
	fetchURL := strings.Replace(u, "http://", "https://", 1)
	req, err := http.NewRequest("GET", fetchURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "goxsltgo-crdfetch")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", fetchURL, resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// localPath maps a URL to a path relative to the corpus root.
func localPath(u string) (string, error) {
	p, err := url.Parse(u)
	if err != nil {
		return "", err
	}
	clean := path.Clean("/" + p.Path)
	if strings.HasSuffix(p.Path, "/") || clean == "/" {
		return "", fmt.Errorf("%s: not a file URL", u)
	}
	return filepath.FromSlash(p.Host + clean), nil
}

// canonical turns a dependency reference into the http:// form used as the key.
func canonical(base, ref string) (string, error) {
	b, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	r, err := url.Parse(ref)
	if err != nil {
		return "", err
	}
	abs := b.ResolveReference(r)
	abs.Scheme = "http"
	abs.Fragment = ""
	return abs.String(), nil
}

func deps(u string, data []byte) []string {
	var out []string
	s := string(data)
	add := func(ref string) {
		if c, err := canonical(u, ref); err == nil && strings.Contains(c, "crd.gov.pl/") {
			out = append(out, c)
		}
	}
	switch {
	case strings.HasSuffix(u, ".xsl"):
		for _, m := range reHref.FindAllStringSubmatch(s, -1) {
			add(m[1])
		}
		for _, m := range reLiteral.FindAllStringSubmatch(s, -1) {
			add(m[1])
		}
	case strings.HasSuffix(u, ".xsd"):
		for _, m := range reSchemaLoc.FindAllStringSubmatch(s, -1) {
			add(m[1])
		}
	}
	return out
}

func readRoots(root string) ([]string, error) {
	f, err := os.Open(filepath.Join(root, "roots.txt"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var roots []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		u := strings.Fields(line)[0]
		c, err := canonical(u, u)
		if err != nil {
			return nil, err
		}
		roots = append(roots, c)
	}
	return roots, sc.Err()
}

func fetchAll(root string) error {
	roots, err := readRoots(root)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	queue := append([]string(nil), roots...)
	var entries []entry
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		if seen[u] {
			continue
		}
		seen[u] = true
		rel, err := localPath(u)
		if err != nil {
			return err
		}
		data, err := download(u)
		if err != nil {
			return err
		}
		full := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		entries = append(entries, entry{u, filepath.ToSlash(rel), int64(len(data)), hex.EncodeToString(sum[:])})
		fmt.Printf("%7d %s\n", len(data), u)
		queue = append(queue, deps(u, data)...)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].URL < entries[j].URL })
	return writeManifest(root, entries)
}

func writeManifest(root string, entries []entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "# goxsltgo CRD corpus manifest, fetched %s by tools/crdfetch\n", time.Now().UTC().Format("2006-01-02"))
	b.WriteString("# url\tpath\tsize\tsha256\n")
	for _, e := range entries {
		fmt.Fprintf(&b, "%s\t%s\t%d\t%s\n", e.URL, e.Path, e.Size, e.SHA256)
	}
	return os.WriteFile(filepath.Join(root, "manifest.tsv"), []byte(b.String()), 0o644)
}

func readManifest(root string) ([]entry, error) {
	data, err := os.ReadFile(filepath.Join(root, "manifest.tsv"))
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Split(line, "\t")
		if len(f) != 4 {
			return nil, fmt.Errorf("manifest: bad line %q", line)
		}
		n, err := strconv.ParseInt(f[2], 10, 64)
		if err != nil {
			return nil, err
		}
		out = append(out, entry{f[0], f[1], n, f[3]})
	}
	return out, nil
}

func verify(root string, remote bool) error {
	entries, err := readManifest(root)
	if err != nil {
		return err
	}
	bad := 0
	for _, e := range entries {
		var data []byte
		if remote {
			data, err = download(e.URL)
		} else {
			data, err = os.ReadFile(filepath.Join(root, filepath.FromSlash(e.Path)))
		}
		if err != nil {
			fmt.Printf("ERROR   %s: %v\n", e.URL, err)
			bad++
			continue
		}
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != e.SHA256 {
			fmt.Printf("CHANGED %s: sha256 %s, manifest %s\n", e.URL, got, e.SHA256)
			bad++
			continue
		}
		fmt.Printf("ok      %s\n", e.URL)
	}
	if bad > 0 {
		return errors.New(strconv.Itoa(bad) + " file(s) differ from the manifest")
	}
	fmt.Printf("%d files match the manifest\n", len(entries))
	return nil
}
