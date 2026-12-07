// Program baseline czyta arkusz i dokument i wypisuje je bez przetwarzania: punkt odniesienia dla pomiaru,
// ile procesor XSLT dodaje do programu.
package main

import "os"

func main() {
	style, _ := os.ReadFile(os.Args[1])
	src, _ := os.ReadFile(os.Args[2])
	os.Stdout.Write(style)
	os.Stdout.Write(src)
}
