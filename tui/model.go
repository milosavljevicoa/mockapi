// Package tui is the full-screen terminal application.
package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"mockapi/server"
	"mockapi/store"
)

const (
	defaultPort = 9000

	minWidth  = 40
	minHeight = 10
)

type viewID int

const (
	viewInspect viewID = iota
	viewWatch
)

type notice struct {
	text    string
	isError bool
}

// Model is the application state. The store and the server hold the captured
// data and the port, so Model reads those from them instead of keeping copies.
type Model struct {
	store  *store.Store
	server *server.Server

	width, height int
	widthMethod   ansi.Method // how the renderer measures combined characters
	view          viewID
	overlay       overlay // nil in normal mode
	notice        notice
	previousKey   string // in normal mode, for sequences such as gg and dd
	inspect       inspectState
	watch         watchState

	copyWithSystem func(text string) error
	runInTerminal  func(tea.ExecCommand, tea.ExecCallback) tea.Cmd

	lastPort           int
	serverActionActive bool
}

// New returns the application with the server as given and the port prompt open.
func New(st *store.Store, srv *server.Server) Model {
	m := Model{
		store:          st,
		server:         srv,
		copyWithSystem: copyWithSystemClipboard,
		runInTerminal:  tea.Exec,
		lastPort:       defaultPort,
		inspect:        inspectState{tab: tabBody, isShowingAll: true, layouts: &historyLayouts{}},
		watch:          watchState{entries: &watchEntryCache{}},
	}
	m.askPort()
	return m
}

type storeChangedMsg struct{}

func waitForStoreChange(st *store.Store) tea.Cmd {
	return func() tea.Msg {
		<-st.Changes()
		return storeChangedMsg{}
	}
}

func (m Model) Init() tea.Cmd {
	return waitForStoreChange(m.store)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.handle(msg)
	m.syncWatch()
	m.forgetDistantLayouts()
	return m, cmd
}

func (m *Model) handle(msg tea.Msg) tea.Cmd {
	m.syncSelection()

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.correctHistoryLine(historyPage.notPastEnd)
		return nil
	case tea.ModeReportMsg:
		// Bubble Tea switches its renderer on the same report.
		if msg.Mode == ansi.ModeUnicodeCore && !msg.Value.IsNotRecognized() && !msg.Value.IsPermanentlyReset() {
			m.widthMethod = ansi.GraphemeWidth
		}
		return nil
	case storeChangedMsg:
		return waitForStoreChange(m.store)
	case serverActionDoneMsg:
		return m.finishServerAction(msg)
	case copyDoneMsg:
		m.finishCopy(msg)
		return nil
	case editorDoneMsg:
		m.finishEditor(msg)
		return nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case tea.PasteMsg:
		if m.isTooSmall() {
			return nil
		}
	}
	if m.overlay != nil {
		return m.overlay.update(m, msg)
	}
	return nil
}

func (m *Model) handleKey(key tea.KeyPressMsg) tea.Cmd {
	if key.String() == "ctrl+c" {
		return tea.Quit
	}
	if m.isTooSmall() {
		return nil
	}

	m.notice = notice{}
	if m.overlay != nil {
		return m.overlay.update(m, key)
	}
	return m.handleNormalKey(key)
}

func (m *Model) handleNormalKey(key tea.KeyPressMsg) tea.Cmd {
	name := key.String()
	if name == m.previousKey && (name == "g" || name == "d") {
		name += name
	}
	m.previousKey = name

	switch name {
	case ":":
		m.openCommandLine()
		return nil
	case "?":
		m.openHelp()
		return nil
	case "w":
		m.toggleView()
		return nil
	case "q":
		return tea.Quit
	}
	if m.view == viewWatch {
		m.handleWatchKey(name)
		return nil
	}
	return m.handleInspectKey(name)
}

func (m Model) isTooSmall() bool {
	return m.width < minWidth || m.height < minHeight
}

// showNotice shows text above the status bar until the next key press.
func (m *Model) showNotice(text string) {
	m.notice = notice{text: sanitizeText(text)}
}

// showError is showNotice for something that went wrong.
func (m *Model) showError(text string) {
	m.notice = notice{text: sanitizeText(text), isError: true}
}
