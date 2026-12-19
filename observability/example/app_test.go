package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/LeKovr/go-kit/config"
)

func TestRunInvalidMode(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	os.Args = []string{application, "--mode=unknown"}
	var codes []int
	Run(t.Context(), func(code int) { codes = append(codes, code) })
	if len(codes) != 1 || codes[0] != config.ExitBadArgs {
		t.Fatalf("exit codes = %v", codes)
	}
}

func TestRunClientCanceled(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	logger := slog.Default()
	t.Cleanup(func() { slog.SetDefault(logger) })
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := run(ctx, []string{"--mode=http-client", "--client.url=http://127.0.0.1:1"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("client did not receive cancellation: %v", err)
	}
}
