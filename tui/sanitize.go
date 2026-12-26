package tui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	tabReplacement = "    "

	// controlPictures is the start of the Unicode block with a visible symbol
	// for each control character from 0x00 to 0x1f.
	controlPictures = '\u2400'
	deletePicture   = '\u2421'
	deleteCharacter = '\x7f'
)

// sanitizeText makes captured text safe to print. Control characters become
// visible symbols, so an escape sequence is shown instead of obeyed. Newlines
// are kept and tabs become spaces.
func sanitizeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")

	var out strings.Builder
	out.Grow(len(s))
	for _, r := range s {
		switch {
		case r == '\n':
			out.WriteRune(r)
		case r == '\t':
			out.WriteString(tabReplacement)
		case r < ' ':
			out.WriteRune(controlPictures + r)
		case r == deleteCharacter:
			out.WriteRune(deletePicture)
		case unicode.IsControl(r) || reordersOrBreaksLines(r):
			out.WriteRune(utf8.RuneError)
		default:
			// Ranging over a string already yields RuneError for invalid UTF-8.
			out.WriteRune(r)
		}
	}
	return out.String()
}

// sanitizeLine is sanitizeText for text that must stay on one line.
func sanitizeLine(s string) string {
	return strings.ReplaceAll(sanitizeText(s), "\n", "␊")
}

// reordersOrBreaksLines reports characters that are not control characters but
// can still make a terminal show text in a different place.
func reordersOrBreaksLines(r rune) bool {
	return unicode.In(r, unicode.Bidi_Control, unicode.Zl, unicode.Zp)
}
