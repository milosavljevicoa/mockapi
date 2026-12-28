package tui

import (
	"maps"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// wrapLines breaks sanitised text into lines of at most width columns.
func wrapLines(text string, width int) []string {
	return strings.Split(widestMethod.Hardwrap(simplifyEmoji(text), width, true), "\n")
}

// wrapWords is wrapLines for prose: it breaks between words where it can.
func wrapWords(text string, width int) []string {
	return strings.Split(widestMethod.Wrap(text, width, ""), "\n")
}

// shorten cuts one sanitised line to at most width columns.
func shorten(line string, width int) string {
	line = simplifyEmoji(line)
	if widestMethod.StringWidth(line) <= width {
		return line
	}
	return cutWithEllipsis(line, width)
}

func cutWithEllipsis(line string, width int) string {
	const ellipsis = "…"
	// ansi.Method.Truncate ignores its method when it checks whether text fits.
	return wrapLines(line, width-len([]rune(ellipsis)))[0] + ellipsis
}

// wrapLinesUpTo is wrapLines, but shortens text that needs more than maxLines.
func wrapLinesUpTo(maxLines int, text string, width int) []string {
	lines := wrapLines(text, width)
	if len(lines) <= maxLines {
		return lines
	}
	lines = lines[:maxLines]
	lines[maxLines-1] = cutWithEllipsis(lines[maxLines-1], width)
	return lines
}

// widestMethod adds up the widths of single characters. Terminals that measure
// combined characters as one draw the same text at most this wide, so text cut
// with it fits in every terminal. Padding needs the terminal's own method; see
// Model.widthMethod.
const widestMethod = ansi.WcWidth

// simplifyEmoji reduces emoji sequences, such as a person joined with a laptop,
// to their first character. Terminals disagree on how wide those are, so any of
// them could push a pane border out of place.
func simplifyEmoji(s string) string {
	if isASCII(s) {
		return s
	}

	var out strings.Builder
	out.Grow(len(s))
	for len(s) > 0 {
		cluster, width := ansi.FirstGraphemeCluster(s, ansi.GraphemeWidth)
		s = s[len(cluster):]

		widest := widestMethod.StringWidth(cluster)
		if width == widest || width < widest && !isEmojiSequence(cluster) {
			out.WriteString(cluster)
			continue
		}
		out.WriteRune(standaloneRune(cluster))
	}
	return out.String()
}

func isEmojiSequence(cluster string) bool {
	const (
		firstEmojiPlane = '\U0001F000'
		emojiSelector   = "\ufe0f"
	)
	first, _ := utf8.DecodeRuneInString(cluster)
	return first >= firstEmojiPlane || strings.Contains(cluster, emojiSelector)
}

// standaloneRune returns the first character of cluster, or a replacement if it
// is invisible or has no agreed width by itself.
func standaloneRune(cluster string) rune {
	first, _ := utf8.DecodeRuneInString(cluster)
	width := ansi.StringWidth(string(first))
	if width == 0 || width != widestMethod.StringWidth(string(first)) {
		return utf8.RuneError
	}
	return first
}

func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// valueLines lists names in alphabetical order, with a new line for each value.
func valueLines(values map[string][]string, separator, whenEmpty string, width int) []string {
	var lines []string
	for _, name := range slices.Sorted(maps.Keys(values)) {
		label := simplifyEmoji(sanitizeLine(name))
		for _, value := range values[name] {
			wrapped := wrapLines(sanitizeLine(name+separator+value), width)
			if rest, ok := strings.CutPrefix(wrapped[0], label); ok {
				wrapped[0] = accentStyle.Render(label) + rest
			}
			lines = append(lines, wrapped...)
		}
	}
	if len(lines) == 0 {
		return []string{mutedStyle.Render(whenEmpty)}
	}
	return lines
}
