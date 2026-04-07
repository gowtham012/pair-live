package context

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gowtham012/pair-live/internal/relay"
)

type Writer struct {
	mu            sync.Mutex
	dataDir       string
	session       string
	code          string
	partner       string
	partnerFile   string
	partnerStatus relay.UserStatus
	mode          string
	chat          []relay.Event
	activity      []relay.Event
	maxChat       int
	maxActivity   int
}

func NewWriter(dataDir, session, code string) *Writer {
	return &Writer{
		dataDir:     dataDir,
		session:     session,
		code:        code,
		mode:        "realtime",
		maxChat:     20,
		maxActivity: 10,
	}
}

func (w *Writer) AddChat(event relay.Event) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.chat = append(w.chat, event)
	if len(w.chat) > w.maxChat {
		w.chat = w.chat[len(w.chat)-w.maxChat:]
	}
	w.write()
}

func (w *Writer) AddActivity(event relay.Event) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.activity = append(w.activity, event)
	if len(w.activity) > w.maxActivity {
		w.activity = w.activity[len(w.activity)-w.maxActivity:]
	}
	if event.From != "" {
		w.partner = event.From
	}
	if event.File != "" || event.ActiveFile != "" {
		if event.File != "" {
			w.partnerFile = event.File
		} else {
			w.partnerFile = event.ActiveFile
		}
	}
	w.write()
}

func (w *Writer) SetPartner(name, file string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.partner = name
	if file != "" {
		w.partnerFile = file
	}
	w.write()
}

func (w *Writer) SetPartnerStatus(status relay.UserStatus) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.partnerStatus = status
	w.write()
}

func (w *Writer) SetMode(mode string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.mode = mode
	w.write()
}

func (w *Writer) write() {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("## Pair Session: %s (PAIR-%s)\n\n", w.session, w.code))

	// Partner
	if w.partner != "" {
		b.WriteString("### Partner\n")
		statusLabel := "live"
		switch w.partnerStatus {
		case relay.StatusAway:
			statusLabel = "away"
		case relay.StatusOffline:
			statusLabel = "offline"
		}
		modeLabel := "Real-time sync active"
		if w.mode == "fallback" {
			modeLabel = "Git fallback (15s delay)"
		}
		b.WriteString(fmt.Sprintf("**%s** -- %s, editing %s\n", w.partner, statusLabel, w.partnerFile))
		b.WriteString(fmt.Sprintf("**Mode:** %s\n\n", modeLabel))
	} else {
		b.WriteString("### Partner\n")
		b.WriteString(fmt.Sprintf("Waiting for partner... Share code: **PAIR-%s**\n\n", w.code))
	}

	// Recent chat
	if len(w.chat) > 0 {
		b.WriteString("### Recent Chat\n")
		for _, e := range w.chat {
			ts := e.Timestamp.Format("15:04")
			b.WriteString(fmt.Sprintf("- [%s] %s: %s\n", ts, e.From, e.Text))
		}
		b.WriteString("\n")
	}

	// Recent file changes
	if len(w.activity) > 0 {
		b.WriteString("### Recent File Changes\n")
		for _, e := range w.activity {
			ts := e.Timestamp.Format("15:04")
			switch e.Type {
			case relay.EventFileChange:
				b.WriteString(fmt.Sprintf("- [%s] %s edited %s", ts, e.From, e.File))
				if e.LinesAdded > 0 || e.LinesRemoved > 0 {
					b.WriteString(fmt.Sprintf(" (+%d, -%d)", e.LinesAdded, e.LinesRemoved))
				}
				b.WriteString("\n")
			case relay.EventPresence:
				// Skip presence in file changes
			default:
				b.WriteString(fmt.Sprintf("- [%s] %s: %s\n", ts, e.From, e.Text))
			}
		}
		b.WriteString("\n")
	}

	path := filepath.Join(w.dataDir, "pair-context.md")
	tmp := path + ".tmp"
	os.WriteFile(tmp, []byte(b.String()), 0644)
	os.Rename(tmp, path)
}

func (w *Writer) Clear() {
	path := filepath.Join(w.dataDir, "pair-context.md")
	now := time.Now().Format("15:04")
	os.WriteFile(path, []byte(fmt.Sprintf("pair-live: session ended at %s\n", now)), 0644)
}
