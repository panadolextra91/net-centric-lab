# MAIN_2.md - Giải thích chi tiết `main_2.go` theo từng task trong PDF

Tài liệu này bám trực tiếp theo flow của file hướng dẫn PDF (Part 1 -> Part 5), và giải thích như thuật toán.

File nguồn: `main_2.go` (chạy bằng `go run -tags main2 main_2.go`)

---

## A. Khung đầu file

### A1) Build tag (line 1)
`//go:build main2`

Ý nghĩa:
- Chỉ compile file này khi dùng cờ `-tags main2`.
- Tránh xung đột với `main.go` vì cả hai đều có `func main()`.

Vì sao làm vậy:
- Giữ song song 2 phiên bản (bản nâng cao và bản bám đề PDF) trong cùng project.

### A2) Import (line 5-12)
- `bufio`, `os`: đọc input theo dòng.
- `fmt`: in/format output.
- `math`: hàm lũy thừa trong loan formula.
- `sort`: sắp xếp district stats và portfolio.
- `strings`: trim input.

---

## B. Theo từng task trong PDF

## Task 1.1 - Add more properties + comparison
Vị trí:
- Data mẫu trong `main()` line 379-383
- Demo Task 1 trong `runPart1Demo()` line 350-375

Code làm gì:
1. Có 3 BĐS mẫu đúng tinh thần PDF.
2. `runPart1Demo()` in giá/m2 từng căn.
3. Tìm căn rẻ nhất theo m2 và in kết quả.

Thuật toán tìm rẻ nhất:
1. Đặt `cheapest = properties[0]` (line 353).
2. Duyệt từng căn:
   - Tính `PricePerM2`.
   - Nếu nhỏ hơn cheapest hiện tại -> cập nhật.
3. Kết thúc vòng lặp, `cheapest` là kết quả.

Vì sao làm vậy:
- Đây là mẫu chuẩn của bài toán "find min" trong mảng/slice với độ phức tạp O(n).

---

## Task 1.2 - Price categories + formatPrice
Vị trí:
- `formatPrice` line 44-49
- `categorizeProperty` line 52-61
- Đếm category summary trong `runPart1Demo` line 363-374

Code làm gì:
- Đổi giá từ số lớn sang text dễ đọc (`tỷ`, `triệu`).
- Phân loại theo ngưỡng giá/m2.
- Đếm số lượng từng category.

Thuật toán:
1. `formatPrice`:
   - Nếu >= 1 tỷ -> chia 1e9, in `x.y tỷ VND`.
   - Nếu < 1 tỷ -> chia 1e6, in `z triệu VND`.
2. `categorizeProperty`:
   - if >50M -> LUXURY
   - else if >30M -> PREMIUM
   - else if >20M -> STANDARD
   - else BUDGET
3. Summary:
   - Tạo map đếm: `{"LUXURY":0,...}`.
   - Duyệt property, lấy category, tăng biến đếm.

Vì sao làm vậy:
- Map đếm category là cách ngắn gọn, mở rộng dễ (thêm category mới chỉ cần key mới).

---

## Task 2.1 - Search functions
Vị trí:
- `findPropertiesInBudget` line 149-157
- `findPropertiesByBedrooms` line 159-167
- Menu case 2: line 409-414
- Menu case 9: line 481-485

Code làm gì:
- Hàm 1: lọc theo giá <= ngân sách.
- Hàm 2: lọc theo số phòng ngủ == giá trị yêu cầu.

Thuật toán chung của cả 2 hàm:
1. Tạo `result` rỗng.
2. Duyệt từng property.
3. Nếu thỏa điều kiện thì `append`.
4. Trả `result`.

Vì sao làm vậy:
- Đây là pattern filter cơ bản, dễ kiểm chứng và đúng mẫu trong PDF.

---

## Task 2.2 - District analysis with maps
Vị trí:
- `analyzeByDistrict` line 172-178
- `calculateDistrictStats` line 180-212
- Menu case 8: line 472-479

Code làm gì:
1. Group property theo quận.
2. Tính mỗi quận: số lượng, giá trung bình, căn đắt nhất.
3. Sắp xếp quận theo average price giảm dần.

Thuật toán chi tiết:
1. Group:
   - map key là district, value là danh sách property của quận đó.
2. Stats:
   - Với mỗi quận, cộng `totalPrice`.
   - Theo dõi `mostExpensive` bằng so sánh liên tục.
   - `avg = totalPrice / len(props)`.
3. Sort:
   - Dùng comparator `stats[i].AveragePrice > stats[j].AveragePrice`.

Vì sao làm vậy:
- Đây đúng cấu trúc đề bài yêu cầu: map + calculate stats + ranking.

---

## Task 3.1 - Investment calculator
Vị trí:
- `CalculateROI` line 80-85
- `InvestmentGrade` line 87-99
- `findBestInvestment` line 101-116
- Menu case 3: line 415-425

Code làm gì:
- Tính ROI theo công thức PDF:
  - `ROI = (monthlyRent * 12 / property.Price) * 100`
- Gán grade:
  - >8 EXCELLENT
  - >=5 GOOD
  - >=3 FAIR
  - <3 POOR
- Tìm BĐS có ROI cao nhất.

Thuật toán `findBestInvestment`:
1. Nếu mảng rỗng -> trả `Property{}`.
2. Đặt `best = properties[0]`, `bestROI = ROI(property0, rent0)`.
3. Duyệt từ phần tử thứ 2:
   - Tính ROI hiện tại.
   - Nếu ROI lớn hơn `bestROI` -> cập nhật.
4. Trả `best`.

Vì sao làm vậy:
- Tìm max bằng một pass O(n), đơn giản và tối ưu cho dữ liệu lab nhỏ.

---

## Task 3.2 - Loan calculator
Vị trí:
- `LoanInfo` line 26-30
- `calculateMonthlyPayment` line 121-131
- `CalculateLoan` line 133-144
- Menu case 4: line 426-443

Code làm gì:
1. Tách hàm tính tiền trả hàng tháng (`calculateMonthlyPayment`).
2. Method `CalculateLoan` dùng hàm trên để trả về struct kết quả.

Thuật toán:
1. Đổi lãi năm sang lãi tháng:
   - `monthlyRate = annualRate / 100 / 12`.
2. Số kỳ trả:
   - `numPayments = years * 12`.
3. Nếu lãi suất 0:
   - trả đều `loanAmount / numPayments`.
4. Nếu có lãi:
   - dùng công thức amortization với `math.Pow`.
5. Trong `CalculateLoan`:
   - `loanAmount = price * (1 - down/100)`.
   - `totalInterest = totalPaid - loanAmount`.

Vì sao làm vậy:
- Tách thành 2 hàm giúp kiểm thử dễ hơn:
  - 1 hàm pure formula
  - 1 hàm gói dữ liệu nghiệp vụ

---

## Task 4.1 - Smart recommendation system
Vị trí:
- `recommendProperty` line 217-235
- `smartRecommendProperty` line 240-276
- Menu case 5: line 445-453

Code làm gì:
- `recommendProperty`: bản logic cơ bản (over budget, monthly payment, ROI).
- `smartRecommendProperty`: bản mở rộng theo đúng gợi ý PDF (bonus + warnings).

Thuật toán `smartRecommendProperty`:
1. Nếu over budget -> trả ngay "SKIP".
2. Tính loan với giả định chuẩn (20% down, 8.5%, 20 năm).
3. Tạo 2 list:
   - `bonus`
   - `warnings`
4. Thêm warning nếu trả tháng cao hơn ngưỡng người dùng.
5. Thêm bonus nếu quận premium (1,2,7).
6. Thêm bonus nếu diện tích tối ưu (50-100 m2).
7. Thêm warning nếu giá/m2 > 60M.
8. Tổng hợp nhãn cuối:
   - nhiều bonus, ít cảnh báo -> tốt
   - nhiều cảnh báo -> risky
9. Trả `(recommendation, details)`.

Vì sao làm vậy:
- Cách này phản ánh tư duy chấm điểm đa tiêu chí, gần với hệ rule-engine cơ bản.

---

## Task 4.2 - Portfolio optimizer
Vị trí:
- `estimateMonthlyRent` line 281-284
- `optimizePortfolio` line 286-303
- Menu case 6: line 455-467

Code làm gì:
1. Ước lượng rent tháng từ giá (`0.9% price/month`).
2. Tính ROI cho từng property.
3. Sort theo ROI giảm dần.
4. Greedy chọn tài sản nếu còn đủ ngân sách.

Thuật toán:
1. Copy slice để sort mà không làm đổi thứ tự gốc.
2. Comparator sort gọi `CalculateROI(estimateMonthlyRent(...))`.
3. Duyệt theo thứ tự ROI cao -> thấp:
   - Nếu `price <= remainingBudget`, chọn.
4. Kết quả là danh mục đầu tư.

Vì sao làm vậy:
- Greedy là lời giải gần đúng, đơn giản, nhanh, hợp bài lab.
- Không tối ưu toàn cục như knapsack nhưng dễ hiểu và dễ demo.

---

## Task 5 - Putting it all together (Main menu)
Vị trí:
- `main()` line 377-495

Code làm gì:
- Tạo menu tổng hợp toàn bộ task.
- Mỗi case của `switch` tương ứng một tính năng.

Thuật toán vòng đời chương trình:
1. Nạp data mẫu + rental data.
2. Vào vòng lặp vô hạn.
3. In menu.
4. Đọc lựa chọn an toàn bằng `readInt`.
5. Chạy case tương ứng.
6. Nếu chọn 0 thì thoát.

Vì sao làm vậy:
- Đây là cấu trúc chuẩn cho ứng dụng console có nhiều module.
- Dễ unit-test từng hàm logic độc lập trước, rồi tích hợp qua menu.

---

## C. Helper functions và lý do tồn tại

### C1) `readLine`, `readFloat`, `readInt` (line 308-334)
- Chống lỗi nhập liệu bằng vòng lặp đọc lại.
- `strings.TrimSpace` loại bỏ khoảng trắng thừa.

Vì sao quan trọng:
- Với CLI, lỗi nhập liệu là lỗi phổ biến nhất; các helper này giúp app không văng.

### C2) `printProperties` (line 336-345)
- Chuẩn hóa format in danh sách.
- Tránh copy-paste code print ở nhiều menu case.

### C3) `indexOfProperty` (line 497-504)
- Tìm index theo tên để lấy rent tương ứng khi in “best investment”.
- Dữ liệu lab nhỏ nên tìm tuyến tính là đủ.

---

## D. Tóm tắt tư duy thuật toán trong `main_2.go`

1. Filter patterns:
- tìm theo budget/bedrooms bằng quét tuyến tính O(n).

2. Aggregation patterns:
- group map theo district + tính tổng/avg/max.

3. Ranking patterns:
- sort giảm dần theo ROI hoặc average price.

4. Decision rules:
- recommendation dựa trên rule `bonus/warnings`.

5. Numerical finance:
- công thức amortization cho loan.

Đây là file bám rất sát đề PDF, phù hợp để trình bày “mỗi task em đã làm ở đâu và chạy thế nào”.
