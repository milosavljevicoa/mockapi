# MockAPI

A single-binary Go server for inspecting inbound HTTP requests. Point a webhook sender at a channel URL, open the dashboard in your browser, and see exactly what was sent — method, headers, query params, body, and more.

No database. No cloud dependency. No setup beyond cloning and running.

---

## How it works

```
Webhook sender
      │
      ▼
Go server :9000
  ├── /{slug}/*        ← captures every inbound request
  └── /_/api/*         ← REST API consumed by the dashboard
              ↑
     Vite dev server :5173
          (ReScript + React UI,
           proxies /_/api/ → :9000)
              ↑
           Browser
```

Requests are stored in an in-memory ring buffer (default cap: 100). All data is lost when the process exits.

---

## Prerequisites

- Go 1.22+
- Node.js (for the UI)

---

## Getting started

```bash
git clone https://github.com/milosavljevicoa/mockapi
cd mockapi
make dev
```

`make dev` starts both the Go backend and the Vite dev server concurrently:

| Service | URL | Purpose |
|---|---|---|
| Go backend | `http://localhost:9000` | Webhook capture + API |
| Dashboard | `http://localhost:5173` | Browser UI |


> Go does not hot-reload on `.go` file changes — restart `make dev` after editing Go files. ReScript compiles on save via the Vite plugin.

---

## Channels

A channel is a named bucket that collects requests. The first path segment of any inbound URL is treated as the channel slug.

```
POST http://localhost:9000/my-webhook/users/123
                           ^^^^^^^^^^^
                           channel slug (auto-created if missing)
```

### Slug rules

- Lowercase letters, digits, and hyphens only
- 3–50 characters
- Cannot start or end with a hyphen
- Cannot start with `_` (reserved for internal routes)

### Auto-generated slugs

When creating a channel without specifying a slug, one is generated in the format `{adjective}-{noun}-{4-digit-number}`, e.g. `silent-river-4821`.

---

## Dashboard

The UI is a three-panel layout:

```
┌──────────────┬──────────────────┬───────────────────┐
│  Channels    │  Requests        │  Request detail   │
│              │                  │                   │
│ > my-webhook │  POST /users/123 │  Method: POST     │
│   my-other   │  GET  /          │  Path: /users/123 │
│              │  DELETE /id      │  Headers: ...     │
│              │                  │  Body: { ... }    │
└──────────────┴──────────────────┴───────────────────┘
```

**Channel panel** — lists channels sorted by most recently active. Use `+ New Channel` to create one with a custom or auto-generated slug. Each channel has a copy-URL action and a clear-requests action.

**Request list** — newest first. Each row shows method (color-coded), path, timestamp, and body size. Click to load the detail panel.

**Request detail** — tabs for Overview, Headers, Query Params, and Body. The Body tab has Pretty (JSON syntax-highlighted, form-encoded as key-value) and Raw sub-tabs.

---

## Response overrides

By default every captured request receives `200 OK` with `{}`. You can configure a custom response per `channel + method + path` combination via the dashboard or directly via the API. The next request matching that combination will receive your configured status and JSON body.

---

## Configuration

| Flag | Env var | Default | Description |
|---|---|---|---|
| `--port` | `PORT` | `9000` | Port for the Go server |
| `--cap` | `CAP` | `100` | Global request cap (FIFO eviction) |
| `--verbose` | — | `false` | Log headers and body to stdout per request |

CLI flags take precedence over env vars.

```bash
# Custom port
go run . --port 8080

# Custom cap via env var
CAP=200 go run .

# Verbose logging (headers + body printed to stdout)
go run . --verbose
```

---

## Console logging

Every captured request is logged to stdout.

**Default:**
```
2026/10/28 14:32:01 [POST] /my-webhook/users/123?token=abc | 200 | 12ms
```

**`--verbose`** appends headers and the body (JSON is pretty-printed):
```
2026/10/28 14:32:01 [POST] /my-webhook/users/123?token=abc | 200 | 12ms
  Headers:
    Content-Type: application/json
    X-Hub-Signature: sha256=abc123
  Body:
    {
      "event": "push"
    }
```

Dashboard API calls (`/_/api/`) produce no console output.

---

## REST API

The dashboard talks to these endpoints. You can also call them directly.

| Method | Path | Description |
|---|---|---|
| `GET` | `/_/api/channels` | List all channels |
| `POST` | `/_/api/channels` | Create a channel (`{"slug":"my-name"}` or empty body for auto-slug) |
| `GET` | `/_/api/channels/{slug}` | Get channel metadata |
| `GET` | `/_/api/channels/{slug}/requests` | List requests (newest first) |
| `GET` | `/_/api/channels/{slug}/requests/{id}` | Get a single request |
| `PATCH` | `/_/api/channels/{slug}/requests/{id}` | Set response override for this request's `method+path` |
| `DELETE` | `/_/api/channels/{slug}/requests` | Clear all requests for a channel |

**PATCH body:**
```json
{
  "response_status": 422,
  "response_body": { "error": "validation failed" }
}
```

---

## Build

```bash
# Build everything (UI then binary)
make build

# Build only the Go binary
make build-api

# Build only the UI (outputs to ui/static/)
make build-ui
```

The binary (`./mockapi`) serves only the capture handler and the dashboard API — it does not serve the dashboard UI itself. For a UI you must run `make dev` or serve `ui/static/` separately.
