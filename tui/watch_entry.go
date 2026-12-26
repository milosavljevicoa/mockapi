package tui

import (
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"

	"mockapi/server"
	"mockapi/store"
)

const (
	maxWatchBodyLines = 20

	// maxWatchHeaderWidth keeps the status near the path on a wide screen.
	maxWatchHeaderWidth = 100

	watchMarkerWidth = 2
	watchTimeFormat  = "15:04:05"
	watchTimeGap     = "  "
	watchIndentWidth = len(watchTimeFormat + watchTimeGap)
)

var watchIndent = strings.Repeat(" ", watchIndentWidth)

// watchEntry is a Request or a Rejected Request in the Watch View. It caches
// what is expensive to derive from a large body, which never changes.
type watchEntry struct {
	id          string
	slug        string // empty for a Rejected Request
	receivedAt  time.Time
	method      string
	path        string
	contentType string
	body        []byte
	status      int

	layout watchLayout
	match  filterMatch
}

type watchLayout struct {
	key   watchLayoutKey
	lines []string
}

type watchLayoutKey struct {
	width       int
	widthMethod ansi.Method
}

func (l watchLayout) height() int { return len(l.lines) }

type filterMatch struct {
	filter    string
	isMatched bool
}

func newWatchEntry(r *store.Request) *watchEntry {
	return &watchEntry{
		id:          r.ID,
		slug:        r.ChannelSlug,
		receivedAt:  r.ReceivedAt,
		method:      r.Method,
		path:        r.Path,
		contentType: r.ContentType,
		body:        r.Body,
		status:      r.ServedStatus,
		match:       filterMatch{isMatched: true},
	}
}

func newRejectedWatchEntry(r *store.RejectedRequest) *watchEntry {
	return &watchEntry{
		id:          r.ID,
		receivedAt:  r.ReceivedAt,
		method:      r.Method,
		path:        r.Path,
		contentType: r.ContentType,
		body:        r.Body,
		status:      server.RejectedStatus,
		match:       filterMatch{isMatched: true},
	}
}

func (e *watchEntry) isRejected() bool { return e.slug == "" }

func (e *watchEntry) layoutFor(key watchLayoutKey) watchLayout {
	if e.layout.lines == nil || e.layout.key != key {
		e.layout = watchLayout{key: key, lines: append(e.headerLines(key), e.bodyLines(key)...)}
	}
	return e.layout
}

// markedLines returns the entry's lines, with a bar beside them if it is selected.
func (e *watchEntry) markedLines(key watchLayoutKey, isSelected bool) []string {
	marker := strings.Repeat(" ", watchMarkerWidth)
	if isSelected {
		marker = accentStyle.Render("▌") + " "
	}
	lines := slices.Clone(e.layoutFor(key).lines)
	for i := range lines {
		lines[i] = marker + lines[i]
	}
	return lines
}

func (e *watchEntry) headerLines(key watchLayoutKey) []string {
	const gap = "  "
	receivedAt := e.receivedAt.Local().Format(watchTimeFormat)
	status := fmt.Sprintf("%3d", e.status)
	targetWidth := min(key.width, maxWatchHeaderWidth) - watchIndentWidth - len(gap+status)

	lines := wrapLines(sanitizeLine(fmt.Sprintf("%-4s %s", e.method, e.path)), targetWidth)
	padding := strings.Repeat(" ", max(0, targetWidth-key.widthMethod.StringWidth(lines[0]))) + gap
	if e.isRejected() {
		lines[0] = receivedAt + watchTimeGap + lines[0] + padding + status
		for i := range lines[1:] {
			lines[i+1] = watchIndent + lines[i+1]
		}
		return renderEach(mutedStyle, lines)
	}

	lines[0] = mutedStyle.Render(receivedAt) + watchTimeGap +
		renderWithMethod(lines[0], e.method, titleStyle) + padding +
		statusStyle(e.status).Render(status)
	for i := range lines[1:] {
		lines[i+1] = watchIndent + titleStyle.Render(lines[i+1])
	}
	return lines
}

// bodyLines places the body below the method, so that the times stand alone.
func (e *watchEntry) bodyLines(key watchLayoutKey) []string {
	if len(e.body) == 0 {
		return nil
	}
	text, isJSON := formatBody(e.contentType, e.body)
	lines := wrapLines(strings.TrimSuffix(text, "\n"), key.width-watchIndentWidth)
	hidden := max(0, len(lines)-maxWatchBodyLines)
	lines = lines[:len(lines)-hidden]

	switch {
	case e.isRejected():
		lines = renderEach(mutedStyle, lines)
	case isJSON:
		lines = highlightJSON(lines)
	}

	shown := make([]string, len(lines), len(lines)+1)
	for i, line := range lines {
		// Joining copies the line. A slice of the text would keep all of it in
		// memory.
		shown[i] = watchIndent + line
	}
	if hidden == 0 {
		return shown
	}
	unit := "lines"
	if hidden == 1 {
		unit = "line"
	}
	return append(shown, watchIndent+mutedStyle.Render(fmt.Sprintf("… %d more %s", hidden, unit)))
}

func (e *watchEntry) matches(filter string) bool {
	if filter == e.match.filter {
		return e.match.isMatched
	}
	isNarrower := containsIgnoringCase(filter, e.match.filter)
	e.match = filterMatch{
		filter:    filter,
		isMatched: (e.match.isMatched || !isNarrower) && e.contains(filter),
	}
	return e.match.isMatched
}

// contains looks for text in the body both as it was sent and as it is shown.
// The Slug is part of the path.
func (e *watchEntry) contains(text string) bool {
	if containsIgnoringCase(e.method, text) ||
		containsIgnoringCase(e.path, text) ||
		containsIgnoringCase(string(e.body), text) {
		return true
	}
	shownBody, _ := formatBody(e.contentType, e.body)
	return containsIgnoringCase(shownBody, text)
}

// filterWatchEntries works in parallel, because the first search through many
// large bodies has to format each of them.
func filterWatchEntries(entries []*watchEntry, filter string) []*watchEntry {
	var searches sync.WaitGroup
	slots := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, e := range entries {
		if e.match.filter == filter {
			continue
		}
		slots <- struct{}{}
		searches.Go(func() {
			defer func() { <-slots }()
			e.matches(filter)
		})
	}
	searches.Wait()
	return slices.DeleteFunc(entries, func(e *watchEntry) bool { return !e.matches(filter) })
}

// watchEntryCache keeps one watchEntry for each call that the store holds.
type watchEntryCache struct {
	byID map[string]*watchEntry
}

// list returns everything the store holds in order of arrival, oldest first.
func (c *watchEntryCache) list(st *store.Store) []*watchEntry {
	requests, rejected := st.ListRequests(), st.ListRejected()
	held := make(map[string]*watchEntry, len(requests)+len(rejected))
	entries := make([]*watchEntry, 0, len(requests)+len(rejected))
	keep := func(id string, create func() *watchEntry) {
		e, ok := c.byID[id]
		if !ok {
			e = create()
		}
		held[id] = e
		entries = append(entries, e)
	}
	for _, r := range requests {
		keep(r.ID, func() *watchEntry { return newWatchEntry(r) })
	}
	for _, r := range rejected {
		keep(r.ID, func() *watchEntry { return newRejectedWatchEntry(r) })
	}
	c.byID = held

	slices.SortStableFunc(entries, func(a, b *watchEntry) int { return a.receivedAt.Compare(b.receivedAt) })
	return entries
}
