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
	paneEndpoints
	paneHistory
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
	filters      [paneCount]string // the History has no filter
	selection    inspectSelection
	tab          detailTab
	isShowingAll bool // the History shows the contents of every tab
	isRaw        bool
	layouts      *historyLayouts
}

// inspectSelection holds names instead of row numbers, because rows move when
// Requests arrive. Empty strings mean that nothing is selected.
type inspectSelection struct {
	endpoint  endpoint // only the Slug is set when no Request is selected
	requestID string
	seen      *seenRequests

	// line is the Request's line at the top of the History. A line number in the
	// whole scroll would move the screen whenever a Request arrives.
	line int
}

// openRequest shows one Request in the Inspect View.
func (m *Model) openRequest(slug, id string) {
	request, ok := m.store.GetRequest(slug, id)
	if !ok {
		m.showError("that Request no longer exists")
		return
	}

	m.view = viewInspect
	m.inspect.focus = paneHistory
	if !m.matchesEndpointFilter(endpointOf(request)) {
		m.inspect.filters[paneEndpoints] = ""
	}
	m.revealChannel(slug)
	history := historyOf(m.store.GetRequests(slug), endpointOf(request))
	if index := indexOfRequest(history, id); index >= 0 {
		m.selectRequest(history, index)
	}
}

func (m *Model) handleInspectKey(key string) tea.Cmd {
	switch key {
	case "1":
		m.inspect.focus = paneChannels
	case "2":
		m.inspect.focus = paneEndpoints
	case "3":
		m.inspect.focus = paneHistory
	case "enter":
		m.inspect.focus = min(m.inspect.focus+1, paneHistory)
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
	case "l":
		m.stepInFocusedPane(1)
	case "h":
		m.stepInFocusedPane(-1)
	case "space":
		if m.inspect.focus != paneChannels {
			m.inspect.selection.line = 0
		}
	case "[":
		m.showTab(max(m.inspect.tab-1, 0))
	case "]":
		m.showTab(min(m.inspect.tab+1, tabCount-1))
	case "a":
		m.inspect.isShowingAll = !m.inspect.isShowingAll
		m.inspect.selection.line = 0
	case "r":
		m.inspect.isRaw = !m.inspect.isRaw
		m.inspect.selection.line = 0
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
		if m.inspect.focus == paneHistory {
			m.showNotice("move to Channels or Endpoints first")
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
	m.inspect.selection.line = 0
}

func (m *Model) halfPage() int {
	if m.inspect.focus == paneHistory {
		return m.historyPage().half()
	}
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
		index := indexOfChannel(channels, m.inspect.selection.endpoint.slug)
		m.selectChannel(channels[clampIndex(index+rows, len(channels))].Slug)
	case paneEndpoints:
		groups := m.visibleEndpoints()
		if len(groups) == 0 {
			return
		}
		index := indexOfEndpoint(groups, m.inspect.selection.endpoint)
		if target := clampIndex(index+rows, len(groups)); target != index {
			m.selectRequest(groups[target].history, 0)
		}
	case paneHistory:
		m.moveInHistory(func(page historyPage, from historyPosition) historyPosition {
			return page.scroll(from, rows)
		})
	}
}

func (m *Model) stepInFocusedPane(steps int) {
	if m.inspect.focus != paneChannels {
		m.stepInHistory(steps)
	}
}

// stepInHistory goes to the start of another Request. Positive steps go to older
// Requests, negative ones to newer. At either end of the History nothing moves.
func (m *Model) stepInHistory(steps int) {
	history := m.selectedHistory()
	if len(history) == 0 {
		return
	}
	index := m.selectedIndex(history)
	if target := clampIndex(index+steps, len(history)); target != index {
		m.selectRequest(history, target)
	}
}

func (m *Model) moveInHistory(move func(page historyPage, from historyPosition) historyPosition) {
	page := m.historyPage()
	if len(page.requests) == 0 {
		return
	}
	m.selectPosition(page.requests, move(page, m.historyPosition(page)))
}

func (m *Model) historyPage() historyPage {
	return m.historyPageOf(newInspectLayout(m.width, m.bodyHeight()).paneSizes[paneHistory])
}

// selectedIndex finds the selected Request in its History, which must not be
// empty. If the store removed it just before the screen is drawn, this returns
// the one that syncSelection will select.
func (m *Model) selectedIndex(history []*store.Request) int {
	if index := indexOfRequest(history, m.inspect.selection.requestID); index >= 0 {
		return index
	}
	return len(history) - 1
}

// historyPosition needs a page with at least one Request.
func (m *Model) historyPosition(page historyPage) historyPosition {
	index := m.selectedIndex(page.requests)
	if page.requests[index].ID != m.inspect.selection.requestID {
		return historyPosition{index: index}
	}
	return page.within(historyPosition{index, m.inspect.selection.line})
}

// correctHistoryLine applies a correction that keeps the same Request selected.
func (m *Model) correctHistoryLine(correct func(historyPage, historyPosition) historyPosition) {
	if m.inspect.selection.line == 0 || m.isTooSmall() {
		return
	}
	if page := m.historyPage(); len(page.requests) > 0 {
		m.inspect.selection.line = correct(page, m.historyPosition(page)).line
	}
}

func (m *Model) forgetDistantLayouts() {
	history := m.selectedHistory()
	index := indexOfRequest(history, m.inspect.selection.requestID)
	if index < 0 {
		*m.inspect.layouts = historyLayouts{}
		return
	}
	m.inspect.layouts.forgetFarFrom(historyPosition{index, m.inspect.selection.line}, history, m.height)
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
	if slug == m.inspect.selection.endpoint.slug {
		return
	}
	m.inspect.selection = inspectSelection{
		endpoint: endpoint{slug: slug},
		seen:     allSeen(groupByEndpoint(m.store.GetRequests(slug))),
	}
	if groups := m.visibleEndpoints(); len(groups) > 0 {
		m.selectRequest(groups[0].history, 0)
	}
}

// selectRequest goes to the start of a Request.
func (m *Model) selectRequest(history []*store.Request, index int) {
	m.selectPosition(history, historyPosition{index: index})
}

// selectPosition selects a line, its Request and the Endpoint of that Request.
func (m *Model) selectPosition(history []*store.Request, position historyPosition) {
	selection := &m.inspect.selection
	request := history[position.index]
	selection.endpoint = endpointOf(request)
	selection.requestID = request.ID
	selection.line = position.line
	if position.index == 0 {
		m.markSeen(request)
	}
}

// markSeen stops counting r and older Requests of its Endpoint as new.
func (m *Model) markSeen(r *store.Request) {
	selection := &m.inspect.selection
	if id, ok := selection.seen.newestID(endpointOf(r)); ok && id == r.ID {
		return
	}
	selection.seen = selection.seen.with(r, groupByEndpoint(m.store.GetRequests(r.ChannelSlug)))
}

func (m *Model) deselectRequest() {
	selection := &m.inspect.selection
	selection.endpoint = endpoint{slug: selection.endpoint.slug}
	selection.requestID = ""
	selection.line = 0
}

// syncSelection repairs the selection after the store has changed. It never
// moves a selection that is still valid.
func (m *Model) syncSelection() {
	selection := &m.inspect.selection

	channels := m.visibleChannels()
	if indexOfChannel(channels, selection.endpoint.slug) < 0 {
		*selection = inspectSelection{endpoint: endpoint{slug: firstCreatedSlug(channels)}}
	}

	groups := m.visibleEndpoints()
	if len(groups) == 0 {
		m.deselectRequest()
		return
	}
	if selection.requestID == "" {
		m.selectFirstArrival(groups)
		return
	}
	index := indexOfEndpoint(groups, selection.endpoint)
	if index < 0 {
		m.selectRequest(groups[len(groups)-1].history, 0)
		return
	}
	// The store removes the oldest Requests first, so everything older than a
	// removed Request is gone too and the oldest one left is its neighbour.
	if history := groups[index].history; indexOfRequest(history, selection.requestID) < 0 {
		m.selectRequest(history, len(history)-1)
		return
	}
	// The selected Request gets shorter when a newer one takes over the response
	// to the next call.
	m.correctHistoryLine(historyPage.within)
}

// selectFirstArrival selects the oldest Request, so that the ones that arrived
// after it count as new.
func (m *Model) selectFirstArrival(groups []endpointGroup) {
	history := slices.MinFunc(groups, func(a, b endpointGroup) int {
		return a.oldest().ReceivedAt.Compare(b.oldest().ReceivedAt)
	}).history
	oldest := len(history) - 1
	m.markSeen(history[oldest])
	m.selectRequest(history, oldest)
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
	if target == paneHistory {
		return
	}
	before := m.inspect.selection
	m.startFilter(m.inspect.filters[target], func(m *Model, value string) {
		if before.requestID == "" && m.isInChannelOf(before) {
			before = m.inspect.selection // the first Request arrived meanwhile
		}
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
	m.selectChannel(channels[max(0, indexOfChannel(channels, preferred.endpoint.slug))].Slug)

	selection := m.inspect.selection
	isShown := selection.requestID != "" && m.matchesEndpointFilter(selection.endpoint)
	if groups := m.visibleEndpoints(); !isShown && len(groups) > 0 {
		m.selectRequest(groups[0].history, 0)
		return
	}
	m.syncSelection()
}

// isInChannelOf reports whether the current selection is in the same Channel as
// before, or before has none.
func (m *Model) isInChannelOf(before inspectSelection) bool {
	return before.endpoint.slug == "" || before.endpoint.slug == m.inspect.selection.endpoint.slug
}

func (m *Model) selectedChannel() (*store.Channel, bool) {
	return m.store.GetChannel(m.inspect.selection.endpoint.slug)
}

func (m *Model) selectedRequest() (*store.Request, bool) {
	return m.store.GetRequest(m.inspect.selection.endpoint.slug, m.inspect.selection.requestID)
}

// selectedHistory returns the Requests of the selected Endpoint, newest first.
func (m *Model) selectedHistory() []*store.Request {
	selected := m.inspect.selection.endpoint
	return historyOf(m.store.GetRequests(selected.slug), selected)
}

func (m *Model) visibleChannels() []*store.Channel {
	return slices.DeleteFunc(m.store.ListChannels(), func(c *store.Channel) bool {
		return !m.matchesChannelFilter(c.Slug)
	})
}

// visibleEndpoints returns the selected Channel's Endpoints that match the
// filter, with the most recent Request first.
func (m *Model) visibleEndpoints() []endpointGroup {
	groups := groupByEndpoint(m.store.GetRequests(m.inspect.selection.endpoint.slug))
	return slices.DeleteFunc(groups, func(g endpointGroup) bool {
		return !m.matchesEndpointFilter(g.endpoint)
	})
}

func (m *Model) newRequestCount() int {
	count := 0
	for _, g := range m.visibleEndpoints() {
		count += m.inspect.selection.seen.newCount(g)
	}
	return count
}

func (m *Model) matchesChannelFilter(slug string) bool {
	return containsIgnoringCase(slug, m.inspect.filters[paneChannels])
}

func (m *Model) matchesEndpointFilter(e endpoint) bool {
	filter := m.inspect.filters[paneEndpoints]
	return containsIgnoringCase(e.method, filter) || containsIgnoringCase(e.pathInChannel(), filter)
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
