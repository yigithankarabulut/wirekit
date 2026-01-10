// Package main demonstrates Redis cache usage.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/yigithankarabulut/wirekit"
	"go.uber.org/zap"
)

// User represents a cached user.
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Job represents a queue job.
type Job struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Data string `json:"data"`
}

// RedisClient demonstrates basic Redis client operations.
func RedisClient(ctx context.Context) {
	fmt.Println("\n--- Redis Client ---")

	client, err := wirekit.Redis().Client().
		WithAddr("localhost:6379").
		WithPassword("").
		WithDB(0).
		WithPoolSize(10).
		Connect(ctx)
	if err != nil {
		wirekit.Error("failed to connect to Redis", zap.Error(err))
		return
	}
	defer func() {
		if err := client.Close(); err != nil {
			wirekit.Error("failed to close Redis client", zap.Error(err))
		}
	}()

	wirekit.Info("connected to Redis client")

	// Basic operations
	err = client.Set(ctx, "greeting", "Hello, World!", time.Hour).Err()
	if err != nil {
		wirekit.Error("failed to set key", zap.Error(err))
	}

	val, err := client.Get(ctx, "greeting").Result()
	if err != nil {
		wirekit.Error("failed to get key", zap.Error(err))
	} else {
		fmt.Println("Value:", val)
	}

	// Delete key
	client.Del(ctx, "greeting")
}

// RedisCache demonstrates Redis cache operations.
func RedisCache(ctx context.Context) {
	fmt.Println("\n--- Redis Cache ---")

	cache, err := wirekit.Redis().Cache().
		WithAddr("localhost:6379").
		WithDefaultTTL(time.Hour).
		Connect(ctx)
	if err != nil {
		wirekit.Error("failed to connect to Redis cache", zap.Error(err))
		return
	}
	defer func() {
		if err := cache.Close(); err != nil {
			wirekit.Error("failed to close Redis cache", zap.Error(err))
		}
	}()

	wirekit.Info("connected to Redis cache")

	// Cache a user with JSON
	user := User{ID: 1, Name: "John Doe", Email: "john@example.com"}

	// Set JSON with default TTL
	if err := cache.SetJSON(ctx, "user:1", user, 0); err != nil {
		wirekit.Error("failed to set user:1", zap.Error(err))
	}

	// Set JSON with custom TTL
	if err := cache.SetJSON(ctx, "user:2", user, 30*time.Minute); err != nil {
		wirekit.Error("failed to set user:2", zap.Error(err))
	}

	// Get cached user
	var cachedUser User
	if err := cache.GetJSON(ctx, "user:1", &cachedUser); err != nil {
		wirekit.Error("cache miss", zap.Error(err))
	} else {
		wirekit.Info("cached user", zap.Any("user", cachedUser))
	}

	// Check existence
	exists, err := cache.Exists(ctx, "user:1")
	if err != nil {
		wirekit.Error("failed to check existence", zap.Error(err))
	}
	wirekit.Info("user exists", zap.Bool("exists", exists))

	// Get TTL
	ttl, err := cache.TTL(ctx, "user:1")
	if err != nil {
		wirekit.Error("failed to get TTL", zap.Error(err))
	}
	wirekit.Info("TTL", zap.Duration("ttl", ttl), zap.String("key", "user:1"))

	// Delete
	if err := cache.Delete(ctx, "user:1", "user:2"); err != nil {
		wirekit.Error("failed to delete user:1 and user:2", zap.Error(err))
	}
}

// RedisPubSub demonstrates Redis pub/sub operations.
func RedisPubSub(ctx context.Context) {
	fmt.Println("\n--- Redis Pub/Sub ---")

	pubsub, err := wirekit.Redis().PubSub().
		WithAddr("localhost:6379").
		Connect(ctx)
	if err != nil {
		wirekit.Error("failed to connect to Redis PubSub", zap.Error(err))
		return
	}
	defer func() {
		if err := pubsub.Close(); err != nil {
			wirekit.Error("failed to close Redis PubSub", zap.Error(err))
		}
	}()

	wirekit.Info("connected to Redis PubSub")

	// Subscribe to channels
	ch, err := pubsub.Subscribe(ctx, "notifications", "events")
	if err != nil {
		wirekit.Error("failed to subscribe", zap.Error(err))
		return
	}

	// Receive messages (in production, do this in a goroutine)
	go func() {
		for msg := range ch {
			fmt.Printf("Received on %s: %s\n", msg.Channel, msg.Payload)
		}
	}()

	// Publish a message
	if err := pubsub.Publish(ctx, "notifications", "Hello subscribers!"); err != nil {
		wirekit.Error("failed to publish message", zap.Error(err))
	}

	// Give time for message to be received
	time.Sleep(100 * time.Millisecond)
}

// RedisQueue demonstrates Redis queue operations.
func RedisQueue(ctx context.Context) {
	fmt.Println("\n--- Redis Queue ---")

	queue, err := wirekit.Redis().Queue().
		WithAddr("localhost:6379").
		Connect(ctx)
	if err != nil {
		wirekit.Error("failed to connect to Redis Queue", zap.Error(err))
		return
	}
	defer func() {
		if err := queue.Close(); err != nil {
			wirekit.Error("failed to close Redis Queue", zap.Error(err))
		}
	}()

	wirekit.Info("connected to Redis Queue")

	// Push jobs to queue
	job1 := Job{ID: 1, Type: "email", Data: "Send welcome email"}
	job2 := Job{ID: 2, Type: "notification", Data: "Push notification"}

	if err := queue.PushJSON(ctx, "jobs", job1); err != nil {
		wirekit.Error("failed to push job", zap.Error(err))
	}
	if err := queue.PushJSON(ctx, "jobs", job2); err != nil {
		wirekit.Error("failed to push job", zap.Error(err))
	}

	// Get queue length
	length, err := queue.Len(ctx, "jobs")
	if err != nil {
		wirekit.Error("failed to get queue length", zap.Error(err))
	}
	fmt.Printf("Queue length: %d\n", length)

	// Pop from queue (blocking with timeout)
	var job Job
	err = queue.PopJSON(ctx, "jobs", 5*time.Second, &job)
	if err != nil {
		wirekit.Debug("queue empty or error", zap.Error(err))
	} else {
		fmt.Printf("Popped job: %+v\n", job)
	}
}

func main() {
	ctx := context.Background()

	wirekit.Log(wirekit.Zap).WithLevel("info").Init()

	RedisClient(ctx)
	RedisCache(ctx)
	RedisPubSub(ctx)
	RedisQueue(ctx)

	wirekit.Info("cache example completed")
}
