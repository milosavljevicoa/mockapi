package tui

import (
	"math"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

type pane int

const (
	paneChannels pane = iota
	paneRequests
	paneDetail
	paneCount
)

type detailTab int

const (
	tabHeaders detailTab = iota
	tabQuery
	tabBody
	tabResponse
	tabCount
)

var tabLabels = [tabCount]string{"Headers", "Query", "Body", "Response"}

// toTheEnd moves past the end of any list, where movement stops.
const toTheEnd = math.MaxInt32

// inspectState is the state of the Inspect View.
type inspectState struct {
	focus        pane
	filters      [paneCount]string // Detail has no filter
	selection    inspectSelection
	tab          detailTab
	isShowingAll bool // Detail shows the contents of every tab
	isRaw        bool
	bodyLines    *bodyLinesCache
}

// inspectSelection holds names instead of row numbers, because rows move when
// Requests arrive. Empty strings mean that nothing is selected.
type inspectSelection struct {
	slug         string
	requestID    string
	lastSeenID   string // Requests newer than this one count as new
	detailOffset int
}

// openRequest shows one Request in the Inspect View.
func (m *Model) openRequest(slug, id string) {
	request, ok := m.store.GetRequest(slug, id)
	if !ok {
		m.showError("that Request no longer exists")
		return
	}

	m.view = viewInspect
	m.inspect.focus = paneDetail
	if !m.matchesRequestFilter(request) {
		m.inspect.filters[paneRequests] = ""
	}
	m.revealChannel(slug)
	requests := m.visibleRequests()
	if index := indexOfRequest(requests, id); index >= 0 {
		m.selectRequest(requests, index)
	}
}

func (m *Model) handleInspectKey(key string) tea.Cmd {
	switch key {
	case "1":
		m.inspect.focus = paneChannels
	case "2":
		m.inspect.focus = paneRequests
	case "3":
		m.inspect.focus = paneDetail
	case "enter":
		m.inspect.focus = min(m.inspect.focus+1, paneDetail)
	case "j":
		m.moveInFocusedPane(1)
	case "k":
		m.moveInFocusedPane(-1)
	case "gg":
		m.moveInFocusedPane(-toTheEnd)
	case "G":
		m.moveInFocusedPane(toTheEnd)
	case "ctrl+d":
		m.moveInFocusedPane(m.halfPage())
	case "ctrl+u":
		m.moveInFocusedPane(-m.halfPage())
	case "[":
		m.showTab(max(m.inspect.tab-1, 0))
	case "]":
		m.showTab(min(m.inspect.tab+1, tabCount-1))
	case "a":
		m.inspect.isShowingAll = !m.inspect.isShowingAll
		m.inspect.selection.detailOffset = 0
	case "r":
		m.inspect.isRaw = !m.inspect.isRaw
		m.inspect.selection.detailOffset = 0
	case "/":
		m.startPaneFilter()
	case "esc":
		m.applyFilter(m.inspect.focus, "", m.inspect.selection)
	case "n":
		m.askNewChannel()
	case "y":
		return m.withSelectedChannel((*Model).copyChannelURL)
	case "Y":
		return m.withFocusedRequest((*Model).copyRequestBody)
	case "e":
		return m.withFocusedRequest((*Model).editResponseRule)
	case "D":
		return m.withFocusedRequest((*Model).askDeleteResponseRule)
	case "dd":
		if m.inspect.focus == paneDetail {
			m.showNotice("move to Channels or Requests first")
			return nil
		}
		return m.withSelectedChannel((*Model).askClearRequests)
	}
	return nil
}

func (m *Model) showTab(tab detailTab) {
	if tab == m.inspect.tab && !m.inspect.isShowingAll {
		return
	}
	m.inspect.tab = tab
	m.inspect.isShowingAll = false
	m.inspect.selection.detailOffset = 0
}

func (m *Model) halfPage() int {
	size := newInspectLayout(m.width, m.bodyHeight()).paneSizes[m.inspect.focus]
	return max(1, size.height/2)
}

func (m *Model) moveInFocusedPane(rows int) {
	switch m.inspect.focus {
	case paneChannels:
		channels := m.visibleChannels()
		if len(channels) == 0 {
			return
		}
		index := indexOfChannel(channels, m.inspect.selection.slug)
		m.selectChannel(channels[clampIndex(index+rows, len(channels))].Slug)
	case paneRequests:
		requests := m.visibleRequests()
		if len(requests) == 0 {
			return
		}
		index := indexOfRequest(requests, m.inspect.selection.requestID)
		m.selectRequest(requests, clampIndex(index+rows, len(requests)))
	case paneDetail:
		size := newInspectLayout(m.width, m.bodyHeight()).paneSizes[paneDetail]
		lastOffset := max(0, len(m.detailLines(size.textWidth()))-size.height)
		offset := min(m.inspect.selection.detailOffset, lastOffset)
		m.inspect.selection.detailOffset = min(max(offset+rows, 0), lastOffset)
	}
}

func clampIndex(index, length int) int {
	return min(max(index, 0), length-1)
}

// revealChannel selects a Channel, and clears the filter if that hides it.
func (m *Model) revealChannel(slug string) {
	if !m.matchesChannelFilter(slug) {
		m.inspect.filters[paneChannels] = ""
	}
	m.selectChannel(slug)
}

func (m *Model) selectChannel(slug string) {
	if slug == m.inspect.selection.slug {
		return
	}
	m.inspect.selection = inspectSelection{slug: slug, lastSeenID: m.newestRequestID(slug)}
	if requests := m.visibleRequests(); len(requests) > 0 {
		m.selectRequest(requests, 0)
	}
}

func (m *Model) selectRequest(visible []*store.Request, index int) {
	selection := &m.inspect.selection
	if id := visible[index].ID; id != selection.requestID {
		selection.requestID = id
		selection.detailOffset = 0
	}
	if index == 0 {
		selection.lastSeenID = m.newestRequestID(selection.slug)
	}
}

func (m *Model) deselectRequest() {
	m.inspect.selection.requestID = ""
	m.inspect.selection.detailOffset = 0
}

func (m *Model) newestRequestID(slug string) string {
	requests := m.store.GetRequests(slug)
	if len(requests) == 0 {
		return ""
	}
	return requests[0].ID
}

// syncSelection repairs the selection after the store has changed. It never
// moves a selection that is still valid.
func (m *Model) syncSelection() {
	selection := &m.inspect.selection

	channels := m.visibleChannels()
	if indexOfChannel(channels, selection.slug) < 0 {
		*selection = inspectSelection{slug: firstCreatedSlug(channels)}
	}

	requests := m.visibleRequests()
	if indexOfRequest(requests, selection.requestID) >= 0 {
		return
	}
	if len(requests) == 0 {
		m.deselectRequest()
		return
	}
	// The store removes the oldest Requests first, so everything older than a
	// removed Request is gone too and the oldest one left is its neighbour.
	// When nothing was selected, the oldest is the first one that arrived.
	oldest := len(requests) - 1
	if selection.requestID == "" {
		selection.lastSeenID = requests[oldest].ID
	}
	m.selectRequest(requests, oldest)
}

func firstCreatedSlug(channels []*store.Channel) string {
	if len(channels) == 0 {
		return ""
	}
	return slices.MinFunc(channels, func(a, b *store.Channel) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	}).Slug
}

// startPaneFilter filters the focused list. While the user types, the selection
// they started from comes back whenever the filter shows it.
func (m *Model) startPaneFilter() {
	target := m.inspect.focus
	if target == paneDetail {
		return
	}
	before := m.inspect.selection
	m.startFilter(m.inspect.filters[target], func(m *Model, value string) {
		m.applyFilter(target, value, before)
	})
}

// applyFilter keeps the preferred selection if the filter shows it. Otherwise
// it selects the first row that matches.
func (m *Model) applyFilter(target pane, value string, preferred inspectSelection) {
	m.inspect.filters[target] = value
	m.inspect.selection = preferred

	channels := m.visibleChannels()
	if len(channels) == 0 {
		m.inspect.selection = inspectSelection{}
		return
	}
	m.selectChannel(channels[max(0, indexOfChannel(channels, preferred.slug))].Slug)

	requests := m.visibleRequests()
	if len(requests) == 0 {
		m.deselectRequest()
		return
	}
	m.selectRequest(requests, max(0, indexOfRequest(requests, m.inspect.selection.requestID)))
}

func (m *Model) selectedChannel() (*store.Channel, bool) {
	return m.store.GetChannel(m.inspect.selection.slug)
}

func (m *Model) selectedRequest() (*store.Request, bool) {
	return m.store.GetRequest(m.inspect.selection.slug, m.inspect.selection.requestID)
}

func (m *Model) visibleChannels() []*store.Channel {
	return slices.DeleteFunc(m.store.ListChannels(), func(c *store.Channel) bool {
		return !m.matchesChannelFilter(c.Slug)
	})
}

// visibleRequests returns the selected Channel's Requests that match the
// filter, newest first.
func (m *Model) visibleRequests() []*store.Request {
	return slices.DeleteFunc(m.store.GetRequests(m.inspect.selection.slug), func(r *store.Request) bool {
		return !m.matchesRequestFilter(r)
	})
}

func (m *Model) newRequestCount() int {
	count := 0
	for _, r := range m.store.GetRequests(m.inspect.selection.slug) {
		if r.ID == m.inspect.selection.lastSeenID {
			break
		}
		if m.matchesRequestFilter(r) {
			count++
		}
	}
	return count
}

func (m *Model) matchesChannelFilter(slug string) bool {
	return containsIgnoringCase(slug, m.inspect.filters[paneChannels])
}

func (m *Model) matchesRequestFilter(r *store.Request) bool {
	filter := m.inspect.filters[paneRequests]
	return containsIgnoringCase(r.Method, filter) || containsIgnoringCase(pathInChannel(r), filter)
}

func containsIgnoringCase(text, part string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(part))
}

func indexOfChannel(channels []*store.Channel, slug string) int {
	return slices.IndexFunc(channels, func(c *store.Channel) bool { return c.Slug == slug })
}

func indexOfRequest(requests []*store.Request, id string) int {
	return slices.IndexFunc(requests, func(r *store.Request) bool { return r.ID == id })
}

// pathInChannel is the Request's path without the Slug.
func pathInChannel(r *store.Request) string {
	path := strings.TrimPrefix(r.Path, "/"+r.ChannelSlug)
	if path == "" {
		return "/"
	}
	return path
}
