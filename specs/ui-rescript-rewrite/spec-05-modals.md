---
status: completed
completed: 2026-10-30
---

# Spec 05 — Modals: Modal (New Channel) and EditResponseModal

## Goal

Implement the two modal dialog components — the new-channel creation modal and the edit-response modal — as self-contained units with their own local state and API calls, so they can be reviewed independently of the root App component.

## Context

Both modals are full-screen overlay dialogs. They manage their own form state locally via `useState` and call `Api` functions directly. They surface their results to the parent via callback props (`onCreated`, `onSaved`) rather than modifying global state themselves — the parent (`App`) updates the global reducer state based on those callbacks.

**Modal (new channel):**
- Two-phase UI: a "create" form phase and a "success" phase.
- The success phase shows the generated webhook URL for the new channel along with a copy-to-clipboard button.
- A `useEffect` focuses the slug input on mount.
- Slug validation and the `createChannel` API call happen on form submit.

**EditResponseModal:**
- Opens when `target` prop is `Some(request)`, closed when `None`.
- Pre-populates `statusInput` from `req.responseStatus` and `bodyInput` from the decoded `req.responseBody` when the target changes (use a `useEffect` keyed on `target`).
- Validates that `bodyInput` is valid JSON (or empty) before calling `patchRequest`; sets a local `error` string if invalid.
- On successful save, calls `onSaved` with the updated `Types.request` returned from the API.

Both modals should be dismissible via their "Close" / "Cancel" buttons (calling `onClose`). The global `Escape` key handler in `App` (spec 06) will also call `onClose`, so the modals themselves do not need to listen for `Escape`.

## Out of Scope

- The global `Escape` key listener and the document click listener — those live in `App` (spec 06).
- `ContextMenu` — covered by spec 03.
- `DetailPanel` — covered by spec 04.

## Steps

1. Create `ui/src/components/Modal.res` (new channel modal) with:
   - Props: `onClose: unit => unit`, `onCreated: Types.channel => unit`
   - Local state:
     - `inputValue: string` — the slug input field value
     - `error: option<string>` — validation or API error message
     - `phase` variant: `Creating` (default) | `Success(url: string)`
   - `useEffect` (runs once on mount): focus the slug `<input>` element via a React ref
   - `Creating` phase renders:
     - A text input for the channel slug
     - A submit button that calls `Api.createChannel(inputValue)`, transitions to `Success(webhookUrl)` on `Ok`, sets `error` on `Error`
     - An error message display when `error` is `Some(...)`
     - A cancel button calling `onClose`
   - `Success(url)` phase renders:
     - The webhook URL in a read-only input or code block
     - A copy-to-clipboard button using `Navigator.clipboard.writeText`
     - A "Done" button calling `onCreated(channel)` and then `onClose`

2. Create `ui/src/components/EditResponseModal.res` with:
   - Props: `target: option<Types.request>`, `onClose: unit => unit`, `onSaved: Types.request => unit`
   - Returns `React.null` when `target` is `None`
   - Local state:
     - `statusInput: string` — HTTP status code input value
     - `bodyInput: string` — response body textarea value
     - `error: option<string>` — validation or API error message
   - `useEffect` keyed on `target`: when `target` changes to `Some(req)`, pre-populate `statusInput` with `string_of_int(req.responseStatus)` and `bodyInput` with decoded `req.responseBody`
   - On save:
     - Validate `bodyInput` is valid JSON or empty (attempt `Js.Json.parseExn` in a try/catch); set `error` if invalid
     - Parse `statusInput` to int; set `error` if not a valid HTTP status
     - Call `Api.patchRequest(channelSlug, req.id, status, bodyInput)` on validation pass
     - Call `onSaved(updatedRequest)` on `Ok`; set `error` on `Error`
   - Renders a close button calling `onClose` and a save button triggering the above save logic

## Acceptance Criteria

- `npx rescript build` succeeds with no type errors.
- `Modal` transitions from the `Creating` phase to the `Success` phase after a successful `Api.createChannel` call.
- `EditResponseModal` renders `null` when `target` is `None`.
- `EditResponseModal` pre-populates form fields when `target` transitions from `None` to `Some(req)`.
- Submitting `EditResponseModal` with invalid JSON in `bodyInput` displays an error and does not call `Api.patchRequest`.
- Both modals call their `onClose` prop when the cancel/close button is clicked.

## Dependencies

- spec-01-frontend-project-setup
- spec-02-foundation-types-api-utils
