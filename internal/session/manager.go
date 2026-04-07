package session

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	codeChars  = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLength = 6
)

type State struct {
	SessionID    string    `json:"session_id"`
	SessionCode  string    `json:"session_code"`
	SessionName  string    `json:"session_name"`
	StartedAt    time.Time `json:"started_at"`
	Host         string    `json:"host"`
	PartnerName  string    `json:"partner_name,omitempty"`
	PartnerFile  string    `json:"partner_active_file,omitempty"`
	PartnerEdits int       `json:"partner_edits_count"`
	MyEdits      int       `json:"my_edits_count"`
	Mode         string    `json:"mode"`
	Ended        bool      `json:"ended"`
	DiscoveryHash string  `json:"discovery_hash,omitempty"`
}

type Manager struct {
	mu       sync.RWMutex
	state    *State
	dataDir  string
	username string
}

func NewManager(projectDir string) *Manager {
	dataDir := filepath.Join(projectDir, ".pair-live")
	return &Manager{
		dataDir:  dataDir,
		username: getUsername(),
	}
}

func (m *Manager) DataDir() string {
	return m.dataDir
}

func (m *Manager) Username() string {
	return m.username
}

func (m *Manager) State() *State {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.state == nil {
		return nil
	}
	s := *m.state
	return &s
}

func (m *Manager) CreateSession(name string) (*State, error) {
	if err := os.MkdirAll(m.dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	code := generateCode()
	discovery := discoveryHash()

	m.mu.Lock()
	m.state = &State{
		SessionID:     "PAIR-" + code,
		SessionCode:   code,
		SessionName:   name,
		StartedAt:     time.Now().UTC(),
		Host:          m.username,
		Mode:          "realtime",
		DiscoveryHash: discovery,
	}
	m.mu.Unlock()

	if err := m.save(); err != nil {
		return nil, err
	}

	return m.State(), nil
}

func (m *Manager) JoinSession(code string) (*State, error) {
	if err := os.MkdirAll(m.dataDir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}

	discovery := discoveryHash()
	cleanCode := strings.TrimPrefix(strings.ToUpper(strings.TrimSpace(code)), "PAIR-")

	if cleanCode == "" && discovery == "" {
		return nil, fmt.Errorf("no session code and auto-discovery unavailable (no git remote)")
	}

	sessionID := "PAIR-" + cleanCode
	if cleanCode == "" {
		sessionID = "AUTO-" + discovery[:8]
		cleanCode = discovery[:6]
	}

	m.mu.Lock()
	m.state = &State{
		SessionID:     sessionID,
		SessionCode:   cleanCode,
		SessionName:   "joined-session",
		StartedAt:     time.Now().UTC(),
		Mode:          "realtime",
		DiscoveryHash: discovery,
	}
	m.mu.Unlock()

	if err := m.save(); err != nil {
		return nil, err
	}

	return m.State(), nil
}

func (m *Manager) EndSession() (*State, error) {
	m.mu.Lock()
	if m.state == nil {
		m.mu.Unlock()
		return nil, fmt.Errorf("no active session")
	}
	m.state.Ended = true
	m.mu.Unlock()

	if err := m.save(); err != nil {
		return nil, err
	}

	return m.State(), nil
}

func (m *Manager) IsActive() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.state != nil && !m.state.Ended
}

func (m *Manager) IncrementMyEdits() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != nil {
		m.state.MyEdits++
	}
}

func (m *Manager) RecordPartnerEvent(from string, file string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != nil {
		m.state.PartnerName = from
		if file != "" {
			m.state.PartnerFile = file
		}
		m.state.PartnerEdits++
	}
}

func (m *Manager) SetPartnerPresence(name string, file string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.state != nil {
		m.state.PartnerName = name
		if file != "" {
			m.state.PartnerFile = file
		}
	}
}

func (m *Manager) Duration() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.state == nil {
		return 0
	}
	return time.Since(m.state.StartedAt)
}

func (m *Manager) Load() error {
	path := filepath.Join(m.dataDir, "state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	m.mu.Lock()
	m.state = &s
	m.mu.Unlock()
	return nil
}

func (m *Manager) save() error {
	m.mu.RLock()
	data, err := json.MarshalIndent(m.state, "", "  ")
	m.mu.RUnlock()
	if err != nil {
		return err
	}

	path := filepath.Join(m.dataDir, "state.json")
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func generateCode() string {
	result := make([]byte, codeLength)
	for i := range result {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeChars))))
		result[i] = codeChars[n.Int64()]
	}
	return string(result)
}

func getUsername() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	if u := os.Getenv("USERNAME"); u != "" {
		return u
	}
	return "unknown"
}

func discoveryHash() string {
	remote := gitRemote()
	branch := gitBranch()
	if remote == "" || branch == "" {
		return ""
	}
	h := sha256.Sum256([]byte(remote + ":" + branch))
	return fmt.Sprintf("%x", h[:8])
}

func gitRemote() string {
	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func gitBranch() string {
	out, err := exec.Command("git", "branch", "--show-current").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
