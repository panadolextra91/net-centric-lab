package main

import (
	"fmt"
	"net"
	"time"
)

func udpServer(port string, dataSize int, stop <-chan struct{}) {
	addr, err := net.ResolveUDPAddr("udp", port)
	if err != nil {
		fmt.Println("UDP server resolve error:", err)
		return
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("UDP server listen error:", err)
		return
	}
	defer conn.Close()

	type counter struct {
		total int
		last  time.Time
	}
	received := make(map[string]*counter)

	buffer := make([]byte, 65535)
	for {
		_ = conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				select {
				case <-stop:
					return
				default:
					continue
				}
			}
			continue
		}

		key := clientAddr.String()
		c := received[key]
		if c == nil {
			c = &counter{}
			received[key] = c
		}
		c.total += n
		c.last = time.Now()

		if c.total >= dataSize {
			_, _ = conn.WriteToUDP([]byte("OK"), clientAddr)
			delete(received, key)
		}
	}
}

func udpTransferTest(serverAddr string, dataSize int) (durationNs int64, err error) {
	addr, err := net.ResolveUDPAddr("udp", serverAddr)
	if err != nil {
		return 0, err
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return 0, err
	}
	defer conn.Close()

	payload := make([]byte, dataSize)
	start := nowNs()

	const chunkSize = 60 * 1024 // keep packets under ~64KB
	for sent := 0; sent < dataSize; {
		end := sent + chunkSize
		if end > dataSize {
			end = dataSize
		}
		_, err = conn.Write(payload[sent:end])
		if err != nil {
			return 0, err
		}
		sent = end
	}

	ack := make([]byte, 2)
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, err = conn.Read(ack)
	if err != nil {
		return 0, err
	}

	return nowNs() - start, nil
}
