package main

import "testing"

func TestNormalize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"<a>\n  <b>x</b>\n</a>", "<a><b>x</b></a>"},
		{"<td>1.\t\n  tak</td>", "<td>1. tak</td>"},
		{"<p> tekst </p>", "<p> tekst </p>"},
		{"<title>\n\t\t  e-FAKTURA KSeF\n   \t</title>", "<title> e-FAKTURA KSeF </title>"},
		// Known limit of layer 3: a meaningful space between inline elements is dropped as well.
		// Layer 1 (result tree, byte for byte) catches such differences.
		{"<b>FA</b> <span>(3)</span>", "<b>FA</b><span>(3)</span>"},
		{"", ""},
		{"  ", " "},
	}
	for _, tt := range tests {
		if got := string(Normalize([]byte(tt.in))); got != tt.want {
			t.Errorf("Normalize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
