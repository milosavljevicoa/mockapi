# Implementation notes: facts checked before coding

Checked 2026-12-26 against the working tree at `5a4a3de`, with go1.27.5 on darwin/arm64.
"Tested" means run in a throwaway module. "Inferred" means not run. Line numbers are from before spec 01.

Library paths are under `$(go env GOMODCACHE)`:
`TEA` = `charm.land/bubbletea/v2@v2.4.1`, `LG` = `charm.land/lipgloss/v2@v2.1.1`, `BUB` = `charm.land/bubbles/v2@v2.2.2`,
`UV` = `github.com/charmbracelet/ultraviolet@v0.0.0-20261204153200-39a299002c94`.

## Unverified items, now settled

- **Go version (02):** `go 1.26.0`. All three libraries declare it (`TEA/go.mod:5`, `LG/go.mod:5`, `BUB/go.mod:3`). `go get` raised `go 1.22` to `go 1.26.0`; the three versions resolve together, build and vet (tested). The README's "Go 1.22+" (`README.md:32`) becomes 1.26+ in spec 06.
- **Alternate screen (02):** `View.AltScreen bool` (`TEA/tea.go:216`). Set it on every returned view: `v := tea.NewView(s); v.AltScreen = true`. Tested in tmux: on while running, off after quit.
- **`handler/` importers (06):** only `main.go:7`. Nothing else imports it once spec 02 replaces `main.go`, provided `server` and `tui` do not (inferred; their contracts do not need it). `server` must copy the capture code, not import it.

## Current state claims and references

- Every `file:line` claim in specs 01 to 06 is correct. Every existing file named under "References" exists.
- `docs/` and `specs/tui-rework/` are untracked, so `git grep` does not search them.

## Existing code: watch for (spec 01)

- `main.go:37` routes capture through `http.ServeMux`, which answers paths such as `/abc//x` with a `307` before the handler runs (tested). Use the capture handler directly as `http.Server.Handler`, or those calls are never recorded.
- `store/store.go:218` keeps the caller's `body` slice. Copy it.
- `handler/capture.go:42` rejects before reading the body. Requirement 4 needs the body read first.
- `net/http` drops the body for `204` and `304` but sends it for `205` (tested), so requirement 2's list is right.

## Bubble Tea v2

- `Model` is `Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() tea.View` (`TEA/tea.go:66`). Value receivers for these work alongside `(m *Model)` helpers (tested).
- `type KeyPressMsg Key` (`TEA/key.go:191`); `Key` has `Code`, `Text`, `Mod` (`TEA/key.go:302`). `tea.KeyMsg` is an interface that also matches releases; switch on `tea.KeyPressMsg`.
- Match on `msg.String()` (`UV/key.go:391`). Tested from tmux: `ctrl+c`, `ctrl+d`, `ctrl+s`, `ctrl+e`, `tab`, `esc`, `enter`, `space`, `?`, `G`, `:`, `/`. It is `ctrl+c`, not `ctrl-c`, and `space`, not `" "`. Do not use `Keystroke()`: it gives `shift+g` for `G`.
- In tests: `tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}`, `{Code: tea.KeyEnter}`, `{Code: tea.KeyEscape}`, `{Code: tea.KeyTab}`, `{Code: '?', Text: "?"}`, `{Code: 'G', Text: "G"}`.
- Pasted text arrives as `tea.PasteMsg{Content}` (`TEA/paste.go:5`), not as key presses. Forward it to the focused input.
- `ctrl+c` does not quit by itself; `Update` must return `tea.Quit`.
- An external SIGINT makes `Run` return `tea.ErrInterrupted`, and SIGTERM quits. Neither reaches `Update` (`TEA/tea.go:763`, `:895`). Stop the server after `Run` returns, not only in the quit key handler.
- `func SetClipboard(s string) tea.Cmd` (`TEA/clipboard.go:30`).
- `func ExecProcess(c *exec.Cmd, fn ExecCallback) tea.Cmd`, with `ExecCallback func(error) tea.Msg` (`TEA/exec.go:54`, `:60`). Tested: the callback receives a non-zero exit as an error, and the screen comes back.

## Bubbles v2 and Lip Gloss v2

Width and height are methods, not fields. `Update` returns a new value: `in, cmd = in.Update(msg)`. Inputs ignore keys until `Focus()`.

- **textinput:** `textinput.New()`, `SetWidth(n)`, `SetValue(s)`, `Focus() tea.Cmd` (`BUB/textinput/textinput.go:160`, `:208`, `:213`, `:272`). Width excludes the prompt and cursor: `SetWidth(20)` renders 23 columns with the default `"> "` prompt (tested).
- **textarea:** `textarea.New()`, `SetWidth(n)`, `SetHeight(n)` (`BUB/textarea/textarea.go:401`, `:1216`, `:1279`). Width is the full outer width; call it after setting `Prompt` and `ShowLineNumbers`.
- **viewport:** `viewport.New(viewport.WithWidth(w), viewport.WithHeight(h))`, then `SetWidth`, `SetHeight`, `SetContent`, `SetYOffset` (`BUB/viewport/viewport.go:27`, `:35`, `:43`, `:168`, `:178`, `:223`, `:461`). `SoftWrap = true` wraps. `SetContent` keeps the offset unless it is past the end (`:223`).
- The viewport's default keys include `f`, `b`, `u`, `d`, `space`, `h`, `l` (`BUB/viewport/keymap.go`). Set `KeyMap = viewport.KeyMap{}` and call its scroll methods, or unlisted keys will scroll.
- **Lip Gloss:** `Style.Width` and `Height` include the border (`LG/style.go:410`): `Width(20).Height(5)` with a border renders 20x5 (tested).

### Textarea traps for the rule form (spec 04)

- `ctrl+e` is bound to "line end" (`BUB/textarea/textarea.go`, `DefaultKeyMap` at `:91`). Handle `ctrl+e`, `ctrl+s`, `tab` and `esc` before forwarding keys.
- `SetValue` changes text (`BUB/internal/runeutil/runeutil.go`; tested): each CRLF becomes two newlines, a tab becomes four spaces, control characters are dropped. Convert CRLF to LF first. Tabs from `$EDITOR` do not survive in the form.
- `enter` stops adding lines at 99 lines (`MaxHeight`, `:32`, `:1964`). `MaxHeight = 0` removes that limit (tested).
- `SetValue` silently cuts text at 10,000 lines (`:36`, `:585`; tested). Raising it is not possible from outside.
- After `tea.SetClipboard` in tmux with default settings, `tmux show-buffer` was empty. Probably tmux's `set-clipboard` option (inferred). For the manual paste check, rely on `pbcopy` or set `set-clipboard on`.

## Spec 06

- **Ignored under `ui/`:** `node_modules/`, `lib/`, `.rescript-save` (empty), 11 `*.res.js` in `src/` and `src/components/`, and `static/` (`index.css`, `index.html`, `main.js`, `styles.css`). Nothing looks handwritten: each `.res.js` has a "Generated by ReScript" header and a tracked `.res` source; `lib/bs/___incremental/Api.res` is identical to `src/Api.res`; `static/styles.css` is a one-line stub. `node_modules/` was listed, not read. List again before deleting.
- **Final `git grep` today:** hits only in files to be deleted or rewritten: `ui/`, `handler/api.go`, `spec/PROJECT_SPEC.md`, the two old `specs/` folders, `README.md`, `Makefile`, `.gitignore:42`, `main.go:40`. None in `docs/`, `.claude/` or ADR-001, so "prints nothing" is reachable.
- **It depends on a deletion that is not ours:** `HEAD:.claude/skills/create-specs/SKILL.md:65` contains `npm run generate-models`. The file is deleted in the working tree, so `git grep` skips it. If it is restored, the grep prints that line, and spec 06 says to keep `.claude/`. Report it then; do not edit it. It does not refer to anything being removed.
- `.claude/settings.local.json` mentions npm and vite but is ignored by git, so it does not count.
- New files must avoid the pattern too. In Go tests, use a path such as `/_/x`, not `/_/api`. A trial `go.sum` had no accidental match; check the real one.
- **ADR-001 is kept but partly stale:** it mentions the dashboard (`:10`), a "configurable" cap and no external dependencies (`:14`). The spec does not ask for a change. Requirement 2 is not affected.
- `ADR-006` writes its status as `**Status**: Accepted` (`:3`); the others use `**Status:** Accepted` (`:4`).

## Spec 01: what now exists

- `store` (`store/store.go`, `store/models.go`): everything in the spec's contract. `SetResponseRule` copies `body`, and its errors are readable text that can go on screen. Listed slices are copies; the pointers in them are shared, so never modify a Request.
- `Changes()` signals only when something really changed: clearing an empty Channel or a failed `SetResponseRule` sends nothing. There is one consumer, so re-arm one receive per signal.
- `server` (`server/server.go`, `server/capture.go`): `New`, `Start`, `Stop`, `Port`. Create the store with `store.New(100)`; `server` does not set the Cap.
- **`Start` and `Stop` can block for about 2 seconds** (`stopGracePeriod`) when calls are in progress or a sender has just connected. Call them inside a `tea.Cmd`, never directly in `Update`. `Port()` never waits, so it is safe in `View`. It reports the new port, or stopped, while old calls drain.
- `Start` can return an error after a successful move, if closing the old port fails. Read `Port()` after an error instead of assuming the old state.
- If the listener fails by itself, `Port()` reports stopped, but nothing signals `Changes()`.
- A call whose body cannot be read in full (sender disconnects, or `Stop` cuts it off) is not recorded and creates no Channel.

Traps:

- **macOS shares ports:** listening on `:port` succeeds while another program holds `127.0.0.1:port`, `[::1]:port` or IPv4 `0.0.0.0:port`, and that program then gets the local calls (tested). `Start` dials both loopback addresses first and returns an error if something answers.
- For the same reason, in tests a port from `net.Listen("tcp", ":0")` may be held on loopback by an IDE. Skip those, as `freePort` in `server/server_test.go` does. Test failures seen before that fix came from JetBrains ports.
- `net/http` answers `OPTIONS *` itself unless `DisableGeneralOptionsHandler` is set.
- `http.Server.Shutdown` can return before `Serve` has registered the listener, which leaves the port open briefly. `Stop` waits for `Serve` to return.

## Spec 02: what now exists

- `main.go`: creates the store (`requestCap = 100`), the server and the program. `run` stops the server after the program ends, for `:q`, `ctrl-c` and signals. It no longer imports `handler`.
- `(*store.Store).Cap()` was added, so the status bar does not repeat the number 100.
- `tui` has everything in the spec's contract. Where to extend it:
  - **Commands:** add a `command` to `commands()` (`tui/commands.go`). It is checked against `minArgs`/`maxArgs` and appears in help by itself.
  - **Help:** add to `helpSections()` (`tui/help.go`).
  - **Normal-mode keys:** `handleNormalKey` (`tui/model.go`). **View content:** `Model.body(width, height)` (`tui/render.go`), which is a placeholder for both views.
  - **Store changes:** the `storeChangedMsg` case in `handle` (`tui/model.go`). Keep returning `waitForStoreChange`, or live updates stop.
  - **New input modes, such as the rule form:** implement `overlay`, plus `bodyOverlay` to replace the view (`tui/overlay.go`), and set `m.overlay`. An open overlay gets every message that `handle` does not consume, so letters never reach normal mode.
- **`askPrompt` stays open after `enter`.** `onSubmit` must call `m.closeOverlay()` to accept the value, or `m.setNotice(..., true)` to reject it and keep the typed text. `askConfirm` and `startFilter` close themselves.
- `setNotice` sanitises its text. The notice lasts until the next key press, wraps, and is cut at 3 lines. The body can shrink by a few rows while a notice is shown; use the `height` passed to `body`, or `m.bodyHeight()` in `Update`.
- Test helpers in `tui/model_test.go`: `newAppInNormalMode(t)`, then `press`, `typeText`, `runCommand`, `resize`, `screen`, `assertShows`, `assertMode`, `assertNotice`, `freePort`. `app.finish` runs commands synchronously, so never pass it `waitForStoreChange`: it blocks. Call `app.update(storeChangedMsg{})` and ignore the command.

Traps:

- Commands run concurrently and can finish in any order. `runServerAction` allows one server action at a time and rejects a second one with an error.
- `textinput` recalculates which part of a long value is visible only when the cursor passes an edge. Setting only the width can render the whole value. See `textOverlay.footer`.
- Inputs use the terminal's real cursor (`SetVirtualCursor(false)` and `View.Cursor`), so the blink command from `Focus()` can be ignored.
- A package variable that lists commands does not compile if one of them opens help, because help reads the list. That is why `commands` and `helpSections` are functions.

## Spec 03: what now exists

- **`tui/inspect.go`** (state and keys): `Model.inspect` (`inspectState`), `openRequestMsg{slug, id}`, `selectedChannel`, `selectedRequest`. Focus is `m.inspect.focus` (`paneChannels`, `paneRequests`, `paneDetail`).
  - **Add Inspect View keys** in `handleInspectKey`. It returns no command, so give it one when a key needs it.
  - **Select something** with `m.selectChannel(slug)`. It also resets the `N new` marker and Detail's scroll position. A Channel filter can hide a new Channel, and the next message then moves the selection: clear `m.inspect.filters[paneChannels]` if `!m.matchesChannelFilter(slug)`.
  - `syncSelection` runs at the start of every `handle`. After a store change, code can rely on a valid selection from the next message on.
- **Key sequences:** `handleNormalKey` turns `g`, `g` into `"gg"` with `m.previousKey`, for every view. Extend that condition for `dd`.
- **`tui/format_body.go`:** `formatBody(contentType, body)`. An empty body gives `""`. JSON objects and arrays are indented whatever the content type says. JSON that would exceed 16 MB when indented is shown as text.
- **`tui/text_layout.go`:** `wrapLines`, `wrapWords`, `shorten` and `sanitizeLine` (`sanitizeText` keeps newlines, and a path can contain one). Use these for captured text instead of Lip Gloss or `ansi` directly.
- **`server.ReceivableBody`** is now exported. It gives the body a sender really gets for `HEAD`, `204` and `304`.
- Formatting a large body on every key press is slow, so `bodyLinesCache` keeps the last one. The Watch View needs its own cache.
- Tests: `newInspector(t)` in `tui/inspect_test.go`, with `add`, `receive`, `assertSelected`, `assertFocus`, `assertHides`, `assertBorders`.

Traps:

- **Two ways to measure width.** Bubble Tea adds up single characters (`ansi.WcWidth`) until the terminal reports mode 2027, then measures combined characters (`ansi.GraphemeWidth`). Lip Gloss always uses the second. Pad with `m.widthMethod`, not `lipgloss.Width`, or borders move. Cut with the helpers above, which fit both.
- `ansi.Method.Truncate` and `Cut` (x/ansi v0.12.0) ignore their method in places. `shorten` avoids them.
- Emoji sequences (joined, skin tone, `U+FE0F`) are reduced to their first character on screen, because terminals disagree on their width.
- tmux 3.8a draws some Indic conjuncts one column narrower than Bubble Tea expects, so the border after them is one column off (seen with a Hindi word). Not fixed.

## Spec 04: what now exists

- **Keys:** `handleInspectKey` (`tui/inspect.go`) now returns a command. A repeated `g` or `d` arrives as `"gg"` or `"dd"`, in every view.
- **`tui/channel_actions.go`:** `createChannel`, `copyChannelURL`, `askClearRequests`, and `withSelectedChannel`, which shows a notice when no Channel is selected.
- **`tui/request_actions.go`:** `copyRequestBody`, `editResponseRule`, `askDeleteResponseRule`, `withFocusedRequest`, and `ruleTarget` (`label`, and `shortLabel` for questions and notices: a sender can make a path very long).
- **`tui/clipboard.go`:** `m.copyText(text, what)` copies with OSC 52 and `pbcopy`, then shows "copied <what>" or the error.
- **`tui/editor.go`:** `editorSession` runs `$EDITOR`. Its temporary directory exists only while `Run` does. **`tui/rule_form.go`:** `ruleForm`, mode `RULE`.
- **`bodyOverlay` changed:** its method is now `view(width, height)` and returns a cursor too, as does `Model.body`. `renderTextInput` draws a `textinput` at a given width.
- **`Model.copyWithSystem` and `Model.runInTerminal`** are replaceable. `newApp` in the tests already replaces both, so tests never touch the real clipboard. Check copies with `assertCopied` and `assertNothingCopied`.

Traps:

- **A stand-in `pbcopy` in tmux can be bypassed.** With `tmux new-session -e PATH=...`, the shell still found `/usr/bin/pbcopy` (probably macOS `path_helper`; inferred) and the real clipboard was overwritten. Run `export PATH=<dir>:/usr/bin:/bin` inside the session, and stop unless `command -v pbcopy` prints the stand-in.
- To see OSC 52 without reaching the real clipboard: a detached session on a private socket, `set -s set-clipboard on`, then `tmux show-buffer`.
- After a size change the textarea scrolls to its cursor only in `Update`, so `ruleForm.view` calls `Update(nil)`.
- The form keeps the exact text beside the textarea (`source` and `shown`), so tabs, CRLF and bodies over 10,000 lines are saved unchanged unless the user types in the body.
- `pbcopy` reads its input by locale, so `LC_ALL=en_US.UTF-8` is set for it.

## Spec 05: what now exists

- **`tui/watch.go`** (state, keys, title and hints): `Model.watch` (`watchState`), `handleWatchKey`, `toggleView`. **`tui/watch_page.go`**: `watchPage`, which does all scrolling and selection arithmetic. **`tui/watch_entry.go`**: `watchEntry` (a Request or a Rejected Request), its layout, and filtering.
- `handleNormalKey` handles `w` for both views, then passes other keys to the current view.
- While following, the position is always derived from the newest entry. While paused, `syncWatch` saves the corrected position after every `Update`; without it, an entry that arrives after the selected one is removed could take its place.
- The first line of the view is a title with `paused`, `N new` and the filter. Only `G` resumes following; reaching the newest entry with `j` does not.
- Tests: `newWatcher(t)` in `tui/watch_test.go`, with `reject`, `receiveMany`, `assertWatchSelected`, `assertFollowing`, `stream`. Speed: `go test ./tui -run xxx -bench Watch`.

Traps:

- Formatting takes about 25 ms per MB of JSON. Lay out only entries near the screen (`linesBefore` and `linesFrom` stop at a limit), and do not call `entryHeight` for every entry.
- Do not keep formatted bodies: a small body with deep nesting can take 16 MB once formatted. Entries keep only the lines shown and the last filter result.

## Spec 06: what changed

- Deleted: `ui/`, `handler/`, `spec/PROJECT_SPEC.md`, the two old `specs/` folders and `test_requests.sh`. The ignored files in `ui/` were listed and opened first; all were generated.
- Added ADR-007 (terminal application; supersedes ADR-002, 005 and 006) and ADR-008 (live updates; supersedes ADR-004). ADR-003 has a note about `/_/`.
- `make test` runs `go vet` and `go test -race`. The README's key tables use the exact wording of `helpSections()` and `commands()`, so change both together.

Traps:

- `go mod tidy` added two `go.sum` lines for `github.com/MakeNowJust/heredoc`, which only tests of dependencies need. Run it again after any dependency change.
- The README must avoid the words in the final `git grep`, even inside other words: "invited" contains one of them.
- Copying `tmux capture-pane` output of the help shows tabs in some rows (`:start`, `:new`). That comes from how the renderer moves the cursor, not from the help text.
