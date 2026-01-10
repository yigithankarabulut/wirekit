// Package mongo provides MongoDB connection builder.
package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// Builder builds a MongoDB client.
type Builder struct {
	uri         string
	database    string
	timeout     time.Duration
	maxPoolSize uint64
	minPoolSize uint64
}

// NewBuilder creates a new MongoDB builder with sensible defaults.
func NewBuilder() *Builder {
	return &Builder{
		timeout:     10 * time.Second,
		maxPoolSize: 100,
		minPoolSize: 10,
	}
}

// WithURI sets the MongoDB connection URI.
// Required.
func (b *Builder) WithURI(uri string) *Builder {
	b.uri = uri
	return b
}

// WithDatabase sets the default database name.
// Optional.
func (b *Builder) WithDatabase(database string) *Builder {
	b.database = database
	return b
}

// WithTimeout sets the connection timeout.
// Default: 10 seconds
func (b *Builder) WithTimeout(timeout time.Duration) *Builder {
	b.timeout = timeout
	return b
}

// WithMaxPoolSize sets the maximum connection pool size.
// Default: 100
func (b *Builder) WithMaxPoolSize(size uint64) *Builder {
	b.maxPoolSize = size
	return b
}

// WithMinPoolSize sets the minimum connection pool size.
// Default: 10
func (b *Builder) WithMinPoolSize(size uint64) *Builder {
	b.minPoolSize = size
	return b
}

// Connect establishes a connection to MongoDB.
func (b *Builder) Connect(ctx context.Context) (*mongo.Client, error) {
	if b.uri == "" {
		return nil, errors.New("wirekit: mongo URI is required")
	}

	ctx, cancel := context.WithTimeout(ctx, b.timeout)
	defer cancel()

	clientOptions := options.Client().
		ApplyURI(b.uri).
		SetConnectTimeout(b.timeout).
		SetServerSelectionTimeout(b.timeout).
		SetMaxPoolSize(b.maxPoolSize).
		SetMinPoolSize(b.minPoolSize)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("wirekit: mongo connection failed: %w", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("wirekit: mongo ping failed: %w", err)
	}

	return client, nil
}

// ConnectWithDB establishes a connection and returns a database handle.
func (b *Builder) ConnectWithDB(ctx context.Context) (*mongo.Client, *mongo.Database, error) {
	client, err := b.Connect(ctx)
	if err != nil {
		return nil, nil, err
	}

	if b.database == "" {
		return nil, nil, errors.New("wirekit: database name is required for ConnectWithDB")
	}

	db := client.Database(b.database)
	if db == nil {
		return nil, nil, errors.New("wirekit: mongo database is nil")
	}

	return client, db, nil
}
