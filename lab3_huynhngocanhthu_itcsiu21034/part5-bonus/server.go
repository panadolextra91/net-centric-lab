package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Player struct {
	Username string
	X, Y     int
	Conn     net.Conn
}

type GameServer struct {
	mu      sync.RWMutex
	players map[string]*Player
}

func NewGameServer() *GameServer {
	return &GameServer{players: make(map[string]*Player)}
}

func (gs *GameServer) handlePlayer(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	var username string

	for {
		msgType, payload, err := readFrame(reader)
		if err != nil {
			if username != "" {
				gs.removePlayer(username)
			}
			return
		}

		switch msgType {
		case MSG_JOIN:
			u := strings.TrimSpace(string(payload))
			if u == "" {
				u = "Anonymous"
			}
			username = u
			gs.addPlayer(username, conn)
			fmt.Printf("Player joined: %s at (0, 0)\n", username)
			gs.sendPlayerList()

		case MSG_MOVE:
			// payload: "x,y"
			parts := strings.SplitN(string(payload), ",", 2)
			if len(parts) != 2 {
				continue
			}
			x, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			y, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err1 != nil || err2 != nil {
				continue
			}
			if username == "" {
				continue
			}
			gs.updatePosition(username, x, y)
			fmt.Printf("Player moved: %s -> (%d, %d)\n", username, x, y)

		case MSG_CHAT:
			if username == "" {
				continue
			}
			text := strings.TrimSpace(string(payload))
			fmt.Printf("[Chat] %s: %s\n", username, text)
			gs.broadcast(encodeMessage(MSG_CHAT, []byte(fmt.Sprintf("%s:%s", username, text))))

		case MSG_LEAVE:
			if username != "" {
				gs.removePlayer(username)
				fmt.Printf("Player left: %s\n", username)
				gs.sendPlayerList()
			}
			return
		}
	}
}

func (gs *GameServer) addPlayer(username string, conn net.Conn) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	gs.players[username] = &Player{Username: username, Conn: conn}
}

func (gs *GameServer) removePlayer(username string) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	delete(gs.players, username)
}

func (gs *GameServer) updatePosition(username string, x, y int) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	p := gs.players[username]
	if p == nil {
		return
	}
	p.X = x
	p.Y = y
}

func (gs *GameServer) snapshotPlayers() []*Player {
	gs.mu.RLock()
	defer gs.mu.RUnlock()
	out := make([]*Player, 0, len(gs.players))
	for _, p := range gs.players {
		out = append(out, p)
	}
	return out
}

func (gs *GameServer) broadcast(frame []byte) {
	for _, p := range gs.snapshotPlayers() {
		_, _ = p.Conn.Write(frame)
	}
}

func (gs *GameServer) sendPlayerList() {
	var b bytes.Buffer
	for _, p := range gs.snapshotPlayers() {
		b.WriteString(p.Username)
		b.WriteByte('\n')
	}
	gs.broadcast(encodeMessage(MSG_PLAYER_LIST, b.Bytes()))
}

func (gs *GameServer) broadcastGameState() {
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for range t.C {
		players := gs.snapshotPlayers()
		if len(players) == 0 {
			continue
		}

		var b bytes.Buffer
		b.WriteString("Game State Update:\n")
		for _, p := range players {
			b.WriteString(fmt.Sprintf("- %s: (%d, %d)\n", p.Username, p.X, p.Y))
		}
		gs.broadcast(encodeMessage(MSG_GAME_STATE, b.Bytes()))
	}
}

func main() {
	fmt.Println("=== Game Server ===")
	listener, err := net.Listen("tcp", ":9999")
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on :9999")

	gs := NewGameServer()
	go gs.broadcastGameState()

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}
		go gs.handlePlayer(conn)
	}
}
