package tui

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

func (a *app) assertCopied(want string) {
	a.t.Helper()
	if !slices.Equal(a.systemCopies, []string{want}) {
		a.t.Errorf("copied with the system clipboard: %q, want %q", a.systemCopies, want)
	}
	if !slices.Equal(a.terminalCopies, []tea.Msg{tea.SetClipboard(want)()}) {
		a.t.Errorf("copied with OSC 52: %q, want %q", a.terminalCopies, want)
	}
}

func (a *app) assertNothingCopied() {
	a.t.Helper()
	if len(a.systemCopies)+len(a.terminalCopies) > 0 {
		a.t.Errorf("copied %q and %q, want nothing", a.systemCopies, a.terminalCopies)
	}
}

func (i *inspector) assertRequestCount(slug string, want int) {
	i.t.Helper()
	if got := len(i.store.GetRequests(slug)); got != want {
		i.t.Errorf("%s has %d Requests, want %d", slug, got, want)
	}
}

func (i *inspector) setRule(slug, method, path string, status int, body string) {
	i.t.Helper()
	if err := i.store.SetResponseRule(slug, method, path, status, []byte(body)); err != nil {
		i.t.Fatal(err)
	}
}

func TestNewChannelKeyWorksInEveryPane(t *testing.T) {
	for _, pane := range []string{"1", "2", "3"} {
		i := newInspector(t)
		i.receive("existing", "/x")
		i.press(pane, "n")
		i.assertMode("PROMPT")
		i.typeText("my-channel")
		i.press("enter")
		i.assertMode("NORMAL")
		i.assertSelected("my-channel", "")
		i.assertNotice("created Channel my-channel", false)
	}
}

func TestNewChannelCommand(t *testing.T) {
	i := newInspector(t)
	i.receive("existing", "/x")
	i.runCommand("new my-channel")
	i.assertMode("NORMAL")
	i.assertSelected("my-channel", "")
}

func TestBlankSlugGeneratesOne(t *testing.T) {
	for name, create := range map[string]func(i *inspector){
		"prompt":  func(i *inspector) { i.press("n"); i.typeText("  "); i.press("enter") },
		"command": func(i *inspector) { i.runCommand("new") },
	} {
		t.Run(name, func(t *testing.T) {
			i := newInspector(t)
			create(i)
			channel, ok := i.model.selectedChannel()
			if !ok {
				t.Fatal("no Channel was created and selected")
			}
			if err := store.ValidateSlug(channel.Slug); err != nil {
				t.Errorf("generated Slug %q: %v", channel.Slug, err)
			}
			i.assertMode("NORMAL")
		})
	}
}

func TestRejectedSlugShowsTheReason(t *testing.T) {
	for slug, want := range map[string]string{
		"ab":       "at least 3 characters",
		"Shop":     "lowercase letters",
		"existing": "channel already exists",
	} {
		t.Run(slug, func(t *testing.T) {
			i := newInspector(t)
			id := i.receive("existing", "/x")

			i.press("n")
			i.typeText(slug)
			i.press("enter")
			i.assertNotice(want, true)
			i.assertMode("PROMPT")
			i.assertShows("Slug (blank for a random one): " + slug)
			i.press("esc")

			i.runCommand("new " + slug)
			i.assertNotice(want, true)
			i.assertSelected("existing", id)
			if got := len(i.store.ListChannels()); got != 1 {
				t.Errorf("%d Channels exist, want 1", got)
			}
		})
	}
}

func TestNewChannelIsSelectedDespiteAFilter(t *testing.T) {
	i := newInspector(t)
	i.receive("stripe-test", "/x")
	i.press("1", "/")
	i.typeText("stripe")
	i.press("enter")
	i.runCommand("new other")
	i.update(storeChangedMsg{})
	i.assertSelected("other", "")
}

func TestCopyChannelURL(t *testing.T) {
	for _, pane := range []string{"1", "2", "3"} {
		i := newInspector(t)
		i.receive("my-channel", "/x")
		port := freePort(t)
		i.runCommand(fmt.Sprintf("start %d", port))
		i.press(pane, "y")

		url := fmt.Sprintf("http://localhost:%d/my-channel", port)
		i.assertCopied(url)
		i.assertNotice("copied "+url, false)
	}
}

func TestCopyChannelURLNeedsARunningServer(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.press("y")
	i.assertNothingCopied()
	i.assertNotice("start the server first", true)
}

func TestCopyBodyExactlyAsReceived(t *testing.T) {
	const body = "{\"a\":1,\t\"b\":\"\x1b[31m é\"}\r\n\x00\xff"
	for _, pane := range []string{"2", "3"} {
		i := newInspector(t)
		i.add("my-channel", store.Request{Body: []byte(body), ContentType: "application/json"})
		i.press(pane, "Y")
		i.assertCopied(body)
		i.assertNotice(fmt.Sprintf("copied the body (%d bytes)", len(body)), false)
	}
}

func TestSystemClipboardFailureIsShown(t *testing.T) {
	i := newInspector(t)
	i.systemCopyError = errors.New("cannot copy with pbcopy: broken")
	i.add("my-channel", store.Request{Body: []byte("x")})
	i.press("2", "Y")
	i.assertNotice("cannot copy with pbcopy: broken", true)
	i.assertCopied("x")
}

func TestClearRequests(t *testing.T) {
	for name, askToClear := range map[string]func(i *inspector){
		"dd in Channels":  func(i *inspector) { i.press("1", "d", "d") },
		"dd in Endpoints": func(i *inspector) { i.press("2", "d", "d") },
		"command":         func(i *inspector) { i.runCommand("clear") },
	} {
		t.Run(name, func(t *testing.T) {
			i := newInspector(t)
			i.receive("my-channel", "/x")
			i.receive("my-channel", "/y")
			i.receive("other", "/x")
			i.setRule("my-channel", "GET", "/my-channel/x", 500, `{}`)

			askToClear(i)
			i.assertMode("CONFIRM")
			i.assertShows("Clear 2 Requests from my-channel? (y/n)")
			i.press("n")
			i.assertRequestCount("my-channel", 2)

			askToClear(i)
			i.press("y")
			i.assertNotice("cleared 2 Requests from my-channel", false)
			i.assertRequestCount("my-channel", 0)
			i.assertRequestCount("other", 1)
			i.assertSelected("my-channel", "")
			if !i.store.HasResponseRule("my-channel", "GET", "/my-channel/x") {
				t.Error("clearing removed the Response Rule")
			}
		})
	}
}

func TestSingleDDoesNotClear(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.press("d", "j", "d")
	i.assertMode("NORMAL")
	i.press("d")
	i.assertMode("CONFIRM")
}

func TestClearCountsRequestsHiddenByAFilter(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.receive("my-channel", "/y")
	i.press("2", "/", "y", "enter", "d", "d")
	i.assertShows("Clear 2 Requests from my-channel?")
}

func TestClearActsOnTheChannelItNamed(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.press("d", "d")

	i.receive("other", "/x")
	i.receive("my-channel", "/late")
	i.model.selectChannel("other")
	i.press("y")

	i.assertRequestCount("my-channel", 0)
	i.assertRequestCount("other", 1)
	i.assertNotice("cleared 2 Requests from my-channel", false)
}

func TestKeysWithNothingToActOn(t *testing.T) {
	empty := func(*inspector) {}
	emptyChannel := func(i *inspector) { i.runCommand("new my-channel") }
	withRequest := func(i *inspector) { i.receive("my-channel", "/x") }
	for _, tt := range []struct {
		name  string
		setUp func(i *inspector)
		keys  []string
		want  string
	}{
		{"y without a Channel", empty, []string{"y"}, "no Channel is selected"},
		{"dd without a Channel", empty, []string{"d", "d"}, "no Channel is selected"},
		{"Y without a Request", emptyChannel, []string{"2", "Y"}, "no Request is selected"},
		{"e without a Request", emptyChannel, []string{"2", "e"}, "no Request is selected"},
		{"D without a Request", emptyChannel, []string{"3", "D"}, "no Request is selected"},
		{"dd without Requests", emptyChannel, []string{"d", "d"}, "my-channel has no Requests to clear"},
		{"Y without a body", withRequest, []string{"2", "Y"}, "no body to copy"},
		{"D without a rule", withRequest, []string{"2", "D"}, "no Response Rule to delete for GET /my-channel/x"},
		{"Y in Channels", withRequest, []string{"1", "Y"}, "move to Endpoints or History first"},
		{"e in Channels", withRequest, []string{"1", "e"}, "move to Endpoints or History first"},
		{"D in Channels", withRequest, []string{"1", "D"}, "move to Endpoints or History first"},
		{"dd in History", withRequest, []string{"3", "d", "d"}, "move to Channels or Endpoints first"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			i := newInspector(t)
			tt.setUp(i)
			i.press(tt.keys...)
			i.assertNotice(tt.want, false)
			i.assertMode("NORMAL")
			i.assertNothingCopied()
		})
	}

	i := newInspector(t)
	i.runCommand("clear")
	i.assertNotice("no Channel is selected", false)
}

func TestActionKeysDoNothingInTheWatchView(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Body: []byte("x")})
	i.setRule("my-channel", "GET", "/my-channel", 500, `{}`)
	i.press("2")
	i.model.view = viewWatch
	for _, key := range []string{"n", "y", "Y", "e", "D", "d", "d"} {
		i.press(key)
		i.assertMode("NORMAL")
		i.assertNotice("", false)
	}
	i.assertNothingCopied()
}

func TestDeleteResponseRule(t *testing.T) {
	for _, pane := range []string{"2", "3"} {
		i := newInspector(t)
		i.receive("my-channel", "/x")
		i.setRule("my-channel", "GET", "/my-channel/x", 422, `{}`)

		i.press(pane, "D")
		i.assertShows("Delete the Response Rule for GET /my-channel/x? (y/n)")
		i.press("n")
		if !i.store.HasResponseRule("my-channel", "GET", "/my-channel/x") {
			t.Fatal("n deleted the rule")
		}
		i.press("D", "y")
		if i.store.HasResponseRule("my-channel", "GET", "/my-channel/x") {
			t.Error("the rule still exists")
		}
		i.assertNotice("deleted the Response Rule for GET /my-channel/x", false)
	}
}

func TestDeleteActsOnTheRuleItNamed(t *testing.T) {
	i := newInspector(t)
	i.receive("my-channel", "/x")
	i.setRule("my-channel", "GET", "/my-channel/x", 422, `{}`)
	i.setRule("my-channel", "GET", "/my-channel/y", 423, `{}`)
	i.press("2", "D")

	i.store.ClearRequests("my-channel")
	i.receive("my-channel", "/y")
	i.press("y")

	if i.store.HasResponseRule("my-channel", "GET", "/my-channel/x") {
		t.Error("the named rule still exists")
	}
	if !i.store.HasResponseRule("my-channel", "GET", "/my-channel/y") {
		t.Error("another rule was deleted")
	}
}

func TestQuestionsShowHostilePathsSafely(t *testing.T) {
	i := newInspector(t)
	path := "/a\x1b[2J\n" + strings.Repeat("b", 5000)
	i.receive("my-channel", path)
	i.setRule("my-channel", "GET", "/my-channel"+path, 422, `{}`)
	i.press("2", "D")
	i.assertShows("Delete the Response Rule for GET /my-")
	i.assertShows("channel/a␛[2J␊bbb")
	i.assertShows("…? (y/n)")
	i.press("esc", "e")
	i.assertShows("Response Rule for GET /my-channel/a␛[2J␊bbb")
}
