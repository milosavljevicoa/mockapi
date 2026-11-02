---
status: completed
completed: 2026-10-30
---

# Spec 02 — Foundation Layer: Types, Api, Utils

## Goal

Implement the three non-UI ReScript modules (`Types`, `Api`, `Utils`) that define the application's data model, network layer, and pure utility functions, providing the shared foundation all React components will import.

## Context

ReScript's module system requires types to be defined before they are referenced. All component specs (03–06) will import from these modules, so this spec must land before any component work begins.

Key design decisions already settled:
- `Api` functions return `promise<result<T, string>>` — callers pattern-match on `Ok` / `Error` without throwing.
- `Utils.highlightJson` returns an HTML string (not JSX). It is consumed via `dangerouslySetInnerHTML` in `DetailPanel`. All content inside the returned string must be HTML-escaped via `escHtml` before being wrapped in `<span>` tags — this is the XSS mitigation.
- `Utils.methodColorClass` must return **full, literal Tailwind class strings** (e.g., `"bg-green-600 text-white"`). Tailwind v4's scanner reads source files statically; dynamically concatenated class names are invisible to it and will not be included in the build output.
- `decodeBody` uses the browser's `TextDecoder` to convert base64-encoded request bodies to UTF-8 strings.

The `rescript.json` and `package.json` from spec 01 must be in place before this spec can be type-checked with `npx rescript build`.

## Out of Scope

- Any React component or JSX — this spec contains zero UI code.
- The Vite config, HTML shell, or CSS — those are spec 01.
- Any component that *uses* these modules — specs 03–06.

## Steps

1. Create `ui/src/Types.res` defining:
   - `channel` record type: `{ slug: string, createdAt: string }`
   - `request` record type: `{ id: string, method: string, path: string, headers: Js.Dict.t<string>, query: Js.Dict.t<string>, body: string, receivedAt: string, responseStatus: int, responseBody: string }`
   - `appState` record type: `{ channels: array<channel>, requests: array<request>, activeChannel: option<string>, activeRequestId: option<string> }`
   - `action` discriminated union covering at minimum: `SetChannels(array<channel>)`, `SetRequests(array<request>)`, `SelectChannel(string)`, `SelectRequest(string)`, `AddChannel(channel)`, `ClearRequests`, `UpdateRequest(request)`

2. Create `ui/src/Api.res` with typed fetch wrappers for all five API operations, each returning `promise<result<T, string>>`:
   - `fetchChannels: unit => promise<result<array<Types.channel>, string>>`
   - `fetchRequests: string => promise<result<array<Types.request>, string>>` (arg: channel slug)
   - `createChannel: string => promise<result<Types.channel, string>>` (arg: desired slug)
   - `clearRequests: string => promise<result<unit, string>>` (arg: channel slug)
   - `patchRequest: (string, string, int, string) => promise<result<Types.request, string>>` (args: channelSlug, requestId, responseStatus, responseBody)
   All functions hit `/_/api/*` endpoints matching the existing Go handler routes. Use `Fetch` (browser global) via `Js.Promise` or `Js.Fetch`, and decode JSON responses with `Js.Json` or a decoder library consistent with the existing codebase.

3. Create `ui/src/Utils.res` with the following pure functions:
   - `fmtTimestamp: string => string` — formats an ISO timestamp to a human-readable local time string
   - `fmtSize: int => string` — formats byte count to a human-readable string (e.g., `"1.2 KB"`)
   - `stripSlugPrefix: (string, string) => string` — removes a channel slug prefix from a request path for display
   - `decodeBody: string => string` — decodes a base64-encoded string to UTF-8 using the browser's `TextDecoder` API; returns the original string on decode failure
   - `escHtml: string => string` — escapes `&`, `<`, `>`, `"`, `'` to their HTML entities
   - `highlightJson: string => string` — parses a JSON string and returns an HTML string with syntax-highlighted `<span>` tags; all text content must pass through `escHtml`; falls back to returning the escaped raw string if parsing fails
   - `methodColorClass: string => string` — maps HTTP method names to full literal Tailwind CSS class strings for badge styling (GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS, and a fallback); no string concatenation — each branch returns a complete class string

## Acceptance Criteria

- `cd ui && npx rescript build` completes without type errors after spec 01 tooling is in place.
- All five `Api` functions compile and their signatures match the documented types.
- `Utils.methodColorClass` returns strings that contain no dynamic segments — a grep for string concatenation in that function returns nothing.
- `Utils.highlightJson` calls `escHtml` on all user-controlled content before emitting HTML (verifiable by code review).
- `Utils.decodeBody` does not throw on invalid base64 input — it returns a fallback string.
- No React or JSX imports appear in any of the three files.

## Dependencies

- spec-01-frontend-project-setup (rescript.json and package.json must exist to run `npx rescript build`)
