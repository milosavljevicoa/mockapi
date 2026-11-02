---
status: completed
completed: 2026-10-30
---

# Spec 04 — DetailPanel Component

## Goal

Implement the `DetailPanel` component that occupies the right column of the three-panel layout, displaying the full detail of a selected HTTP request including headers, query params, body with syntax highlighting, and the response section with an edit button.

## Context

`DetailPanel` is the most visually complex single component. It has one piece of local state — the active body sub-tab (`Pretty` | `Raw`) — managed with `useState`. Everything else is read from props.

The body pane uses `dangerouslySetInnerHTML` to render the HTML string produced by `Utils.highlightJson`. This is safe because `highlightJson` HTML-escapes all user-controlled content via `escHtml` before wrapping tokens in `<span>` tags (established in spec 02). The safety contract must be noted in a comment next to the `dangerouslySetInnerHTML` usage.

Display rules:
- When `request` prop is `None`, render a placeholder/empty state prompting the user to select a request.
- When a section (headers, query params, body) is empty or absent, render an appropriate empty-state message rather than an empty table.
- The response section always shows the current `responseStatus` and `responseBody` (decoded via `Utils.decodeBody` if base64), plus an "Edit response" button that calls `onEditResponse`.
- The body sub-tab toggle (Pretty / Raw) is only shown when a body is present. "Pretty" renders the highlighted HTML; "Raw" renders the decoded plain text in a `<pre>` block.

## Out of Scope

- The `EditResponseModal` that opens when the "Edit response" button is clicked — covered by spec 05.
- Any API calls — `DetailPanel` is a pure display component.
- `ChannelPanel`, `RequestPanel`, `ContextMenu` — covered by spec 03.

## Steps

1. Create `ui/src/components/DetailPanel.res` with:
   - Props:
     - `request: option<Types.request>`
     - `activeChannel: option<string>`
     - `onEditResponse: Types.request => unit`
   - Local state: `activeBodyTab` (`Pretty` | `Raw` variant), initialized to `Pretty`, managed with `useState`
   - Render structure:
     a. If `request` is `None`: render a centered empty-state placeholder.
     b. If `request` is `Some(req)`:
        - **Overview grid**: method badge, full path, received timestamp (`Utils.fmtTimestamp`), body size (`Utils.fmtSize`)
        - **Headers table**: two-column table of header name → value pairs from `req.headers`; empty-state row when dict is empty
        - **Query params table**: two-column table from `req.query`; empty-state row when dict is empty
        - **Body pane**: shown only when `req.body` is non-empty after decoding
          - Tab toggle buttons for "Pretty" and "Raw"
          - "Pretty" tab: a `<div>` with `dangerouslySetInnerHTML` set to `Utils.highlightJson(decodedBody)`; add a code comment explaining the XSS safety contract
          - "Raw" tab: a `<pre>` element containing the plain decoded body text
        - **Response section**: displays `req.responseStatus` and the decoded `req.responseBody`; includes an "Edit response" button that calls `onEditResponse(req)`

## Acceptance Criteria

- `npx rescript build` succeeds with no type errors.
- When `request` is `None`, the component renders the empty-state view (verifiable by visual inspection or a storybook/manual test).
- The body pane toggles correctly between Pretty and Raw tabs when both buttons are clicked.
- `dangerouslySetInnerHTML` is used exactly once (for the Pretty body view) and has a comment referencing the `escHtml` safety contract.
- No API calls (`Api.*`) appear in the component file.
- All Tailwind class strings are literal (no concatenation).

## Dependencies

- spec-01-frontend-project-setup
- spec-02-foundation-types-api-utils
