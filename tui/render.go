package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const maxNoticeLines = 3

var (
	titleStyle     = lipgloss.NewStyle().Bold(true)
	errorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Red)
	statusBarStyle = lipgloss.NewStyle().Reverse(true)
)

func (m Model) View() tea.View {
	if m.isTooSmall() {
		return fullScreen(lipgloss.NewStyle().MaxWidth(m.width).Render("terminal too small"))
	}

	bodyHeight := m.bodyHeight()
	content, cursor := m.body(m.width, bodyHeight)
	body := lipgloss.NewStyle().
		Width(m.width).MaxWidth(m.width).
		Height(bodyHeight).MaxHeight(bodyHeight).
		Render(content)

	footer, footerCursor := m.footer()
	if footerCursor != nil {
		footerCursor.Position.Y += bodyHeight
		cursor = footerCursor
	}
	view := fullScreen(body + "\n" + footer + "\n" + m.statusBar())
	view.Cursor = cursor
	return view
}

func fullScreen(content string) tea.View {
	view := tea.NewView(content)
	view.AltScreen = true
	return view
}

func (m Model) body(width, height int) (string, *tea.Cursor) {
	if o, ok := m.overlay.(bodyOverlay); ok {
		return o.view(width, height)
	}
	switch m.view {
	case viewWatch:
		return m.watchBody(width, height), nil
	default:
		return m.inspectBody(width, height), nil
	}
}

// bodyHeight is the number of rows above the footer and the status bar.
func (m Model) bodyHeight() int {
	const statusBarHeight = 1

	footer, _ := m.footer()
	return max(1, m.height-lipgloss.Height(footer)-statusBarHeight)
}

// footer holds the notice and the open overlay's input. It takes one row when
// both are absent, so that a single one appearing does not move the body.
func (m Model) footer() (string, *tea.Cursor) {
	noticeLines := m.renderNotice()
	if m.overlay == nil {
		return noticeLines, nil
	}

	input, cursor := m.overlay.footer(m.width)
	if noticeLines == "" {
		return input, cursor
	}
	if input == "" {
		return noticeLines, cursor
	}
	if cursor != nil {
		cursor.Position.Y += lipgloss.Height(noticeLines)
	}
	return noticeLines + "\n" + input, cursor
}

func (m Model) renderNotice() string {
	if m.notice.text == "" {
		return ""
	}
	style := lipgloss.NewStyle()
	if m.notice.isError {
		style = errorStyle
	}
	return style.Width(m.width).MaxHeight(maxNoticeLines).Render(m.notice.text)
}

func (m Model) statusBar() string {
	mode := "NORMAL"
	if m.overlay != nil {
		mode = m.overlay.modeName()
	}
	serverState := "○ stopped"
	if port, running := m.server.Port(); running {
		serverState = fmt.Sprintf("● :%d", port)
	}
	count := fmt.Sprintf("%d/%d", len(m.store.ListRequests()), m.store.Cap())

	text := widestFitting(m.width,
		strings.Join([]string{mode, serverState, count + " requests", "? help"}, "   "),
		strings.Join([]string{mode, serverState, count + " requests", "? help"}, " "),
		strings.Join([]string{mode, serverState, count, "? help"}, " "),
	)
	return statusBarStyle.Width(m.width).MaxHeight(1).Render(text)
}

// widestFitting returns the first of candidates, ordered from widest to
// narrowest, that fits in width, or the last one if none does.
func widestFitting(width int, candidates ...string) string {
	for _, candidate := range candidates {
		if lipgloss.Width(candidate) <= width {
			return candidate
		}
	}
	return candidates[len(candidates)-1]
}
