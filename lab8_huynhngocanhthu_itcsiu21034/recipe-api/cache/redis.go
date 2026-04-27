package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type RedisCache struct {
	client *redis.Client
}

// NewRedisCache creates a RedisCache from a go-redis client
func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// Set serializes value to JSON and stores it with a TTL
func (c *RedisCache) Set(key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, string(data), ttl).Err()
}

// Get retrieves a value and deserializes it into dest.
// Returns true on hit, false on miss or error.
func (c *RedisCache) Get(key string, dest interface{}) bool {
	val, err := c.client.Get(ctx, key).Result()
	if err == redis.Nil {
		return false // miss
	}
	if err != nil {
		return false // error
	}
	err = json.Unmarshal([]byte(val), dest)
	return err == nil
}

// Delete removes a key
func (c *RedisCache) Delete(key string) error {
	return c.client.Del(ctx, key).Err()
}
