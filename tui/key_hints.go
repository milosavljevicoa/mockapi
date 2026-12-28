package tui

import "charm.land/lipgloss/v2"

type keyHint struct{ key, action string }

func (h keyHint) render() string {
	return accentStyle.Render(h.key) + mutedStyle.Render(" "+h.action)
}

var helpHint = keyHint{"?", "help"}

// The most useful keys come first, because a narrow screen shows only those.
var (
	paneHints = [paneCount][]keyHint{
		paneChannels:  {{"enter", "open"}, {"n", "create"}, {"y", "copy URL"}, {"dd", "clear"}, {"/", "filter"}},
		paneEndpoints: {{"enter", "open"}, {"h l", "newer/older"}, {"e", "edit rule"}, {"Y", "copy body"}, {"dd", "clear"}, {"/", "filter"}, {"D", "delete rule"}},
		paneHistory:   {{"j k", "scroll"}, {"h l", "newer/older"}, {"[ ]", "tabs"}, {"a", "all/tabs"}, {"r", "raw/pretty"}, {"space", "to start"}, {"e", "edit rule"}, {"Y", "copy body"}, {"D", "delete rule"}},
	}
	watchHints = []keyHint{{"enter", "open"}, {"G", "follow"}, {"/", "filter"}}
)

func (m Model) keyHints() []keyHint {
	if m.overlay != nil {
		return nil
	}
	if m.view == viewWatch {
		return watchHints
	}
	return paneHints[m.inspect.focus]
}

// renderKeyHints always shows helpHint, after as many of hints as fit in width.
func renderKeyHints(hints []keyHint, width int) string {
	const gap = "   "

	shown, help := " ", helpHint.render()+" "
	for _, h := range hints {
		longer := shown + h.render() + gap
		if lipgloss.Width(longer+help) > width {
			break
		}
		shown = longer
	}
	return shown + help
}
