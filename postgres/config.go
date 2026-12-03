package postgres

import (
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config holds PostgreSQL settings for go-kit/config. Nil pool settings preserve pgx defaults and DSN values.
type Config struct {
	DSN                   string         `description:"PostgreSQL connection string. Explicit parameters override PG* environment variables such as PGHOST, PGDATABASE and PGUSER; omitted parameters use pgx defaults when unset in the environment." env:"DSN" long:"dsn" json:"-"`
	StartupTimeout        time.Duration  `description:"Timeout for opening and checking the pool" env:"STARTUP_TIMEOUT" long:"startup_timeout" default:"10s"`
	MaxConns              *int32         `description:"Maximum connections per pool. If unset, uses pool_max_conns from DSN or the pgx default of max(4, runtime.NumCPU())." env:"MAX_CONNS" long:"max_conns"`
	MinConns              *int32         `description:"Minimum number of connections in the pool. If unset, uses pool_min_conns from DSN or the pgx default of 0." env:"MIN_CONNS" long:"min_conns"`
	MinIdleConns          *int32         `description:"Minimum number of idle connections in the pool. If unset, uses pool_min_idle_conns from DSN or the pgx default of 0." env:"MIN_IDLE_CONNS" long:"min_idle_conns"`
	MaxConnLifetime       *time.Duration `description:"Maximum connection lifetime. If unset, uses pool_max_conn_lifetime from DSN or the pgx default of 1h." env:"MAX_CONN_LIFETIME" long:"max_conn_lifetime"`
	MaxConnLifetimeJitter *time.Duration `description:"Maximum random addition to the connection lifetime. If unset, uses pool_max_conn_lifetime_jitter from DSN or the pgx default of 0s." env:"MAX_CONN_LIFETIME_JITTER" long:"max_conn_lifetime_jitter"`
	MaxConnIdleTime       *time.Duration `description:"Maximum time a connection can remain idle. If unset, uses pool_max_conn_idle_time from DSN or the pgx default of 30m." env:"MAX_CONN_IDLE_TIME" long:"max_conn_idle_time"`
	HealthCheckPeriod     *time.Duration `description:"Interval between pool health checks. If unset, uses pool_health_check_period from DSN or the pgx default of 1m." env:"HEALTH_CHECK_PERIOD" long:"health_check_period"`
	PingTimeout           *time.Duration `description:"Timeout for checking a connection on acquire. If unset, uses pool_ping_timeout from DSN or the pgx default of 0s (no additional timeout)." env:"PING_TIMEOUT" long:"ping_timeout"`
}

// poolConfig resolves driver defaults, DSN, explicit config and programmatic options in order.
func (cfg Config) poolConfig(opts []Option) (*pgxpool.Config, error) {
	pc, err := pgxpool.ParseConfig(cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("parse PostgreSQL configuration: %w", err)
	}
	override(&pc.MaxConns, cfg.MaxConns)
	override(&pc.MinConns, cfg.MinConns)
	override(&pc.MinIdleConns, cfg.MinIdleConns)
	override(&pc.MaxConnLifetime, cfg.MaxConnLifetime)
	override(&pc.MaxConnLifetimeJitter, cfg.MaxConnLifetimeJitter)
	override(&pc.MaxConnIdleTime, cfg.MaxConnIdleTime)
	override(&pc.HealthCheckPeriod, cfg.HealthCheckPeriod)
	override(&pc.PingTimeout, cfg.PingTimeout)
	for _, opt := range opts {
		opt(pc)
	}

	switch {
	case pc.MaxConns <= 0:
		return nil, errors.New("postgres: max_conns must be positive")
	case pc.MinConns < 0 || pc.MinConns > pc.MaxConns:
		return nil, errors.New("postgres: min_conns must be between zero and max_conns")
	case pc.MinIdleConns < 0 || pc.MinIdleConns > pc.MaxConns:
		return nil, errors.New("postgres: min_idle_conns must be between zero and max_conns")
	case pc.HealthCheckPeriod <= 0:
		return nil, errors.New("postgres: health_check_period must be positive")
	case pc.MaxConnLifetime < 0:
		return nil, errors.New("postgres: max_conn_lifetime must not be negative")
	case pc.MaxConnLifetimeJitter < 0:
		return nil, errors.New("postgres: max_conn_lifetime_jitter must not be negative")
	case pc.MaxConnIdleTime < 0:
		return nil, errors.New("postgres: max_conn_idle_time must not be negative")
	case pc.PingTimeout < 0:
		return nil, errors.New("postgres: ping_timeout must not be negative")
	}
	return pc, nil
}

func override[T any](dst *T, value *T) {
	if value != nil {
		*dst = *value
	}
}
