# tcp-chat-server

A terminal-based chat server built on raw TCP in Go.

No frameworks, no HTTP — just `net.Conn`, goroutines, and a
command channel that routes everything through a single event loop.

## What it actually does

Connect via `nc` or the included client and you get a prompt.
From there you can set a name, create or join groups, send messages,
and leave — all through typed commands over a raw TCP connection.

Groups are created on join and cleaned up automatically when the
last member leaves. No persistence, no state between restarts —
just raw concurrent connections talking to each other.

## Running it

```bash
# start the server
go run .

# connect (in separate terminals)
nc localhost 8080
```

## Commands

```
name <name>   set your display name (max 12 chars)
join <group>  join a group, creates it if it doesn't exist
groups        list active groups
msg <text>    send a message to your current group
leave         leave your current group
quit          disconnect
help          show commands
```

## How it works

The server runs a single `commands` channel that all connected
clients write to. One goroutine processes commands sequentially,
`setName`, `joinGroup`, `sendMessage`, etc. Each client gets its
own goroutine for reading input.

Groups are stored as a `map[string]*group` on the server. Each
group tracks its members by `net.Addr`. When a member leaves or
disconnects, the group broadcasts it and if the group is empty,
it gets deleted from the map.

The command parser splits raw input into a `command` struct with
an ID and args, so the server never touches raw strings after
the initial parse.

## What I learned

Routing all mutations through a single channel instead of locking
a shared map everywhere makes the concurrency story much simpler,
one place where state changes, everything else just sends commands.
The tradeoff is that slow command processing blocks all clients.
A worker pool would fix that but adds complexity I didn't need here.

## Stack

Go 1.26.4 · stdlib only · no external dependencies
