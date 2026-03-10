package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
)

func sendFile(filename string, serverAddr string) error {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()

	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}
	total := info.Size()

	fmt.Println("Connected to server")
	fmt.Printf("Sending file: %s\n", filepath.Base(filename))

	_, err = fmt.Fprintf(conn, "%s:%d\n", filepath.Base(filename), total)
	if err != nil {
		return fmt.Errorf("send metadata: %w", err)
	}

	buf := make([]byte, 1024)
	var sent int64
	for {
		n, rErr := file.Read(buf)
		if n > 0 {
			wn, wErr := conn.Write(buf[:n])
			if wErr != nil {
				return fmt.Errorf("send data: %w", wErr)
			}
			sent += int64(wn)
			pct := float64(sent) * 100 / float64(total)
			fmt.Printf("\rSent: %d/%d bytes (%.2f%%)", sent, total, pct)
		}
		if rErr != nil {
			if rErr == io.EOF {
				break
			}
			return fmt.Errorf("read file: %w", rErr)
		}
	}
	fmt.Println()

	confirm, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		return fmt.Errorf("read confirmation: %w", err)
	}
	if confirm == "OK\n" {
		fmt.Println("OK: File transferred successfully!")
		return nil
	}
	return fmt.Errorf("server response: %q", confirm)
}

func main() {
	fileFlag := flag.String("file", "", "path to file to send")
	addrFlag := flag.String("addr", "localhost:8081", "server address host:port")
	flag.Parse()

	if *fileFlag == "" {
		fmt.Println("Usage: go run client.go --file path/to/file --addr localhost:8081")
		os.Exit(2)
	}

	if err := sendFile(*fileFlag, *addrFlag); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
