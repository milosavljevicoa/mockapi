package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// ruleForm edits the Response Rule of one target. It keeps its own copy of the
// target, so changes to the selection do not affect it.
type ruleForm struct {
	target ruleTarget
	status textinput.Model
	body   textarea.Model

	// The textarea changes some characters, such as tabs, and cuts very long
	// text. source is the exact text and shown is what the textarea made of it;
	// source stays valid until the user types something in the textarea.
	source, shown string
	isCut         bool

	isEditorOpen bool
}

type editorDoneMsg struct {
	form *ruleForm
	text string
	err  error
}

func newRuleForm(target ruleTarget, status int, body string) *ruleForm {
	f := &ruleForm{
		target: target,
		status: newTextInput("Status: ", strconv.Itoa(status)),
		body:   newBodyInput(),
	}
	f.setBody(body)
	return f
}

func newBodyInput() textarea.Model {
	input := textarea.New()
	input.Prompt = ""
	input.ShowLineNumbers = false
	input.MaxHeight = 0 // no limit
	input.SetStyles(textarea.Styles{
		Focused: textarea.StyleState{Selection: lipgloss.NewStyle().Reverse(true)},
		Cursor:  textarea.CursorStyle{Blink: true},
	})
	input.SetVirtualCursor(false)
	return input
}

func (f *ruleForm) setBody(text string) {
	unixText := withUnixNewlines(text)
	f.body.SetValue(unixText)
	f.body.MoveToBegin()
	f.source, f.shown = text, f.body.Value()
	f.isCut = f.body.LineCount() < strings.Count(unixText, "\n")+1
}

// withUnixNewlines is needed because the textarea turns CRLF into two newlines.
func withUnixNewlines(text string) string {
	return strings.ReplaceAll(text, "\r\n", "\n")
}

func (f *ruleForm) bodyText() string {
	if value := f.body.Value(); value != f.shown {
		return value
	}
	return f.source
}

func (f *ruleForm) modeName() string { return "RULE" }

func (f *ruleForm) update(m *Model, msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		if f.isEditorOpen {
			return nil
		}
		switch key.String() {
		case "esc":
			m.closeOverlay()
			return nil
		case "tab":
			f.switchField()
			return nil
		case "ctrl+s":
			f.save(m)
			return nil
		case "ctrl+e":
			return f.openEditor(m)
		}
	}

	if f.status.Focused() {
		var cmd tea.Cmd
		f.status, cmd = f.status.Update(msg)
		return cmd
	}
	return f.updateBody(m, msg)
}

func (f *ruleForm) updateBody(m *Model, msg tea.Msg) tea.Cmd {
	if paste, ok := msg.(tea.PasteMsg); ok {
		msg = tea.PasteMsg{Content: withUnixNewlines(paste.Content)}
	}
	var cmd tea.Cmd
	f.body, cmd = f.body.Update(msg)
	if f.isCut && f.body.Value() != f.shown {
		f.setBody(f.source)
		m.setNotice("this body is too long to edit here; use ctrl-e", true)
	}
	return cmd
}

func (f *ruleForm) switchField() {
	if f.status.Focused() {
		f.status.Blur()
		f.body.Focus()
		return
	}
	f.body.Blur()
	f.status.Focus()
}

func (f *ruleForm) save(m *Model) {
	status, err := strconv.Atoi(strings.TrimSpace(f.status.Value()))
	if err != nil {
		m.setNotice(fmt.Sprintf("invalid status %q: enter a number", f.status.Value()), true)
		return
	}
	err = m.store.SetResponseRule(f.target.slug, f.target.method, f.target.path, status, []byte(f.bodyText()))
	if err != nil {
		m.setNotice(err.Error(), true)
		return
	}
	m.closeOverlay()
	m.setNotice(fmt.Sprintf("saved: the next %s returns %d", f.target.shortLabel(), status), false)
}

func (f *ruleForm) openEditor(m *Model) tea.Cmd {
	f.isEditorOpen = true
	session := &editorSession{text: f.bodyText()}
	return m.runInTerminal(session, func(err error) tea.Msg {
		return editorDoneMsg{form: f, text: session.text, err: err}
	})
}

func (m *Model) finishEditor(done editorDoneMsg) {
	done.form.isEditorOpen = false
	if done.err != nil {
		m.setNotice(done.err.Error(), true)
		return
	}
	done.form.setBody(done.text)
	if done.form.isCut {
		m.setNotice("this body is too long to show in full; ctrl-s still saves all of it", false)
	}
}

func (f *ruleForm) footer(width int) (string, *tea.Cursor) {
	hint := widestFitting(width,
		"tab switch field   ctrl-s save   ctrl-e open $EDITOR   esc cancel",
		"ctrl-s save  ctrl-e $EDITOR  esc cancel",
	)
	return mutedStyle.Render(hint), nil
}

func (f *ruleForm) view(width, height int) (string, *tea.Cursor) {
	const fieldRows = 2 // the status and the label of the body

	header := append(f.header(width, max(1, height/3)), "")
	statusLine, statusCursor := renderTextInput(f.status, width)
	bodyTop := len(header) + fieldRows

	f.body.SetWidth(width)
	f.body.SetHeight(height - bodyTop)
	// Only Update scrolls the textarea to its cursor after a size change.
	f.body, _ = f.body.Update(nil)

	bodyLabelStyle := textInputStyles.Blurred.Prompt
	if f.body.Focused() {
		bodyLabelStyle = textInputStyles.Focused.Prompt
	}
	content := strings.Join(append(header, statusLine, bodyLabelStyle.Render("Body:"), f.body.View()), "\n")
	if statusCursor != nil {
		statusCursor.Position.Y += len(header)
		return content, statusCursor
	}
	bodyCursor := f.body.Cursor()
	if bodyCursor != nil {
		bodyCursor.Position.Y += bodyTop
	}
	return content, bodyCursor
}

func (f *ruleForm) header(width, maxLines int) []string {
	lines := wrapLines("Response Rule for "+f.target.label(), width)
	if len(lines) > maxLines {
		lines = lines[:maxLines]
		lines[maxLines-1] = shorten(lines[maxLines-1]+"…", width)
	}
	for i, line := range lines {
		lines[i] = titleStyle.Render(line)
	}
	return lines
}
