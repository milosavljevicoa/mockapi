package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// Only the terminal's own 16 colours are used, so that the application follows
// the user's theme. Bright ones are avoided, because some themes use those for
// greys, and muted text is faint instead of grey for the same reason.
const (
	accentColor  = lipgloss.Cyan
	warningColor = lipgloss.Yellow
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true)
	accentStyle  = lipgloss.NewStyle().Foreground(accentColor)
	mutedStyle   = lipgloss.NewStyle().Faint(true)
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Red)
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Green)
	warningStyle = lipgloss.NewStyle().Foreground(warningColor)

	focusedTitleStyle = titleStyle.Foreground(accentColor)
	focusedRowStyle   = focusedTitleStyle.Reverse(true)

	normalModeStyle = titleStyle.Foreground(accentColor).Reverse(true)
	inputModeStyle  = titleStyle.Foreground(warningColor).Reverse(true)
)

var methodStyles = map[string]lipgloss.Style{
	"GET":    lipgloss.NewStyle().Foreground(lipgloss.Green),
	"POST":   lipgloss.NewStyle().Foreground(lipgloss.Yellow),
	"PUT":    lipgloss.NewStyle().Foreground(lipgloss.Blue),
	"PATCH":  lipgloss.NewStyle().Foreground(lipgloss.Magenta),
	"DELETE": lipgloss.NewStyle().Foreground(lipgloss.Red),
}

var textInputStyles = textinput.Styles{
	Focused: textinput.StyleState{Prompt: focusedTitleStyle},
	Blurred: textinput.StyleState{Prompt: mutedStyle},
	Cursor:  textinput.CursorStyle{Blink: true},
}

// renderWithMethod renders a line in the base style, with the method that it
// starts with in that method's own colour.
func renderWithMethod(line, method string, base lipgloss.Style) string {
	methodStyle, isKnown := methodStyles[method]
	rest, startsWithMethod := strings.CutPrefix(line, method)
	if !isKnown || !startsWithMethod {
		return base.Render(line)
	}
	return methodStyle.Inherit(base).Render(method) + base.Render(rest)
}

const selectionBarWidth = 2

// selectionBar starts each line of a Request that is shown in a scroll.
func selectionBar(isSelected bool) string {
	if isSelected {
		return accentStyle.Render("▌") + " "
	}
	return strings.Repeat(" ", selectionBarWidth)
}

func statusStyle(status int) lipgloss.Style {
	switch {
	case status >= 500:
		return errorStyle
	case status >= 400:
		return warningStyle
	case status >= 300:
		return accentStyle
	default:
		return successStyle
	}
}

func renderEach(style lipgloss.Style, lines []string) []string {
	rendered := make([]string, len(lines))
	for i, line := range lines {
		rendered[i] = style.Render(line)
	}
	return rendered
}
