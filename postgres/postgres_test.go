package postgres_test

import (
	"context"
	"errors"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/LeKovr/go-kit/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/tracelog"
)

const testDSN = "host=127.0.0.1 user=test dbname=test sslmode=disable"

func TestOpenFailure(t *testing.T) {
	rejected := errors.New("connection rejected")
	reject := func(cfg *pgxpool.Config) {
		cfg.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return rejected }
	}
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	expired, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()

	for _, tt := range []struct {
		name    string
		ctx     context.Context
		timeout time.Duration
		want    error
	}{
		{"connection error", t.Context(), 0, rejected},
		{"canceled parent", canceled, 0, context.Canceled},
		{"earlier parent deadline", expired, time.Hour, context.DeadlineExceeded},
		{"startup deadline", t.Context(), time.Nanosecond, context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pool, err := postgres.Open(tt.ctx, postgres.Config{DSN: testDSN, StartupTimeout: tt.timeout}, reject)
			if pool != nil {
				pool.Close()
				t.Fatal("failed startup returned a pool")
			}
			if !errors.Is(err, tt.want) {
				t.Fatalf("Open error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestOpenDeadlineWithBlockedWarmup(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	warming := make(chan struct{})
	result := make(chan error, 1)
	go func() {
		_, err := postgres.Open(t.Context(), postgres.Config{
			DSN: testDSN + " pool_min_conns=1 pool_max_conns=2", StartupTimeout: 100 * time.Millisecond,
		}, postgres.WithTracer(&acquireMarker{}), func(pc *pgxpool.Config) {
			pc.BeforeConnect = func(ctx context.Context, _ *pgx.ConnConfig) error {
				if ctx.Value(acquireKey{}) == nil {
					close(warming)
				}
				<-release
				return errors.New("connection stopped")
			}
		})
		result <- err
	}()
	select {
	case <-warming:
	case <-time.After(2 * time.Second):
		t.Fatal("background connection did not start")
	}
	select {
	case err := <-result:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("Open error = %v, want deadline exceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Open waited for the blocked background connection after its deadline")
	}
}

func TestOpenInvalidConfig(t *testing.T) {
	for _, cfg := range []postgres.Config{
		{DSN: testDSN, StartupTimeout: -time.Second},
		{DSN: "not-a-connection-string"},
	} {
		pool, err := postgres.Open(t.Context(), cfg, func(*pgxpool.Config) {
			t.Fatal("invalid configuration reached pool setup")
		})
		if pool != nil || err == nil {
			t.Fatal("invalid configuration must fail before connecting")
		}
	}
}

func TestOpenPreservesDSNPoolSettings(t *testing.T) {
	cfg := postgres.Config{DSN: testDSN + " pool_max_conns=12 pool_min_conns=2 pool_max_conn_lifetime_jitter=4s pool_ping_timeout=500ms"}
	rejected := errors.New("stop before connecting")
	_, err := postgres.Open(t.Context(), cfg, func(pc *pgxpool.Config) {
		if pc.PingTimeout != 500*time.Millisecond {
			t.Errorf("DSN ping timeout = %v, want 500ms", pc.PingTimeout)
		}
		if pc.MaxConns != 12 || pc.MinConns != 2 || pc.MaxConnLifetimeJitter != 4*time.Second {
			t.Errorf("DSN pool settings: max=%d min=%d jitter=%v", pc.MaxConns, pc.MinConns, pc.MaxConnLifetimeJitter)
		}
		pc.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return rejected }
	})
	if !errors.Is(err, rejected) {
		t.Fatalf("Open error = %v, want %v", err, rejected)
	}
}

func TestOpenInvalidPoolConfig(t *testing.T) {
	zeroCount, negativeCount, two := int32(0), int32(-1), int32(2)
	zeroDuration, negativeDuration := time.Duration(0), -time.Second
	for _, tt := range []struct {
		name string
		cfg  postgres.Config
	}{
		{"zero maximum", postgres.Config{MaxConns: &zeroCount}},
		{"negative minimum", postgres.Config{MinConns: &negativeCount}},
		{"negative idle minimum", postgres.Config{MinIdleConns: &negativeCount}},
		{"minimum above DSN maximum", postgres.Config{MinConns: &two}},
		{"idle minimum above DSN maximum", postgres.Config{MinIdleConns: &two}},
		{"negative lifetime", postgres.Config{MaxConnLifetime: &negativeDuration}},
		{"negative jitter", postgres.Config{MaxConnLifetimeJitter: &negativeDuration}},
		{"negative idle time", postgres.Config{MaxConnIdleTime: &negativeDuration}},
		{"zero check period", postgres.Config{HealthCheckPeriod: &zeroDuration}},
		{"negative ping timeout", postgres.Config{PingTimeout: &negativeDuration}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cfg := tt.cfg
			cfg.DSN = testDSN + " pool_max_conns=1"
			rejected := errors.New("invalid config reached BeforeConnect")
			pool, err := postgres.Open(t.Context(), cfg, func(pc *pgxpool.Config) {
				pc.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return rejected }
			})
			if pool != nil || err == nil || errors.Is(err, rejected) {
				t.Fatalf("Open returned pool=%v, err=%v; want a config error", pool != nil, err)
			}
		})
	}
}

// Capture the context seen by the startup Ping, before any connection is opened.
type startupTracer struct {
	tracelog.TraceLog
	deadline time.Time
}

func (tr *startupTracer) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireStartData) context.Context {
	tr.deadline, _ = ctx.Deadline()
	return tr.TraceLog.TraceAcquireStart(ctx, pool, data)
}

func TestOpenDefaultStartupDeadline(t *testing.T) {
	tracer := &startupTracer{}
	rejected := errors.New("stop before connecting")
	start := time.Now()
	_, err := postgres.Open(t.Context(), postgres.Config{DSN: testDSN}, postgres.WithTracer(tracer), func(cfg *pgxpool.Config) {
		cfg.BeforeConnect = func(context.Context, *pgx.ConnConfig) error { return rejected }
	})
	end := time.Now()
	if !errors.Is(err, rejected) {
		t.Fatal(err)
	}
	if tracer.deadline.Before(start.Add(10*time.Second)) || tracer.deadline.After(end.Add(10*time.Second)) {
		t.Fatalf("startup Ping deadline = %v, want 10s after Open began", tracer.deadline)
	}
}

func TestOpenPostgreSQL(t *testing.T) {
	dsn := os.Getenv("PGX_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGX_TEST_DSN to run PostgreSQL integration tests")
	}
	for _, failPing := range []bool{false, true} {
		name := "success"
		if failPing {
			name = "ping failure closes pool"
		}
		t.Run(name, func(t *testing.T) {
			var connected, closed atomic.Int32
			rejected := errors.New("connection preparation rejected")
			configure := func(cfg *pgxpool.Config) {
				cfg.MaxConns, cfg.MinConns, cfg.MinIdleConns = 1, 0, 0
				cfg.ConnConfig.RuntimeParams["application_name"] = "go-kit-postgres-test"
				cfg.AfterConnect = func(context.Context, *pgx.Conn) error {
					connected.Add(1)
					return nil
				}
				cfg.BeforeClose = func(*pgx.Conn) { closed.Add(1) }
				if failPing {
					// Keep the connection healthy and idle so only Open's cleanup closes it.
					cfg.PrepareConn = func(context.Context, *pgx.Conn) (bool, error) {
						return true, rejected
					}
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			maxConns := int32(4)
			pool, err := postgres.Open(ctx, postgres.Config{DSN: dsn, MaxConns: &maxConns}, configure)
			if pool != nil {
				t.Cleanup(pool.Close)
			}
			if failPing {
				if pool != nil || !errors.Is(err, rejected) {
					t.Fatalf("Open = (%v, %v), want (nil, rejected)", pool, err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if connected.Load() != 1 {
					t.Fatal("Open returned without establishing a connection")
				}
				cancel()
				queryCtx, stop := context.WithTimeout(t.Context(), 5*time.Second)
				defer stop()
				var app string
				if err := pool.QueryRow(queryCtx, "SHOW application_name").Scan(&app); err != nil {
					t.Fatalf("pool unusable after startup context cancellation: %v", err)
				}
				if app != "go-kit-postgres-test" || pool.Config().MaxConns != 1 {
					t.Fatalf("custom configuration lost: application_name=%q, MaxConns=%d", app, pool.Config().MaxConns)
				}
				pool.Close()
			}
			if connected.Load() != 1 || closed.Load() != 1 {
				t.Fatalf("connections opened=%d, closed=%d; want 1 each", connected.Load(), closed.Load())
			}
		})
	}
}

type acquireKey struct{}

type acquireMarker struct{ tracelog.TraceLog }

func (m *acquireMarker) TraceAcquireStart(ctx context.Context, pool *pgxpool.Pool, data pgxpool.TraceAcquireStartData) context.Context {
	ctx = m.TraceLog.TraceAcquireStart(ctx, pool, data)
	return context.WithValue(ctx, acquireKey{}, true)
}

func TestOpenFinishesPoolWarmup(t *testing.T) {
	dsn := os.Getenv("PGX_TEST_DSN")
	if dsn == "" {
		t.Skip("set PGX_TEST_DSN to run PostgreSQL integration tests")
	}
	release := make(chan struct{})
	// Give the startup Ping its own slot. Hold background connects until Open returns.
	cfg := func(pc *pgxpool.Config) {
		pc.MinConns, pc.MaxConns = 2, 3
		pc.HealthCheckPeriod = time.Hour
		pc.BeforeConnect = func(ctx context.Context, _ *pgx.ConnConfig) error {
			if ctx.Value(acquireKey{}) == nil {
				select {
				case <-release:
				case <-ctx.Done():
				}
			}
			return ctx.Err()
		}
	}
	pool, err := postgres.Open(t.Context(), postgres.Config{DSN: dsn}, postgres.WithTracer(&acquireMarker{}), cfg)
	close(release)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	timeout := time.After(5 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for pool.Stat().IdleConns() < 2 {
		select {
		case <-timeout:
			t.Fatalf("warmup left %d idle connections, want at least 2", pool.Stat().IdleConns())
		case <-ticker.C:
		}
	}
}
