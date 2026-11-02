---
status: completed
completed: 2026-10-30
---

# Spec 01 — Frontend Project Setup (Tooling, Config, Stubs)

## Goal

Bootstrap the `ui/` directory with all project configuration files, build tooling, stub assets, and `.gitignore` entries so that the Go binary continues to compile and the Vite + ReScript pipeline can be run by any subsequent spec.

## Context

The repo currently has `ui/static/` (with `index.html` and embedded assets) managed by Go's `//go:embed` directive in `embed.go`. The Go binary must compile at all times, including before `npm ci` or `npx vite build` has ever been run. That means `ui/static/main.js` and `ui/static/styles.css` must exist as committed (possibly empty) stubs.

The chosen build stack:
- **ReScript** with JSX v4 and ES module output
- **Vite** as dev server and bundler (replaces the old standalone esbuild approach)
- **Tailwind v4** via the `@tailwindcss/vite` plugin (CSS-first, `@theme` config blocks, `@source` directives)
- The Vite dev proxy forwards `/_/api/*` to the Go server running on `:9000`
- Production build output goes to `ui/static/` (no content hashes on filenames — stable names required for Go embed)

All configuration files created in this spec are prerequisites for every other spec in this scope.

## Out of Scope

- Writing any `.res` source files (Types, Api, Utils, components, App, Index) — those are covered by specs 02–06.
- The Makefile and ADR document — covered by spec 07.
- Installing npm dependencies — this spec only commits the manifest; `npm ci` is run as part of the build.

## Steps

1. Create `ui/package.json` declaring dependencies: `react`, `react-dom`, `rescript`, `@rescript/react`, `vite`, `@tailwindcss/vite`. Include a `build` script (`rescript build && vite build`) and a `dev` script (`vite`).

2. Create `ui/rescript.json` configuring JSX v4 (`"jsx": {"version": 4, "mode": "automatic"}`), ES module output (`"suffix": ".res.js"`), and `ui/src` as the source directory.

3. Create `ui/vite.config.js` with:
   - `@tailwindcss/vite` plugin imported and registered
   - Dev server proxy: `/_/api` → `http://localhost:9000`
   - `build.outDir` set to `'static'`
   - `build.rollupOptions.output.entryFileNames` and `chunkFileNames` set to stable names without content hashes

4. Create `ui/index.html` as a thin HTML shell containing:
   - A `<link rel="stylesheet" href="/styles.css">` tag
   - A `<div id="root"></div>` mount point
   - A `<script type="module" src="/main.js"></script>` entry point

5. Create `ui/src/styles.css` with:
   - `@import "tailwindcss"` at the top
   - `@source` directive pointing at `../src/**/*.res.js` so Tailwind v4 scans compiled ReScript output
   - `@theme` block containing all dark-theme design tokens (colors, fonts, spacing, etc.)
   - `@layer` blocks for custom scrollbar styles and JSON syntax-highlight span classes (`.json-key`, `.json-string`, `.json-number`, `.json-bool`, `.json-null`)

6. Commit empty stub files:
   - `ui/static/main.js` — empty or a single comment line
   - `ui/static/styles.css` — empty or a single comment line

7. Update `.gitignore` (repo root) to exclude:
   - `ui/node_modules/`
   - `ui/src/**/*.res.js` (intermediate ReScript → JS output)
   - `ui/static/main.js` and `ui/static/styles.css` (built artifacts; stubs are tracked but real builds should not be re-committed)

   Note: the stub files in step 6 must be force-tracked (`git add -f`) or the gitignore pattern must be scoped to avoid excluding the stubs themselves. Use a pattern that ignores the built output while keeping the empty stubs committed (e.g., ignore only after a build marker file is present, or use `!ui/static/.keep` alongside ignoring the directory contents).

## Acceptance Criteria

- `go build ./...` succeeds from the repo root with no changes to Go source files.
- `ui/package.json`, `ui/rescript.json`, `ui/vite.config.js`, `ui/index.html`, and `ui/src/styles.css` all exist and are committed.
- `ui/static/main.js` and `ui/static/styles.css` exist as committed stubs (even if empty).
- Running `cd ui && npm ci && npx vite build` (after spec 02–06 are done) produces `ui/static/main.js` and `ui/static/styles.css` without errors.
- `.gitignore` entries prevent `node_modules` and `.res.js` intermediates from being tracked.
- The Vite dev proxy config (`/_/api → :9000`) is present in `vite.config.js`.

## Dependencies

None — this is the foundational scaffold that all other specs depend on.
