// Package redis provides Redis connection builders for different use cases.
package redis

// Builder is the entry point for Redis connections.
type Builder struct{}

// NewBuilder creates a new Redis builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Client returns a raw Redis client builder.
func (*Builder) Client() *ClientBuilder {
	return NewClientBuilder()
}

// Cache returns a cache-focused Redis builder.
func (*Builder) Cache() *CacheBuilder {
	return NewCacheBuilder()
}

// PubSub returns a pub/sub focused Redis builder.
func (*Builder) PubSub() *PubSubBuilder {
	return NewPubSubBuilder()
}

// Queue returns a queue-focused Redis builder.
func (*Builder) Queue() *QueueBuilder {
	return NewQueueBuilder()
}
