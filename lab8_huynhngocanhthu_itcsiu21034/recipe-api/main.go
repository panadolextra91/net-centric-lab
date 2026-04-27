package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/mattn/go-sqlite3"
	"github.com/redis/go-redis/v9"

	"recipe-api/cache"
)

var ctx = context.Background()
var redisCache *cache.RedisCache

// Recipe represents a cooking recipe
type Recipe struct {
	ID       int    `json:"id"`
	Name     string `json:"name"     binding:"required"`
	Category string `json:"category" binding:"required"`
	PrepTime int    `json:"prep_time" binding:"required,gt=0"` // in minutes
	Serves   int    `json:"serves"   binding:"required,gt=0"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./recipes.db")
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS recipes (
		id        INTEGER PRIMARY KEY AUTOINCREMENT,
		name      TEXT    NOT NULL,
		category  TEXT    NOT NULL,
		prep_time INTEGER NOT NULL,
		serves    INTEGER NOT NULL
	)`)

	// Seed sample data
	var count int
	db.QueryRow("SELECT COUNT(*) FROM recipes").Scan(&count)
	if count == 0 {
		db.Exec(`INSERT INTO recipes (name, category, prep_time, serves) VALUES
			('Spaghetti Carbonara',  'Pasta',   20, 2),
			('Chicken Fried Rice',   'Rice',    15, 4),
			('Beef Tacos',           'Mexican', 25, 3),
			('Greek Salad',          'Salad',   10, 2),
			('Banana Pancakes',      'Breakfast', 15, 2)`)
		log.Println("Sample recipes inserted")
	}
}

// GET /recipes/:id
func getRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id
	start := time.Now()

	// Step 1: Check Redis cache first
	var r Recipe
	if redisCache.Get(cacheKey, &r) {
		elapsed := time.Since(start)
		log.Printf("GET /recipes/%s — source: REDIS — took: %v", id, elapsed)
		c.JSON(http.StatusOK, r)
		return
	}

	// Step 2: Cache miss — query database
	row := db.QueryRow("SELECT id, name, category, prep_time, serves FROM recipes WHERE id = ?", id)
	err := row.Scan(&r.ID, &r.Name, &r.Category, &r.PrepTime, &r.Serves)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipe not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	// Step 3: Store in Redis for 5 minutes
	redisCache.Set(cacheKey, r, 5*time.Minute)

	elapsed := time.Since(start)
	log.Printf("GET /recipes/%s — source: DATABASE — took: %v", id, elapsed)

	c.JSON(http.StatusOK, r)
}

// GET /recipes?category=Pasta
func listRecipes(c *gin.Context) {
	category := c.Query("category")
	cacheKey := "recipes:all"
	if category != "" {
		cacheKey = "recipes:category=" + category
	}

	start := time.Now()

	// Step 1: Check Redis cache
	var recipes []Recipe
	if redisCache.Get(cacheKey, &recipes) {
		elapsed := time.Since(start)
		log.Printf("GET /recipes — source: REDIS — took: %v", elapsed)
		c.JSON(http.StatusOK, gin.H{"recipes": recipes, "count": len(recipes)})
		return
	}

	// Step 2: Cache miss — query database
	var rows *sql.Rows
	var err error
	if category != "" {
		rows, err = db.Query("SELECT id, name, category, prep_time, serves FROM recipes WHERE category = ?", category)
	} else {
		rows, err = db.Query("SELECT id, name, category, prep_time, serves FROM recipes")
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	for rows.Next() {
		var r Recipe
		rows.Scan(&r.ID, &r.Name, &r.Category, &r.PrepTime, &r.Serves)
		recipes = append(recipes, r)
	}

	// Step 3: Store in Redis for 1 minute
	redisCache.Set(cacheKey, recipes, 1*time.Minute)

	elapsed := time.Since(start)
	log.Printf("GET /recipes — source: DATABASE — took: %v", elapsed)

	c.JSON(http.StatusOK, gin.H{"recipes": recipes, "count": len(recipes)})
}

// POST /recipes
func createRecipe(c *gin.Context) {
	var input Recipe
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"INSERT INTO recipes (name, category, prep_time, serves) VALUES (?, ?, ?, ?)",
		input.Name, input.Category, input.PrepTime, input.Serves,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create recipe"})
		return
	}

	newID, _ := result.LastInsertId()

	// After successful insert, delete search cache entries
	redisCache.Delete("recipes:all")
	redisCache.Delete("recipes:category=" + input.Category)
	log.Println("Search cache invalidated after new recipe")

	c.JSON(http.StatusCreated, gin.H{"id": newID, "message": "recipe created"})
}

// PUT /recipes/:id
func updateRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id

	var input Recipe
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"UPDATE recipes SET name = ?, category = ?, prep_time = ?, serves = ? WHERE id = ?",
		input.Name, input.Category, input.PrepTime, input.Serves, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update recipe"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipe not found"})
		return
	}

	// After successful DB update, delete the cache entry
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{"message": "recipe updated"})
}

// DELETE /recipes/:id
func deleteRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id

	result, err := db.Exec("DELETE FROM recipes WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete recipe"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipe not found"})
		return
	}

	// After successful DB delete, delete the cache entry
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{"message": "recipe deleted"})
}

func pingRedis(c *gin.Context) {
	godotenv.Load()
	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid REDIS_URL: " + err.Error()})
		return
	}
	rdb := redis.NewClient(opt)

	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Cannot connect to Redis: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "Redis connected: " + pong})
}

func initRedis() *redis.Client {
	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Fatal("Invalid REDIS_URL:", err)
	}
	return redis.NewClient(opt)
}

func main() {
	godotenv.Load()
	initDB()

	rdb := initRedis()
	redisCache = cache.NewRedisCache(rdb)

	r := gin.Default()
	r.GET("/recipes/:id",    getRecipe)
	r.GET("/recipes",        listRecipes)
	r.POST("/recipes",       createRecipe)
	r.PUT("/recipes/:id",    updateRecipe)
	r.DELETE("/recipes/:id", deleteRecipe)
	r.GET("/ping",           pingRedis)

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
