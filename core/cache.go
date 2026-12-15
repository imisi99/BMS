package core

import (
	"context"
	"errors"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache is the small read-through cache used for catalogue/ride responses.
// Implementations must never fail a request: on any error, Get reports a
// miss and Set/DeletePattern become no-ops.
type Cache interface {
	Get(key string) ([]byte, bool)
	Set(key string, value []byte, ttl time.Duration)
	DeletePattern(pattern string)
}

// --- In-memory cache (fallback when Redis is not configured/reachable) ---

type memoryEntry struct {
	value     []byte
	expiresAt time.Time
}

type MemoryCache struct {
	mu      sync.RWMutex
	entries map[string]memoryEntry
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{entries: make(map[string]memoryEntry)}
}

func (c *MemoryCache) Get(key string) ([]byte, bool) {
	c.mu.RLock()
	e, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.mu.Lock()
		delete(c.entries, key)
		c.mu.Unlock()
		return nil, false
	}
	out := make([]byte, len(e.value))
	copy(out, e.value)
	return out, true
}

func (c *MemoryCache) Set(key string, value []byte, ttl time.Duration) {
	cp := make([]byte, len(value))
	copy(cp, value)
	c.mu.Lock()
	c.entries[key] = memoryEntry{value: cp, expiresAt: time.Now().Add(ttl)}
	c.mu.Unlock()
}

func (c *MemoryCache) DeletePattern(pattern string) {
	prefix := strings.TrimSuffix(pattern, "*")
	c.mu.Lock()
	for k := range c.entries {
		if strings.HasPrefix(k, prefix) {
			delete(c.entries, k)
		}
	}
	c.mu.Unlock()
}

// --- Redis cache ---

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr, password string, db int) *RedisCache {
	return &RedisCache{client: redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})}
}

func (c *RedisCache) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return c.client.Ping(ctx).Err()
}

func (c *RedisCache) Get(key string) ([]byte, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	v, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			log.Println("[RedisCache] Get failed:", err)
		}
		return nil, false
	}
	return v, true
}

func (c *RedisCache) Set(key string, value []byte, ttl time.Duration) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := c.client.Set(ctx, key, value, ttl).Err(); err != nil {
		log.Println("[RedisCache] Set failed:", err)
	}
}

func (c *RedisCache) DeletePattern(pattern string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var keys []string
	iter := c.client.Scan(ctx, 0, pattern, 0).Iterator()
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		log.Println("[RedisCache] Scan failed:", err)
		return
	}
	if len(keys) > 0 {
		if err := c.client.Del(ctx, keys...).Err(); err != nil {
			log.Println("[RedisCache] Del failed:", err)
		}
	}
}

// NewCacheFromEnv returns a Redis-backed cache when REDIS_ADDR is set and
// Redis answers a ping; otherwise it falls back to the in-memory cache so
// the API (and tests) keep working without a Redis server.
func NewCacheFromEnv() Cache {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		log.Println("[Cache] REDIS_ADDR not set; using in-memory cache")
		return NewMemoryCache()
	}

	db := 0
	if v := os.Getenv("REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			db = n
		}
	}

	c := NewRedisCache(addr, os.Getenv("REDIS_PASSWORD"), db)
	if err := c.Ping(); err != nil {
		log.Println("[Cache] Redis at", addr, "unreachable (", err, "); falling back to in-memory cache")
		return NewMemoryCache()
	}
	log.Println("[Cache] Using Redis at", addr)
	return c
}
