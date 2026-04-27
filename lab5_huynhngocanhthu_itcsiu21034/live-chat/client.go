package main

import (
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================================
// CONSTANTS
// ============================================================================

const (
	writeWait      = 10 * time.Second  // Max time to write a message
	pongWait       = 60 * time.Second  // Max time to wait for a pong response
	pingPeriod     = (pongWait * 9) / 10 // Send pings at this interval (54s)
	maxMessageSize = 512                // Max message size in bytes
)

// ============================================================================
// CLIENT — represents a single WebSocket connection
// ============================================================================

// Client represents a single WebSocket client connection.
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte        // Buffered channel of outbound messages
	username string             // Client's display name
	room     string             // Current room the client is in
}

// readPump reads messages from the WebSocket connection and forwards them to the Hub.
// It runs in its own goroutine for the lifetime of the connection.
func (c *Client) readPump() {
	// Ensure cleanup happens when the function exits
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	// Configure read constraints
	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))

	// Set pong handler — reset deadline when browser responds with pong
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		// Read a message from the WebSocket
		_, rawMessage, err := c.conn.ReadMessage()
		if err != nil {
			// Log unexpected close errors (ignore normal closes)
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				log.Printf("[WARN] Unexpected WebSocket close: %v", err)
			}
			break
		}

		// Parse the JSON message
		var msg Message
		if err := json.Unmarshal(rawMessage, &msg); err != nil {
			c.sendError("invalid JSON format")
			continue
		}

		// Override sender with authenticated username (prevent spoofing)
		msg.Sender = c.username

		// Route based on message type
		switch msg.Type {
		case "chat":
			// Validate chat message
			if errMsg := validateMessage(&msg); errMsg != "" {
				c.sendError(errMsg)
				continue
			}
			// Add server-side timestamp
			msg.Timestamp = time.Now().Format(time.RFC3339)

			logBroadcast(c.username, c.room, msg.Content)

			// Store in history and broadcast
			c.hub.addToHistory(c.room, msg)
			outBytes, _ := json.Marshal(msg)
			c.hub.broadcast <- &RoomMessage{Room: c.room, Message: outBytes}

		case "dm":
			// Validate DM
			if errMsg := validateMessage(&msg); errMsg != "" {
				c.sendError(errMsg)
				continue
			}
			// Prevent sending DM to yourself
			if msg.Recipient == c.username {
				c.sendError("cannot send a direct message to yourself")
				continue
			}

			msg.Timestamp = time.Now().Format(time.RFC3339)
			logDM(c.username, msg.Recipient, msg.Content)

			// Send confirmation to sender
			confirmMsg := Message{
				Type:      "dm_confirm",
				Sender:    c.username,
				Recipient: msg.Recipient,
				Content:   msg.Content,
				Timestamp: msg.Timestamp,
			}
			confirmBytes, _ := json.Marshal(confirmMsg)
			c.hub.systemMsg <- &SystemMessage{Client: c, Message: confirmBytes}

			// Send to recipient
			outBytes, _ := json.Marshal(msg)
			c.hub.directMsg <- &DirectMessage{Sender: c, Recipient: msg.Recipient, Message: outBytes}

		case "join_room":
			// Validate room name
			newRoom := strings.TrimSpace(msg.Content)
			if newRoom == "" {
				c.sendError("room name is required")
				continue
			}
			// Move the client to the new room
			c.hub.moveClientToRoom(c, newRoom)
			// Send confirmation back to the client
			confirmMsg := Message{
				Type:    "room_joined",
				Content: newRoom,
			}
			confirmBytes, _ := json.Marshal(confirmMsg)
			c.hub.systemMsg <- &SystemMessage{Client: c, Message: confirmBytes}

		case "list_rooms":
			// Build response with all active rooms and user counts
			content := c.hub.buildRoomListContent()
			resp := Message{Type: "room_list", Content: content}
			data, _ := json.Marshal(resp)
			c.hub.systemMsg <- &SystemMessage{Client: c, Message: data}

		case "list_users":
			// List all users in the current room
			c.hub.listUsers <- &ListUsersRequest{Client: c, Room: c.room}

		case "typing":
			// Broadcast typing indicator to room (don't store in history)
			c.hub.broadcastTyping(c.room, c.username)

		default:
			// Unknown type — validate and send error
			if errMsg := validateMessage(&msg); errMsg != "" {
				c.sendError(errMsg)
			} else {
				c.sendError("unknown message type: " + msg.Type)
			}
		}
	}
}

// writePump sends messages from the Hub's send channel to the WebSocket connection.
// It also sends periodic ping messages to keep the connection alive.
// Must run in its own goroutine.
func (c *Client) writePump() {
	// Ticker for periodic pings
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			// Set deadline for this write operation
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Channel was closed by the Hub — send close frame and exit
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Write the message to the WebSocket
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				log.Printf("[WARN] Write error for %s: %v", c.username, err)
				return
			}

		case <-ticker.C:
			// Send periodic ping to keep the connection alive
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[WARN] Ping failed for %s: %v", c.username, err)
				return
			}
		}
	}
}

// sendError sends an error message back to the client via their send channel.
func (c *Client) sendError(content string) {
	errMsg := Message{Type: "error", Content: content}
	data, _ := json.Marshal(errMsg)
	select {
	case c.send <- data:
	default:
	}
}
