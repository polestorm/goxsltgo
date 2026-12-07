// Program goxslt-speedata: najmniejsze użycie procesora do pomiaru rozmiaru (arkusz, dokument, wynik).
package main

import (
	"os"

	"github.com/speedata/goxml"
	"github.com/speedata/goxslt"
)

func main() {
	ss, err := goxslt.CompileFile(os.Args[1])
	if err != nil {
		os.Exit(1)
	}
	src, _ := os.Open(os.Args[2])
	d, err := goxml.Parse(src)
	if err != nil {
		os.Exit(1)
	}
	res, err := goxslt.Transform(ss, d)
	if err != nil {
		os.Exit(1)
	}
	os.Stdout.WriteString(goxslt.SerializeWithOutput(res.Document, res.Output))
}
