package slogger_test

import (
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/LeKovr/go-kit/slogger"
)

func restoreDefaults(t *testing.T) {
	t.Helper()
	previous, level := slog.Default(), slogger.LogLevel.Level()
	t.Cleanup(func() {
		slog.SetDefault(previous)
		slogger.LogLevelSet(level)
	})
}

func TestSourceAttribute(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			restoreDefaults(t)
			var out strings.Builder
			if err := slogger.Setup(slogger.Config{Format: format, TimeFormat: slogger.TimeDisableKey}, &out); err != nil {
				t.Fatal(err)
			}
			slog.Info("event", "source", "api")
			slog.Default().WithGroup("request").With("source", "worker").Info("done")
			for _, value := range []string{"api", "worker"} {
				if !strings.Contains(out.String(), value) {
					t.Errorf("missing %q in %q", value, out.String())
				}
			}
		})
	}
}

func TestTimeFormatText(t *testing.T) {
	restoreDefaults(t)
	var out strings.Builder
	if err := slogger.Setup(slogger.Config{Format: "text", TimeFormat: "15:04"}, &out); err != nil {
		t.Fatal(err)
	}
	record := slog.NewRecord(time.Date(2026, 12, 14, 9, 15, 30, 0, time.UTC), slog.LevelInfo, "event", 0)
	if err := slog.Default().Handler().Handle(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "time=09:15 ") {
		t.Fatalf("custom time format ignored: %s", out.String())
	}
}

func TestJSONTimeAndSource(t *testing.T) {
	var out strings.Builder
	logger, closeLog, err := slogger.New(slogger.Config{Format: "json", TimeFormat: "15:04"}, &out)
	if err != nil {
		t.Fatal(err)
	}
	defer closeLog()
	when := time.Date(2026, 12, 14, 9, 15, 30, 0, time.UTC)
	src := &slog.Source{File: "dir/main.go", Line: 17}
	record := slog.NewRecord(when, slog.LevelInfo, "event", 0)
	record.AddAttrs(slog.Any("source", src))
	if err := logger.Handler().Handle(t.Context(), record); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), when.Format(time.RFC3339)) || src.File != "dir/main.go" {
		t.Fatalf("unexpected JSON timestamp or modified caller's source: %s, %+v", out.String(), src)
	}
}

func TestSwitchFromOtherLevels(t *testing.T) {
	restoreDefaults(t)
	for _, level := range []slog.Level{slog.LevelWarn, slog.LevelError, 2} {
		slogger.LogLevelSet(level)
		slogger.LogLevelSwitch()
		if got := slogger.LogLevel.Level(); got != slog.LevelDebug {
			t.Errorf("switch from %v: got %v, want DEBUG", level, got)
		}
		slogger.LogLevelSwitch()
		if got := slogger.LogLevel.Level(); got != slog.LevelInfo {
			t.Errorf("second switch: got %v, want INFO", got)
		}
	}
}

func TestErrAttr(t *testing.T) {
	if got := slogger.ErrAttr(errors.New("failed")); !got.Equal(slog.String("error", "failed")) {
		t.Errorf("ErrAttr: %v", got)
	}
	if got := slogger.ErrAttr(nil); !got.Equal(slog.Attr{}) {
		t.Errorf("ErrAttr(nil): %v", got)
	}
}
