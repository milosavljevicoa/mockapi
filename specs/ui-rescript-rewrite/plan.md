# Implementation Plan: ui-rescript-rewrite

**Scope key:** `ui-rescript-rewrite` — Rewrite MockAPI's UI from a single monolithic HTML/vanilla-JS file to a ReScript-React application with Tailwind v4 and a Vite-based build pipeline.

**Scope summary:**
- **What needs to change:** Replace `ui/static/index.html` (vanilla JS + inline CSS) with a ReScript-React app using Tailwind v4 (CSS-first, @theme config, @tailwindcss/vite plugin). Introduce a Vite dev server (HMR, proxies `/_/api` to Go) and production build. Add a Makefile at repo root for `build`, `build-ui`, `build-api`, `dev`.
- **What must stay the same:** Go binary stays self-contained (built files embedded via `//go:embed`). All API endpoints (`/_/api/*`) unchanged — no backend changes. Three-panel layout and all features: channel creation modal, request list, detail view (headers/body/query/response), edit-response modal, context menu, copy URL, dark theme.
- **Constraints settled in design:** ReScript-React (`@rescript/react`), Tailwind v4 CSS-first, Vite (dev server + bundler, replaces standalone esbuild), Makefile, global `useReducer` for data state + local `useState` for modal/context-menu UI state, `dangerouslySetInnerHTML` for JSON highlight, empty stubs in `ui/static/` committed so Go can compile without npm.

**Implementation plan:**
```
1. Set up frontend project (tooling, config, stubs)
   Create: ui/package.json (react, react-dom, rescript, @rescript/react, vite, @tailwindcss/vite),
   ui/rescript.json (JSX v4, ES modules, src dir), ui/vite.config.js (@tailwindcss/vite plugin,
   dev proxy /_/api → :9000, outDir 'static', stable filenames no hash), ui/index.html (thin shell:
   link + <div id="root"> + module script), ui/src/styles.css (@import tailwindcss, @source pointing
   at .res files, @theme block with all dark theme tokens, @layer for scrollbar + JSON highlight
   classes). Commit empty stubs ui/static/main.js and ui/static/styles.css. Update .gitignore for
   node_modules, .res.js intermediates, and the built static files.

2. Foundation layer — Types, Api, Utils
   - ui/src/Types.res — channel, request, appState, action discriminated union
   - ui/src/Api.res — typed fetch wrappers returning promise<result<T, string>> for all five API
     operations (fetchChannels, fetchRequests, createChannel, clearRequests, patchRequest)
   - ui/src/Utils.res — fmtTimestamp, fmtSize, stripSlugPrefix, decodeBody (base64→UTF-8 via
     TextDecoder), escHtml, highlightJson (returns HTML string with escaped content + span classes),
     methodColorClass (returns full verbatim Tailwind class strings — no dynamic concatenation)
   No UI, no React. Can be built and type-checked independently.

3. Leaf components — ChannelPanel, RequestPanel, ContextMenu
   - ChannelPanel.res — channel sidebar list, active state, menu button
     Props: channels, activeChannel: option<string>, onSelect: string => unit,
            onMenuClick: (~slug, ~x, ~y) => unit
   - RequestPanel.res — request list with method badges, refresh button
     Props: requests, activeRequestId: option<string>, activeChannel: option<string>,
            onSelect: Types.request => unit, onRefresh: unit => unit
   - ContextMenu.res — positioned overlay, Copy URL + Clear actions
     Props: slug: option<string> (None = hidden), x: int, y: int,
            onCopyUrl, onClear, onClose
   Pure display components with no complex local state. All depend only on Types and Utils.

4. DetailPanel
   ui/src/components/DetailPanel.res
   Props: request: option<Types.request>, activeChannel: option<string>,
          onEditResponse: Types.request => unit
   Local useState for active body sub-tab (Pretty/Raw).
   Renders: overview grid, headers table, query table, body pane (dangerouslySetInnerHTML for JSON
   highlight output from Utils.highlightJson), response section with Edit button.
   Empty states for when request is None or sections are empty.

5. Modals — Modal, EditResponseModal
   - Modal.res — new channel modal
     Props: onClose: unit => unit, onCreated: Types.channel => unit
     Local state: inputValue, error, phase variant (Creating | Success(url))
     useEffect to focus input on open. Shows create form then success view with webhook URL + copy.
   - EditResponseModal.res — edit response modal
     Props: target: option<Types.request> (None = closed), onClose, onSaved: Types.request => unit
     Local state: statusInput, bodyInput, error
     Validates JSON body before saving. Calls patchRequest API.

6. Root — App, Index
   - App.res — useReducer for global appState + action (pure reducer). Local useState for
     modalOpen: bool, editTarget: option<Types.request>, contextMenu: option<{slug,x,y}>.
     useEffect on mount to fetch channels. useEffect on activeChannel to fetch requests.
     Global keydown listener (Escape closes all overlays) + document click listener (closes context
     menu) via useEffect. Three-panel flexbox layout composing all components.
   - Index.res — ReactDOM.Client.createRoot(document.querySelector("#root")) → render <App />

7. Build system and docs
   - Makefile at repo root:
     build-ui: cd ui && npm ci && npx rescript build && npx vite build
     build-api: go build -o mockapi .
     build: build-ui then build-api (sequential dependency)
     dev: parallel rescript build -w + vite dev + go run . (with comment: restart go run manually on .go changes)
   - spec/adr/ADR-006-vite-rescript-build.md — supersedes ADR-002; documents switch from
     single-file no-toolchain to Vite + ReScript, rationale, consequences

Risks:
- go build fails if stubs are deleted and make build-ui hasn't run — stubs must stay committed
- methodColorClass must return full verbatim Tailwind class strings (no dynamic concatenation) for v4 scanner
- dangerouslySetInnerHTML in DetailPanel is safe only because highlightJson HTML-escapes all content before wrapping in spans
- Intermediate .res.js files in ui/src/ must be gitignored but present for Vite during dev/build
- Full rewrite — all existing features must be regression-tested against the original

Complexity: Large
```
