package tui

import (
	"slices"
	"time"
)

// watchPosition ties the scroll position to the selected entry, so that the
// screen stays still when entries are added or removed around it.
type watchPosition struct {
	id         string
	receivedAt time.Time // finds the nearest neighbour if the entry disappears
	row        int       // of the entry's first line; negative if above the screen
}

// watchPage places entries on a screen of the given height. It lays out only
// the entries near the screen, because formatting large bodies is slow. Methods
// that take an index need at least one entry.
type watchPage struct {
	entries []*watchEntry // oldest first
	layout  watchLayoutKey
	height  int
}

func (p watchPage) entryHeight(index int) int {
	return p.entries[index].layoutFor(p.layout).height()
}

func (p watchPage) last() int { return len(p.entries) - 1 }

// half is how far ctrl-d and ctrl-u scroll.
func (p watchPage) half() int { return max(1, p.height/2) }

// linesBefore counts the lines above an entry, and may stop at limit.
func (p watchPage) linesBefore(index, limit int) int {
	lines := 0
	for index > 0 && lines < limit {
		index--
		lines += p.entryHeight(index)
	}
	return lines
}

// linesFrom counts the lines of an entry and those below it, and may stop at
// limit.
func (p watchPage) linesFrom(index, limit int) int {
	lines := 0
	for ; index < len(p.entries) && lines < limit; index++ {
		lines += p.entryHeight(index)
	}
	return lines
}

func (p watchPage) hasLinesAbove(index, row int) bool {
	return p.linesBefore(index, row+1) > row
}

func (p watchPage) hasLinesBelow(index, row int) bool {
	return row+p.linesFrom(index, p.height-row+1) > p.height
}

// at returns the position of an entry, with row corrected to keep part of the
// entry on the screen and to leave no gap above the oldest entry, nor below the
// newest one if there is more to show above.
func (p watchPage) at(index, row int) watchPosition {
	row = min(max(row, 1-p.entryHeight(index)), p.height-1)
	row = max(row, p.height-p.linesFrom(index, p.height-row))
	row = min(row, p.linesBefore(index, row))
	return watchPosition{id: p.entries[index].id, receivedAt: p.entries[index].receivedAt, row: row}
}

// fullyVisible is at, but shows the whole entry, or its start if it is taller
// than the screen.
func (p watchPage) fullyVisible(index, row int) watchPosition {
	return p.at(index, max(0, min(row, p.height-p.entryHeight(index))))
}

func (p watchPage) newest() watchPosition {
	return p.fullyVisible(p.last(), p.height)
}

// indexOf finds the entry at a position or, if it is gone, the next newer one,
// or else the newest.
func (p watchPage) indexOf(position watchPosition) int {
	index := slices.IndexFunc(p.entries, func(e *watchEntry) bool { return e.id == position.id })
	if index >= 0 {
		return index
	}
	index = slices.IndexFunc(p.entries, func(e *watchEntry) bool { return !e.receivedAt.Before(position.receivedAt) })
	if index >= 0 {
		return index
	}
	return p.last()
}

func (p watchPage) next(from watchPosition) watchPosition {
	index := p.indexOf(from)
	if index == p.last() {
		return p.fullyVisible(index, from.row)
	}
	return p.fullyVisible(index+1, from.row+p.entryHeight(index))
}

func (p watchPage) previous(from watchPosition) watchPosition {
	index := p.indexOf(from)
	if index == 0 {
		return p.fullyVisible(index, from.row)
	}
	return p.fullyVisible(index-1, from.row-p.entryHeight(index-1))
}

// scrollDown moves the screen and selects the first entry that starts on it, if
// the selected one no longer does. At the end it selects the newest entry.
func (p watchPage) scrollDown(from watchPosition, lines int) watchPosition {
	index, row := p.indexOf(from), from.row
	if !p.hasLinesBelow(index, row) {
		for ; index < p.last(); index++ {
			row += p.entryHeight(index)
		}
		return p.at(index, row)
	}

	row -= lines
	for row < 0 && index < p.last() {
		below := row + p.entryHeight(index)
		if below >= p.height {
			break
		}
		index, row = index+1, below
	}
	return p.at(index, row)
}

// scrollUp is the reverse of scrollDown.
func (p watchPage) scrollUp(from watchPosition, lines int) watchPosition {
	index, row := p.indexOf(from), from.row
	if !p.hasLinesAbove(index, row) {
		return p.at(0, 0)
	}

	row += lines
	for row >= p.height && index > 0 {
		index--
		row -= p.entryHeight(index)
	}
	return p.at(index, row)
}

// render returns the lines on the screen, with the entry at selected marked.
func (p watchPage) render(selected watchPosition) []string {
	selectedIndex := p.indexOf(selected)
	index, row := selectedIndex, selected.row
	for row > 0 && index > 0 {
		index--
		row -= p.entryHeight(index)
	}

	var lines []string
	for ; index < len(p.entries) && row < p.height; index++ {
		entry := p.entries[index].markedLines(p.layout, index == selectedIndex)
		firstLine := max(0, -row)
		lastLine := min(len(entry), p.height-row)
		if firstLine < lastLine {
			lines = append(lines, entry[firstLine:lastLine]...)
		}
		row += len(entry)
	}
	return lines
}
