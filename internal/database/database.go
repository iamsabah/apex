// Package database establishes a connection with PostgreSQL
// database and provides other functionalities required for
// storing and retrieving data for the application services
package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Store wraps the *pgxpool.Pool
type Store struct {
	pool *pgxpool.Pool
}

// Open establishes a new connection pool with PostgreSQL
func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, err
	}

	return &Store{
		pool: pool,
	}, nil
}

// Close closes the connection pool
func (s *Store) Close() {
	s.pool.Close()
}
