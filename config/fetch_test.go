package config

import (
	"io"
	"os"
	"testing"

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
