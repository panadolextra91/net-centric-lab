Tổng Quan

- Ngôn ngữ: Go (net package).
- Mục tiêu: Hoàn thành lần lượt các phần TCP → UDP → So sánh hiệu năng → Hybrid chat (bắt buộc) → Bonus tùy chọn.
- Chiến lược:
  - Mỗi task xây dựng dưới dạng module nhỏ, chạy độc lập.
  - Ưu tiên code an toàn: defer Close, timeout, partial read, tránh leak goroutine.
  - Kiểm thử tích cực bằng nhiều terminal (server + nhiều client).
Cấu Trúc Thư Mục

- lab3_huynhngocanhthu_itcsiu21034/
  - go.mod
  - README (tùy chọn mô tả cách chạy)
  - part1-tcp/
    - tcp_server.go (echo)
    - tcp_client.go (echo)
    - chat/
      - server/ (startChatServer, ChatRoom)
      - client/ (chatRoomClient)
    - filetransfer/
      - server.go (fileTransferServer)
      - client.go (sendFile)
  - part2-udp/
    - udp_server.go (echo)
    - udp_client.go (echo)
    - ping/
      - server.go (pingServer)
      - monitor.go (pingMonitor)
    - discovery/
      - server.go (discoveryServer)
      - client.go (discoverServices)
  - part3-perf/
    - tcp.go (tcpServer, tcpTransferTest)
    - udp.go (udpServer, udpTransferTest)
    - main.go (runPerformanceTest)
  - part4-hybrid/
    - server.go (HybridChatServer: TCP+UDP)
  - part5-bonus/
    - protocol.go (encode/decode)
    - server.go (gameServer)
    - client.go (gameClient)
Lưu ý: tên file có thể tinh gọn tùy ý, nhưng nên giữ tách bạch giữa các task để chạy độc lập.

Thiết Lập Dự Án

- Khởi tạo module:
  - Dùng thư mục lab3_huynhngocanhthu_itcsiu21034
  - go mod init lab3_huynhngocanhthu_itcsiu21034
- Phiên bản Go: dùng bản hiện có trong môi trường (đi kèm module).
Kế Hoạch Theo Phần

- Tham chiếu: Phần TCP mẫu và Task 1.1 trong lab3.txt:L22-L228
1. Part 1 — TCP
- 1.0 Mẫu Echo:
  
  - Tạo tcp_server.go và tcp_client.go theo mẫu để đảm bảo môi trường/Go net hoạt động.
  - Chạy 2 terminal: server và client. So sánh với “Expected Output”.
- 1.1 TCP Chat Room Server [Task 1.1, 15đ]
  
  - Server:
    - ChatRoom: map[net.Conn]string + sync.Mutex, broadcast trừ sender.
    - startChatServer lắng nghe :9000, Accept và go handleChatClient.
  - Client:
    - Gửi username khi kết nối, goroutine đọc từ server, goroutine đọc stdin gửi lên.
    - “exit” → đóng kết nối, server broadcast left.
  - Định dạng: [Username]: Message. Thông báo join/leave.
  - Kiểm thử: 2–3 client; đúng format; đúng broadcast; disconnection sạch.
  - Tham chiếu: lab3.txt:L152-L228
- 1.2 TCP File Transfer [Task 1.2, 15đ]
  
  - Server :8081, nhận “FILENAME:filesize\n”, tạo ./received, đọc file theo chunk 1KB đến đủ size, xác nhận.
  - Client: mở file, gửi metadata + chunk 1024 bytes, in tiến độ, chờ xác nhận.
  - Kiểm thử: file nhỏ và file lớn; xác thực kích thước và nội dung.
  - Tham chiếu: lab3.txt:L257-L332
- Tham chiếu: Phần UDP mẫu và Task 2 trong lab3.txt:L332-L446
2. Part 2 — UDP
- 2.0 Mẫu UDP Echo:
  
  - Tạo udp_server.go và udp_client.go theo mẫu, xác minh send/receive ACK.
- 2.1 UDP Ping Monitor [Task 2.1, 15đ]
  
  - Server: pingServer(port, serverID) trả “PONG <server_id> <timestamp>”.
  - Client: pingMonitor ping concurrent nhiều servers, SetReadDeadline, đo RTT, status online/timeout, lặp mỗi 2s.
  - In bảng kết quả + thống kê trung bình.
  - Kiểm thử: 2–3 server, cố tình một server không chạy để test timeout.
  - Tham chiếu: lab3.txt:L447-L507
- 2.2 UDP Discovery Service [Task 2.2, 15đ]
  
  - Server: discoveryServer lắng nghe 8083, nhận “DISCOVER”, trả “SERVICE:<name>:<address>:<port>”.
  - Client: broadcast “DISCOVER” đến 255.255.255.255:8083, thu responses 3s, parse strings.Split.
  - Hiển thị bảng dịch vụ.
  - Kiểm thử: chạy nhiều server dịch vụ (web, db giả lập), kiểm tra thu đủ phản hồi.
  - Tham chiếu: lab3.txt:L531-L611
- Tham chiếu: Phần so sánh TCP/UDP trong lab3.txt:L612-L718
3. Part 3 — TCP vs UDP Performance [Task 3.1, 15đ]
- Server TCP/UDP: nhận data với kích thước cấu hình, gửi acknowledge; dùng cổng tách biệt (ví dụ 9101/9102).
- Client:
  
  - tcpTransferTest/udpTransferTest: gửi buffer dataSize, đo time.Now trước/sau.
  - runPerformanceTest: data sizes 1KB/10KB/100KB/1MB, mỗi size chạy 5 lần, tính trung bình, in bảng so sánh và % chênh lệch.
- Kiểm thử: số liệu tương đối (UDP nhanh hơn), có thể khác số tuyệt đối.
- Tham chiếu: lab3.txt:L630-L718
- Tham chiếu: Hybrid chat trong lab3.txt:L719-L860
4. Part 4 — Hybrid Chat (Bắt buộc) [Task 4.1, 15đ]
- Kiến trúc:
  
  - TCP :9000 cho message; UDP :9001 cho status.
  - HybridChatServer: quản lý tcpClients, messageHistory (circular buffer 100), userStatuses.
- Logic:
  
  - TCP: nhận “MSG:<username>:<message>”, add history, broadcast.
  - UDP: nhận “STATUS:<username>:<typing|online|away>”, cập nhật trạng thái, broadcast status đến các client (qua UDP).
  - RWMutex cho truy cập đồng thời.
- Đồng bộ:
  
  - Goroutines riêng cho listener TCP/UDP; dùng channel nếu cần phát sự kiện.
 - Kiểm thử: 2 client; gửi tin nhắn; status typing/online/away; yêu cầu “HISTORY:<count>” nếu hiện thực; kiểm tra giới hạn 100 messages.
- Tham chiếu: lab3.txt:L732-L860
- Tham chiếu: Bonus protocol trong lab3.txt:L860-L969
5. Part 5 — Bonus: Custom Protocol (Tùy chọn) [Task 5.1, +10đ]
- Định dạng [TYPE][LENGTH][PAYLOAD], LENGTH 2 bytes big endian.
- encodeMessage/decodeMessage: kiểm tra dữ liệu, trả lỗi nếu thiếu.
- GameServer:
  - Bản đồ players; goroutine broadcastGameState mỗi 100ms.
  - Xử lý JOIN/MOVE/CHAT/LEAVE; gửi PLAYER_LIST/GAME_STATE định kỳ.
- Kiểm thử: 2 client giả lập; quan sát cập nhật state/nhắn chat.
Kiểm Thử & Chạy

- Mỗi server chạy terminal riêng, client ở terminal khác:
  - go run part1-tcp/tcp_server.go
  - go run part1-tcp/tcp_client.go
- Chat Room: mở ≥2 client, gửi tin nhắn qua lại, thử “exit”.
- File Transfer: gửi file nhỏ/lớn, đối chiếu checksum (optional).
- UDP Ping: chạy 2–3 server, monitor 2s/lần, quan sát RTT/timeout.
- Discovery: chạy nhiều discoveryServer, chạy discoverServices thu kết quả 3s.
- Perf: chạy runPerformanceTest, xác minh bảng kết quả hợp lý.
- Hybrid: chạy server, mở 2 client gửi MSG và STATUS, quan sát lịch sử và status.
Tiêu Chí Chấm Điểm & Checklist

- Điểm bài tập: lab3.txt:L969-L983
- Checklist quan trọng: lab3.txt:L984-L996
  - Server chạy không lỗi; client kết nối; gửi/nhận đúng; nhiều client đồng thời; xử lý ngắt kết nối; không leak goroutine; timeout đúng.
- Tránh lỗi phổ biến: lab3.txt:L995-L1035
  - Luôn defer Close; SetReadDeadline; xử lý partial read; giới hạn kích thước UDP.
Tiến Độ/Ưu Tiên (Gợi ý 2.5 giờ)

- (Tuỳ chọn nội bộ nhóm; không bắt buộc trong lab3.txt)
Lưu Ý Kỹ Thuật

- Đồng thời:
  - TCP: handle client trong goroutine; bảo vệ shared state bằng Mutex/RWMutex.
  - UDP: dùng deadline để tránh block vô hạn.
- I/O:
  - Với TCP, đọc theo dòng (Scanner) cho chat; với file transfer dùng io.Copy/loop chunk 1KB, xác nhận theo tổng byte.
- Định dạng thông điệp:
  - Rõ ràng, parse đúng (strings.Split cho discovery; prefix MSG:/STATUS: cho hybrid).
- Hiệu năng:
  - UDP payload nhỏ, tránh fragmentation; tránh cấp phát lại buffer trong vòng lặp nóng.
- Logging ngắn gọn giúp debug tình huống nhiều client.
