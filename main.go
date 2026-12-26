package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"mockapi/server"
	"mockapi/store"
	"mockapi/tui"
)

const requestCap = 100

func main() {
	st := store.New(requestCap)
	srv := server.New(st)
	if err := run(tea.NewProgram(tui.New(st, srv)), srv); err != nil {
		fmt.Fprintln(os.Stderr, "mockapi:", err)
		os.Exit(1)
	}
}

// run stops the server after the program ends rather than on a quit key,
// because signals end the program without reaching the model.
func run(program *tea.Program, srv *server.Server) error {
	_, err := program.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		err = nil
	}
	return errors.Join(err, srv.Stop())
}
