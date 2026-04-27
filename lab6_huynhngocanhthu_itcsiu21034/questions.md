Lab 06 REST API with Gin Framework - Tasks
Duration: 2.5 hours | Points: 100


Lab 06 REST API with Gin Framework - Tasks
Lab Overview
Setup (5 minutes)
Create New Project
Install Required Packages
📚 Study Materials
✍️ Task 1: Basic Book CRUD Operations (15 points)
🎯 Real-World Application
✍️ Task 2: Advanced Query Operations (20 points)
🎯 Real-World Application
✍️ Task 3: Author Management with Relationships (20 points)
🎯 Real-World Application
✍️ Task 4: Pagination and Advanced Validation (20 points)
🎯 Real-World Application
✍️ Task 5: Complete Bookstore API with Statistics (25 points) - REQUIRED
🎯 Real-World Application
Submission Requirements (100 points)
Tasks (85 points)
Code Quality (15 points)
Bonus (+15 points)
Testing Checklist
Connection to Final Project (MangaHub)
What You Practiced (Books):
Direct Skill Transfer:
Code Patterns You Can Reuse:
What Changes for MangaHub:
Next Steps for Your Project:
Getting Help
Common SQL Queries Reference
Lab Overview
Objective: Learn to build production-ready REST APIs using the Gin framework with SQLite database integration, implementing complete CRUD operations and advanced features.

What You'll Build: A comprehensive Book Store REST API with database integration, input validation, search capabilities, and advanced filtering - working with books and authors.

Why This Matters for Your Project:
The skills you learn here apply directly to your MangaHub project:

Building REST APIs for manga CRUD operations (books → manga)
Database relationships (authors → manga authors/artists)
Search and filtering (book search → manga search by genre/tags)
Input validation and error handling
Pagination for large datasets
JSON API responses
Key Transferable Skills:

✅ REST API design patterns
✅ Database CRUD operations with SQLite
✅ Request validation and error handling
✅ Relationships and joins
✅ Search and filtering
✅ Pagination implementation
Setup (5 minutes)
Create New Project
mkdir bookstore-api
cd bookstore-api
go mod init bookstore-api
Install Required Packages
# Gin web framework
go get github.com/gin-gonic/gin

# SQLite driver
go get github.com/mattn/go-sqlite3

# Optional: Validator (already included with Gin)
go get github.com/go-playground/validator/v10
📚 Study Materials
Before starting the tasks, make sure to read through the Lab_06_Sample_Guide file which contains:

SQLite database basics with detailed explanations
Gin framework introduction
Complete REST API examples
curl testing commands
Common mistakes and solutions
✍️ Task 1: Basic Book CRUD Operations (15 points)
🎯 Real-World Application
Every e-commerce platform needs basic CRUD operations for their products. Amazon manages millions of books with these exact operations! Companies like Goodreads, Google Books, and Apple Books all use REST APIs with CRUD operations for their catalogs. This is the foundation of any data-driven application - master it with books, apply it to manga in your project!

Challenge: Build a REST API for basic book management with database persistence.

Instructions:

Create Database Schema:
// In your main function, create this table:
CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    author TEXT NOT NULL,
    isbn TEXT UNIQUE,
    price REAL NOT NULL CHECK(price > 0),
    stock INTEGER DEFAULT 0,
    published_year INTEGER,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
Create Book struct:
type Book struct {
    ID            int     `json:"id"`
    Title         string  `json:"title" binding:"required"`
    Author        string  `json:"author" binding:"required"`
    ISBN          string  `json:"isbn"`
    Price         float64 `json:"price" binding:"required,gt=0"`
    Stock         int     `json:"stock" binding:"gte=0"`
    PublishedYear int     `json:"published_year"`
    Description   string  `json:"description"`
    CreatedAt     string  `json:"created_at"`
}
Implement these endpoints:

GET /books - Get all books
GET /books/:id - Get single book by ID
POST /books - Create new book
PUT /books/:id - Update existing book
DELETE /books/:id - Delete book
Seed some initial data (at least 5 books)

Starter Code:

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	
	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

type Book struct {
	ID            int     `json:"id"`
	Title         string  `json:"title" binding:"required"`
	Author        string  `json:"author" binding:"required"`
	ISBN          string  `json:"isbn"`
	Price         float64 `json:"price" binding:"required,gt=0"`
	Stock         int     `json:"stock" binding:"gte=0"`
	PublishedYear int     `json:"published_year"`
	Description   string  `json:"description"`
	CreatedAt     string  `json:"created_at"`
}

var db *sql.DB

func initDB() error {
	var err error
	db, err = sql.Open("sqlite3", "./bookstore.db")
	if err != nil {
		return err
	}
	
	// TODO: Create books table
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS books (
		-- TODO: Add your table schema here
	);`
	
	_, err = db.Exec(createTableSQL)
	return err
}

func seedData() {
	// TODO: Insert 5 sample books
	// Hint: Check if data already exists first
	var count int
	db.QueryRow("SELECT COUNT(*) FROM books").Scan(&count)
	if count > 0 {
		return // Already seeded
	}
	
	// TODO: Insert sample books
	// Example books:
	// - The Go Programming Language
	// - Clean Code
	// - Design Patterns
	// - The Pragmatic Programmer
	// - Code Complete
}

// GET /books
func getBooks(c *gin.Context) {
	// TODO: Query all books from database
	// TODO: Return as JSON array with count
}

// GET /books/:id
func getBook(c *gin.Context) {
	// TODO: Get id from URL parameter
	// TODO: Query book from database
	// TODO: Handle not found case
	// TODO: Return book as JSON
}

// POST /books
func createBook(c *gin.Context) {
	var book Book
	
	// TODO: Bind and validate JSON
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request data",
			"details": err.Error(),
		})
		return
	}
	
	// TODO: Insert into database
	// TODO: Get generated ID
	// TODO: Return created book with 201 status
}

// PUT /books/:id
func updateBook(c *gin.Context) {
	// TODO: Get id from URL
	// TODO: Bind and validate JSON
	// TODO: Update in database
	// TODO: Check if book exists (RowsAffected)
	// TODO: Return updated book
}

// DELETE /books/:id
func deleteBook(c *gin.Context) {
	// TODO: Get id from URL
	// TODO: Delete from database
	// TODO: Check if book exists (RowsAffected)
	// TODO: Return success message
}

func main() {
	// Initialize database
	if err := initDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.Close()
	
	seedData()
	
	// Create router
	router := gin.Default()
	
	// TODO: Register routes
	router.GET("/books", getBooks)
	router.GET("/books/:id", getBook)
	router.POST("/books", createBook)
	router.PUT("/books/:id", updateBook)
	router.DELETE("/books/:id", deleteBook)
	
	fmt.Println("🚀 Server starting on :8080")
	router.Run(":8080")
}
Testing with curl:

# Get all books
curl http://localhost:8080/books

# Get book by ID
curl http://localhost:8080/books/1

# Create new book
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learning Go",
    "author": "Jon Bodner",
    "isbn": "978-1492077213",
    "price": 44.99,
    "stock": 15,
    "published_year": 2021,
    "description": "An Idiomatic Approach to Real-World Go Programming"
  }'

# Update book
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "The Go Programming Language (2nd Edition)",
    "author": "Alan Donovan",
    "isbn": "978-0134190440",
    "price": 39.99,
    "stock": 20,
    "published_year": 2015,
    "description": "Complete guide to Go programming"
  }'

# Delete book
curl -X DELETE http://localhost:8080/books/1
Expected Output (GET /books):

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan Donovan",
      "isbn": "978-0134190440",
      "price": 39.99,
      "stock": 15,
      "published_year": 2015,
      "description": "Complete guide to Go",
      "created_at": "2024-01-15 10:30:00"
    },
    ...
  ],
  "count": 5
}
Grading Criteria (15 points):

✅ Database table created correctly (2 points)
✅ Data seeding works (1 point)
✅ GET /books returns all books (3 points)
✅ GET /books/:id returns single book (2 points)
✅ POST /books creates new book (3 points)
✅ PUT /books/:id updates book (2 points)
✅ DELETE /books/:id deletes book (2 points)
✍️ Task 2: Advanced Query Operations (20 points)
🎯 Real-World Application
Search functionality is critical for any e-commerce site! When you search "golang programming" on Amazon, you get filtered, sorted results instantly. Netflix, Spotify, YouTube - they all have powerful search features. In this task, you'll build the same search patterns that power these applications. These exact patterns will be used in your MangaHub project for searching manga by title, genre, and tags!

Challenge: Implement advanced search, filtering, and sorting capabilities.

Instructions:

Implement Search Endpoint:

GET /books/search?q=golang - Search by title OR author
Support case-insensitive search
Return matching books with count
Implement Filter Endpoints:

GET /books/filter?min_price=20&max_price=50 - Filter by price range
GET /books/filter?year=2023 - Filter by publication year
GET /books/filter?author=Martin - Filter by author (partial match)
Implement Sort Endpoint:

GET /books?sort=price_asc - Sort by price ascending
GET /books?sort=price_desc - Sort by price descending
GET /books?sort=title - Sort by title alphabetically
GET /books?sort=year_desc - Sort by year (newest first)
Combine filters:

Support multiple parameters: /books?sort=price_desc&min_price=20
Starter Code:

// Add these new handler functions

// GET /books/search?q=query
func searchBooks(c *gin.Context) {
	query := c.Query("q")
	
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Search query required",
		})
		return
	}
	
	// TODO: Search books where title OR author contains query
	// Hint: Use LIKE with % wildcards
	// SELECT ... WHERE title LIKE ? OR author LIKE ?
	searchPattern := "%" + query + "%"
	
	// TODO: Execute query and return results
}

// GET /books/filter?min_price=X&max_price=Y&author=Z&year=YYYY
func filterBooks(c *gin.Context) {
	// Get query parameters
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")
	author := c.Query("author")
	year := c.Query("year")
	
	// TODO: Build dynamic SQL query based on provided parameters
	// Start with: query := "SELECT ... FROM books WHERE 1=1"
	// Add conditions only for provided parameters
	// Example: if minPrice != "" { query += " AND price >= ?" }
	
	// TODO: Execute query with appropriate parameters
	// TODO: Return filtered results
}

// Modify getBooks to support sorting
func getBooks(c *gin.Context) {
	sortBy := c.DefaultQuery("sort", "id")
	
	// TODO: Validate sort parameter
	validSorts := map[string]string{
		"price_asc":  "price ASC",
		"price_desc": "price DESC",
		"title":      "title ASC",
		"year_desc":  "published_year DESC",
		"id":         "id ASC",
	}
	
	orderBy, ok := validSorts[sortBy]
	if !ok {
		orderBy = "id ASC" // Default
	}
	
	// TODO: Query with ORDER BY clause
	query := fmt.Sprintf("SELECT ... FROM books ORDER BY %s", orderBy)
	
	// TODO: Execute and return results
}

// In main(), register new routes:
func main() {
	// ... existing code ...
	
	router.GET("/books/search", searchBooks)
	router.GET("/books/filter", filterBooks)
	
	// ... rest of code ...
}
Testing with curl:

# Search books
curl "http://localhost:8080/books/search?q=go"
curl "http://localhost:8080/books/search?q=programming"

# Filter by price range
curl "http://localhost:8080/books/filter?min_price=20&max_price=45"

# Filter by year
curl "http://localhost:8080/books/filter?year=2021"

# Filter by author
curl "http://localhost:8080/books/filter?author=Martin"

# Combine filters
curl "http://localhost:8080/books/filter?min_price=30&author=Don"

# Sort books
curl "http://localhost:8080/books?sort=price_asc"
curl "http://localhost:8080/books?sort=title"
curl "http://localhost:8080/books?sort=year_desc"
Expected Output (Search):

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      "author": "Alan Donovan",
      ...
    },
    {
      "id": 6,
      "title": "Learning Go",
      "author": "Jon Bodner",
      ...
    }
  ],
  "count": 2,
  "query": "go"
}
Expected Output (Filter):

{
  "books": [
    {
      "id": 2,
      "title": "Clean Code",
      "price": 42.50,
      ...
    }
  ],
  "count": 1,
  "filters": {
    "min_price": "20",
    "max_price": "45"
  }
}
Grading Criteria (20 points):

✅ Search by title/author works (5 points)
✅ Filter by price range works (4 points)
✅ Filter by year works (3 points)
✅ Filter by author works (3 points)
✅ Sorting works correctly (3 points)
✅ Multiple filters can be combined (2 points)
✍️ Task 3: Author Management with Relationships (20 points)
🎯 Real-World Application
Real-world databases use relationships to avoid data duplication. On Goodreads, one author can have many books. On IMDb, one director has many movies. In your MangaHub project, one manga artist will have many manga series. This task teaches you the fundamental database relationship pattern used by every major application - from social media to e-commerce!

Challenge: Create an Author entity and establish a one-to-many relationship with Books.

Instructions:

Create Authors Table:
CREATE TABLE IF NOT EXISTS authors (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    bio TEXT,
    birth_year INTEGER,
    country TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
Modify Books Table:
-- Add author_id column and foreign key
ALTER TABLE books ADD COLUMN author_id INTEGER;

-- Note: SQLite doesn't enforce foreign keys by default
-- You'll handle relationships in application code
Create Author struct:
type Author struct {
    ID        int    `json:"id"`
    Name      string `json:"name" binding:"required"`
    Bio       string `json:"bio"`
    BirthYear int    `json:"birth_year"`
    Country   string `json:"country"`
    CreatedAt string `json:"created_at"`
}

type BookWithAuthor struct {
    Book
    AuthorName string `json:"author_name"`
    AuthorBio  string `json:"author_bio"`
}
Implement Author endpoints:

GET /authors - List all authors
GET /authors/:id - Get single author
POST /authors - Create new author
PUT /authors/:id - Update author
DELETE /authors/:id - Delete author (if no books)
GET /authors/:id/books - Get all books by this author
Update Book endpoints:

Modify POST /books to accept author_id
Modify GET /books/:id to include author information (join)
Modify GET /books to include author names (join)
Starter Code:

type Author struct {
	ID        int    `json:"id"`
	Name      string `json:"name" binding:"required"`
	Bio       string `json:"bio"`
	BirthYear int    `json:"birth_year"`
	Country   string `json:"country"`
	CreatedAt string `json:"created_at"`
}

type BookWithAuthor struct {
	ID            int     `json:"id"`
	Title         string  `json:"title"`
	AuthorID      int     `json:"author_id"`
	AuthorName    string  `json:"author_name"`
	ISBN          string  `json:"isbn"`
	Price         float64 `json:"price"`
	Stock         int     `json:"stock"`
	PublishedYear int     `json:"published_year"`
	Description   string  `json:"description"`
}

func initDB() error {
	// ... existing code ...
	
	// Create authors table
	createAuthorsSQL := `
	CREATE TABLE IF NOT EXISTS authors (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		bio TEXT,
		birth_year INTEGER,
		country TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	
	_, err = db.Exec(createAuthorsSQL)
	if err != nil {
		return err
	}
	
	// TODO: Check if author_id column exists in books table
	// If not, you may need to recreate the books table with author_id
	
	return nil
}

func seedAuthors() {
	// TODO: Insert sample authors
	var count int
	db.QueryRow("SELECT COUNT(*) FROM authors").Scan(&count)
	if count > 0 {
		return
	}
	
	authors := []Author{
		{Name: "Robert C. Martin", Bio: "Software engineer and author", BirthYear: 1952, Country: "USA"},
		{Name: "Gang of Four", Bio: "Design patterns pioneers", BirthYear: 0, Country: "Various"},
		{Name: "Alan Donovan", Bio: "Go team member at Google", BirthYear: 0, Country: "USA"},
		// TODO: Add more authors
	}
	
	// TODO: Insert authors into database
}

// GET /authors
func getAuthors(c *gin.Context) {
	// TODO: Query all authors
	// TODO: Return as JSON array
}

// GET /authors/:id
func getAuthor(c *gin.Context) {
	// TODO: Get author by ID
	// TODO: Handle not found
}

// POST /authors
func createAuthor(c *gin.Context) {
	var author Author
	
	// TODO: Bind JSON
	// TODO: Check for duplicate name
	// TODO: Insert into database
	// TODO: Return created author
}

// PUT /authors/:id
func updateAuthor(c *gin.Context) {
	// TODO: Similar to updateBook
}

// DELETE /authors/:id
func deleteAuthor(c *gin.Context) {
	id := c.Param("id")
	
	// TODO: Check if author has books
	var bookCount int
	err := db.QueryRow("SELECT COUNT(*) FROM books WHERE author_id = ?", id).Scan(&bookCount)
	
	if bookCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Cannot delete author with existing books",
			"book_count": bookCount,
		})
		return
	}
	
	// TODO: Delete author
}

// GET /authors/:id/books
func getAuthorBooks(c *gin.Context) {
	authorID := c.Param("id")
	
	// TODO: Query all books by this author
	// SELECT * FROM books WHERE author_id = ?
	
	// TODO: Return books array
}

// Modify getBooks to include author information
func getBooksWithAuthors(c *gin.Context) {
	// TODO: Use JOIN to get books with author names
	query := `
	SELECT b.id, b.title, b.author_id, a.name as author_name, 
	       b.isbn, b.price, b.stock, b.published_year, b.description
	FROM books b
	LEFT JOIN authors a ON b.author_id = a.id
	ORDER BY b.id`
	
	// TODO: Execute query and scan results
}

func main() {
	// ... existing code ...
	
	seedAuthors()
	
	// Register author routes
	router.GET("/authors", getAuthors)
	router.GET("/authors/:id", getAuthor)
	router.POST("/authors", createAuthor)
	router.PUT("/authors/:id", updateAuthor)
	router.DELETE("/authors/:id", deleteAuthor)
	router.GET("/authors/:id/books", getAuthorBooks)
	
	// ... rest of code ...
}
Testing with curl:

# Create author
curl -X POST http://localhost:8080/authors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Martin Fowler",
    "bio": "Software development expert",
    "birth_year": 1963,
    "country": "UK"
  }'

# Get all authors
curl http://localhost:8080/authors

# Get author books
curl http://localhost:8080/authors/1/books

# Create book with author
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Refactoring",
    "author_id": 1,
    "isbn": "978-0134757599",
    "price": 49.99,
    "stock": 12,
    "published_year": 2018
  }'

# Try to delete author with books (should fail)
curl -X DELETE http://localhost:8080/authors/1
Expected Output (GET /authors/:id/books):

{
  "author": {
    "id": 1,
    "name": "Robert C. Martin",
    "bio": "Software engineer and author",
    "birth_year": 1952,
    "country": "USA"
  },
  "books": [
    {
      "id": 2,
      "title": "Clean Code",
      "author_id": 1,
      "price": 42.50,
      ...
    },
    {
      "id": 5,
      "title": "Clean Architecture",
      "author_id": 1,
      "price": 39.99,
      ...
    }
  ],
  "count": 2
}
Grading Criteria (20 points):

✅ Authors table created correctly (2 points)
✅ GET /authors works (3 points)
✅ POST /authors creates author (3 points)
✅ GET /authors/:id/books returns author's books (4 points)
✅ Books with author information (JOIN query) (4 points)
✅ DELETE author prevents deletion if books exist (2 points)
✅ UPDATE author works (2 points)
✍️ Task 4: Pagination and Advanced Validation (20 points)
🎯 Real-World Application
Imagine loading 10,000 books at once - your app would crash! That's why every major site uses pagination. Google shows 10 results per page. Amazon shows 24 products per page. Instagram loads 20 posts at a time. This isn't just good practice - it's essential for scalability. Your MangaHub project will have thousands of manga entries, so pagination is critical!

Challenge: Implement pagination for book listings and advanced input validation.

Instructions:

Implement Pagination:

GET /books?page=1&limit=10 - Get books with pagination
Default: page=1, limit=20
Return pagination metadata:
​​​​​{
​​​​​  "books": [...],
​​​​​  "pagination": {
​​​​​    "page": 1,
​​​​​    "limit": 10,
​​​​​    "total": 50,
​​​​​    "total_pages": 5,
​​​​​    "has_next": true,
​​​​​    "has_prev": false
​​​​​  }
​​​​​}
Implement Advanced Validation:

Price must be between 0.01 and 1000.00
ISBN must be valid format (10 or 13 digits)
Published year must be between 1800 and current year
Stock cannot be negative
Title must be at least 3 characters
Add Custom Error Messages:

Return user-friendly error messages
Include field name and validation rule that failed
Starter Code:

import (
	"regexp"
	"time"
)

type PaginationMeta struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

type PaginatedBooksResponse struct {
	Books      []BookWithAuthor `json:"books"`
	Pagination PaginationMeta   `json:"pagination"`
}

// Enhanced Book struct with validation
type Book struct {
	ID            int     `json:"id"`
	Title         string  `json:"title" binding:"required,min=3"`
	AuthorID      int     `json:"author_id" binding:"required"`
	ISBN          string  `json:"isbn" binding:"required"`
	Price         float64 `json:"price" binding:"required,min=0.01,max=1000"`
	Stock         int     `json:"stock" binding:"gte=0"`
	PublishedYear int     `json:"published_year"`
	Description   string  `json:"description"`
}

// Validate ISBN format
func validateISBN(isbn string) error {
	// Remove hyphens
	isbn = regexp.MustCompile(`-`).ReplaceAllString(isbn, "")
	
	// Check if it's 10 or 13 digits
	if len(isbn) != 10 && len(isbn) != 13 {
		return fmt.Errorf("ISBN must be 10 or 13 digits")
	}
	
	// Check if all characters are digits
	if !regexp.MustCompile(`^\d+$`).MatchString(isbn) {
		return fmt.Errorf("ISBN must contain only digits")
	}
	
	return nil
}

// Validate published year
func validatePublishedYear(year int) error {
	currentYear := time.Now().Year()
	
	if year < 1800 || year > currentYear {
		return fmt.Errorf("published year must be between 1800 and %d", currentYear)
	}
	
	return nil
}

// GET /books with pagination
func getBooksPaginated(c *gin.Context) {
	// Parse pagination parameters
	page := parseIntQuery(c, "page", 1)
	limit := parseIntQuery(c, "limit", 20)
	
	// Validate parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	
	// Calculate offset
	offset := (page - 1) * limit
	
	// TODO: Get total count
	var total int
	err := db.QueryRow("SELECT COUNT(*) FROM books").Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to count books",
		})
		return
	}
	
	// TODO: Query books with LIMIT and OFFSET
	query := `
	SELECT b.id, b.title, b.author_id, a.name as author_name,
	       b.isbn, b.price, b.stock, b.published_year, b.description
	FROM books b
	LEFT JOIN authors a ON b.author_id = a.id
	ORDER BY b.id
	LIMIT ? OFFSET ?`
	
	// TODO: Execute query and build response
	
	// Calculate pagination metadata
	totalPages := (total + limit - 1) / limit
	
	pagination := PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
	
	// TODO: Return response with pagination
	c.JSON(http.StatusOK, PaginatedBooksResponse{
		Books:      books,
		Pagination: pagination,
	})
}

// Helper function to parse integer query parameters
func parseIntQuery(c *gin.Context, key string, defaultValue int) int {
	valueStr := c.Query(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// Enhanced createBook with custom validation
func createBookEnhanced(c *gin.Context) {
	var book Book
	
	// Bind JSON with standard validation
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validation failed",
			"details": err.Error(),
		})
		return
	}
	
	// Custom validations
	if err := validateISBN(book.ISBN); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid ISBN",
			"details": err.Error(),
		})
		return
	}
	
	if err := validatePublishedYear(book.PublishedYear); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid published year",
			"details": err.Error(),
		})
		return
	}
	
	// TODO: Check if author exists
	var authorExists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM authors WHERE id = ?)", book.AuthorID).Scan(&authorExists)
	if err != nil || !authorExists {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Author not found",
			"details": fmt.Sprintf("Author with ID %d does not exist", book.AuthorID),
		})
		return
	}
	
	// TODO: Insert book into database
	// TODO: Return created book
}

func main() {
	// ... existing code ...
	
	// Replace old getBooks with paginated version
	router.GET("/books", getBooksPaginated)
	
	// ... rest of code ...
}
Testing with curl:

# Get first page (default limit=20)
curl "http://localhost:8080/books?page=1"

# Get second page with custom limit
curl "http://localhost:8080/books?page=2&limit=5"

# Test validation - invalid price
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author_id": 1,
    "isbn": "1234567890",
    "price": 2000.00,
    "stock": 10,
    "published_year": 2023
  }'

# Test validation - invalid ISBN
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author_id": 1,
    "isbn": "12345",
    "price": 29.99,
    "stock": 10,
    "published_year": 2023
  }'

# Test validation - invalid year
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Test Book",
    "author_id": 1,
    "isbn": "1234567890",
    "price": 29.99,
    "stock": 10,
    "published_year": 2050
  }'
Expected Output (Paginated):

{
  "books": [
    {
      "id": 1,
      "title": "The Go Programming Language",
      ...
    },
    {
      "id": 2,
      "title": "Clean Code",
      ...
    }
  ],
  "pagination": {
    "page": 1,
    "limit": 10,
    "total": 25,
    "total_pages": 3,
    "has_next": true,
    "has_prev": false
  }
}
Expected Output (Validation Error):

{
  "error": "Invalid ISBN",
  "details": "ISBN must be 10 or 13 digits"
}
Grading Criteria (20 points):

✅ Pagination implemented correctly (5 points)
✅ Pagination metadata accurate (3 points)
✅ ISBN validation works (3 points)
✅ Year validation works (3 points)
✅ Price range validation works (2 points)
✅ Author existence check works (2 points)
✅ User-friendly error messages (2 points)
✍️ Task 5: Complete Bookstore API with Statistics (25 points) - REQUIRED
🎯 Real-World Application
Analytics and statistics are crucial for any business! Amazon tracks inventory levels, best-sellers, revenue by category. Netflix shows trending content and viewing statistics. Your MangaHub project needs similar features - most popular manga, reading statistics, genre trends. This task pulls everything together into a professional, production-ready API!

Challenge: Build a complete bookstore API with advanced features, statistics, and a dashboard endpoint.

Instructions:

Implement Statistics Endpoint:

GET /stats - Get bookstore statistics
​​​​​{
​​​​​  "total_books": 50,
​​​​​  "total_authors": 15,
​​​​​  "total_value": 2499.50,
​​​​​  "low_stock": 8,
​​​​​  "out_of_stock": 2,
​​​​​  "most_expensive": {...},
​​​​​  "cheapest": {...},
​​​​​  "most_stocked": {...},
​​​​​  "books_by_year": {...},
​​​​​  "average_price": 49.99
​​​​​}
Implement Top Books Endpoints:

GET /books/top/expensive?limit=5 - Most expensive books
GET /books/top/stocked?limit=5 - Books with highest stock
GET /books/top/recent?limit=10 - Recently added books
Implement Inventory Management:

POST /books/:id/restock - Increase stock
​​​​​{
​​​​​  "quantity": 10
​​​​​}
POST /books/:id/sell - Decrease stock
​​​​​{
​​​​​  "quantity": 1
​​​​​}
Return error if insufficient stock
Implement Bulk Operations:

POST /books/bulk - Create multiple books at once
​​​​​{
​​​​​  "books": [
​​​​​    {...},
​​​​​    {...}
​​​​​  ]
​​​​​}
Return success count and any errors
Add API Documentation Endpoint:

GET / - Return API documentation with all endpoints
Starter Code:

type Statistics struct {
	TotalBooks     int                `json:"total_books"`
	TotalAuthors   int                `json:"total_authors"`
	TotalValue     float64            `json:"total_value"`
	LowStock       int                `json:"low_stock"`        // Stock < 10
	OutOfStock     int                `json:"out_of_stock"`     // Stock = 0
	MostExpensive  *BookWithAuthor    `json:"most_expensive"`
	Cheapest       *BookWithAuthor    `json:"cheapest"`
	MostStocked    *BookWithAuthor    `json:"most_stocked"`
	BooksByYear    map[int]int        `json:"books_by_year"`
	AveragePrice   float64            `json:"average_price"`
}

type RestockRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type SellRequest struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

type BulkCreateRequest struct {
	Books []Book `json:"books" binding:"required,min=1,dive"`
}

type BulkCreateResponse struct {
	Success      int      `json:"success"`
	Failed       int      `json:"failed"`
	CreatedBooks []Book   `json:"created_books"`
	Errors       []string `json:"errors,omitempty"`
}

// GET /stats
func getStatistics(c *gin.Context) {
	var stats Statistics
	
	// TODO: Count total books
	db.QueryRow("SELECT COUNT(*) FROM books").Scan(&stats.TotalBooks)
	
	// TODO: Count total authors
	db.QueryRow("SELECT COUNT(*) FROM authors").Scan(&stats.TotalAuthors)
	
	// TODO: Calculate total inventory value
	db.QueryRow("SELECT SUM(price * stock) FROM books").Scan(&stats.TotalValue)
	
	// TODO: Count low stock books (stock < 10)
	db.QueryRow("SELECT COUNT(*) FROM books WHERE stock < 10 AND stock > 0").Scan(&stats.LowStock)
	
	// TODO: Count out of stock books
	db.QueryRow("SELECT COUNT(*) FROM books WHERE stock = 0").Scan(&stats.OutOfStock)
	
	// TODO: Get most expensive book
	// SELECT b.*, a.name FROM books b LEFT JOIN authors a ON b.author_id = a.id
	// ORDER BY price DESC LIMIT 1
	
	// TODO: Get cheapest book
	
	// TODO: Get most stocked book
	
	// TODO: Get books by year distribution
	// SELECT published_year, COUNT(*) FROM books GROUP BY published_year
	
	// TODO: Calculate average price
	db.QueryRow("SELECT AVG(price) FROM books").Scan(&stats.AveragePrice)
	
	c.JSON(http.StatusOK, stats)
}

// GET /books/top/expensive?limit=5
func getTopExpensive(c *gin.Context) {
	limit := parseIntQuery(c, "limit", 5)
	
	// TODO: Query most expensive books
	query := `
	SELECT b.id, b.title, b.author_id, a.name as author_name,
	       b.isbn, b.price, b.stock, b.published_year, b.description
	FROM books b
	LEFT JOIN authors a ON b.author_id = a.id
	ORDER BY b.price DESC
	LIMIT ?`
	
	// TODO: Execute and return results
}

// GET /books/top/stocked?limit=5
func getTopStocked(c *gin.Context) {
	// TODO: Similar to getTopExpensive but ORDER BY stock DESC
}

// GET /books/top/recent?limit=10
func getRecentBooks(c *gin.Context) {
	// TODO: ORDER BY created_at DESC
}

// POST /books/:id/restock
func restockBook(c *gin.Context) {
	id := c.Param("id")
	
	var req RestockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
			"details": err.Error(),
		})
		return
	}
	
	// TODO: Update stock: UPDATE books SET stock = stock + ? WHERE id = ?
	result, err := db.Exec("UPDATE books SET stock = stock + ? WHERE id = ?", req.Quantity, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to restock",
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
	
	// TODO: Get updated book and return
	var book Book
	// ... query book ...
	
	c.JSON(http.StatusOK, gin.H{
		"message": "Book restocked successfully",
		"book": book,
	})
}

// POST /books/:id/sell
func sellBook(c *gin.Context) {
	id := c.Param("id")
	
	var req SellRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
		})
		return
	}
	
	// TODO: Check current stock first
	var currentStock int
	err := db.QueryRow("SELECT stock FROM books WHERE id = ?", id).Scan(&currentStock)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Book not found",
		})
		return
	}
	
	// Check if sufficient stock
	if currentStock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Insufficient stock",
			"available": currentStock,
			"requested": req.Quantity,
		})
		return
	}
	
	// TODO: Update stock: UPDATE books SET stock = stock - ? WHERE id = ?
	
	// TODO: Get updated book and return
}

// POST /books/bulk
func createBulkBooks(c *gin.Context) {
	var req BulkCreateRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request",
			"details": err.Error(),
		})
		return
	}
	
	var response BulkCreateResponse
	
	// TODO: Loop through books and create each one
	for _, book := range req.Books {
		// Validate each book
		if err := validateISBN(book.ISBN); err != nil {
			response.Failed++
			response.Errors = append(response.Errors, 
				fmt.Sprintf("Book '%s': %v", book.Title, err))
			continue
		}
		
		// TODO: Insert book
		result, err := db.Exec(
			"INSERT INTO books (title, author_id, isbn, price, stock, published_year, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
			book.Title, book.AuthorID, book.ISBN, book.Price, book.Stock, book.PublishedYear, book.Description,
		)
		
		if err != nil {
			response.Failed++
			response.Errors = append(response.Errors, 
				fmt.Sprintf("Book '%s': %v", book.Title, err))
			continue
		}
		
		// Get ID and add to success list
		id, _ := result.LastInsertId()
		book.ID = int(id)
		response.CreatedBooks = append(response.CreatedBooks, book)
		response.Success++
	}
	
	c.JSON(http.StatusCreated, response)
}

// GET / - API Documentation
func getAPIDocumentation(c *gin.Context) {
	docs := gin.H{
		"name": "Bookstore API",
		"version": "1.0.0",
		"endpoints": gin.H{
			"books": []string{
				"GET /books - List all books (with pagination)",
				"GET /books/:id - Get book by ID",
				"POST /books - Create new book",
				"PUT /books/:id - Update book",
				"DELETE /books/:id - Delete book",
				"GET /books/search?q=query - Search books",
				"GET /books/filter - Filter books",
				"GET /books/top/expensive - Most expensive books",
				"GET /books/top/stocked - Most stocked books",
				"GET /books/top/recent - Recently added books",
				"POST /books/:id/restock - Restock book",
				"POST /books/:id/sell - Sell book",
				"POST /books/bulk - Create multiple books",
			},
			"authors": []string{
				"GET /authors - List all authors",
				"GET /authors/:id - Get author by ID",
				"POST /authors - Create new author",
				"PUT /authors/:id - Update author",
				"DELETE /authors/:id - Delete author",
				"GET /authors/:id/books - Get author's books",
			},
			"statistics": []string{
				"GET /stats - Get bookstore statistics",
			},
		},
		"query_parameters": gin.H{
			"pagination": "?page=1&limit=20",
			"search": "?q=golang",
			"filter": "?min_price=20&max_price=50&year=2023",
			"sort": "?sort=price_asc|price_desc|title|year_desc",
		},
	}
	
	c.JSON(http.StatusOK, docs)
}

func main() {
	// ... existing code ...
	
	// Statistics
	router.GET("/stats", getStatistics)
	
	// Top books
	router.GET("/books/top/expensive", getTopExpensive)
	router.GET("/books/top/stocked", getTopStocked)
	router.GET("/books/top/recent", getRecentBooks)
	
	// Inventory management
	router.POST("/books/:id/restock", restockBook)
	router.POST("/books/:id/sell", sellBook)
	
	// Bulk operations
	router.POST("/books/bulk", createBulkBooks)
	
	// Documentation
	router.GET("/", getAPIDocumentation)
	
	fmt.Println("🚀 Complete Bookstore API started on :8080")
	fmt.Println("📚 Visit http://localhost:8080/ for API documentation")
	router.Run(":8080")
}
Testing with curl:

# Get statistics
curl http://localhost:8080/stats

# Get top expensive books
curl "http://localhost:8080/books/top/expensive?limit=3"

# Restock book
curl -X POST http://localhost:8080/books/1/restock \
  -H "Content-Type: application/json" \
  -d '{"quantity": 10}'

# Sell book
curl -X POST http://localhost:8080/books/1/sell \
  -H "Content-Type: application/json" \
  -d '{"quantity": 2}'

# Bulk create books
curl -X POST http://localhost:8080/books/bulk \
  -H "Content-Type: application/json" \
  -d '{
    "books": [
      {
        "title": "Book 1",
        "author_id": 1,
        "isbn": "1234567890",
        "price": 29.99,
        "stock": 10,
        "published_year": 2023
      },
      {
        "title": "Book 2",
        "author_id": 2,
        "isbn": "0987654321",
        "price": 39.99,
        "stock": 5,
        "published_year": 2023
      }
    ]
  }'

# Get API documentation
curl http://localhost:8080/
Expected Output (Statistics):

{
  "total_books": 50,
  "total_authors": 15,
  "total_value": 12499.50,
  "low_stock": 8,
  "out_of_stock": 2,
  "most_expensive": {
    "id": 12,
    "title": "Design Patterns",
    "author_name": "Gang of Four",
    "price": 54.99,
    ...
  },
  "cheapest": {
    "id": 5,
    "title": "Learning Go",
    "price": 19.99,
    ...
  },
  "most_stocked": {
    "id": 3,
    "title": "Clean Code",
    "stock": 45,
    ...
  },
  "books_by_year": {
    "2021": 12,
    "2022": 18,
    "2023": 20
  },
  "average_price": 41.23
}
Grading Criteria (25 points):

✅ Statistics endpoint works correctly (6 points)
✅ Top books endpoints work (4 points)
✅ Restock operation works (3 points)
✅ Sell operation with stock validation (4 points)
✅ Bulk create works with error handling (4 points)
✅ API documentation endpoint (2 points)
✅ Code quality and organization (2 points)
Submission Requirements (100 points)
Tasks (85 points)
☐ Task 1: Basic Book CRUD Operations (15 points)
☐ Task 2: Advanced Query Operations (20 points)
☐ Task 3: Author Management with Relationships (20 points)
☐ Task 4: Pagination and Advanced Validation (20 points)
☐ Task 5: Complete Bookstore API with Statistics (25 points) - REQUIRED
Code Quality (15 points)
☐ Code compiles and runs (5 points)
☐ Proper error handling (4 points)
☐ Clean, readable code with comments (3 points)
☐ Proper HTTP status codes (3 points)
Bonus (+15 points)
☐ Implement middleware for request logging (+3 points)
☐ Add API rate limiting (+4 points)
☐ Implement book categories/genres with many-to-many relationship (+5 points)
☐ Add comprehensive unit tests (+3 points)
Testing Checklist
Before submitting, verify:

✓ All CRUD operations work correctly
✓ Validation prevents invalid data
✓ Database relationships work properly
✓ Pagination returns correct data
✓ Search and filter work accurately
✓ Statistics calculations are correct
✓ Inventory operations handle edge cases
✓ Error messages are user-friendly
✓ API returns proper HTTP status codes
✓ No SQL injection vulnerabilities
Connection to Final Project (MangaHub)
This lab directly prepares you for the MangaHub project by teaching transferable patterns:

What You Practiced (Books):
Task 1: Book CRUD → Apply to: Manga CRUD
Task 2: Book search/filter → Apply to: Manga search by genre/tags
Task 3: Author relationships → Apply to: Manga author/artist relationships
Task 4: Pagination → Apply to: Manga listing pagination
Task 5: Statistics → Apply to: Reading statistics, popular manga
Direct Skill Transfer:
Lab Pattern (Books)	Project Application (Manga)
Book CRUD	Manga CRUD
Author management	Manga author/artist management
Search & filter	Manga search by genre/tags
Pagination	Manga listing with pagination
Statistics	Reading stats, trending manga
Inventory (stock)	Reading progress tracking
Price validation	Rating validation (1-10)
ISBN validation	Manga ID validation
Code Patterns You Can Reuse:
// Lab Pattern (Books)
type Book struct {
    ID          int     `json:"id"`
    Title       string  `json:"title"`
    AuthorID    int     `json:"author_id"`
    Price       float64 `json:"price"`
}

// Project Pattern (Manga) - Same structure!
type Manga struct {
    ID          int     `json:"id"`
    Title       string  `json:"title"`
    ArtistID    int     `json:"artist_id"`
    Rating      float64 `json:"rating"`
}

// Lab Pattern (Relationships)
GET /authors/:id/books

// Project Pattern (Same!)
GET /artists/:id/manga
What Changes for MangaHub:
Entity Names: Book → Manga, Author → Artist
Fields: Price → Rating, Stock → Chapters, ISBN → MangaID
Additional Features: Reading status, chapter tracking, genres/tags
Everything Else: Same REST patterns, same database operations!
Next Steps for Your Project:
✅ Complete all lab tasks with books
🔄 Copy your API structure
🔄 Replace Book structs with Manga structs
🔄 Replace Author with Artist
➕ Add manga-specific features (chapters, reading status)
➕ Integrate with TCP/UDP protocols
➕ Add WebSocket for real-time updates
You now have a complete REST API foundation for MangaHub!

Getting Help
During Lab:

🤖 Ask AI: "How do I implement pagination in Go?" or "Gin validation examples"
👥 Ask classmates
👨‍🏫 Ask instructor
📚 Check the Sample Guide (Lab_06_Sample_Guide.md)
Useful Prompts for AI:

"Gin framework CRUD example in Go"
"How to implement pagination in REST API"
"SQLite foreign key relationship in Go"
"Input validation with Gin binding"
"SQL JOIN query example"
"How to handle insufficient stock in REST API"
Resources:

Gin Documentation: https://gin-gonic.com/docs/
SQLite Documentation: https://www.sqlite.org/docs.html
Go database/sql: https://pkg.go.dev/database/sql
Validator: https://pkg.go.dev/github.com/go-playground/validator/v10
Common SQL Queries Reference
-- Count with condition
SELECT COUNT(*) FROM books WHERE stock < 10;

-- Sum calculation
SELECT SUM(price * stock) FROM books;

-- Average
SELECT AVG(price) FROM books;

-- Group by
SELECT published_year, COUNT(*) 
FROM books 
GROUP BY published_year;

-- Join query
SELECT b.*, a.name as author_name
FROM books b
LEFT JOIN authors a ON b.author_id = a.id;

-- Pagination
SELECT * FROM books 
LIMIT 20 OFFSET 0;  -- Page 1
LIMIT 20 OFFSET 20; -- Page 2

-- Multiple conditions
SELECT * FROM books 
WHERE price > 20 
  AND price < 50 
  AND stock > 0;
End of Lab 06 Tasks