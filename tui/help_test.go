package tui

import "testing"

func TestHelpListsEveryKeyAndCommand(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(80, 80)
	a.press("?")
	for _, c := range commands() {
		a.assertShows(c.usage())
	}
	for _, section := range helpSections() {
		for _, entry := range section.entries {
			a.assertShows(entry.keys)
			a.assertShows(entry.action)
		}
	}
}

func TestHelpListsTheActionsOnChannelsAndRequests(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(100, 80)
	a.press("?")
	for _, want := range []string{
		"n                Create a Channel",
		"y                Copy the selected Channel's URL",
		"Y                Copy the selected Request's body",
		"e                Edit the selected Request's Response Rule",
		"D                Delete that Response Rule",
		"dd               Clear the selected Channel's Requests",
		"tab              Switch between status and body",
		"ctrl-s           Save",
		"ctrl-e           Edit the body in $EDITOR",
		":new [slug]      Create a Channel",
		":clear           Clear the selected Channel's Requests",
	} {
		a.assertShows(want)
	}
}

func TestHelpCloses(t *testing.T) {
	for _, key := range []string{"esc", "?"} {
		a := newAppInNormalMode(t)
		a.press("?")
		a.assertMode("HELP")
		a.press(key)
		a.assertMode("NORMAL")
	}
}

func TestHelpScrollsWhenItDoesNotFit(t *testing.T) {
	a := newAppInNormalMode(t)
	a.resize(minWidth, minHeight)
	a.press("?")
	top := a.screen()
	a.assertShows("Anywhere")

	a.press("j")
	if a.screen() == top {
		t.Error("j did not scroll")
	}
	a.press("k")
	if a.screen() != top {
		t.Error("k did not scroll back")
	}

	for range 20 {
		a.press("ctrl+d")
	}
	a.assertShows("esc or ?")
	a.press("ctrl+u")
	for range 20 {
		a.press("ctrl+u")
	}
	if a.screen() != top {
		t.Error("ctrl-u did not return to the top")
	}
}
