Lab 06 REST API with Gin Framework - Sample Code Guide
Purpose: This guide contains detailed sample code with explanations to help you understand REST API development with Gin before attempting the lab tasks.

How to Use This Guide:

Read through each sample carefully
Run the sample code on your machine
Study the explanations to understand how it works
Test the APIs using curl commands provided
Then attempt the corresponding tasks in Lab_06_Tasks
Table of Contents
Part 1: SQLite Database Basics
Part 2: Gin Framework Introduction
Part 3: Building Complete REST API
Part 4: Testing APIs
Common Mistakes to Avoid
Quick Reference
Part 1: SQLite Database Basics
📖 Sample Code: Understanding SQLite with Go
SQLite is a lightweight, file-based database perfect for development and small applications. Unlike MySQL or PostgreSQL, SQLite doesn't require a separate server - it stores everything in a single file!

Create sqlite_basics.go:

package main

import (
	"database/sql"
	"fmt"
	"log"
	
	_ "github.com/mattn/go-sqlite3"
)

// Product represents an item in our database
type Product struct {
	ID          int
	Name        string
	Description string
	Price       float64
	Stock       int
}

func main() {
	// Step 1: Open database connection
	db, err := sql.Open("sqlite3", "./products.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	// Step 2: Create table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		stock INTEGER DEFAULT 0
	);`
	
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("✓ Table created successfully")
	
	// Step 3: Insert data
	insertSQL := `
	INSERT INTO products (name, description, price, stock)
	VALUES (?, ?, ?, ?)`
	
	result, err := db.Exec(insertSQL, "Laptop", "High-performance laptop", 999.99, 10)
	if err != nil {
		log.Fatal(err)
	}
	
	id, _ := result.LastInsertId()
	fmt.Printf("✓ Inserted product with ID: %d\n", id)
	
	// Step 4: Query data
	querySQL := `SELECT id, name, description, price, stock FROM products`
	
	rows, err := db.Query(querySQL)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	
	fmt.Println("\nProducts in database:")
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  ID: %d | %s | $%.2f | Stock: %d\n", 
			p.ID, p.Name, p.Price, p.Stock)
	}
	
	// Step 5: Update data
	updateSQL := `UPDATE products SET stock = ? WHERE id = ?`
	_, err = db.Exec(updateSQL, 8, id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n✓ Updated product stock")
	
	// Step 6: Delete data
	deleteSQL := `DELETE FROM products WHERE id = ?`
	_, err = db.Exec(deleteSQL, id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Deleted product")
}
Install Required Package:

go get github.com/mattn/go-sqlite3
Note: You need to install GCC to run this example: https://www.msys2.org/

Run:

go run sqlite_basics.go
Expected Output:

✓ Table created successfully
✓ Inserted product with ID: 1
Products in database:
  ID: 1 | Laptop | $999.99 | Stock: 10
✓ Updated product stock
✓ Deleted product
📝 Detailed Code Explanation:
Understanding Database Connection:
db, err := sql.Open("sqlite3", "./products.db")
if err != nil {
    log.Fatal(err)
}
defer db.Close()
sql.Open("sqlite3", "./products.db") opens connection to SQLite database
First parameter "sqlite3" is the driver name
Second parameter "./products.db" is the database file path
If file doesn't exist, SQLite creates it automatically
defer db.Close() ensures connection is closed when function exits
Critical: Always close database connections to prevent resource leaks
Understanding Table Creation:
createTableSQL := `
CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    price REAL NOT NULL,
    stock INTEGER DEFAULT 0
);`
CREATE TABLE IF NOT EXISTS creates table only if it doesn't exist (safe for repeated runs)
id INTEGER PRIMARY KEY AUTOINCREMENT creates auto-incrementing ID column
TEXT is string type in SQLite
REAL is floating-point number type
NOT NULL means field is required
DEFAULT 0 sets default value if none provided
_, err = db.Exec(createTableSQL)
db.Exec() executes SQL statement that doesn't return rows
Used for CREATE, INSERT, UPDATE, DELETE
Returns Result and error
We ignore Result with _ since CREATE TABLE doesn't return useful info
Understanding INSERT Operation:
insertSQL := `
INSERT INTO products (name, description, price, stock)
VALUES (?, ?, ?, ?)`
? are placeholders for parameters (prevents SQL injection)
Values are provided separately to Exec()
Never concatenate user input directly into SQL!
result, err := db.Exec(insertSQL, "Laptop", "High-performance laptop", 999.99, 10)
if err != nil {
    log.Fatal(err)
}
Pass actual values as additional arguments
Values replace ? placeholders in order
First ? gets "Laptop", second gets "High-performance laptop", etc.
id, _ := result.LastInsertId()
fmt.Printf("✓ Inserted product with ID: %d\n", id)
LastInsertId() gets the auto-generated ID of inserted row
Useful for creating related records
Returns int64 type
Understanding SELECT (Query) Operation:
querySQL := `SELECT id, name, description, price, stock FROM products`

rows, err := db.Query(querySQL)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()
db.Query() executes SELECT statement that returns multiple rows
Returns *sql.Rows and error
Rows is like an iterator/cursor
Critical: Always close rows with defer rows.Close()
for rows.Next() {
    var p Product
    err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("  ID: %d | %s | $%.2f | Stock: %d\n", 
        p.ID, p.Name, p.Price, p.Stock)
}
rows.Next() moves to next row, returns false when no more rows
rows.Scan() reads current row into variables
Pass pointers to variables (&p.ID, &p.Name, etc.)
Order of variables must match order in SELECT statement
Each Next() + Scan() processes one row
Understanding UPDATE Operation:
updateSQL := `UPDATE products SET stock = ? WHERE id = ?`
_, err = db.Exec(updateSQL, 8, id)
UPDATE modifies existing records
SET specifies which columns to change
WHERE specifies which rows to update
Without WHERE, all rows would be updated!
First ? is the new stock value (8)
Second ? is the ID to match
Understanding DELETE Operation:
deleteSQL := `DELETE FROM products WHERE id = ?`
_, err = db.Exec(deleteSQL, id)
DELETE removes rows from table
WHERE specifies which rows to delete
Warning: DELETE FROM products without WHERE deletes ALL rows!
Always use WHERE clause unless you really want to delete everything
SQL Data Types in SQLite:
SQLite Type	Go Type	Description
INTEGER	int, int64	Whole numbers
REAL	float64	Decimal numbers
TEXT	string	Text/strings
BLOB	[]byte	Binary data
NULL	sql.NullString, etc.	Nullable values
Key Database Concepts:
CRUD Operations: Create (INSERT), Read (SELECT), Update (UPDATE), Delete (DELETE)
Prepared Statements: Using ? placeholders prevents SQL injection
Auto Increment: Database automatically generates unique IDs
Primary Key: Unique identifier for each row
NOT NULL: Field must have a value
DEFAULT: Value used when none provided
Part 2: Gin Framework Introduction
📖 Sample Code: Building Your First API with Gin
Gin is a fast, lightweight web framework for Go. It makes building REST APIs simple and intuitive!

Create gin_basics.go:

package main

import (
	"net/http"
	
	"github.com/gin-gonic/gin"
)

// Task represents a simple to-do item
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
}

// In-memory storage (will be replaced with database later)
var tasks = []Task{
	{ID: 1, Title: "Learn Go", Done: true},
	{ID: 2, Title: "Build API", Done: false},
	{ID: 3, Title: "Deploy Project", Done: false},
}

func main() {
	// Create Gin router
	router := gin.Default()
	
	// Route 1: GET /tasks - List all tasks
	router.GET("/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"tasks": tasks,
			"count": len(tasks),
		})
	})
	
	// Route 2: GET /tasks/:id - Get specific task
	router.GET("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		// Find task by ID
		for _, task := range tasks {
			if task.ID == atoi(id) {
				c.JSON(http.StatusOK, task)
				return
			}
		}
		
		// Task not found
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Route 3: POST /tasks - Create new task
	router.POST("/tasks", func(c *gin.Context) {
		var newTask Task
		
		// Bind JSON request to struct
		if err := c.ShouldBindJSON(&newTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		
		// Assign new ID
		newTask.ID = len(tasks) + 1
		tasks = append(tasks, newTask)
		
		c.JSON(http.StatusCreated, newTask)
	})
	
	// Route 4: PUT /tasks/:id - Update task
	router.PUT("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		var updatedTask Task
		if err := c.ShouldBindJSON(&updatedTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		
		// Find and update task
		for i, task := range tasks {
			if task.ID == atoi(id) {
				updatedTask.ID = task.ID // Keep same ID
				tasks[i] = updatedTask
				c.JSON(http.StatusOK, updatedTask)
				return
			}
		}
		
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Route 5: DELETE /tasks/:id - Delete task
	router.DELETE("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		// Find and delete task
		for i, task := range tasks {
			if task.ID == atoi(id) {
				// Remove from slice
				tasks = append(tasks[:i], tasks[i+1:]...)
				c.JSON(http.StatusOK, gin.H{
					"message": "Task deleted",
				})
				return
			}
		}
		
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Start server on port 8080
	router.Run(":8080")
}

// Helper function to convert string to int
func atoi(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}
Install Required Package:

go get github.com/gin-gonic/gin
Run:

go run gin_basics.go
Server Output:

[GIN-debug] GET    /tasks                    --> main.main.func1 (3 handlers)
[GIN-debug] GET    /tasks/:id                --> main.main.func2 (3 handlers)
[GIN-debug] POST   /tasks                    --> main.main.func3 (3 handlers)
[GIN-debug] PUT    /tasks/:id                --> main.main.func4 (3 handlers)
[GIN-debug] DELETE /tasks/:id                --> main.main.func5 (3 handlers)
[GIN-debug] Listening and serving HTTP on :8080
📝 Detailed Code Explanation:
Understanding Gin Router:
router := gin.Default()
Creates new Gin router with default middleware
Default middleware includes:
Logger: Logs all requests
Recovery: Catches panics and returns 500 error
Alternative: gin.New() creates router without middleware
Understanding HTTP Methods and Routes:
router.GET("/tasks", func(c *gin.Context) {
    // Handler function
})
router.GET() handles HTTP GET requests
First parameter: route path ("/tasks")
Second parameter: handler function
c *gin.Context is the context object - contains request/response info
HTTP Method Reference:
Method	Purpose	Has Body	Idempotent
GET	Retrieve data	No	Yes
POST	Create new	Yes	No
PUT	Update/Replace	Yes	Yes
PATCH	Partial update	Yes	Yes
DELETE	Remove	No	Yes
Idempotent means calling it multiple times has same effect as calling once.

Understanding JSON Response:
c.JSON(http.StatusOK, gin.H{
    "tasks": tasks,
    "count": len(tasks),
})
c.JSON() sends JSON response
First parameter: HTTP status code
Second parameter: data to convert to JSON
gin.H is shorthand for map[string]interface{}
Gin automatically sets Content-Type: application/json header
HTTP Status Codes:
Code	Constant	Meaning
200	StatusOK	Success
201	StatusCreated	Resource created
400	StatusBadRequest	Invalid request
404	StatusNotFound	Not found
500	StatusInternalServerError	Server error
Understanding URL Parameters:
router.GET("/tasks/:id", func(c *gin.Context) {
    id := c.Param("id")
    // id contains value from URL
})
:id in route is a parameter placeholder
c.Param("id") gets the value from URL
Example: GET /tasks/5 → id = "5"
Parameters are always strings - convert if needed
Understanding Request Body Binding:
var newTask Task

if err := c.ShouldBindJSON(&newTask); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
        "error": err.Error(),
    })
    return
}
c.ShouldBindJSON() reads JSON from request body
Parses JSON and fills struct fields
Returns error if JSON is invalid or doesn't match struct
Pass pointer to struct (&newTask)
JSON field names must match struct tags
JSON Struct Tags:
type Task struct {
    ID     int    `json:"id"`     // JSON field: "id"
    Title  string `json:"title"`   // JSON field: "title"
    Done   bool   `json:"done"`    // JSON field: "done"
}
Struct tags tell Go how to convert between struct and JSON
Without tags, field names must match exactly (case-sensitive)
Tags allow different casing: ID in Go → "id" in JSON
Request/Response Flow:
Client Request:
POST /tasks
Content-Type: application/json
{"title": "New Task", "done": false}
           ↓
    c.ShouldBindJSON()
           ↓
    newTask struct populated
           ↓
    Process data
           ↓
    c.JSON(201, newTask)
           ↓
Server Response:
201 Created
Content-Type: application/json
{"id": 4, "title": "New Task", "done": false}
Understanding Slice Operations for DELETE:
// Remove element at index i
tasks = append(tasks[:i], tasks[i+1:]...)
tasks[:i] gets all elements before index i
tasks[i+1:] gets all elements after index i
append() combines them, skipping element at index i
... unpacks slice elements as individual arguments
Visual Example:

Original: [A, B, C, D, E]  (delete index 2)
tasks[:2]  = [A, B]
tasks[3:]  = [D, E]
Result: [A, B, D, E]
Key Gin Concepts:
Router: Routes HTTP requests to handler functions
Context: Contains request data and methods for sending responses
Handler: Function that processes requests and sends responses
Middleware: Functions that run before/after handlers
Binding: Converting request data to Go structs
JSON Response: Automatic JSON encoding
Part 3: Building Complete REST API
📖 Sample Code: Book Store API with Database
Now let's combine everything: Gin + SQLite + REST API patterns!

Create bookstore_api.go:

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// Book represents a book in our store
type Book struct {
	ID          int     `json:"id"`
	Title       string  `json:"title" binding:"required"`
	Author      string  `json:"author" binding:"required"`
	ISBN        string  `json:"isbn"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

// Database connection
var db *sql.DB

func main() {
	// Initialize database
	var err error
	db, err = sql.Open("sqlite3", "./bookstore.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	// Create books table
	createTable()
	
	// Seed some sample data
	seedData()
	
	// Create Gin router
	router := gin.Default()
	
	// Define routes
	router.GET("/books", getBooks)
	router.GET("/books/:id", getBook)
	router.POST("/books", createBook)
	router.PUT("/books/:id", updateBook)
	router.DELETE("/books/:id", deleteBook)
	router.GET("/books/search", searchBooks)
	
	// Start server
	fmt.Println("🚀 Server starting on :8080")
	router.Run(":8080")
}

// Create books table
func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		isbn TEXT UNIQUE,
		price REAL NOT NULL CHECK(price > 0),
		stock INTEGER DEFAULT 0,
		description TEXT
	);`
	
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
	
	fmt.Println("✓ Database table ready")
}

// Seed initial data
func seedData() {
	// Check if data already exists
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if err != nil || count > 0 {
		return // Data already seeded
	}
	
	books := []Book{
		{Title: "The Go Programming Language", Author: "Alan Donovan", ISBN: "978-0134190440", Price: 39.99, Stock: 15, Description: "Complete guide to Go"},
		{Title: "Clean Code", Author: "Robert Martin", ISBN: "978-0132350884", Price: 42.50, Stock: 20, Description: "Handbook of Agile Software Craftsmanship"},
		{Title: "Design Patterns", Author: "Gang of Four", ISBN: "978-0201633610", Price: 54.99, Stock: 8, Description: "Elements of Reusable Object-Oriented Software"},
	}
	
	for _, book := range books {
		_, err := db.Exec(
			"INSERT INTO books (title, author, isbn, price, stock, description) VALUES (?, ?, ?, ?, ?, ?)",
			book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description,
		)
		if err != nil {
			log.Printf("Warning: Failed to seed book: %v", err)
		}
	}
	
	fmt.Println("✓ Sample data seeded")
}

// GET /books - Get all books
func getBooks(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, author, isbn, price, stock, description FROM books")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch books",
		})
		return
	}
	defer rows.Close()
	
	books := []Book{}
	for rows.Next() {
		var book Book
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
			&book.Price, &book.Stock, &book.Description)
		if err != nil {
			continue
		}
		books = append(books, book)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
	})
}

// GET /books/:id - Get single book
func getBook(c *gin.Context) {
	id := c.Param("id")
	
	var book Book
	err := db.QueryRow(
		"SELECT id, title, author, isbn, price, stock, description FROM books WHERE id = ?",
		id,
	).Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
		&book.Price, &book.Stock, &book.Description)
	
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}
	
	c.JSON(http.StatusOK, book)
}

// POST /books - Create new book
func createBook(c *gin.Context) {
	var book Book
	
	// Bind and validate JSON
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Insert into database
	result, err := db.Exec(
		"INSERT INTO books (title, author, isbn, price, stock, description) VALUES (?, ?, ?, ?, ?, ?)",
		book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create book",
		})
		return
	}
	
	// Get generated ID
	id, _ := result.LastInsertId()
	book.ID = int(id)
	
	c.JSON(http.StatusCreated, book)
}

// PUT /books/:id - Update book
func updateBook(c *gin.Context) {
	id := c.Param("id")
	
	var book Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}
	
	// Update in database
	result, err := db.Exec(
		"UPDATE books SET title=?, author=?, isbn=?, price=?, stock=?, description=? WHERE id=?",
		book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description, id,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update book",
		})
		return
	}
	
	// Check if book exists
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}
	
	// Set ID from URL parameter
	book.ID, _ = strconv.Atoi(id)
	
	c.JSON(http.StatusOK, book)
}

// DELETE /books/:id - Delete book
func deleteBook(c *gin.Context) {
	id := c.Param("id")
	
	result, err := db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete book",
		})
		return
	}
	
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Book deleted successfully",
	})
}

// GET /books/search?q=golang - Search books
func searchBooks(c *gin.Context) {
	query := c.Query("q")
	
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query required",
		})
		return
	}
	
	searchPattern := "%" + query + "%"
	rows, err := db.Query(
		"SELECT id, title, author, isbn, price, stock, description FROM books WHERE title LIKE ? OR author LIKE ?",
		searchPattern, searchPattern,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Search failed",
		})
		return
	}
	defer rows.Close()
	
	books := []Book{}
	for rows.Next() {
		var book Book
		rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
			&book.Price, &book.Stock, &book.Description)
		books = append(books, book)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
		"query": query,
	})
}
Run:

go run bookstore_api.go
Server Output:

✓ Database table ready
✓ Sample data seeded
🚀 Server starting on :8080
[GIN-debug] GET    /books                    --> main.getBooks (3 handlers)
[GIN-debug] GET    /books/:id                --> main.getBook (3 handlers)
[GIN-debug] POST   /books                    --> main.createBook (3 handlers)
[GIN-debug] PUT    /books/:id                --> main.updateBook (3 handlers)
[GIN-debug] DELETE /books/:id                --> main.deleteBook (3 handlers)
[GIN-debug] GET    /books/search             --> main.searchBooks (3 handlers)
[GIN-debug] Listening and serving HTTP on :8080
📝 Detailed Code Explanation:
Understanding Global Database Connection:
var db *sql.DB

func main() {
    var err error
    db, err = sql.Open("sqlite3", "./bookstore.db")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
var db *sql.DB declares global database connection
Global so all handler functions can access it
Opened once in main(), shared by all requests
Alternative: Pass as parameter or use dependency injection
Understanding Validation Tags:
type Book struct {
    Title  string  `json:"title" binding:"required"`
    Author string  `json:"author" binding:"required"`
    Price  float64 `json:"price" binding:"required,gt=0"`
}
binding:"required" ensures field is not empty
binding:"required,gt=0" requires value greater than 0
Gin automatically validates when using ShouldBindJSON()
Other validators: min, max, len, email, etc.
Understanding Table Constraints:
CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    isbn TEXT UNIQUE,
    price REAL NOT NULL CHECK(price > 0),
    stock INTEGER DEFAULT 0
);
UNIQUE ensures no duplicate ISBNs
CHECK(price > 0) ensures price is positive
Database enforces these constraints
INSERT/UPDATE fails if constraints violated
Understanding QueryRow vs Query:
// QueryRow - for single row (SELECT with WHERE id = ?)
var book Book
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book.ID, ...)

// Query - for multiple rows (SELECT without WHERE or with LIKE)
rows, err := db.Query("SELECT ... WHERE title LIKE ?", pattern)
defer rows.Close()
for rows.Next() {
    rows.Scan(...)
}
QueryRow() expects exactly one row, returns error if none
Query() returns multiple rows, need to iterate
Always defer rows.Close() with Query()
Understanding Result.RowsAffected():
result, err := db.Exec("UPDATE books SET ... WHERE id=?", id)
rowsAffected, _ := result.RowsAffected()

if rowsAffected == 0 {
    // No rows updated = ID doesn't exist
    c.JSON(http.StatusNotFound, ...)
}
RowsAffected() tells how many rows were changed
0 means UPDATE/DELETE found no matching rows
Useful to distinguish "success but no match" from errors
Understanding LIKE Pattern Matching:
searchPattern := "%" + query + "%"
db.Query("SELECT ... WHERE title LIKE ?", searchPattern)
% is wildcard matching any characters
%golang% matches: "Learning Golang", "golang basics", "Go-lang"
Case-insensitive in SQLite by default
Beginning match: golang%
End match: %golang
Understanding Query Parameters:
func searchBooks(c *gin.Context) {
    query := c.Query("q")  // Get ?q=value from URL
    minPrice := c.DefaultQuery("min_price", "0")  // With default
}
c.Query("key") gets query parameter from URL
URL: /books/search?q=golang&min_price=20
c.Query("q") returns "golang"
c.DefaultQuery() provides default if parameter missing
REST API Design Patterns:
Endpoint	Method	Purpose	Response
/books	GET	List all	200 + array
/books/:id	GET	Get one	200 + object
/books	POST	Create	201 + created object
/books/:id	PUT	Update	200 + updated object
/books/:id	DELETE	Remove	200 + message
/books/search	GET	Search	200 + filtered array
Error Response Patterns:
// 400 Bad Request - Client error
c.JSON(http.StatusBadRequest, gin.H{
    "error": "Invalid data",
    "details": err.Error(),
})

// 404 Not Found - Resource doesn't exist
c.JSON(http.StatusNotFound, gin.H{
    "error": "Book not found",
})

// 500 Internal Server Error - Server problem
c.JSON(http.StatusInternalServerError, gin.H{
    "error": "Database error",
})
Key API Development Concepts:
RESTful Design: Standard HTTP methods for CRUD operations
Validation: Check data before processing
Error Handling: Return appropriate status codes
Database Connection: Single shared connection
Query Parameters: Filter and search data
Structured Responses: Consistent JSON format
Part 4: Testing APIs
📖 Testing with curl Commands
1. Get all books:

curl http://localhost:8080/books
Response:

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan Donovan",
      "isbn": "9780134190440",
      "price": 39.99,
      "stock": 15,
      "description": "Complete guide to Go"
    },
    ...
  ],
  "count": 3
}
2. Get single book:

curl http://localhost:8080/books/1
3. Create new book:

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learning Go",
    "author": "Jon Bodner",
    "isbn": "9781492077213",
    "price": 44.99,
    "stock": 12,
    "description": "An Idiomatic Approach to Real-World Go Programming"
  }'
Response:

{
  "id": 4,
  "title": "Learning Go",
  "author": "Jon Bodner",
  "isbn": "978-1492077213",
  "price": 44.99,
  "stock": 12,
  "description": "An Idiomatic Approach to Real-World Go Programming"
}
4. Update book:

curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Go Programming Language (Updated)",
    "author": "Alan Donovan",
    "isbn": "9780134190440",
    "price": 35.99,
    "stock": 20,
    "description": "Updated complete guide to Go"
  }'
5. Delete book:

curl -X DELETE http://localhost:8080/books/1
Response:

{
  "message": "Book deleted successfully"
}
6. Search books:

# Search by title/author
curl "http://localhost:8080/books/search?q=go"

# Note: URL encode spaces
curl "http://localhost:8080/books/search?q=clean%20code"
Response:

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      ...
    },
    {
      "id": 4,
      "title": "Learning Go",
      ...
    }
  ],
  "count": 2,
  "query": "go"
}
📝 Understanding curl Commands:
curl -X POST http://localhost:8080/books \
     -H "Content-Type: application/json" \
     -d '{"title": "Book Title"}'
curl: Command-line HTTP client
-X POST: Set HTTP method (default is GET)
-H: Add header
-d: Send data (request body)
'...': Single quotes for JSON
Testing Validation:
Invalid data (missing required field):

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title": "Test Book"}'
Response (400 Bad Request):

{
  "error": "Invalid request data",
  "details": "Key: 'Book.Author' Error:Field validation for 'Author' failed on the 'required' tag"
}
Invalid data (negative price):

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author": "Test Author",
    "price": -10.00
  }'
Response (400 Bad Request):

{
  "error": "Invalid request data",
  "details": "Key: 'Book.Price' Error:Field validation for 'Price' failed on the 'gt' tag"
}
Common Mistakes to Avoid
❌ Mistake 1: SQL Injection Vulnerability
// WRONG - Vulnerable to SQL injection!
id := c.Param("id")
query := "SELECT * FROM books WHERE id = " + id
db.Query(query)
Why it's dangerous:

URL: /books/1; DROP TABLE books;--
Executes: SELECT * FROM books WHERE id = 1; DROP TABLE books;--
Result: All your data is deleted!
✅ Solution: Use Prepared Statements
// CORRECT - Safe from SQL injection
id := c.Param("id")
query := "SELECT * FROM books WHERE id = ?"
db.Query(query, id)
❌ Mistake 2: Not Closing Database Connections
// Wrong - rows never closed
rows, err := db.Query("SELECT * FROM books")
for rows.Next() {
    // Process rows
}
// Forgot defer rows.Close()!
✅ Solution: Always defer Close
rows, err := db.Query("SELECT * FROM books")
if err != nil {
    return err
}
defer rows.Close() // Always clean up

for rows.Next() {
    // Process rows
}
❌ Mistake 3: Not Handling sql.ErrNoRows
// Wrong - treats "not found" as error
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book)
if err != nil {
    return err // Returns error even if book just doesn't exist
}
✅ Solution: Check for sql.ErrNoRows
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book)
if err == sql.ErrNoRows {
    c.JSON(404, gin.H{"error": "Not found"})
    return
} else if err != nil {
    c.JSON(500, gin.H{"error": "Database error"})
    return
}
❌ Mistake 4: Not Validating Input
// Wrong - accepts any data
var book Book
c.ShouldBindJSON(&book)
db.Exec("INSERT INTO books ...", book.Title, book.Price)
// What if price is negative? What if title is empty?
✅ Solution: Use Validation Tags
type Book struct {
    Title string  `json:"title" binding:"required"`
    Price float64 `json:"price" binding:"required,gt=0"`
}

if err := c.ShouldBindJSON(&book); err != nil {
    c.JSON(400, gin.H{"error": err.Error()})
    return
}
❌ Mistake 5: Wrong HTTP Status Codes
// Wrong - returns 200 OK for not found
if book == nil {
    c.JSON(200, gin.H{"error": "Book not found"})
}
✅ Solution: Use Correct Status Codes
// Correct - returns 404 Not Found
if err == sql.ErrNoRows {
    c.JSON(404, gin.H{"error": "Book not found"})
    return
}
❌ Mistake 6: Not Setting Content-Type for POST/PUT
# Wrong - server won't parse JSON
curl -X POST http://localhost:8080/books -d '{"title":"Test"}'
✅ Solution: Always Set Content-Type
# Correct - includes Content-Type header
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title":"Test"}'
Quick Reference
Gin Router Methods
router := gin.Default()

// HTTP methods
router.GET("/path", handler)
router.POST("/path", handler)
router.PUT("/path", handler)
router.DELETE("/path", handler)
router.PATCH("/path", handler)

// Route parameters
router.GET("/books/:id", handler)  // /books/1
router.GET("/users/:id/posts/:postId", handler)  // /users/5/posts/10

// Query parameters
router.GET("/search", handler)  // /search?q=golang&page=2

// Route groups
api := router.Group("/api/v1")
{
    api.GET("/books", getBooks)
    api.POST("/books", createBook)
}
Gin Context Methods
// Get route parameters
id := c.Param("id")

// Get query parameters
query := c.Query("q")              // Returns "" if not present
page := c.DefaultQuery("page", "1") // Returns default if not present

// Bind JSON request
var data MyStruct
err := c.ShouldBindJSON(&data)

// Send JSON response
c.JSON(200, data)
c.JSON(200, gin.H{"key": "value"})

// Send string response
c.String(200, "Hello World")

// Set headers
c.Header("Content-Type", "application/json")

// Abort with error
c.AbortWithStatusJSON(400, gin.H{"error": "Bad request"})
Database Operations
// Open connection
db, err := sql.Open("sqlite3", "./database.db")
defer db.Close()

// Execute (INSERT, UPDATE, DELETE)
result, err := db.Exec("INSERT INTO ... VALUES (?, ?)", val1, val2)
id, _ := result.LastInsertId()
rows, _ := result.RowsAffected()

// Query single row
var data MyStruct
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&data.Field1, &data.Field2)

// Query multiple rows
rows, err := db.Query("SELECT ... WHERE ...")
defer rows.Close()
for rows.Next() {
    var data MyStruct
    rows.Scan(&data.Field1, &data.Field2)
}

// Check for no rows
if err == sql.ErrNoRows {
    // Handle not found
}
Validation Tags
type Book struct {
    Title  string  `binding:"required"`           // Must not be empty
    Price  float64 `binding:"required,gt=0"`      // Must be > 0
    Pages  int     `binding:"required,min=1,max=10000"` // Range
    Email  string  `binding:"required,email"`      // Valid email
    ISBN   string  `binding:"required,len=13"`     // Exact length
    Rating int     `binding:"required,oneof=1 2 3 4 5"` // Must be one of
}
HTTP Status Codes Reference
// Success
http.StatusOK           // 200
http.StatusCreated      // 201
http.StatusNoContent    // 204

// Client Errors
http.StatusBadRequest   // 400 - Invalid input
http.StatusUnauthorized // 401 - Not authenticated
http.StatusForbidden    // 403 - Not allowed
http.StatusNotFound     // 404 - Resource not found
http.StatusConflict     // 409 - Duplicate/conflict

// Server Errors
http.StatusInternalServerError // 500 - Server error
http.StatusServiceUnavailable  // 503 - Service down
SQL Quick Reference
-- Create table
CREATE TABLE books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    price REAL CHECK(price > 0),
    isbn TEXT UNIQUE
);

-- Insert
INSERT INTO books (title, price) VALUES (?, ?);

-- Select all
SELECT * FROM books;

-- Select with condition
SELECT * FROM books WHERE price > 20;

-- Update
UPDATE books SET price = ? WHERE id = ?;

-- Delete
DELETE FROM books WHERE id = ?;

-- Search
SELECT * FROM books WHERE title LIKE '%golang%';

-- Order
SELECT * FROM books ORDER BY price DESC;

-- Limit
SELECT * FROM books LIMIT 10 OFFSET 20;
Best Practices Summary
✅ DO:
Always use prepared statements (? placeholders) to prevent SQL injection
Close database connections with defer
Validate input using binding tags
Return correct HTTP status codes
Handle errors appropriately - distinguish between not found, bad input, and server errors
Use meaningful error messages to help API consumers
Check sql.ErrNoRows separately from other errors
Use transactions for multiple related operations
Set Content-Type header when sending JSON
Test your API with curl or Postman
❌ DON'T:
Never concatenate SQL strings with user input
Don't ignore errors - always check and handle them
Don't forget to close rows, connections, or files
Don't return 200 OK for errors
Don't expose internal errors to API consumers
Don't forget validation - trust no input
Don't leave debugging code in production
Don't hardcode sensitive data (API keys, passwords)
Next Steps
Now that you've studied the sample code:

✅ Make sure you understand each sample
✅ Run the samples on your machine
✅ Test APIs with curl commands
✅ Experiment with modifying the samples
➡️ **Now attempt the tasks in Lab_–-
title: Lab 05 REST API with Gin Framework - Sample Code Guide
Lab 05 REST API with Gin Framework - Sample Code Guide
Purpose: This guide contains detailed sample code with explanations to help you understand REST API development with Gin before attempting the lab tasks.

How to Use This Guide:

Read through each sample carefully
Run the sample code on your machine
Study the explanations to understand how it works
Test the APIs using curl commands provided
Then attempt the corresponding tasks in Lab_05_Tasks.md
Table of Contents
Part 1: SQLite Database Basics
Part 2: Gin Framework Introduction
Part 3: Building Complete REST API
Part 4: Testing APIs
Common Mistakes to Avoid
Quick Reference
Part 1: SQLite Database Basics
📖 Sample Code: Understanding SQLite with Go
SQLite is a lightweight, file-based database perfect for development and small applications. Unlike MySQL or PostgreSQL, SQLite doesn't require a separate server - it stores everything in a single file!

Create sqlite_basics.go:

package main

import (
	"database/sql"
	"fmt"
	"log"
	
	_ "github.com/mattn/go-sqlite3"
)

// Product represents an item in our database
type Product struct {
	ID          int
	Name        string
	Description string
	Price       float64
	Stock       int
}

func main() {
	// Step 1: Open database connection
	db, err := sql.Open("sqlite3", "./products.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	// Step 2: Create table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT,
		price REAL NOT NULL,
		stock INTEGER DEFAULT 0
	);`
	
	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatal(err)
	}
	
	fmt.Println("✓ Table created successfully")
	
	// Step 3: Insert data
	insertSQL := `
	INSERT INTO products (name, description, price, stock)
	VALUES (?, ?, ?, ?)`
	
	result, err := db.Exec(insertSQL, "Laptop", "High-performance laptop", 999.99, 10)
	if err != nil {
		log.Fatal(err)
	}
	
	id, _ := result.LastInsertId()
	fmt.Printf("✓ Inserted product with ID: %d\n", id)
	
	// Step 4: Query data
	querySQL := `SELECT id, name, description, price, stock FROM products`
	
	rows, err := db.Query(querySQL)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	
	fmt.Println("\nProducts in database:")
	for rows.Next() {
		var p Product
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("  ID: %d | %s | $%.2f | Stock: %d\n", 
			p.ID, p.Name, p.Price, p.Stock)
	}
	
	// Step 5: Update data
	updateSQL := `UPDATE products SET stock = ? WHERE id = ?`
	_, err = db.Exec(updateSQL, 8, id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n✓ Updated product stock")
	
	// Step 6: Delete data
	deleteSQL := `DELETE FROM products WHERE id = ?`
	_, err = db.Exec(deleteSQL, id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✓ Deleted product")
}
Install Required Package:

go get github.com/mattn/go-sqlite3
Note: You need to install GCC to run this example: https://www.msys2.org/

Run:

go run sqlite_basics.go
Expected Output:

✓ Table created successfully
✓ Inserted product with ID: 1
Products in database:
  ID: 1 | Laptop | $999.99 | Stock: 10
✓ Updated product stock
✓ Deleted product
📝 Detailed Code Explanation:
Understanding Database Connection:
db, err := sql.Open("sqlite3", "./products.db")
if err != nil {
    log.Fatal(err)
}
defer db.Close()
sql.Open("sqlite3", "./products.db") opens connection to SQLite database
First parameter "sqlite3" is the driver name
Second parameter "./products.db" is the database file path
If file doesn't exist, SQLite creates it automatically
defer db.Close() ensures connection is closed when function exits
Critical: Always close database connections to prevent resource leaks
Understanding Table Creation:
createTableSQL := `
CREATE TABLE IF NOT EXISTS products (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT,
    price REAL NOT NULL,
    stock INTEGER DEFAULT 0
);`
CREATE TABLE IF NOT EXISTS creates table only if it doesn't exist (safe for repeated runs)
id INTEGER PRIMARY KEY AUTOINCREMENT creates auto-incrementing ID column
TEXT is string type in SQLite
REAL is floating-point number type
NOT NULL means field is required
DEFAULT 0 sets default value if none provided
_, err = db.Exec(createTableSQL)
db.Exec() executes SQL statement that doesn't return rows
Used for CREATE, INSERT, UPDATE, DELETE
Returns Result and error
We ignore Result with _ since CREATE TABLE doesn't return useful info
Understanding INSERT Operation:
insertSQL := `
INSERT INTO products (name, description, price, stock)
VALUES (?, ?, ?, ?)`
? are placeholders for parameters (prevents SQL injection)
Values are provided separately to Exec()
Never concatenate user input directly into SQL!
result, err := db.Exec(insertSQL, "Laptop", "High-performance laptop", 999.99, 10)
if err != nil {
    log.Fatal(err)
}
Pass actual values as additional arguments
Values replace ? placeholders in order
First ? gets "Laptop", second gets "High-performance laptop", etc.
id, _ := result.LastInsertId()
fmt.Printf("✓ Inserted product with ID: %d\n", id)
LastInsertId() gets the auto-generated ID of inserted row
Useful for creating related records
Returns int64 type
Understanding SELECT (Query) Operation:
querySQL := `SELECT id, name, description, price, stock FROM products`

rows, err := db.Query(querySQL)
if err != nil {
    log.Fatal(err)
}
defer rows.Close()
db.Query() executes SELECT statement that returns multiple rows
Returns *sql.Rows and error
Rows is like an iterator/cursor
Critical: Always close rows with defer rows.Close()
for rows.Next() {
    var p Product
    err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.Stock)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("  ID: %d | %s | $%.2f | Stock: %d\n", 
        p.ID, p.Name, p.Price, p.Stock)
}
rows.Next() moves to next row, returns false when no more rows
rows.Scan() reads current row into variables
Pass pointers to variables (&p.ID, &p.Name, etc.)
Order of variables must match order in SELECT statement
Each Next() + Scan() processes one row
Understanding UPDATE Operation:
updateSQL := `UPDATE products SET stock = ? WHERE id = ?`
_, err = db.Exec(updateSQL, 8, id)
UPDATE modifies existing records
SET specifies which columns to change
WHERE specifies which rows to update
Without WHERE, all rows would be updated!
First ? is the new stock value (8)
Second ? is the ID to match
Understanding DELETE Operation:
deleteSQL := `DELETE FROM products WHERE id = ?`
_, err = db.Exec(deleteSQL, id)
DELETE removes rows from table
WHERE specifies which rows to delete
Warning: DELETE FROM products without WHERE deletes ALL rows!
Always use WHERE clause unless you really want to delete everything
SQL Data Types in SQLite:
SQLite Type	Go Type	Description
INTEGER	int, int64	Whole numbers
REAL	float64	Decimal numbers
TEXT	string	Text/strings
BLOB	[]byte	Binary data
NULL	sql.NullString, etc.	Nullable values
Key Database Concepts:
CRUD Operations: Create (INSERT), Read (SELECT), Update (UPDATE), Delete (DELETE)
Prepared Statements: Using ? placeholders prevents SQL injection
Auto Increment: Database automatically generates unique IDs
Primary Key: Unique identifier for each row
NOT NULL: Field must have a value
DEFAULT: Value used when none provided
Part 2: Gin Framework Introduction
📖 Sample Code: Building Your First API with Gin
Gin is a fast, lightweight web framework for Go. It makes building REST APIs simple and intuitive!

Create gin_basics.go:

package main

import (
	"net/http"
	
	"github.com/gin-gonic/gin"
)

// Task represents a simple to-do item
type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Done   bool   `json:"done"`
}

// In-memory storage (will be replaced with database later)
var tasks = []Task{
	{ID: 1, Title: "Learn Go", Done: true},
	{ID: 2, Title: "Build API", Done: false},
	{ID: 3, Title: "Deploy Project", Done: false},
}

func main() {
	// Create Gin router
	router := gin.Default()
	
	// Route 1: GET /tasks - List all tasks
	router.GET("/tasks", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"tasks": tasks,
			"count": len(tasks),
		})
	})
	
	// Route 2: GET /tasks/:id - Get specific task
	router.GET("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		// Find task by ID
		for _, task := range tasks {
			if task.ID == atoi(id) {
				c.JSON(http.StatusOK, task)
				return
			}
		}
		
		// Task not found
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Route 3: POST /tasks - Create new task
	router.POST("/tasks", func(c *gin.Context) {
		var newTask Task
		
		// Bind JSON request to struct
		if err := c.ShouldBindJSON(&newTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		
		// Assign new ID
		newTask.ID = len(tasks) + 1
		tasks = append(tasks, newTask)
		
		c.JSON(http.StatusCreated, newTask)
	})
	
	// Route 4: PUT /tasks/:id - Update task
	router.PUT("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		var updatedTask Task
		if err := c.ShouldBindJSON(&updatedTask); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}
		
		// Find and update task
		for i, task := range tasks {
			if task.ID == atoi(id) {
				updatedTask.ID = task.ID // Keep same ID
				tasks[i] = updatedTask
				c.JSON(http.StatusOK, updatedTask)
				return
			}
		}
		
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Route 5: DELETE /tasks/:id - Delete task
	router.DELETE("/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		
		// Find and delete task
		for i, task := range tasks {
			if task.ID == atoi(id) {
				// Remove from slice
				tasks = append(tasks[:i], tasks[i+1:]...)
				c.JSON(http.StatusOK, gin.H{
					"message": "Task deleted",
				})
				return
			}
		}
		
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
	})
	
	// Start server on port 8080
	router.Run(":8080")
}

// Helper function to convert string to int
func atoi(s string) int {
	var i int
	fmt.Sscanf(s, "%d", &i)
	return i
}
Install Required Package:

go get github.com/gin-gonic/gin
Run:

go run gin_basics.go
Server Output:

[GIN-debug] GET    /tasks                    --> main.main.func1 (3 handlers)
[GIN-debug] GET    /tasks/:id                --> main.main.func2 (3 handlers)
[GIN-debug] POST   /tasks                    --> main.main.func3 (3 handlers)
[GIN-debug] PUT    /tasks/:id                --> main.main.func4 (3 handlers)
[GIN-debug] DELETE /tasks/:id                --> main.main.func5 (3 handlers)
[GIN-debug] Listening and serving HTTP on :8080
📝 Detailed Code Explanation:
Understanding Gin Router:
router := gin.Default()
Creates new Gin router with default middleware
Default middleware includes:
Logger: Logs all requests
Recovery: Catches panics and returns 500 error
Alternative: gin.New() creates router without middleware
Understanding HTTP Methods and Routes:
router.GET("/tasks", func(c *gin.Context) {
    // Handler function
})
router.GET() handles HTTP GET requests
First parameter: route path ("/tasks")
Second parameter: handler function
c *gin.Context is the context object - contains request/response info
HTTP Method Reference:
Method	Purpose	Has Body	Idempotent
GET	Retrieve data	No	Yes
POST	Create new	Yes	No
PUT	Update/Replace	Yes	Yes
PATCH	Partial update	Yes	Yes
DELETE	Remove	No	Yes
Idempotent means calling it multiple times has same effect as calling once.

Understanding JSON Response:
c.JSON(http.StatusOK, gin.H{
    "tasks": tasks,
    "count": len(tasks),
})
c.JSON() sends JSON response
First parameter: HTTP status code
Second parameter: data to convert to JSON
gin.H is shorthand for map[string]interface{}
Gin automatically sets Content-Type: application/json header
HTTP Status Codes:
Code	Constant	Meaning
200	StatusOK	Success
201	StatusCreated	Resource created
400	StatusBadRequest	Invalid request
404	StatusNotFound	Not found
500	StatusInternalServerError	Server error
Understanding URL Parameters:
router.GET("/tasks/:id", func(c *gin.Context) {
    id := c.Param("id")
    // id contains value from URL
})
:id in route is a parameter placeholder
c.Param("id") gets the value from URL
Example: GET /tasks/5 → id = "5"
Parameters are always strings - convert if needed
Understanding Request Body Binding:
var newTask Task

if err := c.ShouldBindJSON(&newTask); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
        "error": err.Error(),
    })
    return
}
c.ShouldBindJSON() reads JSON from request body
Parses JSON and fills struct fields
Returns error if JSON is invalid or doesn't match struct
Pass pointer to struct (&newTask)
JSON field names must match struct tags
JSON Struct Tags:
type Task struct {
    ID     int    `json:"id"`     // JSON field: "id"
    Title  string `json:"title"`   // JSON field: "title"
    Done   bool   `json:"done"`    // JSON field: "done"
}
Struct tags tell Go how to convert between struct and JSON
Without tags, field names must match exactly (case-sensitive)
Tags allow different casing: ID in Go → "id" in JSON
Request/Response Flow:
Client Request:
POST /tasks
Content-Type: application/json
{"title": "New Task", "done": false}
           ↓
    c.ShouldBindJSON()
           ↓
    newTask struct populated
           ↓
    Process data
           ↓
    c.JSON(201, newTask)
           ↓
Server Response:
201 Created
Content-Type: application/json
{"id": 4, "title": "New Task", "done": false}
Understanding Slice Operations for DELETE:
// Remove element at index i
tasks = append(tasks[:i], tasks[i+1:]...)
tasks[:i] gets all elements before index i
tasks[i+1:] gets all elements after index i
append() combines them, skipping element at index i
... unpacks slice elements as individual arguments
Visual Example:

Original: [A, B, C, D, E]  (delete index 2)
tasks[:2]  = [A, B]
tasks[3:]  = [D, E]
Result: [A, B, D, E]
Key Gin Concepts:
Router: Routes HTTP requests to handler functions
Context: Contains request data and methods for sending responses
Handler: Function that processes requests and sends responses
Middleware: Functions that run before/after handlers
Binding: Converting request data to Go structs
JSON Response: Automatic JSON encoding
Part 3: Building Complete REST API
📖 Sample Code: Book Store API with Database
Now let's combine everything: Gin + SQLite + REST API patterns!

Create bookstore_api.go:

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"strconv"
	
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// Book represents a book in our store
type Book struct {
	ID          int     `json:"id"`
	Title       string  `json:"title" binding:"required"`
	Author      string  `json:"author" binding:"required"`
	ISBN        string  `json:"isbn"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

// Database connection
var db *sql.DB

func main() {
	// Initialize database
	var err error
	db, err = sql.Open("sqlite3", "./bookstore.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	// Create books table
	createTable()
	
	// Seed some sample data
	seedData()
	
	// Create Gin router
	router := gin.Default()
	
	// Define routes
	router.GET("/books", getBooks)
	router.GET("/books/:id", getBook)
	router.POST("/books", createBook)
	router.PUT("/books/:id", updateBook)
	router.DELETE("/books/:id", deleteBook)
	router.GET("/books/search", searchBooks)
	
	// Start server
	fmt.Println("🚀 Server starting on :8080")
	router.Run(":8080")
}

// Create books table
func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS books (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		author TEXT NOT NULL,
		isbn TEXT UNIQUE,
		price REAL NOT NULL CHECK(price > 0),
		stock INTEGER DEFAULT 0,
		description TEXT
	);`
	
	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Failed to create table:", err)
	}
	
	fmt.Println("✓ Database table ready")
}

// Seed initial data
func seedData() {
	// Check if data already exists
	var count int
	err := db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if err != nil || count > 0 {
		return // Data already seeded
	}
	
	books := []Book{
		{Title: "The Go Programming Language", Author: "Alan Donovan", ISBN: "978-0134190440", Price: 39.99, Stock: 15, Description: "Complete guide to Go"},
		{Title: "Clean Code", Author: "Robert Martin", ISBN: "978-0132350884", Price: 42.50, Stock: 20, Description: "Handbook of Agile Software Craftsmanship"},
		{Title: "Design Patterns", Author: "Gang of Four", ISBN: "978-0201633610", Price: 54.99, Stock: 8, Description: "Elements of Reusable Object-Oriented Software"},
	}
	
	for _, book := range books {
		_, err := db.Exec(
			"INSERT INTO books (title, author, isbn, price, stock, description) VALUES (?, ?, ?, ?, ?, ?)",
			book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description,
		)
		if err != nil {
			log.Printf("Warning: Failed to seed book: %v", err)
		}
	}
	
	fmt.Println("✓ Sample data seeded")
}

// GET /books - Get all books
func getBooks(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, author, isbn, price, stock, description FROM books")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch books",
		})
		return
	}
	defer rows.Close()
	
	books := []Book{}
	for rows.Next() {
		var book Book
		err := rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
			&book.Price, &book.Stock, &book.Description)
		if err != nil {
			continue
		}
		books = append(books, book)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
	})
}

// GET /books/:id - Get single book
func getBook(c *gin.Context) {
	id := c.Param("id")
	
	var book Book
	err := db.QueryRow(
		"SELECT id, title, author, isbn, price, stock, description FROM books WHERE id = ?",
		id,
	).Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
		&book.Price, &book.Stock, &book.Description)
	
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database error",
		})
		return
	}
	
	c.JSON(http.StatusOK, book)
}

// POST /books - Create new book
func createBook(c *gin.Context) {
	var book Book
	
	// Bind and validate JSON
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// Insert into database
	result, err := db.Exec(
		"INSERT INTO books (title, author, isbn, price, stock, description) VALUES (?, ?, ?, ?, ?, ?)",
		book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create book",
		})
		return
	}
	
	// Get generated ID
	id, _ := result.LastInsertId()
	book.ID = int(id)
	
	c.JSON(http.StatusCreated, book)
}

// PUT /books/:id - Update book
func updateBook(c *gin.Context) {
	id := c.Param("id")
	
	var book Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
		})
		return
	}
	
	// Update in database
	result, err := db.Exec(
		"UPDATE books SET title=?, author=?, isbn=?, price=?, stock=?, description=? WHERE id=?",
		book.Title, book.Author, book.ISBN, book.Price, book.Stock, book.Description, id,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update book",
		})
		return
	}
	
	// Check if book exists
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}
	
	// Set ID from URL parameter
	book.ID, _ = strconv.Atoi(id)
	
	c.JSON(http.StatusOK, book)
}

// DELETE /books/:id - Delete book
func deleteBook(c *gin.Context) {
	id := c.Param("id")
	
	result, err := db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete book",
		})
		return
	}
	
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Book deleted successfully",
	})
}

// GET /books/search?q=golang - Search books
func searchBooks(c *gin.Context) {
	query := c.Query("q")
	
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query required",
		})
		return
	}
	
	searchPattern := "%" + query + "%"
	rows, err := db.Query(
		"SELECT id, title, author, isbn, price, stock, description FROM books WHERE title LIKE ? OR author LIKE ?",
		searchPattern, searchPattern,
	)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Search failed",
		})
		return
	}
	defer rows.Close()
	
	books := []Book{}
	for rows.Next() {
		var book Book
		rows.Scan(&book.ID, &book.Title, &book.Author, &book.ISBN, 
			&book.Price, &book.Stock, &book.Description)
		books = append(books, book)
	}
	
	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
		"query": query,
	})
}
Run:

go run bookstore_api.go
Server Output:

✓ Database table ready
✓ Sample data seeded
🚀 Server starting on :8080
[GIN-debug] GET    /books                    --> main.getBooks (3 handlers)
[GIN-debug] GET    /books/:id                --> main.getBook (3 handlers)
[GIN-debug] POST   /books                    --> main.createBook (3 handlers)
[GIN-debug] PUT    /books/:id                --> main.updateBook (3 handlers)
[GIN-debug] DELETE /books/:id                --> main.deleteBook (3 handlers)
[GIN-debug] GET    /books/search             --> main.searchBooks (3 handlers)
[GIN-debug] Listening and serving HTTP on :8080
📝 Detailed Code Explanation:
Understanding Global Database Connection:
var db *sql.DB

func main() {
    var err error
    db, err = sql.Open("sqlite3", "./bookstore.db")
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()
var db *sql.DB declares global database connection
Global so all handler functions can access it
Opened once in main(), shared by all requests
Alternative: Pass as parameter or use dependency injection
Understanding Validation Tags:
type Book struct {
    Title  string  `json:"title" binding:"required"`
    Author string  `json:"author" binding:"required"`
    Price  float64 `json:"price" binding:"required,gt=0"`
}
binding:"required" ensures field is not empty
binding:"required,gt=0" requires value greater than 0
Gin automatically validates when using ShouldBindJSON()
Other validators: min, max, len, email, etc.
Understanding Table Constraints:
CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    isbn TEXT UNIQUE,
    price REAL NOT NULL CHECK(price > 0),
    stock INTEGER DEFAULT 0
);
UNIQUE ensures no duplicate ISBNs
CHECK(price > 0) ensures price is positive
Database enforces these constraints
INSERT/UPDATE fails if constraints violated
Understanding QueryRow vs Query:
// QueryRow - for single row (SELECT with WHERE id = ?)
var book Book
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book.ID, ...)

// Query - for multiple rows (SELECT without WHERE or with LIKE)
rows, err := db.Query("SELECT ... WHERE title LIKE ?", pattern)
defer rows.Close()
for rows.Next() {
    rows.Scan(...)
}
QueryRow() expects exactly one row, returns error if none
Query() returns multiple rows, need to iterate
Always defer rows.Close() with Query()
Understanding Result.RowsAffected():
result, err := db.Exec("UPDATE books SET ... WHERE id=?", id)
rowsAffected, _ := result.RowsAffected()

if rowsAffected == 0 {
    // No rows updated = ID doesn't exist
    c.JSON(http.StatusNotFound, ...)
}
RowsAffected() tells how many rows were changed
0 means UPDATE/DELETE found no matching rows
Useful to distinguish "success but no match" from errors
Understanding LIKE Pattern Matching:
searchPattern := "%" + query + "%"
db.Query("SELECT ... WHERE title LIKE ?", searchPattern)
% is wildcard matching any characters
%golang% matches: "Learning Golang", "golang basics", "Go-lang"
Case-insensitive in SQLite by default
Beginning match: golang%
End match: %golang
Understanding Query Parameters:
func searchBooks(c *gin.Context) {
    query := c.Query("q")  // Get ?q=value from URL
    minPrice := c.DefaultQuery("min_price", "0")  // With default
}
c.Query("key") gets query parameter from URL
URL: /books/search?q=golang&min_price=20
c.Query("q") returns "golang"
c.DefaultQuery() provides default if parameter missing
REST API Design Patterns:
Endpoint	Method	Purpose	Response
/books	GET	List all	200 + array
/books/:id	GET	Get one	200 + object
/books	POST	Create	201 + created object
/books/:id	PUT	Update	200 + updated object
/books/:id	DELETE	Remove	200 + message
/books/search	GET	Search	200 + filtered array
Error Response Patterns:
// 400 Bad Request - Client error
c.JSON(http.StatusBadRequest, gin.H{
    "error": "Invalid data",
    "details": err.Error(),
})

// 404 Not Found - Resource doesn't exist
c.JSON(http.StatusNotFound, gin.H{
    "error": "Book not found",
})

// 500 Internal Server Error - Server problem
c.JSON(http.StatusInternalServerError, gin.H{
    "error": "Database error",
})
Key API Development Concepts:
RESTful Design: Standard HTTP methods for CRUD operations
Validation: Check data before processing
Error Handling: Return appropriate status codes
Database Connection: Single shared connection
Query Parameters: Filter and search data
Structured Responses: Consistent JSON format
Part 4: Testing APIs
📖 Testing with curl Commands
1. Get all books:

curl http://localhost:8080/books
Response:

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan Donovan",
      "isbn": "9780134190440",
      "price": 39.99,
      "stock": 15,
      "description": "Complete guide to Go"
    },
    ...
  ],
  "count": 3
}
2. Get single book:

curl http://localhost:8080/books/1
3. Create new book:

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learning Go",
    "author": "Jon Bodner",
    "isbn": "9781492077213",
    "price": 44.99,
    "stock": 12,
    "description": "An Idiomatic Approach to Real-World Go Programming"
  }'
Response:

{
  "id": 4,
  "title": "Learning Go",
  "author": "Jon Bodner",
  "isbn": "978-1492077213",
  "price": 44.99,
  "stock": 12,
  "description": "An Idiomatic Approach to Real-World Go Programming"
}
4. Update book:

curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Go Programming Language (Updated)",
    "author": "Alan Donovan",
    "isbn": "9780134190440",
    "price": 35.99,
    "stock": 20,
    "description": "Updated complete guide to Go"
  }'
5. Delete book:

curl -X DELETE http://localhost:8080/books/1
Response:

{
  "message": "Book deleted successfully"
}
6. Search books:

# Search by title/author
curl "http://localhost:8080/books/search?q=go"

# Note: URL encode spaces
curl "http://localhost:8080/books/search?q=clean%20code"
Response:

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      ...
    },
    {
      "id": 4,
      "title": "Learning Go",
      ...
    }
  ],
  "count": 2,
  "query": "go"
}
📝 Understanding curl Commands:
curl -X POST http://localhost:8080/books \
     -H "Content-Type: application/json" \
     -d '{"title": "Book Title"}'
curl: Command-line HTTP client
-X POST: Set HTTP method (default is GET)
-H: Add header
-d: Send data (request body)
'...': Single quotes for JSON
Testing Validation:
Invalid data (missing required field):

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title": "Test Book"}'
Response (400 Bad Request):

{
  "error": "Invalid request data",
  "details": "Key: 'Book.Author' Error:Field validation for 'Author' failed on the 'required' tag"
}
Invalid data (negative price):

curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author": "Test Author",
    "price": -10.00
  }'
Response (400 Bad Request):

{
  "error": "Invalid request data",
  "details": "Key: 'Book.Price' Error:Field validation for 'Price' failed on the 'gt' tag"
}
Common Mistakes to Avoid
❌ Mistake 1: SQL Injection Vulnerability
// WRONG - Vulnerable to SQL injection!
id := c.Param("id")
query := "SELECT * FROM books WHERE id = " + id
db.Query(query)
Why it's dangerous:

URL: /books/1; DROP TABLE books;--
Executes: SELECT * FROM books WHERE id = 1; DROP TABLE books;--
Result: All your data is deleted!
✅ Solution: Use Prepared Statements
// CORRECT - Safe from SQL injection
id := c.Param("id")
query := "SELECT * FROM books WHERE id = ?"
db.Query(query, id)
❌ Mistake 2: Not Closing Database Connections
// Wrong - rows never closed
rows, err := db.Query("SELECT * FROM books")
for rows.Next() {
    // Process rows
}
// Forgot defer rows.Close()!
✅ Solution: Always defer Close
rows, err := db.Query("SELECT * FROM books")
if err != nil {
    return err
}
defer rows.Close() // Always clean up

for rows.Next() {
    // Process rows
}
❌ Mistake 3: Not Handling sql.ErrNoRows
// Wrong - treats "not found" as error
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book)
if err != nil {
    return err // Returns error even if book just doesn't exist
}
✅ Solution: Check for sql.ErrNoRows
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&book)
if err == sql.ErrNoRows {
    c.JSON(404, gin.H{"error": "Not found"})
    return
} else if err != nil {
    c.JSON(500, gin.H{"error": "Database error"})
    return
}
❌ Mistake 4: Not Validating Input
// Wrong - accepts any data
var book Book
c.ShouldBindJSON(&book)
db.Exec("INSERT INTO books ...", book.Title, book.Price)
// What if price is negative? What if title is empty?
✅ Solution: Use Validation Tags
type Book struct {
    Title string  `json:"title" binding:"required"`
    Price float64 `json:"price" binding:"required,gt=0"`
}

if err := c.ShouldBindJSON(&book); err != nil {
    c.JSON(400, gin.H{"error": err.Error()})
    return
}
❌ Mistake 5: Wrong HTTP Status Codes
// Wrong - returns 200 OK for not found
if book == nil {
    c.JSON(200, gin.H{"error": "Book not found"})
}
✅ Solution: Use Correct Status Codes
// Correct - returns 404 Not Found
if err == sql.ErrNoRows {
    c.JSON(404, gin.H{"error": "Book not found"})
    return
}
❌ Mistake 6: Not Setting Content-Type for POST/PUT
# Wrong - server won't parse JSON
curl -X POST http://localhost:8080/books -d '{"title":"Test"}'
✅ Solution: Always Set Content-Type
# Correct - includes Content-Type header
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title":"Test"}'
Quick Reference
Gin Router Methods
router := gin.Default()

// HTTP methods
router.GET("/path", handler)
router.POST("/path", handler)
router.PUT("/path", handler)
router.DELETE("/path", handler)
router.PATCH("/path", handler)

// Route parameters
router.GET("/books/:id", handler)  // /books/1
router.GET("/users/:id/posts/:postId", handler)  // /users/5/posts/10

// Query parameters
router.GET("/search", handler)  // /search?q=golang&page=2

// Route groups
api := router.Group("/api/v1")
{
    api.GET("/books", getBooks)
    api.POST("/books", createBook)
}
Gin Context Methods
// Get route parameters
id := c.Param("id")

// Get query parameters
query := c.Query("q")              // Returns "" if not present
page := c.DefaultQuery("page", "1") // Returns default if not present

// Bind JSON request
var data MyStruct
err := c.ShouldBindJSON(&data)

// Send JSON response
c.JSON(200, data)
c.JSON(200, gin.H{"key": "value"})

// Send string response
c.String(200, "Hello World")

// Set headers
c.Header("Content-Type", "application/json")

// Abort with error
c.AbortWithStatusJSON(400, gin.H{"error": "Bad request"})
Database Operations
// Open connection
db, err := sql.Open("sqlite3", "./database.db")
defer db.Close()

// Execute (INSERT, UPDATE, DELETE)
result, err := db.Exec("INSERT INTO ... VALUES (?, ?)", val1, val2)
id, _ := result.LastInsertId()
rows, _ := result.RowsAffected()

// Query single row
var data MyStruct
err := db.QueryRow("SELECT ... WHERE id = ?", id).Scan(&data.Field1, &data.Field2)

// Query multiple rows
rows, err := db.Query("SELECT ... WHERE ...")
defer rows.Close()
for rows.Next() {
    var data MyStruct
    rows.Scan(&data.Field1, &data.Field2)
}

// Check for no rows
if err == sql.ErrNoRows {
    // Handle not found
}
Validation Tags
type Book struct {
    Title  string  `binding:"required"`           // Must not be empty
    Price  float64 `binding:"required,gt=0"`      // Must be > 0
    Pages  int     `binding:"required,min=1,max=10000"` // Range
    Email  string  `binding:"required,email"`      // Valid email
    ISBN   string  `binding:"required,len=13"`     // Exact length
    Rating int     `binding:"required,oneof=1 2 3 4 5"` // Must be one of
}
HTTP Status Codes Reference
// Success
http.StatusOK           // 200
http.StatusCreated      // 201
http.StatusNoContent    // 204

// Client Errors
http.StatusBadRequest   // 400 - Invalid input
http.StatusUnauthorized // 401 - Not authenticated
http.StatusForbidden    // 403 - Not allowed
http.StatusNotFound     // 404 - Resource not found
http.StatusConflict     // 409 - Duplicate/conflict

// Server Errors
http.StatusInternalServerError // 500 - Server error
http.StatusServiceUnavailable  // 503 - Service down
SQL Quick Reference
-- Create table
CREATE TABLE books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    price REAL CHECK(price > 0),
    isbn TEXT UNIQUE
);

-- Insert
INSERT INTO books (title, price) VALUES (?, ?);

-- Select all
SELECT * FROM books;

-- Select with condition
SELECT * FROM books WHERE price > 20;

-- Update
UPDATE books SET price = ? WHERE id = ?;

-- Delete
DELETE FROM books WHERE id = ?;

-- Search
SELECT * FROM books WHERE title LIKE '%golang%';

-- Order
SELECT * FROM books ORDER BY price DESC;

-- Limit
SELECT * FROM books LIMIT 10 OFFSET 20;
Best Practices Summary
✅ DO:
Always use prepared statements (? placeholders) to prevent SQL injection
Close database connections with defer
Validate input using binding tags
Return correct HTTP status codes
Handle errors appropriately - distinguish between not found, bad input, and server errors
Use meaningful error messages to help API consumers
Check sql.ErrNoRows separately from other errors
Use transactions for multiple related operations
Set Content-Type header when sending JSON
Test your API with curl or Postman
❌ DON'T:
Never concatenate SQL strings with user input
Don't ignore errors - always check and handle them
Don't forget to close rows, connections, or files
Don't return 200 OK for errors
Don't expose internal errors to API consumers
Don't forget validation - trust no input
Don't leave debugging code in production
Don't hardcode sensitive data (API keys, passwords)
Next Steps
Now that you've studied the sample code:

✅ Make sure you understand each sample
✅ Run the samples on your machine
✅ Test APIs with curl commands
✅ Experiment with modifying the samples
➡️ Now attempt the tasks in Lab_06_Tasks
Good luck! 🚀

End of Lab 06 Sample Guide_Tasks**

Good luck! 🚀

End of Lab 06 Sample Guide