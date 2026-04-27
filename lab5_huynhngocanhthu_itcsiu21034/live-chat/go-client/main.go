package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
)

// Message mirrors the server's Message struct.
type Message struct {
	Type      string `json:"type"`
	Sender    string `json:"sender"`
	Content   string `json:"content"`
	Recipient string `json:"recipient,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
}

func main() {
	// Parse command-line arguments: username [room]
	username := "Anonymous"
	room := "general"
	switch len(os.Args) {
	case 3:
		room = os.Args[2]
		fallthrough
	case 2:
		username = os.Args[1]
	default:
		fmt.Println("Usage: go run . <username> [room]")
		fmt.Println("  username  — display name (3-20 alphanumeric + underscore)")
		fmt.Println("  room      — room to join (default: general)")
		fmt.Println()
		fmt.Println("Commands once connected:")
		fmt.Println("  /dm <user> <message>   Send a direct message")
		fmt.Println("  /join <room>           Switch to a different room")
		fmt.Println("  /rooms                List active rooms")
		fmt.Println("  /users                List users in current room")
		fmt.Println("  /quit                 Disconnect and exit")
		os.Exit(0)
	}

	// Connect to the WebSocket server
	url := fmt.Sprintf("ws://localhost:8080/ws?username=%s&room=%s",
		os.Args[1], room)
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		log.Fatalf("Failed to connect to %s: %v", url, err)
	}
	defer conn.Close()

	fmt.Printf("\x1b[32m✓ Connected to live-chat as %s (room: %s)\x1b[0m\n", username, room)
	fmt.Println("  Type /help for commands, Ctrl+C to quit.\n")

	// Handle Ctrl+C / SIGINT for graceful shutdown
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	// done channel signals that the read goroutine has exited
	done := make(chan struct{})

	// ── Reader goroutine: receive and print server messages ──────────────────
	go func() {
		defer close(done)
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err,
					websocket.CloseGoingAway, websocket.CloseNormalClosure) {
					fmt.Printf("\x1b[31m✗ Disconnected: %v\x1b[0m\n", err)
				}
				return
			}

			var msg Message
			if err := json.Unmarshal(raw, &msg); err != nil {
				// Plain text fallback
				fmt.Printf("  %s\n", raw)
				continue
			}

			printMessage(&msg)
		}
	}()

	// ── Main loop: read stdin and send to server ─────────────────────────────
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text()
		if text == "" {
			continue
		}

		// Handle built-in commands
		if strings.HasPrefix(text, "/") {
			handleCommand(conn, username, text)
			continue
		}

		// Regular chat message
		msg := Message{Type: "chat", Sender: username, Content: text}
		data, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Write error: %v", err)
			return
		}
		// Print locally with dim styling
		fmt.Printf("\x1b[34m→ you:\x1b[0m %s\n", text)

		// Send typing indicator (just to demonstrate the feature)
		typingMsg := Message{Type: "typing", Sender: username}
		typingData, _ := json.Marshal(typingMsg)
		conn.WriteMessage(websocket.TextMessage, typingData)
	}

	// ── Graceful shutdown on Ctrl+C ──────────────────────────────────────────
	fmt.Println("\n\x1b[33mShutting down...\x1b[0m")
	conn.WriteMessage(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "goodbye"),
	)
	time.Sleep(500 * time.Millisecond)
}

// handleCommand processes slash commands.
func handleCommand(conn *websocket.Conn, username, text string) {
	parts := strings.SplitN(text, " ", 3)
	cmd := strings.ToLower(parts[0])
	args := ""
	if len(parts) > 1 {
		args = parts[1]
	}
	rest := ""
	if len(parts) > 2 {
		rest = parts[2]
	}

	switch cmd {
	case "/help":
		printHelp()

	case "/dm":
		if args == "" || rest == "" {
			fmt.Println("\x1b[31mUsage: /dm <username> <message>\x1b[0m")
			return
		}
		msg := Message{Type: "dm", Sender: username, Recipient: args, Content: rest}
		data, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("DM write error: %v", err)
		}
		fmt.Printf("\x1b[35m→ DM to %s:\x1b[0m %s\n", args, rest)

	case "/join":
		if args == "" {
			fmt.Println("\x1b[31mUsage: /join <room>\x1b[0m")
			return
		}
		msg := Message{Type: "join_room", Sender: username, Content: args}
		data, _ := json.Marshal(msg)
		if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
			log.Printf("Join room error: %v", err)
		}
		fmt.Printf("\x1b[36m→ Joining room: %s\x1b[0m\n", args)

	case "/rooms":
		msg := Message{Type: "list_rooms", Sender: username}
		data, _ := json.Marshal(msg)
		conn.WriteMessage(websocket.TextMessage, data)

	case "/users":
		msg := Message{Type: "list_users", Sender: username}
		data, _ := json.Marshal(msg)
		conn.WriteMessage(websocket.TextMessage, data)

	case "/quit":
		conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, "goodbye"),
		)
		os.Exit(0)

	default:
		// Treat unknown commands as chat messages
		msg := Message{Type: "chat", Sender: username, Content: text}
		data, _ := json.Marshal(msg)
		conn.WriteMessage(websocket.TextMessage, data)
	}
}

// printMessage formats and prints a server message.
func printMessage(msg *Message) {
	switch msg.Type {
	case "chat":
		fmt.Printf("\x1b[32m%s@%s\x1b[0m %s: %s\n",
			msg.Sender, "[room]", msg.Content, msg.Timestamp)

	case "join":
		fmt.Printf("\x1b[32m%s\x1b[0m\n", msg.Content)

	case "leave":
		fmt.Printf("\x1b[31m%s\x1b[0m\n", msg.Content)

	case "error":
		fmt.Printf("\x1b[31m✗ Error: %s\x1b[0m\n", msg.Content)

	case "dm":
		fmt.Printf("\x1b[35m📨 DM from %s:\x1b[0m %s\n", msg.Sender, msg.Content)

	case "dm_confirm":
		fmt.Printf("\x1b[35m✓ DM sent to %s:\x1b[0m %s\n", msg.Recipient, msg.Content)

	case "room_joined":
		fmt.Printf("\x1b[36m🏠 Joined room: %s\x1b[0m\n", msg.Content)

	case "room_list":
		fmt.Printf("\x1b[34m📚 Rooms: %s\x1b[0m\n", msg.Content)

	case "user_list":
		fmt.Printf("\x1b[34m👥 Users: %s\x1b[0m\n", msg.Content)

	case "typing":
		fmt.Printf("\x1b[33m… %s is typing…\x1b[0m\n", msg.Sender)

	case "history":
		fmt.Printf("\x1b[90m[hist] %s:\x1b[0m %s %s\n", msg.Sender, msg.Content, msg.Timestamp)

	default:
		if msg.Content != "" {
			fmt.Printf("\x1b[90m[%s]\x1b[0m %s\n", msg.Type, msg.Content)
		}
	}
}

// printHelp prints available commands.
func printHelp() {
	fmt.Println("\nAvailable commands:")
	fmt.Println("  /dm <user> <msg>   Send a direct message")
	fmt.Println("  /join <room>      Switch to a different room")
	fmt.Println("  /rooms            List active rooms")
	fmt.Println("  /users            List users in current room")
	fmt.Println("  /quit             Disconnect and exit")
	fmt.Println("  /help             Show this help")
	fmt.Println()
}
