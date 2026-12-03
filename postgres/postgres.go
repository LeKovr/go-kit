// Package postgres opens PostgreSQL connection pools and verifies connectivity.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Option configures pgx after DSN parsing and before the first connection.
type Option func(*pgxpool.Config)

// WithTracer sets the tracer used by pgx connections and the pool.
func WithTracer(tracer pgx.QueryTracer) Option {
	return func(cfg *pgxpool.Config) { cfg.ConnConfig.Tracer = tracer }
}

// Open creates a pool and verifies connectivity within the startup deadline.
// The caller owns the returned pool and must close it after its users stop.
func Open(ctx context.Context, cfg Config, opts ...Option) (*pgxpool.Pool, error) {
	if cfg.StartupTimeout < 0 {
		return nil, errors.New("postgres: startup timeout must not be negative")
	}
	if cfg.StartupTimeout == 0 {
		cfg.StartupTimeout = 10 * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, cfg.StartupTimeout)
	defer cancel()

	poolCfg, err := cfg.poolConfig(opts)
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		// Close waits for in-flight warmup connections even after the startup deadline.
		closed := make(chan struct{})
		go func() {
			pool.Close()
			close(closed)
		}()
		select {
		case <-closed:
		case <-ctx.Done():
		}

		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return pool, nil
}
