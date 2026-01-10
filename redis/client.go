package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// ClientBuilder builds a raw Redis client.
type ClientBuilder struct {
	addr        string
	password    string
	db          int
	poolSize    int
	dialTimeout time.Duration
}

// NewClientBuilder creates a new client builder with sensible defaults.
func NewClientBuilder() *ClientBuilder {
	return &ClientBuilder{
		db:          defaultDB,
		poolSize:    defaultPoolSize,
		dialTimeout: defaultDialTimeout,
	}
}

// WithAddr sets the Redis server address.
// Required.
func (b *ClientBuilder) WithAddr(addr string) *ClientBuilder {
	b.addr = addr
	return b
}

// WithPassword sets the Redis password.
// Default: "" (no authentication)
func (b *ClientBuilder) WithPassword(password string) *ClientBuilder {
	b.password = password
	return b
}

// WithDB sets the Redis database number.
// Default: 0
func (b *ClientBuilder) WithDB(db int) *ClientBuilder {
	b.db = db
	return b
}

// WithPoolSize sets the connection pool size.
// Default: 10
func (b *ClientBuilder) WithPoolSize(size int) *ClientBuilder {
	b.poolSize = size
	return b
}

// WithDialTimeout sets the dial timeout.
// Default: 5 seconds
func (b *ClientBuilder) WithDialTimeout(d time.Duration) *ClientBuilder {
	b.dialTimeout = d
	return b
}

// Connect establishes a connection to Redis.
func (b *ClientBuilder) Connect(ctx context.Context) (*redis.Client, error) {
	if b.addr == "" {
		return nil, errors.New("wirekit: redis addr is required")
	}

	opts := &redis.Options{
		Addr:        b.addr,
		DB:          b.db,
		PoolSize:    b.poolSize,
		DialTimeout: b.dialTimeout,
	}

	if b.password != "" {
		opts.Password = b.password
	}

	client := redis.NewClient(opts)

	if _, err := client.Ping(ctx).Result(); err != nil {
		return nil, fmt.Errorf("wirekit: redis ping failed: %w", err)
	}

	return client, nil
}
