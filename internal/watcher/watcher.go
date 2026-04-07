package watcher

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/gowtham012/pair-live/internal/relay"
)

type FileChange struct {
	File      string
	Timestamp time.Time
}

type Watcher struct {
	projectDir string
	username   string
	changes    chan FileChange
	done       chan struct{}
	ignores    []string
}

var defaultIgnores = []string{
	".git", "node_modules", "__pycache__", ".pair-live",
	".venv", "venv", ".env", "dist", "build", ".next",
	".DS_Store", "*.pyc", "*.pyo",
}

func New(projectDir, username string) *Watcher {
	ignores := make([]string, len(defaultIgnores))
	copy(ignores, defaultIgnores)

	// Load .gitignore patterns
	gitignorePath := filepath.Join(projectDir, ".gitignore")
	if data, err := os.ReadFile(gitignorePath); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "#") {
				ignores = append(ignores, line)
			}
		}
	}

	return &Watcher{
		projectDir: projectDir,
		username:   username,
		changes:    make(chan FileChange, 50),
		done:       make(chan struct{}),
		ignores:    ignores,
	}
}

func (w *Watcher) Changes() <-chan FileChange {
	return w.changes
}

func (w *Watcher) Start() error {
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	// Walk and add directories
	err = filepath.Walk(w.projectDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil // skip errors
		}
		if info.IsDir() {
			rel, _ := filepath.Rel(w.projectDir, path)
			if w.shouldIgnore(rel) {
				return filepath.SkipDir
			}
			return fsw.Add(path)
		}
		return nil
	})
	if err != nil {
		fsw.Close()
		return err
	}

	// Debounce map: per-file, 100ms
	var mu sync.Mutex
	debounce := make(map[string]*time.Timer)

	go func() {
		defer fsw.Close()
		for {
			select {
			case event, ok := <-fsw.Events:
				if !ok {
					return
				}
				if event.Op&(fsnotify.Write|fsnotify.Create) == 0 {
					continue
				}

				rel, err := filepath.Rel(w.projectDir, event.Name)
				if err != nil || w.shouldIgnore(rel) {
					continue
				}

				mu.Lock()
				if t, ok := debounce[rel]; ok {
					t.Stop()
				}
				debounce[rel] = time.AfterFunc(100*time.Millisecond, func() {
					w.changes <- FileChange{
						File:      rel,
						Timestamp: time.Now().UTC(),
					}
					mu.Lock()
					delete(debounce, rel)
					mu.Unlock()
				})
				mu.Unlock()

			case err, ok := <-fsw.Errors:
				if !ok {
					return
				}
				log.Printf("[watcher] Error: %v", err)

			case <-w.done:
				return
			}
		}
	}()

	return nil
}

func (w *Watcher) Stop() {
	close(w.done)
}

func (w *Watcher) shouldIgnore(rel string) bool {
	parts := strings.Split(rel, string(filepath.Separator))
	for _, part := range parts {
		for _, ignore := range w.ignores {
			if matched, _ := filepath.Match(ignore, part); matched {
				return true
			}
			if part == ignore {
				return true
			}
		}
	}
	return false
}

// ToRelayEvent converts a file change to a relay event.
func ToRelayEvent(change FileChange, username string) relay.Event {
	return relay.NewFileChangeEvent(username, change.File, 0, 0)
}
