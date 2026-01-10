package postgres

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	defaultMaxOpenConns    = 100
	defaultMaxIdleConns    = 10
	defaultConnMaxLifetime = 10 * time.Minute
	defaultConnMaxIdleTime = 5 * time.Minute
)

// SQLBuilder builds a database/sql PostgreSQL connection.
type SQLBuilder struct {
	dsn             string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	connMaxIdleTime time.Duration
}

// NewSQLBuilder creates a new SQL builder with sensible defaults.
func NewSQLBuilder() *SQLBuilder {
	return &SQLBuilder{
		maxOpenConns:    defaultMaxOpenConns,
		maxIdleConns:    defaultMaxIdleConns,
		connMaxLifetime: defaultConnMaxLifetime,
		connMaxIdleTime: defaultConnMaxIdleTime,
	}
}

// WithDSN sets the database connection string.
// Required.
func (b *SQLBuilder) WithDSN(dsn string) *SQLBuilder {
	b.dsn = dsn
	return b
}

// WithMaxOpenConns sets the maximum number of open connections.
// Default: 100
func (b *SQLBuilder) WithMaxOpenConns(n int) *SQLBuilder {
	b.maxOpenConns = n
	return b
}

// WithMaxIdleConns sets the maximum number of idle connections.
// Default: 10
func (b *SQLBuilder) WithMaxIdleConns(n int) *SQLBuilder {
	b.maxIdleConns = n
	return b
}

// WithConnMaxLifetime sets the maximum connection lifetime.
// Default: 10 minutes
func (b *SQLBuilder) WithConnMaxLifetime(d time.Duration) *SQLBuilder {
	b.connMaxLifetime = d
	return b
}

// WithConnMaxIdleTime sets the maximum connection idle time.
// Default: 5 minutes
func (b *SQLBuilder) WithConnMaxIdleTime(d time.Duration) *SQLBuilder {
	b.connMaxIdleTime = d
	return b
}

// Connect establishes a connection to PostgreSQL using database/sql.
func (b *SQLBuilder) Connect() (*sql.DB, error) {
	if b.dsn == "" {
		return nil, errors.New("wirekit: postgres DSN is required")
	}

	db, err := sql.Open("pgx", b.dsn)
	if err != nil {
		return nil, fmt.Errorf("wirekit: postgres connection failed: %w", err)
	}

	db.SetMaxOpenConns(b.maxOpenConns)
	db.SetMaxIdleConns(b.maxIdleConns)
	db.SetConnMaxLifetime(b.connMaxLifetime)
	db.SetConnMaxIdleTime(b.connMaxIdleTime)

	if err := db.Ping(); err != nil {
		if err := db.Close(); err != nil {
			return nil, fmt.Errorf("wirekit: failed to close database: %w", err)
		}
		return nil, fmt.Errorf("wirekit: postgres ping failed: %w", err)
	}

	return db, nil
}
