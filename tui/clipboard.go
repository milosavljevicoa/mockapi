package tui

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type copyDoneMsg struct {
	what string // as shown to the user
	err  error
}

// copyText copies in two ways, because not every terminal supports OSC 52 and
// OSC 52 does not report failure.
func (m *Model) copyText(text, what string) tea.Cmd {
	copyWithSystem := m.copyWithSystem
	return tea.Batch(tea.SetClipboard(text), func() tea.Msg {
		return copyDoneMsg{what: what, err: copyWithSystem(text)}
	})
}

func (m *Model) finishCopy(done copyDoneMsg) {
	if done.err != nil {
		m.setNotice(done.err.Error(), true)
		return
	}
	m.setNotice("copied "+done.what, false)
}

// copyWithSystemClipboard does nothing on systems other than macOS, where only
// OSC 52 is used.
func copyWithSystemClipboard(text string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	// pbcopy reads its input as ASCII if the locale does not say otherwise.
	cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cannot copy with pbcopy: %w", err)
	}
	return nil
}
