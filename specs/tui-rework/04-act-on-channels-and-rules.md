---
status: done
completed: 2026-12-26
depends-on: 03-inspect-requests.md
---

# act-on-channels-and-rules

**Goal**: Let the user create, copy and clear from the Inspect View, and control what the server returns.

## Domain
- **Slug**: a Channel's unique name and the first segment of its URL.
- **Response Rule**: the status and JSON body to return for one Channel, method and exact path.
- **Default Response**: `200` with body `{}`, returned when no Response Rule matches.
- **Served Response**: what was actually returned for a past Request. Editing a rule never changes it.

## Current state
- `CreateChannel` rejects duplicates but does not validate the Slug (`store/store.go:61`); `ValidateSlug` does (`store/slug.go:15`).
- `GenerateSlug` makes a random unused Slug (`store/slug.go:51`).
- `ClearRequests` keeps Response Rules (`store/store.go:171`).
- Specs 02 and 03 provide the shell and the Inspect View, which is read-only.

## Requirements
1. These keys work in the Inspect View:

   | Keys | Panes | Action |
   |---|---|---|
   | `n` | any | Create a Channel |
   | `y` | any | Copy the selected Channel's URL |
   | `Y` | Requests, Detail | Copy the selected Request's body |
   | `e` | Requests, Detail | Edit the Response Rule for the selected Request's method and path |
   | `D` | Requests, Detail | Delete that Response Rule, after a confirmation |
   | `dd` | Channels, Requests | Clear the selected Channel's Requests, after a confirmation |

2. `:new [slug]` creates a Channel and `:clear` clears the selected one, with the same confirmation as `dd`.
3. A blank Slug generates one. An invalid or duplicate Slug shows the reason and, in the prompt, keeps the typed text. The new Channel becomes selected.
4. `y` copies `http://localhost:<port>/<slug>`. If the server is stopped, it copies nothing and shows "start the server first".
5. `Y` copies the body exactly as received, not the pretty or sanitised form.
6. Copying uses the terminal's clipboard support (OSC 52) and, on macOS, also `pbcopy`. A `pbcopy` failure shows an error.
7. The clear confirmation names the Channel and the number of Requests. Clearing keeps the Channel and its Response Rules.
8. `e` opens a form with status and body, prefilled from the current rule or the Default Response. It shows which method and path it applies to.
9. In the form, `tab` switches fields, `ctrl-s` saves and `esc` cancels.
10. Saving needs a status from `200` to `599` and a valid JSON body. Otherwise the form stays open with the error and the typed values. A saved rule applies to the next matching call.
11. `ctrl-e` opens the body in `$EDITOR`, or `vi` if it is unset. Values such as `code --wait` work. On return, the form holds the edited text, still unsaved. If the editor fails, the previous text is kept and the error is shown. The temporary file is always removed.
12. `D` with no rule to delete says so and asks nothing.
13. A key with nothing to act on shows a short notice.
14. Confirmations and the form act on what was selected when they opened, even if Requests arrive or are removed meanwhile.
15. Help lists every key and command added here.

## Contracts
Uses from spec 01: `(*Store).SetResponseRule` with its validation, `HasResponseRule`, `DeleteResponseRule` and `(*Server).Port`.
Uses from spec 02: `setNotice`, `askPrompt`, `askConfirm`, and the command and help data.
Uses from spec 03: `selectedChannel` and `selectedRequest`.

## Constraints / Non-goals
- These keys act only in the Inspect View, not the Watch View.
- Rules are created only from a captured Request. No wildcard paths, custom response headers or non-JSON bodies.
- No deleting a Channel or a single Request.

## Architecture decisions
- Copying uses both methods because not every terminal supports OSC 52, and OSC 52 gives no sign of failure.
- Deleting a rule is separate from editing it, so returning to the Default Response is explicit.

## References
- Bubble Tea v2 provides `tea.SetClipboard` for OSC 52 and `tea.ExecProcess` for running the editor.
- **Conventions**: the `tui` package and its tests from specs 02 and 03. Make `pbcopy` replaceable in tests so they never touch the real clipboard.

## Verification
- **Setup**: `tmux` for the manual check; `EDITOR=vi`.
- **Run**: `go vet ./... && go test -race ./... && go build -o mockapi .`
- **Done when**: all pass, with tests covering every key and command, each validation error, and Requests changing while a form or confirmation is open.
- **Manual check**: in `tmux`, set a rule to `422` through `ctrl-e`, `curl` the path and see `422`, while the earlier Request still shows its original Served Response. Delete the rule and see `200 {}`. Paste after `y` and `Y`.
