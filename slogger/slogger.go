package slogger

import (
	"cmp"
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

// LogLevel controls the logger installed by Setup.
var LogLevel = new(slog.LevelVar)

var setupMu sync.Mutex
var closeDestination = noop

func noop() error { return nil }

func logLevel(debug bool) slog.Level {
	if debug {
		return slog.LevelDebug
	}
	return slog.LevelInfo
}

// New creates an independent logger. Its cleanup function closes only files
// opened by New and is safe to call repeatedly.
func New(cfg Config, out io.Writer) (*slog.Logger, func() error, error) {
	return cfg.open(out, nil)
}

// Setup replaces the default logger and closes its previous file.
// If opening the destination fails, the current logger and level stay unchanged.
func Setup(cfg Config, out io.Writer) error {
	setupMu.Lock()
	defer setupMu.Unlock()

	logger, closeLog, err := cfg.open(out, LogLevel)
	if err != nil {
		return err
	}
	LogLevel.Set(logLevel(cfg.Debug))
	slog.SetDefault(logger)
	previous := closeDestination
	closeDestination = closeLog
	return previous()
}

// Close closes the file opened by Setup and redirects its default logger to stderr.
func Close() error {
	setupMu.Lock()
	defer setupMu.Unlock()
	closeLog := closeDestination
	closeDestination = noop
	return closeLog()
}

func (cfg Config) open(out io.Writer, shared slog.Leveler) (*slog.Logger, func() error, error) {
	level := cmp.Or[slog.Leveler](shared, logLevel(cfg.Debug))
	if out != nil || cfg.Destination == "" {
		return cfg.logger(cmp.Or[io.Writer](out, os.Stderr), level), noop, nil
	}
	file, err := os.OpenFile(cfg.Destination, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return nil, nil, err
	}
	logger := cfg.logger(file, level)
	return logger, sync.OnceValue(func() error {
		if shared != nil && slog.Default() == logger {
			slog.SetDefault(cfg.logger(os.Stderr, LogLevel))
		}
		return file.Close()
	}), nil
}

func (cfg Config) logger(out io.Writer, level slog.Leveler) *slog.Logger {
	text := cfg.Format == "text" || cfg.Format != "json" && cfg.Debug
	if !text && cfg.TimeFormat != TimeDisableKey {
		cfg.TimeFormat = "" // Keep slog's native JSON timestamps.
	}
	opts := &slog.HandlerOptions{Level: level, AddSource: text, ReplaceAttr: cfg.replaceAttr}
	var handler slog.Handler
	if !text {
		handler = slog.NewJSONHandler(out, opts)
	} else if f, ok := out.(*os.File); ok && isatty.IsTerminal(f.Fd()) {
		terminal := &tint.Options{AddSource: true, Level: level, TimeFormat: cfg.TimeFormat}
		if cfg.TimeFormat == TimeDisableKey {
			terminal.ReplaceAttr = cfg.replaceAttr
		}
		handler = tint.NewHandler(out, terminal)
	} else {
		handler = slog.NewTextHandler(out, opts)
	}
	return slog.New(slogotel.OtelHandler{Next: handler})
}

func (cfg Config) replaceAttr(groups []string, a slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return a
	}
	switch {
	case a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime:
		if cfg.TimeFormat == TimeDisableKey {
			return slog.Attr{}
		}
		if cfg.TimeFormat != "" {
			return slog.String(a.Key, a.Value.Time().Format(cfg.TimeFormat))
		}
	case a.Key == slog.SourceKey:
		if src, ok := a.Value.Any().(*slog.Source); ok && src != nil && src.File != "" {
			short := *src
			short.File = path.Base(src.File)
			return slog.Any(a.Key, &short)
		}
	}
	return a
}

// WithScope adds a static OpenTelemetry scope to base or the default logger.
func WithScope(base *slog.Logger, name string) *slog.Logger {
	base = cmp.Or(base, slog.Default())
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
func LogLevelSet(lvl slog.Level) { LogLevel.Set(lvl) }

// LogLevelSwitch toggles debug logging.
func LogLevelSwitch() { LogLevel.Set(logLevel(LogLevel.Level() > slog.LevelDebug)) }

type loggerKey struct{}

// NewContext returns a context with the provided logger.
func NewContext(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, logger)
}

// FromContext returns the context logger or the default logger.
func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerKey{}).(*slog.Logger); ok {
		return logger
	}
	return slog.Default()
}
