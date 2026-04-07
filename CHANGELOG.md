# Changelog

All notable changes to pair-live will be documented in this file.

## [0.1.0] - 2026-04-07

Initial release.

### Added

- **Split-pane TUI** with chat pane, activity pane, and status bar (bubbletea)
- **Real-time chat** between two developers via Supabase Realtime WebSocket
- **File change notifications** via fsnotify with 100ms per-file debounce
- **AI context file** (`.pair-live/pair-context.md`) updated in real-time for AI tool awareness
- **Presence status** tracking: live (green), away (yellow), offline (gray)
- **Session management**: create, join by code, auto-discovery by repo+branch, end
- **Auto-discovery**: SHA256 hash of git remote + branch for privacy-preserving session matching
- **.gitignore support**: file watcher respects .gitignore patterns
- **Cross-platform**: works alongside Cursor, Claude Code, Codex, VS Code, vim, or any editor
- **Zero setup**: Supabase Realtime relay built-in, no accounts or configuration needed
- **9 tests** including live two-client Supabase message delivery test

### AI Tool Integration

- Claude Code: `@.pair-live/pair-context.md` in CLAUDE.md
- Cursor: `@.pair-live/pair-context.md` in .cursorrules
- Codex: reference in AGENTS.md
