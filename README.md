# MockAPI

A terminal application for inspecting inbound HTTP calls. Start its server on a port you choose, point a sender at a Channel URL, and see exactly what was sent: method, path, headers, query parameters and body. You can also decide what the sender gets back.

![The Inspect View with the Channels, Requests and Request panes](docs/images/inspect-view.png)

It is one program with no database, no configuration and no browser. It needs an interactive terminal of at least 40 columns by 10 rows.

**Quitting discards everything.** Channels, Requests and Response Rules exist only in memory.

---

## Build and run

You need Go 1.26 or later.

```bash
git clone https://github.com/milosavljevicoa/mockapi
cd mockapi
make run
```

| Command | What it does |
|---|---|
| `make run` | Run the application |
| `make build` | Build the `./mockapi` binary |
| `make test` | Run `go vet` and the tests with the race detector |

There are no flags or environment variables to configure the server. The application opens with the server stopped and asks for a port, with `9000` filled in. Press `enter` to start, or `esc` to look around first and start later with `:start`.

Then send something from another terminal:

```bash
curl -X POST localhost:9000/my-webhook/users/123 -d '{"event":"push"}'
```

The server listens on all network interfaces, so other machines on your network can reach it too. Stopping it or moving it to another port keeps all data. If a new port is unavailable, you see the error and a running server stays where it is.

---

## Channels

A Channel is a named destination that groups Requests. The first segment of the URL path is the Channel's Slug:

```
POST http://localhost:9000/my-webhook/users/123
                           ^^^^^^^^^^
                           Slug
```

A Request to an unknown Slug creates its Channel. You can also create one yourself with `n` or `:new`. If you give no Slug, you get a random one such as `silent-river-4821`.

### Slug rules

- Lowercase letters, digits and hyphens only
- 3 to 50 characters
- Cannot start or end with a hyphen

A call whose URL has no valid Slug, such as `/` or `/_/x`, is a Rejected Request. It receives status `400`, belongs to no Channel and appears only in the Watch View.

### How much is kept

MockAPI keeps the newest 100 Requests across all Channels. When a new one arrives after that, the oldest is removed. Rejected Requests do not count toward this Cap.

---

## Inspect View

The application opens in the Inspect View, which has three panes:

```
╭ 1 Channels ───────┬ 3 Request ───────────────────────╮
│                   │                                  │
├ 2 Requests ───────┤                                  │
│                   │                                  │
╰───────────────────┴──────────────────────────────────╯
```

- **Channels**: the most recently active first.
- **Requests**: those of the selected Channel, newest first. New ones do not move your selection. The title counts them instead, as in `2 new`.
- **Detail**: one Request, with its Headers, Query, Body and Response. It shows all of them at once, or one per tab after you press `a`. Response shows the Served Response, and what the next matching call would get.

Pretty JSON bodies are highlighted, and methods and statuses have their own colours. The colours come from your terminal's theme, so yours can differ from the screenshots.

One tab at a time, after a Response Rule was added:

![Detail with only the Response tab, which shows a 201 from a Response Rule](docs/images/response-tab.png)

A terminal narrower than 100 columns shows only the focused pane.

| Key | Action |
|---|---|
| `1` / `2` / `3` | Focus Channels, Requests or Detail |
| `j` / `k` | Move down / up in a list, or scroll Detail |
| `gg` / `G` | Top / bottom |
| `ctrl-d` / `ctrl-u` | Half a page down / up |
| `[` / `]` | Previous / next Detail tab |
| `a` | Switch between all Detail tabs at once and one tab |
| `enter` | Open the selected Channel or Request |
| `r` | Switch between pretty and raw body |
| `/` | Filter the focused list |
| `esc` | Clear the focused list's filter |
| `n` | Create a Channel |
| `y` | Copy the selected Channel's URL |
| `Y` | Copy the selected Request's body (Requests, Detail) |
| `e` | Edit the selected Request's Response Rule (Requests, Detail) |
| `D` | Delete that Response Rule (Requests, Detail) |
| `dd` | Clear the selected Channel's Requests (Channels, Requests) |

Panes in brackets are the ones where the key works. The status bar shows the main keys of the focused pane, as many as fit. Channels are filtered by Slug, and Requests by method or path. `dd` and `D` ask first: `y` confirms, `n` or `esc` cancels.

---

## Watch View

![The Watch View with Requests from several Channels and one dimmed Rejected Request](docs/images/watch-view.png)

Press `w` to switch to the Watch View, a live stream of the Requests from all Channels with their bodies. Each entry shows its time, method, path and response status. The newest is at the bottom, a bar marks the selected one, and Rejected Requests are dimmed. A long body is cut, so open the Request to see all of it.

The view follows new entries until you move up. It then pauses and counts what arrives, until you press `G`.

| Key | Action |
|---|---|
| `j` / `k` | Next / previous entry; `k` stops following |
| `gg` | Oldest entry |
| `G` | Newest entry, and follow new ones |
| `ctrl-d` / `ctrl-u` | Half a page down / up |
| `enter` | Open the selected Request in the Inspect View |
| `/` | Filter by Slug, method, path or body |
| `esc` | Clear the filter |

---

## Response Rules

Every Request receives the Default Response, status `200` with the body `{}`, unless a Response Rule matches it. A Response Rule sets the status and body for one Channel, method and exact path. The query string is ignored.

To create or change one, select a Request that it should match and press `e`. The status must be from 200 to 599, and the body must be valid JSON. The rule applies from the next call on. A Request that was already captured keeps its Served Response.

| Key | Action |
|---|---|
| `tab` | Switch between status and body |
| `ctrl-s` | Save |
| `ctrl-e` | Edit the body in `$EDITOR` |
| `esc` | Cancel |

If `$EDITOR` is not set, `ctrl-e` opens `vi`.

---

## Keys and commands everywhere

These keys work in both views, except `ctrl-c`, which quits from anywhere:

| Key | Action |
|---|---|
| `:` | Open the command line |
| `?` | Open help |
| `w` | Switch between the Inspect View and the Watch View |
| `ctrl-c` | Quit |

Type `:` and then a command:

| Command | Action |
|---|---|
| `:start [port]` | Start the server |
| `:stop` | Stop the server and keep all data |
| `:port <n>` | Move the server to port n, or start it there |
| `:new [slug]` | Create a Channel, with a random Slug if none is given |
| `:clear` | Clear the selected Channel's Requests |
| `:help` | Open help |
| `:q` | Quit |

While typing in a prompt, a filter or the command line, `enter` accepts and `esc` cancels.

The command line shows a menu of the commands that match what you have typed. `tab` or `ctrl-n` fills in the next one, and `shift-tab` or `ctrl-p` the previous one. After the name of a command, the menu shows which arguments it takes.

![The command line with its completion menu open](docs/images/command-menu.png)

In help:

| Key | Action |
|---|---|
| `j` / `k` | Scroll down / up |
| `ctrl-d` / `ctrl-u` | Half a page down / up |
| `esc` or `?` | Close |

---

## More

- [`docs/glossary.md`](docs/glossary.md) defines the terms used here and in the application.
- [`spec/adr/`](spec/adr/) records why MockAPI works the way it does.
