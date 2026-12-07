// Program go-xslt: najmniejsze użycie procesora do pomiaru rozmiaru (arkusz, dokument, wynik).
package main

import (
	"os"

	nokogiri "github.com/go-nokogiri/nokogiri"
	"github.com/go-xslt/xslt"
)

func main() {
	style, _ := os.ReadFile(os.Args[1])
	src, _ := os.ReadFile(os.Args[2])
	s, err := xslt.ParseString(string(style))
	if err != nil {
		os.Exit(1)
	}
	doc, err := nokogiri.XML(string(src))
	if err != nil {
		os.Exit(1)
	}
	out, err := s.Apply(doc, nil)
	if err != nil {
		os.Exit(1)
	}
	os.Stdout.WriteString(out)
}
