package serialize

import (
	"bufio"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Encoding to kodowanie wyniku: UTF-8 (nil w writer), UTF-16 albo kodowanie jednobajtowe.
type Encoding struct {
	utf16 bool
	max   rune          // kodowanie jednobajtowe: znaki do max przechodzą wprost (0x7F dla ASCII, 0xFF dla Latin-1)
	high  *[128]rune    // znaki bajtów 0x80–0xFF, gdy kodowanie nie jest Latin-1
	rev   map[rune]byte // odwrotność high
}

var (
	encUTF16  = &Encoding{utf16: true}
	encASCII  = &Encoding{max: 0x7F}
	encLatin1 = &Encoding{max: 0xFF}
	encLatin2 = withHigh(&latin2High)
	enc1250   = withHigh(&cp1250High)
)

func withHigh(t *[128]rune) *Encoding {
	e := &Encoding{max: 0x7F, high: t, rev: map[rune]byte{}}
	for i, r := range t {
		if r != 0 {
			e.rev[r] = byte(0x80 + i)
		}
	}
	return e
}

// encodings: nazwy IANA i ich częste aliasy, bez rozróżniania wielkości liter.
var encodings = map[string]*Encoding{
	"utf-8": nil, "utf8": nil,
	"utf-16": encUTF16, "utf16": encUTF16,
	"us-ascii": encASCII, "ascii": encASCII, "ansi_x3.4-1968": encASCII, "iso646-us": encASCII, "us": encASCII,
	"iso-8859-1": encLatin1, "iso_8859-1": encLatin1, "latin1": encLatin1, "l1": encLatin1, "iso-ir-100": encLatin1,
	"cp819": encLatin1, "ibm819": encLatin1, "csisolatin1": encLatin1,
	"iso-8859-2": encLatin2, "iso_8859-2": encLatin2, "latin2": encLatin2, "l2": encLatin2, "iso-ir-101": encLatin2,
	"csisolatin2":  encLatin2,
	"windows-1250": enc1250, "cp1250": enc1250,
}

// LookupEncoding zwraca kodowanie o nazwie IANA (albo aliasie); ok=false, gdy go nie obsługujemy. UTF-8 to nil.
func LookupEncoding(name string) (e *Encoding, ok bool) {
	e, ok = encodings[strings.ToLower(name)]
	return e, ok
}

// can mówi, czy znak ma zapis w kodowaniu.
func (e *Encoding) can(r rune) bool {
	switch {
	case e == nil || e.utf16:
		return true
	case r <= e.max:
		return true
	case e.rev != nil:
		_, ok := e.rev[r]
		return ok
	}
	return false
}

// CharError: znak, którego kodowanie wyniku nie ma, w miejscu bez odwołań znakowych (16.1, 16.2, 16.3).
type CharError struct {
	Char  rune
	Where string // np. "a comment", "an element name"
}

func (e *CharError) Error() string {
	return "character " + strconv.QuoteRune(e.Char) + " (U+" + strings.ToUpper(strconv.FormatInt(int64(e.Char), 16)) +
		") cannot be written in the output encoding in " + e.Where
}

// writer zapisuje wynik w kodowaniu. Napisy przychodzą w UTF-8; znak spoza kodowania w miejscu ref (tekst,
// wartość atrybutu) idzie jako odwołanie znakowe, w innych miejscach to błąd (pierwszy zostaje w err).
type writer struct {
	b     *bufio.Writer
	enc   *Encoding
	ref   bool   // znak spoza kodowania jako &#N;
	where string // gdzie jesteśmy, do komunikatu błędu, gdy ref=false
	err   error
}

// put zapisuje napis w bieżącym trybie.
func (w *writer) put(s string) {
	if w.enc == nil {
		w.b.WriteString(s)
		return
	}
	for _, r := range s {
		w.rune(r)
	}
}

// putByte zapisuje znak ASCII.
func (w *writer) putByte(c byte) {
	if w.enc == nil {
		w.b.WriteByte(c)
		return
	}
	w.rune(rune(c))
}

func (w *writer) rune(r rune) {
	e := w.enc
	switch {
	case e.utf16:
		if r >= 0x10000 {
			r -= 0x10000
			w.u16(0xD800 + (r>>10)&0x3FF)
			w.u16(0xDC00 + r&0x3FF)
			return
		}
		w.u16(r)
	case r <= e.max:
		w.b.WriteByte(byte(r))
	default:
		if c, ok := e.rev[r]; ok {
			w.b.WriteByte(c)
			return
		}
		if w.ref {
			w.b.WriteString("&#" + strconv.Itoa(int(r)) + ";")
			return
		}
		if w.err == nil {
			w.err = &CharError{Char: r, Where: w.where}
		}
	}
}

func (w *writer) u16(r rune) { w.b.WriteByte(byte(r)); w.b.WriteByte(byte(r >> 8)) }

// text zapisuje napis jako tekst albo wartość atrybutu: znaki spoza kodowania jako odwołania znakowe.
func (w *writer) text(s string) {
	if w.enc == nil {
		w.b.WriteString(s)
		return
	}
	old := w.ref
	w.ref = true
	w.put(s)
	w.ref = old
}

// strict zapisuje napis w miejscu bez odwołań znakowych (nazwy, komentarze, instrukcje przetwarzania).
func (w *writer) strict(s, where string) {
	if w.enc == nil {
		w.b.WriteString(s)
		return
	}
	old := w.where
	w.where = where
	w.put(s)
	w.where = old
}

// cdata zapisuje sekcję CDATA (16.1): "]]>" rozdzielone między dwie sekcje, a znak spoza kodowania zamyka
// sekcję, idzie jako odwołanie znakowe i otwiera nową.
func (w *writer) cdata(s string) {
	s = strings.ReplaceAll(s, "]]>", "]]]]><![CDATA[>")
	open := false
	for len(s) > 0 {
		r, n := utf8.DecodeRuneInString(s)
		if !w.enc.can(r) {
			if open {
				w.put("]]>")
				open = false
			}
			w.text(string(r))
		} else {
			if !open {
				w.put("<![CDATA[")
				open = true
			}
			if w.enc == nil {
				w.b.WriteString(s[:n])
			} else {
				w.rune(r)
			}
		}
		s = s[n:]
	}
	if open {
		w.put("]]>")
	}
}
