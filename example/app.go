package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"sync"

	"github.com/LeKovr/go-kit/config"
	"github.com/LeKovr/go-kit/observability"
	"github.com/LeKovr/go-kit/server"
	grpcserver "github.com/LeKovr/go-kit/server/grpc"
	httpserver "github.com/LeKovr/go-kit/server/http"
	"github.com/LeKovr/go-kit/slogger"
	"github.com/LeKovr/go-kit/ver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// Config holds all config vars.
type Config struct {
	Root string `default:""      description:"Static files root directory"                                 env:"ROOT"        long:"root"`

	Logger slogger.Config    `env-namespace:"LOG" group:"Logging Options"      namespace:"log"`
	HTTP   httpserver.Config `env-namespace:"HTTP" group:"HTTP Options"       namespace:"http"`
	GRPC   grpcserver.Config `env-namespace:"GRPC" group:"gRPC Options" namespace:"grpc"`
	Server server.Config     `env-namespace:"SERVER" group:"Server Options" namespace:"server"`

	Observability observability.Config `env-namespace:"OTEL" group:"OpenTelemetry Options" namespace:"otel"`

	config.EnableShowVersion
	config.EnableConfigDefGen
	config.EnableConfigDump
}

const application = "myapp"

var (
	// App version, actual value will be set at build time.
	version = "0.0-dev"

	// Set at build time to enable release checks.
	repo string
)

// Run passes the application result to exitFunc after cleanup.
func Run(ctx context.Context, exitFunc func(int)) {
	config.Close(run(ctx, os.Args[1:]), exitFunc)
}

func run(ctx context.Context, args []string) (err error) {
	config.SetApplicationVersion(application, version)
	var cfg Config
	if err := config.Open(&cfg, args...); err != nil {
		return err
	}

	if err := slogger.Setup(cfg.Logger, nil); err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, slogger.Close())
	}()
	slog.InfoContext(ctx, application, "version", version)

	obs, err := observability.New(ctx, cfg.Observability, application, version)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, obs.Shutdown(context.WithoutCancel(ctx)))
	}()

	if repo != "" {
		checkCtx, cancel := context.WithCancel(ctx)
		var checks sync.WaitGroup
		checks.Go(func() { _, _ = ver.CheckContext(checkCtx, repo, version) })
		defer func() {
			cancel()
			checks.Wait()
		}()
	}

	/* go-kit/server/http  */

	// static pages server
	hfs := os.DirFS(cfg.Root)
	httpSrv := httpserver.New(cfg.HTTP).WithStatic(hfs).WithVersion(version)
	httpSrv.Use(obs.HTTPMiddleware())
	httpSrv.ServeMux().HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte("ok\n")); err != nil {
			slog.ErrorContext(r.Context(), "Write health response", "err", err)
		}
	})

	/* go-kit/server/grpc  */

	grpcSrv := grpcserver.New(cfg.GRPC, grpc.StatsHandler(obs.GRPCServerHandler()))
	healthSrv := health.NewServer()
	healthSrv.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(grpcSrv.Server(), healthSrv)

	/* go-kit/server  */

	srv := server.New(cfg.Server).WithShutdown(httpSrv.Shutdown, grpcSrv.Shutdown)
	return srv.Run(ctx, httpSrv.Run, grpcSrv.Run)
}
