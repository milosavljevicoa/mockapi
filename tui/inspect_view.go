package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"mockapi/store"
)

const (
	minThreePaneWidth = 100
	maxLeftPaneWidth  = 56 // fits the longest Slug
	longestCommonVerb = len("OPTIONS")

	marker, noMarker = "> ", "  " // what a list row starts with
)

// paneSize is the space inside a pane's borders.
type paneSize struct{ width, height int }

// textWidth leaves one blank column next to each border.
func (s paneSize) textWidth() int { return s.width - 2 }

// labelWidth is the width of a list row without its marker.
func (s paneSize) labelWidth() int { return s.textWidth() - len(marker) }

type inspectLayout struct {
	isThreePane bool
	paneSizes   [paneCount]paneSize
}

func newInspectLayout(width, height int) inspectLayout {
	layout := inspectLayout{isThreePane: width >= minThreePaneWidth}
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
	layout.paneSizes[paneEndpoints] = paneSize{left, listsHeight - channelsHeight}
	layout.paneSizes[paneHistory] = paneSize{width - left - 3, contentHeight}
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
	channelsSize, endpointsSize := layout.paneSizes[paneChannels], layout.paneSizes[paneEndpoints]
	historySize := layout.paneSizes[paneHistory]

	left := []string{m.titleRule(paneChannels, channelsSize)}
	left = append(left, m.paneRows(paneChannels, channelsSize)...)
	left = append(left, m.titleRule(paneEndpoints, endpointsSize))
	left = append(left, m.paneRows(paneEndpoints, endpointsSize)...)
	left = append(left, m.border(strings.Repeat("─", endpointsSize.width), paneEndpoints))

	right := []string{m.titleRule(paneHistory, historySize)}
	right = append(right, m.paneRows(paneHistory, historySize)...)
	right = append(right, m.border(strings.Repeat("─", historySize.width), paneHistory))

	divider := channelsSize.height + 1
	rows := make([]string, min(len(left), len(right)))
	for i := range rows {
		leftPanes := []pane{paneChannels}
		switch {
		case i == divider:
			leftPanes = []pane{paneChannels, paneEndpoints}
		case i > divider:
			leftPanes = []pane{paneEndpoints}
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
			m.border(middle, append(leftPanes, paneHistory)...) + right[i] +
			m.border(end, paneHistory)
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
	case paneEndpoints:
		title := "2 Endpoints"
		if count := m.newRequestCount(); count > 0 {
			title += fmt.Sprintf(" · %d new", count)
		}
		return title + m.filterLabel(p)
	default:
		return m.historyTitle()
	}
}

func (m *Model) historyTitle() string {
	const title = "3 History"
	history := m.selectedHistory()
	if len(history) == 0 {
		return title
	}
	index := m.selectedIndex(history)
	receivedAt := history[index].ReceivedAt.Local().Format("15:04:05")
	return fmt.Sprintf("%s · %d of %d · %s", title, index+1, len(history), receivedAt)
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
	case paneEndpoints:
		lines = m.endpointLines(size)
	case paneHistory:
		lines = m.historyLines(size)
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
		items[i].label = shorten(c.Slug, size.labelWidth())
	}
	return m.listLines(paneChannels, items, indexOfChannel(channels, m.inspect.selection.endpoint.slug), size)
}

func (m *Model) endpointLines(size paneSize) []string {
	groups := m.visibleEndpoints()
	if len(groups) == 0 {
		return m.noEndpointsHint().lines(size.textWidth())
	}

	counts := m.endpointCounts(groups)
	maxLabelWidth := size.labelWidth() - len(counts[0])
	methodWidth := 0
	for _, g := range groups {
		methodWidth = max(methodWidth, min(len(g.endpoint.method), longestCommonVerb))
	}

	items := make([]listItem, len(groups))
	labelWidth := 0
	for i, g := range groups {
		label := fmt.Sprintf("%-*s %s", methodWidth, sanitizeLine(g.endpoint.method), sanitizeLine(g.endpoint.pathInChannel()))
		items[i] = listItem{label: shorten(label, maxLabelWidth), method: g.endpoint.method, counts: counts[i]}
		labelWidth = max(labelWidth, m.widthMethod.StringWidth(items[i].label))
	}
	for i := range items {
		items[i].label = m.padRight(items[i].label, labelWidth)
	}
	return m.listLines(paneEndpoints, items, indexOfEndpoint(groups, m.inspect.selection.endpoint), size)
}

// endpointCounts returns the number of Requests and of new ones for each
// Endpoint, in columns of the same width.
func (m *Model) endpointCounts(groups []endpointGroup) []string {
	const gap = 3

	totals, news := make([]string, len(groups)), make([]string, len(groups))
	totalWidth, newWidth := 0, 0
	for i, g := range groups {
		totals[i] = strconv.Itoa(len(g.history))
		totalWidth = max(totalWidth, gap+len(totals[i]))
		if count := m.inspect.selection.seen.newCount(g); count > 0 {
			news[i] = fmt.Sprintf("  +%d", count)
			newWidth = max(newWidth, len(news[i]))
		}
	}

	counts := make([]string, len(groups))
	for i := range groups {
		counts[i] = fmt.Sprintf("%*s%*s", totalWidth, totals[i], newWidth, news[i])
	}
	return counts
}

type listItem struct {
	label  string
	method string // what label starts with, if it is an Endpoint
	counts string // shown after label
}

// listLines returns the rows around the selected one, which it marks. Labels and
// counts must fit in size.labelWidth together.
func (m *Model) listLines(p pane, items []listItem, selected int, size paneSize) []string {
	first, end := visibleRange(len(items), selected, size.height)

	var lines []string
	for i := first; i < end; i++ {
		item := items[i]
		switch {
		case i != selected:
			lines = append(lines, noMarker+renderWithMethod(item.label, item.method, lipgloss.NewStyle())+item.counts)
		case p == m.inspect.focus:
			lines = append(lines, focusedRowStyle.Render(m.padRight(marker+item.label+item.counts, size.textWidth())))
		default:
			lines = append(lines, accentStyle.Render(marker)+renderWithMethod(item.label, item.method, titleStyle)+titleStyle.Render(item.counts))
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

func (m *Model) noEndpointsHint() hint {
	slug := m.inspect.selection.endpoint.slug
	if slug == "" {
		return hint{text: "Select a Channel to see its Endpoints."}
	}
	if m.inspect.filters[paneEndpoints] != "" {
		return hint{text: "No Endpoint matches the filter. Press esc in this pane to clear it."}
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

// historyLines returns the rows of the History pane: the Endpoint, which stays
// in place, and the visible part of the scroll below it.
func (m *Model) historyLines(size paneSize) []string {
	page := m.historyPageOf(size)
	if len(page.requests) == 0 {
		return hint{text: "Select an Endpoint to see its History."}.lines(size.textWidth())
	}
	return append(m.historyHeader(size), page.render(m.historyPosition(page))...)
}

func (m *Model) historyPageOf(size paneSize) historyPage {
	width := size.textWidth() - selectionBarWidth
	m.inspect.layouts.prepare(historyLayoutKey{
		width:        width,
		tab:          m.inspect.tab,
		isShowingAll: m.inspect.isShowingAll,
		isRaw:        m.inspect.isRaw,
	})
	history := m.selectedHistory()
	separator := requestSeparator(size.textWidth())
	return historyPage{
		requests: history,
		height:   max(1, size.height-len(m.historyHeader(size))),
		layoutOf: func(index int) requestLayout {
			request := history[index]
			layout := requestLayout{own: m.inspect.layouts.ownLines(request.ID, func() []string {
				return m.requestLines(request, width)
			})}
			if index == 0 && m.showsTab(tabResponse) {
				layout.next = m.nextResponseLines(endpointOf(request), width)
			}
			if index < len(history)-1 {
				layout.separator = separator
			}
			return layout
		},
	}
}

// historyHeader leaves at least one row for the scroll. On a small screen it
// drops the blank row first and then shortens the path.
func (m *Model) historyHeader(size paneSize) []string {
	const (
		maxPathLines  = 3
		minScrollRows = 1
	)
	var tabBar []string
	if !m.inspect.isShowingAll {
		tabBar = []string{m.tabBar()}
	}
	available := size.height - minScrollRows - len(tabBar)

	selected := m.inspect.selection.endpoint
	lines := wrapLinesUpTo(max(1, min(maxPathLines, available)), selected.label(), size.textWidth())
	lines[0] = renderWithMethod(lines[0], selected.method, titleStyle)
	copy(lines[1:], renderEach(titleStyle, lines[1:]))
	hasRoomForBlank := len(lines) < available

	lines = append(lines, tabBar...)
	if hasRoomForBlank {
		lines = append(lines, "")
	}
	return lines[:min(len(lines), max(0, size.height-minScrollRows))]
}

func (m *Model) showsTab(tab detailTab) bool {
	return m.inspect.isShowingAll || m.inspect.tab == tab
}

// requestLines returns everything about a Request that never changes.
func (m *Model) requestLines(request *store.Request, width int) []string {
	receivedAt := request.ReceivedAt.Local().Format("2006-01-02 15:04:05")
	status := statusStyle(request.ServedStatus).Render(strconv.Itoa(request.ServedStatus))
	lines := []string{titleStyle.Render(receivedAt) + "   " + status}
	if m.inspect.isShowingAll {
		return append(lines, m.allTabsLines(request, width)...)
	}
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
		return m.servedResponseLines(request, width)
	default:
		return m.renderBody(request.ContentType, request.Body, width)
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
