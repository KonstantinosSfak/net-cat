# TCPChat

A group chat server written in Go. People connect from their terminal with `nc` (Netcat), choose a name and chat in real time. Up to 10 clients can be connected at once.

Built by a team of three at Zone01 Athens, using only the Go standard library.

This is what the server sends to Kostis after they enter their name:

```txt
Kostis has joined our chat...
[2026-12-15 13:35:48][Kostis]:Hello everyone!
Aris has joined our chat...
[2026-12-15 13:35:50][Aris]:Hi Kostis!
Aris has left our chat...
```

## Features

- Messages reach everyone, with the time and the sender's name.
- New clients see the earlier messages before they join the live chat.
- Everyone is told when someone joins or leaves.
- Empty names and names over 64 bytes are rejected, and the client can try again.
- Empty messages are ignored, and messages over 4,096 bytes are rejected without disconnecting the client.
- An eleventh client gets `Chat is full`. The place opens again when someone leaves.
- A client that stops receiving messages is disconnected without holding up the others.

## Run it

You need Go 1.26.2 or newer and `nc`.

```bash
go build -o TCPChat .
./TCPChat
```

The server listens on port `8989`. To use another port:

```bash
./TCPChat 2525
```

Then connect from a second terminal, using the same port as the server:

```bash
nc localhost 8989
```

From another computer on the same network, use the server's IP address instead of `localhost`. Its firewall must allow the port.

Press **Ctrl+C** to leave the chat or to stop the server. The history is kept in memory, so it is lost when the server stops.

## How it works

1. **Connection:** `main.go` accepts each connection and handles it in its own goroutine, so a client who is still typing a name doesn't block anyone else.
2. **Entry:** the `server` package reserves one of the 10 places under a mutex, then asks for the name. If the client disconnects at this point, the place is released.
3. **Session:** each client has one goroutine that reads from the connection and one that writes to it. Outgoing messages wait in a buffered channel.
4. **Room:** the `chat` package keeps the members and the history behind one mutex, so everyone gets messages in the same order and newcomers don't miss or repeat any.

The room never waits for a slow connection. If a client's queue fills up, or a write takes more than 10 seconds, only that client is disconnected.

## Project structure

```txt
main.go             port argument, listener and accept loop
internal/server/    10-client limit, welcome message and name entry
internal/chat/      members, history and broadcasts
internal/session/   reading, writing and cleanup for each client
docs/               requirements, design notes and test results
tasks/              how the team split the work
```

## Tests

```bash
go test -race ./...
```

The tests cover the port argument, name entry, the client limit, message order, history, slow clients and cleanup after a disconnect.

The chat was also tested with real `nc` clients on one computer, including over a virtual network. It has not yet been tested between different computers. The details are in [docs/audit_test.md](docs/audit_test.md).

## Team

| Member | Main part |
| --- | --- |
| Kostis | Server startup, ports, name entry and the client limit ([tasks](tasks/kostis-tasks.md)) |
| Aris | Members, broadcasts, history and announcements ([tasks](tasks/aris-tasks.md)) |
| Spyros | Client sessions, message delivery and disconnects ([tasks](tasks/spyros-tasks.md)) |

We agreed on the interfaces between the parts first, so each of us could build and test our own part separately. The design is described in [docs/architecture.md](docs/architecture.md).

## How AI was used

Kostis used an AI assistant only as a mentor for their part: to explain ideas and give hints, not to write the code.
