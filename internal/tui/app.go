package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gowtham012/pair-live/internal/relay"
)

// Styles
var (
	borderStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("62"))

	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86"))

	chatMsgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	myMsgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("117"))

	partnerMsgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("215"))

	activityStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("244"))

	statusBarStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("236")).
			Foreground(lipgloss.Color("252")).
			Padding(0, 1)

	alertStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	statusLiveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("46")).
			Bold(true)

	statusAwayStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("226")).
			Bold(true)

	statusOfflineStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("240"))
)

type ChatMessage struct {
	From      string
	Text      string
	Timestamp time.Time
	IsSystem  bool
}

type ActivityItem struct {
	From      string
	Text      string
	Timestamp time.Time
}

type Model struct {
	width       int
	height      int
	input       textinput.Model
	chatMsgs    []ChatMessage
	activities  []ActivityItem
	sessionName string
	sessionCode string
	username    string
	partner     string
	partnerFile string
	partnerStatus relay.UserStatus
	partnerLastSeen time.Time
	mode        string
	myEdits     int
	partnerEdits int
	startTime   time.Time
	connected   bool

	// Channels for external events
	sendCh    chan<- string
	eventCh   <-chan relay.Event
}

type tickMsg time.Time
type relayEventMsg relay.Event

func NewModel(sessionName, sessionCode, username string, sendCh chan<- string, eventCh <-chan relay.Event) Model {
	ti := textinput.New()
	ti.Placeholder = "type a message..."
	ti.Focus()
	ti.CharLimit = 500
	ti.Width = 60

	return Model{
		input:       ti,
		sessionName: sessionName,
		sessionCode: sessionCode,
		username:    username,
		mode:        "realtime",
		startTime:   time.Now(),
		connected:   true,
		sendCh:      sendCh,
		eventCh:     eventCh,
		chatMsgs: []ChatMessage{
			{
				Text:      fmt.Sprintf("Session started: %s (PAIR-%s)", sessionName, sessionCode),
				Timestamp: time.Now(),
				IsSystem:  true,
			},
		},
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textinput.Blink,
		tickCmd(),
		m.listenForEvents(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) listenForEvents() tea.Cmd {
	return func() tea.Msg {
		if m.eventCh == nil {
			time.Sleep(time.Second)
			return nil
		}
		event, ok := <-m.eventCh
		if !ok {
			return nil
		}
		return relayEventMsg(event)
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.input.Width = msg.Width/2 - 4
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "enter":
			text := strings.TrimSpace(m.input.Value())
			if text == "" {
				return m, nil
			}
			m.input.Reset()

			if text == "/end" {
				m.chatMsgs = append(m.chatMsgs, ChatMessage{
					Text: "Session ended.", IsSystem: true, Timestamp: time.Now(),
				})
				return m, tea.Quit
			}

			if text == "/files" {
				fileList := "Changed files this session: (use git status)"
				m.chatMsgs = append(m.chatMsgs, ChatMessage{
					Text: fileList, IsSystem: true, Timestamp: time.Now(),
				})
				return m, nil
			}

			if text == "/help" {
				m.chatMsgs = append(m.chatMsgs, ChatMessage{
					Text: "Commands: /end (leave), /files (changed files), /help",
					IsSystem: true, Timestamp: time.Now(),
				})
				return m, nil
			}

			// Regular chat message
			m.chatMsgs = append(m.chatMsgs, ChatMessage{
				From: m.username, Text: text, Timestamp: time.Now(),
			})

			// Send to relay
			if m.sendCh != nil {
				m.sendCh <- text
			}

			return m, nil
		}

	case tickMsg:
		// Recalculate partner status based on last seen time
		if m.partner != "" && !m.partnerLastSeen.IsZero() {
			since := time.Since(m.partnerLastSeen)
			if since < relay.LiveThreshold {
				m.partnerStatus = relay.StatusLive
			} else if since < relay.AwayThreshold {
				m.partnerStatus = relay.StatusAway
			} else {
				m.partnerStatus = relay.StatusOffline
			}
		}
		return m, tickCmd()

	case relayEventMsg:
		event := relay.Event(msg)

		// Update partner last seen on any partner event
		if event.From != "" && event.From != m.username {
			m.partnerLastSeen = time.Now()
			m.partnerStatus = relay.StatusLive
		}

		switch event.Type {
		case relay.EventChat:
			if event.From != m.username {
				m.chatMsgs = append(m.chatMsgs, ChatMessage{
					From: event.From, Text: event.Text, Timestamp: event.Timestamp,
				})
			}
		case relay.EventFileChange:
			m.activities = append(m.activities, ActivityItem{
				From: event.From, Timestamp: event.Timestamp,
				Text: fmt.Sprintf("edited %s", event.File),
			})
			if event.From != m.username {
				m.partnerEdits++
				m.partner = event.From
				m.partnerFile = event.File
			}
		case relay.EventPresence:
			if event.From != m.username {
				m.partner = event.From
				m.partnerFile = event.ActiveFile
			}
		case relay.EventJoin:
			m.partner = event.From
			m.partnerStatus = relay.StatusLive
			m.partnerLastSeen = time.Now()
			m.chatMsgs = append(m.chatMsgs, ChatMessage{
				Text: fmt.Sprintf("%s joined the session!", event.From),
				IsSystem: true, Timestamp: event.Timestamp,
			})
		case relay.EventLeave:
			m.partnerStatus = relay.StatusOffline
			m.chatMsgs = append(m.chatMsgs, ChatMessage{
				Text: fmt.Sprintf("%s left the session.", event.From),
				IsSystem: true, Timestamp: event.Timestamp,
			})
		}

		// Keep bounded
		if len(m.chatMsgs) > 100 {
			m.chatMsgs = m.chatMsgs[len(m.chatMsgs)-100:]
		}
		if len(m.activities) > 50 {
			m.activities = m.activities[len(m.activities)-50:]
		}

		return m, m.listenForEvents()
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	chatWidth := m.width/2 - 2
	activityWidth := m.width - chatWidth - 4
	contentHeight := m.height - 4 // status bar + input + borders

	// Chat pane
	chatContent := m.renderChat(chatWidth, contentHeight-2)
	chatPane := borderStyle.Width(chatWidth).Height(contentHeight).Render(
		titleStyle.Render(" CHAT") + "\n" + chatContent,
	)

	// Activity pane
	activityContent := m.renderActivity(activityWidth, contentHeight-2)
	activityPane := borderStyle.Width(activityWidth).Height(contentHeight).Render(
		titleStyle.Render(" ACTIVITY") + "\n" + activityContent,
	)

	// Main content
	content := lipgloss.JoinHorizontal(lipgloss.Top, chatPane, activityPane)

	// Input bar
	inputBar := m.input.View()

	// Status bar
	duration := time.Since(m.startTime)
	mins := int(duration.Minutes())
	var partnerLabel string
	if m.partner != "" {
		statusIcon := "●"
		switch m.partnerStatus {
		case relay.StatusAway:
			statusIcon = "◐"
		case relay.StatusOffline:
			statusIcon = "○"
		}
		partnerLabel = fmt.Sprintf("%s %s %s", statusIcon, m.partner, m.partnerFile)
	} else {
		partnerLabel = "waiting..."
	}
	statusText := fmt.Sprintf(" PAIR-%s | %s | you: %d edits | partner: %d edits | %dm",
		m.sessionCode, partnerLabel, m.myEdits, m.partnerEdits, mins)
	statusBar := statusBarStyle.Width(m.width).Render(statusText)

	return content + "\n" + inputBar + "\n" + statusBar
}

func (m Model) renderChat(width, height int) string {
	var lines []string

	// Show last N messages that fit
	start := 0
	if len(m.chatMsgs) > height {
		start = len(m.chatMsgs) - height
	}

	for _, msg := range m.chatMsgs[start:] {
		ts := msg.Timestamp.Format("15:04")
		if msg.IsSystem {
			lines = append(lines, activityStyle.Render(fmt.Sprintf("  [%s] %s", ts, msg.Text)))
		} else if msg.From == m.username {
			lines = append(lines, myMsgStyle.Render(fmt.Sprintf("  [%s] %s: %s", ts, msg.From, msg.Text)))
		} else {
			lines = append(lines, partnerMsgStyle.Render(fmt.Sprintf("  [%s] %s: %s", ts, msg.From, msg.Text)))
		}
	}

	return strings.Join(lines, "\n")
}

func (m Model) renderActivity(width, height int) string {
	var lines []string

	// Partner info with status indicator
	if m.partner != "" {
		var statusStr string
		switch m.partnerStatus {
		case relay.StatusLive:
			statusStr = statusLiveStyle.Render("● live")
		case relay.StatusAway:
			statusStr = statusAwayStyle.Render("● away")
		case relay.StatusOffline:
			statusStr = statusOfflineStyle.Render("○ offline")
		default:
			statusStr = statusLiveStyle.Render("● live")
		}
		lines = append(lines, fmt.Sprintf("  Partner: %s  %s", m.partner, statusStr))
		lines = append(lines, fmt.Sprintf("  Editing: %s", m.partnerFile))
		lines = append(lines, "")
		lines = append(lines, "  File Changes:")
	} else {
		lines = append(lines, "  Waiting for partner...")
		lines = append(lines, fmt.Sprintf("  Share code: PAIR-%s", m.sessionCode))
		lines = append(lines, "")
	}

	// Show last N activities
	start := 0
	remaining := height - len(lines)
	if len(m.activities) > remaining {
		start = len(m.activities) - remaining
	}

	for _, a := range m.activities[start:] {
		ts := a.Timestamp.Format("15:04")
		lines = append(lines, activityStyle.Render(fmt.Sprintf("  [%s] %s %s", ts, a.From, a.Text)))
	}

	return strings.Join(lines, "\n")
}
