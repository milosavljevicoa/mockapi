# ADR-007: Terminal Application Instead of API and Web UI

**Date:** 2026-12-26  
**Status:** Accepted  
**Supersedes:** [ADR-002](ADR-002-embedded-ui-tailwind-cdn.md), [ADR-005](ADR-005-console-request-logging.md), [ADR-006](ADR-006-vite-rescript-build.md)

---

## Context

MockAPI was a Go server with a REST API and a separate ReScript web UI. Using it took two processes, a browser and a Node.js toolchain. Its users are developers who already work in a terminal.

## Decision

MockAPI is one full-screen terminal application. The HTTP server that captures Requests runs inside it, and the user starts, stops and moves that server from the keyboard. The REST API, the web UI and the console log are removed.

The screen is built with [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2 and its companion libraries Bubbles and Lip Gloss. These are the project's first dependencies outside the standard library.

There are no flags or environment variables. The application asks for a port when it opens, and the Cap is fixed at 100 Requests.

## Rationale

- One process and one binary, with no browser and no Node.js toolchain.
- The screen reads the store directly, so no API has to be designed, kept compatible or secured.
- Drawing a full-screen interface, decoding keys and handling resizes by hand is a large amount of code that Bubble Tea already provides.
- The Watch View shows every inbound call with its body, which is what the console log was for. Writing a log to the same terminal would corrupt the screen.

## Consequences

- **No headless mode.** MockAPI needs an interactive terminal, so it cannot run as a background service or in CI.
- **No launch settings.** Scripts cannot choose the port or the Cap.
- Other programs can no longer read Requests or set Response Rules, because there is no API.
- The project no longer has zero dependencies. Bubble Tea and its companions need Go 1.26 or later and must be kept up to date.
- Captured text comes from untrusted senders and is now drawn in a terminal, so control characters must be neutralised before they reach the screen.
