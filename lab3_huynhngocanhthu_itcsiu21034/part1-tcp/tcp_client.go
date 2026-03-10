package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		fmt.Println("Error connecting:", err)
		return
	}
	defer conn.Close()

	fmt.Println("Connected to server!")
	fmt.Println("Type messages (type 'quit' to exit):")

	in := bufio.NewScanner(os.Stdin)
	reader := bufio.NewReader(conn)

	for in.Scan() {
		message := in.Text()
		if message == "quit" {
			break
		}

		_, err = fmt.Fprintf(conn, "%s\n", message)
		if err != nil {
			fmt.Println("Error sending:", err)
			break
		}

		response, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Error reading response:", err)
			break
		}

		fmt.Printf("Server response: %s", response)
	}
}

