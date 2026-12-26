---
status: done
completed: 2026-12-26
depends-on: 05-watch-live-requests.md
---

# remove-web-surface

**Goal**: Remove everything the terminal application replaced, and make the docs describe what exists now.

## Domain
- **ADR**: an architecture decision record in `spec/adr/`. Old ones are marked superseded, not deleted.

## Current state
- `handler/` holds the old API, capture and console logging. **Unverified:** nothing imports it after spec 02; check before deleting.
- `ui/` holds the ReScript app, plus ignored generated files such as `node_modules`.
- The Makefile builds the UI with npm and runs Vite in `dev`.
- `.gitignore` has a frontend section (`.gitignore:36`).
- ADR-006 already states that it supersedes ADR-002, but ADR-002 still says "Accepted" (`spec/adr/ADR-002-embedded-ui-tailwind-cdn.md:4`).
- ADR-003 reserves `/_/` for the dashboard and API.
- The README describes the dashboard, flags, console logging and REST API.

## Requirements
1. These are gone: `ui/` including its ignored generated files, `handler/`, `spec/PROJECT_SPEC.md`, `specs/channel-response-override/`, `specs/ui-rescript-rewrite/` and `test_requests.sh`.
2. No tracked file refers to them, except superseded ADRs, the new ADRs and `specs/tui-rework/`.
3. ADR-002, 004, 005 and 006 are marked superseded and name what replaced them. Their original text stays.
4. ADR-003 stays accepted, with a note that `/_/` no longer serves anything and such calls are now Rejected Requests.
5. A new ADR records the move from API and web UI to a terminal application, including Bubble Tea as the first dependency and the loss of headless mode and launch settings.
6. A new ADR records live updates, replacing manual refresh. The reason: the screen now runs in the same process as the server, so none of the connection handling ADR-004 avoided is needed.
7. The Makefile has working `build`, `run` and `test` targets and no npm.
8. The README covers what the application does, how to build and run it, Channels and Slug rules, both views, every key and command, Response Rules, and that quitting discards everything. It matches the in-app help.
9. The `.gitignore` frontend section is gone and `/mockapi` is still ignored.
10. `go.mod` and `go.sum` are tidy.

## Constraints / Non-goals
- Keep `docs/`, `.claude/`, ADR-001 and `specs/tui-rework/`.
- No behaviour changes. If the README and the application disagree, report it rather than changing the application.
- `ui/` contains ignored files that git cannot restore. They are generated, but list them first and stop if anything there looks handwritten.

## Architecture decisions
- `spec/PROJECT_SPEC.md` and the finished plans are deleted rather than updated, because they describe the old application and remain in git history. `docs/` now holds the business rules.

## References
- **Example to copy**: `spec/adr/ADR-006-vite-rescript-build.md` for a record that supersedes another.
- **Conventions**: the vocabulary in `docs/glossary.md`; ADR numbering continues from 007.

## Verification
- **Setup**: none.
- **Run**: `go mod tidy && go vet ./... && go test -race ./... && make build && make test`, then `git grep -nE 'rescript|vite|npm|/_/api|--verbose|--port|--cap|PROJECT_SPEC|test_requests' -- ':!spec/adr' ':!specs/tui-rework'`
- **Done when**: every command in the first group passes and the `git grep` prints nothing.
- **Manual check**: compare the README's keys and commands with the in-app help, run `make run`, and confirm each superseded ADR names its replacement.
