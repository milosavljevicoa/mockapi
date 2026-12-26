# ADR-008: Live Updates Instead of Manual Refresh

**Date:** 2026-12-26  
**Status:** Accepted  
**Supersedes:** [ADR-004](ADR-004-manual-refresh-no-realtime.md)

---

## Context

ADR-004 chose manual refresh to avoid the work that a push to the browser needs: long-lived connections, reconnect logic, heartbeats and polling timers. Since [ADR-007](ADR-007-terminal-application.md), there is no browser. The screen runs in the same process as the server.

## Decision

The screen updates by itself. The store signals each change on a Go channel, and the application redraws from the store when it receives the signal. There is no refresh key.

## Rationale

- The screen and the server share memory, so none of the connection handling that ADR-004 avoided is needed.
- A signal carries no data. The store stays the only source of truth, and several changes can share one signal without anything being lost.
- Watching calls as they arrive is the purpose of the Watch View, which manual refresh cannot provide.

## Consequences

- New Requests must not disturb what the user is reading. The Inspect View keeps its selection and shows a count of new Requests, and the Watch View stops following when the user moves up.
- The store supports one listener for its signal. A second screen would need a different mechanism.
