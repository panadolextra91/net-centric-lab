# Hướng Dẫn Giải Thích & Chạy Lab 2 - Go Concurrency

Tài liệu này giải thích chi tiết các thành phần trong file `main.go`, bám sát yêu cầu của Lab 2 và cung cấp hướng dẫn chạy chương trình để đạt kết quả như mong đợi.

---

## 🛠 Cách Chạy Chương Trình
Chương trình được thiết kế theo dạng module hóa, sử dụng cờ lệnh `-task` để chạy riêng lẻ từng bài tập.

| Bài Tập | Lệnh Chạy | Ý Nghĩa |
| :--- | :--- | :--- |
| **Tất cả** | `go run main.go -task all` | Chạy toàn bộ Lab từ Task 1.1 đến 5.2 |
| **Task 1.1** | `go run main.go -task 1.1` | Chạy 3 bộ đếm (Counters) đồng thời |
| **Task 1.2** | `go run main.go -task 1.2` | Giả lập tải dữ liệu từ 4 Website |
| **Task 2.1** | `go run main.go -task 2.1` | Tính toán song song sử dụng Channel |
| **Task 2.2** | `go run main.go -task 2.2` | Mô phỏng Hàng đợi tin nhắn (Message Queue) |
| **Task 3.1** | `go run main.go -task 3.1` | Trình tải tập tin sử dụng WaitGroup |
| **Task 3.2** | `go run main.go -task 3.2` | Bộ xử lý số học đồng thời (Bonus) |
| **Task 4.1** | `go run main.go -task 4.1` | Cuộc đua tìm kiếm dữ liệu (Select/Race) |
| **Task 5.1/5.2** | `go run main.go -task 5.1` | Mô phỏng hoạt động Thư viện (Full stats) |

---

## 📖 Giải Thích Chi Tiết Từng Task

### Phần 1: Goroutines Cơ Bản

#### Task 1.1: Three Counters
- **Mục tiêu:** Khởi chạy 3 bộ đếm độc lập cùng lúc.
- **Code Snippet:**
```go
func counter(name string, max int, wg *sync.WaitGroup) {
    defer wg.Done()
    for i := 1; i <= max; i++ {
        fmt.Printf("Counter %s: %d\n", name, i)
        time.Sleep(200 * time.Millisecond)
    }
}
// Cách khởi chạy:
wg.Add(3)
go counter("A", 3, &wg)
go counter("B", 4, &wg)
go counter("C", 5, &wg)
wg.Wait()
```
- **Giải thích kĩ thuật:** 
    - Sử dụng từ khóa `go` để tạo các Goroutine chạy song song.
    - Dùng `sync.WaitGroup` để đồng bộ hóa, đảm bảo hàm `main` chờ tất cả các bộ đếm hoàn thành trước khi kết thúc chương trình.

#### Task 1.2: Website Fetcher
- **Mục tiêu:** Giả lập tải dữ liệu đồng thời từ nhiều nguồn với độ trễ khác nhau.
- **Code Snippet:**
```go
results := make(chan string, len(sites))
for _, s := range sites {
    go fetchWebsite(s.name, s.delayMs, results, &wg)
}
```
- **Giải thích:** 
    - Kết quả tải dữ liệu được truyền về qua một **Buffered Channel** giúp tránh tình trạng nghẽn (blocking) khi nhiều luồng cùng gửi dữ liệu về một lúc.

---

### Phần 2: Channels - Truyền dữ liệu

#### Task 2.1: Concurrent Calculator
- **Mục tiêu:** Tính Tổng và Trung bình cộng trên cùng một tập dữ liệu đồng thời.
- **Code Snippet:**
```go
sumCh := make(chan int)
avgCh := make(chan float64)
go calculateSum(numbers, sumCh)
go calculateAverage(numbers, avgCh)
sum := <-sumCh
avg := <-avgCh
```
- **Giải thích:** Sử dụng 2 Channel riêng biệt (`sumCh` và `avgCh`) để đảm bảo tính toàn vẹn và kiểu dữ liệu cho từng loại kết quả trả về. Việc nhận dữ liệu (`<-`) sẽ block cho đến khi kết quả sẵn sàng.

#### Task 2.2: Message Queue
- **Mục tiêu:** Mô phỏng nhiều người gửi (Producers) đẩy dữ liệu vào một hàng đợi duy nhất.
- **Code Snippet:**
```go
messages := make(chan string, 10) // Buffered
for _, p := range producers {
    go sender(p.name, messages, p.count, &wg)
}
```
- **Kỹ thuật:** Sử dụng Channel có bộ đệm (capacity 10) để tối ưu hóa hiệu năng, cho phép các người gửi không bị chặn khi hàng đợi chưa đầy.

---

### Phần 3: WaitGroup - Đồng bộ hóa

#### Task 3.1: File Downloader
- **Mục tiêu:** Tải 5 tập tin cùng lúc.
- **Code Snippet:**
```go
func downloadFile(filename string, sizeMB int, wg *sync.WaitGroup) {
    defer wg.Done()
    fmt.Printf("Downloading %s (%dMB)...\n", filename, sizeMB)
    time.Sleep(time.Duration(sizeMB*100) * time.Millisecond)
    fmt.Printf("✓ %s complete!\n", filename)
}
```
- **Giải thích:** Sử dụng `wg.Add()` khi bắt đầu một tiến trình và `wg.Done()` (thông qua `defer`) khi kết thúc. Lệnh `wg.Wait()` đảm bảo sự chính xác tuyệt đối về thời điểm hoàn thành của toàn bộ lô công việc.

#### Task 3.2: Number Processor (Bonus)
- **Code Snippet:**
```go
go func() {
    wg.Wait()
    close(evenCh)
    close(oddCh)
    close(squareCh)
}()
```
- **Giải thích:** Triển khai 3 Worker xử lý các logic khác nhau. Một Goroutine phụ được sử dụng để đóng các Channel sau khi hoàn thành công việc, giúp vòng lặp của người nhận kết thúc mà không bị treo.

---

### Phần 4: Select - Đa nhiệm Channel

#### Task 4.1: Search Race
- **Mục tiêu:** Lấy kết quả nhanh nhất từ hai công cụ tìm kiếm.
- **Code Snippet:**
```go
select {
case result := <-chA:
    fmt.Printf("Engine A won!\n")
case result := <-chB:
    fmt.Printf("Engine B won!\n")
case <-time.After(1 * time.Second):
    fmt.Println("Search timeout")
}
```
- **Giải thích:** Cấu trúc `select` cho phép theo dõi nhiều Channel cùng lúc. Ngoài ra, việc bổ sung `time.After` đóng vai trò là cơ chế **Timeout**, bảo vệ hệ thống khỏi việc treo vô hạn.

---

### Phần 5: Mô Phỏng Thư Viện (Hệ thống thực tế)

#### Task 5.1 & 5.2: Library Simulation
- **Mục tiêu:** Mô phỏng quản lý 30 chỗ ngồi cho 100 sinh viên.
- **Code Snippet (Semaphore Pattern):**
```go
library := make(chan bool, 30) // Capacity = Seats
library <- true // Chiếm chỗ (Vào thư viện)
time.Sleep(...) // Học bài
<-library // Trả chỗ (Rời thư viện)
```
- **Code Snippet (Stats Protection):**
```go
stats.mu.Lock()
stats.TotalStudents++
stats.mu.Unlock()
```
- **Kỹ thuật cốt lõi:**
    - **Semaphore:** Sử dụng Channel buffered để giới hạn tài nguyên.
    - **Mutex:** Sử dụng `sync.Mutex` để ngăn chặn lỗi **Race Condition** khi nhiều Goroutine cùng cập nhật dữ liệu thống kê. Hệ thống có thể báo cáo: Giờ cao điểm, giờ thấp điểm, và thời gian chờ trung bình.

---

## 💡 Câu hỏi thường gặp dành cho Giảng viên:
- **Tại sao dùng WaitGroup thay vì time.Sleep?**
  - Trả lời: `time.Sleep` chỉ là phỏng đoán. `WaitGroup` cung cấp cơ chế phản hồi xác nhận từ tiến trình con, giúp chương trình chạy chính xác hơn.
- **Ưu điểm của Buffered Channel trong Task 2.2?**
  - Trả lời: Nó cho phép "Producer" tiếp tục làm việc mà không bị dừng lại chờ "Consumer" nếu hàng đợi vẫn còn chỗ trống.
