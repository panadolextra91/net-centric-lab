# Tài Liệu Giải Thích Chi Tiết Lab 3 - Go Network Programming

Tài liệu này được biên soạn để hỗ trợ việc thuyết trình và giải thích chuyên sâu về các thành phần đã thực hiện trong Lab 3.

---

## 1. Tổng Quan Về Kiến Trúc Lab
Lab 3 tập trung vào việc xây dựng các ứng dụng mạng sử dụng hai giao thức cốt lõi là **TCP** (Tin cậy) và **UDP** (Tốc độ). 

### Các Thành Phần Chính:
- **Part 1 (TCP):** Tập trung vào tính tin cậy (Echo, Chat, Truyền file).
- **Part 2 (UDP):** Tập trung vào sự gọn nhẹ (Ping, Khám phá dịch vụ).
- **Part 3 (Hiệu Năng):** Đo lường sự khác biệt thực tế giữa TCP và UDP.
- **Part 4 (Hybrid):** Kết hợp cả hai để tối ưu hóa ứng dụng (như Zalo/Messenger).
- **Part 5 (Bonus):** Xây dựng giao thức nhị phân (Binary Protocol) cho Game.

---

## 2. Giải Thích Chi Tiết Các Task

### Task 1.1: Multi-user Chat Room (TCP)
**Mục tiêu:** Cho phép nhiều người vào phòng chat, gửi tin nhắn và thấy tin nhắn của người khác.

**Cơ chế Go xử lý:**
- **Goroutine:** Mỗi khi một Client kết nối, Server dùng `go handleChatClient`. Điều này cho phép Server phục vụ hàng ngàn người cùng lúc mà không bị đứng (Blocking).
- **Concurrency Security (Mutex):** Vì nhiều Goroutine cùng truy cập vào danh sách client (`map`), chúng ta sử dụng `sync.Mutex` để "khóa" danh sách lại khi có người thêm/xóa, tránh gây lỗi crash chương trình (Race Condition).
- **Logic Broadcast:** Khi A gửi tin, Server sẽ lặp qua danh sách `map` và ghi dữ liệu vào Socket của B, C, D...

### Task 1.2: File Transfer (TCP)
**Mục tiêu:** Gửi file dung lượng lớn qua mạng một cách an toàn.

**Điểm đặc biệt trong Code:**
- **Metadata:** Trước khi gửi file, Client gửi một dòng văn bản dạng `tên_file:dung_lượng\n`. Server sẽ đọc dòng này trước để biết file sắp tới tên gì và nặng bao nhiêu.
- **Chunk-based Streaming:** Chúng ta không load cả file vào RAM (sẽ làm cháy RAM nếu file nặng 4GB). Thay vào đó, Code chia nhỏ file thành từng mảnh **1KB** để gửi dần.
- **io.CopyN:** Server sử dụng hàm này để đảm bảo nó chỉ đọc đúng số Byte đã thỏa thuận ban đầu, không đọc thừa hay thiếu.

### Task 2.1: UDP Ping Monitor
**Mục tiêu:** Kiểm tra máy chủ còn sống không (Status: Online/Timeout).

**Cơ chế xử lý:**
- **Connectionless:** UDP không bắt tay (handshake). Client cứ thế "ném" gói tin PING đi.
- **SetReadDeadline:** Đây là điểm quan trọng nhất. Vì UDP không đảm bảo gói tin sẽ tới, nếu Server chết, Client sẽ chờ mãi mãi. `SetReadDeadline` thiết lập một "đồng hồ hẹn giờ" (VD: 500ms). Nếu sau 500ms không thấy hồi âm, chương trình sẽ tự động báo "Timeout" và tiếp tục làm việc khác.

### Task 2.2: UDP Discovery Service
**Mục tiêu:** Tự động tìm thấy các dịch vụ trong mạng nội bộ (giống như điện thoại tìm thấy máy in/Tivi).

**Logic Flow:**
1. Client gửi một tin nhắn đến địa chỉ đặc biệt `255.255.255.255`. Gói tin này sẽ "bay" đến tất cả các máy trong mạng.
2. Tất cả các Server đang chạy sẽ nhận được và trả lời IP/Port của mình.
3. Client thu thập tất cả câu trả lời và hiện thành bảng.

### Task 4.1: Hybrid Chat Server
**Mục tiêu:** Mô phỏng ứng dụng chat chuyên nghiệp.

**Kiến trúc:**
- **TCP (Cổng 9000):** Dùng để gửi tin nhắn chính và lịch sử (History). Vì tin nhắn không được phép mất hoặc sai thứ tự.
- **UDP (Cổng 9001):** Dùng để gửi trạng thái "đang gõ..." hoặc "away". Những thông tin này cần tốc độ nhanh, và nếu mất một gói tin thì cũng không sao vì gói tin sau sẽ cập nhật lại ngay.

---

## 3. Tại sao chọn Go cho bài Lab này?
Khi trình bày với giảng viên, có thể nhấn mạnh 3 điểm mạnh của Go trong lập trình mạng:
1. **Goroutines:** Cực nhẹ (chỉ tốn vài KB RAM), giúp Server xử lý song song cực tốt.
2. **Standard Library:** Thư viện `net` của Go rất mạnh, gần như không cần dùng thêm thư viện bên ngoài.
3. **Static Typing & Safety:** Giúp tránh được các lỗi về bộ nhớ (Buffer Overflow) thường gặp khi lập trình mạng bằng C/C++.

---

## 4. Các câu hỏi giảng viên có thể hỏi và cách trả lời:
- **Hỏi:** Tại sao UDP nhanh hơn TCP?
  - **Trả lời:** Vì UDP không tốn thời gian "bắt tay" 3 bước (SYN-ACK) và không cần gửi gói tin xác nhận (ACK) cho mỗi mảnh dữ liệu được gửi đi.
- **Hỏi:** Mutex dùng để làm gì trong Chat Server?
  - **Trả lời:** Để tránh việc hai tiến trình con (Goroutines) cùng sửa đổi danh sách Client tại một thời điểm, dẫn đến hỏng cấu trúc dữ liệu của Map.
- **Hỏi:** Làm sao để hạn chế lịch sử chat chỉ 100 tin?
  - **Trả lời:** Trong Code sử dụng kỹ thuật "Sliding Window". Nếu mảng đã đạt 100, ta sẽ dùng lệnh `copy` để đẩy các tin cũ ra và chèn tin mới vào cuối.
