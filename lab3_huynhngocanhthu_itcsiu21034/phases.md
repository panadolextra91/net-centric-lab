# Lab 3 – Phased Implementation Plan (Go Network Programming)

## Phase 0 — Chuẩn Bị & Thiết Lập
- Tạo module trong thư mục: `lab3_huynhngocanhthu_itcsiu21034`
- Khởi tạo: `go mod init lab3_huynhngocanhthu_itcsiu21034`
- Tạo khung thư mục con theo kế hoạch:
  - `part1-tcp/{tcp_server.go,tcp_client.go,chat/,filetransfer/}`
  - `part2-udp/{udp_server.go,udp_client.go,ping/,discovery/}`
  - `part3-perf/{tcp.go,udp.go,main.go}`
  - `part4-hybrid/server.go`
  - `part5-bonus/{protocol.go,server.go,client.go}`
- Mục tiêu: Bảo đảm môi trường biên dịch/chạy Go ổn định trước khi vào bài.

## Phase 1 — TCP

### Phase 1.0 — TCP Echo Mẫu
- Viết `part1-tcp/tcp_server.go` và `part1-tcp/tcp_client.go` theo mẫu.
- Chạy 2 terminal để xác minh echo và “Expected Output”.
- Tiêu chí hoàn thành: client gửi/nhận đúng; server log nhận dữ liệu.

### Phase 1.1 — TCP Chat Room Server (Task 1.1)
- Server:
  - Cấu trúc `ChatRoom` với `map[net.Conn]string` và `sync.Mutex`.
  - `startChatServer` lắng nghe `:9000`, `Accept` và `go handleChatClient`.
  - `broadcast` đến tất cả client trừ sender; xử lý join/leave.
- Client:
  - Kết nối, gửi username khi vào.
  - Goroutine đọc server + goroutine đọc stdin, “exit” để thoát.
- Định dạng: `[Username]: Message`; Thông báo `*** joined/left ***`.
- Tiêu chí: ≥2 client nhận được broadcast; rời phòng sạch sẽ.

### Phase 1.2 — TCP File Transfer (Task 1.2)
- Server `:8081`:
  - Nhận `FILENAME:filesize\n`, tạo `./received`, nhận file theo chunk 1KB.
  - Lưu file, gửi xác nhận.
- Client:
  - Mở file, gửi metadata + dữ liệu, hiển thị tiến độ, chờ xác nhận.
- Tiêu chí: Nội dung file nhận trùng bản gốc; tiến độ hiển thị đúng.

## Phase 2 — UDP

### Phase 2.0 — UDP Echo Mẫu
- Viết `part2-udp/udp_server.go` và `part2-udp/udp_client.go` theo mẫu.
- Tiêu chí: Gửi “Hello/UDP/World”, nhận “ACK: …”.

### Phase 2.1 — UDP Ping Monitor (Task 2.1)
- Server `pingServer(port, serverID)`:
  - Lắng nghe UDP, phản hồi `PONG <server_id> <timestamp>`.
- Client `pingMonitor(servers)`:
  - Ping đồng thời nhiều server; đo RTT; online/timeout; lặp mỗi 2s.
  - In bảng kết quả và thống kê trung bình.
- Tiêu chí: Thể hiện RTT hợp lý; server down hiển thị timeout.

### Phase 2.2 — UDP Discovery Service (Task 2.2)
- Server `discoveryServer` (UDP `:8083`):
  - Nhận “DISCOVER”, trả `SERVICE:<name>:<address>:<port>`.
- Client `discoverServices()`:
  - Broadcast “DISCOVER” đến `255.255.255.255:8083`, thu phản hồi trong 3s.
  - Parse và hiển thị bảng dịch vụ.
- Tiêu chí: Thu được nhiều dịch vụ; bảng hiển thị đầy đủ.

## Phase 3 — TCP vs UDP Performance (Task 3.1)
- Server:
  - TCP và UDP server nhận dữ liệu kích thước cấu hình, gửi ack.
  - Dùng cổng riêng, ví dụ TCP `:9101`, UDP `:9102`.
- Client:
  - `tcpTransferTest/udpTransferTest` gửi buffer kích thước 1KB, 10KB, 100KB, 1MB.
  - Mỗi kích thước chạy 5 lần, tính trung bình; in bảng so sánh và % chênh lệch.
- Tiêu chí: UDP nhanh hơn TCP trong đa số trường hợp; số liệu hợp lý.

## Phase 4 — Hybrid Chat (Bắt buộc, Task 4.1)
- Kiến trúc:
  - TCP `:9000` cho message; UDP `:9001` cho status.
  - `HybridChatServer`: `tcpClients`, `messageHistory` (circular buffer 100), `userStatuses`; dùng `sync.RWMutex`.
- Xử lý:
  - TCP: nhận `MSG:<username>:<message>`, lưu lịch sử, broadcast đến TCP clients.
  - UDP: nhận `STATUS:<username>:<typing|online|away>`, cập nhật trạng thái, broadcast status qua UDP.
  - Hỗ trợ `HISTORY:<count>` nếu hiện thực.
- Tiêu chí: 2 client tương tác; lịch sử giới hạn 100; trạng thái realtime.

## Phase 5 — Bonus: Custom Protocol (Task 5.1, tùy chọn)
- Định dạng thông điệp: `[TYPE][LENGTH][PAYLOAD]` (LENGTH 2 bytes big endian).
- `encodeMessage/decodeMessage` kiểm tra và báo lỗi nếu thiếu dữ liệu.
- `GameServer`:
  - Quản lý players, xử lý JOIN/MOVE/CHAT/LEAVE.
  - Broadcast `GAME_STATE` mỗi ~100ms; có `PLAYER_LIST`.
- Tiêu chí: 2 client mô phỏng; cập nhật vị trí và chat hiển thị đúng.

## Phase 6 — Kiểm Thử & Chất Lượng
- Checklist:
  - Server chạy không lỗi; client kết nối; gửi/nhận đúng.
  - Nhiều client đồng thời; xử lý ngắt kết nối; không leak goroutine.
  - Đặt timeout hợp lý (SetReadDeadline); luôn `defer Close`.
  - Xử lý partial read (TCP); giới hạn kích thước UDP.
- Cách chạy mẫu:
  - `go run part1-tcp/tcp_server.go` và `go run part1-tcp/tcp_client.go`
  - Chat: mở ≥2 client, gửi tin; thử “exit”.
  - File Transfer: gửi file nhỏ/lớn, đối chiếu nội dung.
  - Ping: chạy ≥2 server, monitor 2s/lần.
  - Discovery: chạy nhiều server dịch vụ, thu kết quả 3s.
  - Perf: chạy `part3-perf/main.go`, xác minh bảng kết quả.
  - Hybrid: chạy server, mở 2 client gửi MSG/STATUS.

## Lưu Ý Kỹ Thuật Chung
- Bảo vệ shared state bằng Mutex/RWMutex; xử lý đồng thời trong goroutine.
- Thiết lập deadline để tránh block vô hạn.
- Tối ưu UDP: payload nhỏ, tránh fragmentation; tái sử dụng buffer nơi phù hợp.
- Log ngắn gọn, hữu ích cho nhiều client.
