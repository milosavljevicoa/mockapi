---
status: completed
completed: 2026-10-30
---

# Spec 06 — Root: App and Index

## Goal

Implement the `App` root component (global state via `useReducer`, data-fetching effects, event listeners, three-panel layout composition) and the `Index` entry point that mounts the React tree into the DOM, completing the full working application.

## Context

`App` is the integration point that wires together every component from specs 03–05. It owns two distinct layers of state:

1. **Global data state** — managed by `useReducer` with the `Types.appState` type and `Types.action` discriminated union (defined in spec 02). The pure reducer handles all transitions: channel list loaded, request list loaded, channel selected, request selected, channel added, requests cleared, request updated.

2. **Overlay/UI state** — managed with individual `useState` hooks because overlays are independent of each other and do not need to be in the reducer:
   - `modalOpen: bool` — controls the new-channel modal
   - `editTarget: option<Types.request>` — `Some(req)` opens the edit-response modal for that request
   - `contextMenu: option<{slug: string, x: int, y: int}>` — `Some(...)` shows the context menu at those coordinates

**Data-fetching effects:**
- `useEffect([||])` (runs once on mount): calls `Api.fetchChannels`, dispatches `SetChannels` on success.
- `useEffect([|state.activeChannel|])`: when `activeChannel` changes to `Some(slug)`, calls `Api.fetchRequests(slug)`, dispatches `SetRequests` on success.

**Global event listeners (via `useEffect`):**
- `keydown` on `document`: if `key === "Escape"`, close all overlays (set `modalOpen` to false, `editTarget` to `None`, `contextMenu` to `None`).
- `click` on `document`: close the context menu (`contextMenu` to `None`). The context menu backdrop (from spec 03) also closes it on direct click; this listener is a belt-and-suspenders fallback.
- Both listeners must be cleaned up in the `useEffect` cleanup function to prevent memory leaks.

**Layout:**
- Full-viewport flexbox row: `ChannelPanel` (fixed-width left column) | `RequestPanel` (fixed-width center column) | `DetailPanel` (flex-grow right column).
- "New channel" button in or above `ChannelPanel` sets `modalOpen` to `true`.
- `Modal` is rendered when `modalOpen` is `true`; its `onCreated` callback dispatches `AddChannel` and closes the modal.
- `EditResponseModal` receives `editTarget` as its `target` prop; its `onSaved` callback dispatches `UpdateRequest`.
- `ContextMenu` receives the context menu state; `onCopyUrl` copies the webhook URL to clipboard, `onClear` calls `Api.clearRequests` and dispatches `ClearRequests` on success.

`Index.res` is a thin entry point: it finds `#root`, creates a React root via `ReactDOM.Client.createRoot`, and calls `root->ReactDOM.Client.Root.render(<App />)`.

## Out of Scope

- Any individual component implementation — specs 03, 04, 05.
- The `Types`, `Api`, `Utils` modules — spec 02.
- The Makefile and ADR — spec 07.

## Steps

1. Create `ui/src/App.res` with:
   - `useReducer` initialized with `Types.initialState` (an empty `appState`) and a pure `reducer` function mapping `(appState, action) => appState`
   - Three `useState` hooks for `modalOpen`, `editTarget`, `contextMenu`
   - `useEffect([||])` for initial channel fetch
   - `useEffect([|state.activeChannel|])` for request fetch on channel change
   - `useEffect([||])` for registering and cleaning up the global `keydown` and `click` listeners on `document`
   - JSX layout composing `ChannelPanel`, `RequestPanel`, `DetailPanel`, `Modal`, `EditResponseModal`, `ContextMenu` with all props and callbacks wired
   - A "New channel" button that sets `modalOpen(true)`

2. Create `ui/src/Index.res` with:
   - `ReactDOM.Client.createRoot(document->Document.querySelector("#root")->Option.getExn)`
   - `root->ReactDOM.Client.Root.render(<App />)`

## Acceptance Criteria

- `npx rescript build` succeeds with no type errors across `App.res` and `Index.res`.
- `npx vite build` completes and produces `ui/static/main.js` and `ui/static/styles.css`.
- `go build ./...` succeeds (embed picks up the new built files).
- Loading the app in a browser shows the three-panel dark-theme layout.
- Creating a new channel via the modal adds it to the channel list without a page reload.
- Selecting a channel loads its requests into the center panel.
- Selecting a request shows its full detail in the right panel.
- Pressing `Escape` closes any open modal or context menu.
- The edit-response modal pre-populates with the current response and saves changes.
- "Clear requests" via the context menu empties the request list for that channel.
- "Copy URL" copies the webhook URL to the clipboard.
- The global `keydown` and `click` listeners are cleaned up when the component unmounts (no duplicate-listener bugs on HMR hot reload).

## Dependencies

- spec-01-frontend-project-setup
- spec-02-foundation-types-api-utils
- spec-03-leaf-components
- spec-04-detail-panel
- spec-05-modals
