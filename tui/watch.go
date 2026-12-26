package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// watchState is the state of the Watch View.
type watchState struct {
	entries *watchEntryCache
	filter  string

	isPaused bool
	// The fields below are only used while paused. While following, the newest
	// entry is always the selected one.
	position watchPosition
	seen     map[string]bool // IDs of everything held when the view was paused
}

func (m *Model) toggleView() {
	if m.view == viewWatch {
		m.view = viewInspect
		return
	}
	m.view = viewWatch
}

func (m *Model) handleWatchKey(key string) tea.Cmd {
	switch key {
	case "/":
		m.startWatchFilter()
		return nil
	case "esc":
		m.watch.filter = ""
		return nil
	}

	page := m.watchPage()
	if len(page.entries) == 0 {
		return nil
	}
	position := m.watchPosition(page)
	switch key {
	case "j":
		m.watch.position = page.next(position)
	case "k":
		m.pauseWatchAt(page.previous(position))
	case "gg":
		m.pauseWatchAt(page.at(0, 0))
	case "G":
		m.followWatch()
	case "ctrl+d":
		if m.watch.isPaused || page.hasLinesBelow(page.indexOf(position), position.row) {
			m.pauseWatchAt(page.scrollDown(position, max(1, page.height/2)))
		}
	case "ctrl+u":
		m.pauseWatchAt(page.scrollUp(position, max(1, page.height/2)))
	case "enter":
		m.openWatchEntry(page.entries[page.indexOf(position)])
	}
	return nil
}

func (m *Model) pauseWatchAt(position watchPosition) {
	m.watch.position = position
	if m.watch.isPaused {
		return
	}
	m.watch.isPaused = true
	m.watch.seen = make(map[string]bool)
	for _, e := range m.watch.entries.list(m.store) {
		m.watch.seen[e.id] = true
	}
}

func (m *Model) followWatch() {
	m.watch.isPaused = false
	m.watch.seen = nil
}

func (m *Model) openWatchEntry(e *watchEntry) {
	if e.isRejected() {
		m.setNotice("nothing to open: a Rejected Request belongs to no Channel", false)
		return
	}
	m.openRequest(openRequestMsg{slug: e.slug, id: e.id})
}

// startWatchFilter filters while the user types. The position they started from
// comes back whenever the filter shows it.
func (m *Model) startWatchFilter() {
	before := m.watch.position
	m.startFilter(m.watch.filter, func(m *Model, value string) {
		m.watch.filter = value
		m.watch.position = before
	})
}

// syncWatch saves the corrected position after every message. Without this, an
// entry that arrives after the selected one disappeared could take its place.
func (m *Model) syncWatch() {
	if !m.watch.isPaused || m.isTooSmall() {
		return
	}
	page := m.watchPage()
	if len(page.entries) == 0 {
		return
	}
	if m.view == viewWatch {
		m.watch.position = m.watchPosition(page)
		return
	}
	// The other view's prompts change the height, which must not move this one.
	nearest := page.entries[page.indexOf(m.watch.position)]
	m.watch.position.id, m.watch.position.receivedAt = nearest.id, nearest.receivedAt
}

func (m *Model) watchPage() watchPage {
	return m.watchPageOf(m.width, m.bodyHeight())
}

func (m *Model) watchPageOf(width, bodyHeight int) watchPage {
	const titleHeight = 1
	return watchPage{
		entries: filterWatchEntries(m.watch.entries.list(m.store), m.watch.filter),
		layout:  watchLayoutKey{width: width, widthMethod: m.widthMethod},
		height:  max(1, bodyHeight-titleHeight),
	}
}

// watchPosition needs a page with at least one entry.
func (m *Model) watchPosition(page watchPage) watchPosition {
	if !m.watch.isPaused {
		return page.newest()
	}
	return page.at(page.indexOf(m.watch.position), m.watch.position.row)
}

func (m *Model) watchBody(width, height int) string {
	page := m.watchPageOf(width, height)
	lines := []string{titleStyle.Render(shorten(m.watchTitle(page.entries), width))}
	if len(page.entries) == 0 {
		return strings.Join(append(lines, wrapWords(m.emptyWatchHint(), width)...), "\n")
	}
	return strings.Join(append(lines, page.render(m.watchPosition(page))...), "\n")
}

func (m *Model) watchTitle(visible []*watchEntry) string {
	title := "Watch View"
	if m.watch.isPaused {
		title += " · paused"
		if count := m.newWatchEntryCount(visible); count > 0 {
			title += fmt.Sprintf(" · %d new", count)
		}
	}
	if m.watch.filter != "" {
		title += " · /" + sanitizeLine(m.watch.filter)
	}
	return title
}

func (m *Model) newWatchEntryCount(visible []*watchEntry) int {
	count := 0
	for _, e := range visible {
		if !m.watch.seen[e.id] {
			count++
		}
	}
	return count
}

func (m *Model) emptyWatchHint() string {
	if len(m.watch.entries.list(m.store)) > 0 {
		return "No Request matches the filter. Press esc to clear it."
	}
	if _, running := m.server.Port(); !running {
		return "The server is stopped. " + m.howToSend("my-channel")
	}
	return "No Requests yet. " + m.howToSend("my-channel")
}

func (e *watchEntry) styledLines(key watchLayoutKey, isSelected bool) []string {
	bodyStyle := lipgloss.NewStyle().Faint(e.isRejected())
	headerStyle := bodyStyle.Reverse(isSelected)

	layout := e.layoutFor(key)
	lines := make([]string, 0, layout.height())
	for _, line := range layout.header {
		lines = append(lines, headerStyle.Render(line))
	}
	for _, line := range layout.body {
		lines = append(lines, bodyStyle.Render(line))
	}
	return lines
}
