package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestIsExpectedShutdown(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, true},
		{"context.Canceled", context.Canceled, true},
		{"context.DeadlineExceeded", context.DeadlineExceeded, true},
		{"net.ErrClosed", net.ErrClosed, true},
		{"http.ErrServerClosed", http.ErrServerClosed, true},
		{"cmux closed", errors.New("use of closed network connection"), true},
		{"grpc stopped", errors.New("gRPC serve: server stopped"), true},
		{"wrapped grpc stopped", fmt.Errorf("gRPC serve: %w", errors.New("grpc: the server has been stopped")), true},
		{"wrapped context.Canceled", fmt.Errorf("worker 0: %w", context.Canceled), true},
		{"joined errors", errors.Join(context.Canceled, net.ErrClosed), true},
		{"joined mixed", errors.Join(context.Canceled, errors.New("real failure")), false},
		{"wrapped join", fmt.Errorf("worker: %w", errors.Join(context.Canceled, net.ErrClosed)), true},
		{"wrapped mixed join", fmt.Errorf("worker: %w", errors.Join(net.ErrClosed, errors.New("flush failed"))), false},
		{"nested multiple wraps", fmt.Errorf("stop: %w", fmt.Errorf("%w and %w", errors.New("flush failed"), http.ErrServerClosed)), false},
		{"wrapped mixed messages", fmt.Errorf("stop: %w", errors.Join(errors.New("gRPC serve: server stopped"), errors.New("flush failed"))), false},
		{"real failure", errors.New("connection refused"), false},
		{"wrapped real failure", fmt.Errorf("serve: %w", errors.New("connection refused")), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsExpectedShutdown(tt.err)
			if got != tt.want {
				t.Errorf("IsExpectedShutdown(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestIsExpectedShutdownPreservesWorkerFailure(t *testing.T) {
	failure := errors.New("flush failed")
	err := New(Config{GracePeriod: time.Second}).Run(t.Context(), func(context.Context) error {
		return errors.Join(context.Canceled, failure)
	})
	if !errors.Is(err, failure) || IsExpectedShutdown(err) {
		t.Fatalf("worker failure classified as normal shutdown or lost: %v", err)
	}
}
