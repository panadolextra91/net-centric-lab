package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func fileTransferServer() {
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		fmt.Println("Error starting server:", err)
		return
	}
	defer listener.Close()

	fmt.Println("File Transfer Server listening on :8081")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}
		go handleFileTransfer(conn)
	}
}

func handleFileTransfer(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Client connected")

	reader := bufio.NewReader(conn)
	metaLine, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading metadata:", err)
		return
	}
	metaLine = strings.TrimSpace(metaLine)
	parts := strings.SplitN(metaLine, ":", 2)
	if len(parts) != 2 {
		fmt.Println("Invalid metadata format")
		return
	}

	filename := filepath.Base(parts[0])
	size, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || size < 0 {
		fmt.Println("Invalid filesize")
		return
	}

	_ = os.MkdirAll("./received", 0o755)
	outPath := filepath.Join("./received", filename)
	outFile, err := os.Create(outPath)
	if err != nil {
		fmt.Println("Error creating file:", err)
		return
	}
	defer outFile.Close()

	fmt.Printf("Receiving file: %s (%d bytes)\n", filename, size)

	written, err := io.CopyN(outFile, reader, size)
	if err != nil {
		fmt.Println("Error receiving file:", err)
		return
	}
	if written != size {
		fmt.Println("Error: incomplete transfer")
		return
	}

	_, _ = conn.Write([]byte("OK\n"))
	fmt.Printf("File saved successfully to %s\n", outPath)
}

func main() {
	fileTransferServer()
}

