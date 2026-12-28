package tui

import (
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type helpEntry struct {
	keys   string
	action string
}

type helpSection struct {
	title   string
	entries []helpEntry
}

func helpSections() []helpSection {
	return []helpSection{
		{title: "Anywhere", entries: []helpEntry{
			{"ctrl-c", "Quit"},
		}},
		{title: "Normal mode", entries: []helpEntry{
			{":", "Open the command line"},
			{"?", "Open help"},
			{"w", "Switch between the Inspect View and the Watch View"},
		}},
		{title: "Inspect View", entries: []helpEntry{
			{"1 / 2 / 3", "Focus Channels, Endpoints or History"},
			{"j / k", "Move down / up in a list, or scroll the History"},
			{"h / l", "Start of the newer / older Request (Endpoints, History)"},
			{"space", "Start of the selected Request (Endpoints, History)"},
			{"gg / G", "Top / bottom; in the History, newest / oldest Request"},
			{"ctrl-d / ctrl-u", "Half a page down / up"},
			{"[ / ]", "Previous / next tab, for every Request in the History"},
			{"a", "Switch between all tabs at once and one tab"},
			{"enter", "Open the selected Channel or Endpoint"},
			{"r", "Switch between pretty and raw bodies"},
			{"/", "Filter the focused list"},
			{"esc", "Clear the focused list's filter"},
			{"n", "Create a Channel"},
			{"y", "Copy the selected Channel's URL"},
			{"Y", "Copy the selected Request's body (Endpoints, History)"},
			{"e", "Edit the Endpoint's Response Rule (Endpoints, History)"},
			{"D", "Delete that Response Rule (Endpoints, History)"},
			{"dd", "Clear the selected Channel's Requests (Channels, Endpoints)"},
		}},
		{title: "Watch View", entries: []helpEntry{
			{"j / k", "Next / previous entry; k stops following"},
			{"gg", "Oldest entry"},
			{"G", "Newest entry, and follow new ones"},
			{"ctrl-d / ctrl-u", "Half a page down / up"},
			{"enter", "Open the selected Request in the Inspect View"},
			{"/", "Filter by Slug, method, path or body"},
			{"esc", "Clear the filter"},
		}},
		{title: "Response Rule form", entries: []helpEntry{
			{"tab", "Switch between status and body"},
			{"ctrl-s", "Save"},
			{"ctrl-e", "Edit the body in $EDITOR"},
			{"esc", "Cancel"},
		}},
		{title: "Commands", entries: commandHelp()},
		{title: "While typing", entries: []helpEntry{
			{"enter", "Accept"},
			{"esc", "Cancel"},
			{"tab / shift-tab", "Next / previous completion of a command"},
			{"ctrl-n / ctrl-p", "Next / previous completion of a command"},
		}},
		{title: "Help", entries: []helpEntry{
			{"j / k", "Scroll down / up"},
			{"ctrl-d / ctrl-u", "Half a page down / up"},
			{"esc or ?", "Close"},
		}},
	}
}

func commandHelp() []helpEntry {
	var entries []helpEntry
	for _, c := range commands() {
		entries = append(entries, helpEntry{keys: c.usage(), action: c.help})
	}
	return entries
}

func renderHelp(sections []helpSection, width int) string {
	const gap = 2

	keysWidth := 0
	for _, section := range sections {
		for _, entry := range section.entries {
			keysWidth = max(keysWidth, lipgloss.Width(entry.keys)+gap)
		}
	}
	keysStyle := accentStyle.Width(keysWidth)
	actionStyle := lipgloss.NewStyle().Width(width - keysWidth)

	var blocks []string
	for _, section := range sections {
		rows := []string{titleStyle.Render(section.title)}
		for _, entry := range section.entries {
			rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top,
				keysStyle.Render(entry.keys), actionStyle.Render(entry.action)))
		}
		blocks = append(blocks, strings.Join(rows, "\n"))
	}
	return strings.Join(blocks, "\n\n")
}

// There is no padding below, because the footer is empty while help is open. The
// right side has less, so that every line fits in 80 columns.
var helpPageStyle = lipgloss.NewStyle().Padding(1, 1, 0, 2)

type helpOverlay struct {
	offset int
}

func (m *Model) openHelp() {
	m.overlay = &helpOverlay{}
}

func (o *helpOverlay) modeName() string { return "HELP" }

func (o *helpOverlay) update(m *Model, msg tea.Msg) tea.Cmd {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}

	page := o.page(m.width, m.bodyHeight())
	switch key.String() {
	case "esc", "?":
		m.closeOverlay()
	case "j", "down":
		page.ScrollDown(1)
	case "k", "up":
		page.ScrollUp(1)
	case "ctrl+d":
		page.HalfPageDown()
	case "ctrl+u":
		page.HalfPageUp()
	}
	o.offset = page.YOffset()
	return nil
}

func (o *helpOverlay) footer(int) (string, *tea.Cursor) {
	return "", nil
}

func (o *helpOverlay) view(width, height int) (string, *tea.Cursor) {
	page := o.page(width, height)
	return page.View(), nil
}

func (o *helpOverlay) page(width, height int) viewport.Model {
	page := viewport.New(viewport.WithWidth(width), viewport.WithHeight(height))
	page.Style = helpPageStyle
	page.SetContent(renderHelp(helpSections(), width-helpPageStyle.GetHorizontalFrameSize()))
	page.SetYOffset(o.offset)
	return page
}
