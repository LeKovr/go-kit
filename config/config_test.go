package config

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

type MyConfig struct {
	MyVar int `long:"var" description:"App config var"`
}
type BoolConfig struct {
	BoolVar bool `long:"bool" env:"BOOL" description:"App config var"`
}

const BoolName = "BOOL"

func TestOpen(t *testing.T) {
	tests := []struct {
		name string
		err  string
		args []string
	}{
		{"Help", ErrHelpRequest.Error(), []string{"-h"}},
		{"UnknownFlag", "unknown flag `0'", []string{"-0"}},
		{"KnownFlagErr", "invalid argument for flag `--var' (expected int): strconv.ParseInt: parsing \"xx\": invalid syntax", []string{"--var", "xx"}},
		{"KnownFlagOK", "", []string{"--var", "1"}},
	}
	for _, tt := range tests {
		cfg := &MyConfig{}
		err := Open(cfg, tt.args...)
		if tt.err == "" {
			assert.NoError(t, err, tt.name)
		} else {
			assert.Equal(t, tt.err, err.Error(), tt.name)
		}
	}
}

func TestOpenArgs(t *testing.T) {
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	os.Args = []string{"app", "--var=1"}
	t.Setenv("CONFIG_TEST_VAR", "2")

	type options struct {
		Value int `long:"var" env:"CONFIG_TEST_VAR"`
	}
	var fromProcess, explicit options
	assert.NoError(t, Open(&fromProcess))
	assert.Equal(t, 1, fromProcess.Value)

	assert.NoError(t, Open(&explicit, []string{}...))
	assert.Equal(t, 2, explicit.Value, "empty arguments should still read ENV")
}

func TestEnvBool(t *testing.T) {
	// Save original args
	a := os.Args
	e := os.Getenv(BoolName)
	//	os.Setenv(BoolName, "")
	os.Args = []string{a[0]}

	tests := []struct {
		name   string
		set    bool
		val    string
		result bool
	}{
		{"Not set => false", false, "", false},
		{"Set => true", true, "", true},
		{"Set true => true", true, "true", true},
		{"Set false => false", true, "false", false},
	}
	for _, tt := range tests {
		if tt.set {
			os.Setenv(BoolName, tt.val)
		}
		cfg := &BoolConfig{}
		err := Open(cfg)
		assert.NoError(t, err)
		assert.Equal(t, tt.result, cfg.BoolVar, tt.name)
	}

	// Restore original args
	os.Setenv(BoolName, e)
	os.Args = a

}

type printedError struct{ error }

func (e printedError) Unwrap() error        { return e.error }
func (e printedError) Is(target error) bool { return target == ErrPrinted }

type emptyGroup struct{ error }

func (emptyGroup) Unwrap() []error { return nil }

func TestClose(t *testing.T) {
	var log bytes.Buffer
	original := slog.Default()
	t.Cleanup(func() { slog.SetDefault(original) })
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))

	failure := errors.New("shutdown failed")
	badArgs := ErrBadArgsContainer{errors.New("bad arguments")}
	for _, tt := range []struct {
		name   string
		err    error
		code   int
		report bool
	}{
		{"success", nil, ExitNormal, false},
		{"version", ErrVersion, ExitNormal, false},
		{"generated", ErrConfGen, ExitNormal, false},
		{"wrapped bad arguments", fmt.Errorf("parse: %w", badArgs), ExitBadArgs, false},
		{"help", ErrHelpRequest, ExitHelp, false},
		{"printed", ErrPrinted, ExitError, false},
		{"failure", failure, ExitError, true},
		{"empty group", emptyGroup{failure}, ExitError, true},
		{"custom printed wrapper", printedError{failure}, ExitError, false},
		{"version and failure", errors.Join(ErrVersion, failure), ExitError, true},
		{"failure and help", errors.Join(failure, ErrHelpRequest), ExitError, true},
		{"printed and failure", errors.Join(ErrPrinted, failure), ExitError, true},
		{"nested", fmt.Errorf("run: %w", errors.Join(ErrConfGen, errors.Join(badArgs, failure))), ExitError, true},
		{"multiple wraps", fmt.Errorf("%w: %w", ErrHelpRequest, badArgs), ExitBadArgs, false},
		{"help and version", errors.Join(ErrHelpRequest, ErrVersion), ExitHelp, false},
		{"version and generated", errors.Join(ErrVersion, ErrConfGen), ExitNormal, false},
		{"printed and help", errors.Join(ErrPrinted, ErrHelpRequest), ExitError, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			log.Reset()
			assert.Equal(t, tt.code, ExitCode(tt.err))
			assert.Empty(t, log.String(), "ExitCode must not log")
			var codes []int
			Close(tt.err, func(code int) { codes = append(codes, code) })
			assert.Equal(t, []int{tt.code}, codes)
			if tt.report {
				assert.Contains(t, log.String(), failure.Error())
			} else {
				assert.Empty(t, log.String())
			}
		})
	}
}

func TestNoVersion(t *testing.T) {
	err := EnableShowVersion{}.GoKitConfigShowVersionRequested()
	assert.NoError(t, err)
}

func Example_versionRequested() {
	cfg := EnableShowVersion{GoKitConfigShowVersionOption: true}
	SetApplicationVersion("app", "version")
	err := cfg.GoKitConfigShowVersionRequested()
	fmt.Println(err)
	// Output:
	// app version
	// version printed
}
