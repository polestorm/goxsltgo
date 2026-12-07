// Program go-xml: najmniejsze użycie procesora do pomiaru rozmiaru (arkusz, dokument, wynik).
package main

import (
	"context"
	"os"

	"github.com/knroy/go-xml/v2/xdm"
	"github.com/knroy/go-xml/v2/xslt"
)

func main() {
	style, _ := os.Open(os.Args[1])
	src, _ := os.Open(os.Args[2])
	st, err := xdm.Parse(style, xdm.ParseOptions{BaseURI: os.Args[1]})
	if err != nil {
		os.Exit(1)
	}
	s, err := xslt.Compile(st.Root, xslt.CompileOptions{BaseURI: os.Args[1]})
	if err != nil {
		os.Exit(1)
	}
	d, err := xdm.Parse(src, xdm.ParseOptions{})
	if err != nil {
		os.Exit(1)
	}
	res, err := s.Transform(context.Background(), d.Root, xslt.TransformOptions{})
	if err != nil {
		os.Exit(1)
	}
	if err := res.Serialize(os.Stdout); err != nil {
		os.Exit(1)
	}
}
