package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultMaxConns        = 100
	defaultMinConns        = 10
	defaultMaxConnLifetime = 10 * time.Minute
	defaultMaxConnIdleTime = 5 * time.Minute
)

// PGXBuilder builds a pgx PostgreSQL connection pool.
type PGXBuilder struct {
	dsn             string
	maxConns        int32
	minConns        int32
	maxConnLifetime time.Duration
	maxConnIdleTime time.Duration
}

// NewPGXBuilder creates a new PGX builder with sensible defaults.
func NewPGXBuilder() *PGXBuilder {
	return &PGXBuilder{
		maxConns:        defaultMaxConns,
		minConns:        defaultMinConns,
		maxConnLifetime: defaultMaxConnLifetime,
		maxConnIdleTime: defaultMaxConnIdleTime,
	}
}

// WithDSN sets the database connection string.
// Required.
func (b *PGXBuilder) WithDSN(dsn string) *PGXBuilder {
	b.dsn = dsn
	return b
}

// WithMaxConns sets the maximum number of connections.
// Default: 100
func (b *PGXBuilder) WithMaxConns(n int32) *PGXBuilder {
	b.maxConns = n
	return b
}

// WithMinConns sets the minimum number of connections.
// Default: 10
func (b *PGXBuilder) WithMinConns(n int32) *PGXBuilder {
	b.minConns = n
	return b
}

// WithMaxConnLifetime sets the maximum connection lifetime.
// Default: 10 minutes
func (b *PGXBuilder) WithMaxConnLifetime(d time.Duration) *PGXBuilder {
	b.maxConnLifetime = d
	return b
}

// WithMaxConnIdleTime sets the maximum connection idle time.
// Default: 5 minutes
func (b *PGXBuilder) WithMaxConnIdleTime(d time.Duration) *PGXBuilder {
	b.maxConnIdleTime = d
	return b
}

// Connect establishes a connection pool to PostgreSQL using pgx.
func (b *PGXBuilder) Connect(ctx context.Context) (*pgxpool.Pool, error) {
	if b.dsn == "" {
		return nil, errors.New("wirekit: postgres DSN is required")
	}

	config, err := pgxpool.ParseConfig(b.dsn)
	if err != nil {
		return nil, fmt.Errorf("wirekit: failed to parse DSN: %w", err)
	}

	config.MaxConns = b.maxConns
	config.MinConns = b.minConns
	config.MaxConnLifetime = b.maxConnLifetime
	config.MaxConnIdleTime = b.maxConnIdleTime

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("wirekit: postgres connection failed: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("wirekit: postgres ping failed: %w", err)
	}

	return pool, nil
}
