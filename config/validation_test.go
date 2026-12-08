package config

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type validationConfig struct {
	EnableShowVersion
	EnableConfigDefGen
	EnableConfigDump
	Limits struct {
		Port    int `long:"port" env:"PORT" default:"8080" description:"TCP port" validate:"gte=1,lte=65535"`
		Retries int `long:"retries" env:"RETRIES" required:"true" validate:"gte=0"`
	} `group:"Limits" namespace:"limits" env-namespace:"TEST_LIMITS" validate:"required"`
}

func TestOpenValidation(t *testing.T) {
	var cfg validationConfig
	require.NoError(t, Open(&cfg, "--limits.retries=0"))
	t.Setenv("TEST_LIMITS_RETRIES", "-1")
	dump := filepath.Join(t.TempDir(), "config.json")
	err := Open(&validationConfig{}, "--config_dump="+dump)
	require.ErrorAs(t, err, &ErrBadArgsContainer{})
	require.ErrorContains(t, err, "Limits.Retries")
	require.ErrorContains(t, err, "gte")
	require.NoFileExists(t, dump)
	require.ErrorIs(t, Open(&validationConfig{}, "--version"), ErrVersion)
}

func TestValidationHelpAndGeneratedRules(t *testing.T) {
	t.Setenv("TEST_LIMITS_RETRIES", "-1")
	for _, format := range []string{"help", "json", "md", "mk"} {
		t.Run(format, func(t *testing.T) {
			output, err := os.CreateTemp(t.TempDir(), "docs")
			require.NoError(t, err)
			previous := os.Stdout
			os.Stdout = output
			defer func() { os.Stdout = previous; output.Close() }()
			if format == "help" {
				require.ErrorIs(t, Open(&validationConfig{}, "--help"), ErrHelpRequest)
			} else {
				require.ErrorIs(t, Open(&validationConfig{}, "--config_gen="+format), ErrConfGen)
			}
			_, err = output.Seek(0, io.SeekStart)
			require.NoError(t, err)
			data, err := io.ReadAll(output)
			require.NoError(t, err)
			if format == "json" {
				var defs []Def
				require.NoError(t, json.Unmarshal(data, &defs))
				var rule string
				for _, def := range defs {
					if def.Name == "limits" && def.Group != nil {
						rule = def.Group.Validate
					}
				}
				require.Equal(t, "required", rule)
			} else {
				require.Contains(t, string(data), "Limits (validate: required)")
			}
			require.Contains(t, string(data), "gte=0")
			require.Contains(t, string(data), "gte=1,lte=65535")
		})
	}
}

func TestOpenRequiredGroup(t *testing.T) {
	var cfg struct {
		TLS struct {
			Cert string `long:"cert"`
		} `group:"TLS" namespace:"tls" validate:"required"`
	}
	require.ErrorContains(t, Open(&cfg, "--tls.cert="), "TLS: failed validation rule 'required'")
	require.NoError(t, Open(&cfg, "--tls.cert=cert.pem"))
}

func TestOpenValidationExamples(t *testing.T) {
	type config struct {
		Retries int    `long:"retries" env:"TEST_VALIDATE_RETRIES" required:"true" validate:"gte=0"`
		Port    int    `long:"port" env:"TEST_VALIDATE_PORT" default:"8080" validate:"gte=1,lte=65535"`
		Mode    string `long:"mode" default:"client" choice:"client" choice:"server"`
	}
	for _, key := range []string{"TEST_VALIDATE_RETRIES", "TEST_VALIDATE_PORT"} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
	for _, tc := range []struct {
		name             string
		args             []string
		envKey, envValue string
		want             config
		wantErr          string
	}{
		{name: "missing required option", args: []string{"--mode=client"}, wantErr: "--retries"},
		{name: "explicit zero and defaults", args: []string{"--retries=0"}, want: config{Port: 8080, Mode: "client"}},
		{name: "negative retries from env", args: []string{"--mode=client"}, envKey: "TEST_VALIDATE_RETRIES", envValue: "-1", wantErr: "gte"},
		{name: "minimum port and server choice", args: []string{"--retries=3", "--port=1", "--mode=server"}, want: config{Retries: 3, Port: 1, Mode: "server"}},
		{name: "maximum port from env", args: []string{"--retries=0"}, envKey: "TEST_VALIDATE_PORT", envValue: "65535", want: config{Port: 65535, Mode: "client"}},
		{name: "port below minimum", args: []string{"--retries=0", "--port=0"}, wantErr: "gte"},
		{name: "port above maximum from env", args: []string{"--retries=0"}, envKey: "TEST_VALIDATE_PORT", envValue: "65536", wantErr: "Port: failed validation rule 'lte=65535'"},
		{name: "unknown mode", args: []string{"--retries=0", "--mode=other"}, wantErr: "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.envKey != "" {
				t.Setenv(tc.envKey, tc.envValue)
			}
			var cfg config
			err := Open(&cfg, tc.args...)
			if tc.wantErr != "" {
				require.ErrorAs(t, err, &ErrBadArgsContainer{})
				require.ErrorContains(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, cfg)
		})
	}
}

func TestOpenValidateRequiredRejectsZero(t *testing.T) {
	var cfg struct {
		Retries int `long:"retries" validate:"required"`
	}
	err := Open(&cfg, "--retries=0")
	require.ErrorAs(t, err, &ErrBadArgsContainer{})
	require.ErrorContains(t, err, "'required'")
}

func TestOpenValidationRelatedFieldsAndSlices(t *testing.T) {
	type config struct {
		Min   int   `long:"min" default:"2"`
		Max   int   `long:"max" validate:"gtefield=Min"`
		Ports []int `long:"port" validate:"dive,gte=1,lte=65535"`
	}
	var valid config
	require.NoError(t, Open(&valid, "--max=2", "--port=1", "--port=65535"))
	require.Equal(t, []int{1, 65535}, valid.Ports)
	require.ErrorContains(t, Open(&config{}, "--max=1"), "gtefield")
	require.ErrorContains(t, Open(&config{}, "--max=3", "--port=443", "--port=0"), "Ports[1]")
}

func TestOpenLeavesSubcommandValidationToCaller(t *testing.T) {
	var cfg struct {
		Limit int `long:"limit" validate:"gt=0"`
		Send  struct {
			Port int `long:"port" validate:"gt=0"`
		} `command:"send"`
	}
	require.NoError(t, Open(&cfg, "send", "--port=0"))
	err := Validate(&cfg.Send)
	require.ErrorContains(t, err, "Port: failed validation rule 'gt=0'")
	Close(err, func(code int) { require.Equal(t, ExitBadArgs, code) })

	require.NoError(t, Open(&cfg, "send", "--port=443"))
	require.NoError(t, Validate(&cfg.Send))
	require.ErrorContains(t, Validate(&cfg), "Limit")
}
