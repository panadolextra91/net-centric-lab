Caching Lab - Sample Code Guide
Purpose: This guide contains detailed sample code with explanations to help you understand caching in Go before attempting the lab tasks.

How to Use This Guide:

Read through each part carefully
Run the sample code on your machine
Study the explanations to understand how it works
Test the APIs using the curl commands provided
Then attempt the corresponding tasks in the Caching Lab Tasks file
Prerequisites: You should be comfortable with REST API development using Gin (Lab 05). This lab builds directly on top of that foundation.

Table of Contents
Part 1: Why Caching?
Part 2: In-Process Cache
Part 3: Redis with Upstash
Part 4: Rewrite with Redis Cache
Part 5: Cache Invalidation
Common Mistakes to Avoid
Quick Reference
Part 1: Why Caching?
📖 The Problem: Repeated Expensive Work
Imagine a library with 10,000 books. Every time someone asks "what is the most popular book?", a librarian walks through all 10,000 books, counts borrowing records, and reports back. If 500 people ask the same question today, the librarian does the same walk 500 times.

A smarter librarian would write the answer on a sticky note after the first lookup and hand the note to everyone else who asks — until the note is too old to trust, then do the full walk again.

That sticky note is a cache.

In software, databases are slow compared to memory. A database query might take 50–200ms. Reading from an in-memory cache takes less than 1ms. For frequently-requested data that doesn't change often, caching the result makes a huge difference.

📖 The Cache-Aside Pattern
The most common caching pattern is called Cache-Aside (also called Lazy Loading):

Three simple rules:

On read: Check cache first. If found (cache hit), return it. If not found (cache miss), get it from the database, store it in cache, return it.
On update: Update the database, then delete the cache entry.
On delete: Delete from database, then delete the cache entry.
📖 Sample Code: Seeing the Difference
Let's build a simple Movie Catalog API and observe how caching changes response speed. First, set up the project:

Step 1 — Create the project:

mkdir movie-catalog
cd movie-catalog
go mod init movie-catalog
Step 2 — Install dependencies:

go get github.com/gin-gonic/gin
go get github.com/mattn/go-sqlite3
Step 3 — Create main.go (without cache):

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

type Movie struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Genre string `json:"genre"`
	Year  int    `json:"year"`
}

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./movies.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS movies (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		genre TEXT NOT NULL,
		year  INTEGER NOT NULL
	);`
	db.Exec(createTable)

	// Insert some sample data
	db.Exec(`INSERT OR IGNORE INTO movies (id, title, genre, year) VALUES
		(1, 'Inception',         'Sci-Fi', 2010),
		(2, 'The Dark Knight',   'Action', 2008),
		(3, 'Interstellar',      'Sci-Fi', 2014),
		(4, 'Parasite',          'Drama',  2019),
		(5, 'Spirited Away',     'Anime',  2001)`)
}

// getMovieFromDB simulates a slow database query
func getMovieFromDB(id string) (*Movie, error) {
	// Simulate a slow database (50ms delay)
	time.Sleep(50 * time.Millisecond)

	row := db.QueryRow("SELECT id, title, genre, year FROM movies WHERE id = ?", id)
	var m Movie
	err := row.Scan(&m.ID, &m.Title, &m.Genre, &m.Year)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func getMovie(c *gin.Context) {
	id := c.Param("id")
	start := time.Now()

	movie, err := getMovieFromDB(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if movie == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "movie not found"})
		return
	}

	elapsed := time.Since(start)
	log.Printf("GET /movies/%s — source: DATABASE — took: %v", id, elapsed)

	c.JSON(http.StatusOK, movie)
}

func main() {
	initDB()

	r := gin.Default()
	r.GET("/movies/:id", getMovie)

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
Step 4 — Run and test:

go run main.go
# Call the same endpoint three times
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
Check your server logs. You will see something like:

GET /movies/1 — source: DATABASE — took: 50.3ms
GET /movies/1 — source: DATABASE — took: 51.1ms
GET /movies/1 — source: DATABASE — took: 50.7ms
Every single request hits the database and takes ~50ms. In the next part, we will fix this.

Part 2: In-Process Cache
📖 What Is an In-Process Cache?
An in-process cache stores data directly inside your Go application's memory — the same process, the same machine. Think of it as a map that your handlers can read from and write to.

It is fast (nanoseconds), simple, and requires no external tools. The limitation is that it only lives inside one server instance and disappears when the server restarts. For learning the concepts, it is perfect.

📖 Sample Code: MemoryCache Struct
We need two things in a cache entry: the value and an expiry time (so old data doesn't stay forever).

Create cache/memory.go:

package cache

import (
	"sync"
	"time"
)

// entry holds one cached item and when it expires
type entry struct {
	value     interface{}
	expiresAt time.Time
}

// MemoryCache is a simple thread-safe in-process cache
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]entry
}

// NewMemoryCache creates a new empty cache
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]entry),
	}
}

// Set stores a value with a TTL (time-to-live)
// After TTL expires, the entry is treated as if it doesn't exist
func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()         // Lock for writing
	defer c.mu.Unlock()

	c.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

// Get retrieves a value. Returns (value, true) on hit, (nil, false) on miss or expiry.
func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()         // Lock for reading (allows multiple concurrent reads)
	defer c.mu.RUnlock()

	e, ok := c.items[key]
	if !ok {
		return nil, false // key not found
	}
	if time.Now().After(e.expiresAt) {
		return nil, false // entry has expired
	}
	return e.value, true
}

// Delete removes a cache entry
func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
}
Why sync.RWMutex?
Multiple goroutines handle requests at the same time. Without a lock, two goroutines writing to the map simultaneously causes a race condition and crashes your server. RWMutex allows many concurrent reads but only one write at a time — safe and efficient.

📖 Sample Code: Apply Cache-Aside to the Movie API
Now update main.go to use MemoryCache:

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"

	"movie-catalog/cache"
)

type Movie struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Genre string `json:"genre"`
	Year  int    `json:"year"`
}

var db *sql.DB
var memCache *cache.MemoryCache

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./movies.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS movies (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		genre TEXT NOT NULL,
		year  INTEGER NOT NULL
	);`
	db.Exec(createTable)

	db.Exec(`INSERT OR IGNORE INTO movies (id, title, genre, year) VALUES
		(1, 'Inception',         'Sci-Fi', 2010),
		(2, 'The Dark Knight',   'Action', 2008),
		(3, 'Interstellar',      'Sci-Fi', 2014),
		(4, 'Parasite',          'Drama',  2019),
		(5, 'Spirited Away',     'Anime',  2001)`)
}

func getMovieFromDB(id string) (*Movie, error) {
	time.Sleep(50 * time.Millisecond) // simulate slow query

	row := db.QueryRow("SELECT id, title, genre, year FROM movies WHERE id = ?", id)
	var m Movie
	err := row.Scan(&m.ID, &m.Title, &m.Genre, &m.Year)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func getMovie(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "movie:" + id
	start := time.Now()

	// Step 1: Check cache first
	if cached, ok := memCache.Get(cacheKey); ok {
		movie := cached.(*Movie)
		elapsed := time.Since(start)
		log.Printf("GET /movies/%s — source: CACHE — took: %v", id, elapsed)
		c.JSON(http.StatusOK, movie)
		return
	}

	// Step 2: Cache miss — query database
	movie, err := getMovieFromDB(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if movie == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "movie not found"})
		return
	}

	// Step 3: Store in cache for 2 minutes
	memCache.Set(cacheKey, movie, 2*time.Minute)

	elapsed := time.Since(start)
	log.Printf("GET /movies/%s — source: DATABASE — took: %v", id, elapsed)

	c.JSON(http.StatusOK, movie)
}

func main() {
	initDB()
	memCache = cache.NewMemoryCache()

	r := gin.Default()
	r.GET("/movies/:id", getMovie)

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
Run and test again:

go run main.go
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
Now your logs look like:

GET /movies/1 — source: DATABASE — took: 50.4ms   ← first request (cache miss)
GET /movies/1 — source: CACHE   — took: 0.08ms    ← second request (cache hit!)
GET /movies/1 — source: CACHE   — took: 0.06ms    ← third request (cache hit!)
The first request populates the cache. Every subsequent request is served from memory — about 600x faster.

Part 3: Redis with Upstash
📖 The Limitation of In-Process Cache
The MemoryCache from Part 2 works, but it has one big weakness: it lives only in your server's memory. When you restart the server, all cached data is gone. If you run two server instances (for load balancing), they each have their own separate cache — a request hitting Server A gets different cache behavior than one hitting Server B.

Redis solves this. Redis is a separate in-memory data store that all your server instances connect to over the network. Think of it as upgrading from a sticky note on your own desk to a shared whiteboard that the whole team can read and write.

📖 Setting Up Upstash (Free Cloud Redis)
Upstash provides a free hosted Redis instance — no installation, no Docker needed. You get a connection URL and use it directly in your Go code.

Step 1 — Create a free account:

Go to https://upstash.com and sign up for a free account (GitHub login works).

Step 2 — Create a Redis database:

Click "Create Database"
Give it a name, e.g. movie-catalog
Choose a region close to you (e.g. ap-southeast-1 for Singapore)
Click "Create"
Step 3 — Copy your connection URL:

After creation, go to the "Details" tab. You will see a section called "Connect to your database". Copy the value under "UPSTASH_REDIS_REST_URL" — it looks like:

rediss://default:YOURPASSWORD@certain-name-12345.upstash.io:6379
Step 4 — Store the URL in a .env file:

Create a file named .env in your project root:

REDIS_URL=rediss://default:YOURPASSWORD@certain-name-12345.upstash.io:6379
⚠️ Never commit .env to Git. Add .env to your .gitignore file so your password is not accidentally shared.

Step 5 — Install dependencies:

go get github.com/redis/go-redis/v9
go get github.com/joho/godotenv
📖 Sample Code: Basic Redis Operations
Before integrating Redis into the Movie API, let's learn the basic operations.

Create redis_basics.go:

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func main() {
	// Load .env file
	godotenv.Load()

	// Connect to Redis
	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Fatal("Invalid REDIS_URL:", err)
	}
	rdb := redis.NewClient(opt)

	// Ping to verify connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Cannot connect to Redis:", err)
	}
	fmt.Println("Connected to Redis:", pong) // Output: Connected to Redis: PONG

	// --- SET: store a value with a TTL ---
	err = rdb.Set(ctx, "greeting", "Hello, Redis!", 30*time.Second).Err()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("SET greeting")

	// --- GET: retrieve a value ---
	val, err := rdb.Get(ctx, "greeting").Result()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("GET greeting:", val) // Output: GET greeting: Hello, Redis!

	// --- TTL: check remaining time ---
	ttl, _ := rdb.TTL(ctx, "greeting").Result()
	fmt.Println("TTL greeting:", ttl) // Output: TTL greeting: 29s (approximately)

	// --- GET a key that does not exist ---
	_, err = rdb.Get(ctx, "nonexistent").Result()
	if err == redis.Nil {
		fmt.Println("Key 'nonexistent' does not exist") // This is a cache miss
	}

	// --- DEL: delete a key ---
	rdb.Del(ctx, "greeting")
	fmt.Println("DEL greeting")

	// --- GET after delete ---
	_, err = rdb.Get(ctx, "greeting").Result()
	if err == redis.Nil {
		fmt.Println("Key 'greeting' no longer exists") // Confirmed deleted
	}
}
Run it:

go run redis_basics.go
Expected output:

Connected to Redis: PONG
SET greeting
GET greeting: Hello, Redis!
TTL greeting: 29s
Key 'nonexistent' does not exist
DEL greeting
Key 'greeting' no longer exists
Key takeaway: redis.Nil is what go-redis returns when a key does not exist. This is your cache miss signal — not an error, just "not there".

📖 Storing Structs in Redis
Redis only stores strings. To cache a Go struct, you serialize it to JSON before storing and deserialize it when reading back.

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type Movie struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Genre string `json:"genre"`
	Year  int    `json:"year"`
}

func main() {
	godotenv.Load()

	opt, _ := redis.ParseURL(os.Getenv("REDIS_URL"))
	rdb := redis.NewClient(opt)

	movie := Movie{ID: 1, Title: "Inception", Genre: "Sci-Fi", Year: 2010}

	// Serialize struct to JSON string
	data, err := json.Marshal(movie)
	if err != nil {
		log.Fatal(err)
	}

	// Store JSON string in Redis
	rdb.Set(ctx, "movie:1", string(data), 5*time.Minute)
	fmt.Println("Stored movie in Redis")

	// Retrieve JSON string from Redis
	val, err := rdb.Get(ctx, "movie:1").Result()
	if err != nil {
		log.Fatal(err)
	}

	// Deserialize JSON string back to struct
	var retrieved Movie
	json.Unmarshal([]byte(val), &retrieved)

	fmt.Printf("Retrieved: ID=%d, Title=%s, Genre=%s, Year=%d\n",
		retrieved.ID, retrieved.Title, retrieved.Genre, retrieved.Year)
}
The pattern is always:

Store: json.Marshal(struct) → rdb.Set(key, jsonString, ttl)
Retrieve: rdb.Get(key) → json.Unmarshal(jsonString, &struct)
Part 4: Rewrite with Redis Cache
📖 Replacing In-Process Cache with Redis
Now we replace the MemoryCache from Part 2 with Redis. Notice how the cache-aside logic is identical — only the cache backend changes. The handler code stays the same shape.

Create cache/redis.go:

package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

// RedisCache wraps a go-redis client with simple Get/Set/Delete helpers
type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates a RedisCache from a go-redis client
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// Set serializes value to JSON and stores it in Redis with a TTL
func (c *RedisCache) Set(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, string(data), ttl).Err()
}

// Get retrieves and deserializes a value from Redis into dest.
// Returns false if key does not exist or has expired.
func (c *RedisCache) Get(key string, dest interface{}) bool {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return false // cache miss
	}
	if err != nil {
		return false // connection error — treat as miss
	}
	json.Unmarshal([]byte(val), dest)
	return true
}

// Delete removes a key from Redis
func (c *RedisCache) Delete(key string) error {
	return c.client.Del(ctx, key).Err()
}
Update main.go to use Redis:

package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	_ "github.com/mattn/go-sqlite3"

	"movie-catalog/cache"
)

type Movie struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Genre string `json:"genre"`
	Year  int    `json:"year"`
}

var db *sql.DB
var redisCache *cache.RedisCache

func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./movies.db")
	if err != nil {
		log.Fatal(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS movies (
		id    INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		genre TEXT NOT NULL,
		year  INTEGER NOT NULL
	)`)

	db.Exec(`INSERT OR IGNORE INTO movies (id, title, genre, year) VALUES
		(1, 'Inception',         'Sci-Fi', 2010),
		(2, 'The Dark Knight',   'Action', 2008),
		(3, 'Interstellar',      'Sci-Fi', 2014),
		(4, 'Parasite',          'Drama',  2019),
		(5, 'Spirited Away',     'Anime',  2001)`)
}

func initRedis() *redis.Client {
	opt, err := redis.ParseURL(os.Getenv("REDIS_URL"))
	if err != nil {
		log.Fatal("Invalid REDIS_URL:", err)
	}
	client := redis.NewClient(opt)
	return client
}

func getMovieFromDB(id string) (*Movie, error) {
	time.Sleep(50 * time.Millisecond) // simulate slow query

	row := db.QueryRow("SELECT id, title, genre, year FROM movies WHERE id = ?", id)
	var m Movie
	err := row.Scan(&m.ID, &m.Title, &m.Genre, &m.Year)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func getMovie(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "movie:" + id
	start := time.Now()

	// Step 1: Check Redis cache
	var movie Movie
	if redisCache.Get(cacheKey, &movie) {
		elapsed := time.Since(start)
		log.Printf("GET /movies/%s — source: REDIS — took: %v", id, elapsed)
		c.JSON(http.StatusOK, movie)
		return
	}

	// Step 2: Cache miss — query database
	result, err := getMovieFromDB(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if result == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "movie not found"})
		return
	}

	// Step 3: Store in Redis for 5 minutes
	redisCache.Set(cacheKey, result, 5*time.Minute)

	elapsed := time.Since(start)
	log.Printf("GET /movies/%s — source: DATABASE — took: %v", id, elapsed)

	c.JSON(http.StatusOK, result)
}

func main() {
	godotenv.Load()
	initDB()

	rdb := initRedis()
	redisCache = cache.NewRedisCache(rdb)

	r := gin.Default()
	r.GET("/movies/:id", getMovie)

	fmt.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
Run and test:

go run main.go
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
curl http://localhost:8080/movies/1
Logs:

GET /movies/1 — source: DATABASE — took: 50.4ms
GET /movies/1 — source: REDIS   — took: 3.2ms
GET /movies/1 — source: REDIS   — took: 2.9ms
The Redis hit is slower than the in-process cache (3ms vs 0.08ms) because it involves a network round-trip to Upstash. But it is still ~16x faster than the database, and now survives server restarts and works across multiple server instances.

Notice: The getMovie handler code barely changed. The cache-aside pattern looks the same — we just swapped memCache.Get(key) for redisCache.Get(key, &dest). This is exactly why wrapping Redis in a RedisCache struct is useful — it hides the JSON serialization details from your handlers.

Part 5: Cache Invalidation
📖 The Stale Data Problem
Caching introduces a new problem: stale data. If a movie's title is updated in the database but the old value is still in Redis, anyone who requests that movie gets the wrong data until the cache expires.

The fix is simple: when you change data in the database, delete the corresponding cache entry immediately. The next request will be a cache miss, fetch the fresh data from the database, and repopulate the cache.

📖 Sample Code: Full CRUD with Cache Invalidation
Extend main.go to include PUT, POST, and DELETE handlers with proper cache invalidation:

// Add these handlers to your main.go

func createMovie(c *gin.Context) {
	var input struct {
		Title string `json:"title" binding:"required"`
		Genre string `json:"genre" binding:"required"`
		Year  int    `json:"year"  binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"INSERT INTO movies (title, genre, year) VALUES (?, ?, ?)",
		input.Title, input.Genre, input.Year,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create movie"})
		return
	}

	newID, _ := result.LastInsertId()

	// No cache entry to invalidate on create — a new movie has no cached entry yet.
	// (In Part 5 of the Tasks file, you will also invalidate search caches here.)

	c.JSON(http.StatusCreated, gin.H{"id": newID, "message": "movie created"})
}

func updateMovie(c *gin.Context) {
	id := c.Param("id")

	var input struct {
		Title string `json:"title" binding:"required"`
		Genre string `json:"genre" binding:"required"`
		Year  int    `json:"year"  binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"UPDATE movies SET title = ?, genre = ?, year = ? WHERE id = ?",
		input.Title, input.Genre, input.Year, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not update movie"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "movie not found"})
		return
	}

	// Invalidate cache so the next GET fetches fresh data
	cacheKey := "movie:" + id
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{"message": "movie updated"})
}

func deleteMovie(c *gin.Context) {
	id := c.Param("id")

	result, err := db.Exec("DELETE FROM movies WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not delete movie"})
		return
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "movie not found"})
		return
	}

	// Invalidate cache — this movie no longer exists
	cacheKey := "movie:" + id
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)

	c.JSON(http.StatusOK, gin.H{"message": "movie deleted"})
}
Register the routes in main():

r.GET("/movies/:id",    getMovie)
r.POST("/movies",       createMovie)
r.PUT("/movies/:id",    updateMovie)
r.DELETE("/movies/:id", deleteMovie)
Test cache invalidation:

# 1. Get movie 1 — populates cache
curl http://localhost:8080/movies/1

# 2. Get again — served from cache (REDIS in logs)
curl http://localhost:8080/movies/1

# 3. Update movie 1 — this deletes the cache entry
curl -X PUT http://localhost:8080/movies/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Inception (Director'\''s Cut)","genre":"Sci-Fi","year":2010}'

# 4. Get again — cache miss! Fetches fresh data from database (DATABASE in logs)
curl http://localhost:8080/movies/1

# 5. Get again — now back to cache (REDIS in logs)
curl http://localhost:8080/movies/1
Expected logs:

GET /movies/1 — source: DATABASE — took: 50.3ms   ← step 1 (miss)
GET /movies/1 — source: REDIS   — took: 3.1ms     ← step 2 (hit)
Cache invalidated: movie:1                         ← step 3 (update)
GET /movies/1 — source: DATABASE — took: 50.5ms   ← step 4 (miss after invalidation)
GET /movies/1 — source: REDIS   — took: 3.0ms     ← step 5 (hit again)
The cache stays consistent with the database throughout.

Common Mistakes to Avoid
❌ Mistake 1: Forgetting to invalidate on updates
// WRONG — cache never gets invalidated
func updateMovie(c *gin.Context) {
    db.Exec("UPDATE movies SET title = ? WHERE id = ?", newTitle, id)
    c.JSON(http.StatusOK, gin.H{"message": "updated"})
    // ← cache still has old data!
}

// CORRECT — always delete the cache entry after updating the database
func updateMovie(c *gin.Context) {
    db.Exec("UPDATE movies SET title = ? WHERE id = ?", newTitle, id)
    redisCache.Delete("movie:" + id)  // ← invalidate
    c.JSON(http.StatusOK, gin.H{"message": "updated"})
}
❌ Mistake 2: Caching "not found" results as empty data
// WRONG — if movie doesn't exist, result is nil; don't cache nil
movie, _ := getMovieFromDB(id)
redisCache.Set(cacheKey, movie, 5*time.Minute)  // stores nil → bugs on read

// CORRECT — only cache when you actually have data
movie, _ := getMovieFromDB(id)
if movie != nil {
    redisCache.Set(cacheKey, movie, 5*time.Minute)
}
❌ Mistake 3: Using the wrong cache key format
// BAD — ambiguous key, "movie1" could mean movie ID=1 or a movie named "1"
redisCache.Set("movie1", movie, ttl)

// BAD — no namespace, easy to collide with other keys
redisCache.Set(id, movie, ttl)

// GOOD — clear namespace with separator
redisCache.Set("movie:" + id, movie, ttl)
❌ Mistake 4: Setting TTL too long for frequently-changing data
// Risky for data that changes often (e.g., stock prices, live scores)
redisCache.Set("movie:"+id, movie, 24*time.Hour)

// Better — short TTL for frequently-changing data
redisCache.Set("movie:"+id, movie, 5*time.Minute)

// Long TTL is fine for stable data (e.g., movie title, genre)
redisCache.Set("movie:"+id, movie, 30*time.Minute)
❌ Mistake 5: Treating Redis errors as fatal
// WRONG — crashes the server if Redis is temporarily unavailable
val, err := rdb.Get(ctx, key).Result()
if err != nil {
    log.Fatal(err) // kills the server!
}

// CORRECT — treat Redis errors as cache misses, fall back to database
val, err := rdb.Get(ctx, key).Result()
if err != nil {
    // Cache unavailable — just continue to the database
    result, _ := getMovieFromDB(id)
    c.JSON(http.StatusOK, result)
    return
}
Quick Reference
Cache-Aside Pattern (3 steps)
// READ
func getHandler(c *gin.Context) {
    key := "prefix:" + c.Param("id")

    var data MyStruct
    if redisCache.Get(key, &data) {          // 1. Check cache
        c.JSON(http.StatusOK, data)
        return
    }
    data = fetchFromDB(c.Param("id"))        // 2. Cache miss → DB
    redisCache.Set(key, data, 5*time.Minute) // 3. Store in cache
    c.JSON(http.StatusOK, data)
}

// WRITE (update or delete)
func writeHandler(c *gin.Context) {
    id := c.Param("id")
    updateDB(id)                             // 1. Update DB first
    redisCache.Delete("prefix:" + id)        // 2. Then invalidate cache
    c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
Redis Operations Quick Reference
Operation	go-redis call	What it does
Store a value	rdb.Set(ctx, key, value, ttl)	Save with expiry
Retrieve a value	rdb.Get(ctx, key).Result()	Returns redis.Nil if missing
Delete a key	rdb.Del(ctx, key)	Remove from cache
Check TTL	rdb.TTL(ctx, key).Result()	Remaining lifetime
Ping connection	rdb.Ping(ctx).Result()	Verify connectivity
Common TTL Guidelines
Data type	Suggested TTL
Stable data (movie metadata)	30–60 minutes
Search results	2–5 minutes
User-specific data	5–15 minutes
Frequently updated data	30–60 seconds
Key Naming Convention
<resource>:<identifier>
movie:1
movie:42
search:genre=action:page=1
user:99
Next Steps
Now that you've studied the sample code:

✅ Run the sample code on your machine
✅ Verify Redis connection with Ping
✅ Observe cache hit/miss logs
✅ Test cache invalidation with PUT and DELETE
➡️ Now attempt the tasks in the Caching Lab Tasks file
Good luck! 🚀

End of Caching Lab Sample Code Guide