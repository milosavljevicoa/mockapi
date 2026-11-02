---
status: completed
completed: 2026-10-30
---

# Spec 07 — Build System and Documentation

## Goal

Add the repo-root `Makefile` with `build`, `build-ui`, `build-api`, and `dev` targets, and write `spec/adr/ADR-006-vite-rescript-build.md` documenting the architectural decision, so that any engineer can build or develop the project with a single command.

## Context

Before this scope, the project had no Makefile and the UI was a single file with no build step. The new pipeline has two independent build steps that must run in the correct order for a production build:

1. `build-ui`: installs npm deps, compiles ReScript to JS, bundles with Vite → writes `ui/static/main.js` and `ui/static/styles.css`
2. `build-api`: compiles the Go binary, which embeds the files produced by step 1 via `//go:embed`

If `build-api` runs before `build-ui` finishes, Go embeds stale or empty stubs. The `build` target must enforce sequential execution (`build-ui` as a prerequisite of `build-api`, or an explicit sequential shell chain).

The `dev` target runs three processes in parallel:
- `npx rescript build -w` — watches `.res` files and recompiles to `.res.js`
- `npx vite` (inside `ui/`) — dev server with HMR, reads the `.res.js` output
- `go run .` — serves the API on `:9000`

Because these processes are parallel and `go run` does not hot-reload on Go source changes, a comment must explain that engineers must manually restart `go run` after editing `.go` files. The Makefile should use `&` or a process management approach compatible with standard `make`.

The ADR (`ADR-006`) records the "why" of the switch from the single-file no-toolchain approach to the Vite + ReScript pipeline. It must reference and supersede `ADR-002` (the prior single-file approach decision).

## Out of Scope

- Any ReScript source files or React components — specs 02–06.
- The `ui/` config files (package.json, rescript.json, vite.config.js) — spec 01.
- Changes to Go source files.

## Steps

1. Create `Makefile` at the repo root with the following targets:

   ```makefile
   .PHONY: build build-ui build-api dev

   build: build-ui build-api

   build-ui:
       cd ui && npm ci && npx rescript build && npx vite build

   build-api:
       go build -o mockapi .

   dev:
       # NOTE: go run does not hot-reload on .go changes — restart it manually.
       cd ui && npx rescript build -w & \
       cd ui && npx vite & \
       go run . ; \
       wait
   ```

   Adjust shell quoting or use `.ONESHELL` if needed so that the `dev` background processes are managed correctly. Ensure `make build` runs `build-ui` to completion before starting `build-api`.

2. Create `spec/adr/ADR-006-vite-rescript-build.md` with:
   - **Title**: ADR-006: Vite + ReScript build pipeline for the UI
   - **Status**: Accepted
   - **Supersedes**: ADR-002
   - **Date**: today's date
   - **Context**: The original UI was a single `ui/static/index.html` file with vanilla JS and inline styles, requiring no build step. As the UI complexity grew (channel management, request inspection, edit-response workflow), maintainability of the monolithic file declined. A typed component model was chosen to prevent class-of-bugs common in large vanilla-JS UIs.
   - **Decision**: Replace the monolithic file with a ReScript-React application built with Vite. Use Tailwind v4 (CSS-first `@theme` config, `@tailwindcss/vite` plugin). Keep Go's `//go:embed` self-contained distribution model unchanged.
   - **Consequences**:
     - Positive: type safety across the entire UI, component-level reusability, HMR during development, Tailwind's utility classes reduce custom CSS surface area.
     - Negative: engineers need Node.js and npm installed; `make build-ui` must run before `go build`; intermediate `.res.js` files appear in `ui/src/` during development.
     - Mitigation: committed empty stubs in `ui/static/` ensure `go build` never fails even without running `make build-ui`.

## Acceptance Criteria

- `make build-ui` runs from repo root, installs deps, compiles ReScript, and produces `ui/static/main.js` and `ui/static/styles.css`.
- `make build-api` runs from repo root and produces the `mockapi` binary.
- `make build` runs both in the correct order (UI first, then API) and succeeds end-to-end.
- `make dev` starts all three processes; the Vite dev server is reachable at `http://localhost:5173` (or the configured port); API requests proxied to `:9000` succeed when the Go server is running.
- `spec/adr/ADR-006-vite-rescript-build.md` exists, references ADR-002, and contains at minimum the Context, Decision, and Consequences sections.

## Dependencies

- spec-01-frontend-project-setup (the Makefile's `build-ui` target depends on `ui/package.json` existing)
- spec-06-root-app-index (the full build is only meaningful once all source files exist, though the Makefile itself can be written at any time)
