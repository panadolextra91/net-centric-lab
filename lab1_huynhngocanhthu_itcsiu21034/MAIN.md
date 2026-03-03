# MAIN.md - Giải thích chi tiết `main.go` theo từng task trong PDF

Tài liệu này giải thích code theo phong cách thuật toán: mỗi phần đều có:
- Vị trí trong code (line number)
- Code làm gì
- Thuật toán chạy như thế nào
- Vì sao thiết kế như vậy

File nguồn: `main.go`

---

## A. Khung chương trình và dữ liệu gốc

### A1) Import thư viện (line 3-10)
- `bufio`: đọc input người dùng dạng dòng.
- `fmt`: in ra màn hình và format chuỗi.
- `math`: dùng `math.Pow` cho công thức khoản vay.
- `os`: lấy `os.Stdin` làm nguồn input.
- `sort`: sắp xếp slice (district stats, recommendation, portfolio).
- `strings`: xử lý text (trim, so sánh quận không phân biệt hoa/thường).

Vì sao làm vậy:
- Đây là bộ thư viện tối thiểu để chạy một CLI có tính toán + sắp xếp + nhập liệu an toàn.

### A2) Kiểu dữ liệu chính (line 12-70)
- `Category` (line 13-20): enum loại BĐS (`Apartment`, `Villa`, `TownHouse`, `Land`).
- `Category.String()` (line 23-36): map enum -> tiếng Việt để in đẹp.
- `Property` (line 39-48): dữ liệu 1 BĐS.
- `LoanInfo` (line 51-59): kết quả phân tích khoản vay.
- `DistrictStat` (line 62-70): kết quả thống kê theo quận.

Vì sao làm vậy:
- Dùng `struct` giúp dữ liệu có ngữ nghĩa rõ, tránh biến rời rạc khó bảo trì.
- Enum + `String()` giảm lỗi nhập sai text loại BĐS.

---

## B. Mapping theo task trong PDF

## Task 1.1 - Add More Properties
Vị trí liên quan:
- `seedData()` line 291-324
- `displayAll()` line 327-346
- Menu gọi hiển thị: line 544-546

Code làm gì:
1. Tạo sẵn 6 BĐS trong `seedData()`.
2. Mỗi BĐS có đầy đủ trường: tên, quận, diện tích, giá, phòng ngủ, loại, năm xây.
3. `displayAll()` duyệt toàn bộ slice và in dạng bảng.

Thuật toán:
1. Khởi tạo slice literal chứa nhiều `Property`.
2. Khi cần hiển thị, chạy vòng `for _, p := range properties`.
3. Chuẩn hóa năm xây (`0` -> `N/A`) rồi in từng cột.

Vì sao làm vậy:
- PDF gợi ý mở rộng từ 1 BĐS lên nhiều BĐS. `main.go` đi xa hơn bằng cách chuẩn hóa dữ liệu ngay từ đầu để tái sử dụng cho toàn bộ task sau.

---

## Task 1.2 - Price Categories + formatPrice
Vị trí liên quan:
- `formatPrice` line 73-78
- `PricePerM2` line 81-86
- `Categorize` line 94-106
- Dùng khi in bảng: line 340-341

Code làm gì:
- `PricePerM2()`: tính giá trên m2.
- `Categorize()`: phân khúc theo ngưỡng giá/m2.
- `formatPrice()`: đổi số VND lớn sang chuỗi "tỷ/triệu".

Thuật toán chi tiết:
1. Tính `p.Price / p.Area` (line 85). Nếu `Area == 0` trả `0` để tránh chia 0.
2. So sánh `m2` với các ngưỡng (line 97-104):
   - >100e6 -> Luxury
   - >60e6 -> Premium
   - >30e6 -> Standard
   - còn lại -> Budget
3. Format giá:
   - nếu >= 1 tỷ -> chia 1e9
   - nếu < 1 tỷ -> chia 1e6

Vì sao làm vậy:
- Bài toán BĐS cần so sánh theo giá/m2 chứ không chỉ giá tuyệt đối.
- Format số giúp output dễ đọc khi demo.

---

## Task 2.1 - Property Search
Vị trí liên quan:
- `IsAffordable` line 109-111
- `SmartRecommend` line 229-251
- Menu input & gọi hàm: line 557-565
- `displayRecommendations` line 373-386

Code làm gì:
- Thay vì tách 2 hàm cơ bản (budget + bedrooms), `main.go` gom thành bộ lọc thông minh theo 3 tiêu chí:
  - ngân sách
  - diện tích tối thiểu
  - quận ưu tiên (tùy chọn)

Thuật toán của `SmartRecommend`:
1. Tạo `results` rỗng.
2. Duyệt từng BĐS:
   - Nếu giá vượt ngân sách -> bỏ qua.
   - Nếu diện tích nhỏ hơn min -> bỏ qua.
   - Nếu có quận ưu tiên mà không khớp -> bỏ qua.
   - Nếu qua hết điều kiện -> append vào kết quả.
3. Sắp xếp kết quả theo `PricePerM2()` tăng dần (value for money tốt trước).
4. Trả kết quả.

Vì sao làm vậy:
- Người dùng thực tế thường lọc cùng lúc nhiều tiêu chí.
- Sắp xếp tăng dần theo giá/m2 giúp quyết định nhanh hơn.

---

## Task 2.2 - District Analysis with Maps
Vị trí liên quan:
- `AnalyzeByDistrict` line 179-225
- `displayDistrictStats` line 349-370
- Menu gọi: line 550-553

Code làm gì:
- Gom BĐS theo quận bằng `map[string][]Property`.
- Tính thống kê cho từng quận.
- Sắp xếp quận theo giá trung bình giảm dần.

Thuật toán chi tiết:
1. Grouping:
   - Tạo map rỗng `distMap`.
   - Với mỗi property: `distMap[p.District] = append(...)`.
2. Aggregation cho mỗi quận:
   - Khởi tạo `totalPrice`, `totalPriceM2`, `minPrice`, `maxPrice`, `mostExpensiveName`.
   - Duyệt list trong quận để cộng dồn và cập nhật min/max.
   - Tính average bằng tổng / số lượng.
   - Đưa vào `results`.
3. Sorting:
   - `sort.Slice(results, ... AvgPrice DESC ...)`.
4. Presentation:
   - In bảng gồm SL, giá TB, giá/m2 TB, min, max, tên BĐS đắt nhất.

Vì sao làm vậy:
- `map` là cấu trúc tự nhiên cho bài toán "group by key".
- Tách 3 bước group -> aggregate -> sort giúp code dễ kiểm chứng.

---

## Task 3.1 - Investment Calculator
Vị trí liên quan:
- `CalculateROI` line 115-122
- `InvestmentGrade` line 130-142
- `displayInvestmentGrades` line 433-461
- Menu gọi: line 601-603

Code làm gì:
- Tính ROI từ `rentalYield`.
- Chấm hạng A/B/C/D theo ROI.

Thuật toán:
1. `CalculateROI(rentalYield)`:
   - `annualRent = p.Price * rentalYield`
   - `roi = annualRent / p.Price * 100`
2. `InvestmentGrade()`:
   - Nếu roi >= 8 -> A
   - >=5 -> B
   - >=3 -> C
   - còn lại -> D

Vì sao làm vậy:
- Đây là bản đơn giản hóa để giữ luồng tính nhất quán với yield mặc định.
- Dễ giải thích và dễ thay đổi ngưỡng khi cần.

Lưu ý học thuật:
- Công thức ROI trong PDF dùng `monthlyRent`; còn `main.go` dùng `rentalYield`. Đây là quyết định thiết kế để đơn giản input.

---

## Task 3.2 - Loan Calculator
Vị trí liên quan:
- `CalculateLoan` line 147-174
- `displayLoanInfo` line 389-404
- `findPropertyByID` line 502-509
- Menu loan flow: line 569-585

Code làm gì:
- Tính khoản vay theo công thức amortization chuẩn.
- Cho phép chọn BĐS theo ID rồi nhập tham số vay.

Thuật toán trong `CalculateLoan`:
1. `principal = price * (1 - downPaymentPct)`.
2. `monthlyRate = annualRate / 12`.
3. `n = years * 12`.
4. Nếu lãi suất tháng = 0:
   - `monthlyPayment = principal / n`.
5. Ngược lại dùng công thức:
   - `M = P * [r(1+r)^n] / [(1+r)^n - 1]`.
6. `totalPaid = M * n`.
7. `totalInterest = totalPaid - principal`.
8. Trả struct `LoanInfo`.

Vì sao làm vậy:
- Công thức trên là chuẩn cho khoản vay trả góp đều.
- Có nhánh `rate=0` để tránh chia 0.

---

## Task 4.1 - Smart Recommendation System
Vị trí liên quan:
- `SmartRecommend` line 229-251
- `displayRecommendations` line 373-386

Code làm gì:
- Dùng recommendation kiểu filter + ranking (thay vì text scoring bonus/warning như PDF mẫu).

Thuật toán:
1. Áp dụng chuỗi điều kiện lọc.
2. Giữ lại ứng viên hợp lệ.
3. Sort theo giá/m2 tăng dần.
4. In thông tin cốt lõi giúp người dùng tự quyết định.

Vì sao làm vậy:
- Dễ kiểm chứng đúng/sai hơn mô hình chấm điểm định tính.
- Tránh hard-code quá nhiều rule chủ quan.

---

## Task 4.2 - Portfolio Optimizer
Vị trí liên quan:
- `OptimizePortfolio` line 256-288
- `displayPortfolio` line 407-430
- Menu gọi: line 590-597

Code làm gì:
- Chọn danh mục trong ngân sách theo chiến lược greedy.

Thuật toán chi tiết:
1. Tạo `candidate` gồm `{property, roi}`.
2. Tính ROI cho từng property theo `defaultYield`.
3. Sort candidate theo ROI giảm dần.
4. Duyệt từ trên xuống:
   - Nếu giá <= ngân sách còn lại -> chọn.
   - Trừ ngân sách còn lại.
5. Trả danh sách đã chọn.

Vì sao làm vậy:
- Greedy rất nhanh, dễ cài đặt, phù hợp data nhỏ của lab.
- Không phải nghiệm tối ưu toàn cục như knapsack, nhưng đủ tốt cho bài thực hành.

---

## Task 5 - Putting It All Together (Menu)
Vị trí liên quan:
- `main()` line 511-615
- Hàm input helper: line 464-498

Code làm gì:
- Tạo vòng lặp menu vô hạn cho đến khi user chọn 0.
- Mỗi case gọi một nhóm chức năng độc lập.

Thuật toán toàn cục của `main`:
1. Seed data + tạo scanner.
2. In banner + menu.
3. Đọc `choice` an toàn bằng `readInt`.
4. `switch` điều hướng:
   - case 1: list
   - case 2: district analysis
   - case 3: smart search
   - case 4: loan
   - case 5: portfolio
   - case 6: grade
   - case 0: thoát
5. Quay lại bước 2.

Vì sao làm vậy:
- Mô hình menu-loop là kiến trúc chuẩn cho CLI học thuật.
- Dễ test từng chức năng riêng biệt.

---

## C. Giải thích các helper quan trọng

### C1) `readFloat`, `readInt`, `readString` (line 464-498)
- Dùng vòng `for` + parse với `fmt.Sscanf`.
- Nếu parse lỗi thì báo lỗi và nhập lại.

Vì sao quan trọng:
- Tránh app crash khi user nhập sai.
- Tăng điểm “proper error handling” trong rubric.

### C2) `findPropertyByID` (line 502-509)
- Duyệt tuyến tính để tìm ID.
- Trả `(*Property, bool)` để gọi hàm vay trực tiếp trên đúng phần tử trong slice.

Vì sao làm vậy:
- Giao diện return `(value, found)` là idiomatic Go.

---

## D. Tổng kết ngắn cho `main.go`

- Đây là bản "nâng cấp" từ lab sample: không chỉ đúng task mà còn quan tâm kiến trúc, UX, và khả năng mở rộng.
- Tư duy thuật toán chính:
  - Filter + sort cho recommendation
  - Group + aggregate + sort cho district stats
  - Formula-based amortization cho loan
  - Greedy selection cho portfolio
- Nếu cần thuyết trình, mẹ có thể nói luồng kỹ thuật là: `Data model -> Business logic -> Presentation -> Input validation -> Menu orchestration`.
