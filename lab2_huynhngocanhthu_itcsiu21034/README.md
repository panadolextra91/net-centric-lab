# Go Concurrency Lab 2 - Code Explanation

Tài liệu này giải thích file `main.go` theo góc nhìn thuật toán + kỹ thuật backend/concurrency trong Go:
- Mỗi đoạn code làm gì
- Vì sao làm như vậy
- Lợi ích về độ đúng, hiệu năng, khả năng bảo trì

---

## 1) Mục tiêu của chương trình

Chương trình hiện thực toàn bộ các task trong đề Lab 2:
- Task 1.1: Three Counters
- Task 1.2: Website Fetcher
- Task 2.1: Calculator with Channels
- Task 2.2: Message Queue
- Task 3.1: File Downloader
- Task 3.2: Number Processor
- Task 4.1: Search Race
- Task 5.1: Library Simulation
- Bonus 5.2: Enhanced Library Statistics

Thiết kế theo hướng backend:
- Đồng bộ bằng `sync.WaitGroup` khi cần chờ nhiều goroutine
- Truyền dữ liệu bằng channel có kiểu rõ ràng
- Đóng channel đúng thời điểm để tránh deadlock/hang
- Có timeout ở luồng đua (`select` + `time.After`)
- Có cấu trúc thống kê có `Mutex` để chống race condition

---

## 2) Cách chạy chương trình

### Chạy toàn bộ
```bash
go run main.go -task all -seed 42
```

### Chạy từng task
```bash
go run main.go -task 1.2
go run main.go -task 5.1 -seed 42 -verbose
```

### Ý nghĩa flags
- `-task`: chọn task (`all`, `1.1`, `1.2`, `2.1`, `2.2`, `3.1`, `3.2`, `4.1`, `5.1`)
- `-seed`: seed cho random ở mô phỏng thư viện (giúp tái lập kết quả)
- `-verbose`: in log chi tiết từng student ở task 5.1

Lợi ích:
- Dễ demo trên lớp (chạy riêng từng task)
- Dễ debug (tái lập bằng seed cố định)
- Dễ benchmark (bật/tắt verbose)

---

## 3) Tổng quan kiến trúc `main.go`

### 3.1 Import và phụ thuộc (dòng 3-11)
- `flag`: parse tham số CLI
- `fmt`: in output
- `math/rand`: dữ liệu ngẫu nhiên cho simulation
- `os`: exit + in lỗi
- `sort`: sắp xếp giờ để report ổn định
- `sync`: `WaitGroup`, `Mutex`
- `time`: sleep, đo thời gian, timeout

Tư duy backend: dùng thư viện chuẩn Go, không phụ thuộc ngoài để giảm rủi ro runtime.

### 3.2 Mỗi task có hàm `runTask...`
Ví dụ: `runTask11ThreeCounters`, `runTask31FileDownloader`...

Lợi ích:
- Tách rõ business scenario
- Dễ test từng phần
- Dễ mở rộng khi đề có task mới

---

## 4) Giải thích chi tiết từng task (theo thuật toán + code)

## Task 1.1 - Three Counters

### Hàm `counter` (dòng 14-21)
- Nhận `name`, `max`, `wg`
- `defer wg.Done()` để đảm bảo luôn báo hoàn thành dù có return sớm
- Vòng lặp 1..max, in từng bước, sleep 200ms

Vì sao:
- Mô phỏng công việc tiêu tốn thời gian
- `defer wg.Done()` là pattern an toàn để tránh quên gọi `Done`

### Hàm `runTask11ThreeCounters` (dòng 23-34)
- Tạo `WaitGroup`
- `wg.Add(3)` trước khi tạo goroutine
- Chạy 3 counter đồng thời
- `wg.Wait()` chờ xong tất cả

Lợi ích:
- Không dùng sleep để chờ mù
- Chương trình kết thúc đúng thời điểm

---

## Task 1.2 - Website Fetcher

### `fetchWebsite` (dòng 37-42)
- In trạng thái bắt đầu
- Sleep theo `delayMs`
- Gửi message kết quả vào `result`

### `runTask12WebsiteFetcher` (dòng 44-77)
Thuật toán:
1. Chuẩn bị danh sách website + delay
2. Tạo channel `results` có buffer = số website
3. Spawn goroutine fetch cho từng site
4. Goroutine phụ `wg.Wait(); close(results)`
5. Main goroutine đọc `for msg := range results`

Vì sao buffer bằng `len(sites)`:
- Tránh goroutine producer bị block khi gửi kết quả gần như đồng thời

Lợi ích backend:
- Mẫu fan-out (nhiều worker) + fan-in (một luồng gom kết quả)

---

## Task 2.1 - Calculator with Channels

### `calculateSum` và `calculateAverage` (dòng 80-96)
- Mỗi hàm xử lý cùng input nhưng trả ra 2 kiểu kết quả khác nhau
- Kết quả gửi qua channel riêng (`chan int`, `chan float64`)

### `runTask21CalculatorChannels` (dòng 98-116)
- Tạo 2 channel
- Chạy 2 goroutine song song
- Nhận kết quả bằng `<-sumCh` và `<-avgCh`

Vì sao tách channel theo kiểu dữ liệu:
- Type-safe, rõ nghĩa, tránh ép kiểu rủi ro

Lợi ích:
- Mẫu xử lý nhiều phép tính song song trên cùng dataset

---

## Task 2.2 - Message Queue

### `sender` (dòng 119-125)
- Mỗi sender gửi `count` message vào channel chung
- Sleep giữa các lần gửi

### `runTask22MessageQueue` (dòng 127-157)
Thuật toán:
1. Tạo buffered channel dung lượng 10
2. Tạo 3 sender song song
3. Đợi tất cả sender xong rồi `close(messages)`
4. Consumer đọc đến khi channel đóng

Vì sao cần close:
- `range` trên channel chỉ dừng khi channel đóng
- Quên close => consumer chờ vô hạn

Lợi ích:
- Mô phỏng queue đa producer, một consumer điển hình trong backend event pipeline

---

## Task 3.1 - File Downloader

### `downloadFile` (dòng 160-165)
- Mỗi file chạy trong goroutine
- Thời gian download tỉ lệ `sizeMB`

### `runTask31FileDownloader` (dòng 167-187)
- Duyệt map file
- Spawn goroutine mỗi file + `wg.Add(1)`
- `wg.Wait()` đợi hoàn tất

Lợi ích:
- Throughput cao hơn chạy tuần tự
- Pattern chuẩn cho batch I/O concurrent

---

## Task 3.2 - Number Processor

### Ba worker xử lý độc lập
- `findEvens` (dòng 190-200)
- `findOdds` (dòng 202-212)
- `findSquares` (dòng 214-222)

Mỗi worker:
- Nhận cùng input `numbers`
- Tạo output riêng
- Gửi kết quả về channel riêng

### `runTask32NumberProcessor` (dòng 224-256)
Thuật toán:
1. Tạo 3 channel buffered (mỗi cái 1)
2. `wg.Add(3)` và chạy 3 worker
3. Goroutine phụ chờ `wg.Wait()` rồi đóng 3 channel
4. Main nhận 3 kết quả và in

Vì sao buffer 1:
- Mỗi worker gửi đúng 1 lần
- Tránh block nếu receiver chưa đọc ngay

Lợi ích:
- Mẫu map-like processing theo nhiều “view” dữ liệu cùng lúc

---

## Task 4.1 - Search Race

### `searchEngineA/B` (dòng 259-267)
- Mô phỏng hai engine có độ trễ khác nhau

### `runTask41SearchRace` (dòng 269-290)
- Chạy cả 2 cùng lúc
- `select` lấy kết quả đến trước
- Có `time.After(1 * time.Second)` để chống chờ vô hạn

Lợi ích backend/network:
- Pattern hedged request / first-response-wins
- Có timeout để tăng tính chịu lỗi

---

## Task 5.1 + 5.2 - Library Simulation + Enhanced Stats

Đây là phần quan trọng nhất về concurrency design.

### Cấu trúc dữ liệu

#### `Student` (dòng 293-297)
- `ID`: định danh
- `StudyHours`: thời gian học (1-4)
- `ArrivalDelay`: thời điểm đến trong ngày

#### `LibraryStats` (dòng 299-308)
- Lưu các thống kê tổng hợp
- Có `mu sync.Mutex` bảo vệ dữ liệu dùng chung

Vì sao cần mutex:
- Nhiều goroutine update cùng lúc
- Không khóa sẽ phát sinh race condition, số liệu sai

### Các hàm stats
- `NewLibraryStats` (310-312): khởi tạo map
- `RecordEntry` (314-327): tăng số sinh viên, cộng wait time, tăng occupancy, cập nhật peak
- `RecordExit` (329-335): giảm occupancy khi sinh viên ra
- `RecordStudy` (337-341): cộng tổng student-hours
- `Snapshot` (343-353): chụp trạng thái an toàn + copy map để đọc ngoài lock

Lợi ích `Snapshot`:
- Tránh giữ lock quá lâu khi xử lý/format report
- Tránh lộ map nội bộ ra ngoài (encapsulation)

### `studentRoutine` (355-378)
Thuật toán cho mỗi sinh viên:
1. Ngủ `ArrivalDelay` để mô phỏng thời điểm đến
2. Ghi lại timestamp `arrival`
3. `library <- true` để “chiếm ghế” (semaphore pattern)
   - Nếu full, lệnh send bị block => sinh viên tự chờ
4. Khi vào được: tính wait time, update stats, in log nếu `verbose`
5. `Sleep(StudyHours * 1s)` mô phỏng học
6. `<-library` để trả ghế
7. Cập nhật exit stats, in log nếu cần

Vì sao channel bool làm semaphore:
- `capacity = 30` đúng với số ghế thư viện
- Không cần viết lock/condition phức tạp
- Semantics rõ: send = vào, receive = ra

### `runTask51LibrarySimulation` (380-439)
Thuật toán tổng:
1. Tạo random generator từ `seed`
2. Sinh 100 `Student` với studyHours + arrivalDelay ngẫu nhiên
3. Tạo `library := make(chan bool, 30)`
4. Spawn 100 goroutine student
5. `wg.Wait()` chờ tất cả hoàn tất
6. Tính report:
   - tổng thời gian mở cửa
   - average wait
   - peak occupancy + peak hour
   - quietest hour
   - total student-hours
   - average study duration

Lợi ích:
- Bám sát mô hình real-world tài nguyên hữu hạn
- Có cả functional output và thống kê vận hành (observability)

---

## 5) Hàm `main` và điều phối CLI

### Parse cờ lệnh (dòng 441-445)
- Đọc `-task`, `-seed`, `-verbose`

### Bảng định tuyến task (dòng 447-455)
- Map từ mã task sang hàm chạy

### Luồng điều phối (dòng 457-479)
- `task=all`: chạy toàn bộ theo thứ tự
- `task=5.1`: truyền thêm seed/verbose
- task khác: lookup map rồi chạy
- Sai task: in lỗi ra stderr + exit code 1

Lợi ích backend:
- CLI interface rõ ràng, dễ tích hợp CI/script
- Exit code chuẩn cho automation

---

## 6) Những quyết định kỹ thuật quan trọng

1. Ưu tiên `WaitGroup` thay cho sleep để đợi goroutine
- Chính xác hơn, không phụ thuộc timing cứng

2. Đóng channel ở phía producer coordinator
- Tránh panic do đóng nhiều lần
- Consumer thoát `range` đúng cách

3. Dùng channel có hướng (`chan<-`, `<-chan` khi cần)
- Giảm lỗi lập trình, thể hiện intent API rõ

4. Dùng `Mutex` cho số liệu chung
- Tránh data race trong stats

5. Có timeout ở `select`
- Tránh treo hệ thống khi downstream chậm/hỏng

6. Có `seed` để tái lập
- Rất hữu ích khi debug hoặc viết báo cáo kết quả

---

## 7) Độ phức tạp (ước lượng nhanh)

- Task 1.x, 2.x, 3.x, 4.1: O(n) theo số phần tử/số message/số file
- Task 5.1:
  - Sinh viên: O(N)
  - Report giờ: O(H log H) do sort key giờ (`H` nhỏ)

Về thời gian thực thi: bị chi phối bởi sleep mô phỏng, không phải CPU.

---

## 8) Gợi ý trình bày khi bảo vệ bài

1. Nói rõ pattern concurrency đã dùng:
- Fan-out/fan-in
- Worker + queue
- Semaphore bằng channel
- First-response-wins (`select`)

2. Nhấn mạnh tính đúng đắn:
- Không deadlock
- Có close channel đúng chỗ
- Có `defer wg.Done()`
- Có timeout và mutex

3. Nhấn mạnh tư duy backend:
- CLI để vận hành
- Seed để reproducible
- Stats để quan sát hệ thống

---

## 9) Checklist trước khi nộp

```bash
go run main.go -task all -seed 42
```

Đảm bảo:
- Compile/run thành công
- Không goroutine bị treo
- Output đúng tinh thần đề
- Có kết quả bonus statistics

