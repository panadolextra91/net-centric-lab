package books

import (
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"bookstore-api/pkg/database"
	"bookstore-api/pkg/models"
	"bookstore-api/pkg/utils"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	group := router.Group("/books")
	{
		group.GET("", getBooksPaginated)
		group.GET("/search", searchBooks)
		group.GET("/filter", filterBooks)
		group.GET("/:id", getBook)
		group.POST("", createBookEnhanced)
		group.PUT("/:id", updateBook)
		group.DELETE("/:id", deleteBook)
		group.POST("/bulk", createBulkBooks)
	}
}

func getBooksPaginated(c *gin.Context) {
	page := utils.ParseIntQuery(c, "page", 1)
	limit := utils.ParseIntQuery(c, "limit", 20)
	sortBy := c.DefaultQuery("sort", "id")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	validSorts := map[string]string{
		"price_asc":  "b.price ASC",
		"price_desc": "b.price DESC",
		"title":      "b.title ASC",
		"year_desc":  "b.published_year DESC",
		"id":         "b.id ASC",
	}

	orderBy, ok := validSorts[sortBy]
	if !ok {
		orderBy = "b.id ASC"
	}

	offset := (page - 1) * limit

	var total int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM books").Scan(&total)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count books"})
		return
	}

	query := fmt.Sprintf(`
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY %s
		LIMIT ? OFFSET ?`, orderBy)

	rows, err := database.DB.Query(query, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": strings.ReplaceAll(err.Error(), `"`, `'`)})
		return
	}
	defer rows.Close()

	var books = make([]models.BookWithAuthor, 0)
	for rows.Next() {
		var b models.BookWithAuthor
		if err := rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.AuthorName, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description); err == nil {
			books = append(books, b)
		}
	}

	totalPages := (total + limit - 1) / limit
	pagination := models.PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	c.JSON(http.StatusOK, models.PaginatedBooksResponse{
		Books:      books,
		Count:      len(books),
		Pagination: pagination,
	})
}

func getBook(c *gin.Context) {
	id := c.Param("id")

	var b models.BookWithAuthor
	err := database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		WHERE b.id = ?`, id).
		Scan(&b.ID, &b.Title, &b.AuthorID, &b.AuthorName, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, b)
}

func createBookEnhanced(c *gin.Context) {
	var book models.Book

	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	if err := utils.ValidateISBN(book.ISBN); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ISBN", "details": err.Error()})
		return
	}

	if err := utils.ValidatePublishedYear(book.PublishedYear); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid published year", "details": err.Error()})
		return
	}

	var authorExists bool
	err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM authors WHERE id = ?)", book.AuthorID).Scan(&authorExists)
	if err != nil || !authorExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Author not found"})
		return
	}

	result, err := database.DB.Exec(
		"INSERT INTO books (title, author_id, isbn, price, stock, published_year, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
		book.Title, book.AuthorID, book.ISBN, book.Price, book.Stock, book.PublishedYear, book.Description,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create book (possibly duplicate ISBN)"})
		return
	}

	id, _ := result.LastInsertId()
	book.ID = int(id)

	c.JSON(http.StatusCreated, book)
}

func updateBook(c *gin.Context) {
	id := c.Param("id")

	var book models.Book
	if err := c.ShouldBindJSON(&book); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed", "details": err.Error()})
		return
	}

	if err := utils.ValidateISBN(book.ISBN); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ISBN", "details": err.Error()})
		return
	}

	if err := utils.ValidatePublishedYear(book.PublishedYear); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid published year", "details": err.Error()})
		return
	}

	result, err := database.DB.Exec(
		"UPDATE books SET title=?, author_id=?, isbn=?, price=?, stock=?, published_year=?, description=? WHERE id=?",
		book.Title, book.AuthorID, book.ISBN, book.Price, book.Stock, book.PublishedYear, book.Description, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update book"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book updated successfully"})
}

func deleteBook(c *gin.Context) {
	id := c.Param("id")

	result, err := database.DB.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete book"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Book deleted successfully"})
}

func searchBooks(c *gin.Context) {
	query := c.Query("q")

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Search query required"})
		return
	}

	searchPattern := "%" + query + "%"
	rows, err := database.DB.Query(`
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		WHERE b.title LIKE ? OR a.name LIKE ?`,
		searchPattern, searchPattern,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Search failed"})
		return
	}
	defer rows.Close()

	var books = make([]models.BookWithAuthor, 0)
	for rows.Next() {
		var b models.BookWithAuthor
		if err := rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.AuthorName, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description); err == nil {
			books = append(books, b)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"books": books,
		"count": len(books),
		"query": query,
	})
}

func filterBooks(c *gin.Context) {
	minPrice := c.Query("min_price")
	maxPrice := c.Query("max_price")
	authorStr := c.Query("author")
	year := c.Query("year")

	query := `
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		WHERE 1=1`

	var args []interface{}

	if minPrice != "" {
		query += " AND b.price >= ?"
		args = append(args, minPrice)
	}
	if maxPrice != "" {
		query += " AND b.price <= ?"
		args = append(args, maxPrice)
	}
	if year != "" {
		query += " AND b.published_year = ?"
		args = append(args, year)
	}
	if authorStr != "" {
		query += " AND a.name LIKE ?"
		args = append(args, "%"+authorStr+"%")
	}

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Filter failed"})
		return
	}
	defer rows.Close()

	var books = make([]models.BookWithAuthor, 0)
	for rows.Next() {
		var b models.BookWithAuthor
		if err := rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.AuthorName, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description); err == nil {
			books = append(books, b)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"books":   books,
		"count":   len(books),
		"filters": c.Request.URL.Query(),
	})
}

func createBulkBooks(c *gin.Context) {
	var req models.BulkCreateRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	var response models.BulkCreateResponse
	response.CreatedBooks = make([]models.Book, 0)

	for _, book := range req.Books {
		if err := utils.ValidateISBN(book.ISBN); err != nil {
			response.Failed++
			response.Errors = append(response.Errors, fmt.Sprintf("Book '%s': %v", book.Title, err))
			continue
		}

		if err := utils.ValidatePublishedYear(book.PublishedYear); err != nil {
			response.Failed++
			response.Errors = append(response.Errors, fmt.Sprintf("Book '%s': %v", book.Title, err))
			continue
		}

		result, err := database.DB.Exec(
			"INSERT INTO books (title, author_id, isbn, price, stock, published_year, description) VALUES (?, ?, ?, ?, ?, ?, ?)",
			book.Title, book.AuthorID, book.ISBN, book.Price, book.Stock, book.PublishedYear, book.Description,
		)

		if err != nil {
			response.Failed++
			response.Errors = append(response.Errors, fmt.Sprintf("Book '%s': %v (might be duplicate ISBN)", book.Title, err))
			continue
		}

		id, _ := result.LastInsertId()
		book.ID = int(id)
		response.CreatedBooks = append(response.CreatedBooks, book)
		response.Success++
	}

	c.JSON(http.StatusCreated, response)
}
