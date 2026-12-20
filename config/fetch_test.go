package config

import (
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// captureStdout выполняет fn с перенаправленным os.Stdout и возвращает его вывод.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	fn()
	require.NoError(t, w.Close())
	os.Stdout = orig
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

// mkLogOpts имитирует slogger.Config: параметры с ENV в группе.
type mkLogOpts struct {
	Debug  bool   `long:"debug" env:"DEBUG" description:"Show debug info"`
	Format string `long:"format" env:"FORMAT" description:"Output format"`
}

// mkGiOpts имитирует gitinfo.Config: параметры без ENV в группе с namespace.
type mkGiOpts struct {
	File string `long:"file" default:"gitinfo.json" description:"GitInfo json filename"`
}

// mkConfig повторяет структуру приложения: группа без env-namespace (Log)
// и группа с namespace, но без env-namespace (Gi).
type mkConfig struct {
	EnableConfigDefGen
	Log mkLogOpts `group:"Logging Options"`
	Gi  mkGiOpts  `group:"GitInfo Options" namespace:"gi"`
}

// TestPrintConfigMOnlyEnvIncludesGroupWithoutEnvNamespace проверяет, что в
// Makefile-формате (onlyEnv) группа без env-namespace не отбрасывается целиком
// и её ENV-параметры попадают в вывод (регрессия: проверка onlyEnv && Env==""
// стояла до проверки IsGroup).
func TestPrintConfigMOnlyEnvIncludesGroupWithoutEnvNamespace(t *testing.T) {
	defs := FetchDefs(mkConfig{})
	out := captureStdout(t, func() {
		PrintConfigM(defs, true, "", "", "Main Options")
	})

	// Параметры группы без env-namespace должны быть выведены.
	assert.Contains(t, out, "Logging Options")
	assert.Contains(t, out, "DEBUG")
	assert.Contains(t, out, "FORMAT")
	// Параметры верхнего уровня с ENV — тоже.
	assert.Contains(t, out, "CONFIG_GEN")

	// Параметры без ENV в mk-формате по-прежнему пропускаются (вместе с заголовком группы).
	assert.NotContains(t, out, "GitInfo Options")
	assert.NotContains(t, out, "gitinfo.json")
}

func TestPrintConfigNestedNamespaces(t *testing.T) {
	type database struct {
		Port int `long:"port" env:"PORT" default:"5432"`
	}
	type app struct {
		DB database `group:"Database" namespace:"db" env-namespace:"DB"`
	}
	type config struct {
		App app `group:"Application" namespace:"app" env-namespace:"APP"`
	}

	t.Setenv("APP_DB_PORT", "6543")
	var cfg config
	require.NoError(t, Open(&cfg, "--"))
	require.Equal(t, 6543, cfg.App.DB.Port)
	require.NoError(t, Open(&cfg, "--app.db.port=1111"))
	require.Equal(t, 1111, cfg.App.DB.Port)

	md := captureStdout(t, func() { PrintConfig(cfg, "md") })
	assert.Contains(t, md, "### Database {#app.db}")
	assert.Contains(t, strings.Join(strings.Fields(md), " "), "| app.db.port | APP_DB_PORT |")
	mk := captureStdout(t, func() { PrintConfig(cfg, "mk") })
	assert.Contains(t, strings.Join(strings.Fields(mk), " "), "APP_DB_PORT ?= 5432")
}

func TestPrintConfigSkipsEmptyNamespaces(t *testing.T) {
	type options struct {
		Host string `long:"host" env:"HOST" default:"localhost"`
	}
	type app struct {
		Mode string  `long:"mode" env:"MODE"`
		DB   options `group:"Database" namespace:"db"`
		HTTP options `group:"HTTP" env-namespace:"HTTP"`
	}
	type config struct {
		App app `group:"Application" namespace:"app" env-namespace:"APP"`
	}

	md := captureStdout(t, func() { PrintConfig(config{}, "md") })
	lines := strings.Join(strings.Fields(md), " ")
	assert.Contains(t, lines, "| app.db.host | APP_HOST |")
	assert.Contains(t, lines, "| app.host | APP_HTTP_HOST |")
	mk := captureStdout(t, func() { PrintConfig(config{}, "mk") })
	lines = strings.Join(strings.Fields(mk), " ")
	assert.Contains(t, lines, " APP_HOST ?= localhost")
	assert.Contains(t, lines, " APP_HTTP_HOST ?= localhost")
}

type templateGroup struct {
	Label string   `long:"label" env:"LABEL" default:"a|b\x60$#c" description:"x|y \x60z\x60"`
	Tags  []string `long:"tags" env:"TAGS" env-delim:";" default:"one" default:"two" description:"Tags"`
	Hosts []string `long:"hosts" env:"HOSTS" default:"a" default:"b" description:"Hosts"`
}

type templateConfig struct {
	Group *templateGroup `group:"Example" namespace:"ex" env-namespace:"EX"`
}

func TestConfigTemplates(t *testing.T) {
	var cfg *templateConfig
	var defs []Def
	data := captureStdout(t, func() { PrintConfig(cfg, "json") })
	require.NoError(t, json.Unmarshal([]byte(data), &defs))
	require.Len(t, defs, 1)
	require.Len(t, defs[0].Group.Items, 3)
	tags := defs[0].Group.Items[1].Item
	require.Equal(t, "one", tags.Default)
	require.Equal(t, []string{"one", "two"}, tags.Defaults)
	require.Equal(t, ";", tags.EnvDelim)
	for _, format := range []string{"md", "mk"} {
		t.Run(format, func(t *testing.T) {
			expected, err := os.ReadFile("testdata/config." + format)
			require.NoError(t, err)
			got := captureStdout(t, func() { PrintConfig(cfg, format) })
			require.Equal(t, string(expected), got)
		})
	}
}

func TestFetchDefsRecursiveAndRepeatedGroups(t *testing.T) {
	type node struct {
		Value string `long:"value" choice:"a\"b" choice:"x" default:"a\"b"`
		Next  *node  `group:"Next"`
	}
	type tree struct {
		Left  *node `group:"Left"`
		Right *node `group:"Right"`
	}
	defs := FetchDefs(tree{})
	require.Len(t, defs, 2)
	for _, group := range defs {
		require.Len(t, group.Group.Items, 1)
		item := group.Group.Items[0].Item
		require.Equal(t, []string{`a"b`, "x"}, item.Options)
		require.Equal(t, `a"b`, item.Default)
	}
}

func TestMakeNumericOptions(t *testing.T) {
	type count uint16
	type options struct {
		Limit   int64         `long:"limit" env:"LIMIT"`
		Count   count         `long:"count" env:"COUNT"`
		Ratio   *float64      `long:"ratio" env:"RATIO"`
		Timeout time.Duration `long:"timeout" env:"TIMEOUT"`
		Mode    int           `long:"mode" env:"MODE" choice:"1" choice:"2"`
		Zero    int           `long:"zero" env:"ZERO" default:"0"`
		Port    uint          `long:"port" env:"PORT" default:"8080"`
		Label   string        `long:"label" env:"LABEL"`
		Debug   bool          `long:"debug" env:"DEBUG"`
	}
	mk := captureStdout(t, func() { PrintConfig(options{}, "mk") })
	for _, name := range []string{"LIMIT", "COUNT", "RATIO", "TIMEOUT", "MODE"} {
		assert.Regexp(t, "(?m)^# "+name+` +\?=$`, mk)
	}
	assert.Regexp(t, `(?m)^ZERO +\?= 0$`, mk)
	assert.Regexp(t, `(?m)^PORT +\?= 8080$`, mk)
	assert.Regexp(t, `(?m)^LABEL +\?=$`, mk)
	assert.Regexp(t, `(?m)^DEBUG +\?= false$`, mk)
}

func TestMakeNumericEnv(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	type httpOptions struct {
		MaxBodyBytes int64 `long:"max_body_bytes" env:"MAX_BODY_BYTES"`
	}
	var cfg struct {
		HTTP httpOptions `group:"HTTP" namespace:"http" env-namespace:"HTTP"`
	}
	cfg.HTTP.MaxBodyBytes = 1 << 20
	mk := captureStdout(t, func() { PrintConfig(cfg, "mk") })
	for _, tc := range []struct{ env, want string }{
		{"", "unset"},
		{"HTTP_MAX_BODY_BYTES=0", "0"},
		{"HTTP_MAX_BODY_BYTES=2048", "2048"},
	} {
		cmd := exec.CommandContext(t.Context(), "make", "-s", "-f", "-", "check")
		cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
		if tc.env != "" {
			cmd.Env = append(cmd.Env, tc.env)
		}
		cmd.Stdin = strings.NewReader(mk + "\nexport\ncheck: ; @echo \"$${HTTP_MAX_BODY_BYTES-unset}\"\n")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "%s", out)
		require.Equal(t, tc.want+"\n", string(out))
	}
}

func TestMakeConfigValues(t *testing.T) {
	if _, err := exec.LookPath("make"); err != nil {
		t.Skip("make is not installed")
	}
	mk := captureStdout(t, func() { PrintConfig(templateConfig{}, "mk") })
	cmd := exec.Command("make", "-s", "-f", "-", "check")
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	cmd.Stdin = strings.NewReader(mk + "\n$(info $(EX_LABEL) / $(EX_TAGS) / $(origin EX_HOSTS))\ncheck: ; @:\n")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", out)
	require.Equal(t, "a|b`$#c / one;two / undefined\n", string(out))
}
