---
title: "WebSocket Lab 5 Report — Live Chat Application"
tags: [websocket, golang, real-time]
---

# Net-Centric Programming Lab 05 Report — WebSocket Real-Time Chat

- **Student 1:** Huỳnh Ngọc Anh Thư — ITCSIU21034
- **Student 2:** Nguyễn Lập Thuận — ITCSIU22279
- **Date:** 2026-04-06

**Content**
[toc]

---

## Project Overview

In this lab, we built a **real-time chat application** where users can join chat rooms, send messages to everyone in the same room, send private messages to specific users, and see who is currently online — all happening instantly, without refreshing the page. The application uses **WebSockets**, a technology that keeps a permanent connection open between the browser and the server, so messages can flow in both directions at any time.

Think of it like WhatsApp Web or Discord: you type a message and everyone in the room sees it immediately. Traditional websites use HTTP requests (you click a button, the browser sends a request, the server responds). WebSockets skip this back-and-forth — once connected, the server can push messages to you at any moment.

### What the Application Does

| Feature | Description |
|---|---|
| **Join a room** | Users pick a username and a room name when connecting |
| **Public chat** | Messages sent in a room are received by everyone in that room |
| **Private messages** | Users can send direct messages to a specific person |
| **Room switching** | Users can move from one room to another |
| **See who is online** | List all users in the current room or all active rooms |
| **Message history** | New users see the last 50 messages from the room they joined |
| **Typing indicator** | Shows when someone is typing |
| **Auto-reconnect** | If the connection drops, the browser automatically tries to reconnect |
| **Graceful disconnect** | Clean exit when a user closes the tab or quits |

### Project Structure

```
live-chat/
├── go.mod                   ← Project dependencies
├── main.go                  ← HTTP server, validation, WebSocket upgrade
├── hub.go                   ← Central coordinator (the "brain")
├── client.go                ← Individual client handlers
├── static/
│   └── index.html           ← Browser-based chat client
├── go-client/
│   └── main.go              ← Terminal-based chat client
├── Dockerfile               ← Docker build for the server
├── Dockerfile.client         ← Docker build for the terminal client
└── docker-compose.yml        ← Run everything with Docker
```

---

## Task 1: WebSocket Echo Server with JSON Messages (15 points)

### What Is a WebSocket?

A WebSocket starts as a normal HTTP request — the browser asks to connect. The server says "yes, let's switch to a different kind of connection," and from that point on, both sides can send messages freely without repeatedly asking permission. This is called the **upgrade handshake**.

### The `Upgrader` — Turning HTTP into WebSocket

When a browser requests `ws://localhost:8080/ws`, the server uses an `Upgrader` to transform the ordinary HTTP connection into a WebSocket connection. Without this step, the server would treat it like a normal web page request and respond with HTML — not real-time messages.

```go=
var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,   // How much memory to reserve for reading
    WriteBufferSize: 1024,   // How much memory to reserve for writing
    CheckOrigin: func(r *http.Request) bool {
        return true           // Allow connections from any website (for development)
    },
}
```

### The Message Format — JSON

Unlike WhatsApp which uses its own binary protocol, our chat uses **JSON** (JavaScript Object Notation), which is plain text that humans can read. Every message has a consistent shape:

```go=
type Message struct {
    Type      string `json:"type"`       // What kind of message: "chat", "error", etc.
    Sender    string `json:"sender"`     // Who sent it
    Content   string `json:"content"`    // The actual text
    Recipient string `json:"recipient,omitempty"` // For private messages only
    Timestamp string `json:"timestamp,omitempty"` // When the server received it
}
```

The `json:"fieldname"` part tells Go how to name each field when converting to/from JSON text. `omitempty` means "don't include this field if it's empty."

For example, a chat message looks like this in JSON:
```json
{"type":"chat","sender":"Alice","content":"Hello everyone!"}
```

### The Read Loop — Keeping the Connection Alive

Once upgraded, the server enters a **read loop**: it waits for the browser to send something, processes it, and responds. If the loop ever stops, the connection closes and the user is disconnected.

```go=
for {
    // Wait for a message from the client
    _, rawMessage, err := conn.ReadMessage()
    if err != nil {
        break  // Connection closed or broken — exit the loop
    }

    // Convert JSON text into a Go Message struct
    var msg Message
    if err := json.Unmarshal(rawMessage, &msg); err != nil {
        // Client sent something that isn't valid JSON — send error back
        sendError(conn, "invalid JSON format")
        continue  // Keep the connection open
    }

    // Validate: type and content must not be empty
    if msg.Type == "" || msg.Content == "" {
        sendError(conn, "missing required fields")
        continue
    }

    // Add a server timestamp to the message
    msg.Timestamp = time.Now().Format(time.RFC3339)

    // Send it back to the client
    response, _ := json.Marshal(msg)
    conn.WriteMessage(websocket.TextMessage, response)
}
```

### Why We Validate

WebSocket has no built-in rules — anyone can send anything. Without validation, a malicious user could send empty messages, extremely long messages (to crash the server), or unrecognized message types. Our server checks:

- **Type must be one of the known values** — if a client sends `"type":"dance_party"`, we reject it
- **Content must not be empty** — prevents blank spam
- **Content must be 500 characters or fewer** — prevents memory abuse
- **Username must be 3–20 characters, letters/numbers/underscores only** — prevents confusion and spoofing

### Source Code

### `main.go` — Full Server

```go=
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
    username := r.URL.Query().Get("username")
    room := r.URL.Query().Get("room")

    if errMsg := validateUsername(username); errMsg != "" {
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(Message{Type: "error", Content: errMsg})
        return
    }

    if room == "" {
        room = "general"
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("[ERROR] WebSocket upgrade failed: %v", err)
        return
    }

    client := &Client{
        hub:      hub,
        conn:     conn,
        send:     make(chan []byte, 256),
        username: username,
        room:     room,
    }

    // IMPORTANT: Start writePump FIRST so Hub can send messages to this client
    // without blocking. Then register with hub — the Hub may immediately send
    // join/history messages to this client, and writePump must be ready.
    go client.writePump()
    go client.readPump()

    select {
    case hub.register <- client:
    default:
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
    hub = newHub()
    go hub.run()

    http.HandleFunc("/ws", handleWebSocket)
    http.Handle("/", http.FileServer(http.Dir("static")))

    addr := ":8080"
    log.Printf("Live Chat server starting on %s", addr)
    log.Fatal(http.ListenAndServe(addr, loggingMiddleware(http.DefaultServeMux)))
}

// hub is the global hub instance created in main().
var hub *Hub
```

### How to Run (Task 1)

```bash
go run .
# Open http://localhost:8080 in browser
# Type a message → server adds timestamp and sends it back
```

### Output

```
# Server log:
client connected: 192.168.1.1:54321
received: {"type":"chat","sender":"Alice","content":"Hello"}
received: {"type":"chat","sender":"Alice","content":"Hello everyone!"}

# Browser receives:
{"type":"chat","sender":"Alice","content":"Hello","timestamp":"2026-04-06T18:00:00+07:00"}
{"type":"chat","sender":"Alice","content":"Hello everyone!","timestamp":"2026-04-06T18:00:05+07:00"}
```

---

## Task 2: Hub Pattern — Broadcast Chat (20 points)

### The Problem with Echo

In Task 1, the server only talked to one client at a time. Real chat applications need to send a message from one person to **everyone** in the room. We need a central dispatcher — the **Hub**.

### What Is the Hub?

The Hub is a **single goroutine** (a lightweight thread of execution) that acts as the brain of the server. It keeps track of:
- **All connected clients** (who is online)
- **Incoming messages** (what people are saying)
- **Client registration/removal** (who joins or leaves)

Because the Hub runs in only one goroutine, it can safely manage shared data (the list of clients) without needing locks. This is a famous Go programming pattern called **"don't communicate by sharing memory; share memory by communicating"** — instead of using locks to protect data, we use **channels**, which are Go's built-in thread-safe pipes.

### The Hub's Anatomy

```go=
type Hub struct {
    // rooms maps room name → set of clients in that room
    rooms map[string]map[*Client]bool
    // usernames maps username → client (for direct messaging)
    usernames map[string]*Client
    // history maps room name → last 50 messages
    history map[string][]Message

    // Channels for communicating with the hub goroutine
    broadcast  chan *RoomMessage    // "send this to everyone in room X"
    register   chan *Client         // "a new client wants to join"
    unregister chan *Client        // "a client disconnected"
    directMsg  chan *DirectMessage  // "private message for user Y"
    systemMsg  chan *SystemMessage  // "send this to one specific client"
    listUsers  chan *ListUsersRequest

    mu sync.RWMutex  // Protects rooms, usernames, history
}
```

### The Event Loop — One Thing at a Time

The Hub runs this loop forever:

```go=
func (h *Hub) run() {
    for {
        select {
        case client := <-h.register:
            // A new client wants to connect
            h.mu.Lock()
            // Add to the rooms map and usernames map
            h.rooms[client.room][client] = true
            h.usernames[client.username] = client
            h.mu.Unlock()
            log.Printf("[CONNECT] %s joined", client.username)
            // Tell everyone in the room
            h.broadcast <- &RoomMessage{Room: client.room, Message: joinData}

        case client := <-h.unregister:
            // A client left
            h.mu.Lock()
            delete(h.rooms[client.room], client)
            delete(h.usernames, client.username)
            h.mu.Unlock()
            log.Printf("[DISCONNECT] %s left", client.username)
            // Tell everyone in the room
            h.broadcast <- &RoomMessage{Room: client.room, Message: leaveData}

        case message := <-h.broadcast:
            // Forward to everyone in the target room
            for client := range h.rooms[message.Room] {
                client.send <- message.Message
            }
        }
    }
}
```

The `select` statement is like a **switch** for channels — it waits until one of the channels has data ready, then processes it. Only one case runs per iteration. This means the Hub never has race conditions: it handles events one at a time.

### Buffered Channels — Avoiding Traffic Jams

Each channel has a **buffer** (capacity 256). This means the Hub can fall behind — it might be busy handling one event — without blocking the senders. For example, if 100 messages arrive at once but the Hub is only processing 10 per second, the buffer holds the rest until the Hub catches up. If the buffer fills up, we know something is wrong and the sender is rejected.

```go=
broadcast:  make(chan *RoomMessage, 256),
register:   make(chan *Client, 256),
```

### The Client — readPump and writePump

Each connected user gets a `Client` object with **two goroutines** running simultaneously:

- **`readPump`** — reads messages from the WebSocket, forwards them to the Hub
- **`writePump`** — waits for messages from the Hub, writes them to the WebSocket

Why two goroutines? Because the WebSocket connection is **not thread-safe** — only one goroutine should read from it, and only one goroutine should write to it. Having separate pumps for reading and writing guarantees this.

```go=
// readPump: forever reading from WebSocket → Hub
func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c  // "I'm leaving" signal
        c.conn.Close()          // Clean up connection
    }()

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil { break }
        c.hub.broadcast <- message  // Forward to Hub
    }
}

// writePump: forever writing Hub → WebSocket
func (c *Client) writePump() {
    ticker := time.NewTicker(54 * time.Second)  // Every 54 seconds
    defer func() { ticker.Stop(); c.conn.Close() }()

    for {
        select {
        case message, ok := <-c.send:
            // Message from Hub arrived
            c.conn.WriteMessage(websocket.TextMessage, message)

        case <-ticker.C:
            // Time for a heartbeat ping
            c.conn.WriteMessage(websocket.PingMessage, nil)
        }
    }
}
```

### Ping/Pong — Detecting Dead Connections

How does the server know if a client has crashed or lost internet? Every 54 seconds, the `writePump` sends a special **Ping** message. The browser automatically replies with a **Pong**. If the server doesn't get a Pong within 60 seconds, it assumes the connection is dead and closes it.

```go=
c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))  // Give 60 seconds
c.conn.SetPongHandler(func(string) error {
    c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))  // Reset timer
    return nil
})
```

### Source Code

### `hub.go` — The Central Coordinator

```go=
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "strings"
    "sync"
    "time"
)

const MaxHistory = 50

// ============================================================================
// HUB — Central coordinator for all WebSocket clients
// ============================================================================

type Hub struct {
    rooms      map[string]map[*Client]bool
    usernames  map[string]*Client
    history    map[string][]Message

    broadcast  chan *RoomMessage
    register   chan *Client
    unregister chan *Client
    directMsg  chan *DirectMessage
    systemMsg  chan *SystemMessage
    listUsers  chan *ListUsersRequest

    mu sync.RWMutex
}

type ListUsersRequest struct {
    Client *Client
    Room   string
}

func newHub() *Hub {
    return &Hub{
        rooms:      make(map[string]map[*Client]bool),
        usernames:  make(map[string]*Client),
        history:    make(map[string][]Message),
        broadcast:  make(chan *RoomMessage, 256),
        register:   make(chan *Client, 256),
        unregister: make(chan *Client, 256),
        directMsg:  make(chan *DirectMessage, 256),
        systemMsg:  make(chan *SystemMessage, 256),
        listUsers:  make(chan *ListUsersRequest, 256),
    }
}

func (h *Hub) run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()

            // Reject duplicate usernames
            if _, exists := h.usernames[client.username]; exists {
                errMsg, _ := json.Marshal(Message{
                    Type:    "error",
                    Content: fmt.Sprintf("username already taken: %s", client.username),
                })
                client.send <- errMsg
                close(client.send)
                h.mu.Unlock()
                continue
            }

            if _, ok := h.rooms[client.room]; !ok {
                h.rooms[client.room] = make(map[*Client]bool)
            }
            h.rooms[client.room][client] = true
            h.usernames[client.username] = client
            online := len(h.usernames)
            h.mu.Unlock()

            log.Printf("[CONNECT] %s joined room %q (%d online)", client.username, client.room, online)

            joinMsg := Message{Type: "join", Sender: client.username,
                Content: fmt.Sprintf("%s joined the chat", client.username)}
            data, _ := json.Marshal(joinMsg)
            h.broadcast <- &RoomMessage{Room: client.room, Message: data}

            h.sendHistory(client)

        case client := <-h.unregister:
            h.mu.Lock()
            if roomClients, ok := h.rooms[client.room]; ok {
                if _, exists := roomClients[client]; exists {
                    delete(roomClients, client)
                    if len(roomClients) == 0 {
                        delete(h.rooms, client.room)
                    }
                }
            }
            delete(h.usernames, client.username)
            online := len(h.usernames)
            room := client.room
            username := client.username
            h.mu.Unlock()

            log.Printf("[DISCONNECT] %s left room %q (%d online)", username, room, online)

            leaveMsg := Message{Type: "leave", Sender: username,
                Content: fmt.Sprintf("%s left the chat", username)}
            data, _ := json.Marshal(leaveMsg)
            h.broadcast <- &RoomMessage{Room: room, Message: data}

        case roomMsg := <-h.broadcast:
            h.mu.RLock()
            clients, ok := h.rooms[roomMsg.Room]
            if !ok {
                h.mu.RUnlock()
                break
            }
            // Snapshot clients into a slice so we can safely iterate
            snapshot := make([]*Client, 0, len(clients))
            for c := range clients {
                snapshot = append(snapshot, c)
            }
            h.mu.RUnlock()

            for _, client := range snapshot {
                select {
                case client.send <- roomMsg.Message:
                default:
                    // Buffer full — disconnect stuck client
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
                errMsg, _ := json.Marshal(Message{
                    Type:    "error",
                    Content: fmt.Sprintf("user not found: %s", dm.Recipient),
                })
                dm.Sender.send <- errMsg
                continue
            }

            select {
            case recipient.send <- dm.Message:
            default:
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

            resp := Message{Type: "user_list", Content: strings.Join(users, ", ")}
            data, _ := json.Marshal(resp)
            select {
            case req.Client.send <- data:
            default:
            }
        }
    }
}

// sendHistory sends the last 50 messages to a newly joined client.
func (h *Hub) sendHistory(client *Client) {
    h.mu.RLock()
    messages, ok := h.history[client.room]
    h.mu.RUnlock()
    if !ok || len(messages) == 0 {
        return
    }

    for _, msg := range messages {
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
            return // Skip remaining history if buffer is full
        }
    }
}

// addToHistory stores a message in the room's history, keeping only the last 50.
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

func (h *Hub) listRooms() []RoomInfo {
    h.mu.RLock()
    defer h.mu.RUnlock()

    var infos []RoomInfo
    for name, clients := range h.rooms {
        infos = append(infos, RoomInfo{Name: name, Users: len(clients)})
    }
    return infos
}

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

type RoomInfo struct {
    Name  string `json:"name"`
    Users int    `json:"users"`
}

// moveClientToRoom switches a client from their current room to a new room.
func (h *Hub) moveClientToRoom(client *Client, newRoom string) {
    if newRoom == "" || newRoom == client.room {
        return
    }

    h.mu.Lock()
    oldRoom := client.room

    if roomClients, ok := h.rooms[oldRoom]; ok {
        delete(roomClients, client)
        if len(roomClients) == 0 {
            delete(h.rooms, oldRoom)
        }
    }

    if _, ok := h.rooms[newRoom]; !ok {
        h.rooms[newRoom] = make(map[*Client]bool)
    }
    h.rooms[newRoom][client] = true
    client.room = newRoom
    h.mu.Unlock()

    log.Printf("[JOIN_ROOM] %s moved from %q to %q", client.username, oldRoom, newRoom)

    leaveMsg := Message{Type: "leave", Sender: client.username,
        Content: fmt.Sprintf("%s left the room", client.username)}
    data, _ := json.Marshal(leaveMsg)
    h.broadcast <- &RoomMessage{Room: oldRoom, Message: data}

    joinMsg := Message{Type: "join", Sender: client.username,
        Content: fmt.Sprintf("%s joined the room", client.username)}
    data, _ = json.Marshal(joinMsg)
    h.broadcast <- &RoomMessage{Room: newRoom, Message: data}
}

// broadcastTyping sends a typing indicator to all clients in the room.
func (h *Hub) broadcastTyping(room, username string) {
    h.mu.RLock()
    msg := Message{Type: "typing", Sender: username,
        Content: fmt.Sprintf("%s is typing...", username)}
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

func logBroadcast(username, room, content string) {
    log.Printf("[CHAT] %s@%s: %s", username, room, content)
}

func logDM(sender, recipient, content string) {
    log.Printf("[DM] %s → %s: %s", sender, recipient, content)
}

func logTimestamp() string {
    return time.Now().Format("2006/01/02 15:04:05")
}
```

### `client.go` — Read and Write Pumps

```go=
package main

import (
    "encoding/json"
    "log"
    "strings"
    "time"

    "github.com/gorilla/websocket"
)

const (
    writeWait      = 10 * time.Second  // Max time to write a message
    pongWait       = 60 * time.Second  // Max time to wait for a pong
    pingPeriod     = (pongWait * 9) / 10 // Send pings every 54 seconds
    maxMessageSize = 512                // Max message size (bytes)
)

type Client struct {
    hub      *Hub
    conn     *websocket.Conn
    send     chan []byte   // Buffered channel of outbound messages
    username string        // Client's display name
    room     string         // Current room
}

// readPump reads from WebSocket → Hub. Runs in its own goroutine.
func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c  // Signal "I'm leaving"
        c.conn.Close()          // Close connection
    }()

    c.conn.SetReadLimit(maxMessageSize)
    c.conn.SetReadDeadline(time.Now().Add(pongWait))
    c.conn.SetPongHandler(func(string) error {
        c.conn.SetReadDeadline(time.Now().Add(pongWait))
        return nil
    })

    for {
        _, rawMessage, err := c.conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err,
                websocket.CloseGoingAway, websocket.CloseNormalClosure) {
                log.Printf("[WARN] Unexpected WebSocket close: %v", err)
            }
            break
        }

        var msg Message
        if err := json.Unmarshal(rawMessage, &msg); err != nil {
            c.sendError("invalid JSON format")
            continue
        }

        // Override sender with authenticated username (prevent impersonation)
        msg.Sender = c.username

        switch msg.Type {
        case "chat":
            if errMsg := validateMessage(&msg); errMsg != "" {
                c.sendError(errMsg)
                continue
            }
            msg.Timestamp = time.Now().Format(time.RFC3339)
            logBroadcast(c.username, c.room, msg.Content)
            c.hub.addToHistory(c.room, msg)
            outBytes, _ := json.Marshal(msg)
            c.hub.broadcast <- &RoomMessage{Room: c.room, Message: outBytes}

        case "dm":
            if errMsg := validateMessage(&msg); errMsg != "" {
                c.sendError(errMsg)
                continue
            }
            if msg.Recipient == c.username {
                c.sendError("cannot send a direct message to yourself")
                continue
            }
            msg.Timestamp = time.Now().Format(time.RFC3339)
            logDM(c.username, msg.Recipient, msg.Content)

            confirmMsg := Message{Type: "dm_confirm", Sender: c.username,
                Recipient: msg.Recipient, Content: msg.Content, Timestamp: msg.Timestamp}
            confirmBytes, _ := json.Marshal(confirmMsg)
            c.hub.systemMsg <- &SystemMessage{Client: c, Message: confirmBytes}

            outBytes, _ := json.Marshal(msg)
            c.hub.directMsg <- &DirectMessage{Sender: c, Recipient: msg.Recipient, Message: outBytes}

        case "join_room":
            newRoom := strings.TrimSpace(msg.Content)
            if newRoom == "" {
                c.sendError("room name is required")
                continue
            }
            c.hub.moveClientToRoom(c, newRoom)
            confirmMsg := Message{Type: "room_joined", Content: newRoom}
            confirmBytes, _ := json.Marshal(confirmMsg)
            c.hub.systemMsg <- &SystemMessage{Client: c, Message: confirmBytes}

        case "list_rooms":
            content := c.hub.buildRoomListContent()
            resp := Message{Type: "room_list", Content: content}
            data, _ := json.Marshal(resp)
            c.hub.systemMsg <- &SystemMessage{Client: c, Message: data}

        case "list_users":
            c.hub.listUsers <- &ListUsersRequest{Client: c, Room: c.room}

        case "typing":
            c.hub.broadcastTyping(c.room, c.username)

        default:
            if errMsg := validateMessage(&msg); errMsg != "" {
                c.sendError(errMsg)
            } else {
                c.sendError("unknown message type: " + msg.Type)
            }
        }
    }
}

// writePump sends from Hub → WebSocket. Also sends periodic pings.
func (c *Client) writePump() {
    ticker := time.NewTicker(pingPeriod)
    defer func() {
        ticker.Stop()
        c.conn.Close()
    }()

    for {
        select {
        case message, ok := <-c.send:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
                return
            }

        case <-ticker.C:
            c.conn.SetWriteDeadline(time.Now().Add(writeWait))
            if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
                return
            }
        }
    }
}

func (c *Client) sendError(content string) {
    errMsg := Message{Type: "error", Content: content}
    data, _ := json.Marshal(errMsg)
    select {
    case c.send <- data:
    default:
    }
}
```

### How to Run (Task 2)

```bash
# Terminal 1 — server
go run .

# Terminal 2 — Alice
cd go-client && go run . Alice general

# Terminal 3 — Bob
cd go-client && go run . Bob general

# Browser — http://localhost:8080 as Charlie

# All three can now see each other's messages
```

---

## Task 3: Rooms — Targeted Broadcasting (20 points)

### The Room Concept

Instead of one giant room where everyone talks to everyone, we organize users into **rooms**. When Alice is in the "golang" room, she only sees messages from other people in "golang" — not from people in "python" or "general".

### How Rooms Work Internally

We change the Hub's `rooms` field from a flat list of clients to a **nested map**:

```go=
// Before: one big room
clients map[*Client]bool

// After: multiple rooms
rooms map[string]map[*Client]bool  // roomName → set of clients
```

### Broadcasting to a Specific Room

When broadcasting, we look up only the clients in the target room:

```go=
case roomMsg := <-h.broadcast:
    h.mu.RLock()
    clients, ok := h.rooms[roomMsg.Room]
    if !ok {
        h.mu.RUnlock()
        break
    }
    // Snapshot so we can safely delete while iterating
    snapshot := make([]*Client, 0, len(clients))
    for c := range clients {
        snapshot = append(snapshot, c)
    }
    h.mu.RUnlock()

    for _, client := range snapshot {
        select {
        case client.send <- roomMsg.Message:
        default:
            // Remove stuck client
            h.mu.Lock()
            delete(h.rooms[client.room], client)
            delete(h.usernames, client.username)
            close(client.send)
            h.mu.Unlock()
        }
    }
```

### The Snapshot Pattern — Why It Matters

We cannot do `for client := range clients { ... delete(...) }` because Go maps throw an error if you modify them while iterating. So we first **copy all client pointers into a slice** (the "snapshot"), then iterate the slice safely while the map can be modified.

### Switching Rooms

When a client sends `{"type":"join_room","content":"new-room"}`:

1. Remove them from the old room (and clean up if empty)
2. Add them to the new room (create it if needed)
3. Broadcast "left" to the old room
4. Broadcast "joined" to the new room

### Listing Rooms

When a client sends `{"type":"list_rooms"}`, the server returns all active rooms with the number of users in each:

```json
{"type":"room_list","content":"general (3 users), golang (2 users), python (1 users)"}
```

### How to Test (Task 3)

```bash
# Alice and Bob in "golang" — they see each other's messages
cd go-client && go run . Alice golang
cd go-client && go run . Bob golang

# Charlie in "python" — doesn't see Alice/Bob
cd go-client && go run . Charlie python

# Bob switches to "python"
# In Bob's terminal:
/join python

# Now Bob sees Charlie's messages, not Alice's
```

---

## Task 4: Private Messaging — Direct Client-to-Client (20 points)

### How Private Messages Work

When Alice sends a DM to Bob:
1. Alice's `readPump` receives the DM message
2. It sends it to `hub.directMsg` channel (not `broadcast`)
3. The Hub looks up Bob by username in the `usernames` map
4. If Bob is online, the message goes to Bob's `send` channel
5. If Bob is offline, Alice gets an error back

### The Usernames Map

```go=
usernames map[string]*Client  // "Alice" → pointer to Alice's Client struct
```

This allows O(1) lookup — regardless of how many users are online, finding a specific user takes the same amount of time.

### Duplicate Username Rejection

When a new client tries to register with a name that's already taken:

```go=
if _, exists := h.usernames[client.username]; exists {
    errMsg, _ := json.Marshal(Message{
        Type:    "error",
        Content: fmt.Sprintf("username already taken: %s", client.username),
    })
    client.send <- errMsg
    close(client.send)
    continue  // Don't add them
}
```

### DM Delivery Flow

```go=
case dm := <-h.directMsg:
    h.mu.RLock()
    recipient, exists := h.usernames[dm.Recipient]
    h.mu.RUnlock()

    if !exists {
        // Bob is offline — tell Alice
        errMsg, _ := json.Marshal(Message{Type: "error", Content: "user not found: " + dm.Recipient})
        dm.Sender.send <- errMsg
        continue
    }

    // Bob is online — deliver the message
    select {
    case recipient.send <- dm.Message:
    default:
        // Bob's buffer is full
        errMsg, _ := json.Marshal(Message{Type: "error", Content: "user cannot receive (buffer full)"})
        dm.Sender.send <- errMsg
    }
```

### How to Test (Task 4)

```bash
# Terminal 1 — server
go run .

# Terminal 2 — Alice
cd go-client && go run . Alice general

# Terminal 3 — Bob
cd go-client && go run . Bob general

# In Alice's terminal, send a DM to Bob:
/dm Bob Hello Bob, this is private!

# Alice sees: ✓ DM sent to Bob: Hello Bob, this is private!
# Bob sees:   📨 DM from Alice: Hello Bob, this is private!

# Alice tries to DM Dave (who is not online):
/dm Dave Are you there?

# Alice sees: ✗ Error: user not found: Dave
```

---

## Task 5: Complete Service with Connection Lifecycle & Error Handling (25 points)

### Production-Grade Validation

We validated two things: **who you are** (username) and **what you say** (message content).

**Username validation:**
```go
usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]{3,20}$`)
```
- Must be 3 to 20 characters
- Only letters, numbers, and underscores allowed
- Cannot be empty

**Message validation:**
```go
if msg.Content == "" { return "content is required" }
if len(msg.Content) > 500 { return "content must be 500 characters or fewer" }
if !allowedMessageTypes[msg.Type] { return "unknown message type: " + msg.Type }
if msg.Type == "dm" && msg.Recipient == "" { return "recipient is required for direct messages" }
```

### Graceful Disconnect — Always Clean Up

When a client disconnects, we must:
1. Remove them from the room map
2. Remove them from the usernames map
3. Broadcast a "left" notification to their room
4. Close their send channel

The `defer` statement in `readPump` ensures cleanup happens even if the connection dies unexpectedly (e.g., power loss):

```go=
func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c  // Always runs, even on crash
        c.conn.Close()
    }()
    // ...
}
```

### Structured Server Logging

Every significant event is logged with a clear prefix:

```
2026/04/06 18:12:28 [CONNECT] Alice joined room "general" (1 online)
2026/04/06 18:12:31 [CHAT] Alice@general: hehe
2026/04/06 18:13:05 [DM] Alice → Bob: Secret message
2026/04/06 18:13:45 [JOIN_ROOM] Alice moved from "general" to "golang"
2026/04/06 18:14:00 [DISCONNECT] Alice left room "golang" (2 online)
```

### Consistent Error Format

All errors follow the same JSON structure, so the client always knows how to display them:

```json
{"type":"error","content":"username must be 3-20 alphanumeric characters"}
{"type":"error","content":"content is required"}
{"type":"error","content":"unknown message type: dance_party"}
```

---

## Bonus Features

### Bonus 1: Typing Indicator (+3 points)

When you type in the message box, the browser sends `{"type":"typing"}` to the server every time you press a key (debounced by a 3-second timer). The server broadcasts `"Alice is typing..."` to everyone in the room. After 3 seconds of inactivity, the indicator disappears automatically.

```javascript
// Browser sends typing indicator
msgInput.addEventListener('input', () => {
    clearTimeout(typingTimeout);
    ws.send(JSON.stringify({ type: 'typing' }));
    typingTimeout = setTimeout(() => {
        clearExistingTyping(username);
    }, 3000);
});
```

```go
// Server broadcasts to room
case "typing":
    c.hub.broadcastTyping(c.room, c.username)

// In the browser, displayed as yellow italic text:
Alice is typing...
// Auto-clears after 4 seconds
```

### Bonus 2: Message History (+4 points)

When a user joins a room, the server sends them the last 50 messages that were said there. Each historical message is tagged with `type: "history"` so the client can display them differently (greyed out, with a `[history]` prefix).

```go=
func (h *Hub) addToHistory(room string, msg Message) {
    h.mu.Lock()
    h.history[room] = append(h.history[room], msg)
    if len(h.history[room]) > MaxHistory {  // Keep only last 50
        h.history[room] = h.history[room][len(h.history[room])-MaxHistory:]
    }
    h.mu.Unlock()
}
```

### Bonus 3: Docker Containerization (+5 points)

We can run the entire application in Docker containers instead of installing Go on the host machine. Two Dockerfiles and one `docker-compose.yml` orchestrate everything.

**`Dockerfile`** — builds the server:
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o live-chat .
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/live-chat .
COPY static/ ./static/
EXPOSE 8080
CMD ["./live-chat"]
```

**`docker-compose.yml`** — runs everything:
```yaml
version: "3.9"
services:
  chat-server:
    build: .
    ports: ["8080:8080"]
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/"]
      interval: 30s

  client-alice:
    build: .
    command: ["./live-chat-client", "Alice", "general"]

  client-bob:
    build: .
    command: ["./live-chat-client", "Bob", "golang"]

networks:
  live-chat-net: { driver: bridge }
```

**Running with Docker:**
```bash
docker compose up --build
# Everything starts automatically: server + Alice + Bob
# Access browser UI at http://localhost:8080
```

### Bonus 4: Exponential Backoff Reconnection (+3 points)

If the browser loses connection (e.g., Wi-Fi drops), it doesn't just give up. It tries to reconnect, starting with 1 second, then 2 seconds, then 4 seconds, doubling each time, up to a maximum of 30 seconds. This prevents hammering the server with reconnection attempts when it's genuinely down.

```javascript
let reconnectDelay = 1000;  // Start at 1 second
const maxDelay = 30000;      // Cap at 30 seconds

function scheduleReconnect() {
    reconnectTimer = setTimeout(() => {
        connect();  // Try to reconnect
        reconnectDelay = Math.min(reconnectDelay * 2, maxDelay);  // Double the delay
    }, reconnectDelay);
}

// On successful connect, reset to 1 second:
ws.onopen = () => { reconnectDelay = 1000; /* ... */ }
```

---

## Running the Full Application

### Local Development

```bash
# Terminal 1 — start the server
cd live-chat
go run .

# Terminal 2 — open browser
# Navigate to http://localhost:8080
# Log in as "Alice", room "general"

# Terminal 3 — Go client as Bob
cd live-chat/go-client && go run . Bob general

# Terminal 4 — Go client as Charlie
cd live-chat/go-client && go run . Charlie golang
```

### Docker (Bonus)

```bash
cd live-chat
docker compose up --build
```

### Testing Features

| Feature | How to Test |
|---|---|
| Public message | Type in the chat box → everyone in the same room sees it |
| Private message | Click "DM" button, enter username → only that user sees it |
| Join room | Enter a room name → you leave the old room, join the new one |
| List rooms | Click "List Rooms" → shows all active rooms and user counts |
| List users | Click "List Users" → shows all users in your current room |
| Typing indicator | Start typing → others see "Alice is typing..." |
| Message history | Open a room with past messages → greyed-out history appears |
| Reconnection | Close the tab and reopen → you auto-reconnect |

---

## Architecture Summary

```
Client Browser
     │
     │  ws://localhost:8080/ws?username=Alice&room=general
     │
     ▼
┌─────────────────┐
│  HTTP Handler   │  ← Upgrades HTTP → WebSocket
│ handleWebSocket │    Extracts username & room from URL
└───────┬─────────┘
        │ creates Client + starts 2 goroutines
        ▼
┌─────────────────┐
│   readPump()    │  ← Reads from WebSocket, sends to Hub
│   writePump()   │  ← Reads from Hub, writes to WebSocket
└───────┬─────────┘
        │ channels
        ▼
┌─────────────────┐
│     Hub         │  ← Single goroutine: routes messages
│  (run loop)     │    broadcast / directMsg / systemMsg
└───────┬─────────┘
        │
   ┌────┴────┐
   │         │
   ▼         ▼
 Room Map  Username Map
 "general"  "Alice" → *Client
 "golang"  "Bob"   → *Client
```

**Key design principle:** The Hub is the only place that touches shared data. Each client is handled by its own goroutines, but all communication with the Hub happens through channels. This eliminates the need for locks on shared state (except a `sync.RWMutex` for read-only access to the maps).
