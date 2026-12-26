package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"mockapi/store"
)

func (a *app) assertInput(want string) {
	a.t.Helper()
	if got := a.model.overlay.(*commandLine).input.Value(); got != want {
		a.t.Errorf("input = %q, want %q", got, want)
	}
}

func (a *app) assertMenu(want ...string) {
	a.t.Helper()
	menu := ansi.Strip(a.model.overlay.(*commandLine).popup(a.model.width, a.model.bodyHeight()))
	for _, c := range commands() {
		isWanted := false
		for _, name := range want {
			isWanted = isWanted || c.name == name
		}
		if isShown := strings.Contains(menu, c.usage()+" "); isShown != isWanted {
			a.t.Errorf("%s shown = %t, want %t:\n%s", c.usage(), isShown, isWanted, menu)
		}
	}
}

func TestCommandMenuShowsWhatMatches(t *testing.T) {
	a := newAppInNormalMode(t)
	a.press(":")
	a.assertMenu("start", "stop", "port", "new", "clear", "help", "q")
	a.assertShows("Stop the server and keep all data")
	a.typeText("st")
	a.assertMenu("start", "stop")
	a.typeText("o")
	a.assertMenu("stop")
	a.typeText("x")
	a.assertMenu()
	a.replaceInput("port 90")
	a.assertMenu("port")
	a.press("esc")
	a.press(":")
	a.assertMenu("start", "stop", "port", "new", "clear", "help", "q")
}

func TestCompletionKeysCycleThroughTheMenu(t *testing.T) {
	for _, keys := range []struct{ next, previous string }{
		{"tab", "shift+tab"},
		{"ctrl+n", "ctrl+p"},
	} {
		t.Run(keys.next, func(t *testing.T) {
			a := newAppInNormalMode(t)
			a.press(":")
			a.typeText("st")
			for _, step := range []struct{ key, want string }{
				{keys.next, "start "}, {keys.next, "stop"}, {keys.next, "start "},
				{keys.previous, "stop"}, {keys.previous, "start "},
			} {
				a.press(step.key)
				a.assertInput(step.want)
				a.assertMenu("start", "stop")
			}
			a.typeText("9")
			a.assertInput("start 9")
			a.assertMenu("start")
		})
	}
}

func TestShiftTabStartsFromTheLastCompletion(t *testing.T) {
	a := newAppInNormalMode(t)
	a.press(":", "shift+tab")
	a.assertInput("q")
}

func TestTabKeepsArgumentsAndUnknownCommands(t *testing.T) {
	for _, text := range []string{"port 90", "port ", "nope"} {
		a := newAppInNormalMode(t)
		a.press(":")
		a.typeText(text)
		a.press("tab", "shift+tab")
		a.assertInput(text)
	}
}

func TestEnterRunsTheCompletedCommand(t *testing.T) {
	a := newAppInNormalMode(t)
	a.press(":")
	a.typeText("he")
	a.press("tab", "enter")
	a.assertMode("HELP")
}

func TestCommandMenuDoesNotMoveTheView(t *testing.T) {
	const wide = "世界 "
	for _, method := range []ansi.Method{ansi.WcWidth, ansi.GraphemeWidth} {
		i := newInspector(t)
		if method == ansi.GraphemeWidth {
			i.update(tea.ModeReportMsg{Mode: ansi.ModeUnicodeCore, Value: ansi.ModeReset})
		}
		i.add("my-channel", store.Request{ContentType: "text/plain", Body: []byte(strings.Repeat(wide, 2000))})
		i.press("3")
		for width := minWidth; width <= 120; width++ {
			i.resize(width, 24)
			before := strings.Split(i.screen(), "\n")
			i.press(":")
			after := strings.Split(i.screen(), "\n")
			if len(after) != len(before) {
				t.Fatalf("width %d: %d rows, want %d", width, len(after), len(before))
			}
			for row := range i.model.bodyHeight() {
				if got := method.StringWidth(after[row]); got != width {
					t.Errorf("width %d: row %d is %d columns wide: %q", width, row, got, after[row])
				}
			}
			if after[0] != before[0] {
				t.Errorf("width %d: the first row changed", width)
			}
			i.press("esc")
		}
	}
}

func TestCommandMenuFitsTheSmallestScreen(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(minWidth, minHeight)
	a.press(":")
	a.assertShows("Start the server  ")
	for _, c := range commands() {
		a.press("tab")
		a.assertInput(c.completedText())
		a.assertShows("│ " + c.usage())
		if rows := strings.Count(a.screen(), "\n") + 1; rows != minHeight {
			t.Errorf("%d rows, want %d", rows, minHeight)
		}
	}
}
