---
status: done
completed: 2026-12-28
---

# group-requests-by-endpoint

**Goal**: Show one row per Endpoint instead of one per Request, so repeated calls no longer bury other
Endpoints, and let the user step through the Requests of the selected one.

## Domain
- **Request**: one captured inbound HTTP call. Do not name it "call" or "hit".
- **Endpoint**: a Channel, method and exact path. The query is not part of it, so `POST /shop/a` and `POST /shop/a?x=1` share one, while `GET /shop/a` is another.
- **History**: the Requests of one Endpoint, newest first.
- **Response Rule**: the status and body to return for one Endpoint.
- **Cap**: at most 100 Requests are kept across all Channels; the oldest is removed first.

## Current state
- The store keeps one flat list; `GetRequests(slug)` returns a Channel's Requests, newest first (`store/store.go:179`).
- The Requests pane shows one row per Request (`tui/inspect_view.go:188`), from `visibleRequests` (`tui/inspect.go:304`).
- The selection holds a Slug and a Request ID, not row numbers (`tui/inspect.go:50`).
- `syncSelection` repairs the selection before every message is handled (`tui/inspect.go:219`, called in `handle` in `tui/model.go`).
- One `lastSeenID` per Channel drives the "N new" title (`tui/inspect.go:310`).
- `ruleTarget` already holds a Slug, method and path (`tui/request_actions.go:33`).
- `h` and `l` are not used in the Inspect View (`tui/inspect.go:77`).
- Detail shows the selected Request only (`tui/inspect_view.go:286`).

## Requirements
1. The second pane is titled `2 Endpoints` and has one row per Endpoint of the selected Channel that has Requests. A row shows the method, the path without the Slug, and the number of Requests:

   ```
   > POST /users/1   12
     GET  /ping      40  +3
   ```

   When a row is too narrow, the path is shortened and the counts stay visible.
2. The Endpoint with the most recent Request comes first. When rows move, the same Endpoint and Request stay selected.
3. Moving to another Endpoint selects its newest Request. Movement that ends on the same Endpoint, such as `k` on the first row, keeps the selected Request.
4. `l` selects the next older Request in the History and `h` the next newer one, stopping at the ends. Both work in the Endpoints and Detail panes. In the Channels pane they do nothing.
5. The third pane's title shows the position in the History and the local time of the selected Request: `3 History · 2 of 12 · 14:02:41`. Position 1 is the newest. With nothing selected it is `3 History`.
6. `+N` on a row counts the Requests that arrived since the user last viewed that Endpoint's newest Request. An Endpoint that appears while its Channel is selected counts all its Requests. Zero is not shown.
7. Viewing an Endpoint's newest Request, by selecting the Endpoint or with `h`, clears its count. Selecting another Channel clears all counts. Removed Requests are not counted.
8. The second pane's title shows the total, such as `2 Endpoints · 3 new`, counting only Endpoints that match the filter.
9. `/` in the second pane filters Endpoints by method or path, ignoring case. If it hides the selected Endpoint, the first match is selected; cancelling the filter restores the previous Endpoint and Request.
10. If the selected Request is removed, the oldest one left in its History is selected. If none is left, the row disappears and the last visible row is selected.
11. If nothing is selected yet, the first Request to arrive is selected, and later ones count as new.
12. `e` and `D` act on the selected Endpoint's Response Rule, and `Y` copies the selected Request's body. `dd` still clears the whole Channel after confirmation.
13. `enter` in the Watch View opens that exact Request, not the newest of its Endpoint. A filter that hides it is cleared.
14. Hints and notices that name the panes, such as "move to Requests or Detail first", use the new names: Channels, Endpoints and History. The help screen, key hints and README do too, and they list `h` / `l`.

## Contracts
Provides, in package `tui`, for spec 02:

```go
// endpoint replaces ruleTarget and keeps its label and shortLabel methods.
type endpoint struct{ slug, method, path string }

// selectedHistory returns the Requests of the selected Endpoint, newest first.
func (m *Model) selectedHistory() []*store.Request

// stepInHistory selects another Request of the History. Positive steps go to
// older Requests, negative ones to newer.
func (m *Model) stepInHistory(steps int)
```

## Constraints / Non-goals
- No limit per Endpoint. A busy Endpoint can still push others out of the Cap; this was considered and accepted.
- No path patterns such as `/users/:id`; they need guessing or configuration.
- No toggle back to a flat list. The Watch View shows every Request in order of arrival and can be filtered by Slug.
- No action to clear a single Endpoint.
- An Endpoint whose Requests are all gone is not listed, even if it has a Response Rule. The rule stays active and becomes editable when a Request arrives. This is how it works today.
- The third pane still shows one Request, and stepping resets its scroll position. Spec 02 changes both.

## Architecture decisions
- An Endpoint is identified like a Response Rule (`ruleKey`, `store/store.go:26`), so each row has at most one rule and `e` / `D` apply to the whole row. That is why `ruleTarget` becomes `endpoint` instead of a second type with the same fields.
- The selection stays tied to names and IDs, because rows move when Requests arrive.
- The selection does not follow new Requests, even from the newest one, because the user may be reading it (`spec/adr/ADR-008-live-updates.md`).

## References
- **Example to copy**: `channelLines` and `listLines` in `tui/inspect_view.go`.
- **Conventions**: `newInspector` and its helpers in `tui/inspect_test.go`. Adapt existing tests to the new behaviour instead of deleting what they cover.
- `docs/inspect-view.md` has the business rules.
- `specs/tui-rework/NOTES.md` lists traps with measuring text width and testing in `tmux`.

## Verification
- **Setup**: `tmux` and `curl` for the manual check.
- **Run**: `make test && make build`
- **Done when**: all pass, with tests for each requirement. They include: queries that differ, methods that differ, rows that move while selected, counts and how they clear, removal with and without Requests left, cancelling a filter, opening an older Request from the Watch View, and borders at 100, 99 and 40 columns with long and wide paths.
- **Manual check**: in `tmux`, send repeated `curl` calls to three Endpoints of one Channel. Confirm grouping, order, counts, `h` / `l`, removal after more than 100 Requests, and the layout at 100, 99 and 40 columns.
