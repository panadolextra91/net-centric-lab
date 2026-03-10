package main

import (
	"fmt"
	"io"
	"net"
)

func tcpServer(port string, dataSize int, stop <-chan struct{}) {
	listener, err := net.Listen("tcp", port)
	if err != nil {
		fmt.Println("TCP server listen error:", err)
		return
	}
	defer listener.Close()

	go func() {
		<-stop
		_ = listener.Close()
	}()

	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-stop:
				return
			default:
				continue
			}
		}
		go func(c net.Conn) {
			defer c.Close()
			_, _ = io.CopyN(io.Discard, c, int64(dataSize))
			_, _ = c.Write([]byte("OK"))
		}(conn)
	}
}

func tcpTransferTest(serverAddr string, dataSize int) (durationNs int64, err error) {
	conn, err := net.Dial("tcp", serverAddr)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	payload := make([]byte, dataSize)
	start := nowNs()

	_, err = conn.Write(payload)
	if err != nil {
		return 0, err
	}

	// Help server finish reading exactly dataSize bytes.
	if tcpConn, ok := conn.(*net.TCPConn); ok {
		_ = tcpConn.CloseWrite()
	}

	ack := make([]byte, 2)
	_, err = io.ReadFull(conn, ack)
	if err != nil {
		return 0, err
	}

	return nowNs() - start, nil
}
