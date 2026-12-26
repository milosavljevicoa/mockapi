package tui

import (
	"fmt"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/x/ansi"

	"mockapi/store"
)

const (
	maxWatchBodyLines = 20

	// maxWatchHeaderWidth keeps the status near the path on a wide screen.
	maxWatchHeaderWidth = 100
)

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
	key    watchLayoutKey
	header []string
	body   []string
}

type watchLayoutKey struct {
	width       int
	widthMethod ansi.Method
}

func (l watchLayout) height() int { return len(l.header) + len(l.body) }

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
		status:      http.StatusBadRequest,
		match:       filterMatch{isMatched: true},
	}
}

func (e *watchEntry) isRejected() bool { return e.slug == "" }

func (e *watchEntry) layoutFor(key watchLayoutKey) watchLayout {
	if e.layout.header == nil || e.layout.key != key {
		e.layout = watchLayout{key: key, header: e.headerLines(key), body: e.bodyLines(key.width)}
	}
	return e.layout
}

func (e *watchEntry) headerLines(key watchLayoutKey) []string {
	const gap = "  "
	receivedAt := e.receivedAt.Local().Format("15:04:05") + gap
	status := gap + fmt.Sprintf("%3d", e.status)
	targetWidth := min(key.width, maxWatchHeaderWidth) - len(receivedAt) - len(status)

	lines := wrapLines(sanitizeLine(fmt.Sprintf("%-4s %s", e.method, e.path)), targetWidth)
	padding := strings.Repeat(" ", max(0, targetWidth-key.widthMethod.StringWidth(lines[0])))
	lines[0] = receivedAt + lines[0] + padding + status
	for i := range lines[1:] {
		lines[i+1] = strings.Repeat(" ", len(receivedAt)) + lines[i+1]
	}
	return lines
}

func (e *watchEntry) bodyLines(width int) []string {
	if len(e.body) == 0 {
		return nil
	}
	text := strings.TrimSuffix(formatBody(e.contentType, e.body), "\n")
	lines := wrapLines(text, width)
	hidden := len(lines) - maxWatchBodyLines
	if hidden <= 0 {
		return lines
	}

	shown := make([]string, maxWatchBodyLines, maxWatchBodyLines+1)
	for i := range shown {
		// A plain slice of the text would keep all of it in memory.
		shown[i] = strings.Clone(lines[i])
	}
	unit := "lines"
	if hidden == 1 {
		unit = "line"
	}
	return append(shown, fmt.Sprintf("… %d more %s", hidden, unit))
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
	return containsIgnoringCase(e.method, text) ||
		containsIgnoringCase(e.path, text) ||
		containsIgnoringCase(string(e.body), text) ||
		containsIgnoringCase(formatBody(e.contentType, e.body), text)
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
