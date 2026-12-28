package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"mockapi/store"
)

// endpointRows returns the rows of the second pane on a wide screen.
func (i *inspector) endpointRows() []string {
	i.t.Helper()
	size := newInspectLayout(i.model.width, i.model.bodyHeight()).paneSizes[paneEndpoints]
	var rows []string
	for _, line := range i.model.endpointLines(size) {
		rows = append(rows, strings.TrimRight(ansi.Strip(line), " "))
	}
	return rows
}

func (i *inspector) assertEndpointRows(want ...string) {
	i.t.Helper()
	if got := strings.Join(i.endpointRows(), "\n"); got != strings.Join(want, "\n") {
		i.t.Errorf("Endpoints:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
}

func (i *inspector) receiveTimes(count int, slug, path string) {
	for range count {
		i.receive(slug, path)
	}
}

func TestRequestsAreGroupedByMethodAndPath(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Query: map[string][]string{"x": {"1"}}})
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Query: map[string][]string{"x": {"2"}}})
	i.add("my-channel", store.Request{Method: "GET", Path: "/a"})
	i.add("my-channel", store.Request{Method: "POST", Path: "/a"})
	i.add("other-channel", store.Request{Method: "POST", Path: "/a"})
	i.assertEndpointRows(
		"> POST /a   3  +2",
		"  GET  /a   1  +1",
	)
}

func TestCountsAreAligned(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(37, "my-channel", "/ping")
	i.receive("other-channel", "/x")
	i.press("1", "k", "j")
	i.receiveTimes(3, "my-channel", "/ping")
	for range 12 {
		i.add("my-channel", store.Request{Method: "POST", Path: "/users/1"})
	}
	i.press("2", "k")
	i.assertSelected("my-channel", "r53")
	i.assertEndpointRows(
		"> POST /users/1   12",
		"  GET  /ping      40  +3",
	)
}

func TestSelectionStaysWhenRowsMove(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/a")
	i.press("2", "h")
	i.assertSelected("my-channel", "r2")
	i.assertEndpointRows("> GET /a   3  +2")

	i.receive("my-channel", "/b")
	i.assertSelected("my-channel", "r2")
	i.assertEndpointRows("  GET /b   1  +1", "> GET /a   3  +2")

	i.receive("my-channel", "/a")
	i.assertSelected("my-channel", "r2")
	i.assertEndpointRows("> GET /a   4  +3", "  GET /b   1  +1")
}

func TestMovingToAnEndpointSelectsItsNewestRequest(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/old")
	i.receiveTimes(3, "my-channel", "/new")
	i.press("2", "k")
	i.assertSelected("my-channel", "r6")

	i.press("l")
	for _, key := range []string{"k", "ctrl+u"} {
		i.press(key)
		i.assertSelected("my-channel", "r5")
	}
	i.press("g", "g")
	i.assertSelected("my-channel", "r5")

	i.press("j")
	i.assertSelected("my-channel", "r3")
	i.press("l", "j", "G")
	i.assertSelected("my-channel", "r2")
	i.press("k")
	i.assertSelected("my-channel", "r6")
}

func TestSteppingInHistory(t *testing.T) {
	for _, pane := range []string{"2", "3"} {
		i := newInspector(t)
		i.receive("my-channel", "/a")
		i.receive("my-channel", "/noise")
		i.receive("my-channel", "/a")
		i.receive("my-channel", "/a")
		i.press(pane)
		for _, step := range []struct {
			key, want string
			position  int
		}{
			{"l", "r1", 3}, {"h", "r3", 2}, {"h", "r4", 1}, {"h", "r4", 1}, {"l", "r3", 2}, {"l", "r1", 3},
		} {
			i.press(step.key)
			i.assertSelected("my-channel", step.want)
			i.assertShows(fmt.Sprintf("3 History · %d of 3 · ", step.position))
		}
	}
}

func TestSteppingDoesNothingInChannels(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/a")
	i.press("2", "h", "1", "h")
	i.assertSelected("my-channel", "r2")
	i.press("l")
	i.assertSelected("my-channel", "r2")
}

func TestSteppingWithNothingSelected(t *testing.T) {
	i := newInspector(t)
	i.press("2", "h", "l", "3", "h", "l")
	i.assertSelected("", "")
	i.assertShows("┬ 3 History ─")
}

func TestHistoryTitleShowsTheLocalTime(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	request, _ := i.model.selectedRequest()
	i.assertShows("3 History · 1 of 1 · " + request.ReceivedAt.Local().Format("15:04:05") + " ")
}

func TestNewCountsClearWhenTheNewestRequestIsViewed(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.receiveTimes(2, "my-channel", "/a")
	i.receiveTimes(2, "my-channel", "/b")
	i.assertShows("2 Endpoints · 4 new")

	i.press("2", "h")
	i.assertEndpointRows("  GET /b   2  +2", "> GET /a   3  +2")
	i.press("h")
	i.assertEndpointRows("  GET /b   2  +2", "> GET /a   3")
	i.press("k")
	i.assertEndpointRows("> GET /b   2", "  GET /a   3")
	i.assertHides(" new ")

	i.receive("my-channel", "/b")
	i.press("k")
	i.assertEndpointRows("> GET /b   3  +1", "  GET /a   3")
}

func TestSelectingAnotherChannelClearsEveryCount(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/a")
	i.receiveTimes(2, "my-channel", "/a")
	i.receive("my-channel", "/b")
	i.receive("other-channel", "/x")
	i.receive("other-channel", "/y")
	i.press("1", "k")
	i.assertEndpointRows("> GET /y   1", "  GET /x   1")
	i.press("j")
	i.assertSelected("my-channel", "r4")
	i.assertEndpointRows("> GET /b   1", "  GET /a   3")
}

func TestRemovedRequestsAreNotCounted(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/seen")
	i.receiveTimes(3, "my-channel", "/a")
	i.receiveTimes(testCap-4, "my-channel", "/seen")
	i.press("2", "g", "g", "h")
	i.receiveTimes(3, "other-channel", "/noise")
	i.assertEndpointRows("> GET /seen   96  +96", "  GET /a       1   +1")
}

func TestCountsSurviveTheRemovalOfTheLastSeenRequest(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/seen")
	i.receive("my-channel", "/reading")
	i.press("2", "k", "j", "k")
	i.receiveTimes(2, "my-channel", "/seen")
	i.receiveTimes(testCap-3, "my-channel", "/reading")
	i.assertEndpointRows("> GET /reading   98  +97", "  GET /seen       2   +2")
}

func TestTotalCountsOnlyMatchingEndpoints(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/users")
	i.receiveTimes(2, "my-channel", "/health")
	i.receive("my-channel", "/users")
	i.assertShows("2 Endpoints · 3 new ")
	i.press("2", "/")
	i.typeText("user")
	i.press("enter")
	i.assertShows("2 Endpoints · 1 new · /user ")
}

func TestRemovedRequestSelectsTheOldestOneLeft(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/a")
	i.receiveTimes(testCap-3, "my-channel", "/b")
	i.assertSelected("my-channel", "r1")
	i.receive("my-channel", "/b")
	i.assertSelected("my-channel", "r2")
	i.assertShows("3 History · 2 of 2 · ")
	i.assertEndpointRows("  GET /b   98  +98", "> GET /a    2   +2")
}

func TestRemovedEndpointSelectsTheLastRow(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/gone")
	i.receiveTimes(2, "my-channel", "/last")
	i.receiveTimes(testCap-3, "my-channel", "/first")
	i.assertSelected("my-channel", "r1")
	i.receive("my-channel", "/first")
	i.assertSelected("my-channel", "r3")
	i.assertEndpointRows("  GET /first   98  +98", "> GET /last     2")
}

func TestSeveralArrivalsInOneSignalCountAsNewAfterTheFirst(t *testing.T) {
	i := newInspector(t)
	i.addWithoutSignal("my-channel", store.Request{Path: "/a"})
	i.addWithoutSignal("my-channel", store.Request{Path: "/b"})
	i.addWithoutSignal("my-channel", store.Request{Path: "/a"})
	i.update(storeChangedMsg{})
	i.assertSelected("my-channel", "r1")
	i.assertEndpointRows("> GET /a   2  +1", "  GET /b   1  +1")
}

func TestCancellingAFilterRestoresTheEndpointAndRequest(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/a")
	i.receiveTimes(2, "my-channel", "/b")
	i.press("2", "h")
	before := i.model.inspect.selection

	i.press("/")
	i.typeText("GET")
	i.assertSelected("my-channel", "r2")
	i.replaceInput("/B")
	i.assertSelected("my-channel", "r5")
	i.assertEndpointRows("> GET /b   2")
	i.press("esc")
	if got := i.model.inspect.selection; got != before {
		t.Errorf("selection = %+v, want %+v", got, before)
	}
	i.assertEndpointRows("  GET /b   2  +2", "> GET /a   3  +2")
}

func TestCancellingAFilterAfterTheRequestWasRemoved(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(2, "my-channel", "/a")
	i.receiveTimes(testCap-2, "my-channel", "/b")
	i.assertSelected("my-channel", "r1")
	i.press("2", "/", "b")
	i.receive("my-channel", "/b")
	i.press("esc")
	i.assertSelected("my-channel", "r2")
}

func TestCancellingAFilterKeepsTheFirstArrival(t *testing.T) {
	for _, pane := range []string{"1", "2"} {
		i := newInspector(t)
		i.press(pane, "/")
		i.receive("my-channel", "/a")
		i.receive("my-channel", "/b")
		i.press("m", "esc")
		i.assertSelected("my-channel", "r1")
		i.assertShows("1 new")
	}
}

func TestCancellingAChannelFilterReturnsToAnEmptyChannel(t *testing.T) {
	i := newInspector(t)
	i.receive("other-channel", "/x")
	i.runCommand("new my-channel")
	i.press("1", "/")
	i.typeText("other")
	i.assertSelected("other-channel", "r1")
	i.press("esc")
	i.assertSelected("my-channel", "")
}

func TestOpeningAnOlderRequestFromTheWatchView(t *testing.T) {
	i := newInspector(t)
	i.receiveTimes(3, "my-channel", "/a")
	i.receive("my-channel", "/b")
	i.press("2", "/", "b", "enter", "w", "k", "k", "enter")
	i.assertSelected("my-channel", "r2")
	i.assertFocus(paneHistory)
	i.assertShows("3 History · 2 of 3 · ")
	i.assertHides("· /b")
	i.assertEndpointRows("  GET /b   1", "> GET /a   3  +2")
}

func TestActionsUseTheSelectedEndpointAndRequest(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Body: []byte("older")})
	i.add("my-channel", store.Request{Method: "POST", Path: "/a", Body: []byte("newer")})
	i.receive("my-channel", "/b")
	i.press("2", "Y")
	i.assertCopied("older")

	i.press("e")
	i.assertShows("Response Rule for POST /my-channel/a")
	i.press("ctrl+s")
	if !i.store.HasResponseRule("my-channel", "POST", "/my-channel/a") {
		t.Fatal("e did not edit the rule of the selected Endpoint")
	}
	i.press("D", "y")
	if i.store.HasResponseRule("my-channel", "POST", "/my-channel/a") {
		t.Error("D did not delete the rule of the selected Endpoint")
	}
}

func TestCountsStayVisibleNextToLongPaths(t *testing.T) {
	for _, method := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		for _, path := range []string{"/" + strings.Repeat("long", 50), "/" + strings.Repeat("世界👩‍💻❤️", 30)} {
			i := newInspector(t)
			if method == ansi.GraphemeWidth {
				i.update(tea.ModeReportMsg{Mode: ansi.ModeUnicodeCore, Value: ansi.ModeReset})
			}
			i.receive("my-channel", "/short")
			i.receiveTimes(12, "my-channel", path)
			for _, width := range []int{100, 99, 40} {
				i.resize(width, 24)
				for _, focus := range []string{"1", "2", "3"} {
					i.press(focus)
					i.assertBorders(method, focus)
				}
				i.press("2")
				i.assertShows("…")
				i.assertShows("   12  +12 ")
			}
		}
	}
}

// Senders choose the paths, so an unattended application must not remember
// every Endpoint that it has selected.
func TestSeenRequestsOfRemovedEndpointsAreForgotten(t *testing.T) {
	i := newInspector(t)
	i.receiveMany(5 * testCap)
	if got := len(i.model.inspect.selection.seen.newestIDs); got > testCap {
		t.Errorf("%d Endpoints are remembered, want at most %d", got, testCap)
	}
}
