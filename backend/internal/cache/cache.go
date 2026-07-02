// Package cache is a thin Redis JSON cache. A nil client (no REDIS_URL) makes every op a no-op,
// so the app runs fine without Redis.
package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache struct{ rdb *redis.Client }

// New returns a cache; if url is empty or invalid, caching is disabled (no-op).
func New(url string) *Cache {
	if url == "" {
		return &Cache{}
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		return &Cache{}
	}
	return &Cache{rdb: redis.NewClient(opt)}
}

func (c *Cache) Enabled() bool { return c.rdb != nil }

// GetJSON fills dest from the cached value; returns true on hit.
func (c *Cache) GetJSON(ctx context.Context, key string, dest any) bool {
	if c.rdb == nil {
		return false
	}
	b, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	return json.Unmarshal(b, dest) == nil
}

func (c *Cache) SetJSON(ctx context.Context, key string, val any, ttl time.Duration) {
	if c.rdb == nil {
		return
	}
	if b, err := json.Marshal(val); err == nil {
		_ = c.rdb.Set(ctx, key, b, ttl).Err()
	}
}

// Del removes exact keys (used for invalidation on writes).
func (c *Cache) Del(ctx context.Context, keys ...string) {
	if c.rdb == nil || len(keys) == 0 {
		return
	}
	_ = c.rdb.Del(ctx, keys...).Err()
}

func (c *Cache) Ping(ctx context.Context) error {
	if c.rdb == nil {
		return nil
	}
	return c.rdb.Ping(ctx).Err()
}
