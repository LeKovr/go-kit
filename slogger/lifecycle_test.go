package slogger_test

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LeKovr/go-kit/slogger"
)

func TestNewIndependent(t *testing.T) {
	restoreDefaults(t)
	var global, local strings.Builder
	cfg := slogger.Config{Format: "json", TimeFormat: slogger.TimeDisableKey}
	if err := slogger.Setup(cfg, &global); err != nil {
		t.Fatal(err)
	}
	before := slog.Default()
	cfg.Debug = true
	logger, closeLog, err := slogger.New(cfg, &local)
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	if slog.Default() != before || slogger.LogLevel.Level() != slog.LevelInfo {
		t.Fatal("New changed the default logger or level")
	}
	slogger.LogLevelSet(slog.LevelError)
	slog.Info("filtered")
	logger.Debug("independent", slogger.ErrAttr(nil))
	if got := local.String(); got != "{\"level\":\"DEBUG\",\"msg\":\"independent\"}\n" || global.Len() != 0 {
		t.Fatalf("independent log = %q, global log = %q", got, global.String())
	}
}

// Logger.Info discards handler errors. Call Handle directly to check the file.
func requireClosed(t *testing.T, logger *slog.Logger) {
	t.Helper()
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "after close", 0)
	if err := logger.Handler().Handle(t.Context(), record); !errors.Is(err, os.ErrClosed) {
		t.Fatalf("write after close: %v", err)
	}
}

func TestNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.log")
	cfg := slogger.Config{Format: "text", TimeFormat: "fixed", Destination: path}
	for i := 0; i < 2; i++ {
		logger, closeLog, err := slogger.New(cfg, nil)
		if err != nil {
			t.Fatal(err)
		}
		logger.Info("entry")
		for j := 0; j < 2; j++ {
			if err := closeLog(); err != nil {
				t.Fatal(err)
			}
		}
		requireClosed(t, logger)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), "time=fixed level=INFO ") != 2 || strings.Contains(string(data), "\x1b") {
		t.Fatalf("expected two plain text records: %q", data)
	}
}

func TestSetupFileLifecycle(t *testing.T) {
	restoreDefaults(t)
	t.Cleanup(func() { _ = slogger.Close() })
	dir := t.TempDir()
	cfg := slogger.Config{Destination: filepath.Join(dir, "first.log")}
	if err := slogger.Setup(cfg, nil); err != nil {
		t.Fatal(err)
	}
	before := slog.Default()
	if err := slogger.Setup(slogger.Config{Destination: dir, Debug: true}, nil); err == nil {
		t.Fatal("opened a directory as log output")
	}
	if slog.Default() != before || slogger.LogLevel.Level() != slog.LevelInfo {
		t.Fatal("failed Setup changed the default logger or level")
	}
	slog.Info("still writing")
	cfg.Destination = filepath.Join(dir, "second.log")
	if err := slogger.Setup(cfg, nil); err != nil {
		t.Fatal(err)
	}
	requireClosed(t, before)
	after := slog.Default()
	for i := 0; i < 2; i++ {
		if err := slogger.Close(); err != nil {
			t.Fatal(err)
		}
	}
	requireClosed(t, after)
	if slog.Default() == after {
		t.Fatal("default logger still points to the closed file")
	}
	data, err := os.ReadFile(filepath.Join(dir, "first.log"))
	if err != nil || !strings.Contains(string(data), "still writing") {
		t.Fatalf("previous output: %q, %v", data, err)
	}
}

func TestCallerOwnsWriter(t *testing.T) {
	restoreDefaults(t)
	out, err := os.CreateTemp(t.TempDir(), "output")
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	cfg := slogger.Config{Destination: t.TempDir()}
	_, closeLog, err := slogger.New(cfg, out)
	if err != nil {
		t.Fatal(err)
	}
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	if err := slogger.Setup(cfg, out); err != nil {
		t.Fatal(err)
	}
	if err := slogger.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(out, "still open"); err != nil {
		t.Fatal(err)
	}
}
