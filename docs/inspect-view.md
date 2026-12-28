# Inspect View

- A Channel's Requests are grouped by Endpoint. The most recently active Endpoint comes first, with its number of Requests.
- Selecting an Endpoint shows its History, starting at the newest Request.
- Requests that arrive never move what the user is reading. They are counted as new until the user views the newest Request of their Endpoint, or changes Channel.
- When the Request being read is removed, the oldest one left in its History takes its place.
- An Endpoint without Requests is not listed. Its Response Rule still applies.
- The History shows every Request in full, one after another, with a line between them. The Request at the top of the pane is the selected one.
- Moving to a newer or older Request goes to its start. The user can also return to the start of the selected Request.
- Only the newest Request in a History shows what the next matching call will receive.
