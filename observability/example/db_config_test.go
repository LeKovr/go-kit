package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/LeKovr/go-kit/config"
	"github.com/LeKovr/go-kit/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDBConfig(t *testing.T) {
	t.Setenv("PGHOST", "pg-from-env")
	t.Setenv("PGDATABASE", "main")
	t.Setenv("PGUSER", "worker")
	t.Setenv("PGSERVICE", "")
	for _, tt := range []struct {
		name, dsn, arg, database string
	}{
		{"environment only", "", "--", "main"},
		{"partial DSN", "dbname=reports", "--", "reports"},
		{"CLI overrides ENV", "dbname=reports", "--db.dsn=dbname=archive", "archive"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DB_DSN", tt.dsn)
			var cfg Config
			if err := config.Open(&cfg, tt.arg); err != nil {
				t.Fatal(err)
			}
			pc, err := pgxpool.ParseConfig(cfg.DB.DSN)
			if err != nil {
				t.Fatal(err)
			}
			c := pc.ConnConfig
			if c.Database != tt.database || c.Host != "pg-from-env" || c.User != "worker" {
				t.Errorf("got database=%q host=%q user=%q", c.Database, c.Host, c.User)
			}
		})
	}
}

func TestDBPoolSettings(t *testing.T) {
	t.Setenv("DB_DSN", "host=localhost dbname=test sslmode=disable pool_max_conns=12 pool_min_conns=3 pool_min_idle_conns=2 pool_max_conn_lifetime_jitter=4s pool_ping_timeout=500ms")
	t.Setenv("DB_MAX_CONNS", "10")
	t.Setenv("DB_MIN_CONNS", "0")
	t.Setenv("DB_MIN_IDLE_CONNS", "1")
	t.Setenv("DB_MAX_CONN_LIFETIME", "2h")
	t.Setenv("DB_MAX_CONN_LIFETIME_JITTER", "0s")
	t.Setenv("DB_MAX_CONN_IDLE_TIME", "3m")
	t.Setenv("DB_HEALTH_CHECK_PERIOD", "9s")
	t.Setenv("DB_PING_TIMEOUT", "0s")
	for _, tt := range []struct {
		name string
		args []string
		want time.Duration
	}{
		{"explicit zero from ENV", []string{"--db.max_conns=7"}, 0},
		{"positive override from CLI", []string{"--db.max_conns=7", "--db.ping_timeout=250ms"}, 250 * time.Millisecond},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var cfg Config
			if err := config.Open(&cfg, tt.args...); err != nil {
				t.Fatal(err)
			}
			rejected := errors.New("stop before connecting")
			_, err := postgres.Open(t.Context(), cfg.DB.Config, func(pc *pgxpool.Config) {
				if pc.MaxConns != 7 || pc.MinConns != 0 || pc.MinIdleConns != 1 {
					t.Errorf("connection limits: max=%d min=%d idle min=%d", pc.MaxConns, pc.MinConns, pc.MinIdleConns)
				}
				if pc.MaxConnLifetime != 2*time.Hour || pc.MaxConnLifetimeJitter != 0 || pc.MaxConnIdleTime != 3*time.Minute {
					t.Errorf("connection lifetimes: max=%v jitter=%v idle=%v", pc.MaxConnLifetime, pc.MaxConnLifetimeJitter, pc.MaxConnIdleTime)
				}
				if pc.HealthCheckPeriod != 9*time.Second || pc.PingTimeout != tt.want {
					t.Errorf("health check: period=%v ping timeout=%v", pc.HealthCheckPeriod, pc.PingTimeout)
				}
				pc.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return rejected }
			})
			if !errors.Is(err, rejected) {
				t.Fatalf("Open error = %v, want %v", err, rejected)
			}
		})
	}
}
