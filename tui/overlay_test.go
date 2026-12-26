package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestTypedKeysGoToTheInput(t *testing.T) {
	const normalModeKeys = "qw?:/ydGjk"
	inputs := map[string]func(m *Model){
		"PROMPT":  func(m *Model) { m.askPrompt("Slug", "", nil) },
		"COMMAND": (*Model).openCommandLine,
		"FILTER":  func(m *Model) { m.startFilter("", func(*Model, string) {}) },
	}
	for mode, open := range inputs {
		t.Run(mode, func(t *testing.T) {
			a := newAppInNormalMode(t)
			open(&a.model)
			a.typeText(normalModeKeys)
			a.assertMode(mode)
			a.assertShows(normalModeKeys)
			if a.quit || a.model.view != viewInspect {
				t.Error("a typed letter triggered a normal-mode key")
			}
		})
	}
}

func TestPasteGoesToTheInput(t *testing.T) {
	a := newApp(t)
	a.press("ctrl+u")
	a.finish(a.update(tea.PasteMsg{Content: "81\x1b[31m\n"}))
	a.assertShows("Port: 81[31m")
}

func TestCursorFollowsTheInput(t *testing.T) {
	a := newApp(t)
	a.model.setNotice("something", false)
	cursor := a.model.View().Cursor
	if cursor == nil {
		t.Fatal("no cursor while typing")
	}
	line := strings.Split(a.screen(), "\n")[cursor.Position.Y]
	if want := "Port: 9000"; !strings.HasPrefix(line, want) || cursor.Position.X != len(want) {
		t.Errorf("cursor is at column %d of %q", cursor.Position.X, line)
	}

	a.press("esc")
	if a.model.View().Cursor != nil {
		t.Error("the cursor is shown in normal mode")
	}
}

func TestPromptStaysOpenUntilItIsClosed(t *testing.T) {
	a := newAppInNormalMode(t)
	a.model.askPrompt("Slug", "ab", func(m *Model, value string) tea.Cmd {
		if value == "ab" {
			m.setNotice("too short", true)
			return nil
		}
		m.closeOverlay()
		return nil
	})

	a.press("enter")
	a.assertShows("too short")
	a.assertShows("Slug: ab")
	a.press("c", "enter")
	a.assertMode("NORMAL")
}

func TestConfirm(t *testing.T) {
	for key, wantConfirmed := range map[string]bool{"y": true, "n": false, "esc": false} {
		t.Run(key, func(t *testing.T) {
			a := newAppInNormalMode(t)
			confirmed := false
			a.model.askConfirm("Clear 3 Requests?", func(*Model) tea.Cmd {
				confirmed = true
				return nil
			})
			a.press("x", "enter")
			a.assertShows("Clear 3 Requests? (y/n)")

			a.press(key)
			a.assertMode("NORMAL")
			if confirmed != wantConfirmed {
				t.Errorf("confirmed = %t, want %t", confirmed, wantConfirmed)
			}
		})
	}
}

func TestFilterReportsEveryEdit(t *testing.T) {
	for closingKey, want := range map[string][]string{
		"enter": {"ab", "abc", "ab"},
		"esc":   {"ab", "abc", "ab", ""},
	} {
		t.Run(closingKey, func(t *testing.T) {
			a := newAppInNormalMode(t)
			var got []string
			a.model.startFilter("a", func(_ *Model, value string) { got = append(got, value) })
			a.press("b", "c", "ctrl+b", "ctrl+f", "ctrl+h", closingKey)
			a.assertMode("NORMAL")
			if !slices.Equal(got, want) {
				t.Errorf("onChange values = %q, want %q", got, want)
			}
		})
	}
}

func TestNoticeIsSanitizedAndClearedByAKeyPress(t *testing.T) {
	a := newAppInNormalMode(t)
	a.model.setNotice("bad \x1b[2J path", true)
	a.assertShows("bad ␛[2J path")
	a.press("x")
	a.assertNotice("", false)
}
