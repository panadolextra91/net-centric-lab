package main

import (
	"fmt"
	"log"
	"net/http"

	"bookstore-api/pkg/database"
	"bookstore-api/pkg/middleware"

	"bookstore-api/modules/authors"
	"bookstore-api/modules/books"
	"bookstore-api/modules/categories"
	"bookstore-api/modules/stats"

	"github.com/gin-gonic/gin"
)

func setupRouter() *gin.Engine {
	// Create router without default middleware
	router := gin.New()

	// Use generic Recovery middleware and our custom Logger/RateLimiter
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	router.Use(middleware.RateLimiter())

	// Register sub-modules
	authors.RegisterRoutes(router)
	books.RegisterRoutes(router)
	categories.RegisterRoutes(router)
	stats.RegisterRoutes(router)

	// -- Documentation Route --
	router.GET("/", func(c *gin.Context) {
		docs := gin.H{
			"name":    "Bookstore API (Modular Monolith)",
			"version": "2.0.0",
			"endpoints": gin.H{
				"books": []string{
					"GET /books - List all books (with pagination: ?page=1&limit=20&sort=price_desc)",
					"GET /books/:id - Get book by ID",
					"POST /books - Create new book",
					"PUT /books/:id - Update book",
					"DELETE /books/:id - Delete book",
					"GET /books/search?q=query - Search books",
					"GET /books/filter - Filter books (?min_price=10&year=2023)",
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
				"categories": []string{
					"GET /categories - List all categories",
					"POST /categories - Create a new category",
					"GET /books/:id/categories - List categories for a book",
					"POST /books/:id/categories - Add a category to a book",
				},
				"statistics_inventory": []string{
					"GET /stats - Get bookstore statistics",
					"GET /books/top/expensive - Most expensive books",
					"GET /books/top/stocked - Most stocked books",
					"GET /books/top/recent - Recently added books",
					"POST /books/:id/restock - Restock book",
					"POST /books/:id/sell - Sell book",
				},
			},
		}
		c.JSON(http.StatusOK, docs)
	})

	return router
}

func main() {
	fmt.Println("🚀 Initializing Application...")

	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.DB.Close()

	router := setupRouter()

	fmt.Println("🚀 Complete Bookstore API restarted on :8080 (Modular Monolith Architecture)")
	fmt.Println("📚 Visit http://localhost:8080/ for API documentation")
	router.Run(":8080")
}
