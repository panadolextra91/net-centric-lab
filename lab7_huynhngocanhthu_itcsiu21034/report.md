---
title: Lab report template
tags: [template]
---

<!-- Change the following info. Leave group empty if you dont have any group -->
# Net-Centric Programming Lab 7 Report: gRPC Service Implementation
- **Group 1:**
-- *Student 1: Huynh Ngoc Anh Thu - ITCSIU21034*
-- *Student 2: Nguyen Lap Thuan - ITCSIU22279*
___
**Content**
[toc]
___

## Lab Introduction

Lab 7 teaches how to build gRPC services using Protocol Buffers — a high-performance framework by Google for distributed systems and microservices. In this lab, we build a Book Catalog microservice system with full CRUD operations, search, filtering, and service-to-service communication.

## Project Structure

```
book-catalog-grpc/
├── proto/
│   └── book.proto               ← Unified Protocol Buffers (all messages + services)
├── task1_main.go               ← Task 1: Protocol Buffers Basics
├── task2/server/main.go        ← Task 2: Calculator Server
├── task2/client/main.go        ← Task 2: Calculator Client
├── task3/server/main.go        ← Task 3: Book Catalog CRUD + SQLite
├── task3/client/main.go        ← Task 3: Book Catalog Client
├── task4/server/main.go        ← Task 4: Search/Filter/Stats
├── task4/client/main.go        ← Task 4: Search Client
├── task5/
│   ├── book_service/server/     ← Task 5: Book Service (:50051)
│   ├── author_service/server/   ← Task 5: Author Service (:50052)
│   └── client/                 ← Task 5: Microservice Demo Client
└── go.mod
```

---

## Task 1: Protocol Buffers Basics (15 points)

### Objective
Learn how to define Protocol Buffer messages — the foundation of gRPC.

### What is Protocol Buffers?
Protocol Buffers (protobuf) is Google's language-neutral, platform-neutral mechanism for serializing structured data. Compared to JSON, protobuf is 3-10x smaller and parses 20-100x faster because it uses binary format instead of text.

### Proto file defines the following messages:

### 1. Book message
```protobuf
message Book {
  int32 id = 1;
  string title = 2;
  string author = 3;
  string isbn = 4;
  float price = 5;
  int32 stock = 6;
  int32 published_year = 7;
}
```

### 2. BookCategory enum
```protobuf
enum BookCategory {
  UNKNOWN = 0;     // Default value must be 0
  FICTION = 1;
  NONFICTION = 2;
  SCIFI = 3;
  FANTASY = 4;
  MYSTERY = 5;
  BIOGRAPHY = 6;
}
```

### 3. DetailedBook (nested message)
```protobuf
message DetailedBook {
  Book book = 1;                    // Nested message
  BookCategory category = 2;
  string description = 3;
  repeated string tags = 4;          // Array/slice
  float rating = 5;
}
```

### 4. Author (with repeated books)
```protobuf
message Author {
  int32 id = 1;
  string name = 2;
  string bio = 3;
  int32 birth_year = 4;
  repeated Book books = 5;          // List of books
}
```

### Key Concepts Explained:

**Field Numbers (1, 2, 3...):**
- Used in binary encoding — never change after deployment
- 1-15: uses 1 byte → frequently used fields
- 16-2047: uses 2 bytes → less common fields
- Reserved: 19000-19999 (protobuf internal use)

**repeated = array/slice** in Go:
```go
Tags []string  // Maps to repeated string in proto
```

**Nested message** in Go:
```go
DetailedBook: &pb.DetailedBook{
    Book: &pb.Book{...},  // Nested struct
}
```

### Compile proto:
```bash
protoc --go_out=. --go_opt=paths=source_relative proto/book.proto
```
Generated file: `book.pb.go`

### Source Code

### Proto file
```protobuf=
syntax = "proto3";

package bookstore;

option go_package = "book-catalog-grpc/proto";

// Book message
message Book {
  int32 id = 1;
  string title = 2;
  string author = 3;
  string isbn = 4;
  float price = 5;
  int32 stock = 6;
  int32 published_year = 7;
}

// BookCategory enum
enum BookCategory {
  UNKNOWN = 0;
  FICTION = 1;
  NONFICTION = 2;
  SCIFI = 3;
  FANTASY = 4;
  MYSTERY = 5;
  BIOGRAPHY = 6;
}

// DetailedBook message
message DetailedBook {
  Book book = 1;
  BookCategory category = 2;
  string description = 3;
  repeated string tags = 4;
  float rating = 5;
}

// Author message
message Author {
  int32 id = 1;
  string name = 2;
  string bio = 3;
  int32 birth_year = 4;
  repeated Book books = 5;
}
```

### Main code (task1_main.go)
```go=
package main

import (
	"fmt"
	"log"

	bookpb "book-catalog-grpc/proto"
	"google.golang.org/protobuf/proto"
)

func main() {
	// Create a Book
	book := &bookpb.Book{
		Id:            1,
		Title:         "The Go Programming Language",
		Author:        "Alan Donovan",
		Isbn:          "978-0134190440",
		Price:         39.99,
		Stock:         15,
		PublishedYear: 2015,
	}

	fmt.Printf("Book: %v\n", book)

	// Create DetailedBook with category and tags
	detailedBook := &bookpb.DetailedBook{
		Book:        book,
		Category:    bookpb.BookCategory_NONFICTION,
		Description: "The definitive guide to Go programming.",
		Tags:        []string{"programming", "go", "technical"},
		Rating:      4.5,
	}

	fmt.Printf("\nDetailed Book: %v\n", detailedBook)
	fmt.Printf("Category: %s\n", detailedBook.Category)
	fmt.Printf("Tags: %v\n", detailedBook.Tags)

	// Serialize to bytes
	data, err := proto.Marshal(book)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("\nSerialized size: %d bytes\n", len(data))

	// Deserialize from bytes
	newBook := &bookpb.Book{}
	err = proto.Unmarshal(data, newBook)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Deserialized book: %v\n", newBook)

	// Create Author with multiple books
	author := &bookpb.Author{
		Id:        1,
		Name:      "Robert C. Martin",
		Bio:       "Software development expert and author",
		BirthYear: 1952,
		Books: []*bookpb.Book{
			{
				Id:            2,
				Title:         "Clean Code",
				Author:        "Robert C. Martin",
				Isbn:          "978-0132350884",
				Price:         42.50,
				Stock:         20,
				PublishedYear: 2008,
			},
			{
				Id:            3,
				Title:         "Clean Architecture",
				Author:        "Robert C. Martin",
				Isbn:          "978-0132350990",
				Price:         44.99,
				Stock:         12,
				PublishedYear: 2017,
			},
		},
	}

	fmt.Printf("\nAuthor: %s\n", author.Name)
	fmt.Printf("Books written: %d\n", len(author.Books))
	for i, b := range author.Books {
		fmt.Printf("  %d. %s\n", i+1, b.Title)
	}
}
```

### Output
```
Book: id:1 title:"The Go Programming Language" author:"Alan Donovan" isbn:"978-0134190440" price:39.99 stock:15 published_year:2015

Detailed Book: book:{id:1 ...} category:NONFICTION description:"The definitive guide to Go programming." tags:"programming" tags:"go" tags:"technical" rating:4.5
Category: NONFICTION
Tags: [programming go technical]

Serialized size: 71 bytes
Deserialized book: id:1 title:"The Go Programming Language" ...

Author: Robert C. Martin
Books written: 2
  1. Clean Code
  2. Clean Architecture
```

---

## Task 2: Calculator gRPC Service (20 points)

### Objective
Learn how to build a simple gRPC service with Unary RPC — single request, single response.

### gRPC vs REST
| Feature | REST | gRPC |
|---------|------|------|
| Protocol | HTTP/1.1 | HTTP/2 |
| Payload | JSON (text) | Protobuf (binary) |
| Size | Larger | 50-70% smaller |
| Speed | Slower | 10-30x faster |
| Streaming | Limited | Built-in |
| Type Safety | Runtime | Compile-time |

### Proto file defines Calculator service:
```protobuf
service Calculator {
  rpc Calculate(CalculateRequest) returns (CalculateResponse);
  rpc SquareRoot(SquareRootRequest) returns (SquareRootResponse);
  rpc GetHistory(HistoryRequest) returns (HistoryResponse);
}
```

### Key Components:

**1. Server Embeds Unimplemented Server (required):**
```go
type calculatorServer struct {
    calcpb.UnimplementedCalculatorServer  // Must embed for forward compatibility
    history []string
}
```

**2. Implement RPC Methods:**
```go
func (s *calculatorServer) Calculate(ctx context.Context, req *calcpb.CalculateRequest) (*calcpb.CalculateResponse, error) {
    // ctx: context.Context - for cancellation, timeout
    // req: pointer to request message
    // return: pointer to response + error
}
```

**3. Server Setup:**
```go
// 1. TCP listener
lis, _ := net.Listen("tcp", ":50051")
// 2. gRPC server
grpcServer := grpc.NewServer()
// 3. Register
calcpb.RegisterCalculatorServer(grpcServer, &calculatorServer{})
// 4. Serve
grpcServer.Serve(lis)
```

**4. Client:**
```go
// 1. Dial
conn, _ := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
// 2. Create client stub
client := calcpb.NewCalculatorClient(conn)
// 3. Call RPC (looks like a normal function call)
resp, _ := client.Calculate(ctx, &calcpb.CalculateRequest{...})
```

**5. Error Handling with gRPC Status Codes:**
```go
// Division by zero
if req.B == 0 {
    return nil, status.Errorf(codes.InvalidArgument, "cannot divide by zero")
}
// Negative square root
if req.Number < 0 {
    return nil, status.Errorf(codes.InvalidArgument, "cannot calculate square root of negative number: %.2f", req.Number)
}
```

### Source Code

### Server (task2/server/main.go)
```go=
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net"

	calcpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type calculatorServer struct {
	calcpb.UnimplementedCalculatorServer
	history []string
}

func (s *calculatorServer) Calculate(ctx context.Context, req *calcpb.CalculateRequest) (*calcpb.CalculateResponse, error) {
	log.Printf("Calculate: %.2f %s %.2f", req.A, req.Operation, req.B)

	var result float32

	switch req.Operation {
	case "add":
		result = req.A + req.B
	case "subtract":
		result = req.A - req.B
	case "multiply":
		result = req.A * req.B
	case "divide":
		if req.B == 0 {
			return nil, status.Errorf(codes.InvalidArgument, "cannot divide by zero")
		}
		result = req.A / req.B
	default:
		return nil, status.Errorf(codes.InvalidArgument, "unknown operation: %s", req.Operation)
	}

	historyEntry := fmt.Sprintf("%.2f %s %.2f = %.2f", req.A, req.Operation, req.B, result)
	s.history = append(s.history, historyEntry)

	return &calcpb.CalculateResponse{Result: result, Operation: req.Operation}, nil
}

func (s *calculatorServer) SquareRoot(ctx context.Context, req *calcpb.SquareRootRequest) (*calcpb.SquareRootResponse, error) {
	log.Printf("SquareRoot: %.2f", req.Number)

	if req.Number < 0 {
		return nil, status.Errorf(codes.InvalidArgument,
			"cannot calculate square root of negative number: %.2f", req.Number)
	}

	result := float32(math.Sqrt(float64(req.Number)))
	historyEntry := fmt.Sprintf("sqrt(%.2f) = %.2f", req.Number, result)
	s.history = append(s.history, historyEntry)

	return &calcpb.SquareRootResponse{Result: result}, nil
}

func (s *calculatorServer) GetHistory(ctx context.Context, req *calcpb.HistoryRequest) (*calcpb.HistoryResponse, error) {
	log.Println("GetHistory called")

	return &calcpb.HistoryResponse{
		Calculations: s.history,
		Count:        int32(len(s.history)),
	}, nil
}

func main() {
	lis, _ := net.Listen("tcp", ":50051")
	grpcServer := grpc.NewServer()
	calcpb.RegisterCalculatorServer(grpcServer, &calculatorServer{})
	log.Println("gRPC Calculator server listening on :50051")
	grpcServer.Serve(lis)
}
```

### Client (task2/client/main.go)
```go=
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	calcpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	conn, _ := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()

	client := calcpb.NewCalculatorClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test 1: Addition
	fmt.Println("=== Test 1: Addition ===")
	resp, _ := client.Calculate(ctx, &calcpb.CalculateRequest{A: 10, B: 5, Operation: "add"})
	fmt.Printf("Result: %.2f + %.2f = %.2f\n", 10.0, 5.0, resp.Result)

	// Test 2: Division
	fmt.Println("\n=== Test 2: Division ===")
	resp, _ = client.Calculate(ctx, &calcpb.CalculateRequest{A: 20, B: 4, Operation: "divide"})
	fmt.Printf("Result: %.2f / %.2f = %.2f\n", 20.0, 4.0, resp.Result)

	// Test 3: Division by zero
	fmt.Println("\n=== Test 3: Division by Zero ===")
	_, err := client.Calculate(ctx, &calcpb.CalculateRequest{A: 10, B: 0, Operation: "divide"})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Expected error: %s\n", st.Message())
	}

	// Test 4: Square root
	fmt.Println("\n=== Test 4: Square Root ===")
	resp2, _ := client.SquareRoot(ctx, &calcpb.SquareRootRequest{Number: 16})
	fmt.Printf("Result: sqrt(%.2f) = %.2f\n", 16.0, resp2.Result)

	// Test 5: Negative square root
	fmt.Println("\n=== Test 5: Negative Square Root ===")
	_, err = client.SquareRoot(ctx, &calcpb.SquareRootRequest{Number: -4})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Expected error: %s\n", st.Message())
	}

	// Test 6: History
	fmt.Println("\n=== Test 6: History ===")
	historyResp, _ := client.GetHistory(ctx, &calcpb.HistoryRequest{})
	fmt.Printf("Calculations: %d\n", historyResp.Count)
	for i, calc := range historyResp.Calculations {
		fmt.Printf("%d. %s\n", i+1, calc)
	}
}
```

### Output
```
=== Test 1: Addition ===
Result: 10.00 + 5.00 = 15.00

=== Test 2: Division ===
Result: 20.00 / 4.00 = 5.00

=== Test 3: Division by Zero ===
Expected error: cannot divide by zero

=== Test 4: Square Root ===
Result: sqrt(16.00) = 4.00

=== Test 5: Negative Square Root ===
Expected error: cannot calculate square root of negative number: -4.00

=== Test 6: History ===
Calculations: 3
1. 10.00 add 5.00 = 15.00
2. 20.00 divide 4.00 = 5.00
3. sqrt(16.00) = 4.00
```

---

## Task 3: Book Catalog Service with Database (20 points)

### Objective
Build a production-ready microservice with database persistence using SQLite for book storage and CRUD operations.

### Architecture

```
+------------+       gRPC        +-------------------+
|   Client   | <--------------->  Book Catalog     |
|            |                   |  Server           |
+------------+                   |  (:50051)         |
                                +---------+---------+
                                          |
                                   +------+------+
                                   |   SQLite    |
                                   |  books.db   |
                                   +-------------+
```

### Key Components:

**1. Database Setup with SQLite:**
```go
func initDB() (*sql.DB, error) {
    db, err := sql.Open("sqlite3", "./books.db")

    // Create table
    _, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS books (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            title TEXT NOT NULL,
            author TEXT NOT NULL,
            isbn TEXT,
            price REAL NOT NULL,
            stock INTEGER DEFAULT 0,
            published_year INTEGER
        )
    `)

    // Seed data (5 books)
    ...
}
```

**2. Using Context with Database:**
```go
// Always use Context versions of DB methods
err := s.db.QueryRowContext(ctx, "SELECT ...", req.Id).Scan(&book.Id, ...)
// Enables:
// - Cancellation when client disconnects
// - Timeout respect
// - Tracing
```

**3. Error Handling with gRPC Status Codes:**
```go
if err == sql.ErrNoRows {
    return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id)
}
if err != nil {
    return nil, status.Errorf(codes.Internal, "database error: %v", err)
}
```

**4. Pagination:**
```go
page := req.Page
if page < 1 { page = 1 }
pageSize := req.PageSize
if pageSize < 1 || pageSize > 100 { pageSize = 20 }

offset := (page - 1) * pageSize

rows, _ := s.db.QueryContext(ctx,
    "SELECT ... FROM books LIMIT ? OFFSET ?", pageSize, offset)
```

**5. Input Validation:**
```go
if req.Title == "" || req.Author == "" {
    return nil, status.Error(codes.InvalidArgument, "title and author are required")
}
if req.Price <= 0 {
    return nil, status.Error(codes.InvalidArgument, "price must be positive")
}
```

### Source Code

### Server (task3/server/main.go)
```go=
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"

	bookpb "book-catalog-grpc/proto"
	_ "github.com/mattn/go-sqlite3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type bookCatalogServer struct {
	bookpb.UnimplementedBookCatalogServer
	db *sql.DB
}

func newServer(db *sql.DB) *bookCatalogServer {
	return &bookCatalogServer{db: db}
}

func (s *bookCatalogServer) GetBook(ctx context.Context, req *bookpb.GetBookRequest) (*bookpb.GetBookResponse, error) {
	log.Printf("GetBook called: id=%d", req.Id)

	var book bookpb.Book
	err := s.db.QueryRowContext(ctx,
		"SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE id = ?",
		req.Id,
	).Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)

	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id)
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "database error: %v", err)
	}

	return &bookpb.GetBookResponse{Book: &book}, nil
}

func (s *bookCatalogServer) CreateBook(ctx context.Context, req *bookpb.CreateBookRequest) (*bookpb.CreateBookResponse, error) {
	log.Printf("CreateBook called: title=%s", req.Title)

	if req.Title == "" || req.Author == "" {
		return nil, status.Error(codes.InvalidArgument, "title and author are required")
	}
	if req.Price <= 0 {
		return nil, status.Error(codes.InvalidArgument, "price must be positive")
	}

	result, err := s.db.ExecContext(ctx,
		"INSERT INTO books (title, author, isbn, price, stock, published_year) VALUES (?, ?, ?, ?, ?, ?)",
		req.Title, req.Author, req.Isbn, req.Price, req.Stock, req.PublishedYear,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create book: %v", err)
	}

	id, _ := result.LastInsertId()

	book := &bookpb.Book{
		Id:            int32(id),
		Title:         req.Title,
		Author:        req.Author,
		Isbn:          req.Isbn,
		Price:         req.Price,
		Stock:         req.Stock,
		PublishedYear: req.PublishedYear,
	}

	return &bookpb.CreateBookResponse{Book: book}, nil
}

func (s *bookCatalogServer) UpdateBook(ctx context.Context, req *bookpb.UpdateBookRequest) (*bookpb.UpdateBookResponse, error) {
	log.Printf("UpdateBook called: id=%d", req.Id)

	if req.Title == "" || req.Author == "" {
		return nil, status.Error(codes.InvalidArgument, "title and author are required")
	}

	result, err := s.db.ExecContext(ctx,
		"UPDATE books SET title=?, author=?, isbn=?, price=?, stock=?, published_year=? WHERE id=?",
		req.Title, req.Author, req.Isbn, req.Price, req.Stock, req.PublishedYear, req.Id,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update book: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id)
	}

	book := &bookpb.Book{
		Id:            req.Id,
		Title:         req.Title,
		Author:        req.Author,
		Isbn:          req.Isbn,
		Price:         req.Price,
		Stock:         req.Stock,
		PublishedYear: req.PublishedYear,
	}

	return &bookpb.UpdateBookResponse{Book: book}, nil
}

func (s *bookCatalogServer) DeleteBook(ctx context.Context, req *bookpb.DeleteBookRequest) (*bookpb.DeleteBookResponse, error) {
	log.Printf("DeleteBook called: id=%d", req.Id)

	result, err := s.db.ExecContext(ctx, "DELETE FROM books WHERE id = ?", req.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete book: %v", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id)
	}

	return &bookpb.DeleteBookResponse{
		Success: true,
		Message: fmt.Sprintf("Book %d deleted successfully", req.Id),
	}, nil
}

func (s *bookCatalogServer) ListBooks(ctx context.Context, req *bookpb.ListBooksRequest) (*bookpb.ListBooksResponse, error) {
	log.Printf("ListBooks called: page=%d, pageSize=%d", req.Page, req.PageSize)

	page := req.Page
	if page < 1 { page = 1 }
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }

	offset := (page - 1) * pageSize

	var total int32
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM books").Scan(&total)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to count books: %v", err)
	}

	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, author, isbn, price, stock, published_year FROM books LIMIT ? OFFSET ?",
		pageSize, offset,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to list books: %v", err)
	}
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		err := rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn,
			&book.Price, &book.Stock, &book.PublishedYear)
		if err != nil { continue }
		books = append(books, &book)
	}

	return &bookpb.ListBooksResponse{
		Books:    books,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil { return nil, err }

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			isbn TEXT,
			price REAL NOT NULL,
			stock INTEGER DEFAULT 0,
			published_year INTEGER
		)
	`)
	if err != nil { return nil, err }

	var count int
	db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if count == 0 {
		books := []struct {
			title, author, isbn string
			price float32; stock, year int
		}{
			{"The Go Programming Language", "Alan Donovan", "978-0134190440", 39.99, 15, 2015},
			{"Clean Code", "Robert Martin", "978-0132350884", 42.50, 20, 2008},
			{"Design Patterns", "Gang of Four", "978-0201633610", 54.99, 8, 1994},
			{"Introduction to Algorithms", "Thomas H. Cormen", "978-0262033848", 89.99, 10, 2009},
			{"The Pragmatic Programmer", "David Thomas", "978-0135957059", 49.99, 12, 2019},
		}
		for _, b := range books {
			db.Exec("INSERT INTO books (title, author, isbn, price, stock, published_year) VALUES (?, ?, ?, ?, ?, ?)",
				b.title, b.author, b.isbn, b.price, b.stock, b.year)
		}
		log.Println("Database seeded with sample books")
	}

	return db, nil
}

func main() {
	db, err := initDB()
	if err != nil { log.Fatalf("Failed to initialize database: %v", err) }
	defer db.Close()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil { log.Fatalf("Failed to listen: %v", err) }

	grpcServer := grpc.NewServer()
	bookpb.RegisterBookCatalogServer(grpcServer, newServer(db))

	log.Println("gRPC BookCatalog server listening on :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
```

### Client (task3/client/main.go)
```go=
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	bookpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, _ := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()

	client := bookpb.NewBookCatalogClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Test 1: List all books
	fmt.Println("=== Test 1: List All Books ===")
	listResp, _ := client.ListBooks(ctx, &bookpb.ListBooksRequest{Page: 1, PageSize: 10})
	fmt.Printf("Total books: %d\n", listResp.Total)
	for i, book := range listResp.Books {
		fmt.Printf("%d. %s by %s - $%.2f\n", i+1, book.Title, book.Author, book.Price)
	}

	// Test 2: Get specific book
	fmt.Println("\n=== Test 2: Get Book ===")
	getResp, _ := client.GetBook(ctx, &bookpb.GetBookRequest{Id: 1})
	book := getResp.Book
	fmt.Printf("Book ID: %d\nTitle: %s\nAuthor: %s\nPrice: $%.2f\nStock: %d\n",
		book.Id, book.Title, book.Author, book.Price, book.Stock)

	// Test 3: Create new book
	fmt.Println("\n=== Test 3: Create Book ===")
	createResp, _ := client.CreateBook(ctx, &bookpb.CreateBookRequest{
		Title: "Learning Go", Author: "Jon Bodner", Isbn: "978-1492077213",
		Price: 44.99, Stock: 10, PublishedYear: 2021,
	})
	fmt.Printf("Created book ID: %d\nTitle: %s\n", createResp.Book.Id, createResp.Book.Title)

	// Test 4: Update book
	fmt.Println("\n=== Test 4: Update Book ===")
	updateResp, _ := client.UpdateBook(ctx, &bookpb.UpdateBookRequest{
		Id: 1, Title: "The Go Programming Language (2nd Edition)",
		Author: "Alan Donovan", Isbn: "978-0134190440",
		Price: 35.99, Stock: 25, PublishedYear: 2015,
	})
	fmt.Printf("Updated book: %s\nNew price: $%.2f\n", updateResp.Book.Title, updateResp.Book.Price)

	// Test 5: Delete book
	fmt.Println("\n=== Test 5: Delete Book ===")
	deleteResp, _ := client.DeleteBook(ctx, &bookpb.DeleteBookRequest{Id: 6})
	fmt.Printf("%s\n", deleteResp.Message)

	// Test 6: Pagination
	fmt.Println("\n=== Test 6: Pagination ===")
	page1Resp, _ := client.ListBooks(ctx, &bookpb.ListBooksRequest{Page: 1, PageSize: 3})
	page2Resp, _ := client.ListBooks(ctx, &bookpb.ListBooksRequest{Page: 2, PageSize: 3})
	fmt.Printf("Page 1: %d books\n", len(page1Resp.Books))
	fmt.Printf("Page 2: %d books\n", len(page2Resp.Books))

	fmt.Println("\nAll tests completed!")
}
```

### Output
```
=== Test 1: List All Books ===
Total books: 5
1. The Go Programming Language by Alan Donovan - $39.99
2. Clean Code by Robert Martin - $42.50
3. Design Patterns by Gang of Four - $54.99
4. Introduction to Algorithms by Thomas H. Cormen - $89.99
5. The Pragmatic Programmer by David Thomas - $49.99

=== Test 2: Get Book ===
Book ID: 1
Title: The Go Programming Language
Author: Alan Donovan
Price: $39.99
Stock: 15

=== Test 3: Create Book ===
Created book ID: 6
Title: Learning Go

=== Test 4: Update Book ===
Updated book: The Go Programming Language (2nd Edition)
New price: $35.99

=== Test 5: Delete Book ===
Book 6 deleted successfully

=== Test 6: Pagination ===
Page 1: 3 books
Page 2: 2 books
```

---

## Task 4: Advanced Search and Error Handling (20 points)

### Objective
Extend the Book Catalog service with search, filter, and statistics. Learn production-grade error handling.

### New Features:

**1. SearchBooks:** Search by title, author, ISBN, or all fields
```go
func (s *bookCatalogServer) SearchBooks(ctx context.Context, req *bookpb.SearchBooksRequest) (*pb.SearchBooksResponse, error) {
    searchPattern := "%" + strings.ToLower(req.Query) + "%"

    switch req.Field {
    case "title":
        sqlQuery = "SELECT ... FROM books WHERE LOWER(title) LIKE ?"
    case "author":
        sqlQuery = "SELECT ... FROM books WHERE LOWER(author) LIKE ?"
    case "all", "":
        sqlQuery = "SELECT ... WHERE LOWER(title) LIKE ? OR LOWER(author) LIKE ? OR isbn LIKE ?"
    }
    ...
}
```

**2. FilterBooks:** Filter by price range and year range
```go
query := "SELECT ... FROM books WHERE 1=1"
if req.MinPrice > 0 {
    query += " AND price >= ?"
}
if req.MaxPrice > 0 {
    query += " AND price <= ?"
}
// Dynamic query building
```

**3. GetStats:** Calculate statistics
```go
s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM books").Scan(&stats.TotalBooks)
s.db.QueryRowContext(ctx, "SELECT COALESCE(AVG(price), 0)").Scan(&stats.AveragePrice)
s.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(stock), 0)").Scan(&stats.TotalStock)
s.db.QueryRowContext(ctx, "SELECT COALESCE(MIN(published_year), 0)").Scan(&stats.EarliestYear)
s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(published_year), 0)").Scan(&stats.LatestYear)
```

### gRPC Status Codes Reference:
| Code | Meaning | When to use |
|------|---------|-------------|
| OK | Success | Default, don't return explicitly |
| InvalidArgument | Bad input | Invalid parameters |
| NotFound | Missing resource | ID not in database |
| Internal | Server error | Database errors, bugs |

### Source Code

### Server (task4/server/main.go) - Search/Filter/Stats section
```go=
// ==================== TASK 4: Search & Filter ====================

func (s *bookCatalogServer) SearchBooks(ctx context.Context, req *bookpb.SearchBooksRequest) (*bookpb.SearchBooksResponse, error) {
	log.Printf("SearchBooks: query=%s, field=%s", req.Query, req.Field)

	if req.Query == "" {
		return nil, status.Error(codes.InvalidArgument, "search query required")
	}

	var sqlQuery string
	var args []interface{}

	searchPattern := "%" + strings.ToLower(req.Query) + "%"

	switch req.Field {
	case "title":
		sqlQuery = "SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE LOWER(title) LIKE ?"
		args = []interface{}{searchPattern}
	case "author":
		sqlQuery = "SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE LOWER(author) LIKE ?"
		args = []interface{}{searchPattern}
	case "isbn":
		sqlQuery = "SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE isbn LIKE ?"
		args = []interface{}{searchPattern}
	case "all", "":
		sqlQuery = `SELECT id, title, author, isbn, price, stock, published_year
		            FROM books
		            WHERE LOWER(title) LIKE ? OR LOWER(author) LIKE ? OR isbn LIKE ?`
		args = []interface{}{searchPattern, searchPattern, searchPattern}
	default:
		return nil, status.Errorf(codes.InvalidArgument, "invalid field: %s", req.Field)
	}

	rows, err := s.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "search failed: %v", err)
	}
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		err := rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn,
			&book.Price, &book.Stock, &book.PublishedYear)
		if err != nil { continue }
		books = append(books, &book)
	}

	return &bookpb.SearchBooksResponse{Books: books, Count: int32(len(books)), Query: req.Query}, nil
}

func (s *bookCatalogServer) FilterBooks(ctx context.Context, req *bookpb.FilterBooksRequest) (*bookpb.FilterBooksResponse, error) {
	log.Printf("FilterBooks: price[%.2f-%.2f], year[%d-%d]",
		req.MinPrice, req.MaxPrice, req.MinYear, req.MaxYear)

	if req.MinPrice < 0 || req.MaxPrice < 0 {
		return nil, status.Error(codes.InvalidArgument, "price cannot be negative")
	}
	if req.MinPrice > 0 && req.MaxPrice > 0 && req.MinPrice > req.MaxPrice {
		return nil, status.Error(codes.InvalidArgument, "min_price cannot be greater than max_price")
	}

	query := "SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE 1=1"
	var args []interface{}

	if req.MinPrice > 0 {
		query += " AND price >= ?"
		args = append(args, req.MinPrice)
	}
	if req.MaxPrice > 0 {
		query += " AND price <= ?"
		args = append(args, req.MaxPrice)
	}
	if req.MinYear > 0 {
		query += " AND published_year >= ?"
		args = append(args, req.MinYear)
	}
	if req.MaxYear > 0 {
		query += " AND published_year <= ?"
		args = append(args, req.MaxYear)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "filter failed: %v", err)
	}
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		err := rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn,
			&book.Price, &book.Stock, &book.PublishedYear)
		if err != nil { continue }
		books = append(books, &book)
	}

	return &bookpb.FilterBooksResponse{Books: books, Count: int32(len(books))}, nil
}

func (s *bookCatalogServer) GetStats(ctx context.Context, req *bookpb.GetStatsRequest) (*bookpb.GetStatsResponse, error) {
	log.Println("GetStats called")

	var stats bookpb.GetStatsResponse

	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM books").Scan(&stats.TotalBooks)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(AVG(price), 0) FROM books").Scan(&stats.AveragePrice)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(stock), 0) FROM books").Scan(&stats.TotalStock)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(MIN(published_year), 0) FROM books").Scan(&stats.EarliestYear)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(published_year), 0) FROM books").Scan(&stats.LatestYear)

	return &stats, nil
}
```

### Client (task4/client/main.go)
```go=
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	bookpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

func main() {
	conn, _ := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer conn.Close()

	client := bookpb.NewBookCatalogClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Seed data
	client.CreateBook(ctx, &bookpb.CreateBookRequest{
		Title: "Clean Architecture", Author: "Robert Martin",
		Isbn: "978-0132350990", Price: 44.99, Stock: 12, PublishedYear: 2017,
	})

	// Test 1: Search by Title
	fmt.Println("=== Test 1: Search by Title ===")
	searchResp, _ := client.SearchBooks(ctx, &bookpb.SearchBooksRequest{Query: "go", Field: "title"})
	fmt.Printf("Searching for \"go\"...\nFound %d books:\n", searchResp.Count)
	for _, book := range searchResp.Books {
		fmt.Printf("- %s by %s\n", book.Title, book.Author)
	}

	// Test 2: Search by Author
	fmt.Println("\n=== Test 2: Search by Author ===")
	searchResp, _ = client.SearchBooks(ctx, &bookpb.SearchBooksRequest{Query: "Martin", Field: "author"})
	fmt.Printf("Searching for \"Martin\"...\nFound %d books:\n", searchResp.Count)
	for _, book := range searchResp.Books {
		fmt.Printf("- %s by %s\n", book.Title, book.Author)
	}

	// Test 3: Filter by Price
	fmt.Println("\n=== Test 3: Filter by Price ===")
	filterResp, _ := client.FilterBooks(ctx, &bookpb.FilterBooksRequest{MinPrice: 20, MaxPrice: 45})
	fmt.Printf("Books between $20.00 and $45.00:\nFound %d books\n", filterResp.Count)
	for _, book := range filterResp.Books {
		fmt.Printf("- %s - $%.2f\n", book.Title, book.Price)
	}

	// Test 4: Filter by Year
	fmt.Println("\n=== Test 4: Filter by Year ===")
	filterResp, _ = client.FilterBooks(ctx, &bookpb.FilterBooksRequest{MinYear: 2010})
	fmt.Printf("Books published after 2010:\nFound %d books\n", filterResp.Count)
	for _, book := range filterResp.Books {
		fmt.Printf("- %s (%d)\n", book.Title, book.PublishedYear)
	}

	// Test 5: Get Statistics
	fmt.Println("\n=== Test 5: Get Statistics ===")
	statsResp, _ := client.GetStats(ctx, &bookpb.GetStatsRequest{})
	fmt.Printf("Total books: %d\nAverage price: $%.2f\n", statsResp.TotalBooks, statsResp.AveragePrice)
	fmt.Printf("Total stock: %d\n", statsResp.TotalStock)
	fmt.Printf("Year range: %d - %d\n", statsResp.EarliestYear, statsResp.LatestYear)

	// Test 6: Error Cases
	fmt.Println("\n=== Test 6: Error Cases ===")
	_, err := client.SearchBooks(ctx, &bookpb.SearchBooksRequest{Query: "", Field: "all"})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Empty search query: Error: %s\n", st.Message())
	}

	_, err = client.FilterBooks(ctx, &bookpb.FilterBooksRequest{MinPrice: 100, MaxPrice: 50})
	if err != nil {
		st, _ := status.FromError(err)
		fmt.Printf("Invalid price range: Error: %s\n", st.Message())
	}

	fmt.Println("\nAll tests completed!")
}
```

### Output
```
=== Test 1: Search by Title ===
Searching for "go"...
Found 2 books:
- The Go Programming Language (2nd Edition) by Alan Donovan
- Introduction to Algorithms by Thomas H. Cormen

=== Test 2: Search by Author ===
Searching for "Martin"...
Found 2 books:
- Clean Code by Robert Martin
- Clean Architecture by Robert Martin

=== Test 3: Filter by Price ===
Books between $20.00 and $45.00:
Found 3 books
- The Go Programming Language (2nd Edition) - $35.99
- Clean Code - $42.50
- Clean Architecture - $44.99

=== Test 4: Filter by Year ===
Books published after 2010:
Found 3 books
- The Go Programming Language (2nd Edition) (2015)
- The Pragmatic Programmer (2019)
- Clean Architecture (2017)

=== Test 5: Get Statistics ===
Total books: 6
Average price: $53.08
Total stock: 87
Year range: 1994 - 2019

=== Test 6: Error Cases ===
Empty search query: Error: search query required
Invalid price range: Error: min_price cannot be greater than max_price
```

---

## Task 5: Complete Microservice with Multiple Services (25 points) - REQUIRED

### Objective
Build a multi-service system with service-to-service communication — a pattern used in production systems.

### Microservice Architecture

```
+------------+       gRPC        +------------------+
|   Client   | <-------------->  Author Service  |
|            |                   |  (:50052)        |
+------------+                   +--------+---------+
                                         | gRPC
                                         | GetAuthorBooks
                                         v
                               +------------------+
                               |  Book Service    |
                               |  (:50051)        |
                               +--------+---------+
                                         |
                                   +-----+-----+
                                   |  SQLite   |
                                   |books.db   |
                                   +-----------+
```

### Service-to-Service Communication:

Author service calls Book service as a client:
```go
type authorCatalogServer struct {
    authorpb.UnimplementedAuthorCatalogServer
    db         *sql.DB
    bookClient bookpb.BookCatalogClient  // Client to Book service
}

// When client calls GetAuthorBooks
func (s *authorCatalogServer) GetAuthorBooks(ctx context.Context, req *authorpb.GetAuthorBooksRequest) (*authorpb.GetAuthorBooksResponse, error) {
    // 1. Get author from local database
    var author authorpb.Author
    s.db.QueryRowContext(ctx, "SELECT ... FROM authors WHERE id = ?", req.AuthorId)

    // 2. Call Book service to get books (service-to-service)
    bookResp, err := s.bookClient.GetBooksByAuthor(ctx, &bookpb.GetBooksByAuthorRequest{
        AuthorId:   req.AuthorId,
        AuthorName: author.Name,
    })

    // 3. Convert and return
    for _, book := range bookResp.Books {
        bookSummaries = append(bookSummaries, &authorpb.BookSummary{...})
    }
}
```

### Author Service Database:
```go
_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS authors (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL,
        bio TEXT,
        birth_year INTEGER,
        country TEXT
    )
`)
```

### Source Code

### Book Service Server (task5/book_service/server/main.go)
```go=
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"strings"

	bookpb "book-catalog-grpc/proto"
	_ "github.com/mattn/go-sqlite3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type bookCatalogServer struct {
	bookpb.UnimplementedBookCatalogServer
	db *sql.DB
}

func newServer(db *sql.DB) *bookCatalogServer {
	return &bookCatalogServer{db: db}
}

func (s *bookCatalogServer) GetBook(ctx context.Context, req *bookpb.GetBookRequest) (*bookpb.GetBookResponse, error) {
	var book bookpb.Book
	err := s.db.QueryRowContext(ctx,
		"SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE id = ?",
		req.Id,
	).Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)

	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id)
	}
	return &bookpb.GetBookResponse{Book: &book}, nil
}

func (s *bookCatalogServer) CreateBook(ctx context.Context, req *bookpb.CreateBookRequest) (*bookpb.CreateBookResponse, error) {
	if req.Title == "" || req.Author == "" {
		return nil, status.Error(codes.InvalidArgument, "title and author are required")
	}
	if req.Price <= 0 {
		return nil, status.Error(codes.InvalidArgument, "price must be positive")
	}

	result, err := s.db.ExecContext(ctx,
		"INSERT INTO books (title, author, isbn, price, stock, published_year) VALUES (?, ?, ?, ?, ?, ?)",
		req.Title, req.Author, req.Isbn, req.Price, req.Stock, req.PublishedYear,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create book: %v", err)
	}

	id, _ := result.LastInsertId()
	book := &bookpb.Book{
		Id: int32(id), Title: req.Title, Author: req.Author,
		Isbn: req.Isbn, Price: req.Price, Stock: req.Stock, PublishedYear: req.PublishedYear,
	}
	return &bookpb.CreateBookResponse{Book: book}, nil
}

func (s *bookCatalogServer) UpdateBook(ctx context.Context, req *bookpb.UpdateBookRequest) (*bookpb.UpdateBookResponse, error) {
	result, err := s.db.ExecContext(ctx,
		"UPDATE books SET title=?, author=?, isbn=?, price=?, stock=?, published_year=? WHERE id=?",
		req.Title, req.Author, req.Isbn, req.Price, req.Stock, req.PublishedYear, req.Id,
	)
	if err != nil { return nil, status.Errorf(codes.Internal, "failed to update book: %v", err) }
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 { return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id) }

	book := &bookpb.Book{
		Id: req.Id, Title: req.Title, Author: req.Author,
		Isbn: req.Isbn, Price: req.Price, Stock: req.Stock, PublishedYear: req.PublishedYear,
	}
	return &bookpb.UpdateBookResponse{Book: book}, nil
}

func (s *bookCatalogServer) DeleteBook(ctx context.Context, req *bookpb.DeleteBookRequest) (*bookpb.DeleteBookResponse, error) {
	result, err := s.db.ExecContext(ctx, "DELETE FROM books WHERE id = ?", req.Id)
	if err != nil { return nil, status.Errorf(codes.Internal, "failed to delete: %v", err) }
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 { return nil, status.Errorf(codes.NotFound, "book not found: id=%d", req.Id) }
	return &bookpb.DeleteBookResponse{Success: true, Message: fmt.Sprintf("Book %d deleted", req.Id)}, nil
}

func (s *bookCatalogServer) ListBooks(ctx context.Context, req *bookpb.ListBooksRequest) (*bookpb.ListBooksResponse, error) {
	page := req.Page
	if page < 1 { page = 1 }
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }
	offset := (page - 1) * pageSize

	var total int32
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM books").Scan(&total)

	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, author, isbn, price, stock, published_year FROM books LIMIT ? OFFSET ?",
		pageSize, offset)
	if err != nil { return nil, status.Errorf(codes.Internal, "failed: %v", err) }
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)
		books = append(books, &book)
	}
	return &bookpb.ListBooksResponse{Books: books, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *bookCatalogServer) SearchBooks(ctx context.Context, req *bookpb.SearchBooksRequest) (*bookpb.SearchBooksResponse, error) {
	if req.Query == "" { return nil, status.Error(codes.InvalidArgument, "search query required") }
	searchPattern := "%" + strings.ToLower(req.Query) + "%"

	var sqlQuery string
	switch req.Field {
	case "title": sqlQuery = "SELECT ... WHERE LOWER(title) LIKE ?"
	case "author": sqlQuery = "SELECT ... WHERE LOWER(author) LIKE ?"
	default: sqlQuery = "SELECT ... WHERE LOWER(title) LIKE ? OR LOWER(author) LIKE ? OR isbn LIKE ?"
	}

	rows, _ := s.db.QueryContext(ctx, sqlQuery, searchPattern, searchPattern, searchPattern)
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)
		books = append(books, &book)
	}
	return &bookpb.SearchBooksResponse{Books: books, Count: int32(len(books))}, nil
}

func (s *bookCatalogServer) FilterBooks(ctx context.Context, req *bookpb.FilterBooksRequest) (*bookpb.FilterBooksResponse, error) {
	query := "SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE 1=1"
	var args []interface{}
	if req.MinPrice > 0 { query += " AND price >= ?"; args = append(args, req.MinPrice) }
	if req.MaxPrice > 0 { query += " AND price <= ?"; args = append(args, req.MaxPrice) }
	if req.MinYear > 0 { query += " AND published_year >= ?"; args = append(args, req.MinYear) }
	if req.MaxYear > 0 { query += " AND published_year <= ?"; args = append(args, req.MaxYear) }

	rows, _ := s.db.QueryContext(ctx, query, args...)
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)
		books = append(books, &book)
	}
	return &bookpb.FilterBooksResponse{Books: books, Count: int32(len(books))}, nil
}

func (s *bookCatalogServer) GetStats(ctx context.Context, req *bookpb.GetStatsRequest) (*bookpb.GetStatsResponse, error) {
	var stats bookpb.GetStatsResponse
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM books").Scan(&stats.TotalBooks)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(AVG(price), 0) FROM books").Scan(&stats.AveragePrice)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(stock), 0) FROM books").Scan(&stats.TotalStock)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(MIN(published_year), 0) FROM books").Scan(&stats.EarliestYear)
	s.db.QueryRowContext(ctx, "SELECT COALESCE(MAX(published_year), 0) FROM books").Scan(&stats.LatestYear)
	return &stats, nil
}

// Task 5: GetBooksByAuthor - called by Author service
func (s *bookCatalogServer) GetBooksByAuthor(ctx context.Context, req *bookpb.GetBooksByAuthorRequest) (*bookpb.GetBooksByAuthorResponse, error) {
	log.Printf("GetBooksByAuthor: author_id=%d, author_name=%s", req.AuthorId, req.AuthorName)
	if req.AuthorName == "" { return nil, status.Error(codes.InvalidArgument, "author_name is required") }

	searchPattern := "%" + strings.ToLower(req.AuthorName) + "%"
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, title, author, isbn, price, stock, published_year FROM books WHERE LOWER(author) LIKE ?",
		searchPattern)
	if err != nil { return nil, status.Errorf(codes.Internal, "failed: %v", err) }
	defer rows.Close()

	var books []*bookpb.Book
	for rows.Next() {
		var book bookpb.Book
		rows.Scan(&book.Id, &book.Title, &book.Author, &book.Isbn, &book.Price, &book.Stock, &book.PublishedYear)
		books = append(books, &book)
	}
	return &bookpb.GetBooksByAuthorResponse{Books: books, Count: int32(len(books))}, nil
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil { return nil, err }

	db.Exec(`CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL, author TEXT NOT NULL, isbn TEXT,
		price REAL NOT NULL, stock INTEGER DEFAULT 0, published_year INTEGER)`)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO books VALUES (?,?,?,?,?,?,?)", nil, "The Go Programming Language", "Alan Donovan", "978-0134190440", 39.99, 15, 2015)
		db.Exec("INSERT INTO books VALUES (?,?,?,?,?,?,?)", nil, "Clean Code", "Robert Martin", "978-0132350884", 42.50, 20, 2008)
		db.Exec("INSERT INTO books VALUES (?,?,?,?,?,?,?)", nil, "Design Patterns", "Gang of Four", "978-0201633610", 54.99, 8, 1994)
		db.Exec("INSERT INTO books VALUES (?,?,?,?,?,?,?)", nil, "Introduction to Algorithms", "Thomas H. Cormen", "978-0262033848", 89.99, 10, 2009)
		db.Exec("INSERT INTO books VALUES (?,?,?,?,?,?,?)", nil, "The Pragmatic Programmer", "David Thomas", "978-0135957059", 49.99, 12, 2019)
		log.Println("Book service database seeded")
	}
	return db, nil
}

func main() {
	db, _ := initDB()
	defer db.Close()

	lis, _ := net.Listen("tcp", ":50051")
	grpcServer := grpc.NewServer()
	bookpb.RegisterBookCatalogServer(grpcServer, newServer(db))
	log.Println("gRPC Book Catalog service listening on :50051")
	grpcServer.Serve(lis)
}
```

### Author Service Server (task5/author_service/server/main.go)
```go=
package main

import (
	"context"
	"database/sql"
	"log"
	"net"

	bookpb "book-catalog-grpc/proto"
	authorpb "book-catalog-grpc/proto"
	_ "github.com/mattn/go-sqlite3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type authorCatalogServer struct {
	authorpb.UnimplementedAuthorCatalogServer
	db         *sql.DB
	bookClient bookpb.BookCatalogClient  // Client to Book service
}

func newServer(db *sql.DB, bookClient bookpb.BookCatalogClient) *authorCatalogServer {
	return &authorCatalogServer{db: db, bookClient: bookClient}
}

func (s *authorCatalogServer) GetAuthor(ctx context.Context, req *authorpb.GetAuthorRequest) (*authorpb.GetAuthorResponse, error) {
	log.Printf("GetAuthor called: id=%d", req.Id)

	var author authorpb.Author
	err := s.db.QueryRowContext(ctx,
		"SELECT id, name, bio, birth_year, country FROM authors WHERE id = ?",
		req.Id,
	).Scan(&author.Id, &author.Name, &author.Bio, &author.BirthYear, &author.Country)

	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "author not found: id=%d", req.Id)
	}
	return &authorpb.GetAuthorResponse{Author: &author}, nil
}

func (s *authorCatalogServer) CreateAuthor(ctx context.Context, req *authorpb.CreateAuthorRequest) (*authorpb.CreateAuthorResponse, error) {
	log.Printf("CreateAuthor called: name=%s", req.Name)

	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	result, err := s.db.ExecContext(ctx,
		"INSERT INTO authors (name, bio, birth_year, country) VALUES (?, ?, ?, ?)",
		req.Name, req.Bio, req.BirthYear, req.Country,
	)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create author: %v", err)
	}

	id, _ := result.LastInsertId()

	author := &authorpb.Author{
		Id: int32(id), Name: req.Name, Bio: req.Bio,
		BirthYear: req.BirthYear, Country: req.Country,
	}

	return &authorpb.CreateAuthorResponse{Author: author}, nil
}

func (s *authorCatalogServer) ListAuthors(ctx context.Context, req *authorpb.ListAuthorsRequest) (*authorpb.ListAuthorsResponse, error) {
	log.Printf("ListAuthors called: page=%d, pageSize=%d", req.Page, req.PageSize)

	page := req.Page
	if page < 1 { page = 1 }
	pageSize := req.PageSize
	if pageSize < 1 || pageSize > 100 { pageSize = 20 }
	offset := (page - 1) * pageSize

	var total int32
	s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM authors").Scan(&total)

	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, bio, birth_year, country FROM authors LIMIT ? OFFSET ?",
		pageSize, offset)
	if err != nil { return nil, status.Errorf(codes.Internal, "failed: %v", err) }
	defer rows.Close()

	var authors []*authorpb.Author
	for rows.Next() {
		var author authorpb.Author
		rows.Scan(&author.Id, &author.Name, &author.Bio, &author.BirthYear, &author.Country)
		authors = append(authors, &author)
	}
	return &authorpb.ListAuthorsResponse{Authors: authors, Total: total}, nil
}

func (s *authorCatalogServer) GetAuthorBooks(ctx context.Context, req *authorpb.GetAuthorBooksRequest) (*authorpb.GetAuthorBooksResponse, error) {
	log.Printf("GetAuthorBooks: author_id=%d", req.AuthorId)

	// Get author from local database
	var author authorpb.Author
	err := s.db.QueryRowContext(ctx,
		"SELECT id, name, bio, birth_year, country FROM authors WHERE id = ?",
		req.AuthorId,
	).Scan(&author.Id, &author.Name, &author.Bio, &author.BirthYear, &author.Country)

	if err == sql.ErrNoRows {
		return nil, status.Errorf(codes.NotFound, "author not found: id=%d", req.AuthorId)
	}
	if err != nil {
		return nil, status.Errorf(codes.Internal, "database error: %v", err)
	}

	// Call Book service to get books by this author (SERVICE-TO-SERVICE COMMUNICATION)
	bookResp, err := s.bookClient.GetBooksByAuthor(ctx, &bookpb.GetBooksByAuthorRequest{
		AuthorId:   req.AuthorId,
		AuthorName: author.Name,
	})
	if err != nil {
		log.Printf("Failed to get books from Book service: %v", err)
		// Continue even if book service fails
		return &authorpb.GetAuthorBooksResponse{
			Author: &author, Books: nil, BookCount: 0,
		}, nil
	}

	// Convert books to BookSummary
	var bookSummaries []*authorpb.BookSummary
	for _, book := range bookResp.Books {
		bookSummaries = append(bookSummaries, &authorpb.BookSummary{
			Id: book.Id, Title: book.Title, Price: book.Price, PublishedYear: book.PublishedYear,
		})
	}

	return &authorpb.GetAuthorBooksResponse{
		Author: &author, Books: bookSummaries, BookCount: int32(len(bookSummaries)),
	}, nil
}

func connectToBookService() (bookpb.BookCatalogClient, error) {
	conn, err := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil { return nil, err }
	return bookpb.NewBookCatalogClient(conn), nil
}

func initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./authors.db")
	if err != nil { return nil, err }

	db.Exec(`CREATE TABLE IF NOT EXISTS authors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL, bio TEXT, birth_year INTEGER, country TEXT)`)

	var count int
	db.QueryRow("SELECT COUNT(*) FROM authors").Scan(&count)
	if count == 0 {
		db.Exec("INSERT INTO authors VALUES (?,?,?,?,?)", nil, "Robert Martin", "Software development expert", 1952, "USA")
		db.Exec("INSERT INTO authors VALUES (?,?,?,?,?)", nil, "Alan Donovan", "Software engineer at Google", 1970, "USA")
		db.Exec("INSERT INTO authors VALUES (?,?,?,?,?)", nil, "Martin Fowler", "Software development author", 1963, "UK")
		log.Println("Author service database seeded")
	}
	return db, nil
}

func main() {
	db, _ := initDB()
	defer db.Close()

	bookClient, _ := connectToBookService()

	lis, _ := net.Listen("tcp", ":50052")
	grpcServer := grpc.NewServer()
	authorpb.RegisterAuthorCatalogServer(grpcServer, newServer(db, bookClient))

	log.Println("gRPC Author Catalog service listening on :50052")
	log.Println("Connected to Book Catalog service on :50051")

	grpcServer.Serve(lis)
}
```

### Demo Client (task5/client/main.go)
```go=
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	authorpb "book-catalog-grpc/proto"
	bookpb "book-catalog-grpc/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Connect to Book service
	bookConn, _ := grpc.Dial("localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer bookConn.Close()

	// Connect to Author service
	authorConn, _ := grpc.Dial("localhost:50052",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	defer authorConn.Close()

	bookClient := bookpb.NewBookCatalogClient(bookConn)
	authorClient := authorpb.NewAuthorCatalogClient(authorConn)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Println("=== Microservice Demo ===\n")

	// 1. Create author
	fmt.Println("1. Creating author...")
	authorResp, _ := authorClient.CreateAuthor(ctx, &authorpb.CreateAuthorRequest{
		Name: "Martin Fowler", Bio: "Software development expert and speaker",
		BirthYear: 1963, Country: "UK",
	})
	fmt.Printf("Created author: %s (ID: %d)\n\n", authorResp.Author.Name, authorResp.Author.Id)

	// 2. Create books for this author
	fmt.Println("2. Creating books for author...")
	book1, _ := bookClient.CreateBook(ctx, &bookpb.CreateBookRequest{
		Title: "Refactoring", Author: authorResp.Author.Name,
		Isbn: "978-0134757599", Price: 49.99, Stock: 15, PublishedYear: 2018,
	})
	fmt.Printf("Created book: %s\n", book1.Book.Title)

	book2, _ := bookClient.CreateBook(ctx, &bookpb.CreateBookRequest{
		Title: "Patterns of Enterprise Application Architecture",
		Author: authorResp.Author.Name, Isbn: "978-0321127426",
		Price: 54.99, Stock: 8, PublishedYear: 2002,
	})
	fmt.Printf("Created book: %s\n\n", book2.Book.Title)

	// 3. Get author's books (CROSS-SERVICE CALL)
	fmt.Println("3. Fetching author's books (cross-service call)...")
	booksResp, _ := authorClient.GetAuthorBooks(ctx, &authorpb.GetAuthorBooksRequest{
		AuthorId: authorResp.Author.Id,
	})
	fmt.Printf("Author: %s\n", booksResp.Author.Name)
	fmt.Printf("Books written: %d\n", booksResp.BookCount)
	for i, book := range booksResp.Books {
		fmt.Printf("  %d. %s (%d) - $%.2f\n", i+1, book.Title, book.PublishedYear, book.Price)
	}

	// 4. List all authors
	fmt.Println("\n4. Listing all authors...")
	authorsResp, _ := authorClient.ListAuthors(ctx, &authorpb.ListAuthorsRequest{Page: 1, PageSize: 10})
	fmt.Printf("Total authors: %d\n", authorsResp.Total)
	for _, author := range authorsResp.Authors {
		fmt.Printf("- %s (%d) from %s\n", author.Name, author.BirthYear, author.Country)
	}

	// 5. Book service statistics
	fmt.Println("\n5. Book service statistics...")
	statsResp, _ := bookClient.GetStats(ctx, &bookpb.GetStatsRequest{})
	fmt.Printf("Total books: %d\n", statsResp.TotalBooks)
	fmt.Printf("Average price: $%.2f\n", statsResp.AveragePrice)
	fmt.Printf("Year range: %d - %d\n", statsResp.EarliestYear, statsResp.LatestYear)

	fmt.Println("\nMicroservice demo completed!")
}
```

### Output
```
=== Microservice Demo ===

1. Creating author...
Created author: Martin Fowler (ID: 4)

2. Creating books for author...
Created book: Refactoring
Created book: Patterns of Enterprise Application Architecture

3. Fetching author's books (cross-service call)...
Author: Martin Fowler
Books written: 2
  1. Refactoring (2018) - $49.99
  2. Patterns of Enterprise Application Architecture (2002) - $54.99

4. Listing all authors...
Total authors: 4
- Robert Martin (1952) from USA
- Alan Donovan (1970) from USA
- Martin Fowler (1963) from UK
- Martin Fowler (1963) from UK

5. Book service statistics...
Total books: 8
Average price: $52.93
Year range: 1994 - 2019

Microservice demo completed!
```

---

## Conclusion and Lessons Learned

### What We Learned:

1. **Protocol Buffers**: How to define messages, enums, nested types, and repeated fields. How to compile proto and use generated code.

2. **gRPC Service Implementation**: How to create a server, implement RPC methods, register services, and handle requests.

3. **Database Integration**: How to connect SQLite with gRPC service, use context correctly, and implement CRUD operations.

4. **Error Handling**: How to use gRPC status codes (InvalidArgument, NotFound, Internal, etc.) to return meaningful errors.

5. **Service-to-Service Communication**: How one service calls another service as a client — the core pattern of microservices.

### gRPC Best Practices:

:ballot_box_with_check: **Always embed UnimplementedServer** to ensure forward compatibility

:ballot_box_with_check: **Use Context** for all database operations to support cancellation and timeout

:ballot_box_with_check: **Validate input** before processing

:ballot_box_with_check: **Use correct status codes** (InvalidArgument, NotFound, Internal...)

:ballot_box_with_check: **Always defer conn.Close()** to avoid resource leaks

:ballot_box_with_check: **Set timeout** for client requests

:x: **Never change field numbers** in proto after deployment

### How to Run the Project:

```bash
cd book-catalog-grpc

# Task 1
go run task1_main.go

# Task 2
./task2_server &   # Terminal 1
./task2_client     # Terminal 2

# Task 3
./task3_server &
./task3_client

# Task 4
./task4_server &
./task4_client

# Task 5 (run both services at the same time)
./task5_book_server &
./task5_author_server &
./task5_client
```

### Score Summary:

| Task | Points |
|------|--------|
| Task 1: Protocol Buffers Basics | 15 points |
| Task 2: Calculator gRPC Service | 20 points |
| Task 3: Book Catalog + Database | 20 points |
| Task 4: Advanced Search & Error Handling | 20 points |
| Task 5: Complete Microservice System | 25 points |
| **Total** | **100 points** |
