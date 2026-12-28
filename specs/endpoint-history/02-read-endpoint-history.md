---
status: done
completed: 2026-12-28
depends-on: 01-group-requests-by-endpoint.md
---

# read-endpoint-history

**Goal**: Show every Request of the selected Endpoint in full, one after another in one scroll, so the
user can read and compare the whole History without opening Requests one by one.

## Domain
- **Endpoint**: a Channel, method and exact path, without the query.
- **History**: the Requests of one Endpoint, newest first.
- **Served Response**: what was actually returned for a Request. It never changes.
- **Section**: Headers, Query, Body or Response of a Request; one tab each.

## Current state
- Spec 01 groups Requests by Endpoint. The third pane is titled `3 History · 2 of 12 · 14:02:41` but shows only the selected Request, and `h` / `l` step to newer and older ones.
- `detailLines` builds all lines of the pane and `detailOffset` is a line number in them (`tui/inspect_view.go:286`, `tui/inspect.go:163`).
- `a`, `[`, `]` and `r` reset that offset (`tui/inspect.go:99-108`), except `[` on the first tab and `]` on the last, which do nothing (`tui/inspect.go:134`). All sections are shown by default (`New` in `tui/model.go`), and the tab bar only when one is shown (`tui/inspect_view.go:297`).
- `bodyLinesCache` keeps one formatted body (`tui/inspect_view.go:361`).
- `responseLines` shows the Served Response and then "Next matching call" (`tui/inspect_response.go:12`).
- The Watch View stores its position as entry + row and lays out only entries near the screen (`tui/watch_page.go:8-23`).
- `docs/images/inspect-view.png` is 2224 x 1504 pixels.

## Requirements
1. The pane shows all Requests of the History, newest first, in one scroll. Each starts with its local date and time and served status, followed by its sections:

   ```
   ╭ 3 History · 2 of 12 · 14:02:41 ─────╮
   │ POST /shop/users/1                  │
   │                                     │
   │ ▌ 2026-12-28 14:02:41   200         │
   │ ▌ ── Headers ──                     │
   │ ▌ ...                               │
   │   2026-12-28 14:01:07   500         │
   │   ── Headers ──                     │
   ```

   Between two Requests there is a blank row, a faint line across the pane and another blank row, without the bar. They belong to the newer of the two, and there are none below the oldest.

2. Bodies are shown in full, never cut after a number of lines.
3. The method and full path appear once, above the scroll, and do not scroll. They wrap to at most 3 lines and are then shortened. When only one section is shown, the tab bar is fixed there too. At the smallest supported screen, 40x10, and while a notice is shown, at least one line still scrolls; the path gives up lines for it if needed.
4. The Request at the top of the scroll is the selected one. A bar marks its lines, and the title, `Y` and the new counts follow it. Scrolling to the newest Request clears its Endpoint's new count.
5. `j` / `k` scroll by a line and `ctrl-d` / `ctrl-u` by half of the scrolling area. `gg` goes to the start of the newest Request.
6. The oldest Request can scroll until its start is at the top, with blank space below if it is short. If it is taller than the area, scrolling ends when its last line is at the bottom. `G` goes to this end.
7. `l` and `h` go to the start of the next older or newer Request. At the ends of the History nothing moves. `space` goes to the start of the selected Request. These keys work from the Endpoints pane too.
8. `a`, `[`, `]` and `r` apply to every Request in the History. They keep the selected Request and go to its start.
9. All sections are still shown by default.
10. "Next matching call" appears only under the newest Request. Every Request shows its own Served Response.
11. When Requests arrive or are removed elsewhere in the History, the lines on screen stay where they are. The one exception is when the user is reading "Next matching call": that block moves to the new newest Request, so the position becomes at most the end of the Request being read, including its separator.
12. If the selected Request is removed, the oldest one left is selected, at its start.
13. Selecting an Endpoint, or opening a Request from the Watch View, goes to the start of the selected Request.
14. After a resize, the same Request stays selected.
15. Drawing or scrolling lays out only Requests near the screen, and pressing `j` does not format a body again. Formatted bodies far from the screen are not kept in memory.
16. The help screen, key hints and README describe the new behaviour, and the README image shows the new layout.

## Contracts
Uses from spec 01, in package `tui`:

```go
type endpoint struct{ slug, method, path string }
func (m *Model) selectedHistory() []*store.Request // newest first
func (m *Model) stepInHistory(steps int)           // positive steps go to older Requests
```

`stepInHistory` goes to the start of the Request, as in requirement 7.

## Constraints / Non-goals
- No diff between two Requests.
- No search inside the History; `/` does nothing in this pane.
- Do not change how the Watch View looks or behaves.
- Do not store formatted bodies for the whole History: a small body with deep nesting can take 16 MB once formatted.

## Architecture decisions
- One long scroll was chosen over a separate list of times above one Request, because the user wants to see every Request, not only choose one.
- The selection follows the scroll. If only `h` / `l` changed it, `Y` could copy a body that is not on screen.
- `h` / `l` first kept the line, to compare the same part of two bodies. After trying it, the user chose the start of the Request.
- The position is a Request ID plus a line inside that Request, not a line number in the whole scroll. Requests added above then do not move the screen, and nothing above needs to be laid out. Formatting takes about 25 ms per MB, so laying out 100 large bodies would freeze the screen. A short pause on one very large body is acceptable.
- `watchPage` cannot be used unchanged: it is tied to `watchEntry`, lists the oldest first, selects differently, and its `at` method (`tui/watch_page.go:65`) allows no blank space at the end.

## References
- **Example to copy**: `tui/watch_page.go` for positions and lazy layout; `markedLines` in `tui/watch_entry.go` for the bar.
- **Conventions**: `newInspector` in `tui/inspect_test.go`. The layout-counting test near `tui/watch_test.go:488` shows how to test laziness without measuring time.
- `docs/inspect-view.md` has the business rules.
- `specs/tui-rework/NOTES.md` lists traps with text width, `tmux` and memory.

## Verification
- **Setup**: `tmux`, `curl`, and the installed Google Chrome for the image.
- **Run**: `make test && make build`
- **Done when**: all pass, with tests for each of requirements 1 to 15. They include: a Request arriving and one being removed while the user reads the middle of a body, `h` / `l` between Requests of different lengths, both cases of requirement 6, a very long path at 40x10, and borders at 100, 99 and 40 columns with wide and hostile text.
- **Manual check**:
  - In `tmux`, send JSON, form and empty bodies to one Endpoint. Scroll, step, press `a` and `[` / `]`, and confirm the screen stays still while more Requests arrive. Repeat at 100, 99 and 40 columns, and with bodies of several MB.
  - For requirement 16, render the `tmux` output of the Inspect View to a 2224 x 1504 PNG with headless Chrome, using invented data, and compare it with the current image. If it does not look as good, keep the old image and tell the user, who will take it.
