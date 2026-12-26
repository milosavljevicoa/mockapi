---
status: done
completed: 2026-12-26
depends-on: 01-capture-and-serve-requests.md
---

# run-app-in-terminal

**Goal**: Make `mockapi` a full-screen terminal application that controls the server, and provide the
shared input and message handling that later specs extend.

## Domain
- **Inspect View**: the three-pane layout for browsing Channels, Requests and one Request's details.
- **Watch View**: the live stream of Requests from all Channels, shown with bodies.
- **Cap**: the maximum number of Requests kept across all Channels, fixed at 100.

## Current state
- `main.go` reads `PORT`, `CAP`, `--port`, `--cap` and `--verbose`, then serves the API and capture (`main.go:16`–`main.go:48`).
- The default port is `9000` (`main.go:16`).
- The module has no dependencies and declares `go 1.22` (`go.mod:3`).
- **Unverified:** the lowest `go` version the libraries below require. Let `go get` raise the directive.

## Requirements
1. Running `mockapi` opens a full-screen application with the server stopped and a port prompt prefilled with `9000`.
2. `enter` starts the server on that port. `esc` closes the prompt and leaves the server stopped.
3. If starting fails, the error is shown and the prompt stays open with the typed value.
4. The bottom status bar always shows the mode, whether the server is running and on which port, the number of Requests out of 100, and `? help`. For example: `NORMAL   ● :9000   12/100 requests   ? help`.
5. The screen updates without a key press when the store changes.
6. `:` opens a command line. `enter` runs the command and `esc` cancels. These commands exist:

   | Command | Result |
   |---|---|
   | `:start [port]` | Starts the server. Without a port, opens the port prompt prefilled with the last used port, or `9000`. If already running, says so and suggests `:port`. |
   | `:stop` | Stops the server and keeps all data |
   | `:port <n>` | Moves the server to port `n`, or starts it there if stopped |
   | `:help` | Opens help |
   | `:q` | Quits |

7. An unknown command or invalid argument shows an error and changes nothing. A failed port change leaves the running server alone.
8. `?` opens a help screen listing the keys and commands that exist. `esc` or `?` closes it, and it scrolls if it doesn't fit.
9. `ctrl-c` quits from every mode. Neither it nor `:q` asks for confirmation.
10. Quitting stops the server and restores the terminal.
11. While text is being typed, letters go to the input and never trigger normal-mode keys.
12. Below 40 columns or 10 rows, the screen shows only "terminal too small". It recovers when enlarged, without losing state.
13. Starting, stopping and moving the server never freeze the screen.

## Contracts
Uses from spec 01: `store.New`, `(*store.Store).Changes`, `(*store.Store).ListRequests`, `server.New`, and `(*server.Server).Start`, `Stop` and `Port`.

Provides, in a new package `tui`:

```go
func New(st *store.Store, srv *server.Server) Model // implements tea.Model

type viewID int
const (
    viewInspect viewID = iota // the initial view
    viewWatch
)
// Model has a field `view viewID`

func (m *Model) setNotice(text string, isError bool)
func (m *Model) askPrompt(label, initial string, onSubmit func(m *Model, value string) tea.Cmd)
func (m *Model) askConfirm(question string, onYes func(m *Model) tea.Cmd) // y confirms; n or esc cancels
func (m *Model) startFilter(initial string, onChange func(m *Model, value string)) // calls onChange on every edit; enter keeps the value, esc sends ""
func sanitizeText(s string) string // makes captured text safe to print; keeps newlines, expands tabs
```

Later specs add commands and help entries, so keep both as data that can be extended, not one fixed switch or string.

## Constraints / Non-goals
- Both views may be an empty placeholder here. Specs 03 and 05 fill them in.
- Do not list `:new` or `:clear` yet. Spec 04 adds them.
- No flags or environment variables, and no headless mode.
- Do not delete `handler/` or `ui/`. Spec 06 does.

## Architecture decisions
- Use Bubble Tea with Lip Gloss and Bubbles. The project had no dependencies, but a hand-written terminal UI is not worth maintaining, and the result is still one binary.
- Use the v2 modules: `charm.land/bubbletea/v2` v2.4.1, `charm.land/lipgloss/v2` v2.1.1 and `charm.land/bubbles/v2` v2.2.2. Their API differs from v1: `View` returns `tea.View`, and key presses arrive as `tea.KeyPressMsg`. Check with `go doc` rather than memory.
- **Unverified:** the `tea.View` field that turns on the alternate screen. Check `go doc charm.land/bubbletea/v2.View`.
- `sanitizeText` exists because an escape sequence in a captured body could otherwise alter the screen or clipboard.

## References
- `docs/server-lifecycle.md` holds the business rules.
- **Conventions**: tests beside the code; drive `Model` with messages and assert on state and rendered text.

## Verification
- **Setup**: `tmux` for the manual check.
- **Run**: `go vet ./... && go test -race ./... && go build -o mockapi .`
- **Done when**: all pass, with tests covering the port prompt, every command, a taken port, typing `q` or `w` in an input, the small screen, and `sanitizeText` with escape sequences and invalid UTF-8.
- **Manual check**: in `tmux`, start on a free port, `curl` it and see the count change without a key press. Then move ports, stop, and quit with `:q` and with `ctrl-c`. The terminal must be normal afterwards.
