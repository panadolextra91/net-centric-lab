package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
)

type ChatRoom struct {
	clients map[net.Conn]string
	mu      sync.Mutex
}

func NewChatRoom() *ChatRoom {
	return &ChatRoom{clients: make(map[net.Conn]string)}
}

func (cr *ChatRoom) addClient(conn net.Conn, username string) {
	cr.mu.Lock()
	cr.clients[conn] = username
	cr.mu.Unlock()
}

func (cr *ChatRoom) removeClient(conn net.Conn) (username string) {
	cr.mu.Lock()
	username = cr.clients[conn]
	delete(cr.clients, conn)
	cr.mu.Unlock()
	return username
}

func (cr *ChatRoom) snapshotConns() []net.Conn {
	cr.mu.Lock()
	defer cr.mu.Unlock()
	conns := make([]net.Conn, 0, len(cr.clients))
	for c := range cr.clients {
		conns = append(conns, c)
	}
	return conns
}

// broadcast sends message to all clients; if sender != nil, skips sender.
func (cr *ChatRoom) broadcast(message string, sender net.Conn) {
	conns := cr.snapshotConns()
	for _, c := range conns {
		if sender != nil && c == sender {
			continue
		}
		_, _ = c.Write([]byte(message))
	}
}

func handleChatClient(conn net.Conn, cr *ChatRoom) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	username := strings.TrimSpace(scanner.Text())
	if username == "" {
		username = "Anonymous"
	}

	cr.addClient(conn, username)

	joinMsg := fmt.Sprintf("*** %s joined the chat ***\n", username)
	cr.broadcast(joinMsg, nil)
	fmt.Printf("%s joined the chat\n", username)

	for scanner.Scan() {
		text := scanner.Text()
		if text == "exit" {
			break
		}

		msg := fmt.Sprintf("[%s]: %s\n", username, text)
		cr.broadcast(msg, conn)
		fmt.Printf("Broadcasting from %s: %s\n", username, text)
	}

	leftUser := cr.removeClient(conn)
	if leftUser == "" {
		leftUser = username
	}
	leaveMsg := fmt.Sprintf("*** %s left the chat ***\n", leftUser)
	cr.broadcast(leaveMsg, nil)
	fmt.Printf("%s left the chat\n", leftUser)
}

func startChatServer() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Error starting chat server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Chat server listening on :9000")

	cr := NewChatRoom()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleChatClient(conn, cr)
	}
}

func main() {
	startChatServer()
}

