package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const noCompletion = -1

// commandLine is a one-line input with a completion menu.
type commandLine struct {
	textOverlay
	typed    string // without what completion filled in, so that tab can go on
	selected int    // index in the completions of typed, or noCompletion
}

func (m *Model) openCommandLine() {
	line := &commandLine{selected: noCompletion}
	line.textOverlay = textOverlay{
		mode:  "COMMAND",
		input: newTextInput(":", ""),
		onSubmit: func(m *Model, text string) tea.Cmd {
			m.closeOverlay()
			return m.runCommandLine(text)
		},
		onEdit: func(_ *Model, text string) {
			line.typed, line.selected = text, noCompletion
		},
	}
	m.overlay = line
}

func (l *commandLine) update(m *Model, msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "tab", "ctrl+n":
			l.selectNext()
			return nil
		case "shift+tab", "ctrl+p":
			l.selectPrevious()
			return nil
		}
	}
	return l.textOverlay.update(m, msg)
}

func (l *commandLine) selectNext() {
	if count := len(completions(l.typed)); count > 0 {
		l.complete((l.selected + 1) % count)
	}
}

func (l *commandLine) selectPrevious() {
	count := len(completions(l.typed))
	if count == 0 {
		return
	}
	if l.selected <= 0 {
		l.complete(count - 1)
		return
	}
	l.complete(l.selected - 1)
}

func (l *commandLine) complete(index int) {
	l.selected = index
	l.input.SetValue(completions(l.typed)[index].completedText())
	l.input.CursorEnd()
}

func (c command) completedText() string {
	if c.maxArgs == 0 {
		return c.name
	}
	return c.name + " "
}

// completions returns the commands that tab can fill in. There are none once
// the name is complete, so that tab never replaces arguments.
func completions(typed string) []command {
	typedName, hasArguments := splitCommandName(typed)
	if hasArguments {
		return nil
	}
	var matches []command
	for _, c := range commands() {
		if strings.HasPrefix(c.name, typedName) {
			matches = append(matches, c)
		}
	}
	return matches
}

// menuCommands is completions or, once there are arguments, the command that
// they are for.
func menuCommands(typed string) []command {
	name, hasArguments := splitCommandName(typed)
	if !hasArguments {
		return completions(typed)
	}
	for _, c := range commands() {
		if c.name == name {
			return []command{c}
		}
	}
	return nil
}

func splitCommandName(typed string) (name string, hasArguments bool) {
	name, _, hasArguments = strings.Cut(strings.TrimLeft(typed, " "), " ")
	return name, hasArguments
}

func (l *commandLine) popup(maxWidth, maxHeight int) string {
	matches := menuCommands(l.typed)
	if len(matches) == 0 {
		return ""
	}

	const columnGap = "  "
	frame := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(accentColor).Padding(0, 1)
	rowWidth := maxWidth - frame.GetHorizontalFrameSize()
	usageWidth, helpWidth := commandColumnWidths()
	helpWidth = min(helpWidth, rowWidth-usageWidth-len(columnGap))

	first, end := visibleRange(len(matches), l.selected, maxHeight-frame.GetVerticalFrameSize())
	var rows []string
	for i := first; i < end; i++ {
		usage := fmt.Sprintf("%-*s", usageWidth, matches[i].usage()) + columnGap
		help := fmt.Sprintf("%-*s", helpWidth, shorten(matches[i].help, helpWidth))
		if i == l.selected {
			rows = append(rows, focusedRowStyle.Render(usage+help))
		} else {
			rows = append(rows, accentStyle.Render(usage)+mutedStyle.Render(help))
		}
	}
	return frame.Render(strings.Join(rows, "\n"))
}

// commandColumnWidths covers all commands, so that the menu keeps its width
// while its contents change.
func commandColumnWidths() (usage, help int) {
	for _, c := range commands() {
		usage = max(usage, len(c.usage()))
		help = max(help, len(c.help))
	}
	return usage, help
}
