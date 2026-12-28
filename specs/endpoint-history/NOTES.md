# Notes: Endpoint History

What each agent learned, for the next one. This is not a spec; do not run it.

## Exploration

Checked 2026-12-28 on `main` at `cbb6274`, before spec 01. Line numbers are from then. `make test` passes.

### Corrected locations

- `GetRequests` is at `store/store.go:179`. Line 201, given in spec 01, is inside `GetRequest`, which returns one Request.
- `ruleKey` is at `store/store.go:26`, not 27.
- `syncSelection` is called at `tui/model.go:88`. "All sections shown" is set at `tui/model.go:61`.
- `lastSeenID` (`tui/inspect.go:53`) exists only for the selected Channel; `selectChannel` replaces it (`:187`).
- The README's key table does not use the exact wording of `helpSections()` today. It is a shorter list that merges keys (`README.md:43-54`, `tui/help.go:31-48`). For example, `j` / `k` is "Move down / up" there, and "Move down / up in a list, or scroll Detail" in the help. The `1` / `2` / `3` row does match. Pane names are also in the image's alt text (`README.md:5`).
- `[` on the first tab and `]` on the last do nothing when one tab is shown: `showTab` returns before it resets the offset (`tui/inspect.go:134`).
- The third pane's title is `3 Request` now (`tui/inspect_view.go:140`); help and notices call it "Detail".

### Test helpers

- `newInspector(t)` (`tui/inspect_test.go:25`): 120x30, normal mode, server stopped, Cap 100 (`testCap`, `tui/model_test.go:20`).
- `add(slug, store.Request{...})` (`:47`) stores a Request and sends `storeChangedMsg`. `addWithoutSignal` (`:33`) only stores it. IDs are `r1`, `r2`, ... across all Channels, one second apart from `firstArrival`. `Path` is given without the Slug, and the method defaults to `GET`. `ServedStatus` stays 0 unless set.
- `receive(slug, path)` (`:53`) is `add` with only a path. `receiveMany` (`tui/watch_test.go:43`) gives every Request a different path, so each is its own Endpoint.
- `press` takes one key per argument (`keyPress`, `tui/model_test.go:121`). `press("g", "g")` tests the real key sequence; `press("gg")` sends one key named `gg`, which skips it.
- `screen()` renders without colours (`tui/model_test.go:117`). `detailPane()` (`tui/inspect_test.go:515`) returns the third pane's rows on a wide screen, without title or borders. `assertBorders` (`:742`) checks both borders.
- Copies are faked in `newApp` (`tui/model_test.go:45`); check them with `assertCopied` (`tui/actions_test.go:15`).
- The layout-counting test is `TestWatchViewLaysOutOnlyEntriesNearTheScreen` (`tui/watch_test.go:488`). It fills the store with 200 large entries, moves a little, then counts entries whose cached `layout.lines` is not nil, and allows at most 10. It depends on that cache staying on each entry.

### Existing behaviour that is easy to miss

- **`inspectState` and `inspectSelection` are compared with `!=` in tests** (`tui/inspect_test.go:485`, `:689`). A map or slice field in either stops the tests compiling.
- The selection is also copied by value to restore it after a cancelled filter (`tui/inspect.go:261`, `:271`). A map inside it would be shared with the copy, not restored.
- `View` and `Update` have value receivers (`tui/render.go:13`, `tui/model.go:81`). Changes made while drawing are lost unless they go through a pointer, as with `bodyLines`.
- `syncSelection` runs before a message is handled, not after (`tui/model.go:88`). `View` reads the live store, so it can draw after a removal that the selection has not caught up with. `syncWatch` runs after (`:83`).
- Several arrivals can share one signal (`store/store.go:59`), so one `storeChangedMsg` can add Requests to several Endpoints. `TestFirstArrivalIsSelected` covers this (`tui/inspect_test.go:616`).
- `/my-channel` and `/my-channel/` are different paths, but `pathInChannel` shows both as `/` (`tui/inspect.go:345`). A test expects both rows (`tui/inspect_test.go:389`).
- The stored path is URL-decoded (`server/capture.go:59`), so `/a%2Fb` and `/a/b` have the same path. Response Rules match the same way (`:39`).
- `selectRequest` treats index 0 of the filtered list as the newest, but marks everything in the Channel as seen, hidden Requests included (`tui/inspect.go:199`).
- `listLines` shortens each label from its end (`tui/inspect_view.go:221`), and `titleRule` does the same to titles (`:125`). At 100 columns the left panes have 31 columns of text.
- The method column is at most 7 wide, so longer methods push their path to the right (`tui/inspect_view.go:196`).
- `bodyLinesCache` covers only the Request's own body. The Served Response and next-response bodies are formatted again by every `detailLines` call (`tui/inspect_response.go:28`), and scrolling calls it twice per key: to move (`tui/inspect.go:165`) and to draw (`tui/inspect_view.go:160`).
- `r` also switches the response bodies to raw, because they share `renderBody` (`tui/inspect_view.go:348`).
- `halfPage` uses the whole pane's height (`tui/inspect.go:142`).
- At 40x10 a pane has 6 content rows, and 4 while a notice of 3 lines is shown (`tui/render.go:83`). Lines that do not fit are cut without an error (`:20-23`).
- In an 80-column terminal, a help action has 60 columns. "Edit the selected Request's Response Rule (Requests, Detail)" uses all 60, and `TestHelpListsEveryKeyAndCommand` (`tui/help_test.go:5`) fails if an action wraps.

### Tests tied to the current behaviour

- Titles and rows: `tui/inspect_test.go:104`, `:125`, `:142`, `:154`, `:457`, `:463`, `:535`, `:577`, `:665`, `:677`.
- Many Requests to one path, listed as separate rows: `TestMovingInRequests` (`:175`).
- One `lastSeenID` per Channel: the `TestNewRequestsMarker...` tests (`:526-578`).
- `detailOffset` read directly: `:236`, `:240`. `bodyLines.lines` read directly: `:781`.
- `h` and `l` keep the focus: `:167`.
- Hints: `:447`, `:594`, `:633-634`, `:645`. Notices: `tui/actions_test.go:245-254`. Key hints: `tui/key_hints_test.go:25-27`. Help: `tui/help_test.go:24-35`.
- `ruleTarget` is also used in `tui/rule_form.go:17`, `:36` and `tui/model_test.go:334`, `:356`. `paneRequests` and `paneDetail` are used in `tui/watch_test.go:134`, `:320`.

## Spec 01: what now exists

- **`tui/endpoint.go`:** `endpoint` (`label`, `shortLabel`, `pathInChannel`), `endpointOf(request)`, `endpointGroup` (an `endpoint` and its `history`, never empty), `groupByEndpoint`, `historyOf(requests, endpoint)`, `indexOfEndpoint`, and `seenRequests`, which gives the new counts.
- **`tui/inspect.go`:** `selectedHistory`, `stepInHistory`, `visibleEndpoints`. `h` / `l` go through `stepInFocusedPane`, which ignores the Channels pane.
- **Select a Request** with `m.selectRequest(history, index)`. It also sets the Endpoint, resets `detailOffset` if the Request changed, and marks everything as seen if `index` is 0. Pass the whole History, not a part of it. `markSeen(request)` clears a count without selecting.
- `inspectSelection` now holds `endpoint` (only the Slug when nothing is selected), `requestID`, `seen` and `detailOffset`. It is still compared with `!=` and copied to restore a cancelled filter, so `seen` points to a value that is never modified; `with` returns a new one.
- Panes are named `paneChannels`, `paneEndpoints` and `paneHistory`. `detailLines`, `detailOffset` and `detailTab` kept their names.
- `historyTitle` (`tui/inspect_view.go`) builds the third pane's title. `listLines` no longer shortens: labels and counts must already fit in `size.labelWidth()`.
- Tests: `tui/endpoint_test.go`, with `endpointRows`, `assertEndpointRows` and `receiveTimes(count, slug, path)`. `detailPane()` is now `historyPane()`.
- The README's alt text already names the new panes, but the image still shows the old layout.

Traps:

- `assertHides(" new")` also matches the key hint `h l newer/older`. Use `" new "`.
- The help action for `e` says "the Endpoint's", without "selected", to fit in 60 columns.
- In `tmux capture-pane` output, some rows contain tabs after a redraw, so borders look out of place. The screen is correct. Replace the tabs before checking columns (stops every 8 columns, but never past the last column of the pane, which `expand` does not know).

## Spec 02: what now exists

- **`tui/history_page.go`:** `historyPage` does all scrolling arithmetic (`scroll`, `end`, `within`, `notPastEnd`, `render`) on a `historyPosition` (index and line). `historyLayouts` caches the lines of the Requests near the screen, and `requestLayout` keeps a Request's `own` lines apart from `next` ("Next matching call").
- **`tui/inspect.go`:** `inspectSelection.line` replaces `detailOffset`. `selectRequest` always goes to the start of a Request; `selectPosition` goes to a line. `moveInHistory` moves within the scroll. `m.historyPage()` is for `Update`, `m.historyPageOf(size)` for drawing.
- **`tui/inspect_view.go`:** `historyHeader` (path and tab bar, which do not scroll), `requestLines` (what never changes, so it can be cached). `detailLines` and `bodyLinesCache` are gone.
- `requestLayout.separator` holds the blank row, line and blank row after every Request except the oldest (`requestSeparator`). They count as lines of the newer Request when scrolling, but get no bar.
- `selectionBar` (`tui/theme.go`) draws the bar in both views. `wrapLinesUpTo` (`tui/text_layout.go`) wraps and then shortens.
- Tests: `newReader(t, bodyLines...)`, `assertPosition`, `scrollRows` and `assertScrollStaysDuring` in `tui/history_page_test.go`.

Traps:

- Blank space below the oldest Request is allowed after a removal, because closing it would move the screen. Only scrolling, stepping and resizing apply the end of the scroll.
- `forgetDistantLayouts` runs after every `Update`, not while drawing: at 99 columns, `h` / `l` in the Endpoints pane lay out Requests that are never drawn.
- `historyPane()` in the tests used to skip the row beside the Endpoints title, which ends the left panes with `┤`.
- Fixed text can be too wide at 40 columns now that the bar takes 2: "Next matching call: Default Response" has to wrap.
- `tmux capture-pane -e` carries colours over from one line to the next. A renderer that resets at each line loses some.
