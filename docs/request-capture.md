# Request Capture

- A Request to an unknown Slug creates its Channel.
- The Cap is 100 Requests.
- When the Cap is reached, the oldest Request across all Channels is removed to make room.
- The Served Response is recorded with the Request and never changes, even if the Response Rule changes later.
- A Rejected Request receives status `400`. It appears only in the Watch View and does not count toward the Cap.
