# pair-live

Real-time multiplayer coding from the terminal. Any editor. Any AI.

```
+----------------------------------+----------------------------------+
|          CHAT                    |         ACTIVITY                  |
|                                  |                                  |
|  [10:04] gowtham: can you        |  Partner: devB  ● live           |
|  handle the auth middleware?     |  Editing: src/api.py             |
|                                  |                                  |
|  [10:05] devB: on it, what       |  File Changes:                   |
|  token format are we using?     |  [10:05] devB edited api.py      |
|                                  |  [10:04] you edited auth.py      |
|  [10:06] gowtham: JWT with       |  [10:03] devB edited models.py   |
|  sub, email, iat fields         |                                  |
|                                  |                                  |
|  > type a message...            |  Session: auth-feature            |
+----------------------------------+----------------------------------+
| PAIR-7X3KAB | ● devB src/api.py | you: 5 edits | partner: 3 | 12m |
+----------------------------------+----------------------------------+
```

Two developers connect in real-time with built-in chat, file change notifications, and AI context sharing. Works alongside **Cursor, Claude Code, Codex, VS Code, vim**, or any editor.

One tool replaces your screen sharing + Slack + manual git coordination.

---

## Table of Contents

- [Why pair-live](#why-pair-live)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [How It Works](#how-it-works)
- [User Guide](#user-guide)
- [AI Tool Integration](#ai-tool-integration)
- [Presence Status](#presence-status)
- [Auto-Discovery](#auto-discovery)
- [Architecture](#architecture)
- [Configuration](#configuration)
- [Troubleshooting](#troubleshooting)
- [Running Tests](#running-tests)
- [Contributing](#contributing)
- [License](#license)

---

## Why pair-live

Today, remote pair programming requires 3-4 tools stitched together:

| What you need | Current solution | With pair-live |
|--------------|-----------------|----------------|
| See partner's work | VS Code Live Share / Tuple | Built-in activity pane |
| Talk to partner | Slack / Discord | Built-in chat |
| Sync code | Manual git push/pull | Automatic file notifications |
| AI awareness | Nothing (AI is single-player) | pair-context.md (AI reads it) |
| Works with any editor | No (locked to VS Code) | Yes (any terminal) |

pair-live replaces all of that with a single binary.

---

## Installation

### Prerequisites

- **Go 1.21+** (for building from source)
- **Git** (for auto-discovery feature)
- A terminal that supports colors (iTerm2, Terminal.app, Alacritty, Windows Terminal)

### Option 1: Install with Go (recommended)

```bash
go install github.com/gowthamsolletiAX/pair-live@latest
```

This installs the `pair-live` binary to your `$GOPATH/bin`. Make sure it's in your PATH:

```bash
# Add to your ~/.zshrc or ~/.bashrc if not already there
export PATH=$PATH:$(go env GOPATH)/bin
```

### Option 2: Build from source

```bash
git clone https://github.com/gowthamsolletiAX/pair-live.git
cd pair-live
go build -o pair-live .
```

Then move the binary somewhere in your PATH:

```bash
sudo mv pair-live /usr/local/bin/
```

### Option 3: Download binary (coming soon)

Pre-built binaries for macOS and Linux will be available on the [Releases](https://github.com/gowthamsolletiAX/pair-live/releases) page.

### Verify installation

```bash
pair-live --help
```

You should see:

```
pair-live connects two developers in real-time with built-in chat,
file change notifications, and AI context sharing. Works alongside
Cursor, Claude Code, Codex, or any editor.

Usage:
  pair-live [command]

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  join        Join an existing pair programming session
  start       Start a new pair programming session
  status      Show current pair session status

Flags:
  -h, --help   help for pair-live
```

---

## Quick Start

### Step 1: Dev A starts a session

Open a terminal in your project directory:

```bash
cd your-project
pair-live start auth-feature
```

A split-pane TUI appears. You'll see a session code like `PAIR-7X3KAB`.

### Step 2: Share the code with your partner

Send the code to your partner over any channel (Slack, Discord, text, carrier pigeon).

### Step 3: Dev B joins

Your partner opens a terminal in the same project (their own clone/checkout):

```bash
cd your-project
pair-live join PAIR-7X3KAB
```

If you're both on the same repo and branch, they can skip the code:

```bash
pair-live join
```

### Step 4: Code together

Both of you work in your own editors (Cursor, Claude Code, VS Code, vim, anything). pair-live runs alongside your editor in a separate terminal.

- **Chat** appears in the left pane. Type a message and press Enter.
- **File changes** appear in the right pane as they happen.
- **Your AI tool** reads `.pair-live/pair-context.md` and knows what both of you are doing.

### Step 5: End the session

Type `/end` in the chat pane, or press `Ctrl+C`.

---

## How It Works

```
Your machine                    Supabase Realtime              Partner's machine
+------------------+            +-----------------+            +------------------+
|                  |            |                 |            |                  |
| Your Editor      |            |  WebSocket      |            | Partner's Editor |
| (Cursor, Claude  |            |  Relay          |            | (any editor)     |
|  Code, vim, etc) |            |  (cloud hosted, |            |                  |
|        |         |            |   zero setup)   |            |        |         |
|        v         |            |                 |            |        v         |
| pair-live TUI    +--websocket-+                 +--websocket-+ pair-live TUI    |
| (chat + activity)|            |                 |            | (chat + activity)|
|        |         |            +-----------------+            |        |         |
|        v         |                                           |        v         |
| .pair-live/      |                                           | .pair-live/      |
|  pair-context.md |                                           |  pair-context.md |
|        |         |                                           |        |         |
|        v         |                                           |        v         |
| AI reads context |                                           | AI reads context |
+------------------+                                           +------------------+
```

1. **You edit a file** in your editor (any editor).
2. **pair-live detects it** via filesystem watcher (fsnotify, 100ms debounce).
3. **pair-live broadcasts** the change to your partner via Supabase Realtime WebSocket.
4. **Partner's pair-live** receives it and shows it in the activity pane.
5. **pair-context.md** updates on both machines so each dev's AI tool sees everything.

No server to deploy. No accounts to create. No configuration needed.

---

## User Guide

### Starting a session

```bash
pair-live start <session-name>
```

Examples:
```bash
pair-live start auth-feature
pair-live start bug-fix-123
pair-live start sprint-review
```

The session name is just a label. It appears in the TUI and in pair-context.md.

### Joining a session

By session code:
```bash
pair-live join PAIR-7X3KAB
pair-live join 7X3KAB          # PAIR- prefix is optional
```

By auto-discovery (same repo + branch):
```bash
pair-live join
```

### Checking status (without opening the TUI)

```bash
pair-live status
```

Output:
```
Session: auth-feature (PAIR-7X3KAB)
Mode: realtime | Duration: 12m
You: 5 edits | Partner: 3 edits
Partner: devB (editing src/api.py)
```

### TUI commands

Once inside the TUI, you can type these commands in the chat input:

| Command | What it does |
|---------|-------------|
| `/help` | Show available commands |
| `/files` | List files changed this session |
| `/end` | End the session and exit |
| `Ctrl+C` | Same as /end |

Anything else you type is sent as a chat message to your partner.

### Chat tips

- Messages appear instantly (under 200ms delivery).
- Your messages are blue, partner's messages are orange.
- System messages (join, leave, session info) are gray.
- Chat history stays for the duration of the session.

---

## AI Tool Integration

pair-live writes a context file at `.pair-live/pair-context.md` in your project root. This file updates in real-time with your partner's activity, chat messages, and file changes.

Any AI coding tool that reads project files can use this to understand what both developers are doing.

### Claude Code

Add this line to your `CLAUDE.md`:

```
@.pair-live/pair-context.md
```

Now Claude sees your partner's activity in every response.

### Cursor

Add this to your `.cursorrules`:

```
@.pair-live/pair-context.md
```

### OpenAI Codex

Reference in your `AGENTS.md`:

```
See .pair-live/pair-context.md for current pair programming session context.
```

### Any other AI tool

The file is plain markdown. Any tool that reads project files will see it. You can also manually paste its contents into a chat with any AI.

### What the AI sees

```markdown
## Pair Session: auth-feature (PAIR-7X3KAB)

### Partner
**devB** -- live, editing src/api.py
**Mode:** Real-time sync active

### Recent Chat
- [10:06] gowtham: JWT with sub, email, iat fields
- [10:05] devB: on it, what token format are we using?
- [10:04] gowtham: can you handle the auth middleware?

### Recent File Changes
- [10:05] devB edited src/api.py (+23, -5)
- [10:04] gowtham edited src/auth.py (+15, -0)
- [10:03] devB edited src/models.py (+8, -0)
```

This means your AI knows:
- Who your partner is and what file they're working on
- What you've been discussing in chat
- What files have been changed recently by both of you

The AI can use this to avoid conflicts, coordinate work, and understand the full picture.

---

## Presence Status

pair-live tracks your partner's activity to show their current status:

| Status | Icon | Color | Meaning |
|--------|------|-------|---------|
| **Live** | ● | Green | Partner sent an event in the last 30 seconds |
| **Away** | ◐ | Yellow | No event for 30 seconds to 2 minutes |
| **Offline** | ○ | Gray | No event for 2+ minutes, or left the session |

Status appears in three places:
1. **Activity pane** (right side of TUI): `Partner: devB  ● live`
2. **Status bar** (bottom of TUI): `● devB src/api.py`
3. **pair-context.md** (for AI tools): `**devB** -- live, editing src/api.py`

Status updates automatically every second. When your partner edits a file, sends a chat message, or their heartbeat arrives, they go back to "live."

---

## Auto-Discovery

If both developers are working on the same git repository and branch, they can skip the session code entirely:

```bash
# Dev A
pair-live start auth-feature

# Dev B (same repo, same branch)
pair-live join
```

pair-live creates a SHA256 hash of your git remote URL + branch name. This hash is used as the channel ID on the relay. If your partner's hash matches, they auto-connect.

**Privacy:** The relay never sees your actual repo name or branch. It only sees the hash. Two developers on different forks with the same branch name will NOT auto-discover each other (the remote URL differs).

---

## Architecture

### Project structure

```
pair-live/
  main.go                       # Entry point
  cmd/
    root.go                     # CLI framework (cobra)
    start.go                    # pair-live start command
    join.go                     # pair-live join command
    status.go                   # pair-live status command
  internal/
    tui/
      app.go                    # Split-pane TUI (bubbletea)
    session/
      manager.go                # Session create/join/end, state persistence
    relay/
      client.go                 # Supabase Realtime WebSocket client
      protocol.go               # Event types and presence status
    watcher/
      watcher.go                # File system watcher with .gitignore support
    context/
      writer.go                 # pair-context.md generator
```

### Tech stack

| Component | Library | Why |
|-----------|---------|-----|
| TUI | [bubbletea](https://github.com/charmbracelet/bubbletea) | Best Go TUI framework (Charm ecosystem) |
| Styling | [lipgloss](https://github.com/charmbracelet/lipgloss) | Terminal styling from Charm |
| CLI | [cobra](https://github.com/spf13/cobra) | Standard Go CLI framework |
| WebSocket | [gorilla/websocket](https://github.com/gorilla/websocket) | Battle-tested WebSocket client |
| File watching | [fsnotify](https://github.com/fsnotify/fsnotify) | Cross-platform filesystem notifications |
| Relay | [Supabase Realtime](https://supabase.com/realtime) | Hosted WebSocket relay, zero setup |

### Event types

| Event | When | Payload |
|-------|------|---------|
| `chat` | User sends a message | from, text, timestamp |
| `file_change` | A file is saved | from, file path, lines added/removed |
| `presence` | Every 5 seconds | from, active file, status |
| `join` | User joins session | from |
| `leave` | User leaves session | from |

All events include a version field (`v: 1`) for forward compatibility.

### File watcher behavior

- Watches the project directory recursively
- Debounces at 100ms per file (rapid saves don't flood the relay)
- Respects `.gitignore` patterns
- Ignores: `.git/`, `node_modules/`, `__pycache__/`, `.pair-live/`, `.venv/`, `dist/`, `build/`

### State management

Session state is stored in `.pair-live/state.json` (atomic writes via temp file + rename). This file is gitignored by default.

---

## Configuration

pair-live works with zero configuration. The Supabase relay URL and API key are built into the binary.

### Custom relay (advanced)

If you want to use your own Supabase project instead of the default:

```go
// In your fork, edit internal/relay/client.go:
const (
    DefaultSupabaseURL = "your-project.supabase.co"
    DefaultAnonKey     = "your-anon-key"
)
```

Rebuild the binary. Environment variable support is planned for a future release.

### .gitignore

pair-live creates a `.pair-live/` directory in your project. Add it to your `.gitignore`:

```
.pair-live/
```

This directory contains:
- `state.json` -- session state (ephemeral)
- `pair-context.md` -- AI context file (ephemeral)

---

## Troubleshooting

### "Connection failed" on start/join

The WebSocket relay requires internet access. pair-live connects to Supabase Realtime at `wss://zdavxnebxnsamyojaimq.supabase.co`. If the connection fails, pair-live falls back to local mode (chat and file watching still work locally, but won't reach your partner).

Check:
- Internet connection
- Firewall/VPN not blocking WebSocket connections
- `wss://` (port 443) is allowed

### "No session code and auto-discovery unavailable"

Auto-discovery requires a git remote. If you're not in a git repo or don't have a remote configured:

```bash
git remote add origin https://github.com/your/repo.git
```

Or just use a session code instead of auto-discovery.

### Partner can't join

- Make sure you're sharing the exact code (e.g., `PAIR-7X3KAB`, case-insensitive)
- The `PAIR-` prefix is optional when joining
- Session codes expire after 24 hours of inactivity

### TUI looks garbled

- Use a terminal that supports Unicode and 256 colors
- Recommended: iTerm2, Alacritty, Windows Terminal, Kitty
- Avoid: raw SSH sessions without proper TERM settings

### File changes not showing

- pair-live watches the current directory when you run `pair-live start`
- Make sure you're editing files inside that directory
- Files matching `.gitignore` patterns are excluded
- `.pair-live/`, `.git/`, `node_modules/` are always excluded

---

## Running Tests

```bash
# Run all tests (includes live Supabase connectivity tests)
go test -v -timeout 60s ./...

# Run only unit tests (no network)
go test -v -run "TestSession|TestRelay|TestContext|TestFile" ./...
```

### Test coverage

| Test | What it covers |
|------|---------------|
| TestSessionManager | Create, edit tracking, partner events, end, persist/load |
| TestSessionCodeUniqueness | 50 codes generated, all unique |
| TestRelayProtocol | All 5 event types with correct fields |
| TestRelayClient | Connects to real Supabase Realtime |
| TestContextWriter | Writes pair-context.md with chat + activity + partner |
| TestFileWatcher | Detects file changes with 100ms debounce |
| TestFileWatcherIgnores | Ignores .git, node_modules, .pair-live |
| TestSupabaseRealtimeConnection | Full lifecycle: connect, join, broadcast, receive, leave |
| TestSupabaseTwoClients | Two clients, same channel, real message delivery |

---

## Contributing

1. Fork the repo
2. Create a feature branch: `git checkout -b my-feature`
3. Make your changes
4. Run tests: `go test -v ./...`
5. Commit: `git commit -m "Add my feature"`
6. Push: `git push origin my-feature`
7. Open a Pull Request

### What's planned

- [ ] Pre-built binaries for macOS/Linux/Windows (goreleaser)
- [ ] Homebrew tap: `brew install pair-live`
- [ ] `curl | sh` installer
- [ ] Claude Code plugin wrapper (hooks + skills)
- [ ] End-to-end encryption for chat
- [ ] `/tag` command (send context snapshot to partner)
- [ ] `/ship` command (auto-generate PR from session)
- [ ] Session summary on end
- [ ] Semantic conflict detection (AI-powered)

---

## License

MIT

---

Built by [Gowtham Kumar Solleti](https://github.com/gowthamsolletiAX)
