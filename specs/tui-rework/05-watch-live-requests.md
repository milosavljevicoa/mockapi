---
status: done
completed: 2026-12-26
depends-on: 03-inspect-requests.md
---

# watch-live-requests

**Goal**: Give the user a log-style view of everything arriving at the server, with bodies, as it happens.

## Domain
- **Watch View**: the live stream of Requests from all Channels, shown with bodies.
- **Rejected Request**: a call whose URL has no valid Slug. It got `400` and belongs to no Channel.
- **Served Response**: the status and body actually returned for a Request.
- **Cap**: at most 100 Requests are kept across all Channels. Rejected Requests are limited to 100 separately.

## Current state
- Spec 02 defines `viewWatch` as a placeholder in package `tui`.
- `w` is unused and reserved for this spec.

## Requirements
1. `w` switches between the Inspect View and the Watch View. Each view keeps its state while hidden.
2. The Watch View fills the screen above the status bar and shows Requests from all Channels in order of arrival, newest at the bottom:

   ```
   14:03:11  POST /brave-fox-1234/users/123        200
   {
     "name": "Ana"
   }
   14:03:15  GET  /stripe-test/health              200
   ```

3. Each entry shows the local time, method, full path, served status and pretty-printed body. An empty body takes no lines.
4. Bodies longer than 20 displayed lines are cut there, with a line saying how many more there are.
5. Rejected Requests appear in the same order, dimmed, with status `400`.
6. The view follows by default: the newest entry is selected and visible as it arrives.
7. Moving up stops following. The visible content then stays still, and a marker such as `3 new` counts new entries that match the filter.
8. `G` jumps to the newest entry, clears the marker and resumes following.
9. `j`/`k` move between entries, `gg` jumps to the oldest, and `ctrl-d`/`ctrl-u` scroll half a page.
10. `enter` on a Request opens it in the Inspect View. On a Rejected Request, it shows a notice that there is nothing to open.
11. `/` filters as you type, ignoring case, on Slug, method, path and body. Matching uses the whole body, including lines that were cut. `esc` clears the filter.
12. The view shows only what the store still holds: Requests removed by the Cap or by clearing a Channel disappear. If the selected entry disappears, its nearest neighbour is selected.
13. The view stays responsive with 200 entries that have large bodies.
14. An empty view says how to send a first Request, or that the server is stopped.
15. Help lists `w` and the Watch View keys.

## Contracts
Uses from spec 01: `(*Store).ListRequests`, `(*Store).ListRejected`, `store.RejectedRequest`, `Request.ServedStatus`.
Uses from spec 02: `viewWatch`, `startFilter`, `setNotice`, `sanitizeText`, and the help data.
Uses from spec 03: `openRequestMsg{slug, id string}` and `formatBody(contentType string, body []byte) string`.

## Constraints / Non-goals
- No editing, copying or clearing here. Those keys belong to the Inspect View.
- No separate history. The store is the only source.
- No single-Channel mode; the filter covers it.
- No headers in the stream; `enter` shows them.

## Architecture decisions
- This view replaces the old console log and its `--verbose` option, because writing logs to the terminal would corrupt the screen.
- Rejected Requests appear only here. They have no Channel, and hiding them would make a mistyped URL look as if nothing arrived.
- Bodies are cut at 20 lines so one large payload does not push everything else off the screen.

## References
- **Conventions**: the `tui` package and its tests from specs 02 and 03.
- `docs/request-capture.md` holds the business rules.

## Verification
- **Setup**: `tmux` for the manual check.
- **Run**: `go vet ./... && go test -race ./... && go build -o mockapi .`
- **Done when**: all pass, with tests covering ordering, following and pausing, the marker, the 20-line cut, filtering on hidden body text, eviction, rejected entries, `enter`, and rendering 200 entries with large bodies.
- **Manual check**: in `tmux`, send Requests in a loop. Confirm the stream follows, holds still after `k`, and resumes with `G`. `curl` an invalid path such as `/API/users` and see it dimmed.
