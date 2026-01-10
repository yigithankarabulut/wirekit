package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// QueueClient provides a simple queue interface using Redis lists.
type QueueClient interface {
	Push(ctx context.Context, queue string, values ...any) error
	PushJSON(ctx context.Context, queue string, value any) error
	Pop(ctx context.Context, queue string, timeout time.Duration) (string, error)
	PopJSON(ctx context.Context, queue string, timeout time.Duration, dest any) error
	Len(ctx context.Context, queue string) (int64, error)
	Close() error
}

// QueueBuilder builds a queue-focused Redis client.
type QueueBuilder struct {
	addr     string
	password string
	db       int
	poolSize int
}

// NewQueueBuilder creates a new queue builder with sensible defaults.
func NewQueueBuilder() *QueueBuilder {
	return &QueueBuilder{
		db:       defaultDB,
		poolSize: defaultPoolSize,
	}
}

// WithAddr sets the Redis server address.
// Required.
func (b *QueueBuilder) WithAddr(addr string) *QueueBuilder {
	b.addr = addr
	return b
}

// WithPassword sets the Redis password.
// Default: "" (no authentication)
func (b *QueueBuilder) WithPassword(password string) *QueueBuilder {
	b.password = password
	return b
}

// WithDB sets the Redis database number.
// Default: 0
func (b *QueueBuilder) WithDB(db int) *QueueBuilder {
	b.db = db
	return b
}

// WithPoolSize sets the connection pool size.
// Default: 10
func (b *QueueBuilder) WithPoolSize(size int) *QueueBuilder {
	b.poolSize = size
	return b
}

// Connect establishes a connection and returns a QueueClient.
func (b *QueueBuilder) Connect(ctx context.Context) (QueueClient, error) {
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

	return &queueClient{client: client}, nil
}

type queueClient struct {
	client *redis.Client
}

// Push pushes values to the end of the queue.
func (c *queueClient) Push(ctx context.Context, queue string, values ...any) error {
	return c.client.LPush(ctx, queue, values...).Err()
}

// PushJSON pushes a JSON-encoded value to the end of the queue.
func (c *queueClient) PushJSON(ctx context.Context, queue string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("wirekit: failed to marshal JSON: %w", err)
	}
	return c.Push(ctx, queue, data)
}

// Pop pops a value from the beginning of the queue.
func (c *queueClient) Pop(ctx context.Context, queue string, timeout time.Duration) (string, error) {
	result, err := c.client.BRPop(ctx, timeout, queue).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if len(result) < 2 {
		return "", nil
	}
	return result[1], nil
}

// PopJSON pops a JSON-encoded value from the beginning of the queue.
func (c *queueClient) PopJSON(ctx context.Context, queue string, timeout time.Duration, dest any) error {
	val, err := c.Pop(ctx, queue, timeout)
	if err != nil {
		return err
	}
	if val == "" {
		return redis.Nil
	}
	return json.Unmarshal([]byte(val), dest)
}

// Len returns the length of the queue.
func (c *queueClient) Len(ctx context.Context, queue string) (int64, error) {
	return c.client.LLen(ctx, queue).Result()
}

// Close closes the Redis connection.
func (c *queueClient) Close() error {
	return c.client.Close()
}
