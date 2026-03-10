package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	serverAddr, err := net.ResolveUDPAddr("udp", "localhost:8082")
	if err != nil {
		fmt.Println("Error resolving address:", err)
		return
	}

	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	messages := []string{"Hello", "UDP", "World"}
	for _, msg := range messages {
		_, err := conn.Write([]byte(msg))
		if err != nil {
			fmt.Println("Error sending:", err)
			continue
		}
		fmt.Printf("Sent: %s\n", msg)

		buffer := make([]byte, 1024)
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error receiving:", err)
			continue
		}

		fmt.Printf("Received: %s\n\n", string(buffer[:n]))
		time.Sleep(500 * time.Millisecond)
	}
}

