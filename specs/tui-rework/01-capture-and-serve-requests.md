---
status: done
completed: 2026-12-26
---

# capture-and-serve-requests

**Goal**: Give the terminal application an in-process engine: a store that records everything the
screen needs and signals changes, and an HTTP server that can start, stop and move to another port.

## Domain
- **Request**: one captured inbound HTTP call that belongs to a Channel.
- **Rejected Request**: an inbound call whose first path segment is not a valid Slug. It belongs to no Channel.
- **Response Rule**: the status and body to return for one Channel, method and exact path.
- **Default Response**: `200` with body `{}`, returned when no Response Rule matches.
- **Served Response**: the status and body actually returned for a Request.

## Current state
- `Request` has no record of what was returned (`store/models.go:13`).
- Requests are kept oldest first in one slice, and the oldest is evicted at the cap (`store/store.go:125`).
- `GetResponseRule` returns `200 {}` when no rule exists, so callers cannot tell whether one does (`store/store.go:193`).
- Rules can be set but not deleted (`store/store.go:210`). `SetResponseRule` checks only that the Channel exists; status and JSON checks live in the old API (`handler/api.go:207`).
- Capture replies `400` to an invalid Slug and records nothing (`handler/capture.go:42`).
- Capture adds the Request to the store before looking up its response (`handler/capture.go:70`, `handler/capture.go:73`).
- The server is a blocking `http.ListenAndServe` in `main.go`, so it cannot be stopped or moved.
- The repo has no Go tests.

## Requirements
1. Every captured Request stores its Served Response, and later rule changes never alter it.
2. The Served Response body is what the sender could receive: empty for `HEAD` calls and for statuses `204` and `304`.
3. A Request becomes visible in the store only once its Served Response is set.
4. An invalid Slug still receives `400` and is stored as a Rejected Request with its full body. It creates no Channel and does not count toward the Cap.
5. Only the latest 100 Rejected Requests are kept.
6. `SetResponseRule` returns an error, and changes nothing, when the Channel is unknown, the status is outside `200`–`599`, or the body is not valid JSON.
7. After a rule is deleted, the next matching call receives the Default Response.
8. Clearing a Channel's Requests keeps its Response Rules and all Rejected Requests.
9. Every change to Channels, Requests, Rejected Requests or Response Rules signals `Changes()`. Many changes may collapse into one signal, and an unread signal never blocks a sender or a store call.
10. `Start` listens on all network interfaces and returns only once the port accepts connections.
11. `Start` on a running server moves it to the new port. If the new port is unavailable, it returns an error and the server keeps running on the old port. `Start` on the current port does nothing.
12. `Stop` releases the port and keeps all stored data. Calls in progress get a short grace period, then are cut off, so `Stop` never hangs. Stopping a stopped server is not an error.
13. A port outside `1`–`65535` is an error.
14. The engine writes nothing to stdout or stderr, including errors from `net/http`.

## Contracts
Provides, in package `store`:

```go
// added to store.Request
ServedStatus int
ServedBody   []byte

type RejectedRequest struct {
    ID          string
    ReceivedAt  time.Time
    Method      string
    Path        string
    ContentType string
    Body        []byte
}

func (s *Store) AddRejected(r *RejectedRequest)
func (s *Store) ListRequests() []*Request         // all Channels, oldest first
func (s *Store) ListRejected() []*RejectedRequest // oldest first
func (s *Store) HasResponseRule(slug, method, path string) bool
func (s *Store) DeleteResponseRule(slug, method, path string) bool // false if none existed
func (s *Store) Changes() <-chan struct{}         // one consumer
```

Provides, in a new package `server`:

```go
func New(st *store.Store) *Server
func (s *Server) Start(port int) error
func (s *Server) Stop() error
func (s *Server) Port() (port int, running bool)
```

Stored Requests and Rejected Requests are immutable. Existing store signatures do not change.

## Constraints / Non-goals
- Do not delete or rewire `handler/` or `main.go`. Specs 02 and 06 do that. Some duplicated capture code is expected until then.
- The old API reports any `SetResponseRule` error as "channel not found". Leave that; the API is being removed.
- Keep exact path matching and JSON-only rule bodies.
- No persistence.
- `/_/` needs no special routing. `_` is not a valid Slug, so those calls become Rejected Requests.

## Architecture decisions
- The Served Response is stored rather than recomputed from the current rule. Otherwise changing a rule to `500` makes an earlier `200` appear as `500`.
- Rules start at `200` because Go sends most `1xx` codes as interim responses and then a final `200`, so the recorded Served Response would be wrong.
- Rejected Requests are recorded because a mistyped URL would otherwise look as if nothing arrived.
- Moving ports opens the new listener before closing the old one. This is what keeps the server running when the new port is taken.

## References
- **Example to copy**: `handler/capture.go` for capture; `store/store.go` for locking and for releasing evicted pointers.
- **Conventions**: Go standard library only in `store` and `server`; tests beside the code as `*_test.go`.
- `docs/request-capture.md` and `docs/server-lifecycle.md` hold the business rules.

## Verification
- **Setup**: none. Tests should use free ports rather than fixed ones.
- **Run**: `go vet ./... && go test -race ./store ./server && go build ./...`
- **Done when**: all pass, with tests covering each requirement, including a taken port, a `Stop` during a slow call, and concurrent capture.
- **Manual check**: none.
