# ADR-006: Vite + ReScript Build Pipeline for the UI

**Status**: Superseded by [ADR-007](ADR-007-terminal-application.md)  
**Supersedes**: ADR-002  
**Date**: 2026-10-30

## Context

The original UI was a single `ui/static/index.html` with vanilla JS and Tailwind CDN (see ADR-002). As the UI grew to support channel management, request inspection, and edit-response workflows, the monolithic file became difficult to maintain safely. Type-safe components prevent an entire class of runtime errors that are hard to catch in large vanilla-JS codebases.

## Decision

Replace the monolithic file with a ReScript-React application. Use Vite as the dev server and bundler. Use Tailwind v4 with its CSS-first `@theme` config and `@tailwindcss/vite` plugin. Keep Go's `//go:embed` self-contained distribution unchanged — committed stubs in `ui/static/` ensure `go build` always succeeds.

## Consequences

### Positive

- Full type safety across the UI, component-level reusability, HMR during development, Tailwind v4 utilities replace most custom CSS.

### Negative

- Engineers need Node.js + npm installed; `make build-ui` must run before `go build`; intermediate `.res.js` files appear in `ui/src/` during development.

### Mitigation

Committed empty stubs in `ui/static/main.js` and `ui/static/styles.css` ensure `go build` never fails even without running `make build-ui`. The `.gitignore` excludes the intermediate `.res.js` files.
