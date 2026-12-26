package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// tokenStyle is the escape sequence that starts a style. A large body has
// hundreds of thousands of tokens, and lipgloss builds the sequence for each.
type tokenStyle string

func newTokenStyle(style lipgloss.Style) tokenStyle {
	const placeholder = "x"
	sequence, _, _ := strings.Cut(style.Render(placeholder), placeholder)
	return tokenStyle(sequence)
}

func (s tokenStyle) render(token string) string {
	if s == plainTokenStyle {
		return token
	}
	return string(s) + token + ansi.ResetStyle
}

const plainTokenStyle tokenStyle = ""

var (
	jsonKeyStyle         = newTokenStyle(accentStyle)
	jsonStringStyle      = newTokenStyle(lipgloss.NewStyle().Foreground(lipgloss.Green))
	jsonNumberStyle      = newTokenStyle(lipgloss.NewStyle().Foreground(lipgloss.Yellow))
	jsonKeywordStyle     = newTokenStyle(lipgloss.NewStyle().Foreground(lipgloss.Magenta))
	jsonPunctuationStyle = newTokenStyle(mutedStyle)
)

const (
	jsonPunctuation = "{}[]:,"
	jsonDelimiters  = jsonPunctuation + ` "`
)

// highlightJSON colours valid JSON that is already sanitised and wrapped.
func highlightJSON(lines []string) []string {
	var highlighter jsonHighlighter
	highlighted := make([]string, len(lines))
	for i, line := range lines {
		highlighted[i] = highlighter.highlight(line)
	}
	return highlighted
}

// jsonHighlighter remembers where the previous line ended, because wrapping can
// break a line inside a string.
type jsonHighlighter struct {
	openBrackets []byte
	isKeyNext    bool
	stringStyle  tokenStyle
	isInString   bool
	isEscaped    bool
}

func (h *jsonHighlighter) highlight(line string) string {
	var out strings.Builder
	for len(line) > 0 {
		length, style := h.nextToken(line)
		out.WriteString(style.render(line[:length]))
		line = line[length:]
	}
	return out.String()
}

// nextToken returns the length and style of the token at the start of line,
// which must not be empty.
func (h *jsonHighlighter) nextToken(line string) (int, tokenStyle) {
	first := line[0]
	switch {
	case h.isInString:
		return h.readString(line), h.stringStyle
	case first == '"':
		h.isInString = true
		h.stringStyle = jsonStringStyle
		if h.isKeyNext {
			h.stringStyle = jsonKeyStyle
		}
		return 1 + h.readString(line[1:]), h.stringStyle
	case first == ' ':
		return len(line) - len(strings.TrimLeft(line, " ")), plainTokenStyle
	case strings.IndexByte(jsonPunctuation, first) >= 0:
		return h.readPunctuation(line), jsonPunctuationStyle
	}

	length := strings.IndexAny(line, jsonDelimiters)
	if length < 0 {
		length = len(line)
	}
	if first == '-' || first >= '0' && first <= '9' {
		return length, jsonNumberStyle
	}
	return length, jsonKeywordStyle
}

// readString returns the length of a string's remainder, with its closing quote
// if that is on this line.
func (h *jsonHighlighter) readString(line string) int {
	for i := range len(line) {
		switch {
		case h.isEscaped:
			h.isEscaped = false
		case line[i] == '\\':
			h.isEscaped = true
		case line[i] == '"':
			h.isInString = false
			return i + 1
		}
	}
	return len(line)
}

func (h *jsonHighlighter) readPunctuation(line string) int {
	for i := range len(line) {
		switch c := line[i]; c {
		case '{', '[':
			h.openBrackets = append(h.openBrackets, c)
			h.isKeyNext = c == '{'
		case '}', ']':
			h.openBrackets = h.openBrackets[:len(h.openBrackets)-1]
		case ',':
			h.isKeyNext = h.openBrackets[len(h.openBrackets)-1] == '{'
		case ':':
			h.isKeyNext = false
		default:
			return i
		}
	}
	return len(line)
}
