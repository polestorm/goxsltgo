package main

import (
	"bytes"
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	nokogiri "github.com/go-nokogiri/nokogiri"
	goxslt "github.com/go-xslt/xslt"
	"github.com/knroy/go-xml/v2/xdm"
	gxpath "github.com/knroy/go-xml/v2/xpath"
	gxslt "github.com/knroy/go-xml/v2/xslt"
	"github.com/speedata/goxml"
	sdxslt "github.com/speedata/goxslt"

	ours "github.com/polestorm/goxsltgo/xslt"
)

// transformer przetwarza jeden dokument wejściowy skompilowanym arkuszem.
type transformer func(src []byte) ([]byte, error)

// candidate to jeden procesor uruchamiany przez publiczne API (czarna skrzynka).
// compile dostaje adres arkusza; arkusze i pliki MF podaje store, bez sieci.
type candidate struct {
	name    string // nazwa w tabelach
	module  string // ścieżka modułu, z której bierzemy wersję
	compile func(st *store, styleURI string) (transformer, error)
	cgo     bool // wymaga cgo (cgo_candidates.go); rozmiaru programu nie mierzymy, bo biblioteki C są dynamiczne
}

var candidates = []candidate{
	{name: "goxsltgo", module: "github.com/polestorm/goxsltgo", compile: compileOurs},
	{name: "go-xslt/xslt", module: "github.com/go-xslt/xslt", compile: compileGoXSLT},
	{name: "knroy/go-xml", module: "github.com/knroy/go-xml/v2", compile: compileGoXML},
	{name: "speedata/goxslt", module: "github.com/speedata/goxslt", compile: compileSpeedata},
}

// store podaje pliki z korpusu CRD (testdata/crd/crd.gov.pl) pod ich adresami http://crd.gov.pl/...
// oraz arkusze-nakładki warstwy 2 (ADR 0002) pod adresami http://crd.gov.pl/__compare__/<katalog>.xsl.
type store struct {
	mirror   string            // katalog lustra crd.gov.pl
	wrappers map[string][]byte // adres -> treść nakładki
	sdRoot   string            // lustro z adresami przepisanymi na ścieżki względne (speedata)
	sdBase   string            // ścieżka, którą lustro wstawia w miejsce http://crd.gov.pl/
}

const crdPrefix = "http://crd.gov.pl/"

func (s *store) path(uri string) (string, error) {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "http" || u.Host != "crd.gov.pl" {
		return "", fmt.Errorf("refused %q: only http://crd.gov.pl/ is served", uri)
	}
	return filepath.Join(s.mirror, filepath.FromSlash(u.Path)), nil
}

func (s *store) load(uri string) ([]byte, error) {
	if w, ok := s.wrappers[uri]; ok {
		return w, nil
	}
	p, err := s.path(uri)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

func resolveRef(href, base string) string {
	b, err := url.Parse(base)
	if err != nil || base == "" {
		return href
	}
	h, err := url.Parse(href)
	if err != nil {
		return href
	}
	return b.ResolveReference(h).String()
}

// wrapper to arkusz warstwy 2: importuje oryginał i zmienia tylko xsl:output (ADR 0002).
func wrapper(styleURI string) []byte {
	return []byte(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">` +
		`<xsl:import href="` + styleURI + `"/><xsl:output method="html" indent="no"/></xsl:stylesheet>`)
}

// buildSpeedataMirror kopiuje lustro do katalogu tymczasowego z adresami plików http://crd.gov.pl/ zamienionymi
// na ścieżki, bo speedata/goxslt nie ma resolvera i czyta arkusze z dysku. Adresy przestrzeni nazw zostają
// (inaczej szablony nie pasują do dokumentu). Ścieżka jest względna, bo bezwzględnej speedata nie przyjmuje,
// ale z każdego pliku prowadzi w to samo miejsce: nadmiarowe ".." kończą się na "/". Zwykła ścieżka względna
// od pliku z adresem psuje adresy, które arkusz trzyma w zmiennej i rozwija w innym module.
func (s *store) buildSpeedataMirror() error {
	dir, err := os.MkdirTemp("", "goxsltgo-compare-speedata-")
	if err != nil {
		return err
	}
	s.sdRoot = dir
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	base := strings.Repeat("../", 48) + strings.TrimPrefix(filepath.ToSlash(abs), "/") + "/"
	s.sdBase = base
	write := func(rel string, b []byte) error {
		out := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		b = nsAttr.ReplaceAll(b, []byte("${1}=\""+keepNS))
		b = bytes.ReplaceAll(b, []byte(crdPrefix), []byte(base))
		b = bytes.ReplaceAll(b, []byte(keepNS), []byte(crdPrefix))
		return os.WriteFile(out, b, 0o644)
	}
	err = filepath.Walk(s.mirror, func(p string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		rel, err := filepath.Rel(s.mirror, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return write(filepath.ToSlash(rel), b)
	})
	if err != nil {
		return err
	}
	for uri, b := range s.wrappers {
		if err := write(strings.TrimPrefix(uri, crdPrefix), b); err != nil {
			return err
		}
	}
	return nil
}

// nsAttr: atrybut z adresem przestrzeni nazw pod http://crd.gov.pl/, którego lustro nie zmienia.
var nsAttr = regexp.MustCompile(`(xmlns(?::[\w.-]+)?|targetNamespace|namespace)="http://crd\.gov\.pl/`)

// keepNS zastępuje na czas zamiany prefiks adresów przestrzeni nazw; w plikach XML nie może wystąpić.
const keepNS = "\x00crd-namespace\x00"

func compileOurs(st *store, styleURI string) (transformer, error) {
	sheet, err := st.load(styleURI)
	if err != nil {
		return nil, err
	}
	s, err := ours.Compile(sheet, ours.Options{BaseURI: styleURI, Resolver: st.load})
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) {
		return s.Transform(context.Background(), src, nil)
	}, nil
}

func compileGoXSLT(st *store, styleURI string) (transformer, error) {
	sheet, err := st.load(styleURI)
	if err != nil {
		return nil, err
	}
	r := goxslt.ResolverFunc(func(href, base string) (string, string, error) {
		if base == "" {
			base = styleURI
		}
		u := resolveRef(href, base)
		b, err := st.load(u)
		return string(b), u, err
	})
	s, err := goxslt.ParseStringWithResolver(string(sheet), r)
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) {
		doc, err := nokogiri.XML(string(src))
		if err != nil {
			return nil, err
		}
		out, err := s.Apply(doc, nil)
		return []byte(out), err
	}, nil
}

// goXMLResolver podaje knroy/go-xml moduły arkusza (xsl:import) i dokumenty (document()).
type goXMLResolver struct{ st *store }

func (r goXMLResolver) ResolveModule(href, base string) (*xdm.Node, string, error) {
	u := resolveRef(href, base)
	b, err := r.st.load(u)
	if err != nil {
		return nil, "", err
	}
	t, err := xdm.Parse(bytes.NewReader(b), xdm.ParseOptions{BaseURI: u})
	if err != nil {
		return nil, "", err
	}
	return t.Root, u, nil
}

func (r goXMLResolver) ResolveDocument(uri, base string) (*xdm.Tree, error) {
	u := resolveRef(uri, base)
	b, err := r.st.load(u)
	if err != nil {
		return nil, err
	}
	return xdm.Parse(bytes.NewReader(b), xdm.ParseOptions{BaseURI: u})
}

var _ gxpath.DocumentResolver = goXMLResolver{}

func compileGoXML(st *store, styleURI string) (transformer, error) {
	sheet, err := st.load(styleURI)
	if err != nil {
		return nil, err
	}
	t, err := xdm.Parse(bytes.NewReader(sheet), xdm.ParseOptions{BaseURI: styleURI})
	if err != nil {
		return nil, err
	}
	res := goXMLResolver{st}
	s, err := gxslt.Compile(t.Root, gxslt.CompileOptions{Resolver: res, BaseURI: styleURI})
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) {
		d, err := xdm.Parse(bytes.NewReader(src), xdm.ParseOptions{})
		if err != nil {
			return nil, err
		}
		out, err := s.Transform(context.Background(), d.Root, gxslt.TransformOptions{Documents: res})
		if err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		err = out.Serialize(&buf)
		return buf.Bytes(), err
	}, nil
}

func compileSpeedata(st *store, styleURI string) (transformer, error) {
	if !strings.HasPrefix(styleURI, crdPrefix) {
		return nil, fmt.Errorf("refused %q", styleURI)
	}
	path := filepath.Join(st.sdRoot, filepath.FromSlash(strings.TrimPrefix(styleURI, crdPrefix)))
	ss, err := sdxslt.CompileFile(path)
	if err != nil {
		return nil, err
	}
	return func(src []byte) ([]byte, error) {
		d, err := goxml.Parse(bytes.NewReader(src))
		if err != nil {
			return nil, err
		}
		res, err := sdxslt.Transform(ss, d)
		if err != nil {
			return nil, err
		}
		return []byte(sdxslt.SerializeWithOutput(res.Document, res.Output)), nil
	}, nil
}

// clean skraca w komunikacie ścieżki lustra do <mirror>/, żeby wynik nie zależał od katalogu tymczasowego.
func (s *store) clean(msg string) string {
	if s.sdBase != "" {
		msg = strings.ReplaceAll(msg, s.sdBase, "<mirror>/")
	}
	if s.sdRoot != "" {
		if abs, err := filepath.Abs(s.sdRoot); err == nil {
			msg = strings.ReplaceAll(msg, abs, "<mirror>")
		}
		msg = strings.ReplaceAll(msg, s.sdRoot, "<mirror>")
	}
	return msg
}
