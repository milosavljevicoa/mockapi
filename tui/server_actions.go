package tui

import (
	"fmt"
	"strconv"

	tea "charm.land/bubbletea/v2"
)

type serverActionDoneMsg struct {
	success string
	err     error
	prompt  overlay // the prompt that asked for the action, or nil
}

// runServerAction runs action outside Update, because starting and stopping can
// block for seconds. Only one runs at a time, since commands that overlap would
// finish in any order.
func (m *Model) runServerAction(progress, success string, prompt overlay, action func() error) tea.Cmd {
	if m.serverActionActive {
		m.setNotice("the server is still starting or stopping; try again in a moment", true)
		return nil
	}
	m.serverActionActive = true
	m.setNotice(progress, false)
	return func() tea.Msg {
		return serverActionDoneMsg{success: success, err: action(), prompt: prompt}
	}
}

func (m *Model) finishServerAction(done serverActionDoneMsg) tea.Cmd {
	m.serverActionActive = false
	// Moving can fail after the new port is already in use, so the server, not
	// the error, tells which port was used last.
	if port, running := m.server.Port(); running {
		m.lastPort = port
	}
	if done.err != nil {
		m.setNotice(done.err.Error(), true)
		return nil
	}

	m.setNotice(done.success, false)
	if done.prompt == nil {
		return nil
	}
	if m.overlay != done.prompt {
		// The user cancelled the prompt while the server was starting.
		return m.stopServer()
	}
	m.closeOverlay()
	return nil
}

func (m *Model) askPort() {
	m.askPrompt("Port", strconv.Itoa(m.lastPort), func(m *Model, value string) tea.Cmd {
		port, err := parsePort(value)
		if err != nil {
			m.setNotice(err.Error(), true)
			return nil
		}
		return m.listenOn(port, m.overlay)
	})
}

func (m *Model) listenOn(port int, prompt overlay) tea.Cmd {
	return m.runServerAction(
		fmt.Sprintf("starting on port %d", port),
		fmt.Sprintf("listening on port %d", port),
		prompt,
		func() error { return m.server.Start(port) },
	)
}

func (m *Model) stopServer() tea.Cmd {
	return m.runServerAction("stopping the server", "server stopped", nil, m.server.Stop)
}
