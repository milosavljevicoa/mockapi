package main

import (
	"io"
	"net"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mockapi/server"
	"mockapi/store"
	"mockapi/tui"
)

func TestQuittingStopsTheServer(t *testing.T) {
	const ctrlC = "\x03"

	for name, keys := range map[string]string{
		"q":       "q",
		"command": ":q\r",
		"ctrl-c":  ctrlC,
	} {
		t.Run(name, func(t *testing.T) {
			st := store.New(requestCap)
			srv := server.New(st)
			startOnFreePort(t, srv)

			model, _ := tui.New(st, srv).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			model, _ = model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			program := tea.NewProgram(model,
				tea.WithInput(strings.NewReader(keys)),
				tea.WithOutput(io.Discard),
				tea.WithWindowSize(80, 24))

			if err := run(program, srv); err != nil {
				t.Fatal(err)
			}
			if port, running := srv.Port(); running {
				t.Errorf("the server is still running on port %d", port)
			}
		})
	}
}

func startOnFreePort(t *testing.T, srv *server.Server) {
	t.Helper()
	const attempts = 20
	var err error
	for range attempts {
		var l net.Listener
		if l, err = net.Listen("tcp", ":0"); err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if err = srv.Start(port); err == nil {
			return
		}
	}
	t.Fatalf("no free port: %v", err)
}
