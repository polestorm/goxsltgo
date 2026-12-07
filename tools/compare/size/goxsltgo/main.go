// Program goxsltgo: najmniejsze użycie procesora do pomiaru rozmiaru (arkusz, dokument, wynik).
package main

import (
	"context"
	"os"

	"github.com/polestorm/goxsltgo/xslt"
)

func main() {
	style, _ := os.ReadFile(os.Args[1])
	src, _ := os.ReadFile(os.Args[2])
	s, err := xslt.Compile(style, xslt.Options{BaseURI: os.Args[1]})
	if err != nil {
		os.Exit(1)
	}
	out, err := s.Transform(context.Background(), src, nil)
	if err != nil {
		os.Exit(1)
	}
	os.Stdout.Write(out)
}
