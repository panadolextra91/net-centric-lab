package authors

import (
	"database/sql"
	"net/http"

	"bookstore-api/pkg/database"
	"bookstore-api/pkg/models"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	group := router.Group("/authors")
	{
		group.GET("", getAuthors)
		group.GET("/:id", getAuthor)
		group.POST("", createAuthor)
		group.PUT("/:id", updateAuthor)
		group.DELETE("/:id", deleteAuthor)
		group.GET("/:id/books", getAuthorBooks)
	}
}

func getAuthors(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name, bio, birth_year, country, created_at FROM authors")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch authors"})
		return
	}
	defer rows.Close()

	var authors []models.Author
	for rows.Next() {
		var a models.Author
		if err := rows.Scan(&a.ID, &a.Name, &a.Bio, &a.BirthYear, &a.Country, &a.CreatedAt); err == nil {
			authors = append(authors, a)
		}
	}

	c.JSON(http.StatusOK, authors)
}

func getAuthor(c *gin.Context) {
	id := c.Param("id")

	var a models.Author
	err := database.DB.QueryRow("SELECT id, name, bio, birth_year, country, created_at FROM authors WHERE id = ?", id).
		Scan(&a.ID, &a.Name, &a.Bio, &a.BirthYear, &a.Country, &a.CreatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, a)
}

func createAuthor(c *gin.Context) {
	var a models.Author
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	result, err := database.DB.Exec(
		"INSERT INTO authors (name, bio, birth_year, country) VALUES (?, ?, ?, ?)",
		a.Name, a.Bio, a.BirthYear, a.Country,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create author. Name might already exist."})
		return
	}

	id, _ := result.LastInsertId()
	a.ID = int(id)

	c.JSON(http.StatusCreated, a)
}

func updateAuthor(c *gin.Context) {
	id := c.Param("id")

	var a models.Author
	if err := c.ShouldBindJSON(&a); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	result, err := database.DB.Exec(
		"UPDATE authors SET name=?, bio=?, birth_year=?, country=? WHERE id=?",
		a.Name, a.Bio, a.BirthYear, a.Country, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update author"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Author updated successfully"})
}

func deleteAuthor(c *gin.Context) {
	id := c.Param("id")

	var bookCount int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM books WHERE author_id = ?", id).Scan(&bookCount)

	if bookCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":      "Cannot delete author with existing books",
			"book_count": bookCount,
		})
		return
	}

	result, err := database.DB.Exec("DELETE FROM authors WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete author"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Author deleted successfully"})
}

func getAuthorBooks(c *gin.Context) {
	authorID := c.Param("id")

	var author models.Author
	err := database.DB.QueryRow("SELECT id, name, bio, birth_year, country FROM authors WHERE id = ?", authorID).
		Scan(&author.ID, &author.Name, &author.Bio, &author.BirthYear, &author.Country)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Author not found"})
		return
	}

	rows, err := database.DB.Query("SELECT id, title, isbn, price, stock, published_year, description FROM books WHERE author_id = ?", authorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch books"})
		return
	}
	defer rows.Close()

	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.ISBN, &b.Price, &b.Stock, &b.PublishedYear, &b.Description); err == nil {
			b.AuthorID = author.ID
			books = append(books, b)
		}
	}

	response := models.AuthorWithBooks{
		Author: author,
		Books:  books,
		Count:  len(books),
	}

	c.JSON(http.StatusOK, response)
}
