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

	rows := []string{m.border("╭", focus) + m.titleRule(focus, size) + m.border("╮", focus)}
	for _, row := range m.paneRows(focus, size) {
		rows = append(rows, side+row+side)
	}
	rows = append(rows, m.border("╰"+strings.Repeat("─", size.width)+"╯", focus))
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
			outer, middle, end = "╭", "┬", "╮"
		case divider:
			outer, middle = "├", "┤"
		case len(rows) - 1:
			outer, middle, end = "╰", "┴", "╯"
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
			return accentStyle.Render(piece)
		}
	}
	return mutedStyle.Render(piece)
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
		rows[i] = " " + m.padRight(line, size.width-1)
	}
	return rows
}

func (m *Model) channelLines(size paneSize) []string {
	channels := m.visibleChannels()
	if len(channels) == 0 {
		return m.noChannelsHint().lines(size.textWidth())
	}
	items := make([]listItem, len(channels))
	for i, c := range channels {
		items[i].label = c.Slug
	}
	return m.listLines(paneChannels, items, indexOfChannel(channels, m.inspect.selection.slug), size)
}

func (m *Model) requestLines(size paneSize) []string {
	requests := m.visibleRequests()
	if len(requests) == 0 {
		return m.noRequestsHint().lines(size.textWidth())
	}

	methodWidth := 0
	for _, r := range requests {
		methodWidth = max(methodWidth, min(len(r.Method), longestCommonVerb))
	}
	items := make([]listItem, len(requests))
	for i, r := range requests {
		items[i] = listItem{
			label:  fmt.Sprintf("%-*s %s", methodWidth, sanitizeLine(r.Method), sanitizeLine(pathInChannel(r))),
			method: r.Method,
		}
	}
	return m.listLines(paneRequests, items, indexOfRequest(requests, m.inspect.selection.requestID), size)
}

type listItem struct {
	label  string
	method string // what label starts with, if it is a Request
}

// listLines returns the rows around the selected one, which it marks.
func (m *Model) listLines(p pane, items []listItem, selected int, size paneSize) []string {
	const marker, noMarker = "> ", "  "

	first, end := visibleRange(len(items), selected, size.height)

	var lines []string
	for i := first; i < end; i++ {
		label := shorten(items[i].label, size.textWidth()-len(marker))
		switch {
		case i != selected:
			lines = append(lines, noMarker+renderWithMethod(label, items[i].method, lipgloss.NewStyle()))
		case p == m.inspect.focus:
			lines = append(lines, focusedRowStyle.Render(m.padRight(marker+label, size.textWidth())))
		default:
			lines = append(lines, accentStyle.Render(marker)+renderWithMethod(label, items[i].method, titleStyle))
		}
	}
	return lines
}

// visibleRange returns which of count rows to show in height rows, with the
// selected one near the middle.
func visibleRange(count, selected, height int) (first, end int) {
	first = min(max(selected-height/2, 0), max(0, count-height))
	return first, min(first+height, count)
}

func (m *Model) padRight(line string, width int) string {
	return line + strings.Repeat(" ", max(0, width-m.widthMethod.StringWidth(line)))
}

// hint says why there is nothing to show, and what to run about it, if anything.
type hint struct{ text, command string }

func (h hint) lines(width int) []string {
	lines := renderEach(mutedStyle, wrapWords(h.text, width))
	if h.command == "" {
		return lines
	}
	return append(lines, renderEach(accentStyle, wrapWords(h.command, width))...)
}

func (m *Model) noChannelsHint() hint {
	if m.inspect.filters[paneChannels] != "" {
		return hint{text: "No Channel matches the filter. Press esc in this pane to clear it."}
	}
	return m.howToSend("No Channels yet.", "my-channel")
}

func (m *Model) noRequestsHint() hint {
	slug := m.inspect.selection.slug
	if slug == "" {
		return hint{text: "Select a Channel to see its Requests."}
	}
	if m.inspect.filters[paneRequests] != "" {
		return hint{text: "No Request matches the filter. Press esc in this pane to clear it."}
	}
	return m.howToSend("No Requests yet.", slug)
}

func (m *Model) howToSend(reason, slug string) hint {
	port, running := m.server.Port()
	if !running {
		return hint{text: reason + " Type :start to start the server, then send a Request."}
	}
	return hint{
		text:    reason + " Send one with:",
		command: fmt.Sprintf("curl localhost:%d/%s", port, slug),
	}
}

// detailLines returns all of Detail, of which the pane shows a part.
func (m *Model) detailLines(width int) []string {
	request, ok := m.selectedRequest()
	if !ok {
		return hint{text: "Select a Request to see its details."}.lines(width)
	}

	lines := wrapLines(sanitizeLine(request.Method+" "+request.Path), width)
	lines[0] = renderWithMethod(lines[0], request.Method, titleStyle)
	copy(lines[1:], renderEach(titleStyle, lines[1:]))
	receivedAt := request.ReceivedAt.Local().Format("2006-01-02 15:04:05")
	lines = append(lines, mutedStyle.Render(receivedAt), "")
	if m.inspect.isShowingAll {
		return append(lines, m.allTabsLines(request, width)...)
	}
	lines = append(lines, m.tabBar(), "")
	return append(lines, m.tabLines(m.inspect.tab, request, width)...)
}

func (m *Model) allTabsLines(request *store.Request, width int) []string {
	var lines []string
	for t, label := range tabLabels {
		if t > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, focusedTitleStyle.Render("── "+label+" ──"))
		lines = append(lines, m.tabLines(detailTab(t), request, width)...)
	}
	return lines
}

func (m *Model) tabBar() string {
	labels := tabLabels
	for t, label := range labels {
		if detailTab(t) == m.inspect.tab {
			labels[t] = focusedTitleStyle.Render("[" + label + "]")
		} else {
			labels[t] = mutedStyle.Render(label)
		}
	}
	return strings.Join(labels[:], "  ")
}

func (m *Model) tabLines(tab detailTab, request *store.Request, width int) []string {
	switch tab {
	case tabHeaders:
		return valueLines(request.Headers, ": ", "(no headers)", width)
	case tabQuery:
		return valueLines(request.Query, " = ", "(no query parameters)", width)
	case tabResponse:
		return m.responseLines(request, width)
	default:
		key := bodyLinesKey{requestID: request.ID, width: width, isRaw: m.inspect.isRaw}
		return m.inspect.bodyLines.get(key, func() []string {
			return m.renderBody(request.ContentType, request.Body, width)
		})
	}
}

func (m *Model) renderBody(contentType string, body []byte, width int) []string {
	if len(body) == 0 {
		return []string{mutedStyle.Render("(empty body)")}
	}
	if m.inspect.isRaw {
		return wrapLines(sanitizeText(string(body)), width)
	}
	text, isJSON := formatBody(contentType, body)
	lines := wrapLines(text, width)
	if isJSON {
		return highlightJSON(lines)
	}
	return lines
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
