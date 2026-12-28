package tui

import (
	"bytes"
	"maps"
	"strings"

	"mockapi/store"
)

// historyPosition is what the first row of the scroll shows: a line of one
// Request.
type historyPosition struct{ index, line int }

// historyPage places the Requests of a History below each other in a scroll of
// the given height. It lays out only the Requests near the screen, because
// formatting large bodies is slow. Its methods need at least one Request.
type historyPage struct {
	requests []*store.Request // newest first
	layoutOf func(index int) requestLayout
	height   int
}

func (p historyPage) oldest() int { return len(p.requests) - 1 }

// half is how far ctrl-d and ctrl-u scroll.
func (p historyPage) half() int { return max(1, p.height/2) }

// end is the furthest position that the user can scroll to.
func (p historyPage) end() historyPosition {
	return historyPosition{p.oldest(), max(0, p.layoutOf(p.oldest()).height()-p.height)}
}

// within keeps a line inside its Request, which may have become shorter.
func (p historyPage) within(position historyPosition) historyPosition {
	if position.line == 0 {
		return position
	}
	position.line = min(position.line, p.layoutOf(position.index).height()-1)
	return position
}

// notPastEnd applies the end of the scroll. Only the user's own actions do this:
// when older Requests are removed, blank space below keeps the screen still.
func (p historyPage) notPastEnd(position historyPosition) historyPosition {
	if position.index == p.oldest() {
		position.line = min(position.line, p.end().line)
	}
	return position
}

func (p historyPage) scroll(from historyPosition, lines int) historyPosition {
	switch lines {
	case -toTheEnd:
		return historyPosition{}
	case toTheEnd:
		return p.end()
	}

	index, line := from.index, from.line+lines
	for line < 0 && index > 0 {
		index--
		line += p.layoutOf(index).height()
	}
	for index < p.oldest() && line >= p.layoutOf(index).height() {
		line -= p.layoutOf(index).height()
		index++
	}
	line = max(0, line)
	if index == p.oldest() {
		lastLine := p.end().line
		if from.index == index {
			lastLine = max(lastLine, from.line) // never scrolls back by itself
		}
		line = min(line, lastLine)
	}
	return historyPosition{index, line}
}

// render returns the lines on the screen, with the first Request marked.
func (p historyPage) render(from historyPosition) []string {
	var rows []string
	line := from.line
	for index := from.index; index < len(p.requests) && len(rows) < p.height; index++ {
		bar := selectionBar(index == from.index)
		layout := p.layoutOf(index)
		for ; line < layout.height() && len(rows) < p.height; line++ {
			if text, ok := layout.text(line); ok {
				rows = append(rows, bar+text)
			} else {
				rows = append(rows, layout.separator[line-layout.textHeight()])
			}
		}
		line = 0
	}
	return rows
}

// requestLayout holds the lines of one Request in the History. next is what the
// next matching call will receive, and only the newest Request has it. separator
// divides the Request from the older one below it, and the oldest has none.
type requestLayout struct{ own, next, separator []string }

func (l requestLayout) textHeight() int { return len(l.own) + len(l.next) }

func (l requestLayout) height() int { return l.textHeight() + len(l.separator) }

// text returns a line of the Request itself, not of its separator.
func (l requestLayout) text(line int) (text string, ok bool) {
	switch {
	case line < len(l.own):
		return l.own[line], true
	case line < l.textHeight():
		return l.next[line-len(l.own)], true
	default:
		return "", false
	}
}

// requestSeparator is a rule across the pane with a blank row on each side.
func requestSeparator(width int) []string {
	return []string{"", mutedStyle.Render(strings.Repeat("─", width)), ""}
}

// historyLayouts caches the lines of the Requests near the screen. What they
// are made from never changes, except for the response to the next call.
type historyLayouts struct {
	key          historyLayoutKey
	own          map[string][]string // by Request ID
	nextResponse nextResponse
	next         []string // made from nextResponse
}

type historyLayoutKey struct {
	width        int
	tab          detailTab
	isShowingAll bool
	isRaw        bool
}

func (l *historyLayouts) prepare(key historyLayoutKey) {
	if l.own == nil || l.key != key {
		*l = historyLayouts{key: key, own: make(map[string][]string)}
	}
}

func (l *historyLayouts) ownLines(id string, layOut func() []string) []string {
	lines, ok := l.own[id]
	if !ok {
		lines = layOut()
		l.own[id] = lines
	}
	return lines
}

func (l *historyLayouts) nextLines(response nextResponse, layOut func() []string) []string {
	if l.next == nil || !l.nextResponse.equals(response) {
		l.nextResponse, l.next = response, layOut()
	}
	return l.next
}

// forgetFarFrom keeps the Requests on the screen and one on each side, because
// formatted bodies can take much more memory than the bodies themselves.
func (l *historyLayouts) forgetFarFrom(position historyPosition, requests []*store.Request, height int) {
	end := position.index
	for rows := -position.line; end < len(requests) && rows < height; end++ {
		lines, ok := l.own[requests[end].ID]
		if !ok {
			break
		}
		rows += len(lines)
	}
	near := requests[max(0, position.index-1):min(end+1, len(requests))]
	maps.DeleteFunc(l.own, func(id string, _ []string) bool { return indexOfRequest(near, id) < 0 })
	if indexOfRequest(near, requests[0].ID) < 0 {
		l.nextResponse, l.next = nextResponse{}, nil
	}
}

// nextResponse is what the next call to an Endpoint will receive.
type nextResponse struct {
	hasRule bool
	status  int
	body    []byte
}

func (r nextResponse) equals(other nextResponse) bool {
	return r.hasRule == other.hasRule && r.status == other.status && bytes.Equal(r.body, other.body)
}
