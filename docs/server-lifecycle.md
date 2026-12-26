# Server Lifecycle

- The application opens with the server stopped and asks for a port. There are no launch settings.
- If the chosen port is unavailable, the error is shown and any running server keeps running.
- The server can be stopped, and restarted on another port, without leaving the application.
- Stopping the server or changing its port keeps all Channels, Requests and Response Rules.
- Quitting the application discards everything.
