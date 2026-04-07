package relay

import (
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	DefaultSupabaseURL = "zdavxnebxnsamyojaimq.supabase.co"
	DefaultAnonKey     = "sb_publishable__GG-X3jxoegvHJ1Xs6TX2g_-7IMLyCz"
)

// Supabase Realtime message types
type realtimeMsg struct {
	Topic   string      `json:"topic"`
	Event   string      `json:"event"`
	Payload interface{} `json:"payload"`
	Ref     string      `json:"ref,omitempty"`
}

type broadcastPayload struct {
	Type    string `json:"type"`
	Event   string `json:"event"`
	Payload string `json:"payload"` // JSON-encoded Event
}

type Client struct {
	mu           sync.Mutex
	conn         *websocket.Conn
	channel      string
	connected    bool
	incoming     chan Event
	done         chan struct{}
	supabaseURL  string
	anonKey      string
	heartbeatRef int
}

func NewClient(channel string) *Client {
	return &Client{
		channel:     channel,
		incoming:    make(chan Event, 100),
		done:        make(chan struct{}),
		supabaseURL: DefaultSupabaseURL,
		anonKey:     DefaultAnonKey,
	}
}

func NewClientWithConfig(channel, supabaseURL, anonKey string) *Client {
	c := NewClient(channel)
	if supabaseURL != "" {
		c.supabaseURL = supabaseURL
	}
	if anonKey != "" {
		c.anonKey = anonKey
	}
	return c
}

func (c *Client) Incoming() <-chan Event {
	return c.incoming
}

func (c *Client) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// Connect establishes a WebSocket connection to Supabase Realtime
// and joins the broadcast channel for this session.
func (c *Client) Connect() error {
	// Build WebSocket URL
	wsURL := url.URL{
		Scheme:   "wss",
		Host:     c.supabaseURL,
		Path:     "/realtime/v1/websocket",
		RawQuery: fmt.Sprintf("apikey=%s&vsn=1.0.0", c.anonKey),
	}

	log.Printf("[relay] Connecting to %s", wsURL.String())

	dialer := websocket.Dialer{
		HandshakeTimeout: 10 * time.Second,
	}

	conn, _, err := dialer.Dial(wsURL.String(), nil)
	if err != nil {
		// Fall back to local mode if relay is unreachable
		log.Printf("[relay] Supabase connection failed: %v. Running in local mode.", err)
		c.mu.Lock()
		c.connected = true // local mode
		c.mu.Unlock()
		return nil
	}

	c.mu.Lock()
	c.conn = conn
	c.connected = true
	c.mu.Unlock()

	log.Printf("[relay] Connected to Supabase Realtime")

	// Join the channel (topic = "realtime:pair-<channel>")
	topic := fmt.Sprintf("realtime:pair-%s", c.channel)
	joinMsg := realtimeMsg{
		Topic: topic,
		Event: "phx_join",
		Payload: map[string]interface{}{
			"config": map[string]interface{}{
				"broadcast": map[string]interface{}{
					"self": false, // don't echo our own messages back
				},
			},
		},
		Ref: "1",
	}

	if err := conn.WriteJSON(joinMsg); err != nil {
		log.Printf("[relay] Failed to join channel: %v", err)
		return err
	}

	log.Printf("[relay] Joined channel %s", topic)

	// Start reading messages in background
	go c.readLoop(topic)

	// Start Supabase heartbeat (every 30s to keep connection alive)
	go c.supabaseHeartbeat()

	return nil
}

func (c *Client) readLoop(topic string) {
	defer func() {
		c.mu.Lock()
		c.connected = false
		c.mu.Unlock()
	}()

	for {
		select {
		case <-c.done:
			return
		default:
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[relay] Read error: %v", err)
			}
			return
		}

		var msg realtimeMsg
		if err := json.Unmarshal(message, &msg); err != nil {
			continue
		}

		// Handle broadcast messages on our topic
		if msg.Topic == topic && msg.Event == "broadcast" {
			c.handleBroadcast(msg.Payload)
		}
	}
}

func (c *Client) handleBroadcast(payload interface{}) {
	// The payload from Supabase broadcast looks like:
	// {"type": "broadcast", "event": "pair-event", "payload": "<json-encoded Event>"}
	data, err := json.Marshal(payload)
	if err != nil {
		return
	}

	var bp struct {
		Type    string `json:"type"`
		Event   string `json:"event"`
		Payload string `json:"payload"`
	}
	if err := json.Unmarshal(data, &bp); err != nil {
		// Try direct event unmarshal (payload might be the event itself)
		var event Event
		if err := json.Unmarshal(data, &event); err == nil && event.Type != "" {
			c.incoming <- event
			return
		}
		return
	}

	if bp.Payload != "" {
		var event Event
		if err := json.Unmarshal([]byte(bp.Payload), &event); err == nil {
			c.incoming <- event
		}
	}
}

func (c *Client) supabaseHeartbeat() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.mu.Lock()
			if c.conn == nil {
				c.mu.Unlock()
				return
			}
			c.heartbeatRef++
			ref := fmt.Sprintf("hb-%d", c.heartbeatRef)
			msg := realtimeMsg{
				Topic:   "phoenix",
				Event:   "heartbeat",
				Payload: map[string]interface{}{},
				Ref:     ref,
			}
			err := c.conn.WriteJSON(msg)
			c.mu.Unlock()

			if err != nil {
				log.Printf("[relay] Supabase heartbeat failed: %v", err)
				return
			}
		case <-c.done:
			return
		}
	}
}

func (c *Client) Send(event Event) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return fmt.Errorf("not connected")
	}

	eventData, _ := json.Marshal(event)

	// If we have a real WebSocket connection, broadcast via Supabase
	if c.conn != nil {
		topic := fmt.Sprintf("realtime:pair-%s", c.channel)
		msg := realtimeMsg{
			Topic: topic,
			Event: "broadcast",
			Payload: map[string]interface{}{
				"type":    "broadcast",
				"event":   "pair-event",
				"payload": string(eventData),
			},
		}
		return c.conn.WriteJSON(msg)
	}

	// Local mode fallback
	log.Printf("[relay] Send (local): %s", string(eventData))
	return nil
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.connected = false

	select {
	case <-c.done:
		// already closed
	default:
		close(c.done)
	}

	if c.conn != nil {
		// Leave channel gracefully
		topic := fmt.Sprintf("realtime:pair-%s", c.channel)
		leaveMsg := realtimeMsg{
			Topic:   topic,
			Event:   "phx_leave",
			Payload: map[string]interface{}{},
		}
		c.conn.WriteJSON(leaveMsg)
		c.conn.Close()
		c.conn = nil
	}
}

// StartHeartbeat sends pair-live presence events at regular intervals.
func (c *Client) StartHeartbeat(username, activeFile string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			event := NewPresenceEvent(username, activeFile, "online")
			if err := c.Send(event); err != nil {
				log.Printf("[relay] Presence heartbeat failed: %v", err)
			}
		case <-c.done:
			return
		}
	}
}
