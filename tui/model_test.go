package tui

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"mockapi/server"
	"mockapi/store"
)

const testCap = 100

// app drives a Model the way Bubble Tea does, but runs commands synchronously.
type app struct {
	t     *testing.T
	model Model
	store *store.Store
	srv   *server.Server
	quit  bool

	systemCopies    []string
	systemCopyError error
	terminalCopies  []tea.Msg
}

func newApp(t *testing.T) *app {
	t.Helper()
	st := store.New(testCap)
	srv := server.New(st)
	t.Cleanup(func() {
		if err := srv.Stop(); err != nil {
			t.Errorf("Stop: %v", err)
		}
	})
	a := &app{t: t, model: New(st, srv), store: st, srv: srv}
	a.model.copyWithSystem = func(text string) error {
		a.systemCopies = append(a.systemCopies, text)
		return a.systemCopyError
	}
	a.model.runInTerminal = func(c tea.ExecCommand, done tea.ExecCallback) tea.Cmd {
		return func() tea.Msg { return done(c.Run()) }
	}
	a.resize(80, 24)
	return a
}

func newAppInNormalMode(t *testing.T) *app {
	t.Helper()
	a := newApp(t)
	a.press("esc")
	return a
}

// update delivers msg and returns the command without running it.
func (a *app) update(msg tea.Msg) tea.Cmd {
	next, cmd := a.model.Update(msg)
	a.model = next.(Model)
	return cmd
}

func (a *app) finish(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case tea.QuitMsg:
		a.quit = true
	case tea.BatchMsg:
		for _, c := range msg {
			a.finish(c)
		}
	default:
		if fmt.Sprintf("%T", msg) == fmt.Sprintf("%T", tea.SetClipboard("")()) {
			a.terminalCopies = append(a.terminalCopies, msg)
			return
		}
		a.finish(a.update(msg))
	}
}

func (a *app) press(keys ...string) {
	for _, key := range keys {
		a.finish(a.update(keyPress(key)))
	}
}

func (a *app) typeText(text string) {
	for _, r := range text {
		a.press(string(r))
	}
}

func (a *app) replaceInput(text string) {
	a.press("ctrl+u")
	a.typeText(text)
}

func (a *app) runCommand(line string) {
	a.press(":")
	a.typeText(line)
	a.press("enter")
}

func (a *app) resize(width, height int) {
	a.finish(a.update(tea.WindowSizeMsg{Width: width, Height: height}))
}

func (a *app) screen() string {
	return ansi.Strip(a.model.View().Content)
}

func keyPress(key string) tea.KeyPressMsg {
	switch key {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "shift+tab":
		return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}
	}
	if letter, ok := strings.CutPrefix(key, "ctrl+"); ok {
		return tea.KeyPressMsg{Code: rune(letter[0]), Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(key)[0], Text: key}
}

func (a *app) assertShows(want string) {
	a.t.Helper()
	if screen := a.screen(); !strings.Contains(screen, want) {
		a.t.Errorf("screen does not show %q:\n%s", want, screen)
	}
}

func (a *app) assertMode(want string) {
	a.t.Helper()
	if got := a.mode(); got != want {
		a.t.Errorf("mode = %s, want %s", got, want)
	}
}

// mode names what takes the input. The screen does not show it.
func (a *app) mode() string {
	switch o := a.model.overlay.(type) {
	case nil:
		return "NORMAL"
	case *commandLine:
		return "COMMAND"
	case *textOverlay:
		if o.input.Prompt == "/" {
			return "FILTER"
		}
		return "PROMPT"
	case *confirmOverlay:
		return "CONFIRM"
	case *helpOverlay:
		return "HELP"
	case *ruleForm:
		return "RULE"
	default:
		return fmt.Sprintf("%T", o)
	}
}

func (a *app) assertNotice(want string, wantError bool) {
	a.t.Helper()
	if got := a.model.notice; !strings.Contains(got.text, want) || got.isError != wantError {
		a.t.Errorf("notice = %+v, want %q with isError %t", got, want, wantError)
	}
}

func (a *app) assertStopped() {
	a.t.Helper()
	if port, running := a.srv.Port(); running {
		a.t.Errorf("server is running on port %d, want it stopped", port)
	}
	a.assertShows("○ stopped")
}

func (a *app) assertRunningOn(want int) {
	a.t.Helper()
	if port, running := a.srv.Port(); !running || port != want {
		a.t.Errorf("Port() = %d, %t, want %d, true", port, running, want)
	}
	a.assertShows(fmt.Sprintf("● :%d", want))
}

// freePort skips ports that another program holds on a loopback address only,
// because macOS still offers those as free.
func freePort(t *testing.T) int {
	t.Helper()
	for {
		l, err := net.Listen("tcp", ":0")
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		if !acceptsLocalCalls(port) {
			return port
		}
	}
}

func acceptsLocalCalls(port int) bool {
	for _, loopback := range []string{"127.0.0.1", "::1"} {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(loopback, strconv.Itoa(port)), time.Second)
		if err == nil {
			conn.Close()
			return true
		}
	}
	return false
}

func takenPort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	return l.Addr().(*net.TCPAddr).Port
}

func TestOpensFullScreenWithPortPromptAndStoppedServer(t *testing.T) {
	a := newApp(t)

	if !a.model.View().AltScreen {
		t.Error("the view does not use the alternate screen")
	}
	if a.model.view != viewInspect {
		t.Errorf("view = %v, want viewInspect", a.model.view)
	}
	a.assertMode("PROMPT")
	a.assertShows("Port: 9000")
	a.assertStopped()
}

func TestPortPromptEnterStartsServer(t *testing.T) {
	a := newApp(t)
	port := freePort(t)

	a.replaceInput(strconv.Itoa(port))
	a.press("enter")

	a.assertRunningOn(port)
	a.assertMode("NORMAL")
}

func TestPortPromptEscLeavesServerStopped(t *testing.T) {
	a := newApp(t)
	a.press("esc")
	a.assertMode("NORMAL")
	a.assertStopped()
}

func TestPortPromptEscWhileStartingLeavesServerStopped(t *testing.T) {
	a := newApp(t)
	a.replaceInput(strconv.Itoa(freePort(t)))

	starting := a.update(keyPress("enter"))
	a.press("esc")
	a.finish(starting)

	a.assertMode("NORMAL")
	a.assertStopped()
}

func TestPortPromptStaysOpenWhenStartingFails(t *testing.T) {
	taken := strconv.Itoa(takenPort(t))
	for value, wantError := range map[string]string{
		taken:   "cannot listen on port " + taken,
		"abc":   `invalid port "abc"`,
		"":      `invalid port ""`,
		"70000": "port must be between",
	} {
		t.Run(value, func(t *testing.T) {
			a := newApp(t)
			a.replaceInput(value)
			a.press("enter")

			a.assertNotice(wantError, true)
			a.assertShows(wantError)
			a.assertMode("PROMPT")
			a.assertShows("Port: " + value)
			a.assertStopped()
		})
	}
}

func TestPortPromptRecoversAfterError(t *testing.T) {
	a := newApp(t)
	a.replaceInput(strconv.Itoa(takenPort(t)))
	a.press("enter")

	port := freePort(t)
	a.replaceInput(strconv.Itoa(port))
	a.press("enter")

	a.assertRunningOn(port)
	a.assertMode("NORMAL")
}

func TestStatusBarAtEveryWidth(t *testing.T) {
	a := newAppInNormalMode(t)
	port := freePort(t)
	a.runCommand(fmt.Sprintf("port %d", port))
	for range 12 {
		a.store.AddRequest(&store.Request{ChannelSlug: "abc"})
	}
	if want := fmt.Sprintf(" ● :%d   12/100 requests ", port); !strings.HasPrefix(a.statusBar(), want) {
		t.Errorf("status bar = %q, want it to start with %q", a.statusBar(), want)
	}
	if !strings.HasSuffix(a.screen(), " ? help ") {
		t.Error("the help key is not at the right edge")
	}

	a.press(":")
	for width := minWidth; width <= 80; width++ {
		a.resize(width, minHeight)
		for _, want := range []string{fmt.Sprintf("● :%d", port), "12/100 requests", "? help"} {
			a.assertShows(want)
		}
	}
}

func TestScreenAlwaysFillsTheTerminalExactly(t *testing.T) {
	a := newAppInNormalMode(t)
	states := map[string]func(){
		"normal":         func() {},
		"long notice":    func() { a.model.showError(strings.Repeat("very long 世界 ", 50)) },
		"notice, prompt": func() { a.model.askPrompt("Slug", strings.Repeat("x", 200), nil) },
		"confirm":        func() { a.model.askConfirm("Clear 12 Requests from "+strings.Repeat("a", 50)+"?", nil) },
		"help":           a.model.openHelp,
		"rule form":      func() { openLongRuleForm(&a.model, "") },
		"form, notice":   func() { openLongRuleForm(&a.model, strings.Repeat("very long ", 50)) },
		"watch view": func() {
			a.model.closeOverlay()
			a.model.view = viewWatch
			for range 5 {
				a.store.AddRejected(&store.RejectedRequest{
					ID: "x", Method: strings.Repeat("M", 100), Path: strings.Repeat("/long 世界 \x1b[31m\n", 30), Body: []byte(strings.Repeat("世界 ", 2000)),
				})
			}
		},
		"delete rule": func() {
			a.model.askConfirm("Delete "+endpoint{path: strings.Repeat("/x", 9000)}.shortLabel()+"?", nil)
		},
	}
	for name, enter := range states {
		a.model.view = viewInspect
		enter()
		for _, size := range [][2]int{{40, 10}, {41, 11}, {80, 24}, {200, 60}} {
			a.resize(size[0], size[1])
			lines := strings.Split(a.screen(), "\n")
			if len(lines) != size[1] {
				t.Errorf("%s at %v: %d lines", name, size, len(lines))
			}
			for _, line := range lines {
				if width := lipgloss.Width(line); width > size[0] {
					t.Errorf("%s at %v: line is %d columns wide: %q", name, size, width, line)
				}
			}
		}
	}
}

func openLongRuleForm(m *Model, notice string) {
	target := endpoint{slug: "abc", method: "POST", path: strings.Repeat("/long 世界", 200)}
	m.overlay = newRuleForm(target, 200, strings.Repeat("long 世界 line\n", 100))
	m.showError(notice)
}

func TestStoreChangesUpdateTheScreenWithoutAKeyPress(t *testing.T) {
	a := newApp(t)
	wait := a.model.Init()

	for i := 1; i <= 2; i++ {
		received := make(chan tea.Msg, 1)
		go func() { received <- wait() }()
		a.store.AddRequest(&store.Request{ChannelSlug: "abc"})

		select {
		case msg := <-received:
			if wait = a.update(msg); wait == nil {
				t.Fatal("the model stopped listening for store changes")
			}
		case <-time.After(5 * time.Second):
			t.Fatal("no message after a store change")
		}
		a.assertShows(fmt.Sprintf("%d/100 requests", i))
	}
}

func TestQQuitsFromBothViews(t *testing.T) {
	for name, keys := range map[string][]string{"inspect": {"q"}, "watch": {"w", "q"}} {
		t.Run(name, func(t *testing.T) {
			a := newAppInNormalMode(t)
			a.press(keys...)
			if !a.quit {
				t.Error("q did not quit")
			}
		})
	}
}

func TestCtrlCQuitsFromEveryMode(t *testing.T) {
	modes := map[string]func(a *app){
		"NORMAL":  func(a *app) {},
		"PROMPT":  func(a *app) { a.model.askPort() },
		"COMMAND": func(a *app) { a.press(":") },
		"HELP":    func(a *app) { a.press("?") },
		"FILTER":  func(a *app) { a.model.startFilter("", func(*Model, string) {}) },
		"CONFIRM": func(a *app) { a.model.askConfirm("Sure?", nil) },
		"RULE":    func(a *app) { openLongRuleForm(&a.model, "") },
	}
	for mode, enter := range modes {
		t.Run(mode, func(t *testing.T) {
			a := newAppInNormalMode(t)
			enter(a)
			a.assertMode(mode)
			a.press("ctrl+c")
			if !a.quit {
				t.Error("ctrl-c did not quit")
			}
		})
	}
	t.Run("too small", func(t *testing.T) {
		a := newApp(t)
		a.resize(10, 5)
		a.press("ctrl+c")
		if !a.quit {
			t.Error("ctrl-c did not quit")
		}
	})
}

func TestSmallScreenKeepsState(t *testing.T) {
	a := newApp(t)
	a.replaceInput("81")

	for _, size := range [][2]int{{39, 24}, {80, 9}, {5, 2}} {
		a.resize(size[0], size[1])
		want := "terminal too small"[:min(size[0], len("terminal too small"))]
		if got := a.screen(); got != want {
			t.Errorf("at %v the screen shows %q, want %q", size, got, want)
		}
		a.press("x", "esc", "enter")
		a.finish(a.update(tea.PasteMsg{Content: "x"}))
	}

	a.resize(40, 10)
	a.assertMode("PROMPT")
	a.assertShows("Port: 81")
	a.assertStopped()
}

func TestServerActionsDoNotBlockUpdate(t *testing.T) {
	a := newApp(t)
	port := freePort(t)
	a.replaceInput(strconv.Itoa(port))

	starting := a.update(keyPress("enter"))
	a.assertStopped()
	a.finish(starting)
	a.assertRunningOn(port)

	target := freePort(t)
	a.press(":")
	a.typeText(fmt.Sprintf("port %d", target))
	moving := a.update(keyPress("enter"))
	a.assertRunningOn(port)
	a.finish(moving)
	a.assertRunningOn(target)

	a.press(":")
	a.typeText("stop")
	stopping := a.update(keyPress("enter"))
	a.assertRunningOn(target)

	a.runCommand("stop")
	a.assertNotice("still starting or stopping", true)
	a.press("?")
	a.assertMode("HELP")

	a.finish(stopping)
	a.assertStopped()
}

func TestStopKeepsData(t *testing.T) {
	a := newAppInNormalMode(t)
	port := freePort(t)
	a.runCommand(fmt.Sprintf("start %d", port))

	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	response, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/my-channel/x", port))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	a.runCommand("stop")
	a.assertStopped()
	a.assertShows("1/100 requests")
}
