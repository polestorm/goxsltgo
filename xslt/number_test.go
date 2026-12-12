package xslt

import "testing"

// TestNumberSpec: xsl:number tam, gdzie xsltproc odbiega od rekomendacji albo czego wyrocznia nie sprawdza
// (ADR 0003, ADR 0005 pkt 9).
// REQ: XSL-017
func TestNumberSpec(t *testing.T) {
	src := `<?a x?><doc><?b x?><s><s><x/></s></s><s/><?b y?></doc>`
	for _, c := range []struct{ name, body, want string }{
		// korzeń pasuje do domyślnego count (ten sam typ węzła); xsltproc daje pusty napis dla single i multiple
		{"root", `<xsl:template match="/"><xsl:number/>,<xsl:number level="multiple"/>,<xsl:number level="any"/></xsl:template>`, "1,1,1"},
		// domyślne count dla instrukcji przetwarzania porównuje cel
		{"pi-target", `<xsl:template match="/"><xsl:for-each select="//processing-instruction()"><xsl:number level="any"/>;</xsl:for-each></xsl:template>`, "1;1;2;"},
		// level="any" z from: liczą się tylko węzły po węźle from (7.7); xsltproc liczy też sam węzeł from
		{"any-from", `<xsl:template match="/"><xsl:for-each select="//x"><xsl:number level="any" count="s" from="s"/></xsl:for-each></xsl:template>`, ""},
		{"any-from-after", `<xsl:template match="/"><xsl:for-each select="//s[not(*)]"><xsl:number level="any" count="s|x" from="x"/></xsl:for-each></xsl:template>`, "1"},
		// level="any" bez pasujących węzłów daje pustą listę (erratum E23); xsltproc pisze 0
		{"any-empty", `<xsl:template match="/"><xsl:number level="any" count="none" format="[1]"/></xsl:template>`, ""},
		// pusta lista dla single i multiple: pusty napis, bez przedrostka i przyrostka (jak xsltproc)
		{"single-empty", `<xsl:template match="/"><xsl:number count="none" format="[1]"/><xsl:number level="multiple" count="none" format="[1]"/></xsl:template>`, ""},
		// from pasujący do węzła bieżącego wyklucza go (potomkowie węzła from), jak xsltproc
		{"single-from-self", `<xsl:template match="/"><xsl:for-each select="//x"><xsl:number from="x"/>|<xsl:number level="multiple" count="s|x" from="s"/></xsl:for-each></xsl:template>`, "|1"},
		// grouping-separator i grouping-size jako szablony wartości (7.7.1); xsltproc ich nie liczy
		{"grouping-avt", `<xsl:template match="/"><xsl:number value="1000" grouping-separator="{'_'}" grouping-size="{1 + 1}"/></xsl:template>`, "10_00"},
		// lang i letter-value są przyjmowane (xsltproc ich nie obsługuje), alfabet zostaje łaciński
		{"lang", `<xsl:template match="/"><xsl:number value="3" format="a" lang="en" letter-value="alphabetic"/>,<xsl:number value="3" format="i" letter-value="{'traditional'}"/></xsl:template>`, "c,iii"},
		// token spoza obsługiwanych ciągów to "1" (7.7.1); xsltproc czyta "ab" jak "a", "ii" jak "i"
		{"tokens", `<xsl:template match="/"><xsl:number value="3" format="ab"/>,<xsl:number value="3" format="ii"/>,<xsl:number value="3" format="Aa"/>,<xsl:number value="3" format="&#x2460;"/>,<xsl:number value="3" format="&#x2160;"/></xsl:template>`, "3,3,3,3,3"},
		// cyfry dziesiętne każdej rodziny Nd, także poza BMP i pełnej szerokości; xsltproc bierze je za przedrostek
		{"digits", `<xsl:template match="/"><xsl:number value="12" format="&#xFF11;"/>,<xsl:number value="3" format="&#x1D7CF;"/>,<xsl:number value="3" format="&#x1D7D8;&#x1D7D9;"/>,<xsl:number value="7" format="&#x660;&#x661;&#x660;"/></xsl:template>`, "１２,𝟑,𝟘𝟛,7"},
		// wartość NaN, nieskończona albo mniejsza niż 0.5: napis jak z string() (erratum E24); xsltproc: 0
		{"bad-value", `<xsl:template match="/"><xsl:number value="-2"/>,<xsl:number value="0.4"/>,<xsl:number value="'x'" format="(1)"/>,<xsl:number value="-1 div 0"/></xsl:template>`, "-2,0.4,NaN,-Infinity"},
		// separator grupowania dłuższy niż jeden znak: pierwszy znak, jak xsltproc
		{"grouping-long", `<xsl:template match="/"><xsl:number value="1234567" grouping-separator="ab" grouping-size="2"/></xsl:template>`, "1a23a45a67"},
		// zmienne w count i from
		{"vars", `<xsl:variable name="n" select="'s'"/><xsl:template match="/"><xsl:for-each select="//x"><xsl:number level="multiple" count="*[name() = $n]"/></xsl:for-each></xsl:template>`, "1.1"},
	} {
		got, err := run(t, sheetHead+c.body+`</xsl:stylesheet>`, src, Options{})
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

// TestNumberErrors: błędne xsl:number.
// REQ: XSL-017
func TestNumberErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:template match="/"><xsl:number level="all"/></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:number count="1 + 1"/></xsl:template>`, CodeXPathPattern},
		{`<xsl:template match="/"><xsl:number from="a["/></xsl:template>`, CodeXPathSyntax},
		{`<xsl:template match="/"><xsl:number value="1" format="{"/></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:number><xsl:text>x</xsl:text></xsl:number></xsl:template>`, CodeStylesheet},
	} {
		_, err := Compile([]byte(sheetHead+c.body+`</xsl:stylesheet>`), Options{})
		checkCode(t, err, c.code)
	}
}
