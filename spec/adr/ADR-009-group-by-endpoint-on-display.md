# ADR-009: Group Requests by Endpoint on Display, Not in Storage

**Date:** 2026-12-28  
**Status:** Accepted

---

## Context

The Inspect View listed every Request separately, so repeated calls to one Endpoint buried the others. Requests are now shown per Endpoint, with their History.

## Decision

The store keeps one flat list of Requests and the global Cap from [ADR-001](ADR-001-in-memory-storage.md). The Inspect View groups that list by Channel, method and exact path when it draws. There is no limit per Endpoint.

## Rationale

- Channel, method and exact path already identify a Response Rule, so each Endpoint has at most one.
- The Watch View needs all Requests in order of arrival, which the flat list gives it.
- Senders choose the paths, so a limit per Endpoint alone would not limit memory.
- Path patterns such as `/users/:id` would need guessing or configuration.

## Consequences

- A busy Endpoint can still push the Requests of other Endpoints out of the Cap. This was considered and accepted.
- Paths that differ only in an ID are separate Endpoints.
