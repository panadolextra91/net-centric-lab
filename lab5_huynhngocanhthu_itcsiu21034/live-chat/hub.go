package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
)

const (
	// MaxHistory is the number of messages kept per room for message history.
	MaxHistory = 50
)

// ============================================================================
// HUB — Central coordinator for all WebSocket clients
// ============================================================================

// Hub manages all connected clients, rooms, and message routing.
type Hub struct {
	// rooms maps room name → set of clients in that room
	rooms map[string]map[*Client]bool
	// usernames maps username → client (for direct messaging)
	usernames map[string]*Client
	// history maps room name → last MaxHistory messages
	history map[string][]Message

	// Channels for communicating with the hub goroutine
	broadcast  chan *RoomMessage    // Messages to broadcast to a specific room
	register   chan *Client         // New client connections
	unregister chan *Client        // Client disconnections
	directMsg  chan *DirectMessage  // Private messages
	systemMsg  chan *SystemMessage  // Direct-to-client system messages
	listUsers  chan *ListUsersRequest // list_users requests

	// Mutex protects rooms, usernames, history for thread-safe access
	mu sync.RWMutex
}

// ListUsersRequest encapsulates a list_users request.
type ListUsersRequest struct {
	Client *Client
	Room   string
}

// newHub creates and initializes a new Hub.
func newHub() *Hub {
	return &Hub{
		rooms:      make(map[string]map[*Client]bool),
		usernames: make(map[string]*Client),
		history:   make(map[string][]Message),
		broadcast:  make(chan *RoomMessage, 256),
		register:   make(chan *Client, 256),
		unregister: make(chan *Client, 256),
		directMsg:  make(chan *DirectMessage, 256),
		systemMsg:  make(chan *SystemMessage, 256),
		listUsers:  make(chan *ListUsersRequest, 256),
	}
}

// run is the Hub's main event loop. It must be launched as a goroutine.
func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.mu.Lock()

			// --- Validate username uniqueness ---
			if _, exists := h.usernames[client.username]; exists {
				// Username already taken — send error and close without adding
				errMsg, _ := json.Marshal(Message{
					Type:      "error",
					Content:   fmt.Sprintf("username already taken: %s", client.username),
				})
				client.send <- errMsg
				close(client.send)
				h.mu.Unlock()
				continue
			}

			// --- Create room if needed ---
			if _, ok := h.rooms[client.room]; !ok {
				h.rooms[client.room] = make(map[*Client]bool)
			}
			h.rooms[client.room][client] = true
			h.usernames[client.username] = client

			online := len(h.usernames)
			h.mu.Unlock()

			log.Printf("[CONNECT] %s joined room %q (%d online)", client.username, client.room, online)

			// --- Broadcast join notification to the room ---
			joinMsg := Message{
				Type:    "join",
				Sender:  client.username,
				Content: fmt.Sprintf("%s joined the chat", client.username),
			}
			data, _ := json.Marshal(joinMsg)
			h.broadcast <- &RoomMessage{Room: client.room, Message: data}

			// --- Send message history to new client ---
			h.sendHistory(client)

		case client := <-h.unregister:
			h.mu.Lock()

			// --- Remove from room ---
			if roomClients, ok := h.rooms[client.room]; ok {
				if _, exists := roomClients[client]; exists {
					delete(roomClients, client)
					// Clean up empty room
					if len(roomClients) == 0 {
						delete(h.rooms, client.room)
					}
				}
			}

			// --- Remove from usernames ---
			delete(h.usernames, client.username)

			online := len(h.usernames)
			room := client.room
			username := client.username
			h.mu.Unlock()

			log.Printf("[DISCONNECT] %s left room %q (%d online)", username, room, online)

			// --- Broadcast leave notification ---
			leaveMsg := Message{
				Type:    "leave",
				Sender:  username,
				Content: fmt.Sprintf("%s left the chat", username),
			}
			data, _ := json.Marshal(leaveMsg)
			h.broadcast <- &RoomMessage{Room: room, Message: data}

		case roomMsg := <-h.broadcast:
			h.mu.RLock()
			clients, ok := h.rooms[roomMsg.Room]
			if !ok {
				h.mu.RUnlock()
				break
			}
			// Snapshot so we can safely iterate while potentially deleting from map
			snapshot := make([]*Client, 0, len(clients))
			for c := range clients {
				snapshot = append(snapshot, c)
			}
			h.mu.RUnlock()

			for _, client := range snapshot {
				select {
				case client.send <- roomMsg.Message:
					// Message queued
				default:
					// Client's send buffer is full — disconnect them
					h.mu.Lock()
					delete(h.rooms[client.room], client)
					delete(h.usernames, client.username)
					close(client.send)
					h.mu.Unlock()
				}
			}

		case dm := <-h.directMsg:
			h.mu.RLock()
			recipient, exists := h.usernames[dm.Recipient]
			h.mu.RUnlock()

			if !exists {
				// Recipient not online — send error to sender
				errMsg, _ := json.Marshal(Message{
					Type:    "error",
					Content: fmt.Sprintf("user not found: %s", dm.Recipient),
				})
				dm.Sender.send <- errMsg
				continue
			}

			// Deliver to recipient
			select {
			case recipient.send <- dm.Message:
				// Delivered
			default:
				// Recipient's buffer full — send error to sender
				errMsg, _ := json.Marshal(Message{
					Type:    "error",
					Content: fmt.Sprintf("user %s cannot receive messages (buffer full)", dm.Recipient),
				})
				dm.Sender.send <- errMsg
			}

		case sysMsg := <-h.systemMsg:
			select {
			case sysMsg.Client.send <- sysMsg.Message:
			default:
				close(sysMsg.Client.send)
			}

		case req := <-h.listUsers:
			h.mu.RLock()
			var users []string
			if roomClients, ok := h.rooms[req.Room]; ok {
				for c := range roomClients {
					users = append(users, c.username)
				}
			}
			h.mu.RUnlock()

			resp := Message{
				Type:    "user_list",
				Content: strings.Join(users, ", "),
			}
			data, _ := json.Marshal(resp)
			select {
			case req.Client.send <- data:
			default:
			}
		}
	}
}

// sendHistory sends the last MaxHistory messages from the room to the client.
// Each message is re-tagged as type "history" so the client can style them distinctly.
func (h *Hub) sendHistory(client *Client) {
	h.mu.RLock()
	messages, ok := h.history[client.room]
	h.mu.RUnlock()
	if !ok || len(messages) == 0 {
		return
	}

	for _, msg := range messages {
		// Re-tag as history so the client styles it differently
		histMsg := Message{
			Type:      "history",
			Sender:    msg.Sender,
			Content:   msg.Content,
			Timestamp: msg.Timestamp,
		}
		data, err := json.Marshal(histMsg)
		if err != nil {
			continue
		}
		select {
		case client.send <- data:
		default:
			// Client's buffer is full — skip remaining history
			return
		}
	}
}

// addToHistory stores a message in the room's history, capping at MaxHistory.
func (h *Hub) addToHistory(room string, msg Message) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.history[room]; !ok {
		h.history[room] = make([]Message, 0, MaxHistory)
	}
	h.history[room] = append(h.history[room], msg)
	if len(h.history[room]) > MaxHistory {
		h.history[room] = h.history[room][len(h.history[room])-MaxHistory:]
	}
}

// listRooms returns a snapshot of all active rooms with user counts.
func (h *Hub) listRooms() []RoomInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var infos []RoomInfo
	for name, clients := range h.rooms {
		infos = append(infos, RoomInfo{Name: name, Users: len(clients)})
	}
	return infos
}

// buildRoomListContent builds a human-readable string of all rooms and user counts.
func (h *Hub) buildRoomListContent() string {
	rooms := h.listRooms()
	if len(rooms) == 0 {
		return "no active rooms"
	}
	var parts []string
	for _, r := range rooms {
		parts = append(parts, r.Name+" ("+itoa(r.Users)+" users)")
	}
	return strings.Join(parts, ", ")
}

// itoa converts a non-negative integer to its string representation.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var parts []byte
	for n > 0 {
		parts = append([]byte{byte('0' + n%10)}, parts...)
		n /= 10
	}
	return string(parts)
}

// RoomInfo describes a room's current state.
type RoomInfo struct {
	Name  string `json:"name"`
	Users int    `json:"users"`
}

// moveClientToRoom switches a client from their current room to a new room.
// If newRoom is empty, no move is performed.
func (h *Hub) moveClientToRoom(client *Client, newRoom string) {
	if newRoom == "" || newRoom == client.room {
		return
	}

	h.mu.Lock()
	oldRoom := client.room

	// Remove from old room
	if roomClients, ok := h.rooms[oldRoom]; ok {
		delete(roomClients, client)
		if len(roomClients) == 0 {
			delete(h.rooms, oldRoom)
		}
	}

	// Add to new room (create if needed)
	if _, ok := h.rooms[newRoom]; !ok {
		h.rooms[newRoom] = make(map[*Client]bool)
	}
	h.rooms[newRoom][client] = true
	client.room = newRoom
	h.mu.Unlock()

	log.Printf("[JOIN_ROOM] %s moved from %q to %q", client.username, oldRoom, newRoom)

	// Notify old room
	leaveMsg := Message{
		Type:    "leave",
		Sender:  client.username,
		Content: fmt.Sprintf("%s left the room", client.username),
	}
	data, _ := json.Marshal(leaveMsg)
	h.broadcast <- &RoomMessage{Room: oldRoom, Message: data}

	// Notify new room
	joinMsg := Message{
		Type:    "join",
		Sender:  client.username,
		Content: fmt.Sprintf("%s joined the room", client.username),
	}
	data, _ = json.Marshal(joinMsg)
	h.broadcast <- &RoomMessage{Room: newRoom, Message: data}
}

// broadcastTyping broadcasts a typing indicator to all clients in the same room.
func (h *Hub) broadcastTyping(room, username string) {
	h.mu.RLock()
	msg := Message{
		Type:    "typing",
		Sender:  username,
		Content: fmt.Sprintf("%s is typing...", username),
	}
	data, _ := json.Marshal(msg)
	clients := h.rooms[room]
	h.mu.RUnlock()

	for client := range clients {
		select {
		case client.send <- data:
		default:
		}
	}
}

// totalOnline returns the total number of connected clients.
func (h *Hub) totalOnline() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.usernames)
}

// getRoomOfClient returns the room a client is currently in.
func (h *Hub) getRoomOfClient(client *Client) string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return client.room
}

// logBroadcast logs a chat message with structured format.
func logBroadcast(username, room, content string) {
	log.Printf("[CHAT] %s@%s: %s", username, room, content)
}

// logDM logs a direct message with structured format.
func logDM(sender, recipient, content string) {
	log.Printf("[DM] %s → %s: %s", sender, recipient, content)
}

// logTimestamp returns a formatted timestamp string.
func logTimestamp() string {
	return time.Now().Format("2006/01/02 15:04:05")
}
