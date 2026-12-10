package xslt

import "testing"

// TestFormatDecimal: format-number() tam, gdzie xsltproc odbiega od rekomendacji albo czego wyrocznia nie
// sprawdza (ADR 0003, ADR 0005).
// REQ: XSL-012
func TestFormatDecimal(t *testing.T) {
	arabic := defaultDecimalFormat
	arabic.zero = '٠'
	for _, c := range []struct {
		x    float64
		p    string
		df   decimalFormat
		want string
	}{
		// apostrofy: tekst dosłowny (składnia JDK 1.1); xsltproc daje "#05" i odrzuca "0' units'"
		{5, "'#'0", defaultDecimalFormat, "#5"},
		{12, "0' units'", defaultDecimalFormat, "12 units"},
		{12, "0'''s'", defaultDecimalFormat, "12's"},
		{12, "'%'0", defaultDecimalFormat, "%12"},
		// cyfry od zero-digit; xsltproc psuje znaki spoza ASCII
		{-1234.5, "#,##٠.٠٠", arabic, "-١,٢٣٤.٥٠"},
		// liczba całkowita dokładnie, jak w XPath 4.2 (ADR 0003); xsltproc: 123456789012345706
		{123456789012345678, "0", defaultDecimalFormat, "123456789012345680"},
		{1e21, "#,##0", defaultDecimalFormat, "1,000,000,000,000,000,000,000"},
		// najmniejsza liczba podnormalna zaokrąglona do zera
		{5e-324, "0.00", defaultDecimalFormat, "0.00"},
		// nieskończoność z podwzorcem ujemnym; xsltproc pomija podwzorzec
		{-1 / zero(), "0;(0)", defaultDecimalFormat, "(Infinity)"},
		// zaokrąglenie przenoszone przez wszystkie cyfry
		{99.995, "0.00", defaultDecimalFormat, "100.00"},
		{0.0005, "#.###", defaultDecimalFormat, ".001"},
	} {
		got, err := formatDecimal(c.x, c.p, c.df)
		if err != nil {
			t.Errorf("%v %q: %v", c.x, c.p, err)
			continue
		}
		if got != c.want {
			t.Errorf("%v %q: got %q, want %q", c.x, c.p, got, c.want)
		}
	}
	for _, p := range []string{"", "abc", "0.0.0", "0;0;0", "#0#", "0.#0", "0%‰", "'0", "0 x 0"} {
		if _, err := formatDecimal(1, p, defaultDecimalFormat); err == nil {
			t.Errorf("pattern %q: no error", p)
		}
	}
}

func zero() float64 { return 0 }

// TestDecimalFormatErrors: deklaracje i wywołania, które są błędem (§12.3).
// REQ: XSL-012
func TestDecimalFormatErrors(t *testing.T) {
	for _, c := range []struct{ body, code string }{
		{`<xsl:decimal-format decimal-separator=",,"/>`, CodeStylesheet},
		{`<xsl:decimal-format zero-digit="1"/>`, CodeStylesheet},
		{`<xsl:decimal-format name="d" NaN="x"/><xsl:decimal-format name="d" NaN="y"/>`, CodeStylesheet},
		{`<xsl:decimal-format/><xsl:decimal-format minus-sign="~"/>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:value-of select="format-number(1, '0', 'none')"/></xsl:template>`, CodeStylesheet},
		{`<xsl:template match="/"><xsl:value-of select="format-number(1, '0', 'q:none')"/></xsl:template>`, CodeXPathUnknownPrefix},
		{`<xsl:template match="/"><xsl:value-of select="format-number(1, '0.0.0')"/></xsl:template>`, CodeStylesheet},
	} {
		_, err := run(t, sheetHead+c.body+`</xsl:stylesheet>`, `<a/>`, Options{})
		if err == nil {
			t.Errorf("%s: no error, want %s", c.body, c.code)
			continue
		}
		checkCode(t, err, c.code)
	}
	// ta sama deklaracja dwa razy (z tymi samymi wartościami) jest dozwolona
	got, err := run(t, sheetHead+`<xsl:decimal-format name="d" NaN="-"/><xsl:decimal-format name="d" NaN="-"/>`+
		`<xsl:template match="/"><xsl:value-of select="format-number('x', '0', 'd')"/></xsl:template></xsl:stylesheet>`, `<a/>`, Options{})
	if err != nil || got != "-" {
		t.Errorf("repeated declaration: got %q, %v", got, err)
	}
}
