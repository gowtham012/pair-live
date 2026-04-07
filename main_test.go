package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gowtham012/pair-live/internal/context"
	"github.com/gowtham012/pair-live/internal/relay"
	"github.com/gowtham012/pair-live/internal/session"
	"github.com/gowtham012/pair-live/internal/watcher"
)

func TestSessionManager(t *testing.T) {
	tmp := t.TempDir()
	mgr := session.NewManager(tmp)

	if mgr.IsActive() {
		t.Fatal("should not be active initially")
	}

	state, err := mgr.CreateSession("test-auth")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	if len(state.SessionCode) != 6 {
		t.Fatalf("code length: got %d, want 6", len(state.SessionCode))
	}
	if state.SessionName != "test-auth" {
		t.Fatalf("name: got %q, want %q", state.SessionName, "test-auth")
	}
	if state.Mode != "realtime" {
		t.Fatalf("mode: got %q, want %q", state.Mode, "realtime")
	}
	if !mgr.IsActive() {
		t.Fatal("should be active after create")
	}

	// State file
	statePath := filepath.Join(tmp, ".pair-live", "state.json")
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("state file: %v", err)
	}

	// Edits
	mgr.IncrementMyEdits()
	mgr.IncrementMyEdits()
	if mgr.State().MyEdits != 2 {
		t.Fatalf("edits: got %d, want 2", mgr.State().MyEdits)
	}

	// Partner
	mgr.RecordPartnerEvent("devB", "src/api.py")
	if mgr.State().PartnerName != "devB" {
		t.Fatalf("partner: got %q", mgr.State().PartnerName)
	}
	if mgr.State().PartnerEdits != 1 {
		t.Fatalf("partner edits: got %d", mgr.State().PartnerEdits)
	}

	// End
	_, err = mgr.EndSession()
	if err != nil {
		t.Fatalf("EndSession: %v", err)
	}
	if mgr.IsActive() {
		t.Fatal("should not be active after end")
	}

	// Load
	mgr2 := session.NewManager(tmp)
	if err := mgr2.Load(); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !mgr2.State().Ended {
		t.Fatal("loaded state should be ended")
	}
}

func TestSessionCodeUniqueness(t *testing.T) {
	tmp := t.TempDir()
	codes := make(map[string]bool)
	for i := 0; i < 50; i++ {
		mgr := session.NewManager(filepath.Join(tmp, fmt.Sprintf("p%d", i)))
		state, err := mgr.CreateSession("test")
		if err != nil {
			t.Fatalf("create %d: %v", i, err)
		}
		if codes[state.SessionCode] {
			t.Fatalf("duplicate code: %s", state.SessionCode)
		}
		codes[state.SessionCode] = true
	}
}

func TestRelayProtocol(t *testing.T) {
	chat := relay.NewChatEvent("gowtham", "hello")
	if chat.Type != relay.EventChat {
		t.Fatalf("type: got %v", chat.Type)
	}
	if chat.Version != 1 {
		t.Fatalf("version: got %d", chat.Version)
	}
	if chat.From != "gowtham" || chat.Text != "hello" {
		t.Fatalf("fields: from=%q text=%q", chat.From, chat.Text)
	}

	fc := relay.NewFileChangeEvent("devB", "api.py", 23, 5)
	if fc.Type != relay.EventFileChange {
		t.Fatalf("type: got %v", fc.Type)
	}
	if fc.LinesAdded != 23 || fc.LinesRemoved != 5 {
		t.Fatalf("lines: +%d -%d", fc.LinesAdded, fc.LinesRemoved)
	}

	p := relay.NewPresenceEvent("gowtham", "auth.py", "online")
	if p.Type != relay.EventPresence || p.ActiveFile != "auth.py" {
		t.Fatalf("presence: type=%v file=%q", p.Type, p.ActiveFile)
	}

	j := relay.NewJoinEvent("devB")
	if j.Type != relay.EventJoin {
		t.Fatalf("join: got %v", j.Type)
	}

	l := relay.NewLeaveEvent("devB")
	if l.Type != relay.EventLeave {
		t.Fatalf("leave: got %v", l.Type)
	}
}

func TestRelayClient(t *testing.T) {
	rc := relay.NewClient("TEST123")
	if err := rc.Connect(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	if !rc.IsConnected() {
		t.Fatal("should be connected")
	}

	if err := rc.Send(relay.NewChatEvent("test", "hello")); err != nil {
		t.Fatalf("send: %v", err)
	}

	rc.Close()
	if rc.IsConnected() {
		t.Fatal("should be disconnected after close")
	}
}

func TestContextWriter(t *testing.T) {
	tmp := t.TempDir()
	dataDir := filepath.Join(tmp, ".pair-live")
	os.MkdirAll(dataDir, 0755)

	cw := context.NewWriter(dataDir, "auth-feature", "ABC123")

	cw.AddChat(relay.NewChatEvent("gowtham", "can you handle auth?"))
	cw.AddChat(relay.NewChatEvent("devB", "on it"))
	cw.AddActivity(relay.NewFileChangeEvent("devB", "src/api.py", 15, 0))
	cw.SetPartner("devB", "src/api.py")

	ctxPath := filepath.Join(dataDir, "pair-context.md")
	data, err := os.ReadFile(ctxPath)
	if err != nil {
		t.Fatalf("read context: %v", err)
	}

	content := string(data)
	for _, want := range []string{"auth-feature", "devB", "can you handle auth?", "src/api.py", "ABC123"} {
		if !strings.Contains(content, want) {
			t.Errorf("context missing %q", want)
		}
	}

	cw.Clear()
	data, _ = os.ReadFile(ctxPath)
	if !strings.Contains(string(data), "ended") {
		t.Error("context not cleared")
	}
}

func TestFileWatcher(t *testing.T) {
	tmp := t.TempDir()
	fw := watcher.New(tmp, "gowtham")
	if err := fw.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer fw.Stop()

	// Write a file
	testFile := filepath.Join(tmp, "test.py")
	os.WriteFile(testFile, []byte("print('hello')"), 0644)

	select {
	case change := <-fw.Changes():
		if change.File != "test.py" {
			t.Fatalf("file: got %q, want %q", change.File, "test.py")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for file change")
	}
}

func TestFileWatcherIgnores(t *testing.T) {
	tmp := t.TempDir()

	// Create ignored dirs
	os.MkdirAll(filepath.Join(tmp, ".git"), 0755)
	os.MkdirAll(filepath.Join(tmp, "node_modules"), 0755)
	os.MkdirAll(filepath.Join(tmp, ".pair-live"), 0755)

	fw := watcher.New(tmp, "gowtham")
	if err := fw.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer fw.Stop()

	// Write to ignored dirs
	os.WriteFile(filepath.Join(tmp, ".git", "test"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(tmp, "node_modules", "test.js"), []byte("x"), 0644)
	os.WriteFile(filepath.Join(tmp, ".pair-live", "state.json"), []byte("x"), 0644)

	// Write to non-ignored
	time.Sleep(200 * time.Millisecond)
	os.WriteFile(filepath.Join(tmp, "app.py"), []byte("x"), 0644)

	select {
	case change := <-fw.Changes():
		if change.File != "app.py" {
			t.Fatalf("got change for ignored file: %q", change.File)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for non-ignored file change")
	}
}
