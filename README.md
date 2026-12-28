# MockAPI

A terminal application for inspecting inbound HTTP calls. Point a webhook or any other sender at it, see exactly what was sent, and decide what the sender gets back.

![The Inspect View with the Channels, Endpoints and History panes](docs/images/inspect-view.png)

It is one program with no database, no configuration and no browser. **Quitting discards everything**, because all data is kept in memory.

## Quick start

You need Go 1.26 or later.

```bash
git clone https://github.com/milosavljevicoa/mockapi
cd mockapi
make run
```

Press `enter` to start the server on port `9000`, or type another port first. Then send something from another terminal:

```bash
curl -X POST localhost:9000/my-webhook/users/123 -d '{"event":"push"}'
```

The server listens on all network interfaces, so other machines on your network can reach it too.

## How it works

**Channels** group Requests. The first segment of the URL path, `my-webhook` above, is the Channel's Slug. A Request to an unknown Slug creates its Channel. A Slug has 3 to 50 lowercase letters, digits and hyphens, and cannot start or end with a hyphen. A call without a valid Slug receives status `400` and appears only in the Watch View.

**Requests** are kept up to the newest 100 across all Channels.

**Endpoints** group the Requests of a Channel by method and exact path. The query is not part of the path. The Requests of one Endpoint are its History, newest first. The third pane shows all of them in one scroll, and marks the one at the top as selected.

**Response Rules** set the status and JSON body returned for one Endpoint. To create one, select the Endpoint and press `e`. Without a rule, the sender gets `200` with the body `{}`.

**Two views** show the Requests. The Inspect View, shown above, is for browsing one Channel at a time. The Watch View is a live stream from all Channels:

![The Watch View with Requests from several Channels and one dimmed Rejected Request](docs/images/watch-view.png)

## Keys and commands

These are the main ones. Press `?` in the application for the full list.

| Key | Action |
|---|---|
| `w` | Switch between the Inspect View and the Watch View |
| `1` / `2` / `3` | Focus Channels, Endpoints or History |
| `j` / `k` | Move down / up, or scroll the History |
| `h` / `l` | Start of the newer / older Request |
| `space` | Start of the selected Request |
| `enter` | Open the selected item |
| `/` | Filter |
| `n` | Create a Channel |
| `y` / `Y` | Copy the Channel's URL / the Request's body |
| `e` / `D` | Edit / delete the Endpoint's Response Rule |
| `dd` | Clear the Channel's Requests |
| `ctrl-c` | Quit |

| Command | Action |
|---|---|
| `:start [port]` | Start the server |
| `:stop` | Stop the server and keep all data |
| `:port <n>` | Move the server to another port and keep all data |

## Development

`make build` builds the `./mockapi` binary. `make test` runs `go vet` and the tests with the race detector.

The [glossary](docs/glossary.md) defines the terms used here, and [`spec/adr/`](spec/adr/) records why MockAPI works the way it does.

## License

[MIT](LICENSE)
