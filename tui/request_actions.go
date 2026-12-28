package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

func (m *Model) withFocusedRequest(act func(m *Model, r *store.Request) tea.Cmd) tea.Cmd {
	if m.inspect.focus == paneChannels {
		m.showNotice("move to Endpoints or History first")
		return nil
	}
	request, ok := m.selectedRequest()
	if !ok {
		m.showNotice("no Request is selected")
		return nil
	}
	return act(m, request)
}

func (m *Model) copyRequestBody(r *store.Request) tea.Cmd {
	if len(r.Body) == 0 {
		m.showNotice("this Request has no body to copy")
		return nil
	}
	return m.copyText(string(r.Body), fmt.Sprintf("the body (%d bytes)", len(r.Body)))
}

func (m *Model) editResponseRule(r *store.Request) tea.Cmd {
	target := endpointOf(r)
	status, body := m.store.GetResponseRule(target.slug, target.method, target.path)
	m.overlay = newRuleForm(target, status, string(body))
	return nil
}

func (m *Model) askDeleteResponseRule(r *store.Request) tea.Cmd {
	target := endpointOf(r)
	if !m.store.HasResponseRule(target.slug, target.method, target.path) {
		m.showNotice("no Response Rule to delete for " + target.shortLabel())
		return nil
	}
	m.askConfirm("Delete the Response Rule for "+target.shortLabel()+"?", func(m *Model) tea.Cmd {
		m.store.DeleteResponseRule(target.slug, target.method, target.path)
		m.showNotice("deleted the Response Rule for " + target.shortLabel())
		return nil
	})
	return nil
}
