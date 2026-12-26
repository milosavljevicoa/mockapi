package tui

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"mockapi/store"
)

var firstArrival = time.Date(2026, 12, 26, 14, 0, 0, 0, time.UTC)

// inspector is an app with Requests that arrive one second apart, with the IDs
// r1, r2 and so on.
type inspector struct {
	*app
	arrived int
}

func newInspector(t *testing.T) *inspector {
	t.Helper()
	i := &inspector{app: newAppInNormalMode(t)}
	i.resize(120, 30)
	return i
}

// addWithoutSignal stores a Request without telling the model.
func (i *inspector) addWithoutSignal(slug string, r store.Request) string {
	i.arrived++
	i.store.GetOrCreateChannel(slug)
	r.ID = fmt.Sprintf("r%d", i.arrived)
	r.ChannelSlug = slug
	r.ReceivedAt = firstArrival.Add(time.Duration(i.arrived) * time.Second)
	if r.Method == "" {
		r.Method = "GET"
	}
	r.Path = "/" + slug + r.Path
	i.store.AddRequest(&r)
	return r.ID
}

func (i *inspector) add(slug string, r store.Request) string {
	id := i.addWithoutSignal(slug, r)
	i.update(storeChangedMsg{})
	return id
}

func (i *inspector) receive(slug, path string) string {
	return i.add(slug, store.Request{Path: path})
}

func (i *inspector) assertSelected(slug, id string) {
	i.t.Helper()
	gotSlug, gotID := "", ""
	if channel, ok := i.model.selectedChannel(); ok {
		gotSlug = channel.Slug
	}
	if request, ok := i.model.selectedRequest(); ok {
		gotID = request.ID
	}
	if gotSlug != slug || gotID != id {
		i.t.Errorf("selected %q %q, want %q %q", gotSlug, gotID, slug, id)
	}
}

func (i *inspector) assertFocus(want pane) {
	i.t.Helper()
	if got := i.model.inspect.focus; got != want {
		i.t.Errorf("focus = %d, want %d", got, want)
	}
}

func (i *inspector) assertHides(text string) {
	i.t.Helper()
	if screen := i.screen(); strings.Contains(screen, text) {
		i.t.Errorf("screen shows %q:\n%s", text, screen)
	}
}

func manyLines(n int) []byte {
	var body strings.Builder
	for line := range n {
		fmt.Fprintf(&body, "line-%03d\n", line)
	}
	return []byte(body.String())
}

func TestThreePaneLayout(t *testing.T) {
	i := newInspector(t)
	i.resize(100, 14)
	i.receive("stripe-test", "/x")
	i.add("brave-fox-1234", store.Request{Path: "/users"})
	i.receive("brave-fox-1234", "/health")
	i.add("brave-fox-1234", store.Request{Method: "POST", Path: "/users/123", ContentType: "application/json", Body: []byte(`{"name":"Ana"}`)})
	i.press("gg", "2", "1", "k", "enter")

	received := firstArrival.Add(4 * time.Second).Local().Format("2006-01-02 15:04:05")
	const layout = `
╭ 1 Channels ─────────────────────┬ 3 Request ─────────────────────────────────────────────────────╮
│ > brave-fox-1234                │ POST /brave-fox-1234/users/123                                 │
│   stripe-test                   │ %s                                            │
│                                 │                                                                │
├ 2 Requests ─────────────────────┤ ── Headers ──                                                  │
│ > POST /users/123               │ (no headers)                                                   │
│   GET  /health                  │                                                                │
│   GET  /users                   │ ── Query ──                                                    │
│                                 │ (no query parameters)                                          │
│                                 │                                                                │
│                                 │ ── Body ──                                                     │
╰─────────────────────────────────┴────────────────────────────────────────────────────────────────╯
`
	want := fmt.Sprintf(strings.TrimPrefix(layout, "\n"), received)
	if got := i.screen(); !strings.HasPrefix(got, want) {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFocusedPaneIsMarked(t *testing.T) {
	i := newInspector(t)
	titles := []string{" 1 Channels ", " 2 Requests ", " 3 Request "}
	for focused, key := range []string{"1", "2", "3"} {
		i.press(key)
		for p, title := range titles {
			isMarked := strings.Contains(i.model.View().Content, focusedTitleStyle.Render(title))
			if isMarked != (p == focused) {
				t.Errorf("after %s, title %q marked = %t", key, title, isMarked)
			}
		}
	}
}

func TestNarrowScreenShowsOnlyTheFocusedPane(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/hello")
	i.resize(99, 24)

	titles := []string{"1 Channels", "2 Requests", "3 Request "}
	for focused, key := range []string{"1", "2", "3"} {
		i.press(key)
		for p, title := range titles {
			if p == focused {
				i.assertShows("╭ " + title)
			} else {
				i.assertHides(title)
			}
		}
	}
	i.press("2")
	i.assertShows("╭ 2 Requests")
	i.resize(100, 24)
	for _, title := range titles {
		i.assertShows(title)
	}
}

func TestPaneKeys(t *testing.T) {
	i := newInspector(t)
	for _, step := range []struct {
		key  string
		want pane
	}{
		{"3", paneDetail}, {"2", paneRequests}, {"h", paneRequests}, {"l", paneRequests},
		{"1", paneChannels}, {"enter", paneRequests}, {"enter", paneDetail}, {"enter", paneDetail},
	} {
		i.press(step.key)
		i.assertFocus(step.want)
	}
}

func TestMovingInRequests(t *testing.T) {
	i := newInspector(t)
	for range 50 {
		i.receive("my-channel", "/x")
	}
	halfPage := i.halfPageOf(paneRequests)
	i.press("2", "g", "g")
	i.assertSelected("my-channel", "r50")
	for _, step := range []struct{ keys, want string }{
		{"k", "r50"}, {"j", "r49"}, {"j", "r48"}, {"k", "r49"},
		{"G", "r1"}, {"j", "r1"}, {"k", "r2"},
		{"g", "r2"}, {"x", "r2"}, {"g", "r2"}, {"g", "r50"},
		{"ctrl+d", fmt.Sprintf("r%d", 50-halfPage)}, {"ctrl+u", "r50"}, {"ctrl+u", "r50"},
	} {
		i.press(step.keys)
		i.assertSelected("my-channel", step.want)
		i.assertShows("> GET /x")
	}
}

func (i *inspector) halfPageOf(p pane) int {
	i.t.Helper()
	half := newInspectLayout(i.model.width, i.model.bodyHeight()).paneSizes[p].height / 2
	if half < 2 {
		i.t.Fatalf("half a page is %d rows, too few to tell from j", half)
	}
	return half
}

func TestMovingInChannels(t *testing.T) {
	i := newInspector(t)
	for n := 1; n <= 20; n++ {
		i.receive(fmt.Sprintf("channel-%02d", n), "/x")
	}
	halfPage := i.halfPageOf(paneChannels)
	i.press("1", "g", "g")
	for _, step := range []struct {
		key  string
		want int
	}{
		{"k", 20}, {"j", 19}, {"k", 20}, {"G", 1}, {"j", 1}, {"ctrl+u", 1 + halfPage}, {"ctrl+d", 1},
	} {
		i.press(step.key)
		i.assertSelected(fmt.Sprintf("channel-%02d", step.want), fmt.Sprintf("r%d", step.want))
		i.assertShows(fmt.Sprintf("> channel-%02d", step.want))
	}
}

func TestScrollingDetail(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Path: "/x", Body: manyLines(100)})
	i.press("a")
	halfPage := i.halfPageOf(paneDetail)
	i.press("3")
	top := i.screen()

	i.press("k")
	if i.screen() != top {
		t.Error("k scrolled above the top")
	}
	i.press("j")
	if got := i.model.inspect.selection.detailOffset; got != 1 {
		t.Errorf("offset after j = %d, want 1", got)
	}
	i.press("k", "ctrl+d")
	if got := i.model.inspect.selection.detailOffset; got != halfPage {
		t.Errorf("offset after ctrl-d = %d, want %d", got, halfPage)
	}
	i.press("ctrl+u")
	if i.screen() != top {
		t.Error("ctrl-u did not return to the top")
	}

	i.press("G")
	i.assertShows("line-099")
	bottom := i.screen()
	i.press("j", "ctrl+d")
	if i.screen() != bottom {
		t.Error("Detail scrolled below the end")
	}
	i.press("k", "g", "g")
	if i.screen() != top {
		t.Error("gg did not return to the top")
	}
}

func TestDetailTabs(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{
		Method:  "PUT",
		Path:    "/a",
		Headers: http.Header{"X-Two": {"1", "2"}, "Accept": {"*/*"}},
		Query:   map[string][]string{"z": {"last"}, "a": {"b\nc"}},
		Body:    []byte("the body"),
	})
	i.assertShows("PUT /my-channel/a")
	i.assertShows(firstArrival.Add(time.Second).Local().Format("2006-01-02 15:04:05"))

	for _, step := range []struct {
		key  string
		want []string
	}{
		{"a", []string{"Headers  Query  [Body]  Response", "the body"}},
		{"[", []string{"Headers  [Query]  Body  Response", "a = b␊c", "z = last"}},
		{"[", []string{"[Headers]  Query  Body  Response", "Accept: */*", "X-Two: 1", "X-Two: 2"}},
		{"[", []string{"[Headers]"}},
		{"]", []string{"[Query]"}},
		{"]", []string{"[Body]"}},
		{"]", []string{"Headers  Query  Body  [Response]", "Served Response"}},
		{"]", []string{"[Response]"}},
	} {
		i.press(step.key)
		for _, want := range step.want {
			i.assertShows(want)
		}
	}
}

func TestShowingAllDetailTabs(t *testing.T) {
	i := newInspector(t)
	i.resize(120, 40)
	i.add("my-channel", store.Request{
		Path:         "/x",
		Body:         []byte("the body"),
		Headers:      http.Header{"X-One": {"1"}},
		Query:        map[string][]string{"q": {"two"}},
		ServedStatus: 201,
	})

	screen := i.screen()
	for _, want := range []string{"── Headers ──", "X-One: 1", "── Query ──", "q = two", "── Body ──", "the body", "── Response ──", "201 Created"} {
		_, after, found := strings.Cut(screen, want)
		if !found {
			t.Fatalf("%q is missing or out of order in:\n%s", want, i.screen())
		}
		screen = after
	}

	i.press("a")
	i.assertShows("Headers  Query  [Body]  Response")
	i.assertShows("the body")
	i.assertHides("X-One: 1")

	i.press("a", "[")
	i.assertShows("[Query]")
	i.assertHides("the body")
}

func TestScrollingAllDetailTabs(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Body: manyLines(100)})
	i.press("3")
	i.assertHides("Next matching call")
	i.press("G")
	i.assertShows("Next matching call")
	i.press("a")
	i.assertShows("[Body]")
}

func TestTabKeysLeaveShowingAllAtTheFirstAndLastTab(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.press("[", "[", "a", "[")
	i.assertShows("[Headers]")
	i.press("]", "]", "]", "a", "]")
	i.assertShows("[Response]")
}

func TestEmptyDetailTabs(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "")
	i.press("a")
	for _, want := range []string{"(empty body)", "(no query parameters)", "(no headers)"} {
		i.assertShows(want)
		i.press("[")
	}
}

func TestRawBody(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{ContentType: "application/json", Body: []byte(`{"a":1}`)})
	i.assertShows(`  "a": 1`)
	i.press("r")
	i.assertShows(`{"a":1}`)
	i.press("r")
	i.assertShows(`  "a": 1`)
}

func TestResponseTab(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Path: "/x", ServedStatus: 201, ServedBody: []byte(`"old"`)})
	i.press("]")
	i.assertShows("201 Created")
	i.assertShows(`"old"`)
	i.assertShows("Next matching call: Default Response")
	i.assertShows("200 OK")

	if err := i.store.SetResponseRule("my-channel", "GET", "/my-channel/x", 422, []byte(`{"error":"no"}`)); err != nil {
		t.Fatal(err)
	}
	i.update(storeChangedMsg{})
	i.assertShows("201 Created")
	i.assertShows("Next matching call: Response Rule")
	i.assertShows("422 Unprocessable Entity")
	i.assertShows(`  "error": "no"`)
	i.assertHides("Default Response")

	if err := i.store.SetResponseRule("my-channel", "GET", "/my-channel/x", 204, []byte(`{"never":"sent"}`)); err != nil {
		t.Fatal(err)
	}
	i.assertShows("204 No Content")
	i.assertHides("never")
}

func TestRequestsAreListedWithoutTheSlug(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "")
	i.receive("my-channel", "/")
	i.receive("my-channel", "/my-channel/deep")
	i.receive("my-channel", "/two\nlines")
	i.assertShows("> GET /   ")
	i.assertShows("  GET /   ")
	i.assertShows("  GET /my-channel/deep ")
	i.assertShows("  GET /two␊lines")
}

func TestFilterChannels(t *testing.T) {
	i := newInspector(t)
	i.receive("stripe-test", "/x")
	i.receive("brave-fox", "/x")
	i.assertSelected("stripe-test", "r1")

	i.press("/")
	i.typeText("FO")
	i.assertMode("FILTER")
	i.assertSelected("brave-fox", "r2")
	i.assertShows("1 Channels · /FO")
	i.assertHides("  stripe-test")

	i.typeText("zz")
	i.assertSelected("", "")
	i.assertShows("No Channel matches the filter.")

	i.press("enter")
	i.assertMode("NORMAL")
	i.assertShows("1 Channels · /FOzz")
	i.press("esc")
	i.assertShows("> brave-fox")
	i.assertShows("  stripe-test")
	i.assertHides("/FOzz")
}

func TestFilterRequests(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/users"})
	i.receive("my-channel", "/Health")
	i.receive("my-channel", "/other")

	for filter, want := range map[string]string{"heal": "r2", "post": "r1", "OTHER": "r3"} {
		i.press("2", "/")
		i.typeText(filter)
		i.press("enter")
		i.assertSelected("my-channel", want)
		i.assertShows("· /" + filter)
		if got := len(i.model.visibleRequests()); got != 1 {
			t.Errorf("filter %q shows %d Requests, want 1", filter, got)
		}
		i.press("esc")
	}

	i.press("/")
	i.typeText("my-channel")
	i.assertShows("No Request matches the filter.")
	i.press("esc")
	i.assertHides("No Request matches")
}

func TestEscClearsOnlyTheFocusedFilter(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/users")
	i.press("1", "/", "m", "enter", "2", "/", "u", "enter")
	i.assertShows("1 Channels · /m")
	i.assertShows("2 Requests · /u")

	i.press("3", "esc")
	i.assertShows("1 Channels · /m")
	i.press("2", "esc")
	i.assertShows("1 Channels · /m")
	i.assertHides("2 Requests · /u")
}

func TestFilterDoesNothingInDetail(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.press("3", "/")
	i.assertMode("NORMAL")
}

func TestCancellingAFilterRestoresWhatWasBeingRead(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Path: "/long", Body: manyLines(100)})
	i.receive("other-channel", "/x")
	i.receive("my-channel", "/x")
	i.press("3", "ctrl+d")
	before := i.model.inspect.selection

	i.press("1", "/")
	i.typeText("other")
	i.assertSelected("other-channel", "r2")
	i.press("esc")
	if got := i.model.inspect.selection; got != before {
		t.Errorf("selection = %+v, want %+v", got, before)
	}
	i.assertShows("1 new")
}

func TestReadingIsNotDisturbedByTraffic(t *testing.T) {
	i := newInspector(t)
	reading := i.add("my-channel", store.Request{Path: "/long", Headers: http.Header{"X-Long": {string(manyLines(100))}}})
	i.press("]", "3", "ctrl+d")
	detail := i.detailPane()

	for range 30 {
		i.receive("other-channel", "/noise")
		i.receive("my-channel", "/noise")
	}
	i.assertSelected("my-channel", reading)
	if got := i.detailPane(); got != detail {
		t.Errorf("Detail changed from:\n%s\nto:\n%s", detail, got)
	}
	i.assertShows("> GET /long")
	i.assertShows("30 new")

	i.receive("other-channel", "/noise")
	i.assertShows("> my-channel")
	if rows := i.model.visibleChannels(); rows[0].Slug != "other-channel" {
		t.Error("the Channels did not reorder, so the test proves nothing")
	}
}

func (i *inspector) detailPane() string {
	i.t.Helper()
	var rows []string
	for _, line := range strings.Split(i.screen(), "\n") {
		if cells := strings.Split(line, "│"); len(cells) > 2 {
			rows = append(rows, cells[len(cells)-2])
		}
	}
	return strings.Join(rows, "\n")
}

func TestNewRequestsMarker(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.assertHides(" new")

	i.receive("my-channel", "/b")
	i.receive("other-channel", "/b")
	i.receive("my-channel", "/c")
	i.assertSelected("my-channel", "r1")
	i.assertShows("2 Requests · 2 new")

	i.press("2", "k")
	i.assertShows("2 new")
	i.press("k")
	i.assertHides(" new")
	i.press("j")
	i.assertHides(" new")

	i.receive("my-channel", "/d")
	i.assertShows("1 new")
	i.press("1", "k")
	i.press("G", "g", "g")
	i.assertHides(" new")
}

func TestNewRequestsMarkerClearsWhenTheChannelChanges(t *testing.T) {
	i := newInspector(t)
	i.receive("other-channel", "/x")
	i.press("1")
	i.receive("my-channel", "/a")
	i.press("k")
	i.assertSelected("my-channel", "r2")
	i.receive("my-channel", "/b")
	i.assertShows("1 new")
	i.press("j")
	i.assertSelected("other-channel", "r1")
	i.assertHides(" new")
	i.press("k")
	i.assertSelected("my-channel", "r3")
	i.assertHides(" new")
}

func TestNewRequestsMarkerCountsOnlyMatches(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/users")
	i.press("2", "/")
	i.typeText("users")
	i.press("enter")
	i.receive("my-channel", "/health")
	i.assertHides(" new")
	i.receive("my-channel", "/users")
	i.assertShows("2 Requests · 1 new · /users")
}

func TestRemovedRequestSelectsItsNeighbour(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.receive("my-channel", "/b")
	for range testCap - 2 {
		i.receive("other-channel", "/noise")
	}
	i.assertSelected("my-channel", "r1")

	i.receive("other-channel", "/noise")
	i.assertSelected("my-channel", "r2")

	i.receive("other-channel", "/noise")
	i.assertSelected("my-channel", "")
	i.assertShows("No Requests yet.")

	back := i.receive("my-channel", "/back")
	i.assertSelected("my-channel", back)
	i.assertHides(" new")
}

func TestRemovedRequestWithAFilterSelectsAVisibleNeighbour(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/keep/1")
	i.receive("my-channel", "/hidden")
	i.receive("my-channel", "/keep/2")
	i.press("2", "/")
	i.typeText("keep")
	i.press("enter", "G")
	i.assertSelected("my-channel", "r1")
	for range testCap - 2 {
		i.receive("other-channel", "/noise")
	}
	i.assertSelected("my-channel", "r3")
}

func TestFirstArrivalIsSelected(t *testing.T) {
	i := newInspector(t)
	i.assertSelected("", "")
	i.addWithoutSignal("first-channel", store.Request{})
	time.Sleep(time.Millisecond) // the store orders Channels by creation time
	i.addWithoutSignal("other-channel", store.Request{})
	i.addWithoutSignal("first-channel", store.Request{})
	i.update(storeChangedMsg{})

	i.assertSelected("first-channel", "r1")
	i.assertShows("1 new")
}

func TestEmptyPanesSayWhatToDo(t *testing.T) {
	i := newInspector(t)
	i.assertShows("No Channels yet.")
	i.assertShows(":start")
	i.assertShows("Select a Channel to see its")
	i.assertShows("Select a Request to see its details.")

	port := freePort(t)
	i.runCommand(fmt.Sprintf("start %d", port))
	i.assertShows(fmt.Sprintf("curl localhost:%d/my-channel", port))

	if _, err := i.store.CreateChannel("new-one"); err != nil {
		t.Fatal(err)
	}
	i.update(storeChangedMsg{})
	i.assertSelected("new-one", "")
	i.assertShows("No Requests yet.")
	i.assertShows(fmt.Sprintf("curl localhost:%d/new-one", port))
	i.press("1", "j", "2", "j", "G", "3", "j", "G", "ctrl+d")
}

func TestOpenRequest(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.receive("other-channel", "/b")
	i.receive("other-channel", "/c")
	i.press("1", "/", "m", "enter", "2", "/", "a", "enter")
	i.model.view = viewWatch

	i.update(openRequestMsg{slug: "other-channel", id: "r2"})
	if i.model.view != viewInspect {
		t.Error("the Inspect View is not open")
	}
	i.assertSelected("other-channel", "r2")
	i.assertFocus(paneDetail)
	i.assertShows("GET /other-channel/b")
	i.assertShows("┬ 3 Request ")
	i.assertHides("· /")
}

func TestOpenRequestKeepsFiltersThatShowIt(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.receive("my-channel", "/ab")
	i.press("1", "/", "m", "enter", "2", "/", "a", "enter")
	i.update(openRequestMsg{slug: "my-channel", id: "r1"})
	i.assertSelected("my-channel", "r1")
	i.assertShows("1 Channels · /m")
	i.assertShows("2 Requests · 1 new · /a")
}

func TestOpenRemovedRequestChangesNothing(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.press("1", "/", "m", "enter")
	i.model.view = viewWatch
	before := i.model.inspect

	i.update(openRequestMsg{slug: "my-channel", id: "gone"})
	i.assertNotice("no longer exists", true)
	if i.model.view != viewWatch || i.model.inspect != before {
		t.Error("the view or its state changed")
	}
}

func TestInspectKeysDoNothingInTheWatchView(t *testing.T) {
	i := newInspector(t)
	i.model.view = viewWatch
	i.press("3")
	i.assertFocus(paneChannels)
}

func TestBordersHoldWithWideAndHostileText(t *testing.T) {
	const hostile = "世界👩‍💻❤️👍🏽🇷🇸e\u0301क्षत्रिय\x1b[2J\x1b]0;x\x07\r\n\t\x00\x9b\xff\u202e\u200d"
	text := strings.Repeat(hostile, 30)

	for _, method := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		i := newInspector(t)
		if method == ansi.GraphemeWidth {
			i.update(tea.ModeReportMsg{Mode: ansi.ModeUnicodeCore, Value: ansi.ModeReset})
		}
		for range 3 {
			i.add("my-channel", store.Request{
				Method:      strings.Repeat("LONG", 20),
				Path:        "/" + text,
				Headers:     http.Header{"X-" + text: {text}},
				Query:       map[string][]string{text: {text}},
				Body:        []byte(text),
				ServedBody:  []byte(text),
				ContentType: "text/plain",
			})
		}
		i.press("2", "/")
		i.finish(i.update(tea.PasteMsg{Content: "世"}))
		i.press("enter")

		for _, width := range []int{120, 100, 99, 40} {
			i.resize(width, 24)
			for _, focus := range []string{"1", "2", "3"} {
				for range tabCount {
					i.press("]")
					i.assertBorders(method, focus)
				}
				i.press(focus, "[", "[", "[")
				i.press("ctrl+d")
				i.assertBorders(method, focus)
			}
		}
	}
}

// assertBorders checks that each row ends with a border in the last column, and
// that wide screens have the middle border in the same column in every row.
func (i *inspector) assertBorders(method ansi.Method, focus string) {
	i.t.Helper()
	width := i.model.width
	rows := strings.Split(i.screen(), "\n")
	if len(rows) != i.model.height {
		i.t.Errorf("%d rows, want %d", len(rows), i.model.height)
	}
	for n, row := range rows[:i.model.bodyHeight()] {
		row = strings.TrimRight(row, " ")
		if got := method.StringWidth(row); got != width || !strings.ContainsAny(row[len(row)-len("│"):], "╮│╯") {
			i.t.Errorf("width %d, focus %s, row %d ends at column %d: %q", width, focus, n, got, row)
		}
		if width < minThreePaneWidth {
			continue
		}
		left := newInspectLayout(width, i.model.bodyHeight()).paneSizes[paneChannels].width
		if !hasBorderAt(method, row, left+1) {
			i.t.Errorf("width %d, row %d has no border in column %d: %q", width, n, left+1, row)
		}
	}
	if strings.ContainsAny(i.screen(), "\x1b\x07\x00\r\t") {
		i.t.Error("control characters reached the screen")
	}
}

func hasBorderAt(method ansi.Method, row string, column int) bool {
	for index, r := range row {
		if strings.ContainsRune("┬│┤┴", r) && method.StringWidth(row[:index]) == column {
			return true
		}
	}
	return false
}

func TestLargeBodyIsFormattedOnce(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Body: manyLines(1000)})
	i.press("3")
	i.screen()
	first := &i.model.inspect.bodyLines.lines[0]
	i.press("j", "j")
	i.screen()
	if &i.model.inspect.bodyLines.lines[0] != first {
		t.Error("scrolling formatted the body again")
	}
}
