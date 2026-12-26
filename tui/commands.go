package tui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
)

type command struct {
	name             string
	params           string // as shown to the user, such as "[port]"
	minArgs, maxArgs int
	help             string
	run              func(m *Model, args []string) tea.Cmd
}

func (c command) usage() string {
	return strings.TrimSpace(":" + c.name + " " + c.params)
}

// commands is a function because :help reads the list it belongs to, which Go
// does not allow for a package variable.
func commands() []command {
	return []command{
		{name: "start", params: "[port]", maxArgs: 1, help: "Start the server", run: runStart},
		{name: "stop", help: "Stop the server and keep all data", run: runStop},
		{name: "port", params: "<n>", minArgs: 1, maxArgs: 1, help: "Move the server to port n, or start it there", run: runPort},
		{name: "new", params: "[slug]", maxArgs: 1, help: "Create a Channel, with a random Slug if none is given", run: runNew},
		{name: "clear", help: "Clear the selected Channel's Requests", run: runClear},
		{name: "help", help: "Open help", run: runHelp},
		{name: "q", help: "Quit", run: runQuit},
	}
}

func (m *Model) openCommandLine() {
	m.overlay = &textOverlay{
		mode:  "COMMAND",
		input: newTextInput(":", ""),
		onSubmit: func(m *Model, line string) tea.Cmd {
			m.closeOverlay()
			return m.runCommandLine(line)
		},
	}
}

func (m *Model) runCommandLine(line string) tea.Cmd {
	words := strings.Fields(line)
	if len(words) == 0 {
		return nil
	}

	name, args := words[0], words[1:]
	for _, c := range commands() {
		if c.name != name {
			continue
		}
		if len(args) < c.minArgs || len(args) > c.maxArgs {
			m.setNotice("usage: "+c.usage(), true)
			return nil
		}
		return c.run(m, args)
	}
	m.setNotice(fmt.Sprintf("unknown command :%s", name), true)
	return nil
}

func runStart(m *Model, args []string) tea.Cmd {
	if port, running := m.server.Port(); running {
		m.setNotice(fmt.Sprintf("already running on port %d; use :port <n> to move", port), true)
		return nil
	}
	if len(args) == 0 {
		m.askPort()
		return nil
	}
	return runPort(m, args)
}

func runPort(m *Model, args []string) tea.Cmd {
	port, err := parsePort(args[0])
	if err != nil {
		m.setNotice(err.Error(), true)
		return nil
	}
	return m.listenOn(port, nil)
}

func runStop(m *Model, _ []string) tea.Cmd {
	return m.stopServer()
}

func runNew(m *Model, args []string) tea.Cmd {
	if err := m.createChannel(strings.Join(args, "")); err != nil {
		m.setNotice(err.Error(), true)
	}
	return nil
}

func runClear(m *Model, _ []string) tea.Cmd {
	return m.withSelectedChannel((*Model).askClearRequests)
}

func runHelp(m *Model, _ []string) tea.Cmd {
	m.openHelp()
	return nil
}

func runQuit(*Model, []string) tea.Cmd {
	return tea.Quit
}

func parsePort(text string) (int, error) {
	port, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return 0, fmt.Errorf("invalid port %q: enter a number", text)
	}
	return port, nil
}
