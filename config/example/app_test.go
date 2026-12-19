package main

import (
	"context"
	"os"
	"testing"

	"github.com/LeKovr/go-kit/config"
	"github.com/stretchr/testify/require"
)

func TestRun(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	for _, tt := range []struct {
		arg  string
		code int
	}{
		{"", config.ExitNormal},
		{"--version", config.ExitNormal},
		{"--config_gen=md", config.ExitNormal},
		{"--help", config.ExitHelp},
		{"--unknown", config.ExitBadArgs},
	} {
		os.Args = []string{application}
		if tt.arg != "" {
			os.Args = append(os.Args, tt.arg)
		}
		var codes []int
		Run(t.Context(), func(code int) { codes = append(codes, code) })
		require.Equal(t, []int{tt.code}, codes, tt.arg)
	}
}

func TestRunCanceled(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	require.ErrorIs(t, run(ctx, []string{}), context.Canceled)
}

type panicContext struct{ context.Context }

func (panicContext) Err() error { panic("application panic") }

func TestPanicDoesNotExit(t *testing.T) {
	t.Setenv("CONFIG_GEN", "")
	t.Setenv("CONFIG_DUMP", "")
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	os.Args = []string{application}
	var exited bool
	require.PanicsWithValue(t, "application panic", func() {
		Run(panicContext{t.Context()}, func(int) { exited = true })
	})
	require.False(t, exited, "a deferred os.Exit would suppress the panic")
}
