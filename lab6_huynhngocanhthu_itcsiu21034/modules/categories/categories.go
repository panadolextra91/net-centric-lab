package categories

import (
	"database/sql"
	"net/http"

	"bookstore-api/pkg/database"
	"bookstore-api/pkg/models"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	router.GET("/categories", getCategories)
	router.POST("/categories", createCategory)
	router.GET("/books/:id/categories", getBookCategories)
	router.POST("/books/:id/categories", addBookCategory)
}

func getCategories(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, name FROM categories")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name); err == nil {
			categories = append(categories, cat)
		}
	}

	c.JSON(http.StatusOK, categories)
}

func createCategory(c *gin.Context) {
	var cat models.Category
	if err := c.ShouldBindJSON(&cat); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request parameters"})
		return
	}

	result, err := database.DB.Exec("INSERT INTO categories (name) VALUES (?)", cat.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create category (name might duplicate)"})
		return
	}

	id, _ := result.LastInsertId()
	cat.ID = int(id)

	c.JSON(http.StatusCreated, cat)
}

func getBookCategories(c *gin.Context) {
	bookID := c.Param("id")

	var title string
	err := database.DB.QueryRow("SELECT title FROM books WHERE id = ?", bookID).Scan(&title)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Book not found"})
		return
	}

	rows, err := database.DB.Query(`
		SELECT c.id, c.name FROM categories c
		INNER JOIN book_categories bc ON c.id = bc.category_id
		WHERE bc.book_id = ?`, bookID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch categories"})
		return
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name); err == nil {
			categories = append(categories, cat)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"book_id":    bookID,
		"book_title": title,
		"categories": categories,
	})
}

func addBookCategory(c *gin.Context) {
	bookID := c.Param("id")

	var req struct {
		CategoryID int `json:"category_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request. Must provide category_id."})
		return
	}

	var catExists bool
	err := database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM categories WHERE id = ?)", req.CategoryID).Scan(&catExists)
	if err != nil || !catExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found"})
		return
	}

	var bookExists bool
	err = database.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM books WHERE id = ?)", bookID).Scan(&bookExists)
	if err != nil || !bookExists {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Book not found"})
		return
	}

	_, err = database.DB.Exec("INSERT INTO book_categories (book_id, category_id) VALUES (?, ?)", bookID, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add category to book (might already be added)"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category added to book successfully"})
}
