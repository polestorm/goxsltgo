package serialize

import (
	"bytes"
	"os/exec"
	"testing"
	"unicode/utf8"
)

// TestCharsetTables porównuje tablice kodowań jednobajtowych z iconv (czarna skrzynka), gdy jest w systemie.
func TestCharsetTables(t *testing.T) {
	if _, err := exec.LookPath("iconv"); err != nil {
		t.Skip("iconv not found")
	}
	for name, tab := range map[string]*[128]rune{"ISO-8859-2": &latin2High, "WINDOWS-1250": &cp1250High} {
		for i, want := range tab {
			cmd := exec.Command("iconv", "-f", name, "-t", "UTF-8")
			cmd.Stdin = bytes.NewReader([]byte{byte(0x80 + i)})
			out, err := cmd.Output()
			var got rune
			if err == nil && len(out) > 0 {
				got, _ = utf8.DecodeRune(out)
			}
			if got != want {
				t.Errorf("%s byte %#x: table %U, iconv %U", name, 0x80+i, want, got)
			}
		}
	}
}
