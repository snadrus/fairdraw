package pdfio

import (
	"fmt"
	"strings"
)

// pdfLiteral encodes s as a PDF literal string using WinAnsi bytes and octal
// escapes for anything outside printable ASCII.
func pdfLiteral(s string) string {
	var b strings.Builder
	b.WriteByte('(')
	for _, r := range s {
		c, ok := encodeWinAnsi(r)
		if !ok {
			c = '?'
		}
		switch c {
		case '\\', '(', ')':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		default:
			if c < 32 || c > 126 {
				fmt.Fprintf(&b, `\%03o`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}
	b.WriteByte(')')
	return b.String()
}

func decodeWinAnsi(raw []byte) string {
	runes := make([]rune, len(raw))
	for i, c := range raw {
		runes[i] = decodeWinAnsiByte(c)
	}
	return string(runes)
}

// Bytes 0x80–0x9F differ between Latin-1 and PDF WinAnsi.
var winAnsiExtra = map[byte]rune{
	0x80: '\u20AC', 0x82: '\u201A', 0x83: '\u0192', 0x84: '\u201E',
	0x85: '\u2026', 0x86: '\u2020', 0x87: '\u2021', 0x88: '\u02C6',
	0x89: '\u2030', 0x8A: '\u0160', 0x8B: '\u2039', 0x8C: '\u0152',
	0x8E: '\u017D', 0x91: '\u2018', 0x92: '\u2019', 0x93: '\u201C',
	0x94: '\u201D', 0x95: '\u2022', 0x96: '\u2013', 0x97: '\u2014',
	0x98: '\u02DC', 0x99: '\u2122', 0x9A: '\u0161', 0x9B: '\u203A',
	0x9C: '\u0153', 0x9E: '\u017E', 0x9F: '\u0178',
}

func encodeWinAnsi(r rune) (byte, bool) {
	if r < 0x80 || (r >= 0xA0 && r <= 0xFF) {
		return byte(r), true
	}
	for b, u := range winAnsiExtra {
		if u == r {
			return b, true
		}
	}
	return 0, false
}

func decodeWinAnsiByte(c byte) rune {
	if u, ok := winAnsiExtra[c]; ok {
		return u
	}
	return rune(c)
}
