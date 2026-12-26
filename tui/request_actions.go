package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

func (m *Model) withFocusedRequest(act func(m *Model, r *store.Request) tea.Cmd) tea.Cmd {
	if m.inspect.focus == paneChannels {
		m.setNotice("move to Requests or Detail first", false)
		return nil
	}
	request, ok := m.selectedRequest()
	if !ok {
		m.setNotice("no Request is selected", false)
		return nil
	}
	return act(m, request)
}

func (m *Model) copyRequestBody(r *store.Request) tea.Cmd {
	if len(r.Body) == 0 {
		m.setNotice("this Request has no body to copy", false)
		return nil
	}
	return m.copyText(string(r.Body), fmt.Sprintf("the body (%d bytes)", len(r.Body)))
}

// ruleTarget is what a Response Rule applies to.
type ruleTarget struct{ slug, method, path string }

func targetOf(r *store.Request) ruleTarget {
	return ruleTarget{slug: r.ChannelSlug, method: r.Method, path: r.Path}
}

func (t ruleTarget) label() string {
	return sanitizeLine(t.method + " " + t.path)
}

// shortLabel keeps a question or a notice from filling the screen, since the
// sender decides how long a path is.
func (t ruleTarget) shortLabel() string {
	const maxWidth = 100
	return shorten(t.label(), maxWidth)
}

func (m *Model) editResponseRule(r *store.Request) tea.Cmd {
	target := targetOf(r)
	status, body := m.store.GetResponseRule(target.slug, target.method, target.path)
	m.overlay = newRuleForm(target, status, string(body))
	return nil
}

func (m *Model) askDeleteResponseRule(r *store.Request) tea.Cmd {
	target := targetOf(r)
	if !m.store.HasResponseRule(target.slug, target.method, target.path) {
		m.setNotice("no Response Rule to delete for "+target.shortLabel(), false)
		return nil
	}
	m.askConfirm("Delete the Response Rule for "+target.shortLabel()+"?", func(m *Model) tea.Cmd {
		m.store.DeleteResponseRule(target.slug, target.method, target.path)
		m.setNotice("deleted the Response Rule for "+target.shortLabel(), false)
		return nil
	})
	return nil
}
