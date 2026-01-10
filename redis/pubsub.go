package redis

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-redis/redis/v8"
)

// PubSubClient provides a pub/sub interface.
type PubSubClient interface {
	Publish(ctx context.Context, channel string, message any) error
	Subscribe(ctx context.Context, channels ...string) (<-chan *redis.Message, error)
	PSubscribe(ctx context.Context, patterns ...string) (<-chan *redis.Message, error)
	Close() error
}

// PubSubBuilder builds a pub/sub focused Redis client.
type PubSubBuilder struct {
	addr     string
	password string
	db       int
	poolSize int
}

// NewPubSubBuilder creates a new pub/sub builder with sensible defaults.
func NewPubSubBuilder() *PubSubBuilder {
	return &PubSubBuilder{
		db:       defaultDB,
		poolSize: defaultPoolSize,
	}
}

// WithAddr sets the Redis server address.
// Required.
func (b *PubSubBuilder) WithAddr(addr string) *PubSubBuilder {
	b.addr = addr
	return b
}

// WithPassword sets the Redis password.
// Default: "" (no authentication)
func (b *PubSubBuilder) WithPassword(password string) *PubSubBuilder {
	b.password = password
	return b
}

// WithDB sets the Redis database number.
// Default: 0
func (b *PubSubBuilder) WithDB(db int) *PubSubBuilder {
	b.db = db
	return b
}

// WithPoolSize sets the connection pool size.
// Default: 10
func (b *PubSubBuilder) WithPoolSize(size int) *PubSubBuilder {
	b.poolSize = size
	return b
}

// Connect establishes a connection and returns a PubSubClient.
func (b *PubSubBuilder) Connect(ctx context.Context) (PubSubClient, error) {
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

	return &pubSubClient{client: client}, nil
}

type pubSubClient struct {
	client *redis.Client
}

// Publish publishes a message to a channel.
func (c *pubSubClient) Publish(ctx context.Context, channel string, message any) error {
	return c.client.Publish(ctx, channel, message).Err()
}

// Subscribe subscribes to a channel.
func (c *pubSubClient) Subscribe(ctx context.Context, channels ...string) (<-chan *redis.Message, error) {
	pubsub := c.client.Subscribe(ctx, channels...)

	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("wirekit: failed to subscribe: %w", err)
	}

	return pubsub.Channel(), nil
}

// PSubscribe subscribes to a pattern.
func (c *pubSubClient) PSubscribe(ctx context.Context, patterns ...string) (<-chan *redis.Message, error) {
	pubsub := c.client.PSubscribe(ctx, patterns...)

	_, err := pubsub.Receive(ctx)
	if err != nil {
		return nil, fmt.Errorf("wirekit: failed to psubscribe: %w", err)
	}

	return pubsub.Channel(), nil
}

// Close closes the Redis connection.
func (c *pubSubClient) Close() error {
	return c.client.Close()
}
