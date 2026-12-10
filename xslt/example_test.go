package xslt_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/polestorm/goxsltgo/xslt"
)

// Example transforms a document with a stylesheet that imports another module. The Resolver serves the
// imported file from memory; without a Resolver, imports and document() are refused.
func Example() {
	files := map[string]string{
		"https://example.com/xsl/common.xsl": `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="item"><li><xsl:value-of select="."/></li></xsl:template>
</xsl:stylesheet>`,
	}
	resolve := func(uri string) ([]byte, error) {
		if s, ok := files[uri]; ok {
			return []byte(s), nil
		}
		return nil, errors.New("not found")
	}
	sheet := `<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:import href="common.xsl"/>
  <xsl:output method="html" indent="no"/>
  <xsl:param name="title" select="'Items'"/>
  <xsl:template match="/"><html><body><h1><xsl:value-of select="$title"/></h1><ul><xsl:apply-templates select="list/item"/></ul></body></html></xsl:template>
</xsl:stylesheet>`
	s, err := xslt.Compile([]byte(sheet), xslt.Options{BaseURI: "https://example.com/xsl/main.xsl", Resolver: resolve})
	if err != nil {
		fmt.Println(err)
		return
	}
	out, err := s.Transform(context.Background(), []byte(`<list><item>one</item><item>two &amp; three</item></list>`), xslt.Params{"title": "Shopping"})
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Print(string(out))
	// Output:
	// <html><body><h1>Shopping</h1><ul><li>one</li><li>two &amp; three</li></ul></body></html>
}

// ExampleError shows how to read the stable code of an error.
func ExampleError() {
	_, err := xslt.Compile([]byte(`<xsl:stylesheet version="1.0" xmlns:xsl="http://www.w3.org/1999/XSL/Transform">
  <xsl:template match="/"><xsl:value-of select="no-such-function()"/></xsl:template>
</xsl:stylesheet>`), xslt.Options{})
	var e *xslt.Error
	if errors.As(err, &e) {
		fmt.Println(e.Code, e.Line)
	}
	// Output:
	// xpath-unknown-function 2
}
