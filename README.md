# pair-live

Real-time multiplayer coding from the terminal. Any editor. Any AI.

Two developers connect in real-time with built-in chat, file change notifications, and AI context sharing. Works alongside Cursor, Claude Code, Codex, VS Code, vim, or any editor.

## Quick Start

```bash
# Dev A starts a session
pair-live start auth-feature

# Dev B joins (on a different machine, any editor)
pair-live join PAIR-7X3KAB

# Or auto-discover if on same repo + branch
pair-live join
```

## What You Get

A split-pane terminal UI:

```
+----------------------------------+----------------------------------+
|          CHAT                    |         ACTIVITY                  |
|                                  |                                  |
|  [10:04] gowtham: can you        |  Partner: devB                   |
|  handle the auth middleware?     |  Status: online                  |
|                                  |  Editing: src/api.py             |
|  [10:05] devB: on it, what       |                                  |
|  token format are we using?     |  File Changes:                   |
|                                  |  [10:05] devB edited api.py      |
|  [10:06] gowtham: JWT with       |  [10:04] you edited auth.py      |
|  sub, email, iat fields         |                                  |
|                                  |                                  |
|  > type a message...            |  Session: auth-feature            |
+----------------------------------+----------------------------------+
| PAIR-7X3KAB | realtime | you: 5 edits | partner: 3 edits | 12 min |
+----------------------------------+----------------------------------+
```

**Chat** without leaving the terminal. No Slack needed.

**File changes** broadcast in real-time. You see what your partner edits as it happens.

**AI awareness** via `pair-context.md`. Your AI coding tool (Cursor, Claude Code, Codex) reads this file and knows what both devs are doing.

## How It Works

```
Dev A (any editor)              Supabase Realtime              Dev B (any editor)
      |                              |                              |
      |--- edits file -------------->|                              |
      |                         file watcher                        |
      |                         broadcasts change                   |
      |                              |--- websocket --------------->|
      |                              |                         activity pane
      |                              |                         updates
      |                              |                              |
      |                         pair-context.md                     |
      |                         updates on BOTH                     |
      |                         machines                            |
      |                              |                              |
      |<-- AI reads context          |         AI reads context --->|
```

- **pair-live** is a single Go binary. Zero dependencies.
- **Supabase Realtime** is the WebSocket relay. Built-in, no setup needed.
- **pair-context.md** is the AI bridge. Any tool that reads project files gets partner awareness.

## AI Tool Integration

pair-live writes `.pair-live/pair-context.md` with your partner's activity. Point your AI tool at it:

**Claude Code:** Add `@.pair-live/pair-context.md` to CLAUDE.md

**Cursor:** Add `@.pair-live/pair-context.md` to .cursorrules

**Codex:** Reference in AGENTS.md

**Any AI tool:** It's a markdown file in your project. Any tool that reads project files will see it.

## Commands

```bash
pair-live start <name>     # Create a session, open TUI
pair-live join <code>      # Join by session code
pair-live join             # Auto-discover (same repo + branch)
pair-live status           # Check session info (no TUI)
```

Inside the TUI:
- Type and press Enter to send chat messages
- `/end` or Ctrl+C to leave
- `/files` to see changed files
- `/help` for commands

## Install

### From source
```bash
go install github.com/gowtham012/pair-live@latest
```

### Build locally
```bash
git clone https://github.com/gowtham012/pair-live.git
cd pair-live
go build -o pair-live .
```

## Tech Stack

- **Go** with [bubbletea](https://github.com/charmbracelet/bubbletea) (TUI)
- **Supabase Realtime** (WebSocket relay, zero setup)
- **fsnotify** (file watching)
- **cobra** (CLI framework)

## Tests

```bash
go test -v ./...
```

9 tests covering session management, relay protocol, Supabase connectivity, context writer, file watcher with .gitignore support, and live two-client message delivery.

## License

MIT
