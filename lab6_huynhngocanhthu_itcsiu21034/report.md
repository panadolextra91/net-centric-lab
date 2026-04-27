# Lab 6 Report
**Tags:** REST API, Gin Framework, SQLite
**Group:** 37
**Student 1:** Huỳnh Ngọc Anh Thư - ITCSIU21034
**Student 2:** Nguyễn Lập Thuận - ITCSIU22279

---

## Introduction
This report documents the implementation of Lab 6: REST API with Gin Framework. The lab focuses on building a production-ready REST API for a Bookstore, integrating a SQLite database, dynamic input validation, table relationships, pagination, and advanced analytics.

---

## Task 1: Basic Book CRUD Operations
This task involves creating a standard CRUD interface for the books inventory using `database/sql` connected to SQLite.

- **Files:**
    - [models.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/models.go)
    - [book_handlers.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/book_handlers.go)

#### Explanation
- We defined the `Book` struct with JSON tags and strict validation bindings (e.g., `binding:"required,min=0.01"`).
- Implementation supports `GET`, `POST`, `PUT`, and `DELETE` requests utilizing secure prepared statement placeholders (`?`) in SQLite to prevent SQL Injection safely.

---

## Task 2: Advanced Query Operations
Adding dynamic searching and filtering logic for finding specific books based on prices, dates, or sub-strings.

- **Files:**
    - [book_handlers.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/book_handlers.go)

#### Explanation 
- **Search (`/books/search`)**: We use the SQL `LIKE` operator with `%` wildcards checking across titles and author names.
- **Filter (`/books/filter`)**: Query parameters (`min_price`, `max_price`, `year`) are mapped by dynamically appending parameters into a raw SQL base `WHERE 1=1` statement.

---

## Task 3: Author Management with Relationships
This task expands the database by establishing relationships using `author_id` as the Foreign Key.

- **Files:**
    - [author_handlers.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/author_handlers.go)

#### Code Snippet (Relationship Query)
```go
query := `
    SELECT b.id, b.title, b.author_id, a.name as author_name
    FROM books b
    LEFT JOIN authors a ON b.author_id = a.id
`
```

#### Explanation
- Configured REST endpoints specific for Authors.
- **Constraint Logic**: To protect underlying DB integrity, attempting to `DELETE /authors/:id` queries for `COUNT(*) FROM books`. It explicitly blocks and rejects the deletion gracefully if the author has published books.

---

## Task 4: Pagination and Advanced Validation
Implementing backend limits to prevent server stress and protect against invalid HTTP payloads.

- **Files:**
    - [utils.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/utils.go)
    - [book_handlers.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/book_handlers.go)

#### Explanation
- Paginates via arithmetic logic determining the `offset = (page - 1) * limit` natively passed into SQL `LIMIT ? OFFSET ?`.
- Validation routes logic through internal helper functions verifying custom regex bounds (ISBN structure) or integer bounds before accepting Data Transfers.

---

## Task 5: Complete Bookstore API with Statistics
A unified analytical dashboard handling deep insight queries, stock inventories, and bulk data loads.

- **Files:**
    - [stats_handlers.go](file:///Users/huynhngocanhthu/Desktop/NetCentricProgramming/lab6_huynhngocanhthu_itcsiu21034/stats_handlers.go)

#### Logic Flow
- **Dashboard (`GET /stats`)**: Handled by raw scalable queries like `SELECT AVG(price)` and groups via `GROUP BY`.
- **Inventory Mgt**: Endpoints evaluating current stock capacity locally before writing `UPDATE` requests during `sell / restock`. Will block under-allocated requests appropriately ("Insufficient stock").

---

## Bonus Requirements Achieved (+15 pts)

1. **API Rate Limiting**: Added `x/time/rate` bound to dictionaries of active `ClientIP` records preventing DoS (`middlewares.go`).
2. **Request Logging Middleware**: Wrapped Router tracking Request duration latencies via `time.Since(start)` inside internal Gin handlers (`middlewares.go`).
3. **Many-to-Many Categories Pivot**: Expanded `categories` along with `book_categories` intermediate table mapping arrays to individual books cleanly (`category_handlers.go`).
4. **Full Coverage Unit Testing**: Embedded `net/http/httptest` simulating API interactions without exposing sockets verifying full endpoints reliability scaling smoothly (`api_test.go`).