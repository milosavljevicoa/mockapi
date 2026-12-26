package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"mockapi/server"
	"mockapi/store"
)

// newWatcher opens the Watch View with room for 28 lines of entries.
func newWatcher(t *testing.T) *inspector {
	t.Helper()
	i := newInspector(t)
	i.resize(120, 31)
	i.press("w")
	return i
}

func (i *inspector) reject(path, body string) string {
	id := i.rejectWithoutSignal(path, body)
	i.update(storeChangedMsg{})
	return id
}

func (i *inspector) rejectWithoutSignal(path, body string) string {
	i.arrived++
	id := fmt.Sprintf("r%d", i.arrived)
	i.store.AddRejected(&store.RejectedRequest{
		ID:         id,
		ReceivedAt: firstArrival.Add(time.Duration(i.arrived) * time.Second),
		Method:     "GET",
		Path:       path,
		Body:       []byte(body),
	})
	return id
}

func (i *inspector) receiveMany(count int) {
	for range count {
		i.receive("my-channel", fmt.Sprintf("/%03d", i.arrived+1))
	}
}

func (i *inspector) selectedWatchID() string {
	page := i.model.watchPage()
	if len(page.entries) == 0 {
		return ""
	}
	return i.model.watchPosition(page).id
}

func (i *inspector) assertWatchSelected(want string) {
	i.t.Helper()
	if got := i.selectedWatchID(); got != want {
		i.t.Errorf("selected entry = %q, want %q", got, want)
	}
}

func (i *inspector) assertFollowing(want bool) {
	i.t.Helper()
	if got := !i.model.watch.isPaused; got != want {
		i.t.Errorf("following = %t, want %t", got, want)
	}
}

// stream returns the lines between the title and the status bar, without the
// bar that marks the selected entry.
func (i *inspector) stream() string {
	lines := strings.Split(strings.ReplaceAll(i.screen(), "▌", " "), "\n")
	return strings.Join(lines[1:len(lines)-2], "\n")
}

func (i *inspector) assertStreamIs(want, after string) {
	i.t.Helper()
	if got := i.stream(); got != want {
		i.t.Errorf("the content moved after %s:\n%s\nwant:\n%s", after, got, want)
	}
}

func arrivalTime(n int) string {
	return firstArrival.Add(time.Duration(n) * time.Second).Local().Format("15:04:05")
}

func TestWatchViewShowsAllChannelsInOrderOfArrival(t *testing.T) {
	i := newWatcher(t)
	i.resize(60, 14)
	i.add("brave-fox-1234", store.Request{
		Method: "POST", Path: "/users/123", ContentType: "application/json", Body: []byte(`{"name":"Ana"}`), ServedStatus: 200,
	})
	i.reject("/API/users", "x")
	i.add("stripe-test", store.Request{Path: "/health", ServedStatus: 422})

	row := func(n int, target string, status int) string {
		return fmt.Sprintf("  %s  %-43s  %d", arrivalTime(n), target, status)
	}
	indent := strings.Repeat(" ", watchMarkerWidth+watchIndentWidth)
	want := strings.Join([]string{
		"─ Watch View " + strings.Repeat("─", 47),
		row(1, "POST /brave-fox-1234/users/123", 200),
		indent + "{",
		indent + `  "name": "Ana"`,
		indent + "}",
		row(2, "GET  /API/users", 400),
		indent + "x",
		strings.Replace(row(3, "GET  /stripe-test/health", 422), " ", "▌", 1),
	}, "\n")

	var got []string
	for _, line := range strings.Split(i.screen(), "\n")[:8] {
		got = append(got, strings.TrimRight(line, " "))
	}
	if screen := strings.Join(got, "\n"); screen != want {
		t.Errorf("got:\n%s\nwant:\n%s", screen, want)
	}
}

func TestSwitchingViewsKeepsTheirState(t *testing.T) {
	i := newWatcher(t)
	i.receiveMany(60)
	i.press("w")
	i.assertShows("1 Channels")
	i.press("2", "g", "g", "j", "j")
	i.assertSelected("my-channel", "r58")

	i.press("w", "/", "0", "enter", "k", "k", "ctrl+u")
	selected, stream := i.selectedWatchID(), i.stream()
	i.press("w")
	i.assertSelected("my-channel", "r58")
	i.assertFocus(paneRequests)
	i.model.setNotice(strings.Repeat("long notice ", 50), true)
	i.receiveMany(1)
	i.press("w")
	i.assertWatchSelected(selected)
	i.assertStreamIs(stream, "switching views")
	i.assertShows("paused · 1 new · /0")
}

func TestWatchCutsLongBodies(t *testing.T) {
	for lines, want := range map[int]string{20: "", 21: "… 1 more line", 100: "… 80 more lines"} {
		i := newWatcher(t)
		i.add("my-channel", store.Request{Body: manyLines(lines)})
		i.assertShows("line-019")
		i.assertHides("line-020")
		if want == "" {
			i.assertHides(" more line")
		} else {
			i.assertShows(want)
		}
	}
}

func TestWatchCountsWrappedLines(t *testing.T) {
	i := newWatcher(t)
	i.resize(60, 31)
	i.add("my-channel", store.Request{Body: []byte(strings.Repeat("x", (60-watchMarkerWidth-watchIndentWidth)*25))})
	i.assertShows("… 5 more lines")
	i.resize(100, 31)
	i.assertHides("more line")
}

func TestRejectedRequestsAreDimmed(t *testing.T) {
	i := newWatcher(t)
	i.reject("/API/users", "rejected body")
	i.receive("my-channel", "/ok")

	page := i.model.watchPage()
	for _, e := range page.entries {
		for _, line := range e.layoutFor(page.layout).lines {
			text := strings.TrimLeft(ansi.Strip(line), " ")
			if isDimmed := strings.Contains(line, mutedStyle.Render(text)); isDimmed != e.isRejected() {
				t.Errorf("%q dimmed = %t", text, isDimmed)
			}
		}
	}
}

func TestWatchFollowsTheNewestEntry(t *testing.T) {
	i := newWatcher(t)
	for n := 1; n <= 60; n++ {
		id := i.add("my-channel", store.Request{Path: fmt.Sprintf("/%03d", n), Body: manyLines(n % 25)})
		i.assertFollowing(true)
		i.assertWatchSelected(id)
		i.assertShows(fmt.Sprintf("/my-channel/%03d", n))
	}
	i.press("j", "ctrl+d")
	i.assertFollowing(true)
}

func TestFollowingShowsTheStartOfAnEntryTallerThanTheScreen(t *testing.T) {
	i := newWatcher(t)
	i.resize(80, 14)
	i.receive("my-channel", "/before")
	id := i.add("my-channel", store.Request{Path: "/tall", Body: manyLines(30)})
	i.assertShows("/my-channel/tall")
	i.assertHides("more lines")

	i.press("ctrl+d", "ctrl+d", "ctrl+d")
	i.assertFollowing(false)
	i.assertWatchSelected(id)
	i.assertShows("… 10 more lines")
	i.press("ctrl+u", "ctrl+u", "ctrl+u", "ctrl+u")
	i.assertShows("/my-channel/before")
	i.assertWatchSelected("r1")
}

func TestMovingUpPausesAndGResumes(t *testing.T) {
	for _, keys := range [][]string{{"k"}, {"g", "g"}, {"ctrl+u"}} {
		i := newWatcher(t)
		i.receiveMany(50)
		i.press(keys...)
		i.assertFollowing(false)
		i.assertShows("paused")
		i.assertHides(" new")

		selected, stream := i.selectedWatchID(), i.stream()
		i.receiveMany(2)
		i.reject("/BAD", "")
		i.assertShows("paused · 3 new")
		i.assertWatchSelected(selected)
		i.assertStreamIs(stream, "new entries")

		i.press("G")
		i.assertFollowing(true)
		i.assertWatchSelected("r53")
		i.assertHides(" new")
		i.assertHides("paused")
		i.receiveMany(1)
		i.assertWatchSelected("r54")
	}
}

func TestPausedContentStaysStillWhenHiddenEntriesAreEvicted(t *testing.T) {
	i := newWatcher(t)
	i.receiveMany(testCap)
	i.press("k", "k")
	stream := i.stream()
	i.receiveMany(50)
	i.assertStreamIs(stream, "evicting entries above the screen")
	i.assertShows("50 new")
}

func TestMarkerCountsOnlyMatchingEntriesTheStoreHolds(t *testing.T) {
	i := newWatcher(t)
	i.receive("my-channel", "/first")
	i.press("k")
	i.receive("my-channel", "/keep")
	i.receive("other-channel", "/keep")
	i.receive("my-channel", "/other")
	i.assertShows("3 new")
	i.press("/")
	i.typeText("keep")
	i.assertShows("2 new · /keep")
	i.store.ClearRequests("other-channel")
	i.update(storeChangedMsg{})
	i.assertShows("1 new")
}

func TestMovingBetweenWatchEntries(t *testing.T) {
	i := newWatcher(t)
	for n := 1; n <= 40; n++ {
		i.add("my-channel", store.Request{Path: fmt.Sprintf("/%03d", n), Body: manyLines(n % 25)})
	}
	i.press("g", "g")
	for n := 1; n <= 40; n++ {
		i.assertWatchSelected(fmt.Sprintf("r%d", n))
		i.assertShows(fmt.Sprintf("/my-channel/%03d", n))
		i.press("j")
	}
	i.assertWatchSelected("r40")
	for n := 40; n >= 1; n-- {
		i.assertWatchSelected(fmt.Sprintf("r%d", n))
		i.assertShows(fmt.Sprintf("/my-channel/%03d", n))
		i.press("k")
	}
	i.assertWatchSelected("r1")
}

func TestScrollingTheWatchViewHalfAPage(t *testing.T) {
	i := newWatcher(t)
	i.receiveMany(60)
	i.press("g", "g")
	top := i.stream()
	half := i.model.watchPage().height / 2

	i.press("ctrl+d")
	i.assertWatchSelected(fmt.Sprintf("r%d", 1+half))
	if first, _, _ := strings.Cut(i.stream(), "\n"); !strings.Contains(first, fmt.Sprintf("/%03d", 1+half)) {
		t.Errorf("first line after ctrl-d: %q", first)
	}
	i.press("ctrl+u")
	i.assertStreamIs(top, "ctrl-d and ctrl-u")

	for range 10 {
		i.press("ctrl+d")
	}
	i.assertWatchSelected("r60")
	for range 10 {
		i.press("ctrl+u")
	}
	i.assertWatchSelected("r1")
	i.assertStreamIs(top, "returning to the top")
}

func TestEnterOpensTheRequest(t *testing.T) {
	i := newWatcher(t)
	i.receive("first-channel", "/a")
	id := i.receive("second-channel", "/b")
	i.receive("first-channel", "/c")
	i.press("k", "enter")

	if i.model.view != viewInspect {
		t.Fatal("enter did not open the Inspect View")
	}
	i.assertSelected("second-channel", id)
	i.assertFocus(paneDetail)
	i.press("w")
	i.assertWatchSelected(id)
}

func TestEnterOnARejectedRequestShowsANotice(t *testing.T) {
	i := newWatcher(t)
	i.receive("my-channel", "/a")
	i.reject("/API/users", "")
	i.press("enter")
	i.assertNotice("nothing to open", false)
	if i.model.view != viewWatch {
		t.Error("enter left the Watch View")
	}
}

func TestWatchFilter(t *testing.T) {
	i := newWatcher(t)
	hidden := append(manyLines(50), []byte("Needle")...)
	byBody := i.add("one-channel", store.Request{Path: "/a", Body: hidden})
	byPath := i.add("two-channel", store.Request{Path: "/Orders"})
	byMethod := i.add("two-channel", store.Request{Method: "DELETE", Path: "/b"})
	byShownText := i.add("one-channel", store.Request{Body: []byte(`{"name":"Ana"}`)})
	rejected := i.reject("/API/users", "")

	for filter, want := range map[string][]string{
		"nEEDLE":        {byBody},
		"orders":        {byPath},
		"delete":        {byMethod},
		"TWO-chan":      {byPath, byMethod},
		`"name": "ana"`: {byShownText},
		`"name":"ana"`:  {byShownText},
		"/api/":         {rejected},
		"absent":        nil,
	} {
		t.Run(filter, func(t *testing.T) {
			i.press("/")
			i.typeText(filter)
			i.assertMode("FILTER")
			var got []string
			for _, e := range i.model.watchPage().entries {
				got = append(got, e.id)
			}
			if fmt.Sprint(got) != fmt.Sprint(want) {
				t.Errorf("entries = %v, want %v", got, want)
			}
			if want == nil {
				i.assertShows("No Request matches the filter")
			}
			i.press("esc")
			i.assertMode("NORMAL")
			if count := len(i.model.watchPage().entries); count != 5 {
				t.Errorf("%d entries after esc, want 5", count)
			}
		})
	}
}

func TestWatchFilterStaysAfterEnterUntilEsc(t *testing.T) {
	i := newWatcher(t)
	i.receive("my-channel", "/apple")
	i.receive("my-channel", "/pear")
	i.press("/")
	i.typeText("applex")
	i.press("ctrl+h", "enter")
	i.assertShows("· /apple")
	i.assertHides("/pear")
	i.assertWatchSelected("r1")

	i.receive("my-channel", "/apple2")
	i.assertWatchSelected("r3")
	i.press("esc")
	i.assertShows("/pear")
}

func TestWatchFilterReturnsToThePausedSelection(t *testing.T) {
	i := newWatcher(t)
	i.receiveMany(50)
	i.press("k", "k", "/")
	i.typeText("010")
	i.assertWatchSelected("r10")
	i.press("esc")
	i.assertWatchSelected("r48")
	i.assertFollowing(false)
}

func TestSelectionMovesToTheNearestNeighbourOfARemovedEntry(t *testing.T) {
	newPausedAt := func(t *testing.T, slugs []string, moves int) *inspector {
		i := newWatcher(t)
		for _, slug := range slugs {
			i.receive(slug, "/x")
		}
		i.press("g", "g")
		for range moves {
			i.press("j")
		}
		return i
	}
	t.Run("cleared Channel", func(t *testing.T) {
		i := newPausedAt(t, []string{"aaa", "bbb", "ccc"}, 1)
		i.store.ClearRequests("bbb")
		i.update(storeChangedMsg{})
		i.assertWatchSelected("r3")
		i.assertHides("/bbb/x")
	})
	t.Run("cleared Channel at the end, while hidden", func(t *testing.T) {
		i := newPausedAt(t, []string{"aaa", "bbb", "ccc"}, 2)
		i.press("w")
		i.store.ClearRequests("ccc")
		i.update(storeChangedMsg{})
		i.receive("ddd", "/x")
		i.press("w")
		i.assertWatchSelected("r2")
	})
	t.Run("Cap", func(t *testing.T) {
		i := newPausedAt(t, []string{"aaa", "bbb", "ccc"}, 1)
		i.receiveMany(testCap - 1)
		i.assertWatchSelected("r3")
		i.assertHides("/bbb/x")
		i.assertShows("/ccc/x")
	})
}

func TestEmptyWatchViewHints(t *testing.T) {
	i := newWatcher(t)
	i.assertShows("The server is stopped. Type :start")
	i.press("j", "k", "g", "g", "G", "ctrl+d", "ctrl+u", "enter", "esc")
	i.assertFollowing(true)

	port := freePort(t)
	i.runCommand(fmt.Sprintf("start %d", port))
	i.assertShows(fmt.Sprintf("curl localhost:%d/my-channel", port))
}

func TestHelpListsTheWatchKeys(t *testing.T) {
	i := newWatcher(t)
	i.resize(100, 90)
	i.press("?")
	for _, want := range []string{
		"w                Switch between the Inspect View and the Watch View",
		"Newest entry, and follow new ones",
		"Open the selected Request in the Inspect View",
		"Filter by Slug, method, path or body",
	} {
		i.assertShows(want)
	}
}

func TestWatchViewIgnoresInspectActions(t *testing.T) {
	i := newWatcher(t)
	i.add("my-channel", store.Request{Path: "/a", Body: []byte("x")})
	i.press("y", "Y", "e", "D", "d", "d", "n")
	i.assertNothingCopied()
	i.assertMode("NORMAL")
}

// fillWithLargeBodies stores 200 entries with bodies of the given size.
func (i *inspector) fillWithLargeBodies(size int) {
	item := `{"id":12345,"name":"some text 世界"},`
	body := "[" + strings.Repeat(item, size/len(item)) + "0]"
	for range 100 {
		i.addWithoutSignal("my-channel", store.Request{Method: "POST", ContentType: "application/json", Body: []byte(body)})
		i.rejectWithoutSignal("/BAD", body)
	}
}

// Laying out large bodies is what takes time, so this checks how many are laid
// out instead of the time, which depends on the machine. See BenchmarkWatchView.
func TestWatchViewLaysOutOnlyEntriesNearTheScreen(t *testing.T) {
	i := newInspector(t)
	i.fillWithLargeBodies(100 << 10)
	i.press("w")
	i.assertShows("more lines")
	i.press("k", "k", "ctrl+u")

	entries := i.model.watchPage().entries
	if len(entries) != 200 {
		t.Errorf("%d entries, want 200", len(entries))
	}
	laidOut := 0
	for _, e := range entries {
		if e.layout.lines != nil {
			laidOut++
		}
	}
	const limit = 10
	if laidOut > limit {
		t.Errorf("%d entries were laid out, want at most %d", laidOut, limit)
	}
}

func BenchmarkWatchView(b *testing.B) {
	for _, size := range []int{100 << 10, 1 << 20} {
		st := store.New(testCap)
		i := &inspector{app: &app{store: st, model: New(st, server.New(st))}}
		i.fillWithLargeBodies(size)
		b.Run(fmt.Sprintf("open/%dKB", size>>10), func(b *testing.B) {
			for b.Loop() {
				i.model.watch.entries.byID = nil
				i.model.watchBody(120, 40)
			}
		})
		b.Run(fmt.Sprintf("redraw/%dKB", size>>10), func(b *testing.B) {
			for b.Loop() {
				i.model.watchBody(120, 40)
			}
		})
		b.Run(fmt.Sprintf("first filter key, no match/%dKB", size>>10), func(b *testing.B) {
			for b.Loop() {
				i.model.watch.entries.byID = nil
				i.model.watch.filter = "absent"
				i.model.watchPage()
			}
			i.model.watch.filter = ""
		})
	}
}
