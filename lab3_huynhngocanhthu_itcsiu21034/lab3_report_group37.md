# Lab 3 report
**Tags:** TCP
**Group:** 37
**Student 1:** Huỳnh Ngọc Anh Thư - ITCSIU21034
**Student 2:** Nguyễn Lập Thuận - ITCSIU22279

---

## Introduction
This report documents the implementation of Lab 3: Go Network Programming. The lab covers TCP and UDP protocols, performance benchmarking, and custom protocol design.

---

## Part 1: TCP Basics

### 1.1 TCP Echo Server & Client
This task demonstrates a basic reliable connection where the server echoes back the client's message in uppercase.

- **Files:**
    - [tcp_server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/tcp_server.go)
    - [tcp_client.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/tcp_client.go)

#### Code Snippet (Server Handling)
```go
func handleTCPConnection(conn net.Conn) {
    defer conn.Close()
    scanner := bufio.NewScanner(conn)
    for scanner.Scan() {
        message := scanner.Text()
        response := strings.ToUpper(message) + "\n"
        conn.Write([]byte(response))
    }
}
```

#### Explanation & Logic Flow
1. **Server Initialization**: The server uses `net.Listen("tcp", ":8080")` to wait for incoming connections.
2. **Handling Connections**: For every connection, a new goroutine is spawned to handle the client independently.
3. **Communication Loop**: The server reads messages line-by-line using `bufio.Scanner`, converts them to uppercase, and writes them back to the socket.
4. **Reliability**: TCP ensures that data is delivered in the correct order without loss.

---

### 1.2 TCP Chat Room
A multi-user chat server that broadcasts messages to all connected participants.

- **Files:**
    - [server/main.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/chat/server/main.go)
    - [client/main.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/chat/client/main.go)

#### Logic Flow Diagram
```mermaid
sequenceDiagram
    participant C1 as Client 1
    participant S as Chat Server
    participant C2 as Client 2
    C1->>S: Join (Username)
    S-->>C2: Broadcast: C1 Joined
    C1->>S: Message: "Hello"
    S-->>C2: Broadcast: [C1]: Hello
    C1->>S: "exit"
    S-->>C2: Broadcast: C1 Left
```

#### Explanation
- **Concurrency Control**: A `sync.Mutex` protects the shared map of clients (`map[net.Conn]string`) to prevent race conditions when multiple users join or leave simultaneously.
- **Broadcasting**: The `broadcast` function iterates through all active connections and writes the message, skipping the sender if necessary.
- **Client Side**: Uses two goroutines: one for reading user input (stdin) and one for listening to server messages.

---

### 1.3 TCP File Transfer
Reliable file transfer system that handles metadata and raw binary data.

- **Files:**
    - [server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/filetransfer/server.go)
    - [client.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part1-tcp/filetransfer/client.go)

#### Code Snippet (Client Send Logic)
```go
// Send metadata
fmt.Fprintf(conn, "%s:%d\n", filepath.Base(filename), total)
// Send file in 1024 byte chunks
buf := make([]byte, 1024)
for {
    n, _ := file.Read(buf)
    conn.Write(buf[:n])
}
```

#### Logic Flow
1. **Handshake**: The client sends a metadata line containing the filename and size.
2. **Streaming**: The file is read from disk and written to the network in 1KB chunks to manage memory efficiently.
3. **Verification**: The server tracks the number of bytes received using `io.CopyN`. Once finished, it sends an "OK" confirmation.

---

## Part 2: UDP Basics

### 2.1 UDP Ping Monitor
Measuring server availability and Round Trip Time (RTT).

- **Files:**
    - [server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part2-udp/ping/server.go)
    - [monitor.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part2-udp/ping/monitor.go)

#### Explanation
- **Connectionless**: Unlike TCP, UDP doesn't establish a session. It sends "PING" packets and waits for "PONG".
- **Timeout Handling**: `conn.SetReadDeadline` is critical here. If a server doesn't respond within 500ms, the monitor marks it as "Timeout" without blocking.
- **Conccurency**: All servers are pinged in parallel using goroutines and the results are collected via a channel.

---

### 2.2 UDP Discovery Service
Automatic device detection on a local network using broadcasting.

- **Files:**
    - [server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part2-udp/discovery/server.go)
    - [client.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part2-udp/discovery/client.go)

#### Logic Flow
- **Broadcast**: The client sends a "DISCOVER" message to `255.255.255.255:8083`.
- **Response**: Any server listening on that port replies with its service name and IP.
- **OS Specifics**: On macOS, `syscall.SO_BROADCAST` must be enabled manually on the socket using `SetsockoptInt`.

---

## Part 3: Performance Comparison
Benchmarking TCP (Reliable/Slow) vs UDP (Unreliable/Fast).

- **Files:**
    - [main.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part3-perf/main.go)
    - [tcp.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part3-perf/tcp.go)
    - [udp.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part3-perf/udp.go)

#### Findings
- UDP consistently outperforms TCP by **70% - 75%** because it skips the 3-way handshake and acknowledgment overhead.
- However, for large data (1MB+), UDP requires manual chunking and packet management to avoid fragmentation issues.

---

## Part 4: Hybrid Chat System
A production-inspired server using TCP for reliable messages and UDP for real-time status updates (e.g., "User is typing...").

- **Files:**
    - [server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part4-hybrid/server.go)

#### Logic Flow
```mermaid
graph TD
    A[Client] -->|TCP :9000| B(Messages & History)
    A -->|UDP :9001| C(Typing Status)
    B --> D[Message Database - last 100]
    C --> E[Status Tracker]
```

- **Protocol Choice**: TCP ensures no message is lost. UDP is used for status because if a "typing" packet is lost, it doesn't matter much; the next one will soon arrive.
- **Sliding Window**: The server maintains exactly 100 messages in memory using a `slice` and `copy` logic.

---

## Part 5: Custom Bonus Protocol
A binary protocol frame for a game-like synchronized state.

- **Files:**
    - [protocol.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part5-bonus/protocol.go)
    - [server.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab3_huynhngocanhthu_itcsiu21034/part5-bonus/server.go)

#### Frame Format
| Type (1 Byte) | Length (2 Bytes) | Payload (N Bytes) |
|---|---|---|
| 0x01 (JOIN) | BigEndian Uint16 | Username data |

#### Logic
- **Efficient Parsing**: Instead of strings, the server reads the first 3 bytes to know exactly how many more bytes to read. This is extremely efficient and used in high-performance systems like HTTP/2 or gaming backends.