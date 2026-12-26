---
status: done
completed: 2026-12-26
depends-on: 02-run-app-in-terminal.md
---

# inspect-requests

**Goal**: Let the user browse Channels, their Requests and one Request's details with vim-like keys,
without live traffic disturbing what they are reading.

## Domain
- **Channel**: a named destination that groups Requests; its unique name is its **Slug**.
- **Served Response**: what was actually returned for a Request. It never changes.
- **Response Rule**: what will be returned for the next matching call. It can differ from the Served Response.
- **Cap**: at most 100 Requests are kept across all Channels; the oldest is removed first.

## Current state
- Spec 02 leaves `viewInspect` as a placeholder in package `tui`.
- `ListChannels` sorts by latest activity, so rows move when Requests arrive (`store/store.go:87`).
- `GetRequests` returns one Channel's Requests, newest first (`store/store.go:139`).

## Requirements
1. At 100 columns or wider, the view matches this layout, with the focused pane clearly marked:

   ```
   ┌ 1 Channels ───────┬ 3 Request ──────────────────────────┐
   │ > brave-fox-1234  │ POST /brave-fox-1234/users/123      │
   │   stripe-test     │ 2026-12-26 14:03:11                 │
   ├ 2 Requests ───────┤                                     │
   │ > POST /users/123 │ [Body]  Headers  Query  Response    │
   │   GET  /health    │ {                                   │
   │   POST /users     │   "name": "Ana"                     │
   │                   │ }                                   │
   └───────────────────┴─────────────────────────────────────┘
   ```

2. Below 100 columns, only the focused pane is shown, at full width. The same keys switch panes.
3. These keys work:

   | Keys | Action |
   |---|---|
   | `1` `2` `3` | Focus Channels, Requests or Detail |
   | `h` / `l` | Previous / next pane, stopping at the ends |
   | `j` / `k` | Move in a list, or scroll Detail |
   | `gg` / `G` | Top / bottom |
   | `ctrl-d` / `ctrl-u` | Half a page down / up |
   | `[` / `]` | Previous / next Detail tab |
   | `enter` | Channels → Requests; Requests → Detail |
   | `r` | Toggle pretty and raw body |
   | `/` | Filter the focused list |
   | `esc` | Clear the focused list's filter |

4. Selecting a Channel shows its Requests, newest first, without the Slug in the path. The root path shows as `/`.
5. Detail shows the method, full path and local time, plus four tabs: Body (the default), Headers, Query and Response.
6. Pretty mode indents JSON and lists form data as key-value pairs. Anything else, including invalid JSON, is shown as text. Raw mode shows the body unformatted. An empty body says so.
7. The Response tab shows the Served Response and, separately, what the next matching call will get, labelled as a Response Rule or the Default Response.
8. Long lines wrap in Detail and are shortened in lists, so nothing breaks the pane borders, including wide characters.
9. The filter applies as you type and ignores case. Channels match on Slug; Requests match on method or path. An active filter stays visible in its pane.
10. When Requests arrive, the selected Channel and Request stay selected even if their rows move. Detail keeps its tab and scroll position.
11. This also holds when the newest Request is selected. A marker such as `3 new` counts Requests that arrived in the selected Channel and match the filter. It clears when the user reaches the top of the list or changes Channel.
12. If the selected Request is removed, its nearest neighbour is selected.
13. If nothing is selected yet, the first Channel and Request to arrive are selected.
14. Empty panes say what to do, such as how to send a first Request, rather than being blank.

## Contracts
Uses from spec 01: `Request.ServedStatus`, `Request.ServedBody`, `(*Store).HasResponseRule`.
Uses from spec 02: `viewInspect`, `(*Model).startFilter`, `sanitizeText`, and the help data.

Provides, in package `tui`:

```go
type openRequestMsg struct{ slug, id string }
```

Handling it switches to the Inspect View, clears filters that would hide the Request, selects its Channel and the Request, and focuses Detail. If the Request no longer exists, it shows a notice and changes nothing.

```go
func (m *Model) selectedChannel() (*store.Channel, bool)
func (m *Model) selectedRequest() (*store.Request, bool)
func formatBody(contentType string, body []byte) string // pretty form, already sanitised
```

## Constraints / Non-goals
- Read-only. Creating, copying, clearing and editing belong to spec 04.
- `/` does nothing in Detail. Searching inside a body is out of scope.
- No mouse support.

## Architecture decisions
- Selection is tracked by Slug and Request ID, not row number, because sorting by latest activity moves rows.
- The selection does not jump to the newest Request even when it was on the newest one, because the user may be reading it. The Watch View is the place that follows traffic.
- `1`, `2` and `3` are only for panes. `w` is reserved for switching views in spec 05.

## References
- **Conventions**: extend the `tui` package and test style from spec 02.
- `docs/glossary.md` has the on-screen vocabulary.

## Verification
- **Setup**: `tmux` for the manual check.
- **Run**: `go vet ./... && go test -race ./... && go build -o mockapi .`
- **Done when**: all pass, with tests covering every key, stable selection during reordering and eviction, the new marker, filters, `openRequestMsg`, and rendered width at 100, 99 and 40 columns with wide characters and hostile text.
- **Manual check**: in `tmux`, send JSON, form and binary bodies to two Channels while reading one Request, and confirm the display stays put. Resize across 100 columns.
