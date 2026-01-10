// Package postgres provides PostgreSQL connection builders for different drivers.
package postgres

// Builder is the entry point for PostgreSQL connections.
type Builder struct{}

// NewBuilder creates a new PostgreSQL builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// GORM returns a GORM-based PostgreSQL builder.
func (Builder) GORM() *GORMBuilder {
	return NewGORMBuilder()
}

// PGX returns a pgx-based PostgreSQL builder.
func (Builder) PGX() *PGXBuilder {
	return NewPGXBuilder()
}

// SQL returns a database/sql based PostgreSQL builder.
func (Builder) SQL() *SQLBuilder {
	return NewSQLBuilder()
}
