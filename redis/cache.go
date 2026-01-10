package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

const (
	defaultPoolSize    = 10
	defaultTTL         = 5 * time.Minute
	defaultDB          = 0
	defaultDialTimeout = 5 * time.Second
)

// CacheClient provides a simplified caching interface.
type CacheClient interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	GetBytes(ctx context.Context, key string) ([]byte, error)
	SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error
	GetJSON(ctx context.Context, key string, dest any) error
	Delete(ctx context.Context, keys ...string) error
	Exists(ctx context.Context, key string) (bool, error)
	TTL(ctx context.Context, key string) (time.Duration, error)
	Close() error
}

// CacheBuilder builds a cache-focused Redis client.
type CacheBuilder struct {
	addr       string
	password   string
	db         int
	poolSize   int
	defaultTTL time.Duration
}

// NewCacheBuilder creates a new cache builder with sensible defaults.
func NewCacheBuilder() *CacheBuilder {
	return &CacheBuilder{
		db:         defaultDB,
		poolSize:   defaultPoolSize,
		defaultTTL: defaultTTL,
	}
}

// WithAddr sets the Redis server address.
// Required.
func (b *CacheBuilder) WithAddr(addr string) *CacheBuilder {
	b.addr = addr
	return b
}

// WithPassword sets the Redis password.
// Default: "" (no authentication)
func (b *CacheBuilder) WithPassword(password string) *CacheBuilder {
	b.password = password
	return b
}

// WithDB sets the Redis database number.
// Default: 0
func (b *CacheBuilder) WithDB(db int) *CacheBuilder {
	b.db = db
	return b
}

// WithPoolSize sets the connection pool size.
// Default: 10
func (b *CacheBuilder) WithPoolSize(size int) *CacheBuilder {
	b.poolSize = size
	return b
}

// WithDefaultTTL sets the default TTL for cache entries.
// Default: 5 minutes
func (b *CacheBuilder) WithDefaultTTL(ttl time.Duration) *CacheBuilder {
	b.defaultTTL = ttl
	return b
}

// Connect establishes a connection and returns a CacheClient.
func (b *CacheBuilder) Connect(ctx context.Context) (CacheClient, error) {
	if b.addr == "" {
		return nil, errors.New("wirekit: redis addr is required")
	}

	opts := &redis.Options{
		Addr:     b.addr,
		DB:       b.db,
		PoolSize: b.poolSize,
	}

	if b.password != "" {
		opts.Password = b.password
	}

	client := redis.NewClient(opts)

	if _, err := client.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("wirekit: redis ping failed: %w", err)
	}

	return &cacheClient{
		client:     client,
		defaultTTL: b.defaultTTL,
	}, nil
}

type cacheClient struct {
	client     *redis.Client
	defaultTTL time.Duration
}

// Set sets a value in the cache.
func (c *cacheClient) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	if ttl == 0 {
		ttl = c.defaultTTL
	}
	return c.client.Set(ctx, key, value, ttl).Err()
}

// Get gets a value from the cache.
func (c *cacheClient) Get(ctx context.Context, key string) (string, error) {
	val, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return val, err
}

// GetBytes gets a value from the cache as bytes.
func (c *cacheClient) GetBytes(ctx context.Context, key string) ([]byte, error) {
	val, err := c.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	return val, err
}

// SetJSON sets a JSON-encoded value in the cache.
func (c *cacheClient) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("wirekit: failed to marshal JSON: %w", err)
	}
	return c.Set(ctx, key, data, ttl)
}

// GetJSON gets a JSON-encoded value from the cache.
func (c *cacheClient) GetJSON(ctx context.Context, key string, dest any) error {
	data, err := c.GetBytes(ctx, key)
	if err != nil {
		return err
	}
	if data == nil {
		return redis.Nil
	}
	return json.Unmarshal(data, dest)
}

// Delete deletes a value from the cache.
func (c *cacheClient) Delete(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// Exists checks if a value exists in the cache.
func (c *cacheClient) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, key).Result()
	return n > 0, err
}

// TTL gets the TTL of a value in the cache.
func (c *cacheClient) TTL(ctx context.Context, key string) (time.Duration, error) {
	return c.client.TTL(ctx, key).Result()
}

// Close closes the Redis connection.
func (c *cacheClient) Close() error {
	return c.client.Close()
}
