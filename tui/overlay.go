package tui

import (
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// overlay takes over all input while it is open.
type overlay interface {
	modeName() string
	update(m *Model, msg tea.Msg) tea.Cmd
	// footer is drawn above the status bar. The cursor, if any, is relative to
	// the footer's top left corner.
	footer(width int) (content string, cursor *tea.Cursor)
}

// bodyOverlay is an overlay that also replaces the current view.
type bodyOverlay interface {
	overlay
	// view may return a cursor relative to its own top left corner.
	view(width, height int) (content string, cursor *tea.Cursor)
}

// popupOverlay is an overlay that also covers the bottom left of the current
// view, without moving it.
type popupOverlay interface {
	overlay
	// popup returns "" when there is nothing to show.
	popup(maxWidth, maxHeight int) string
}

func (m *Model) closeOverlay() {
	m.overlay = nil
}

// textOverlay is a one-line input.
type textOverlay struct {
	mode     string
	input    textinput.Model
	onSubmit func(m *Model, value string) tea.Cmd
	onCancel func(m *Model)
	onEdit   func(m *Model, value string)
}

func newTextInput(label, initial string) textinput.Model {
	input := textinput.New()
	input.Prompt = label
	input.SetStyles(textInputStyles)
	// The terminal's own cursor blinks without needing timer messages.
	input.SetVirtualCursor(false)
	input.SetValue(initial)
	input.CursorEnd()
	input.Focus()
	return input
}

func (o *textOverlay) modeName() string { return o.mode }

func (o *textOverlay) update(m *Model, msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "enter":
			return o.onSubmit(m, o.input.Value())
		case "esc":
			m.closeOverlay()
			if o.onCancel != nil {
				o.onCancel(m)
			}
			return nil
		}
	}

	before := o.input.Value()
	var cmd tea.Cmd
	o.input, cmd = o.input.Update(msg)
	if after := o.input.Value(); o.onEdit != nil && after != before {
		o.onEdit(m, after)
	}
	return cmd
}

func (o *textOverlay) footer(width int) (string, *tea.Cursor) {
	return renderTextInput(o.input, width)
}

func renderTextInput(input textinput.Model, width int) (string, *tea.Cursor) {
	const cursorWidth = 1

	position := input.Position()
	input.SetWidth(max(1, width-lipgloss.Width(input.Prompt)-cursorWidth))
	// textinput recalculates which part of a long value is visible only when
	// the cursor moves past an edge of it, so visit the end first.
	input.CursorEnd()
	input.SetCursor(position)
	return input.View(), input.Cursor()
}

// askPrompt asks for one line of text. The prompt stays open after enter so
// that onSubmit can reject the value with setNotice; onSubmit must call
// closeOverlay when it accepts it. esc closes the prompt.
func (m *Model) askPrompt(label, initial string, onSubmit func(m *Model, value string) tea.Cmd) {
	m.overlay = &textOverlay{
		mode:     "PROMPT",
		input:    newTextInput(sanitizeText(label)+": ", initial),
		onSubmit: onSubmit,
	}
}

// startFilter calls onChange on every edit. enter closes the filter and keeps
// its value; esc closes it and sends "".
func (m *Model) startFilter(initial string, onChange func(m *Model, value string)) {
	m.overlay = &textOverlay{
		mode:  "FILTER",
		input: newTextInput("/", initial),
		onSubmit: func(m *Model, _ string) tea.Cmd {
			m.closeOverlay()
			return nil
		},
		onCancel: func(m *Model) { onChange(m, "") },
		onEdit:   onChange,
	}
}

type confirmOverlay struct {
	question string
	onYes    func(m *Model) tea.Cmd
}

func (o *confirmOverlay) modeName() string { return "CONFIRM" }

func (o *confirmOverlay) update(m *Model, msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	switch key.String() {
	case "y":
		m.closeOverlay()
		return o.onYes(m)
	case "n", "esc":
		m.closeOverlay()
	}
	return nil
}

func (o *confirmOverlay) footer(width int) (string, *tea.Cursor) {
	return lipgloss.NewStyle().Width(width).Render(warningStyle.Render(o.question) + " (y/n)"), nil
}

// askConfirm runs onYes if the user presses y. n or esc cancels, and other keys
// are ignored.
func (m *Model) askConfirm(question string, onYes func(m *Model) tea.Cmd) {
	m.overlay = &confirmOverlay{question: sanitizeText(question), onYes: onYes}
}
