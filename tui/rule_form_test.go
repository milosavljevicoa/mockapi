package tui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

const rulePath = "/my-channel/x"

func newInspectorWithForm(t *testing.T) *inspector {
	t.Helper()
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/x"})
	i.press("2", "e")
	i.assertMode("RULE")
	return i
}

func (i *inspector) form() *ruleForm {
	i.t.Helper()
	form, ok := i.model.overlay.(*ruleForm)
	if !ok {
		i.t.Fatal("the form is closed")
	}
	return form
}

func (i *inspector) paste(text string) {
	i.finish(i.update(tea.PasteMsg{Content: text}))
}

func (i *inspector) assertRule(wantStatus int, wantBody string) {
	i.t.Helper()
	status, body := i.store.GetResponseRule("my-channel", "POST", rulePath)
	if status != wantStatus || string(body) != wantBody {
		i.t.Errorf("rule = %d %q, want %d %q", status, body, wantStatus, wantBody)
	}
}

func (i *inspector) assertNoRule() {
	i.t.Helper()
	if i.store.HasResponseRule("my-channel", "POST", rulePath) {
		i.t.Error("a rule was saved")
	}
}

// useEditor makes $EDITOR a script that receives the file as its last argument.
func useEditor(t *testing.T, script, arguments string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "my editor")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EDITOR", "'"+path+"' "+arguments)
}

// watchTempFiles returns a check that the editor left no temporary files.
func watchTempFiles(t *testing.T) func() {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return func() {
		t.Helper()
		left, err := filepath.Glob(filepath.Join(dir, "mockapi-*"))
		if err != nil {
			t.Fatal(err)
		}
		if len(left) > 0 {
			t.Errorf("temporary files are left: %v", left)
		}
	}
}

func TestFormStartsWithTheDefaultResponse(t *testing.T) {
	i := newInspectorWithForm(t)
	i.assertShows("Response Rule for POST /my-channel/x")
	i.assertShows("Status: 200")
	i.assertShows("Body:")
	i.assertShows("{}")
}

func TestFormStartsWithTheCurrentRule(t *testing.T) {
	for _, pane := range []string{"2", "3"} {
		i := newInspector(t)
		i.add("my-channel", store.Request{Method: "POST", Path: "/x"})
		i.setRule("my-channel", "POST", rulePath, 422, `{"error":"no"}`)
		i.press(pane, "e")
		i.assertShows("Status: 422")
		i.assertShows(`{"error":"no"}`)
	}
}

func TestFormSaves(t *testing.T) {
	for _, status := range []int{200, 422, 599} {
		i := newInspectorWithForm(t)
		i.replaceInput(strconv.Itoa(status))
		i.press("tab", "ctrl+k")
		i.paste("{\r\n\"error\": \"no\"")
		i.press("enter", "}", "ctrl+s")

		i.assertMode("NORMAL")
		i.assertRule(status, "{\n\"error\": \"no\"\n}")
		i.assertNotice("saved: the next POST /my-channel/x returns "+strconv.Itoa(status), false)
	}
}

func TestFormTabSwitchesFields(t *testing.T) {
	i := newInspectorWithForm(t)
	i.press("tab", "tab", "4")
	i.assertShows("Status: 2004")
	i.press("tab", "7")
	i.assertShows("7{}")
	i.assertShows("Status: 2004")
}

func TestFormEscCancels(t *testing.T) {
	i := newInspectorWithForm(t)
	i.replaceInput("500")
	i.press("esc")
	i.assertMode("NORMAL")
	i.assertNoRule()
}

func TestFormStaysOpenOnInvalidInput(t *testing.T) {
	for _, tt := range []struct{ name, status, body, want string }{
		{"no number", "abc", "{}", `invalid status "abc"`},
		{"empty status", "", "{}", `invalid status ""`},
		{"below the range", "199", "{}", "between 200 and 599, got 199"},
		{"above the range", "600", "{}", "between 200 and 599, got 600"},
		{"invalid JSON", "422", "{nope", "must be valid JSON"},
		{"empty body", "422", "", "must be valid JSON"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			i := newInspectorWithForm(t)
			i.replaceInput(tt.status)
			i.press("tab", "ctrl+k")
			i.typeText(tt.body)
			i.press("ctrl+s")

			i.assertMode("RULE")
			i.assertNotice(tt.want, true)
			i.assertShows("Status: " + tt.status)
			if got := i.form().bodyText(); got != tt.body {
				t.Errorf("body = %q, want %q", got, tt.body)
			}
			i.assertNoRule()
		})
	}
}

func TestFormActsOnTheRequestItWasOpenedFor(t *testing.T) {
	i := newInspectorWithForm(t)
	i.store.ClearRequests("my-channel")
	i.receive("other", "/y")
	i.receive("my-channel", "/late")
	i.assertShows("Response Rule for POST /my-channel/x")

	i.replaceInput("500")
	i.press("ctrl+s")
	i.assertRule(500, "{}")
	if i.store.HasResponseRule("other", "GET", "/other/y") || i.store.HasResponseRule("my-channel", "GET", "/my-channel/late") {
		t.Error("the rule was saved for another Request")
	}
}

func TestFormCursorFollowsTheFocusedField(t *testing.T) {
	i := newInspectorWithForm(t)
	i.model.setNotice("something", false)
	i.assertCursorAfter("Status: 200")
	i.press("tab")
	i.assertCursorAfter("")
	i.press("{")
	i.assertCursorAfter("{")
}

func (i *inspector) assertCursorAfter(want string) {
	i.t.Helper()
	cursor := i.model.View().Cursor
	if cursor == nil {
		i.t.Fatal("no cursor")
	}
	line := strings.Split(i.screen(), "\n")[cursor.Position.Y]
	if !strings.HasPrefix(line, want) || cursor.Position.X != len(want) {
		i.t.Errorf("cursor is at column %d of %q, want it after %q", cursor.Position.X, line, want)
	}
}

func TestFormKeepsTheCursorVisibleInALongBody(t *testing.T) {
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/x"})
	i.setRule("my-channel", "POST", rulePath, 200, "["+strings.Repeat("1,\n", 200)+"\n2]")
	i.press("2", "e", "tab")
	i.assertShows("[1,")
	i.update(tea.KeyPressMsg{Code: tea.KeyEnd, Mod: tea.ModCtrl})
	i.assertShows("2]")
	i.resize(60, 12)
	i.assertShows("2]")
	if y := i.model.View().Cursor.Position.Y; y >= i.model.bodyHeight() {
		t.Errorf("the cursor is on row %d, below the form", y)
	}
}

func TestEditorReturnsUnsavedText(t *testing.T) {
	assertNoTempFiles := watchTempFiles(t)
	received := filepath.Join(t.TempDir(), "received")
	useEditor(t, `[ "$1" = --wait ] || exit 9
cp "$2" '`+received+`'
printf '{\r\n\t"a": 1\r\n}\n' > "$2"
touch "$2~"`, "--wait")

	i := newInspectorWithForm(t)
	i.replaceInput("422")
	i.press("ctrl+e")

	if text, err := os.ReadFile(received); err != nil || string(text) != "{}" {
		t.Errorf("the editor received %q, %v, want {}", text, err)
	}
	i.assertMode("RULE")
	i.assertShows("Status: 422")
	i.assertShows(`    "a": 1`)
	i.assertNoRule()
	assertNoTempFiles()

	i.press("ctrl+s")
	i.assertRule(422, "{\r\n\t\"a\": 1\r\n}\n")
}

func TestFailedEditorKeepsTheText(t *testing.T) {
	assertNoTempFiles := watchTempFiles(t)
	for name, script := range map[string]string{
		"exit code":    `echo changed > "$1"; exit 3`,
		"file removed": `rm "$1"`,
	} {
		t.Run(name, func(t *testing.T) {
			useEditor(t, script, "")
			i := newInspectorWithForm(t)
			i.press("tab", "[", "]", "ctrl+e")
			i.assertMode("RULE")
			if !i.model.notice.isError {
				t.Errorf("notice = %+v, want an error", i.model.notice)
			}
			if got := i.form().bodyText(); got != "[]{}" {
				t.Errorf("body = %q, want the previous text", got)
			}
			assertNoTempFiles()
			i.press("x")
			i.assertShows("[]x{}")
		})
	}
}

func TestMissingEditorIsNamed(t *testing.T) {
	t.Setenv("EDITOR", "no-such-editor")
	i := newInspectorWithForm(t)
	i.press("ctrl+e")
	i.assertNotice(`editor "no-such-editor" failed`, true)
}

func TestUnsetEditorUsesVi(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "vi"), []byte("#!/bin/sh\necho '[\"vi\"]' > \"$1\""), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	t.Setenv("EDITOR", "")
	i := newInspectorWithForm(t)
	i.press("ctrl+e")
	i.assertShows(`["vi"]`)
}

func TestKeysAreIgnoredWhileTheEditorIsOpen(t *testing.T) {
	useEditor(t, `echo '[1]' > "$1"`, "")
	i := newInspectorWithForm(t)
	editing := i.update(keyPress("ctrl+e"))
	i.press("esc", "ctrl+e", "9")
	i.assertMode("RULE")
	i.finish(editing)
	i.assertShows("[1]")
	i.assertShows("Status: 200")
}

func TestBodyTooLongForTheFormIsNotLost(t *testing.T) {
	long := "[" + strings.Repeat("\n", 12000) + "]"
	i := newInspector(t)
	i.add("my-channel", store.Request{Method: "POST", Path: "/x"})
	i.setRule("my-channel", "POST", rulePath, 200, long)
	i.press("2", "e", "tab", "x")
	i.assertNotice("too long to edit here; use ctrl-e", true)
	i.press("ctrl+s")
	i.assertRule(200, long)
}
