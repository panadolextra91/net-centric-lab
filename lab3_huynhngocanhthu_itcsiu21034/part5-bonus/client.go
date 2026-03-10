package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	username := flag.String("username", "Alice", "username")
	addr := flag.String("addr", "localhost:9999", "server address")
	flag.Parse()

	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to game server:", *addr)
	_, _ = conn.Write(encodeMessage(MSG_JOIN, []byte(*username)))

	// Reader
	go func() {
		reader := bufio.NewReader(conn)
		for {
			msgType, payload, err := readFrame(reader)
			if err != nil {
				return
			}
			switch msgType {
			case MSG_PLAYER_LIST:
				fmt.Println("\n=== PLAYER_LIST ===")
				fmt.Print(string(payload))
			case MSG_GAME_STATE:
				fmt.Println("\n=== GAME_STATE ===")
				fmt.Print(string(payload))
			case MSG_CHAT:
				fmt.Println("\n[Chat]", string(payload))
			}
		}
	}()

	// Random MOVE loop
	go func() {
		rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
		for {
			x := rnd.Intn(10)
			y := rnd.Intn(10)
			payload := []byte(strconv.Itoa(x) + "," + strconv.Itoa(y))
			_, _ = conn.Write(encodeMessage(MSG_MOVE, payload))
			time.Sleep(700 * time.Millisecond)
		}
	}()

	// Chat input
	fmt.Println("Type chat messages; 'leave' to disconnect.")
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if line == "" {
			continue
		}
		if line == "leave" {
			_, _ = conn.Write(encodeMessage(MSG_LEAVE, nil))
			return
		}
		_, _ = conn.Write(encodeMessage(MSG_CHAT, []byte(line)))
	}
}

