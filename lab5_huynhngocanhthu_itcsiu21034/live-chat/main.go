package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================================
// VALIDATION
// ============================================================================

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)

// allowedMessageTypes defines the set of valid message types.
var allowedMessageTypes = map[string]bool{
	"chat":       true,
	"dm":         true,
	"join_room":  true,
	"list_rooms": true,
	"list_users": true,
	"typing":     true,
}

// validateUsername checks that the username is non-empty and matches the pattern.
func validateUsername(username string) string {
	if username == "" {
		return "username is required"
	}
	if !usernameRegex.MatchString(username) {
		return "username must be 3-20 alphanumeric characters (underscores allowed)"
	}
	return ""
}

// validateMessage checks that the message has valid type and content.
func validateMessage(msg *Message) string {
	if msg.Type == "" {
		return "message type is required"
	}
	if !allowedMessageTypes[msg.Type] {
		return fmt.Sprintf("unknown message type: %s", msg.Type)
	}
	if msg.Content == "" {
		return "content is required"
	}
	if len(msg.Content) > 500 {
		return "content must be 500 characters or fewer"
	}
	if msg.Type == "dm" && msg.Recipient == "" {
		return "recipient is required for direct messages"
	}
	return ""
}

// ============================================================================
// MESSAGE TYPES
// ============================================================================

// Message defines the JSON structure for all WebSocket communication.
type Message struct {
	Type      string `json:"type"`
	Sender    string `json:"sender"`
	Content   string `json:"content"`
	Recipient string `json:"recipient,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

// RoomMessage wraps a broadcast message with its target room.
type RoomMessage struct {
	Room    string
	Message []byte
}

// DirectMessage carries a private message from one user to another.
type DirectMessage struct {
	Sender    *Client
	Recipient string
	Message   []byte
}

// SystemMessage sends a message directly to a specific client's send channel.
type SystemMessage struct {
	Client  *Client
	Message []byte
}

// ============================================================================
// UPGRADER
// ============================================================================

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// ============================================================================
// HTTP HANDLERS
// ============================================================================

// handleWebSocket upgrades an HTTP connection to WebSocket and registers the client.
func handleWebSocket(w http.ResponseWriter, r *http.Request) {
	// Get username and room from query parameters
	username := r.URL.Query().Get("username")
	room := r.URL.Query().Get("room")

	// Validate username
	if errMsg := validateUsername(username); errMsg != "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(Message{Type: "error", Content: errMsg})
		return
	}

	// Default room
	if room == "" {
		room = "general"
	}

	// Upgrade HTTP to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[ERROR] WebSocket upgrade failed: %v", err)
		return
	}

	// Create client and register with hub
	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		username: username,
		room:     room,
	}

	// CRITICAL: Start writePump FIRST so the Hub can send messages to this client
	// without blocking. Then register with hub — the Hub may immediately send
	// join/history messages to this client, and writePump must be ready to receive them.
	go client.writePump()
	go client.readPump()

	// Register with hub (hub handles room creation, duplicate check, etc.)
	select {
	case hub.register <- client:
		// Successfully registered
	default:
		// Hub channel is full, reject connection
		errMsg, _ := json.Marshal(Message{Type: "error", Content: "server busy, please try again"})
		conn.WriteMessage(websocket.TextMessage, errMsg)
		conn.Close()
		return
	}
}

// loggingMiddleware logs HTTP requests with timestamp and details.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[HTTP] %s %s %v", r.Method, r.URL.Path, time.Since(start))
	})
}

func main() {
	// Create and start the hub
	hub = newHub()
	go hub.run()

	// Set up routes
	http.HandleFunc("/ws", handleWebSocket)
	http.Handle("/", http.FileServer(http.Dir("static")))

	addr := ":8080"
	log.Printf("Live Chat server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, loggingMiddleware(http.DefaultServeMux)))
}

// hub is the global hub instance created in main().
var hub *Hub
