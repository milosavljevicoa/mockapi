package tui

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"mockapi/store"
)

// addLines stores a Request to /a whose body has the given number of lines. In
// the Body tab it takes one more line, for its heading.
func (i *inspector) addLines(count int) string {
	body := strings.TrimSuffix(string(manyLines(count)), "\n")
	return i.add("my-channel", store.Request{Path: "/a", Body: []byte(body), ServedStatus: 200})
}

// newReader shows only the Body tab of a History, with Requests of the given
// lengths, newest first, and has 20 rows for the scroll.
func newReader(t *testing.T, bodyLines ...int) *inspector {
	t.Helper()
	i := newInspector(t)
	i.press("a", "3")
	for n := range bodyLines {
		i.addLines(bodyLines[len(bodyLines)-1-n])
	}
	i.resize(120, 27)
	i.press("g", "g")
	if got := i.model.historyPage().height; got != 20 {
		t.Fatalf("the scroll has %d rows, want 20", got)
	}
	return i
}

func (i *inspector) assertPosition(id string, line int) {
	i.t.Helper()
	selection := i.model.inspect.selection
	if selection.requestID != id || selection.line != line {
		i.t.Errorf("position = %s line %d, want %s line %d", selection.requestID, selection.line, id, line)
	}
}

// scrollRows returns the rows of the scroll, without the Endpoint above it.
func (i *inspector) scrollRows() []string {
	i.t.Helper()
	rows := strings.Split(i.historyPane(), "\n")
	rows = rows[len(rows)-i.model.historyPage().height:]
	for n, row := range rows {
		rows[n] = strings.TrimSpace(row)
	}
	return rows
}

// rule returns the line between two Requests.
func (i *inspector) rule() string {
	return ansi.Strip(requestSeparator(newInspectLayout(i.model.width, i.model.bodyHeight()).paneSizes[paneHistory].textWidth())[1])
}

func (i *inspector) assertScrollStaysDuring(what string, change func()) {
	i.t.Helper()
	before := i.historyPane()
	change()
	if got := i.historyPane(); got != before {
		i.t.Errorf("%s moved the History from:\n%s\nto:\n%s", what, before, got)
	}
}

func heading(n, status int) string {
	return fmt.Sprintf("%s   %d", firstArrival.Add(time.Duration(n)*time.Second).Local().Format("2006-01-02 15:04:05"), status)
}

func TestHistoryShowsEveryRequestNewestFirst(t *testing.T) {
	i := newInspector(t)
	i.resize(120, 60)
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Body: []byte("older"), ServedStatus: 500, ServedBody: []byte(`"served older"`)})
	i.receive("my-channel", "/other")
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Body: []byte("newer"), ServedStatus: 201, ServedBody: []byte(`"served newer"`)})
	i.press("3", "g", "g")

	pane := i.historyPane()
	rest := pane
	for _, want := range []string{
		"POST /my-channel/a",
		"▌ " + heading(3, 201), "▌ ── Headers ──", "── Query ──", "── Body ──", "▌ newer", "── Response ──", "201 Created", `"served newer"`,
		"▌ Next matching call: Default Response",
		"   " + heading(1, 500), "   ── Headers ──", "── Query ──", "── Body ──", "   older", "── Response ──", "500 Internal Server Error", `"served older"`,
	} {
		_, after, found := strings.Cut(rest, want)
		if !found {
			t.Fatalf("%q is missing or out of order in:\n%s", want, pane)
		}
		rest = after
	}
	for _, once := range []string{"POST /my-channel/a", "Next matching call"} {
		if count := strings.Count(pane, once); count != 1 {
			t.Errorf("%q is shown %d times, want once", once, count)
		}
	}
}

func TestLongBodiesAreShownInFull(t *testing.T) {
	i := newReader(t, 60, 1)
	for line := range 60 {
		i.press("j")
		want := fmt.Sprintf("▌ line-%03d", line)
		if got := i.scrollRows()[0]; got != want {
			t.Fatalf("top row = %q, want %q", got, want)
		}
	}
}

func TestEndpointAndTabsDoNotScroll(t *testing.T) {
	i := newReader(t, 100, 100)
	i.press("ctrl+d", "ctrl+d")
	rows := strings.Split(i.historyPane(), "\n")
	for n, want := range []string{"GET /my-channel/a", "Headers  Query  [Body]  Response", ""} {
		if got := strings.TrimSpace(rows[n]); got != want {
			t.Errorf("row %d = %q, want %q", n, got, want)
		}
	}
}

func TestLongPathIsShortenedAfterThreeLines(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/"+strings.Repeat("long", 200))
	rows := strings.Split(i.historyPane(), "\n")
	if got := strings.TrimSpace(rows[2]); !strings.HasSuffix(got, "…") {
		t.Errorf("third row = %q, want it shortened", got)
	}
	if got := strings.TrimSpace(rows[3]) + strings.TrimSpace(rows[4]); got != "▌ "+heading(1, 0) {
		t.Errorf("rows below the path = %q, want a blank one and the heading", got)
	}
}

func TestSmallestScreenStillScrolls(t *testing.T) {
	for _, path := range []string{"/" + strings.Repeat("long", 200), "/" + strings.Repeat("世界👩‍💻", 100)} {
		for _, keys := range [][]string{nil, {"a"}} {
			i := newInspector(t)
			i.add("my-channel", store.Request{Path: path, Body: manyLines(50)})
			i.press("3")
			i.press(keys...)
			i.resize(minWidth, minHeight)

			assertScrolls := func(when string) {
				t.Helper()
				i.assertBorders(i.model.widthMethod, "3")
				i.assertShows("│ GET /my-channel/")
				notice := i.model.notice
				i.press("g", "g")
				i.model.notice = notice
				i.assertShows("▌ " + heading(1, 0))
				i.press("j")
				i.model.notice = notice
				i.assertHides(heading(1, 0))
				i.assertShows("│ ▌ ")
			}
			assertScrolls("without a notice")
			i.model.showError(strings.Repeat("a long notice ", 20))
			if got := i.model.bodyHeight(); got != minHeight-maxNoticeLines-1 {
				t.Fatalf("body height = %d, so the notice does not take %d lines", got, maxNoticeLines)
			}
			assertScrolls("with a notice")
			i.model.showNotice("")
			i.press("D")
			i.setRule("my-channel", "GET", "/my-channel"+path, 200, "{}")
			i.press("D")
			i.assertMode("CONFIRM")
			i.assertShows("│ ▌ ")
		}
	}
}

func TestSelectionFollowsTheScroll(t *testing.T) {
	i := newInspector(t)
	i.press("a", "3")
	for _, body := range []string{"oldest", "middle", "newest"} {
		i.add("my-channel", store.Request{Path: "/a", Body: []byte(body + strings.Repeat("\nx", 30))})
	}
	i.assertPosition("r1", 0)
	i.assertShows("2 Endpoints · 2 new")

	i.press("k")
	i.assertPosition("r2", 34)
	i.assertShows("3 History · 2 of 3 · " + arrivalTime(2))
	i.press("k", "k", "k")
	i.assertPosition("r2", 31)
	rows := i.scrollRows()
	want := []string{"▌ x", "", i.rule(), "", heading(1, 0)}
	if strings.Join(rows[:5], "\n") != strings.Join(want, "\n") {
		t.Errorf("rows = %q, want %q, with the bar only beside the Request at the top", rows[:5], want)
	}
	i.press("Y")
	i.assertCopied("middle" + strings.Repeat("\nx", 30))

	for range 31 {
		i.press("k")
	}
	i.assertPosition("r2", 0)
	i.assertShows("2 new")
	i.press("k")
	i.assertPosition("r3", 34)
	i.assertHides(" new ")
	i.press("j")
	i.assertPosition("r2", 0)
}

func TestScrollKeysInHistory(t *testing.T) {
	i := newReader(t, 8, 1, 60)
	for _, step := range []struct {
		key  string
		id   string
		line int
	}{
		{"k", "r3", 0}, {"j", "r3", 1}, {"ctrl+d", "r3", 11}, {"ctrl+d", "r1", 4}, {"ctrl+u", "r3", 11},
		{"ctrl+u", "r3", 1}, {"ctrl+u", "r3", 0}, {"G", "r1", 41}, {"j", "r1", 41}, {"ctrl+d", "r1", 41}, {"k", "r1", 40},
	} {
		i.press(step.key)
		i.assertPosition(step.id, step.line)
	}
	i.press("g", "g")
	i.assertPosition("r3", 0)
}

func TestShortOldestRequestScrollsToTheTop(t *testing.T) {
	i := newReader(t, 30, 3)
	i.press("G")
	i.assertPosition("r1", 0)
	want := []string{"▌ " + heading(1, 200), "▌ line-000", "▌ line-001", "▌ line-002", ""}
	if got := i.scrollRows()[:5]; strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows = %q, want %q", got, want)
	}
	i.press("j", "ctrl+d")
	i.assertPosition("r1", 0)
	i.press("k")
	i.assertPosition("r2", 33)
}

func TestTallOldestRequestStopsAtItsLastLine(t *testing.T) {
	i := newReader(t, 3, 50)
	i.press("G")
	i.assertPosition("r1", 31)
	rows := i.scrollRows()
	if got := rows[len(rows)-1]; got != "▌ line-049" {
		t.Errorf("last row = %q, want the last line", got)
	}
	i.press("g", "g")
	for range 100 {
		i.press("j")
	}
	i.assertPosition("r1", 31)
}

func TestSteppingGoesToTheStartOfTheRequest(t *testing.T) {
	for _, pane := range []string{"2", "3"} {
		for _, step := range []struct {
			key string
			id  string
		}{
			{"h", "r3"},
			{"l", "r1"},
		} {
			i := newReader(t, 100, 80, 35)
			i.press("l")
			for range 30 {
				i.press("j")
			}
			i.assertPosition("r2", 30)
			i.press(pane, step.key)
			i.assertPosition(step.id, 0)
		}
	}
}

func TestSteppingPastTheEndsDoesNotMove(t *testing.T) {
	i := newReader(t, 100, 80)
	i.press("g", "g", "j", "j", "h")
	i.assertPosition("r2", 2)
	i.press("l", "j", "j", "l")
	i.assertPosition("r1", 2)
}

func TestSpaceGoesToTheStartOfTheSelectedRequest(t *testing.T) {
	for _, step := range []struct {
		pane string
		line int
	}{
		{"1", 30}, // the Channels pane has no Request to act on
		{"2", 0},
		{"3", 0},
	} {
		i := newReader(t, 100, 80, 35)
		i.press("l")
		for range 30 {
			i.press("j")
		}
		i.press(step.pane, " ")
		i.assertPosition("r2", step.line)
	}
}

func TestDisplayKeysGoToTheStartOfTheSelectedRequest(t *testing.T) {
	for _, key := range []string{"a", "[", "]", "r"} {
		i := newInspector(t)
		for range 3 {
			i.add("my-channel", store.Request{Path: "/a", ContentType: "application/json", Body: []byte(`{"a":[1,2,3]}`)})
		}
		i.press("3", "g", "g", "l", "j", "j", "j")
		i.assertPosition("r2", 3)
		i.press(key)
		i.assertPosition("r2", 0)
	}
}

func TestDisplayKeysApplyToEveryRequest(t *testing.T) {
	i := newInspector(t)
	i.resize(120, 60)
	for range 2 {
		i.add("my-channel", store.Request{Path: "/a", ContentType: "application/json", Body: []byte(`{"a":1}`), Headers: http.Header{"X-One": {"1"}}})
	}
	i.press("3", "g", "g")
	assertTwice := func(want string) {
		t.Helper()
		if got := strings.Count(i.historyPane(), want); got != 2 {
			t.Errorf("%q is shown %d times, want 2:\n%s", want, got, i.historyPane())
		}
	}
	assertTwice("── Headers ──")
	assertTwice(`  "a": 1`)
	i.press("r")
	assertTwice(`{"a":1}`)
	i.press("a")
	assertTwice(`{"a":1}`)
	i.assertHides("X-One")
	i.press("[", "[")
	assertTwice("X-One: 1")
	i.press("]", "]", "]")
	assertTwice("Served Response")
}

func TestOnlyTheNewestRequestShowsTheNextResponse(t *testing.T) {
	i := newInspector(t)
	i.press("]", "3")
	i.add("my-channel", store.Request{Path: "/a", ServedStatus: 500, ServedBody: []byte(`"first"`)})
	i.add("my-channel", store.Request{Path: "/a", ServedStatus: 201, ServedBody: []byte(`"second"`)})
	i.setRule("my-channel", "GET", "/my-channel/a", 422, `"next"`)
	i.press("g", "g")
	want := strings.Join([]string{
		"▌ " + heading(2, 201), "▌ Served Response", "▌ 201 Created", `▌ "second"`, "▌",
		"▌ Next matching call: Response Rule", "▌ 422 Unprocessable Entity", `▌ "next"`,
		"", i.rule(), "",
		heading(1, 500), "Served Response", "500 Internal Server Error", `"first"`, "",
	}, "\n")
	if got := strings.Join(i.scrollRows()[:16], "\n"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
	i.setRule("my-channel", "GET", "/my-channel/a", 200, `"changed"`)
	i.assertShows(`"changed"`)
}

func TestArrivalsDoNotMoveTheHistory(t *testing.T) {
	i := newReader(t, 100, 100, 100)
	i.press("l")
	for range 95 {
		i.press("j")
	}
	i.assertPosition("r2", 95)
	i.assertScrollStaysDuring("an arrival", func() { i.addLines(40) })
	i.assertPosition("r2", 95)
	i.assertShows("3 History · 3 of 4 · ")
	i.assertScrollStaysDuring("other arrivals", func() { i.receiveTimes(20, "other-channel", "/x") })
}

func TestArrivalsDoNotMoveTheStartOfTheNewestRequest(t *testing.T) {
	i := newReader(t, 100, 100)
	i.assertPosition("r2", 0)
	i.assertScrollStaysDuring("an arrival", func() { i.addLines(40) })
	i.assertPosition("r2", 0)
}

func TestRemovalsDoNotMoveTheHistory(t *testing.T) {
	i := newReader(t, 50, 50)
	for range 45 {
		i.press("j")
	}
	i.assertPosition("r2", 45)
	i.receiveTimes(testCap-2, "other-channel", "/x")

	own := i.scrollRows()[:6]
	i.receive("other-channel", "/x")
	i.assertPosition("r2", 45)
	i.assertShows("3 History · 1 of 1 · ")
	rows := i.scrollRows()
	if strings.Join(rows[:6], "\n") != strings.Join(own, "\n") {
		t.Errorf("rows changed from %q to %q", own, rows[:6])
	}
	if rows[6] != "" {
		t.Errorf("row below the last Request = %q, want a blank one", rows[6])
	}

	i.press("j")
	i.assertPosition("r2", 45)
	i.press("k")
	i.assertPosition("r2", 44)
}

func TestReadingTheNextResponseWhenARequestArrives(t *testing.T) {
	i := newInspector(t)
	i.press("3")
	i.addLines(5)
	i.addLines(5)
	i.press("g", "g")
	own := len(i.model.historyPage().layoutOf(0).own)
	for range own + 2 {
		i.press("j")
	}
	i.assertPosition("r2", own+2)
	i.addLines(5)
	i.assertPosition("r2", own+2) // the end of its separator
	i.press("j")
	i.assertPosition("r1", 0)
}

func TestRemovedRequestSelectsTheStartOfTheOldestLeft(t *testing.T) {
	i := newReader(t, 50, 50, 50)
	i.press("G")
	i.assertPosition("r1", 31)
	i.receiveTimes(testCap-2, "other-channel", "/x")
	i.assertPosition("r2", 0)
}

func TestRemovalBeforeItsSignalStillDrawsTheHistory(t *testing.T) {
	i := newReader(t, 50, 50)
	i.press("G")
	i.receiveTimes(testCap-2, "other-channel", "/x")
	i.addWithoutSignal("other-channel", store.Request{})
	if got, want := i.scrollRows()[0], "▌ "+heading(2, 200); got != want {
		t.Errorf("top row = %q, want %q", got, want)
	}
	i.assertShows("3 History · 1 of 1 · ")
}

func TestOpeningGoesToTheStartOfTheRequest(t *testing.T) {
	i := newReader(t, 50, 50, 50)
	i.press("l", "ctrl+d")
	i.assertPosition("r2", 10)
	i.model.openRequest("my-channel", "r2")
	i.assertPosition("r2", 0)

	i.receive("my-channel", "/b")
	i.press("ctrl+d", "2", "k")
	i.assertPosition("r4", 0)
	i.press("j")
	i.assertPosition("r3", 0)
}

func TestResizingKeepsTheRequest(t *testing.T) {
	i := newInspector(t)
	i.press("a", "3")
	for range 3 {
		i.add("my-channel", store.Request{Path: "/a", Body: []byte(strings.Repeat("wide ", 400))})
	}
	i.resize(minWidth, minHeight)
	i.press("g", "g", "l")
	for range 40 {
		i.press("j")
	}
	i.assertPosition("r2", 40)
	for _, size := range [][2]int{{200, 50}, {99, 24}, {10, 5}, {100, 24}, {minWidth, minHeight}} {
		i.resize(size[0], size[1])
		i.assertSelected("my-channel", "r2")
	}
}

func TestLargerScreenShowsNoBlankSpaceBelowATallRequest(t *testing.T) {
	i := newReader(t, 100)
	i.press("G")
	i.resize(120, 47)
	i.assertPosition("r1", 61)
}

func (i *inspector) laidOutCount() int { return len(i.model.inspect.layouts.own) }

// The cache is cleared after each message, so this counts before that. Drawing
// shares the cache.
func TestHistoryLaysOutOnlyRequestsNearTheScreen(t *testing.T) {
	i := newInspector(t)
	i.fillWithLargeBodies(10 << 10)
	i.update(storeChangedMsg{})
	i.press("3")
	const limit = 4 // two on the screen and one on each side
	for _, key := range []string{"g", "g", "j", "ctrl+d", "l", "l", "k", "ctrl+u", "G", "k", "h", "h", "r", "a", "a", "[", "2", "h", "l", "l"} {
		i.model.handle(keyPress(key))
		i.screen()
		if got := i.laidOutCount(); got > limit {
			t.Errorf("%d Requests were laid out after %s, want at most %d", got, key, limit)
		}
		i.model.forgetDistantLayouts()
		if got := i.laidOutCount(); got > limit {
			t.Errorf("%d Requests are kept after %s, want at most %d", got, key, limit)
		}
	}
}

func TestLayoutsAreForgottenWhenTheHistoryIsNotDrawn(t *testing.T) {
	i := newInspector(t)
	i.fillWithLargeBodies(1 << 10)
	i.resize(99, 24)
	i.press("2", "g", "g", "3", "j", "2")
	for range 50 {
		i.press("l")
	}
	if got := i.laidOutCount(); got > 4 {
		t.Errorf("%d Requests are kept, want at most 4", got)
	}
}

func TestScrollingDoesNotFormatABodyAgain(t *testing.T) {
	i := newInspector(t)
	i.addLines(200)
	i.press("3")
	i.setRule("my-channel", "GET", "/my-channel/a", 200, `{"next":"body"}`)
	i.press("j")
	i.screen()
	page := i.model.historyPage()
	own, next := &page.layoutOf(0).own[0], &page.layoutOf(0).next[0]
	i.press("j", "ctrl+d", "k")
	i.screen()
	page = i.model.historyPage()
	if &page.layoutOf(0).own[0] != own {
		t.Error("scrolling formatted the body again")
	}
	if &page.layoutOf(0).next[0] != next {
		t.Error("scrolling formatted the next response again")
	}
}
