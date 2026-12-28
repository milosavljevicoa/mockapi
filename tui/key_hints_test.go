package tui

import (
	"strings"
	"testing"
)

func (a *app) statusBar() string {
	lines := strings.Split(a.screen(), "\n")
	return lines[len(lines)-1]
}

func (a *app) assertHints(want string) {
	a.t.Helper()
	if status := a.statusBar(); !strings.HasSuffix(status, "requests "+want+" ") &&
		!strings.HasSuffix(status, "  "+want+" ") {
		a.t.Errorf("status bar = %q, want the hints %q", status, want)
	}
}

func TestStatusBarShowsTheKeysOfTheFocusedPane(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(180, 24)
	for _, step := range []struct{ key, want string }{
		{"1", "enter open   n create   y copy URL   dd clear   / filter   ? help"},
		{"2", "enter open   h l newer/older   e edit rule   Y copy body   dd clear   / filter   D delete rule   ? help"},
		{"3", "j k scroll   h l newer/older   [ ] tabs   a all/tabs   r raw/pretty   space to start   e edit rule   Y copy body   D delete rule   ? help"},
		{"w", "enter open   G follow   / filter   ? help"},
		{":", "? help"},
	} {
		a.press(step.key)
		a.assertHints(step.want)
	}
}

func TestNarrowStatusBarDropsTheLastHints(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(80, 24)
	a.assertHints("enter open   n create   y copy URL   ? help")
	a.resize(minWidth, minHeight)
	a.assertHints("? help")
}
