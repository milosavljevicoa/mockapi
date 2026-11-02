---
status: completed
completed: 2026-10-30
---

# Spec 03 — Leaf Components: ChannelPanel, RequestPanel, ContextMenu

## Goal

Implement the three pure display components that form the left and center columns of the three-panel layout, plus the context menu overlay, so they can be reviewed and merged independently of the detail panel, modals, and root app.

## Context

These components are called "leaf" components because they have no complex local state (no async operations, no sub-tabs, no form state) and do not call API functions directly — all data is passed in via props and all user interactions are surfaced via callback props. This makes them straightforward to review and test in isolation.

They depend on `Types` and `Utils` from spec 02 but do not depend on any other component spec.

Layout expectations:
- `ChannelPanel` occupies the leftmost column. It lists channels by slug, highlights the active one, and exposes a kebab/menu button per channel that triggers the context menu.
- `RequestPanel` occupies the center column. It lists requests for the active channel with HTTP method badges (colored via `Utils.methodColorClass`), timestamps, and a refresh button.
- `ContextMenu` is a position-absolute overlay rendered at `(x, y)` coordinates. When `slug` prop is `None`, the component renders nothing (or `null`). It offers two actions: "Copy URL" and "Clear requests".

All Tailwind classes used must be full literal strings (not dynamically built) so the Tailwind v4 scanner includes them.

## Out of Scope

- `DetailPanel` — covered by spec 04.
- Any modal component — covered by spec 05.
- The root `App` component that composes everything — covered by spec 06.
- Any API calls — these components receive data as props.

## Steps

1. Create `ui/src/components/ChannelPanel.res` with:
   - Props: `channels: array<Types.channel>`, `activeChannel: option<string>`, `onSelect: string => unit`, `onMenuClick: (~slug: string, ~x: int, ~y: int) => unit`
   - Renders a scrollable list of channel entries; applies an active/selected style when a channel's slug matches `activeChannel`
   - Each entry has a clickable area (calls `onSelect` with the slug) and a menu/kebab button that calls `onMenuClick` with the slug and the button's page coordinates (`event.pageX`, `event.pageY`)
   - Shows an empty state message when `channels` is empty

2. Create `ui/src/components/RequestPanel.res` with:
   - Props: `requests: array<Types.request>`, `activeRequestId: option<string>`, `activeChannel: option<string>`, `onSelect: Types.request => unit`, `onRefresh: unit => unit`
   - Renders a scrollable list of request entries; each entry shows the HTTP method badge (using `Utils.methodColorClass`), the path (using `Utils.stripSlugPrefix`), and the formatted timestamp (using `Utils.fmtTimestamp`)
   - Highlights the active request when its `id` matches `activeRequestId`
   - Includes a "Refresh" button that calls `onRefresh`
   - Shows an empty state message when `requests` is empty or `activeChannel` is `None`

3. Create `ui/src/components/ContextMenu.res` with:
   - Props: `slug: option<string>`, `x: int`, `y: int`, `onCopyUrl: unit => unit`, `onClear: unit => unit`, `onClose: unit => unit`
   - Returns `React.null` when `slug` is `None`
   - When `slug` is `Some(s)`, renders a fixed/absolute-positioned container at `(x, y)` with two action buttons: "Copy URL" (calls `onCopyUrl`) and "Clear requests" (calls `onClear`)
   - Renders a transparent full-screen backdrop behind the menu that calls `onClose` on click, so clicking outside dismisses it

## Acceptance Criteria

- `npx rescript build` succeeds with no type errors across all three new files.
- `ChannelPanel` renders no output (empty state) when passed an empty `channels` array.
- `RequestPanel` renders method badges; the class strings applied come from `Utils.methodColorClass` with no inline concatenation.
- `ContextMenu` renders `null` when `slug` is `None` and renders the menu panel when `slug` is `Some(...)`.
- No direct API calls (`Api.*`) appear in any of the three component files.
- No component imports another component from this spec (they are independent of each other).

## Dependencies

- spec-01-frontend-project-setup
- spec-02-foundation-types-api-utils
