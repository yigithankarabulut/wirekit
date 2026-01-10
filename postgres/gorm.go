package postgres

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// GORMBuilder builds a GORM PostgreSQL connection.
type GORMBuilder struct {
	dsn             string
	maxOpenConns    int
	maxIdleConns    int
	connMaxLifetime time.Duration
	prepareStmt     bool
}

// NewGORMBuilder creates a new GORM builder with sensible defaults.
func NewGORMBuilder() *GORMBuilder {
	return &GORMBuilder{
		maxOpenConns:    100,
		maxIdleConns:    10,
		connMaxLifetime: 10 * time.Minute,
		prepareStmt:     false,
	}
}

// WithDSN sets the database connection string.
// Required.
func (b *GORMBuilder) WithDSN(dsn string) *GORMBuilder {
	b.dsn = dsn
	return b
}

// WithMaxOpenConns sets the maximum number of open connections.
// Default: 100
func (b *GORMBuilder) WithMaxOpenConns(n int) *GORMBuilder {
	b.maxOpenConns = n
	return b
}

// WithMaxIdleConns sets the maximum number of idle connections.
// Default: 10
func (b *GORMBuilder) WithMaxIdleConns(n int) *GORMBuilder {
	b.maxIdleConns = n
	return b
}

// WithConnMaxLifetime sets the maximum connection lifetime.
// Default: 10 minutes
func (b *GORMBuilder) WithConnMaxLifetime(d time.Duration) *GORMBuilder {
	b.connMaxLifetime = d
	return b
}

// WithPrepareStmt enables prepared statement mode.
// Default: false
func (b *GORMBuilder) WithPrepareStmt(enabled bool) *GORMBuilder {
	b.prepareStmt = enabled
	return b
}

// Connect establishes a connection to PostgreSQL using GORM.
func (b *GORMBuilder) Connect() (*gorm.DB, error) {
	if b.dsn == "" {
		return nil, errors.New("wirekit: postgres DSN is required")
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  b.dsn,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		PrepareStmt: b.prepareStmt,
	})
	if err != nil {
		return nil, fmt.Errorf("wirekit: postgres connection failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("wirekit: failed to get sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(b.maxOpenConns)
	sqlDB.SetMaxIdleConns(b.maxIdleConns)
	sqlDB.SetConnMaxLifetime(b.connMaxLifetime)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("wirekit: postgres ping failed: %w", err)
	}

	return db, nil
}
