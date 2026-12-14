package slogger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path"
	"sync"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"

	slogotel "github.com/remychantenay/slog-otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.41.0"
)

// Config holds package configuration.
type Config struct {
	Debug       bool   `long:"debug" description:"Show debug info"  env:"DEBUG"`
	Format      string `description:"Output format (default: '', means use text if DEBUG)" long:"format" env:"FORMAT" choice:"" choice:"text" choice:"json"` //lint:ignore SA5008 accepted as correct
	TimeFormat  string `description:"Time format for text output" long:"time_format" env:"TIME_FORMAT" default:"2006-01-02 15:04:05.000"`
	Destination string `description:"Log destination (default: '', means STDERR)" long:"dest" env:"DEST"`
}

// TimeDisableKey removes time from the output.
const TimeDisableKey = " "

// LogLevel controls the default logger installed by Setup.
var LogLevel = new(slog.LevelVar)

func (cfg Config) level() slog.Level {
	if cfg.Debug {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

// New creates an independent logger with a fixed level. It leaves slog.Default
// and LogLevel unchanged. Call the returned function when logging is finished.
// It closes only a file opened from cfg.Destination and is safe to call repeatedly.
func New(cfg Config, out io.Writer) (*slog.Logger, func() error, error) {
	out, file, err := openOutput(cfg, out)
	if err != nil {
		return nil, nil, err
	}
	closeLog := func() error { return nil }
	if file != nil {
		closeLog = sync.OnceValue(file.Close)
	}
	return newLogger(cfg, out, cfg.level()), closeLog, nil
}

// Only Setup and Close manage the process-wide destination.
var (
	setupMu          sync.Mutex
	closeDestination func() error
)

// Setup installs the default logger. A successful replacement closes the
// previous file opened by Setup. An open error leaves the old logger intact.
func Setup(cfg Config, out io.Writer) error {
	setupMu.Lock()
	defer setupMu.Unlock()

	out, file, err := openOutput(cfg, out)
	if err != nil {
		return err
	}
	logger := newLogger(cfg, out, LogLevel)
	LogLevel.Set(cfg.level())
	slog.SetDefault(logger)

	previous := closeDestination
	closeDestination = nil
	if file != nil {
		closeDestination = func() error {
			if slog.Default() == logger {
				slog.SetDefault(newLogger(cfg, os.Stderr, LogLevel))
			}
			return file.Close()
		}
	}
	if previous != nil {
		return previous()
	}
	return nil
}

// Close closes the file opened by Setup, if any. If that logger is still
// the default, future calls through slog.Default write to stderr.
func Close() error {
	setupMu.Lock()
	defer setupMu.Unlock()
	if closeDestination == nil {
		return nil
	}
	closeFile := closeDestination
	closeDestination = nil
	return closeFile()
}

// A non-nil file belongs to the package. A supplied writer belongs to the caller.
func openOutput(cfg Config, out io.Writer) (io.Writer, *os.File, error) {
	if out != nil {
		return out, nil, nil
	}
	if cfg.Destination == "" {
		return os.Stderr, nil, nil
	}
	file, err := os.OpenFile(cfg.Destination, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	return file, file, err
}

func newLogger(cfg Config, out io.Writer, level slog.Leveler) *slog.Logger {
	useText := cfg.Format == "text" || cfg.Format != "json" && cfg.Debug
	replaceAttr := func(groups []string, a slog.Attr) slog.Attr {
		if len(groups) != 0 {
			return a
		}
		switch a.Key {
		case slog.TimeKey:
			if a.Value.Kind() == slog.KindTime {
				if cfg.TimeFormat == TimeDisableKey {
					return slog.Attr{}
				}
				if useText && cfg.TimeFormat != "" {
					return slog.String(a.Key, a.Value.Time().Format(cfg.TimeFormat))
				}
			}
		case slog.SourceKey:
			if src, ok := a.Value.Any().(*slog.Source); ok && src != nil && src.File != "" {
				short := *src
				short.File = path.Base(src.File)
				return slog.Any(a.Key, &short)
			}
		}
		return a
	}
	opts := &slog.HandlerOptions{Level: level, AddSource: useText, ReplaceAttr: replaceAttr}
	var handler slog.Handler
	if !useText {
		handler = slog.NewJSONHandler(out, opts)
	} else if f, ok := out.(*os.File); ok && isatty.IsTerminal(f.Fd()) {
		terminal := &tint.Options{AddSource: true, Level: level, TimeFormat: cfg.TimeFormat}
		if cfg.TimeFormat == TimeDisableKey {
			terminal.ReplaceAttr = replaceAttr
		}
		handler = tint.NewHandler(out, terminal)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}
	return slog.New(slogotel.OtelHandler{Next: handler})
}

// WithScope returns a logger with a static OpenTelemetry instrumentation scope name.
func WithScope(base *slog.Logger, name string) *slog.Logger {
	if base == nil {
		base = slog.Default()
	}
	if name == "" {
		return base
	}

	return base.With(slog.String(string(semconv.OTelScopeNameKey), name))
}

// ErrAttr returns an error attribute, or an empty attribute for nil.
func ErrAttr(err error) slog.Attr {
	if err == nil {
		return slog.Attr{}
	}
	return slog.String("error", err.Error())
}

// LogLevelSet updates the application log level.
func LogLevelSet(lvl slog.Level) {
	LogLevel.Set(lvl)
}

// LogLevelSwitch switches the application log level between Debug and Info.
func LogLevelSwitch() {
	if LogLevel.Level() <= slog.LevelDebug {
		LogLevel.Set(slog.LevelInfo)
	} else {
		LogLevel.Set(slog.LevelDebug)
	}
}

type contextKey string

const loggerKey contextKey = "logger"

// NewContext returns a new context with the provided logger.
func NewContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// FromContext returns the logger from the provided context. If no logger it returns the default logger.
func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerKey).(*slog.Logger); ok {
		return logger
	}

	return slog.Default()
}
