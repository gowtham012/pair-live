# Contributing to pair-live

Thanks for wanting to help! pair-live is open source and welcomes contributions.

## Getting Started

1. **Fork** the repo on GitHub
2. **Clone** your fork:
   ```bash
   git clone https://github.com/YOUR-USERNAME/pair-live.git
   cd pair-live
   ```
3. **Install Go 1.21+** if you don't have it:
   ```bash
   brew install go   # macOS
   ```
4. **Build and test:**
   ```bash
   make build
   make test
   ```

## Development Workflow

1. Create a branch from `main`:
   ```bash
   git checkout -b my-feature
   ```
2. Make your changes
3. Run tests:
   ```bash
   make test
   ```
4. Run linter:
   ```bash
   make lint
   ```
5. Commit with a clear message:
   ```bash
   git commit -m "Add: description of what you added"
   ```
6. Push and open a PR:
   ```bash
   git push origin my-feature
   ```

## Project Structure

```
pair-live/
  main.go                    # Entry point
  cmd/                       # CLI commands (cobra)
    root.go                  # Base command
    start.go                 # pair-live start
    join.go                  # pair-live join
    status.go                # pair-live status
  internal/
    tui/app.go               # Split-pane terminal UI (bubbletea)
    session/manager.go       # Session state management
    relay/
      client.go              # Supabase Realtime WebSocket client
      protocol.go            # Event types and presence
    watcher/watcher.go       # File system watcher
    context/writer.go        # pair-context.md generator
```

## What to Work On

Check the [Issues](https://github.com/gowtham012/pair-live/issues) page. Good first issues are labeled `good first issue`.

### Planned features (help wanted)

- **Pre-built binaries** via goreleaser (cross-compile for macOS/Linux/Windows)
- **End-to-end encryption** for chat messages
- **`/tag` command** to send context snapshots to partner
- **`/ship` command** to auto-generate PR from session
- **Session summary** on end
- **Semantic conflict detection** (AI-powered file change analysis)
- **Claude Code plugin wrapper** (hooks + skills wrapping the Go binary)

## Code Style

- Go standard formatting (`gofmt`)
- Keep functions short and focused
- Error messages should be user-friendly, not stack traces
- Tests for every new feature
- No external dependencies without a good reason

## Commit Messages

Use clear, descriptive commit messages:

```
Add: new feature description
Fix: what was broken and how it's fixed
Update: what changed and why
Remove: what was removed and why
```

## Tests

Every PR should include tests. Run the full suite:

```bash
# All tests (includes live Supabase connectivity tests, needs internet)
make test

# Unit tests only (no network)
go test -v -run "TestSession|TestRelay|TestContext|TestFile" ./...
```

## Questions?

Open an issue or start a discussion. No question is too small.
