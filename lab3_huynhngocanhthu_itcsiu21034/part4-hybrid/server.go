package main

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Message struct {
	Username  string
	Content   string
	Timestamp time.Time
}

type UserStatus struct {
	Username string
	Status   string // online, typing, away
	LastSeen time.Time
}

type HybridChatServer struct {
	tcpClients     map[net.Conn]string
	messageHistory []Message
	userStatuses   map[string]*UserStatus
	udpClients     map[string]*net.UDPAddr
	mu             sync.RWMutex

	udpConn *net.UDPConn
}

func NewHybridChatServer() *HybridChatServer {
	return &HybridChatServer{
		tcpClients:     make(map[net.Conn]string),
		messageHistory: make([]Message, 0, 100),
		userStatuses:   make(map[string]*UserStatus),
		udpClients:     make(map[string]*net.UDPAddr),
	}
}

func (s *HybridChatServer) addMessage(username, content string) Message {
	s.mu.Lock()
	defer s.mu.Unlock()

	msg := Message{Username: username, Content: content, Timestamp: time.Now()}
	if len(s.messageHistory) == 100 {
		copy(s.messageHistory, s.messageHistory[1:])
		s.messageHistory[len(s.messageHistory)-1] = msg
		return msg
	}
	s.messageHistory = append(s.messageHistory, msg)
	return msg
}

func (s *HybridChatServer) history(last int) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if last <= 0 {
		return nil
	}
	if last > len(s.messageHistory) {
		last = len(s.messageHistory)
	}
	out := make([]Message, last)
	copy(out, s.messageHistory[len(s.messageHistory)-last:])
	return out
}

func (s *HybridChatServer) updateStatus(username, status string, addr *net.UDPAddr) {
	s.mu.Lock()
	defer s.mu.Unlock()

	us := s.userStatuses[username]
	if us == nil {
		us = &UserStatus{Username: username}
		s.userStatuses[username] = us
	}
	us.Status = status
	us.LastSeen = time.Now()

	if addr != nil {
		s.udpClients[username] = addr
	}
}

func (s *HybridChatServer) broadcastMessage(msg Message) {
	line := fmt.Sprintf("[%s] %s: %s\n", msg.Timestamp.Format("15:04:05"), msg.Username, msg.Content)

	s.mu.RLock()
	conns := make([]net.Conn, 0, len(s.tcpClients))
	for c := range s.tcpClients {
		conns = append(conns, c)
	}
	s.mu.RUnlock()

	for _, c := range conns {
		_, _ = c.Write([]byte(line))
	}
}

func (s *HybridChatServer) broadcastStatus(username, status string) {
	if s.udpConn == nil {
		return
	}
	payload := []byte(fmt.Sprintf("STATUS %s %s\n", username, status))

	s.mu.RLock()
	addrs := make([]*net.UDPAddr, 0, len(s.udpClients))
	for _, a := range s.udpClients {
		addrs = append(addrs, a)
	}
	s.mu.RUnlock()

	for _, a := range addrs {
		_, _ = s.udpConn.WriteToUDP(payload, a)
	}
}

func (s *HybridChatServer) addClient(conn net.Conn, username string) {
	s.mu.Lock()
	s.tcpClients[conn] = username
	s.mu.Unlock()
}

func (s *HybridChatServer) removeClient(conn net.Conn) (username string) {
	s.mu.Lock()
	username = s.tcpClients[conn]
	delete(s.tcpClients, conn)
	s.mu.Unlock()
	return username
}

func (s *HybridChatServer) startTCPServer() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Error starting TCP server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("TCP Server listening on :9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting TCP:", err)
			continue
		}
		go s.handleTCPClient(conn)
	}
}

func (s *HybridChatServer) handleTCPClient(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("Client connected via TCP: %s\n", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		// MSG:<username>:<message>
		if strings.HasPrefix(line, "MSG:") {
			parts := strings.SplitN(line, ":", 3)
			if len(parts) != 3 {
				continue
			}
			username := parts[1]
			content := parts[2]

			s.addClient(conn, username)
			msg := s.addMessage(username, content)
			fmt.Printf("[TCP] %s: %s\n", username, content)
			s.broadcastMessage(msg)
			continue
		}

		// HISTORY:<count>
		if strings.HasPrefix(line, "HISTORY:") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) != 2 {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err != nil {
				continue
			}
			for _, m := range s.history(n) {
				hline := fmt.Sprintf("[HISTORY %s] %s: %s\n", m.Timestamp.Format("15:04:05"), m.Username, m.Content)
				_, _ = conn.Write([]byte(hline))
			}
			continue
		}
	}

	user := s.removeClient(conn)
	if user != "" {
		fmt.Printf("%s disconnected\n", user)
	}
}

func (s *HybridChatServer) startUDPServer() {
	addr, err := net.ResolveUDPAddr("udp", ":9001")
	if err != nil {
		fmt.Println("Error resolving UDP addr:", err)
		return
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("Error starting UDP server:", err)
		return
	}
	s.udpConn = conn
	defer conn.Close()

	fmt.Println("UDP Server listening on :9001")

	buffer := make([]byte, 1024)
	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			continue
		}
		line := strings.TrimSpace(string(buffer[:n]))

		// STATUS:<username>:<typing|online|away>
		if strings.HasPrefix(line, "STATUS:") {
			parts := strings.SplitN(line, ":", 3)
			if len(parts) != 3 {
				continue
			}
			username := parts[1]
			status := parts[2]

			s.updateStatus(username, status, clientAddr)
			fmt.Printf("[UDP] %s: %s\n", username, status)
			s.broadcastStatus(username, status)
		}
	}
}

func main() {
	fmt.Println("=== Hybrid Chat Server ===")
	server := NewHybridChatServer()

	go server.startTCPServer()
	go server.startUDPServer()

	select {}
}
