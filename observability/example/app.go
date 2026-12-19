package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/LeKovr/go-kit/config"
	"github.com/LeKovr/go-kit/observability"
	"github.com/LeKovr/go-kit/server"
	httpserver "github.com/LeKovr/go-kit/server/http"
	"github.com/LeKovr/go-kit/slogger"
)

// Config holds all config vars.
type Config struct {
	Mode string `long:"mode" default:"http-gateway" choice:"http-gateway" choice:"http-client" choice:"grpc-server" choice:"nats-worker" description:"Example mode: http-gateway, http-client, grpc-server or nats-worker" env:"MODE"`

	HTTP          httpserver.Config    `group:"HTTP Options" namespace:"http" env-namespace:"HTTP"`
	Server        server.Config        `group:"Server Options" namespace:"server" env-namespace:"SERVER"`
	GRPC          GRPCConfig           `group:"gRPC Options" namespace:"grpc" env-namespace:"GRPC"`
	NATS          NATSConfig           `group:"NATS Options" namespace:"nats" env-namespace:"NATS"`
	DB            DBConfig             `group:"Database Options" namespace:"db" env-namespace:"DB"`
	Client        ClientConfig         `group:"Client Options" namespace:"client" env-namespace:"CLIENT"`
	Logger        slogger.Config       `group:"Logging Options" namespace:"log" env-namespace:"LOG"`
	Observability observability.Config `group:"OpenTelemetry Options" namespace:"otel" env-namespace:"OTEL"`

	config.EnableShowVersion
	config.EnableConfigDefGen
	config.EnableConfigDump
}

const application = "observability-example"

var version = "0.0-dev"

func serviceName(mode string) string {
	return application + "-" + mode
}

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

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	obs, err := observability.New(ctx, cfg.Observability, serviceName(cfg.Mode), version)
	if err != nil {
		return err
	}
	defer func() {
		err = errors.Join(err, obs.Shutdown(context.WithoutCancel(ctx)))
	}()

	switch cfg.Mode {
	case "http-gateway":
		return runServer(ctx, cfg, obs)
	case "grpc-server":
		return runGRPCServer(ctx, cfg, obs)
	case "nats-worker":
		return runNATSWorker(ctx, cfg, obs)
	case "http-client":
		return runClient(ctx, cfg.Client, obs)
	default:
		return fmt.Errorf("unsupported mode %q", cfg.Mode)
	}
}
