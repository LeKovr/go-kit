package main

import (
	"context"
	"os"

	"github.com/LeKovr/go-kit/config"
)

// Config holds all config vars.
type Config struct {
	config.EnableShowVersion
	config.EnableConfigDefGen
	config.EnableConfigDump

	// ... other config options ...
}

const application = "myapp"

// The build can override version with -ldflags.
var version = "0.0-dev"

// Run passes the application result to exitFunc after cleanup.
func Run(ctx context.Context, exitFunc func(int)) {
	config.Close(run(ctx, os.Args[1:]), exitFunc)
}

func run(ctx context.Context, args []string) error {
	config.SetApplicationVersion(application, version)
	var cfg Config
	if err := config.Open(&cfg, args...); err != nil {
		return err
	}

	// Do application work here, using ctx for cancellation.
	return ctx.Err()
}
