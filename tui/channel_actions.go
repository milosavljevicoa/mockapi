package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"mockapi/store"
)

func (m *Model) askNewChannel() {
	m.askPrompt("Slug (blank for a random one)", "", func(m *Model, value string) tea.Cmd {
		if err := m.createChannel(value); err != nil {
			m.showError(err.Error())
			return nil
		}
		m.closeOverlay()
		return nil
	})
}

// createChannel creates and selects a Channel. A blank slug generates one.
func (m *Model) createChannel(slug string) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		slug = store.GenerateSlug(func(candidate string) bool {
			_, exists := m.store.GetChannel(candidate)
			return exists
		})
	}
	if err := store.ValidateSlug(slug); err != nil {
		return err
	}
	if err := m.store.CreateChannel(slug); err != nil {
		return fmt.Errorf("cannot create %s: %w", slug, err)
	}

	m.revealChannel(slug)
	m.showNotice("created Channel " + slug)
	return nil
}

func (m *Model) withSelectedChannel(act func(m *Model, slug string) tea.Cmd) tea.Cmd {
	channel, ok := m.selectedChannel()
	if !ok {
		m.showNotice("no Channel is selected")
		return nil
	}
	return act(m, channel.Slug)
}

func (m *Model) copyChannelURL(slug string) tea.Cmd {
	port, running := m.server.Port()
	if !running {
		m.showError("start the server first")
		return nil
	}
	url := fmt.Sprintf("http://localhost:%d/%s", port, slug)
	return m.copyText(url, url)
}

func (m *Model) askClearRequests(slug string) tea.Cmd {
	count := len(m.store.GetRequests(slug))
	if count == 0 {
		m.showNotice(slug + " has no Requests to clear")
		return nil
	}
	question := fmt.Sprintf("Clear %s from %s?", requestCount(count), slug)
	m.askConfirm(question, func(m *Model) tea.Cmd {
		// Requests may have arrived or been removed since the question.
		cleared := len(m.store.GetRequests(slug))
		m.store.ClearRequests(slug)
		m.showNotice(fmt.Sprintf("cleared %s from %s", requestCount(cleared), slug))
		return nil
	})
	return nil
}

func requestCount(n int) string {
	if n == 1 {
		return "1 Request"
	}
	return fmt.Sprintf("%d Requests", n)
}
