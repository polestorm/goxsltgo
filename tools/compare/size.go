package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// sizeResult to rozmiar programu z size/<dir> i moduły spoza biblioteki standardowej, które wciąga.
type sizeResult struct {
	cand  string
	bytes int64
	added int64    // bytes minus program baseline
	deps  []string // moduły poza modułem kandydata
}

// sizePrograms: kandydat -> katalog programu w size/.
var sizePrograms = map[string]string{
	"goxsltgo":        "goxsltgo",
	"go-xslt/xslt":    "go-xslt",
	"knroy/go-xml":    "go-xml",
	"speedata/goxslt": "goxslt-speedata",
}

// moduleDir to katalog tego modułu (tools/compare); go build i go list biegną w nim.
func moduleDir() (string, error) {
	b, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", err
	}
	gomod := strings.TrimSpace(string(b))
	if filepath.Base(filepath.Dir(gomod)) != "compare" {
		return "", fmt.Errorf("run from tools/compare (go.mod here is %q)", gomod)
	}
	return filepath.Dir(gomod), nil
}

// build buduje program tak jak do wydania: bez cgo, -trimpath, bez tablic symboli i DWARF.
func build(dir, pkg string) (int64, error) {
	tmp, err := os.MkdirTemp("", "goxsltgo-compare-size-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "prog")
	cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", bin, "./size/"+pkg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return 0, fmt.Errorf("build %s: %v\n%s", pkg, err, out)
	}
	fi, err := os.Stat(bin)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

func deps(dir, pkg, own string) ([]string, error) {
	cmd := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}{{end}}", "./size/"+pkg)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list %s: %v", pkg, err)
	}
	seen := map[string]bool{}
	for _, m := range strings.Fields(string(out)) {
		if m == "github.com/polestorm/goxsltgo/tools/compare" || m == own {
			continue
		}
		seen[m] = true
	}
	var ms []string
	for m := range seen {
		ms = append(ms, m)
	}
	sort.Strings(ms)
	return ms, nil
}

func measureSizes() ([]sizeResult, error) {
	dir, err := moduleDir()
	if err != nil {
		return nil, err
	}
	base, err := build(dir, "baseline")
	if err != nil {
		return nil, err
	}
	var rs []sizeResult
	for _, c := range candidates {
		if c.cgo {
			continue // program z cgo nie buduje się z CGO_ENABLED=0, a libxml2 i libxslt są ładowane dynamicznie
		}
		pkg := sizePrograms[c.name]
		n, err := build(dir, pkg)
		if err != nil {
			return nil, err
		}
		ds, err := deps(dir, pkg, c.module)
		if err != nil {
			return nil, err
		}
		rs = append(rs, sizeResult{cand: c.name, bytes: n, added: n - base, deps: ds})
	}
	return rs, nil
}

func writeSizes(path string, e env, rs []sizeResult) error {
	var w strings.Builder
	e.header(&w)
	w.WriteString("# size: go build -trimpath -ldflags=\"-s -w\" with CGO_ENABLED=0 of tools/compare/size/<program>;\n")
	w.WriteString("# added = size minus size/baseline (reads the same two files, no XSLT)\n")
	w.WriteString("candidate\tbytes\tadded_bytes\tmodules\tmodule_list\n")
	for _, r := range rs {
		fmt.Fprintf(&w, "%s\t%d\t%d\t%d\t%s\n", r.cand, r.bytes, r.added, len(r.deps), strings.Join(r.deps, " "))
	}
	return os.WriteFile(path, []byte(w.String()), 0o644)
}
