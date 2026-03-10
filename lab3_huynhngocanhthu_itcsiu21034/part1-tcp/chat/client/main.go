package main

import (
	"bufio"
	"flag"
	"fmt"
	"net"
	"os"
)

func main() {
	addr := flag.String("addr", "localhost:9000", "chat server address")
	flag.Parse()

	fmt.Print("Enter username: ")
	stdin := bufio.NewScanner(os.Stdin)
	if !stdin.Scan() {
		return
	}
	username := stdin.Text()

	conn, err := net.Dial("tcp", *addr)
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	_, _ = fmt.Fprintf(conn, "%s\n", username)

	fmt.Println("*** Joined the chat room ***")
	fmt.Println("Type messages (type 'exit' to leave):")

	// Reader goroutine
	done := make(chan struct{})
	go func() {
		defer close(done)
		reader := bufio.NewReader(conn)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				return
			}
			fmt.Print(line)
		}
	}()

	// Writer loop
	for stdin.Scan() {
		text := stdin.Text()
		_, err := fmt.Fprintf(conn, "%s\n", text)
		if err != nil {
			break
		}
		if text == "exit" {
			break
		}
	}

	<-done
}

