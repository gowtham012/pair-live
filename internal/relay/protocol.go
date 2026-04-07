package relay

import "time"

type EventType string

const (
	EventChat       EventType = "chat"
	EventFileChange EventType = "file_change"
	EventPresence   EventType = "presence"
	EventTag        EventType = "tag"
	EventJoin       EventType = "join"
	EventLeave      EventType = "leave"
)

// UserStatus represents the presence state of a user.
type UserStatus string

const (
	StatusLive    UserStatus = "live"    // actively editing or chatting (event in last 30s)
	StatusAway    UserStatus = "away"    // connected but idle (no event for 30s-2min)
	StatusOffline UserStatus = "offline" // disconnected (no event for 2min+ or left)
)

const (
	LiveThreshold    = 30 * time.Second
	AwayThreshold    = 2 * time.Minute
)

type Event struct {
	Version      int       `json:"v"`
	Type         EventType `json:"type"`
	From         string    `json:"from"`
	Timestamp    time.Time `json:"ts"`
	Text         string    `json:"text,omitempty"`
	File         string    `json:"file,omitempty"`
	LinesAdded   int       `json:"lines_added,omitempty"`
	LinesRemoved int       `json:"lines_removed,omitempty"`
	ActiveFile   string    `json:"active_file,omitempty"`
	Status       string    `json:"status,omitempty"`
	Message      string    `json:"message,omitempty"`
}

func NewChatEvent(from, text string) Event {
	return Event{
		Version:   1,
		Type:      EventChat,
		From:      from,
		Text:      text,
		Timestamp: time.Now().UTC(),
	}
}

func NewFileChangeEvent(from, file string, added, removed int) Event {
	return Event{
		Version:      1,
		Type:         EventFileChange,
		From:         from,
		File:         file,
		LinesAdded:   added,
		LinesRemoved: removed,
		Timestamp:    time.Now().UTC(),
	}
}

func NewPresenceEvent(from, activeFile, status string) Event {
	return Event{
		Version:    1,
		Type:       EventPresence,
		From:       from,
		ActiveFile: activeFile,
		Status:     status,
		Timestamp:  time.Now().UTC(),
	}
}

func NewJoinEvent(from string) Event {
	return Event{
		Version:   1,
		Type:      EventJoin,
		From:      from,
		Timestamp: time.Now().UTC(),
	}
}

func NewLeaveEvent(from string) Event {
	return Event{
		Version:   1,
		Type:      EventLeave,
		From:      from,
		Timestamp: time.Now().UTC(),
	}
}
