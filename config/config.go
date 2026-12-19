package config

import (
	"errors"
	"log/slog"

	flags "github.com/jessevdk/go-flags"
)

const (
	// ExitNormal means there is no errors
	ExitNormal = iota
	// ExitError returned on application error
	ExitError
	// ExitBadArgs returned on config parse error
	ExitBadArgs
	// ExitHelp returned when help was requested
	ExitHelp
)

var (
	// ErrHelpRequest returned when help requested
	ErrHelpRequest = errors.New("help requested")
	// ErrPrinted returned after showing error message
	ErrPrinted = errors.New("error printed")
	// ErrVersion returned after showing app version
	ErrVersion = errors.New("version printed")
	// ErrConfGen returned after config generation
	ErrConfGen = errors.New("config printed")
)

// ErrBadArgsContainer holds config parse error
type ErrBadArgsContainer struct {
	err error
}

// Error returns inner Error()
func (e ErrBadArgsContainer) Error() string {
	return e.err.Error()
}

// Open loads configuration from flags and the environment. Nil args select
// os.Args[1:]. Pass []string{}... to ignore process flags and still read ENV.
func Open(cfg any, args ...string) (err error) {
	p := flags.NewParser(cfg, flags.Default) //  HelpFlag | PrintErrors | PassDoubleDash
	if args == nil {
		_, err = p.Parse()
	} else {
		_, err = p.ParseArgs(args)
	}
	if err != nil {
		if e, ok := err.(*flags.Error); ok && e.Type == flags.ErrHelp {
			return ErrHelpRequest
		}
		return ErrBadArgsContainer{err}
	}
	return ProcessOptions(cfg)
}

// ExitCode returns the process status without logging or exiting.
// In a joined error, application errors take precedence over bad arguments,
// help requests and successful operations, in that order.
func ExitCode(err error) int {
	code, _ := exitStatus(err)
	return code
}

// Close reports unprinted failures and calls exitFunc once. Pass the result
// of the application function after its deferred cleanups have run.
func Close(err error, exitFunc func(int)) {
	code, report := exitStatus(err)
	if report {
		slog.Error("Application error", "err", err)
	}
	exitFunc(code)
}

func exitStatus(err error) (int, bool) {
	if err == nil {
		return ExitNormal, false
	}
	// Find the first branching point through any single-error wrappers.
	// On an unbranched chain, preserve the wrappers' own Is and As methods.
	var group interface{ Unwrap() []error }
	if errors.As(err, &group) {
		if children := group.Unwrap(); len(children) > 0 {
			return joinedStatus(children)
		}
	}

	switch {
	case errors.Is(err, ErrHelpRequest):
		return ExitHelp, false
	case errors.Is(err, ErrVersion), errors.Is(err, ErrConfGen):
		return ExitNormal, false
	case errors.Is(err, ErrPrinted):
		return ExitError, false
	case errors.As(err, &ErrBadArgsContainer{}):
		return ExitBadArgs, false
	default:
		return ExitError, true
	}
}

// Smaller nonzero exit codes have higher priority. Even after ErrPrinted,
// keep looking for a sibling failure that still needs reporting.
func joinedStatus(children []error) (int, bool) {
	code := ExitNormal
	for _, child := range children {
		c, report := exitStatus(child)
		if report {
			return ExitError, true
		}
		if c != ExitNormal && (code == ExitNormal || c < code) {
			code = c
		}
	}
	return code, false
}
