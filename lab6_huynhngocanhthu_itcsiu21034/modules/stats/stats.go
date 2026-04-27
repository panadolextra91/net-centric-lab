package stats

import (
	"database/sql"
	"fmt"
	"net/http"

	"bookstore-api/pkg/database"
	"bookstore-api/pkg/models"
	"bookstore-api/pkg/utils"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	router.GET("/stats", getStatistics)
	router.GET("/books/top/expensive", getTopExpensive)
	router.GET("/books/top/stocked", getTopStocked)
	router.GET("/books/top/recent", getRecentBooks)
	router.POST("/books/:id/restock", restockBook)
	router.POST("/books/:id/sell", sellBook)
}

func getStatistics(c *gin.Context) {
	var stats models.Statistics
	stats.BooksByYear = make(map[string]int)

	database.DB.QueryRow("SELECT COUNT(*) FROM books").Scan(&stats.TotalBooks)
	database.DB.QueryRow("SELECT COUNT(*) FROM authors").Scan(&stats.TotalAuthors)
	database.DB.QueryRow("SELECT IFNULL(SUM(price * stock), 0) FROM books").Scan(&stats.TotalValue)
	database.DB.QueryRow("SELECT COUNT(*) FROM books WHERE stock < 10 AND stock > 0").Scan(&stats.LowStock)
	database.DB.QueryRow("SELECT COUNT(*) FROM books WHERE stock = 0").Scan(&stats.OutOfStock)

	var exp models.BookWithAuthor
	errExp := database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name, b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.price DESC LIMIT 1`).
		Scan(&exp.ID, &exp.Title, &exp.AuthorID, &exp.AuthorName, &exp.ISBN, &exp.Price, &exp.Stock, &exp.PublishedYear, &exp.Description)
	if errExp == nil {
		stats.MostExpensive = &exp
	}

	var cheap models.BookWithAuthor
	errCheap := database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name, b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.price ASC LIMIT 1`).
		Scan(&cheap.ID, &cheap.Title, &cheap.AuthorID, &cheap.AuthorName, &cheap.ISBN, &cheap.Price, &cheap.Stock, &cheap.PublishedYear, &cheap.Description)
	if errCheap == nil {
		stats.Cheapest = &cheap
	}

	var stocked models.BookWithAuthor
	errStocked := database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name, b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.stock DESC LIMIT 1`).
		Scan(&stocked.ID, &stocked.Title, &stocked.AuthorID, &stocked.AuthorName, &stocked.ISBN, &stocked.Price, &stocked.Stock, &stocked.PublishedYear, &stocked.Description)
	if errStocked == nil {
		stats.MostStocked = &stocked
	}

	database.DB.QueryRow("SELECT IFNULL(AVG(price), 0) FROM books").Scan(&stats.AveragePrice)

	rows, err := database.DB.Query("SELECT published_year, COUNT(*) FROM books GROUP BY published_year")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var year int
			var count int
			if err := rows.Scan(&year, &count); err == nil {
				stats.BooksByYear[fmt.Sprintf("%d", year)] = count
			}
		}
	}

	c.JSON(http.StatusOK, stats)
}

func getTopExpensive(c *gin.Context) {
	limit := utils.ParseIntQuery(c, "limit", 5)

	query := `
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.price DESC
		LIMIT ?`

	getTopBooks(c, query, limit)
}

func getTopStocked(c *gin.Context) {
	limit := utils.ParseIntQuery(c, "limit", 5)
	query := `
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.stock DESC
		LIMIT ?`

	getTopBooks(c, query, limit)
}

func getRecentBooks(c *gin.Context) {
	limit := utils.ParseIntQuery(c, "limit", 10)
	query := `
		SELECT b.id, b.title, b.author_id, a.name as author_name,
		       b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b
		LEFT JOIN authors a ON b.author_id = a.id
		ORDER BY b.created_at DESC
		LIMIT ?`

	getTopBooks(c, query, limit)
}

func getTopBooks(c *gin.Context, query string, limit int) {
	rows, err := database.DB.Query(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch top books"})
		return
	}
	defer rows.Close()

	var books []models.BookWithAuthor
	for rows.Next() {
		var b models.BookWithAuthor
		if err := rows.Scan(&b.ID, &b.Title, &b.AuthorID, &b.AuthorName, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description); err == nil {
			books = append(books, b)
		}
	}
	c.JSON(http.StatusOK, gin.H{"books": books, "count": len(books)})
}

func restockBook(c *gin.Context) {
	id := c.Param("id")

	var req models.RestockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request", "details": err.Error()})
		return
	}

	result, err := database.DB.Exec("UPDATE books SET stock = stock + ? WHERE id = ?", req.Quantity, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to restock"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	var book models.BookWithAuthor
	database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name, b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b LEFT JOIN authors a ON b.author_id = a.id
		WHERE b.id = ?`, id).
		Scan(&book.ID, &book.Title, &book.AuthorID, &book.AuthorName, &book.ISBN, &book.Price, &book.Stock, &book.PublishedYear, &book.Description)

	c.JSON(http.StatusOK, gin.H{
		"message": "Book restocked successfully",
		"book":    book,
	})
}

func sellBook(c *gin.Context) {
	id := c.Param("id")

	var req models.SellRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var currentStock int
	err := database.DB.QueryRow("SELECT stock FROM books WHERE id = ?", id).Scan(&currentStock)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	if currentStock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":     "Insufficient stock",
			"available": currentStock,
			"requested": req.Quantity,
		})
		return
	}

	_, err = database.DB.Exec("UPDATE books SET stock = stock - ? WHERE id = ?", req.Quantity, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to sell book"})
		return
	}

	var book models.BookWithAuthor
	database.DB.QueryRow(`
		SELECT b.id, b.title, b.author_id, a.name as author_name, b.isbn, b.price, b.stock, b.published_year, b.description
		FROM books b LEFT JOIN authors a ON b.author_id = a.id
		WHERE b.id = ?`, id).
		Scan(&book.ID, &book.Title, &book.AuthorID, &book.AuthorName, &book.ISBN, &book.Price, &book.Stock, &book.PublishedYear, &book.Description)

	c.JSON(http.StatusOK, gin.H{
		"message": "Book sold successfully",
		"book":    book,
	})
}
