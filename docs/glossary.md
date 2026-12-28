# Glossary

**Channel**: A named destination that groups Requests.

**Slug**: The unique name of a Channel, used as the first segment of its URL.

**Request**: One captured inbound HTTP call. Belongs to exactly one Channel.
_Avoid_: webhook, hit, call

**Endpoint**: A Channel, method and exact path that a Request is sent to. The query is not part of it.
_Avoid_: route

**History**: The Requests of one Endpoint, newest first.

**Rejected Request**: An inbound HTTP call whose URL has no valid Slug. Belongs to no Channel.

**Response Rule**: The status and body to return for one Endpoint.
_Avoid_: override, configured response

**Default Response**: The response returned when no Response Rule matches: status `200`, body `{}`.

**Served Response**: The status and body that were actually returned for a Request.

**Cap**: The maximum number of Requests kept across all Channels.

**Inspect View**: The three-pane layout for browsing Channels, their Endpoints, and the History of one Endpoint.

**Watch View**: The live stream of Requests from all Channels, shown with their bodies.
_Avoid_: log view, log watcher
