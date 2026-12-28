# Endpoint History

The Inspect View lists every captured Request on its own row, so repeated calls to one Endpoint bury
the others, and comparing successive calls means hunting through the list. This feature shows one row
per Endpoint and, when one is selected, its whole History. The user is the developer who runs MockAPI
to debug senders; there is no ticket or deadline.

## Specs (run in order)
1. [01-group-requests-by-endpoint.md](01-group-requests-by-endpoint.md) — Endpoints pane: rows, counts, selection, and stepping through a History
2. [02-read-endpoint-history.md](02-read-endpoint-history.md) — History pane: every Request in full in one scroll

## Feature-wide constraints
- Do not change `store/` or `server/`. Grouping happens on display only; see `spec/adr/ADR-009-group-by-endpoint-on-display.md`.
- Use the terms Endpoint and History from `docs/glossary.md` in code, on screen and in docs.
- Requests that arrive never move what the user is reading.
- Senders are untrusted. Sanitise captured text before showing it, with the helpers in `tui/sanitize.go`.
- Change the help screen, key hints and README together with the keys they describe. The README's key table is a shorter summary of `helpSections()`; keep that style and update the rows that change.
- Each spec leaves the project building and `make test` passing.
- Do the manual checks in `tmux`. Never press `y` or `Y` there: they overwrite the user's real clipboard. Automated tests cover copying.
- Do not commit, and do not touch the git stash; it holds the user's own work.
