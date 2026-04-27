# 🚀 BÍ KÍP THUYẾT TRÌNH LAB 6 V3: BẢN TUYỆT ĐỐI (COVER 100% TỪNG API)

Tài liệu này là "phao cứu sinh" tối thượng. Nó được đánh số theo đúng 100% thứ tự từng nút bấm trong file `demo.http`. Thầy bắt giải thích cái API nào lúc đang bấm, mẹ chiếu đúng số đó trên BÍ KÍP lôi ra đọc luôn Logic và Code!

---

## 🚀 MỞ BÀI: CÁCH KHỞI CHẠY KHÈ THẦY
- **Bước 1:** Mở Terminal, gõ `go run main.go`. Chờ báo `started on :8080`.
- **Bước 2:** Mở file `demo.http` trên VS Code. Nhấn nút **`Send Request`** ở từng mục để gọi API thay vì gõ tay khổ sở.

> **Trình bày Kiến trúc (Nếu bị hỏi):** "Dạ thưa thầy em áp dụng cấu trúc **Modular Monolith**. Code được chia gọn gàng vào thư mục `modules/` theo từng mảng nghiệp vụ (books, authors, stats, categories) giúp source code sạch sẽ, không bị trộn lẫn như Flat structure."

---

## 🌐 0. API DOCUMENTATION
### 0. `GET /` (getDocs)
- **📍 Nằm ở:** `main.go`
- **🧠 Giải thích:** Điểm truy cập gốc sinh ra một JSON liệt kê tất cả các Routes hệ thống đang phục vụ.
- **💻 Code Snippet:**
  ```go
  router.GET("/", func(c *gin.Context) {
      docs := gin.H{"name": "Bookstore API", "endpoints": ...}
      c.JSON(http.StatusOK, docs)
  })
  ```

---

## 👥 1. AUTHORS MODULE
📍 Code tại: `modules/authors/authors.go`

### 1. `GET /authors` (getAllAuthors)
- **🧠 Giải thích:** Quét tất cả tác giả bằng hàm `DB.Query`. Quét xong lặp Row gán vô Slice.
- **💻 Code:**
  ```go
  rows, _ := database.DB.Query("SELECT id, name, bio, birth_year... FROM authors")
  ```

### 2. `GET /authors/:id` (getAuthorById)
- **🧠 Giải thích:** Bắt param ID trên url. Gọi lệnh truy vấn `QueryRow` đúng 1 dòng (câu lệnh `WHERE id = ?`).
- **💻 Code:**
  ```go
  err := database.DB.QueryRow("SELECT ... FROM authors WHERE id = ?", id).Scan(...)
  if err == sql.ErrNoRows { /* Trả về 404 */ }
  ```

### 3. `POST /authors` (createAuthor)
- **🧠 Giải thích:** Hứng JSON bằng `ShouldBindJSON`, sau đó `DB.Exec` thả từ khóa `INSERT INTO` vào. Lấy mã ID mới bằng thao tác `LastInsertId()`.
- **💻 Code:**
  ```go
  result, _ := database.DB.Exec("INSERT INTO authors (name...) VALUES (?,...)", a.Name...)
  id, _ := result.LastInsertId()
  ```

### 4. `PUT /authors/:id` (updateAuthor)
- **🧠 Giải thích:** Parse JSON nhận data. Chạy hàm `UPDATE`. Dùng thủ thuật gọi `RowsAffected()` xem có dòng nào trong SQL bị ảnh hưởng không, nếu = 0 nghĩa là Khách gửi ID không tồn tại.
- **💻 Code:**
  ```go
  result, _ := database.DB.Exec("UPDATE authors SET name=? ... WHERE id=?", a.Name, id)
  rowsAffected, _ := result.RowsAffected()
  ```

### 5. `DELETE /authors/:id` (deleteAuthorFail)
- **🧠 Ràng buộcc ăn điểm:** Bị văng lỗi 400 Bad Request! Do hệ thống em check tác giả này đang có sách trong thư viện, cấm xoá mù quáng làm hỏng cơ sở dữ liệu.
- **💻 Code:**
  ```go
  var bookCount int
  database.DB.QueryRow("SELECT COUNT(*) FROM books WHERE author_id = ?", id).Scan(&bookCount)
  if bookCount > 0 { c.JSON(400, gin.H{"error": "Không thể xóa tác giả có sách!"}) }
  ```

### 6. `DELETE /authors/:id` (deleteAuthorSuccess)
- **🧠 Giải thích:** Ông tác giả này không có cuốn sách nào -> Hệ thống duyệt cho xóa bằng truy vấn `DELETE FROM authors`.

### 7. `GET /authors/:id/books` (getBooksByAuthor)
- **🧠 Giải thích:** Chạy song song 2 luồng Query. 1 lấy info tác giả. Bước 2 lấy các sách ráp chung vào cái Struct `AuthorWithBooks` để trình bày mượt cho FE.
- **💻 Code:**
  ```go
  rows, _ := database.DB.Query("SELECT ... FROM books WHERE author_id = ?", authorID)
  ```

---

## 📚 2. BOOKS MODULE (CRUD)
📍 Code tại: `modules/books/books.go`

### 8. `GET /books?page=1&limit=2&sort=...` (getBooks)
- **🧠 Cực Ăn Điểm:** Hệ thống có tính năng phân trang (`offset = (page-1) * limit`). Truyền thẳng bộ kẹp `LIMIT ? OFFSET ?` vào sql đồng thời hỗ trợ Sort order động.
- **💻 Code:**
  ```go
  offset := (page - 1) * limit
  rows, _ := database.DB.Query("SELECT ... LIMIT ? OFFSET ?", limit, offset)
  ```

### 9. `GET /books/:id` (getBookById)
- **🧠 Giải thích:** Dùng `LEFT JOIN authors a ON b.author_id = a.id` lôi ngược tên tác giả lên để show luôn trên kết quả sách.

### 10. `POST /books` (createBook)
- **🧠 Giải thích:** Tạo Sách thành công. Do gửi đủ thông số hợp lệ (Check Validator và Foreign Key Author pass hết).

### 11. `POST /books` (createBookFail)
- **🧠 Giải thích:** API Quét tự động! Cố tình gửi năm xb 2050 và mã ISBN phế. Module em kích hoạt Custom Validator bắt chẹt và quăng về lỗi 400.
- **💻 Code (Bên pkg/utils/utils.go):**
  ```go
  if err := utils.ValidateISBN(book.ISBN); err != nil { return err }
  if err := utils.ValidatePublishedYear(book.PublishedYear); err != nil { return err }
  ```

### 12. `PUT /books/:id` (updateBook)
- **🧠 Giải thích:** Parse JSON -> Validate gắt gao giống POST -> Hợp lệ thì gọi `UPDATE books SET...`

### 13. `DELETE /books/:id` (deleteBook)
- **🧠 Giải thích:** Gọi `DELETE FROM books WHERE id = ?`. Nếu ID khớp, bay màu record. Bảng Danh Mục (`book_categories`) tự bốc hơi record đi kèm vì e setup tính năng Database `ON DELETE CASCADE`.

### 14. `POST /books/bulk` (bulkCreateBooks)
- **🧠 Giải thích:** Đầu vào không phải 1 struct mà là 1 Slice Sách `[]Book`. Server dùng cỗ máy vòng lặp Vét (`for _, book := range req.Books`), con nào lỗi Validate tống vô danh sách Failed. Ngon thì Insert, sinh ID nhét vô Response.
- **💻 Code:**
  ```go
  var response models.BulkCreateResponse
  for _, book := range req.Books {
     // Validate check, nếu Failed thì response.Failed++
     // Nếu qua thì DB.Exec Insert...
  }
  ```

---

## 🔍 3. BOOKS MODULE (ADVANCED QUERIES)
📍 Code tại: `modules/books/books.go`

### 15. `GET /books/search?q=clean` (searchBooks)
- **🧠 Giải thích:** Dùng toán tử `LIKE` bọc Parameter rò tìm xuyên suốt tên Sách vắt qua Tên Tác Giả nhờ Phép JOIN.
- **💻 Code:**
  ```go
  searchPattern := "%" + query + "%"
  database.DB.Query(`WHERE b.title LIKE ? OR a.name LIKE ?`, searchPattern, searchPattern)
  ```

### 16. `GET /books/filter?min_price=30...` (filterBooks)
- **🧠 Rất Khó, Điểm Nhấn:** Không fix cứng chuỗi SQL vì lọc động. Em mở 1 `[]interface{}`. Ráp điều kiện gối tiếp lên nhau (VD: `if min_price tồn tại thì query += " AND price >= ?"`). Sau đó truyền mảng đó làm argument vào DB. Tránh triệt để Hack Injection!

---

## 🔗 4. CATEGORIES MODULE (BẢNG TRUNG GIAN)
📍 Code Lõi tại: `modules/categories/categories.go`

### 17. `GET /categories` (getAllCategories)
- **🧠 Trả lời:** `SELECT id, name FROM categories` đơn thuần.

### 18. `POST /categories` (createCategory)
- **🧠 Trả lời:** `INSERT INTO categories (name) VALUES (?)` lấy `LastInsertId` như thường.

### 19. `GET /books/:id/categories` (getCategoriesOfBook)
- **🧠 Sự Lợi Hại Của Many-to-Many:** Có riêng 1 bảng chốt giữa gọi là `book_categories`. Em tìm ra được các Nhãn Của Sách bằng phép `INNER JOIN` kéo bảng C qua bảng phụ BC. Tụi nó khóa với nhau nhờ `WHERE bc.book_id = ?`.
- **💻 Code:**
  ```go
  database.DB.Query(`
		SELECT c.id, c.name FROM categories c
		INNER JOIN book_categories bc ON c.id = bc.category_id
		WHERE bc.book_id = ?`, bookID)
  ```

### 20. `POST /books/:id/categories` (assignCategoryToBook)
- **🧠 Giải thích:** Nhận ID sách (trên Link) và ID Danh Mục (trong JSON). Em dùng 2 câu lệnh Check Exists coi tụi nó tồn tại k. Xong xuôi em gọi INSERT ném vô cái chốt `book_categories`. Không làm thay đổi bảng chính Book.

---

## 📈 5. STATS MODULE (DASHBOARD KHO & ANALYTICS)
📍 Code Lõi tại: `modules/stats/stats.go`

### 21. `GET /stats` (getStats)
- **🧠 Giải thích Siêu Biểu Đồ:** Xài Aggregation gộp trong SQLite. 
  - `SUM(price * stock)` tính nguyên cái Kho trị giá bao tiền. 
  - Đếm bao nhiêu rỗng kho bằng `COUNT(*) WHERE stock=0`.
  - Nhóm số sách theo từng năm XB bằng `GROUP BY published_year`. Gom bằng nấy thứ xuất ra màn hình Dashboard Frontend.

### 22. `GET /books/top/expensive` (getTopExpensiveBooks)
### 23. `GET /books/top/stocked` (getTopStockedBooks)
### 24. `GET /books/top/recent` (getTopRecentBooks)
- **🧠 Điểm sáng về OOP:** Thay vì Copy Paste code 3 lần! Cả 3 API kia đều gọi chung 1 hàm Helper tái sử dụng tên `getTopBooks`. Nó chỉ khác Cụm `ORDER BY ... DESC LIMIT ?` ném vào thôi. Nhanh và sạch nhức nách!

### 25. `POST /books/:id/sell` (sellBookSuccess)
- **🧠 Logic Thương Mại:** DB kiểm tra tồn Kho (`currentStock`), sách còn đủ thì Mới trừ tiếp bằng SQL `UPDATE books SET stock = stock - ?`.

### 26. `POST /books/:id/sell` (sellBookFail)
- **🧠 Vì sao Fail?** Nạp lệnh Bán 100 cuốn nhưng tồn kho Sách ID 1 không đáp ứng nổi. Cần chặn ngang bảo vệ DB bằng thuật toán:
- **💻 Code:**
  ```go
  if currentStock < req.Quantity {
      c.JSON(400, gin.H{"error": "Không đủ tồn kho", "available": currentStock})
      return
  }
  ```

### 27. `POST /books/:id/restock` (restockBook)
- **🧠 Giải thích:** Kêu kho xách vô `Quantity: 20` cuốn sách mới. Đẩy vô DB bằng đoạn SQL đơn giản: `UPDATE books SET stock = stock + ? WHERE id = ?`. Trả ngược Info cuốn sách ra màn hình.

### 28. `GET /stats` (testRateLimiter - BONUS LIMIT)
- **📍 Nằm ở:** `pkg/middleware/middleware.go`
- **🧠 Tính Năng Xịn Nhất:** Khi spam nút này vài lần, server KHÔNG trả JSON Sách, mà vả vào mặt lỗi 429 `Too many requests`.
- Do package `golang.org/x/time/rate` tạo bộ lọc giới hạn 5 cú nhấp nhả trên 1 giây dựa theo IP ảo. Chặn 100% Hacker bào CPU Database!
