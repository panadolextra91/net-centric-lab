# Giải Thích + So Sánh `main.go` và `main_2.go`

## 1) Mục tiêu của từng file

- `main_2.go`: bản **bám sát 100% flow trong PDF lab** để học theo task, có comment chia task rõ ràng.
- `main.go`: bản **nâng cấp thực tế hơn** (production-style cho bài lab), có cấu trúc dữ liệu tốt hơn, hiển thị tốt hơn, input handling tốt hơn, và analytics sâu hơn.

Nói ngắn gọn:
- `main_2.go` tối ưu cho việc “đúng đề từng task”.
- `main.go` tối ưu cho “chất lượng phần mềm + khả năng mở rộng”.

---

## 2) So sánh nhanh theo tiêu chí

1. Độ bám đề PDF  
- `main_2.go` tốt hơn vì giữ đúng tên hàm/task mẫu trong đề (ví dụ: `findPropertiesInBudget`, `findPropertiesByBedrooms`, `analyzeByDistrict`, `smartRecommendProperty`).
- `main.go` có đổi tên/đổi hướng vài chỗ (ví dụ `SmartRecommend`, `AnalyzeByDistrict`) nhưng vẫn cover hầu hết yêu cầu.

2. Kiến trúc chương trình  
- `main.go` tốt hơn: chia data model rõ (`Category`, `Property`, `LoanInfo`, `DistrictStat`), logic rõ, display rõ.
- `main_2.go` vẫn sạch nhưng thiên về “demo task”, chưa giàu mô hình domain bằng `main.go`.

3. Trải nghiệm người dùng CLI  
- `main.go` tốt hơn rõ: bảng Unicode đẹp, output dễ đọc, có icon, các khối hiển thị nhất quán.
- `main_2.go` đơn giản hơn để dễ đối chiếu bài lab.

4. Độ sâu phân tích  
- `main.go` tốt hơn: district analysis có thêm `AvgPriceM2`, `MinPrice`, `MaxPrice`, `MostExpensive`.
- `main_2.go` chỉ giữ mức đúng theo task tối thiểu của đề.

5. Tính nhất quán dữ liệu/logic  
- `main.go` tốt hơn ở tư duy hệ thống: các hàm hỗ trợ lẫn nhau, naming và luồng xử lý liền mạch.
- `main_2.go` có vài logic “giả định để minh họa task” (ví dụ rental estimate cho portfolio).

---

## 3) Giải thích chi tiết vì sao `main.go` tốt hơn `main_2.go`

## 3.1 Data model mạnh hơn và giàu ngữ nghĩa hơn

`main.go` có:
- `Category` enum + `String()` để chuẩn hóa loại BĐS.
- `YearBuilt`, `ID` giúp truy xuất/hiển thị/chọn BĐS tốt hơn.
- `DistrictStat` giàu trường dữ liệu.

Lợi ích:
- Dễ mở rộng tính năng (lọc theo loại, theo năm, thống kê sâu).
- Tránh “string magic” và giảm lỗi nhập sai category.

`main_2.go` dùng struct đơn giản để bám đề nhanh, phù hợp học nhưng ít không gian mở rộng hơn.

## 3.2 Tách lớp hiển thị tốt hơn

`main.go` có các hàm trình bày riêng:
- `displayAll`
- `displayDistrictStats`
- `displayRecommendations`
- `displayLoanInfo`
- `displayPortfolio`
- `displayInvestmentGrades`

Lợi ích:
- Business logic không bị trộn với print.
- Dễ bảo trì, đổi UI text mà không đụng logic tính toán.

`main_2.go` vẫn tách hàm nhưng còn nhiều chỗ in trực tiếp trong `switch`, nên về lâu dài khó bảo trì hơn.

## 3.3 Input validation và khả năng chịu lỗi tốt hơn

Cả hai file đều có hàm đọc số an toàn, nhưng `main.go` dùng rất nhất quán trong toàn menu, và có flow xử lý ID không tồn tại rõ ràng (`findPropertyByID` trả `(*Property, bool)`).

Lợi ích:
- Giảm crash/undefined behavior.
- UX tốt hơn khi nhập sai.

## 3.4 District analysis trong `main.go` có giá trị phân tích cao hơn

`main.go` không chỉ làm “count + avg + most expensive” như mức cơ bản trong PDF, mà thêm:
- average price per m²,
- min/max theo quận,
- sắp xếp giảm dần theo average price.

Lợi ích:
- Gần với nhu cầu phân tích đầu tư thực tế hơn.
- Kết quả dashboard hữu ích hơn nhiều khi thuyết trình.

## 3.5 Tư duy domain và thuật toán rõ hơn

`main.go` thể hiện rõ domain real estate:
- phân khúc theo giá/m²,
- affordability check,
- loan amortization đầy đủ,
- portfolio tối ưu kiểu greedy.

Ngoài ra, code comment trong `main.go` giải thích “ý nghĩa nghiệp vụ”, không chỉ “đây là task nào”.

## 3.6 Độ “sẵn sàng nộp/nâng cấp” tốt hơn

Với rubric “Code quality + creative enhancements”, `main.go` thường có lợi thế vì:
- cấu trúc rõ,
- hiển thị chuyên nghiệp,
- dữ liệu mẫu phong phú,
- tính năng phụ trợ nhiều.

`main_2.go` mạnh ở “đối chiếu task”, nhưng `main.go` mạnh ở “chất lượng sản phẩm”.

---

## 4) Điểm `main_2.go` vẫn tốt hơn `main.go` ở đâu?

Để công bằng:

1. Bám wording đề sát hơn  
- Dễ cho giảng viên check từng task trong PDF.

2. Dễ học cho người mới  
- Vì đúng thứ tự Part 1 -> Part 5 như handout.

3. Có comment chia task trực tiếp  
- Hữu ích khi học nhóm hoặc thuyết trình “em làm Task nào ở đâu”.

---

## 5) Kết luận khuyến nghị nộp bài

- Nếu mục tiêu là chứng minh “làm đủ đúng task theo PDF”: dùng `main_2.go`.
- Nếu mục tiêu là điểm chất lượng code/bonus/độ chuyên nghiệp: `main.go` là bản tốt hơn.

Khuyến nghị thực tế:
1. Nộp `main.go` làm bản chính.
2. Đính kèm `main_2.go` như “traceability version” để đối chiếu task.
3. Trong báo cáo nói rõ: em phát triển từ khung lab sang phiên bản nâng cấp.
