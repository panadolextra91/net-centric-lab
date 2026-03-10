package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

// TCP Echo Server - receives messages and sends them back (uppercase)
func startTCPServer() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("TCP Server listening on :8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleTCPConnection(conn)
	}
}

func handleTCPConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Printf("Client connected from %s\n", conn.RemoteAddr())

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		fmt.Printf("Received: %s\n", message)

		response := strings.ToUpper(message) + "\n"
		_, _ = conn.Write([]byte(response))
	}

	fmt.Printf("Client %s disconnected\n", conn.RemoteAddr())
}

func main() {
	startTCPServer()
}

