package xslt

import (
	"errors"
	"testing"
)

const xslDecl = `xmlns:xsl="http://www.w3.org/1999/XSL/Transform"`

func sheetV(version, body string) string {
	return `<xsl:stylesheet version="` + version + `" ` + xslDecl + ` xmlns:q="urn:q"><xsl:output method="text"/>` + body + `</xsl:stylesheet>`
}

// TestForwardsSpec: tryb zgodności w przód, elementy i funkcje rozszerzeń, arkusz uproszczony i funkcje
// *-available według rekomendacji tam, gdzie xsltproc od niej odbiega (ADR 0003).
// REQ: XSL-018, XSL-019, XSL-020, XSL-009
func TestForwardsSpec(t *testing.T) {
	cases := []struct{ name, sheet, want string }{
		// XSLT 2.5: tryb zgodności w przód, gdy version nie jest 1.0; xsltproc traktuje 1.1 jak 1.0
		{"version-1.1", sheetV("1.1", `<xsl:future/><xsl:template match="/"><xsl:future><xsl:fallback>fb</xsl:fallback></xsl:future></xsl:template>`), "fb"},
		{"version-1", sheetV("1", `<xsl:template match="/"><xsl:value-of select="1"/></xsl:template>`), "1"},
		// XSLT 2.5: błędne wyrażenie, którego nie obliczamy, nie jest błędem; xsltproc odrzuca arkusz
		{"unevaluated-syntax-error", sheetV("2.0", `<xsl:template match="/"><xsl:if test="false()"><xsl:value-of select="1 +"/></xsl:if>ok</xsl:template>`), "ok"},
		{"unevaluated-avt", sheetV("2.0", `<xsl:template match="/"><xsl:if test="false()"><xsl:element name="{1 +}"/></xsl:if>ok</xsl:template>`), "ok"},
		// XSLT 14.1: xsl:extension-element-prefixes na elemencie wynikowym; xsltproc pisze q:x jako element
		{"lre-extension-prefixes", `<xsl:stylesheet version="1.0" ` + xslDecl + ` xmlns:q="urn:q"><xsl:output method="xml" omit-xml-declaration="yes"/>` +
			`<xsl:template match="/"><r xsl:extension-element-prefixes="q"><q:x><xsl:fallback>fb</xsl:fallback></q:x></r></xsl:template></xsl:stylesheet>`, "<r>fb</r>\n"},
		// XSLT 15 i dodatek B: xsl:sort, xsl:when, xsl:otherwise, xsl:param, xsl:with-param nie są instrukcjami;
		// xsltproc daje dla nich true
		{"element-available-non-instructions", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="concat(element-available('xsl:sort'), element-available('xsl:when'), element-available('xsl:otherwise'), element-available('xsl:param'), element-available('xsl:with-param'))"/></xsl:template>`), "falsefalsefalsefalsefalse"},
		// XSLT 12.4: xsl:version to liczba 1.0, więc napis 1; xsltproc daje napis 1.0
		{"system-property-version", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="system-property('xsl:version')"/></xsl:template>`), "1"},
		// QName rozwijany przestrzeniami nazw arkusza (12.4, 15)
		{"system-property-prefix", `<xsl:stylesheet version="1.0" ` + xslDecl + ` xmlns:x="http://www.w3.org/1999/XSL/Transform"><xsl:output method="text"/><xsl:template match="/"><xsl:value-of select="concat(system-property('x:vendor'), '|', system-property('vendor'), '|', function-available('x:key'))"/></xsl:template></xsl:stylesheet>`, "goxsltgo||false"},
		// XSLT 14.2: funkcja rozszerzenia, której nie ma, nie jest błędem, dopóki jej nie wywołamy
		{"extension-function-guarded", sheetV("1.0", `<xsl:template match="/"><xsl:if test="function-available('q:f')"><xsl:value-of select="q:f()"/></xsl:if>ok</xsl:template>`), "ok"},
		// XSLT 7.1.1: xsl:exclude-result-prefixes na korzeniu arkusza uproszczonego; xsltproc go pomija
		{"simplified-exclude", `<out xsl:version="1.0" ` + xslDecl + ` xmlns:q="urn:q" xsl:exclude-result-prefixes="q"><xsl:value-of select="1"/></out>`, "<?xml version=\"1.0\"?>\n<out>1</out>\n"},
		{"unparsed-entity-uri-available", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="function-available('unparsed-entity-uri')"/></xsl:template>`), "true"},
		// tryb zgodności w przód dziedziczy element wynikowy z xsl:version
		{"lre-version", sheetV("1.0", `<xsl:template match="/"><r xsl:version="2.0"><xsl:future><xsl:fallback>fb</xsl:fallback></xsl:future></r></xsl:template>`), "fb"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := run(t, c.sheet, `<a/>`, Options{})
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

// TestForwardsErrors: błędy przy kompilacji i przy wykonaniu.
// REQ: XSL-018, XSL-019, XSL-020
func TestForwardsErrors(t *testing.T) {
	cases := []struct{ name, sheet, code string }{
		// XSLT 2.5, 15: nieznany element XSLT bez xsl:fallback jest błędem, gdy go wykonujemy; xsltproc
		// wypisuje komunikat i pomija element (ADR 0003)
		{"forwards-no-fallback", sheetV("2.0", `<xsl:template match="/"><xsl:future/></xsl:template>`), CodeUnsupported},
		{"extension-no-fallback", `<xsl:stylesheet version="1.0" ` + xslDecl + ` xmlns:q="urn:q" extension-element-prefixes="q"><xsl:template match="/"><q:x/></xsl:template></xsl:stylesheet>`, CodeUnsupported},
		{"forwards-evaluated-syntax-error", sheetV("2.0", `<xsl:template match="/"><xsl:value-of select="1 +"/></xsl:template>`), CodeXPathSyntax},
		{"extension-function-called", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="q:f()"/></xsl:template>`), CodeXPathUnknownFunction},
		{"function-available-unbound", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="function-available('zz:f')"/></xsl:template>`), CodeXPathUnknownPrefix},
		{"element-available-unbound", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="element-available('zz:f')"/></xsl:template>`), CodeXPathUnknownPrefix},
		{"system-property-unbound", sheetV("1.0", `<xsl:template match="/"><xsl:value-of select="system-property('zz:f')"/></xsl:template>`), CodeXPathUnknownPrefix},
		// w trybie 1.0 nieznany element XSLT jest błędem przy kompilacji, także z xsl:fallback (ADR 0003)
		{"v1-unknown-instruction", sheetV("1.0", `<xsl:template match="/"><xsl:future><xsl:fallback>fb</xsl:fallback></xsl:future></xsl:template>`), CodeStylesheet},
		{"v1-unknown-top-level", sheetV("1.0", `<xsl:future/>`), CodeStylesheet},
		{"v1-unknown-function", sheetV("1.0", `<xsl:template match="/"><xsl:if test="false()"><xsl:value-of select="matches('a', 'a')"/></xsl:if></xsl:template>`), CodeXPathUnknownFunction},
		{"v1-output-attribute", sheetV("1.0", `<xsl:output future="1"/>`), CodeStylesheet},
		// XSLT 14.1: prefiks bez wiązania w extension-element-prefixes
		{"extension-prefix-unbound", `<xsl:stylesheet version="1.0" ` + xslDecl + ` extension-element-prefixes="zz"><xsl:template match="/"><r/></xsl:template></xsl:stylesheet>`, CodeStylesheet},
		{"extension-default-unbound", `<xsl:stylesheet version="1.0" ` + xslDecl + ` extension-element-prefixes="#default"><xsl:template match="/"><r/></xsl:template></xsl:stylesheet>`, CodeStylesheet},
		// XSLT 2.3: element wynikowy bez xsl:version nie jest arkuszem
		{"lre-without-version", `<out version="1.0" ` + xslDecl + `><xsl:value-of select="1"/></out>`, CodeStylesheet},
		// arkusz uproszczony nie może mieć elementów najwyższego poziomu
		{"simplified-template", `<out xsl:version="1.0" ` + xslDecl + `><xsl:template match="/"/></out>`, CodeStylesheet},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := run(t, c.sheet, `<a/>`, Options{})
			var e *Error
			if !errors.As(err, &e) || e.Code != c.code {
				t.Fatalf("got %v, want %s", err, c.code)
			}
			if e.Line == 0 {
				t.Errorf("error without a line: %v", err)
			}
		})
	}
}

// TestPatternVariables: zmienna we wzorcu xsl:template (5.3) i we wzorcu albo wyrażeniu use xsl:key (12.2)
// to błąd przy kompilacji, także gdy reguła się nie wykonuje; $ w literale napisowym nie jest zmienną.
// REQ: XSL-022
func TestPatternVariables(t *testing.T) {
	bad := []string{
		`<xsl:variable name="v" select="1"/><xsl:template match="a[$v]"/>`,
		`<xsl:variable name="v" select="1"/><xsl:template match="a[. = 'x' or $v]"/>`,
		`<xsl:variable name="v" select="1"/><xsl:key name="k" match="a[$v]" use="."/>`,
		`<xsl:variable name="v" select="1"/><xsl:key name="k" match="a" use="$v"/>`,
	}
	for _, body := range bad {
		_, err := Compile([]byte(sheetV("1.0", body)), Options{})
		checkCode(t, err, CodeStylesheet)
	}
	ok := sheetV("1.0", `<xsl:template match="a[. = '$v' or . = &quot;$w&quot;]">x</xsl:template><xsl:template match="/"><xsl:apply-templates/></xsl:template>`)
	out, err := run(t, ok, `<a>$v</a>`, Options{})
	if err != nil || out != "x" {
		t.Errorf("$ in a literal: got %q, %v; want x", out, err)
	}
}

// TestPatternCurrent: current() we wzorcu xsl:template, xsl:key i xsl:number to błąd przy kompilacji (12.4),
// także w trybie zgodności w przód; w wyrażeniach (np. use klucza, predykat select) jest dozwolone.
// REQ: XSL-023
func TestPatternCurrent(t *testing.T) {
	bad := []struct{ version, body string }{
		{"1.0", `<xsl:template match="a[current()]"/>`},
		{"1.0", `<xsl:template match="a[@x = current ()/@x]"/>`},
		{"2.0", `<xsl:template match="a[current()]"/>`},
		{"1.0", `<xsl:key name="k" match="a[current()]" use="."/>`},
		{"1.0", `<xsl:template match="/"><xsl:number count="a[current()]"/></xsl:template>`},
		{"1.0", `<xsl:template match="/"><xsl:number from="a[. = current()]"/></xsl:template>`},
	}
	for _, c := range bad {
		_, err := Compile([]byte(sheetV(c.version, c.body)), Options{})
		checkCode(t, err, CodeStylesheet)
	}
	ok := sheetV("1.0", `<xsl:key name="k" match="a" use="current()/@x"/>`+
		`<xsl:template match="a[. = 'current()']">l</xsl:template>`+
		`<xsl:template match="/"><xsl:value-of select="count(key('k', 'v'))"/><xsl:apply-templates select="r/a[@x = current()/r/a/@x]"/></xsl:template>`)
	out, err := run(t, ok, `<r><a x="v">current()</a></r>`, Options{})
	if err != nil || out != "1l" {
		t.Errorf("current() outside patterns: got %q, %v; want 1l", out, err)
	}
}
