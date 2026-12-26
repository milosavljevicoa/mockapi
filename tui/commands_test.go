package tui

import (
	"fmt"
	"strconv"
	"testing"
)

func TestStartCommandWithPort(t *testing.T) {
	a := newAppInNormalMode(t)
	port := freePort(t)
	a.runCommand(fmt.Sprintf("start %d", port))
	a.assertRunningOn(port)
	a.assertMode("NORMAL")
}

func TestStartCommandWithoutPortOpensPrompt(t *testing.T) {
	a := newAppInNormalMode(t)
	a.runCommand("start")
	a.assertMode("PROMPT")
	a.assertShows("Port: 9000")
	a.press("esc")

	first, last := freePort(t), freePort(t)
	a.runCommand(fmt.Sprintf("start %d", first))
	a.runCommand(fmt.Sprintf("port %d", last))
	a.runCommand("stop")
	a.runCommand(fmt.Sprintf("start %d", takenPort(t)))
	a.runCommand("start")
	a.assertShows("Port: " + strconv.Itoa(last))
}

func TestStartCommandWhileRunningSuggestsPort(t *testing.T) {
	a := newAppInNormalMode(t)
	port := freePort(t)
	a.runCommand(fmt.Sprintf("start %d", port))

	for _, line := range []string{"start", fmt.Sprintf("start %d", freePort(t))} {
		a.runCommand(line)
		a.assertNotice(fmt.Sprintf("already running on port %d; use :port", port), true)
		a.assertMode("NORMAL")
		a.assertRunningOn(port)
	}
}

func TestPortCommandStartsAndMoves(t *testing.T) {
	a := newAppInNormalMode(t)
	first, second := freePort(t), freePort(t)
	a.runCommand(fmt.Sprintf("port %d", first))
	a.assertRunningOn(first)
	a.runCommand(fmt.Sprintf("port %d", second))
	a.assertRunningOn(second)
}

func TestFailedPortChangeKeepsServerRunning(t *testing.T) {
	a := newAppInNormalMode(t)
	port := freePort(t)
	a.runCommand(fmt.Sprintf("port %d", port))

	for argument, wantError := range map[string]string{
		strconv.Itoa(takenPort(t)): "cannot listen on port",
		"0":                        "port must be between",
		"abc":                      "invalid port",
	} {
		a.runCommand("port " + argument)
		a.assertNotice(wantError, true)
		a.assertRunningOn(port)
	}
}

func TestHelpCommand(t *testing.T) {
	a := newAppInNormalMode(t)
	a.runCommand("help")
	a.assertMode("HELP")
}

func TestQuitCommand(t *testing.T) {
	a := newAppInNormalMode(t)
	a.runCommand("q")
	if !a.quit {
		t.Error(":q did not quit")
	}
}

func TestInvalidCommandsChangeNothing(t *testing.T) {
	for line, wantError := range map[string]string{
		"nope":      "unknown command :nope",
		"start 1 2": "usage: :start [port]",
		"start abc": `invalid port "abc"`,
		"stop now":  "usage: :stop",
		"port":      "usage: :port <n>",
		"port 1 2":  "usage: :port <n>",
		"help me":   "usage: :help",
		"q now":     "usage: :q",
	} {
		t.Run(line, func(t *testing.T) {
			a := newAppInNormalMode(t)
			a.runCommand(line)
			a.assertNotice(wantError, true)
			a.assertShows(wantError)
			a.assertMode("NORMAL")
			a.assertStopped()
			if a.quit {
				t.Error("the application quit")
			}
		})
	}
}

func TestCommandLineEscCancels(t *testing.T) {
	a := newAppInNormalMode(t)
	a.press(":")
	a.typeText("q")
	a.assertMode("COMMAND")
	a.assertShows(":q")
	a.press("esc")
	a.assertMode("NORMAL")
	if a.quit {
		t.Error("esc ran the command")
	}
}

func TestEmptyCommandDoesNothing(t *testing.T) {
	a := newAppInNormalMode(t)
	a.runCommand("  ")
	a.assertMode("NORMAL")
	a.assertNotice("", false)
}
