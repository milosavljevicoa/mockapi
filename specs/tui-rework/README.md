# MockAPI Terminal Rework

MockAPI captures inbound HTTP calls so a developer can inspect them. Today it is a Go API plus a
separate ReScript web UI, which needs two processes and a browser. This feature turns it into one
terminal application: you start the HTTP server on a port you choose, browse what arrives with
vim-like keys, and watch traffic live with bodies.

## Specs (run in order)
1. [01-capture-and-serve-requests.md](01-capture-and-serve-requests.md) — store changes, plus a server that can start, stop and change port
2. [02-run-app-in-terminal.md](02-run-app-in-terminal.md) — application shell: port prompt, status bar, commands, help, input modes
3. [03-inspect-requests.md](03-inspect-requests.md) — Inspect View: three panes, navigation, filtering, stable live selection
4. [04-act-on-channels-and-rules.md](04-act-on-channels-and-rules.md) — create, copy, clear, edit and delete Response Rules
5. [05-watch-live-requests.md](05-watch-live-requests.md) — Watch View: live stream with bodies and follow mode
6. [06-remove-web-surface.md](06-remove-web-surface.md) — delete the old API, web UI and docs; update ADRs, README and Makefile

## Feature-wide constraints
- Use the terms in `docs/glossary.md` in code, on screen and in docs.
- Nothing is persisted. There are no flags or environment variables. The Cap is fixed at 100.
- Every spec leaves the project building, with `go vet ./...` and `go test -race ./...` passing.
- Never write logs to stdout or stderr while the application is running; that corrupts the screen.
- Senders are untrusted. Any captured text shown on screen (path, headers, query, body) must have
  terminal control characters and escape sequences neutralised first.
- No API, web UI, headless mode, or export/import.
- Do not commit, and do not touch `stash@{0}`; it holds the user's discarded export/import work.
