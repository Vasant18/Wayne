// Package visible makes text from a model, a file or a server safe to print on
// a terminal: every character that draws nothing, reorders text or moves the
// cursor is written as an escape.
package visible

import (
	"fmt"
	"strings"
	"unicode"
)

// Unseen reports whether a reader could miss r: controls, format and direction
// characters, separators other than the plain space, private-use and unassigned
// code points, variation selectors and fillers.
func Unseen(r rune) bool {
	// the last two are printable but draw nothing: braille blank, null notehead
	return !unicode.IsPrint(r) || r == 0x2800 || r == 0x1d159 ||
		unicode.In(r, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point)
}

// Line escapes s for one terminal row. A tab becomes four spaces.
func Line(s string) string { return escape(s, false) }

// Text is Line with "\n" kept, for several rows. A "\r" is still escaped, so
// a row cannot overwrite the one before it.
func Text(s string) string { return escape(s, true) }

func escape(s string, keepNewline bool) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\t':
			b.WriteString("    ")
		case r == '\n' && keepNewline:
			b.WriteByte('\n')
		case !Unseen(r):
			b.WriteRune(r)
		case r > 0xffff:
			fmt.Fprintf(&b, "\\u{%x}", r)
		default:
			fmt.Fprintf(&b, "\\u%04x", r)
		}
	}
	return b.String()
}
