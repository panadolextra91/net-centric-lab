Caching Lab - Tasks
Duration: 2.5 hours | Points: 100 (+ 10 bonus)

Lab Overview
Objective: Learn to add caching to an existing REST API using both in-process memory cache and Redis (via Upstash), and practice correct cache invalidation.

What You'll Build: A Recipe API that starts as a plain Gin + SQLite API, then progressively adds caching — first with an in-process MemoryCache, then with Redis hosted on Upstash.

What You'll Practice:

✅ Cache-aside pattern (check cache → miss → DB → store)
✅ In-process caching with sync.RWMutex
✅ Redis operations with go-redis
✅ Connecting to a free cloud Redis instance (Upstash)
✅ Cache invalidation on write operations
Before You Start: Make sure you have read through the Caching Lab Sample Code Guide — it contains all the patterns you need for these tasks.

Setup (10 minutes)
Step 1 — Create the project
mkdir recipe-api
cd recipe-api
go mod init recipe-api
Step 2 — Install dependencies
go get github.com/gin-gonic/gin
go get github.com/mattn/go-sqlite3
go get github.com/redis/go-redis/v9
go get github.com/joho/godotenv
Step 3 — Create your .env file
REDIS_URL=rediss://default:YOURPASSWORD@your-host.upstash.io:6379
You will fill in the real URL in Task 3 after setting up Upstash. Leave it empty for now.

Step 4 — Copy the starter code below into main.go
Starter Code
This is your starting point — a working Recipe CRUD API without any caching. Read through it carefully before starting the tasks.

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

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

	row := db.QueryRow("SELECT id, name, category, prep_time, serves FROM recipes WHERE id = ?", id)
	var r Recipe
	err := row.Scan(&r.ID, &r.Name, &r.Category, &r.PrepTime, &r.Serves)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "recipe not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	c.JSON(http.StatusOK, r)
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
	c.JSON(http.StatusCreated, gin.H{"id": newID, "message": "recipe created"})
}

// PUT /recipes/:id
func updateRecipe(c *gin.Context) {
	id := c.Param("id")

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

	c.JSON(http.StatusOK, gin.H{"message": "recipe updated"})
}

// DELETE /recipes/:id
func deleteRecipe(c *gin.Context) {
	id := c.Param("id")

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

	c.JSON(http.StatusOK, gin.H{"message": "recipe deleted"})
}

func main() {
	initDB()

	r := gin.Default()
	r.GET("/recipes/:id",    getRecipe)
	r.POST("/recipes",       createRecipe)
	r.PUT("/recipes/:id",    updateRecipe)
	r.DELETE("/recipes/:id", deleteRecipe)

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
Verify the starter code works before doing any tasks:

go run main.go
# Should return a recipe
curl http://localhost:8080/recipes/1

# Should return 404
curl http://localhost:8080/recipes/999
✍️ Task 1: Connect to Upstash Redis (15 points)
🎯 What You'll Practice
Setting up a cloud Redis instance and verifying the connection from your Go application.

Instructions
Step 1 — Create a free Upstash account:
Go to https://upstash.com and sign up (GitHub login works).

Step 2 — Create a Redis database:

Click "Create Database"
Name it recipe-api
Choose region ap-southeast-1 (Singapore)
Click "Create"
Step 3 — Copy your connection URL:
In the "Details" tab, copy the UPSTASH_REDIS_REST_URL value. It looks like:

rediss://default:YOURPASSWORD@certain-name-12345.upstash.io:6379
Step 4 — Update your .env file:

REDIS_URL=rediss://default:YOURPASSWORD@certain-name-12345.upstash.io:6379
Step 5 — Add a /ping endpoint to main.go that verifies the Redis connection:

// TODO: Add this handler to main.go

func pingRedis(c *gin.Context) {
	// TODO: Load REDIS_URL from environment
	// TODO: Create a go-redis client using redis.ParseURL
	// TODO: Call rdb.Ping(ctx)
	// TODO: If successful, return {"status": "ok", "message": "Redis connected"}
	// TODO: If failed, return 500 with the error message
}
Hint — connecting to Redis:

import (
    "context"
    "os"
    "github.com/joho/godotenv"
    "github.com/redis/go-redis/v9"
)

var ctx = context.Background()

godotenv.Load()
opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
rdb := redis.NewClient(opt)
pong, err := rdb.Ping(ctx).Result()
Register the route in main():

r.GET("/ping", pingRedis)
Test:

curl http://localhost:8080/ping
Expected output:

{"message": "Redis connected", "status": "ok"}
Grading Criteria (15 points):

✅ Upstash database created and URL added to .env (3 points)
✅ go-redis client connects without error (5 points)
✅ /ping endpoint returns correct JSON on success (5 points)
✅ /ping returns 500 with error message on failure (2 points)
✍️ Task 2: In-Process Cache (25 points)
🎯 What You'll Practice
Implementing the cache-aside pattern using an in-process memory cache, and observing the speed difference through logs.

Instructions
Step 1 — Create the cache/ package directory:

mkdir cache
Step 2 — Create cache/memory.go:

Implement a MemoryCache struct with Get, Set, and Delete methods. Use sync.RWMutex for thread safety and time.Time for TTL tracking.

package cache

import (
	"sync"
	"time"
)

type entry struct {
	value     interface{}
	expiresAt time.Time
}

type MemoryCache struct {
	// TODO: add mu sync.RWMutex field
	// TODO: add items map[string]entry field
}

// NewMemoryCache creates an empty MemoryCache
func NewMemoryCache() *MemoryCache {
	// TODO: initialize and return
}

// Set stores a value with a TTL
func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	// TODO: lock for writing
	// TODO: store entry with expiresAt = time.Now().Add(ttl)
}

// Get retrieves a value. Returns (value, true) on hit, (nil, false) on miss or expiry.
func (c *MemoryCache) Get(key string) (interface{}, bool) {
	// TODO: lock for reading
	// TODO: return (nil, false) if key not found
	// TODO: return (nil, false) if entry has expired
	// TODO: return (value, true) on valid hit
}

// Delete removes a cache entry
func (c *MemoryCache) Delete(key string) {
	// TODO: lock for writing
	// TODO: delete the key from the map
}
Step 3 — Apply MemoryCache to the getRecipe handler:

Add a memCache global variable and update getRecipe to follow the cache-aside pattern:

var memCache *cache.MemoryCache

func getRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id

	// TODO: Check memCache first
	// TODO: If hit, log "source: CACHE" and return
	// TODO: If miss, query the database (existing DB code goes here)
	// TODO: Store result in cache with 2-minute TTL
	// TODO: Log "source: DATABASE" and return
}
Log format to use: log.Printf("GET /recipes/%s — source: CACHE — took: %v", id, elapsed)

Step 4 — Initialize memCache in main():

memCache = cache.NewMemoryCache()
Test:

# Run these three times and watch the server logs
curl http://localhost:8080/recipes/1
curl http://localhost:8080/recipes/1
curl http://localhost:8080/recipes/1
Expected logs:

GET /recipes/1 — source: DATABASE — took: Xms   ← first call
GET /recipes/1 — source: CACHE   — took: Xµs    ← second call (much faster)
GET /recipes/1 — source: CACHE   — took: Xµs    ← third call
Grading Criteria (25 points):

✅ MemoryCache struct with correct fields (3 points)
✅ Set stores with correct TTL (5 points)
✅ Get returns false on miss and on expired entries (7 points)
✅ getRecipe follows cache-aside pattern correctly (7 points)
✅ Logs show CACHE vs DATABASE source correctly (3 points)
✍️ Task 3: Migrate to Redis (25 points)
🎯 What You'll Practice
Replacing the in-process cache with Redis. The cache-aside logic in your handler should stay the same — only the backend changes.

Instructions
Step 1 — Create cache/redis.go:

Implement a RedisCache struct with Get, Set, and Delete methods. The Get method must deserialize JSON into a destination struct. The Set method must serialize the value to JSON before storing.

package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type RedisCache struct {
	// TODO: add client *redis.Client field
}

// NewRedisCache creates a RedisCache from a go-redis client
func NewRedisCache(client *redis.Client) *RedisCache {
	// TODO: initialize and return
}

// Set serializes value to JSON and stores it with a TTL
func (c *RedisCache) Set(key string, value interface{}, ttl time.Duration) error {
	// TODO: json.Marshal value
	// TODO: c.client.Set(ctx, key, jsonString, ttl)
}

// Get retrieves a value and deserializes it into dest.
// Returns true on hit, false on miss or error.
func (c *RedisCache) Get(key string, dest interface{}) bool {
	// TODO: c.client.Get(ctx, key).Result()
	// TODO: return false if err == redis.Nil (miss)
	// TODO: return false if any other error
	// TODO: json.Unmarshal result into dest
	// TODO: return true on success
}

// Delete removes a key
func (c *RedisCache) Delete(key string) error {
	// TODO: c.client.Del(ctx, key)
}
Step 2 — Update main.go to initialize Redis and create a RedisCache:

var redisCache *cache.RedisCache

func initRedis() *redis.Client {
	// TODO: redis.ParseURL(os.Getenv("REDIS_URL"))
	// TODO: redis.NewClient(opt)
	// TODO: return client
}
In main():

godotenv.Load()
initDB()

rdb := initRedis()
redisCache = cache.NewRedisCache(rdb)
Step 3 — Update getRecipe to use redisCache instead of memCache:

The handler change should be minimal — just swap the cache calls:

func getRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id
	start := time.Now()

	// TODO: Replace memCache.Get with redisCache.Get
	var recipe Recipe
	if redisCache.Get(cacheKey, &recipe) {
		// cache hit
	}

	// ... rest of the handler stays the same ...
}
Test:

curl http://localhost:8080/recipes/1
curl http://localhost:8080/recipes/1
curl http://localhost:8080/recipes/1
Expected logs:

GET /recipes/1 — source: DATABASE — took: Xms
GET /recipes/1 — source: REDIS   — took: Xms   ← still fast, but a network round-trip
GET /recipes/1 — source: REDIS   — took: Xms
Verify the data is actually in Upstash:
Log in to https://upstash.com, open your database, and click "Data Browser". You should see a key named recipe:1.

Grading Criteria (25 points):

✅ RedisCache struct with correct Set (serialize + store) (7 points)
✅ RedisCache.Get deserializes correctly and returns false on redis.Nil (8 points)
✅ initRedis() connects using REDIS_URL from .env (4 points)
✅ getRecipe uses Redis cache with correct cache-aside flow (4 points)
✅ Key visible in Upstash Data Browser (2 points)
✍️ Task 4: Cache Invalidation (25 points)
🎯 What You'll Practice
Keeping the cache consistent with the database by deleting cache entries whenever data is modified.

Instructions
Update the updateRecipe and deleteRecipe handlers to invalidate the cache after each successful write.

Step 1 — Update updateRecipe:

func updateRecipe(c *gin.Context) {
	id := c.Param("id")

	// ... existing input binding and DB update code ...

	// TODO: After successful DB update, delete the cache entry
	// Key format: "recipe:" + id
	// TODO: Log the invalidation: log.Printf("Cache invalidated: recipe:%s", id)

	c.JSON(http.StatusOK, gin.H{"message": "recipe updated"})
}
Step 2 — Update deleteRecipe:

func deleteRecipe(c *gin.Context) {
	id := c.Param("id")

	// ... existing DB delete code ...

	// TODO: After successful DB delete, delete the cache entry
	// TODO: Log the invalidation

	c.JSON(http.StatusOK, gin.H{"message": "recipe deleted"})
}
Test — follow this exact sequence:

# 1. Get recipe 1 — populates Redis cache
curl http://localhost:8080/recipes/1

# 2. Get again — should be served from REDIS
curl http://localhost:8080/recipes/1

# 3. Update recipe 1 — should trigger cache invalidation
curl -X PUT http://localhost:8080/recipes/1 \
  -H "Content-Type: application/json" \
  -d '{"name":"Spaghetti Carbonara (Classic)","category":"Pasta","prep_time":25,"serves":2}'

# 4. Get again — should be DATABASE (cache was deleted)
curl http://localhost:8080/recipes/1

# 5. Get again — should be REDIS (re-cached)
curl http://localhost:8080/recipes/1
Expected logs:

GET /recipes/1 — source: DATABASE — took: Xms   ← step 1
GET /recipes/1 — source: REDIS   — took: Xms    ← step 2
Cache invalidated: recipe:1                      ← step 3
GET /recipes/1 — source: DATABASE — took: Xms   ← step 4 (miss after invalidation)
GET /recipes/1 — source: REDIS   — took: Xms    ← step 5 (re-cached)
Test deletion:

# 1. Get recipe 2 — populate cache
curl http://localhost:8080/recipes/2

# 2. Delete recipe 2
curl -X DELETE http://localhost:8080/recipes/2

# 3. Get recipe 2 — should return 404 (not the cached version)
curl http://localhost:8080/recipes/2
Expected response for step 3:

{"error": "recipe not found"}
Grading Criteria (25 points):

✅ updateRecipe deletes cache entry after DB update (10 points)
✅ deleteRecipe deletes cache entry after DB delete (10 points)
✅ Cache invalidation log appears in correct order (3 points)
✅ After delete, GET /recipes/:id returns 404, not stale cached data (2 points)
★ Task 5 (Bonus): Search Caching (10 points)
🎯 What You'll Practice
Caching list/search results with query-parameter-based cache keys, and invalidating search caches on data changes.

Instructions
Step 1 — Add a GET /recipes endpoint that supports filtering by category:

// GET /recipes?category=Pasta
func listRecipes(c *gin.Context) {
	category := c.Query("category") // empty string if not provided

	var rows *sql.Rows
	var err error

	if category != "" {
		rows, err = db.Query(
			"SELECT id, name, category, prep_time, serves FROM recipes WHERE category = ?",
			category,
		)
	} else {
		rows, err = db.Query(
			"SELECT id, name, category, prep_time, serves FROM recipes",
		)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	defer rows.Close()

	var recipes []Recipe
	for rows.Next() {
		var r Recipe
		rows.Scan(&r.ID, &r.Name, &r.Category, &r.PrepTime, &r.Serves)
		recipes = append(recipes, r)
	}

	c.JSON(http.StatusOK, gin.H{"recipes": recipes, "count": len(recipes)})
}
Register the route:

r.GET("/recipes", listRecipes)
Step 2 — Add caching to listRecipes:

Build a cache key that includes the category filter:

// TODO: Build a cache key
// If category is empty:  cacheKey = "recipes:all"
// If category is set:    cacheKey = "recipes:category=" + category

// TODO: Check redisCache first (cache a []Recipe slice)
// TODO: On miss, query DB, store in cache with 1-minute TTL
// TODO: Return cached or fresh result
Step 3 — Invalidate search cache on createRecipe:

When a new recipe is added, the list results are stale. Invalidate the search cache:

func createRecipe(c *gin.Context) {
	// ... existing create code ...

	// TODO: After successful insert, delete search cache entries
	redisCache.Delete("recipes:all")
	redisCache.Delete("recipes:category=" + input.Category)

	log.Println("Search cache invalidated after new recipe")
	c.JSON(http.StatusCreated, gin.H{"id": newID, "message": "recipe created"})
}
Test:

# 1. List all recipes — cache miss, source: DATABASE
curl http://localhost:8080/recipes

# 2. List all recipes — cache hit, source: REDIS
curl http://localhost:8080/recipes

# 3. Filter by category — separate cache entry
curl "http://localhost:8080/recipes?category=Pasta"

# 4. Create a new recipe — should invalidate list cache
curl -X POST http://localhost:8080/recipes \
  -H "Content-Type: application/json" \
  -d '{"name":"Lasagna","category":"Pasta","prep_time":60,"serves":6}'

# 5. List all recipes again — cache miss (was invalidated by step 4)
curl http://localhost:8080/recipes
Expected logs:

GET /recipes — source: DATABASE   ← step 1
GET /recipes — source: REDIS      ← step 2
GET /recipes?category=Pasta — source: DATABASE  ← step 3 (different key)
Search cache invalidated after new recipe        ← step 4
GET /recipes — source: DATABASE   ← step 5 (miss after invalidation)
Grading Criteria (10 bonus points):

✅ listRecipes builds correct cache key with category filter (3 points)
✅ List results are cached and served from Redis on repeat calls (4 points)
✅ createRecipe invalidates the relevant search cache entries (3 points)
Submission Checklist
Before submitting, verify each of the following:

Task 1 — Upstash setup:

☐ .env file contains a valid REDIS_URL
☐ GET /ping returns {"status": "ok", "message": "Redis connected"}
Task 2 — In-Process Cache:

☐ cache/memory.go compiles with no errors
☐ First GET /recipes/1 logs source: DATABASE
☐ Second GET /recipes/1 logs source: CACHE
Task 3 — Redis Cache:

☐ cache/redis.go compiles with no errors
☐ REDIS_URL is loaded from .env, not hardcoded
☐ Key recipe:1 is visible in Upstash Data Browser
Task 4 — Cache Invalidation:

☐ After PUT /recipes/1, next GET /recipes/1 logs source: DATABASE
☐ After DELETE /recipes/2, GET /recipes/2 returns 404
Task 5 Bonus:

☐ GET /recipes and GET /recipes?category=Pasta use different cache keys
☐ POST /recipes invalidates search cache
Getting Help
During the lab:

📖 Re-read the Caching Lab Sample Code Guide — Part 2 maps directly to Task 2, Part 3–4 map to Task 3, Part 5 maps to Task 4
🤖 Ask AI: "How do I use sync.RWMutex in Go?" or "How do I store a struct in Redis using go-redis?"
👥 Ask classmates
👨‍🏫 Ask the instructor
Useful AI prompts:

"Cache-aside pattern in Go with Redis"
"go-redis Set and Get with JSON serialization"
"sync.RWMutex example Go"
"How to check if Redis key exists in go-redis"
Resources:

go-redis documentation: https://redis.uptrace.dev/
Upstash console: https://console.upstash.com/
Go sync package: https://pkg.go.dev/sync
End of Caching Lab Tasks