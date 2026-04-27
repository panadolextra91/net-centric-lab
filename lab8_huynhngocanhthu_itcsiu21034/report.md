---
title: Lab report Lab 08 - Caching
tags: [caching, redis, go]
---

# Net-Centric Programming Lab 08 Report
- **Group 1:**
-- *Student 1: Huynh Ngoc Anh Thu - ITCSIU21034*
-- *Student 2: Nguyen Lap Thuan - ITCSIU22279*
___
**Content**
[toc]
___

## Task 1: Connect to Redis & /ping endpoint
In this task, we set up a local Redis container named `lab8` and verified the connection using a `/ping` endpoint in our Go application.

### /ping Handler logic
```go=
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
```

## Task 2: In-Process Cache (MemoryCache)
We implemented a thread-safe in-process cache using `sync.RWMutex` to store recipes in memory. This significantly reduced latency for repeat requests.

### MemoryCache Implementation (`cache/memory.go`)
```go=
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
	mu    sync.RWMutex
	items map[string]entry
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		items: make(map[string]entry),
	}
}

func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.items[key]
	if !ok || time.Now().After(e.expiresAt) {
		return nil, false
	}
	return e.value, true
}
```

## Task 3: Redis-Based Caching (RedisCache)
We migrated from in-process memory to a distributed Redis cache. This allows cached data to survive server restarts and be shared across multiple server instances.

### RedisCache Implementation (`cache/redis.go`)
```go=
package cache

import (
	"context"
	"encoding/json"
	"time"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func (c *RedisCache) Set(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, string(data), ttl).Err()
}

func (c *RedisCache) Get(key string, dest interface{}) bool {
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return false
	}
	json.Unmarshal([]byte(val), dest)
	return true
}
```

### Cache-Aside Logic in `getRecipe`
```go=
func getRecipe(c *gin.Context) {
	id := c.Param("id")
	cacheKey := "recipe:" + id
	start := time.Now()

	var r Recipe
	if redisCache.Get(cacheKey, &r) {
		log.Printf("GET /recipes/%s — source: REDIS — took: %v", id, time.Since(start))
		c.JSON(http.StatusOK, r)
		return
	}

	// DB Query ...
	db.QueryRow(...).Scan(...)
	
	redisCache.Set(cacheKey, r, 5*time.Minute)
	c.JSON(http.StatusOK, r)
}
```

## Task 4: Cache Invalidation
To maintain data consistency, we implemented cache invalidation. Whenever a recipe is updated or deleted in the database, its corresponding cache entry is removed.

### updateRecipe & deleteRecipe
```go=
func updateRecipe(c *gin.Context) {
	// ... DB update logic ...
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)
}

func deleteRecipe(c *gin.Context) {
	// ... DB delete logic ...
	redisCache.Delete(cacheKey)
	log.Printf("Cache invalidated: %s", cacheKey)
}
```

## Task 5 (Bonus): Search Caching
We extended the API to cache search results (list of recipes) and ensured that creating a new recipe invalidates the relevant list caches.

### listRecipes with Dynamic Cache Keys
```go=
func listRecipes(c *gin.Context) {
	category := c.Query("category")
	cacheKey := "recipes:all"
	if category != "" {
		cacheKey = "recipes:category=" + category
	}

	var recipes []Recipe
	if redisCache.Get(cacheKey, &recipes) {
		c.JSON(http.StatusOK, gin.H{"recipes": recipes})
		return
	}

	// DB Query and cache population ...
	redisCache.Set(cacheKey, recipes, 1*time.Minute)
}
```

### Invalidating Search Cache on `createRecipe`
```go=
func createRecipe(c *gin.Context) {
	// ... DB insert logic ...
	redisCache.Delete("recipes:all")
	redisCache.Delete("recipes:category=" + input.Category)
	log.Println("Search cache invalidated after new recipe")
}
```