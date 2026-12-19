package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/LeKovr/go-kit/config"
)

func TestRunVersion(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	os.Args = []string{application, "--version"}
	var codes []int
	Run(t.Context(), func(code int) { codes = append(codes, code) })
	if len(codes) != 1 || codes[0] != config.ExitNormal {
		t.Fatalf("exit codes = %v", codes)
	}
}

type versionTransport func(*http.Request) (*http.Response, error)

func (f versionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestRunCancelsVersionCheckOnStartupFailure(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	originalClient, originalRepo, logger := http.DefaultClient, repo, slog.Default()
	t.Cleanup(func() {
		http.DefaultClient, repo = originalClient, originalRepo
		slog.SetDefault(logger)
	})
	repo = "https://example.invalid"
	type key struct{}
	ctx := context.WithValue(t.Context(), key{}, "parent")
	checked := make(chan struct{})
	http.DefaultClient = &http.Client{Transport: versionTransport(func(req *http.Request) (*http.Response, error) {
		if req.Context().Value(key{}) != "parent" {
			t.Error("version check lost the parent context")
		}
		select {
		case <-req.Context().Done():
		case <-time.After(3 * time.Second):
			t.Error("version check was not canceled")
		}
		close(checked)
		return nil, context.Canceled
	})}

	err := run(ctx, []string{"--server.grace=-1s"})
	if err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("expected server startup failure, got %v", err)
	}
	select {
	case <-checked:
	default:
		t.Fatal("run returned before the version check finished")
	}
}
