package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestSupabaseRealtimeConnection(t *testing.T) {
	supabaseURL := "zdavxnebxnsamyojaimq.supabase.co"
	anonKey := "sb_publishable__GG-X3jxoegvHJ1Xs6TX2g_-7IMLyCz"

	wsURL := url.URL{
		Scheme:   "wss",
		Host:     supabaseURL,
		Path:     "/realtime/v1/websocket",
		RawQuery: fmt.Sprintf("apikey=%s&vsn=1.0.0", anonKey),
	}

	t.Logf("Connecting to %s...", wsURL.Host)

	dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
	conn, _, err := dialer.Dial(wsURL.String(), nil)
	if err != nil {
		t.Fatalf("Connection failed: %v", err)
	}
	defer conn.Close()

	t.Log("Connected to Supabase Realtime")

	// Join a test channel
	topic := "realtime:pair-TESTCHANNEL"
	joinMsg := map[string]interface{}{
		"topic": topic,
		"event": "phx_join",
		"payload": map[string]interface{}{
			"config": map[string]interface{}{
				"broadcast": map[string]interface{}{"self": true},
			},
		},
		"ref": "1",
	}
	if err := conn.WriteJSON(joinMsg); err != nil {
		t.Fatalf("Join error: %v", err)
	}

	// Read join response
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	_, msg, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("Read join response error: %v", err)
	}

	var response map[string]interface{}
	json.Unmarshal(msg, &response)
	t.Logf("Join response: event=%v", response["event"])

	if response["event"] != "phx_reply" {
		t.Fatalf("Expected phx_reply, got %v", response["event"])
	}

	// Broadcast a message
	broadcastMsg := map[string]interface{}{
		"topic": topic,
		"event": "broadcast",
		"payload": map[string]interface{}{
			"type":    "broadcast",
			"event":   "pair-event",
			"payload": `{"v":1,"type":"chat","from":"test","text":"hello from pair-live!"}`,
		},
		"ref": "2",
	}
	if err := conn.WriteJSON(broadcastMsg); err != nil {
		t.Fatalf("Broadcast error: %v", err)
	}
	t.Log("Broadcast sent")

	// Try to read echo (with self: true)
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, msg, err = conn.ReadMessage()
	if err != nil {
		t.Logf("No echo (expected if self-broadcast disabled): %v", err)
	} else {
		json.Unmarshal(msg, &response)
		t.Logf("Received: event=%v topic=%v", response["event"], response["topic"])
	}

	// Leave cleanly
	leaveMsg := map[string]interface{}{
		"topic":   topic,
		"event":   "phx_leave",
		"payload": map[string]interface{}{},
	}
	conn.WriteJSON(leaveMsg)
	t.Log("Left channel cleanly")
}

func TestSupabaseTwoClients(t *testing.T) {
	supabaseURL := "zdavxnebxnsamyojaimq.supabase.co"
	anonKey := "sb_publishable__GG-X3jxoegvHJ1Xs6TX2g_-7IMLyCz"

	connect := func(name string) *websocket.Conn {
		wsURL := url.URL{
			Scheme:   "wss",
			Host:     supabaseURL,
			Path:     "/realtime/v1/websocket",
			RawQuery: fmt.Sprintf("apikey=%s&vsn=1.0.0", anonKey),
		}
		dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}
		conn, _, err := dialer.Dial(wsURL.String(), nil)
		if err != nil {
			t.Fatalf("%s connection failed: %v", name, err)
		}
		t.Logf("%s connected", name)
		return conn
	}

	topic := fmt.Sprintf("realtime:pair-TEST2CLIENT-%d", time.Now().UnixNano())

	joinChannel := func(conn *websocket.Conn, name string, selfEcho bool) {
		joinMsg := map[string]interface{}{
			"topic": topic,
			"event": "phx_join",
			"payload": map[string]interface{}{
				"config": map[string]interface{}{
					"broadcast": map[string]interface{}{"self": selfEcho},
				},
			},
			"ref": "1",
		}
		if err := conn.WriteJSON(joinMsg); err != nil {
			t.Fatalf("%s join error: %v", name, err)
		}

		// Read join reply
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, msg, err := conn.ReadMessage()
		if err != nil {
			t.Fatalf("%s join reply error: %v", name, err)
		}
		var resp map[string]interface{}
		json.Unmarshal(msg, &resp)
		t.Logf("%s joined: event=%v", name, resp["event"])
	}

	// Connect two clients
	devA := connect("DevA")
	defer devA.Close()
	devB := connect("DevB")
	defer devB.Close()

	// Both join the same channel
	joinChannel(devA, "DevA", false)
	joinChannel(devB, "DevB", false)

	time.Sleep(500 * time.Millisecond)

	// DevA sends a message
	broadcastMsg := map[string]interface{}{
		"topic": topic,
		"event": "broadcast",
		"payload": map[string]interface{}{
			"type":    "broadcast",
			"event":   "pair-event",
			"payload": `{"v":1,"type":"chat","from":"devA","text":"hello devB!"}`,
		},
		"ref": "2",
	}
	if err := devA.WriteJSON(broadcastMsg); err != nil {
		t.Fatalf("DevA broadcast error: %v", err)
	}
	t.Log("DevA sent: hello devB!")

	// DevB should receive it
	devB.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, msg, err := devB.ReadMessage()
	if err != nil {
		t.Fatalf("DevB receive error: %v", err)
	}

	var received map[string]interface{}
	json.Unmarshal(msg, &received)
	t.Logf("DevB received: event=%v topic=%v", received["event"], received["topic"])

	if received["event"] != "broadcast" {
		t.Fatalf("Expected broadcast event, got %v", received["event"])
	}

	// Check payload
	payload, ok := received["payload"].(map[string]interface{})
	if !ok {
		t.Fatalf("Payload is not a map: %T", received["payload"])
	}

	payloadStr, ok := payload["payload"].(string)
	if !ok {
		t.Logf("Payload.payload type: %T value: %v", payload["payload"], payload["payload"])
	} else if payloadStr != "" {
		var event map[string]interface{}
		json.Unmarshal([]byte(payloadStr), &event)
		t.Logf("DevB received event: from=%v text=%v", event["from"], event["text"])

		if event["from"] != "devA" || event["text"] != "hello devB!" {
			t.Fatalf("Wrong event content: %v", event)
		}
		t.Log("PASS: DevA -> DevB message delivery works!")
	}

	// Cleanup
	for _, conn := range []*websocket.Conn{devA, devB} {
		conn.WriteJSON(map[string]interface{}{
			"topic": topic, "event": "phx_leave", "payload": map[string]interface{}{},
		})
	}
}
