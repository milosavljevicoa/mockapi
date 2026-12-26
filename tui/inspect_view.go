package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"mockapi/store"
)

const (
	minThreePaneWidth = 100
	maxLeftPaneWidth  = 56 // fits the longest Slug
	longestCommonVerb = len("OPTIONS")
)

var (
	focusedBorderStyle = lipgloss.NewStyle().Foreground(lipgloss.Cyan)
	focusedTitleStyle  = titleStyle.Foreground(lipgloss.Cyan).Reverse(true)
	focusedRowStyle    = lipgloss.NewStyle().Reverse(true)
)

// paneSize is the space inside a pane's borders.
type paneSize struct{ width, height int }

// textWidth leaves one blank column next to each border.
func (s paneSize) textWidth() int { return s.width - 2 }

type inspectLayout struct {
	isThreePane bool
	height      int
	paneSizes   [paneCount]paneSize
}

func newInspectLayout(width, height int) inspectLayout {
	layout := inspectLayout{isThreePane: width >= minThreePaneWidth, height: height}
	contentHeight := max(0, height-2)
	if !layout.isThreePane {
		for p := range layout.paneSizes {
			layout.paneSizes[p] = paneSize{width - 2, contentHeight}
		}
		return layout
	}

	left := min(width/3, maxLeftPaneWidth)
	listsHeight := max(0, contentHeight-1)
	channelsHeight := listsHeight / 3
	layout.paneSizes[paneChannels] = paneSize{left, channelsHeight}
	layout.paneSizes[paneRequests] = paneSize{left, listsHeight - channelsHeight}
	layout.paneSizes[paneDetail] = paneSize{width - left - 3, contentHeight}
	return layout
}

func (m *Model) inspectBody(width, height int) string {
	layout := newInspectLayout(width, height)
	if !layout.isThreePane {
		return m.renderFocusedPane(layout)
	}
	return m.renderThreePanes(layout)
}

func (m *Model) renderFocusedPane(layout inspectLayout) string {
	focus := m.inspect.focus
	size := layout.paneSizes[focus]
	side := m.border("│", focus)

	rows := []string{m.border("┌", focus) + m.titleRule(focus, size) + m.border("┐", focus)}
	for _, row := range m.paneRows(focus, size) {
		rows = append(rows, side+row+side)
	}
	rows = append(rows, m.border("└"+strings.Repeat("─", size.width)+"┘", focus))
	return strings.Join(rows, "\n")
}

func (m *Model) renderThreePanes(layout inspectLayout) string {
	channelsSize, requestsSize := layout.paneSizes[paneChannels], layout.paneSizes[paneRequests]
	detailSize := layout.paneSizes[paneDetail]

	left := []string{m.titleRule(paneChannels, channelsSize)}
	left = append(left, m.paneRows(paneChannels, channelsSize)...)
	left = append(left, m.titleRule(paneRequests, requestsSize))
	left = append(left, m.paneRows(paneRequests, requestsSize)...)
	left = append(left, m.border(strings.Repeat("─", requestsSize.width), paneRequests))

	right := []string{m.titleRule(paneDetail, detailSize)}
	right = append(right, m.paneRows(paneDetail, detailSize)...)
	right = append(right, m.border(strings.Repeat("─", detailSize.width), paneDetail))

	divider := channelsSize.height + 1
	rows := make([]string, min(len(left), len(right)))
	for i := range rows {
		leftPanes := []pane{paneChannels}
		switch {
		case i == divider:
			leftPanes = []pane{paneChannels, paneRequests}
		case i > divider:
			leftPanes = []pane{paneRequests}
		}

		outer, middle, end := "│", "│", "│"
		switch i {
		case 0:
			outer, middle, end = "┌", "┬", "┐"
		case divider:
			outer, middle = "├", "┤"
		case len(rows) - 1:
			outer, middle, end = "└", "┴", "┘"
		}
		rows[i] = m.border(outer, leftPanes...) + left[i] +
			m.border(middle, append(leftPanes, paneDetail)...) + right[i] +
			m.border(end, paneDetail)
	}
	return strings.Join(rows, "\n")
}

// border draws a piece of border that belongs to the given panes.
func (m *Model) border(piece string, owners ...pane) string {
	for _, owner := range owners {
		if owner == m.inspect.focus {
			return focusedBorderStyle.Render(piece)
		}
	}
	return piece
}

func (m *Model) titleRule(p pane, size paneSize) string {
	style := titleStyle
	if p == m.inspect.focus {
		style = focusedTitleStyle
	}
	title := style.Render(" " + shorten(m.paneTitle(p), size.textWidth()) + " ")
	return title + m.border(strings.Repeat("─", max(0, size.width-m.widthMethod.StringWidth(title))), p)
}

func (m *Model) paneTitle(p pane) string {
	switch p {
	case paneChannels:
		return "1 Channels" + m.filterLabel(p)
	case paneRequests:
		title := "2 Requests"
		if count := m.newRequestCount(); count > 0 {
			title += fmt.Sprintf(" · %d new", count)
		}
		return title + m.filterLabel(p)
	default:
		return "3 Request"
	}
}

func (m *Model) filterLabel(p pane) string {
	if m.inspect.filters[p] == "" {
		return ""
	}
	return " · /" + sanitizeLine(m.inspect.filters[p])
}

// paneRows returns exactly size.height rows of size.width columns.
func (m *Model) paneRows(p pane, size paneSize) []string {
	var lines []string
	switch p {
	case paneChannels:
		lines = m.channelLines(size)
	case paneRequests:
		lines = m.requestLines(size)
	case paneDetail:
		lines = m.detailLines(size.textWidth())
		offset := min(m.inspect.selection.detailOffset, max(0, len(lines)-size.height))
		lines = lines[offset:]
	}

	rows := make([]string, size.height)
	for i := range rows {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		rows[i] = " " + line + strings.Repeat(" ", max(0, size.width-1-m.widthMethod.StringWidth(line)))
	}
	return rows
}

func (m *Model) channelLines(size paneSize) []string {
	channels := m.visibleChannels()
	if len(channels) == 0 {
		return wrapWords(m.noChannelsHint(), size.textWidth())
	}
	labels := make([]string, len(channels))
	for i, c := range channels {
		labels[i] = c.Slug
	}
	return m.listLines(paneChannels, labels, indexOfChannel(channels, m.inspect.selection.slug), size)
}

func (m *Model) requestLines(size paneSize) []string {
	requests := m.visibleRequests()
	if len(requests) == 0 {
		return wrapWords(m.noRequestsHint(), size.textWidth())
	}

	methodWidth := 0
	for _, r := range requests {
		methodWidth = max(methodWidth, min(len(r.Method), longestCommonVerb))
	}
	labels := make([]string, len(requests))
	for i, r := range requests {
		labels[i] = fmt.Sprintf("%-*s %s", methodWidth, sanitizeLine(r.Method), sanitizeLine(pathInChannel(r)))
	}
	return m.listLines(paneRequests, labels, indexOfRequest(requests, m.inspect.selection.requestID), size)
}

// listLines returns the rows around the selected one, which it marks.
func (m *Model) listLines(p pane, labels []string, selected int, size paneSize) []string {
	first := min(max(selected-size.height/2, 0), max(0, len(labels)-size.height))
	last := min(first+size.height, len(labels))

	var lines []string
	for i := first; i < last; i++ {
		if i != selected {
			lines = append(lines, shorten("  "+labels[i], size.textWidth()))
			continue
		}
		style := titleStyle
		if p == m.inspect.focus {
			style = focusedRowStyle
		}
		lines = append(lines, style.Render(shorten("> "+labels[i], size.textWidth())))
	}
	return lines
}

func (m *Model) noChannelsHint() string {
	if m.inspect.filters[paneChannels] != "" {
		return "No Channel matches the filter. Press esc in this pane to clear it."
	}
	return "No Channels yet. " + m.howToSend("my-channel")
}

func (m *Model) noRequestsHint() string {
	slug := m.inspect.selection.slug
	if slug == "" {
		return "Select a Channel to see its Requests."
	}
	if m.inspect.filters[paneRequests] != "" {
		return "No Request matches the filter. Press esc in this pane to clear it."
	}
	return "No Requests yet. " + m.howToSend(slug)
}

func (m *Model) howToSend(slug string) string {
	port, running := m.server.Port()
	if !running {
		return "Type :start to start the server, then send a Request."
	}
	return fmt.Sprintf("Send one with:\ncurl localhost:%d/%s", port, slug)
}

// detailLines returns all of Detail, of which the pane shows a part.
func (m *Model) detailLines(width int) []string {
	request, ok := m.selectedRequest()
	if !ok {
		return wrapWords("Select a Request to see its details.", width)
	}

	var lines []string
	for _, line := range wrapLines(sanitizeLine(request.Method+" "+request.Path), width) {
		lines = append(lines, titleStyle.Render(line))
	}
	lines = append(lines, request.ReceivedAt.Local().Format("2006-01-02 15:04:05"), "", m.tabBar())
	return append(lines, m.tabLines(request, width)...)
}

func (m *Model) tabBar() string {
	labels := [tabCount]string{"Body", "Headers", "Query", "Response"}
	labels[m.inspect.tab] = titleStyle.Render("[" + labels[m.inspect.tab] + "]")
	return strings.Join(labels[:], "  ")
}

func (m *Model) tabLines(request *store.Request, width int) []string {
	switch m.inspect.tab {
	case tabHeaders:
		return wrapLines(renderValues(request.Headers, ": ", "(no headers)"), width)
	case tabQuery:
		return wrapLines(renderValues(request.Query, " = ", "(no query parameters)"), width)
	case tabResponse:
		return m.responseLines(request, width)
	default:
		key := bodyLinesKey{requestID: request.ID, width: width, isRaw: m.inspect.isRaw}
		return m.inspect.bodyLines.get(key, func() []string {
			return wrapLines(m.renderBody(request.ContentType, request.Body), width)
		})
	}
}

func (m *Model) renderBody(contentType string, body []byte) string {
	if len(body) == 0 {
		return "(empty body)"
	}
	if m.inspect.isRaw {
		return sanitizeText(string(body))
	}
	return formatBody(contentType, body)
}

// bodyLinesCache keeps the last body shown, because formatting a large one on
// every key press would make the application slow. Bodies never change.
type bodyLinesCache struct {
	key   bodyLinesKey
	lines []string
}

type bodyLinesKey struct {
	requestID string
	width     int
	isRaw     bool
}

func (c *bodyLinesCache) get(key bodyLinesKey, format func() []string) []string {
	if c.lines == nil || c.key != key {
		c.key, c.lines = key, format()
	}
	return c.lines
}
